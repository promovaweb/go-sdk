// Package tiktokmcp provides an MCP server for TikTok through Composio,
// built on github.com/promovaweb/go-sdk/mcp.
//
// The default profile is strictly read-only, isolated per authenticated
// subject with fixed UserID and ConnectedAccountID per registered account,
// server-side connected-account ownership checks, secret masking, and
// Untrusted wrapping for all external TikTok profile, video, oEmbed, and
// collaboration content.
package tiktokmcp
