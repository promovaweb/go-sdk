// Package gemini implementa o provedor direto da Google Gemini API
// (/v1beta/models/{model}:generateContent, :streamGenerateContent?alt=sse e
// :embedContent) para a camada de IA do go-sdk, suportando Chat, streaming SSE,
// embeddings, entrada multimodal, JSONSchema/StructuredOutput e context caching
// usando exclusivamente a biblioteca padrao do Go.
package gemini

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
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/ai"
)

const (
	// ProviderName identifica este provedor no ai.Router e nas respostas.
	ProviderName = "gemini"

	// DefaultBaseURL e o endpoint base padrao da Google Gemini API.
	DefaultBaseURL = "https://generativelanguage.googleapis.com"

	// DefaultMaxRetries e o numero padrao de retentativas para erros transitorios (429/5xx).
	DefaultMaxRetries = 2

	defaultBaseDelay  = 500 * time.Millisecond
	maxErrorBodyBytes = 64 * 1024
	maxSSELineBytes   = 1024 * 1024
)

// Erros sentinela de configuracao e validacao do provedor Gemini.
var (
	ErrMissingAPIKey = errors.New("gemini: api key is required")
	ErrMissingModel  = errors.New("gemini: model is required")
	ErrEmptyInputs   = errors.New("gemini: embedding inputs are required")
)

var queryKeyPattern = regexp.MustCompile(`([?&]key=)[^&\s"']+`)

// Config define os parametros de configuracao do Provider Gemini.
type Config struct {
	APIKey       string
	BaseURL      string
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

// WithCachedContent associa um recurso de context caching (ex.: "cachedContents/abc")
// as requisicoes de geracao enviadas por este Provider.
func WithCachedContent(name string) Option {
	return func(p *Provider) {
		p.cachedContent = strings.TrimSpace(name)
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

// Provider implementa ai.Provider, ai.StreamProvider e ai.Embedder sobre a Google Gemini API.
type Provider struct {
	apiKey        ai.Secret
	baseURL       string
	defaultModel  string
	cachedContent string
	maxRetries    int
	baseDelay     time.Duration
	httpClient    *http.Client
}

var (
	_ ai.Provider       = (*Provider)(nil)
	_ ai.StreamProvider = (*Provider)(nil)
	_ ai.Embedder       = (*Provider)(nil)
)

// New cria um novo Provider Gemini validando a configuracao obrigatoria.
func New(cfg Config, opts ...Option) (*Provider, error) {
	key := strings.TrimSpace(cfg.APIKey)
	if key == "" {
		return nil, ErrMissingAPIKey
	}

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
		apiKey:       ai.Secret(key),
		baseURL:      baseURL,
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

// Name retorna o identificador do provedor ("gemini").
func (p *Provider) Name() string {
	return ProviderName
}

// Chat executa uma chamada sincrona em POST /v1beta/models/{model}:generateContent.
func (p *Provider) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	payload, model, err := p.buildGenerateRequest(req)
	if err != nil {
		return ai.ChatResponse{}, err
	}

	path := fmt.Sprintf("/v1beta/models/%s:generateContent", url.PathEscape(model))
	httpResp, err := p.doJSONWithRetry(ctx, model, path, payload)
	if err != nil {
		return ai.ChatResponse{}, err
	}
	defer httpResp.Body.Close()

	var raw generateResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&raw); err != nil {
		return ai.ChatResponse{}, p.wrapError(model, httpResp.StatusCode, "decode_error", "decode generateContent response", err, false)
	}

	return raw.toAI(model), nil
}

// Stream executa uma chamada em streaming SSE em POST /v1beta/models/{model}:streamGenerateContent?alt=sse.
func (p *Provider) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	payload, model, err := p.buildGenerateRequest(req)
	if err != nil {
		return nil, err
	}

	path := fmt.Sprintf("/v1beta/models/%s:streamGenerateContent?alt=sse", url.PathEscape(model))
	httpResp, err := p.doJSONWithRetry(ctx, model, path, payload)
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

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}

		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" || data == "[DONE]" {
			continue
		}

		var raw generateResponse
		if err := json.Unmarshal([]byte(data), &raw); err != nil {
			sendChunk(ctx, ch, ai.StreamChunk{
				Err: p.wrapError(model, 0, "stream_decode_error", "decode sse chunk", err, false),
			})
			return
		}

		chunk := ai.StreamChunk{}
		if raw.UsageMetadata != nil {
			u := raw.UsageMetadata.toAI()
			chunk.Usage = &u
		}
		if len(raw.Candidates) > 0 {
			cand := raw.Candidates[0]
			chunk.FinishReason = cand.FinishReason
			if cand.Content != nil {
				var sb strings.Builder
				for i, part := range cand.Content.Parts {
					if part.Text != "" {
						sb.WriteString(part.Text)
					}
					if part.FunctionCall != nil {
						chunk.ToolCalls = append(chunk.ToolCalls, ai.ToolCall{
							ID:        fmt.Sprintf("call_%s_%d", part.FunctionCall.Name, i),
							Name:      part.FunctionCall.Name,
							Arguments: bytes.Clone(part.FunctionCall.Args),
						})
					}
				}
				chunk.Delta = sb.String()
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

// Embed gera vetores de embedding via POST /v1beta/models/{model}:embedContent.
func (p *Provider) Embed(ctx context.Context, req ai.EmbedRequest) (ai.EmbedResponse, error) {
	model := p.resolveModel(req.Model)
	if model == "" {
		return ai.EmbedResponse{}, ErrMissingModel
	}
	if len(req.Inputs) == 0 {
		return ai.EmbedResponse{}, ErrEmptyInputs
	}

	path := fmt.Sprintf("/v1beta/models/%s:embedContent", url.PathEscape(model))
	embeddings := make([][]float32, 0, len(req.Inputs))

	for _, text := range req.Inputs {
		payload := embedContentRequest{
			Model: "models/" + model,
			Content: geminiContent{
				Parts: []geminiPart{{Text: text}},
			},
		}

		httpResp, err := p.doJSONWithRetry(ctx, model, path, payload)
		if err != nil {
			return ai.EmbedResponse{}, err
		}

		var raw embedContentResponse
		decodeErr := json.NewDecoder(httpResp.Body).Decode(&raw)
		httpResp.Body.Close()
		if decodeErr != nil {
			return ai.EmbedResponse{}, p.wrapError(model, httpResp.StatusCode, "decode_error", "decode embedContent response", decodeErr, false)
		}

		embeddings = append(embeddings, raw.Embedding.Values)
	}

	return ai.EmbedResponse{
		Model:      model,
		Provider:   ProviderName,
		Embeddings: embeddings,
	}, nil
}

func (p *Provider) resolveModel(model string) string {
	if m := strings.TrimSpace(model); m != "" {
		return m
	}
	return p.defaultModel
}

func (p *Provider) buildGenerateRequest(req ai.ChatRequest) (generateRequest, string, error) {
	model := p.resolveModel(req.Model)
	if model == "" {
		return generateRequest{}, "", ErrMissingModel
	}

	var sysParts []geminiPart
	contents := make([]geminiContent, 0, len(req.Messages))

	for _, m := range req.Messages {
		switch m.Role {
		case ai.RoleSystem:
			if text := m.Text(); text != "" {
				sysParts = append(sysParts, geminiPart{Text: text})
			}
		case ai.RoleTool:
			respObj := map[string]any{"result": m.Text()}
			var parsed map[string]any
			if json.Unmarshal([]byte(m.Text()), &parsed) == nil && parsed != nil {
				respObj = parsed
			}
			contents = append(contents, geminiContent{
				Role: "user",
				Parts: []geminiPart{{
					FunctionResponse: &geminiFunctionResponse{
						Name:     m.ToolCallID,
						Response: respObj,
					},
				}},
			})
		case ai.RoleAssistant:
			parts := make([]geminiPart, 0, 1+len(m.ToolCalls))
			if text := m.Text(); text != "" {
				parts = append(parts, geminiPart{Text: text})
			}
			for _, tc := range m.ToolCalls {
				args := tc.Arguments
				if len(bytes.TrimSpace(args)) == 0 {
					args = json.RawMessage(`{}`)
				}
				parts = append(parts, geminiPart{
					FunctionCall: &geminiFunctionCall{
						Name: tc.Name,
						Args: args,
					},
				})
			}
			if len(parts) > 0 {
				contents = append(contents, geminiContent{Role: "model", Parts: parts})
			}
		default:
			parts := toGeminiParts(m)
			if len(parts) > 0 {
				contents = append(contents, geminiContent{Role: "user", Parts: parts})
			}
		}
	}

	out := generateRequest{
		Contents:      contents,
		CachedContent: p.cachedContent,
	}
	if len(sysParts) > 0 {
		out.SystemInstruction = &geminiContent{Parts: sysParts}
	}

	if len(req.Tools) > 0 {
		decls := make([]geminiFunctionDecl, 0, len(req.Tools))
		for _, t := range req.Tools {
			decls = append(decls, geminiFunctionDecl{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.Parameters,
			})
		}
		out.Tools = []geminiTool{{FunctionDeclarations: decls}}
	}

	var genCfg *generationConfig
	ensureGenCfg := func() *generationConfig {
		if genCfg == nil {
			genCfg = &generationConfig{}
		}
		return genCfg
	}
	if req.Temperature != nil {
		ensureGenCfg().Temperature = req.Temperature
	}
	if req.MaxTokens > 0 {
		ensureGenCfg().MaxOutputTokens = req.MaxTokens
	}
	if len(bytes.TrimSpace(req.JSONSchema)) > 0 {
		cfg := ensureGenCfg()
		cfg.ResponseMIMEType = "application/json"
		cfg.ResponseSchema = req.JSONSchema
	}
	out.GenerationConfig = genCfg

	return out, model, nil
}

func toGeminiParts(m ai.Message) []geminiPart {
	if len(m.Parts) == 0 {
		if m.Content == "" {
			return nil
		}
		return []geminiPart{{Text: m.Content}}
	}

	parts := make([]geminiPart, 0, len(m.Parts))
	for _, part := range m.Parts {
		switch part.Type {
		case ai.PartText:
			parts = append(parts, geminiPart{Text: part.Text})
		case ai.PartImageURL:
			if strings.HasPrefix(part.URL, "data:") {
				if mime, b64, ok := parseDataURI(part.URL); ok {
					parts = append(parts, geminiPart{
						InlineData: &geminiBlob{MIMEType: mime, Data: b64},
					})
					continue
				}
			}
			mime := strings.TrimSpace(part.MIMEType)
			if mime == "" {
				mime = "image/jpeg"
			}
			parts = append(parts, geminiPart{
				FileData: &geminiFileData{MIMEType: mime, FileURI: part.URL},
			})
		case ai.PartAudio:
			mime := strings.TrimSpace(part.MIMEType)
			if mime == "" {
				mime = "audio/wav"
			}
			parts = append(parts, geminiPart{
				InlineData: &geminiBlob{
					MIMEType: mime,
					Data:     base64.StdEncoding.EncodeToString(part.Data),
				},
			})
		}
	}
	return parts
}

func parseDataURI(uri string) (mimeType, b64Data string, ok bool) {
	rest, found := strings.CutPrefix(uri, "data:")
	if !found {
		return "", "", false
	}
	meta, data, found := strings.Cut(rest, ",")
	if !found {
		return "", "", false
	}
	mimeType = strings.TrimSuffix(meta, ";base64")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	return mimeType, data, true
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
		httpReq.Header.Set("x-goog-api-key", p.apiKey.Value())
		httpReq.Header.Set("Content-Type", "application/json")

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

func redactURLKeys(text string) string {
	return queryKeyPattern.ReplaceAllString(text, "${1}[REDACTED]")
}

func (p *Provider) wrapError(model string, status int, code, message string, err error, retryable bool) *ai.ProviderError {
	cleanMsg := redactURLKeys(message)
	var cleanErr error
	if err != nil {
		cleanErr = errors.New(redactURLKeys(ai.RedactSecrets(err.Error(), p.apiKey)))
	}
	return ai.NewProviderError(ProviderName, model, status, code, cleanMsg, cleanErr, p.apiKey).
		WithRetryable(retryable)
}

func (p *Provider) parseAPIError(model string, resp *http.Response) *ai.ProviderError {
	rawBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	retryable := isRetryableStatus(resp.StatusCode)

	var envelope geminiErrorEnvelope
	if len(rawBody) > 0 && json.Unmarshal(rawBody, &envelope) == nil && envelope.Error != nil {
		code := envelope.Error.Status
		if code == "" {
			code = fmt.Sprintf("http_%d", resp.StatusCode)
		}
		return p.wrapError(model, resp.StatusCode, code, envelope.Error.Message, nil, retryable)
	}

	trimmed := strings.TrimSpace(string(rawBody))
	if trimmed == "" {
		trimmed = http.StatusText(resp.StatusCode)
	}
	return p.wrapError(model, resp.StatusCode, fmt.Sprintf("http_%d", resp.StatusCode), trimmed, nil, retryable)
}

// --- Estruturas de serializacao da Google Gemini API ---

type generateRequest struct {
	Contents          []geminiContent   `json:"contents"`
	SystemInstruction *geminiContent    `json:"systemInstruction,omitempty"`
	Tools             []geminiTool      `json:"tools,omitempty"`
	GenerationConfig  *generationConfig `json:"generationConfig,omitempty"`
	CachedContent     string            `json:"cachedContent,omitempty"`
}

type generationConfig struct {
	Temperature      *float64        `json:"temperature,omitempty"`
	MaxOutputTokens  int             `json:"maxOutputTokens,omitempty"`
	ResponseMIMEType string          `json:"responseMimeType,omitempty"`
	ResponseSchema   json.RawMessage `json:"responseSchema,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text             string                  `json:"text,omitempty"`
	InlineData       *geminiBlob             `json:"inlineData,omitempty"`
	FileData         *geminiFileData         `json:"fileData,omitempty"`
	FunctionCall     *geminiFunctionCall     `json:"functionCall,omitempty"`
	FunctionResponse *geminiFunctionResponse `json:"functionResponse,omitempty"`
}

type geminiBlob struct {
	MIMEType string `json:"mimeType"`
	Data     string `json:"data"`
}

type geminiFileData struct {
	MIMEType string `json:"mimeType,omitempty"`
	FileURI  string `json:"fileUri"`
}

type geminiFunctionCall struct {
	Name string          `json:"name"`
	Args json.RawMessage `json:"args,omitempty"`
}

type geminiFunctionResponse struct {
	Name     string         `json:"name"`
	Response map[string]any `json:"response"`
}

type geminiTool struct {
	FunctionDeclarations []geminiFunctionDecl `json:"functionDeclarations,omitempty"`
}

type geminiFunctionDecl struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

type generateResponse struct {
	Candidates    []geminiCandidate `json:"candidates"`
	UsageMetadata *geminiUsage      `json:"usageMetadata,omitempty"`
	ModelVersion  string            `json:"modelVersion,omitempty"`
}

type geminiCandidate struct {
	Content      *geminiContent `json:"content,omitempty"`
	FinishReason string         `json:"finishReason,omitempty"`
}

type geminiUsage struct {
	PromptTokenCount        int64 `json:"promptTokenCount"`
	CandidatesTokenCount    int64 `json:"candidatesTokenCount"`
	TotalTokenCount         int64 `json:"totalTokenCount"`
	CachedContentTokenCount int64 `json:"cachedContentTokenCount"`
}

func (u geminiUsage) toAI() ai.Usage {
	total := u.TotalTokenCount
	if total == 0 {
		total = u.PromptTokenCount + u.CandidatesTokenCount
	}
	return ai.Usage{
		InputTokens:  u.PromptTokenCount,
		OutputTokens: u.CandidatesTokenCount,
		TotalTokens:  total,
	}
}

func (r generateResponse) toAI(fallbackModel string) ai.ChatResponse {
	model := r.ModelVersion
	if model == "" {
		model = fallbackModel
	}
	resp := ai.ChatResponse{
		Model:    model,
		Provider: ProviderName,
		Message:  ai.Message{Role: ai.RoleAssistant},
	}
	if r.UsageMetadata != nil {
		resp.Usage = r.UsageMetadata.toAI()
	}
	if len(r.Candidates) > 0 {
		cand := r.Candidates[0]
		resp.FinishReason = cand.FinishReason
		if cand.Content != nil {
			var texts []string
			for i, part := range cand.Content.Parts {
				if part.Text != "" {
					texts = append(texts, part.Text)
				}
				if part.FunctionCall != nil {
					resp.Message.ToolCalls = append(resp.Message.ToolCalls, ai.ToolCall{
						ID:        fmt.Sprintf("call_%s_%d", part.FunctionCall.Name, i),
						Name:      part.FunctionCall.Name,
						Arguments: bytes.Clone(part.FunctionCall.Args),
					})
				}
			}
			resp.Message.Content = strings.Join(texts, "")
		}
	}
	return resp
}

type embedContentRequest struct {
	Model   string        `json:"model"`
	Content geminiContent `json:"content"`
}

type embedContentResponse struct {
	Embedding struct {
		Values []float32 `json:"values"`
	} `json:"embedding"`
}

type geminiErrorEnvelope struct {
	Error *geminiErrorBody `json:"error"`
}

type geminiErrorBody struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  string `json:"status"`
}
