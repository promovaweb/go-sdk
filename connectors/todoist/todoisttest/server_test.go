package todoisttest_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
	"github.com/promovaweb/go-sdk/connectors/todoist/todoisttest"
)

// TestServerCRUDAndStrictRules exercises built-in task and project routes,
// strict Todoist API v1 protocol checks, custom overrides, and helpers.
func TestServerCRUDAndStrictRules(t *testing.T) {
	t.Parallel()

	fixedNow := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	srv := todoisttest.NewServer(t,
		todoisttest.WithToken(todoist.NewSecret("tok_strict_123456")),
		todoisttest.WithClock(func() time.Time { return fixedNow }),
		todoisttest.WithRateLimit(1000, 999, 60*time.Second),
		todoisttest.WithTasks(todoist.Task{ID: "6task0001", ProjectID: "6proj0001", Content: "Seed"}),
		todoisttest.WithProjects(todoist.Project{ID: "6proj0001", Name: "Inbox"}),
		nil,
	)
	client := srv.Client()
	ctx := context.Background()

	// Tasks CRUD + close/reopen + pagination.
	prio := todoist.Priority1
	created, resp, err := client.Tasks.Create(ctx, todoist.TaskCreate{
		Content:   "Buy milk",
		ProjectID: "6proj0001",
		Priority:  &prio,
	})
	if err != nil || resp.RateLimit.Limit != 1000 {
		t.Fatalf("Tasks.Create() = (%+v, %+v, %v)", created, resp, err)
	}
	if _, ok := srv.Task(created.ID); !ok {
		t.Fatal("expected created task in server store")
	}
	srv.AddTask(todoist.Task{ID: "6task9999", ProjectID: "other", Content: "Other"})
	page, _, err := client.Tasks.List(ctx, todoist.TaskListOptions{
		ListOptions: todoist.ListOptions{Limit: 1},
		ProjectID:   "6proj0001",
	})
	if err != nil || len(page.Results) != 1 || page.NextCursor == "" {
		t.Fatalf("Tasks.List() = (%+v, %v)", page, err)
	}
	page2, _, err := client.Tasks.List(ctx, todoist.TaskListOptions{
		ListOptions: todoist.ListOptions{Limit: 1, Cursor: page.NextCursor},
		ProjectID:   "6proj0001",
	})
	if err != nil || len(page2.Results) != 1 {
		t.Fatalf("Tasks.List(cursor) = (%+v, %v)", page2, err)
	}
	if _, _, gerr := client.Tasks.Get(ctx, created.ID); gerr != nil {
		t.Fatalf("Tasks.Get() error = %v", gerr)
	}
	updated, _, err := client.Tasks.Update(ctx, created.ID, todoist.TaskUpdate{
		Content:     todoist.Some("Buy oat milk"),
		Description: todoist.Null[string](),
		Priority:    todoist.Some(todoist.Priority2),
	})
	if err != nil || updated.Content != "Buy oat milk" || updated.Priority != todoist.Priority2 {
		t.Fatalf("Tasks.Update() = (%+v, %v)", updated, err)
	}
	if _, _, uerr := client.Tasks.Update(ctx, created.ID, todoist.TaskUpdate{Description: todoist.Some("note")}); uerr != nil {
		t.Fatalf("Tasks.Update(desc) error = %v", uerr)
	}
	if _, cerr := client.Tasks.Close(ctx, created.ID); cerr != nil {
		t.Fatalf("Tasks.Close() error = %v", cerr)
	}
	if _, rerr := client.Tasks.Reopen(ctx, created.ID); rerr != nil {
		t.Fatalf("Tasks.Reopen() error = %v", rerr)
	}
	if _, derr := client.Tasks.Delete(ctx, created.ID); derr != nil {
		t.Fatalf("Tasks.Delete() error = %v", derr)
	}

	// Strict rules: limit > 200 rejected; tmp- ID rejected; missing task 404.
	if _, _, lerr := client.Tasks.List(ctx, todoist.TaskListOptions{ListOptions: todoist.ListOptions{Limit: 201}}); !errors.Is(lerr, todoist.ErrBadRequest) {
		t.Fatalf("limit 201 error = %v, want ErrBadRequest", lerr)
	}
	if _, _, err = client.Tasks.Get(ctx, "tmp-optimistic"); !errors.Is(err, todoist.ErrBadRequest) {
		t.Fatalf("tmp- ID error = %v, want ErrBadRequest", err)
	}
	if _, _, err = client.Tasks.Get(ctx, "missing"); !errors.Is(err, todoist.ErrNotFound) {
		t.Fatalf("missing task error = %v, want ErrNotFound", err)
	}
	if _, _, err = client.Tasks.Update(ctx, "missing", todoist.TaskUpdate{}); !errors.Is(err, todoist.ErrNotFound) {
		t.Fatalf("missing update error = %v, want ErrNotFound", err)
	}
	if _, err = client.Tasks.Delete(ctx, "missing"); !errors.Is(err, todoist.ErrNotFound) {
		t.Fatalf("missing delete error = %v, want ErrNotFound", err)
	}
	if _, err = client.Tasks.Close(ctx, "missing"); !errors.Is(err, todoist.ErrNotFound) {
		t.Fatalf("missing close error = %v, want ErrNotFound", err)
	}

	// Projects CRUD + pagination.
	if _, _, err = client.Tasks.List(ctx, todoist.TaskListOptions{}); err != nil {
		t.Fatalf("Tasks.List(default limit) error = %v", err)
	}
	srv.AddProject(todoist.Project{ID: "6proj0003", Name: "Collision"})
	proj, _, err := client.Projects.Create(ctx, todoist.ProjectCreate{Name: "Work"})
	if err != nil {
		t.Fatalf("Projects.Create() error = %v", err)
	}
	if _, ok := srv.Project(proj.ID); !ok {
		t.Fatal("expected created project in server store")
	}
	srv.AddProject(todoist.Project{ID: "6proj9999", Name: "Zeta"})
	pp1, _, err := client.Projects.List(ctx, todoist.ProjectListOptions{ListOptions: todoist.ListOptions{Limit: 1}})
	if err != nil || pp1.NextCursor == "" {
		t.Fatalf("Projects.List() = (%+v, %v)", pp1, err)
	}
	if _, _, err = client.Projects.List(ctx, todoist.ProjectListOptions{ListOptions: todoist.ListOptions{Limit: 1, Cursor: pp1.NextCursor}}); err != nil {
		t.Fatalf("Projects.List(cursor) error = %v", err)
	}
	if _, _, err = client.Projects.List(ctx, todoist.ProjectListOptions{ListOptions: todoist.ListOptions{Limit: 500}}); !errors.Is(err, todoist.ErrBadRequest) {
		t.Fatalf("Projects.List(500) error = %v, want ErrBadRequest", err)
	}
	if _, _, err = client.Projects.Get(ctx, proj.ID); err != nil {
		t.Fatalf("Projects.Get() error = %v", err)
	}
	if _, _, err = client.Projects.Update(ctx, proj.ID, todoist.ProjectUpdate{Name: todoist.Some("Work 2")}); err != nil {
		t.Fatalf("Projects.Update() error = %v", err)
	}
	if _, err = client.Projects.Delete(ctx, proj.ID); err != nil {
		t.Fatalf("Projects.Delete() error = %v", err)
	}
	if _, _, err = client.Projects.Get(ctx, "missing"); !errors.Is(err, todoist.ErrNotFound) {
		t.Fatalf("missing project get error = %v", err)
	}
	if _, _, err = client.Projects.Update(ctx, "missing", todoist.ProjectUpdate{}); !errors.Is(err, todoist.ErrNotFound) {
		t.Fatalf("missing project update error = %v", err)
	}
	if _, err = client.Projects.Delete(ctx, "missing"); !errors.Is(err, todoist.ErrNotFound) {
		t.Fatalf("missing project delete error = %v", err)
	}

	// Wrong auth token returns 401.
	badClient, err := todoist.NewClient(todoist.WithBaseURL(srv.URL()), todoist.WithToken(todoist.NewSecret("wrong_token_123456")), todoist.WithRetry(todoist.NoRetry()))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if _, _, err = badClient.Tasks.Get(ctx, "6task0001"); !errors.Is(err, todoist.ErrUnauthorized) {
		t.Fatalf("bad token error = %v, want ErrUnauthorized", err)
	}

	// Raw HTTP checks for strict lowercase paths, 405, invalid JSON, 404.
	hc := &http.Client{}
	doRaw := func(method, path, body string) int {
		t.Helper()
		req, rerr := http.NewRequestWithContext(ctx, method, srv.URL()+path, http.NoBody)
		if body != "" {
			req, rerr = http.NewRequestWithContext(ctx, method, srv.URL()+path, nil)
		}
		if rerr != nil {
			t.Fatal(rerr)
		}
		req.Header.Set("Authorization", "Bearer tok_strict_123456")
		r, rerr := hc.Do(req)
		if rerr != nil {
			t.Fatal(rerr)
		}
		_ = r.Body.Close()
		return r.StatusCode
	}
	if got := doRaw(http.MethodGet, "/API/v1/tasks", ""); got != http.StatusNotFound {
		t.Fatalf("uppercase path status = %d, want 404", got)
	}
	if got := doRaw(http.MethodGet, "/other", ""); got != http.StatusNotFound {
		t.Fatalf("unknown prefix status = %d, want 404", got)
	}
	if got := doRaw(http.MethodGet, "/api/v1/unknown", ""); got != http.StatusNotFound {
		t.Fatalf("unknown v1 route status = %d, want 404", got)
	}
	if got := doRaw(http.MethodDelete, "/api/v1/tasks", ""); got != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE /tasks status = %d, want 405", got)
	}
	if got := doRaw(http.MethodPut, "/api/v1/tasks/6task0001", ""); got != http.StatusMethodNotAllowed {
		t.Fatalf("PUT /tasks/{id} status = %d, want 405", got)
	}
	if got := doRaw(http.MethodPost, "/api/v1/tasks/6task0001/unknown", ""); got != http.StatusNotFound {
		t.Fatalf("unknown task action status = %d, want 404", got)
	}
	if got := doRaw(http.MethodDelete, "/api/v1/projects", ""); got != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE /projects status = %d, want 405", got)
	}
	if got := doRaw(http.MethodPut, "/api/v1/projects/6proj0001", ""); got != http.StatusMethodNotAllowed {
		t.Fatalf("PUT /projects/{id} status = %d, want 405", got)
	}
	if got := doRaw(http.MethodGet, "/api/v1/projects/6proj0001/extra", ""); got != http.StatusNotFound {
		t.Fatalf("nested project path status = %d, want 404", got)
	}
	if got := doRaw(http.MethodPost, "/api/v1/tasks", "bad"); got != http.StatusBadRequest {
		t.Fatalf("invalid create task status = %d, want 400", got)
	}
	if got := doRaw(http.MethodPost, "/api/v1/tasks/6task0001", "bad"); got != http.StatusBadRequest {
		t.Fatalf("invalid update task status = %d, want 400", got)
	}
	if got := doRaw(http.MethodPost, "/api/v1/projects", "bad"); got != http.StatusBadRequest {
		t.Fatalf("invalid create project status = %d, want 400", got)
	}
	if got := doRaw(http.MethodPost, "/api/v1/projects/6proj0001", "bad"); got != http.StatusBadRequest {
		t.Fatalf("invalid update project status = %d, want 400", got)
	}

	// Custom HandleFunc, WriteErrors, WriteTodoistError with retry_after, Requests, ResetRequests.
	srv.HandleFunc("/api/v1/custom_err", func(w http.ResponseWriter, _ *http.Request) {
		todoisttest.WriteErrors(w, http.StatusUnprocessableEntity, todoist.ErrorItem{
			Code:        "invalid",
			Description: "bad field",
			Field:       "content",
		})
	})
	srv.HandleFunc("/api/v1/custom_429", func(w http.ResponseWriter, _ *http.Request) {
		todoisttest.WriteTodoistError(w, http.StatusTooManyRequests, 429, "RATE_LIMITED", "Too many requests", 3)
	})
	if got := doRaw(http.MethodGet, "/api/v1/custom_err", ""); got != http.StatusUnprocessableEntity {
		t.Fatalf("custom_err status = %d, want 422", got)
	}
	if got := doRaw(http.MethodGet, "/api/v1/custom_429", ""); got != http.StatusTooManyRequests {
		t.Fatalf("custom_429 status = %d, want 429", got)
	}

	if len(srv.Requests()) == 0 {
		t.Fatal("expected recorded requests")
	}
	srv.ResetRequests()
	if len(srv.Requests()) != 0 {
		t.Fatal("expected empty requests after reset")
	}

	// Default token path via Server.Client without WithToken.
	srv2 := todoisttest.NewServer(t)
	_ = srv2.Client()

	// Exercise Server.Client failure branch using a recording testing.TB.
	ft := &fatalRecorder{TB: t}
	srv3 := todoisttest.NewServer(ft)
	_ = srv3.Client(todoist.WithTimeout(-1))
	if !ft.failed {
		t.Fatal("expected Server.Client with invalid option to call Fatalf")
	}

	// Webhook signing helper.
	payload := []byte(`{"event_name":"item:added","user_id":"1","event_data":{"id":"t1"}}`)
	secret := todoist.NewSecret("wh_client_secret_123456")
	hdr := todoisttest.SignWebhook(payload, secret, "deliv_1")
	ev, err := todoist.ParseWebhook(payload, hdr, secret)
	if err != nil || ev.DeliveryID != "deliv_1" || ev.EventName != todoist.WebhookEventItemAdded {
		t.Fatalf("ParseWebhook() = (%+v, %v)", ev, err)
	}
}

// fatalRecorder intercepts Fatalf calls without aborting the enclosing test.
type fatalRecorder struct {
	// TB is the embedded parent testing.TB.
	testing.TB
	// failed records whether Fatalf was called.
	failed bool
}

// Fatalf marks the recorder failed without exiting the goroutine.
func (f *fatalRecorder) Fatalf(string, ...any) {
	f.failed = true
}
