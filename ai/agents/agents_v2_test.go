package agents_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// --- Fake StreamProvider para testes offline ---

type fakeStreamProvider struct {
	name   string
	mu     sync.Mutex
	steps  [][]ai.StreamChunk
	calls  int
	reqs   []ai.ChatRequest
}

func (p *fakeStreamProvider) Name() string { return p.name }

func (p *fakeStreamProvider) Chat(_ context.Context, _ ai.ChatRequest) (ai.ChatResponse, error) {
	return ai.ChatResponse{}, errors.New("unexpected Chat call on StreamProvider")
}

func (p *fakeStreamProvider) Stream(_ context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.reqs = append(p.reqs, req.Clone())
	idx := p.calls
	p.calls++

	ch := make(chan ai.StreamChunk, 8)
	if idx < len(p.steps) {
		for _, chunk := range p.steps[idx] {
			ch <- chunk
		}
	}
	close(ch)
	return ch, nil
}

// --- Fake Provider simples para testes offline ---

type fakeChatProvider struct {
	name      string
	mu        sync.Mutex
	responses []ai.ChatResponse
	errs      []error
	calls     int
	reqs      []ai.ChatRequest
}

func (p *fakeChatProvider) Name() string { return p.name }

func (p *fakeChatProvider) Chat(_ context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.reqs = append(p.reqs, req.Clone())
	idx := p.calls
	p.calls++
	if idx < len(p.errs) && p.errs[idx] != nil {
		return ai.ChatResponse{}, p.errs[idx]
	}
	if idx < len(p.responses) {
		return p.responses[idx].Clone(), nil
	}
	return ai.ChatResponse{
		Model:   req.Model,
		Message: ai.AssistantMessage("ok"),
	}, nil
}

// --- Driver database/sql/driver em memoria para SQLSessionStore ---

type memSQLRow struct {
	id            string
	tenantID      string
	sessionID     string
	seq           int64
	role          string
	content       string
	partsJSON     string
	toolCallID    string
	toolCallsJSON string
	createdAt     string
}

type memSQLDB struct {
	mu           sync.Mutex
	sessions     map[string]string // tenant|session -> updated_at
	messages     []memSQLRow
	lastQueries  []string
}

func newMemSQLDB() *memSQLDB {
	return &memSQLDB{
		sessions: make(map[string]string),
	}
}

type memSQLDriver struct {
	mu  sync.Mutex
	dbs map[string]*memSQLDB
}

var (
	memDriverOnce sync.Once
	memDriverInst = &memSQLDriver{dbs: make(map[string]*memSQLDB)}
)

func openMemSQLDB(t *testing.T, name string) (*sql.DB, *memSQLDB) {
	t.Helper()
	memDriverOnce.Do(func() {
		sql.Register("agents_mem_sql", memDriverInst)
	})
	memDB := newMemSQLDB()
	memDriverInst.mu.Lock()
	memDriverInst.dbs[name] = memDB
	memDriverInst.mu.Unlock()

	db, err := sql.Open("agents_mem_sql", name)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, memDB
}

func (d *memSQLDriver) Open(name string) (driver.Conn, error) {
	d.mu.Lock()
	memDB := d.dbs[name]
	d.mu.Unlock()
	if memDB == nil {
		return nil, fmt.Errorf("unknown mem db %q", name)
	}
	return &memSQLConn{db: memDB}, nil
}

type memSQLConn struct {
	db *memSQLDB
}

func (c *memSQLConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *memSQLConn) Close() error                        { return nil }
func (c *memSQLConn) Begin() (driver.Tx, error)           { return nil, errors.New("not implemented") }

func (c *memSQLConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.db.mu.Lock()
	defer c.db.mu.Unlock()
	c.db.lastQueries = append(c.db.lastQueries, query)

	switch {
	case strings.HasPrefix(query, "UPDATE agent_sessions"):
		updatedAt := args[0].Value.(string)
		tenantID := args[1].Value.(string)
		sessionID := args[2].Value.(string)
		key := tenantID + "|" + sessionID
		if _, ok := c.db.sessions[key]; !ok {
			return driver.RowsAffected(0), nil
		}
		c.db.sessions[key] = updatedAt
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(query, "INSERT INTO agent_sessions"):
		tenantID := args[0].Value.(string)
		sessionID := args[1].Value.(string)
		updatedAt := args[4].Value.(string)
		c.db.sessions[tenantID+"|"+sessionID] = updatedAt
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(query, "INSERT INTO agent_messages"):
		c.db.messages = append(c.db.messages, memSQLRow{
			id:            args[0].Value.(string),
			tenantID:      args[1].Value.(string),
			sessionID:     args[2].Value.(string),
			seq:           args[3].Value.(int64),
			role:          args[4].Value.(string),
			content:       args[5].Value.(string),
			partsJSON:     args[6].Value.(string),
			toolCallID:    args[7].Value.(string),
			toolCallsJSON: args[8].Value.(string),
			createdAt:     args[9].Value.(string),
		})
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(query, "DELETE FROM agent_messages"):
		tenantID := args[0].Value.(string)
		sessionID := args[1].Value.(string)
		kept := c.db.messages[:0]
		var deleted int64
		for _, m := range c.db.messages {
			if m.tenantID == tenantID && m.sessionID == sessionID {
				deleted++
				continue
			}
			kept = append(kept, m)
		}
		c.db.messages = kept
		return driver.RowsAffected(deleted), nil

	case strings.HasPrefix(query, "DELETE FROM agent_sessions"):
		tenantID := args[0].Value.(string)
		sessionID := args[1].Value.(string)
		delete(c.db.sessions, tenantID+"|"+sessionID)
		return driver.RowsAffected(1), nil
	}

	return driver.RowsAffected(0), fmt.Errorf("unsupported exec query: %s", query)
}

func (c *memSQLConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.db.mu.Lock()
	defer c.db.mu.Unlock()
	c.db.lastQueries = append(c.db.lastQueries, query)

	switch {
	case strings.HasPrefix(query, "SELECT COALESCE(MAX(seq), 0)"):
		tenantID := args[0].Value.(string)
		sessionID := args[1].Value.(string)
		var maxSeq int64
		for _, m := range c.db.messages {
			if m.tenantID == tenantID && m.sessionID == sessionID && m.seq > maxSeq {
				maxSeq = m.seq
			}
		}
		return &memSQLRows{
			cols: []string{"max_seq"},
			data: [][]driver.Value{{maxSeq}},
		}, nil

	case strings.HasPrefix(query, "SELECT role, content, parts_json, tool_call_id, tool_calls_json"):
		tenantID := args[0].Value.(string)
		sessionID := args[1].Value.(string)
		var data [][]driver.Value
		for _, m := range c.db.messages {
			if m.tenantID == tenantID && m.sessionID == sessionID {
				data = append(data, []driver.Value{
					m.role, m.content, m.partsJSON, m.toolCallID, m.toolCallsJSON,
				})
			}
		}
		return &memSQLRows{
			cols: []string{"role", "content", "parts_json", "tool_call_id", "tool_calls_json"},
			data: data,
		}, nil
	}

	return nil, fmt.Errorf("unsupported query: %s", query)
}

type memSQLRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *memSQLRows) Columns() []string { return r.cols }
func (r *memSQLRows) Close() error      { return nil }
func (r *memSQLRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

// =============================================================================
// PILAR 1: Streaming em Tempo Real + runtime/events.Bus
// =============================================================================

func TestRunStream_StreamProviderAndEventBus(t *testing.T) {
	bus := events.NewBus()
	defer bus.Close()

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	sub, err := bus.Subscribe(ctx, "agent.stream.*")
	if err != nil {
		t.Fatalf("bus.Subscribe: %v", err)
	}
	defer sub.Close()

	sp := &fakeStreamProvider{
		name: "stream-mock",
		steps: [][]ai.StreamChunk{
			{
				{
					ToolCalls: []ai.ToolCall{
						{ID: "tc_1", Name: "lookup", Arguments: json.RawMessage(`{"id":"42"}`)},
					},
					Usage: &ai.Usage{InputTokens: 10, OutputTokens: 5, TotalTokens: 15, CostMicroCents: 30},
				},
			},
			{
				{Delta: "Pedido "},
				{Delta: "#42 enviado!", Usage: &ai.Usage{InputTokens: 20, OutputTokens: 8, TotalTokens: 28, CostMicroCents: 50}},
			},
		},
	}

	runner := agents.NewRunner(sp, agents.WithEventBus(bus))
	if err := runner.RegisterTool(ai.ToolDefinition{Name: "lookup"}, func(_ context.Context, _ json.RawMessage) (any, error) {
		return map[string]string{"status": "shipped"}, nil
	}); err != nil {
		t.Fatalf("RegisterTool: %v", err)
	}

	if err := runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:           "support",
		Name:         "Support",
		AllowedTools: []string{"lookup"},
		Active:       true,
	}); err != nil {
		t.Fatalf("RegisterAgent: %v", err)
	}

	ch, err := runner.RunStream(ctx, agents.RunRequest{
		AgentID:   "support",
		SessionID: "s-stream",
		Input:     "Onde esta o pedido 42?",
	})
	if err != nil {
		t.Fatalf("RunStream: %v", err)
	}

	var kinds []agents.StreamEventKind
	var deltas strings.Builder
	var doneRes *agents.RunResult
	for ev := range ch {
		kinds = append(kinds, ev.Kind)
		if ev.Kind == agents.StreamDelta {
			deltas.WriteString(ev.Delta)
		}
		if ev.Kind == agents.StreamDone {
			doneRes = ev.RunResult
		}
	}

	if deltas.String() != "Pedido #42 enviado!" {
		t.Fatalf("deltas = %q, want %q", deltas.String(), "Pedido #42 enviado!")
	}
	if doneRes == nil || doneRes.Content != "Pedido #42 enviado!" || doneRes.Steps != 2 {
		t.Fatalf("unexpected doneRes: %+v", doneRes)
	}
	if doneRes.TotalUsage.TotalTokens != 43 || doneRes.TotalUsage.CostMicroCents != 80 {
		t.Fatalf("unexpected usage: %+v", doneRes.TotalUsage)
	}

	// Verifica sequencia minima de eventos no canal
	wantKinds := []agents.StreamEventKind{
		agents.StreamThinking,
		agents.StreamToolCall,
		agents.StreamToolResult,
		agents.StreamThinking,
		agents.StreamDelta,
		agents.StreamDelta,
		agents.StreamDone,
	}
	if len(kinds) != len(wantKinds) {
		t.Fatalf("got kinds %v, want %v", kinds, wantKinds)
	}
	for i := range wantKinds {
		if kinds[i] != wantKinds[i] {
			t.Fatalf("kind[%d] = %s, want %s", i, kinds[i], wantKinds[i])
		}
	}

	// Verifica eventos publicados no runtime/events.Bus
	var busTopics []string
	for len(busTopics) < len(wantKinds) {
		ev := <-sub.Events()
		busTopics = append(busTopics, ev.Topic)
	}
	if busTopics[0] != "agent.stream.thinking" || busTopics[len(busTopics)-1] != "agent.stream.done" {
		t.Fatalf("unexpected bus topics: %v", busTopics)
	}
}

func TestRunStream_FallbackChatProvider(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	fp := &fakeChatProvider{
		name: "chat-only",
		responses: []ai.ChatResponse{
			{
				Model:   "m1",
				Message: ai.AssistantMessage("Resposta via fallback"),
				Usage:   ai.Usage{TotalTokens: 12},
			},
		},
	}

	runner := agents.NewRunner(fp)
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{ID: "a1", Active: true})

	ch, err := runner.RunStream(ctx, agents.RunRequest{AgentID: "a1", Input: "oi"})
	if err != nil {
		t.Fatalf("RunStream: %v", err)
	}

	var gotDelta string
	var gotDone bool
	for ev := range ch {
		if ev.Kind == agents.StreamDelta {
			gotDelta += ev.Delta
		}
		if ev.Kind == agents.StreamDone {
			gotDone = true
		}
	}
	if gotDelta != "Resposta via fallback" || !gotDone {
		t.Fatalf("fallback failed: delta=%q done=%v", gotDelta, gotDone)
	}
}

// =============================================================================
// PILAR 2: Persistencia SQL + Migrations() fs.FS
// =============================================================================

func TestMigrationsFS(t *testing.T) {
	fsys := agents.Migrations()
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatalf("fs.ReadDir: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least one migration file")
	}

	data, err := fs.ReadFile(fsys, "0001_create_agents_tables.sql")
	if err != nil {
		t.Fatalf("fs.ReadFile: %v", err)
	}
	sqlText := string(data)
	for _, want := range []string{"agent_definitions", "agent_sessions", "agent_messages", "tenant_id"} {
		if !strings.Contains(sqlText, want) {
			t.Fatalf("migration missing %q", want)
		}
	}
}

func TestSQLSessionStore_IsolationAndPostgresPlaceholders(t *testing.T) {
	db, memDB := openMemSQLDB(t, "sql_store_test")
	store := agents.NewSQLSessionStore(db, agents.WithPostgresPlaceholders())

	ctx := context.Background()
	err := store.Append(ctx, "tenant-a", "sess-1",
		ai.UserMessage("Ola A"),
		ai.AssistantMessage("Oi A!"),
	)
	if err != nil {
		t.Fatalf("Append tenant-a: %v", err)
	}

	err = store.Append(ctx, "tenant-b", "sess-1",
		ai.UserMessage("Ola B"),
	)
	if err != nil {
		t.Fatalf("Append tenant-b: %v", err)
	}

	histA, err := store.History(ctx, "tenant-a", "sess-1")
	if err != nil {
		t.Fatalf("History tenant-a: %v", err)
	}
	if len(histA) != 2 || histA[0].Content != "Ola A" || histA[1].Content != "Oi A!" {
		t.Fatalf("unexpected histA: %+v", histA)
	}

	histB, err := store.History(ctx, "tenant-b", "sess-1")
	if err != nil {
		t.Fatalf("History tenant-b: %v", err)
	}
	if len(histB) != 1 || histB[0].Content != "Ola B" {
		t.Fatalf("unexpected histB: %+v", histB)
	}

	// Confirma placeholders Postgres ($1, $2)
	memDB.mu.Lock()
	hasDollar := false
	for _, q := range memDB.lastQueries {
		if strings.Contains(q, "$1") {
			hasDollar = true
			break
		}
	}
	memDB.mu.Unlock()
	if !hasDollar {
		t.Fatal("expected $1 placeholders when WithPostgresPlaceholders is enabled")
	}

	// Clear em tenant-a nao pode afetar tenant-b
	if err := store.Clear(ctx, "tenant-a", "sess-1"); err != nil {
		t.Fatalf("Clear tenant-a: %v", err)
	}
	histA2, _ := store.History(ctx, "tenant-a", "sess-1")
	histB2, _ := store.History(ctx, "tenant-b", "sess-1")
	if len(histA2) != 0 || len(histB2) != 1 {
		t.Fatalf("isolation broken after Clear: len(A)=%d len(B)=%d", len(histA2), len(histB2))
	}
}

// =============================================================================
// PILAR 3: Compactacao Automatica de Janela de Contexto
// =============================================================================

func TestContextCompaction_SummarizesOldMessages(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	store := agents.NewMemorySessionStore(50)

	// Popula 6 mensagens antigas na sessao
	_ = store.Append(ctx, "acme", "sess-compact",
		ai.UserMessage("Mensagem antiga 1 com bastante texto para estourar o limite de tokens."),
		ai.AssistantMessage("Resposta antiga 1 com detalhes tecnicos extensos."),
		ai.UserMessage("Mensagem antiga 2 com mais contexto historico."),
		ai.AssistantMessage("Resposta antiga 2 confirmando decisao anterior."),
		ai.UserMessage("Mensagem recente 3."),
		ai.AssistantMessage("Resposta recente 3."),
	)

	compactedCalls := 0
	compactor := agents.NewSummaryFuncCompactor(func(_ context.Context, msgs []ai.Message) (string, error) {
		compactedCalls++
		return fmt.Sprintf("Compactadas %d mensagens antigas.", len(msgs)), nil
	})

	fp := &fakeChatProvider{
		name: "mock",
		responses: []ai.ChatResponse{
			{Message: ai.AssistantMessage("Continuando com contexto compactado!")},
		},
	}

	runner := agents.NewRunner(
		fp,
		agents.WithSessionStore(store),
		agents.WithContextCompaction(20, 2, compactor),
	)
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{ID: "a1", Active: true})

	res, err := runner.Run(ctx, agents.RunRequest{
		AgentID:   "a1",
		SessionID: "sess-compact",
		Input:     "Nova pergunta",
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Content != "Continuando com contexto compactado!" {
		t.Fatalf("unexpected content: %q", res.Content)
	}
	if compactedCalls != 1 {
		t.Fatalf("compactedCalls = %d, want 1", compactedCalls)
	}

	// Mensagens enviadas ao modelo: 1 resumo + 2 recentes + 1 nova pergunta = 4
	if len(fp.reqs) != 1 || len(fp.reqs[0].Messages) != 4 {
		t.Fatalf("expected 4 messages sent to model, got %d", len(fp.reqs[0].Messages))
	}
	if !strings.Contains(fp.reqs[0].Messages[0].Content, "Compactadas 4 mensagens antigas.") {
		t.Fatalf("unexpected summary message: %q", fp.reqs[0].Messages[0].Content)
	}
}

// =============================================================================
// PILAR 4: Budget Guard por Execucao e por Tenant
// =============================================================================

func TestBudgetGuard_LimitsAndExternalChecker(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	// 1) Estouro de MaxCostMicroCents
	fpCost := &fakeChatProvider{
		name: "mock",
		responses: []ai.ChatResponse{
			{
				Message: ai.AssistantMessage("caro"),
				Usage:   ai.Usage{TotalTokens: 100, CostMicroCents: 500},
			},
		},
	}
	runner := agents.NewRunner(fpCost)
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:                "budget-agent",
		MaxCostMicroCents: 200,
		Active:            true,
	})

	_, err := runner.Run(ctx, agents.RunRequest{AgentID: "budget-agent", Input: "teste"})
	if !errors.Is(err, agents.ErrBudgetExceeded) {
		t.Fatalf("expected ErrBudgetExceeded, got %v", err)
	}

	// 2) Bloqueio preventivo pelo BudgetChecker externo (step 0)
	var checkedSteps []int
	errNoCredits := errors.New("insufficient tenant credits")
	runnerExt := agents.NewRunner(
		&fakeChatProvider{name: "mock"},
		agents.WithBudgetChecker(func(_ context.Context, req agents.BudgetCheckRequest) error {
			checkedSteps = append(checkedSteps, req.Step)
			return errNoCredits
		}),
	)
	_ = runnerExt.RegisterAgent(ctx, agents.AgentDefinition{ID: "a1", Active: true})

	_, err = runnerExt.Run(ctx, agents.RunRequest{AgentID: "a1", Input: "teste"})
	if !errors.Is(err, errNoCredits) {
		t.Fatalf("expected errNoCredits, got %v", err)
	}
	if len(checkedSteps) != 1 || checkedSteps[0] != 0 {
		t.Fatalf("expected pre-check at step 0, got %v", checkedSteps)
	}
}

// =============================================================================
// PILAR 5: Pre-processamento Multimodal na Entrada
// =============================================================================

func TestMultimodalAttachments_Processor(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	fp := &fakeChatProvider{
		name: "vision-mock",
		responses: []ai.ChatResponse{
			{Message: ai.AssistantMessage("Analisei audio, PDF e imagem.")},
		},
	}

	processor := agents.AttachmentProcessorFunc(func(_ context.Context, att agents.InputAttachment) ([]ai.Part, error) {
		switch att.Kind {
		case agents.AttachmentAudio:
			return []ai.Part{ai.TextPart("[transcricao]: preciso de suporte")}, nil
		case agents.AttachmentPDF:
			return []ai.Part{ai.TextPart("[pdf]: fatura #99")}, nil
		case agents.AttachmentImage:
			return []ai.Part{ai.ImageURLPart(att.URL)}, nil
		default:
			return nil, nil
		}
	})

	runner := agents.NewRunner(fp, agents.WithAttachmentProcessor(processor))
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{ID: "multi", Active: true})

	res, err := runner.Run(ctx, agents.RunRequest{
		AgentID: "multi",
		Input:   "Veja os anexos:",
		Attachments: []agents.InputAttachment{
			{Kind: agents.AttachmentAudio, Name: "voz.ogg", MIMEType: "audio/ogg", Data: []byte("fake-ogg")},
			{Kind: agents.AttachmentPDF, Name: "fatura.pdf", MIMEType: "application/pdf", Data: []byte("fake-pdf")},
			{Kind: agents.AttachmentImage, Name: "print.png", MIMEType: "image/png", URL: "https://cdn.example.com/print.png"},
		},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Content != "Analisei audio, PDF e imagem." {
		t.Fatalf("unexpected content: %q", res.Content)
	}

	userMsg := fp.reqs[0].Messages[0]
	if len(userMsg.Parts) != 4 {
		t.Fatalf("expected 4 parts (text + 3 attachments), got %d", len(userMsg.Parts))
	}
	if userMsg.Parts[1].Text != "[transcricao]: preciso de suporte" {
		t.Fatalf("unexpected audio part: %+v", userMsg.Parts[1])
	}
	if userMsg.Parts[2].Text != "[pdf]: fatura #99" {
		t.Fatalf("unexpected pdf part: %+v", userMsg.Parts[2])
	}
	if userMsg.Parts[3].Type != ai.PartImageURL || userMsg.Parts[3].URL != "https://cdn.example.com/print.png" {
		t.Fatalf("unexpected image part: %+v", userMsg.Parts[3])
	}
}

// =============================================================================
// PILAR 6: Lifecycle Hooks (RunHooks)
// =============================================================================

func TestRunHooks_Lifecycle(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	fp := &fakeChatProvider{
		name: "hooks-mock",
		responses: []ai.ChatResponse{
			{
				Message: ai.Message{
					Role: ai.RoleAssistant,
					ToolCalls: []ai.ToolCall{
						{ID: "t1", Name: "safe_tool", Arguments: json.RawMessage(`{}`)},
						{ID: "t2", Name: "blocked_tool", Arguments: json.RawMessage(`{}`)},
					},
				},
			},
			{
				Message: ai.AssistantMessage("Concluido com hooks."),
			},
		},
	}

	var eventsLog []string
	runner := agents.NewRunner(fp, agents.WithRunHooks(agents.RunHooks{
		BeforeModel: func(_ context.Context, _ *ai.ChatRequest) error {
			eventsLog = append(eventsLog, "before_model")
			return nil
		},
		AfterModel: func(_ context.Context, _ *ai.ChatResponse) error {
			eventsLog = append(eventsLog, "after_model")
			return nil
		},
		BeforeTool: func(_ context.Context, tc *ai.ToolCall) error {
			eventsLog = append(eventsLog, "before_tool:"+tc.Name)
			if tc.Name == "blocked_tool" {
				return errors.New("blocked by guardrail")
			}
			return nil
		},
		AfterTool: func(_ context.Context, tc ai.ToolCall, _ string, err error) {
			if err != nil {
				eventsLog = append(eventsLog, "after_tool_err:"+tc.Name)
				return
			}
			eventsLog = append(eventsLog, "after_tool:"+tc.Name)
		},
	}))

	_ = runner.RegisterTool(ai.ToolDefinition{Name: "safe_tool"}, func(_ context.Context, _ json.RawMessage) (any, error) {
		return "ok", nil
	})
	_ = runner.RegisterTool(ai.ToolDefinition{Name: "blocked_tool"}, func(_ context.Context, _ json.RawMessage) (any, error) {
		t.Error("blocked_tool should not have been executed")
		return "never", nil
	})
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:           "hooked",
		AllowedTools: []string{"safe_tool", "blocked_tool"},
		Active:       true,
	})

	res, err := runner.Run(ctx, agents.RunRequest{AgentID: "hooked", Input: "go"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Content != "Concluido com hooks." {
		t.Fatalf("unexpected content: %q", res.Content)
	}

	want := []string{
		"before_model",
		"after_model",
		"before_tool:safe_tool",
		"after_tool:safe_tool",
		"before_tool:blocked_tool",
		"after_tool_err:blocked_tool",
		"before_model",
		"after_model",
	}
	if strings.Join(eventsLog, ",") != strings.Join(want, ",") {
		t.Fatalf("hooks log = %v, want %v", eventsLog, want)
	}
}
