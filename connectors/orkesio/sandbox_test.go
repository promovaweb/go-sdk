//go:build sandbox

package orkesio_test

import (
	"context"
	"os"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
)

// TestSandboxStatus verifies public server status against a live Orkesio URL when configured.
func TestSandboxStatus(t *testing.T) {
	baseURL := os.Getenv("ORKESIO_BASE_URL")
	if baseURL == "" {
		t.Skip("set ORKESIO_BASE_URL to run live tests")
	}
	client, err := orkesio.NewClient(orkesio.WithBaseURL(baseURL))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	st, _, err := client.Server.Status(context.Background())
	if err != nil {
		t.Fatalf("Server.Status: %v", err)
	}
	t.Logf("server status: %q", st.Status)
}
