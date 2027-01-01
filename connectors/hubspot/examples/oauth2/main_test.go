package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
	"github.com/promovaweb/go-sdk/connectors/hubspot/hubspottest"
)

// TestOAuth2Example verifies the OAuth 2.0 refresh-token example against hubspottest.
func TestOAuth2Example(t *testing.T) {
	srv := hubspottest.NewServer(t, hubspottest.WithAccessToken(hubspot.NewSecret("oauth-access-token-123")))
	srv.AddObject("contacts", hubspot.Object{ID: "501"})
	srv.HandleFunc("POST /oauth/v1/token", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "oauth-access-token-123",
			"refresh_token": "oauth-refresh-token-123",
			"token_type":    "bearer",
			"expires_in":    1800,
		})
	})

	t.Setenv("HUBSPOT_BASE_URL", srv.URL())
	t.Setenv("HUBSPOT_CLIENT_ID", "client-123")
	t.Setenv("HUBSPOT_CLIENT_SECRET", "client-secret-123")
	t.Setenv("HUBSPOT_REFRESH_TOKEN", "oauth-refresh-token-123")

	var buf bytes.Buffer
	if err := run(context.Background(), &buf); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if !strings.Contains(buf.String(), "contacts: 1") {
		t.Fatalf("unexpected output: %q", buf.String())
	}
}
