package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// RunnerOption configura dependencias opcionais do Runner.
type RunnerOption func(*Runner)

// WithKnowledgeSearcher configura o buscador de bases de conhecimento (RAG).
// Quando configurado e AgentDefinition.KnowledgeBaseIDs nao esta vazio, a
// ferramenta search_knowledge e exposta automaticamente ao modelo.
func WithKnowledgeSearcher(fn KnowledgeSearcher) RunnerOption {
	return func(r *Runner) {
		r.knowledgeSearcher = fn
	}
}

// WithPermissionChecker configura a verificacao fail-closed de permissoes
// antes de qualquer execucao de ferramenta.
func WithPermissionChecker(fn PermissionChecker) RunnerOption {
	return func(r *Runner) {
		r.permissionChecker = fn
	}
}

// WithUsageHook configura o callback de auditoria e contabilidade de consumo
// invocado ao final de cada chamada a Run.
func WithUsageHook(fn UsageHook) RunnerOption {
	return func(r *Runner) {
		r.usageHook = fn
	}
}

// WithSessionStore configura o armazenamento de historico por sessao.
func WithSessionStore(store SessionStore) RunnerOption {
	return func(r *Runner) {
		r.sessionStore = store
	}
}

// WithClock configura a funcao de relogio utilizada para medir duracao e
// timestamps em RunResult e RunUsageRecord.
func WithClock(clock func() time.Time) RunnerOption {
	return func(r *Runner) {
		if clock != nil {
			r.clock = clock
		}
	}
}

// WithEventBus conecta um *events.Bus para publicar automaticamente eventos
// de streaming em "agent.stream.<kind>" (integracao direta com SSEHandler).
func WithEventBus(bus *events.Bus) RunnerOption {
	return func(r *Runner) {
		r.eventBus = bus
	}
}

// WithContextCompaction habilita a compactacao automatica de historico quando
// os tokens estimados da sessao ultrapassarem maxTokens, preservando as
// keepRecent mensagens mais recentes.
func WithContextCompaction(maxTokens int64, keepRecent int, compactor ContextCompactor) RunnerOption {
	return func(r *Runner) {
		r.compactMaxTokens = maxTokens
		r.compactKeepRecent = keepRecent
		r.compactor = compactor
	}
}

// WithBudgetChecker configura o hook externo de validacao de orcamento
// (ex.: modules/billing ou modules/credits) verificado antes e durante o loop.
func WithBudgetChecker(fn BudgetChecker) RunnerOption {
	return func(r *Runner) {
		r.budgetChecker = fn
	}
}

// WithAttachmentProcessor configura o processador multimodal para anexos em
// RunRequest.Attachments antes de chamar o modelo.
func WithAttachmentProcessor(p AttachmentProcessor) RunnerOption {
	return func(r *Runner) {
		r.attachmentProcessor = p
	}
}

// WithRunHooks configura os lifecycle hooks do Runner (BeforeModel, AfterModel,
// BeforeTool, AfterTool, OnError).
func WithRunHooks(hooks RunHooks) RunnerOption {
	return func(r *Runner) {
		r.hooks = hooks
	}
}

type registeredTool struct {
	def        ai.ToolDefinition
	handler    ToolHandler
	serverName string
	mcpServer  *sdkmcp.Server
	isWrite    bool
}

// Runner orquestra agentes de IA com ferramentas customizadas, servidores MCP
// em memoria (runtime/mcp), RAG com citacoes, permissoes fail-closed e sessoes.
type Runner struct {
	provider            ai.Provider
	knowledgeSearcher   KnowledgeSearcher
	permissionChecker   PermissionChecker
	usageHook           UsageHook
	sessionStore        SessionStore
	clock               func() time.Time
	eventBus            *events.Bus
	compactMaxTokens    int64
	compactKeepRecent   int
	compactor           ContextCompactor
	budgetChecker       BudgetChecker
	attachmentProcessor AttachmentProcessor
	hooks               RunHooks

	mu        sync.RWMutex
	agents    map[string]map[string]AgentDefinition // tenantID -> agentID -> def
	tools     map[string]registeredTool             // toolName -> registeredTool
	toolOrder []string
}

// NewRunner cria um novo Runner vinculado ao provedor de IA informado.
func NewRunner(provider ai.Provider, opts ...RunnerOption) *Runner {
	r := &Runner{
		provider:     provider,
		sessionStore: NewMemorySessionStore(DefaultMaxSessionMessages),
		clock:        time.Now,
		agents:       make(map[string]map[string]AgentDefinition),
		tools:        make(map[string]registeredTool),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(r)
		}
	}
	return r
}

// RegisterAgent registra ou atualiza uma definicao de agente no namespace do
// tenant presente em ctx (fail-closed via tenant.Require).
func (r *Runner) RegisterAgent(ctx context.Context, def AgentDefinition) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(def.ID) == "" {
		return fmt.Errorf("%w: id is required", ErrInvalidAgent)
	}
	if def.TenantID != "" && def.TenantID != tenantID {
		return fmt.Errorf("%w: agent tenant_id %q does not match context tenant %q", ErrInvalidAgent, def.TenantID, tenantID)
	}

	cloned := def.Clone()
	cloned.TenantID = tenantID
	if cloned.MaxSteps <= 0 {
		cloned.MaxSteps = DefaultMaxSteps
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	byTenant, ok := r.agents[tenantID]
	if !ok {
		byTenant = make(map[string]AgentDefinition)
		r.agents[tenantID] = byTenant
	}
	byTenant[cloned.ID] = cloned
	return nil
}

// GetAgent retorna a definicao do agente no tenant presente em ctx.
func (r *Runner) GetAgent(ctx context.Context, id string) (AgentDefinition, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return AgentDefinition{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	byTenant, ok := r.agents[tenantID]
	if !ok {
		return AgentDefinition{}, fmt.Errorf("%w: %s", ErrAgentNotFound, id)
	}
	def, ok := byTenant[id]
	if !ok {
		return AgentDefinition{}, fmt.Errorf("%w: %s", ErrAgentNotFound, id)
	}
	return def.Clone(), nil
}

// ListAgents retorna todos os agentes registrados para o tenant presente em ctx,
// ordenados por ID.
func (r *Runner) ListAgents(ctx context.Context) ([]AgentDefinition, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	byTenant := r.agents[tenantID]
	if len(byTenant) == 0 {
		return nil, nil
	}
	out := make([]AgentDefinition, 0, len(byTenant))
	for _, def := range byTenant {
		out = append(out, def.Clone())
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// RegisterTool registra uma ferramenta customizada para uso pelos agentes.
func (r *Runner) RegisterTool(def ai.ToolDefinition, fn ToolHandler) error {
	if strings.TrimSpace(def.Name) == "" {
		return fmt.Errorf("%w: tool name is required", ErrInvalidTool)
	}
	if fn == nil {
		return fmt.Errorf("%w: tool handler is nil for %q", ErrInvalidTool, def.Name)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tools[def.Name]; !exists {
		r.toolOrder = append(r.toolOrder, def.Name)
	}
	r.tools[def.Name] = registeredTool{
		def:     def.Clone(),
		handler: fn,
	}
	return nil
}

// RegisterMCPServer descobre automaticamente todas as ferramentas expostas por
// um *sdkmcp.Server via Catalog() e as registra para invocacao direta em memoria
// via CallTool(...).
func (r *Runner) RegisterMCPServer(name string, srv *sdkmcp.Server) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%w: server name is required", ErrInvalidTool)
	}
	if srv == nil {
		return ErrNilMCPServer
	}

	catalog := srv.Catalog()

	r.mu.Lock()
	defer r.mu.Unlock()

	for _, td := range catalog.Tools {
		toolDef := ai.ToolDefinition{
			Name:        td.Name,
			Description: td.Description,
			Parameters:  slices.Clone(td.InputSchema),
		}
		if _, exists := r.tools[td.Name]; !exists {
			r.toolOrder = append(r.toolOrder, td.Name)
		}
		r.tools[td.Name] = registeredTool{
			def:        toolDef,
			serverName: name,
			mcpServer:  srv,
			isWrite:    td.Permission != sdkmcp.PermissionRead,
		}
	}
	return nil
}

// Run executa o agente informado em um loop multi-turno (Chat -> ToolCalls ->
// resposta final), isolado por tenant (fail-closed via tenant.Require).
func (r *Runner) Run(ctx context.Context, req RunRequest) (RunResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return RunResult{}, err
	}
	if r.provider == nil {
		return RunResult{}, ErrNilProvider
	}

	agentDef, err := r.GetAgent(ctx, req.AgentID)
	if err != nil {
		return RunResult{}, err
	}
	if !agentDef.Active {
		return RunResult{}, fmt.Errorf("%w: %s", ErrAgentInactive, agentDef.ID)
	}

	return r.runInternal(ctx, tenantID, agentDef, req, false, nil)
}

func (r *Runner) runInternal(
	ctx context.Context,
	tenantID string,
	agentDef AgentDefinition,
	req RunRequest,
	streaming bool,
	emit func(StreamEvent),
) (RunResult, error) {
	start := r.clock()
	actor, _ := identity.FromContext(ctx)

	maxSteps := agentDef.MaxSteps
	if maxSteps <= 0 {
		maxSteps = DefaultMaxSteps
	}

	maxCost := agentDef.MaxCostMicroCents
	if req.MaxCostMicroCents > 0 {
		maxCost = req.MaxCostMicroCents
	}
	maxTokens := agentDef.MaxTokens
	if req.MaxTokens > 0 {
		maxTokens = req.MaxTokens
	}

	hasKnowledge := len(agentDef.KnowledgeBaseIDs) > 0 && r.knowledgeSearcher != nil
	availableTools, allowedSet := r.resolveToolsForAgent(agentDef, hasKnowledge)

	var (
		totalUsage       ai.Usage
		citations        []KnowledgeHit
		traces           []ToolTrace
		handoffRequested bool
		handoffReason    string
		lastModel        = agentDef.Model
		lastProvider     = r.provider.Name()
	)

	emitUsage := func(steps int, runErr error) {
		if runErr != nil && r.hooks.OnError != nil {
			r.hooks.OnError(ctx, runErr)
		}
		if r.usageHook == nil {
			return
		}
		r.usageHook(ctx, RunUsageRecord{
			TenantID:  tenantID,
			AgentID:   agentDef.ID,
			SessionID: req.SessionID,
			ActorID:   actor.ID,
			Model:     lastModel,
			Provider:  lastProvider,
			Steps:     steps,
			Usage:     totalUsage,
			Duration:  r.clock().Sub(start),
			Timestamp: r.clock(),
			Err:       runErr,
		})
	}

	checkBudget := func(step int) error {
		if maxCost > 0 && totalUsage.CostMicroCents > maxCost {
			return fmt.Errorf("%w: cost %d exceeds max_cost_micro_cents %d", ErrBudgetExceeded, totalUsage.CostMicroCents, maxCost)
		}
		if maxTokens > 0 && totalUsage.TotalTokens > maxTokens {
			return fmt.Errorf("%w: tokens %d exceeds max_tokens %d", ErrBudgetExceeded, totalUsage.TotalTokens, maxTokens)
		}
		if r.budgetChecker != nil {
			if err := r.budgetChecker(ctx, BudgetCheckRequest{
				TenantID:          tenantID,
				AgentID:           agentDef.ID,
				SessionID:         req.SessionID,
				ActorID:           actor.ID,
				Step:              step,
				Usage:             totalUsage,
				MaxCostMicroCents: maxCost,
				MaxTokens:         maxTokens,
			}); err != nil {
				return err
			}
		}
		return nil
	}

	// Pre-verificacao de orcamento antes de iniciar chamadas ao modelo.
	if err := checkBudget(0); err != nil {
		emitUsage(0, err)
		return RunResult{}, err
	}

	var history []ai.Message
	var err error
	if req.SessionID != "" && r.sessionStore != nil {
		history, err = r.sessionStore.History(ctx, tenantID, req.SessionID)
		if err != nil {
			emitUsage(0, err)
			return RunResult{}, err
		}
		if r.compactMaxTokens > 0 && r.compactor != nil {
			compacted, didCompact, compactErr := compactHistory(ctx, history, r.compactMaxTokens, r.compactKeepRecent, r.compactor)
			if compactErr != nil {
				emitUsage(0, compactErr)
				return RunResult{}, compactErr
			}
			if didCompact {
				history = compacted
				if clearErr := r.sessionStore.Clear(ctx, tenantID, req.SessionID); clearErr != nil {
					emitUsage(0, clearErr)
					return RunResult{}, clearErr
				}
				if appendErr := r.sessionStore.Append(ctx, tenantID, req.SessionID, history...); appendErr != nil {
					emitUsage(0, appendErr)
					return RunResult{}, appendErr
				}
			}
		}
	}

	userMsg, err := buildUserMessage(ctx, req.Input, req.Attachments, r.attachmentProcessor)
	if err != nil {
		emitUsage(0, err)
		return RunResult{}, err
	}

	messages := make([]ai.Message, 0, len(history)+2)
	if sysPrompt := buildSystemPrompt(agentDef.SystemPrompt, req.ExtraContext); sysPrompt != "" {
		messages = append(messages, ai.SystemMessage(sysPrompt))
	}
	messages = append(messages, history...)
	messages = append(messages, userMsg)

	sessionDelta := []ai.Message{userMsg}

	for step := 1; step <= maxSteps; step++ {
		if err := ctx.Err(); err != nil {
			emitUsage(step-1, err)
			return RunResult{}, err
		}

		if streaming && emit != nil {
			emit(StreamEvent{
				Kind: StreamThinking,
				Step: step,
			})
		}

		chatReq := ai.ChatRequest{
			Model:       agentDef.Model,
			Messages:    messages,
			Tools:       availableTools,
			Temperature: agentDef.Temperature,
			Metadata:    agentDef.Metadata,
		}

		if r.hooks.BeforeModel != nil {
			if err := r.hooks.BeforeModel(ctx, &chatReq); err != nil {
				emitUsage(step, err)
				return RunResult{}, err
			}
		}

		var resp ai.ChatResponse
		if streaming {
			resp, err = r.callModelStreaming(ctx, chatReq, step, emit)
		} else {
			resp, err = r.provider.Chat(ctx, chatReq)
		}
		if err != nil {
			emitUsage(step, err)
			return RunResult{}, err
		}

		if r.hooks.AfterModel != nil {
			if err := r.hooks.AfterModel(ctx, &resp); err != nil {
				emitUsage(step, err)
				return RunResult{}, err
			}
		}

		if resp.Model != "" {
			lastModel = resp.Model
		}
		if resp.Provider != "" {
			lastProvider = resp.Provider
		}
		totalUsage = totalUsage.Add(resp.Usage)

		if err := checkBudget(step); err != nil {
			emitUsage(step, err)
			return RunResult{
				Citations:        citations,
				ToolTrace:        traces,
				Steps:            step,
				TotalUsage:       totalUsage,
				HandoffRequested: handoffRequested,
				HandoffReason:    handoffReason,
				Duration:         r.clock().Sub(start),
			}, err
		}

		assistantMsg := resp.Message.Clone()
		if assistantMsg.Role == "" {
			assistantMsg.Role = ai.RoleAssistant
		}
		messages = append(messages, assistantMsg)
		sessionDelta = append(sessionDelta, assistantMsg)

		if len(assistantMsg.ToolCalls) == 0 {
			if req.SessionID != "" && r.sessionStore != nil {
				if err := r.sessionStore.Append(ctx, tenantID, req.SessionID, sessionDelta...); err != nil {
					emitUsage(step, err)
					return RunResult{}, err
				}
			}
			result := RunResult{
				Content:          assistantMsg.Text(),
				Citations:        citations,
				ToolTrace:        traces,
				Steps:            step,
				TotalUsage:       totalUsage,
				HandoffRequested: handoffRequested,
				HandoffReason:    handoffReason,
				Duration:         r.clock().Sub(start),
			}
			emitUsage(step, nil)
			return result, nil
		}

		for _, tc := range assistantMsg.ToolCalls {
			toolStart := r.clock()
			tcCopy := tc.Clone()

			if r.hooks.BeforeTool != nil {
				if hookErr := r.hooks.BeforeTool(ctx, &tcCopy); hookErr != nil {
					toolDur := r.clock().Sub(toolStart)
					errStr := encodeToolError(hookErr)
					if r.hooks.AfterTool != nil {
						r.hooks.AfterTool(ctx, tcCopy, "", hookErr)
					}
					traces = append(traces, ToolTrace{
						Step:      step,
						ToolName:  tcCopy.Name,
						Arguments: string(tcCopy.Arguments),
						Error:     hookErr.Error(),
						Duration:  toolDur,
					})
					if streaming && emit != nil {
						emit(StreamEvent{
							Kind:      StreamToolResult,
							Step:      step,
							ToolName:  tcCopy.Name,
							Arguments: string(tcCopy.Arguments),
							Error:     hookErr.Error(),
							Err:       hookErr,
						})
					}
					toolMsg := ai.ToolMessage(tcCopy.ID, errStr)
					messages = append(messages, toolMsg)
					sessionDelta = append(sessionDelta, toolMsg)
					continue
				}
			}

			if streaming && emit != nil {
				emit(StreamEvent{
					Kind:      StreamToolCall,
					Step:      step,
					ToolName:  tcCopy.Name,
					Arguments: string(tcCopy.Arguments),
				})
			}

			outStr, serverName, toolCitations, knowledgeTokens, hfReq, hfReason, toolErr := r.executeToolCall(
				ctx,
				agentDef,
				actor,
				allowedSet,
				hasKnowledge,
				tcCopy,
			)
			toolDur := r.clock().Sub(toolStart)

			if r.hooks.AfterTool != nil {
				r.hooks.AfterTool(ctx, tcCopy, outStr, toolErr)
			}

			if knowledgeTokens > 0 {
				totalUsage.TotalTokens += knowledgeTokens
			}
			if len(toolCitations) > 0 {
				citations = append(citations, toolCitations...)
			}
			if hfReq {
				handoffRequested = true
				handoffReason = hfReason
				if streaming && emit != nil {
					emit(StreamEvent{
						Kind:          StreamHandoff,
						Step:          step,
						ToolName:      tcCopy.Name,
						HandoffReason: hfReason,
					})
				}
			}

			trace := ToolTrace{
				Step:       step,
				ToolName:   tcCopy.Name,
				ServerName: serverName,
				Arguments:  string(tcCopy.Arguments),
				Result:     outStr,
				Duration:   toolDur,
			}
			if toolErr != nil {
				trace.Error = toolErr.Error()
				outStr = encodeToolError(toolErr)
			}
			traces = append(traces, trace)

			if streaming && emit != nil {
				ev := StreamEvent{
					Kind:       StreamToolResult,
					Step:       step,
					ToolName:   tcCopy.Name,
					ServerName: serverName,
					Arguments:  string(tcCopy.Arguments),
					Result:     outStr,
				}
				if toolErr != nil {
					ev.Error = toolErr.Error()
					ev.Err = toolErr
				}
				emit(ev)
			}

			toolMsg := ai.ToolMessage(tcCopy.ID, outStr)
			messages = append(messages, toolMsg)
			sessionDelta = append(sessionDelta, toolMsg)
		}
	}

	result := RunResult{
		Citations:        citations,
		ToolTrace:        traces,
		Steps:            maxSteps,
		TotalUsage:       totalUsage,
		HandoffRequested: handoffRequested,
		HandoffReason:    handoffReason,
		Duration:         r.clock().Sub(start),
	}
	emitUsage(maxSteps, ErrMaxStepsExceeded)
	return result, ErrMaxStepsExceeded
}

func (r *Runner) resolveToolsForAgent(def AgentDefinition, hasKnowledge bool) ([]ai.ToolDefinition, map[string]struct{}) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	hasExplicitAllowlist := len(def.AllowedTools) > 0
	explicitAllowed := make(map[string]struct{}, len(def.AllowedTools))
	for _, name := range def.AllowedTools {
		explicitAllowed[name] = struct{}{}
	}

	allowedSet := make(map[string]struct{})
	defs := make([]ai.ToolDefinition, 0, len(r.toolOrder)+2)

	for _, name := range r.toolOrder {
		rt := r.tools[name]
		if hasExplicitAllowlist {
			if _, ok := explicitAllowed[name]; !ok {
				continue
			}
		} else if rt.isWrite {
			// Com AllowedTools vazio, tools MCP de escrita/delete nao sao expostas.
			continue
		}
		allowedSet[name] = struct{}{}
		defs = append(defs, rt.def.Clone())
	}

	if hasKnowledge {
		allowedSet[SearchKnowledgeToolName] = struct{}{}
		defs = append(defs, ai.ToolDefinition{
			Name:        SearchKnowledgeToolName,
			Description: "Busca informacoes nas bases de conhecimento do agente e retorna resposta com citacoes.",
			Parameters:  json.RawMessage(`{"type":"object","properties":{"question":{"type":"string","description":"Pergunta a pesquisar na base de conhecimento."}},"required":["question"]}`),
		})
	}

	if def.FallbackToHuman {
		allowedSet[HandoffToolName] = struct{}{}
		defs = append(defs, ai.ToolDefinition{
			Name:        HandoffToolName,
			Description: "Solicita transferencia da conversa para um atendente humano.",
			Parameters:  json.RawMessage(`{"type":"object","properties":{"reason":{"type":"string","description":"Motivo da transferencia para atendimento humano."}},"required":["reason"]}`),
		})
	}

	return defs, allowedSet
}

func (r *Runner) executeToolCall(
	ctx context.Context,
	agentDef AgentDefinition,
	actor identity.Actor,
	allowedSet map[string]struct{},
	hasKnowledge bool,
	tc ai.ToolCall,
) (resultStr string, serverName string, citations []KnowledgeHit, knowledgeTokens int64, handoffReq bool, handoffReason string, err error) {
	if _, ok := allowedSet[tc.Name]; !ok {
		return "", "", nil, 0, false, "", fmt.Errorf("%w: %s", ErrToolNotAllowed, tc.Name)
	}

	if r.permissionChecker != nil {
		if permErr := r.permissionChecker(ctx, actor, tc.Name); permErr != nil {
			return "", "", nil, 0, false, "", fmt.Errorf("%w: %w", ErrPermissionDenied, permErr)
		}
	}

	if tc.Name == SearchKnowledgeToolName && hasKnowledge {
		var payload struct {
			Question string `json:"question"`
		}
		if len(tc.Arguments) > 0 {
			if err := json.Unmarshal(tc.Arguments, &payload); err != nil {
				return "", "", nil, 0, false, "", fmt.Errorf("agents: invalid %s arguments: %w", SearchKnowledgeToolName, err)
			}
		}
		res, err := r.knowledgeSearcher(ctx, slices.Clone(agentDef.KnowledgeBaseIDs), payload.Question)
		if err != nil {
			return "", "", nil, 0, false, "", err
		}
		encoded, err := json.Marshal(res)
		if err != nil {
			return "", "", nil, 0, false, "", err
		}
		return string(encoded), "", slices.Clone(res.Citations), res.TokensUsed, false, "", nil
	}

	if tc.Name == HandoffToolName && agentDef.FallbackToHuman {
		var payload struct {
			Reason string `json:"reason"`
		}
		if len(tc.Arguments) > 0 {
			_ = json.Unmarshal(tc.Arguments, &payload)
		}
		return `{"handoff_requested":true}`, "", nil, 0, true, payload.Reason, nil
	}

	r.mu.RLock()
	rt, exists := r.tools[tc.Name]
	r.mu.RUnlock()
	if !exists {
		return "", "", nil, 0, false, "", fmt.Errorf("%w: %s", ErrToolNotFound, tc.Name)
	}

	if rt.mcpServer != nil {
		argsMap := make(map[string]any)
		if len(tc.Arguments) > 0 {
			if err := json.Unmarshal(tc.Arguments, &argsMap); err != nil {
				return "", rt.serverName, nil, 0, false, "", fmt.Errorf("agents: invalid mcp tool arguments: %w", err)
			}
		}
		mcpRes, callErr := rt.mcpServer.CallTool(ctx, tc.Name, argsMap)
		if callErr != nil {
			return "", rt.serverName, nil, 0, false, "", callErr
		}
		out, isErr := formatMCPResult(mcpRes)
		if isErr {
			return out, rt.serverName, nil, 0, false, "", fmt.Errorf("agents: mcp tool %s returned error: %s", tc.Name, out)
		}
		return out, rt.serverName, nil, 0, false, "", nil
	}

	val, callErr := rt.handler(ctx, tc.Arguments)
	if callErr != nil {
		return "", "", nil, 0, false, "", callErr
	}
	return formatToolValue(val), "", nil, 0, false, "", nil
}

func buildSystemPrompt(base string, extra map[string]string) string {
	if len(extra) == 0 {
		return base
	}
	keys := make([]string, 0, len(extra))
	for k := range extra {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	if base != "" {
		sb.WriteString(base)
		sb.WriteString("\n\n")
	}
	sb.WriteString("Contexto adicional:\n")
	for _, k := range keys {
		sb.WriteString("- ")
		sb.WriteString(k)
		sb.WriteString(": ")
		sb.WriteString(extra[k])
		sb.WriteByte('\n')
	}
	return strings.TrimSpace(sb.String())
}

func formatToolValue(val any) string {
	if val == nil {
		return "null"
	}
	if s, ok := val.(string); ok {
		return s
	}
	encoded, err := json.Marshal(val)
	if err != nil {
		return fmt.Sprintf("%v", val)
	}
	return string(encoded)
}

func formatMCPResult(res any) (string, bool) {
	if res == nil {
		return "", false
	}
	encoded, err := json.Marshal(res)
	if err != nil {
		return fmt.Sprintf("%v", res), false
	}
	var parsed struct {
		IsError bool `json:"isError"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(encoded, &parsed); err != nil {
		return string(encoded), false
	}
	var texts []string
	for _, c := range parsed.Content {
		if c.Text != "" {
			texts = append(texts, c.Text)
		}
	}
	if len(texts) > 0 {
		return strings.Join(texts, "\n"), parsed.IsError
	}
	return string(encoded), parsed.IsError
}

func encodeToolError(err error) string {
	encoded, marshalErr := json.Marshal(map[string]string{
		"error": err.Error(),
	})
	if marshalErr != nil {
		return `{"error":"tool execution failed"}`
	}
	return string(encoded)
}
