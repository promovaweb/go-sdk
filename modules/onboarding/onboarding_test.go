package onboarding_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/onboarding"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func testCtx(tenantID, actorID string) context.Context {
	ctx := tenant.MustWithTenant(context.Background(), tenantID)
	if actorID != "" {
		ctx = identity.WithActor(ctx, identity.Actor{
			ID:       actorID,
			TenantID: tenantID,
		})
	}
	return ctx
}

func TestDynamicFlowWeightsConditionsRuleEvaluatorAndDismiss(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 2, 15, 0, 0, 0, time.UTC)
	bus := events.NewBus()
	defer bus.Close()

	ctx := testCtx("acme", "usr_admin")
	sub, err := bus.Subscribe(ctx, "onboarding.*")
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}
	defer sub.Close()

	svc := onboarding.NewService(
		onboarding.NewMemoryStore(),
		onboarding.WithEventBus(bus),
		onboarding.WithClock(func() time.Time { return now }),
	)

	var whatsappConnected atomic.Bool

	err = svc.RegisterFlow(onboarding.FlowDef{
		Key:         "saas-activation",
		Title:       "Ativação da Conta",
		Description: "Primeiros passos para colocar sua operação no ar.",
		Steps: []onboarding.StepDef{
			{
				Key:       "create-workspace",
				Title:     "Criar Workspace",
				Group:     "base",
				Weight:    20,
				Required:  true,
				Order:     1,
				ActionURL: "/settings/workspace",
			},
			{
				Key:       "connect-whatsapp",
				Title:     "Conectar Orkesio WhatsApp",
				Group:     "channels",
				Weight:    50,
				Required:  true,
				Order:     2,
				ActionURL: "/integrations/orkesio",
				Evaluator: func(_ context.Context, _ onboarding.Subject, attrs map[string]any) (bool, error) {
					if v, ok := attrs["whatsapp_connected"].(bool); ok && v {
						return true, nil
					}
					return whatsappConnected.Load(), nil
				},
			},
			{
				Key:      "invite-team",
				Title:    "Convidar Equipe",
				Group:    "team",
				Weight:   30,
				Required: false,
				Order:    3,
			},
			{
				Key:      "configure-sso",
				Title:    "Configurar SAML SSO",
				Group:    "security",
				Weight:   40,
				Required: true,
				Order:    4,
				Condition: func(_ onboarding.Subject, attrs map[string]any) bool {
					plan, _ := attrs["plan"].(string)
					return plan == "enterprise"
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("RegisterFlow failed: %v", err)
	}

	subj := onboarding.Subject{Kind: onboarding.SubjectAccount, ID: "acc_101"}
	proAttrs := map[string]any{"plan": "pro"}

	// 1. Estado inicial (plano pro ignora configure-sso -> TotalWeight = 20+50+30 = 100)
	p0, err := svc.GetProgress(ctx, "saas-activation", subj, proAttrs)
	if err != nil {
		t.Fatalf("GetProgress initial failed: %v", err)
	}
	if p0.TotalWeight != 100 || p0.CompletedWeight != 0 || p0.Percent != 0 || p0.IsComplete {
		t.Fatalf("unexpected initial progress: %+v", p0)
	}
	if p0.NextRecommendedStep == nil || p0.NextRecommendedStep.Key != "create-workspace" {
		t.Fatalf("expected NextRecommendedStep=create-workspace, got %+v", p0.NextRecommendedStep)
	}

	// 2. Tentar pular etapa obrigatória falha com ErrStepNotSkippable
	if err := svc.SkipStep(ctx, "saas-activation", subj, "create-workspace"); !errors.Is(err, onboarding.ErrStepNotSkippable) {
		t.Fatalf("expected ErrStepNotSkippable, got %v", err)
	}

	// 3. Conclusão manual da 1ª etapa (peso 20 -> 20%)
	if err := svc.CompleteStep(ctx, "saas-activation", subj, "create-workspace"); err != nil {
		t.Fatalf("CompleteStep create-workspace failed: %v", err)
	}
	p1, err := svc.GetProgress(ctx, "saas-activation", subj, proAttrs)
	if err != nil {
		t.Fatalf("GetProgress p1 failed: %v", err)
	}
	if p1.Percent != 20 || p1.CompletedWeight != 20 || len(p1.CompletedSteps) != 1 {
		t.Fatalf("expected 20%% progress, got %+v", p1)
	}
	if p1.NextRecommendedStep == nil || p1.NextRecommendedStep.Key != "connect-whatsapp" {
		t.Fatalf("expected NextRecommendedStep=connect-whatsapp, got %+v", p1.NextRecommendedStep)
	}

	// 4. Pular etapa opcional invite-team (peso 30, não soma no CompletedWeight, mas sai de PendingSteps)
	if err := svc.SkipStep(ctx, "saas-activation", subj, "invite-team"); err != nil {
		t.Fatalf("SkipStep invite-team failed: %v", err)
	}
	p2, err := svc.GetProgress(ctx, "saas-activation", subj, proAttrs)
	if err != nil {
		t.Fatalf("GetProgress p2 failed: %v", err)
	}
	if p2.Percent != 20 || len(p2.SkippedSteps) != 1 || p2.IsComplete {
		t.Fatalf("expected 20%% and 1 skipped step, got %+v", p2)
	}

	// 5. RuleEvaluator passa a retornar true dinamicamente (peso +50 -> 70%, e fluxo fica IsComplete!)
	whatsappConnected.Store(true)
	p3, err := svc.GetProgress(ctx, "saas-activation", subj, proAttrs)
	if err != nil {
		t.Fatalf("GetProgress p3 failed: %v", err)
	}
	if p3.Percent != 70 || p3.CompletedWeight != 70 || !p3.IsComplete || p3.NextRecommendedStep != nil {
		t.Fatalf("expected 70%% and IsComplete=true (optional step skipped), got %+v", p3)
	}

	// 6. No plano enterprise, configure-sso entra via StepCondition -> fluxo volta a ter etapa pendente
	entAttrs := map[string]any{"plan": "enterprise"}
	pEnt, err := svc.GetProgress(ctx, "saas-activation", subj, entAttrs)
	if err != nil {
		t.Fatalf("GetProgress enterprise failed: %v", err)
	}
	if pEnt.TotalWeight != 140 || pEnt.IsComplete || pEnt.Percent != 50 {
		t.Fatalf("expected TotalWeight=140, Percent=50, IsComplete=false on enterprise, got %+v", pEnt)
	}

	// 7. ResetStep e DismissFlow
	whatsappConnected.Store(false)
	if err := svc.ResetStep(ctx, "saas-activation", subj, "invite-team"); err != nil {
		t.Fatalf("ResetStep failed: %v", err)
	}
	if err := svc.DismissFlow(ctx, "saas-activation", subj); err != nil {
		t.Fatalf("DismissFlow failed: %v", err)
	}
	pDismissed, err := svc.GetProgress(ctx, "saas-activation", subj, proAttrs)
	if err != nil {
		t.Fatalf("GetProgress after dismiss failed: %v", err)
	}
	if pDismissed.DismissedAt == nil || !pDismissed.DismissedAt.Equal(now) {
		t.Fatalf("expected DismissedAt=%v, got %+v", now, pDismissed.DismissedAt)
	}
	if len(pDismissed.SkippedSteps) != 0 {
		t.Fatalf("expected skipped steps cleared after ResetStep, got %+v", pDismissed.SkippedSteps)
	}

	// 8. Verifica eventos publicados (onboarding.step.completed e onboarding.flow.completed)
	topics := map[string]int{}
	for {
		select {
		case ev := <-sub.Events():
			topics[ev.Topic]++
		default:
			goto doneEvents
		}
	}
doneEvents:
	if topics[onboarding.EventStepCompleted] < 2 {
		t.Fatalf("expected >= 2 %s events, got %+v", onboarding.EventStepCompleted, topics)
	}
	if topics[onboarding.EventFlowCompleted] != 1 {
		t.Fatalf("expected 1 %s event, got %+v", onboarding.EventFlowCompleted, topics)
	}
}

func TestSetupWizardFullLifecycleBranchingAndIdempotentComplete(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 2, 16, 0, 0, 0, time.UTC)
	bus := events.NewBus()
	defer bus.Close()

	ctx := testCtx("acme", "usr_42")
	sub, err := bus.Subscribe(ctx, "onboarding.wizard.*")
	if err != nil {
		t.Fatalf("Subscribe wizard events failed: %v", err)
	}
	defer sub.Close()

	svc := onboarding.NewService(
		onboarding.NewMemoryStore(),
		onboarding.WithEventBus(bus),
		onboarding.WithClock(func() time.Time { return now }),
	)

	var onCompleteCalls atomic.Int32
	var completedSnapshot onboarding.WizardSession

	err = svc.RegisterWizard(onboarding.WizardDef{
		Key:         "initial-setup",
		Title:       "Configuração Inicial da Plataforma",
		Description: "Configure sua empresa, canal de atendimento e preferências.",
		Steps: []onboarding.WizardStepDef{
			{
				Key:   "company",
				Title: "Dados da Empresa",
				Fields: []onboarding.WizardField{
					{Key: "company_name", Label: "Nome da Empresa", Type: onboarding.FieldTypeText, Required: true},
					{Key: "use_whatsapp", Label: "Ativar WhatsApp?", Type: onboarding.FieldTypeBoolean, Required: false, DefaultValue: false},
				},
				Validator: func(_ context.Context, stepAnswers, _ map[string]any) error {
					name, _ := stepAnswers["company_name"].(string)
					if len(strings.TrimSpace(name)) < 3 {
						return fmt.Errorf("%w: company_name too short", onboarding.ErrInvalidInput)
					}
					return nil
				},
				NextStep: func(allAnswers map[string]any) string {
					if useWA, _ := allAnswers["use_whatsapp"].(bool); useWA {
						return "whatsapp-config"
					}
					return "team-invite"
				},
			},
			{
				Key:   "whatsapp-config",
				Title: "Credenciais Orkesio",
				Fields: []onboarding.WizardField{
					{Key: "orkesio_inbox", Label: "Inbox ID", Type: onboarding.FieldTypeText, Required: true},
				},
			},
			{
				Key:       "team-invite",
				Title:     "Convidar Colegas",
				Skippable: true,
				Fields: []onboarding.WizardField{
					{Key: "invite_emails", Label: "E-mails", Type: onboarding.FieldTypeTextarea, Required: false},
				},
			},
			{
				Key:   "preferences",
				Title: "Preferências Finais",
				Fields: []onboarding.WizardField{
					{
						Key:          "timezone",
						Label:        "Fuso Horário",
						Type:         onboarding.FieldTypeSelect,
						Required:     true,
						DefaultValue: "America/Sao_Paulo",
						Options: []onboarding.WizardFieldOption{
							{Value: "America/Sao_Paulo", Label: "Brasília (BRT)"},
							{Value: "UTC", Label: "UTC"},
						},
					},
				},
			},
		},
		OnComplete: func(_ context.Context, session onboarding.WizardSession) error {
			onCompleteCalls.Add(1)
			completedSnapshot = session
			return nil
		},
	})
	if err != nil {
		t.Fatalf("RegisterWizard failed: %v", err)
	}

	subj := onboarding.Subject{Kind: onboarding.SubjectUser, ID: "usr_42"}

	// 1. StartWizard + retomada idempotente de sessão ativa
	sess, err := svc.StartWizard(ctx, "initial-setup", subj)
	if err != nil {
		t.Fatalf("StartWizard failed: %v", err)
	}
	if sess.CurrentStepKey != "company" || sess.Status != onboarding.WizardStatusInProgress {
		t.Fatalf("unexpected initial session: %+v", sess)
	}
	if sess.Answers["timezone"] != "America/Sao_Paulo" {
		t.Fatalf("expected default timezone populated, got %+v", sess.Answers)
	}

	resumed, err := svc.StartWizard(ctx, "initial-setup", subj)
	if err != nil || resumed.ID != sess.ID {
		t.Fatalf("expected StartWizard to resume active session %s, got %+v err=%v", sess.ID, resumed, err)
	}

	// 2. PreviousStep na primeira etapa retorna ErrNoPreviousStep
	if _, err := svc.PreviousStep(ctx, sess.ID); !errors.Is(err, onboarding.ErrNoPreviousStep) {
		t.Fatalf("expected ErrNoPreviousStep on first step, got %v", err)
	}

	// 3. SaveDraft persiste rascunho sem avançar etapa
	sess, err = svc.SaveDraft(ctx, sess.ID, map[string]any{"draft_note": "retomar depois"})
	if err != nil {
		t.Fatalf("SaveDraft failed: %v", err)
	}
	loaded, err := svc.GetWizard(ctx, sess.ID)
	if err != nil || loaded.Answers["draft_note"] != "retomar depois" || loaded.CurrentStepKey != "company" {
		t.Fatalf("unexpected GetWizard after SaveDraft: %+v err=%v", loaded, err)
	}

	// 4. Validator bloqueia resposta inválida
	if _, err := svc.SubmitStep(ctx, sess.ID, map[string]any{"company_name": "AB"}); !errors.Is(err, onboarding.ErrInvalidInput) {
		t.Fatalf("expected Validator ErrInvalidInput, got %v", err)
	}

	// 5. Ramificação condicional: use_whatsapp=false pula "whatsapp-config" e vai direto para "team-invite"
	sess, err = svc.SubmitStep(ctx, sess.ID, map[string]any{
		"company_name": "Acme Cloud",
		"use_whatsapp": false,
	})
	if err != nil {
		t.Fatalf("SubmitStep company (use_whatsapp=false) failed: %v", err)
	}
	if sess.CurrentStepKey != "team-invite" {
		t.Fatalf("expected conditional branch to team-invite, got %q", sess.CurrentStepKey)
	}

	// 6. PreviousStep volta para "company" (respeitando o histórico da ramificação!) e muda para use_whatsapp=true
	sess, err = svc.PreviousStep(ctx, sess.ID)
	if err != nil {
		t.Fatalf("PreviousStep failed: %v", err)
	}
	if sess.CurrentStepKey != "company" {
		t.Fatalf("expected PreviousStep to return to company, got %q", sess.CurrentStepKey)
	}

	sess, err = svc.SubmitStep(ctx, sess.ID, map[string]any{
		"company_name": "Acme Cloud Brasil",
		"use_whatsapp": true,
	})
	if err != nil || sess.CurrentStepKey != "whatsapp-config" {
		t.Fatalf("expected branch to whatsapp-config when use_whatsapp=true, got %+v err=%v", sess, err)
	}

	// 7. Tentar CompleteWizard antes de concluir etapas obrigatórias retorna ErrWizardIncomplete
	if _, err := svc.CompleteWizard(ctx, sess.ID); !errors.Is(err, onboarding.ErrWizardIncomplete) {
		t.Fatalf("expected ErrWizardIncomplete, got %v", err)
	}

	// 8. Tentar pular etapa não skippable ("whatsapp-config") retorna ErrStepNotSkippable
	if _, err := svc.SkipWizardStep(ctx, sess.ID); !errors.Is(err, onboarding.ErrStepNotSkippable) {
		t.Fatalf("expected ErrStepNotSkippable on whatsapp-config, got %v", err)
	}

	// 9. Submete whatsapp-config -> avança para team-invite
	sess, err = svc.SubmitStep(ctx, sess.ID, map[string]any{"orkesio_inbox": "inb_999"})
	if err != nil || sess.CurrentStepKey != "team-invite" {
		t.Fatalf("SubmitStep whatsapp-config failed: %+v err=%v", sess, err)
	}

	// 10. Pula etapa opcional team-invite -> avança para preferences
	sess, err = svc.SkipWizardStep(ctx, sess.ID)
	if err != nil || sess.CurrentStepKey != "preferences" {
		t.Fatalf("SkipWizardStep team-invite failed: %+v err=%v", sess, err)
	}

	// 11. Submete última etapa preferences
	sess, err = svc.SubmitStep(ctx, sess.ID, map[string]any{"timezone": "America/Sao_Paulo"})
	if err != nil {
		t.Fatalf("SubmitStep preferences failed: %v", err)
	}

	// 12. GetReviewSummary antes de concluir
	summary, err := svc.GetReviewSummary(ctx, sess.ID)
	if err != nil {
		t.Fatalf("GetReviewSummary failed: %v", err)
	}
	if !summary.CanComplete || len(summary.Steps) != 4 || summary.AllAnswers["company_name"] != "Acme Cloud Brasil" {
		t.Fatalf("unexpected review summary: %+v", summary)
	}

	// 13. CompleteWizard idempotente (chamado 3 vezes seguidas e em paralelo -> OnComplete roda EXATAMENTE 1 vez!)
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			doneSess, cErr := svc.CompleteWizard(ctx, sess.ID)
			if cErr != nil {
				t.Errorf("CompleteWizard failed: %v", cErr)
				return
			}
			if doneSess.Status != onboarding.WizardStatusCompleted || doneSess.CompletedAt == nil {
				t.Errorf("expected completed status, got %+v", doneSess)
			}
		}()
	}
	wg.Wait()

	if gotCalls := onCompleteCalls.Load(); gotCalls != 1 {
		t.Fatalf("expected OnComplete to execute strictly once (idempotent), got %d calls", gotCalls)
	}
	if completedSnapshot.Answers["orkesio_inbox"] != "inb_999" {
		t.Fatalf("expected OnComplete snapshot to contain all answers, got %+v", completedSnapshot.Answers)
	}

	// 14. Tentativa de SaveDraft após conclusão falha com ErrWizardNotActive
	if _, err := svc.SaveDraft(ctx, sess.ID, map[string]any{"x": 1}); !errors.Is(err, onboarding.ErrWizardNotActive) {
		t.Fatalf("expected ErrWizardNotActive after completion, got %v", err)
	}

	// 15. Confere eventos emitidos
	topics := map[string]int{}
	for {
		select {
		case ev := <-sub.Events():
			topics[ev.Topic]++
		default:
			goto doneWizardEvents
		}
	}
doneWizardEvents:
	if topics[onboarding.EventWizardStepSubmitted] != 4 {
		t.Fatalf("expected 4 %s events, got %+v", onboarding.EventWizardStepSubmitted, topics)
	}
	if topics[onboarding.EventWizardCompleted] != 1 {
		t.Fatalf("expected strictly 1 %s event, got %+v", onboarding.EventWizardCompleted, topics)
	}
}

func TestMultiTenantIsolationFailClosed(t *testing.T) {
	t.Parallel()

	svc := onboarding.NewService(onboarding.NewMemoryStore())
	if err := svc.RegisterFlow(onboarding.FlowDef{
		Key:   "basic",
		Title: "Básico",
		Steps: []onboarding.StepDef{{Key: "s1", Title: "Passo 1", Weight: 100, Required: true}},
	}); err != nil {
		t.Fatalf("RegisterFlow: %v", err)
	}
	if err := svc.RegisterWizard(onboarding.WizardDef{
		Key:   "wiz",
		Title: "Wizard",
		Steps: []onboarding.WizardStepDef{{Key: "w1", Title: "Etapa 1"}},
	}); err != nil {
		t.Fatalf("RegisterWizard: %v", err)
	}

	subj := onboarding.Subject{Kind: onboarding.SubjectTenant, ID: "org_1"}
	bg := context.Background()

	// Operações sem tenant no contexto devem falhar imediatamente (fail-closed)
	if err := svc.CompleteStep(bg, "basic", subj, "s1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on CompleteStep, got %v", err)
	}
	if _, err := svc.GetProgress(bg, "basic", subj, nil); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on GetProgress, got %v", err)
	}
	if _, err := svc.StartWizard(bg, "wiz", subj); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on StartWizard, got %v", err)
	}

	ctxA := testCtx("tenant-a", "actor-a")
	ctxB := testCtx("tenant-b", "actor-b")

	if err := svc.CompleteStep(ctxA, "basic", subj, "s1"); err != nil {
		t.Fatalf("CompleteStep tenant-a failed: %v", err)
	}
	progB, err := svc.GetProgress(ctxB, "basic", subj, nil)
	if err != nil {
		t.Fatalf("GetProgress tenant-b failed: %v", err)
	}
	if progB.Percent != 0 || progB.IsComplete {
		t.Fatalf("tenant-b must not see tenant-a progress: %+v", progB)
	}

	sessA, err := svc.StartWizard(ctxA, "wiz", subj)
	if err != nil {
		t.Fatalf("StartWizard tenant-a failed: %v", err)
	}
	if _, err := svc.GetWizard(ctxB, sessA.ID); !errors.Is(err, onboarding.ErrNotFound) {
		t.Fatalf("tenant-b must not access tenant-a wizard session, got %v", err)
	}
	if _, err := svc.SubmitStep(ctxB, sessA.ID, nil); !errors.Is(err, onboarding.ErrNotFound) {
		t.Fatalf("tenant-b must not submit step on tenant-a session, got %v", err)
	}
}

// --- Driver SQL fake em memória (zero CGO) para testar SQLStore com '?' e '$1' ---

type fakeSQLDriver struct {
	mu      sync.Mutex
	queries []string
}

func (d *fakeSQLDriver) Open(string) (driver.Conn, error) {
	return &fakeSQLConn{d: d}, nil
}

type fakeSQLConn struct {
	d *fakeSQLDriver
}

func (c *fakeSQLConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (c *fakeSQLConn) Close() error                        { return nil }
func (c *fakeSQLConn) Begin() (driver.Tx, error)           { return nil, errors.New("not used") }

func (c *fakeSQLConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.d.mu.Lock()
	c.d.queries = append(c.d.queries, query)
	c.d.mu.Unlock()
	return driver.RowsAffected(1), nil
}

func (c *fakeSQLConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	c.d.mu.Lock()
	c.d.queries = append(c.d.queries, query)
	c.d.mu.Unlock()

	nowStr := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	switch {
	case strings.Contains(query, "FROM onboarding_step_states"):
		return &fakeSQLRows{
			cols: []string{"tenant_id", "flow_key", "subject_kind", "subject_id", "step_key", "status", "actor_id", "metadata_json", "updated_at"},
			rows: [][]driver.Value{{
				"t1", "flow_1", "user", "u1", "step_1", "completed", "act_1", `{"completed_via":"manual"}`, nowStr,
			}},
		}, nil
	case strings.Contains(query, "FROM onboarding_flow_dismissals"):
		return &fakeSQLRows{
			cols: []string{"tenant_id", "flow_key", "subject_kind", "subject_id", "actor_id", "dismissed_at"},
			rows: [][]driver.Value{{
				"t1", "flow_1", "user", "u1", "act_1", nowStr,
			}},
		}, nil
	case strings.Contains(query, "FROM onboarding_wizard_sessions"):
		return &fakeSQLRows{
			cols: []string{
				"id", "tenant_id", "wizard_key", "subject_kind", "subject_id", "current_step_key",
				"completed_steps_json", "skipped_steps_json", "answers_json", "status",
				"started_at", "updated_at", "completed_at",
			},
			rows: [][]driver.Value{{
				"wiz_1", "t1", "setup", "user", "u1", "step_1",
				`["step_0"]`, `[]`, `{"name":"Acme"}`, "in_progress",
				nowStr, nowStr, nil,
			}},
		}, nil
	default:
		return &fakeSQLRows{cols: []string{"id"}}, nil
	}
}

type fakeSQLRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *fakeSQLRows) Columns() []string { return r.cols }
func (r *fakeSQLRows) Close() error      { return nil }
func (r *fakeSQLRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func TestMigrationsAndSQLStorePlaceholders(t *testing.T) {
	mfs := onboarding.Migrations()
	entries, err := fs.ReadDir(mfs, ".")
	if err != nil {
		t.Fatalf("ReadDir migrations failed: %v", err)
	}
	if len(entries) == 0 || entries[0].Name() != "0001_create_onboarding_tables.sql" {
		t.Fatalf("unexpected migration entries: %+v", entries)
	}

	rawDDL, err := fs.ReadFile(mfs, "0001_create_onboarding_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile migration failed: %v", err)
	}
	ddl := string(rawDDL)
	for _, token := range []string{
		"CREATE TABLE IF NOT EXISTS onboarding_step_states",
		"CREATE TABLE IF NOT EXISTS onboarding_flow_dismissals",
		"CREATE TABLE IF NOT EXISTS onboarding_wizard_sessions",
		"tenant_id TEXT NOT NULL",
	} {
		if !strings.Contains(ddl, token) {
			t.Fatalf("DDL missing expected token %q", token)
		}
	}

	if _, err := onboarding.NewSQLStore(nil); !errors.Is(err, onboarding.ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	drvQ := &fakeSQLDriver{}
	sql.Register("onboarding_fake_q", drvQ)
	dbQ, err := sql.Open("onboarding_fake_q", "")
	if err != nil {
		t.Fatalf("sql.Open q: %v", err)
	}
	defer dbQ.Close()

	drvPG := &fakeSQLDriver{}
	sql.Register("onboarding_fake_pg", drvPG)
	dbPG, err := sql.Open("onboarding_fake_pg", "")
	if err != nil {
		t.Fatalf("sql.Open pg: %v", err)
	}
	defer dbPG.Close()

	storeQ, err := onboarding.NewSQLStore(dbQ)
	if err != nil {
		t.Fatalf("NewSQLStore q: %v", err)
	}
	storePG, err := onboarding.NewSQLStore(dbPG, onboarding.WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore pg: %v", err)
	}

	ctx := context.Background()
	now := time.Now().UTC()
	subj := onboarding.Subject{Kind: onboarding.SubjectUser, ID: "u1"}

	for _, st := range []*onboarding.SQLStore{storeQ, storePG} {
		if err := st.SaveStepState(ctx, onboarding.StepState{
			TenantID: "t1", FlowKey: "flow_1", Subject: subj, StepKey: "step_1",
			Status: onboarding.StepStatusCompleted, ActorID: "act_1",
			Metadata: map[string]any{"k": "v"}, UpdatedAt: now,
		}); err != nil {
			t.Fatalf("SaveStepState: %v", err)
		}
		if _, err := st.GetStepState(ctx, "t1", "flow_1", subj, "step_1"); err != nil {
			t.Fatalf("GetStepState: %v", err)
		}
		if list, err := st.ListStepStates(ctx, "t1", "flow_1", subj); err != nil || len(list) != 1 {
			t.Fatalf("ListStepStates: len=%d err=%v", len(list), err)
		}
		if err := st.DeleteStepState(ctx, "t1", "flow_1", subj, "step_1"); err != nil {
			t.Fatalf("DeleteStepState: %v", err)
		}
		if err := st.SaveFlowDismissal(ctx, onboarding.FlowDismissal{
			TenantID: "t1", FlowKey: "flow_1", Subject: subj, ActorID: "act_1", DismissedAt: now,
		}); err != nil {
			t.Fatalf("SaveFlowDismissal: %v", err)
		}
		if _, err := st.GetFlowDismissal(ctx, "t1", "flow_1", subj); err != nil {
			t.Fatalf("GetFlowDismissal: %v", err)
		}
		if err := st.SaveWizardSession(ctx, onboarding.WizardSession{
			ID: "wiz_1", TenantID: "t1", WizardKey: "setup", Subject: subj,
			CurrentStepKey: "step_1", CompletedSteps: []string{"step_0"},
			SkippedSteps: []string{}, Answers: map[string]any{"name": "Acme"},
			Status: onboarding.WizardStatusInProgress, StartedAt: now, UpdatedAt: now,
		}); err != nil {
			t.Fatalf("SaveWizardSession: %v", err)
		}
		if _, err := st.GetWizardSession(ctx, "t1", "wiz_1"); err != nil {
			t.Fatalf("GetWizardSession: %v", err)
		}
		if _, err := st.FindActiveWizardSession(ctx, "t1", "setup", subj); err != nil {
			t.Fatalf("FindActiveWizardSession: %v", err)
		}
	}

	drvQ.mu.Lock()
	defer drvQ.mu.Unlock()
	for _, q := range drvQ.queries {
		if !strings.Contains(q, "?") || strings.Contains(q, "$1") {
			t.Fatalf("expected '?' placeholders in default SQLStore query: %s", q)
		}
	}

	drvPG.mu.Lock()
	defer drvPG.mu.Unlock()
	for _, q := range drvPG.queries {
		if !strings.Contains(q, "$1") || strings.Contains(q, "?") {
			t.Fatalf("expected '$1' placeholders in Postgres SQLStore query: %s", q)
		}
	}
}

func TestConcurrencyRace(t *testing.T) {
	t.Parallel()

	svc := onboarding.NewService(onboarding.NewMemoryStore())
	err := svc.RegisterFlow(onboarding.FlowDef{
		Key:   "concurrent-flow",
		Title: "Fluxo Concorrente",
		Steps: []onboarding.StepDef{
			{Key: "s1", Title: "Passo 1", Weight: 50, Required: true},
			{
				Key:      "s2",
				Title:    "Passo 2",
				Weight:   50,
				Required: false,
				Evaluator: func(_ context.Context, _ onboarding.Subject, attrs map[string]any) (bool, error) {
					ok, _ := attrs["auto"].(bool)
					return ok, nil
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("RegisterFlow: %v", err)
	}

	err = svc.RegisterWizard(onboarding.WizardDef{
		Key:   "concurrent-wiz",
		Title: "Wizard Concorrente",
		Steps: []onboarding.WizardStepDef{
			{
				Key:   "step1",
				Title: "Etapa 1",
				Fields: []onboarding.WizardField{
					{Key: "name", Label: "Nome", Type: onboarding.FieldTypeText, Required: true},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("RegisterWizard: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			ctx := testCtx(fmt.Sprintf("tenant-%d", n%3), fmt.Sprintf("usr_%d", n))
			subj := onboarding.Subject{Kind: onboarding.SubjectCustom, ID: fmt.Sprintf("sub_%d", n)}

			if err := svc.CompleteStep(ctx, "concurrent-flow", subj, "s1"); err != nil {
				t.Errorf("CompleteStep: %v", err)
				return
			}
			if _, err := svc.GetProgress(ctx, "concurrent-flow", subj, map[string]any{"auto": n%2 == 0}); err != nil {
				t.Errorf("GetProgress: %v", err)
				return
			}

			sess, err := svc.StartWizard(ctx, "concurrent-wiz", subj)
			if err != nil {
				t.Errorf("StartWizard: %v", err)
				return
			}
			if _, err := svc.SaveDraft(ctx, sess.ID, map[string]any{"draft": n}); err != nil {
				t.Errorf("SaveDraft: %v", err)
				return
			}
			if _, err := svc.SubmitStep(ctx, sess.ID, map[string]any{"name": fmt.Sprintf("Org %d", n)}); err != nil {
				t.Errorf("SubmitStep: %v", err)
				return
			}
			if _, err := svc.CompleteWizard(ctx, sess.ID); err != nil {
				t.Errorf("CompleteWizard: %v", err)
				return
			}
		}(i)
	}
	wg.Wait()
}

func TestValidationEdgeCasesAndErrorPaths(t *testing.T) {
	t.Parallel()

	mem := onboarding.NewMemoryStore()
	svc := onboarding.NewService(nil) // nil store fallback para NewMemoryStore

	// Validações de RegisterFlow
	if err := svc.RegisterFlow(onboarding.FlowDef{}); !errors.Is(err, onboarding.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for empty flow, got %v", err)
	}
	if err := svc.RegisterFlow(onboarding.FlowDef{Key: "f1", Title: "F1"}); !errors.Is(err, onboarding.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for flow without steps, got %v", err)
	}
	if err := svc.RegisterFlow(onboarding.FlowDef{
		Key:   "f1",
		Title: "F1",
		Steps: []onboarding.StepDef{
			{Key: "dup", Title: "A"},
			{Key: "dup", Title: "B"},
		},
	}); !errors.Is(err, onboarding.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for duplicate step key, got %v", err)
	}

	// Validações de RegisterWizard
	if err := svc.RegisterWizard(onboarding.WizardDef{}); !errors.Is(err, onboarding.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for empty wizard, got %v", err)
	}
	if err := svc.RegisterWizard(onboarding.WizardDef{Key: "w1", Title: "W1"}); !errors.Is(err, onboarding.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for wizard without steps, got %v", err)
	}
	if err := svc.RegisterWizard(onboarding.WizardDef{
		Key:   "w1",
		Title: "W1",
		Steps: []onboarding.WizardStepDef{
			{Key: "s1", Title: "S1", Fields: []onboarding.WizardField{{Key: ""}}},
		},
	}); !errors.Is(err, onboarding.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for empty field key, got %v", err)
	}

	// RuleEvaluator propagando erro e OnComplete falhando sem marcar completed
	svc = onboarding.NewService(mem)
	evalBoom := errors.New("db timeout")
	_ = svc.RegisterFlow(onboarding.FlowDef{
		Key:   "err-flow",
		Title: "Fluxo com Erro",
		Steps: []onboarding.StepDef{
			{
				Key:   "s1",
				Title: "S1",
				Evaluator: func(_ context.Context, _ onboarding.Subject, _ map[string]any) (bool, error) {
					return false, evalBoom
				},
			},
		},
	})

	completeBoom := errors.New("provision failed")
	_ = svc.RegisterWizard(onboarding.WizardDef{
		Key:   "err-wiz",
		Title: "Wizard com Erro no OnComplete",
		Steps: []onboarding.WizardStepDef{
			{
				Key:   "s1",
				Title: "S1",
				Fields: []onboarding.WizardField{
					{Key: "tags", Label: "Tags", Type: onboarding.FieldTypeMultiSelect, Required: true},
				},
			},
		},
		OnComplete: func(_ context.Context, _ onboarding.WizardSession) error {
			return completeBoom
		},
	})

	ctx := testCtx("acme", "usr_1")
	subj := onboarding.Subject{Kind: onboarding.SubjectUser, ID: "u1"}

	if _, err := svc.GetProgress(ctx, "err-flow", subj, nil); !errors.Is(err, evalBoom) {
		t.Fatalf("expected evalBoom, got %v", err)
	}

	sess, err := svc.StartWizard(ctx, "err-wiz", subj, map[string]any{"prefill": "ok"})
	if err != nil {
		t.Fatalf("StartWizard: %v", err)
	}
	// Slice vazio em campo obrigatório deve falhar
	if _, err := svc.SubmitStep(ctx, sess.ID, map[string]any{"tags": []string{}}); !errors.Is(err, onboarding.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for empty required slice, got %v", err)
	}
	if _, err := svc.SubmitStep(ctx, sess.ID, map[string]any{"tags": []string{"crm", "ai"}}); err != nil {
		t.Fatalf("SubmitStep valid slice: %v", err)
	}
	if _, err := svc.CompleteWizard(ctx, sess.ID); !errors.Is(err, completeBoom) {
		t.Fatalf("expected completeBoom, got %v", err)
	}
	afterFail, err := svc.GetWizard(ctx, sess.ID)
	if err != nil || afterFail.Status != onboarding.WizardStatusInProgress {
		t.Fatalf("session must stay in_progress when OnComplete fails: %+v err=%v", afterFail, err)
	}

	// MemoryStore GetStepState direto
	_ = mem.SaveStepState(ctx, onboarding.StepState{
		TenantID: "acme", FlowKey: "err-flow", Subject: subj, StepKey: "s1", Status: onboarding.StepStatusCompleted,
	})
	if st, err := mem.GetStepState(ctx, "acme", "err-flow", subj, "s1"); err != nil || st.Status != onboarding.StepStatusCompleted {
		t.Fatalf("GetStepState failed: %+v err=%v", st, err)
	}
}

