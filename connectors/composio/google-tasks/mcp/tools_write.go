package tasksmcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// writeTools returns the 8 confirmed write tools registered under the isolated
// "tasks_write" group when WithTasksWrite() is enabled.
func writeTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolCreateTask(reg),
		toolUpdateTask(reg),
		toolCompleteTask(reg),
		toolReopenTask(reg),
		toolMoveTask(reg),
		toolCreateTaskList(reg),
		toolRenameTaskList(reg),
		toolClearCompletedTasks(reg),
	}
}

// toolCreateTask implements tasks_create_task.
func toolCreateTask(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_task",
		Group:               groupTasksWrite,
		Description:         "Create a new Google Task in a task list. Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Google Task", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from tasks_list_accounts.",
				},
				"task_list_id": map[string]any{
					"type":        "string",
					"description": "Target task list ID (defaults to @default).",
				},
				"title": map[string]any{
					"type":        "string",
					"description": "Title of the new task.",
				},
				"notes": map[string]any{
					"type":        "string",
					"description": "Optional notes or details for the task.",
				},
				"due": map[string]any{
					"type":        "string",
					"description": "Optional due date in YYYY-MM-DD format.",
				},
				"parent_task_id": map[string]any{
					"type":        "string",
					"description": "Optional parent task ID to create this task as a subtask.",
				},
				"previous_task_id": map[string]any{
					"type":        "string",
					"description": "Optional previous sibling task ID for positioning.",
				},
			},
			"required":             []string{"title"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			listID, err := resolveTaskListID(call, false)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			title, err := validateRequiredTitle(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			notes, err := call.String("notes")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if err = validateNotesLength(notes); err != nil {
				return sdkmcp.Preview{}, err
			}
			dueDate, _, err := parseOptionalDueRFC3339(call, "due")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			parentID, err := validateOptionalIdentifier(call, "parent_task_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			prevID, err := validateOptionalIdentifier(call, "previous_task_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			tl, err := fetchTaskListStrict(ctx, acc.Client.tasks, listID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			parentDisplay := "(none)"
			if parentID != "" {
				pt, pErr := fetchTaskStrict(ctx, acc.Client.tasks, tl.ID, parentID)
				if pErr != nil {
					return sdkmcp.Preview{}, pErr
				}
				parentDisplay = formatTaskLabel(pt)
			}
			prevDisplay := "(none)"
			if prevID != "" {
				st, sErr := fetchTaskStrict(ctx, acc.Client.tasks, tl.ID, prevID)
				if sErr != nil {
					return sdkmcp.Preview{}, sErr
				}
				prevDisplay = formatTaskLabel(st)
			}
			dueDisplay := "(none)"
			if dueDate != "" {
				dueDisplay = dueDate
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"Create Google Task on %s.\nAccount: %s\nTask list: %s\nTitle: %s\n%s\nDue: %s\nParent task: %s\nPrevious sibling: %s",
					formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					formatTaskListLabel(tl),
					sdkmcp.QuotePreviewLabel(title),
					formatPreviewField("Notes", notes),
					dueDisplay,
					parentDisplay,
					prevDisplay,
				),
				Details: map[string]any{
					"account":          acc.Alias,
					"task_list_id":     tl.ID,
					"task_list_title":  tl.Title,
					"title":            title,
					"notes":            notes,
					"due":              dueDate,
					"parent_task_id":   parentID,
					"previous_task_id": prevID,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			listID, err := resolveTaskListID(call, false)
			if err != nil {
				return nil, err
			}
			title, err := validateRequiredTitle(call)
			if err != nil {
				return nil, err
			}
			notes, err := call.String("notes")
			if err != nil {
				return nil, err
			}
			if err = validateNotesLength(notes); err != nil {
				return nil, err
			}
			_, dueRFC, err := parseOptionalDueRFC3339(call, "due")
			if err != nil {
				return nil, err
			}
			parentID, err := validateOptionalIdentifier(call, "parent_task_id")
			if err != nil {
				return nil, err
			}
			prevID, err := validateOptionalIdentifier(call, "previous_task_id")
			if err != nil {
				return nil, err
			}
			tl, err := fetchTaskListStrict(ctx, acc.Client.tasks, listID)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tasks.InsertTask(ctx, tasks.InsertTaskParams{
				TasklistID:   tl.ID,
				Title:        title,
				Notes:        notes,
				Due:          dueRFC,
				TaskParent:   parentID,
				TaskPrevious: prevID,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			created, err := validateTaskWriteResult(res.Data, "", "create_task")
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account":      acc.Alias,
				"task_list_id": tl.ID,
				"task":         formatTaskOutput(created),
			}, nil
		},
	}
}

// updateTaskInput holds parsed and validated changes for tasks_update_task.
type updateTaskInput struct {
	// listID is the requested task list identifier.
	listID string
	// taskID is the target task identifier.
	taskID string
	// hasTitle reports whether title was supplied.
	hasTitle bool
	// title is the new title when hasTitle is true.
	title string
	// hasNotes reports whether notes was supplied.
	hasNotes bool
	// notes is the new notes body when hasNotes is true.
	notes string
	// hasDue reports whether due was supplied.
	hasDue bool
	// dueDate is the new YYYY-MM-DD date when hasDue is true.
	dueDate string
	// dueRFC is the RFC 3339 representation of dueDate.
	dueRFC string
}

// parseUpdateTaskInput parses and validates arguments for tasks_update_task.
func parseUpdateTaskInput(call sdkmcp.ToolCall) (updateTaskInput, error) {
	listID, err := resolveTaskListID(call, false)
	if err != nil {
		return updateTaskInput{}, err
	}
	rawTaskID, err := call.String("task_id")
	if err != nil {
		return updateTaskInput{}, err
	}
	taskID, err := validateIdentifier("task_id", rawTaskID)
	if err != nil {
		return updateTaskInput{}, err
	}
	in := updateTaskInput{listID: listID, taskID: taskID}
	if _, ok := call.Arguments["title"]; ok {
		in.hasTitle = true
		in.title, err = validateRequiredTitle(call)
		if err != nil {
			return updateTaskInput{}, err
		}
	}
	if _, ok := call.Arguments["notes"]; ok {
		in.hasNotes = true
		in.notes, err = call.String("notes")
		if err != nil {
			return updateTaskInput{}, err
		}
		if strings.TrimSpace(in.notes) == "" {
			return updateTaskInput{}, sdkmcp.NewToolError(
				"invalid_arguments",
				`Clearing "notes" with an empty string is not supported because the underlying PATCH request omits empty notes.`,
				"Provide non-empty replacement notes, or clear notes directly in Google Tasks.",
			)
		}
		if err = validateNotesLength(in.notes); err != nil {
			return updateTaskInput{}, err
		}
	}
	if _, ok := call.Arguments["due"]; ok {
		in.hasDue = true
		in.dueDate, in.dueRFC, err = parseOptionalDueRFC3339(call, "due")
		if err != nil {
			return updateTaskInput{}, err
		}
		if in.dueDate == "" {
			return updateTaskInput{}, sdkmcp.NewToolError(
				"invalid_arguments",
				"Parameter \"due\" must be a valid YYYY-MM-DD date when provided.",
				"Pass due in YYYY-MM-DD format or omit it.",
			)
		}
	}
	if !in.hasTitle && !in.hasNotes && !in.hasDue {
		return updateTaskInput{}, sdkmcp.NewToolError(
			"invalid_arguments",
			"At least one of title, notes, or due must be provided to update a task.",
			"Specify title, notes, or due to change.",
		)
	}
	return in, nil
}

// toolUpdateTask implements tasks_update_task.
func toolUpdateTask(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_task",
		Group:               groupTasksWrite,
		Description:         "Edit title, notes, or due date of an existing Google Task showing before and after values. Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update Google Task", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from tasks_list_accounts.",
				},
				"task_list_id": map[string]any{
					"type":        "string",
					"description": "Task list ID containing the task (defaults to @default).",
				},
				"task_id": map[string]any{
					"type":        "string",
					"description": "ID of the task to edit.",
				},
				"title": map[string]any{
					"type":        "string",
					"description": "Optional new task title.",
				},
				"notes": map[string]any{
					"type":        "string",
					"description": "Optional new task notes.",
				},
				"due": map[string]any{
					"type":        "string",
					"description": "Optional new due date in YYYY-MM-DD format.",
				},
			},
			"required":             []string{"task_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, err := parseUpdateTaskInput(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			tl, err := fetchTaskListStrict(ctx, acc.Client.tasks, in.listID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cur, err := fetchTaskStrict(ctx, acc.Client.tasks, tl.ID, in.taskID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var changes []string
			if in.hasTitle && in.title != cur.Title {
				changes = append(changes, fmt.Sprintf("Title: %s -> %s", sdkmcp.QuotePreviewLabel(cur.Title), sdkmcp.QuotePreviewLabel(in.title)))
			}
			if in.hasNotes && in.notes != cur.Notes {
				changes = append(changes, fmt.Sprintf("%s\n%s", formatPreviewField("Notes (before)", cur.Notes), formatPreviewField("Notes (after)", in.notes)))
			}
			if in.hasDue && in.dueDate != cur.Due {
				curDue := "(none)"
				if cur.Due != "" {
					curDue = cur.Due
				}
				changes = append(changes, fmt.Sprintf("Due: %s -> %s", curDue, in.dueDate))
			}
			if len(changes) == 0 {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_arguments",
					fmt.Sprintf("Task %s already has the requested field values.", in.taskID),
					"Provide at least one different value to update.",
				)
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"Update Google Task %s on %s.\nAccount: %s\nTask list: %s\nTask: %s\nChanges:\n%s",
					formatTaskLabel(cur),
					formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					formatTaskListLabel(tl),
					formatTaskLabel(cur),
					strings.Join(changes, "\n"),
				),
				Details: map[string]any{
					"account":      acc.Alias,
					"task_list_id": tl.ID,
					"task_id":      cur.ID,
					"changes":      changes,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			in, err := parseUpdateTaskInput(call)
			if err != nil {
				return nil, err
			}
			tl, err := fetchTaskListStrict(ctx, acc.Client.tasks, in.listID)
			if err != nil {
				return nil, err
			}
			cur, err := fetchTaskStrict(ctx, acc.Client.tasks, tl.ID, in.taskID)
			if err != nil {
				return nil, err
			}
			params := tasks.EditTaskParams{
				TasklistID: tl.ID,
				TaskID:     cur.ID,
				ID:         cur.ID,
			}
			changed := false
			if in.hasTitle && in.title != cur.Title {
				params.Title = in.title
				changed = true
			}
			if in.hasNotes && in.notes != cur.Notes {
				params.Notes = in.notes
				changed = true
			}
			if in.hasDue && in.dueDate != cur.Due {
				params.Due = in.dueRFC
				changed = true
			}
			if !changed {
				return nil, sdkmcp.NewToolError(
					"invalid_arguments",
					fmt.Sprintf("Task %s already has the requested field values.", in.taskID),
					"Provide at least one different value to update.",
				)
			}
			res, _, err := acc.Client.tasks.EditTask(ctx, params)
			if err != nil {
				return nil, mapWriteError(err)
			}
			updated, err := validateTaskWriteResult(res.Data, cur.ID, "update_task")
			if err != nil {
				return nil, err
			}
			if (params.Title != "" && updated.Title != params.Title) ||
				(params.Notes != "" && updated.Notes != params.Notes) ||
				(params.Due != "" && updated.Due != in.dueDate) {
				return nil, sdkmcp.NewToolError(
					"uncertain_outcome",
					"Google Tasks update_task response did not reflect all requested field changes.",
					"Inspect the task with tasks_get_task before retrying.",
				)
			}
			return map[string]any{
				"account":      acc.Alias,
				"task_list_id": tl.ID,
				"task":         formatTaskOutput(updated),
			}, nil
		},
	}
}

// toolTaskStatusTransition builds complete_task or reopen_task with shared
// validation, before/after preview, and no-op refusal.
func toolTaskStatusTransition(reg *AccountRegistry, name, description, targetStatus, verb string) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                name,
		Group:               groupTasksWrite,
		Description:         description,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations(verb+" Google Task", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from tasks_list_accounts.",
				},
				"task_list_id": map[string]any{
					"type":        "string",
					"description": "Task list ID containing the task (defaults to @default).",
				},
				"task_id": map[string]any{
					"type":        "string",
					"description": "ID of the task to update.",
				},
			},
			"required":             []string{"task_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			listID, err := resolveTaskListID(call, false)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawTaskID, err := call.String("task_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			taskID, err := validateIdentifier("task_id", rawTaskID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			tl, err := fetchTaskListStrict(ctx, acc.Client.tasks, listID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cur, err := fetchTaskStrict(ctx, acc.Client.tasks, tl.ID, taskID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if cur.Status == targetStatus {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_arguments",
					fmt.Sprintf("Task %s is already in status %q.", cur.ID, targetStatus),
					"No status change is needed.",
				)
			}
			dueDisplay := "(none)"
			if cur.Due != "" {
				dueDisplay = cur.Due
			}
			subtasksLine := ""
			if targetStatus == statusCompleted {
				subtasksLine = "\nSubtasks: " + summarizeSubtasks(ctx, acc.Client.tasks, tl.ID, cur.ID, "completing a parent task in Google Tasks also marks its subtasks as completed")
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"%s Google Task %s on %s.\nAccount: %s\nTask list: %s\nTask: %s\nStatus: %s -> %s\nDue: %s\n%s%s",
					verb,
					formatTaskLabel(cur),
					formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					formatTaskListLabel(tl),
					formatTaskLabel(cur),
					cur.Status,
					targetStatus,
					dueDisplay,
					formatPreviewField("Notes", cur.Notes),
					subtasksLine,
				),
				Details: map[string]any{
					"account":       acc.Alias,
					"task_list_id":  tl.ID,
					"task_id":       cur.ID,
					"before_status": cur.Status,
					"after_status":  targetStatus,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			listID, err := resolveTaskListID(call, false)
			if err != nil {
				return nil, err
			}
			rawTaskID, err := call.String("task_id")
			if err != nil {
				return nil, err
			}
			taskID, err := validateIdentifier("task_id", rawTaskID)
			if err != nil {
				return nil, err
			}
			tl, err := fetchTaskListStrict(ctx, acc.Client.tasks, listID)
			if err != nil {
				return nil, err
			}
			cur, err := fetchTaskStrict(ctx, acc.Client.tasks, tl.ID, taskID)
			if err != nil {
				return nil, err
			}
			if cur.Status == targetStatus {
				return nil, sdkmcp.NewToolError(
					"invalid_arguments",
					fmt.Sprintf("Task %s is already in status %q.", cur.ID, targetStatus),
					"No status change is needed.",
				)
			}
			res, _, err := acc.Client.tasks.EditTask(ctx, tasks.EditTaskParams{
				TasklistID: tl.ID,
				TaskID:     cur.ID,
				ID:         cur.ID,
				Status:     targetStatus,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			updated, err := validateTaskWriteResult(res.Data, cur.ID, name)
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account":      acc.Alias,
				"task_list_id": tl.ID,
				"task":         formatTaskOutput(updated),
			}, nil
		},
	}
}

// toolCompleteTask implements tasks_complete_task.
func toolCompleteTask(reg *AccountRegistry) sdkmcp.Tool {
	return toolTaskStatusTransition(
		reg,
		"complete_task",
		"Mark a pending Google Task as completed. Requires human confirmation.",
		statusCompleted,
		"Complete",
	)
}

// toolReopenTask implements tasks_reopen_task.
func toolReopenTask(reg *AccountRegistry) sdkmcp.Tool {
	return toolTaskStatusTransition(
		reg,
		"reopen_task",
		"Reopen a completed Google Task (status needsAction). Requires human confirmation.",
		statusNeedsAction,
		"Reopen",
	)
}

// toolMoveTask implements tasks_move_task.
func toolMoveTask(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "move_task",
		Group:               groupTasksWrite,
		Description:         "Move a Google Task to another list or reposition it under a parent/sibling task. Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Move Google Task", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from tasks_list_accounts.",
				},
				"task_list_id": map[string]any{
					"type":        "string",
					"description": "Current task list ID (defaults to @default).",
				},
				"task_id": map[string]any{
					"type":        "string",
					"description": "ID of the task to move.",
				},
				"destination_task_list_id": map[string]any{
					"type":        "string",
					"description": "Optional destination task list ID to move the task into.",
				},
				"parent_task_id": map[string]any{
					"type":        "string",
					"description": "Optional new parent task ID within the same list.",
				},
				"previous_task_id": map[string]any{
					"type":        "string",
					"description": "Optional new previous sibling task ID.",
				},
			},
			"required":             []string{"task_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			srcListID, err := resolveTaskListID(call, false)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawTaskID, err := call.String("task_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			taskID, err := validateIdentifier("task_id", rawTaskID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			destListID, err := validateOptionalIdentifier(call, "destination_task_list_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			parentID, err := validateOptionalIdentifier(call, "parent_task_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			prevID, err := validateOptionalIdentifier(call, "previous_task_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if destListID == "" && parentID == "" && prevID == "" {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_arguments",
					"Specify at least one of destination_task_list_id, parent_task_id, or previous_task_id.",
					"Provide the destination list or new parent/sibling task.",
				)
			}
			if destListID != "" && parentID != "" {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_arguments",
					"destination_task_list_id and parent_task_id cannot be combined in one move.",
					"Move the task to the destination list first, then reparent it if needed.",
				)
			}
			srcList, err := fetchTaskListStrict(ctx, acc.Client.tasks, srcListID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cur, err := fetchTaskStrict(ctx, acc.Client.tasks, srcList.ID, taskID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			destList := srcList
			if destListID != "" {
				destList, err = fetchTaskListStrict(ctx, acc.Client.tasks, destListID)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
			}
			parentDisplay := "(none)"
			if parentID != "" {
				pt, pErr := fetchTaskStrict(ctx, acc.Client.tasks, destList.ID, parentID)
				if pErr != nil {
					return sdkmcp.Preview{}, pErr
				}
				parentDisplay = formatTaskLabel(pt)
			}
			prevDisplay := "(none)"
			if prevID != "" {
				st, sErr := fetchTaskStrict(ctx, acc.Client.tasks, destList.ID, prevID)
				if sErr != nil {
					return sdkmcp.Preview{}, sErr
				}
				prevDisplay = formatTaskLabel(st)
			}
			subtasksSummary := summarizeSubtasks(ctx, acc.Client.tasks, srcList.ID, cur.ID, "moving a task moves its subtasks along with it")
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"Move Google Task %s on %s.\nAccount: %s\nTask: %s\nTask list: %s -> %s\nNew parent: %s\nNew previous sibling: %s\nSubtasks: %s",
					formatTaskLabel(cur),
					formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					formatTaskLabel(cur),
					formatTaskListLabel(srcList),
					formatTaskListLabel(destList),
					parentDisplay,
					prevDisplay,
					subtasksSummary,
				),
				Details: map[string]any{
					"account":                  acc.Alias,
					"task_id":                  cur.ID,
					"source_task_list_id":      srcList.ID,
					"destination_task_list_id": destList.ID,
					"parent_task_id":           parentID,
					"previous_task_id":         prevID,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			srcListID, err := resolveTaskListID(call, false)
			if err != nil {
				return nil, err
			}
			rawTaskID, err := call.String("task_id")
			if err != nil {
				return nil, err
			}
			taskID, err := validateIdentifier("task_id", rawTaskID)
			if err != nil {
				return nil, err
			}
			destListID, err := validateOptionalIdentifier(call, "destination_task_list_id")
			if err != nil {
				return nil, err
			}
			parentID, err := validateOptionalIdentifier(call, "parent_task_id")
			if err != nil {
				return nil, err
			}
			prevID, err := validateOptionalIdentifier(call, "previous_task_id")
			if err != nil {
				return nil, err
			}
			if destListID == "" && parentID == "" && prevID == "" {
				return nil, sdkmcp.NewToolError(
					"invalid_arguments",
					"Specify at least one of destination_task_list_id, parent_task_id, or previous_task_id.",
					"Provide the destination list or new parent/sibling task.",
				)
			}
			if destListID != "" && parentID != "" {
				return nil, sdkmcp.NewToolError(
					"invalid_arguments",
					"destination_task_list_id and parent_task_id cannot be combined in one move.",
					"Move the task to the destination list first, then reparent it if needed.",
				)
			}
			srcList, err := fetchTaskListStrict(ctx, acc.Client.tasks, srcListID)
			if err != nil {
				return nil, err
			}
			if _, err = fetchTaskStrict(ctx, acc.Client.tasks, srcList.ID, taskID); err != nil {
				return nil, err
			}
			resolvedDestID := ""
			if destListID != "" {
				dl, dErr := fetchTaskListStrict(ctx, acc.Client.tasks, destListID)
				if dErr != nil {
					return nil, dErr
				}
				resolvedDestID = dl.ID
			}
			res, _, err := acc.Client.tasks.MoveTask(ctx, tasks.MoveTaskParams{
				Tasklist:            srcList.ID,
				Task:                taskID,
				DestinationTasklist: resolvedDestID,
				Parent:              parentID,
				Previous:            prevID,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			expectedID := taskID
			if resolvedDestID != "" && resolvedDestID != srcList.ID {
				expectedID = ""
			}
			moved, err := validateTaskWriteResult(res.Data, expectedID, "move_task")
			if err != nil {
				return nil, err
			}
			outListID := srcList.ID
			if resolvedDestID != "" {
				outListID = resolvedDestID
			}
			return map[string]any{
				"account":      acc.Alias,
				"task_list_id": outListID,
				"task":         formatTaskOutput(moved),
			}, nil
		},
	}
}

// toolCreateTaskList implements tasks_create_task_list.
func toolCreateTaskList(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_task_list",
		Group:               groupTasksWrite,
		Description:         "Create a new Google Tasks list. Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Google Tasks list", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from tasks_list_accounts.",
				},
				"title": map[string]any{
					"type":        "string",
					"description": "Title of the new task list.",
				},
			},
			"required":             []string{"title"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			title, err := validateRequiredTitle(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"Create Google Tasks list on %s.\nAccount: %s\nTitle: %s",
					formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					sdkmcp.QuotePreviewLabel(title),
				),
				Details: map[string]any{
					"account": acc.Alias,
					"title":   title,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			title, err := validateRequiredTitle(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tasks.CreateTaskList(ctx, tasks.CreateTaskListParams{
				TasklistTitle: title,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			created, err := validateTaskListWriteResult(res.Data, "", "create_task_list")
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account":   acc.Alias,
				"task_list": formatTaskListOutput(created),
			}, nil
		},
	}
}

// toolRenameTaskList implements tasks_rename_task_list.
func toolRenameTaskList(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "rename_task_list",
		Group:               groupTasksWrite,
		Description:         "Rename an existing Google Tasks list showing before and after titles. Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Rename Google Tasks list", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from tasks_list_accounts.",
				},
				"task_list_id": map[string]any{
					"type":        "string",
					"description": "ID of the task list to rename.",
				},
				"title": map[string]any{
					"type":        "string",
					"description": "New title for the task list.",
				},
			},
			"required":             []string{"task_list_id", "title"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			listID, err := resolveTaskListID(call, true)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			newTitle, err := validateRequiredTitle(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			tl, err := fetchTaskListStrict(ctx, acc.Client.tasks, listID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if tl.Title == newTitle {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_arguments",
					fmt.Sprintf("Task list %s already has title %s.", tl.ID, sdkmcp.QuotePreviewLabel(newTitle)),
					"Provide a different title to rename the list.",
				)
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"Rename Google Tasks list %s on %s.\nAccount: %s\nTask list ID: %s\nTitle: %s -> %s",
					formatTaskListLabel(tl),
					formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					tl.ID,
					sdkmcp.QuotePreviewLabel(tl.Title),
					sdkmcp.QuotePreviewLabel(newTitle),
				),
				Details: map[string]any{
					"account":      acc.Alias,
					"task_list_id": tl.ID,
					"before_title": tl.Title,
					"after_title":  newTitle,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			listID, err := resolveTaskListID(call, true)
			if err != nil {
				return nil, err
			}
			newTitle, err := validateRequiredTitle(call)
			if err != nil {
				return nil, err
			}
			tl, err := fetchTaskListStrict(ctx, acc.Client.tasks, listID)
			if err != nil {
				return nil, err
			}
			if tl.Title == newTitle {
				return nil, sdkmcp.NewToolError(
					"invalid_arguments",
					fmt.Sprintf("Task list %s already has title %s.", tl.ID, sdkmcp.QuotePreviewLabel(newTitle)),
					"Provide a different title to rename the list.",
				)
			}
			res, _, err := acc.Client.tasks.EditTaskList(ctx, tasks.EditTaskListParams{
				TasklistID:   tl.ID,
				UpdatedTitle: newTitle,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			updated, err := validateTaskListWriteResult(res.Data, tl.ID, "rename_task_list")
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account":   acc.Alias,
				"task_list": formatTaskListOutput(updated),
			}, nil
		},
	}
}

// toolClearCompletedTasks implements tasks_clear_completed_tasks.
func toolClearCompletedTasks(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "clear_completed_tasks",
		Group:               groupTasksWrite,
		Description:         "Hide completed tasks from the default view of a Google Tasks list (does not permanently delete them). Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Hide completed Google Tasks", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from tasks_list_accounts.",
				},
				"task_list_id": map[string]any{
					"type":        "string",
					"description": "Task list ID to clear completed tasks from (defaults to @default).",
				},
			},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			listID, err := resolveTaskListID(call, false)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			tl, err := fetchTaskListStrict(ctx, acc.Client.tasks, listID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			showCompleted := true
			showHidden := false
			maxRes := int64(maxListLimit)
			tasksRes, _, err := acc.Client.tasks.ListTasks(ctx, tasks.ListTasksParams{
				TasklistID:    tl.ID,
				MaxResults:    &maxRes,
				ShowCompleted: &showCompleted,
				ShowHidden:    &showHidden,
			})
			affectedSummary := "unknown (could not list completed tasks)"
			if err == nil {
				page := decodeTasksPage(tasksRes.Data)
				var completed int
				for _, item := range page.Items {
					if item.Status == statusCompleted && !item.Hidden {
						completed++
					}
				}
				complete := isPageComplete(len(page.Items), page.TotalReported, page.NextPageToken, page.Truncated)
				if complete {
					affectedSummary = fmt.Sprintf("%d completed task(s) will be hidden", completed)
				} else {
					affectedSummary = fmt.Sprintf("at least %d completed task(s) will be hidden (paginated; more may exist)", completed)
				}
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"Hide completed tasks in Google Tasks list %s on %s.\nAccount: %s\nTask list: %s\nAffected tasks: %s\nNOTE: Google Tasks clear only hides completed tasks (hidden=true) from the default view; it does NOT permanently delete them.",
					formatTaskListLabel(tl),
					formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					formatTaskListLabel(tl),
					affectedSummary,
				),
				Details: map[string]any{
					"account":        acc.Alias,
					"task_list_id":   tl.ID,
					"affected_tasks": affectedSummary,
					"effect":         "hides_completed_only",
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			listID, err := resolveTaskListID(call, false)
			if err != nil {
				return nil, err
			}
			tl, err := fetchTaskListStrict(ctx, acc.Client.tasks, listID)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tasks.ClearTasks(ctx, tasks.ClearTasksParams{Tasklist: tl.ID})
			if err != nil {
				return nil, mapWriteError(err)
			}
			if err = verifyActionConfirmation(res, tl.ID, "clear_completed_tasks"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":             acc.Alias,
				"task_list_id":        tl.ID,
				"status":              "cleared",
				"permanently_deleted": false,
				"note":                "Completed tasks were marked hidden in the default view, not permanently deleted.",
			}, nil
		},
	}
}
