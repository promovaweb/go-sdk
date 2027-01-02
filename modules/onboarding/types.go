package onboarding

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// Erros sentinela do módulo onboarding.
var (
	// ErrNotFound indica que o fluxo, wizard, etapa ou sessão solicitada não existe no tenant atual.
	ErrNotFound = errors.New("onboarding: record not found")
	// ErrInvalidInput indica entrada obrigatória ausente, inválida ou fora do domínio permitido.
	ErrInvalidInput = errors.New("onboarding: invalid input")
	// ErrNilDB indica que uma instância *sql.DB nula foi passada para NewSQLStore.
	ErrNilDB = errors.New("onboarding: nil sql.DB")
	// ErrStepNotSkippable indica tentativa de pular etapa obrigatória ou não pulável.
	ErrStepNotSkippable = errors.New("onboarding: step is not skippable")
	// ErrWizardIncomplete indica tentativa de concluir um wizard com etapas obrigatórias pendentes.
	ErrWizardIncomplete = errors.New("onboarding: wizard has incomplete steps")
	// ErrWizardNotActive indica operação de edição em uma sessão já concluída ou abandonada.
	ErrWizardNotActive = errors.New("onboarding: wizard session is not in progress")
	// ErrNoPreviousStep indica chamada de PreviousStep quando o wizard já está na primeira etapa.
	ErrNoPreviousStep = errors.New("onboarding: no previous step available")
)

// Tópicos de eventos publicados no runtime/events quando WithEventBus está configurado.
const (
	EventStepCompleted       = "onboarding.step.completed"
	EventFlowCompleted       = "onboarding.flow.completed"
	EventWizardStepSubmitted = "onboarding.wizard.step_submitted"
	EventWizardCompleted     = "onboarding.wizard.completed"
)

// SubjectKind classifica a entidade alvo do onboarding ou setup wizard.
type SubjectKind string

const (
	SubjectUser    SubjectKind = "user"
	SubjectAccount SubjectKind = "account"
	SubjectTenant  SubjectKind = "tenant"
	SubjectCustom  SubjectKind = "custom"
)

// Valid informa se o tipo de sujeito pertence ao domínio suportado.
func (k SubjectKind) Valid() bool {
	switch k {
	case SubjectUser, SubjectAccount, SubjectTenant, SubjectCustom:
		return true
	default:
		return false
	}
}

// Subject identifica polimorficamente quem realiza o onboarding ou setup wizard.
type Subject struct {
	Kind SubjectKind `json:"kind"`
	ID   string      `json:"id"`
}

// Valid informa se o Subject possui Kind válido e ID preenchido.
func (s Subject) Valid() bool {
	return s.Kind.Valid() && strings.TrimSpace(s.ID) != ""
}

func normalizeSubject(s Subject) Subject {
	return Subject{
		Kind: s.Kind,
		ID:   strings.TrimSpace(s.ID),
	}
}

// StepStatus representa o estado atual de uma etapa de onboarding.
type StepStatus string

const (
	StepStatusPending   StepStatus = "pending"
	StepStatusCompleted StepStatus = "completed"
	StepStatusSkipped   StepStatus = "skipped"
)

// RuleEvaluator avalia dinamicamente em tempo real se uma etapa foi cumprida pelo estado atual do sistema.
type RuleEvaluator func(ctx context.Context, subject Subject, attrs map[string]any) (bool, error)

// StepCondition determina se uma etapa é aplicável ao sujeito com base em seus atributos (ex.: plano, perfil).
type StepCondition func(subject Subject, attrs map[string]any) bool

// StepDef define declarativamente uma etapa dentro de um FlowDef.
type StepDef struct {
	Key         string        `json:"key"`
	Title       string        `json:"title"`
	Description string        `json:"description,omitempty"`
	Group       string        `json:"group,omitempty"`
	Weight      int64         `json:"weight"`
	Required    bool          `json:"required"`
	Order       int           `json:"order"`
	ActionURL   string        `json:"action_url,omitempty"`
	Condition   StepCondition `json:"-"`
	Evaluator   RuleEvaluator `json:"-"`
}

// FlowDef define um fluxo dinâmico de onboarding composto por etapas ordenadas e ponderadas.
type FlowDef struct {
	Key         string    `json:"key"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Steps       []StepDef `json:"steps"`
}

// StepState armazena o estado persistido de uma etapa acionada manualmente para um sujeito.
type StepState struct {
	TenantID  string         `json:"tenant_id"`
	FlowKey   string         `json:"flow_key"`
	Subject   Subject        `json:"subject"`
	StepKey   string         `json:"step_key"`
	Status    StepStatus     `json:"status"`
	ActorID   string         `json:"actor_id,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// FlowDismissal registra o momento em que o sujeito dispensou visualmente o checklist de um fluxo.
type FlowDismissal struct {
	TenantID    string    `json:"tenant_id"`
	FlowKey     string    `json:"flow_key"`
	Subject     Subject   `json:"subject"`
	ActorID     string    `json:"actor_id,omitempty"`
	DismissedAt time.Time `json:"dismissed_at"`
}

// StepProgress descreve o progresso calculado de uma etapa aplicável dentro de FlowProgress.
type StepProgress struct {
	Key          string     `json:"key"`
	Title        string     `json:"title"`
	Description  string     `json:"description,omitempty"`
	Group        string     `json:"group,omitempty"`
	Weight       int64      `json:"weight"`
	Required     bool       `json:"required"`
	Order        int        `json:"order"`
	ActionURL    string     `json:"action_url,omitempty"`
	Status       StepStatus `json:"status"`
	CompletedVia string     `json:"completed_via,omitempty"` // "manual", "rule"
	UpdatedAt    *time.Time `json:"updated_at,omitempty"`
}

// FlowProgress consolida o cálculo ponderado em tempo real de um fluxo para um sujeito.
type FlowProgress struct {
	FlowKey             string         `json:"flow_key"`
	Subject             Subject        `json:"subject"`
	Percent             int64          `json:"percent"`
	TotalWeight         int64          `json:"total_weight"`
	CompletedWeight     int64          `json:"completed_weight"`
	CompletedSteps      []StepProgress `json:"completed_steps"`
	PendingSteps        []StepProgress `json:"pending_steps"`
	SkippedSteps        []StepProgress `json:"skipped_steps"`
	NextRecommendedStep *StepProgress  `json:"next_recommended_step,omitempty"`
	IsComplete          bool           `json:"is_complete"`
	DismissedAt         *time.Time     `json:"dismissed_at,omitempty"`
}

// Estados possíveis de uma WizardSession.
const (
	WizardStatusInProgress = "in_progress"
	WizardStatusCompleted  = "completed"
	WizardStatusAbandoned  = "abandoned"
)

// Tipos de campos declarativos comuns em WizardField.
const (
	FieldTypeText        = "text"
	FieldTypeTextarea    = "textarea"
	FieldTypeNumber      = "number"
	FieldTypeBoolean     = "boolean"
	FieldTypeSelect      = "select"
	FieldTypeMultiSelect = "multiselect"
	FieldTypeSecret      = "secret"
)

// WizardFieldOption descreve uma opção selecionável em um WizardField do tipo select ou multiselect.
type WizardFieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// WizardField descreve um campo tipado de coleta de dados dentro de uma etapa do Setup Wizard.
type WizardField struct {
	Key          string              `json:"key"`
	Label        string              `json:"label"`
	Type         string              `json:"type"`
	Required     bool                `json:"required"`
	Placeholder  string              `json:"placeholder,omitempty"`
	HelpText     string              `json:"help_text,omitempty"`
	DefaultValue any                 `json:"default_value,omitempty"`
	Options      []WizardFieldOption `json:"options,omitempty"`
}

// WizardStepDef define uma etapa do Setup Wizard com campos, validação e ramificação condicional.
type WizardStepDef struct {
	Key         string                                                       `json:"key"`
	Title       string                                                       `json:"title"`
	Description string                                                       `json:"description,omitempty"`
	Fields      []WizardField                                                `json:"fields,omitempty"`
	Skippable   bool                                                         `json:"skippable"`
	Validator   func(ctx context.Context, stepAnswers, allAnswers map[string]any) error `json:"-"`
	NextStep    func(allAnswers map[string]any) string                       `json:"-"`
}

// WizardDef define um Setup Wizard completo com suas etapas e callback idempotente de conclusão.
type WizardDef struct {
	Key         string                                             `json:"key"`
	Title       string                                             `json:"title"`
	Description string                                             `json:"description,omitempty"`
	Steps       []WizardStepDef                                    `json:"steps"`
	OnComplete  func(ctx context.Context, session WizardSession) error `json:"-"`
}

// WizardSession representa a execução persistente de um Setup Wizard por um sujeito no tenant.
type WizardSession struct {
	ID             string         `json:"id"`
	TenantID       string         `json:"tenant_id"`
	WizardKey      string         `json:"wizard_key"`
	Subject        Subject        `json:"subject"`
	CurrentStepKey string         `json:"current_step_key"`
	CompletedSteps []string       `json:"completed_steps"`
	SkippedSteps   []string       `json:"skipped_steps"`
	Answers        map[string]any `json:"answers"`
	Status         string         `json:"status"`
	StartedAt      time.Time      `json:"started_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	CompletedAt    *time.Time     `json:"completed_at,omitempty"`
}

// WizardReviewStep agrupa os dados preenchidos de uma etapa na tela de revisão final do Wizard.
type WizardReviewStep struct {
	StepKey     string         `json:"step_key"`
	Title       string         `json:"title"`
	Description string         `json:"description,omitempty"`
	Status      string         `json:"status"` // "completed", "skipped", "pending"
	Answers     map[string]any `json:"answers"`
}

// WizardReviewSummary consolida o estado de todas as etapas percorridas antes de CompleteWizard.
type WizardReviewSummary struct {
	SessionID      string             `json:"session_id"`
	WizardKey      string             `json:"wizard_key"`
	WizardTitle    string             `json:"wizard_title"`
	Subject        Subject            `json:"subject"`
	Status         string             `json:"status"`
	CurrentStepKey string             `json:"current_step_key"`
	CanComplete    bool               `json:"can_complete"`
	Steps          []WizardReviewStep `json:"steps"`
	AllAnswers     map[string]any     `json:"all_answers"`
}

// Option configura o Service de onboarding.
type Option func(*Service)

// WithEventBus configura o barramento runtime/events para publicação de eventos de progresso e conclusão.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithClock substitui o relógio padrão (time.Now) para testes determinísticos.
func WithClock(clock func() time.Time) Option {
	return func(s *Service) {
		if clock != nil {
			s.clock = clock
		}
	}
}

// Service coordena fluxos dinâmicos de onboarding e sessões de Setup Wizard com isolamento multi-tenant.
type Service struct {
	store Store
	bus   *events.Bus
	clock func() time.Time

	mu      sync.RWMutex
	flows   map[string]FlowDef
	wizards map[string]WizardDef

	completeMu sync.Mutex
}

// NewService cria uma nova instância de Service sobre a Store informada.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store:   store,
		clock:   time.Now,
		flows:   make(map[string]FlowDef),
		wizards: make(map[string]WizardDef),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func newID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}

func actorIDFromContext(ctx context.Context) string {
	if actor, ok := identity.FromContext(ctx); ok {
		return strings.TrimSpace(actor.ID)
	}
	return ""
}

func (s *Service) emit(ctx context.Context, tenantID, topic string, data map[string]any) {
	if s.bus == nil {
		return
	}
	payload := map[string]any{
		"tenant_id": tenantID,
	}
	for k, v := range data {
		payload[k] = v
	}
	if actorID := actorIDFromContext(ctx); actorID != "" {
		if _, exists := payload["actor_id"]; !exists {
			payload["actor_id"] = actorID
		}
	}
	_, _ = s.bus.Publish(ctx, topic, payload, events.WithEventType(topic))
}

func cloneStrings(src []string) []string {
	if src == nil {
		return []string{}
	}
	dst := make([]string, len(src))
	copy(dst, src)
	return dst
}

func cloneMap(src map[string]any) map[string]any {
	if src == nil {
		return map[string]any{}
	}
	raw, err := json.Marshal(src)
	if err != nil {
		dst := make(map[string]any, len(src))
		for k, v := range src {
			dst[k] = v
		}
		return dst
	}
	var dst map[string]any
	if err := json.Unmarshal(raw, &dst); err != nil || dst == nil {
		dst = make(map[string]any, len(src))
		for k, v := range src {
			dst[k] = v
		}
	}
	return dst
}

func cloneSession(s WizardSession) WizardSession {
	cp := s
	cp.CompletedSteps = cloneStrings(s.CompletedSteps)
	cp.SkippedSteps = cloneStrings(s.SkippedSteps)
	cp.Answers = cloneMap(s.Answers)
	if s.CompletedAt != nil {
		t := *s.CompletedAt
		cp.CompletedAt = &t
	}
	return cp
}
