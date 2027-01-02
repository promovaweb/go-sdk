// Package server provides a configurable HTTP server built directly on top of
// github.com/promovaweb/go-sdk/runtime/mcp, github.com/promovaweb/go-sdk/core/identity, and
// github.com/promovaweb/go-sdk/tenant.
//
// It serves:
//   - /healthz and /api/v1/status for healthchecks and runtime status
//   - /api/v1/tools and POST /api/v1/tools/{name} via in-process MCP Catalog/CallTool
//   - /api/v1/mcp for the full MCP catalog snapshot
//   - /api/v1/openapi.json generated directly from the MCP catalog
//   - /mcp and OAuth 2.1 endpoints mounted directly from go-sdk/mcp/httpserver
//   - an optional embedded SPA served from fs.FS without interfering with backend paths
package server
