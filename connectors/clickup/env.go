package clickup

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Environment variable names read by [NewClientFromEnv].
const (
	// envPersonalToken holds a ClickUp Personal API Token ("pk_...").
	envPersonalToken = "CLICKUP_PERSONAL_TOKEN" //nolint:gosec // environment variable name, not a credential
	// envOAuthToken holds a ClickUp OAuth 2.0 access token.
	envOAuthToken = "CLICKUP_OAUTH_TOKEN" //nolint:gosec // environment variable name, not a credential
	// envBaseURL overrides the ClickUp API base URL.
	envBaseURL = "CLICKUP_BASE_URL"
	// envTimeout overrides the per-attempt timeout using Go [time.ParseDuration] syntax.
	envTimeout = "CLICKUP_TIMEOUT"
)

// ErrMissingCredentials is returned by [NewClientFromEnv] when neither
// CLICKUP_PERSONAL_TOKEN, CLICKUP_OAUTH_TOKEN, nor an explicit authentication
// option provides credentials.
var ErrMissingCredentials = errors.New("clickup: missing credentials")

// NewClientFromEnv constructs a [Client] configured from CLICKUP_PERSONAL_TOKEN,
// CLICKUP_OAUTH_TOKEN, CLICKUP_BASE_URL, and CLICKUP_TIMEOUT. Setting both
// CLICKUP_PERSONAL_TOKEN and CLICKUP_OAUTH_TOKEN returns
// [ErrConflictingCredentials]. Explicit [Option] values passed in opts take
// precedence over environment variables. It returns [ErrMissingCredentials] if
// no authentication is configured by either the environment or opts.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	var envOpts []Option

	personalRaw, hasPersonal := os.LookupEnv(envPersonalToken)
	personal := strings.TrimSpace(personalRaw)
	oauthRaw, hasOAuth := os.LookupEnv(envOAuthToken)
	oauth := strings.TrimSpace(oauthRaw)

	if hasPersonal && personal != "" && hasOAuth && oauth != "" {
		return nil, ErrConflictingCredentials
	}
	if hasPersonal && personal != "" {
		envOpts = append(envOpts, WithPersonalToken(NewSecret(personal)))
	}
	if hasOAuth && oauth != "" {
		envOpts = append(envOpts, WithOAuthToken(NewSecret(oauth)))
	}
	if rawBase, ok := os.LookupEnv(envBaseURL); ok && strings.TrimSpace(rawBase) != "" {
		envOpts = append(envOpts, WithBaseURL(rawBase))
	}
	if rawTimeout, ok := os.LookupEnv(envTimeout); ok && strings.TrimSpace(rawTimeout) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(rawTimeout))
		if err != nil {
			// The parse error quotes the value, which may be a misplaced credential.
			return nil, fmt.Errorf("clickup: invalid %s: want a duration such as 30s", envTimeout)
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
