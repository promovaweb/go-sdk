// Package comments provides a fail-closed, multi-tenant polymorphic commenting
// engine built exclusively on the Go standard library and internal go-sdk
// packages.
//
// Features include safe anti-XSS Markdown rendering, threaded replies with
// root tracking and reply counts, @username mention extraction, idempotent
// reactions, edit history, media attachments with pluggable uploaders,
// embedded SQL migrations, an in-memory store, and a *sql.DB store.
package comments
