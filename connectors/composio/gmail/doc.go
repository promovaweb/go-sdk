// Package gmail provides a typed Go client for the Composio Gmail toolkit
// actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].
//
// A Composio account, API key, and a connected Gmail account are required.
//
// # Quick Start
//
// Use [NewClientFromEnv] to create both the Composio base connection and the
// Gmail client from environment variables, or pass an existing
// [*composio.Client] to [NewClient] when sharing one Composio connection
// across multiple toolkits.
//
// # High-Level Helpers
//
// In addition to the typed toolkit actions, [Client] exposes five
// high-level helpers for common workflows without requiring raw JSON:
// [Client.SendMessage], [Client.ReplyThread], [Client.SearchMessages],
// [Client.ComposeDraft], and [Client.DownloadAttachment]. Each helper parses
// responses tolerantly, always returns the original JSON payload, and returns
// a clear error when essential fields are absent.
//
// # Pinned Toolkit Version
//
// By default, every call pins [DefaultVersion] ("20261216_01"). Use
// [WithVersion] or COMPOSIO_GMAIL_VERSION to override the toolkit version.
//
// # Errors and Safety
//
// Upstream Gmail API failures returned through Composio are wrapped in
// [*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
// while Composio platform failures remain [*composio.ToolExecutionError]
// (matching [composio.ErrToolExecution]). Sending, modifying, and permanent
// deletion actions are never retried automatically. Message contents, email
// addresses, names, and tokens are never included in validation or helper
// error messages.
package gmail
