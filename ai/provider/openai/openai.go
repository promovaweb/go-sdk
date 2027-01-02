// Package openai implementa o provedor OpenAI para a camada de IA do go-sdk,
// suportando chat completions, tool calls, structured outputs (response_format),
// streaming SSE e embeddings usando exclusivamente a biblioteca padrao do Go.
package openai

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
	"sort"
	"strings"

	"github.com/promovaweb/go-sdk/ai"
)

const (
	// ProviderName identifica este provedor no ai.Router e nas respostas.
	ProviderName = "openai"

	// DefaultBaseURL e o endpoint base padrao da API OpenAI.
	DefaultBaseURL = "https://api.openai.com/v1"

	maxErrorBodyBytes = 64 * 1024
	maxSSELineBytes   = 1024 * 1024
)

// Erros sentinela de configuracao e validacao do provedor OpenAI.
var (
	ErrMissingAPIKey = errors.New("openai: api key is required")
	ErrMissingModel  = errors.New("openai: model is required")
	ErrEmptyInputs   = errors.New("openai: embedding inputs are required")
)

// Config define os parametros de configuracao do Client OpenAI.
type Config struct {
	APIKey       string
	BaseURL      string
	Organization string
	DefaultModel string
}

// Option customiza a construcao de um Client.
type Option func(*Client)

// WithHTTPClient define um *http.Client customizado para as requisicoes HTTP.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// Client implementa ai.Provider, ai.StreamProvider e ai.Embedder sobre a API OpenAI.
type Client struct {
	apiKey       ai.Secret
	baseURL      string
	organization string
	defaultModel string
	httpClient   *http.Client
}

var (
	_ ai.Provider       = (*Client)(nil)
	_ ai.StreamProvider = (*Client)(nil)
	_ ai.Embedder       = (*Client)(nil)
)

// New cria um novo Client OpenAI validando a configuracao obrigatoria.
func New(cfg Config, opts ...Option) (*Client, error) {
	key := strings.TrimSpace(cfg.APIKey)
	if key == "" {
		return nil, ErrMissingAPIKey
	}

	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	c := &Client{
		apiKey:       ai.Secret(key),
		baseURL:      baseURL,
		organization: strings.TrimSpace(cfg.Organization),
		defaultModel: strings.TrimSpace(cfg.DefaultModel),
		httpClient:   &http.Client{},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c, nil
}

// Name retorna o identificador do provedor ("openai").
func (c *Client) Name() string {
	return ProviderName
}

// APIError representa um erro retornado pela API OpenAI ou durante a comunicacao
// HTTP, com redacao automatica da APIKey e de padroes de credenciais.
type APIError struct {
	StatusCode int
	Type       string
	Code       string
	Param      string
	Message    string
	RequestID  string
	Err        error
	secrets    []ai.Secret
}

// Error retorna a descricao textual do erro com qualquer segredo redigido.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	var meta []string
	if e.StatusCode != 0 {
		meta = append(meta, fmt.Sprintf("status=%d", e.StatusCode))
	}
	if e.Type != "" {
		meta = append(meta, "type="+e.Type)
	}
	if e.Code != "" {
		meta = append(meta, "code="+e.Code)
	}
	if e.RequestID != "" {
		meta = append(meta, "request_id="+e.RequestID)
	}

	header := "openai"
	if len(meta) > 0 {
		header = "openai (" + strings.Join(meta, ", ") + ")"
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

// Retryable informa se o erro e transitorio e elegivel para nova tentativa.
func (e *APIError) Retryable() bool {
	if e == nil {
		return false
	}
	return e.StatusCode == http.StatusTooManyRequests ||
		e.StatusCode == http.StatusInternalServerError ||
		e.StatusCode == http.StatusBadGateway ||
		e.StatusCode == http.StatusServiceUnavailable ||
		e.StatusCode == http.StatusGatewayTimeout
}

// Chat executa uma chamada sincrona em POST /chat/completions.
func (c *Client) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	payload, err := c.buildChatRequest(req, false)
	if err != nil {
		return ai.ChatResponse{}, err
	}

	httpResp, err := c.doJSON(ctx, "/chat/completions", payload)
	if err != nil {
		return ai.ChatResponse{}, err
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return ai.ChatResponse{}, c.parseAPIError(httpResp)
	}

	var raw chatCompletionResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&raw); err != nil {
		return ai.ChatResponse{}, c.wrapError(httpResp.StatusCode, "decode chat response", err)
	}

	resp := ai.ChatResponse{
		ID:       raw.ID,
		Model:    raw.Model,
		Provider: ProviderName,
		Usage:    raw.Usage.toAI(),
	}
	if len(raw.Choices) > 0 {
		choice := raw.Choices[0]
		resp.FinishReason = choice.FinishReason
		resp.Message = choice.Message.toAI()
	}
	return resp, nil
}

// Stream executa uma chamada em streaming SSE em POST /chat/completions.
func (c *Client) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	payload, err := c.buildChatRequest(req, true)
	if err != nil {
		return nil, err
	}

	httpResp, err := c.doJSON(ctx, "/chat/completions", payload)
	if err != nil {
		return nil, err
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		apiErr := c.parseAPIError(httpResp)
		httpResp.Body.Close()
		return nil, apiErr
	}

	ch := make(chan ai.StreamChunk)
	go c.readSSEStream(ctx, httpResp.Body, ch)
	return ch, nil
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
		if data == "" {
			continue
		}
		if data == "[DONE]" {
			return
		}

		var event chatCompletionStreamResponse
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			sendChunk(ctx, ch, ai.StreamChunk{
				Err: c.wrapError(0, "decode stream chunk", err),
			})
			return
		}

		chunk := ai.StreamChunk{}
		if event.Usage != nil {
			u := event.Usage.toAI()
			chunk.Usage = &u
		}
		if len(event.Choices) > 0 {
			choice := event.Choices[0]
			chunk.Delta = choice.Delta.Content
			chunk.FinishReason = choice.FinishReason
			if len(choice.Delta.ToolCalls) > 0 {
				chunk.ToolCalls = make([]ai.ToolCall, 0, len(choice.Delta.ToolCalls))
				for _, tc := range choice.Delta.ToolCalls {
					var args json.RawMessage
					if tc.Function.Arguments != "" {
						args = json.RawMessage(tc.Function.Arguments)
					}
					chunk.ToolCalls = append(chunk.ToolCalls, ai.ToolCall{
						ID:        tc.ID,
						Name:      tc.Function.Name,
						Arguments: args,
					})
				}
			}
		}

		if chunk.Delta == "" && len(chunk.ToolCalls) == 0 && chunk.FinishReason == "" && chunk.Usage == nil {
			continue
		}

		if !sendChunk(ctx, ch, chunk) {
			return
		}
	}

	if err := scanner.Err(); err != nil && ctx.Err() == nil {
		sendChunk(ctx, ch, ai.StreamChunk{
			Err: c.wrapError(0, "read stream", err),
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

// Embed gera vetores de embedding via POST /embeddings.
func (c *Client) Embed(ctx context.Context, req ai.EmbedRequest) (ai.EmbedResponse, error) {
	model := c.resolveModel(req.Model)
	if model == "" {
		return ai.EmbedResponse{}, ErrMissingModel
	}
	if len(req.Inputs) == 0 {
		return ai.EmbedResponse{}, ErrEmptyInputs
	}

	payload := embeddingRequest{
		Model: model,
		Input: req.Inputs,
	}

	httpResp, err := c.doJSON(ctx, "/embeddings", payload)
	if err != nil {
		return ai.EmbedResponse{}, err
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return ai.EmbedResponse{}, c.parseAPIError(httpResp)
	}

	var raw embeddingResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&raw); err != nil {
		return ai.EmbedResponse{}, c.wrapError(httpResp.StatusCode, "decode embedding response", err)
	}

	sort.Slice(raw.Data, func(i, j int) bool {
		return raw.Data[i].Index < raw.Data[j].Index
	})

	embeddings := make([][]float32, len(raw.Data))
	for i, item := range raw.Data {
		embeddings[i] = item.Embedding
	}

	return ai.EmbedResponse{
		Model:      raw.Model,
		Provider:   ProviderName,
		Embeddings: embeddings,
		Usage:      raw.Usage.toAI(),
	}, nil
}

func (c *Client) resolveModel(model string) string {
	if m := strings.TrimSpace(model); m != "" {
		return m
	}
	return c.defaultModel
}

func (c *Client) buildChatRequest(req ai.ChatRequest, stream bool) (chatCompletionRequest, error) {
	model := c.resolveModel(req.Model)
	if model == "" {
		return chatCompletionRequest{}, ErrMissingModel
	}

	msgs := make([]openAIMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		msgs = append(msgs, toOpenAIMessage(m))
	}

	var tools []openAITool
	if len(req.Tools) > 0 {
		tools = make([]openAITool, 0, len(req.Tools))
		for _, t := range req.Tools {
			tools = append(tools, openAITool{
				Type: "function",
				Function: openAIFunctionDef{
					Name:        t.Name,
					Description: t.Description,
					Parameters:  t.Parameters,
				},
			})
		}
	}

	var respFormat *openAIResponseFormat
	if len(bytes.TrimSpace(req.JSONSchema)) > 0 {
		respFormat = &openAIResponseFormat{
			Type: "json_schema",
			JSONSchema: &openAIJSONSchema{
				Name:   "response",
				Strict: true,
				Schema: req.JSONSchema,
			},
		}
	}

	out := chatCompletionRequest{
		Model:          model,
		Messages:       msgs,
		Tools:          tools,
		Temperature:    req.Temperature,
		MaxTokens:      req.MaxTokens,
		ResponseFormat: respFormat,
		Stream:         stream,
	}
	if stream {
		out.StreamOptions = &openAIStreamOptions{IncludeUsage: true}
	}
	return out, nil
}

func (c *Client) doJSON(ctx context.Context, path string, payload any) (*http.Response, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, c.wrapError(0, "marshal request", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, c.wrapError(0, "create request", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey.Value())
	httpReq.Header.Set("Content-Type", "application/json")
	if c.organization != "" {
		httpReq.Header.Set("OpenAI-Organization", c.organization)
	}

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, c.wrapError(0, "request failed", err)
	}
	return httpResp, nil
}

func (c *Client) wrapError(status int, message string, err error) *APIError {
	return &APIError{
		StatusCode: status,
		Message:    ai.RedactSecrets(message, c.apiKey),
		Err:        err,
		secrets:    []ai.Secret{c.apiKey},
	}
}

func (c *Client) parseAPIError(resp *http.Response) *APIError {
	rawBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	apiErr := &APIError{
		StatusCode: resp.StatusCode,
		RequestID:  resp.Header.Get("x-request-id"),
		secrets:    []ai.Secret{c.apiKey},
	}

	var envelope openAIErrorEnvelope
	if len(rawBody) > 0 && json.Unmarshal(rawBody, &envelope) == nil && envelope.Error != nil {
		apiErr.Type = envelope.Error.Type
		apiErr.Code = envelope.Error.Code.String()
		apiErr.Param = envelope.Error.Param
		apiErr.Message = ai.RedactSecrets(envelope.Error.Message, c.apiKey)
		return apiErr
	}

	trimmed := strings.TrimSpace(string(rawBody))
	if trimmed == "" {
		trimmed = http.StatusText(resp.StatusCode)
	}
	apiErr.Message = ai.RedactSecrets(trimmed, c.apiKey)
	return apiErr
}

// --- Estruturas de serializacao da API OpenAI ---

type chatCompletionRequest struct {
	Model          string                `json:"model"`
	Messages       []openAIMessage       `json:"messages"`
	Tools          []openAITool          `json:"tools,omitempty"`
	Temperature    *float64              `json:"temperature,omitempty"`
	MaxTokens      int                   `json:"max_tokens,omitempty"`
	ResponseFormat *openAIResponseFormat `json:"response_format,omitempty"`
	Stream         bool                  `json:"stream,omitempty"`
	StreamOptions  *openAIStreamOptions  `json:"stream_options,omitempty"`
}

type openAIStreamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type openAIResponseFormat struct {
	Type       string            `json:"type"`
	JSONSchema *openAIJSONSchema `json:"json_schema,omitempty"`
}

type openAIJSONSchema struct {
	Name   string          `json:"name"`
	Strict bool            `json:"strict,omitempty"`
	Schema json.RawMessage `json:"schema"`
}

type openAITool struct {
	Type     string            `json:"type"`
	Function openAIFunctionDef `json:"function"`
}

type openAIFunctionDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

type openAIMessage struct {
	Role       string           `json:"role"`
	Content    any              `json:"content,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
	ToolCalls  []openAIToolCall `json:"tool_calls,omitempty"`
}

type openAIContentPart struct {
	Type       string            `json:"type"`
	Text       string            `json:"text,omitempty"`
	ImageURL   *openAIImageURL   `json:"image_url,omitempty"`
	InputAudio *openAIInputAudio `json:"input_audio,omitempty"`
}

type openAIImageURL struct {
	URL string `json:"url"`
}

type openAIInputAudio struct {
	Data   string `json:"data"`
	Format string `json:"format"`
}

type openAIToolCall struct {
	Index    *int               `json:"index,omitempty"`
	ID       string             `json:"id,omitempty"`
	Type     string             `json:"type,omitempty"`
	Function openAIFunctionCall `json:"function"`
}

type openAIFunctionCall struct {
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments,omitempty"`
}

func toOpenAIMessage(m ai.Message) openAIMessage {
	out := openAIMessage{
		Role:       string(m.Role),
		ToolCallID: m.ToolCallID,
	}

	if len(m.Parts) > 0 {
		parts := make([]openAIContentPart, 0, len(m.Parts))
		for _, p := range m.Parts {
			switch p.Type {
			case ai.PartText:
				parts = append(parts, openAIContentPart{
					Type: "text",
					Text: p.Text,
				})
			case ai.PartImageURL:
				parts = append(parts, openAIContentPart{
					Type:     "image_url",
					ImageURL: &openAIImageURL{URL: p.URL},
				})
			case ai.PartAudio:
				parts = append(parts, openAIContentPart{
					Type: "input_audio",
					InputAudio: &openAIInputAudio{
						Data:   base64.StdEncoding.EncodeToString(p.Data),
						Format: audioFormatFromMIME(p.MIMEType),
					},
				})
			}
		}
		out.Content = parts
	} else if m.Content != "" {
		out.Content = m.Content
	}

	if len(m.ToolCalls) > 0 {
		out.ToolCalls = make([]openAIToolCall, 0, len(m.ToolCalls))
		for _, tc := range m.ToolCalls {
			out.ToolCalls = append(out.ToolCalls, openAIToolCall{
				ID:   tc.ID,
				Type: "function",
				Function: openAIFunctionCall{
					Name:      tc.Name,
					Arguments: string(tc.Arguments),
				},
			})
		}
	}

	return out
}

func audioFormatFromMIME(mime string) string {
	lower := strings.ToLower(strings.TrimSpace(mime))
	switch {
	case strings.Contains(lower, "wav"):
		return "wav"
	case strings.Contains(lower, "mp3"), strings.Contains(lower, "mpeg"):
		return "mp3"
	default:
		return "wav"
	}
}

type chatCompletionResponse struct {
	ID      string                 `json:"id"`
	Model   string                 `json:"model"`
	Choices []chatCompletionChoice `json:"choices"`
	Usage   openAIUsage            `json:"usage"`
}

type chatCompletionChoice struct {
	Index        int                  `json:"index"`
	Message      openAIResponseMsg    `json:"message"`
	FinishReason string               `json:"finish_reason"`
}

type openAIResponseMsg struct {
	Role      string           `json:"role"`
	Content   string           `json:"content"`
	ToolCalls []openAIToolCall `json:"tool_calls"`
}

func (m openAIResponseMsg) toAI() ai.Message {
	role := ai.Role(m.Role)
	if role == "" {
		role = ai.RoleAssistant
	}
	msg := ai.Message{
		Role:    role,
		Content: m.Content,
	}
	if len(m.ToolCalls) > 0 {
		msg.ToolCalls = make([]ai.ToolCall, 0, len(m.ToolCalls))
		for _, tc := range m.ToolCalls {
			var args json.RawMessage
			if tc.Function.Arguments != "" {
				args = json.RawMessage(tc.Function.Arguments)
			}
			msg.ToolCalls = append(msg.ToolCalls, ai.ToolCall{
				ID:        tc.ID,
				Name:      tc.Function.Name,
				Arguments: args,
			})
		}
	}
	return msg
}

type chatCompletionStreamResponse struct {
	ID      string                       `json:"id"`
	Model   string                       `json:"model"`
	Choices []chatCompletionStreamChoice `json:"choices"`
	Usage   *openAIUsage                 `json:"usage,omitempty"`
}

type chatCompletionStreamChoice struct {
	Index        int             `json:"index"`
	Delta        openAIStreamMsg `json:"delta"`
	FinishReason string          `json:"finish_reason"`
}

type openAIStreamMsg struct {
	Role      string           `json:"role,omitempty"`
	Content   string           `json:"content,omitempty"`
	ToolCalls []openAIToolCall `json:"tool_calls,omitempty"`
}

type openAIUsage struct {
	PromptTokens     int64 `json:"prompt_tokens"`
	CompletionTokens int64 `json:"completion_tokens"`
	TotalTokens      int64 `json:"total_tokens"`
}

func (u openAIUsage) toAI() ai.Usage {
	return ai.Usage{
		InputTokens:  u.PromptTokens,
		OutputTokens: u.CompletionTokens,
		TotalTokens:  u.TotalTokens,
	}
}

type embeddingRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type embeddingResponse struct {
	Model string          `json:"model"`
	Data  []embeddingItem `json:"data"`
	Usage openAIUsage     `json:"usage"`
}

type embeddingItem struct {
	Index     int       `json:"index"`
	Embedding []float32 `json:"embedding"`
}

type openAIErrorEnvelope struct {
	Error *openAIErrorBody `json:"error"`
}

type openAIErrorBody struct {
	Message string         `json:"message"`
	Type    string         `json:"type"`
	Param   string         `json:"param"`
	Code    flexibleString `json:"code"`
}

type flexibleString string

func (f *flexibleString) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*f = ""
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		*f = flexibleString(s)
		return nil
	}
	*f = flexibleString(string(trimmed))
	return nil
}

func (f flexibleString) String() string {
	return string(f)
}
