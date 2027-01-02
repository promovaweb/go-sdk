package onboarding

import (
	"context"
	"sort"
	"sync"
)

// Store define o contrato de persistência multi-tenant do módulo onboarding.
type Store interface {
	SaveStepState(ctx context.Context, state StepState) error
	GetStepState(ctx context.Context, tenantID, flowKey string, subject Subject, stepKey string) (StepState, error)
	ListStepStates(ctx context.Context, tenantID, flowKey string, subject Subject) ([]StepState, error)
	DeleteStepState(ctx context.Context, tenantID, flowKey string, subject Subject, stepKey string) error

	SaveFlowDismissal(ctx context.Context, dismissal FlowDismissal) error
	GetFlowDismissal(ctx context.Context, tenantID, flowKey string, subject Subject) (FlowDismissal, error)

	SaveWizardSession(ctx context.Context, session WizardSession) error
	GetWizardSession(ctx context.Context, tenantID, sessionID string) (WizardSession, error)
	FindActiveWizardSession(ctx context.Context, tenantID, wizardKey string, subject Subject) (WizardSession, error)
}

// MemoryStore é uma implementação thread-safe em memória de Store.
type MemoryStore struct {
	mu         sync.RWMutex
	stepStates map[string]map[string]StepState
	dismissals map[string]map[string]FlowDismissal
	sessions   map[string]map[string]WizardSession
}

// NewMemoryStore cria um MemoryStore vazio pronto para uso concorrente.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		stepStates: make(map[string]map[string]StepState),
		dismissals: make(map[string]map[string]FlowDismissal),
		sessions:   make(map[string]map[string]WizardSession),
	}
}

func stepCompositeKey(flowKey string, subject Subject, stepKey string) string {
	return flowKey + "|" + string(subject.Kind) + "|" + subject.ID + "|" + stepKey
}

func flowSubjectKey(flowKey string, subject Subject) string {
	return flowKey + "|" + string(subject.Kind) + "|" + subject.ID
}

// SaveStepState grava ou atualiza o estado de uma etapa de onboarding no tenant.
func (m *MemoryStore) SaveStepState(_ context.Context, state StepState) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stepStates[state.TenantID] == nil {
		m.stepStates[state.TenantID] = make(map[string]StepState)
	}
	cp := state
	cp.Metadata = cloneMap(state.Metadata)
	m.stepStates[state.TenantID][stepCompositeKey(state.FlowKey, state.Subject, state.StepKey)] = cp
	return nil
}

// GetStepState recupera o estado persistido de uma etapa específica para o sujeito no tenant.
func (m *MemoryStore) GetStepState(_ context.Context, tenantID, flowKey string, subject Subject, stepKey string) (StepState, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bucket := m.stepStates[tenantID]
	if bucket == nil {
		return StepState{}, ErrNotFound
	}
	st, ok := bucket[stepCompositeKey(flowKey, subject, stepKey)]
	if !ok {
		return StepState{}, ErrNotFound
	}
	cp := st
	cp.Metadata = cloneMap(st.Metadata)
	return cp, nil
}

// ListStepStates lista todos os estados de etapas de um fluxo para o sujeito no tenant.
func (m *MemoryStore) ListStepStates(_ context.Context, tenantID, flowKey string, subject Subject) ([]StepState, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bucket := m.stepStates[tenantID]
	if len(bucket) == 0 {
		return []StepState{}, nil
	}
	out := make([]StepState, 0)
	for _, st := range bucket {
		if st.FlowKey == flowKey && st.Subject.Kind == subject.Kind && st.Subject.ID == subject.ID {
			cp := st
			cp.Metadata = cloneMap(st.Metadata)
			out = append(out, cp)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].StepKey < out[j].StepKey
	})
	return out, nil
}

// DeleteStepState remove o estado persistido de uma etapa específica no tenant.
func (m *MemoryStore) DeleteStepState(_ context.Context, tenantID, flowKey string, subject Subject, stepKey string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	bucket := m.stepStates[tenantID]
	if bucket == nil {
		return ErrNotFound
	}
	k := stepCompositeKey(flowKey, subject, stepKey)
	if _, ok := bucket[k]; !ok {
		return ErrNotFound
	}
	delete(bucket, k)
	return nil
}

// SaveFlowDismissal grava o registro de dispensa do fluxo para o sujeito no tenant.
func (m *MemoryStore) SaveFlowDismissal(_ context.Context, dismissal FlowDismissal) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.dismissals[dismissal.TenantID] == nil {
		m.dismissals[dismissal.TenantID] = make(map[string]FlowDismissal)
	}
	m.dismissals[dismissal.TenantID][flowSubjectKey(dismissal.FlowKey, dismissal.Subject)] = dismissal
	return nil
}

// GetFlowDismissal recupera o registro de dispensa de um fluxo para o sujeito no tenant.
func (m *MemoryStore) GetFlowDismissal(_ context.Context, tenantID, flowKey string, subject Subject) (FlowDismissal, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bucket := m.dismissals[tenantID]
	if bucket == nil {
		return FlowDismissal{}, ErrNotFound
	}
	d, ok := bucket[flowSubjectKey(flowKey, subject)]
	if !ok {
		return FlowDismissal{}, ErrNotFound
	}
	return d, nil
}

// SaveWizardSession grava ou atualiza uma sessão de Setup Wizard no tenant.
func (m *MemoryStore) SaveWizardSession(_ context.Context, session WizardSession) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sessions[session.TenantID] == nil {
		m.sessions[session.TenantID] = make(map[string]WizardSession)
	}
	m.sessions[session.TenantID][session.ID] = cloneSession(session)
	return nil
}

// GetWizardSession recupera uma WizardSession pelo ID dentro do tenant.
func (m *MemoryStore) GetWizardSession(_ context.Context, tenantID, sessionID string) (WizardSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bucket := m.sessions[tenantID]
	if bucket == nil {
		return WizardSession{}, ErrNotFound
	}
	sess, ok := bucket[sessionID]
	if !ok {
		return WizardSession{}, ErrNotFound
	}
	return cloneSession(sess), nil
}

// FindActiveWizardSession localiza a sessão "in_progress" mais recente para (tenantID, wizardKey, subject).
func (m *MemoryStore) FindActiveWizardSession(_ context.Context, tenantID, wizardKey string, subject Subject) (WizardSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bucket := m.sessions[tenantID]
	if len(bucket) == 0 {
		return WizardSession{}, ErrNotFound
	}
	var found *WizardSession
	for _, sess := range bucket {
		if sess.WizardKey == wizardKey &&
			sess.Subject.Kind == subject.Kind &&
			sess.Subject.ID == subject.ID &&
			sess.Status == WizardStatusInProgress {
			if found == nil || sess.UpdatedAt.After(found.UpdatedAt) {
				cp := cloneSession(sess)
				found = &cp
			}
		}
	}
	if found == nil {
		return WizardSession{}, ErrNotFound
	}
	return *found, nil
}
