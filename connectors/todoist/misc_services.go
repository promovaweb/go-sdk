package todoist

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ActivityService provides access to Todoist API v1 activity logs
// (GET /api/v1/activities).
type ActivityService struct {
	// client is the parent Todoist API client.
	client *Client
}

// ActivityEvent represents a single entry from the Todoist activity log
// (ActivityEvents).
type ActivityEvent struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the numeric event identifier, if present.
	ID *int64 `json:"id,omitempty"`
	// ObjectType is "project", "item", "note", or "section".
	ObjectType string `json:"object_type"`
	// ObjectID is the affected object's ID.
	ObjectID string `json:"object_id"`
	// EventType is the action name (for example, "added", "completed").
	EventType string `json:"event_type"`
	// EventDate is the RFC 3339 event timestamp.
	EventDate string `json:"event_date"`
	// ParentProjectID is the parent project ID, if applicable.
	ParentProjectID string `json:"parent_project_id,omitempty"`
	// ParentItemID is the parent task ID, if applicable.
	ParentItemID string `json:"parent_item_id,omitempty"`
	// InitiatorID is the user ID that triggered the event, if any.
	InitiatorID string `json:"initiator_id,omitempty"`
	// ExtraDataID is the extra data record ID, if any.
	ExtraDataID *int64 `json:"extra_data_id,omitempty"`
	// ExtraData holds event-specific extra JSON fields.
	ExtraData json.RawMessage `json:"extra_data,omitempty"`
}

// UnmarshalJSON decodes an [ActivityEvent] while preserving unknown fields.
func (a *ActivityEvent) UnmarshalJSON(data []byte) error {
	type alias ActivityEvent
	return unmarshalWithUnknown(data, (*alias)(a), &a.ExtraFields)
}

// MarshalJSON encodes a while preserving any unknown JSON fields.
func (a ActivityEvent) MarshalJSON() ([]byte, error) {
	type alias ActivityEvent
	return marshalWithUnknown(alias(a), a.ExtraFields)
}

// ActivityListOptions configures [ActivityService.List] and
// [ActivityService.All].
type ActivityListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// ObjectType filters by object type ("project", "item", "note", "section",
	// or negated forms "!project", etc.).
	ObjectType string
	// ObjectID filters by affected object ID.
	ObjectID string
	// ParentProjectID filters by parent project ID.
	ParentProjectID string
	// ParentItemID filters by parent task ID.
	ParentItemID string
	// IncludeParentObject includes parent object events when true.
	IncludeParentObject *bool
	// IncludeChildObjects includes child object events when true.
	IncludeChildObjects *bool
	// InitiatorID filters by initiating user ID.
	InitiatorID string
	// InitiatorIDNull filters events with null initiator_id when true.
	InitiatorIDNull *bool
	// EventType filters by event type name.
	EventType string
	// EnsureLastState ensures last state metadata is included when true.
	EnsureLastState *bool
	// ObjectEventTypes filters by combined object:event types.
	ObjectEventTypes string
	// WorkspaceID filters by workspace ID (or "null" for personal events).
	WorkspaceID string
	// AnnotateNotes annotates note events when true.
	AnnotateNotes *bool
	// AnnotateParents annotates parent objects when true.
	AnnotateParents *bool
	// DateFrom is the inclusive start date/time filter.
	DateFrom string
	// DateTo is the inclusive end date/time filter.
	DateTo string
}

// toQuery encodes o into URL query parameters.
func (o ActivityListOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyQuery(q)
	setIfNonEmpty(q, "object_type", o.ObjectType)
	setIfNonEmpty(q, "object_id", o.ObjectID)
	setIfNonEmpty(q, "parent_project_id", o.ParentProjectID)
	setIfNonEmpty(q, "parent_item_id", o.ParentItemID)
	setBoolPtr(q, "include_parent_object", o.IncludeParentObject)
	setBoolPtr(q, "include_child_objects", o.IncludeChildObjects)
	setIfNonEmpty(q, "initiator_id", o.InitiatorID)
	setBoolPtr(q, "initiator_id_null", o.InitiatorIDNull)
	setIfNonEmpty(q, "event_type", o.EventType)
	setBoolPtr(q, "ensure_last_state", o.EnsureLastState)
	setIfNonEmpty(q, "object_event_types", o.ObjectEventTypes)
	setIfNonEmpty(q, "workspace_id", o.WorkspaceID)
	setBoolPtr(q, "annotate_notes", o.AnnotateNotes)
	setBoolPtr(q, "annotate_parents", o.AnnotateParents)
	setIfNonEmpty(q, "date_from", o.DateFrom)
	setIfNonEmpty(q, "date_to", o.DateTo)
	return q
}

// setIfNonEmpty sets q[key] = val when val is non-empty.
func setIfNonEmpty(q url.Values, key, val string) {
	if val != "" {
		q.Set(key, val)
	}
}

// setBoolPtr sets q[key] to "true" or "false" when b is non-nil.
func setBoolPtr(q url.Values, key string, b *bool) {
	if b != nil {
		q.Set(key, strconv.FormatBool(*b))
	}
}

// List returns a single page of activity log events (GET /api/v1/activities).
func (s *ActivityService) List(ctx context.Context, opts ActivityListOptions) (Page[ActivityEvent], *Response, error) {
	var page Page[ActivityEvent]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "activities"},
		query:        opts.toQuery(),
	}, &page)
	return page, resp, err
}

// All iterates over every activity event matching opts across all pages.
func (s *ActivityService) All(ctx context.Context, opts ActivityListOptions) iter.Seq2[ActivityEvent, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[ActivityEvent], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// BackupsService provides access to Todoist API v1 backup endpoints
// (GET /api/v1/backups and GET /api/v1/backups/download).
type BackupsService struct {
	// client is the parent Todoist API client.
	client *Client
}

// Backup represents a downloadable Todoist account backup entry.
type Backup struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Version is the backup timestamp version string.
	Version string `json:"version"`
	// URL is the backup file download URL.
	URL string `json:"url"`
}

// UnmarshalJSON decodes a [Backup] while preserving unknown JSON fields.
func (b *Backup) UnmarshalJSON(data []byte) error {
	type alias Backup
	return unmarshalWithUnknown(data, (*alias)(b), &b.ExtraFields)
}

// MarshalJSON encodes b while preserving any unknown JSON fields.
func (b Backup) MarshalJSON() ([]byte, error) {
	type alias Backup
	return marshalWithUnknown(alias(b), b.ExtraFields)
}

// BackupListOptions configures [BackupsService.List].
type BackupListOptions struct {
	// MFAToken is an optional MFA verification token wrapped in [Secret].
	MFAToken Secret
}

// List returns available account backups (GET /api/v1/backups).
func (s *BackupsService) List(ctx context.Context, opts BackupListOptions) ([]Backup, *Response, error) {
	var q url.Values
	var secrets []Secret
	if !opts.MFAToken.IsZero() {
		q = url.Values{"mfa_token": []string{opts.MFAToken.Reveal()}}
		secrets = []Secret{opts.MFAToken}
	}
	var out []Backup
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "backups"},
		query:        q,
		secrets:      secrets,
	}, &out)
	return out, resp, err
}

// Download streams a backup archive file (GET /api/v1/backups/download).
// The returned [*DownloadStream] is bounded by [WithIdleTimeout] and optional
// [DownloadOptions.MaxBytes]; callers must close it when finished.
func (s *BackupsService) Download(ctx context.Context, file string, opts ...DownloadOptions) (*DownloadStream, *Response, error) {
	if strings.TrimSpace(file) == "" {
		return nil, nil, errors.New("todoist: backup file parameter is required")
	}
	var dopt DownloadOptions
	if len(opts) > 0 {
		dopt = opts[0]
	}
	return s.client.doStreamDownload(
		ctx,
		[]string{"api", "v1", "backups", "download"},
		url.Values{"file": []string{file}},
		"*/*",
		dopt,
	)
}

// FiltersService provides access to Todoist API v1 REST filter endpoints
// (DELETE /api/v1/filters/{filter_id}). Creating, listing, and updating
// filters are performed through [SyncService].
type FiltersService struct {
	// client is the parent Todoist API client.
	client *Client
}

// Delete permanently deletes a filter (DELETE /api/v1/filters/{filter_id}).
//
// Destructive operation: permanently deletes data and never retries
// automatically after failure.
func (s *FiltersService) Delete(ctx context.Context, filterID string) (*Response, error) {
	if err := validatePathSegment(filterID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "filters", filterID},
	}, nil)
}

// IDsService provides access to Todoist API v1 legacy ID mapping translation
// (GET /api/v1/id_mappings/{obj_name}/{obj_ids}).
type IDsService struct {
	// client is the parent Todoist API client.
	client *Client
}

// IDMappingObject identifies the resource type for [IDsService.Mappings].
type IDMappingObject string

// Supported object names for legacy ID mapping translation.
const (
	// IDMappingObjectProjects translates project IDs.
	IDMappingObjectProjects IDMappingObject = "projects"
	// IDMappingObjectSections translates section IDs.
	IDMappingObjectSections IDMappingObject = "sections"
	// IDMappingObjectTasks translates task IDs.
	IDMappingObjectTasks IDMappingObject = "tasks"
	// IDMappingObjectComments translates comment IDs.
	IDMappingObjectComments IDMappingObject = "comments"
	// IDMappingObjectReminders translates reminder IDs.
	IDMappingObjectReminders IDMappingObject = "reminders"
	// IDMappingObjectLocationReminders translates location reminder IDs.
	IDMappingObjectLocationReminders IDMappingObject = "location_reminders"
)

// IDMapping pairs a legacy numeric ID with its opaque API v1 ID.
type IDMapping struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// OldID is the legacy numeric ID string, if found.
	OldID string `json:"old_id,omitempty"`
	// NewID is the opaque API v1 base32 ID string, if found.
	NewID string `json:"new_id,omitempty"`
}

// UnmarshalJSON decodes an [IDMapping] while preserving unknown JSON fields.
func (m *IDMapping) UnmarshalJSON(data []byte) error {
	type alias IDMapping
	return unmarshalWithUnknown(data, (*alias)(m), &m.ExtraFields)
}

// MarshalJSON encodes m while preserving any unknown JSON fields.
func (m IDMapping) MarshalJSON() ([]byte, error) {
	type alias IDMapping
	return marshalWithUnknown(alias(m), m.ExtraFields)
}

// Mappings translates up to 100 legacy numeric IDs to opaque API v1 IDs
// (GET /api/v1/id_mappings/{obj_name}/{obj_ids}).
func (s *IDsService) Mappings(ctx context.Context, objName IDMappingObject, objIDs []string) ([]IDMapping, *Response, error) {
	if err := validatePathSegment(string(objName)); err != nil {
		return nil, nil, err
	}
	if len(objIDs) == 0 {
		return nil, nil, errors.New("todoist: obj_ids must not be empty")
	}
	if len(objIDs) > 100 {
		return nil, nil, errors.New("todoist: obj_ids must contain at most 100 IDs")
	}
	joined := strings.Join(objIDs, ",")
	if err := validatePathSegment(joined); err != nil {
		return nil, nil, err
	}
	var out []IDMapping
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "id_mappings", string(objName), joined},
	}, &out)
	return out, resp, err
}

// EmailsService provides access to Todoist API v1 forwarding email endpoints
// (PUT /api/v1/emails and DELETE /api/v1/emails).
type EmailsService struct {
	// client is the parent Todoist API client.
	client *Client
}

// EmailObjectType identifies the target resource for email forwarding.
type EmailObjectType string

// Supported email forwarding object types.
const (
	// EmailObjectTypeProject forwards emails as tasks in a project.
	EmailObjectTypeProject EmailObjectType = "project"
	// EmailObjectTypeProjectComments forwards emails as project comments.
	EmailObjectTypeProjectComments EmailObjectType = "project_comments"
	// EmailObjectTypeTask forwards emails as comments on a task.
	EmailObjectTypeTask EmailObjectType = "task"
)

// EmailRequest is the request body for [EmailsService.GetOrCreate].
type EmailRequest struct {
	// ObjType is "project", "project_comments", or "task" (required).
	ObjType EmailObjectType `json:"obj_type"`
	// ObjID is the target project or task ID (required).
	ObjID string `json:"obj_id"`
}

// EmailResponse is returned by [EmailsService.GetOrCreate].
type EmailResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Email is the forwarding email address.
	Email string `json:"email"`
}

// UnmarshalJSON decodes an [EmailResponse] while preserving unknown fields.
func (e *EmailResponse) UnmarshalJSON(data []byte) error {
	type alias EmailResponse
	return unmarshalWithUnknown(data, (*alias)(e), &e.ExtraFields)
}

// MarshalJSON encodes e while preserving any unknown JSON fields.
func (e EmailResponse) MarshalJSON() ([]byte, error) {
	type alias EmailResponse
	return marshalWithUnknown(alias(e), e.ExtraFields)
}

// StatusOKResponse is returned by endpoints responding with {"status": "ok"}.
type StatusOKResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Status is "ok".
	Status string `json:"status"`
}

// UnmarshalJSON decodes a [StatusOKResponse] while preserving unknown fields.
func (s *StatusOKResponse) UnmarshalJSON(data []byte) error {
	type alias StatusOKResponse
	return unmarshalWithUnknown(data, (*alias)(s), &s.ExtraFields)
}

// MarshalJSON encodes s while preserving any unknown JSON fields.
func (s StatusOKResponse) MarshalJSON() ([]byte, error) {
	type alias StatusOKResponse
	return marshalWithUnknown(alias(s), s.ExtraFields)
}

// GetOrCreate retrieves or creates a forwarding email address for a project or
// task (PUT /api/v1/emails). Never retries automatically.
func (s *EmailsService) GetOrCreate(ctx context.Context, params EmailRequest) (EmailResponse, *Response, error) {
	if params.ObjType == "" || strings.TrimSpace(params.ObjID) == "" {
		return EmailResponse{}, nil, errors.New("todoist: obj_type and obj_id are required")
	}
	var out EmailResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"api", "v1", "emails"},
		body:         params,
	}, &out)
	return out, resp, err
}

// Disable disables email forwarding for a project or task (DELETE /api/v1/emails).
//
// Destructive operation: disables the forwarding address and never retries
// automatically after failure.
func (s *EmailsService) Disable(ctx context.Context, objType EmailObjectType, objID string) (StatusOKResponse, *Response, error) {
	if objType == "" || strings.TrimSpace(objID) == "" {
		return StatusOKResponse{}, nil, errors.New("todoist: obj_type and obj_id are required")
	}
	var out StatusOKResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "emails"},
		query: url.Values{
			"obj_type": []string{string(objType)},
			"obj_id":   []string{objID},
		},
	}, &out)
	return out, resp, err
}
