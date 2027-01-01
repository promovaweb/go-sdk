package asaas

import (
	"errors"
	"strings"
	"testing"
)

// TestParseEnvironmentAndBaseURL proves valid environments, normalization,
// BaseURL mapping, and rejection of unknown values without leaking raw input.
func TestParseEnvironmentAndBaseURL(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		raw     string
		wantEnv Environment
		wantURL string
		wantErr bool
	}{
		{
			name:    "production_exact",
			raw:     "production",
			wantEnv: Production,
			wantURL: "https://api.asaas.com/v3",
		},
		{
			name:    "sandbox_exact",
			raw:     "sandbox",
			wantEnv: Sandbox,
			wantURL: "https://api-sandbox.asaas.com/v3",
		},
		{
			name:    "sandbox_trimmed_mixed_case",
			raw:     "  SandBox\t",
			wantEnv: Sandbox,
			wantURL: "https://api-sandbox.asaas.com/v3",
		},
		{
			name:    "empty_rejected",
			raw:     "   ",
			wantErr: true,
		},
		{
			name:    "unknown_rejected_without_echo",
			raw:     "sk_secret_staging_value",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, err := ParseEnvironment(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseEnvironment(%q) = %q, nil; want error", tc.raw, env)
				}
				msg := err.Error()
				if !strings.Contains(msg, "production") || !strings.Contains(msg, "sandbox") {
					t.Fatalf("error %q must list accepted environments", msg)
				}
				if strings.Contains(msg, "sk_secret_staging_value") {
					t.Fatalf("error %q leaked raw input", msg)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseEnvironment(%q) error = %v", tc.raw, err)
			}
			if env != tc.wantEnv {
				t.Fatalf("ParseEnvironment(%q) = %q, want %q", tc.raw, env, tc.wantEnv)
			}
			if gotURL := env.BaseURL(); gotURL != tc.wantURL {
				t.Fatalf("env.BaseURL() = %q, want %q", gotURL, tc.wantURL)
			}
		})
	}

	if got := Environment("unknown").BaseURL(); got != "" {
		t.Fatalf("Environment(%q).BaseURL() = %q, want empty", "unknown", got)
	}
}

// TestWithEnvironmentPrecedence proves default production URL, sandbox
// selection, WithBaseURL precedence regardless of option order, and invalid
// environment rejection.
func TestWithEnvironmentPrecedence(t *testing.T) {
	t.Parallel()

	custom := "https://custom.asaas.example/v2"
	cases := []struct {
		name    string
		opts    []Option
		wantURL string
		wantErr bool
	}{
		{
			name:    "default_is_production",
			opts:    nil,
			wantURL: Production.BaseURL(),
		},
		{
			name:    "sandbox_environment",
			opts:    []Option{WithEnvironment(Sandbox)},
			wantURL: Sandbox.BaseURL(),
		},
		{
			name:    "base_url_wins_after_environment",
			opts:    []Option{WithEnvironment(Sandbox), WithBaseURL(custom)},
			wantURL: custom,
		},
		{
			name:    "base_url_wins_before_environment",
			opts:    []Option{WithBaseURL(custom), WithEnvironment(Sandbox)},
			wantURL: custom,
		},
		{
			name:    "unknown_environment_fails",
			opts:    []Option{WithEnvironment(Environment("staging"))},
			wantErr: true,
		},
		{
			name:    "empty_environment_fails",
			opts:    []Option{WithEnvironment("")},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, err := NewClient(tc.opts...)
			if tc.wantErr {
				if err == nil {
					t.Fatal("NewClient() = nil error, want error")
				}
				if !strings.Contains(err.Error(), "production") || !strings.Contains(err.Error(), "sandbox") {
					t.Fatalf("error %q must list accepted environments", err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}
			if got := c.baseURL.String(); got != tc.wantURL {
				t.Fatalf("baseURL = %q, want %q", got, tc.wantURL)
			}
		})
	}
}

// TestNewClientFromEnvEnvironment proves ASAAS_ENVIRONMENT loading, precedence
// with ASAAS_BASE_URL and explicit options, and safe error messages.
func TestNewClientFromEnvEnvironment(t *testing.T) {
	t.Run("reads_sandbox_from_env", func(t *testing.T) {
		t.Setenv(envAPIKey, "sk_test_env")
		t.Setenv(envEnvironment, "sandbox")
		t.Setenv(envBaseURL, "")

		c, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v", err)
		}
		if got := c.baseURL.String(); got != Sandbox.BaseURL() {
			t.Fatalf("baseURL = %q, want %q", got, Sandbox.BaseURL())
		}
	})

	t.Run("explicit_environment_overrides_env", func(t *testing.T) {
		t.Setenv(envAPIKey, "sk_test_env")
		t.Setenv(envEnvironment, "sandbox")
		t.Setenv(envBaseURL, "")

		c, err := NewClientFromEnv(WithEnvironment(Production))
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v", err)
		}
		if got := c.baseURL.String(); got != Production.BaseURL() {
			t.Fatalf("baseURL = %q, want %q", got, Production.BaseURL())
		}
	})

	t.Run("base_url_env_wins_over_environment_env", func(t *testing.T) {
		t.Setenv(envAPIKey, "sk_test_env")
		t.Setenv(envEnvironment, "sandbox")
		t.Setenv(envBaseURL, "https://override.asaas.example/v1")

		c, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v", err)
		}
		if got := c.baseURL.String(); got != "https://override.asaas.example/v1" {
			t.Fatalf("baseURL = %q, want override URL", got)
		}
	})

	t.Run("invalid_environment_env_does_not_leak_value", func(t *testing.T) {
		t.Setenv(envAPIKey, "sk_test_env")
		t.Setenv(envEnvironment, "secret_misplaced_token")
		t.Setenv(envBaseURL, "")

		_, err := NewClientFromEnv()
		if err == nil {
			t.Fatal("NewClientFromEnv() = nil error, want error")
		}
		if errors.Is(err, ErrMissingCredentials) {
			t.Fatalf("unexpected ErrMissingCredentials: %v", err)
		}
		msg := err.Error()
		if !strings.Contains(msg, "production") || !strings.Contains(msg, "sandbox") {
			t.Fatalf("error %q must list accepted environments", msg)
		}
		if strings.Contains(msg, "secret_misplaced_token") {
			t.Fatalf("error %q leaked raw ASAAS_ENVIRONMENT value", msg)
		}
	})
}

// TestNewClientAPIKeyEnvironmentPrefix verifies that documented Asaas API key
// prefixes ($aact_prod_ and $aact_hmlg_) are validated against the chosen
// environment when WithBaseURL is not set, without leaking the key, while
// unknown prefixes and explicit WithBaseURL overrides pass.
func TestNewClientAPIKeyEnvironmentPrefix(t *testing.T) {
	t.Parallel()

	prodKey := "$aact_prod_secret_production_key_123"
	sandboxKey := "$aact_hmlg_secret_sandbox_key_456"
	legacyKey := "$aact_legacy_example"

	t.Run("sandbox_key_rejected_in_production", func(t *testing.T) {
		t.Parallel()
		_, err := NewClient(WithAuth(APIKeyAuth(NewSecret(sandboxKey))))
		if !errors.Is(err, ErrEnvironmentMismatch) {
			t.Fatalf("err = %v, want ErrEnvironmentMismatch", err)
		}
		if strings.Contains(err.Error(), sandboxKey) || strings.Contains(err.Error(), "secret_sandbox_key_456") {
			t.Fatalf("error leaked API key: %q", err.Error())
		}
	})

	t.Run("production_key_rejected_in_sandbox", func(t *testing.T) {
		t.Parallel()
		_, err := NewClient(
			WithEnvironment(Sandbox),
			WithAuth(APIKeyAuth(NewSecret(prodKey))),
		)
		if !errors.Is(err, ErrEnvironmentMismatch) {
			t.Fatalf("err = %v, want ErrEnvironmentMismatch", err)
		}
		if strings.Contains(err.Error(), prodKey) || strings.Contains(err.Error(), "secret_production_key_123") {
			t.Fatalf("error leaked API key: %q", err.Error())
		}
	})

	t.Run("matching_prefixes_allowed", func(t *testing.T) {
		t.Parallel()
		if _, err := NewClient(WithAuth(APIKeyAuth(NewSecret(prodKey)))); err != nil {
			t.Fatalf("prod key in production: %v", err)
		}
		if _, err := NewClient(WithEnvironment(Sandbox), WithAuth(APIKeyAuth(NewSecret(sandboxKey)))); err != nil {
			t.Fatalf("sandbox key in sandbox: %v", err)
		}
	})

	t.Run("unknown_prefix_allowed_in_both_environments", func(t *testing.T) {
		t.Parallel()
		if _, err := NewClient(WithAuth(APIKeyAuth(NewSecret(legacyKey)))); err != nil {
			t.Fatalf("legacy key in production: %v", err)
		}
		if _, err := NewClient(WithEnvironment(Sandbox), WithAuth(APIKeyAuth(NewSecret(legacyKey)))); err != nil {
			t.Fatalf("legacy key in sandbox: %v", err)
		}
	})

	t.Run("custom_base_url_skips_prefix_check", func(t *testing.T) {
		t.Parallel()
		if _, err := NewClient(
			WithEnvironment(Production),
			WithBaseURL("https://proxy.example.com/v3"),
			WithAuth(APIKeyAuth(NewSecret(sandboxKey))),
		); err != nil {
			t.Fatalf("mismatched key with WithBaseURL should pass: %v", err)
		}
	})
}
