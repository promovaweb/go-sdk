package todoist

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Environment variable names read by [NewClientFromEnv].
const (
	// envAPIToken is the environment variable holding the Todoist Personal API
	// Token or OAuth 2.0 access token.
	envAPIToken = "TODOIST_API_TOKEN" //nolint:gosec // environment variable name, not a credential
	// envBaseURL is the environment variable overriding the Todoist API base URL.
	envBaseURL = "TODOIST_BASE_URL"
	// envTimeout is the environment variable overriding the per-attempt timeout
	// using Go [time.ParseDuration] syntax.
	envTimeout = "TODOIST_TIMEOUT"
)

// ErrMissingCredentials is returned by [NewClientFromEnv] when neither
// TODOIST_API_TOKEN nor an explicit authentication option provides credentials.
var ErrMissingCredentials = errors.New("todoist: missing credentials")

// NewClientFromEnv constructs a [Client] configured from TODOIST_API_TOKEN,
// TODOIST_BASE_URL, and TODOIST_TIMEOUT. Explicit [Option] values passed in
// opts take precedence over environment variables. It returns
// [ErrMissingCredentials] if no authentication is configured by either the
// environment or opts.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	var envOpts []Option

	if rawToken, ok := os.LookupEnv(envAPIToken); ok && strings.TrimSpace(rawToken) != "" {
		envOpts = append(envOpts, WithToken(NewSecret(strings.TrimSpace(rawToken))))
	}
	if rawBase, ok := os.LookupEnv(envBaseURL); ok && strings.TrimSpace(rawBase) != "" {
		envOpts = append(envOpts, WithBaseURL(rawBase))
	}
	if rawTimeout, ok := os.LookupEnv(envTimeout); ok && strings.TrimSpace(rawTimeout) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(rawTimeout))
		if err != nil {
			// The parse error quotes the value, which may be a misplaced credential.
			return nil, fmt.Errorf("todoist: invalid %s: want a duration such as 30s", envTimeout)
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
