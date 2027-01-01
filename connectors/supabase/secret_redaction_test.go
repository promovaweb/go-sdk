package supabase

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestEchoedCredentialsRedactedInErrors verifies that credentials echoed back
// by the server in HTTP error responses (Bearer, APIKeyHeader, APIKeyQuery,
// Basic, OAuth2 token endpoint Basic/body, raw, URL-escaped, and base64) are
// scrubbed from Code, Message, Errors, RequestID, Header, Body, Error(), and
// slog output.
func TestEchoedCredentialsRedactedInErrors(t *testing.T) {
	t.Parallel()

	const rawToken = "tok+SEGREDO/9="
	const rawSecret = "cli+SEGREDO/8="
	qEsc := url.QueryEscape(rawToken)
	pEsc := url.PathEscape(rawToken)
	b64 := base64.StdEncoding.EncodeToString([]byte(rawToken))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth/token":
			w.Header().Set("X-Request-Id", "req-"+rawSecret)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprintf(w, `{"error":"invalid_client","error_description":"bad secret %s auth=%s"}`, rawSecret, r.Header.Get("Authorization"))
		default:
			w.Header().Set("X-Request-Id", "req-"+rawToken)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprintf(w, `{"code":"bad_%s","message":"raw=%s q=%s p=%s b64=%s auth=%s hdr=%s qry=%s","errors":[{"code":"e_%s","description":"d_%s","field":"f_%s"}]}`,
				rawToken, rawToken, qEsc, pEsc, b64, r.Header.Get("Authorization"), r.Header.Get("X-Api-Key"), r.URL.Query().Get("api_key"), rawToken, rawToken, rawToken)
		}
	}))
	defer srv.Close()

	assertNoLeak := func(name string, gotErr error, forbidden ...string) {
		t.Helper()
		if gotErr == nil {
			t.Fatalf("%s: expected error, got nil", name)
		}
		var logBuf bytes.Buffer
		slog.New(slog.NewTextHandler(&logBuf, nil)).Error("fail", "err", gotErr)
		dump := fmt.Sprintf("%v %+v %#v", gotErr, gotErr, gotErr) + logBuf.String()
		var apiErr *APIError
		if errors.As(gotErr, &apiErr) {
			dump += " " + string(apiErr.Body)
		}
		for _, secret := range forbidden {
			if strings.Contains(dump, secret) {
				t.Fatalf("%s: leaked %q in error/log: %s", name, secret, dump)
			}
		}
	}

	ctx := context.Background()

	// 1. BearerAuth
	cBearer, _ := NewManagementClient(WithBaseURL(srv.URL), WithAuth(BearerAuth(NewSecret(rawToken))), WithRetry(RetryPolicy{MaxAttempts: 1}))
	_, _, err := cBearer.Projects.GetProject(ctx, "abcdefghijklmnopqrst")
	assertNoLeak("BearerAuth", err, "SEGREDO", rawToken, qEsc, pEsc, b64)

	// 2. APIKeyHeader
	cHdr, _ := NewManagementClient(WithBaseURL(srv.URL), WithAuth(APIKeyHeader("X-Api-Key", NewSecret(rawToken))), WithRetry(RetryPolicy{MaxAttempts: 1}))
	_, _, err = cHdr.Projects.GetProject(ctx, "abcdefghijklmnopqrst")
	assertNoLeak("APIKeyHeader", err, "SEGREDO", rawToken)

	// 3. APIKeyQuery
	cQry, _ := NewManagementClient(WithBaseURL(srv.URL), WithAuth(APIKeyQuery("api_key", NewSecret(rawToken))), WithRetry(RetryPolicy{MaxAttempts: 1}))
	_, _, err = cQry.Projects.GetProject(ctx, "abcdefghijklmnopqrst")
	assertNoLeak("APIKeyQuery", err, "SEGREDO", rawToken)

	// 4. BasicAuth
	cBasic, _ := NewManagementClient(WithBaseURL(srv.URL), WithAuth(BasicAuth("alice", NewSecret(rawToken))), WithRetry(RetryPolicy{MaxAttempts: 1}))
	_, _, err = cBasic.Projects.GetProject(ctx, "abcdefghijklmnopqrst")
	assertNoLeak("BasicAuth", err, "SEGREDO", rawToken)

	// 5. OAuth2 token endpoint (Basic and AuthInBody)
	tsBasic, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     srv.URL + "/oauth/token",
		ClientID:     "client1",
		ClientSecret: NewSecret(rawSecret),
	})
	if err != nil {
		t.Fatalf("ClientCredentials basic: %v", err)
	}
	_, err = tsBasic.Token(ctx)
	assertNoLeak("OAuth2 Basic", err, "SEGREDO", rawSecret)

	tsBody, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     srv.URL + "/oauth/token",
		ClientID:     "client1",
		ClientSecret: NewSecret(rawSecret),
		AuthInBody:   true,
	})
	if err != nil {
		t.Fatalf("ClientCredentials body: %v", err)
	}
	_, err = tsBody.Token(ctx)
	assertNoLeak("OAuth2 AuthInBody", err, "SEGREDO", rawSecret)

	// 6. Short secrets (< 6 bytes) are not redacted; equal-length tie-break works.
	if buildSecretReplacer([]string{"", "12345"}) != nil {
		t.Fatal("expected nil replacer for short secrets")
	}
	r2 := buildSecretReplacer([]string{"secretB", "secretA"})
	if out := r2.Replace("secretA secretB"); out != "[REDACTED] [REDACTED]" {
		t.Fatalf("Replace = %q", out)
	}
}

// TestOAuth2TokenInvalidatedOn401 verifies that HTTP 401 discards the cached
// OAuth 2.0 token, retries idempotent GET requests once with a freshly fetched
// token, stops on a second 401, and never retries write operations.
func TestOAuth2TokenInvalidatedOn401(t *testing.T) {
	t.Parallel()

	var tokenCalls atomic.Int32
	var getCalls atomic.Int32
	var postCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/oauth/token":
			n := tokenCalls.Add(1)
			_, _ = fmt.Fprintf(w, `{"access_token":"tok_%d_valid_secret","expires_in":3600}`, n)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/projects/c_ok":
			getCalls.Add(1)
			if r.Header.Get("Authorization") == "Bearer tok_1_valid_secret" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"code":"expired","message":"stale token"}`))
				return
			}
			_, _ = w.Write([]byte(`{"id":"c_ok","name":"Ada"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/projects/c_always401":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":"unauthorized","message":"still rejected"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/projects":
			postCalls.Add(1)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":"unauthorized","message":"write rejected"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	ts, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     srv.URL + "/oauth/token",
		ClientID:     "cid",
		ClientSecret: NewSecret("client_secret_value"),
		Now:          time.Now,
	})
	if err != nil {
		t.Fatalf("ClientCredentials: %v", err)
	}
	c, err := NewManagementClient(
		WithBaseURL(srv.URL),
		WithAuth(TokenAuth(ts)),
		WithRetry(RetryPolicy{MaxAttempts: 1}),
	)
	if err != nil {
		t.Fatalf("NewManagementClient: %v", err)
	}

	ctx := context.Background()

	// 1. GET receives 401 with tok_1, invalidates cache, fetches tok_2, succeeds.
	cust, _, err := c.Projects.GetProject(ctx, "c_ok")
	if err != nil || cust.ID != "c_ok" {
		t.Fatalf("GET after 401 refresh = (%+v, %v)", cust, err)
	}
	if getCalls.Load() != 2 || tokenCalls.Load() != 2 {
		t.Fatalf("getCalls=%d tokenCalls=%d, want 2, 2", getCalls.Load(), tokenCalls.Load())
	}

	// 2. GET always returning 401 retries only once and returns ErrUnauthorized.
	_, _, err = c.Projects.GetProject(ctx, "c_always401")
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("always-401 GET = %v, want ErrUnauthorized", err)
	}

	// 3. POST returning 401 invalidates cache but NEVER retries automatically.
	tokensBeforePost := tokenCalls.Load()
	_, _, err = c.Projects.CreateProject(ctx, CreateProjectBody{Name: "demo"})
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("POST 401 = %v, want ErrUnauthorized", err)
	}
	if postCalls.Load() != 1 {
		t.Fatalf("postCalls = %d, want 1 (writes must not retry)", postCalls.Load())
	}
	// Next token fetch proves cache was invalidated by the POST 401.
	tok, err := ts.Token(ctx)
	if err != nil || tok.AccessToken.IsZero() {
		t.Fatalf("ts.Token after POST 401 = (%v, %v)", tok, err)
	}
	if tokenCalls.Load() <= tokensBeforePost {
		t.Fatalf("expected fresh token fetch after POST 401 (before=%d, after=%d)", tokensBeforePost, tokenCalls.Load())
	}
}

// TestPublicTypesUseSecretForSensitiveFields inspects every exported struct in
// package supabase and fails if any exported field whose name indicates a
// password, token, secret, or key is not typed as Secret or *Secret, unless
// listed with a specific justification.
func TestPublicTypesUseSecretForSensitiveFields(t *testing.T) {
	t.Parallel()

	exceptions := map[string]string{
		"ClientCredentialsConfig.TokenURL":                                       "Public OAuth 2.0 token endpoint URL, not a credential.",
		"ManagementClient.Secrets":                                               "Service accessor (*SecretsService), not a credential value.",
		"APIKeyResponse.SecretJWTTemplate":                                       "Public JWT template identifier, not a credential.",
		"CreateAPIKeyBody.SecretJWTTemplate":                                     "Public JWT template identifier, not a credential.",
		"UpdateAPIKeyBody.SecretJWTTemplate":                                     "Public JWT template identifier, not a credential.",
		"CreateProjectClaimTokenResponse.TokenAlias":                             "Public display alias for claim token.",
		"ProjectClaimTokenResponse.TokenAlias":                                   "Public display alias for claim token.",
		"OAUTHTokenResponse.TokenType":                                           "Public OAuth 2.0 token_type label (Bearer).",
		"ProjectOAUTHTokenResponse.TokenType":                                    "Public OAuth 2.0 token_type label (Bearer).",
		"ProjectOAUTHTokenResponse.IssuedTokenType":                              "Public OAuth 2.0 token-exchange URN identifier.",
		"ProjectOAUTHTokenBody.RequestedTokenType":                               "Public OAuth 2.0 token-exchange URN identifier.",
		"ProjectOAUTHTokenBody.SubjectTokenType":                                 "Public OAuth 2.0 token-exchange URN identifier.",
		"AuthConfigResponse.HookCustomAccessTokenEnabled":                        "Boolean feature toggle, not a credential.",
		"AuthConfigResponse.HookCustomAccessTokenURI":                            "Webhook endpoint URL, not a credential.",
		"AuthConfigResponse.HookPasswordVerificationAttemptEnabled":              "Boolean feature toggle, not a credential.",
		"AuthConfigResponse.HookPasswordVerificationAttemptURI":                  "Webhook endpoint URL, not a credential.",
		"AuthConfigResponse.MailerNotificationsPasswordChangedEnabled":           "Boolean notification toggle, not a credential.",
		"AuthConfigResponse.MailerSubjectsPasswordChangedNotification":           "Email subject template, not a credential.",
		"AuthConfigResponse.MailerTemplatesPasswordChangedNotificationContent":   "Email body template, not a credential.",
		"AuthConfigResponse.PasswordHibpEnabled":                                 "Boolean HIBP check toggle, not a credential.",
		"AuthConfigResponse.PasswordMinLength":                                   "Numeric password policy minimum length.",
		"AuthConfigResponse.PasswordRequiredCharacters":                          "Password character policy rule string.",
		"AuthConfigResponse.RateLimitTokenRefresh":                               "Numeric rate-limit setting.",
		"AuthConfigResponse.RefreshTokenRotationEnabled":                         "Boolean rotation toggle.",
		"AuthConfigResponse.SecurityRefreshTokenReuseInterval":                   "Numeric reuse interval in seconds.",
		"AuthConfigResponse.SecurityUpdatePasswordRequireCurrentPassword":        "Boolean reauthentication policy toggle.",
		"AuthConfigResponse.SecurityUpdatePasswordRequireReauthentication":       "Boolean reauthentication policy toggle.",
		"UpdateAuthConfigBody.HookCustomAccessTokenEnabled":                      "Boolean feature toggle, not a credential.",
		"UpdateAuthConfigBody.HookCustomAccessTokenURI":                          "Webhook endpoint URL, not a credential.",
		"UpdateAuthConfigBody.HookPasswordVerificationAttemptEnabled":            "Boolean feature toggle, not a credential.",
		"UpdateAuthConfigBody.HookPasswordVerificationAttemptURI":                "Webhook endpoint URL, not a credential.",
		"UpdateAuthConfigBody.MailerNotificationsPasswordChangedEnabled":         "Boolean notification toggle, not a credential.",
		"UpdateAuthConfigBody.MailerSubjectsPasswordChangedNotification":         "Email subject template, not a credential.",
		"UpdateAuthConfigBody.MailerTemplatesPasswordChangedNotificationContent": "Email body template, not a credential.",
		"UpdateAuthConfigBody.PasswordHibpEnabled":                               "Boolean HIBP check toggle, not a credential.",
		"UpdateAuthConfigBody.PasswordMinLength":                                 "Numeric password policy minimum length.",
		"UpdateAuthConfigBody.PasswordRequiredCharacters":                        "Password character policy rule string.",
		"UpdateAuthConfigBody.RateLimitTokenRefresh":                             "Numeric rate-limit setting.",
		"UpdateAuthConfigBody.RefreshTokenRotationEnabled":                       "Boolean rotation toggle.",
		"UpdateAuthConfigBody.SecurityRefreshTokenReuseInterval":                 "Numeric reuse interval in seconds.",
		"UpdateAuthConfigBody.SecurityUpdatePasswordRequireCurrentPassword":      "Boolean reauthentication policy toggle.",
		"UpdateAuthConfigBody.SecurityUpdatePasswordRequireReauthentication":     "Boolean reauthentication policy toggle.",
	}

	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	var violations []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, parseErr := parser.ParseFile(fset, entry.Name(), nil, 0)
		if parseErr != nil {
			t.Fatalf("ParseFile(%s): %v", entry.Name(), parseErr)
		}
		for _, decl := range file.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || !ts.Name.IsExported() {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					continue
				}
				for _, field := range st.Fields.List {
					for _, name := range field.Names {
						if !name.IsExported() || !isSensitiveFieldName(name.Name) {
							continue
						}
						key := ts.Name.Name + "." + name.Name
						if exceptions[key] != "" {
							continue
						}
						if !isSecretASTType(field.Type) {
							violations = append(violations, fmt.Sprintf("%s is not Secret/*Secret", key))
						}
					}
				}
			}
		}
	}
	if len(violations) > 0 {
		t.Fatalf("sensitive public fields not using Secret:\n%s", strings.Join(violations, "\n"))
	}

	if !isSensitiveFieldName("ClientSecret") || isSecretASTType(&ast.Ident{Name: "string"}) {
		t.Fatal("inversion check failed")
	}
}

// TestOAuth2Stale401DoesNotEvictFreshToken proves that when two concurrent
// reads start with token 1, the faster one refreshes to token 2 on 401, and
// the slower one receives a delayed 401 for token 1 afterwards, the delayed
// 401 does not evict token 2 from the cache.
func TestOAuth2Stale401DoesNotEvictFreshToken(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	var tokenRequests int
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		tokenRequests++
		k := tokenRequests
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"access_token":"tok-%d-xxxx","token_type":"Bearer","expires_in":3600}`, k)
	}))
	t.Cleanup(tokenSrv.Close)

	releaseSlow := make(chan struct{})
	slowArrived := make(chan struct{})
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer tok-1-xxxx" {
			if r.URL.Path == "/v1/projects/lenta" {
				close(slowArrived)
				<-releaseSlow
			}
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"proj_1"}`))
	}))
	t.Cleanup(apiSrv.Close)

	src, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     tokenSrv.URL,
		ClientID:     "client-id",
		ClientSecret: NewSecret("segredo-123"),
	})
	if err != nil {
		t.Fatalf("ClientCredentials: %v", err)
	}
	client, err := NewManagementClient(
		WithBaseURL(apiSrv.URL),
		WithAuth(TokenAuth(src)),
	)
	if err != nil {
		t.Fatalf("NewManagementClient: %v", err)
	}

	slowDone := make(chan error, 1)
	go func() {
		_, _, gerr := client.Projects.GetProject(t.Context(), "lenta")
		slowDone <- gerr
	}()

	<-slowArrived
	if _, _, err := client.Projects.GetProject(t.Context(), "rapida"); err != nil {
		t.Fatalf("fast Get: %v", err)
	}
	close(releaseSlow)
	if err := <-slowDone; err != nil {
		t.Fatalf("slow Get: %v", err)
	}
	if _, _, err := client.Projects.GetProject(t.Context(), "rapida"); err != nil {
		t.Fatalf("follow-up Get: %v", err)
	}

	mu.Lock()
	got := tokenRequests
	mu.Unlock()
	if got != 2 {
		t.Fatalf("token requests = %d, want 2 (fresh token was evicted by stale 401)", got)
	}
}

// isSensitiveFieldName reports whether any whole CamelCase word in name
// suggests a password, token, secret, or API key.
func isSensitiveFieldName(name string) bool {
	sensitive := map[string]bool{
		"password":   true,
		"passwd":     true,
		"secret":     true,
		"secrets":    true,
		"token":      true,
		"apikey":     true,
		"credential": true,
	}
	start := 0
	for i := 1; i <= len(name); i++ {
		split := i == len(name)
		if !split {
			prevUpper := name[i-1] >= 'A' && name[i-1] <= 'Z'
			curUpper := name[i] >= 'A' && name[i] <= 'Z'
			nextLower := i+1 < len(name) && name[i+1] >= 'a' && name[i+1] <= 'z'
			split = curUpper && (!prevUpper || nextLower)
		}
		if split {
			if sensitive[strings.ToLower(name[start:i])] {
				return true
			}
			start = i
		}
	}
	return false
}

// isSecretASTType reports whether expr is Secret, *Secret, []Secret, or
// map[string]Secret.
func isSecretASTType(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.StarExpr:
		return isSecretASTType(e.X)
	case *ast.ArrayType:
		return isSecretASTType(e.Elt)
	case *ast.MapType:
		return isSecretASTType(e.Value)
	case *ast.Ident:
		return e.Name == "Secret"
	default:
		return false
	}
}
