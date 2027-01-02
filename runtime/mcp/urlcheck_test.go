package sdkmcp_test

import (
	"strings"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// TestValidatePublicHTTPSURL verifies SSRF and disguised-host rejection,
// reserved TLDs, non-ASCII/underscore hostnames, trailing dots, ports,
// credentials, fragments, and URL output sanitization.
func TestValidatePublicHTTPSURL(t *testing.T) {
	t.Parallel()

	valid := []string{
		"https://hooks.example.com/webhook",
		"https://hooks.example.com:443/webhook?a=1",
		"https://8.8.8.8/path",
		"https://[2606:4700:4700::1111]/path",
		"https://example.xn--p1ai/hook",
	}
	for _, u := range valid {
		got, err := sdkmcp.ValidatePublicHTTPSURL("webhook_url", u)
		if err != nil || got != u {
			t.Fatalf("expected valid URL %q, got %q, %v", u, got, err)
		}
	}

	invalid := []string{
		"",
		"://bad-url",
		"http://hooks.example.com/webhook",
		"https://user:pass@hooks.example.com/webhook",
		"https://hooks.example.com/webhook#frag",
		"https://hooks.example.com:8443/webhook",
		"https://hooks.example.com./webhook",
		"https://localhost/webhook",
		"https://localhost./webhook",
		"https://api.localhost/webhook",
		"https://service.local/webhook",
		"https://metadata.google.internal/computeMetadata/v1/",
		"https://box.lan/hook",
		"https://router.home.arpa/hook",
		"https://local.test/",
		"https://app.example/",
		"https://host.invalid/",
		"https://hidden.onion/",
		"https://intra.corp/",
		"https://nas.home/",
		"https://portal.intranet/",
		"https://intranet/hook",
		"https://example..com/hook",
		"https://1..1/hook",
		"https://127.0.0.1/hook",
		"https://127.1/hook",
		"https://0x7f.1/hook",
		"https://2130706433/hook",
		"https://0177.0.0.1/hook",
		"https://10.0.0.1/hook",
		"https://100.64.0.10/hook",
		"https://169.254.169.254/latest/meta-data/",
		"https://192.168.1.1/hook",
		"https://192.0.2.1/hook",
		"https://[::1]/hook",
		"https://[::ffff:127.0.0.1]/hook",
		"https://[::ffff:10.0.0.1]/hook",
		"https://[::ffff:8.8.8.8]/hook",
		"https://[64:ff9b::a00:1]/hook",
		"https://[fe80::1%25eth0]/hook",
		"https://host.1234/hook",
		"https://host.0x7f/hook",
		"https://１２７.0.0.1/",
		"https://127。0。0。1/",
		"https://a_b.com/",
		"https://-bad.com/",
		"https://bad-.com/",
		"https://a.b/",
		"https://host.xn--/",
		"https://" + strings.Repeat("a", 64) + ".com/",
	}
	for _, u := range invalid {
		if _, err := sdkmcp.ValidatePublicHTTPSURL("", u); err == nil {
			t.Errorf("expected invalid URL %q to be rejected", u)
		}
	}

	if sdkmcp.IsPublicHost("") || sdkmcp.IsPublicHost("[fe80::1%eth0]") {
		t.Fatal("unexpected IsPublicHost result")
	}
	if !sdkmcp.IsPublicHost("a.b.c.d.example.com") {
		t.Fatal("expected multi-label domain to be public")
	}

	if s := sdkmcp.SanitizeURLForOutput(""); s != "" {
		t.Fatalf("SanitizeURLForOutput empty = %q", s)
	}
	if s := sdkmcp.SanitizeURLForOutput("://bad"); s != "[invalid-url]" {
		t.Fatalf("SanitizeURLForOutput bad = %q", s)
	}
	if s := sdkmcp.SanitizeURLForOutput("https://u:p@example.com/a/b?tok=1#f"); s != "https://example.com/a/b" {
		t.Fatalf("SanitizeURLForOutput = %q", s)
	}

	if d, r := sdkmcp.SanitizeIntegrationURL(""); d != "" || r {
		t.Fatalf("SanitizeIntegrationURL empty = %q, %v", d, r)
	}
	if d, r := sdkmcp.SanitizeIntegrationURL("://bad"); d != "[invalid-url]" || !r {
		t.Fatalf("SanitizeIntegrationURL bad = %q, %v", d, r)
	}
	if d, r := sdkmcp.SanitizeIntegrationURL("https://hook.example.com/secret/path?k=1"); d != "https://hook.example.com/..." || !r {
		t.Fatalf("SanitizeIntegrationURL path = %q, %v", d, r)
	}
	if d, r := sdkmcp.SanitizeIntegrationURL("https://hook.example.com?k=1"); d != "https://hook.example.com" || !r {
		t.Fatalf("SanitizeIntegrationURL query = %q, %v", d, r)
	}
	if d, r := sdkmcp.SanitizeIntegrationURL("https://hook.example.com"); d != "https://hook.example.com" || r {
		t.Fatalf("SanitizeIntegrationURL root = %q, %v", d, r)
	}
}
