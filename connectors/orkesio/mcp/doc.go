// Package orkesiomcp exposes the Orkesio WhatsApp API as safe-by-default MCP
// tools built on github.com/promovaweb/go-sdk/mcp.
//
// It starts read-only with a lean attendance profile, isolates multiple
// WhatsApp accounts per authenticated user, marks all external contact content
// as untrusted_content, strips secrets from outputs and errors, and requires
// explicit confirmation before sending messages or running dangerous actions.
package orkesiomcp
