package asaas

import (
	"errors"
	"testing"
	"time"
)

// TestNewClientFromEnvMissingCredentials proves that NewClientFromEnv returns
// ErrMissingCredentials when ASAAS_API_KEY is unset and no WithAuth option is
// passed.
func TestNewClientFromEnvMissingCredentials(t *testing.T) {
	t.Setenv(envAPIKey, "")
	t.Setenv(envBaseURL, "")
	t.Setenv(envTimeout, "")

	_, err := NewClientFromEnv()
	if !errors.Is(err, ErrMissingCredentials) {
		t.Fatalf("NewClientFromEnv() error = %v, want ErrMissingCredentials", err)
	}
}

// TestNewClientFromEnvReadsAndOverrides proves that NewClientFromEnv loads
// ASAAS_API_KEY, ASAAS_BASE_URL, and ASAAS_TIMEOUT and that explicit Option values
// take precedence over environment variables.
func TestNewClientFromEnvReadsAndOverrides(t *testing.T) {
	t.Setenv(envAPIKey, "env-secret-key")
	t.Setenv(envBaseURL, "https://env.asaas.example/v1")
	t.Setenv(envTimeout, "12s")

	c, err := NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv() error = %v", err)
	}
	if c.baseURL.String() != "https://env.asaas.example/v1" {
		t.Fatalf("baseURL = %q, want env value", c.baseURL.String())
	}
	if c.timeout != 12*time.Second {
		t.Fatalf("timeout = %v, want 12s", c.timeout)
	}

	c2, err := NewClientFromEnv(
		WithBaseURL("https://override.asaas.example/v3"),
		WithTimeout(4*time.Second),
		WithAuth(APIKeyAuth(NewSecret("explicit-key"))),
	)
	if err != nil {
		t.Fatalf("NewClientFromEnv(overrides) error = %v", err)
	}
	if c2.baseURL.String() != "https://override.asaas.example/v3" {
		t.Fatalf("baseURL = %q, want override", c2.baseURL.String())
	}
	if c2.timeout != 4*time.Second {
		t.Fatalf("timeout = %v, want 4s", c2.timeout)
	}
}

// TestNewClientFromEnvInvalidTimeout proves that a malformed ASAAS_TIMEOUT
// environment variable causes NewClientFromEnv to fail with an error.
func TestNewClientFromEnvInvalidTimeout(t *testing.T) {
	t.Setenv(envAPIKey, "env-secret-key")
	t.Setenv(envTimeout, "not-a-duration")

	_, err := NewClientFromEnv()
	if err == nil {
		t.Fatal("NewClientFromEnv() error = nil, want error for invalid ASAAS_TIMEOUT")
	}
}
