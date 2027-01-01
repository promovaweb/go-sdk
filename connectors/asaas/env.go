package asaas

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Environment variable names read by [NewClientFromEnv].
const (
	// envAPIKey is the environment variable holding the Asaas API key.
	envAPIKey = "ASAAS_API_KEY" //nolint:gosec // environment variable name, not a credential
	// envEnvironment is the environment variable selecting the Asaas API
	// environment ("production" or "sandbox").
	envEnvironment = "ASAAS_ENVIRONMENT"
	// envBaseURL is the environment variable overriding the Asaas API base URL.
	envBaseURL = "ASAAS_BASE_URL"
	// envTimeout is the environment variable overriding the per-attempt timeout
	// using Go [time.ParseDuration] syntax.
	envTimeout = "ASAAS_TIMEOUT"
	// envUserAgent is the environment variable overriding the User-Agent header.
	envUserAgent = "ASAAS_USER_AGENT"
)

// ErrMissingCredentials is returned by [NewClientFromEnv] when neither
// ASAAS_API_KEY nor an explicit [WithAuth] option provides credentials.
var ErrMissingCredentials = errors.New("asaas: missing credentials")

// NewClientFromEnv constructs a [Client] configured from ASAAS_API_KEY,
// ASAAS_ENVIRONMENT, ASAAS_BASE_URL, ASAAS_TIMEOUT, and ASAAS_USER_AGENT.
// Explicit [Option] values passed in opts take precedence over environment
// variables, and [WithBaseURL] (or ASAAS_BASE_URL) always takes precedence over
// [WithEnvironment] (or ASAAS_ENVIRONMENT). It returns [ErrMissingCredentials]
// if no authentication is configured by either the environment or opts.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	var envOpts []Option

	if rawKey, ok := os.LookupEnv(envAPIKey); ok && strings.TrimSpace(rawKey) != "" {
		envOpts = append(envOpts, WithAuth(APIKeyAuth(NewSecret(strings.TrimSpace(rawKey)))))
	}
	if rawEnv, ok := os.LookupEnv(envEnvironment); ok && strings.TrimSpace(rawEnv) != "" {
		env, err := ParseEnvironment(rawEnv)
		if err != nil {
			// Do not quote the value, which may be a misplaced credential.
			return nil, fmt.Errorf("asaas: invalid %s: valid values are production, sandbox", envEnvironment)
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
			return nil, fmt.Errorf("asaas: invalid %s: want a duration such as 30s", envTimeout)
		}
		envOpts = append(envOpts, WithTimeout(d))
	}
	if rawUA, ok := os.LookupEnv(envUserAgent); ok && strings.TrimSpace(rawUA) != "" {
		envOpts = append(envOpts, WithUserAgent(strings.TrimSpace(rawUA)))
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
