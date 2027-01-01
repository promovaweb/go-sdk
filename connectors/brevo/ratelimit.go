package brevo

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

// RateLimit holds quota metadata parsed from RateLimit-* or X-RateLimit-* HTTP
// response headers.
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
	if v, ok := parseNonNegativeInt(firstHeader(h, "RateLimit-Limit", "X-RateLimit-Limit")); ok {
		rl.Limit = v
		rl.Present = true
	}
	if v, ok := parseNonNegativeInt(firstHeader(h, "RateLimit-Remaining", "X-RateLimit-Remaining")); ok {
		rl.Remaining = v
		rl.Present = true
	}
	if d, ok := parseDeltaSeconds(firstHeader(h, "RateLimit-Reset", "X-RateLimit-Reset")); ok {
		rl.Reset = d
		rl.Present = true
	}
	return rl
}

// firstHeader returns the first non-empty header value among names.
func firstHeader(h http.Header, names ...string) string {
	for _, name := range names {
		if v := strings.TrimSpace(h.Get(name)); v != "" {
			return v
		}
	}
	return ""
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
