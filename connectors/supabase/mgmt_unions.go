package supabase

import (
	"bytes"
	"encoding/json"
)

// AnalyticsErrorEntry describes a single sub-error inside [AnalyticsError].
type AnalyticsErrorEntry struct {
	// Domain is the error domain reported by the analytics backend.
	Domain string `json:"domain,omitempty"`
	// Location identifies the field or parameter where the error occurred.
	Location string `json:"location,omitempty"`
	// LocationType describes the kind of location (for example, "parameter").
	LocationType string `json:"locationType,omitempty"`
	// Message is the human-readable error message.
	Message string `json:"message,omitempty"`
	// Reason is the machine-readable error reason.
	Reason string `json:"reason,omitempty"`
}

// AnalyticsError represents the polymorphic "error" field returned by Supabase
// Analytics endpoints, which can arrive as JSON null, a plain string, or a
// structured object containing code, message, status, and errors.
type AnalyticsError struct {
	// Text is populated when the API returns a plain string error.
	Text string `json:"-"`
	// Code is the numeric status or error code when the API returns an object.
	Code float64 `json:"code,omitempty"`
	// Message is the summary error message when the API returns an object.
	Message string `json:"message,omitempty"`
	// Status is the backend error status string when the API returns an object.
	Status string `json:"status,omitempty"`
	// Errors lists individual backend error entries when the API returns an object.
	Errors []AnalyticsErrorEntry `json:"errors,omitempty"`
	// Raw preserves the original JSON value.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes null, a JSON string, or a structured error object.
func (e *AnalyticsError) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*e = AnalyticsError{}
		return nil
	}
	rawCopy := append([]byte(nil), trimmed...)
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*e = AnalyticsError{Text: s, Raw: rawCopy}
		return nil
	}
	type alias AnalyticsError
	var a alias
	if err := json.Unmarshal(trimmed, &a); err != nil {
		return err
	}
	*e = AnalyticsError(a)
	e.Raw = rawCopy
	return nil
}

// MarshalJSON encodes e back to its JSON string, object, or null representation.
func (e AnalyticsError) MarshalJSON() ([]byte, error) {
	if e.Text != "" {
		return json.Marshal(e.Text)
	}
	if e.Code != 0 || e.Message != "" || e.Status != "" || len(e.Errors) > 0 {
		type alias AnalyticsError
		return json.Marshal(alias(e))
	}
	if len(e.Raw) > 0 {
		return e.Raw, nil
	}
	return []byte("null"), nil
}

// JitAccessConfigResponse represents the response from GET and PUT
// /v1/projects/{ref}/jit-access.
type JitAccessConfigResponse struct {
	// State is the JIT access state ("enabled", "disabled", or "unavailable").
	State string `json:"state,omitempty"`
	// AppliedSuccessfully reports whether the JIT configuration was applied.
	AppliedSuccessfully *bool `json:"appliedSuccessfully,omitempty"`
	// UnavailableReason explains why JIT access is unavailable when State is "unavailable".
	UnavailableReason string `json:"unavailableReason,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes JitAccessConfigResponse while preserving unknown fields in Extra.
func (x *JitAccessConfigResponse) UnmarshalJSON(data []byte) error {
	type alias JitAccessConfigResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = JitAccessConfigResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes JitAccessConfigResponse merged with any unknown fields in Extra.
func (x JitAccessConfigResponse) MarshalJSON() ([]byte, error) {
	type alias JitAccessConfigResponse
	return marshalWithExtra(alias(x), x.Extra)
}
