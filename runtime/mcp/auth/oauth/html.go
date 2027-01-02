package oauth

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// maxClientNameRunes bounds sanitized OAuth client display names.
const maxClientNameRunes = 80

// Texts holds the user-facing labels rendered on the embedded HTML login and
// consent screens. Defaults are in Brazilian Portuguese and can be overridden.
type Texts struct {
	// Lang is the HTML lang attribute (default "pt-BR").
	Lang string
	// LoginTitle is the heading on the login screen.
	LoginTitle string
	// LoginPrompt explains which client is requesting access.
	LoginPrompt string
	// UsernameLabel is the label of the username input.
	UsernameLabel string
	// PasswordLabel is the label of the password input.
	PasswordLabel string
	// LoginButton is the submit button text on the login screen.
	LoginButton string
	// InvalidCredentials is shown when login fails.
	InvalidCredentials string
	// RateLimited is shown when login attempts exceed the rate limit.
	RateLimited string
	// ConsentTitle is the heading on the consent screen.
	ConsentTitle string
	// ConsentPrompt explains what permissions the client is requesting.
	ConsentPrompt string
	// ConsentHint explains that only read is pre-selected and dangerous scopes start unchecked.
	ConsentHint string
	// SelfReportedNameWarning warns that the client name is self-reported and the user should verify the callback destination.
	SelfReportedNameWarning string
	// LocalCallbackNotice explains when the redirect URI points to the user's own computer (loopback).
	LocalCallbackNotice string
	// RemoteCallbackLabel labels the remote callback domain shown on the consent screen.
	RemoteCallbackLabel string
	// ApproveButton is the approve button text.
	ApproveButton string
	// DenyButton is the deny button text.
	DenyButton string
	// ScopeLabels maps scope names to plain-language descriptions.
	ScopeLabels map[string]string
}

// DefaultTexts returns the default Portuguese UI texts for embedded login and consent screens.
func DefaultTexts() Texts {
	return Texts{ //nolint:gosec // UI form labels in Portuguese, not credentials
		Lang:                    "pt-BR",
		LoginTitle:              "Entrar para autorizar",
		LoginPrompt:             "quer acessar este servidor MCP.",
		UsernameLabel:           "Usuário",
		PasswordLabel:           "Senha",
		LoginButton:             "Entrar e continuar",
		InvalidCredentials:      "Usuário ou senha incorretos.",
		RateLimited:             "Muitas tentativas de entrada. Aguarde antes de tentar novamente.",
		ConsentTitle:            "Autorizar acesso",
		ConsentPrompt:           "solicitou acesso. Marque apenas o que deseja liberar.",
		ConsentHint:             "Somente leitura começa marcada. Permissões de escrita e exclusão começam desmarcadas.",
		SelfReportedNameWarning: "O nome acima foi informado pelo próprio aplicativo. Confira o destino do acesso antes de autorizar.",
		LocalCallbackNotice:     "Destino no seu computador (loopback):",
		RemoteCallbackLabel:     "Destino que receberá o acesso:",
		ApproveButton:           "Autorizar",
		DenyButton:              "Recusar",
		ScopeLabels: map[string]string{
			auth.ScopeRead:       "Leitura — consultar informações sem alterar dados",
			auth.ScopeWrite:      "Escrita — criar ou atualizar registros",
			auth.ScopeBulkWrite:  "Escrita em massa — disparar campanhas ou alterações em lote",
			auth.ScopeDelete:     "Exclusão — apagar registros individualmente",
			auth.ScopeBulkDelete: "Exclusão em massa — apagar vários registros de uma vez",
		},
	}
}

// mergeTexts fills empty fields of custom with DefaultTexts values.
func mergeTexts(custom Texts) Texts {
	def := DefaultTexts()
	if custom.Lang == "" {
		custom.Lang = def.Lang
	}
	if custom.LoginTitle == "" {
		custom.LoginTitle = def.LoginTitle
	}
	if custom.LoginPrompt == "" {
		custom.LoginPrompt = def.LoginPrompt
	}
	if custom.UsernameLabel == "" {
		custom.UsernameLabel = def.UsernameLabel
	}
	if custom.PasswordLabel == "" {
		custom.PasswordLabel = def.PasswordLabel
	}
	if custom.LoginButton == "" {
		custom.LoginButton = def.LoginButton
	}
	if custom.InvalidCredentials == "" {
		custom.InvalidCredentials = def.InvalidCredentials
	}
	if custom.RateLimited == "" {
		custom.RateLimited = def.RateLimited
	}
	if custom.ConsentTitle == "" {
		custom.ConsentTitle = def.ConsentTitle
	}
	if custom.ConsentPrompt == "" {
		custom.ConsentPrompt = def.ConsentPrompt
	}
	if custom.ConsentHint == "" {
		custom.ConsentHint = def.ConsentHint
	}
	if custom.SelfReportedNameWarning == "" {
		custom.SelfReportedNameWarning = def.SelfReportedNameWarning
	}
	if custom.LocalCallbackNotice == "" {
		custom.LocalCallbackNotice = def.LocalCallbackNotice
	}
	if custom.RemoteCallbackLabel == "" {
		custom.RemoteCallbackLabel = def.RemoteCallbackLabel
	}
	if custom.ApproveButton == "" {
		custom.ApproveButton = def.ApproveButton
	}
	if custom.DenyButton == "" {
		custom.DenyButton = def.DenyButton
	}
	if len(custom.ScopeLabels) == 0 {
		custom.ScopeLabels = def.ScopeLabels
	}
	return custom
}

// isBidiOrControl reports whether r is an ASCII/Unicode control character or
// Unicode bidirectional/direction-override character that can spoof UI text.
func isBidiOrControl(r rune) bool {
	if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
		return true
	}
	switch {
	case r == 0x061c, r == 0x200e, r == 0x200f:
		return true
	case r >= 0x202a && r <= 0x202e:
		return true
	case r >= 0x2066 && r <= 0x2069:
		return true
	default:
		return false
	}
}

// sanitizeClientName removes control and bidi override characters and bounds length.
func sanitizeClientName(raw string) string {
	var b strings.Builder
	count := 0
	for _, r := range strings.TrimSpace(raw) {
		if isBidiOrControl(r) {
			continue
		}
		if count >= maxClientNameRunes {
			break
		}
		b.WriteRune(r)
		count++
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "MCP Client"
	}
	return out
}

// safeColor returns a validated CSS hex color or the default slate color.
func safeColor(hexColor string) string {
	c := strings.TrimSpace(hexColor)
	if len(c) == 7 && c[0] == '#' {
		for _, r := range c[1:] {
			if (r < '0' || r > '9') && (r < 'a' || r > 'f') && (r < 'A' || r > 'F') {
				return "#0f172a"
			}
		}
		return c
	}
	return "#0f172a"
}

// originOfURI returns scheme://host for raw when valid, else empty string.
func originOfURI(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host)
}

// describeCallbackDestination returns a prominent HTML notice showing the exact
// destination domain (or local loopback indicator) receiving the authorization code.
func describeCallbackDestination(redirectURI string, texts Texts) string {
	u, err := url.Parse(redirectURI)
	if err != nil || u.Scheme == "" {
		return ""
	}
	if strings.EqualFold(u.Scheme, "http") && isLoopbackHost(u.Hostname()) {
		return fmt.Sprintf(`<div class="dest"><strong>%s</strong> <code>%s</code><br><small>%s</small></div>`,
			html.EscapeString(texts.LocalCallbackNotice),
			html.EscapeString(u.Host),
			html.EscapeString(texts.SelfReportedNameWarning),
		)
	}
	dest := originOfURI(redirectURI)
	if dest == "" {
		dest = u.Scheme + ":"
	}
	return fmt.Sprintf(`<div class="dest"><strong>%s</strong> <code>%s</code><br><small>%s</small></div>`,
		html.EscapeString(texts.RemoteCallbackLabel),
		html.EscapeString(dest),
		html.EscapeString(texts.SelfReportedNameWarning),
	)
}

// writeHTMLPage writes a zero-JavaScript HTML document with clickjacking,
// cache-control, and CSP protections.
func writeHTMLPage(w http.ResponseWriter, status int, branding sdkmcp.Branding, texts Texts, title, bodyHTML, redirectURI string) {
	formAction := "'self'"
	if origin := originOfURI(redirectURI); origin != "" {
		formAction = "'self' " + origin
	}
	csp := "default-src 'none'; style-src 'unsafe-inline'; img-src https: data:; frame-ancestors 'none'; base-uri 'self'; form-action " + formAction
	primary := safeColor(branding.PrimaryHex)

	var brandHeader strings.Builder
	if strings.HasPrefix(branding.LogoURL, "https://") {
		fmt.Fprintf(&brandHeader, `<img src="%s" alt="%s" style="max-height:36px;margin-bottom:12px">`, html.EscapeString(branding.LogoURL), html.EscapeString(branding.Name))
	}
	var footer strings.Builder
	if branding.SupportText != "" || branding.TermsURL != "" || branding.PrivacyURL != "" {
		footer.WriteString(`<footer>`)
		if branding.SupportText != "" {
			fmt.Fprintf(&footer, `<p>%s</p>`, html.EscapeString(branding.SupportText))
		}
		var links []string
		if strings.HasPrefix(branding.TermsURL, "https://") {
			links = append(links, fmt.Sprintf(`<a href="%s" rel="noopener">Termos</a>`, html.EscapeString(branding.TermsURL)))
		}
		if strings.HasPrefix(branding.PrivacyURL, "https://") {
			links = append(links, fmt.Sprintf(`<a href="%s" rel="noopener">Privacidade</a>`, html.EscapeString(branding.PrivacyURL)))
		}
		if len(links) > 0 {
			footer.WriteString(`<p>` + strings.Join(links, " · ") + `</p>`)
		}
		footer.WriteString(`</footer>`)
	}

	doc := fmt.Sprintf(`<!doctype html>
<html lang="%s">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>%s</title>
<style>
body{font-family:system-ui,-apple-system,sans-serif;background:#f8fafc;color:#0f172a;margin:0;padding:24px;display:flex;justify-content:center;align-items:center;min-height:100vh;box-sizing:border-box}
main{background:#fff;border:1px solid #e2e8f0;border-radius:12px;max-width:460px;width:100%%;padding:24px;box-shadow:0 4px 20px rgba(15,23,42,.06)}
h1{font-size:1.25rem;margin:0 0 8px}
p{margin:0 0 14px;color:#475569;font-size:.95rem;line-height:1.45}
label.field{display:block;font-size:.875rem;font-weight:600;margin-bottom:4px}
input[type=text],input[type=password]{width:100%%;padding:10px 12px;border:1px solid #cbd5e1;border-radius:8px;font-size:.95rem;margin-bottom:14px;box-sizing:border-box}
.dest{background:#f1f5f9;border:1px solid #cbd5e1;border-radius:8px;padding:10px 12px;margin-bottom:14px;font-size:.88rem;color:#0f172a;line-height:1.45}
.scope{display:flex;gap:8px;align-items:flex-start;margin-bottom:10px;font-size:.92rem;color:#1e293b}
.err{background:#fef2f2;border:1px solid #fecaca;color:#991b1b;padding:10px 12px;border-radius:8px;margin-bottom:14px;font-size:.9rem}
.actions{display:flex;gap:10px;margin-top:16px}
button{cursor:pointer;border:0;border-radius:8px;padding:10px 16px;font-size:.95rem;font-weight:600}
.primary{background:%s;color:#fff;flex:1}
.secondary{background:#e2e8f0;color:#0f172a}
footer{margin-top:18px;padding-top:12px;border-top:1px solid #e2e8f0;font-size:.82rem;color:#64748b}
</style>
</head>
<body><main>%s%s%s</main></body>
</html>`,
		html.EscapeString(texts.Lang),
		html.EscapeString(title),
		primary,
		brandHeader.String(),
		bodyHTML,
		footer.String(),
	)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", csp)
	w.WriteHeader(status)
	_, _ = w.Write([]byte(doc))
}

// renderLoginPage writes the embedded HTML login form.
func (s *Server) renderLoginPage(w http.ResponseWriter, status int, req *pendingAuthRequest, errMsg string) {
	errBlock := ""
	if errMsg != "" {
		errBlock = `<div class="err">` + html.EscapeString(errMsg) + `</div>`
	}
	destBlock := describeCallbackDestination(req.redirectURI, s.texts)
	body := fmt.Sprintf(`<h1>%s</h1>
<p><strong>%s</strong> %s</p>
%s
%s
<form method="POST" action="/oauth/login">
<input type="hidden" name="request_id" value="%s">
<input type="hidden" name="csrf_token" value="%s">
<label class="field" for="username">%s</label>
<input id="username" name="username" type="text" autocomplete="username" required>
<label class="field" for="password">%s</label>
<input id="password" name="password" type="password" autocomplete="current-password" required>
<div class="actions"><button type="submit" class="primary">%s</button></div>
</form>`,
		html.EscapeString(s.texts.LoginTitle),
		html.EscapeString(req.clientName),
		html.EscapeString(s.texts.LoginPrompt),
		destBlock,
		errBlock,
		html.EscapeString(req.id),
		html.EscapeString(req.csrfToken),
		html.EscapeString(s.texts.UsernameLabel),
		html.EscapeString(s.texts.PasswordLabel),
		html.EscapeString(s.texts.LoginButton),
	)
	writeHTMLPage(w, status, s.branding, s.texts, s.texts.LoginTitle, body, "")
}

// renderConsentPage writes the embedded HTML consent screen with the callback
// destination highlighted and ONLY read pre-checked; dangerous scopes start unchecked.
func (s *Server) renderConsentPage(w http.ResponseWriter, req *pendingAuthRequest, username string) {
	var scopeInputs strings.Builder
	for _, sc := range req.requestedScopes {
		label := s.texts.ScopeLabels[sc]
		if label == "" {
			label = sc
		}
		checked := ""
		if sc == auth.ScopeRead {
			checked = " checked"
		}
		fmt.Fprintf(&scopeInputs, `<label class="scope"><input type="checkbox" name="scope" value="%s"%s><span>%s</span></label>`,
			html.EscapeString(sc), checked, html.EscapeString(label))
	}
	destBlock := describeCallbackDestination(req.redirectURI, s.texts)
	body := fmt.Sprintf(`<h1>%s</h1>
<p><strong>%s</strong> %s</p>
%s
<p>%s</p>
<p>Conta: <strong>%s</strong></p>
<form method="POST" action="/oauth/consent">
<input type="hidden" name="request_id" value="%s">
<input type="hidden" name="csrf_token" value="%s">
%s
<div class="actions">
<button type="submit" name="decision" value="approve" class="primary">%s</button>
<button type="submit" name="decision" value="deny" class="secondary">%s</button>
</div>
</form>`,
		html.EscapeString(s.texts.ConsentTitle),
		html.EscapeString(req.clientName),
		html.EscapeString(s.texts.ConsentPrompt),
		destBlock,
		html.EscapeString(s.texts.ConsentHint),
		html.EscapeString(username),
		html.EscapeString(req.id),
		html.EscapeString(req.csrfToken),
		scopeInputs.String(),
		html.EscapeString(s.texts.ApproveButton),
		html.EscapeString(s.texts.DenyButton),
	)
	writeHTMLPage(w, http.StatusOK, s.branding, s.texts, s.texts.ConsentTitle, body, req.redirectURI)
}
