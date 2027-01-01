package metaads

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
)

// newTestClient constructs a Meta Ads Client backed by srv for tests.
func newTestClient(t *testing.T, srv *composiotest.Server) *Client {
	t.Helper()
	c, err := NewClient(srv.Client())
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

// TestNewClientAndOptions verifies client construction and option validation.
func TestNewClientAndOptions(t *testing.T) {
	srv := composiotest.NewServer(t)

	if _, err := NewClient(nil); err == nil {
		t.Fatal("expected error for nil base client")
	}
	base := srv.Client()
	if _, err := NewClient(base, nil); err == nil {
		t.Fatal("expected error for nil option")
	}
	if _, err := NewClient(base, WithVersion("   ")); err == nil {
		t.Fatal("expected error for empty version")
	}
	if _, err := NewClient(base, WithConnectedAccountID("  ")); err == nil {
		t.Fatal("expected error for empty connected account id")
	}
	if _, err := NewClient(base, WithUserID("  ")); err == nil {
		t.Fatal("expected error for empty user id")
	}

	c, err := NewClient(base,
		WithVersion(" 20261230_99 "),
		WithConnectedAccountID(" ca_meta "),
		WithUserID(" usr_meta "),
	)
	if err != nil {
		t.Fatalf("NewClient valid options: %v", err)
	}
	if got := c.Version(); got != "20261230_99" {
		t.Fatalf("Version() = %q, want 20261230_99", got)
	}
	if c.connectedAccountID != "ca_meta" || c.userID != "usr_meta" {
		t.Fatalf("unexpected ids: %q %q", c.connectedAccountID, c.userID)
	}
}

// TestNewClientFromEnv verifies environment defaults and option overrides.
func TestNewClientFromEnv(t *testing.T) {
	t.Setenv("COMPOSIO_API_KEY", "")
	if _, err := NewClientFromEnv(); err == nil {
		t.Fatal("expected error when COMPOSIO_API_KEY is missing")
	}

	srv := composiotest.NewServer(t)
	t.Setenv("COMPOSIO_API_KEY", "env-key")
	t.Setenv("COMPOSIO_BASE_URL", srv.URL())
	t.Setenv("COMPOSIO_METAADS_CONNECTED_ACCOUNT_ID", "ca_env")
	t.Setenv("COMPOSIO_METAADS_USER_ID", "usr_env")
	t.Setenv("COMPOSIO_METAADS_VERSION", "20261230_02")

	c, err := NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv: %v", err)
	}
	if c.connectedAccountID != "ca_env" || c.userID != "usr_env" || c.Version() != "20261230_02" {
		t.Fatalf("env defaults not applied: %q %q %q", c.connectedAccountID, c.userID, c.Version())
	}

	c2, err := NewClientFromEnv(WithVersion("20261230_03"), WithConnectedAccountID("ca_opt"))
	if err != nil {
		t.Fatalf("NewClientFromEnv override: %v", err)
	}
	if c2.Version() != "20261230_03" || c2.connectedAccountID != "ca_opt" {
		t.Fatalf("override failed: %q %q", c2.Version(), c2.connectedAccountID)
	}
}

// TestToolResultDecodeAndExecute covers ToolResult.Decode, unwrapToolData, and execute errors.
func TestToolResultDecodeAndExecute(t *testing.T) {
	var dst map[string]any
	if err := (ToolResult{}).Decode(&dst); err == nil {
		t.Fatal("expected error on empty ToolResult")
	}
	if err := (ToolResult{Data: json.RawMessage(`"{\"id\":\"123\"}"`)}).Decode(&dst); err != nil {
		t.Fatalf("Decode string-wrapped JSON: %v", err)
	}
	if dst["id"] != "123" {
		t.Fatalf("unexpected decoded id: %v", dst["id"])
	}
	if got := unwrapToolData(json.RawMessage(`"plain"`)); string(got) != `"plain"` {
		t.Fatalf("unexpected unwrapToolData plain: %s", got)
	}

	srv := composiotest.NewServer(t)
	c := newTestClient(t, srv)
	if _, _, err := c.execute(context.Background(), SlugGetObject, make(chan int)); err == nil {
		t.Fatal("expected marshal error for unsupported arg type")
	}

	srv.HandleFunc("POST /api/v3.1/tools/execute/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":false,"log_id":"log_err","error":"Rate limit reached","data":{"error":{"code":17,"status":"429"}}}`))
	})
	tr, _, err := c.GetObject(context.Background(), GetObjectParams{ObjectID: "123"})
	if err == nil {
		t.Fatal("expected provider error")
	}
	if tr.LogID != "log_err" {
		t.Fatalf("expected LogID preserved on error, got %q", tr.LogID)
	}
	if !errors.Is(err, ErrProviderAPI) || !errors.Is(err, composio.ErrProviderError) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
}

// TestErrorClassificationAndFormatting exercises ProviderError and classifyError branches.
func TestErrorClassificationAndFormatting(t *testing.T) {
	// Non-ToolExecutionError passes through unchanged.
	plain := errors.New("plain error")
	if got := classifyError(plain); !errors.Is(got, plain) {
		t.Fatalf("expected plain error unchanged, got %v", got)
	}

	// Composio platform errors stay untouched.
	platErr := &composio.ToolExecutionError{
		ToolSlug: SlugGetObject,
		Message:  "connected account not found",
	}
	if got := classifyError(platErr); !errors.Is(got, platErr) {
		t.Fatalf("expected platform error untouched, got %v", got)
	}

	// Non-provider generic tool error stays untouched.
	genericErr := &composio.ToolExecutionError{
		ToolSlug: SlugGetObject,
		Message:  "unexpected internal failure",
	}
	if got := classifyError(genericErr); !errors.Is(got, genericErr) {
		t.Fatalf("expected generic error untouched, got %v", got)
	}

	// Provider error with status_code and error.status and numeric code -> status inference.
	p1 := classifyError(&composio.ToolExecutionError{
		ToolSlug: SlugGetObject,
		LogID:    "log_1",
		Message:  "rate limit exceeded\nwith\tcontrols",
		Data:     json.RawMessage(`{"error":{"code":"429","status":"TOO_MANY_REQUESTS"}}`),
	})
	var pe *ProviderError
	if !errors.As(p1, &pe) || pe.Status != 429 || pe.Code != "429" {
		t.Fatalf("unexpected ProviderError p1: %#v", p1)
	}
	if pe.Unwrap() == nil {
		t.Fatal("expected non-nil Unwrap")
	}
	if (*ProviderError)(nil).Unwrap() != nil {
		t.Fatal("expected nil Unwrap on nil receiver")
	}

	// Status-only branch, empty slug branch, and truncation branch.
	p2 := &ProviderError{
		Status:  503,
		Message: strings.Repeat("á", 400),
		LogID:   "log_long_id",
	}
	msg := p2.Error()
	if !strings.Contains(msg, "tool failed [metaads 503]") || len(msg) > maxErrorStringBytes {
		t.Fatalf("unexpected formatted error: len=%d msg=%q", len(msg), msg)
	}

	// Additional classifyError branches: status_code, error.status fallback, ProviderCode/ProviderStatus.
	p3 := classifyError(&composio.ToolExecutionError{
		ToolSlug:       SlugGetObject,
		Message:        "forbidden",
		Data:           json.RawMessage(`{"status_code":403,"error":{"status":"FORBIDDEN"}}`),
		ProviderStatus: 403,
	})
	if !errors.As(p3, &pe) || pe.Status != 403 || pe.Code != "FORBIDDEN" {
		t.Fatalf("unexpected ProviderError p3: %#v", p3)
	}
	p4 := classifyError(&composio.ToolExecutionError{
		ToolSlug:       SlugGetObject,
		Message:        "provider fail",
		ProviderCode:   "OAuthException",
		ProviderStatus: 400,
	})
	if !errors.As(p4, &pe) || pe.Code != "OAuthException" || pe.Status != 400 {
		t.Fatalf("unexpected ProviderError p4: %#v", p4)
	}

	// parseJSONScalar and sanitizeErrorText edge cases.
	if got := parseJSONScalar(json.RawMessage(`null`)); got != "" {
		t.Fatalf("expected empty for null, got %q", got)
	}
	if got := parseJSONScalar(json.RawMessage(`190`)); got != "190" {
		t.Fatalf("expected 190, got %q", got)
	}
	if got := sanitizeErrorText("a  b\r\n\tc"); got != "a b c" {
		t.Fatalf("unexpected sanitizeErrorText: %q", got)
	}
}
