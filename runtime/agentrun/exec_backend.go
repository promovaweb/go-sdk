package agentrun

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ExecBackend executa processos reais via os/exec com streaming linha a linha,
// controle de Timeout, IdleTimeout, cancelamento de contexto e limite de saída.
type ExecBackend struct{}

// NewExecBackend cria uma instância padrão de ExecBackend.
func NewExecBackend() *ExecBackend {
	return &ExecBackend{}
}

// Run inicia e monitora o processo descrito por spec.
func (b *ExecBackend) Run(ctx context.Context, spec Spec) (Result, error) {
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

	cmd := exec.CommandContext(runCtx, spec.Command, spec.Args...)
	if spec.Dir != "" {
		cmd.Dir = spec.Dir
	}
	if len(spec.Env) > 0 {
		cmd.Env = append(os.Environ(), spec.Env...)
	}

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return Result{
			ExitCode:   -1,
			StartedAt:  startedAt,
			FinishedAt: time.Now(),
			Duration:   time.Since(startedAt),
		}, err
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return Result{
			ExitCode:   -1,
			StartedAt:  startedAt,
			FinishedAt: time.Now(),
			Duration:   time.Since(startedAt),
		}, err
	}

	if err := cmd.Start(); err != nil {
		finishedAt := time.Now()
		res := Result{
			ExitCode:   -1,
			StartedAt:  startedAt,
			FinishedAt: finishedAt,
			Duration:   finishedAt.Sub(startedAt),
		}
		if ctx.Err() != nil {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				res.TimedOut = true
				return res, ErrTimeout
			}
			res.Canceled = true
			return res, ErrCanceled
		}
		return res, err
	}

	stdoutBuf := newLimitedBuffer(spec.MaxOutputBytes)
	stderrBuf := newLimitedBuffer(spec.MaxOutputBytes)

	var idleTimedOut atomic.Bool
	activityCh := make(chan struct{}, 1)
	doneCh := make(chan struct{})

	if spec.IdleTimeout > 0 {
		go func() {
			timer := time.NewTimer(spec.IdleTimeout)
			defer timer.Stop()
			for {
				select {
				case <-doneCh:
					return
				case <-runCtx.Done():
					return
				case <-activityCh:
					if !timer.Stop() {
						select {
						case <-timer.C:
						default:
						}
					}
					timer.Reset(spec.IdleTimeout)
				case <-timer.C:
					idleTimedOut.Store(true)
					cancel()
					return
				}
			}
		}()
	}

	signalActivity := func() {
		select {
		case activityCh <- struct{}{}:
		default:
		}
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		streamLines(stdoutPipe, stdoutBuf, spec.OnStdout, signalActivity)
	}()
	go func() {
		defer wg.Done()
		streamLines(stderrPipe, stderrBuf, spec.OnStderr, signalActivity)
	}()

	wg.Wait()
	waitErr := cmd.Wait()
	close(doneCh)

	finishedAt := time.Now()
	res := Result{
		ExitCode:        0,
		Stdout:          stdoutBuf.String(),
		Stderr:          stderrBuf.String(),
		StdoutTruncated: stdoutBuf.Truncated(),
		StderrTruncated: stderrBuf.Truncated(),
		StartedAt:       startedAt,
		FinishedAt:      finishedAt,
		Duration:        finishedAt.Sub(startedAt),
	}

	if idleTimedOut.Load() {
		res.ExitCode = -1
		res.IdleTimedOut = true
		return res, ErrIdleTimeout
	}

	if ctx.Err() != nil {
		res.ExitCode = -1
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			res.TimedOut = true
			return res, ErrTimeout
		}
		res.Canceled = true
		return res, ErrCanceled
	}

	if spec.Timeout > 0 && errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		res.ExitCode = -1
		res.TimedOut = true
		return res, ErrTimeout
	}

	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			res.ExitCode = exitErr.ExitCode()
			return res, nil
		}
		res.ExitCode = -1
		return res, waitErr
	}

	return res, nil
}

func streamLines(r io.Reader, buf *limitedBuffer, onLine func(string), onActivity func()) {
	reader := bufio.NewReader(r)
	for {
		chunk, err := reader.ReadBytes('\n')
		if len(chunk) > 0 {
			if onActivity != nil {
				onActivity()
			}
			buf.WriteBytes(chunk)
			if onLine != nil {
				line := strings.TrimSuffix(string(chunk), "\n")
				line = strings.TrimSuffix(line, "\r")
				onLine(line)
			}
		}
		if err != nil {
			return
		}
	}
}
