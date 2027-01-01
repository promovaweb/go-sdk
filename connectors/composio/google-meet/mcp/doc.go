// Package meetmcp provides an MCP (Model Context Protocol) server for the
// Google Meet toolkit through Composio, built on github.com/promovaweb/go-sdk/mcp.
//
// The default profile is read-only and strictly bound to the UserID and
// ConnectedAccountID registered per authenticated MCP subject. Neither
// identifier is ever accepted as a tool argument.
package meetmcp

// Version is the semantic version of the google-meet-composio-sdk-go/mcp module.
const Version = "0.1.0"
