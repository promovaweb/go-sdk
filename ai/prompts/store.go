package prompts

import (
	"context"
	"sort"
	"sync"
)

// Store define o contrato de persistência multi-tenant para templates,
// versões, experimentos, playbooks e personas.
type Store interface {
	CreateTemplate(ctx context.Context, tpl PromptTemplate) error
	UpdateTemplate(ctx context.Context, tpl PromptTemplate) error
	GetTemplate(ctx context.Context, tenantID, id string) (PromptTemplate, error)
	GetTemplateBySlug(ctx context.Context, tenantID, slug string) (PromptTemplate, error)
	ListTemplates(ctx context.Context, tenantID string) ([]PromptTemplate, error)

	CreateVersion(ctx context.Context, ver PromptVersion) error
	UpdateVersion(ctx context.Context, ver PromptVersion) error
	GetVersion(ctx context.Context, tenantID, templateID string, version int) (PromptVersion, error)
	ListVersions(ctx context.Context, tenantID, templateID string) ([]PromptVersion, error)

	SaveExperiment(ctx context.Context, exp Experiment) error
	GetExperiment(ctx context.Context, tenantID, id string) (Experiment, error)
	GetActiveExperiment(ctx context.Context, tenantID, templateID string) (Experiment, error)
	DeleteExperiment(ctx context.Context, tenantID, id string) error

	SavePlaybook(ctx context.Context, pb Playbook) error
	GetPlaybook(ctx context.Context, tenantID, id string) (Playbook, error)
	ListPlaybooks(ctx context.Context, tenantID string) ([]Playbook, error)

	SavePersona(ctx context.Context, p Persona) error
	GetPersona(ctx context.Context, tenantID, id string) (Persona, error)
	ListPersonas(ctx context.Context, tenantID string) ([]Persona, error)
}

// MemoryStore implementa Store em memória com proteção por sync.RWMutex e
// isolamento estrito por TenantID.
type MemoryStore struct {
	mu          sync.RWMutex
	templates   map[string]map[string]PromptTemplate
	tplBySlug   map[string]map[string]string
	versions    map[string]map[string]map[int]PromptVersion
	experiments map[string]map[string]Experiment
	playbooks   map[string]map[string]Playbook
	personas    map[string]map[string]Persona
}

// NewMemoryStore cria um MemoryStore vazio pronto para uso concorrente.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		templates:   make(map[string]map[string]PromptTemplate),
		tplBySlug:   make(map[string]map[string]string),
		versions:    make(map[string]map[string]map[int]PromptVersion),
		experiments: make(map[string]map[string]Experiment),
		playbooks:   make(map[string]map[string]Playbook),
		personas:    make(map[string]map[string]Persona),
	}
}

func (m *MemoryStore) CreateTemplate(_ context.Context, tpl PromptTemplate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.templates[tpl.TenantID] == nil {
		m.templates[tpl.TenantID] = make(map[string]PromptTemplate)
		m.tplBySlug[tpl.TenantID] = make(map[string]string)
	}
	if _, exists := m.tplBySlug[tpl.TenantID][tpl.Slug]; exists {
		return ErrAlreadyExists
	}
	if _, exists := m.templates[tpl.TenantID][tpl.ID]; exists {
		return ErrAlreadyExists
	}
	m.templates[tpl.TenantID][tpl.ID] = cloneTemplate(tpl)
	m.tplBySlug[tpl.TenantID][tpl.Slug] = tpl.ID
	return nil
}

func (m *MemoryStore) UpdateTemplate(_ context.Context, tpl PromptTemplate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.templates[tpl.TenantID] == nil {
		return ErrNotFound
	}
	existing, ok := m.templates[tpl.TenantID][tpl.ID]
	if !ok {
		return ErrNotFound
	}
	if existing.Slug != tpl.Slug {
		delete(m.tplBySlug[tpl.TenantID], existing.Slug)
		m.tplBySlug[tpl.TenantID][tpl.Slug] = tpl.ID
	}
	m.templates[tpl.TenantID][tpl.ID] = cloneTemplate(tpl)
	return nil
}

func (m *MemoryStore) GetTemplate(_ context.Context, tenantID, id string) (PromptTemplate, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	tpl, ok := m.templates[tenantID][id]
	if !ok {
		return PromptTemplate{}, ErrNotFound
	}
	return cloneTemplate(tpl), nil
}

func (m *MemoryStore) GetTemplateBySlug(_ context.Context, tenantID, slug string) (PromptTemplate, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.tplBySlug[tenantID][slug]
	if !ok {
		return PromptTemplate{}, ErrNotFound
	}
	tpl, ok := m.templates[tenantID][id]
	if !ok {
		return PromptTemplate{}, ErrNotFound
	}
	return cloneTemplate(tpl), nil
}

func (m *MemoryStore) ListTemplates(_ context.Context, tenantID string) ([]PromptTemplate, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := m.templates[tenantID]
	out := make([]PromptTemplate, 0, len(items))
	for _, tpl := range items {
		out = append(out, cloneTemplate(tpl))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Slug < out[j].Slug
	})
	return out, nil
}

func (m *MemoryStore) CreateVersion(_ context.Context, ver PromptVersion) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.versions[ver.TenantID] == nil {
		m.versions[ver.TenantID] = make(map[string]map[int]PromptVersion)
	}
	if m.versions[ver.TenantID][ver.TemplateID] == nil {
		m.versions[ver.TenantID][ver.TemplateID] = make(map[int]PromptVersion)
	}
	if _, exists := m.versions[ver.TenantID][ver.TemplateID][ver.Version]; exists {
		return ErrAlreadyExists
	}
	m.versions[ver.TenantID][ver.TemplateID][ver.Version] = cloneVersion(ver)
	return nil
}

func (m *MemoryStore) UpdateVersion(_ context.Context, ver PromptVersion) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.versions[ver.TenantID][ver.TemplateID][ver.Version]; !ok {
		return ErrNotFound
	}
	m.versions[ver.TenantID][ver.TemplateID][ver.Version] = cloneVersion(ver)
	return nil
}

func (m *MemoryStore) GetVersion(_ context.Context, tenantID, templateID string, version int) (PromptVersion, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ver, ok := m.versions[tenantID][templateID][version]
	if !ok {
		return PromptVersion{}, ErrNotFound
	}
	return cloneVersion(ver), nil
}

func (m *MemoryStore) ListVersions(_ context.Context, tenantID, templateID string) ([]PromptVersion, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := m.versions[tenantID][templateID]
	out := make([]PromptVersion, 0, len(items))
	for _, ver := range items {
		out = append(out, cloneVersion(ver))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Version < out[j].Version
	})
	return out, nil
}

func (m *MemoryStore) SaveExperiment(_ context.Context, exp Experiment) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.experiments[exp.TenantID] == nil {
		m.experiments[exp.TenantID] = make(map[string]Experiment)
	}
	m.experiments[exp.TenantID][exp.ID] = cloneExperiment(exp)
	return nil
}

func (m *MemoryStore) GetExperiment(_ context.Context, tenantID, id string) (Experiment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	exp, ok := m.experiments[tenantID][id]
	if !ok {
		return Experiment{}, ErrNotFound
	}
	return cloneExperiment(exp), nil
}

func (m *MemoryStore) GetActiveExperiment(_ context.Context, tenantID, templateID string) (Experiment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var found *Experiment
	for _, exp := range m.experiments[tenantID] {
		if exp.TemplateID == templateID && exp.Active {
			if found == nil || exp.UpdatedAt.After(found.UpdatedAt) {
				cp := cloneExperiment(exp)
				found = &cp
			}
		}
	}
	if found == nil {
		return Experiment{}, ErrNotFound
	}
	return *found, nil
}

func (m *MemoryStore) DeleteExperiment(_ context.Context, tenantID, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.experiments[tenantID][id]; !ok {
		return ErrNotFound
	}
	delete(m.experiments[tenantID], id)
	return nil
}

func (m *MemoryStore) SavePlaybook(_ context.Context, pb Playbook) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.playbooks[pb.TenantID] == nil {
		m.playbooks[pb.TenantID] = make(map[string]Playbook)
	}
	m.playbooks[pb.TenantID][pb.ID] = clonePlaybook(pb)
	return nil
}

func (m *MemoryStore) GetPlaybook(_ context.Context, tenantID, id string) (Playbook, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	pb, ok := m.playbooks[tenantID][id]
	if !ok {
		return Playbook{}, ErrNotFound
	}
	return clonePlaybook(pb), nil
}

func (m *MemoryStore) ListPlaybooks(_ context.Context, tenantID string) ([]Playbook, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := m.playbooks[tenantID]
	out := make([]Playbook, 0, len(items))
	for _, pb := range items {
		out = append(out, clonePlaybook(pb))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Slug < out[j].Slug
	})
	return out, nil
}

func (m *MemoryStore) SavePersona(_ context.Context, p Persona) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.personas[p.TenantID] == nil {
		m.personas[p.TenantID] = make(map[string]Persona)
	}
	m.personas[p.TenantID][p.ID] = clonePersona(p)
	return nil
}

func (m *MemoryStore) GetPersona(_ context.Context, tenantID, id string) (Persona, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.personas[tenantID][id]
	if !ok {
		return Persona{}, ErrNotFound
	}
	return clonePersona(p), nil
}

func (m *MemoryStore) ListPersonas(_ context.Context, tenantID string) ([]Persona, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := m.personas[tenantID]
	out := make([]Persona, 0, len(items))
	for _, p := range items {
		out = append(out, clonePersona(p))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Slug < out[j].Slug
	})
	return out, nil
}

func cloneTemplate(t PromptTemplate) PromptTemplate {
	if t.Tags != nil {
		t.Tags = append([]string(nil), t.Tags...)
	}
	return t
}

func cloneVersion(v PromptVersion) PromptVersion {
	if v.Variables != nil {
		v.Variables = append([]VariableSpec(nil), v.Variables...)
	}
	if v.PublishedAt != nil {
		t := *v.PublishedAt
		v.PublishedAt = &t
	}
	return v
}

func cloneExperiment(e Experiment) Experiment {
	if e.Variants != nil {
		e.Variants = append([]ExperimentVariant(nil), e.Variants...)
	}
	return e
}

func clonePlaybook(p Playbook) Playbook {
	if p.Triggers != nil {
		p.Triggers = append([]string(nil), p.Triggers...)
	}
	if p.Tags != nil {
		p.Tags = append([]string(nil), p.Tags...)
	}
	if p.Steps != nil {
		p.Steps = append([]PlaybookStep(nil), p.Steps...)
	}
	if p.EscalationRules != nil {
		p.EscalationRules = append([]string(nil), p.EscalationRules...)
	}
	return p
}

func clonePersona(p Persona) Persona {
	if p.Guidelines != nil {
		p.Guidelines = append([]string(nil), p.Guidelines...)
	}
	if p.ForbiddenPhrases != nil {
		p.ForbiddenPhrases = append([]string(nil), p.ForbiddenPhrases...)
	}
	if p.ChannelRules != nil {
		cp := make(map[string]ChannelRule, len(p.ChannelRules))
		for k, v := range p.ChannelRules {
			if v.FormatHints != nil {
				v.FormatHints = append([]string(nil), v.FormatHints...)
			}
			cp[k] = v
		}
		p.ChannelRules = cp
	}
	return p
}
