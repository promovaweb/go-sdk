package gitcli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// CommandRunner executes a Git command with the given working directory and arguments.
type CommandRunner interface {
	Run(ctx context.Context, dir string, args ...string) (stdout, stderr string, err error)
}

// ExecRunner runs the system `git` binary directly via os/exec without a shell.
type ExecRunner struct {
	Binary string
	Env    []string
}

// Run executes git with GIT_TERMINAL_PROMPT=0 and returns stdout, stderr, and any error.
func (r *ExecRunner) Run(ctx context.Context, dir string, args ...string) (string, string, error) {
	bin := r.Binary
	if bin == "" {
		bin = "git"
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	env := make([]string, 0, len(os.Environ())+len(r.Env)+1)
	env = append(env, os.Environ()...)
	env = append(env, r.Env...)
	env = append(env, "GIT_TERMINAL_PROMPT=0")
	cmd.Env = env

	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	err := cmd.Run()
	return outBuf.String(), errBuf.String(), err
}

// RecordedCall stores a single invocation captured by FakeRunner.
type RecordedCall struct {
	Dir  string
	Args []string
}

// FakeResponse defines the canned output for a FakeRunner invocation.
type FakeResponse struct {
	Stdout string
	Stderr string
	Err    error
}

// FakeRunner is a thread-safe in-memory CommandRunner for offline tests.
type FakeRunner struct {
	mu      sync.Mutex
	calls   []RecordedCall
	handler func(ctx context.Context, dir string, args ...string) FakeResponse
}

// NewFakeRunner creates a FakeRunner with the given handler function.
func NewFakeRunner(handler func(ctx context.Context, dir string, args ...string) FakeResponse) *FakeRunner {
	return &FakeRunner{handler: handler}
}

// Run records the call and delegates to the configured handler.
func (f *FakeRunner) Run(ctx context.Context, dir string, args ...string) (string, string, error) {
	f.mu.Lock()
	copied := make([]string, len(args))
	copy(copied, args)
	f.calls = append(f.calls, RecordedCall{Dir: dir, Args: copied})
	h := f.handler
	f.mu.Unlock()

	if h == nil {
		return "", "", nil
	}
	resp := h(ctx, dir, args...)
	return resp.Stdout, resp.Stderr, resp.Err
}

// Calls returns a copy of all recorded invocations.
func (f *FakeRunner) Calls() []RecordedCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]RecordedCall, len(f.calls))
	for i, c := range f.calls {
		args := make([]string, len(c.Args))
		copy(args, c.Args)
		out[i] = RecordedCall{Dir: c.Dir, Args: args}
	}
	return out
}

// LastCall returns the most recent call and true, or zero value and false if none.
func (f *FakeRunner) LastCall() (RecordedCall, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.calls) == 0 {
		return RecordedCall{}, false
	}
	c := f.calls[len(f.calls)-1]
	args := make([]string, len(c.Args))
	copy(args, c.Args)
	return RecordedCall{Dir: c.Dir, Args: args}, true
}

// MatchesArgs reports whether a recorded call has the exact arguments.
func (c RecordedCall) MatchesArgs(args ...string) bool {
	if len(c.Args) != len(args) {
		return false
	}
	for i := range args {
		if c.Args[i] != args[i] {
			return false
		}
	}
	return true
}

// String formats the recorded call arguments as a single line.
func (c RecordedCall) String() string {
	return strings.Join(redactArgs(c.Args), " ")
}
