package calendar

import (
	"os"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Environment variable names read by [NewClientFromEnv] in addition to the
// Composio base variables (COMPOSIO_API_KEY, COMPOSIO_BASE_URL, COMPOSIO_TIMEOUT).
const (
	// envConnectedAccountID is the optional environment variable holding the
	// default Composio connected account ID for Google Calendar.
	envConnectedAccountID = "COMPOSIO_GOOGLECALENDAR_CONNECTED_ACCOUNT_ID"
	// envUserID is the optional environment variable holding the default
	// Composio end-user ID for Google Calendar tool executions.
	envUserID = "COMPOSIO_GOOGLECALENDAR_USER_ID"
	// envVersion is the optional environment variable overriding [DefaultVersion].
	envVersion = "COMPOSIO_GOOGLECALENDAR_VERSION"
)

// NewClientFromEnv creates a Composio connection via
// [composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
// environment variables) and returns a configured Google Calendar [Client].
//
// It also reads optional Google Calendar defaults from
// COMPOSIO_GOOGLECALENDAR_CONNECTED_ACCOUNT_ID, COMPOSIO_GOOGLECALENDAR_USER_ID, and
// COMPOSIO_GOOGLECALENDAR_VERSION. Explicit [Option] values passed in opts take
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
