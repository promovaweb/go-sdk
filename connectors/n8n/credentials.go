package n8n

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"net/http"
	"time"
)

// CredentialsService provides operations on n8n credentials, credential
// schemas, connectivity tests, transfers, and dependencies.
type CredentialsService struct {
	// client is the owning SDK client.
	client *Client
}

// Credential represents credential metadata returned by the n8n Public API.
// The API never returns raw secret values in credential responses.
type Credential struct {
	// ID is the unique credential identifier.
	ID string `json:"id"`
	// Name is the credential display name.
	Name string `json:"name"`
	// Type is the n8n credential type name (for example, "httpHeaderAuth").
	Type string `json:"type"`
	// Description is the optional credential description.
	Description string `json:"description,omitempty"`
	// IsGlobal reports whether the credential is shared globally across projects.
	IsGlobal bool `json:"isGlobal,omitempty"`
	// IsManaged reports whether the credential is managed externally.
	IsManaged bool `json:"isManaged,omitempty"`
	// IsResolvable reports whether the credential uses dynamic resolution.
	IsResolvable bool `json:"isResolvable,omitempty"`
	// ResolvableAllowFallback reports whether fallback is allowed when resolving.
	ResolvableAllowFallback bool `json:"resolvableAllowFallback,omitempty"`
	// ResolverID is the dynamic credential resolver identifier, if any.
	ResolverID string `json:"resolverId,omitempty"`
	// UsageScope is the credential scope ("project" or "instance").
	UsageScope string `json:"usageScope,omitempty"`
	// Shared holds project sharing bindings when returned by list endpoints.
	Shared []SharedCredential `json:"shared,omitempty"`
	// CreatedAt is the timestamp when the credential was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the credential was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [Credential] while preserving unknown fields in Extra.
func (c *Credential) UnmarshalJSON(data []byte) error {
	type alias Credential
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes a [Credential] including any unknown fields in Extra.
func (c Credential) MarshalJSON() ([]byte, error) {
	type alias Credential
	return marshalWithExtra(alias(c), c.Extra)
}

// credentialRedacted is the placeholder emitted whenever [CredentialData] is
// formatted, logged, or marshaled directly as JSON.
const credentialRedacted = "[REDACTED]"

// CredentialData holds arbitrary key-value fields for an n8n credential.
// Values may be [Secret], string, numbers (int, float64, [json.Number]),
// booleans, slices, or nested maps/objects. All string and [Secret] values are
// redacted in logs, formatted output, JSON marshaling, and API error
// responses, while being revealed strictly when encoding an outgoing HTTPS
// request body.
type CredentialData map[string]any

// String returns "[REDACTED]" so printing a [CredentialData] map never leaks
// sensitive values.
func (d CredentialData) String() string {
	return credentialRedacted
}

// GoString returns "[REDACTED]" for %#v formatting.
func (d CredentialData) GoString() string {
	return credentialRedacted
}

// Format writes "[REDACTED]" for all fmt verbs (%v, %+v, %#v, %s, %q).
func (d CredentialData) Format(f fmt.State, _ rune) {
	_, _ = io.WriteString(f, credentialRedacted)
}

// LogValue returns a redacted [slog.Value] so structured logs never record
// credential values.
func (d CredentialData) LogValue() slog.Value {
	return slog.StringValue(credentialRedacted)
}

// MarshalJSON encodes d with every string and [Secret] value replaced by
// "[REDACTED]" so accidental json.Marshal calls never leak credential secrets.
func (d CredentialData) MarshalJSON() ([]byte, error) {
	if d == nil {
		return []byte("null"), nil
	}
	return json.Marshal(redactCredentialMap(d))
}

// redactCredentialMap returns a shallowly sanitized copy of m where all
// string and [Secret] values (recursively) are replaced by "[REDACTED]".
func redactCredentialMap(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = redactCredentialValue(v)
	}
	return out
}

// redactCredentialValue replaces string and [Secret] values (recursively inside
// maps and slices) with "[REDACTED]" while preserving non-string types such as
// numbers and booleans.
func redactCredentialValue(v any) any {
	switch tv := v.(type) {
	case string, Secret, *Secret:
		return credentialRedacted
	case CredentialData:
		return redactCredentialMap(tv)
	case map[string]any:
		return redactCredentialMap(tv)
	case []any:
		out := make([]any, len(tv))
		for i, item := range tv {
			out[i] = redactCredentialValue(item)
		}
		return out
	default:
		return v
	}
}

// CredentialCreate holds parameters for [CredentialsService.Create].
// Values in Data accept [Secret], string, numbers, booleans, slices, and nested
// objects; all string and [Secret] values are redacted in logs, errors, and
// direct serialization.
type CredentialCreate struct {
	// ID is an optional client-specified credential identifier.
	ID string `json:"id,omitempty"`
	// Name is the credential display name.
	Name string `json:"name"`
	// Type is the n8n credential type name.
	Type string `json:"type"`
	// Data holds the key-value fields required by the credential schema
	// (strings, [Secret] values, numbers, booleans, or nested objects).
	Data CredentialData `json:"data"`
	// Description is an optional description.
	Description Nullable[string] `json:"description,omitzero"`
	// ProjectID is the optional project identifier where the credential is created.
	ProjectID string `json:"projectId,omitempty"`
	// IsResolvable configures dynamic credential resolution when set.
	IsResolvable *bool `json:"isResolvable,omitempty"`
	// CreatedAt is read-only and omitted when creating a credential.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is read-only and omitted when creating a credential.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

// credentialCreatePayload holds only the writable fields accepted by
// POST /credentials (excluding readOnly createdAt and updatedAt).
type credentialCreatePayload struct {
	// ID is an optional client-specified credential identifier.
	ID string `json:"id,omitempty"`
	// Name is the credential display name.
	Name string `json:"name"`
	// Type is the n8n credential type name.
	Type string `json:"type"`
	// Data holds the key-value fields required by the credential schema.
	Data CredentialData `json:"data"`
	// Description is an optional description.
	Description Nullable[string] `json:"description,omitzero"`
	// ProjectID is the optional project identifier where the credential is created.
	ProjectID string `json:"projectId,omitempty"`
	// IsResolvable configures dynamic credential resolution when set.
	IsResolvable *bool `json:"isResolvable,omitempty"`
}

// CredentialUpdate holds parameters for [CredentialsService.Update].
// Values in Data accept [Secret], string, numbers, booleans, slices, and nested
// objects; all string and [Secret] values are redacted in logs, errors, and
// direct serialization.
type CredentialUpdate struct {
	// Name updates the credential display name.
	Name string `json:"name,omitempty"`
	// Type updates the credential type name.
	Type string `json:"type,omitempty"`
	// Data updates credential fields (strings, [Secret] values, numbers, booleans, or nested objects).
	Data CredentialData `json:"data,omitempty"`
	// Description updates or clears the credential description.
	Description Nullable[string] `json:"description,omitzero"`
	// IsGlobal updates whether the credential is shared globally.
	IsGlobal *bool `json:"isGlobal,omitempty"`
	// IsPartialData indicates that Data contains a partial update rather than
	// replacing all credential fields.
	IsPartialData *bool `json:"isPartialData,omitempty"`
	// IsResolvable updates dynamic credential resolution.
	IsResolvable *bool `json:"isResolvable,omitempty"`
}

// CredentialSchema describes the JSON Schema required to create a credential
// of a given type.
type CredentialSchema struct {
	// AdditionalProperties indicates whether unknown properties are allowed.
	AdditionalProperties bool `json:"additionalProperties"`
	// Type is the root JSON Schema type ("object").
	Type string `json:"type"`
	// Properties holds the JSON Schema definitions for each credential field.
	Properties json.RawMessage `json:"properties"`
	// Required lists the required credential field names.
	Required []string `json:"required"`
	// AllOf holds conditional schema rules, when present.
	AllOf []json.RawMessage `json:"allOf,omitempty"`
}

// CredentialTestResult is returned by [CredentialsService.Test].
type CredentialTestResult struct {
	// Status is the connectivity test outcome ("OK" or "Error").
	Status string `json:"status"`
	// Message describes the test outcome.
	Message string `json:"message"`
}

// List returns a single page of credentials (without secret data).
func (s *CredentialsService) List(ctx context.Context, opts ListOptions) (Page[Credential], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[Credential]{}, nil, err
	}
	var out Page[Credential]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"credentials"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// All returns an iterator over all credentials.
func (s *CredentialsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Credential, error] {
	return paginate(ctx, opts, func(ctx context.Context, lo ListOptions) (Page[Credential], error) {
		page, _, err := s.List(ctx, lo)
		return page, err
	})
}

// Create creates a new credential. String and [Secret] values in in.Data are
// transmitted over HTTPS and automatically redacted if echoed in an error
// response. Read-only CreatedAt and UpdatedAt fields are omitted. Pass
// [WithIdempotencyKey] to allow safe retries on transient failures.
func (s *CredentialsService) Create(ctx context.Context, in CredentialCreate, opts ...CallOption) (*Credential, *Response, error) {
	payload := credentialCreatePayload{
		ID:           in.ID,
		Name:         in.Name,
		Type:         in.Type,
		Data:         in.Data,
		Description:  in.Description,
		ProjectID:    in.ProjectID,
		IsResolvable: in.IsResolvable,
	}
	var out Credential
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"credentials"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Get retrieves credential metadata by ID.
func (s *CredentialsService) Get(ctx context.Context, credentialID string) (*Credential, *Response, error) {
	var out Credential
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"credentials", credentialID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Update updates a credential by ID. Secret values in in.Data are transmitted
// over HTTPS and automatically redacted if echoed in an error response.
func (s *CredentialsService) Update(ctx context.Context, credentialID string, in CredentialUpdate, opts ...CallOption) (*Credential, *Response, error) {
	var out Credential
	resp, err := s.client.doAPI(ctx, http.MethodPatch, []string{"credentials", credentialID}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Delete permanently deletes a credential. This operation deletes data and is
// never retried automatically unless [WithIdempotencyKey] is supplied.
func (s *CredentialsService) Delete(ctx context.Context, credentialID string, opts ...CallOption) (*Credential, *Response, error) {
	var out Credential
	resp, err := s.client.doAPI(ctx, http.MethodDelete, []string{"credentials", credentialID}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Schema returns the JSON Schema required for credentialTypeName.
func (s *CredentialsService) Schema(ctx context.Context, credentialTypeName string) (*CredentialSchema, *Response, error) {
	var out CredentialSchema
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"credentials", "schema", credentialTypeName}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Test tests connectivity of a stored credential.
func (s *CredentialsService) Test(ctx context.Context, credentialID string, opts ...CallOption) (*CredentialTestResult, *Response, error) {
	var out CredentialTestResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"credentials", credentialID, "test"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Transfer transfers a credential to another project. Requires a paid n8n
// Enterprise license.
func (s *CredentialsService) Transfer(ctx context.Context, credentialID string, in TransferRequest, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodPut, []string{"credentials", credentialID, "transfer"}, nil, in, nil, opts...)
}

// Dependencies returns a page of resources that depend on a credential.
func (s *CredentialsService) Dependencies(ctx context.Context, credentialID string, opts ListOptions) (*DependencyList, *Response, error) {
	if err := opts.validate(); err != nil {
		return nil, nil, err
	}
	var out DependencyList
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"credentials", credentialID, "dependencies"}, opts.toQuery(), nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
