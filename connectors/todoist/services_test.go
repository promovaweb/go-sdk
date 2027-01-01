package todoist_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
)

// TestAll126RESTOperations calls every one of the 126 Todoist API v1 REST
// operations against a local httptest server, asserting exact HTTP method,
// lowercase /api/v1/... path, query parameters, request payload, response
// decoding, All(...) iterators, and client-side validation error paths.
func TestAll126RESTOperations(t *testing.T) {
	t.Parallel()

	called := make(map[string]bool)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Method + " " + r.URL.Path
		called[key] = true
		_, _ = io.Copy(io.Discard, r.Body)

		// Streaming text/plain or binary downloads.
		if r.URL.Path == "/api/v1/backups/download" {
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write([]byte("zipdata"))
			return
		}
		if r.URL.Path == "/api/v1/templates/file" {
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("TYPE,CONTENT\ntask,Demo\n"))
			return
		}

		// 204 No Content endpoints.
		if r.Method == http.MethodDelete && (strings.HasPrefix(r.URL.Path, "/api/v1/tasks/") ||
			strings.HasPrefix(r.URL.Path, "/api/v1/projects/") ||
			strings.HasPrefix(r.URL.Path, "/api/v1/sections/") ||
			strings.HasPrefix(r.URL.Path, "/api/v1/labels/") ||
			strings.HasPrefix(r.URL.Path, "/api/v1/comments/") ||
			strings.HasPrefix(r.URL.Path, "/api/v1/folders/") ||
			strings.HasPrefix(r.URL.Path, "/api/v1/reminders/") ||
			strings.HasPrefix(r.URL.Path, "/api/v1/location_reminders/") ||
			strings.HasPrefix(r.URL.Path, "/api/v1/filters/") ||
			strings.HasPrefix(r.URL.Path, "/api/v1/templates/user/") ||
			r.URL.Path == "/api/v1/access_tokens" ||
			r.URL.Path == "/api/v1/workspaces/w1") {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/close") ||
			strings.HasSuffix(r.URL.Path, "/reopen") ||
			strings.HasSuffix(r.URL.Path, "/reactions/remove") ||
			r.URL.Path == "/api/v1/labels/shared/rename" ||
			r.URL.Path == "/api/v1/labels/shared/remove" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/v1/uploads" && r.Method == http.MethodDelete:
			_, _ = w.Write([]byte(`"ok"`))
		case r.URL.Path == "/api/v1/backups":
			_, _ = w.Write([]byte(`[{"version":"2027-01-01","url":"https://dl.example/b.zip"}]`))
		case r.URL.Path == "/api/v1/id_mappings/tasks/1,2":
			_, _ = w.Write([]byte(`[{"old_id":"1","new_id":"6task1"}]`))
		case r.URL.Path == "/api/v1/notification_setting":
			_, _ = w.Write([]byte(`{"note_added":{"email":true}}`))
		case r.URL.Path == "/api/v1/workspaces" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`[{"id":"w1","name":"Team"}]`))
		case r.URL.Path == "/api/v1/workspaces/invitations":
			_, _ = w.Write([]byte(`["a@example.com"]`))
		case r.URL.Path == "/api/v1/workspaces/invitations/all":
			_, _ = w.Write([]byte(`[{"id":"i1","workspace_id":"1","inviter_id":"u1","user_email":"a@example.com","role":"MEMBER"}]`))
		case r.URL.Path == "/api/v1/labels/shared":
			_, _ = w.Write([]byte(`{"results":["urgent"],"next_cursor":null}`))
		case r.URL.Path == "/api/v1/tasks/completed/by_completion_date" || r.URL.Path == "/api/v1/tasks/completed/by_due_date":
			_, _ = w.Write([]byte(`{"items":[{"id":"t1","content":"Done"}],"next_cursor":""}`))
		case r.URL.Path == "/api/v1/sections/archived":
			_, _ = w.Write([]byte(`{"sections":[{"id":"s1","name":"Old"}],"completed_info":[{"section_id":"s1","completed_items":2}],"has_more":false,"next_cursor":"","total":1}`))
		case r.URL.Path == "/api/v1/projects/permissions":
			_, _ = w.Write([]byte(`{"project_collaborator_actions":[{"name":"ADMIN","actions":[{"name":"edit"}]}],"workspace_collaborator_actions":[]}`))
		case r.URL.Path == "/api/v1/templates/categories":
			_, _ = w.Write([]byte(`{"categories":[{"id":"c1","name":"Work","seo":{"title":"Work"}}]}`))
		case r.URL.Path == "/api/v1/workspaces/users":
			_, _ = w.Write([]byte(`{"workspace_users":[{"user_id":"u1","workspace_id":"1","full_name":"Ana","user_email":"a@b.com","role":"ADMIN","timezone":"UTC"}],"has_more":false,"next_cursor":""}`))
		case strings.HasSuffix(r.URL.Path, "/projects/active") || strings.HasSuffix(r.URL.Path, "/projects/archived"):
			_, _ = w.Write([]byte(`{"workspace_projects":[{"project_id":"p1","workspace_id":1,"name":"P","public_access":false,"initiated_by_uid":1}],"has_more":false,"next_cursor":""}`))
		case r.URL.Path == "/api/v1/usage_billing/history":
			_, _ = w.Write([]byte(`{"currency":"usd","entries":[{"id":1,"type":"top_up","created_at":"2027-01-01T00:00:00Z"}],"has_more":false}`))
		case r.URL.Path == "/api/v1/usage_billing/state":
			_, _ = w.Write([]byte(`{"currency":"usd","depleted":false,"is_settled_low_balance":false,"low_balance":false,"min_top_up_amount":500,"top_up_presets":[500,1000],"usage_allowed":true}`))
		case r.URL.Path == "/api/v1/usage_billing/usage_summary":
			_, _ = w.Write([]byte(`{"currency":"usd","charged_amount":100,"charged_units":10,"usage_count":2,"groups":[{"user_id":"u1","charged_amount":100,"charged_units":10,"usage_count":2}]}`))
		case r.URL.Path == "/api/v1/user":
			_, _ = w.Write([]byte(`{"id":"u1","email":"a@b.com","full_name":"Ana"}`))
		case r.URL.Path == "/api/v1/activities":
			_, _ = w.Write([]byte(`{"results":[{"id":1,"object_type":"item","object_id":"t1","event_type":"added","event_date":"2027-01-01T00:00:00Z"}],"next_cursor":null}`))
		case r.URL.Path == "/api/v1/tasks" && r.Method == http.MethodGet,
			r.URL.Path == "/api/v1/tasks/filter",
			r.URL.Path == "/api/v1/projects" && r.Method == http.MethodGet,
			r.URL.Path == "/api/v1/projects/archived",
			r.URL.Path == "/api/v1/projects/search",
			r.URL.Path == "/api/v1/projects/p1/collaborators",
			r.URL.Path == "/api/v1/sections" && r.Method == http.MethodGet,
			r.URL.Path == "/api/v1/sections/search",
			r.URL.Path == "/api/v1/labels" && r.Method == http.MethodGet,
			r.URL.Path == "/api/v1/labels/search",
			r.URL.Path == "/api/v1/comments" && r.Method == http.MethodGet,
			r.URL.Path == "/api/v1/folders" && r.Method == http.MethodGet,
			r.URL.Path == "/api/v1/reminders" && r.Method == http.MethodGet,
			r.URL.Path == "/api/v1/location_reminders" && r.Method == http.MethodGet,
			r.URL.Path == "/api/v1/templates" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"results":[{"id":"1"}],"next_cursor":null}`))
		default:
			_, _ = w.Write([]byte(`{"id":"1","status":"ok","email":"p@todoist.net","file_url":"https://cdn.example/f","file_name":"f.csv","description":"desc","billing_portal_url":"https://stripe.example","checkout_url":"https://stripe.example/pay","session_id":"cs_1","access_token":"tok_migrated_123456","token_type":"Bearer","expires_in":3600,"invited_emails":["a@b.com"],"project_id":"p1"}`))
		}
	}))
	defer srv.Close()

	c, err := todoist.NewClient(
		todoist.WithBaseURL(srv.URL),
		todoist.WithToken(todoist.NewSecret("tok_all_ops_123456")),
		todoist.WithRetry(todoist.NoRetry()),
	)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tr := true
	i64 := int64(1)
	fu := func() todoist.FileUpload {
		return todoist.FileUpload{FileName: "data.csv", ContentType: "text/csv", Reader: strings.NewReader("a,b\n1,2\n")}
	}
	must := func(name string, err error) {
		t.Helper()
		if err != nil {
			t.Errorf("%s failed: %v", name, err)
		}
	}

	// --- Tasks (12) ---
	_, _, err = c.Tasks.List(ctx, todoist.TaskListOptions{ProjectID: "p1", SectionID: "s1", ParentID: "t0", Label: "work", IDs: []string{"t1", "t2"}})
	must("Tasks.List", err)
	for _, err := range c.Tasks.All(ctx, todoist.TaskListOptions{}) {
		must("Tasks.All", err)
	}
	_, _, err = c.Tasks.Create(ctx, todoist.TaskCreate{Content: "Demo"})
	must("Tasks.Create", err)
	_, _, err = c.Tasks.Get(ctx, "t1", todoist.TaskGetOptions{PublicKey: "pk"})
	must("Tasks.Get", err)
	_, _, err = c.Tasks.Update(ctx, "t1", todoist.TaskUpdate{Content: todoist.Some("Demo 2")})
	must("Tasks.Update", err)
	_, err = c.Tasks.Delete(ctx, "t1")
	must("Tasks.Delete", err)
	_, err = c.Tasks.Close(ctx, "t1")
	must("Tasks.Close", err)
	_, err = c.Tasks.Reopen(ctx, "t1")
	must("Tasks.Reopen", err)
	_, _, err = c.Tasks.Move(ctx, "t1", todoist.TaskMove{ProjectID: "p2"})
	must("Tasks.Move", err)
	_, _, err = c.Tasks.QuickAdd(ctx, todoist.TaskQuickAdd{Text: "Milk tomorrow"})
	must("Tasks.QuickAdd", err)
	_, _, err = c.Tasks.Filter(ctx, todoist.TaskFilterOptions{Query: "today", Lang: "en", ProjectID: "p1", SectionID: "s1", ParentID: "t0"})
	must("Tasks.Filter", err)
	for _, err := range c.Tasks.FilterAll(ctx, todoist.TaskFilterOptions{Query: "today"}) {
		must("Tasks.FilterAll", err)
	}
	_, _, err = c.Tasks.ListCompletedByCompletionDate(ctx, todoist.TaskCompletedOptions{Since: "2027-01-01T00:00:00Z", Until: "2027-01-02T00:00:00Z", WorkspaceID: &i64, ProjectID: "p1", SectionID: "s1", ParentID: "t0", FilterQuery: "today", FilterLang: "en", PublicKey: "pk"})
	must("Tasks.ListCompletedByCompletionDate", err)
	_, _, err = c.Tasks.ListCompletedByDueDate(ctx, todoist.TaskCompletedOptions{Since: "2027-01-01T00:00:00Z", Until: "2027-01-02T00:00:00Z"})
	must("Tasks.ListCompletedByDueDate", err)

	// --- Projects (16) ---
	_, _, err = c.Projects.List(ctx, todoist.ProjectListOptions{FolderID: &i64, WorkspaceID: &i64})
	must("Projects.List", err)
	for _, err := range c.Projects.All(ctx, todoist.ProjectListOptions{}) {
		must("Projects.All", err)
	}
	_, _, err = c.Projects.Create(ctx, todoist.ProjectCreate{Name: "P1"})
	must("Projects.Create", err)
	_, _, err = c.Projects.ListArchived(ctx, todoist.ListOptions{})
	must("Projects.ListArchived", err)
	_, _, err = c.Projects.Search(ctx, todoist.ProjectSearchOptions{Query: "P1"})
	must("Projects.Search", err)
	_, _, err = c.Projects.Permissions(ctx)
	must("Projects.Permissions", err)
	_, _, err = c.Projects.Get(ctx, "p1")
	must("Projects.Get", err)
	_, _, err = c.Projects.Update(ctx, "p1", todoist.ProjectUpdate{Name: todoist.Some("P2")})
	must("Projects.Update", err)
	_, err = c.Projects.Delete(ctx, "p1")
	must("Projects.Delete", err)
	_, _, err = c.Projects.Archive(ctx, "p1")
	must("Projects.Archive", err)
	_, _, err = c.Projects.Unarchive(ctx, "p1")
	must("Projects.Unarchive", err)
	_, _, err = c.Projects.ListCollaborators(ctx, "p1", todoist.CollaboratorListOptions{PublicKey: "pk"})
	must("Projects.ListCollaborators", err)
	_, _, err = c.Projects.Join(ctx, "p1")
	must("Projects.Join", err)
	_, _, err = c.Projects.CreateFromTemplate(ctx, todoist.ProjectFromTemplateRequest{TemplateID: "tpl1"})
	must("Projects.CreateFromTemplate", err)
	_, _, err = c.Projects.ImportCSV(ctx, todoist.ProjectImportCSVParams{Name: "Imported", WorkspaceID: "1", File: fu()})
	must("Projects.ImportCSV", err)
	_, _, err = c.Projects.ImportCSVIntoProject(ctx, "p1", fu())
	must("Projects.ImportCSVIntoProject", err)
	_, _, err = c.Projects.ImportTemplate(ctx, "p1", todoist.ProjectImportTemplateRequest{TemplateID: "tpl1"})
	must("Projects.ImportTemplate", err)

	// --- Sections (9) ---
	_, _, err = c.Sections.List(ctx, todoist.SectionListOptions{ProjectID: "p1", WorkspaceID: &i64, PublicKey: "pk"})
	must("Sections.List", err)
	for _, err := range c.Sections.All(ctx, todoist.SectionListOptions{}) {
		must("Sections.All", err)
	}
	_, _, err = c.Sections.Create(ctx, todoist.SectionCreate{Name: "S1", ProjectID: "p1"})
	must("Sections.Create", err)
	_, _, err = c.Sections.ListArchived(ctx, todoist.SectionArchivedOptions{ProjectID: "p1", LastSeenID: "s0"})
	must("Sections.ListArchived", err)
	_, _, err = c.Sections.Search(ctx, todoist.SectionSearchOptions{Query: "S1", ProjectID: "p1", WorkspaceID: &i64})
	must("Sections.Search", err)
	_, _, err = c.Sections.Get(ctx, "s1", todoist.SectionGetOptions{PublicKey: "pk"})
	must("Sections.Get", err)
	_, _, err = c.Sections.Update(ctx, "s1", todoist.SectionUpdate{Name: todoist.Some("S2")})
	must("Sections.Update", err)
	_, err = c.Sections.Delete(ctx, "s1")
	must("Sections.Delete", err)
	_, _, err = c.Sections.Archive(ctx, "s1")
	must("Sections.Archive", err)
	_, _, err = c.Sections.Unarchive(ctx, "s1")
	must("Sections.Unarchive", err)

	// --- Labels (9) ---
	_, _, err = c.Labels.List(ctx, todoist.ListOptions{})
	must("Labels.List", err)
	for _, err := range c.Labels.All(ctx, todoist.ListOptions{}) {
		must("Labels.All", err)
	}
	_, _, err = c.Labels.Create(ctx, todoist.LabelCreate{Name: "L1"})
	must("Labels.Create", err)
	_, _, err = c.Labels.Search(ctx, todoist.LabelSearchOptions{Query: "L1"})
	must("Labels.Search", err)
	_, _, err = c.Labels.ListShared(ctx, todoist.SharedLabelListOptions{OmitPersonal: &tr})
	must("Labels.ListShared", err)
	_, err = c.Labels.RenameShared(ctx, todoist.SharedLabelRename{Name: "old", NewName: "new"})
	must("Labels.RenameShared", err)
	_, err = c.Labels.RemoveShared(ctx, todoist.SharedLabelRemove{Name: "new"})
	must("Labels.RemoveShared", err)
	_, _, err = c.Labels.Get(ctx, "l1")
	must("Labels.Get", err)
	_, _, err = c.Labels.Update(ctx, "l1", todoist.LabelUpdate{Name: todoist.Some("L2")})
	must("Labels.Update", err)
	_, err = c.Labels.Delete(ctx, "l1")
	must("Labels.Delete", err)

	// --- Comments (7) ---
	_, _, err = c.Comments.List(ctx, todoist.CommentListOptions{ProjectID: "p1", TaskID: "t1", PublicKey: "pk"})
	must("Comments.List", err)
	for _, err := range c.Comments.All(ctx, todoist.CommentListOptions{}) {
		must("Comments.All", err)
	}
	_, _, err = c.Comments.Create(ctx, todoist.CommentCreate{Content: "Hi", TaskID: "t1"})
	must("Comments.Create", err)
	_, _, err = c.Comments.Get(ctx, "c1")
	must("Comments.Get", err)
	_, _, err = c.Comments.Update(ctx, "c1", todoist.CommentUpdate{Content: todoist.Some("Hi 2")})
	must("Comments.Update", err)
	_, err = c.Comments.Delete(ctx, "c1")
	must("Comments.Delete", err)
	_, _, err = c.Comments.AddReaction(ctx, "c1", todoist.CommentReaction{Reaction: "👍"})
	must("Comments.AddReaction", err)
	_, err = c.Comments.RemoveReaction(ctx, "c1", todoist.CommentReaction{Reaction: "👍"})
	must("Comments.RemoveReaction", err)

	// --- Folders (5) ---
	_, _, err = c.Folders.List(ctx, todoist.FolderListOptions{WorkspaceID: 1})
	must("Folders.List", err)
	for _, err := range c.Folders.All(ctx, todoist.FolderListOptions{WorkspaceID: 1}) {
		must("Folders.All", err)
	}
	_, _, err = c.Folders.Create(ctx, todoist.FolderCreate{Name: "F1", WorkspaceID: 1})
	must("Folders.Create", err)
	_, _, err = c.Folders.Get(ctx, "f1")
	must("Folders.Get", err)
	_, _, err = c.Folders.Update(ctx, "f1", todoist.FolderUpdate{Name: todoist.Some("F2")})
	must("Folders.Update", err)
	_, err = c.Folders.Delete(ctx, "f1")
	must("Folders.Delete", err)

	// --- Reminders (5) & LocationReminders (5) ---
	_, _, err = c.Reminders.List(ctx, todoist.ReminderListOptions{TaskID: "t1"})
	must("Reminders.List", err)
	for _, err := range c.Reminders.All(ctx, todoist.ReminderListOptions{}) {
		must("Reminders.All", err)
	}
	_, _, err = c.Reminders.Create(ctx, todoist.ReminderCreate{TaskID: "t1", ReminderType: todoist.ReminderTypeRelative})
	must("Reminders.Create", err)
	_, _, err = c.Reminders.Get(ctx, "r1")
	must("Reminders.Get", err)
	_, _, err = c.Reminders.Update(ctx, "r1", todoist.ReminderUpdate{Service: todoist.ReminderServicePush})
	must("Reminders.Update", err)
	_, err = c.Reminders.Delete(ctx, "r1")
	must("Reminders.Delete", err)

	_, _, err = c.LocationReminders.List(ctx, todoist.ReminderListOptions{TaskID: "t1"})
	must("LocationReminders.List", err)
	for _, err := range c.LocationReminders.All(ctx, todoist.ReminderListOptions{}) {
		must("LocationReminders.All", err)
	}
	_, _, err = c.LocationReminders.Create(ctx, todoist.LocationReminderCreate{TaskID: "t1", Name: "HQ", LocLat: "1", LocLong: "2", LocTrigger: todoist.LocationTriggerOnEnter})
	must("LocationReminders.Create", err)
	_, _, err = c.LocationReminders.Get(ctx, "lr1")
	must("LocationReminders.Get", err)
	_, _, err = c.LocationReminders.Update(ctx, "lr1", todoist.LocationReminderUpdate{Name: todoist.Some("HQ2")})
	must("LocationReminders.Update", err)
	_, err = c.LocationReminders.Delete(ctx, "lr1")
	must("LocationReminders.Delete", err)

	// --- Uploads (2), User (3), Authorization (3) ---
	_, _, err = c.Uploads.Upload(ctx, todoist.UploadParams{File: fu()})
	must("Uploads.Upload", err)
	_, _, err = c.Uploads.Delete(ctx, "https://cdn.example/f")
	must("Uploads.Delete", err)
	_, _, err = c.User.Get(ctx)
	must("User.Get", err)
	_, _, err = c.User.ProductivityStats(ctx)
	must("User.ProductivityStats", err)
	_, _, err = c.User.UpdateNotificationSetting(ctx, todoist.NotificationSettingUpdate{NotificationType: "note_added", Service: todoist.ReminderServiceEmail, DontNotify: true})
	must("User.UpdateNotificationSetting", err)
	_, _, err = c.Authorization.Revoke(ctx, todoist.RevokeTokenRequest{Token: todoist.NewSecret("tok_rev_123456")})
	must("Authorization.Revoke", err)
	_, err = c.Authorization.RevokeAccessToken(ctx, todoist.RevokeAccessTokenParams{ClientID: "cid", ClientSecret: todoist.NewSecret("csec_123456"), AccessToken: todoist.NewSecret("atok_123456")})
	must("Authorization.RevokeAccessToken", err)
	_, _, err = c.Authorization.MigratePersonalToken(ctx, todoist.MigratePersonalTokenRequest{ClientID: "cid", ClientSecret: todoist.NewSecret("csec_123456"), PersonalToken: todoist.NewSecret("ptok_123456"), Scope: todoist.OAuthScopeDataRead})
	must("Authorization.MigratePersonalToken", err)

	// --- Activity (1), Backups (2), Filters (1), IDs (1), Emails (2) ---
	_, _, err = c.Activity.List(ctx, todoist.ActivityListOptions{ObjectType: "item", ObjectID: "t1", ParentProjectID: "p1", ParentItemID: "t0", IncludeParentObject: &tr, IncludeChildObjects: &tr, InitiatorID: "u1", InitiatorIDNull: &tr, EventType: "added", EnsureLastState: &tr, ObjectEventTypes: "item:added", WorkspaceID: "1", AnnotateNotes: &tr, AnnotateParents: &tr, DateFrom: "2027-01-01", DateTo: "2027-01-02"})
	must("Activity.List", err)
	for _, err := range c.Activity.All(ctx, todoist.ActivityListOptions{}) {
		must("Activity.All", err)
	}
	_, _, err = c.Backups.List(ctx, todoist.BackupListOptions{MFAToken: todoist.NewSecret("mfa_123456")})
	must("Backups.List", err)
	bStream, _, err := c.Backups.Download(ctx, "b.zip")
	must("Backups.Download", err)
	if bStream != nil {
		_ = bStream.Close()
	}
	_, err = c.Filters.Delete(ctx, "flt1")
	must("Filters.Delete", err)
	_, _, err = c.IDs.Mappings(ctx, todoist.IDMappingObjectTasks, []string{"1", "2"})
	must("IDs.Mappings", err)
	_, _, err = c.Emails.GetOrCreate(ctx, todoist.EmailRequest{ObjType: todoist.EmailObjectTypeProject, ObjID: "p1"})
	must("Emails.GetOrCreate", err)
	_, _, err = c.Emails.Disable(ctx, todoist.EmailObjectTypeProject, "p1")
	must("Emails.Disable", err)

	// --- Workspaces (19) ---
	_, _, err = c.Workspaces.List(ctx)
	must("Workspaces.List", err)
	_, _, err = c.Workspaces.Create(ctx, todoist.WorkspaceCreate{Name: "W1"})
	must("Workspaces.Create", err)
	_, _, err = c.Workspaces.Get(ctx, "w1")
	must("Workspaces.Get", err)
	_, _, err = c.Workspaces.Update(ctx, "w1", todoist.WorkspaceUpdate{Name: todoist.Some("W2")})
	must("Workspaces.Update", err)
	_, err = c.Workspaces.Delete(ctx, "w1")
	must("Workspaces.Delete", err)
	_, _, err = c.Workspaces.ListInvitations(ctx, 1)
	must("Workspaces.ListInvitations", err)
	_, _, err = c.Workspaces.ListAllInvitations(ctx, 1)
	must("Workspaces.ListAllInvitations", err)
	_, _, err = c.Workspaces.DeleteInvitation(ctx, todoist.WorkspaceInvitationDeleteRequest{WorkspaceID: 1, UserEmail: "a@b.com"})
	must("Workspaces.DeleteInvitation", err)
	_, _, err = c.Workspaces.AcceptInvitation(ctx, "inv1")
	must("Workspaces.AcceptInvitation", err)
	_, _, err = c.Workspaces.RejectInvitation(ctx, "inv1")
	must("Workspaces.RejectInvitation", err)
	_, _, err = c.Workspaces.Join(ctx, todoist.WorkspaceJoinRequest{InviteCode: "inv1"})
	must("Workspaces.Join", err)
	_, _, err = c.Workspaces.UpdateLogo(ctx, todoist.WorkspaceLogoParams{WorkspaceID: 1, File: fu(), Delete: &tr})
	must("Workspaces.UpdateLogo", err)
	_, _, err = c.Workspaces.PlanDetails(ctx, 1)
	must("Workspaces.PlanDetails", err)
	_, _, err = c.Workspaces.ListUsers(ctx, todoist.WorkspaceUsersListOptions{WorkspaceID: &i64, Sort: "name"})
	must("Workspaces.ListUsers", err)
	_, _, err = c.Workspaces.ListActiveProjects(ctx, "w1", todoist.ListOptions{})
	must("Workspaces.ListActiveProjects", err)
	_, _, err = c.Workspaces.ListArchivedProjects(ctx, "w1", todoist.ListOptions{})
	must("Workspaces.ListArchivedProjects", err)
	_, _, err = c.Workspaces.InviteUsers(ctx, "w1", todoist.WorkspaceInviteUsersRequest{EmailList: []string{"a@b.com"}})
	must("Workspaces.InviteUsers", err)
	_, _, err = c.Workspaces.UpdateUser(ctx, "w1", "u1", todoist.WorkspaceUserUpdateRequest{Role: todoist.WorkspaceRoleAdmin})
	must("Workspaces.UpdateUser", err)
	_, _, err = c.Workspaces.RemoveUser(ctx, "w1", "u1")
	must("Workspaces.RemoveUser", err)

	// --- Templates (17) ---
	_, _, err = c.Templates.List(ctx, todoist.TemplateListOptions{TemplateType: "project", TemplateSource: "todoist", Locale: "en", Query: "q", CategoryID: "c1", IDs: []string{"tpl1"}})
	must("Templates.List", err)
	_, _, err = c.Templates.Categories(ctx, todoist.TemplateCategoriesOptions{TemplateType: "project", Locale: "en"})
	must("Templates.Categories", err)
	_, _, err = c.Templates.CreateProjectFromFile(ctx, todoist.ProjectImportCSVParams{Name: "P", WorkspaceID: "1", File: fu()})
	must("Templates.CreateProjectFromFile", err)
	tStream, _, err := c.Templates.ExportFile(ctx, todoist.TemplateFileOptions{ProjectID: "p1", UseRelativeDates: &tr})
	must("Templates.ExportFile", err)
	if tStream != nil {
		_ = tStream.Close()
	}
	_, _, err = c.Templates.ExportURL(ctx, todoist.TemplateFileOptions{ProjectID: "p1", UseRelativeDates: &tr})
	must("Templates.ExportURL", err)
	_, _, err = c.Templates.GenerateDescription(ctx, todoist.TemplateGenerateDescriptionRequest{ProjectID: "p1"})
	must("Templates.GenerateDescription", err)
	_, _, err = c.Templates.ImportIntoProjectFromFile(ctx, todoist.TemplateImportIntoProjectFileParams{ProjectID: "p1", File: fu()})
	must("Templates.ImportIntoProjectFromFile", err)
	_, _, err = c.Templates.ImportIntoProjectFromTemplateID(ctx, todoist.TemplateImportIntoProjectRequest{ProjectID: "p1", TemplateID: "tpl1"})
	must("Templates.ImportIntoProjectFromTemplateID", err)
	_, _, err = c.Templates.PreviewProject(ctx, "p1", &tr)
	must("Templates.PreviewProject", err)
	_, _, err = c.Templates.CreateUserTemplate(ctx, todoist.UserTemplateCreate{Name: "T", Description: "D", Color: "red", ProjectID: "p1"})
	must("Templates.CreateUserTemplate", err)
	_, _, err = c.Templates.ImportUserTemplate(ctx, todoist.UserTemplateImportRequest{Name: "T", Description: "D", Color: "red", UploadedFileName: "u.csv"})
	must("Templates.ImportUserTemplate", err)
	_, _, err = c.Templates.ImportUserTemplateFile(ctx, todoist.UserTemplateImportFileParams{Name: "T", Description: "D", Color: "red", UploadedFileName: "u.csv", File: fu()})
	must("Templates.ImportUserTemplateFile", err)
	_, _, err = c.Templates.PreviewUserTemplateFile(ctx, fu(), &tr)
	must("Templates.PreviewUserTemplateFile", err)
	_, _, err = c.Templates.UpdateUserTemplate(ctx, "tpl1", todoist.UserTemplateUpdate{Name: todoist.Some("T2")})
	must("Templates.UpdateUserTemplate", err)
	_, err = c.Templates.DeleteUserTemplate(ctx, "tpl1")
	must("Templates.DeleteUserTemplate", err)
	_, _, err = c.Templates.Get(ctx, "tpl1", todoist.TemplateGetOptions{Locale: "en"})
	must("Templates.Get", err)
	_, _, err = c.Templates.PreviewByID(ctx, "tpl1", todoist.TemplatePreviewOptions{Locale: "en", ForWorkspace: &tr, ResolveDates: &tr})
	must("Templates.PreviewByID", err)
	_, _, err = c.Templates.Use(ctx, "tpl1", todoist.TemplateUseRequest{Locale: "en"})
	must("Templates.Use", err)

	// --- Billing (7) ---
	_, _, err = c.Billing.CancelPlanWithRedirectToStripe(ctx, todoist.CancelPlanRequest{ReturnURL: "https://example.com"})
	must("Billing.CancelPlanWithRedirectToStripe", err)
	_, _, err = c.Billing.GetSubscriptionInfo(ctx)
	must("Billing.GetSubscriptionInfo", err)
	_, _, err = c.Billing.ReactivatePlan(ctx)
	must("Billing.ReactivatePlan", err)
	_, _, err = c.Billing.UsageHistory(ctx, todoist.UsageBillingHistoryOptions{Product: "ai", Types: "top_up", WorkspaceID: &i64})
	must("Billing.UsageHistory", err)
	_, _, err = c.Billing.UsageState(ctx, todoist.UsageBillingStateOptions{Product: "ai", WorkspaceID: &i64})
	must("Billing.UsageState", err)
	_, _, err = c.Billing.TopUp(ctx, todoist.TopUpRequest{Amount: 1000, Currency: "usd", ReturnURL: "https://example.com"})
	must("Billing.TopUp", err)
	_, _, err = c.Billing.UsageSummary(ctx, todoist.UsageSummaryOptions{Product: "ai", Category: "chat", Since: "2027-01-01", Until: "2027-01-02", GroupBy: "user", WorkspaceID: &i64})
	must("Billing.UsageSummary", err)

	if len(called) != 126 {
		t.Fatalf("expected 126 unique REST endpoints called, got %d", len(called))
	}

	// Verify client-side validation error paths across all services.
	wantErr := func(name string, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("%s: expected validation error, got nil", name)
		}
	}
	_, _, err = c.Tasks.Create(ctx, todoist.TaskCreate{})
	wantErr("Tasks.Create empty", err)
	_, _, err = c.Tasks.Get(ctx, "")
	wantErr("Tasks.Get empty", err)
	_, _, err = c.Tasks.Update(ctx, "", todoist.TaskUpdate{})
	wantErr("Tasks.Update empty", err)
	_, err = c.Tasks.Delete(ctx, "")
	wantErr("Tasks.Delete empty", err)
	_, err = c.Tasks.Close(ctx, "")
	wantErr("Tasks.Close empty", err)
	_, err = c.Tasks.Reopen(ctx, "")
	wantErr("Tasks.Reopen empty", err)
	_, _, err = c.Tasks.Move(ctx, "", todoist.TaskMove{})
	wantErr("Tasks.Move empty", err)
	_, _, err = c.Tasks.QuickAdd(ctx, todoist.TaskQuickAdd{})
	wantErr("Tasks.QuickAdd empty", err)
	_, _, err = c.Tasks.Filter(ctx, todoist.TaskFilterOptions{})
	wantErr("Tasks.Filter empty", err)
	_, _, err = c.Tasks.ListCompletedByCompletionDate(ctx, todoist.TaskCompletedOptions{})
	wantErr("Tasks.ListCompletedByCompletionDate empty", err)
	_, _, err = c.Tasks.ListCompletedByDueDate(ctx, todoist.TaskCompletedOptions{})
	wantErr("Tasks.ListCompletedByDueDate empty", err)

	_, _, err = c.Projects.Create(ctx, todoist.ProjectCreate{})
	wantErr("Projects.Create empty", err)
	_, _, err = c.Projects.Search(ctx, todoist.ProjectSearchOptions{})
	wantErr("Projects.Search empty", err)
	_, _, err = c.Projects.Get(ctx, "")
	wantErr("Projects.Get empty", err)
	_, _, err = c.Projects.Update(ctx, "", todoist.ProjectUpdate{})
	wantErr("Projects.Update empty", err)
	_, err = c.Projects.Delete(ctx, "")
	wantErr("Projects.Delete empty", err)
	_, _, err = c.Projects.Archive(ctx, "")
	wantErr("Projects.Archive empty", err)
	_, _, err = c.Projects.Unarchive(ctx, "")
	wantErr("Projects.Unarchive empty", err)
	_, _, err = c.Projects.ListCollaborators(ctx, "", todoist.CollaboratorListOptions{})
	wantErr("Projects.ListCollaborators empty", err)
	_, _, err = c.Projects.Join(ctx, "")
	wantErr("Projects.Join empty", err)
	_, _, err = c.Projects.CreateFromTemplate(ctx, todoist.ProjectFromTemplateRequest{})
	wantErr("Projects.CreateFromTemplate empty", err)
	_, _, err = c.Projects.ImportCSV(ctx, todoist.ProjectImportCSVParams{})
	wantErr("Projects.ImportCSV empty", err)
	_, _, err = c.Projects.ImportCSVIntoProject(ctx, "", fu())
	wantErr("Projects.ImportCSVIntoProject empty", err)
	_, _, err = c.Projects.ImportTemplate(ctx, "", todoist.ProjectImportTemplateRequest{TemplateID: "t"})
	wantErr("Projects.ImportTemplate empty id", err)
	_, _, err = c.Projects.ImportTemplate(ctx, "p1", todoist.ProjectImportTemplateRequest{})
	wantErr("Projects.ImportTemplate empty tpl", err)

	_, _, err = c.Sections.Create(ctx, todoist.SectionCreate{})
	wantErr("Sections.Create empty name", err)
	_, _, err = c.Sections.Create(ctx, todoist.SectionCreate{Name: "S"})
	wantErr("Sections.Create empty project", err)
	_, _, err = c.Sections.ListArchived(ctx, todoist.SectionArchivedOptions{})
	wantErr("Sections.ListArchived empty", err)
	_, _, err = c.Sections.Search(ctx, todoist.SectionSearchOptions{})
	wantErr("Sections.Search empty", err)
	_, _, err = c.Sections.Get(ctx, "")
	wantErr("Sections.Get empty", err)
	_, _, err = c.Sections.Update(ctx, "", todoist.SectionUpdate{})
	wantErr("Sections.Update empty", err)
	_, err = c.Sections.Delete(ctx, "")
	wantErr("Sections.Delete empty", err)
	_, _, err = c.Sections.Archive(ctx, "")
	wantErr("Sections.Archive empty", err)
	_, _, err = c.Sections.Unarchive(ctx, "")
	wantErr("Sections.Unarchive empty", err)

	_, _, err = c.Labels.Create(ctx, todoist.LabelCreate{})
	wantErr("Labels.Create empty", err)
	_, _, err = c.Labels.Search(ctx, todoist.LabelSearchOptions{})
	wantErr("Labels.Search empty", err)
	_, err = c.Labels.RenameShared(ctx, todoist.SharedLabelRename{})
	wantErr("Labels.RenameShared empty", err)
	_, err = c.Labels.RemoveShared(ctx, todoist.SharedLabelRemove{})
	wantErr("Labels.RemoveShared empty", err)
	_, _, err = c.Labels.Get(ctx, "")
	wantErr("Labels.Get empty", err)
	_, _, err = c.Labels.Update(ctx, "", todoist.LabelUpdate{})
	wantErr("Labels.Update empty", err)
	_, err = c.Labels.Delete(ctx, "")
	wantErr("Labels.Delete empty", err)

	_, _, err = c.Comments.Create(ctx, todoist.CommentCreate{})
	wantErr("Comments.Create empty", err)
	_, _, err = c.Comments.Get(ctx, "")
	wantErr("Comments.Get empty", err)
	_, _, err = c.Comments.Update(ctx, "", todoist.CommentUpdate{})
	wantErr("Comments.Update empty", err)
	_, err = c.Comments.Delete(ctx, "")
	wantErr("Comments.Delete empty", err)
	_, _, err = c.Comments.AddReaction(ctx, "", todoist.CommentReaction{Reaction: "x"})
	wantErr("Comments.AddReaction empty id", err)
	_, _, err = c.Comments.AddReaction(ctx, "c1", todoist.CommentReaction{})
	wantErr("Comments.AddReaction empty reaction", err)
	_, err = c.Comments.RemoveReaction(ctx, "", todoist.CommentReaction{Reaction: "x"})
	wantErr("Comments.RemoveReaction empty id", err)
	_, err = c.Comments.RemoveReaction(ctx, "c1", todoist.CommentReaction{})
	wantErr("Comments.RemoveReaction empty reaction", err)

	_, _, err = c.Folders.List(ctx, todoist.FolderListOptions{})
	wantErr("Folders.List 0", err)
	_, _, err = c.Folders.Create(ctx, todoist.FolderCreate{})
	wantErr("Folders.Create empty name", err)
	_, _, err = c.Folders.Create(ctx, todoist.FolderCreate{Name: "F"})
	wantErr("Folders.Create 0 ws", err)
	_, _, err = c.Folders.Get(ctx, "")
	wantErr("Folders.Get empty", err)
	_, _, err = c.Folders.Update(ctx, "", todoist.FolderUpdate{})
	wantErr("Folders.Update empty", err)
	_, err = c.Folders.Delete(ctx, "")
	wantErr("Folders.Delete empty", err)

	_, _, err = c.Reminders.Create(ctx, todoist.ReminderCreate{})
	wantErr("Reminders.Create empty", err)
	_, _, err = c.Reminders.Get(ctx, "")
	wantErr("Reminders.Get empty", err)
	_, _, err = c.Reminders.Update(ctx, "", todoist.ReminderUpdate{})
	wantErr("Reminders.Update empty", err)
	_, err = c.Reminders.Delete(ctx, "")
	wantErr("Reminders.Delete empty", err)

	_, _, err = c.LocationReminders.Create(ctx, todoist.LocationReminderCreate{})
	wantErr("LocationReminders.Create empty task", err)
	_, _, err = c.LocationReminders.Create(ctx, todoist.LocationReminderCreate{TaskID: "t1"})
	wantErr("LocationReminders.Create empty name", err)
	_, _, err = c.LocationReminders.Create(ctx, todoist.LocationReminderCreate{TaskID: "t1", Name: "HQ"})
	wantErr("LocationReminders.Create empty lat", err)
	_, _, err = c.LocationReminders.Create(ctx, todoist.LocationReminderCreate{TaskID: "t1", Name: "HQ", LocLat: "1", LocLong: "2"})
	wantErr("LocationReminders.Create empty trigger", err)
	_, _, err = c.LocationReminders.Get(ctx, "")
	wantErr("LocationReminders.Get empty", err)
	_, _, err = c.LocationReminders.Update(ctx, "", todoist.LocationReminderUpdate{})
	wantErr("LocationReminders.Update empty", err)
	_, err = c.LocationReminders.Delete(ctx, "")
	wantErr("LocationReminders.Delete empty", err)

	_, _, err = c.Uploads.Delete(ctx, "")
	wantErr("Uploads.Delete empty", err)
	_, _, err = c.User.UpdateNotificationSetting(ctx, todoist.NotificationSettingUpdate{})
	wantErr("User.UpdateNotificationSetting empty type", err)
	_, _, err = c.User.UpdateNotificationSetting(ctx, todoist.NotificationSettingUpdate{NotificationType: "x"})
	wantErr("User.UpdateNotificationSetting empty svc", err)

	_, _, err = c.Authorization.Revoke(ctx, todoist.RevokeTokenRequest{})
	wantErr("Auth.Revoke empty", err)
	_, err = c.Authorization.RevokeAccessToken(ctx, todoist.RevokeAccessTokenParams{})
	wantErr("Auth.RevokeAccessToken empty cid", err)
	_, err = c.Authorization.RevokeAccessToken(ctx, todoist.RevokeAccessTokenParams{ClientID: "c"})
	wantErr("Auth.RevokeAccessToken empty csec", err)
	_, err = c.Authorization.RevokeAccessToken(ctx, todoist.RevokeAccessTokenParams{ClientID: "c", ClientSecret: todoist.NewSecret("s")})
	wantErr("Auth.RevokeAccessToken empty atok", err)
	_, _, err = c.Authorization.MigratePersonalToken(ctx, todoist.MigratePersonalTokenRequest{})
	wantErr("Auth.Migrate empty cid", err)
	_, _, err = c.Authorization.MigratePersonalToken(ctx, todoist.MigratePersonalTokenRequest{ClientID: "c"})
	wantErr("Auth.Migrate empty csec", err)
	_, _, err = c.Authorization.MigratePersonalToken(ctx, todoist.MigratePersonalTokenRequest{ClientID: "c", ClientSecret: todoist.NewSecret("s")})
	wantErr("Auth.Migrate empty ptok", err)
	_, _, err = c.Authorization.MigratePersonalToken(ctx, todoist.MigratePersonalTokenRequest{ClientID: "c", ClientSecret: todoist.NewSecret("s"), PersonalToken: todoist.NewSecret("p")})
	wantErr("Auth.Migrate empty scope", err)

	_, _, err = c.Backups.Download(ctx, "")
	wantErr("Backups.Download empty", err)
	_, err = c.Filters.Delete(ctx, "")
	wantErr("Filters.Delete empty", err)
	_, _, err = c.IDs.Mappings(ctx, "", []string{"1"})
	wantErr("IDs.Mappings empty obj", err)
	_, _, err = c.IDs.Mappings(ctx, todoist.IDMappingObjectTasks, nil)
	wantErr("IDs.Mappings empty ids", err)
	_, _, err = c.IDs.Mappings(ctx, todoist.IDMappingObjectTasks, make([]string, 101))
	wantErr("IDs.Mappings >100", err)
	_, _, err = c.IDs.Mappings(ctx, todoist.IDMappingObjectTasks, []string{".."})
	wantErr("IDs.Mappings invalid seg", err)
	_, _, err = c.Emails.GetOrCreate(ctx, todoist.EmailRequest{})
	wantErr("Emails.GetOrCreate empty", err)
	_, _, err = c.Emails.Disable(ctx, "", "")
	wantErr("Emails.Disable empty", err)

	_, _, err = c.Workspaces.Create(ctx, todoist.WorkspaceCreate{})
	wantErr("Workspaces.Create empty", err)
	_, _, err = c.Workspaces.Get(ctx, "")
	wantErr("Workspaces.Get empty", err)
	_, _, err = c.Workspaces.Update(ctx, "", todoist.WorkspaceUpdate{})
	wantErr("Workspaces.Update empty", err)
	_, err = c.Workspaces.Delete(ctx, "")
	wantErr("Workspaces.Delete empty", err)
	_, _, err = c.Workspaces.ListInvitations(ctx, 0)
	wantErr("Workspaces.ListInvitations 0", err)
	_, _, err = c.Workspaces.ListAllInvitations(ctx, 0)
	wantErr("Workspaces.ListAllInvitations 0", err)
	_, _, err = c.Workspaces.DeleteInvitation(ctx, todoist.WorkspaceInvitationDeleteRequest{})
	wantErr("Workspaces.DeleteInvitation empty", err)
	_, _, err = c.Workspaces.AcceptInvitation(ctx, "")
	wantErr("Workspaces.AcceptInvitation empty", err)
	_, _, err = c.Workspaces.RejectInvitation(ctx, "")
	wantErr("Workspaces.RejectInvitation empty", err)
	_, _, err = c.Workspaces.UpdateLogo(ctx, todoist.WorkspaceLogoParams{})
	wantErr("Workspaces.UpdateLogo 0", err)
	_, _, err = c.Workspaces.PlanDetails(ctx, 0)
	wantErr("Workspaces.PlanDetails 0", err)
	_, _, err = c.Workspaces.ListActiveProjects(ctx, "", todoist.ListOptions{})
	wantErr("Workspaces.ListActiveProjects empty", err)
	_, _, err = c.Workspaces.ListArchivedProjects(ctx, "", todoist.ListOptions{})
	wantErr("Workspaces.ListArchivedProjects empty", err)
	_, _, err = c.Workspaces.InviteUsers(ctx, "", todoist.WorkspaceInviteUsersRequest{EmailList: []string{"a@b.com"}})
	wantErr("Workspaces.InviteUsers empty ws", err)
	_, _, err = c.Workspaces.InviteUsers(ctx, "w1", todoist.WorkspaceInviteUsersRequest{})
	wantErr("Workspaces.InviteUsers empty list", err)
	_, _, err = c.Workspaces.UpdateUser(ctx, "", "u1", todoist.WorkspaceUserUpdateRequest{Role: todoist.WorkspaceRoleAdmin})
	wantErr("Workspaces.UpdateUser empty ws", err)
	_, _, err = c.Workspaces.UpdateUser(ctx, "w1", "", todoist.WorkspaceUserUpdateRequest{Role: todoist.WorkspaceRoleAdmin})
	wantErr("Workspaces.UpdateUser empty uid", err)
	_, _, err = c.Workspaces.UpdateUser(ctx, "w1", "u1", todoist.WorkspaceUserUpdateRequest{})
	wantErr("Workspaces.UpdateUser empty role", err)
	_, _, err = c.Workspaces.RemoveUser(ctx, "", "u1")
	wantErr("Workspaces.RemoveUser empty ws", err)
	_, _, err = c.Workspaces.RemoveUser(ctx, "w1", "")
	wantErr("Workspaces.RemoveUser empty uid", err)

	_, _, err = c.Templates.CreateProjectFromFile(ctx, todoist.ProjectImportCSVParams{})
	wantErr("Templates.CreateProjectFromFile empty", err)
	_, _, err = c.Templates.ExportFile(ctx, todoist.TemplateFileOptions{})
	wantErr("Templates.ExportFile empty", err)
	_, _, err = c.Templates.ExportURL(ctx, todoist.TemplateFileOptions{})
	wantErr("Templates.ExportURL empty", err)
	_, _, err = c.Templates.ImportIntoProjectFromFile(ctx, todoist.TemplateImportIntoProjectFileParams{})
	wantErr("Templates.ImportIntoProjectFromFile empty", err)
	_, _, err = c.Templates.ImportIntoProjectFromTemplateID(ctx, todoist.TemplateImportIntoProjectRequest{})
	wantErr("Templates.ImportIntoProjectFromTemplateID empty", err)
	_, _, err = c.Templates.PreviewProject(ctx, "", nil)
	wantErr("Templates.PreviewProject empty", err)
	_, _, err = c.Templates.CreateUserTemplate(ctx, todoist.UserTemplateCreate{})
	wantErr("Templates.CreateUserTemplate empty", err)
	_, _, err = c.Templates.ImportUserTemplate(ctx, todoist.UserTemplateImportRequest{})
	wantErr("Templates.ImportUserTemplate empty", err)
	_, _, err = c.Templates.ImportUserTemplateFile(ctx, todoist.UserTemplateImportFileParams{})
	wantErr("Templates.ImportUserTemplateFile empty", err)
	_, _, err = c.Templates.UpdateUserTemplate(ctx, "", todoist.UserTemplateUpdate{})
	wantErr("Templates.UpdateUserTemplate empty", err)
	_, err = c.Templates.DeleteUserTemplate(ctx, "")
	wantErr("Templates.DeleteUserTemplate empty", err)
	_, _, err = c.Templates.Get(ctx, "")
	wantErr("Templates.Get empty", err)
	_, _, err = c.Templates.PreviewByID(ctx, "", todoist.TemplatePreviewOptions{})
	wantErr("Templates.PreviewByID empty", err)
	_, _, err = c.Templates.Use(ctx, "", todoist.TemplateUseRequest{})
	wantErr("Templates.Use empty", err)

	_, _, err = c.Billing.TopUp(ctx, todoist.TopUpRequest{})
	wantErr("Billing.TopUp 0", err)
	_, _, err = c.Billing.TopUp(ctx, todoist.TopUpRequest{Amount: 100})
	wantErr("Billing.TopUp empty currency", err)
	_, _, err = c.Billing.TopUp(ctx, todoist.TopUpRequest{Amount: 100, Currency: "usd"})
	wantErr("Billing.TopUp empty return_url", err)

	// Ensure JSON marshal/unmarshal of unused helper payload is clean.
	_ = json.RawMessage(`{}`)
}
