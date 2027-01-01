package clickup

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

// RateLimit holds quota metadata parsed from ClickUp's X-RateLimit-Limit,
// X-RateLimit-Remaining, and X-RateLimit-Reset HTTP response headers.
// X-RateLimit-Reset is a Unix timestamp in seconds (not a relative interval).
type RateLimit struct {
	// Limit is the maximum number of requests permitted in the current window
	// (X-RateLimit-Limit).
	Limit int
	// Remaining is the number of requests left in the current window
	// (X-RateLimit-Remaining).
	Remaining int
	// ResetAt is the UTC instant when the current rate limit window resets
	// (parsed from the Unix epoch seconds in X-RateLimit-Reset).
	ResetAt time.Time
	// Reset is the non-negative duration remaining until ResetAt relative to the
	// time the response was received.
	Reset time.Duration
	// Present reports whether at least one valid X-RateLimit-* header was
	// included in the response.
	Present bool
}

// parseRateLimit extracts [RateLimit] metadata from ClickUp's X-RateLimit-*
// response headers using now to compute [RateLimit.Reset] from the Unix
// timestamp in X-RateLimit-Reset. Missing, negative, or malformed values are
// ignored.
func parseRateLimit(h http.Header, now time.Time) RateLimit {
	if h == nil {
		return RateLimit{}
	}
	var rl RateLimit
	if v, ok := parseNonNegativeInt(h.Get("X-RateLimit-Limit")); ok {
		rl.Limit = v
		rl.Present = true
	}
	if v, ok := parseNonNegativeInt(h.Get("X-RateLimit-Remaining")); ok {
		rl.Remaining = v
		rl.Present = true
	}
	if ts, ok := parseUnixSeconds(h.Get("X-RateLimit-Reset")); ok {
		rl.ResetAt = ts
		if d := ts.Sub(now); d > 0 {
			rl.Reset = d
		}
		rl.Present = true
	}
	return rl
}

// parseNonNegativeInt parses a base-10 non-negative integer from raw.
func parseNonNegativeInt(raw string) (int, bool) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return 0, false
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

// parseUnixSeconds parses a non-negative Unix timestamp in seconds into a UTC
// [time.Time].
func parseUnixSeconds(raw string) (time.Time, bool) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return time.Time{}, false
	}
	secs, err := strconv.ParseInt(v, 10, 64)
	if err != nil || secs < 0 {
		return time.Time{}, false
	}
	return time.Unix(secs, 0).UTC(), true
}
