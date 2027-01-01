package notion

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// TestProviderErrorMethods verifies Unwrap, Is, sanitization, and UTF-8
// truncation behavior on ProviderError.
func TestProviderErrorMethods(t *testing.T) {
	t.Parallel()

	var nilErr *ProviderError
	if nilErr.Unwrap() != nil {
		t.Fatal("nil ProviderError.Unwrap() should be nil")
	}

	baseErr := &composio.ToolExecutionError{
		ToolSlug: SlugRetrievePage,
		LogID:    "log_1",
		Message:  "object_not_found",
	}
	pe := &ProviderError{
		ToolSlug: SlugRetrievePage,
		LogID:    "log_1",
		Message:  "Could not find page\nwith\tcontrol\x7fchars",
		Code:     "object_not_found",
		Status:   404,
		Err:      baseErr,
	}

	if !errors.Is(pe, ErrProviderAPI) {
		t.Fatal("expected errors.Is(pe, ErrProviderAPI)")
	}
	if !errors.Is(pe, composio.ErrProviderError) {
		t.Fatal("expected errors.Is(pe, composio.ErrProviderError)")
	}
	if !errors.Is(pe.Unwrap(), baseErr) {
		t.Fatal("Unwrap() did not return underlying ToolExecutionError")
	}

	msg := pe.Error()
	if strings.ContainsAny(msg, "\n\t\x7f") {
		t.Fatalf("Error() still contains control characters: %q", msg)
	}
	if !strings.Contains(msg, "object_not_found") || !strings.Contains(msg, "(log_id=log_1)") {
		t.Fatalf("unexpected Error(): %q", msg)
	}

	statusOnly := &ProviderError{Status: 429}
	if got := statusOnly.Error(); got != "notion: tool failed [notion 429]" {
		t.Fatalf("statusOnly.Error() = %q", got)
	}

	// Truncation with multi-byte UTF-8 runes and long log_id.
	longMsg := strings.Repeat("á", 600)
	longErr := &ProviderError{
		ToolSlug: SlugCreatePage,
		LogID:    strings.Repeat("L", 100),
		Message:  longMsg,
		Code:     "rate_limited",
	}
	gotLong := longErr.Error()
	if len(gotLong) > maxErrorStringBytes {
		t.Fatalf("len(Error()) = %d, want <= %d", len(gotLong), maxErrorStringBytes)
	}
	if !strings.Contains(gotLong, "(log_id=") {
		t.Fatalf("expected log_id suffix in %q", gotLong)
	}
}

// TestClassifyError verifies separation between Composio platform errors and
// upstream Notion API ProviderError values (Spec 0001: R3).
func TestClassifyError(t *testing.T) {
	t.Parallel()

	plain := errors.New("network failure")
	if !errors.Is(classifyError(plain), plain) {
		t.Fatal("non-ToolExecutionError should pass through unchanged")
	}

	// Composio platform hint stays *composio.ToolExecutionError.
	platformErr := &composio.ToolExecutionError{
		ToolSlug: SlugRetrievePage,
		Message:  "Connected account not active",
		Data:     json.RawMessage(`{"status":401}`),
	}
	if !errors.Is(classifyError(platformErr), platformErr) {
		t.Fatal("Composio platform error should not be wrapped as ProviderError")
	}

	// Non-provider tool error without hints or status/code stays untouched.
	genericToolErr := &composio.ToolExecutionError{
		ToolSlug: SlugRetrievePage,
		Message:  "unexpected empty payload",
	}
	if !errors.Is(classifyError(genericToolErr), genericToolErr) {
		t.Fatal("non-provider ToolExecutionError should stay untouched")
	}

	// Provider error with top-level code & status.
	notionErr := &composio.ToolExecutionError{
		ToolSlug: SlugRetrievePage,
		LogID:    "log_404",
		Message:  "Could not find page",
		Data:     json.RawMessage(`{"code":"object_not_found","status":404}`),
	}
	classified := classifyError(notionErr)
	var pe *ProviderError
	if !errors.As(classified, &pe) {
		t.Fatalf("expected *ProviderError, got %T", classified)
	}
	if pe.Code != "object_not_found" || pe.Status != 404 {
		t.Fatalf("got code=%q status=%d", pe.Code, pe.Status)
	}

	// Nested error.code (numeric) -> status inferred from numeric code.
	nestedNumeric := &composio.ToolExecutionError{
		ToolSlug: SlugCreatePage,
		Message:  "rate limit exceeded",
		Data:     json.RawMessage(`{"error":{"code":429}}`),
	}
	pe = nil
	if !errors.As(classifyError(nestedNumeric), &pe) || pe.Code != "429" || pe.Status != 429 {
		t.Fatalf("nested numeric error not classified properly: %+v", pe)
	}

	// Nested error.status string + status_code field.
	nestedStatus := &composio.ToolExecutionError{
		ToolSlug: SlugCreatePage,
		Message:  "forbidden",
		Data:     json.RawMessage(`{"status_code":403,"error":{"status":"PERMISSION_DENIED"}}`),
	}
	pe = nil
	if !errors.As(classifyError(nestedStatus), &pe) || pe.Code != "PERMISSION_DENIED" || pe.Status != 403 {
		t.Fatalf("nested status error not classified properly: %+v", pe)
	}

	// Fallback to ProviderCode and ProviderStatus on ToolExecutionError.
	providerFields := &composio.ToolExecutionError{
		ToolSlug:       SlugCreatePage,
		Message:        "upstream failure",
		ProviderCode:   "validation_error",
		ProviderStatus: 400,
	}
	pe = nil
	if !errors.As(classifyError(providerFields), &pe) || pe.Code != "validation_error" || pe.Status != 400 {
		t.Fatalf("provider fields not classified properly: %+v", pe)
	}

	// Scalar null/empty check.
	if parseJSONScalar(json.RawMessage(`null`)) != "" {
		t.Fatal("parseJSONScalar(null) should be empty")
	}
	if parseJSONScalar(nil) != "" {
		t.Fatal("parseJSONScalar(nil) should be empty")
	}

	// sanitizeErrorText multiple spaces.
	if got := sanitizeErrorText("a  \n  b"); got != "a b" {
		t.Fatalf("sanitizeErrorText = %q, want %q", got, "a b")
	}

	// truncateUTF8 with short string and mid-rune cut.
	if got := truncateUTF8("ok", 10); got != "ok" {
		t.Fatalf("truncateUTF8 = %q, want ok", got)
	}
	if got := truncateUTF8("aá", 2); got != "a" {
		t.Fatalf("truncateUTF8 mid-rune = %q, want a", got)
	}
}
