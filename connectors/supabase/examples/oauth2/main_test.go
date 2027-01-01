package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
	"github.com/promovaweb/go-sdk/connectors/supabase/supabasetest"
)

// TestRunOAuth2 verifies the oauth2 example against local fake servers.
func TestRunOAuth2(t *testing.T) {
	t.Parallel()

	tokSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"sbp_oauth_tok_123","token_type":"Bearer","expires_in":3600}`))
	}))
	defer tokSrv.Close()

	apiSrv := supabasetest.NewServer(supabasetest.WithManagementToken("sbp_oauth_tok_123"))
	defer apiSrv.Close()
	apiSrv.SeedProject(supabase.ProjectWithDatabaseResponse{ID: "abcdefghijklmnopqrst", Name: "OAuthDemo"})

	var buf bytes.Buffer
	if err := run(context.Background(), tokSrv.URL, apiSrv.URL(), "cid", supabase.NewSecret("csec_123456"), &buf); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(buf.String(), "projects=1") {
		t.Fatalf("unexpected output: %q", buf.String())
	}
}
