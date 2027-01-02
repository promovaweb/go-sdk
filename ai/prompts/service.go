package prompts

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// Option configura o Service.
type Option func(*Service)

// WithClock substitui o relógio utilizado pelo Service.
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.now = fn
		}
	}
}

// WithIDGenerator substitui o gerador de IDs utilizado pelo Service.
func WithIDGenerator(fn func() string) Option {
	return func(s *Service) {
		if fn != nil {
			s.newID = fn
		}
	}
}

// Service orquestra templates versionados, experimentos A/B, playbooks e
// personas com isolamento multi-tenant fail-closed.
type Service struct {
	store Store
	now   func() time.Time
	newID func() string
}

// NewService cria um Service sobre a Store informada.
func NewService(store Store, opts ...Option) *Service {
	s := &Service{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
		newID: defaultID,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func defaultID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return "prm_" + hex.EncodeToString(b[:])
}

func (s *Service) requireTenant(ctx context.Context) (string, error) {
	return tenant.Require(ctx)
}

// CreateTemplate cria um novo PromptTemplate no tenant do contexto.
func (s *Service) CreateTemplate(ctx context.Context, tpl PromptTemplate) (PromptTemplate, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return PromptTemplate{}, err
	}
	tpl.Slug = strings.TrimSpace(tpl.Slug)
	tpl.Name = strings.TrimSpace(tpl.Name)
	if tpl.Slug == "" || tpl.Name == "" {
		return PromptTemplate{}, fmt.Errorf("%w: slug e name são obrigatórios", ErrInvalidInput)
	}
	if tpl.ID == "" {
		tpl.ID = s.newID()
	}
	now := s.now()
	tpl.TenantID = tid
	tpl.CreatedAt = now
	tpl.UpdatedAt = now
	if err := s.store.CreateTemplate(ctx, tpl); err != nil {
		return PromptTemplate{}, err
	}
	return tpl, nil
}

// GetTemplate busca um template pelo ID no tenant do contexto.
func (s *Service) GetTemplate(ctx context.Context, id string) (PromptTemplate, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return PromptTemplate{}, err
	}
	return s.store.GetTemplate(ctx, tid, id)
}

// GetTemplateBySlug busca um template pelo slug no tenant do contexto.
func (s *Service) GetTemplateBySlug(ctx context.Context, slug string) (PromptTemplate, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return PromptTemplate{}, err
	}
	return s.store.GetTemplateBySlug(ctx, tid, slug)
}

// ListTemplates lista todos os templates do tenant do contexto.
func (s *Service) ListTemplates(ctx context.Context) ([]PromptTemplate, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListTemplates(ctx, tid)
}

// CreateVersion cria uma nova versão em draft auto-incrementando Version por template.
func (s *Service) CreateVersion(ctx context.Context, templateID string, ver PromptVersion) (PromptVersion, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return PromptVersion{}, err
	}
	if strings.TrimSpace(templateID) == "" || strings.TrimSpace(ver.Body) == "" {
		return PromptVersion{}, fmt.Errorf("%w: template_id e body são obrigatórios", ErrInvalidInput)
	}
	if _, err := s.store.GetTemplate(ctx, tid, templateID); err != nil {
		return PromptVersion{}, err
	}
	versions, err := s.store.ListVersions(ctx, tid, templateID)
	if err != nil {
		return PromptVersion{}, err
	}
	nextVer := 1
	for _, existing := range versions {
		if existing.Version >= nextVer {
			nextVer = existing.Version + 1
		}
	}
	if ver.ID == "" {
		ver.ID = s.newID()
	}
	if ver.CreatedBy == "" {
		if actor, ok := identity.FromContext(ctx); ok {
			ver.CreatedBy = actor.ID
		}
	}
	ver.TenantID = tid
	ver.TemplateID = templateID
	ver.Version = nextVer
	ver.Status = StatusDraft
	ver.CreatedAt = s.now()
	ver.PublishedAt = nil

	if err := s.store.CreateVersion(ctx, ver); err != nil {
		return PromptVersion{}, err
	}
	return ver, nil
}

// PublishVersion publica uma versão e atualiza ActiveVersion no template.
func (s *Service) PublishVersion(ctx context.Context, templateID string, version int) (PromptVersion, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return PromptVersion{}, err
	}
	tpl, err := s.store.GetTemplate(ctx, tid, templateID)
	if err != nil {
		return PromptVersion{}, err
	}
	ver, err := s.store.GetVersion(ctx, tid, templateID, version)
	if err != nil {
		return PromptVersion{}, err
	}
	now := s.now()
	ver.Status = StatusPublished
	ver.PublishedAt = &now
	if err := s.store.UpdateVersion(ctx, ver); err != nil {
		return PromptVersion{}, err
	}
	tpl.ActiveVersion = version
	tpl.UpdatedAt = now
	if err := s.store.UpdateTemplate(ctx, tpl); err != nil {
		return PromptVersion{}, err
	}
	return ver, nil
}

// ArchiveVersion arquiva uma versão do template.
func (s *Service) ArchiveVersion(ctx context.Context, templateID string, version int) (PromptVersion, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return PromptVersion{}, err
	}
	ver, err := s.store.GetVersion(ctx, tid, templateID, version)
	if err != nil {
		return PromptVersion{}, err
	}
	ver.Status = StatusArchived
	if err := s.store.UpdateVersion(ctx, ver); err != nil {
		return PromptVersion{}, err
	}
	return ver, nil
}

// RollbackVersion restaura ActiveVersion do template para uma versão existente,
// marcando-a como published caso ainda não esteja.
func (s *Service) RollbackVersion(ctx context.Context, templateID string, version int) (PromptVersion, error) {
	return s.PublishVersion(ctx, templateID, version)
}

// ListVersions lista todas as versões de um template no tenant do contexto.
func (s *Service) ListVersions(ctx context.Context, templateID string) ([]PromptVersion, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListVersions(ctx, tid, templateID)
}

// SaveExperiment cria ou atualiza um experimento A/B ou canary.
func (s *Service) SaveExperiment(ctx context.Context, exp Experiment) (Experiment, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return Experiment{}, err
	}
	if strings.TrimSpace(exp.TemplateID) == "" || len(exp.Variants) == 0 {
		return Experiment{}, fmt.Errorf("%w: template_id e variants são obrigatórios", ErrInvalidInput)
	}
	if exp.ID == "" {
		exp.ID = s.newID()
	}
	now := s.now()
	exp.TenantID = tid
	if exp.CreatedAt.IsZero() {
		exp.CreatedAt = now
	}
	exp.UpdatedAt = now
	if err := s.store.SaveExperiment(ctx, exp); err != nil {
		return Experiment{}, err
	}
	return exp, nil
}

// GetExperiment busca um experimento pelo ID no tenant do contexto.
func (s *Service) GetExperiment(ctx context.Context, id string) (Experiment, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return Experiment{}, err
	}
	return s.store.GetExperiment(ctx, tid, id)
}

// DeleteExperiment remove um experimento pelo ID no tenant do contexto.
func (s *Service) DeleteExperiment(ctx context.Context, id string) error {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return err
	}
	return s.store.DeleteExperiment(ctx, tid, id)
}

// Render renderiza a versão ativa do template (ou uma variante selecionada de
// forma determinística quando houver experimento ativo).
func (s *Service) Render(ctx context.Context, slug string, vars map[string]string, subjectKey string) (RenderResult, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return RenderResult{}, err
	}
	tpl, err := s.store.GetTemplateBySlug(ctx, tid, slug)
	if err != nil {
		return RenderResult{}, err
	}

	targetVersion := tpl.ActiveVersion
	var expID, variantLabel string

	exp, err := s.store.GetActiveExperiment(ctx, tid, tpl.ID)
	if err == nil {
		if variant, ok := selectVariant(exp, subjectKey); ok {
			targetVersion = variant.Version
			expID = exp.ID
			variantLabel = variant.Label
		}
	} else if !errors.Is(err, ErrNotFound) {
		return RenderResult{}, err
	}

	if targetVersion <= 0 {
		return RenderResult{}, ErrNoPublishedVersion
	}

	ver, err := s.store.GetVersion(ctx, tid, tpl.ID, targetVersion)
	if err != nil {
		return RenderResult{}, err
	}
	if ver.Status != StatusPublished {
		return RenderResult{}, ErrNoPublishedVersion
	}

	rendered, err := renderBody(ver.Body, ver.Variables, vars)
	if err != nil {
		return RenderResult{}, err
	}
	return RenderResult{
		Slug:         tpl.Slug,
		Version:      ver.Version,
		VariantLabel: variantLabel,
		ExperimentID: expID,
		Rendered:     rendered,
	}, nil
}

// SavePlaybook cria ou atualiza um Playbook (SOP) no tenant do contexto.
func (s *Service) SavePlaybook(ctx context.Context, pb Playbook) (Playbook, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return Playbook{}, err
	}
	pb.Slug = strings.TrimSpace(pb.Slug)
	pb.Name = strings.TrimSpace(pb.Name)
	if pb.Slug == "" || pb.Name == "" {
		return Playbook{}, fmt.Errorf("%w: slug e name são obrigatórios", ErrInvalidInput)
	}
	if pb.ID == "" {
		pb.ID = s.newID()
	}
	now := s.now()
	pb.TenantID = tid
	if pb.CreatedAt.IsZero() {
		pb.CreatedAt = now
	}
	pb.UpdatedAt = now
	if err := s.store.SavePlaybook(ctx, pb); err != nil {
		return Playbook{}, err
	}
	return pb, nil
}

// GetPlaybook busca um playbook pelo ID no tenant do contexto.
func (s *Service) GetPlaybook(ctx context.Context, id string) (Playbook, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return Playbook{}, err
	}
	return s.store.GetPlaybook(ctx, tid, id)
}

// ListPlaybooks lista todos os playbooks do tenant do contexto.
func (s *Service) ListPlaybooks(ctx context.Context) ([]Playbook, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListPlaybooks(ctx, tid)
}

// MatchPlaybooks seleciona playbooks ativos relevantes por intenção e tags,
// ordenados por pontuação de correspondência e limitados a limit (<=0 sem limite).
func (s *Service) MatchPlaybooks(ctx context.Context, intent string, tags []string, limit int) ([]Playbook, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	all, err := s.store.ListPlaybooks(ctx, tid)
	if err != nil {
		return nil, err
	}

	intentLower := strings.ToLower(strings.TrimSpace(intent))
	tagSet := make(map[string]struct{}, len(tags))
	for _, t := range tags {
		t = strings.ToLower(strings.TrimSpace(t))
		if t != "" {
			tagSet[t] = struct{}{}
		}
	}

	type scored struct {
		pb    Playbook
		score int
	}
	var matches []scored
	for _, pb := range all {
		if !pb.Active {
			continue
		}
		score := 0
		if intentLower != "" {
			for _, trig := range pb.Triggers {
				tr := strings.ToLower(strings.TrimSpace(trig))
				if tr != "" && (strings.Contains(intentLower, tr) || strings.Contains(tr, intentLower)) {
					score += 3
				}
			}
			if strings.Contains(strings.ToLower(pb.Name), intentLower) {
				score += 1
			}
		}
		for _, tag := range pb.Tags {
			if _, ok := tagSet[strings.ToLower(strings.TrimSpace(tag))]; ok {
				score += 2
			}
		}
		if score > 0 {
			matches = append(matches, scored{pb: pb, score: score})
		}
	}

	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].pb.Slug < matches[j].pb.Slug
	})

	if limit > 0 && len(matches) > limit {
		matches = matches[:limit]
	}
	out := make([]Playbook, 0, len(matches))
	for _, m := range matches {
		out = append(out, m.pb)
	}
	return out, nil
}

// SavePersona cria ou atualiza uma Persona no tenant do contexto.
func (s *Service) SavePersona(ctx context.Context, p Persona) (Persona, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return Persona{}, err
	}
	p.Slug = strings.TrimSpace(p.Slug)
	p.Name = strings.TrimSpace(p.Name)
	if p.Slug == "" || p.Name == "" {
		return Persona{}, fmt.Errorf("%w: slug e name são obrigatórios", ErrInvalidInput)
	}
	if p.ID == "" {
		p.ID = s.newID()
	}
	now := s.now()
	p.TenantID = tid
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	if err := s.store.SavePersona(ctx, p); err != nil {
		return Persona{}, err
	}
	return p, nil
}

// GetPersona busca uma persona pelo ID no tenant do contexto.
func (s *Service) GetPersona(ctx context.Context, id string) (Persona, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return Persona{}, err
	}
	return s.store.GetPersona(ctx, tid, id)
}

// ListPersonas lista todas as personas do tenant do contexto.
func (s *Service) ListPersonas(ctx context.Context) ([]Persona, error) {
	tid, err := s.requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListPersonas(ctx, tid)
}

// ComposeSystemPrompt combina o prompt renderizado, as regras da Persona e do
// canal selecionado, além dos Playbooks informados em um system prompt estruturado.
func (s *Service) ComposeSystemPrompt(
	ctx context.Context,
	promptSlug, personaID, channel string,
	vars map[string]string,
	subjectKey string,
	playbooks []Playbook,
) (RenderResult, error) {
	res, err := s.Render(ctx, promptSlug, vars, subjectKey)
	if err != nil {
		return RenderResult{}, err
	}

	var sections []string
	sections = append(sections, strings.TrimSpace(res.Rendered))

	if strings.TrimSpace(personaID) != "" {
		persona, err := s.GetPersona(ctx, personaID)
		if err != nil {
			return RenderResult{}, err
		}
		sections = append(sections, formatPersonaSection(persona, channel))
	}

	if len(playbooks) > 0 {
		sections = append(sections, formatPlaybooksSection(playbooks))
	}

	res.Rendered = strings.Join(sections, "\n\n")
	return res, nil
}

func formatPersonaSection(p Persona, channel string) string {
	var b strings.Builder
	b.WriteString("## Persona\n")
	fmt.Fprintf(&b, "- Nome: %s\n", p.Name)
	if p.Voice != "" {
		fmt.Fprintf(&b, "- Voz: %s\n", p.Voice)
	}
	if p.Language != "" {
		fmt.Fprintf(&b, "- Idioma: %s\n", p.Language)
	}
	tone := p.Tone
	chKey := strings.ToLower(strings.TrimSpace(channel))
	rule, hasRule := p.ChannelRules[chKey]
	if hasRule && rule.Tone != "" {
		tone = rule.Tone
	}
	if tone != "" {
		fmt.Fprintf(&b, "- Tom: %s\n", tone)
	}
	if hasRule {
		fmt.Fprintf(&b, "- Canal: %s\n", chKey)
		if rule.MaxChars > 0 {
			fmt.Fprintf(&b, "- Limite de caracteres: %d\n", rule.MaxChars)
		}
		for _, hint := range rule.FormatHints {
			fmt.Fprintf(&b, "- Formatação: %s\n", hint)
		}
	}
	for _, g := range p.Guidelines {
		fmt.Fprintf(&b, "- Diretriz: %s\n", g)
	}
	if len(p.ForbiddenPhrases) > 0 {
		fmt.Fprintf(&b, "- Frases proibidas: %s\n", strings.Join(p.ForbiddenPhrases, "; "))
	}
	return strings.TrimSpace(b.String())
}

func formatPlaybooksSection(playbooks []Playbook) string {
	var b strings.Builder
	b.WriteString("## Playbooks Aplicáveis\n")
	for _, pb := range playbooks {
		fmt.Fprintf(&b, "\n### %s\n", pb.Name)
		if pb.Description != "" {
			fmt.Fprintf(&b, "%s\n", pb.Description)
		}
		steps := append([]PlaybookStep(nil), pb.Steps...)
		sort.SliceStable(steps, func(i, j int) bool {
			return steps[i].Order < steps[j].Order
		})
		for _, st := range steps {
			line := fmt.Sprintf("%d. %s: %s", st.Order, st.Title, st.Instruction)
			if st.ToolHint != "" {
				line += fmt.Sprintf(" (ferramenta: %s)", st.ToolHint)
			}
			b.WriteString(line + "\n")
		}
		for _, esc := range pb.EscalationRules {
			fmt.Fprintf(&b, "- Escalonamento: %s\n", esc)
		}
	}
	return strings.TrimSpace(b.String())
}
