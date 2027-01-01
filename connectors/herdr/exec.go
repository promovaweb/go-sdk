package herdrcore

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
)

const (
	// MaxExecInputBytes is the maximum raw stdin payload accepted by
	// machine.exec (8 MiB, as defined by the herdr-core OpenRPC contract).
	MaxExecInputBytes = 8 << 20

	// MaxExecTimeout is the maximum execution timeout accepted by machine.exec
	// (600 seconds, as defined by the herdr-core OpenRPC contract).
	MaxExecTimeout = 600 * time.Second
)

// ExecOptions configures [MachinesService.Exec] (`machine.exec`).
//
// Commands are always executed with separate arguments (Argv) and never
// assembled into a shell command line. Env and Input are redacted from logs
// and formatted output.
type ExecOptions struct {
	// Cwd sets the working directory (defaults to the core's directory, or the
	// remote machine's home when On is set).
	Cwd *string
	// Env overrides environment variables on top of the core's environment.
	// Values are never logged or included in errors.
	Env map[string]string
	// Input provides raw bytes for the program's stdin (at most [MaxExecInputBytes]).
	// When nil, stdin is closed. Values are never logged or included in errors.
	Input []byte
	// On runs the program on a named peer machine instead of the local core.
	On *string
	// Timeout bounds how long the program may run (default 60s on core, at most
	// [MaxExecTimeout]). Nil omits the field so the core uses its default.
	Timeout *time.Duration
}

// LogValue redacts Env and Input so secrets never appear in slog output.
func (o ExecOptions) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Int("env_keys", len(o.Env)),
		slog.Int("input_bytes", len(o.Input)),
		slog.Bool("has_on", o.On != nil),
	)
}

// String redacts Env and Input so secrets never appear in formatted output.
func (o ExecOptions) String() string {
	return fmt.Sprintf("ExecOptions{env_keys:%d, input_bytes:%d}", len(o.Env), len(o.Input))
}

// GoString redacts Env and Input so %#v never exposes secrets.
func (o ExecOptions) GoString() string {
	return fmt.Sprintf("herdrcore.ExecOptions{Env:<redacted %d keys>, Input:<redacted %d bytes>}", len(o.Env), len(o.Input))
}

// execRequest is the wire payload for `machine.exec`.
type execRequest struct {
	// Argv is the program and its separate arguments (never a shell line).
	Argv []string `json:"argv"`
	// Cwd is the optional working directory.
	Cwd *string `json:"cwd,omitempty"`
	// Env holds optional environment overrides.
	Env map[string]string `json:"env,omitempty"`
	// Input is optional base64-encoded stdin bytes.
	Input *string `json:"input,omitempty"`
	// On selects a peer machine.
	On *string `json:"on,omitempty"`
	// Timeout is the execution timeout in seconds (up to 600).
	Timeout *float64 `json:"timeout,omitempty"`
}

// ExecResult is returned by [MachinesService.Exec] (`machine.exec`).
//
// A nonzero exit code, terminating signal, or TimedOut=true is returned as a
// normal ExecResult with a nil error, distinct from connection or RPC errors.
// Stdout and Stderr are decoded from base64 into raw bytes and marshal back to
// base64 identically with [json.Marshal].
type ExecResult struct {
	// Code is the process exit code, or nil when a signal ended it.
	Code *int32 `json:"code,omitempty"`
	// Signal is the Unix signal that ended the process, if any.
	Signal *int32 `json:"signal,omitempty"`
	// Stdout holds the raw bytes written to stdout (capped at 8 MiB by the core).
	Stdout []byte `json:"stdout"`
	// Stderr holds the raw bytes written to stderr (capped at 1 MiB by the core).
	Stderr []byte `json:"stderr"`
	// Truncated is true when stdout or stderr exceeded the core's capture cap.
	Truncated bool `json:"truncated"`
	// TimedOut is true when the program hit Timeout and was terminated.
	TimedOut bool `json:"timed_out"`
	// MS is how long the program ran, in milliseconds.
	MS uint64 `json:"ms"`
}

// Duration returns the command runtime as a [time.Duration].
func (r ExecResult) Duration() time.Duration {
	const maxMS = uint64(1<<63-1) / uint64(time.Millisecond)
	if r.MS > maxMS {
		return time.Duration(1<<63 - 1)
	}
	return time.Duration(r.MS) * time.Millisecond
}

// LogValue redacts Stdout and Stderr so command output never leaks into slog.
func (r ExecResult) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Bool("timed_out", r.TimedOut),
		slog.Bool("truncated", r.Truncated),
		slog.Uint64("ms", r.MS),
		slog.Int("stdout_bytes", len(r.Stdout)),
		slog.Int("stderr_bytes", len(r.Stderr)),
	)
}

// String redacts Stdout and Stderr so command output never leaks into logs.
func (r ExecResult) String() string {
	return fmt.Sprintf("ExecResult{timed_out:%v, truncated:%v, ms:%d, stdout_bytes:%d, stderr_bytes:%d}",
		r.TimedOut, r.Truncated, r.MS, len(r.Stdout), len(r.Stderr))
}

// GoString redacts Stdout and Stderr so %#v never exposes command output.
func (r ExecResult) GoString() string {
	return fmt.Sprintf("herdrcore.ExecResult{TimedOut:%v, Truncated:%v, MS:%d, Stdout:<redacted %d bytes>, Stderr:<redacted %d bytes>}",
		r.TimedOut, r.Truncated, r.MS, len(r.Stdout), len(r.Stderr))
}

// Exec runs a program without a terminal on the local core or a peer machine
// (`machine.exec`), passing argv as separate arguments (never via a shell).
//
// A nonzero exit code or command timeout is returned in [ExecResult] with a
// nil error, distinct from transport errors ([ErrConnectionLost],
// [ErrUnknownOutcome]) or RPC errors ([ErrSpawnFailed], [ErrMachineUnknown]).
// Because exec can run up to 600s, it is not cut short by [DefaultTimeout] when
// ctx has no deadline. This call is mutating and is never retried automatically.
func (s *MachinesService) Exec(ctx context.Context, argv []string, opts *ExecOptions) (ExecResult, error) {
	if len(argv) == 0 || argv[0] == "" {
		return ExecResult{}, fmt.Errorf("%w: argv must contain a non-empty program name", ErrInvalidParams)
	}
	req := execRequest{
		Argv: append([]string(nil), argv...),
	}
	var waitTimeout *time.Duration
	if opts != nil {
		if len(opts.Input) > MaxExecInputBytes {
			return ExecResult{}, fmt.Errorf("%w: stdin input size %d exceeds maximum %d bytes", ErrInvalidParams, len(opts.Input), MaxExecInputBytes)
		}
		if opts.Timeout != nil {
			if *opts.Timeout > MaxExecTimeout {
				return ExecResult{}, fmt.Errorf("%w: exec timeout %v exceeds maximum %v", ErrInvalidParams, *opts.Timeout, MaxExecTimeout)
			}
			secs, err := durationSecondsPtr(opts.Timeout)
			if err != nil {
				return ExecResult{}, err
			}
			req.Timeout = secs
			waitTimeout = opts.Timeout
		}
		if opts.Input != nil {
			encoded := base64.StdEncoding.EncodeToString(opts.Input)
			req.Input = &encoded
		}
		req.Cwd = opts.Cwd
		req.Env = opts.Env
		req.On = opts.On
	}

	var out ExecResult
	if err := s.client.callWithOptions(ctx, "machine.exec", req, &out, callOptions{
		mutating:    true,
		waitCall:    true,
		waitTimeout: waitTimeout,
		validateResponse: func(raw json.RawMessage) error {
			if err := requireJSONKey(raw, "stdout"); err != nil {
				return err
			}
			if err := requireJSONKey(raw, "stderr"); err != nil {
				return err
			}
			return requireJSONKey(raw, "ms")
		},
	}); err != nil {
		return ExecResult{}, err
	}
	return out, nil
}
