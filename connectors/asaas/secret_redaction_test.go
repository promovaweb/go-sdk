package asaas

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
// by the server in HTTP error responses (access_token, multipart fiscal info,
// webhook authToken, download errors, raw, URL-escaped, and base64-encoded)
// are scrubbed from Code, Message, Errors, RequestID, Header, Body, Error(),
// and slog output.
func TestEchoedCredentialsRedactedInErrors(t *testing.T) {
	t.Parallel()

	const rawKey = "$aact_hmlg_tok+SEGREDO/9="
	const rawBodySecret = "wh_SEGREDO/8="
	const rawCertPass = "cert_SEGREDO/7="
	qEsc := url.QueryEscape(rawKey)
	pEsc := url.PathEscape(rawKey)
	b64 := base64.StdEncoding.EncodeToString([]byte(rawKey))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-Id", "req-"+rawKey)
		w.WriteHeader(http.StatusUnauthorized)
		switch {
		case strings.Contains(r.URL.Path, "/webhooks"):
			_, _ = fmt.Fprintf(w, `{"errors":[{"code":"bad_%s","description":"body=%s auth=%s"}]}`, rawBodySecret, rawBodySecret, r.Header.Get(AccessTokenHeader))
		case strings.Contains(r.URL.Path, "/fiscalInfo"):
			_, _ = fmt.Fprintf(w, `{"errors":[{"code":"bad_fiscal","description":"pw=%s auth=%s"}]}`, rawCertPass, r.Header.Get(AccessTokenHeader))
		default:
			_, _ = fmt.Fprintf(w, `{"code":"bad_%s","message":"raw=%s q=%s p=%s b64=%s","errors":[{"code":"e_%s","description":"d_%s","field":"f_%s"}]}`,
				rawKey, rawKey, qEsc, pEsc, b64, rawKey, rawKey, rawKey)
		}
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(APIKeyAuth(NewSecret(rawKey))),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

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

	// 1. Standard GET with echoed access_token (raw, URL-escaped, base64, Header).
	_, _, err = c.Customers.Get(ctx, "cus_1")
	assertNoLeak("Customers.Get", err, "SEGREDO", rawKey, qEsc, pEsc, b64)

	// 2. WebhookConfigCreate with AuthToken Secret echoed.
	_, _, err = c.Webhooks.Create(ctx, WebhookConfigCreate{
		Name:       "Hook",
		URL:        "https://example.com/hook",
		Email:      "dev@example.com",
		Enabled:    true,
		APIVersion: new(3),
		AuthToken:  NewSecret(rawBodySecret),
		SendType:   WebhookSendTypeSequentially,
		Events:     []WebhookEventType{WebhookEventPaymentReceived},
	})
	assertNoLeak("Webhooks.Create", err, "SEGREDO", rawBodySecret, rawKey)

	// 3. Multipart SaveFiscalInfo with CertificatePassword Secret echoed.
	_, _, err = c.FiscalInfo.Save(ctx, FiscalInfoSave{
		Email:               "fiscal@example.com",
		Password:            NewSecret(rawCertPass),
		AccessToken:         NewSecret(rawBodySecret),
		CertificatePassword: NewSecret(rawCertPass),
	})
	assertNoLeak("Invoices.SaveFiscalInfo", err, "SEGREDO", rawCertPass, rawKey)

	// 4. checkDownloadStatus redacts echoed access_token from resp.Request.
	dlReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v3/file", nil)
	dlReq.Header.Set(AccessTokenHeader, rawKey)
	dlResp := &http.Response{
		StatusCode: http.StatusUnauthorized,
		Header:     http.Header{"X-Request-Id": {"req-" + rawKey}},
		Body:       http.NoBody,
		Request:    dlReq,
	}
	err = checkDownloadStatus(dlResp, nil)
	assertNoLeak("checkDownloadStatus", err, "SEGREDO", rawKey)
}

// TestExtractAuthSecretsAndShortCredentials covers Bearer/Basic extraction,
// unchanged header skipping, short-secret exclusion (< 6 chars), and tie-break
// sorting in buildSecretReplacer.
func TestExtractAuthSecretsAndShortCredentials(t *testing.T) {
	t.Parallel()

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://example.com", nil)
	req.Header.Set("X-Keep", "unchanged")
	before := req.Header.Clone()
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("user:BasicPass123")))
	req.Header.Set("X-Bearer", "Bearer BearerTok123")

	got := extractAuthSecrets(req, before)
	r := buildSecretReplacer(got)
	if r == nil {
		t.Fatal("expected non-nil replacer")
	}
	if out := r.Replace("echo BasicPass123 BearerTok123"); strings.Contains(out, "BasicPass123") || strings.Contains(out, "BearerTok123") {
		t.Fatalf("auth secret not redacted: %s", out)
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
// package asaas and fails if any exported field whose name indicates a
// password, token, secret, or key is not typed as Secret or *Secret, unless
// listed with a specific justification.
func TestPublicTypesUseSecretForSensitiveFields(t *testing.T) {
	t.Parallel()

	exceptions := map[string]string{
		"Account.AccessToken":                                     "Struct wrapper (*AccountAccessToken) whose APIKey field is Secret.",
		"AccountCreate.AccessTokenConfig":                         "Struct configuring initial subaccount token name/expiration (no raw secret).",
		"AccountAccessTokenList.AccessTokens":                     "Slice of AccountAccessToken structs whose APIKey field is Secret.",
		"WebhookConfig.HasAuthToken":                              "Boolean flag indicating whether an auth token is configured, not a secret.",
		"FiscalInfo.PasswordSent":                                 "Boolean flag indicating whether a fiscal password was sent, not a secret.",
		"FiscalInfo.AccessTokenSent":                              "Boolean flag indicating whether a fiscal access token was sent, not a secret.",
		"FiscalInfoMunicipalOptions.AccessTokenHelp":              "Public help text explaining municipal access token configuration.",
		"CreditCardInfo.CreditCardToken":                          "Opaque Asaas card reference token returned by API (not PAN/CVV); masked in fmt/slog.",
		"CreditCardTokenizeResult.CreditCardToken":                "Opaque Asaas card reference token returned by tokenization (not PAN/CVV).",
		"InstallmentCreateWithCreditCard.CreditCardToken":         "Opaque Asaas card reference token used to charge a previously tokenized card.",
		"PaymentCreateWithCreditCard.CreditCardToken":             "Opaque Asaas card reference token used to charge a previously tokenized card.",
		"PaymentPayWithCreditCard.CreditCardToken":                "Opaque Asaas card reference token used to charge a previously tokenized card.",
		"PaymentPayWithCard.CardToken":                            "Opaque Asaas card reference token.",
		"SubscriptionCreateWithCreditCard.CreditCardToken":        "Opaque Asaas card reference token used to bill a previously tokenized card.",
		"SubscriptionUpdateCreditCard.CreditCardToken":            "Opaque Asaas card reference token.",
		"PixAddressKey.Key":                                       "Public Pix receiving key (CPF/CNPJ/email/phone/EVP).",
		"PixExternalKey.Key":                                      "Public Pix receiving key.",
		"PixStaticQRCodeCreate.AddressKey":                        "Public Pix receiving key for static QR code.",
		"PixQRCodeDecodeResult.PixKey":                            "Public Pix receiving key decoded from QR code payload.",
		"PixTransaction.AddressKey":                               "Public Pix receiving key.",
		"PixTransaction.AddressKeyType":                           "Public Pix key type enum.",
		"PixTransactionExternalAccount.AddressKey":                "Public Pix receiving key.",
		"PixTransactionExternalAccount.AddressKeyType":            "Public Pix key type enum.",
		"PixAutomaticImmediateQRCodeRequest.PixKey":               "Public Pix receiving key.",
		"PixRecurringExternalAccount.PixKey":                      "Public Pix receiving key.",
		"Transfer.PixAddressKey":                                  "Public Pix destination key.",
		"TransferCreate.PixAddressKey":                            "Public Pix destination key.",
		"TransferCreate.PixAddressKeyType":                        "Public Pix destination key type enum.",
		"TransferBankAccount.PixAddressKey":                       "Public Pix destination key.",
		"InvoiceEstimatedTaxInfo.IBPTKey":                         "Public IBPT tax lookup identifier.",
		"SubscriptionInvoiceTaxes.ReferencedInvoiceAccessKeyList": "Public NF-e 44-digit fiscal access keys.",
		"InvoiceTaxesInput.ReferencedInvoiceAccessKeyList":        "Public NF-e 44-digit fiscal access keys.",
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

	if !isSensitiveFieldName("AuthToken") || isSecretASTType(&ast.Ident{Name: "string"}) {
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
