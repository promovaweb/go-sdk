package tasks

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// DefaultTaskListID is the Google Tasks alias for the authenticated user's
// primary task list.
const DefaultTaskListID = "@default"

// defaultListMaxPages is the page cap applied by [Client.ListDueTasks] when
// [ListDueRequest.MaxPages] is not positive.
const defaultListMaxPages = 50

// Sentinel errors returned by high-level Google Tasks helpers.
var (
	// ErrConfirmationRequired is returned when a destructive helper is called
	// without its explicit confirmation flag set to true.
	ErrConfirmationRequired = errors.New("tasks: explicit confirmation is required")
	// ErrRepeatedPageToken is returned when a paginated list returns a page
	// token that was already requested in the same call.
	ErrRepeatedPageToken = errors.New("tasks: repeated pagination cursor")
	// ErrTaskResultUncertain is returned when a task creation call succeeded
	// without returning a task identifier; verify the task list before retrying.
	ErrTaskResultUncertain = errors.New("tasks: task creation returned no id; check the list before retrying")
)

// Task represents a Google Tasks item decoded tolerantly from a Composio tool
// response. Title and Notes preserve user content verbatim without trimming.
type Task struct {
	// ID is the Google Tasks item identifier.
	ID string
	// Title is the task title as returned by Google Tasks.
	Title string
	// Notes is the plain-text task description as returned by Google Tasks.
	Notes string
	// Status is the task status ("needsAction" or "completed").
	Status string
	// Due is the task due date without time-of-day, or nil when unset.
	Due *Date
	// CompletedAt is the completion timestamp preserved by Google Tasks, or nil.
	CompletedAt *time.Time
	// Parent is the parent task identifier when this task is a subtask.
	Parent string
	// Position indicates the task's ordering among siblings.
	Position string
	// TaskListID is the owning task list identifier when known.
	TaskListID string
	// TaskListTitle is the owning task list title when returned by ListAllTasks.
	TaskListTitle string
	// Updated is the last modification timestamp reported by Google Tasks.
	Updated string
	// WebViewLink is the Google Tasks web URL when returned.
	WebViewLink string
	// Hidden reports whether the task is hidden from the default view.
	Hidden bool
	// Deleted reports whether the task is marked as deleted.
	Deleted bool
	// Raw holds the original JSON object for this task.
	Raw json.RawMessage
}

// SubtaskInput describes a child task created under a parent task by
// [Client.CreateTask].
type SubtaskInput struct {
	// Title is the subtask title (required; preserved verbatim without trimming).
	Title string
	// Notes is the optional plain-text subtask description (preserved verbatim).
	Notes string
	// Due is the optional calendar due date (date only, without time-of-day).
	Due *Date
}

// CreateTaskRequest holds inputs for [Client.CreateTask].
type CreateTaskRequest struct {
	// TaskListID is the destination task list ID (defaults to [DefaultTaskListID]).
	TaskListID string
	// Title is the task title (required; preserved verbatim without trimming).
	Title string
	// Notes is the optional plain-text description (preserved verbatim).
	Notes string
	// Due is the optional calendar due date (date only, without time-of-day).
	Due *Date
	// ParentTaskID optionally inserts the new task as a subtask of an existing task.
	ParentTaskID string
	// PreviousTaskID optionally places the new task immediately after a sibling.
	PreviousTaskID string
	// Subtasks optionally creates child tasks under the newly created parent task.
	Subtasks []SubtaskInput
}

// CreateTaskResult holds the created task, any created subtasks, and execution
// metadata returned by [Client.CreateTask].
type CreateTaskResult struct {
	// Task is the created primary task.
	Task Task
	// Subtasks holds any child tasks created under Task.
	Subtasks []Task
	// LogID is the Composio log identifier of the most recent tool call.
	LogID string
	// LogIDs lists all Composio log identifiers collected across the calls.
	LogIDs []string
	// Raw holds the raw JSON payload of the most recent tool call.
	Raw json.RawMessage
	// Raws holds the raw JSON payloads of every tool call in request order.
	Raws []json.RawMessage
}

// TaskResult holds a single decoded [Task] and Composio execution metadata.
type TaskResult struct {
	// Task is the decoded task.
	Task Task
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON payload returned by the tool.
	Raw json.RawMessage
}

// ListDueRequest holds inputs for [Client.ListDueTasks].
//
// Options that are not supported by the selected underlying tool are rejected
// before sending any request: IncludeAssigned and MaxTasksTotal only apply when
// TaskListID is empty (ListAllTasks), while MaxPages and PageSize only apply
// when TaskListID is set (ListTasks).
type ListDueRequest struct {
	// TaskListID restricts listing to a single task list using paginated
	// ListTasks calls. When empty, ListDueTasks queries all lists via
	// ListAllTasks.
	TaskListID string
	// ReferenceDate is the calendar date treated as "today". When nil, the
	// local calendar date from time.Now() is used without UTC conversion.
	ReferenceDate *Date
	// IncludeAssigned sets showAssigned=true on ListAllTasks so tasks assigned
	// from Google Docs or Google Chat are included (defaults to false).
	// Rejected when TaskListID is set because GOOGLETASKS_LIST_TASKS does not
	// accept showAssigned.
	IncludeAssigned bool
	// MaxPages limits paginated ListTasks calls (default 50). Only valid when
	// TaskListID is set.
	MaxPages int
	// PageSize sets maxResults per page when TaskListID is provided. Only valid
	// when TaskListID is set.
	PageSize int64
	// MaxTasksTotal sets max_tasks_total when querying all lists (default 1000
	// upstream). Only valid when TaskListID is empty.
	MaxTasksTotal int64
}

// DueTasksResult holds pending tasks due today and overdue tasks returned by
// [Client.ListDueTasks].
type DueTasksResult struct {
	// ReferenceDate is the calendar date used to separate Today from Overdue.
	ReferenceDate Date
	// Today holds pending tasks whose due date equals ReferenceDate.
	Today []Task
	// Overdue holds pending tasks whose due date is before ReferenceDate.
	Overdue []Task
	// PagesRead is the number of API pages fetched.
	PagesRead int
	// Truncated reports whether results hit MaxPages or the upstream limit
	// (for example, the 1,000-task cap of ListAllTasks).
	Truncated bool
	// LogIDs lists all Composio execution log identifiers in request order.
	LogIDs []string
	// Raw holds the raw JSON payload of the most recent tool call.
	Raw json.RawMessage
	// Raws holds the raw JSON payloads of every tool call in request order.
	Raws []json.RawMessage
}

// CompleteTaskRequest holds inputs for [Client.CompleteTask].
type CompleteTaskRequest struct {
	// TaskListID is the task list ID (defaults to [DefaultTaskListID]).
	TaskListID string
	// TaskID is the identifier of the task to mark as completed (required).
	TaskID string
	// CompletedAt optionally sets the completion timestamp (RFC 3339).
	CompletedAt *time.Time
}

// ReopenTaskRequest holds inputs for [Client.ReopenTask].
type ReopenTaskRequest struct {
	// TaskListID is the task list ID (defaults to [DefaultTaskListID]).
	TaskListID string
	// TaskID is the identifier of the task to reopen (required).
	TaskID string
}

// MoveTaskToListRequest holds inputs for [Client.MoveTaskToList].
type MoveTaskToListRequest struct {
	// SourceTaskListID is the current task list ID (required).
	SourceTaskListID string
	// TaskID is the identifier of the task to move (required).
	TaskID string
	// DestinationTaskListID is the target task list ID (required).
	DestinationTaskListID string
	// ParentTaskID optionally places the moved task under a parent in the target list.
	ParentTaskID string
	// PreviousTaskID optionally places the moved task after a sibling in the target list.
	PreviousTaskID string
}

// ClearCompletedRequest holds inputs for [Client.ClearCompletedTasks].
type ClearCompletedRequest struct {
	// TaskListID is the task list ID to clear (required).
	TaskListID string
	// ConfirmClear must be set to true to confirm clearing (hiding) completed
	// tasks in the task list.
	ConfirmClear bool
}

// ClearCompletedResult holds the result of [Client.ClearCompletedTasks].
type ClearCompletedResult struct {
	// TaskListID is the cleared task list identifier.
	TaskListID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON payload returned by the tool.
	Raw json.RawMessage
}

// RemoveTaskListRequest holds inputs for [Client.RemoveTaskList].
type RemoveTaskListRequest struct {
	// TaskListID is the identifier of the task list to delete (required).
	TaskListID string
	// ConfirmDelete must be set to true to confirm permanent deletion of the
	// task list and all of its tasks.
	ConfirmDelete bool
}

// RemoveTaskListResult holds the result of [Client.RemoveTaskList].
type RemoveTaskListResult struct {
	// TaskListID is the deleted task list identifier.
	TaskListID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON payload returned by the tool.
	Raw json.RawMessage
}

// CreateTask creates a task in Google Tasks and optionally creates child
// subtasks under it.
//
// All inputs (including every subtask title and due date) are validated before
// sending any write request. Title and Notes are passed verbatim without
// trimming whitespace. Due dates are sent as date-only values
// (YYYY-MM-DDT00:00:00Z) so timezone offsets never shift the calendar day.
//
// If creating a subtask fails after the parent task was created, CreateTask
// returns the partial [CreateTaskResult] (containing the parent task, any
// subtasks already created, and all collected LogIDs) alongside the error.
func (c *Client) CreateTask(ctx context.Context, req CreateTaskRequest) (CreateTaskResult, error) {
	listID := normalizeTaskListID(req.TaskListID)
	if strings.TrimSpace(req.Title) == "" {
		return CreateTaskResult{}, errors.New("tasks: title is required")
	}
	dueStr, err := formatOptionalDue(req.Due)
	if err != nil {
		return CreateTaskResult{}, err
	}
	subtaskDues := make([]string, len(req.Subtasks))
	for i, sub := range req.Subtasks {
		if strings.TrimSpace(sub.Title) == "" {
			return CreateTaskResult{}, fmt.Errorf("tasks: subtask %d title is required", i)
		}
		subDue, dueErr := formatOptionalDue(sub.Due)
		if dueErr != nil {
			return CreateTaskResult{}, fmt.Errorf("tasks: subtask %d due: %w", i, dueErr)
		}
		subtaskDues[i] = subDue
	}

	parentParams := InsertTaskParams{
		TasklistID:   listID,
		Title:        req.Title,
		Notes:        req.Notes,
		Due:          dueStr,
		TaskParent:   strings.TrimSpace(req.ParentTaskID),
		TaskPrevious: strings.TrimSpace(req.PreviousTaskID),
	}
	tr, _, err := c.InsertTask(ctx, parentParams)
	res := CreateTaskResult{
		LogID:  tr.LogID,
		LogIDs: appendLogID(nil, tr.LogID),
		Raw:    tr.Data,
		Raws:   appendRaw(nil, tr.Data),
	}
	if err != nil {
		return res, err
	}

	parentTask, err := decodeTaskPayload(tr.Data, listID)
	if err != nil {
		return res, err
	}
	if strings.TrimSpace(parentTask.ID) == "" {
		return res, ErrTaskResultUncertain
	}
	res.Task = parentTask

	var prevSubID string
	for i, sub := range req.Subtasks {
		subParams := InsertTaskParams{
			TasklistID:   listID,
			Title:        sub.Title,
			Notes:        sub.Notes,
			Due:          subtaskDues[i],
			TaskParent:   parentTask.ID,
			TaskPrevious: prevSubID,
		}
		subTR, _, subErr := c.InsertTask(ctx, subParams)
		res.LogID = subTR.LogID
		res.LogIDs = appendLogID(res.LogIDs, subTR.LogID)
		res.Raw = subTR.Data
		res.Raws = appendRaw(res.Raws, subTR.Data)
		if subErr != nil {
			return res, fmt.Errorf("tasks: create subtask %d: %w", i, subErr)
		}
		subTask, decErr := decodeTaskPayload(subTR.Data, listID)
		if decErr != nil {
			return res, fmt.Errorf("tasks: decode subtask %d: %w", i, decErr)
		}
		if strings.TrimSpace(subTask.ID) == "" {
			return res, fmt.Errorf("tasks: create subtask %d: %w", i, ErrTaskResultUncertain)
		}
		res.Subtasks = append(res.Subtasks, subTask)
		prevSubID = subTask.ID
	}

	return res, nil
}

// ListDueTasks lists pending tasks and splits them into tasks due today and
// overdue tasks using calendar [Date] comparisons without time-of-day shifts.
//
// Both listing modes send showCompleted=false explicitly and dueMax set to the
// end of ReferenceDate (YYYY-MM-DDT23:59:59Z) so future tasks do not consume
// pagination or the 1,000-task cap while tasks due on ReferenceDate are
// included.
//
// When [ListDueRequest.TaskListID] is set, ListDueTasks paginates
// [Client.ListTasks] up to [ListDueRequest.MaxPages] (default 50), stopping
// with [ErrRepeatedPageToken] and returning partial results if a cursor repeats.
// When [ListDueRequest.TaskListID] is empty, it calls [Client.ListAllTasks]
// across all task lists, preserving each task's list ID and title and carrying
// any upstream truncation notice into [DueTasksResult.Truncated].
func (c *Client) ListDueTasks(ctx context.Context, req ListDueRequest) (DueTasksResult, error) {
	refDate := DateFromTime(time.Now())
	if req.ReferenceDate != nil {
		if !req.ReferenceDate.Valid() {
			return DueTasksResult{}, ErrInvalidDate
		}
		refDate = *req.ReferenceDate
	}
	if req.MaxPages < 0 || req.PageSize < 0 || req.MaxTasksTotal < 0 {
		return DueTasksResult{}, errors.New("tasks: pagination and limit options must not be negative")
	}

	listID := strings.TrimSpace(req.TaskListID)
	if listID == "" {
		if req.MaxPages > 0 {
			return DueTasksResult{}, errors.New("tasks: max pages is only supported when task list id is set")
		}
		if req.PageSize > 0 {
			return DueTasksResult{}, errors.New("tasks: page size is only supported when task list id is set")
		}
	} else {
		if req.IncludeAssigned {
			return DueTasksResult{}, errors.New("tasks: include assigned is only supported when task list id is empty")
		}
		if req.MaxTasksTotal > 0 {
			return DueTasksResult{}, errors.New("tasks: max tasks total is only supported when task list id is empty")
		}
	}

	res := DueTasksResult{
		ReferenceDate: refDate,
	}
	showCompleted := false
	dueMax := dueMaxRFC3339(refDate)

	if listID == "" {
		params := ListAllTasksParams{
			ShowCompleted: &showCompleted,
			DueMax:        dueMax,
		}
		if req.IncludeAssigned {
			includeAssigned := true
			params.ShowAssigned = &includeAssigned
		}
		if req.MaxTasksTotal > 0 {
			maxTotal := req.MaxTasksTotal
			params.MaxTasksTotal = &maxTotal
		}
		tr, _, err := c.ListAllTasks(ctx, params)
		res.LogIDs = appendLogID(res.LogIDs, tr.LogID)
		res.Raw = tr.Data
		res.Raws = appendRaw(res.Raws, tr.Data)
		if err != nil {
			return res, err
		}
		res.PagesRead = 1
		page, err := decodeTaskListPayload(tr.Data, "")
		if err != nil {
			return res, err
		}
		res.Truncated = page.Truncated
		classifyDueTasks(page.Tasks, refDate, &res)
		return res, nil
	}

	maxPages := req.MaxPages
	if maxPages == 0 {
		maxPages = defaultListMaxPages
	}
	seenTokens := make(map[string]struct{})
	var pageToken string

	for pageNum := 0; pageNum < maxPages; pageNum++ {
		params := ListTasksParams{
			TasklistID:    listID,
			ShowCompleted: &showCompleted,
			DueMax:        dueMax,
			PageToken:     pageToken,
		}
		if req.PageSize > 0 {
			ps := req.PageSize
			params.MaxResults = &ps
		}
		tr, _, err := c.ListTasks(ctx, params)
		res.LogIDs = appendLogID(res.LogIDs, tr.LogID)
		res.Raw = tr.Data
		res.Raws = appendRaw(res.Raws, tr.Data)
		if err != nil {
			return res, err
		}
		res.PagesRead++
		page, err := decodeTaskListPayload(tr.Data, listID)
		if err != nil {
			return res, err
		}
		classifyDueTasks(page.Tasks, refDate, &res)
		next := strings.TrimSpace(page.NextPageToken)
		if next == "" {
			return res, nil
		}
		if _, exists := seenTokens[next]; exists {
			return res, ErrRepeatedPageToken
		}
		seenTokens[next] = struct{}{}
		pageToken = next
	}

	res.Truncated = true
	return res, nil
}

// CompleteTask marks an existing task as completed via [Client.EditTask].
//
// This write operation is never retried automatically.
func (c *Client) CompleteTask(ctx context.Context, req CompleteTaskRequest) (TaskResult, error) {
	listID := normalizeTaskListID(req.TaskListID)
	taskID := strings.TrimSpace(req.TaskID)
	if taskID == "" {
		return TaskResult{}, errors.New("tasks: task id is required")
	}
	params := EditTaskParams{
		TasklistID: listID,
		TaskID:     taskID,
		Status:     "completed",
	}
	if req.CompletedAt != nil {
		params.Completed = req.CompletedAt.UTC().Format(time.RFC3339)
	}
	return c.editAndDecodeTask(ctx, params, listID)
}

// ReopenTask marks a completed task as pending ("needsAction") via
// [Client.EditTask].
//
// This write operation is never retried automatically.
func (c *Client) ReopenTask(ctx context.Context, req ReopenTaskRequest) (TaskResult, error) {
	listID := normalizeTaskListID(req.TaskListID)
	taskID := strings.TrimSpace(req.TaskID)
	if taskID == "" {
		return TaskResult{}, errors.New("tasks: task id is required")
	}
	params := EditTaskParams{
		TasklistID: listID,
		TaskID:     taskID,
		Status:     "needsAction",
	}
	return c.editAndDecodeTask(ctx, params, listID)
}

// MoveTaskToList moves a task from one task list to another using
// [Client.MoveTask] (GOOGLETASKS_MOVE_TASK, which supports destinationTasklist
// natively).
//
// Google Tasks does not allow moving recurring tasks between lists. This write
// operation is never retried automatically.
func (c *Client) MoveTaskToList(ctx context.Context, req MoveTaskToListRequest) (TaskResult, error) {
	sourceListID := strings.TrimSpace(req.SourceTaskListID)
	if sourceListID == "" {
		return TaskResult{}, errors.New("tasks: source task list id is required")
	}
	taskID := strings.TrimSpace(req.TaskID)
	if taskID == "" {
		return TaskResult{}, errors.New("tasks: task id is required")
	}
	destListID := strings.TrimSpace(req.DestinationTaskListID)
	if destListID == "" {
		return TaskResult{}, errors.New("tasks: destination task list id is required")
	}
	params := MoveTaskParams{
		Tasklist:            sourceListID,
		Task:                taskID,
		DestinationTasklist: destListID,
		Parent:              strings.TrimSpace(req.ParentTaskID),
		Previous:            strings.TrimSpace(req.PreviousTaskID),
	}
	tr, _, err := c.MoveTask(ctx, params)
	res := TaskResult{
		LogID: tr.LogID,
		Raw:   tr.Data,
	}
	if err != nil {
		return res, err
	}
	task, err := decodeTaskPayload(tr.Data, destListID)
	if err != nil {
		return res, err
	}
	res.Task = task
	return res, nil
}

// ClearCompletedTasks clears all completed tasks from a task list via
// [Client.ClearTasks]. According to the Google Tasks API, cleared tasks are
// marked as hidden (not permanently deleted) and stop appearing in default
// listings.
//
// Callers must explicitly set [ClearCompletedRequest.ConfirmClear] to true;
// otherwise ClearCompletedTasks returns [ErrConfirmationRequired] without
// calling the API. This action is never retried automatically.
func (c *Client) ClearCompletedTasks(ctx context.Context, req ClearCompletedRequest) (ClearCompletedResult, error) {
	if !req.ConfirmClear {
		return ClearCompletedResult{}, ErrConfirmationRequired
	}
	listID := strings.TrimSpace(req.TaskListID)
	if listID == "" {
		return ClearCompletedResult{}, errors.New("tasks: task list id is required")
	}
	tr, _, err := c.ClearTasks(ctx, ClearTasksParams{Tasklist: listID})
	res := ClearCompletedResult{
		TaskListID: listID,
		LogID:      tr.LogID,
		Raw:        tr.Data,
	}
	if err != nil {
		return res, err
	}
	return res, nil
}

// RemoveTaskList permanently deletes a task list and all of its tasks via
// [Client.DeleteTaskList].
//
// Callers must explicitly set [RemoveTaskListRequest.ConfirmDelete] to true;
// otherwise RemoveTaskList returns [ErrConfirmationRequired] without calling
// the API. This action cannot be undone and is never retried.
func (c *Client) RemoveTaskList(ctx context.Context, req RemoveTaskListRequest) (RemoveTaskListResult, error) {
	if !req.ConfirmDelete {
		return RemoveTaskListResult{}, ErrConfirmationRequired
	}
	listID := strings.TrimSpace(req.TaskListID)
	if listID == "" {
		return RemoveTaskListResult{}, errors.New("tasks: task list id is required")
	}
	tr, _, err := c.DeleteTaskList(ctx, DeleteTaskListParams{TasklistID: listID})
	res := RemoveTaskListResult{
		TaskListID: listID,
		LogID:      tr.LogID,
		Raw:        tr.Data,
	}
	if err != nil {
		return res, err
	}
	return res, nil
}

// editAndDecodeTask executes EditTask and decodes the returned task while
// preserving LogID and Raw even when an error occurs.
func (c *Client) editAndDecodeTask(ctx context.Context, params EditTaskParams, listID string) (TaskResult, error) {
	tr, _, err := c.EditTask(ctx, params)
	res := TaskResult{
		LogID: tr.LogID,
		Raw:   tr.Data,
	}
	if err != nil {
		return res, err
	}
	task, err := decodeTaskPayload(tr.Data, listID)
	if err != nil {
		return res, err
	}
	res.Task = task
	return res, nil
}

// normalizeTaskListID trims listID and defaults to [DefaultTaskListID] when empty.
func normalizeTaskListID(listID string) string {
	trimmed := strings.TrimSpace(listID)
	if trimmed == "" {
		return DefaultTaskListID
	}
	return trimmed
}

// formatOptionalDue validates due and formats it as YYYY-MM-DDT00:00:00Z.
// A non-nil pointer to a zero or invalid [Date] is rejected rather than
// silently ignored.
func formatOptionalDue(due *Date) (string, error) {
	if due == nil {
		return "", nil
	}
	if !due.Valid() {
		return "", ErrInvalidDate
	}
	return due.RFC3339MidnightUTC(), nil
}

// dueMaxRFC3339 formats refDate as the end of that calendar day in UTC
// ("YYYY-MM-DDT23:59:59Z") so tasks due on refDate (stored at midnight UTC)
// are included while future days are excluded upstream.
func dueMaxRFC3339(refDate Date) string {
	return refDate.String() + "T23:59:59Z"
}

// appendLogID appends non-empty logID values to ids.
func appendLogID(ids []string, logID string) []string {
	if strings.TrimSpace(logID) == "" {
		return ids
	}
	return append(ids, logID)
}

// appendRaw appends a cloned copy of raw to raws when non-empty.
func appendRaw(raws []json.RawMessage, raw json.RawMessage) []json.RawMessage {
	if len(raw) == 0 {
		return raws
	}
	return append(raws, append(json.RawMessage(nil), raw...))
}

// classifyDueTasks appends pending tasks with due dates on or before refDate
// into res.Today and res.Overdue.
func classifyDueTasks(items []Task, refDate Date, res *DueTasksResult) {
	for _, t := range items {
		if t.Deleted || t.Status == "completed" || t.Due == nil {
			continue
		}
		cmp := t.Due.Compare(refDate)
		if cmp == 0 {
			res.Today = append(res.Today, t)
		} else if cmp < 0 {
			res.Overdue = append(res.Overdue, t)
		}
	}
}

// decodedTaskPage holds the normalized output of a task list tool response.
type decodedTaskPage struct {
	// Tasks holds the decoded task items.
	Tasks []Task
	// NextPageToken holds the pagination cursor when returned.
	NextPageToken string
	// Truncated reports whether the upstream tool indicated truncation.
	Truncated bool
}

// decodeTaskPayload decodes a single task from a Composio tool payload. It
// recognizes direct task objects as well as wrappers using "task", "item", or
// "response_data". Unrecognized payloads return [ErrUnrecognizedResponse].
func decodeTaskPayload(data json.RawMessage, fallbackListID string) (Task, error) {
	raw := unwrapToolData(data)
	if len(raw) == 0 {
		return Task{}, ErrUnrecognizedResponse
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return Task{}, ErrUnrecognizedResponse
	}
	for _, wrapperKey := range []string{"task", "item", "response_data", "data"} {
		if nested, ok := obj[wrapperKey]; ok {
			trimmed := bytes.TrimSpace(nested)
			if len(trimmed) > 0 && trimmed[0] == '{' {
				var inner map[string]json.RawMessage
				if err := json.Unmarshal(trimmed, &inner); err == nil {
					raw = trimmed
					obj = inner
					break
				}
			}
		}
	}
	if !looksLikeTaskObject(obj) {
		return Task{}, ErrUnrecognizedResponse
	}
	return decodeTaskObject(raw, fallbackListID)
}

// looksLikeTaskObject reports whether obj contains at least one recognized
// Google Tasks task field.
func looksLikeTaskObject(obj map[string]json.RawMessage) bool {
	for _, key := range []string{"id", "title", "status", "due", "notes", "parent", "position", "updated", "kind"} {
		if _, ok := obj[key]; ok {
			return true
		}
	}
	return false
}

// decodeTaskListPayload decodes a list of tasks from a ListTasks or
// ListAllTasks tool payload. Recognized empty lists return no error;
// unrecognized shapes return [ErrUnrecognizedResponse]; malformed task items
// return an error and are never skipped.
func decodeTaskListPayload(data json.RawMessage, fallbackListID string) (decodedTaskPage, error) {
	raw := unwrapToolData(data)
	if len(raw) == 0 {
		return decodedTaskPage{}, ErrUnrecognizedResponse
	}

	// Direct JSON array of task objects.
	if raw[0] == '[' {
		tasks, err := decodeTaskArray(raw, fallbackListID)
		if err != nil {
			return decodedTaskPage{}, err
		}
		return decodedTaskPage{Tasks: tasks}, nil
	}

	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return decodedTaskPage{}, ErrUnrecognizedResponse
	}

	// Unwrap response_data or data envelope when present.
	for _, wrapperKey := range []string{"response_data", "data"} {
		if nested, ok := obj[wrapperKey]; ok {
			trimmed := bytes.TrimSpace(nested)
			if len(trimmed) > 0 && trimmed[0] == '{' {
				var inner map[string]json.RawMessage
				if err := json.Unmarshal(trimmed, &inner); err == nil {
					obj = inner
					break
				}
			}
		}
	}

	var page decodedTaskPage
	if tokRaw, ok := obj["nextPageToken"]; ok {
		var tok string
		if err := json.Unmarshal(tokRaw, &tok); err != nil && !bytes.Equal(bytes.TrimSpace(tokRaw), []byte("null")) {
			return decodedTaskPage{}, fmt.Errorf("tasks: decode nextPageToken: %w", err)
		}
		page.NextPageToken = tok
	}
	for _, truncKey := range []string{"truncated", "is_truncated", "limit_reached"} {
		if truncRaw, ok := obj[truncKey]; ok {
			var trunc bool
			if err := json.Unmarshal(truncRaw, &trunc); err != nil {
				return decodedTaskPage{}, fmt.Errorf("tasks: decode %s: %w", truncKey, err)
			}
			page.Truncated = page.Truncated || trunc
		}
	}

	for _, listKey := range []string{"tasks", "items"} {
		if arrRaw, ok := obj[listKey]; ok {
			trimmed := bytes.TrimSpace(arrRaw)
			if bytes.Equal(trimmed, []byte("null")) {
				return page, nil
			}
			tasks, err := decodeTaskArray(trimmed, fallbackListID)
			if err != nil {
				return decodedTaskPage{}, err
			}
			page.Tasks = tasks
			return page, nil
		}
	}

	// Recognized empty list responses (e.g. Google Tasks omits "items" when empty
	// and only returns kind/etag/nextPageToken/total_count).
	for _, marker := range []string{"kind", "nextPageToken", "etag", "total_count", "truncated", "is_truncated", "limit_reached", "task_lists_count"} {
		if _, ok := obj[marker]; ok {
			return page, nil
		}
	}

	return decodedTaskPage{}, ErrUnrecognizedResponse
}

// decodeTaskArray decodes a JSON array of task objects, returning an error if
// any item is malformed.
func decodeTaskArray(raw json.RawMessage, fallbackListID string) ([]Task, error) {
	var rawItems []json.RawMessage
	if err := json.Unmarshal(raw, &rawItems); err != nil {
		return nil, fmt.Errorf("tasks: decode task list: %w", err)
	}
	out := make([]Task, 0, len(rawItems))
	for i, itemRaw := range rawItems {
		item, err := decodeTaskObject(itemRaw, fallbackListID)
		if err != nil {
			return nil, fmt.Errorf("tasks: decode task item %d: %w", i, err)
		}
		out = append(out, item)
	}
	return out, nil
}

// decodeTaskObject decodes a single JSON task object into a [Task], parsing
// due as a date-only [Date] and completed as a UTC timestamp.
func decodeTaskObject(raw json.RawMessage, fallbackListID string) (Task, error) {
	var wire struct {
		ID               string `json:"id"`
		Title            string `json:"title"`
		Notes            string `json:"notes"`
		Status           string `json:"status"`
		Due              string `json:"due"`
		Completed        string `json:"completed"`
		Parent           string `json:"parent"`
		Position         string `json:"position"`
		TaskListID       string `json:"tasklist_id"`
		TaskListIDAlt    string `json:"taskListId"`
		TaskListIDSnake  string `json:"task_list_id"`
		ListID           string `json:"list_id"`
		TaskListTitle    string `json:"tasklist_title"`
		TaskListTitleAlt string `json:"taskListTitle"`
		TaskListName     string `json:"task_list_title"`
		ListTitle        string `json:"list_title"`
		Updated          string `json:"updated"`
		WebViewLink      string `json:"webViewLink"`
		Hidden           bool   `json:"hidden"`
		Deleted          bool   `json:"deleted"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return Task{}, err
	}

	t := Task{
		ID:            wire.ID,
		Title:         wire.Title,
		Notes:         wire.Notes,
		Status:        wire.Status,
		Parent:        wire.Parent,
		Position:      wire.Position,
		TaskListID:    firstNonEmpty(wire.TaskListID, wire.TaskListIDAlt, wire.TaskListIDSnake, wire.ListID, fallbackListID),
		TaskListTitle: firstNonEmpty(wire.TaskListTitle, wire.TaskListTitleAlt, wire.TaskListName, wire.ListTitle),
		Updated:       wire.Updated,
		WebViewLink:   wire.WebViewLink,
		Hidden:        wire.Hidden,
		Deleted:       wire.Deleted,
		Raw:           append(json.RawMessage(nil), raw...),
	}
	if strings.TrimSpace(wire.Due) != "" {
		d, err := ParseDate(wire.Due)
		if err != nil {
			return Task{}, fmt.Errorf("tasks: invalid due date: %w", err)
		}
		t.Due = &d
	}
	if strings.TrimSpace(wire.Completed) != "" {
		ts, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(wire.Completed))
		if err != nil {
			return Task{}, fmt.Errorf("tasks: invalid completed timestamp: %w", err)
		}
		utc := ts.UTC()
		t.CompletedAt = &utc
	}
	return t, nil
}

// firstNonEmpty returns the first non-empty string among values.
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
