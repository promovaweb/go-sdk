package prompts

import (
	"errors"
	"time"
)

// VersionStatus representa o estado do ciclo de vida de uma PromptVersion.
type VersionStatus string

const (
	// StatusDraft indica uma versão em rascunho, ainda não publicada.
	StatusDraft VersionStatus = "draft"
	// StatusPublished indica uma versão publicada e elegível para renderização.
	StatusPublished VersionStatus = "published"
	// StatusArchived indica uma versão arquivada.
	StatusArchived VersionStatus = "archived"
)

// Erros sentinela do pacote prompts.
var (
	ErrNotFound           = errors.New("prompts: recurso não encontrado")
	ErrAlreadyExists      = errors.New("prompts: recurso já existe")
	ErrInvalidInput       = errors.New("prompts: entrada inválida")
	ErrMissingVariable    = errors.New("prompts: variável obrigatória ausente")
	ErrNoPublishedVersion = errors.New("prompts: nenhuma versão publicada encontrada")
	ErrNilDB              = errors.New("prompts: banco de dados nil")
)

// VariableSpec descreve uma variável esperada em um PromptVersion.
type VariableSpec struct {
	Name         string `json:"name"`
	Description  string `json:"description,omitempty"`
	Required     bool   `json:"required,omitempty"`
	DefaultValue string `json:"default_value,omitempty"`
}

// PromptTemplate representa a identidade lógica de um template de prompt.
type PromptTemplate struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenant_id"`
	Slug          string    `json:"slug"`
	Name          string    `json:"name"`
	Description   string    `json:"description,omitempty"`
	ActiveVersion int       `json:"active_version,omitempty"`
	Tags          []string  `json:"tags,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// PromptVersion representa uma versão imutável de um PromptTemplate.
type PromptVersion struct {
	ID          string         `json:"id"`
	TenantID    string         `json:"tenant_id"`
	TemplateID  string         `json:"template_id"`
	Version     int            `json:"version"`
	Status      VersionStatus  `json:"status"`
	Body        string         `json:"body"`
	Variables   []VariableSpec `json:"variables,omitempty"`
	Changelog   string         `json:"changelog,omitempty"`
	CreatedBy   string         `json:"created_by,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	PublishedAt *time.Time     `json:"published_at,omitempty"`
}

// ExperimentVariant define uma variante em um experimento A/B ou canary.
type ExperimentVariant struct {
	Version int    `json:"version"`
	Weight  int    `json:"weight"`
	Label   string `json:"label,omitempty"`
}

// Experiment distribui tráfego entre versões publicadas de um template.
type Experiment struct {
	ID         string              `json:"id"`
	TenantID   string              `json:"tenant_id"`
	TemplateID string              `json:"template_id"`
	Name       string              `json:"name"`
	Active     bool                `json:"active"`
	Variants   []ExperimentVariant `json:"variants"`
	CreatedAt  time.Time           `json:"created_at"`
	UpdatedAt  time.Time           `json:"updated_at"`
}

// RenderResult contém o resultado da renderização de um prompt.
type RenderResult struct {
	Slug         string `json:"slug"`
	Version      int    `json:"version"`
	VariantLabel string `json:"variant_label,omitempty"`
	ExperimentID string `json:"experiment_id,omitempty"`
	Rendered     string `json:"rendered"`
}

// PlaybookStep representa um passo ordenado de um Playbook (SOP).
type PlaybookStep struct {
	Order       int    `json:"order"`
	Title       string `json:"title"`
	Instruction string `json:"instruction"`
	ToolHint    string `json:"tool_hint,omitempty"`
}

// Playbook representa um procedimento operacional padrão injetado sob demanda.
type Playbook struct {
	ID              string         `json:"id"`
	TenantID        string         `json:"tenant_id"`
	Slug            string         `json:"slug"`
	Name            string         `json:"name"`
	Description     string         `json:"description,omitempty"`
	Triggers        []string       `json:"triggers,omitempty"`
	Tags            []string       `json:"tags,omitempty"`
	Steps           []PlaybookStep `json:"steps,omitempty"`
	EscalationRules []string       `json:"escalation_rules,omitempty"`
	Active          bool           `json:"active"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

// ChannelRule define restrições e formatação específicas de um canal.
type ChannelRule struct {
	Channel     string   `json:"channel"`
	MaxChars    int      `json:"max_chars,omitempty"`
	Tone        string   `json:"tone,omitempty"`
	FormatHints []string `json:"format_hints,omitempty"`
}

// Persona define voz, idioma, tom e regras por canal de um agente.
type Persona struct {
	ID               string                 `json:"id"`
	TenantID         string                 `json:"tenant_id"`
	Slug             string                 `json:"slug"`
	Name             string                 `json:"name"`
	Voice            string                 `json:"voice,omitempty"`
	Language         string                 `json:"language,omitempty"`
	Tone             string                 `json:"tone,omitempty"`
	Guidelines       []string               `json:"guidelines,omitempty"`
	ForbiddenPhrases []string               `json:"forbidden_phrases,omitempty"`
	ChannelRules     map[string]ChannelRule `json:"channel_rules,omitempty"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
}
