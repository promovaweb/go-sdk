package kanban_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/kanban"
)

func TestDealsFailClosedWithoutTenant(t *testing.T) {
	svc := kanban.NewService(kanban.NewMemoryStore())
	ctx := context.Background()

	if _, err := svc.ListBoards(ctx); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("ListBoards: got %v, want ErrMissingTenant", err)
	}
	if _, err := svc.FilterCards(ctx, "brd_1", kanban.CardFilter{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("FilterCards: got %v, want ErrMissingTenant", err)
	}
	if _, err := svc.GetBoardSummary(ctx, "brd_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("GetBoardSummary: got %v, want ErrMissingTenant", err)
	}
	if _, err := svc.MarkWon(ctx, "crd_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("MarkWon: got %v, want ErrMissingTenant", err)
	}
	if _, err := svc.MarkLost(ctx, "crd_1", "sem orçamento"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("MarkLost: got %v, want ErrMissingTenant", err)
	}
}

func TestMultiplePipelinesListBoardsAndValidation(t *testing.T) {
	now := time.Date(2026, 6, 1, 9, 0, 0, 0, time.UTC)
	step := 0
	svc := kanban.NewService(
		kanban.NewMemoryStore(),
		kanban.WithClock(func() time.Time {
			step++
			return now.Add(time.Duration(step) * time.Second)
		}),
	)
	ctxA := tenantCtx(t, "tenant-a")
	ctxB := tenantCtx(t, "tenant-b")

	// Empty list for tenant without boards.
	empty, err := svc.ListBoards(ctxA)
	if err != nil {
		t.Fatalf("ListBoards empty: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("expected 0 boards, got %d", len(empty))
	}

	b1, err := svc.CreateBoard(ctxA, kanban.CreateBoardInput{
		Name: "Pipeline B2B",
		Kind: kanban.BoardKindDeals,
	})
	if err != nil {
		t.Fatalf("CreateBoard b1: %v", err)
	}
	if b1.Currency != "BRL" || b1.Kind != kanban.BoardKindDeals {
		t.Fatalf("unexpected defaults for b1: %+v", b1)
	}

	b2, err := svc.CreateBoard(ctxA, kanban.CreateBoardInput{
		Name:     "Expansão LATAM",
		Currency: "usd",
		Kind:     kanban.BoardKindDeals,
	})
	if err != nil {
		t.Fatalf("CreateBoard b2: %v", err)
	}
	if b2.Currency != "USD" {
		t.Fatalf("got currency %q, want USD", b2.Currency)
	}

	// Board in tenant B must not leak into tenant A.
	if _, err := svc.CreateBoard(ctxB, kanban.CreateBoardInput{Name: "Tenant B Deals", Kind: kanban.BoardKindDeals}); err != nil {
		t.Fatalf("CreateBoard tenant B: %v", err)
	}

	boardsA, err := svc.ListBoards(ctxA)
	if err != nil {
		t.Fatalf("ListBoards A: %v", err)
	}
	if len(boardsA) != 2 || boardsA[0].ID != b1.ID || boardsA[1].ID != b2.ID {
		t.Fatalf("unexpected boards for tenant A: %+v", boardsA)
	}

	// Validation on probability and stage kind.
	if _, err := svc.AddColumn(ctxA, kanban.AddColumnInput{BoardID: b1.ID, Name: "BadProb", Probability: 101}); !errors.Is(err, kanban.ErrInvalidInput) {
		t.Fatalf("AddColumn prob=101: got %v, want ErrInvalidInput", err)
	}
	if _, err := svc.AddColumn(ctxA, kanban.AddColumnInput{BoardID: b1.ID, Name: "BadStage", StageKind: "invalid"}); !errors.Is(err, kanban.ErrInvalidInput) {
		t.Fatalf("AddColumn invalid stage: got %v, want ErrInvalidInput", err)
	}

	col, err := svc.AddColumn(ctxA, kanban.AddColumnInput{BoardID: b1.ID, Name: "Qualificação", Probability: 20})
	if err != nil {
		t.Fatalf("AddColumn: %v", err)
	}
	if col.StageKind != kanban.StageOpen {
		t.Fatalf("default StageKind = %q, want %q", col.StageKind, kanban.StageOpen)
	}
	if _, err := svc.CreateCard(ctxA, kanban.CreateCardInput{
		BoardID:    b1.ID,
		ColumnID:   col.ID,
		Title:      "Negativo",
		ValueCents: -100,
	}); !errors.Is(err, kanban.ErrInvalidInput) {
		t.Fatalf("CreateCard negative value: got %v, want ErrInvalidInput", err)
	}
}

func TestDealsFieldsFilterSummaryAndMarkWonLost(t *testing.T) {
	fixedTime := time.Date(2026, 7, 15, 14, 30, 0, 0, time.UTC)
	svc := kanban.NewService(
		kanban.NewMemoryStore(),
		kanban.WithClock(func() time.Time { return fixedTime }),
	)
	ctx := tenantCtx(t, "acme")
	ctxOther := tenantCtx(t, "other-tenant")

	board, err := svc.CreateBoard(ctx, kanban.CreateBoardInput{
		Name:     "Vendas Enterprise",
		Currency: "BRL",
		Kind:     kanban.BoardKindDeals,
	})
	if err != nil {
		t.Fatalf("CreateBoard: %v", err)
	}

	colQual, err := svc.AddColumn(ctx, kanban.AddColumnInput{
		BoardID:     board.ID,
		Name:        "Qualificação",
		Position:    0,
		Probability: 20,
		StageKind:   kanban.StageOpen,
	})
	if err != nil {
		t.Fatalf("AddColumn qual: %v", err)
	}
	colProp, err := svc.AddColumn(ctx, kanban.AddColumnInput{
		BoardID:     board.ID,
		Name:        "Proposta",
		Position:    1,
		Probability: 60,
		StageKind:   kanban.StageOpen,
	})
	if err != nil {
		t.Fatalf("AddColumn prop: %v", err)
	}
	colWon, err := svc.AddColumn(ctx, kanban.AddColumnInput{
		BoardID:     board.ID,
		Name:        "Ganho",
		Position:    2,
		Probability: 100,
		StageKind:   kanban.StageWon,
	})
	if err != nil {
		t.Fatalf("AddColumn won: %v", err)
	}
	colLost, err := svc.AddColumn(ctx, kanban.AddColumnInput{
		BoardID:     board.ID,
		Name:        "Perdido",
		Position:    3,
		Probability: 0,
		StageKind:   kanban.StageLost,
	})
	if err != nil {
		t.Fatalf("AddColumn lost: %v", err)
	}

	due := fixedTime.Add(72 * time.Hour)
	assignees := []string{"usr_a", "usr_b"}
	tags := []string{"enterprise", "saas"}

	d1, err := svc.CreateCard(ctx, kanban.CreateCardInput{
		BoardID:     board.ID,
		ColumnID:    colQual.ID,
		Title:       "Contrato Alpha",
		Description: "Implantação anual de CRM",
		OwnerID:     "owner_1",
		AssigneeIDs: assignees,
		ValueCents:  100_000_00, // R$ 100.000,00 -> weighted 20% = 20.000,00
		ContactID:   "cnt_alpha",
		Tags:        tags,
		Priority:    "high",
		DueAt:       &due,
	})
	if err != nil {
		t.Fatalf("CreateCard d1: %v", err)
	}
	// Mutate caller slices to verify defensive copy.
	assignees[0] = "mutated"
	tags[0] = "mutated"

	if d1.Currency != "BRL" || d1.OwnerID != "owner_1" || d1.ContactID != "cnt_alpha" || d1.ValueCents != 100_000_00 {
		t.Fatalf("unexpected d1: %+v", d1)
	}

	d2, err := svc.CreateCard(ctx, kanban.CreateCardInput{
		BoardID:     board.ID,
		ColumnID:    colProp.ID,
		Title:       "Contrato Beta",
		Description: "Migração de ERP",
		OwnerID:     "owner_2",
		AssigneeIDs: []string{"usr_b", "usr_c"},
		ValueCents:  50_000_00, // R$ 50.000,00 -> weighted 60% = 30.000,00
		ContactID:   "cnt_beta",
		Tags:        []string{"midmarket"},
		Priority:    "medium",
	})
	if err != nil {
		t.Fatalf("CreateCard d2: %v", err)
	}

	d3, err := svc.CreateCard(ctx, kanban.CreateCardInput{
		BoardID:     board.ID,
		ColumnID:    colProp.ID,
		Title:       "Contrato Gamma",
		Description: "Expansão de licenças",
		OwnerID:     "owner_1",
		AssigneeIDs: []string{"usr_c"},
		ValueCents:  25_000_00, // R$ 25.000,00
		ContactID:   "cnt_gamma",
		Tags:        []string{"enterprise"},
	})
	if err != nil {
		t.Fatalf("CreateCard d3: %v", err)
	}

	// Mark d2 as Won -> moves to colWon, sets ClosedAt.
	wonCard, err := svc.MarkWon(ctx, d2.ID)
	if err != nil {
		t.Fatalf("MarkWon: %v", err)
	}
	if wonCard.ColumnID != colWon.ID || wonCard.ClosedAt == nil || !wonCard.ClosedAt.Equal(fixedTime) {
		t.Fatalf("unexpected won card: %+v", wonCard)
	}

	// Mark d3 as Lost -> moves to colLost, sets ClosedAt and LostReason.
	lostCard, err := svc.MarkLost(ctx, d3.ID, "preço acima do orçamento")
	if err != nil {
		t.Fatalf("MarkLost: %v", err)
	}
	if lostCard.ColumnID != colLost.ID || lostCard.ClosedAt == nil || lostCard.LostReason != "preço acima do orçamento" {
		t.Fatalf("unexpected lost card: %+v", lostCard)
	}

	// Verify GetBoardSummary calculations in int64 cents.
	// colQual: d1 (100_000_00, prob 20%) -> weighted 20_000_00
	// colProp: empty -> 0
	// colWon:  d2 (50_000_00, prob 100%) -> weighted 50_000_00, WonValueCents 50_000_00
	// colLost: d3 (25_000_00, prob 0%)   -> weighted 0, LostCount 1, LostValueCents 25_000_00
	summary, err := svc.GetBoardSummary(ctx, board.ID)
	if err != nil {
		t.Fatalf("GetBoardSummary: %v", err)
	}
	if summary.CardCount != 3 {
		t.Fatalf("CardCount = %d, want 3", summary.CardCount)
	}
	if summary.TotalValueCents != 175_000_00 {
		t.Fatalf("TotalValueCents = %d, want 17500000", summary.TotalValueCents)
	}
	if summary.WeightedValueCents != 70_000_00 {
		t.Fatalf("WeightedValueCents = %d, want 7000000", summary.WeightedValueCents)
	}
	if summary.WonCount != 1 || summary.WonValueCents != 50_000_00 {
		t.Fatalf("Won = (%d, %d), want (1, 5000000)", summary.WonCount, summary.WonValueCents)
	}
	if summary.LostCount != 1 || summary.LostValueCents != 25_000_00 {
		t.Fatalf("Lost = (%d, %d), want (1, 2500000)", summary.LostCount, summary.LostValueCents)
	}
	if len(summary.Columns) != 4 || summary.Columns[0].WeightedValueCents != 20_000_00 {
		t.Fatalf("unexpected column summaries: %+v", summary.Columns)
	}

	// FilterCards checks.
	byOwner, err := svc.FilterCards(ctx, board.ID, kanban.CardFilter{OwnerID: "owner_1"})
	if err != nil || len(byOwner) != 2 {
		t.Fatalf("FilterCards owner_1: got %d, err=%v", len(byOwner), err)
	}
	byAssignee, err := svc.FilterCards(ctx, board.ID, kanban.CardFilter{AssigneeID: "usr_b"})
	if err != nil || len(byAssignee) != 2 {
		t.Fatalf("FilterCards usr_b: got %d, err=%v", len(byAssignee), err)
	}
	byContact, err := svc.FilterCards(ctx, board.ID, kanban.CardFilter{ContactID: "cnt_alpha"})
	if err != nil || len(byContact) != 1 || byContact[0].ID != d1.ID {
		t.Fatalf("FilterCards cnt_alpha: got %+v, err=%v", byContact, err)
	}
	byTag, err := svc.FilterCards(ctx, board.ID, kanban.CardFilter{Tag: "enterprise"})
	if err != nil || len(byTag) != 2 {
		t.Fatalf("FilterCards tag enterprise: got %d, err=%v", len(byTag), err)
	}
	byQuery, err := svc.FilterCards(ctx, board.ID, kanban.CardFilter{Query: "erp"})
	if err != nil || len(byQuery) != 1 || byQuery[0].ID != d2.ID {
		t.Fatalf("FilterCards query erp: got %+v, err=%v", byQuery, err)
	}
	byCol, err := svc.FilterCards(ctx, board.ID, kanban.CardFilter{ColumnID: colWon.ID})
	if err != nil || len(byCol) != 1 || byCol[0].ID != d2.ID {
		t.Fatalf("FilterCards colWon: got %+v, err=%v", byCol, err)
	}

	// Moving a lost card back to an open column clears ClosedAt and LostReason.
	reopened, err := svc.MoveCard(ctx, d3.ID, colProp.ID, 0)
	if err != nil {
		t.Fatalf("MoveCard reopen: %v", err)
	}
	if reopened.ClosedAt != nil || reopened.LostReason != "" {
		t.Fatalf("expected reopened card to clear ClosedAt/LostReason: %+v", reopened)
	}

	// Moving an open card directly to StageWon sets ClosedAt automatically.
	autoWon, err := svc.MoveCard(ctx, d1.ID, colWon.ID, 0)
	if err != nil {
		t.Fatalf("MoveCard to StageWon: %v", err)
	}
	if autoWon.ClosedAt == nil {
		t.Fatalf("expected ClosedAt to be set when moved to StageWon: %+v", autoWon)
	}

	// Multi-tenant isolation for new methods.
	if _, err := svc.FilterCards(ctxOther, board.ID, kanban.CardFilter{}); !errors.Is(err, kanban.ErrNotFound) {
		t.Fatalf("FilterCards cross-tenant: got %v, want ErrNotFound", err)
	}
	if _, err := svc.GetBoardSummary(ctxOther, board.ID); !errors.Is(err, kanban.ErrNotFound) {
		t.Fatalf("GetBoardSummary cross-tenant: got %v, want ErrNotFound", err)
	}
	if _, err := svc.MarkWon(ctxOther, d1.ID); !errors.Is(err, kanban.ErrNotFound) {
		t.Fatalf("MarkWon cross-tenant: got %v, want ErrNotFound", err)
	}
	if _, err := svc.MarkLost(ctxOther, d1.ID, "x"); !errors.Is(err, kanban.ErrNotFound) {
		t.Fatalf("MarkLost cross-tenant: got %v, want ErrNotFound", err)
	}
}

func TestDealsConcurrencyRace(t *testing.T) {
	svc := kanban.NewService(kanban.NewMemoryStore())
	ctx := tenantCtx(t, "race-deals")

	board, err := svc.CreateBoard(ctx, kanban.CreateBoardInput{Name: "Deals Race", Kind: kanban.BoardKindDeals})
	if err != nil {
		t.Fatalf("CreateBoard: %v", err)
	}
	colOpen, _ := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "Open", Position: 0, Probability: 50, StageKind: kanban.StageOpen})
	_, _ = svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "Won", Position: 1, Probability: 100, StageKind: kanban.StageWon})
	_, _ = svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "Lost", Position: 2, Probability: 0, StageKind: kanban.StageLost})

	const workers = 10
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(idx int) {
			defer wg.Done()
			c, err := svc.CreateCard(ctx, kanban.CreateCardInput{
				BoardID:     board.ID,
				ColumnID:    colOpen.ID,
				Title:       fmt.Sprintf("Deal %d", idx),
				OwnerID:     "owner_race",
				AssigneeIDs: []string{"u1", "u2"},
				ValueCents:  10_000,
				Tags:        []string{"race"},
			})
			if err != nil {
				t.Errorf("CreateCard %d: %v", idx, err)
				return
			}
			if idx%2 == 0 {
				if _, err := svc.MarkWon(ctx, c.ID); err != nil {
					t.Errorf("MarkWon %d: %v", idx, err)
				}
			} else {
				if _, err := svc.MarkLost(ctx, c.ID, "timeout"); err != nil {
					t.Errorf("MarkLost %d: %v", idx, err)
				}
			}
			if _, err := svc.ListBoards(ctx); err != nil {
				t.Errorf("ListBoards %d: %v", idx, err)
			}
			if _, err := svc.FilterCards(ctx, board.ID, kanban.CardFilter{OwnerID: "owner_race", Tag: "race"}); err != nil {
				t.Errorf("FilterCards %d: %v", idx, err)
			}
			if _, err := svc.GetBoardSummary(ctx, board.ID); err != nil {
				t.Errorf("GetBoardSummary %d: %v", idx, err)
			}
		}(i)
	}
	wg.Wait()

	summary, err := svc.GetBoardSummary(ctx, board.ID)
	if err != nil {
		t.Fatalf("final GetBoardSummary: %v", err)
	}
	if summary.CardCount != workers || summary.WonCount != workers/2 || summary.LostCount != workers/2 {
		t.Fatalf("unexpected final summary: %+v", summary)
	}
}
