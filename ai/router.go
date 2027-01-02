package ai

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
)

// Route identifica um destino (provedor e modelo) para execucao no Router.
type Route struct {
	Provider string
	Model    string
}

// UsageHook e chamado apos cada chamada bem-sucedida do Router, permitindo
// contabilizar tokens e custos (por exemplo, integrando com modules/credits).
type UsageHook func(ctx context.Context, usage Usage, resp ChatResponse)

// Router orquestra chamadas entre multiplos provedores de IA com fallback
// ordenado e hooks de contabilidade de uso.
type Router struct {
	mu            sync.RWMutex
	providers     map[string]Provider
	order         []string
	defaultRoutes []Route
	usageHooks    []UsageHook
}

// NewRouter cria um Router registrando os provedores informados.
func NewRouter(providers ...Provider) *Router {
	r := &Router{
		providers: make(map[string]Provider, len(providers)),
	}
	for _, p := range providers {
		r.Register(p)
	}
	return r
}

// Name retorna o nome do Router como Provider.
func (r *Router) Name() string {
	return "router"
}

// Register adiciona ou substitui um provedor no Router.
func (r *Router) Register(p Provider) *Router {
	if p == nil || p.Name() == "" {
		return r
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	name := p.Name()
	if _, exists := r.providers[name]; !exists {
		r.order = append(r.order, name)
	}
	r.providers[name] = p
	return r
}

// Provider retorna o provedor registrado sob o nome informado.
func (r *Router) Provider(name string) (Provider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.providers[name]
	return p, ok
}

// WithUsageHook registra um hook executado apos cada chamada bem-sucedida.
func (r *Router) WithUsageHook(fn UsageHook) *Router {
	if fn == nil {
		return r
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.usageHooks = append(r.usageHooks, fn)
	return r
}

// WithDefaultRoutes define a ordem padrao de rotas usada pelo metodo Chat.
func (r *Router) WithDefaultRoutes(routes ...Route) *Router {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.defaultRoutes = slices.Clone(routes)
	return r
}

// Chat implementa Provider usando as rotas padrao configuradas no Router
// (ou os provedores na ordem de registro quando nenhuma rota padrao foi definida).
func (r *Router) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	r.mu.RLock()
	routes := slices.Clone(r.defaultRoutes)
	if len(routes) == 0 && len(r.order) > 0 {
		routes = make([]Route, len(r.order))
		for i, name := range r.order {
			routes[i] = Route{Provider: name, Model: req.Model}
		}
	}
	r.mu.RUnlock()

	return r.ChatWithFallback(ctx, req, routes)
}

// ChatWithFallback tenta executar a requisicao seguindo a lista de rotas em
// ordem. Em caso de sucesso, executa os hooks de uso registrados e retorna a
// resposta. Se o contexto for cancelado, interrompe imediatamente.
func (r *Router) ChatWithFallback(ctx context.Context, req ChatRequest, routes []Route) (ChatResponse, error) {
	if len(routes) == 0 {
		return ChatResponse{}, ErrNoRoutes
	}

	var errs []error
	for _, route := range routes {
		if err := ctx.Err(); err != nil {
			return ChatResponse{}, err
		}

		p, ok := r.Provider(route.Provider)
		if !ok {
			errs = append(errs, fmt.Errorf("%w: %s", ErrProviderNotFound, route.Provider))
			continue
		}

		attemptReq := req.Clone()
		if route.Model != "" {
			attemptReq.Model = route.Model
		}

		resp, err := p.Chat(ctx, attemptReq)
		if err == nil {
			if resp.Provider == "" {
				resp.Provider = p.Name()
			}
			if resp.Model == "" {
				resp.Model = attemptReq.Model
			}
			r.notifyUsage(ctx, resp)
			return resp, nil
		}

		if ctxErr := ctx.Err(); ctxErr != nil {
			return ChatResponse{}, ctxErr
		}
		errs = append(errs, err)
	}

	return ChatResponse{}, fmt.Errorf("%w: %w", ErrAllRoutesFailed, errors.Join(errs...))
}

func (r *Router) notifyUsage(ctx context.Context, resp ChatResponse) {
	r.mu.RLock()
	hooks := slices.Clone(r.usageHooks)
	r.mu.RUnlock()

	for _, hook := range hooks {
		hook(ctx, resp.Usage, resp.Clone())
	}
}

// mockStep representa uma resposta ou erro enfileirado no MockProvider.
type mockStep struct {
	resp ChatResponse
	err  error
}

// MockProvider e um provedor em memoria, seguro para concorrencia e 100% offline,
// destinado a testes unitarios de Chat, Stream, Embed, StructuredOutput e Router.
type MockProvider struct {
	mu         sync.Mutex
	name       string
	steps      []mockStep
	calls      []ChatRequest
	chatFunc   func(ctx context.Context, req ChatRequest) (ChatResponse, error)
	streamFunc func(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)
	embedFunc  func(ctx context.Context, req EmbedRequest) (EmbedResponse, error)
}

// NewMockProvider cria um MockProvider com o nome informado.
func NewMockProvider(name string) *MockProvider {
	if name == "" {
		name = "mock"
	}
	return &MockProvider{name: name}
}

// Name retorna o nome do provedor mock.
func (m *MockProvider) Name() string {
	return m.name
}

// WithResponses enfileira respostas FIFO que serao retornadas pelas proximas chamadas a Chat.
func (m *MockProvider) WithResponses(responses ...ChatResponse) *MockProvider {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, resp := range responses {
		m.steps = append(m.steps, mockStep{resp: resp.Clone()})
	}
	return m
}

// WithErrors enfileira erros FIFO que serao retornados pelas proximas chamadas a Chat.
func (m *MockProvider) WithErrors(errs ...error) *MockProvider {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, err := range errs {
		m.steps = append(m.steps, mockStep{err: err})
	}
	return m
}

// WithChatFunc define uma funcao customizada para responder chamadas a Chat.
func (m *MockProvider) WithChatFunc(fn func(ctx context.Context, req ChatRequest) (ChatResponse, error)) *MockProvider {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.chatFunc = fn
	return m
}

// WithStreamFunc define uma funcao customizada para responder chamadas a Stream.
func (m *MockProvider) WithStreamFunc(fn func(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)) *MockProvider {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.streamFunc = fn
	return m
}

// WithEmbedFunc define uma funcao customizada para responder chamadas a Embed.
func (m *MockProvider) WithEmbedFunc(fn func(ctx context.Context, req EmbedRequest) (EmbedResponse, error)) *MockProvider {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.embedFunc = fn
	return m
}

// Chat registra a requisicao e executa a funcao customizada ou consome o proximo
// item da fila FIFO configurada.
func (m *MockProvider) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	if err := ctx.Err(); err != nil {
		return ChatResponse{}, err
	}

	m.mu.Lock()
	m.calls = append(m.calls, req.Clone())
	fn := m.chatFunc
	var step *mockStep
	if fn == nil && len(m.steps) > 0 {
		s := m.steps[0]
		m.steps = m.steps[1:]
		step = &s
	}
	m.mu.Unlock()

	if fn != nil {
		return fn(ctx, req.Clone())
	}
	if step != nil {
		if step.err != nil {
			return ChatResponse{}, step.err
		}
		resp := step.resp.Clone()
		if resp.Provider == "" {
			resp.Provider = m.name
		}
		if resp.Model == "" {
			resp.Model = req.Model
		}
		return resp, nil
	}

	return ChatResponse{
		ID:           "mock-response",
		Model:        req.Model,
		Provider:     m.name,
		Message:      AssistantMessage(""),
		FinishReason: "stop",
	}, nil
}

// Stream implementa StreamProvider usando a funcao customizada ou emitindo a
// resposta de Chat como um unico fragmento seguido de encerramento.
func (m *MockProvider) Stream(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error) {
	m.mu.Lock()
	fn := m.streamFunc
	m.mu.Unlock()

	if fn != nil {
		return fn(ctx, req.Clone())
	}

	resp, err := m.Chat(ctx, req)
	if err != nil {
		return nil, err
	}

	ch := make(chan StreamChunk, 1)
	usage := resp.Usage
	ch <- StreamChunk{
		Delta:        resp.Message.Text(),
		ToolCalls:    resp.Message.Clone().ToolCalls,
		FinishReason: resp.FinishReason,
		Usage:        &usage,
	}
	close(ch)
	return ch, nil
}

// Embed implementa Embedder usando a funcao customizada ou retornando um vetor
// deterministico por entrada.
func (m *MockProvider) Embed(ctx context.Context, req EmbedRequest) (EmbedResponse, error) {
	if err := ctx.Err(); err != nil {
		return EmbedResponse{}, err
	}

	m.mu.Lock()
	fn := m.embedFunc
	m.mu.Unlock()

	if fn != nil {
		return fn(ctx, req.Clone())
	}

	embeddings := make([][]float32, len(req.Inputs))
	for i, text := range req.Inputs {
		embeddings[i] = []float32{float32(len(text)), float32(i + 1)}
	}
	return EmbedResponse{
		Model:      req.Model,
		Provider:   m.name,
		Embeddings: embeddings,
	}, nil
}

// Calls retorna uma copia defensiva de todas as requisicoes recebidas em Chat.
func (m *MockProvider) Calls() []ChatRequest {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]ChatRequest, len(m.calls))
	for i, c := range m.calls {
		out[i] = c.Clone()
	}
	return out
}

// CallCount retorna o numero total de chamadas registradas em Chat.
func (m *MockProvider) CallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.calls)
}

// Reset limpa o historico de chamadas e a fila de respostas/erros do MockProvider.
func (m *MockProvider) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = nil
	m.steps = nil
}
