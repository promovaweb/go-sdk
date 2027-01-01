package todoist

import (
	"net/http"
	"testing"
	"time"
)

// TestParseRateLimit exercises valid, missing, negative, and overflow
// RateLimit-* headers.
func TestParseRateLimit(t *testing.T) {
	t.Parallel()

	if rl := parseRateLimit(nil); rl.Present {
		t.Fatalf("nil header RateLimit = %+v", rl)
	}
	if rl := parseRateLimit(http.Header{}); rl.Present {
		t.Fatalf("empty header RateLimit = %+v", rl)
	}

	h := http.Header{
		"Ratelimit-Limit":     []string{"1000"},
		"Ratelimit-Remaining": []string{"42"},
		"Ratelimit-Reset":     []string{"15"},
	}
	rl := parseRateLimit(h)
	if !rl.Present || rl.Limit != 1000 || rl.Remaining != 42 || rl.Reset != 15*time.Second {
		t.Fatalf("parsed RateLimit = %+v", rl)
	}

	// Negative / malformed values ignored; huge seconds saturates.
	bad := http.Header{
		"Ratelimit-Limit":     []string{"-1"},
		"Ratelimit-Remaining": []string{"abc"},
		"Ratelimit-Reset":     []string{"999999999999999"},
	}
	rl2 := parseRateLimit(bad)
	if !rl2.Present || rl2.Reset != time.Duration(1<<63-1) {
		t.Fatalf("saturated RateLimit = %+v", rl2)
	}
	if _, ok := parseDeltaSeconds("-5"); ok {
		t.Fatal("negative delta seconds should fail")
	}
	if _, ok := parseDeltaSeconds(""); ok {
		t.Fatal("empty delta seconds should fail")
	}
}
