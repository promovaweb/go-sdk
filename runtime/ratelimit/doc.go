// Package ratelimit provides multi-tenant HTTP rate limiting (Token Bucket and
// Sliding Window), dynamic plan-based quota resolution, safe client IP
// extraction with trusted proxies, HTTP idempotency-key replay and conflict
// protection, and Cloudflare Turnstile anti-bot verification using only the Go
// standard library, core/tenant, and core/identity.
package ratelimit
