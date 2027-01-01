package n8n

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// WorkflowsService provides operations on n8n workflows, publication,
// versions, tags, dependencies, and evaluation test runs.
type WorkflowsService struct {
	// client is the owning SDK client.
	client *Client
}

// Workflow represents an n8n workflow returned by or sent to the Public API.
type Workflow struct {
	// ID is the unique workflow identifier.
	ID string `json:"id,omitempty"`
	// Name is the workflow display name.
	Name string `json:"name"`
	// Description is the optional workflow description.
	Description string `json:"description,omitempty"`
	// Active reports whether the workflow is currently active/published.
	Active bool `json:"active,omitempty"`
	// IsArchived reports whether the workflow is archived.
	IsArchived bool `json:"isArchived,omitempty"`
	// Nodes holds the list of workflow nodes.
	Nodes []WorkflowNode `json:"nodes"`
	// Connections holds the workflow node connection graph.
	Connections json.RawMessage `json:"connections"`
	// Settings holds execution and telemetry settings for the workflow.
	Settings *WorkflowSettings `json:"settings,omitempty"`
	// StaticData holds persisted static workflow data (object or JSON string).
	StaticData json.RawMessage `json:"staticData,omitempty"`
	// PinData holds pinned node test output data.
	PinData json.RawMessage `json:"pinData,omitempty"`
	// Meta holds instance and template metadata.
	Meta *WorkflowMeta `json:"meta,omitempty"`
	// NodeGroups holds visual node grouping definitions.
	NodeGroups []WorkflowNodeGroup `json:"nodeGroups,omitempty"`
	// Tags holds tags attached to the workflow.
	Tags []Tag `json:"tags,omitempty"`
	// Shared holds project sharing bindings for the workflow.
	Shared []SharedWorkflow `json:"shared,omitempty"`
	// ParentFolder holds the parent folder reference when includeParentFolder is true.
	ParentFolder *WorkflowParentFolder `json:"parentFolder,omitempty"`
	// ParentFolderID sets the parent folder when creating a workflow.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// ProjectID sets the target project when creating a workflow.
	ProjectID string `json:"projectId,omitempty"`
	// ActiveVersion holds the currently published workflow version snapshot.
	ActiveVersion *WorkflowVersion `json:"activeVersion,omitempty"`
	// ActiveVersionID is the identifier of the currently published version.
	ActiveVersionID string `json:"activeVersionId,omitempty"`
	// VersionID is the current workflow version identifier.
	VersionID string `json:"versionId,omitempty"`
	// VersionCounter is the monotonically increasing version counter.
	VersionCounter int `json:"versionCounter,omitempty"`
	// TriggerCount is the number of active trigger nodes in the workflow.
	TriggerCount int `json:"triggerCount,omitempty"`
	// SourceWorkflowID is the source workflow identifier if cloned or promoted.
	SourceWorkflowID string `json:"sourceWorkflowId,omitempty"`
	// CreatedAt is the timestamp when the workflow was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the workflow was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	// Because POST /workflows and PUT /workflows/{workflowId} enforce
	// additionalProperties: false at the root, root Extra fields are kept on
	// the struct for callers to inspect but are omitted from Create and Update
	// payloads. Unknown fields inside [WorkflowNode.Extra] and
	// [WorkflowSettings.Extra] are sent back on Create and Update.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [Workflow] while preserving unknown fields in Extra.
func (w *Workflow) UnmarshalJSON(data []byte) error {
	type alias Workflow
	return unmarshalWithExtra(data, (*alias)(w), &w.Extra)
}

// MarshalJSON encodes a [Workflow] including any unknown fields in Extra.
func (w Workflow) MarshalJSON() ([]byte, error) {
	type alias Workflow
	return marshalWithExtra(alias(w), w.Extra)
}

// WorkflowParentFolder references the folder containing a workflow.
type WorkflowParentFolder struct {
	// ID is the parent folder identifier.
	ID string `json:"id"`
}

// WorkflowMeta holds instance and onboarding metadata attached to a workflow.
type WorkflowMeta struct {
	// InstanceID is the n8n instance identifier.
	InstanceID string `json:"instanceId,omitempty"`
	// OnboardingID is the onboarding flow identifier, if any.
	OnboardingID string `json:"onboardingId,omitempty"`
	// TemplateCredsSetupCompleted reports whether template credentials setup finished.
	TemplateCredsSetupCompleted bool `json:"templateCredsSetupCompleted,omitempty"`
	// TemplateID is the template identifier from which the workflow was created.
	TemplateID string `json:"templateId,omitempty"`
}

// WorkflowNodeGroup represents a named group of nodes on the workflow canvas.
type WorkflowNodeGroup struct {
	// ID is the unique node group identifier.
	ID string `json:"id"`
	// Name is the node group display name.
	Name string `json:"name"`
	// Description is the optional group description.
	Description string `json:"description,omitempty"`
	// NodeIDs lists the identifiers of nodes belonging to this group.
	NodeIDs []string `json:"nodeIds"`
}

// WorkflowNode represents a single node inside an n8n workflow definition.
type WorkflowNode struct {
	// ID is the unique node identifier within the workflow.
	ID string `json:"id,omitempty"`
	// Name is the display name of the node.
	Name string `json:"name,omitempty"`
	// Type is the n8n node type identifier (for example, "n8n-nodes-base.webhook").
	Type string `json:"type,omitempty"`
	// TypeVersion is the node type version number.
	TypeVersion float64 `json:"typeVersion,omitempty"`
	// Position is the [x, y] canvas coordinate pair.
	Position []float64 `json:"position,omitempty"`
	// Parameters holds node-specific configuration parameters.
	Parameters json.RawMessage `json:"parameters,omitempty"`
	// Credentials holds credential references bound to this node.
	Credentials json.RawMessage `json:"credentials,omitempty"`
	// Disabled reports whether the node is disabled.
	Disabled bool `json:"disabled,omitempty"`
	// Notes holds user notes attached to the node.
	Notes string `json:"notes,omitempty"`
	// NotesInFlow reports whether notes are displayed on the canvas.
	NotesInFlow bool `json:"notesInFlow,omitempty"`
	// ExecuteOnce reports whether the node executes only once for all items.
	ExecuteOnce bool `json:"executeOnce,omitempty"`
	// AlwaysOutputData reports whether the node outputs an empty item on no data.
	AlwaysOutputData bool `json:"alwaysOutputData,omitempty"`
	// ContinueOnFail reports whether execution continues if the node fails.
	ContinueOnFail bool `json:"continueOnFail,omitempty"`
	// OnError configures the node error handling strategy.
	OnError string `json:"onError,omitempty"`
	// RetryOnFail reports whether the node retries automatically on failure.
	RetryOnFail bool `json:"retryOnFail,omitempty"`
	// MaxTries is the maximum number of retry attempts for the node.
	MaxTries int `json:"maxTries,omitempty"`
	// WaitBetweenTries is the delay in milliseconds between retries.
	WaitBetweenTries int `json:"waitBetweenTries,omitempty"`
	// WebhookID is the webhook identifier for trigger nodes.
	WebhookID string `json:"webhookId,omitempty"`
	// ExtendsCredential is the base credential type extended by custom HTTP auth.
	ExtendsCredential string `json:"extendsCredential,omitempty"`
	// CustomTelemetryTags holds custom telemetry tags attached to the node.
	CustomTelemetryTags *NodeCustomTelemetryTags `json:"customTelemetryTags,omitempty"`
	// CreatedAt is the node creation timestamp when present.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the node last update timestamp when present.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields on a workflow node across round-trips,
	// including when saving via [WorkflowsService.Create] and [WorkflowsService.Update].
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [WorkflowNode] while preserving unknown fields in Extra.
func (n *WorkflowNode) UnmarshalJSON(data []byte) error {
	type alias WorkflowNode
	return unmarshalWithExtra(data, (*alias)(n), &n.Extra)
}

// MarshalJSON encodes a [WorkflowNode] including any unknown fields preserved in Extra.
func (n WorkflowNode) MarshalJSON() ([]byte, error) {
	type alias WorkflowNode
	return marshalWithExtra(alias(n), n.Extra)
}

// WorkflowSettings configures execution behavior, saving policies, and
// telemetry for a workflow.
type WorkflowSettings struct {
	// AvailableInMCP exposes the workflow as an MCP tool when true.
	AvailableInMCP *bool `json:"availableInMCP,omitempty"`
	// BinaryMode configures binary data storage mode ("separate" or "combined").
	BinaryMode string `json:"binaryMode,omitempty"`
	// CallerIds lists comma-separated workflow IDs allowed to call this workflow.
	CallerIds string `json:"callerIds,omitempty"`
	// CallerPolicy controls which workflows may execute this workflow
	// ("any", "none", "workflowsFromAList", "workflowsFromSameOwner").
	CallerPolicy string `json:"callerPolicy,omitempty"`
	// CredentialResolverID identifies a custom credential resolver.
	CredentialResolverID string `json:"credentialResolverId,omitempty"`
	// CustomTelemetryTags holds key-value telemetry tags for the workflow.
	CustomTelemetryTags []TelemetryTag `json:"customTelemetryTags,omitempty"`
	// EngineType selects the workflow execution engine type, if set.
	EngineType string `json:"engineType,omitempty"`
	// ErrorWorkflow is the workflow ID invoked when this workflow fails.
	ErrorWorkflow string `json:"errorWorkflow,omitempty"`
	// ExecutionOrder specifies execution order (for example, "v1").
	ExecutionOrder string `json:"executionOrder,omitempty"`
	// ExecutionTimeout sets the maximum execution duration in seconds.
	ExecutionTimeout *int `json:"executionTimeout,omitempty"`
	// RedactCallerExecutions redacts execution data for caller workflows.
	RedactCallerExecutions *bool `json:"redactCallerExecutions,omitempty"`
	// RedactionPolicy controls execution data redaction
	// ("none", "non-manual", "manual-only", "all").
	RedactionPolicy string `json:"redactionPolicy,omitempty"`
	// SaveDataErrorExecution controls saving failed executions ("DEFAULT", "all", "none").
	SaveDataErrorExecution string `json:"saveDataErrorExecution,omitempty"`
	// SaveDataSuccessExecution controls saving successful executions ("DEFAULT", "all", "none").
	SaveDataSuccessExecution string `json:"saveDataSuccessExecution,omitempty"`
	// SaveExecutionProgress controls saving intermediate execution progress
	// (boolean or "DEFAULT").
	SaveExecutionProgress BoolOrDefault `json:"saveExecutionProgress,omitzero"`
	// SaveManualExecutions controls saving manual executions (boolean or "DEFAULT").
	SaveManualExecutions BoolOrDefault `json:"saveManualExecutions,omitzero"`
	// TimeSavedMode configures time-saved estimation ("fixed" or "dynamic").
	TimeSavedMode string `json:"timeSavedMode,omitempty"`
	// TimeSavedPerExecution is the estimated minutes saved per execution.
	TimeSavedPerExecution *float64 `json:"timeSavedPerExecution,omitempty"`
	// Timezone is the IANA timezone name used by schedule triggers.
	Timezone string `json:"timezone,omitempty"`
	// Extra preserves unknown JSON fields in workflow settings across round-trips,
	// including when saving via [WorkflowsService.Create] and [WorkflowsService.Update].
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes [WorkflowSettings] while preserving unknown fields in Extra.
func (s *WorkflowSettings) UnmarshalJSON(data []byte) error {
	type alias WorkflowSettings
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes [WorkflowSettings] including any unknown fields preserved in Extra.
func (s WorkflowSettings) MarshalJSON() ([]byte, error) {
	type alias WorkflowSettings
	return marshalWithExtra(alias(s), s.Extra)
}

// WorkflowVersion represents a version snapshot of a workflow.
type WorkflowVersion struct {
	// VersionID is the unique version identifier.
	VersionID string `json:"versionId"`
	// WorkflowID is the owning workflow identifier.
	WorkflowID string `json:"workflowId"`
	// Name is the optional version name.
	Name string `json:"name,omitempty"`
	// Description is the optional version description.
	Description string `json:"description,omitempty"`
	// Authors is the author summary string for this version.
	Authors string `json:"authors,omitempty"`
	// Autosaved reports whether the version was created by autosave.
	Autosaved bool `json:"autosaved,omitempty"`
	// Nodes holds the nodes in this version snapshot.
	Nodes []WorkflowNode `json:"nodes,omitempty"`
	// Connections holds the node connections in this version snapshot.
	Connections json.RawMessage `json:"connections,omitempty"`
	// NodeGroups holds the node groups in this version snapshot.
	NodeGroups []WorkflowNodeGroup `json:"nodeGroups,omitempty"`
	// WorkflowPublishHistory holds activation/deactivation events for this version.
	WorkflowPublishHistory []WorkflowPublishHistoryEntry `json:"workflowPublishHistory,omitempty"`
	// CreatedAt is the timestamp when the version was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the version was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

// WorkflowPublishHistoryEntry records a single activation or deactivation event
// for a workflow version.
type WorkflowPublishHistoryEntry struct {
	// ID is the unique history entry identifier.
	ID FlexID `json:"id"`
	// WorkflowID is the workflow identifier.
	WorkflowID string `json:"workflowId"`
	// VersionID is the version identifier associated with the event.
	VersionID string `json:"versionId,omitempty"`
	// Event is the event kind ("activated" or "deactivated").
	Event string `json:"event"`
	// UserID is the identifier of the user who triggered the event, if any.
	UserID string `json:"userId,omitempty"`
	// CreatedAt is the timestamp when the event occurred.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
}

// WorkflowListOptions configures filtering, sorting, and pagination for
// [WorkflowsService.List] and [WorkflowsService.All].
type WorkflowListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Offset specifies a numeric pagination offset when supported.
	Offset int
	// Active filters by workflow active status when non-nil.
	Active *bool
	// IsArchived filters by workflow archived status when non-nil.
	IsArchived *bool
	// Tags filters by comma-separated tag names.
	Tags string
	// Name filters workflows by name.
	Name string
	// ProjectID filters workflows belonging to a specific project.
	ProjectID string
	// ExcludePinnedData omits pinData from returned workflows when true.
	ExcludePinnedData *bool
	// IncludeParentFolder includes parentFolder metadata when true.
	IncludeParentFolder *bool
	// SortBy specifies the field to sort by (e.g., "name", "updatedAt").
	SortBy string
	// SortOrder specifies the sort direction ("asc" or "desc").
	SortOrder string
}

// toQuery converts WorkflowListOptions into URL query parameters.
func (o WorkflowListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if o.Offset > 0 {
		q.Set("offset", strconv.Itoa(o.Offset))
	}
	if v, ok := formatQueryBool(o.Active); ok {
		q.Set("active", v)
	}
	if v, ok := formatQueryBool(o.IsArchived); ok {
		q.Set("isArchived", v)
	}
	if o.Tags != "" {
		q.Set("tags", o.Tags)
	}
	if o.Name != "" {
		q.Set("name", o.Name)
	}
	if o.ProjectID != "" {
		q.Set("projectId", o.ProjectID)
	}
	if v, ok := formatQueryBool(o.ExcludePinnedData); ok {
		q.Set("excludePinnedData", v)
	}
	if v, ok := formatQueryBool(o.IncludeParentFolder); ok {
		q.Set("includeParentFolder", v)
	}
	if o.SortBy != "" {
		q.Set("sortBy", o.SortBy)
	}
	if o.SortOrder != "" {
		q.Set("sortOrder", o.SortOrder)
	}
	return q
}

// WorkflowPublishRequest configures [WorkflowsService.Publish].
type WorkflowPublishRequest struct {
	// VersionID is the optional workflow version ID to publish.
	VersionID string `json:"versionId,omitempty"`
	// Name is an optional publication version name.
	Name string `json:"name,omitempty"`
	// Description is an optional publication version description.
	Description string `json:"description,omitempty"`
}

// WorkflowPublicationStatus describes the current publication state of a
// workflow (n8n v3+).
type WorkflowPublicationStatus struct {
	// Status is the publication state ("in_progress", "published", "partial",
	// "failed", or "not_published").
	Status string `json:"status"`
	// VersionID is the version identifier being queried, if any.
	VersionID string `json:"versionId,omitempty"`
	// LiveVersionID is the currently live version identifier, if any.
	LiveVersionID string `json:"liveVersionId,omitempty"`
	// PendingVersionID is the version identifier pending publication, if any.
	PendingVersionID string `json:"pendingVersionId,omitempty"`
	// ErrorMessage holds an error message if publication failed.
	ErrorMessage string `json:"errorMessage,omitempty"`
	// Triggers lists activation statuses for each trigger node in the workflow.
	Triggers []WorkflowTriggerStatus `json:"triggers,omitempty"`
}

// WorkflowTriggerStatus describes the activation status of a single trigger
// node during workflow publication (n8n v3+).
type WorkflowTriggerStatus struct {
	// NodeID is the trigger node identifier.
	NodeID string `json:"nodeId"`
	// Status is the trigger activation status ("activated" or "failed").
	Status string `json:"status"`
	// ErrorMessage holds the error detail when Status is "failed".
	ErrorMessage string `json:"errorMessage,omitempty"`
}

// WorkflowTestRun represents an evaluation test run for a workflow.
type WorkflowTestRun struct {
	// ID is the unique test run identifier.
	ID string `json:"id"`
	// Status is the run status ("new", "running", "completed", "error", "cancelled").
	Status string `json:"status"`
	// FinalResult is the final evaluation result ("success", "error", "warning", or "").
	FinalResult string `json:"finalResult,omitempty"`
	// TestCaseCount is the total number of test cases in the run.
	TestCaseCount int `json:"testCaseCount,omitempty"`
	// Metrics holds aggregated evaluation metrics.
	Metrics json.RawMessage `json:"metrics,omitempty"`
	// ErrorCode holds the error code when the run failed.
	ErrorCode string `json:"errorCode,omitempty"`
	// ErrorDetails holds structured error details when the run failed.
	ErrorDetails json.RawMessage `json:"errorDetails,omitempty"`
	// RunAt is the timestamp when the test run started executing.
	RunAt *time.Time `json:"runAt,omitempty"`
	// CompletedAt is the timestamp when the test run finished.
	CompletedAt *time.Time `json:"completedAt,omitempty"`
	// CreatedAt is the timestamp when the test run was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the test run was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

// WorkflowTestCase represents a single test case result within a
// [WorkflowTestRun].
type WorkflowTestCase struct {
	// ID is the unique test case identifier.
	ID string `json:"id"`
	// Status is the test case status ("new", "running", "evaluation_running",
	// "success", "error", "warning", "cancelled").
	Status string `json:"status"`
	// ExecutionID is the associated workflow execution identifier, if any.
	ExecutionID *int64 `json:"executionId,omitempty"`
	// Inputs holds the test case input payload.
	Inputs json.RawMessage `json:"inputs,omitempty"`
	// Outputs holds the test case output payload.
	Outputs json.RawMessage `json:"outputs,omitempty"`
	// Metrics holds per-case evaluation metrics.
	Metrics json.RawMessage `json:"metrics,omitempty"`
	// ErrorCode holds the error code if the test case failed.
	ErrorCode string `json:"errorCode,omitempty"`
	// ErrorDetails holds structured error details if the test case failed.
	ErrorDetails json.RawMessage `json:"errorDetails,omitempty"`
	// RunAt is the timestamp when the test case started.
	RunAt *time.Time `json:"runAt,omitempty"`
	// CompletedAt is the timestamp when the test case completed.
	CompletedAt *time.Time `json:"completedAt,omitempty"`
}

// WorkflowTestRunsListOptions configures [WorkflowsService.ListTestRuns].
type WorkflowTestRunsListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Status filters test runs by status ("new", "running", "completed", "error", "cancelled").
	Status string
}

// toQuery converts WorkflowTestRunsListOptions into URL query parameters.
func (o WorkflowTestRunsListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if o.Status != "" {
		q.Set("status", o.Status)
	}
	return q
}

// List returns a single page of workflows matching opts.
func (s *WorkflowsService) List(ctx context.Context, opts WorkflowListOptions) (Page[Workflow], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[Workflow]{}, nil, err
	}
	var out Page[Workflow]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"workflows"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// All returns an iterator over all workflows matching opts.
func (s *WorkflowsService) All(ctx context.Context, opts WorkflowListOptions) iter.Seq2[Workflow, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Workflow], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// workflowWriteBody holds only the writable root fields accepted by
// POST /workflows and PUT /workflows/{workflowId} (excluding readOnly fields
// and root Extra, because the OpenAPI write schema sets additionalProperties:
// false at the root).
type workflowWriteBody struct {
	// Name is the workflow display name.
	Name string `json:"name"`
	// Description is the optional workflow description.
	Description string `json:"description,omitempty"`
	// Nodes holds sanitized workflow nodes (without readOnly createdAt/updatedAt,
	// preserving [WorkflowNode.Extra]).
	Nodes []WorkflowNode `json:"nodes"`
	// Connections holds the workflow node connection graph.
	Connections json.RawMessage `json:"connections"`
	// Settings holds workflow settings (preserving [WorkflowSettings.Extra]).
	Settings *WorkflowSettings `json:"settings,omitempty"`
	// StaticData holds persisted static workflow data.
	StaticData json.RawMessage `json:"staticData,omitempty"`
	// PinData holds pinned node test output data.
	PinData json.RawMessage `json:"pinData,omitempty"`
	// NodeGroups holds visual node grouping definitions.
	NodeGroups []WorkflowNodeGroup `json:"nodeGroups,omitempty"`
	// Shared holds sanitized workflow sharing bindings.
	Shared []sharedWorkflowWrite `json:"shared,omitempty"`
	// ParentFolderID sets the parent folder identifier.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// ProjectID sets the target project identifier (Create only).
	ProjectID string `json:"projectId,omitempty"`
}

// sharedWorkflowWrite holds only the writable fields of [SharedWorkflow]
// (omitting readOnly createdAt/updatedAt and readOnly project id/type).
type sharedWorkflowWrite struct {
	// Role is the sharing role granted to the project.
	Role string `json:"role"`
	// WorkflowID is the shared workflow identifier.
	WorkflowID string `json:"workflowId"`
	// ProjectID is the project identifier.
	ProjectID string `json:"projectId"`
	// Project holds writable project metadata (name only).
	Project *sharedProjectWrite `json:"project,omitempty"`
}

// sharedProjectWrite holds only the writable fields of [ProjectSummary] inside
// [SharedWorkflow].
type sharedProjectWrite struct {
	// Name is the project display name.
	Name string `json:"name"`
}

// buildWorkflowWriteBody constructs a contract-compliant write payload from in.
// Root readOnly fields and root Extra are omitted; node readOnly timestamps
// and shared readOnly fields are stripped, while [WorkflowNode.Extra] and
// [WorkflowSettings.Extra] are preserved.
func buildWorkflowWriteBody(in Workflow, includeProjectID bool) workflowWriteBody {
	var nodes []WorkflowNode
	if in.Nodes != nil {
		nodes = make([]WorkflowNode, len(in.Nodes))
		for i, n := range in.Nodes {
			n.CreatedAt = nil
			n.UpdatedAt = nil
			nodes[i] = n
		}
	}
	var shared []sharedWorkflowWrite
	if len(in.Shared) > 0 {
		shared = make([]sharedWorkflowWrite, len(in.Shared))
		for i, sw := range in.Shared {
			entry := sharedWorkflowWrite{
				Role:       sw.Role,
				WorkflowID: sw.WorkflowID,
				ProjectID:  sw.ProjectID,
			}
			if sw.Project != nil {
				entry.Project = &sharedProjectWrite{Name: sw.Project.Name}
			}
			shared[i] = entry
		}
	}
	body := workflowWriteBody{
		Name:           in.Name,
		Description:    in.Description,
		Nodes:          nodes,
		Connections:    in.Connections,
		Settings:       in.Settings,
		StaticData:     in.StaticData,
		PinData:        in.PinData,
		NodeGroups:     in.NodeGroups,
		Shared:         shared,
		ParentFolderID: in.ParentFolderID,
	}
	if includeProjectID {
		body.ProjectID = in.ProjectID
	}
	return body
}

// Create creates a new workflow. Read-only fields and root [Workflow.Extra] are
// omitted to satisfy the OpenAPI write schema, while unknown fields in
// [WorkflowNode.Extra] and [WorkflowSettings.Extra] are sent. Pass
// [WithIdempotencyKey] to allow safe retries on transient failures.
func (s *WorkflowsService) Create(ctx context.Context, in Workflow, opts ...CallOption) (*Workflow, *Response, error) {
	var out Workflow
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"workflows"}, nil, buildWorkflowWriteBody(in, true), &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Get retrieves a workflow by ID. When excludePinnedData is non-nil and true,
// pinned node data is omitted from the response.
func (s *WorkflowsService) Get(ctx context.Context, workflowID string, excludePinnedData *bool) (*Workflow, *Response, error) {
	var q url.Values
	if v, ok := formatQueryBool(excludePinnedData); ok {
		q = url.Values{"excludePinnedData": {v}}
	}
	var out Workflow
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"workflows", workflowID}, q, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Update replaces an existing workflow definition. Read-only fields, ProjectID,
// and root [Workflow.Extra] are omitted to satisfy the OpenAPI write schema,
// while unknown fields in [WorkflowNode.Extra] and [WorkflowSettings.Extra] are
// sent back so a Get-modify-Update cycle preserves node and setting data.
func (s *WorkflowsService) Update(ctx context.Context, workflowID string, in Workflow, opts ...CallOption) (*Workflow, *Response, error) {
	var out Workflow
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"workflows", workflowID}, nil, buildWorkflowWriteBody(in, false), &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Delete permanently deletes a workflow. This operation deletes data and is
// never retried automatically unless [WithIdempotencyKey] is supplied.
func (s *WorkflowsService) Delete(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error) {
	var out Workflow
	resp, err := s.client.doAPI(ctx, http.MethodDelete, []string{"workflows", workflowID}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Publish publishes a workflow and activates its triggers (standard in n8n
// v2.x and v3.x). Because publishing activates triggers that may execute
// workflows, it is never retried automatically unless [WithIdempotencyKey] is
// supplied.
func (s *WorkflowsService) Publish(ctx context.Context, workflowID string, in *WorkflowPublishRequest, opts ...CallOption) (*Workflow, *Response, error) {
	var body any
	if in != nil {
		body = *in
	}
	var out Workflow
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"workflows", workflowID, "publish"}, nil, body, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Unpublish unpublishes a workflow and stops its triggers (standard in n8n
// v2.x and v3.x).
func (s *WorkflowsService) Unpublish(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error) {
	var out Workflow
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"workflows", workflowID, "unpublish"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Activate activates a workflow (v2 compatibility endpoint; prefer
// [WorkflowsService.Publish] on modern n8n instances). Because activation
// enables triggers that may execute workflows, it is never retried
// automatically unless [WithIdempotencyKey] is supplied.
func (s *WorkflowsService) Activate(ctx context.Context, workflowID string, in *WorkflowPublishRequest, opts ...CallOption) (*Workflow, *Response, error) {
	var body any
	if in != nil {
		body = *in
	}
	var out Workflow
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"workflows", workflowID, "activate"}, nil, body, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Deactivate deactivates a workflow (v2 compatibility endpoint; prefer
// [WorkflowsService.Unpublish] on modern n8n instances).
func (s *WorkflowsService) Deactivate(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error) {
	var out Workflow
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"workflows", workflowID, "deactivate"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// PublicationStatus retrieves the publication status and trigger activation
// state of a workflow. Available in n8n v3+.
func (s *WorkflowsService) PublicationStatus(ctx context.Context, workflowID string) (*WorkflowPublicationStatus, *Response, error) {
	var out WorkflowPublicationStatus
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"workflows", workflowID, "publication-status"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Archive archives a workflow.
func (s *WorkflowsService) Archive(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error) {
	var out Workflow
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"workflows", workflowID, "archive"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Unarchive unarchives a workflow.
func (s *WorkflowsService) Unarchive(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error) {
	var out Workflow
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"workflows", workflowID, "unarchive"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Transfer transfers a workflow to another project. Requires a paid n8n
// Enterprise license.
func (s *WorkflowsService) Transfer(ctx context.Context, workflowID string, in TransferRequest, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodPut, []string{"workflows", workflowID, "transfer"}, nil, in, nil, opts...)
}

// GetTags returns all tags attached to a workflow.
func (s *WorkflowsService) GetTags(ctx context.Context, workflowID string) ([]Tag, *Response, error) {
	var out []Tag
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"workflows", workflowID, "tags"}, nil, nil, &out)
	return out, resp, err
}

// UpdateTags replaces the tags attached to a workflow.
func (s *WorkflowsService) UpdateTags(ctx context.Context, workflowID string, tags []TagRef, opts ...CallOption) ([]Tag, *Response, error) {
	var out []Tag
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"workflows", workflowID, "tags"}, nil, tags, &out, opts...)
	return out, resp, err
}

// History returns a page of version history entries for a workflow.
func (s *WorkflowsService) History(ctx context.Context, workflowID string, opts ListOptions) (Page[WorkflowVersion], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[WorkflowVersion]{}, nil, err
	}
	var out Page[WorkflowVersion]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"workflows", workflowID, "history"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// GetVersion retrieves a specific workflow version using the canonical
// /workflows/{workflowId}/versions/{workflowVersionId} route.
func (s *WorkflowsService) GetVersion(ctx context.Context, workflowID, versionID string) (*WorkflowVersion, *Response, error) {
	var out WorkflowVersion
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"workflows", workflowID, "versions", versionID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetDeprecatedVersion retrieves a specific workflow version using the legacy
// /workflows/{workflowId}/{workflowVersionId} route. Prefer
// [WorkflowsService.GetVersion].
func (s *WorkflowsService) GetDeprecatedVersion(ctx context.Context, workflowID, versionID string) (*WorkflowVersion, *Response, error) {
	var out WorkflowVersion
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"workflows", workflowID, versionID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Dependencies returns a page of dependencies for a workflow.
func (s *WorkflowsService) Dependencies(ctx context.Context, workflowID string, opts ListOptions) (*DependencyList, *Response, error) {
	if err := opts.validate(); err != nil {
		return nil, nil, err
	}
	var out DependencyList
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"workflows", workflowID, "dependencies"}, opts.toQuery(), nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListTestRuns returns a page of evaluation test runs for a workflow.
func (s *WorkflowsService) ListTestRuns(ctx context.Context, workflowID string, opts WorkflowTestRunsListOptions) (Page[WorkflowTestRun], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[WorkflowTestRun]{}, nil, err
	}
	var out Page[WorkflowTestRun]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"workflows", workflowID, "test-runs"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// CreateTestRun starts a new evaluation test run for a workflow. Because this
// executes the workflow, it is never retried automatically unless
// [WithIdempotencyKey] is supplied.
func (s *WorkflowsService) CreateTestRun(ctx context.Context, workflowID string, opts ...CallOption) (*WorkflowTestRun, *Response, error) {
	var out WorkflowTestRun
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"workflows", workflowID, "test-runs"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetTestRun retrieves details of a single evaluation test run.
func (s *WorkflowsService) GetTestRun(ctx context.Context, workflowID, runID string) (*WorkflowTestRun, *Response, error) {
	var out WorkflowTestRun
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"workflows", workflowID, "test-runs", runID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// CancelTestRun cancels a running evaluation test run.
func (s *WorkflowsService) CancelTestRun(ctx context.Context, workflowID, runID string, opts ...CallOption) (*WorkflowTestRun, *Response, error) {
	var out WorkflowTestRun
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"workflows", workflowID, "test-runs", runID, "cancel"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListTestCases returns a page of test case results for an evaluation test run.
func (s *WorkflowsService) ListTestCases(ctx context.Context, workflowID, runID string, opts ListOptions) (Page[WorkflowTestCase], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[WorkflowTestCase]{}, nil, err
	}
	var out Page[WorkflowTestCase]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"workflows", workflowID, "test-runs", runID, "test-cases"}, opts.toQuery(), nil, &out)
	return out, resp, err
}
