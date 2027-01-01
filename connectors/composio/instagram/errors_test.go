package instagram_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"unicode/utf8"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

// TestProviderErrorClassification verifies Meta Graph API error extraction,
// sentinel matching, unwrapping to *composio.ToolExecutionError, Error()
// sanitization and length bounds, preservation of Composio platform errors,
// and secret redaction.
func TestProviderErrorClassification(t *testing.T) {
	t.Parallel()

	t.Run("structured_meta_graph_error", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		srv.HandleTool(instagram.SlugPublishMedia, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_meta_9007",
				Error:      "Media ID is not available\n\t(secret=ak_ig_secret_value_999)",
				Data: json.RawMessage(`{
					"status": 400,
					"error": {
						"code": 9007,
						"error_subcode": 2207027,
						"type": "OAuthException",
						"fbtrace_id": "fb_trace_123"
					}
				}`),
			}
		})

		base, err := composio.NewClient(
			composio.WithBaseURL(srv.URL()),
			composio.WithAPIKey(composio.NewSecret("ak_ig_secret_value_999")),
			composio.WithRetry(composio.NoRetry()),
		)
		if err != nil {
			t.Fatalf("composio.NewClient() error = %v", err)
		}
		ig, err := instagram.NewClient(base)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		_, _, err = ig.PublishMedia(t.Context(), instagram.PublishMediaParams{
			IGUserID:   "17841400000000001",
			CreationID: "cont_1",
		})
		if err == nil {
			t.Fatal("expected error")
		}
		if !errors.Is(err, instagram.ErrProviderAPI) {
			t.Fatalf("errors.Is(ErrProviderAPI) = false for %v", err)
		}
		if !errors.Is(err, composio.ErrProviderError) {
			t.Fatalf("errors.Is(ErrProviderError) = false for %v", err)
		}
		if !errors.Is(err, composio.ErrToolExecution) {
			t.Fatalf("errors.Is(ErrToolExecution) = false for %v", err)
		}

		var provErr *instagram.ProviderError
		if !errors.As(err, &provErr) {
			t.Fatalf("errors.As(*ProviderError) = false for %v", err)
		}
		if provErr.Code != "9007" || provErr.Subcode != "2207027" || provErr.Status != 400 {
			t.Fatalf("ProviderError = %+v", provErr)
		}
		if provErr.Type != "OAuthException" || provErr.FBTraceID != "fb_trace_123" || provErr.LogID != "log_meta_9007" {
			t.Fatalf("ProviderError metadata = %+v", provErr)
		}
		msg := provErr.Error()
		if !strings.Contains(msg, "[meta 9007/2207027]") || !strings.Contains(msg, "log_id=log_meta_9007") {
			t.Fatalf("Error() = %q", msg)
		}
		if strings.ContainsAny(msg, "\n\r\t") {
			t.Fatalf("Error() contains control characters: %q", msg)
		}
		if strings.Contains(msg, "ak_ig_secret_value_999") {
			t.Fatalf("Error() leaked API key: %q", msg)
		}

		var toolErr *composio.ToolExecutionError
		if !errors.As(err, &toolErr) {
			t.Fatalf("errors.As(*ToolExecutionError) = false")
		}
	})

	t.Run("string_code_and_status_code_field", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		srv.HandleTool(instagram.SlugGetUserInfo, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_meta_str",
				Error:      "Application does not have permission for this action",
				Data: json.RawMessage(`{
					"status_code": 403,
					"error": {
						"code": "10",
						"error_subcode": null,
						"type": "IGApiException"
					}
				}`),
			}
		})

		ig, _ := instagram.NewClient(srv.Client())
		_, _, err := ig.GetUserInfo(t.Context(), instagram.GetUserInfoParams{})
		var provErr *instagram.ProviderError
		if !errors.As(err, &provErr) {
			t.Fatalf("expected *ProviderError, got %T: %v", err, err)
		}
		if provErr.Code != "10" || provErr.Subcode != "" || provErr.Status != 403 {
			t.Fatalf("ProviderError = %+v", provErr)
		}
	})

	t.Run("message_based_meta_error_with_and_without_code", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		srv.HandleTool(instagram.SlugGetUserInfo, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Instagram Graph API returned (190) invalid token",
			}
		})
		ig, _ := instagram.NewClient(srv.Client())
		_, _, err := ig.GetUserInfo(t.Context(), instagram.GetUserInfoParams{})
		var provErr *instagram.ProviderError
		if !errors.As(err, &provErr) || provErr.Code != "190" {
			t.Fatalf("expected ProviderError code 190, got %+v, %v", provErr, err)
		}

		srv.HandleTool(instagram.SlugGetUserInfo, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Meta returned an unexpected failure",
			}
		})
		_, _, err = ig.GetUserInfo(t.Context(), instagram.GetUserInfoParams{})
		var provErr2 *instagram.ProviderError
		if !errors.As(err, &provErr2) || provErr2.Code != "" {
			t.Fatalf("expected ProviderError without code, got %+v, %v", provErr2, err)
		}
	})

	t.Run("error_formatting_bounds_and_utf8_truncation", func(t *testing.T) {
		longMsg := strings.Repeat("á", 350)
		e := &instagram.ProviderError{
			Status:  429,
			Message: longMsg + "\n\x7fline2",
			LogID:   strings.Repeat("L", 100),
		}
		formatted := e.Error()
		if len(formatted) > 512 {
			t.Fatalf("len(Error()) = %d, want <= 512", len(formatted))
		}
		if !utf8.ValidString(formatted) {
			t.Fatalf("Error() produced invalid UTF-8: %q", formatted)
		}
		if !strings.Contains(formatted, "instagram: tool failed [meta 429]") {
			t.Fatalf("Error() = %q", formatted)
		}
		if strings.ContainsAny(formatted, "\n\r\t\x7f") {
			t.Fatalf("Error() contains control chars: %q", formatted)
		}
	})

	t.Run("composio_platform_errors_are_not_provider_errors", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		srv.HandleTool(instagram.SlugGetUserInfo, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_comp_1",
				Error:      "No connected account found for user",
			}
		})
		ig, _ := instagram.NewClient(srv.Client())
		_, _, err := ig.GetUserInfo(t.Context(), instagram.GetUserInfoParams{})
		if !errors.Is(err, composio.ErrToolExecution) {
			t.Fatalf("expected ErrToolExecution, got %v", err)
		}
		if errors.Is(err, instagram.ErrProviderAPI) {
			t.Fatalf("expected Composio error not to match ErrProviderAPI: %v", err)
		}

		// Generic non-Meta tool execution error without hints or status >= 400.
		srv.HandleTool(instagram.SlugGetUserInfo, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				Error:      "transient worker failure",
			}
		})
		_, _, err = ig.GetUserInfo(t.Context(), instagram.GetUserInfoParams{})
		if !errors.Is(err, composio.ErrToolExecution) || errors.Is(err, instagram.ErrProviderAPI) {
			t.Fatalf("expected plain ToolExecutionError, got %T: %v", err, err)
		}
	})

	t.Run("http_api_error_passes_through_unchanged", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
		})
		ig, _ := instagram.NewClient(srv.Client())
		_, _, err := ig.GetUserInfo(t.Context(), instagram.GetUserInfoParams{})
		if !errors.Is(err, composio.ErrUnauthorized) {
			t.Fatalf("expected ErrUnauthorized, got %v", err)
		}
		if errors.Is(err, instagram.ErrProviderAPI) {
			t.Fatalf("HTTP 401 should not match ErrProviderAPI: %v", err)
		}
	})
}
