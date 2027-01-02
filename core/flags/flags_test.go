package flags

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func TestFailClosedAndKillSwitch(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	// Flag desconhecida -> fail-closed
	res, err := svc.Evaluate(ctx, "nao-existe", EvalContext{SubjectID: "u1"})
	if err != nil {
		t.Fatalf("Evaluate desconhecida retornou erro inesperado: %v", err)
	}
	if res.Enabled || res.Reason != ReasonNotFound {
		t.Fatalf("esperava fail-closed not_found, obteve: %+v", res)
	}

	// Sem tenant no contexto -> erro
	if _, err := svc.Evaluate(context.Background(), "x", EvalContext{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("esperava ErrMissingTenant, obteve: %v", err)
	}

	// Kill switch global
	err = svc.UpsertFlag(ctx, Flag{
		Key:          "new_checkout",
		Name:         "Novo Checkout",
		Kind:         FlagKindBool,
		Enabled:      false,
		DefaultValue: true,
		TenantOverrides: map[string]any{
			"acme": true,
		},
	})
	if err != nil {
		t.Fatalf("UpsertFlag: %v", err)
	}
	res, err = svc.Evaluate(ctx, "new_checkout", EvalContext{SubjectID: "u1"})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if res.Enabled || res.Reason != ReasonKillSwitch {
		t.Fatalf("kill switch deve prevalecer sobre override, obteve: %+v", res)
	}
}

func TestTenantOverrideAndIsolation(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctxAcme := tenant.MustWithTenant(context.Background(), "acme")
	ctxOther := tenant.MustWithTenant(context.Background(), "globex")

	err := svc.UpsertFlag(ctxAcme, Flag{
		Key:          "beta_ui",
		Name:         "Beta UI",
		Kind:         FlagKindBool,
		Enabled:      true,
		DefaultValue: false,
		TenantOverrides: map[string]any{
			"acme": true,
		},
	})
	if err != nil {
		t.Fatalf("UpsertFlag: %v", err)
	}

	res, err := svc.Evaluate(ctxAcme, "beta_ui", EvalContext{SubjectID: "u1"})
	if err != nil || !res.Enabled || res.Reason != ReasonTenantOverride {
		t.Fatalf("esperava tenant_override true, obteve: %+v err=%v", res, err)
	}

	// Outro tenant não enxerga a flag de acme
	resOther, err := svc.Evaluate(ctxOther, "beta_ui", EvalContext{SubjectID: "u1"})
	if err != nil || resOther.Enabled || resOther.Reason != ReasonNotFound {
		t.Fatalf("isolamento multi-tenant falhou: %+v err=%v", resOther, err)
	}
}

func TestTargetingRuleOperators(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	err := svc.UpsertFlag(ctx, Flag{
		Key:          "theme_variant",
		Name:         "Variante de Tema",
		Kind:         FlagKindString,
		Enabled:      true,
		DefaultValue: "classic",
		Rules: []TargetingRule{
			{
				ID:       "r_enterprise",
				Name:     "Enterprise >= 100 assentos",
				Priority: 10,
				Enabled:  true,
				Conditions: []Condition{
					{Attribute: "plan", Operator: OpEq, Value: "enterprise"},
					{Attribute: "role", Operator: OpNeq, Value: "guest"},
					{Attribute: "env", Operator: OpIn, Values: []string{"prod", "staging"}},
					{Attribute: "email", Operator: OpContains, Value: "@acme.com"},
					{Attribute: "seats", Operator: OpGte, Value: "100"},
					{Attribute: "risk", Operator: OpLte, Value: "3"},
				},
				ServeValue: "aurora",
			},
			{
				ID:       "r_fallback_pro",
				Name:     "Pro",
				Priority: 20,
				Enabled:  true,
				Conditions: []Condition{
					{Attribute: "plan", Operator: OpEq, Value: "pro"},
				},
				ServeValue: "modern",
			},
		},
	})
	if err != nil {
		t.Fatalf("UpsertFlag: %v", err)
	}

	evalMatch := EvalContext{
		Plan: "enterprise",
		Role: "admin",
		Attributes: map[string]string{
			"env":   "prod",
			"email": "luiz@acme.com",
			"seats": "150",
			"risk":  "2",
		},
	}
	res, err := svc.Evaluate(ctx, "theme_variant", evalMatch)
	if err != nil || !res.Enabled || res.Reason != ReasonRuleMatch || res.RuleID != "r_enterprise" || res.Value != "aurora" {
		t.Fatalf("esperava r_enterprise/aurora, obteve: %+v err=%v", res, err)
	}
	if got := svc.StringValue(ctx, "theme_variant", evalMatch, "fallback"); got != "aurora" {
		t.Fatalf("StringValue: esperava aurora, obteve %q", got)
	}

	evalMiss := EvalContext{
		Plan: "free",
		Role: "viewer",
	}
	if got := svc.StringValue(ctx, "theme_variant", evalMiss, "fallback"); got != "classic" {
		t.Fatalf("StringValue miss: esperava classic, obteve %q", got)
	}
}

func TestRolloutDeterministicSHA256(t *testing.T) {
	b1 := RolloutBucket("ai_assistant", "user_42")
	b2 := RolloutBucket("ai_assistant", "user_42")
	if b1 != b2 {
		t.Fatalf("RolloutBucket não determinístico: %d != %d", b1, b2)
	}
	if b1 < 0 || b1 >= 100 {
		t.Fatalf("bucket fora de [0,99]: %d", b1)
	}

	svc := NewService(NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	_ = svc.UpsertFlag(ctx, Flag{
		Key:            "ai_assistant",
		Name:           "Assistente IA",
		Kind:           FlagKindBool,
		Enabled:        true,
		DefaultValue:   true,
		RolloutPercent: 50,
	})

	enabledCount := 0
	for i := range 200 {
		subj := "user_" + string(rune('a'+i%26)) + "_" + time.Unix(int64(i), 0).UTC().Format("150405")
		if svc.IsEnabled(ctx, "ai_assistant", EvalContext{SubjectID: subj}) {
			enabledCount++
		}
	}
	if enabledCount == 0 || enabledCount == 200 {
		t.Fatalf("distribuição de rollout suspeita: %d/200", enabledCount)
	}
}

func TestEntitlementCheckerAndIntValue(t *testing.T) {
	checker := func(_ context.Context, feature string, evalCtx EvalContext) (bool, error) {
		return feature == "api_access" && evalCtx.Plan == "pro", nil
	}
	svc := NewService(NewMemoryStore(), WithEntitlementChecker(checker))
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_ = svc.UpsertFlag(ctx, Flag{
		Key:                "rate_limit",
		Name:               "Rate Limit",
		Kind:               FlagKindInt64,
		Enabled:            true,
		DefaultValue:       int64(5000),
		EntitlementFeature: "api_access",
	})

	// Negado pelo plano
	res, _ := svc.Evaluate(ctx, "rate_limit", EvalContext{Plan: "free"})
	if res.Enabled || res.Reason != ReasonBillingEntitlement {
		t.Fatalf("esperava billing_entitlement negado, obteve: %+v", res)
	}
	if got := svc.IntValue(ctx, "rate_limit", EvalContext{Plan: "free"}, 100); got != 100 {
		t.Fatalf("IntValue negado: esperava fallback 100, obteve %d", got)
	}

	// Permitido pelo plano
	if got := svc.IntValue(ctx, "rate_limit", EvalContext{Plan: "pro"}, 100); got != 5000 {
		t.Fatalf("IntValue permitido: esperava 5000, obteve %d", got)
	}
}

func TestRequireFlagMiddlewareAndEvaluateAll(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	_ = svc.UpsertFlag(ctx, Flag{
		Key:          "export_csv",
		Name:         "Exportar CSV",
		Kind:         FlagKindBool,
		Enabled:      true,
		DefaultValue: true,
	})

	all, err := svc.EvaluateAll(ctx, EvalContext{SubjectID: "u1"})
	if err != nil || len(all) != 1 || !all["export_csv"].Enabled {
		t.Fatalf("EvaluateAll falhou: %+v err=%v", all, err)
	}

	mw := RequireFlag(svc, "export_csv", func(r *http.Request) EvalContext {
		return EvalContext{SubjectID: r.Header.Get("X-Subject")}
	}, http.StatusNotFound)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Permitido
	reqOk := httptest.NewRequest(http.MethodGet, "/export", nil).WithContext(ctx)
	recOk := httptest.NewRecorder()
	handler.ServeHTTP(recOk, reqOk)
	if recOk.Code != http.StatusOK {
		t.Fatalf("esperava 200, obteve %d", recOk.Code)
	}

	// Negado (outro tenant sem a flag)
	ctxDenied := tenant.MustWithTenant(context.Background(), "other")
	reqDenied := httptest.NewRequest(http.MethodGet, "/export", nil).WithContext(ctxDenied)
	recDenied := httptest.NewRecorder()
	handler.ServeHTTP(recDenied, reqDenied)
	if recDenied.Code != http.StatusNotFound {
		t.Fatalf("esperava 404, obteve %d", recDenied.Code)
	}
}

func TestEventBusPublishesFlagsUpdated(t *testing.T) {
	bus := events.NewBus()
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	sub, err := bus.Subscribe(ctx, EventFlagsUpdated)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer sub.Close()

	svc := NewService(NewMemoryStore(), WithEventBus(bus))

	if err := svc.UpsertFlag(ctx, Flag{Key: "ev_flag", Kind: FlagKindBool, Enabled: true, DefaultValue: true}); err != nil {
		t.Fatalf("UpsertFlag: %v", err)
	}
	if err := svc.DeleteFlag(ctx, "ev_flag"); err != nil {
		t.Fatalf("DeleteFlag: %v", err)
	}

	var count atomic.Int32
	timeout := time.After(2 * time.Second)
	for count.Load() < 2 {
		select {
		case ev := <-sub.Events():
			if ev.Topic == EventFlagsUpdated {
				count.Add(1)
			}
		case <-timeout:
			t.Fatalf("timeout aguardando eventos flags.updated: recebeu %d", count.Load())
		}
	}
}

func TestMigrationsFS(t *testing.T) {
	mfs := Migrations()
	entries, err := fs.ReadDir(mfs, ".")
	if err != nil {
		t.Fatalf("ReadDir migrations: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("esperava ao menos uma migration SQL embutida")
	}
	data, err := fs.ReadFile(mfs, "0001_create_flags_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile 0001_create_flags_tables.sql: %v", err)
	}
	if !strings.Contains(string(data), "CREATE TABLE IF NOT EXISTS feature_flags") {
		t.Fatalf("conteúdo inesperado na migration: %s", string(data))
	}
}

func TestSQLStoreNilDBAndPlaceholders(t *testing.T) {
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("esperava ErrNilDB, obteve %v", err)
	}

	var queries []string
	var mu sync.Mutex
	record := func(q string) {
		mu.Lock()
		defer mu.Unlock()
		queries = append(queries, q)
	}

	db := sql.OpenDB(&stubConnector{onExec: record, onQuery: record})
	defer db.Close()

	ctx := context.Background()
	f := Flag{ID: "acme:f1", TenantID: "acme", Key: "f1", Name: "F1", Kind: FlagKindBool, Enabled: true, DefaultValue: true}

	// Default '?'
	sMy, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	_ = sMy.UpsertFlag(ctx, f)
	_ = sMy.DeleteFlag(ctx, "acme", "f1")

	// Postgres '$1'
	sPg, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore postgres: %v", err)
	}
	_ = sPg.UpsertFlag(ctx, f)
	_ = sPg.DeleteFlag(ctx, "acme", "f1")

	mu.Lock()
	defer mu.Unlock()
	if len(queries) < 4 {
		t.Fatalf("esperava 4 queries, obteve %d", len(queries))
	}
	if !strings.Contains(queries[0], "?") {
		t.Fatalf("esperava placeholder '?', obteve: %s", queries[0])
	}
	if !strings.Contains(queries[2], "$1") || !strings.Contains(queries[3], "$1") {
		t.Fatalf("esperava placeholder '$1', obteve: %s | %s", queries[2], queries[3])
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := "flag_conc"
			_ = svc.UpsertFlag(ctx, Flag{
				Key:            key,
				Name:           "Conc",
				Kind:           FlagKindBool,
				Enabled:        true,
				DefaultValue:   id%2 == 0,
				RolloutPercent: 50,
			})
			_ = svc.IsEnabled(ctx, key, EvalContext{SubjectID: "u"})
			_, _ = svc.EvaluateAll(ctx, EvalContext{SubjectID: "u"})
		}(i)
	}
	wg.Wait()
}

// stubConnector implementa driver.Connector em memória apenas para inspecionar
// placeholders SQL gerados pelo SQLStore sem CGO.
type stubConnector struct {
	onExec  func(string)
	onQuery func(string)
}

func (c *stubConnector) Connect(context.Context) (driver.Conn, error) {
	return &stubConn{onExec: c.onExec, onQuery: c.onQuery}, nil
}
func (c *stubConnector) Driver() driver.Driver { return stubDriver{} }

type stubDriver struct{}

func (stubDriver) Open(string) (driver.Conn, error) { return nil, errors.New("unused") }

type stubConn struct {
	onExec  func(string)
	onQuery func(string)
}

func (c *stubConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unused") }
func (c *stubConn) Close() error                        { return nil }
func (c *stubConn) Begin() (driver.Tx, error)           { return nil, errors.New("unused") }
func (c *stubConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	if c.onExec != nil {
		c.onExec(query)
	}
	return driver.RowsAffected(1), nil
}
func (c *stubConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	if c.onQuery != nil {
		c.onQuery(query)
	}
	return &emptyRows{}, nil
}

type emptyRows struct{}

func (*emptyRows) Columns() []string         { return []string{} }
func (*emptyRows) Close() error              { return nil }
func (*emptyRows) Next([]driver.Value) error { return io.EOF }
