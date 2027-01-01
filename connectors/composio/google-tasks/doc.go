// Package tasks provides a typed Go client for the Composio Google Tasks
// toolkit actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].
//
// A Composio account, API key, and a connected Google Tasks account are required.
//
// # Quick Start
//
// Use [NewClientFromEnv] to create both the Composio base connection and the
// Google Tasks client from environment variables, or pass an existing
// [*composio.Client] to [NewClient] when sharing one Composio connection
// across multiple toolkits.
//
// # Pinned Toolkit Version
//
// By default, every call pins [DefaultVersion] ("20261116_00"). Use
// [WithVersion] or COMPOSIO_GOOGLETASKS_VERSION to override the toolkit version.
//
// # Errors and Safety
//
// Upstream Google Tasks API failures returned through Composio are wrapped in
// [*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
// while Composio platform failures remain [*composio.ToolExecutionError]
// (matching [composio.ErrToolExecution]). Write and destructive actions are
// never retried automatically.
package tasks
