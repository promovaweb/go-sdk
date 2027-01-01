package hotmart

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Environment variable names read by [NewClientFromEnv].
const (
	// envClientID is the environment variable holding the Hotmart OAuth 2.0
	// client_id.
	envClientID = "HOTMART_CLIENT_ID"
	// envClientSecret is the environment variable holding the Hotmart OAuth 2.0
	// client_secret.
	envClientSecret = "HOTMART_CLIENT_SECRET" //nolint:gosec // environment variable name, not a credential
	// envBasic is the optional environment variable holding the Base64 Basic
	// credential generated in the Hotmart panel.
	envBasic = "HOTMART_BASIC"
	// envAccessToken is the environment variable holding an external Bearer
	// access token (used when HOTMART_CLIENT_ID and HOTMART_CLIENT_SECRET are
	// not set).
	envAccessToken = "HOTMART_ACCESS_TOKEN" //nolint:gosec // environment variable name, not a credential
	// envTokenURL is the optional environment variable overriding the OAuth 2.0
	// token URL (default [DefaultTokenURL]).
	envTokenURL = "HOTMART_TOKEN_URL" //nolint:gosec // environment variable name, not a credential
	// envEnvironment is the environment variable selecting the Hotmart API
	// environment ("production" or "sandbox").
	envEnvironment = "HOTMART_ENVIRONMENT"
	// envBaseURL is the environment variable overriding the Hotmart API base URL.
	envBaseURL = "HOTMART_BASE_URL"
	// envTimeout is the environment variable overriding the per-attempt timeout
	// using Go [time.ParseDuration] syntax.
	envTimeout = "HOTMART_TIMEOUT"
)

// ErrMissingCredentials is returned by [NewClientFromEnv] when neither
// environment credentials nor an explicit [WithAuth] option is configured.
var ErrMissingCredentials = errors.New("hotmart: missing credentials")

// NewClientFromEnv constructs a [Client] configured from environment
// variables:
//   - HOTMART_CLIENT_ID and HOTMART_CLIENT_SECRET (with optional HOTMART_BASIC
//     and HOTMART_TOKEN_URL) configure OAuth 2.0 [ClientCredentials];
//   - HOTMART_ACCESS_TOKEN configures static [BearerAuth] when client
//     credentials are not set;
//   - HOTMART_ENVIRONMENT selects "production" or "sandbox";
//   - HOTMART_BASE_URL overrides the API base URL;
//   - HOTMART_TIMEOUT overrides the per-attempt timeout.
//
// Explicit [Option] values passed in opts take precedence over environment
// variables. It returns [ErrMissingCredentials] if no authentication is
// configured by either the environment or opts.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	var envOpts []Option

	clientID := strings.TrimSpace(os.Getenv(envClientID))
	clientSecret := strings.TrimSpace(os.Getenv(envClientSecret))
	basic := strings.TrimSpace(os.Getenv(envBasic))
	tokenURL := strings.TrimSpace(os.Getenv(envTokenURL))
	accessToken := strings.TrimSpace(os.Getenv(envAccessToken))

	if clientID != "" || clientSecret != "" {
		if clientID == "" || clientSecret == "" {
			return nil, fmt.Errorf("hotmart: both %s and %s must be set", envClientID, envClientSecret)
		}
		ccCfg := ClientCredentialsConfig{
			TokenURL:     tokenURL,
			ClientID:     clientID,
			ClientSecret: NewSecret(clientSecret),
		}
		if basic != "" {
			ccCfg.Basic = NewSecret(basic)
		}
		src, err := ClientCredentials(ccCfg)
		if err != nil {
			return nil, err
		}
		envOpts = append(envOpts, WithAuth(TokenAuth(src)))
	} else if accessToken != "" {
		envOpts = append(envOpts, WithAuth(BearerAuth(NewSecret(accessToken))))
	}

	if rawEnv, ok := os.LookupEnv(envEnvironment); ok && strings.TrimSpace(rawEnv) != "" {
		env, err := ParseEnvironment(rawEnv)
		if err != nil {
			// Do not quote the value, which may be a misplaced credential.
			return nil, fmt.Errorf("hotmart: invalid %s: valid values are production, sandbox", envEnvironment)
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
			return nil, fmt.Errorf("hotmart: invalid %s: want a duration such as 30s", envTimeout)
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
