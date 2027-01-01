package tiktok

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// TestProviderErrorFormattingAndUnwrap verifies ProviderError formatting, Unwrap, and Is.
func TestProviderErrorFormattingAndUnwrap(t *testing.T) {
	t.Parallel()

	var nilErr *ProviderError
	if nilErr.Unwrap() != nil {
		t.Fatal("expected nil Unwrap on nil receiver")
	}

	baseErr := &composio.ToolExecutionError{ToolSlug: SlugUploadVideo, LogID: "log_1", Message: "bad request"}
	pe := &ProviderError{
		ToolSlug: SlugUploadVideo,
		LogID:    "log_1",
		Message:  "spam\nrisk\tblocked",
		Code:     "spam_risk_too_many_posts",
		Status:   403,
		Err:      baseErr,
	}
	if !errors.Is(pe, ErrProviderAPI) || !errors.Is(pe, composio.ErrProviderError) {
		t.Fatal("expected ProviderError to match ErrProviderAPI and composio.ErrProviderError")
	}
	if errors.Is(pe, ErrPublishFailed) {
		t.Fatal("unexpected match for unrelated sentinel")
	}
	if !errors.Is(pe.Unwrap(), baseErr) {
		t.Fatal("expected Unwrap to return baseErr")
	}
	got := pe.Error()
	if strings.ContainsAny(got, "\n\t") || !strings.Contains(got, "spam_risk_too_many_posts") || !strings.Contains(got, "log_id=log_1") {
		t.Fatalf("unexpected Error(): %q", got)
	}

	// Fallback branches: empty slug, numeric status instead of code, long message and UTF-8 truncation.
	longMsg := strings.Repeat("á", 400)
	peLong := &ProviderError{
		Status:  429,
		Message: longMsg,
		LogID:   strings.Repeat("x", 100),
	}
	gotLong := peLong.Error()
	if len(gotLong) > maxErrorStringBytes {
		t.Fatalf("Error() length = %d, want <= %d", len(gotLong), maxErrorStringBytes)
	}
	if !strings.Contains(gotLong, "tiktok: tool failed [tiktok 429]") {
		t.Fatalf("unexpected fallback formatting: %q", gotLong)
	}

	// Truncation boundary with multi-byte rune.
	if out := truncateUTF8("aé", 2); out != "a" {
		t.Fatalf("truncateUTF8 split rune: %q", out)
	}

	// Double space collapsing in sanitizeErrorText.
	if out := sanitizeErrorText("a  \x7f  b\r\nc"); out != "a b c" {
		t.Fatalf("sanitizeErrorText = %q", out)
	}
}

// TestClassifyError verifies separation between TikTok API errors and Composio platform errors.
func TestClassifyError(t *testing.T) {
	t.Parallel()

	// Non-ToolExecutionError passes through unchanged.
	plain := errors.New("network timeout")
	if !errors.Is(classifyError(plain), plain) {
		t.Fatal("expected non-ToolExecutionError to pass through")
	}

	// Composio platform hint stays *composio.ToolExecutionError.
	platformErr := &composio.ToolExecutionError{ToolSlug: SlugListVideos, Message: "Connected account not found"}
	if got := classifyError(platformErr); !errors.Is(got, platformErr) || errors.Is(got, ErrProviderAPI) {
		t.Fatalf("expected platform error passthrough, got %T", got)
	}

	// Provider error with top-level code and status.
	pe1 := classifyError(&composio.ToolExecutionError{
		ToolSlug: SlugPublishPhoto,
		LogID:    "log_p1",
		Message:  "unverified domain",
		Data:     json.RawMessage(`{"code":"403","status_code":403}`),
	})
	var pErr *ProviderError
	if !errors.As(pe1, &pErr) || pErr.Code != "403" || pErr.Status != 403 {
		t.Fatalf("unexpected classification pe1: %#v", pe1)
	}

	// Nested error.code and numeric code -> HTTP status.
	pe2 := classifyError(&composio.ToolExecutionError{
		ToolSlug: SlugPublishVideo,
		Message:  "forbidden",
		Data:     json.RawMessage(`{"error":{"code":403}}`),
	})
	if !errors.As(pe2, &pErr) || pErr.Code != "403" || pErr.Status != 403 {
		t.Fatalf("unexpected classification pe2: %#v", pe2)
	}

	// Nested error.status fallback and ProviderStatus.
	pe3 := classifyError(&composio.ToolExecutionError{
		ToolSlug:       SlugPublishVideo,
		Message:        "rate limit exceeded",
		ProviderStatus: 429,
		Data:           json.RawMessage(`{"error":{"status":"RESOURCE_EXHAUSTED"}}`),
	})
	if !errors.As(pe3, &pErr) || pErr.Code != "RESOURCE_EXHAUSTED" || pErr.Status != 429 {
		t.Fatalf("unexpected classification pe3: %#v", pe3)
	}

	// ProviderCode fallback.
	pe4 := classifyError(&composio.ToolExecutionError{
		ToolSlug:     SlugUploadVideo,
		Message:      "upstream failure",
		ProviderCode: "scope_not_authorized",
	})
	if !errors.As(pe4, &pErr) || pErr.Code != "scope_not_authorized" {
		t.Fatalf("unexpected classification pe4: %#v", pe4)
	}

	// Unclassified ToolExecutionError without provider signals passes through.
	unknown := &composio.ToolExecutionError{ToolSlug: SlugListVideos, Message: "unexpected error"}
	if got := classifyError(unknown); !errors.Is(got, unknown) || errors.Is(got, ErrProviderAPI) {
		t.Fatalf("expected passthrough for unclassified error, got %T", got)
	}

	// parseJSONScalar edge cases.
	if parseJSONScalar(nil) != "" || parseJSONScalar(json.RawMessage(`null`)) != "" {
		t.Fatal("expected empty scalar for nil/null")
	}
	if parseJSONScalar(json.RawMessage(`"ok"`)) != "ok" {
		t.Fatal("expected unquoted string scalar")
	}
}

// TestExecutePreservesLogIDAndDataOnError verifies LogID and Data preservation when a tool fails.
func TestExecutePreservesLogIDAndDataOnError(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":false,"error":"rate limit exceeded","data":{"error":{"code":"rate_limit_exceeded"}},"log_id":"log_err_1"}`))
	})

	res, _, err := c.ListVideos(context.Background(), ListVideosParams{})
	if !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
	if res.LogID != "log_err_1" || len(res.Data) == 0 {
		t.Fatalf("expected LogID and Data preserved on error, got log=%q data=%s", res.LogID, string(res.Data))
	}
}
