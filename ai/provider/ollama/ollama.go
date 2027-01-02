// Package ollama implementa o provedor direto para instancias Ollama
// (/api/chat e /api/embed) na camada de IA do go-sdk, suportando Chat,
// streaming NDJSON, tool calling, JSONSchema e embeddings usando
// exclusivamente a biblioteca padrao do Go.
package ollama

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
	ProviderName = "ollama"

	// DefaultBaseURL e o endpoint local padrao do servidor Ollama.
	DefaultBaseURL = "http://localhost:11434"

	// DefaultMaxRetries e o numero padrao de retentativas para erros transitorios (429/5xx).
	DefaultMaxRetries = 2

	defaultBaseDelay  = 500 * time.Millisecond
	maxErrorBodyBytes = 64 * 1024
	maxNDJSONBytes    = 1024 * 1024
)

// Erros sentinela de configuracao e validacao do provedor Ollama.
var (
	ErrMissingModel = errors.New("ollama: model is required")
	ErrEmptyInputs  = errors.New("ollama: embedding inputs are required")
)

// Config define os parametros de configuracao do Provider Ollama.
// APIKey e opcional e destinada a instancias protegidas por proxy reverso ou VPS.
type Config struct {
	BaseURL      string
	APIKey       string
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

// Provider implementa ai.Provider, ai.StreamProvider e ai.Embedder sobre a API Ollama.
type Provider struct {
	baseURL      string
	apiKey       ai.Secret
	defaultModel string
	maxRetries   int
	baseDelay    time.Duration
	httpClient   *http.Client
}

var (
	_ ai.Provider       = (*Provider)(nil)
	_ ai.StreamProvider = (*Provider)(nil)
	_ ai.Embedder       = (*Provider)(nil)
)

// New cria um novo Provider Ollama. BaseURL assume DefaultBaseURL quando vazio.
func New(cfg Config, opts ...Option) (*Provider, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	maxRetries := cfg.MaxRetries
	if maxRetries == 0 {
		maxRetries = DefaultMaxRetries
	} else if maxRetries < 0 {
		maxRetries = 0
	}

	p := &Provider{
		baseURL:      baseURL,
		apiKey:       ai.Secret(strings.TrimSpace(cfg.APIKey)),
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

// Name retorna o identificador do provedor ("ollama").
func (p *Provider) Name() string {
	return ProviderName
}

// Chat executa uma chamada sincrona em POST /api/chat com stream=false.
func (p *Provider) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	payload, model, err := p.buildChatRequest(req, false)
	if err != nil {
		return ai.ChatResponse{}, err
	}

	httpResp, err := p.doJSONWithRetry(ctx, model, "/api/chat", payload)
	if err != nil {
		return ai.ChatResponse{}, err
	}
	defer httpResp.Body.Close()

	var raw chatResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&raw); err != nil {
		return ai.ChatResponse{}, p.wrapError(model, httpResp.StatusCode, "decode_error", "decode chat response", err, false)
	}

	return raw.toAI(model), nil
}

// Stream executa uma chamada em streaming NDJSON em POST /api/chat com stream=true.
func (p *Provider) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	payload, model, err := p.buildChatRequest(req, true)
	if err != nil {
		return nil, err
	}

	httpResp, err := p.doJSONWithRetry(ctx, model, "/api/chat", payload)
	if err != nil {
		return nil, err
	}

	ch := make(chan ai.StreamChunk)
	go p.readNDJSONStream(ctx, model, httpResp.Body, ch)
	return ch, nil
}

func (p *Provider) readNDJSONStream(ctx context.Context, model string, body io.ReadCloser, ch chan<- ai.StreamChunk) {
	defer close(ch)
	defer body.Close()

	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), maxNDJSONBytes)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var raw chatResponse
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			sendChunk(ctx, ch, ai.StreamChunk{
				Err: p.wrapError(model, 0, "stream_decode_error", "decode ndjson chunk", err, false),
			})
			return
		}

		if raw.Error != "" {
			sendChunk(ctx, ch, ai.StreamChunk{
				Err: p.wrapError(model, 0, "stream_error", raw.Error, nil, false),
			})
			return
		}

		chunk := ai.StreamChunk{
			Delta:     raw.Message.Content,
			ToolCalls: raw.Message.toAIToolCalls(),
		}
		if raw.Done {
			chunk.FinishReason = raw.DoneReason
			if chunk.FinishReason == "" {
				chunk.FinishReason = "stop"
			}
			u := raw.toUsage()
			chunk.Usage = &u
		}

		if chunk.Delta != "" || len(chunk.ToolCalls) > 0 || chunk.FinishReason != "" || chunk.Usage != nil {
			if !sendChunk(ctx, ch, chunk) {
				return
			}
		}
		if raw.Done {
			return
		}
	}

	if err := scanner.Err(); err != nil && ctx.Err() == nil {
		sendChunk(ctx, ch, ai.StreamChunk{
			Err: p.wrapError(model, 0, "stream_read_error", "read ndjson stream", err, false),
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

// Embed gera vetores de embedding via POST /api/embed.
func (p *Provider) Embed(ctx context.Context, req ai.EmbedRequest) (ai.EmbedResponse, error) {
	model := p.resolveModel(req.Model)
	if model == "" {
		return ai.EmbedResponse{}, ErrMissingModel
	}
	if len(req.Inputs) == 0 {
		return ai.EmbedResponse{}, ErrEmptyInputs
	}

	payload := embedRequest{
		Model: model,
		Input: req.Inputs,
	}

	httpResp, err := p.doJSONWithRetry(ctx, model, "/api/embed", payload)
	if err != nil {
		return ai.EmbedResponse{}, err
	}
	defer httpResp.Body.Close()

	var raw embedResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&raw); err != nil {
		return ai.EmbedResponse{}, p.wrapError(model, httpResp.StatusCode, "decode_error", "decode embed response", err, false)
	}

	respModel := raw.Model
	if respModel == "" {
		respModel = model
	}

	return ai.EmbedResponse{
		Model:      respModel,
		Provider:   ProviderName,
		Embeddings: raw.Embeddings,
		Usage: ai.Usage{
			InputTokens: raw.PromptEvalCount,
			TotalTokens: raw.PromptEvalCount,
		},
	}, nil
}

func (p *Provider) resolveModel(model string) string {
	if m := strings.TrimSpace(model); m != "" {
		return m
	}
	return p.defaultModel
}

func (p *Provider) buildChatRequest(req ai.ChatRequest, stream bool) (chatRequest, string, error) {
	model := p.resolveModel(req.Model)
	if model == "" {
		return chatRequest{}, "", ErrMissingModel
	}

	msgs := make([]ollamaMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		om := ollamaMessage{
			Role:    string(m.Role),
			Content: m.Text(),
		}
		if len(m.ToolCalls) > 0 {
			om.ToolCalls = make([]ollamaToolCall, 0, len(m.ToolCalls))
			for _, tc := range m.ToolCalls {
				args := tc.Arguments
				if len(bytes.TrimSpace(args)) == 0 {
					args = json.RawMessage(`{}`)
				}
				om.ToolCalls = append(om.ToolCalls, ollamaToolCall{
					Function: ollamaToolCallFunc{
						Name:      tc.Name,
						Arguments: args,
					},
				})
			}
		}
		msgs = append(msgs, om)
	}

	var tools []ollamaTool
	if len(req.Tools) > 0 {
		tools = make([]ollamaTool, 0, len(req.Tools))
		for _, t := range req.Tools {
			tools = append(tools, ollamaTool{
				Type: "function",
				Function: ollamaToolFunc{
					Name:        t.Name,
					Description: t.Description,
					Parameters:  t.Parameters,
				},
			})
		}
	}

	var opts map[string]any
	if req.Temperature != nil || req.MaxTokens > 0 {
		opts = make(map[string]any, 2)
		if req.Temperature != nil {
			opts["temperature"] = *req.Temperature
		}
		if req.MaxTokens > 0 {
			opts["num_predict"] = req.MaxTokens
		}
	}

	out := chatRequest{
		Model:    model,
		Messages: msgs,
		Tools:    tools,
		Stream:   stream,
		Options:  opts,
	}
	if len(bytes.TrimSpace(req.JSONSchema)) > 0 {
		out.Format = req.JSONSchema
	}

	return out, model, nil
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
		httpReq.Header.Set("Content-Type", "application/json")
		if !p.apiKey.IsEmpty() {
			httpReq.Header.Set("Authorization", "Bearer "+p.apiKey.Value())
		}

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
		status == http.StatusGatewayTimeout
}

func (p *Provider) wrapError(model string, status int, code, message string, err error, retryable bool) *ai.ProviderError {
	return ai.NewProviderError(ProviderName, model, status, code, message, err, p.apiKey).
		WithRetryable(retryable)
}

func (p *Provider) parseAPIError(model string, resp *http.Response) *ai.ProviderError {
	rawBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	retryable := isRetryableStatus(resp.StatusCode)

	var envelope struct {
		Error string `json:"error"`
	}
	if len(rawBody) > 0 && json.Unmarshal(rawBody, &envelope) == nil && envelope.Error != "" {
		return p.wrapError(model, resp.StatusCode, fmt.Sprintf("http_%d", resp.StatusCode), envelope.Error, nil, retryable)
	}

	trimmed := strings.TrimSpace(string(rawBody))
	if trimmed == "" {
		trimmed = http.StatusText(resp.StatusCode)
	}
	return p.wrapError(model, resp.StatusCode, fmt.Sprintf("http_%d", resp.StatusCode), trimmed, nil, retryable)
}

// --- Estruturas de serializacao da API Ollama ---

type chatRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Tools    []ollamaTool    `json:"tools,omitempty"`
	Format   json.RawMessage `json:"format,omitempty"`
	Stream   bool            `json:"stream"`
	Options  map[string]any  `json:"options,omitempty"`
}

type ollamaMessage struct {
	Role      string           `json:"role"`
	Content   string           `json:"content"`
	ToolCalls []ollamaToolCall `json:"tool_calls,omitempty"`
}

func (m ollamaMessage) toAIToolCalls() []ai.ToolCall {
	if len(m.ToolCalls) == 0 {
		return nil
	}
	out := make([]ai.ToolCall, 0, len(m.ToolCalls))
	for i, tc := range m.ToolCalls {
		out = append(out, ai.ToolCall{
			ID:        fmt.Sprintf("call_%s_%d", tc.Function.Name, i),
			Name:      tc.Function.Name,
			Arguments: bytes.Clone(tc.Function.Arguments),
		})
	}
	return out
}

type ollamaTool struct {
	Type     string         `json:"type"`
	Function ollamaToolFunc `json:"function"`
}

type ollamaToolFunc struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

type ollamaToolCall struct {
	Function ollamaToolCallFunc `json:"function"`
}

type ollamaToolCallFunc struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

type chatResponse struct {
	Model           string        `json:"model"`
	Message         ollamaMessage `json:"message"`
	Done            bool          `json:"done"`
	DoneReason      string        `json:"done_reason,omitempty"`
	PromptEvalCount int64         `json:"prompt_eval_count"`
	EvalCount       int64         `json:"eval_count"`
	Error           string        `json:"error,omitempty"`
}

func (r chatResponse) toUsage() ai.Usage {
	return ai.Usage{
		InputTokens:  r.PromptEvalCount,
		OutputTokens: r.EvalCount,
		TotalTokens:  r.PromptEvalCount + r.EvalCount,
	}
}

func (r chatResponse) toAI(fallbackModel string) ai.ChatResponse {
	model := r.Model
	if model == "" {
		model = fallbackModel
	}
	role := ai.Role(r.Message.Role)
	if role == "" {
		role = ai.RoleAssistant
	}
	finish := r.DoneReason
	if finish == "" && r.Done {
		finish = "stop"
	}
	return ai.ChatResponse{
		Model:    model,
		Provider: ProviderName,
		Message: ai.Message{
			Role:      role,
			Content:   r.Message.Content,
			ToolCalls: r.Message.toAIToolCalls(),
		},
		FinishReason: finish,
		Usage:        r.toUsage(),
	}
}

type embedRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type embedResponse struct {
	Model           string      `json:"model"`
	Embeddings      [][]float32 `json:"embeddings"`
	PromptEvalCount int64       `json:"prompt_eval_count"`
}
