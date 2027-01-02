package onboarding

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/core/tenant"
)

const historyMetadataKey = "__wizard_history"

// RegisterWizard valida e registra um WizardDef no Service.
func (s *Service) RegisterWizard(def WizardDef) error {
	def.Key = strings.TrimSpace(def.Key)
	def.Title = strings.TrimSpace(def.Title)
	if def.Key == "" || def.Title == "" {
		return fmt.Errorf("%w: wizard key and title are required", ErrInvalidInput)
	}
	if len(def.Steps) == 0 {
		return fmt.Errorf("%w: wizard %q must declare at least one step", ErrInvalidInput, def.Key)
	}

	seenSteps := make(map[string]bool, len(def.Steps))
	steps := make([]WizardStepDef, len(def.Steps))
	for i, st := range def.Steps {
		st.Key = strings.TrimSpace(st.Key)
		st.Title = strings.TrimSpace(st.Title)
		if st.Key == "" || st.Title == "" {
			return fmt.Errorf("%w: step key and title are required in wizard %q", ErrInvalidInput, def.Key)
		}
		if seenSteps[st.Key] {
			return fmt.Errorf("%w: duplicate step key %q in wizard %q", ErrInvalidInput, st.Key, def.Key)
		}
		seenSteps[st.Key] = true

		fields := make([]WizardField, len(st.Fields))
		for j, f := range st.Fields {
			f.Key = strings.TrimSpace(f.Key)
			if f.Key == "" {
				return fmt.Errorf("%w: field key is required in wizard %q step %q", ErrInvalidInput, def.Key, st.Key)
			}
			if strings.TrimSpace(f.Type) == "" {
				f.Type = FieldTypeText
			}
			if len(f.Options) > 0 {
				opts := make([]WizardFieldOption, len(f.Options))
				copy(opts, f.Options)
				f.Options = opts
			}
			fields[j] = f
		}
		st.Fields = fields
		steps[i] = st
	}
	def.Steps = steps

	s.mu.Lock()
	s.wizards[def.Key] = def
	s.mu.Unlock()
	return nil
}

// GetWizardDef retorna a definição registrada de um Setup Wizard pelo wizardKey.
func (s *Service) GetWizardDef(wizardKey string) (WizardDef, error) {
	wizardKey = strings.TrimSpace(wizardKey)
	if wizardKey == "" {
		return WizardDef{}, fmt.Errorf("%w: wizard key is required", ErrInvalidInput)
	}
	s.mu.RLock()
	def, ok := s.wizards[wizardKey]
	s.mu.RUnlock()
	if !ok {
		return WizardDef{}, ErrNotFound
	}
	cp := def
	cp.Steps = make([]WizardStepDef, len(def.Steps))
	copy(cp.Steps, def.Steps)
	return cp, nil
}

// StartWizard inicia uma nova sessão de Setup Wizard para o sujeito no tenant atual,
// ou retoma automaticamente uma sessão "in_progress" existente para o mesmo (tenant, wizardKey, subject).
func (s *Service) StartWizard(ctx context.Context, wizardKey string, subject Subject, initialAnswers ...map[string]any) (WizardSession, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return WizardSession{}, err
	}
	wizardKey = strings.TrimSpace(wizardKey)
	subject = normalizeSubject(subject)
	if wizardKey == "" || !subject.Valid() {
		return WizardSession{}, fmt.Errorf("%w: valid wizard_key and subject are required", ErrInvalidInput)
	}

	def, err := s.GetWizardDef(wizardKey)
	if err != nil {
		return WizardSession{}, err
	}

	existing, err := s.store.FindActiveWizardSession(ctx, tenantID, wizardKey, subject)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return WizardSession{}, err
	}
	if err == nil {
		if len(initialAnswers) > 0 && len(initialAnswers[0]) > 0 {
			if existing.Answers == nil {
				existing.Answers = make(map[string]any)
			}
			for k, v := range initialAnswers[0] {
				if k != historyMetadataKey {
					existing.Answers[k] = v
				}
			}
			existing.UpdatedAt = s.clock().UTC()
			if err := s.store.SaveWizardSession(ctx, existing); err != nil {
				return WizardSession{}, err
			}
		}
		return sanitizeSessionForReturn(existing), nil
	}

	answers := make(map[string]any)
	for _, st := range def.Steps {
		for _, f := range st.Fields {
			if f.DefaultValue != nil {
				answers[f.Key] = f.DefaultValue
			}
		}
	}
	if len(initialAnswers) > 0 && initialAnswers[0] != nil {
		for k, v := range initialAnswers[0] {
			if k != historyMetadataKey {
				answers[k] = v
			}
		}
	}

	now := s.clock().UTC()
	firstStepKey := def.Steps[0].Key
	answers[historyMetadataKey] = []string{firstStepKey}

	sess := WizardSession{
		ID:             newID("wiz"),
		TenantID:       tenantID,
		WizardKey:      wizardKey,
		Subject:        subject,
		CurrentStepKey: firstStepKey,
		CompletedSteps: []string{},
		SkippedSteps:   []string{},
		Answers:        answers,
		Status:         WizardStatusInProgress,
		StartedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.store.SaveWizardSession(ctx, sess); err != nil {
		return WizardSession{}, err
	}
	return sanitizeSessionForReturn(sess), nil
}

// GetWizard recupera uma WizardSession pelo ID dentro do tenant atual.
func (s *Service) GetWizard(ctx context.Context, sessionID string) (WizardSession, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return WizardSession{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return WizardSession{}, fmt.Errorf("%w: session_id is required", ErrInvalidInput)
	}
	sess, err := s.store.GetWizardSession(ctx, tenantID, sessionID)
	if err != nil {
		return WizardSession{}, err
	}
	return sanitizeSessionForReturn(sess), nil
}

// SaveDraft persiste respostas parciais (rascunho) na WizardSession em andamento sem avançar de etapa
// nem exigir validação completa, permitindo retomar de onde o usuário parou.
func (s *Service) SaveDraft(ctx context.Context, sessionID string, draftAnswers map[string]any) (WizardSession, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return WizardSession{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return WizardSession{}, fmt.Errorf("%w: session_id is required", ErrInvalidInput)
	}

	sess, err := s.store.GetWizardSession(ctx, tenantID, sessionID)
	if err != nil {
		return WizardSession{}, err
	}
	if sess.Status != WizardStatusInProgress {
		return WizardSession{}, ErrWizardNotActive
	}
	if sess.Answers == nil {
		sess.Answers = make(map[string]any)
	}
	for k, v := range draftAnswers {
		if k == historyMetadataKey {
			continue
		}
		sess.Answers[k] = v
	}
	sess.UpdatedAt = s.clock().UTC()
	if err := s.store.SaveWizardSession(ctx, sess); err != nil {
		return WizardSession{}, err
	}
	return sanitizeSessionForReturn(sess), nil
}

// SubmitStep valida os campos obrigatórios e o Validator da etapa atual, grava as respostas,
// marca a etapa como concluída, resolve a próxima etapa (incluindo ramificação condicional via NextStep)
// e publica onboarding.wizard.step_submitted.
func (s *Service) SubmitStep(ctx context.Context, sessionID string, stepAnswers map[string]any) (WizardSession, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return WizardSession{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return WizardSession{}, fmt.Errorf("%w: session_id is required", ErrInvalidInput)
	}

	sess, err := s.store.GetWizardSession(ctx, tenantID, sessionID)
	if err != nil {
		return WizardSession{}, err
	}
	if sess.Status != WizardStatusInProgress {
		return WizardSession{}, ErrWizardNotActive
	}

	def, err := s.GetWizardDef(sess.WizardKey)
	if err != nil {
		return WizardSession{}, err
	}
	stepDef, stepIdx, ok := findWizardStep(def, sess.CurrentStepKey)
	if !ok {
		return WizardSession{}, ErrNotFound
	}

	cleanStepAnswers := make(map[string]any, len(stepAnswers))
	for k, v := range stepAnswers {
		if k != historyMetadataKey {
			cleanStepAnswers[k] = v
		}
	}

	mergedAnswers := publicAnswers(sess.Answers)
	for k, v := range cleanStepAnswers {
		mergedAnswers[k] = v
	}

	// Valida campos declarativos Required == true da etapa atual.
	for _, field := range stepDef.Fields {
		if !field.Required {
			continue
		}
		val, exists := mergedAnswers[field.Key]
		if !exists || isEmptyAnswerValue(val) {
			return WizardSession{}, fmt.Errorf("%w: field %q is required in step %q", ErrInvalidInput, field.Key, stepDef.Key)
		}
	}

	if stepDef.Validator != nil {
		if err := stepDef.Validator(ctx, cleanStepAnswers, mergedAnswers); err != nil {
			return WizardSession{}, err
		}
	}

	history := extractHistory(sess.Answers, stepDef.Key)
	if sess.Answers == nil {
		sess.Answers = make(map[string]any)
	}
	for k, v := range cleanStepAnswers {
		sess.Answers[k] = v
	}

	sess.CompletedSteps = appendUnique(sess.CompletedSteps, stepDef.Key)
	sess.SkippedSteps = removeString(sess.SkippedSteps, stepDef.Key)

	nextKey, err := resolveNextWizardStep(def, stepDef, stepIdx, mergedAnswers)
	if err != nil {
		return WizardSession{}, err
	}
	if nextKey != "" && nextKey != sess.CurrentStepKey {
		sess.CurrentStepKey = nextKey
		history = appendHistory(history, nextKey)
	}
	sess.Answers[historyMetadataKey] = history
	sess.UpdatedAt = s.clock().UTC()

	if err := s.store.SaveWizardSession(ctx, sess); err != nil {
		return WizardSession{}, err
	}

	s.emit(ctx, tenantID, EventWizardStepSubmitted, map[string]any{
		"session_id":    sess.ID,
		"wizard_key":    sess.WizardKey,
		"step_key":      stepDef.Key,
		"next_step_key": sess.CurrentStepKey,
		"subject_kind":  string(sess.Subject.Kind),
		"subject_id":    sess.Subject.ID,
	})

	return sanitizeSessionForReturn(sess), nil
}

// SkipWizardStep pula a etapa atual quando ela é marcada como Skippable == true
// e avança para a próxima etapa (respeitando NextStep se definido).
func (s *Service) SkipWizardStep(ctx context.Context, sessionID string) (WizardSession, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return WizardSession{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return WizardSession{}, fmt.Errorf("%w: session_id is required", ErrInvalidInput)
	}

	sess, err := s.store.GetWizardSession(ctx, tenantID, sessionID)
	if err != nil {
		return WizardSession{}, err
	}
	if sess.Status != WizardStatusInProgress {
		return WizardSession{}, ErrWizardNotActive
	}

	def, err := s.GetWizardDef(sess.WizardKey)
	if err != nil {
		return WizardSession{}, err
	}
	stepDef, stepIdx, ok := findWizardStep(def, sess.CurrentStepKey)
	if !ok {
		return WizardSession{}, ErrNotFound
	}
	if !stepDef.Skippable {
		return WizardSession{}, ErrStepNotSkippable
	}

	history := extractHistory(sess.Answers, stepDef.Key)
	sess.SkippedSteps = appendUnique(sess.SkippedSteps, stepDef.Key)
	sess.CompletedSteps = removeString(sess.CompletedSteps, stepDef.Key)

	nextKey, err := resolveNextWizardStep(def, stepDef, stepIdx, publicAnswers(sess.Answers))
	if err != nil {
		return WizardSession{}, err
	}
	if nextKey != "" && nextKey != sess.CurrentStepKey {
		sess.CurrentStepKey = nextKey
		history = appendHistory(history, nextKey)
	}
	if sess.Answers == nil {
		sess.Answers = make(map[string]any)
	}
	sess.Answers[historyMetadataKey] = history
	sess.UpdatedAt = s.clock().UTC()

	if err := s.store.SaveWizardSession(ctx, sess); err != nil {
		return WizardSession{}, err
	}
	return sanitizeSessionForReturn(sess), nil
}

// PreviousStep retorna o wizard para a etapa anteriormente visitada na sessão atual (respeitando
// ramificações condicionais percorridas). Se já estiver na primeira etapa, retorna ErrNoPreviousStep.
func (s *Service) PreviousStep(ctx context.Context, sessionID string) (WizardSession, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return WizardSession{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return WizardSession{}, fmt.Errorf("%w: session_id is required", ErrInvalidInput)
	}

	sess, err := s.store.GetWizardSession(ctx, tenantID, sessionID)
	if err != nil {
		return WizardSession{}, err
	}
	if sess.Status != WizardStatusInProgress {
		return WizardSession{}, ErrWizardNotActive
	}

	def, err := s.GetWizardDef(sess.WizardKey)
	if err != nil {
		return WizardSession{}, err
	}

	history := extractHistory(sess.Answers, sess.CurrentStepKey)
	if len(history) >= 2 {
		history = history[:len(history)-1]
		sess.CurrentStepKey = history[len(history)-1]
	} else {
		_, idx, ok := findWizardStep(def, sess.CurrentStepKey)
		if !ok || idx == 0 {
			return WizardSession{}, ErrNoPreviousStep
		}
		sess.CurrentStepKey = def.Steps[idx-1].Key
		history = []string{sess.CurrentStepKey}
	}

	if sess.Answers == nil {
		sess.Answers = make(map[string]any)
	}
	sess.Answers[historyMetadataKey] = history
	sess.UpdatedAt = s.clock().UTC()

	if err := s.store.SaveWizardSession(ctx, sess); err != nil {
		return WizardSession{}, err
	}
	return sanitizeSessionForReturn(sess), nil
}

// GetReviewSummary monta o resumo consolidado das etapas ativas no caminho percorrido pelo usuário
// e de todas as respostas acumuladas antes de finalizar o Setup Wizard.
func (s *Service) GetReviewSummary(ctx context.Context, sessionID string) (WizardReviewSummary, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return WizardReviewSummary{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return WizardReviewSummary{}, fmt.Errorf("%w: session_id is required", ErrInvalidInput)
	}

	sess, err := s.store.GetWizardSession(ctx, tenantID, sessionID)
	if err != nil {
		return WizardReviewSummary{}, err
	}
	def, err := s.GetWizardDef(sess.WizardKey)
	if err != nil {
		return WizardReviewSummary{}, err
	}

	allAns := publicAnswers(sess.Answers)
	activeSteps := activeWizardPath(def, allAns)
	completedSet := toStringSet(sess.CompletedSteps)
	skippedSet := toStringSet(sess.SkippedSteps)

	reviewSteps := make([]WizardReviewStep, 0, len(activeSteps))
	canComplete := true
	for _, st := range activeSteps {
		stepAns := make(map[string]any)
		for _, f := range st.Fields {
			if val, ok := allAns[f.Key]; ok {
				stepAns[f.Key] = val
			}
		}
		status := "pending"
		switch {
		case completedSet[st.Key]:
			status = "completed"
		case skippedSet[st.Key]:
			status = "skipped"
		default:
			if !st.Skippable && len(st.Fields) > 0 {
				canComplete = false
			} else if !st.Skippable && len(st.Fields) == 0 && !completedSet[st.Key] {
				canComplete = false
			}
		}
		reviewSteps = append(reviewSteps, WizardReviewStep{
			StepKey:     st.Key,
			Title:       st.Title,
			Description: st.Description,
			Status:      status,
			Answers:     stepAns,
		})
	}

	return WizardReviewSummary{
		SessionID:      sess.ID,
		WizardKey:      sess.WizardKey,
		WizardTitle:    def.Title,
		Subject:        sess.Subject,
		Status:         sess.Status,
		CurrentStepKey: sess.CurrentStepKey,
		CanComplete:    canComplete || sess.Status == WizardStatusCompleted,
		Steps:          reviewSteps,
		AllAnswers:     allAns,
	}, nil
}

// CompleteWizard finaliza o Setup Wizard de forma estritamente idempotente:
// se a sessão já estiver com Status == "completed", retorna a sessão existente sem executar
// OnComplete novamente nem reemitir onboarding.wizard.completed.
func (s *Service) CompleteWizard(ctx context.Context, sessionID string) (WizardSession, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return WizardSession{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return WizardSession{}, fmt.Errorf("%w: session_id is required", ErrInvalidInput)
	}

	s.completeMu.Lock()
	defer s.completeMu.Unlock()

	sess, err := s.store.GetWizardSession(ctx, tenantID, sessionID)
	if err != nil {
		return WizardSession{}, err
	}
	if sess.Status == WizardStatusCompleted {
		return sanitizeSessionForReturn(sess), nil
	}
	if sess.Status != WizardStatusInProgress {
		return WizardSession{}, ErrWizardNotActive
	}

	def, err := s.GetWizardDef(sess.WizardKey)
	if err != nil {
		return WizardSession{}, err
	}

	allAns := publicAnswers(sess.Answers)
	activeSteps := activeWizardPath(def, allAns)
	completedSet := toStringSet(sess.CompletedSteps)
	skippedSet := toStringSet(sess.SkippedSteps)

	for _, st := range activeSteps {
		if completedSet[st.Key] {
			continue
		}
		if st.Skippable && skippedSet[st.Key] {
			continue
		}
		if st.Skippable && len(st.Fields) == 0 {
			continue
		}
		return WizardSession{}, fmt.Errorf("%w: step %q must be completed before finishing wizard", ErrWizardIncomplete, st.Key)
	}

	now := s.clock().UTC()
	completedCopy := sanitizeSessionForReturn(sess)
	completedCopy.Status = WizardStatusCompleted
	completedCopy.UpdatedAt = now
	completedCopy.CompletedAt = &now

	if def.OnComplete != nil {
		if err := def.OnComplete(ctx, cloneSession(completedCopy)); err != nil {
			return WizardSession{}, err
		}
	}

	sess.Status = WizardStatusCompleted
	sess.UpdatedAt = now
	sess.CompletedAt = &now
	if err := s.store.SaveWizardSession(ctx, sess); err != nil {
		return WizardSession{}, err
	}

	s.emit(ctx, tenantID, EventWizardCompleted, map[string]any{
		"session_id":      sess.ID,
		"wizard_key":      sess.WizardKey,
		"subject_kind":    string(sess.Subject.Kind),
		"subject_id":      sess.Subject.ID,
		"completed_steps": cloneStrings(sess.CompletedSteps),
		"skipped_steps":   cloneStrings(sess.SkippedSteps),
	})

	return sanitizeSessionForReturn(sess), nil
}

func findWizardStep(def WizardDef, stepKey string) (WizardStepDef, int, bool) {
	for i, st := range def.Steps {
		if st.Key == stepKey {
			return st, i, true
		}
	}
	return WizardStepDef{}, -1, false
}

func resolveNextWizardStep(def WizardDef, current WizardStepDef, currentIdx int, allAnswers map[string]any) (string, error) {
	if current.NextStep != nil {
		target := strings.TrimSpace(current.NextStep(allAnswers))
		if target == "" {
			return "", nil
		}
		if _, _, ok := findWizardStep(def, target); !ok {
			return "", fmt.Errorf("%w: NextStep returned unknown step %q", ErrInvalidInput, target)
		}
		return target, nil
	}
	if currentIdx+1 < len(def.Steps) {
		return def.Steps[currentIdx+1].Key, nil
	}
	return "", nil
}

func activeWizardPath(def WizardDef, allAnswers map[string]any) []WizardStepDef {
	if len(def.Steps) == 0 {
		return nil
	}
	out := make([]WizardStepDef, 0, len(def.Steps))
	visited := make(map[string]bool, len(def.Steps))
	idx := 0
	for idx >= 0 && idx < len(def.Steps) {
		st := def.Steps[idx]
		if visited[st.Key] {
			break
		}
		visited[st.Key] = true
		out = append(out, st)

		if st.NextStep != nil {
			target := strings.TrimSpace(st.NextStep(allAnswers))
			if target == "" {
				break
			}
			_, nextIdx, ok := findWizardStep(def, target)
			if !ok {
				break
			}
			idx = nextIdx
			continue
		}
		idx++
	}
	return out
}

func sanitizeSessionForReturn(sess WizardSession) WizardSession {
	cp := cloneSession(sess)
	delete(cp.Answers, historyMetadataKey)
	return cp
}

func publicAnswers(ans map[string]any) map[string]any {
	cp := cloneMap(ans)
	delete(cp, historyMetadataKey)
	return cp
}

func extractHistory(ans map[string]any, currentStep string) []string {
	if ans == nil {
		if currentStep != "" {
			return []string{currentStep}
		}
		return nil
	}
	raw, ok := ans[historyMetadataKey]
	if !ok {
		if currentStep != "" {
			return []string{currentStep}
		}
		return nil
	}
	switch v := raw.(type) {
	case []string:
		return cloneStrings(v)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok && s != "" {
				out = append(out, s)
			}
		}
		if len(out) == 0 && currentStep != "" {
			return []string{currentStep}
		}
		return out
	default:
		if currentStep != "" {
			return []string{currentStep}
		}
		return nil
	}
}

func appendHistory(history []string, nextStep string) []string {
	if nextStep == "" {
		return history
	}
	if len(history) > 0 && history[len(history)-1] == nextStep {
		return history
	}
	return append(history, nextStep)
}

func appendUnique(list []string, item string) []string {
	for _, existing := range list {
		if existing == item {
			return list
		}
	}
	return append(list, item)
}

func removeString(list []string, item string) []string {
	if len(list) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(list))
	for _, existing := range list {
		if existing != item {
			out = append(out, existing)
		}
	}
	return out
}

func toStringSet(items []string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, it := range items {
		m[it] = true
	}
	return m
}

func isEmptyAnswerValue(v any) bool {
	if v == nil {
		return true
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t) == ""
	case []string:
		return len(t) == 0
	case []any:
		return len(t) == 0
	default:
		return false
	}
}
