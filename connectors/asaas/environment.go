package asaas

import (
	"errors"
	"strings"
)

// sandboxBaseURL is the Asaas sandbox API base URL.
const sandboxBaseURL = "https://api-sandbox.asaas.com/v3"

// Environment identifies a target Asaas API deployment environment.
type Environment string

// Supported Asaas API environments.
const (
	// Production selects the Asaas production API environment.
	Production Environment = "production"
	// Sandbox selects the Asaas sandbox API environment.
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
		return "", errors.New("asaas: unknown environment (valid: production, sandbox)")
	}
}

// WithEnvironment selects the target Asaas API [Environment] ([Production] or
// [Sandbox]). [Production] is the default. An explicit [WithBaseURL] always
// takes precedence over [WithEnvironment], regardless of option order.
func WithEnvironment(env Environment) Option {
	return func(c *config) error {
		switch env {
		case Production, Sandbox:
			c.env = env
			return nil
		default:
			return errors.New("asaas: unknown environment (valid: production, sandbox)")
		}
	}
}
