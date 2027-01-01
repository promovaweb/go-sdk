// Package supabase is a Go SDK for the Supabase Management API,
// Supabase Queues (pgmq_public via PostgREST), and Edge Functions invocation.
// It uses only the Go standard library.
//
// For project Data APIs (PostgREST tables, Auth, and Storage), use the official
// github.com/supabase/supabase-go SDK (currently in public alpha).
//
// # Isolated Clients
//
// Credentials are strictly isolated by API surface:
//
//   - [ManagementClient] calls https://api.supabase.com/v1 using an account
//     Personal Access Token ([WithAccessToken]) or OAuth 2.0 ([WithAuth]).
//   - [QueuesClient] calls /rest/v1/rpc/* in the pgmq_public schema on a
//     project URL (Cloud or self-hosted) using a project API key ([WithAPIKey])
//     sent only in the apikey header, plus an optional user JWT ([WithUserToken]).
//   - [FunctionsClient] invokes /functions/v1/{slug} on a project URL (Cloud or
//     self-hosted) using [WithAPIKey] and optional [WithUserToken].
//
// # Safety Defaults
//
// Sensitive values are wrapped in [Secret] so formatting, logging, and local
// JSON marshaling always emit "[REDACTED]". Write and side-effecting operations
// never retry automatically and never follow redirects. Rate limits are parsed
// from both RateLimit-* and X-RateLimit-* response headers.
package supabase
