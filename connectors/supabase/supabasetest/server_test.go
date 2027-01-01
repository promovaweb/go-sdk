package supabasetest_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
	"github.com/promovaweb/go-sdk/connectors/supabase/supabasetest"
)

// TestServerManagementQueuesAndFunctions verifies all three surfaces of the
// fake Server including auth enforcement, queue visibility timeout, and Edge
// Functions dispatch.
func TestServerManagementQueuesAndFunctions(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	srv := supabasetest.NewServer(
		supabasetest.WithManagementToken("sbp_custom_tok"),
		supabasetest.WithAPIKey("sb_secret_custom_key"),
		supabasetest.WithUserToken("user.jwt.token"),
		supabasetest.WithClock(func() time.Time { return now }),
		nil,
	)
	defer srv.Close()

	srv.SeedProject(supabase.ProjectWithDatabaseResponse{ID: "abcdefghijklmnopqrst", Name: "Demo"})
	srv.HandleFunction("hello", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("world"))
	})

	ctx := context.Background()

	// Management API.
	mgmt, err := srv.ManagementClient()
	if err != nil {
		t.Fatalf("ManagementClient: %v", err)
	}
	projects, _, err := mgmt.Projects.ListProjects(ctx)
	if err != nil || len(projects) != 1 || projects[0].Name != "Demo" {
		t.Fatalf("ListProjects = %v, %v", projects, err)
	}
	proj, _, err := mgmt.Projects.GetProject(ctx, "abcdefghijklmnopqrst")
	if err != nil || proj.ID != "abcdefghijklmnopqrst" {
		t.Fatalf("GetProject = %v, %v", proj, err)
	}
	if _, _, pErr := mgmt.Projects.GetProject(ctx, "missingprojectref000"); !errors.Is(pErr, supabase.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", pErr)
	}
	if _, _, pErr := mgmt.Projects.DeleteProject(ctx, "abcdefghijklmnopqrst"); pErr != nil {
		t.Fatalf("DeleteProject: %v", pErr)
	}
	if _, _, pErr := mgmt.Projects.DeleteProject(ctx, "abcdefghijklmnopqrst"); !errors.Is(pErr, supabase.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second delete, got %v", pErr)
	}
	if _, _, pErr := mgmt.Profile.GetProfile(ctx); !errors.Is(pErr, supabase.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for unstubbed management route, got %v", pErr)
	}

	// Queues API.
	queues, err := srv.QueuesClient()
	if err != nil {
		t.Fatalf("QueuesClient: %v", err)
	}
	type job struct {
		Task string `json:"task"`
	}
	id1, _, err := supabase.SendQueueMessage(ctx, queues, "jobs", job{Task: "a"}, 0)
	if err != nil || id1 != 1 {
		t.Fatalf("SendQueueMessage = %d, %v", id1, err)
	}
	ids, _, err := supabase.SendQueueBatch(ctx, queues, "jobs", []job{{Task: "b"}, {Task: "c"}}, 0)
	if err != nil || len(ids) != 2 {
		t.Fatalf("SendQueueBatch = %v, %v", ids, err)
	}
	msgs, _, err := supabase.ReadQueueMessages[job](ctx, queues, "jobs", 30, 1)
	if err != nil || len(msgs) != 1 || msgs[0].MsgID != 1 || msgs[0].ReadCt != 1 || msgs[0].Message.Task != "a" {
		t.Fatalf("ReadQueueMessages = %+v, %v", msgs, err)
	}
	archived, _, err := queues.Archive(ctx, "jobs", 1)
	if err != nil || !archived {
		t.Fatalf("Archive = %v, %v", archived, err)
	}
	popped, _, err := supabase.PopQueueMessage[job](ctx, queues, "jobs")
	if err != nil || popped == nil || popped.Message.Task != "b" {
		t.Fatalf("PopQueueMessage = %+v, %v", popped, err)
	}
	deleted, _, err := queues.Delete(ctx, "jobs", ids[1])
	if err != nil || !deleted {
		t.Fatalf("Delete = %v, %v", deleted, err)
	}
	emptyPop, _, err := supabase.PopQueueMessage[job](ctx, queues, "jobs")
	if err != nil || emptyPop != nil {
		t.Fatalf("empty PopQueueMessage = %+v, %v", emptyPop, err)
	}

	// Edge Functions API.
	fns, err := srv.FunctionsClient()
	if err != nil {
		t.Fatalf("FunctionsClient: %v", err)
	}
	txt, _, err := fns.InvokeText(ctx, "hello", nil)
	if err != nil || txt != "world" {
		t.Fatalf("InvokeText = %q, %v", txt, err)
	}
	if _, _, err := fns.InvokeText(ctx, "missing", nil); !errors.Is(err, supabase.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for missing function, got %v", err)
	}

	// Strict auth and error branches via direct HTTP requests.
	hc := &http.Client{}
	checkStatus := func(method, path string, hdrs map[string]string, body string, want int) {
		t.Helper()
		req, _ := http.NewRequestWithContext(ctx, method, srv.URL()+path, strings.NewReader(body))
		for k, v := range hdrs {
			req.Header.Set(k, v)
		}
		resp, err := hc.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%s %s status = %d, want %d", method, path, resp.StatusCode, want)
		}
	}

	checkStatus(http.MethodGet, "/unknown", nil, "", http.StatusNotFound)
	checkStatus(http.MethodGet, "/v1/projects", map[string]string{"Authorization": "Bearer wrong"}, "", http.StatusUnauthorized)
	checkStatus(http.MethodGet, "/v1/projects", map[string]string{"Authorization": "Bearer sbp_custom_tok", "apikey": "sb_secret_custom_key"}, "", http.StatusBadRequest)
	checkStatus(http.MethodPost, "/rest/v1/rpc/send", map[string]string{"apikey": "wrong"}, `{}`, http.StatusUnauthorized)
	checkStatus(http.MethodPost, "/rest/v1/rpc/send", map[string]string{"apikey": "sb_secret_custom_key", "Authorization": "Bearer sb_secret_custom_key"}, `{}`, http.StatusUnauthorized)
	checkStatus(http.MethodPost, "/rest/v1/rpc/send", map[string]string{"apikey": "sb_secret_custom_key", "Authorization": "Bearer wrong.jwt"}, `{}`, http.StatusUnauthorized)
	checkStatus(http.MethodGet, "/rest/v1/rpc/send", map[string]string{"apikey": "sb_secret_custom_key", "Authorization": "Bearer user.jwt.token"}, "", http.StatusMethodNotAllowed)
	checkStatus(http.MethodPost, "/rest/v1/rpc/send", map[string]string{"apikey": "sb_secret_custom_key", "Authorization": "Bearer user.jwt.token"}, `{}`, http.StatusNotAcceptable)

	qHdr := map[string]string{
		"apikey":          "sb_secret_custom_key",
		"Authorization":   "Bearer user.jwt.token",
		"Content-Profile": "pgmq_public",
		"Accept-Profile":  "pgmq_public",
	}
	checkStatus(http.MethodPost, "/rest/v1/rpc/send", qHdr, `{bad`, http.StatusBadRequest)
	checkStatus(http.MethodPost, "/rest/v1/rpc/send_batch", qHdr, `{bad`, http.StatusBadRequest)
	checkStatus(http.MethodPost, "/rest/v1/rpc/read", qHdr, `{bad`, http.StatusBadRequest)
	checkStatus(http.MethodPost, "/rest/v1/rpc/pop", qHdr, `{bad`, http.StatusBadRequest)
	checkStatus(http.MethodPost, "/rest/v1/rpc/archive", qHdr, `{bad`, http.StatusBadRequest)
	checkStatus(http.MethodPost, "/rest/v1/rpc/delete", qHdr, `{bad`, http.StatusBadRequest)
	checkStatus(http.MethodPost, "/rest/v1/rpc/unknown_fn", qHdr, `{}`, http.StatusNotFound)
	checkStatus(http.MethodPost, "/functions/v1/hello", map[string]string{"apikey": "wrong"}, "", http.StatusUnauthorized)

	// Custom handler hook.
	srv.SetHandler(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	checkStatus(http.MethodGet, "/v1/projects", nil, "", http.StatusTeapot)
	srv.SetHandler(nil)
}
