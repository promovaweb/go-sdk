// Package tags provides multi-tenant taxonomy and polymorphic tag attachment
// for domain subjects, enforcing fail-closed tenant isolation via context.
package tags

import (
	"errors"
	"strings"
	"time"
	"unicode"
)

var (
	// ErrInvalidName indicates that a tag name is empty or produces an empty slug.
	ErrInvalidName = errors.New("tags: invalid tag name")
	// ErrInvalidSubject indicates that a subject has an empty Type or ID.
	ErrInvalidSubject = errors.New("tags: invalid subject")
	// ErrInvalidTagID indicates that a tag identifier is empty.
	ErrInvalidTagID = errors.New("tags: invalid tag id")
	// ErrNotFound indicates that the requested tag does not exist in the tenant.
	ErrNotFound = errors.New("tags: tag not found")
)

// Tag represents a taxonomy label scoped to a single tenant.
type Tag struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Type      string    `json:"type,omitempty"`
	Color     string    `json:"color,omitempty"`
	Order     int       `json:"order,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Subject identifies a polymorphic domain entity that can receive tags.
type Subject struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// Validate checks that both Subject.Type and Subject.ID are non-empty.
func (s Subject) Validate() error {
	if strings.TrimSpace(s.Type) == "" || strings.TrimSpace(s.ID) == "" {
		return ErrInvalidSubject
	}
	return nil
}

// Slugify normalizes name into a clean lowercase ASCII hyphen-separated slug.
func Slugify(name string) string {
	var b strings.Builder
	b.Grow(len(name))

	lastHyphen := true
	for _, r := range name {
		if repl, ok := asciiTransliteration[r]; ok {
			for _, cr := range repl {
				b.WriteRune(cr)
				lastHyphen = false
			}
			continue
		}

		r = unicode.ToLower(r)
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastHyphen = false
			continue
		}

		if !lastHyphen {
			b.WriteByte('-')
			lastHyphen = true
		}
	}

	return strings.Trim(b.String(), "-")
}

var asciiTransliteration = map[rune]string{
	'À': "a", 'Á': "a", 'Â': "a", 'Ã': "a", 'Ä': "a", 'Å': "a", 'Æ': "ae",
	'à': "a", 'á': "a", 'â': "a", 'ã': "a", 'ä': "a", 'å': "a", 'æ': "ae",
	'Ç': "c", 'ç': "c", 'Ć': "c", 'ć': "c", 'Č': "c", 'č': "c",
	'Ď': "d", 'ď': "d", 'Đ': "d", 'đ': "d",
	'È': "e", 'É': "e", 'Ê': "e", 'Ë': "e", 'Ě': "e",
	'è': "e", 'é': "e", 'ê': "e", 'ë': "e", 'ě': "e",
	'Ğ': "g", 'ğ': "g",
	'Ì': "i", 'Í': "i", 'Î': "i", 'Ï': "i", 'İ': "i", 'ı': "i",
	'ì': "i", 'í': "i", 'î': "i", 'ï': "i",
	'Ł': "l", 'ł': "l",
	'Ñ': "n", 'ñ': "n", 'Ń': "n", 'ń': "n", 'Ň': "n", 'ň': "n",
	'Ò': "o", 'Ó': "o", 'Ô': "o", 'Õ': "o", 'Ö': "o", 'Ø': "o", 'Œ': "oe",
	'ò': "o", 'ó': "o", 'ô': "o", 'õ': "o", 'ö': "o", 'ø': "o", 'œ': "oe",
	'Ř': "r", 'ř': "r",
	'Ś': "s", 'ś': "s", 'Š': "s", 'š': "s", 'Ş': "s", 'ş': "s", 'ß': "ss",
	'Ť': "t", 'ť': "t", 'Ţ': "t", 'ţ': "t",
	'Ù': "u", 'Ú': "u", 'Û': "u", 'Ü': "u", 'Ů': "u",
	'ù': "u", 'ú': "u", 'û': "u", 'ü': "u", 'ů': "u",
	'Ý': "y", 'Ÿ': "y", 'ý': "y", 'ÿ': "y",
	'Ź': "z", 'ź': "z", 'Ż': "z", 'ż': "z", 'Ž': "z", 'ž': "z",
}
