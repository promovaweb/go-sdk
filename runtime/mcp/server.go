package sdkmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// defaultInputSchema is used when a tool leaves InputSchema empty.
var defaultInputSchema = json.RawMessage(`{"type":"object","properties":{}}`)

// registeredTool binds a validated tool declaration and compiled schema to its
// owning module and effective exposed MCP name.
type registeredTool struct {
	// fullName is the exposed MCP tool name.
	fullName string
	// moduleName is the owning module name.
	moduleName string
	// modulePerms is the optional module-level permission ceiling.
	modulePerms *Permissions
	// schema is the compiled InputSchema validator.
	schema *compiledSchema
	// limiter enforces the optional per-tool sliding-window rate limit.
	limiter *toolLimiter
	// tool is the validated tool declaration.
	tool Tool
}

// Server wraps an MCP server with module registration, two-layer permission
// enforcement, input schema validation, dangerous action confirmation, lean
// response formatting, actionable error translation, and sanitized usage logging.
type Server struct {
	// mcpServer is the underlying official MCP SDK server.
	mcpServer *mcp.Server
	// branding holds the configured server identity.
	branding Branding
	// permissions holds the server-level permission ceiling.
	permissions Permissions
	// requireElicitationForBulk blocks bulk destructive actions without elicitation.
	requireElicitationForBulk bool
	// maxResponseBytes caps serialized tool outputs.
	maxResponseBytes int
	// confirmTTL is the lifetime of fallback confirm_token and RequestState values.
	confirmTTL time.Duration
	// confirms stores pending confirmation tokens and SEP-2322 RequestState entries.
	confirms *confirmStore
	// usageRecorder emits sanitized usage events.
	usageRecorder UsageRecorder
	// errorTranslator translates handler errors into *ToolError.
	errorTranslator ErrorTranslator
	// stderr receives STDIO diagnostics, internal error correlation logs, and default slog output.
	stderr io.Writer
	// errLogger writes sanitized internal error correlation records to stderr.
	errLogger *slog.Logger
	// now returns the current UTC time.
	now func() time.Time
	// elicitFn invokes direct session elicitation for pre-2026-07-28 clients; overridable in tests.
	elicitFn func(ctx context.Context, session *mcp.ServerSession, params *mcp.ElicitParams) (*mcp.ElicitResult, error)
	// localMu guards localSessions.
	localMu sync.RWMutex
	// localSessions tracks sessions explicitly connected as local STDIO via RunStdio, RunTransport, or ConnectStdio.
	localSessions map[*mcp.ServerSession]struct{}
	// tools indexes registered tools by their exposed MCP name.
	tools map[string]registeredTool
	// toolOrder preserves deterministic registration order.
	toolOrder []string
	// capMu guards resources, resourceTemplates, and prompts.
	capMu sync.RWMutex
	// resources indexes static MCP resources by URI.
	resources map[string]Resource
	// resourceOrder preserves deterministic static resource registration order.
	resourceOrder []string
	// resourceTemplates indexes RFC 6570 resource templates by URITemplate.
	resourceTemplates map[string]ResourceTemplate
	// resourceTemplateOrder preserves deterministic resource template registration order.
	resourceTemplateOrder []string
	// prompts indexes registered MCP prompts by Name.
	prompts map[string]Prompt
	// promptOrder preserves deterministic prompt registration order.
	promptOrder []string
	// hasCompletion reports whether a completion/complete handler is configured.
	hasCompletion bool
}

// New constructs and validates a new MCP Server from the given options.
//
// Every registered module, filter, schema, and tool is validated eagerly:
// missing annotations, inconsistent permission hints, invalid schemas, unknown
// groups or tool filters, duplicate tool names, or invalid configuration return
// an error immediately.
func New(opts ...Option) (*Server, error) {
	cfg := serverConfig{
		branding: Branding{
			Name:    "mcp-server",
			Version: Version,
		},
		permissions:        DefaultPermissions(),
		prefixPolicy:       PrefixAlways,
		maxResponseBytes:   DefaultMaxResponseBytes,
		confirmTTL:         DefaultConfirmTTL,
		maxPendingConfirms: DefaultMaxPendingConfirms,
		stderr:             os.Stderr,
		now:                func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if err := validateServerConfig(&cfg); err != nil {
		return nil, err
	}
	errLogger := slog.New(slog.NewJSONHandler(cfg.stderr, nil))
	if cfg.usageRecorder == nil {
		cfg.usageRecorder = SlogUsageRecorder(errLogger)
	}

	s := &Server{
		branding:                  cfg.branding,
		permissions:               cfg.permissions,
		requireElicitationForBulk: cfg.requireElicitationForBulk,
		maxResponseBytes:          cfg.maxResponseBytes,
		confirmTTL:                cfg.confirmTTL,
		confirms:                  newConfirmStore(cfg.confirmTTL, cfg.maxPendingConfirms, cfg.now),
		usageRecorder:             cfg.usageRecorder,
		errorTranslator:           cfg.errorTranslator,
		stderr:                    cfg.stderr,
		errLogger:                 errLogger,
		now:                       cfg.now,
		elicitFn: func(ctx context.Context, session *mcp.ServerSession, params *mcp.ElicitParams) (*mcp.ElicitResult, error) {
			return session.Elicit(ctx, params)
		},
		localSessions:     make(map[*mcp.ServerSession]struct{}),
		tools:             make(map[string]registeredTool),
		resources:         make(map[string]Resource),
		resourceTemplates: make(map[string]ResourceTemplate),
		prompts:           make(map[string]Prompt),
		hasCompletion:     cfg.completionHandler != nil,
	}

	serverOpts := &mcp.ServerOptions{
		Instructions: s.branding.Instructions,
	}
	if cfg.completionHandler != nil {
		serverOpts.CompletionHandler = s.wrapCompletionHandler(cfg.completionHandler)
	}
	s.mcpServer = mcp.NewServer(
		&mcp.Implementation{
			Name:    s.branding.Name,
			Version: s.branding.Version,
		},
		serverOpts,
	)
	s.mcpServer.AddReceivingMiddleware(s.listToolsMiddleware())

	usePrefix := len(cfg.modules) > 1 || cfg.prefixPolicy == PrefixAlways
	if err := validateServerFilters(cfg, usePrefix); err != nil {
		return nil, err
	}
	for _, mod := range cfg.modules {
		if err := s.registerModule(mod, cfg, usePrefix); err != nil {
			return nil, err
		}
		for _, r := range mod.Resources {
			if err := s.AddResource(r); err != nil {
				return nil, err
			}
		}
		for _, rt := range mod.ResourceTemplates {
			if err := s.AddResourceTemplate(rt); err != nil {
				return nil, err
			}
		}
		for _, p := range mod.Prompts {
			if err := s.AddPrompt(p); err != nil {
				return nil, err
			}
		}
	}
	for _, r := range cfg.resources {
		if err := s.AddResource(r); err != nil {
			return nil, err
		}
	}
	for _, rt := range cfg.resourceTemplates {
		if err := s.AddResourceTemplate(rt); err != nil {
			return nil, err
		}
	}
	for _, p := range cfg.prompts {
		if err := s.AddPrompt(p); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// validateServerConfig checks core server options before registering modules.
func validateServerConfig(cfg *serverConfig) error {
	if strings.TrimSpace(cfg.branding.Name) == "" {
		return errors.New("sdkmcp: branding Name must not be empty")
	}
	if strings.TrimSpace(cfg.branding.Version) == "" {
		return errors.New("sdkmcp: branding Version must not be empty")
	}
	if len(cfg.modules) == 0 {
		return errors.New("sdkmcp: at least one module must be registered")
	}
	if cfg.maxResponseBytes < minMaxResponseBytes {
		return fmt.Errorf("sdkmcp: max response bytes must be at least %d", minMaxResponseBytes)
	}
	if cfg.confirmTTL <= 0 {
		return errors.New("sdkmcp: confirm TTL must be positive")
	}
	if cfg.maxPendingConfirms < 1 {
		return errors.New("sdkmcp: max pending confirms must be at least 1")
	}
	if cfg.stderr == nil {
		cfg.stderr = io.Discard
	}
	if cfg.now == nil {
		cfg.now = func() time.Time { return time.Now().UTC() }
	}
	return nil
}

// validateServerFilters verifies that server-level WithGroups and WithTools and
// module-level Groups and EnabledTools reference only declared groups and tools.
func validateServerFilters(cfg serverConfig, usePrefix bool) error {
	allGroups := make(map[string]struct{})
	allTools := make(map[string]struct{})
	allFullTools := make(map[string]struct{})

	for _, mod := range cfg.modules {
		if strings.TrimSpace(mod.Name) == "" {
			return errors.New("sdkmcp: module Name must not be empty")
		}
		if len(mod.Tools) == 0 {
			return fmt.Errorf("sdkmcp: module %q must declare at least one tool", mod.Name)
		}
		modGroups := make(map[string]struct{})
		modTools := make(map[string]struct{})
		for _, tool := range mod.Tools {
			if tool.Group != "" {
				modGroups[tool.Group] = struct{}{}
				allGroups[tool.Group] = struct{}{}
			}
			if tool.Name != "" {
				modTools[tool.Name] = struct{}{}
				allTools[tool.Name] = struct{}{}
				fullName := exposedToolName(mod.Name, tool.Name, usePrefix)
				allFullTools[fullName] = struct{}{}
			}
		}
		for _, g := range mod.Groups {
			if _, ok := modGroups[g]; !ok {
				return fmt.Errorf("sdkmcp: module %q unknown group %q (valid groups: %s)", mod.Name, g, sortedKeys(modGroups))
			}
		}
		for _, g := range mod.IsolatedGroups {
			if _, ok := modGroups[g]; !ok {
				return fmt.Errorf("sdkmcp: module %q unknown isolated group %q (valid groups: %s)", mod.Name, g, sortedKeys(modGroups))
			}
		}
		for _, tool := range mod.Tools {
			if tool.Default && tool.Group != "" && slices.Contains(mod.IsolatedGroups, tool.Group) {
				return fmt.Errorf("sdkmcp: module %q tool %q in isolated group %q must not set Default=true", mod.Name, tool.Name, tool.Group)
			}
		}
		for _, t := range mod.EnabledTools {
			if _, ok := modTools[t]; !ok {
				return fmt.Errorf("sdkmcp: module %q unknown tool %q (valid tools: %s)", mod.Name, t, sortedKeys(modTools))
			}
		}
	}

	for _, g := range cfg.groups {
		if _, ok := allGroups[g]; !ok {
			return fmt.Errorf("sdkmcp: unknown group %q (valid groups: %s)", g, sortedKeys(allGroups))
		}
	}
	for _, t := range cfg.tools {
		_, okLocal := allTools[t]
		_, okFull := allFullTools[t]
		if !okLocal && !okFull {
			return fmt.Errorf("sdkmcp: unknown tool %q (valid tools: %s)", t, sortedKeys(allFullTools))
		}
	}
	return nil
}

// sortedKeys formats map keys as a sorted, comma-separated list for error messages.
func sortedKeys(m map[string]struct{}) string {
	if len(m) == 0 {
		return "none"
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, ", ")
}

// exposedToolName computes the MCP wire name for toolName in moduleName.
func exposedToolName(moduleName, toolName string, usePrefix bool) string {
	if usePrefix && !strings.HasPrefix(toolName, moduleName+"_") {
		return moduleName + "_" + toolName
	}
	return toolName
}

// registerModule validates and registers all selected tools from mod.
func (s *Server) registerModule(mod Module, cfg serverConfig, usePrefix bool) error {
	for _, tool := range mod.Tools {
		schema, err := validateTool(mod.Name, tool)
		if err != nil {
			return err
		}
		fullName := exposedToolName(mod.Name, tool.Name, usePrefix)
		if _, exists := s.tools[fullName]; exists {
			return fmt.Errorf("sdkmcp: duplicate tool name %q", fullName)
		}
		if !toolSelected(mod, cfg, tool, fullName) {
			continue
		}
		var limiter *toolLimiter
		if tool.RateLimit != nil {
			limiter = newToolLimiter(tool.RateLimit.MaxUnits, tool.RateLimit.Window)
		}
		reg := registeredTool{
			fullName:    fullName,
			moduleName:  mod.Name,
			modulePerms: mod.Permissions,
			schema:      schema,
			limiter:     limiter,
			tool:        tool,
		}
		s.tools[fullName] = reg
		s.toolOrder = append(s.toolOrder, fullName)
		s.addMCPTool(reg)
	}
	return nil
}

// validateTool validates name, description, handler, schemas, and annotations.
func validateTool(moduleName string, tool Tool) (*compiledSchema, error) {
	if strings.TrimSpace(tool.Name) == "" {
		return nil, fmt.Errorf("sdkmcp: module %q contains a tool with empty Name", moduleName)
	}
	if strings.TrimSpace(tool.Description) == "" {
		return nil, fmt.Errorf("sdkmcp: tool %q must declare Description", tool.Name)
	}
	if tool.Handler == nil {
		return nil, fmt.Errorf("sdkmcp: tool %q must declare Handler", tool.Name)
	}
	if err := validateToolAnnotations(tool); err != nil {
		return nil, err
	}
	schema, err := compileInputSchema(tool.Name, tool.InputSchema)
	if err != nil {
		return nil, err
	}
	if err := validateOutputSchema(tool.Name, tool.OutputSchema); err != nil {
		return nil, err
	}
	if tool.RateLimit != nil {
		if tool.RateLimit.MaxUnits <= 0 {
			return nil, fmt.Errorf("sdkmcp: tool %q RateLimit.MaxUnits must be positive", tool.Name)
		}
		if tool.RateLimit.Window <= 0 {
			return nil, fmt.Errorf("sdkmcp: tool %q RateLimit.Window must be positive", tool.Name)
		}
	}
	return schema, nil
}

// toolSelected decides whether tool is active under the lean default profile
// or the configured group and tool filters. Tools in mod.IsolatedGroups are
// never activated by AllGroups/WithAllGroups and require explicit naming.
func toolSelected(mod Module, cfg serverConfig, tool Tool, fullName string) bool {
	isolated := tool.Group != "" && slices.Contains(mod.IsolatedGroups, tool.Group)
	hasModFilter := len(mod.Groups) > 0 || len(mod.EnabledTools) > 0 || mod.AllGroups
	hasCfgFilter := len(cfg.groups) > 0 || len(cfg.tools) > 0 || cfg.allGroups
	if !hasModFilter && !hasCfgFilter {
		return tool.Default
	}
	if (mod.IncludeDefault || cfg.includeDefault) && tool.Default {
		return true
	}
	if (mod.AllGroups || cfg.allGroups) && !isolated {
		return true
	}
	if slices.Contains(mod.Groups, tool.Group) && tool.Group != "" {
		return true
	}
	if slices.Contains(cfg.groups, tool.Group) && tool.Group != "" {
		return true
	}
	if slices.Contains(mod.EnabledTools, tool.Name) {
		return true
	}
	if slices.Contains(cfg.tools, tool.Name) || slices.Contains(cfg.tools, fullName) {
		return true
	}
	return false
}

// addMCPTool registers reg on the underlying mcp.Server.
func (s *Server) addMCPTool(reg registeredTool) {
	inputSchema := reg.tool.InputSchema
	if len(inputSchema) == 0 {
		inputSchema = defaultInputSchema
	}
	if reg.tool.mayRequireConfirmation() {
		inputSchema = injectConfirmTokenSchema(inputSchema)
	}
	mcpTool := &mcp.Tool{
		Name:        reg.fullName,
		Title:       reg.tool.Annotations.Title,
		Description: reg.tool.Description,
		InputSchema: inputSchema,
		Annotations: reg.tool.Annotations,
	}
	if len(reg.tool.OutputSchema) > 0 {
		mcpTool.OutputSchema = reg.tool.OutputSchema
	}
	s.mcpServer.AddTool(mcpTool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return s.handleToolCall(ctx, reg, req), nil
	})
}

// markLocalSession registers ss as a local STDIO session.
func (s *Server) markLocalSession(ss *mcp.ServerSession) {
	s.localMu.Lock()
	defer s.localMu.Unlock()
	s.localSessions[ss] = struct{}{}
}

// unmarkLocalSession removes ss from the active local STDIO sessions set.
func (s *Server) unmarkLocalSession(ss *mcp.ServerSession) {
	s.localMu.Lock()
	defer s.localMu.Unlock()
	delete(s.localSessions, ss)
}

// isLocalSession reports whether ss was explicitly started as a local STDIO session.
func (s *Server) isLocalSession(ss *mcp.ServerSession) bool {
	if ss == nil {
		return false
	}
	s.localMu.RLock()
	defer s.localMu.RUnlock()
	_, ok := s.localSessions[ss]
	return ok
}

// identityFromRequestExtra extracts per-request authentication identity from
// the official MCP SDK's RequestExtra.TokenInfo populated by HTTP middleware.
func identityFromRequestExtra(extra *mcp.RequestExtra) (auth.Identity, bool) {
	if extra == nil || extra.TokenInfo == nil {
		return auth.Identity{}, false
	}
	ti := extra.TokenInfo
	if ti.Extra != nil {
		if id, ok := ti.Extra["sdkmcp_identity"].(auth.Identity); ok {
			return id, true
		}
	}
	id := auth.Identity{
		Subject:   ti.UserID,
		Scopes:    slices.Clone(ti.Scopes),
		ExpiresAt: ti.Expiration,
		Method:    auth.MethodOAuth,
	}
	if ti.Extra != nil {
		if cid, ok := ti.Extra["client_id"].(string); ok {
			id.ClientID = cid
		}
		if m, ok := ti.Extra["method"].(string); ok && m != "" {
			id.Method = auth.Method(m)
		}
		if tid, ok := ti.Extra["tenant_id"].(string); ok && tid != "" {
			id.TenantID = tid
		}
	}
	return id, true
}

// resolveCaller checks authentication for the current MCP request.
//
// For HTTP requests, the identity MUST come from req.GetExtra().TokenInfo on
// the current HTTP request (never the frozen session-open context). Missing
// TokenInfo on an HTTP request is always refused. For non-HTTP transports
// (in-memory tests or local STDIO), ctx identity or explicit local STDIO
// sessions are accepted.
func (s *Server) resolveCaller(ctx context.Context, req mcp.Request) (auth.Identity, *ToolError) {
	var session *mcp.ServerSession
	var extra *mcp.RequestExtra
	if req != nil {
		if ss, ok := req.GetSession().(*mcp.ServerSession); ok {
			session = ss
		}
		extra = req.GetExtra()
	}

	if id, ok := identityFromRequestExtra(extra); ok {
		if strings.TrimSpace(id.Subject) == "" {
			return auth.Identity{}, NewToolError(
				CodeUnauthorized,
				"Authentication is required.",
				"Authenticate with a valid OAuth token or API key before accessing tools.",
			)
		}
		if id.Expired(s.now()) {
			return auth.Identity{}, NewToolError(
				CodeUnauthorized,
				"Authentication credentials have expired.",
				"Refresh your access token or re-authenticate before retrying.",
			)
		}
		if id.TenantID == "" {
			if tid, ok := tenant.FromContext(ctx); ok {
				id.TenantID = tid
			}
		}
		return id, nil
	}

	// Any request carrying HTTP headers without per-request TokenInfo is refused;
	// never fall back to the session-creation context on HTTP transports.
	if extra != nil && extra.Header != nil {
		return auth.Identity{}, NewToolError(
			CodeUnauthorized,
			"Authentication is required.",
			"Authenticate with a valid OAuth token or API key before accessing tools.",
		)
	}

	if id, ok := auth.IdentityFromContext(ctx); ok {
		if id.Expired(s.now()) {
			return auth.Identity{}, NewToolError(
				CodeUnauthorized,
				"Authentication credentials have expired.",
				"Refresh your access token or re-authenticate before retrying.",
			)
		}
		if id.TenantID == "" {
			if tid, ok := tenant.FromContext(ctx); ok {
				id.TenantID = tid
			}
		}
		return id, nil
	}
	if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
		id := auth.IdentityFromActor(actor)
		if id.TenantID == "" {
			if tid, ok := tenant.FromContext(ctx); ok {
				id.TenantID = tid
			}
		}
		return id, nil
	}
	if !s.isLocalSession(session) {
		return auth.Identity{}, NewToolError(
			CodeUnauthorized,
			"Authentication is required.",
			"Authenticate with a valid OAuth token or API key before accessing tools.",
		)
	}
	clientID := "stdio-client"
	if initParams := session.InitializeParams(); initParams != nil && initParams.ClientInfo != nil && initParams.ClientInfo.Name != "" {
		clientID = initParams.ClientInfo.Name
	}
	tid, _ := tenant.FromContext(ctx)
	return auth.Identity{
		Subject:  "local",
		TenantID: tid,
		ClientID: clientID,
		Method:   auth.MethodEnv,
	}, nil
}

// listToolsMiddleware enforces per-request authentication on tools/list and
// prompt/resource requests and filters tools/list according to the effective
// permissions of the current request's caller.
func (s *Server) listToolsMiddleware() mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method == "prompts/list" || method == "prompts/get" ||
				method == "resources/list" || method == "resources/read" ||
				method == "resources/templates/list" || method == "completion/complete" {
				id, authErr := s.resolveCaller(ctx, req)
				if authErr != nil {
					return nil, authErr
				}
				ctx = auth.EnrichContext(ctx, id)
			}
			res, err := next(ctx, method, req)
			if err != nil || method != "tools/list" {
				return res, err
			}
			listRes, ok := res.(*mcp.ListToolsResult)
			if !ok || listRes == nil {
				return res, nil
			}
			id, authErr := s.resolveCaller(ctx, req)
			if authErr != nil {
				listRes.Tools = []*mcp.Tool{}
				return listRes, nil //nolint:nilerr // unauthenticated callers receive an empty tool list
			}
			filtered := make([]*mcp.Tool, 0, len(listRes.Tools))
			for _, t := range listRes.Tools {
				reg, exists := s.tools[t.Name]
				if !exists {
					continue
				}
				if s.effectivePermissions(id, reg).AllowsTool(reg.tool) {
					filtered = append(filtered, t)
				}
			}
			listRes.Tools = filtered
			return listRes, nil
		}
	}
}

// effectivePermissions computes the intersection of server, module, and
// caller identity permissions for id and reg.
func (s *Server) effectivePermissions(id auth.Identity, reg registeredTool) Permissions {
	perms := s.permissions
	if reg.modulePerms != nil {
		perms = perms.Intersect(*reg.modulePerms)
	}
	if id.Method != auth.MethodEnv {
		perms = perms.Intersect(permissionsFromIdentity(id))
	}
	return perms
}

// handleToolCall enforces authentication, permissions, schema validation,
// confirmation, panic-safe execution, response size capping, error translation,
// and sanitized usage logging for one tool call.
func (s *Server) handleToolCall(ctx context.Context, reg registeredTool, req *mcp.CallToolRequest) *mcp.CallToolResult {
	start := s.now()
	var mcpReq mcp.Request
	if req != nil {
		mcpReq = req
	}
	id, authErr := s.resolveCaller(ctx, mcpReq)
	if authErr != nil {
		s.emitUsage(ctx, auth.Identity{Subject: "anonymous"}, reg, "", start, OutcomeDenied, authErr.Code)
		return errorToolResult(authErr)
	}
	ctx = auth.EnrichContext(ctx, id)
	actor, _ := identity.FromContext(ctx)
	tenantID, _ := tenant.FromContext(ctx)

	rawArgs := json.RawMessage("{}")
	if req != nil && req.Params != nil && len(req.Params.Arguments) > 0 {
		rawArgs = req.Params.Arguments
	}
	argsMap, confirmToken, account, parseErr := decodeToolArguments(rawArgs)
	if parseErr != nil {
		s.emitUsage(ctx, id, reg, "", start, OutcomeError, parseErr.Code)
		return errorToolResult(parseErr)
	}

	// Re-check permissions at execution time (defense in depth alongside tools/list).
	perms := s.effectivePermissions(id, reg)
	if reg.tool.BulkDestructive && !perms.BulkDestructive {
		toolErr := NewToolError(
			CodeBulkDestructiveDisabled,
			fmt.Sprintf("Tool %q performs a bulk destructive operation and is disabled by default.", reg.fullName),
			"Enable AllowBulkDestructive() on the server and ensure the caller has bulk_delete scope.",
		)
		s.emitUsage(ctx, id, reg, account, start, OutcomeDenied, toolErr.Code)
		return errorToolResult(toolErr)
	}
	if reg.tool.BulkWrite && !perms.BulkWrite {
		toolErr := NewToolError(
			CodeBulkWriteDisabled,
			fmt.Sprintf("Tool %q performs a bulk write operation and is disabled by default.", reg.fullName),
			"Enable AllowBulkWrite() on the server and ensure the caller has bulk_write scope.",
		)
		s.emitUsage(ctx, id, reg, account, start, OutcomeDenied, toolErr.Code)
		return errorToolResult(toolErr)
	}
	if !perms.AllowsTool(reg.tool) {
		toolErr := NewToolError(
			CodePermissionDenied,
			fmt.Sprintf("Tool %q requires %q permission, which is not enabled.", reg.fullName, reg.tool.Permission),
			fmt.Sprintf("Enable %s permission on the server configuration and ensure the caller token grants %q scope.", reg.tool.Permission, reg.tool.Permission),
		)
		s.emitUsage(ctx, id, reg, account, start, OutcomeDenied, toolErr.Code)
		return errorToolResult(toolErr)
	}

	// Validate arguments against InputSchema before confirmation and handler.
	if schemaErr := reg.schema.validate(argsMap); schemaErr != nil {
		s.emitUsage(ctx, id, reg, account, start, OutcomeError, schemaErr.Code)
		return errorToolResult(schemaErr)
	}

	cleanRaw, _ := json.Marshal(argsMap)
	call := ToolCall{
		Tool:         reg.fullName,
		Module:       reg.moduleName,
		Account:      account,
		Identity:     id,
		Actor:        actor,
		TenantID:     tenantID,
		RawArguments: cleanRaw,
		Arguments:    argsMap,
	}

	needConfirm := reg.tool.requiresConfirmation()
	if !needConfirm && reg.tool.ShouldConfirm != nil {
		should, err, panicked := safeCallShouldConfirm(ctx, reg.tool.ShouldConfirm, call)
		if panicked {
			corrID := newCorrelationID()
			s.logInternalError(ctx, corrID, reg, "panic")
			toolErr := internalToolError(corrID)
			s.emitUsage(ctx, id, reg, account, start, OutcomeError, toolErr.Code)
			return errorToolResult(toolErr)
		}
		if err != nil {
			toolErr, isInternal := translateError(err, s.errorTranslator)
			if isInternal {
				s.logInternalError(ctx, toolErr.CorrelationID, reg, fmt.Sprintf("%T", err))
			}
			s.emitUsage(ctx, id, reg, account, start, OutcomeError, toolErr.Code)
			return errorToolResult(toolErr)
		}
		needConfirm = should
	}

	if needConfirm {
		res, outcome, errCode := s.confirmDangerousAction(ctx, reg, req, call, confirmToken)
		if res != nil {
			s.emitUsage(ctx, id, reg, account, start, outcome, errCode)
			return res
		}
	}

	if reg.limiter != nil {
		key := id.Subject + ":" + account
		if reg.tool.RateLimit.KeyFunc != nil {
			k, panicked := safeCallRateLimitKey(reg.tool.RateLimit.KeyFunc, call)
			if panicked {
				corrID := newCorrelationID()
				s.logInternalError(ctx, corrID, reg, "panic")
				toolErr := internalToolError(corrID)
				s.emitUsage(ctx, id, reg, account, start, OutcomeError, toolErr.Code)
				return errorToolResult(toolErr)
			}
			key = k
		}
		cost := 1
		if reg.tool.RateLimit.CostFunc != nil {
			c, panicked := safeCallRateLimitCost(reg.tool.RateLimit.CostFunc, call)
			if panicked {
				corrID := newCorrelationID()
				s.logInternalError(ctx, corrID, reg, "panic")
				toolErr := internalToolError(corrID)
				s.emitUsage(ctx, id, reg, account, start, OutcomeError, toolErr.Code)
				return errorToolResult(toolErr)
			}
			cost = c
		}
		if cost > reg.tool.RateLimit.MaxUnits {
			toolErr := NewToolError(
				CodeInvalidArguments,
				fmt.Sprintf("Request for %q requires %d units, exceeding the maximum allowed (%d).", reg.fullName, cost, reg.tool.RateLimit.MaxUnits),
				fmt.Sprintf("Reduce the request size to at most %d units.", reg.tool.RateLimit.MaxUnits),
			)
			s.emitUsage(ctx, id, reg, account, start, OutcomeError, toolErr.Code)
			return errorToolResult(toolErr)
		}
		if !reg.limiter.allow(key, cost, s.now()) {
			toolErr := &ToolError{
				Code:      CodeRateLimited,
				Message:   fmt.Sprintf("Rate limit exceeded for tool %q.", reg.fullName),
				Hint:      fmt.Sprintf("Wait up to %s or reduce the request size before trying again.", reg.tool.RateLimit.Window),
				Retryable: true,
			}
			s.emitUsage(ctx, id, reg, account, start, OutcomeDenied, toolErr.Code)
			return errorToolResult(toolErr)
		}
	}

	value, err, panicked := safeCallHandler(ctx, reg.tool.Handler, call)
	if panicked {
		corrID := newCorrelationID()
		s.logInternalError(ctx, corrID, reg, "panic")
		toolErr := internalToolError(corrID)
		s.emitUsage(ctx, id, reg, account, start, OutcomeError, toolErr.Code)
		return errorToolResult(toolErr)
	}
	if err != nil {
		toolErr, isInternal := translateError(err, s.errorTranslator)
		if isInternal {
			s.logInternalError(ctx, toolErr.CorrelationID, reg, fmt.Sprintf("%T", err))
		}
		s.emitUsage(ctx, id, reg, account, start, OutcomeError, toolErr.Code)
		return errorToolResult(toolErr)
	}

	result, err := buildSuccessResult(value, s.maxResponseBytes)
	if err != nil {
		corrID := newCorrelationID()
		s.logInternalError(ctx, corrID, reg, fmt.Sprintf("%T", err))
		toolErr := internalToolError(corrID)
		s.emitUsage(ctx, id, reg, account, start, OutcomeError, toolErr.Code)
		return errorToolResult(toolErr)
	}

	s.emitUsage(ctx, id, reg, account, start, OutcomeOK, "")
	return result
}

// safeCallHandler invokes handler while catching any panic so the server stays alive.
func safeCallHandler(ctx context.Context, handler ToolHandler, call ToolCall) (val any, err error, panicked bool) {
	defer func() {
		if recover() != nil {
			panicked = true
		}
	}()
	val, err = handler(ctx, call)
	return val, err, false
}

// safeCallPreview invokes previewFn while catching any panic so the server stays alive.
func safeCallPreview(ctx context.Context, previewFn PreviewFunc, call ToolCall) (p Preview, err error, panicked bool) {
	defer func() {
		if recover() != nil {
			panicked = true
		}
	}()
	p, err = previewFn(ctx, call)
	return p, err, false
}

// safeCallShouldConfirm invokes fn while catching any panic so the server stays alive.
func safeCallShouldConfirm(ctx context.Context, fn func(context.Context, ToolCall) (bool, error), call ToolCall) (should bool, err error, panicked bool) {
	defer func() {
		if recover() != nil {
			panicked = true
		}
	}()
	should, err = fn(ctx, call)
	return should, err, false
}

// safeCallRateLimitKey invokes fn while catching any panic so the server stays alive.
func safeCallRateLimitKey(fn func(ToolCall) string, call ToolCall) (key string, panicked bool) {
	defer func() {
		if recover() != nil {
			panicked = true
		}
	}()
	return fn(call), false
}

// safeCallRateLimitCost invokes fn while catching any panic so the server stays alive.
func safeCallRateLimitCost(fn func(ToolCall) int, call ToolCall) (cost int, panicked bool) {
	defer func() {
		if recover() != nil {
			panicked = true
		}
	}()
	return fn(call), false
}

// logInternalError writes a sanitized correlation entry to stderr containing
// only the correlation ID, module, tool, and Go error type (never raw messages).
func (s *Server) logInternalError(ctx context.Context, corrID string, reg registeredTool, errorType string) {
	s.errLogger.LogAttrs(ctx, slog.LevelError, "mcp_internal_error",
		slog.String("correlation_id", corrID),
		slog.String("module", reg.moduleName),
		slog.String("tool", reg.fullName),
		slog.String("error_type", errorType),
	)
}

// computePreview runs reg.tool.Preview safely or returns the default fallback
// preview when no PreviewFunc is configured.
func (s *Server) computePreview(ctx context.Context, reg registeredTool, call ToolCall) (Preview, *mcp.CallToolResult, Outcome, string) {
	if reg.tool.Preview == nil {
		return Preview{
			Summary: fmt.Sprintf("Execute dangerous action %q.", reg.fullName),
		}, nil, "", ""
	}
	p, err, panicked := safeCallPreview(ctx, reg.tool.Preview, call)
	if panicked {
		corrID := newCorrelationID()
		s.logInternalError(ctx, corrID, reg, "panic")
		toolErr := internalToolError(corrID)
		return Preview{}, errorToolResult(toolErr), OutcomeError, toolErr.Code
	}
	if err != nil {
		toolErr, isInternal := translateError(err, s.errorTranslator)
		if isInternal {
			s.logInternalError(ctx, toolErr.CorrelationID, reg, fmt.Sprintf("%T", err))
		}
		return Preview{}, errorToolResult(toolErr), OutcomeError, toolErr.Code
	}
	return p, nil, "", ""
}

// confirmDangerousAction executes MCP Elicitation when supported by the client
// or falls back to a preview + short single-use confirm_token bound to the
// exact subject, client, tool, account, arguments, and canonical preview hash.
//
// Note: a small TOCTOU window still exists between the final preview check and
// the upstream write; tools should combine this with upstream optimistic
// locking or idempotency keys whenever the target API supports them.
//
// Returns a nil CallToolResult when confirmation succeeded and execution may proceed.
func (s *Server) confirmDangerousAction(
	ctx context.Context,
	reg registeredTool,
	req *mcp.CallToolRequest,
	call ToolCall,
	confirmToken string,
) (*mcp.CallToolResult, Outcome, string) {
	preview, errRes, errOutcome, errCode := s.computePreview(ctx, reg, call)
	if errRes != nil {
		return errRes, errOutcome, errCode
	}

	argsHash := canonicalArgsHash(call.Arguments)
	previewHash := canonicalPreviewHash(preview)
	promptMessage, sizeErr := formatConfirmationMessage(preview)
	if sizeErr != nil {
		return errorToolResult(sizeErr), OutcomeDenied, sizeErr.Code
	}

	var session *mcp.ServerSession
	if req != nil {
		session = req.Session
	}
	if supportsFormElicitation(session) {
		elicitParams := &mcp.ElicitParams{
			Mode:            "form",
			Message:         promptMessage,
			RequestedSchema: elicitationConfirmSchema,
		}
		if usesMultiRoundTripElicitation(session) {
			if req.Params != nil && len(req.Params.InputResponses) > 0 {
				switch s.confirms.consume(req.Params.RequestState, call.Identity.Subject, call.Identity.ClientID, reg.fullName, call.Account, argsHash, previewHash) {
				case consumeInvalid:
					toolErr := NewToolError(
						CodeInvalidConfirmToken,
						"The confirmation state is missing, expired, already used, or does not match the tool, account, and arguments.",
						fmt.Sprintf("Call %s again to start a fresh confirmation prompt.", reg.fullName),
					)
					return errorToolResult(toolErr), OutcomeDenied, toolErr.Code
				case consumePreviewChanged:
					changedMsg := "Preview changed (preview_changed) since confirmation was requested; nothing was executed. Review updated preview:\n" + promptMessage
					if len(changedMsg) > MaxConfirmationMessageBytes {
						tooLarge := previewTooLargeError(len(changedMsg))
						return errorToolResult(tooLarge), OutcomeDenied, tooLarge.Code
					}
					freshState := s.confirms.issue(call.Identity.Subject, call.Identity.ClientID, reg.fullName, call.Account, argsHash, previewHash)
					updatedParams := &mcp.ElicitParams{
						Mode:            "form",
						Message:         changedMsg,
						RequestedSchema: elicitationConfirmSchema,
					}
					return &mcp.CallToolResult{
						InputRequests: mcp.InputRequestMap{
							confirmInputRequestID: updatedParams,
						},
						RequestState: freshState,
					}, OutcomeDenied, CodePreviewChanged
				case consumeOK:
					resp := req.Params.InputResponses[confirmInputRequestID]
					elicitRes, _ := resp.(*mcp.ElicitResult)
					return evaluateElicitResult(elicitRes)
				}
			}
			stateToken := s.confirms.issue(call.Identity.Subject, call.Identity.ClientID, reg.fullName, call.Account, argsHash, previewHash)
			return &mcp.CallToolResult{
				InputRequests: mcp.InputRequestMap{
					confirmInputRequestID: elicitParams,
				},
				RequestState: stateToken,
			}, OutcomePreview, ""
		}
		elicitRes, err := s.elicitFn(ctx, session, elicitParams)
		if err != nil {
			toolErr := NewToolError(
				CodeConfirmationFailed,
				"The client could not complete the confirmation prompt.",
				"Retry the call or confirm the action in a client that supports MCP Elicitation.",
			)
			return errorToolResult(toolErr), OutcomeError, toolErr.Code
		}
		if deniedRes, deniedOutcome, deniedCode := evaluateElicitResult(elicitRes); deniedRes != nil {
			return deniedRes, deniedOutcome, deniedCode
		}
		if reg.tool.Preview != nil {
			refreshed, rErrRes, rOutcome, rCode := s.computePreview(ctx, reg, call)
			if rErrRes != nil {
				return rErrRes, rOutcome, rCode
			}
			if canonicalPreviewHash(refreshed) != previewHash {
				refreshedMsg, rSizeErr := formatConfirmationMessage(refreshed)
				if rSizeErr != nil {
					return errorToolResult(rSizeErr), OutcomeDenied, rSizeErr.Code
				}
				return buildElicitationPreviewChangedResult(reg.fullName, refreshed, refreshedMsg), OutcomeDenied, CodePreviewChanged
			}
		}
		return nil, "", ""
	}

	if reg.tool.BulkDestructive && s.requireElicitationForBulk {
		toolErr := NewToolError(
			CodeElicitationRequired,
			fmt.Sprintf("Tool %q requires a client with MCP Elicitation support.", reg.fullName),
			"Run this bulk destructive action from a client that supports MCP Elicitation.",
		)
		return errorToolResult(toolErr), OutcomeDenied, toolErr.Code
	}

	if confirmToken == "" {
		token := s.confirms.issue(call.Identity.Subject, call.Identity.ClientID, reg.fullName, call.Account, argsHash, previewHash)
		return buildPreviewResult(reg.fullName, preview, promptMessage, token, s.confirmTTL), OutcomePreview, ""
	}

	switch s.confirms.consume(confirmToken, call.Identity.Subject, call.Identity.ClientID, reg.fullName, call.Account, argsHash, previewHash) {
	case consumeInvalid:
		toolErr := NewToolError(
			CodeInvalidConfirmToken,
			"The confirmation token is invalid, expired, already used, or does not match the tool, account, and arguments.",
			fmt.Sprintf("Call %s without confirm_token to generate a fresh preview and token.", reg.fullName),
		)
		return errorToolResult(toolErr), OutcomeDenied, toolErr.Code
	case consumePreviewChanged:
		freshToken := s.confirms.issue(call.Identity.Subject, call.Identity.ClientID, reg.fullName, call.Account, argsHash, previewHash)
		return buildPreviewChangedResult(reg.fullName, preview, promptMessage, freshToken, s.confirmTTL), OutcomeDenied, CodePreviewChanged
	default:
		return nil, "", ""
	}
}

// decodeToolArguments parses raw JSON arguments into a map while preserving
// exact numbers as json.Number, extracting confirm_token and validating that
// account is a string when present.
func decodeToolArguments(raw json.RawMessage) (map[string]any, string, string, *ToolError) {
	args, err := unmarshalObjectUseNumber(raw)
	if err != nil {
		return nil, "", "", NewToolError(
			CodeInvalidArguments,
			"Tool arguments must be a valid JSON object.",
			"Pass a JSON object matching the tool input schema.",
		)
	}
	if args == nil {
		args = make(map[string]any)
	}
	var confirmToken string
	if v, ok := args[confirmTokenField]; ok {
		s, ok := v.(string)
		if !ok {
			return nil, "", "", NewToolError(
				CodeInvalidArguments,
				"Field \"confirm_token\" must be a string.",
				"Pass the exact confirm_token string returned by the preview step.",
			)
		}
		confirmToken = s
		delete(args, confirmTokenField)
	}
	var account string
	if v, ok := args["account"]; ok {
		s, ok := v.(string)
		if !ok {
			return nil, "", "", NewToolError(
				CodeInvalidArguments,
				"Field \"account\" must be a string.",
				"Pass a string account alias for \"account\".",
			)
		}
		account = s
	}
	return args, confirmToken, account, nil
}

// emitUsage sends a sanitized UsageEvent to the configured UsageRecorder.
func (s *Server) emitUsage(
	ctx context.Context,
	id auth.Identity,
	reg registeredTool,
	account string,
	start time.Time,
	outcome Outcome,
	errCode string,
) {
	now := s.now()
	duration := now.Sub(start).Milliseconds()
	if duration < 0 {
		duration = 0
	}
	s.usageRecorder.Record(ctx, UsageEvent{
		Timestamp:  now,
		Transport:  transportFromContext(ctx),
		UserID:     id.Subject,
		ClientID:   id.ClientID,
		Module:     reg.moduleName,
		Tool:       reg.fullName,
		Account:    account,
		DurationMS: duration,
		Outcome:    outcome,
		ErrorCode:  errCode,
	})
}

// MCPServer returns the underlying official *mcp.Server so Stage 2 transport
// packages (such as Streamable HTTP) can mount it directly.
func (s *Server) MCPServer() *mcp.Server {
	return s.mcpServer
}

// Branding returns the configured Branding metadata for this server.
func (s *Server) Branding() Branding {
	return s.branding
}

// Permissions returns the configured server-level Permissions.
func (s *Server) Permissions() Permissions {
	return s.permissions
}

// RegisteredTools returns the exposed names of all active tools registered on
// the server in deterministic order.
func (s *Server) RegisteredTools() []string {
	out := make([]string, len(s.toolOrder))
	copy(out, s.toolOrder)
	return out
}

// CallTool invokes a registered tool directly in memory without serializing
// over stdio or HTTP. It runs the full server pipeline: caller authentication
// (via auth.Identity or identity.Actor in ctx), tenant propagation, two-layer
// permission enforcement, input schema validation, dangerous-action
// confirmation (preview + confirm_token), rate limiting, panic recovery,
// response size capping, error translation, and sanitized usage logging.
//
// Lookup and argument-encoding failures return a non-nil error. Tool-level
// errors, permission denials, and confirmation previews are returned in the
// *mcp.CallToolResult just as over MCP transports.
func (s *Server) CallTool(ctx context.Context, name string, args map[string]any) (*mcp.CallToolResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	reg, exists := s.tools[name]
	if !exists {
		return nil, NewToolError(
			CodeNotFound,
			fmt.Sprintf("Tool %q is not registered.", name),
			"Inspect Server.Catalog() or Server.RegisteredTools() for available tools.",
		)
	}
	var rawArgs json.RawMessage
	if args == nil {
		rawArgs = json.RawMessage("{}")
	} else {
		encoded, err := json.Marshal(args)
		if err != nil {
			return nil, NewToolError(
				CodeInvalidArguments,
				"Tool arguments could not be encoded as JSON.",
				"Pass JSON-serializable values in the args map.",
			)
		}
		rawArgs = encoded
	}
	if transportFromContext(ctx) == "stdio" {
		ctx = ContextWithTransport(ctx, "in-process")
	}
	req := &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{
			Name:      name,
			Arguments: rawArgs,
		},
	}
	return s.handleToolCall(ctx, reg, req), nil
}
