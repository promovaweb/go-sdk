// Package asaas provides a typed Go client for the Asaas HTTP API
// (v3), using only the Go standard library.
//
// # Getting Started
//
// Construct a [Client] with [NewClient] or [NewClientFromEnv]. Pass
// [WithEnvironment](Sandbox) while testing and [WithApplicationName] to
// identify your application in the User-Agent header (required by Asaas for
// accounts created since 2024-06-13):
//
//	client, err := asaas.NewClient(
//		asaas.WithEnvironment(asaas.Sandbox),
//		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret(apiKey))),
//		asaas.WithApplicationName("my-app/1.0"),
//	)
//
// # Authentication
//
// Asaas authenticates requests with an API key sent in the access_token header
// via [APIKeyAuth]. Credentials are wrapped in [Secret] so they are redacted
// from fmt, slog, JSON, and text output.
//
// # Retries and Concurrency
//
// Because the Asaas API has no idempotency key, only safe read-only requests
// (GET, HEAD, OPTIONS) are retried automatically on transient errors. Mutating
// requests (POST, PUT, PATCH, DELETE) never retry automatically. Use
// [WithMaxConcurrentGETs]([DefaultMaxConcurrentGETs]) to enforce the
// documented 50 concurrent GET request ceiling on the client side.
//
// # Money and Dates
//
// Monetary amounts use [Money] (exact integer minor units, defaulting to [BRL],
// never float64). Calendar dates without time use [Date] (strict YYYY-MM-DD).
//
// # Webhooks
//
// Asaas authenticates webhooks with a static token in the asaas-access-token
// header. Use [NewWebhookVerifier] to verify requests in constant time and
// decode [WebhookEvent] payloads.
//
// # Concurrency
//
// A [Client] and its resource services (such as [CustomersService]) are safe
// for concurrent use by multiple goroutines once constructed.
package asaas
