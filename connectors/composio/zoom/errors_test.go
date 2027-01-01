package zoom

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// TestProviderErrorFormattingAndRedaction verifies ProviderError formatting, unwrapping, and secret scrubbing.
func TestProviderErrorFormattingAndRedaction(t *testing.T) {
	t.Parallel()

	var nilErr *ProviderError
	if nilErr.Unwrap() != nil {
		t.Fatal("nil ProviderError.Unwrap() must return nil")
	}
	if nilErr.String() != "<nil>" {
		t.Fatalf("nil String() = %q", nilErr.String())
	}
	if !strings.Contains(nilErr.GoString(), "nil") {
		t.Fatalf("nil GoString() = %q", nilErr.GoString())
	}

	baseErr := &composio.ToolExecutionError{
		ToolSlug: SlugCreateMeeting,
		LogID:    "log_err_1",
		Message:  `Zoom failed with start_url https://us02web.zoom.us/s/83767991819?zak=eyJhbGciOi.secret and join https://us02web.zoom.us/j/83767991819?pwd=TopSecretPwd and {"password":"my-secret-pass","download_access_token":"tok_abc123"`,
	}
	pe := &ProviderError{
		ToolSlug: SlugCreateMeeting,
		LogID:    "log_err_1",
		Message:  baseErr.Message,
		Code:     "3001",
		Status:   404,
		Data:     json.RawMessage(`{"password":"raw-secret","start_url":"https://zoom.us/s/1?zak=zzz"}`),
		Err:      baseErr,
	}

	if !errors.Is(pe, ErrProviderAPI) {
		t.Fatal("ProviderError must match ErrProviderAPI")
	}
	if !errors.Is(pe, composio.ErrProviderError) {
		t.Fatal("ProviderError must match composio.ErrProviderError")
	}
	if !errors.Is(pe, baseErr) {
		t.Fatal("ProviderError must unwrap to ToolExecutionError")
	}

	formatted := []string{
		pe.Error(),
		pe.String(),
		pe.GoString(),
		fmt.Sprintf("%v", pe),
		fmt.Sprintf("%+v", pe),
		fmt.Sprintf("%#v", pe),
	}
	for _, s := range formatted {
		for _, secret := range []string{"eyJhbGciOi", "TopSecretPwd", "my-secret-pass", "tok_abc123", "raw-secret", "zzz"} {
			if strings.Contains(s, secret) {
				t.Errorf("secret %q leaked in formatted output: %s", secret, s)
			}
		}
	}

	// Empty slug, status fallback, control chars, and UTF-8 truncation.
	longMsg := "linha1\n\tlinha2  " + strings.Repeat("é", 400)
	pe2 := &ProviderError{
		Status:  429,
		Message: longMsg,
		LogID:   strings.Repeat("a", 80),
	}
	got := pe2.Error()
	if !strings.HasPrefix(got, "zoom: tool failed [zoom 429]: linha1 linha2 ") {
		t.Fatalf("unexpected Error() prefix: %q", got)
	}
	if len(got) > maxErrorStringBytes {
		t.Fatalf("Error() length %d exceeds %d", len(got), maxErrorStringBytes)
	}
}

// TestClassifyError verifies separation of Zoom API errors from Composio platform errors.
func TestClassifyError(t *testing.T) {
	t.Parallel()

	plain := errors.New("network timeout")
	if got := classifyError(plain); !errors.Is(got, plain) {
		t.Fatalf("non-ToolExecutionError should pass through, got %v", got)
	}

	// Composio platform errors remain untouched.
	platformErr := &composio.ToolExecutionError{
		ToolSlug: SlugListMeetings,
		Message:  "connected account not found for user",
	}
	if got := classifyError(platformErr); !errors.Is(got, platformErr) || errors.Is(got, ErrProviderAPI) {
		t.Fatalf("platform error should pass through, got %T", got)
	}

	// Non-provider tool error without provider signals remains untouched.
	neutralErr := &composio.ToolExecutionError{
		ToolSlug: SlugListMeetings,
		Message:  "unexpected local failure",
	}
	if got := classifyError(neutralErr); !errors.Is(got, neutralErr) || errors.Is(got, ErrProviderAPI) {
		t.Fatalf("neutral error should pass through, got %T", got)
	}

	// Upstream error with nested error.code and status_code.
	nestedErr := &composio.ToolExecutionError{
		ToolSlug: SlugGetMeeting,
		LogID:    "log_nested",
		Message:  `zoom error {"password":"secret123"}`,
		Data:     json.RawMessage(`{"status_code":404,"error":{"code":3001}}`),
	}
	gotNested := classifyError(nestedErr)
	var pe *ProviderError
	if !errors.As(gotNested, &pe) {
		t.Fatalf("expected *ProviderError, got %T", gotNested)
	}
	if pe.Code != "3001" || pe.Status != 404 {
		t.Fatalf("Code=%q Status=%d, want 3001/404", pe.Code, pe.Status)
	}
	if strings.Contains(pe.Message, "secret123") {
		t.Fatalf("secret leaked in classified Message: %q", pe.Message)
	}

	// Upstream error with error.status string and numeric HTTP-like code.
	statusStrErr := &composio.ToolExecutionError{
		ToolSlug: SlugGetMeeting,
		Message:  "rate limit exceeded",
		Data:     json.RawMessage(`{"error":{"status":"429"}}`),
	}
	gotStatusStr := classifyError(statusStrErr)
	if !errors.As(gotStatusStr, &pe) || pe.Code != "429" || pe.Status != 429 {
		t.Fatalf("expected Code=429 Status=429, got %+v", gotStatusStr)
	}

	// Upstream error using ProviderCode and ProviderStatus from base SDK.
	baseProviderErr := &composio.ToolExecutionError{
		ToolSlug:       SlugGetMeeting,
		ProviderCode:   "124",
		ProviderStatus: 401,
		Message:        "Invalid access token",
	}
	gotBase := classifyError(baseProviderErr)
	if !errors.As(gotBase, &pe) || pe.Code != "124" || pe.Status != 401 {
		t.Fatalf("expected Code=124 Status=401, got %+v", gotBase)
	}

	// parseJSONScalar branches.
	if parseJSONScalar(nil) != "" || parseJSONScalar(json.RawMessage("null")) != "" {
		t.Fatal("empty/null scalar should be empty")
	}
	if parseJSONScalar(json.RawMessage(`"ERR_ZOOM"`)) != "ERR_ZOOM" {
		t.Fatal("string scalar failed")
	}
	if parseJSONScalar(json.RawMessage(`3001`)) != "3001" {
		t.Fatal("numeric scalar failed")
	}
	if truncateUTF8("abc", 10) != "abc" {
		t.Fatal("short truncateUTF8 failed")
	}
	if truncateUTF8("aé", 2) != "a" {
		t.Fatalf("truncateUTF8 UTF-8 boundary = %q, want %q", truncateUTF8("aé", 2), "a")
	}
}
