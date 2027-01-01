package zoom

import (
	"fmt"
	"strings"
	"testing"
)

// TestProtectedValueNeverLeaks verifies ProtectedValue redacts across all fmt verbs and TextMarshaler.
func TestProtectedValueNeverLeaks(t *testing.T) {
	t.Parallel()

	empty := NewProtectedValue("")
	if !empty.IsZero() || empty.Value() != "" || empty.String() != "" {
		t.Fatalf("unexpected empty ProtectedValue: zero=%v val=%q str=%q", empty.IsZero(), empty.Value(), empty.String())
	}
	if empty.GoString() != `zoom.ProtectedValue("")` {
		t.Fatalf("empty GoString() = %q", empty.GoString())
	}
	if txt, err := empty.MarshalText(); err != nil || string(txt) != "" {
		t.Fatalf("empty MarshalText() = %q, %v", string(txt), err)
	}

	secret := "https://us02web.zoom.us/s/83767991819?zak=super-secret-host-token"
	pv := NewProtectedValue(secret)
	if pv.IsZero() {
		t.Fatal("non-empty ProtectedValue must not be zero")
	}
	if pv.Value() != secret {
		t.Fatalf("Value() = %q, want %q", pv.Value(), secret)
	}

	outputs := []string{
		pv.String(),
		pv.GoString(),
		fmt.Sprintf("%v", pv),
		fmt.Sprintf("%+v", pv),
		fmt.Sprintf("%#v", pv),
		fmt.Sprintf("%s", pv),
		fmt.Sprintf("%q", pv),
	}
	for _, out := range outputs {
		if strings.Contains(out, "super-secret-host-token") {
			t.Errorf("secret leaked in ProtectedValue format: %s", out)
		}
		if !strings.Contains(out, redactedPlaceholder) {
			t.Errorf("expected %s placeholder in %q", redactedPlaceholder, out)
		}
	}

	txt, err := pv.MarshalText()
	if err != nil || string(txt) != redactedPlaceholder {
		t.Fatalf("MarshalText() = %q, %v", string(txt), err)
	}
}

// TestEncodeZoomUUID verifies Zoom double-URL-encoding for UUIDs with leading slash or double slash.
func TestEncodeZoomUUID(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in   string
		want string
	}{
		{in: " 83767991819 ", want: "83767991819"},
		{in: "aDYlohsHRtCd4ii1uC2+hA==", want: "aDYlohsHRtCd4ii1uC2+hA=="},
		{in: "/leadingSlash==", want: "%252FleadingSlash%253D%253D"},
		{in: "abc//def+ghi==", want: "abc%252F%252Fdef%252Bghi%253D%253D"},
	}
	for _, tc := range cases {
		if got := EncodeZoomUUID(tc.in); got != tc.want {
			t.Errorf("EncodeZoomUUID(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestMaskJoinURLAndRedactZoomSecrets verifies masking of pwd=, zak=, start_url, and JSON secret fields.
func TestMaskJoinURLAndRedactZoomSecrets(t *testing.T) {
	t.Parallel()

	if maskJoinURL("") != "" {
		t.Fatal("empty maskJoinURL should be empty")
	}
	if redactZoomSecrets("") != "" {
		t.Fatal("empty redactZoomSecrets should be empty")
	}

	joinURL := "https://us02web.zoom.us/j/83767991819?pwd=MySecretJoinPwd&from=web"
	masked := maskJoinURL(joinURL)
	if strings.Contains(masked, "MySecretJoinPwd") {
		t.Fatalf("pwd leaked in maskJoinURL: %s", masked)
	}
	if !strings.Contains(masked, "pwd=[REDACTED]&from=web") {
		t.Fatalf("unexpected masked URL: %s", masked)
	}

	malformed := `{"start_url":"https://us02web.zoom.us/s/1?zak=ZAK123","password":"PASS999","download_access_token":"JWT777`
	redacted := redactZoomSecrets(malformed)
	for _, leak := range []string{"ZAK123", "PASS999", "JWT777"} {
		if strings.Contains(redacted, leak) {
			t.Errorf("secret %q leaked in redactZoomSecrets: %s", leak, redacted)
		}
	}
}
