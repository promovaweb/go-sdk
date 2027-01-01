package hotmart

import (
	"errors"
	"strings"
)

// Default Hotmart API and OAuth 2.0 endpoint URLs.
const (
	// defaultBaseURL is the Hotmart production API base URL.
	defaultBaseURL = "https://developers.hotmart.com"
	// sandboxBaseURL is the Hotmart sandbox API base URL.
	sandboxBaseURL = "https://sandbox.hotmart.com"
	// DefaultTokenURL is the Hotmart OAuth 2.0 token endpoint URL shared by
	// production and sandbox. The credential type (production vs sandbox)
	// determines the environment of the issued access token.
	DefaultTokenURL = "https://api-sec-vlc.hotmart.com/security/oauth/token" //nolint:gosec // public OAuth endpoint URL, not a credential
)

// Environment identifies a target Hotmart API deployment environment.
// Production and Sandbox require separate credentials created in the Hotmart
// Developers panel; a credential cannot switch environments after creation.
type Environment string

// Supported Hotmart API environments.
const (
	// Production selects the Hotmart production API environment
	// (https://developers.hotmart.com).
	Production Environment = "production"
	// Sandbox selects the Hotmart sandbox API environment
	// (https://sandbox.hotmart.com).
	Sandbox Environment = "sandbox"
)

// BaseURL returns the base URL associated with e, or the empty string when e
// is not a recognized [Environment].
func (e Environment) BaseURL() string {
	switch e {
	case Production:
		return defaultBaseURL
	case Sandbox:
		return sandboxBaseURL
	default:
		return ""
	}
}

// ParseEnvironment normalizes and validates raw as an [Environment]. It
// accepts "production" and "sandbox" (case-insensitive, surrounding whitespace
// ignored) and returns a configuration error listing accepted values otherwise.
func ParseEnvironment(raw string) (Environment, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(Production):
		return Production, nil
	case string(Sandbox):
		return Sandbox, nil
	default:
		return "", errors.New("hotmart: unknown environment (valid: production, sandbox)")
	}
}

// WithEnvironment selects the target Hotmart API [Environment] ([Production] or
// [Sandbox]). [Production] is the default. An explicit [WithBaseURL] always
// takes precedence over [WithEnvironment], regardless of option order.
func WithEnvironment(env Environment) Option {
	return func(c *config) error {
		switch env {
		case Production, Sandbox:
			c.env = env
			return nil
		default:
			return errors.New("hotmart: unknown environment (valid: production, sandbox)")
		}
	}
}

// WithSandbox is a shorthand for [WithEnvironment]([Sandbox]).
func WithSandbox() Option {
	return WithEnvironment(Sandbox)
}
