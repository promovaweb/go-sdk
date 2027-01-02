package gitcli

import (
	"regexp"
	"strings"
	"unicode"
)

const redactedToken = "***"

var urlUserInfoRe = regexp.MustCompile(`(?i)\b([a-z][a-z0-9+.-]*://)([^/@\s]+)@`)

// RedactURL removes any username/password or token embedded in a URL string.
func RedactURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	return urlUserInfoRe.ReplaceAllString(raw, "${1}"+redactedToken+"@")
}

// RedactText redacts embedded credentials from any URLs found inside s.
func RedactText(s string) string {
	if s == "" {
		return ""
	}
	return urlUserInfoRe.ReplaceAllString(s, "${1}"+redactedToken+"@")
}

// ValidateRef rejects empty refs, refs starting with '-' (flag injection),
// whitespace, control characters, "..", and characters disallowed by git.
func ValidateRef(ref string) error {
	if ref == "" {
		return ErrEmptyRef
	}
	if strings.HasPrefix(ref, "-") {
		return ErrInvalidRef
	}
	if strings.Contains(ref, "..") || strings.Contains(ref, "@{") || strings.HasSuffix(ref, ".lock") {
		return ErrInvalidRef
	}
	for _, r := range ref {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return ErrInvalidRef
		}
		switch r {
		case '~', '^', ':', '?', '*', '[', '\\':
			return ErrInvalidRef
		}
	}
	return nil
}

func redactArgs(args []string) []string {
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = RedactText(a)
	}
	return out
}
