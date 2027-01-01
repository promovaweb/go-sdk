package clickup

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ErrTeamIDRequired is returned when a request sets CustomTaskIDs to true
// without supplying TeamID, which the ClickUp API requires to resolve custom
// task identifiers.
var ErrTeamIDRequired = errors.New("clickup: team_id is required when custom_task_ids is true")

// EpochMillis represents a Unix timestamp in milliseconds (UTC). On JSON
// unmarshaling it accepts a JSON number, a numeric JSON string (common in
// ClickUp API v2 responses), an empty JSON string (decoded as 0), or JSON null
// (leaving the receiver unchanged). On JSON marshaling it emits a JSON integer.
type EpochMillis int64

// EpochMillisFromTime converts t to [EpochMillis]. A zero [time.Time] converts
// to 0.
func EpochMillisFromTime(t time.Time) EpochMillis {
	if t.IsZero() {
		return 0
	}
	return EpochMillis(t.UnixMilli())
}

// Time returns the UTC [time.Time] represented by e, or the zero [time.Time]
// when e is 0.
func (e EpochMillis) Time() time.Time {
	if e == 0 {
		return time.Time{}
	}
	return time.UnixMilli(int64(e)).UTC()
}

// MarshalJSON encodes e as a JSON integer in milliseconds.
func (e EpochMillis) MarshalJSON() ([]byte, error) {
	return strconv.AppendInt(nil, int64(e), 10), nil
}

// UnmarshalJSON decodes a JSON integer, numeric string, empty string, or null
// into e.
func (e *EpochMillis) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("clickup: decode epoch millis string: %w", err)
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*e = 0
			return nil
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return fmt.Errorf("clickup: invalid epoch millis %q: %w", s, err)
		}
		*e = EpochMillis(n)
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var num json.Number
	if err := dec.Decode(&num); err != nil {
		return fmt.Errorf("clickup: epoch millis must be a number, string, or null: %w", err)
	}
	if n, err := num.Int64(); err == nil {
		*e = EpochMillis(n)
		return nil
	}
	return fmt.Errorf("clickup: invalid epoch millis number %q", num.String())
}

// Nullable models a three-state optional JSON field: omitted (zero value,
// Set=false), explicit JSON null (Set=true, Null=true), or a concrete value
// (Set=true, Null=false). Use struct tag `json:"field,omitzero"` so unset
// values are omitted while explicit nulls are serialized as `"field": null`.
type Nullable[T any] struct {
	// Value holds the inner value when Set is true and Null is false.
	Value T
	// Set reports whether this field was explicitly populated (either to a value
	// or to JSON null).
	Set bool
	// Null reports whether this field was explicitly set to JSON null.
	Null bool
}

// Some returns a [Nullable] set to value v.
func Some[T any](v T) Nullable[T] {
	return Nullable[T]{Value: v, Set: true}
}

// Null returns a [Nullable] explicitly set to JSON null.
func Null[T any]() Nullable[T] {
	return Nullable[T]{Set: true, Null: true}
}

// IsZero reports whether n is unset, enabling `json:",omitzero"` to omit unset
// fields while preserving explicit nulls.
func (n Nullable[T]) IsZero() bool {
	return !n.Set
}

// MarshalJSON encodes n as JSON null when unset or Null, or marshals Value.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if !n.Set || n.Null {
		return []byte("null"), nil
	}
	return json.Marshal(n.Value)
}

// UnmarshalJSON decodes JSON null or a concrete value into n.
func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	n.Set = true
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		var zero T
		n.Value = zero
		n.Null = true
		return nil
	}
	n.Null = false
	return json.Unmarshal(trimmed, &n.Value)
}

// StringID is a ClickUp resource identifier represented as a string in Go. On
// JSON unmarshaling it accepts a JSON string, a JSON number (converted to its
// canonical string form), or JSON null (leaving the receiver unchanged).
type StringID string

// String returns the identifier as a plain string.
func (id StringID) String() string {
	return string(id)
}

// MarshalJSON encodes id as a JSON string.
func (id StringID) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(id))
}

// UnmarshalJSON decodes a JSON string, number, or null into id.
func (id *StringID) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("clickup: decode id string: %w", err)
		}
		*id = StringID(s)
		return nil
	}
	if trimmed[0] == '-' || (trimmed[0] >= '0' && trimmed[0] <= '9') {
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.UseNumber()
		var num json.Number
		if err := dec.Decode(&num); err != nil {
			return fmt.Errorf("clickup: decode id number: %w", err)
		}
		*id = StringID(num.String())
		return nil
	}
	return errors.New("clickup: id must be a JSON string, number, or null")
}

// OrderIndex represents a ClickUp ordering value (such as task, status, list,
// folder, or checklist orderindex) that ClickUp returns inconsistently as a
// decimal string (e.g. "1.0000000"), an integer (0), a float, or null.
type OrderIndex string

// String returns the raw orderindex representation.
func (o OrderIndex) String() string {
	return string(o)
}

// MarshalJSON encodes o as a JSON string.
func (o OrderIndex) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(o))
}

// UnmarshalJSON decodes a JSON string, number, or null into o.
func (o *OrderIndex) UnmarshalJSON(data []byte) error {
	var sid StringID
	if err := sid.UnmarshalJSON(data); err != nil {
		return err
	}
	if sid != "" {
		*o = OrderIndex(sid)
	}
	return nil
}

// FlexInt represents an integer value that ClickUp APIs may serialize as either
// a JSON number or a numeric JSON string (or null).
type FlexInt int64

// MarshalJSON encodes v as a JSON integer.
func (v FlexInt) MarshalJSON() ([]byte, error) {
	return strconv.AppendInt(nil, int64(v), 10), nil
}

// UnmarshalJSON decodes a JSON integer, numeric string, empty string, or null
// into v.
func (v *FlexInt) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("clickup: decode flex int string: %w", err)
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*v = 0
			return nil
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return fmt.Errorf("clickup: invalid flex int %q: %w", s, err)
		}
		*v = FlexInt(n)
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var num json.Number
	if err := dec.Decode(&num); err != nil {
		return fmt.Errorf("clickup: flex int must be a number, string, or null: %w", err)
	}
	if n, err := num.Int64(); err == nil {
		*v = FlexInt(n)
		return nil
	}
	return fmt.Errorf("clickup: invalid flex int number %q", num.String())
}

// CustomFieldValue holds the dynamic JSON value of a ClickUp Custom Field,
// whose wire shape depends on the field type (text, number, date, dropdown,
// labels, users, location, checkbox, etc.). It preserves the raw JSON and
// exposes typed accessor methods.
//
// See https://developer.clickup.com/docs/customfields for field value shapes.
type CustomFieldValue struct {
	// Raw preserves the original JSON value returned by ClickUp.
	// Free-form per custom field type; see https://developer.clickup.com/docs/customfields.
	Raw json.RawMessage
}

// IsNull reports whether v is unset or JSON null.
func (v CustomFieldValue) IsNull() bool {
	trimmed := bytes.TrimSpace(v.Raw)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}

// IsZero reports whether v is unset or JSON null, allowing `json:",omitzero"`
// to omit absent custom field values instead of emitting JSON null.
func (v CustomFieldValue) IsZero() bool {
	return v.IsNull()
}

// MarshalJSON writes the raw JSON value, or null when unset.
func (v CustomFieldValue) MarshalJSON() ([]byte, error) {
	if len(bytes.TrimSpace(v.Raw)) == 0 {
		return []byte("null"), nil
	}
	return v.Raw, nil
}

// UnmarshalJSON stores a copy of data (including JSON null) in v.Raw.
func (v *CustomFieldValue) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		v.Raw = nil
		return nil
	}
	v.Raw = append(v.Raw[:0], trimmed...)
	return nil
}

// Text decodes a string custom field value (short_text, text, url, email,
// phone, formula, etc.).
func (v CustomFieldValue) Text() (string, bool) {
	if v.IsNull() {
		return "", false
	}
	var s string
	if err := json.Unmarshal(v.Raw, &s); err != nil {
		return "", false
	}
	return s, true
}

// Number decodes a numeric custom field value (number, currency, percentage,
// rating, automatic_progress), accepting both JSON numbers and numeric strings.
func (v CustomFieldValue) Number() (float64, bool) {
	if v.IsNull() {
		return 0, false
	}
	var n float64
	if err := json.Unmarshal(v.Raw, &n); err == nil {
		return n, true
	}
	var s string
	if err := json.Unmarshal(v.Raw, &s); err == nil {
		if parsed, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
			return parsed, true
		}
	}
	return 0, false
}

// Bool decodes a checkbox custom field value, accepting JSON booleans or
// "true"/"false" strings.
func (v CustomFieldValue) Bool() (bool, bool) {
	if v.IsNull() {
		return false, false
	}
	var b bool
	if err := json.Unmarshal(v.Raw, &b); err == nil {
		return b, true
	}
	var s string
	if err := json.Unmarshal(v.Raw, &s); err == nil {
		if parsed, err := strconv.ParseBool(strings.TrimSpace(s)); err == nil {
			return parsed, true
		}
	}
	return false, false
}

// Time decodes a date custom field value (Unix epoch milliseconds as string or
// number) into a UTC [time.Time].
func (v CustomFieldValue) Time() (time.Time, bool) {
	if v.IsNull() {
		return time.Time{}, false
	}
	var em EpochMillis
	if err := json.Unmarshal(v.Raw, &em); err != nil || em == 0 {
		return time.Time{}, false
	}
	return em.Time(), true
}

// Options decodes dropdown or label custom field values into a slice of option
// identifiers (UUIDs or orderindices as strings).
func (v CustomFieldValue) Options() ([]string, bool) {
	if v.IsNull() {
		return nil, false
	}
	var arr []StringID
	if err := json.Unmarshal(v.Raw, &arr); err == nil {
		out := make([]string, len(arr))
		for i, id := range arr {
			out[i] = string(id)
		}
		return out, true
	}
	var single StringID
	if err := json.Unmarshal(v.Raw, &single); err == nil && single != "" {
		return []string{string(single)}, true
	}
	return nil, false
}

// Users decodes a people/users custom field value into a slice of [User].
func (v CustomFieldValue) Users() ([]User, bool) {
	if v.IsNull() {
		return nil, false
	}
	var users []User
	if err := json.Unmarshal(v.Raw, &users); err != nil {
		return nil, false
	}
	return users, true
}

// Location decodes a location custom field value into [CustomFieldLocationValue].
func (v CustomFieldValue) Location() (CustomFieldLocationValue, bool) {
	if v.IsNull() {
		return CustomFieldLocationValue{}, false
	}
	var loc CustomFieldLocationValue
	if err := json.Unmarshal(v.Raw, &loc); err != nil {
		return CustomFieldLocationValue{}, false
	}
	return loc, true
}

// CustomTaskIDOptions configures custom task ID resolution on ClickUp v2 task
// endpoints. When CustomTaskIDs is true, TeamID (Workspace ID) is mandatory;
// the SDK returns [ErrTeamIDRequired] before issuing any HTTP request if TeamID
// is empty.
type CustomTaskIDOptions struct {
	// CustomTaskIDs instructs ClickUp to interpret task_id as a custom task ID.
	CustomTaskIDs bool
	// TeamID is the Workspace ID (called team_id by the ClickUp v2 API) required
	// whenever CustomTaskIDs is true.
	TeamID string
}

// applyQuery validates o and writes custom_task_ids and team_id to q.
func (o CustomTaskIDOptions) applyQuery(q url.Values) error {
	if !o.CustomTaskIDs {
		if strings.TrimSpace(o.TeamID) != "" {
			q.Set("team_id", o.TeamID)
		}
		return nil
	}
	if strings.TrimSpace(o.TeamID) == "" {
		return ErrTeamIDRequired
	}
	q.Set("custom_task_ids", "true")
	q.Set("team_id", o.TeamID)
	return nil
}

// CustomFieldFilter represents a single custom field filter object serialized
// as JSON in the custom_fields query parameter of ClickUp task queries.
type CustomFieldFilter struct {
	// FieldID is the UUID of the custom field to filter on.
	FieldID string `json:"field_id"`
	// Operator is the comparison operator (for example, "=", "!=", "<", ">",
	// "IS SET", "IS NOT SET", "ANY", "ALL").
	Operator string `json:"operator"`
	// Value is the optional comparison value for the operator.
	Value any `json:"value,omitempty"`
}

// encodeCustomFieldFilters marshals filters into the JSON array string expected
// by ClickUp's custom_fields query parameter.
func encodeCustomFieldFilters(filters []CustomFieldFilter) (string, error) {
	raw, err := json.Marshal(filters)
	if err != nil {
		return "", fmt.Errorf("clickup: encode custom_fields filter: %w", err)
	}
	return string(raw), nil
}
