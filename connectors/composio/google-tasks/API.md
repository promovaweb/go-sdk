# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/google-tasks`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 37 tipo(s), 8 função(ões), 37 método(s), 21 constante(s), 6 variável(is)

## Pacote `tasks`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
```

Package tasks provides a typed Go client for the Composio Google Tasks
toolkit actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].

A Composio account, API key, and a connected Google Tasks account are required.

# Quick Start

Use [NewClientFromEnv] to create both the Composio base connection and the
Google Tasks client from environment variables, or pass an existing
[*composio.Client] to [NewClient] when sharing one Composio connection
across multiple toolkits.

# Pinned Toolkit Version

By default, every call pins [DefaultVersion] ("20261116_00"). Use
[WithVersion] or COMPOSIO_GOOGLETASKS_VERSION to override the toolkit version.

# Errors and Safety

Upstream Google Tasks API failures returned through Composio are wrapped in
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
while Composio platform failures remain [*composio.ToolExecutionError]
(matching [composio.ErrToolExecution]). Write and destructive actions are
never retried automatically.

### Constantes

- `DefaultTaskListID` = `"@default"`: DefaultTaskListID is the Google Tasks alias for the authenticated user's
- `DefaultVersion` = `"20261116_00"`: DefaultVersion is the pinned Composio Google Tasks toolkit version used by
- `SlugBatchExecute` = `"GOOGLETASKS_BATCH_EXECUTE"`: SlugBatchExecute is the Composio tool slug for Batch Execute Google Tasks Operations.
- `SlugBulkInsertTasks` = `"GOOGLETASKS_BULK_INSERT_TASKS"`: SlugBulkInsertTasks is the Composio tool slug for Bulk Insert Tasks (Deprecated).
- `SlugClearTasks` = `"GOOGLETASKS_CLEAR_TASKS"`: SlugClearTasks is the Composio tool slug for Clear tasks.
- `SlugCreateTaskList` = `"GOOGLETASKS_CREATE_TASK_LIST"`: SlugCreateTaskList is the Composio tool slug for Create a task list.
- `SlugDeleteTask` = `"GOOGLETASKS_DELETE_TASK"`: SlugDeleteTask is the Composio tool slug for Delete task.
- `SlugDeleteTaskList` = `"GOOGLETASKS_DELETE_TASK_LIST"`: SlugDeleteTaskList is the Composio tool slug for Delete task list.
- `SlugEditTask` = `"GOOGLETASKS_PATCH_TASK"`: SlugEditTask is the Composio tool slug for Patch Task.
- `SlugEditTaskList` = `"GOOGLETASKS_PATCH_TASK_LIST"`: SlugEditTaskList is the Composio tool slug for Patch task list.
- `SlugGetTask` = `"GOOGLETASKS_GET_TASK"`: SlugGetTask is the Composio tool slug for Get Task.
- `SlugGetTaskList` = `"GOOGLETASKS_GET_TASK_LIST"`: SlugGetTaskList is the Composio tool slug for Get task list.
- `SlugInsertTask` = `"GOOGLETASKS_INSERT_TASK"`: SlugInsertTask is the Composio tool slug for Insert Task.
- `SlugListAllTasks` = `"GOOGLETASKS_LIST_ALL_TASKS"`: SlugListAllTasks is the Composio tool slug for List All Tasks Across All Lists.
- `SlugListTaskLists` = `"GOOGLETASKS_LIST_TASK_LISTS"`: SlugListTaskLists is the Composio tool slug for List task lists.
- `SlugListTasks` = `"GOOGLETASKS_LIST_TASKS"`: SlugListTasks is the Composio tool slug for List Tasks.
- `SlugMoveTask` = `"GOOGLETASKS_MOVE_TASK"`: SlugMoveTask is the Composio tool slug for Move Task.
- `SlugUpdateTask` = `"GOOGLETASKS_UPDATE_TASK"`: SlugUpdateTask is the Composio tool slug for Update Task (Deprecated).
- `SlugUpdateTaskFull` = `"GOOGLETASKS_UPDATE_TASK_FULL"`: SlugUpdateTaskFull is the Composio tool slug for Update Task (Full Replacement).
- `SlugUpdateTaskList` = `"GOOGLETASKS_UPDATE_TASK_LIST"`: SlugUpdateTaskList is the Composio tool slug for Update Task List.
- `Version` = `"0.2.1"`: Version is the semantic version of the google-tasks-composio-sdk-go module.

### Variáveis e Erros

- `ErrConfirmationRequired`: ErrConfirmationRequired is returned when a destructive helper is called
- `ErrInvalidDate`: ErrInvalidDate is returned when a calendar date cannot be parsed or does not
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a Google Tasks tool
- `ErrRepeatedPageToken`: ErrRepeatedPageToken is returned when a paginated list returns a page
- `ErrTaskResultUncertain`: ErrTaskResultUncertain is returned when a task creation call succeeded
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by high-level helpers when a tool

### Tipos

#### `type BatchExecuteParams` (struct)

```go
type BatchExecuteParams struct {
	// Requests: Array of sub-requests to execute in this batch.
	Requests []json.RawMessage `json:"requests"`
	// MaxRequests: Maximum number of sub-requests allowed in a single batch.
	MaxRequests *int64 `json:"max_requests,omitzero"`
}
```

BatchExecuteParams holds input parameters for [Client.BatchExecute] (GOOGLETASKS_BATCH_EXECUTE).

**Campos:**

- `Requests` (`[]json.RawMessage`) — tag ``json:"requests"``: Requests: Array of sub-requests to execute in this batch.
- `MaxRequests` (`*int64`) — tag ``json:"max_requests,omitzero"``: MaxRequests: Maximum number of sub-requests allowed in a single batch.

#### `type BulkInsertTasksParams` (struct)

```go
type BulkInsertTasksParams struct {
	// Tasks: Array of tasks to create.
	Tasks []json.RawMessage `json:"tasks"`
	// BatchSize: Maximum number of tasks per batch request.
	BatchSize *int64 `json:"batch_size,omitzero"`
	// TasklistID: Identifier for the Google Task list where tasks will be created.
	TasklistID string `json:"tasklist_id"`
}
```

BulkInsertTasksParams holds input parameters for [Client.BulkInsertTasks] (GOOGLETASKS_BULK_INSERT_TASKS).

**Campos:**

- `Tasks` (`[]json.RawMessage`) — tag ``json:"tasks"``: Tasks: Array of tasks to create.
- `BatchSize` (`*int64`) — tag ``json:"batch_size,omitzero"``: BatchSize: Maximum number of tasks per batch request.
- `TasklistID` (`string`) — tag ``json:"tasklist_id"``: TasklistID: Identifier for the Google Task list where tasks will be created.

#### `type ClearCompletedRequest` (struct)

```go
type ClearCompletedRequest struct {
	// TaskListID is the task list ID to clear (required).
	TaskListID string
	// ConfirmClear must be set to true to confirm clearing (hiding) completed
	// tasks in the task list.
	ConfirmClear bool
}
```

ClearCompletedRequest holds inputs for [Client.ClearCompletedTasks].

**Campos:**

- `TaskListID` (`string`): TaskListID is the task list ID to clear (required).
- `ConfirmClear` (`bool`): ConfirmClear must be set to true to confirm clearing (hiding) completed

#### `type ClearCompletedResult` (struct)

```go
type ClearCompletedResult struct {
	// TaskListID is the cleared task list identifier.
	TaskListID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON payload returned by the tool.
	Raw json.RawMessage
}
```

ClearCompletedResult holds the result of [Client.ClearCompletedTasks].

**Campos:**

- `TaskListID` (`string`): TaskListID is the cleared task list identifier.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload returned by the tool.

#### `type ClearTasksParams` (struct)

```go
type ClearTasksParams struct {
	// Tasklist: The identifier of the task list from which to clear completed tasks.
	Tasklist string `json:"tasklist"`
}
```

ClearTasksParams holds input parameters for [Client.ClearTasks] (GOOGLETASKS_CLEAR_TASKS).

**Campos:**

- `Tasklist` (`string`) — tag ``json:"tasklist"``: Tasklist: The identifier of the task list from which to clear completed tasks.

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Google Tasks toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
}
```

Client executes typed Google Tasks toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed Google Tasks [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured Google Tasks [Client].

It also reads optional Google Tasks defaults from
COMPOSIO_GOOGLETASKS_CONNECTED_ACCOUNT_ID, COMPOSIO_GOOGLETASKS_USER_ID, and
COMPOSIO_GOOGLETASKS_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) BatchExecute(ctx context.Context, in BatchExecuteParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchExecuteParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchExecute executes GOOGLETASKS_BATCH_EXECUTE (Batch Execute Google Tasks Operations).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) BulkInsertTasks(ctx context.Context, in BulkInsertTasksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BulkInsertTasksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BulkInsertTasks executes GOOGLETASKS_BULK_INSERT_TASKS (Bulk Insert Tasks (Deprecated)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Google Tasks toolkit documentation. Prefer [Client.BatchExecute].

```go
func (c *Client) ClearCompletedTasks(ctx context.Context, req ClearCompletedRequest) (ClearCompletedResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ClearCompletedRequest`
- **Retornos:** `ClearCompletedResult`, `error`

ClearCompletedTasks clears all completed tasks from a task list via
[Client.ClearTasks]. According to the Google Tasks API, cleared tasks are
marked as hidden (not permanently deleted) and stop appearing in default
listings.

Callers must explicitly set [ClearCompletedRequest.ConfirmClear] to true;
otherwise ClearCompletedTasks returns [ErrConfirmationRequired] without
calling the API. This action is never retried automatically.

```go
func (c *Client) ClearTasks(ctx context.Context, in ClearTasksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ClearTasksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ClearTasks executes GOOGLETASKS_CLEAR_TASKS (Clear tasks), marking all
completed tasks in the task list as hidden in Google Tasks.

This action is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CompleteTask(ctx context.Context, req CompleteTaskRequest) (TaskResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req CompleteTaskRequest`
- **Retornos:** `TaskResult`, `error`

CompleteTask marks an existing task as completed via [Client.EditTask].

This write operation is never retried automatically.

```go
func (c *Client) CreateTask(ctx context.Context, req CreateTaskRequest) (CreateTaskResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req CreateTaskRequest`
- **Retornos:** `CreateTaskResult`, `error`

CreateTask creates a task in Google Tasks and optionally creates child
subtasks under it.

All inputs (including every subtask title and due date) are validated before
sending any write request. Title and Notes are passed verbatim without
trimming whitespace. Due dates are sent as date-only values
(YYYY-MM-DDT00:00:00Z) so timezone offsets never shift the calendar day.

If creating a subtask fails after the parent task was created, CreateTask
returns the partial [CreateTaskResult] (containing the parent task, any
subtasks already created, and all collected LogIDs) alongside the error.

```go
func (c *Client) CreateTaskList(ctx context.Context, in CreateTaskListParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateTaskListParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateTaskList executes GOOGLETASKS_CREATE_TASK_LIST (Create a task list).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteTask(ctx context.Context, in DeleteTaskParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteTaskParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteTask executes GOOGLETASKS_DELETE_TASK (Delete task).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteTaskList(ctx context.Context, in DeleteTaskListParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteTaskListParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteTaskList executes GOOGLETASKS_DELETE_TASK_LIST (Delete task list).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) EditTask(ctx context.Context, in EditTaskParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EditTaskParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EditTask executes GOOGLETASKS_PATCH_TASK (Patch Task).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) EditTaskList(ctx context.Context, in EditTaskListParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EditTaskListParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EditTaskList executes GOOGLETASKS_PATCH_TASK_LIST (Patch task list).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) GetTask(ctx context.Context, in GetTaskParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetTaskParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetTask executes GOOGLETASKS_GET_TASK (Get Task).

```go
func (c *Client) GetTaskList(ctx context.Context, in GetTaskListParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetTaskListParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetTaskList executes GOOGLETASKS_GET_TASK_LIST (Get task list).

```go
func (c *Client) InsertTask(ctx context.Context, in InsertTaskParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertTaskParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertTask executes GOOGLETASKS_INSERT_TASK (Insert Task).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ListAllTasks(ctx context.Context, in ListAllTasksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAllTasksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAllTasks executes GOOGLETASKS_LIST_ALL_TASKS (List All Tasks Across All Lists).

```go
func (c *Client) ListDueTasks(ctx context.Context, req ListDueRequest) (DueTasksResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ListDueRequest`
- **Retornos:** `DueTasksResult`, `error`

ListDueTasks lists pending tasks and splits them into tasks due today and
overdue tasks using calendar [Date] comparisons without time-of-day shifts.

Both listing modes send showCompleted=false explicitly and dueMax set to the
end of ReferenceDate (YYYY-MM-DDT23:59:59Z) so future tasks do not consume
pagination or the 1,000-task cap while tasks due on ReferenceDate are
included.

When [ListDueRequest.TaskListID] is set, ListDueTasks paginates
[Client.ListTasks] up to [ListDueRequest.MaxPages] (default 50), stopping
with [ErrRepeatedPageToken] and returning partial results if a cursor repeats.
When [ListDueRequest.TaskListID] is empty, it calls [Client.ListAllTasks]
across all task lists, preserving each task's list ID and title and carrying
any upstream truncation notice into [DueTasksResult.Truncated].

```go
func (c *Client) ListTaskLists(ctx context.Context, in ListTaskListsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListTaskListsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListTaskLists executes GOOGLETASKS_LIST_TASK_LISTS (List task lists).

```go
func (c *Client) ListTasks(ctx context.Context, in ListTasksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListTasksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListTasks executes GOOGLETASKS_LIST_TASKS (List Tasks).

```go
func (c *Client) MoveTask(ctx context.Context, in MoveTaskParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MoveTaskParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MoveTask executes GOOGLETASKS_MOVE_TASK (Move Task).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) MoveTaskToList(ctx context.Context, req MoveTaskToListRequest) (TaskResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req MoveTaskToListRequest`
- **Retornos:** `TaskResult`, `error`

MoveTaskToList moves a task from one task list to another using
[Client.MoveTask] (GOOGLETASKS_MOVE_TASK, which supports destinationTasklist
natively).

Google Tasks does not allow moving recurring tasks between lists. This write
operation is never retried automatically.

```go
func (c *Client) RemoveTaskList(ctx context.Context, req RemoveTaskListRequest) (RemoveTaskListResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req RemoveTaskListRequest`
- **Retornos:** `RemoveTaskListResult`, `error`

RemoveTaskList permanently deletes a task list and all of its tasks via
[Client.DeleteTaskList].

Callers must explicitly set [RemoveTaskListRequest.ConfirmDelete] to true;
otherwise RemoveTaskList returns [ErrConfirmationRequired] without calling
the API. This action cannot be undone and is never retried.

```go
func (c *Client) ReopenTask(ctx context.Context, req ReopenTaskRequest) (TaskResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ReopenTaskRequest`
- **Retornos:** `TaskResult`, `error`

ReopenTask marks a completed task as pending ("needsAction") via
[Client.EditTask].

This write operation is never retried automatically.

```go
func (c *Client) UpdateTask(ctx context.Context, in UpdateTaskParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateTaskParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateTask executes GOOGLETASKS_UPDATE_TASK (Update Task (Deprecated)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Google Tasks toolkit documentation. Prefer [Client.EditTask].

```go
func (c *Client) UpdateTaskFull(ctx context.Context, in UpdateTaskFullParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateTaskFullParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateTaskFull executes GOOGLETASKS_UPDATE_TASK_FULL (Update Task (Full Replacement)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateTaskList(ctx context.Context, in UpdateTaskListParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateTaskListParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateTaskList executes GOOGLETASKS_UPDATE_TASK_LIST (Update Task List).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned Google Tasks toolkit version.

#### `type CompleteTaskRequest` (struct)

```go
type CompleteTaskRequest struct {
	// TaskListID is the task list ID (defaults to [DefaultTaskListID]).
	TaskListID string
	// TaskID is the identifier of the task to mark as completed (required).
	TaskID string
	// CompletedAt optionally sets the completion timestamp (RFC 3339).
	CompletedAt *time.Time
}
```

CompleteTaskRequest holds inputs for [Client.CompleteTask].

**Campos:**

- `TaskListID` (`string`): TaskListID is the task list ID (defaults to [DefaultTaskListID]).
- `TaskID` (`string`): TaskID is the identifier of the task to mark as completed (required).
- `CompletedAt` (`*time.Time`): CompletedAt optionally sets the completion timestamp (RFC 3339).

#### `type CreateTaskListParams` (struct)

```go
type CreateTaskListParams struct {
	// TasklistTitle: Title for the new task list.
	TasklistTitle string `json:"tasklist_title"`
}
```

CreateTaskListParams holds input parameters for [Client.CreateTaskList] (GOOGLETASKS_CREATE_TASK_LIST).

**Campos:**

- `TasklistTitle` (`string`) — tag ``json:"tasklist_title"``: TasklistTitle: Title for the new task list.

#### `type CreateTaskRequest` (struct)

```go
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
```

CreateTaskRequest holds inputs for [Client.CreateTask].

**Campos:**

- `TaskListID` (`string`): TaskListID is the destination task list ID (defaults to [DefaultTaskListID]).
- `Title` (`string`): Title is the task title (required; preserved verbatim without trimming).
- `Notes` (`string`): Notes is the optional plain-text description (preserved verbatim).
- `Due` (`*Date`): Due is the optional calendar due date (date only, without time-of-day).
- `ParentTaskID` (`string`): ParentTaskID optionally inserts the new task as a subtask of an existing task.
- `PreviousTaskID` (`string`): PreviousTaskID optionally places the new task immediately after a sibling.
- `Subtasks` (`[]SubtaskInput`): Subtasks optionally creates child tasks under the newly created parent task.

#### `type CreateTaskResult` (struct)

```go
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
```

CreateTaskResult holds the created task, any created subtasks, and execution
metadata returned by [Client.CreateTask].

**Campos:**

- `Task` (`Task`): Task is the created primary task.
- `Subtasks` (`[]Task`): Subtasks holds any child tasks created under Task.
- `LogID` (`string`): LogID is the Composio log identifier of the most recent tool call.
- `LogIDs` (`[]string`): LogIDs lists all Composio log identifiers collected across the calls.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload of the most recent tool call.
- `Raws` (`[]json.RawMessage`): Raws holds the raw JSON payloads of every tool call in request order.

#### `type Date` (struct)

```go
type Date struct {
	// Year is the 4-digit Gregorian calendar year (1..9999).
	Year int
	// Month is the calendar month (time.January..time.December).
	Month time.Month
	// Day is the 1-based day of the month.
	Day int
}
```

Date represents a calendar date (YYYY-MM-DD) without time-of-day or timezone.

Google Tasks stores only the date portion of a task due date and discards
any time component. Using Date prevents timezone conversions from shifting
a due date to the previous or next day, and guarantees no fabricated time is
ever returned.

**Campos:**

- `Year` (`int`): Year is the 4-digit Gregorian calendar year (1..9999).
- `Month` (`time.Month`): Month is the calendar month (time.January..time.December).
- `Day` (`int`): Day is the 1-based day of the month.

**Construtores:**

```go
func DateFromTime(t time.Time) Date
```

- **Parâmetros:** `t time.Time`
- **Retornos:** `Date`

DateFromTime extracts the calendar [Date] of t in t's own location without
converting to UTC, avoiding day shifts near midnight.

```go
func NewDate(year int, month time.Month, day int) (Date, error)
```

- **Parâmetros:** `year int`, `month time.Month`, `day int`
- **Retornos:** `Date`, `error`

NewDate constructs and validates a Gregorian calendar [Date].

```go
func ParseDate(raw string) (Date, error)
```

- **Parâmetros:** `raw string`
- **Retornos:** `Date`, `error`

ParseDate parses either a YYYY-MM-DD string or an RFC 3339 timestamp string
(such as "2027-01-01T00:00:00.000Z" returned by Google Tasks) and extracts
its calendar date without applying timezone shifts.

**Métodos:**

```go
func (d Date) Compare(other Date) int
```

- **Parâmetros:** `other Date`
- **Retornos:** `int`

Compare compares d and other chronologically, returning -1 if d is before
other, 0 if they are equal, and +1 if d is after other.

```go
func (d Date) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether d is the zero [Date].

```go
func (d Date) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d as a JSON string in YYYY-MM-DD format (or null when
zero).

```go
func (d Date) RFC3339MidnightUTC() string
```

- **Retornos:** `string`

RFC3339MidnightUTC formats d as "YYYY-MM-DDT00:00:00Z" for Google Tasks API
due date parameters, or returns an empty string when d is zero.

```go
func (d Date) String() string
```

- **Retornos:** `string`

String formats d as YYYY-MM-DD, or returns an empty string when d is zero.

```go
func (d *Date) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a YYYY-MM-DD or RFC 3339 JSON string (or null) into d.

```go
func (d Date) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether d represents a valid Gregorian calendar date between
years 1 and 9999.

#### `type DeleteTaskListParams` (struct)

```go
type DeleteTaskListParams struct {
	// TasklistID: Unique identifier of the Google Task list to be deleted.
	TasklistID string `json:"tasklist_id"`
}
```

DeleteTaskListParams holds input parameters for [Client.DeleteTaskList] (GOOGLETASKS_DELETE_TASK_LIST).

**Campos:**

- `TasklistID` (`string`) — tag ``json:"tasklist_id"``: TasklistID: Unique identifier of the Google Task list to be deleted.

#### `type DeleteTaskParams` (struct)

```go
type DeleteTaskParams struct {
	// TaskID: The unique identifier of the Google Task to delete.
	TaskID string `json:"task_id"`
	// TasklistID: The unique identifier of the Google Task list containing the task to delete.
	TasklistID string `json:"tasklist_id"`
}
```

DeleteTaskParams holds input parameters for [Client.DeleteTask] (GOOGLETASKS_DELETE_TASK).

**Campos:**

- `TaskID` (`string`) — tag ``json:"task_id"``: TaskID: The unique identifier of the Google Task to delete.
- `TasklistID` (`string`) — tag ``json:"tasklist_id"``: TasklistID: The unique identifier of the Google Task list containing the task to delete.

#### `type DueTasksResult` (struct)

```go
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
```

DueTasksResult holds pending tasks due today and overdue tasks returned by
[Client.ListDueTasks].

**Campos:**

- `ReferenceDate` (`Date`): ReferenceDate is the calendar date used to separate Today from Overdue.
- `Today` (`[]Task`): Today holds pending tasks whose due date equals ReferenceDate.
- `Overdue` (`[]Task`): Overdue holds pending tasks whose due date is before ReferenceDate.
- `PagesRead` (`int`): PagesRead is the number of API pages fetched.
- `Truncated` (`bool`): Truncated reports whether results hit MaxPages or the upstream limit
- `LogIDs` (`[]string`): LogIDs lists all Composio execution log identifiers in request order.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload of the most recent tool call.
- `Raws` (`[]json.RawMessage`): Raws holds the raw JSON payloads of every tool call in request order.

#### `type EditTaskListParams` (struct)

```go
type EditTaskListParams struct {
	// TasklistID: The unique identifier of the task list to be updated.
	TasklistID string `json:"tasklist_id"`
	// UpdatedTitle: The new title for the task list.
	UpdatedTitle string `json:"updated_title,omitzero"`
}
```

EditTaskListParams holds input parameters for [Client.EditTaskList] (GOOGLETASKS_PATCH_TASK_LIST).

**Campos:**

- `TasklistID` (`string`) — tag ``json:"tasklist_id"``: TasklistID: The unique identifier of the task list to be updated.
- `UpdatedTitle` (`string`) — tag ``json:"updated_title,omitzero"``: UpdatedTitle: The new title for the task list.

#### `type EditTaskParams` (struct)

```go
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
```

EditTaskParams holds input parameters for [Client.EditTask] (GOOGLETASKS_PATCH_TASK).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: Unique identifier for the task.
- `Due` (`string`) — tag ``json:"due,omitzero"``: Due: Due date for the task (optional).
- `ETag` (`string`) — tag ``json:"etag,omitzero"``: ETag: ETag of the resource for concurrency control.
- `Notes` (`string`) — tag ``json:"notes,omitzero"``: Notes: Additional details or description for the task.
- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Title/name of the task.
- `Hidden` (`*bool`) — tag ``json:"hidden,omitzero"``: Hidden: Whether the task is hidden from the default view.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Current status of the task.
- `Deleted` (`*bool`) — tag ``json:"deleted,omitzero"``: Deleted: Whether the task has been deleted.
- `TaskID` (`string`) — tag ``json:"task_id"``: TaskID: Identifier of the Google Task to be updated within the specified task list.
- `Completed` (`string`) — tag ``json:"completed,omitzero"``: Completed: Date/time when the task was marked as completed.
- `TasklistID` (`string`) — tag ``json:"tasklist_id"``: TasklistID: Identifier of the Google Task list that contains the task to be updated.

#### `type GetTaskListParams` (struct)

```go
type GetTaskListParams struct {
	// TasklistID: The unique identifier of the task list to retrieve, assigned by Google Tasks when the list is created.
	TasklistID string `json:"tasklist_id"`
}
```

GetTaskListParams holds input parameters for [Client.GetTaskList] (GOOGLETASKS_GET_TASK_LIST).

**Campos:**

- `TasklistID` (`string`) — tag ``json:"tasklist_id"``: TasklistID: The unique identifier of the task list to retrieve, assigned by Google Tasks when the list is created.

#### `type GetTaskParams` (struct)

```go
type GetTaskParams struct {
	// TaskID: REQUIRED. Unique identifier of the Google Task to retrieve. Must be used together with tasklist_id.
	TaskID string `json:"task_id"`
	// TasklistID: REQUIRED. Unique identifier of the Google Tasks list containing the task. You must always provide this parameter - tasks cannot be...
	TasklistID string `json:"tasklist_id"`
}
```

GetTaskParams holds input parameters for [Client.GetTask] (GOOGLETASKS_GET_TASK).

**Campos:**

- `TaskID` (`string`) — tag ``json:"task_id"``: TaskID: REQUIRED. Unique identifier of the Google Task to retrieve. Must be used together with tasklist_id.
- `TasklistID` (`string`) — tag ``json:"tasklist_id"``: TasklistID: REQUIRED. Unique identifier of the Google Tasks list containing the task. You must always provide this parameter - tasks cannot be...

#### `type InsertTaskParams` (struct)

```go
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
```

InsertTaskParams holds input parameters for [Client.InsertTask] (GOOGLETASKS_INSERT_TASK).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: Unique identifier for the task.
- `Due` (`string`) — tag ``json:"due,omitzero"``: Due: Due date for the task (optional).
- `ETag` (`string`) — tag ``json:"etag,omitzero"``: ETag: ETag of the resource for concurrency control.
- `Notes` (`string`) — tag ``json:"notes,omitzero"``: Notes: Additional details or description for the task.
- `Title` (`string`) — tag ``json:"title"``: Title: Title/name of the task (REQUIRED).
- `Hidden` (`*bool`) — tag ``json:"hidden,omitzero"``: Hidden: Whether the task is hidden from the default view.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Status of the task.
- `Deleted` (`*bool`) — tag ``json:"deleted,omitzero"``: Deleted: Whether the task has been deleted.
- `Completed` (`string`) — tag ``json:"completed,omitzero"``: Completed: Date/time when the task was marked as completed.
- `TaskParent` (`string`) — tag ``json:"task_parent,omitzero"``: TaskParent: Identifier of an existing task to serve as parent; if provided, creates a subtask, otherwise a top-level task in the specified list.
- `TasklistID` (`string`) — tag ``json:"tasklist_id"``: TasklistID: Task list identifier where the new task will be created.
- `TaskPrevious` (`string`) — tag ``json:"task_previous,omitzero"``: TaskPrevious: Identifier of an existing task after which the new task will be placed, at the same hierarchical level (as a sibling).

#### `type ListAllTasksParams` (struct)

```go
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
```

ListAllTasksParams holds input parameters for [Client.ListAllTasks] (GOOGLETASKS_LIST_ALL_TASKS).

**Campos:**

- `DueMax` (`string`) — tag ``json:"dueMax,omitzero"``: DueMax: Only include tasks due on or before this date.
- `DueMin` (`string`) — tag ``json:"dueMin,omitzero"``: DueMin: Only include tasks due on or after this date.
- `ShowHidden` (`*bool`) — tag ``json:"showHidden,omitzero"``: ShowHidden: Include hidden tasks in results.
- `UpdatedMin` (`string`) — tag ``json:"updatedMin,omitzero"``: UpdatedMin: Only include tasks updated on or after this date.
- `ShowDeleted` (`*bool`) — tag ``json:"showDeleted,omitzero"``: ShowDeleted: Include deleted tasks in results.
- `CompletedMax` (`string`) — tag ``json:"completedMax,omitzero"``: CompletedMax: Only include tasks completed on or before this date.
- `CompletedMin` (`string`) — tag ``json:"completedMin,omitzero"``: CompletedMin: Only include tasks completed on or after this date.
- `ShowAssigned` (`*bool`) — tag ``json:"showAssigned,omitzero"``: ShowAssigned: Include tasks assigned to the current user in results.
- `ShowCompleted` (`*bool`) — tag ``json:"showCompleted,omitzero"``: ShowCompleted: Include completed tasks in results.
- `MaxTasksTotal` (`*int64`) — tag ``json:"max_tasks_total,omitzero"``: MaxTasksTotal: Hard limit on total number of tasks returned across all lists to prevent large payloads.

#### `type ListDueRequest` (struct)

```go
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
```

ListDueRequest holds inputs for [Client.ListDueTasks].

Options that are not supported by the selected underlying tool are rejected
before sending any request: IncludeAssigned and MaxTasksTotal only apply when
TaskListID is empty (ListAllTasks), while MaxPages and PageSize only apply
when TaskListID is set (ListTasks).

**Campos:**

- `TaskListID` (`string`): TaskListID restricts listing to a single task list using paginated
- `ReferenceDate` (`*Date`): ReferenceDate is the calendar date treated as "today". When nil, the
- `IncludeAssigned` (`bool`): IncludeAssigned sets showAssigned=true on ListAllTasks so tasks assigned
- `MaxPages` (`int`): MaxPages limits paginated ListTasks calls (default 50). Only valid when
- `PageSize` (`int64`): PageSize sets maxResults per page when TaskListID is provided. Only valid
- `MaxTasksTotal` (`int64`): MaxTasksTotal sets max_tasks_total when querying all lists (default 1000

#### `type ListTaskListsParams` (struct)

```go
type ListTaskListsParams struct {
	// PageToken: Token for the page of results to return; omit for the first page, use `nextPageToken` from a previous response for subsequent pages.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of task lists to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
}
```

ListTaskListsParams holds input parameters for [Client.ListTaskLists] (GOOGLETASKS_LIST_TASK_LISTS).

**Campos:**

- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token for the page of results to return; omit for the first page, use `nextPageToken` from a previous response for subsequent pages.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of task lists to return per page.

#### `type ListTasksParams` (struct)

```go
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
```

ListTasksParams holds input parameters for [Client.ListTasks] (GOOGLETASKS_LIST_TASKS).

**Campos:**

- `DueMax` (`string`) — tag ``json:"dueMax,omitzero"``: DueMax: Exclude tasks due after this date.
- `DueMin` (`string`) — tag ``json:"dueMin,omitzero"``: DueMin: Exclude tasks due before this date.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token from a previous list operation for fetching a specific page; if omitted, retrieves the first page.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of tasks to return.
- `ShowHidden` (`*bool`) — tag ``json:"showHidden,omitzero"``: ShowHidden: Include hidden tasks.
- `UpdatedMin` (`string`) — tag ``json:"updatedMin,omitzero"``: UpdatedMin: Lower bound for task's last modification time (for syncing).
- `ShowDeleted` (`*bool`) — tag ``json:"showDeleted,omitzero"``: ShowDeleted: Include deleted tasks.
- `TasklistID` (`string`) — tag ``json:"tasklist_id"``: TasklistID: Identifier of the task list.
- `CompletedMax` (`string`) — tag ``json:"completedMax,omitzero"``: CompletedMax: Exclude tasks completed after this date.
- `CompletedMin` (`string`) — tag ``json:"completedMin,omitzero"``: CompletedMin: Exclude tasks completed before this date.
- `ShowCompleted` (`*bool`) — tag ``json:"showCompleted,omitzero"``: ShowCompleted: Include completed tasks.

#### `type MoveTaskParams` (struct)

```go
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
```

MoveTaskParams holds input parameters for [Client.MoveTask] (GOOGLETASKS_MOVE_TASK).

**Campos:**

- `Task` (`string`) — tag ``json:"task"``: Task: Task identifier of the task to move.
- `Parent` (`string`) — tag ``json:"parent,omitzero"``: Parent: New parent task identifier.
- `Previous` (`string`) — tag ``json:"previous,omitzero"``: Previous: New previous sibling task identifier.
- `Tasklist` (`string`) — tag ``json:"tasklist"``: Tasklist: Source task list identifier where the task currently exists.
- `DestinationTasklist` (`string`) — tag ``json:"destinationTasklist,omitzero"``: DestinationTasklist: Destination task list identifier.

#### `type MoveTaskToListRequest` (struct)

```go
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
```

MoveTaskToListRequest holds inputs for [Client.MoveTaskToList].

**Campos:**

- `SourceTaskListID` (`string`): SourceTaskListID is the current task list ID (required).
- `TaskID` (`string`): TaskID is the identifier of the task to move (required).
- `DestinationTaskListID` (`string`): DestinationTaskListID is the target task list ID (required).
- `ParentTaskID` (`string`): ParentTaskID optionally places the moved task under a parent in the target list.
- `PreviousTaskID` (`string`): PreviousTaskID optionally places the moved task after a sibling in the target list.

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a Google Tasks [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every Google Tasks tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every Google Tasks
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio Google Tasks toolkit version
(default [DefaultVersion]).

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Google Tasks tool slug.
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by the execution.
	Message string
	// Code is the upstream error code or reason extracted from the provider
	// payload when available.
	Code string
	// Status is the upstream HTTP status code when reported.
	Status int
	// Data holds the raw JSON data payload returned alongside the failure,
	// already redacted of request secrets by the Composio base client.
	Data json.RawMessage
	// Err is the underlying [*composio.ToolExecutionError].
	Err *composio.ToolExecutionError
}
```

ProviderError represents a failure that originated in the Google Tasks API
while executing a Composio Google Tasks tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream provider fields such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Google Tasks tool slug.
- `LogID` (`string`): LogID is the Composio execution log identifier for debugging.
- `Message` (`string`): Message is the sanitized error message reported by the execution.
- `Code` (`string`): Code is the upstream error code or reason extracted from the provider
- `Status` (`int`): Status is the upstream HTTP status code when reported.
- `Data` (`json.RawMessage`): Data holds the raw JSON data payload returned alongside the failure,
- `Err` (`*composio.ToolExecutionError`): Err is the underlying [*composio.ToolExecutionError].

**Métodos:**

```go
func (e *ProviderError) Error() string
```

- **Retornos:** `string`

Error implements the error interface with bounded length and sanitized text.

```go
func (e *ProviderError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches [ErrProviderAPI] or
[composio.ErrProviderError].

```go
func (e *ProviderError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying [*composio.ToolExecutionError] so callers can
inspect it with [errors.Is] and [errors.As].

#### `type RemoveTaskListRequest` (struct)

```go
type RemoveTaskListRequest struct {
	// TaskListID is the identifier of the task list to delete (required).
	TaskListID string
	// ConfirmDelete must be set to true to confirm permanent deletion of the
	// task list and all of its tasks.
	ConfirmDelete bool
}
```

RemoveTaskListRequest holds inputs for [Client.RemoveTaskList].

**Campos:**

- `TaskListID` (`string`): TaskListID is the identifier of the task list to delete (required).
- `ConfirmDelete` (`bool`): ConfirmDelete must be set to true to confirm permanent deletion of the

#### `type RemoveTaskListResult` (struct)

```go
type RemoveTaskListResult struct {
	// TaskListID is the deleted task list identifier.
	TaskListID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON payload returned by the tool.
	Raw json.RawMessage
}
```

RemoveTaskListResult holds the result of [Client.RemoveTaskList].

**Campos:**

- `TaskListID` (`string`): TaskListID is the deleted task list identifier.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload returned by the tool.

#### `type ReopenTaskRequest` (struct)

```go
type ReopenTaskRequest struct {
	// TaskListID is the task list ID (defaults to [DefaultTaskListID]).
	TaskListID string
	// TaskID is the identifier of the task to reopen (required).
	TaskID string
}
```

ReopenTaskRequest holds inputs for [Client.ReopenTask].

**Campos:**

- `TaskListID` (`string`): TaskListID is the task list ID (defaults to [DefaultTaskListID]).
- `TaskID` (`string`): TaskID is the identifier of the task to reopen (required).

#### `type SubtaskInput` (struct)

```go
type SubtaskInput struct {
	// Title is the subtask title (required; preserved verbatim without trimming).
	Title string
	// Notes is the optional plain-text subtask description (preserved verbatim).
	Notes string
	// Due is the optional calendar due date (date only, without time-of-day).
	Due *Date
}
```

SubtaskInput describes a child task created under a parent task by
[Client.CreateTask].

**Campos:**

- `Title` (`string`): Title is the subtask title (required; preserved verbatim without trimming).
- `Notes` (`string`): Notes is the optional plain-text subtask description (preserved verbatim).
- `Due` (`*Date`): Due is the optional calendar due date (date only, without time-of-day).

#### `type Task` (struct)

```go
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
```

Task represents a Google Tasks item decoded tolerantly from a Composio tool
response. Title and Notes preserve user content verbatim without trimming.

**Campos:**

- `ID` (`string`): ID is the Google Tasks item identifier.
- `Title` (`string`): Title is the task title as returned by Google Tasks.
- `Notes` (`string`): Notes is the plain-text task description as returned by Google Tasks.
- `Status` (`string`): Status is the task status ("needsAction" or "completed").
- `Due` (`*Date`): Due is the task due date without time-of-day, or nil when unset.
- `CompletedAt` (`*time.Time`): CompletedAt is the completion timestamp preserved by Google Tasks, or nil.
- `Parent` (`string`): Parent is the parent task identifier when this task is a subtask.
- `Position` (`string`): Position indicates the task's ordering among siblings.
- `TaskListID` (`string`): TaskListID is the owning task list identifier when known.
- `TaskListTitle` (`string`): TaskListTitle is the owning task list title when returned by ListAllTasks.
- `Updated` (`string`): Updated is the last modification timestamp reported by Google Tasks.
- `WebViewLink` (`string`): WebViewLink is the Google Tasks web URL when returned.
- `Hidden` (`bool`): Hidden reports whether the task is hidden from the default view.
- `Deleted` (`bool`): Deleted reports whether the task is marked as deleted.
- `Raw` (`json.RawMessage`): Raw holds the original JSON object for this task.

#### `type TaskResult` (struct)

```go
type TaskResult struct {
	// Task is the decoded task.
	Task Task
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON payload returned by the tool.
	Raw json.RawMessage
}
```

TaskResult holds a single decoded [Task] and Composio execution metadata.

**Campos:**

- `Task` (`Task`): Task is the decoded task.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload returned by the tool.

#### `type ToolResult` (struct)

```go
type ToolResult struct {
	// LogID is the Composio execution log identifier.
	LogID string
	// Data holds the raw JSON data returned by the tool.
	Data json.RawMessage
	// SessionInfo holds any session metadata returned alongside the execution.
	SessionInfo json.RawMessage
}
```

ToolResult holds the structured output returned by a Composio Google Tasks
tool execution.

**Campos:**

- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Data` (`json.RawMessage`): Data holds the raw JSON data returned by the tool.
- `SessionInfo` (`json.RawMessage`): SessionInfo holds any session metadata returned alongside the execution.

**Métodos:**

```go
func (r ToolResult) Decode(dst any) error
```

- **Parâmetros:** `dst any`
- **Retornos:** `error`

Decode unmarshals r.Data (handling both JSON objects and JSON-encoded
strings) into dst.

#### `type UpdateTaskFullParams` (struct)

```go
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
```

UpdateTaskFullParams holds input parameters for [Client.UpdateTaskFull] (GOOGLETASKS_UPDATE_TASK_FULL).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Task identifier (REQUIRED).
- `Due` (`string`) — tag ``json:"due,omitzero"``: Due: Due date for the task.
- `ETag` (`string`) — tag ``json:"etag,omitzero"``: ETag: ETag of the resource for concurrency control.
- `Links` (`[]json.RawMessage`) — tag ``json:"links,omitzero"``: Links: Collection of links attached to the task.
- `Notes` (`string`) — tag ``json:"notes,omitzero"``: Notes: Additional details or description for the task.
- `Title` (`string`) — tag ``json:"title"``: Title: Title/name of the task (REQUIRED).
- `Hidden` (`*bool`) — tag ``json:"hidden,omitzero"``: Hidden: Whether the task is hidden.
- `Parent` (`string`) — tag ``json:"parent,omitzero"``: Parent: Parent task identifier for subtasks.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Current status of the task.
- `Deleted` (`*bool`) — tag ``json:"deleted,omitzero"``: Deleted: Whether the task has been deleted.
- `TaskID` (`string`) — tag ``json:"task_id"``: TaskID: Identifier of the Google Task to be fully replaced within the specified task list.
- `Position` (`string`) — tag ``json:"position,omitzero"``: Position: Position of the task among siblings.
- `Completed` (`string`) — tag ``json:"completed,omitzero"``: Completed: Date/time when the task was marked as completed.
- `TasklistID` (`string`) — tag ``json:"tasklist_id"``: TasklistID: Identifier of the Google Task list that contains the task to be updated.

#### `type UpdateTaskListParams` (struct)

```go
type UpdateTaskListParams struct {
	// Title: Title of the task list.
	Title string `json:"title"`
	// TasklistID: Task list identifier.
	TasklistID string `json:"tasklist_id"`
}
```

UpdateTaskListParams holds input parameters for [Client.UpdateTaskList] (GOOGLETASKS_UPDATE_TASK_LIST).

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title: Title of the task list.
- `TasklistID` (`string`) — tag ``json:"tasklist_id"``: TasklistID: Task list identifier.

#### `type UpdateTaskParams` (struct)

```go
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
```

UpdateTaskParams holds input parameters for [Client.UpdateTask] (GOOGLETASKS_UPDATE_TASK).

**Campos:**

- `Due` (`string`) — tag ``json:"due,omitzero"``: Due: Due date of the task (RFC 3339 timestamp).
- `Notes` (`string`) — tag ``json:"notes,omitzero"``: Notes: Notes describing the task.
- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Title of the task.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Status of the task.
- `TaskID` (`string`) — tag ``json:"task_id"``: TaskID: Task identifier.
- `Completed` (`string`) — tag ``json:"completed,omitzero"``: Completed: Completion date of the task (RFC 3339 timestamp).
- `TasklistID` (`string`) — tag ``json:"tasklist_id"``: TasklistID: Task list identifier.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-tasks/examples/01-daily-briefing"
```

Command daily-briefing prints pending Google Tasks due today and overdue
across all task lists.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-tasks/examples/02-onboarding-batch"
```

Command onboarding-batch creates a checklist of onboarding tasks in a single
batch call via GOOGLETASKS_BATCH_EXECUTE.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-tasks/examples/03-subtasks-hierarchy"
```

Command subtasks-hierarchy creates a parent task with nested subtasks and
date-only due dates.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-tasks/examples/04-weekly-cleanup"
```

Command weekly-cleanup moves a pending task to another list and clears
completed tasks from the source list with explicit confirmation.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-tasks/examples/05-recent-tasks-sync"
```

Command recent-tasks-sync polls recently updated tasks in a list, matching
the workflow used alongside GOOGLETASKS_NEW_TASK_CREATED_TRIGGER.

