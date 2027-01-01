package brevo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Decimal represents an exact base-10 numeric value (such as monetary amounts,
// prices, discounts, balances, or loyalty points) without using float64.
// The zero value is empty and omitted when tagged with json:",omitzero".
type Decimal string

// ParseDecimal validates and normalizes raw as a [Decimal] value.
func ParseDecimal(raw string) (Decimal, error) {
	s := strings.TrimSpace(raw)
	if !isValidDecimalString(s) {
		return "", fmt.Errorf("brevo: invalid decimal %q", raw)
	}
	return Decimal(s), nil
}

// String returns the canonical string representation of d.
func (d Decimal) String() string {
	return string(d)
}

// IsZero reports whether d is empty.
func (d Decimal) IsZero() bool {
	return d == ""
}

// MarshalJSON encodes d as a JSON number, or null when empty.
func (d Decimal) MarshalJSON() ([]byte, error) {
	if d == "" {
		return []byte("null"), nil
	}
	if !isValidDecimalString(string(d)) {
		return nil, fmt.Errorf("brevo: invalid decimal %q", string(d))
	}
	return []byte(d), nil
}

// UnmarshalJSON decodes a JSON number, numeric string, or null into d.
func (d *Decimal) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return errors.New("brevo: decimal string is malformed")
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*d = ""
			return nil
		}
		if !isValidDecimalString(s) {
			return fmt.Errorf("brevo: invalid decimal %q", s)
		}
		*d = Decimal(s)
		return nil
	}
	s := string(trimmed)
	if !isValidDecimalString(s) {
		return fmt.Errorf("brevo: invalid decimal %q", s)
	}
	*d = Decimal(s)
	return nil
}

// isValidDecimalString reports whether s is a valid JSON number grammar string.
func isValidDecimalString(s string) bool {
	if s == "" {
		return false
	}
	i := 0
	if s[i] == '-' {
		i++
		if i == len(s) {
			return false
		}
	}
	if s[i] == '0' {
		i++
	} else if s[i] >= '1' && s[i] <= '9' {
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	} else {
		return false
	}
	if i < len(s) && s[i] == '.' {
		i++
		start := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == start {
			return false
		}
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		start := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == start {
			return false
		}
	}
	return i == len(s)
}

// Nullable represents a three-state JSON field: unset (omitted with omitzero),
// explicitly null, or holding a typed value.
type Nullable[T any] struct {
	// set reports whether the field was explicitly assigned (either null or a value).
	set bool
	// valid reports whether Value holds a non-null value.
	valid bool
	// value holds the underlying value when valid is true.
	value T
}

// Some returns a [Nullable] holding v.
func Some[T any](v T) Nullable[T] {
	return Nullable[T]{set: true, valid: true, value: v}
}

// Null returns a [Nullable] representing an explicit JSON null.
func Null[T any]() Nullable[T] {
	return Nullable[T]{set: true, valid: false}
}

// IsZero reports whether n is unset and should be omitted by json:",omitzero".
func (n Nullable[T]) IsZero() bool {
	return !n.set
}

// IsSet reports whether n was explicitly set to either null or a value.
func (n Nullable[T]) IsSet() bool {
	return n.set
}

// IsNull reports whether n is explicitly set to null.
func (n Nullable[T]) IsNull() bool {
	return n.set && !n.valid
}

// Get returns the underlying value and whether it is present (non-null).
func (n Nullable[T]) Get() (T, bool) {
	return n.value, n.valid
}

// MarshalJSON encodes n as null when explicitly null, or marshals its value.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if !n.valid {
		return []byte("null"), nil
	}
	return json.Marshal(n.value)
}

// UnmarshalJSON decodes JSON null or a value of type T into n.
func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*n = Null[T]()
		return nil
	}
	var v T
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return err
	}
	*n = Some(v)
	return nil
}

// ContactIdentifierType identifies which kind of contact key is passed in a
// /contacts/{identifier} path segment.
type ContactIdentifierType string

// Supported Brevo contact identifier types.
const (
	// ContactIdentifierEmail identifies a contact by email address.
	ContactIdentifierEmail ContactIdentifierType = "email_id"
	// ContactIdentifierID identifies a contact by numeric Brevo contact ID.
	ContactIdentifierID ContactIdentifierType = "contact_id"
	// ContactIdentifierExtID identifies a contact by external ID (ext_id).
	ContactIdentifierExtID ContactIdentifierType = "ext_id"
	// ContactIdentifierPhone identifies a contact by SMS/phone number.
	ContactIdentifierPhone ContactIdentifierType = "phone_id"
	// ContactIdentifierWhatsApp identifies a contact by WhatsApp number.
	ContactIdentifierWhatsApp ContactIdentifierType = "whatsapp_id"
	// ContactIdentifierLandline identifies a contact by landline number.
	ContactIdentifierLandline ContactIdentifierType = "landline_number_id"
)

// ContactIdentifier unambiguously identifies a Brevo contact by numeric ID,
// email address, external ID, phone number, WhatsApp number, or landline
// number. The value is URL-path-escaped automatically when building requests.
type ContactIdentifier struct {
	// Value is the raw identifier string sent in the URL path segment.
	Value string
	// Type is the optional identifierType query parameter matching Value.
	Type ContactIdentifierType
}

// ContactID returns a [ContactIdentifier] for a numeric Brevo contact ID.
func ContactID(id int64) ContactIdentifier {
	if id <= 0 {
		return ContactIdentifier{Type: ContactIdentifierID}
	}
	return ContactIdentifier{
		Value: strconv.FormatInt(id, 10),
		Type:  ContactIdentifierID,
	}
}

// ContactEmail returns a [ContactIdentifier] for a contact email address.
func ContactEmail(email string) ContactIdentifier {
	return ContactIdentifier{
		Value: strings.TrimSpace(email),
		Type:  ContactIdentifierEmail,
	}
}

// ContactExternalID returns a [ContactIdentifier] for an external contact ID.
func ContactExternalID(extID string) ContactIdentifier {
	return ContactIdentifier{
		Value: strings.TrimSpace(extID),
		Type:  ContactIdentifierExtID,
	}
}

// ContactPhone returns a [ContactIdentifier] for a contact phone/SMS number.
func ContactPhone(phone string) ContactIdentifier {
	return ContactIdentifier{
		Value: strings.TrimSpace(phone),
		Type:  ContactIdentifierPhone,
	}
}

// ContactWhatsApp returns a [ContactIdentifier] for a contact WhatsApp number.
func ContactWhatsApp(whatsapp string) ContactIdentifier {
	return ContactIdentifier{
		Value: strings.TrimSpace(whatsapp),
		Type:  ContactIdentifierWhatsApp,
	}
}

// ContactLandline returns a [ContactIdentifier] for a contact landline number.
func ContactLandline(landline string) ContactIdentifier {
	return ContactIdentifier{
		Value: strings.TrimSpace(landline),
		Type:  ContactIdentifierLandline,
	}
}

// validate checks that id carries a non-empty identifier value.
func (id ContactIdentifier) validate() error {
	if strings.TrimSpace(id.Value) == "" {
		return errors.New("brevo: contact identifier must not be empty")
	}
	return nil
}

// UploadFile represents a file streamed in a multipart/form-data request.
// If Body also implements [io.Closer], the caller remains responsible for
// closing it. Do not reuse Body after the request context is canceled.
type UploadFile struct {
	// Filename is the filename reported in the multipart Content-Disposition
	// header. Control characters are rejected.
	Filename string
	// ContentType is the optional MIME media type for the file part (defaults
	// to "application/octet-stream"). Control characters and invalid media types
	// are rejected.
	ContentType string
	// Body supplies the file content streamed to the server.
	Body io.Reader
}

// DownloadOptions configures streaming file downloads.
type DownloadOptions struct {
	// MaxBytes overrides the maximum number of bytes accepted for this download
	// call. Zero uses the client's configured [WithMaxResponseBytes] limit.
	MaxBytes int64
}
