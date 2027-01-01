// Package hubspot is a Go SDK for the HubSpot Public REST API.
//
// It covers the essential CRM APIs (Objects, Associations v4, Pipelines,
// Owners, Properties), Files v3, OAuth v1, and Webhooks v3 using only the Go
// standard library.
//
// # Overview
//
// Create a [Client] with [NewClient] and functional [Option] values, or load
// defaults from the environment with [NewClientFromEnv]:
//
//	client, err := hubspot.NewClient(
//		hubspot.WithAccessToken(hubspot.NewSecret(accessToken)),
//	)
//	if err != nil {
//		return err
//	}
//	contact, _, err := client.Contacts.Get(ctx, "501", hubspot.ObjectGetParams{
//		Properties: []string{"email", "firstname", "lastname"},
//	})
//
// # Authentication
//
// Authentication is configured through [WithAccessToken] (for Private App
// tokens and Project App service keys) or [WithAuth] with [TokenAuth] and
// [NewRefreshTokenSource] (for OAuth 2.0 refresh-token apps). All credentials
// are wrapped in [Secret] so they are redacted in logs, formatting, and JSON
// encoding.
//
// # Errors and Retries
//
// HTTP error responses are returned as [*APIError], which matches sentinel
// errors such as [ErrNotFound], [ErrRateLimited], and [ErrServer] via
// [errors.Is] and exposes HubSpot's Category, SubCategory, CorrelationID, and
// field-level Errors. Batch operations that return HTTP 207 Multi-Status return
// the decoded [BatchResult] alongside a [*PartialBatchError] matching
// [ErrPartialSuccess].
//
// Because HubSpot does not provide an Idempotency-Key header, write methods
// (POST, PUT, PATCH, DELETE) never retry automatically and never follow HTTP
// redirects. Read-only POST operations (Search and BatchRead) are explicitly
// marked retryable on transient failures while still forbidding redirects.
//
// # Concurrency
//
// A [Client], its service fields, and the [TokenSource] returned by
// [NewRefreshTokenSource] are safe for concurrent use by multiple goroutines
// after construction.
package hubspot
