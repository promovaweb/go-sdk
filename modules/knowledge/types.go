package knowledge

import (
	"context"
	"errors"
	"io"
	"maps"
	"slices"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
)

// Visibility define o nível de acesso exigido para consultar uma KnowledgeBase.
type Visibility string

const (
	// VisibilityPublic permite consultas por qualquer ator, inclusive anônimo.
	VisibilityPublic Visibility = "public"
	// VisibilityAccount restringe consultas a atores autenticados vinculados à conta.
	VisibilityAccount Visibility = "account"
	// VisibilityInternal restringe consultas a atores autenticados do tenant (e AllowedRoles, se definidos).
	VisibilityInternal Visibility = "internal"
	// VisibilityRestricted exige ator autenticado com papel em AllowedRoles ou aprovação do AccessChecker.
	VisibilityRestricted Visibility = "restricted"
)

// Valid informa se o valor de Visibility é suportado.
func (v Visibility) Valid() bool {
	switch v {
	case VisibilityPublic, VisibilityAccount, VisibilityInternal, VisibilityRestricted:
		return true
	default:
		return false
	}
}

// DocumentStatus indica o estado de indexação de um documento.
type DocumentStatus string

const (
	StatusPending DocumentStatus = "pending"
	StatusIndexed DocumentStatus = "indexed"
	StatusFailed  DocumentStatus = "failed"
)

var (
	// ErrNotFound indica que o recurso solicitado não existe no namespace do tenant.
	ErrNotFound = errors.New("knowledge: not found")
	// ErrInvalidInput indica parâmetros inválidos ou ausentes.
	ErrInvalidInput = errors.New("knowledge: invalid input")
	// ErrAccessDenied indica que o ator não possui permissão para acessar a base solicitada.
	ErrAccessDenied = errors.New("knowledge: access denied")
	// ErrBaseInactive indica tentativa de operação em uma base inativa.
	ErrBaseInactive = errors.New("knowledge: knowledge base is inactive")
	// ErrNoAccessibleBases indica que não há bases ativas acessíveis para a consulta.
	ErrNoAccessibleBases = errors.New("knowledge: no accessible knowledge bases")
	// ErrNilDB indica que um *sql.DB nulo foi passado ao construtor de SQLStore.
	ErrNilDB = errors.New("knowledge: sql.DB is required")
	// ErrNilBackend indica que um SearchBackend nulo foi passado ao construtor de Service.
	ErrNilBackend = errors.New("knowledge: search backend is required")
)

// KnowledgeBase representa uma coleção isolada de documentos indexados para RAG.
type KnowledgeBase struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenant_id"`
	Name            string     `json:"name"`
	Description     string     `json:"description,omitempty"`
	Visibility      Visibility `json:"visibility"`
	AccountID       string     `json:"account_id,omitempty"`
	AllowedRoles    []string   `json:"allowed_roles,omitempty"`
	ExternalStoreID string     `json:"external_store_id"`
	DocumentCount   int        `json:"document_count"`
	Active          bool       `json:"active"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// Clone retorna uma cópia profunda segura para uso concorrente.
func (b KnowledgeBase) Clone() KnowledgeBase {
	cp := b
	cp.AllowedRoles = slices.Clone(b.AllowedRoles)
	return cp
}

// Document representa um documento enviado e indexado em uma KnowledgeBase.
type Document struct {
	ID            string            `json:"id"`
	TenantID      string            `json:"tenant_id"`
	BaseID        string            `json:"base_id"`
	ExternalDocID string            `json:"external_doc_id"`
	Title         string            `json:"title"`
	Filename      string            `json:"filename"`
	MIMEType      string            `json:"mime_type"`
	SHA256        string            `json:"sha256"`
	ByteSize      int64             `json:"byte_size"`
	Version       int               `json:"version"`
	Status        DocumentStatus    `json:"status"`
	Tags          []string          `json:"tags,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	UploadedBy    string            `json:"uploaded_by,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

// Clone retorna uma cópia profunda segura para uso concorrente.
func (d Document) Clone() Document {
	cp := d
	cp.Tags = slices.Clone(d.Tags)
	cp.Metadata = maps.Clone(d.Metadata)
	return cp
}

// Citation representa um trecho de fundamentação retornado por uma consulta RAG.
type Citation struct {
	DocumentID string  `json:"document_id,omitempty"`
	Title      string  `json:"title,omitempty"`
	Snippet    string  `json:"snippet,omitempty"`
	Score      float64 `json:"score,omitempty"`
}

// QueryRequest define os parâmetros de uma consulta sobre uma ou mais bases.
type QueryRequest struct {
	BaseIDs  []string `json:"base_ids,omitempty"`
	Question string   `json:"question"`
	AgentID  string   `json:"agent_id,omitempty"`
	TopK     int      `json:"top_k,omitempty"`
}

// QueryResult contém a resposta sintetizada, citações e métricas de consumo.
type QueryResult struct {
	QueryLogID     string     `json:"query_log_id"`
	Answer         string     `json:"answer"`
	Citations      []Citation `json:"citations,omitempty"`
	TokensUsed     int64      `json:"tokens_used"`
	LatencyMs      int64      `json:"latency_ms"`
	CostMicroCents int64      `json:"cost_micro_cents"`
}

// QueryLog registra uma consulta executada, seu custo e feedback de utilidade.
type QueryLog struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"tenant_id"`
	BaseID         string     `json:"base_id"`
	ActorID        string     `json:"actor_id,omitempty"`
	AgentID        string     `json:"agent_id,omitempty"`
	Question       string     `json:"question"`
	Answer         string     `json:"answer"`
	Citations      []Citation `json:"citations,omitempty"`
	TokensUsed     int64      `json:"tokens_used"`
	LatencyMs      int64      `json:"latency_ms"`
	CostMicroCents int64      `json:"cost_micro_cents"`
	Helpful        *bool      `json:"helpful,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// Clone retorna uma cópia profunda segura para uso concorrente.
func (l QueryLog) Clone() QueryLog {
	cp := l
	cp.Citations = slices.Clone(l.Citations)
	if l.Helpful != nil {
		v := *l.Helpful
		cp.Helpful = &v
	}
	return cp
}

// UsageStats agrega métricas de consumo e qualidade das consultas do tenant.
type UsageStats struct {
	TotalQueries        int64            `json:"total_queries"`
	TotalTokens         int64            `json:"total_tokens"`
	TotalCostMicroCents int64            `json:"total_cost_micro_cents"`
	AvgLatencyMs        int64            `json:"avg_latency_ms"`
	HelpfulCount        int64            `json:"helpful_count"`
	UnhelpfulCount      int64            `json:"unhelpful_count"`
	ByBase              map[string]int64 `json:"by_base,omitempty"`
	ByAgent             map[string]int64 `json:"by_agent,omitempty"`
}

// AccessCheckerFunc permite plugar uma política customizada de autorização por base.
// Retornar erro nega o acesso à base.
type AccessCheckerFunc func(ctx context.Context, actor identity.Actor, base KnowledgeBase) error

// UsageRecorderFunc permite plugar contabilização externa de consumo (ex.: modules/billing).
type UsageRecorderFunc func(ctx context.Context, log QueryLog) error

// CreateBaseInput define os parâmetros para criação de uma KnowledgeBase.
type CreateBaseInput struct {
	ID           string     `json:"id,omitempty"`
	Name         string     `json:"name"`
	Description  string     `json:"description,omitempty"`
	Visibility   Visibility `json:"visibility,omitempty"`
	AccountID    string     `json:"account_id,omitempty"`
	AllowedRoles []string   `json:"allowed_roles,omitempty"`
}

// BaseFilter filtra a listagem de bases de conhecimento.
type BaseFilter struct {
	Visibility Visibility
	AccountID  string
	ActiveOnly bool
	Limit      int
	Offset     int
}

// UploadDocumentInput define os parâmetros para envio e indexação de um documento.
type UploadDocumentInput struct {
	ID       string            `json:"id,omitempty"`
	BaseID   string            `json:"base_id"`
	Title    string            `json:"title,omitempty"`
	Filename string            `json:"filename"`
	MIMEType string            `json:"mime_type,omitempty"`
	Content  io.Reader         `json:"-"`
	Data     []byte            `json:"-"`
	Tags     []string          `json:"tags,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// DocumentFilter filtra a listagem de documentos de uma base.
type DocumentFilter struct {
	Status DocumentStatus
	Tag    string
	Limit  int
	Offset int
}

// QueryLogFilter filtra a listagem de logs de consulta.
type QueryLogFilter struct {
	BaseID  string
	ActorID string
	AgentID string
	Since   time.Time
	Until   time.Time
	Limit   int
	Offset  int
}
