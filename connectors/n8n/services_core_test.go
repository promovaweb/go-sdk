package n8n

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// newStubClient returns a Client backed by a local httptest server whose
// handler responds with status/body for every request, plus a slice recording
// "METHOD /path?query" strings for verification.
func newStubClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithAPIKey(NewSecret("n8n_api_test_secret_123")),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

// TestWorkflowsExecutionsCredentialsAndDataTables exercises all 57 operations
// across Workflows (24), Executions (8), Credentials (9), and DataTables (16).
func TestWorkflowsExecutionsCredentialsAndDataTables(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	boolTrue := true
	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)

	c := newStubClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-N8N-API-KEY") != "n8n_api_test_secret_123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		switch {
		case r.Method == http.MethodPut && (strings.HasSuffix(p, "/transfer")):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && (strings.HasPrefix(p, "/api/v1/data-tables/") && !strings.Contains(p, "/rows/")):
			w.WriteHeader(http.StatusNoContent)
		case strings.HasSuffix(p, "/tags"):
			_, _ = w.Write([]byte(`[{"id":"t1","name":"prod"}]`))
		case strings.HasSuffix(p, "/columns"):
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(`[{"id":"c1","name":"email","type":"string"}]`))
			} else {
				_, _ = w.Write([]byte(`{"id":"c1","name":"email","type":"string"}`))
			}
		case strings.HasSuffix(p, "/rows") && r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`{"success":true,"insertedRows":2}`))
		case strings.HasSuffix(p, "/rows/upsert") || strings.HasSuffix(p, "/rows/update") || strings.HasSuffix(p, "/rows/delete"):
			_, _ = w.Write([]byte(`true`))
		case strings.HasSuffix(p, "/rows/clear"):
			_, _ = w.Write([]byte(`{"deletedCount":5}`))
		case strings.HasSuffix(p, "/executions/stop"):
			_, _ = w.Write([]byte(`{"stopped":3}`))
		case strings.HasSuffix(p, "/dependencies"):
			_, _ = w.Write([]byte(`{"data":[{"id":"d1","name":"dep","projectId":"p1","type":"credential"}],"inaccessibleCount":0}`))
		case strings.HasSuffix(p, "/rows") && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"data":[{"id":1,"email":"a@example.com"}]}`))
		case r.Method == http.MethodGet && (p == "/api/v1/workflows" || p == "/api/v1/executions" || p == "/api/v1/credentials" || p == "/api/v1/data-tables" ||
			strings.HasSuffix(p, "/history") || strings.HasSuffix(p, "/test-runs") || strings.HasSuffix(p, "/test-cases")):
			_, _ = w.Write([]byte(`{"data":[{"id":"1","name":"item"}]}`))
		default:
			_, _ = w.Write([]byte(`{"id":"1","name":"ok","status":"OK","message":"ok"}`))
		}
	})

	// --- Workflows (24 ops) ---
	if _, _, err := c.Workflows.List(ctx, WorkflowListOptions{
		ListOptions: ListOptions{Limit: 10}, Offset: 1, Active: &boolTrue, IsArchived: &boolTrue,
		Tags: "prod", Name: "sync", ProjectID: "p1", ExcludePinnedData: &boolTrue,
		IncludeParentFolder: &boolTrue, SortBy: "name", SortOrder: "asc",
	}); err != nil {
		t.Fatalf("Workflows.List: %v", err)
	}
	for _, err := range c.Workflows.All(ctx, WorkflowListOptions{}) {
		if err != nil {
			t.Fatalf("Workflows.All: %v", err)
		}
	}
	if _, _, err := c.Workflows.Create(ctx, Workflow{Name: "W"}); err != nil {
		t.Fatalf("Workflows.Create: %v", err)
	}
	if _, _, err := c.Workflows.Get(ctx, "w1", &boolTrue); err != nil {
		t.Fatalf("Workflows.Get: %v", err)
	}
	if _, _, err := c.Workflows.Update(ctx, "w1", Workflow{Name: "W2"}, WithPublishIfActive(false)); err != nil {
		t.Fatalf("Workflows.Update: %v", err)
	}
	if _, _, err := c.Workflows.Delete(ctx, "w1"); err != nil {
		t.Fatalf("Workflows.Delete: %v", err)
	}
	if _, _, err := c.Workflows.Publish(ctx, "w1", &WorkflowPublishRequest{Name: "v1"}); err != nil {
		t.Fatalf("Workflows.Publish: %v", err)
	}
	if _, _, err := c.Workflows.Unpublish(ctx, "w1"); err != nil {
		t.Fatalf("Workflows.Unpublish: %v", err)
	}
	if _, _, err := c.Workflows.Activate(ctx, "w1", &WorkflowPublishRequest{VersionID: "v1"}); err != nil {
		t.Fatalf("Workflows.Activate: %v", err)
	}
	if _, _, err := c.Workflows.Deactivate(ctx, "w1"); err != nil {
		t.Fatalf("Workflows.Deactivate: %v", err)
	}
	if _, _, err := c.Workflows.PublicationStatus(ctx, "w1"); err != nil {
		t.Fatalf("Workflows.PublicationStatus: %v", err)
	}
	if _, _, err := c.Workflows.Archive(ctx, "w1"); err != nil {
		t.Fatalf("Workflows.Archive: %v", err)
	}
	if _, _, err := c.Workflows.Unarchive(ctx, "w1"); err != nil {
		t.Fatalf("Workflows.Unarchive: %v", err)
	}
	if _, err := c.Workflows.Transfer(ctx, "w1", TransferRequest{DestinationProjectID: "p2"}); err != nil {
		t.Fatalf("Workflows.Transfer: %v", err)
	}
	if _, _, err := c.Workflows.GetTags(ctx, "w1"); err != nil {
		t.Fatalf("Workflows.GetTags: %v", err)
	}
	if _, _, err := c.Workflows.UpdateTags(ctx, "w1", []TagRef{{ID: "t1"}}); err != nil {
		t.Fatalf("Workflows.UpdateTags: %v", err)
	}
	if _, _, err := c.Workflows.History(ctx, "w1", ListOptions{Limit: 10}); err != nil {
		t.Fatalf("Workflows.History: %v", err)
	}
	if _, _, err := c.Workflows.GetVersion(ctx, "w1", "v1"); err != nil {
		t.Fatalf("Workflows.GetVersion: %v", err)
	}
	if _, _, err := c.Workflows.GetDeprecatedVersion(ctx, "w1", "v1"); err != nil {
		t.Fatalf("Workflows.GetDeprecatedVersion: %v", err)
	}
	if _, _, err := c.Workflows.Dependencies(ctx, "w1", ListOptions{Limit: 10}); err != nil {
		t.Fatalf("Workflows.Dependencies: %v", err)
	}
	if _, _, err := c.Workflows.ListTestRuns(ctx, "w1", WorkflowTestRunsListOptions{Status: "completed"}); err != nil {
		t.Fatalf("Workflows.ListTestRuns: %v", err)
	}
	if _, _, err := c.Workflows.CreateTestRun(ctx, "w1"); err != nil {
		t.Fatalf("Workflows.CreateTestRun: %v", err)
	}
	if _, _, err := c.Workflows.GetTestRun(ctx, "w1", "r1"); err != nil {
		t.Fatalf("Workflows.GetTestRun: %v", err)
	}
	if _, _, err := c.Workflows.CancelTestRun(ctx, "w1", "r1"); err != nil {
		t.Fatalf("Workflows.CancelTestRun: %v", err)
	}
	if _, _, err := c.Workflows.ListTestCases(ctx, "w1", "r1", ListOptions{Limit: 10}); err != nil {
		t.Fatalf("Workflows.ListTestCases: %v", err)
	}

	// --- Executions (8 ops) ---
	if _, _, err := c.Executions.List(ctx, ExecutionListOptions{
		IncludeData: &boolTrue, IgnoreDataSizeLimit: &boolTrue, RedactExecutionData: &boolTrue,
		Status: ExecutionStatusSuccess, WorkflowID: "w1", ProjectID: "p1",
		StartedAfter: &now, StartedBefore: &now,
	}); err != nil {
		t.Fatalf("Executions.List: %v", err)
	}
	for _, err := range c.Executions.All(ctx, ExecutionListOptions{}) {
		if err != nil {
			t.Fatalf("Executions.All: %v", err)
		}
	}
	if _, _, err := c.Executions.Get(ctx, "1", ExecutionGetOptions{
		IncludeData: &boolTrue, IgnoreDataSizeLimit: &boolTrue, RedactExecutionData: &boolTrue,
	}); err != nil {
		t.Fatalf("Executions.Get: %v", err)
	}
	if _, _, err := c.Executions.Delete(ctx, "1"); err != nil {
		t.Fatalf("Executions.Delete: %v", err)
	}
	if _, _, err := c.Executions.Retry(ctx, "1", &ExecutionRetryRequest{LoadWorkflow: &boolTrue}); err != nil {
		t.Fatalf("Executions.Retry: %v", err)
	}
	if _, _, err := c.Executions.Stop(ctx, "1"); err != nil {
		t.Fatalf("Executions.Stop: %v", err)
	}
	if _, _, err := c.Executions.StopMany(ctx, ExecutionStopManyRequest{Status: []ExecutionStatus{ExecutionStatusRunning}}); err != nil {
		t.Fatalf("Executions.StopMany: %v", err)
	}
	if _, _, err := c.Executions.GetTags(ctx, "1"); err != nil {
		t.Fatalf("Executions.GetTags: %v", err)
	}
	if _, _, err := c.Executions.UpdateTags(ctx, "1", []TagRef{{ID: "t1"}}); err != nil {
		t.Fatalf("Executions.UpdateTags: %v", err)
	}

	// --- Credentials (9 ops) ---
	if _, _, err := c.Credentials.List(ctx, ListOptions{Limit: 10}); err != nil {
		t.Fatalf("Credentials.List: %v", err)
	}
	for _, err := range c.Credentials.All(ctx, ListOptions{}) {
		if err != nil {
			t.Fatalf("Credentials.All: %v", err)
		}
	}
	if _, _, err := c.Credentials.Create(ctx, CredentialCreate{Name: "C", Type: "httpHeaderAuth", Data: CredentialData{"value": NewSecret("sec_12345"), "port": 5432, "ssl": true}}); err != nil {
		t.Fatalf("Credentials.Create: %v", err)
	}
	if _, _, err := c.Credentials.Get(ctx, "c1"); err != nil {
		t.Fatalf("Credentials.Get: %v", err)
	}
	if _, _, err := c.Credentials.Update(ctx, "c1", CredentialUpdate{Name: "C2", Data: CredentialData{"value": NewSecret("sec_67890")}}); err != nil {
		t.Fatalf("Credentials.Update: %v", err)
	}
	if _, _, err := c.Credentials.Delete(ctx, "c1"); err != nil {
		t.Fatalf("Credentials.Delete: %v", err)
	}
	if _, _, err := c.Credentials.Schema(ctx, "httpHeaderAuth"); err != nil {
		t.Fatalf("Credentials.Schema: %v", err)
	}
	if _, _, err := c.Credentials.Test(ctx, "c1"); err != nil {
		t.Fatalf("Credentials.Test: %v", err)
	}
	if _, err := c.Credentials.Transfer(ctx, "c1", TransferRequest{DestinationProjectID: "p2"}); err != nil {
		t.Fatalf("Credentials.Transfer: %v", err)
	}
	if _, _, err := c.Credentials.Dependencies(ctx, "c1", ListOptions{Limit: 10}); err != nil {
		t.Fatalf("Credentials.Dependencies: %v", err)
	}

	// --- DataTables (16 ops) ---
	if _, _, err := c.DataTables.List(ctx, DataTableListOptions{Filter: `{}`, SortBy: "name:asc"}); err != nil {
		t.Fatalf("DataTables.List: %v", err)
	}
	for _, err := range c.DataTables.All(ctx, DataTableListOptions{}) {
		if err != nil {
			t.Fatalf("DataTables.All: %v", err)
		}
	}
	if _, _, err := c.DataTables.Create(ctx, DataTableCreate{Name: "Orders"}); err != nil {
		t.Fatalf("DataTables.Create: %v", err)
	}
	if _, _, err := c.DataTables.Get(ctx, "dt1"); err != nil {
		t.Fatalf("DataTables.Get: %v", err)
	}
	if _, _, err := c.DataTables.Update(ctx, "dt1", DataTableUpdate{Name: "Orders2"}); err != nil {
		t.Fatalf("DataTables.Update: %v", err)
	}
	if _, err := c.DataTables.Delete(ctx, "dt1"); err != nil {
		t.Fatalf("DataTables.Delete: %v", err)
	}
	if _, _, err := c.DataTables.Dependencies(ctx, "dt1", ListOptions{}); err != nil {
		t.Fatalf("DataTables.Dependencies: %v", err)
	}
	if _, _, err := c.DataTables.ListColumns(ctx, "dt1"); err != nil {
		t.Fatalf("DataTables.ListColumns: %v", err)
	}
	if _, _, err := c.DataTables.CreateColumn(ctx, "dt1", DataTableColumnCreate{Name: "col", Type: DataTableColumnTypeString}); err != nil {
		t.Fatalf("DataTables.CreateColumn: %v", err)
	}
	if _, _, err := c.DataTables.UpdateColumn(ctx, "dt1", "col1", DataTableColumnUpdate{Name: "col2"}); err != nil {
		t.Fatalf("DataTables.UpdateColumn: %v", err)
	}
	if _, err := c.DataTables.DeleteColumn(ctx, "dt1", "col1"); err != nil {
		t.Fatalf("DataTables.DeleteColumn: %v", err)
	}
	if _, _, err := c.DataTables.ListRows(ctx, "dt1", DataTableRowsListOptions{Filter: `{}`, SortBy: "id:asc", Search: "x"}); err != nil {
		t.Fatalf("DataTables.ListRows: %v", err)
	}
	if res, _, err := c.DataTables.InsertRows(ctx, "dt1", DataTableRowsInsertRequest{Data: []map[string]any{{"a": 1}}, ReturnType: "count"}); err != nil || res.InsertedRows != 2 {
		t.Fatalf("DataTables.InsertRows = (%+v, %v)", res, err)
	}
	if res, _, err := c.DataTables.UpsertRow(ctx, "dt1", DataTableRowsMutationRequest{Filter: DataTableRowFilter{Type: "and"}, Data: map[string]any{"a": 1}}); err != nil || !res.OK {
		t.Fatalf("DataTables.UpsertRow = (%+v, %v)", res, err)
	}
	if res, _, err := c.DataTables.UpdateRows(ctx, "dt1", DataTableRowsMutationRequest{Filter: DataTableRowFilter{Type: "and"}, Data: map[string]any{"a": 2}}); err != nil || !res.OK {
		t.Fatalf("DataTables.UpdateRows = (%+v, %v)", res, err)
	}
	if res, _, err := c.DataTables.DeleteRows(ctx, "dt1", DataTableRowsDeleteOptions{Filter: `{}`, ReturnData: &boolTrue, DryRun: &boolTrue}); err != nil || !res.OK {
		t.Fatalf("DataTables.DeleteRows = (%+v, %v)", res, err)
	}
	if res, _, err := c.DataTables.ClearRows(ctx, "dt1"); err != nil || res.DeletedCount != 5 {
		t.Fatalf("DataTables.ClearRows = (%+v, %v)", res, err)
	}

	// Polymorphic DataTableRow / InsertResult / MutationResult UnmarshalJSON branches
	var insArr DataTableRowsInsertResult
	if err := insArr.UnmarshalJSON([]byte(`[{"id":1}]`)); err != nil || len(insArr.Rows) != 1 {
		t.Fatalf("insArr = (%+v, %v)", insArr, err)
	}
	if err := insArr.UnmarshalJSON([]byte(`[bad`)); err == nil {
		t.Fatal("expected error on bad array in DataTableRowsInsertResult")
	}
	if err := insArr.UnmarshalJSON([]byte(`"bad"`)); err == nil {
		t.Fatal("expected error on string in DataTableRowsInsertResult")
	}
	var mutArr DataTableRowsMutationResult
	if err := mutArr.UnmarshalJSON([]byte(`[{"id":2,"dryRunState":"after"}]`)); err != nil || len(mutArr.Rows) != 1 {
		t.Fatalf("mutArr = (%+v, %v)", mutArr, err)
	}
	if err := mutArr.UnmarshalJSON([]byte(`[bad`)); err == nil {
		t.Fatal("expected error on bad array in DataTableRowsMutationResult")
	}
	var badRow DataTableRow
	if err := badRow.UnmarshalJSON([]byte(`"bad"`)); err == nil {
		t.Fatal("expected error on non-object in DataTableRow")
	}
}

// TestUsersProjectsTagsVariablesAuditPackagesAndInsights exercises all 40
// operations across Users (5), Projects & Folders (13), Tags (5), Variables (4),
// Audit (1), SourceControl (3), CommunityPackages (4), Packages (3), and
// Insights & Discover (2).
func TestUsersProjectsTagsVariablesAuditPackagesAndInsights(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	boolTrue := true
	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)

	c := newStubClient(t, func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if p == "/api/v1/n8n-packages/export" {
			w.Header().Set("Content-Type", "application/gzip")
			_, _ = w.Write([]byte("gzip-bytes"))
			return
		}
		if p == "/api/v1/n8n-packages/import" || p == "/api/v1/n8n-packages/import-selection" {
			_, _ = io.Copy(io.Discard, r.Body)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"package":{"sourceId":"s1","sourceN8nVersion":"3.7.9"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodDelete && (strings.HasPrefix(p, "/api/v1/users/") || strings.HasPrefix(p, "/api/v1/projects/") || strings.HasPrefix(p, "/api/v1/variables/") || strings.HasPrefix(p, "/api/v1/community-packages/")):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPatch && (strings.HasSuffix(p, "/role") || strings.Contains(p, "/projects/") && strings.Contains(p, "/users/")):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPut && (strings.HasPrefix(p, "/api/v1/projects/") || strings.HasPrefix(p, "/api/v1/variables/")):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && (strings.HasSuffix(p, "/users") && strings.Contains(p, "/projects/") || p == "/api/v1/variables"):
			w.WriteHeader(http.StatusCreated)
		case p == "/api/v1/users" && r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`[{"user":{"id":"u1","email":"a@example.com","role":"global:member","emailSent":true}}]`))
		case p == "/api/v1/source-control/pull":
			_, _ = w.Write([]byte(`[{"id":"w1","name":"W","file":"w1.json","type":"workflow","status":"new","location":"remote","conflict":false}]`))
		case p == "/api/v1/community-packages" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`[{"packageName":"n8n-nodes-demo","installedVersion":"1.0.0"}]`))
		case p == "/api/v1/audit":
			_, _ = w.Write([]byte(`[]`))
		case p == "/api/v1/insights/summary":
			_, _ = w.Write([]byte(`{"total":{"value":10,"unit":"count"},"failed":{"value":1,"unit":"count"},"failureRate":{"value":0.1,"unit":"ratio"},"timeSaved":{"value":5,"unit":"minute"},"averageRunTime":{"value":120,"unit":"millisecond"}}`))
		case p == "/api/v1/discover":
			_, _ = w.Write([]byte(`{"data":{"specUrl":"/api/v1/docs","scopes":["workflow:read"]}}`))
		case r.Method == http.MethodGet && (p == "/api/v1/users" || p == "/api/v1/projects" || p == "/api/v1/tags" || p == "/api/v1/variables" ||
			strings.HasSuffix(p, "/users") || strings.HasSuffix(p, "/folders") || p == "/api/v1/source-control/status"):
			_, _ = w.Write([]byte(`{"data":[{"id":"1","name":"item","key":"k1","value":"v1"}],"count":1}`))
		default:
			_, _ = w.Write([]byte(`{"id":"1","name":"ok","packageName":"pkg","installedVersion":"1.0.0","data":[]}`))
		}
	})

	// Users (5)
	if _, _, err := c.Users.List(ctx, UserListOptions{IncludeRole: &boolTrue, ProjectID: "p1"}); err != nil {
		t.Fatalf("Users.List: %v", err)
	}
	for _, err := range c.Users.All(ctx, UserListOptions{}) {
		if err != nil {
			t.Fatalf("Users.All: %v", err)
		}
	}
	if _, _, err := c.Users.Create(ctx, []UserCreateItem{{Email: "a@example.com", Role: "global:member"}}); err != nil {
		t.Fatalf("Users.Create: %v", err)
	}
	if _, _, err := c.Users.Get(ctx, "u1", &boolTrue); err != nil {
		t.Fatalf("Users.Get: %v", err)
	}
	if _, err := c.Users.Delete(ctx, "u1", "u2"); err != nil {
		t.Fatalf("Users.Delete: %v", err)
	}
	if _, err := c.Users.ChangeRole(ctx, "u1", UserRoleChangeRequest{NewRoleName: "global:admin"}); err != nil {
		t.Fatalf("Users.ChangeRole: %v", err)
	}

	// Projects & Folders (13)
	if _, _, err := c.Projects.List(ctx, ListOptions{Limit: 10}); err != nil {
		t.Fatalf("Projects.List: %v", err)
	}
	for _, err := range c.Projects.All(ctx, ListOptions{}) {
		if err != nil {
			t.Fatalf("Projects.All: %v", err)
		}
	}
	if _, _, err := c.Projects.Create(ctx, Project{Name: "P"}); err != nil {
		t.Fatalf("Projects.Create: %v", err)
	}
	if _, err := c.Projects.Update(ctx, "p1", Project{Name: "P2"}); err != nil {
		t.Fatalf("Projects.Update: %v", err)
	}
	if _, err := c.Projects.Delete(ctx, "p1"); err != nil {
		t.Fatalf("Projects.Delete: %v", err)
	}
	if _, _, err := c.Projects.ListUsers(ctx, "p1", ListOptions{}); err != nil {
		t.Fatalf("Projects.ListUsers: %v", err)
	}
	if _, err := c.Projects.AddUsers(ctx, "p1", ProjectAddUsersRequest{Relations: []ProjectUserRelation{{UserID: "u1", Role: "project:admin"}}}); err != nil {
		t.Fatalf("Projects.AddUsers: %v", err)
	}
	if _, err := c.Projects.ChangeUserRole(ctx, "p1", "u1", ProjectUserRoleRequest{Role: "project:editor"}); err != nil {
		t.Fatalf("Projects.ChangeUserRole: %v", err)
	}
	if _, err := c.Projects.RemoveUser(ctx, "p1", "u1"); err != nil {
		t.Fatalf("Projects.RemoveUser: %v", err)
	}
	if _, _, err := c.Projects.ListFolders(ctx, "p1", FolderListOptions{Filter: "{}", Select: "id", SortBy: "name:asc", Skip: 1, Take: 10}); err != nil {
		t.Fatalf("Projects.ListFolders: %v", err)
	}
	if _, _, err := c.Projects.CreateFolder(ctx, "p1", FolderUpsert{Name: "F"}); err != nil {
		t.Fatalf("Projects.CreateFolder: %v", err)
	}
	if _, _, err := c.Projects.GetFolder(ctx, "p1", "f1"); err != nil {
		t.Fatalf("Projects.GetFolder: %v", err)
	}
	if _, _, err := c.Projects.UpdateFolder(ctx, "p1", "f1", FolderUpsert{Name: "F2"}); err != nil {
		t.Fatalf("Projects.UpdateFolder: %v", err)
	}
	if _, err := c.Projects.DeleteFolder(ctx, "p1", "f1", "f2"); err != nil {
		t.Fatalf("Projects.DeleteFolder: %v", err)
	}

	// Tags (5)
	if _, _, err := c.Tags.List(ctx, ListOptions{}); err != nil {
		t.Fatalf("Tags.List: %v", err)
	}
	for _, err := range c.Tags.All(ctx, ListOptions{}) {
		if err != nil {
			t.Fatalf("Tags.All: %v", err)
		}
	}
	if _, _, err := c.Tags.Create(ctx, Tag{Name: "prod"}); err != nil {
		t.Fatalf("Tags.Create: %v", err)
	}
	if _, _, err := c.Tags.Get(ctx, "t1"); err != nil {
		t.Fatalf("Tags.Get: %v", err)
	}
	if _, _, err := c.Tags.Update(ctx, "t1", Tag{Name: "staging"}); err != nil {
		t.Fatalf("Tags.Update: %v", err)
	}
	if _, _, err := c.Tags.Delete(ctx, "t1"); err != nil {
		t.Fatalf("Tags.Delete: %v", err)
	}

	// Variables (4)
	if _, _, err := c.Variables.List(ctx, VariableListOptions{ProjectID: "p1", State: "empty"}); err != nil {
		t.Fatalf("Variables.List: %v", err)
	}
	for _, err := range c.Variables.All(ctx, VariableListOptions{}) {
		if err != nil {
			t.Fatalf("Variables.All: %v", err)
		}
	}
	if _, err := c.Variables.Create(ctx, Variable{Key: "API_HOST", Value: "https://api.example.com"}); err != nil {
		t.Fatalf("Variables.Create: %v", err)
	}
	if _, err := c.Variables.Update(ctx, "v1", Variable{Key: "API_HOST", Value: "https://api2.example.com"}); err != nil {
		t.Fatalf("Variables.Update: %v", err)
	}
	if _, err := c.Variables.Delete(ctx, "v1"); err != nil {
		t.Fatalf("Variables.Delete: %v", err)
	}

	// Audit (1) + UnmarshalJSON object & invalid branch
	if _, _, err := c.Audit.Generate(ctx, &AuditRequest{AdditionalOptions: &AuditAdditionalOptions{Categories: []AuditCategory{AuditCategoryNodes}}}); err != nil {
		t.Fatalf("Audit.Generate: %v", err)
	}
	var ar AuditReport
	if err := ar.UnmarshalJSON([]byte(`{"Nodes Risk Report":{"risk":"nodes","sections":[]}}`)); err != nil || ar.NodesRiskReport == nil {
		t.Fatalf("AuditReport object unmarshal = (%+v, %v)", ar, err)
	}
	if err := ar.UnmarshalJSON([]byte(`"bad"`)); err == nil {
		t.Fatal("expected error decoding string into AuditReport")
	}

	// SourceControl (3)
	if _, _, err := c.SourceControl.Status(ctx, "push"); err != nil {
		t.Fatalf("SourceControl.Status: %v", err)
	}
	if _, _, err := c.SourceControl.Pull(ctx, &SourceControlPullRequest{Force: &boolTrue}); err != nil {
		t.Fatalf("SourceControl.Pull: %v", err)
	}
	if _, _, err := c.SourceControl.Push(ctx, SourceControlPushRequest{CommitMessage: "sync"}); err != nil {
		t.Fatalf("SourceControl.Push: %v", err)
	}

	// CommunityPackages (4)
	if _, _, err := c.CommunityPackages.List(ctx); err != nil {
		t.Fatalf("CommunityPackages.List: %v", err)
	}
	if _, _, err := c.CommunityPackages.Install(ctx, CommunityPackageInstallRequest{Name: "n8n-nodes-demo"}); err != nil {
		t.Fatalf("CommunityPackages.Install: %v", err)
	}
	if _, _, err := c.CommunityPackages.Update(ctx, "n8n-nodes-demo", &CommunityPackageUpdateRequest{Version: "1.1.0"}); err != nil {
		t.Fatalf("CommunityPackages.Update: %v", err)
	}
	if _, err := c.CommunityPackages.Uninstall(ctx, "n8n-nodes-demo"); err != nil {
		t.Fatalf("CommunityPackages.Uninstall: %v", err)
	}

	// Packages (3)
	data, _, err := c.Packages.Export(ctx, PackageExportRequest{WorkflowIDs: []string{"w1"}}, PackageExportOptions{
		MaxBytes:    1024,
		IdleTimeout: time.Second,
		CallOptions: []CallOption{WithIdempotencyKey("exp-1")},
	})
	if err != nil || string(data) != "gzip-bytes" {
		t.Fatalf("Packages.Export = (%q, %v)", string(data), err)
	}
	if _, _, err := c.Packages.Import(ctx, PackageImportRequest{
		Package:        bytes.NewReader([]byte("gz")),
		ConflictPolicy: "skip",
	}, WithIdempotencyKey("imp-1")); err != nil {
		t.Fatalf("Packages.Import: %v", err)
	}
	if _, _, err := c.Packages.ImportSelection(ctx, PackageImportSelectionRequest{
		Package:             bytes.NewReader([]byte("gz")),
		SelectedWorkflowIDs: `["w1"]`,
	}); err != nil {
		t.Fatalf("Packages.ImportSelection: %v", err)
	}

	// Packages error paths
	if _, _, err := c.Packages.Export(nil, PackageExportRequest{}, PackageExportOptions{}); err == nil { //nolint:staticcheck // testing nil ctx rejection
		t.Fatal("expected error for nil ctx on Export")
	}
	if _, _, err := c.Packages.Export(ctx, PackageExportRequest{}, PackageExportOptions{CallOptions: []CallOption{WithIdempotencyKey("")}}); err == nil {
		t.Fatal("expected error for bad call option on Export")
	}
	if _, _, err := c.Packages.Import(nil, PackageImportRequest{}); err == nil { //nolint:staticcheck // testing nil ctx rejection
		t.Fatal("expected error for nil ctx on Import")
	}
	if _, _, err := c.Packages.Import(ctx, PackageImportRequest{}, WithIdempotencyKey("")); err == nil {
		t.Fatal("expected error for bad call option on Import")
	}
	if _, _, err := c.Packages.Import(ctx, PackageImportRequest{Package: nil}); err == nil {
		t.Fatal("expected error for nil reader on Import")
	}

	// Insights & Discover (2)
	if _, _, err := c.Insights.Summary(ctx, InsightsSummaryOptions{StartDate: &now, EndDate: &now, ProjectID: "p1"}); err != nil {
		t.Fatalf("Insights.Summary: %v", err)
	}
	if _, _, err := c.Insights.Discover(ctx, DiscoverOptions{Include: "schemas", Resource: "workflows", Operation: "list"}); err != nil {
		t.Fatalf("Insights.Discover: %v", err)
	}

	// Error response on Packages Export & Import
	errClient := newStubClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"message":"server fail"}`))
	})
	if _, _, err := errClient.Packages.Export(ctx, PackageExportRequest{}, PackageExportOptions{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Export 500 err = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Packages.Import(ctx, PackageImportRequest{Package: strings.NewReader("gz")}); !errors.Is(err, ErrServer) {
		t.Fatalf("Import 500 err = %v, want ErrServer", err)
	}
}
