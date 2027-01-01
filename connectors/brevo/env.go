package brevo

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Environment variable names read by [NewClientFromEnv].
const (
	// envAPIKey is the environment variable holding the Brevo API key.
	envAPIKey = "BREVO_API_KEY" //nolint:gosec // environment variable name, not a credential
	// envPartnerKey is the optional environment variable holding the Brevo
	// Master Account partner key.
	envPartnerKey = "BREVO_PARTNER_KEY" //nolint:gosec // environment variable name, not a credential
	// envBaseURL is the environment variable overriding the Brevo API base URL.
	envBaseURL = "BREVO_BASE_URL"
	// envTimeout is the environment variable overriding the per-attempt timeout
	// using Go [time.ParseDuration] syntax.
	envTimeout = "BREVO_TIMEOUT"
)

// ErrMissingCredentials is returned by [NewClientFromEnv] when neither
// BREVO_API_KEY, BREVO_PARTNER_KEY, nor an explicit authentication option
// provides credentials.
var ErrMissingCredentials = errors.New("brevo: missing credentials")

// NewClientFromEnv constructs a [Client] configured from BREVO_API_KEY,
// BREVO_PARTNER_KEY, BREVO_BASE_URL, and BREVO_TIMEOUT. Explicit [Option]
// values passed in opts take precedence over environment variables. It returns
// [ErrMissingCredentials] if neither API key nor partner key authentication is
// configured by the environment or opts.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	var envOpts []Option

	if rawKey, ok := os.LookupEnv(envAPIKey); ok && strings.TrimSpace(rawKey) != "" {
		envOpts = append(envOpts, WithAPIKey(NewSecret(strings.TrimSpace(rawKey))))
	}
	if rawPartner, ok := os.LookupEnv(envPartnerKey); ok && strings.TrimSpace(rawPartner) != "" {
		envOpts = append(envOpts, WithPartnerKey(NewSecret(strings.TrimSpace(rawPartner))))
	}
	if rawBase, ok := os.LookupEnv(envBaseURL); ok && strings.TrimSpace(rawBase) != "" {
		envOpts = append(envOpts, WithBaseURL(rawBase))
	}
	if rawTimeout, ok := os.LookupEnv(envTimeout); ok && strings.TrimSpace(rawTimeout) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(rawTimeout))
		if err != nil {
			// The parse error quotes the value, which may be a misplaced credential.
			return nil, fmt.Errorf("brevo: invalid %s: want a duration such as 30s", envTimeout)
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
	if client.auth == nil && client.partnerKey.IsZero() {
		return nil, ErrMissingCredentials
	}
	return client, nil
}
