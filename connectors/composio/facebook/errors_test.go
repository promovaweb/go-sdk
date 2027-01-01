package facebook

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// TestProviderErrorMethods verifies Error, Is, and Unwrap on ProviderError.
func TestProviderErrorMethods(t *testing.T) {
	t.Parallel()

	var nilErr *ProviderError
	if nilErr.Unwrap() != nil {
		t.Fatal("nil ProviderError.Unwrap must be nil")
	}

	baseErr := &composio.ToolExecutionError{
		ToolSlug: SlugCreatePost,
		LogID:    "log_1",
		Message:  "Meta error",
	}
	pe := &ProviderError{
		ToolSlug:  SlugCreatePost,
		LogID:     "log_1",
		Message:   "OAuth\nerror\tmessage  here",
		Code:      "190",
		Subcode:   "463",
		Type:      "OAuthException",
		FBTraceID: "trace_abc",
		Err:       baseErr,
	}

	if !errors.Is(pe, ErrProviderAPI) {
		t.Fatal("expected errors.Is(pe, ErrProviderAPI) == true")
	}
	if !errors.Is(pe, composio.ErrProviderError) {
		t.Fatal("expected errors.Is(pe, composio.ErrProviderError) == true")
	}
	if errors.Is(pe, ErrCursorLoop) {
		t.Fatal("unexpected match for unrelated sentinel")
	}
	if !errors.Is(pe.Unwrap(), baseErr) {
		t.Fatal("Unwrap must return underlying ToolExecutionError")
	}

	msg := pe.Error()
	if !strings.Contains(msg, "FACEBOOK_CREATE_POST failed [meta 190/463]: OAuth error message here (log_id=log_1)") {
		t.Fatalf("unexpected Error(): %q", msg)
	}

	// Empty slug + status fallback + UTF-8 truncation.
	longMsg := strings.Repeat("á", 400)
	pe2 := &ProviderError{
		Status:  403,
		Message: longMsg,
		LogID:   strings.Repeat("x", 100),
	}
	msg2 := pe2.Error()
	if len(msg2) > maxErrorStringBytes {
		t.Fatalf("Error() length %d exceeds %d", len(msg2), maxErrorStringBytes)
	}
	if !strings.Contains(msg2, "facebook: tool failed [meta 403]:") {
		t.Fatalf("unexpected fallback Error(): %q", msg2)
	}
}

// TestClassifyError verifies Meta Graph API error classification vs Composio errors.
func TestClassifyError(t *testing.T) {
	t.Parallel()

	// Non-ToolExecutionError passes through unchanged.
	plain := errors.New("network timeout")
	if got := classifyError(plain); !errors.Is(got, plain) {
		t.Fatalf("expected plain error unchanged, got %v", got)
	}

	// Composio platform hint stays untouched.
	composioErr := &composio.ToolExecutionError{
		ToolSlug: SlugCreatePost,
		Message:  "connected account not found",
	}
	if got := classifyError(composioErr); !errors.Is(got, composioErr) {
		t.Fatalf("expected composio error unchanged, got %v", got)
	}

	// Unclassified generic error stays untouched.
	genericErr := &composio.ToolExecutionError{
		ToolSlug: SlugCreatePost,
		Message:  "unexpected internal worker failure",
	}
	if got := classifyError(genericErr); !errors.Is(got, genericErr) {
		t.Fatalf("expected generic error unchanged, got %v", got)
	}

	// Structured Meta error with code, subcode, type, fbtrace_id, status_code.
	metaErr := &composio.ToolExecutionError{
		ToolSlug: SlugCreatePost,
		LogID:    "log_meta",
		Message:  "Invalid OAuth access token",
		Data: json.RawMessage(`{
			"status_code": 400,
			"error": {
				"code": 190,
				"error_subcode": "463",
				"type": "OAuthException",
				"fbtrace_id": "FBTrace123"
			}
		}`),
	}
	classified := classifyError(metaErr)
	var pe *ProviderError
	if !errors.As(classified, &pe) {
		t.Fatalf("expected *ProviderError, got %T", classified)
	}
	if pe.Code != "190" || pe.Subcode != "463" || pe.Status != 400 || pe.Type != "OAuthException" || pe.FBTraceID != "FBTrace123" {
		t.Fatalf("unexpected ProviderError fields: %+v", pe)
	}

	// Message-only Meta error extracts graph code.
	msgOnly := &composio.ToolExecutionError{
		ToolSlug:       SlugCreatePost,
		Message:        "Facebook Graph API rejected request (368)",
		ProviderStatus: 400,
	}
	classified2 := classifyError(msgOnly)
	var pe2 *ProviderError
	if !errors.As(classified2, &pe2) {
		t.Fatalf("expected *ProviderError, got %T", classified2)
	}
	if pe2.Code != "368" || pe2.Status != 400 {
		t.Fatalf("unexpected ProviderError: code=%q status=%d", pe2.Code, pe2.Status)
	}

	// Message mentioning Meta without known code leaves code empty.
	msgNoCode := &composio.ToolExecutionError{
		ToolSlug: SlugCreatePost,
		Message:  "Meta temporary failure",
	}
	var pe3 *ProviderError
	if !errors.As(classifyError(msgNoCode), &pe3) || pe3.Code != "" {
		t.Fatalf("expected ProviderError with empty code, got %v", pe3)
	}

	// parseJSONScalar null / empty branches.
	if got := parseJSONScalar(json.RawMessage(`null`)); got != "" {
		t.Fatalf("parseJSONScalar(null) = %q, want empty", got)
	}
	if got := parseJSONScalar(nil); got != "" {
		t.Fatalf("parseJSONScalar(nil) = %q, want empty", got)
	}

	// truncateUTF8 short string and mid-rune boundary.
	if got := truncateUTF8("abc", 10); got != "abc" {
		t.Fatalf("truncateUTF8 short = %q, want abc", got)
	}
	if got := truncateUTF8("áá", 3); got != "á" {
		t.Fatalf("truncateUTF8 mid-rune = %q, want á", got)
	}
}
