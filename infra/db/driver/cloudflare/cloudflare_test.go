package cloudflare_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/db/driver/cloudflare"
)

type queryPayload struct {
	SQL    string `json:"sql"`
	Params []any  `json:"params"`
}

func newTestServer(t *testing.T, handler func(w http.ResponseWriter, r *http.Request, body queryPayload)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body queryPayload
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&body)
		}
		handler(w, r, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestConfigValidation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		cfg  cloudflare.Config
	}{
		{
			name: "missing account_id",
			cfg:  cloudflare.Config{DatabaseID: "db-1", APIToken: "tok-1"},
		},
		{
			name: "missing database_id",
			cfg:  cloudflare.Config{AccountID: "acc-1", APIToken: "tok-1"},
		},
		{
			name: "missing api_token",
			cfg:  cloudflare.Config{AccountID: "acc-1", DatabaseID: "db-1"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if _, err := cloudflare.NewClient(tc.cfg); !errors.Is(err, cloudflare.ErrInvalidConfig) {
				t.Fatalf("NewClient() error = %v, want ErrInvalidConfig", err)
			}
			if _, err := cloudflare.NewConnector(tc.cfg); !errors.Is(err, cloudflare.ErrInvalidConfig) {
				t.Fatalf("NewConnector() error = %v, want ErrInvalidConfig", err)
			}
			if _, err := cloudflare.OpenDB(tc.cfg); !errors.Is(err, cloudflare.ErrInvalidConfig) {
				t.Fatalf("OpenDB() error = %v, want ErrInvalidConfig", err)
			}
		})
	}
}

func TestOpenDB_PingExecQueryAndScan(t *testing.T) {
	t.Parallel()

	const (
		accountID  = "acc_123"
		databaseID = "db_456"
		apiToken   = "cf_secret_token_abc123"
	)

	var seenRequests atomic.Int32
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request, body queryPayload) {
		seenRequests.Add(1)

		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		wantPath := "/accounts/" + accountID + "/d1/database/" + databaseID + "/query"
		if r.URL.Path != wantPath {
			t.Errorf("path = %s, want %s", r.URL.Path, wantPath)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+apiToken {
			t.Errorf("Authorization = %q, want Bearer token", got)
		}
		if got := r.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
			t.Errorf("Content-Type = %q, want application/json", got)
		}

		w.Header().Set("Content-Type", "application/json")
		switch {
		case body.SQL == "SELECT 1":
			_, _ = w.Write([]byte(`{"success":true,"result":[{"results":[{"1":1}],"success":true,"meta":{"rows_read":1}}]}`))

		case strings.HasPrefix(body.SQL, "INSERT INTO users"):
			if len(body.Params) != 3 {
				t.Errorf("INSERT params len = %d, want 3", len(body.Params))
			}
			_, _ = w.Write([]byte(`{"success":true,"result":[{"results":[],"success":true,"meta":{"changes":1,"last_row_id":42,"changed_db":true}}]}`))

		case strings.HasPrefix(body.SQL, "SELECT id, name, score, active, note, metadata FROM users"):
			// Intentionally non-alphabetical key order to verify column order preservation.
			_, _ = w.Write([]byte(`{
				"success": true,
				"result": [{
					"success": true,
					"results": [
						{"id": 42, "name": "Ana", "score": 98.5, "active": true, "note": null, "metadata": {"role": "admin"}},
						{"id": 43, "name": "Bruno", "score": 81.25, "active": false, "note": "vip", "metadata": ["a", "b"]}
					],
					"meta": {"rows_read": 2}
				}]
			}`))

		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `{"success":false,"errors":[{"code":7500,"message":"unexpected sql: %s"}]}`, body.SQL)
		}
	})

	conn, err := cloudflare.OpenDB(cloudflare.Config{
		AccountID:  accountID,
		DatabaseID: databaseID,
		APIToken:   apiToken,
		BaseURL:    srv.URL,
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatalf("OpenDB() error = %v", err)
	}
	defer func() {
		_ = conn.Close()
	}()

	ctx := context.Background()

	// 1. PingContext
	if err := conn.PingContext(ctx); err != nil {
		t.Fatalf("PingContext() error = %v", err)
	}

	// 2. ExecContext (RowsAffected & LastInsertId)
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	execRes, err := conn.ExecContext(ctx, "INSERT INTO users (name, created_at, raw) VALUES (?, ?, ?)", "Ana", now, []byte("payload"))
	if err != nil {
		t.Fatalf("ExecContext() error = %v", err)
	}
	rowsAffected, err := execRes.RowsAffected()
	if err != nil {
		t.Fatalf("RowsAffected() error = %v", err)
	}
	if rowsAffected != 1 {
		t.Fatalf("RowsAffected() = %d, want 1", rowsAffected)
	}
	lastID, err := execRes.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId() error = %v", err)
	}
	if lastID != 42 {
		t.Fatalf("LastInsertId() = %d, want 42", lastID)
	}

	// 3. QueryContext (column order and types)
	rows, err := conn.QueryContext(ctx, "SELECT id, name, score, active, note, metadata FROM users WHERE id >= ?", 42)
	if err != nil {
		t.Fatalf("QueryContext() error = %v", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	cols, err := rows.Columns()
	if err != nil {
		t.Fatalf("Columns() error = %v", err)
	}
	wantCols := []string{"id", "name", "score", "active", "note", "metadata"}
	if len(cols) != len(wantCols) {
		t.Fatalf("Columns() = %v, want %v", cols, wantCols)
	}
	for i := range wantCols {
		if cols[i] != wantCols[i] {
			t.Fatalf("Columns()[%d] = %q, want %q (full: %v)", i, cols[i], wantCols[i], cols)
		}
	}

	type userRow struct {
		id       int64
		name     string
		score    float64
		active   bool
		note     sql.NullString
		metadata []byte
	}

	var got []userRow
	for rows.Next() {
		var u userRow
		if err := rows.Scan(&u.id, &u.name, &u.score, &u.active, &u.note, &u.metadata); err != nil {
			t.Fatalf("Scan() error = %v", err)
		}
		got = append(got, u)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows.Err() = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d rows, want 2", len(got))
	}

	if got[0].id != 42 || got[0].name != "Ana" || got[0].score != 98.5 || !got[0].active || got[0].note.Valid || string(got[0].metadata) != `{"role":"admin"}` {
		t.Fatalf("unexpected row 0: %+v (metadata=%s)", got[0], string(got[0].metadata))
	}
	if got[1].id != 43 || got[1].name != "Bruno" || got[1].score != 81.25 || got[1].active || !got[1].note.Valid || got[1].note.String != "vip" || string(got[1].metadata) != `["a","b"]` {
		t.Fatalf("unexpected row 1: %+v (metadata=%s)", got[1], string(got[1].metadata))
	}

	if seenRequests.Load() != 3 {
		t.Fatalf("seenRequests = %d, want 3", seenRequests.Load())
	}
}

func TestBeginTx_CommitAndRollback(t *testing.T) {
	t.Parallel()

	var executed []string
	var mu sync.Mutex

	srv := newTestServer(t, func(w http.ResponseWriter, _ *http.Request, body queryPayload) {
		mu.Lock()
		executed = append(executed, body.SQL)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if strings.HasPrefix(body.SQL, "SELECT") {
			_, _ = w.Write([]byte(`{"success":true,"result":[{"results":[{"version":"001","name":"init","applied_at":"2027-01-01T00:00:00Z"}],"success":true,"meta":{"rows_read":1}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"result":[{"results":[],"success":true,"meta":{"changes":1,"last_row_id":1}}]}`))
	})

	conn, err := cloudflare.OpenDB(cloudflare.Config{
		AccountID:  "acc_tx",
		DatabaseID: "db_tx",
		APIToken:   "tok_tx",
		BaseURL:    srv.URL,
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatalf("OpenDB() error = %v", err)
	}
	defer func() {
		_ = conn.Close()
	}()

	ctx := context.Background()

	// Transaction with Commit (Migrator-style flow)
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("BeginTx() error = %v", err)
	}
	if _, err := tx.ExecContext(ctx, "CREATE TABLE items (id TEXT PRIMARY KEY)"); err != nil {
		t.Fatalf("tx.ExecContext(CREATE) error = %v", err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)", "001", "init", time.Now().UTC()); err != nil {
		t.Fatalf("tx.ExecContext(INSERT) error = %v", err)
	}
	var ver, name, appliedAt string
	if err := tx.QueryRowContext(ctx, "SELECT version, name, applied_at FROM schema_migrations").Scan(&ver, &name, &appliedAt); err != nil {
		t.Fatalf("tx.QueryRowContext() error = %v", err)
	}
	if ver != "001" || name != "init" {
		t.Fatalf("scanned (%q, %q), want (001, init)", ver, name)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit() error = %v", err)
	}

	// Transaction with Rollback
	tx2, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelDefault})
	if err != nil {
		t.Fatalf("second BeginTx() error = %v", err)
	}
	if _, err := tx2.ExecContext(ctx, "INSERT INTO items (id) VALUES (?)", "item_1"); err != nil {
		t.Fatalf("tx2.ExecContext() error = %v", err)
	}
	if err := tx2.Rollback(); err != nil {
		t.Fatalf("Rollback() error = %v", err)
	}

	// Prepared statement test
	stmt, err := conn.PrepareContext(ctx, "DELETE FROM items WHERE id = ?")
	if err != nil {
		t.Fatalf("PrepareContext() error = %v", err)
	}
	if _, err := stmt.ExecContext(ctx, "item_1"); err != nil {
		t.Fatalf("stmt.ExecContext() error = %v", err)
	}
	if err := stmt.Close(); err != nil {
		t.Fatalf("stmt.Close() error = %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(executed) != 5 {
		t.Fatalf("executed %d statements (%v), want 5", len(executed), executed)
	}
}

func TestAPIError_RedactsAPIToken(t *testing.T) {
	t.Parallel()

	const secretToken = "cf_super_secret_token_999888777"

	t.Run("cloudflare error envelope", func(t *testing.T) {
		t.Parallel()

		srv := newTestServer(t, func(w http.ResponseWriter, _ *http.Request, _ queryPayload) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprintf(w, `{"success":false,"errors":[{"code":10000,"message":"Authentication error for token %s"}]}`, secretToken)
		})

		conn, err := cloudflare.OpenDB(cloudflare.Config{
			AccountID:  "acc_err",
			DatabaseID: "db_err",
			APIToken:   secretToken,
			BaseURL:    srv.URL,
			HTTPClient: srv.Client(),
		})
		if err != nil {
			t.Fatalf("OpenDB() error = %v", err)
		}
		defer func() { _ = conn.Close() }()

		err = conn.PingContext(context.Background())
		if err == nil {
			t.Fatal("PingContext() = nil, want APIError")
		}

		var apiErr *cloudflare.APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("error type = %T (%v), want *cloudflare.APIError", err, err)
		}
		if apiErr.StatusCode != http.StatusUnauthorized {
			t.Fatalf("StatusCode = %d, want 401", apiErr.StatusCode)
		}
		if apiErr.Code != 10000 {
			t.Fatalf("Code = %d, want 10000", apiErr.Code)
		}
		if strings.Contains(err.Error(), secretToken) || strings.Contains(apiErr.Message, secretToken) {
			t.Fatalf("APIToken leaked in error: %q", err.Error())
		}
		if !strings.Contains(apiErr.Message, "[REDACTED]") {
			t.Fatalf("expected [REDACTED] in message, got %q", apiErr.Message)
		}
	})

	t.Run("status 200 with success false", func(t *testing.T) {
		t.Parallel()

		srv := newTestServer(t, func(w http.ResponseWriter, _ *http.Request, _ queryPayload) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"success":false,"errors":[{"code":7500,"message":"SQL error near %s"}]}`, secretToken)
		})

		client, err := cloudflare.NewClient(cloudflare.Config{
			AccountID:  "acc_err2",
			DatabaseID: "db_err2",
			APIToken:   secretToken,
			BaseURL:    srv.URL,
			HTTPClient: srv.Client(),
		})
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		_, err = client.Query(context.Background(), "SELECT * FROM broken")
		if err == nil {
			t.Fatal("Query() = nil, want APIError")
		}
		if strings.Contains(err.Error(), secretToken) {
			t.Fatalf("APIToken leaked in error: %q", err.Error())
		}
		if !strings.Contains(err.Error(), "[REDACTED]") {
			t.Fatalf("expected [REDACTED] in error, got %q", err.Error())
		}
	})

	t.Run("transport error redaction", func(t *testing.T) {
		t.Parallel()

		httpClient := &http.Client{
			Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
				return nil, fmt.Errorf("dial failed with header Bearer %s", secretToken)
			}),
		}

		client, err := cloudflare.NewClient(cloudflare.Config{
			AccountID:  "acc_err3",
			DatabaseID: "db_err3",
			APIToken:   secretToken,
			BaseURL:    "http://127.0.0.1:1",
			HTTPClient: httpClient,
		})
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		_, err = client.Query(context.Background(), "SELECT 1")
		if err == nil {
			t.Fatal("Query() = nil, want transport error")
		}
		if strings.Contains(err.Error(), secretToken) {
			t.Fatalf("APIToken leaked in transport error: %q", err.Error())
		}
		if !strings.Contains(err.Error(), "[REDACTED]") {
			t.Fatalf("expected [REDACTED] in transport error, got %q", err.Error())
		}
	})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestConcurrency_Race(t *testing.T) {
	t.Parallel()

	var counter atomic.Int64
	srv := newTestServer(t, func(w http.ResponseWriter, _ *http.Request, body queryPayload) {
		n := counter.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if strings.HasPrefix(body.SQL, "SELECT") {
			_, _ = fmt.Fprintf(w, `{"success":true,"result":[{"results":[{"n":%d}],"success":true,"meta":{"rows_read":1}}]}`, n)
			return
		}
		_, _ = fmt.Fprintf(w, `{"success":true,"result":[{"results":[],"success":true,"meta":{"changes":1,"last_row_id":%d}}]}`, n)
	})

	conn, err := cloudflare.OpenDB(cloudflare.Config{
		AccountID:  "acc_conc",
		DatabaseID: "db_conc",
		APIToken:   "tok_conc",
		BaseURL:    srv.URL,
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatalf("OpenDB() error = %v", err)
	}
	defer func() {
		_ = conn.Close()
	}()
	conn.SetMaxOpenConns(16)
	conn.SetMaxIdleConns(8)

	const workers = 12
	const iters = 10

	var wg sync.WaitGroup
	errCh := make(chan error, workers*iters)

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			ctx := context.Background()
			for i := 0; i < iters; i++ {
				if err := conn.PingContext(ctx); err != nil {
					errCh <- fmt.Errorf("worker %d ping: %w", workerID, err)
					return
				}
				if _, err := conn.ExecContext(ctx, "INSERT INTO events (worker, seq) VALUES (?, ?)", workerID, i); err != nil {
					errCh <- fmt.Errorf("worker %d exec: %w", workerID, err)
					return
				}
				var n int64
				if err := conn.QueryRowContext(ctx, "SELECT n FROM events WHERE worker = ?", workerID).Scan(&n); err != nil {
					errCh <- fmt.Errorf("worker %d query: %w", workerID, err)
					return
				}
				tx, err := conn.BeginTx(ctx, nil)
				if err != nil {
					errCh <- fmt.Errorf("worker %d begin: %w", workerID, err)
					return
				}
				if _, err := tx.ExecContext(ctx, "UPDATE events SET seq = ?", i); err != nil {
					_ = tx.Rollback()
					errCh <- fmt.Errorf("worker %d tx exec: %w", workerID, err)
					return
				}
				if i%2 == 0 {
					if err := tx.Commit(); err != nil {
						errCh <- fmt.Errorf("worker %d commit: %w", workerID, err)
						return
					}
				} else {
					if err := tx.Rollback(); err != nil {
						errCh <- fmt.Errorf("worker %d rollback: %w", workerID, err)
						return
					}
				}
			}
		}(w)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("concurrent operation failed: %v", err)
	}
}
