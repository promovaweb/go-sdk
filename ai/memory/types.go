package memory

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// Sentinela de erros retornados pelo pacote memory.
var (
	// ErrNotFound indica que o item de memoria ou correcao nao foi encontrado no tenant.
	ErrNotFound = errors.New("memory: not found")
	// ErrInvalidSubject indica que o sujeito possui tipo desconhecido ou ID vazio.
	ErrInvalidSubject = errors.New("memory: invalid subject")
	// ErrInvalidMemory indica que os dados do item de memoria ou correcao sao invalidos.
	ErrInvalidMemory = errors.New("memory: invalid memory item")
	// ErrNilDB indica que a conexao *sql.DB informada ao SQLStore e nula.
	ErrNilDB = errors.New("memory: sql db is nil")
)

// SubjectKind classifica a entidade proprietaria de uma memoria.
type SubjectKind string

const (
	// SubjectUser representa um usuario autenticado da aplicacao.
	SubjectUser SubjectKind = "user"
	// SubjectContact representa um contato ou lead de CRM/atendimento.
	SubjectContact SubjectKind = "contact"
	// SubjectCompany representa uma empresa ou organizacao.
	SubjectCompany SubjectKind = "company"
	// SubjectAccount representa uma conta de faturamento ou workspace.
	SubjectAccount SubjectKind = "account"
	// SubjectAgent representa o proprio agente de IA.
	SubjectAgent SubjectKind = "agent"
)

// Valid informa se o tipo de sujeito e reconhecido.
func (k SubjectKind) Valid() bool {
	switch k {
	case SubjectUser, SubjectContact, SubjectCompany, SubjectAccount, SubjectAgent:
		return true
	default:
		return false
	}
}

// Subject identifica de forma univoca o proprietario de um item de memoria.
type Subject struct {
	Kind SubjectKind `json:"kind"`
	ID   string      `json:"id"`
}

// Validate verifica se Kind e valido e ID nao e vazio.
func (s Subject) Validate() error {
	if !s.Kind.Valid() {
		return fmt.Errorf("%w: unknown kind %q", ErrInvalidSubject, s.Kind)
	}
	if strings.TrimSpace(s.ID) == "" {
		return fmt.Errorf("%w: id is required", ErrInvalidSubject)
	}
	return nil
}

// MemoryKind classifica a natureza de um item de memoria.
type MemoryKind string

const (
	// KindFact representa um fato objetivo sobre o sujeito.
	KindFact MemoryKind = "fact"
	// KindPreference representa uma preferencia declarada ou inferida.
	KindPreference MemoryKind = "preference"
	// KindEpisodic representa um resumo ou evento episodico relevante.
	KindEpisodic MemoryKind = "episodic"
	// KindCorrection representa um aprendizado derivado de correcao humana.
	KindCorrection MemoryKind = "correction"
)

// Valid informa se o tipo de memoria e reconhecido.
func (k MemoryKind) Valid() bool {
	switch k {
	case KindFact, KindPreference, KindEpisodic, KindCorrection:
		return true
	default:
		return false
	}
}

// MemoryItem representa um registro persistente de memoria multi-tenant.
type MemoryItem struct {
	ID              string            `json:"id"`
	TenantID        string            `json:"tenant_id"`
	SubjectKind     SubjectKind       `json:"subject_kind"`
	SubjectID       string            `json:"subject_id"`
	Kind            MemoryKind        `json:"kind"`
	Key             string            `json:"key,omitempty"`
	Content         string            `json:"content"`
	Confidence      float64           `json:"confidence"`
	SourceSessionID string            `json:"source_session_id,omitempty"`
	Tags            []string          `json:"tags,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
	ExpiresAt       *time.Time        `json:"expires_at,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// Subject retorna o Subject associado ao item.
func (m MemoryItem) Subject() Subject {
	return Subject{Kind: m.SubjectKind, ID: m.SubjectID}
}

// IsExpired informa se o item esta expirado em relacao ao instante ref.
func (m MemoryItem) IsExpired(ref time.Time) bool {
	if m.ExpiresAt == nil {
		return false
	}
	return !m.ExpiresAt.After(ref)
}

// Clone retorna uma copia profunda do MemoryItem.
func (m MemoryItem) Clone() MemoryItem {
	out := m
	out.Tags = slices.Clone(m.Tags)
	out.Metadata = maps.Clone(m.Metadata)
	if m.ExpiresAt != nil {
		t := m.ExpiresAt.UTC()
		out.ExpiresAt = &t
	}
	return out
}

// CorrectionRecord registra uma licao aprendida quando um humano corrige um agente.
type CorrectionRecord struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	AgentID         string    `json:"agent_id"`
	Input           string    `json:"input"`
	WrongOutput     string    `json:"wrong_output"`
	CorrectedOutput string    `json:"corrected_output"`
	Rule            string    `json:"rule"`
	CreatedAt       time.Time `json:"created_at"`
}

// RecallFilter define criterios de busca e filtragem de itens de memoria.
type RecallFilter struct {
	Subject        *Subject     `json:"subject,omitempty"`
	Kinds          []MemoryKind `json:"kinds,omitempty"`
	Tags           []string     `json:"tags,omitempty"`
	Query          string       `json:"query,omitempty"`
	IncludeExpired bool         `json:"include_expired,omitempty"`
	Limit          int          `json:"limit,omitempty"`
}
