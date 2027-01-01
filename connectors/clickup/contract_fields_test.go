package clickup_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
)

// TestOpenAPIFieldsReflection proves that every body, query, and 2xx response
// field declared across all 211 operations in openapi/openapi.json (v2) and
// openapi/v3.json (v3), applying openapi/overrides.json, is present as a typed
// Go struct field on each operation's request/response types, and that raw JSON
// types (json.RawMessage, map[string]any, any) are rejected whenever the
// OpenAPI schema defines properties.
func TestOpenAPIFieldsReflection(t *testing.T) {
	t.Parallel()

	specs := map[string]map[string]any{}
	for _, name := range []string{"openapi.json", "v3.json"} {
		data, err := os.ReadFile(filepath.Join("openapi", name))
		if err != nil {
			t.Fatalf("read openapi/%s: %v", name, err)
		}
		var root map[string]any
		if err := json.Unmarshal(data, &root); err != nil {
			t.Fatalf("parse openapi/%s: %v", name, err)
		}
		specs[name] = root
	}

	// Verify openapi/overrides.json is valid JSON and documents the ClickUp overrides.
	ovData, err := os.ReadFile(filepath.Join("openapi", "overrides.json"))
	if err != nil {
		t.Fatalf("read openapi/overrides.json: %v", err)
	}
	var ov struct {
		SchemaOverrides []struct {
			ID     string `json:"id"`
			Reason string `json:"reason"`
			Link   string `json:"link"`
		} `json:"schema_overrides"`
	}
	if err := json.Unmarshal(ovData, &ov); err != nil {
		t.Fatalf("parse openapi/overrides.json: %v", err)
	}
	if len(ov.SchemaOverrides) < 2 {
		t.Fatalf("expected at least 2 schema_overrides in openapi/overrides.json, got %d", len(ov.SchemaOverrides))
	}
	for _, entry := range ov.SchemaOverrides {
		if strings.TrimSpace(entry.Reason) == "" || strings.TrimSpace(entry.Link) == "" {
			t.Fatalf("override %q must have non-empty reason and link", entry.ID)
		}
	}

	// operationBinding pairs each OpenAPI operation with its Go request and
	// response types.
	type operationBinding struct {
		// specFile is "openapi.json" (v2) or "v3.json" (v3).
		specFile string
		// method is the lowercase OpenAPI HTTP method.
		method string
		// path is the OpenAPI path template.
		path string
		// multipart skips JSON body validation for multipart/form-data uploads.
		multipart bool
		// bodyType is the Go type marshaled as the JSON request body, if any.
		bodyType reflect.Type
		// queryNames lists the query parameter names accepted by the operation.
		queryNames []string
		// respType is the Go type decoded from 2xx responses, if any.
		respType reflect.Type
	}

	bindings := []operationBinding{
		{specFile: "openapi.json", method: "post", path: "/v2/oauth/token", multipart: false, bodyType: reflect.TypeFor[clickup.AuthExchangeOAuthCodeRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.AuthExchangeOAuthCodeResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/user", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.AuthorizedUserResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/users/userinfo", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.AuthGetOIDCUserInfoResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/users/userinfo", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.AuthGetOIDCUserInfoResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/utils/oidc/jwks", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.AuthGetOIDCJWKSResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.WorkspacesListResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/seats", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.WorkspacesSeatsResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/plan", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.WorkspacesPlanResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/shared", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.SharedHierarchyResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/customroles", multipart: false, bodyType: nil, queryNames: []string{"include_members"}, respType: reflect.TypeFor[clickup.CustomRolesResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/custom_item", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.WorkspacesCustomTaskTypesResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/space", multipart: false, bodyType: nil, queryNames: []string{"archived"}, respType: reflect.TypeFor[clickup.SpacesListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/team/{team_id}/space", multipart: false, bodyType: reflect.TypeFor[clickup.SpaceWriteRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.Space]()},
		{specFile: "openapi.json", method: "get", path: "/v2/space/{space_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.Space]()},
		{specFile: "openapi.json", method: "put", path: "/v2/space/{space_id}", multipart: false, bodyType: reflect.TypeFor[clickup.SpaceWriteRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.Space]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/space/{space_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "get", path: "/v2/space/{space_id}/folder", multipart: false, bodyType: nil, queryNames: []string{"archived"}, respType: reflect.TypeFor[clickup.FoldersListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/space/{space_id}/folder", multipart: false, bodyType: reflect.TypeFor[clickup.FoldersCreateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.Folder]()},
		{specFile: "openapi.json", method: "get", path: "/v2/folder/{folder_id}", multipart: false, bodyType: nil, queryNames: []string{"include_subfolders"}, respType: reflect.TypeFor[clickup.Folder]()},
		{specFile: "openapi.json", method: "put", path: "/v2/folder/{folder_id}", multipart: false, bodyType: reflect.TypeFor[clickup.FoldersUpdateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.Folder]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/folder/{folder_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "put", path: "/v2/folder/{folder_id}/position", multipart: false, bodyType: reflect.TypeFor[clickup.FoldersMoveRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.Folder]()},
		{specFile: "openapi.json", method: "post", path: "/v2/space/{space_id}/folder_template/{template_id}", multipart: false, bodyType: reflect.TypeFor[clickup.FoldersCreateFromTemplateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.FolderResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/folder/{folder_id}/list", multipart: false, bodyType: nil, queryNames: []string{"archived"}, respType: reflect.TypeFor[clickup.ListsListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/folder/{folder_id}/list", multipart: false, bodyType: reflect.TypeFor[clickup.ListsCreateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.List]()},
		{specFile: "openapi.json", method: "get", path: "/v2/space/{space_id}/list", multipart: false, bodyType: nil, queryNames: []string{"archived"}, respType: reflect.TypeFor[clickup.ListsListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/space/{space_id}/list", multipart: false, bodyType: reflect.TypeFor[clickup.ListsCreateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.List]()},
		{specFile: "openapi.json", method: "get", path: "/v2/list/{list_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.List]()},
		{specFile: "openapi.json", method: "put", path: "/v2/list/{list_id}", multipart: false, bodyType: reflect.TypeFor[clickup.ListsUpdateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.List]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/list/{list_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "post", path: "/v2/list/{list_id}/task/{task_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "delete", path: "/v2/list/{list_id}/task/{task_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "post", path: "/v2/folder/{folder_id}/list_template/{template_id}", multipart: false, bodyType: reflect.TypeFor[clickup.ListsCreateFromFolderTemplateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/space/{space_id}/list_template/{template_id}", multipart: false, bodyType: reflect.TypeFor[clickup.ListsCreateFromSpaceTemplateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ListResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/list/{list_id}/member", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.MembersResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/list/{list_id}/task", multipart: false, bodyType: nil, queryNames: []string{"archived", "include_markdown_description", "page", "order_by", "reverse", "subtasks", "statuses", "include_closed", "include_timl", "assignees", "watchers", "tags", "due_date_gt", "due_date_lt", "date_created_gt", "date_created_lt", "date_updated_gt", "date_updated_lt", "date_done_gt", "date_done_lt", "custom_fields", "custom_field", "custom_items"}, respType: reflect.TypeFor[clickup.TasksListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/list/{list_id}/task", multipart: false, bodyType: reflect.TypeFor[clickup.TasksCreateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.Task]()},
		{specFile: "openapi.json", method: "get", path: "/v2/task/{task_id}", multipart: false, bodyType: nil, queryNames: []string{"custom_task_ids", "team_id", "include_subtasks", "include_markdown_description", "custom_fields"}, respType: reflect.TypeFor[clickup.Task]()},
		{specFile: "openapi.json", method: "put", path: "/v2/task/{task_id}", multipart: false, bodyType: reflect.TypeFor[clickup.TasksUpdateRequest](), queryNames: []string{"custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.Task]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/task/{task_id}", multipart: false, bodyType: nil, queryNames: []string{"custom_task_ids", "team_id"}, respType: nil},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_Id}/task", multipart: false, bodyType: nil, queryNames: []string{"page", "order_by", "reverse", "subtasks", "space_ids[]", "project_ids[]", "list_ids[]", "statuses[]", "include_closed", "assignees[]", "tags[]", "due_date_gt", "due_date_lt", "date_created_gt", "date_created_lt", "date_updated_gt", "date_updated_lt", "date_done_gt", "date_done_lt", "custom_fields", "parent", "include_markdown_description", "custom_items[]"}, respType: reflect.TypeFor[clickup.TasksListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/task/{task_id}/merge", multipart: false, bodyType: reflect.TypeFor[clickup.TasksMergeRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.Task]()},
		{specFile: "openapi.json", method: "get", path: "/v2/task/{task_id}/time_in_status", multipart: false, bodyType: nil, queryNames: []string{"custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.TaskTimeInStatus]()},
		{specFile: "openapi.json", method: "get", path: "/v2/task/bulk_time_in_status/task_ids", multipart: false, bodyType: nil, queryNames: []string{"task_ids", "custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.TasksBulkTimeInStatusResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/list/{list_id}/taskTemplate/{template_id}", multipart: false, bodyType: reflect.TypeFor[clickup.FoldersUpdateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.Task]()},
		{specFile: "openapi.json", method: "get", path: "/v2/task/{task_id}/member", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.MembersResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/task/{task_id}/dependency", multipart: false, bodyType: reflect.TypeFor[clickup.TasksAddDependencyRequest](), queryNames: []string{"custom_task_ids", "team_id"}, respType: nil},
		{specFile: "openapi.json", method: "delete", path: "/v2/task/{task_id}/dependency", multipart: false, bodyType: nil, queryNames: []string{"depends_on", "dependency_of", "custom_task_ids", "team_id"}, respType: nil},
		{specFile: "openapi.json", method: "post", path: "/v2/task/{task_id}/link/{links_to}", multipart: false, bodyType: nil, queryNames: []string{"custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.TaskResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/task/{task_id}/link/{links_to}", multipart: false, bodyType: nil, queryNames: []string{"custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.TaskResponse]()},
		{specFile: "v3.json", method: "put", path: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/home_list/{list_id}", multipart: false, bodyType: reflect.TypeFor[clickup.TasksMoveRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.TasksMoveResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/lists", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.TasksListsResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/tags", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.TasksTagsResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/group_watchers", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.TasksGroupWatchersResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/point_estimates", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.TasksPointEstimatesResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.TaskTimeEstimatesResponse]()},
		{specFile: "v3.json", method: "put", path: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user", multipart: false, bodyType: reflect.TypeFor[[]clickup.TasksReplaceTimeEstimatesByUserRequestItem](), queryNames: []string{}, respType: reflect.TypeFor[clickup.TaskTimeEstimatesUpdateResponse]()},
		{specFile: "v3.json", method: "patch", path: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user", multipart: false, bodyType: reflect.TypeFor[[]clickup.TasksReplaceTimeEstimatesByUserRequestItem](), queryNames: []string{}, respType: reflect.TypeFor[clickup.TaskTimeEstimatesUpdateResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/task/{task_id}/checklist", multipart: false, bodyType: reflect.TypeFor[clickup.FoldersUpdateRequest](), queryNames: []string{"custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.ChecklistResponse]()},
		{specFile: "openapi.json", method: "put", path: "/v2/checklist/{checklist_id}", multipart: false, bodyType: reflect.TypeFor[clickup.ChecklistsUpdateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ChecklistResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/checklist/{checklist_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "post", path: "/v2/checklist/{checklist_id}/checklist_item", multipart: false, bodyType: reflect.TypeFor[clickup.ChecklistsCreateItemRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ChecklistResponse]()},
		{specFile: "openapi.json", method: "put", path: "/v2/checklist/{checklist_id}/checklist_item/{checklist_item_id}", multipart: false, bodyType: reflect.TypeFor[clickup.ChecklistsUpdateItemRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ChecklistResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/checklist/{checklist_id}/checklist_item/{checklist_item_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "get", path: "/v2/space/{space_id}/tag", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.TagsListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/space/{space_id}/tag", multipart: false, bodyType: reflect.TypeFor[clickup.TagsCreateSpaceTagRequest](), queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "put", path: "/v2/space/{space_id}/tag/{tag_name}", multipart: false, bodyType: reflect.TypeFor[clickup.TagsUpdateSpaceTagRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.TagResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/space/{space_id}/tag/{tag_name}", multipart: false, bodyType: reflect.TypeFor[clickup.TagsDeleteSpaceTagRequest](), queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "post", path: "/v2/task/{task_id}/tag/{tag_name}", multipart: false, bodyType: nil, queryNames: []string{"custom_task_ids", "team_id"}, respType: nil},
		{specFile: "openapi.json", method: "delete", path: "/v2/task/{task_id}/tag/{tag_name}", multipart: false, bodyType: nil, queryNames: []string{"custom_task_ids", "team_id"}, respType: nil},
		{specFile: "openapi.json", method: "get", path: "/v2/list/{list_id}/field", multipart: false, bodyType: nil, queryNames: []string{"include_applied_objects"}, respType: reflect.TypeFor[clickup.CustomFieldsListResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/folder/{folder_id}/field", multipart: false, bodyType: nil, queryNames: []string{"include_applied_objects"}, respType: reflect.TypeFor[clickup.CustomFieldsListResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/space/{space_id}/field", multipart: false, bodyType: nil, queryNames: []string{"include_applied_objects"}, respType: reflect.TypeFor[clickup.CustomFieldsListResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/field", multipart: false, bodyType: nil, queryNames: []string{"include_applied_objects"}, respType: reflect.TypeFor[clickup.CustomFieldsListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/task/{task_id}/field/{field_id}", multipart: false, bodyType: reflect.TypeFor[clickup.CustomFieldsSetValueRequest](), queryNames: []string{"custom_task_ids", "team_id"}, respType: nil},
		{specFile: "openapi.json", method: "delete", path: "/v2/task/{task_id}/field/{field_id}", multipart: false, bodyType: nil, queryNames: []string{"custom_task_ids", "team_id"}, respType: nil},
		{specFile: "openapi.json", method: "get", path: "/v2/task/{task_id}/comment", multipart: false, bodyType: nil, queryNames: []string{"custom_task_ids", "team_id", "start", "start_id"}, respType: reflect.TypeFor[clickup.CommentsResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/task/{task_id}/comment", multipart: false, bodyType: reflect.TypeFor[clickup.CommentsCreateTaskCommentRequest](), queryNames: []string{"custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.CreateCommentResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/view/{view_id}/comment", multipart: false, bodyType: nil, queryNames: []string{"start", "start_id"}, respType: reflect.TypeFor[clickup.CommentsResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/view/{view_id}/comment", multipart: false, bodyType: reflect.TypeFor[clickup.CommentsCreateChatViewCommentRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.CreateCommentResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/list/{list_id}/comment", multipart: false, bodyType: nil, queryNames: []string{"start", "start_id"}, respType: reflect.TypeFor[clickup.CommentsResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/list/{list_id}/comment", multipart: false, bodyType: reflect.TypeFor[clickup.CommentsCreateListCommentRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.CreateCommentResponse]()},
		{specFile: "openapi.json", method: "put", path: "/v2/comment/{comment_id}", multipart: false, bodyType: reflect.TypeFor[clickup.CommentsUpdateRequest](), queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "delete", path: "/v2/comment/{comment_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "get", path: "/v2/comment/{comment_id}/reply", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.CommentsResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/comment/{comment_id}/reply", multipart: false, bodyType: reflect.TypeFor[clickup.CreateCommentRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.CreateCommentResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/task/{task_id}/attachment", multipart: true, bodyType: nil, queryNames: []string{"custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.Attachment]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/attachments", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.AttachmentsListResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/attachments", multipart: true, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.Attachment]()},
		{specFile: "v3.json", method: "delete", path: "/api/v3/workspaces/{workspace_id}/attachments/{attachment_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/view", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.ViewsListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/team/{team_id}/view", multipart: false, bodyType: reflect.TypeFor[clickup.ViewWriteRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ViewResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/space/{space_id}/view", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.ViewsListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/space/{space_id}/view", multipart: false, bodyType: reflect.TypeFor[clickup.ViewWriteRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ViewResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/folder/{folder_id}/view", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.ViewsListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/folder/{folder_id}/view", multipart: false, bodyType: reflect.TypeFor[clickup.ViewWriteRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ViewResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/list/{list_id}/view", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.ViewsListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/list/{list_id}/view", multipart: false, bodyType: reflect.TypeFor[clickup.ViewWriteRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ViewResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/view/{view_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.ViewResponse]()},
		{specFile: "openapi.json", method: "put", path: "/v2/view/{view_id}", multipart: false, bodyType: reflect.TypeFor[clickup.ViewWriteRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ViewResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/view/{view_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "get", path: "/v2/view/{view_id}/task", multipart: false, bodyType: nil, queryNames: []string{"page"}, respType: reflect.TypeFor[clickup.TasksListResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/goal", multipart: false, bodyType: nil, queryNames: []string{"include_completed"}, respType: reflect.TypeFor[clickup.GoalsListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/team/{team_id}/goal", multipart: false, bodyType: reflect.TypeFor[clickup.GoalsCreateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.GoalResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/goal/{goal_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.GoalResponse]()},
		{specFile: "openapi.json", method: "put", path: "/v2/goal/{goal_id}", multipart: false, bodyType: reflect.TypeFor[clickup.GoalsUpdateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.GoalResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/goal/{goal_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "post", path: "/v2/goal/{goal_id}/key_result", multipart: false, bodyType: reflect.TypeFor[clickup.GoalsCreateKeyResultRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.KeyResultResponse]()},
		{specFile: "openapi.json", method: "put", path: "/v2/key_result/{key_result_id}", multipart: false, bodyType: reflect.TypeFor[clickup.GoalsUpdateKeyResultRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.KeyResultResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/key_result/{key_result_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/taskTemplate", multipart: false, bodyType: nil, queryNames: []string{"page"}, respType: reflect.TypeFor[clickup.TemplatesListTaskTemplatesResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/list_template", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.TemplatesListListTemplatesResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/folder_template", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.TemplatesListListTemplatesResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_Id}/time_entries", multipart: false, bodyType: nil, queryNames: []string{"start_date", "end_date", "assignee", "include_task_tags", "include_location_names", "include_approval_history", "include_approval_details", "space_id", "folder_id", "list_id", "task_id", "custom_task_ids", "team_id", "is_billable"}, respType: reflect.TypeFor[clickup.TimeEntriesResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/team/{team_Id}/time_entries", multipart: false, bodyType: reflect.TypeFor[clickup.TimeTrackingCreateRequest](), queryNames: []string{"custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.TimeEntry]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/time_entries/{timer_id}", multipart: false, bodyType: nil, queryNames: []string{"include_task_tags", "include_location_names", "include_approval_history", "include_approval_details"}, respType: reflect.TypeFor[clickup.TimeEntryResponse]()},
		{specFile: "openapi.json", method: "put", path: "/v2/team/{team_id}/time_entries/{timer_id}", multipart: false, bodyType: reflect.TypeFor[clickup.TimeTrackingUpdateRequest](), queryNames: []string{"custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.TimeEntryResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/team/{team_id}/time_entries/{timer_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.TimeEntryResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/time_entries/{timer_id}/history", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.TimeEntryHistoryResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/time_entries/current", multipart: false, bodyType: nil, queryNames: []string{"assignee"}, respType: reflect.TypeFor[clickup.TimeEntryResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/time_entries/tags", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.TimeEntryTagsResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/team/{team_id}/time_entries/tags", multipart: false, bodyType: reflect.TypeFor[clickup.TimeTrackingAddTagsRequest](), queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "put", path: "/v2/team/{team_id}/time_entries/tags", multipart: false, bodyType: reflect.TypeFor[clickup.TimeTrackingRenameTagRequest](), queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "delete", path: "/v2/team/{team_id}/time_entries/tags", multipart: false, bodyType: reflect.TypeFor[clickup.TimeTrackingAddTagsRequest](), queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "post", path: "/v2/team/{team_Id}/time_entries/start", multipart: false, bodyType: reflect.TypeFor[clickup.TimeTrackingStartRequest](), queryNames: []string{"custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.TimeEntryResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/team/{team_id}/time_entries/stop", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.TimeEntryResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/task/{task_id}/time", multipart: false, bodyType: nil, queryNames: []string{"custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.LegacyTaskTimeResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/task/{task_id}/time", multipart: false, bodyType: reflect.TypeFor[clickup.TimeTrackingTrackLegacyTaskTimeRequest](), queryNames: []string{"custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.TimeTrackingTrackLegacyTaskTimeResponse]()},
		{specFile: "openapi.json", method: "put", path: "/v2/task/{task_id}/time/{interval_id}", multipart: false, bodyType: reflect.TypeFor[clickup.TimeTrackingTrackLegacyTaskTimeRequest](), queryNames: []string{"custom_task_ids", "team_id"}, respType: nil},
		{specFile: "openapi.json", method: "delete", path: "/v2/task/{task_id}/time/{interval_id}", multipart: false, bodyType: nil, queryNames: []string{"custom_task_ids", "team_id"}, respType: nil},
		{specFile: "openapi.json", method: "post", path: "/v2/team/{team_id}/user", multipart: false, bodyType: reflect.TypeFor[clickup.UsersInviteRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.WorkspaceResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/user/{user_id}", multipart: false, bodyType: nil, queryNames: []string{"include_shared"}, respType: reflect.TypeFor[clickup.MemberResponse]()},
		{specFile: "openapi.json", method: "put", path: "/v2/team/{team_id}/user/{user_id}", multipart: false, bodyType: reflect.TypeFor[clickup.UsersUpdateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.MemberResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/team/{team_id}/user/{user_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.WorkspaceResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/team/{team_id}/guest", multipart: false, bodyType: reflect.TypeFor[clickup.GuestsInviteRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.WorkspaceResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/guest/{guest_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.GuestResponse]()},
		{specFile: "openapi.json", method: "put", path: "/v2/team/{team_id}/guest/{guest_id}", multipart: false, bodyType: reflect.TypeFor[clickup.GuestsUpdateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.GuestResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/team/{team_id}/guest/{guest_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.WorkspaceResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/task/{task_id}/guest/{guest_id}", multipart: false, bodyType: reflect.TypeFor[clickup.GuestsAddToTaskRequest](), queryNames: []string{"include_shared", "custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.GuestResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/task/{task_id}/guest/{guest_id}", multipart: false, bodyType: nil, queryNames: []string{"include_shared", "custom_task_ids", "team_id"}, respType: reflect.TypeFor[clickup.GuestResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/list/{list_id}/guest/{guest_id}", multipart: false, bodyType: reflect.TypeFor[clickup.GuestsAddToTaskRequest](), queryNames: []string{"include_shared"}, respType: reflect.TypeFor[clickup.GuestResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/list/{list_id}/guest/{guest_id}", multipart: false, bodyType: nil, queryNames: []string{"include_shared"}, respType: reflect.TypeFor[clickup.GuestResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/folder/{folder_id}/guest/{guest_id}", multipart: false, bodyType: reflect.TypeFor[clickup.GuestsAddToTaskRequest](), queryNames: []string{"include_shared"}, respType: reflect.TypeFor[clickup.GuestResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/folder/{folder_id}/guest/{guest_id}", multipart: false, bodyType: nil, queryNames: []string{"include_shared"}, respType: reflect.TypeFor[clickup.GuestResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/team/{team_id}/group", multipart: false, bodyType: reflect.TypeFor[clickup.GroupsCreateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.UserGroup]()},
		{specFile: "openapi.json", method: "put", path: "/v2/group/{group_id}", multipart: false, bodyType: reflect.TypeFor[clickup.GroupsUpdateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.UserGroup]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/group/{group_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "openapi.json", method: "get", path: "/v2/group", multipart: false, bodyType: nil, queryNames: []string{"team_id", "group_ids"}, respType: reflect.TypeFor[clickup.UserGroupsListResponse]()},
		{specFile: "openapi.json", method: "get", path: "/v2/team/{team_id}/webhook", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.WebhooksListResponse]()},
		{specFile: "openapi.json", method: "post", path: "/v2/team/{team_id}/webhook", multipart: false, bodyType: reflect.TypeFor[clickup.WebhooksCreateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.WebhookResponse]()},
		{specFile: "openapi.json", method: "put", path: "/v2/webhook/{webhook_id}", multipart: false, bodyType: reflect.TypeFor[clickup.WebhooksUpdateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.WebhookResponse]()},
		{specFile: "openapi.json", method: "delete", path: "/v2/webhook/{webhook_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/docs", multipart: false, bodyType: nil, queryNames: []string{"id", "creator", "deleted", "archived", "parent_id", "parent_type", "page_id", "limit", "cursor", "next_cursor", "created_before", "created_after"}, respType: reflect.TypeFor[clickup.DocsSearchResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/docs", multipart: false, bodyType: reflect.TypeFor[clickup.DocsCreateRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.Doc]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.Doc]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/page_listing", multipart: false, bodyType: nil, queryNames: []string{"max_page_depth", "target_page_id"}, respType: reflect.TypeFor[[]clickup.PageListingItem]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages", multipart: false, bodyType: nil, queryNames: []string{"max_page_depth", "content_format"}, respType: reflect.TypeFor[[]clickup.Page]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages", multipart: false, bodyType: reflect.TypeFor[clickup.DocsCreatePageRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.Page]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id}", multipart: false, bodyType: nil, queryNames: []string{"content_format"}, respType: reflect.TypeFor[clickup.Page]()},
		{specFile: "v3.json", method: "put", path: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id}", multipart: false, bodyType: reflect.TypeFor[clickup.DocsUpdatePageRequest](), queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "delete", path: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/chat/channels", multipart: false, bodyType: nil, queryNames: []string{"description_format", "cursor", "limit", "is_follower", "include_closed", "with_message_since", "channel_types"}, respType: reflect.TypeFor[clickup.ChatListChannelsResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/chat/channels", multipart: false, bodyType: reflect.TypeFor[clickup.ChatCreateChannelRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ChatCreateChannelResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/chat/channels/location", multipart: false, bodyType: reflect.TypeFor[clickup.ChatCreateLocationChannelRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ChatCreateChannelResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/chat/channels/direct_message", multipart: false, bodyType: reflect.TypeFor[clickup.ChatCreateDirectMessageChannelRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ChatCreateChannelResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}", multipart: false, bodyType: nil, queryNames: []string{"description_format"}, respType: reflect.TypeFor[clickup.ChatCreateChannelResponse]()},
		{specFile: "v3.json", method: "patch", path: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}", multipart: false, bodyType: reflect.TypeFor[clickup.ChatUpdateChannelRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ChatCreateChannelResponse]()},
		{specFile: "v3.json", method: "delete", path: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.ChatListChannelFollowersResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/members", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.ChatListChannelFollowersResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/messages", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit", "content_format"}, respType: reflect.TypeFor[clickup.ChatListMessagesResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/messages", multipart: false, bodyType: reflect.TypeFor[clickup.ChatCreateMessageRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ChatCreateMessageResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}", multipart: false, bodyType: nil, queryNames: []string{"content_format"}, respType: reflect.TypeFor[clickup.ChatGetMessageResponse]()},
		{specFile: "v3.json", method: "patch", path: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}", multipart: false, bodyType: reflect.TypeFor[clickup.ChatUpdateMessageRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ChatUpdateMessageResponse]()},
		{specFile: "v3.json", method: "delete", path: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.ChatListMessageReactionsResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions", multipart: false, bodyType: reflect.TypeFor[clickup.ChatCreateReactionRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ChatCreateMessageRequestReaction]()},
		{specFile: "v3.json", method: "delete", path: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions/{reaction}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/replies", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit", "content_format"}, respType: reflect.TypeFor[clickup.ChatListMessageRepliesResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/replies", multipart: false, bodyType: reflect.TypeFor[clickup.ChatCreateReplyMessageRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ChatCreateReplyMessageResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/tagged_users", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.ChatListChannelFollowersResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers/{user_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "delete", path: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers/{user_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/scheduled_messages", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit", "content_format"}, respType: reflect.TypeFor[clickup.ChatListChannelScheduledMessagesResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/scheduled_messages", multipart: false, bodyType: reflect.TypeFor[clickup.ChatCreateScheduledMessageRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ChatCreateScheduledMessageResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/chat/scheduled_messages", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit", "content_format"}, respType: reflect.TypeFor[clickup.ChatListChannelScheduledMessagesResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id}", multipart: false, bodyType: nil, queryNames: []string{"content_format"}, respType: reflect.TypeFor[clickup.ChatCreateScheduledMessageResponse]()},
		{specFile: "v3.json", method: "patch", path: "/api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id}", multipart: false, bodyType: reflect.TypeFor[clickup.ChatUpdateScheduledMessageRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.ChatCreateScheduledMessageResponse]()},
		{specFile: "v3.json", method: "delete", path: "/api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/comments/types/{comment_type}/subtypes", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.ChatListCommentSubtypesResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.PersonalPrioritiesListResponse]()},
		{specFile: "v3.json", method: "put", path: "/api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id}", multipart: false, bodyType: reflect.TypeFor[clickup.PersonalPrioritiesPutRequest](), queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "patch", path: "/api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id}", multipart: false, bodyType: reflect.TypeFor[clickup.PersonalPrioritiesMoveRequest](), queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "delete", path: "/api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.ACLsGetResponse]()},
		{specFile: "v3.json", method: "patch", path: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls", multipart: false, bodyType: reflect.TypeFor[clickup.ACLsUpdateRequest](), queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/effective", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.ACLsGetEffectiveResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/effective/entries", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.ACLsListEffectiveEntriesResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/entries", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.ACLsListEntriesResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/people_fields", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.PeopleFieldsListResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/users/{user_id}/people_field_values", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit", "include_empty_values"}, respType: reflect.TypeFor[clickup.PeopleFieldsListUserValuesResponse]()},
		{specFile: "v3.json", method: "patch", path: "/api/v3/workspaces/{workspace_id}/users/{user_id}/people_field_values", multipart: false, bodyType: reflect.TypeFor[clickup.PeopleFieldsSetUserValuesRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.PeopleFieldsSetUserValuesResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/users/people_field_values/search", multipart: false, bodyType: reflect.TypeFor[clickup.PeopleFieldsSearchUserValuesRequest](), queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.PeopleFieldsListUserValuesResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/ai/skills", multipart: false, bodyType: nil, queryNames: []string{"cursor", "limit", "status", "category", "creator_id", "query"}, respType: reflect.TypeFor[clickup.AIListSkillsResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/ai/skills", multipart: false, bodyType: reflect.TypeFor[clickup.AICreateSkillRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.AICreateSkillResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/ai/skills/{skill_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: reflect.TypeFor[clickup.AICreateSkillResponse]()},
		{specFile: "v3.json", method: "patch", path: "/api/v3/workspaces/{workspace_id}/ai/skills/{skill_id}", multipart: false, bodyType: reflect.TypeFor[clickup.AIUpdateSkillRequest](), queryNames: []string{}, respType: reflect.TypeFor[clickup.AICreateSkillResponse]()},
		{specFile: "v3.json", method: "delete", path: "/api/v3/workspaces/{workspace_id}/ai/skills/{skill_id}", multipart: false, bodyType: nil, queryNames: []string{}, respType: nil},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/ai_credit_usage", multipart: false, bodyType: nil, queryNames: []string{"month"}, respType: reflect.TypeFor[clickup.AIGetCreditUsageResponse]()},
		{specFile: "v3.json", method: "get", path: "/api/v3/workspaces/{workspace_id}/ai_credit_usage/rows", multipart: false, bodyType: nil, queryNames: []string{"month", "cursor", "limit"}, respType: reflect.TypeFor[clickup.AIListCreditUsageRowsResponse]()},
		{specFile: "v3.json", method: "post", path: "/api/v3/workspaces/{workspace_id}/auditlogs", multipart: false, bodyType: reflect.TypeFor[clickup.AuditLogsQueryRequest](), queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[clickup.AuditLogsQueryResponse]()},
	}

	// Ensure bindings cover every single operation in both specs (211 total).
	boundKeys := make(map[string]bool, len(bindings))
	for _, b := range bindings {
		boundKeys[b.specFile+" "+b.method+" "+b.path] = true
	}
	totalSpecOps := 0
	for name, root := range specs {
		pathsObj, _ := root["paths"].(map[string]any)
		for p, rawItem := range pathsObj {
			item, _ := rawItem.(map[string]any)
			for _, m := range []string{"get", "post", "put", "patch", "delete"} {
				if _, ok := item[m]; ok {
					totalSpecOps++
					key := name + " " + m + " " + p
					if !boundKeys[key] {
						t.Errorf("spec operation %s missing from bindings", key)
					}
				}
			}
		}
	}
	if totalSpecOps != 211 {
		t.Fatalf("expected 211 total OpenAPI operations, got %d", totalSpecOps)
	}

	// Field-level exceptions with explicit justification (no wildcards).
	fieldExceptions := map[string]string{
		// Location custom field variant inside anyOf value (16 variants of mixed types);
		// typed via CustomFieldLocationValue and passed in Value.
		"POST /v2/list/{list_id}/task body.custom_fields[].value": "anyOf with 15 primitive/object variants; typed helper CustomFieldLocationValue covers location variant",
		"POST /v2/task/{task_id}/field/{field_id} body.value":     "anyOf with 16 primitive/object variants; typed helper CustomFieldLocationValue covers location variant",
	}

	for _, b := range bindings {
		root := specs[b.specFile]
		pathsObj, _ := root["paths"].(map[string]any)
		item, ok := pathsObj[b.path].(map[string]any)
		if !ok {
			t.Fatalf("path %s missing from %s", b.path, b.specFile)
		}
		op, ok := item[b.method].(map[string]any)
		if !ok {
			t.Fatalf("operation %s %s missing from %s", strings.ToUpper(b.method), b.path, b.specFile)
		}
		label := strings.ToUpper(b.method) + " " + b.path

		// Verify query parameters.
		querySet := make(map[string]bool, len(b.queryNames))
		for _, q := range b.queryNames {
			querySet[q] = true
		}
		if params, ok := op["parameters"].([]any); ok {
			for _, rawParam := range params {
				p := resolveSchemaRef(root, rawParam, 0)
				if p["in"] == "query" {
					name, _ := p["name"].(string)
					if !querySet[name] {
						t.Errorf("%s: query parameter %q not covered by Go operation", label, name)
					}
				}
			}
		}

		// Verify request body schema recursively against the typed Go struct.
		if !b.multipart {
			if rb := resolveSchemaRef(root, op["requestBody"], 0); rb != nil {
				for _, problem := range validateMediaAgainstType(root, rb["content"], b.bodyType, label+" body", fieldExceptions) {
					t.Error(problem)
				}
			}
		}

		// Verify 2xx response schemas recursively against the typed Go struct.
		responses, _ := op["responses"].(map[string]any)
		for code, rawResp := range responses {
			if len(code) != 3 || code[0] != '2' {
				continue
			}
			resp := resolveSchemaRef(root, rawResp, 0)
			for _, problem := range validateMediaAgainstType(root, resp["content"], b.respType, label+" ("+code+") response", fieldExceptions) {
				t.Error(problem)
			}
		}
	}

	// Inversion check: prove that raw JSON types are rejected when a schema
	// defines properties.
	t.Run("rejects_raw_json_for_typed_object", func(t *testing.T) {
		t.Parallel()
		objSchema := map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
			},
		}
		for _, rawType := range []reflect.Type{
			reflect.TypeFor[json.RawMessage](),
			reflect.TypeFor[map[string]any](),
			reflect.TypeFor[any](),
		} {
			problems := validateSchemaAgainstType(map[string]any{}, objSchema, rawType, "test", nil, 0)
			if len(problems) == 0 {
				t.Fatalf("expected raw type %v to be rejected for schema with properties", rawType)
			}
		}
	})
}

// TestResponseTypesAcceptAllNullFields proves that every public API response
// struct decodes cleanly when all of its JSON fields arrive as null.
func TestResponseTypesAcceptAllNullFields(t *testing.T) {
	t.Parallel()

	responseTypes := []reflect.Type{
		reflect.TypeFor[clickup.AuthExchangeOAuthCodeResponse](),
		reflect.TypeFor[clickup.AuthorizedUserResponse](),
		reflect.TypeFor[clickup.AuthGetOIDCUserInfoResponse](),
		reflect.TypeFor[clickup.AuthGetOIDCJWKSResponse](),
		reflect.TypeFor[clickup.WorkspacesListResponse](),
		reflect.TypeFor[clickup.WorkspacesSeatsResponse](),
		reflect.TypeFor[clickup.WorkspacesPlanResponse](),
		reflect.TypeFor[clickup.SharedHierarchyResponse](),
		reflect.TypeFor[clickup.CustomRolesResponse](),
		reflect.TypeFor[clickup.WorkspacesCustomTaskTypesResponse](),
		reflect.TypeFor[clickup.SpacesListResponse](),
		reflect.TypeFor[clickup.Space](),
		reflect.TypeFor[clickup.FoldersListResponse](),
		reflect.TypeFor[clickup.Folder](),
		reflect.TypeFor[clickup.ListsListResponse](),
		reflect.TypeFor[clickup.List](),
		reflect.TypeFor[clickup.MembersResponse](),
		reflect.TypeFor[clickup.TasksListResponse](),
		reflect.TypeFor[clickup.Task](),
		reflect.TypeFor[clickup.TaskTimeInStatus](),
		reflect.TypeFor[clickup.TasksBulkTimeInStatusResponse](),
		reflect.TypeFor[clickup.TaskResponse](),
		reflect.TypeFor[clickup.TasksMoveResponse](),
		reflect.TypeFor[clickup.TasksListsResponse](),
		reflect.TypeFor[clickup.TasksTagsResponse](),
		reflect.TypeFor[clickup.TasksGroupWatchersResponse](),
		reflect.TypeFor[clickup.TasksPointEstimatesResponse](),
		reflect.TypeFor[clickup.TaskTimeEstimatesResponse](),
		reflect.TypeFor[clickup.TaskTimeEstimatesUpdateResponse](),
		reflect.TypeFor[clickup.ChecklistResponse](),
		reflect.TypeFor[clickup.TagsListResponse](),
		reflect.TypeFor[clickup.TagResponse](),
		reflect.TypeFor[clickup.CustomFieldsListResponse](),
		reflect.TypeFor[clickup.CommentsResponse](),
		reflect.TypeFor[clickup.CreateCommentResponse](),
		reflect.TypeFor[clickup.Attachment](),
		reflect.TypeFor[clickup.AttachmentsListResponse](),
		reflect.TypeFor[clickup.ViewsListResponse](),
		reflect.TypeFor[clickup.ViewResponse](),
		reflect.TypeFor[clickup.GoalsListResponse](),
		reflect.TypeFor[clickup.GoalResponse](),
		reflect.TypeFor[clickup.KeyResultResponse](),
		reflect.TypeFor[clickup.TemplatesListTaskTemplatesResponse](),
		reflect.TypeFor[clickup.TemplatesListListTemplatesResponse](),
		reflect.TypeFor[clickup.TimeEntriesResponse](),
		reflect.TypeFor[clickup.TimeEntryResponse](),
		reflect.TypeFor[clickup.TimeEntryHistoryResponse](),
		reflect.TypeFor[clickup.TimeEntryTagsResponse](),
		reflect.TypeFor[clickup.LegacyTaskTimeResponse](),
		reflect.TypeFor[clickup.TimeTrackingTrackLegacyTaskTimeResponse](),
		reflect.TypeFor[clickup.WorkspaceResponse](),
		reflect.TypeFor[clickup.MemberResponse](),
		reflect.TypeFor[clickup.GuestResponse](),
		reflect.TypeFor[clickup.UserGroup](),
		reflect.TypeFor[clickup.UserGroupsListResponse](),
		reflect.TypeFor[clickup.WebhooksListResponse](),
		reflect.TypeFor[clickup.WebhookResponse](),
		reflect.TypeFor[clickup.DocsSearchResponse](),
		reflect.TypeFor[clickup.Doc](),
		reflect.TypeFor[clickup.Page](),
		reflect.TypeFor[clickup.ChatListChannelsResponse](),
		reflect.TypeFor[clickup.ChatCreateChannelResponse](),
		reflect.TypeFor[clickup.ChatListChannelFollowersResponse](),
		reflect.TypeFor[clickup.ChatListMessagesResponse](),
		reflect.TypeFor[clickup.ChatCreateMessageResponse](),
		reflect.TypeFor[clickup.ChatGetMessageResponse](),
		reflect.TypeFor[clickup.ChatUpdateMessageResponse](),
		reflect.TypeFor[clickup.ChatListMessageReactionsResponse](),
		reflect.TypeFor[clickup.ChatCreateMessageRequestReaction](),
		reflect.TypeFor[clickup.ChatListMessageRepliesResponse](),
		reflect.TypeFor[clickup.ChatCreateReplyMessageResponse](),
		reflect.TypeFor[clickup.ChatListChannelScheduledMessagesResponse](),
		reflect.TypeFor[clickup.ChatCreateScheduledMessageResponse](),
		reflect.TypeFor[clickup.ChatListCommentSubtypesResponse](),
		reflect.TypeFor[clickup.PersonalPrioritiesListResponse](),
		reflect.TypeFor[clickup.ACLsGetResponse](),
		reflect.TypeFor[clickup.ACLsGetEffectiveResponse](),
		reflect.TypeFor[clickup.ACLsListEffectiveEntriesResponse](),
		reflect.TypeFor[clickup.ACLsListEntriesResponse](),
		reflect.TypeFor[clickup.PeopleFieldsListResponse](),
		reflect.TypeFor[clickup.PeopleFieldsListUserValuesResponse](),
		reflect.TypeFor[clickup.PeopleFieldsSetUserValuesResponse](),
		reflect.TypeFor[clickup.AIListSkillsResponse](),
		reflect.TypeFor[clickup.AICreateSkillResponse](),
		reflect.TypeFor[clickup.AIGetCreditUsageResponse](),
		reflect.TypeFor[clickup.AIListCreditUsageRowsResponse](),
		reflect.TypeFor[clickup.AuditLogsQueryResponse](),
		reflect.TypeFor[clickup.WebhookEvent](),
		reflect.TypeFor[clickup.WebhookHistoryItem](),
	}
	for _, rt := range responseTypes {
		fields := collectTopLevelJSONFields(rt)
		nullObj := make(map[string]any, len(fields))
		for _, f := range fields {
			nullObj[f] = nil
		}
		payload, err := json.Marshal(nullObj)
		if err != nil {
			t.Fatalf("Marshal all-null %s: %v", rt.Name(), err)
		}
		dst := reflect.New(rt).Interface()
		if err := json.Unmarshal(payload, dst); err != nil {
			t.Errorf("%s rejected all-null JSON %s: %v", rt.Name(), string(payload), err)
		}
	}
}

// TestSecretFieldsUseSecretType scans all exported struct types by reflection
// and fails if any field whose name indicates a password, token, secret, or
// credential key is not typed as [clickup.Secret].
func TestSecretFieldsUseSecretType(t *testing.T) {
	t.Parallel()

	exportedTypes := []reflect.Type{
		reflect.TypeFor[clickup.Client](),
		reflect.TypeFor[clickup.Response](),
		reflect.TypeFor[clickup.APIError](),
		reflect.TypeFor[clickup.ErrorItem](),
		reflect.TypeFor[clickup.RateLimit](),
		reflect.TypeFor[clickup.RetryPolicy](),
		reflect.TypeFor[clickup.EpochMillis](),
		reflect.TypeFor[clickup.StringID](),
		reflect.TypeFor[clickup.OrderIndex](),
		reflect.TypeFor[clickup.FlexInt](),
		reflect.TypeFor[clickup.CustomFieldValue](),
		reflect.TypeFor[clickup.CustomTaskIDOptions](),
		reflect.TypeFor[clickup.CustomFieldFilter](),
		reflect.TypeFor[clickup.ListOptions](),
		reflect.TypeFor[clickup.CommentCursor](),
		reflect.TypeFor[clickup.WebhookHistoryItem](),
		reflect.TypeFor[clickup.WebhookEvent](),
		reflect.TypeFor[clickup.CustomFieldLocation](),
		reflect.TypeFor[clickup.CustomFieldLocationValue](),
		reflect.TypeFor[clickup.CustomRole](),
		reflect.TypeFor[clickup.User](),
		reflect.TypeFor[clickup.Member](),
		reflect.TypeFor[clickup.MemberProfileInfo](),
		reflect.TypeFor[clickup.GuestShared](),
		reflect.TypeFor[clickup.Guest](),
		reflect.TypeFor[clickup.Status](),
		reflect.TypeFor[clickup.Priority](),
		reflect.TypeFor[clickup.Tag](),
		reflect.TypeFor[clickup.Workspace](),
		reflect.TypeFor[clickup.FeatureToggle](),
		reflect.TypeFor[clickup.SpaceDueDatesFeature](),
		reflect.TypeFor[clickup.SpaceTimeEstimatesFeature](),
		reflect.TypeFor[clickup.SpaceFeatures](),
		reflect.TypeFor[clickup.Space](),
		reflect.TypeFor[clickup.SpaceRef](),
		reflect.TypeFor[clickup.FolderRef](),
		reflect.TypeFor[clickup.ListRef](),
		reflect.TypeFor[clickup.Folder](),
		reflect.TypeFor[clickup.List](),
		reflect.TypeFor[clickup.UserGroupAvatar](),
		reflect.TypeFor[clickup.UserGroup](),
		reflect.TypeFor[clickup.ChecklistItem](),
		reflect.TypeFor[clickup.Checklist](),
		reflect.TypeFor[clickup.TypeConfigOption](),
		reflect.TypeFor[clickup.TypeConfigTracking](),
		reflect.TypeFor[clickup.TypeConfig](),
		reflect.TypeFor[clickup.CustomField](),
		reflect.TypeFor[clickup.TaskDependency](),
		reflect.TypeFor[clickup.TaskLink](),
		reflect.TypeFor[clickup.TaskSharing](),
		reflect.TypeFor[clickup.AttachmentEmailData](),
		reflect.TypeFor[clickup.Attachment](),
		reflect.TypeFor[clickup.Task](),
		reflect.TypeFor[clickup.CommentBlockAttributes](),
		reflect.TypeFor[clickup.CommentBlock](),
		reflect.TypeFor[clickup.CommentReaction](),
		reflect.TypeFor[clickup.Comment](),
		reflect.TypeFor[clickup.ViewParent](),
		reflect.TypeFor[clickup.ViewGrouping](),
		reflect.TypeFor[clickup.ViewDivide](),
		reflect.TypeFor[clickup.ViewSortField](),
		reflect.TypeFor[clickup.ViewSorting](),
		reflect.TypeFor[clickup.ViewFilterField](),
		reflect.TypeFor[clickup.ViewFilters](),
		reflect.TypeFor[clickup.ViewColumnField](),
		reflect.TypeFor[clickup.ViewColumns](),
		reflect.TypeFor[clickup.ViewTeamSidebar](),
		reflect.TypeFor[clickup.ViewSettings](),
		reflect.TypeFor[clickup.View](),
		reflect.TypeFor[clickup.TimeEntryTask](),
		reflect.TypeFor[clickup.TimeEntryTaskLocation](),
		reflect.TypeFor[clickup.TimeEntryApproval](),
		reflect.TypeFor[clickup.TimeEntry](),
		reflect.TypeFor[clickup.TimeEntryHistoryItem](),
		reflect.TypeFor[clickup.KeyResult](),
		reflect.TypeFor[clickup.KeyResultAction](),
		reflect.TypeFor[clickup.Goal](),
		reflect.TypeFor[clickup.GoalFolder](),
		reflect.TypeFor[clickup.WebhookHealth](),
		reflect.TypeFor[clickup.Webhook](),
		reflect.TypeFor[clickup.DocParent](),
		reflect.TypeFor[clickup.DocAvatar](),
		reflect.TypeFor[clickup.PageCoverPosition](),
		reflect.TypeFor[clickup.PageCover](),
		reflect.TypeFor[clickup.PagePresentation](),
		reflect.TypeFor[clickup.Doc](),
		reflect.TypeFor[clickup.PageListingItem](),
		reflect.TypeFor[clickup.Page](),
		reflect.TypeFor[clickup.TimeInStatusDuration](),
		reflect.TypeFor[clickup.TimeInStatusEntry](),
		reflect.TypeFor[clickup.TaskTimeInStatus](),
		reflect.TypeFor[clickup.TaskUserEstimate](),
		reflect.TypeFor[clickup.LegacyTimeInterval](),
		reflect.TypeFor[clickup.LegacyTaskTimeEntry](),
		reflect.TypeFor[clickup.AuthorizedUserResponse](),
		reflect.TypeFor[clickup.WorkspacesListResponse](),
		reflect.TypeFor[clickup.WorkspaceResponse](),
		reflect.TypeFor[clickup.SharedHierarchyResponse](),
		reflect.TypeFor[clickup.CustomRolesResponse](),
		reflect.TypeFor[clickup.SpacesListResponse](),
		reflect.TypeFor[clickup.SpaceWriteRequest](),
		reflect.TypeFor[clickup.FoldersListResponse](),
		reflect.TypeFor[clickup.ListsListResponse](),
		reflect.TypeFor[clickup.MembersResponse](),
		reflect.TypeFor[clickup.MemberResponse](),
		reflect.TypeFor[clickup.GuestResponse](),
		reflect.TypeFor[clickup.TasksListResponse](),
		reflect.TypeFor[clickup.TaskResponse](),
		reflect.TypeFor[clickup.TaskTimeEstimatesResponse](),
		reflect.TypeFor[clickup.TaskTimeEstimatesUpdateResponse](),
		reflect.TypeFor[clickup.ChecklistResponse](),
		reflect.TypeFor[clickup.TagsListResponse](),
		reflect.TypeFor[clickup.TagResponse](),
		reflect.TypeFor[clickup.CustomFieldsListResponse](),
		reflect.TypeFor[clickup.CommentsResponse](),
		reflect.TypeFor[clickup.CreateCommentRequest](),
		reflect.TypeFor[clickup.CreateCommentResponse](),
		reflect.TypeFor[clickup.CommentVersion](),
		reflect.TypeFor[clickup.CommentVersionData](),
		reflect.TypeFor[clickup.CommentVersionContext](),
		reflect.TypeFor[clickup.CommentVersionAuditContext](),
		reflect.TypeFor[clickup.CommentVersionChange](),
		reflect.TypeFor[clickup.AttachmentsListResponse](),
		reflect.TypeFor[clickup.ViewsListResponse](),
		reflect.TypeFor[clickup.RequiredViews](),
		reflect.TypeFor[clickup.ViewResponse](),
		reflect.TypeFor[clickup.ViewWriteRequest](),
		reflect.TypeFor[clickup.GoalsListResponse](),
		reflect.TypeFor[clickup.GoalResponse](),
		reflect.TypeFor[clickup.KeyResultResponse](),
		reflect.TypeFor[clickup.TimeEntriesResponse](),
		reflect.TypeFor[clickup.TimeEntryResponse](),
		reflect.TypeFor[clickup.TimeEntryHistoryResponse](),
		reflect.TypeFor[clickup.TimeEntryTagsResponse](),
		reflect.TypeFor[clickup.LegacyTaskTimeResponse](),
		reflect.TypeFor[clickup.UserGroupsListResponse](),
		reflect.TypeFor[clickup.WebhooksListResponse](),
		reflect.TypeFor[clickup.WebhookResponse](),
		reflect.TypeFor[clickup.DocsSearchResponse](),
		reflect.TypeFor[clickup.AuthExchangeOAuthCodeRequest](),
		reflect.TypeFor[clickup.AuthExchangeOAuthCodeResponse](),
		reflect.TypeFor[clickup.AuthGetOIDCUserInfoResponse](),
		reflect.TypeFor[clickup.AuthGetOIDCJWKSResponseKey](),
		reflect.TypeFor[clickup.AuthGetOIDCJWKSResponse](),
		reflect.TypeFor[clickup.WorkspacesSeatsResponseMembers](),
		reflect.TypeFor[clickup.WorkspacesSeatsResponseGuests](),
		reflect.TypeFor[clickup.WorkspacesSeatsResponse](),
		reflect.TypeFor[clickup.WorkspacesPlanResponse](),
		reflect.TypeFor[clickup.WorkspacesCustomTaskTypesResponseCustomItem](),
		reflect.TypeFor[clickup.WorkspacesCustomTaskTypesResponse](),
		reflect.TypeFor[clickup.FoldersCreateRequest](),
		reflect.TypeFor[clickup.FoldersUpdateRequest](),
		reflect.TypeFor[clickup.FoldersMoveRequest](),
		reflect.TypeFor[clickup.FoldersCreateFromTemplateRequestOptions](),
		reflect.TypeFor[clickup.FoldersCreateFromTemplateRequest](),
		reflect.TypeFor[clickup.ListsCreateRequest](),
		reflect.TypeFor[clickup.ListsUpdateRequest](),
		reflect.TypeFor[clickup.ListsCreateFromFolderTemplateRequest](),
		reflect.TypeFor[clickup.ListsCreateFromSpaceTemplateRequestOptions](),
		reflect.TypeFor[clickup.ListsCreateFromSpaceTemplateRequest](),
		reflect.TypeFor[clickup.TasksCreateRequestCustomFieldValueOptions](),
		reflect.TypeFor[clickup.TasksCreateRequestCustomField](),
		reflect.TypeFor[clickup.TasksCreateRequest](),
		reflect.TypeFor[clickup.TasksUpdateRequestAssignees](),
		reflect.TypeFor[clickup.TasksUpdateRequestGroupAssignees](),
		reflect.TypeFor[clickup.TasksUpdateRequest](),
		reflect.TypeFor[clickup.TasksMergeRequest](),
		reflect.TypeFor[clickup.TasksBulkTimeInStatusResponseField27075wz](),
		reflect.TypeFor[clickup.TasksBulkTimeInStatusResponse](),
		reflect.TypeFor[clickup.TasksAddDependencyRequest](),
		reflect.TypeFor[clickup.TasksMoveRequestStatusMapping](),
		reflect.TypeFor[clickup.TasksMoveRequest](),
		reflect.TypeFor[clickup.TasksMoveResponseData](),
		reflect.TypeFor[clickup.TasksMoveResponse](),
		reflect.TypeFor[clickup.TasksListsResponseDataItem](),
		reflect.TypeFor[clickup.TasksListsResponse](),
		reflect.TypeFor[clickup.TasksTagsResponseDataItem](),
		reflect.TypeFor[clickup.TasksTagsResponse](),
		reflect.TypeFor[clickup.TasksGroupWatchersResponseDataItem](),
		reflect.TypeFor[clickup.TasksGroupWatchersResponse](),
		reflect.TypeFor[clickup.TasksPointEstimatesResponseData](),
		reflect.TypeFor[clickup.TasksPointEstimatesResponse](),
		reflect.TypeFor[clickup.TasksReplaceTimeEstimatesByUserRequestItem](),
		reflect.TypeFor[clickup.ChecklistsUpdateRequest](),
		reflect.TypeFor[clickup.ChecklistsCreateItemRequest](),
		reflect.TypeFor[clickup.ChecklistsUpdateItemRequest](),
		reflect.TypeFor[clickup.TagsCreateSpaceTagRequestTag](),
		reflect.TypeFor[clickup.TagsCreateSpaceTagRequest](),
		reflect.TypeFor[clickup.TagsUpdateSpaceTagRequestTag](),
		reflect.TypeFor[clickup.TagsUpdateSpaceTagRequest](),
		reflect.TypeFor[clickup.TagsDeleteSpaceTagRequest](),
		reflect.TypeFor[clickup.CustomFieldsSetValueRequestValueOptions](),
		reflect.TypeFor[clickup.CustomFieldsSetValueRequest](),
		reflect.TypeFor[clickup.CommentsCreateTaskCommentRequest](),
		reflect.TypeFor[clickup.CommentsCreateChatViewCommentRequest](),
		reflect.TypeFor[clickup.CommentsCreateListCommentRequest](),
		reflect.TypeFor[clickup.CommentsUpdateRequest](),
		reflect.TypeFor[clickup.GoalsCreateRequest](),
		reflect.TypeFor[clickup.GoalsUpdateRequest](),
		reflect.TypeFor[clickup.GoalsCreateKeyResultRequest](),
		reflect.TypeFor[clickup.GoalsUpdateKeyResultRequest](),
		reflect.TypeFor[clickup.TemplatesListTaskTemplatesResponse](),
		reflect.TypeFor[clickup.TemplatesListListTemplatesResponseTemplate](),
		reflect.TypeFor[clickup.TemplatesListListTemplatesResponse](),
		reflect.TypeFor[clickup.TimeTrackingCreateRequest](),
		reflect.TypeFor[clickup.TimeTrackingUpdateRequest](),
		reflect.TypeFor[clickup.TimeTrackingAddTagsRequest](),
		reflect.TypeFor[clickup.TimeTrackingRenameTagRequest](),
		reflect.TypeFor[clickup.TimeTrackingStartRequest](),
		reflect.TypeFor[clickup.TimeTrackingTrackLegacyTaskTimeRequest](),
		reflect.TypeFor[clickup.TimeTrackingTrackLegacyTaskTimeResponse](),
		reflect.TypeFor[clickup.UsersInviteRequest](),
		reflect.TypeFor[clickup.UsersUpdateRequest](),
		reflect.TypeFor[clickup.GuestsInviteRequest](),
		reflect.TypeFor[clickup.GuestsUpdateRequest](),
		reflect.TypeFor[clickup.GuestsAddToTaskRequest](),
		reflect.TypeFor[clickup.GroupsCreateRequest](),
		reflect.TypeFor[clickup.GroupsUpdateRequest](),
		reflect.TypeFor[clickup.WebhooksCreateRequest](),
		reflect.TypeFor[clickup.WebhooksUpdateRequest](),
		reflect.TypeFor[clickup.DocsCreateRequestParent](),
		reflect.TypeFor[clickup.DocsCreateRequest](),
		reflect.TypeFor[clickup.DocsCreatePageRequest](),
		reflect.TypeFor[clickup.DocsUpdatePageRequest](),
		reflect.TypeFor[clickup.ChatListChannelsResponseDataItemParent](),
		reflect.TypeFor[clickup.ChatListChannelsResponseDataItemDefaultView](),
		reflect.TypeFor[clickup.ChatListChannelsResponseDataItemCountsVersionVectorVectorItem](),
		reflect.TypeFor[clickup.ChatListChannelsResponseDataItemCountsVersionVector](),
		reflect.TypeFor[clickup.ChatListChannelsResponseDataItemCounts](),
		reflect.TypeFor[clickup.ChatListChannelsResponseDataItemLinks](),
		reflect.TypeFor[clickup.ChatListChannelsResponseDataItem](),
		reflect.TypeFor[clickup.ChatListChannelsResponse](),
		reflect.TypeFor[clickup.ChatCreateChannelRequest](),
		reflect.TypeFor[clickup.ChatCreateChannelResponse](),
		reflect.TypeFor[clickup.ChatCreateLocationChannelRequest](),
		reflect.TypeFor[clickup.ChatCreateDirectMessageChannelRequest](),
		reflect.TypeFor[clickup.ChatUpdateChannelRequest](),
		reflect.TypeFor[clickup.ChatListChannelFollowersResponseDataItem](),
		reflect.TypeFor[clickup.ChatListChannelFollowersResponse](),
		reflect.TypeFor[clickup.ChatListMessagesResponseDataItemPostDataSubtype](),
		reflect.TypeFor[clickup.ChatListMessagesResponseDataItemPostData](),
		reflect.TypeFor[clickup.ChatListMessagesResponseDataItemLinks](),
		reflect.TypeFor[clickup.ChatListMessagesResponseDataItem](),
		reflect.TypeFor[clickup.ChatListMessagesResponse](),
		reflect.TypeFor[clickup.ChatCreateMessageRequestReaction](),
		reflect.TypeFor[clickup.ChatCreateMessageRequestPostData](),
		reflect.TypeFor[clickup.ChatCreateMessageRequest](),
		reflect.TypeFor[clickup.ChatCreateMessageResponsePostData](),
		reflect.TypeFor[clickup.ChatCreateMessageResponse](),
		reflect.TypeFor[clickup.ChatGetMessageResponse](),
		reflect.TypeFor[clickup.ChatUpdateMessageRequest](),
		reflect.TypeFor[clickup.ChatUpdateMessageResponse](),
		reflect.TypeFor[clickup.ChatListMessageReactionsResponse](),
		reflect.TypeFor[clickup.ChatCreateReactionRequest](),
		reflect.TypeFor[clickup.ChatListMessageRepliesResponseDataItemLinks](),
		reflect.TypeFor[clickup.ChatListMessageRepliesResponseDataItem](),
		reflect.TypeFor[clickup.ChatListMessageRepliesResponse](),
		reflect.TypeFor[clickup.ChatCreateReplyMessageRequest](),
		reflect.TypeFor[clickup.ChatCreateReplyMessageResponse](),
		reflect.TypeFor[clickup.ChatListChannelScheduledMessagesResponseDataItem](),
		reflect.TypeFor[clickup.ChatListChannelScheduledMessagesResponse](),
		reflect.TypeFor[clickup.ChatCreateScheduledMessageRequest](),
		reflect.TypeFor[clickup.ChatCreateScheduledMessageResponse](),
		reflect.TypeFor[clickup.ChatUpdateScheduledMessageRequest](),
		reflect.TypeFor[clickup.ChatListCommentSubtypesResponse](),
		reflect.TypeFor[clickup.PersonalPrioritiesListResponseDataItemLinks](),
		reflect.TypeFor[clickup.PersonalPrioritiesListResponseDataItem](),
		reflect.TypeFor[clickup.PersonalPrioritiesListResponse](),
		reflect.TypeFor[clickup.PersonalPrioritiesPutRequest](),
		reflect.TypeFor[clickup.PersonalPrioritiesMoveRequest](),
		reflect.TypeFor[clickup.ACLsGetResponseDataSettings](),
		reflect.TypeFor[clickup.ACLsGetResponseDataLinks](),
		reflect.TypeFor[clickup.ACLsGetResponseData](),
		reflect.TypeFor[clickup.ACLsGetResponse](),
		reflect.TypeFor[clickup.ACLsUpdateRequestEntrie](),
		reflect.TypeFor[clickup.ACLsUpdateRequest](),
		reflect.TypeFor[clickup.ACLsGetEffectiveResponseDataLinks](),
		reflect.TypeFor[clickup.ACLsGetEffectiveResponseData](),
		reflect.TypeFor[clickup.ACLsGetEffectiveResponse](),
		reflect.TypeFor[clickup.ACLsListEffectiveEntriesResponseDataItem](),
		reflect.TypeFor[clickup.ACLsListEffectiveEntriesResponse](),
		reflect.TypeFor[clickup.ACLsListEntriesResponseDataItem](),
		reflect.TypeFor[clickup.ACLsListEntriesResponse](),
		reflect.TypeFor[clickup.PeopleFieldsListResponseDataItem](),
		reflect.TypeFor[clickup.PeopleFieldsListResponse](),
		reflect.TypeFor[clickup.PeopleFieldsListUserValuesResponseDataItemProvenance](),
		reflect.TypeFor[clickup.PeopleFieldsListUserValuesResponseDataItem](),
		reflect.TypeFor[clickup.PeopleFieldsListUserValuesResponse](),
		reflect.TypeFor[clickup.PeopleFieldsSetUserValuesRequestField](),
		reflect.TypeFor[clickup.PeopleFieldsSetUserValuesRequest](),
		reflect.TypeFor[clickup.PeopleFieldsSetUserValuesResponseDataFieldsFailedItem](),
		reflect.TypeFor[clickup.PeopleFieldsSetUserValuesResponseData](),
		reflect.TypeFor[clickup.PeopleFieldsSetUserValuesResponse](),
		reflect.TypeFor[clickup.PeopleFieldsSearchUserValuesRequest](),
		reflect.TypeFor[clickup.AIListSkillsResponseDataItem](),
		reflect.TypeFor[clickup.AIListSkillsResponse](),
		reflect.TypeFor[clickup.AICreateSkillRequest](),
		reflect.TypeFor[clickup.AICreateSkillResponseDataSubSkill](),
		reflect.TypeFor[clickup.AICreateSkillResponseDataFile](),
		reflect.TypeFor[clickup.AICreateSkillResponseData](),
		reflect.TypeFor[clickup.AICreateSkillResponse](),
		reflect.TypeFor[clickup.AIUpdateSkillRequest](),
		reflect.TypeFor[clickup.AIGetCreditUsageResponseDataPeriod](),
		reflect.TypeFor[clickup.AIGetCreditUsageResponseDataScope](),
		reflect.TypeFor[clickup.AIGetCreditUsageResponseDataUnits](),
		reflect.TypeFor[clickup.AIGetCreditUsageResponseDataTotals](),
		reflect.TypeFor[clickup.AIGetCreditUsageResponseDataLinks](),
		reflect.TypeFor[clickup.AIGetCreditUsageResponseData](),
		reflect.TypeFor[clickup.AIGetCreditUsageResponse](),
		reflect.TypeFor[clickup.AIListCreditUsageRowsResponseDataItem](),
		reflect.TypeFor[clickup.AIListCreditUsageRowsResponse](),
		reflect.TypeFor[clickup.AuditLogsQueryRequestFilter](),
		reflect.TypeFor[clickup.AuditLogsQueryRequest](),
		reflect.TypeFor[clickup.AuditLogsQueryResponseDataItem](),
		reflect.TypeFor[clickup.AuditLogsQueryResponse](),
	}

	// Justified allowlist for non-secret public identifiers whose names contain
	// "key" (for example, ClickUp Key Result IDs or JWK public key parameters).
	allow := map[string]string{
		"AuthGetOIDCJWKSResponseKey.Kid": "public OIDC JWK key identifier",
		"AuthGetOIDCJWKSResponseKey.Kty": "public OIDC JWK key type",
		"AuthGetOIDCJWKSResponse.Keys":   "public OIDC JWKS public key list",
		"WebhookEvent.KeyResultID":       "public ClickUp Key Result identifier",
		"Goal.KeyResults":                "public ClickUp Goal Key Results list",
		"KeyResultResponse.KeyResult":    "public ClickUp Goal Key Result object",
		"KeyResultAction.KeyResultID":    "public ClickUp Goal Key Result identifier",
		"User.RoleKey":                   "public ClickUp role key label (member, admin, etc.)",
	}

	secretType := reflect.TypeFor[clickup.Secret]()
	secretKeywords := []string{"password", "token", "secret", "apikey", "passphrase", "credential"}

	for _, rt := range exportedTypes {
		if rt.Kind() != reflect.Struct {
			continue
		}
		for i := range rt.NumField() {
			f := rt.Field(i)
			if !f.IsExported() {
				continue
			}
			low := strings.ToLower(f.Name)
			isSecretName := false
			for _, kw := range secretKeywords {
				if strings.Contains(low, kw) {
					isSecretName = true
					break
				}
			}
			if !isSecretName {
				continue
			}
			key := rt.Name() + "." + f.Name
			if _, ok := allow[key]; ok {
				continue
			}
			ft := unwrapPointer(f.Type)
			if ft != secretType {
				t.Errorf("exported field %s has type %v, want clickup.Secret", key, f.Type)
			}
		}
	}
}

// validateMediaAgainstType checks every media schema in rawContent against goType.
func validateMediaAgainstType(root map[string]any, rawContent any, goType reflect.Type, path string, exceptions map[string]string) []string {
	content, ok := rawContent.(map[string]any)
	if !ok {
		return nil
	}
	var problems []string
	for _, rawMedia := range content {
		media, ok := rawMedia.(map[string]any)
		if !ok {
			continue
		}
		problems = append(problems, validateSchemaAgainstType(root, media["schema"], goType, path, exceptions, 0)...)
	}
	return problems
}

// validateSchemaAgainstType recursively checks that every OpenAPI property in
// raw (including nested objects and array items) is represented by a typed Go
// struct field rather than json.RawMessage, map[string]any, or any.
func validateSchemaAgainstType(root map[string]any, raw any, goType reflect.Type, path string, exceptions map[string]string, depth int) []string {
	if depth > 8 {
		return nil
	}
	if _, ok := exceptions[path]; ok {
		return nil
	}
	schema := resolveSchemaRef(root, raw, 0)
	if schema == nil {
		return nil
	}
	var problems []string
	for _, comb := range []string{"allOf", "oneOf", "anyOf"} {
		if list, ok := schema[comb].([]any); ok {
			for _, sub := range list {
				problems = append(problems, validateSchemaAgainstType(root, sub, goType, path, exceptions, depth+1)...)
			}
		}
	}
	if items, ok := schema["items"]; ok {
		elemType := unwrapPointer(goType)
		if elemType != nil && (elemType.Kind() == reflect.Slice || elemType.Kind() == reflect.Array) && elemType != reflect.TypeFor[json.RawMessage]() {
			elemType = elemType.Elem()
		}
		problems = append(problems, validateSchemaAgainstType(root, items, elemType, path+"[]", exceptions, depth+1)...)
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok || len(props) == 0 {
		return problems
	}
	rt := unwrapPointer(goType)
	if rt == nil || isRawJSONType(rt) || rt.Kind() != reflect.Struct {
		return append(problems, fmt.Sprintf("%s: schema defines properties but Go type is %v (use a typed struct, not raw JSON)", path, goType))
	}
	fields := structJSONFieldTypes(rt)
	for name, propSchema := range props {
		ft, exists := fields[name]
		if !exists {
			problems = append(problems, fmt.Sprintf("%s.%s: missing from %v", path, name, rt))
			continue
		}
		problems = append(problems, validateSchemaAgainstType(root, propSchema, ft, path+"."+name, exceptions, depth+1)...)
	}
	return problems
}

// isRawJSONType reports whether t is json.RawMessage, an interface/any, or a
// map (which must not stand in for an OpenAPI object with explicit properties).
func isRawJSONType(t reflect.Type) bool {
	if t == reflect.TypeFor[json.RawMessage]() {
		return true
	}
	return t.Kind() == reflect.Interface || t.Kind() == reflect.Map
}

// unwrapPointer strips leading pointer indirections from t.
func unwrapPointer(t reflect.Type) reflect.Type {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

// structJSONFieldTypes maps exported JSON field names of struct t to their
// Go reflect.Type, including anonymous embedded structs.
func structJSONFieldTypes(t reflect.Type) map[string]reflect.Type {
	out := make(map[string]reflect.Type)
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if name == "-" {
			continue
		}
		if f.Anonymous && name == "" {
			if embedded := unwrapPointer(f.Type); embedded != nil && embedded.Kind() == reflect.Struct {
				for k, v := range structJSONFieldTypes(embedded) {
					out[k] = v
				}
			}
			continue
		}
		if name != "" {
			out[name] = f.Type
		}
	}
	return out
}

// resolveSchemaRef resolves local JSON pointer $ref links inside root.
func resolveSchemaRef(root map[string]any, raw any, depth int) map[string]any {
	if depth > 8 {
		return nil
	}
	obj, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	ref, _ := obj["$ref"].(string)
	if !strings.HasPrefix(ref, "#/") {
		return obj
	}
	var cur any = root
	for _, part := range strings.Split(ref[2:], "/") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return resolveSchemaRef(root, cur, depth+1)
}

// collectTopLevelJSONFields returns the top-level json tag names of struct t.
func collectTopLevelJSONFields(t reflect.Type) []string {
	var fields []string
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name != "" && name != "-" {
			fields = append(fields, name)
		}
	}
	return fields
}
