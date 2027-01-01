// Package linkedinmcp provides an MCP (Model Context Protocol) server module
// for LinkedIn via Composio built on github.com/promovaweb/go-sdk/mcp.
//
// The default profile is strictly read-only and scoped per authenticated user
// to fixed Composio UserID and ConnectedAccountID credentials. External text
// returned by LinkedIn is masked and wrapped with sdkmcp.Untrusted.
package linkedinmcp
