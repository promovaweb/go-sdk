package hubspot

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
	"unicode"
)

// TestEchoedCredentialsRedactedInErrors verifies that credentials echoed back
// by the server in HTTP error responses (Bearer, APIKeyHeader, APIKeyQuery,
// Basic, OAuth2 refresh endpoint, raw, URL-escaped, and base64) are scrubbed
// from Code, Message, Errors, RequestID, Header, Body, Error(), and slog
// output.
func TestEchoedCredentialsRedactedInErrors(t *testing.T) {
	t.Parallel()

	const rawToken = "tok+SEGREDO/9="
	const rawSecret = "cli+SEGREDO/8="
	const rawRefresh = "ref+SEGREDO/7="
	qEsc := url.QueryEscape(rawToken)
	pEsc := url.PathEscape(rawToken)
	b64 := base64.StdEncoding.EncodeToString([]byte(rawToken))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth/v1/token":
			w.Header().Set("X-Request-Id", "req-"+rawSecret)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprintf(w, `{"error":"invalid_client","error_description":"bad secret %s refresh=%s"}`, rawSecret, rawRefresh)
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
	cBearer, _ := NewClient(WithBaseURL(srv.URL), WithAuth(BearerAuth(NewSecret(rawToken))), WithRetry(RetryPolicy{MaxAttempts: 1}))
	_, _, err := cBearer.Contacts.Get(ctx, "c1", ObjectGetParams{})
	assertNoLeak("BearerAuth", err, "SEGREDO", rawToken, qEsc, pEsc, b64)

	// 2. APIKeyHeader
	cHdr, _ := NewClient(WithBaseURL(srv.URL), WithAuth(APIKeyHeader("X-Api-Key", NewSecret(rawToken))), WithRetry(RetryPolicy{MaxAttempts: 1}))
	_, _, err = cHdr.Contacts.Get(ctx, "c1", ObjectGetParams{})
	assertNoLeak("APIKeyHeader", err, "SEGREDO", rawToken)

	// 3. APIKeyQuery
	cQry, _ := NewClient(WithBaseURL(srv.URL), WithAuth(APIKeyQuery("api_key", NewSecret(rawToken))), WithRetry(RetryPolicy{MaxAttempts: 1}))
	_, _, err = cQry.Contacts.Get(ctx, "c1", ObjectGetParams{})
	assertNoLeak("APIKeyQuery", err, "SEGREDO", rawToken)

	// 4. BasicAuth
	cBasic, _ := NewClient(WithBaseURL(srv.URL), WithAuth(BasicAuth("alice", NewSecret(rawToken))), WithRetry(RetryPolicy{MaxAttempts: 1}))
	_, _, err = cBasic.Contacts.Get(ctx, "c1", ObjectGetParams{})
	assertNoLeak("BasicAuth", err, "SEGREDO", rawToken)

	// 5. OAuth2 token endpoint
	ts, err := NewRefreshTokenSource(RefreshTokenConfig{
		TokenURL:     srv.URL + "/oauth/v1/token",
		ClientID:     "client1",
		ClientSecret: NewSecret(rawSecret),
		RefreshToken: NewSecret(rawRefresh),
	})
	if err != nil {
		t.Fatalf("NewRefreshTokenSource: %v", err)
	}
	_, err = ts.Token(ctx)
	assertNoLeak("OAuth2 Refresh", err, "SEGREDO", rawSecret, rawRefresh)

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
		case r.URL.Path == "/oauth/v1/token":
			n := tokenCalls.Add(1)
			_, _ = fmt.Fprintf(w, `{"access_token":"tok_%d_valid_secret","refresh_token":"ref_tok","token_type":"bearer","expires_in":3600}`, n)
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v3/objects/contacts/c_ok":
			getCalls.Add(1)
			if r.Header.Get("Authorization") == "Bearer tok_1_valid_secret" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"category":"EXPIRED_AUTHENTICATION","message":"stale token"}`))
				return
			}
			_, _ = w.Write([]byte(`{"id":"c_ok","properties":{"email":"ada@example.test"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v3/objects/contacts/c_always401":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"category":"INVALID_AUTHENTICATION","message":"still rejected"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/objects/contacts":
			postCalls.Add(1)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"category":"INVALID_AUTHENTICATION","message":"write rejected"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	ts, err := NewRefreshTokenSource(RefreshTokenConfig{
		TokenURL:     srv.URL + "/oauth/v1/token",
		ClientID:     "cid",
		ClientSecret: NewSecret("client_secret_value"),
		RefreshToken: NewSecret("refresh_token_value"),
		Now:          time.Now,
	})
	if err != nil {
		t.Fatalf("NewRefreshTokenSource: %v", err)
	}
	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(TokenAuth(ts)),
		WithRetry(RetryPolicy{MaxAttempts: 1}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()

	// 1. GET receives 401 with tok_1, invalidates cache, fetches tok_2, succeeds.
	obj, _, err := c.Contacts.Get(ctx, "c_ok", ObjectGetParams{})
	if err != nil || obj.ID != "c_ok" {
		t.Fatalf("GET after 401 refresh = (%+v, %v)", obj, err)
	}
	if getCalls.Load() != 2 || tokenCalls.Load() != 2 {
		t.Fatalf("getCalls=%d tokenCalls=%d, want 2, 2", getCalls.Load(), tokenCalls.Load())
	}

	// 2. GET always returning 401 retries only once and returns ErrUnauthorized.
	_, _, err = c.Contacts.Get(ctx, "c_always401", ObjectGetParams{})
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("always-401 GET = %v, want ErrUnauthorized", err)
	}

	// 3. POST returning 401 invalidates cache but NEVER retries automatically.
	tokensBeforePost := tokenCalls.Load()
	_, _, err = c.Contacts.Create(ctx, CreateObjectParams{
		Properties: NewProperties(map[string]string{"email": "ada@example.test"}),
	})
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("POST 401 = %v, want ErrUnauthorized", err)
	}
	if postCalls.Load() != 1 {
		t.Fatalf("postCalls = %d, want 1 (writes must not retry)", postCalls.Load())
	}
	tok, err := ts.Token(ctx)
	if err != nil || tok.AccessToken.IsZero() {
		t.Fatalf("ts.Token after POST 401 = (%v, %v)", tok, err)
	}
	if tokenCalls.Load() <= tokensBeforePost {
		t.Fatalf("expected fresh token fetch after POST 401 (before=%d, after=%d)", tokensBeforePost, tokenCalls.Load())
	}
}

// TestPublicTypesUseSecretForSensitiveFields inspects every exported struct in
// package hubspot and fails if any exported field whose name contains a
// sensitive whole word (password, passwd, secret, token, apikey, key,
// credential, signature) is not typed as Secret, *Secret, []Secret, or
// map[string]Secret, unless listed with a specific justification.
func TestPublicTypesUseSecretForSensitiveFields(t *testing.T) {
	t.Parallel()

	exceptions := map[string]string{
		"RefreshTokenConfig.TokenURL":       "Public OAuth 2.0 token endpoint URL, not a credential.",
		"RefreshTokenConfig.InitialToken":   "Composite Token struct whose AccessToken and RefreshToken fields are Secret.",
		"Token.TokenType":                   "Public OAuth token type label (such as 'bearer'), not a secret.",
		"OAuthTokenResult.TokenType":        "Public OAuth token type label (such as 'bearer'), not a secret.",
		"OAuthTokenResult.TokenUse":         "Public OAuth token usage classification, not a secret.",
		"AccessTokenInfo.TokenType":         "Public OAuth token type label ('access'), not a secret.",
		"AccessTokenInfo.SignedAccessToken": "Composite SignedAccessToken struct whose Signature and NewSignature fields are Secret.",
		"RefreshTokenInfo.TokenType":        "Public OAuth token type label ('refresh'), not a secret.",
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
							violations = append(violations, fmt.Sprintf("%s is not Secret/*Secret/[]Secret/map[string]Secret", key))
						}
					}
				}
			}
		}
	}
	if len(violations) > 0 {
		t.Fatalf("sensitive public fields not using Secret:\n%s", strings.Join(violations, "\n"))
	}

	// Inversion checks.
	if !isSensitiveFieldName("ClientSecret") || isSensitiveFieldName("SecretaryStatus") {
		t.Fatal("whole-word sensitivity check failed")
	}
	if isSecretASTType(&ast.Ident{Name: "string"}) || !isSecretASTType(&ast.ArrayType{Elt: &ast.Ident{Name: "Secret"}}) {
		t.Fatal("secret AST type check failed")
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
		_, _ = fmt.Fprintf(w, `{"access_token":"tok-%d-xxxx","refresh_token":"ref-1","token_type":"bearer","expires_in":3600}`, k)
	}))
	t.Cleanup(tokenSrv.Close)

	releaseSlow := make(chan struct{})
	slowArrived := make(chan struct{})
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer tok-1-xxxx" {
			if r.URL.Path == "/crm/v3/objects/contacts/lenta" {
				close(slowArrived)
				<-releaseSlow
			}
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"1"}`))
	}))
	t.Cleanup(apiSrv.Close)

	src, err := NewRefreshTokenSource(RefreshTokenConfig{
		TokenURL:     tokenSrv.URL,
		ClientID:     "client-id",
		ClientSecret: NewSecret("segredo-123"),
		RefreshToken: NewSecret("refresh-123"),
	})
	if err != nil {
		t.Fatalf("NewRefreshTokenSource: %v", err)
	}
	client, err := NewClient(
		WithBaseURL(apiSrv.URL),
		WithAuth(TokenAuth(src)),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	slowDone := make(chan error, 1)
	go func() {
		_, _, gerr := client.Contacts.Get(t.Context(), "lenta", ObjectGetParams{})
		slowDone <- gerr
	}()

	<-slowArrived
	if _, _, err := client.Contacts.Get(t.Context(), "rapida", ObjectGetParams{}); err != nil {
		t.Fatalf("fast Get: %v", err)
	}
	close(releaseSlow)
	if err := <-slowDone; err != nil {
		t.Fatalf("slow Get: %v", err)
	}
	if _, _, err := client.Contacts.Get(t.Context(), "x", ObjectGetParams{}); err != nil {
		t.Fatalf("follow-up Get: %v", err)
	}

	mu.Lock()
	got := tokenRequests
	mu.Unlock()
	if got != 2 {
		t.Fatalf("token requests = %d, want 2 (fresh token was evicted by stale 401)", got)
	}
}

// splitCamelWords splits a Go identifier into lowercase words on camelCase and
// acronym boundaries.
func splitCamelWords(ident string) []string {
	runes := []rune(ident)
	var words []string
	start := 0
	for i := 1; i < len(runes); i++ {
		prev := runes[i-1]
		curr := runes[i]
		nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
		if (unicode.IsLower(prev) && unicode.IsUpper(curr)) ||
			(unicode.IsUpper(prev) && unicode.IsUpper(curr) && nextLower) {
			words = append(words, strings.ToLower(string(runes[start:i])))
			start = i
		}
	}
	if start < len(runes) {
		words = append(words, strings.ToLower(string(runes[start:])))
	}
	return words
}

// isSensitiveFieldName reports whether a Go struct field name contains a
// whole word indicating a password, token, secret, key, credential, or
// signature.
func isSensitiveFieldName(name string) bool {
	for _, w := range splitCamelWords(name) {
		switch w {
		case "password", "passwd", "secret", "token", "apikey", "key", "credential", "signature":
			return true
		}
	}
	return false
}

// isSecretASTType reports whether expr is Secret, *Secret, []Secret, or
// map[string]Secret.
func isSecretASTType(expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return isSecretASTType(t.X)
	case *ast.ArrayType:
		return isSecretASTType(t.Elt)
	case *ast.MapType:
		return isSecretASTType(t.Value)
	case *ast.Ident:
		return t.Name == "Secret"
	default:
		return false
	}
}
