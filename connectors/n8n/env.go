package n8n

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Environment variable names read by [NewClientFromEnv].
const (
	// envAPIKey is the environment variable holding the n8n Public API key.
	envAPIKey = "N8N_API_KEY" //nolint:gosec // environment variable name, not a credential
	// envBaseURL is the environment variable holding the n8n instance base URL.
	envBaseURL = "N8N_BASE_URL"
	// envWebhookURL is the optional environment variable holding a separate
	// base URL for n8n webhook calls.
	envWebhookURL = "N8N_WEBHOOK_URL"
	// envTimeout is the environment variable overriding the per-attempt timeout
	// using Go [time.ParseDuration] syntax.
	envTimeout = "N8N_TIMEOUT"
)

// ErrMissingCredentials is returned by [NewClientFromEnv] when neither
// N8N_API_KEY nor an explicit authentication option provides credentials.
var ErrMissingCredentials = errors.New("n8n: missing credentials")

// NewClientFromEnv constructs a [Client] configured from N8N_BASE_URL,
// N8N_API_KEY, N8N_WEBHOOK_URL, and N8N_TIMEOUT. Explicit [Option] values
// passed in opts take precedence over environment variables. It returns
// [ErrMissingBaseURL] if no instance URL is configured, or
// [ErrMissingCredentials] if no Public API authentication is configured.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	var envOpts []Option

	if rawBase, ok := os.LookupEnv(envBaseURL); ok && strings.TrimSpace(rawBase) != "" {
		envOpts = append(envOpts, WithBaseURL(rawBase))
	}
	if rawKey, ok := os.LookupEnv(envAPIKey); ok && strings.TrimSpace(rawKey) != "" {
		envOpts = append(envOpts, WithAPIKey(NewSecret(strings.TrimSpace(rawKey))))
	}
	if rawWebhook, ok := os.LookupEnv(envWebhookURL); ok && strings.TrimSpace(rawWebhook) != "" {
		envOpts = append(envOpts, WithWebhookBaseURL(rawWebhook))
	}
	if rawTimeout, ok := os.LookupEnv(envTimeout); ok && strings.TrimSpace(rawTimeout) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(rawTimeout))
		if err != nil {
			// Do not quote the value, which may be a misplaced credential.
			return nil, fmt.Errorf("n8n: invalid %s: want a duration such as 30s", envTimeout)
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
