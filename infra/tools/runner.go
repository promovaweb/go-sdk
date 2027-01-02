package tools

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// RunRequest descreve uma invocacao segura de binario externo sem shell.
type RunRequest struct {
	Binary         string
	Args           []string
	WorkDir        string
	Env            []string
	Stdin          io.Reader
	Timeout        time.Duration
	IdleTimeout    time.Duration
	MaxOutputBytes int64
}

// RunResult contem o resultado da execucao de um comando.
type RunResult struct {
	ExitCode  int
	Stdout    []byte
	Stderr    []byte
	Duration  time.Duration
	Truncated bool
}

// CommandRunner abstrai a localizacao e execucao de binarios externos.
type CommandRunner interface {
	LookPath(file string) (string, error)
	Run(ctx context.Context, req RunRequest) (RunResult, error)
}

// ExecRunner executa comandos reais do sistema via os/exec, sempre sem sh -c.
type ExecRunner struct{}

// NewExecRunner retorna um ExecRunner pronto para uso em producao.
func NewExecRunner() *ExecRunner {
	return &ExecRunner{}
}

// LookPath localiza o binario no PATH do sistema operacional.
func (r *ExecRunner) LookPath(file string) (string, error) {
	if file == "" {
		return "", fmt.Errorf("%w: empty binary name", ErrInvalidInput)
	}
	path, err := exec.LookPath(file)
	if err != nil {
		return "", fmt.Errorf("%w: %s", ErrBinaryNotFound, file)
	}
	return path, nil
}

// Run executa req diretamente via exec.CommandContext sem invocar shell.
func (r *ExecRunner) Run(ctx context.Context, req RunRequest) (RunResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if req.Binary == "" {
		return RunResult{}, fmt.Errorf("%w: binary is required", ErrInvalidInput)
	}
	if req.Timeout < 0 || req.IdleTimeout < 0 || req.MaxOutputBytes < 0 {
		return RunResult{}, fmt.Errorf("%w: negative limit or timeout", ErrInvalidInput)
	}

	binPath, err := r.LookPath(req.Binary)
	if err != nil {
		return RunResult{}, err
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var timedOut atomic.Bool
	if req.Timeout > 0 {
		var timeoutCancel context.CancelFunc
		runCtx, timeoutCancel = context.WithTimeout(runCtx, req.Timeout)
		defer timeoutCancel()
		go func() {
			<-runCtx.Done()
			if errors.Is(runCtx.Err(), context.DeadlineExceeded) && ctx.Err() == nil {
				timedOut.Store(true)
			}
		}()
	}

	var idleTimedOut atomic.Bool
	var idleTimer *time.Timer
	var idleMu sync.Mutex
	resetIdle := func() {}
	stopIdle := func() {}

	if req.IdleTimeout > 0 {
		idleTimer = time.AfterFunc(req.IdleTimeout, func() {
			idleTimedOut.Store(true)
			cancel()
		})
		resetIdle = func() {
			idleMu.Lock()
			if idleTimer != nil {
				idleTimer.Reset(req.IdleTimeout)
			}
			idleMu.Unlock()
		}
		stopIdle = func() {
			idleMu.Lock()
			if idleTimer != nil {
				idleTimer.Stop()
				idleTimer = nil
			}
			idleMu.Unlock()
		}
		defer stopIdle()
	}

	var outputExceeded atomic.Bool
	limiter := &outputLimiter{
		maxBytes: req.MaxOutputBytes,
		onExceed: func() {
			outputExceeded.Store(true)
			cancel()
		},
		onWrite: resetIdle,
	}

	stdoutBuf := &limitedWriter{limiter: limiter}
	stderrBuf := &limitedWriter{limiter: limiter}

	cmd := exec.CommandContext(runCtx, binPath, req.Args...)
	if req.WorkDir != "" {
		cmd.Dir = req.WorkDir
	}
	if len(req.Env) > 0 {
		cmd.Env = slices.Clone(req.Env)
	}
	if req.Stdin != nil {
		cmd.Stdin = req.Stdin
	}
	cmd.Stdout = stdoutBuf
	cmd.Stderr = stderrBuf

	start := time.Now()
	err = cmd.Run()
	stopIdle()
	duration := time.Since(start)

	res := RunResult{
		Stdout:    stdoutBuf.Bytes(),
		Stderr:    stderrBuf.Bytes(),
		Duration:  duration,
		Truncated: outputExceeded.Load(),
	}

	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			res.ExitCode = exitErr.ExitCode()
		} else {
			res.ExitCode = -1
		}

		if outputExceeded.Load() {
			return res, fmt.Errorf("%w: limit of %d bytes exceeded", ErrOutputLimitExceeded, req.MaxOutputBytes)
		}
		if idleTimedOut.Load() {
			return res, fmt.Errorf("%w: no output for %s", ErrIdleTimeout, req.IdleTimeout)
		}
		if timedOut.Load() || (req.Timeout > 0 && errors.Is(runCtx.Err(), context.DeadlineExceeded) && ctx.Err() == nil) {
			return res, fmt.Errorf("%w: exceeded %s", ErrTimeout, req.Timeout)
		}
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		return res, err
	}

	if outputExceeded.Load() {
		return res, fmt.Errorf("%w: limit of %d bytes exceeded", ErrOutputLimitExceeded, req.MaxOutputBytes)
	}

	return res, nil
}

type outputLimiter struct {
	mu       sync.Mutex
	maxBytes int64
	written  int64
	exceeded bool
	onExceed func()
	onWrite  func()
}

type limitedWriter struct {
	mu      sync.Mutex
	buf     bytes.Buffer
	limiter *outputLimiter
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.limiter.onWrite != nil {
		w.limiter.onWrite()
	}

	if w.limiter.maxBytes <= 0 {
		w.mu.Lock()
		n, err := w.buf.Write(p)
		w.mu.Unlock()
		return n, err
	}

	w.limiter.mu.Lock()
	remaining := w.limiter.maxBytes - w.limiter.written
	if remaining <= 0 {
		firstExceed := !w.limiter.exceeded
		w.limiter.exceeded = true
		w.limiter.mu.Unlock()
		if firstExceed && w.limiter.onExceed != nil {
			w.limiter.onExceed()
		}
		return len(p), nil
	}

	toWrite := p
	exceededNow := false
	if int64(len(p)) > remaining {
		toWrite = p[:remaining]
		exceededNow = true
	}
	w.limiter.written += int64(len(toWrite))
	firstExceed := false
	if exceededNow && !w.limiter.exceeded {
		w.limiter.exceeded = true
		firstExceed = true
	}
	w.limiter.mu.Unlock()

	if len(toWrite) > 0 {
		w.mu.Lock()
		_, _ = w.buf.Write(toWrite)
		w.mu.Unlock()
	}
	if firstExceed && w.limiter.onExceed != nil {
		w.limiter.onExceed()
	}

	return len(p), nil
}

func (w *limitedWriter) Bytes() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.buf.Bytes())
}

// FakeRunner e uma implementacao thread-safe de CommandRunner para testes 100% offline.
type FakeRunner struct {
	mu      sync.RWMutex
	paths   map[string]string
	results map[string]fakeResponse
	handler func(ctx context.Context, req RunRequest) (RunResult, error)
	calls   []RunRequest
}

type fakeResponse struct {
	result RunResult
	err    error
}

// NewFakeRunner cria um FakeRunner vazio e pronto para configuracao em testes.
func NewFakeRunner() *FakeRunner {
	return &FakeRunner{
		paths:   make(map[string]string),
		results: make(map[string]fakeResponse),
	}
}

// SetPath registra um binario como disponivel no caminho informado.
func (f *FakeRunner) SetPath(binary, path string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.paths[binary] = path
}

// RemovePath remove um binario do mapa de caminhos disponiveis.
func (f *FakeRunner) RemovePath(binary string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.paths, binary)
}

// SetResult define o resultado e erro padrao retornados para um binario.
func (f *FakeRunner) SetResult(binary string, res RunResult, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.results[binary] = fakeResponse{result: res, err: err}
}

// SetHandler define um callback customizado para responder chamadas de Run.
func (f *FakeRunner) SetHandler(fn func(ctx context.Context, req RunRequest) (RunResult, error)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.handler = fn
}

// LookPath consulta o mapa interno de binarios disponiveis.
func (f *FakeRunner) LookPath(file string) (string, error) {
	if file == "" {
		return "", fmt.Errorf("%w: empty binary name", ErrInvalidInput)
	}
	f.mu.RLock()
	path, ok := f.paths[file]
	f.mu.RUnlock()
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrBinaryNotFound, file)
	}
	return path, nil
}

// Run registra a chamada e retorna a resposta configurada de forma thread-safe.
func (f *FakeRunner) Run(ctx context.Context, req RunRequest) (RunResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return RunResult{}, err
	}
	if req.Binary == "" {
		return RunResult{}, fmt.Errorf("%w: binary is required", ErrInvalidInput)
	}

	reqCopy := req
	reqCopy.Args = slices.Clone(req.Args)
	reqCopy.Env = slices.Clone(req.Env)

	f.mu.Lock()
	f.calls = append(f.calls, reqCopy)
	_, okPath := f.paths[req.Binary]
	handler := f.handler
	resp, okResp := f.results[req.Binary]
	f.mu.Unlock()

	if !okPath {
		return RunResult{}, fmt.Errorf("%w: %s", ErrBinaryNotFound, req.Binary)
	}
	if handler != nil {
		return handler(ctx, reqCopy)
	}
	if okResp {
		resCopy := resp.result
		resCopy.Stdout = slices.Clone(resp.result.Stdout)
		resCopy.Stderr = slices.Clone(resp.result.Stderr)
		return resCopy, resp.err
	}
	return RunResult{}, nil
}

// Calls retorna uma copia das requisicoes registradas pelo FakeRunner.
func (f *FakeRunner) Calls() []RunRequest {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]RunRequest, len(f.calls))
	for i, c := range f.calls {
		c.Args = slices.Clone(c.Args)
		c.Env = slices.Clone(c.Env)
		out[i] = c
	}
	return out
}

// Reset limpa o historico de chamadas registradas.
func (f *FakeRunner) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = nil
}
