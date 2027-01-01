// Package hotmart provides a Go client for the Hotmart Developers HTTP API and
// Webhooks v2.0.0.
//
// The package uses only the Go standard library (zero external dependencies)
// and covers the documented REST/GraphQL endpoints and Webhook v2.0.0 events.
//
// # Authentication and Environments
//
// Hotmart uses OAuth 2.0 client credentials against
// https://api-sec-vlc.hotmart.com/security/oauth/token, sending both the
// Authorization Basic header and query parameters. Credentials are wrapped in
// [Secret] and never appear in errors, logs, or redirects. Production
// ([Production]) and Sandbox ([Sandbox]) require separate credentials created
// in the Hotmart Developers panel. An external bearer token can also be used
// via [BearerAuth].
//
// # Write Safety
//
// Write operations (POST, PUT, PATCH, DELETE) never retry automatically and
// never follow HTTP redirects. Operations that move money or notify buyers and
// subscribers carry explicit warnings in their method comments. When a write
// returns a 2xx status with an unreadable or truncated body, the SDK returns
// [*WriteResponseError] matching [ErrWriteResponseUnreadable] along with the
// [*Response] metadata so callers do not blindly retry.
//
// # Webhooks
//
// [VerifyWebhook], [ParseWebhook], and [ParseWebhookRequest] validate the
// X-HOTMART-HOTTOK header in constant time and enforce a maximum payload size.
// Hotmart does not cryptographically sign webhook bodies; use [WebhookEvent.ID]
// for deduplication.
package hotmart
