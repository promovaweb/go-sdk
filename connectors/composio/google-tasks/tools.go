package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Google Tasks toolkit.
const (
	// SlugBatchExecute is the Composio tool slug for Batch Execute Google Tasks Operations.
	SlugBatchExecute = "GOOGLETASKS_BATCH_EXECUTE"
	// SlugBulkInsertTasks is the Composio tool slug for Bulk Insert Tasks (Deprecated).
	SlugBulkInsertTasks = "GOOGLETASKS_BULK_INSERT_TASKS"
	// SlugClearTasks is the Composio tool slug for Clear tasks.
	SlugClearTasks = "GOOGLETASKS_CLEAR_TASKS"
	// SlugCreateTaskList is the Composio tool slug for Create a task list.
	SlugCreateTaskList = "GOOGLETASKS_CREATE_TASK_LIST"
	// SlugDeleteTask is the Composio tool slug for Delete task.
	SlugDeleteTask = "GOOGLETASKS_DELETE_TASK"
	// SlugDeleteTaskList is the Composio tool slug for Delete task list.
	SlugDeleteTaskList = "GOOGLETASKS_DELETE_TASK_LIST"
	// SlugEditTask is the Composio tool slug for Patch Task.
	SlugEditTask = "GOOGLETASKS_PATCH_TASK"
	// SlugEditTaskList is the Composio tool slug for Patch task list.
	SlugEditTaskList = "GOOGLETASKS_PATCH_TASK_LIST"
	// SlugGetTask is the Composio tool slug for Get Task.
	SlugGetTask = "GOOGLETASKS_GET_TASK"
	// SlugGetTaskList is the Composio tool slug for Get task list.
	SlugGetTaskList = "GOOGLETASKS_GET_TASK_LIST"
	// SlugInsertTask is the Composio tool slug for Insert Task.
	SlugInsertTask = "GOOGLETASKS_INSERT_TASK"
	// SlugListAllTasks is the Composio tool slug for List All Tasks Across All Lists.
	SlugListAllTasks = "GOOGLETASKS_LIST_ALL_TASKS"
	// SlugListTaskLists is the Composio tool slug for List task lists.
	SlugListTaskLists = "GOOGLETASKS_LIST_TASK_LISTS"
	// SlugListTasks is the Composio tool slug for List Tasks.
	SlugListTasks = "GOOGLETASKS_LIST_TASKS"
	// SlugMoveTask is the Composio tool slug for Move Task.
	SlugMoveTask = "GOOGLETASKS_MOVE_TASK"
	// SlugUpdateTask is the Composio tool slug for Update Task (Deprecated).
	SlugUpdateTask = "GOOGLETASKS_UPDATE_TASK"
	// SlugUpdateTaskFull is the Composio tool slug for Update Task (Full Replacement).
	SlugUpdateTaskFull = "GOOGLETASKS_UPDATE_TASK_FULL"
	// SlugUpdateTaskList is the Composio tool slug for Update Task List.
	SlugUpdateTaskList = "GOOGLETASKS_UPDATE_TASK_LIST"
)

// BatchExecuteParams holds input parameters for [Client.BatchExecute] (GOOGLETASKS_BATCH_EXECUTE).
type BatchExecuteParams struct {
	// Requests: Array of sub-requests to execute in this batch.
	Requests []json.RawMessage `json:"requests"`
	// MaxRequests: Maximum number of sub-requests allowed in a single batch.
	MaxRequests *int64 `json:"max_requests,omitzero"`
}

// BatchExecute executes GOOGLETASKS_BATCH_EXECUTE (Batch Execute Google Tasks Operations).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) BatchExecute(ctx context.Context, in BatchExecuteParams) (ToolResult, *composio.Response, error) {
	if len(in.Requests) == 0 {
		return ToolResult{}, nil, errors.New("tasks: requests is required")
	}
	return c.execute(ctx, SlugBatchExecute, in)
}

// BulkInsertTasksParams holds input parameters for [Client.BulkInsertTasks] (GOOGLETASKS_BULK_INSERT_TASKS).
type BulkInsertTasksParams struct {
	// Tasks: Array of tasks to create.
	Tasks []json.RawMessage `json:"tasks"`
	// BatchSize: Maximum number of tasks per batch request.
	BatchSize *int64 `json:"batch_size,omitzero"`
	// TasklistID: Identifier for the Google Task list where tasks will be created.
	TasklistID string `json:"tasklist_id"`
}

// BulkInsertTasks executes GOOGLETASKS_BULK_INSERT_TASKS (Bulk Insert Tasks (Deprecated)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Google Tasks toolkit documentation. Prefer [Client.BatchExecute].
func (c *Client) BulkInsertTasks(ctx context.Context, in BulkInsertTasksParams) (ToolResult, *composio.Response, error) {
	if len(in.Tasks) == 0 {
		return ToolResult{}, nil, errors.New("tasks: tasks is required")
	}
	if strings.TrimSpace(in.TasklistID) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist_id is required")
	}
	return c.execute(ctx, SlugBulkInsertTasks, in)
}

// ClearTasksParams holds input parameters for [Client.ClearTasks] (GOOGLETASKS_CLEAR_TASKS).
type ClearTasksParams struct {
	// Tasklist: The identifier of the task list from which to clear completed tasks.
	Tasklist string `json:"tasklist"`
}

// ClearTasks executes GOOGLETASKS_CLEAR_TASKS (Clear tasks), marking all
// completed tasks in the task list as hidden in Google Tasks.
//
// This action is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ClearTasks(ctx context.Context, in ClearTasksParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Tasklist) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist is required")
	}
	return c.execute(ctx, SlugClearTasks, in)
}

// CreateTaskListParams holds input parameters for [Client.CreateTaskList] (GOOGLETASKS_CREATE_TASK_LIST).
type CreateTaskListParams struct {
	// TasklistTitle: Title for the new task list.
	TasklistTitle string `json:"tasklist_title"`
}

// CreateTaskList executes GOOGLETASKS_CREATE_TASK_LIST (Create a task list).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateTaskList(ctx context.Context, in CreateTaskListParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TasklistTitle) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist_title is required")
	}
	return c.execute(ctx, SlugCreateTaskList, in)
}

// DeleteTaskParams holds input parameters for [Client.DeleteTask] (GOOGLETASKS_DELETE_TASK).
type DeleteTaskParams struct {
	// TaskID: The unique identifier of the Google Task to delete.
	TaskID string `json:"task_id"`
	// TasklistID: The unique identifier of the Google Task list containing the task to delete.
	TasklistID string `json:"tasklist_id"`
}

// DeleteTask executes GOOGLETASKS_DELETE_TASK (Delete task).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteTask(ctx context.Context, in DeleteTaskParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TaskID) == "" {
		return ToolResult{}, nil, errors.New("tasks: task_id is required")
	}
	if strings.TrimSpace(in.TasklistID) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist_id is required")
	}
	return c.execute(ctx, SlugDeleteTask, in)
}

// DeleteTaskListParams holds input parameters for [Client.DeleteTaskList] (GOOGLETASKS_DELETE_TASK_LIST).
type DeleteTaskListParams struct {
	// TasklistID: Unique identifier of the Google Task list to be deleted.
	TasklistID string `json:"tasklist_id"`
}

// DeleteTaskList executes GOOGLETASKS_DELETE_TASK_LIST (Delete task list).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteTaskList(ctx context.Context, in DeleteTaskListParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TasklistID) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist_id is required")
	}
	return c.execute(ctx, SlugDeleteTaskList, in)
}

// EditTaskParams holds input parameters for [Client.EditTask] (GOOGLETASKS_PATCH_TASK).
type EditTaskParams struct {
	// ID: Unique identifier for the task.
	ID string `json:"id,omitzero"`
	// Due: Due date for the task (optional).
	Due string `json:"due,omitzero"`
	// ETag: ETag of the resource for concurrency control.
	ETag string `json:"etag,omitzero"`
	// Notes: Additional details or description for the task.
	Notes string `json:"notes,omitzero"`
	// Title: Title/name of the task.
	Title string `json:"title,omitzero"`
	// Hidden: Whether the task is hidden from the default view.
	Hidden *bool `json:"hidden,omitzero"`
	// Status: Current status of the task.
	Status string `json:"status,omitzero"`
	// Deleted: Whether the task has been deleted.
	Deleted *bool `json:"deleted,omitzero"`
	// TaskID: Identifier of the Google Task to be updated within the specified task list.
	TaskID string `json:"task_id"`
	// Completed: Date/time when the task was marked as completed.
	Completed string `json:"completed,omitzero"`
	// TasklistID: Identifier of the Google Task list that contains the task to be updated.
	TasklistID string `json:"tasklist_id"`
}

// EditTask executes GOOGLETASKS_PATCH_TASK (Patch Task).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) EditTask(ctx context.Context, in EditTaskParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TaskID) == "" {
		return ToolResult{}, nil, errors.New("tasks: task_id is required")
	}
	if strings.TrimSpace(in.TasklistID) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist_id is required")
	}
	return c.execute(ctx, SlugEditTask, in)
}

// EditTaskListParams holds input parameters for [Client.EditTaskList] (GOOGLETASKS_PATCH_TASK_LIST).
type EditTaskListParams struct {
	// TasklistID: The unique identifier of the task list to be updated.
	TasklistID string `json:"tasklist_id"`
	// UpdatedTitle: The new title for the task list.
	UpdatedTitle string `json:"updated_title,omitzero"`
}

// EditTaskList executes GOOGLETASKS_PATCH_TASK_LIST (Patch task list).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) EditTaskList(ctx context.Context, in EditTaskListParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TasklistID) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist_id is required")
	}
	return c.execute(ctx, SlugEditTaskList, in)
}

// GetTaskParams holds input parameters for [Client.GetTask] (GOOGLETASKS_GET_TASK).
type GetTaskParams struct {
	// TaskID: REQUIRED. Unique identifier of the Google Task to retrieve. Must be used together with tasklist_id.
	TaskID string `json:"task_id"`
	// TasklistID: REQUIRED. Unique identifier of the Google Tasks list containing the task. You must always provide this parameter - tasks cannot be...
	TasklistID string `json:"tasklist_id"`
}

// GetTask executes GOOGLETASKS_GET_TASK (Get Task).
func (c *Client) GetTask(ctx context.Context, in GetTaskParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TaskID) == "" {
		return ToolResult{}, nil, errors.New("tasks: task_id is required")
	}
	if strings.TrimSpace(in.TasklistID) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist_id is required")
	}
	return c.execute(ctx, SlugGetTask, in)
}

// GetTaskListParams holds input parameters for [Client.GetTaskList] (GOOGLETASKS_GET_TASK_LIST).
type GetTaskListParams struct {
	// TasklistID: The unique identifier of the task list to retrieve, assigned by Google Tasks when the list is created.
	TasklistID string `json:"tasklist_id"`
}

// GetTaskList executes GOOGLETASKS_GET_TASK_LIST (Get task list).
func (c *Client) GetTaskList(ctx context.Context, in GetTaskListParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TasklistID) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist_id is required")
	}
	return c.execute(ctx, SlugGetTaskList, in)
}

// InsertTaskParams holds input parameters for [Client.InsertTask] (GOOGLETASKS_INSERT_TASK).
type InsertTaskParams struct {
	// ID: Unique identifier for the task.
	ID string `json:"id,omitzero"`
	// Due: Due date for the task (optional).
	Due string `json:"due,omitzero"`
	// ETag: ETag of the resource for concurrency control.
	ETag string `json:"etag,omitzero"`
	// Notes: Additional details or description for the task.
	Notes string `json:"notes,omitzero"`
	// Title: Title/name of the task (REQUIRED).
	Title string `json:"title"`
	// Hidden: Whether the task is hidden from the default view.
	Hidden *bool `json:"hidden,omitzero"`
	// Status: Status of the task.
	Status string `json:"status,omitzero"`
	// Deleted: Whether the task has been deleted.
	Deleted *bool `json:"deleted,omitzero"`
	// Completed: Date/time when the task was marked as completed.
	Completed string `json:"completed,omitzero"`
	// TaskParent: Identifier of an existing task to serve as parent; if provided, creates a subtask, otherwise a top-level task in the specified list.
	TaskParent string `json:"task_parent,omitzero"`
	// TasklistID: Task list identifier where the new task will be created.
	TasklistID string `json:"tasklist_id"`
	// TaskPrevious: Identifier of an existing task after which the new task will be placed, at the same hierarchical level (as a sibling).
	TaskPrevious string `json:"task_previous,omitzero"`
}

// InsertTask executes GOOGLETASKS_INSERT_TASK (Insert Task).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertTask(ctx context.Context, in InsertTaskParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("tasks: title is required")
	}
	if strings.TrimSpace(in.TasklistID) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist_id is required")
	}
	return c.execute(ctx, SlugInsertTask, in)
}

// ListAllTasksParams holds input parameters for [Client.ListAllTasks] (GOOGLETASKS_LIST_ALL_TASKS).
type ListAllTasksParams struct {
	// DueMax: Only include tasks due on or before this date.
	DueMax string `json:"dueMax,omitzero"`
	// DueMin: Only include tasks due on or after this date.
	DueMin string `json:"dueMin,omitzero"`
	// ShowHidden: Include hidden tasks in results.
	ShowHidden *bool `json:"showHidden,omitzero"`
	// UpdatedMin: Only include tasks updated on or after this date.
	UpdatedMin string `json:"updatedMin,omitzero"`
	// ShowDeleted: Include deleted tasks in results.
	ShowDeleted *bool `json:"showDeleted,omitzero"`
	// CompletedMax: Only include tasks completed on or before this date.
	CompletedMax string `json:"completedMax,omitzero"`
	// CompletedMin: Only include tasks completed on or after this date.
	CompletedMin string `json:"completedMin,omitzero"`
	// ShowAssigned: Include tasks assigned to the current user in results.
	ShowAssigned *bool `json:"showAssigned,omitzero"`
	// ShowCompleted: Include completed tasks in results.
	ShowCompleted *bool `json:"showCompleted,omitzero"`
	// MaxTasksTotal: Hard limit on total number of tasks returned across all lists to prevent large payloads.
	MaxTasksTotal *int64 `json:"max_tasks_total,omitzero"`
}

// ListAllTasks executes GOOGLETASKS_LIST_ALL_TASKS (List All Tasks Across All Lists).
func (c *Client) ListAllTasks(ctx context.Context, in ListAllTasksParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListAllTasks, in)
}

// ListTaskListsParams holds input parameters for [Client.ListTaskLists] (GOOGLETASKS_LIST_TASK_LISTS).
type ListTaskListsParams struct {
	// PageToken: Token for the page of results to return; omit for the first page, use `nextPageToken` from a previous response for subsequent pages.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of task lists to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
}

// ListTaskLists executes GOOGLETASKS_LIST_TASK_LISTS (List task lists).
func (c *Client) ListTaskLists(ctx context.Context, in ListTaskListsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListTaskLists, in)
}

// ListTasksParams holds input parameters for [Client.ListTasks] (GOOGLETASKS_LIST_TASKS).
type ListTasksParams struct {
	// DueMax: Exclude tasks due after this date.
	DueMax string `json:"dueMax,omitzero"`
	// DueMin: Exclude tasks due before this date.
	DueMin string `json:"dueMin,omitzero"`
	// PageToken: Token from a previous list operation for fetching a specific page; if omitted, retrieves the first page.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of tasks to return.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// ShowHidden: Include hidden tasks.
	ShowHidden *bool `json:"showHidden,omitzero"`
	// UpdatedMin: Lower bound for task's last modification time (for syncing).
	UpdatedMin string `json:"updatedMin,omitzero"`
	// ShowDeleted: Include deleted tasks.
	ShowDeleted *bool `json:"showDeleted,omitzero"`
	// TasklistID: Identifier of the task list.
	TasklistID string `json:"tasklist_id"`
	// CompletedMax: Exclude tasks completed after this date.
	CompletedMax string `json:"completedMax,omitzero"`
	// CompletedMin: Exclude tasks completed before this date.
	CompletedMin string `json:"completedMin,omitzero"`
	// ShowCompleted: Include completed tasks.
	ShowCompleted *bool `json:"showCompleted,omitzero"`
}

// ListTasks executes GOOGLETASKS_LIST_TASKS (List Tasks).
func (c *Client) ListTasks(ctx context.Context, in ListTasksParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TasklistID) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist_id is required")
	}
	return c.execute(ctx, SlugListTasks, in)
}

// MoveTaskParams holds input parameters for [Client.MoveTask] (GOOGLETASKS_MOVE_TASK).
type MoveTaskParams struct {
	// Task: Task identifier of the task to move.
	Task string `json:"task"`
	// Parent: New parent task identifier.
	Parent string `json:"parent,omitzero"`
	// Previous: New previous sibling task identifier.
	Previous string `json:"previous,omitzero"`
	// Tasklist: Source task list identifier where the task currently exists.
	Tasklist string `json:"tasklist"`
	// DestinationTasklist: Destination task list identifier.
	DestinationTasklist string `json:"destinationTasklist,omitzero"`
}

// MoveTask executes GOOGLETASKS_MOVE_TASK (Move Task).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) MoveTask(ctx context.Context, in MoveTaskParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Task) == "" {
		return ToolResult{}, nil, errors.New("tasks: task is required")
	}
	if strings.TrimSpace(in.Tasklist) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist is required")
	}
	return c.execute(ctx, SlugMoveTask, in)
}

// UpdateTaskParams holds input parameters for [Client.UpdateTask] (GOOGLETASKS_UPDATE_TASK).
type UpdateTaskParams struct {
	// Due: Due date of the task (RFC 3339 timestamp).
	Due string `json:"due,omitzero"`
	// Notes: Notes describing the task.
	Notes string `json:"notes,omitzero"`
	// Title: Title of the task.
	Title string `json:"title,omitzero"`
	// Status: Status of the task.
	Status string `json:"status,omitzero"`
	// TaskID: Task identifier.
	TaskID string `json:"task_id"`
	// Completed: Completion date of the task (RFC 3339 timestamp).
	Completed string `json:"completed,omitzero"`
	// TasklistID: Task list identifier.
	TasklistID string `json:"tasklist_id"`
}

// UpdateTask executes GOOGLETASKS_UPDATE_TASK (Update Task (Deprecated)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Google Tasks toolkit documentation. Prefer [Client.EditTask].
func (c *Client) UpdateTask(ctx context.Context, in UpdateTaskParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TaskID) == "" {
		return ToolResult{}, nil, errors.New("tasks: task_id is required")
	}
	if strings.TrimSpace(in.TasklistID) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist_id is required")
	}
	return c.execute(ctx, SlugUpdateTask, in)
}

// UpdateTaskFullParams holds input parameters for [Client.UpdateTaskFull] (GOOGLETASKS_UPDATE_TASK_FULL).
type UpdateTaskFullParams struct {
	// ID: Task identifier (REQUIRED).
	ID string `json:"id"`
	// Due: Due date for the task.
	Due string `json:"due,omitzero"`
	// ETag: ETag of the resource for concurrency control.
	ETag string `json:"etag,omitzero"`
	// Links: Collection of links attached to the task.
	Links []json.RawMessage `json:"links,omitzero"`
	// Notes: Additional details or description for the task.
	Notes string `json:"notes,omitzero"`
	// Title: Title/name of the task (REQUIRED).
	Title string `json:"title"`
	// Hidden: Whether the task is hidden.
	Hidden *bool `json:"hidden,omitzero"`
	// Parent: Parent task identifier for subtasks.
	Parent string `json:"parent,omitzero"`
	// Status: Current status of the task.
	Status string `json:"status,omitzero"`
	// Deleted: Whether the task has been deleted.
	Deleted *bool `json:"deleted,omitzero"`
	// TaskID: Identifier of the Google Task to be fully replaced within the specified task list.
	TaskID string `json:"task_id"`
	// Position: Position of the task among siblings.
	Position string `json:"position,omitzero"`
	// Completed: Date/time when the task was marked as completed.
	Completed string `json:"completed,omitzero"`
	// TasklistID: Identifier of the Google Task list that contains the task to be updated.
	TasklistID string `json:"tasklist_id"`
}

// UpdateTaskFull executes GOOGLETASKS_UPDATE_TASK_FULL (Update Task (Full Replacement)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateTaskFull(ctx context.Context, in UpdateTaskFullParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("tasks: id is required")
	}
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("tasks: title is required")
	}
	if strings.TrimSpace(in.TaskID) == "" {
		return ToolResult{}, nil, errors.New("tasks: task_id is required")
	}
	if strings.TrimSpace(in.TasklistID) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist_id is required")
	}
	return c.execute(ctx, SlugUpdateTaskFull, in)
}

// UpdateTaskListParams holds input parameters for [Client.UpdateTaskList] (GOOGLETASKS_UPDATE_TASK_LIST).
type UpdateTaskListParams struct {
	// Title: Title of the task list.
	Title string `json:"title"`
	// TasklistID: Task list identifier.
	TasklistID string `json:"tasklist_id"`
}

// UpdateTaskList executes GOOGLETASKS_UPDATE_TASK_LIST (Update Task List).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateTaskList(ctx context.Context, in UpdateTaskListParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("tasks: title is required")
	}
	if strings.TrimSpace(in.TasklistID) == "" {
		return ToolResult{}, nil, errors.New("tasks: tasklist_id is required")
	}
	return c.execute(ctx, SlugUpdateTaskList, in)
}
