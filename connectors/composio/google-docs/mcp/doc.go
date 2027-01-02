// Package docsmcp provides a Model Context Protocol (MCP) server module for
// Google Docs executed through Composio, built on
// github.com/promovaweb/go-sdk/runtime/mcp and
// github.com/promovaweb/go-sdk/connectors/composio/google-docs.
//
// The default profile is strictly read-only and exposes tools for listing
// registered accounts, searching documents, inspecting document structure and
// end indexes, reading plain text, inspecting Drive file metadata and sharing
// permissions, and reading linked spreadsheet values and charts.
//
// Every registered account binds an immutable Composio UserID and
// ConnectedAccountID per authenticated MCP subject and verifies connected
// account ownership server-side before executing any Google Docs action.
//
// All external document, Drive, and spreadsheet text fields are stripped of
// invisible Unicode characters, masked for sensitive tokens, and wrapped with
// sdkmcp.Untrusted so clients treat them strictly as untrusted data.
package docsmcp
