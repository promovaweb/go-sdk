package chatwoot

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestWriteResponseUnreadableError verifies C2: 2xx write responses with empty,
// invalid, or oversized bodies return *WriteResponseError matching
// ErrWriteResponseUnreadable while preserving Response and Unwrap cause; GET
// continues returning plain decode/limit errors.
func TestWriteResponseUnreadableError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "req-write-err")
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/accounts/1/contacts":
			// 200 with truncated/invalid JSON
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"payload":{"id":1`))
		case "/api/v1/accounts/1/agents/2":
			// 200 with empty body on PATCH
			w.WriteHeader(http.StatusOK)
		case "/api/v1/accounts/1/conversations/100/messages":
			// 200 with oversized body on POST (JSON or multipart)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":1,"content":"` + strings.Repeat("x", 512) + `"}`))
		case "/api/v1/profile":
			if r.Method == http.MethodGet {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{invalid-json`))
				return
			}
			// PUT with empty body on multipart avatar
			w.WriteHeader(http.StatusOK)
		case "/api/v1/accounts/1/contacts/10":
			// DELETE with oversized body
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(strings.Repeat("z", 512)))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithBearerToken(NewSecret("tok")),
		WithMaxResponseBytes(128),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	// POST with truncated JSON -> ErrWriteResponseUnreadable + Response preserved.
	_, resp, err := c.Contacts.Create(ctx, 1, ContactCreate{InboxID: 1})
	var wErr *WriteResponseError
	if !errors.Is(err, ErrWriteResponseUnreadable) || !errors.As(err, &wErr) || wErr.Unwrap() == nil {
		t.Fatalf("POST invalid JSON: want WriteResponseError, got %v", err)
	}
	if resp == nil || resp.StatusCode != http.StatusOK || resp.RequestID != "req-write-err" || !strings.Contains(wErr.Error(), "req-write-err") {
		t.Fatalf("POST invalid JSON: resp=%+v err=%q", resp, wErr.Error())
	}

	// PATCH with empty body -> ErrWriteResponseUnreadable.
	_, resp, err = c.Agents.Update(ctx, 1, 2, AgentUpdate{})
	if !errors.Is(err, ErrWriteResponseUnreadable) || resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH empty body: want ErrWriteResponseUnreadable, got resp=%+v err=%v", resp, err)
	}

	// POST with oversized body -> ErrWriteResponseUnreadable wrapping ErrResponseTooLarge.
	_, resp, err = c.Messages.Create(ctx, 1, 100, MessageCreate{Content: "hi"})
	if !errors.Is(err, ErrWriteResponseUnreadable) || !errors.Is(err, ErrResponseTooLarge) || resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST oversized: want ErrWriteResponseUnreadable+ErrResponseTooLarge, got resp=%+v err=%v", resp, err)
	}

	// Multipart POST with oversized body -> ErrWriteResponseUnreadable wrapping ErrResponseTooLarge.
	_, resp, err = c.Messages.CreateWithAttachments(ctx, 1, 100, MessageCreate{Content: "hi"}, []Attachment{{Filename: "a.txt", Reader: strings.NewReader("x")}})
	if !errors.Is(err, ErrWriteResponseUnreadable) || !errors.Is(err, ErrResponseTooLarge) || resp == nil {
		t.Fatalf("multipart oversized: want ErrWriteResponseUnreadable+ErrResponseTooLarge, got resp=%+v err=%v", resp, err)
	}

	// Multipart PUT with empty body -> ErrWriteResponseUnreadable.
	_, resp, err = c.Profile.UpdateAvatar(ctx, Attachment{Filename: "a.png", Reader: strings.NewReader("x")}, nil)
	if !errors.Is(err, ErrWriteResponseUnreadable) || resp == nil {
		t.Fatalf("multipart empty: want ErrWriteResponseUnreadable, got resp=%+v err=%v", resp, err)
	}

	// DELETE with oversized body -> ErrWriteResponseUnreadable wrapping ErrResponseTooLarge.
	resp, err = c.Contacts.Delete(ctx, 1, 10)
	if !errors.Is(err, ErrWriteResponseUnreadable) || !errors.Is(err, ErrResponseTooLarge) || resp == nil {
		t.Fatalf("DELETE oversized: want ErrWriteResponseUnreadable+ErrResponseTooLarge, got resp=%+v err=%v", resp, err)
	}

	// GET with invalid JSON keeps standard decode error (NOT ErrWriteResponseUnreadable).
	_, _, err = c.Profile.Get(ctx)
	if err == nil || errors.Is(err, ErrWriteResponseUnreadable) {
		t.Fatalf("GET invalid JSON should NOT match ErrWriteResponseUnreadable, got %v", err)
	}
}
