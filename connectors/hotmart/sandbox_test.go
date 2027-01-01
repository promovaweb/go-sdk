//go:build sandbox

package hotmart_test

import (
	"context"
	"os"
	"testing"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
)

// TestSandboxUserMe runs an optional smoke check against Hotmart's live
// Sandbox when HOTMART_SANDBOX_CLIENT_ID and HOTMART_SANDBOX_CLIENT_SECRET are
// provided.
func TestSandboxUserMe(t *testing.T) {
	cid := os.Getenv("HOTMART_SANDBOX_CLIENT_ID")
	csec := os.Getenv("HOTMART_SANDBOX_CLIENT_SECRET")
	if cid == "" || csec == "" {
		t.Skip("HOTMART_SANDBOX_CLIENT_ID and HOTMART_SANDBOX_CLIENT_SECRET not set")
	}
	src, err := hotmart.ClientCredentials(hotmart.ClientCredentialsConfig{
		ClientID:     cid,
		ClientSecret: hotmart.NewSecret(csec),
	})
	if err != nil {
		t.Fatalf("ClientCredentials: %v", err)
	}
	client, err := hotmart.NewClient(
		hotmart.WithSandbox(),
		hotmart.WithAuth(hotmart.TokenAuth(src)),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, _, err := client.User.Me(context.Background()); err != nil {
		t.Fatalf("User.Me: %v", err)
	}
}
