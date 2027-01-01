package supabase

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// TestParseRateLimit proves parsing of valid, partial, zero, missing,
// negative, malformed, and overflowing RateLimit-* headers.
func TestParseRateLimit(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		header http.Header
		want   RateLimit
	}{
		{
			name:   "nil_header",
			header: nil,
			want:   RateLimit{},
		},
		{
			name:   "empty_header",
			header: http.Header{},
			want:   RateLimit{},
		},
		{
			name: "all_valid_headers",
			header: http.Header{
				"Ratelimit-Limit":     {"100"},
				"Ratelimit-Remaining": {"42"},
				"Ratelimit-Reset":     {"30"},
			},
			want: RateLimit{
				Limit:     100,
				Remaining: 42,
				Reset:     30 * time.Second,
				Present:   true,
			},
		},
		{
			name: "zero_remaining_and_reset_still_present",
			header: http.Header{
				"Ratelimit-Limit":     {"50"},
				"Ratelimit-Remaining": {"0"},
				"Ratelimit-Reset":     {"0"},
			},
			want: RateLimit{
				Limit:     50,
				Remaining: 0,
				Reset:     0,
				Present:   true,
			},
		},
		{
			name: "only_reset_present",
			header: http.Header{
				"Ratelimit-Reset": {"12"},
			},
			want: RateLimit{
				Reset:   12 * time.Second,
				Present: true,
			},
		},
		{
			name: "invalid_and_negative_ignored",
			header: http.Header{
				"Ratelimit-Limit":     {"-5"},
				"Ratelimit-Remaining": {"abc"},
				"Ratelimit-Reset":     {"-1"},
			},
			want: RateLimit{Present: false},
		},
		{
			name: "overflow_reset_saturates",
			header: http.Header{
				"Ratelimit-Reset": {"999999999999999"},
			},
			want: RateLimit{
				Reset:   time.Duration(1<<63 - 1),
				Present: true,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := parseRateLimit(tc.header)
			if got != tc.want {
				t.Fatalf("parseRateLimit() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestResponseAndAPIErrorRateLimit proves that RateLimit metadata is exposed
// on both Response (2xx) and *APIError (non-2xx), with Present distinguishing
// absent headers from present headers.
func TestResponseAndAPIErrorRateLimit(t *testing.T) {
	t.Parallel()

	t.Run("present_on_success_response", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("RateLimit-Limit", "100")
			w.Header().Set("RateLimit-Remaining", "99")
			w.Header().Set("RateLimit-Reset", "45")
			_, _ = w.Write([]byte(`{"id":"cus_1","name":"Ada","email":"ada@supabase.example"}`))
		}))
		defer srv.Close()

		c, err := NewManagementClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewManagementClient: %v", err)
		}
		_, resp, err := c.Projects.GetProject(t.Context(), "abcdefghijklmnopqrst")
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		want := RateLimit{Limit: 100, Remaining: 99, Reset: 45 * time.Second, Present: true}
		if resp.RateLimit != want {
			t.Fatalf("resp.RateLimit = %+v, want %+v", resp.RateLimit, want)
		}
	})

	t.Run("absent_headers_leave_present_false", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"cus_1","name":"Ada","email":"ada@supabase.example"}`))
		}))
		defer srv.Close()

		c, err := NewManagementClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewManagementClient: %v", err)
		}
		_, resp, err := c.Projects.GetProject(t.Context(), "abcdefghijklmnopqrst")
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if resp.RateLimit.Present {
			t.Fatalf("resp.RateLimit.Present = true, want false")
		}
	})

	t.Run("present_on_api_error", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("RateLimit-Limit", "50")
			w.Header().Set("RateLimit-Remaining", "0")
			w.Header().Set("RateLimit-Reset", "15")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"code":"rate_limited","message":"quota exceeded"}`))
		}))
		defer srv.Close()

		c, err := NewManagementClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewManagementClient: %v", err)
		}
		_, resp, err := c.Projects.GetProject(t.Context(), "abcdefghijklmnopqrst")
		if !errors.Is(err, ErrRateLimited) {
			t.Fatalf("err = %v, want ErrRateLimited", err)
		}
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("err = %T, want *APIError", err)
		}
		want := RateLimit{Limit: 50, Remaining: 0, Reset: 15 * time.Second, Present: true}
		if apiErr.RateLimit != want {
			t.Fatalf("apiErr.RateLimit = %+v, want %+v", apiErr.RateLimit, want)
		}
		if resp.RateLimit != want {
			t.Fatalf("resp.RateLimit = %+v, want %+v", resp.RateLimit, want)
		}
	})
}

// newFakeHTTPResponse constructs an in-memory [*http.Response] for synctest.
func newFakeHTTPResponse(status int, header http.Header, body string) *http.Response {
	if header == nil {
		header = make(http.Header)
	}
	if header.Get("Content-Type") == "" {
		header.Set("Content-Type", "application/json")
	}
	return &http.Response{
		StatusCode: status,
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// TestRetryRateLimitReset proves 429 retry behavior with RateLimit-Reset,
// Retry-After precedence, MaxDelay cutoff, context deadline cutoff, and
// fallback to normal backoff when no rate-limit headers are present.
func TestRetryRateLimitReset(t *testing.T) {
	t.Parallel()

	t.Run("waits_for_ratelimit_reset_without_retry_after", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			var attempts atomic.Int32
			hc := &http.Client{
				Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
					if attempts.Add(1) == 1 {
						h := make(http.Header)
						h.Set("RateLimit-Limit", "100")
						h.Set("RateLimit-Remaining", "0")
						h.Set("RateLimit-Reset", "2")
						return newFakeHTTPResponse(http.StatusTooManyRequests, h, `{"code":"rate_limited"}`), nil
					}
					return newFakeHTTPResponse(http.StatusOK, nil, `{"id":"cus_1","name":"Ada","email":"ada@supabase.example"}`), nil
				}),
			}

			c, err := NewManagementClient(
				WithBaseURL("https://api.supabase.example/v1"),
				WithHTTPClient(hc),
				WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: 10 * time.Millisecond, MaxDelay: 5 * time.Second}),
			)
			if err != nil {
				t.Fatalf("NewManagementClient: %v", err)
			}

			start := time.Now()
			cust, _, err := c.Projects.GetProject(t.Context(), "abcdefghijklmnopqrst")
			elapsed := time.Since(start)
			if err != nil {
				t.Fatalf("Get() error = %v", err)
			}
			if cust.ID != "cus_1" {
				t.Fatalf("cust.ID = %q, want cus_1", cust.ID)
			}
			if attempts.Load() != 2 {
				t.Fatalf("attempts = %d, want 2", attempts.Load())
			}
			if elapsed != 2*time.Second {
				t.Fatalf("elapsed = %v, want 2s", elapsed)
			}
		})
	})

	t.Run("returns_immediately_when_reset_exceeds_max_delay", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			var attempts atomic.Int32
			hc := &http.Client{
				Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
					attempts.Add(1)
					h := make(http.Header)
					h.Set("RateLimit-Reset", "10")
					return newFakeHTTPResponse(http.StatusTooManyRequests, h, `{"code":"rate_limited"}`), nil
				}),
			}

			c, err := NewManagementClient(
				WithBaseURL("https://api.supabase.example/v1"),
				WithHTTPClient(hc),
				WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 10 * time.Millisecond, MaxDelay: 5 * time.Second}),
			)
			if err != nil {
				t.Fatalf("NewManagementClient: %v", err)
			}

			start := time.Now()
			_, _, err = c.Projects.GetProject(t.Context(), "abcdefghijklmnopqrst")
			elapsed := time.Since(start)
			if !errors.Is(err, ErrRateLimited) {
				t.Fatalf("err = %v, want ErrRateLimited", err)
			}
			if attempts.Load() != 1 {
				t.Fatalf("attempts = %d, want 1", attempts.Load())
			}
			if elapsed != 0 {
				t.Fatalf("elapsed = %v, want 0", elapsed)
			}
		})
	})

	t.Run("returns_immediately_when_reset_exceeds_context_deadline", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			var attempts atomic.Int32
			hc := &http.Client{
				Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
					attempts.Add(1)
					h := make(http.Header)
					h.Set("RateLimit-Reset", "4")
					return newFakeHTTPResponse(http.StatusTooManyRequests, h, `{"code":"rate_limited"}`), nil
				}),
			}

			c, err := NewManagementClient(
				WithBaseURL("https://api.supabase.example/v1"),
				WithHTTPClient(hc),
				WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 10 * time.Millisecond, MaxDelay: 10 * time.Second}),
			)
			if err != nil {
				t.Fatalf("NewManagementClient: %v", err)
			}

			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()

			start := time.Now()
			_, _, err = c.Projects.GetProject(ctx, "abcdefghijklmnopqrst")
			elapsed := time.Since(start)
			if !errors.Is(err, ErrRateLimited) {
				t.Fatalf("err = %v, want ErrRateLimited", err)
			}
			if attempts.Load() != 1 {
				t.Fatalf("attempts = %d, want 1", attempts.Load())
			}
			if elapsed != 0 {
				t.Fatalf("elapsed = %v, want 0", elapsed)
			}
		})
	})

	t.Run("retry_after_takes_precedence_over_ratelimit_reset", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			var attempts atomic.Int32
			hc := &http.Client{
				Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
					if attempts.Add(1) == 1 {
						h := make(http.Header)
						h.Set("Retry-After", "1")
						h.Set("RateLimit-Reset", "4")
						return newFakeHTTPResponse(http.StatusTooManyRequests, h, `{"code":"rate_limited"}`), nil
					}
					return newFakeHTTPResponse(http.StatusOK, nil, `{"id":"cus_1","name":"Ada","email":"ada@supabase.example"}`), nil
				}),
			}

			c, err := NewManagementClient(
				WithBaseURL("https://api.supabase.example/v1"),
				WithHTTPClient(hc),
				WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: 10 * time.Millisecond, MaxDelay: 5 * time.Second}),
			)
			if err != nil {
				t.Fatalf("NewManagementClient: %v", err)
			}

			start := time.Now()
			_, _, err = c.Projects.GetProject(t.Context(), "abcdefghijklmnopqrst")
			elapsed := time.Since(start)
			if err != nil {
				t.Fatalf("Get() error = %v", err)
			}
			if elapsed != time.Second {
				t.Fatalf("elapsed = %v, want 1s", elapsed)
			}
		})
	})

	t.Run("429_without_headers_uses_normal_backoff", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			var attempts atomic.Int32
			hc := &http.Client{
				Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
					if attempts.Add(1) == 1 {
						return newFakeHTTPResponse(http.StatusTooManyRequests, nil, `{"code":"rate_limited"}`), nil
					}
					return newFakeHTTPResponse(http.StatusOK, nil, `{"id":"cus_1","name":"Ada","email":"ada@supabase.example"}`), nil
				}),
			}

			c, err := NewManagementClient(
				WithBaseURL("https://api.supabase.example/v1"),
				WithHTTPClient(hc),
				WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: 100 * time.Millisecond, MaxDelay: time.Second}),
			)
			if err != nil {
				t.Fatalf("NewManagementClient: %v", err)
			}

			start := time.Now()
			_, _, err = c.Projects.GetProject(t.Context(), "abcdefghijklmnopqrst")
			elapsed := time.Since(start)
			if err != nil {
				t.Fatalf("Get() error = %v", err)
			}
			if attempts.Load() != 2 {
				t.Fatalf("attempts = %d, want 2", attempts.Load())
			}
			if elapsed > 100*time.Millisecond {
				t.Fatalf("elapsed = %v, want <= 100ms", elapsed)
			}
		})
	})
}
