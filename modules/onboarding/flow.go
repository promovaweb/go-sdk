package onboarding

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// RegisterFlow valida e registra um FlowDef no Service.
// Etapas com Weight <= 0 recebem peso padrão 1 e a lista de etapas é ordenada por Order crescente.
func (s *Service) RegisterFlow(def FlowDef) error {
	def.Key = strings.TrimSpace(def.Key)
	def.Title = strings.TrimSpace(def.Title)
	if def.Key == "" || def.Title == "" {
		return fmt.Errorf("%w: flow key and title are required", ErrInvalidInput)
	}
	if len(def.Steps) == 0 {
		return fmt.Errorf("%w: flow %q must declare at least one step", ErrInvalidInput, def.Key)
	}

	seen := make(map[string]bool, len(def.Steps))
	steps := make([]StepDef, len(def.Steps))
	for i, st := range def.Steps {
		st.Key = strings.TrimSpace(st.Key)
		st.Title = strings.TrimSpace(st.Title)
		if st.Key == "" || st.Title == "" {
			return fmt.Errorf("%w: step key and title are required in flow %q", ErrInvalidInput, def.Key)
		}
		if seen[st.Key] {
			return fmt.Errorf("%w: duplicate step key %q in flow %q", ErrInvalidInput, st.Key, def.Key)
		}
		seen[st.Key] = true
		if st.Weight <= 0 {
			st.Weight = 1
		}
		steps[i] = st
	}

	sort.SliceStable(steps, func(i, j int) bool {
		return steps[i].Order < steps[j].Order
	})
	def.Steps = steps

	s.mu.Lock()
	s.flows[def.Key] = def
	s.mu.Unlock()
	return nil
}

// GetFlowDef retorna a definição registrada de um fluxo pelo flowKey.
func (s *Service) GetFlowDef(flowKey string) (FlowDef, error) {
	flowKey = strings.TrimSpace(flowKey)
	if flowKey == "" {
		return FlowDef{}, fmt.Errorf("%w: flow key is required", ErrInvalidInput)
	}
	s.mu.RLock()
	def, ok := s.flows[flowKey]
	s.mu.RUnlock()
	if !ok {
		return FlowDef{}, ErrNotFound
	}
	cp := def
	cp.Steps = make([]StepDef, len(def.Steps))
	copy(cp.Steps, def.Steps)
	return cp, nil
}

func findFlowStep(def FlowDef, stepKey string) (StepDef, bool) {
	for _, st := range def.Steps {
		if st.Key == stepKey {
			return st, true
		}
	}
	return StepDef{}, false
}

// CompleteStep marca manualmente uma etapa de onboarding como concluída para o sujeito no tenant atual,
// emitindo onboarding.step.completed e, caso o fluxo atinja conclusão pela primeira vez, onboarding.flow.completed.
func (s *Service) CompleteStep(ctx context.Context, flowKey string, subject Subject, stepKey string, metadata ...map[string]any) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	flowKey = strings.TrimSpace(flowKey)
	stepKey = strings.TrimSpace(stepKey)
	subject = normalizeSubject(subject)
	if flowKey == "" || stepKey == "" || !subject.Valid() {
		return fmt.Errorf("%w: valid flow_key, step_key and subject are required", ErrInvalidInput)
	}

	def, err := s.GetFlowDef(flowKey)
	if err != nil {
		return err
	}
	stepDef, ok := findFlowStep(def, stepKey)
	if !ok {
		return ErrNotFound
	}

	// Verifica o estado anterior para evitar duplicar eventos quando a etapa já estava concluída.
	prevProgress, err := s.computeProgress(ctx, tenantID, def, subject, nil, false)
	if err != nil {
		return err
	}
	wasStepCompleted := false
	for _, cs := range prevProgress.CompletedSteps {
		if cs.Key == stepKey {
			wasStepCompleted = true
			break
		}
	}

	var meta map[string]any
	if len(metadata) > 0 && metadata[0] != nil {
		meta = cloneMap(metadata[0])
	}

	now := s.clock().UTC()
	state := StepState{
		TenantID:  tenantID,
		FlowKey:   flowKey,
		Subject:   subject,
		StepKey:   stepKey,
		Status:    StepStatusCompleted,
		ActorID:   actorIDFromContext(ctx),
		Metadata:  meta,
		UpdatedAt: now,
	}
	if err := s.store.SaveStepState(ctx, state); err != nil {
		return err
	}

	if !wasStepCompleted {
		s.emit(ctx, tenantID, EventStepCompleted, map[string]any{
			"flow_key":      flowKey,
			"step_key":      stepKey,
			"step_title":    stepDef.Title,
			"weight":        stepDef.Weight,
			"subject_kind":  string(subject.Kind),
			"subject_id":    subject.ID,
			"completed_via": "manual",
		})
	}

	newProgress, err := s.computeProgress(ctx, tenantID, def, subject, nil, false)
	if err != nil {
		return err
	}
	if !prevProgress.IsComplete && newProgress.IsComplete {
		s.emit(ctx, tenantID, EventFlowCompleted, map[string]any{
			"flow_key":         flowKey,
			"subject_kind":     string(subject.Kind),
			"subject_id":       subject.ID,
			"percent":          newProgress.Percent,
			"total_weight":     newProgress.TotalWeight,
			"completed_weight": newProgress.CompletedWeight,
		})
	}
	return nil
}

// SkipStep marca uma etapa não obrigatória (Required == false) como pulada para o sujeito no tenant atual.
// Se a etapa for Required == true, retorna ErrStepNotSkippable.
func (s *Service) SkipStep(ctx context.Context, flowKey string, subject Subject, stepKey string, metadata ...map[string]any) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	flowKey = strings.TrimSpace(flowKey)
	stepKey = strings.TrimSpace(stepKey)
	subject = normalizeSubject(subject)
	if flowKey == "" || stepKey == "" || !subject.Valid() {
		return fmt.Errorf("%w: valid flow_key, step_key and subject are required", ErrInvalidInput)
	}

	def, err := s.GetFlowDef(flowKey)
	if err != nil {
		return err
	}
	stepDef, ok := findFlowStep(def, stepKey)
	if !ok {
		return ErrNotFound
	}
	if stepDef.Required {
		return ErrStepNotSkippable
	}

	prevProgress, err := s.computeProgress(ctx, tenantID, def, subject, nil, false)
	if err != nil {
		return err
	}

	var meta map[string]any
	if len(metadata) > 0 && metadata[0] != nil {
		meta = cloneMap(metadata[0])
	}

	state := StepState{
		TenantID:  tenantID,
		FlowKey:   flowKey,
		Subject:   subject,
		StepKey:   stepKey,
		Status:    StepStatusSkipped,
		ActorID:   actorIDFromContext(ctx),
		Metadata:  meta,
		UpdatedAt: s.clock().UTC(),
	}
	if err := s.store.SaveStepState(ctx, state); err != nil {
		return err
	}

	newProgress, err := s.computeProgress(ctx, tenantID, def, subject, nil, false)
	if err != nil {
		return err
	}
	if !prevProgress.IsComplete && newProgress.IsComplete {
		s.emit(ctx, tenantID, EventFlowCompleted, map[string]any{
			"flow_key":         flowKey,
			"subject_kind":     string(subject.Kind),
			"subject_id":       subject.ID,
			"percent":          newProgress.Percent,
			"total_weight":     newProgress.TotalWeight,
			"completed_weight": newProgress.CompletedWeight,
		})
	}
	return nil
}

// ResetStep remove o estado manual (completed/skipped) de uma etapa para o sujeito no tenant atual.
func (s *Service) ResetStep(ctx context.Context, flowKey string, subject Subject, stepKey string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	flowKey = strings.TrimSpace(flowKey)
	stepKey = strings.TrimSpace(stepKey)
	subject = normalizeSubject(subject)
	if flowKey == "" || stepKey == "" || !subject.Valid() {
		return fmt.Errorf("%w: valid flow_key, step_key and subject are required", ErrInvalidInput)
	}

	def, err := s.GetFlowDef(flowKey)
	if err != nil {
		return err
	}
	if _, ok := findFlowStep(def, stepKey); !ok {
		return ErrNotFound
	}
	err = s.store.DeleteStepState(ctx, tenantID, flowKey, subject, stepKey)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

// DismissFlow registra que o sujeito ocultou/dispensou o checklist de um fluxo no tenant atual.
func (s *Service) DismissFlow(ctx context.Context, flowKey string, subject Subject) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	flowKey = strings.TrimSpace(flowKey)
	subject = normalizeSubject(subject)
	if flowKey == "" || !subject.Valid() {
		return fmt.Errorf("%w: valid flow_key and subject are required", ErrInvalidInput)
	}
	if _, err := s.GetFlowDef(flowKey); err != nil {
		return err
	}

	return s.store.SaveFlowDismissal(ctx, FlowDismissal{
		TenantID:    tenantID,
		FlowKey:     flowKey,
		Subject:     subject,
		ActorID:     actorIDFromContext(ctx),
		DismissedAt: s.clock().UTC(),
	})
}

// GetProgress calcula o progresso ponderado (Percent 0..100 em int64) do fluxo em tempo real,
// combinando etapas concluídas manualmente com avaliadores RuleEvaluator e filtrando etapas por Condition.
// Quando um RuleEvaluator detecta conclusão inédita, persiste o estado e publica os eventos correspondentes.
func (s *Service) GetProgress(ctx context.Context, flowKey string, subject Subject, attrs map[string]any) (FlowProgress, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return FlowProgress{}, err
	}
	flowKey = strings.TrimSpace(flowKey)
	subject = normalizeSubject(subject)
	if flowKey == "" || !subject.Valid() {
		return FlowProgress{}, fmt.Errorf("%w: valid flow_key and subject are required", ErrInvalidInput)
	}
	def, err := s.GetFlowDef(flowKey)
	if err != nil {
		return FlowProgress{}, err
	}
	return s.computeProgress(ctx, tenantID, def, subject, attrs, true)
}

func (s *Service) computeProgress(
	ctx context.Context,
	tenantID string,
	def FlowDef,
	subject Subject,
	attrs map[string]any,
	persistRuleCompletions bool,
) (FlowProgress, error) {
	states, err := s.store.ListStepStates(ctx, tenantID, def.Key, subject)
	if err != nil {
		return FlowProgress{}, err
	}
	stateByStep := make(map[string]StepState, len(states))
	for _, st := range states {
		stateByStep[st.StepKey] = st
	}

	var dismissedAt *time.Time
	dismissal, err := s.store.GetFlowDismissal(ctx, tenantID, def.Key, subject)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return FlowProgress{}, err
	}
	if err == nil {
		ts := dismissal.DismissedAt
		dismissedAt = &ts
	}

	// Verifica se o fluxo já estava completo considerando apenas os estados já persistidos.
	wasAlreadyComplete := isFlowCompleteWithStates(def, subject, attrs, stateByStep)

	completedSteps := make([]StepProgress, 0, len(def.Steps))
	pendingSteps := make([]StepProgress, 0, len(def.Steps))
	skippedSteps := make([]StepProgress, 0, len(def.Steps))

	var totalWeight int64
	var completedWeight int64
	allRequiredSatisfied := true
	anyPending := false
	newlyCompletedViaRule := false

	for _, step := range def.Steps {
		if step.Condition != nil && !step.Condition(subject, attrs) {
			continue
		}
		w := step.Weight
		if w <= 0 {
			w = 1
		}
		totalWeight += w

		sp := StepProgress{
			Key:         step.Key,
			Title:       step.Title,
			Description: step.Description,
			Group:       step.Group,
			Weight:      w,
			Required:    step.Required,
			Order:       step.Order,
			ActionURL:   step.ActionURL,
			Status:      StepStatusPending,
		}

		stored, hasStored := stateByStep[step.Key]
		if hasStored && stored.Status == StepStatusCompleted {
			sp.Status = StepStatusCompleted
			via := "manual"
			if v, ok := stored.Metadata["completed_via"].(string); ok && v != "" {
				via = v
			}
			sp.CompletedVia = via
			ts := stored.UpdatedAt
			sp.UpdatedAt = &ts
			completedWeight += w
			completedSteps = append(completedSteps, sp)
			continue
		}

		// Avalia RuleEvaluator em tempo real quando disponível (mesmo se antes estava pending ou skipped).
		if step.Evaluator != nil {
			matched, evalErr := step.Evaluator(ctx, subject, attrs)
			if evalErr != nil {
				return FlowProgress{}, evalErr
			}
			if matched {
				now := s.clock().UTC()
				sp.Status = StepStatusCompleted
				sp.CompletedVia = "rule"
				sp.UpdatedAt = &now
				completedWeight += w
				completedSteps = append(completedSteps, sp)

				if persistRuleCompletions {
					ruleState := StepState{
						TenantID:  tenantID,
						FlowKey:   def.Key,
						Subject:   subject,
						StepKey:   step.Key,
						Status:    StepStatusCompleted,
						ActorID:   actorIDFromContext(ctx),
						Metadata:  map[string]any{"completed_via": "rule"},
						UpdatedAt: now,
					}
					if err := s.store.SaveStepState(ctx, ruleState); err != nil {
						return FlowProgress{}, err
					}
					newlyCompletedViaRule = true
					s.emit(ctx, tenantID, EventStepCompleted, map[string]any{
						"flow_key":      def.Key,
						"step_key":      step.Key,
						"step_title":    step.Title,
						"weight":        w,
						"subject_kind":  string(subject.Kind),
						"subject_id":    subject.ID,
						"completed_via": "rule",
					})
				}
				continue
			}
		}

		if hasStored && stored.Status == StepStatusSkipped && !step.Required {
			sp.Status = StepStatusSkipped
			ts := stored.UpdatedAt
			sp.UpdatedAt = &ts
			skippedSteps = append(skippedSteps, sp)
			continue
		}

		anyPending = true
		if step.Required {
			allRequiredSatisfied = false
		}
		pendingSteps = append(pendingSteps, sp)
	}

	var percent int64
	if totalWeight == 0 {
		percent = 100
	} else {
		percent = (completedWeight * 100) / totalWeight
		if percent > 100 {
			percent = 100
		}
	}

	isComplete := allRequiredSatisfied && !anyPending

	var nextStep *StepProgress
	for i := range pendingSteps {
		if pendingSteps[i].Required {
			cp := pendingSteps[i]
			nextStep = &cp
			break
		}
	}
	if nextStep == nil && len(pendingSteps) > 0 {
		cp := pendingSteps[0]
		nextStep = &cp
	}

	progress := FlowProgress{
		FlowKey:             def.Key,
		Subject:             subject,
		Percent:             percent,
		TotalWeight:         totalWeight,
		CompletedWeight:     completedWeight,
		CompletedSteps:      completedSteps,
		PendingSteps:        pendingSteps,
		SkippedSteps:        skippedSteps,
		NextRecommendedStep: nextStep,
		IsComplete:          isComplete,
		DismissedAt:         dismissedAt,
	}

	if persistRuleCompletions && newlyCompletedViaRule && !wasAlreadyComplete && isComplete {
		s.emit(ctx, tenantID, EventFlowCompleted, map[string]any{
			"flow_key":         def.Key,
			"subject_kind":     string(subject.Kind),
			"subject_id":       subject.ID,
			"percent":          progress.Percent,
			"total_weight":     progress.TotalWeight,
			"completed_weight": progress.CompletedWeight,
		})
	}

	return progress, nil
}

func isFlowCompleteWithStates(def FlowDef, subject Subject, attrs map[string]any, stateByStep map[string]StepState) bool {
	applicable := 0
	for _, step := range def.Steps {
		if step.Condition != nil && !step.Condition(subject, attrs) {
			continue
		}
		applicable++
		st, ok := stateByStep[step.Key]
		if !ok {
			return false
		}
		if st.Status == StepStatusCompleted {
			continue
		}
		if st.Status == StepStatusSkipped && !step.Required {
			continue
		}
		return false
	}
	return applicable > 0
}
