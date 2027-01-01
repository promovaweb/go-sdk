package clickup

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// AuditLogsService provides operations for ClickUp AuditLogs endpoints.
type AuditLogsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// AuditLogsQueryRequestFilter represents a ClickUp API AuditLogs object.
type AuditLogsQueryRequestFilter struct {
	// UserID: The IDs of the users whose events to return.
	UserID []string `json:"userId,omitempty"`
	// EventType: The types of events to return.
	EventType []string `json:"eventType,omitempty"`
	// EventStatus: The statuses of events to return.
	EventStatus []string `json:"eventStatus,omitempty"`
	// StartTime: Only return events that started at or after this time, in Unix epoch milliseconds. A time older than the Workspace's ...
	StartTime *int64 `json:"startTime,omitempty"`
	// EndTime: Only return events that started at or before this time, in Unix epoch milliseconds.
	EndTime *int64 `json:"endTime,omitempty"`
}

// AuditLogsQueryRequest represents a ClickUp API AuditLogs object.
type AuditLogsQueryRequest struct {
	// Filter: The criteria to filter logs by.
	Filter AuditLogsQueryRequestFilter `json:"filter,omitzero"`
	// Applicability: The type of logs to return. Most use cases use `auth-and-security`.
	Applicability *string `json:"applicability,omitempty"`
}

// AuditLogsQueryResponseDataItem represents a ClickUp API AuditLogs object.
type AuditLogsQueryResponseDataItem struct {
	// AppName: Name of the ClickUp application or service that emitted the event.
	AppName string `json:"appName,omitempty"`
	// AuditEventID: Unique identifier of the audit log event.
	AuditEventID string `json:"auditEventId,omitempty"`
	// AutomationID: Identifier of the automation associated with the event, if any.
	AutomationID string `json:"automationId,omitempty"`
	// AutomationName: Name of the automation associated with the event, if any.
	AutomationName string `json:"automationName,omitempty"`
	// EndTime: Time the event ended.
	EndTime string `json:"endTime,omitempty"`
	// EndTimestamp: Time the event ended, in epoch milliseconds.
	EndTimestamp float64 `json:"endTimestamp,omitempty"`
	// EntityID: Identifier of the entity the event relates to, if any.
	EntityID string `json:"entityId,omitempty"`
	// EntityName: Name of the entity the event relates to, if any.
	EntityName string `json:"entityName,omitempty"`
	// ErrorMessage: Error message for failed events, if any.
	ErrorMessage string `json:"errorMessage,omitempty"`
	// EventData: Free-form event-specific payload per audit event type; see https://developer.clickup.com/reference/queryauditlog.
	EventData json.RawMessage `json:"eventData,omitempty"`
	// EventStatus: Status of the event.
	EventStatus string `json:"eventStatus,omitempty"`
	// EventType: Type of the event.
	EventType string `json:"eventType,omitempty"`
	// LogType: Internal audit log type discriminator.
	LogType float64 `json:"logType,omitempty"`
	// PartitionKey: Internal retention partition key.
	PartitionKey float64 `json:"partitionKey,omitempty"`
	// StartTime: Time the event started. Pagination is anchored to this value.
	StartTime string `json:"startTime,omitempty"`
	// StartTimestamp: Time the event started, in epoch milliseconds.
	StartTimestamp float64 `json:"startTimestamp,omitempty"`
	// TaskID: Identifier of the task the event relates to, if any.
	TaskID string `json:"taskId,omitempty"`
	// TaskName: Name of the task the event relates to, if any.
	TaskName string `json:"taskName,omitempty"`
	// Title: Title of the event, if any.
	Title string `json:"title,omitempty"`
	// TraceID: Identifier of the trace the event belongs to.
	TraceID string `json:"traceId,omitempty"`
	// TraceSummaryID: Identifier of the trace summary the event belongs to, if any.
	TraceSummaryID string `json:"traceSummaryId,omitempty"`
	// TriggerUserID: ID of the user that triggered the event, if different from the actor.
	TriggerUserID float64 `json:"triggerUserId,omitempty"`
	// UserID: ID of the user that performed the action.
	UserID float64 `json:"userId,omitempty"`
	// UserType: Internal type of the acting user.
	UserType float64 `json:"userType,omitempty"`
	// VisibilityLevel: Internal visibility level of the event.
	VisibilityLevel float64 `json:"visibilityLevel,omitempty"`
	// WorkspaceID: ID of the Workspace the event belongs to.
	WorkspaceID float64 `json:"workspaceId,omitempty"`
}

// AuditLogsQueryResponse represents a ClickUp API AuditLogs object.
type AuditLogsQueryResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []AuditLogsQueryResponseDataItem `json:"data,omitempty"`
}

// AuditLogsQueryOptions holds optional query parameters for [AuditLogsService.Query].
type AuditLogsQueryOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *AuditLogsQueryOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	return q
}

// Query calls POST /api/v3/workspaces/{workspace_id}/auditlogs (Query Workspace-level audit logs).
// Plan requirement: requires ClickUp Enterprise plan.
func (s *AuditLogsService) Query(ctx context.Context, workspaceID string, req AuditLogsQueryRequest, opts *AuditLogsQueryOptions) (AuditLogsQueryResponse, *Response, error) {
	q := opts.toQuery()
	var out AuditLogsQueryResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("workspaces", workspaceID, "auditlogs"),
		query:        q,
		body:         req,
	}, &out)
	return out, resp, err
}
