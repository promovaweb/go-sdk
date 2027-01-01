// Package httpserver mounts a *sdkmcp.Server over MCP Streamable HTTP with
// mandatory OAuth 2.1 authentication, optional header-only API keys, fixed
// PublicURL Host/Origin validation, and per-subject MCP session isolation.
//
// There is no unauthenticated HTTP mode and no option to disable authentication.
package httpserver
