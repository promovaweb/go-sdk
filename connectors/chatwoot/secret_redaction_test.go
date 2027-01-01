package chatwoot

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
	"testing"
)

// TestEchoedCredentialsRedactedInErrors verifies that credentials echoed back
// by the server in HTTP error responses (Bearer, api_access_token, Basic,
// multipart/download, and request-body Secret fields) are scrubbed from Code,
// Message, Errors, RequestID, Header, Body, Error(), and slog output.
func TestEchoedCredentialsRedactedInErrors(t *testing.T) {
	t.Parallel()

	const rawToken = "tok+SEGREDO/9="
	const rawBodyPass = "pass+SEGREDO/8="
	qEsc := url.QueryEscape(rawToken)
	pEsc := url.PathEscape(rawToken)
	b64 := base64.StdEncoding.EncodeToString([]byte(rawToken))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-Id", "req-"+rawToken)
		w.WriteHeader(http.StatusUnauthorized)
		switch {
		case strings.Contains(r.URL.Path, "/inboxes"):
			_, _ = fmt.Fprintf(w, `{"code":"bad_%s","message":"body=%s auth=%s"}`, rawBodyPass, rawBodyPass, r.Header.Get("Authorization"))
		case r.Method == http.MethodPut && strings.Contains(r.URL.Path, "/profile"):
			_, _ = fmt.Fprintf(w, `{"code":"bad_pw","message":"pw=%s q=%s p=%s b64=%s","errors":[{"code":"e_%s","description":"d_%s","field":"f_%s"}]}`,
				rawBodyPass, qEsc, pEsc, b64, rawToken, rawToken, rawToken)
		case strings.Contains(r.URL.Path, "/platform/api/v1/users"):
			_, _ = fmt.Fprintf(w, `{"error":"bad_plat","message":"pw=%s tok=%s"}`, rawBodyPass, r.Header.Get(APIAccessTokenHeader))
		default:
			_, _ = fmt.Fprintf(w, `{"error":"bad %s %s","message":"raw=%s q=%s p=%s b64=%s"}`,
				r.Header.Get("Authorization"), r.Header.Get(APIAccessTokenHeader), rawToken, qEsc, pEsc, b64)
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

	// 1. BearerAuth echoed raw, URL-escaped, path-escaped, base64, and in Header.
	cBearer, err := NewClient(WithBaseURL(srv.URL), WithBearerToken(NewSecret(rawToken)))
	if err != nil {
		t.Fatalf("NewClient bearer: %v", err)
	}
	_, _, err = cBearer.Profile.Get(ctx)
	assertNoLeak("Profile.Get Bearer", err, "SEGREDO", rawToken, qEsc, pEsc, b64)

	// 2. APIKeyAuth (api_access_token) echoed.
	cKey, err := NewClient(WithBaseURL(srv.URL), WithAPIKey(NewSecret(rawToken)))
	if err != nil {
		t.Fatalf("NewClient apikey: %v", err)
	}
	_, _, err = cKey.Profile.Get(ctx)
	assertNoLeak("Profile.Get APIKey", err, "SEGREDO", rawToken)

	// 3. Body secrets in ProfileUpdate (including nested) and InboxCreate/Update.
	_, _, err = cBearer.Profile.Update(ctx, ProfileUpdate{
		Password: NewSecret(rawBodyPass),
		Profile:  &ProfileUpdate{CurrentPassword: NewSecret(rawBodyPass)},
	})
	assertNoLeak("Profile.Update", err, "SEGREDO", rawBodyPass, rawToken)

	_, _, err = cBearer.Inboxes.Create(ctx, 1, InboxCreate{
		Name: "Mail",
		Channel: &InboxChannelConfig{
			Type:           "email",
			SMTPPassword:   NewSecret(rawBodyPass),
			ProviderConfig: &InboxProviderConfig{APIKey: NewSecret(rawBodyPass)},
		},
	})
	assertNoLeak("Inboxes.Create", err, "SEGREDO", rawBodyPass, rawToken)

	// 4. Platform client create/update user password echoed.
	pc, err := NewPlatformClient(WithBaseURL(srv.URL), WithAPIKey(NewSecret(rawToken)))
	if err != nil {
		t.Fatalf("NewPlatformClient: %v", err)
	}
	_, _, err = pc.Users.Create(ctx, PlatformUserCreate{Name: "A", Email: "a@example.com", Password: NewSecret(rawBodyPass)})
	assertNoLeak("PlatformUsers.Create", err, "SEGREDO", rawBodyPass, rawToken)

	pw := NewSecret(rawBodyPass)
	_, _, err = pc.Users.Update(ctx, 1, PlatformUserUpdate{Password: &pw})
	assertNoLeak("PlatformUsers.Update", err, "SEGREDO", rawBodyPass, rawToken)

	// 5. Multipart upload and download error redaction.
	_, err = cBearer.transport.doMultipart(ctx, http.MethodPost, []string{"api", "v1", "accounts", "1", "conversations", "1", "messages"}, nil, []multipartFile{{fieldName: "attachments[]", attachment: Attachment{Filename: "a.txt", ContentType: "text/plain", Reader: strings.NewReader("hi")}}}, nil)
	assertNoLeak("doMultipart", err, "SEGREDO", rawToken)

	var dst bytes.Buffer
	_, err = cBearer.transport.doDownload(ctx, []string{"api", "v1", "accounts", "1", "reports"}, nil, "text/csv", &dst, 1024)
	assertNoLeak("doDownload", err, "SEGREDO", rawToken)
}

// TestExtractAuthSecretsAndShortCredentials covers Basic auth extraction,
// unchanged header skipping, short-secret exclusion (< 6 chars), and tie-break
// sorting in buildSecretReplacer.
func TestExtractAuthSecretsAndShortCredentials(t *testing.T) {
	t.Parallel()

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://example.com", nil)
	req.Header.Set("X-Keep", "unchanged")
	before := req.Header.Clone()
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("user:BasicPass123")))

	got := extractAuthSecrets(req, before)
	r := buildSecretReplacer(got)
	if r == nil {
		t.Fatal("expected non-nil replacer for Basic auth")
	}
	if out := r.Replace("echo BasicPass123"); strings.Contains(out, "BasicPass123") {
		t.Fatalf("Basic password not redacted: %s", out)
	}

	if buildSecretReplacer([]string{"", "12345"}) != nil {
		t.Fatal("expected nil replacer for secrets shorter than 6 bytes")
	}
	r2 := buildSecretReplacer([]string{"secretB", "secretA"})
	if out := r2.Replace("secretA secretB"); out != "[REDACTED] [REDACTED]" {
		t.Fatalf("Replace = %q", out)
	}
}

// TestPublicTypesUseSecretForSensitiveFields inspects every exported struct in
// package chatwoot and fails if any exported field whose name indicates a
// password, token, secret, or key is not typed as Secret or *Secret, unless
// listed with a specific justification.
func TestPublicTypesUseSecretForSensitiveFields(t *testing.T) {
	t.Parallel()

	exceptions := map[string]string{
		"Inbox.WebsiteToken":                   "Public Chatwoot web widget identifier embedded in browser HTML.",
		"Account.CacheKeys":                    "Public cache invalidation timestamps map returned by Chatwoot.",
		"AutomationRuleCondition.AttributeKey": "Public attribute name identifier in automation rules.",
		"FilterCondition.AttributeKey":         "Public attribute name identifier in contact/conversation filters.",
		"CustomAttribute.AttributeKey":         "Public custom attribute slug identifier.",
		"CustomAttributeCreate.AttributeKey":   "Public custom attribute slug identifier.",
		"CustomAttributeUpdate.AttributeKey":   "Public custom attribute slug identifier.",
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

	if !isSensitiveFieldName("SMTPPassword") || isSecretASTType(&ast.Ident{Name: "string"}) {
		t.Fatal("inversion check failed")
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
