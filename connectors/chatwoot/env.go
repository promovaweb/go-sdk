package chatwoot

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Environment variable names read by FromEnv constructors.
const (
	// envBaseURL holds the required Chatwoot instance base URL.
	envBaseURL = "CHATWOOT_BASE_URL"
	// envAPIToken holds the User or Agent Bot token for Application API calls.
	envAPIToken = "CHATWOOT_API_TOKEN" //nolint:gosec // environment variable name, not a credential
	// envPlatformToken holds the Platform App token for Platform API calls.
	envPlatformToken = "CHATWOOT_PLATFORM_TOKEN" //nolint:gosec // environment variable name, not a credential
	// envAuthHeader selects the auth header mode: "bearer" (default) or "api_key".
	envAuthHeader = "CHATWOOT_AUTH_HEADER"
	// envTimeout overrides the per-attempt timeout using Go duration syntax.
	envTimeout = "CHATWOOT_TIMEOUT"
	// envAllowInsecureHTTP enables plain HTTP for non-loopback hosts when set to
	// "true" or "1".
	envAllowInsecureHTTP = "CHATWOOT_ALLOW_INSECURE_HTTP"
)

// NewClientFromEnv constructs an Application API [*Client] from
// CHATWOOT_BASE_URL, CHATWOOT_API_TOKEN, CHATWOOT_AUTH_HEADER,
// CHATWOOT_TIMEOUT, and CHATWOOT_ALLOW_INSECURE_HTTP. Explicit options in opts
// take precedence over environment variables.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	envOpts, err := commonEnvOptions()
	if err != nil {
		return nil, err
	}
	if rawToken, ok := os.LookupEnv(envAPIToken); ok && strings.TrimSpace(rawToken) != "" {
		authOpt, err := buildTokenEnvOption(strings.TrimSpace(rawToken))
		if err != nil {
			return nil, err
		}
		envOpts = append(envOpts, authOpt)
	}
	combined := make([]Option, 0, len(envOpts)+len(opts))
	combined = append(combined, envOpts...)
	combined = append(combined, opts...)
	return NewClient(combined...)
}

// NewPlatformClientFromEnv constructs a Platform API [*PlatformClient] from
// CHATWOOT_BASE_URL, CHATWOOT_PLATFORM_TOKEN, CHATWOOT_AUTH_HEADER,
// CHATWOOT_TIMEOUT, and CHATWOOT_ALLOW_INSECURE_HTTP. Explicit options in opts
// take precedence over environment variables.
func NewPlatformClientFromEnv(opts ...Option) (*PlatformClient, error) {
	envOpts, err := commonEnvOptions()
	if err != nil {
		return nil, err
	}
	if rawToken, ok := os.LookupEnv(envPlatformToken); ok && strings.TrimSpace(rawToken) != "" {
		authOpt, err := buildTokenEnvOption(strings.TrimSpace(rawToken))
		if err != nil {
			return nil, err
		}
		envOpts = append(envOpts, authOpt)
	}
	combined := make([]Option, 0, len(envOpts)+len(opts))
	combined = append(combined, envOpts...)
	combined = append(combined, opts...)
	return NewPlatformClient(combined...)
}

// NewPublicClientFromEnv constructs a Client API [*PublicClient] from
// CHATWOOT_BASE_URL, CHATWOOT_TIMEOUT, and CHATWOOT_ALLOW_INSECURE_HTTP. It
// never reads authentication tokens and rejects any authentication options.
func NewPublicClientFromEnv(opts ...Option) (*PublicClient, error) {
	envOpts, err := commonEnvOptions()
	if err != nil {
		return nil, err
	}
	combined := make([]Option, 0, len(envOpts)+len(opts))
	combined = append(combined, envOpts...)
	combined = append(combined, opts...)
	return NewPublicClient(combined...)
}

// commonEnvOptions parses shared environment variables (base URL, timeout,
// allow insecure HTTP) without touching any credential variables.
func commonEnvOptions() ([]Option, error) {
	var envOpts []Option
	if rawBase, ok := os.LookupEnv(envBaseURL); ok && strings.TrimSpace(rawBase) != "" {
		envOpts = append(envOpts, WithBaseURL(strings.TrimSpace(rawBase)))
	}
	if rawInsecure, ok := os.LookupEnv(envAllowInsecureHTTP); ok && strings.TrimSpace(rawInsecure) != "" {
		switch strings.ToLower(strings.TrimSpace(rawInsecure)) {
		case "true", "1":
			envOpts = append(envOpts, WithAllowInsecureHTTP())
		case "false", "0":
			// Keep default HTTPS enforcement.
		default:
			return nil, fmt.Errorf("chatwoot: invalid %s: valid values are true, false, 1, 0", envAllowInsecureHTTP)
		}
	}
	if rawTimeout, ok := os.LookupEnv(envTimeout); ok && strings.TrimSpace(rawTimeout) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(rawTimeout))
		if err != nil {
			return nil, fmt.Errorf("chatwoot: invalid %s: want a duration such as 30s", envTimeout)
		}
		envOpts = append(envOpts, WithTimeout(d))
	}
	return envOpts, nil
}

// buildTokenEnvOption selects Bearer or legacy api_access_token authentication
// for rawToken according to CHATWOOT_AUTH_HEADER.
func buildTokenEnvOption(rawToken string) (Option, error) {
	tok := NewSecret(rawToken)
	mode := "bearer"
	if rawMode, ok := os.LookupEnv(envAuthHeader); ok && strings.TrimSpace(rawMode) != "" {
		mode = strings.ToLower(strings.TrimSpace(rawMode))
	}
	switch mode {
	case "bearer":
		return WithBearerToken(tok), nil
	case "api_key", "api_access_token":
		return WithAPIKey(tok), nil
	default:
		return nil, fmt.Errorf("chatwoot: invalid %s: valid values are bearer, api_key", envAuthHeader)
	}
}
