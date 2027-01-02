package sdkmcp

import (
	"fmt"
	"regexp"
	"strings"
)

// defaultRejectionDetailMaxRunes caps the single-line upstream 4xx rejection detail.
const defaultRejectionDetailMaxRunes = 260

// maxRejectionDetailItems caps how many upstream error entries are joined.
const maxRejectionDetailItems = 5

// redactionFieldPattern matches English and Portuguese credential identifiers
// in camelCase, snake_case, or kebab-case with optional prefixes or suffixes
// (such as clientSecret, refreshToken, webhook-secret, x-auth-token,
// privateKey, accessKeyId, senha, chave, segredo).
const redactionFieldPattern = `[a-z0-9_-]*(?:token|secret|password|passwd|pwd|api[_-]?key|access[_-]?key|private[_-]?key|auth[_-]?key|client[_-]?key|signing[_-]?key|session[_-]?key|encryption[_-]?key|master[_-]?key|webhook[_-]?key|senha|chave|segredo)[a-z0-9_-]*`

// jsonRedactionFieldPattern extends redactionFieldPattern with the "authorization" header key for JSON objects.
const jsonRedactionFieldPattern = redactionFieldPattern + `|authorization`

// sensitivePatterns redact credentials across URLs with userinfo, nested
// escaped JSON, standard JSON, single/double quoted values, Authorization
// Bearer/Basic headers, key=value / key:value pairs, technical space-separated
// headers, standalone JWTs, known API key prefixes, and CPF/CNPJ numbers.
var (
	reURLUserinfo              = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://)([^/\s@]+)@`)
	reEscapedJSONSecret        = regexp.MustCompile(`(?i)((?:\\+)"(?:` + jsonRedactionFieldPattern + `)(?:\\+)"\s*[:=]\s*(?:\\+)")(.*?)((?:\\+)")`)
	reJSONSecret               = regexp.MustCompile(`(?i)("(?:` + jsonRedactionFieldPattern + `)"\s*[:=]\s*)"(?:\\.|[^"\\])*"`)
	reSingleQuotedVal          = regexp.MustCompile(`(?i)(['"]?` + redactionFieldPattern + `['"]?\s*[:=]\s*)'(?:\\.|[^'\\])*'`)
	reDoubleQuotedVal          = regexp.MustCompile(`(?i)(\b` + redactionFieldPattern + `\s*[:=]\s*)"(?:\\.|[^"\\])*"`)
	reAuthHeader               = regexp.MustCompile(`(?i)\b(authorization\s*[:=]\s*(?:(?:bearer|basic)\s+)?)[^\s,;'"&}]+`)
	reAuthScheme               = regexp.MustCompile(`(?i)\b(bearer|basic)(\s+)[^\s,;'"&}]+`)
	reKeySepUnquoted           = regexp.MustCompile(`(?i)\b(` + redactionFieldPattern + `\s*[:=]\s*)[^\s,;'"&}]+`)
	reHeaderSpace              = regexp.MustCompile(`(?i)\b(x-[a-z0-9_-]*(?:key|token|secret|auth)[a-z0-9_-]*|api[-_]key|access[-_]token|refresh[-_]token|auth[-_]token|client[-_]secret)(\s+)[^\s,;'"&}]+`)
	reCookieHeader             = regexp.MustCompile(`(?i)\b((?:set-)?cookie\s*[:=]\s*)[^\r\n]+`)
	reURLEncodedSecret         = regexp.MustCompile(`(?i)\b(` + redactionFieldPattern + `)(%3d)[^&\s,;'"<>]+`)
	rePercentEncodedJSONSecret = regexp.MustCompile(`(?i)(%22(?:` + jsonRedactionFieldPattern + `)%22(?:%20|\+)*%3a(?:%20|\+)*%22)(?:%2[013-9a-f]|%[013-9a-f][0-9a-f]|[^%\s])*(%22)`)
	reXMLSecretTag             = regexp.MustCompile(`(?i)(<(?:[a-z0-9_-]*:)?(?:` + redactionFieldPattern + `)(?:\s[^>]*)?>)[^<]*(</(?:[a-z0-9_-]*:)?(?:` + redactionFieldPattern + `)>)`)
	reBracketArrowSecret       = regexp.MustCompile(`(?i)(\[['"]?(?:` + redactionFieldPattern + `)['"]?\]\s*=>\s*)[^\s,;'"<>\]}]+`)
	reArrowQuotedSecret        = regexp.MustCompile(`(?i)(['"]?(?:` + redactionFieldPattern + `)['"]?\s*=>\s*)(?:'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*")`)
	reArrowUnquotedSecret      = regexp.MustCompile(`(?i)(['"]?(?:` + redactionFieldPattern + `)['"]?\s*=>\s*)[^\s,;'"<>\]}]+`)
	reJWT                      = regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{3,}\.[A-Za-z0-9_-]{3,}(?:\.[A-Za-z0-9_-]*)?`)
	reAPIKeyPrefix             = regexp.MustCompile(`(?i)(\$aact_|sk_|pk_|ghp_|gho_|ghu_|ghs_|github_pat_|xoxb-|xoxp-|mcpk_|aiza|akia)[a-z0-9_+/=-]+`)
	reFormattedCNPJ            = regexp.MustCompile(`\b\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}\b`)
	reFormattedCPF             = regexp.MustCompile(`\b\d{3}\.\d{3}\.\d{3}-\d{2}\b`)
	reBareDocDigits            = regexp.MustCompile(`\b\d{11,14}\b`)
)

// IsUncertainOutcome reports whether an error occurring after sending a
// non-idempotent request leaves the remote state unknown: any HTTP 5xx status
// code, or any non-nil network, timeout, cancellation, or decode error with
// statusCode == 0.
func IsUncertainOutcome(err error, statusCode int) bool {
	if statusCode >= 500 {
		return true
	}
	return err != nil && statusCode == 0
}

// UncertainOutcomeError returns a non-retryable *ToolError (as error) with code
// CodeUncertainOutcome when err or statusCode indicates an uncertain remote
// outcome (network error, timeout, cancelled context, decode failure, or HTTP
// 5xx). checkHint instructs the caller how to verify the remote state before
// trying again.
//
// It returns an untyped nil error when the outcome is not uncertain (for
// example, err == nil with statusCode < 500, or a definitive HTTP 4xx rejection).
func UncertainOutcomeError(err error, statusCode int, checkHint string) error {
	if !IsUncertainOutcome(err, statusCode) {
		return nil
	}
	hint := strings.TrimSpace(checkHint)
	if hint == "" {
		hint = "Verify the remote resource or listing before trying again; do NOT repeat automatically."
	}
	var msg string
	if statusCode >= 500 {
		msg = fmt.Sprintf("Uncertain outcome: upstream server returned HTTP %d after the request was sent. Do NOT repeat automatically.", statusCode)
	} else {
		msg = "Uncertain outcome: a network error, timeout, or ambiguous response occurred after the request was sent. Do NOT repeat automatically."
	}
	return &ToolError{
		Code:      CodeUncertainOutcome,
		Message:   msg,
		Hint:      hint,
		Retryable: false,
	}
}

// MaskSensitiveText is a defense-in-depth redactor that masks credentials
// (URL userinfo, nested/escaped JSON secrets, single- and double-quoted values,
// Authorization Bearer/Basic headers, English and Portuguese key=value or
// key:value pairs, technical API-key headers, standalone JWTs, known API key
// prefixes, and CPF/CNPJ numbers) while preserving ordinary prose messages.
//
// Important: MaskSensitiveText is an extra layer of protection only. MCP
// modules must NOT forward raw upstream HTTP error bodies to clients; extract
// only structured, expected error fields before passing them here.
func MaskSensitiveText(s string) string {
	out := reURLUserinfo.ReplaceAllString(s, `${1}[REDACTED]@`)
	out = reEscapedJSONSecret.ReplaceAllString(out, `${1}[REDACTED]${3}`)
	out = reJSONSecret.ReplaceAllString(out, `$1"[REDACTED]"`)
	out = reSingleQuotedVal.ReplaceAllString(out, `$1'[REDACTED]'`)
	out = reDoubleQuotedVal.ReplaceAllString(out, `$1"[REDACTED]"`)
	out = reBracketArrowSecret.ReplaceAllString(out, `${1}[REDACTED]`)
	out = reArrowQuotedSecret.ReplaceAllString(out, `${1}'[REDACTED]'`)
	out = reArrowUnquotedSecret.ReplaceAllString(out, `${1}[REDACTED]`)
	out = reAuthHeader.ReplaceAllString(out, `${1}[REDACTED]`)
	out = reAuthScheme.ReplaceAllString(out, `${1}${2}[REDACTED]`)
	out = reKeySepUnquoted.ReplaceAllString(out, `${1}[REDACTED]`)
	out = reHeaderSpace.ReplaceAllString(out, `${1}${2}[REDACTED]`)
	out = reCookieHeader.ReplaceAllString(out, `${1}[REDACTED]`)
	out = reURLEncodedSecret.ReplaceAllString(out, `${1}${2}[REDACTED]`)
	out = rePercentEncodedJSONSecret.ReplaceAllString(out, `${1}[REDACTED]${2}`)
	out = reXMLSecretTag.ReplaceAllString(out, `${1}[REDACTED]${2}`)
	out = reJWT.ReplaceAllString(out, "[REDACTED_JWT]")
	out = reAPIKeyPrefix.ReplaceAllString(out, "[REDACTED_KEY]")
	out = reFormattedCNPJ.ReplaceAllStringFunc(out, MaskDocument)
	out = reFormattedCPF.ReplaceAllStringFunc(out, MaskDocument)
	out = reBareDocDigits.ReplaceAllStringFunc(out, func(m string) string {
		if len(m) == 11 || len(m) == 14 {
			return MaskDocument(m)
		}
		return m
	})
	return out
}

// UpstreamRejectionDetail formats up to 5 upstream error messages into a single
// sanitized line capped at maxRunes runes (default 260 when <= 0), with secrets
// and CPF/CNPJ masked and prefixed with "[untrusted upstream detail] ".
// It returns "" when items contains no non-empty entries.
func UpstreamRejectionDetail(items []string, maxRunes int) string {
	if maxRunes <= 0 {
		maxRunes = defaultRejectionDetailMaxRunes
	}
	parts := make([]string, 0, min(len(items), maxRejectionDetailItems))
	for _, raw := range items {
		if len(parts) >= maxRejectionDetailItems {
			break
		}
		cleaned := SanitizePreviewLine(MaskSensitiveText(raw), 160)
		if cleaned != "" {
			parts = append(parts, cleaned)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "[untrusted upstream detail] " + SanitizePreviewLine(strings.Join(parts, "; "), maxRunes)
}

// UpstreamRejectionError builds a sanitized *ToolError for a definitive
// upstream HTTP error (typically 4xx), appending UpstreamRejectionDetail when
// details are provided.
func UpstreamRejectionError(statusCode int, baseMessage, hint string, details ...string) *ToolError {
	code := CodeUpstreamRejected
	retryable := false
	switch statusCode {
	case 401:
		code = CodeUpstreamUnauthorized
	case 403:
		code = CodeUpstreamForbidden
	case 404:
		code = CodeNotFound
	case 429:
		code = CodeRateLimited
		retryable = true
	default:
		if statusCode >= 500 {
			code = CodeUpstreamError
		}
	}
	msg := strings.TrimSpace(baseMessage)
	if msg == "" {
		msg = fmt.Sprintf("Upstream API rejected the request (HTTP %d).", statusCode)
	}
	if detail := UpstreamRejectionDetail(details, 0); detail != "" {
		msg += " " + detail
	}
	h := strings.TrimSpace(hint)
	if h == "" {
		h = "Review the request parameters and constraints before trying again."
	}
	return &ToolError{
		Code:      code,
		Message:   msg,
		Hint:      h,
		Retryable: retryable,
	}
}
