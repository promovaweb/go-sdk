package id

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var validPrefixRe = regexp.MustCompile(`^[a-z][a-z0-9]{1,15}$`)

// PrefixID representa um identificador de API no formato <prefix>_<ulid>
// (ex.: usr_01J..., ord_01J..., inv_01J...).
type PrefixID struct {
	prefix string
	ulid   ULID
}

// New gera um novo PrefixID com o prefixo informado e um ULID monotônico.
func New(prefix string) (PrefixID, error) {
	if !validPrefixRe.MatchString(prefix) {
		return PrefixID{}, fmt.Errorf("%w: %q", ErrInvalidPrefix, prefix)
	}
	u, err := NewULID()
	if err != nil {
		return PrefixID{}, err
	}
	return PrefixID{prefix: prefix, ulid: u}, nil
}

// MustNew gera um novo PrefixID e entra em panic em caso de erro.
func MustNew(prefix string) PrefixID {
	p, err := New(prefix)
	if err != nil {
		panic(err)
	}
	return p
}

// Parse faz o parse de uma string no formato <prefix>_<ulid>.
func Parse(s string) (PrefixID, error) {
	prefix, rawULID, ok := strings.Cut(s, "_")
	if !ok {
		return PrefixID{}, fmt.Errorf("%w: missing '_' separator", ErrInvalidPrefixID)
	}
	if !validPrefixRe.MatchString(prefix) {
		return PrefixID{}, fmt.Errorf("%w: %q", ErrInvalidPrefix, prefix)
	}
	u, err := ParseULID(rawULID)
	if err != nil {
		return PrefixID{}, fmt.Errorf("%w: %v", ErrInvalidPrefixID, err)
	}
	return PrefixID{prefix: prefix, ulid: u}, nil
}

// MustHavePrefix faz o parse de s e exige que o prefixo seja igual a expectedPrefix.
func MustHavePrefix(s, expectedPrefix string) (PrefixID, error) {
	if !validPrefixRe.MatchString(expectedPrefix) {
		return PrefixID{}, fmt.Errorf("%w: %q", ErrInvalidPrefix, expectedPrefix)
	}
	p, err := Parse(s)
	if err != nil {
		return PrefixID{}, err
	}
	if p.prefix != expectedPrefix {
		return PrefixID{}, fmt.Errorf("%w: expected %q, got %q", ErrPrefixMismatch, expectedPrefix, p.prefix)
	}
	return p, nil
}

// Prefix retorna o prefixo do identificador.
func (p PrefixID) Prefix() string {
	return p.prefix
}

// ULID retorna o ULID subjacente.
func (p PrefixID) ULID() ULID {
	return p.ulid
}

// Time retorna o timestamp UTC embutido no ULID.
func (p PrefixID) Time() time.Time {
	return p.ulid.Time()
}

// String retorna a representação canônica <prefix>_<ulid>.
func (p PrefixID) String() string {
	if p.IsZero() {
		return ""
	}
	return p.prefix + "_" + p.ulid.String()
}

// IsZero indica se o PrefixID não foi inicializado.
func (p PrefixID) IsZero() bool {
	return p.prefix == "" && p.ulid.IsZero()
}

// MarshalText implementa encoding.TextMarshaler.
func (p PrefixID) MarshalText() ([]byte, error) {
	return []byte(p.String()), nil
}

// UnmarshalText implementa encoding.TextUnmarshaler.
func (p *PrefixID) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*p = PrefixID{}
		return nil
	}
	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*p = parsed
	return nil
}

// MarshalJSON implementa json.Marshaler.
func (p PrefixID) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.String())
}

// UnmarshalJSON implementa json.Unmarshaler.
func (p *PrefixID) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidPrefixID, err)
	}
	if s == "" {
		*p = PrefixID{}
		return nil
	}
	parsed, err := Parse(s)
	if err != nil {
		return err
	}
	*p = parsed
	return nil
}

// Value implementa database/sql/driver.Valuer.
func (p PrefixID) Value() (driver.Value, error) {
	return p.String(), nil
}

// Scan implementa database/sql.Scanner.
func (p *PrefixID) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*p = PrefixID{}
		return nil
	case string:
		if v == "" {
			*p = PrefixID{}
			return nil
		}
		parsed, err := Parse(v)
		if err != nil {
			return err
		}
		*p = parsed
		return nil
	case []byte:
		if len(v) == 0 {
			*p = PrefixID{}
			return nil
		}
		parsed, err := Parse(string(v))
		if err != nil {
			return err
		}
		*p = parsed
		return nil
	default:
		return fmt.Errorf("%w: unsupported scan type %T", ErrInvalidPrefixID, src)
	}
}
