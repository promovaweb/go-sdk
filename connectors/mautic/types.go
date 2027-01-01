package mautic

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// FlexInt decodes a JSON integer, quoted numeric string (such as Mautic's
// "total": "42"), or null into an int.
type FlexInt int

// UnmarshalJSON implements [json.Unmarshaler], accepting JSON numbers, quoted
// integer strings, empty strings, and null.
func (f *FlexInt) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*f = 0
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*f = 0
			return nil
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return fmt.Errorf("mautic: invalid integer string %q: %w", s, err)
		}
		*f = FlexInt(n)
		return nil
	}
	var n int
	if err := json.Unmarshal(trimmed, &n); err != nil {
		return err
	}
	*f = FlexInt(n)
	return nil
}

// ListMap decodes Mautic v1 collection values that PHP serializes either as a
// JSON object keyed by entity ID ({"12": {...}, "2": {...}}), a JSON array
// ([...]), an empty array ([]), or null. When decoding an object, keys are
// sorted numerically if all keys parse as integers, or lexicographically
// otherwise, guaranteeing deterministic iteration order.
type ListMap[T any] []T

// UnmarshalJSON implements [json.Unmarshaler].
func (l *ListMap[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*l = nil
		return nil
	}
	switch trimmed[0] {
	case '[':
		var slice []T
		if err := json.Unmarshal(trimmed, &slice); err != nil {
			return err
		}
		*l = slice
		return nil
	case '{':
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(trimmed, &obj); err != nil {
			return err
		}
		if len(obj) == 0 {
			*l = nil
			return nil
		}
		keys := sortObjectKeys(obj)
		out := make([]T, 0, len(keys))
		for _, k := range keys {
			var item T
			if err := json.Unmarshal(obj[k], &item); err != nil {
				return err
			}
			out = append(out, item)
		}
		*l = out
		return nil
	default:
		return errors.New("mautic: expected JSON array, object, or null for list")
	}
}

// sortObjectKeys returns the keys of m sorted numerically when every key parses
// as an int64, or lexicographically otherwise.
func sortObjectKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	allInt := true
	for k := range m {
		keys = append(keys, k)
		if allInt {
			if _, err := strconv.ParseInt(k, 10, 64); err != nil {
				allInt = false
			}
		}
	}
	if allInt {
		sort.Slice(keys, func(i, j int) bool {
			ai, _ := strconv.ParseInt(keys[i], 10, 64)
			aj, _ := strconv.ParseInt(keys[j], 10, 64)
			return ai < aj
		})
	} else {
		sort.Strings(keys)
	}
	return keys
}

// Timestamp wraps [time.Time] and tolerates all Mautic date/time formats:
// RFC 3339, "2006-01-02 15:04:05", "2006-01-02", empty strings, and null.
type Timestamp struct {
	// Time is the parsed UTC or timezone-aware timestamp value.
	time.Time
}

// timestampLayouts lists the date/time layouts accepted by [Timestamp.UnmarshalJSON].
var timestampLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02T15:04:05-0700",
	"2006-01-02 15:04:05",
	"2006-01-02",
}

// UnmarshalJSON implements [json.Unmarshaler], accepting Mautic timestamp
// strings, empty strings, and null.
func (t *Timestamp) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		t.Time = time.Time{}
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return err
	}
	s = strings.TrimSpace(s)
	if s == "" {
		t.Time = time.Time{}
		return nil
	}
	for _, layout := range timestampLayouts {
		if parsed, err := time.Parse(layout, s); err == nil {
			t.Time = parsed
			return nil
		}
	}
	return fmt.Errorf("mautic: unsupported timestamp format %q", s)
}

// MarshalJSON implements [json.Marshaler], formatting zero timestamps as null
// and non-zero timestamps as RFC 3339 strings.
func (t Timestamp) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(t.Format(time.RFC3339))
}

// SuccessResponse models Mautic endpoints that return a boolean success flag.
type SuccessResponse struct {
	// Success reports whether the operation succeeded on the server.
	Success bool `json:"success"`
	// Extra preserves any undocumented fields returned by the server.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and
// accepting null.
func (r *SuccessResponse) UnmarshalJSON(data []byte) error {
	type alias SuccessResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving any unknown fields in
// [SuccessResponse.Extra] without overwriting known fields.
func (r SuccessResponse) MarshalJSON() ([]byte, error) {
	type alias SuccessResponse
	return marshalWithExtra(alias(r), r.Extra)
}

// BatchItemError describes a single failed item inside a Mautic batch response.
type BatchItemError struct {
	// Index is the zero-based item index in the batch request.
	Index int
	// StatusCode is the HTTP status code reported for this item, if present.
	StatusCode int
	// Error is the parsed [*APIError] for this item.
	Error *APIError
}

// BatchResult holds the full per-item outcome of a Mautic batch operation
// (create, update, replace, or delete), preserving both succeeded items and
// partial failures.
type BatchResult[T any] struct {
	// Items contains the entities returned by the batch operation.
	Items []T
	// StatusCodes contains the per-item HTTP status codes returned by Mautic.
	StatusCodes []int
	// Errors contains any per-item failures reported in the batch payload.
	Errors []BatchItemError
}

// HasErrors reports whether any item in the batch failed.
func (r BatchResult[T]) HasErrors() bool {
	return len(r.Errors) > 0
}

// structTagCache caches the set of known JSON field names for each struct type.
var structTagCache sync.Map

// knownJSONFields returns the set of JSON tag names defined on struct type t.
func knownJSONFields(t reflect.Type) map[string]struct{} {
	if v, ok := structTagCache.Load(t); ok {
		return v.(map[string]struct{})
	}
	fields := make(map[string]struct{}, t.NumField())
	for i := range t.NumField() {
		sf := t.Field(i)
		tag := sf.Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if name != "" {
			fields[name] = struct{}{}
		}
	}
	structTagCache.Store(t, fields)
	return fields
}

// unmarshalWithExtra unmarshals a JSON object into dst (a pointer to a struct
// alias) while preserving any unrecognized top-level keys in *extra. JSON null
// and empty PHP arrays ([]) leave dst zeroed and return nil.
func unmarshalWithExtra(data []byte, dst any, extra *map[string]json.RawMessage) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("[]")) {
		return nil
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return err
	}
	if err := json.Unmarshal(trimmed, dst); err != nil {
		return err
	}
	known := knownJSONFields(reflect.TypeOf(dst).Elem())
	var unknown map[string]json.RawMessage
	for k, v := range raw {
		if _, ok := known[k]; !ok {
			if unknown == nil {
				unknown = make(map[string]json.RawMessage)
			}
			unknown[k] = v
		}
	}
	*extra = unknown
	return nil
}

// marshalWithExtra serializes baseStruct (a struct alias value) and merges any
// unknown keys from extra into the output JSON object without overwriting
// known struct fields.
func marshalWithExtra(baseStruct any, extra map[string]json.RawMessage) ([]byte, error) {
	baseBytes, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}
	if len(extra) == 0 {
		return baseBytes, nil
	}
	var m map[string]json.RawMessage
	_ = json.Unmarshal(baseBytes, &m)
	known := knownJSONFields(reflect.TypeOf(baseStruct))
	for k, v := range extra {
		if _, isKnown := known[k]; isKnown {
			continue
		}
		m[k] = v
	}
	return json.Marshal(m)
}

// marshalWithCustomFields serializes baseStruct into a flat JSON object and
// merges customFields at the top level without mutating baseStruct.
func marshalWithCustomFields(baseStruct any, customFields map[string]any) ([]byte, error) {
	baseBytes, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}
	if len(customFields) == 0 {
		return baseBytes, nil
	}
	var m map[string]any
	_ = json.Unmarshal(baseBytes, &m)
	for k, v := range customFields {
		m[k] = v
	}
	return json.Marshal(m)
}

// ContactFieldValue models a single field entry inside Mautic's grouped contact
// or company fields (fields.core, fields.social, fields.personal,
// fields.professional).
type ContactFieldValue struct {
	// ID is the field identifier.
	ID FlexInt `json:"id"`
	// Label is the human-readable field label.
	Label string `json:"label"`
	// Alias is the machine-readable field alias (for example, "email").
	Alias string `json:"alias"`
	// Type is the field data type (for example, "text", "email", "select").
	Type string `json:"type"`
	// Group is the field group (for example, "core", "social").
	Group string `json:"group"`
	// Object is the owning object ("lead" or "company").
	Object string `json:"object"`
	// Value holds the raw JSON value of the field.
	Value json.RawMessage `json:"value"`
}

// EntityFields models Mautic's dual-layout fields object returned on Contact
// and Company responses (grouped in Core/Social/Personal/Professional and
// flattened in All).
type EntityFields struct {
	// Core holds fields in the "core" group.
	Core map[string]ContactFieldValue `json:"core"`
	// Social holds fields in the "social" group.
	Social map[string]ContactFieldValue `json:"social"`
	// Personal holds fields in the "personal" group.
	Personal map[string]ContactFieldValue `json:"personal"`
	// Professional holds fields in the "professional" group.
	Professional map[string]ContactFieldValue `json:"professional"`
	// All holds the flattened alias-to-value map including instance custom fields.
	All map[string]json.RawMessage `json:"all"`
	// Extra preserves any additional custom field groups.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown groups and
// accepting null or empty PHP arrays [].
func (f *EntityFields) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("[]")) {
		return nil
	}
	type alias EntityFields
	return unmarshalWithExtra(trimmed, (*alias)(f), &f.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving any unknown groups in
// [EntityFields.Extra] without overwriting known fields.
func (f EntityFields) MarshalJSON() ([]byte, error) {
	type alias EntityFields
	return marshalWithExtra(alias(f), f.Extra)
}

// Value returns the raw JSON value for alias from [EntityFields.All], or falls
// back to checking the Core group.
func (f EntityFields) Value(alias string) (json.RawMessage, bool) {
	if v, ok := f.All[alias]; ok {
		return v, true
	}
	if fv, ok := f.Core[alias]; ok && len(fv.Value) > 0 {
		return fv.Value, true
	}
	return nil, false
}

// String returns the string value for alias if present and encoded as a JSON
// string, or the empty string otherwise.
func (f EntityFields) String(alias string) string {
	raw, ok := f.Value(alias)
	if !ok {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return s
}

// UserSummary represents an embedded Mautic user reference (such as a contact
// or company owner).
type UserSummary struct {
	// ID is the user identifier.
	ID FlexInt `json:"id"`
	// Username is the login username.
	Username string `json:"username"`
	// FirstName is the user's first name.
	FirstName string `json:"firstName"`
	// LastName is the user's last name.
	LastName string `json:"lastName"`
	// Email is the user's email address.
	Email string `json:"email"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (u *UserSummary) UnmarshalJSON(data []byte) error {
	type alias UserSummary
	return unmarshalWithExtra(data, (*alias)(u), &u.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [UserSummary.Extra].
func (u UserSummary) MarshalJSON() ([]byte, error) {
	type alias UserSummary
	return marshalWithExtra(alias(u), u.Extra)
}

// CategorySummary represents an embedded Mautic category reference on an entity.
type CategorySummary struct {
	// ID is the category identifier.
	ID FlexInt `json:"id"`
	// Title is the category title.
	Title string `json:"title"`
	// Alias is the category alias.
	Alias string `json:"alias"`
	// Color is the hex color code.
	Color string `json:"color"`
	// Bundle is the Mautic bundle name.
	Bundle string `json:"bundle"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (c *CategorySummary) UnmarshalJSON(data []byte) error {
	type alias CategorySummary
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [CategorySummary.Extra].
func (c CategorySummary) MarshalJSON() ([]byte, error) {
	type alias CategorySummary
	return marshalWithExtra(alias(c), c.Extra)
}

// StageSummary represents an embedded Mautic lifecycle stage reference.
type StageSummary struct {
	// ID is the stage identifier.
	ID FlexInt `json:"id"`
	// Name is the stage name.
	Name string `json:"name"`
	// Weight is the numeric priority weight.
	Weight FlexInt `json:"weight"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (s *StageSummary) UnmarshalJSON(data []byte) error {
	type alias StageSummary
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [StageSummary.Extra].
func (s StageSummary) MarshalJSON() ([]byte, error) {
	type alias StageSummary
	return marshalWithExtra(alias(s), s.Extra)
}

// ContactSummary represents an embedded Mautic contact reference (for example,
// on notes or form submissions).
type ContactSummary struct {
	// ID is the contact identifier.
	ID FlexInt `json:"id"`
	// FirstName is the contact's first name.
	FirstName string `json:"firstName"`
	// LastName is the contact's last name.
	LastName string `json:"lastName"`
	// Email is the contact's email address.
	Email string `json:"email"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (c *ContactSummary) UnmarshalJSON(data []byte) error {
	type alias ContactSummary
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [ContactSummary.Extra].
func (c ContactSummary) MarshalJSON() ([]byte, error) {
	type alias ContactSummary
	return marshalWithExtra(alias(c), c.Extra)
}

// FormSummary represents an embedded Mautic form reference on campaigns and
// form submissions.
type FormSummary struct {
	// ID is the form identifier.
	ID FlexInt `json:"id"`
	// Name is the form name.
	Name string `json:"name"`
	// Alias is the form alias.
	Alias string `json:"alias"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (f *FormSummary) UnmarshalJSON(data []byte) error {
	type alias FormSummary
	return unmarshalWithExtra(data, (*alias)(f), &f.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [FormSummary.Extra].
func (f FormSummary) MarshalJSON() ([]byte, error) {
	type alias FormSummary
	return marshalWithExtra(alias(f), f.Extra)
}

// SegmentSummary represents an embedded Mautic segment (list) reference on
// campaigns and emails.
type SegmentSummary struct {
	// ID is the segment identifier.
	ID FlexInt `json:"id"`
	// Name is the segment name.
	Name string `json:"name"`
	// Alias is the segment alias.
	Alias string `json:"alias"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (s *SegmentSummary) UnmarshalJSON(data []byte) error {
	type alias SegmentSummary
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [SegmentSummary.Extra].
func (s SegmentSummary) MarshalJSON() ([]byte, error) {
	type alias SegmentSummary
	return marshalWithExtra(alias(s), s.Extra)
}

// PointGroupSummary represents an embedded Mautic point group reference.
type PointGroupSummary struct {
	// ID is the point group identifier.
	ID FlexInt `json:"id"`
	// Name is the point group name.
	Name string `json:"name"`
	// Description is the point group description.
	Description string `json:"description"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (g *PointGroupSummary) UnmarshalJSON(data []byte) error {
	type alias PointGroupSummary
	return unmarshalWithExtra(data, (*alias)(g), &g.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [PointGroupSummary.Extra].
func (g PointGroupSummary) MarshalJSON() ([]byte, error) {
	type alias PointGroupSummary
	return marshalWithExtra(alias(g), g.Extra)
}

// IPAddress represents a tracked IP address record returned on contacts and
// form submissions.
type IPAddress struct {
	// ID is the IP address record identifier.
	ID FlexInt `json:"id"`
	// IPAddress is the IPv4 or IPv6 address string.
	IPAddress string `json:"ipAddress"`
	// IPDetails holds optional geolocation or ISP lookup data returned by Mautic.
	IPDetails json.RawMessage `json:"ipDetails"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (ip *IPAddress) UnmarshalJSON(data []byte) error {
	type alias IPAddress
	return unmarshalWithExtra(data, (*alias)(ip), &ip.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [IPAddress.Extra].
func (ip IPAddress) MarshalJSON() ([]byte, error) {
	type alias IPAddress
	return marshalWithExtra(alias(ip), ip.Extra)
}

// UserPasswordInput holds a password and confirmation pair for creating or
// updating a Mautic [User]. Values are wrapped in [Secret] so they never leak
// in logs or formatted output, and are revealed only when marshaled for the
// outgoing API request.
type UserPasswordInput struct {
	// Password is the new password wrapped in [Secret].
	Password Secret `json:"password"`
	// Confirm is the password confirmation wrapped in [Secret].
	Confirm Secret `json:"confirm"`
}

// MarshalJSON implements [json.Marshaler], encoding the revealed password pair
// for Mautic's plainPassword payload.
func (p UserPasswordInput) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Password string `json:"password"`
		Confirm  string `json:"confirm"`
	}{
		Password: p.Password.Reveal(),
		Confirm:  p.Confirm.Reveal(),
	})
}

// FlexValue represents a Mautic JSON value whose wire type varies depending on
// field or filter configuration (string, number, boolean, string list, or null).
type FlexValue struct {
	// Raw holds the preserved JSON bytes of the value, or nil when null/unset.
	Raw json.RawMessage
}

// FlexString returns a [FlexValue] encoding s as a JSON string.
func FlexString(s string) *FlexValue {
	b, _ := json.Marshal(s)
	return &FlexValue{Raw: b}
}

// FlexNumber returns a [FlexValue] encoding n as a JSON integer.
func FlexNumber(n int64) *FlexValue {
	b, _ := json.Marshal(n)
	return &FlexValue{Raw: b}
}

// FlexBool returns a [FlexValue] encoding b as a JSON boolean.
func FlexBool(b bool) *FlexValue {
	raw, _ := json.Marshal(b)
	return &FlexValue{Raw: raw}
}

// FlexStrings returns a [FlexValue] encoding values as a JSON string array.
func FlexStrings(values []string) *FlexValue {
	b, _ := json.Marshal(values)
	return &FlexValue{Raw: b}
}

// UnmarshalJSON implements [json.Unmarshaler], accepting any JSON value or null.
func (v *FlexValue) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		v.Raw = nil
		return nil
	}
	cp := make([]byte, len(trimmed))
	copy(cp, trimmed)
	v.Raw = cp
	return nil
}

// MarshalJSON implements [json.Marshaler], emitting null when unset.
func (v FlexValue) MarshalJSON() ([]byte, error) {
	if len(v.Raw) == 0 {
		return []byte("null"), nil
	}
	return v.Raw, nil
}

// String decodes v as a string if it holds a JSON string.
func (v FlexValue) String() (string, bool) {
	var s string
	if len(v.Raw) == 0 || json.Unmarshal(v.Raw, &s) != nil {
		return "", false
	}
	return s, true
}

// Int decodes v as an int64 if it holds a JSON integer or numeric string.
func (v FlexValue) Int() (int64, bool) {
	if len(v.Raw) == 0 {
		return 0, false
	}
	var n int64
	if json.Unmarshal(v.Raw, &n) == nil {
		return n, true
	}
	var s string
	if json.Unmarshal(v.Raw, &s) == nil {
		if parsed, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64); err == nil {
			return parsed, true
		}
	}
	return 0, false
}

// Bool decodes v as a boolean if it holds a JSON boolean.
func (v FlexValue) Bool() (bool, bool) {
	var b bool
	if len(v.Raw) == 0 || json.Unmarshal(v.Raw, &b) != nil {
		return false, false
	}
	return b, true
}

// Strings decodes v as a string slice if it holds a JSON array of strings.
func (v FlexValue) Strings() ([]string, bool) {
	var list []string
	if len(v.Raw) == 0 || json.Unmarshal(v.Raw, &list) != nil {
		return nil, false
	}
	return list, true
}

// FilterRule models a Mautic segment or dynamic content filter rule.
// Reference: https://github.com/mautic/mautic/blob/7.3.0/app/bundles/LeadBundle/Entity/LeadList.php
type FilterRule struct {
	// Glue combines this rule with the previous one ("and" or "or").
	Glue string `json:"glue,omitempty"`
	// Field is the target contact or company field alias.
	Field string `json:"field,omitempty"`
	// Object is the target entity ("lead" or "company").
	Object string `json:"object,omitempty"`
	// Type is the field data type (e.g. "text", "email", "select", "boolean").
	Type string `json:"type,omitempty"`
	// Operator is the comparison operator (e.g. "=", "!=", "like", "in", "empty").
	Operator string `json:"operator,omitempty"`
	// Filter holds the comparison value, which varies by field type (string, number, list).
	Filter *FlexValue `json:"filter,omitempty"`
	// Display holds an optional human-readable label for the filter value.
	Display string `json:"display,omitempty"`
	// Properties holds filter-type-specific options whose schema varies per
	// Mautic filter type (see Mautic 7.3.0 LeadBundle Segment/Query/Filter).
	Properties json.RawMessage `json:"properties,omitempty"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (f *FilterRule) UnmarshalJSON(data []byte) error {
	type alias FilterRule
	return unmarshalWithExtra(data, (*alias)(f), &f.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [FilterRule.Extra]
// without overwriting known fields.
func (f FilterRule) MarshalJSON() ([]byte, error) {
	type alias FilterRule
	return marshalWithExtra(alias(f), f.Extra)
}

// ReportFilter models a filter rule on a Mautic [Report].
// Reference: https://github.com/mautic/mautic/blob/7.3.0/app/bundles/ReportBundle/Entity/Report.php
type ReportFilter struct {
	// Column is the database column key being filtered.
	Column string `json:"column,omitempty"`
	// Glue combines this filter with the previous one ("and" or "or").
	Glue string `json:"glue,omitempty"`
	// Condition is the comparison operator ("eq", "neq", "gt", "lt", "like", etc.).
	Condition string `json:"condition,omitempty"`
	// Value holds the comparison value (string, number, boolean, or list).
	Value *FlexValue `json:"value,omitempty"`
	// Dynamic indicates whether the filter value can be overridden at query time.
	Dynamic *bool `json:"dynamic,omitempty"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (f *ReportFilter) UnmarshalJSON(data []byte) error {
	type alias ReportFilter
	return unmarshalWithExtra(data, (*alias)(f), &f.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [ReportFilter.Extra]
// without overwriting known fields.
func (f ReportFilter) MarshalJSON() ([]byte, error) {
	type alias ReportFilter
	return marshalWithExtra(alias(f), f.Extra)
}

// FormField models a field definition inside a Mautic [Form].
// Reference: https://github.com/mautic/mautic/blob/7.3.0/app/bundles/FormBundle/Entity/Field.php
type FormField struct {
	// ID is the field identifier.
	ID FlexInt `json:"id,omitempty"`
	// Label is the visible field label.
	Label string `json:"label,omitempty"`
	// ShowLabel controls whether the label is rendered on the form.
	ShowLabel *bool `json:"showLabel,omitempty"`
	// Alias is the unique field alias within the form.
	Alias string `json:"alias,omitempty"`
	// Type is the form field type (text, email, select, checkboxgrp, button, etc.).
	Type string `json:"type,omitempty"`
	// DefaultValue is the default field value.
	DefaultValue string `json:"defaultValue,omitempty"`
	// IsRequired indicates whether submission requires a value.
	IsRequired *bool `json:"isRequired,omitempty"`
	// ValidationMessage is the custom validation error message.
	ValidationMessage string `json:"validationMessage,omitempty"`
	// HelpMessage is the optional helper text shown under the field.
	HelpMessage string `json:"helpMessage,omitempty"`
	// Order is the field display order.
	Order FlexInt `json:"order,omitempty"`
	// SaveResult controls whether submitted values are stored.
	SaveResult *bool `json:"saveResult,omitempty"`
	// IsAutoFill controls whether known contact values auto-fill the field.
	IsAutoFill *bool `json:"isAutoFill,omitempty"`
	// MappedObject is the target entity ("contact" or "company") for field mapping.
	MappedObject string `json:"mappedObject,omitempty"`
	// MappedField is the target contact or company field alias.
	MappedField string `json:"mappedField,omitempty"`
	// Properties holds field-type-specific options whose schema varies by field
	// type (see Mautic 7.3.0 FormBundle/Form/Type).
	Properties json.RawMessage `json:"properties,omitempty"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (f *FormField) UnmarshalJSON(data []byte) error {
	type alias FormField
	return unmarshalWithExtra(data, (*alias)(f), &f.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [FormField.Extra]
// without overwriting known fields.
func (f FormField) MarshalJSON() ([]byte, error) {
	type alias FormField
	return marshalWithExtra(alias(f), f.Extra)
}

// FormAction models a submit action attached to a Mautic [Form].
// Reference: https://github.com/mautic/mautic/blob/7.3.0/app/bundles/FormBundle/Entity/Action.php
type FormAction struct {
	// ID is the action identifier.
	ID FlexInt `json:"id,omitempty"`
	// Name is the action display name.
	Name string `json:"name,omitempty"`
	// Description is the action description.
	Description string `json:"description,omitempty"`
	// Type is the Mautic form action type key (e.g. "email.send.lead").
	Type string `json:"type,omitempty"`
	// Order is the execution order.
	Order FlexInt `json:"order,omitempty"`
	// Properties holds action-type-specific configuration whose schema varies
	// per action plugin (see Mautic 7.3.0 FormBundle/Entity/Action.php).
	Properties json.RawMessage `json:"properties,omitempty"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (a *FormAction) UnmarshalJSON(data []byte) error {
	type alias FormAction
	return unmarshalWithExtra(data, (*alias)(a), &a.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [FormAction.Extra]
// without overwriting known fields.
func (a FormAction) MarshalJSON() ([]byte, error) {
	type alias FormAction
	return marshalWithExtra(alias(a), a.Extra)
}

// FormSubmissionResults maps submitted form field aliases to their [FlexValue]
// values, tolerating null and empty PHP arrays ([]).
type FormSubmissionResults map[string]FlexValue

// UnmarshalJSON implements [json.Unmarshaler], accepting JSON objects, null, and [].
func (r *FormSubmissionResults) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("[]")) {
		*r = nil
		return nil
	}
	var m map[string]FlexValue
	if err := json.Unmarshal(trimmed, &m); err != nil {
		return err
	}
	*r = m
	return nil
}

// FormRefInput references an existing form by ID in campaign payloads.
type FormRefInput struct {
	// ID is the form identifier.
	ID int `json:"id"`
}

// SegmentRefInput references an existing segment (list) by ID in campaign payloads.
type SegmentRefInput struct {
	// ID is the segment identifier.
	ID int `json:"id"`
}

// PointTriggerEvent models an event attached to a Mautic [PointTrigger].
// Reference: https://github.com/mautic/mautic/blob/7.3.0/app/bundles/PointBundle/Entity/TriggerEvent.php
type PointTriggerEvent struct {
	// ID is the trigger event identifier.
	ID FlexInt `json:"id,omitempty"`
	// Name is the trigger event name.
	Name string `json:"name,omitempty"`
	// Description is the trigger event description.
	Description string `json:"description,omitempty"`
	// Type is the Mautic trigger event type key (e.g. "email.send").
	Type string `json:"type,omitempty"`
	// Order is the execution order.
	Order FlexInt `json:"order,omitempty"`
	// Properties holds event-type-specific configuration whose schema varies per
	// trigger event type (see Mautic 7.3.0 PointBundle/Entity/TriggerEvent.php).
	Properties json.RawMessage `json:"properties,omitempty"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (e *PointTriggerEvent) UnmarshalJSON(data []byte) error {
	type alias PointTriggerEvent
	return unmarshalWithExtra(data, (*alias)(e), &e.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [PointTriggerEvent.Extra]
// without overwriting known fields.
func (e PointTriggerEvent) MarshalJSON() ([]byte, error) {
	type alias PointTriggerEvent
	return marshalWithExtra(alias(e), e.Extra)
}

// MarketingMessageChannel models a channel binding on a Mautic [MarketingMessage].
// Reference: https://github.com/mautic/mautic/blob/7.3.0/app/bundles/ChannelBundle/Entity/Channel.php
type MarketingMessageChannel struct {
	// ID is the channel binding identifier.
	ID FlexInt `json:"id,omitempty"`
	// Channel is the channel name (e.g. "email", "sms", "notification").
	Channel string `json:"channel,omitempty"`
	// ChannelID is the ID of the bound channel entity (e.g. email ID or SMS ID).
	ChannelID FlexInt `json:"channelId,omitempty"`
	// IsEnabled indicates whether this channel is active on the marketing message.
	IsEnabled *bool `json:"isEnabled,omitempty"`
	// Properties holds channel-specific configuration whose schema varies per
	// channel plugin (see Mautic 7.3.0 ChannelBundle/Entity/Channel.php).
	Properties json.RawMessage `json:"properties,omitempty"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (c *MarketingMessageChannel) UnmarshalJSON(data []byte) error {
	type alias MarketingMessageChannel
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving
// [MarketingMessageChannel.Extra] without overwriting known fields.
func (c MarketingMessageChannel) MarshalJSON() ([]byte, error) {
	type alias MarketingMessageChannel
	return marshalWithExtra(alias(c), c.Extra)
}
