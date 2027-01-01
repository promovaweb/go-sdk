// Package n8n provides a Go SDK for the n8n Public API (/api/v1)
// and n8n Webhooks (/webhook, /webhook-test, and /webhook-waiting).
//
// The SDK targets self-hosted n8n instances (v2.x and v3.x, verified against
// n8n 3.7.9) as well as n8n Cloud. Because each deployment has its own host
// and optional reverse-proxy subpath (for example, "https://ops.example.com/n8n"),
// callers must pass [WithBaseURL] or set the N8N_BASE_URL environment variable.
//
// Public API requests authenticate with [WithAPIKey] (X-N8N-API-KEY) or
// [WithBearerToken]. Webhook calls issued via [Client.Webhooks] never send the
// Public API key and instead use per-call [WebhookAuth] credentials matching
// the target Webhook node.
package n8n
