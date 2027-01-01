package herdrcore_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
	"github.com/promovaweb/go-sdk/connectors/herdr/herdrcoretest"
)

// TestAllErrorKindsAndSentinels verifies that every data.kind declared in the
// herdr-core OpenRPC contract maps to its corresponding sentinel and that
// unknown future kinds are preserved cleanly in CoreError.Kind.
func TestAllErrorKindsAndSentinels(t *testing.T) {
	t.Parallel()

	cases := []struct {
		kind     herdrcore.ErrorKind
		sentinel error
	}{
		{herdrcore.KindAlreadyAdded, herdrcore.ErrAlreadyAdded},
		{herdrcore.KindBlocked, herdrcore.ErrBlocked},
		{herdrcore.KindCancelled, herdrcore.ErrCancelled},
		{herdrcore.KindConfig, herdrcore.ErrConfig},
		{herdrcore.KindConflict, herdrcore.ErrConflict},
		{herdrcore.KindEditFailed, herdrcore.ErrEditFailed},
		{herdrcore.KindFinished, herdrcore.ErrFinished},
		{herdrcore.KindHCMissing, herdrcore.ErrHCMissing},
		{herdrcore.KindIncompatible, herdrcore.ErrIncompatible},
		{herdrcore.KindInternal, herdrcore.ErrInternal},
		{herdrcore.KindInvalidParams, herdrcore.ErrInvalidParams},
		{herdrcore.KindInvalidTemplate, herdrcore.ErrInvalidTemplate},
		{herdrcore.KindIO, herdrcore.ErrIO},
		{herdrcore.KindLive, herdrcore.ErrLive},
		{herdrcore.KindMachineUnknown, herdrcore.ErrMachineUnknown},
		{herdrcore.KindNameTaken, herdrcore.ErrNameTaken},
		{herdrcore.KindNeedsFramed, herdrcore.ErrNeedsFramed},
		{herdrcore.KindNeedsTarget, herdrcore.ErrNeedsTarget},
		{herdrcore.KindNeedsUpdate, herdrcore.ErrNeedsUpdate},
		{herdrcore.KindNotFound, herdrcore.ErrNotFound},
		{herdrcore.KindNotText, herdrcore.ErrNotText},
		{herdrcore.KindSpawnFailed, herdrcore.ErrSpawnFailed},
		{herdrcore.KindStatusMismatch, herdrcore.ErrStatusMismatch},
		{herdrcore.KindUnavailable, herdrcore.ErrUnavailable},
		{herdrcore.KindUnreachable, herdrcore.ErrUnreachable},
		{herdrcore.KindUnsupportedGeneration, herdrcore.ErrUnsupportedGeneration},
	}

	for _, tc := range cases {
		t.Run(string(tc.kind), func(t *testing.T) {
			t.Parallel()
			srv := herdrcoretest.NewServer(t)
			srv.SetError("terminal.get", tc.kind, "simulated failure")
			client, err := srv.Client(t)
			if err != nil {
				t.Fatalf("srv.Client() error = %v", err)
			}

			_, err = client.Terminals.Get(context.Background(), "t1", nil)
			if !errors.Is(err, tc.sentinel) {
				t.Fatalf("kind %q error = %v, want %v", tc.kind, err, tc.sentinel)
			}
			if tc.kind != herdrcore.KindUnsupportedGeneration {
				var coreErr *herdrcore.CoreError
				if !errors.As(err, &coreErr) {
					t.Fatalf("kind %q: errors.As(CoreError) = false", tc.kind)
				}
				if coreErr.Kind != tc.kind {
					t.Fatalf("CoreError.Kind = %q, want %q", coreErr.Kind, tc.kind)
				}
			}
		})
	}

	t.Run("future_unknown_kind", func(t *testing.T) {
		t.Parallel()
		srv := herdrcoretest.NewServer(t)
		srv.SetError("terminal.get", herdrcore.ErrorKind("quota_exceeded_v2"), "too many terminals")
		client, err := srv.Client(t)
		if err != nil {
			t.Fatalf("srv.Client() error = %v", err)
		}

		_, err = client.Terminals.Get(context.Background(), "t1", nil)
		var coreErr *herdrcore.CoreError
		if !errors.As(err, &coreErr) {
			t.Fatalf("errors.As(CoreError) = false for %v", err)
		}
		if coreErr.Kind != herdrcore.ErrorKind("quota_exceeded_v2") {
			t.Fatalf("CoreError.Kind = %q, want %q", coreErr.Kind, "quota_exceeded_v2")
		}
	})
}

// TestMutatingDropReturnsUnknownOutcomeAndNeverRetries verifies that dropping
// the connection mid-write returns ErrUnknownOutcome (and ErrConnectionLost)
// and that the mutating call is sent exactly once without automatic retry.
func TestMutatingDropReturnsUnknownOutcomeAndNeverRetries(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t)
	client, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}
	if err = client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error = %v", err)
	}

	srv.DropOn("terminal.run")
	_, err = client.Terminals.Run(context.Background(), &herdrcore.RunOptions{
		Argv: []string{"echo", "once"},
	})
	if !errors.Is(err, herdrcore.ErrUnknownOutcome) {
		t.Fatalf("mid-write drop error = %v, want ErrUnknownOutcome", err)
	}
	if !errors.Is(err, herdrcore.ErrConnectionLost) {
		t.Fatalf("mid-write drop error = %v, want ErrConnectionLost too", err)
	}

	var runCalls int
	for _, m := range srv.Calls() {
		if m == "terminal.run" {
			runCalls++
		}
	}
	if runCalls != 1 {
		t.Fatalf("terminal.run call count = %d, want 1 (must never auto-retry)", runCalls)
	}
}

// TestReadDropReturnsConnectionLostNotUnknownOutcome verifies that dropping a
// read-only call returns ErrConnectionLost and not ErrUnknownOutcome.
func TestReadDropReturnsConnectionLostNotUnknownOutcome(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t)
	client, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}
	if err = client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error = %v", err)
	}

	srv.DropOn("terminal.list")
	_, err = client.Terminals.List(context.Background(), nil)
	if !errors.Is(err, herdrcore.ErrConnectionLost) {
		t.Fatalf("read drop error = %v, want ErrConnectionLost", err)
	}
	if errors.Is(err, herdrcore.ErrUnknownOutcome) {
		t.Fatalf("read drop error should not match ErrUnknownOutcome: %v", err)
	}
}

// TestSecretsNotLoggedOrInErrors verifies that env values in RunOptions /
// RestartOptions and text sent via Terminals.Send never appear in slog output
// or returned errors.
func TestSecretsNotLoggedOrInErrors(t *testing.T) {
	t.Parallel()

	const secretEnv = "SUPER_SECRET_API_TOKEN_987654"
	const secretText = "SENSITIVE_PROMPT_TEXT_123456"

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	srv := herdrcoretest.NewServer(t)
	srv.SetError("terminal.run", herdrcore.KindSpawnFailed, "spawn failed")
	srv.SetError("terminal.send", herdrcore.KindBlocked, "terminal is blocked")

	client, err := srv.Client(t, herdrcore.WithLogger(logger))
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}

	runOpts := herdrcore.RunOptions{
		Argv: []string{"sh"},
		Env:  map[string]string{"API_KEY": secretEnv},
	}
	logger.Debug("inspect run opts", slog.Any("opts", runOpts))
	if strings.Contains(runOpts.String(), secretEnv) {
		t.Fatalf("RunOptions.String() leaked secret env")
	}

	restartOpts := herdrcore.RestartOptions{
		Environment: map[string]string{"PATH": "/usr/bin", "TOKEN": secretEnv},
	}
	logger.Debug("inspect restart opts", slog.Any("opts", restartOpts))
	if strings.Contains(restartOpts.String(), secretEnv) {
		t.Fatalf("RestartOptions.String() leaked secret env")
	}

	_, runErr := client.Terminals.Run(context.Background(), &runOpts)
	if runErr == nil || strings.Contains(runErr.Error(), secretEnv) {
		t.Fatalf("Run() error = %v, must not contain secret env", runErr)
	}

	_, sendErr := client.Terminals.Send(context.Background(), "t1", secretText, nil)
	if sendErr == nil || strings.Contains(sendErr.Error(), secretText) {
		t.Fatalf("Send() error = %v, must not contain sent text", sendErr)
	}

	if strings.Contains(logBuf.String(), secretEnv) {
		t.Fatalf("slog output leaked secret env: %s", logBuf.String())
	}
	if strings.Contains(logBuf.String(), secretText) {
		t.Fatalf("slog output leaked sent text: %s", logBuf.String())
	}
}

// TestErrorFormattingAndHelpers exercises Error() and Unwrap() on CoreError,
// ProtocolVersionError, and UnknownOutcomeError plus nil receivers.
func TestErrorFormattingAndHelpers(t *testing.T) {
	t.Parallel()

	var nilCore *herdrcore.CoreError
	if nilCore.Error() != "<nil>" || nilCore.Unwrap() != nil {
		t.Fatalf("nil CoreError = %q, %v", nilCore.Error(), nilCore.Unwrap())
	}
	ceHint := &herdrcore.CoreError{Method: "terminal.rm", Code: -32000, Kind: herdrcore.KindLive, Message: "still live", Hint: "kill first"}
	if !strings.Contains(ceHint.Error(), "kill first") || !errors.Is(ceHint, herdrcore.ErrLive) {
		t.Fatalf("CoreError with hint = %q", ceHint.Error())
	}
	ceCode := &herdrcore.CoreError{Code: -32601, Message: "method not found"}
	if !errors.Is(ceCode, herdrcore.ErrMethodNotSupported) || !strings.Contains(ceCode.Error(), "-32601") {
		t.Fatalf("CoreError -32601 = %q, unwrap=%v", ceCode.Error(), ceCode.Unwrap())
	}

	var nilPVE *herdrcore.ProtocolVersionError
	if nilPVE.Error() != "<nil>" || nilPVE.Unwrap() != nil {
		t.Fatalf("nil ProtocolVersionError = %q, %v", nilPVE.Error(), nilPVE.Unwrap())
	}
	pveGen := &herdrcore.ProtocolVersionError{FoundGeneration: 2, RequiredGeneration: 1, ServerVersion: "2.0.0"}
	if !strings.Contains(pveGen.Error(), "2.0.0") || !errors.Is(pveGen, herdrcore.ErrUnsupportedGeneration) {
		t.Fatalf("ProtocolVersionError gen = %q", pveGen.Error())
	}
	pveMethod := &herdrcore.ProtocolVersionError{RequiredGeneration: 1, Method: "doc.get"}
	if !strings.Contains(pveMethod.Error(), "doc.get") || !errors.Is(pveMethod, herdrcore.ErrMethodNotSupported) {
		t.Fatalf("ProtocolVersionError method = %q", pveMethod.Error())
	}

	var nilUOE *herdrcore.UnknownOutcomeError
	if nilUOE.Error() != "<nil>" || nilUOE.Unwrap() != nil {
		t.Fatalf("nil UnknownOutcomeError = %q, %v", nilUOE.Error(), nilUOE.Unwrap())
	}
	uoe := &herdrcore.UnknownOutcomeError{Method: "terminal.send"}
	if !errors.Is(uoe, herdrcore.ErrUnknownOutcome) || !strings.Contains(uoe.Error(), "terminal.send") {
		t.Fatalf("UnknownOutcomeError = %q", uoe.Error())
	}
}
