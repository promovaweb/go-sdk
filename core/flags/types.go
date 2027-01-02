package flags

import (
	"context"
	"errors"
	"strings"
	"time"
)

// Erros sentinela do pacote flags.
var (
	// ErrNotFound indica que a flag solicitada não foi encontrada no tenant.
	ErrNotFound = errors.New("flags: flag not found")
	// ErrInvalidFlag indica que a definição da flag é inválida.
	ErrInvalidFlag = errors.New("flags: invalid flag definition")
	// ErrNilDB indica que um *sql.DB nulo foi fornecido para NewSQLStore.
	ErrNilDB = errors.New("flags: nil sql.DB")
)

// FlagKind define o tipo de valor retornado por uma feature flag.
type FlagKind string

const (
	// FlagKindBool representa flags booleanas (true/false).
	FlagKindBool FlagKind = "bool"
	// FlagKindString representa flags de texto.
	FlagKindString FlagKind = "string"
	// FlagKindInt64 representa flags numéricas inteiras.
	FlagKindInt64 FlagKind = "int64"
	// FlagKindJSON representa flags com payload JSON arbitrário.
	FlagKindJSON FlagKind = "json"
)

// Valid verifica se o FlagKind é um dos valores suportados.
func (k FlagKind) Valid() bool {
	switch k {
	case FlagKindBool, FlagKindString, FlagKindInt64, FlagKindJSON:
		return true
	default:
		return false
	}
}

// Operator define os operadores de comparação usados em condições de segmentação.
type Operator string

const (
	// OpEq verifica igualdade exata.
	OpEq Operator = "eq"
	// OpNeq verifica diferença.
	OpNeq Operator = "neq"
	// OpIn verifica pertinência a uma lista de valores.
	OpIn Operator = "in"
	// OpContains verifica se o atributo contém a substring Value.
	OpContains Operator = "contains"
	// OpGte verifica se o valor numérico do atributo é maior ou igual a Value.
	OpGte Operator = "gte"
	// OpLte verifica se o valor numérico do atributo é menor ou igual a Value.
	OpLte Operator = "lte"
)

// Valid verifica se o Operator é um dos valores suportados.
func (o Operator) Valid() bool {
	switch o {
	case OpEq, OpNeq, OpIn, OpContains, OpGte, OpLte:
		return true
	default:
		return false
	}
}

// EvalReason explica por que uma flag foi avaliada para um determinado valor.
type EvalReason string

const (
	// ReasonKillSwitch indica que a flag está globalmente desativada (Enabled == false).
	ReasonKillSwitch EvalReason = "kill_switch"
	// ReasonTenantOverride indica que um override explícito do tenant definiu o resultado.
	ReasonTenantOverride EvalReason = "tenant_override"
	// ReasonRuleMatch indica que uma regra de segmentação correspondeu ao contexto.
	ReasonRuleMatch EvalReason = "rule_match"
	// ReasonRollout indica que o bucketing determinístico SHA-256 decidiu o resultado.
	ReasonRollout EvalReason = "rollout"
	// ReasonBillingEntitlement indica que o EntitlementChecker negou o acesso à feature do plano.
	ReasonBillingEntitlement EvalReason = "billing_entitlement"
	// ReasonDefault indica que o valor padrão da flag foi retornado.
	ReasonDefault EvalReason = "default"
	// ReasonNotFound indica que a flag não foi encontrada (fail-closed).
	ReasonNotFound EvalReason = "not_found"
)

// Condition representa uma condição individual de uma regra de segmentação.
type Condition struct {
	Attribute string   `json:"attribute"`
	Operator  Operator `json:"operator"`
	Value     string   `json:"value,omitempty"`
	Values    []string `json:"values,omitempty"`
}

// TargetingRule representa uma regra de segmentação ordenada por Priority crescente.
type TargetingRule struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Priority   int         `json:"priority"`
	Conditions []Condition `json:"conditions"`
	ServeValue any         `json:"serve_value"`
	Enabled    bool        `json:"enabled"`
}

// Flag define uma feature flag multi-tenant com kill switch, overrides,
// regras de segmentação e rollout percentual determinístico.
type Flag struct {
	ID                 string           `json:"id"`
	TenantID           string           `json:"tenant_id"`
	Key                string           `json:"key"`
	Name               string           `json:"name"`
	Description        string           `json:"description,omitempty"`
	Kind               FlagKind         `json:"kind"`
	Enabled            bool             `json:"enabled"`
	DefaultValue       any              `json:"default_value"`
	RolloutPercent     int              `json:"rollout_percent"`
	EntitlementFeature string           `json:"entitlement_feature,omitempty"`
	Rules              []TargetingRule  `json:"rules,omitempty"`
	TenantOverrides    map[string]any   `json:"tenant_overrides,omitempty"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
}

// Validate valida os campos obrigatórios e limites da flag.
func (f Flag) Validate() error {
	if strings.TrimSpace(f.Key) == "" {
		return ErrInvalidFlag
	}
	if !f.Kind.Valid() {
		return ErrInvalidFlag
	}
	if f.RolloutPercent < 0 || f.RolloutPercent > 100 {
		return ErrInvalidFlag
	}
	for _, r := range f.Rules {
		if strings.TrimSpace(r.ID) == "" {
			return ErrInvalidFlag
		}
		for _, c := range r.Conditions {
			if strings.TrimSpace(c.Attribute) == "" || !c.Operator.Valid() {
				return ErrInvalidFlag
			}
		}
	}
	return nil
}

// EvalContext carrega os atributos do sujeito usados na avaliação da flag.
type EvalContext struct {
	SubjectID   string            `json:"subject_id,omitempty"`
	UserID      string            `json:"user_id,omitempty"`
	AccountID   string            `json:"account_id,omitempty"`
	Plan        string            `json:"plan,omitempty"`
	Role        string            `json:"role,omitempty"`
	Environment string            `json:"environment,omitempty"`
	Attributes  map[string]string `json:"attributes,omitempty"`
}

// EvalResult contém o resultado explicável da avaliação de uma flag.
type EvalResult struct {
	Key     string     `json:"key"`
	Value   any        `json:"value"`
	Enabled bool       `json:"enabled"`
	Reason  EvalReason `json:"reason"`
	RuleID  string     `json:"rule_id,omitempty"`
}

// EntitlementChecker é a função opcional que integra core/flags com
// modules/billing para validar se o sujeito/tenant possui direito à feature.
type EntitlementChecker func(ctx context.Context, feature string, evalCtx EvalContext) (bool, error)

// EventFlagsUpdated é o tópico publicado no runtime/events sempre que uma flag
// é criada, atualizada ou removida.
const EventFlagsUpdated = "flags.updated"

// UpdatedEvent é o payload publicado no evento flags.updated.
type UpdatedEvent struct {
	TenantID string `json:"tenant_id"`
	FlagKey  string `json:"flag_key"`
	Action   string `json:"action"` // "upsert" ou "delete"
	ActorID  string `json:"actor_id,omitempty"`
}
