package calendar_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

// TestProviderErrorClassification verifies that Google Calendar API failures
// are wrapped in [*calendar.ProviderError] (matching both
// [calendar.ErrProviderAPI] and [composio.ErrProviderError] and unwrapping to
// [*composio.ToolExecutionError]), while Composio platform errors and HTTP
// errors remain unwrapped.
func TestProviderErrorClassification(t *testing.T) {
	t.Parallel()

	t.Run("nested_error_code_and_status", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_cal_403",
				Error:      "Insufficient Permission",
				Data:       json.RawMessage(`{"error":{"code":403,"status":"PERMISSION_DENIED"}}`),
			}
		})
		cal, err := calendar.NewClient(base)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		_, _, err = cal.ListEvents(t.Context(), calendar.ListEventsParams{CalendarID: "primary"})
		if !errors.Is(err, calendar.ErrProviderAPI) {
			t.Fatalf("err = %v, want ErrProviderAPI", err)
		}
		if !errors.Is(err, composio.ErrProviderError) {
			t.Fatalf("err = %v, want composio.ErrProviderError", err)
		}
		if !errors.Is(err, composio.ErrToolExecution) {
			t.Fatalf("err = %v, want composio.ErrToolExecution", err)
		}

		var pe *calendar.ProviderError
		if !errors.As(err, &pe) {
			t.Fatalf("errors.As(ProviderError) failed for %v", err)
		}
		if pe.Code != "403" || pe.Status != 403 || pe.LogID != "log_cal_403" {
			t.Fatalf("ProviderError = %+v", pe)
		}
		if !strings.Contains(pe.Error(), "[calendar 403]") || !strings.Contains(pe.Error(), "log_id=log_cal_403") {
			t.Fatalf("Error() = %q", pe.Error())
		}

		var toolErr *composio.ToolExecutionError
		if !errors.As(err, &toolErr) || toolErr.LogID != "log_cal_403" {
			t.Fatalf("Unwrap to ToolExecutionError = %+v", toolErr)
		}
	})

	t.Run("top_level_string_code_and_status_code", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_str_code",
				Error:      "calendar not found",
				Data:       json.RawMessage(`{"code":"NOT_FOUND","status_code":404}`),
			}
		})
		cal, _ := calendar.NewClient(base)
		_, _, err := cal.GetCalendar(t.Context(), calendar.GetCalendarParams{CalendarID: "missing"})
		var pe *calendar.ProviderError
		if !errors.As(err, &pe) || pe.Code != "NOT_FOUND" || pe.Status != 404 {
			t.Fatalf("ProviderError = %+v, err = %v", pe, err)
		}
	})

	t.Run("nested_error_status_when_code_missing", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_status_only",
				Error:      "quota exceeded",
				Data:       json.RawMessage(`{"error":{"status":"RESOURCE_EXHAUSTED"}}`),
			}
		})
		cal, _ := calendar.NewClient(base)
		_, _, err := cal.ListCalendars(t.Context(), calendar.ListCalendarsParams{})
		var pe *calendar.ProviderError
		if !errors.As(err, &pe) || pe.Code != "RESOURCE_EXHAUSTED" {
			t.Fatalf("ProviderError = %+v, err = %v", pe, err)
		}
	})

	t.Run("message_heuristic_rate_limit", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_rate",
				Error:      "Google Calendar API rate limit exceeded",
			}
		})
		cal, _ := calendar.NewClient(base)
		_, _, err := cal.ListCalendars(t.Context(), calendar.ListCalendarsParams{})
		if !errors.Is(err, calendar.ErrProviderAPI) {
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
		cal, _ := calendar.NewClient(base)
		_, _, err := cal.GetCurrentUser(t.Context(), calendar.GetCurrentUserParams{})
		if !errors.Is(err, composio.ErrToolExecution) {
			t.Fatalf("err = %v, want ErrToolExecution", err)
		}
		if errors.Is(err, calendar.ErrProviderAPI) {
			t.Fatalf("Composio platform error should not match ErrProviderAPI: %v", err)
		}
	})

	t.Run("generic_tool_error_without_provider_signal_stays_unwrapped", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_generic",
				Error:      "unexpected execution failure",
				Data:       json.RawMessage(`{"code":null}`),
			}
		})
		cal, _ := calendar.NewClient(base)
		_, _, err := cal.GetCurrentUser(t.Context(), calendar.GetCurrentUserParams{})
		if !errors.Is(err, composio.ErrToolExecution) {
			t.Fatalf("err = %v, want ErrToolExecution", err)
		}
		if errors.Is(err, calendar.ErrProviderAPI) {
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
		cal, _ := calendar.NewClient(srv.Client())
		_, _, err := cal.GetCurrentUser(t.Context(), calendar.GetCurrentUserParams{})
		if !errors.Is(err, composio.ErrUnauthorized) {
			t.Fatalf("err = %v, want ErrUnauthorized", err)
		}
		if errors.Is(err, calendar.ErrProviderAPI) {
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
				Error:      "Google Calendar rejected token " + secretKey,
				Data:       json.RawMessage(`{"code":401,"status":401,"echo":"` + secretKey + `"}`),
			}
		})
		cal, _ := calendar.NewClient(base)
		_, _, err := cal.GetCurrentUser(t.Context(), calendar.GetCurrentUserParams{})
		var pe *calendar.ProviderError
		if !errors.As(err, &pe) {
			t.Fatalf("expected ProviderError, got %v", err)
		}
		if strings.Contains(pe.Error(), secretKey) || strings.Contains(string(pe.Data), secretKey) {
			t.Fatalf("secret leaked in ProviderError: %s / %s", pe.Error(), string(pe.Data))
		}
	})
}

// TestProviderErrorFormattingEdgeCases covers nil Unwrap, empty slug, status
// without code, control-character sanitization, and UTF-8 truncation in
// [*calendar.ProviderError.Error].
func TestProviderErrorFormattingEdgeCases(t *testing.T) {
	t.Parallel()

	var nilErr *calendar.ProviderError
	if nilErr.Unwrap() != nil {
		t.Fatal("nil ProviderError.Unwrap() must return nil")
	}
	emptyErr := &calendar.ProviderError{}
	if emptyErr.Unwrap() != nil {
		t.Fatal("ProviderError with nil Err must unwrap to nil")
	}
	if s := emptyErr.Error(); s != "calendar: tool failed [calendar]" {
		t.Fatalf("empty Error() = %q", s)
	}

	statusOnly := &calendar.ProviderError{
		ToolSlug: calendar.SlugCreateEvent,
		Status:   403,
		Message:  "forbidden\n\t  by   Google Calendar\x7f",
		LogID:    "log_1",
	}
	got := statusOnly.Error()
	if !strings.Contains(got, "[calendar 403]") || !strings.Contains(got, "forbidden by Google Calendar") || strings.Contains(got, "\n") {
		t.Fatalf("statusOnly.Error() = %q", got)
	}

	for _, prefix := range []string{"", "a"} {
		longErr := &calendar.ProviderError{
			ToolSlug: calendar.SlugCreateEvent,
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
