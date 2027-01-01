package chatwoot

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestRateLimitHeadersParsed verifies RateLimit-* response header parsing.
func TestRateLimitHeadersParsed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("RateLimit-Limit", "100")
		w.Header().Set("RateLimit-Remaining", "42")
		w.Header().Set("RateLimit-Reset", "30")
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v1/limited" {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate limited"}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":1,"name":"Agent"}`))
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithBearerToken(NewSecret("tok")),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, resp, err := c.Profile.Get(context.Background())
	if err != nil {
		t.Fatalf("Profile.Get: %v", err)
	}
	if resp.RateLimit.Limit != 100 || resp.RateLimit.Remaining != 42 || resp.RateLimit.Reset != 30*time.Second {
		t.Fatalf("unexpected rate limit: %+v", resp.RateLimit)
	}

	_, err = c.transport.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "limited"}}, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !errors.Is(err, ErrRateLimited) || apiErr.RateLimit.Limit != 100 {
		t.Fatalf("expected rate-limited APIError, got %v", err)
	}
}
