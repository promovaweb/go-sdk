package discord

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// newTestClients creates paired BotClient and UserClient backed by a fake HTTP server.
func newTestClients(t *testing.T, handler http.HandlerFunc) (*BotClient, *UserClient) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-key")),
		composio.WithBaseURL(srv.URL),
	)
	if err != nil {
		t.Fatalf("composio.NewClient: %v", err)
	}
	bot, err := NewBotClient(base, WithBotConnectedAccountID("ca_bot_1"), WithBotUserID("user_bot_1"))
	if err != nil {
		t.Fatalf("NewBotClient: %v", err)
	}
	user, err := NewUserClient(base, WithUserConnectedAccountID("ca_user_1"), WithUserUserID("user_oauth_1"))
	if err != nil {
		t.Fatalf("NewUserClient: %v", err)
	}
	return bot, user
}

// TestNewBotClientAndOptions validates NewBotClient and BotOption checks.
func TestNewBotClientAndOptions(t *testing.T) {
	t.Parallel()

	if _, err := NewBotClient(nil); err == nil {
		t.Fatal("expected error for nil composio client")
	}
	base, err := composio.NewClient(composio.WithAPIKey(composio.NewSecret("k")))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, optErr := NewBotClient(base, nil); optErr == nil {
		t.Fatal("expected error for nil BotOption")
	}
	if _, optErr := NewBotClient(base, WithBotVersion("  ")); optErr == nil {
		t.Fatal("expected error for empty bot version")
	}
	if _, optErr := NewBotClient(base, WithBotConnectedAccountID("")); optErr == nil {
		t.Fatal("expected error for empty bot connected account id")
	}
	if _, optErr := NewBotClient(base, WithBotUserID(" ")); optErr == nil {
		t.Fatal("expected error for empty bot user id")
	}

	c, err := NewBotClient(base,
		WithBotVersion(" 20261201_00 "),
		WithBotConnectedAccountID(" ca_bot "),
		WithBotUserID(" u_bot "),
	)
	if err != nil {
		t.Fatalf("NewBotClient: %v", err)
	}
	if c.Version() != "20261201_00" {
		t.Fatalf("Version() = %q, want 20261201_00", c.Version())
	}
}

// TestNewUserClientAndOptions validates NewUserClient and UserOption checks.
func TestNewUserClientAndOptions(t *testing.T) {
	t.Parallel()

	if _, err := NewUserClient(nil); err == nil {
		t.Fatal("expected error for nil composio client")
	}
	base, err := composio.NewClient(composio.WithAPIKey(composio.NewSecret("k")))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, optErr := NewUserClient(base, nil); optErr == nil {
		t.Fatal("expected error for nil UserOption")
	}
	if _, optErr := NewUserClient(base, WithUserVersion(" ")); optErr == nil {
		t.Fatal("expected error for empty user version")
	}
	if _, optErr := NewUserClient(base, WithUserConnectedAccountID("")); optErr == nil {
		t.Fatal("expected error for empty user connected account id")
	}
	if _, optErr := NewUserClient(base, WithUserUserID(" ")); optErr == nil {
		t.Fatal("expected error for empty user id")
	}

	c, err := NewUserClient(base,
		WithUserVersion(" 20261201_00 "),
		WithUserConnectedAccountID(" ca_usr "),
		WithUserUserID(" u_usr "),
	)
	if err != nil {
		t.Fatalf("NewUserClient: %v", err)
	}
	if c.Version() != "20261201_00" {
		t.Fatalf("Version() = %q, want 20261201_00", c.Version())
	}
}

// TestNewClientsFromEnv verifies environment-based client construction and overrides.
func TestNewClientsFromEnv(t *testing.T) {
	// Missing COMPOSIO_API_KEY fails both constructors.
	t.Setenv("COMPOSIO_API_KEY", "")
	if _, err := NewBotClientFromEnv(); err == nil {
		t.Fatal("expected error without COMPOSIO_API_KEY for bot")
	}
	if _, err := NewUserClientFromEnv(); err == nil {
		t.Fatal("expected error without COMPOSIO_API_KEY for user")
	}

	t.Setenv("COMPOSIO_API_KEY", "test-api-key")
	t.Setenv("COMPOSIO_DISCORDBOT_CONNECTED_ACCOUNT_ID", "ca_env_bot")
	t.Setenv("COMPOSIO_DISCORDBOT_USER_ID", "uid_env_bot")
	t.Setenv("COMPOSIO_DISCORDBOT_VERSION", "20261202_00")
	t.Setenv("COMPOSIO_DISCORD_CONNECTED_ACCOUNT_ID", "ca_env_user")
	t.Setenv("COMPOSIO_DISCORD_USER_ID", "uid_env_user")
	t.Setenv("COMPOSIO_DISCORD_VERSION", "20261203_00")

	bot, err := NewBotClientFromEnv()
	if err != nil {
		t.Fatalf("NewBotClientFromEnv: %v", err)
	}
	if bot.Version() != "20261202_00" || bot.connectedAccountID != "ca_env_bot" || bot.userID != "uid_env_bot" {
		t.Fatalf("unexpected bot env config: %+v", bot)
	}

	botOverride, err := NewBotClientFromEnv(WithBotVersion("20261299_00"))
	if err != nil {
		t.Fatalf("NewBotClientFromEnv override: %v", err)
	}
	if botOverride.Version() != "20261299_00" {
		t.Fatalf("override failed: %q", botOverride.Version())
	}

	usr, err := NewUserClientFromEnv()
	if err != nil {
		t.Fatalf("NewUserClientFromEnv: %v", err)
	}
	if usr.Version() != "20261203_00" || usr.connectedAccountID != "ca_env_user" || usr.userID != "uid_env_user" {
		t.Fatalf("unexpected user env config: %+v", usr)
	}
}

// TestSecretRedaction verifies Secret, ToolResult, and webhook token redaction.
func TestSecretRedaction(t *testing.T) {
	t.Parallel()

	raw := "super-secret-webhook-token-xyz987"
	sec := NewSecret("  " + raw + "  ")
	if sec.IsEmpty() {
		t.Fatal("expected non-empty secret")
	}
	if !NewSecret("   ").IsEmpty() {
		t.Fatal("expected whitespace secret to be empty")
	}
	if sec.Expose() != raw {
		t.Fatalf("Expose() = %q, want %q", sec.Expose(), raw)
	}

	checks := []string{
		sec.String(),
		sec.GoString(),
		fmt.Sprintf("%v", sec),
		fmt.Sprintf("%+v", sec),
		fmt.Sprintf("%#v", sec),
		fmt.Sprintf("%s", sec),
		fmt.Sprintf("%q", sec),
	}
	for _, out := range checks {
		if strings.Contains(out, raw) {
			t.Fatalf("secret leaked in formatted output: %q", out)
		}
		if !strings.Contains(out, redactedPlaceholder) {
			t.Fatalf("expected placeholder in %q", out)
		}
	}

	txt, err := sec.MarshalText()
	if err != nil || strings.Contains(string(txt), raw) {
		t.Fatalf("MarshalText leaked or failed: %q, %v", string(txt), err)
	}
	js, err := sec.MarshalJSON()
	if err != nil || strings.Contains(string(js), raw) {
		t.Fatalf("MarshalJSON leaked or failed: %q, %v", string(js), err)
	}

	// ToolResult must never print Raw data (which may contain webhook tokens).
	tr := ToolResult{
		LogID: "log_sec",
		Data:  json.RawMessage(`{"id":"1","token":"` + raw + `"}`),
	}
	for _, s := range []string{tr.String(), tr.GoString(), fmt.Sprintf("%v", tr), fmt.Sprintf("%+v", tr), fmt.Sprintf("%#v", tr)} {
		if strings.Contains(s, raw) {
			t.Fatalf("ToolResult leaked token: %q", s)
		}
	}

	// redactWebhookSecrets strips plain, JSON-escaped, and URL-encoded webhook URLs and secrets.
	specialSec := "tok+with/chars&more"
	msg := `POST https://discord.com/api/v10/webhooks/123456789012345678/tok_ABC123 ` +
		`https:\/\/discord.com\/api\/webhooks\/123456789012345678\/tok_JSON1 ` +
		`https%3A%2F%2Fdiscord.com%2Fapi%2Fwebhooks%2F123456789012345678%2Ftok_URL1 ` +
		`raw=` + raw + ` json=tok+with/chars\u0026more q=tok%2Bwith%2Fchars%26more p=tok+with%2Fchars&more`
	redacted := redactWebhookSecrets(msg, raw, specialSec, "")
	for _, leak := range []string{"tok_ABC123", "tok_JSON1", "tok_URL1", raw, "tok+with/chars", "tok%2Bwith"} {
		if strings.Contains(redacted, leak) {
			t.Fatalf("redactWebhookSecrets leaked %q in %q", leak, redacted)
		}
	}
	if redactWebhookSecrets("") != "" || scrubErrorSecrets(nil) != nil || scrubToolExecutionError(nil) != nil {
		t.Fatal("expected nil/empty scrub helpers to return empty/nil")
	}
	// Direct tool scrubbing on Composio ToolExecutionError (non-provider) preserves errors.As without leaking.
	teRaw := &composio.ToolExecutionError{
		ToolSlug:        SlugExecuteWebhook,
		LogID:           "log_" + raw,
		Message:         "Connected account missing for " + raw,
		ProviderCode:    raw,
		ProviderSubcode: raw,
		Data:            json.RawMessage(`{"url":"https:\/\/discord.com\/api\/webhooks\/123456789012345678\/` + raw + `"}`),
	}
	scrubbedTE := scrubErrorSecrets(teRaw, raw)
	var teOut *composio.ToolExecutionError
	if !errors.As(scrubbedTE, &teOut) {
		t.Fatalf("expected *composio.ToolExecutionError, got %T", scrubbedTE)
	}
	if strings.Contains(fmt.Sprintf("%+v %s %s %s", teOut, teOut.LogID, teOut.ProviderCode, string(teOut.Data)), raw) {
		t.Fatalf("scrubbed ToolExecutionError leaked secret: %+v", teOut)
	}
}

// TestToolResultDecodeAndExecuteError checks ToolResult.Decode and marshal errors.
func TestToolResultDecodeAndExecuteError(t *testing.T) {
	t.Parallel()

	var empty ToolResult
	if err := empty.Decode(&map[string]any{}); err == nil {
		t.Fatal("expected error decoding empty ToolResult")
	}

	direct := ToolResult{Data: json.RawMessage(`{"id":"123"}`)}
	var dst map[string]string
	if err := direct.Decode(&dst); err != nil || dst["id"] != "123" {
		t.Fatalf("Decode direct failed: %v, %v", dst, err)
	}

	quoted := ToolResult{Data: json.RawMessage(`"{\"id\":\"456\"}"`)}
	if err := quoted.Decode(&dst); err != nil || dst["id"] != "456" {
		t.Fatalf("Decode quoted JSON failed: %v, %v", dst, err)
	}

	plainStr := ToolResult{Data: json.RawMessage(`"plain"`)}
	var s string
	if err := plainStr.Decode(&s); err != nil || s != "plain" {
		t.Fatalf("Decode plain string failed: %q, %v", s, err)
	}

	// executeTool marshal failure
	base, _ := composio.NewClient(composio.WithAPIKey(composio.NewSecret("k")))
	if _, _, err := executeTool(context.Background(), base, SlugCreateMessage, make(chan int), "", "", DefaultBotVersion); err == nil {
		t.Fatal("expected marshal error for unencodable args")
	}
}

// TestErrorsAndClassify verifies ProviderError formatting and error classification.
func TestErrorsAndClassify(t *testing.T) {
	t.Parallel()

	// Non-ToolExecutionError passes through unchanged.
	plainErr := errors.New("plain error")
	if !errors.Is(classifyError(plainErr), plainErr) {
		t.Fatal("expected plain error unchanged")
	}

	// Composio platform errors stay ToolExecutionError.
	compErr := &composio.ToolExecutionError{ToolSlug: SlugCreateMessage, Message: "Connected account not found"}
	if !errors.Is(classifyError(compErr), compErr) {
		t.Fatal("expected composio error unchanged")
	}

	// Non-provider unknown ToolExecutionError stays untouched.
	unknownErr := &composio.ToolExecutionError{ToolSlug: SlugCreateMessage, Message: "unexpected glitch"}
	if !errors.Is(classifyError(unknownErr), unknownErr) {
		t.Fatal("expected non-provider error unchanged")
	}

	// Discord API error with numeric code + nested error string + status_code.
	provErr1 := classifyError(&composio.ToolExecutionError{
		ToolSlug: SlugCreateMessage,
		LogID:    "log_1",
		Message:  "Missing Permissions\nhttps://discord.com/api/webhooks/123456789012345678/secretTok",
		Data:     json.RawMessage(`{"code":50013,"status_code":403}`),
	})
	var pe *ProviderError
	if !errors.As(provErr1, &pe) || !errors.Is(provErr1, ErrProviderAPI) || !errors.Is(provErr1, composio.ErrProviderError) {
		t.Fatalf("expected ProviderError, got %T %v", provErr1, provErr1)
	}
	if pe.Code != "50013" || pe.Status != 403 || pe.Unwrap() == nil {
		t.Fatalf("unexpected ProviderError fields: %+v", pe)
	}
	if strings.Contains(pe.Error(), "secretTok") {
		t.Fatalf("ProviderError leaked webhook token: %q", pe.Error())
	}

	// Nil ProviderError.Unwrap returns nil.
	var nilPE *ProviderError
	if nilPE.Unwrap() != nil {
		t.Fatal("expected nil Unwrap on nil ProviderError")
	}

	// Error object probe + string error probe + HTTP status from code + truncation.
	provErr2 := classifyError(&composio.ToolExecutionError{
		ToolSlug: "",
		LogID:    strings.Repeat("L", 80),
		Message:  strings.Repeat("é", 400),
		Data:     json.RawMessage(`{"error":{"status":"429"}}`),
	})
	if !errors.As(provErr2, &pe) || pe.Status != 429 || pe.Code != "429" {
		t.Fatalf("unexpected probe result: %+v", pe)
	}
	if len(pe.Error()) > maxErrorStringBytes {
		t.Fatalf("error exceeded maxErrorStringBytes: %d", len(pe.Error()))
	}

	provErr3 := classifyError(&composio.ToolExecutionError{
		Message: "forbidden",
		Data:    json.RawMessage(`{"error":"  rate_limited  "}`),
	})
	if !errors.As(provErr3, &pe) || pe.Code != "rate_limited" {
		t.Fatalf("expected string error code, got %+v", pe)
	}

	// Status-only formatting path (Code empty, Status > 0).
	peStatus := &ProviderError{Status: 500, Message: "  boom\t\n  now  "}
	if !strings.Contains(peStatus.Error(), "[discord 500]") {
		t.Fatalf("unexpected status-only format: %q", peStatus.Error())
	}

	// parseJSONScalar null/empty/string/number + truncateUTF8 mid-rune boundary.
	if parseJSONScalar(nil) != "" || parseJSONScalar(json.RawMessage(`null`)) != "" {
		t.Fatal("expected empty scalar for nil/null")
	}
	if parseJSONScalar(json.RawMessage(`"abc"`)) != "abc" || parseJSONScalar(json.RawMessage(`404`)) != "404" {
		t.Fatal("unexpected parseJSONScalar result")
	}
	if got := truncateUTF8("a🔥b", 3); got != "a" {
		t.Fatalf("truncateUTF8 mid-rune = %q, want %q", got, "a")
	}
}
