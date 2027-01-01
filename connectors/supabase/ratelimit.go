package supabase

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

// RateLimit holds quota metadata parsed from standard RateLimit-* or Supabase
// X-RateLimit-* HTTP response headers.
type RateLimit struct {
	// Limit is the maximum number of requests permitted in the current window
	// (RateLimit-Limit or X-RateLimit-Limit).
	Limit int
	// Remaining is the number of requests left in the current window
	// (RateLimit-Remaining or X-RateLimit-Remaining).
	Remaining int
	// Reset is the duration until the current rate limit window resets
	// (RateLimit-Reset or X-RateLimit-Reset, in seconds).
	Reset time.Duration
	// Present reports whether at least one valid rate limit header was
	// included in the response.
	Present bool
}

// parseRateLimit extracts [RateLimit] metadata from standard RateLimit-* or
// X-RateLimit-* response headers. Missing, negative, or malformed header values
// are ignored.
func parseRateLimit(h http.Header) RateLimit {
	if h == nil {
		return RateLimit{}
	}
	var rl RateLimit
	if v, ok := parseFirstNonNegativeInt(h, "RateLimit-Limit", "X-RateLimit-Limit"); ok {
		rl.Limit = v
		rl.Present = true
	}
	if v, ok := parseFirstNonNegativeInt(h, "RateLimit-Remaining", "X-RateLimit-Remaining"); ok {
		rl.Remaining = v
		rl.Present = true
	}
	if d, ok := parseFirstDeltaSeconds(h, "RateLimit-Reset", "X-RateLimit-Reset"); ok {
		rl.Reset = d
		rl.Present = true
	}
	return rl
}

// parseFirstNonNegativeInt returns the first valid non-negative integer among
// the named headers in h.
func parseFirstNonNegativeInt(h http.Header, names ...string) (int, bool) {
	for _, name := range names {
		if v, ok := parseNonNegativeInt(h.Get(name)); ok {
			return v, true
		}
	}
	return 0, false
}

// parseFirstDeltaSeconds returns the first valid delta-seconds duration among
// the named headers in h.
func parseFirstDeltaSeconds(h http.Header, names ...string) (time.Duration, bool) {
	for _, name := range names {
		if d, ok := parseDeltaSeconds(h.Get(name)); ok {
			return d, true
		}
	}
	return 0, false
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

// parseDeltaSeconds parses a non-negative integer number of seconds into a
// [time.Duration], saturating on overflow.
func parseDeltaSeconds(raw string) (time.Duration, bool) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return 0, false
	}
	secs, err := strconv.ParseInt(v, 10, 64)
	if err != nil || secs < 0 {
		return 0, false
	}
	if secs > (1<<63-1)/int64(time.Second) {
		return time.Duration(1<<63 - 1), true
	}
	return time.Duration(secs) * time.Second, true
}
