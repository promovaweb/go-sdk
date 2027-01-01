package clickup_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
	"github.com/promovaweb/go-sdk/connectors/clickup/clickuptest"
)

// TestAll211OperationsAgainstStrictFakeServer exercises every documented
// ClickUp v2 and v3 operation against clickuptest.Server, verifying success,
// query encoding, custom_task_ids validation, invalid path rejection, and
// server error handling.
func TestAll211OperationsAgainstStrictFakeServer(t *testing.T) {
	t.Parallel()

	srv := clickuptest.NewServer(t)
	client := srv.Client(t)
	ctx := context.Background()
	bTrue := true
	iOne := int64(1)
	fOne := 1.5
	_ = bTrue
	_ = iOne
	_ = fOne

	t.Run("Auth_ExchangeOAuthCode", func(t *testing.T) {
		_, resp, err := client.Auth.ExchangeOAuthCode(ctx, clickup.AuthExchangeOAuthCodeRequest{ClientID: "cid", ClientSecret: clickup.NewSecret("super_secret_client_123"), Code: "code123"})
		if err != nil {
			t.Fatalf("Auth.ExchangeOAuthCode unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Auth.ExchangeOAuthCode unexpected status: %+v", resp)
		}
	})
	t.Run("Auth_GetAuthorizedUser", func(t *testing.T) {
		_, resp, err := client.Auth.GetAuthorizedUser(ctx)
		if err != nil {
			t.Fatalf("Auth.GetAuthorizedUser unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Auth.GetAuthorizedUser unexpected status: %+v", resp)
		}
	})
	t.Run("Auth_GetOIDCUserInfo", func(t *testing.T) {
		_, resp, err := client.Auth.GetOIDCUserInfo(ctx)
		if err != nil {
			t.Fatalf("Auth.GetOIDCUserInfo unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Auth.GetOIDCUserInfo unexpected status: %+v", resp)
		}
	})
	t.Run("Auth_PostOIDCUserInfo", func(t *testing.T) {
		_, resp, err := client.Auth.PostOIDCUserInfo(ctx)
		if err != nil {
			t.Fatalf("Auth.PostOIDCUserInfo unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Auth.PostOIDCUserInfo unexpected status: %+v", resp)
		}
	})
	t.Run("Auth_GetOIDCJWKS", func(t *testing.T) {
		_, resp, err := client.Auth.GetOIDCJWKS(ctx)
		if err != nil {
			t.Fatalf("Auth.GetOIDCJWKS unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Auth.GetOIDCJWKS unexpected status: %+v", resp)
		}
	})
	t.Run("Workspaces_List", func(t *testing.T) {
		_, resp, err := client.Workspaces.List(ctx)
		if err != nil {
			t.Fatalf("Workspaces.List unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Workspaces.List unexpected status: %+v", resp)
		}
	})
	t.Run("Workspaces_Seats", func(t *testing.T) {
		_, resp, err := client.Workspaces.Seats(ctx, "id_1")
		if err != nil {
			t.Fatalf("Workspaces.Seats unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Workspaces.Seats unexpected status: %+v", resp)
		}
	})
	t.Run("Workspaces_Plan", func(t *testing.T) {
		_, resp, err := client.Workspaces.Plan(ctx, "id_1")
		if err != nil {
			t.Fatalf("Workspaces.Plan unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Workspaces.Plan unexpected status: %+v", resp)
		}
	})
	t.Run("Workspaces_SharedHierarchy", func(t *testing.T) {
		_, resp, err := client.Workspaces.SharedHierarchy(ctx, "id_1")
		if err != nil {
			t.Fatalf("Workspaces.SharedHierarchy unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Workspaces.SharedHierarchy unexpected status: %+v", resp)
		}
	})
	t.Run("Workspaces_CustomRoles", func(t *testing.T) {
		_, resp, err := client.Workspaces.CustomRoles(ctx, "id_1", &clickup.WorkspacesCustomRolesOptions{IncludeMembers: &bTrue})
		if err != nil {
			t.Fatalf("Workspaces.CustomRoles unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Workspaces.CustomRoles unexpected status: %+v", resp)
		}
		if _, _, err := client.Workspaces.CustomRoles(ctx, "id_1", nil); err != nil {
			t.Fatalf("Workspaces.CustomRoles(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Workspaces_CustomTaskTypes", func(t *testing.T) {
		_, resp, err := client.Workspaces.CustomTaskTypes(ctx, "id_1")
		if err != nil {
			t.Fatalf("Workspaces.CustomTaskTypes unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Workspaces.CustomTaskTypes unexpected status: %+v", resp)
		}
	})
	t.Run("Spaces_List", func(t *testing.T) {
		_, resp, err := client.Spaces.List(ctx, "id_1", &clickup.SpacesListOptions{Archived: &bTrue})
		if err != nil {
			t.Fatalf("Spaces.List unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Spaces.List unexpected status: %+v", resp)
		}
		if _, _, err := client.Spaces.List(ctx, "id_1", nil); err != nil {
			t.Fatalf("Spaces.List(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Spaces_Create", func(t *testing.T) {
		_, resp, err := client.Spaces.Create(ctx, "id_1", clickup.SpaceWriteRequest{})
		if err != nil {
			t.Fatalf("Spaces.Create unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Spaces.Create unexpected status: %+v", resp)
		}
	})
	t.Run("Spaces_Get", func(t *testing.T) {
		_, resp, err := client.Spaces.Get(ctx, "id_1")
		if err != nil {
			t.Fatalf("Spaces.Get unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Spaces.Get unexpected status: %+v", resp)
		}
	})
	t.Run("Spaces_Update", func(t *testing.T) {
		_, resp, err := client.Spaces.Update(ctx, "id_1", clickup.SpaceWriteRequest{})
		if err != nil {
			t.Fatalf("Spaces.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Spaces.Update unexpected status: %+v", resp)
		}
	})
	t.Run("Spaces_Delete", func(t *testing.T) {
		resp, err := client.Spaces.Delete(ctx, "id_1")
		if err != nil {
			t.Fatalf("Spaces.Delete unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Spaces.Delete unexpected status: %+v", resp)
		}
	})
	t.Run("Folders_List", func(t *testing.T) {
		_, resp, err := client.Folders.List(ctx, "id_1", &clickup.FoldersListOptions{Archived: &bTrue})
		if err != nil {
			t.Fatalf("Folders.List unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Folders.List unexpected status: %+v", resp)
		}
		if _, _, err := client.Folders.List(ctx, "id_1", nil); err != nil {
			t.Fatalf("Folders.List(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Folders_Create", func(t *testing.T) {
		_, resp, err := client.Folders.Create(ctx, "id_1", clickup.FoldersCreateRequest{})
		if err != nil {
			t.Fatalf("Folders.Create unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Folders.Create unexpected status: %+v", resp)
		}
	})
	t.Run("Folders_Get", func(t *testing.T) {
		_, resp, err := client.Folders.Get(ctx, "id_1", &clickup.FoldersGetOptions{IncludeSubfolders: &bTrue})
		if err != nil {
			t.Fatalf("Folders.Get unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Folders.Get unexpected status: %+v", resp)
		}
		if _, _, err := client.Folders.Get(ctx, "id_1", nil); err != nil {
			t.Fatalf("Folders.Get(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Folders_Update", func(t *testing.T) {
		_, resp, err := client.Folders.Update(ctx, "id_1", clickup.FoldersUpdateRequest{})
		if err != nil {
			t.Fatalf("Folders.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Folders.Update unexpected status: %+v", resp)
		}
	})
	t.Run("Folders_Delete", func(t *testing.T) {
		resp, err := client.Folders.Delete(ctx, "id_1")
		if err != nil {
			t.Fatalf("Folders.Delete unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Folders.Delete unexpected status: %+v", resp)
		}
	})
	t.Run("Folders_Move", func(t *testing.T) {
		_, resp, err := client.Folders.Move(ctx, "id_1", clickup.FoldersMoveRequest{})
		if err != nil {
			t.Fatalf("Folders.Move unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Folders.Move unexpected status: %+v", resp)
		}
	})
	t.Run("Folders_CreateFromTemplate", func(t *testing.T) {
		_, resp, err := client.Folders.CreateFromTemplate(ctx, "id_1", "id_2", clickup.FoldersCreateFromTemplateRequest{})
		if err != nil {
			t.Fatalf("Folders.CreateFromTemplate unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Folders.CreateFromTemplate unexpected status: %+v", resp)
		}
	})
	t.Run("Lists_List", func(t *testing.T) {
		_, resp, err := client.Lists.List(ctx, "id_1", &clickup.ListsListOptions{Archived: &bTrue})
		if err != nil {
			t.Fatalf("Lists.List unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Lists.List unexpected status: %+v", resp)
		}
		if _, _, err := client.Lists.List(ctx, "id_1", nil); err != nil {
			t.Fatalf("Lists.List(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Lists_Create", func(t *testing.T) {
		_, resp, err := client.Lists.Create(ctx, "id_1", clickup.ListsCreateRequest{})
		if err != nil {
			t.Fatalf("Lists.Create unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Lists.Create unexpected status: %+v", resp)
		}
	})
	t.Run("Lists_ListFolderless", func(t *testing.T) {
		_, resp, err := client.Lists.ListFolderless(ctx, "id_1", &clickup.ListsListFolderlessOptions{Archived: &bTrue})
		if err != nil {
			t.Fatalf("Lists.ListFolderless unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Lists.ListFolderless unexpected status: %+v", resp)
		}
		if _, _, err := client.Lists.ListFolderless(ctx, "id_1", nil); err != nil {
			t.Fatalf("Lists.ListFolderless(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Lists_CreateFolderless", func(t *testing.T) {
		_, resp, err := client.Lists.CreateFolderless(ctx, "id_1", clickup.ListsCreateRequest{})
		if err != nil {
			t.Fatalf("Lists.CreateFolderless unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Lists.CreateFolderless unexpected status: %+v", resp)
		}
	})
	t.Run("Lists_Get", func(t *testing.T) {
		_, resp, err := client.Lists.Get(ctx, "id_1")
		if err != nil {
			t.Fatalf("Lists.Get unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Lists.Get unexpected status: %+v", resp)
		}
	})
	t.Run("Lists_Update", func(t *testing.T) {
		_, resp, err := client.Lists.Update(ctx, "id_1", clickup.ListsUpdateRequest{})
		if err != nil {
			t.Fatalf("Lists.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Lists.Update unexpected status: %+v", resp)
		}
	})
	t.Run("Lists_Delete", func(t *testing.T) {
		resp, err := client.Lists.Delete(ctx, "id_1")
		if err != nil {
			t.Fatalf("Lists.Delete unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Lists.Delete unexpected status: %+v", resp)
		}
	})
	t.Run("Lists_AddTask", func(t *testing.T) {
		resp, err := client.Lists.AddTask(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("Lists.AddTask unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Lists.AddTask unexpected status: %+v", resp)
		}
	})
	t.Run("Lists_RemoveTask", func(t *testing.T) {
		resp, err := client.Lists.RemoveTask(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("Lists.RemoveTask unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Lists.RemoveTask unexpected status: %+v", resp)
		}
	})
	t.Run("Lists_CreateFromFolderTemplate", func(t *testing.T) {
		_, resp, err := client.Lists.CreateFromFolderTemplate(ctx, "id_1", "id_2", clickup.ListsCreateFromFolderTemplateRequest{})
		if err != nil {
			t.Fatalf("Lists.CreateFromFolderTemplate unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Lists.CreateFromFolderTemplate unexpected status: %+v", resp)
		}
	})
	t.Run("Lists_CreateFromSpaceTemplate", func(t *testing.T) {
		_, resp, err := client.Lists.CreateFromSpaceTemplate(ctx, "id_1", "id_2", clickup.ListsCreateFromSpaceTemplateRequest{})
		if err != nil {
			t.Fatalf("Lists.CreateFromSpaceTemplate unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Lists.CreateFromSpaceTemplate unexpected status: %+v", resp)
		}
	})
	t.Run("Lists_Members", func(t *testing.T) {
		_, resp, err := client.Lists.Members(ctx, "id_1")
		if err != nil {
			t.Fatalf("Lists.Members unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Lists.Members unexpected status: %+v", resp)
		}
	})
	t.Run("Tasks_List", func(t *testing.T) {
		_, resp, err := client.Tasks.List(ctx, "id_1", &clickup.TasksListOptions{Archived: &bTrue, IncludeMarkdownDescription: &bTrue, Page: &iOne, OrderBy: "val", Reverse: &bTrue, Subtasks: &bTrue, Statuses: []string{"a"}, IncludeClosed: &bTrue, IncludeTIML: &bTrue, Assignees: []string{"a"}, Watchers: []string{"a"}, Tags: []string{"a"}, DueDateGt: &iOne, DueDateLt: &iOne, DateCreatedGt: &iOne, DateCreatedLt: &iOne, DateUpdatedGt: &iOne, DateUpdatedLt: &iOne, DateDoneGt: &iOne, DateDoneLt: &iOne, CustomFields: []clickup.CustomFieldFilter{{FieldID: "f1", Operator: "=", Value: "v1"}}, CustomField: []string{"a"}, CustomItems: []string{"a"}})
		if err != nil {
			t.Fatalf("Tasks.List unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.List unexpected status: %+v", resp)
		}
		if _, _, err := client.Tasks.List(ctx, "id_1", nil); err != nil {
			t.Fatalf("Tasks.List(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Tasks.List(ctx, "id_1", &clickup.TasksListOptions{CustomFields: []clickup.CustomFieldFilter{{FieldID: "f1", Operator: "=", Value: func() {}}}}); err == nil {
			t.Fatalf("Tasks.List expected custom_fields encode error, got nil")
		}
	})
	t.Run("Tasks_Create", func(t *testing.T) {
		_, resp, err := client.Tasks.Create(ctx, "id_1", clickup.TasksCreateRequest{})
		if err != nil {
			t.Fatalf("Tasks.Create unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.Create unexpected status: %+v", resp)
		}
	})
	t.Run("Tasks_Get", func(t *testing.T) {
		_, resp, err := client.Tasks.Get(ctx, "id_1", &clickup.TasksGetOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}, IncludeSubtasks: &bTrue, IncludeMarkdownDescription: &bTrue, CustomFields: []clickup.CustomFieldFilter{{FieldID: "f1", Operator: "=", Value: "v1"}}})
		if err != nil {
			t.Fatalf("Tasks.Get unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.Get unexpected status: %+v", resp)
		}
		if _, _, err := client.Tasks.Get(ctx, "id_1", nil); err != nil {
			t.Fatalf("Tasks.Get(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Tasks.Get(ctx, "id_1", &clickup.TasksGetOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Tasks.Get expected ErrTeamIDRequired, got %v", err)
		}
		if _, _, err := client.Tasks.Get(ctx, "id_1", &clickup.TasksGetOptions{CustomFields: []clickup.CustomFieldFilter{{FieldID: "f1", Operator: "=", Value: func() {}}}}); err == nil {
			t.Fatalf("Tasks.Get expected custom_fields encode error, got nil")
		}
	})
	t.Run("Tasks_Update", func(t *testing.T) {
		_, resp, err := client.Tasks.Update(ctx, "id_1", clickup.TasksUpdateRequest{}, &clickup.TasksUpdateOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("Tasks.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.Update unexpected status: %+v", resp)
		}
		if _, _, err := client.Tasks.Update(ctx, "id_1", clickup.TasksUpdateRequest{}, nil); err != nil {
			t.Fatalf("Tasks.Update(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Tasks.Update(ctx, "id_1", clickup.TasksUpdateRequest{}, &clickup.TasksUpdateOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Tasks.Update expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Tasks_Delete", func(t *testing.T) {
		resp, err := client.Tasks.Delete(ctx, "id_1", &clickup.TasksDeleteOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("Tasks.Delete unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.Delete unexpected status: %+v", resp)
		}
		if _, err := client.Tasks.Delete(ctx, "id_1", nil); err != nil {
			t.Fatalf("Tasks.Delete(nil opts) unexpected error: %v", err)
		}
		if _, err := client.Tasks.Delete(ctx, "id_1", &clickup.TasksDeleteOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Tasks.Delete expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Tasks_ListFiltered", func(t *testing.T) {
		_, resp, err := client.Tasks.ListFiltered(ctx, "id_1", &clickup.TasksListFilteredOptions{Page: &iOne, OrderBy: "val", Reverse: &bTrue, Subtasks: &bTrue, SpaceIDs: []string{"a"}, ProjectIDs: []string{"a"}, ListIDs: []string{"a"}, Statuses: []string{"a"}, IncludeClosed: &bTrue, Assignees: []string{"a"}, Tags: []string{"a"}, DueDateGt: &iOne, DueDateLt: &iOne, DateCreatedGt: &iOne, DateCreatedLt: &iOne, DateUpdatedGt: &iOne, DateUpdatedLt: &iOne, DateDoneGt: &iOne, DateDoneLt: &iOne, CustomFields: []clickup.CustomFieldFilter{{FieldID: "f1", Operator: "=", Value: "v1"}}, Parent: "val", IncludeMarkdownDescription: &bTrue, CustomItems: []string{"a"}})
		if err != nil {
			t.Fatalf("Tasks.ListFiltered unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.ListFiltered unexpected status: %+v", resp)
		}
		if _, _, err := client.Tasks.ListFiltered(ctx, "id_1", nil); err != nil {
			t.Fatalf("Tasks.ListFiltered(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Tasks.ListFiltered(ctx, "id_1", &clickup.TasksListFilteredOptions{CustomFields: []clickup.CustomFieldFilter{{FieldID: "f1", Operator: "=", Value: func() {}}}}); err == nil {
			t.Fatalf("Tasks.ListFiltered expected custom_fields encode error, got nil")
		}
	})
	t.Run("Tasks_Merge", func(t *testing.T) {
		_, resp, err := client.Tasks.Merge(ctx, "id_1", clickup.TasksMergeRequest{})
		if err != nil {
			t.Fatalf("Tasks.Merge unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.Merge unexpected status: %+v", resp)
		}
	})
	t.Run("Tasks_TimeInStatus", func(t *testing.T) {
		_, resp, err := client.Tasks.TimeInStatus(ctx, "id_1", &clickup.TasksTimeInStatusOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("Tasks.TimeInStatus unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.TimeInStatus unexpected status: %+v", resp)
		}
		if _, _, err := client.Tasks.TimeInStatus(ctx, "id_1", nil); err != nil {
			t.Fatalf("Tasks.TimeInStatus(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Tasks.TimeInStatus(ctx, "id_1", &clickup.TasksTimeInStatusOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Tasks.TimeInStatus expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Tasks_BulkTimeInStatus", func(t *testing.T) {
		_, resp, err := client.Tasks.BulkTimeInStatus(ctx, &clickup.TasksBulkTimeInStatusOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}, TaskIDs: "val"})
		if err != nil {
			t.Fatalf("Tasks.BulkTimeInStatus unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.BulkTimeInStatus unexpected status: %+v", resp)
		}
		if _, _, err := client.Tasks.BulkTimeInStatus(ctx, nil); err != nil {
			t.Fatalf("Tasks.BulkTimeInStatus(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Tasks.BulkTimeInStatus(ctx, &clickup.TasksBulkTimeInStatusOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Tasks.BulkTimeInStatus expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Tasks_CreateFromTemplate", func(t *testing.T) {
		_, resp, err := client.Tasks.CreateFromTemplate(ctx, "id_1", "id_2", clickup.FoldersUpdateRequest{})
		if err != nil {
			t.Fatalf("Tasks.CreateFromTemplate unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.CreateFromTemplate unexpected status: %+v", resp)
		}
	})
	t.Run("Tasks_Members", func(t *testing.T) {
		_, resp, err := client.Tasks.Members(ctx, "id_1")
		if err != nil {
			t.Fatalf("Tasks.Members unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.Members unexpected status: %+v", resp)
		}
	})
	t.Run("Tasks_AddDependency", func(t *testing.T) {
		resp, err := client.Tasks.AddDependency(ctx, "id_1", clickup.TasksAddDependencyRequest{}, &clickup.TasksAddDependencyOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("Tasks.AddDependency unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.AddDependency unexpected status: %+v", resp)
		}
		if _, err := client.Tasks.AddDependency(ctx, "id_1", clickup.TasksAddDependencyRequest{}, nil); err != nil {
			t.Fatalf("Tasks.AddDependency(nil opts) unexpected error: %v", err)
		}
		if _, err := client.Tasks.AddDependency(ctx, "id_1", clickup.TasksAddDependencyRequest{}, &clickup.TasksAddDependencyOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Tasks.AddDependency expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Tasks_DeleteDependency", func(t *testing.T) {
		resp, err := client.Tasks.DeleteDependency(ctx, "id_1", &clickup.TasksDeleteDependencyOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}, DependsOn: "val", DependencyOf: "val"})
		if err != nil {
			t.Fatalf("Tasks.DeleteDependency unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.DeleteDependency unexpected status: %+v", resp)
		}
		if _, err := client.Tasks.DeleteDependency(ctx, "id_1", nil); err != nil {
			t.Fatalf("Tasks.DeleteDependency(nil opts) unexpected error: %v", err)
		}
		if _, err := client.Tasks.DeleteDependency(ctx, "id_1", &clickup.TasksDeleteDependencyOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Tasks.DeleteDependency expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Tasks_AddLink", func(t *testing.T) {
		_, resp, err := client.Tasks.AddLink(ctx, "id_1", "id_2", &clickup.TasksAddLinkOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("Tasks.AddLink unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.AddLink unexpected status: %+v", resp)
		}
		if _, _, err := client.Tasks.AddLink(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Tasks.AddLink(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Tasks.AddLink(ctx, "id_1", "id_2", &clickup.TasksAddLinkOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Tasks.AddLink expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Tasks_DeleteLink", func(t *testing.T) {
		_, resp, err := client.Tasks.DeleteLink(ctx, "id_1", "id_2", &clickup.TasksDeleteLinkOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("Tasks.DeleteLink unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.DeleteLink unexpected status: %+v", resp)
		}
		if _, _, err := client.Tasks.DeleteLink(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Tasks.DeleteLink(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Tasks.DeleteLink(ctx, "id_1", "id_2", &clickup.TasksDeleteLinkOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Tasks.DeleteLink expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Tasks_Move", func(t *testing.T) {
		_, resp, err := client.Tasks.Move(ctx, "id_1", "id_2", "id_3", clickup.TasksMoveRequest{})
		if err != nil {
			t.Fatalf("Tasks.Move unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.Move unexpected status: %+v", resp)
		}
	})
	t.Run("Tasks_Lists", func(t *testing.T) {
		_, resp, err := client.Tasks.Lists(ctx, "id_1", "id_2", &clickup.TasksListsOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("Tasks.Lists unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.Lists unexpected status: %+v", resp)
		}
		if _, _, err := client.Tasks.Lists(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Tasks.Lists(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Tasks_Tags", func(t *testing.T) {
		_, resp, err := client.Tasks.Tags(ctx, "id_1", "id_2", &clickup.TasksTagsOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("Tasks.Tags unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.Tags unexpected status: %+v", resp)
		}
		if _, _, err := client.Tasks.Tags(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Tasks.Tags(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Tasks_GroupWatchers", func(t *testing.T) {
		_, resp, err := client.Tasks.GroupWatchers(ctx, "id_1", "id_2", &clickup.TasksGroupWatchersOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("Tasks.GroupWatchers unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.GroupWatchers unexpected status: %+v", resp)
		}
		if _, _, err := client.Tasks.GroupWatchers(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Tasks.GroupWatchers(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Tasks_PointEstimates", func(t *testing.T) {
		_, resp, err := client.Tasks.PointEstimates(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("Tasks.PointEstimates unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.PointEstimates unexpected status: %+v", resp)
		}
	})
	t.Run("Tasks_TimeEstimatesByUser", func(t *testing.T) {
		_, resp, err := client.Tasks.TimeEstimatesByUser(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("Tasks.TimeEstimatesByUser unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.TimeEstimatesByUser unexpected status: %+v", resp)
		}
	})
	t.Run("Tasks_ReplaceTimeEstimatesByUser", func(t *testing.T) {
		_, resp, err := client.Tasks.ReplaceTimeEstimatesByUser(ctx, "id_1", "id_2", []clickup.TasksReplaceTimeEstimatesByUserRequestItem{{}})
		if err != nil {
			t.Fatalf("Tasks.ReplaceTimeEstimatesByUser unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.ReplaceTimeEstimatesByUser unexpected status: %+v", resp)
		}
	})
	t.Run("Tasks_UpdateTimeEstimatesByUser", func(t *testing.T) {
		_, resp, err := client.Tasks.UpdateTimeEstimatesByUser(ctx, "id_1", "id_2", []clickup.TasksReplaceTimeEstimatesByUserRequestItem{{}})
		if err != nil {
			t.Fatalf("Tasks.UpdateTimeEstimatesByUser unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tasks.UpdateTimeEstimatesByUser unexpected status: %+v", resp)
		}
	})
	t.Run("Checklists_Create", func(t *testing.T) {
		_, resp, err := client.Checklists.Create(ctx, "id_1", clickup.FoldersUpdateRequest{}, &clickup.ChecklistsCreateOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("Checklists.Create unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Checklists.Create unexpected status: %+v", resp)
		}
		if _, _, err := client.Checklists.Create(ctx, "id_1", clickup.FoldersUpdateRequest{}, nil); err != nil {
			t.Fatalf("Checklists.Create(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Checklists.Create(ctx, "id_1", clickup.FoldersUpdateRequest{}, &clickup.ChecklistsCreateOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Checklists.Create expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Checklists_Update", func(t *testing.T) {
		_, resp, err := client.Checklists.Update(ctx, "id_1", clickup.ChecklistsUpdateRequest{})
		if err != nil {
			t.Fatalf("Checklists.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Checklists.Update unexpected status: %+v", resp)
		}
	})
	t.Run("Checklists_Delete", func(t *testing.T) {
		resp, err := client.Checklists.Delete(ctx, "id_1")
		if err != nil {
			t.Fatalf("Checklists.Delete unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Checklists.Delete unexpected status: %+v", resp)
		}
	})
	t.Run("Checklists_CreateItem", func(t *testing.T) {
		_, resp, err := client.Checklists.CreateItem(ctx, "id_1", clickup.ChecklistsCreateItemRequest{})
		if err != nil {
			t.Fatalf("Checklists.CreateItem unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Checklists.CreateItem unexpected status: %+v", resp)
		}
	})
	t.Run("Checklists_UpdateItem", func(t *testing.T) {
		_, resp, err := client.Checklists.UpdateItem(ctx, "id_1", "id_2", clickup.ChecklistsUpdateItemRequest{})
		if err != nil {
			t.Fatalf("Checklists.UpdateItem unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Checklists.UpdateItem unexpected status: %+v", resp)
		}
	})
	t.Run("Checklists_DeleteItem", func(t *testing.T) {
		resp, err := client.Checklists.DeleteItem(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("Checklists.DeleteItem unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Checklists.DeleteItem unexpected status: %+v", resp)
		}
	})
	t.Run("Tags_ListSpaceTags", func(t *testing.T) {
		_, resp, err := client.Tags.ListSpaceTags(ctx, "id_1")
		if err != nil {
			t.Fatalf("Tags.ListSpaceTags unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tags.ListSpaceTags unexpected status: %+v", resp)
		}
	})
	t.Run("Tags_CreateSpaceTag", func(t *testing.T) {
		resp, err := client.Tags.CreateSpaceTag(ctx, "id_1", clickup.TagsCreateSpaceTagRequest{})
		if err != nil {
			t.Fatalf("Tags.CreateSpaceTag unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tags.CreateSpaceTag unexpected status: %+v", resp)
		}
	})
	t.Run("Tags_UpdateSpaceTag", func(t *testing.T) {
		_, resp, err := client.Tags.UpdateSpaceTag(ctx, "id_1", "id_2", clickup.TagsUpdateSpaceTagRequest{})
		if err != nil {
			t.Fatalf("Tags.UpdateSpaceTag unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tags.UpdateSpaceTag unexpected status: %+v", resp)
		}
	})
	t.Run("Tags_DeleteSpaceTag", func(t *testing.T) {
		resp, err := client.Tags.DeleteSpaceTag(ctx, "id_1", "id_2", clickup.TagsDeleteSpaceTagRequest{})
		if err != nil {
			t.Fatalf("Tags.DeleteSpaceTag unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tags.DeleteSpaceTag unexpected status: %+v", resp)
		}
	})
	t.Run("Tags_AddToTask", func(t *testing.T) {
		resp, err := client.Tags.AddToTask(ctx, "id_1", "id_2", &clickup.TagsAddToTaskOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("Tags.AddToTask unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tags.AddToTask unexpected status: %+v", resp)
		}
		if _, err := client.Tags.AddToTask(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Tags.AddToTask(nil opts) unexpected error: %v", err)
		}
		if _, err := client.Tags.AddToTask(ctx, "id_1", "id_2", &clickup.TagsAddToTaskOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Tags.AddToTask expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Tags_RemoveFromTask", func(t *testing.T) {
		resp, err := client.Tags.RemoveFromTask(ctx, "id_1", "id_2", &clickup.TagsRemoveFromTaskOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("Tags.RemoveFromTask unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Tags.RemoveFromTask unexpected status: %+v", resp)
		}
		if _, err := client.Tags.RemoveFromTask(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Tags.RemoveFromTask(nil opts) unexpected error: %v", err)
		}
		if _, err := client.Tags.RemoveFromTask(ctx, "id_1", "id_2", &clickup.TagsRemoveFromTaskOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Tags.RemoveFromTask expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("CustomFields_ListForList", func(t *testing.T) {
		_, resp, err := client.CustomFields.ListForList(ctx, "id_1", &clickup.CustomFieldsListForListOptions{IncludeAppliedObjects: &bTrue})
		if err != nil {
			t.Fatalf("CustomFields.ListForList unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("CustomFields.ListForList unexpected status: %+v", resp)
		}
		if _, _, err := client.CustomFields.ListForList(ctx, "id_1", nil); err != nil {
			t.Fatalf("CustomFields.ListForList(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("CustomFields_ListForFolder", func(t *testing.T) {
		_, resp, err := client.CustomFields.ListForFolder(ctx, "id_1", &clickup.CustomFieldsListForFolderOptions{IncludeAppliedObjects: &bTrue})
		if err != nil {
			t.Fatalf("CustomFields.ListForFolder unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("CustomFields.ListForFolder unexpected status: %+v", resp)
		}
		if _, _, err := client.CustomFields.ListForFolder(ctx, "id_1", nil); err != nil {
			t.Fatalf("CustomFields.ListForFolder(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("CustomFields_ListForSpace", func(t *testing.T) {
		_, resp, err := client.CustomFields.ListForSpace(ctx, "id_1", &clickup.CustomFieldsListForSpaceOptions{IncludeAppliedObjects: &bTrue})
		if err != nil {
			t.Fatalf("CustomFields.ListForSpace unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("CustomFields.ListForSpace unexpected status: %+v", resp)
		}
		if _, _, err := client.CustomFields.ListForSpace(ctx, "id_1", nil); err != nil {
			t.Fatalf("CustomFields.ListForSpace(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("CustomFields_ListForWorkspace", func(t *testing.T) {
		_, resp, err := client.CustomFields.ListForWorkspace(ctx, "id_1", &clickup.CustomFieldsListForWorkspaceOptions{IncludeAppliedObjects: &bTrue})
		if err != nil {
			t.Fatalf("CustomFields.ListForWorkspace unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("CustomFields.ListForWorkspace unexpected status: %+v", resp)
		}
		if _, _, err := client.CustomFields.ListForWorkspace(ctx, "id_1", nil); err != nil {
			t.Fatalf("CustomFields.ListForWorkspace(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("CustomFields_SetValue", func(t *testing.T) {
		resp, err := client.CustomFields.SetValue(ctx, "id_1", "id_2", clickup.CustomFieldsSetValueRequest{}, &clickup.CustomFieldsSetValueOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("CustomFields.SetValue unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("CustomFields.SetValue unexpected status: %+v", resp)
		}
		if _, err := client.CustomFields.SetValue(ctx, "id_1", "id_2", clickup.CustomFieldsSetValueRequest{}, nil); err != nil {
			t.Fatalf("CustomFields.SetValue(nil opts) unexpected error: %v", err)
		}
		if _, err := client.CustomFields.SetValue(ctx, "id_1", "id_2", clickup.CustomFieldsSetValueRequest{}, &clickup.CustomFieldsSetValueOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("CustomFields.SetValue expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("CustomFields_RemoveValue", func(t *testing.T) {
		resp, err := client.CustomFields.RemoveValue(ctx, "id_1", "id_2", &clickup.CustomFieldsRemoveValueOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("CustomFields.RemoveValue unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("CustomFields.RemoveValue unexpected status: %+v", resp)
		}
		if _, err := client.CustomFields.RemoveValue(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("CustomFields.RemoveValue(nil opts) unexpected error: %v", err)
		}
		if _, err := client.CustomFields.RemoveValue(ctx, "id_1", "id_2", &clickup.CustomFieldsRemoveValueOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("CustomFields.RemoveValue expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Comments_ListTaskComments", func(t *testing.T) {
		_, resp, err := client.Comments.ListTaskComments(ctx, "id_1", &clickup.CommentsListTaskCommentsOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}, Start: &iOne, StartID: "val"})
		if err != nil {
			t.Fatalf("Comments.ListTaskComments unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Comments.ListTaskComments unexpected status: %+v", resp)
		}
		if _, _, err := client.Comments.ListTaskComments(ctx, "id_1", nil); err != nil {
			t.Fatalf("Comments.ListTaskComments(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Comments.ListTaskComments(ctx, "id_1", &clickup.CommentsListTaskCommentsOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Comments.ListTaskComments expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Comments_CreateTaskComment", func(t *testing.T) {
		_, resp, err := client.Comments.CreateTaskComment(ctx, "id_1", clickup.CommentsCreateTaskCommentRequest{}, &clickup.CommentsCreateTaskCommentOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("Comments.CreateTaskComment unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Comments.CreateTaskComment unexpected status: %+v", resp)
		}
		if _, _, err := client.Comments.CreateTaskComment(ctx, "id_1", clickup.CommentsCreateTaskCommentRequest{}, nil); err != nil {
			t.Fatalf("Comments.CreateTaskComment(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Comments.CreateTaskComment(ctx, "id_1", clickup.CommentsCreateTaskCommentRequest{}, &clickup.CommentsCreateTaskCommentOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Comments.CreateTaskComment expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Comments_ListChatViewComments", func(t *testing.T) {
		_, resp, err := client.Comments.ListChatViewComments(ctx, "id_1", &clickup.CommentsListChatViewCommentsOptions{Start: &iOne, StartID: "val"})
		if err != nil {
			t.Fatalf("Comments.ListChatViewComments unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Comments.ListChatViewComments unexpected status: %+v", resp)
		}
		if _, _, err := client.Comments.ListChatViewComments(ctx, "id_1", nil); err != nil {
			t.Fatalf("Comments.ListChatViewComments(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Comments_CreateChatViewComment", func(t *testing.T) {
		_, resp, err := client.Comments.CreateChatViewComment(ctx, "id_1", clickup.CommentsCreateChatViewCommentRequest{})
		if err != nil {
			t.Fatalf("Comments.CreateChatViewComment unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Comments.CreateChatViewComment unexpected status: %+v", resp)
		}
	})
	t.Run("Comments_ListListComments", func(t *testing.T) {
		_, resp, err := client.Comments.ListListComments(ctx, "id_1", &clickup.CommentsListListCommentsOptions{Start: &iOne, StartID: "val"})
		if err != nil {
			t.Fatalf("Comments.ListListComments unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Comments.ListListComments unexpected status: %+v", resp)
		}
		if _, _, err := client.Comments.ListListComments(ctx, "id_1", nil); err != nil {
			t.Fatalf("Comments.ListListComments(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Comments_CreateListComment", func(t *testing.T) {
		_, resp, err := client.Comments.CreateListComment(ctx, "id_1", clickup.CommentsCreateListCommentRequest{})
		if err != nil {
			t.Fatalf("Comments.CreateListComment unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Comments.CreateListComment unexpected status: %+v", resp)
		}
	})
	t.Run("Comments_Update", func(t *testing.T) {
		resp, err := client.Comments.Update(ctx, "id_1", clickup.CommentsUpdateRequest{})
		if err != nil {
			t.Fatalf("Comments.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Comments.Update unexpected status: %+v", resp)
		}
	})
	t.Run("Comments_Delete", func(t *testing.T) {
		resp, err := client.Comments.Delete(ctx, "id_1")
		if err != nil {
			t.Fatalf("Comments.Delete unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Comments.Delete unexpected status: %+v", resp)
		}
	})
	t.Run("Comments_ListReplies", func(t *testing.T) {
		_, resp, err := client.Comments.ListReplies(ctx, "id_1")
		if err != nil {
			t.Fatalf("Comments.ListReplies unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Comments.ListReplies unexpected status: %+v", resp)
		}
	})
	t.Run("Comments_CreateReply", func(t *testing.T) {
		_, resp, err := client.Comments.CreateReply(ctx, "id_1", clickup.CreateCommentRequest{})
		if err != nil {
			t.Fatalf("Comments.CreateReply unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Comments.CreateReply unexpected status: %+v", resp)
		}
	})
	t.Run("Attachments_CreateTaskAttachment", func(t *testing.T) {
		_, resp, err := client.Attachments.CreateTaskAttachment(ctx, "id_1", clickup.AttachmentsCreateTaskAttachmentInput{Filename: "doc.txt", ContentType: "text/plain", Reader: strings.NewReader("hello")}, &clickup.AttachmentsCreateTaskAttachmentOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("Attachments.CreateTaskAttachment unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Attachments.CreateTaskAttachment unexpected status: %+v", resp)
		}
		if _, _, err := client.Attachments.CreateTaskAttachment(ctx, "id_1", clickup.AttachmentsCreateTaskAttachmentInput{Filename: "doc.txt", ContentType: "text/plain", Reader: strings.NewReader("hello")}, nil); err != nil {
			t.Fatalf("Attachments.CreateTaskAttachment(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Attachments.CreateTaskAttachment(ctx, "id_1", clickup.AttachmentsCreateTaskAttachmentInput{Filename: "doc.txt", ContentType: "text/plain", Reader: strings.NewReader("hello")}, &clickup.AttachmentsCreateTaskAttachmentOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Attachments.CreateTaskAttachment expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Attachments_List", func(t *testing.T) {
		_, resp, err := client.Attachments.List(ctx, "id_1", "id_2", "id_3", &clickup.AttachmentsListOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("Attachments.List unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Attachments.List unexpected status: %+v", resp)
		}
		if _, _, err := client.Attachments.List(ctx, "id_1", "id_2", "id_3", nil); err != nil {
			t.Fatalf("Attachments.List(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Attachments_Create", func(t *testing.T) {
		_, resp, err := client.Attachments.Create(ctx, "id_1", "id_2", "id_3", clickup.AttachmentsCreateInput{Filename: "doc.txt", ContentType: "text/plain", Reader: strings.NewReader("hello"), ThumbnailFilename: "thumb.png", ThumbnailContentType: "image/png", ThumbnailReader: strings.NewReader("png"), DisplayFilename: "display.txt"})
		if err != nil {
			t.Fatalf("Attachments.Create unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Attachments.Create unexpected status: %+v", resp)
		}
	})
	t.Run("Attachments_Delete", func(t *testing.T) {
		resp, err := client.Attachments.Delete(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("Attachments.Delete unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Attachments.Delete unexpected status: %+v", resp)
		}
	})
	t.Run("Views_ListWorkspaceViews", func(t *testing.T) {
		_, resp, err := client.Views.ListWorkspaceViews(ctx, "id_1")
		if err != nil {
			t.Fatalf("Views.ListWorkspaceViews unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Views.ListWorkspaceViews unexpected status: %+v", resp)
		}
	})
	t.Run("Views_CreateWorkspaceView", func(t *testing.T) {
		_, resp, err := client.Views.CreateWorkspaceView(ctx, "id_1", clickup.ViewWriteRequest{})
		if err != nil {
			t.Fatalf("Views.CreateWorkspaceView unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Views.CreateWorkspaceView unexpected status: %+v", resp)
		}
	})
	t.Run("Views_ListSpaceViews", func(t *testing.T) {
		_, resp, err := client.Views.ListSpaceViews(ctx, "id_1")
		if err != nil {
			t.Fatalf("Views.ListSpaceViews unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Views.ListSpaceViews unexpected status: %+v", resp)
		}
	})
	t.Run("Views_CreateSpaceView", func(t *testing.T) {
		_, resp, err := client.Views.CreateSpaceView(ctx, "id_1", clickup.ViewWriteRequest{})
		if err != nil {
			t.Fatalf("Views.CreateSpaceView unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Views.CreateSpaceView unexpected status: %+v", resp)
		}
	})
	t.Run("Views_ListFolderViews", func(t *testing.T) {
		_, resp, err := client.Views.ListFolderViews(ctx, "id_1")
		if err != nil {
			t.Fatalf("Views.ListFolderViews unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Views.ListFolderViews unexpected status: %+v", resp)
		}
	})
	t.Run("Views_CreateFolderView", func(t *testing.T) {
		_, resp, err := client.Views.CreateFolderView(ctx, "id_1", clickup.ViewWriteRequest{})
		if err != nil {
			t.Fatalf("Views.CreateFolderView unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Views.CreateFolderView unexpected status: %+v", resp)
		}
	})
	t.Run("Views_ListListViews", func(t *testing.T) {
		_, resp, err := client.Views.ListListViews(ctx, "id_1")
		if err != nil {
			t.Fatalf("Views.ListListViews unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Views.ListListViews unexpected status: %+v", resp)
		}
	})
	t.Run("Views_CreateListView", func(t *testing.T) {
		_, resp, err := client.Views.CreateListView(ctx, "id_1", clickup.ViewWriteRequest{})
		if err != nil {
			t.Fatalf("Views.CreateListView unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Views.CreateListView unexpected status: %+v", resp)
		}
	})
	t.Run("Views_Get", func(t *testing.T) {
		_, resp, err := client.Views.Get(ctx, "id_1")
		if err != nil {
			t.Fatalf("Views.Get unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Views.Get unexpected status: %+v", resp)
		}
	})
	t.Run("Views_Update", func(t *testing.T) {
		_, resp, err := client.Views.Update(ctx, "id_1", clickup.ViewWriteRequest{})
		if err != nil {
			t.Fatalf("Views.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Views.Update unexpected status: %+v", resp)
		}
	})
	t.Run("Views_Delete", func(t *testing.T) {
		resp, err := client.Views.Delete(ctx, "id_1")
		if err != nil {
			t.Fatalf("Views.Delete unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Views.Delete unexpected status: %+v", resp)
		}
	})
	t.Run("Views_Tasks", func(t *testing.T) {
		_, resp, err := client.Views.Tasks(ctx, "id_1", &clickup.ViewsTasksOptions{Page: &iOne})
		if err != nil {
			t.Fatalf("Views.Tasks unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Views.Tasks unexpected status: %+v", resp)
		}
		if _, _, err := client.Views.Tasks(ctx, "id_1", nil); err != nil {
			t.Fatalf("Views.Tasks(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Goals_List", func(t *testing.T) {
		_, resp, err := client.Goals.List(ctx, "id_1", &clickup.GoalsListOptions{IncludeCompleted: &bTrue})
		if err != nil {
			t.Fatalf("Goals.List unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Goals.List unexpected status: %+v", resp)
		}
		if _, _, err := client.Goals.List(ctx, "id_1", nil); err != nil {
			t.Fatalf("Goals.List(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Goals_Create", func(t *testing.T) {
		_, resp, err := client.Goals.Create(ctx, "id_1", clickup.GoalsCreateRequest{})
		if err != nil {
			t.Fatalf("Goals.Create unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Goals.Create unexpected status: %+v", resp)
		}
	})
	t.Run("Goals_Get", func(t *testing.T) {
		_, resp, err := client.Goals.Get(ctx, "id_1")
		if err != nil {
			t.Fatalf("Goals.Get unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Goals.Get unexpected status: %+v", resp)
		}
	})
	t.Run("Goals_Update", func(t *testing.T) {
		_, resp, err := client.Goals.Update(ctx, "id_1", clickup.GoalsUpdateRequest{})
		if err != nil {
			t.Fatalf("Goals.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Goals.Update unexpected status: %+v", resp)
		}
	})
	t.Run("Goals_Delete", func(t *testing.T) {
		resp, err := client.Goals.Delete(ctx, "id_1")
		if err != nil {
			t.Fatalf("Goals.Delete unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Goals.Delete unexpected status: %+v", resp)
		}
	})
	t.Run("Goals_CreateKeyResult", func(t *testing.T) {
		_, resp, err := client.Goals.CreateKeyResult(ctx, "id_1", clickup.GoalsCreateKeyResultRequest{})
		if err != nil {
			t.Fatalf("Goals.CreateKeyResult unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Goals.CreateKeyResult unexpected status: %+v", resp)
		}
	})
	t.Run("Goals_UpdateKeyResult", func(t *testing.T) {
		_, resp, err := client.Goals.UpdateKeyResult(ctx, "id_1", clickup.GoalsUpdateKeyResultRequest{})
		if err != nil {
			t.Fatalf("Goals.UpdateKeyResult unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Goals.UpdateKeyResult unexpected status: %+v", resp)
		}
	})
	t.Run("Goals_DeleteKeyResult", func(t *testing.T) {
		resp, err := client.Goals.DeleteKeyResult(ctx, "id_1")
		if err != nil {
			t.Fatalf("Goals.DeleteKeyResult unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Goals.DeleteKeyResult unexpected status: %+v", resp)
		}
	})
	t.Run("Templates_ListTaskTemplates", func(t *testing.T) {
		_, resp, err := client.Templates.ListTaskTemplates(ctx, "id_1", &clickup.TemplatesListTaskTemplatesOptions{Page: &iOne})
		if err != nil {
			t.Fatalf("Templates.ListTaskTemplates unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Templates.ListTaskTemplates unexpected status: %+v", resp)
		}
		if _, _, err := client.Templates.ListTaskTemplates(ctx, "id_1", nil); err != nil {
			t.Fatalf("Templates.ListTaskTemplates(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Templates_ListListTemplates", func(t *testing.T) {
		_, resp, err := client.Templates.ListListTemplates(ctx, "id_1")
		if err != nil {
			t.Fatalf("Templates.ListListTemplates unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Templates.ListListTemplates unexpected status: %+v", resp)
		}
	})
	t.Run("Templates_ListFolderTemplates", func(t *testing.T) {
		_, resp, err := client.Templates.ListFolderTemplates(ctx, "id_1")
		if err != nil {
			t.Fatalf("Templates.ListFolderTemplates unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Templates.ListFolderTemplates unexpected status: %+v", resp)
		}
	})
	t.Run("TimeTracking_List", func(t *testing.T) {
		_, resp, err := client.TimeTracking.List(ctx, "id_1", &clickup.TimeTrackingListOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}, StartDate: &fOne, EndDate: &fOne, Assignee: &fOne, IncludeTaskTags: &bTrue, IncludeLocationNames: &bTrue, IncludeApprovalHistory: &bTrue, IncludeApprovalDetails: &bTrue, SpaceID: &fOne, FolderID: &fOne, ListID: &fOne, TaskID: "val", IsBillable: &bTrue})
		if err != nil {
			t.Fatalf("TimeTracking.List unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.List unexpected status: %+v", resp)
		}
		if _, _, err := client.TimeTracking.List(ctx, "id_1", nil); err != nil {
			t.Fatalf("TimeTracking.List(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.TimeTracking.List(ctx, "id_1", &clickup.TimeTrackingListOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("TimeTracking.List expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("TimeTracking_Create", func(t *testing.T) {
		_, resp, err := client.TimeTracking.Create(ctx, "id_1", clickup.TimeTrackingCreateRequest{}, &clickup.TimeTrackingCreateOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("TimeTracking.Create unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.Create unexpected status: %+v", resp)
		}
		if _, _, err := client.TimeTracking.Create(ctx, "id_1", clickup.TimeTrackingCreateRequest{}, nil); err != nil {
			t.Fatalf("TimeTracking.Create(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.TimeTracking.Create(ctx, "id_1", clickup.TimeTrackingCreateRequest{}, &clickup.TimeTrackingCreateOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("TimeTracking.Create expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("TimeTracking_Get", func(t *testing.T) {
		_, resp, err := client.TimeTracking.Get(ctx, "id_1", "id_2", &clickup.TimeTrackingGetOptions{IncludeTaskTags: &bTrue, IncludeLocationNames: &bTrue, IncludeApprovalHistory: &bTrue, IncludeApprovalDetails: &bTrue})
		if err != nil {
			t.Fatalf("TimeTracking.Get unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.Get unexpected status: %+v", resp)
		}
		if _, _, err := client.TimeTracking.Get(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("TimeTracking.Get(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("TimeTracking_Update", func(t *testing.T) {
		_, resp, err := client.TimeTracking.Update(ctx, "id_1", "id_2", clickup.TimeTrackingUpdateRequest{}, &clickup.TimeTrackingUpdateOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("TimeTracking.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.Update unexpected status: %+v", resp)
		}
		if _, _, err := client.TimeTracking.Update(ctx, "id_1", "id_2", clickup.TimeTrackingUpdateRequest{}, nil); err != nil {
			t.Fatalf("TimeTracking.Update(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.TimeTracking.Update(ctx, "id_1", "id_2", clickup.TimeTrackingUpdateRequest{}, &clickup.TimeTrackingUpdateOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("TimeTracking.Update expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("TimeTracking_Delete", func(t *testing.T) {
		_, resp, err := client.TimeTracking.Delete(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("TimeTracking.Delete unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.Delete unexpected status: %+v", resp)
		}
	})
	t.Run("TimeTracking_History", func(t *testing.T) {
		_, resp, err := client.TimeTracking.History(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("TimeTracking.History unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.History unexpected status: %+v", resp)
		}
	})
	t.Run("TimeTracking_Running", func(t *testing.T) {
		_, resp, err := client.TimeTracking.Running(ctx, "id_1", &clickup.TimeTrackingRunningOptions{Assignee: &fOne})
		if err != nil {
			t.Fatalf("TimeTracking.Running unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.Running unexpected status: %+v", resp)
		}
		if _, _, err := client.TimeTracking.Running(ctx, "id_1", nil); err != nil {
			t.Fatalf("TimeTracking.Running(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("TimeTracking_ListTags", func(t *testing.T) {
		_, resp, err := client.TimeTracking.ListTags(ctx, "id_1")
		if err != nil {
			t.Fatalf("TimeTracking.ListTags unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.ListTags unexpected status: %+v", resp)
		}
	})
	t.Run("TimeTracking_AddTags", func(t *testing.T) {
		resp, err := client.TimeTracking.AddTags(ctx, "id_1", clickup.TimeTrackingAddTagsRequest{})
		if err != nil {
			t.Fatalf("TimeTracking.AddTags unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.AddTags unexpected status: %+v", resp)
		}
	})
	t.Run("TimeTracking_RenameTag", func(t *testing.T) {
		resp, err := client.TimeTracking.RenameTag(ctx, "id_1", clickup.TimeTrackingRenameTagRequest{})
		if err != nil {
			t.Fatalf("TimeTracking.RenameTag unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.RenameTag unexpected status: %+v", resp)
		}
	})
	t.Run("TimeTracking_RemoveTags", func(t *testing.T) {
		resp, err := client.TimeTracking.RemoveTags(ctx, "id_1", clickup.TimeTrackingAddTagsRequest{})
		if err != nil {
			t.Fatalf("TimeTracking.RemoveTags unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.RemoveTags unexpected status: %+v", resp)
		}
	})
	t.Run("TimeTracking_Start", func(t *testing.T) {
		_, resp, err := client.TimeTracking.Start(ctx, "id_1", clickup.TimeTrackingStartRequest{}, &clickup.TimeTrackingStartOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("TimeTracking.Start unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.Start unexpected status: %+v", resp)
		}
		if _, _, err := client.TimeTracking.Start(ctx, "id_1", clickup.TimeTrackingStartRequest{}, nil); err != nil {
			t.Fatalf("TimeTracking.Start(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.TimeTracking.Start(ctx, "id_1", clickup.TimeTrackingStartRequest{}, &clickup.TimeTrackingStartOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("TimeTracking.Start expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("TimeTracking_Stop", func(t *testing.T) {
		_, resp, err := client.TimeTracking.Stop(ctx, "id_1")
		if err != nil {
			t.Fatalf("TimeTracking.Stop unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.Stop unexpected status: %+v", resp)
		}
	})
	t.Run("TimeTracking_ListLegacyTaskTime", func(t *testing.T) {
		_, resp, err := client.TimeTracking.ListLegacyTaskTime(ctx, "id_1", &clickup.TimeTrackingListLegacyTaskTimeOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("TimeTracking.ListLegacyTaskTime unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.ListLegacyTaskTime unexpected status: %+v", resp)
		}
		if _, _, err := client.TimeTracking.ListLegacyTaskTime(ctx, "id_1", nil); err != nil {
			t.Fatalf("TimeTracking.ListLegacyTaskTime(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.TimeTracking.ListLegacyTaskTime(ctx, "id_1", &clickup.TimeTrackingListLegacyTaskTimeOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("TimeTracking.ListLegacyTaskTime expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("TimeTracking_TrackLegacyTaskTime", func(t *testing.T) {
		_, resp, err := client.TimeTracking.TrackLegacyTaskTime(ctx, "id_1", clickup.TimeTrackingTrackLegacyTaskTimeRequest{}, &clickup.TimeTrackingTrackLegacyTaskTimeOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("TimeTracking.TrackLegacyTaskTime unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.TrackLegacyTaskTime unexpected status: %+v", resp)
		}
		if _, _, err := client.TimeTracking.TrackLegacyTaskTime(ctx, "id_1", clickup.TimeTrackingTrackLegacyTaskTimeRequest{}, nil); err != nil {
			t.Fatalf("TimeTracking.TrackLegacyTaskTime(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.TimeTracking.TrackLegacyTaskTime(ctx, "id_1", clickup.TimeTrackingTrackLegacyTaskTimeRequest{}, &clickup.TimeTrackingTrackLegacyTaskTimeOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("TimeTracking.TrackLegacyTaskTime expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("TimeTracking_UpdateLegacyTaskTime", func(t *testing.T) {
		resp, err := client.TimeTracking.UpdateLegacyTaskTime(ctx, "id_1", "id_2", clickup.TimeTrackingTrackLegacyTaskTimeRequest{}, &clickup.TimeTrackingUpdateLegacyTaskTimeOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("TimeTracking.UpdateLegacyTaskTime unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.UpdateLegacyTaskTime unexpected status: %+v", resp)
		}
		if _, err := client.TimeTracking.UpdateLegacyTaskTime(ctx, "id_1", "id_2", clickup.TimeTrackingTrackLegacyTaskTimeRequest{}, nil); err != nil {
			t.Fatalf("TimeTracking.UpdateLegacyTaskTime(nil opts) unexpected error: %v", err)
		}
		if _, err := client.TimeTracking.UpdateLegacyTaskTime(ctx, "id_1", "id_2", clickup.TimeTrackingTrackLegacyTaskTimeRequest{}, &clickup.TimeTrackingUpdateLegacyTaskTimeOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("TimeTracking.UpdateLegacyTaskTime expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("TimeTracking_DeleteLegacyTaskTime", func(t *testing.T) {
		resp, err := client.TimeTracking.DeleteLegacyTaskTime(ctx, "id_1", "id_2", &clickup.TimeTrackingDeleteLegacyTaskTimeOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}})
		if err != nil {
			t.Fatalf("TimeTracking.DeleteLegacyTaskTime unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("TimeTracking.DeleteLegacyTaskTime unexpected status: %+v", resp)
		}
		if _, err := client.TimeTracking.DeleteLegacyTaskTime(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("TimeTracking.DeleteLegacyTaskTime(nil opts) unexpected error: %v", err)
		}
		if _, err := client.TimeTracking.DeleteLegacyTaskTime(ctx, "id_1", "id_2", &clickup.TimeTrackingDeleteLegacyTaskTimeOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("TimeTracking.DeleteLegacyTaskTime expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Users_Invite", func(t *testing.T) {
		_, resp, err := client.Users.Invite(ctx, "id_1", clickup.UsersInviteRequest{})
		if err != nil {
			t.Fatalf("Users.Invite unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Users.Invite unexpected status: %+v", resp)
		}
	})
	t.Run("Users_Get", func(t *testing.T) {
		_, resp, err := client.Users.Get(ctx, "id_1", "id_2", &clickup.UsersGetOptions{IncludeShared: &bTrue})
		if err != nil {
			t.Fatalf("Users.Get unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Users.Get unexpected status: %+v", resp)
		}
		if _, _, err := client.Users.Get(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Users.Get(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Users_Update", func(t *testing.T) {
		_, resp, err := client.Users.Update(ctx, "id_1", "id_2", clickup.UsersUpdateRequest{})
		if err != nil {
			t.Fatalf("Users.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Users.Update unexpected status: %+v", resp)
		}
	})
	t.Run("Users_Remove", func(t *testing.T) {
		_, resp, err := client.Users.Remove(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("Users.Remove unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Users.Remove unexpected status: %+v", resp)
		}
	})
	t.Run("Guests_Invite", func(t *testing.T) {
		_, resp, err := client.Guests.Invite(ctx, "id_1", clickup.GuestsInviteRequest{})
		if err != nil {
			t.Fatalf("Guests.Invite unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Guests.Invite unexpected status: %+v", resp)
		}
	})
	t.Run("Guests_Get", func(t *testing.T) {
		_, resp, err := client.Guests.Get(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("Guests.Get unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Guests.Get unexpected status: %+v", resp)
		}
	})
	t.Run("Guests_Update", func(t *testing.T) {
		_, resp, err := client.Guests.Update(ctx, "id_1", "id_2", clickup.GuestsUpdateRequest{})
		if err != nil {
			t.Fatalf("Guests.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Guests.Update unexpected status: %+v", resp)
		}
	})
	t.Run("Guests_Remove", func(t *testing.T) {
		_, resp, err := client.Guests.Remove(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("Guests.Remove unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Guests.Remove unexpected status: %+v", resp)
		}
	})
	t.Run("Guests_AddToTask", func(t *testing.T) {
		_, resp, err := client.Guests.AddToTask(ctx, "id_1", "id_2", clickup.GuestsAddToTaskRequest{}, &clickup.GuestsAddToTaskOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}, IncludeShared: &bTrue})
		if err != nil {
			t.Fatalf("Guests.AddToTask unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Guests.AddToTask unexpected status: %+v", resp)
		}
		if _, _, err := client.Guests.AddToTask(ctx, "id_1", "id_2", clickup.GuestsAddToTaskRequest{}, nil); err != nil {
			t.Fatalf("Guests.AddToTask(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Guests.AddToTask(ctx, "id_1", "id_2", clickup.GuestsAddToTaskRequest{}, &clickup.GuestsAddToTaskOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Guests.AddToTask expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Guests_RemoveFromTask", func(t *testing.T) {
		_, resp, err := client.Guests.RemoveFromTask(ctx, "id_1", "id_2", &clickup.GuestsRemoveFromTaskOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true, TeamID: "ws_1"}, IncludeShared: &bTrue})
		if err != nil {
			t.Fatalf("Guests.RemoveFromTask unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Guests.RemoveFromTask unexpected status: %+v", resp)
		}
		if _, _, err := client.Guests.RemoveFromTask(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Guests.RemoveFromTask(nil opts) unexpected error: %v", err)
		}
		if _, _, err := client.Guests.RemoveFromTask(ctx, "id_1", "id_2", &clickup.GuestsRemoveFromTaskOptions{CustomTaskIDOptions: clickup.CustomTaskIDOptions{CustomTaskIDs: true}}); !errors.Is(err, clickup.ErrTeamIDRequired) {
			t.Fatalf("Guests.RemoveFromTask expected ErrTeamIDRequired, got %v", err)
		}
	})
	t.Run("Guests_AddToList", func(t *testing.T) {
		_, resp, err := client.Guests.AddToList(ctx, "id_1", "id_2", clickup.GuestsAddToTaskRequest{}, &clickup.GuestsAddToListOptions{IncludeShared: &bTrue})
		if err != nil {
			t.Fatalf("Guests.AddToList unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Guests.AddToList unexpected status: %+v", resp)
		}
		if _, _, err := client.Guests.AddToList(ctx, "id_1", "id_2", clickup.GuestsAddToTaskRequest{}, nil); err != nil {
			t.Fatalf("Guests.AddToList(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Guests_RemoveFromList", func(t *testing.T) {
		_, resp, err := client.Guests.RemoveFromList(ctx, "id_1", "id_2", &clickup.GuestsRemoveFromListOptions{IncludeShared: &bTrue})
		if err != nil {
			t.Fatalf("Guests.RemoveFromList unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Guests.RemoveFromList unexpected status: %+v", resp)
		}
		if _, _, err := client.Guests.RemoveFromList(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Guests.RemoveFromList(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Guests_AddToFolder", func(t *testing.T) {
		_, resp, err := client.Guests.AddToFolder(ctx, "id_1", "id_2", clickup.GuestsAddToTaskRequest{}, &clickup.GuestsAddToFolderOptions{IncludeShared: &bTrue})
		if err != nil {
			t.Fatalf("Guests.AddToFolder unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Guests.AddToFolder unexpected status: %+v", resp)
		}
		if _, _, err := client.Guests.AddToFolder(ctx, "id_1", "id_2", clickup.GuestsAddToTaskRequest{}, nil); err != nil {
			t.Fatalf("Guests.AddToFolder(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Guests_RemoveFromFolder", func(t *testing.T) {
		_, resp, err := client.Guests.RemoveFromFolder(ctx, "id_1", "id_2", &clickup.GuestsRemoveFromFolderOptions{IncludeShared: &bTrue})
		if err != nil {
			t.Fatalf("Guests.RemoveFromFolder unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Guests.RemoveFromFolder unexpected status: %+v", resp)
		}
		if _, _, err := client.Guests.RemoveFromFolder(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Guests.RemoveFromFolder(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Groups_Create", func(t *testing.T) {
		_, resp, err := client.Groups.Create(ctx, "id_1", clickup.GroupsCreateRequest{})
		if err != nil {
			t.Fatalf("Groups.Create unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Groups.Create unexpected status: %+v", resp)
		}
	})
	t.Run("Groups_Update", func(t *testing.T) {
		_, resp, err := client.Groups.Update(ctx, "id_1", clickup.GroupsUpdateRequest{})
		if err != nil {
			t.Fatalf("Groups.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Groups.Update unexpected status: %+v", resp)
		}
	})
	t.Run("Groups_Delete", func(t *testing.T) {
		resp, err := client.Groups.Delete(ctx, "id_1")
		if err != nil {
			t.Fatalf("Groups.Delete unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Groups.Delete unexpected status: %+v", resp)
		}
	})
	t.Run("Groups_List", func(t *testing.T) {
		_, resp, err := client.Groups.List(ctx, &clickup.GroupsListOptions{TeamID: &fOne, GroupIDs: []string{"a"}})
		if err != nil {
			t.Fatalf("Groups.List unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Groups.List unexpected status: %+v", resp)
		}
		if _, _, err := client.Groups.List(ctx, nil); err != nil {
			t.Fatalf("Groups.List(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Webhooks_List", func(t *testing.T) {
		_, resp, err := client.Webhooks.List(ctx, "id_1")
		if err != nil {
			t.Fatalf("Webhooks.List unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Webhooks.List unexpected status: %+v", resp)
		}
	})
	t.Run("Webhooks_Create", func(t *testing.T) {
		_, resp, err := client.Webhooks.Create(ctx, "id_1", clickup.WebhooksCreateRequest{})
		if err != nil {
			t.Fatalf("Webhooks.Create unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Webhooks.Create unexpected status: %+v", resp)
		}
	})
	t.Run("Webhooks_Update", func(t *testing.T) {
		_, resp, err := client.Webhooks.Update(ctx, "id_1", clickup.WebhooksUpdateRequest{})
		if err != nil {
			t.Fatalf("Webhooks.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Webhooks.Update unexpected status: %+v", resp)
		}
	})
	t.Run("Webhooks_Delete", func(t *testing.T) {
		resp, err := client.Webhooks.Delete(ctx, "id_1")
		if err != nil {
			t.Fatalf("Webhooks.Delete unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Webhooks.Delete unexpected status: %+v", resp)
		}
	})
	t.Run("Docs_Search", func(t *testing.T) {
		_, resp, err := client.Docs.Search(ctx, "id_1", &clickup.DocsSearchOptions{ID: "val", Creator: &fOne, Deleted: &bTrue, Archived: &bTrue, ParentID: "val", ParentType: "val", PageID: "val", Limit: &fOne, Cursor: "val", NextCursor: "val", CreatedBefore: &fOne, CreatedAfter: &fOne})
		if err != nil {
			t.Fatalf("Docs.Search unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Docs.Search unexpected status: %+v", resp)
		}
		if _, _, err := client.Docs.Search(ctx, "id_1", nil); err != nil {
			t.Fatalf("Docs.Search(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Docs_Create", func(t *testing.T) {
		_, resp, err := client.Docs.Create(ctx, "id_1", clickup.DocsCreateRequest{})
		if err != nil {
			t.Fatalf("Docs.Create unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Docs.Create unexpected status: %+v", resp)
		}
	})
	t.Run("Docs_Get", func(t *testing.T) {
		_, resp, err := client.Docs.Get(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("Docs.Get unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Docs.Get unexpected status: %+v", resp)
		}
	})
	t.Run("Docs_PageListing", func(t *testing.T) {
		_, resp, err := client.Docs.PageListing(ctx, "id_1", "id_2", &clickup.DocsPageListingOptions{MaxPageDepth: &iOne, TargetPageID: "val"})
		if err != nil {
			t.Fatalf("Docs.PageListing unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Docs.PageListing unexpected status: %+v", resp)
		}
		if _, _, err := client.Docs.PageListing(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Docs.PageListing(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Docs_ListPages", func(t *testing.T) {
		_, resp, err := client.Docs.ListPages(ctx, "id_1", "id_2", &clickup.DocsListPagesOptions{MaxPageDepth: &iOne, ContentFormat: "val"})
		if err != nil {
			t.Fatalf("Docs.ListPages unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Docs.ListPages unexpected status: %+v", resp)
		}
		if _, _, err := client.Docs.ListPages(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Docs.ListPages(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Docs_CreatePage", func(t *testing.T) {
		_, resp, err := client.Docs.CreatePage(ctx, "id_1", "id_2", clickup.DocsCreatePageRequest{})
		if err != nil {
			t.Fatalf("Docs.CreatePage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Docs.CreatePage unexpected status: %+v", resp)
		}
	})
	t.Run("Docs_GetPage", func(t *testing.T) {
		_, resp, err := client.Docs.GetPage(ctx, "id_1", "id_2", "id_3", &clickup.DocsGetPageOptions{ContentFormat: "val"})
		if err != nil {
			t.Fatalf("Docs.GetPage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Docs.GetPage unexpected status: %+v", resp)
		}
		if _, _, err := client.Docs.GetPage(ctx, "id_1", "id_2", "id_3", nil); err != nil {
			t.Fatalf("Docs.GetPage(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Docs_UpdatePage", func(t *testing.T) {
		resp, err := client.Docs.UpdatePage(ctx, "id_1", "id_2", "id_3", clickup.DocsUpdatePageRequest{})
		if err != nil {
			t.Fatalf("Docs.UpdatePage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Docs.UpdatePage unexpected status: %+v", resp)
		}
	})
	t.Run("Docs_DeletePage", func(t *testing.T) {
		resp, err := client.Docs.DeletePage(ctx, "id_1", "id_2", "id_3")
		if err != nil {
			t.Fatalf("Docs.DeletePage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Docs.DeletePage unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_ListChannels", func(t *testing.T) {
		_, resp, err := client.Chat.ListChannels(ctx, "id_1", &clickup.ChatListChannelsOptions{DescriptionFormat: "val", Cursor: "val", Limit: &iOne, IsFollower: &bTrue, IncludeClosed: &bTrue, WithMessageSince: &fOne, ChannelTypes: []string{"a"}})
		if err != nil {
			t.Fatalf("Chat.ListChannels unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.ListChannels unexpected status: %+v", resp)
		}
		if _, _, err := client.Chat.ListChannels(ctx, "id_1", nil); err != nil {
			t.Fatalf("Chat.ListChannels(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Chat_CreateChannel", func(t *testing.T) {
		_, resp, err := client.Chat.CreateChannel(ctx, "id_1", clickup.ChatCreateChannelRequest{})
		if err != nil {
			t.Fatalf("Chat.CreateChannel unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.CreateChannel unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_CreateLocationChannel", func(t *testing.T) {
		_, resp, err := client.Chat.CreateLocationChannel(ctx, "id_1", clickup.ChatCreateLocationChannelRequest{})
		if err != nil {
			t.Fatalf("Chat.CreateLocationChannel unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.CreateLocationChannel unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_CreateDirectMessageChannel", func(t *testing.T) {
		_, resp, err := client.Chat.CreateDirectMessageChannel(ctx, "id_1", clickup.ChatCreateDirectMessageChannelRequest{})
		if err != nil {
			t.Fatalf("Chat.CreateDirectMessageChannel unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.CreateDirectMessageChannel unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_GetChannel", func(t *testing.T) {
		_, resp, err := client.Chat.GetChannel(ctx, "id_1", "id_2", &clickup.ChatGetChannelOptions{DescriptionFormat: "val"})
		if err != nil {
			t.Fatalf("Chat.GetChannel unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.GetChannel unexpected status: %+v", resp)
		}
		if _, _, err := client.Chat.GetChannel(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Chat.GetChannel(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Chat_UpdateChannel", func(t *testing.T) {
		_, resp, err := client.Chat.UpdateChannel(ctx, "id_1", "id_2", clickup.ChatUpdateChannelRequest{})
		if err != nil {
			t.Fatalf("Chat.UpdateChannel unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.UpdateChannel unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_DeleteChannel", func(t *testing.T) {
		resp, err := client.Chat.DeleteChannel(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("Chat.DeleteChannel unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.DeleteChannel unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_ListChannelFollowers", func(t *testing.T) {
		_, resp, err := client.Chat.ListChannelFollowers(ctx, "id_1", "id_2", &clickup.ChatListChannelFollowersOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("Chat.ListChannelFollowers unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.ListChannelFollowers unexpected status: %+v", resp)
		}
		if _, _, err := client.Chat.ListChannelFollowers(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Chat.ListChannelFollowers(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Chat_ListChannelMembers", func(t *testing.T) {
		_, resp, err := client.Chat.ListChannelMembers(ctx, "id_1", "id_2", &clickup.ChatListChannelMembersOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("Chat.ListChannelMembers unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.ListChannelMembers unexpected status: %+v", resp)
		}
		if _, _, err := client.Chat.ListChannelMembers(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Chat.ListChannelMembers(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Chat_ListMessages", func(t *testing.T) {
		_, resp, err := client.Chat.ListMessages(ctx, "id_1", "id_2", &clickup.ChatListMessagesOptions{Cursor: "val", Limit: &iOne, ContentFormat: "val"})
		if err != nil {
			t.Fatalf("Chat.ListMessages unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.ListMessages unexpected status: %+v", resp)
		}
		if _, _, err := client.Chat.ListMessages(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Chat.ListMessages(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Chat_CreateMessage", func(t *testing.T) {
		_, resp, err := client.Chat.CreateMessage(ctx, "id_1", "id_2", clickup.ChatCreateMessageRequest{})
		if err != nil {
			t.Fatalf("Chat.CreateMessage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.CreateMessage unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_GetMessage", func(t *testing.T) {
		_, resp, err := client.Chat.GetMessage(ctx, "id_1", "id_2", &clickup.ChatGetMessageOptions{ContentFormat: "val"})
		if err != nil {
			t.Fatalf("Chat.GetMessage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.GetMessage unexpected status: %+v", resp)
		}
		if _, _, err := client.Chat.GetMessage(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Chat.GetMessage(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Chat_UpdateMessage", func(t *testing.T) {
		_, resp, err := client.Chat.UpdateMessage(ctx, "id_1", "id_2", clickup.ChatUpdateMessageRequest{})
		if err != nil {
			t.Fatalf("Chat.UpdateMessage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.UpdateMessage unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_DeleteMessage", func(t *testing.T) {
		resp, err := client.Chat.DeleteMessage(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("Chat.DeleteMessage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.DeleteMessage unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_ListMessageReactions", func(t *testing.T) {
		_, resp, err := client.Chat.ListMessageReactions(ctx, "id_1", "id_2", &clickup.ChatListMessageReactionsOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("Chat.ListMessageReactions unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.ListMessageReactions unexpected status: %+v", resp)
		}
		if _, _, err := client.Chat.ListMessageReactions(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Chat.ListMessageReactions(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Chat_CreateReaction", func(t *testing.T) {
		_, resp, err := client.Chat.CreateReaction(ctx, "id_1", "id_2", clickup.ChatCreateReactionRequest{})
		if err != nil {
			t.Fatalf("Chat.CreateReaction unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.CreateReaction unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_DeleteReaction", func(t *testing.T) {
		resp, err := client.Chat.DeleteReaction(ctx, "id_1", "id_2", "id_3")
		if err != nil {
			t.Fatalf("Chat.DeleteReaction unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.DeleteReaction unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_ListMessageReplies", func(t *testing.T) {
		_, resp, err := client.Chat.ListMessageReplies(ctx, "id_1", "id_2", &clickup.ChatListMessageRepliesOptions{Cursor: "val", Limit: &iOne, ContentFormat: "val"})
		if err != nil {
			t.Fatalf("Chat.ListMessageReplies unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.ListMessageReplies unexpected status: %+v", resp)
		}
		if _, _, err := client.Chat.ListMessageReplies(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Chat.ListMessageReplies(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Chat_CreateReplyMessage", func(t *testing.T) {
		_, resp, err := client.Chat.CreateReplyMessage(ctx, "id_1", "id_2", clickup.ChatCreateReplyMessageRequest{})
		if err != nil {
			t.Fatalf("Chat.CreateReplyMessage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.CreateReplyMessage unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_ListMessageTaggedUsers", func(t *testing.T) {
		_, resp, err := client.Chat.ListMessageTaggedUsers(ctx, "id_1", "id_2", &clickup.ChatListMessageTaggedUsersOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("Chat.ListMessageTaggedUsers unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.ListMessageTaggedUsers unexpected status: %+v", resp)
		}
		if _, _, err := client.Chat.ListMessageTaggedUsers(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Chat.ListMessageTaggedUsers(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Chat_FollowChannel", func(t *testing.T) {
		resp, err := client.Chat.FollowChannel(ctx, "id_1", "id_2", "id_3")
		if err != nil {
			t.Fatalf("Chat.FollowChannel unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.FollowChannel unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_UnfollowChannel", func(t *testing.T) {
		resp, err := client.Chat.UnfollowChannel(ctx, "id_1", "id_2", "id_3")
		if err != nil {
			t.Fatalf("Chat.UnfollowChannel unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.UnfollowChannel unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_ListChannelScheduledMessages", func(t *testing.T) {
		_, resp, err := client.Chat.ListChannelScheduledMessages(ctx, "id_1", "id_2", &clickup.ChatListChannelScheduledMessagesOptions{Cursor: "val", Limit: &iOne, ContentFormat: "val"})
		if err != nil {
			t.Fatalf("Chat.ListChannelScheduledMessages unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.ListChannelScheduledMessages unexpected status: %+v", resp)
		}
		if _, _, err := client.Chat.ListChannelScheduledMessages(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Chat.ListChannelScheduledMessages(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Chat_CreateScheduledMessage", func(t *testing.T) {
		_, resp, err := client.Chat.CreateScheduledMessage(ctx, "id_1", "id_2", clickup.ChatCreateScheduledMessageRequest{})
		if err != nil {
			t.Fatalf("Chat.CreateScheduledMessage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.CreateScheduledMessage unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_ListScheduledMessages", func(t *testing.T) {
		_, resp, err := client.Chat.ListScheduledMessages(ctx, "id_1", &clickup.ChatListScheduledMessagesOptions{Cursor: "val", Limit: &iOne, ContentFormat: "val"})
		if err != nil {
			t.Fatalf("Chat.ListScheduledMessages unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.ListScheduledMessages unexpected status: %+v", resp)
		}
		if _, _, err := client.Chat.ListScheduledMessages(ctx, "id_1", nil); err != nil {
			t.Fatalf("Chat.ListScheduledMessages(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Chat_GetScheduledMessage", func(t *testing.T) {
		_, resp, err := client.Chat.GetScheduledMessage(ctx, "id_1", "id_2", &clickup.ChatGetScheduledMessageOptions{ContentFormat: "val"})
		if err != nil {
			t.Fatalf("Chat.GetScheduledMessage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.GetScheduledMessage unexpected status: %+v", resp)
		}
		if _, _, err := client.Chat.GetScheduledMessage(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Chat.GetScheduledMessage(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("Chat_UpdateScheduledMessage", func(t *testing.T) {
		_, resp, err := client.Chat.UpdateScheduledMessage(ctx, "id_1", "id_2", clickup.ChatUpdateScheduledMessageRequest{})
		if err != nil {
			t.Fatalf("Chat.UpdateScheduledMessage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.UpdateScheduledMessage unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_DeleteScheduledMessage", func(t *testing.T) {
		resp, err := client.Chat.DeleteScheduledMessage(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("Chat.DeleteScheduledMessage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.DeleteScheduledMessage unexpected status: %+v", resp)
		}
	})
	t.Run("Chat_ListCommentSubtypes", func(t *testing.T) {
		_, resp, err := client.Chat.ListCommentSubtypes(ctx, "id_1", "id_2", &clickup.ChatListCommentSubtypesOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("Chat.ListCommentSubtypes unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("Chat.ListCommentSubtypes unexpected status: %+v", resp)
		}
		if _, _, err := client.Chat.ListCommentSubtypes(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("Chat.ListCommentSubtypes(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("PersonalPriorities_List", func(t *testing.T) {
		_, resp, err := client.PersonalPriorities.List(ctx, "id_1", "id_2", &clickup.PersonalPrioritiesListOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("PersonalPriorities.List unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("PersonalPriorities.List unexpected status: %+v", resp)
		}
		if _, _, err := client.PersonalPriorities.List(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("PersonalPriorities.List(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("PersonalPriorities_Put", func(t *testing.T) {
		resp, err := client.PersonalPriorities.Put(ctx, "id_1", "id_2", "id_3", clickup.PersonalPrioritiesPutRequest{})
		if err != nil {
			t.Fatalf("PersonalPriorities.Put unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("PersonalPriorities.Put unexpected status: %+v", resp)
		}
	})
	t.Run("PersonalPriorities_Move", func(t *testing.T) {
		resp, err := client.PersonalPriorities.Move(ctx, "id_1", "id_2", "id_3", clickup.PersonalPrioritiesMoveRequest{})
		if err != nil {
			t.Fatalf("PersonalPriorities.Move unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("PersonalPriorities.Move unexpected status: %+v", resp)
		}
	})
	t.Run("PersonalPriorities_Remove", func(t *testing.T) {
		resp, err := client.PersonalPriorities.Remove(ctx, "id_1", "id_2", "id_3")
		if err != nil {
			t.Fatalf("PersonalPriorities.Remove unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("PersonalPriorities.Remove unexpected status: %+v", resp)
		}
	})
	t.Run("ACLs_Get", func(t *testing.T) {
		_, resp, err := client.ACLs.Get(ctx, "id_1", "id_2", "id_3")
		if err != nil {
			t.Fatalf("ACLs.Get unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("ACLs.Get unexpected status: %+v", resp)
		}
	})
	t.Run("ACLs_Update", func(t *testing.T) {
		resp, err := client.ACLs.Update(ctx, "id_1", "id_2", "id_3", clickup.ACLsUpdateRequest{})
		if err != nil {
			t.Fatalf("ACLs.Update unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("ACLs.Update unexpected status: %+v", resp)
		}
	})
	t.Run("ACLs_GetEffective", func(t *testing.T) {
		_, resp, err := client.ACLs.GetEffective(ctx, "id_1", "id_2", "id_3")
		if err != nil {
			t.Fatalf("ACLs.GetEffective unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("ACLs.GetEffective unexpected status: %+v", resp)
		}
	})
	t.Run("ACLs_ListEffectiveEntries", func(t *testing.T) {
		_, resp, err := client.ACLs.ListEffectiveEntries(ctx, "id_1", "id_2", "id_3", &clickup.ACLsListEffectiveEntriesOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("ACLs.ListEffectiveEntries unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("ACLs.ListEffectiveEntries unexpected status: %+v", resp)
		}
		if _, _, err := client.ACLs.ListEffectiveEntries(ctx, "id_1", "id_2", "id_3", nil); err != nil {
			t.Fatalf("ACLs.ListEffectiveEntries(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("ACLs_ListEntries", func(t *testing.T) {
		_, resp, err := client.ACLs.ListEntries(ctx, "id_1", "id_2", "id_3", &clickup.ACLsListEntriesOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("ACLs.ListEntries unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("ACLs.ListEntries unexpected status: %+v", resp)
		}
		if _, _, err := client.ACLs.ListEntries(ctx, "id_1", "id_2", "id_3", nil); err != nil {
			t.Fatalf("ACLs.ListEntries(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("PeopleFields_List", func(t *testing.T) {
		_, resp, err := client.PeopleFields.List(ctx, "id_1", &clickup.PeopleFieldsListOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("PeopleFields.List unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("PeopleFields.List unexpected status: %+v", resp)
		}
		if _, _, err := client.PeopleFields.List(ctx, "id_1", nil); err != nil {
			t.Fatalf("PeopleFields.List(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("PeopleFields_ListUserValues", func(t *testing.T) {
		_, resp, err := client.PeopleFields.ListUserValues(ctx, "id_1", "id_2", &clickup.PeopleFieldsListUserValuesOptions{Cursor: "val", Limit: &iOne, IncludeEmptyValues: &bTrue})
		if err != nil {
			t.Fatalf("PeopleFields.ListUserValues unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("PeopleFields.ListUserValues unexpected status: %+v", resp)
		}
		if _, _, err := client.PeopleFields.ListUserValues(ctx, "id_1", "id_2", nil); err != nil {
			t.Fatalf("PeopleFields.ListUserValues(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("PeopleFields_SetUserValues", func(t *testing.T) {
		_, resp, err := client.PeopleFields.SetUserValues(ctx, "id_1", "id_2", clickup.PeopleFieldsSetUserValuesRequest{})
		if err != nil {
			t.Fatalf("PeopleFields.SetUserValues unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("PeopleFields.SetUserValues unexpected status: %+v", resp)
		}
	})
	t.Run("PeopleFields_SearchUserValues", func(t *testing.T) {
		_, resp, err := client.PeopleFields.SearchUserValues(ctx, "id_1", clickup.PeopleFieldsSearchUserValuesRequest{}, &clickup.PeopleFieldsSearchUserValuesOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("PeopleFields.SearchUserValues unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("PeopleFields.SearchUserValues unexpected status: %+v", resp)
		}
		if _, _, err := client.PeopleFields.SearchUserValues(ctx, "id_1", clickup.PeopleFieldsSearchUserValuesRequest{}, nil); err != nil {
			t.Fatalf("PeopleFields.SearchUserValues(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("AI_ListSkills", func(t *testing.T) {
		_, resp, err := client.AI.ListSkills(ctx, "id_1", &clickup.AIListSkillsOptions{Cursor: "val", Limit: &iOne, Status: "val", Category: "val", CreatorID: "val", Query: "val"})
		if err != nil {
			t.Fatalf("AI.ListSkills unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("AI.ListSkills unexpected status: %+v", resp)
		}
		if _, _, err := client.AI.ListSkills(ctx, "id_1", nil); err != nil {
			t.Fatalf("AI.ListSkills(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("AI_CreateSkill", func(t *testing.T) {
		_, resp, err := client.AI.CreateSkill(ctx, "id_1", clickup.AICreateSkillRequest{})
		if err != nil {
			t.Fatalf("AI.CreateSkill unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("AI.CreateSkill unexpected status: %+v", resp)
		}
	})
	t.Run("AI_GetSkill", func(t *testing.T) {
		_, resp, err := client.AI.GetSkill(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("AI.GetSkill unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("AI.GetSkill unexpected status: %+v", resp)
		}
	})
	t.Run("AI_UpdateSkill", func(t *testing.T) {
		_, resp, err := client.AI.UpdateSkill(ctx, "id_1", "id_2", clickup.AIUpdateSkillRequest{})
		if err != nil {
			t.Fatalf("AI.UpdateSkill unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("AI.UpdateSkill unexpected status: %+v", resp)
		}
	})
	t.Run("AI_DeleteSkill", func(t *testing.T) {
		resp, err := client.AI.DeleteSkill(ctx, "id_1", "id_2")
		if err != nil {
			t.Fatalf("AI.DeleteSkill unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("AI.DeleteSkill unexpected status: %+v", resp)
		}
	})
	t.Run("AI_GetCreditUsage", func(t *testing.T) {
		_, resp, err := client.AI.GetCreditUsage(ctx, "id_1", &clickup.AIGetCreditUsageOptions{Month: "val"})
		if err != nil {
			t.Fatalf("AI.GetCreditUsage unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("AI.GetCreditUsage unexpected status: %+v", resp)
		}
		if _, _, err := client.AI.GetCreditUsage(ctx, "id_1", nil); err != nil {
			t.Fatalf("AI.GetCreditUsage(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("AI_ListCreditUsageRows", func(t *testing.T) {
		_, resp, err := client.AI.ListCreditUsageRows(ctx, "id_1", &clickup.AIListCreditUsageRowsOptions{Month: "val", Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("AI.ListCreditUsageRows unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("AI.ListCreditUsageRows unexpected status: %+v", resp)
		}
		if _, _, err := client.AI.ListCreditUsageRows(ctx, "id_1", nil); err != nil {
			t.Fatalf("AI.ListCreditUsageRows(nil opts) unexpected error: %v", err)
		}
	})
	t.Run("AuditLogs_Query", func(t *testing.T) {
		_, resp, err := client.AuditLogs.Query(ctx, "id_1", clickup.AuditLogsQueryRequest{}, &clickup.AuditLogsQueryOptions{Cursor: "val", Limit: &iOne})
		if err != nil {
			t.Fatalf("AuditLogs.Query unexpected error: %v", err)
		}
		if resp == nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("AuditLogs.Query unexpected status: %+v", resp)
		}
		if _, _, err := client.AuditLogs.Query(ctx, "id_1", clickup.AuditLogsQueryRequest{}, nil); err != nil {
			t.Fatalf("AuditLogs.Query(nil opts) unexpected error: %v", err)
		}
	})
}

// TestServiceCustomJSONHelpers exercises custom UnmarshalJSON and MarshalJSON
// methods on flexible ClickUp models (ListStatus/Priority variants and Secret
// request payloads).
func TestServiceCustomJSONHelpers(t *testing.T) {
	t.Parallel()

	// OAuth token request sends revealed client_secret on the wire while
	// keeping ClientSecret typed as clickup.Secret.
	req := clickup.AuthExchangeOAuthCodeRequest{
		ClientID:     "client_123",
		ClientSecret: clickup.NewSecret("sec_wire_value_999"),
		Code:         "auth_code_1",
	}
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Marshal OAuth request: %v", err)
	}
	if !strings.Contains(string(raw), "sec_wire_value_999") {
		t.Fatalf("expected wire JSON to contain revealed client_secret, got %s", raw)
	}

	// Flexible status/priority types accept object, plain string, null, and reject invalid JSON.
	var st clickup.Status
	if uerr := json.Unmarshal([]byte(`null`), &st); uerr != nil {
		t.Fatalf("Unmarshal null status: %v", uerr)
	}
	if uerr := json.Unmarshal([]byte(`"open"`), &st); uerr != nil || st.Status != "open" {
		t.Fatalf("Unmarshal string status: st=%+v err=%v", st, uerr)
	}
	if uerr := json.Unmarshal([]byte(`{"status":"closed","color":"#fff","hide_label":true}`), &st); uerr != nil || st.Status != "closed" {
		t.Fatalf("Unmarshal object status: st=%+v err=%v", st, uerr)
	}
	if uerr := json.Unmarshal([]byte(`123`), &st); uerr == nil {
		t.Fatal("expected error unmarshaling number into Status")
	}
	if uerr := json.Unmarshal([]byte(`"\`), &st); uerr == nil {
		t.Fatal("expected error unmarshaling malformed string into Status")
	}

	var pr clickup.Priority
	if uerr := json.Unmarshal([]byte(`null`), &pr); uerr != nil {
		t.Fatalf("Unmarshal null priority: %v", uerr)
	}
	if uerr := json.Unmarshal([]byte(`"high"`), &pr); uerr != nil || pr.Priority != "high" {
		t.Fatalf("Unmarshal string priority: pr=%+v err=%v", pr, uerr)
	}
	if uerr := json.Unmarshal([]byte(`{"priority":"urgent","color":"#f00"}`), &pr); uerr != nil || pr.Priority != "urgent" {
		t.Fatalf("Unmarshal object priority: pr=%+v err=%v", pr, uerr)
	}
	if uerr := json.Unmarshal([]byte(`123`), &pr); uerr == nil {
		t.Fatal("expected error unmarshaling number into Priority")
	}
	if uerr := json.Unmarshal([]byte(`"\`), &pr); uerr == nil {
		t.Fatal("expected error unmarshaling malformed string into Priority")
	}

	// Verify Location Custom Field typed payload marshals cleanly.
	loc := clickup.CustomFieldLocationValue{
		Location:         clickup.CustomFieldLocation{Lat: -23.55, Lng: -46.63},
		FormattedAddress: "Av. Paulista, 1000",
	}
	locJSON, locErr := json.Marshal(loc)
	if locErr != nil || !strings.Contains(string(locJSON), "formatted_address") {
		t.Fatalf("Marshal CustomFieldLocationValue: %s %v", locJSON, locErr)
	}

	// Server error propagation check on a v2 and v3 endpoint.
	srv := clickuptest.NewServer(t)
	srv.Handle(http.MethodGet, "/api/v2/team", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"err":"Team not found","ECODE":"TEAM_001"}`))
	})
	client := srv.Client(t)
	if _, _, listErr := client.Workspaces.List(context.Background()); !errors.Is(listErr, clickup.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", listErr)
	}
}
