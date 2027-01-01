package herdrcore

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/rpctest"
)

// newExecTestEnv creates an in-memory rpctest server and MachinesService.
func newExecTestEnv(t *testing.T, opts ...Option) (*rpctest.Server, *MachinesService) {
	t.Helper()
	srv := rpctest.NewMemoryServer(t, rpctest.AllowUnexpected())
	srv.HandleResult("hello", map[string]any{
		"generation": 1,
		"version":    "0.1.23",
		"core":       map[string]any{"id": "c1", "name": "box"},
		"framed":     false,
		"methods":    []string{"hello", "machine.exec"},
		"features":   []string{},
	})
	allOpts := append([]Option{
		WithDialFunc(func(context.Context) (net.Conn, error) {
			return srv.ClientConn(), nil
		}),
	}, opts...)
	c, err := NewClient(allOpts...)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return srv, c.Machines
}

// TestMachinesExec verifies separate argv (never shell line), nonzero exit code
// returned as ExecResult (distinct from connection errors), base64 round-trip,
// limits, and secret redaction.
func TestMachinesExec(t *testing.T) {
	t.Parallel()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	srv, machines := newExecTestEnv(t, WithLogger(logger))
	ctx := context.Background()

	const secretEnv = "EXEC_SECRET_TOKEN_777"
	const secretStdin = "EXEC_SECRET_STDIN_888"

	var gotParams map[string]any
	srv.Handle("machine.exec", func(_ context.Context, params json.RawMessage) (any, error) {
		_ = json.Unmarshal(params, &gotParams)
		return map[string]any{
			"code":      2,
			"signal":    nil,
			"stdout":    base64.StdEncoding.EncodeToString([]byte("out-bytes")),
			"stderr":    base64.StdEncoding.EncodeToString([]byte("err-bytes")),
			"truncated": false,
			"timed_out": false,
			"ms":        45,
		}, nil
	})

	cwd := "/srv/app"
	on := "vps"
	timeout := 120 * time.Second
	execOpts := &ExecOptions{
		Cwd:     &cwd,
		Env:     map[string]string{"TOKEN": secretEnv},
		Input:   []byte(secretStdin),
		On:      &on,
		Timeout: &timeout,
	}
	logger.Debug("exec opts", slog.Any("opts", *execOpts))
	if strings.Contains(execOpts.String(), secretEnv) || strings.Contains(execOpts.String(), secretStdin) ||
		strings.Contains(fmt.Sprintf("%#v", *execOpts), secretEnv) || strings.Contains(fmt.Sprintf("%#v", *execOpts), secretStdin) {
		t.Fatal("ExecOptions String/GoString leaked secret env or input")
	}

	res, err := machines.Exec(ctx, []string{"git", "status", "--short"}, execOpts)
	if err != nil {
		t.Fatalf("Exec(nonzero exit) error = %v, want nil (exit code is a result)", err)
	}
	if res.Code == nil || *res.Code != 2 || string(res.Stdout) != "out-bytes" || string(res.Stderr) != "err-bytes" || res.Duration() != 45*time.Millisecond {
		t.Fatalf("Exec() = %+v", res)
	}
	if _, hasLine := gotParams["line"]; hasLine {
		t.Fatalf("machine.exec must never send shell line parameter: %v", gotParams)
	}
	if strings.Contains(res.String(), "out-bytes") || strings.Contains(res.String(), "err-bytes") ||
		strings.Contains(fmt.Sprintf("%#v", res), "out-bytes") || strings.Contains(fmt.Sprintf("%#v", res), "err-bytes") {
		t.Fatalf("ExecResult String/GoString leaked stdout/stderr")
	}

	// json.Marshal round-trip keeps base64 intact.
	marshaled, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("json.Marshal(ExecResult) error = %v", err)
	}
	var roundTrip ExecResult
	if err := json.Unmarshal(marshaled, &roundTrip); err != nil || !bytes.Equal(roundTrip.Stdout, res.Stdout) {
		t.Fatalf("roundTrip ExecResult = %+v, err=%v", roundTrip, err)
	}

	// Validation: empty argv, oversized input, timeout > 600s.
	if _, err := machines.Exec(ctx, nil, nil); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("Exec(nil argv) error = %v, want ErrInvalidParams", err)
	}
	if _, err := machines.Exec(ctx, []string{"cat"}, &ExecOptions{Input: make([]byte, MaxExecInputBytes+1)}); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("Exec(>8MiB stdin) error = %v, want ErrInvalidParams", err)
	}
	tooLong := 601 * time.Second
	if _, err := machines.Exec(ctx, []string{"sleep", "1"}, &ExecOptions{Timeout: &tooLong}); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("Exec(>600s) error = %v, want ErrInvalidParams", err)
	}

	// Connection drop during exec returns ErrUnknownOutcome (distinct from exit code).
	srv.DropOnMethod("machine.exec", nil)
	if _, err := machines.Exec(ctx, []string{"echo", "hi"}, nil); !errors.Is(err, ErrUnknownOutcome) {
		t.Fatalf("Exec(drop) error = %v, want ErrUnknownOutcome", err)
	}
	if strings.Contains(logBuf.String(), secretEnv) || strings.Contains(logBuf.String(), secretStdin) {
		t.Fatal("slog leaked exec env or stdin")
	}
}

// TestMachinesExecEightMiBRoundTrip verifies that exact 8 MiB stdin and 8 MiB
// stdout succeed with default client options.
func TestMachinesExecEightMiBRoundTrip(t *testing.T) {
	t.Parallel()

	srv, machines := newExecTestEnv(t)
	ctx := context.Background()

	payload := bytes.Repeat([]byte("Z"), MaxExecInputBytes)
	srv.Handle("machine.exec", func(_ context.Context, params json.RawMessage) (any, error) {
		var req struct {
			Input string `json:"input"`
		}
		_ = json.Unmarshal(params, &req)
		raw, err := base64.StdEncoding.DecodeString(req.Input)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"code":      0,
			"stdout":    base64.StdEncoding.EncodeToString(raw),
			"stderr":    "",
			"truncated": false,
			"timed_out": false,
			"ms":        12,
		}, nil
	})

	res, err := machines.Exec(ctx, []string{"cat"}, &ExecOptions{Input: payload})
	if err != nil {
		t.Fatalf("Exec(8 MiB) error = %v", err)
	}
	if len(res.Stdout) != MaxExecInputBytes {
		t.Fatalf("Exec(8 MiB) stdout len = %d, want %d", len(res.Stdout), MaxExecInputBytes)
	}
}
