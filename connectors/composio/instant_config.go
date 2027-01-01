package composio

import (
	"bytes"
	"encoding/json"
)

// InstantPrice holds the USD pricing metadata for an instant-capable tool.
type InstantPrice struct {
	// Amount is the decimal price string.
	Amount string `json:"amount,omitzero"`
	// Currency is the currency code (for example, "USD").
	Currency string `json:"currency,omitzero"`
	// Description explains the pricing tier or calculation.
	Description string `json:"description,omitzero"`
	// Discount holds any discount amount or descriptor applied to the price.
	Discount string `json:"discount,omitzero"`
}

// InstantToolkitFilter configures toolkit allowlist or denylist rules inside
// [InstantConfig].
type InstantToolkitFilter struct {
	// Enable lists the only toolkits allowed for instant usage (request shape).
	Enable []string `json:"enable,omitzero"`
	// Disable lists toolkits excluded from instant usage (request shape).
	Disable []string `json:"disable,omitzero"`
	// Enabled lists the enabled toolkits returned in session config responses.
	Enabled []string `json:"enabled,omitzero"`
	// Disabled lists the disabled toolkits returned in session config responses.
	Disabled []string `json:"disabled,omitzero"`
}

// InstantConfig controls Composio Instant usage on a Tool Router session.
// In the API JSON schema it accepts either a boolean (for example, false to
// disable instant usage) or a configuration object with fine-grained rules.
type InstantConfig struct {
	// Enabled, when non-nil, encodes InstantConfig as a JSON boolean.
	Enabled *bool `json:"-"`
	// ReturnInstantCharge reports whether instant charge details are returned on
	// tool execution responses.
	ReturnInstantCharge *bool `json:"return_instant_charge,omitzero"`
	// ReturnPricesInSearch reports whether tool search responses include instant
	// pricing metadata.
	ReturnPricesInSearch *bool `json:"return_prices_in_search,omitzero"`
	// Toolkits restricts instant usage to specific toolkit allow/deny rules.
	Toolkits *InstantToolkitFilter `json:"toolkits,omitzero"`
	// Tools restricts instant usage to specific per-toolkit tool rules.
	Tools map[string]InstantToolkitFilter `json:"tools,omitzero"`
	// Supported reports whether a tool supports instant accounts.
	Supported *bool `json:"supported,omitzero"`
	// Price holds the instant pricing metadata when supported.
	Price *InstantPrice `json:"price,omitzero"`
	// Extra preserves unknown fields when decoded from a JSON object.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a JSON boolean, object, or null into c.
func (c *InstantConfig) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var b bool
	if err := json.Unmarshal(trimmed, &b); err == nil {
		c.Enabled = &b
		return nil
	}
	type alias InstantConfig
	return unmarshalWithExtra(trimmed, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes c as a JSON boolean when Enabled is non-nil, or as a
// JSON object otherwise.
func (c InstantConfig) MarshalJSON() ([]byte, error) {
	if c.Enabled != nil {
		return json.Marshal(*c.Enabled)
	}
	type alias InstantConfig
	return marshalWithExtra(alias(c), c.Extra)
}

// TagsFilter configures session-wide tool tag filters. It decodes and encodes
// either a flat array of enabled tags or an object with enable, disable, and
// require_approval lists.
type TagsFilter struct {
	// List, when non-empty and all object fields are empty, marshals as a flat
	// JSON array of tag names.
	List []string `json:"-"`
	// Enable requires matched tools to carry at least one listed tag (request shape).
	Enable []string `json:"enable,omitzero"`
	// Disable excludes tools carrying any listed tag (request shape).
	Disable []string `json:"disable,omitzero"`
	// Enabled lists enabled tags returned in session config responses.
	Enabled []string `json:"enabled,omitzero"`
	// Disabled lists disabled tags returned in session config responses.
	Disabled []string `json:"disabled,omitzero"`
	// RequireApproval pauses tool calls carrying any listed tag until approved.
	RequireApproval []string `json:"require_approval,omitzero"`
}

// UnmarshalJSON decodes a JSON array, object, or null into f.
func (f *TagsFilter) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var list []string
	if err := json.Unmarshal(trimmed, &list); err == nil {
		f.List = list
		return nil
	}
	type alias TagsFilter
	var decoded alias
	if err := json.Unmarshal(trimmed, &decoded); err != nil {
		return err
	}
	*f = TagsFilter(decoded)
	return nil
}

// MarshalJSON encodes f as a JSON array when List is set and object lists are
// empty, or as a JSON object otherwise.
func (f TagsFilter) MarshalJSON() ([]byte, error) {
	if len(f.List) > 0 && len(f.Enable) == 0 && len(f.Disable) == 0 && len(f.RequireApproval) == 0 {
		return json.Marshal(f.List)
	}
	type alias TagsFilter
	return json.Marshal(alias(f))
}

// HookAppliesTo defines which tools a Tool Router session hook targets: either
// the literal string "all" or an object listing specific toolkit slugs.
type HookAppliesTo struct {
	// All, when true, encodes as the JSON string "all".
	All bool `json:"-"`
	// Toolkits restricts the hook to the listed toolkit slugs.
	Toolkits []string `json:"toolkits,omitzero"`
}

// UnmarshalJSON decodes "all", an object with toolkits, or null into h.
func (h *HookAppliesTo) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		h.All = s == "all"
		return nil
	}
	type alias HookAppliesTo
	var decoded alias
	if err := json.Unmarshal(trimmed, &decoded); err != nil {
		return err
	}
	*h = HookAppliesTo(decoded)
	return nil
}

// MarshalJSON encodes h as "all" when All is true, or as an object otherwise.
func (h HookAppliesTo) MarshalJSON() ([]byte, error) {
	if h.All {
		return json.Marshal("all")
	}
	type alias HookAppliesTo
	return json.Marshal(alias(h))
}

// ScopeRequirementItem represents one entry in a tool's scope_requirements
// all_of list: either a single OAuth scope string or an object requiring any_of
// several alternative scope expressions.
type ScopeRequirementItem struct {
	// Scope holds a single required OAuth scope string.
	Scope string `json:"-"`
	// AnyOf holds alternative scope requirements when any listed option suffices.
	AnyOf []ScopeRequirementItem `json:"any_of,omitzero"`
	// AllOf holds conjunctive nested scope requirements.
	AllOf []ScopeRequirementItem `json:"all_of,omitzero"`
	// Source identifies the provenance of this scope requirement.
	Source string `json:"source,omitzero"`
	// When describes the condition under which this scope requirement applies.
	When string `json:"when,omitzero"`
}

// UnmarshalJSON decodes a scope string, an object with any_of, or null into s.
func (s *ScopeRequirementItem) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var str string
	if err := json.Unmarshal(trimmed, &str); err == nil {
		s.Scope = str
		return nil
	}
	type alias ScopeRequirementItem
	var decoded alias
	if err := json.Unmarshal(trimmed, &decoded); err != nil {
		return err
	}
	*s = ScopeRequirementItem(decoded)
	return nil
}

// MarshalJSON encodes s as a JSON string when Scope is non-empty, or as an
// object otherwise.
func (s ScopeRequirementItem) MarshalJSON() ([]byte, error) {
	if s.Scope != "" {
		return json.Marshal(s.Scope)
	}
	type alias ScopeRequirementItem
	return json.Marshal(alias(s))
}
