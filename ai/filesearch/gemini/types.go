// Package gemini fornece um cliente e camada de persistência de metadados
// para a Gemini File Search API (RAG/busca vetorial gerenciada), com isolamento
// multi-tenant fail-closed via core/tenant e zero dependências externas.
package gemini

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"strings"
	"time"
)

const (
	// DefaultBaseURL é o endpoint padrão da Gemini API.
	DefaultBaseURL = "https://generativelanguage.googleapis.com"
	// DefaultModel é o modelo padrão utilizado em consultas File Search.
	DefaultModel = "gemini-2.5-flash"
	// DefaultMIMEType é o tipo MIME padrão quando não informado no upload.
	DefaultMIMEType = "application/octet-stream"
)

// DocumentStatus representa o estado de um documento indexado no File Search.
type DocumentStatus string

const (
	StatusPending DocumentStatus = "pending"
	StatusActive  DocumentStatus = "active"
	StatusFailed  DocumentStatus = "failed"
	StatusDeleted DocumentStatus = "deleted"
)

var (
	// ErrEmptyAPIKey indica que Config.APIKey não foi informada.
	ErrEmptyAPIKey = errors.New("gemini filesearch: api key is required")
	// ErrNilStore indica que nenhum MetadataStore foi fornecido.
	ErrNilStore = errors.New("gemini filesearch: metadata store is required")
	// ErrNotFound indica que o documento não foi encontrado para o tenant atual.
	ErrNotFound = errors.New("gemini filesearch: document not found")
	// ErrInvalidRequest indica parâmetros inválidos em uma operação.
	ErrInvalidRequest = errors.New("gemini filesearch: invalid request")
	// ErrNoStores indica que nenhum File Search Store foi informado ou encontrado para o tenant.
	ErrNoStores = errors.New("gemini filesearch: no file search stores available for tenant")
)

// Document representa os metadados locais de um documento enviado ao Gemini File Search.
type Document struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	StoreName      string            `json:"store_name"`
	RemoteFileName string            `json:"remote_file_name"`
	DisplayName    string            `json:"display_name"`
	MIMEType       string            `json:"mime_type"`
	SizeBytes      int64             `json:"size_bytes"`
	SHA256         string            `json:"sha256"`
	Status         DocumentStatus    `json:"status"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

// Clone retorna uma cópia profunda segura para uso concorrente.
func (d Document) Clone() Document {
	cp := d
	if d.Metadata != nil {
		cp.Metadata = maps.Clone(d.Metadata)
	}
	return cp
}

// ListFilter define filtros para consulta no MetadataStore.
type ListFilter struct {
	StoreName string
	Status    DocumentStatus
	SHA256    string
	Limit     int
	Offset    int
}

// Store representa um File Search Store remoto na Gemini API.
type Store struct {
	Name        string    `json:"name"`
	DisplayName string    `json:"displayName,omitempty"`
	CreateTime  time.Time `json:"createTime,omitempty"`
	UpdateTime  time.Time `json:"updateTime,omitempty"`
}

// UploadRequest define os parâmetros de envio de um documento para um File Search Store.
type UploadRequest struct {
	// ID opcional do documento local. Se vazio, um identificador aleatório é gerado.
	ID string
	// StoreName é o nome do store (ex.: "fileSearchStores/abc123").
	StoreName string
	// DisplayName é o nome legível do documento.
	DisplayName string
	// MIMEType é o tipo MIME do conteúdo (padrão application/octet-stream).
	MIMEType string
	// Content fornece os bytes do arquivo. Se nil, Data será usado.
	Content io.Reader
	// Data fornece os bytes diretamente quando Content é nil.
	Data []byte
	// Metadata são pares chave-valor persistidos localmente e enviados como metadados customizados.
	Metadata map[string]string
}

// UploadResult representa o resultado de UploadDocument.
type UploadResult struct {
	Document     Document
	Deduplicated bool
}

// QueryRequest define os parâmetros de uma consulta RAG via File Search.
type QueryRequest struct {
	// Model opcional; usa Config.DefaultModel quando vazio.
	Model string
	// Prompt é a pergunta ou instrução principal do usuário.
	Prompt string
	// SystemInstruction opcional para orientar o comportamento do modelo.
	SystemInstruction string
	// StoreNames lista os File Search Stores consultados. Se vazio, resolve os stores ativos do tenant no MetadataStore.
	StoreNames []string
	// MetadataFilter filtro opcional de metadados aceito pela tool file_search.
	MetadataFilter string
	// Temperature opcional para geração.
	Temperature *float64
	// MaxOutputTokens opcional para limitar tokens de saída.
	MaxOutputTokens int
}

// Citation representa um trecho de fundamentação (grounding chunk) retornado pelo File Search.
type Citation struct {
	Title        string  `json:"title,omitempty"`
	URI          string  `json:"uri,omitempty"`
	Text         string  `json:"text,omitempty"`
	StoreName    string  `json:"store_name,omitempty"`
	DocumentName string  `json:"document_name,omitempty"`
	Confidence   float64 `json:"confidence,omitempty"`
}

// Usage contabiliza tokens reportados pela Gemini API em inteiros.
type Usage struct {
	PromptTokens     int64 `json:"prompt_tokens"`
	CandidatesTokens int64 `json:"candidates_tokens"`
	TotalTokens      int64 `json:"total_tokens"`
}

// QueryResponse contém o texto gerado, citações de grounding e contabilidade de uso.
type QueryResponse struct {
	Text      string     `json:"text"`
	Model     string     `json:"model"`
	Citations []Citation `json:"citations,omitempty"`
	Usage     Usage      `json:"usage"`
}

// APIError representa uma falha HTTP ou de transporte da Gemini API com redação automática da APIKey.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	Err        error
}

// Error implementa a interface error.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	var b strings.Builder
	b.WriteString("gemini filesearch api error")
	if e.StatusCode > 0 {
		fmt.Fprintf(&b, " (status %d", e.StatusCode)
		if e.Code != "" {
			fmt.Fprintf(&b, ", code %s", e.Code)
		}
		b.WriteByte(')')
	}
	if e.Message != "" {
		b.WriteString(": ")
		b.WriteString(e.Message)
	} else if e.Err != nil {
		b.WriteString(": ")
		b.WriteString(e.Err.Error())
	}
	return b.String()
}

// Unwrap retorna o erro subjacente.
func (e *APIError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// Retryable indica se o erro é potencialmente transitório (HTTP 429 ou 5xx).
func (e *APIError) Retryable() bool {
	if e == nil {
		return false
	}
	return e.StatusCode == 429 || (e.StatusCode >= 500 && e.StatusCode <= 599)
}

func newAPIError(statusCode int, code, message, apiKey string, err error) *APIError {
	redactedMsg := redactSecret(message, apiKey)
	var wrapped error
	if err != nil {
		redactedErr := redactSecret(err.Error(), apiKey)
		if redactedErr != err.Error() {
			wrapped = errors.New(redactedErr)
		} else {
			wrapped = err
		}
	}
	return &APIError{
		StatusCode: statusCode,
		Code:       redactSecret(code, apiKey),
		Message:    redactedMsg,
		Err:        wrapped,
	}
}

func redactSecret(text, secret string) string {
	if text == "" || secret == "" {
		return text
	}
	return strings.ReplaceAll(text, secret, "[REDACTED]")
}

func normalizeStoreName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimPrefix(name, "/")
	if name == "" {
		return ""
	}
	if !strings.HasPrefix(name, "fileSearchStores/") {
		return "fileSearchStores/" + name
	}
	return name
}
