package n8n

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

// AgentsService provides operations on n8n Agents, versions, and executions.
// Available in n8n v3+.
type AgentsService struct {
	// client is the owning SDK client.
	client *Client
}

// AgentIntegration describes an integration bound to an active [Agent] version.
type AgentIntegration struct {
	// Type is the integration type identifier.
	Type string `json:"type"`
	// CredentialID is the credential identifier bound to the integration.
	CredentialID string `json:"credentialId,omitempty"`
	// Settings holds integration-specific settings.
	Settings json.RawMessage `json:"settings,omitempty"`
	// Approval holds human-in-the-loop approval settings.
	Approval json.RawMessage `json:"approval,omitempty"`
}

// AgentActiveVersion summarizes the published version of an [Agent].
type AgentActiveVersion struct {
	// VersionID is the published version identifier.
	VersionID string `json:"versionId"`
	// Integrations lists integrations configured in the active version.
	Integrations []AgentIntegration `json:"integrations,omitempty"`
}

// Agent represents an n8n Agent (v3+).
type Agent struct {
	// ID is the unique agent identifier.
	ID string `json:"id,omitempty"`
	// Name is the agent display name.
	Name string `json:"name"`
	// ProjectID is the owning project identifier.
	ProjectID string `json:"projectId,omitempty"`
	// ParentFolderID is the optional parent folder identifier.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// ParentFolder holds embedded parent folder metadata when returned.
	ParentFolder *Folder `json:"parentFolder,omitempty"`
	// Project holds embedded project summary metadata when returned.
	Project *ProjectSummary `json:"project,omitempty"`
	// AvailableInMCP exposes the agent via MCP when true.
	AvailableInMCP bool `json:"availableInMCP,omitempty"`
	// IsArchived reports whether the agent is archived.
	IsArchived bool `json:"isArchived,omitempty"`
	// IsRunnable reports whether the agent is ready to run.
	IsRunnable bool `json:"isRunnable,omitempty"`
	// Adopted reports whether the agent has been adopted.
	Adopted bool `json:"adopted,omitempty"`
	// CollectTraces controls trace collection for the agent.
	CollectTraces bool `json:"collectTraces,omitempty"`
	// HasPublishHistory reports whether the agent has been published before.
	HasPublishHistory bool `json:"hasPublishHistory,omitempty"`
	// HasVersionHistory reports whether the agent has saved version history.
	HasVersionHistory bool `json:"hasVersionHistory,omitempty"`
	// VersionID is the current draft version identifier.
	VersionID string `json:"versionId,omitempty"`
	// ActiveVersionID is the currently published version identifier.
	ActiveVersionID string `json:"activeVersionId,omitempty"`
	// ActiveVersion holds active version integration metadata.
	ActiveVersion *AgentActiveVersion `json:"activeVersion,omitempty"`
	// Config holds the agent configuration payload.
	Config json.RawMessage `json:"config,omitempty"`
	// ConfigHash is the server hash of Config for optimistic concurrency.
	ConfigHash string `json:"configHash,omitempty"`
	// BaseConfigHash is the expected prior config hash when updating an agent.
	BaseConfigHash string `json:"baseConfigHash,omitempty"`
	// Tools holds the tools configuration attached to the agent.
	Tools json.RawMessage `json:"tools,omitempty"`
	// Skills holds skills attached to the agent.
	Skills json.RawMessage `json:"skills,omitempty"`
	// SkillHashes holds hashes of attached skills.
	SkillHashes json.RawMessage `json:"skillHashes,omitempty"`
	// SkillVersions holds version mappings for attached skills.
	SkillVersions json.RawMessage `json:"skillVersions,omitempty"`
	// OutdatedSkillIDs lists IDs of skills that have newer versions available.
	OutdatedSkillIDs []string `json:"outdatedSkillIds,omitempty"`
	// CreatedAt is the creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp string.
	UpdatedAt string `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes an [Agent] and preserves unknown fields in Extra.
func (a *Agent) UnmarshalJSON(data []byte) error {
	type alias Agent
	return unmarshalWithExtra(data, (*alias)(a), &a.Extra)
}

// MarshalJSON encodes an [Agent] including any unknown fields preserved in Extra.
func (a Agent) MarshalJSON() ([]byte, error) {
	type alias Agent
	return marshalWithExtra(alias(a), a.Extra)
}

// AgentListOptions configures [AgentsService.List] and [AgentsService.All].
type AgentListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// ProjectID filters agents belonging to a specific project.
	ProjectID string
}

// toQuery converts AgentListOptions into URL query parameters.
func (o AgentListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if o.ProjectID != "" {
		q.Set("projectId", o.ProjectID)
	}
	return q
}

// AgentCreate holds parameters for [AgentsService.Create].
type AgentCreate struct {
	// Name is the display name for the new agent.
	Name string `json:"name"`
	// ProjectID is the owning project identifier.
	ProjectID string `json:"projectId,omitempty"`
	// AvailableInMCP exposes the agent via MCP when true.
	AvailableInMCP *bool `json:"availableInMCP,omitempty"`
	// Config holds the agent configuration object.
	Config json.RawMessage `json:"config,omitempty"`
	// Tools holds the tools configuration object.
	Tools json.RawMessage `json:"tools,omitempty"`
}

// AgentPublishRequest holds parameters for [AgentsService.Publish].
type AgentPublishRequest struct {
	// VersionID is the optional agent version ID to publish.
	VersionID string `json:"versionId,omitempty"`
}

// AgentRunRequest holds parameters for [AgentsService.Run].
type AgentRunRequest struct {
	// Message is the input prompt or message sent to the agent.
	Message string `json:"message"`
	// SessionID optionally continues an existing conversation session.
	SessionID string `json:"sessionId,omitempty"`
}

// AgentUsage reports token usage and cost for an agent execution.
type AgentUsage struct {
	// PromptTokens is the number of input prompt tokens consumed.
	PromptTokens *float64 `json:"promptTokens,omitempty"`
	// CompletionTokens is the number of output completion tokens generated.
	CompletionTokens *float64 `json:"completionTokens,omitempty"`
	// TotalTokens is the total number of tokens consumed.
	TotalTokens *float64 `json:"totalTokens,omitempty"`
	// Cost is the estimated monetary cost for the execution, if reported.
	Cost *float64 `json:"cost,omitempty"`
}

// AgentRunResponse is returned by [AgentsService.Run].
type AgentRunResponse struct {
	// ExecutionID is the unique execution identifier.
	ExecutionID string `json:"executionId"`
	// SessionID is the conversation session identifier.
	SessionID string `json:"sessionId"`
	// Status is the execution status ("running", "success", "error", "cancelled", "interrupted", "awaiting").
	Status string `json:"status"`
	// Response is the agent's text response.
	Response string `json:"response"`
	// Error holds any error message when Status is "error".
	Error string `json:"error,omitempty"`
	// Usage reports token usage and cost.
	Usage *AgentUsage `json:"usage,omitempty"`
}

// AgentExecution represents a single execution record in
// [AgentsService.ListExecutions].
type AgentExecution struct {
	// ExecutionID is the unique execution identifier.
	ExecutionID string `json:"executionId"`
	// SessionID is the conversation session identifier.
	SessionID string `json:"sessionId"`
	// Status is the execution status.
	Status string `json:"status"`
	// Source identifies what triggered the agent execution.
	Source string `json:"source,omitempty"`
	// Usage reports token usage and cost.
	Usage *AgentUsage `json:"usage,omitempty"`
	// CreatedAt is the creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
	// StartedAt is the start timestamp string.
	StartedAt string `json:"startedAt,omitempty"`
	// StoppedAt is the stop timestamp string.
	StoppedAt string `json:"stoppedAt,omitempty"`
}

// AgentExecutionListOptions configures [AgentsService.ListExecutions].
type AgentExecutionListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// SessionID filters executions by conversation session ID.
	SessionID string
	// Status filters executions by status ("running", "success", "error", "cancelled", "interrupted", "awaiting").
	Status string
}

// toQuery converts AgentExecutionListOptions into URL query parameters.
func (o AgentExecutionListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if o.SessionID != "" {
		q.Set("sessionId", o.SessionID)
	}
	if o.Status != "" {
		q.Set("status", o.Status)
	}
	return q
}

// AgentStopExecutionResponse is returned by [AgentsService.StopExecution].
type AgentStopExecutionResponse struct {
	// ExecutionID is the stopped execution identifier.
	ExecutionID string `json:"executionId"`
	// Status is the resulting status (including "cancel_requested").
	Status string `json:"status"`
}

// AgentVersionPublishInfo records when an agent version was last published.
type AgentVersionPublishInfo struct {
	// Author is the publisher's name or identifier.
	Author string `json:"author"`
	// CreatedAt is the publication timestamp string.
	CreatedAt string `json:"createdAt"`
	// IsLegacy reports whether this publication predates the v3 format.
	IsLegacy bool `json:"isLegacy"`
}

// AgentVersion represents a saved version snapshot of an [Agent].
type AgentVersion struct {
	// AgentID is the owning agent identifier.
	AgentID string `json:"agentId"`
	// VersionID is the unique version identifier.
	VersionID string `json:"versionId"`
	// Name is the optional version name.
	Name string `json:"name,omitempty"`
	// Description is the optional version description.
	Description string `json:"description,omitempty"`
	// Author is the author of this version.
	Author string `json:"author,omitempty"`
	// IsActive reports whether this version is currently published.
	IsActive bool `json:"isActive,omitempty"`
	// IsCurrent reports whether this version is the current draft.
	IsCurrent bool `json:"isCurrent,omitempty"`
	// LastPublished holds publication metadata when published.
	LastPublished *AgentVersionPublishInfo `json:"lastPublished,omitempty"`
	// Config holds the version's agent configuration (returned on GetVersion).
	Config json.RawMessage `json:"config,omitempty"`
	// Tools holds the version's tools configuration (returned on GetVersion).
	Tools json.RawMessage `json:"tools,omitempty"`
	// Skills holds the version's skills configuration (returned on GetVersion).
	Skills json.RawMessage `json:"skills,omitempty"`
	// CreatedAt is the creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp string.
	UpdatedAt string `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes an [AgentVersion] and preserves unknown fields in Extra.
func (v *AgentVersion) UnmarshalJSON(data []byte) error {
	type alias AgentVersion
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes an [AgentVersion] including any unknown fields preserved in Extra.
func (v AgentVersion) MarshalJSON() ([]byte, error) {
	type alias AgentVersion
	return marshalWithExtra(alias(v), v.Extra)
}

// List returns a single page of agents (n8n v3+).
func (s *AgentsService) List(ctx context.Context, opts AgentListOptions) (Page[Agent], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[Agent]{}, nil, err
	}
	var out Page[Agent]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"agents"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// All returns an iterator over all agents matching opts (n8n v3+).
func (s *AgentsService) All(ctx context.Context, opts AgentListOptions) iter.Seq2[Agent, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Agent], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates a new agent (n8n v3+).
func (s *AgentsService) Create(ctx context.Context, in AgentCreate, opts ...CallOption) (*Agent, *Response, error) {
	var out Agent
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"agents"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Get retrieves an agent by ID (n8n v3+).
func (s *AgentsService) Get(ctx context.Context, agentID string) (*Agent, *Response, error) {
	var out Agent
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"agents", agentID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Update replaces an existing agent definition (n8n v3+). Root Extra fields on
// in are omitted because the OpenAPI write schema forbids additional properties.
func (s *AgentsService) Update(ctx context.Context, agentID string, in Agent, opts ...CallOption) (*Agent, *Response, error) {
	type agentWrite Agent
	var out Agent
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"agents", agentID}, nil, agentWrite(in), &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Delete permanently deletes an agent (n8n v3+). This operation deletes data
// and is never retried automatically unless [WithIdempotencyKey] is supplied.
func (s *AgentsService) Delete(ctx context.Context, agentID string, opts ...CallOption) (*Agent, *Response, error) {
	var out Agent
	resp, err := s.client.doAPI(ctx, http.MethodDelete, []string{"agents", agentID}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Archive archives an agent (n8n v3+).
func (s *AgentsService) Archive(ctx context.Context, agentID string, opts ...CallOption) (*Agent, *Response, error) {
	var out Agent
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"agents", agentID, "archive"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Unarchive unarchives an agent (n8n v3+).
func (s *AgentsService) Unarchive(ctx context.Context, agentID string, opts ...CallOption) (*Agent, *Response, error) {
	var out Agent
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"agents", agentID, "unarchive"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Publish publishes an agent version (n8n v3+). Because publishing makes the
// agent live, it is never retried automatically unless [WithIdempotencyKey] is
// supplied.
func (s *AgentsService) Publish(ctx context.Context, agentID string, in *AgentPublishRequest, opts ...CallOption) (*Agent, *Response, error) {
	var body any
	if in != nil {
		body = *in
	}
	var out Agent
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"agents", agentID, "publish"}, nil, body, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Unpublish unpublishes an agent (n8n v3+).
func (s *AgentsService) Unpublish(ctx context.Context, agentID string, opts ...CallOption) (*Agent, *Response, error) {
	var out Agent
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"agents", agentID, "unpublish"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Run executes an agent with a message (n8n v3+). Because this runs the agent
// and may invoke tools with external side effects, it is never retried
// automatically unless [WithIdempotencyKey] is supplied.
func (s *AgentsService) Run(ctx context.Context, agentID string, in AgentRunRequest, opts ...CallOption) (*AgentRunResponse, *Response, error) {
	var out AgentRunResponse
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"agents", agentID, "run"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListExecutions returns a single page of executions for an agent (n8n v3+).
func (s *AgentsService) ListExecutions(ctx context.Context, agentID string, opts AgentExecutionListOptions) (Page[AgentExecution], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[AgentExecution]{}, nil, err
	}
	var out Page[AgentExecution]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"agents", agentID, "executions"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// StopExecution stops a running agent execution (n8n v3+). This operation
// interrupts a live execution and is never retried automatically unless
// [WithIdempotencyKey] is supplied.
func (s *AgentsService) StopExecution(ctx context.Context, agentID, executionID string, opts ...CallOption) (*AgentStopExecutionResponse, *Response, error) {
	var out AgentStopExecutionResponse
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"agents", agentID, "executions", executionID, "stop"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListVersions returns a single page of saved versions for an agent (n8n v3+).
func (s *AgentsService) ListVersions(ctx context.Context, agentID string, opts ListOptions) (Page[AgentVersion], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[AgentVersion]{}, nil, err
	}
	var out Page[AgentVersion]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"agents", agentID, "versions"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// GetVersion retrieves a specific saved version of an agent (n8n v3+).
func (s *AgentsService) GetVersion(ctx context.Context, agentID, versionID string) (*AgentVersion, *Response, error) {
	var out AgentVersion
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"agents", agentID, "versions", versionID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
