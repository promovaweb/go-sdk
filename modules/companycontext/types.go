package companycontext

import (
	"errors"
	"time"
)

// Erros sentinela do módulo companycontext.
var (
	// ErrNotFound indica que o registro solicitado não existe no tenant atual.
	ErrNotFound = errors.New("companycontext: record not found")
	// ErrInvalidInput indica entrada obrigatória ausente ou fora do domínio permitido.
	ErrInvalidInput = errors.New("companycontext: invalid input")
	// ErrNilDB indica que uma instância *sql.DB nula foi passada para NewSQLStore.
	ErrNilDB = errors.New("companycontext: nil sql.DB")
)

// PolicyCategory classifica uma política ou regra de negócio da empresa.
type PolicyCategory string

const (
	PolicyTrocaGarantia PolicyCategory = "troca_garantia"
	PolicyPagamento     PolicyCategory = "pagamento"
	PolicyEntrega       PolicyCategory = "entrega"
	PolicySuporte       PolicyCategory = "suporte"
	PolicyPrivacidade   PolicyCategory = "privacidade"
	PolicyComercial     PolicyCategory = "comercial"
	PolicyCustom        PolicyCategory = "custom"
)

// Valid informa se a categoria pertence ao conjunto suportado.
func (c PolicyCategory) Valid() bool {
	switch c {
	case PolicyTrocaGarantia, PolicyPagamento, PolicyEntrega,
		PolicySuporte, PolicyPrivacidade, PolicyComercial, PolicyCustom:
		return true
	default:
		return false
	}
}

// OwnerType define o tipo de responsável na matriz "quem cuida de quê".
type OwnerType string

const (
	OwnerUser    OwnerType = "user"
	OwnerTeam    OwnerType = "team"
	OwnerAgent   OwnerType = "agent"
	OwnerChannel OwnerType = "channel"
)

// Valid informa se o tipo de responsável é suportado.
func (o OwnerType) Valid() bool {
	switch o {
	case OwnerUser, OwnerTeam, OwnerAgent, OwnerChannel:
		return true
	default:
		return false
	}
}

// Canais suportados em respostas padrão.
const (
	ChannelAll      = "all"
	ChannelWhatsApp = "whatsapp"
	ChannelEmail    = "email"
	ChannelTicket   = "ticket"
)

// CompanyProfile representa o perfil institucional e as diretrizes de comunicação do tenant.
type CompanyProfile struct {
	TenantID             string    `json:"tenant_id"`
	Name                 string    `json:"name"`
	LegalName            string    `json:"legal_name,omitempty"`
	Segment              string    `json:"segment,omitempty"`
	Description          string    `json:"description,omitempty"`
	Website              string    `json:"website,omitempty"`
	SupportEmail         string    `json:"support_email,omitempty"`
	SupportPhone         string    `json:"support_phone,omitempty"`
	BusinessHoursSummary string    `json:"business_hours_summary,omitempty"`
	ToneOfVoice          string    `json:"tone_of_voice,omitempty"`
	WritingRules         []string  `json:"writing_rules,omitempty"`
	ForbiddenClaims      []string  `json:"forbidden_claims,omitempty"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// BusinessPolicy representa uma política ou regra de negócio da empresa.
type BusinessPolicy struct {
	ID              string         `json:"id"`
	TenantID        string         `json:"tenant_id"`
	Category        PolicyCategory `json:"category"`
	Title           string         `json:"title"`
	ContentMarkdown string         `json:"content_markdown"`
	Priority        int            `json:"priority"`
	Active          bool           `json:"active"`
	Tags            []string       `json:"tags,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

// OwnershipRule mapeia um tema e palavras-chave ao responsável correspondente.
type OwnershipRule struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	Topic          string    `json:"topic"`
	Keywords       []string  `json:"keywords,omitempty"`
	OwnerType      OwnerType `json:"owner_type"`
	OwnerID        string    `json:"owner_id"`
	OwnerName      string    `json:"owner_name"`
	EscalationNote string    `json:"escalation_note,omitempty"`
	Priority       int       `json:"priority"`
	Active         bool      `json:"active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// StandardReply representa um modelo reutilizável de resposta padrão com placeholders {{chave}}.
type StandardReply struct {
	ID           string         `json:"id"`
	TenantID     string         `json:"tenant_id"`
	Slug         string         `json:"slug"`
	Category     PolicyCategory `json:"category"`
	Title        string         `json:"title"`
	TemplateBody string         `json:"template_body"`
	Channel      string         `json:"channel"`
	Tags         []string       `json:"tags,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// ContextOptions configura a compilação do contexto institucional em BuildAgentContext.
type ContextOptions struct {
	// Channel filtra ou contextualiza o bloco compilado (ex.: "whatsapp", "email", "ticket").
	Channel string
	// Categories restringe as políticas incluídas. Vazio inclui todas as ativas.
	Categories []PolicyCategory
	// IncludeOwnership inclui a matriz de responsáveis no bloco compilado.
	IncludeOwnership bool
	// MaxChars limita o tamanho máximo em caracteres (runes) da saída. Zero ou negativo não trunca.
	MaxChars int
}

// cloneStrings retorna uma cópia rasa de um slice de strings, preservando nil.
func cloneStrings(src []string) []string {
	if src == nil {
		return nil
	}
	dst := make([]string, len(src))
	copy(dst, src)
	return dst
}
