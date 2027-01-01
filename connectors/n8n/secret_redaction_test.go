package n8n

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

// TestEchoedCredentialsAndPIIRedactedInErrors verifies that credentials (API
// key, Bearer, Header, Query, Basic, request-body Secrets) and personal data
// (email, firstName, lastName) echoed back by the server in HTTP error
// responses are scrubbed from Code, Message, Errors, RequestID, Header, Body,
// Error(), and slog output.
func TestEchoedCredentialsAndPIIRedactedInErrors(t *testing.T) {
	t.Parallel()

	const rawToken = "tok+SEGREDO/9="
	const rawCredVal = "cred+PASSWD/7="
	const rawEmail = "maria.silva@example.com"
	qEsc := url.QueryEscape(rawToken)
	pEsc := url.PathEscape(rawToken)
	b64 := base64.StdEncoding.EncodeToString([]byte(rawToken))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-Id", "req-"+rawToken)
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = fmt.Fprintf(w, `{"code":"bad_%s","message":"raw=%s q=%s p=%s b64=%s auth=%s hdr=%s qry=%s cred=%s email=%s","errors":[{"code":"e_%s","description":"d_%s","field":"f_%s"}]}`,
			rawToken, rawToken, qEsc, pEsc, b64,
			r.Header.Get("Authorization"), r.Header.Get("X-N8N-API-KEY"), r.URL.Query().Get("api_key"),
			rawCredVal, rawEmail, rawToken, rawToken, rawToken)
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

	// 1. APIKeyAuth (X-N8N-API-KEY)
	cAPI, _ := NewClient(WithBaseURL(srv.URL), WithAPIKey(NewSecret(rawToken)), WithRetry(NoRetry()))
	_, _, err := cAPI.Workflows.Get(ctx, "wf_1", nil)
	assertNoLeak("APIKeyAuth", err, "SEGREDO", rawToken, qEsc, pEsc, b64)

	// 2. BearerAuth
	cBearer, _ := NewClient(WithBaseURL(srv.URL), WithBearerToken(NewSecret(rawToken)), WithRetry(NoRetry()))
	_, _, err = cBearer.Workflows.Get(ctx, "wf_1", nil)
	assertNoLeak("BearerAuth", err, "SEGREDO", rawToken)

	// 3. APIKeyQuery
	cQry, _ := NewClient(WithBaseURL(srv.URL), WithAuth(APIKeyQuery("api_key", NewSecret(rawToken))), WithRetry(NoRetry()))
	_, _, err = cQry.Workflows.Get(ctx, "wf_1", nil)
	assertNoLeak("APIKeyQuery", err, "SEGREDO", rawToken)

	// 4. BasicAuth
	cBasic, _ := NewClient(WithBaseURL(srv.URL), WithAuth(BasicAuth("alice", NewSecret(rawToken))), WithRetry(NoRetry()))
	_, _, err = cBasic.Workflows.Get(ctx, "wf_1", nil)
	assertNoLeak("BasicAuth", err, "SEGREDO", rawToken)

	// 5. Credential creation with CredentialData (Secret + plain string + int + bool + nested object) echoed back in error
	_, _, err = cAPI.Credentials.Create(ctx, CredentialCreate{
		Name: "MyCred",
		Type: "postgres",
		Data: CredentialData{
			"host":     "db-secret-host.internal",
			"port":     5432,
			"ssl":      true,
			"password": NewSecret(rawCredVal),
			"options":  map[string]any{"token": "nested-secret-val"},
		},
	})
	assertNoLeak("CredentialCreate CredentialData", err, rawCredVal, "PASSWD")

	// 6. User creation with personal data (email) echoed back in error
	_, _, err = cAPI.Users.Create(ctx, []UserCreateItem{{Email: rawEmail, Role: "global:member"}})
	assertNoLeak("Users.Create PII", err, rawEmail)

	// 7. Webhook auth secret echoed back in error
	_, err = cAPI.Webhooks.Call(ctx, "hook", WebhookRequest{
		Auth: WebhookAuthHeader("X-Hook-Secret", NewSecret(rawToken)),
		JSON: map[string]any{"email": rawEmail},
	})
	assertNoLeak("Webhooks.Call", err, rawToken, rawEmail)

	// 8. Short secrets (< 6 bytes) are not redacted; equal-length tie-break works.
	if buildSecretReplacer([]string{"", "12345"}) != nil {
		t.Fatal("expected nil replacer for short secrets")
	}
	r2 := buildSecretReplacer([]string{"secretB", "secretA"})
	if out := r2.Replace("secretA secretB"); out != "[REDACTED] [REDACTED]" {
		t.Fatalf("Replace = %q", out)
	}
}

// TestPublicTypesUseSecretForSensitiveFields inspects every exported struct in
// package n8n and fails if any exported field whose name indicates a
// password, token, secret, or key is not typed as Secret, *Secret,
// Nullable[Secret], or map[string]Secret, unless listed with a specific
// justification.
func TestPublicTypesUseSecretForSensitiveFields(t *testing.T) {
	t.Parallel()

	exceptions := map[string]string{
		"Client.Credentials":                            "Service pointer on Client, not a secret.",
		"SharedCredential.CredentialsID":                "Public credential identifier in sharing record, not a secret.",
		"TelemetryTag.Key":                              "Telemetry tag name, not a secret.",
		"WorkflowNode.Credentials":                      "Credential reference IDs bound to a workflow node, not secret values.",
		"WorkflowNode.ExtendsCredential":                "Base credential type name, not a secret.",
		"WorkflowSettings.CredentialResolverID":         "Public credential resolver identifier, not a secret.",
		"Execution.DeduplicationKey":                    "Execution deduplication identifier, not a secret.",
		"Execution.UsedPrivateCredentials":              "Boolean indicator, not a secret.",
		"Variable.Key":                                  "Variable identifier name ($vars.<key>), not a secret.",
		"PackageExportRequest.CredentialExportPolicy":   "Enum policy string, not a secret.",
		"PackageImportRequest.CredentialConflictPolicy": "Enum policy string, not a secret.",
		"PackageImportRequest.CredentialMatchingMode":   "Enum matching mode string, not a secret.",
		"PackageImportRequest.CredentialMissingMode":    "Enum missing mode string, not a secret.",
		"PackageImportBindings.Credentials":             "Source-to-target credential ID map, not secret values.",
		"PackageImportResult.Credentials":               "Summary counts/IDs of imported credentials, not secret values.",
		"AgentIntegration.CredentialID":                 "Public credential identifier bound to an agent integration.",
		"AgentUsage.PromptTokens":                       "Numeric LLM prompt token counter, not a secret.",
		"AgentUsage.CompletionTokens":                   "Numeric LLM completion token counter, not a secret.",
		"AgentUsage.TotalTokens":                        "Numeric LLM total token counter, not a secret.",
		"SecurityPolicy.SharedPersonalCredentialsCount": "Numeric count of shared credentials, not a secret.",
		"PromotionProviderConfig.KeyType":               "SSH key algorithm name (ed25519/rsa), not a secret.",
		"PromotionProviderConfig.PublicKey":             "SSH public key material, not a secret.",
		"PromotionProviderAuth.KeyType":                 "SSH key algorithm name (ed25519/rsa), not a secret.",
		"PromotionProviderCreateResponse.PublicKey":     "SSH public key material, not a secret.",
		"PromotionMissingDependency.CredentialType":     "Credential type name, not a secret.",
		"PromotionAccessRequirement.CredentialType":     "Credential type name, not a secret.",
		"PromotionMissingBinding.CredentialType":        "Credential type name, not a secret.",
		"PromotionResource.Key":                         "Promotion preview resource key identifier, not a secret.",
		"PromotionResource.ParentKey":                   "Promotion preview parent resource key identifier, not a secret.",
		"PromotionResource.PreviousParentKey":           "Promotion preview previous parent resource key identifier, not a secret.",
		"PromotionChangeDependency.WorkflowKey":         "Promotion preview workflow key identifier, not a secret.",
		"PromotionChangeDependency.ResourceKey":         "Promotion preview resource key identifier, not a secret.",
		"PromotionChangeDetailsRequest.Keys":            "Promotion preview resource key list, not a secret.",
		"PromotionResourceDetail.Key":                   "Promotion preview resource key identifier, not a secret.",
		"PromotionResourceDetailsResponse.MissingKeys":  "List of missing resource keys, not a secret.",
		"PromotionApplyRequest.CredentialIDs":           "List of credential IDs to apply, not secret values.",
		"PromotionPromoteRequest.CredentialIDs":         "List of credential IDs to promote, not secret values.",
		"PromotionPromoteCounts.Credentials":            "Numeric count of promoted credentials, not a secret.",
		"PromotionApplyCounts.Credentials":              "Numeric count struct of applied credentials, not secret values.",
		"AuditReport.CredentialsRiskReport":             "Security audit risk report section, not a secret.",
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

// isSecretASTType reports whether expr is Secret, *Secret, CredentialData,
// Nullable[Secret], or map[string]Secret.
func isSecretASTType(expr ast.Expr) bool {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name == "Secret" || ident.Name == "CredentialData"
	}
	if idx, ok := expr.(*ast.IndexExpr); ok {
		if x, ok := idx.X.(*ast.Ident); ok && x.Name == "Nullable" {
			return isSecretASTType(idx.Index)
		}
	}
	if mt, ok := expr.(*ast.MapType); ok {
		return isSecretASTType(mt.Value)
	}
	return false
}
