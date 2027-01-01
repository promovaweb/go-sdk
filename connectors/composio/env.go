package composio

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Environment variable names read by [NewClientFromEnv].
const (
	// envAPIKey is the environment variable holding the Composio project API key.
	envAPIKey = "COMPOSIO_API_KEY" //nolint:gosec // environment variable name, not a credential
	// envOrgAPIKey is the environment variable holding the Composio organization
	// API key.
	envOrgAPIKey = "COMPOSIO_ORG_API_KEY" //nolint:gosec // environment variable name, not a credential
	// envUserAPIKey is the environment variable holding the Composio user API key.
	envUserAPIKey = "COMPOSIO_USER_API_KEY" //nolint:gosec // environment variable name, not a credential
	// envBaseURL is the environment variable overriding the Composio API base URL.
	envBaseURL = "COMPOSIO_BASE_URL"
	// envTimeout is the environment variable overriding the per-attempt timeout
	// using Go [time.ParseDuration] syntax.
	envTimeout = "COMPOSIO_TIMEOUT"
)

// ErrMissingCredentials is returned by [NewClientFromEnv] when no API key or
// [WithAuth] option provides credentials, or by an API call when the route
// requires a key scheme that was not configured on [Client].
var ErrMissingCredentials = errors.New("composio: missing credentials")

// NewClientFromEnv constructs a [Client] configured from COMPOSIO_API_KEY,
// COMPOSIO_ORG_API_KEY, COMPOSIO_USER_API_KEY, COMPOSIO_BASE_URL, and
// COMPOSIO_TIMEOUT. Explicit [Option] values passed in opts take precedence
// over environment variables. It returns [ErrMissingCredentials] if no key or
// [WithAuth] option is configured by either the environment or opts.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	var envOpts []Option

	if rawKey, ok := os.LookupEnv(envAPIKey); ok && strings.TrimSpace(rawKey) != "" {
		envOpts = append(envOpts, WithAPIKey(NewSecret(strings.TrimSpace(rawKey))))
	}
	if rawOrgKey, ok := os.LookupEnv(envOrgAPIKey); ok && strings.TrimSpace(rawOrgKey) != "" {
		envOpts = append(envOpts, WithOrgAPIKey(NewSecret(strings.TrimSpace(rawOrgKey))))
	}
	if rawUserKey, ok := os.LookupEnv(envUserAPIKey); ok && strings.TrimSpace(rawUserKey) != "" {
		envOpts = append(envOpts, WithUserAPIKey(NewSecret(strings.TrimSpace(rawUserKey))))
	}
	if rawBase, ok := os.LookupEnv(envBaseURL); ok && strings.TrimSpace(rawBase) != "" {
		envOpts = append(envOpts, WithBaseURL(rawBase))
	}
	if rawTimeout, ok := os.LookupEnv(envTimeout); ok && strings.TrimSpace(rawTimeout) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(rawTimeout))
		if err != nil {
			// The parse error quotes the value, which may be a misplaced credential.
			return nil, fmt.Errorf("composio: invalid %s: want a duration such as 30s", envTimeout)
		}
		envOpts = append(envOpts, WithTimeout(d))
	}

	combined := make([]Option, 0, len(envOpts)+len(opts))
	combined = append(combined, envOpts...)
	combined = append(combined, opts...)

	client, err := NewClient(combined...)
	if err != nil {
		return nil, err
	}
	if client.apiKey.IsZero() && client.orgAPIKey.IsZero() && client.userAPIKey.IsZero() && client.auth == nil {
		return nil, ErrMissingCredentials
	}
	return client, nil
}
