package cloudflare_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/workflow"
	"github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare"
)

type mockCFServer struct {
	mu        sync.RWMutex
	kv        map[string][]byte
	instances map[string]cloudflare.Instance
	events    []recordedEvent
	token     string
	server    *httptest.Server
}

type recordedEvent struct {
	WorkflowName string
	InstanceID   string
	EventType    string
	Payload      json.RawMessage
}

func newMockCFServer(t *testing.T, token string) *mockCFServer {
	t.Helper()
	m := &mockCFServer{
		kv:        make(map[string][]byte),
		instances: make(map[string]cloudflare.Instance),
		token:     token,
	}
	m.server = httptest.NewServer(http.HandlerFunc(m.handle))
	t.Cleanup(m.server.Close)
	return m
}

func (m *mockCFServer) handle(w http.ResponseWriter, r *http.Request) {
	if got := r.Header.Get("Authorization"); got != "Bearer "+m.token {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = fmt.Fprintf(w, `{"success":false,"errors":[{"code":10000,"message":"invalid token %s"}]}`, m.token)
		return
	}

	path := r.URL.EscapedPath()

	// Workers KV: /accounts/{acc}/storage/kv/namespaces/{ns}/values/{key}
	if idx := strings.Index(path, "/storage/kv/namespaces/"); idx >= 0 {
		const marker = "/values/"
		vIdx := strings.Index(path, marker)
		if vIdx < 0 {
			http.NotFound(w, r)
			return
		}
		rawKey := path[vIdx+len(marker):]
		key, err := url.PathUnescape(rawKey)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			m.mu.Lock()
			m.kv[key] = body
			m.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"errors":[],"messages":[],"result":{}}`))
		case http.MethodGet:
			m.mu.RLock()
			val, ok := m.kv[key]
			m.mu.RUnlock()
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":10009,"message":"key not found"}]}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(val)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
		return
	}

	// Workflows API: /accounts/{acc}/workflows/{wf}/instances...
	if idx := strings.Index(path, "/workflows/"); idx >= 0 {
		rest := path[idx+len("/workflows/"):]
		parts := strings.Split(rest, "/")
		if len(parts) < 2 || parts[1] != "instances" {
			http.NotFound(w, r)
			return
		}
		wfName, _ := url.PathUnescape(parts[0])

		// POST /workflows/{wf}/instances
		if len(parts) == 2 && r.Method == http.MethodPost {
			var req struct {
				Params json.RawMessage `json:"params"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)

			now := time.Now().UTC().Truncate(time.Second)
			m.mu.Lock()
			id := fmt.Sprintf("inst-%d", len(m.instances)+1)
			inst := cloudflare.Instance{
				ID:        id,
				Status:    "queued",
				VersionID: "v1",
				Params:    req.Params,
				Queued:    &now,
			}
			m.instances[wfName+"/"+id] = inst
			m.mu.Unlock()

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"errors":  []any{},
				"result":  inst,
			})
			return
		}

		// GET /workflows/{wf}/instances/{id}
		if len(parts) == 3 && r.Method == http.MethodGet {
			instID, _ := url.PathUnescape(parts[2])
			m.mu.RLock()
			inst, ok := m.instances[wfName+"/"+instID]
			m.mu.RUnlock()
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":10200,"message":"instance not found"}]}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"errors":  []any{},
				"result":  inst,
			})
			return
		}

		// POST /workflows/{wf}/instances/{id}/events/{event_type}
		if len(parts) == 5 && parts[3] == "events" && r.Method == http.MethodPost {
			instID, _ := url.PathUnescape(parts[2])
			eventType, _ := url.PathUnescape(parts[4])
			body, _ := io.ReadAll(r.Body)

			m.mu.Lock()
			_, ok := m.instances[wfName+"/"+instID]
			if ok {
				m.events = append(m.events, recordedEvent{
					WorkflowName: wfName,
					InstanceID:   instID,
					EventType:    eventType,
					Payload:      body,
				})
			}
			m.mu.Unlock()

			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":10200,"message":"instance not found"}]}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"errors":[],"result":{}}`))
			return
		}
	}

	http.NotFound(w, r)
}

func TestKVStateStoreValidation(t *testing.T) {
	if _, err := cloudflare.NewStateStore(cloudflare.KVConfig{}); !errors.Is(err, cloudflare.ErrMissingAccountID) {
		t.Fatalf("expected ErrMissingAccountID, got %v", err)
	}
	if _, err := cloudflare.NewStateStore(cloudflare.KVConfig{AccountID: "acc"}); !errors.Is(err, cloudflare.ErrMissingNamespaceID) {
		t.Fatalf("expected ErrMissingNamespaceID, got %v", err)
	}
	if _, err := cloudflare.NewStateStore(cloudflare.KVConfig{AccountID: "acc", NamespaceID: "ns"}); !errors.Is(err, cloudflare.ErrMissingAPIToken) {
		t.Fatalf("expected ErrMissingAPIToken, got %v", err)
	}
}

func TestKVStateStoreWithWorkflowEngine(t *testing.T) {
	const token = "cf-secret-token-123"
	mock := newMockCFServer(t, token)

	store, err := cloudflare.NewStateStore(
		cloudflare.KVConfig{
			AccountID:   "acc_123",
			NamespaceID: "ns_456",
			APIToken:    token,
		},
		cloudflare.WithBaseURL(mock.server.URL),
		cloudflare.WithKeyPrefix("wf-test"),
		cloudflare.WithHTTPClient(mock.server.Client()),
	)
	if err != nil {
		t.Fatalf("NewStateStore: %v", err)
	}

	// Missing execution returns workflow.ErrNotFound.
	if _, err := store.Get(context.Background(), "does-not-exist"); !errors.Is(err, workflow.ErrNotFound) {
		t.Fatalf("expected workflow.ErrNotFound, got %v", err)
	}
	if _, err := store.Get(context.Background(), "   "); !errors.Is(err, cloudflare.ErrInvalidID) {
		t.Fatalf("expected ErrInvalidID, got %v", err)
	}
	if err := store.Save(context.Background(), workflow.ExecutionReport{}); !errors.Is(err, cloudflare.ErrInvalidID) {
		t.Fatalf("expected ErrInvalidID on empty report ID, got %v", err)
	}

	engine := workflow.NewEngine(
		workflow.WithStore(store),
		workflow.WithIDGenerator(func() string { return "exec-001" }),
	)

	def := workflow.New("order-checkout").
		Step(workflow.Step{
			Name: "reserve-stock",
			Run: func(ctx context.Context, state *workflow.State) error {
				state.Set("reserved", true)
				return nil
			},
		}).
		Step(workflow.Step{
			Name: "charge-card",
			Run: func(ctx context.Context, state *workflow.State) error {
				state.Set("charged", true)
				return nil
			},
		})

	ctx := workflow.WithTenantID(context.Background(), "tenant-acme")
	report, err := engine.Execute(ctx, def, map[string]any{"order_id": "ord-42"})
	if err != nil {
		t.Fatalf("engine.Execute: %v", err)
	}
	if report.Status != workflow.StatusCompleted {
		t.Fatalf("expected StatusCompleted, got %s", report.Status)
	}

	loaded, err := store.Get(context.Background(), "exec-001")
	if err != nil {
		t.Fatalf("store.Get: %v", err)
	}
	if loaded.ID != "exec-001" || loaded.WorkflowName != "order-checkout" || loaded.TenantID != "tenant-acme" {
		t.Fatalf("unexpected loaded report: %+v", loaded)
	}
	if loaded.Status != workflow.StatusCompleted || len(loaded.Steps) != 2 {
		t.Fatalf("unexpected loaded steps/status: %+v", loaded)
	}

	// Verify key prefix was applied in KV.
	mock.mu.RLock()
	_, hasPrefixedKey := mock.kv["wf-test:exec-001"]
	mock.mu.RUnlock()
	if !hasPrefixedKey {
		t.Fatalf("expected key wf-test:exec-001 in KV store")
	}
}

func TestWorkflowsClientLifecycle(t *testing.T) {
	const token = "cf-wf-token-999"
	mock := newMockCFServer(t, token)

	if _, err := cloudflare.NewClient(cloudflare.WorkflowsConfig{}); !errors.Is(err, cloudflare.ErrMissingAccountID) {
		t.Fatalf("expected ErrMissingAccountID, got %v", err)
	}
	if _, err := cloudflare.NewClient(cloudflare.WorkflowsConfig{AccountID: "acc"}); !errors.Is(err, cloudflare.ErrMissingAPIToken) {
		t.Fatalf("expected ErrMissingAPIToken, got %v", err)
	}

	client, err := cloudflare.NewClient(
		cloudflare.WorkflowsConfig{
			AccountID: "acc_123",
			APIToken:  token,
		},
		cloudflare.WithBaseURL(mock.server.URL),
		cloudflare.WithHTTPClient(mock.server.Client()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()

	// Validation errors.
	if _, err := client.CreateInstance(ctx, "", nil); !errors.Is(err, cloudflare.ErrMissingWorkflowName) {
		t.Fatalf("expected ErrMissingWorkflowName, got %v", err)
	}
	if _, err := client.GetInstance(ctx, "wf", ""); !errors.Is(err, cloudflare.ErrMissingInstanceID) {
		t.Fatalf("expected ErrMissingInstanceID, got %v", err)
	}
	if err := client.SendEvent(ctx, "wf", "id", "", nil); !errors.Is(err, cloudflare.ErrMissingEventType) {
		t.Fatalf("expected ErrMissingEventType, got %v", err)
	}

	// CreateInstance.
	inst, err := client.CreateInstance(ctx, "invoice-sync", map[string]any{"invoice_id": "inv_7"})
	if err != nil {
		t.Fatalf("CreateInstance: %v", err)
	}
	if inst.ID == "" || inst.Status != "queued" || inst.VersionID != "v1" {
		t.Fatalf("unexpected instance: %+v", inst)
	}

	// GetInstance.
	fetched, err := client.GetInstance(ctx, "invoice-sync", inst.ID)
	if err != nil {
		t.Fatalf("GetInstance: %v", err)
	}
	if fetched.ID != inst.ID || fetched.Status != "queued" {
		t.Fatalf("unexpected fetched instance: %+v", fetched)
	}

	// SendEvent.
	if err := client.SendEvent(ctx, "invoice-sync", inst.ID, "payment.approved", map[string]any{"amount": 1500}); err != nil {
		t.Fatalf("SendEvent: %v", err)
	}

	mock.mu.RLock()
	defer mock.mu.RUnlock()
	if len(mock.events) != 1 {
		t.Fatalf("expected 1 recorded event, got %d", len(mock.events))
	}
	ev := mock.events[0]
	if ev.WorkflowName != "invoice-sync" || ev.InstanceID != inst.ID || ev.EventType != "payment.approved" {
		t.Fatalf("unexpected recorded event: %+v", ev)
	}
}

func TestTokenRedactionInAPIError(t *testing.T) {
	const secretToken = "super-secret-cf-token-xyz"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = fmt.Fprintf(w, `{"success":false,"errors":[{"code":9109,"message":"unauthorized token %s for account"}]}`, secretToken)
	}))
	t.Cleanup(srv.Close)

	store, err := cloudflare.NewStateStore(
		cloudflare.KVConfig{AccountID: "acc", NamespaceID: "ns", APIToken: secretToken},
		cloudflare.WithBaseURL(srv.URL),
	)
	if err != nil {
		t.Fatalf("NewStateStore: %v", err)
	}

	err = store.Save(context.Background(), workflow.ExecutionReport{ID: "exec-redact", Status: workflow.StatusRunning})
	var apiErr *cloudflare.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T (%v)", err, err)
	}
	if strings.Contains(apiErr.Error(), secretToken) || strings.Contains(apiErr.Message, secretToken) || strings.Contains(apiErr.Body, secretToken) {
		t.Fatalf("secret token leaked in KV APIError: %+v", apiErr)
	}
	if !strings.Contains(apiErr.Message, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in APIError.Message, got %q", apiErr.Message)
	}

	client, err := cloudflare.NewClient(
		cloudflare.WorkflowsConfig{AccountID: "acc", APIToken: secretToken},
		cloudflare.WithBaseURL(srv.URL),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.CreateInstance(context.Background(), "billing", nil)
	apiErr = nil
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError from CreateInstance, got %T (%v)", err, err)
	}
	if strings.Contains(apiErr.Error(), secretToken) || strings.Contains(apiErr.Message, secretToken) || strings.Contains(apiErr.Body, secretToken) {
		t.Fatalf("secret token leaked in WorkflowsClient APIError: %+v", apiErr)
	}
}

func TestConcurrencyRace(t *testing.T) {
	const token = "cf-race-token"
	mock := newMockCFServer(t, token)

	store, err := cloudflare.NewStateStore(
		cloudflare.KVConfig{AccountID: "acc", NamespaceID: "ns", APIToken: token},
		cloudflare.WithBaseURL(mock.server.URL),
		cloudflare.WithHTTPClient(mock.server.Client()),
	)
	if err != nil {
		t.Fatalf("NewStateStore: %v", err)
	}

	client, err := cloudflare.NewClient(
		cloudflare.WorkflowsConfig{AccountID: "acc", APIToken: token},
		cloudflare.WithBaseURL(mock.server.URL),
		cloudflare.WithHTTPClient(mock.server.Client()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	const workers = 16
	var wg sync.WaitGroup
	errCh := make(chan error, workers*2)

	for i := range workers {
		wg.Add(2)
		go func(idx int) {
			defer wg.Done()
			id := fmt.Sprintf("exec-%d", idx)
			rep := workflow.ExecutionReport{
				ID:           id,
				WorkflowName: "concurrent-wf",
				Status:       workflow.StatusCompleted,
				StartedAt:    time.Now().UTC(),
			}
			if err := store.Save(context.Background(), rep); err != nil {
				errCh <- err
				return
			}
			got, err := store.Get(context.Background(), id)
			if err != nil {
				errCh <- err
				return
			}
			if got.ID != id {
				errCh <- fmt.Errorf("expected ID %s, got %s", id, got.ID)
			}
		}(i)

		go func(idx int) {
			defer wg.Done()
			inst, err := client.CreateInstance(context.Background(), "concurrent-wf", map[string]int{"i": idx})
			if err != nil {
				errCh <- err
				return
			}
			if _, err := client.GetInstance(context.Background(), "concurrent-wf", inst.ID); err != nil {
				errCh <- err
				return
			}
			if err := client.SendEvent(context.Background(), "concurrent-wf", inst.ID, "ping", map[string]int{"i": idx}); err != nil {
				errCh <- err
			}
		}(i)
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent error: %v", err)
	}
}
