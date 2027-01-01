// Package brevo is a Go SDK for the Brevo REST API v3.
//
// # Overview
//
// Create a [Client] with [NewClient] and functional [Option] values, or load
// configuration from environment variables with [NewClientFromEnv]:
//
//	client, err := brevo.NewClient(
//		brevo.WithAPIKey(brevo.NewSecret(apiKey)),
//	)
//	if err != nil {
//		return err
//	}
//	account, _, err := client.Account.Get(ctx)
//
// The client covers the Brevo OpenAPI v3 specification using only the Go
// standard library.
//
// # Authentication
//
// Use [WithAPIKey] to send the Brevo "api-key" header on API calls, and
// [WithPartnerKey] to send "partner-key" exclusively on Master Account
// (/corporate/*) endpoints. Custom authenticators including OAuth 2.0 client
// credentials ([TokenAuth] with [ClientCredentials]) are also supported via
// [WithAuth]. All credentials are stored in [Secret] and scrubbed from errors
// and logs.
//
// # Safety, Idempotency, and Errors
//
// Operations that send messages to people, spend credits, or mutate/delete
// account data are never retried automatically. Only [TransactionalEmailsService.Send]
// (POST /smtp/email) accepts an explicit IdempotencyKey (sent inside the JSON
// headers map, valid for 15 to 30 minutes per Brevo documentation) to permit
// safe retries with the same key.
//
// HTTP error responses return [*APIError], compatible with [errors.Is] against
// sentinels such as [ErrBadRequest], [ErrUnauthorized], [ErrPaymentRequired],
// [ErrForbidden], [ErrNotFound], [ErrConflict], [ErrUnprocessableEntity],
// [ErrRateLimited], [ErrServer], and [ErrWriteResponseUnreadable]. Echoed
// credentials and personal data (email, phone, name, message content) are
// redacted automatically.
//
// # Webhooks
//
// Brevo does not sign webhooks with HMAC. [VerifyWebhook] and [ParseWebhook]
// require at least one explicit verifier ([WithWebhookBearerToken],
// [WithWebhookBasicAuth], or [WithWebhookAllowedCIDRs] with
// [WithWebhookRemoteAddr]) and return [ErrWebhookNoVerifier] otherwise.
//
// # Concurrency
//
// A [Client], all of its service handles, and [ClientCredentials] token
// sources are safe for concurrent use by multiple goroutines after creation.
package brevo
