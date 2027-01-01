package oauth

import (
	"net/url"
	"regexp"
	"strings"
)

// forbiddenRedirectSchemes lists URI schemes that must never be accepted as OAuth callbacks.
var forbiddenRedirectSchemes = map[string]bool{
	"javascript:": true,
	"data:":       true,
	"file:":       true,
	"vbscript:":   true,
	"blob:":       true,
}

// customSchemePattern matches valid RFC 3986 private-use app schemes (such as cursor://).
var customSchemePattern = regexp.MustCompile(`^[a-z][a-z0-9+.-]*:$`)

// isLoopbackHost reports whether host is a local loopback hostname or IP literal.
func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	return h == "localhost" || h == "127.0.0.1" || h == "::1"
}

// ValidRedirectURI reports whether raw is an acceptable OAuth 2.1 redirect URI.
//
// Accepted: HTTPS URLs without credentials or fragments, HTTP loopback URLs
// (localhost, 127.0.0.1, [::1]), or private app schemes. Never accepts
// javascript:, data:, file:, vbscript:, blob:, or URIs with fragments.
func ValidRedirectURI(raw string) bool {
	if raw == "" || len(raw) > 2000 || strings.Contains(raw, "#") {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Fragment != "" {
		return false
	}
	scheme := strings.ToLower(u.Scheme) + ":"
	if scheme == "https:" {
		return u.Hostname() != "" && u.User == nil
	}
	if scheme == "http:" {
		return u.User == nil && isLoopbackHost(u.Hostname())
	}
	if forbiddenRedirectSchemes[scheme] {
		return false
	}
	return customSchemePattern.MatchString(scheme)
}

// MatchRedirectURI matches presented against registered redirect URIs.
//
// Exact string comparison is used for all URIs except HTTP loopback URIs,
// where RFC 8252 section 7.3 allows any ephemeral port while requiring exact
// scheme, host, path, and query match.
func MatchRedirectURI(registered []string, presented string) bool {
	if presented == "" || strings.Contains(presented, "#") {
		return false
	}
	for _, r := range registered {
		if r == presented {
			return true
		}
	}
	p, err := url.Parse(presented)
	if err != nil || strings.ToLower(p.Scheme) != "http" || !isLoopbackHost(p.Hostname()) || p.User != nil {
		return false
	}
	for _, r := range registered {
		u, err := url.Parse(r)
		if err != nil {
			continue
		}
		if strings.ToLower(u.Scheme) == "http" &&
			strings.EqualFold(u.Hostname(), p.Hostname()) &&
			u.Path == p.Path &&
			u.RawQuery == p.RawQuery {
			return true
		}
	}
	return false
}
