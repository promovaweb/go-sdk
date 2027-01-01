// Package notionmcp provides an MCP (Model Context Protocol) server module
// for Notion executed through Composio, built on github.com/promovaweb/go-sdk/mcp.
//
// The default profile is read-only and exposes 10 tools for searching pages and
// databases, reading page metadata, Markdown content, and child blocks,
// querying databases, and reading comments. Every registered account binds an
// immutable Composio UserID and ConnectedAccountID per authenticated MCP
// subject and verifies connected account ownership server-side before every
// Notion API call.
//
// All workspace content (page titles, Markdown, blocks, database titles, row
// properties, comments, and user names) is wrapped with sdkmcp.Untrusted.
// Archiving pages and deleting blocks live in the isolated "archive" group
// (disabled by default; enable with WithArchive). Publishing pages to the web
// is intentionally excluded from the MCP server.
package notionmcp
