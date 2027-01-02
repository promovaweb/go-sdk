package sdkmcp

import (
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

// internalIPPrefixes enumerates IPv4 and IPv6 ranges that must never be
// targeted by public HTTPS URLs (loopback, private, CGNAT, link-local,
// documentation, benchmark, multicast, NAT64, IPv4-mapped IPv6, and reserved).
var internalIPPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("224.0.0.0/4"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("::/128"),
	netip.MustParsePrefix("::1/128"),
	netip.MustParsePrefix("::/96"),
	netip.MustParsePrefix("::ffff:0:0/96"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("100::/64"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("fe80::/10"),
	netip.MustParsePrefix("ff00::/8"),
}

// reservedHostSuffixes enumerates private, local, special-use, and reserved
// DNS suffixes (RFC 2606, RFC 6761, RFC 7686, RFC 8375, and corporate LANs)
// that must never be accepted as public hosts.
var reservedHostSuffixes = []string{
	".localhost",
	".local",
	".internal",
	".lan",
	".home.arpa",
	".test",
	".example",
	".invalid",
	".onion",
	".corp",
	".home",
	".intranet",
}

// isInternalIP reports whether addr belongs to any loopback, private,
// link-local, multicast, unspecified, or reserved prefix.
func isInternalIP(addr netip.Addr) bool {
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() {
		return true
	}
	for _, prefix := range internalIPPrefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// isNonCanonicalIPv4Literal detects decimal, octal, or hex IPv4 literals
// (such as "2130706433", "0x7f.1", "127.1", "0177.0.0.1").
func isNonCanonicalIPv4Literal(host string) bool {
	parts := strings.Split(host, ".")
	if len(parts) > 4 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		if _, err := strconv.ParseUint(p, 0, 32); err != nil {
			return false
		}
	}
	return true
}

// isValidDNSLabel reports whether label is a valid ASCII LDH hostname label
// (1..63 bytes of 'a'..'z', '0'..'9', '-', not starting or ending with '-').
// This also rejects underscores, fullwidth digits, and ideographic separators.
func isValidDNSLabel(label string) bool {
	if len(label) == 0 || len(label) > 63 {
		return false
	}
	if label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}
	for i := range len(label) {
		c := label[i]
		isLetter := c >= 'a' && c <= 'z'
		isDigit := c >= '0' && c <= '9'
		if !isLetter && !isDigit && c != '-' {
			return false
		}
	}
	return true
}

// isValidPublicTLD reports whether tld is a plausible public top-level domain
// (at least 2 ASCII letters, or punycode "xn--..." with valid LDH characters).
// Numeric and hexadecimal TLDs (such as "1234" or "0x7f") are rejected.
func isValidPublicTLD(tld string) bool {
	if len(tld) < 2 {
		return false
	}
	if strings.HasPrefix(tld, "xn--") {
		return len(tld) > 4
	}
	for i := range len(tld) {
		if tld[i] < 'a' || tld[i] > 'z' {
			return false
		}
	}
	return true
}

// IsPublicHost reports whether hostname is a syntactically valid public
// hostname (or public non-mapped IP literal) that does not point to local,
// private, CGNAT, link-local, IPv4-mapped IPv6, NAT64, decimal/octal/hex IPv4,
// single-label, trailing-dot, non-ASCII/underscore, or reserved-TLD addresses.
//
// Note: IsPublicHost performs syntactic validation only and does not resolve
// DNS. A public hostname can still resolve to an internal IP address via DNS
// (or DNS rebinding). Whenever the server itself dials an outbound URL, also
// validate the resolved IP address inside net.Dialer.Control right before
// connecting (see oauth.CIMDResolver for an example).
func IsPublicHost(hostname string) bool {
	raw := strings.ToLower(strings.TrimSpace(hostname))
	if raw == "" || strings.HasSuffix(raw, ".") {
		return false
	}
	host := raw
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	if strings.Contains(host, "%") {
		return false
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		if addr.Is4In6() {
			return false
		}
		return !isInternalIP(addr)
	}
	if host == "localhost" {
		return false
	}
	for _, suffix := range reservedHostSuffixes {
		if strings.HasSuffix(host, suffix) {
			return false
		}
	}
	if isNonCanonicalIPv4Literal(host) {
		return false
	}
	if !strings.Contains(host, ".") {
		return false
	}
	labels := strings.Split(host, ".")
	for _, lbl := range labels {
		if !isValidDNSLabel(lbl) {
			return false
		}
	}
	return isValidPublicTLD(labels[len(labels)-1])
}

// ValidatePublicHTTPSURL validates that raw is a public HTTPS URL without
// credentials, fragments, non-standard ports (only empty or 443 allowed),
// trailing-dot hosts, single-label hosts, reserved TLDs, non-ASCII/underscore
// hostnames, or internal/disguised addresses.
//
// Note: this function performs syntactic validation only. If your server
// dials the validated URL itself, enforce IP validation on the resolved
// address in net.Dialer.Control to prevent DNS rebinding to internal IPs.
func ValidatePublicHTTPSURL(fieldName, raw string) (string, error) {
	field := strings.TrimSpace(fieldName)
	if field == "" {
		field = "url"
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", NewToolError(
			CodeInvalidURL,
			fmt.Sprintf("%s must not be empty.", field),
			fmt.Sprintf("Provide a public https:// URL for %s.", field),
		)
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", NewToolError(
			CodeInvalidURL,
			fmt.Sprintf("%s is not a valid URL.", field),
			fmt.Sprintf("Provide a valid public https:// URL for %s.", field),
		)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return "", NewToolError(
			CodeInvalidURL,
			fmt.Sprintf("%s must use https://.", field),
			fmt.Sprintf("Use an https:// URL for %s.", field),
		)
	}
	if u.User != nil {
		return "", NewToolError(
			CodeInvalidURL,
			fmt.Sprintf("%s must not contain credentials.", field),
			fmt.Sprintf("Remove userinfo credentials from %s.", field),
		)
	}
	if u.Fragment != "" {
		return "", NewToolError(
			CodeInvalidURL,
			fmt.Sprintf("%s must not contain a fragment.", field),
			fmt.Sprintf("Remove the #fragment from %s.", field),
		)
	}
	if port := u.Port(); port != "" && port != "443" {
		return "", NewToolError(
			CodeInvalidURL,
			fmt.Sprintf("%s must use the standard HTTPS port (443).", field),
			fmt.Sprintf("Remove the custom port from %s.", field),
		)
	}
	if !IsPublicHost(u.Hostname()) {
		return "", NewToolError(
			CodeInvalidURL,
			fmt.Sprintf("%s must point to a public host (internal, private, loopback, reserved, or disguised addresses are rejected).", field),
			fmt.Sprintf("Provide a public domain name for %s.", field),
		)
	}
	return trimmed, nil
}

// SanitizeURLForOutput strips userinfo, query parameters, and fragments from a
// URL so embedded tokens or query secrets never leak into MCP tool responses.
func SanitizeURLForOutput(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "[invalid-url]"
	}
	u.User = nil
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}

// SanitizeIntegrationURL hides credentials, query strings, fragments, and
// non-root path segments (replacing paths with "/...") from webhook and
// integration URLs because many services embed secret tokens in the URL path.
func SanitizeIntegrationURL(raw string) (display string, redacted bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "[invalid-url]", true
	}
	hasHidden := u.User != nil || u.RawQuery != "" || u.Fragment != ""
	if u.Path != "" && u.Path != "/" {
		return u.Scheme + "://" + u.Host + "/...", true
	}
	return u.Scheme + "://" + u.Host, hasHidden
}
