package flags

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// ServiceOption configura opções opcionais do Service.
type ServiceOption func(*Service)

// WithEntitlementChecker configura a verificação opcional de entitlement de plano.
func WithEntitlementChecker(checker EntitlementChecker) ServiceOption {
	return func(s *Service) {
		s.entitlement = checker
	}
}

// WithEventBus configura o barramento runtime/events para publicar flags.updated.
func WithEventBus(bus *events.Bus) ServiceOption {
	return func(s *Service) {
		s.bus = bus
	}
}

// Service gerencia e avalia feature flags com isolamento multi-tenant fail-closed.
type Service struct {
	store       Store
	entitlement EntitlementChecker
	bus         *events.Bus
}

// NewService cria um Service sobre o Store informado.
func NewService(store Store, opts ...ServiceOption) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{store: store}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// UpsertFlag cria ou atualiza uma flag no tenant do contexto e publica flags.updated.
func (s *Service) UpsertFlag(ctx context.Context, flag Flag) error {
	tid, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	flag.TenantID = tid
	if flag.ID == "" {
		flag.ID = tid + ":" + flag.Key
	}
	if err := s.store.UpsertFlag(ctx, flag); err != nil {
		return err
	}
	s.publishUpdated(ctx, tid, flag.Key, "upsert")
	return nil
}

// DeleteFlag remove uma flag do tenant do contexto e publica flags.updated.
func (s *Service) DeleteFlag(ctx context.Context, key string) error {
	tid, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if err := s.store.DeleteFlag(ctx, tid, key); err != nil {
		return err
	}
	s.publishUpdated(ctx, tid, key, "delete")
	return nil
}

// GetFlag busca uma flag pelo seu Key no tenant do contexto.
func (s *Service) GetFlag(ctx context.Context, key string) (Flag, error) {
	tid, err := tenant.Require(ctx)
	if err != nil {
		return Flag{}, err
	}
	return s.store.GetFlag(ctx, tid, key)
}

// ListFlags lista todas as flags do tenant do contexto.
func (s *Service) ListFlags(ctx context.Context) ([]Flag, error) {
	tid, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListFlags(ctx, tid)
}

// Evaluate avalia uma flag de forma explicável e fail-closed.
func (s *Service) Evaluate(ctx context.Context, key string, evalCtx EvalContext) (EvalResult, error) {
	tid, err := tenant.Require(ctx)
	if err != nil {
		return EvalResult{Key: key, Value: false, Enabled: false, Reason: ReasonNotFound}, err
	}
	flag, err := s.store.GetFlag(ctx, tid, key)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return EvalResult{Key: key, Value: false, Enabled: false, Reason: ReasonNotFound}, nil
		}
		return EvalResult{Key: key, Value: false, Enabled: false, Reason: ReasonNotFound}, err
	}
	return s.evaluateFlag(ctx, tid, flag, evalCtx), nil
}

// IsEnabled é um atalho booleano fail-closed sobre Evaluate.
func (s *Service) IsEnabled(ctx context.Context, key string, evalCtx EvalContext) bool {
	res, err := s.Evaluate(ctx, key, evalCtx)
	if err != nil {
		return false
	}
	return res.Enabled
}

// StringValue retorna o valor string da flag ou fallback se não encontrada/incompatível.
func (s *Service) StringValue(ctx context.Context, key string, evalCtx EvalContext, fallback string) string {
	res, err := s.Evaluate(ctx, key, evalCtx)
	if err != nil || res.Reason == ReasonNotFound || !res.Enabled {
		return fallback
	}
	if str, ok := res.Value.(string); ok {
		return str
	}
	return fallback
}

// IntValue retorna o valor int64 da flag ou fallback se não encontrada/incompatível.
func (s *Service) IntValue(ctx context.Context, key string, evalCtx EvalContext, fallback int64) int64 {
	res, err := s.Evaluate(ctx, key, evalCtx)
	if err != nil || res.Reason == ReasonNotFound || !res.Enabled {
		return fallback
	}
	switch v := res.Value.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	default:
		return fallback
	}
}

// EvaluateAll avalia todas as flags do tenant atual e retorna um mapa pronto
// para hidratar o front-end (React, Inertia, Vue, Astro).
func (s *Service) EvaluateAll(ctx context.Context, evalCtx EvalContext) (map[string]EvalResult, error) {
	tid, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.store.ListFlags(ctx, tid)
	if err != nil {
		return nil, err
	}
	out := make(map[string]EvalResult, len(list))
	for _, f := range list {
		out[f.Key] = s.evaluateFlag(ctx, tid, f, evalCtx)
	}
	return out, nil
}

func (s *Service) evaluateFlag(ctx context.Context, tid string, f Flag, evalCtx EvalContext) EvalResult {
	// 1. Kill switch global.
	if !f.Enabled {
		return EvalResult{
			Key:     f.Key,
			Value:   false,
			Enabled: false,
			Reason:  ReasonKillSwitch,
		}
	}

	// 2. Override explícito por tenant.
	if val, ok := f.TenantOverrides[tid]; ok {
		return EvalResult{
			Key:     f.Key,
			Value:   val,
			Enabled: toBool(val),
			Reason:  ReasonTenantOverride,
		}
	}

	// 3. Ponte opcional com modules/billing (entitlement de plano).
	if f.EntitlementFeature != "" && s.entitlement != nil {
		allowed, err := s.entitlement(ctx, f.EntitlementFeature, evalCtx)
		if err != nil || !allowed {
			return EvalResult{
				Key:     f.Key,
				Value:   false,
				Enabled: false,
				Reason:  ReasonBillingEntitlement,
			}
		}
	}

	// 4. Regras de segmentação ordenadas por Priority crescente.
	if len(f.Rules) > 0 {
		rules := make([]TargetingRule, len(f.Rules))
		copy(rules, f.Rules)
		sort.SliceStable(rules, func(i, j int) bool {
			return rules[i].Priority < rules[j].Priority
		})
		for _, r := range rules {
			if !r.Enabled {
				continue
			}
			if matchesRule(r, evalCtx) {
				return EvalResult{
					Key:     f.Key,
					Value:   r.ServeValue,
					Enabled: toBool(r.ServeValue),
					Reason:  ReasonRuleMatch,
					RuleID:  r.ID,
				}
			}
		}
	}

	// 5. Rollout percentual determinístico (SHA-256 de flagKey + ":" + subjectID).
	if f.RolloutPercent > 0 && f.RolloutPercent < 100 {
		subject := evalCtx.SubjectID
		if subject == "" {
			subject = evalCtx.UserID
		}
		if subject == "" {
			subject = evalCtx.AccountID
		}
		inRollout := RolloutBucket(f.Key, subject) < f.RolloutPercent
		if inRollout {
			return EvalResult{
				Key:     f.Key,
				Value:   f.DefaultValue,
				Enabled: toBool(f.DefaultValue),
				Reason:  ReasonRollout,
			}
		}
		return EvalResult{
			Key:     f.Key,
			Value:   false,
			Enabled: false,
			Reason:  ReasonRollout,
		}
	}
	if f.RolloutPercent == 100 {
		return EvalResult{
			Key:     f.Key,
			Value:   f.DefaultValue,
			Enabled: toBool(f.DefaultValue),
			Reason:  ReasonRollout,
		}
	}

	// 6. Valor padrão da flag.
	return EvalResult{
		Key:     f.Key,
		Value:   f.DefaultValue,
		Enabled: toBool(f.DefaultValue),
		Reason:  ReasonDefault,
	}
}

// RolloutBucket calcula um bucket determinístico no intervalo [0, 99]
// usando SHA-256 de flagKey + ":" + subjectID.
func RolloutBucket(flagKey, subjectID string) int {
	sum := sha256.Sum256([]byte(flagKey + ":" + subjectID))
	val := binary.BigEndian.Uint32(sum[:4])
	return int(val % 100)
}

func matchesRule(r TargetingRule, evalCtx EvalContext) bool {
	if len(r.Conditions) == 0 {
		return false
	}
	for _, c := range r.Conditions {
		if !matchesCondition(c, evalCtx) {
			return false
		}
	}
	return true
}

func matchesCondition(c Condition, evalCtx EvalContext) bool {
	actual, ok := lookupAttribute(c.Attribute, evalCtx)
	if !ok {
		return false
	}
	switch c.Operator {
	case OpEq:
		return actual == c.Value
	case OpNeq:
		return actual != c.Value
	case OpIn:
		return slices.Contains(c.Values, actual)
	case OpContains:
		return strings.Contains(actual, c.Value)
	case OpGte:
		a, errA := strconv.ParseFloat(actual, 64)
		b, errB := strconv.ParseFloat(c.Value, 64)
		return errA == nil && errB == nil && a >= b
	case OpLte:
		a, errA := strconv.ParseFloat(actual, 64)
		b, errB := strconv.ParseFloat(c.Value, 64)
		return errA == nil && errB == nil && a <= b
	default:
		return false
	}
}

func lookupAttribute(attr string, evalCtx EvalContext) (string, bool) {
	switch attr {
	case "subject_id", "SubjectID":
		return evalCtx.SubjectID, evalCtx.SubjectID != ""
	case "user_id", "UserID":
		return evalCtx.UserID, evalCtx.UserID != ""
	case "account_id", "AccountID":
		return evalCtx.AccountID, evalCtx.AccountID != ""
	case "plan", "Plan":
		return evalCtx.Plan, evalCtx.Plan != ""
	case "role", "Role":
		return evalCtx.Role, evalCtx.Role != ""
	case "environment", "Environment":
		return evalCtx.Environment, evalCtx.Environment != ""
	default:
		if evalCtx.Attributes == nil {
			return "", false
		}
		v, ok := evalCtx.Attributes[attr]
		return v, ok
	}
}

func toBool(v any) bool {
	switch val := v.(type) {
	case bool:
		return val
	case string:
		return val != ""
	case int:
		return val != 0
	case int64:
		return val != 0
	case float64:
		return val != 0
	case nil:
		return false
	default:
		return true
	}
}

func (s *Service) publishUpdated(ctx context.Context, tid, key, action string) {
	if s.bus == nil {
		return
	}
	var actorID string
	if actor, ok := identity.FromContext(ctx); ok {
		actorID = actor.ID
	}
	payload := UpdatedEvent{
		TenantID: tid,
		FlagKey:  key,
		Action:   action,
		ActorID:  actorID,
	}
	_, _ = s.bus.Publish(ctx, EventFlagsUpdated, payload, events.WithEventType(EventFlagsUpdated))
}

// String retorna uma representação resumida de EvalResult.
func (r EvalResult) String() string {
	return fmt.Sprintf("flag=%s enabled=%v reason=%s rule=%s", r.Key, r.Enabled, r.Reason, r.RuleID)
}
