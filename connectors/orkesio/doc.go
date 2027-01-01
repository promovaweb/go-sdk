// Package orkesio is a Go SDK for the Orkesio API
// (https://orkesio.com/docs/), built exclusively with the Go standard library
// (zero external dependencies).
//
// # Authentication
//
// Every client requires the account's Server URL via [WithBaseURL] (or
// ORKESIO_BASE_URL in [NewClientFromEnv]). Inbox endpoints authenticate using
// the "token" and "inboxid" HTTP headers ([WithToken], [WithInboxID]), while
// server-level administrative endpoints authenticate exclusively with
// "admintoken" ([WithAdminToken]). Authorization: Bearer and URL query tokens
// are never used.
//
// # Safety and Concurrency
//
// A [Client] is safe for concurrent use by multiple goroutines. Write methods
// (POST, PUT, PATCH, DELETE) never retry automatically and never follow
// redirects, preventing accidental duplicate messages to real recipients.
package orkesio
