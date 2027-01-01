package sheets

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// TestProviderErrorMethods verifies Unwrap, Is, and bounded Error formatting.
func TestProviderErrorMethods(t *testing.T) {
	t.Parallel()

	t.Run("unwrap nil receiver and nil err", func(t *testing.T) {
		var nilErr *ProviderError
		if nilErr.Unwrap() != nil {
			t.Fatal("expected nil unwrap on nil receiver")
		}
		empty := &ProviderError{}
		if empty.Unwrap() != nil {
			t.Fatal("expected nil unwrap when Err is nil")
		}
	})

	t.Run("unwrap and errors.Is", func(t *testing.T) {
		inner := &composio.ToolExecutionError{
			ToolSlug: SlugGetValues,
			LogID:    "log_123",
			Message:  "Quota exceeded",
		}
		pe := &ProviderError{
			ToolSlug: SlugGetValues,
			LogID:    "log_123",
			Message:  "Quota exceeded",
			Code:     "429",
			Status:   429,
			Err:      inner,
		}
		if !errors.Is(pe, ErrProviderAPI) {
			t.Fatal("expected errors.Is(pe, ErrProviderAPI) == true")
		}
		if !errors.Is(pe, composio.ErrProviderError) {
			t.Fatal("expected errors.Is(pe, composio.ErrProviderError) == true")
		}
		if !errors.Is(pe, composio.ErrToolExecution) {
			t.Fatal("expected errors.Is(pe, composio.ErrToolExecution) == true")
		}
		if errors.Is(pe, errors.New("other")) {
			t.Fatal("unexpected match for unrelated error")
		}
		var gotTool *composio.ToolExecutionError
		if !errors.As(pe, &gotTool) || gotTool != inner {
			t.Fatalf("errors.As ToolExecutionError = %v, want inner", gotTool)
		}
	})

	t.Run("error formatting variants", func(t *testing.T) {
		pe := &ProviderError{
			ToolSlug: "",
			Status:   403,
			Message:  "line1\n\tline2\x7f  extra",
			LogID:    "log_abc",
		}
		msg := pe.Error()
		if !strings.Contains(msg, "sheets: tool failed [sheets 403]: line1 line2 extra (log_id=log_abc)") {
			t.Fatalf("unexpected Error() = %q", msg)
		}

		withCode := &ProviderError{
			ToolSlug: SlugUpdateValues,
			Code:     "RESOURCE_EXHAUSTED",
			Message:  strings.Repeat("á", 400),
			LogID:    strings.Repeat("x", 100),
		}
		longMsg := withCode.Error()
		if len(longMsg) > maxErrorStringBytes {
			t.Fatalf("Error() length = %d, want <= %d", len(longMsg), maxErrorStringBytes)
		}
		if !strings.Contains(longMsg, "(log_id="+strings.Repeat("x", maxErrorLogIDBytes)+")") {
			t.Fatalf("missing bounded log_id in %q", longMsg)
		}
	})
}

// TestClassifyError verifies R3 and R5: separation between Google Sheets API errors and Composio errors.
func TestClassifyError(t *testing.T) {
	t.Parallel()

	t.Run("non tool error untouched", func(t *testing.T) {
		plain := errors.New("network timeout")
		if got := classifyError(plain); !errors.Is(got, plain) {
			t.Fatalf("got %v, want original error", got)
		}
	})

	t.Run("composio hints stay platform error", func(t *testing.T) {
		inner := &composio.ToolExecutionError{
			ToolSlug: SlugGetValues,
			Message:  "Connected account not found",
			Data:     json.RawMessage(`{"status":404}`),
		}
		got := classifyError(inner)
		if errors.Is(got, ErrProviderAPI) {
			t.Fatalf("expected Composio platform error, got ProviderError: %v", got)
		}
	})

	t.Run("google nested error object with numeric code", func(t *testing.T) {
		inner := &composio.ToolExecutionError{
			ToolSlug: SlugGetValues,
			LogID:    "log_g1",
			Message:  "Quota exceeded for quota metric",
			Data:     json.RawMessage(`{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}}`),
		}
		got := classifyError(inner)
		var pe *ProviderError
		if !errors.As(got, &pe) {
			t.Fatalf("expected *ProviderError, got %T", got)
		}
		if pe.Code != "429" || pe.Status != 429 {
			t.Fatalf("got code=%q status=%d, want 429/429", pe.Code, pe.Status)
		}
	})

	t.Run("google nested error status string and status_code", func(t *testing.T) {
		inner := &composio.ToolExecutionError{
			ToolSlug: SlugUpdateValues,
			Message:  "Permission denied",
			Data:     json.RawMessage(`{"status_code":403,"error":{"status":"PERMISSION_DENIED"}}`),
		}
		got := classifyError(inner)
		var pe *ProviderError
		if !errors.As(got, &pe) {
			t.Fatalf("expected *ProviderError, got %T", got)
		}
		if pe.Code != "PERMISSION_DENIED" || pe.Status != 403 {
			t.Fatalf("got code=%q status=%d, want PERMISSION_DENIED/403", pe.Code, pe.Status)
		}
	})

	t.Run("top level string code and provider fields fallback", func(t *testing.T) {
		inner := &composio.ToolExecutionError{
			ToolSlug:       SlugAppendValues,
			Message:        "Invalid range",
			Data:           json.RawMessage(`{"code":"INVALID_ARGUMENT","status":400}`),
			ProviderCode:   "FALLBACK",
			ProviderStatus: 500,
		}
		got := classifyError(inner)
		var pe *ProviderError
		if !errors.As(got, &pe) {
			t.Fatalf("expected *ProviderError, got %T", got)
		}
		if pe.Code != "INVALID_ARGUMENT" || pe.Status != 400 {
			t.Fatalf("got code=%q status=%d, want INVALID_ARGUMENT/400", pe.Code, pe.Status)
		}

		innerFallback := &composio.ToolExecutionError{
			ToolSlug:       SlugAppendValues,
			Message:        "Upstream failure",
			Data:           json.RawMessage(`{"code":null}`),
			ProviderCode:   "503",
			ProviderStatus: 503,
		}
		got2 := classifyError(innerFallback)
		var pe2 *ProviderError
		if !errors.As(got2, &pe2) {
			t.Fatalf("expected *ProviderError, got %T", got2)
		}
		if pe2.Code != "503" || pe2.Status != 503 {
			t.Fatalf("got code=%q status=%d, want 503/503", pe2.Code, pe2.Status)
		}
	})

	t.Run("unclassified tool execution error stays untouched", func(t *testing.T) {
		inner := &composio.ToolExecutionError{
			ToolSlug: SlugGetValues,
			Message:  "something unexpected happened",
		}
		got := classifyError(inner)
		if errors.Is(got, ErrProviderAPI) {
			t.Fatalf("expected non-provider error, got %v", got)
		}
	})

	t.Run("parseJSONScalar and truncateUTF8 edge cases", func(t *testing.T) {
		if parseJSONScalar(nil) != "" {
			t.Fatal("expected empty string for nil raw")
		}
		if parseJSONScalar(json.RawMessage("null")) != "" {
			t.Fatal("expected empty string for null")
		}
		if parseJSONScalar(json.RawMessage(`"abc"`)) != "abc" {
			t.Fatal("expected unquoted string")
		}
		if parseJSONScalar(json.RawMessage(`429`)) != "429" {
			t.Fatal("expected numeric scalar")
		}
		if got := truncateUTF8("ab", 10); got != "ab" {
			t.Fatalf("truncateUTF8 short = %q", got)
		}
		// "á" is 2 bytes in UTF-8; cutting at 1 must not split the rune.
		if got := truncateUTF8("á", 1); got != "" {
			t.Fatalf("truncateUTF8 split rune = %q, want empty", got)
		}
		if got := sanitizeErrorText("a   b\n\nc"); got != "a b c" {
			t.Fatalf("sanitizeErrorText = %q", got)
		}
	})
}
