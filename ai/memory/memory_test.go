package memory

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"io/fs"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func TestRememberRecallUpsertAndFilters(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	svc := NewService(NewMemoryStore(), WithClock(func() time.Time { return now }))
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	subj := Subject{Kind: SubjectUser, ID: "u_1"}
	first, err := svc.Remember(ctx, MemoryItem{
		SubjectKind: subj.Kind,
		SubjectID:   subj.ID,
		Kind:        KindPreference,
		Key:         "idioma",
		Content:     "Prefere respostas em inglês",
		Confidence:  0.8,
		Tags:        []string{"perfil", "ui"},
	})
	if err != nil {
		t.Fatalf("Remember failed: %v", err)
	}

	// Upsert pela mesma chave (Subject, Kind, Key).
	updated, err := svc.Remember(ctx, MemoryItem{
		SubjectKind: subj.Kind,
		SubjectID:   subj.ID,
		Kind:        KindPreference,
		Key:         "idioma",
		Content:     "Prefere respostas em português do Brasil",
		Confidence:  0.95,
		Tags:        []string{"perfil", "pt-br"},
	})
	if err != nil {
		t.Fatalf("Remember upsert failed: %v", err)
	}
	if updated.ID != first.ID {
		t.Fatalf("expected upsert to keep ID %q, got %q", first.ID, updated.ID)
	}

	// Item expirado nao deve aparecer por padrao.
	expiredAt := now.Add(-time.Minute)
	if _, err := svc.Remember(ctx, MemoryItem{
		SubjectKind: subj.Kind,
		SubjectID:   subj.ID,
		Kind:        KindFact,
		Key:         "cupom",
		Content:     "Cupom antigo expirado",
		ExpiresAt:   &expiredAt,
	}); err != nil {
		t.Fatalf("Remember expired failed: %v", err)
	}

	// Fato ativo.
	if _, err := svc.Remember(ctx, MemoryItem{
		SubjectKind: subj.Kind,
		SubjectID:   subj.ID,
		Kind:        KindFact,
		Key:         "plano",
		Content:     "Cliente do plano Pro anual",
		Confidence:  0.9,
		Tags:        []string{"assinatura"},
	}); err != nil {
		t.Fatalf("Remember fact failed: %v", err)
	}

	items, err := svc.Recall(ctx, RecallFilter{Subject: &subj})
	if err != nil {
		t.Fatalf("Recall failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 active items, got %d", len(items))
	}
	if items[0].Key != "idioma" {
		t.Fatalf("expected highest confidence item first, got %q", items[0].Key)
	}

	withExpired, err := svc.Recall(ctx, RecallFilter{Subject: &subj, IncludeExpired: true})
	if err != nil {
		t.Fatalf("Recall IncludeExpired failed: %v", err)
	}
	if len(withExpired) != 3 {
		t.Fatalf("expected 3 items with expired, got %d", len(withExpired))
	}

	byQuery, err := svc.Recall(ctx, RecallFilter{Subject: &subj, Query: "pro anual"})
	if err != nil {
		t.Fatalf("Recall query failed: %v", err)
	}
	if len(byQuery) != 1 || byQuery[0].Key != "plano" {
		t.Fatalf("unexpected query result: %+v", byQuery)
	}
}

func TestUpdateForgetForgetSubjectAndPrune(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	svc := NewService(NewMemoryStore(), WithClock(func() time.Time { return now }))
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	subjA := Subject{Kind: SubjectContact, ID: "c_1"}
	subjB := Subject{Kind: SubjectContact, ID: "c_2"}

	itemA1, _ := svc.Remember(ctx, MemoryItem{SubjectKind: subjA.Kind, SubjectID: subjA.ID, Kind: KindFact, Content: "Fato A1"})
	_, _ = svc.Remember(ctx, MemoryItem{SubjectKind: subjA.Kind, SubjectID: subjA.ID, Kind: KindFact, Content: "Fato A2"})
	past := now.Add(-time.Hour)
	_, _ = svc.Remember(ctx, MemoryItem{SubjectKind: subjB.Kind, SubjectID: subjB.ID, Kind: KindEpisodic, Content: "Expirado B", ExpiresAt: &past})
	itemB2, _ := svc.Remember(ctx, MemoryItem{SubjectKind: subjB.Kind, SubjectID: subjB.ID, Kind: KindFact, Content: "Fato B2"})

	itemA1.Content = "Fato A1 atualizado"
	upd, err := svc.Update(ctx, itemA1)
	if err != nil || upd.Content != "Fato A1 atualizado" {
		t.Fatalf("Update failed: item=%+v err=%v", upd, err)
	}

	pruned, err := svc.PruneExpired(ctx)
	if err != nil || pruned != 1 {
		t.Fatalf("expected 1 pruned item, got %d err=%v", pruned, err)
	}

	removed, err := svc.ForgetSubject(ctx, subjA)
	if err != nil || removed != 2 {
		t.Fatalf("expected 2 forgotten items for LGPD subject, got %d err=%v", removed, err)
	}

	if err := svc.Forget(ctx, itemB2.ID); err != nil {
		t.Fatalf("Forget failed: %v", err)
	}
	if err := svc.Forget(ctx, itemB2.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second Forget, got %v", err)
	}
}

func TestCorrectionAndBuildContextPrompt(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	svc := NewService(NewMemoryStore(), WithClock(func() time.Time { return now }))
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	subj := Subject{Kind: SubjectUser, ID: "u_9"}
	_, _ = svc.Remember(ctx, MemoryItem{SubjectKind: subj.Kind, SubjectID: subj.ID, Kind: KindFact, Key: "cargo", Content: "Diretor de Operações"})
	_, _ = svc.Remember(ctx, MemoryItem{SubjectKind: subj.Kind, SubjectID: subj.ID, Kind: KindPreference, Key: "tom", Content: "Respostas diretas e objetivas"})

	_, err := svc.RecordCorrection(
		ctx,
		"support-agent",
		"Qual o prazo de cancelamento?",
		"Você pode cancelar em 90 dias.",
		"Você pode cancelar em até 7 dias corridos.",
		"Nunca informe prazo de cancelamento diferente de 7 dias corridos.",
	)
	if err != nil {
		t.Fatalf("RecordCorrection failed: %v", err)
	}

	list, err := svc.ListCorrections(ctx, "support-agent", 10)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListCorrections failed: len=%d err=%v", len(list), err)
	}

	prompt, err := svc.BuildContextPrompt(ctx, subj, "support-agent", 10)
	if err != nil {
		t.Fatalf("BuildContextPrompt failed: %v", err)
	}
	for _, expected := range []string{"## Memória do Contexto", "Diretor de Operações", "Respostas diretas e objetivas", "7 dias corridos"} {
		if !strings.Contains(prompt, expected) {
			t.Fatalf("expected prompt to contain %q, got:\n%s", expected, prompt)
		}
	}
}

func TestExtractFromSessionWithMockProvider(t *testing.T) {
	mock := ai.NewMockProvider("local").WithResponses(ai.ChatResponse{
		ID:      "r1",
		Model:   "mock-1",
		Message: ai.AssistantMessage("```json\n{\"items\":[{\"kind\":\"preference\",\"key\":\"canal\",\"content\":\"Prefere contato por WhatsApp\",\"confidence\":0.92,\"tags\":[\"contato\"]}]}\n```"),
	})

	extractor := NewLLMExtractor(mock, "mock-1")
	svc := NewService(NewMemoryStore(), WithExtractor(extractor))
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	saved, err := svc.ExtractFromSession(ctx, Subject{Kind: SubjectContact, ID: "c_42"}, "sess_1", []ai.Message{
		ai.UserMessage("Pode me responder pelo WhatsApp?"),
	})
	if err != nil {
		t.Fatalf("ExtractFromSession failed: %v", err)
	}
	if len(saved) != 1 || saved[0].Key != "canal" || saved[0].SourceSessionID != "sess_1" {
		t.Fatalf("unexpected extracted items: %+v", saved)
	}
}

func TestFailClosedTenantIsolation(t *testing.T) {
	svc := NewService(NewMemoryStore())
	subj := Subject{Kind: SubjectUser, ID: "u_1"}

	if _, err := svc.Remember(context.Background(), MemoryItem{
		SubjectKind: subj.Kind,
		SubjectID:   subj.ID,
		Kind:        KindFact,
		Content:     "Sem tenant",
	}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}

	ctxA := tenant.MustWithTenant(context.Background(), "tenant-a")
	ctxB := tenant.MustWithTenant(context.Background(), "tenant-b")
	_, _ = svc.Remember(ctxA, MemoryItem{SubjectKind: subj.Kind, SubjectID: subj.ID, Kind: KindFact, Content: "Segredo A"})

	itemsB, err := svc.Recall(ctxB, RecallFilter{Subject: &subj})
	if err != nil {
		t.Fatalf("Recall tenant-b failed: %v", err)
	}
	if len(itemsB) != 0 {
		t.Fatalf("tenant isolation violated: got %+v", itemsB)
	}
}

func TestMigrationsFS(t *testing.T) {
	data, err := fs.ReadFile(Migrations(), "0001_create_memory_tables.sql")
	if err != nil {
		t.Fatalf("read migration failed: %v", err)
	}
	sqlText := string(data)
	for _, want := range []string{"ai_memory_items", "ai_memory_corrections", "tenant_id"} {
		if !strings.Contains(sqlText, want) {
			t.Fatalf("migration missing %q", want)
		}
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	subj := Subject{Kind: SubjectUser, ID: "u_race"}

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			_, _ = svc.Remember(ctx, MemoryItem{
				SubjectKind: subj.Kind,
				SubjectID:   subj.ID,
				Kind:        KindFact,
				Key:         "shared",
				Content:     "valor",
			})
			_, _ = svc.Recall(ctx, RecallFilter{Subject: &subj})
		}(i)
	}
	wg.Wait()
}

// --- Fake SQL Driver em memoria (zero CGO) para validar SQLStore (? e $1) ---

type fakeMemoryDriver struct {
	mu      sync.Mutex
	queries []string
	items   map[string]MemoryItem
}

func (d *fakeMemoryDriver) Open(name string) (driver.Conn, error) {
	return &fakeConn{d: d}, nil
}

type fakeConn struct {
	d *fakeMemoryDriver
}

func (c *fakeConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *fakeConn) Close() error                        { return nil }
func (c *fakeConn) Begin() (driver.Tx, error)           { return nil, errors.New("not implemented") }

func (c *fakeConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.d.mu.Lock()
	defer c.d.mu.Unlock()
	c.d.queries = append(c.d.queries, query)

	switch {
	case strings.HasPrefix(query, "INSERT INTO ai_memory_items"):
		id := args[0].Value.(string)
		c.d.items[id] = MemoryItem{
			ID:          id,
			TenantID:    args[1].Value.(string),
			SubjectKind: SubjectKind(args[2].Value.(string)),
			SubjectID:   args[3].Value.(string),
			Kind:        MemoryKind(args[4].Value.(string)),
			Key:         args[5].Value.(string),
			Content:     args[6].Value.(string),
			Confidence:  args[7].Value.(float64),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(query, "DELETE FROM ai_memory_items"):
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(query, "INSERT INTO ai_memory_corrections"):
		return driver.RowsAffected(1), nil
	default:
		return driver.RowsAffected(1), nil
	}
}

func (c *fakeConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.d.mu.Lock()
	defer c.d.mu.Unlock()
	c.d.queries = append(c.d.queries, query)

	if strings.Contains(query, "SELECT id, created_at FROM ai_memory_items") {
		return &fakeRows{cols: []string{"id", "created_at"}}, nil
	}
	if strings.Contains(query, "FROM ai_memory_items") {
		var rows [][]driver.Value
		for _, it := range c.d.items {
			rows = append(rows, []driver.Value{
				it.ID, it.TenantID, string(it.SubjectKind), it.SubjectID,
				string(it.Kind), it.Key, it.Content, it.Confidence,
				"", "[]", "{}", nil,
				it.CreatedAt.Format(time.RFC3339Nano), it.UpdatedAt.Format(time.RFC3339Nano),
			})
		}
		return &fakeRows{
			cols: []string{"id", "tenant_id", "subject_kind", "subject_id", "kind", "mem_key", "content", "confidence", "source_session_id", "tags_json", "metadata_json", "expires_at", "created_at", "updated_at"},
			data: rows,
		}, nil
	}
	return &fakeRows{cols: []string{"id", "tenant_id", "agent_id", "input_text", "wrong_output", "corrected_output", "rule_text", "created_at"}}, nil
}

type fakeRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *fakeRows) Columns() []string { return r.cols }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

func TestSQLStorePlaceholders(t *testing.T) {
	fd := &fakeMemoryDriver{items: make(map[string]MemoryItem)}
	sql.Register("fake_mem_test_0083", fd)
	db, err := sql.Open("fake_mem_test_0083", "")
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	defer db.Close()

	// SQLite (?)
	sqliteStore := NewSQLStore(db)
	ctx := context.Background()
	item := MemoryItem{
		ID: "m1", TenantID: "acme", SubjectKind: SubjectUser, SubjectID: "u1",
		Kind: KindFact, Key: "cidade", Content: "São Paulo", Confidence: 1,
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if _, err := sqliteStore.Save(ctx, item); err != nil {
		t.Fatalf("sqlite Save failed: %v", err)
	}
	if !strings.Contains(fd.queries[len(fd.queries)-1], "?") {
		t.Fatalf("expected ? placeholders, got %s", fd.queries[len(fd.queries)-1])
	}

	// Postgres ($1)
	pgStore := NewSQLStore(db, WithPostgresPlaceholders())
	if _, err := pgStore.Save(ctx, item); err != nil {
		t.Fatalf("pg Save failed: %v", err)
	}
	if !strings.Contains(fd.queries[len(fd.queries)-1], "$1") {
		t.Fatalf("expected $1 placeholders, got %s", fd.queries[len(fd.queries)-1])
	}

	// Nil DB
	if _, err := NewSQLStore(nil).Get(ctx, "acme", "m1"); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}
}
