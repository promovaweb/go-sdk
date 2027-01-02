// Package anthropic implementa o provedor direto da Anthropic Messages API
// (/v1/messages) para a camada de IA do go-sdk, suportando Chat, streaming SSE,
// tool calling, prompt caching e extended thinking usando exclusivamente a
// biblioteca padrao do Go.
package anthropic

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/ai"
)

const (
	// ProviderName identifica este provedor no ai.Router e nas respostas.
	ProviderName = "anthropic"

	// DefaultBaseURL e o endpoint base padrao da API Anthropic.
	DefaultBaseURL = "https://api.anthropic.com"

	// DefaultVersion e a versao padrao enviada no header anthropic-version.
	DefaultVersion = "2023-06-01"

	// DefaultMaxTokens e o limite padrao de tokens de saida exigido pela Messages API.
	DefaultMaxTokens = 4096

	// DefaultMaxRetries e o numero padrao de retentativas para erros transitorios (429/5xx).
	DefaultMaxRetries = 2

	defaultBaseDelay  = 500 * time.Millisecond
	maxErrorBodyBytes = 64 * 1024
	maxSSELineBytes   = 1024 * 1024
)

// Erros sentinela de configuracao e validacao do provedor Anthropic.
var (
	ErrMissingAPIKey = errors.New("anthropic: api key is required")
	ErrMissingModel  = errors.New("anthropic: model is required")
)

// Config define os parametros de configuracao do Provider Anthropic.
type Config struct {
	APIKey       string
	BaseURL      string
	Version      string
	DefaultModel string
	MaxRetries   int
}

// Option customiza a construcao de um Provider.
type Option func(*Provider)

// WithHTTPClient define um *http.Client customizado para as requisicoes HTTP.
func WithHTTPClient(hc *http.Client) Option {
	return func(p *Provider) {
		if hc != nil {
			p.httpClient = hc
		}
	}
}

// WithPromptCaching ativa ou desativa o envio de cache_control ephemeral
// no system prompt e na ultima mensagem do usuario.
func WithPromptCaching(enabled bool) Option {
	return func(p *Provider) {
		p.promptCaching = enabled
	}
}

// WithThinkingBudget ativa o modo extended thinking com o orcamento de tokens informado.
// Valores <= 0 desativam o extended thinking.
func WithThinkingBudget(budgetTokens int) Option {
	return func(p *Provider) {
		p.thinkingBudget = budgetTokens
	}
}

// WithMaxRetries define o numero maximo de retentativas em HTTP 429/5xx.
func WithMaxRetries(n int) Option {
	return func(p *Provider) {
		if n >= 0 {
			p.maxRetries = n
		}
	}
}

// WithBaseDelay define o atraso base para backoff exponencial entre retentativas.
func WithBaseDelay(d time.Duration) Option {
	return func(p *Provider) {
		if d > 0 {
			p.baseDelay = d
		}
	}
}

// WithVersion sobrescreve o header anthropic-version.
func WithVersion(version string) Option {
	return func(p *Provider) {
		if v := strings.TrimSpace(version); v != "" {
			p.version = v
		}
	}
}

// Provider implementa ai.Provider e ai.StreamProvider sobre a Anthropic Messages API.
type Provider struct {
	apiKey         ai.Secret
	baseURL        string
	version        string
	defaultModel   string
	promptCaching  bool
	thinkingBudget int
	maxRetries     int
	baseDelay      time.Duration
	httpClient     *http.Client
}

var (
	_ ai.Provider       = (*Provider)(nil)
	_ ai.StreamProvider = (*Provider)(nil)
)

// New cria um novo Provider Anthropic validando a configuracao obrigatoria.
func New(cfg Config, opts ...Option) (*Provider, error) {
	key := strings.TrimSpace(cfg.APIKey)
	if key == "" {
		return nil, ErrMissingAPIKey
	}

	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	version := strings.TrimSpace(cfg.Version)
	if version == "" {
		version = DefaultVersion
	}

	maxRetries := cfg.MaxRetries
	if maxRetries == 0 {
		maxRetries = DefaultMaxRetries
	} else if maxRetries < 0 {
		maxRetries = 0
	}

	p := &Provider{
		apiKey:       ai.Secret(key),
		baseURL:      baseURL,
		version:      version,
		defaultModel: strings.TrimSpace(cfg.DefaultModel),
		maxRetries:   maxRetries,
		baseDelay:    defaultBaseDelay,
		httpClient:   &http.Client{},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(p)
		}
	}
	return p, nil
}

// Name retorna o identificador do provedor ("anthropic").
func (p *Provider) Name() string {
	return ProviderName
}

// Chat executa uma chamada sincrona em POST /v1/messages.
func (p *Provider) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	payload, model, err := p.buildRequest(req, false)
	if err != nil {
		return ai.ChatResponse{}, err
	}

	httpResp, err := p.doJSONWithRetry(ctx, model, "/v1/messages", payload)
	if err != nil {
		return ai.ChatResponse{}, err
	}
	defer httpResp.Body.Close()

	var raw messagesResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&raw); err != nil {
		return ai.ChatResponse{}, p.wrapError(model, httpResp.StatusCode, "decode_error", "decode messages response", err, false)
	}

	return raw.toAI(), nil
}

// Stream executa uma chamada em streaming SSE em POST /v1/messages.
func (p *Provider) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	payload, model, err := p.buildRequest(req, true)
	if err != nil {
		return nil, err
	}

	httpResp, err := p.doJSONWithRetry(ctx, model, "/v1/messages", payload)
	if err != nil {
		return nil, err
	}

	ch := make(chan ai.StreamChunk)
	go p.readSSEStream(ctx, model, httpResp.Body, ch)
	return ch, nil
}

func (p *Provider) readSSEStream(ctx context.Context, model string, body io.ReadCloser, ch chan<- ai.StreamChunk) {
	defer close(ch)
	defer body.Close()

	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), maxSSELineBytes)

	type activeTool struct {
		id   string
		name string
		args strings.Builder
	}
	toolsByIndex := make(map[int]*activeTool)
	var usage ai.Usage
	var hasUsage bool

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") || strings.HasPrefix(line, "event:") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}

		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" {
			continue
		}

		var ev sseEvent
		if err := json.Unmarshal([]byte(data), &ev); err != nil {
			sendChunk(ctx, ch, ai.StreamChunk{
				Err: p.wrapError(model, 0, "stream_decode_error", "decode sse event", err, false),
			})
			return
		}

		switch ev.Type {
		case "error":
			msg := "stream error"
			code := "stream_error"
			if ev.Error != nil {
				msg = ev.Error.Message
				code = ev.Error.Type
			}
			sendChunk(ctx, ch, ai.StreamChunk{
				Err: p.wrapError(model, 0, code, msg, nil, false),
			})
			return

		case "message_start":
			if ev.Message != nil {
				usage = ev.Message.Usage.toAI()
				hasUsage = true
			}

		case "content_block_start":
			if ev.ContentBlock != nil && ev.ContentBlock.Type == "tool_use" {
				toolsByIndex[ev.Index] = &activeTool{
					id:   ev.ContentBlock.ID,
					name: ev.ContentBlock.Name,
				}
			}

		case "content_block_delta":
			if ev.Delta == nil {
				continue
			}
			switch ev.Delta.Type {
			case "text_delta":
				if ev.Delta.Text != "" {
					if !sendChunk(ctx, ch, ai.StreamChunk{Delta: ev.Delta.Text}) {
						return
					}
				}
			case "input_json_delta":
				if t, ok := toolsByIndex[ev.Index]; ok {
					t.args.WriteString(ev.Delta.PartialJSON)
				}
			}

		case "content_block_stop":
			if t, ok := toolsByIndex[ev.Index]; ok {
				delete(toolsByIndex, ev.Index)
				var rawArgs json.RawMessage
				if s := strings.TrimSpace(t.args.String()); s != "" {
					rawArgs = json.RawMessage(s)
				}
				if !sendChunk(ctx, ch, ai.StreamChunk{
					ToolCalls: []ai.ToolCall{{
						ID:        t.id,
						Name:      t.name,
						Arguments: rawArgs,
					}},
				}) {
					return
				}
			}

		case "message_delta":
			chunk := ai.StreamChunk{}
			if ev.Delta != nil && ev.Delta.StopReason != "" {
				chunk.FinishReason = ev.Delta.StopReason
			}
			if ev.Usage != nil {
				usage.OutputTokens += ev.Usage.OutputTokens
				usage.TotalTokens = usage.InputTokens + usage.OutputTokens
				hasUsage = true
			}
			if hasUsage {
				u := usage
				chunk.Usage = &u
			}
			if chunk.FinishReason != "" || chunk.Usage != nil {
				if !sendChunk(ctx, ch, chunk) {
					return
				}
			}

		case "message_stop":
			return
		}
	}

	if err := scanner.Err(); err != nil && ctx.Err() == nil {
		sendChunk(ctx, ch, ai.StreamChunk{
			Err: p.wrapError(model, 0, "stream_read_error", "read sse stream", err, false),
		})
	}
}

func sendChunk(ctx context.Context, ch chan<- ai.StreamChunk, chunk ai.StreamChunk) bool {
	select {
	case <-ctx.Done():
		return false
	case ch <- chunk:
		return true
	}
}

func (p *Provider) resolveModel(model string) string {
	if m := strings.TrimSpace(model); m != "" {
		return m
	}
	return p.defaultModel
}

func (p *Provider) buildRequest(req ai.ChatRequest, stream bool) (messagesRequest, string, error) {
	model := p.resolveModel(req.Model)
	if model == "" {
		return messagesRequest{}, "", ErrMissingModel
	}

	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = DefaultMaxTokens
	}
	if p.thinkingBudget > 0 && maxTokens <= p.thinkingBudget {
		maxTokens = p.thinkingBudget + 1024
	}

	var systemBlocks []contentBlock
	msgs := make([]anthropicMessage, 0, len(req.Messages))

	for _, m := range req.Messages {
		switch m.Role {
		case ai.RoleSystem:
			text := m.Text()
			if text != "" {
				block := contentBlock{Type: "text", Text: text}
				if p.promptCaching {
					block.CacheControl = &cacheControl{Type: "ephemeral"}
				}
				systemBlocks = append(systemBlocks, block)
			}
		case ai.RoleTool:
			msgs = append(msgs, anthropicMessage{
				Role: "user",
				Content: []contentBlock{{
					Type:      "tool_result",
					ToolUseID: m.ToolCallID,
					Content:   m.Text(),
				}},
			})
		case ai.RoleAssistant:
			blocks := make([]contentBlock, 0, 1+len(m.ToolCalls))
			if text := m.Text(); text != "" {
				blocks = append(blocks, contentBlock{Type: "text", Text: text})
			}
			for _, tc := range m.ToolCalls {
				input := tc.Arguments
				if len(bytes.TrimSpace(input)) == 0 {
					input = json.RawMessage(`{}`)
				}
				blocks = append(blocks, contentBlock{
					Type:  "tool_use",
					ID:    tc.ID,
					Name:  tc.Name,
					Input: input,
				})
			}
			if len(blocks) > 0 {
				msgs = append(msgs, anthropicMessage{Role: "assistant", Content: blocks})
			}
		default:
			blocks := toAnthropicUserBlocks(m)
			if len(blocks) > 0 {
				msgs = append(msgs, anthropicMessage{Role: "user", Content: blocks})
			}
		}
	}

	if p.promptCaching && len(msgs) > 0 {
		for i := len(msgs) - 1; i >= 0; i-- {
			if msgs[i].Role == "user" && len(msgs[i].Content) > 0 {
				last := len(msgs[i].Content) - 1
				msgs[i].Content[last].CacheControl = &cacheControl{Type: "ephemeral"}
				break
			}
		}
	}

	var tools []anthropicTool
	if len(req.Tools) > 0 {
		tools = make([]anthropicTool, 0, len(req.Tools))
		for _, t := range req.Tools {
			schema := t.Parameters
			if len(bytes.TrimSpace(schema)) == 0 {
				schema = json.RawMessage(`{"type":"object","properties":{}}`)
			}
			tools = append(tools, anthropicTool{
				Name:        t.Name,
				Description: t.Description,
				InputSchema: schema,
			})
		}
	}

	var thinking *thinkingConfig
	if p.thinkingBudget > 0 {
		thinking = &thinkingConfig{
			Type:         "enabled",
			BudgetTokens: p.thinkingBudget,
		}
	}

	out := messagesRequest{
		Model:       model,
		MaxTokens:   maxTokens,
		System:      systemBlocks,
		Messages:    msgs,
		Tools:       tools,
		Temperature: req.Temperature,
		Thinking:    thinking,
		Stream:      stream,
	}
	return out, model, nil
}

func toAnthropicUserBlocks(m ai.Message) []contentBlock {
	if len(m.Parts) == 0 {
		if m.Content == "" {
			return nil
		}
		return []contentBlock{{Type: "text", Text: m.Content}}
	}
	blocks := make([]contentBlock, 0, len(m.Parts))
	for _, part := range m.Parts {
		switch part.Type {
		case ai.PartText:
			blocks = append(blocks, contentBlock{Type: "text", Text: part.Text})
		case ai.PartImageURL:
			blocks = append(blocks, contentBlock{
				Type: "image",
				Source: &mediaSource{
					Type: "url",
					URL:  part.URL,
				},
			})
		}
	}
	return blocks
}

func (p *Provider) doJSONWithRetry(ctx context.Context, model, path string, payload any) (*http.Response, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, p.wrapError(model, 0, "marshal_error", "marshal request", err, false)
	}

	for attempt := 0; attempt <= p.maxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+path, bytes.NewReader(body))
		if err != nil {
			return nil, p.wrapError(model, 0, "request_error", "create request", err, false)
		}
		httpReq.Header.Set("x-api-key", p.apiKey.Value())
		httpReq.Header.Set("anthropic-version", p.version)
		httpReq.Header.Set("content-type", "application/json")

		httpResp, err := p.httpClient.Do(httpReq)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			provErr := p.wrapError(model, 0, "transport_error", "request failed", err, true)
			if attempt < p.maxRetries {
				if sleepErr := sleepWithContext(ctx, p.backoffDelay(attempt, "")); sleepErr != nil {
					return nil, sleepErr
				}
				continue
			}
			return nil, provErr
		}

		if httpResp.StatusCode >= 200 && httpResp.StatusCode < 300 {
			return httpResp, nil
		}

		retryAfter := httpResp.Header.Get("Retry-After")
		provErr := p.parseAPIError(model, httpResp)
		httpResp.Body.Close()

		if provErr.Retryable && attempt < p.maxRetries {
			delay := p.backoffDelay(attempt, retryAfter)
			if sleepErr := sleepWithContext(ctx, delay); sleepErr != nil {
				return nil, sleepErr
			}
			continue
		}
		return nil, provErr
	}

	return nil, p.wrapError(model, 0, "retry_exhausted", "max retries exceeded", nil, false)
}

func (p *Provider) backoffDelay(attempt int, retryAfter string) time.Duration {
	if d, ok := parseRetryAfter(retryAfter); ok {
		return d
	}
	return p.baseDelay << attempt
}

func parseRetryAfter(header string) (time.Duration, bool) {
	v := strings.TrimSpace(header)
	if v == "" {
		return 0, false
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs < 0 {
			return 0, true
		}
		return time.Duration(secs) * time.Second, true
	}
	if t, err := http.ParseTime(v); err == nil {
		d := time.Until(t)
		if d < 0 {
			return 0, true
		}
		return d, true
	}
	return 0, false
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func isRetryableStatus(status int) bool {
	return status == http.StatusTooManyRequests ||
		status == http.StatusInternalServerError ||
		status == http.StatusBadGateway ||
		status == http.StatusServiceUnavailable ||
		status == http.StatusGatewayTimeout ||
		status == 529
}

func (p *Provider) wrapError(model string, status int, code, message string, err error, retryable bool) *ai.ProviderError {
	return ai.NewProviderError(ProviderName, model, status, code, message, err, p.apiKey).
		WithRetryable(retryable)
}

func (p *Provider) parseAPIError(model string, resp *http.Response) *ai.ProviderError {
	rawBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	retryable := isRetryableStatus(resp.StatusCode)

	var envelope anthropicErrorEnvelope
	if len(rawBody) > 0 && json.Unmarshal(rawBody, &envelope) == nil && envelope.Error != nil {
		return p.wrapError(model, resp.StatusCode, envelope.Error.Type, envelope.Error.Message, nil, retryable)
	}

	trimmed := strings.TrimSpace(string(rawBody))
	if trimmed == "" {
		trimmed = http.StatusText(resp.StatusCode)
	}
	return p.wrapError(model, resp.StatusCode, fmt.Sprintf("http_%d", resp.StatusCode), trimmed, nil, retryable)
}

// --- Estruturas de serializacao da Anthropic Messages API ---

type messagesRequest struct {
	Model       string             `json:"model"`
	MaxTokens   int                `json:"max_tokens"`
	System      []contentBlock     `json:"system,omitempty"`
	Messages    []anthropicMessage `json:"messages"`
	Tools       []anthropicTool    `json:"tools,omitempty"`
	Temperature *float64           `json:"temperature,omitempty"`
	Thinking    *thinkingConfig    `json:"thinking,omitempty"`
	Stream      bool               `json:"stream,omitempty"`
}

type thinkingConfig struct {
	Type         string `json:"type"`
	BudgetTokens int    `json:"budget_tokens"`
}

type cacheControl struct {
	Type string `json:"type"`
}

type anthropicMessage struct {
	Role    string         `json:"role"`
	Content []contentBlock `json:"content"`
}

type contentBlock struct {
	Type         string          `json:"type"`
	Text         string          `json:"text,omitempty"`
	Thinking     string          `json:"thinking,omitempty"`
	ID           string          `json:"id,omitempty"`
	Name         string          `json:"name,omitempty"`
	Input        json.RawMessage `json:"input,omitempty"`
	ToolUseID    string          `json:"tool_use_id,omitempty"`
	Content      string          `json:"content,omitempty"`
	Source       *mediaSource    `json:"source,omitempty"`
	CacheControl *cacheControl   `json:"cache_control,omitempty"`
}

type mediaSource struct {
	Type      string `json:"type"`
	URL       string `json:"url,omitempty"`
	MediaType string `json:"media_type,omitempty"`
	Data      string `json:"data,omitempty"`
}

type anthropicTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema"`
}

type messagesResponse struct {
	ID         string         `json:"id"`
	Model      string         `json:"model"`
	Role       string         `json:"role"`
	Content    []contentBlock `json:"content"`
	StopReason string         `json:"stop_reason"`
	Usage      anthropicUsage `json:"usage"`
}

func (r messagesResponse) toAI() ai.ChatResponse {
	var textParts []string
	var toolCalls []ai.ToolCall

	for _, b := range r.Content {
		switch b.Type {
		case "text":
			if b.Text != "" {
				textParts = append(textParts, b.Text)
			}
		case "tool_use":
			toolCalls = append(toolCalls, ai.ToolCall{
				ID:        b.ID,
				Name:      b.Name,
				Arguments: bytes.Clone(b.Input),
			})
		}
	}

	return ai.ChatResponse{
		ID:       r.ID,
		Model:    r.Model,
		Provider: ProviderName,
		Message: ai.Message{
			Role:      ai.RoleAssistant,
			Content:   strings.Join(textParts, ""),
			ToolCalls: toolCalls,
		},
		FinishReason: r.StopReason,
		Usage:        r.Usage.toAI(),
	}
}

type anthropicUsage struct {
	InputTokens              int64 `json:"input_tokens"`
	OutputTokens             int64 `json:"output_tokens"`
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
}

func (u anthropicUsage) toAI() ai.Usage {
	input := u.InputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens
	return ai.Usage{
		InputTokens:  input,
		OutputTokens: u.OutputTokens,
		TotalTokens:  input + u.OutputTokens,
	}
}

type sseEvent struct {
	Type         string              `json:"type"`
	Index        int                 `json:"index"`
	Message      *messagesResponse   `json:"message,omitempty"`
	ContentBlock *contentBlock       `json:"content_block,omitempty"`
	Delta        *sseDelta           `json:"delta,omitempty"`
	Usage        *anthropicUsage     `json:"usage,omitempty"`
	Error        *anthropicErrorBody `json:"error,omitempty"`
}

type sseDelta struct {
	Type        string `json:"type,omitempty"`
	Text        string `json:"text,omitempty"`
	PartialJSON string `json:"partial_json,omitempty"`
	StopReason  string `json:"stop_reason,omitempty"`
}

type anthropicErrorEnvelope struct {
	Type  string              `json:"type"`
	Error *anthropicErrorBody `json:"error"`
}

type anthropicErrorBody struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}
