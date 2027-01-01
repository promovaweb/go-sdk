package n8n

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"time"
)

// ExecutionsService provides operations on n8n workflow executions and
// execution tags.
type ExecutionsService struct {
	// client is the owning SDK client.
	client *Client
}

// ExecutionStatus represents the lifecycle state of a workflow execution.
type ExecutionStatus string

// Documented execution statuses in the n8n Public API.
const (
	ExecutionStatusCanceled ExecutionStatus = "canceled"
	ExecutionStatusCrashed  ExecutionStatus = "crashed"
	ExecutionStatusError    ExecutionStatus = "error"
	ExecutionStatusNew      ExecutionStatus = "new"
	ExecutionStatusQueued   ExecutionStatus = "queued"
	ExecutionStatusRunning  ExecutionStatus = "running"
	ExecutionStatusSuccess  ExecutionStatus = "success"
	ExecutionStatusUnknown  ExecutionStatus = "unknown"
	ExecutionStatusWaiting  ExecutionStatus = "waiting"
)

// ExecutionMode represents how a workflow execution was triggered.
type ExecutionMode string

// Documented execution trigger modes in the n8n Public API.
const (
	ExecutionModeAgent      ExecutionMode = "agent"
	ExecutionModeCLI        ExecutionMode = "cli"
	ExecutionModeChat       ExecutionMode = "chat"
	ExecutionModeError      ExecutionMode = "error"
	ExecutionModeEvaluation ExecutionMode = "evaluation"
	ExecutionModeIntegrated ExecutionMode = "integrated"
	ExecutionModeInternal   ExecutionMode = "internal"
	ExecutionModeManual     ExecutionMode = "manual"
	ExecutionModeRetry      ExecutionMode = "retry"
	ExecutionModeTrigger    ExecutionMode = "trigger"
	ExecutionModeWebhook    ExecutionMode = "webhook"
)

// Execution represents an n8n workflow execution record.
type Execution struct {
	// ID is the unique execution identifier (accepts both string and number).
	ID FlexID `json:"id"`
	// Finished reports whether the execution has completed.
	Finished bool `json:"finished"`
	// Mode is the trigger mode that started the execution.
	Mode ExecutionMode `json:"mode"`
	// Status is the current execution status.
	Status ExecutionStatus `json:"status"`
	// WorkflowID is the identifier of the executed workflow.
	WorkflowID string `json:"workflowId,omitempty"`
	// WorkflowVersionID is the version identifier of the executed workflow.
	WorkflowVersionID string `json:"workflowVersionId,omitempty"`
	// RetryOf is the identifier of the original execution if this is a retry.
	RetryOf FlexID `json:"retryOf,omitempty"`
	// RetrySuccessId is the identifier of the successful retry execution, if any.
	RetrySuccessID FlexID `json:"retrySuccessId,omitempty"`
	// StoredAt indicates where execution data is stored ("db", "fs", "s3", "az").
	StoredAt string `json:"storedAt,omitempty"`
	// Data holds execution run data and redaction metadata when includeData is true.
	Data *ExecutionData `json:"data,omitempty"`
	// DataTooLargeToDisplay reports whether execution data exceeded display limits.
	DataTooLargeToDisplay bool `json:"dataTooLargeToDisplay,omitempty"`
	// CustomData holds custom execution metadata key-value pairs.
	CustomData json.RawMessage `json:"customData,omitempty"`
	// WorkflowData holds the workflow snapshot associated with the execution.
	WorkflowData json.RawMessage `json:"workflowData,omitempty"`
	// Annotation holds execution annotation metadata (vote and tags).
	Annotation *ExecutionAnnotation `json:"annotation,omitempty"`
	// TracingContext holds distributed tracing context headers, when present.
	TracingContext *ExecutionTracingContext `json:"tracingContext,omitempty"`
	// DeduplicationKey is the execution deduplication key, if set.
	DeduplicationKey string `json:"deduplicationKey,omitempty"`
	// BinaryDataSizeBytes is the size in bytes of binary data stored for this execution.
	BinaryDataSizeBytes int64 `json:"binaryDataSizeBytes,omitempty"`
	// JSONSizeBytes is the size in bytes of JSON data stored for this execution.
	JSONSizeBytes int64 `json:"jsonSizeBytes,omitempty"`
	// UsedPrivateCredentials reports whether private credentials were used.
	UsedPrivateCredentials bool `json:"usedPrivateCredentials,omitempty"`
	// CreatedAt is the timestamp when the execution record was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// StartedAt is the timestamp when the execution began.
	StartedAt *time.Time `json:"startedAt,omitempty"`
	// StoppedAt is the timestamp when the execution stopped.
	StoppedAt *time.Time `json:"stoppedAt,omitempty"`
	// WaitTill is the timestamp until which a waiting execution is paused.
	WaitTill *time.Time `json:"waitTill,omitempty"`
	// DeletedAt is the soft-deletion timestamp, if any.
	DeletedAt *time.Time `json:"deletedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes an [Execution] while preserving unknown fields in Extra.
func (e *Execution) UnmarshalJSON(data []byte) error {
	type alias Execution
	return unmarshalWithExtra(data, (*alias)(e), &e.Extra)
}

// MarshalJSON encodes an [Execution] including any unknown fields in Extra.
func (e Execution) MarshalJSON() ([]byte, error) {
	type alias Execution
	return marshalWithExtra(alias(e), e.Extra)
}

// ExecutionData holds execution run payload details and redaction metadata.
type ExecutionData struct {
	// RedactionInfo describes whether execution data was redacted.
	RedactionInfo *ExecutionRedactionInfo `json:"redactionInfo,omitempty"`
}

// ExecutionRedactionInfo describes execution data redaction status.
type ExecutionRedactionInfo struct {
	// CanReveal reports whether the caller may request unredacted data.
	CanReveal bool `json:"canReveal,omitempty"`
	// IsRedacted reports whether the returned execution data is redacted.
	IsRedacted bool `json:"isRedacted,omitempty"`
	// Reason explains why execution data was redacted.
	Reason string `json:"reason,omitempty"`
}

// ExecutionTracingContext holds W3C trace context attached to an execution.
type ExecutionTracingContext struct {
	// Traceparent is the W3C traceparent header value.
	Traceparent string `json:"traceparent"`
	// Tracestate is the optional W3C tracestate header value.
	Tracestate string `json:"tracestate,omitempty"`
}

// ExecutionAnnotation holds user evaluation annotations on an execution.
type ExecutionAnnotation struct {
	// ID is the unique annotation identifier.
	ID int64 `json:"id"`
	// Vote is the user vote ("up" or "down"), if any.
	Vote string `json:"vote,omitempty"`
	// Tags holds annotation tags.
	Tags []Tag `json:"tags,omitempty"`
}

// ExecutionListOptions configures filtering and pagination for
// [ExecutionsService.List] and [ExecutionsService.All].
type ExecutionListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// IncludeData includes full node execution data when true. Defaults to false
	// on the server because payloads can be large.
	IncludeData *bool
	// IgnoreDataSizeLimit bypasses the execution payload size cap when true.
	IgnoreDataSizeLimit *bool
	// RedactExecutionData controls whether execution data is redacted.
	RedactExecutionData *bool
	// Status filters executions by status.
	Status ExecutionStatus
	// WorkflowID filters executions belonging to a specific workflow.
	WorkflowID string
	// ProjectID filters executions belonging to a specific project.
	ProjectID string
	// StartedAfter filters executions started after this timestamp (RFC 3339).
	StartedAfter *time.Time
	// StartedBefore filters executions started before this timestamp (RFC 3339).
	StartedBefore *time.Time
}

// toQuery converts ExecutionListOptions into URL query parameters.
func (o ExecutionListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if v, ok := formatQueryBool(o.IncludeData); ok {
		q.Set("includeData", v)
	}
	if v, ok := formatQueryBool(o.IgnoreDataSizeLimit); ok {
		q.Set("ignoreDataSizeLimit", v)
	}
	if v, ok := formatQueryBool(o.RedactExecutionData); ok {
		q.Set("redactExecutionData", v)
	}
	if o.Status != "" {
		q.Set("status", string(o.Status))
	}
	if o.WorkflowID != "" {
		q.Set("workflowId", o.WorkflowID)
	}
	if o.ProjectID != "" {
		q.Set("projectId", o.ProjectID)
	}
	if o.StartedAfter != nil {
		q.Set("startedAfter", o.StartedAfter.UTC().Format(time.RFC3339))
	}
	if o.StartedBefore != nil {
		q.Set("startedBefore", o.StartedBefore.UTC().Format(time.RFC3339))
	}
	return q
}

// ExecutionGetOptions configures [ExecutionsService.Get].
type ExecutionGetOptions struct {
	// IncludeData includes full node execution data when true.
	IncludeData *bool
	// IgnoreDataSizeLimit bypasses the execution payload size cap when true.
	IgnoreDataSizeLimit *bool
	// RedactExecutionData controls whether execution data is redacted.
	RedactExecutionData *bool
}

// toQuery converts ExecutionGetOptions into URL query parameters.
func (o ExecutionGetOptions) toQuery() url.Values {
	q := url.Values{}
	if v, ok := formatQueryBool(o.IncludeData); ok {
		q.Set("includeData", v)
	}
	if v, ok := formatQueryBool(o.IgnoreDataSizeLimit); ok {
		q.Set("ignoreDataSizeLimit", v)
	}
	if v, ok := formatQueryBool(o.RedactExecutionData); ok {
		q.Set("redactExecutionData", v)
	}
	return q
}

// ExecutionRetryRequest configures [ExecutionsService.Retry].
type ExecutionRetryRequest struct {
	// LoadWorkflow reloads the latest workflow definition instead of the version
	// saved with the failed execution when true.
	LoadWorkflow *bool `json:"loadWorkflow,omitempty"`
}

// ExecutionStopManyRequest configures [ExecutionsService.StopMany].
type ExecutionStopManyRequest struct {
	// Status lists the execution statuses to stop ("queued", "running", "waiting").
	Status []ExecutionStatus `json:"status"`
	// WorkflowID optionally limits stopping to a single workflow.
	WorkflowID string `json:"workflowId,omitempty"`
	// StartedAfter optionally limits stopping to executions started after this time.
	StartedAfter *time.Time `json:"startedAfter,omitempty"`
	// StartedBefore optionally limits stopping to executions started before this time.
	StartedBefore *time.Time `json:"startedBefore,omitempty"`
}

// ExecutionStopManyResult is returned by [ExecutionsService.StopMany].
type ExecutionStopManyResult struct {
	// Stopped is the number of executions stopped.
	Stopped int `json:"stopped"`
}

// List returns a single page of workflow executions matching opts.
func (s *ExecutionsService) List(ctx context.Context, opts ExecutionListOptions) (Page[Execution], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[Execution]{}, nil, err
	}
	var out Page[Execution]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"executions"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// All returns an iterator over all workflow executions matching opts.
func (s *ExecutionsService) All(ctx context.Context, opts ExecutionListOptions) iter.Seq2[Execution, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Execution], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Get retrieves a single execution by ID.
func (s *ExecutionsService) Get(ctx context.Context, executionID string, opts ExecutionGetOptions) (*Execution, *Response, error) {
	var out Execution
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"executions", executionID}, opts.toQuery(), nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Delete permanently deletes an execution from history. This operation deletes
// data and is never retried automatically unless [WithIdempotencyKey] is
// supplied.
func (s *ExecutionsService) Delete(ctx context.Context, executionID string, opts ...CallOption) (*Execution, *Response, error) {
	var out Execution
	resp, err := s.client.doAPI(ctx, http.MethodDelete, []string{"executions", executionID}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Retry re-executes a failed execution. Because this triggers a workflow
// execution, it is never retried automatically unless [WithIdempotencyKey] is
// supplied.
func (s *ExecutionsService) Retry(ctx context.Context, executionID string, in *ExecutionRetryRequest, opts ...CallOption) (*Execution, *Response, error) {
	var body any
	if in != nil {
		body = *in
	}
	var out Execution
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"executions", executionID, "retry"}, nil, body, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Stop stops a running or waiting execution. This operation interrupts a live
// execution and is never retried automatically unless [WithIdempotencyKey] is
// supplied.
func (s *ExecutionsService) Stop(ctx context.Context, executionID string, opts ...CallOption) (*Execution, *Response, error) {
	var out Execution
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"executions", executionID, "stop"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// StopMany stops multiple running, queued, or waiting executions matching in.
// This operation interrupts live executions and is never retried automatically
// unless [WithIdempotencyKey] is supplied.
func (s *ExecutionsService) StopMany(ctx context.Context, in ExecutionStopManyRequest, opts ...CallOption) (*ExecutionStopManyResult, *Response, error) {
	var out ExecutionStopManyResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"executions", "stop"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetTags returns all tags attached to an execution.
func (s *ExecutionsService) GetTags(ctx context.Context, executionID string) ([]Tag, *Response, error) {
	var out []Tag
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"executions", executionID, "tags"}, nil, nil, &out)
	return out, resp, err
}

// UpdateTags replaces the tags attached to an execution.
func (s *ExecutionsService) UpdateTags(ctx context.Context, executionID string, tags []TagRef, opts ...CallOption) ([]Tag, *Response, error) {
	var out []Tag
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"executions", executionID, "tags"}, nil, tags, &out, opts...)
	return out, resp, err
}
