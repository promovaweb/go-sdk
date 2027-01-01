package linkedin_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// TestProviderErrorClassification verifies that LinkedIn API failures are
// wrapped in [*linkedin.ProviderError] (matching both [linkedin.ErrProviderAPI]
// and [composio.ErrProviderError] and unwrapping to [*composio.ToolExecutionError]),
// while Composio platform errors and HTTP errors remain unwrapped.
func TestProviderErrorClassification(t *testing.T) {
	t.Parallel()

	t.Run("serviceErrorCode_and_status_from_data", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_li_403",
				Error:      "Not enough permissions to access: POST /posts",
				Data:       json.RawMessage(`{"serviceErrorCode":100,"status":403}`),
			}
		})
		li, err := linkedin.NewClient(base)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		_, _, err = li.CreatePost(t.Context(), linkedin.CreatePostParams{
			Author:     "urn:li:organization:123",
			Commentary: "Company update",
		})
		if !errors.Is(err, linkedin.ErrProviderAPI) {
			t.Fatalf("err = %v, want ErrProviderAPI", err)
		}
		if !errors.Is(err, composio.ErrProviderError) {
			t.Fatalf("err = %v, want composio.ErrProviderError", err)
		}
		if !errors.Is(err, composio.ErrToolExecution) {
			t.Fatalf("err = %v, want composio.ErrToolExecution", err)
		}

		var pe *linkedin.ProviderError
		if !errors.As(err, &pe) {
			t.Fatalf("errors.As(ProviderError) failed for %v", err)
		}
		if pe.Code != "100" || pe.Status != 403 || pe.LogID != "log_li_403" {
			t.Fatalf("ProviderError = %+v", pe)
		}
		if !strings.Contains(pe.Error(), "[linkedin 100]") || !strings.Contains(pe.Error(), "log_id=log_li_403") {
			t.Fatalf("Error() = %q", pe.Error())
		}

		var toolErr *composio.ToolExecutionError
		if !errors.As(err, &toolErr) || toolErr.LogID != "log_li_403" {
			t.Fatalf("Unwrap to ToolExecutionError = %+v", toolErr)
		}
	})

	t.Run("string_serviceErrorCode_and_status_code_field", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_str_code",
				Error:      "permission denied",
				Data:       json.RawMessage(`{"serviceErrorCode":"ACCESS_DENIED","status_code":403}`),
			}
		})
		li, _ := linkedin.NewClient(base)
		_, _, err := li.GetOrgPageStats(t.Context(), linkedin.GetOrgPageStatsParams{
			Organization: "urn:li:organization:1",
		})
		var pe *linkedin.ProviderError
		if !errors.As(err, &pe) || pe.Code != "ACCESS_DENIED" || pe.Status != 403 {
			t.Fatalf("ProviderError = %+v, err = %v", pe, err)
		}
	})

	t.Run("message_heuristic_w_organization_social", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_scope",
				Error:      "403 Forbidden: missing w_organization_social for urn:li:organization:1",
			}
		})
		li, _ := linkedin.NewClient(base)
		_, _, err := li.GetOrgPageStats(t.Context(), linkedin.GetOrgPageStatsParams{
			Organization: "urn:li:organization:1",
		})
		if !errors.Is(err, linkedin.ErrProviderAPI) {
			t.Fatalf("err = %v, want ErrProviderAPI", err)
		}
	})

	t.Run("composio_platform_error_stays_unwrapped", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_platform",
				Error:      "connected account ca_123 is not active",
			}
		})
		li, _ := linkedin.NewClient(base)
		_, _, err := li.GetMyInfo(t.Context(), linkedin.GetMyInfoParams{})
		if !errors.Is(err, composio.ErrToolExecution) {
			t.Fatalf("err = %v, want ErrToolExecution", err)
		}
		if errors.Is(err, linkedin.ErrProviderAPI) {
			t.Fatalf("Composio platform error should not match ErrProviderAPI: %v", err)
		}
	})

	t.Run("generic_tool_error_without_linkedin_signal_stays_unwrapped", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_generic",
				Error:      "unexpected execution failure",
				Data:       json.RawMessage(`{"serviceErrorCode":null}`),
			}
		})
		li, _ := linkedin.NewClient(base)
		_, _, err := li.GetMyInfo(t.Context(), linkedin.GetMyInfoParams{})
		if !errors.Is(err, composio.ErrToolExecution) {
			t.Fatalf("err = %v, want ErrToolExecution", err)
		}
		if errors.Is(err, linkedin.ErrProviderAPI) {
			t.Fatalf("generic tool error should not match ErrProviderAPI: %v", err)
		}
	})

	t.Run("http_error_stays_unwrapped", func(t *testing.T) {
		t.Parallel()

		srv := composiotest.NewServer(t)
		srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"invalid api key"}`))
		})
		li, _ := linkedin.NewClient(srv.Client())
		_, _, err := li.GetMyInfo(t.Context(), linkedin.GetMyInfoParams{})
		if !errors.Is(err, composio.ErrUnauthorized) {
			t.Fatalf("err = %v, want ErrUnauthorized", err)
		}
		if errors.Is(err, linkedin.ErrProviderAPI) {
			t.Fatalf("HTTP error should not match ErrProviderAPI: %v", err)
		}
	})

	t.Run("secret_redaction_preserved_in_provider_error", func(t *testing.T) {
		t.Parallel()

		const secretKey = "ak_synctest_123456"
		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_redact",
				Error:      "LinkedIn rejected token " + secretKey,
				Data:       json.RawMessage(`{"serviceErrorCode":65600,"status":401,"echo":"` + secretKey + `"}`),
			}
		})
		li, _ := linkedin.NewClient(base)
		_, _, err := li.GetMyInfo(t.Context(), linkedin.GetMyInfoParams{})
		var pe *linkedin.ProviderError
		if !errors.As(err, &pe) {
			t.Fatalf("expected ProviderError, got %v", err)
		}
		if strings.Contains(pe.Error(), secretKey) || strings.Contains(string(pe.Data), secretKey) {
			t.Fatalf("secret leaked in ProviderError: %s / %s", pe.Error(), string(pe.Data))
		}
	})
}

// TestProviderErrorFormattingEdgeCases covers nil Unwrap, empty slug, status
// without serviceErrorCode, control-character sanitization, and UTF-8
// truncation in [*linkedin.ProviderError.Error].
func TestProviderErrorFormattingEdgeCases(t *testing.T) {
	t.Parallel()

	var nilErr *linkedin.ProviderError
	if nilErr.Unwrap() != nil {
		t.Fatal("nil ProviderError.Unwrap() must return nil")
	}
	emptyErr := &linkedin.ProviderError{}
	if emptyErr.Unwrap() != nil {
		t.Fatal("ProviderError with nil Err must unwrap to nil")
	}
	if s := emptyErr.Error(); s != "linkedin: tool failed [linkedin]" {
		t.Fatalf("empty Error() = %q", s)
	}

	statusOnly := &linkedin.ProviderError{
		ToolSlug: linkedin.SlugCreatePost,
		Status:   403,
		Message:  "forbidden\n\t  by   LinkedIn\x7f",
		LogID:    "log_1",
	}
	got := statusOnly.Error()
	if !strings.Contains(got, "[linkedin 403]") || !strings.Contains(got, "forbidden by LinkedIn") || strings.Contains(got, "\n") {
		t.Fatalf("statusOnly.Error() = %q", got)
	}

	// Long multi-byte message triggers UTF-8 safe truncation mid-rune.
	for _, prefix := range []string{"", "a"} {
		longErr := &linkedin.ProviderError{
			ToolSlug: linkedin.SlugCreatePost,
			Status:   500,
			Message:  prefix + strings.Repeat("é", 600),
			LogID:    strings.Repeat("x", 80),
		}
		truncated := longErr.Error()
		if len(truncated) > 512 {
			t.Fatalf("truncated length = %d, want <= 512", len(truncated))
		}
		if !strings.Contains(truncated, "(log_id=") {
			t.Fatalf("truncated missing log_id suffix: %q", truncated)
		}
	}
}
