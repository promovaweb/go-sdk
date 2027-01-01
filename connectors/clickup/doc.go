// Package clickup is a Go client for the ClickUp Public APIs v2 and
// v3, built exclusively with the Go standard library.
//
// # Overview
//
// Create a single [Client] for both API v2 and API v3 with [NewClient] and
// functional [Option] values, or load defaults from the environment with
// [NewClientFromEnv]:
//
//	client, err := clickup.NewClient(
//		clickup.WithPersonalToken(clickup.NewSecret(token)),
//	)
//	if err != nil {
//		return err
//	}
//	workspaces, _, err := client.Workspaces.List(ctx)
//
// # Authentication
//
// ClickUp supports Personal API Tokens ([WithPersonalToken] / [PersonalTokenAuth],
// sent as "Authorization: pk_..." without a Bearer prefix) and OAuth 2.0 access
// tokens ([WithOAuthToken] / [OAuthTokenAuth], sent as "Authorization: Bearer ...").
// Personal and OAuth tokens cannot be mixed. Use [AuthorizeURL] (requiring a CSRF
// state parameter) and [AuthService.ExchangeOAuthCode] for the OAuth 2.0 code
// exchange; ClickUp OAuth tokens do not expire and have no refresh token. All
// credentials are wrapped in [Secret] so they are redacted in logs, formatting,
// and JSON encoding.
//
// # Errors and Retries
//
// HTTP error responses from v2 (err/ECODE), v3 (status/message/trace_id), and
// OIDC (error/error_description) are normalized into [*APIError], which matches
// sentinel errors such as [ErrNotFound], [ErrRateLimited], and [ErrServer] via
// [errors.Is], redacts any echoed credentials (>= 6 characters), and carries
// parsed [RateLimit] metadata from X-RateLimit-* headers. Only GET and HEAD
// requests are retried automatically; write operations (POST, PUT, PATCH,
// DELETE) are never retried and never follow redirects. If a write receives a
// 2xx status with an unreadable or invalid response body, the client returns an
// error matching [ErrWriteResponseUnreadable] alongside the [*Response].
//
// # Concurrency
//
// A [Client] and all of its service fields are safe for concurrent use by
// multiple goroutines after construction.
package clickup
