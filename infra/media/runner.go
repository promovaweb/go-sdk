package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
)

// CommandRunner abstrai a execução de binários externos do servidor (ffmpeg, ffprobe, magick).
type CommandRunner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

// ExecRunner executa comandos reais no sistema operacional via os/exec.
type ExecRunner struct{}

// Run executa o binário informado com contexto e devolve stdout.
func (ExecRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, fmt.Errorf("%w: %s", ErrBinaryNotFound, name)
		}
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return nil, fmt.Errorf("%w: %s: %s: %v", ErrCommandFailed, name, msg, err)
		}
		return nil, fmt.Errorf("%w: %s: %v", ErrCommandFailed, name, err)
	}
	return stdout.Bytes(), nil
}

// RecordedCommand representa uma chamada registrada pelo FakeRunner.
type RecordedCommand struct {
	Name string
	Args []string
}

// FakeRunner é uma implementação determinística de CommandRunner para testes 100% offline.
type FakeRunner struct {
	mu      sync.Mutex
	calls   []RecordedCommand
	Output  []byte
	Err     error
	Handler func(ctx context.Context, name string, args ...string) ([]byte, error)
}

// Run registra a chamada e devolve a resposta configurada.
func (f *FakeRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	argsCopy := make([]string, len(args))
	copy(argsCopy, args)

	f.mu.Lock()
	f.calls = append(f.calls, RecordedCommand{Name: name, Args: argsCopy})
	handler := f.Handler
	out := f.Output
	err := f.Err
	f.mu.Unlock()

	if handler != nil {
		return handler(ctx, name, argsCopy...)
	}
	if err != nil {
		return nil, err
	}
	res := make([]byte, len(out))
	copy(res, out)
	return res, nil
}

// Calls devolve uma cópia de todas as chamadas registradas.
func (f *FakeRunner) Calls() []RecordedCommand {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]RecordedCommand, len(f.calls))
	for i, c := range f.calls {
		argsCopy := make([]string, len(c.Args))
		copy(argsCopy, c.Args)
		out[i] = RecordedCommand{Name: c.Name, Args: argsCopy}
	}
	return out
}
