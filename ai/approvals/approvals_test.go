package approvals_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/ai/approvals"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func TestPoliciesAndWildcards(t *testing.T) {
	svc := approvals.NewService(approvals.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_, err := svc.SetPolicy(ctx, approvals.ToolPolicy{
		ToolPattern: "*",
		Decision:    approvals.PolicyRequireApproval,
	})
	if err != nil {
		t.Fatalf("SetPolicy wildcard: %v", err)
	}
	_, err = svc.SetPolicy(ctx, approvals.ToolPolicy{
		ToolPattern: "stripe_*",
		Decision:    approvals.PolicyDeny,
	})
	if err != nil {
		t.Fatalf("SetPolicy stripe_*: %v", err)
	}
	_, err = svc.SetPolicy(ctx, approvals.ToolPolicy{
		AgentID:     "billing",
		ToolPattern: "stripe_get_balance",
		Decision:    approvals.PolicyAutoApprove,
	})
	if err != nil {
		t.Fatalf("SetPolicy exact agent: %v", err)
	}

	d, _, err := svc.EvaluatePolicy(ctx, "billing", "stripe_get_balance")
	if err != nil || d != approvals.PolicyAutoApprove {
		t.Fatalf("expected auto_approve, got %q err=%v", d, err)
	}
	d, _, err = svc.EvaluatePolicy(ctx, "billing", "stripe_charge")
	if err != nil || d != approvals.PolicyDeny {
		t.Fatalf("expected deny, got %q err=%v", d, err)
	}
	d, _, err = svc.EvaluatePolicy(ctx, "support", "asaas_create_charge")
	if err != nil || d != approvals.PolicyRequireApproval {
		t.Fatalf("expected require_approval, got %q err=%v", d, err)
	}

	policies, err := svc.ListPolicies(ctx, "billing")
	if err != nil || len(policies) != 3 {
		t.Fatalf("expected 3 policies, got %d err=%v", len(policies), err)
	}
}

func TestLifecycleApproveRejectExpireExecuteAndEvents(t *testing.T) {
	bus := events.NewBus()
	defer bus.Close()

	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	svc := approvals.NewService(
		approvals.NewMemoryStore(),
		approvals.WithEventBus(bus),
		approvals.WithClock(func() time.Time { return now }),
		approvals.WithDefaultTTL(10*time.Minute),
	)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	sub, err := bus.Subscribe(ctx, "ai.approval.*")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer sub.Close()

	// 1. Request + Approve with EditedArguments + MarkExecuted (success)
	req1, err := svc.RequestApproval(ctx, approvals.ApprovalRequest{
		AgentID:    "billing",
		SessionID:  "sess_1",
		ToolName:   "asaas_create_charge",
		ServerName: "asaas",
		Summary:    "Criar cobrança de R$ 500,00",
		Arguments:  json.RawMessage(`{"value":500}`),
	})
	if err != nil {
		t.Fatalf("RequestApproval req1: %v", err)
	}
	pending, err := svc.ListPending(ctx, "billing", 10)
	if err != nil || len(pending) != 1 {
		t.Fatalf("expected 1 pending, got %d err=%v", len(pending), err)
	}

	edited := json.RawMessage(`{"value":350}`)
	approved, err := svc.Approve(ctx, req1.ID, "luiz", edited, "desconto aprovado")
	if err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if approved.Status != approvals.StatusApproved {
		t.Fatalf("expected approved, got %q", approved.Status)
	}
	if string(approved.EffectiveArguments()) != `{"value":350}` {
		t.Fatalf("unexpected effective args: %s", approved.EffectiveArguments())
	}

	executed, err := svc.MarkExecuted(ctx, req1.ID, json.RawMessage(`{"charge_id":"ch_1"}`), nil)
	if err != nil || executed.Status != approvals.StatusExecuted {
		t.Fatalf("MarkExecuted: status=%q err=%v", executed.Status, err)
	}

	// 2. Request + Reject
	req2, err := svc.RequestApproval(ctx, approvals.ApprovalRequest{
		AgentID:  "billing",
		ToolName: "asaas_delete_customer",
		Summary:  "Remover cliente",
	})
	if err != nil {
		t.Fatalf("RequestApproval req2: %v", err)
	}
	rejected, err := svc.Reject(ctx, req2.ID, "luiz", "cliente ativo")
	if err != nil || rejected.Status != approvals.StatusRejected {
		t.Fatalf("Reject: status=%q err=%v", rejected.Status, err)
	}
	if _, err := svc.Approve(ctx, req2.ID, "luiz", nil, ""); !errors.Is(err, approvals.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}

	// 3. Request + ExpireOverdue
	_, err = svc.RequestApproval(ctx, approvals.ApprovalRequest{
		AgentID:  "billing",
		ToolName: "asaas_refund",
		Summary:  "Estorno pendente",
	})
	if err != nil {
		t.Fatalf("RequestApproval req3: %v", err)
	}
	now = now.Add(15 * time.Minute)
	count, err := svc.ExpireOverdue(ctx)
	if err != nil || count != 1 {
		t.Fatalf("expected 1 expired, got %d err=%v", count, err)
	}

	// Verify events arrived
	wantTopics := []string{
		approvals.EventRequested,
		approvals.EventApproved,
		approvals.EventExecuted,
		approvals.EventRequested,
		approvals.EventRejected,
		approvals.EventRequested,
		approvals.EventExpired,
	}
	for i, want := range wantTopics {
		select {
		case ev := <-sub.Events():
			if ev.Topic != want {
				t.Fatalf("event[%d]: want %q, got %q", i, want, ev.Topic)
			}
		case <-time.After(time.Second):
			t.Fatalf("timeout waiting for event[%d] %q", i, want)
		}
	}
}

func TestApprovalGate(t *testing.T) {
	svc := approvals.NewService(approvals.NewMemoryStore())
	gate := approvals.NewApprovalGate(svc)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_, _ = svc.SetPolicy(ctx, approvals.ToolPolicy{ToolPattern: "read_*", Decision: approvals.PolicyAutoApprove})
	_, _ = svc.SetPolicy(ctx, approvals.ToolPolicy{ToolPattern: "drop_*", Decision: approvals.PolicyDeny})
	_, _ = svc.SetPolicy(ctx, approvals.ToolPolicy{ToolPattern: "asaas_create_*", Decision: approvals.PolicyRequireApproval})

	res, err := gate.CheckOrRequest(ctx, "agent1", "s1", "read_orders", "crm", "Ler pedidos", json.RawMessage(`{"limit":5}`))
	if err != nil || !res.Allowed || res.Pending {
		t.Fatalf("read_orders: unexpected res=%+v err=%v", res, err)
	}

	res, err = gate.CheckOrRequest(ctx, "agent1", "s1", "drop_table", "db", "Apagar tabela", nil)
	if !errors.Is(err, approvals.ErrDeniedByPolicy) || res.Allowed {
		t.Fatalf("drop_table: expected ErrDeniedByPolicy, got res=%+v err=%v", res, err)
	}

	res, err = gate.CheckOrRequest(ctx, "agent1", "s1", "asaas_create_charge", "asaas", "Criar cobrança", json.RawMessage(`{"value":100}`))
	if err != nil || res.Allowed || !res.Pending || res.Request == nil {
		t.Fatalf("asaas_create_charge: unexpected res=%+v err=%v", res, err)
	}
}

func TestMultiTenantFailClosedAndIsolation(t *testing.T) {
	svc := approvals.NewService(approvals.NewMemoryStore())

	if _, err := svc.ListPending(context.Background(), "", 10); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}

	ctxA := tenant.MustWithTenant(context.Background(), "tenant-a")
	ctxB := tenant.MustWithTenant(context.Background(), "tenant-b")

	reqA, err := svc.RequestApproval(ctxA, approvals.ApprovalRequest{
		AgentID:  "a1",
		ToolName: "send_email",
		Summary:  "Email tenant A",
	})
	if err != nil {
		t.Fatalf("RequestApproval A: %v", err)
	}
	if _, err := svc.Get(ctxB, reqA.ID); !errors.Is(err, approvals.ErrNotFound) {
		t.Fatalf("expected tenant-b Get to return ErrNotFound, got %v", err)
	}
	listB, err := svc.ListPending(ctxB, "", 10)
	if err != nil || len(listB) != 0 {
		t.Fatalf("expected tenant-b ListPending empty, got %d err=%v", len(listB), err)
	}
}

func TestMigrationsFS(t *testing.T) {
	mfs := approvals.Migrations()
	entries, err := fs.ReadDir(mfs, ".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least one migration file")
	}
	data, err := fs.ReadFile(mfs, "0001_create_approvals_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	sqlText := string(data)
	for _, want := range []string{"ai_approval_policies", "ai_approval_requests", "tenant_id"} {
		if !strings.Contains(sqlText, want) {
			t.Fatalf("migration missing %q", want)
		}
	}
}

func TestSQLStorePlaceholdersAndNilDB(t *testing.T) {
	if _, err := approvals.NewSQLStore(nil); !errors.Is(err, approvals.ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	rec := &recordingDriver{}
	db := sql.OpenDB(&recordingConnector{drv: rec})
	defer db.Close()

	// Test SQLite (?) placeholders
	sqliteStore, err := approvals.NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore sqlite: %v", err)
	}
	_, _ = sqliteStore.UpsertPolicy(context.Background(), approvals.ToolPolicy{
		ID:          "pol_1",
		TenantID:    "acme",
		ToolPattern: "stripe_*",
		Decision:    approvals.PolicyDeny,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	})
	if len(rec.queries) == 0 || !strings.Contains(rec.queries[0], "?") {
		t.Fatalf("expected '?' placeholder in sqlite query, got %v", rec.queries)
	}

	// Test Postgres ($1) placeholders
	rec.reset()
	pgStore, err := approvals.NewSQLStore(db, approvals.WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore pg: %v", err)
	}
	_, _ = pgStore.UpsertPolicy(context.Background(), approvals.ToolPolicy{
		ID:          "pol_2",
		TenantID:    "acme",
		ToolPattern: "asaas_*",
		Decision:    approvals.PolicyRequireApproval,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	})
	if len(rec.queries) == 0 || !strings.Contains(rec.queries[0], "$1") || strings.Contains(rec.queries[0], "?") {
		t.Fatalf("expected '$1' placeholder in postgres query, got %v", rec.queries)
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := approvals.NewService(approvals.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			req, err := svc.RequestApproval(ctx, approvals.ApprovalRequest{
				AgentID:  "worker",
				ToolName: "asaas_create_charge",
				Summary:  "Cobrança concorrente",
			})
			if err != nil {
				t.Errorf("goroutine %d RequestApproval: %v", n, err)
				return
			}
			if _, err := svc.ListPending(ctx, "worker", 50); err != nil {
				t.Errorf("goroutine %d ListPending: %v", n, err)
			}
			if n%2 == 0 {
				if _, err := svc.Approve(ctx, req.ID, "reviewer", nil, "ok"); err != nil {
					t.Errorf("goroutine %d Approve: %v", n, err)
				}
			} else {
				if _, err := svc.Reject(ctx, req.ID, "reviewer", "nope"); err != nil {
					t.Errorf("goroutine %d Reject: %v", n, err)
				}
			}
		}(i)
	}
	wg.Wait()
}

// --- minimal fake database/sql driver for offline SQLStore verification ---

type recordingDriver struct {
	mu      sync.Mutex
	queries []string
}

func (r *recordingDriver) record(q string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.queries = append(r.queries, q)
}

func (r *recordingDriver) reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.queries = nil
}

type recordingConnector struct{ drv *recordingDriver }

func (c *recordingConnector) Connect(context.Context) (driver.Conn, error) {
	return &recordingConn{drv: c.drv}, nil
}
func (c *recordingConnector) Driver() driver.Driver { return nil }

type recordingConn struct{ drv *recordingDriver }

func (c *recordingConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unused") }
func (c *recordingConn) Close() error                        { return nil }
func (c *recordingConn) Begin() (driver.Tx, error)           { return nil, errors.New("unused") }
func (c *recordingConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.drv.record(query)
	return driver.RowsAffected(0), nil
}
func (c *recordingConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	c.drv.record(query)
	return &emptyRows{}, nil
}

type emptyRows struct{}

func (e *emptyRows) Columns() []string         { return []string{} }
func (e *emptyRows) Close() error              { return nil }
func (e *emptyRows) Next([]driver.Value) error { return io.EOF }
