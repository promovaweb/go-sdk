package slack

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
)

// newTestClient constructs a Slack Client backed by srv for tests.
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
		WithVersion(" 20261211_99 "),
		WithConnectedAccountID(" ca_123 "),
		WithUserID(" usr_456 "),
	)
	if err != nil {
		t.Fatalf("NewClient valid options: %v", err)
	}
	if got := c.Version(); got != "20261211_99" {
		t.Fatalf("Version() = %q, want 20261211_99", got)
	}
	if c.connectedAccountID != "ca_123" || c.userID != "usr_456" {
		t.Fatalf("unexpected ids: account=%q user=%q", c.connectedAccountID, c.userID)
	}
}

// TestNewClientFromEnv verifies environment defaults and explicit option overrides.
func TestNewClientFromEnv(t *testing.T) {
	t.Setenv("COMPOSIO_API_KEY", "")
	if _, err := NewClientFromEnv(); err == nil {
		t.Fatal("expected error when COMPOSIO_API_KEY is missing")
	}

	srv := composiotest.NewServer(t)

	t.Setenv("COMPOSIO_API_KEY", "env-key")
	t.Setenv("COMPOSIO_BASE_URL", srv.URL())
	t.Setenv("COMPOSIO_SLACK_CONNECTED_ACCOUNT_ID", "ca_env")
	t.Setenv("COMPOSIO_SLACK_USER_ID", "usr_env")
	t.Setenv("COMPOSIO_SLACK_VERSION", "20261211_02")

	c, err := NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv: %v", err)
	}
	if c.connectedAccountID != "ca_env" || c.userID != "usr_env" || c.Version() != "20261211_02" {
		t.Fatalf("env defaults not applied: %q %q %q", c.connectedAccountID, c.userID, c.Version())
	}

	// Explicit options override environment variables.
	c2, err := NewClientFromEnv(WithVersion("20261211_03"), WithConnectedAccountID("ca_opt"))
	if err != nil {
		t.Fatalf("NewClientFromEnv override: %v", err)
	}
	if c2.Version() != "20261211_03" || c2.connectedAccountID != "ca_opt" {
		t.Fatalf("explicit option did not override env: %q %q", c2.Version(), c2.connectedAccountID)
	}
}

// TestToolResultDecodeAndExecute verifies ToolResult.Decode and execute error paths.
func TestToolResultDecodeAndExecute(t *testing.T) {
	var dst map[string]any
	if err := (ToolResult{}).Decode(&dst); err == nil {
		t.Fatal("expected error on empty ToolResult")
	}

	trObj := ToolResult{Data: json.RawMessage(`{"ok":true}`)}
	if err := trObj.Decode(&dst); err != nil || dst["ok"] != true {
		t.Fatalf("Decode object failed: err=%v dst=%v", err, dst)
	}

	trStr := ToolResult{Data: json.RawMessage(`"{\"ok\":true}"`)}
	dst = nil
	if err := trStr.Decode(&dst); err != nil || dst["ok"] != true {
		t.Fatalf("Decode quoted JSON failed: err=%v dst=%v", err, dst)
	}

	// Quoted plain string stays as raw JSON string.
	var plain string
	trPlain := ToolResult{Data: json.RawMessage(`"hello"`)}
	if err := trPlain.Decode(&plain); err != nil || plain != "hello" {
		t.Fatalf("Decode plain quoted string failed: err=%v plain=%q", err, plain)
	}

	srv := composiotest.NewServer(t)
	c := newTestClient(t, srv)

	// Marshal error path in execute.
	if _, _, err := c.execute(context.Background(), SlugWhoAmI, func() {}); err == nil {
		t.Fatal("expected marshal error for func argument")
	}
}

// TestProviderErrorAndClassifyError verifies Slack error classification and formatting.
func TestProviderErrorAndClassifyError(t *testing.T) {
	// Direct ProviderError formatting, Unwrap, Is.
	var nilPE *ProviderError
	if nilPE.Unwrap() != nil {
		t.Fatal("nil ProviderError.Unwrap should return nil")
	}
	baseToolErr := &composio.ToolExecutionError{ToolSlug: SlugSendMessage, LogID: "log_1", Message: "channel_not_found"}
	pe := &ProviderError{
		ToolSlug: SlugSendMessage,
		LogID:    "log_1",
		Message:  "channel_not_found\n\twith control",
		Code:     "channel_not_found",
		Status:   404,
		Err:      baseToolErr,
	}
	if !errors.Is(pe, ErrProviderAPI) || !errors.Is(pe, composio.ErrProviderError) {
		t.Fatal("ProviderError.Is did not match expected sentinels")
	}
	if !errors.Is(pe.Unwrap(), baseToolErr) {
		t.Fatal("ProviderError.Unwrap did not return underlying ToolExecutionError")
	}
	msg := pe.Error()
	if strings.ContainsAny(msg, "\n\t") || !strings.Contains(msg, "channel_not_found") || !strings.Contains(msg, "log_id=log_1") {
		t.Fatalf("unexpected ProviderError.Error(): %q", msg)
	}

	// No slug, status only, no code, no log_id.
	peStatus := &ProviderError{Status: 429, Message: "too many requests"}
	if got := peStatus.Error(); !strings.Contains(got, "tool failed [slack 429]") {
		t.Fatalf("unexpected status-only error: %q", got)
	}

	// Long UTF-8 message truncation preserves valid UTF-8 and keeps log_id suffix.
	longMsg := strings.Repeat("áéíóú ", 120)
	peLong := &ProviderError{
		ToolSlug: SlugSendMessage,
		LogID:    "log_long_123",
		Message:  longMsg,
	}
	gotLong := peLong.Error()
	if len(gotLong) > maxErrorStringBytes || !strings.HasSuffix(gotLong, "(log_id=log_long_123)") {
		t.Fatalf("unexpected truncated error (len=%d): %q", len(gotLong), gotLong)
	}

	// Non-ToolExecutionError passes through untouched.
	plainErr := errors.New("plain error")
	if !errors.Is(classifyError(plainErr), plainErr) {
		t.Fatal("plain error should not be wrapped")
	}

	// Composio platform hint stays ToolExecutionError.
	platformErr := &composio.ToolExecutionError{
		ToolSlug: SlugSendMessage,
		Message:  "connected account not found",
	}
	if !errors.Is(classifyError(platformErr), platformErr) || errors.Is(classifyError(platformErr), ErrProviderAPI) {
		t.Fatal("Composio platform hint should not be wrapped in ProviderError")
	}

	// Slack {"ok":false,"error":"not_in_channel"} string error field.
	slackStrErr := &composio.ToolExecutionError{
		ToolSlug: SlugSendMessage,
		LogID:    "log_s1",
		Message:  "Slack error",
		Data:     json.RawMessage(`{"ok":false,"error":"not_in_channel"}`),
	}
	var gotPE *ProviderError
	if err := classifyError(slackStrErr); !errors.As(err, &gotPE) || gotPE.Code != "not_in_channel" {
		t.Fatalf("expected ProviderError with code not_in_channel, got %v", err)
	}

	// Object error.code and status_code.
	objErr := &composio.ToolExecutionError{
		ToolSlug: SlugSendMessage,
		Data:     json.RawMessage(`{"status_code":403,"error":{"code":403}}`),
	}
	gotPE = nil
	if err := classifyError(objErr); !errors.As(err, &gotPE) || gotPE.Code != "403" || gotPE.Status != 403 {
		t.Fatalf("expected ProviderError 403, got %v", err)
	}

	// Object error.status fallback + numeric code -> status inference.
	objStatusErr := &composio.ToolExecutionError{
		ToolSlug: SlugSendMessage,
		Data:     json.RawMessage(`{"error":{"status":"429"}}`),
	}
	gotPE = nil
	if err := classifyError(objStatusErr); !errors.As(err, &gotPE) || gotPE.Status != 429 {
		t.Fatalf("expected ProviderError status 429, got %v", err)
	}

	// ProviderCode/ProviderStatus fallback from ToolExecutionError.
	provFieldsErr := &composio.ToolExecutionError{
		ToolSlug:       SlugSendMessage,
		ProviderCode:   "ratelimited",
		ProviderStatus: 429,
		Data:           json.RawMessage(`{"code":null}`),
	}
	gotPE = nil
	if err := classifyError(provFieldsErr); !errors.As(err, &gotPE) || gotPE.Code != "ratelimited" || gotPE.Status != 429 {
		t.Fatalf("expected ProviderError from provider fields, got %v", err)
	}

	// Message keyword fallback without code/status.
	kwErr := &composio.ToolExecutionError{
		ToolSlug: SlugSendMessage,
		Message:  "rate limit exceeded",
	}
	if err := classifyError(kwErr); !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI for rate limit message, got %v", err)
	}

	// Unclassified generic ToolExecutionError stays untouched.
	genericErr := &composio.ToolExecutionError{
		ToolSlug: SlugSendMessage,
		Message:  "unexpected internal state",
	}
	if !errors.Is(classifyError(genericErr), genericErr) || errors.Is(classifyError(genericErr), ErrProviderAPI) {
		t.Fatal("generic non-provider error should remain ToolExecutionError")
	}

	// Execute error via fake server preserves LogID and Data.
	srv := composiotest.NewServer(t)
	srv.HandleTool(SlugSendMessage, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{
			Successful: false,
			Error:      "channel_not_found",
			LogID:      "log_fail_1",
			Data:       json.RawMessage(`{"ok":false,"error":"channel_not_found"}`),
		}
	})
	c := newTestClient(t, srv)
	res, _, execErr := c.SendMessage(context.Background(), SendMessageParams{Channel: "C123", MarkdownText: "hi"})
	if !errors.Is(execErr, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", execErr)
	}
	if res.LogID != "log_fail_1" || len(res.Data) == 0 {
		t.Fatalf("expected LogID and Data preserved on error, got %+v", res)
	}
}
