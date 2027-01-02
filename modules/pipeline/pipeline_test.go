package pipeline_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/pipeline"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func tenantCtx(tenantID, actorID string) context.Context {
	ctx := tenant.MustWithTenant(context.Background(), tenantID)
	if actorID != "" {
		ctx = identity.WithActor(ctx, identity.Actor{
			ID:       actorID,
			Type:     identity.TypeUser,
			TenantID: tenantID,
			Name:     "User " + actorID,
		})
	}
	return ctx
}

func TestPipelineLifecycleAndHistory(t *testing.T) {
	baseTime := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	step := 0
	svc := pipeline.NewService(
		pipeline.NewMemoryStore(),
		pipeline.WithClock(func() time.Time {
			step++
			return baseTime.Add(time.Duration(step) * time.Minute)
		}),
	)

	ctx := tenantCtx("acme", "usr_ana")

	pip, err := svc.CreatePipeline(ctx, pipeline.CreatePipelineInput{
		Name:     "Vendas B2B",
		Currency: "brl",
	})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	if pip.TenantID != "acme" || pip.Currency != "BRL" {
		t.Fatalf("unexpected pipeline: %+v", pip)
	}

	s1, err := svc.AddStage(ctx, pipeline.AddStageInput{
		PipelineID:  pip.ID,
		Name:        "Qualificacao",
		Position:    1,
		Probability: 20,
	})
	if err != nil {
		t.Fatalf("AddStage s1: %v", err)
	}
	s2, err := svc.AddStage(ctx, pipeline.AddStageInput{
		PipelineID:  pip.ID,
		Name:        "Proposta",
		Position:    2,
		Probability: 60,
	})
	if err != nil {
		t.Fatalf("AddStage s2: %v", err)
	}

	deal, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{
		PipelineID: pip.ID,
		StageID:    s1.ID,
		Title:      "Contrato Enterprise",
		ValueCents: 1500000, // R$ 15.000,00
		Metadata:   map[string]string{"source": "inbound"},
	})
	if err != nil {
		t.Fatalf("CreateDeal: %v", err)
	}
	if deal.Status != pipeline.StatusOpen || deal.Currency != "BRL" || deal.OwnerID != "usr_ana" {
		t.Fatalf("unexpected deal: %+v", deal)
	}

	// Mutating returned metadata must not affect stored deal.
	deal.Metadata["source"] = "mutated"

	// Move stage with a different actor.
	ctxBob := tenantCtx("acme", "usr_bob")
	moved, err := svc.MoveStage(ctxBob, deal.ID, s2.ID, "Proposta enviada")
	if err != nil {
		t.Fatalf("MoveStage: %v", err)
	}
	if moved.StageID != s2.ID {
		t.Fatalf("expected stage %s, got %s", s2.ID, moved.StageID)
	}
	if moved.Metadata["source"] != "inbound" {
		t.Fatalf("expected defensive copy of metadata, got %q", moved.Metadata["source"])
	}
	if len(moved.History) != 1 {
		t.Fatalf("expected 1 transition, got %d", len(moved.History))
	}
	tr := moved.History[0]
	if tr.FromStageID != s1.ID || tr.ToStageID != s2.ID || tr.ActorID != "usr_bob" || tr.Note != "Proposta enviada" {
		t.Fatalf("unexpected transition: %+v", tr)
	}
	if tr.MovedAt.IsZero() {
		t.Fatal("expected non-zero MovedAt")
	}
}

func TestWinLoseAndErrDealClosed(t *testing.T) {
	svc := pipeline.NewService(pipeline.NewMemoryStore())
	ctx := tenantCtx("acme", "usr_1")

	pip, err := svc.CreatePipeline(ctx, pipeline.CreatePipelineInput{Name: "Comercial"})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	s1, err := svc.AddStage(ctx, pipeline.AddStageInput{PipelineID: pip.ID, Name: "Lead", Position: 1, Probability: 10})
	if err != nil {
		t.Fatalf("AddStage s1: %v", err)
	}
	s2, err := svc.AddStage(ctx, pipeline.AddStageInput{PipelineID: pip.ID, Name: "Fechamento", Position: 2, Probability: 90})
	if err != nil {
		t.Fatalf("AddStage s2: %v", err)
	}

	dWin, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{
		PipelineID: pip.ID, StageID: s1.ID, Title: "Deal Ganho", ValueCents: 50000,
	})
	if err != nil {
		t.Fatalf("CreateDeal dWin: %v", err)
	}
	won, err := svc.Win(ctx, dWin.ID, "Contrato assinado")
	if err != nil {
		t.Fatalf("Win: %v", err)
	}
	if won.Status != pipeline.StatusWon || won.ClosedAt == nil {
		t.Fatalf("expected won deal with ClosedAt, got %+v", won)
	}
	if len(won.History) != 1 || won.History[0].ActorID != "usr_1" || won.History[0].Note != "Contrato assinado" {
		t.Fatalf("unexpected win history: %+v", won.History)
	}

	// Closed deal cannot be moved, won again, or lost.
	if _, err := svc.MoveStage(ctx, dWin.ID, s2.ID, "tentativa"); !errors.Is(err, pipeline.ErrDealClosed) {
		t.Fatalf("expected ErrDealClosed on MoveStage, got %v", err)
	}
	if _, err := svc.Win(ctx, dWin.ID, "duplicado"); !errors.Is(err, pipeline.ErrDealClosed) {
		t.Fatalf("expected ErrDealClosed on Win, got %v", err)
	}
	if _, err := svc.Lose(ctx, dWin.ID, "cancelado"); !errors.Is(err, pipeline.ErrDealClosed) {
		t.Fatalf("expected ErrDealClosed on Lose, got %v", err)
	}

	dLose, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{
		PipelineID: pip.ID, StageID: s1.ID, Title: "Deal Perdido", ValueCents: 80000,
	})
	if err != nil {
		t.Fatalf("CreateDeal dLose: %v", err)
	}
	lost, err := svc.Lose(ctx, dLose.ID, "Orcamento indisponivel")
	if err != nil {
		t.Fatalf("Lose: %v", err)
	}
	if lost.Status != pipeline.StatusLost || lost.LostReason != "Orcamento indisponivel" || lost.ClosedAt == nil {
		t.Fatalf("unexpected lost deal: %+v", lost)
	}
	if _, err := svc.MoveStage(ctx, dLose.ID, s2.ID, "reabrir"); !errors.Is(err, pipeline.ErrDealClosed) {
		t.Fatalf("expected ErrDealClosed on lost deal MoveStage, got %v", err)
	}
}

func TestSummaryExactCents(t *testing.T) {
	svc := pipeline.NewService(pipeline.NewMemoryStore())
	ctx := tenantCtx("acme", "usr_1")

	pip, err := svc.CreatePipeline(ctx, pipeline.CreatePipelineInput{Name: "Funil Principal", Currency: "BRL"})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	// Add stages out of order to verify Position sorting in ByStage.
	s2, err := svc.AddStage(ctx, pipeline.AddStageInput{PipelineID: pip.ID, Name: "Negociacao", Position: 2, Probability: 75})
	if err != nil {
		t.Fatalf("AddStage s2: %v", err)
	}
	s1, err := svc.AddStage(ctx, pipeline.AddStageInput{PipelineID: pip.ID, Name: "Descoberta", Position: 1, Probability: 25})
	if err != nil {
		t.Fatalf("AddStage s1: %v", err)
	}

	// Open deal in s1: 10000 cents * 25 / 100 = 2500
	if _, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{
		PipelineID: pip.ID, StageID: s1.ID, Title: "D1", ValueCents: 10000,
	}); err != nil {
		t.Fatalf("CreateDeal D1: %v", err)
	}
	// Open deal in s2: 33333 cents * 75 / 100 = 24999 (exact integer cents)
	if _, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{
		PipelineID: pip.ID, StageID: s2.ID, Title: "D2", ValueCents: 33333,
	}); err != nil {
		t.Fatalf("CreateDeal D2: %v", err)
	}
	// Won deal: 50000 cents
	d3, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{
		PipelineID: pip.ID, StageID: s2.ID, Title: "D3", ValueCents: 50000,
	})
	if err != nil {
		t.Fatalf("CreateDeal D3: %v", err)
	}
	if _, err := svc.Win(ctx, d3.ID, "Fechado"); err != nil {
		t.Fatalf("Win D3: %v", err)
	}
	// Lost deal: 90000 cents
	d4, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{
		PipelineID: pip.ID, StageID: s1.ID, Title: "D4", ValueCents: 90000,
	})
	if err != nil {
		t.Fatalf("CreateDeal D4: %v", err)
	}
	if _, err := svc.Lose(ctx, d4.ID, "Sem prioridade"); err != nil {
		t.Fatalf("Lose D4: %v", err)
	}

	sum, err := svc.Summary(ctx, pip.ID)
	if err != nil {
		t.Fatalf("Summary: %v", err)
	}
	if sum.OpenCount != 2 || sum.WonCount != 1 || sum.LostCount != 1 {
		t.Fatalf("unexpected counts: %+v", sum)
	}
	if sum.OpenValueCents != 43333 {
		t.Fatalf("expected OpenValueCents 43333, got %d", sum.OpenValueCents)
	}
	if sum.WeightedValueCents != 27499 {
		t.Fatalf("expected WeightedValueCents 27499, got %d", sum.WeightedValueCents)
	}
	if sum.WonValueCents != 50000 {
		t.Fatalf("expected WonValueCents 50000, got %d", sum.WonValueCents)
	}
	if len(sum.ByStage) != 2 {
		t.Fatalf("expected 2 stage summaries, got %d", len(sum.ByStage))
	}
	if sum.ByStage[0].StageID != s1.ID || sum.ByStage[0].WeightedValueCents != 2500 {
		t.Fatalf("unexpected stage 0 summary: %+v", sum.ByStage[0])
	}
	if sum.ByStage[1].StageID != s2.ID || sum.ByStage[1].WeightedValueCents != 24999 {
		t.Fatalf("unexpected stage 1 summary: %+v", sum.ByStage[1])
	}
}

func TestMultiTenantIsolationAndFailClosed(t *testing.T) {
	svc := pipeline.NewService(pipeline.NewMemoryStore())

	// Fail-closed without tenant in context.
	noTenant := context.Background()
	if _, err := svc.CreatePipeline(noTenant, pipeline.CreatePipelineInput{Name: "P"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on CreatePipeline, got %v", err)
	}
	if _, err := svc.AddStage(noTenant, pipeline.AddStageInput{PipelineID: "p1", Name: "S", Probability: 10}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on AddStage, got %v", err)
	}
	if _, err := svc.CreateDeal(noTenant, pipeline.CreateDealInput{PipelineID: "p1", StageID: "s1", Title: "D"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on CreateDeal, got %v", err)
	}
	if _, err := svc.MoveStage(noTenant, "d1", "s2", ""); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on MoveStage, got %v", err)
	}
	if _, err := svc.Win(noTenant, "d1", ""); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on Win, got %v", err)
	}
	if _, err := svc.Lose(noTenant, "d1", ""); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on Lose, got %v", err)
	}
	if _, err := svc.Summary(noTenant, "p1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on Summary, got %v", err)
	}

	// Create resources in tenant A.
	ctxA := tenantCtx("tenant-a", "usr_a")
	ctxB := tenantCtx("tenant-b", "usr_b")

	pipA, err := svc.CreatePipeline(ctxA, pipeline.CreatePipelineInput{Name: "Funil A"})
	if err != nil {
		t.Fatalf("CreatePipeline A: %v", err)
	}
	stgA, err := svc.AddStage(ctxA, pipeline.AddStageInput{PipelineID: pipA.ID, Name: "S1", Position: 1, Probability: 50})
	if err != nil {
		t.Fatalf("AddStage A: %v", err)
	}
	dealA, err := svc.CreateDeal(ctxA, pipeline.CreateDealInput{
		PipelineID: pipA.ID, StageID: stgA.ID, Title: "Deal A", ValueCents: 10000,
	})
	if err != nil {
		t.Fatalf("CreateDeal A: %v", err)
	}

	// Tenant B cannot access or mutate Tenant A's resources.
	if _, err := svc.Summary(ctxB, pipA.ID); !errors.Is(err, pipeline.ErrPipelineNotFound) {
		t.Fatalf("expected ErrPipelineNotFound for cross-tenant Summary, got %v", err)
	}
	if _, err := svc.GetDeal(ctxB, dealA.ID); !errors.Is(err, pipeline.ErrDealNotFound) {
		t.Fatalf("expected ErrDealNotFound for cross-tenant GetDeal, got %v", err)
	}
	if _, err := svc.Win(ctxB, dealA.ID, "hijack"); !errors.Is(err, pipeline.ErrDealNotFound) {
		t.Fatalf("expected ErrDealNotFound for cross-tenant Win, got %v", err)
	}
}

func TestValidationErrors(t *testing.T) {
	svc := pipeline.NewService(pipeline.NewMemoryStore())
	ctx := tenantCtx("acme", "usr_1")

	if _, err := svc.CreatePipeline(ctx, pipeline.CreatePipelineInput{Name: "   "}); !errors.Is(err, pipeline.ErrInvalidName) {
		t.Fatalf("expected ErrInvalidName, got %v", err)
	}
	p1, _ := svc.CreatePipeline(ctx, pipeline.CreatePipelineInput{Name: "P1"})
	p2, _ := svc.CreatePipeline(ctx, pipeline.CreatePipelineInput{Name: "P2"})

	if _, err := svc.AddStage(ctx, pipeline.AddStageInput{PipelineID: p1.ID, Name: "S", Probability: 101}); !errors.Is(err, pipeline.ErrInvalidProbability) {
		t.Fatalf("expected ErrInvalidProbability, got %v", err)
	}
	if _, err := svc.AddStage(ctx, pipeline.AddStageInput{PipelineID: p1.ID, Name: "S", Position: -1, Probability: 50}); !errors.Is(err, pipeline.ErrInvalidPosition) {
		t.Fatalf("expected ErrInvalidPosition, got %v", err)
	}
	s1, _ := svc.AddStage(ctx, pipeline.AddStageInput{PipelineID: p1.ID, Name: "S1", Position: 1, Probability: 30})
	s2, _ := svc.AddStage(ctx, pipeline.AddStageInput{PipelineID: p2.ID, Name: "S2", Position: 1, Probability: 30})

	if _, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{PipelineID: p1.ID, StageID: s2.ID, Title: "D", ValueCents: 100}); !errors.Is(err, pipeline.ErrStageMismatch) {
		t.Fatalf("expected ErrStageMismatch on CreateDeal, got %v", err)
	}
	if _, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{PipelineID: p1.ID, StageID: s1.ID, Title: "", ValueCents: 100}); !errors.Is(err, pipeline.ErrInvalidTitle) {
		t.Fatalf("expected ErrInvalidTitle, got %v", err)
	}
	if _, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{PipelineID: p1.ID, StageID: s1.ID, Title: "D", ValueCents: -1}); !errors.Is(err, pipeline.ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue, got %v", err)
	}

	d, _ := svc.CreateDeal(ctx, pipeline.CreateDealInput{PipelineID: p1.ID, StageID: s1.ID, Title: "D", ValueCents: 100})
	if _, err := svc.MoveStage(ctx, d.ID, s2.ID, ""); !errors.Is(err, pipeline.ErrStageMismatch) {
		t.Fatalf("expected ErrStageMismatch on MoveStage, got %v", err)
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := pipeline.NewService(pipeline.NewMemoryStore())
	ctx := tenantCtx("acme", "usr_race")

	pip, err := svc.CreatePipeline(ctx, pipeline.CreatePipelineInput{Name: "Concurrent"})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	s1, _ := svc.AddStage(ctx, pipeline.AddStageInput{PipelineID: pip.ID, Name: "S1", Position: 1, Probability: 20})
	s2, _ := svc.AddStage(ctx, pipeline.AddStageInput{PipelineID: pip.ID, Name: "S2", Position: 2, Probability: 80})

	const workers = 20
	var wg sync.WaitGroup
	errs := make(chan error, workers*3)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			d, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{
				PipelineID: pip.ID,
				StageID:    s1.ID,
				Title:      fmt.Sprintf("Deal %d", idx),
				ValueCents: 10000,
			})
			if err != nil {
				errs <- err
				return
			}
			if _, err := svc.MoveStage(ctx, d.ID, s2.ID, "avanco"); err != nil {
				errs <- err
				return
			}
			if _, err := svc.Summary(ctx, pip.ID); err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent error: %v", err)
	}

	sum, err := svc.Summary(ctx, pip.ID)
	if err != nil {
		t.Fatalf("final Summary: %v", err)
	}
	if sum.OpenCount != workers || sum.OpenValueCents != int64(workers)*10000 || sum.WeightedValueCents != int64(workers)*8000 {
		t.Fatalf("unexpected final summary: %+v", sum)
	}
}
