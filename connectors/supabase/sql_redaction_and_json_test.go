package supabase_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
)

// TestSQLParametersAndAllSQLOpsRedacted verifies that SQL statements and SQL
// parameter values (>= 3 characters, including fictitious personal name and
// CPF) are redacted in raw, JSON-escaped, URL-escaped, and base64 forms across
// Query, QueryReadOnly, ApplyMigration, UpsertMigration, CreateProject (DBSQL),
// GetProjectLogs, and PostProjectLogs without erasing the rest of the message.
func TestSQLParametersAndAllSQLOpsRedacted(t *testing.T) {
	t.Parallel()

	personName := `Maria "Ana" Silva`
	cpf := "12345678900"
	cpfNum := "98765432100"
	nestedTag := "cliente_vip"
	shortVal := "42" // < 3 chars, must not corrupt ordinary messages
	migSQL := "CREATE TABLE private.customers (cpf text);"
	dbSQL := "INSERT INTO private.seed VALUES ('segredo_seed');"
	logSQL := "SELECT id FROM edge_logs WHERE user_doc = '12345678900'"

	jsonEscapedNameBytes, _ := json.Marshal(personName)
	jsonEscapedName := string(jsonEscapedNameBytes[1 : len(jsonEscapedNameBytes)-1])

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		msg := "query failed at line 42: " +
			"rawName=" + personName +
			" jsonName=" + jsonEscapedName +
			" urlName=" + url.QueryEscape(personName) +
			" b64Name=" + base64.StdEncoding.EncodeToString([]byte(personName)) +
			" cpf=" + cpf +
			" cpfNum=" + cpfNum +
			" b64Cpf=" + base64.StdEncoding.EncodeToString([]byte(cpf)) +
			" nested=" + nestedTag +
			" mig=" + migSQL +
			" dbsql=" + dbSQL +
			" logsql=" + logSQL
		_ = json.NewEncoder(w).Encode(map[string]string{"message": msg})
	}))
	defer srv.Close()

	mgmt, err := supabase.NewManagementClient(
		supabase.WithBaseURL(srv.URL),
		supabase.WithAccessToken(supabase.NewSecret("sbp_sql_redact_token_123")),
		supabase.WithRetry(supabase.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewManagementClient: %v", err)
	}
	ctx := context.Background()

	params := []json.RawMessage{
		json.RawMessage(`"Maria \"Ana\" Silva"`),
		json.RawMessage(`"12345678900"`),
		json.RawMessage(`98765432100`),
		json.RawMessage(`42`),
		json.RawMessage(`["` + nestedTag + `"]`),
		json.RawMessage(`{"tag":"` + nestedTag + `"}`),
	}

	// 1. Query
	_, _, err = mgmt.Database.Query(ctx, "abcdefghijklmnopqrst", supabase.RunQueryBody{
		Query:      "SELECT * FROM customers WHERE nome = $1 AND cpf = $2",
		Parameters: params,
	})
	var apiErr *supabase.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Query expected APIError, got %v", err)
	}
	if !strings.Contains(apiErr.Message, "query failed at line "+shortVal) {
		t.Fatalf("short value corrupted message: %q", apiErr.Message)
	}
	for _, leak := range []string{
		personName,
		jsonEscapedName,
		url.QueryEscape(personName),
		base64.StdEncoding.EncodeToString([]byte(personName)),
		cpf,
		cpfNum,
		base64.StdEncoding.EncodeToString([]byte(cpf)),
		nestedTag,
	} {
		if strings.Contains(apiErr.Message, leak) || strings.Contains(string(apiErr.Body), leak) {
			t.Fatalf("Query leaked %q in message=%q body=%q", leak, apiErr.Message, string(apiErr.Body))
		}
	}

	// 2. QueryReadOnly
	_, _, err = mgmt.Database.QueryReadOnly(ctx, "abcdefghijklmnopqrst", supabase.ReadOnlyQueryBody{
		Query:      "SELECT * FROM customers WHERE cpf = $1",
		Parameters: []json.RawMessage{json.RawMessage(`"12345678900"`)},
	})
	if !errors.As(err, &apiErr) || strings.Contains(apiErr.Message, cpf) || strings.Contains(string(apiErr.Body), cpf) {
		t.Fatalf("QueryReadOnly leaked cpf: %v", apiErr)
	}

	// 3. ApplyMigration and UpsertMigration
	_, err = mgmt.Database.ApplyMigration(ctx, "abcdefghijklmnopqrst", supabase.CreateMigrationBody{
		Name:  new("init"),
		Query: migSQL,
	})
	if !errors.As(err, &apiErr) || strings.Contains(apiErr.Message, migSQL) {
		t.Fatalf("ApplyMigration leaked SQL: %v", apiErr)
	}
	_, err = mgmt.Database.UpsertMigration(ctx, "abcdefghijklmnopqrst", supabase.UpsertMigrationBody{
		Name:  new("init"),
		Query: migSQL,
	})
	if !errors.As(err, &apiErr) || strings.Contains(apiErr.Message, migSQL) {
		t.Fatalf("UpsertMigration leaked SQL: %v", apiErr)
	}

	// 4. CreateProject with DBSQL
	_, _, err = mgmt.Projects.CreateProject(ctx, supabase.CreateProjectBody{
		Name:  "demo",
		DBSQL: new(dbSQL),
	})
	if !errors.As(err, &apiErr) || strings.Contains(apiErr.Message, dbSQL) {
		t.Fatalf("CreateProject leaked DBSQL: %v", apiErr)
	}

	// 5. GetProjectLogs and PostProjectLogs
	_, _, err = mgmt.Analytics.GetProjectLogs(ctx, "abcdefghijklmnopqrst", &supabase.AnalyticsGetProjectLogsParams{
		SQL: logSQL,
	})
	if !errors.As(err, &apiErr) || strings.Contains(apiErr.Message, logSQL) {
		t.Fatalf("GetProjectLogs leaked SQL: %v", apiErr)
	}
	_, _, err = mgmt.Analytics.PostProjectLogs(ctx, "abcdefghijklmnopqrst", supabase.PostProjectLogsBody{
		SQL: new(logSQL),
	})
	if !errors.As(err, &apiErr) || strings.Contains(apiErr.Message, logSQL) {
		t.Fatalf("PostProjectLogs leaked SQL: %v", apiErr)
	}
}

// TestQueryRejectsNonJSONResponses verifies that HTML or empty 200 responses
// are rejected: Query returns ErrWriteResponseUnreadable with *Response, while
// QueryReadOnly and GetDatabaseOpenapi return a decode error (not
// ErrWriteResponseUnreadable).
func TestQueryRejectsNonJSONResponses(t *testing.T) {
	t.Parallel()

	var payload string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("X-Request-Id", "req_html_1")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	mgmt, err := supabase.NewManagementClient(
		supabase.WithBaseURL(srv.URL),
		supabase.WithAccessToken(supabase.NewSecret("sbp_html_check_token_123")),
		supabase.WithRetry(supabase.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewManagementClient: %v", err)
	}
	ctx := context.Background()

	// HTML 200 on Query -> ErrWriteResponseUnreadable with *Response.
	payload = "<html><body>502 Bad Gateway</body></html>"
	_, resp, err := mgmt.Database.Query(ctx, "abcdefghijklmnopqrst", supabase.RunQueryBody{Query: "UPDATE t SET a = 1"})
	if !errors.Is(err, supabase.ErrWriteResponseUnreadable) || resp == nil || resp.StatusCode != http.StatusOK || resp.RequestID != "req_html_1" {
		t.Fatalf("Query HTML = (resp=%+v, err=%v), want ErrWriteResponseUnreadable", resp, err)
	}

	// HTML 200 on QueryReadOnly -> decode error (NOT ErrWriteResponseUnreadable) with *Response.
	_, resp, err = mgmt.Database.QueryReadOnly(ctx, "abcdefghijklmnopqrst", supabase.ReadOnlyQueryBody{Query: "SELECT 1"})
	if err == nil || errors.Is(err, supabase.ErrWriteResponseUnreadable) || resp == nil || resp.RequestID != "req_html_1" {
		t.Fatalf("QueryReadOnly HTML = (resp=%+v, err=%v), want decode error without ErrWriteResponseUnreadable", resp, err)
	}

	// Empty 200 on QueryReadOnly -> empty body decode error.
	payload = ""
	_, resp, err = mgmt.Database.QueryReadOnly(ctx, "abcdefghijklmnopqrst", supabase.ReadOnlyQueryBody{Query: "SELECT 1"})
	if err == nil || errors.Is(err, supabase.ErrWriteResponseUnreadable) || resp == nil {
		t.Fatalf("QueryReadOnly empty = (resp=%+v, err=%v), want empty body error", resp, err)
	}

	// HTML 200 on GetDatabaseOpenapi -> decode error.
	payload = "<html>oops</html>"
	if _, _, err := mgmt.Database.GetDatabaseOpenapi(ctx, "abcdefghijklmnopqrst", nil); err == nil {
		t.Fatal("GetDatabaseOpenapi accepted HTML as JSON")
	}
}
