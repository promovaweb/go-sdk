// Package composiomcp provides a Model Context Protocol (MCP) server for
// administering Composio (connected accounts, toolkits, tools, execution logs,
// and triggers) built on top of github.com/promovaweb/go-sdk/runtime/mcp and
// github.com/promovaweb/go-sdk/connectors/composio.
//
// By default, the server exposes a read-only profile scoped strictly to each
// user's registered UserID. Destructive disconnections ("disconnect") and
// allowlisted tool execution ("tool_execute") live in isolated groups that must
// be enabled explicitly.
package composiomcp
