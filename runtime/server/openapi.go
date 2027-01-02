package server

import (
	"encoding/json"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// OpenAPIInfo holds the info block metadata for the generated OpenAPI 3.1 document.
type OpenAPIInfo struct {
	Title       string
	Version     string
	Description string
}

type openAPIOp struct {
	summary     string
	description string
	operationID string
	public      bool
	body        any
	extra       map[string]any
}

func buildOpenAPIOperation(op openAPIOp) map[string]any {
	out := map[string]any{
		"summary": op.summary,
		"responses": map[string]any{
			"200":     map[string]any{"description": "Success."},
			"default": map[string]any{"description": "Error: { error: { code, message, issues? } }."},
		},
	}
	if op.description != "" {
		out["description"] = op.description
	}
	if op.operationID != "" {
		out["operationId"] = op.operationID
	}
	if op.public {
		out["security"] = []any{}
	}
	if op.body != nil {
		out["requestBody"] = map[string]any{
			"required": false,
			"content": map[string]any{
				"application/json": map[string]any{
					"schema": op.body,
				},
			},
		}
	}
	for k, v := range op.extra {
		out[k] = v
	}
	return out
}

func decodeSchemaOrDefault(raw json.RawMessage) map[string]any {
	if len(raw) > 0 {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err == nil && m != nil {
			return m
		}
	}
	return map[string]any{"type": "object"}
}

// OpenAPIDocument builds an OpenAPI 3.1 document describing the /api/v1
// endpoints and every tool registered in catalog.
func OpenAPIDocument(info OpenAPIInfo, publicURL string, catalog sdkmcp.Catalog) map[string]any {
	title := info.Title
	if title == "" {
		if catalog.Server.Name != "" {
			title = catalog.Server.Name + " API"
		} else {
			title = "API"
		}
	}
	version := info.Version
	if version == "" {
		version = catalog.Server.Version
	}
	if version == "" {
		version = "0.0.0"
	}

	paths := map[string]map[string]any{
		"/healthz": {
			"get": buildOpenAPIOperation(openAPIOp{
				summary:     "Liveness health check.",
				operationID: "healthz",
				public:      true,
			}),
		},
		"/api/v1/status": {
			"get": buildOpenAPIOperation(openAPIOp{
				summary:     "Server status, runtime metadata, and MCP catalog counts.",
				operationID: "getStatus",
				public:      true,
			}),
		},
		"/api/v1/openapi.json": {
			"get": buildOpenAPIOperation(openAPIOp{
				summary:     "OpenAPI 3.1 specification generated from the active MCP catalog.",
				operationID: "getOpenAPI",
				public:      true,
			}),
		},
		"/api/v1/tools": {
			"get": buildOpenAPIOperation(openAPIOp{
				summary:     "List every registered MCP tool and its input JSON Schema.",
				operationID: "listTools",
			}),
		},
		"/api/v1/mcp": {
			"get": buildOpenAPIOperation(openAPIOp{
				summary:     "Full MCP catalog snapshot (tools, resources, resource templates, and prompts).",
				operationID: "getMCPCatalog",
			}),
		},
	}

	for _, tool := range catalog.Tools {
		summary := tool.Description
		if tool.Title != "" && tool.Description != "" {
			summary = tool.Title + ": " + tool.Description
		} else if tool.Title != "" {
			summary = tool.Title
		}
		extra := map[string]any{
			"x-mcp-permission": string(tool.Permission),
		}
		if tool.Module != "" {
			extra["x-mcp-module"] = tool.Module
		}
		if tool.RequiresConfirmation {
			extra["x-mcp-requires-confirmation"] = true
		}
		paths["/api/v1/tools/"+tool.Name] = map[string]any{
			"post": buildOpenAPIOperation(openAPIOp{
				summary:     summary,
				description: tool.Description,
				operationID: "callTool_" + tool.Name,
				body:        decodeSchemaOrDefault(tool.InputSchema),
				extra:       extra,
			}),
		}
	}

	infoObj := map[string]any{
		"title":   title,
		"version": version,
	}
	if info.Description != "" {
		infoObj["description"] = info.Description
	}

	doc := map[string]any{
		"openapi": "3.1.0",
		"info":    infoObj,
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"bearer": map[string]any{
					"type":         "http",
					"scheme":       "bearer",
					"bearerFormat": "JWT",
					"description":  "OAuth 2.1 Bearer token or API key.",
				},
			},
		},
		"security": []map[string]any{
			{"bearer": []any{}},
		},
		"paths": paths,
	}
	if publicURL != "" {
		doc["servers"] = []map[string]any{{"url": publicURL}}
	}
	return doc
}
