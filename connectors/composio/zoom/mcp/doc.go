// Package zoommcp exposes a Model Context Protocol (MCP) server for Zoom
// through Composio, built on github.com/promovaweb/go-sdk/mcp.
//
// The default profile is read-only and strictly bound to per-subject registered
// accounts with fixed UserID and ConnectedAccountID values. External Zoom
// content is always marked as Untrusted, and meeting passwords, passcodes,
// embedded pwd= query parameters, host start_url/zak= links, and recording
// download tokens are never returned by any tool, preview, or error.
package zoommcp
