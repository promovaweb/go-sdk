package orkesio

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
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
	"testing"
)

// TestSecretUnmarshalJSONAndReveal verifies that Secret decodes JSON strings
// and null while keeping formatting, logging, and marshaling redacted.
func TestSecretUnmarshalJSONAndReveal(t *testing.T) {
	t.Parallel()

	var s Secret
	if err := json.Unmarshal([]byte(`"tok_real_123456"`), &s); err != nil {
		t.Fatalf("UnmarshalJSON string: %v", err)
	}
	if s.Reveal() != "tok_real_123456" {
		t.Fatalf("Reveal() = %q, want tok_real_123456", s.Reveal())
	}
	if got := fmt.Sprintf("%v %+v %#v", s, s, s); strings.Contains(got, "tok_real_123456") {
		t.Fatalf("Secret leaked on format: %s", got)
	}

	if err := json.Unmarshal([]byte(`""`), &s); err != nil || !s.IsZero() {
		t.Fatalf("UnmarshalJSON empty = (%v, zero=%v)", err, s.IsZero())
	}
	if err := json.Unmarshal([]byte(`null`), &s); err != nil || !s.IsZero() {
		t.Fatalf("UnmarshalJSON null = (%v, zero=%v)", err, s.IsZero())
	}
	if err := json.Unmarshal([]byte(`123`), &s); err == nil {
		t.Fatal("expected error for non-string JSON into Secret")
	}
}

// TestEchoedCredentialsRedactedInErrors verifies that credentials echoed back
// by the server in HTTP error responses (raw, URL-escaped, or base64-encoded)
// are scrubbed from Code, Message, Field, Errors, RequestID, Body, Error(),
// and slog output across REST, Admin, SSE, and request-body secrets.
func TestEchoedCredentialsRedactedInErrors(t *testing.T) {
	t.Parallel()

	const rawToken = "tok+SEGREDO/9="
	const rawAdmin = "adm+SEGREDO/8="
	const rawBodySecret = "body+SEGREDO/7="
	const rawProxyURL = "http://user:SEGREDO_PROXY@proxy.example.com:8080"

	qEsc := url.QueryEscape(rawToken)
	pEsc := url.PathEscape(rawToken)
	b64 := base64.StdEncoding.EncodeToString([]byte(rawToken))

	var receivedBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedBody = nil
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&receivedBody)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/inbox/status":
			w.Header().Set("X-Request-Id", "req-"+rawToken)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprintf(w, `{"code":"bad_%s","message":"raw=%s q=%s p=%s b64=%s","field":"f_%s","errors":[{"code":"e_%s","description":"d_%s","field":"ef_%s"}]}`,
				rawToken, rawToken, qEsc, pEsc, b64, rawToken, rawToken, rawToken, rawToken)
		case "/inbox/all":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprintf(w, `{"error":"bad_admin","message":"echo %s"}`, r.Header.Get("admintoken"))
		case "/events":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprintf(w, `{"error":"sse_denied","message":"echo %s"}`, r.Header.Get("token"))
		case "/integrations/chatwoot":
			if r.Header.Get("X-Test-OK") == "1" {
				_, _ = fmt.Fprintf(w, `{"enabled":true,"access_token":"%s"}`, receivedBody["access_token"])
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `{"error":"bad_cw","message":"echo %v"}`, receivedBody["access_token"])
		case "/inbox/group":
			if r.Header.Get("X-Test-OK") == "1" {
				_, _ = w.Write([]byte(`{"id":"g1"}`))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `{"error":"bad_grp","message":"echo %v"}`, receivedBody["token"])
		case "/inbox/proxy":
			if r.Header.Get("X-Test-OK") == "1" {
				_, _ = fmt.Fprintf(w, `{"url":"%v","fallback":"%v"}`, receivedBody["url"], rawProxyURL)
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `{"error":"bad_proxy","message":"echo %v"}`, receivedBody["url"])
		case "/messages/media":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `{"error":"bad_media","message":"echo %v"}`, receivedBody["openai_api_key"])
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithToken(NewSecret(rawToken)),
		WithInboxID("inb_1"),
		WithAdminToken(NewSecret(rawAdmin)),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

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

	// 1. Inbox token echoed raw, URL-escaped, path-escaped, and base64.
	_, _, err = c.Inbox.Status(ctx)
	assertNoLeak("Inbox.Status", err, "SEGREDO", rawToken, qEsc, pEsc, b64)

	// 2. Admin token echoed.
	_, _, err = c.Inboxes.List(ctx)
	assertNoLeak("Inboxes.List", err, "SEGREDO", rawAdmin)

	// 3. SSE GET /events echoed token.
	for _, streamErr := range c.Events.Stream(ctx, StreamOptions{}) {
		assertNoLeak("Events.Stream", streamErr, "SEGREDO", rawToken)
		break
	}

	// 4. Request body secrets arrive intact on 200 and are redacted on error.
	_, _, err = c.Chatwoot.Update(ctx, ChatwootConfig{Enabled: true, AccessToken: NewSecret(rawBodySecret)})
	assertNoLeak("Chatwoot.Update", err, "SEGREDO", rawBodySecret)
	if receivedBody["access_token"] != rawBodySecret {
		t.Fatalf("Chatwoot.Update sent %v, want %q", receivedBody["access_token"], rawBodySecret)
	}

	_, _, err = c.Inbox.JoinGroup(ctx, InboxGroupJoinParams{Token: NewSecret(rawBodySecret)})
	assertNoLeak("Inbox.JoinGroup", err, "SEGREDO", rawBodySecret)
	if receivedBody["token"] != rawBodySecret {
		t.Fatalf("Inbox.JoinGroup sent %v, want %q", receivedBody["token"], rawBodySecret)
	}

	pSecret := NewSecret(rawProxyURL)
	_, _, err = c.Proxy.Update(ctx, ProxyUpdateParams{URL: &pSecret})
	assertNoLeak("Proxy.Update", err, "SEGREDO_PROXY", rawProxyURL)
	if receivedBody["url"] != rawProxyURL {
		t.Fatalf("Proxy.Update sent %v, want %q", receivedBody["url"], rawProxyURL)
	}

	oai := NewSecret(rawBodySecret)
	_, _, err = c.Messages.DownloadMedia(ctx, DownloadMediaParams{MessageID: "m1", OpenAIAPIKey: &oai})
	assertNoLeak("Messages.DownloadMedia", err, "SEGREDO", rawBodySecret)
	if receivedBody["openai_api_key"] != rawBodySecret {
		t.Fatalf("DownloadMedia sent %v, want %q", receivedBody["openai_api_key"], rawBodySecret)
	}

	// Verify real values are also readable via Reveal() when returned by server.
	cOK, _ := NewClient(WithBaseURL(srv.URL), WithToken(NewSecret(rawToken)), WithInboxID("inb_1"), WithHeader("X-Test-OK", "1"))
	cw, _, err := cOK.Chatwoot.Update(ctx, ChatwootConfig{Enabled: true, AccessToken: NewSecret(rawBodySecret)})
	if err != nil || cw.AccessToken.Reveal() != rawBodySecret {
		t.Fatalf("Chatwoot.Update OK = (%v, %v)", cw.AccessToken.Reveal(), err)
	}
	px, _, err := cOK.Proxy.Update(ctx, ProxyUpdateParams{URL: &pSecret})
	if err != nil || px.URL.Reveal() != rawProxyURL || px.Fallback.Reveal() != rawProxyURL {
		t.Fatalf("Proxy.Update OK = (%q, %q, %v)", px.URL.Reveal(), px.Fallback.Reveal(), err)
	}
}

// TestShortCredentialsNotRedacted verifies that secrets shorter than
// minRedactedSecretLen (6 bytes) are not substituted, preventing corruption of
// ordinary error messages.
func TestShortCredentialsNotRedacted(t *testing.T) {
	t.Parallel()

	if r := buildSecretReplacer([]string{"", "12345"}); r != nil {
		t.Fatalf("expected nil replacer for short secrets, got %v", r)
	}
	// Tie-breaking sort order when two variants have equal length.
	r := buildSecretReplacer([]string{"secretB", "secretA"})
	if r == nil {
		t.Fatal("expected non-nil replacer")
	}
	if got := r.Replace("a=secretA b=secretB"); got != "a=[REDACTED] b=[REDACTED]" {
		t.Fatalf("Replace = %q", got)
	}
}

// TestPublicTypesUseSecretForSensitiveFields inspects every exported struct in
// package orkesio and fails if any exported field whose name indicates a
// password, token, secret, or key is not typed as Secret or *Secret, unless
// listed with a specific justification.
func TestPublicTypesUseSecretForSensitiveFields(t *testing.T) {
	t.Parallel()

	// Documented, per-field exceptions (never wildcards).
	exceptions := map[string]string{
		"InboxAccess.TokenLast4":                  "Display-only last 4 characters of a token, not a secret.",
		"WebhookUpdateParams.RotateSecret":        "Boolean flag requesting secret rotation, not a secret value.",
		"ServerWebhookSetParams.RotateSecret":     "Boolean flag requesting secret rotation, not a secret value.",
		"Message.PixKey":                          "Public Pix payment key shown to customers to pay a charge.",
		"Message.PixKeyType":                      "Public Pix key type enum (cpf, cnpj, phone, email, evp).",
		"SendPayment.PixKey":                      "Public Pix payment key shown to customers to pay a charge.",
		"SendPayment.PixKeyType":                  "Public Pix key type enum (cpf, cnpj, phone, email, evp).",
		"LeadFieldDefinition.Key":                 "Public CRM field slot identifier (field01..field20).",
		"InboxProfileUpdateParams.UsernameKey":    "WhatsApp @username contact PIN (4-6 chars shared with contacts).",
		"ChatwootIntegrationStatus.CredentialsOK": "Boolean health-check flag reporting whether Chatwoot credentials are valid, not a secret.",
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
						if !name.IsExported() {
							continue
						}
						if !isSensitiveFieldName(name.Name) {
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

	// Inversion check: prove a plain string token field would be flagged.
	if !isSensitiveFieldName("AccessToken") || isSecretASTType(&ast.Ident{Name: "string"}) {
		t.Fatal("inversion check failed for plain string AccessToken")
	}
}

// isSensitiveFieldName reports whether a Go struct field name suggests a
// password, token, secret, or API key.
func isSensitiveFieldName(name string) bool {
	lower := strings.ToLower(name)
	for _, kw := range []string{"password", "passwd", "secret", "token", "apikey", "key", "credential"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// isSecretASTType reports whether expr is Secret or *Secret.
func isSecretASTType(expr ast.Expr) bool {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == "Secret"
}
