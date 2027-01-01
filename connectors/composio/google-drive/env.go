package drive

import (
	"os"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Environment variable names read by [NewClientFromEnv] in addition to the
// Composio base variables (COMPOSIO_API_KEY, COMPOSIO_BASE_URL, COMPOSIO_TIMEOUT).
const (
	// envConnectedAccountID is the optional environment variable holding the
	// default Composio connected account ID for Google Drive.
	envConnectedAccountID = "COMPOSIO_GOOGLEDRIVE_CONNECTED_ACCOUNT_ID"
	// envUserID is the optional environment variable holding the default
	// Composio end-user ID for Google Drive tool executions.
	envUserID = "COMPOSIO_GOOGLEDRIVE_USER_ID"
	// envVersion is the optional environment variable overriding [DefaultVersion].
	envVersion = "COMPOSIO_GOOGLEDRIVE_VERSION"
)

// NewClientFromEnv creates a Composio connection via
// [composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
// environment variables) and returns a configured Google Drive [Client].
//
// It also reads optional Google Drive defaults from
// COMPOSIO_GOOGLEDRIVE_CONNECTED_ACCOUNT_ID, COMPOSIO_GOOGLEDRIVE_USER_ID, and
// COMPOSIO_GOOGLEDRIVE_VERSION. Explicit [Option] values passed in opts take
// precedence over environment variables.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	base, err := composio.NewClientFromEnv()
	if err != nil {
		return nil, err
	}

	var envOpts []Option
	if v, ok := os.LookupEnv(envConnectedAccountID); ok && strings.TrimSpace(v) != "" {
		envOpts = append(envOpts, WithConnectedAccountID(v))
	}
	if v, ok := os.LookupEnv(envUserID); ok && strings.TrimSpace(v) != "" {
		envOpts = append(envOpts, WithUserID(v))
	}
	if v, ok := os.LookupEnv(envVersion); ok && strings.TrimSpace(v) != "" {
		envOpts = append(envOpts, WithVersion(v))
	}

	combined := make([]Option, 0, len(envOpts)+len(opts))
	combined = append(combined, envOpts...)
	combined = append(combined, opts...)

	return NewClient(base, combined...)
}
