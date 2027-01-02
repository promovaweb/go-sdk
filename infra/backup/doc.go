// Package backup implements deterministic snapshot creation, optional
// AES-256-GCM encryption at rest, SHA-256 integrity verification, GFS
// retention policies, and atomic restore with path-traversal protection over
// infra/storage.
//
// All operations are fail-closed multi-tenant via core/tenant and optionally
// publish domain events to runtime/events using only the Go standard library.
package backup
