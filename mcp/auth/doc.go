// Package auth defines the authentication identity, scope, verifier, and store
// contracts shared across go-sdk-mcp transports.
//
// This package intentionally depends only on the Go standard library so STDIO
// servers never pull in HTTP servers or SQLite drivers. Concrete OAuth 2.1,
// API key, and storage implementations live in separate packages.
package auth
