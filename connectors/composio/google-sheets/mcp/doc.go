// Package sheetsmcp provides a Model Context Protocol (MCP) server for Google
// Sheets via Composio, built on github.com/promovaweb/go-sdk/mcp.
//
// The default profile is strictly read-only and bound to each authenticated
// user's registered Composio UserID and ConnectedAccountID, with server-side
// ownership verification before executing Google Sheets actions. All external
// spreadsheet titles, sheet names, headers, and cell values are masked on a
// best-effort basis and wrapped as untrusted external content.
package sheetsmcp
