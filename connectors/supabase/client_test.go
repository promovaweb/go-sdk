package supabase

import (
	"errors"
	"net/http"
	"testing"
	"time"
)

// TestManagementClientDefaultsAndIsolation verifies ManagementClient defaults,
// credential isolation, and non-mutation of caller http.Client.
func TestManagementClientDefaultsAndIsolation(t *testing.T) {
	t.Parallel()

	callerHC := &http.Client{Timeout: 5 * time.Second}
	c, err := NewManagementClient(
		WithAccessToken(NewSecret("sbp_valid_token_12345")),
		WithHTTPClient(callerHC),
	)
	if err != nil {
		t.Fatalf("NewManagementClient: %v", err)
	}
	if c.tr.baseURL.String() != defaultManagementBaseURL {
		t.Fatalf("baseURL = %q, want %q", c.tr.baseURL.String(), defaultManagementBaseURL)
	}
	if callerHC.Timeout != 5*time.Second {
		t.Fatal("caller http.Client was mutated")
	}
	if c.Profile == nil || c.Projects == nil || c.Database == nil || c.Functions == nil {
		t.Fatal("expected services to be initialized")
	}

	// Reject project API keys on ManagementClient.
	for _, bad := range []string{"", "   ", "sb_secret_123", "sb_publishable_123"} {
		if _, err := NewManagementClient(WithAccessToken(NewSecret(bad))); err == nil {
			t.Errorf("WithAccessToken(%q) succeeded, want error", bad)
		}
	}
	if _, err := NewManagementClient(WithAuth(nil)); err == nil {
		t.Error("WithAuth(nil) succeeded, want error")
	}
	if _, err := NewManagementClient(nil); err == nil {
		t.Error("NewManagementClient(nil) succeeded, want error")
	}
}

// TestProjectClientsIsolation verifies QueuesClient and FunctionsClient require
// a project URL and project API key, and reject management tokens and API keys
// in UserToken.
func TestProjectClientsIsolation(t *testing.T) {
	t.Parallel()

	if _, err := NewQueuesClient(nil); err == nil {
		t.Error("NewQueuesClient(nil) succeeded, want error")
	}
	if _, err := NewQueuesClient(WithAPIKey(NewSecret("sb_secret_123456"))); err == nil {
		t.Error("NewQueuesClient without URL succeeded, want error")
	}
	if _, err := NewQueuesClient(WithProjectURL("https://demo.supabase.co")); !errors.Is(err, ErrMissingCredentials) {
		t.Errorf("NewQueuesClient without APIKey = %v, want ErrMissingCredentials", err)
	}
	if _, err := NewQueuesClient(WithProjectURL("http://insecure.example.com"), WithAPIKey(NewSecret("sb_secret_123456"))); err == nil {
		t.Error("NewQueuesClient with insecure non-loopback URL succeeded, want error")
	}
	for _, bad := range []string{"", "   ", "sbp_management_token"} {
		if _, err := NewQueuesClient(WithProjectURL("https://demo.supabase.co"), WithAPIKey(NewSecret(bad))); err == nil {
			t.Errorf("WithAPIKey(%q) succeeded, want error", bad)
		}
	}
	for _, bad := range []string{"", "   ", "sb_secret_abc", "sb_publishable_abc", "sbp_abc"} {
		if _, err := NewFunctionsClient(
			WithProjectURL("https://demo.supabase.co"),
			WithAPIKey(NewSecret("sb_publishable_ok")),
			WithUserToken(NewSecret(bad)),
		); err == nil {
			t.Errorf("WithUserToken(%q) succeeded, want error", bad)
		}
	}

	// Valid self-hosted HTTP on loopback and HTTPS on custom domain.
	if _, err := NewQueuesClient(
		WithProjectURL("http://127.0.0.1:54321"),
		WithAPIKey(NewSecret("sb_secret_local_123456")),
		WithUserToken(NewSecret("eyJhbGciOiJIUzI1NiJ9.payload.sig")),
	); err != nil {
		t.Fatalf("NewQueuesClient valid: %v", err)
	}
	if _, err := NewFunctionsClient(
		WithProjectURL("https://supabase.example.com"),
		WithAPIKey(NewSecret("sb_publishable_ok_123456")),
	); err != nil {
		t.Fatalf("NewFunctionsClient valid: %v", err)
	}

	// Direct projectAuth empty key guard.
	pa := projectAuth{}
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://demo.supabase.co/rest/v1/rpc/send", nil)
	if err := pa.Authenticate(t.Context(), req); err == nil {
		t.Error("projectAuth with empty apiKey succeeded, want error")
	}
}
