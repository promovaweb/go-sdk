package discord

import (
	"os"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Environment variable names read by [NewBotClientFromEnv] and
// [NewUserClientFromEnv] in addition to the Composio base variables
// (COMPOSIO_API_KEY, COMPOSIO_BASE_URL, COMPOSIO_TIMEOUT).
const (
	// envBotConnectedAccountID holds the default Composio connected account ID
	// for the "discordbot" toolkit.
	envBotConnectedAccountID = "COMPOSIO_DISCORDBOT_CONNECTED_ACCOUNT_ID"
	// envBotUserID holds the default Composio end-user ID for "discordbot".
	envBotUserID = "COMPOSIO_DISCORDBOT_USER_ID"
	// envBotVersion overrides [DefaultBotVersion] for "discordbot".
	envBotVersion = "COMPOSIO_DISCORDBOT_VERSION"

	// envUserConnectedAccountID holds the default Composio connected account ID
	// for the "discord" user OAuth2 toolkit.
	envUserConnectedAccountID = "COMPOSIO_DISCORD_CONNECTED_ACCOUNT_ID"
	// envUserUserID holds the default Composio end-user ID for "discord".
	envUserUserID = "COMPOSIO_DISCORD_USER_ID"
	// envUserVersion overrides [DefaultUserVersion] for "discord".
	envUserVersion = "COMPOSIO_DISCORD_VERSION"
)

// NewBotClientFromEnv creates a Composio connection via
// [composio.NewClientFromEnv] and returns a configured Discord [*BotClient].
//
// It reads optional defaults from COMPOSIO_DISCORDBOT_CONNECTED_ACCOUNT_ID,
// COMPOSIO_DISCORDBOT_USER_ID, and COMPOSIO_DISCORDBOT_VERSION. Explicit
// [BotOption] values passed in opts take precedence over environment variables.
func NewBotClientFromEnv(opts ...BotOption) (*BotClient, error) {
	base, err := composio.NewClientFromEnv()
	if err != nil {
		return nil, err
	}

	var envOpts []BotOption
	if v, ok := os.LookupEnv(envBotConnectedAccountID); ok && strings.TrimSpace(v) != "" {
		envOpts = append(envOpts, WithBotConnectedAccountID(v))
	}
	if v, ok := os.LookupEnv(envBotUserID); ok && strings.TrimSpace(v) != "" {
		envOpts = append(envOpts, WithBotUserID(v))
	}
	if v, ok := os.LookupEnv(envBotVersion); ok && strings.TrimSpace(v) != "" {
		envOpts = append(envOpts, WithBotVersion(v))
	}

	combined := make([]BotOption, 0, len(envOpts)+len(opts))
	combined = append(combined, envOpts...)
	combined = append(combined, opts...)

	return NewBotClient(base, combined...)
}

// NewUserClientFromEnv creates a Composio connection via
// [composio.NewClientFromEnv] and returns a configured Discord [*UserClient].
//
// It reads optional defaults from COMPOSIO_DISCORD_CONNECTED_ACCOUNT_ID,
// COMPOSIO_DISCORD_USER_ID, and COMPOSIO_DISCORD_VERSION. Explicit
// [UserOption] values passed in opts take precedence over environment variables.
func NewUserClientFromEnv(opts ...UserOption) (*UserClient, error) {
	base, err := composio.NewClientFromEnv()
	if err != nil {
		return nil, err
	}

	var envOpts []UserOption
	if v, ok := os.LookupEnv(envUserConnectedAccountID); ok && strings.TrimSpace(v) != "" {
		envOpts = append(envOpts, WithUserConnectedAccountID(v))
	}
	if v, ok := os.LookupEnv(envUserUserID); ok && strings.TrimSpace(v) != "" {
		envOpts = append(envOpts, WithUserUserID(v))
	}
	if v, ok := os.LookupEnv(envUserVersion); ok && strings.TrimSpace(v) != "" {
		envOpts = append(envOpts, WithUserVersion(v))
	}

	combined := make([]UserOption, 0, len(envOpts)+len(opts))
	combined = append(combined, envOpts...)
	combined = append(combined, opts...)

	return NewUserClient(base, combined...)
}
