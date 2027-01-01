package mautic

import (
	"errors"
	"testing"
	"time"
)

// clearMauticEnv clears all MAUTIC_* environment variables for the test.
func clearMauticEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		envBaseURL,
		envAllowInsecureHTTP,
		envUsername,
		envPassword,
		envClientID,
		envClientSecret,
		envAccessToken,
		envTimeout,
	} {
		t.Setenv(k, "")
	}
}

// TestNewClientFromEnv verifies environment-based client configuration.
func TestNewClientFromEnv(t *testing.T) {
	clearMauticEnv(t)

	// Missing base URL.
	if _, err := NewClientFromEnv(); !errors.Is(err, ErrMissingBaseURL) {
		t.Fatalf("err = %v, want ErrMissingBaseURL", err)
	}

	// Base URL present, missing credentials.
	t.Setenv(envBaseURL, "https://mautic.example")
	if _, err := NewClientFromEnv(); !errors.Is(err, ErrMissingCredentials) {
		t.Fatalf("err = %v, want ErrMissingCredentials", err)
	}

	// Invalid MAUTIC_ALLOW_INSECURE_HTTP.
	t.Setenv(envAllowInsecureHTTP, "not-a-bool")
	if _, err := NewClientFromEnv(); err == nil {
		t.Fatal("expected error for invalid MAUTIC_ALLOW_INSECURE_HTTP")
	}
	t.Setenv(envAllowInsecureHTTP, "true")

	// Invalid MAUTIC_TIMEOUT.
	t.Setenv(envTimeout, "not-a-duration")
	if _, err := NewClientFromEnv(); err == nil {
		t.Fatal("expected error for invalid MAUTIC_TIMEOUT")
	}
	t.Setenv(envTimeout, "15s")

	// Basic auth from env + insecure HTTP.
	t.Setenv(envBaseURL, "http://mautic.internal")
	t.Setenv(envUsername, "admin")
	t.Setenv(envPassword, "secret")
	c, err := NewClientFromEnv()
	if err != nil {
		t.Fatalf("basic auth env: %v", err)
	}
	if c.timeout != 15*time.Second || c.baseURL.String() != "http://mautic.internal" {
		t.Fatalf("unexpected client config: timeout=%v base=%s", c.timeout, c.baseURL)
	}

	// OAuth2 client credentials from env.
	clearMauticEnv(t)
	t.Setenv(envBaseURL, "https://mautic.example")
	t.Setenv(envClientID, "cid")
	t.Setenv(envClientSecret, "csec")
	c, err = NewClientFromEnv(WithTimeout(5 * time.Second))
	if err != nil {
		t.Fatalf("oauth2 env: %v", err)
	}
	if c.timeout != 5*time.Second {
		t.Fatalf("timeout = %v, want 5s", c.timeout)
	}

	// Access token from env.
	clearMauticEnv(t)
	t.Setenv(envBaseURL, "https://mautic.example")
	t.Setenv(envAccessToken, "bearer-tok")
	if _, err := NewClientFromEnv(); err != nil {
		t.Fatalf("access token env: %v", err)
	}

	// Explicit WithAuth overrides missing env credentials.
	clearMauticEnv(t)
	if _, err := NewClientFromEnv(
		WithBaseURL("https://mautic.example"),
		WithAuth(BearerAuth(NewSecret("explicit"))),
	); err != nil {
		t.Fatalf("explicit opts: %v", err)
	}
}
