// Package supabasetest provides strict in-memory fake HTTP servers for
// testing applications that use github.com/promovaweb/go-sdk/connectors/supabase without
// network access or live Supabase credentials.
//
// It supports all three SDK surfaces with credential isolation checks:
//
//   - Management API (/v1/...) with Bearer PAT/OAuth verification.
//   - Supabase Queues (/rest/v1/rpc/*) with pgmq_public profile and apikey checks.
//   - Edge Functions (/functions/v1/{slug}) with apikey and custom handler hooks.
package supabasetest
