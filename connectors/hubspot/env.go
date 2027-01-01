package hubspot

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Environment variable names read by [NewClientFromEnv].
const (
	// envAccessToken is the environment variable holding the HubSpot Private App
	// or OAuth access token.
	envAccessToken = "HUBSPOT_ACCESS_TOKEN" //nolint:gosec // environment variable name, not a credential
	// envEnvironment is the environment variable selecting the HubSpot API
	// environment ("production" or "sandbox").
	envEnvironment = "HUBSPOT_ENVIRONMENT"
	// envBaseURL is the environment variable overriding the HubSpot API base URL.
	envBaseURL = "HUBSPOT_BASE_URL"
	// envTimeout is the environment variable overriding the per-attempt timeout
	// using Go [time.ParseDuration] syntax.
	envTimeout = "HUBSPOT_TIMEOUT"
)

// ErrMissingCredentials is returned by [NewClientFromEnv] when neither
// HUBSPOT_ACCESS_TOKEN nor an explicit [WithAuth]/[WithAccessToken] option
// provides credentials.
var ErrMissingCredentials = errors.New("hubspot: missing credentials")

// NewClientFromEnv constructs a [Client] configured from HUBSPOT_ACCESS_TOKEN,
// HUBSPOT_ENVIRONMENT, HUBSPOT_BASE_URL, and HUBSPOT_TIMEOUT. Explicit [Option]
// values passed in opts take precedence over environment variables, and
// [WithBaseURL] (or HUBSPOT_BASE_URL) always takes precedence over
// [WithEnvironment] (or HUBSPOT_ENVIRONMENT). It returns
// [ErrMissingCredentials] if no authentication is configured by either the
// environment or opts.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	var envOpts []Option

	if rawKey, ok := os.LookupEnv(envAccessToken); ok && strings.TrimSpace(rawKey) != "" {
		envOpts = append(envOpts, WithAccessToken(NewSecret(strings.TrimSpace(rawKey))))
	}
	if rawEnv, ok := os.LookupEnv(envEnvironment); ok && strings.TrimSpace(rawEnv) != "" {
		env, err := ParseEnvironment(rawEnv)
		if err != nil {
			// Do not quote the value, which may be a misplaced credential.
			return nil, fmt.Errorf("hubspot: invalid %s: valid values are production, sandbox", envEnvironment)
		}
		envOpts = append(envOpts, WithEnvironment(env))
	}
	if rawBase, ok := os.LookupEnv(envBaseURL); ok && strings.TrimSpace(rawBase) != "" {
		envOpts = append(envOpts, WithBaseURL(rawBase))
	}
	if rawTimeout, ok := os.LookupEnv(envTimeout); ok && strings.TrimSpace(rawTimeout) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(rawTimeout))
		if err != nil {
			// The parse error quotes the value, which may be a misplaced credential.
			return nil, fmt.Errorf("hubspot: invalid %s: want a duration such as 30s", envTimeout)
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
	if client.auth == nil {
		return nil, ErrMissingCredentials
	}
	return client, nil
}
