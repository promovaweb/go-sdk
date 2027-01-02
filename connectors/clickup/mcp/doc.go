// Package clickupmcp exposes an isolated Model Context Protocol (MCP) server
// for the ClickUp Public API built on github.com/promovaweb/go-sdk/runtime/mcp
// and github.com/promovaweb/go-sdk/connectors/clickup.
//
// By default the server operates in fail-closed read-only mode. Write tools
// are registered and permitted only when [WithEnableWriteTools](true) is
// explicitly passed.
package clickupmcp
