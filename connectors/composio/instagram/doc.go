// Package instagram provides a typed Go client for Instagram actions
// executed through Composio on top of [composio.Client.Tools.Execute].
//
// Using it requires a Composio account, a Composio API key, and an Instagram
// Business or Creator account connected in Composio.
//
// # Quick Start
//
// Call [NewClientFromEnv] to create both the underlying Composio connection
// and the Instagram client from environment variables, or pass an existing
// [*composio.Client] to [NewClient] when sharing one Composio connection
// across multiple integrations.
//
// # Requirements and Approvals
//
// Instagram publishing and management actions require an Instagram Business or
// Creator account connected to Meta/Facebook. Personal accounts are rejected
// by Meta. Advanced permissions such as comment management
// (instagram_manage_comments) and messaging require Meta App Review on your
// own Meta Developer App configured as a Custom Auth Config in Composio.
//
// # Pinned Toolkit Version
//
// By default, every call pins [DefaultVersion] ("20261225_00") so upstream
// schema changes do not break typed payloads silently. Use [WithVersion] to
// override the version.
//
// # Safety
//
// Publishing, commenting, sending messages, and deleting actions are never
// retried automatically. Multi-step helpers ([Client.PublishPhoto],
// [Client.PublishVideo], [Client.PublishCarousel]) always wait until media
// status reaches "FINISHED", return any container IDs already created when a
// step fails, and return [ErrPublishResultUncertain] if publication succeeds
// without returning a media ID. Meta Graph API failures are classified as
// [*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]).
package instagram
