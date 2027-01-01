package docs_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// TestProviderErrorFormattingAndUnwrap verifies ProviderError formatting,
// truncation, control character sanitization, Is, and Unwrap behavior.
func TestProviderErrorFormattingAndUnwrap(t *testing.T) {
	t.Parallel()

	var nilErr *docs.ProviderError
	if nilErr.Unwrap() != nil {
		t.Fatal("nil ProviderError.Unwrap() must return nil")
	}

	baseErr := &composio.ToolExecutionError{
		ToolSlug: docs.SlugCreateDocumentMarkdown,
		LogID:    "log_123",
		Message:  "Quota\n\tExceeded",
	}
	pe := &docs.ProviderError{
		ToolSlug: docs.SlugCreateDocumentMarkdown,
		LogID:    "log_123",
		Message:  "Quota\n\t  Exceeded by user",
		Code:     "429",
		Status:   429,
		Err:      baseErr,
	}

	if !errors.Is(pe, docs.ErrProviderAPI) {
		t.Fatal("ProviderError must match ErrProviderAPI")
	}
	if !errors.Is(pe, composio.ErrProviderError) {
		t.Fatal("ProviderError must match composio.ErrProviderError")
	}
	if !errors.Is(pe, baseErr) {
		t.Fatal("ProviderError must unwrap to ToolExecutionError")
	}
	got := pe.Error()
	if strings.ContainsAny(got, "\n\t\r") {
		t.Fatalf("Error() must not contain control chars: %q", got)
	}
	if !strings.Contains(got, "GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN") || !strings.Contains(got, "429") || !strings.Contains(got, "log_id=log_123") {
		t.Fatalf("unexpected Error() output: %q", got)
	}

	// Fallback slug and status-only branch.
	peStatus := &docs.ProviderError{Status: 403, Message: "Forbidden"}
	if s := peStatus.Error(); !strings.Contains(s, "tool failed [docs 403]: Forbidden") {
		t.Fatalf("unexpected status-only Error(): %q", s)
	}

	// Long UTF-8 message truncation with long LogID (including mid-rune cut).
	for _, prefix := range []string{"", "a"} {
		peLong := &docs.ProviderError{
			ToolSlug: docs.SlugSearchDocuments,
			LogID:    strings.Repeat("x", 100),
			Message:  prefix + strings.Repeat("á", 300),
		}
		formatted := peLong.Error()
		if len(formatted) > 512 {
			t.Fatalf("Error() length = %d, want <= 512", len(formatted))
		}
		if !strings.Contains(formatted, "(log_id=") {
			t.Fatalf("truncated Error() lost log_id suffix: %q", formatted)
		}
	}
}

// TestClassifyErrorSeparation verifies upstream Google Docs API failures become
// *ProviderError while Composio platform errors remain untouched (0001 R3).
func TestClassifyErrorSeparation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name         string
		resp         composio.ToolExecuteResponse
		wantProvider bool
		wantCode     string
		wantStatus   int
	}{
		{
			name: "composio connected account error stays platform error",
			resp: composio.ToolExecuteResponse{
				Successful: false,
				Error:      "No connected account found for user",
				LogID:      "log_plat_1",
			},
			wantProvider: false,
		},
		{
			name: "generic unknown tool error stays platform error",
			resp: composio.ToolExecuteResponse{
				Successful: false,
				Error:      "unexpected execution failure",
				LogID:      "log_plat_2",
			},
			wantProvider: false,
		},
		{
			name: "google nested error object with numeric code",
			resp: composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Rate limit exceeded",
				Data:       json.RawMessage(`{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}}`),
				LogID:      "log_gd_1",
			},
			wantProvider: true,
			wantCode:     "429",
			wantStatus:   429,
		},
		{
			name: "google nested error object with status string only",
			resp: composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Permission denied",
				Data:       json.RawMessage(`{"error":{"code":null,"status":"PERMISSION_DENIED"},"status_code":403}`),
				LogID:      "log_gd_2",
			},
			wantProvider: true,
			wantCode:     "PERMISSION_DENIED",
			wantStatus:   403,
		},
		{
			name: "top-level string code and status",
			resp: composio.ToolExecuteResponse{
				Successful: false,
				Error:      "Document not found",
				Data:       json.RawMessage(`{"code":"NOT_FOUND","status":404}`),
				LogID:      "log_gd_3",
			},
			wantProvider: true,
			wantCode:     "NOT_FOUND",
			wantStatus:   404,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := composiotest.NewServer(t)
			srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(tc.resp)
			})
			base, err := composio.NewClient(
				composio.WithAPIKey(composio.NewSecret("test-key")),
				composio.WithBaseURL(srv.URL()),
			)
			if err != nil {
				t.Fatalf("new composio client: %v", err)
			}
			cli, err := docs.NewClient(base)
			if err != nil {
				t.Fatalf("new docs client: %v", err)
			}

			_, _, err = cli.SearchDocuments(context.Background(), docs.SearchDocumentsParams{})
			if err == nil {
				t.Fatal("expected error")
			}
			var pe *docs.ProviderError
			gotProvider := errors.As(err, &pe)
			if gotProvider != tc.wantProvider {
				t.Fatalf("errors.As(ProviderError) = %v, want %v (err=%v)", gotProvider, tc.wantProvider, err)
			}
			if tc.wantProvider {
				if pe.Code != tc.wantCode {
					t.Fatalf("Code = %q, want %q", pe.Code, tc.wantCode)
				}
				if pe.Status != tc.wantStatus {
					t.Fatalf("Status = %d, want %d", pe.Status, tc.wantStatus)
				}
			}
		})
	}
}

// TestClassifyNonToolExecutionError verifies transport/HTTP errors are returned
// without being wrapped as ProviderError.
func TestClassifyNonToolExecutionError(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	srv := composiotest.NewServer(t)
	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-key")),
		composio.WithBaseURL(srv.URL()),
	)
	if err != nil {
		t.Fatalf("new composio client: %v", err)
	}
	cli, err := docs.NewClient(base)
	if err != nil {
		t.Fatalf("new docs client: %v", err)
	}

	_, _, err = cli.SearchDocuments(ctx, docs.SearchDocumentsParams{})
	if err == nil {
		t.Fatal("expected canceled context error")
	}
	if errors.Is(err, docs.ErrProviderAPI) {
		t.Fatalf("canceled context error must not be ErrProviderAPI: %v", err)
	}
}
