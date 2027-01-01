package mautic

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// TestParseRateLimit verifies RateLimit-* header parsing.
func TestParseRateLimit(t *testing.T) {
	if rl := parseRateLimit(nil); rl != (RateLimit{}) {
		t.Fatalf("nil header = %+v", rl)
	}
	if rl := parseRateLimit(http.Header{}); rl != (RateLimit{}) {
		t.Fatalf("empty header = %+v", rl)
	}

	h := http.Header{
		"Ratelimit-Limit":     {"100"},
		"Ratelimit-Remaining": {"42"},
		"Ratelimit-Reset":     {"15"},
	}
	rl := parseRateLimit(h)
	if rl.Limit != 100 || rl.Remaining != 42 || rl.Reset != 15*time.Second {
		t.Fatalf("parsed RateLimit = %+v", rl)
	}

	// Negative or invalid values are ignored.
	bad := http.Header{
		"Ratelimit-Limit":     {"-5"},
		"Ratelimit-Remaining": {"abc"},
		"Ratelimit-Reset":     {"-1"},
	}
	if rl := parseRateLimit(bad); rl != (RateLimit{}) {
		t.Fatalf("invalid header = %+v, want zero", rl)
	}

	// Huge reset saturates safely.
	huge := http.Header{"Ratelimit-Reset": {"999999999999999"}}
	if rl := parseRateLimit(huge); rl.Reset != time.Duration(1<<63-1) {
		t.Fatalf("huge reset = %v", rl.Reset)
	}

	// End-to-end on Client response metadata.
	hc := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header: http.Header{
				"Ratelimit-Limit":     {"60"},
				"Ratelimit-Remaining": {"59"},
				"Ratelimit-Reset":     {"30"},
			},
			Body: ioNopCloser(`{"id":1,"username":"admin"}`),
		}, nil
	})}
	c, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hc))
	_, resp, err := c.Users.Self(context.Background())
	if err != nil {
		t.Fatalf("Users.Self: %v", err)
	}
	if resp.RateLimit.Limit != 60 || resp.RateLimit.Remaining != 59 || resp.RateLimit.Reset != 30*time.Second {
		t.Fatalf("resp.RateLimit = %+v", resp.RateLimit)
	}
}
