package supabase

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Environment variable names read by client constructors from the environment.
const (
	// envAccessToken holds the Supabase Management API personal access token.
	envAccessToken = "SUPABASE_ACCESS_TOKEN" //nolint:gosec // environment variable name, not a credential
	// envManagementBaseURL overrides the Supabase Management API base URL.
	envManagementBaseURL = "SUPABASE_MANAGEMENT_BASE_URL"
	// envProjectURL holds the Supabase project URL (Cloud or self-hosted).
	envProjectURL = "SUPABASE_PROJECT_URL"
	// envAPIKey holds the Supabase project API key (sb_secret_ or sb_publishable_).
	envAPIKey = "SUPABASE_API_KEY" //nolint:gosec // environment variable name, not a credential
	// envUserToken holds an optional Supabase Auth user JWT.
	envUserToken = "SUPABASE_USER_TOKEN" //nolint:gosec // environment variable name, not a credential
	// envTimeout overrides the per-attempt timeout using [time.ParseDuration] syntax.
	envTimeout = "SUPABASE_TIMEOUT"
)

// ErrMissingCredentials is returned by environment-based client constructors
// when required credentials are not provided via environment variables or
// explicit options.
var ErrMissingCredentials = errors.New("supabase: missing credentials")

// NewManagementClientFromEnv constructs a [ManagementClient] from
// SUPABASE_ACCESS_TOKEN, SUPABASE_MANAGEMENT_BASE_URL, and SUPABASE_TIMEOUT.
// Explicit options in opts take precedence over environment variables. It
// returns [ErrMissingCredentials] when no authentication is configured.
func NewManagementClientFromEnv(opts ...ManagementOption) (*ManagementClient, error) {
	var envOpts []ManagementOption

	if rawTok, ok := os.LookupEnv(envAccessToken); ok && strings.TrimSpace(rawTok) != "" {
		envOpts = append(envOpts, WithAccessToken(NewSecret(strings.TrimSpace(rawTok))))
	}
	if rawBase, ok := os.LookupEnv(envManagementBaseURL); ok && strings.TrimSpace(rawBase) != "" {
		envOpts = append(envOpts, WithBaseURL(rawBase))
	}
	if rawTimeout, ok := os.LookupEnv(envTimeout); ok && strings.TrimSpace(rawTimeout) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(rawTimeout))
		if err != nil {
			// Do not quote the value, which may be a misplaced credential.
			return nil, fmt.Errorf("supabase: invalid %s: want a duration such as 30s", envTimeout)
		}
		envOpts = append(envOpts, WithTimeout(d))
	}

	combined := make([]ManagementOption, 0, len(envOpts)+len(opts))
	combined = append(combined, envOpts...)
	combined = append(combined, opts...)

	client, err := NewManagementClient(combined...)
	if err != nil {
		return nil, err
	}
	if client.tr.auth == nil {
		return nil, ErrMissingCredentials
	}
	return client, nil
}

// projectEnvOptions collects [ProjectOption] values from SUPABASE_PROJECT_URL,
// SUPABASE_API_KEY, SUPABASE_USER_TOKEN, and SUPABASE_TIMEOUT.
func projectEnvOptions() ([]ProjectOption, error) {
	var envOpts []ProjectOption
	if rawURL, ok := os.LookupEnv(envProjectURL); ok && strings.TrimSpace(rawURL) != "" {
		envOpts = append(envOpts, WithProjectURL(rawURL))
	}
	if rawKey, ok := os.LookupEnv(envAPIKey); ok && strings.TrimSpace(rawKey) != "" {
		envOpts = append(envOpts, WithAPIKey(NewSecret(strings.TrimSpace(rawKey))))
	}
	if rawUser, ok := os.LookupEnv(envUserToken); ok && strings.TrimSpace(rawUser) != "" {
		envOpts = append(envOpts, WithUserToken(NewSecret(strings.TrimSpace(rawUser))))
	}
	if rawTimeout, ok := os.LookupEnv(envTimeout); ok && strings.TrimSpace(rawTimeout) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(rawTimeout))
		if err != nil {
			return nil, fmt.Errorf("supabase: invalid %s: want a duration such as 30s", envTimeout)
		}
		envOpts = append(envOpts, WithTimeout(d))
	}
	return envOpts, nil
}

// NewQueuesClientFromEnv constructs a [QueuesClient] from
// SUPABASE_PROJECT_URL, SUPABASE_API_KEY, SUPABASE_USER_TOKEN, and
// SUPABASE_TIMEOUT. Explicit options in opts take precedence over environment
// variables.
func NewQueuesClientFromEnv(opts ...ProjectOption) (*QueuesClient, error) {
	envOpts, err := projectEnvOptions()
	if err != nil {
		return nil, err
	}
	combined := make([]ProjectOption, 0, len(envOpts)+len(opts))
	combined = append(combined, envOpts...)
	combined = append(combined, opts...)
	return NewQueuesClient(combined...)
}

// NewFunctionsClientFromEnv constructs a [FunctionsClient] from
// SUPABASE_PROJECT_URL, SUPABASE_API_KEY, SUPABASE_USER_TOKEN, and
// SUPABASE_TIMEOUT. Explicit options in opts take precedence over environment
// variables.
func NewFunctionsClientFromEnv(opts ...ProjectOption) (*FunctionsClient, error) {
	envOpts, err := projectEnvOptions()
	if err != nil {
		return nil, err
	}
	combined := make([]ProjectOption, 0, len(envOpts)+len(opts))
	combined = append(combined, envOpts...)
	combined = append(combined, opts...)
	return NewFunctionsClient(combined...)
}
