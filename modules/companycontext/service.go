package companycontext

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// Nomes de eventos emitidos pelo serviço quando um EventBus está configurado.
const (
	EventProfileSaved       = "companycontext.profile.saved"
	EventPolicySaved        = "companycontext.policy.saved"
	EventPolicyDeleted      = "companycontext.policy.deleted"
	EventOwnershipSaved     = "companycontext.ownership.saved"
	EventOwnershipDeleted   = "companycontext.ownership.deleted"
	EventStandardReplySaved = "companycontext.reply.saved"
)

var placeholderPattern = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}`)

// Option configura o Service.
type Option func(*Service)

// WithEventBus registra um barramento de eventos para auditoria de mutações.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithClock substitui a fonte de tempo padrão (time.Now).
func WithClock(clock func() time.Time) Option {
	return func(s *Service) {
		if clock != nil {
			s.clock = clock
		}
	}
}

// Service orquestra perfil institucional, políticas, matriz de responsáveis,
// respostas padrão e compilação de contexto para agentes com isolamento multi-tenant.
type Service struct {
	store Store
	bus   *events.Bus
	clock func() time.Time
}

// NewService cria um Service sobre a Store informada.
func NewService(store Store, opts ...Option) *Service {
	s := &Service{
		store: store,
		clock: time.Now,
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

func (s *Service) emit(ctx context.Context, tenantID, name string, data map[string]any) {
	if s.bus == nil {
		return
	}
	payload := map[string]any{"tenant_id": tenantID}
	for k, v := range data {
		payload[k] = v
	}
	if actor, ok := identity.FromContext(ctx); ok && actor.ID != "" {
		payload["actor_id"] = actor.ID
	}
	_, _ = s.bus.Publish(ctx, name, payload, events.WithEventType(name))
}

// SaveProfile valida e persiste o perfil institucional do tenant atual.
func (s *Service) SaveProfile(ctx context.Context, p CompanyProfile) (CompanyProfile, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return CompanyProfile{}, err
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return CompanyProfile{}, fmt.Errorf("%w: profile name is required", ErrInvalidInput)
	}
	p.TenantID = t
	p.UpdatedAt = s.clock().UTC()
	if err := s.store.SaveProfile(ctx, p); err != nil {
		return CompanyProfile{}, err
	}
	s.emit(ctx, t, EventProfileSaved, map[string]any{"name": p.Name})
	return p, nil
}

// GetProfile retorna o perfil institucional do tenant atual.
func (s *Service) GetProfile(ctx context.Context) (CompanyProfile, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return CompanyProfile{}, err
	}
	return s.store.GetProfile(ctx, t)
}

// SavePolicy valida e persiste uma política de negócio no tenant atual.
func (s *Service) SavePolicy(ctx context.Context, p BusinessPolicy) (BusinessPolicy, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return BusinessPolicy{}, err
	}
	p.Title = strings.TrimSpace(p.Title)
	p.ContentMarkdown = strings.TrimSpace(p.ContentMarkdown)
	if p.Title == "" || p.ContentMarkdown == "" {
		return BusinessPolicy{}, fmt.Errorf("%w: policy title and content_markdown are required", ErrInvalidInput)
	}
	if p.Category == "" {
		p.Category = PolicyCustom
	}
	if !p.Category.Valid() {
		return BusinessPolicy{}, fmt.Errorf("%w: invalid policy category %q", ErrInvalidInput, p.Category)
	}
	now := s.clock().UTC()
	if strings.TrimSpace(p.ID) == "" {
		p.ID = newID("pol")
		p.CreatedAt = now
	} else if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.TenantID = t
	p.UpdatedAt = now
	if err := s.store.SavePolicy(ctx, p); err != nil {
		return BusinessPolicy{}, err
	}
	s.emit(ctx, t, EventPolicySaved, map[string]any{"policy_id": p.ID, "category": string(p.Category)})
	return p, nil
}

// GetPolicy retorna uma política pelo ID dentro do tenant atual.
func (s *Service) GetPolicy(ctx context.Context, id string) (BusinessPolicy, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return BusinessPolicy{}, err
	}
	if strings.TrimSpace(id) == "" {
		return BusinessPolicy{}, fmt.Errorf("%w: policy id is required", ErrInvalidInput)
	}
	return s.store.GetPolicy(ctx, t, id)
}

// ListPolicies lista políticas do tenant atual filtrando por categoria e status ativo.
func (s *Service) ListPolicies(ctx context.Context, category PolicyCategory, activeOnly bool) ([]BusinessPolicy, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if category != "" && !category.Valid() {
		return nil, fmt.Errorf("%w: invalid policy category %q", ErrInvalidInput, category)
	}
	return s.store.ListPolicies(ctx, t, category, activeOnly)
}

// DeletePolicy remove uma política do tenant atual.
func (s *Service) DeletePolicy(ctx context.Context, id string) error {
	t, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: policy id is required", ErrInvalidInput)
	}
	if err := s.store.DeletePolicy(ctx, t, id); err != nil {
		return err
	}
	s.emit(ctx, t, EventPolicyDeleted, map[string]any{"policy_id": id})
	return nil
}

// SaveOwnershipRule valida e persiste uma regra da matriz de responsáveis.
func (s *Service) SaveOwnershipRule(ctx context.Context, r OwnershipRule) (OwnershipRule, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return OwnershipRule{}, err
	}
	r.Topic = strings.TrimSpace(r.Topic)
	r.OwnerID = strings.TrimSpace(r.OwnerID)
	r.OwnerName = strings.TrimSpace(r.OwnerName)
	if r.Topic == "" || r.OwnerID == "" || r.OwnerName == "" {
		return OwnershipRule{}, fmt.Errorf("%w: topic, owner_id and owner_name are required", ErrInvalidInput)
	}
	if !r.OwnerType.Valid() {
		return OwnershipRule{}, fmt.Errorf("%w: invalid owner_type %q", ErrInvalidInput, r.OwnerType)
	}
	now := s.clock().UTC()
	if strings.TrimSpace(r.ID) == "" {
		r.ID = newID("own")
		r.CreatedAt = now
	} else if r.CreatedAt.IsZero() {
		r.CreatedAt = now
	}
	r.TenantID = t
	r.UpdatedAt = now
	if err := s.store.SaveOwnershipRule(ctx, r); err != nil {
		return OwnershipRule{}, err
	}
	s.emit(ctx, t, EventOwnershipSaved, map[string]any{"rule_id": r.ID, "topic": r.Topic})
	return r, nil
}

// ListOwnershipRules lista regras de responsabilidade do tenant atual.
func (s *Service) ListOwnershipRules(ctx context.Context, activeOnly bool) ([]OwnershipRule, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListOwnershipRules(ctx, t, activeOnly)
}

// DeleteOwnershipRule remove uma regra de responsabilidade do tenant atual.
func (s *Service) DeleteOwnershipRule(ctx context.Context, id string) error {
	t, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: rule id is required", ErrInvalidInput)
	}
	if err := s.store.DeleteOwnershipRule(ctx, t, id); err != nil {
		return err
	}
	s.emit(ctx, t, EventOwnershipDeleted, map[string]any{"rule_id": id})
	return nil
}

// ResolveOwner analisa o texto informado e retorna a regra ativa com maior pontuação
// de palavras-chave (desempatando por Priority e depois por ordem alfabética de Topic).
func (s *Service) ResolveOwner(ctx context.Context, text string) (*OwnershipRule, bool, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return nil, false, err
	}
	normalized := strings.ToLower(strings.TrimSpace(text))
	if normalized == "" {
		return nil, false, nil
	}
	rules, err := s.store.ListOwnershipRules(ctx, t, true)
	if err != nil {
		return nil, false, err
	}
	var best *OwnershipRule
	bestMatches := 0
	bestPriority := 0

	for i := range rules {
		r := rules[i]
		matches := 0
		for _, kw := range r.Keywords {
			k := strings.ToLower(strings.TrimSpace(kw))
			if k != "" && strings.Contains(normalized, k) {
				matches++
			}
		}
		if matches == 0 {
			continue
		}
		if best == nil || matches > bestMatches || (matches == bestMatches && r.Priority > bestPriority) {
			cp := r
			cp.Keywords = cloneStrings(r.Keywords)
			best = &cp
			bestMatches = matches
			bestPriority = r.Priority
		}
	}
	if best == nil {
		return nil, false, nil
	}
	return best, true, nil
}

// SaveStandardReply valida e persiste um modelo de resposta padrão.
func (s *Service) SaveStandardReply(ctx context.Context, r StandardReply) (StandardReply, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return StandardReply{}, err
	}
	r.Slug = strings.TrimSpace(r.Slug)
	r.Title = strings.TrimSpace(r.Title)
	r.TemplateBody = strings.TrimSpace(r.TemplateBody)
	if r.Slug == "" || r.Title == "" || r.TemplateBody == "" {
		return StandardReply{}, fmt.Errorf("%w: slug, title and template_body are required", ErrInvalidInput)
	}
	if r.Category == "" {
		r.Category = PolicyCustom
	}
	if !r.Category.Valid() {
		return StandardReply{}, fmt.Errorf("%w: invalid category %q", ErrInvalidInput, r.Category)
	}
	r.Channel = strings.ToLower(strings.TrimSpace(r.Channel))
	if r.Channel == "" {
		r.Channel = ChannelAll
	}
	now := s.clock().UTC()
	if strings.TrimSpace(r.ID) == "" {
		r.ID = newID("rep")
		r.CreatedAt = now
	} else if r.CreatedAt.IsZero() {
		r.CreatedAt = now
	}
	r.TenantID = t
	r.UpdatedAt = now
	if err := s.store.SaveStandardReply(ctx, r); err != nil {
		return StandardReply{}, err
	}
	s.emit(ctx, t, EventStandardReplySaved, map[string]any{"reply_id": r.ID, "slug": r.Slug})
	return r, nil
}

// GetStandardReplyBySlug busca uma resposta padrão pelo slug no tenant atual.
func (s *Service) GetStandardReplyBySlug(ctx context.Context, slug string) (StandardReply, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return StandardReply{}, err
	}
	if strings.TrimSpace(slug) == "" {
		return StandardReply{}, fmt.Errorf("%w: slug is required", ErrInvalidInput)
	}
	return s.store.GetStandardReplyBySlug(ctx, t, slug)
}

// ListStandardReplies lista respostas padrão filtrando opcionalmente por canal e categoria.
func (s *Service) ListStandardReplies(ctx context.Context, channel string, category PolicyCategory) ([]StandardReply, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if category != "" && !category.Valid() {
		return nil, fmt.Errorf("%w: invalid category %q", ErrInvalidInput, category)
	}
	return s.store.ListStandardReplies(ctx, t, strings.ToLower(strings.TrimSpace(channel)), category)
}

// RenderStandardReply substitui placeholders {{chave}} no TemplateBody da resposta
// identificada por slug. Chaves ausentes em vars permanecem intactas para revisão humana.
func (s *Service) RenderStandardReply(ctx context.Context, slug string, vars map[string]string) (string, error) {
	reply, err := s.GetStandardReplyBySlug(ctx, slug)
	if err != nil {
		return "", err
	}
	if len(vars) == 0 {
		return reply.TemplateBody, nil
	}
	rendered := placeholderPattern.ReplaceAllStringFunc(reply.TemplateBody, func(match string) string {
		sub := placeholderPattern.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		if val, ok := vars[sub[1]]; ok {
			return val
		}
		return match
	})
	return rendered, nil
}

// BuildAgentContext compila perfil, tom de voz, regras de escrita, afirmações proibidas,
// políticas ativas filtradas e matriz de responsáveis em Markdown pronto para system prompt.
func (s *Service) BuildAgentContext(ctx context.Context, opts ContextOptions) (string, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return "", err
	}

	var b strings.Builder

	profile, err := s.store.GetProfile(ctx, t)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return "", err
	}
	if err == nil {
		b.WriteString("## Perfil da Empresa\n")
		fmt.Fprintf(&b, "- **Empresa:** %s\n", profile.Name)
		if profile.LegalName != "" {
			fmt.Fprintf(&b, "- **Razão social:** %s\n", profile.LegalName)
		}
		if profile.Segment != "" {
			fmt.Fprintf(&b, "- **Segmento:** %s\n", profile.Segment)
		}
		if profile.Description != "" {
			fmt.Fprintf(&b, "- **Sobre:** %s\n", profile.Description)
		}
		if profile.Website != "" {
			fmt.Fprintf(&b, "- **Site:** %s\n", profile.Website)
		}
		if profile.SupportEmail != "" {
			fmt.Fprintf(&b, "- **E-mail de suporte:** %s\n", profile.SupportEmail)
		}
		if profile.SupportPhone != "" {
			fmt.Fprintf(&b, "- **Telefone/WhatsApp:** %s\n", profile.SupportPhone)
		}
		if profile.BusinessHoursSummary != "" {
			fmt.Fprintf(&b, "- **Horário de atendimento:** %s\n", profile.BusinessHoursSummary)
		}
		if opts.Channel != "" {
			fmt.Fprintf(&b, "- **Canal atual:** %s\n", opts.Channel)
		}
		if profile.ToneOfVoice != "" {
			fmt.Fprintf(&b, "\n### Tom de Voz\n%s\n", profile.ToneOfVoice)
		}
		if len(profile.WritingRules) > 0 {
			b.WriteString("\n### Regras de Escrita\n")
			for _, rule := range profile.WritingRules {
				if r := strings.TrimSpace(rule); r != "" {
					fmt.Fprintf(&b, "- %s\n", r)
				}
			}
		}
		if len(profile.ForbiddenClaims) > 0 {
			b.WriteString("\n### Afirmações Proibidas\n")
			for _, claim := range profile.ForbiddenClaims {
				if c := strings.TrimSpace(claim); c != "" {
					fmt.Fprintf(&b, "- %s\n", c)
				}
			}
		}
	}

	policies, err := s.store.ListPolicies(ctx, t, "", true)
	if err != nil {
		return "", err
	}
	if len(opts.Categories) > 0 {
		allowed := make(map[PolicyCategory]bool, len(opts.Categories))
		for _, cat := range opts.Categories {
			allowed[cat] = true
		}
		filtered := make([]BusinessPolicy, 0, len(policies))
		for _, p := range policies {
			if allowed[p.Category] {
				filtered = append(filtered, p)
			}
		}
		policies = filtered
	}
	if len(policies) > 0 {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString("## Políticas e Regras de Negócio\n")
		for _, p := range policies {
			fmt.Fprintf(&b, "\n### [%s] %s\n%s\n", p.Category, p.Title, p.ContentMarkdown)
		}
	}

	if opts.IncludeOwnership {
		rules, err := s.store.ListOwnershipRules(ctx, t, true)
		if err != nil {
			return "", err
		}
		if len(rules) > 0 {
			if b.Len() > 0 {
				b.WriteByte('\n')
			}
			b.WriteString("## Matriz de Responsáveis\n")
			for _, r := range rules {
				fmt.Fprintf(&b, "- **%s:** %s (%s:%s)", r.Topic, r.OwnerName, r.OwnerType, r.OwnerID)
				if r.EscalationNote != "" {
					fmt.Fprintf(&b, " — %s", r.EscalationNote)
				}
				b.WriteByte('\n')
			}
		}
	}

	out := strings.TrimSpace(b.String())
	if opts.MaxChars > 0 && utf8.RuneCountInString(out) > opts.MaxChars {
		runes := []rune(out)
		if opts.MaxChars <= 3 {
			return string(runes[:opts.MaxChars]), nil
		}
		return string(runes[:opts.MaxChars-3]) + "...", nil
	}
	return out, nil
}
