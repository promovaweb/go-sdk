// Package opencode implementa um provedor de IA para o OpenCode (servidor HTTP
// nativo, endpoint compativel com OpenAI e execucao headless via CLI), aderente
// aos contratos ai.Provider e ai.StreamProvider usando apenas a stdlib do Go.
package opencode

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/ai"
)

const (
	// DefaultProviderName e o nome padrao reportado pelo provedor.
	DefaultProviderName = "opencode"

	// DefaultBaseURL e o endereco padrao do servidor local do OpenCode.
	DefaultBaseURL = "http://127.0.0.1:4096"

	// DefaultTimeout e o timeout padrao do cliente HTTP.
	DefaultTimeout = 60 * time.Second
)

// EndpointMode define qual protocolo HTTP o cliente utiliza para falar com o servidor.
type EndpointMode string

const (
	// ModeSession utiliza a API nativa de sessoes do OpenCode
	// (POST /session, POST /session/{id}/message e GET /event SSE).
	ModeSession EndpointMode = "session"

	// ModeOpenAI utiliza o endpoint compativel com OpenAI (/v1/chat/completions).
	ModeOpenAI EndpointMode = "openai"
)

// Verificacoes em tempo de compilacao dos contratos do pacote ai.
var (
	_ ai.Provider       = (*Client)(nil)
	_ ai.StreamProvider = (*Client)(nil)
)

// Client implementa ai.Provider e ai.StreamProvider sobre HTTP contra um
// servidor OpenCode local/remoto ou endpoint compativel com OpenAI.
type Client struct {
	name         string
	baseURL      string
	mode         EndpointMode
	defaultModel string
	sessionID    string
	directory    string
	agent        string

	bearerToken ai.Secret
	basicUser   string
	basicPass   ai.Secret

	httpClient *http.Client
}

// Option configura um Client HTTP do OpenCode.
type Option func(*Client)

// WithName define o nome reportado por Name().
func WithName(name string) Option {
	return func(c *Client) {
		if strings.TrimSpace(name) != "" {
			c.name = strings.TrimSpace(name)
		}
	}
}

// WithBaseURL define a URL base do servidor OpenCode (ex: http://127.0.0.1:4096).
func WithBaseURL(rawURL string) Option {
	return func(c *Client) {
		trimmed := strings.TrimRight(strings.TrimSpace(rawURL), "/")
		if trimmed != "" {
			c.baseURL = trimmed
		}
	}
}

// WithEndpointMode escolhe entre a API nativa de sessoes (ModeSession) e
// o endpoint compativel com OpenAI (ModeOpenAI).
func WithEndpointMode(mode EndpointMode) Option {
	return func(c *Client) {
		if mode == ModeSession || mode == ModeOpenAI {
			c.mode = mode
		}
	}
}

// WithOpenAICompatible ativa ou desativa o modo compativel com /v1/chat/completions.
func WithOpenAICompatible(enabled bool) Option {
	return func(c *Client) {
		if enabled {
			c.mode = ModeOpenAI
		} else {
			c.mode = ModeSession
		}
	}
}

// WithDefaultModel define o modelo padrao utilizado quando req.Model estiver vazio.
func WithDefaultModel(model string) Option {
	return func(c *Client) {
		c.defaultModel = strings.TrimSpace(model)
	}
}

// WithSessionID fixa um identificador de sessao existente no modo ModeSession,
// evitando a criacao de uma nova sessao via POST /session a cada chamada.
func WithSessionID(sessionID string) Option {
	return func(c *Client) {
		c.sessionID = strings.TrimSpace(sessionID)
	}
}

// WithDirectory envia o cabecalho x-opencode-directory nas requisicoes HTTP.
func WithDirectory(dir string) Option {
	return func(c *Client) {
		c.directory = strings.TrimSpace(dir)
	}
}

// WithAgent define o nome do agente do OpenCode enviado nas mensagens de sessao.
func WithAgent(agent string) Option {
	return func(c *Client) {
		c.agent = strings.TrimSpace(agent)
	}
}

// WithBearerToken configura autenticacao Bearer com protecao via ai.Secret.
func WithBearerToken(token string) Option {
	return func(c *Client) {
		c.bearerToken = ai.Secret(token)
	}
}

// WithBasicAuth configura autenticacao HTTP Basic com senha protegida via ai.Secret.
func WithBasicAuth(username, password string) Option {
	return func(c *Client) {
		c.basicUser = username
		c.basicPass = ai.Secret(password)
	}
}

// WithHTTPClient injeta um *http.Client customizado.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// New cria um novo Client HTTP para o OpenCode.
func New(opts ...Option) *Client {
	c := &Client{
		name:    DefaultProviderName,
		baseURL: DefaultBaseURL,
		mode:    ModeSession,
		httpClient: &http.Client{
			Timeout: DefaultTimeout,
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

// Name retorna o nome do provedor.
func (c *Client) Name() string {
	if c == nil || c.name == "" {
		return DefaultProviderName
	}
	return c.name
}

// Chat executa uma chamada sincrona de chat completion.
func (c *Client) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	if err := ctx.Err(); err != nil {
		return ai.ChatResponse{}, c.wrapError(c.resolveModel(req.Model), 0, "context_error", "request canceled", err)
	}
	if c.mode == ModeOpenAI {
		return c.chatOpenAI(ctx, req)
	}
	return c.chatSession(ctx, req)
}

// Stream executa uma chamada de chat em streaming incremental.
func (c *Client) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	if err := ctx.Err(); err != nil {
		return nil, c.wrapError(c.resolveModel(req.Model), 0, "context_error", "request canceled", err)
	}
	if c.mode == ModeOpenAI {
		return c.streamOpenAI(ctx, req)
	}
	return c.streamSession(ctx, req)
}

func (c *Client) resolveModel(reqModel string) string {
	if strings.TrimSpace(reqModel) != "" {
		return strings.TrimSpace(reqModel)
	}
	return c.defaultModel
}

func (c *Client) resolveSessionID(req ai.ChatRequest) string {
	if req.Metadata != nil {
		if id := strings.TrimSpace(req.Metadata["session_id"]); id != "" {
			return id
		}
	}
	return c.sessionID
}

func (c *Client) secrets() []ai.Secret {
	var out []ai.Secret
	if !c.bearerToken.IsEmpty() {
		out = append(out, c.bearerToken)
	}
	if !c.basicPass.IsEmpty() {
		out = append(out, c.basicPass)
		encoded := base64.StdEncoding.EncodeToString([]byte(c.basicUser + ":" + c.basicPass.Value()))
		out = append(out, ai.Secret(encoded))
	}
	return out
}

func (c *Client) wrapError(model string, status int, code, msg string, err error) *ai.ProviderError {
	pe := ai.NewProviderError(c.Name(), model, status, code, msg, err, c.secrets()...)
	if status == http.StatusTooManyRequests || status >= http.StatusInternalServerError {
		pe.WithRetryable(true)
	}
	return pe
}

func (c *Client) applyHeaders(req *http.Request, accept string) {
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if !c.bearerToken.IsEmpty() {
		req.Header.Set("Authorization", "Bearer "+c.bearerToken.Value())
	} else if c.basicUser != "" || !c.basicPass.IsEmpty() {
		req.SetBasicAuth(c.basicUser, c.basicPass.Value())
	}
	if c.directory != "" {
		req.Header.Set("x-opencode-directory", c.directory)
	}
}

func (c *Client) doJSON(ctx context.Context, method, path string, payload any, model string) ([]byte, error) {
	var bodyReader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, c.wrapError(model, 0, "marshal_error", "failed to encode request", err)
		}
		bodyReader = bytes.NewReader(raw)
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, c.wrapError(model, 0, "request_error", "failed to build http request", err)
	}
	if payload != nil {
		httpReq.Header.Set("Content-Type", "application/json")
	}
	c.applyHeaders(httpReq, "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, c.wrapError(model, 0, "http_error", "http request failed", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, c.wrapError(model, resp.StatusCode, "read_error", "failed to read response body", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, c.parseHTTPError(model, resp.StatusCode, body)
	}
	return body, nil
}

func (c *Client) parseHTTPError(model string, status int, body []byte) *ai.ProviderError {
	code := fmt.Sprintf("http_%d", status)
	msg := strings.TrimSpace(string(body))

	var apiErr struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
			Code    string `json:"code"`
		} `json:"error"`
		Message string `json:"message"`
		Name    string `json:"name"`
	}
	if err := json.Unmarshal(body, &apiErr); err == nil {
		switch {
		case apiErr.Error.Message != "":
			msg = apiErr.Error.Message
			if apiErr.Error.Code != "" {
				code = apiErr.Error.Code
			} else if apiErr.Error.Type != "" {
				code = apiErr.Error.Type
			}
		case apiErr.Message != "":
			msg = apiErr.Message
			if apiErr.Name != "" {
				code = apiErr.Name
			}
		}
	}
	if msg == "" {
		msg = http.StatusText(status)
	}
	return c.wrapError(model, status, code, msg, nil)
}

// --- Modo Nativo de Sessoes do OpenCode ---

type sessionCreateRequest struct {
	Title string `json:"title,omitempty"`
}

type sessionCreateResponse struct {
	ID string `json:"id"`
}

type sessionModelSpec struct {
	ProviderID string `json:"providerID,omitempty"`
	ModelID    string `json:"modelID"`
}

type sessionMessagePart struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	URL  string `json:"url,omitempty"`
	MIME string `json:"mime,omitempty"`
}

type sessionMessageRequest struct {
	Model  *sessionModelSpec    `json:"model,omitempty"`
	System string               `json:"system,omitempty"`
	Agent  string               `json:"agent,omitempty"`
	Parts  []sessionMessagePart `json:"parts"`
}

type sessionTokens struct {
	Input  int64 `json:"input"`
	Output int64 `json:"output"`
	Total  int64 `json:"total"`
}

type sessionMessageInfo struct {
	ID         string        `json:"id"`
	SessionID  string        `json:"sessionID"`
	ModelID    string        `json:"modelID"`
	ProviderID string        `json:"providerID"`
	Finish     string        `json:"finish"`
	Tokens     sessionTokens `json:"tokens"`
}

type sessionMessageResponse struct {
	Info  sessionMessageInfo   `json:"info"`
	Parts []sessionMessagePart `json:"parts"`
}

func splitModelSpec(model string) *sessionModelSpec {
	model = strings.TrimSpace(model)
	if model == "" {
		return nil
	}
	if prov, id, ok := strings.Cut(model, "/"); ok && prov != "" && id != "" {
		return &sessionModelSpec{ProviderID: prov, ModelID: id}
	}
	return &sessionModelSpec{ModelID: model}
}

func buildSessionMessageRequest(req ai.ChatRequest, model, agent string) sessionMessageRequest {
	var sysParts []string
	var parts []sessionMessagePart

	for _, m := range req.Messages {
		if m.Role == ai.RoleSystem {
			if txt := strings.TrimSpace(m.Text()); txt != "" {
				sysParts = append(sysParts, txt)
			}
			continue
		}

		if len(m.Parts) > 0 {
			for _, p := range m.Parts {
				switch p.Type {
				case ai.PartText:
					parts = append(parts, sessionMessagePart{Type: "text", Text: p.Text})
				case ai.PartImageURL:
					parts = append(parts, sessionMessagePart{Type: "file", URL: p.URL, MIME: "image/*"})
				case ai.PartAudio:
					encoded := base64.StdEncoding.EncodeToString(p.Data)
					mime := p.MIMEType
					if mime == "" {
						mime = "audio/mpeg"
					}
					parts = append(parts, sessionMessagePart{
						Type: "file",
						URL:  "data:" + mime + ";base64," + encoded,
						MIME: mime,
					})
				}
			}
			continue
		}

		if m.Content != "" {
			text := m.Content
			if m.Role == ai.RoleAssistant || m.Role == ai.RoleTool {
				text = fmt.Sprintf("[%s] %s", m.Role, m.Content)
			}
			parts = append(parts, sessionMessagePart{Type: "text", Text: text})
		}
	}

	if len(req.JSONSchema) > 0 {
		sysParts = append(sysParts, "Respond strictly with valid JSON matching this schema: "+string(req.JSONSchema))
	}

	return sessionMessageRequest{
		Model:  splitModelSpec(model),
		System: strings.Join(sysParts, "\n"),
		Agent:  agent,
		Parts:  parts,
	}
}

func (c *Client) ensureSession(ctx context.Context, req ai.ChatRequest, model string) (string, error) {
	if id := c.resolveSessionID(req); id != "" {
		return id, nil
	}
	title := ""
	if req.Metadata != nil {
		title = req.Metadata["session_title"]
	}
	body, err := c.doJSON(ctx, http.MethodPost, "/session", sessionCreateRequest{Title: title}, model)
	if err != nil {
		return "", err
	}
	var created sessionCreateResponse
	if err := json.Unmarshal(body, &created); err != nil {
		return "", c.wrapError(model, 0, "decode_error", "failed to decode session response", err)
	}
	if created.ID == "" {
		return "", c.wrapError(model, 0, "empty_session", "opencode returned empty session id", nil)
	}
	return created.ID, nil
}

func (c *Client) chatSession(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	model := c.resolveModel(req.Model)
	sessionID, err := c.ensureSession(ctx, req, model)
	if err != nil {
		return ai.ChatResponse{}, err
	}

	payload := buildSessionMessageRequest(req, model, c.agent)
	path := "/session/" + url.PathEscape(sessionID) + "/message"
	body, err := c.doJSON(ctx, http.MethodPost, path, payload, model)
	if err != nil {
		return ai.ChatResponse{}, err
	}

	var decoded sessionMessageResponse
	if err := json.Unmarshal(body, &decoded); err != nil {
		return ai.ChatResponse{}, c.wrapError(model, 0, "decode_error", "failed to decode message response", err)
	}

	var textBuilder strings.Builder
	for _, p := range decoded.Parts {
		if p.Type == "" || p.Type == "text" {
			textBuilder.WriteString(p.Text)
		}
	}

	respModel := model
	if decoded.Info.ModelID != "" {
		if decoded.Info.ProviderID != "" {
			respModel = decoded.Info.ProviderID + "/" + decoded.Info.ModelID
		} else {
			respModel = decoded.Info.ModelID
		}
	}

	total := decoded.Info.Tokens.Total
	if total == 0 {
		total = decoded.Info.Tokens.Input + decoded.Info.Tokens.Output
	}

	finish := decoded.Info.Finish
	if finish == "" {
		finish = "stop"
	}

	return ai.ChatResponse{
		ID:           decoded.Info.ID,
		Model:        respModel,
		Provider:     c.Name(),
		Message:      ai.AssistantMessage(textBuilder.String()),
		FinishReason: finish,
		Usage: ai.Usage{
			InputTokens:  decoded.Info.Tokens.Input,
			OutputTokens: decoded.Info.Tokens.Output,
			TotalTokens:  total,
		},
	}, nil
}

type sseEventEnvelope struct {
	Type       string          `json:"type"`
	Properties json.RawMessage `json:"properties"`
	Delta      string          `json:"delta"`
}

func (c *Client) streamSession(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	model := c.resolveModel(req.Model)
	sessionID, err := c.ensureSession(ctx, req, model)
	if err != nil {
		return nil, err
	}

	streamCtx, cancel := context.WithCancel(ctx)
	eventReq, err := http.NewRequestWithContext(streamCtx, http.MethodGet, c.baseURL+"/event", nil)
	if err != nil {
		cancel()
		return nil, c.wrapError(model, 0, "request_error", "failed to build event stream request", err)
	}
	c.applyHeaders(eventReq, "text/event-stream")

	eventClient := *c.httpClient
	eventClient.Timeout = 0

	eventResp, err := eventClient.Do(eventReq)
	if err != nil {
		cancel()
		return nil, c.wrapError(model, 0, "http_error", "failed to connect to event stream", err)
	}
	if eventResp.StatusCode < 200 || eventResp.StatusCode >= 300 {
		body, _ := io.ReadAll(eventResp.Body)
		eventResp.Body.Close()
		cancel()
		return nil, c.parseHTTPError(model, eventResp.StatusCode, body)
	}

	out := make(chan ai.StreamChunk, 16)
	payload := buildSessionMessageRequest(req, model, c.agent)
	msgPath := "/session/" + url.PathEscape(sessionID) + "/message"

	msgErrCh := make(chan error, 1)
	go func() {
		_, postErr := c.doJSON(streamCtx, http.MethodPost, msgPath, payload, model)
		msgErrCh <- postErr
	}()

	go func() {
		defer close(out)
		defer cancel()
		defer eventResp.Body.Close()

		scanner := bufio.NewScanner(eventResp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

		var lastUsage *ai.Usage
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, ":") {
				continue
			}
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "" {
				continue
			}
			if data == "[DONE]" {
				sendChunk(streamCtx, out, ai.StreamChunk{FinishReason: "stop", Usage: lastUsage})
				return
			}

			var env sseEventEnvelope
			if err := json.Unmarshal([]byte(data), &env); err != nil {
				continue
			}

			switch env.Type {
			case "message.part.updated":
				var props struct {
					Delta string `json:"delta"`
					Part  struct {
						SessionID string `json:"sessionID"`
						Type      string `json:"type"`
						Text      string `json:"text"`
					} `json:"part"`
				}
				if err := json.Unmarshal(env.Properties, &props); err != nil {
					continue
				}
				if props.Part.SessionID != "" && props.Part.SessionID != sessionID {
					continue
				}
				delta := props.Delta
				if delta == "" && props.Part.Type == "text" {
					delta = props.Part.Text
				}
				if delta != "" {
					if !sendChunk(streamCtx, out, ai.StreamChunk{Delta: delta}) {
						return
					}
				}

			case "message.updated":
				var props struct {
					Info sessionMessageInfo `json:"info"`
				}
				if err := json.Unmarshal(env.Properties, &props); err != nil {
					continue
				}
				if props.Info.SessionID != "" && props.Info.SessionID != sessionID {
					continue
				}
				if props.Info.Tokens.Input > 0 || props.Info.Tokens.Output > 0 || props.Info.Tokens.Total > 0 {
					total := props.Info.Tokens.Total
					if total == 0 {
						total = props.Info.Tokens.Input + props.Info.Tokens.Output
					}
					u := ai.Usage{
						InputTokens:  props.Info.Tokens.Input,
						OutputTokens: props.Info.Tokens.Output,
						TotalTokens:  total,
					}
					lastUsage = &u
				}

			case "session.idle":
				var props struct {
					SessionID string `json:"sessionID"`
				}
				_ = json.Unmarshal(env.Properties, &props)
				if props.SessionID != "" && props.SessionID != sessionID {
					continue
				}
				sendChunk(streamCtx, out, ai.StreamChunk{FinishReason: "stop", Usage: lastUsage})
				return

			case "session.error":
				var props struct {
					SessionID string `json:"sessionID"`
					Error     struct {
						Name    string `json:"name"`
						Message string `json:"message"`
					} `json:"error"`
				}
				_ = json.Unmarshal(env.Properties, &props)
				if props.SessionID != "" && props.SessionID != sessionID {
					continue
				}
				msg := props.Error.Message
				if msg == "" {
					msg = "opencode session error"
				}
				sendChunk(streamCtx, out, ai.StreamChunk{
					Err: c.wrapError(model, 0, props.Error.Name, msg, nil),
				})
				return

			default:
				if env.Delta != "" {
					if !sendChunk(streamCtx, out, ai.StreamChunk{Delta: env.Delta}) {
						return
					}
				}
			}
		}

		if err := scanner.Err(); err != nil && !errors.Is(err, context.Canceled) {
			sendChunk(streamCtx, out, ai.StreamChunk{
				Err: c.wrapError(model, 0, "stream_error", "error reading event stream", err),
			})
			return
		}

		select {
		case postErr := <-msgErrCh:
			if postErr != nil && !errors.Is(postErr, context.Canceled) {
				sendChunk(streamCtx, out, ai.StreamChunk{Err: postErr})
			}
		default:
		}
	}()

	return out, nil
}

// --- Modo Compativel com OpenAI (/v1/chat/completions) ---

type openAIChatRequest struct {
	Model          string            `json:"model,omitempty"`
	Messages       []openAIMessage   `json:"messages"`
	Tools          []openAITool      `json:"tools,omitempty"`
	Temperature    *float64          `json:"temperature,omitempty"`
	MaxTokens      int               `json:"max_tokens,omitempty"`
	Stream         bool              `json:"stream,omitempty"`
	ResponseFormat *openAIRespFormat `json:"response_format,omitempty"`
}

type openAIRespFormat struct {
	Type       string          `json:"type"`
	JSONSchema json.RawMessage `json:"json_schema,omitempty"`
}

type openAITool struct {
	Type     string             `json:"type"`
	Function openAIToolFunction `json:"function"`
}

type openAIToolFunction struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

type openAIToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type openAIMessage struct {
	Role       string           `json:"role"`
	Content    any              `json:"content,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
	ToolCalls  []openAIToolCall `json:"tool_calls,omitempty"`
}

type openAIChatResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Role      string           `json:"role"`
			Content   string           `json:"content"`
			ToolCalls []openAIToolCall `json:"tool_calls"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int64 `json:"prompt_tokens"`
		CompletionTokens int64 `json:"completion_tokens"`
		TotalTokens      int64 `json:"total_tokens"`
	} `json:"usage"`
}

type openAIStreamResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Delta        struct {
			Content   string           `json:"content"`
			ToolCalls []openAIToolCall `json:"tool_calls"`
		} `json:"delta"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int64 `json:"prompt_tokens"`
		CompletionTokens int64 `json:"completion_tokens"`
		TotalTokens      int64 `json:"total_tokens"`
	} `json:"usage"`
}

func buildOpenAIRequest(req ai.ChatRequest, model string, stream bool) openAIChatRequest {
	msgs := make([]openAIMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		om := openAIMessage{
			Role:       string(m.Role),
			ToolCallID: m.ToolCallID,
		}
		if len(m.Parts) > 0 {
			parts := make([]map[string]any, 0, len(m.Parts))
			for _, p := range m.Parts {
				switch p.Type {
				case ai.PartText:
					parts = append(parts, map[string]any{"type": "text", "text": p.Text})
				case ai.PartImageURL:
					parts = append(parts, map[string]any{
						"type":      "image_url",
						"image_url": map[string]string{"url": p.URL},
					})
				}
			}
			om.Content = parts
		} else {
			om.Content = m.Content
		}
		if len(m.ToolCalls) > 0 {
			for _, tc := range m.ToolCalls {
				otc := openAIToolCall{ID: tc.ID, Type: "function"}
				otc.Function.Name = tc.Name
				otc.Function.Arguments = string(tc.Arguments)
				om.ToolCalls = append(om.ToolCalls, otc)
			}
		}
		msgs = append(msgs, om)
	}

	var tools []openAITool
	for _, t := range req.Tools {
		tools = append(tools, openAITool{
			Type: "function",
			Function: openAIToolFunction{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.Parameters,
			},
		})
	}

	out := openAIChatRequest{
		Model:       model,
		Messages:    msgs,
		Tools:       tools,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Stream:      stream,
	}
	if len(req.JSONSchema) > 0 {
		out.ResponseFormat = &openAIRespFormat{
			Type:       "json_schema",
			JSONSchema: req.JSONSchema,
		}
	}
	return out
}

func (c *Client) chatOpenAI(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	model := c.resolveModel(req.Model)
	payload := buildOpenAIRequest(req, model, false)

	body, err := c.doJSON(ctx, http.MethodPost, "/v1/chat/completions", payload, model)
	if err != nil {
		return ai.ChatResponse{}, err
	}

	var decoded openAIChatResponse
	if err := json.Unmarshal(body, &decoded); err != nil {
		return ai.ChatResponse{}, c.wrapError(model, 0, "decode_error", "failed to decode openai response", err)
	}

	msg := ai.AssistantMessage("")
	finish := "stop"
	if len(decoded.Choices) > 0 {
		choice := decoded.Choices[0]
		msg.Content = choice.Message.Content
		if choice.FinishReason != "" {
			finish = choice.FinishReason
		}
		for _, tc := range choice.Message.ToolCalls {
			msg.ToolCalls = append(msg.ToolCalls, ai.ToolCall{
				ID:        tc.ID,
				Name:      tc.Function.Name,
				Arguments: json.RawMessage(tc.Function.Arguments),
			})
		}
	}

	respModel := decoded.Model
	if respModel == "" {
		respModel = model
	}

	total := decoded.Usage.TotalTokens
	if total == 0 {
		total = decoded.Usage.PromptTokens + decoded.Usage.CompletionTokens
	}

	return ai.ChatResponse{
		ID:           decoded.ID,
		Model:        respModel,
		Provider:     c.Name(),
		Message:      msg,
		FinishReason: finish,
		Usage: ai.Usage{
			InputTokens:  decoded.Usage.PromptTokens,
			OutputTokens: decoded.Usage.CompletionTokens,
			TotalTokens:  total,
		},
	}, nil
}

func (c *Client) streamOpenAI(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	model := c.resolveModel(req.Model)
	payload := buildOpenAIRequest(req, model, true)

	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, c.wrapError(model, 0, "marshal_error", "failed to encode stream request", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return nil, c.wrapError(model, 0, "request_error", "failed to build stream request", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	c.applyHeaders(httpReq, "text/event-stream")

	streamClient := *c.httpClient
	streamClient.Timeout = 0

	resp, err := streamClient.Do(httpReq)
	if err != nil {
		return nil, c.wrapError(model, 0, "http_error", "stream request failed", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, c.parseHTTPError(model, resp.StatusCode, body)
	}

	out := make(chan ai.StreamChunk, 16)
	go func() {
		defer close(out)
		defer resp.Body.Close()

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || !strings.HasPrefix(line, "data:") {
				continue
			}
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "[DONE]" {
				return
			}

			var ev openAIStreamResponse
			if err := json.Unmarshal([]byte(data), &ev); err != nil {
				continue
			}

			var chunk ai.StreamChunk
			if len(ev.Choices) > 0 {
				chunk.Delta = ev.Choices[0].Delta.Content
				chunk.FinishReason = ev.Choices[0].FinishReason
				for _, tc := range ev.Choices[0].Delta.ToolCalls {
					chunk.ToolCalls = append(chunk.ToolCalls, ai.ToolCall{
						ID:        tc.ID,
						Name:      tc.Function.Name,
						Arguments: json.RawMessage(tc.Function.Arguments),
					})
				}
			}
			if ev.Usage != nil {
				total := ev.Usage.TotalTokens
				if total == 0 {
					total = ev.Usage.PromptTokens + ev.Usage.CompletionTokens
				}
				chunk.Usage = &ai.Usage{
					InputTokens:  ev.Usage.PromptTokens,
					OutputTokens: ev.Usage.CompletionTokens,
					TotalTokens:  total,
				}
			}

			if chunk.Delta != "" || len(chunk.ToolCalls) > 0 || chunk.FinishReason != "" || chunk.Usage != nil {
				if !sendChunk(ctx, out, chunk) {
					return
				}
			}
		}

		if err := scanner.Err(); err != nil && !errors.Is(err, context.Canceled) {
			sendChunk(ctx, out, ai.StreamChunk{
				Err: c.wrapError(model, 0, "stream_error", "error reading openai stream", err),
			})
		}
	}()

	return out, nil
}

func sendChunk(ctx context.Context, ch chan<- ai.StreamChunk, chunk ai.StreamChunk) bool {
	select {
	case <-ctx.Done():
		return false
	case ch <- chunk:
		return true
	}
}
