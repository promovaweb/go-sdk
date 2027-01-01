package n8n

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestWebhooksCoreAndAuthIsolation verifies production, test, waiting, and raw
// webhook calls, separate webhook base URL, subpath preservation, never sending
// X-N8N-API-KEY, never retrying, and all WebhookAuth variants.
func TestWebhooksCoreAndAuthIsolation(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("X-N8N-API-KEY") != "" {
			t.Errorf("webhook call leaked X-N8N-API-KEY: %q", r.Header.Get("X-N8N-API-KEY"))
		}
		switch r.URL.Path {
		case "/edge/webhook/orders/created":
			if r.Header.Get("X-Hook-Token") != "hook_secret_123456" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"accepted":true}`))
		case "/edge/webhook-test/not-listening":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"The requested webhook \"not-listening\" is not registered."}`))
		case "/edge/webhook-waiting/exec_42":
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("resumed"))
		case "/edge/webhook/fail503":
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"message":"busy"}`))
		case "/edge/webhook/redirect":
			http.Redirect(w, r, "/edge/webhook/orders/created", http.StatusFound)
		case "/edge/webhook/basic":
			u, p, ok := r.BasicAuth()
			if !ok || u != "hookuser" || p != "hookpass_12345" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte("ok-basic"))
		case "/edge/webhook/bearer":
			if r.Header.Get("Authorization") != "Bearer jwt_hook_12345" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte("ok-bearer"))
		case "/edge/webhook/form":
			if err := r.ParseForm(); err != nil || r.Form.Get("k") != "v" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte("ok-form"))
		case "/edge/webhook/raw":
			b, _ := io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(b)
		case "/edge/webhook/multipart":
			_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			mr := multipart.NewReader(r.Body, params["boundary"])
			var gotField, gotFile, gotFileName string
			for {
				part, err := mr.NextPart()
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				b, _ := io.ReadAll(part)
				if part.FormName() == "note" {
					gotField = string(b)
				} else if part.FormName() == "file" {
					gotFile = string(b)
					gotFileName = part.FileName()
				}
			}
			if gotField != "hello" || gotFile != "binary-data" || !strings.Contains(gotFileName, "relatório") {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte("ok-multipart"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL+"/n8n"),
		WithWebhookBaseURL(srv.URL+"/edge"),
		WithAPIKey(NewSecret("api_key_must_never_reach_webhook")),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: time.Millisecond}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()

	// Production JSON + Header auth
	res, err := c.Webhooks.CallProduction(ctx, "orders/created", WebhookRequest{
		Auth:    WebhookAuthHeader("X-Hook-Token", NewSecret("hook_secret_123456")),
		Headers: http.Header{"X-Trace": {"t1"}},
		Query:   url.Values{"env": {"prod"}},
		JSON:    map[string]any{"id": 1},
	})
	if err != nil {
		t.Fatalf("CallProduction: %v", err)
	}
	var decoded struct {
		Accepted bool `json:"accepted"`
	}
	if decErr := res.DecodeJSON(&decoded); decErr != nil || !decoded.Accepted {
		t.Fatalf("DecodeJSON = (%+v, %v)", decoded, decErr)
	}

	// Test webhook 404 returns ErrWebhookNotRegistered AND ErrNotFound
	_, err = c.Webhooks.CallTest(ctx, "not-listening", WebhookRequest{Auth: WebhookAuthNone()})
	if !errors.Is(err, ErrWebhookNotRegistered) || !errors.Is(err, ErrNotFound) {
		t.Fatalf("CallTest 404 err = %v, want ErrWebhookNotRegistered + ErrNotFound", err)
	}
	if !strings.Contains(err.Error(), "Listen for test event") {
		t.Fatalf("CallTest 404 error message missing guidance: %v", err)
	}

	// Waiting webhook + text response
	wRes, err := c.Webhooks.CallWaiting(ctx, "exec_42", WebhookRequest{Method: http.MethodGet})
	if err != nil || wRes.Text() != "resumed" {
		t.Fatalf("CallWaiting = (%+v, %v)", wRes, err)
	}

	// CallRaw, CallTestRaw, CallWaitingRaw
	stream, err := c.Webhooks.CallRaw(ctx, "orders/created", WebhookRequest{
		Auth: WebhookAuthHeader("X-Hook-Token", NewSecret("hook_secret_123456")),
	})
	if err != nil {
		t.Fatalf("CallRaw: %v", err)
	}
	streamBytes, err := io.ReadAll(stream.Body)
	if err != nil || !strings.Contains(string(streamBytes), "accepted") {
		t.Fatalf("CallRaw read = (%q, %v)", string(streamBytes), err)
	}
	if closeErr := stream.Close(); closeErr != nil {
		t.Fatalf("stream.Close: %v", closeErr)
	}
	var nilStream *WebhookStream
	if closeErr := nilStream.Close(); closeErr != nil {
		t.Fatalf("nil stream.Close: %v", closeErr)
	}
	if _, rawErr := c.Webhooks.CallTestRaw(ctx, "not-listening", WebhookRequest{}); !errors.Is(rawErr, ErrWebhookNotRegistered) {
		t.Fatalf("CallTestRaw 404 = %v", rawErr)
	}
	wStream, err := c.Webhooks.CallWaitingRaw(ctx, "exec_42", WebhookRequest{Method: http.MethodGet})
	if err != nil {
		t.Fatalf("CallWaitingRaw: %v", err)
	}
	_ = wStream.Close()

	// Webhooks NEVER retry on 503 and NEVER follow redirects
	calls.Store(0)
	if _, callErr := c.Webhooks.Call(ctx, "fail503", WebhookRequest{Method: http.MethodGet}); !errors.Is(callErr, ErrServer) {
		t.Fatalf("Call 503 err = %v", callErr)
	}
	if calls.Load() != 1 {
		t.Fatalf("webhook retried %d times, want 1", calls.Load())
	}
	if _, redirErr := c.Webhooks.Call(ctx, "redirect", WebhookRequest{Method: http.MethodGet}); !errors.Is(redirErr, errRedirectBlocked) {
		t.Fatalf("Call redirect err = %v, want errRedirectBlocked", redirErr)
	}

	// Basic, Bearer, Form, Raw, Multipart (with accented filename and quotes)
	if r, callErr := c.Webhooks.Call(ctx, "basic", WebhookRequest{Auth: WebhookAuthBasic("hookuser", NewSecret("hookpass_12345"))}); callErr != nil || r.Text() != "ok-basic" {
		t.Fatalf("basic = (%+v, %v)", r, callErr)
	}
	if r, callErr := c.Webhooks.Call(ctx, "bearer", WebhookRequest{Auth: WebhookAuthBearer(NewSecret("jwt_hook_12345"))}); callErr != nil || r.Text() != "ok-bearer" {
		t.Fatalf("bearer = (%+v, %v)", r, callErr)
	}
	if r, callErr := c.Webhooks.Call(ctx, "form", WebhookRequest{Form: url.Values{"k": {"v"}}}); callErr != nil || r.Text() != "ok-form" {
		t.Fatalf("form = (%+v, %v)", r, callErr)
	}
	if r, callErr := c.Webhooks.Call(ctx, "raw", WebhookRequest{RawBody: []byte("abc"), RawContentType: "application/octet-stream"}); callErr != nil || r.Text() != "abc" {
		t.Fatalf("raw = (%+v, %v)", r, callErr)
	}
	if r, callErr := c.Webhooks.Call(ctx, "multipart", WebhookRequest{
		MultipartFields: map[string]string{"note": "hello"},
		MultipartFiles: []MultipartFile{{
			FieldName:   "file",
			FileName:    `relatório "final".bin`,
			ContentType: "application/octet-stream",
			Reader:      bytes.NewReader([]byte("binary-data")),
		}},
	}); callErr != nil || r.Text() != "ok-multipart" {
		t.Fatalf("multipart = (%+v, %v)", r, callErr)
	}
}

// TestWebhooksValidationAndStreamingGuards verifies header-injection rejection,
// blocked-reader immediate cancellation, inactivity timeout, and response size
// limits.
func TestWebhooksValidationAndStreamingGuards(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/webhook/huge":
			_, _ = w.Write([]byte(strings.Repeat("a", 256)))
		case "/webhook/stalled":
			w.WriteHeader(http.StatusOK)
			if fl, ok := w.(http.Flusher); ok {
				fl.Flush()
			}
			<-r.Context().Done()
		default:
			_, _ = io.Copy(io.Discard, r.Body)
			_, _ = w.Write([]byte("ok"))
		}
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithMaxResponseBytes(64))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// Nil response helpers
	var nilResp *WebhookResponse
	if nilResp.Text() != "" {
		t.Fatal("nil WebhookResponse.Text() must be empty")
	}
	if decErr := nilResp.DecodeJSON(&struct{}{}); decErr == nil {
		t.Fatal("nil WebhookResponse.DecodeJSON() must error")
	}

	// Validation errors
	cases := []struct {
		name string
		ctx  context.Context
		path string
		req  WebhookRequest
	}{
		{"nil ctx", nil, "p", WebhookRequest{}},
		{"bad method", context.Background(), "p", WebhookRequest{Method: "BAD METHOD"}},
		{"empty path", context.Background(), "  ", WebhookRequest{}},
		{"query in path", context.Background(), "p?x=1", WebhookRequest{}},
		{"dotdot path", context.Background(), "a/../b", WebhookRequest{}},
		{"multiple body types", context.Background(), "p", WebhookRequest{JSON: "a", Form: url.Values{"k": {"v"}}}},
		{"unmarshalable json", context.Background(), "p", WebhookRequest{JSON: make(chan int)}},
		{"crlf raw content type", context.Background(), "p", WebhookRequest{RawBody: []byte("a"), RawContentType: "text/plain\r\nX-Evil: 1"}},
		{"invalid header name", context.Background(), "p", WebhookRequest{Headers: http.Header{"Bad Name": {"v"}}}},
		{"invalid header value", context.Background(), "p", WebhookRequest{Headers: http.Header{"X-Test": {"a\nb"}}}},
		{"empty basic auth", context.Background(), "p", WebhookRequest{Auth: WebhookAuthBasic("", Secret{})}},
		{"bad header auth name", context.Background(), "p", WebhookRequest{Auth: WebhookAuthHeader("Bad Name", NewSecret("x"))}},
		{"empty header auth val", context.Background(), "p", WebhookRequest{Auth: WebhookAuthHeader("X-Key", Secret{})}},
		{"empty bearer auth", context.Background(), "p", WebhookRequest{Auth: WebhookAuthBearer(Secret{})}},
		{"multipart header injection content-type", context.Background(), "p", WebhookRequest{
			MultipartFiles: []MultipartFile{{
				FieldName:   "file",
				FileName:    "a.txt",
				ContentType: "text/plain\r\nX-Injected: yes",
				Reader:      strings.NewReader("x"),
			}},
		}},
		{"multipart invalid mime type", context.Background(), "p", WebhookRequest{
			MultipartFiles: []MultipartFile{{
				FieldName:   "file",
				FileName:    "a.txt",
				ContentType: "not/a/valid/mime",
				Reader:      strings.NewReader("x"),
			}},
		}},
		{"multipart control char filename", context.Background(), "p", WebhookRequest{
			MultipartFiles: []MultipartFile{{
				FieldName: "file",
				FileName:  "bad\nname.txt",
				Reader:    strings.NewReader("x"),
			}},
		}},
		{"multipart empty field name", context.Background(), "p", WebhookRequest{
			MultipartFiles: []MultipartFile{{
				FieldName: "",
				FileName:  "a.txt",
				Reader:    strings.NewReader("x"),
			}},
		}},
		{"multipart nil reader", context.Background(), "p", WebhookRequest{
			MultipartFiles: []MultipartFile{{
				FieldName: "file",
				FileName:  "a.txt",
			}},
		}},
		{"multipart bad form field name", context.Background(), "p", WebhookRequest{
			MultipartFields: map[string]string{"bad\nkey": "val"},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, callErr := c.Webhooks.Call(tc.ctx, tc.path, tc.req); callErr == nil {
				t.Fatalf("%s: expected error, got nil", tc.name)
			}
		})
	}

	// MaxResponseBytes enforcement
	if _, hugeErr := c.Webhooks.Call(context.Background(), "huge", WebhookRequest{MaxResponseBytes: 16}); !errors.Is(hugeErr, ErrResponseTooLarge) {
		t.Fatalf("huge response err = %v, want ErrResponseTooLarge", hugeErr)
	}

	// Blocked attachment Reader: canceling context returns promptly without hanging
	unblock := make(chan struct{})
	defer close(unblock)
	blockedReader := &blockingReader{unblock: unblock}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, callErr := c.Webhooks.Call(ctx, "upload", WebhookRequest{
			MultipartFiles: []MultipartFile{{
				FieldName: "file",
				FileName:  "stalled.bin",
				Reader:    blockedReader,
			}},
			IdleTimeout: 5 * time.Second,
		})
		done <- callErr
	}()
	cancel()
	select {
	case cancelErr := <-done:
		if cancelErr == nil {
			t.Fatal("expected error after canceling blocked multipart upload")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("blocked multipart upload did not return promptly after context cancel")
	}

	// Stream inactivity timeout on stalled download
	_, err = c.Webhooks.Call(context.Background(), "stalled", WebhookRequest{
		IdleTimeout: 20 * time.Millisecond,
	})
	if !errors.Is(err, ErrStreamIdleTimeout) {
		t.Fatalf("stalled download err = %v, want ErrStreamIdleTimeout", err)
	}
}

// blockingReader blocks Read until unblock is closed, simulating a stalled
// upload source.
type blockingReader struct {
	// unblock is closed when Read should return io.EOF.
	unblock chan struct{}
}

// Read blocks until b.unblock is closed and then returns io.EOF.
func (b *blockingReader) Read([]byte) (int, error) {
	<-b.unblock
	return 0, io.EOF
}
