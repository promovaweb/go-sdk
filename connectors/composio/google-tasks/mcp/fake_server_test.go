package tasksmcp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
)

// fakeConnectedAccount represents a connected account served by fakeComposioServer.
type fakeConnectedAccount struct {
	// ID is the connected account identifier.
	ID string
	// UserID is the owning Composio user identifier.
	UserID string
	// ToolkitSlug is the Composio toolkit slug (expected "googletasks").
	ToolkitSlug string
}

// fakeComposioServer is an honest in-memory test server mimicking Composio's
// Connected Accounts API and Google Tasks tool execution endpoint.
type fakeComposioServer struct {
	// mu protects all mutable fields below.
	mu sync.Mutex
	// server is the underlying httptest.Server.
	server *httptest.Server
	// connectedAccounts lists registered connected accounts.
	connectedAccounts []fakeConnectedAccount
	// connectedErrStatus, when non-zero, forces an HTTP error on connected accounts list.
	connectedErrStatus int
	// handlers overrides individual Google Tasks tool slugs during a test.
	handlers map[string]func(args map[string]any) (int, map[string]any)
	// calls records every executed tool slug in order.
	calls []string
}

// newFakeComposioServer starts a fake Composio server with one valid Google
// Tasks connected account ("ca_tasks_1" for "usr_1").
func newFakeComposioServer(t *testing.T) *fakeComposioServer {
	t.Helper()
	f := &fakeComposioServer{
		connectedAccounts: []fakeConnectedAccount{
			{ID: "ca_tasks_1", UserID: "usr_1", ToolkitSlug: "googletasks"},
		},
		handlers: make(map[string]func(args map[string]any) (int, map[string]any)),
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	return f
}

// URL returns the base URL of the fake Composio server.
func (f *fakeComposioServer) URL() string {
	return f.server.URL
}

// setHandler registers a custom response handler for a Google Tasks tool slug.
func (f *fakeComposioServer) setHandler(slug string, fn func(args map[string]any) (int, map[string]any)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.handlers[slug] = fn
}

// serveHTTP dispatches Composio connected account list and tool execute calls.
func (f *fakeComposioServer) serveHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/connected_accounts") {
		f.mu.Lock()
		errStatus := f.connectedErrStatus
		accounts := append([]fakeConnectedAccount(nil), f.connectedAccounts...)
		f.mu.Unlock()

		if errStatus != 0 {
			w.WriteHeader(errStatus)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{
					"message": "connected accounts error",
					"code":    "UPSTREAM_ERROR",
				},
			})
			return
		}

		items := make([]map[string]any, 0, len(accounts))
		for _, ca := range accounts {
			item := map[string]any{
				"id":      ca.ID,
				"user_id": ca.UserID,
				"status":  "ACTIVE",
			}
			if ca.ToolkitSlug != "" {
				item["toolkit"] = map[string]any{"slug": ca.ToolkitSlug}
			}
			items = append(items, item)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": items,
		})
		return
	}

	const execPrefix = "/api/v3.1/tools/execute/"
	if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, execPrefix) {
		slug := strings.TrimPrefix(r.URL.Path, execPrefix)
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)

		f.mu.Lock()
		f.calls = append(f.calls, slug)
		fn := f.handlers[slug]
		f.mu.Unlock()

		if fn == nil {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{"message": "unhandled slug " + slug},
			})
			return
		}
		status, resp := fn(body.Arguments)
		if status == 0 {
			status = http.StatusOK
		}
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(resp)
		return
	}

	w.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "not found"}})
}

// newTestRegistry builds an AccountRegistry pointing to f with one registered
// account ("pessoal") under subject "local".
func newTestRegistry(t *testing.T, f *fakeComposioServer) *AccountRegistry {
	t.Helper()
	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "pessoal",
		Label:              "Tarefas Pessoais",
		APIKey:             composio.NewSecret("test-composio-key-12345"),
		UserID:             "usr_1",
		ConnectedAccountID: "ca_tasks_1",
		BaseURL:            f.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	return reg
}
