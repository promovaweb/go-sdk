package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/core/identity"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// HealthResponse is returned by GET /healthz.
type HealthResponse struct {
	OK      bool   `json:"ok"`
	Status  string `json:"status"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Modes   []Mode `json:"modes"`
}

// CatalogCounts summarizes the active MCP catalog entries.
type CatalogCounts struct {
	Tools             int `json:"tools"`
	Resources         int `json:"resources"`
	ResourceTemplates int `json:"resource_templates"`
	Prompts           int `json:"prompts"`
}

// StatusResponse is returned by GET /api/v1/status.
type StatusResponse struct {
	OK          bool          `json:"ok"`
	Name        string        `json:"name"`
	Version     string        `json:"version"`
	Description string        `json:"description,omitempty"`
	PublicURL   string        `json:"public_url"`
	MCPPath     string        `json:"mcp_path,omitempty"`
	MCPMounted  bool          `json:"mcp_mounted"`
	SPAMounted  bool          `json:"spa_mounted"`
	StartedAt   string        `json:"started_at"`
	Counts      CatalogCounts `json:"counts"`
	Extra       any           `json:"extra,omitempty"`
}

// ToolCallResponse is returned by POST /api/v1/tools/{name}.
type ToolCallResponse struct {
	IsError bool   `json:"is_error"`
	Text    string `json:"text"`
	Data    any    `json:"data,omitempty"`
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		WriteError(w, &HTTPError{
			Status:  http.StatusMethodNotAllowed,
			Code:    "method_not_allowed",
			Message: fmt.Sprintf("Method %s is not allowed for /healthz.", r.Method),
			Headers: map[string]string{"Allow": "GET, HEAD"},
		})
		return
	}
	WriteJSON(w, http.StatusOK, HealthResponse{
		OK:      true,
		Status:  "ok",
		Name:    s.name,
		Version: s.version,
		Modes:   s.Modes(),
	})
}

func (s *Server) handleAPI(w http.ResponseWriter, r *http.Request) {
	if hdrs := corsHeaders(r, s.PublicURL(), s.allowedOrigins); hdrs != nil {
		for k, v := range hdrs {
			w.Header().Set(k, v)
		}
	}
	if r.Method == http.MethodOptions {
		WriteNoContent(w)
		return
	}
	if err := s.dispatchAPI(w, r); err != nil {
		WriteError(w, err)
	}
}

func (s *Server) dispatchAPI(w http.ResponseWriter, r *http.Request) error {
	p := strings.TrimRight(r.URL.Path, "/")

	switch p {
	case "/api/v1/status":
		if r.Method != http.MethodGet {
			return methodNotAllowed(r.Method, p, "GET")
		}
		req, err := s.enrichContext(r, false)
		if err != nil {
			return err
		}
		return s.serveStatus(w, req)

	case "/api/v1/openapi.json":
		if r.Method != http.MethodGet {
			return methodNotAllowed(r.Method, p, "GET")
		}
		req, err := s.enrichContext(r, false)
		if err != nil {
			return err
		}
		_ = req
		cat := s.Catalog()
		doc := OpenAPIDocument(OpenAPIInfo{
			Title:       s.openAPITitle(),
			Version:     s.version,
			Description: s.description,
		}, s.PublicURL(), cat)
		WriteJSON(w, http.StatusOK, doc)
		return nil

	case "/api/v1/tools":
		if r.Method != http.MethodGet {
			return methodNotAllowed(r.Method, p, "GET")
		}
		if _, err := s.enrichContext(r, true); err != nil {
			return err
		}
		tools := s.Catalog().Tools
		if tools == nil {
			tools = []sdkmcp.ToolDescriptor{}
		}
		WriteJSON(w, http.StatusOK, tools)
		return nil

	case "/api/v1/mcp":
		if r.Method != http.MethodGet {
			return methodNotAllowed(r.Method, p, "GET")
		}
		if _, err := s.enrichContext(r, true); err != nil {
			return err
		}
		WriteJSON(w, http.StatusOK, s.Catalog())
		return nil
	}

	if strings.HasPrefix(p, "/api/v1/tools/") {
		name := strings.TrimPrefix(p, "/api/v1/tools/")
		if name == "" || strings.Contains(name, "/") {
			return &HTTPError{
				Status:  http.StatusNotFound,
				Code:    "not_found",
				Message: fmt.Sprintf("No route for %s %s.", r.Method, p),
			}
		}
		if r.Method != http.MethodPost {
			return methodNotAllowed(r.Method, p, "POST")
		}
		req, err := s.enrichContext(r, true)
		if err != nil {
			return err
		}
		return s.serveToolCall(w, req, name)
	}

	return &HTTPError{
		Status:  http.StatusNotFound,
		Code:    "not_found",
		Message: fmt.Sprintf("No route for %s %s.", r.Method, p),
	}
}

func (s *Server) serveStatus(w http.ResponseWriter, r *http.Request) error {
	cat := s.Catalog()
	resp := StatusResponse{
		OK:          true,
		Name:        s.name,
		Version:     s.version,
		Description: s.description,
		PublicURL:   s.PublicURL(),
		MCPPath:     s.MCPPath(),
		MCPMounted:  s.mcpHandler != nil,
		SPAMounted:  s.spa != nil,
		StartedAt:   s.startedAt,
		Counts: CatalogCounts{
			Tools:             len(cat.Tools),
			Resources:         len(cat.Resources),
			ResourceTemplates: len(cat.ResourceTemplates),
			Prompts:           len(cat.Prompts),
		},
	}
	if s.statusProvider != nil {
		extra, err := s.statusProvider(r.Context())
		if err != nil {
			return err
		}
		resp.Extra = extra
	}
	WriteJSON(w, http.StatusOK, resp)
	return nil
}

func (s *Server) serveToolCall(w http.ResponseWriter, r *http.Request, name string) error {
	if s.mcpServer == nil {
		return &HTTPError{
			Status:  http.StatusNotImplemented,
			Code:    "not_available",
			Message: "No MCP server is attached to this HTTP server.",
		}
	}
	bodyBytes, err := readBodyBytes(r)
	if err != nil {
		return err
	}
	args := map[string]any{}
	if strings.TrimSpace(string(bodyBytes)) != "" {
		var parsed any
		if err := json.Unmarshal(bodyBytes, &parsed); err != nil {
			return &HTTPError{
				Status:  http.StatusBadRequest,
				Code:    "invalid",
				Message: "Send tool arguments as a JSON object.",
			}
		}
		obj, ok := parsed.(map[string]any)
		if !ok || obj == nil {
			return &HTTPError{
				Status:  http.StatusBadRequest,
				Code:    "invalid",
				Message: "Send tool arguments as a JSON object.",
			}
		}
		args = obj
	}

	res, err := s.mcpServer.CallTool(r.Context(), name, args)
	if err != nil {
		var toolErr *sdkmcp.ToolError
		if errors.As(err, &toolErr) {
			switch toolErr.Code {
			case sdkmcp.CodeNotFound:
				return &HTTPError{
					Status:  http.StatusNotFound,
					Code:    string(toolErr.Code),
					Message: toolErr.Message,
				}
			case sdkmcp.CodeInvalidArguments:
				return &HTTPError{
					Status:  http.StatusBadRequest,
					Code:    string(toolErr.Code),
					Message: toolErr.Message,
				}
			default:
				return &HTTPError{
					Status:  http.StatusInternalServerError,
					Code:    string(toolErr.Code),
					Message: toolErr.Message,
				}
			}
		}
		return err
	}

	WriteJSON(w, http.StatusOK, flattenToolResult(res))
	return nil
}

func flattenToolResult(res *mcp.CallToolResult) ToolCallResponse {
	if res == nil {
		return ToolCallResponse{}
	}
	var texts []string
	for _, content := range res.Content {
		if tc, ok := content.(*mcp.TextContent); ok {
			texts = append(texts, tc.Text)
		}
	}
	return ToolCallResponse{
		IsError: res.IsError,
		Text:    strings.Join(texts, "\n"),
		Data:    res.StructuredContent,
	}
}

// enrichContext propagates identity.Actor and tenant ID into the request context
// using fail-closed validation. When protected is true, configured RequireAuth /
// Authenticator and RequireTenant policies are strictly enforced.
func (s *Server) enrichContext(r *http.Request, protected bool) (*http.Request, error) {
	ctx := r.Context()

	// 1. Resolve identity.Actor when Authenticator is configured or auth is required.
	if s.authenticator != nil {
		actor, err := s.authenticator(r)
		if err != nil {
			if protected {
				return nil, &HTTPError{
					Status:  http.StatusUnauthorized,
					Code:    "unauthorized",
					Message: "Authentication required.",
				}
			}
		} else {
			if protected && !actor.IsAuthenticated() {
				return nil, &HTTPError{
					Status:  http.StatusUnauthorized,
					Code:    "unauthorized",
					Message: "Authentication required.",
				}
			}
			ctx = identity.WithActor(ctx, actor)
		}
	} else if protected && s.requireAuth {
		actor, ok := identity.FromContext(ctx)
		if !ok || !actor.IsAuthenticated() {
			return nil, &HTTPError{
				Status:  http.StatusUnauthorized,
				Code:    "unauthorized",
				Message: "Authentication required.",
			}
		}
	}

	// 2. Resolve and validate tenant ID (fail-closed on invalid tenant).
	if s.tenantExtractor != nil {
		tid, err := s.tenantExtractor(r)
		if err != nil {
			if !errors.Is(err, tenant.ErrMissingTenant) {
				return nil, &HTTPError{
					Status:  http.StatusBadRequest,
					Code:    "invalid_tenant",
					Message: err.Error(),
				}
			}
		} else {
			derived, err := tenant.WithTenant(ctx, tid)
			if err != nil {
				return nil, &HTTPError{
					Status:  http.StatusBadRequest,
					Code:    "invalid_tenant",
					Message: err.Error(),
				}
			}
			ctx = derived
		}
	}

	// Fall back to actor.TenantID when no explicit tenant was attached yet.
	if _, ok := tenant.FromContext(ctx); !ok {
		if actor, ok := identity.FromContext(ctx); ok && strings.TrimSpace(actor.TenantID) != "" {
			if derived, err := tenant.WithTenant(ctx, actor.TenantID); err == nil {
				ctx = derived
			}
		}
	}

	if protected && s.requireTenant {
		if _, ok := tenant.FromContext(ctx); !ok {
			return nil, &HTTPError{
				Status:  http.StatusBadRequest,
				Code:    "missing_tenant",
				Message: tenant.ErrMissingTenant.Error(),
			}
		}
	}

	return r.WithContext(ctx), nil
}

func methodNotAllowed(method, p, allow string) error {
	return &HTTPError{
		Status:  http.StatusMethodNotAllowed,
		Code:    "method_not_allowed",
		Message: fmt.Sprintf("Method %s is not allowed for %s.", method, p),
		Headers: map[string]string{"Allow": allow},
	}
}
