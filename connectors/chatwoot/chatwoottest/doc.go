// Package chatwoottest provides a strict in-memory fake Chatwoot server for
// deterministic unit and contract testing without network access or real
// credentials.
//
// The fake server enforces Chatwoot API surface separation (Application,
// Platform, and Client APIs), validates paths, HTTP methods, authentication
// headers, and required request fields, and offers helpers for signing
// Chatwoot webhooks and injecting transient errors.
package chatwoottest
