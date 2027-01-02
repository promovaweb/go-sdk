package kanban_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/kanban"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func tenantCtx(t *testing.T, id string) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), id)
	if err != nil {
		t.Fatalf("tenant.WithTenant(%q): %v", id, err)
	}
	return ctx
}

func TestFailClosedWithoutTenant(t *testing.T) {
	svc := kanban.NewService(kanban.NewMemoryStore())
	ctx := context.Background()

	if _, err := svc.CreateBoard(ctx, kanban.CreateBoardInput{Name: "Sprint"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("CreateBoard: got %v, want ErrMissingTenant", err)
	}
	if _, err := svc.GetBoardView(ctx, "brd_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("GetBoardView: got %v, want ErrMissingTenant", err)
	}
	if _, err := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: "brd_1", Name: "Todo"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("AddColumn: got %v, want ErrMissingTenant", err)
	}
	if _, err := svc.CreateCard(ctx, kanban.CreateCardInput{BoardID: "brd_1", ColumnID: "col_1", Title: "Task"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("CreateCard: got %v, want ErrMissingTenant", err)
	}
	if _, err := svc.UpdateCard(ctx, "crd_1", kanban.UpdateCardInput{Title: "Task"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("UpdateCard: got %v, want ErrMissingTenant", err)
	}
	if err := svc.DeleteCard(ctx, "crd_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("DeleteCard: got %v, want ErrMissingTenant", err)
	}
	if _, err := svc.MoveCard(ctx, "crd_1", "col_2", 0); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("MoveCard: got %v, want ErrMissingTenant", err)
	}
}

func TestBoardColumnsCardsAndBoardView(t *testing.T) {
	fixedTime := time.Date(2026, 5, 10, 12, 0, 0, 0, time.UTC)
	svc := kanban.NewService(
		kanban.NewMemoryStore(),
		kanban.WithClock(func() time.Time { return fixedTime }),
	)
	ctx := tenantCtx(t, "acme")

	board, err := svc.CreateBoard(ctx, kanban.CreateBoardInput{
		Name:        "Produto Q2",
		Description: "Roadmap principal",
	})
	if err != nil {
		t.Fatalf("CreateBoard: %v", err)
	}
	if board.TenantID != "acme" || board.Name != "Produto Q2" {
		t.Fatalf("unexpected board: %+v", board)
	}

	colTodo, err := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "A Fazer", Position: 0})
	if err != nil {
		t.Fatalf("AddColumn todo: %v", err)
	}
	colDone, err := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "Concluído", Position: 1})
	if err != nil {
		t.Fatalf("AddColumn done: %v", err)
	}
	// Insert "Em Progresso" between "A Fazer" and "Concluído".
	colDoing, err := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "Em Progresso", Position: 1, WIPLimit: 2})
	if err != nil {
		t.Fatalf("AddColumn doing: %v", err)
	}

	due := fixedTime.Add(48 * time.Hour)
	labels := []string{"backend", "urgente"}
	meta := map[string]string{"origin": "cli"}

	c1, err := svc.CreateCard(ctx, kanban.CreateCardInput{
		BoardID:     board.ID,
		ColumnID:    colTodo.ID,
		Title:       "Criar API",
		Description: "Endpoints REST",
		AssigneeID:  "usr_1",
		Labels:      labels,
		DueAt:       &due,
		Metadata:    meta,
	})
	if err != nil {
		t.Fatalf("CreateCard c1: %v", err)
	}

	// Mutate caller slices/maps to verify defensive copy.
	labels[0] = "mutated"
	meta["origin"] = "mutated"

	c2, err := svc.CreateCard(ctx, kanban.CreateCardInput{
		BoardID:  board.ID,
		ColumnID: colTodo.ID,
		Title:    "Escrever testes",
	})
	if err != nil {
		t.Fatalf("CreateCard c2: %v", err)
	}

	updatedC1, err := svc.UpdateCard(ctx, c1.ID, kanban.UpdateCardInput{
		Title:       "Criar API v2",
		Description: "Endpoints REST + OpenAPI",
		AssigneeID:  "usr_2",
		Labels:      []string{"api"},
		DueAt:       &due,
		Metadata:    map[string]string{"origin": "web"},
	})
	if err != nil {
		t.Fatalf("UpdateCard: %v", err)
	}
	if updatedC1.Title != "Criar API v2" || updatedC1.AssigneeID != "usr_2" || updatedC1.Position != 0 {
		t.Fatalf("unexpected updated card: %+v", updatedC1)
	}

	view, err := svc.GetBoardView(ctx, board.ID)
	if err != nil {
		t.Fatalf("GetBoardView: %v", err)
	}
	if len(view.Columns) != 3 {
		t.Fatalf("got %d columns, want 3", len(view.Columns))
	}
	wantColIDs := []string{colTodo.ID, colDoing.ID, colDone.ID}
	for i, wantID := range wantColIDs {
		if view.Columns[i].ID != wantID || view.Columns[i].Position != i {
			t.Fatalf("column[%d] = (%s, pos %d), want (%s, pos %d)", i, view.Columns[i].ID, view.Columns[i].Position, wantID, i)
		}
	}
	if len(view.Columns[0].Cards) != 2 {
		t.Fatalf("got %d cards in todo, want 2", len(view.Columns[0].Cards))
	}
	if view.Columns[0].Cards[0].ID != c1.ID || view.Columns[0].Cards[1].ID != c2.ID {
		t.Fatalf("unexpected card order: %+v", view.Columns[0].Cards)
	}
	if view.Columns[0].Cards[0].Metadata["origin"] != "web" {
		t.Fatalf("metadata mismatch: %+v", view.Columns[0].Cards[0].Metadata)
	}

	// Delete c1 and verify c2 is reindexed to position 0.
	if err := svc.DeleteCard(ctx, c1.ID); err != nil {
		t.Fatalf("DeleteCard: %v", err)
	}
	view, err = svc.GetBoardView(ctx, board.ID)
	if err != nil {
		t.Fatalf("GetBoardView after delete: %v", err)
	}
	if len(view.Columns[0].Cards) != 1 || view.Columns[0].Cards[0].ID != c2.ID || view.Columns[0].Cards[0].Position != 0 {
		t.Fatalf("unexpected cards after delete: %+v", view.Columns[0].Cards)
	}
}

func TestMoveCardSameColumnCrossColumnAndWIPLimit(t *testing.T) {
	svc := kanban.NewService(kanban.NewMemoryStore())
	ctx := tenantCtx(t, "acme")

	board, err := svc.CreateBoard(ctx, kanban.CreateBoardInput{Name: "Fluxo"})
	if err != nil {
		t.Fatalf("CreateBoard: %v", err)
	}
	colA, err := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "Backlog", Position: 0})
	if err != nil {
		t.Fatalf("AddColumn A: %v", err)
	}
	colB, err := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "Doing", Position: 1, WIPLimit: 2})
	if err != nil {
		t.Fatalf("AddColumn B: %v", err)
	}

	c0, _ := svc.CreateCard(ctx, kanban.CreateCardInput{BoardID: board.ID, ColumnID: colA.ID, Title: "C0"})
	c1, _ := svc.CreateCard(ctx, kanban.CreateCardInput{BoardID: board.ID, ColumnID: colA.ID, Title: "C1"})
	c2, _ := svc.CreateCard(ctx, kanban.CreateCardInput{BoardID: board.ID, ColumnID: colA.ID, Title: "C2"})

	// Move within same column: move c2 to position 0 -> order becomes [c2, c0, c1].
	moved, err := svc.MoveCard(ctx, c2.ID, colA.ID, 0)
	if err != nil {
		t.Fatalf("MoveCard same col: %v", err)
	}
	if moved.Position != 0 || moved.ColumnID != colA.ID {
		t.Fatalf("unexpected moved card: %+v", moved)
	}
	view, _ := svc.GetBoardView(ctx, board.ID)
	gotOrder := []string{view.Columns[0].Cards[0].ID, view.Columns[0].Cards[1].ID, view.Columns[0].Cards[2].ID}
	wantOrder := []string{c2.ID, c0.ID, c1.ID}
	for i := range wantOrder {
		if gotOrder[i] != wantOrder[i] || view.Columns[0].Cards[i].Position != i {
			t.Fatalf("same-col reorder[%d]: got (%s, %d), want (%s, %d)", i, gotOrder[i], view.Columns[0].Cards[i].Position, wantOrder[i], i)
		}
	}

	// Move c2 and c0 to colB (WIPLimit = 2).
	if _, err := svc.MoveCard(ctx, c2.ID, colB.ID, 0); err != nil {
		t.Fatalf("MoveCard c2 -> colB: %v", err)
	}
	if _, err := svc.MoveCard(ctx, c0.ID, colB.ID, 0); err != nil {
		t.Fatalf("MoveCard c0 -> colB: %v", err)
	}

	// Moving c1 into colB must fail with ErrWIPLimitReached.
	if _, err := svc.MoveCard(ctx, c1.ID, colB.ID, 0); !errors.Is(err, kanban.ErrWIPLimitReached) {
		t.Fatalf("MoveCard over WIP limit: got %v, want ErrWIPLimitReached", err)
	}

	// Reordering within colB while at WIP limit must still succeed.
	if _, err := svc.MoveCard(ctx, c0.ID, colB.ID, 1); err != nil {
		t.Fatalf("MoveCard reorder within full column: %v", err)
	}

	view, _ = svc.GetBoardView(ctx, board.ID)
	if len(view.Columns[0].Cards) != 1 || view.Columns[0].Cards[0].ID != c1.ID || view.Columns[0].Cards[0].Position != 0 {
		t.Fatalf("unexpected colA cards: %+v", view.Columns[0].Cards)
	}
	if len(view.Columns[1].Cards) != 2 || view.Columns[1].Cards[0].ID != c2.ID || view.Columns[1].Cards[1].ID != c0.ID {
		t.Fatalf("unexpected colB cards: %+v", view.Columns[1].Cards)
	}

	// Moving a card to a column in a different board must return ErrBoardMismatch.
	board2, _ := svc.CreateBoard(ctx, kanban.CreateBoardInput{Name: "Outro Board"})
	colOther, _ := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board2.ID, Name: "Todo", Position: 0})
	if _, err := svc.MoveCard(ctx, c1.ID, colOther.ID, 0); !errors.Is(err, kanban.ErrBoardMismatch) {
		t.Fatalf("MoveCard cross-board: got %v, want ErrBoardMismatch", err)
	}
}

func TestMultiTenantIsolation(t *testing.T) {
	svc := kanban.NewService(kanban.NewMemoryStore())
	ctxA := tenantCtx(t, "tenant-a")
	ctxB := tenantCtx(t, "tenant-b")

	boardA, err := svc.CreateBoard(ctxA, kanban.CreateBoardInput{Name: "Board A"})
	if err != nil {
		t.Fatalf("CreateBoard A: %v", err)
	}
	colA, err := svc.AddColumn(ctxA, kanban.AddColumnInput{BoardID: boardA.ID, Name: "Todo", Position: 0})
	if err != nil {
		t.Fatalf("AddColumn A: %v", err)
	}
	cardA, err := svc.CreateCard(ctxA, kanban.CreateCardInput{BoardID: boardA.ID, ColumnID: colA.ID, Title: "Secret A"})
	if err != nil {
		t.Fatalf("CreateCard A: %v", err)
	}

	// Tenant B must not see or mutate Tenant A's board, columns, or cards.
	if _, err := svc.GetBoardView(ctxB, boardA.ID); !errors.Is(err, kanban.ErrNotFound) {
		t.Fatalf("GetBoardView cross-tenant: got %v, want ErrNotFound", err)
	}
	if _, err := svc.AddColumn(ctxB, kanban.AddColumnInput{BoardID: boardA.ID, Name: "Inject"}); !errors.Is(err, kanban.ErrNotFound) {
		t.Fatalf("AddColumn cross-tenant: got %v, want ErrNotFound", err)
	}
	if _, err := svc.UpdateCard(ctxB, cardA.ID, kanban.UpdateCardInput{Title: "Hacked"}); !errors.Is(err, kanban.ErrNotFound) {
		t.Fatalf("UpdateCard cross-tenant: got %v, want ErrNotFound", err)
	}
	if err := svc.DeleteCard(ctxB, cardA.ID); !errors.Is(err, kanban.ErrNotFound) {
		t.Fatalf("DeleteCard cross-tenant: got %v, want ErrNotFound", err)
	}
	if _, err := svc.MoveCard(ctxB, cardA.ID, colA.ID, 0); !errors.Is(err, kanban.ErrNotFound) {
		t.Fatalf("MoveCard cross-tenant: got %v, want ErrNotFound", err)
	}
}

func TestActorMetadataOption(t *testing.T) {
	svc := kanban.NewService(kanban.NewMemoryStore(), kanban.WithActorMetadata())
	ctx := tenantCtx(t, "acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:       "usr_42",
		Type:     identity.TypeUser,
		TenantID: "acme",
	})

	board, _ := svc.CreateBoard(ctx, kanban.CreateBoardInput{Name: "Ops"})
	col, _ := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "Todo"})
	card, err := svc.CreateCard(ctx, kanban.CreateCardInput{BoardID: board.ID, ColumnID: col.ID, Title: "Deploy"})
	if err != nil {
		t.Fatalf("CreateCard: %v", err)
	}
	if card.Metadata["created_by"] != "usr_42" || card.Metadata["updated_by"] != "usr_42" {
		t.Fatalf("unexpected actor metadata: %+v", card.Metadata)
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := kanban.NewService(kanban.NewMemoryStore())
	ctx := tenantCtx(t, "race-tenant")

	board, err := svc.CreateBoard(ctx, kanban.CreateBoardInput{Name: "Concurrent"})
	if err != nil {
		t.Fatalf("CreateBoard: %v", err)
	}
	col1, err := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "Col1", Position: 0})
	if err != nil {
		t.Fatalf("AddColumn 1: %v", err)
	}
	col2, err := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "Col2", Position: 1, WIPLimit: 5})
	if err != nil {
		t.Fatalf("AddColumn 2: %v", err)
	}

	const workers = 12
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(idx int) {
			defer wg.Done()
			card, err := svc.CreateCard(ctx, kanban.CreateCardInput{
				BoardID:  board.ID,
				ColumnID: col1.ID,
				Title:    fmt.Sprintf("Card %d", idx),
			})
			if err != nil {
				t.Errorf("CreateCard %d: %v", idx, err)
				return
			}
			_, err = svc.MoveCard(ctx, card.ID, col2.ID, 0)
			if err != nil && !errors.Is(err, kanban.ErrWIPLimitReached) {
				t.Errorf("MoveCard %d: %v", idx, err)
			}
			if _, err := svc.GetBoardView(ctx, board.ID); err != nil {
				t.Errorf("GetBoardView %d: %v", idx, err)
			}
		}(i)
	}
	wg.Wait()

	view, err := svc.GetBoardView(ctx, board.ID)
	if err != nil {
		t.Fatalf("final GetBoardView: %v", err)
	}
	totalCards := len(view.Columns[0].Cards) + len(view.Columns[1].Cards)
	if totalCards != workers {
		t.Fatalf("total cards = %d, want %d", totalCards, workers)
	}
	if len(view.Columns[1].Cards) > 5 {
		t.Fatalf("col2 exceeded WIP limit 5: got %d", len(view.Columns[1].Cards))
	}
}
