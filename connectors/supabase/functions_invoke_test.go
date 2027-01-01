package supabase_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
)

// TestFunctionsClientAllModes verifies JSON, text, binary, and streaming Edge
// Function invocations, header isolation, DownloadOptions.MaxBytes, and no-retry.
func TestFunctionsClientAllModes(t *testing.T) {
	t.Parallel()

	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		if r.Header.Get("apikey") != "sb_publishable_fn_key_123" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"missing apikey"}`))
			return
		}
		switch r.URL.Path {
		case "/functions/v1/json-fn":
			if r.Header.Get("X-Trace") != "abc" || r.URL.Query().Get("mode") != "fast" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "/functions/v1/text-fn":
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("plain response"))
		case "/functions/v1/bin-fn":
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write([]byte{0xde, 0xad, 0xbe, 0xef})
		case "/functions/v1/stream-fn":
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("chunk-1-chunk-2"))
		case "/functions/v1/fail-fn":
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"message":"busy"}`))
		case "/functions/v1/redir-fn":
			http.Redirect(w, r, "/functions/v1/text-fn", http.StatusTemporaryRedirect)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	fns, err := supabase.NewFunctionsClient(
		supabase.WithProjectURL(srv.URL),
		supabase.WithAPIKey(supabase.NewSecret("sb_publishable_fn_key_123")),
		supabase.WithUserToken(supabase.NewSecret("user.jwt.token")),
		supabase.WithRetry(supabase.RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
	)
	if err != nil {
		t.Fatalf("NewFunctionsClient: %v", err)
	}
	ctx := context.Background()

	// JSON with custom method, headers, query, body.
	var jOut struct {
		OK bool `json:"ok"`
	}
	_, err = fns.InvokeJSON(ctx, "json-fn", &supabase.InvokeOptions{
		Method:  http.MethodPut,
		Headers: http.Header{"X-Trace": {"abc"}},
		Query:   url.Values{"mode": {"fast"}},
		Body:    map[string]string{"hi": "there"},
	}, &jOut)
	if err != nil || !jOut.OK {
		t.Fatalf("InvokeJSON = %+v, %v", jOut, err)
	}

	// Text.
	txt, _, err := fns.InvokeText(ctx, "text-fn", nil)
	if err != nil || txt != "plain response" {
		t.Fatalf("InvokeText = %q, %v", txt, err)
	}

	// Bytes with RawBody.
	raw, _, err := fns.InvokeBytes(ctx, "bin-fn", &supabase.InvokeOptions{
		RawBody:     []byte("raw"),
		ContentType: "application/octet-stream",
	})
	if err != nil || len(raw) != 4 || raw[0] != 0xde {
		t.Fatalf("InvokeBytes = %x, %v", raw, err)
	}

	// Stream with StreamBody and MaxBytes.
	rc, _, err := fns.InvokeStream(ctx, "stream-fn", &supabase.InvokeOptions{
		StreamBody:  strings.NewReader("stream-in"),
		ContentType: "text/plain",
		Download:    &supabase.DownloadOptions{MaxBytes: 1024},
	})
	if err != nil {
		t.Fatalf("InvokeStream: %v", err)
	}
	data, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil || string(data) != "chunk-1-chunk-2" {
		t.Fatalf("InvokeStream read = %q, %v", string(data), err)
	}

	// Stream exceeding DownloadOptions.MaxBytes returns ErrResponseTooLarge.
	rc2, _, err := fns.InvokeStream(ctx, "stream-fn", &supabase.InvokeOptions{
		Download: &supabase.DownloadOptions{MaxBytes: 5},
	})
	if err != nil {
		t.Fatalf("InvokeStream small cap: %v", err)
	}
	_, err = io.ReadAll(rc2)
	_ = rc2.Close()
	if !errors.Is(err, supabase.ErrResponseTooLarge) {
		t.Fatalf("expected ErrResponseTooLarge, got %v", err)
	}

	// Never retries even on GET + 503.
	attempts.Store(0)
	if _, _, err := fns.InvokeText(ctx, "fail-fn", &supabase.InvokeOptions{Method: http.MethodGet}); !errors.Is(err, supabase.ErrServer) {
		t.Fatalf("expected ErrServer, got %v", err)
	}
	if attempts.Load() != 1 {
		t.Fatalf("attempts = %d, want 1", attempts.Load())
	}

	// Never follows redirects.
	if _, _, err := fns.InvokeText(ctx, "redir-fn", &supabase.InvokeOptions{Method: http.MethodGet}); err == nil {
		t.Fatal("expected redirect blocked error")
	}

	// Validation errors.
	if _, err := fns.InvokeJSON(ctx, "", nil, nil); err == nil {
		t.Error("expected invalid slug error")
	}
	if _, _, err := fns.InvokeText(ctx, "..", nil); err == nil {
		t.Error("expected traversal slug error")
	}
	if _, _, err := fns.InvokeBytes(ctx, "ok", &supabase.InvokeOptions{Method: "BAD METHOD"}); err == nil {
		t.Error("expected invalid method error")
	}
	if _, _, err := fns.InvokeStream(ctx, "ok", &supabase.InvokeOptions{Headers: http.Header{"Bad Name": {"x"}}}); err == nil {
		t.Error("expected invalid header name error")
	}
	if _, _, err := fns.InvokeStream(ctx, "ok", &supabase.InvokeOptions{Headers: http.Header{"Authorization": {"Bearer x"}}}); err == nil {
		t.Error("expected restricted header error")
	}
	if _, _, err := fns.InvokeStream(ctx, "ok", &supabase.InvokeOptions{Headers: http.Header{"X-Test": {"bad\r\nval"}}}); err == nil {
		t.Error("expected invalid header value error")
	}
	// Reject slashes, backslashes, and traversal in function slug before sending.
	for _, badSlug := range []string{"a/b", "a\\b", ".", ".."} {
		if _, _, err := fns.InvokeText(ctx, badSlug, nil); err == nil {
			t.Errorf("slug %q succeeded, want error", badSlug)
		}
	}
	// Reject invalid sub-paths in InvokeOptions.Path before sending.
	for _, badPath := range []string{"a//b", "a/./b", "a/../b", "a/b/", ".", ".."} {
		if _, _, err := fns.InvokeText(ctx, "api", &supabase.InvokeOptions{Path: badPath}); err == nil {
			t.Errorf("path %q succeeded, want error", badPath)
		}
	}
}

// TestFunctionsClientInvokePath verifies that InvokeOptions.Path appends
// individually escaped path segments to /functions/v1/{slug} without encoding
// slashes as %2F.
func TestFunctionsClientInvokePath(t *testing.T) {
	t.Parallel()

	var gotPath, gotRawPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotRawPath = r.URL.EscapedPath()
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("routed"))
	}))
	defer srv.Close()

	fns, err := supabase.NewFunctionsClient(
		supabase.WithProjectURL(srv.URL),
		supabase.WithAPIKey(supabase.NewSecret("sb_publishable_path_key")),
	)
	if err != nil {
		t.Fatalf("NewFunctionsClient: %v", err)
	}

	txt, _, err := fns.InvokeText(context.Background(), "api", &supabase.InvokeOptions{
		Method: http.MethodGet,
		Path:   "/v2/orders/item 42",
	})
	if err != nil || txt != "routed" {
		t.Fatalf("InvokeText with Path = %q, %v", txt, err)
	}
	if gotPath != "/functions/v1/api/v2/orders/item 42" || gotRawPath != "/functions/v1/api/v2/orders/item%2042" {
		t.Fatalf("unexpected routed path: path=%q raw=%q", gotPath, gotRawPath)
	}

	// Single leading slash "/" maps to the function root.
	if _, _, err := fns.InvokeText(context.Background(), "api", &supabase.InvokeOptions{Path: "/"}); err != nil {
		t.Fatalf("InvokeText root slash: %v", err)
	}
	if gotPath != "/functions/v1/api" {
		t.Fatalf("root slash path = %q, want /functions/v1/api", gotPath)
	}
}
