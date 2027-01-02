package sdkmcp_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// TestUncertainOutcomeAndUpstreamRejection verifies uncertain_outcome
// classification (including untyped nil return), 4xx single-line masked
// rejection details, and secret masking across structured and prose inputs.
func TestUncertainOutcomeAndUpstreamRejection(t *testing.T) {
	t.Parallel()

	// Non-uncertain cases must return an untyped nil error interface.
	asErr := func() error { return sdkmcp.UncertainOutcomeError(nil, 200, "") }
	if asErr() != nil {
		t.Fatal("UncertainOutcomeError(nil, 200) returned non-nil error interface")
	}
	if err400 := sdkmcp.UncertainOutcomeError(errors.New("bad request"), 400, "check"); err400 != nil {
		t.Fatalf("400 should not be uncertain, got %v", err400)
	}

	netErr := sdkmcp.UncertainOutcomeError(context.DeadlineExceeded, 0, "Check the conversation first.")
	var netToolErr *sdkmcp.ToolError
	if !errors.As(netErr, &netToolErr) || netToolErr.Code != sdkmcp.CodeUncertainOutcome || netToolErr.Retryable {
		t.Fatalf("unexpected network uncertain error: %+v", netErr)
	}
	if netToolErr.Hint != "Check the conversation first." {
		t.Fatalf("unexpected hint: %q", netToolErr.Hint)
	}

	srvErr := sdkmcp.UncertainOutcomeError(nil, 503, "")
	var srvToolErr *sdkmcp.ToolError
	if !errors.As(srvErr, &srvToolErr) || srvToolErr.Code != sdkmcp.CodeUncertainOutcome || srvToolErr.Retryable || !strings.Contains(srvToolErr.Message, "HTTP 503") {
		t.Fatalf("unexpected 503 uncertain error: %+v", srvErr)
	}

	raw := "invalid CPF 123.456.789-09 and CNPJ 12.345.678/0001-99 bare 98765432100 other 123456789012 key $aact_prod_secret123 bearer tok_abc"
	masked := sdkmcp.MaskSensitiveText(raw)
	for _, forbidden := range []string{"123.456.789-09", "12.345.678/0001-99", "98765432100", "$aact_prod_secret123", "tok_abc"} {
		if strings.Contains(masked, forbidden) {
			t.Fatalf("masked text leaked %q: %s", forbidden, masked)
		}
	}
	if !strings.Contains(masked, "123456789012") {
		t.Fatalf("12-digit non-CPF/CNPJ number should be preserved: %s", masked)
	}

	if d := sdkmcp.UpstreamRejectionDetail(nil, 0); d != "" {
		t.Fatalf("expected empty detail, got %q", d)
	}
	detail := sdkmcp.UpstreamRejectionDetail([]string{"e1", "e2", "e3", "e4", "e5", "e6_dropped"}, 120)
	if !strings.HasPrefix(detail, "[untrusted upstream detail] ") || strings.Contains(detail, "e6_dropped") {
		t.Fatalf("unexpected UpstreamRejectionDetail: %q", detail)
	}

	cases := []struct {
		status    int
		wantCode  string
		retryable bool
	}{
		{400, sdkmcp.CodeUpstreamRejected, false},
		{401, sdkmcp.CodeUpstreamUnauthorized, false},
		{403, sdkmcp.CodeUpstreamForbidden, false},
		{404, sdkmcp.CodeNotFound, false},
		{429, sdkmcp.CodeRateLimited, true},
		{502, sdkmcp.CodeUpstreamError, false},
	}
	for _, tc := range cases {
		err := sdkmcp.UpstreamRejectionError(tc.status, "", "", "code_x: CPF 123.456.789-09 invalid")
		if err.Code != tc.wantCode || err.Retryable != tc.retryable {
			t.Fatalf("status %d: got code=%q retryable=%v", tc.status, err.Code, err.Retryable)
		}
		if strings.Contains(err.Message, "123.456.789-09") || !strings.Contains(err.Message, "***.456.789-**") {
			t.Fatalf("status %d: message did not mask CPF: %q", tc.status, err.Message)
		}
	}
}

// TestMaskSensitiveTextMatrix tests a Cartesian matrix of credential names
// (English, Portuguese, camelCase, snake_case, kebab-case) x separators x
// quotes (including spaced secrets) x JSON escape levels, URL userinfo,
// headers, JWTs, prefixes, and ordinary prose preservation.
func TestMaskSensitiveTextMatrix(t *testing.T) {
	t.Parallel()

	secret := "SEGREDO_UNICO_987"
	spacedSecret := "SEGREDO COM ESPACO 8"

	names := []string{
		"access_token", "clientSecret", "client_secret", "refreshToken",
		"webhook-secret", "x-auth-token", "privateKey", "accessKeyId",
		"api_key", "password", "token", "secret",
		"senha", "chave", "chave_api", "segredo",
	}
	separators := []string{":", ": ", "="}
	quoteStyles := []struct {
		name  string
		open  string
		close string
		val   string
	}{
		{"unquoted", "", "", secret},
		{"double_quoted", `"`, `"`, spacedSecret},
		{"single_quoted", `'`, `'`, spacedSecret},
	}

	// Matrix: name x separator x quote style.
	for _, key := range names {
		for _, sep := range separators {
			for _, q := range quoteStyles {
				in := fmt.Sprintf("%s%s%s%s%s", key, sep, q.open, q.val, q.close)
				got := sdkmcp.MaskSensitiveText(in)
				if strings.Contains(got, "SEGREDO") {
					t.Errorf("matrix leaked secret for (%s, %q, %s): %q -> %q", key, sep, q.name, in, got)
				}
			}
		}
	}

	// Matrix: JSON escape levels (0, 1, 2 levels of escaping) for every key.
	for _, key := range names {
		for _, esc := range []string{`"`, `\"`, `\\\"`} {
			in := fmt.Sprintf(`{%s%s%s:%s%s%s,%sok%s:%s1%s}`, esc, key, esc, esc, secret, esc, esc, esc, esc, esc)
			got := sdkmcp.MaskSensitiveText(in)
			if strings.Contains(got, secret) {
				t.Errorf("escaped JSON (%s, esc=%q) leaked secret: %q -> %q", key, esc, in, got)
			}
		}
	}

	// Additional structured cases: URL userinfo, Bearer/Basic, headers, JWT, prefixes, colon-prose.
	structured := []struct {
		in       string
		mustHide string
		mustKeep string
	}{
		{"https://user:SEGREDO@a.com/path", "SEGREDO", "https://[REDACTED]@a.com/path"},
		{"Authorization: Bearer eyJabc.SEGREDO", "SEGREDO", "Authorization: Bearer [REDACTED]"},
		{"Authorization: Basic U0VHUkVETzE6YQ==", "U0VHUkVETzE6YQ==", "Authorization: Basic [REDACTED]"},
		{"x-api-key SEGREDO9", "SEGREDO9", "x-api-key [REDACTED]"},
		{"https://a.com/?token=SEGREDO1&x=1", "SEGREDO1", "x=1"},
		{"$aact_hmlg_000SEGREDO", "SEGREDO", "[REDACTED_KEY]"},
		{"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0In0.c2VncmVkb19hc3NpbmF0dXJh", "c2VncmVkb19hc3NpbmF0dXJh", "[REDACTED_JWT]"},
		{"token: inválido ou expirado", "inválido", "token: [REDACTED]"},
		{"Cookie: session=SEGREDO_COOKIE", "SEGREDO_COOKIE", "Cookie: [REDACTED]"},
		{"password%3DSEGREDO_URL&ok=1", "SEGREDO_URL", "password%3D[REDACTED]&ok=1"},
		{"<token>SEGREDO_XML</token>", "SEGREDO_XML", "<token>[REDACTED]</token>"},
		{"[token] => SEGREDO_PHP", "SEGREDO_PHP", "[token] => [REDACTED]"},
	}
	for _, tc := range structured {
		got := sdkmcp.MaskSensitiveText(tc.in)
		if strings.Contains(got, tc.mustHide) {
			t.Errorf("MaskSensitiveText(%q) leaked %q -> %q", tc.in, tc.mustHide, got)
		}
		if tc.mustKeep != "" && !strings.Contains(got, tc.mustKeep) {
			t.Errorf("MaskSensitiveText(%q) = %q, expected %q", tc.in, got, tc.mustKeep)
		}
	}

	// Ordinary prose without ":" or "=" after the word must stay completely intact.
	prose := []string{
		"Token expirado, gere outro",
		"O campo password é obrigatório",
		"O token informado não existe",
		"secret inválido",
		"Password expired, please reset",
	}
	for _, sentence := range prose {
		if got := sdkmcp.MaskSensitiveText(sentence); got != sentence {
			t.Errorf("prose altered: %q -> %q", sentence, got)
		}
	}
}

// FuzzMaskSensitiveText guarantees that an arbitrary secret embedded across
// URL userinfo, nested/escaped JSON, quoted values, Authorization headers,
// English and Portuguese key-value pairs, JWTs, or known prefixes never leaks.
func FuzzMaskSensitiveText(f *testing.F) {
	f.Add("SEGREDO_ABC_12345")
	f.Add("tok9988776655")
	f.Add("MyPassWordXYZ987")
	f.Add("--------")

	f.Fuzz(func(t *testing.T, raw string) {
		var clean strings.Builder
		for _, r := range raw {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
				clean.WriteRune(r)
			}
		}
		secret := clean.String()
		if len(secret) < 8 {
			return
		}
		samples := []string{
			fmt.Sprintf("https://user:%s@example.com/api", secret),
			fmt.Sprintf("Authorization: Bearer %s", secret),
			fmt.Sprintf("Authorization: Basic %s", secret),
			fmt.Sprintf(`{"clientSecret":"%s"}`, secret),
			fmt.Sprintf(`{\"access_token\":\"%s\"}`, secret),
			fmt.Sprintf(`{\\\"refreshToken\\\":\\\"%s\\\"}`, secret),
			fmt.Sprintf(`"password": "pre\"%s"`, secret),
			fmt.Sprintf("access_token: 'prefix %s'", secret),
			fmt.Sprintf("senha: %s", secret),
			fmt.Sprintf("segredo=%s", secret),
			fmt.Sprintf("x-api-key %s", secret),
			fmt.Sprintf("https://api.example.com/v1?token=%s&ok=1", secret),
			fmt.Sprintf("eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ4In0.%s", secret),
			fmt.Sprintf("$aact_prod_%s", secret),
			fmt.Sprintf("mcpk_%s", secret),
		}
		for _, sample := range samples {
			got := sdkmcp.MaskSensitiveText(sample)
			if strings.Contains(got, secret) {
				t.Fatalf("MaskSensitiveText(%q) leaked secret %q -> %q", sample, secret, got)
			}
		}
	})
}

// TestMaskSensitiveTextArrowAndPercentJSON verifies redaction of unbracketed
// arrow assignments ('api_key' => 'X') and whole percent-encoded JSON payloads.
func TestMaskSensitiveTextArrowAndPercentJSON(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		input  string
		secret string
	}{
		{
			name:   "single quoted php arrow",
			input:  `array('api_key' => 'supersecretvalue', 'mode' => 'live')`,
			secret: "supersecretvalue",
		},
		{
			name:   "double quoted arrow",
			input:  `{"client_secret" => "topsecret999"}`,
			secret: "topsecret999",
		},
		{
			name:   "unquoted arrow",
			input:  `access_token => rawtok789`,
			secret: "rawtok789",
		},
		{
			name:   "percent encoded json api_key",
			input:  `payload=%7B%22api_key%22%3A%22mysecretval123%22%2C%22ok%22%3A%22yes%22%7D`,
			secret: "mysecretval123",
		},
		{
			name:   "percent encoded json authorization",
			input:  `%7B%22authorization%22%3A%22Bearer%20hiddenjwt456%22%7D`,
			secret: "hiddenjwt456",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := sdkmcp.MaskSensitiveText(tc.input)
			if strings.Contains(got, tc.secret) {
				t.Fatalf("MaskSensitiveText(%q) leaked %q -> %q", tc.input, tc.secret, got)
			}
			if !strings.Contains(got, "[REDACTED]") {
				t.Fatalf("MaskSensitiveText(%q) missing [REDACTED] -> %q", tc.input, got)
			}
		})
	}
}
