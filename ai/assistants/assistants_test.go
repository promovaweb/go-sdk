package assistants_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/ai/assistants"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/notify"
	"github.com/promovaweb/go-sdk/infra/scheduler"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func TestScheduledAssistant_DeduplicationAndNotification(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)
	var mu sync.Mutex
	clock := func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}
	advanceMinute := func() {
		mu.Lock()
		now = now.Add(time.Minute)
		mu.Unlock()
	}

	var step atomic.Int32
	outputs := []string{
		"3 faturas vencidas: #101, #102, #103",
		"  3 faturas vencidas: #101, #102, #103  \n", // same trimmed content -> unchanged
		"4 faturas vencidas: #101, #102, #103, #104", // changed -> alert again
	}

	provider := ai.NewMockProvider("mock").WithChatFunc(func(_ context.Context, _ ai.ChatRequest) (ai.ChatResponse, error) {
		idx := int(step.Add(1)) - 1
		if idx >= len(outputs) {
			idx = len(outputs) - 1
		}
		return ai.ChatResponse{
			ID:      fmt.Sprintf("resp-%d", idx),
			Model:   "fast-v1",
			Message: ai.AssistantMessage(outputs[idx]),
			Usage:   ai.Usage{InputTokens: 50, OutputTokens: 20, TotalTokens: 70, CostMicroCents: 140},
		}, nil
	})

	runner := agents.NewRunner(provider, agents.WithClock(clock))
	ctxAcme := tenant.MustWithTenant(context.Background(), "acme")

	if err := runner.RegisterAgent(ctxAcme, agents.AgentDefinition{
		ID:           "billing-monitor",
		Name:         "Monitor Financeiro",
		SystemPrompt: "Liste faturas vencidas relevantes.",
		Model:        "fast-v1",
		Active:       true,
	}); err != nil {
		t.Fatalf("RegisterAgent: %v", err)
	}

	memChannel := notify.NewMemoryChannel("inapp")
	notifyRouter, err := notify.NewRouter(memChannel)
	if err != nil {
		t.Fatalf("notify.NewRouter: %v", err)
	}

	sched := scheduler.New(scheduler.WithClock(clock))
	var observed []assistants.ScheduledRunReport
	sa, err := assistants.NewScheduledAssistant(
		runner,
		sched,
		assistants.WithNotifyRouter(notifyRouter),
		assistants.WithScheduledClock(clock),
		assistants.WithOnScheduledRun(func(_ context.Context, rep assistants.ScheduledRunReport, runErr error) {
			if runErr != nil {
				t.Errorf("unexpected scheduled run error: %v", runErr)
			}
			mu.Lock()
			observed = append(observed, rep)
			mu.Unlock()
		}),
	)
	if err != nil {
		t.Fatalf("NewScheduledAssistant: %v", err)
	}

	// Fail-closed check without tenant
	if _, err := sa.Register(context.Background(), assistants.ScheduledRoutine{
		ID:      "overdue-watch",
		Cron:    "* * * * *",
		AgentID: "billing-monitor",
		Prompt:  "Verifique faturas vencidas hoje.",
	}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}

	taskName, err := sa.Register(ctxAcme, assistants.ScheduledRoutine{
		ID:       "overdue-watch",
		Name:     "Vigilância de Inadimplência",
		Cron:     "* * * * *",
		AgentID:  "billing-monitor",
		Prompt:   "Verifique faturas vencidas hoje.",
		Subject:  "Alerta Financeiro",
		Severity: notify.SeverityWarning,
		Recipient: notify.Recipient{
			ID:    "cfo-1",
			Email: "cfo@acme.test",
		},
		Channels: []string{"inapp"},
	})
	if err != nil {
		t.Fatalf("sa.Register: %v", err)
	}
	if taskName != "acme:overdue-watch" {
		t.Fatalf("unexpected taskName %q", taskName)
	}

	// Tick 1: first run -> changed=true, notified=true
	if _, err := sched.Tick(context.Background()); err != nil {
		t.Fatalf("Tick 1: %v", err)
	}
	if got := len(memChannel.Deliveries()); got != 1 {
		t.Fatalf("expected 1 delivery after first run, got %d", got)
	}

	// Tick 2: identical normalized content -> changed=false, notified=false
	advanceMinute()
	if _, err := sched.Tick(context.Background()); err != nil {
		t.Fatalf("Tick 2: %v", err)
	}
	if got := len(memChannel.Deliveries()); got != 1 {
		t.Fatalf("expected deduplicated run (still 1 delivery), got %d", got)
	}

	// Tick 3: new invoice -> changed=true, notified=true
	advanceMinute()
	if _, err := sched.Tick(context.Background()); err != nil {
		t.Fatalf("Tick 3: %v", err)
	}
	deliveries := memChannel.Deliveries()
	if len(deliveries) != 2 {
		t.Fatalf("expected 2 deliveries after content change, got %d", len(deliveries))
	}
	if deliveries[1].Notification.TenantID != "acme" {
		t.Fatalf("expected tenant acme in notification, got %q", deliveries[1].Notification.TenantID)
	}
	if !strings.Contains(deliveries[1].Notification.Body, "#104") {
		t.Fatalf("expected updated body with #104, got %q", deliveries[1].Notification.Body)
	}

	mu.Lock()
	if len(observed) != 3 {
		t.Fatalf("expected 3 observed reports, got %d", len(observed))
	}
	if !observed[0].FirstRun || !observed[0].Changed || !observed[0].Notified {
		t.Fatalf("unexpected report[0]: %+v", observed[0])
	}
	if observed[1].FirstRun || observed[1].Changed || observed[1].Notified {
		t.Fatalf("unexpected report[1]: %+v", observed[1])
	}
	if observed[2].FirstRun || !observed[2].Changed || !observed[2].Notified {
		t.Fatalf("unexpected report[2]: %+v", observed[2])
	}
	mu.Unlock()

	// Cross-tenant isolation: tenant "beta" cannot see or trigger "overdue-watch"
	ctxBeta := tenant.MustWithTenant(context.Background(), "beta")
	if _, err := sa.RunNow(ctxBeta, "overdue-watch"); !errors.Is(err, assistants.ErrRoutineNotFound) {
		t.Fatalf("expected ErrRoutineNotFound for other tenant, got %v", err)
	}
	listBeta, err := sa.ListRoutines(ctxBeta)
	if err != nil || len(listBeta) != 0 {
		t.Fatalf("expected 0 routines for beta, got %d (err=%v)", len(listBeta), err)
	}
}

func TestScheduledAssistant_CustomChangeDetectorAndSkipInitial(t *testing.T) {
	t.Parallel()

	var n atomic.Int32
	provider := ai.NewMockProvider("mock").WithChatFunc(func(_ context.Context, _ ai.ChatRequest) (ai.ChatResponse, error) {
		call := n.Add(1)
		return ai.ChatResponse{
			Message: ai.AssistantMessage(fmt.Sprintf("metric=%d", call*10)),
		}, nil
	})

	runner := agents.NewRunner(provider)
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	if err := runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:     "kpi-agent",
		Name:   "KPI Agent",
		Active: true,
	}); err != nil {
		t.Fatalf("RegisterAgent: %v", err)
	}

	memCh := notify.NewMemoryChannel("ops")
	router, _ := notify.NewRouter(memCh)
	sched := scheduler.New()

	sa, err := assistants.NewScheduledAssistant(runner, sched, assistants.WithNotifyRouter(router))
	if err != nil {
		t.Fatalf("NewScheduledAssistant: %v", err)
	}

	_, err = sa.Register(ctx, assistants.ScheduledRoutine{
		ID:                "kpi-delta",
		Cron:              "0 * * * *",
		AgentID:           "kpi-agent",
		Prompt:            "Check KPI",
		SkipInitialNotify: true,
		ChangeDetector: func(_ context.Context, prev *assistants.ScheduledState, cur agents.RunResult) (bool, string, error) {
			// Only alert when metric=30
			return strings.Contains(cur.Content, "metric=30"), assistants.ContentHashSHA256(cur.Content), nil
		},
		Recipient: notify.Recipient{ID: "ops-team"},
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	rep1, err := sa.RunNow(ctx, "kpi-delta")
	if err != nil {
		t.Fatalf("RunNow 1: %v", err)
	}
	if !rep1.FirstRun || rep1.Notified {
		t.Fatalf("expected no notification on initial run, got %+v", rep1)
	}

	rep2, err := sa.RunNow(ctx, "kpi-delta")
	if err != nil {
		t.Fatalf("RunNow 2: %v", err)
	}
	if rep2.Changed || rep2.Notified {
		t.Fatalf("expected unchanged on metric=20, got %+v", rep2)
	}

	rep3, err := sa.RunNow(ctx, "kpi-delta")
	if err != nil {
		t.Fatalf("RunNow 3: %v", err)
	}
	if !rep3.Changed || !rep3.Notified || len(memCh.Deliveries()) != 1 {
		t.Fatalf("expected alert on metric=30, rep=%+v deliveries=%d", rep3, len(memCh.Deliveries()))
	}
}

func TestEventAssistant_ReactiveBusFilterAndIsolation(t *testing.T) {
	t.Parallel()

	provider := ai.NewMockProvider("mock").WithChatFunc(func(_ context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		last := req.Messages[len(req.Messages)-1].Text()
		return ai.ChatResponse{
			Model:   "triage-v1",
			Message: ai.AssistantMessage("Triagem concluída: " + last),
			Usage:   ai.Usage{InputTokens: 30, OutputTokens: 15, TotalTokens: 45, CostMicroCents: 90},
		}, nil
	})

	runner := agents.NewRunner(provider)
	bus := events.NewBus()
	defer bus.Close()

	ctxT1 := tenant.MustWithTenant(context.Background(), "tenant-a")
	ctxT2 := tenant.MustWithTenant(context.Background(), "tenant-b")

	for _, c := range []context.Context{ctxT1, ctxT2} {
		if err := runner.RegisterAgent(c, agents.AgentDefinition{
			ID:     "ticket-triage",
			Name:   "Triagem de Tickets",
			Active: true,
		}); err != nil {
			t.Fatalf("RegisterAgent: %v", err)
		}
	}

	doneCh := make(chan assistants.EventExecutionReport, 4)
	ea, err := assistants.NewEventAssistant(
		runner,
		bus,
		assistants.WithEventResultHandler(func(_ context.Context, rep assistants.EventExecutionReport) {
			doneCh <- rep
		}),
	)
	if err != nil {
		t.Fatalf("NewEventAssistant: %v", err)
	}
	defer ea.Close()

	// Fail-closed check without tenant
	if err := ea.Subscribe(context.Background(), assistants.EventTrigger{
		ID:           "triage",
		TopicPattern: "ticket.*",
		AgentID:      "ticket-triage",
	}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}

	replySub, err := bus.Subscribe(ctxT1, "assistant.ticket.triaged")
	if err != nil {
		t.Fatalf("bus.Subscribe reply: %v", err)
	}
	defer replySub.Close()

	type ticketPayload struct {
		TicketID string `json:"ticket_id"`
		Priority string `json:"priority"`
		Subject  string `json:"subject"`
	}

	err = ea.Subscribe(ctxT1, assistants.EventTrigger{
		ID:           "urgent-tickets",
		TopicPattern: "ticket.*",
		AgentID:      "ticket-triage",
		Filter: func(_ context.Context, ev events.Event) bool {
			var p ticketPayload
			if err := json.Unmarshal(ev.Payload, &p); err != nil {
				return false
			}
			return p.Priority == "urgent"
		},
		BuildRequest: func(_ context.Context, ev events.Event) (agents.RunRequest, error) {
			var p ticketPayload
			if err := json.Unmarshal(ev.Payload, &p); err != nil {
				return agents.RunRequest{}, err
			}
			return agents.RunRequest{
				AgentID:   "ticket-triage",
				SessionID: "ticket:" + p.TicketID,
				Input:     fmt.Sprintf("Classifique ticket %s (%s)", p.TicketID, p.Subject),
			}, nil
		},
		PublishReplyTo: "assistant.ticket.triaged",
	})
	if err != nil {
		t.Fatalf("ea.Subscribe: %v", err)
	}

	// Event 1: tenant-b urgent ticket -> must NOT trigger tenant-a subscription
	if _, err := bus.Publish(ctxT2, "ticket.created", ticketPayload{
		TicketID: "TKT-B1",
		Priority: "urgent",
		Subject:  "Falha em tenant B",
	}); err != nil {
		t.Fatalf("Publish tenant B: %v", err)
	}

	// Event 2: tenant-a low priority -> filtered out
	if _, err := bus.Publish(ctxT1, "ticket.created", ticketPayload{
		TicketID: "TKT-A1",
		Priority: "low",
		Subject:  "Dúvida simples",
	}); err != nil {
		t.Fatalf("Publish low priority: %v", err)
	}

	// Event 3: tenant-a urgent priority -> processed + reply published
	if _, err := bus.Publish(ctxT1, "ticket.created", ticketPayload{
		TicketID: "TKT-A2",
		Priority: "urgent",
		Subject:  "Checkout fora do ar",
	}); err != nil {
		t.Fatalf("Publish urgent: %v", err)
	}

	select {
	case rep := <-doneCh:
		if rep.TenantID != "tenant-a" {
			t.Fatalf("expected tenant-a, got %q", rep.TenantID)
		}
		if !strings.Contains(rep.Result.Content, "TKT-A2") {
			t.Fatalf("expected TKT-A2 in result, got %q", rep.Result.Content)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for EventAssistant execution")
	}

	select {
	case replyEv := <-replySub.Events():
		if replyEv.TenantID != "tenant-a" {
			t.Fatalf("unexpected reply tenant %q", replyEv.TenantID)
		}
		if !strings.Contains(string(replyEv.Payload), "TKT-A2") {
			t.Fatalf("unexpected reply payload %s", string(replyEv.Payload))
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for published reply event")
	}

	processed, filtered, failed := ea.Stats()
	if processed != 1 || filtered != 1 || failed != 0 {
		t.Fatalf("unexpected stats processed=%d filtered=%d failed=%d", processed, filtered, failed)
	}
}

func TestAgentTeam_SupervisorParallelExecution(t *testing.T) {
	t.Parallel()

	var activeNow atomic.Int32
	var maxObserved atomic.Int32
	gate := make(chan struct{})
	var releaseOnce sync.Once
	var arrived atomic.Int32

	provider := ai.NewMockProvider("team-mock").WithChatFunc(func(_ context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		sys := ""
		if len(req.Messages) > 0 && req.Messages[0].Role == ai.RoleSystem {
			sys = req.Messages[0].Text()
		}
		user := req.Messages[len(req.Messages)-1].Text()

		if strings.Contains(sys, "ROLE:SUPERVISOR") {
			if strings.Contains(user, "Decomponha o objetivo") {
				return ai.ChatResponse{
					Message: ai.AssistantMessage(`{"subtasks":[
						{"specialist_id":"fin","task":"Analisar margem e inadimplência"},
						{"specialist_id":"ops","task":"Analisar fila de tickets e SLA"},
						{"specialist_id":"sec","task":"Analisar logs de acesso e conformidade"}
					]}`),
					Usage: ai.Usage{InputTokens: 40, OutputTokens: 30, TotalTokens: 70, CostMicroCents: 200},
				}, nil
			}
			return ai.ChatResponse{
				Message: ai.AssistantMessage("Síntese Executiva: Finanças OK, Operações OK, Segurança OK."),
				Usage:   ai.Usage{InputTokens: 90, OutputTokens: 25, TotalTokens: 115, CostMicroCents: 300},
			}, nil
		}

		// Specialist call: verify true parallel execution across 3 goroutines
		cur := activeNow.Add(1)
		for {
			prev := maxObserved.Load()
			if cur <= prev || maxObserved.CompareAndSwap(prev, cur) {
				break
			}
		}
		if arrived.Add(1) >= 3 {
			releaseOnce.Do(func() { close(gate) })
		}
		select {
		case <-gate:
		case <-time.After(2 * time.Second):
		}
		activeNow.Add(-1)

		return ai.ChatResponse{
			Message: ai.AssistantMessage("Parecer concluído para: " + user),
			Usage:   ai.Usage{InputTokens: 25, OutputTokens: 20, TotalTokens: 45, CostMicroCents: 100},
		}, nil
	})

	runner := agents.NewRunner(provider)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	defs := []agents.AgentDefinition{
		{ID: "sup-agent", Name: "Supervisor", SystemPrompt: "ROLE:SUPERVISOR", Active: true},
		{ID: "fin-agent", Name: "Financeiro", SystemPrompt: "ROLE:FIN", Active: true},
		{ID: "ops-agent", Name: "Operações", SystemPrompt: "ROLE:OPS", Active: true},
		{ID: "sec-agent", Name: "Segurança", SystemPrompt: "ROLE:SEC", Active: true},
	}
	for _, d := range defs {
		if err := runner.RegisterAgent(ctx, d); err != nil {
			t.Fatalf("RegisterAgent(%s): %v", d.ID, err)
		}
	}

	team, err := assistants.NewAgentTeam(runner)
	if err != nil {
		t.Fatalf("NewAgentTeam: %v", err)
	}

	specs := []assistants.Specialist{
		{ID: "fin", AgentID: "fin-agent", Role: "Especialista Financeiro"},
		{ID: "ops", AgentID: "ops-agent", Role: "Especialista de Suporte"},
		{ID: "sec", AgentID: "sec-agent", Role: "Especialista de Segurança"},
	}
	for _, sp := range specs {
		if err := team.RegisterSpecialist(ctx, sp); err != nil {
			t.Fatalf("RegisterSpecialist(%s): %v", sp.ID, err)
		}
	}

	res, err := team.RunSupervisor(ctx, assistants.SupervisorRequest{
		SupervisorAgentID: "sup-agent",
		SessionID:         "board-review-1",
		Objective:         "Prepare o diagnóstico trimestral da conta Enterprise X.",
	})
	if err != nil {
		t.Fatalf("RunSupervisor: %v", err)
	}
	if len(res.SpecialistResults) != 3 {
		t.Fatalf("expected 3 specialist results, got %d", len(res.SpecialistResults))
	}
	if maxObserved.Load() < 2 {
		t.Fatalf("expected parallel execution (>=2 concurrent specialists), observed max=%d", maxObserved.Load())
	}
	if !strings.Contains(res.Content, "Síntese Executiva") {
		t.Fatalf("unexpected supervisor synthesis: %q", res.Content)
	}
	if res.TotalUsage.CostMicroCents != 200+3*100+300 {
		t.Fatalf("expected aggregated CostMicroCents=800, got %d", res.TotalUsage.CostMicroCents)
	}

	// Verify tenant isolation on AgentTeam
	ctxOther := tenant.MustWithTenant(context.Background(), "other-tenant")
	if _, err := team.RunSupervisor(ctxOther, assistants.SupervisorRequest{
		Objective: "Tentativa cruzada",
	}); !errors.Is(err, assistants.ErrNoSpecialists) {
		t.Fatalf("expected ErrNoSpecialists for other tenant, got %v", err)
	}
}

func TestAgentTeam_MakerCheckerApprovalAndHandoff(t *testing.T) {
	t.Parallel()

	t.Run("revises_and_approves_on_second_round", func(t *testing.T) {
		t.Parallel()

		var makerRound atomic.Int32
		provider := ai.NewMockProvider("mc-mock").WithChatFunc(func(_ context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
			sys := req.Messages[0].Text()
			if strings.Contains(sys, "MAKER") {
				r := makerRound.Add(1)
				if r == 1 {
					return ai.ChatResponse{
						Message: ai.AssistantMessage("Rascunho v1: reembolso em 30 dias."),
						Usage:   ai.Usage{TotalTokens: 30, CostMicroCents: 50},
					}, nil
				}
				return ai.ChatResponse{
					Message: ai.AssistantMessage("Rascunho v2: reembolso integral em até 7 dias corridos conforme CDC."),
					Usage:   ai.Usage{TotalTokens: 40, CostMicroCents: 60},
				}, nil
			}
			// Checker: inspect the candidate draft section
			lastUser := req.Messages[len(req.Messages)-1].Text()
			if strings.Contains(lastUser, "Rascunho v1: reembolso em 30 dias") {
				return ai.ChatResponse{
					Message: ai.AssistantMessage("```json\n{\"score\":45,\"approved\":false,\"feedback\":\"Prazo incorreto; política exige 7 dias corridos.\",\"violations\":[\"prazo_reembolso\"]}\n```"),
					Usage:   ai.Usage{TotalTokens: 35, CostMicroCents: 55},
				}, nil
			}
			return ai.ChatResponse{
				Message: ai.AssistantMessage(`{"score":95,"approved":true,"feedback":"Preciso e aderente à política.","violations":[]}`),
				Usage:   ai.Usage{TotalTokens: 35, CostMicroCents: 55},
			}, nil
		})

		runner := agents.NewRunner(provider)
		ctx := tenant.MustWithTenant(context.Background(), "acme")
		_ = runner.RegisterAgent(ctx, agents.AgentDefinition{ID: "maker", SystemPrompt: "MAKER", Active: true})
		_ = runner.RegisterAgent(ctx, agents.AgentDefinition{ID: "checker", SystemPrompt: "CHECKER", Active: true})

		team, _ := assistants.NewAgentTeam(runner)
		res, err := team.RunMakerChecker(ctx, assistants.MakerCheckerRequest{
			MakerAgentID:   "maker",
			CheckerAgentID: "checker",
			Input:          "Explique o prazo de reembolso ao cliente.",
			Rubric:         "Deve respeitar 7 dias corridos sem prometer 30 dias.",
			MinScore:       85,
			MaxRevisions:   2,
		})
		if err != nil {
			t.Fatalf("RunMakerChecker: %v", err)
		}
		if !res.Approved || res.FinalScore != 95 || res.Rounds != 2 {
			t.Fatalf("expected approval in 2 rounds with score 95, got %+v", res)
		}
		if res.Handoff != nil {
			t.Fatalf("expected nil handoff on approval, got %+v", res.Handoff)
		}
		if !strings.Contains(res.Content, "7 dias corridos") {
			t.Fatalf("unexpected final content: %q", res.Content)
		}
	})

	t.Run("produces_structured_handoff_summary_after_max_revisions", func(t *testing.T) {
		t.Parallel()

		provider := ai.NewMockProvider("mc-fail").WithChatFunc(func(_ context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
			sys := req.Messages[0].Text()
			if strings.Contains(sys, "MAKER") {
				return ai.ChatResponse{
					Message: ai.AssistantMessage("Posso conceder 80% de desconto vitalício agora mesmo."),
				}, nil
			}
			return ai.ChatResponse{
				Message: ai.AssistantMessage(`{"score":25,"approved":false,"feedback":"Desconto acima da alçada máxima de 15%.","violations":["alcada_comercial","desconto_nao_autorizado"]}`),
			}, nil
		})

		runner := agents.NewRunner(provider)
		ctx := tenant.MustWithTenant(context.Background(), "acme")
		_ = runner.RegisterAgent(ctx, agents.AgentDefinition{ID: "maker", SystemPrompt: "MAKER", Active: true})
		_ = runner.RegisterAgent(ctx, agents.AgentDefinition{ID: "checker", SystemPrompt: "CHECKER", Active: true})

		team, _ := assistants.NewAgentTeam(runner)
		res, err := team.RunMakerChecker(ctx, assistants.MakerCheckerRequest{
			MakerAgentID:     "maker",
			CheckerAgentID:   "checker",
			Input:            "Cliente enterprise pediu 80% de desconto para renovar.",
			Policies:         []string{"Desconto máximo automático é 15%"},
			MinScore:         80,
			MaxRevisions:     1,
			HandoffOnFailure: true,
			RecommendedQueue: "enterprise-retention",
			Metadata:         map[string]string{"conversation_id": "conv_99", "ticket_id": "TKT-00042"},
		})
		if err != nil {
			t.Fatalf("expected graceful handoff without error when HandoffOnFailure=true, got %v", err)
		}
		if res.Approved || res.Rounds != 2 || res.Handoff == nil {
			t.Fatalf("expected unapproved result after 2 rounds with handoff, got %+v", res)
		}
		hf := res.Handoff
		if hf.TenantID != "acme" || hf.RecommendedQueue != "enterprise-retention" || hf.Priority != "high" {
			t.Fatalf("unexpected handoff routing fields: %+v", hf)
		}
		if len(hf.PolicyViolations) != 2 || !strings.Contains(hf.SuggestedInternalNote, "Desconto acima da alçada") {
			t.Fatalf("unexpected handoff note/violations: %+v", hf)
		}
		if hf.Metadata["ticket_id"] != "TKT-00042" {
			t.Fatalf("expected ticket_id metadata preserved, got %+v", hf.Metadata)
		}
	})
}

func TestComplexityRouter_TierFastVsTierStrongAndConcurrency(t *testing.T) {
	t.Parallel()

	fastProvider := ai.NewMockProvider("fast-provider").WithChatFunc(func(_ context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		return ai.ChatResponse{
			Provider: "fast-provider",
			Model:    req.Model,
			Message:  ai.AssistantMessage("fast:" + req.Metadata["routed_tier"]),
		}, nil
	})
	strongProvider := ai.NewMockProvider("strong-provider").WithChatFunc(func(_ context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		return ai.ChatResponse{
			Provider: "strong-provider",
			Model:    req.Model,
			Message:  ai.AssistantMessage("strong:" + req.Metadata["routed_tier"]),
		}, nil
	})

	router, err := assistants.NewComplexityRouter(
		fastProvider,
		strongProvider,
		assistants.WithFastModel("gemini-2.5-flash"),
		assistants.WithStrongModel("gemini-2.5-pro"),
	)
	if err != nil {
		t.Fatalf("NewComplexityRouter: %v", err)
	}

	// 1. Short greeting -> TierFast
	fastResp, err := router.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Olá, qual o horário de atendimento?")},
	})
	if err != nil {
		t.Fatalf("Chat fast: %v", err)
	}
	if fastResp.Provider != "fast-provider" || fastResp.Model != "gemini-2.5-flash" {
		t.Fatalf("expected fast-provider/gemini-2.5-flash, got %s/%s", fastResp.Provider, fastResp.Model)
	}

	// 2. Reasoning keyword -> TierStrong
	strongResp1, err := router.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Analise passo a passo a arquitetura e a causa raiz do deadlock.")},
	})
	if err != nil {
		t.Fatalf("Chat strong keyword: %v", err)
	}
	if strongResp1.Provider != "strong-provider" || strongResp1.Model != "gemini-2.5-pro" {
		t.Fatalf("expected strong-provider/gemini-2.5-pro, got %s/%s", strongResp1.Provider, strongResp1.Model)
	}

	// 3. Many tools (>3) -> TierStrong
	tools := []ai.ToolDefinition{
		{Name: "t1"}, {Name: "t2"}, {Name: "t3"}, {Name: "t4"},
	}
	strongResp2, err := router.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Consulte meu pedido")},
		Tools:    tools,
	})
	if err != nil {
		t.Fatalf("Chat strong tools: %v", err)
	}
	if strongResp2.Provider != "strong-provider" {
		t.Fatalf("expected strong-provider for >3 tools, got %s", strongResp2.Provider)
	}

	// 4. Long history (>10 messages) -> TierStrong
	history := make([]ai.Message, 12)
	for i := range history {
		history[i] = ai.UserMessage(fmt.Sprintf("turno %d", i))
	}
	strongResp3, err := router.Chat(context.Background(), ai.ChatRequest{Messages: history})
	if err != nil {
		t.Fatalf("Chat strong history: %v", err)
	}
	if strongResp3.Provider != "strong-provider" {
		t.Fatalf("expected strong-provider for >10 messages, got %s", strongResp3.Provider)
	}

	// 5. Concurrent stress test under -race + integration with agents.Runner
	runner := agents.NewRunner(router)
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{ID: "u-1", Type: identity.TypeUser, TenantID: "acme"})
	if err := runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:     "assistant",
		Name:   "Assistente Geral",
		Active: true,
	}); err != nil {
		t.Fatalf("RegisterAgent: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			prompt := "Bom dia!"
			if n%2 == 1 {
				prompt = "Faça uma auditoria passo a passo da arquitetura."
			}
			res, runErr := runner.Run(ctx, agents.RunRequest{
				AgentID: "assistant",
				Input:   prompt,
			})
			if runErr != nil {
				t.Errorf("concurrent runner.Run(%d): %v", n, runErr)
				return
			}
			if n%2 == 0 && res.Content != "fast:fast" {
				t.Errorf("expected fast:fast, got %q", res.Content)
			}
			if n%2 == 1 && res.Content != "strong:strong" {
				t.Errorf("expected strong:strong, got %q", res.Content)
			}
		}(i)
	}
	wg.Wait()

	stats := router.Stats()
	if stats.FastCalls != 1+12 || stats.StrongCalls != 3+12 {
		t.Fatalf("unexpected router stats: %+v", stats)
	}
}

func TestComplexityRouter_PluggableClassifierAndFallback(t *testing.T) {
	t.Parallel()

	failingFast := ai.NewMockProvider("fast").WithErrors(errors.New("rate limit on fast"))
	backupStrong := ai.NewMockProvider("strong").WithResponses(ai.ChatResponse{
		Message: ai.AssistantMessage("recovered by strong"),
	})

	customRouter, err := assistants.NewComplexityRouter(
		failingFast,
		backupStrong,
		assistants.WithFallbackToStrong(true),
		assistants.WithClassifier(func(_ context.Context, _ ai.ChatRequest) assistants.Classification {
			return assistants.Classification{
				Tier:    assistants.TierFast,
				Score:   0,
				Reasons: []string{"forced_fast"},
			}
		}),
	)
	if err != nil {
		t.Fatalf("NewComplexityRouter: %v", err)
	}

	resp, err := customRouter.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Oi")},
	})
	if err != nil {
		t.Fatalf("expected fallback to strong to succeed, got %v", err)
	}
	if resp.Message.Text() != "recovered by strong" {
		t.Fatalf("unexpected response %q", resp.Message.Text())
	}
	if customRouter.Stats().FallbackCalls != 1 {
		t.Fatalf("expected 1 fallback call, got %+v", customRouter.Stats())
	}
}

func TestEdgeCases_LifecycleAndStreaming(t *testing.T) {
	t.Parallel()

	// Nil constructors validation
	if _, err := assistants.NewScheduledAssistant(nil, scheduler.New()); !errors.Is(err, assistants.ErrNilRunner) {
		t.Fatalf("expected ErrNilRunner, got %v", err)
	}
	runner := agents.NewRunner(ai.NewMockProvider("base").WithResponses(
		ai.ChatResponse{Message: ai.AssistantMessage("ok-1")},
		ai.ChatResponse{Message: ai.AssistantMessage("ok-2")},
		ai.ChatResponse{Message: ai.AssistantMessage("ok-3")},
		ai.ChatResponse{Message: ai.AssistantMessage("ok-4")},
	))
	if _, err := assistants.NewScheduledAssistant(runner, nil); !errors.Is(err, assistants.ErrNilScheduler) {
		t.Fatalf("expected ErrNilScheduler, got %v", err)
	}
	if _, err := assistants.NewEventAssistant(nil, events.NewBus()); !errors.Is(err, assistants.ErrNilRunner) {
		t.Fatalf("expected ErrNilRunner, got %v", err)
	}
	if _, err := assistants.NewEventAssistant(runner, nil); !errors.Is(err, assistants.ErrNilBus) {
		t.Fatalf("expected ErrNilBus, got %v", err)
	}
	if _, err := assistants.NewAgentTeam(nil); !errors.Is(err, assistants.ErrNilRunner) {
		t.Fatalf("expected ErrNilRunner, got %v", err)
	}
	if _, err := assistants.NewComplexityRouter(nil, ai.NewMockProvider("s")); !errors.Is(err, assistants.ErrNilProvider) {
		t.Fatalf("expected ErrNilProvider, got %v", err)
	}

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{ID: "a1", Name: "A1", Active: true})

	// ScheduledAssistant Pause, Resume, ListRoutines, ResetState, NotificationBuilder
	memCh := notify.NewMemoryChannel("custom")
	nRouter, _ := notify.NewRouter(memCh)
	sched := scheduler.New()
	store := assistants.NewMemoryStateStore()
	sa, err := assistants.NewScheduledAssistant(
		runner,
		sched,
		assistants.WithNotifyRouter(nRouter),
		assistants.WithStateStore(store),
	)
	if err != nil {
		t.Fatalf("NewScheduledAssistant: %v", err)
	}

	_, err = sa.Register(ctx, assistants.ScheduledRoutine{
		ID:      "r1",
		Cron:    "*/5 * * * *",
		AgentID: "a1",
		PromptFunc: func(_ context.Context) (string, error) {
			return "dynamic prompt", nil
		},
		NotificationBuilder: func(_ context.Context, r assistants.ScheduledRoutine, rep assistants.ScheduledRunReport) (*notify.Notification, error) {
			return &notify.Notification{
				Subject: "Custom: " + r.ID,
				Body:    rep.Result.Content,
			}, nil
		},
		Recipient: notify.Recipient{ID: "u1"},
	})
	if err != nil {
		t.Fatalf("sa.Register: %v", err)
	}
	if _, err := sa.Register(ctx, assistants.ScheduledRoutine{
		ID:      "r1",
		Cron:    "* * * * *",
		AgentID: "a1",
		Prompt:  "dup",
	}); !errors.Is(err, assistants.ErrDuplicateRoutine) {
		t.Fatalf("expected ErrDuplicateRoutine, got %v", err)
	}

	routines, err := sa.ListRoutines(ctx)
	if err != nil || len(routines) != 1 || routines[0].ID != "r1" {
		t.Fatalf("unexpected ListRoutines: %+v, err=%v", routines, err)
	}
	if err := sa.Pause(ctx, "r1"); err != nil {
		t.Fatalf("Pause: %v", err)
	}
	if err := sa.Resume(ctx, "r1"); err != nil {
		t.Fatalf("Resume: %v", err)
	}
	if _, err := sa.RunNow(ctx, "r1"); err != nil {
		t.Fatalf("RunNow: %v", err)
	}
	if err := sa.ResetState(ctx, "r1"); err != nil {
		t.Fatalf("ResetState: %v", err)
	}

	// EventAssistant DefaultPromptBuilder, HandleEvent, ListTriggers, Unsubscribe
	bus := events.NewBus()
	defer bus.Close()
	ea, _ := assistants.NewEventAssistant(runner, bus)
	defer ea.Close()

	if err := ea.Subscribe(ctx, assistants.EventTrigger{
		ID:           "trig-default",
		TopicPattern: "crm.deal.*",
		AgentID:      "a1",
	}); err != nil {
		t.Fatalf("ea.Subscribe: %v", err)
	}
	triggers, err := ea.ListTriggers(ctx)
	if err != nil || len(triggers) != 1 || triggers[0] != "trig-default" {
		t.Fatalf("ListTriggers: %v (%v)", triggers, err)
	}
	rep, handled, err := ea.HandleEvent(ctx, "trig-default", events.Event{
		ID:       "ev-1",
		TenantID: "acme",
		Topic:    "crm.deal.rotten",
		Payload:  json.RawMessage(`{"deal_id":"D-7"}`),
	})
	if err != nil || !handled || rep.TriggerID != "trig-default" {
		t.Fatalf("HandleEvent: handled=%v err=%v rep=%+v", handled, err, rep)
	}
	if err := ea.Unsubscribe(ctx, "trig-default"); err != nil {
		t.Fatalf("Unsubscribe: %v", err)
	}

	// AgentTeam default broadcast + default aggregation + ListSpecialists
	team, _ := assistants.NewAgentTeam(runner)
	_ = team.RegisterSpecialist(ctx, assistants.Specialist{ID: "sp1", AgentID: "a1", Role: "Analista"})
	specs, err := team.ListSpecialists(ctx)
	if err != nil || len(specs) != 1 {
		t.Fatalf("ListSpecialists: %v (%v)", specs, err)
	}
	supOut, err := team.RunSupervisor(ctx, assistants.SupervisorRequest{
		Objective: "Resumo rápido sem supervisor LLM",
	})
	if err != nil || !strings.Contains(supOut.Content, "## Analista") {
		t.Fatalf("RunSupervisor default aggregation: %+v, err=%v", supOut, err)
	}

	// ComplexityRouter Stream, metadata override, JSONSchema, Multimodal, DecisionHook
	fastS := ai.NewMockProvider("fast-s").WithResponses(ai.ChatResponse{Message: ai.AssistantMessage("chunk-fast")})
	strongS := ai.NewMockProvider("strong-s").WithResponses(ai.ChatResponse{Message: ai.AssistantMessage("chunk-strong")})

	var decisions []assistants.Classification
	cr, err := assistants.NewComplexityRouter(
		fastS,
		strongS,
		assistants.WithRouterName("custom-complexity"),
		assistants.WithHeuristics(assistants.DefaultHeuristicConfig()),
		assistants.WithDecisionHook(func(_ context.Context, d assistants.Classification, _, _ string) {
			decisions = append(decisions, d)
		}),
	)
	if err != nil {
		t.Fatalf("NewComplexityRouter: %v", err)
	}
	if cr.Name() != "custom-complexity" {
		t.Fatalf("unexpected router name %q", cr.Name())
	}

	// Multimodal + JSONSchema -> TierStrong via Stream
	ch, err := cr.Stream(context.Background(), ai.ChatRequest{
		JSONSchema: json.RawMessage(`{"type":"object"}`),
		Messages: []ai.Message{
			{
				Role:  ai.RoleUser,
				Parts: []ai.Part{ai.TextPart("Descreva"), ai.ImageURLPart("https://example.test/img.png")},
			},
		},
	})
	if err != nil {
		t.Fatalf("cr.Stream: %v", err)
	}
	var streamed strings.Builder
	for chunk := range ch {
		streamed.WriteString(chunk.Delta)
	}
	if streamed.String() != "chunk-strong" {
		t.Fatalf("expected chunk-strong, got %q", streamed.String())
	}

	// Metadata override -> TierFast
	cFast := cr.Classify(context.Background(), ai.ChatRequest{
		Metadata: map[string]string{"complexity_tier": "fast"},
		Messages: []ai.Message{ai.UserMessage("Analise passo a passo a arquitetura.")},
	})
	if cFast.Tier != assistants.TierFast {
		t.Fatalf("expected metadata override to TierFast, got %+v", cFast)
	}
	if len(decisions) != 1 || decisions[0].Tier != assistants.TierStrong {
		t.Fatalf("expected 1 strong decision recorded, got %+v", decisions)
	}
}

