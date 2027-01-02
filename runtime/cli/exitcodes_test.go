// Tests for exit code uniqueness, descriptions and error classification.
package cli_test

import (
	"errors"
	"os"
	"testing"

	"github.com/promovaweb/go-sdk/runtime/cli"
)

func TestExitCodesUniqueAndDescribed(t *testing.T) {
	if cli.ExitSuccess != 0 {
		t.Fatalf("expected ExitSuccess=0, got %d", cli.ExitSuccess)
	}

	expected := map[string]cli.ExitCode{
		"SUCCESS":        cli.ExitSuccess,
		"GENERIC_ERROR":  cli.ExitGenericError,
		"USAGE":          cli.ExitUsage,
		"CONFIG":         cli.ExitConfig,
		"CREDENTIALS":    cli.ExitCredentials,
		"NETWORK_OR_API": cli.ExitNetworkOrAPI,
		"NOT_FOUND":      cli.ExitNotFound,
		"PERMISSION":     cli.ExitPermission,
		"NO_TTY":         cli.ExitNoTTY,
		"MCP":            cli.ExitMCP,
		"SERVER":         cli.ExitServer,
		"AUTH":           cli.ExitAuth,
		"INTERRUPTED":    cli.ExitInterrupted,
	}

	seen := map[cli.ExitCode]bool{}
	for name, code := range expected {
		if seen[code] {
			t.Fatalf("duplicate exit code %d", code)
		}
		seen[code] = true
		if got := cli.ExitCodeName(code); got != name {
			t.Fatalf("ExitCodeName(%d) = %q, want %q", code, got, name)
		}
	}

	descs := cli.ExitCodeDescriptions()
	if len(descs) != len(expected) {
		t.Fatalf("ExitCodeDescriptions() has %d entries, want %d", len(descs), len(expected))
	}
	if got := cli.ExitCodeName(cli.ExitCode(99)); got != "UNKNOWN" {
		t.Fatalf("ExitCodeName(99) = %q, want UNKNOWN", got)
	}
}

func TestErrorAndClassifyFSError(t *testing.T) {
	err := cli.ErrCredentials("missing", map[string]any{"name": "x"})
	j := err.ToJSON()
	if j.Code != cli.ExitCredentials || j.Name != "CREDENTIALS" || j.Message != "missing" || j.Details["name"] != "x" {
		t.Fatalf("unexpected ErrorJSON: %+v", j)
	}

	perm := cli.ClassifyFSError(os.ErrPermission, cli.ExitConfig, "read")
	if perm.Code != cli.ExitPermission {
		t.Fatalf("expected ExitPermission, got %d", perm.Code)
	}
	nf := cli.ClassifyFSError(os.ErrNotExist, cli.ExitConfig, "read")
	if nf.Code != cli.ExitNotFound {
		t.Fatalf("expected ExitNotFound, got %d", nf.Code)
	}
	other := cli.ClassifyFSError(errors.New("boom"), cli.ExitConfig, "read")
	if other.Code != cli.ExitConfig {
		t.Fatalf("expected ExitConfig, got %d", other.Code)
	}
}
