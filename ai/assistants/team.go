package assistants

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/core/tenant"
)

const (
	// DefaultMinScore is the default passing score (0..100) in Maker-Checker mode.
	DefaultMinScore = 80

	// DefaultMaxRevisions is the default number of revision rounds after the initial draft.
	DefaultMaxRevisions = 2
)

// Specialist describes a domain-specialist agent available to an AgentTeam.
type Specialist struct {
	ID          string            `json:"id"`
	AgentID     string            `json:"agent_id"`
	Role        string            `json:"role"`
	Description string            `json:"description,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// Clone returns a defensive copy of Specialist.
func (s Specialist) Clone() Specialist {
	cp := s
	cp.Metadata = maps.Clone(s.Metadata)
	return cp
}

// Subtask represents a unit of work delegated to a Specialist during RunSupervisor.
type Subtask struct {
	SpecialistID string            `json:"specialist_id"`
	Task         string            `json:"task"`
	ExtraContext map[string]string `json:"extra_context,omitempty"`
}

// SpecialistResult captures the outcome of a single specialist subtask execution.
type SpecialistResult struct {
	Index        int              `json:"index"`
	SpecialistID string           `json:"specialist_id"`
	AgentID      string           `json:"agent_id"`
	Role         string           `json:"role"`
	Task         string           `json:"task"`
	Result       agents.RunResult `json:"result"`
	Err          error            `json:"-"`
	Error        string           `json:"error,omitempty"`
}

// TaskPlanner decomposes an objective into parallel Subtask assignments.
type TaskPlanner func(ctx context.Context, req SupervisorRequest, specialists []Specialist) ([]Subtask, ai.Usage, error)

// ResultAggregator consolidates parallel SpecialistResult outputs into a final response.
type ResultAggregator func(ctx context.Context, req SupervisorRequest, outputs []SpecialistResult) (string, ai.Usage, error)

// SupervisorRequest configures a Supervisor + Specialists execution on AgentTeam.
type SupervisorRequest struct {
	SupervisorAgentID string
	SessionID         string
	Objective         string
	Subtasks          []Subtask
	SpecialistIDs     []string
	ExtraContext      map[string]string
	Planner           TaskPlanner
	Aggregator        ResultAggregator
	MaxConcurrency    int
	FailFast          bool
}

// SupervisorResult consolidates the final synthesized response, individual specialist
// results, citations, aggregated token/cost usage, and wall-clock duration.
type SupervisorResult struct {
	Content           string               `json:"content"`
	Subtasks          []Subtask            `json:"subtasks"`
	SpecialistResults []SpecialistResult   `json:"specialist_results"`
	Citations         []agents.KnowledgeHit `json:"citations,omitempty"`
	TotalUsage        ai.Usage             `json:"total_usage"`
	Duration          time.Duration        `json:"duration"`
}

// ReviewEvaluation represents the structured verdict produced by a Checker agent.
type ReviewEvaluation struct {
	Score    int      `json:"score"`
	Approved bool     `json:"approved"`
	Feedback string   `json:"feedback"`
	Violations []string `json:"violations,omitempty"`
}

// CheckerEvaluator parses or computes a ReviewEvaluation for a Maker draft.
type CheckerEvaluator func(ctx context.Context, req MakerCheckerRequest, draft string, round int) (ReviewEvaluation, agents.RunResult, error)

// RevisionRecord captures one Maker generation and Checker review iteration.
type RevisionRecord struct {
	Round         int              `json:"round"`
	Draft         string           `json:"draft"`
	Evaluation    ReviewEvaluation `json:"evaluation"`
	MakerResult   agents.RunResult `json:"maker_result"`
	CheckerResult agents.RunResult `json:"checker_result"`
}

// HandoffSummary is a structured human-escalation payload ready to be attached as
// an internal note, ticket draft, or chat assignment in modules/chat and modules/tickets.
type HandoffSummary struct {
	TenantID          string            `json:"tenant_id"`
	Reason            string            `json:"reason"`
	RecommendedQueue  string            `json:"recommended_queue,omitempty"`
	Priority          string            `json:"priority"`
	Objective         string            `json:"objective"`
	LastDraft         string            `json:"last_draft"`
	LastScore         int               `json:"last_score"`
	MinScore          int               `json:"min_score"`
	Attempts          int               `json:"attempts"`
	CheckerFeedback   string            `json:"checker_feedback,omitempty"`
	PolicyViolations  []string          `json:"policy_violations,omitempty"`
	SuggestedInternalNote string        `json:"suggested_internal_note"`
	Metadata          map[string]string `json:"metadata,omitempty"`
	CreatedAt         time.Time         `json:"created_at"`
}

// MakerCheckerRequest configures a Maker-Checker quality loop on AgentTeam.
type MakerCheckerRequest struct {
	MakerAgentID     string
	CheckerAgentID   string
	SessionID        string
	Input            string
	Rubric           string
	Policies         []string
	MinScore         int
	MaxRevisions     int
	HandoffOnFailure bool
	RecommendedQueue string
	Priority         string
	ExtraContext     map[string]string
	Metadata         map[string]string
	Evaluator        CheckerEvaluator
}

// MakerCheckerResult holds the final outcome of RunMakerChecker, including revision
// history, aggregated usage, and an optional HandoffSummary when escalation occurs.
type MakerCheckerResult struct {
	Content    string           `json:"content"`
	Approved   bool             `json:"approved"`
	FinalScore int              `json:"final_score"`
	Rounds     int              `json:"rounds"`
	History    []RevisionRecord `json:"history"`
	Handoff    *HandoffSummary  `json:"handoff,omitempty"`
	TotalUsage ai.Usage         `json:"total_usage"`
	Duration   time.Duration    `json:"duration"`
}

// TeamOption configures an AgentTeam.
type TeamOption func(*AgentTeam)

// WithTeamClock overrides the clock used for timing and HandoffSummary timestamps.
func WithTeamClock(clock func() time.Time) TeamOption {
	return func(t *AgentTeam) {
		if clock != nil {
			t.clock = clock
		}
	}
}

// AgentTeam orchestrates multi-agent collaboration patterns (Supervisor + Parallel
// Specialists and Maker-Checker with structured human handoff) with strict
// per-tenant isolation.
type AgentTeam struct {
	runner *agents.Runner
	clock  func() time.Time

	mu          sync.RWMutex
	specialists map[string]map[string]Specialist // tenantID -> specialistID -> Specialist
}

// NewAgentTeam creates a multi-tenant AgentTeam backed by runner.
func NewAgentTeam(runner *agents.Runner, opts ...TeamOption) (*AgentTeam, error) {
	if runner == nil {
		return nil, ErrNilRunner
	}
	team := &AgentTeam{
		runner:      runner,
		clock:       func() time.Time { return time.Now().UTC() },
		specialists: make(map[string]map[string]Specialist),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(team)
		}
	}
	return team, nil
}

// RegisterSpecialist registers or updates a Specialist in the namespace of the
// tenant present in ctx (fail-closed via tenant.Require).
func (t *AgentTeam) RegisterSpecialist(ctx context.Context, spec Specialist) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	spec.ID = strings.TrimSpace(spec.ID)
	spec.AgentID = strings.TrimSpace(spec.AgentID)
	spec.Role = strings.TrimSpace(spec.Role)
	if spec.ID == "" || spec.AgentID == "" {
		return fmt.Errorf("%w: specialist ID and AgentID are required", ErrInvalidConfig)
	}
	if spec.Role == "" {
		spec.Role = spec.ID
	}
	if _, err := t.runner.GetAgent(ctx, spec.AgentID); err != nil {
		return err
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	byTenant := t.specialists[tenantID]
	if byTenant == nil {
		byTenant = make(map[string]Specialist)
		t.specialists[tenantID] = byTenant
	}
	byTenant[spec.ID] = spec.Clone()
	return nil
}

// ListSpecialists returns all registered specialists for the tenant in ctx, sorted by ID.
func (t *AgentTeam) ListSpecialists(ctx context.Context) ([]Specialist, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	t.mu.RLock()
	defer t.mu.RUnlock()

	byTenant := t.specialists[tenantID]
	if len(byTenant) == 0 {
		return nil, nil
	}
	out := make([]Specialist, 0, len(byTenant))
	for _, sp := range byTenant {
		out = append(out, sp.Clone())
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// RunSupervisor coordinates parallel specialist executions for Objective and
// consolidates their answers into a unified response.
func (t *AgentTeam) RunSupervisor(ctx context.Context, req SupervisorRequest) (SupervisorResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return SupervisorResult{}, err
	}
	if strings.TrimSpace(req.Objective) == "" && len(req.Subtasks) == 0 {
		return SupervisorResult{}, fmt.Errorf("%w: objective or explicit subtasks are required", ErrInvalidConfig)
	}

	start := t.clock()
	specMap, available := t.resolveSpecialists(tenantID, req.SpecialistIDs)
	if len(available) == 0 {
		return SupervisorResult{}, ErrNoSpecialists
	}

	var totalUsage ai.Usage
	subtasks := slices.Clone(req.Subtasks)

	if len(subtasks) == 0 {
		switch {
		case req.Planner != nil:
			planned, u, pErr := req.Planner(ctx, req, available)
			if pErr != nil {
				return SupervisorResult{}, pErr
			}
			totalUsage = totalUsage.Add(u)
			subtasks = planned
		case strings.TrimSpace(req.SupervisorAgentID) != "":
			planned, u, pErr := t.planWithSupervisorAgent(ctx, req, available)
			if pErr != nil {
				return SupervisorResult{}, pErr
			}
			totalUsage = totalUsage.Add(u)
			subtasks = planned
		default:
			subtasks = make([]Subtask, len(available))
			for i, sp := range available {
				subtasks[i] = Subtask{
					SpecialistID: sp.ID,
					Task:         req.Objective,
				}
			}
		}
	}

	if len(subtasks) == 0 {
		return SupervisorResult{}, ErrNoSpecialists
	}

	for _, st := range subtasks {
		if _, ok := specMap[strings.TrimSpace(st.SpecialistID)]; !ok {
			return SupervisorResult{}, fmt.Errorf("%w: unknown specialist %q", ErrNoSpecialists, st.SpecialistID)
		}
	}

	execCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	maxConc := req.MaxConcurrency
	if maxConc <= 0 || maxConc > len(subtasks) {
		maxConc = len(subtasks)
	}
	sem := make(chan struct{}, maxConc)

	results := make([]SpecialistResult, len(subtasks))
	var (
		wg       sync.WaitGroup
		errMu    sync.Mutex
		firstErr error
	)

	for i, st := range subtasks {
		wg.Add(1)
		go func(idx int, task Subtask) {
			defer wg.Done()

			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-execCtx.Done():
				results[idx] = SpecialistResult{
					Index:        idx,
					SpecialistID: task.SpecialistID,
					Task:         task.Task,
					Err:          execCtx.Err(),
					Error:        execCtx.Err().Error(),
				}
				return
			}

			sp := specMap[strings.TrimSpace(task.SpecialistID)]
			extra := maps.Clone(req.ExtraContext)
			if len(task.ExtraContext) > 0 {
				if extra == nil {
					extra = make(map[string]string, len(task.ExtraContext))
				}
				maps.Copy(extra, task.ExtraContext)
			}
			if extra == nil {
				extra = make(map[string]string, 2)
			}
			extra["specialist_id"] = sp.ID
			extra["specialist_role"] = sp.Role

			var sessionID string
			if req.SessionID != "" {
				sessionID = fmt.Sprintf("%s:spec:%s:%d", req.SessionID, sp.ID, idx)
			}

			res, runErr := t.runner.Run(execCtx, agents.RunRequest{
				AgentID:      sp.AgentID,
				SessionID:    sessionID,
				Input:        task.Task,
				ExtraContext: extra,
			})
			sr := SpecialistResult{
				Index:        idx,
				SpecialistID: sp.ID,
				AgentID:      sp.AgentID,
				Role:         sp.Role,
				Task:         task.Task,
				Result:       res,
				Err:          runErr,
			}
			if runErr != nil {
				sr.Error = runErr.Error()
				errMu.Lock()
				if firstErr == nil {
					firstErr = runErr
					if req.FailFast {
						cancel()
					}
				}
				errMu.Unlock()
			}
			results[idx] = sr
		}(i, st)
	}
	wg.Wait()

	var allCitations []agents.KnowledgeHit
	var succeededCount int
	for _, sr := range results {
		totalUsage = totalUsage.Add(sr.Result.TotalUsage)
		if len(sr.Result.Citations) > 0 {
			allCitations = append(allCitations, sr.Result.Citations...)
		}
		if sr.Err == nil {
			succeededCount++
		}
	}

	if req.FailFast && firstErr != nil {
		return SupervisorResult{
			Subtasks:          subtasks,
			SpecialistResults: results,
			Citations:         allCitations,
			TotalUsage:        totalUsage,
			Duration:          t.clock().Sub(start),
		}, firstErr
	}
	if succeededCount == 0 && firstErr != nil {
		return SupervisorResult{
			Subtasks:          subtasks,
			SpecialistResults: results,
			Citations:         allCitations,
			TotalUsage:        totalUsage,
			Duration:          t.clock().Sub(start),
		}, firstErr
	}

	var (
		finalContent string
		aggUsage     ai.Usage
		aggErr       error
	)
	switch {
	case req.Aggregator != nil:
		finalContent, aggUsage, aggErr = req.Aggregator(ctx, req, results)
	case strings.TrimSpace(req.SupervisorAgentID) != "":
		finalContent, aggUsage, aggErr = t.aggregateWithSupervisorAgent(ctx, req, results)
	default:
		finalContent = formatDefaultAggregation(results)
	}
	totalUsage = totalUsage.Add(aggUsage)
	if aggErr != nil {
		return SupervisorResult{
			Subtasks:          subtasks,
			SpecialistResults: results,
			Citations:         allCitations,
			TotalUsage:        totalUsage,
			Duration:          t.clock().Sub(start),
		}, aggErr
	}

	return SupervisorResult{
		Content:           finalContent,
		Subtasks:          subtasks,
		SpecialistResults: results,
		Citations:         allCitations,
		TotalUsage:        totalUsage,
		Duration:          t.clock().Sub(start),
	}, nil
}

// RunMakerChecker executes an iterative Maker -> Checker review loop up to
// MaxRevisions. If the score reaches MinScore, the draft is approved. Otherwise,
// when HandoffOnFailure is true (or the Maker/Checker requests human handoff),
// a structured HandoffSummary ready for modules/chat or modules/tickets is returned.
func (t *AgentTeam) RunMakerChecker(ctx context.Context, req MakerCheckerRequest) (MakerCheckerResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return MakerCheckerResult{}, err
	}
	req.MakerAgentID = strings.TrimSpace(req.MakerAgentID)
	req.CheckerAgentID = strings.TrimSpace(req.CheckerAgentID)
	if req.MakerAgentID == "" {
		return MakerCheckerResult{}, fmt.Errorf("%w: MakerAgentID is required", ErrInvalidConfig)
	}
	if req.CheckerAgentID == "" && req.Evaluator == nil {
		return MakerCheckerResult{}, fmt.Errorf("%w: CheckerAgentID or Evaluator is required", ErrInvalidConfig)
	}
	if strings.TrimSpace(req.Input) == "" {
		return MakerCheckerResult{}, fmt.Errorf("%w: input is required", ErrInvalidConfig)
	}

	minScore := req.MinScore
	if minScore <= 0 {
		minScore = DefaultMinScore
	}
	if minScore > 100 {
		minScore = 100
	}
	maxRevisions := req.MaxRevisions
	if maxRevisions < 0 {
		maxRevisions = 0
	}

	start := t.clock()
	var (
		totalUsage ai.Usage
		history    []RevisionRecord
		feedback   string
		violations []string
		lastDraft  string
		lastScore  int
	)

	maxRounds := maxRevisions + 1
	for round := 1; round <= maxRounds; round++ {
		if err := ctx.Err(); err != nil {
			return MakerCheckerResult{}, err
		}

		makerInput := buildMakerPrompt(req.Input, lastDraft, feedback, violations, round)
		var makerSession string
		if req.SessionID != "" {
			makerSession = req.SessionID + ":maker"
		}
		makerRes, mErr := t.runner.Run(ctx, agents.RunRequest{
			AgentID:      req.MakerAgentID,
			SessionID:    makerSession,
			Input:        makerInput,
			ExtraContext: maps.Clone(req.ExtraContext),
		})
		if mErr != nil {
			return MakerCheckerResult{
				Rounds:     round,
				History:    history,
				TotalUsage: totalUsage,
				Duration:   t.clock().Sub(start),
			}, mErr
		}
		totalUsage = totalUsage.Add(makerRes.TotalUsage)
		lastDraft = makerRes.Content

		if makerRes.HandoffRequested {
			reason := makerRes.HandoffReason
			if reason == "" {
				reason = "Maker agent requested human handoff"
			}
			handoff := buildHandoffSummary(tenantID, req, lastDraft, lastScore, minScore, round, reason, feedback, violations, t.clock())
			return MakerCheckerResult{
				Content:    lastDraft,
				Approved:   false,
				FinalScore: lastScore,
				Rounds:     round,
				History:    history,
				Handoff:    &handoff,
				TotalUsage: totalUsage,
				Duration:   t.clock().Sub(start),
			}, nil
		}

		var (
			eval       ReviewEvaluation
			checkerRes agents.RunResult
			cErr       error
		)
		if req.Evaluator != nil {
			eval, checkerRes, cErr = req.Evaluator(ctx, req, lastDraft, round)
		} else {
			eval, checkerRes, cErr = t.evaluateWithCheckerAgent(ctx, req, lastDraft, round, minScore)
		}
		if cErr != nil {
			return MakerCheckerResult{
				Content:    lastDraft,
				Rounds:     round,
				History:    history,
				TotalUsage: totalUsage,
				Duration:   t.clock().Sub(start),
			}, cErr
		}
		totalUsage = totalUsage.Add(checkerRes.TotalUsage)

		eval.Score = clampScore(eval.Score)
		if eval.Score >= minScore {
			eval.Approved = true
		} else {
			eval.Approved = false
		}

		lastScore = eval.Score
		feedback = strings.TrimSpace(eval.Feedback)
		violations = slices.Clone(eval.Violations)

		history = append(history, RevisionRecord{
			Round:         round,
			Draft:         lastDraft,
			Evaluation:    eval,
			MakerResult:   makerRes,
			CheckerResult: checkerRes,
		})

		if checkerRes.HandoffRequested {
			reason := checkerRes.HandoffReason
			if reason == "" {
				reason = "Checker agent requested human handoff"
			}
			handoff := buildHandoffSummary(tenantID, req, lastDraft, lastScore, minScore, round, reason, feedback, violations, t.clock())
			return MakerCheckerResult{
				Content:    lastDraft,
				Approved:   false,
				FinalScore: lastScore,
				Rounds:     round,
				History:    history,
				Handoff:    &handoff,
				TotalUsage: totalUsage,
				Duration:   t.clock().Sub(start),
			}, nil
		}

		if eval.Approved {
			return MakerCheckerResult{
				Content:    lastDraft,
				Approved:   true,
				FinalScore: eval.Score,
				Rounds:     round,
				History:    history,
				TotalUsage: totalUsage,
				Duration:   t.clock().Sub(start),
			}, nil
		}
	}

	reason := fmt.Sprintf("score %d below minimum %d after %d round(s)", lastScore, minScore, maxRounds)
	handoff := buildHandoffSummary(tenantID, req, lastDraft, lastScore, minScore, maxRounds, reason, feedback, violations, t.clock())
	result := MakerCheckerResult{
		Content:    lastDraft,
		Approved:   false,
		FinalScore: lastScore,
		Rounds:     maxRounds,
		History:    history,
		Handoff:    &handoff,
		TotalUsage: totalUsage,
		Duration:   t.clock().Sub(start),
	}
	if req.HandoffOnFailure {
		return result, nil
	}
	return result, fmt.Errorf("%w: %s", ErrQualityThresholdNotMet, reason)
}

func (t *AgentTeam) resolveSpecialists(tenantID string, filterIDs []string) (map[string]Specialist, []Specialist) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	byTenant := t.specialists[tenantID]
	if len(byTenant) == 0 {
		return nil, nil
	}

	allowed := make(map[string]struct{}, len(filterIDs))
	for _, id := range filterIDs {
		trimmed := strings.TrimSpace(id)
		if trimmed != "" {
			allowed[trimmed] = struct{}{}
		}
	}

	specMap := make(map[string]Specialist, len(byTenant))
	list := make([]Specialist, 0, len(byTenant))
	for id, sp := range byTenant {
		if len(allowed) > 0 {
			if _, ok := allowed[id]; !ok {
				continue
			}
		}
		cloned := sp.Clone()
		specMap[id] = cloned
		list = append(list, cloned)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].ID < list[j].ID
	})
	return specMap, list
}

func (t *AgentTeam) planWithSupervisorAgent(
	ctx context.Context,
	req SupervisorRequest,
	available []Specialist,
) ([]Subtask, ai.Usage, error) {
	var sb strings.Builder
	sb.WriteString("Decomponha o objetivo abaixo em subtarefas paralelas para os especialistas disponíveis.\n")
	sb.WriteString("Responda EXCLUSIVAMENTE com um objeto JSON no formato: {\"subtasks\":[{\"specialist_id\":\"...\",\"task\":\"...\"}]}\n\n")
	sb.WriteString("Especialistas disponíveis:\n")
	for _, sp := range available {
		sb.WriteString("- ")
		sb.WriteString(sp.ID)
		sb.WriteString(" (")
		sb.WriteString(sp.Role)
		sb.WriteString(")")
		if sp.Description != "" {
			sb.WriteString(": ")
			sb.WriteString(sp.Description)
		}
		sb.WriteByte('\n')
	}
	sb.WriteString("\nObjetivo:\n")
	sb.WriteString(req.Objective)

	var supSession string
	if req.SessionID != "" {
		supSession = req.SessionID + ":supervisor:plan"
	}
	res, err := t.runner.Run(ctx, agents.RunRequest{
		AgentID:      req.SupervisorAgentID,
		SessionID:    supSession,
		Input:        sb.String(),
		ExtraContext: maps.Clone(req.ExtraContext),
	})
	if err != nil {
		return nil, res.TotalUsage, err
	}

	parsed := parsePlannedSubtasks(res.Content, available, req.Objective)
	return parsed, res.TotalUsage, nil
}

func (t *AgentTeam) aggregateWithSupervisorAgent(
	ctx context.Context,
	req SupervisorRequest,
	outputs []SpecialistResult,
) (string, ai.Usage, error) {
	var sb strings.Builder
	sb.WriteString("Consolide as entregas dos especialistas em uma resposta final clara, coesa e completa.\n\n")
	if strings.TrimSpace(req.Objective) != "" {
		sb.WriteString("Objetivo original:\n")
		sb.WriteString(req.Objective)
		sb.WriteString("\n\n")
	}
	sb.WriteString("Respostas dos especialistas:\n")
	for _, out := range outputs {
		sb.WriteString("### Especialista: ")
		sb.WriteString(out.SpecialistID)
		if out.Role != "" {
			sb.WriteString(" (")
			sb.WriteString(out.Role)
			sb.WriteString(")")
		}
		sb.WriteByte('\n')
		sb.WriteString("Subtarefa: ")
		sb.WriteString(out.Task)
		sb.WriteByte('\n')
		if out.Err != nil {
			sb.WriteString("Erro: ")
			sb.WriteString(out.Err.Error())
			sb.WriteString("\n\n")
			continue
		}
		sb.WriteString("Entrega:\n")
		sb.WriteString(out.Result.Content)
		sb.WriteString("\n\n")
	}

	var supSession string
	if req.SessionID != "" {
		supSession = req.SessionID + ":supervisor:aggregate"
	}
	res, err := t.runner.Run(ctx, agents.RunRequest{
		AgentID:      req.SupervisorAgentID,
		SessionID:    supSession,
		Input:        sb.String(),
		ExtraContext: maps.Clone(req.ExtraContext),
	})
	if err != nil {
		return "", res.TotalUsage, err
	}
	return res.Content, res.TotalUsage, nil
}

func (t *AgentTeam) evaluateWithCheckerAgent(
	ctx context.Context,
	req MakerCheckerRequest,
	draft string,
	round int,
	minScore int,
) (ReviewEvaluation, agents.RunResult, error) {
	var sb strings.Builder
	sb.WriteString("Avalie a entrega gerada contra o pedido original, a rubrica e as políticas obrigatórias.\n")
	sb.WriteString("Responda EXCLUSIVAMENTE em JSON válido com os campos: ")
	sb.WriteString(`{"score":0..100,"approved":true|false,"feedback":"...","violations":["..."]}`)
	sb.WriteString("\nScore mínimo exigido: ")
	sb.WriteString(strconv.Itoa(minScore))
	sb.WriteString("\n\nPedido original:\n")
	sb.WriteString(req.Input)
	if strings.TrimSpace(req.Rubric) != "" {
		sb.WriteString("\n\nRubrica de avaliação:\n")
		sb.WriteString(req.Rubric)
	}
	if len(req.Policies) > 0 {
		sb.WriteString("\n\nPolíticas obrigatórias:\n")
		for _, p := range req.Policies {
			sb.WriteString("- ")
			sb.WriteString(p)
			sb.WriteByte('\n')
		}
	}
	sb.WriteString("\n\nEntrega candidata (rodada ")
	sb.WriteString(strconv.Itoa(round))
	sb.WriteString("):\n")
	sb.WriteString(draft)

	var checkerSession string
	if req.SessionID != "" {
		checkerSession = fmt.Sprintf("%s:checker:%d", req.SessionID, round)
	}
	res, err := t.runner.Run(ctx, agents.RunRequest{
		AgentID:      req.CheckerAgentID,
		SessionID:    checkerSession,
		Input:        sb.String(),
		ExtraContext: maps.Clone(req.ExtraContext),
	})
	if err != nil {
		return ReviewEvaluation{}, res, err
	}

	eval, parseErr := parseReviewEvaluation(res.Content, minScore)
	if parseErr != nil {
		return ReviewEvaluation{}, res, parseErr
	}
	return eval, res, nil
}

func parsePlannedSubtasks(raw string, available []Specialist, fallbackObjective string) []Subtask {
	cleaned := stripJSONFences(raw)
	validIDs := make(map[string]struct{}, len(available))
	for _, sp := range available {
		validIDs[sp.ID] = struct{}{}
	}

	var envelope struct {
		Subtasks []Subtask `json:"subtasks"`
	}
	if err := json.Unmarshal([]byte(cleaned), &envelope); err == nil && len(envelope.Subtasks) > 0 {
		filtered := filterValidSubtasks(envelope.Subtasks, validIDs, fallbackObjective)
		if len(filtered) > 0 {
			return filtered
		}
	}

	var list []Subtask
	if err := json.Unmarshal([]byte(cleaned), &list); err == nil && len(list) > 0 {
		filtered := filterValidSubtasks(list, validIDs, fallbackObjective)
		if len(filtered) > 0 {
			return filtered
		}
	}

	// Deterministic fallback: broadcast the objective to all available specialists.
	fallback := make([]Subtask, len(available))
	for i, sp := range available {
		fallback[i] = Subtask{
			SpecialistID: sp.ID,
			Task:         fallbackObjective,
		}
	}
	return fallback
}

func filterValidSubtasks(in []Subtask, validIDs map[string]struct{}, fallbackTask string) []Subtask {
	out := make([]Subtask, 0, len(in))
	for _, st := range in {
		id := strings.TrimSpace(st.SpecialistID)
		if _, ok := validIDs[id]; !ok {
			continue
		}
		task := strings.TrimSpace(st.Task)
		if task == "" {
			task = fallbackTask
		}
		out = append(out, Subtask{
			SpecialistID: id,
			Task:         task,
			ExtraContext: maps.Clone(st.ExtraContext),
		})
	}
	return out
}

func parseReviewEvaluation(raw string, minScore int) (ReviewEvaluation, error) {
	cleaned := stripJSONFences(raw)
	var eval ReviewEvaluation
	if err := json.Unmarshal([]byte(cleaned), &eval); err != nil {
		return ReviewEvaluation{}, fmt.Errorf("%w: invalid checker evaluation json: %v", ai.ErrInvalidJSON, err)
	}
	eval.Score = clampScore(eval.Score)
	eval.Approved = eval.Score >= minScore
	return eval, nil
}

func stripJSONFences(raw string) string {
	trimmed := strings.TrimSpace(raw)
	start := strings.Index(trimmed, "```")
	if start == -1 {
		return trimmed
	}
	after := trimmed[start+3:]
	if nl := strings.IndexByte(after, '\n'); nl >= 0 {
		after = after[nl+1:]
	}
	if end := strings.Index(after, "```"); end >= 0 {
		return strings.TrimSpace(after[:end])
	}
	return strings.TrimSpace(after)
}

func formatDefaultAggregation(outputs []SpecialistResult) string {
	var sb strings.Builder
	for _, out := range outputs {
		if out.Err != nil {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteString("\n\n")
		}
		sb.WriteString("## ")
		if out.Role != "" {
			sb.WriteString(out.Role)
		} else {
			sb.WriteString(out.SpecialistID)
		}
		sb.WriteByte('\n')
		sb.WriteString(strings.TrimSpace(out.Result.Content))
	}
	return sb.String()
}

func buildMakerPrompt(original, previousDraft, feedback string, violations []string, round int) string {
	if round <= 1 || (strings.TrimSpace(feedback) == "" && len(violations) == 0) {
		return original
	}
	var sb strings.Builder
	sb.WriteString(original)
	sb.WriteString("\n\n---\nRevisão solicitada (rodada ")
	sb.WriteString(strconv.Itoa(round))
	sb.WriteString("):\n")
	if strings.TrimSpace(previousDraft) != "" {
		sb.WriteString("Rascunho anterior:\n")
		sb.WriteString(previousDraft)
		sb.WriteString("\n\n")
	}
	if strings.TrimSpace(feedback) != "" {
		sb.WriteString("Feedback do revisor:\n")
		sb.WriteString(feedback)
		sb.WriteByte('\n')
	}
	if len(violations) > 0 {
		sb.WriteString("Violações apontadas:\n")
		for _, v := range violations {
			sb.WriteString("- ")
			sb.WriteString(v)
			sb.WriteByte('\n')
		}
	}
	sb.WriteString("\nReescreva a resposta corrigindo integralmente todos os pontos acima.")
	return sb.String()
}

func buildHandoffSummary(
	tenantID string,
	req MakerCheckerRequest,
	lastDraft string,
	lastScore int,
	minScore int,
	attempts int,
	reason string,
	feedback string,
	violations []string,
	now time.Time,
) HandoffSummary {
	priority := strings.TrimSpace(req.Priority)
	if priority == "" {
		if len(violations) > 0 || lastScore < minScore/2 {
			priority = "high"
		} else {
			priority = "normal"
		}
	}
	queue := strings.TrimSpace(req.RecommendedQueue)
	if queue == "" {
		queue = "human-review"
	}

	var note strings.Builder
	note.WriteString("[Handoff IA Maker-Checker]\n")
	note.WriteString("Motivo: ")
	note.WriteString(reason)
	note.WriteString("\nScore final: ")
	note.WriteString(strconv.Itoa(lastScore))
	note.WriteString("/")
	note.WriteString(strconv.Itoa(minScore))
	note.WriteString(" após ")
	note.WriteString(strconv.Itoa(attempts))
	note.WriteString(" tentativa(s).")
	if feedback != "" {
		note.WriteString("\nFeedback do Checker: ")
		note.WriteString(feedback)
	}
	if len(violations) > 0 {
		note.WriteString("\nViolações: ")
		note.WriteString(strings.Join(violations, "; "))
	}
	if strings.TrimSpace(lastDraft) != "" {
		note.WriteString("\n\nÚltimo rascunho sugerido:\n")
		note.WriteString(strings.TrimSpace(lastDraft))
	}

	meta := maps.Clone(req.Metadata)
	if meta == nil {
		meta = make(map[string]string, 2)
	}
	meta["maker_agent_id"] = req.MakerAgentID
	if req.CheckerAgentID != "" {
		meta["checker_agent_id"] = req.CheckerAgentID
	}

	return HandoffSummary{
		TenantID:              tenantID,
		Reason:                reason,
		RecommendedQueue:      queue,
		Priority:              priority,
		Objective:             req.Input,
		LastDraft:             lastDraft,
		LastScore:             lastScore,
		MinScore:              minScore,
		Attempts:              attempts,
		CheckerFeedback:       feedback,
		PolicyViolations:      slices.Clone(violations),
		SuggestedInternalNote: note.String(),
		Metadata:              meta,
		CreatedAt:             now,
	}
}

func clampScore(score int) int {
	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}
