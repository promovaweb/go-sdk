package n8n

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// TestNewClientFromEnv verifies loading N8N_BASE_URL, N8N_API_KEY,
// N8N_WEBHOOK_URL, and N8N_TIMEOUT, explicit option precedence, and error cases.
func TestNewClientFromEnv(t *testing.T) {
	t.Run("missing base url", func(t *testing.T) {
		t.Setenv(envBaseURL, "")
		t.Setenv(envAPIKey, "n8n_key_123456")
		t.Setenv(envWebhookURL, "")
		t.Setenv(envTimeout, "")
		if _, err := NewClientFromEnv(); !errors.Is(err, ErrMissingBaseURL) {
			t.Fatalf("err = %v, want ErrMissingBaseURL", err)
		}
	})

	t.Run("missing credentials", func(t *testing.T) {
		t.Setenv(envBaseURL, "https://n8n.example.com")
		t.Setenv(envAPIKey, "")
		t.Setenv(envWebhookURL, "")
		t.Setenv(envTimeout, "")
		if _, err := NewClientFromEnv(); !errors.Is(err, ErrMissingCredentials) {
			t.Fatalf("err = %v, want ErrMissingCredentials", err)
		}
	})

	t.Run("invalid timeout does not quote value", func(t *testing.T) {
		t.Setenv(envBaseURL, "https://n8n.example.com")
		t.Setenv(envAPIKey, "n8n_key_123456")
		t.Setenv(envTimeout, "secret_misplaced_value")
		_, err := NewClientFromEnv()
		if err == nil {
			t.Fatal("expected timeout error")
		}
		if strings.Contains(err.Error(), "secret_misplaced_value") {
			t.Fatalf("timeout error leaked env value: %v", err)
		}
	})

	t.Run("full env and explicit override", func(t *testing.T) {
		t.Setenv(envBaseURL, "https://env.example.com/n8n")
		t.Setenv(envAPIKey, "n8n_env_key_123456")
		t.Setenv(envWebhookURL, "https://hooks.example.com")
		t.Setenv(envTimeout, "15s")

		c, err := NewClientFromEnv(WithTimeout(45 * time.Second))
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v", err)
		}
		if c.baseURL.String() != "https://env.example.com/n8n/api/v1" {
			t.Fatalf("baseURL = %q", c.baseURL.String())
		}
		if c.webhookBaseURL.String() != "https://hooks.example.com" {
			t.Fatalf("webhookBaseURL = %q", c.webhookBaseURL.String())
		}
		if c.timeout != 45*time.Second {
			t.Fatalf("timeout = %v, want 45s", c.timeout)
		}
	})
}
