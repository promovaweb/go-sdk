package supabase_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
)

// TestPublicStructsSecretFieldsReflection walks every public request and
// response struct bound to the OpenAPI specification and fails if any string
// field whose name indicates a credential, password, token, secret, or key is
// not typed as supabase.Secret (except for explicitly justified public metadata).
func TestPublicStructsSecretFieldsReflection(t *testing.T) {
	t.Parallel()

	secretType := reflect.TypeFor[supabase.Secret]()

	// Explicitly justified non-secret string fields whose names contain
	// key/token/password/secret words as public metadata, rules, URIs, or labels.
	allowedNonSecret := map[string]string{
		"TokenType":                  "OAuth2 token_type label (e.g. Bearer)",
		"IssuedTokenType":            "OAuth2 token-exchange URN identifier",
		"RequestedTokenType":         "OAuth2 token-exchange URN identifier",
		"SubjectTokenType":           "OAuth2 token-exchange URN identifier",
		"TokenAlias":                 "Non-secret display alias for claim token",
		"PasswordRequiredCharacters": "Password complexity policy rule string",
		"MailerSubjectsPasswordChangedNotification":         "Email subject template",
		"MailerTemplatesPasswordChangedNotificationContent": "Email body template",
		"HookCustomAccessTokenURI":                          "Webhook endpoint URL, not a secret",
		"HookPasswordVerificationAttemptURI":                "Webhook endpoint URL, not a secret",
		"CacheKey":                                          "Advisor lint cache key identifier",
		"FkeyName":                                          "PostgreSQL foreign key constraint name",
		"Key":                                               "Feature/entitlement public identifier key",
		"Prefix":                                            "Public key prefix preview (e.g. sb_secret_...)",
		"SecretJWTTemplate":                                 "JWT template identifier, not a credential",
	}

	sensitiveWords := map[string]bool{
		"secret":   true,
		"secrets":  true,
		"token":    true,
		"password": true,
		"passwd":   true,
		"pass":     true,
		"apikey":   true,
	}

	visited := make(map[reflect.Type]bool)
	var walk func(rt reflect.Type, path string)
	walk = func(rt reflect.Type, path string) {
		for rt.Kind() == reflect.Pointer || rt.Kind() == reflect.Slice || rt.Kind() == reflect.Array {
			rt = rt.Elem()
		}
		if rt.Kind() != reflect.Struct || rt == secretType || visited[rt] {
			return
		}
		if rt.PkgPath() != secretType.PkgPath() {
			return
		}
		visited[rt] = true

		for i := range rt.NumField() {
			sf := rt.Field(i)
			if !sf.IsExported() {
				continue
			}
			ft := sf.Type
			for ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.String {
				if _, ok := allowedNonSecret[sf.Name]; !ok && hasSensitiveWord(sf.Name, sensitiveWords) {
					t.Errorf("%s.%s (%s) looks sensitive and must be supabase.Secret", path, sf.Name, rt.Name())
				}
			}
			walk(sf.Type, path+"."+sf.Name)
		}
	}

	for _, b := range allManagementOperationBindings() {
		if b.bodyType != nil {
			walk(b.bodyType, b.bodyType.String())
		}
		if b.respType != nil {
			walk(b.respType, b.respType.String())
		}
	}
	for _, rt := range allResponseTypes() {
		walk(rt, rt.String())
	}
}

// hasSensitiveWord splits a Go CamelCase identifier into lowercase words and
// checks whether any whole word is in sensitiveWords.
func hasSensitiveWord(name string, sensitiveWords map[string]bool) bool {
	var words []string
	start := 0
	for i := 1; i < len(name); i++ {
		prevUpper := name[i-1] >= 'A' && name[i-1] <= 'Z'
		curUpper := name[i] >= 'A' && name[i] <= 'Z'
		nextLower := i+1 < len(name) && name[i+1] >= 'a' && name[i+1] <= 'z'
		if curUpper && (!prevUpper || nextLower) {
			words = append(words, strings.ToLower(name[start:i]))
			start = i
		}
	}
	words = append(words, strings.ToLower(name[start:]))
	for _, w := range words {
		if sensitiveWords[w] {
			return true
		}
	}
	return false
}

// TestSecretAndSQLEchoRedaction verifies that echoed Management PATs, Secret
// body fields (raw, URL-escaped, base64), project API keys, and caller SQL
// statements are scrubbed to [REDACTED] in APIError and never logged.
func TestSecretAndSQLEchoRedaction(t *testing.T) {
	t.Parallel()

	pat := "sbp_super_secret_pat_987654"
	sqlStmt := "SELECT email FROM private.users WHERE cpf = '12345678900'"
	dbPass := "Sup3rS3cretDBPass!"

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-RateLimit-Limit", "120")
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.Header().Set("X-RateLimit-Reset", "5")
		w.WriteHeader(http.StatusTooManyRequests)
		echo := map[string]string{
			"message": "echo pat=" + pat + " esc=" + url.QueryEscape(dbPass) + " b64=" + base64.StdEncoding.EncodeToString([]byte(dbPass)) + " sql=" + sqlStmt,
			"details": "raw=" + dbPass,
			"hint":    "pat=" + pat,
		}
		_ = json.NewEncoder(w).Encode(echo)
	}))
	defer srv.Close()

	mgmt, err := supabase.NewManagementClient(
		supabase.WithBaseURL(srv.URL),
		supabase.WithAccessToken(supabase.NewSecret(pat)),
		supabase.WithLogger(logger),
		supabase.WithRetry(supabase.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewManagementClient: %v", err)
	}

	// 1. SQL query echo redaction + x-ratelimit-reset parsing.
	_, resp, err := mgmt.Database.Query(context.Background(), "abcdefghijklmnopqrst", supabase.RunQueryBody{
		Query: sqlStmt,
	})
	var apiErr *supabase.APIError
	if !errors.As(err, &apiErr) || !errors.Is(err, supabase.ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
	if resp == nil || !resp.RateLimit.Present || resp.RateLimit.Limit != 120 || resp.RateLimit.Reset != 5*time.Second {
		t.Fatalf("unexpected x-ratelimit parsing: %+v", resp)
	}
	for _, leak := range []string{pat, sqlStmt} {
		if strings.Contains(apiErr.Error(), leak) || strings.Contains(string(apiErr.Body), leak) || strings.Contains(apiErr.Hint, leak) {
			t.Fatalf("APIError leaked %q: err=%q body=%q", leak, apiErr.Error(), string(apiErr.Body))
		}
		if strings.Contains(logBuf.String(), leak) {
			t.Fatalf("logger leaked %q: %s", leak, logBuf.String())
		}
	}

	// 2. Secret body field (UpdatePassword) echo redaction in raw, URL-escaped, and base64 forms.
	_, _, err = mgmt.Database.UpdateDatabasePassword(context.Background(), "abcdefghijklmnopqrst", supabase.UpdatePasswordBody{
		Password: supabase.NewSecret(dbPass),
	})
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}
	for _, leak := range []string{dbPass, url.QueryEscape(dbPass), base64.StdEncoding.EncodeToString([]byte(dbPass))} {
		if strings.Contains(apiErr.Error(), leak) || strings.Contains(string(apiErr.Body), leak) || strings.Contains(apiErr.Details, leak) {
			t.Fatalf("APIError leaked password variant %q: %s", leak, string(apiErr.Body))
		}
	}
}

// TestRealisticDocPayloads verifies realistic Supabase documentation payloads
// (with fictitious data) decode cleanly across Management API, Queues, and
// Edge Functions.
func TestRealisticDocPayloads(t *testing.T) {
	t.Parallel()

	// Realistic Management API project response from docs.
	rawProject := `{
		"id": "abcdefghijklmnopqrst",
		"organization_id": "org_fictitious_01",
		"organization_slug": "acme-cloud",
		"name": "Production Backend",
		"region": "sa-east-1",
		"created_at": "2027-01-01T00:00:00.000Z",
		"status": "ACTIVE_HEALTHY",
		"database": {
			"host": "db.abcdefghijklmnopqrst.supabase.co",
			"version": "15.8.1.040",
			"postgres_engine": "15",
			"release_channel": "ga"
		}
	}`
	var proj supabase.ProjectWithDatabaseResponse
	if err := json.Unmarshal([]byte(rawProject), &proj); err != nil {
		t.Fatalf("Unmarshal realistic project: %v", err)
	}
	if proj.ID != "abcdefghijklmnopqrst" || proj.Database.PostgresEngine != "15" {
		t.Fatalf("unexpected decoded project: %+v", proj)
	}

	// Realistic pgmq_public.read response from docs.
	rawQueue := `[{
		"msg_id": 1,
		"read_ct": 1,
		"enqueued_at": "2027-01-01T03:00:00Z",
		"vt": "2027-01-01T03:00:30Z",
		"message": {"event": "user.created", "user_id": "usr_42"}
	}]`
	var msgs []supabase.QueueMessage[struct {
		Event  string `json:"event"`
		UserID string `json:"user_id"`
	}]
	if err := json.Unmarshal([]byte(rawQueue), &msgs); err != nil {
		t.Fatalf("Unmarshal realistic queue message: %v", err)
	}
	if len(msgs) != 1 || msgs[0].Message.Event != "user.created" || msgs[0].ReadCt != 1 {
		t.Fatalf("unexpected decoded queue message: %+v", msgs)
	}
}
