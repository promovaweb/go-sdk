// Package composio provides a Go client for the Composio Platform
// API v3.1 (https://backend.composio.dev/api/v3.1).
//
// # Client and Authentication
//
// Construct a [Client] with [NewClient] or [NewClientFromEnv]. Composio
// Platform API v3.1 uses three distinct API key headers:
//
//   - [WithAPIKey]: sends x-api-key on project-scoped routes.
//   - [WithOrgAPIKey]: sends x-org-api-key on organization-scoped routes.
//   - [WithUserAPIKey]: sends x-user-api-key on user-scoped routes.
//
// Each key is attached only to routes whose OpenAPI specification accepts that
// scheme. Presigned upload requests never send any Composio API key and never
// include the presigned URL in errors or logs.
//
// # Tool Execution
//
// Use [ToolsService.Execute] to invoke any toolkit action. When the server
// responds with HTTP 200 and successful=false, the SDK returns a
// [*ToolExecutionError] distinguishing upstream provider failures
// ([ToolErrorSourceProvider] / [ErrProviderError]) from Composio platform
// errors ([ToolErrorSourceComposio]).
//
// # Retries and Safety
//
// Only read-only requests (GET, HEAD, OPTIONS) are retried automatically or
// allowed to follow same-origin redirects. Write, delete, and tool-execution
// requests never retry automatically. If a write succeeds with HTTP 2xx but
// the response body is unreadable, the client returns
// [ErrWriteResponseUnreadable] so callers inspect state before retrying.
package composio
