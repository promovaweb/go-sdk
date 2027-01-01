package orkesio

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Environment variable names read by [NewClientFromEnv].
const (
	// envBaseURL is the environment variable holding the Orkesio server URL.
	envBaseURL = "ORKESIO_BASE_URL"
	// envToken is the environment variable holding the Orkesio inbox token.
	envToken = "ORKESIO_TOKEN" //nolint:gosec // environment variable name, not a credential
	// envInboxID is the environment variable holding the Orkesio inbox ID.
	envInboxID = "ORKESIO_INBOX_ID"
	// envAdminToken is the environment variable holding the Orkesio admin token.
	envAdminToken = "ORKESIO_ADMIN_TOKEN" //nolint:gosec // environment variable name, not a credential
	// envTimeout is the environment variable overriding the per-attempt timeout
	// using Go [time.ParseDuration] syntax.
	envTimeout = "ORKESIO_TIMEOUT"
)

// ErrMissingCredentials is returned by [NewClientFromEnv] when neither a token
// nor an admin token is configured by the environment or explicit options.
var ErrMissingCredentials = errors.New("orkesio: missing credentials")

// NewClientFromEnv constructs a [Client] configured from ORKESIO_BASE_URL,
// ORKESIO_TOKEN, ORKESIO_INBOX_ID, ORKESIO_ADMIN_TOKEN, and ORKESIO_TIMEOUT.
// Explicit [Option] values passed in opts take precedence over environment
// variables. It returns [ErrMissingBaseURL] if no base URL is configured, and
// [ErrMissingCredentials] if neither a token nor an admin token is configured.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	var envOpts []Option

	if rawBase, ok := os.LookupEnv(envBaseURL); ok && strings.TrimSpace(rawBase) != "" {
		envOpts = append(envOpts, WithBaseURL(strings.TrimSpace(rawBase)))
	}
	if rawToken, ok := os.LookupEnv(envToken); ok && strings.TrimSpace(rawToken) != "" {
		envOpts = append(envOpts, WithToken(NewSecret(strings.TrimSpace(rawToken))))
	}
	if rawInbox, ok := os.LookupEnv(envInboxID); ok && strings.TrimSpace(rawInbox) != "" {
		envOpts = append(envOpts, WithInboxID(strings.TrimSpace(rawInbox)))
	}
	if rawAdmin, ok := os.LookupEnv(envAdminToken); ok && strings.TrimSpace(rawAdmin) != "" {
		envOpts = append(envOpts, WithAdminToken(NewSecret(strings.TrimSpace(rawAdmin))))
	}
	if rawTimeout, ok := os.LookupEnv(envTimeout); ok && strings.TrimSpace(rawTimeout) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(rawTimeout))
		if err != nil {
			// Do not quote the value, which may be a misplaced credential.
			return nil, fmt.Errorf("orkesio: invalid %s: want a duration such as 30s", envTimeout)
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
	if client.token.IsZero() && client.adminToken.IsZero() {
		return nil, ErrMissingCredentials
	}
	return client, nil
}
