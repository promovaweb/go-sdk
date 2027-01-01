package supabase

import (
	"errors"
	"testing"
	"time"
)

// TestNewManagementClientFromEnv verifies environment variable parsing and
// option precedence for ManagementClient.
func TestNewManagementClientFromEnv(t *testing.T) {
	t.Setenv(envAccessToken, "")
	t.Setenv(envManagementBaseURL, "")
	t.Setenv(envTimeout, "")

	if _, err := NewManagementClientFromEnv(); !errors.Is(err, ErrMissingCredentials) {
		t.Fatalf("missing creds = %v, want ErrMissingCredentials", err)
	}

	t.Setenv(envAccessToken, "sbp_env_token_123456")
	t.Setenv(envManagementBaseURL, "http://127.0.0.1:8080")
	t.Setenv(envTimeout, "15s")

	c, err := NewManagementClientFromEnv()
	if err != nil {
		t.Fatalf("NewManagementClientFromEnv: %v", err)
	}
	if c.tr.baseURL.String() != "http://127.0.0.1:8080" || c.tr.timeout != 15*time.Second {
		t.Fatalf("unexpected config: base=%s timeout=%v", c.tr.baseURL, c.tr.timeout)
	}

	// Explicit option overrides env.
	c2, err := NewManagementClientFromEnv(WithTimeout(3 * time.Second))
	if err != nil || c2.tr.timeout != 3*time.Second {
		t.Fatalf("override timeout = %v, %v", c2, err)
	}

	// Invalid timeout error hides value.
	t.Setenv(envTimeout, "bad_duration")
	if _, err := NewManagementClientFromEnv(); err == nil {
		t.Fatal("expected invalid timeout error")
	}

	// Invalid option error propagates.
	t.Setenv(envTimeout, "")
	if _, err := NewManagementClientFromEnv(WithBaseURL("ftp://bad")); err == nil {
		t.Fatal("expected invalid base url error")
	}
}

// TestProjectClientsFromEnv verifies NewQueuesClientFromEnv and
// NewFunctionsClientFromEnv.
func TestProjectClientsFromEnv(t *testing.T) {
	t.Setenv(envProjectURL, "http://127.0.0.1:54321")
	t.Setenv(envAPIKey, "sb_secret_env_key_123456")
	t.Setenv(envUserToken, "eyJ.user.jwt")
	t.Setenv(envTimeout, "12s")

	q, err := NewQueuesClientFromEnv()
	if err != nil || q.tr.timeout != 12*time.Second {
		t.Fatalf("NewQueuesClientFromEnv = %v, %v", q, err)
	}
	f, err := NewFunctionsClientFromEnv()
	if err != nil || f.tr.timeout != 12*time.Second {
		t.Fatalf("NewFunctionsClientFromEnv = %v, %v", f, err)
	}

	t.Setenv(envTimeout, "not-a-duration")
	if _, err := NewQueuesClientFromEnv(); err == nil {
		t.Fatal("expected invalid timeout error for queues")
	}
	if _, err := NewFunctionsClientFromEnv(); err == nil {
		t.Fatal("expected invalid timeout error for functions")
	}
}
