package knowledge

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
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

	"github.com/promovaweb/go-sdk/ai/filesearch/gemini"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func TestCreateBaseUploadDedupAndVersioning(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-acme")
	ctx = identity.WithActor(ctx, identity.Actor{ID: "user-1", Type: identity.TypeUser})

	bus := events.NewBus()
	defer bus.Close()

	svc := NewService(NewMemoryStore(), NewMemoryBackend(), WithEventBus(bus))

	base, err := svc.CreateBase(ctx, CreateBaseInput{
		Name:        "Manual de Suporte",
		Description: "Base principal de atendimento",
		Visibility:  VisibilityInternal,
	})
	if err != nil {
		t.Fatalf("CreateBase: %v", err)
	}
	if base.ID == "" || base.ExternalStoreID == "" || !base.Active {
		t.Fatalf("unexpected base: %+v", base)
	}

	doc1, err := svc.UploadDocument(ctx, UploadDocumentInput{
		BaseID:   base.ID,
		Title:    "Política de Reembolso",
		Filename: "reembolso.txt",
		MIMEType: "text/plain",
		Content:  bytes.NewReader([]byte("O reembolso pode ser solicitado em até 30 dias após a compra.")),
		Tags:     []string{"financeiro", "suporte"},
	})
	if err != nil {
		t.Fatalf("UploadDocument 1: %v", err)
	}
	if doc1.Version != 1 || doc1.Status != StatusIndexed || doc1.UploadedBy != "user-1" {
		t.Fatalf("unexpected doc1: %+v", doc1)
	}

	// Mesmo conteúdo (SHA-256 idêntico) -> deduplicado, retorna o mesmo doc sem incrementar contagem.
	docDup, err := svc.UploadDocument(ctx, UploadDocumentInput{
		BaseID:   base.ID,
		Filename: "reembolso.txt",
		Data:     []byte("O reembolso pode ser solicitado em até 30 dias após a compra."),
	})
	if err != nil {
		t.Fatalf("UploadDocument dup: %v", err)
	}
	if docDup.ID != doc1.ID || docDup.Version != 1 {
		t.Fatalf("expected deduplicated doc %s v1, got %s v%d", doc1.ID, docDup.ID, docDup.Version)
	}

	// Mesmo filename com conteúdo alterado -> incrementa Version para 2.
	doc2, err := svc.UploadDocument(ctx, UploadDocumentInput{
		BaseID:   base.ID,
		Title:    "Política de Reembolso v2",
		Filename: "reembolso.txt",
		Data:     []byte("O reembolso pode ser solicitado em até 60 dias após a compra."),
	})
	if err != nil {
		t.Fatalf("UploadDocument v2: %v", err)
	}
	if doc2.Version != 2 || doc2.ID == doc1.ID {
		t.Fatalf("expected version 2 with new ID, got %+v", doc2)
	}

	gotBase, err := svc.GetBase(ctx, base.ID)
	if err != nil {
		t.Fatalf("GetBase: %v", err)
	}
	if gotBase.DocumentCount != 2 {
		t.Fatalf("expected DocumentCount=2, got %d", gotBase.DocumentCount)
	}

	docs, err := svc.ListDocuments(ctx, base.ID, DocumentFilter{Tag: "financeiro"})
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if len(docs) != 1 || docs[0].ID != doc1.ID {
		t.Fatalf("expected 1 doc with tag financeiro, got %+v", docs)
	}

	if err := svc.DeleteDocument(ctx, base.ID, doc1.ID); err != nil {
		t.Fatalf("DeleteDocument: %v", err)
	}
	gotBase, _ = svc.GetBase(ctx, base.ID)
	if gotBase.DocumentCount != 1 {
		t.Fatalf("expected DocumentCount=1 after delete, got %d", gotBase.DocumentCount)
	}
}

func TestAccessControlVisibilityRolesAndChecker(t *testing.T) {
	baseCtx := tenant.MustWithTenant(context.Background(), "tenant-sec")
	svc := NewService(NewMemoryStore(), NewMemoryBackend())

	pubBase, err := svc.CreateBase(baseCtx, CreateBaseInput{
		Name:       "FAQ Público",
		Visibility: VisibilityPublic,
	})
	if err != nil {
		t.Fatalf("CreateBase public: %v", err)
	}
	intBase, err := svc.CreateBase(baseCtx, CreateBaseInput{
		Name:       "Docs Internos",
		Visibility: VisibilityInternal,
	})
	if err != nil {
		t.Fatalf("CreateBase internal: %v", err)
	}
	roleBase, err := svc.CreateBase(baseCtx, CreateBaseInput{
		Name:         "Compliance Restrito",
		Visibility:   VisibilityRestricted,
		AllowedRoles: []string{"admin", "compliance"},
	})
	if err != nil {
		t.Fatalf("CreateBase restricted: %v", err)
	}

	for _, b := range []KnowledgeBase{pubBase, intBase, roleBase} {
		if _, err := svc.UploadDocument(baseCtx, UploadDocumentInput{
			BaseID:   b.ID,
			Filename: "doc.txt",
			Data:     []byte("segredo operacional de " + b.Name),
		}); err != nil {
			t.Fatalf("UploadDocument %s: %v", b.Name, err)
		}
	}

	// Anônimo pode consultar public, mas não internal nem restricted.
	if _, err := svc.Query(baseCtx, QueryRequest{BaseIDs: []string{pubBase.ID}, Question: "segredo"}); err != nil {
		t.Fatalf("anonymous should access public base: %v", err)
	}
	if _, err := svc.Query(baseCtx, QueryRequest{BaseIDs: []string{intBase.ID}, Question: "segredo"}); !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("expected ErrAccessDenied for anonymous on internal, got %v", err)
	}
	if _, err := svc.Query(baseCtx, QueryRequest{BaseIDs: []string{roleBase.ID}, Question: "segredo"}); !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("expected ErrAccessDenied for anonymous on restricted, got %v", err)
	}

	// Usuário autenticado sem role "admin" acessa internal, mas é negado em restricted.
	userCtx := identity.WithActor(baseCtx, identity.Actor{ID: "u-1", Type: identity.TypeUser, Roles: []string{"viewer"}})
	if _, err := svc.Query(userCtx, QueryRequest{BaseIDs: []string{intBase.ID}, Question: "segredo"}); err != nil {
		t.Fatalf("authenticated user should access internal: %v", err)
	}
	if _, err := svc.Query(userCtx, QueryRequest{BaseIDs: []string{roleBase.ID}, Question: "segredo"}); !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("expected ErrAccessDenied for viewer on restricted, got %v", err)
	}

	// Usuário com role "compliance" acessa restricted.
	compCtx := identity.WithActor(baseCtx, identity.Actor{ID: "u-2", Type: identity.TypeUser, Roles: []string{"compliance"}})
	if _, err := svc.Query(compCtx, QueryRequest{BaseIDs: []string{roleBase.ID}, Question: "segredo"}); err != nil {
		t.Fatalf("compliance role should access restricted: %v", err)
	}

	// AccessChecker customizado negando acesso explicitamente.
	svcDenied := NewService(NewMemoryStore(), NewMemoryBackend(), WithAccessChecker(func(ctx context.Context, actor identity.Actor, base KnowledgeBase) error {
		return errors.New("blocked by policy")
	}))
	b, _ := svcDenied.CreateBase(baseCtx, CreateBaseInput{Name: "Pub", Visibility: VisibilityPublic})
	if _, err := svcDenied.Query(compCtx, QueryRequest{BaseIDs: []string{b.ID}, Question: "oi"}); !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("expected ErrAccessDenied from custom AccessChecker, got %v", err)
	}
}

func TestQueryCitationsLogsUsageRecorderAndRateQuery(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-rag")
	ctx = identity.WithActor(ctx, identity.Actor{ID: "actor-7", Type: identity.TypeAgent})

	var recorded []QueryLog
	svc := NewService(
		NewMemoryStore(),
		NewMemoryBackend(),
		WithUsageRecorder(func(ctx context.Context, log QueryLog) error {
			recorded = append(recorded, log)
			return nil
		}),
	)

	base, err := svc.CreateBase(ctx, CreateBaseInput{Name: "Docs API", Visibility: VisibilityInternal})
	if err != nil {
		t.Fatalf("CreateBase: %v", err)
	}
	_, err = svc.UploadDocument(ctx, UploadDocumentInput{
		BaseID:   base.ID,
		Title:    "Autenticação OAuth2",
		Filename: "oauth2.md",
		Data:     []byte("Para autenticar na API utilize Bearer token obtido via OAuth2 client credentials."),
	})
	if err != nil {
		t.Fatalf("UploadDocument: %v", err)
	}

	res, err := svc.Query(ctx, QueryRequest{
		BaseIDs:  []string{base.ID},
		Question: "Como autenticar com OAuth2?",
		AgentID:  "support-bot",
		TopK:     3,
	})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if res.QueryLogID == "" || len(res.Citations) == 0 || res.TokensUsed <= 0 {
		t.Fatalf("unexpected QueryResult: %+v", res)
	}
	if len(recorded) != 1 || recorded[0].ID != res.QueryLogID || recorded[0].AgentID != "support-bot" {
		t.Fatalf("expected UsageRecorder to capture query log, got %+v", recorded)
	}

	if err := svc.RateQuery(ctx, res.QueryLogID, true); err != nil {
		t.Fatalf("RateQuery: %v", err)
	}

	logs, err := svc.ListQueryLogs(ctx, QueryLogFilter{AgentID: "support-bot"})
	if err != nil {
		t.Fatalf("ListQueryLogs: %v", err)
	}
	if len(logs) != 1 || logs[0].Helpful == nil || !*logs[0].Helpful {
		t.Fatalf("expected rated query log, got %+v", logs)
	}

	stats, err := svc.GetUsageStats(ctx, QueryLogFilter{})
	if err != nil {
		t.Fatalf("GetUsageStats: %v", err)
	}
	if stats.TotalQueries != 1 || stats.HelpfulCount != 1 || stats.ByAgent["support-bot"] != 1 {
		t.Fatalf("unexpected UsageStats: %+v", stats)
	}
}

func TestGeminiBackendOverHTTPTest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1beta/fileSearchStores":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":        "fileSearchStores/store-42",
				"displayName": "KB Gemini",
			})
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, ":uploadToFileSearchStore"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"document": map[string]string{
					"name": "fileSearchStores/store-42/documents/doc-99",
				},
			})
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, ":generateContent"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"candidates": []map[string]any{
					{
						"content": map[string]any{
							"parts": []map[string]string{{"text": "O prazo de garantia é de 12 meses."}},
						},
						"groundingMetadata": map[string]any{
							"groundingChunks": []map[string]any{
								{
									"retrievedContext": map[string]any{
										"title":           "Termo de Garantia",
										"text":            "Garantia legal e contratual de 12 meses.",
										"fileSearchStore": "fileSearchStores/store-42",
										"documentName":    "fileSearchStores/store-42/documents/doc-99",
									},
								},
							},
							"groundingSupports": []map[string]any{
								{
									"groundingChunkIndices": []int{0},
									"confidenceScores":      []float64{0.94},
								},
							},
						},
					},
				},
				"usageMetadata": map[string]int64{
					"promptTokenCount":     20,
					"candidatesTokenCount": 12,
					"totalTokenCount":      32,
				},
			})
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := gemini.New(gemini.Config{
		APIKey:  "test-secret-key",
		BaseURL: srv.URL,
	}, gemini.NewMemoryMetadataStore())
	if err != nil {
		t.Fatalf("gemini.New: %v", err)
	}

	backend, err := NewGeminiBackend(client)
	if err != nil {
		t.Fatalf("NewGeminiBackend: %v", err)
	}

	ctx := tenant.MustWithTenant(context.Background(), "tenant-gemini")
	svc := NewService(NewMemoryStore(), backend)

	base, err := svc.CreateBase(ctx, CreateBaseInput{
		Name:       "KB Gemini",
		Visibility: VisibilityPublic,
	})
	if err != nil {
		t.Fatalf("CreateBase: %v", err)
	}
	if base.ExternalStoreID != "fileSearchStores/store-42" {
		t.Fatalf("unexpected ExternalStoreID: %s", base.ExternalStoreID)
	}

	doc, err := svc.UploadDocument(ctx, UploadDocumentInput{
		BaseID:   base.ID,
		Title:    "Termo de Garantia",
		Filename: "garantia.txt",
		Data:     []byte("Garantia legal e contratual de 12 meses."),
	})
	if err != nil {
		t.Fatalf("UploadDocument: %v", err)
	}

	res, err := svc.Query(ctx, QueryRequest{
		BaseIDs:  []string{base.ID},
		Question: "Qual o prazo de garantia?",
	})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if !strings.Contains(res.Answer, "12 meses") || res.TokensUsed != 32 || len(res.Citations) != 1 || res.Citations[0].Score != 0.94 {
		t.Fatalf("unexpected Gemini QueryResult: %+v", res)
	}

	if err := svc.DeleteDocument(ctx, base.ID, doc.ID); err != nil {
		t.Fatalf("DeleteDocument: %v", err)
	}
	if err := svc.DeleteBase(ctx, base.ID); err != nil {
		t.Fatalf("DeleteBase: %v", err)
	}
}

func TestMigrationsFS(t *testing.T) {
	entries, err := fs.ReadDir(Migrations(), ".")
	if err != nil {
		t.Fatalf("ReadDir(Migrations()): %v", err)
	}
	if len(entries) == 0 {
		t.Fatalf("expected at least one embedded SQL migration")
	}
	raw, err := fs.ReadFile(Migrations(), "0001_create_knowledge_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile migration: %v", err)
	}
	sqlText := string(raw)
	for _, table := range []string{"knowledge_bases", "knowledge_documents", "knowledge_query_logs"} {
		if !strings.Contains(sqlText, table) {
			t.Fatalf("migration missing table %s", table)
		}
	}
}

func TestFailClosedMultiTenantAndConcurrency(t *testing.T) {
	svc := NewService(NewMemoryStore(), NewMemoryBackend())

	// Sem tenant no contexto -> fail-closed.
	if _, err := svc.CreateBase(context.Background(), CreateBaseInput{Name: "X"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.Query(context.Background(), QueryRequest{Question: "oi"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on Query, got %v", err)
	}

	ctxA := tenant.MustWithTenant(context.Background(), "tenant-a")
	ctxB := tenant.MustWithTenant(context.Background(), "tenant-b")

	baseA, err := svc.CreateBase(ctxA, CreateBaseInput{Name: "Base A", Visibility: VisibilityPublic})
	if err != nil {
		t.Fatalf("CreateBase A: %v", err)
	}
	if _, err := svc.GetBase(ctxB, baseA.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected cross-tenant GetBase to return ErrNotFound, got %v", err)
	}

	// Concorrência sob -race: uploads e consultas simultâneas.
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, _ = svc.UploadDocument(ctxA, UploadDocumentInput{
				BaseID:   baseA.ID,
				Filename: "file.txt",
				Data:     []byte("conteudo concorrente para busca " + string(rune('A'+idx))),
			})
			_, _ = svc.Query(ctxA, QueryRequest{
				BaseIDs:  []string{baseA.ID},
				Question: "conteudo concorrente",
			})
		}(i)
	}
	wg.Wait()
}

// --- SQLStore offline test using a minimal zero-CGO stub database/sql/driver ---

func TestSQLStoreZeroCGO(t *testing.T) {
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	db := openStubDB(t)
	defer db.Close()

	store, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}

	// Fail-closed sem tenant.
	if err := store.SaveBase(context.Background(), KnowledgeBase{ID: "kb-1"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}

	ctx := tenant.MustWithTenant(context.Background(), "tenant-sql")
	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)

	if err := store.SaveBase(ctx, KnowledgeBase{
		ID:              "kb-sql-1",
		Name:            "Base SQL",
		Visibility:      VisibilityPublic,
		AllowedRoles:    []string{"admin"},
		ExternalStoreID: "fileSearchStores/sql-1",
		Active:          true,
		CreatedAt:       now,
		UpdatedAt:       now,
	}); err != nil {
		t.Fatalf("SQLStore.SaveBase: %v", err)
	}

	gotBase, err := store.GetBase(ctx, "kb-sql-1")
	if err != nil {
		t.Fatalf("SQLStore.GetBase: %v", err)
	}
	if gotBase.ID != "kb-sql-1" || gotBase.Name != "Base SQL" || len(gotBase.AllowedRoles) != 1 {
		t.Fatalf("unexpected base from SQLStore: %+v", gotBase)
	}

	if err := store.SaveQueryLog(ctx, QueryLog{
		ID:         "qlog-1",
		BaseID:     "kb-sql-1",
		Question:   "Pergunta?",
		Answer:     "Resposta.",
		Citations:  []Citation{{DocumentID: "d1", Title: "T1", Score: 0.9}},
		TokensUsed: 42,
		CreatedAt:  now,
	}); err != nil {
		t.Fatalf("SQLStore.SaveQueryLog: %v", err)
	}

	if err := store.UpdateQueryLogHelpful(ctx, "qlog-1", true); err != nil {
		t.Fatalf("SQLStore.UpdateQueryLogHelpful: %v", err)
	}

	if got := store.rebind("SELECT * FROM t WHERE a = ? AND b = ?"); got != "SELECT * FROM t WHERE a = $1 AND b = $2" {
		t.Fatalf("unexpected rebind: %s", got)
	}
}

var (
	stubDriverOnce sync.Once
	stubDriverSeq  atomic.Int64
)

func openStubDB(t *testing.T) *sql.DB {
	t.Helper()
	stubDriverOnce.Do(func() {
		sql.Register("knowledge_stub_sql", &stubSQLDriver{})
	})
	db, err := sql.Open("knowledge_stub_sql", "dsn")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	return db
}

type stubSQLDriver struct{}

func (d *stubSQLDriver) Open(name string) (driver.Conn, error) {
	return &stubSQLConn{bases: make(map[string][]driver.Value)}, nil
}

type stubSQLConn struct {
	mu    sync.Mutex
	bases map[string][]driver.Value
}

func (c *stubSQLConn) Prepare(query string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (c *stubSQLConn) Close() error                              { return nil }
func (c *stubSQLConn) Begin() (driver.Tx, error)                 { return nil, errors.New("not used") }

func (c *stubSQLConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if strings.Contains(query, "INSERT INTO knowledge_bases") && len(args) >= 12 {
		vals := make([]driver.Value, len(args))
		for i, a := range args {
			vals[i] = a.Value
		}
		if id, ok := args[0].Value.(string); ok {
			c.bases[id] = vals
		}
	}
	stubDriverSeq.Add(1)
	return driver.RowsAffected(1), nil
}

func (c *stubSQLConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if strings.Contains(query, "FROM knowledge_bases") && len(args) >= 1 {
		if id, ok := args[0].Value.(string); ok {
			if row, exists := c.bases[id]; exists {
				return &stubSQLRows{
					cols: []string{"id", "tenant_id", "name", "description", "visibility", "account_id", "allowed_roles_json", "external_store_id", "document_count", "active", "created_at", "updated_at"},
					data: [][]driver.Value{row},
				}, nil
			}
		}
	}
	return &stubSQLRows{cols: []string{"id"}}, nil
}

type stubSQLRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *stubSQLRows) Columns() []string { return r.cols }
func (r *stubSQLRows) Close() error      { return nil }
func (r *stubSQLRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}
