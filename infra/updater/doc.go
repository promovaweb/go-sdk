// Package updater implements secure, fail-closed, signed self-updates for Go
// binaries using only the Go standard library.
//
// It supports querying release sources such as GitHub Releases
// (GitHubReleaseSource) and JSON manifests hosted on CDNs or object storage
// (ManifestSource), comparing versions with a pure-stdlib SemVer 2.0.0 parser,
// verifying mandatory SHA-256 checksums and optional or required Ed25519
// signatures, and performing atomic filesystem replacement with automatic
// rollback via a .old backup file.
package updater
