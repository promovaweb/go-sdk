// Package linkedin provides a typed Go client for Composio LinkedIn
// toolkit actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].
//
// A Composio account, API key, and a connected LinkedIn account are required.
//
// # Quick Start
//
// Use [NewClientFromEnv] to create both the Composio base connection and the
// LinkedIn client from environment variables, or pass an existing
// [*composio.Client] to [NewClient] when sharing one Composio connection
// across multiple toolkits.
//
// # Requirements and Approvals
//
// Composio's managed LinkedIn OAuth app grants openid, profile, email, and
// w_member_social, which only allows publishing to personal member profiles
// ("urn:li:person:..."). Publishing to Company Pages ("urn:li:organization:...")
// or reading organization analytics and comments requires w_organization_social
// and r_organization_admin on your own LinkedIn Developer App approved for the
// Community Management API, registered as a Custom Auth Config in Composio.
//
// # Pinned Toolkit Version
//
// By default, every call pins [DefaultVersion] ("20261225_00"). Use
// [WithVersion] or COMPOSIO_LINKEDIN_VERSION to override the toolkit version.
//
// # Errors and Safety
//
// Upstream LinkedIn API failures returned through Composio are wrapped in
// [*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
// while Composio platform failures remain [*composio.ToolExecutionError]
// (matching [composio.ErrToolExecution]). Publishing, commenting, uploading,
// and deleting actions are never retried automatically. Multi-step helpers
// ([Client.PublishImagePost], [Client.PublishVideoPost]) return any asset URNs
// already created when a step fails, never send Composio API keys to
// presigned upload URLs, never publish unless the uploaded asset reaches
// status "AVAILABLE", and return [ErrPublishResultUncertain] if publication
// succeeds without returning a post ID.
//
// For documents (PDF/PPTX/DOCX), use [Client.UploadDocumentAndWait]: Composio's
// LinkedIn toolkit does not currently expose a tool parameter to publish a post
// referencing a document URN, so UploadDocumentAndWait uploads and waits for
// "AVAILABLE" without publishing.
package linkedin
