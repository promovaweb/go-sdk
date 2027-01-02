// Package openrouter implementa um provedor de IA para a API OpenRouter
// (https://openrouter.ai/api/v1), satisfazendo ai.Provider, ai.StreamProvider
// e ai.Embedder utilizando exclusivamente a biblioteca padrao do Go.
package openrouter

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
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/ai"
)

const (
	// ProviderName e o identificador canonico do provedor OpenRouter.
	ProviderName = "openrouter"

	// DefaultBaseURL e a URL base padrao da API v1 do OpenRouter.
	DefaultBaseURL = "https://openrouter.ai/api/v1"

	defaultHTTPTimeout = 60 * time.Second
	maxSSELineBytes    = 1024 * 1024 // 1 MiB
	maxErrorBodyBytes  = 64 * 1024   // 64 KiB
)

// Erros sentinela do pacote openrouter.
var (
	ErrMissingAPIKey = errors.New("openrouter: api key is required")
	ErrMissingModel  = errors.New("openrouter: model is required")
)

// Verificacoes de interface em tempo de compilacao.
var (
	_ ai.Provider       = (*Client)(nil)
	_ ai.StreamProvider = (*Client)(nil)
	_ ai.Embedder       = (*Client)(nil)
)

// Config define os parametros de configuracao do cliente OpenRouter.
type Config struct {
	// APIKey e a chave de autenticacao do OpenRouter (obrigatoria).
	APIKey string
	// BaseURL sobrescreve a URL base da API (padrao: https://openrouter.ai/api/v1).
	BaseURL string
	// DefaultModel define o modelo padrao quando a requisicao nao informa Model.
	DefaultModel string
	// SiteURL e enviado no header HTTP-Referer quando preenchido.
	SiteURL string
	// AppTitle e enviado no header X-Title quando preenchido.
	AppTitle string
	// FallbackModels define a lista de modelos de fallback enviada no campo
	// "models" das requisicoes de chat quando preenchida.
	FallbackModels []string
}

// Option configura opcoes adicionais do Client.
type Option func(*Client)

// WithHTTPClient define um *http.Client customizado para o cliente OpenRouter.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// APIError representa um erro retornado pela API OpenRouter ou pela camada HTTP,
// com redacao automatica da APIKey e padroes comuns de segredos.
type APIError struct {
	StatusCode int
	Code       string
	Type       string
	Message    string
	Err        error
	secrets    []ai.Secret
}

// Error retorna uma representacao textual segura do erro, sem vazar credenciais.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	var parts []string
	if e.StatusCode != 0 {
		parts = append(parts, fmt.Sprintf("status=%d", e.StatusCode))
	}
	if e.Code != "" {
		parts = append(parts, "code="+e.Code)
	}
	if e.Type != "" {
		parts = append(parts, "type="+e.Type)
	}

	header := "openrouter"
	if len(parts) > 0 {
		header = "openrouter (" + strings.Join(parts, ", ") + ")"
	}

	msg := ai.RedactSecrets(e.Message, e.secrets...)
	var detail string
	switch {
	case msg != "" && e.Err != nil:
		detail = msg + ": " + ai.RedactSecrets(e.Err.Error(), e.secrets...)
	case msg != "":
		detail = msg
	case e.Err != nil:
		detail = ai.RedactSecrets(e.Err.Error(), e.secrets...)
	default:
		detail = "api error"
	}
	return header + ": " + detail
}

// Unwrap retorna o erro subjacente para compatibilidade com errors.Is e errors.As.
func (e *APIError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// IsRetryable informa se o erro e elegivel para nova tentativa.
func (e *APIError) IsRetryable() bool {
	if e == nil {
		return false
	}
	switch e.StatusCode {
	case http.StatusTooManyRequests,
		http.StatusInternalServerError,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

// ModelPricing descreve precos informados pelo catalogo /models do OpenRouter.
type ModelPricing struct {
	Prompt     string `json:"prompt,omitempty"`
	Completion string `json:"completion,omitempty"`
	Request    string `json:"request,omitempty"`
	Image      string `json:"image,omitempty"`
}

// ModelInfo descreve um modelo retornado por GET /models do OpenRouter.
type ModelInfo struct {
	ID            string       `json:"id"`
	Name          string       `json:"name,omitempty"`
	Description   string       `json:"description,omitempty"`
	ContextLength int          `json:"context_length,omitempty"`
	Pricing       ModelPricing `json:"pricing,omitempty"`
}

// Client e o cliente HTTP seguro para uso concorrente da API OpenRouter.
type Client struct {
	apiKey         ai.Secret
	baseURL        string
	defaultModel   string
	siteURL        string
	appTitle       string
	fallbackModels []string
	httpClient     *http.Client
}

// New cria um novo Client OpenRouter validando a configuracao informada.
func New(cfg Config, opts ...Option) (*Client, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, ErrMissingAPIKey
	}

	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	c := &Client{
		apiKey:         ai.Secret(cfg.APIKey),
		baseURL:        baseURL,
		defaultModel:   strings.TrimSpace(cfg.DefaultModel),
		siteURL:        strings.TrimSpace(cfg.SiteURL),
		appTitle:       strings.TrimSpace(cfg.AppTitle),
		fallbackModels: slices.Clone(cfg.FallbackModels),
		httpClient: &http.Client{
			Timeout: defaultHTTPTimeout,
		},
	}

	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	return c, nil
}

// Name retorna o nome do provedor ("openrouter").
func (c *Client) Name() string {
	return ProviderName
}

// Chat executa uma chamada sincrona de chat completion em /chat/completions.
func (c *Client) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	payload, err := c.buildChatPayload(req, false)
	if err != nil {
		return ai.ChatResponse{}, err
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return ai.ChatResponse{}, c.newAPIError(0, "", "", "marshal chat request", err)
	}

	httpReq, err := c.newRequest(ctx, http.MethodPost, "/chat/completions", bytes.NewReader(body))
	if err != nil {
		return ai.ChatResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return ai.ChatResponse{}, c.newAPIError(0, "", "", "execute chat request", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ai.ChatResponse{}, c.parseAPIError(resp)
	}

	var apiResp openRouterChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return ai.ChatResponse{}, c.newAPIError(resp.StatusCode, "", "", "decode chat response", err)
	}

	return apiResp.toAIResponse(), nil
}

// Stream executa uma chamada de chat completion em streaming SSE em /chat/completions.
func (c *Client) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	payload, err := c.buildChatPayload(req, true)
	if err != nil {
		return nil, err
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, c.newAPIError(0, "", "", "marshal stream request", err)
	}

	httpReq, err := c.newRequest(ctx, http.MethodPost, "/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, c.newAPIError(0, "", "", "execute stream request", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return nil, c.parseAPIError(resp)
	}

	ch := make(chan ai.StreamChunk)
	go c.readSSEStream(ctx, resp.Body, ch)
	return ch, nil
}

// Embed gera vetores de embedding usando o endpoint /embeddings.
func (c *Client) Embed(ctx context.Context, req ai.EmbedRequest) (ai.EmbedResponse, error) {
	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = c.defaultModel
	}
	if model == "" {
		return ai.EmbedResponse{}, ErrMissingModel
	}

	payload := openRouterEmbedRequest{
		Model: model,
		Input: slices.Clone(req.Inputs),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return ai.EmbedResponse{}, c.newAPIError(0, "", "", "marshal embed request", err)
	}

	httpReq, err := c.newRequest(ctx, http.MethodPost, "/embeddings", bytes.NewReader(body))
	if err != nil {
		return ai.EmbedResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return ai.EmbedResponse{}, c.newAPIError(0, "", "", "execute embed request", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ai.EmbedResponse{}, c.parseAPIError(resp)
	}

	var apiResp openRouterEmbedResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return ai.EmbedResponse{}, c.newAPIError(resp.StatusCode, "", "", "decode embed response", err)
	}

	sort.SliceStable(apiResp.Data, func(i, j int) bool {
		return apiResp.Data[i].Index < apiResp.Data[j].Index
	})

	embeddings := make([][]float32, len(apiResp.Data))
	for i, item := range apiResp.Data {
		embeddings[i] = slices.Clone(item.Embedding)
	}

	totalTokens := apiResp.Usage.TotalTokens
	if totalTokens == 0 {
		totalTokens = apiResp.Usage.PromptTokens
	}

	return ai.EmbedResponse{
		Model:      apiResp.Model,
		Provider:   ProviderName,
		Embeddings: embeddings,
		Usage: ai.Usage{
			InputTokens: apiResp.Usage.PromptTokens,
			TotalTokens: totalTokens,
		},
	}, nil
}

// ListModels consulta GET /models para listar os modelos disponiveis no OpenRouter.
func (c *Client) ListModels(ctx context.Context) ([]ModelInfo, error) {
	httpReq, err := c.newRequest(ctx, http.MethodGet, "/models", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, c.newAPIError(0, "", "", "execute list models request", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, c.parseAPIError(resp)
	}

	var apiResp struct {
		Data []ModelInfo `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, c.newAPIError(resp.StatusCode, "", "", "decode list models response", err)
	}

	return apiResp.Data, nil
}

func (c *Client) newRequest(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	httpReq, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, c.newAPIError(0, "", "", "create http request", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey.Value())
	if c.siteURL != "" {
		httpReq.Header.Set("HTTP-Referer", c.siteURL)
	}
	if c.appTitle != "" {
		httpReq.Header.Set("X-Title", c.appTitle)
	}

	return httpReq, nil
}

func (c *Client) buildChatPayload(req ai.ChatRequest, stream bool) (openRouterChatRequest, error) {
	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = c.defaultModel
	}
	if model == "" && len(c.fallbackModels) == 0 {
		return openRouterChatRequest{}, ErrMissingModel
	}

	msgs := make([]openRouterMessage, len(req.Messages))
	for i, m := range req.Messages {
		msgs[i] = toOpenRouterMessage(m)
	}

	var tools []openRouterTool
	if len(req.Tools) > 0 {
		tools = make([]openRouterTool, len(req.Tools))
		for i, t := range req.Tools {
			tools[i] = openRouterTool{
				Type: "function",
				Function: openRouterFunctionDef{
					Name:        t.Name,
					Description: t.Description,
					Parameters:  bytes.Clone(t.Parameters),
				},
			}
		}
	}

	var respFormat *openRouterResponseFormat
	if len(req.JSONSchema) > 0 {
		respFormat = &openRouterResponseFormat{
			Type: "json_schema",
			JSONSchema: &openRouterJSONSchema{
				Name:   "response",
				Strict: true,
				Schema: bytes.Clone(req.JSONSchema),
			},
		}
	}

	payload := openRouterChatRequest{
		Model:          model,
		Messages:       msgs,
		Tools:          tools,
		Temperature:    req.Temperature,
		MaxTokens:      req.MaxTokens,
		Stream:         stream,
		ResponseFormat: respFormat,
	}

	if len(c.fallbackModels) > 0 {
		payload.Models = slices.Clone(c.fallbackModels)
	}

	return payload, nil
}

func (c *Client) readSSEStream(ctx context.Context, body io.ReadCloser, ch chan<- ai.StreamChunk) {
	defer close(ch)
	defer body.Close()

	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), maxSSELineBytes)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}

		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			return
		}

		var event openRouterStreamChunk
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			sendChunk(ctx, ch, ai.StreamChunk{
				Err: c.newAPIError(0, "", "", "decode stream chunk", err),
			})
			return
		}

		if event.Error != nil {
			sendChunk(ctx, ch, ai.StreamChunk{
				Err: c.newAPIError(0, event.Error.codeString(), event.Error.Type, event.Error.Message, nil),
			})
			return
		}

		chunk := event.toAIStreamChunk()
		if chunk.Delta == "" && len(chunk.ToolCalls) == 0 && chunk.FinishReason == "" && chunk.Usage == nil {
			continue
		}

		if !sendChunk(ctx, ch, chunk) {
			return
		}
	}

	if err := scanner.Err(); err != nil && !errors.Is(err, context.Canceled) {
		sendChunk(ctx, ch, ai.StreamChunk{
			Err: c.newAPIError(0, "", "", "read stream", err),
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

func (c *Client) newAPIError(statusCode int, code, errType, message string, err error) *APIError {
	secrets := []ai.Secret{c.apiKey}
	return &APIError{
		StatusCode: statusCode,
		Code:       code,
		Type:       errType,
		Message:    ai.RedactSecrets(message, secrets...),
		Err:        err,
		secrets:    secrets,
	}
}

func (c *Client) parseAPIError(resp *http.Response) *APIError {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	var envelope struct {
		Error *openRouterErrorDetail `json:"error"`
	}
	if err := json.Unmarshal(raw, &envelope); err == nil && envelope.Error != nil {
		msg := envelope.Error.Message
		if msg == "" {
			msg = http.StatusText(resp.StatusCode)
		}
		return c.newAPIError(
			resp.StatusCode,
			envelope.Error.codeString(),
			envelope.Error.Type,
			msg,
			nil,
		)
	}

	msg := strings.TrimSpace(string(raw))
	if msg == "" {
		msg = http.StatusText(resp.StatusCode)
	}
	return c.newAPIError(resp.StatusCode, "", "", msg, nil)
}

// Estruturas internas de serializacao da API OpenRouter.

type openRouterChatRequest struct {
	Model          string                    `json:"model,omitempty"`
	Models         []string                  `json:"models,omitempty"`
	Messages       []openRouterMessage       `json:"messages"`
	Tools          []openRouterTool          `json:"tools,omitempty"`
	Temperature    *float64                  `json:"temperature,omitempty"`
	MaxTokens      int                       `json:"max_tokens,omitempty"`
	Stream         bool                      `json:"stream,omitempty"`
	ResponseFormat *openRouterResponseFormat `json:"response_format,omitempty"`
}

type openRouterMessage struct {
	Role       string               `json:"role"`
	Content    any                  `json:"content,omitempty"`
	ToolCallID string               `json:"tool_call_id,omitempty"`
	ToolCalls  []openRouterToolCall `json:"tool_calls,omitempty"`
}

type openRouterContentPart struct {
	Type       string                `json:"type"`
	Text       string                `json:"text,omitempty"`
	ImageURL   *openRouterImageURL   `json:"image_url,omitempty"`
	InputAudio *openRouterInputAudio `json:"input_audio,omitempty"`
}

type openRouterImageURL struct {
	URL string `json:"url"`
}

type openRouterInputAudio struct {
	Data   string `json:"data"`
	Format string `json:"format,omitempty"`
}

type openRouterTool struct {
	Type     string                `json:"type"`
	Function openRouterFunctionDef `json:"function"`
}

type openRouterFunctionDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

type openRouterToolCall struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type,omitempty"`
	Function openRouterFunctionCall `json:"function"`
}

type openRouterFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type openRouterResponseFormat struct {
	Type       string                `json:"type"`
	JSONSchema *openRouterJSONSchema `json:"json_schema,omitempty"`
}

type openRouterJSONSchema struct {
	Name   string          `json:"name"`
	Strict bool            `json:"strict,omitempty"`
	Schema json.RawMessage `json:"schema"`
}

type openRouterUsage struct {
	PromptTokens     int64 `json:"prompt_tokens"`
	CompletionTokens int64 `json:"completion_tokens"`
	TotalTokens      int64 `json:"total_tokens"`
}

type openRouterChatResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Role      string               `json:"role"`
			Content   string               `json:"content"`
			ToolCalls []openRouterToolCall `json:"tool_calls"`
		} `json:"message"`
	} `json:"choices"`
	Usage openRouterUsage `json:"usage"`
}

func (r openRouterChatResponse) toAIResponse() ai.ChatResponse {
	out := ai.ChatResponse{
		ID:       r.ID,
		Model:    r.Model,
		Provider: ProviderName,
		Usage: ai.Usage{
			InputTokens:  r.Usage.PromptTokens,
			OutputTokens: r.Usage.CompletionTokens,
			TotalTokens:  r.Usage.TotalTokens,
		},
	}

	if len(r.Choices) > 0 {
		ch := r.Choices[0]
		role := ai.Role(ch.Message.Role)
		if role == "" {
			role = ai.RoleAssistant
		}
		out.FinishReason = ch.FinishReason
		out.Message = ai.Message{
			Role:      role,
			Content:   ch.Message.Content,
			ToolCalls: fromOpenRouterToolCalls(ch.Message.ToolCalls),
		}
	}

	return out
}

type openRouterStreamChunk struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Delta        struct {
			Content   string               `json:"content"`
			ToolCalls []openRouterToolCall `json:"tool_calls"`
		} `json:"delta"`
	} `json:"choices"`
	Usage *openRouterUsage       `json:"usage,omitempty"`
	Error *openRouterErrorDetail `json:"error,omitempty"`
}

func (s openRouterStreamChunk) toAIStreamChunk() ai.StreamChunk {
	var out ai.StreamChunk
	if len(s.Choices) > 0 {
		ch := s.Choices[0]
		out.Delta = ch.Delta.Content
		out.FinishReason = ch.FinishReason
		out.ToolCalls = fromOpenRouterToolCalls(ch.Delta.ToolCalls)
	}
	if s.Usage != nil {
		out.Usage = &ai.Usage{
			InputTokens:  s.Usage.PromptTokens,
			OutputTokens: s.Usage.CompletionTokens,
			TotalTokens:  s.Usage.TotalTokens,
		}
	}
	return out
}

type openRouterEmbedRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type openRouterEmbedResponse struct {
	Model string `json:"model"`
	Data  []struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
	Usage openRouterUsage `json:"usage"`
}

type openRouterErrorDetail struct {
	Message string          `json:"message"`
	Type    string          `json:"type"`
	Code    json.RawMessage `json:"code"`
}

func (d *openRouterErrorDetail) codeString() string {
	if d == nil || len(d.Code) == 0 || string(d.Code) == "null" {
		return ""
	}
	var s string
	if err := json.Unmarshal(d.Code, &s); err == nil {
		return s
	}
	return strings.TrimSpace(string(d.Code))
}

func toOpenRouterMessage(m ai.Message) openRouterMessage {
	msg := openRouterMessage{
		Role:       string(m.Role),
		ToolCallID: m.ToolCallID,
	}

	if len(m.Parts) > 0 {
		parts := make([]openRouterContentPart, 0, len(m.Parts))
		for _, p := range m.Parts {
			switch p.Type {
			case ai.PartText:
				parts = append(parts, openRouterContentPart{
					Type: "text",
					Text: p.Text,
				})
			case ai.PartImageURL:
				parts = append(parts, openRouterContentPart{
					Type:     "image_url",
					ImageURL: &openRouterImageURL{URL: p.URL},
				})
			case ai.PartAudio:
				format := strings.TrimPrefix(p.MIMEType, "audio/")
				parts = append(parts, openRouterContentPart{
					Type: "input_audio",
					InputAudio: &openRouterInputAudio{
						Data:   base64.StdEncoding.EncodeToString(p.Data),
						Format: format,
					},
				})
			}
		}
		msg.Content = parts
	} else if m.Content != "" {
		msg.Content = m.Content
	}

	if len(m.ToolCalls) > 0 {
		calls := make([]openRouterToolCall, len(m.ToolCalls))
		for i, tc := range m.ToolCalls {
			calls[i] = openRouterToolCall{
				ID:   tc.ID,
				Type: "function",
				Function: openRouterFunctionCall{
					Name:      tc.Name,
					Arguments: string(tc.Arguments),
				},
			}
		}
		msg.ToolCalls = calls
	}

	return msg
}

func fromOpenRouterToolCalls(in []openRouterToolCall) []ai.ToolCall {
	if len(in) == 0 {
		return nil
	}
	out := make([]ai.ToolCall, len(in))
	for i, tc := range in {
		var args json.RawMessage
		if tc.Function.Arguments != "" {
			args = json.RawMessage(tc.Function.Arguments)
		}
		out[i] = ai.ToolCall{
			ID:        tc.ID,
			Name:      tc.Function.Name,
			Arguments: args,
		}
	}
	return out
}
