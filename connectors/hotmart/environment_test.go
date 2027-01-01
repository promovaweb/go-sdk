package hotmart

import (
	"testing"
)

// TestEnvironmentBaseURLAndParsing covers Production, Sandbox, WithSandbox,
// ParseEnvironment, and precedence with WithBaseURL.
func TestEnvironmentBaseURLAndParsing(t *testing.T) {
	if Production.BaseURL() != "https://developers.hotmart.com" {
		t.Fatalf("Production.BaseURL() = %q", Production.BaseURL())
	}
	if Sandbox.BaseURL() != "https://sandbox.hotmart.com" {
		t.Fatalf("Sandbox.BaseURL() = %q", Sandbox.BaseURL())
	}
	if Environment("other").BaseURL() != "" {
		t.Fatalf("unknown BaseURL() = %q, want empty", Environment("other").BaseURL())
	}

	env, err := ParseEnvironment("  SANDBOX ")
	if err != nil || env != Sandbox {
		t.Fatalf("ParseEnvironment(SANDBOX) = %q, %v", env, err)
	}
	env, err = ParseEnvironment("production")
	if err != nil || env != Production {
		t.Fatalf("ParseEnvironment(production) = %q, %v", env, err)
	}
	if _, parseErr := ParseEnvironment("staging"); parseErr == nil {
		t.Fatal("expected error for unknown environment")
	}

	if _, optErr := NewClient(WithEnvironment(Environment("staging"))); optErr == nil {
		t.Fatal("expected error for unknown environment option")
	}

	c, err := NewClient(WithSandbox())
	if err != nil {
		t.Fatalf("NewClient(WithSandbox): %v", err)
	}
	if c.baseURL.String() != Sandbox.BaseURL() {
		t.Fatalf("baseURL = %q, want %q", c.baseURL.String(), Sandbox.BaseURL())
	}

	c2, err := NewClient(WithBaseURL("https://override.example"), WithSandbox())
	if err != nil {
		t.Fatalf("NewClient(WithBaseURL, WithSandbox): %v", err)
	}
	if c2.baseURL.String() != "https://override.example" {
		t.Fatalf("baseURL = %q, want override", c2.baseURL.String())
	}
}
