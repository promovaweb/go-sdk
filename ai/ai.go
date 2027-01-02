// Package ai fornece contratos unificados para provedores de modelos de linguagem,
// streaming, embeddings, structured outputs, roteamento com fallback e contabilidade
// de uso em inteiros, usando exclusivamente a biblioteca padrao do Go.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Sentinel errors retornados pelo pacote ai.
var (
	ErrProviderNotFound = errors.New("ai: provider not found")
	ErrNoRoutes         = errors.New("ai: no routes configured")
	ErrAllRoutesFailed  = errors.New("ai: all routes failed")
	ErrInvalidJSON      = errors.New("ai: invalid structured output json")
	ErrNilProvider      = errors.New("ai: provider is nil")
)

// Role identifica o papel de uma mensagem na conversa.
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// PartType identifica o tipo de conteudo em uma parte multimodal.
type PartType string

const (
	PartText     PartType = "text"
	PartImageURL PartType = "image_url"
	PartAudio    PartType = "audio"
)

// Part representa um bloco multimodal dentro de uma Message.
type Part struct {
	Type     PartType `json:"type"`
	Text     string   `json:"text,omitempty"`
	URL      string   `json:"url,omitempty"`
	MIMEType string   `json:"mime_type,omitempty"`
	Data     []byte   `json:"data,omitempty"`
}

// TextPart cria uma parte textual.
func TextPart(text string) Part {
	return Part{Type: PartText, Text: text}
}

// ImageURLPart cria uma parte de imagem referenciada por URL.
func ImageURLPart(url string) Part {
	return Part{Type: PartImageURL, URL: url}
}

// AudioPart cria uma parte de audio com copia defensiva dos bytes.
func AudioPart(mimeType string, data []byte) Part {
	return Part{
		Type:     PartAudio,
		MIMEType: mimeType,
		Data:     bytes.Clone(data),
	}
}

// Clone retorna uma copia defensiva da parte.
func (p Part) Clone() Part {
	p.Data = bytes.Clone(p.Data)
	return p
}

// ToolDefinition descreve uma ferramenta disponivel para o modelo.
type ToolDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

// Clone retorna uma copia defensiva da definicao de ferramenta.
func (t ToolDefinition) Clone() ToolDefinition {
	t.Parameters = bytes.Clone(t.Parameters)
	return t
}

// ToolCall representa uma chamada de ferramenta solicitada pelo modelo.
type ToolCall struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

// Clone retorna uma copia defensiva da chamada de ferramenta.
func (tc ToolCall) Clone() ToolCall {
	tc.Arguments = bytes.Clone(tc.Arguments)
	return tc
}

// Message representa uma mensagem trocada com o modelo.
type Message struct {
	Role       Role       `json:"role"`
	Content    string     `json:"content,omitempty"`
	Parts      []Part     `json:"parts,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
}

// SystemMessage cria uma mensagem de sistema.
func SystemMessage(content string) Message {
	return Message{Role: RoleSystem, Content: content}
}

// UserMessage cria uma mensagem de usuario.
func UserMessage(content string) Message {
	return Message{Role: RoleUser, Content: content}
}

// AssistantMessage cria uma mensagem de assistente.
func AssistantMessage(content string) Message {
	return Message{Role: RoleAssistant, Content: content}
}

// ToolMessage cria uma mensagem de resultado de ferramenta.
func ToolMessage(toolCallID, content string) Message {
	return Message{Role: RoleTool, ToolCallID: toolCallID, Content: content}
}

// Text retorna o conteudo textual consolidado da mensagem.
// Quando Content esta preenchido, retorna Content; caso contrario, concatena
// todas as partes do tipo PartText.
func (m Message) Text() string {
	if m.Content != "" {
		return m.Content
	}
	if len(m.Parts) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, p := range m.Parts {
		if p.Type == PartText {
			sb.WriteString(p.Text)
		}
	}
	return sb.String()
}

// Clone retorna uma copia defensiva da mensagem.
func (m Message) Clone() Message {
	if len(m.Parts) > 0 {
		parts := make([]Part, len(m.Parts))
		for i, p := range m.Parts {
			parts[i] = p.Clone()
		}
		m.Parts = parts
	} else {
		m.Parts = nil
	}
	if len(m.ToolCalls) > 0 {
		calls := make([]ToolCall, len(m.ToolCalls))
		for i, tc := range m.ToolCalls {
			calls[i] = tc.Clone()
		}
		m.ToolCalls = calls
	} else {
		m.ToolCalls = nil
	}
	return m
}

// Usage contabiliza tokens e custo em microcentavos inteiros (sem float64).
type Usage struct {
	InputTokens    int64 `json:"input_tokens"`
	OutputTokens   int64 `json:"output_tokens"`
	TotalTokens    int64 `json:"total_tokens"`
	CostMicroCents int64 `json:"cost_micro_cents"`
}

// Add soma os contadores de uso de duas medicoes.
func (u Usage) Add(other Usage) Usage {
	return Usage{
		InputTokens:    u.InputTokens + other.InputTokens,
		OutputTokens:   u.OutputTokens + other.OutputTokens,
		TotalTokens:    u.TotalTokens + other.TotalTokens,
		CostMicroCents: u.CostMicroCents + other.CostMicroCents,
	}
}

// ChatRequest define os parametros de uma chamada de chat completion.
type ChatRequest struct {
	Model       string            `json:"model,omitempty"`
	Messages    []Message         `json:"messages"`
	Tools       []ToolDefinition  `json:"tools,omitempty"`
	Temperature *float64          `json:"temperature,omitempty"`
	MaxTokens   int               `json:"max_tokens,omitempty"`
	JSONSchema  json.RawMessage   `json:"json_schema,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// Clone retorna uma copia defensiva da requisicao de chat.
func (r ChatRequest) Clone() ChatRequest {
	if len(r.Messages) > 0 {
		msgs := make([]Message, len(r.Messages))
		for i, m := range r.Messages {
			msgs[i] = m.Clone()
		}
		r.Messages = msgs
	} else {
		r.Messages = nil
	}
	if len(r.Tools) > 0 {
		tools := make([]ToolDefinition, len(r.Tools))
		for i, t := range r.Tools {
			tools[i] = t.Clone()
		}
		r.Tools = tools
	} else {
		r.Tools = nil
	}
	if r.Temperature != nil {
		temp := *r.Temperature
		r.Temperature = &temp
	}
	r.JSONSchema = bytes.Clone(r.JSONSchema)
	r.Metadata = maps.Clone(r.Metadata)
	return r
}

// ChatResponse representa a resposta de uma chamada de chat completion.
type ChatResponse struct {
	ID           string  `json:"id,omitempty"`
	Model        string  `json:"model,omitempty"`
	Provider     string  `json:"provider,omitempty"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason,omitempty"`
	Usage        Usage   `json:"usage"`
}

// Clone retorna uma copia defensiva da resposta de chat.
func (r ChatResponse) Clone() ChatResponse {
	r.Message = r.Message.Clone()
	return r
}

// StreamChunk representa um fragmento incremental recebido em streaming.
type StreamChunk struct {
	Delta        string     `json:"delta,omitempty"`
	ToolCalls    []ToolCall `json:"tool_calls,omitempty"`
	FinishReason string     `json:"finish_reason,omitempty"`
	Usage        *Usage     `json:"usage,omitempty"`
	Err          error      `json:"-"`
}

// EmbedRequest define os parametros para geracao de embeddings.
type EmbedRequest struct {
	Model    string            `json:"model,omitempty"`
	Inputs   []string          `json:"inputs"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Clone retorna uma copia defensiva da requisicao de embeddings.
func (r EmbedRequest) Clone() EmbedRequest {
	r.Inputs = slices.Clone(r.Inputs)
	r.Metadata = maps.Clone(r.Metadata)
	return r
}

// EmbedResponse representa o resultado de uma geracao de embeddings.
type EmbedResponse struct {
	Model      string      `json:"model,omitempty"`
	Provider   string      `json:"provider,omitempty"`
	Embeddings [][]float32 `json:"embeddings"`
	Usage      Usage       `json:"usage"`
}

// Provider define o contrato base de um provedor de chat completion.
type Provider interface {
	Name() string
	Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)
}

// StreamProvider define o contrato opcional de streaming de respostas.
type StreamProvider interface {
	Stream(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)
}

// Embedder define o contrato para geracao de vetores de embedding.
type Embedder interface {
	Embed(ctx context.Context, req EmbedRequest) (EmbedResponse, error)
}

// redactedPlaceholder substitui qualquer segredo redigido em logs e erros.
const redactedPlaceholder = "[REDACTED]"

// Secret encapsula uma credencial sensivel (como API keys) e impede vazamento
// acidental em fmt, logs estruturados (slog) e serializacao JSON/texto.
type Secret string

// Value retorna o valor bruto do segredo para uso explicito em chamadas autenticadas.
func (s Secret) Value() string {
	return string(s)
}

// IsEmpty informa se o segredo esta vazio.
func (s Secret) IsEmpty() bool {
	return len(s) == 0
}

// String mascara o segredo ao ser formatado com fmt.
func (s Secret) String() string {
	if len(s) == 0 {
		return ""
	}
	return redactedPlaceholder
}

// GoString mascara o segredo ao ser formatado com %#v.
func (s Secret) GoString() string {
	if len(s) == 0 {
		return "ai.Secret()"
	}
	return "ai.Secret(" + redactedPlaceholder + ")"
}

// LogValue mascara o segredo ao ser registrado com log/slog.
func (s Secret) LogValue() slog.Value {
	return slog.StringValue(s.String())
}

// MarshalText impede vazamento ao serializar como texto.
func (s Secret) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

// MarshalJSON impede vazamento ao serializar em JSON.
func (s Secret) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

var commonSecretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._\-]{8,}`),
	regexp.MustCompile(`\bsk-[A-Za-z0-9._\-]{8,}`),
	regexp.MustCompile(`\bAIza[A-Za-z0-9_\-]{16,}`),
	regexp.MustCompile(`\bgsk_[A-Za-z0-9_\-]{8,}`),
	regexp.MustCompile(`\bxai-[A-Za-z0-9_\-]{8,}`),
}

// RedactSecrets substitui segredos explicitos e padroes comuns de chaves de API
// por [REDACTED].
func RedactSecrets(text string, secrets ...Secret) string {
	if text == "" {
		return ""
	}
	out := text
	for _, sec := range secrets {
		raw := sec.Value()
		if raw != "" {
			out = strings.ReplaceAll(out, raw, redactedPlaceholder)
		}
	}
	for _, re := range commonSecretPatterns {
		out = re.ReplaceAllStringFunc(out, func(match string) string {
			if strings.HasPrefix(strings.ToLower(match), "bearer ") {
				return "Bearer " + redactedPlaceholder
			}
			return redactedPlaceholder
		})
	}
	return out
}

// ProviderError representa um erro retornado por um provedor de IA, com redacao
// automatica de chaves e credenciais na mensagem formatada.
type ProviderError struct {
	Provider   string
	Model      string
	StatusCode int
	Code       string
	Message    string
	Retryable  bool
	Err        error
	secrets    []Secret
}

// NewProviderError cria um ProviderError redigindo imediatamente os segredos informados
// na mensagem e preservando a lista de segredos para redacao tambem no erro encadeado.
func NewProviderError(
	provider, model string,
	statusCode int,
	code, message string,
	err error,
	secrets ...Secret,
) *ProviderError {
	clonedSecrets := slices.Clone(secrets)
	return &ProviderError{
		Provider:   provider,
		Model:      model,
		StatusCode: statusCode,
		Code:       code,
		Message:    RedactSecrets(message, clonedSecrets...),
		Err:        err,
		secrets:    clonedSecrets,
	}
}

// WithSecrets adiciona segredos que devem ser redigidos na mensagem e na saida de Error().
func (e *ProviderError) WithSecrets(secrets ...Secret) *ProviderError {
	if e == nil {
		return nil
	}
	e.secrets = append(e.secrets, secrets...)
	e.Message = RedactSecrets(e.Message, e.secrets...)
	return e
}

// WithRetryable marca se o erro e elegivel para nova tentativa ou fallback.
func (e *ProviderError) WithRetryable(retryable bool) *ProviderError {
	if e == nil {
		return nil
	}
	e.Retryable = retryable
	return e
}

// Error retorna uma representacao textual segura do erro, sem vazar chaves.
func (e *ProviderError) Error() string {
	if e == nil {
		return "<nil>"
	}
	var parts []string
	if e.Provider != "" {
		parts = append(parts, "provider="+e.Provider)
	}
	if e.Model != "" {
		parts = append(parts, "model="+e.Model)
	}
	if e.StatusCode != 0 {
		parts = append(parts, fmt.Sprintf("status=%d", e.StatusCode))
	}
	if e.Code != "" {
		parts = append(parts, "code="+e.Code)
	}

	header := "ai"
	if len(parts) > 0 {
		header = "ai (" + strings.Join(parts, ", ") + ")"
	}

	msg := RedactSecrets(e.Message, e.secrets...)
	var detail string
	switch {
	case msg != "" && e.Err != nil:
		detail = msg + ": " + RedactSecrets(e.Err.Error(), e.secrets...)
	case msg != "":
		detail = msg
	case e.Err != nil:
		detail = RedactSecrets(e.Err.Error(), e.secrets...)
	default:
		detail = "provider error"
	}
	return header + ": " + detail
}

// Unwrap retorna o erro subjacente para compatibilidade com errors.Is e errors.As.
func (e *ProviderError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}
