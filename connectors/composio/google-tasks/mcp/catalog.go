package tasksmcp

// OperationStatus describes whether an exported *tasks.Client method is
// exposed through an MCP tool or intentionally excluded.
type OperationStatus string

const (
	// StatusExposed marks a *tasks.Client method exposed by at least one MCP tool.
	StatusExposed OperationStatus = "exposed"
	// StatusExcluded marks a *tasks.Client method intentionally excluded from MCP.
	StatusExcluded OperationStatus = "excluded"
)

// CatalogEntry maps one context-accepting exported method on *tasks.Client to
// its MCP tool or objective exclusion reason.
type CatalogEntry struct {
	// SDKMethod is the qualified method name (for example, "Client.ListTasks").
	SDKMethod string
	// Status is StatusExposed or StatusExcluded.
	Status OperationStatus
	// ToolName is the prefixed MCP tool name when Status is StatusExposed.
	ToolName string
	// Group is the MCP tool group when Status is StatusExposed.
	Group string
	// Reason explains why the operation is excluded when Status is StatusExcluded.
	Reason string
}

// OperationCatalog returns the exhaustive classification of all 25 exported
// context-accepting methods on *tasks.Client.
func OperationCatalog() []CatalogEntry {
	return []CatalogEntry{
		{
			SDKMethod: "Client.ListTaskLists",
			Status:    StatusExposed,
			ToolName:  "tasks_list_task_lists",
			Group:     "lists",
		},
		{
			SDKMethod: "Client.GetTaskList",
			Status:    StatusExposed,
			ToolName:  "tasks_get_task_list",
			Group:     "lists",
		},
		{
			SDKMethod: "Client.ListTasks",
			Status:    StatusExposed,
			ToolName:  "tasks_list_tasks",
			Group:     "tasks",
		},
		{
			SDKMethod: "Client.GetTask",
			Status:    StatusExposed,
			ToolName:  "tasks_get_task",
			Group:     "tasks",
		},
		{
			SDKMethod: "Client.InsertTask",
			Status:    StatusExposed,
			ToolName:  "tasks_create_task",
			Group:     groupTasksWrite,
		},
		{
			SDKMethod: "Client.EditTask",
			Status:    StatusExposed,
			ToolName:  "tasks_update_task",
			Group:     groupTasksWrite,
		},
		{
			SDKMethod: "Client.MoveTask",
			Status:    StatusExposed,
			ToolName:  "tasks_move_task",
			Group:     groupTasksWrite,
		},
		{
			SDKMethod: "Client.CreateTaskList",
			Status:    StatusExposed,
			ToolName:  "tasks_create_task_list",
			Group:     groupTasksWrite,
		},
		{
			SDKMethod: "Client.EditTaskList",
			Status:    StatusExposed,
			ToolName:  "tasks_rename_task_list",
			Group:     groupTasksWrite,
		},
		{
			SDKMethod: "Client.ClearTasks",
			Status:    StatusExposed,
			ToolName:  "tasks_clear_completed_tasks",
			Group:     groupTasksWrite,
		},
		{
			SDKMethod: "Client.DeleteTask",
			Status:    StatusExposed,
			ToolName:  "tasks_delete_task",
			Group:     groupPermanentDelete,
		},
		{
			SDKMethod: "Client.DeleteTaskList",
			Status:    StatusExposed,
			ToolName:  "tasks_delete_task_list",
			Group:     groupPermanentDelete,
		},
		{
			SDKMethod: "Client.BatchExecute",
			Status:    StatusExcluded,
			Reason:    "Executes multiple heterogeneous operations in one batch without individual human confirmation previews.",
		},
		{
			SDKMethod: "Client.BulkInsertTasks",
			Status:    StatusExcluded,
			Reason:    "Inserts multiple tasks in bulk without per-task confirmation previews.",
		},
		{
			SDKMethod: "Client.ListAllTasks",
			Status:    StatusExcluded,
			Reason:    "Unbounded cross-list enumeration; replaced by bounded per-list tasks_list_tasks, tasks_list_pending_tasks, and tasks_list_overdue_tasks.",
		},
		{
			SDKMethod: "Client.UpdateTask",
			Status:    StatusExcluded,
			Reason:    "Full PUT replacement of a task; replaced by tasks_update_task (PATCH via EditTask) with before/after diff preview.",
		},
		{
			SDKMethod: "Client.UpdateTaskFull",
			Status:    StatusExcluded,
			Reason:    "Full PUT replacement of a task; replaced by tasks_update_task (PATCH via EditTask) with before/after diff preview.",
		},
		{
			SDKMethod: "Client.UpdateTaskList",
			Status:    StatusExcluded,
			Reason:    "Full PUT replacement of a task list; replaced by tasks_rename_task_list (PATCH via EditTaskList) with before/after title preview.",
		},
		{
			SDKMethod: "Client.CreateTask",
			Status:    StatusExcluded,
			Reason:    "Go convenience helper over InsertTask; already exposed via tasks_create_task with confirmation preview.",
		},
		{
			SDKMethod: "Client.ListDueTasks",
			Status:    StatusExcluded,
			Reason:    "Go convenience helper over ListTasks; already exposed via tasks_list_pending_tasks and tasks_list_overdue_tasks.",
		},
		{
			SDKMethod: "Client.CompleteTask",
			Status:    StatusExcluded,
			Reason:    "Go convenience helper over EditTask; already exposed via tasks_complete_task with before/after status and subtask preview.",
		},
		{
			SDKMethod: "Client.ReopenTask",
			Status:    StatusExcluded,
			Reason:    "Go convenience helper over EditTask; already exposed via tasks_reopen_task with before/after status preview.",
		},
		{
			SDKMethod: "Client.MoveTaskToList",
			Status:    StatusExcluded,
			Reason:    "Go convenience helper over MoveTask; already exposed via tasks_move_task with before/after list and subtask preview.",
		},
		{
			SDKMethod: "Client.ClearCompletedTasks",
			Status:    StatusExcluded,
			Reason:    "Go convenience helper over ClearTasks; already exposed via tasks_clear_completed_tasks with explicit hiding-only notice.",
		},
		{
			SDKMethod: "Client.RemoveTaskList",
			Status:    StatusExcluded,
			Reason:    "Go convenience helper over DeleteTaskList; already exposed via tasks_delete_task_list with permanent deletion impact preview.",
		},
	}
}
