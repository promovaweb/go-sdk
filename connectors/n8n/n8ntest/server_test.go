package n8ntest_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	n8n "github.com/promovaweb/go-sdk/connectors/n8n"
	"github.com/promovaweb/go-sdk/connectors/n8n/n8ntest"
)

// TestServerWorkflowsLifecycle verifies CRUD, publish/unpublish, pagination,
// idempotency, authentication, subpath routing, rate limit headers, and
// overrides on [n8ntest.Server].
func TestServerWorkflowsLifecycle(t *testing.T) {
	fixed := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	apiKey := n8n.NewSecret("n8n_key_secret_987654")
	srv := n8ntest.NewServer(t,
		nil,
		n8ntest.WithAPIKey(apiKey),
		n8ntest.WithBasePath("n8n/"),
		n8ntest.WithClock(func() time.Time { return fixed }),
		n8ntest.WithRateLimit(100, 99, 10*time.Second),
		n8ntest.WithWorkflows(
			n8n.Workflow{ID: "wf_0001", Name: "Seeded"},
			n8n.Workflow{ID: ""}, // ignored
		),
	)
	client := srv.Client()

	// Auth failure with wrong key
	badClient, err := n8n.NewClient(n8n.WithBaseURL(srv.URL()), n8n.WithAPIKey(n8n.NewSecret("wrong_key_123456")))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if _, _, authErr := badClient.Workflows.Get(context.Background(), "wf_0001", nil); !errors.Is(authErr, n8n.ErrUnauthorized) {
		t.Fatalf("Get with wrong key err = %v, want ErrUnauthorized", authErr)
	}

	// Get seeded workflow
	wf, resp, err := client.Workflows.Get(context.Background(), "wf_0001", nil)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if wf.Name != "Seeded" || !resp.RateLimit.Present || resp.RateLimit.Remaining != 99 {
		t.Fatalf("unexpected Get result: wf=%+v rl=%+v", wf, resp.RateLimit)
	}

	// Create with idempotency key (replay returns same workflow)
	created, _, err := client.Workflows.Create(context.Background(), n8n.Workflow{Name: "Created"}, n8n.WithIdempotencyKey("idem-wf-1"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	replayed, _, err := client.Workflows.Create(context.Background(), n8n.Workflow{Name: "Created"}, n8n.WithIdempotencyKey("idem-wf-1"))
	if err != nil || replayed.ID != created.ID {
		t.Fatalf("idempotent Create = (%+v, %v), want ID %s", replayed, err, created.ID)
	}

	// AddWorkflow & Workflow lookup
	srv.AddWorkflow(n8n.Workflow{ID: "wf_0003", Name: "Added"})
	if got, ok := srv.Workflow("wf_0003"); !ok || got.Name != "Added" {
		t.Fatalf("Workflow(wf_0003) = (%+v, %v)", got, ok)
	}

	// List pagination
	page1, _, err := client.Workflows.List(context.Background(), n8n.WorkflowListOptions{ListOptions: n8n.ListOptions{Limit: 2}})
	if err != nil || len(page1.Data) != 2 || page1.NextCursor == "" {
		t.Fatalf("List page1 = (%+v, %v)", page1, err)
	}
	page2, _, err := client.Workflows.List(context.Background(), n8n.WorkflowListOptions{ListOptions: n8n.ListOptions{Limit: 2, Cursor: page1.NextCursor}})
	if err != nil || len(page2.Data) != 1 || page2.NextCursor != "" {
		t.Fatalf("List page2 = (%+v, %v)", page2, err)
	}

	// Update, Publish, Unpublish, Delete
	updated, _, err := client.Workflows.Update(context.Background(), created.ID, n8n.Workflow{Name: "Updated"})
	if err != nil || updated.Name != "Updated" {
		t.Fatalf("Update() = (%+v, %v)", updated, err)
	}
	pub, _, err := client.Workflows.Publish(context.Background(), created.ID, nil)
	if err != nil || !pub.Active {
		t.Fatalf("Publish() = (%+v, %v)", pub, err)
	}
	unpub, _, err := client.Workflows.Unpublish(context.Background(), created.ID)
	if err != nil || unpub.Active {
		t.Fatalf("Unpublish() = (%+v, %v)", unpub, err)
	}
	del, _, err := client.Workflows.Delete(context.Background(), created.ID)
	if err != nil || del.ID != created.ID {
		t.Fatalf("Delete() = (%+v, %v)", del, err)
	}

	// 404 cases
	if _, _, nfErr := client.Workflows.Get(context.Background(), "missing", nil); !errors.Is(nfErr, n8n.ErrNotFound) {
		t.Fatalf("Get missing err = %v", nfErr)
	}
	if _, _, nfErr := client.Workflows.Update(context.Background(), "missing", n8n.Workflow{}); !errors.Is(nfErr, n8n.ErrNotFound) {
		t.Fatalf("Update missing err = %v", nfErr)
	}
	if _, _, nfErr := client.Workflows.Publish(context.Background(), "missing", nil); !errors.Is(nfErr, n8n.ErrNotFound) {
		t.Fatalf("Publish missing err = %v", nfErr)
	}
	if _, _, nfErr := client.Workflows.Delete(context.Background(), "missing"); !errors.Is(nfErr, n8n.ErrNotFound) {
		t.Fatalf("Delete missing err = %v", nfErr)
	}

	// Recorded requests & reset
	if len(srv.Requests()) == 0 {
		t.Fatal("expected recorded requests")
	}
	srv.ResetRequests()
	if len(srv.Requests()) != 0 {
		t.Fatal("expected empty requests after ResetRequests")
	}

	// Custom override & WriteErrors
	srv.HandleFunc("/n8n/api/v1/tags", func(w http.ResponseWriter, _ *http.Request) {
		n8ntest.WriteErrors(w, http.StatusUnprocessableEntity, n8n.ErrorItem{
			Code:        "invalid_tag",
			Description: "tag name required",
			Field:       "name",
		})
	})
	_, _, err = client.Tags.List(context.Background(), n8n.ListOptions{})
	var apiErr *n8n.APIError
	if !errors.As(err, &apiErr) || !apiErr.HasCode("invalid_tag") {
		t.Fatalf("override error = %v", err)
	}
}

// TestServerErrorBranches covers invalid query, invalid JSON, unknown routes,
// and method-not-allowed responses on [n8ntest.Server].
func TestServerErrorBranches(t *testing.T) {
	srv := n8ntest.NewServer(t)
	hc := &http.Client{}
	ctx := t.Context()

	doReq := func(method, rawURL string, body *http.Request) *http.Response {
		t.Helper()
		_ = body
		req, reqErr := http.NewRequestWithContext(ctx, method, rawURL, http.NoBody)
		if reqErr != nil {
			t.Fatal(reqErr)
		}
		resp, doErr := hc.Do(req)
		if doErr != nil {
			t.Fatal(doErr)
		}
		return resp
	}

	// Unknown prefix
	resp := doReq(http.MethodGet, srv.URL()+"/other", nil)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}

	// Unknown API route
	resp = doReq(http.MethodGet, srv.URL()+"/api/v1/unknown/path", nil)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}

	// Invalid limit query
	resp = doReq(http.MethodGet, srv.URL()+"/api/v1/workflows?limit=999", nil)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}

	// Method not allowed on /workflows, /workflows/{id}, /publish, /unpublish
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPatch, "/api/v1/workflows"},
		{http.MethodPatch, "/api/v1/workflows/wf_1"},
		{http.MethodGet, "/api/v1/workflows/wf_1/publish"},
		{http.MethodGet, "/api/v1/workflows/wf_1/unpublish"},
	} {
		r := doReq(tc.method, srv.URL()+tc.path, nil)
		_ = r.Body.Close()
		if r.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s status = %d, want 405", tc.method, tc.path, r.StatusCode)
		}
	}

	// Invalid JSON on POST and PUT
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/workflows"},
		{http.MethodPut, "/api/v1/workflows/wf_1"},
	} {
		r := doReq(tc.method, srv.URL()+tc.path, nil)
		_ = r.Body.Close()
		if r.StatusCode != http.StatusBadRequest {
			t.Fatalf("%s %s bad json status = %d, want 400", tc.method, tc.path, r.StatusCode)
		}
	}

	// Default client without explicit API key
	if srv.Client() == nil {
		t.Fatal("expected non-nil default client")
	}

	// Client fails test when caller passes an invalid option
	fakeTB := &fatalCaptureTB{TB: t}
	srv2 := n8ntest.NewServer(fakeTB)
	func() {
		defer func() { _ = recover() }()
		_ = srv2.Client(n8n.WithTimeout(0))
	}()
	if !fakeTB.fataled {
		t.Fatal("expected Server.Client with invalid option to call tb.Fatalf")
	}
}

// fatalCaptureTB intercepts Fatalf so tests can verify failure paths without
// aborting the parent test.
type fatalCaptureTB struct {
	// TB embeds the parent test context.
	testing.TB
	// fataled records whether Fatalf was invoked.
	fataled bool
}

// Fatalf marks fataled and panics to emulate runtime.Goexit in a sub-call.
func (f *fatalCaptureTB) Fatalf(string, ...any) {
	f.fataled = true
	panic("fatalf")
}
