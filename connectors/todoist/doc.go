// Package todoist is a Go SDK for the Todoist API v1.
//
// It implements the unified Todoist API v1 (REST API, the /api/v1/sync batch
// and incremental sync endpoint, OAuth 2.0 with PKCE and rotating refresh
// tokens, and webhook signature verification) using only the Go standard
// library.
//
// # Overview
//
// Create a [Client] with [NewClient] and functional [Option] values, or load
// defaults from environment variables with [NewClientFromEnv]:
//
//	client, err := todoist.NewClient(
//		todoist.WithToken(todoist.NewSecret(token)),
//	)
//	if err != nil {
//		return err
//	}
//	page, _, err := client.Tasks.List(ctx, todoist.TaskListOptions{})
//
// # Authentication
//
// Todoist API v1 accepts Personal API Tokens and OAuth 2.0 access tokens in
// the Authorization header as Bearer tokens. Configure authentication with
// [WithToken], [WithAuth], or [WithOAuth2] backed by [RefreshTokenSource].
// All credentials are wrapped in [Secret] so they are redacted in logs,
// formatting, JSON encoding, and echoed API error payloads.
//
// # Retries and Safety
//
// Only read-only requests (GET, HEAD, OPTIONS) and Sync batches whose commands
// all carry a stable client-generated UUID retry automatically on transient
// errors (408, 429, 502, 503, 504, and transient network failures). All REST
// writes (POST, PUT, PATCH, DELETE) never retry automatically and never follow
// HTTP redirects. If a write receives a 2xx response whose body cannot be read
// or decoded, the client returns an error matching [ErrWriteResponseUnreadable]
// together with the [*Response] metadata so callers do not blindly repeat the
// write.
//
// # Errors
//
// HTTP error responses are returned as [*APIError], which matches sentinel
// errors such as [ErrBadRequest], [ErrUnauthorized], [ErrForbidden],
// [ErrNotFound], [ErrConflict], [ErrUnprocessableEntity], [ErrRateLimited],
// and [ErrServer] via [errors.Is]. Any echoed request credential of at least
// six bytes is replaced with "[REDACTED]" across all error fields and bodies.
//
// # Concurrency
//
// A [Client], its service fields, and the [TokenSource] returned by
// [RefreshTokenSource] are safe for concurrent use by multiple goroutines
// after construction.
package todoist
