package gemini_test

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/ai/filesearch/gemini"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// ---------------------------------------------------------------------------
// Driver database/sql/driver em memória (100% stdlib, thread-safe)
// ---------------------------------------------------------------------------

type memDBState struct {
	mu           sync.RWMutex
	tableCreated bool
	indexCreated bool
	rows         map[string]memDocRow // id -> row
}

type memDocRow struct {
	id             string
	tenantID       string
	storeName      string
	remoteFileName string
	displayName    string
	mimeType       string
	sizeBytes      int64
	sha256         string
	status         string
	metadataJSON   string
	createdAt      time.Time
	updatedAt      time.Time
}

var (
	memDriversMu sync.Mutex
	memDrivers   = map[string]*memDBState{}
	memDriverSeq atomic.Int64
)

func init() {
	sql.Register("gemini_mem_sql", &memSQLDriver{})
}

func openMemSQLDB(t *testing.T) (*sql.DB, *memDBState) {
	t.Helper()
	dsn := fmt.Sprintf("mem-%d", memDriverSeq.Add(1))
	state := &memDBState{rows: make(map[string]memDocRow)}
	memDriversMu.Lock()
	memDrivers[dsn] = state
	memDriversMu.Unlock()

	db, err := sql.Open("gemini_mem_sql", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		memDriversMu.Lock()
		delete(memDrivers, dsn)
		memDriversMu.Unlock()
	})
	return db, state
}

type memSQLDriver struct{}

func (d *memSQLDriver) Open(name string) (driver.Conn, error) {
	memDriversMu.Lock()
	st, ok := memDrivers[name]
	memDriversMu.Unlock()
	if !ok {
		return nil, fmt.Errorf("unknown mem dsn: %s", name)
	}
	return &memConn{state: st}, nil
}

type memConn struct {
	state *memDBState
}

func (c *memConn) Prepare(query string) (driver.Stmt, error) {
	return nil, errors.New("prepare not used")
}
func (c *memConn) Close() error              { return nil }
func (c *memConn) Begin() (driver.Tx, error) { return nil, errors.New("tx not used") }

func (c *memConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	q := strings.TrimSpace(query)
	upper := strings.ToUpper(q)

	c.state.mu.Lock()
	defer c.state.mu.Unlock()

	switch {
	case strings.HasPrefix(upper, "CREATE TABLE"):
		c.state.tableCreated = true
		return driver.RowsAffected(0), nil
	case strings.HasPrefix(upper, "CREATE INDEX"):
		c.state.indexCreated = true
		return driver.RowsAffected(0), nil
	case strings.HasPrefix(upper, "INSERT INTO AI_FILESEARCH_DOCUMENTS"):
		if !c.state.tableCreated {
			return nil, errors.New("table ai_filesearch_documents does not exist")
		}
		if len(args) != 12 {
			return nil, fmt.Errorf("expected 12 args, got %d", len(args))
		}
		row := memDocRow{
			id:             args[0].Value.(string),
			tenantID:       args[1].Value.(string),
			storeName:      args[2].Value.(string),
			remoteFileName: args[3].Value.(string),
			displayName:    args[4].Value.(string),
			mimeType:       args[5].Value.(string),
			sizeBytes:      args[6].Value.(int64),
			sha256:         args[7].Value.(string),
			status:         args[8].Value.(string),
			metadataJSON:   args[9].Value.(string),
			createdAt:      args[10].Value.(time.Time),
			updatedAt:      args[11].Value.(time.Time),
		}
		c.state.rows[row.id] = row
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(upper, "DELETE FROM AI_FILESEARCH_DOCUMENTS"):
		id := args[0].Value.(string)
		tenantID := args[1].Value.(string)
		row, ok := c.state.rows[id]
		if !ok || row.tenantID != tenantID {
			return driver.RowsAffected(0), nil
		}
		delete(c.state.rows, id)
		return driver.RowsAffected(1), nil
	default:
		return nil, fmt.Errorf("unsupported exec query: %s", q)
	}
}

func (c *memConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	upper := strings.ToUpper(strings.TrimSpace(query))

	c.state.mu.RLock()
	defer c.state.mu.RUnlock()

	if !c.state.tableCreated {
		return nil, errors.New("table ai_filesearch_documents does not exist")
	}

	var matched []memDocRow

	switch {
	case strings.Contains(upper, "WHERE ID = ? AND TENANT_ID = ?"):
		id := args[0].Value.(string)
		tenantID := args[1].Value.(string)
		if row, ok := c.state.rows[id]; ok && row.tenantID == tenantID {
			matched = append(matched, row)
		}
	case strings.Contains(upper, "WHERE TENANT_ID = ? AND STORE_NAME = ? AND SHA256 = ? AND STATUS != ?"):
		tenantID := args[0].Value.(string)
		storeName := args[1].Value.(string)
		sha := args[2].Value.(string)
		notStatus := args[3].Value.(string)
		for _, row := range c.state.rows {
			if row.tenantID == tenantID && row.storeName == storeName && row.sha256 == sha && row.status != notStatus {
				matched = append(matched, row)
				break
			}
		}
	case strings.Contains(upper, "WHERE TENANT_ID = ?"):
		argIdx := 0
		tenantID := args[argIdx].Value.(string)
		argIdx++

		var storeFilter, statusFilter, shaFilter string
		var limitVal, offsetVal int64

		if strings.Contains(upper, "AND STORE_NAME = ?") {
			storeFilter = args[argIdx].Value.(string)
			argIdx++
		}
		if strings.Contains(upper, "AND STATUS = ?") {
			statusFilter = args[argIdx].Value.(string)
			argIdx++
		}
		if strings.Contains(upper, "AND SHA256 = ?") {
			shaFilter = args[argIdx].Value.(string)
			argIdx++
		}
		if strings.Contains(upper, "LIMIT ?") {
			limitVal = args[argIdx].Value.(int64)
			argIdx++
		}
		if strings.Contains(upper, "OFFSET ?") {
			offsetVal = args[argIdx].Value.(int64)
			argIdx++
		}

		for _, row := range c.state.rows {
			if row.tenantID != tenantID {
				continue
			}
			if storeFilter != "" && row.storeName != storeFilter {
				continue
			}
			if statusFilter != "" && row.status != statusFilter {
				continue
			}
			if shaFilter != "" && row.sha256 != shaFilter {
				continue
			}
			matched = append(matched, row)
		}

		sort.Slice(matched, func(i, j int) bool {
			if !matched[i].createdAt.Equal(matched[j].createdAt) {
				return matched[i].createdAt.Before(matched[j].createdAt)
			}
			return matched[i].id < matched[j].id
		})

		if offsetVal > 0 {
			if int(offsetVal) >= len(matched) {
				matched = nil
			} else {
				matched = matched[offsetVal:]
			}
		}
		if limitVal > 0 && int(limitVal) < len(matched) {
			matched = matched[:limitVal]
		}
	default:
		return nil, fmt.Errorf("unsupported query: %s", query)
	}

	return &memRows{rows: matched}, nil
}

type memRows struct {
	rows []memDocRow
	idx  int
}

func (r *memRows) Columns() []string {
	return []string{
		"id", "tenant_id", "store_name", "remote_file_name",
		"display_name", "mime_type", "size_bytes", "sha256",
		"status", "metadata_json", "created_at", "updated_at",
	}
}

func (r *memRows) Close() error { return nil }

func (r *memRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	row := r.rows[r.idx]
	r.idx++
	dest[0] = row.id
	dest[1] = row.tenantID
	dest[2] = row.storeName
	dest[3] = row.remoteFileName
	dest[4] = row.displayName
	dest[5] = row.mimeType
	dest[6] = row.sizeBytes
	dest[7] = row.sha256
	dest[8] = row.status
	dest[9] = row.metadataJSON
	dest[10] = row.createdAt
	dest[11] = row.updatedAt
	return nil
}

// ---------------------------------------------------------------------------
// Testes
// ---------------------------------------------------------------------------

func TestFailClosedWithoutTenant(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected HTTP call without tenant: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	memStore := gemini.NewMemoryMetadataStore()
	client, err := gemini.New(gemini.Config{
		APIKey:  "AIza-test-secret",
		BaseURL: srv.URL,
	}, memStore, gemini.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("gemini.New: %v", err)
	}

	ctx := context.Background()

	if _, err := client.CreateStore(ctx, "kb"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("CreateStore expected ErrMissingTenant, got %v", err)
	}
	if err := client.DeleteStore(ctx, "fileSearchStores/s1", true); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("DeleteStore expected ErrMissingTenant, got %v", err)
	}
	if _, err := client.UploadDocument(ctx, gemini.UploadRequest{
		StoreName: "fileSearchStores/s1",
		Data:      []byte("hello"),
	}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("UploadDocument expected ErrMissingTenant, got %v", err)
	}
	if _, err := client.ListDocuments(ctx, gemini.ListFilter{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("ListDocuments expected ErrMissingTenant, got %v", err)
	}
	if err := client.DeleteDocument(ctx, "doc-1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("DeleteDocument expected ErrMissingTenant, got %v", err)
	}
	if _, err := client.Query(ctx, gemini.QueryRequest{Prompt: "oi"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Query expected ErrMissingTenant, got %v", err)
	}
}

func TestUploadDeduplicationAndStores(t *testing.T) {
	testCases := []struct {
		name      string
		makeStore func(t *testing.T) gemini.MetadataStore
	}{
		{
			name: "MemoryMetadataStore",
			makeStore: func(t *testing.T) gemini.MetadataStore {
				return gemini.NewMemoryMetadataStore()
			},
		},
		{
			name: "SQLMetadataStore",
			makeStore: func(t *testing.T) gemini.MetadataStore {
				db, state := openMemSQLDB(t)
				st, err := gemini.NewSQLMetadataStore(db)
				if err != nil {
					t.Fatalf("NewSQLMetadataStore: %v", err)
				}
				if err := st.EnsureSchema(context.Background()); err != nil {
					t.Fatalf("EnsureSchema: %v", err)
				}
				if !state.tableCreated || !state.indexCreated {
					t.Fatalf("expected table and index to be created")
				}
				return st
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var uploadCalls atomic.Int32
			var deleteCalls atomic.Int32
			var deletedRemotePaths []string
			var mu sync.Mutex

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("x-goog-api-key") != "AIza-secret-key" {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}

				switch {
				case r.Method == http.MethodPost && r.URL.Path == "/v1beta/fileSearchStores":
					var req map[string]string
					_ = json.NewDecoder(r.Body).Decode(&req)
					_ = json.NewEncoder(w).Encode(map[string]any{
						"name":        "fileSearchStores/store-1",
						"displayName": req["displayName"],
					})

				case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, ":uploadToFileSearchStore"):
					n := uploadCalls.Add(1)
					mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
					if err != nil || mediaType != "multipart/related" {
						t.Errorf("unexpected Content-Type: %q (%v)", r.Header.Get("Content-Type"), err)
					}
					mr := multipart.NewReader(r.Body, params["boundary"])
					part1, err := mr.NextPart()
					if err != nil {
						t.Errorf("next part 1: %v", err)
					}
					_, _ = io.ReadAll(part1)
					part2, err := mr.NextPart()
					if err != nil {
						t.Errorf("next part 2: %v", err)
					}
					_, _ = io.ReadAll(part2)

					_ = json.NewEncoder(w).Encode(map[string]any{
						"document": map[string]any{
							"name": fmt.Sprintf("fileSearchStores/store-1/documents/remote-%d", n),
						},
					})

				case r.Method == http.MethodDelete:
					deleteCalls.Add(1)
					mu.Lock()
					deletedRemotePaths = append(deletedRemotePaths, r.URL.Path)
					mu.Unlock()
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write([]byte(`{}`))

				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer srv.Close()

			fixedNow := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
			store := tc.makeStore(t)
			client, err := gemini.New(gemini.Config{
				APIKey:  "AIza-secret-key",
				BaseURL: srv.URL,
			}, store, gemini.WithHTTPClient(srv.Client()), gemini.WithClock(func() time.Time { return fixedNow }))
			if err != nil {
				t.Fatalf("gemini.New: %v", err)
			}

			ctxA := tenant.MustWithTenant(context.Background(), "tenant-a")
			ctxB := tenant.MustWithTenant(context.Background(), "tenant-b")

			st, err := client.CreateStore(ctxA, "Base Conhecimento A")
			if err != nil {
				t.Fatalf("CreateStore: %v", err)
			}
			if st.Name != "fileSearchStores/store-1" {
				t.Fatalf("unexpected store name: %s", st.Name)
			}

			content := []byte("Manual interno de reembolso 2027.")
			res1, err := client.UploadDocument(ctxA, gemini.UploadRequest{
				StoreName:   st.Name,
				DisplayName: "manual-reembolso.txt",
				MIMEType:    "text/plain",
				Content:     bytes.NewReader(content),
				Metadata:    map[string]string{"dept": "finance"},
			})
			if err != nil {
				t.Fatalf("UploadDocument 1: %v", err)
			}
			if res1.Deduplicated {
				t.Fatalf("expected first upload not to be deduplicated")
			}
			if res1.Document.TenantID != "tenant-a" || res1.Document.SizeBytes != int64(len(content)) {
				t.Fatalf("unexpected document metadata: %+v", res1.Document)
			}
			if res1.Document.Metadata["dept"] != "finance" {
				t.Fatalf("expected metadata dept=finance, got %+v", res1.Document.Metadata)
			}

			// Segundo upload idêntico no mesmo tenant+store deve deduplicar sem nova chamada HTTP.
			res2, err := client.UploadDocument(ctxA, gemini.UploadRequest{
				StoreName:   st.Name,
				DisplayName: "manual-reembolso-copia.txt",
				MIMEType:    "text/plain",
				Data:        content,
			})
			if err != nil {
				t.Fatalf("UploadDocument 2 (dedup): %v", err)
			}
			if !res2.Deduplicated {
				t.Fatalf("expected second upload to be deduplicated")
			}
			if res2.Document.ID != res1.Document.ID {
				t.Fatalf("expected same document ID %s, got %s", res1.Document.ID, res2.Document.ID)
			}
			if uploadCalls.Load() != 1 {
				t.Fatalf("expected 1 remote upload call, got %d", uploadCalls.Load())
			}

			// Mesmo conteúdo em outro tenant NÃO deve deduplicar (isolamento por tenant).
			resB, err := client.UploadDocument(ctxB, gemini.UploadRequest{
				StoreName:   st.Name,
				DisplayName: "manual-reembolso.txt",
				MIMEType:    "text/plain",
				Data:        content,
			})
			if err != nil {
				t.Fatalf("UploadDocument tenant-b: %v", err)
			}
			if resB.Deduplicated {
				t.Fatalf("expected tenant-b upload not to be deduplicated by tenant-a")
			}
			if uploadCalls.Load() != 2 {
				t.Fatalf("expected 2 remote upload calls, got %d", uploadCalls.Load())
			}

			// ListDocuments isolado por tenant.
			docsA, err := client.ListDocuments(ctxA, gemini.ListFilter{StoreName: st.Name, Status: gemini.StatusActive})
			if err != nil {
				t.Fatalf("ListDocuments tenant-a: %v", err)
			}
			if len(docsA) != 1 || docsA[0].ID != res1.Document.ID {
				t.Fatalf("unexpected tenant-a docs: %+v", docsA)
			}

			// DeleteDocument no tenant-b não pode apagar documento do tenant-a.
			if err := client.DeleteDocument(ctxB, res1.Document.ID); !errors.Is(err, gemini.ErrNotFound) {
				t.Fatalf("expected ErrNotFound deleting cross-tenant doc, got %v", err)
			}

			// DeleteDocument no tenant-a remove remoto e local.
			if err := client.DeleteDocument(ctxA, res1.Document.ID); err != nil {
				t.Fatalf("DeleteDocument tenant-a: %v", err)
			}
			if deleteCalls.Load() != 1 {
				t.Fatalf("expected 1 remote delete call, got %d", deleteCalls.Load())
			}
			docsAfter, err := client.ListDocuments(ctxA, gemini.ListFilter{})
			if err != nil {
				t.Fatalf("ListDocuments after delete: %v", err)
			}
			if len(docsAfter) != 0 {
				t.Fatalf("expected 0 docs after delete, got %d", len(docsAfter))
			}

			// DeleteStore
			if err := client.DeleteStore(ctxA, st.Name, true); err != nil {
				t.Fatalf("DeleteStore: %v", err)
			}
		})
	}
}

func TestQueryWithCitationsAndAutoStores(t *testing.T) {
	var receivedBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1beta/models/gemini-2.5-flash:generateContent" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&receivedBody); err != nil {
			t.Errorf("decode body: %v", err)
		}

		_ = json.NewEncoder(w).Encode(map[string]any{
			"candidates": []map[string]any{
				{
					"content": map[string]any{
						"parts": []map[string]any{
							{"text": "O prazo de reembolso é de 5 dias úteis."},
						},
					},
					"groundingMetadata": map[string]any{
						"groundingChunks": []map[string]any{
							{
								"retrievedContext": map[string]any{
									"title":           "manual-reembolso.txt",
									"uri":             "fileSearchStores/store-kb/documents/doc-1",
									"text":            "Reembolsos aprovados são pagos em até 5 dias úteis.",
									"fileSearchStore": "fileSearchStores/store-kb",
									"documentName":    "fileSearchStores/store-kb/documents/doc-1",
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
			"usageMetadata": map[string]any{
				"promptTokenCount":     120,
				"candidatesTokenCount": 25,
				"totalTokenCount":      145,
			},
		})
	}))
	defer srv.Close()

	store := gemini.NewMemoryMetadataStore()
	ctx := tenant.MustWithTenant(context.Background(), "tenant-rag")
	if err := store.SaveDocument(ctx, gemini.Document{
		ID:             "doc-1",
		TenantID:       "tenant-rag",
		StoreName:      "fileSearchStores/store-kb",
		RemoteFileName: "fileSearchStores/store-kb/documents/doc-1",
		DisplayName:    "manual-reembolso.txt",
		MIMEType:       "text/plain",
		SizeBytes:      42,
		SHA256:         "abc123",
		Status:         gemini.StatusActive,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveDocument: %v", err)
	}

	client, err := gemini.New(gemini.Config{
		APIKey:  "AIza-rag-key",
		BaseURL: srv.URL,
	}, store, gemini.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("gemini.New: %v", err)
	}

	resp, err := client.Query(ctx, gemini.QueryRequest{
		Prompt:            "Qual o prazo de reembolso?",
		SystemInstruction: "Responda apenas com base nos documentos.",
		MetadataFilter:    `dept="finance"`,
	})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if resp.Text != "O prazo de reembolso é de 5 dias úteis." {
		t.Fatalf("unexpected text: %q", resp.Text)
	}
	if resp.Model != gemini.DefaultModel {
		t.Fatalf("unexpected model: %q", resp.Model)
	}
	if resp.Usage.TotalTokens != 145 || resp.Usage.PromptTokens != 120 || resp.Usage.CandidatesTokens != 25 {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	if len(resp.Citations) != 1 {
		t.Fatalf("expected 1 citation, got %d", len(resp.Citations))
	}
	c := resp.Citations[0]
	if c.Title != "manual-reembolso.txt" || c.StoreName != "fileSearchStores/store-kb" || c.Confidence != 0.94 {
		t.Fatalf("unexpected citation: %+v", c)
	}

	// Verifica se o payload incluiu a tool file_search com o store resolvido automaticamente.
	tools, ok := receivedBody["tools"].([]any)
	if !ok || len(tools) != 1 {
		t.Fatalf("expected 1 tool in request, got %#v", receivedBody["tools"])
	}
}

func TestAPIKeyRedactionInErrors(t *testing.T) {
	const secretKey = "AIzaSySuperSecretKey123456789"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{
				"code":    403,
				"status":  "PERMISSION_DENIED",
				"message": "API key " + secretKey + " is not authorized",
			},
		})
	}))
	defer srv.Close()

	client, err := gemini.New(gemini.Config{
		APIKey:  secretKey,
		BaseURL: srv.URL,
	}, gemini.NewMemoryMetadataStore(), gemini.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("gemini.New: %v", err)
	}

	ctx := tenant.MustWithTenant(context.Background(), "tenant-sec")
	_, err = client.CreateStore(ctx, "sec-store")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	var apiErr *gemini.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", apiErr.StatusCode)
	}
	if strings.Contains(apiErr.Error(), secretKey) || strings.Contains(apiErr.Message, secretKey) {
		t.Fatalf("APIKey leaked in error: %q", apiErr.Error())
	}
	if !strings.Contains(apiErr.Message, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in error message, got %q", apiErr.Message)
	}
}

func TestConcurrencyRace(t *testing.T) {
	var seq atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, ":uploadToFileSearchStore"):
			id := seq.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"document": map[string]any{
					"name": fmt.Sprintf("fileSearchStores/s1/documents/d-%d", id),
				},
			})
		case strings.HasSuffix(r.URL.Path, ":generateContent"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"candidates": []map[string]any{
					{"content": map[string]any{"parts": []map[string]any{{"text": "ok"}}}},
				},
			})
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	store := gemini.NewMemoryMetadataStore()
	client, err := gemini.New(gemini.Config{
		APIKey:  "AIza-race-key",
		BaseURL: srv.URL,
	}, store, gemini.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("gemini.New: %v", err)
	}

	const workers = 12
	var wg sync.WaitGroup
	errCh := make(chan error, workers*3)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			tid := fmt.Sprintf("tenant-%d", idx%3)
			ctx := tenant.MustWithTenant(context.Background(), tid)

			_, err := client.UploadDocument(ctx, gemini.UploadRequest{
				StoreName:   "fileSearchStores/s1",
				DisplayName: fmt.Sprintf("doc-%d.txt", idx),
				Data:        []byte(fmt.Sprintf("conteudo exclusivo %d", idx)),
				Metadata:    map[string]string{"worker": fmt.Sprintf("%d", idx)},
			})
			if err != nil {
				errCh <- err
				return
			}
			if _, err := client.ListDocuments(ctx, gemini.ListFilter{}); err != nil {
				errCh <- err
				return
			}
			if _, err := client.Query(ctx, gemini.QueryRequest{
				Prompt:     "resumo",
				StoreNames: []string{"fileSearchStores/s1"},
			}); err != nil {
				errCh <- err
				return
			}
		}(i)
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent error: %v", err)
	}
}
