package eduzz

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Environment variable names read by [NewClientFromEnv].
const (
	// envAccessToken is the environment variable holding the Eduzz bearer token.
	envAccessToken = "EDUZZ_ACCESS_TOKEN" //nolint:gosec // environment variable name, not a credential
	// envBaseURL is the environment variable overriding the Eduzz API base URL.
	envBaseURL = "EDUZZ_BASE_URL"
	// envTimeout is the environment variable overriding the per-attempt timeout
	// using Go [time.ParseDuration] syntax.
	envTimeout = "EDUZZ_TIMEOUT"
)

// ErrMissingCredentials is returned by [NewClientFromEnv] when neither
// EDUZZ_ACCESS_TOKEN nor an explicit [WithAuth] option provides credentials.
var ErrMissingCredentials = errors.New("eduzz: missing credentials")

// NewClientFromEnv constructs a [Client] configured from EDUZZ_ACCESS_TOKEN,
// EDUZZ_BASE_URL, and EDUZZ_TIMEOUT. Explicit [Option] values passed in opts
// take precedence over environment variables. It returns
// [ErrMissingCredentials] if no authentication is configured by either the
// environment or opts.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	var envOpts []Option

	if rawTok, ok := os.LookupEnv(envAccessToken); ok && strings.TrimSpace(rawTok) != "" {
		envOpts = append(envOpts, WithAuth(BearerAuth(NewSecret(strings.TrimSpace(rawTok)))))
	}
	if rawBase, ok := os.LookupEnv(envBaseURL); ok && strings.TrimSpace(rawBase) != "" {
		envOpts = append(envOpts, WithBaseURL(rawBase))
	}
	if rawTimeout, ok := os.LookupEnv(envTimeout); ok && strings.TrimSpace(rawTimeout) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(rawTimeout))
		if err != nil {
			// The parse error quotes the value, which may be a misplaced credential.
			return nil, fmt.Errorf("eduzz: invalid %s: want a duration such as 30s", envTimeout)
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
