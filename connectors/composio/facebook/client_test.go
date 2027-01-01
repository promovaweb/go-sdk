package facebook

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// newTestClient creates a [*Client] wired to an httptest server handled by fn.
func newTestClient(t *testing.T, fn http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(fn)
	t.Cleanup(srv.Close)

	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-api-key")),
		composio.WithBaseURL(srv.URL),
	)
	if err != nil {
		t.Fatalf("composio.NewClient: %v", err)
	}
	client, err := NewClient(base)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client
}

// TestNewClientAndOptions verifies client construction and Option validation.
func TestNewClientAndOptions(t *testing.T) {
	t.Parallel()

	if _, err := NewClient(nil); err == nil {
		t.Fatal("expected error for nil base client")
	}

	base, err := composio.NewClient(composio.WithAPIKey(composio.NewSecret("k")))
	if err != nil {
		t.Fatalf("composio.NewClient: %v", err)
	}

	if _, err = NewClient(base, nil); err == nil {
		t.Fatal("expected error for nil option")
	}
	if _, err = NewClient(base, WithVersion("   ")); err == nil {
		t.Fatal("expected error for empty version")
	}
	if _, err = NewClient(base, WithConnectedAccountID("  ")); err == nil {
		t.Fatal("expected error for empty connected account id")
	}
	if _, err = NewClient(base, WithUserID("")); err == nil {
		t.Fatal("expected error for empty user id")
	}

	c, err := NewClient(
		base,
		WithVersion(" 20261229_01 "),
		WithConnectedAccountID(" ca_123 "),
		WithUserID(" usr_456 "),
	)
	if err != nil {
		t.Fatalf("NewClient valid options: %v", err)
	}
	if got := c.Version(); got != "20261229_01" {
		t.Fatalf("Version() = %q, want %q", got, "20261229_01")
	}
	if c.connectedAccountID != "ca_123" || c.userID != "usr_456" {
		t.Fatalf("unexpected defaults: ca=%q user=%q", c.connectedAccountID, c.userID)
	}
}

// TestToolResultDecode verifies decoding raw objects, quoted JSON, and strings.
func TestToolResultDecode(t *testing.T) {
	t.Parallel()

	var dst map[string]string
	if err := (ToolResult{}).Decode(&dst); err == nil {
		t.Fatal("expected error for empty ToolResult")
	}

	res := ToolResult{Data: json.RawMessage(`{"id":"123"}`)}
	if err := res.Decode(&dst); err != nil {
		t.Fatalf("Decode object: %v", err)
	}
	if dst["id"] != "123" {
		t.Fatalf("got id=%q, want 123", dst["id"])
	}

	// JSON object serialized inside a JSON string.
	quoted := ToolResult{Data: json.RawMessage(`"{\"id\":\"456\"}"`)}
	dst = nil
	if err := quoted.Decode(&dst); err != nil {
		t.Fatalf("Decode quoted object: %v", err)
	}
	if dst["id"] != "456" {
		t.Fatalf("got id=%q, want 456", dst["id"])
	}

	// Plain non-JSON string stays as string token.
	var s string
	plain := ToolResult{Data: json.RawMessage(`"hello"`)}
	if err := plain.Decode(&s); err != nil {
		t.Fatalf("Decode plain string: %v", err)
	}
	if s != "hello" {
		t.Fatalf("got %q, want hello", s)
	}
}

// TestClientExecute verifies encoding errors and LogID/Data preservation on failure.
func TestClientExecute(t *testing.T) {
	t.Parallel()

	t.Run("marshal error", func(t *testing.T) {
		t.Parallel()
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			t.Error("server must not be called on marshal error")
		})
		_, _, err := c.execute(context.Background(), SlugCreatePost, math.NaN())
		if err == nil || !strings.Contains(err.Error(), "encode") {
			t.Fatalf("expected marshal error, got %v", err)
		}
	})

	t.Run("provider error preserves LogID and Data", func(t *testing.T) {
		t.Parallel()
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"successful": false,
				"error": "Meta Graph API error: (#190) Error validating access token",
				"log_id": "log_err_1",
				"data": {"error":{"code":190,"error_subcode":463,"type":"OAuthException","fbtrace_id":"trace_1"}}
			}`))
		})
		res, _, err := c.GetPageDetails(context.Background(), GetPageDetailsParams{PageID: "123"})
		if !errors.Is(err, ErrProviderAPI) {
			t.Fatalf("expected ErrProviderAPI, got %v", err)
		}
		if res.LogID != "log_err_1" {
			t.Fatalf("LogID = %q, want log_err_1", res.LogID)
		}
		if len(res.Data) == 0 {
			t.Fatal("expected Data to be preserved on error")
		}
	})
}
