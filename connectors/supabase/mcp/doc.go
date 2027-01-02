// Package supabasemcp provides an isolated MCP server for the Supabase
// Management API built on top of github.com/promovaweb/go-sdk/runtime/mcp.
//
// Write and mutation tools are disabled by default (fail-closed) and must be
// explicitly enabled with WithEnableWriteTools(true).
package supabasemcp
