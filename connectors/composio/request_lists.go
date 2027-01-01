package composio

import "encoding/json"

// MarshalJSON encodes RevokeAPIKeyRequest ensuring required APIKeys never
// serializes as JSON null without mutating the caller's value.
func (v RevokeAPIKeyRequest) MarshalJSON() ([]byte, error) {
	type alias RevokeAPIKeyRequest
	out := alias(v)
	if out.APIKeys == nil {
		out.APIKeys = []string{}
	}
	return json.Marshal(out)
}

// MarshalJSON encodes CustomToolkitCreateRequest ensuring required AuthSchemes
// never serializes as JSON null without mutating the caller's value.
func (v CustomToolkitCreateRequest) MarshalJSON() ([]byte, error) {
	type alias CustomToolkitCreateRequest
	out := alias(v)
	if out.AuthSchemes == nil {
		out.AuthSchemes = []CustomToolkitCreateRequestAuthSchemesItem{}
	}
	return json.Marshal(out)
}

// MarshalJSON encodes MCPServerCreateRequest ensuring required AuthConfigIDs
// never serializes as JSON null without mutating the caller's value.
func (v MCPServerCreateRequest) MarshalJSON() ([]byte, error) {
	type alias MCPServerCreateRequest
	out := alias(v)
	if out.AuthConfigIDs == nil {
		out.AuthConfigIDs = []string{}
	}
	return json.Marshal(out)
}

// MarshalJSON encodes ProjectKeyUpdateRequestPolicy. When Mode is "full" and
// Permissions is nil, "permissions" is omitted; otherwise Permissions is
// preserved as provided (including an explicit empty slice []).
func (v ProjectKeyUpdateRequestPolicy) MarshalJSON() ([]byte, error) {
	if v.Mode == "full" && v.Permissions == nil {
		return json.Marshal(struct {
			Mode string `json:"mode"`
		}{Mode: v.Mode})
	}
	type alias ProjectKeyUpdateRequestPolicy
	return json.Marshal(alias(v))
}

// MarshalJSON encodes RouterSessionCreateRequestToolkitsItem ensuring required
// Tools never serializes as JSON null without mutating the caller's value.
func (v RouterSessionCreateRequestToolkitsItem) MarshalJSON() ([]byte, error) {
	type alias RouterSessionCreateRequestToolkitsItem
	out := alias(v)
	if out.Tools == nil {
		out.Tools = []RouterSessionCreateRequestToolsItem{}
	}
	return json.Marshal(out)
}

// MarshalJSON encodes RouterSearchRequest ensuring required Queries never
// serializes as JSON null without mutating the caller's value.
func (v RouterSearchRequest) MarshalJSON() ([]byte, error) {
	type alias RouterSearchRequest
	out := alias(v)
	if out.Queries == nil {
		out.Queries = []RouterSearchRequestQueriesItem{}
	}
	return json.Marshal(out)
}

// MarshalJSON encodes ScopeCoverageRequest ensuring required Scopes never
// serializes as JSON null without mutating the caller's value.
func (v ScopeCoverageRequest) MarshalJSON() ([]byte, error) {
	type alias ScopeCoverageRequest
	out := alias(v)
	if out.Scopes == nil {
		out.Scopes = []string{}
	}
	return json.Marshal(out)
}

// MarshalJSON encodes RecommendScopesRequest ensuring required Tools never
// serializes as JSON null without mutating the caller's value.
func (v RecommendScopesRequest) MarshalJSON() ([]byte, error) {
	type alias RecommendScopesRequest
	out := alias(v)
	if out.Tools == nil {
		out.Tools = []string{}
	}
	return json.Marshal(out)
}

// MarshalJSON encodes ToolScopesRequest ensuring required Tools never
// serializes as JSON null without mutating the caller's value.
func (v ToolScopesRequest) MarshalJSON() ([]byte, error) {
	type alias ToolScopesRequest
	out := alias(v)
	if out.Tools == nil {
		out.Tools = []string{}
	}
	return json.Marshal(out)
}

// MarshalJSON encodes WebhookSubCreateRequest ensuring required EnabledEvents
// never serializes as JSON null without mutating the caller's value.
func (v WebhookSubCreateRequest) MarshalJSON() ([]byte, error) {
	type alias WebhookSubCreateRequest
	out := alias(v)
	if out.EnabledEvents == nil {
		out.EnabledEvents = []string{}
	}
	return json.Marshal(out)
}
