package tasksmcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// defaultTools builds the read-only default Google Tasks profile.
func defaultTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListAccounts(reg),
		toolListTaskLists(reg),
		toolGetTaskList(reg),
		toolListTasks(reg),
		toolListPendingTasks(reg),
		toolListOverdueTasks(reg, cfg),
		toolGetTask(reg),
	}
}

// toolListAccounts lists registered Google Tasks accounts for the
// authenticated user.
func toolListAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Group:       "accounts",
		Default:     true,
		Description: "List the Google Tasks accounts registered for the authenticated user (aliases and labels only; no secrets).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List registered Google Tasks accounts"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			_ = ctx
			summaries := reg.List(call.Identity.Subject)
			items := make([]map[string]any, 0, len(summaries))
			for _, s := range summaries {
				items = append(items, map[string]any{
					"alias": s.Alias,
					"label": s.Label,
				})
			}
			return map[string]any{
				"accounts": items,
				"count":    len(items),
				"complete": true,
			}, nil
		},
	}
}

// toolListTaskLists lists Google Tasks lists for the selected account.
func toolListTaskLists(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_task_lists",
		Group:       "lists",
		Default:     true,
		Description: "List Google Tasks lists for the registered account. Titles and links are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Tasks lists"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum task lists to return per page (1-100, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, defaultListLimit)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}

			maxRes := int64(limit)
			res, _, err := acc.Client.tasks.ListTaskLists(ctx, tasks.ListTaskListsParams{
				MaxResults: &maxRes,
				PageToken:  strings.TrimSpace(pageToken),
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			page := decodeTaskListsPage(res.Data)
			items := make([]map[string]any, 0, len(page.Items))
			for _, tl := range page.Items {
				items = append(items, formatTaskListOutput(tl))
			}
			out := map[string]any{
				"account":         acc.Alias,
				"items":           items,
				"count":           len(items),
				"next_page_token": page.NextPageToken,
				"complete":        isPageComplete(len(items), page.TotalReported, page.NextPageToken, page.Truncated),
			}
			if page.TotalReported > 0 {
				out["total"] = page.TotalReported
			}
			return out, nil
		},
	}
}

// toolGetTaskList retrieves a single Google Tasks list and verifies the
// returned identifier against the requested one.
func toolGetTaskList(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_task_list",
		Group:       "lists",
		Default:     true,
		Description: "Get details of a Google Tasks list by ID (accepts @default for the primary list). Title and link are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get a Google Tasks list"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":      map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"task_list_id": map[string]any{"type": "string", "description": "Task list ID (or @default for the primary list)."},
			},
			"required":             []string{"task_list_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			listID, err := resolveTaskListID(call, true)
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.tasks.GetTaskList(ctx, tasks.GetTaskListParams{
				TasklistID: listID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			tl, ok := decodeTaskListObject(res.Data)
			if !ok || (listID != tasks.DefaultTaskListID && tl.ID != listID) {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Task list %q was not found or returned a mismatched identifier.", listID),
					"List available task lists with tasks_list_task_lists and verify task_list_id.",
				)
			}
			return map[string]any{
				"account":   acc.Alias,
				"task_list": formatTaskListOutput(tl),
			}, nil
		},
	}
}

// toolListTasks lists tasks in a specific Google Tasks list with optional
// completion, visibility, due-date, and pagination filters.
func toolListTasks(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_tasks",
		Group:       "tasks",
		Default:     true,
		Description: "List tasks in a Google Tasks list (defaults to @default) with optional filters. Titles, notes, and links are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Tasks in a list"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":        map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"task_list_id":   map[string]any{"type": "string", "description": "Task list ID (defaults to @default)."},
				"show_completed": map[string]any{"type": "boolean", "description": "Include completed tasks when true."},
				"show_hidden":    map[string]any{"type": "boolean", "description": "Include hidden tasks when true."},
				"due_min":        map[string]any{"type": "string", "description": "Minimum due date (inclusive, YYYY-MM-DD)."},
				"due_max":        map[string]any{"type": "string", "description": "Maximum due date (inclusive, YYYY-MM-DD)."},
				"limit":          map[string]any{"type": "integer", "description": "Maximum tasks to return per page (1-100, default 20)."},
				"page_token":     map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			listID, err := resolveTaskListID(call, false)
			if err != nil {
				return nil, err
			}
			showCompleted, err := call.BoolPtr("show_completed")
			if err != nil {
				return nil, err
			}
			showHidden, err := call.BoolPtr("show_hidden")
			if err != nil {
				return nil, err
			}
			dueMin, err := parseOptionalDateArg(call, "due_min")
			if err != nil {
				return nil, err
			}
			dueMax, err := parseOptionalDateArg(call, "due_max")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, defaultListLimit)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}

			maxRes := int64(limit)
			params := tasks.ListTasksParams{
				TasklistID:    listID,
				ShowCompleted: showCompleted,
				ShowHidden:    showHidden,
				MaxResults:    &maxRes,
				PageToken:     strings.TrimSpace(pageToken),
			}
			if dueMin != nil {
				params.DueMin = dueMin.String() + "T00:00:00Z"
			}
			if dueMax != nil {
				params.DueMax = dueMax.String() + "T23:59:59Z"
			}

			res, _, err := acc.Client.tasks.ListTasks(ctx, params)
			if err != nil {
				return nil, mapReadError(err)
			}

			page := decodeTasksPage(res.Data)
			items := make([]map[string]any, 0, len(page.Items))
			for _, item := range page.Items {
				items = append(items, formatTaskOutput(item))
			}
			out := map[string]any{
				"account":         acc.Alias,
				"task_list_id":    listID,
				"items":           items,
				"count":           len(items),
				"next_page_token": page.NextPageToken,
				"complete":        isPageComplete(len(items), page.TotalReported, page.NextPageToken, page.Truncated),
			}
			if page.TotalReported > 0 {
				out["total"] = page.TotalReported
			}
			return out, nil
		},
	}
}

// collectFilteredTasks paginates ListTasks with showCompleted=false and
// collects tasks accepted by match up to limit items across at most
// maxListPages pages, returning whether the scan covered all matching items.
func collectFilteredTasks(
	ctx context.Context,
	cli *tasks.Client,
	listID string,
	dueMax string,
	limit int,
	match func(decodedTask) bool,
) ([]map[string]any, bool, error) {
	items := make([]map[string]any, 0)
	seenTokens := make(map[string]struct{})
	showCompleted := false
	pageSize := int64(maxListLimit)
	pageToken := ""

	for pageNum := 0; pageNum < maxListPages; pageNum++ {
		res, _, err := cli.ListTasks(ctx, tasks.ListTasksParams{
			TasklistID:    listID,
			ShowCompleted: &showCompleted,
			DueMax:        dueMax,
			MaxResults:    &pageSize,
			PageToken:     pageToken,
		})
		if err != nil {
			return nil, false, mapReadError(err)
		}
		page := decodeTasksPage(res.Data)
		for _, item := range page.Items {
			if !match(item) {
				continue
			}
			if len(items) >= limit {
				return items, false, nil
			}
			items = append(items, formatTaskOutput(item))
		}
		if page.Truncated {
			return items, false, nil
		}
		if page.NextPageToken == "" {
			return items, true, nil
		}
		if _, dup := seenTokens[page.NextPageToken]; dup {
			return nil, false, sdkmcp.NewToolError(
				"upstream_error",
				"Google Tasks returned a repeated pagination token.",
				"Retry the request or narrow the query.",
			)
		}
		seenTokens[page.NextPageToken] = struct{}{}
		pageToken = page.NextPageToken
	}

	return items, false, nil
}

// isPendingTask reports whether item is an active, non-completed, visible task.
func isPendingTask(item decodedTask) bool {
	if item.Deleted || item.Hidden {
		return false
	}
	return !strings.EqualFold(strings.TrimSpace(item.Status), "completed")
}

// toolListPendingTasks lists pending (incomplete, visible) tasks in a list.
func toolListPendingTasks(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_pending_tasks",
		Group:       "tasks",
		Default:     true,
		Description: "List pending (not completed, not hidden, not deleted) tasks in a Google Tasks list (defaults to @default). Titles, notes, and links are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List pending Google Tasks"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":      map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"task_list_id": map[string]any{"type": "string", "description": "Task list ID (defaults to @default)."},
				"limit":        map[string]any{"type": "integer", "description": "Maximum pending tasks to return (1-100, default 50)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			listID, err := resolveTaskListID(call, false)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, defaultFilteredLimit)
			if err != nil {
				return nil, err
			}

			items, complete, err := collectFilteredTasks(ctx, acc.Client.tasks, listID, "", limit, isPendingTask)
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account":      acc.Alias,
				"task_list_id": listID,
				"items":        items,
				"count":        len(items),
				"complete":     complete,
			}, nil
		},
	}
}

// toolListOverdueTasks lists pending tasks whose due date is strictly before
// reference_date (defaulting to today in America/Sao_Paulo).
func toolListOverdueTasks(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_overdue_tasks",
		Group:       "tasks",
		Default:     true,
		Description: "List overdue pending tasks in a Google Tasks list (defaults to @default), comparing due dates against reference_date (defaults to today in America/Sao_Paulo). Titles, notes, and links are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List overdue Google Tasks"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":        map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"task_list_id":   map[string]any{"type": "string", "description": "Task list ID (defaults to @default)."},
				"reference_date": map[string]any{"type": "string", "description": "Reference date in YYYY-MM-DD (defaults to today in America/Sao_Paulo)."},
				"limit":          map[string]any{"type": "integer", "description": "Maximum overdue tasks to return (1-100, default 50)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			listID, err := resolveTaskListID(call, false)
			if err != nil {
				return nil, err
			}
			refPtr, err := parseOptionalDateArg(call, "reference_date")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, defaultFilteredLimit)
			if err != nil {
				return nil, err
			}

			refDate := cfg.now().In(saoPauloLoc).Format("2006-01-02")
			if refPtr != nil {
				refDate = refPtr.String()
			}
			dueMax := refDate + "T23:59:59Z"

			items, complete, err := collectFilteredTasks(ctx, acc.Client.tasks, listID, dueMax, limit, func(item decodedTask) bool {
				return isPendingTask(item) && item.Due != "" && item.Due < refDate
			})
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account":        acc.Alias,
				"task_list_id":   listID,
				"reference_date": refDate,
				"timezone":       "America/Sao_Paulo",
				"items":          items,
				"count":          len(items),
				"complete":       complete,
			}, nil
		},
	}
}

// toolGetTask retrieves a single Google Tasks item and verifies that the
// returned identifier matches the requested task_id.
func toolGetTask(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_task",
		Group:       "tasks",
		Default:     true,
		Description: "Get details of a single Google Tasks item by ID (defaults to @default list). Title, notes, and link are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get a Google Task"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":      map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"task_list_id": map[string]any{"type": "string", "description": "Task list ID (defaults to @default)."},
				"task_id":      map[string]any{"type": "string", "description": "Task identifier."},
			},
			"required":             []string{"task_id"},
			"additionalProperties": false,
		}),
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

			res, _, err := acc.Client.tasks.GetTask(ctx, tasks.GetTaskParams{
				TasklistID: listID,
				TaskID:     taskID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			item, ok := decodeTaskObject(res.Data)
			if !ok || item.ID != taskID {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Task %q was not found or returned a mismatched identifier.", taskID),
					"List tasks with tasks_list_tasks and verify task_id and task_list_id.",
				)
			}
			return map[string]any{
				"account":      acc.Alias,
				"task_list_id": listID,
				"task":         formatTaskOutput(item),
			}, nil
		},
	}
}
