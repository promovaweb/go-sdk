package youtube

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// TestProviderErrorMethodsAndRedaction verifies ProviderError wrapping and live stream secret redaction.
func TestProviderErrorMethodsAndRedaction(t *testing.T) {
	t.Parallel()

	baseErr := &composio.ToolExecutionError{
		ToolSlug: SlugCreateLiveStream,
		LogID:    "log_live_123",
		Message:  "stream failed for rtmps://a.rtmps.youtube.com/live2/secret-key-999 streamName=abcd-efgh-1234",
		Data:     json.RawMessage(`{"error":{"code":403,"status":"PERMISSION_DENIED"},"cdn":{"ingestionInfo":{"streamName":"abcd-efgh-1234","ingestionAddress":"rtmp://a.rtmp.youtube.com/live2"}}}`),
	}

	err := classifyError(baseErr)
	if !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
	if !errors.Is(err, composio.ErrProviderError) {
		t.Fatalf("expected composio.ErrProviderError, got %v", err)
	}

	var pe *ProviderError
	if !errors.As(err, &pe) {
		t.Fatalf("expected *ProviderError, got %T", err)
	}
	if !errors.Is(pe.Unwrap(), baseErr) {
		t.Fatalf("Unwrap() did not return underlying ToolExecutionError")
	}
	if pe.Status != 403 || pe.Code != "403" {
		t.Fatalf("unexpected status/code: status=%d code=%q", pe.Status, pe.Code)
	}

	errStr := pe.Error()
	if errStr != pe.String() {
		t.Fatalf("String() != Error(): %q vs %q", pe.String(), errStr)
	}
	for _, secret := range []string{"secret-key-999", "abcd-efgh-1234", "rtmp://a.rtmp", "rtmps://a.rtmps"} {
		if strings.Contains(errStr, secret) {
			t.Fatalf("error string leaked stream secret %q: %s", secret, errStr)
		}
		if strings.Contains(string(pe.Data), secret) {
			t.Fatalf("ProviderError.Data leaked stream secret %q: %s", secret, string(pe.Data))
		}
	}

	var nilPE *ProviderError
	if nilPE.Unwrap() != nil {
		t.Fatal("nil ProviderError.Unwrap() must return nil")
	}
}

// TestProviderErrorFormattingEdgeCases verifies control-character sanitization and UTF-8 truncation.
func TestProviderErrorFormattingEdgeCases(t *testing.T) {
	t.Parallel()

	pe := &ProviderError{
		Status:  500,
		Message: "line1\n\t  line2",
	}
	got := pe.Error()
	if !strings.Contains(got, "youtube: tool failed [youtube 500]: line1 line2") {
		t.Fatalf("unexpected error string: %q", got)
	}

	longPE := &ProviderError{
		ToolSlug: SlugUploadVideo,
		Code:     "quotaExceeded",
		LogID:    strings.Repeat("L", 100),
		Message:  strings.Repeat("é", 400),
	}
	longStr := longPE.Error()
	if len(longStr) > maxErrorStringBytes {
		t.Fatalf("error string length %d exceeds max %d", len(longStr), maxErrorStringBytes)
	}
	if !strings.Contains(longStr, "(log_id=") {
		t.Fatalf("expected truncated log_id suffix in %q", longStr)
	}
}

// TestClassifyErrorVariants verifies separation between Composio and YouTube API errors.
func TestClassifyErrorVariants(t *testing.T) {
	t.Parallel()

	plain := errors.New("network timeout")
	if !errors.Is(classifyError(plain), plain) {
		t.Fatal("non-ToolExecutionError must be returned unchanged")
	}

	composioErr := &composio.ToolExecutionError{
		ToolSlug: SlugSearch,
		Message:  "connected account not found",
	}
	if !errors.Is(classifyError(composioErr), composioErr) {
		t.Fatal("Composio platform error must be returned unchanged")
	}

	genericToolErr := &composio.ToolExecutionError{
		ToolSlug: SlugSearch,
		Message:  "unexpected empty response",
	}
	if !errors.Is(classifyError(genericToolErr), genericToolErr) {
		t.Fatal("unclassified ToolExecutionError without provider indicators must be returned unchanged")
	}

	cases := []struct {
		name string
		err  *composio.ToolExecutionError
		code string
		stat int
	}{
		{
			name: "top level code and status_code",
			err: &composio.ToolExecutionError{
				ToolSlug: SlugSearch,
				Message:  "upstream failure",
				Data:     json.RawMessage(`{"code":"QUOTA","status_code":429}`),
			},
			code: "QUOTA",
			stat: 429,
		},
		{
			name: "nested error status string",
			err: &composio.ToolExecutionError{
				ToolSlug: SlugSearch,
				Message:  "upstream failure",
				Data:     json.RawMessage(`{"error":{"status":"NOT_FOUND"}}`),
			},
			code: "NOT_FOUND",
			stat: 0,
		},
		{
			name: "provider fields on ToolExecutionError",
			err: &composio.ToolExecutionError{
				ToolSlug:       SlugSearch,
				Message:        "upstream failure",
				ProviderCode:   "videoNotFound",
				ProviderStatus: 404,
			},
			code: "videoNotFound",
			stat: 404,
		},
		{
			name: "message hint youtube",
			err: &composio.ToolExecutionError{
				ToolSlug: SlugSearch,
				Message:  "YouTube service temporarily unavailable",
			},
			code: "",
			stat: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := classifyError(tc.err)
			var pe *ProviderError
			if !errors.As(got, &pe) {
				t.Fatalf("expected *ProviderError, got %T (%v)", got, got)
			}
			if pe.Code != tc.code || pe.Status != tc.stat {
				t.Fatalf("got code=%q status=%d, want code=%q status=%d", pe.Code, pe.Status, tc.code, tc.stat)
			}
		})
	}
}

// TestErrorHelperUtilities verifies scalar parsing, sanitization, redaction, and truncation helpers.
func TestErrorHelperUtilities(t *testing.T) {
	t.Parallel()

	if parseJSONScalar(nil) != "" || parseJSONScalar(json.RawMessage("null")) != "" {
		t.Fatal("expected empty scalar for nil/null")
	}
	if parseJSONScalar(json.RawMessage("404")) != "404" {
		t.Fatal("expected 404")
	}
	if sanitizeErrorText("a  b\r\nc\x7fd") != "a b c d" {
		t.Fatalf("unexpected sanitizeErrorText: %q", sanitizeErrorText("a  b\r\nc\x7fd"))
	}
	if redactStreamSecrets("") != "" {
		t.Fatal("expected empty string")
	}
	if redactJSONStreamSecrets(nil) != nil {
		t.Fatal("expected nil")
	}
	if truncateUTF8("abc", 10) != "abc" {
		t.Fatal("expected unchanged short string")
	}
	if truncateUTF8("éé", 3) != "é" {
		t.Fatalf("expected clean UTF-8 cut, got %q", truncateUTF8("éé", 3))
	}
}
