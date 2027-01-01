package instagram

import (
	"os"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Environment variable names read by [NewClientFromEnv].
const (
	// envConnectedAccountID is the environment variable holding the default
	// Composio connected account ID for Instagram (for example, "ca_...").
	envConnectedAccountID = "COMPOSIO_INSTAGRAM_CONNECTED_ACCOUNT_ID"
	// envUserID is the environment variable holding the default Composio
	// end-user ID sent with Instagram tool executions.
	envUserID = "COMPOSIO_INSTAGRAM_USER_ID"
	// envToolkitVersion is the environment variable overriding the pinned
	// Composio Instagram toolkit version.
	envToolkitVersion = "COMPOSIO_INSTAGRAM_VERSION"
)

// NewClientFromEnv creates the underlying Composio connection via
// [composio.NewClientFromEnv] (using COMPOSIO_API_KEY and optional
// COMPOSIO_BASE_URL / COMPOSIO_TIMEOUT) and constructs an Instagram [Client].
//
// It also reads optional Instagram defaults from
// COMPOSIO_INSTAGRAM_CONNECTED_ACCOUNT_ID, COMPOSIO_INSTAGRAM_USER_ID, and
// COMPOSIO_INSTAGRAM_VERSION. Explicit [Option] values passed in opts take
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
	if v, ok := os.LookupEnv(envToolkitVersion); ok && strings.TrimSpace(v) != "" {
		envOpts = append(envOpts, WithVersion(v))
	}

	combined := make([]Option, 0, len(envOpts)+len(opts))
	combined = append(combined, envOpts...)
	combined = append(combined, opts...)

	return NewClient(base, combined...)
}
