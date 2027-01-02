package traces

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

func tenantCtx(tID, actorID string) context.Context {
	ctx := tenant.MustWithTenant(context.Background(), tID)
	if actorID != "" {
		ctx = WithTraceMeta(ctx, TraceMeta{ActorID: actorID})
	}
	return ctx
}

type fakeProvider struct {
	name      string
	chatFn    func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error)
	streamFn  func(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error)
}

func (f *fakeProvider) Name() string { return f.name }

func (f *fakeProvider) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	if f.chatFn != nil {
		return f.chatFn(ctx, req)
	}
	return ai.ChatResponse{}, nil
}

func (f *fakeProvider) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	if f.streamFn != nil {
		return f.streamFn(ctx, req)
	}
	ch := make(chan ai.StreamChunk)
	close(ch)
	return ch, nil
}

func TestPricingTableInt64(t *testing.T) {
	pt := DefaultPricingTable()

	// openai gpt-4o: input 250_000_000, output 1_000_000_000, cached 125_000_000 per 1M
	// 1000 input (200 cached => 800 normal), 500 output:
	// normal input: 800 * 250_000_000 / 1_000_000 = 200_000
	// cached input: 200 * 125_000_000 / 1_000_000 = 25_000
	// output:       500 * 1_000_000_000 / 1_000_000 = 500_000
	// total = 725_000 micro-cents
	got := pt.EstimateCost("openai", "gpt-4o", 1000, 500, 200)
	want := int64(725_000)
	if got != want {
		t.Fatalf("EstimateCost(openai/gpt-4o) = %d, want %d", got, want)
	}

	// Ollama local must always be 0 even for custom model names.
	if c := pt.EstimateCost("ollama", "meu-modelo-local", 50_000, 10_000, 0); c != 0 {
		t.Fatalf("EstimateCost(ollama) = %d, want 0", c)
	}

	// Unknown model returns 0.
	if c := pt.EstimateCost("unknown", "nope", 1000, 1000, 0); c != 0 {
		t.Fatalf("EstimateCost(unknown) = %d, want 0", c)
	}

	// Custom price via Set.
	pt.Set(ModelPrice{
		Provider:         "custom",
		Model:            "m1",
		InputPer1M:       1_000_000,
		OutputPer1M:      2_000_000,
		CachedInputPer1M: 500_000,
	})
	if c := pt.EstimateCost("custom", "m1", 1000, 1000, 0); c != 3000 {
		t.Fatalf("EstimateCost(custom/m1) = %d, want 3000", c)
	}
}

func TestTracedProviderChatAndRedactor(t *testing.T) {
	store := NewMemoryStore()
	svc := NewService(store)

	var tick int
	baseTime := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time {
		tick++
		return baseTime.Add(time.Duration(tick) * 50 * time.Millisecond)
	}

	var observed TraceRecord
	fp := &fakeProvider{
		name: "openai",
		chatFn: func(_ context.Context, _ ai.ChatRequest) (ai.ChatResponse, error) {
			return ai.ChatResponse{
				Provider: "openai",
				Model:    "gpt-4o-mini",
				Message:  ai.AssistantMessage("ok segredo-123 resposta"),
				Usage: ai.Usage{
					InputTokens:  1000,
					OutputTokens: 500,
				},
			}, nil
		},
	}

	tp, err := NewTracedProvider(
		fp,
		svc,
		WithClock(clock),
		WithPreviewMaxChars(20),
		WithRedactor(func(s string) string {
			return strings.ReplaceAll(s, "segredo-123", "[REDACTED]")
		}),
		WithOnTrace(func(_ context.Context, rec TraceRecord) {
			observed = rec
		}),
	)
	if err != nil {
		t.Fatalf("NewTracedProvider: %v", err)
	}

	ctx := tenantCtx("ten-1", "usr-1")
	ctx = WithTraceMeta(ctx, TraceMeta{ActorID: "usr-1", AgentID: "agt-1", SessionID: "ses-1", Metadata: map[string]string{"env": "test"}})

	_, err = tp.Chat(ctx, ai.ChatRequest{
		Model:    "gpt-4o-mini",
		Messages: []ai.Message{ai.UserMessage("oi segredo-123")},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}

	if observed.TenantID != "ten-1" || observed.ActorID != "usr-1" || observed.AgentID != "agt-1" || observed.SessionID != "ses-1" {
		t.Fatalf("unexpected trace identity: %+v", observed)
	}
	if observed.Status != StatusOK {
		t.Fatalf("status = %s, want ok", observed.Status)
	}
	if observed.TotalTokens != 1500 {
		t.Fatalf("total_tokens = %d, want 1500", observed.TotalTokens)
	}
	// gpt-4o-mini: input 15_000_000/1M -> 15_000; output 60_000_000/1M -> 30_000 => 45_000
	if observed.CostMicroCents != 45_000 {
		t.Fatalf("cost = %d, want 45000", observed.CostMicroCents)
	}
	if strings.Contains(observed.PromptPreview, "segredo-123") || !strings.Contains(observed.PromptPreview, "[REDACTED]") {
		t.Fatalf("prompt preview not redacted: %q", observed.PromptPreview)
	}
	if len([]rune(observed.ResponsePreview)) > 20 {
		t.Fatalf("response preview not truncated: %q", observed.ResponsePreview)
	}
	if observed.Latency != 50*time.Millisecond {
		t.Fatalf("latency = %v, want 50ms", observed.Latency)
	}

	// Error path.
	fpErr := &fakeProvider{
		name: "openai",
		chatFn: func(_ context.Context, _ ai.ChatRequest) (ai.ChatResponse, error) {
			return ai.ChatResponse{}, errors.New("upstream 500")
		},
	}
	tpErr, _ := NewTracedProvider(fpErr, svc)
	_, err = tpErr.Chat(ctx, ai.ChatRequest{Model: "gpt-4o-mini", Messages: []ai.Message{ai.UserMessage("fail")}})
	if err == nil {
		t.Fatal("expected error from Chat")
	}
	list, err := svc.ListTraces(ctx, TraceFilter{Status: StatusError})
	if err != nil || len(list) != 1 || list[0].ErrorMessage != "upstream 500" {
		t.Fatalf("expected 1 error trace, got %+v err=%v", list, err)
	}
}

func TestTracedProviderStreamTTFT(t *testing.T) {
	store := NewMemoryStore()
	svc := NewService(store)

	var tick int
	baseTime := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time {
		tick++
		return baseTime.Add(time.Duration(tick) * 25 * time.Millisecond)
	}

	fp := &fakeProvider{
		name: "openai",
		streamFn: func(_ context.Context, _ ai.ChatRequest) (<-chan ai.StreamChunk, error) {
			ch := make(chan ai.StreamChunk, 2)
			ch <- ai.StreamChunk{Delta: "ola "}
			ch <- ai.StreamChunk{
				Delta: "mundo",
				Usage: &ai.Usage{InputTokens: 100, OutputTokens: 50, TotalTokens: 150},
			}
			close(ch)
			return ch, nil
		},
	}

	done := make(chan TraceRecord, 1)
	tp, err := NewTracedProvider(fp, svc, WithClock(clock), WithOnTrace(func(_ context.Context, rec TraceRecord) {
		done <- rec
	}))
	if err != nil {
		t.Fatalf("NewTracedProvider: %v", err)
	}

	ctx := tenantCtx("ten-s", "usr-s")
	ch, err := tp.Stream(ctx, ai.ChatRequest{Model: "gpt-4o-mini", Messages: []ai.Message{ai.UserMessage("hi")}})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	var got strings.Builder
	for chunk := range ch {
		got.WriteString(chunk.Delta)
	}
	if got.String() != "ola mundo" {
		t.Fatalf("stream text = %q, want %q", got.String(), "ola mundo")
	}
	rec := <-done
	if rec.TTFT <= 0 {
		t.Fatalf("expected positive TTFT, got %v", rec.TTFT)
	}
	if rec.Latency < rec.TTFT {
		t.Fatalf("expected Latency >= TTFT, got latency=%v ttft=%v", rec.Latency, rec.TTFT)
	}
	if rec.TotalTokens != 150 || rec.Status != StatusOK {
		t.Fatalf("unexpected stream trace: %+v", rec)
	}
}

func TestToolCallsSummaryAndTenantIsolation(t *testing.T) {
	store := NewMemoryStore()
	svc := NewService(store)

	// Fail-closed without tenant.
	if _, err := svc.RecordTrace(context.Background(), TraceRecord{Provider: "openai", Model: "gpt-4o"}); err == nil {
		t.Fatal("expected fail-closed error without tenant")
	}
	if _, err := svc.GetUsageSummary(context.Background(), SummaryFilter{}); err == nil {
		t.Fatal("expected fail-closed error for GetUsageSummary without tenant")
	}

	ctxA := tenantCtx("ten-a", "usr-1")
	ctxB := tenantCtx("ten-b", "usr-2")

	trA, err := svc.RecordTrace(ctxA, TraceRecord{
		AgentID: "agt-1", Provider: "openai", Model: "gpt-4o", Status: StatusOK,
		InputTokens: 100, OutputTokens: 50, CostMicroCents: 1000, Latency: 100 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("RecordTrace A: %v", err)
	}
	_, err = svc.RecordTrace(ctxA, TraceRecord{
		AgentID: "agt-2", Provider: "anthropic", Model: "claude-3-5-sonnet-latest", Status: StatusError,
		InputTokens: 200, OutputTokens: 0, CostMicroCents: 500, Latency: 500 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("RecordTrace A2: %v", err)
	}
	_, err = svc.RecordTrace(ctxB, TraceRecord{
		AgentID: "agt-b", Provider: "openai", Model: "gpt-4o", Status: StatusOK,
		InputTokens: 999, OutputTokens: 999, CostMicroCents: 99999, Latency: 900 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("RecordTrace B: %v", err)
	}

	// Cross-tenant read must return ErrNotFound.
	if _, err := svc.GetTrace(ctxB, trA.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant GetTrace = %v, want ErrNotFound", err)
	}

	// Tool call audit.
	if _, err := svc.RecordToolCall(ctxA, ToolCallLog{
		TraceID: trA.ID, AgentID: "agt-1", Connector: "crm", ToolName: "get_lead",
		Status: StatusOK, Duration: 30 * time.Millisecond, RequestRedacted: `{"id":"1"}`,
	}); err != nil {
		t.Fatalf("RecordToolCall: %v", err)
	}
	tcA, err := svc.ListToolCalls(ctxA, ToolCallFilter{AgentID: "agt-1"})
	if err != nil || len(tcA) != 1 || tcA[0].ToolName != "get_lead" {
		t.Fatalf("ListToolCalls A = %+v err=%v", tcA, err)
	}
	tcB, err := svc.ListToolCalls(ctxB, ToolCallFilter{})
	if err != nil || len(tcB) != 0 {
		t.Fatalf("ListToolCalls B = %+v err=%v, want empty", tcB, err)
	}

	// Summary for tenant A only.
	sum, err := svc.GetUsageSummary(ctxA, SummaryFilter{})
	if err != nil {
		t.Fatalf("GetUsageSummary: %v", err)
	}
	if sum.TotalCalls != 2 || sum.ErrorCalls != 1 || sum.ErrorRateBps != 5000 {
		t.Fatalf("unexpected summary counts: %+v", sum)
	}
	if sum.TotalCostMicroCents != 1500 {
		t.Fatalf("total cost = %d, want 1500", sum.TotalCostMicroCents)
	}
	if sum.AvgLatency != 300*time.Millisecond || sum.P95Latency != 500*time.Millisecond {
		t.Fatalf("unexpected latencies: avg=%v p95=%v", sum.AvgLatency, sum.P95Latency)
	}
	if len(sum.ByModel) != 2 || len(sum.ByAgent) != 2 || len(sum.ByActor) != 1 {
		t.Fatalf("unexpected breakdowns: %+v", sum)
	}
}

func TestMigrationsFS(t *testing.T) {
	mfs := Migrations()
	data, err := fs.ReadFile(mfs, "0001_create_traces_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile migration: %v", err)
	}
	sqlText := string(data)
	for _, want := range []string{"ai_traces", "ai_tool_call_logs", "tenant_id"} {
		if !strings.Contains(sqlText, want) {
			t.Fatalf("migration missing %q", want)
		}
	}
}

// --- In-memory stub SQL driver (zero CGO, zero external deps) ---

type stubDriver struct {
	mu      sync.Mutex
	queries []string
}

func (d *stubDriver) Open(_ string) (driver.Conn, error) {
	return &stubConn{drv: d}, nil
}

type stubConn struct{ drv *stubDriver }

func (c *stubConn) Prepare(query string) (driver.Stmt, error) { return &stubStmt{drv: c.drv, q: query}, nil }
func (c *stubConn) Close() error                              { return nil }
func (c *stubConn) Begin() (driver.Tx, error)                 { return nil, errors.New("not supported") }

type stubStmt struct {
	drv *stubDriver
	q   string
}

func (s *stubStmt) Close() error  { return nil }
func (s *stubStmt) NumInput() int { return -1 }
func (s *stubStmt) Exec(_ []driver.Value) (driver.Result, error) {
	s.drv.mu.Lock()
	s.drv.queries = append(s.drv.queries, s.q)
	s.drv.mu.Unlock()
	return driver.RowsAffected(1), nil
}
func (s *stubStmt) Query(_ []driver.Value) (driver.Rows, error) {
	s.drv.mu.Lock()
	s.drv.queries = append(s.drv.queries, s.q)
	s.drv.mu.Unlock()
	return &emptyRows{}, nil
}

type emptyRows struct{}

func (r *emptyRows) Columns() []string            { return []string{} }
func (r *emptyRows) Close() error                 { return nil }
func (r *emptyRows) Next(_ []driver.Value) error  { return io.EOF }

func TestSQLStorePlaceholders(t *testing.T) {
	drv := &stubDriver{}
	sql.Register("traces_stub", drv)
	db, err := sql.Open("traces_stub", "")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	// Nil DB check.
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("NewSQLStore(nil) = %v, want ErrNilDB", err)
	}

	// Default '?' placeholders.
	sQ, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	rec := TraceRecord{ID: "t1", TenantID: "ten-1", Provider: "openai", Model: "gpt-4o", Status: StatusOK, CreatedAt: time.Now().UTC()}
	if err := sQ.SaveTrace(context.Background(), rec); err != nil {
		t.Fatalf("SaveTrace '?': %v", err)
	}
	if _, err := sQ.ListTraces(context.Background(), "ten-1", TraceFilter{AgentID: "agt-1"}); err != nil {
		t.Fatalf("ListTraces '?': %v", err)
	}

	// Postgres '$1' placeholders.
	sPG, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore PG: %v", err)
	}
	if err := sPG.SaveTrace(context.Background(), rec); err != nil {
		t.Fatalf("SaveTrace '$1': %v", err)
	}
	if _, err := sPG.ListTraces(context.Background(), "ten-1", TraceFilter{AgentID: "agt-1"}); err != nil {
		t.Fatalf("ListTraces '$1': %v", err)
	}

	drv.mu.Lock()
	qs := append([]string(nil), drv.queries...)
	drv.mu.Unlock()
	if len(qs) != 4 {
		t.Fatalf("expected 4 queries, got %d", len(qs))
	}
	if !strings.Contains(qs[0], "?") || !strings.Contains(qs[1], "?") {
		t.Fatalf("expected '?' placeholders, got: %q | %q", qs[0], qs[1])
	}
	if !strings.Contains(qs[2], "$1") || !strings.Contains(qs[3], "$1") {
		t.Fatalf("expected '$1' placeholders, got: %q | %q", qs[2], qs[3])
	}
}

func TestConcurrencyRace(t *testing.T) {
	store := NewMemoryStore()
	svc := NewService(store)
	pt := DefaultPricingTable()

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ctx := tenantCtx("ten-race", "usr-1")
			cost := pt.EstimateCost("openai", "gpt-4o-mini", int64(100+i), int64(50+i), 0)
			_, _ = svc.RecordTrace(ctx, TraceRecord{
				Provider: "openai", Model: "gpt-4o-mini", Status: StatusOK,
				InputTokens: int64(100 + i), OutputTokens: int64(50 + i),
				CostMicroCents: cost, Latency: time.Millisecond,
			})
			_, _ = svc.GetUsageSummary(ctx, SummaryFilter{})
		}(i)
	}
	wg.Wait()
}
