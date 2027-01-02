package clickupmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/clickup"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

func readTools(client *clickup.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "get_authorized_user",
			Description: "Return the ClickUp user profile associated with the configured API token.",
			Group:       "auth",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get ClickUp Authorized User"),
			InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
			Handler: func(ctx context.Context, _ sdkmcp.ToolCall) (any, error) {
				out, _, err := client.Auth.GetAuthorizedUser(ctx)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "list_workspaces",
			Description: "List ClickUp workspaces (teams) accessible to the authenticated token.",
			Group:       "workspaces",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List ClickUp Workspaces"),
			InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
			Handler: func(ctx context.Context, _ sdkmcp.ToolCall) (any, error) {
				out, _, err := client.Workspaces.List(ctx)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "list_spaces",
			Description: "List spaces inside a ClickUp workspace.",
			Group:       "spaces",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List ClickUp Spaces"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"workspace_id": {"type": "string", "description": "ClickUp workspace (team) ID."},
					"archived": {"type": "boolean", "description": "Include archived spaces when true."}
				},
				"required": ["workspace_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					WorkspaceID string `json:"workspace_id"`
					Archived    *bool  `json:"archived"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.WorkspaceID) == "" {
					return nil, missingFieldError("workspace_id")
				}
				var opts *clickup.SpacesListOptions
				if in.Archived != nil {
					opts = &clickup.SpacesListOptions{Archived: in.Archived}
				}
				out, _, err := client.Spaces.List(ctx, in.WorkspaceID, opts)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "get_space",
			Description: "Retrieve a ClickUp space by ID.",
			Group:       "spaces",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get ClickUp Space"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"space_id": {"type": "string", "description": "ClickUp space ID."}
				},
				"required": ["space_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SpaceID string `json:"space_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.SpaceID) == "" {
					return nil, missingFieldError("space_id")
				}
				out, _, err := client.Spaces.Get(ctx, in.SpaceID)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "list_folders",
			Description: "List folders inside a ClickUp space.",
			Group:       "folders",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List ClickUp Folders"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"space_id": {"type": "string", "description": "ClickUp space ID."},
					"archived": {"type": "boolean", "description": "Include archived folders when true."}
				},
				"required": ["space_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SpaceID  string `json:"space_id"`
					Archived *bool  `json:"archived"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.SpaceID) == "" {
					return nil, missingFieldError("space_id")
				}
				var opts *clickup.FoldersListOptions
				if in.Archived != nil {
					opts = &clickup.FoldersListOptions{Archived: in.Archived}
				}
				out, _, err := client.Folders.List(ctx, in.SpaceID, opts)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "list_lists",
			Description: "List ClickUp lists inside a folder.",
			Group:       "lists",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List ClickUp Lists"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"folder_id": {"type": "string", "description": "ClickUp folder ID."},
					"archived": {"type": "boolean", "description": "Include archived lists when true."}
				},
				"required": ["folder_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					FolderID string `json:"folder_id"`
					Archived *bool  `json:"archived"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.FolderID) == "" {
					return nil, missingFieldError("folder_id")
				}
				var opts *clickup.ListsListOptions
				if in.Archived != nil {
					opts = &clickup.ListsListOptions{Archived: in.Archived}
				}
				out, _, err := client.Lists.List(ctx, in.FolderID, opts)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "list_folderless_lists",
			Description: "List folderless ClickUp lists inside a space.",
			Group:       "lists",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List ClickUp Folderless Lists"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"space_id": {"type": "string", "description": "ClickUp space ID."},
					"archived": {"type": "boolean", "description": "Include archived lists when true."}
				},
				"required": ["space_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SpaceID  string `json:"space_id"`
					Archived *bool  `json:"archived"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.SpaceID) == "" {
					return nil, missingFieldError("space_id")
				}
				var opts *clickup.ListsListFolderlessOptions
				if in.Archived != nil {
					opts = &clickup.ListsListFolderlessOptions{Archived: in.Archived}
				}
				out, _, err := client.Lists.ListFolderless(ctx, in.SpaceID, opts)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "get_list",
			Description: "Retrieve a ClickUp list by ID.",
			Group:       "lists",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get ClickUp List"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"list_id": {"type": "string", "description": "ClickUp list ID."}
				},
				"required": ["list_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ListID string `json:"list_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.ListID) == "" {
					return nil, missingFieldError("list_id")
				}
				out, _, err := client.Lists.Get(ctx, in.ListID)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "list_tasks",
			Description: "List tasks inside a ClickUp list.",
			Group:       "tasks",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List ClickUp Tasks"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"list_id": {"type": "string", "description": "ClickUp list ID."},
					"page": {"type": "integer", "description": "Zero-based page index."},
					"include_closed": {"type": "boolean", "description": "Include closed tasks when true."},
					"subtasks": {"type": "boolean", "description": "Include subtasks when true."}
				},
				"required": ["list_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ListID        string `json:"list_id"`
					Page          *int64 `json:"page"`
					IncludeClosed *bool  `json:"include_closed"`
					Subtasks      *bool  `json:"subtasks"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.ListID) == "" {
					return nil, missingFieldError("list_id")
				}
				var opts *clickup.TasksListOptions
				if in.Page != nil || in.IncludeClosed != nil || in.Subtasks != nil {
					opts = &clickup.TasksListOptions{
						Page:          in.Page,
						IncludeClosed: in.IncludeClosed,
						Subtasks:      in.Subtasks,
					}
				}
				out, _, err := client.Tasks.List(ctx, in.ListID, opts)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "get_task",
			Description: "Retrieve a ClickUp task by ID.",
			Group:       "tasks",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get ClickUp Task"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"task_id": {"type": "string", "description": "ClickUp task ID."},
					"include_subtasks": {"type": "boolean", "description": "Include subtasks in the response."}
				},
				"required": ["task_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					TaskID          string `json:"task_id"`
					IncludeSubtasks *bool  `json:"include_subtasks"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.TaskID) == "" {
					return nil, missingFieldError("task_id")
				}
				var opts *clickup.TasksGetOptions
				if in.IncludeSubtasks != nil {
					opts = &clickup.TasksGetOptions{IncludeSubtasks: in.IncludeSubtasks}
				}
				out, _, err := client.Tasks.Get(ctx, in.TaskID, opts)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "list_task_comments",
			Description: "List comments on a ClickUp task.",
			Group:       "comments",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List ClickUp Task Comments"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"task_id": {"type": "string", "description": "ClickUp task ID."}
				},
				"required": ["task_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					TaskID string `json:"task_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.TaskID) == "" {
					return nil, missingFieldError("task_id")
				}
				out, _, err := client.Comments.ListTaskComments(ctx, in.TaskID, nil)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "list_space_tags",
			Description: "List tags defined in a ClickUp space.",
			Group:       "tags",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List ClickUp Space Tags"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"space_id": {"type": "string", "description": "ClickUp space ID."}
				},
				"required": ["space_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SpaceID string `json:"space_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.SpaceID) == "" {
					return nil, missingFieldError("space_id")
				}
				out, _, err := client.Tags.ListSpaceTags(ctx, in.SpaceID)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
	}
}

func writeTools(client *clickup.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "create_task",
			Description: "Create a new task inside a ClickUp list.",
			Group:       "tasks",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create ClickUp Task", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"list_id": {"type": "string", "description": "ClickUp list ID."},
					"name": {"type": "string", "description": "Task title."},
					"description": {"type": "string", "description": "Plain-text task description."},
					"status": {"type": "string", "description": "Initial status name."},
					"priority": {"type": "integer", "description": "Priority (1=Urgent, 2=High, 3=Normal, 4=Low)."},
					"tags": {"type": "array", "items": {"type": "string"}, "description": "Tag names to apply."}
				},
				"required": ["list_id", "name"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ListID      string   `json:"list_id"`
					Name        string   `json:"name"`
					Description *string  `json:"description"`
					Status      *string  `json:"status"`
					Priority    *int64   `json:"priority"`
					Tags        []string `json:"tags"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.ListID) == "" {
					return nil, missingFieldError("list_id")
				}
				if strings.TrimSpace(in.Name) == "" {
					return nil, missingFieldError("name")
				}
				req := clickup.TasksCreateRequest{
					Name:        in.Name,
					Description: in.Description,
					Status:      in.Status,
					Priority:    in.Priority,
					Tags:        in.Tags,
				}
				out, _, err := client.Tasks.Create(ctx, in.ListID, req)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "update_task",
			Description: "Update fields of an existing ClickUp task.",
			Group:       "tasks",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Update ClickUp Task", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"task_id": {"type": "string", "description": "ClickUp task ID."},
					"name": {"type": "string", "description": "New task title."},
					"description": {"type": "string", "description": "New plain-text description."},
					"status": {"type": "string", "description": "New status name."},
					"priority": {"type": "integer", "description": "New priority (1=Urgent, 2=High, 3=Normal, 4=Low)."},
					"archived": {"type": "boolean", "description": "Archive or unarchive the task."}
				},
				"required": ["task_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					TaskID      string  `json:"task_id"`
					Name        *string `json:"name"`
					Description *string `json:"description"`
					Status      *string `json:"status"`
					Priority    *int64  `json:"priority"`
					Archived    *bool   `json:"archived"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.TaskID) == "" {
					return nil, missingFieldError("task_id")
				}
				req := clickup.TasksUpdateRequest{
					Name:        in.Name,
					Description: in.Description,
					Status:      in.Status,
					Priority:    in.Priority,
					Archived:    in.Archived,
				}
				out, _, err := client.Tasks.Update(ctx, in.TaskID, req, nil)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "create_task_comment",
			Description: "Add a comment to a ClickUp task.",
			Group:       "comments",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create ClickUp Task Comment", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"task_id": {"type": "string", "description": "ClickUp task ID."},
					"comment_text": {"type": "string", "description": "Plain-text comment body."},
					"notify_all": {"type": "boolean", "description": "Notify all watchers including the creator."}
				},
				"required": ["task_id", "comment_text"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					TaskID      string `json:"task_id"`
					CommentText string `json:"comment_text"`
					NotifyAll   bool   `json:"notify_all"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.TaskID) == "" {
					return nil, missingFieldError("task_id")
				}
				if strings.TrimSpace(in.CommentText) == "" {
					return nil, missingFieldError("comment_text")
				}
				text := in.CommentText
				req := clickup.CommentsCreateTaskCommentRequest{
					CommentText: &text,
					NotifyAll:   in.NotifyAll,
				}
				out, _, err := client.Comments.CreateTaskComment(ctx, in.TaskID, req, nil)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
		{
			Name:        "add_tag_to_task",
			Description: "Attach an existing space tag to a ClickUp task.",
			Group:       "tags",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Add Tag to ClickUp Task", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"task_id": {"type": "string", "description": "ClickUp task ID."},
					"tag_name": {"type": "string", "description": "Name of the tag to add."}
				},
				"required": ["task_id", "tag_name"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					TaskID  string `json:"task_id"`
					TagName string `json:"tag_name"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.TaskID) == "" {
					return nil, missingFieldError("task_id")
				}
				if strings.TrimSpace(in.TagName) == "" {
					return nil, missingFieldError("tag_name")
				}
				_, err := client.Tags.AddToTask(ctx, in.TaskID, in.TagName, nil)
				if err != nil {
					return nil, translateError(err)
				}
				return map[string]any{
					"ok":       true,
					"task_id":  in.TaskID,
					"tag_name": in.TagName,
				}, nil
			},
		},
		{
			Name:        "create_list",
			Description: "Create a new ClickUp list inside a folder.",
			Group:       "lists",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create ClickUp List", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"folder_id": {"type": "string", "description": "ClickUp folder ID."},
					"name": {"type": "string", "description": "List name."},
					"content": {"type": "string", "description": "Optional list description."}
				},
				"required": ["folder_id", "name"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					FolderID string  `json:"folder_id"`
					Name     string  `json:"name"`
					Content  *string `json:"content"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, invalidArgsError(err)
				}
				if strings.TrimSpace(in.FolderID) == "" {
					return nil, missingFieldError("folder_id")
				}
				if strings.TrimSpace(in.Name) == "" {
					return nil, missingFieldError("name")
				}
				req := clickup.ListsCreateRequest{
					Name:    in.Name,
					Content: in.Content,
				}
				out, _, err := client.Lists.Create(ctx, in.FolderID, req)
				if err != nil {
					return nil, translateError(err)
				}
				return out, nil
			},
		},
	}
}

func invalidArgsError(err error) error {
	return sdkmcp.NewToolError(
		sdkmcp.CodeInvalidArguments,
		fmt.Sprintf("Invalid arguments: %v", err),
		"Check the tool input schema and provide valid JSON fields.",
	)
}

func missingFieldError(field string) error {
	return sdkmcp.NewToolError(
		sdkmcp.CodeInvalidArguments,
		fmt.Sprintf("Missing required field %q.", field),
		fmt.Sprintf("Provide a non-empty %q value.", field),
	)
}

func translateError(err error) error {
	var apiErr *clickup.APIError
	if errors.As(err, &apiErr) {
		switch {
		case errors.Is(err, clickup.ErrUnauthorized):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamUnauthorized,
				fmt.Sprintf("ClickUp API authentication failed (HTTP %d).", apiErr.StatusCode),
				"Verify the configured ClickUp token and retry.",
			)
		case errors.Is(err, clickup.ErrForbidden):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamForbidden,
				fmt.Sprintf("ClickUp API denied access (HTTP %d).", apiErr.StatusCode),
				"Check workspace or resource permissions for the configured token.",
			)
		case errors.Is(err, clickup.ErrNotFound):
			return sdkmcp.NewToolError(
				sdkmcp.CodeNotFound,
				fmt.Sprintf("ClickUp resource not found (HTTP %d).", apiErr.StatusCode),
				"Verify the resource ID and try again.",
			)
		case errors.Is(err, clickup.ErrRateLimited):
			return sdkmcp.NewToolError(
				sdkmcp.CodeRateLimited,
				fmt.Sprintf("ClickUp API rate limit exceeded (HTTP %d).", apiErr.StatusCode),
				"Wait before retrying the request.",
			)
		case errors.Is(err, clickup.ErrBadRequest):
			return sdkmcp.NewToolError(
				sdkmcp.CodeInvalidArguments,
				fmt.Sprintf("ClickUp API rejected the request (HTTP %d).", apiErr.StatusCode),
				"Review the supplied parameters and try again.",
			)
		default:
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamError,
				fmt.Sprintf("ClickUp API request failed (HTTP %d).", apiErr.StatusCode),
				"Retry later or inspect ClickUp service status.",
			)
		}
	}
	return sdkmcp.NewToolError(
		sdkmcp.CodeUpstreamError,
		"ClickUp API request failed.",
		"Check connectivity or retry the request.",
	)
}
