package drive

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// TestProviderErrorMethods verifies ProviderError formatting, Unwrap, Is, and truncation.
func TestProviderErrorMethods(t *testing.T) {
	t.Parallel()

	var nilErr *ProviderError
	if nilErr.Unwrap() != nil {
		t.Fatal("nil ProviderError.Unwrap() must return nil")
	}

	inner := &composio.ToolExecutionError{
		ToolSlug: SlugFindFile,
		LogID:    "log_123",
		Message:  "quota exceeded",
	}
	pe := &ProviderError{
		ToolSlug: SlugFindFile,
		LogID:    "log_123",
		Message:  "line1 word\n\rline2\t\x7f  ok",
		Code:     "storageQuotaExceeded",
		Status:   403,
		Err:      inner,
	}

	if !errors.Is(pe, ErrProviderAPI) {
		t.Fatal("expected errors.Is(pe, ErrProviderAPI)")
	}
	if !errors.Is(pe, composio.ErrProviderError) {
		t.Fatal("expected errors.Is(pe, composio.ErrProviderError)")
	}
	if !errors.Is(pe, inner) {
		t.Fatal("expected Unwrap to match inner ToolExecutionError")
	}
	if errors.Is(pe, errors.New("other")) {
		t.Fatal("unexpected errors.Is match")
	}

	got := pe.Error()
	if strings.ContainsAny(got, "\n\r\t\x7f") {
		t.Fatalf("Error() contains control chars: %q", got)
	}
	if !strings.Contains(got, "storageQuotaExceeded") || !strings.Contains(got, "log_id=log_123") {
		t.Fatalf("unexpected Error(): %q", got)
	}

	peStatusOnly := &ProviderError{Status: 404}
	if !strings.Contains(peStatusOnly.Error(), "drive: tool failed [drive 404]") {
		t.Fatalf("unexpected status-only Error(): %q", peStatusOnly.Error())
	}

	longMsg := strings.Repeat("é", 600)
	peLong := &ProviderError{
		ToolSlug: SlugDownloadFile,
		LogID:    strings.Repeat("a", 100),
		Message:  longMsg,
	}
	formatted := peLong.Error()
	if len(formatted) > maxErrorStringBytes {
		t.Fatalf("Error() length = %d, want <= %d", len(formatted), maxErrorStringBytes)
	}
}

// TestClassifyError verifies separation of Composio platform errors and Google Drive API errors.
func TestClassifyError(t *testing.T) {
	t.Parallel()

	plain := errors.New("plain error")
	if !errors.Is(classifyError(plain), plain) {
		t.Fatal("non-ToolExecutionError must pass through unchanged")
	}

	composioErr := &composio.ToolExecutionError{
		ToolSlug: SlugFindFile,
		Message:  "connected account not found",
	}
	if !errors.Is(classifyError(composioErr), composioErr) {
		t.Fatal("Composio platform error must not be wrapped as ProviderError")
	}

	nonProviderErr := &composio.ToolExecutionError{
		ToolSlug: SlugFindFile,
		Message:  "unexpected internal state",
	}
	if !errors.Is(classifyError(nonProviderErr), nonProviderErr) {
		t.Fatal("unclassified tool error must pass through unchanged")
	}

	t.Run("extracts nested google error code and status", func(t *testing.T) {
		toolErr := &composio.ToolExecutionError{
			ToolSlug: SlugGetFileMetadata,
			LogID:    "log_g1",
			Message:  "File not found",
			Data:     json.RawMessage(`{"error":{"code":404,"status":"NOT_FOUND"}}`),
		}
		err := classifyError(toolErr)
		var pe *ProviderError
		if !errors.As(err, &pe) {
			t.Fatalf("expected *ProviderError, got %T", err)
		}
		if pe.Code != "404" || pe.Status != 404 {
			t.Fatalf("got code=%q status=%d, want 404/404", pe.Code, pe.Status)
		}
	})

	t.Run("extracts nested status string when code missing", func(t *testing.T) {
		toolErr := &composio.ToolExecutionError{
			ToolSlug: SlugGetFileMetadata,
			Message:  "permission denied",
			Data:     json.RawMessage(`{"error":{"status":"PERMISSION_DENIED"},"status_code":403}`),
		}
		err := classifyError(toolErr)
		var pe *ProviderError
		if !errors.As(err, &pe) {
			t.Fatalf("expected *ProviderError, got %T", err)
		}
		if pe.Code != "PERMISSION_DENIED" || pe.Status != 403 {
			t.Fatalf("got code=%q status=%d, want PERMISSION_DENIED/403", pe.Code, pe.Status)
		}
	})

	t.Run("falls back to ToolExecutionError provider fields", func(t *testing.T) {
		toolErr := &composio.ToolExecutionError{
			ToolSlug:       SlugCreateFolder,
			Message:        "rate limit exceeded",
			ProviderCode:   "userRateLimitExceeded",
			ProviderStatus: 429,
		}
		err := classifyError(toolErr)
		var pe *ProviderError
		if !errors.As(err, &pe) {
			t.Fatalf("expected *ProviderError, got %T", err)
		}
		if pe.Code != "userRateLimitExceeded" || pe.Status != 429 {
			t.Fatalf("got code=%q status=%d", pe.Code, pe.Status)
		}
	})

	t.Run("parseJSONScalar handles null, string, and number", func(t *testing.T) {
		if got := parseJSONScalar(json.RawMessage(`null`)); got != "" {
			t.Fatalf("null -> %q", got)
		}
		if got := parseJSONScalar(json.RawMessage(`"ERR_1"`)); got != "ERR_1" {
			t.Fatalf("string -> %q", got)
		}
		if got := parseJSONScalar(json.RawMessage(`403`)); got != "403" {
			t.Fatalf("number -> %q", got)
		}
	})
}
