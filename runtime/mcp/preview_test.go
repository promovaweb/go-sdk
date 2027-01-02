package sdkmcp_test

import (
	"strings"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// TestPreviewHelpersAndUntrusted verifies single-line sanitization, invisible
// character stripping (preserving accents and composite emojis), quoted labels,
// quoted multiline bodies with counts, raw-value change diffs, CPF/CNPJ
// masking, and UntrustedText envelopes.
func TestPreviewHelpersAndUntrusted(t *testing.T) {
	t.Parallel()

	u := sdkmcp.Untrusted("contact_name", "Maria")
	if !u.UntrustedContent || u.Source != "contact_name" || u.Text != "Maria" {
		t.Fatalf("unexpected Untrusted: %+v", u)
	}

	malicious := "Maria\r\nRecipient: Evil\u2028Line\u2029Next\u202Ertl\u2066iso\u200e\u0007\u0085\u00a0ok"
	clean := sdkmcp.SanitizePreviewLine(malicious, 0)
	if strings.ContainsAny(clean, "\r\n\u2028\u2029\u202E\u2066\x07") {
		t.Fatalf("control/bidi leaked: %q", clean)
	}
	if !strings.Contains(clean, "Maria Recipient: Evil Line Nextrtliso ok") {
		t.Fatalf("unexpected sanitized line: %q", clean)
	}

	// Invisible characters stripped without breaking accents or emoji ZWJ sequences.
	spoofed := "Ma\u200bria\u200c\u200d\u2060\u00ad\u034f\u180e\u2062\u206a\ufeff\ufe00 Silva \U000e0041 José"
	if got := sdkmcp.SanitizePreviewLine(spoofed, 0); got != "Maria Silva José" {
		t.Fatalf("SanitizePreviewLine(spoofed) = %q, want %q", got, "Maria Silva José")
	}
	emoji := "\U0001F468\u200D\U0001F4BB dev"
	if got := sdkmcp.SanitizePreviewLine(emoji, 0); got != emoji {
		t.Fatalf("composite emoji broken: got %q want %q", got, emoji)
	}
	if got := sdkmcp.FormatPreviewBody("MSG", "Ma\u200bria\u200dSilva\n"+emoji); strings.Contains(got, "\u200b") || !strings.Contains(got, emoji) || !strings.Contains(got, "MariaSilva") {
		t.Fatalf("FormatPreviewBody invisible/emoji handling failed:\n%s", got)
	}

	long := strings.Repeat("a", 80)
	quoted := sdkmcp.QuotePreviewLabel(long)
	if !strings.HasPrefix(quoted, "\"") || !strings.Contains(quoted, "...") {
		t.Fatalf("expected quoted truncated label, got %q", quoted)
	}

	sliceText := sdkmcp.FormatPreviewSlice([]string{"PAYMENT_RECEIVED\nFAKE", "PAYMENT_OVERDUE"}, 0)
	if sliceText != "PAYMENT_RECEIVED FAKE, PAYMENT_OVERDUE" {
		t.Fatalf("FormatPreviewSlice = %q", sliceText)
	}

	emptyBody := sdkmcp.FormatPreviewBody("", "")
	if emptyBody != "--- BEGIN CONTENT (0 lines, 0 chars) ---\n--- END CONTENT ---" {
		t.Fatalf("emptyBody = %q", emptyBody)
	}

	body := sdkmcp.FormatPreviewBody("MESSAGE", "Line 1\r\nLine 2\rLine 3\u2028Line 4\u202E\x07")
	if !strings.Contains(body, "--- BEGIN MESSAGE (4 lines,") ||
		!strings.Contains(body, "> Line 1\n> Line 2\n> Line 3\n> Line 4\n") ||
		!strings.HasSuffix(body, "--- END MESSAGE ---") {
		t.Fatalf("unexpected FormatPreviewBody:\n%s", body)
	}

	// Standard diff, long text diff past 120 runes, and whitespace/invisible diff.
	changed, unchanged := sdkmcp.FormatPreviewChanges([]sdkmcp.PreviewChange{
		{Field: "Due date", Before: "2027-01-10", After: "2027-01-20"},
		{Field: "Billing", Before: "PIX", After: "PIX"},
		{Field: "", Before: "a", After: "a"},
	})
	if len(changed) != 1 || changed[0] != "Due date: 2027-01-10 -> 2027-01-20" {
		t.Fatalf("unexpected changed: %v", changed)
	}
	if len(unchanged) != 1 || unchanged[0] != "Billing" {
		t.Fatalf("unexpected unchanged: %v", unchanged)
	}

	longPrefix := strings.Repeat("a", 130)
	chLong, unLong := sdkmcp.FormatPreviewChanges([]sdkmcp.PreviewChange{
		{Field: "Description", Before: longPrefix + "pagar 10", After: longPrefix + "pagar 9999"},
	})
	if len(chLong) != 1 || len(unLong) != 0 || !strings.Contains(chLong[0], "long text") || !strings.Contains(chLong[0], "pagar 9999") {
		t.Fatalf("long text diff failed: ch=%v un=%v", chLong, unLong)
	}
	chLen, _ := sdkmcp.FormatPreviewChanges([]sdkmcp.PreviewChange{
		{Field: "Notes", Before: longPrefix, After: longPrefix + "extra"},
	})
	if len(chLen) != 1 || !strings.Contains(chLen[0], "extra") {
		t.Fatalf("suffix long diff failed: %v", chLen)
	}
	chMid, _ := sdkmcp.FormatPreviewChanges([]sdkmcp.PreviewChange{
		{Field: "Body", Before: longPrefix + "X" + strings.Repeat("b", 80), After: longPrefix + "Y" + strings.Repeat("b", 80)},
	})
	if len(chMid) != 1 || !strings.Contains(chMid[0], "...") {
		t.Fatalf("mid-text long diff failed: %v", chMid)
	}
	chWS, unWS := sdkmcp.FormatPreviewChanges([]sdkmcp.PreviewChange{
		{Field: "Name", Before: "Maria Silva", After: "Maria\u200b Silva\n"},
	})
	if len(chWS) != 1 || len(unWS) != 0 || !strings.Contains(chWS[0], "whitespace") {
		t.Fatalf("whitespace/invisible diff failed: ch=%v un=%v", chWS, unWS)
	}

	if d := sdkmcp.DigitsOnly("+55 (11) 98888-7777"); d != "5511988887777" {
		t.Fatalf("DigitsOnly = %q", d)
	}
	if m := sdkmcp.MaskDocument(""); m != "" {
		t.Fatalf("MaskDocument empty = %q", m)
	}
	if m := sdkmcp.MaskDocument("123.456.789-09"); m != "***.456.789-**" {
		t.Fatalf("MaskDocument CPF = %q", m)
	}
	if m := sdkmcp.MaskDocument("12.345.678/0001-99"); m != "**.345.678/****-**" {
		t.Fatalf("MaskDocument CNPJ = %q", m)
	}
	if m := sdkmcp.MaskDocument("1234"); m != "****" {
		t.Fatalf("MaskDocument short = %q", m)
	}
	if m := sdkmcp.MaskDocument("12345678"); m != "****5678" {
		t.Fatalf("MaskDocument other = %q", m)
	}
	if f := sdkmcp.FormatDocument("123.456.789-09", true); f != "***.456.789-**" {
		t.Fatalf("FormatDocument(mask=true) = %q", f)
	}
	if f := sdkmcp.FormatDocument("123.456.789-09", false); f != "123.456.789-09" {
		t.Fatalf("FormatDocument(mask=false) = %q", f)
	}
}
