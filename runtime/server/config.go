package server

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
	"github.com/promovaweb/go-sdk/core/tenant"
)

const (
	// DefaultHost is the default loopback bind address.
	DefaultHost = "127.0.0.1"
	// DefaultPort is the default TCP port when none is configured.
	DefaultPort = 8080
	// DefaultReadHeaderTimeout is the default HTTP server read header timeout.
	DefaultReadHeaderTimeout = 10 * time.Second
	// DefaultReadTimeout is the default HTTP server read timeout.
	DefaultReadTimeout = 30 * time.Second
	// DefaultWriteTimeout is the default HTTP server write timeout.
	DefaultWriteTimeout = 60 * time.Second
	// DefaultIdleTimeout is the default HTTP server idle timeout.
	DefaultIdleTimeout = 120 * time.Second
)

// Authenticator resolves an identity.Actor from an incoming HTTP request.
// Returning an error causes protected API endpoints to respond with 401 Unauthorized.
type Authenticator func(r *http.Request) (identity.Actor, error)

// StatusProvider supplies optional application-specific status data for GET /api/v1/status.
type StatusProvider func(ctx context.Context) (any, error)

// Config configures a Server instance.
type Config struct {
	// Name is the service name advertised in /healthz, /api/v1/status, and OpenAPI.
	// When empty and MCPServer is set, it falls back to the MCP server branding name.
	Name string
	// Version is the service version advertised in /healthz, /api/v1/status, and OpenAPI.
	// When empty and MCPServer is set, it falls back to the MCP server branding version.
	Version string
	// Description is the service description included in OpenAPI and /api/v1/status.
	Description string

	// Host is the listen host used by Start (default "127.0.0.1").
	Host string
	// Port is the listen port used by Start. Use 0 for an ephemeral port.
	// When Port is negative, New returns an error.
	Port int
	// PublicURL is the externally reachable base URL without a trailing slash.
	// When empty, it defaults to LocalBaseURL(Host, Port).
	PublicURL string
	// AllowedOrigins lists additional browser origins allowed for CORS on /api/v1.
	AllowedOrigins []string
	// Modes restricts which HTTP surfaces are mounted (ModeAPI, ModeWeb, ModeMCP, ModeAll).
	// When empty, all surfaces are enabled (ModeAll).
	Modes []Mode

	// MCPServer is the underlying go-sdk/mcp Server used for /api/v1/tools,
	// /api/v1/tools/{name}, /api/v1/mcp, and /api/v1/openapi.json.
	MCPServer *sdkmcp.Server
	// MCPHandler optionally mounts a pre-configured go-sdk/mcp/httpserver.Handler
	// (including /mcp and OAuth 2.1 routes) directly onto the server router.
	MCPHandler *httpserver.Handler
	// MCPHTTPConfig optionally builds and mounts a go-sdk/mcp/httpserver.Handler
	// from MCPServer when MCPHandler is nil.
	MCPHTTPConfig *httpserver.Config

	// WebFS optionally provides an embedded SPA filesystem containing index.html.
	// Non-backend GET/HEAD requests serve static assets or fall back to index.html.
	WebFS fs.FS

	// Authenticator optionally authenticates requests to /api/v1 routes and
	// attaches the resolved identity.Actor to the request context.
	Authenticator Authenticator
	// RequireAuth rejects unauthenticated requests to protected /api/v1 routes
	// (/api/v1/tools, /api/v1/tools/{name}, /api/v1/mcp) with 401 Unauthorized.
	// When Authenticator is set, authentication is always enforced on those routes.
	RequireAuth bool

	// TenantExtractor optionally extracts and validates a tenant ID from incoming
	// /api/v1 requests and attaches it via tenant.WithTenant.
	TenantExtractor tenant.Extractor
	// RequireTenant enforces fail-closed tenant presence on protected /api/v1
	// routes (/api/v1/tools, /api/v1/tools/{name}, /api/v1/mcp), returning 400
	// when no valid tenant is present in the request or context.
	RequireTenant bool

	// Middleware wraps the entire Server handler in order (first is outermost).
	Middleware []func(http.Handler) http.Handler
	// StatusProvider optionally enriches GET /api/v1/status with custom fields.
	StatusProvider StatusProvider
	// CustomRoutes optionally registers additional routes on the internal ServeMux
	// before the SPA fallback.
	CustomRoutes func(mux *http.ServeMux)

	// MaxBodyBytes caps incoming request body size (default MaxRequestBodyBytes = 1 MiB).
	MaxBodyBytes int64
	// Log receives single-line access logs when non-nil.
	Log io.Writer
	// ReadHeaderTimeout overrides the default HTTP server ReadHeaderTimeout.
	ReadHeaderTimeout time.Duration
	// ReadTimeout overrides the default HTTP server ReadTimeout.
	ReadTimeout time.Duration
	// WriteTimeout overrides the default HTTP server WriteTimeout.
	WriteTimeout time.Duration
	// IdleTimeout overrides the default HTTP server IdleTimeout.
	IdleTimeout time.Duration
	// Now overrides the UTC clock for deterministic tests.
	Now func() time.Time
}

// LocalBaseURL computes the local fallback base URL for a host and port.
func LocalBaseURL(host string, port int) string {
	shown := strings.TrimSpace(host)
	if shown == "0.0.0.0" || shown == "::" || shown == "" {
		shown = DefaultHost
	}
	if strings.Contains(shown, ":") && !strings.HasPrefix(shown, "[") {
		shown = "[" + shown + "]"
	}
	return fmt.Sprintf("http://%s:%d", shown, port)
}
