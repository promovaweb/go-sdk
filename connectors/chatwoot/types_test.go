package chatwoot

import (
	"encoding/json"
	"testing"
	"time"
)

// TestTimestampTolerantUnmarshalAndMarshal verifies Unix and RFC 3339 timestamp decoding and encoding.
func TestTimestampTolerantUnmarshalAndMarshal(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantSec int64
		zero    bool
		wantErr bool
	}{
		{name: "unix int", raw: `1735689600`, wantSec: 1735689600},
		{name: "unix float", raw: `1735689600.5`, wantSec: 1735689600},
		{name: "unix string", raw: `"1735689600"`, wantSec: 1735689600},
		{name: "unix float string", raw: `"1735689600.25"`, wantSec: 1735689600},
		{name: "rfc3339", raw: `"2025-01-01T00:00:00Z"`, wantSec: 1735689600},
		{name: "rfc3339 offset", raw: `"2024-12-31T21:00:00-03:00"`, wantSec: 1735689600},
		{name: "null", raw: `null`, zero: true},
		{name: "empty string", raw: `""`, zero: true},
		{name: "invalid string", raw: `"not-a-date"`, wantErr: true},
		{name: "invalid bool", raw: `true`, wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var ts Timestamp
			err := json.Unmarshal([]byte(tc.raw), &ts)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %s", tc.raw)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.zero {
				if !ts.IsZero() {
					t.Fatalf("expected zero timestamp, got %v", ts.Time)
				}
				b, err := json.Marshal(ts)
				if err != nil || string(b) != "null" {
					t.Fatalf("zero marshal: got %s %v", b, err)
				}
				return
			}
			if ts.Time.Unix() != tc.wantSec {
				t.Fatalf("want unix %d, got %d (%v)", tc.wantSec, ts.Time.Unix(), ts.Time)
			}
		})
	}

	ts := NewTimestamp(time.Unix(1735689600, 0))
	b, err := json.Marshal(ts)
	if err != nil || string(b) != `"2025-01-01T00:00:00Z"` {
		t.Fatalf("MarshalJSON: got %s %v", b, err)
	}
}

// TestMessageTypeTolerantUnmarshal verifies integer and textual message_type decoding.
func TestMessageTypeTolerantUnmarshal(t *testing.T) {
	cases := []struct {
		raw     string
		want    MessageType
		wantErr bool
	}{
		{raw: `0`, want: MessageTypeIncoming},
		{raw: `1`, want: MessageTypeOutgoing},
		{raw: `2`, want: MessageTypeActivity},
		{raw: `3`, want: MessageTypeTemplate},
		{raw: `99`, want: MessageType("99")},
		{raw: `"0"`, want: MessageTypeIncoming},
		{raw: `"1"`, want: MessageTypeOutgoing},
		{raw: `"2"`, want: MessageTypeActivity},
		{raw: `"3"`, want: MessageTypeTemplate},
		{raw: `"incoming"`, want: MessageTypeIncoming},
		{raw: `"outgoing"`, want: MessageTypeOutgoing},
		{raw: `"activity"`, want: MessageTypeActivity},
		{raw: `"template"`, want: MessageTypeTemplate},
		{raw: `"future_type"`, want: MessageType("future_type")},
		{raw: `null`, want: ""},
		{raw: `true`, wantErr: true},
	}

	for _, tc := range cases {
		var mt MessageType
		err := json.Unmarshal([]byte(tc.raw), &mt)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("expected error for %s", tc.raw)
			}
			continue
		}
		if err != nil {
			t.Fatalf("raw %s: unexpected error: %v", tc.raw, err)
		}
		if mt != tc.want {
			t.Fatalf("raw %s: want %q, got %q", tc.raw, tc.want, mt)
		}
	}
}
