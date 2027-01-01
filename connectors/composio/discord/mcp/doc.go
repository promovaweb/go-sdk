// Package discordmcp provides a Model Context Protocol (MCP) server for
// Discord Bot via Composio on top of github.com/promovaweb/go-sdk/mcp.
//
// Each registered account fixes its Composio APIKey, UserID, and
// ConnectedAccountID per authenticated subject; none of those identifiers is
// ever accepted as a tool argument, and ownership of the connected account
// (including the "discordbot" toolkit) is verified server-side before executing
// actions.
//
// The default profile is strictly read-only and marks all external Discord
// content as sdkmcp.Untrusted after masking sensitive patterns.
package discordmcp
