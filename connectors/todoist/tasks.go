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

// TasksService provides access to all 12 Todoist API v1 task endpoints.
type TasksService struct {
	// client is the parent Todoist API client.
	client *Client
}

// ActorType identifies the kind of actor in a task or comment attribution entry.
type ActorType string

// Supported Todoist attribution actor types.
const (
	// ActorTypeUser indicates a human Todoist user.
	ActorTypeUser ActorType = "user"
	// ActorTypeAgent indicates an AI agent actor.
	ActorTypeAgent ActorType = "agent"
	// ActorTypeIntegration indicates a third-party integration actor.
	ActorTypeIntegration ActorType = "integration"
)

// AttributionCard identifies an actor or principal in an [AttributionEntry].
type AttributionCard struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the unique identifier of the actor or principal.
	ID string `json:"id"`
	// Type is the kind of actor ("user", "agent", or "integration").
	Type ActorType `json:"type"`
	// Name is the display name of the actor or principal, if available.
	Name string `json:"name,omitempty"`
	// AvatarURL is the avatar URL of the actor or principal, if available.
	AvatarURL string `json:"avatar_url,omitempty"`
}

// UnmarshalJSON decodes an [AttributionCard] while preserving unknown fields.
func (a *AttributionCard) UnmarshalJSON(data []byte) error {
	type alias AttributionCard
	return unmarshalWithUnknown(data, (*alias)(a), &a.ExtraFields)
}

// MarshalJSON encodes a while preserving any unknown JSON fields.
func (a AttributionCard) MarshalJSON() ([]byte, error) {
	type alias AttributionCard
	return marshalWithUnknown(alias(a), a.ExtraFields)
}

// AttributionEntry pairs an actor with the principal on whose behalf the
// action was performed.
type AttributionEntry struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Actor is the entity that performed the action.
	Actor AttributionCard `json:"actor"`
	// Principal is the user or account on whose behalf the action occurred.
	Principal AttributionCard `json:"principal"`
}

// UnmarshalJSON decodes an [AttributionEntry] while preserving unknown fields.
func (a *AttributionEntry) UnmarshalJSON(data []byte) error {
	type alias AttributionEntry
	return unmarshalWithUnknown(data, (*alias)(a), &a.ExtraFields)
}

// MarshalJSON encodes a while preserving any unknown JSON fields.
func (a AttributionEntry) MarshalJSON() ([]byte, error) {
	type alias AttributionEntry
	return marshalWithUnknown(alias(a), a.ExtraFields)
}

// Task represents a Todoist task returned by API v1 endpoints (ItemSyncView).
type Task struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 task identifier.
	ID string `json:"id"`
	// UserID is the identifier of the user who owns the task.
	UserID string `json:"user_id"`
	// ProjectID is the identifier of the project containing the task.
	ProjectID string `json:"project_id"`
	// SectionID is the identifier of the section containing the task, if any.
	SectionID string `json:"section_id,omitempty"`
	// ParentID is the identifier of the parent task, if this is a subtask.
	ParentID string `json:"parent_id,omitempty"`
	// Content is the task title (supports Markdown links).
	Content string `json:"content"`
	// Description is the extended task description.
	Description string `json:"description"`
	// Priority is the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
	Priority Priority `json:"priority"`
	// Labels lists the label names attached to the task.
	Labels []string `json:"labels"`
	// Due holds the due date in one of Todoist's three formats, if set.
	Due *Due `json:"due,omitempty"`
	// Deadline holds the fixed target deadline date, if set.
	Deadline *Deadline `json:"deadline,omitempty"`
	// Duration holds the estimated task duration, if set.
	Duration *Duration `json:"duration,omitempty"`
	// Checked reports whether the task is completed.
	Checked bool `json:"checked"`
	// ChildOrder is the position among sibling tasks.
	ChildOrder int `json:"child_order"`
	// DayOrder is the position in the Today view.
	DayOrder int `json:"day_order"`
	// OrderKey is the fractional indexing sort key, if present.
	OrderKey string `json:"order_key,omitempty"`
	// IsCollapsed reports whether subtasks are collapsed in the UI.
	IsCollapsed bool `json:"is_collapsed"`
	// IsDeleted reports whether the task has been deleted.
	IsDeleted bool `json:"is_deleted"`
	// NoteCount is the number of comments on the task.
	NoteCount int `json:"note_count"`
	// CompletedCount is the number of times a recurring task was completed.
	CompletedCount int `json:"completed_count"`
	// PostponedCount is the number of times the task was postponed.
	PostponedCount int `json:"postponed_count"`
	// AddedAt is the RFC 3339 creation timestamp.
	AddedAt string `json:"added_at,omitempty"`
	// UpdatedAt is the RFC 3339 last update timestamp.
	UpdatedAt string `json:"updated_at,omitempty"`
	// CompletedAt is the RFC 3339 completion timestamp, if completed.
	CompletedAt string `json:"completed_at,omitempty"`
	// AddedByUID is the user ID that created the task.
	AddedByUID string `json:"added_by_uid,omitempty"`
	// AssignedByUID is the user ID that assigned the task.
	AssignedByUID string `json:"assigned_by_uid,omitempty"`
	// ResponsibleUID is the user ID assigned to complete the task.
	ResponsibleUID string `json:"responsible_uid,omitempty"`
	// CompletedByUID is the user ID that completed the task.
	CompletedByUID string `json:"completed_by_uid,omitempty"`
	// Attribution maps event types to actor/principal attribution entries.
	Attribution map[string]AttributionEntry `json:"attribution,omitempty"`
}

// UnmarshalJSON decodes a [Task] while preserving unknown JSON fields.
func (t *Task) UnmarshalJSON(data []byte) error {
	type alias Task
	return unmarshalWithUnknown(data, (*alias)(t), &t.ExtraFields)
}

// MarshalJSON encodes t while preserving any unknown JSON fields.
func (t Task) MarshalJSON() ([]byte, error) {
	type alias Task
	return marshalWithUnknown(alias(t), t.ExtraFields)
}

// TaskListOptions configures filtering and pagination for [TasksService.List]
// and [TasksService.All].
type TaskListOptions struct {
	// ListOptions controls cursor pagination (limit up to 200 and cursor).
	ListOptions
	// ProjectID filters tasks by project ID.
	ProjectID string
	// SectionID filters tasks by section ID.
	SectionID string
	// ParentID filters subtasks by parent task ID.
	ParentID string
	// Label filters tasks by label name.
	Label string
	// IDs filters tasks to a specific list of task IDs (comma-joined in query).
	IDs []string
}

// toQuery encodes o into URL query parameters.
func (o TaskListOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyQuery(q)
	if o.ProjectID != "" {
		q.Set("project_id", o.ProjectID)
	}
	if o.SectionID != "" {
		q.Set("section_id", o.SectionID)
	}
	if o.ParentID != "" {
		q.Set("parent_id", o.ParentID)
	}
	if o.Label != "" {
		q.Set("label", o.Label)
	}
	if len(o.IDs) > 0 {
		q.Set("ids", strings.Join(o.IDs, ","))
	}
	return q
}

// TaskGetOptions configures optional query parameters for [TasksService.Get].
type TaskGetOptions struct {
	// PublicKey is an optional public sharing key for public project tasks.
	PublicKey string
}

// TaskCreate is the request body for [TasksService.Create] (POST /api/v1/tasks).
type TaskCreate struct {
	// Content is the task title (required).
	Content string `json:"content"`
	// Description is the optional task description.
	Description string `json:"description,omitempty"`
	// ProjectID places the task in a specific project (defaults to Inbox).
	ProjectID string `json:"project_id,omitempty"`
	// SectionID places the task in a specific section.
	SectionID string `json:"section_id,omitempty"`
	// ParentID makes this task a subtask of another task.
	ParentID string `json:"parent_id,omitempty"`
	// Order sets the non-zero task order.
	Order *int `json:"order,omitempty"`
	// Labels lists label names to attach.
	Labels []string `json:"labels,omitempty"`
	// Priority sets the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
	Priority *Priority `json:"priority,omitempty"`
	// AssigneeID assigns the task to a collaborator user ID.
	AssigneeID *int64 `json:"assignee_id,omitempty"`
	// DueString is a natural language due date (for example, "tomorrow at 12:00").
	DueString string `json:"due_string,omitempty"`
	// DueDate is a full-day due date in "YYYY-MM-DD" format.
	DueDate string `json:"due_date,omitempty"`
	// DueDatetime is a date-time due date in RFC 3339 or floating format.
	DueDatetime string `json:"due_datetime,omitempty"`
	// DueLang is the two-letter language code for parsing DueString.
	DueLang string `json:"due_lang,omitempty"`
	// DeadlineDate is the fixed deadline date in "YYYY-MM-DD" format.
	DeadlineDate string `json:"deadline_date,omitempty"`
	// Duration is the positive task duration amount.
	Duration *int `json:"duration,omitempty"`
	// DurationUnit is the unit for Duration ("minute" or "day").
	DurationUnit DurationUnit `json:"duration_unit,omitempty"`
}

// TaskUpdate is the request body for [TasksService.Update]
// (POST /api/v1/tasks/{task_id}). Optional fields use [Optional] so callers
// can distinguish omitted, explicit null (to clear a field), and a new value.
type TaskUpdate struct {
	// Content updates the task title.
	Content Optional[string] `json:"content,omitzero"`
	// Description updates or clears the task description.
	Description Optional[string] `json:"description,omitzero"`
	// Labels replaces the task's labels when non-nil.
	Labels []string `json:"labels,omitempty"`
	// Priority updates the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
	Priority Optional[Priority] `json:"priority,omitzero"`
	// AssigneeID updates or clears (with [Null]) the assigned collaborator ID.
	AssigneeID Optional[int64] `json:"assignee_id,omitzero"`
	// DueString sets a natural language due date or clears it with "no date".
	DueString Optional[string] `json:"due_string,omitzero"`
	// DueDate sets or clears (with [Null]) a full-day due date ("YYYY-MM-DD").
	DueDate Optional[string] `json:"due_date,omitzero"`
	// DueDatetime sets or clears (with [Null]) a date-time due date.
	DueDatetime Optional[string] `json:"due_datetime,omitzero"`
	// DueLang sets the two-letter language code for parsing DueString.
	DueLang Optional[string] `json:"due_lang,omitzero"`
	// DeadlineDate sets or clears (with [Null]) the deadline date ("YYYY-MM-DD").
	DeadlineDate Optional[string] `json:"deadline_date,omitzero"`
	// Duration sets or clears (with [Null]) the task duration amount.
	Duration Optional[int] `json:"duration,omitzero"`
	// DurationUnit sets or clears (with [Null]) the duration unit ("minute" or "day").
	DurationUnit Optional[DurationUnit] `json:"duration_unit,omitzero"`
	// ChildOrder updates the sibling order.
	ChildOrder *int `json:"child_order,omitempty"`
	// DayOrder updates the Today view order.
	DayOrder *int `json:"day_order,omitempty"`
	// IsCollapsed updates whether subtasks are collapsed.
	IsCollapsed Optional[bool] `json:"is_collapsed,omitzero"`
}

// TaskMove is the request body for [TasksService.Move]
// (POST /api/v1/tasks/{task_id}/move). Set exactly one destination field.
type TaskMove struct {
	// ProjectID moves the task to the root of this project.
	ProjectID string `json:"project_id,omitempty"`
	// SectionID moves the task into this section.
	SectionID string `json:"section_id,omitempty"`
	// ParentID makes the task a subtask of this parent task.
	ParentID string `json:"parent_id,omitempty"`
}

// TaskQuickAdd is the request body for [TasksService.QuickAdd]
// (POST /api/v1/tasks/quick).
type TaskQuickAdd struct {
	// Text is the natural language task input (required).
	Text string `json:"text"`
	// Note is an optional comment attached to the created task.
	Note string `json:"note,omitempty"`
	// Reminder is an optional natural language reminder string.
	Reminder string `json:"reminder,omitempty"`
	// AutoReminder automatically adds the user's default reminder when true.
	AutoReminder *bool `json:"auto_reminder,omitempty"`
	// Meta includes parser metadata in the response when true.
	Meta *bool `json:"meta,omitempty"`
}

// QuickAddResponse is the response returned by [TasksService.QuickAdd].
type QuickAddResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 task identifier.
	ID string `json:"id"`
	// UserID is the identifier of the user who owns the task.
	UserID string `json:"user_id"`
	// ProjectID is the identifier of the project containing the task.
	ProjectID string `json:"project_id"`
	// SectionID is the identifier of the section containing the task, if any.
	SectionID string `json:"section_id,omitempty"`
	// ParentID is the identifier of the parent task, if any.
	ParentID string `json:"parent_id,omitempty"`
	// Content is the parsed task title.
	Content string `json:"content"`
	// Description is the task description.
	Description string `json:"description"`
	// Priority is the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
	Priority Priority `json:"priority"`
	// Labels lists the parsed label names.
	Labels []string `json:"labels"`
	// Due holds the parsed due date, if any.
	Due *Due `json:"due,omitempty"`
	// Deadline holds the parsed deadline date, if any.
	Deadline *Deadline `json:"deadline,omitempty"`
	// Duration holds the parsed task duration, if any.
	Duration *Duration `json:"duration,omitempty"`
	// Checked reports whether the task is completed.
	Checked bool `json:"checked"`
	// ChildOrder is the sibling order.
	ChildOrder int `json:"child_order"`
	// DayOrder is the Today view order.
	DayOrder int `json:"day_order"`
	// OrderKey is the fractional indexing sort key, if present.
	OrderKey string `json:"order_key,omitempty"`
	// IsCollapsed reports whether subtasks are collapsed.
	IsCollapsed bool `json:"is_collapsed"`
	// IsDeleted reports whether the task is deleted.
	IsDeleted bool `json:"is_deleted"`
	// NoteCount is the number of comments on the task.
	NoteCount int `json:"note_count"`
	// CompletedCount is the number of times a recurring task was completed.
	CompletedCount int `json:"completed_count"`
	// PostponedCount is the number of times the task was postponed.
	PostponedCount int `json:"postponed_count"`
	// AddedAt is the RFC 3339 creation timestamp.
	AddedAt string `json:"added_at,omitempty"`
	// UpdatedAt is the RFC 3339 last update timestamp.
	UpdatedAt string `json:"updated_at,omitempty"`
	// CompletedAt is the RFC 3339 completion timestamp, if completed.
	CompletedAt string `json:"completed_at,omitempty"`
	// AddedByUID is the user ID that created the task.
	AddedByUID string `json:"added_by_uid,omitempty"`
	// AssignedByUID is the user ID that assigned the task.
	AssignedByUID string `json:"assigned_by_uid,omitempty"`
	// ResponsibleUID is the user ID assigned to complete the task.
	ResponsibleUID string `json:"responsible_uid,omitempty"`
	// CompletedByUID is the user ID that completed the task.
	CompletedByUID string `json:"completed_by_uid,omitempty"`
	// Attribution maps event types to attribution entries.
	Attribution map[string]AttributionEntry `json:"attribution,omitempty"`
	// Note holds the comment created alongside the task, when Note was provided.
	Note *Comment `json:"note,omitempty"`
	// Reminder holds the reminder created alongside the task, if any.
	Reminder *Reminder `json:"reminder,omitempty"`
	// Meta holds optional parser metadata returned when Meta=true.
	Meta json.RawMessage `json:"meta,omitempty"`
}

// UnmarshalJSON decodes a [QuickAddResponse] while preserving unknown fields.
func (q *QuickAddResponse) UnmarshalJSON(data []byte) error {
	type alias QuickAddResponse
	return unmarshalWithUnknown(data, (*alias)(q), &q.ExtraFields)
}

// MarshalJSON encodes q while preserving any unknown JSON fields.
func (q QuickAddResponse) MarshalJSON() ([]byte, error) {
	type alias QuickAddResponse
	return marshalWithUnknown(alias(q), q.ExtraFields)
}

// TaskFilterOptions configures [TasksService.Filter] and
// [TasksService.FilterAll] (GET /api/v1/tasks/filter).
type TaskFilterOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// Query is the Todoist filter query expression (required, e.g. "today | overdue").
	Query string
	// Lang is the optional two-letter language code for filter evaluation.
	Lang string
	// ProjectID optionally restricts results to a project.
	ProjectID string
	// SectionID optionally restricts results to a section.
	SectionID string
	// ParentID optionally restricts results to subtasks of a parent task.
	ParentID string
}

// toQuery encodes o into URL query parameters.
func (o TaskFilterOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyQuery(q)
	q.Set("query", o.Query)
	if o.Lang != "" {
		q.Set("lang", o.Lang)
	}
	if o.ProjectID != "" {
		q.Set("project_id", o.ProjectID)
	}
	if o.SectionID != "" {
		q.Set("section_id", o.SectionID)
	}
	if o.ParentID != "" {
		q.Set("parent_id", o.ParentID)
	}
	return q
}

// TaskCompletedOptions configures [TasksService.ListCompletedByCompletionDate]
// and [TasksService.ListCompletedByDueDate].
type TaskCompletedOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// Since is the inclusive start timestamp in RFC 3339 format (required).
	Since string
	// Until is the inclusive end timestamp in RFC 3339 format (required).
	Until string
	// WorkspaceID optionally restricts results to a workspace.
	WorkspaceID *int64
	// ProjectID optionally restricts results to a project.
	ProjectID string
	// SectionID optionally restricts results to a section.
	SectionID string
	// ParentID optionally restricts results to subtasks of a parent task.
	ParentID string
	// FilterQuery is an optional Todoist filter query.
	FilterQuery string
	// FilterLang is the optional language code for FilterQuery.
	FilterLang string
	// PublicKey is an optional public sharing key (supported by completion date endpoint).
	PublicKey string
}

// toQuery encodes o into URL query parameters.
func (o TaskCompletedOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyQuery(q)
	q.Set("since", o.Since)
	q.Set("until", o.Until)
	if o.WorkspaceID != nil {
		q.Set("workspace_id", strconv.FormatInt(*o.WorkspaceID, 10))
	}
	if o.ProjectID != "" {
		q.Set("project_id", o.ProjectID)
	}
	if o.SectionID != "" {
		q.Set("section_id", o.SectionID)
	}
	if o.ParentID != "" {
		q.Set("parent_id", o.ParentID)
	}
	if o.FilterQuery != "" {
		q.Set("filter_query", o.FilterQuery)
	}
	if o.FilterLang != "" {
		q.Set("filter_lang", o.FilterLang)
	}
	if o.PublicKey != "" {
		q.Set("public_key", o.PublicKey)
	}
	return q
}

// TasksCompletedResponse holds a page of completed tasks returned by
// [TasksService.ListCompletedByCompletionDate] and
// [TasksService.ListCompletedByDueDate].
type TasksCompletedResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Items contains the completed tasks in this page.
	Items []Task `json:"items"`
	// NextCursor is the opaque pagination cursor for the next page, if any.
	NextCursor string `json:"next_cursor,omitempty"`
}

// UnmarshalJSON decodes a [TasksCompletedResponse] while preserving unknown fields.
func (r *TasksCompletedResponse) UnmarshalJSON(data []byte) error {
	type alias TasksCompletedResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r TasksCompletedResponse) MarshalJSON() ([]byte, error) {
	type alias TasksCompletedResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// List returns a single page of active tasks matching opts (GET /api/v1/tasks).
func (s *TasksService) List(ctx context.Context, opts TaskListOptions) (Page[Task], *Response, error) {
	var page Page[Task]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "tasks"},
		query:        opts.toQuery(),
	}, &page)
	return page, resp, err
}

// All iterates over every active task matching opts across all pages.
func (s *TasksService) All(ctx context.Context, opts TaskListOptions) iter.Seq2[Task, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Task], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates a new task (POST /api/v1/tasks). This write operation never
// retries automatically on failure.
func (s *TasksService) Create(ctx context.Context, params TaskCreate) (Task, *Response, error) {
	if strings.TrimSpace(params.Content) == "" {
		return Task{}, nil, errors.New("todoist: task content is required")
	}
	var out Task
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "tasks"},
		body:         params,
	}, &out)
	return out, resp, err
}

// Get retrieves a single task by ID (GET /api/v1/tasks/{task_id}).
func (s *TasksService) Get(ctx context.Context, taskID string, opts ...TaskGetOptions) (Task, *Response, error) {
	if err := validatePathSegment(taskID); err != nil {
		return Task{}, nil, err
	}
	var q url.Values
	if len(opts) > 0 && opts[0].PublicKey != "" {
		q = url.Values{"public_key": []string{opts[0].PublicKey}}
	}
	var out Task
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "tasks", taskID},
		query:        q,
	}, &out)
	return out, resp, err
}

// Update modifies an existing task (POST /api/v1/tasks/{task_id}). Todoist API
// v1 uses POST for updates; this write operation never retries automatically.
func (s *TasksService) Update(ctx context.Context, taskID string, params TaskUpdate) (Task, *Response, error) {
	if err := validatePathSegment(taskID); err != nil {
		return Task{}, nil, err
	}
	var out Task
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "tasks", taskID},
		body:         params,
	}, &out)
	return out, resp, err
}

// Delete permanently deletes a task and its subtasks
// (DELETE /api/v1/tasks/{task_id}).
//
// Destructive operation: permanently deletes data and never retries
// automatically after failure.
func (s *TasksService) Delete(ctx context.Context, taskID string) (*Response, error) {
	if err := validatePathSegment(taskID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "tasks", taskID},
	}, nil)
}

// Close completes a task or advances a recurring task to its next occurrence
// (POST /api/v1/tasks/{task_id}/close). Never retries automatically.
func (s *TasksService) Close(ctx context.Context, taskID string) (*Response, error) {
	if err := validatePathSegment(taskID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "tasks", taskID, "close"},
	}, nil)
}

// Reopen reopens a completed task (POST /api/v1/tasks/{task_id}/reopen).
// Never retries automatically.
func (s *TasksService) Reopen(ctx context.Context, taskID string) (*Response, error) {
	if err := validatePathSegment(taskID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "tasks", taskID, "reopen"},
	}, nil)
}

// Move moves a task to another project, section, or parent task
// (POST /api/v1/tasks/{task_id}/move). Never retries automatically.
func (s *TasksService) Move(ctx context.Context, taskID string, params TaskMove) (Task, *Response, error) {
	if err := validatePathSegment(taskID); err != nil {
		return Task{}, nil, err
	}
	var out Task
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "tasks", taskID, "move"},
		body:         params,
	}, &out)
	return out, resp, err
}

// QuickAdd creates a task using Todoist's natural language parser
// (POST /api/v1/tasks/quick). Never retries automatically.
func (s *TasksService) QuickAdd(ctx context.Context, params TaskQuickAdd) (QuickAddResponse, *Response, error) {
	if strings.TrimSpace(params.Text) == "" {
		return QuickAddResponse{}, nil, errors.New("todoist: quick add text is required")
	}
	var out QuickAddResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "tasks", "quick"},
		body:         params,
	}, &out)
	return out, resp, err
}

// Filter searches active tasks using Todoist's filter query syntax
// (GET /api/v1/tasks/filter).
func (s *TasksService) Filter(ctx context.Context, opts TaskFilterOptions) (Page[Task], *Response, error) {
	if strings.TrimSpace(opts.Query) == "" {
		return Page[Task]{}, nil, errors.New("todoist: filter query is required")
	}
	var page Page[Task]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "tasks", "filter"},
		query:        opts.toQuery(),
	}, &page)
	return page, resp, err
}

// FilterAll iterates over every task matching opts across all pages.
func (s *TasksService) FilterAll(ctx context.Context, opts TaskFilterOptions) iter.Seq2[Task, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Task], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.Filter(ctx, cur)
		return page, err
	})
}

// ListCompletedByCompletionDate returns completed tasks within the completion
// date range [Since, Until] (GET /api/v1/tasks/completed/by_completion_date).
func (s *TasksService) ListCompletedByCompletionDate(ctx context.Context, opts TaskCompletedOptions) (TasksCompletedResponse, *Response, error) {
	if strings.TrimSpace(opts.Since) == "" || strings.TrimSpace(opts.Until) == "" {
		return TasksCompletedResponse{}, nil, errors.New("todoist: since and until are required")
	}
	var out TasksCompletedResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "tasks", "completed", "by_completion_date"},
		query:        opts.toQuery(),
	}, &out)
	return out, resp, err
}

// ListCompletedByDueDate returns completed tasks within the due date range
// [Since, Until] (GET /api/v1/tasks/completed/by_due_date).
func (s *TasksService) ListCompletedByDueDate(ctx context.Context, opts TaskCompletedOptions) (TasksCompletedResponse, *Response, error) {
	if strings.TrimSpace(opts.Since) == "" || strings.TrimSpace(opts.Until) == "" {
		return TasksCompletedResponse{}, nil, errors.New("todoist: since and until are required")
	}
	var out TasksCompletedResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "tasks", "completed", "by_due_date"},
		query:        opts.toQuery(),
	}, &out)
	return out, resp, err
}
