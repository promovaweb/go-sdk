package sysservice

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
)

// CommandRunner executes external OS service management commands directly
// without invoking a shell.
type CommandRunner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

// ExecRunner executes commands directly via os/exec without using `sh -c`.
type ExecRunner struct{}

// Run executes name with args directly via exec.CommandContext and returns the
// combined stdout and stderr output.
func (ExecRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("sysservice: command %q failed: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

// RecordedCall stores a single invocation recorded by FakeRunner.
type RecordedCall struct {
	Name string
	Args []string
}

// FakeRunner is a thread-safe in-memory CommandRunner intended for offline unit
// tests that must never touch the host operating system.
type FakeRunner struct {
	mu      sync.Mutex
	calls   []RecordedCall
	handler func(ctx context.Context, name string, args ...string) ([]byte, error)
}

// NewFakeRunner returns a new FakeRunner. If handler is nil, commands succeed
// with empty output.
func NewFakeRunner(handler func(ctx context.Context, name string, args ...string) ([]byte, error)) *FakeRunner {
	return &FakeRunner{handler: handler}
}

// Run records the invocation and delegates to the configured handler, if any.
func (f *FakeRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	copiedArgs := make([]string, len(args))
	copy(copiedArgs, args)

	f.mu.Lock()
	f.calls = append(f.calls, RecordedCall{Name: name, Args: copiedArgs})
	h := f.handler
	f.mu.Unlock()

	if h != nil {
		return h(ctx, name, copiedArgs...)
	}
	return nil, nil
}

// Calls returns a snapshot copy of all recorded invocations.
func (f *FakeRunner) Calls() []RecordedCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]RecordedCall, len(f.calls))
	for i, c := range f.calls {
		argsCopy := make([]string, len(c.Args))
		copy(argsCopy, c.Args)
		out[i] = RecordedCall{Name: c.Name, Args: argsCopy}
	}
	return out
}

// Reset clears all recorded invocations.
func (f *FakeRunner) Reset() {
	f.mu.Lock()
	f.calls = nil
	f.mu.Unlock()
}
