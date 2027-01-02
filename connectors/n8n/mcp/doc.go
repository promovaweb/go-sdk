// Package n8nmcp provides an isolated Model Context Protocol (MCP) server for
// the Promovaweb n8n Go SDK, built on top of github.com/promovaweb/go-sdk/runtime/mcp.
//
// By default the server runs in fail-closed read-only mode: write and mutation
// tools are not registered unless explicitly enabled with WithEnableWriteTools(true).
package n8nmcp
