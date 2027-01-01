package hubspot

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

// RateLimit holds quota metadata parsed from RateLimit-*, X-RateLimit-*, and
// X-HubSpot-RateLimit-* HTTP response headers.
type RateLimit struct {
	// Limit is the maximum number of requests permitted in the current window.
	Limit int
	// Remaining is the number of requests left in the current window.
	Remaining int
	// Reset is the duration until the current rate limit window resets.
	Reset time.Duration
	// Present reports whether at least one valid rate limit header was included
	// in the response.
	Present bool
}

// parseRateLimit extracts [RateLimit] metadata from standard RateLimit-*,
// X-RateLimit-*, and HubSpot X-HubSpot-RateLimit-* response headers. Missing,
// negative, or malformed header values are ignored.
func parseRateLimit(h http.Header) RateLimit {
	if h == nil {
		return RateLimit{}
	}
	var rl RateLimit
	if v, ok := firstNonNegativeInt(h, "RateLimit-Limit", "X-RateLimit-Limit", "X-HubSpot-RateLimit-Max"); ok {
		rl.Limit = v
		rl.Present = true
	}
	if v, ok := firstNonNegativeInt(h, "RateLimit-Remaining", "X-RateLimit-Remaining", "X-HubSpot-RateLimit-Remaining"); ok {
		rl.Remaining = v
		rl.Present = true
	}
	if d, ok := firstDeltaSeconds(h, "RateLimit-Reset", "X-RateLimit-Reset", "X-HubSpot-RateLimit-Interval-Milliseconds"); ok {
		rl.Reset = d
		rl.Present = true
	}
	return rl
}

// firstNonNegativeInt returns the first valid non-negative integer found among
// the named response headers.
func firstNonNegativeInt(h http.Header, names ...string) (int, bool) {
	for _, name := range names {
		if v, ok := parseNonNegativeInt(h.Get(name)); ok {
			return v, true
		}
	}
	return 0, false
}

// firstDeltaSeconds returns the first valid non-negative duration found among
// the named response headers. Headers ending in "-Milliseconds" are parsed as
// milliseconds; all others are parsed as whole seconds.
func firstDeltaSeconds(h http.Header, names ...string) (time.Duration, bool) {
	for _, name := range names {
		raw := strings.TrimSpace(h.Get(name))
		if raw == "" {
			continue
		}
		if strings.HasSuffix(name, "-Milliseconds") {
			if ms, err := strconv.ParseInt(raw, 10, 64); err == nil && ms >= 0 {
				return time.Duration(ms) * time.Millisecond, true
			}
			continue
		}
		if d, ok := parseDeltaSeconds(raw); ok {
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
