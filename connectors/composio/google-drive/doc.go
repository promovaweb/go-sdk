// Package drive provides a Go client for the Composio Google Drive
// toolkit (typed tools plus high-level streaming, search, folder, and sharing
// helpers), built on top of github.com/promovaweb/go-sdk/connectors/composio.
//
// Create a client from environment variables with [NewClientFromEnv] or share
// an existing [*composio.Client] with [NewClient]. Write operations are never
// retried automatically, public sharing requires explicit opt-in, and signed
// URLs never appear in error strings or [DownloadResult.String].
package drive
