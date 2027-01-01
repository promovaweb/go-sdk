// Package tooldocs generates and validates Portuguese reference documentation
// (Markdown and JSON) for an sdkmcp.Module directly from its registered tools
// and real JSON InputSchema definitions.
//
// Tool descriptions in Go code remain in English for MCP clients and models,
// while Portuguese documentation texts live in a separate catalog file
// (for example, mcp/docs/tools.pt.json). RenderMarkdown produces mcp/docs/tools.md
// and RenderJSON produces mcp/docs/tools.json (the MCP half merged into
// docs/sdk.json by gosdk docs mirror).
package tooldocs
