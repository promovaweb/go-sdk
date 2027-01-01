package mautic

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Environment variable names read by [NewClientFromEnv].
const (
	// envBaseURL is the environment variable holding the Mautic instance URL.
	envBaseURL = "MAUTIC_BASE_URL"
	// envAllowInsecureHTTP enables plain HTTP for non-loopback hosts when true.
	envAllowInsecureHTTP = "MAUTIC_ALLOW_INSECURE_HTTP"
	// envUsername is the environment variable holding the Basic Auth username.
	envUsername = "MAUTIC_USERNAME"
	// envPassword is the environment variable holding the Basic Auth password.
	envPassword = "MAUTIC_PASSWORD" //nolint:gosec // environment variable name, not a credential
	// envClientID is the environment variable holding the OAuth 2.0 client ID.
	envClientID = "MAUTIC_CLIENT_ID"
	// envClientSecret is the environment variable holding the OAuth 2.0 client secret.
	envClientSecret = "MAUTIC_CLIENT_SECRET" //nolint:gosec // environment variable name, not a credential
	// envAccessToken is the environment variable holding a pre-issued OAuth 2.0 bearer token.
	envAccessToken = "MAUTIC_ACCESS_TOKEN" //nolint:gosec // environment variable name, not a credential
	// envTimeout is the environment variable overriding the per-attempt timeout
	// using Go [time.ParseDuration] syntax.
	envTimeout = "MAUTIC_TIMEOUT"
)

// ErrMissingCredentials is returned by [NewClientFromEnv] when neither
// environment variables nor an explicit [WithAuth] option provide credentials.
var ErrMissingCredentials = errors.New("mautic: missing credentials")

// NewClientFromEnv constructs a [Client] configured from MAUTIC_BASE_URL,
// MAUTIC_ALLOW_INSECURE_HTTP, MAUTIC_TIMEOUT, and authentication variables:
//   - MAUTIC_ACCESS_TOKEN (Bearer token)
//   - MAUTIC_CLIENT_ID + MAUTIC_CLIENT_SECRET (OAuth 2.0 client credentials)
//   - MAUTIC_USERNAME + MAUTIC_PASSWORD (HTTP Basic Auth)
//
// Explicit [Option] values passed in opts take precedence over environment
// variables. It returns [ErrMissingBaseURL] if no base URL is configured and
// [ErrMissingCredentials] if no authentication is configured.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	var envOpts []Option
	var allowInsecure bool

	if rawInsecure, ok := os.LookupEnv(envAllowInsecureHTTP); ok && strings.TrimSpace(rawInsecure) != "" {
		v, err := strconv.ParseBool(strings.TrimSpace(rawInsecure))
		if err != nil {
			return nil, fmt.Errorf("mautic: invalid %s: want a boolean value", envAllowInsecureHTTP)
		}
		allowInsecure = v
		if v {
			envOpts = append(envOpts, WithAllowInsecureHTTP())
		}
	}

	rawBase := strings.TrimSpace(os.Getenv(envBaseURL))
	if rawBase != "" {
		envOpts = append(envOpts, WithBaseURL(rawBase))
	}

	if rawTimeout, ok := os.LookupEnv(envTimeout); ok && strings.TrimSpace(rawTimeout) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(rawTimeout))
		if err != nil {
			// Do not quote the value, which may be a misplaced credential.
			return nil, fmt.Errorf("mautic: invalid %s: want a duration such as 30s", envTimeout)
		}
		envOpts = append(envOpts, WithTimeout(d))
	}

	// Build a temporary config with env + caller opts to know the effective
	// base URL and allowInsecureHTTP when constructing OAuth2 client credentials.
	combined := make([]Option, 0, len(envOpts)+len(opts)+1)
	combined = append(combined, envOpts...)

	token := strings.TrimSpace(os.Getenv(envAccessToken))
	clientID := strings.TrimSpace(os.Getenv(envClientID))
	clientSecret := strings.TrimSpace(os.Getenv(envClientSecret))
	username := strings.TrimSpace(os.Getenv(envUsername))
	password := os.Getenv(envPassword)

	switch {
	case token != "":
		combined = append(combined, WithAuth(BearerAuth(NewSecret(token))))
	case clientID != "" && clientSecret != "":
		// Resolve effective base URL (caller opts may override MAUTIC_BASE_URL).
		probe := config{allowInsecureHTTP: allowInsecure}
		for _, opt := range envOpts {
			_ = opt(&probe)
		}
		for _, opt := range opts {
			if opt != nil {
				_ = opt(&probe)
			}
		}
		if probe.hasBaseURL {
			u, err := parseAndValidateBaseURL(probe.rawBaseURL, probe.allowInsecureHTTP)
			if err == nil {
				tokenURL := strings.TrimRight(u.String(), "/") + "/oauth/v2/token"
				ts, tsErr := ClientCredentials(ClientCredentialsConfig{
					TokenURL:          tokenURL,
					ClientID:          clientID,
					ClientSecret:      NewSecret(clientSecret),
					AllowInsecureHTTP: probe.allowInsecureHTTP,
					HTTPClient:        probe.httpClient,
				})
				if tsErr == nil {
					combined = append(combined, WithAuth(TokenAuth(ts)))
				}
			}
		}
	case username != "" || password != "":
		combined = append(combined, WithAuth(BasicAuth(username, NewSecret(password))))
	}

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
