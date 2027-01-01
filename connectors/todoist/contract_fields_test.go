package todoist_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
)

// TestOpenAPIFieldsReflection proves that EVERY one of the 126 operations in
// openapi/openapi.json is bound to typed Go request/response structs and query
// parameters, and that raw JSON types (json.RawMessage, map[string]any, any)
// are rejected whenever the OpenAPI schema defines properties.
func TestOpenAPIFieldsReflection(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(filepath.Join("openapi", "openapi.json"))
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		t.Fatalf("parse openapi/openapi.json: %v", err)
	}

	// operationBinding pairs each OpenAPI operation with its Go request and
	// response types.
	type operationBinding struct {
		// method is the lowercase OpenAPI HTTP method.
		method string
		// path is the OpenAPI path template.
		path string
		// bodyType is the Go type marshaled as the JSON request body, if any.
		bodyType reflect.Type
		// multipartFields lists multipart/form-data field names sent by the operation.
		multipartFields []string
		// queryNames lists the query parameter names accepted by the operation.
		queryNames []string
		// respType is the Go type decoded from 2xx responses, if any.
		respType reflect.Type
	}

	bindings := []operationBinding{
		// Activity (1)
		{
			method: "get", path: "/api/v1/activities",
			queryNames: []string{"object_type", "object_id", "parent_project_id", "parent_item_id", "include_parent_object", "include_child_objects", "initiator_id", "initiator_id_null", "event_type", "ensure_last_state", "object_event_types", "workspace_id", "annotate_notes", "annotate_parents", "cursor", "limit", "date_from", "date_to"},
			respType:   reflect.TypeFor[todoist.Page[todoist.ActivityEvent]](),
		},
		// Authorization (3)
		{method: "delete", path: "/api/v1/access_tokens", queryNames: []string{"client_id", "client_secret", "access_token"}},
		{method: "post", path: "/api/v1/access_tokens/migrate_personal_token", bodyType: reflect.TypeFor[todoist.MigratePersonalTokenRequest](), respType: reflect.TypeFor[todoist.MigratePersonalTokenResponse]()},
		{method: "post", path: "/api/v1/revoke", bodyType: reflect.TypeFor[todoist.RevokeTokenRequest](), respType: reflect.TypeFor[json.RawMessage]()},
		// Backups (2)
		{method: "get", path: "/api/v1/backups", queryNames: []string{"mfa_token"}, respType: reflect.TypeFor[[]todoist.Backup]()},
		{method: "get", path: "/api/v1/backups/download", queryNames: []string{"file"}},
		// Billing (7)
		{method: "post", path: "/api/v1/payments/cancel_plan_with_redirect_to_stripe", bodyType: reflect.TypeFor[todoist.CancelPlanRequest](), respType: reflect.TypeFor[todoist.BillingPortalURLResponse]()},
		{method: "post", path: "/api/v1/payments/get_subscription_info", respType: reflect.TypeFor[todoist.SubscriptionInfo]()},
		{method: "post", path: "/api/v1/payments/reactivate_plan", respType: reflect.TypeFor[todoist.SubscriptionInfo]()},
		{method: "get", path: "/api/v1/usage_billing/history", queryNames: []string{"product", "types", "cursor", "limit", "workspace_id"}, respType: reflect.TypeFor[todoist.UsageBillingHistoryResponse]()},
		{method: "get", path: "/api/v1/usage_billing/state", queryNames: []string{"product", "workspace_id"}, respType: reflect.TypeFor[todoist.CreditStateResponse]()},
		{method: "post", path: "/api/v1/usage_billing/top_up", bodyType: reflect.TypeFor[todoist.TopUpRequest](), respType: reflect.TypeFor[todoist.TopUpResponse]()},
		{method: "get", path: "/api/v1/usage_billing/usage_summary", queryNames: []string{"product", "category", "since", "until", "group_by", "workspace_id"}, respType: reflect.TypeFor[todoist.UsageSummaryResponse]()},
		// Comments (7)
		{method: "get", path: "/api/v1/comments", queryNames: []string{"project_id", "task_id", "cursor", "limit", "public_key"}, respType: reflect.TypeFor[todoist.Page[todoist.Comment]]()},
		{method: "post", path: "/api/v1/comments", bodyType: reflect.TypeFor[todoist.CommentCreate](), respType: reflect.TypeFor[todoist.Comment]()},
		{method: "delete", path: "/api/v1/comments/{comment_id}"},
		{method: "get", path: "/api/v1/comments/{comment_id}", respType: reflect.TypeFor[todoist.Comment]()},
		{method: "post", path: "/api/v1/comments/{comment_id}", bodyType: reflect.TypeFor[todoist.CommentUpdate](), respType: reflect.TypeFor[*todoist.Comment]()},
		{method: "post", path: "/api/v1/comments/{comment_id}/reactions", bodyType: reflect.TypeFor[todoist.CommentReaction](), respType: reflect.TypeFor[todoist.Comment]()},
		{method: "post", path: "/api/v1/comments/{comment_id}/reactions/remove", bodyType: reflect.TypeFor[todoist.CommentReaction]()},
		// Emails (2)
		{method: "delete", path: "/api/v1/emails", queryNames: []string{"obj_type", "obj_id"}, respType: reflect.TypeFor[todoist.StatusOKResponse]()},
		{method: "put", path: "/api/v1/emails", bodyType: reflect.TypeFor[todoist.EmailRequest](), respType: reflect.TypeFor[todoist.EmailResponse]()},
		// Filters (1)
		{method: "delete", path: "/api/v1/filters/{filter_id}"},
		// Folders (5)
		{method: "get", path: "/api/v1/folders", queryNames: []string{"workspace_id", "cursor", "limit"}, respType: reflect.TypeFor[todoist.Page[todoist.Folder]]()},
		{method: "post", path: "/api/v1/folders", bodyType: reflect.TypeFor[todoist.FolderCreate](), respType: reflect.TypeFor[todoist.Folder]()},
		{method: "delete", path: "/api/v1/folders/{folder_id}"},
		{method: "get", path: "/api/v1/folders/{folder_id}", respType: reflect.TypeFor[todoist.Folder]()},
		{method: "post", path: "/api/v1/folders/{folder_id}", bodyType: reflect.TypeFor[todoist.FolderUpdate](), respType: reflect.TypeFor[todoist.Folder]()},
		// IDs (1)
		{method: "get", path: "/api/v1/id_mappings/{obj_name}/{obj_ids}", respType: reflect.TypeFor[[]todoist.IDMapping]()},
		// Labels (9)
		{method: "get", path: "/api/v1/labels", queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[todoist.Page[todoist.Label]]()},
		{method: "post", path: "/api/v1/labels", bodyType: reflect.TypeFor[todoist.LabelCreate](), respType: reflect.TypeFor[todoist.Label]()},
		{method: "get", path: "/api/v1/labels/search", queryNames: []string{"query", "cursor", "limit"}, respType: reflect.TypeFor[todoist.Page[todoist.Label]]()},
		{method: "get", path: "/api/v1/labels/shared", queryNames: []string{"omit_personal", "cursor", "limit"}, respType: reflect.TypeFor[todoist.Page[string]]()},
		{method: "post", path: "/api/v1/labels/shared/remove", bodyType: reflect.TypeFor[todoist.SharedLabelRemove]()},
		{method: "post", path: "/api/v1/labels/shared/rename", bodyType: reflect.TypeFor[todoist.SharedLabelRename]()},
		{method: "delete", path: "/api/v1/labels/{label_id}"},
		{method: "get", path: "/api/v1/labels/{label_id}", respType: reflect.TypeFor[todoist.Label]()},
		{method: "post", path: "/api/v1/labels/{label_id}", bodyType: reflect.TypeFor[todoist.LabelUpdate](), respType: reflect.TypeFor[todoist.Label]()},
		// Location reminders (5)
		{method: "get", path: "/api/v1/location_reminders", queryNames: []string{"task_id", "cursor", "limit"}, respType: reflect.TypeFor[todoist.Page[todoist.LocationReminder]]()},
		{method: "post", path: "/api/v1/location_reminders", bodyType: reflect.TypeFor[todoist.LocationReminderCreate](), respType: reflect.TypeFor[todoist.LocationReminder]()},
		{method: "delete", path: "/api/v1/location_reminders/{reminder_id}"},
		{method: "get", path: "/api/v1/location_reminders/{reminder_id}", respType: reflect.TypeFor[todoist.LocationReminder]()},
		{method: "post", path: "/api/v1/location_reminders/{reminder_id}", bodyType: reflect.TypeFor[todoist.LocationReminderUpdate](), respType: reflect.TypeFor[todoist.LocationReminder]()},
		// Projects (16)
		{method: "get", path: "/api/v1/projects", queryNames: []string{"folder_id", "workspace_id", "cursor", "limit"}, respType: reflect.TypeFor[todoist.Page[todoist.Project]]()},
		{method: "post", path: "/api/v1/projects", bodyType: reflect.TypeFor[todoist.ProjectCreate](), respType: reflect.TypeFor[todoist.Project]()},
		{method: "get", path: "/api/v1/projects/archived", queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[todoist.Page[todoist.Project]]()},
		{method: "post", path: "/api/v1/projects/from_template", bodyType: reflect.TypeFor[todoist.ProjectFromTemplateRequest](), respType: reflect.TypeFor[todoist.ProjectImportCreateResult]()},
		{method: "post", path: "/api/v1/projects/import", queryNames: []string{"name", "workspace_id"}, multipartFields: []string{"file", "name", "workspace_id"}, respType: reflect.TypeFor[todoist.ProjectImportResult]()},
		{method: "get", path: "/api/v1/projects/permissions", respType: reflect.TypeFor[todoist.ProjectPermissions]()},
		{method: "get", path: "/api/v1/projects/search", queryNames: []string{"query", "cursor", "limit"}, respType: reflect.TypeFor[todoist.Page[todoist.Project]]()},
		{method: "delete", path: "/api/v1/projects/{project_id}"},
		{method: "get", path: "/api/v1/projects/{project_id}", respType: reflect.TypeFor[todoist.Project]()},
		{method: "post", path: "/api/v1/projects/{project_id}", bodyType: reflect.TypeFor[todoist.ProjectUpdate](), respType: reflect.TypeFor[todoist.Project]()},
		{method: "post", path: "/api/v1/projects/{project_id}/archive", respType: reflect.TypeFor[todoist.Project]()},
		{method: "get", path: "/api/v1/projects/{project_id}/collaborators", queryNames: []string{"cursor", "limit", "public_key"}, respType: reflect.TypeFor[todoist.Page[todoist.Collaborator]]()},
		{method: "post", path: "/api/v1/projects/{project_id}/import", multipartFields: []string{"file"}, respType: reflect.TypeFor[todoist.ProjectImportResult]()},
		{method: "post", path: "/api/v1/projects/{project_id}/import_template", bodyType: reflect.TypeFor[todoist.ProjectImportTemplateRequest](), respType: reflect.TypeFor[todoist.ProjectImportResult]()},
		{method: "post", path: "/api/v1/projects/{project_id}/join", respType: reflect.TypeFor[todoist.ProjectJoinResponse]()},
		{method: "post", path: "/api/v1/projects/{project_id}/unarchive", respType: reflect.TypeFor[todoist.Project]()},
		// Reminders (5)
		{method: "get", path: "/api/v1/reminders", queryNames: []string{"task_id", "cursor", "limit"}, respType: reflect.TypeFor[todoist.Page[todoist.Reminder]]()},
		{method: "post", path: "/api/v1/reminders", bodyType: reflect.TypeFor[todoist.ReminderCreate](), respType: reflect.TypeFor[todoist.Reminder]()},
		{method: "delete", path: "/api/v1/reminders/{reminder_id}"},
		{method: "get", path: "/api/v1/reminders/{reminder_id}", respType: reflect.TypeFor[todoist.Reminder]()},
		{method: "post", path: "/api/v1/reminders/{reminder_id}", bodyType: reflect.TypeFor[todoist.ReminderUpdate](), respType: reflect.TypeFor[todoist.Reminder]()},
		// Sections (9)
		{method: "get", path: "/api/v1/sections", queryNames: []string{"project_id", "workspace_id", "cursor", "limit", "public_key"}, respType: reflect.TypeFor[todoist.Page[todoist.Section]]()},
		{method: "post", path: "/api/v1/sections", bodyType: reflect.TypeFor[todoist.SectionCreate](), respType: reflect.TypeFor[todoist.Section]()},
		{method: "get", path: "/api/v1/sections/archived", queryNames: []string{"project_id", "last_seen_id", "cursor", "limit"}, respType: reflect.TypeFor[todoist.SectionArchivedResponse]()},
		{method: "get", path: "/api/v1/sections/search", queryNames: []string{"query", "project_id", "workspace_id", "cursor", "limit"}, respType: reflect.TypeFor[todoist.Page[todoist.Section]]()},
		{method: "delete", path: "/api/v1/sections/{section_id}"},
		{method: "get", path: "/api/v1/sections/{section_id}", queryNames: []string{"public_key"}, respType: reflect.TypeFor[todoist.Section]()},
		{method: "post", path: "/api/v1/sections/{section_id}", bodyType: reflect.TypeFor[todoist.SectionUpdate](), respType: reflect.TypeFor[todoist.Section]()},
		{method: "post", path: "/api/v1/sections/{section_id}/archive", respType: reflect.TypeFor[todoist.Section]()},
		{method: "post", path: "/api/v1/sections/{section_id}/unarchive", respType: reflect.TypeFor[todoist.Section]()},
		// Tasks (12)
		{method: "get", path: "/api/v1/tasks", queryNames: []string{"project_id", "section_id", "parent_id", "label", "ids", "cursor", "limit"}, respType: reflect.TypeFor[todoist.Page[todoist.Task]]()},
		{method: "post", path: "/api/v1/tasks", bodyType: reflect.TypeFor[todoist.TaskCreate](), respType: reflect.TypeFor[todoist.Task]()},
		{method: "get", path: "/api/v1/tasks/completed/by_completion_date", queryNames: []string{"since", "until", "workspace_id", "project_id", "section_id", "parent_id", "filter_query", "filter_lang", "cursor", "limit", "public_key"}, respType: reflect.TypeFor[todoist.TasksCompletedResponse]()},
		{method: "get", path: "/api/v1/tasks/completed/by_due_date", queryNames: []string{"since", "until", "workspace_id", "project_id", "section_id", "parent_id", "filter_query", "filter_lang", "cursor", "limit"}, respType: reflect.TypeFor[todoist.TasksCompletedResponse]()},
		{method: "get", path: "/api/v1/tasks/filter", queryNames: []string{"query", "lang", "project_id", "section_id", "parent_id", "cursor", "limit"}, respType: reflect.TypeFor[todoist.Page[todoist.Task]]()},
		{method: "post", path: "/api/v1/tasks/quick", bodyType: reflect.TypeFor[todoist.TaskQuickAdd](), respType: reflect.TypeFor[todoist.QuickAddResponse]()},
		{method: "delete", path: "/api/v1/tasks/{task_id}"},
		{method: "get", path: "/api/v1/tasks/{task_id}", queryNames: []string{"public_key"}, respType: reflect.TypeFor[todoist.Task]()},
		{method: "post", path: "/api/v1/tasks/{task_id}", bodyType: reflect.TypeFor[todoist.TaskUpdate](), respType: reflect.TypeFor[todoist.Task]()},
		{method: "post", path: "/api/v1/tasks/{task_id}/close"},
		{method: "post", path: "/api/v1/tasks/{task_id}/move", bodyType: reflect.TypeFor[todoist.TaskMove](), respType: reflect.TypeFor[todoist.Task]()},
		{method: "post", path: "/api/v1/tasks/{task_id}/reopen"},
		// Templates (17)
		{method: "get", path: "/api/v1/templates", queryNames: []string{"template_type", "template_source", "locale", "limit", "cursor", "query", "category_id", "ids"}, respType: reflect.TypeFor[todoist.Page[todoist.Template]]()},
		{method: "get", path: "/api/v1/templates/categories", queryNames: []string{"template_type", "locale"}, respType: reflect.TypeFor[todoist.TemplateCategoriesResponse]()},
		{method: "post", path: "/api/v1/templates/create_project_from_file", multipartFields: []string{"file", "name", "workspace_id"}, respType: reflect.TypeFor[todoist.ProjectImportResult]()},
		{method: "get", path: "/api/v1/templates/file", queryNames: []string{"project_id", "use_relative_dates"}, respType: reflect.TypeFor[string]()},
		{method: "post", path: "/api/v1/templates/generate_description", bodyType: reflect.TypeFor[todoist.TemplateGenerateDescriptionRequest](), respType: reflect.TypeFor[todoist.GenerateDescriptionResponse]()},
		{method: "post", path: "/api/v1/templates/import_into_project_from_file", multipartFields: []string{"file", "project_id"}, respType: reflect.TypeFor[todoist.ProjectImportResult]()},
		{method: "post", path: "/api/v1/templates/import_into_project_from_template_id", bodyType: reflect.TypeFor[todoist.TemplateImportIntoProjectRequest](), respType: reflect.TypeFor[todoist.ProjectImportResult]()},
		{method: "get", path: "/api/v1/templates/preview", queryNames: []string{"project_id", "resolve_dates"}, respType: reflect.TypeFor[todoist.TemplatePreviewResponse]()},
		{method: "get", path: "/api/v1/templates/url", queryNames: []string{"project_id", "use_relative_dates"}, respType: reflect.TypeFor[todoist.FileURLResponse]()},
		{method: "post", path: "/api/v1/templates/user", bodyType: reflect.TypeFor[todoist.UserTemplateCreate](), respType: reflect.TypeFor[todoist.Template]()},
		{method: "post", path: "/api/v1/templates/user/import", queryNames: []string{"template_type", "name", "description", "color", "uploaded_file_name"}, bodyType: reflect.TypeFor[todoist.UserTemplateImportRequest](), multipartFields: []string{"color", "description", "file", "name", "template_type", "uploaded_file_name"}, respType: reflect.TypeFor[todoist.Template]()},
		{method: "post", path: "/api/v1/templates/user/preview", queryNames: []string{"resolve_dates"}, multipartFields: []string{"file", "resolve_dates"}, respType: reflect.TypeFor[todoist.TemplatePreviewResponse]()},
		{method: "delete", path: "/api/v1/templates/user/{template_id}"},
		{method: "put", path: "/api/v1/templates/user/{template_id}", bodyType: reflect.TypeFor[todoist.UserTemplateUpdate](), respType: reflect.TypeFor[todoist.Template]()},
		{method: "get", path: "/api/v1/templates/{template_id}", queryNames: []string{"locale"}, respType: reflect.TypeFor[todoist.Template]()},
		{method: "get", path: "/api/v1/templates/{template_id}/preview", queryNames: []string{"locale", "for_workspace", "resolve_dates"}, respType: reflect.TypeFor[todoist.TemplatePreviewResponse]()},
		{method: "post", path: "/api/v1/templates/{template_id}/use", bodyType: reflect.TypeFor[todoist.TemplateUseRequest](), respType: reflect.TypeFor[todoist.TemplateUseResponse]()},
		// Uploads (2)
		{method: "delete", path: "/api/v1/uploads", queryNames: []string{"file_url"}, respType: reflect.TypeFor[string]()},
		{method: "post", path: "/api/v1/uploads", multipartFields: []string{"file", "file_name", "project_id"}, respType: reflect.TypeFor[todoist.UploadResult]()},
		// User (3)
		{method: "put", path: "/api/v1/notification_setting", bodyType: reflect.TypeFor[todoist.NotificationSettingUpdate](), respType: reflect.TypeFor[map[string]map[string]bool]()},
		{method: "get", path: "/api/v1/tasks/completed/stats", respType: reflect.TypeFor[todoist.ProductivityStatsResponse]()},
		{method: "get", path: "/api/v1/user", respType: reflect.TypeFor[todoist.User]()},
		// Workspaces (19)
		{method: "get", path: "/api/v1/workspaces", respType: reflect.TypeFor[[]todoist.Workspace]()},
		{method: "post", path: "/api/v1/workspaces", bodyType: reflect.TypeFor[todoist.WorkspaceCreate](), respType: reflect.TypeFor[todoist.Workspace]()},
		{method: "get", path: "/api/v1/workspaces/invitations", queryNames: []string{"workspace_id"}, respType: reflect.TypeFor[[]string]()},
		{method: "get", path: "/api/v1/workspaces/invitations/all", queryNames: []string{"workspace_id"}, respType: reflect.TypeFor[[]todoist.WorkspaceInvitation]()},
		{method: "post", path: "/api/v1/workspaces/invitations/delete", bodyType: reflect.TypeFor[todoist.WorkspaceInvitationDeleteRequest](), respType: reflect.TypeFor[todoist.WorkspaceInvitation]()},
		{method: "put", path: "/api/v1/workspaces/invitations/{invite_code}/accept", respType: reflect.TypeFor[todoist.WorkspaceInvitation]()},
		{method: "put", path: "/api/v1/workspaces/invitations/{invite_code}/reject", respType: reflect.TypeFor[todoist.WorkspaceInvitation]()},
		{method: "post", path: "/api/v1/workspaces/join", bodyType: reflect.TypeFor[todoist.WorkspaceJoinRequest](), respType: reflect.TypeFor[todoist.WorkspaceUser]()},
		{method: "post", path: "/api/v1/workspaces/logo", multipartFields: []string{"delete", "file", "workspace_id"}, respType: reflect.TypeFor[*todoist.Workspace]()},
		{method: "get", path: "/api/v1/workspaces/plan_details", queryNames: []string{"workspace_id"}, respType: reflect.TypeFor[todoist.WorkspacePlanDetails]()},
		{method: "get", path: "/api/v1/workspaces/users", queryNames: []string{"workspace_id", "cursor", "limit", "sort"}, respType: reflect.TypeFor[todoist.WorkspaceUsersResponse]()},
		{method: "delete", path: "/api/v1/workspaces/{workspace_id}"},
		{method: "get", path: "/api/v1/workspaces/{workspace_id}", respType: reflect.TypeFor[todoist.Workspace]()},
		{method: "post", path: "/api/v1/workspaces/{workspace_id}", bodyType: reflect.TypeFor[todoist.WorkspaceUpdate](), respType: reflect.TypeFor[todoist.Workspace]()},
		{method: "get", path: "/api/v1/workspaces/{workspace_id}/projects/active", queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[todoist.WorkspaceProjectsResponse]()},
		{method: "get", path: "/api/v1/workspaces/{workspace_id}/projects/archived", queryNames: []string{"cursor", "limit"}, respType: reflect.TypeFor[todoist.WorkspaceProjectsResponse]()},
		{method: "post", path: "/api/v1/workspaces/{workspace_id}/users/invite", bodyType: reflect.TypeFor[todoist.WorkspaceInviteUsersRequest](), respType: reflect.TypeFor[todoist.WorkspaceInviteUsersResponse]()},
		{method: "delete", path: "/api/v1/workspaces/{workspace_id}/users/{user_id}", respType: reflect.TypeFor[todoist.StatusOKResponse]()},
		{method: "post", path: "/api/v1/workspaces/{workspace_id}/users/{user_id}", bodyType: reflect.TypeFor[todoist.WorkspaceUserUpdateRequest](), respType: reflect.TypeFor[todoist.WorkspaceUser]()},
	}

	pathsObj, _ := root["paths"].(map[string]any)
	boundSet := make(map[string]bool, len(bindings))
	for _, b := range bindings {
		key := strings.ToUpper(b.method) + " " + b.path
		boundSet[key] = true

		item, ok := pathsObj[b.path].(map[string]any)
		if !ok {
			t.Fatalf("path %s missing from openapi/openapi.json", b.path)
		}
		op, ok := item[b.method].(map[string]any)
		if !ok {
			t.Fatalf("operation %s missing from openapi/openapi.json", key)
		}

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
						t.Errorf("%s: query parameter %q not covered by Go operation", key, name)
					}
				}
			}
		}

		// Verify request body schemas.
		if rb := resolveSchemaRef(root, op["requestBody"], 0); rb != nil {
			content, _ := rb["content"].(map[string]any)
			for ct, rawMedia := range content {
				media, _ := rawMedia.(map[string]any)
				switch ct {
				case "application/json":
					for _, problem := range validateSchemaAgainstType(root, media["schema"], b.bodyType, key+" body", 0) {
						t.Error(problem)
					}
				case "multipart/form-data":
					mpSet := make(map[string]bool, len(b.multipartFields))
					for _, f := range b.multipartFields {
						mpSet[f] = true
					}
					s := resolveSchemaRef(root, media["schema"], 0)
					if props, ok := s["properties"].(map[string]any); ok {
						for propName := range props {
							if !mpSet[propName] {
								t.Errorf("%s multipart field %q not covered by Go operation", key, propName)
							}
						}
					}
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
			for _, problem := range validateMediaAgainstType(root, resp["content"], b.respType, key+" ("+code+") response") {
				t.Error(problem)
			}
		}
	}

	// Ensure every single operation in openapi/openapi.json is covered (all 126).
	for p, rawItem := range pathsObj {
		item, _ := rawItem.(map[string]any)
		for _, m := range []string{"get", "post", "put", "patch", "delete"} {
			if _, exists := item[m]; exists {
				key := strings.ToUpper(m) + " " + p
				if !boundSet[key] {
					t.Errorf("OpenAPI operation %s is missing from reflection bindings", key)
				}
			}
		}
	}
	if len(bindings) != 126 {
		t.Fatalf("expected 126 REST operation bindings, got %d", len(bindings))
	}

	// Inversion check: prove raw JSON types are rejected for schemas with properties.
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
			problems := validateSchemaAgainstType(map[string]any{}, objSchema, rawType, "test", 0)
			if len(problems) == 0 {
				t.Fatalf("expected raw type %v to be rejected for schema with properties", rawType)
			}
		}
	})
}

// allPublicResourceTypes returns every public API response/resource struct
// type that embeds ExtraFields so both null-tolerance and unknown-field
// round-trip preservation are verified uniformly.
func allPublicResourceTypes() []reflect.Type {
	return []reflect.Type{
		reflect.TypeFor[todoist.Due](),
		reflect.TypeFor[todoist.Deadline](),
		reflect.TypeFor[todoist.Duration](),
		reflect.TypeFor[todoist.Page[todoist.Task]](),
		reflect.TypeFor[todoist.AttributionCard](),
		reflect.TypeFor[todoist.AttributionEntry](),
		reflect.TypeFor[todoist.Task](),
		reflect.TypeFor[todoist.QuickAddResponse](),
		reflect.TypeFor[todoist.TasksCompletedResponse](),
		reflect.TypeFor[todoist.ProjectAccessConfiguration](),
		reflect.TypeFor[todoist.ProjectAccess](),
		reflect.TypeFor[todoist.Project](),
		reflect.TypeFor[todoist.Collaborator](),
		reflect.TypeFor[todoist.ActionView](),
		reflect.TypeFor[todoist.RoleView](),
		reflect.TypeFor[todoist.ProjectPermissions](),
		reflect.TypeFor[todoist.EffectScope](),
		reflect.TypeFor[todoist.UserStatusEffect](),
		reflect.TypeFor[todoist.UserStatusEffects](),
		reflect.TypeFor[todoist.UserStatus](),
		reflect.TypeFor[todoist.ExposedCollaborator](),
		reflect.TypeFor[todoist.CollaboratorState](),
		reflect.TypeFor[todoist.ProjectJoinResponse](),
		reflect.TypeFor[todoist.ProjectImportCreateResult](),
		reflect.TypeFor[todoist.DiscardedField](),
		reflect.TypeFor[todoist.CalendarSettings](),
		reflect.TypeFor[todoist.ImportedProjectViewOptionsDefault](),
		reflect.TypeFor[todoist.ProjectImportResult](),
		reflect.TypeFor[todoist.Section](),
		reflect.TypeFor[todoist.SectionCompletedInfo](),
		reflect.TypeFor[todoist.SectionArchivedResponse](),
		reflect.TypeFor[todoist.Label](),
		reflect.TypeFor[todoist.CommentAttachment](),
		reflect.TypeFor[todoist.Comment](),
		reflect.TypeFor[todoist.Folder](),
		reflect.TypeFor[todoist.Reminder](),
		reflect.TypeFor[todoist.LocationReminder](),
		reflect.TypeFor[todoist.UploadResult](),
		reflect.TypeFor[todoist.CaptureUsage](),
		reflect.TypeFor[todoist.GettingStartedGuideProject](),
		reflect.TypeFor[todoist.TimezoneInfo](),
		reflect.TypeFor[todoist.UrgentReminderDevice](),
		reflect.TypeFor[todoist.User](),
		reflect.TypeFor[todoist.ProjectCompletedItem](),
		reflect.TypeFor[todoist.DailyCompletionItem](),
		reflect.TypeFor[todoist.WeeklyCompletionItem](),
		reflect.TypeFor[todoist.StreakInfo](),
		reflect.TypeFor[todoist.GoalsSettings](),
		reflect.TypeFor[todoist.GraphPoint](),
		reflect.TypeFor[todoist.KarmaUpdateReasonEntry](),
		reflect.TypeFor[todoist.ProductivityStatsResponse](),
		reflect.TypeFor[todoist.MigratePersonalTokenResponse](),
		reflect.TypeFor[todoist.ActivityEvent](),
		reflect.TypeFor[todoist.Backup](),
		reflect.TypeFor[todoist.IDMapping](),
		reflect.TypeFor[todoist.EmailResponse](),
		reflect.TypeFor[todoist.StatusOKResponse](),
		reflect.TypeFor[todoist.DefaultCollaborators](),
		reflect.TypeFor[todoist.WorkspacePlanLimitSettings](),
		reflect.TypeFor[todoist.WorkspaceLimits](),
		reflect.TypeFor[todoist.PublicWorkspaceProperties](),
		reflect.TypeFor[todoist.Workspace](),
		reflect.TypeFor[todoist.WorkspaceInvitation](),
		reflect.TypeFor[todoist.WorkspaceUser](),
		reflect.TypeFor[todoist.WorkspaceMember](),
		reflect.TypeFor[todoist.WorkspaceUsersResponse](),
		reflect.TypeFor[todoist.TrialGrant](),
		reflect.TypeFor[todoist.FormattedPrice](),
		reflect.TypeFor[todoist.FormattedPriceListing](),
		reflect.TypeFor[todoist.PlanPrice](),
		reflect.TypeFor[todoist.WorkspacePlanDetails](),
		reflect.TypeFor[todoist.WorkspaceProjectListItem](),
		reflect.TypeFor[todoist.WorkspaceProjectsResponse](),
		reflect.TypeFor[todoist.WorkspaceInviteUsersResponse](),
		reflect.TypeFor[todoist.BillingPortalURLResponse](),
		reflect.TypeFor[todoist.SubscriptionInfo](),
		reflect.TypeFor[todoist.UsageHistoryEntry](),
		reflect.TypeFor[todoist.UsageBillingHistoryResponse](),
		reflect.TypeFor[todoist.CreditStateResponse](),
		reflect.TypeFor[todoist.TopUpResponse](),
		reflect.TypeFor[todoist.UsageGroupSummary](),
		reflect.TypeFor[todoist.UsageSummaryResponse](),
		reflect.TypeFor[todoist.Filter](),
		reflect.TypeFor[todoist.SyncResponse](),
		reflect.TypeFor[todoist.WebhookInitiator](),
		reflect.TypeFor[todoist.WebhookEvent](),
		reflect.TypeFor[todoist.ContentfulSEO](),
		reflect.TypeFor[todoist.ContentfulLink](),
		reflect.TypeFor[todoist.TemplatePerson](),
		reflect.TypeFor[todoist.Template](),
		reflect.TypeFor[todoist.TemplateCategory](),
		reflect.TypeFor[todoist.TemplateCategoriesResponse](),
		reflect.TypeFor[todoist.FileURLResponse](),
		reflect.TypeFor[todoist.GenerateDescriptionResponse](),
		reflect.TypeFor[todoist.PropertyAttributes](),
		reflect.TypeFor[todoist.PropertySettings](),
		reflect.TypeFor[todoist.UserViewOptions](),
		reflect.TypeFor[todoist.TemplateProjectViewOptionsDefaultsSnapshot](),
		reflect.TypeFor[todoist.TemplatePreviewResponse](),
		reflect.TypeFor[todoist.TemplateProjectRef](),
		reflect.TypeFor[todoist.TemplateUseResponse](),
	}
}

// TestResponseTypesAcceptAllNullFields proves that every public API response
// struct decodes cleanly when all of its JSON fields arrive as null, and when
// the entire object itself is null.
func TestResponseTypesAcceptAllNullFields(t *testing.T) {
	t.Parallel()

	for _, rt := range allPublicResourceTypes() {
		// Top-level null must be accepted without error.
		dstNull := reflect.New(rt).Interface()
		if err := json.Unmarshal([]byte("null"), dstNull); err != nil {
			t.Errorf("%s rejected top-level null: %v", rt.Name(), err)
		}

		// Object with every field set to null must decode cleanly.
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

// TestRoundTripPreservesUnknownFields proves that every public resource struct
// read from JSON and marshaled back preserves unrecognized fields without loss.
func TestRoundTripPreservesUnknownFields(t *testing.T) {
	t.Parallel()

	const unknownKey = "future_unknown_field"
	const unknownVal = `{"nested":42,"flag":true}`

	for _, rt := range allPublicResourceTypes() {
		input := []byte(`{"` + unknownKey + `":` + unknownVal + `}`)
		ptr := reflect.New(rt)
		if err := json.Unmarshal(input, ptr.Interface()); err != nil {
			t.Errorf("%s Unmarshal unknown field failed: %v", rt.Name(), err)
			continue
		}
		out, err := json.Marshal(ptr.Elem().Interface())
		if err != nil {
			t.Errorf("%s Marshal round-trip failed: %v", rt.Name(), err)
			continue
		}
		var decoded map[string]json.RawMessage
		if err := json.Unmarshal(out, &decoded); err != nil {
			t.Errorf("%s round-trip output not JSON object: %v", rt.Name(), err)
			continue
		}
		raw, ok := decoded[unknownKey]
		if !ok {
			t.Errorf("%s lost %q on round-trip (got %s)", rt.Name(), unknownKey, string(out))
			continue
		}
		if string(raw) != unknownVal {
			t.Errorf("%s altered %q on round-trip: got %s, want %s", rt.Name(), unknownKey, string(raw), unknownVal)
		}
	}
}

// TestSecretFieldsReflection walks every public struct type and fails when any
// field with a secret-like name is not typed as [todoist.Secret], except for
// the short justified allowlist of public identifiers and boolean flags.
func TestSecretFieldsReflection(t *testing.T) {
	t.Parallel()

	// allowNonSecret maps "TypeName.FieldName" to the reason it is not a secret.
	allowNonSecret := map[string]string{
		"Task.OrderKey":                            "fractional indexing sort key, not a credential",
		"QuickAddResponse.OrderKey":                "fractional indexing sort key, not a credential",
		"Project.OrderKey":                         "fractional indexing sort key, not a credential",
		"Project.DefaultOrderKey":                  "fractional indexing sort key, not a credential",
		"Project.PublicKey":                        "public project sharing key, not a secret",
		"ProjectCreate.OrderKey":                   "fractional indexing sort key, not a credential",
		"ProjectCreate.DefaultOrderKey":            "fractional indexing sort key, not a credential",
		"ProjectUpdate.OrderKey":                   "fractional indexing sort key, not a credential",
		"ProjectUpdate.DefaultOrderKey":            "fractional indexing sort key, not a credential",
		"Section.OrderKey":                         "fractional indexing sort key, not a credential",
		"SectionCreate.OrderKey":                   "fractional indexing sort key, not a credential",
		"SectionUpdate.OrderKey":                   "fractional indexing sort key, not a credential",
		"Label.OrderKey":                           "fractional indexing sort key, not a credential",
		"LabelCreate.OrderKey":                     "fractional indexing sort key, not a credential",
		"LabelUpdate.OrderKey":                     "fractional indexing sort key, not a credential",
		"Folder.DefaultOrderKey":                   "fractional indexing sort key, not a credential",
		"FolderCreate.DefaultOrderKey":             "fractional indexing sort key, not a credential",
		"FolderUpdate.DefaultOrderKey":             "fractional indexing sort key, not a credential",
		"WorkspaceProjectListItem.DefaultOrderKey": "fractional indexing sort key, not a credential",
		"Filter.OrderKey":                          "fractional indexing sort key, not a credential",
		"TaskGetOptions.PublicKey":                 "public sharing key, not a secret",
		"TaskCompletedOptions.PublicKey":           "public sharing key, not a secret",
		"CollaboratorListOptions.PublicKey":        "public sharing key, not a secret",
		"SectionListOptions.PublicKey":             "public sharing key, not a secret",
		"SectionGetOptions.PublicKey":              "public sharing key, not a secret",
		"CommentListOptions.PublicKey":             "public sharing key, not a secret",
		"User.HasPassword":                         "boolean status flag, not a password",
		"User.MFAEnabled":                          "boolean status flag, not an MFA token",
		"Token.TokenType":                          "public OAuth token type label (Bearer)",
		"MigratePersonalTokenResponse.TokenType":   "public OAuth token type label (Bearer)",
		"RevokeTokenRequest.TokenTypeHint":         "public RFC 7009 hint (access_token or refresh_token)",
		"SyncRequest.SyncToken":                    "opaque incremental sync cursor, not a credential",
		"SyncResponse.SyncToken":                   "opaque incremental sync cursor, not a credential",
		"ExchangeCodeParams.TokenURL":              "public OAuth endpoint URL, not a credential",
		"RefreshTokenConfig.TokenURL":              "public OAuth endpoint URL, not a credential",
		"ExchangeCodeParams.AuthMethod":            "public OAuth client auth method enum, not a credential",
		"RefreshTokenConfig.AuthMethod":            "public OAuth client auth method enum, not a credential",
		"RefreshTokenConfig.InitialToken":          "todoist.Token struct whose AccessToken and RefreshToken fields are Secret",
		"RefreshTokenConfig.OnTokenRefresh":        "callback function receiving todoist.Token whose fields are Secret",
		"AuthorizeParams.AuthorizeURL":             "public OAuth browser endpoint URL, not a credential",
	}

	allTypes := append(allPublicResourceTypes(),
		reflect.TypeFor[todoist.Token](),
		reflect.TypeFor[todoist.PKCE](),
		reflect.TypeFor[todoist.AuthorizeParams](),
		reflect.TypeFor[todoist.ExchangeCodeParams](),
		reflect.TypeFor[todoist.RefreshTokenConfig](),
		reflect.TypeFor[todoist.RevokeTokenRequest](),
		reflect.TypeFor[todoist.RevokeAccessTokenParams](),
		reflect.TypeFor[todoist.MigratePersonalTokenRequest](),
		reflect.TypeFor[todoist.BackupListOptions](),
		reflect.TypeFor[todoist.TaskGetOptions](),
		reflect.TypeFor[todoist.TaskCompletedOptions](),
		reflect.TypeFor[todoist.ProjectCreate](),
		reflect.TypeFor[todoist.ProjectUpdate](),
		reflect.TypeFor[todoist.CollaboratorListOptions](),
		reflect.TypeFor[todoist.SectionListOptions](),
		reflect.TypeFor[todoist.SectionGetOptions](),
		reflect.TypeFor[todoist.SectionCreate](),
		reflect.TypeFor[todoist.SectionUpdate](),
		reflect.TypeFor[todoist.LabelCreate](),
		reflect.TypeFor[todoist.LabelUpdate](),
		reflect.TypeFor[todoist.CommentListOptions](),
		reflect.TypeFor[todoist.FolderCreate](),
		reflect.TypeFor[todoist.FolderUpdate](),
		reflect.TypeFor[todoist.SyncRequest](),
	)

	secretType := reflect.TypeFor[todoist.Secret]()
	secretWords := []string{"secret", "token", "password", "passwd", "key", "auth", "credential", "mfa", "verifier"}

	for _, rt := range allTypes {
		for i := range rt.NumField() {
			f := rt.Field(i)
			if !f.IsExported() {
				continue
			}
			lower := strings.ToLower(f.Name)
			looksSecret := false
			for _, w := range secretWords {
				if strings.Contains(lower, w) {
					looksSecret = true
					break
				}
			}
			if !looksSecret {
				continue
			}
			if f.Type == secretType {
				continue
			}
			key := rt.Name() + "." + f.Name
			if _, allowed := allowNonSecret[key]; !allowed {
				t.Errorf("field %s (type %v) has a secret-like name and must be todoist.Secret", key, f.Type)
			}
		}
	}
}

// validateMediaAgainstType checks every media schema in rawContent against goType.
func validateMediaAgainstType(root map[string]any, rawContent any, goType reflect.Type, path string) []string {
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
		problems = append(problems, validateSchemaAgainstType(root, media["schema"], goType, path, 0)...)
	}
	return problems
}

// validateSchemaAgainstType recursively checks that every OpenAPI property in
// raw (including nested objects and array items) is represented by a typed Go
// struct field rather than json.RawMessage, map[string]any, or any.
func validateSchemaAgainstType(root map[string]any, raw any, goType reflect.Type, path string, depth int) []string {
	if depth > 8 {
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
				problems = append(problems, validateSchemaAgainstType(root, sub, goType, path, depth+1)...)
			}
		}
	}
	if items, ok := schema["items"]; ok {
		elemType := unwrapPointer(goType)
		if elemType != nil && (elemType.Kind() == reflect.Slice || elemType.Kind() == reflect.Array) && elemType != reflect.TypeFor[json.RawMessage]() {
			elemType = elemType.Elem()
		}
		problems = append(problems, validateSchemaAgainstType(root, items, elemType, path+"[]", depth+1)...)
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok || len(props) == 0 {
		return problems
	}
	rt := unwrapOptionalOrPointer(goType)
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
		problems = append(problems, validateSchemaAgainstType(root, propSchema, ft, path+"."+name, depth+1)...)
	}
	return problems
}

// isRawJSONType reports whether t is json.RawMessage, an interface/any, or a map.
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

// unwrapOptionalOrPointer unwraps pointers and todoist.Optional[T] wrappers.
func unwrapOptionalOrPointer(t reflect.Type) reflect.Type {
	t = unwrapPointer(t)
	if t != nil && t.Kind() == reflect.Struct && strings.HasPrefix(t.Name(), "Optional[") {
		if vf, ok := t.FieldByName("value"); ok {
			return unwrapPointer(vf.Type)
		}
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
