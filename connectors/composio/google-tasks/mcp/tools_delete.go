package tasksmcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// deleteTools returns the 2 irreversible deletion tools registered under the
// isolated "permanent_delete" group when WithPermanentDelete() is enabled.
func deleteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolDeleteTask(reg),
		toolDeleteTaskList(reg),
	}
}

// toolDeleteTask implements tasks_delete_task.
func toolDeleteTask(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_task",
		Group:               groupPermanentDelete,
		Description:         "Permanently delete a Google Task. This action cannot be undone and requires human confirmation.",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete Google Task", true),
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
					"description": "ID of the task to permanently delete.",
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
			dueDisplay := "(none)"
			if cur.Due != "" {
				dueDisplay = cur.Due
			}
			subtasksSummary := summarizeSubtasks(ctx, acc.Client.tasks, tl.ID, cur.ID, "deleting a parent task in Google Tasks also permanently deletes its subtasks")
			assignedWarn := formatAssignedTaskWarning(cur, "deleting an assigned task permanently deletes BOTH this task and the original task on the assignment surface; unassign it there to keep the original.")
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"PERMANENTLY delete Google Task %s on %s.\nAccount: %s\nTask list: %s\nTask: %s\nStatus: %s\nDue: %s\n%s\nSubtasks: %s%s\nWARNING: Permanent deletion cannot be undone.",
					formatTaskLabel(cur),
					formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					formatTaskListLabel(tl),
					formatTaskLabel(cur),
					cur.Status,
					dueDisplay,
					formatPreviewField("Notes", cur.Notes),
					subtasksSummary,
					assignedWarn,
				),
				Details: map[string]any{
					"account":      acc.Alias,
					"task_list_id": tl.ID,
					"task_id":      cur.ID,
					"title":        cur.Title,
					"status":       cur.Status,
					"due":          cur.Due,
					"subtasks":     subtasksSummary,
					"assigned":     cur.Assigned,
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
			if _, err = fetchTaskStrict(ctx, acc.Client.tasks, tl.ID, taskID); err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tasks.DeleteTask(ctx, tasks.DeleteTaskParams{
				TasklistID: tl.ID,
				TaskID:     taskID,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			if err = verifyActionConfirmation(res, taskID, "delete_task"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":      acc.Alias,
				"task_list_id": tl.ID,
				"task_id":      taskID,
				"deleted":      true,
			}, nil
		},
	}
}

// toolDeleteTaskList implements tasks_delete_task_list.
func toolDeleteTaskList(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_task_list",
		Group:               groupPermanentDelete,
		Description:         "Permanently delete a Google Tasks list and every task inside it. This action cannot be undone and requires human confirmation.",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete Google Tasks list", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from tasks_list_accounts.",
				},
				"task_list_id": map[string]any{
					"type":        "string",
					"description": "ID of the task list to permanently delete.",
				},
			},
			"required":             []string{"task_list_id"},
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
			if listID == tasks.DefaultTaskListID {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_arguments",
					"The user's default Google Tasks list (@default) cannot be deleted.",
					"Choose a non-default task list ID to delete.",
				)
			}
			tl, err := fetchTaskListStrict(ctx, acc.Client.tasks, listID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			showCompleted := true
			showHidden := true
			maxRes := int64(maxListLimit)
			tasksRes, _, err := acc.Client.tasks.ListTasks(ctx, tasks.ListTasksParams{
				TasklistID:    tl.ID,
				MaxResults:    &maxRes,
				ShowCompleted: &showCompleted,
				ShowHidden:    &showHidden,
			})
			if err != nil {
				return sdkmcp.Preview{}, mapReadError(err)
			}
			page := decodeTasksPage(tasksRes.Data)
			complete := isPageComplete(len(page.Items), page.TotalReported, page.NextPageToken, page.Truncated)
			var hiddenCount int
			for _, item := range page.Items {
				if item.Hidden {
					hiddenCount++
				}
			}
			var tasksLost string
			if complete {
				tasksLost = fmt.Sprintf("%d task(s) (including %d hidden) will be permanently deleted with this list", len(page.Items), hiddenCount)
			} else {
				tasksLost = fmt.Sprintf("at least %d task(s) (including %d hidden; paginated, more tasks will also be permanently deleted with this list)", len(page.Items), hiddenCount)
			}
			if len(page.Items) > 0 {
				const maxSample = 5
				sample := make([]string, 0, min(len(page.Items), maxSample))
				for i, item := range page.Items {
					if i >= maxSample {
						break
					}
					sample = append(sample, formatTaskLabel(item))
				}
				if len(page.Items) > maxSample || !complete {
					tasksLost += fmt.Sprintf(" [including: %s, ...]", strings.Join(sample, ", "))
				} else {
					tasksLost += fmt.Sprintf(" [%s]", strings.Join(sample, ", "))
				}
			}
			const assignedNote = "unknown (Composio list_tasks does not expose showAssigned; per Google Tasks API documentation, if this list contains tasks assigned from Google Docs or Google Chat, BOTH the assigned tasks and the original tasks on those surfaces will be permanently deleted)"
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"PERMANENTLY delete Google Tasks list %s on %s.\nAccount: %s\nTask list: %s\nTasks lost: %s\nAssigned tasks: %s\nWARNING: Permanent deletion of the task list and all its tasks cannot be undone.",
					formatTaskListLabel(tl),
					formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					formatTaskListLabel(tl),
					tasksLost,
					assignedNote,
				),
				Details: map[string]any{
					"account":        acc.Alias,
					"task_list_id":   tl.ID,
					"title":          tl.Title,
					"tasks_lost":     tasksLost,
					"hidden_count":   hiddenCount,
					"assigned_tasks": "unknown",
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
			if listID == tasks.DefaultTaskListID {
				return nil, sdkmcp.NewToolError(
					"invalid_arguments",
					"The user's default Google Tasks list (@default) cannot be deleted.",
					"Choose a non-default task list ID to delete.",
				)
			}
			tl, err := fetchTaskListStrict(ctx, acc.Client.tasks, listID)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tasks.DeleteTaskList(ctx, tasks.DeleteTaskListParams{
				TasklistID: tl.ID,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			if err = verifyActionConfirmation(res, tl.ID, "delete_task_list"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":      acc.Alias,
				"task_list_id": tl.ID,
				"deleted":      true,
			}, nil
		},
	}
}
