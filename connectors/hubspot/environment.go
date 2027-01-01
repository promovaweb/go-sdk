package hubspot

import (
	"errors"
	"strings"
)

// sandboxBaseURL is the HubSpot sandbox API base URL. HubSpot uses the same
// host (https://api.hubapi.com) for production and sandbox/developer test
// accounts, differentiated by the account's access token.
const sandboxBaseURL = "https://api.hubapi.com"

// Environment identifies a target HubSpot API deployment environment.
type Environment string

// Supported HubSpot API environments.
const (
	// Production selects the HubSpot production API environment.
	Production Environment = "production"
	// Sandbox selects a HubSpot sandbox or developer test account environment.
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
		return "", errors.New("hubspot: unknown environment (valid: production, sandbox)")
	}
}

// WithEnvironment selects the target HubSpot API [Environment] ([Production] or
// [Sandbox]). [Production] is the default. An explicit [WithBaseURL] always
// takes precedence over [WithEnvironment], regardless of option order.
func WithEnvironment(env Environment) Option {
	return func(c *config) error {
		switch env {
		case Production, Sandbox:
			c.env = env
			return nil
		default:
			return errors.New("hubspot: unknown environment (valid: production, sandbox)")
		}
	}
}
