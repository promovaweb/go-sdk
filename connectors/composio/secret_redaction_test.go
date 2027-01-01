package composio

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
	"path/filepath"
	"strings"
	"testing"
)

// TestEchoedCredentialsAndPIIRedactedInErrors verifies that API keys, custom
// auth credentials, request-body [Secret] fields, and personal data (email)
// echoed back by the server in HTTP errors or HTTP-200 tool execution errors
// are scrubbed from Code, Message, Errors, RequestID, Header, Body, Error(),
// and slog output.
func TestEchoedCredentialsAndPIIRedactedInErrors(t *testing.T) {
	t.Parallel()

	const rawToken = "tok+SEGREDO/9="
	const bodySecret = "sec_body_987654"
	const piiEmail = "maria.silva@exemplo.com"
	qEsc := url.QueryEscape(rawToken)
	pEsc := url.PathEscape(rawToken)
	b64 := base64.StdEncoding.EncodeToString([]byte(rawToken))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3.1/tools/execute/DEMO_SECRET_ECHO" {
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprintf(w, `{"successful":false,"error":"failed with %s and %s","log_id":"log_%s","data":{"echo":"%s"}}`,
				rawToken, piiEmail, rawToken, rawToken)
			return
		}
		w.Header().Set("X-Request-Id", "req-"+rawToken)
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = fmt.Fprintf(w, `{"code":"bad_%s","message":"raw=%s q=%s p=%s b64=%s body=%s email=%s","errors":[{"code":"e_%s","description":"d_%s","field":"f_%s"}]}`,
			rawToken, rawToken, qEsc, pEsc, b64, bodySecret, piiEmail, rawToken, bodySecret, piiEmail)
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
		var toolErr *ToolExecutionError
		if errors.As(gotErr, &toolErr) {
			dump += " " + string(toolErr.Data)
		}
		for _, secret := range forbidden {
			if strings.Contains(dump, secret) {
				t.Fatalf("%s: leaked %q in error/log: %s", name, secret, dump)
			}
		}
	}

	ctx := t.Context()

	// 1. x-api-key echoed in HTTP error.
	cAPI, _ := NewClient(WithBaseURL(srv.URL), WithAPIKey(NewSecret(rawToken)), WithRetry(NoRetry()))
	_, _, err := cAPI.Tools.Enum(ctx)
	assertNoLeak("WithAPIKey", err, "SEGREDO", rawToken, qEsc, pEsc, b64)

	// 2. x-org-api-key echoed in HTTP error.
	cOrg, _ := NewClient(WithBaseURL(srv.URL), WithOrgAPIKey(NewSecret(rawToken)), WithRetry(NoRetry()))
	_, _, err = cOrg.Projects.ListOwned(ctx, nil)
	assertNoLeak("WithOrgAPIKey", err, "SEGREDO", rawToken)

	// 3. x-user-api-key echoed in HTTP error.
	cUser, _ := NewClient(WithBaseURL(srv.URL), WithUserAPIKey(NewSecret(rawToken)), WithRetry(NoRetry()))
	_, _, err = cUser.Auth.SessionInfo(ctx)
	assertNoLeak("WithUserAPIKey", err, "SEGREDO", rawToken)

	// 4. Custom Basic + Query auth echoed in HTTP error.
	cCustom, _ := NewClient(WithBaseURL(srv.URL), WithAuth(AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		req.SetBasicAuth("alice", rawToken)
		q := req.URL.Query()
		q.Set("k", rawToken)
		req.URL.RawQuery = q.Encode()
		return nil
	})), WithRetry(NoRetry()))
	_, _, err = cCustom.Tools.Enum(ctx)
	assertNoLeak("CustomBasicQuery", err, "SEGREDO", rawToken)

	// 5. Request body Secret + PII email echoed in HTTP error.
	type bodyWithSecretAndPII struct {
		ClientSecret Secret `json:"client_secret,omitzero"`
		Email        string `json:"email,omitzero"`
	}
	_, err = cAPI.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "test"},
		auth:         authAPIKey,
		body: bodyWithSecretAndPII{
			ClientSecret: NewSecret(bodySecret),
			Email:        piiEmail,
		},
	}, nil)
	assertNoLeak("BodySecretAndPII", err, bodySecret, piiEmail, rawToken)

	// 6. ToolExecutionError (HTTP 200 with successful=false) redacts echoed key & PII.
	_, _, err = cAPI.Tools.Execute(ctx, "DEMO_SECRET_ECHO", ToolExecuteRequest{
		Arguments: json.RawMessage(`{"x":1}`),
		Text:      "test",
	})
	assertNoLeak("ToolExecutionError", err, "SEGREDO", rawToken)

	// 7. Short secrets (< 6 bytes) are not redacted; equal-length tie-break works.
	if buildSecretReplacer([]string{"", "12345"}) != nil {
		t.Fatal("expected nil replacer for short secrets")
	}
	r2 := buildSecretReplacer([]string{"secretB", "secretA"})
	if out := r2.Replace("secretA secretB"); out != "[REDACTED] [REDACTED]" {
		t.Fatalf("Replace = %q", out)
	}
}

// TestPublicTypesUseSecretForSensitiveFields inspects every exported struct in
// package composio and fails if any exported field
// whose name indicates a password, token, secret, or API key is not typed as
// Secret, unless listed with a specific justification.
func TestPublicTypesUseSecretForSensitiveFields(t *testing.T) {
	t.Parallel()

	exceptions := map[string]string{
		"SessionInfoResponse.APIKey":                               "Struct wrapping API key metadata; inner Key field is Secret.",
		"ConnectLinkRequestConnectionData.ExtraTokenData":          "Opaque metadata JSON object.",
		"ConnectLinkRequestConnectionData.TokenType":               "Public OAuth token type string (for example, Bearer), not a secret.",
		"ConnectedAccountUpdateRequestStateVal.APIKeyPrefix":       "Public non-sensitive API key prefix.",
		"CustomToolkitCreateRequestAuthSchemesItem.APIKeyField":    "Field name descriptor for custom toolkit API key configuration, not a secret.",
		"CustomToolkitUpdateRequest.APIKeyField":                   "Field name descriptor for custom toolkit API key configuration, not a secret.",
		"ProjectCreateRequest.APIKeyAllowedIPs":                    "IP allowlist metadata for a project API key.",
		"ProjectCreateRequest.APIKeyPermissions":                   "Permission scope list for a project API key.",
		"ProjectKeyRegenResponse.APIKey":                           "Struct wrapping regenerated API key; inner Key field is Secret.",
		"RouterProxyRequestCustomConnectionDataVal.ExtraTokenData": "Opaque metadata JSON object.",
		"RouterProxyRequestCustomConnectionDataVal.TokenType":      "Public OAuth token type string.",
		"ToolkitProviderDetails.TokenURL":                          "Public OAuth token endpoint URL, not a credential.",
	}

	dirs := []string{"."}
	fset := token.NewFileSet()
	var violations []string

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("ReadDir(%s): %v", dir, err)
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				continue
			}
			fullPath := filepath.Join(dir, entry.Name())
			file, parseErr := parser.ParseFile(fset, fullPath, nil, 0)
			if parseErr != nil {
				t.Fatalf("ParseFile(%s): %v", fullPath, parseErr)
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
							if isSecretExpr(field.Type) {
								continue
							}
							key := ts.Name.Name + "." + name.Name
							if _, allowed := exceptions[key]; allowed {
								continue
							}
							// Non-string metadata flags/slices/structs (e.g. *bool, int64, float64) are not string secrets.
							if isNonSecretPrimitiveExpr(field.Type) {
								continue
							}
							violations = append(violations, fmt.Sprintf("%s (%s): field %s has non-Secret type", fullPath, ts.Name.Name, name.Name))
						}
					}
				}
			}
		}
	}

	if len(violations) > 0 {
		t.Fatalf("sensitive exported fields not typed as Secret:\n%s", strings.Join(violations, "\n"))
	}
}

// isSensitiveFieldName reports whether a PascalCase field name contains a whole
// sensitive word (password, secret, token, apikey, privatekey).
func isSensitiveFieldName(name string) bool {
	words := splitCamelWords(name)
	for i, w := range words {
		switch w {
		case "password", "secret", "token", "passwd":
			return true
		case "key":
			if i > 0 && (words[i-1] == "api" || words[i-1] == "private" || words[i-1] == "signing" || words[i-1] == "auth") {
				return true
			}
		}
	}
	return false
}

// splitCamelWords splits a Go PascalCase identifier into lowercase words.
func splitCamelWords(s string) []string {
	var words []string
	start := 0
	for i := 1; i < len(s); i++ {
		prevUpper := s[i-1] >= 'A' && s[i-1] <= 'Z'
		currUpper := s[i] >= 'A' && s[i] <= 'Z'
		nextLower := i+1 < len(s) && s[i+1] >= 'a' && s[i+1] <= 'z'
		if (!prevUpper && currUpper) || (prevUpper && currUpper && nextLower) {
			words = append(words, strings.ToLower(s[start:i]))
			start = i
		}
	}
	words = append(words, strings.ToLower(s[start:]))
	return words
}

// isSecretExpr reports whether expr is Secret, *Secret, composio.Secret,
// []Secret, or map[string]Secret.
func isSecretExpr(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name == "Secret"
	case *ast.SelectorExpr:
		return e.Sel.Name == "Secret"
	case *ast.StarExpr:
		return isSecretExpr(e.X)
	case *ast.ArrayType:
		return isSecretExpr(e.Elt)
	case *ast.MapType:
		return isSecretExpr(e.Value)
	default:
		return false
	}
}

// isNonSecretPrimitiveExpr reports whether expr is a boolean or numeric type
// that cannot hold a string credential.
func isNonSecretPrimitiveExpr(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name == "bool" || e.Name == "int" || e.Name == "int64" || e.Name == "float64"
	case *ast.StarExpr:
		return isNonSecretPrimitiveExpr(e.X)
	default:
		return false
	}
}
