// Package webhooks provides standard-library-only primitives for secure inbound
// webhook reception and reliable outbound webhook delivery.
//
// It includes constant-time HMAC-SHA256 signing and verification with replay
// protection and secret rotation, an idempotent HTTP receiver handler with
// body-size limits and deduplication, and an outbound dispatcher with
// configurable exponential backoff retries.
package webhooks
