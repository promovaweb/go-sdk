package linkedin

import "strings"

// isLittleTextReserved reports whether r is one of the 15 reserved characters
// in LinkedIn's "little text" format used by the Posts API commentary field:
// | { } @ [ ] ( ) < > # \ * _ ~.
func isLittleTextReserved(r rune) bool {
	switch r {
	case '|', '{', '}', '@', '[', ']', '(', ')', '<', '>', '#', '\\', '*', '_', '~':
		return true
	default:
		return false
	}
}

// EscapeLittleText escapes plain text for LinkedIn's "little text" format used
// by the Posts API commentary field, prefixing every reserved character
// (| { } @ [ ] ( ) < > # \ * _ ~) with a backslash.
//
// Callers invoke EscapeLittleText explicitly when they want literal text
// without LinkedIn interpreting reserved characters as mentions, hashtags, or
// markup. The SDK never escapes commentary automatically so caller-authored
// mentions and hashtags are preserved unchanged.
//
// Reference: https://learn.microsoft.com/en-us/linkedin/marketing/community-management/shares/little-text-format
func EscapeLittleText(text string) string {
	if text == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(text))
	for _, r := range text {
		if isLittleTextReserved(r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}
