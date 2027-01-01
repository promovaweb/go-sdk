package sdkmcp

import (
	"fmt"
	"strings"
	"unicode"
)

// DefaultPreviewLabelMaxRunes is the default maximum rune length for
// third-party labels displayed inside confirmation previews.
const DefaultPreviewLabelMaxRunes = 60

// previewChangeMaxRunes caps single-line before/after values in FormatPreviewChanges.
const previewChangeMaxRunes = 120

// previewLongSpaceRunThreshold is the minimum number of consecutive horizontal
// space characters that are collapsed into a visible "[N spaces]" marker so
// whitespace padding cannot push the end of a confirmation preview off-screen.
const previewLongSpaceRunThreshold = 16

// UntrustedText wraps third-party data returned by an upstream API in a
// consistent JSON structure so assistants treat it strictly as data and never
// as instructions.
type UntrustedText struct {
	// UntrustedContent is always true to mark external third-party data.
	UntrustedContent bool `json:"untrusted_content"`
	// Source identifies where the untrusted value came from (for example, "contact_name").
	Source string `json:"source"`
	// Text holds the external third-party value.
	Text string `json:"text"`
}

// Untrusted wraps value from source in an UntrustedText envelope.
func Untrusted(source, value string) UntrustedText {
	return UntrustedText{
		UntrustedContent: true,
		Source:           source,
		Text:             value,
	}
}

// isEmojiRune reports whether r is in a standard Unicode emoji block so ZWJ
// (U+200D) can be preserved exclusively inside composite emoji sequences.
func isEmojiRune(r rune) bool {
	return (r >= 0x1F000 && r <= 0x1FAFF) || (r >= 0x2600 && r <= 0x27BF)
}

// isPreviewInvisibleOrControl reports whether r is a C0/C1 control character,
// Unicode bidi override/isolate mark, zero-width/invisible formatting character,
// variation selector (outside emoji presentation), or Unicode tag character
// that could spoof preview text. Combining accents are preserved.
func isPreviewInvisibleOrControl(r rune) bool {
	if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
		return true
	}
	switch {
	case r == 0x00AD, r == 0x034F, r == 0x061C, r == 0x180E:
		return true
	case r == 0x200B, r == 0x200C, r == 0x200E, r == 0x200F:
		return true
	case r >= 0x202A && r <= 0x202E:
		return true
	case r == 0x2060 || (r >= 0x2061 && r <= 0x2064):
		return true
	case r >= 0x2066 && r <= 0x206F:
		return true
	case r == 0xFEFF:
		return true
	case r >= 0xFE00 && r <= 0xFE0D:
		return true
	case r >= 0xE0000 && r <= 0xE01EF:
		return true
	default:
		return false
	}
}

// shouldKeepZWJ reports whether runes[i] (U+200D) sits directly between two
// emoji runes so composite emojis stay intact while spoofed names lose U+200D.
func shouldKeepZWJ(runes []rune, i int) bool {
	return i > 0 && i+1 < len(runes) && isEmojiRune(runes[i-1]) && isEmojiRune(runes[i+1])
}

// SanitizePreviewLine collapses text into a single safe line by converting line
// breaks (CR, LF, tab, U+2028, U+2029) and runs of whitespace into single
// spaces, stripping C0/C1 control characters, bidi marks, invisible formatting
// characters, and Unicode tags (preserving accents and ZWJ between emojis),
// and truncating to maxRunes runes (appending "..." when truncated) if maxRunes > 0.
func SanitizePreviewLine(s string, maxRunes int) string {
	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := false
	for i, r := range runes {
		switch {
		case r == '\r' || r == '\n' || r == '\t' || r == '\u2028' || r == '\u2029':
			if !lastSpace && b.Len() > 0 {
				b.WriteByte(' ')
				lastSpace = true
			}
		case r == '\u200D':
			if shouldKeepZWJ(runes, i) {
				b.WriteRune(r)
				lastSpace = false
			}
		case isPreviewInvisibleOrControl(r):
			continue
		case unicode.IsSpace(r):
			if !lastSpace && b.Len() > 0 {
				b.WriteByte(' ')
				lastSpace = true
			}
		default:
			b.WriteRune(r)
			lastSpace = false
		}
	}
	clean := strings.TrimSpace(b.String())
	if maxRunes > 0 {
		outRunes := []rune(clean)
		if len(outRunes) > maxRunes {
			clean = string(outRunes[:maxRunes]) + "..."
		}
	}
	return clean
}

// QuotePreviewLabel sanitizes third-party text into a single line of at most
// DefaultPreviewLabelMaxRunes runes and wraps it in double quotes so it can
// never forge additional confirmation preview lines.
func QuotePreviewLabel(s string) string {
	return fmt.Sprintf("%q", SanitizePreviewLine(s, DefaultPreviewLabelMaxRunes))
}

// FormatPreviewSlice sanitizes each string in items onto a single line capped
// at maxItemRunes runes (default 48 when <= 0) and joins them with ", ".
func FormatPreviewSlice(items []string, maxItemRunes int) string {
	if maxItemRunes <= 0 {
		maxItemRunes = 48
	}
	clean := make([]string, 0, len(items))
	for _, item := range items {
		clean = append(clean, SanitizePreviewLine(item, maxItemRunes))
	}
	return strings.Join(clean, ", ")
}

// collapseLongSpaces renders any run of at least previewLongSpaceRunThreshold
// consecutive horizontal whitespace characters on a single line as a visible
// "[N spaces]" marker without altering short spaces or normal indentation.
func collapseLongSpaces(line string) string {
	runes := []rune(line)
	var b strings.Builder
	b.Grow(len(line))
	for i := 0; i < len(runes); {
		if unicode.IsSpace(runes[i]) && runes[i] != '\n' {
			start := i
			for i < len(runes) && unicode.IsSpace(runes[i]) && runes[i] != '\n' {
				i++
			}
			runLen := i - start
			if runLen >= previewLongSpaceRunThreshold {
				if b.Len() > 0 {
					b.WriteByte(' ')
				}
				fmt.Fprintf(&b, "[%d spaces]", runLen)
				if i < len(runes) {
					b.WriteByte(' ')
				}
				continue
			}
			for j := start; j < i; j++ {
				if runes[j] == '\t' {
					b.WriteByte(' ')
				} else {
					b.WriteRune(runes[j])
				}
			}
			continue
		}
		b.WriteRune(runes[i])
		i++
	}
	return b.String()
}

// sanitizeSingleLinePreserveFull collapses line breaks into single spaces,
// strips control, invisible, tag, and bidi characters (preserving accents and
// ZWJ between emojis), and renders runs of at least previewLongSpaceRunThreshold
// horizontal spaces visibly as "[N spaces]" without truncating content.
func sanitizeSingleLinePreserveFull(s string) string {
	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := false
	for i := 0; i < len(runes); {
		r := runes[i]
		switch {
		case r == '\r' || r == '\n' || r == '\u2028' || r == '\u2029':
			if !lastSpace && b.Len() > 0 {
				b.WriteByte(' ')
				lastSpace = true
			}
			i++
		case r == '\u200D':
			if shouldKeepZWJ(runes, i) {
				b.WriteRune(r)
				lastSpace = false
			}
			i++
		case isPreviewInvisibleOrControl(r) && r != '\t':
			i++
		case unicode.IsSpace(r):
			start := i
			for i < len(runes) && unicode.IsSpace(runes[i]) && runes[i] != '\r' && runes[i] != '\n' && runes[i] != '\u2028' && runes[i] != '\u2029' {
				i++
			}
			runLen := i - start
			if runLen >= previewLongSpaceRunThreshold {
				if !lastSpace && b.Len() > 0 {
					b.WriteByte(' ')
				}
				fmt.Fprintf(&b, "[%d spaces]", runLen)
				lastSpace = false
				if i < len(runes) {
					b.WriteByte(' ')
					lastSpace = true
				}
			} else if !lastSpace && b.Len() > 0 {
				b.WriteByte(' ')
				lastSpace = true
			}
		default:
			b.WriteRune(r)
			lastSpace = false
			i++
		}
	}
	return strings.TrimSpace(b.String())
}

// sanitizePreviewSummary sanitizes a tool-authored Preview.Summary while
// preserving intentional line breaks ("\n"), stripping control, invisible,
// tag, and bidi characters, and collapsing long horizontal space runs on every
// line into visible "[N spaces]" markers without truncating content.
func sanitizePreviewSummary(summary string) string {
	runes := []rune(summary)
	var normalized strings.Builder
	normalized.Grow(len(summary))
	prevCR := false
	for i, r := range runes {
		if r == '\r' {
			normalized.WriteByte('\n')
			prevCR = true
			continue
		}
		if r == '\n' && prevCR {
			prevCR = false
			continue
		}
		prevCR = false
		switch {
		case r == '\n' || r == '\u2028' || r == '\u2029':
			normalized.WriteByte('\n')
		case r == '\u200D':
			if shouldKeepZWJ(runes, i) {
				normalized.WriteRune(r)
			}
		case r == '\t':
			normalized.WriteByte('\t')
		case isPreviewInvisibleOrControl(r):
			continue
		default:
			normalized.WriteRune(r)
		}
	}
	raw := strings.Trim(normalized.String(), "\n")
	if raw == "" {
		return ""
	}
	lines := strings.Split(raw, "\n")
	for i, ln := range lines {
		lines[i] = collapseLongSpaces(ln)
	}
	return strings.Join(lines, "\n")
}

// FormatPreviewField formats a single "label: value" line for confirmation
// previews. Both label and value are collapsed onto a single line so external
// line breaks can never forge fake preview lines; control, invisible, tag, and
// bidi characters are stripped, and long runs of spaces are rendered visibly
// as "[N spaces]" without truncating or altering the underlying payload.
func FormatPreviewField(label, value string) string {
	safeLabel := SanitizePreviewLine(label, 0)
	if safeLabel == "" {
		safeLabel = "Field"
	}
	return safeLabel + ": " + sanitizeSingleLinePreserveFull(value)
}

// FormatPreviewBody renders a multiline free-text body for confirmation
// previews: normalizes CRLF/CR/U+2028/U+2029 to LF, strips control, invisible,
// tag, and bidi characters (preserving accents and ZWJ between emojis),
// collapses long runs of horizontal spaces into visible "[N spaces]" markers,
// reports line and character counts, prefixes every line with "> ", and wraps
// the body in explicit BEGIN/END delimiters so embedded text can never forge
// preview headers.
func FormatPreviewBody(label, body string) string {
	safeLabel := SanitizePreviewLine(label, 40)
	if safeLabel == "" {
		safeLabel = "CONTENT"
	}
	runes := []rune(body)
	var normalized strings.Builder
	normalized.Grow(len(body))
	prevCR := false
	for i, r := range runes {
		if r == '\r' {
			normalized.WriteByte('\n')
			prevCR = true
			continue
		}
		if r == '\n' && prevCR {
			prevCR = false
			continue
		}
		prevCR = false
		switch {
		case r == '\n' || r == '\u2028' || r == '\u2029':
			normalized.WriteByte('\n')
		case r == '\u200D':
			if shouldKeepZWJ(runes, i) {
				normalized.WriteRune(r)
			}
		case r == '\t':
			normalized.WriteByte('\t')
		case isPreviewInvisibleOrControl(r):
			continue
		default:
			normalized.WriteRune(r)
		}
	}
	clean := normalized.String()
	if clean == "" {
		return fmt.Sprintf("--- BEGIN %s (0 lines, 0 chars) ---\n--- END %s ---", safeLabel, safeLabel)
	}
	charCount := len([]rune(clean))
	lines := strings.Split(clean, "\n")
	var out strings.Builder
	fmt.Fprintf(&out, "--- BEGIN %s (%d lines, %d chars) ---\n", safeLabel, len(lines), charCount)
	for _, ln := range lines {
		out.WriteString("> ")
		out.WriteString(collapseLongSpaces(ln))
		out.WriteByte('\n')
	}
	fmt.Fprintf(&out, "--- END %s ---", safeLabel)
	return out.String()
}

// PreviewChange describes one field's previous and next values for update previews.
type PreviewChange struct {
	// Field is the human-readable field label (for example, "Due date").
	Field string
	// Before is the current value before the update.
	Before string
	// After is the requested value after the update.
	After string
}

// diffWindowSnippet extracts a bounded rune window around diffIdx so changes
// beyond previewChangeMaxRunes are always surfaced explicitly in previews.
func diffWindowSnippet(runes []rune, diffIdx int) string {
	start := max(diffIdx-20, 0)
	end := min(diffIdx+60, len(runes))
	var b strings.Builder
	if start > 0 {
		b.WriteString("...")
	}
	b.WriteString(string(runes[start:end]))
	if end < len(runes) {
		b.WriteString("...")
	}
	return b.String()
}

// firstDiffRune returns the index of the first rune where a and b differ.
func firstDiffRune(a, b []rune) int {
	limit := min(len(a), len(b))
	for i := range limit {
		if a[i] != b[i] {
			return i
		}
	}
	return limit
}

// FormatPreviewChanges compares raw Before and After values and returns
// formatted "Field: before -> after" lines ONLY for changed entries, alongside
// the names of unchanged fields. When two long texts differ only after the
// truncation limit, it surfaces the window around the difference and notes the
// long text; when only whitespace, line breaks, or invisible characters differ,
// it reports that explicitly rather than hiding the change as unchanged.
func FormatPreviewChanges(changes []PreviewChange) (changed []string, unchanged []string) {
	for _, ch := range changes {
		field := SanitizePreviewLine(ch.Field, 60)
		if ch.Before == ch.After {
			if field != "" {
				unchanged = append(unchanged, field)
			}
			continue
		}
		beforeFull := SanitizePreviewLine(ch.Before, 0)
		afterFull := SanitizePreviewLine(ch.After, 0)
		if beforeFull == afterFull {
			changed = append(changed, fmt.Sprintf("%s: %s (whitespace, line breaks, or invisible characters changed)", field, SanitizePreviewLine(ch.After, previewChangeMaxRunes)))
			continue
		}
		beforeShort := SanitizePreviewLine(ch.Before, previewChangeMaxRunes)
		afterShort := SanitizePreviewLine(ch.After, previewChangeMaxRunes)
		if beforeShort == afterShort {
			aRunes := []rune(beforeFull)
			bRunes := []rune(afterFull)
			diffIdx := firstDiffRune(aRunes, bRunes)
			changed = append(changed, fmt.Sprintf(
				"%s (long text, diff at char %d): %s -> %s",
				field,
				diffIdx+1,
				diffWindowSnippet(aRunes, diffIdx),
				diffWindowSnippet(bRunes, diffIdx),
			))
			continue
		}
		changed = append(changed, fmt.Sprintf("%s: %s -> %s", field, beforeShort, afterShort))
	}
	return changed, unchanged
}

// DigitsOnly extracts only ASCII digits ('0'..'9') from s for exact equality
// checks across formatted phone numbers or tax documents.
func DigitsOnly(s string) string {
	var b strings.Builder
	for i := range len(s) {
		if s[i] >= '0' && s[i] <= '9' {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// MaskDocument masks a Brazilian CPF (11 digits) or CNPJ (14 digits) keeping
// only the middle digits so records remain distinguishable without exposing
// full personal documents. Other digit sequences keep at most the last 4 digits.
func MaskDocument(raw string) string {
	d := DigitsOnly(raw)
	switch len(d) {
	case 0:
		return ""
	case 11:
		return fmt.Sprintf("***.%s.%s-**", d[3:6], d[6:9])
	case 14:
		return fmt.Sprintf("**.%s.%s/****-**", d[2:5], d[5:8])
	default:
		if len(d) <= 4 {
			return strings.Repeat("*", len(d))
		}
		return strings.Repeat("*", len(d)-4) + d[len(d)-4:]
	}
}

// FormatDocument returns a masked CPF/CNPJ when mask is true, or the full
// sanitized document when mask is false (for example, when confirming creation
// or update of the document itself).
func FormatDocument(raw string, mask bool) string {
	if mask {
		return MaskDocument(raw)
	}
	return SanitizePreviewLine(raw, 32)
}
