package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
	"github.com/promovaweb/go-sdk/connectors/supabase/supabasetest"
)

// TestRunBasic verifies the basic example against supabasetest.Server.
func TestRunBasic(t *testing.T) {
	srv := supabasetest.NewServer(supabasetest.WithManagementToken("sbp_basic_example_tok"))
	defer srv.Close()
	srv.SeedProject(supabase.ProjectWithDatabaseResponse{ID: "abcdefghijklmnopqrst", Name: "Demo"})

	t.Setenv("SUPABASE_ACCESS_TOKEN", "sbp_basic_example_tok")
	t.Setenv("SUPABASE_MANAGEMENT_BASE_URL", srv.URL())

	var buf bytes.Buffer
	if err := run(context.Background(), &buf); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(buf.String(), "abcdefghijklmnopqrst Demo") {
		t.Fatalf("unexpected output: %q", buf.String())
	}
}
