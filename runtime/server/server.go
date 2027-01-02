package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// ErrAlreadyStarted is returned when Start is called on a Server that is already running.
var ErrAlreadyStarted = errors.New("server: already started")

// Server is a configurable HTTP server exposing /healthz, /api/v1, OpenAPI 3.1,
// an optional go-sdk/mcp/httpserver handler (/mcp + OAuth 2.1), and an optional
// embedded SPA filesystem.
type Server struct {
	name        string
	version     string
	description string

	mu              sync.RWMutex
	host            string
	port            int
	publicURL       string
	publicURLCustom bool
	addr            string
	started         bool
	httpSrv         *http.Server
	done            chan error

	mcpServer       *sdkmcp.Server
	mcpHandler      *httpserver.Handler
	mcpPath         string
	spa             *SPA
	modes           map[Mode]bool
	activeModes     []Mode
	authenticator   Authenticator
	requireAuth    bool
	tenantExtractor tenant.Extractor
	requireTenant  bool
	statusProvider StatusProvider
	allowedOrigins map[string]bool
	maxBodyBytes   int64
	logWriter      io.Writer
	startedAt      string
	now            func() time.Time

	readHeaderTimeout time.Duration
	readTimeout       time.Duration
	writeTimeout      time.Duration
	idleTimeout       time.Duration

	handler http.Handler
}

// New validates cfg, applies any optional Option modifiers, and constructs a
// Server ready to serve via Handler() or Start().
func New(cfg Config, opts ...Option) (*Server, error) {
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if cfg.Port < 0 || cfg.Port > 65535 {
		return nil, fmt.Errorf("server: invalid port %d", cfg.Port)
	}

	modesMap, activeModes, err := resolveModes(cfg.Modes)
	if err != nil {
		return nil, err
	}

	host := strings.TrimSpace(cfg.Host)
	if host == "" {
		host = DefaultHost
	}

	publicURL := strings.TrimRight(strings.TrimSpace(cfg.PublicURL), "/")
	publicURLCustom := publicURL != ""
	if publicURL == "" {
		publicURL = LocalBaseURL(host, cfg.Port)
	}

	name := strings.TrimSpace(cfg.Name)
	version := strings.TrimSpace(cfg.Version)
	if cfg.MCPServer != nil {
		cat := cfg.MCPServer.Catalog()
		if name == "" {
			name = cat.Server.Name
		}
		if version == "" {
			version = cat.Server.Version
		}
	}
	if name == "" {
		name = "server"
	}

	var mcpHandler *httpserver.Handler
	if modesMap[ModeMCP] {
		mcpHandler = cfg.MCPHandler
		if mcpHandler == nil && cfg.MCPHTTPConfig != nil {
			if cfg.MCPServer == nil {
				return nil, errors.New("server: MCPServer is required when MCPHTTPConfig is set")
			}
			h, err := httpserver.New(cfg.MCPServer, *cfg.MCPHTTPConfig)
			if err != nil {
				return nil, err
			}
			mcpHandler = h
		}
	}

	mcpPath := ""
	if mcpHandler != nil {
		mcpPath = mcpHandler.MCPPath()
	}

	var spa *SPA
	if modesMap[ModeWeb] && cfg.WebFS != nil {
		var err error
		spa, err = NewSPA(cfg.WebFS)
		if err != nil {
			return nil, fmt.Errorf("server: load web fs: %w", err)
		}
	}

	allowedOrigins := make(map[string]bool, len(cfg.AllowedOrigins))
	for _, orig := range cfg.AllowedOrigins {
		if clean := strings.ToLower(strings.TrimRight(strings.TrimSpace(orig), "/")); clean != "" {
			allowedOrigins[clean] = true
		}
	}

	maxBodyBytes := cfg.MaxBodyBytes
	if maxBodyBytes <= 0 {
		maxBodyBytes = MaxRequestBodyBytes
	}

	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}

	readHeaderTimeout := cfg.ReadHeaderTimeout
	if readHeaderTimeout <= 0 {
		readHeaderTimeout = DefaultReadHeaderTimeout
	}
	readTimeout := cfg.ReadTimeout
	if readTimeout <= 0 {
		readTimeout = DefaultReadTimeout
	}
	writeTimeout := cfg.WriteTimeout
	if writeTimeout <= 0 {
		writeTimeout = DefaultWriteTimeout
	}
	idleTimeout := cfg.IdleTimeout
	if idleTimeout <= 0 {
		idleTimeout = DefaultIdleTimeout
	}

	s := &Server{
		name:              name,
		version:           version,
		description:       strings.TrimSpace(cfg.Description),
		host:              host,
		port:              cfg.Port,
		publicURL:         publicURL,
		publicURLCustom:   publicURLCustom,
		mcpServer:         cfg.MCPServer,
		mcpHandler:        mcpHandler,
		mcpPath:           mcpPath,
		spa:               spa,
		modes:             modesMap,
		activeModes:       activeModes,
		authenticator:     cfg.Authenticator,
		requireAuth:       cfg.RequireAuth,
		tenantExtractor:   cfg.TenantExtractor,
		requireTenant:     cfg.RequireTenant,
		statusProvider:    cfg.StatusProvider,
		allowedOrigins:    allowedOrigins,
		maxBodyBytes:      maxBodyBytes,
		logWriter:         cfg.Log,
		startedAt:         nowFn().UTC().Format(time.RFC3339),
		now:               nowFn,
		readHeaderTimeout: readHeaderTimeout,
		readTimeout:       readTimeout,
		writeTimeout:      writeTimeout,
		idleTimeout:       idleTimeout,
	}

	s.handler = s.buildHandler(cfg.CustomRoutes, cfg.Middleware)
	return s, nil
}

func (s *Server) buildHandler(customRoutes func(*http.ServeMux), middleware []func(http.Handler) http.Handler) http.Handler {
	mux := http.NewServeMux()

	if s.HasMode(ModeMCP) && s.mcpHandler != nil {
		s.mcpHandler.RegisterRoutes(mux)
	}

	mux.HandleFunc("/healthz", s.handleHealthz)
	if s.HasMode(ModeAPI) {
		mux.HandleFunc("/api/v1", s.handleAPI)
		mux.HandleFunc("/api/v1/", s.handleAPI)
	}

	if customRoutes != nil {
		customRoutes(mux)
	}

	mux.HandleFunc("/", s.handleFallback)

	var h http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := s.now()
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, s.maxBodyBytes)
		}
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			if s.logWriter != nil {
				line := fmt.Sprintf("%s %s %s %d %dms\n",
					s.now().UTC().Format(time.RFC3339),
					r.Method,
					sanitizeLogPath(r.URL.Path),
					rec.status,
					s.now().Sub(started).Milliseconds(),
				)
				_, _ = io.WriteString(s.logWriter, line)
			}
		}()
		mux.ServeHTTP(rec, r)
	})

	for i := len(middleware) - 1; i >= 0; i-- {
		if middleware[i] != nil {
			h = middleware[i](h)
		}
	}
	return h
}

func (s *Server) handleFallback(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		WriteNoContent(w, corsHeaders(r, s.PublicURL(), s.allowedOrigins))
		return
	}
	if s.spa != nil && !s.isBackendPath(r.URL.Path) && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		s.spa.ServeHTTP(w, r)
		return
	}
	WriteJSON(w, http.StatusNotFound, APIErrorBody{
		Error: APIErrorDetail{
			Code:    "not_found",
			Message: fmt.Sprintf("No route for %s %s.", r.Method, r.URL.Path),
		},
	})
}

func (s *Server) isBackendPath(p string) bool {
	if p == "/healthz" ||
		p == "/api" || strings.HasPrefix(p, "/api/") ||
		p == "/mcp" || strings.HasPrefix(p, "/mcp/") ||
		strings.HasPrefix(p, "/.well-known/") ||
		(strings.HasPrefix(p, "/oauth/") && p != "/oauth/consent") {
		return true
	}
	if s.mcpPath != "" && (p == s.mcpPath || strings.HasPrefix(p, s.mcpPath+"/")) {
		return true
	}
	return false
}

// HasMode reports whether the given surface mode is enabled on this Server.
func (s *Server) HasMode(m Mode) bool {
	if m == ModeAll {
		return s.modes[ModeAPI] && s.modes[ModeWeb] && s.modes[ModeMCP]
	}
	return s.modes[m]
}

// Modes returns a copy of the active surface modes enabled on this Server.
func (s *Server) Modes() []Mode {
	out := make([]Mode, len(s.activeModes))
	copy(out, s.activeModes)
	return out
}

// Handler returns the root http.Handler suitable for use with httptest or an
// external HTTP server.
func (s *Server) Handler() http.Handler {
	return s.handler
}

// Catalog returns a snapshot of the attached MCP server's catalog, or an empty
// Catalog when no MCPServer is configured.
func (s *Server) Catalog() sdkmcp.Catalog {
	if s.mcpServer == nil {
		return sdkmcp.Catalog{
			Server: sdkmcp.Branding{
				Name:    s.name,
				Version: s.version,
			},
			Tools:             []sdkmcp.ToolDescriptor{},
			Resources:         []sdkmcp.ResourceDescriptor{},
			ResourceTemplates: []sdkmcp.ResourceTemplateDescriptor{},
			Prompts:           []sdkmcp.PromptDescriptor{},
		}
	}
	return s.mcpServer.Catalog()
}

// PublicURL returns the active public base URL without a trailing slash.
func (s *Server) PublicURL() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.publicURL
}

// MCPPath returns the mounted MCP endpoint path (e.g. "/mcp"), or "" if no
// MCP HTTP handler is mounted.
func (s *Server) MCPPath() string {
	return s.mcpPath
}

// Addr returns the bound TCP address after Start, or the configured host:port
// before Start.
func (s *Server) Addr() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.addr != "" {
		return s.addr
	}
	return net.JoinHostPort(s.host, fmt.Sprintf("%d", s.port))
}

// Start binds the configured TCP address and begins serving HTTP requests in a
// background goroutine. If ctx is canceled, the server shuts down gracefully.
func (s *Server) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return ErrAlreadyStarted
	}
	addr := net.JoinHostPort(s.host, fmt.Sprintf("%d", s.port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		s.mu.Unlock()
		return fmt.Errorf("server: listen on %s: %w", addr, err)
	}

	if tcpAddr, ok := ln.Addr().(*net.TCPAddr); ok {
		s.port = tcpAddr.Port
		s.addr = tcpAddr.String()
		if !s.publicURLCustom {
			s.publicURL = LocalBaseURL(s.host, s.port)
		}
	} else {
		s.addr = ln.Addr().String()
	}

	httpSrv := &http.Server{
		Handler:           s.handler,
		ReadHeaderTimeout: s.readHeaderTimeout,
		ReadTimeout:       s.readTimeout,
		WriteTimeout:      s.writeTimeout,
		IdleTimeout:       s.idleTimeout,
		MaxHeaderBytes:    1 << 20,
	}
	done := make(chan error, 1)
	s.httpSrv = httpSrv
	s.done = done
	s.started = true
	s.mu.Unlock()

	go func() {
		err := httpSrv.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			done <- err
		}
		close(done)
	}()

	if ctx != nil && ctx.Done() != nil {
		go func() {
			select {
			case <-ctx.Done():
				shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = s.Shutdown(shutCtx)
			case <-done:
			}
		}()
	}

	return nil
}

// Shutdown gracefully stops a running Server and waits for the HTTP serve loop
// to terminate. Calling Shutdown on a server that has not been started is a no-op.
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	httpSrv := s.httpSrv
	done := s.done
	started := s.started
	s.mu.Unlock()

	if !started || httpSrv == nil {
		return nil
	}
	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
	}

	err := httpSrv.Shutdown(ctx)
	if done != nil {
		select {
		case serveErr := <-done:
			if err == nil {
				err = serveErr
			}
		case <-ctx.Done():
			if err == nil {
				err = ctx.Err()
			}
		}
	}

	s.mu.Lock()
	s.started = false
	s.httpSrv = nil
	s.done = nil
	s.mu.Unlock()

	return err
}

func (s *Server) openAPITitle() string {
	if s.name != "" {
		return s.name + " API"
	}
	return "API"
}

func sanitizeLogPath(p string) string {
	for i := 0; i < len(p); i++ {
		if p[i] < 0x20 || p[i] == 0x7f {
			var sb strings.Builder
			sb.Grow(len(p))
			for j := 0; j < len(p); j++ {
				b := p[j]
				if b < 0x20 || b == 0x7f {
					fmt.Fprintf(&sb, "\\x%02x", b)
				} else {
					sb.WriteByte(b)
				}
			}
			return sb.String()
		}
	}
	return p
}

type statusRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.wroteHeader {
		return
	}
	ApplySecurityHeaders(s.Header())
	s.status = code
	s.wroteHeader = true
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if !s.wroteHeader {
		s.WriteHeader(http.StatusOK)
	}
	return s.ResponseWriter.Write(b)
}

func (s *statusRecorder) Flush() {
	if flusher, ok := s.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (s *statusRecorder) Unwrap() http.ResponseWriter {
	return s.ResponseWriter
}
