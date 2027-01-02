package agentrun

import (
	"context"
	"errors"
	"sync"
	"time"
)

// FakeResponse descreve o comportamento simulado pelo FakeBackend.
type FakeResponse struct {
	// ExitCode define o código de saída simulado.
	ExitCode int
	// StdoutLines lista as linhas emitidas em stdout.
	StdoutLines []string
	// StderrLines lista as linhas emitidas em stderr.
	StderrLines []string
	// StartDelay atrasa o início da emissão de linhas.
	StartDelay time.Duration
	// LineDelay atrasa a emissão entre cada linha.
	LineDelay time.Duration
	// Err força um erro imediato de execução (ex.: binário não encontrado).
	Err error
}

// FakeHandler gera dinamicamente uma FakeResponse a partir do Spec recebido.
type FakeHandler func(ctx context.Context, spec Spec) (FakeResponse, error)

// FakeBackend é uma implementação thread-safe de Backend para testes 100% offline.
type FakeBackend struct {
	mu             sync.Mutex
	handlers       map[string]FakeHandler
	defaultHandler FakeHandler
	calls          []Spec
}

// NewFakeBackend cria um FakeBackend pronto para registrar respostas simuladas.
func NewFakeBackend() *FakeBackend {
	return &FakeBackend{
		handlers: make(map[string]FakeHandler),
	}
}

// Register associa uma FakeResponse fixa a um comando específico.
func (f *FakeBackend) Register(command string, resp FakeResponse) {
	f.RegisterFunc(command, func(context.Context, Spec) (FakeResponse, error) {
		return resp, nil
	})
}

// RegisterFunc associa um handler dinâmico a um comando específico.
func (f *FakeBackend) RegisterFunc(command string, fn FakeHandler) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.handlers[command] = fn
}

// SetDefault define o handler usado quando nenhum comando específico corresponde.
func (f *FakeBackend) SetDefault(fn FakeHandler) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.defaultHandler = fn
}

// Calls retorna uma cópia defensiva de todos os Specs recebidos até o momento.
func (f *FakeBackend) Calls() []Spec {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]Spec, len(f.calls))
	copy(out, f.calls)
	return out
}

// Run simula a execução do Spec com suporte a streaming, Timeout, IdleTimeout,
// cancelamento de contexto e truncamento por MaxOutputBytes.
func (f *FakeBackend) Run(ctx context.Context, spec Spec) (Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	startedAt := time.Now()
	if spec.Command == "" {
		return Result{
			ExitCode:   -1,
			StartedAt:  startedAt,
			FinishedAt: time.Now(),
		}, ErrEmptyCommand
	}

	f.mu.Lock()
	f.calls = append(f.calls, spec)
	handler := f.handlers[spec.Command]
	if handler == nil {
		handler = f.defaultHandler
	}
	f.mu.Unlock()

	var resp FakeResponse
	if handler != nil {
		var err error
		resp, err = handler(ctx, spec)
		if err != nil {
			finishedAt := time.Now()
			return Result{
				ExitCode:   -1,
				StartedAt:  startedAt,
				FinishedAt: finishedAt,
				Duration:   finishedAt.Sub(startedAt),
			}, err
		}
	}

	if resp.Err != nil {
		finishedAt := time.Now()
		return Result{
			ExitCode:   -1,
			StartedAt:  startedAt,
			FinishedAt: finishedAt,
			Duration:   finishedAt.Sub(startedAt),
		}, resp.Err
	}

	var (
		runCtx context.Context
		cancel context.CancelFunc
	)
	if spec.Timeout > 0 {
		runCtx, cancel = context.WithTimeout(ctx, spec.Timeout)
	} else {
		runCtx, cancel = context.WithCancel(ctx)
	}
	defer cancel()

	stdoutBuf := newLimitedBuffer(spec.MaxOutputBytes)
	stderrBuf := newLimitedBuffer(spec.MaxOutputBytes)

	waitStep := func(delay time.Duration) error {
		if delay <= 0 {
			if ctx.Err() != nil {
				if errors.Is(ctx.Err(), context.DeadlineExceeded) {
					return ErrTimeout
				}
				return ErrCanceled
			}
			if spec.Timeout > 0 && errors.Is(runCtx.Err(), context.DeadlineExceeded) {
				return ErrTimeout
			}
			return nil
		}

		var idleC <-chan time.Time
		var idleTimer *time.Timer
		if spec.IdleTimeout > 0 {
			idleTimer = time.NewTimer(spec.IdleTimeout)
			idleC = idleTimer.C
			defer idleTimer.Stop()
		}

		stepTimer := time.NewTimer(delay)
		defer stepTimer.Stop()

		select {
		case <-stepTimer.C:
			return nil
		case <-idleC:
			return ErrIdleTimeout
		case <-runCtx.Done():
			if ctx.Err() != nil {
				if errors.Is(ctx.Err(), context.DeadlineExceeded) {
					return ErrTimeout
				}
				return ErrCanceled
			}
			return ErrTimeout
		}
	}

	makeResult := func(exitCode int, runErr error) (Result, error) {
		finishedAt := time.Now()
		res := Result{
			ExitCode:        exitCode,
			Stdout:          stdoutBuf.String(),
			Stderr:          stderrBuf.String(),
			StdoutTruncated: stdoutBuf.Truncated(),
			StderrTruncated: stderrBuf.Truncated(),
			StartedAt:       startedAt,
			FinishedAt:      finishedAt,
			Duration:        finishedAt.Sub(startedAt),
		}
		switch {
		case errors.Is(runErr, ErrIdleTimeout):
			res.ExitCode = -1
			res.IdleTimedOut = true
		case errors.Is(runErr, ErrTimeout):
			res.ExitCode = -1
			res.TimedOut = true
		case errors.Is(runErr, ErrCanceled):
			res.ExitCode = -1
			res.Canceled = true
		}
		return res, runErr
	}

	if err := waitStep(resp.StartDelay); err != nil {
		return makeResult(-1, err)
	}

	for _, line := range resp.StdoutLines {
		if err := waitStep(resp.LineDelay); err != nil {
			return makeResult(-1, err)
		}
		stdoutBuf.WriteBytes([]byte(line + "\n"))
		if spec.OnStdout != nil {
			spec.OnStdout(line)
		}
	}

	for _, line := range resp.StderrLines {
		if err := waitStep(resp.LineDelay); err != nil {
			return makeResult(-1, err)
		}
		stderrBuf.WriteBytes([]byte(line + "\n"))
		if spec.OnStderr != nil {
			spec.OnStderr(line)
		}
	}

	return makeResult(resp.ExitCode, nil)
}
