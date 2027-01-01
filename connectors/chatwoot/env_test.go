package chatwoot

import (
	"errors"
	"testing"
)

// TestFromEnvConstructors verifies environment variable parsing for all three clients.
func TestFromEnvConstructors(t *testing.T) {
	t.Setenv(envBaseURL, "")
	t.Setenv(envAPIToken, "")
	t.Setenv(envPlatformToken, "")
	t.Setenv(envAuthHeader, "")
	t.Setenv(envTimeout, "")
	t.Setenv(envAllowInsecureHTTP, "")

	if _, err := NewClientFromEnv(); !errors.Is(err, ErrMissingBaseURL) {
		t.Fatalf("want ErrMissingBaseURL, got %v", err)
	}

	t.Setenv(envBaseURL, "https://chat.example.com")
	if _, err := NewClientFromEnv(); !errors.Is(err, ErrMissingCredentials) {
		t.Fatalf("want ErrMissingCredentials, got %v", err)
	}

	t.Setenv(envAPIToken, "app-tok")
	t.Setenv(envPlatformToken, "plat-tok")
	t.Setenv(envTimeout, "15s")
	t.Setenv(envAllowInsecureHTTP, "false")

	if _, err := NewClientFromEnv(); err != nil {
		t.Fatalf("NewClientFromEnv: %v", err)
	}
	if _, err := NewPlatformClientFromEnv(); err != nil {
		t.Fatalf("NewPlatformClientFromEnv: %v", err)
	}
	if _, err := NewPublicClientFromEnv(); err != nil {
		t.Fatalf("NewPublicClientFromEnv: %v", err)
	}

	// Legacy api_key mode.
	t.Setenv(envAuthHeader, "api_key")
	if _, err := NewClientFromEnv(); err != nil {
		t.Fatalf("NewClientFromEnv api_key: %v", err)
	}

	// Insecure HTTP allowed via env.
	t.Setenv(envBaseURL, "http://chatwoot.internal:3000")
	t.Setenv(envAllowInsecureHTTP, "true")
	if _, err := NewPublicClientFromEnv(); err != nil {
		t.Fatalf("NewPublicClientFromEnv insecure http: %v", err)
	}

	// Invalid env values.
	t.Setenv(envAuthHeader, "basic")
	if _, err := NewClientFromEnv(); err == nil {
		t.Fatal("expected error for invalid CHATWOOT_AUTH_HEADER")
	}
	t.Setenv(envAuthHeader, "bearer")

	t.Setenv(envTimeout, "not-a-duration")
	if _, err := NewClientFromEnv(); err == nil {
		t.Fatal("expected error for invalid CHATWOOT_TIMEOUT")
	}
	t.Setenv(envTimeout, "")

	t.Setenv(envAllowInsecureHTTP, "maybe")
	if _, err := NewPublicClientFromEnv(); err == nil {
		t.Fatal("expected error for invalid CHATWOOT_ALLOW_INSECURE_HTTP")
	}
}
