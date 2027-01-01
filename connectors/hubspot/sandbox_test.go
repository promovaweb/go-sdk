//go:build sandbox

package hubspot_test

import (
	"context"
	"os"
	"testing"
	"time"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

// TestSandboxContactsList runs a read-only smoke test against a HubSpot
// developer test account when HUBSPOT_SANDBOX_ACCESS_TOKEN is set.
func TestSandboxContactsList(t *testing.T) {
	token := os.Getenv("HUBSPOT_SANDBOX_ACCESS_TOKEN")
	if token == "" {
		t.Skip("HUBSPOT_SANDBOX_ACCESS_TOKEN not set")
	}

	client, err := hubspot.NewClient(
		hubspot.WithEnvironment(hubspot.Sandbox),
		hubspot.WithAccessToken(hubspot.NewSecret(token)),
		hubspot.WithTimeout(15*time.Second),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	if _, _, err := client.Contacts.List(ctx, hubspot.ObjectListParams{Limit: 1}); err != nil {
		t.Fatalf("Contacts.List() error = %v", err)
	}
}
