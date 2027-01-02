package assistants

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/promovaweb/go-sdk/ai"
)

// ComplexityTier represents the complexity tier assigned to an ai.ChatRequest.
type ComplexityTier string

const (
	// TierFast targets fast, low-cost models for straightforward single-turn or light requests.
	TierFast ComplexityTier = "fast"

	// TierStrong targets frontier reasoning models for deep multi-tool, long-context,
	// structured-schema, or analytical requests.
	TierStrong ComplexityTier = "strong"
)

// Valid reports whether t is TierFast or TierStrong.
func (t ComplexityTier) Valid() bool {
	return t == TierFast || t == TierStrong
}

// Classification explains why a ChatRequest was routed to TierFast or TierStrong.
type Classification struct {
	Tier    ComplexityTier `json:"tier"`
	Score   int            `json:"score"`
	Reasons []string       `json:"reasons,omitempty"`
}

// ClassifierFunc classifies an incoming ai.ChatRequest into a ComplexityTier.
type ClassifierFunc func(ctx context.Context, req ai.ChatRequest) Classification

// HeuristicConfig tunes the deterministic complexity classifier.
type HeuristicConfig struct {
	// MaxFastMessages triggers TierStrong points when len(req.Messages) exceeds this threshold.
	// Defaults to 10.
	MaxFastMessages int

	// MaxFastInputChars triggers TierStrong points when total message rune count exceeds this threshold.
	// Defaults to 3500.
	MaxFastInputChars int

	// MaxFastTools triggers TierStrong points when len(req.Tools) exceeds this threshold.
	// Defaults to 3.
	MaxFastTools int

	// StrongScoreThreshold is the cumulative heuristic score that upgrades a request to TierStrong.
	// Defaults to 2.
	StrongScoreThreshold int

	// StrongOnJSONSchema upgrades requests with a non-empty JSONSchema (+1 score by default, or immediate if StrongScoreThreshold <= 1).
	StrongOnJSONSchema bool

	// StrongOnMultimodal upgrades requests containing image/audio attachments (+2 score).
	StrongOnMultimodal bool

	// ReasoningKeywords lists case-insensitive phrases (PT-BR and EN) that indicate analytical,
	// architectural, debugging, legal/financial, or step-by-step reasoning tasks.
	ReasoningKeywords []string
}

// DefaultReasoningKeywords returns the default PT-BR and EN keywords indicative
// of complex reasoning or multi-step synthesis.
func DefaultReasoningKeywords() []string {
	return []string{
		"passo a passo",
		"raciocine",
		"analise profundamente",
		"análise profunda",
		"arquitetura",
		"refatore",
		"causa raiz",
		"trade-off",
		"comparativo detalhado",
		"auditoria",
		"step by step",
		"deep analysis",
		"root cause",
		"architecture",
		"refactor",
		"prove that",
		"complex",
	}
}

// DefaultHeuristicConfig returns balanced deterministic thresholds for TierFast vs TierStrong.
func DefaultHeuristicConfig() HeuristicConfig {
	return HeuristicConfig{
		MaxFastMessages:      10,
		MaxFastInputChars:    3500,
		MaxFastTools:         3,
		StrongScoreThreshold: 2,
		StrongOnJSONSchema:   true,
		StrongOnMultimodal:   true,
		ReasoningKeywords:    DefaultReasoningKeywords(),
	}
}

// NewHeuristicClassifier builds a deterministic, zero-latency ClassifierFunc from cfg.
func NewHeuristicClassifier(cfg HeuristicConfig) ClassifierFunc {
	if cfg.MaxFastMessages <= 0 {
		cfg.MaxFastMessages = 10
	}
	if cfg.MaxFastInputChars <= 0 {
		cfg.MaxFastInputChars = 3500
	}
	if cfg.MaxFastTools < 0 {
		cfg.MaxFastTools = 3
	}
	if cfg.StrongScoreThreshold <= 0 {
		cfg.StrongScoreThreshold = 2
	}
	keywords := make([]string, 0, len(cfg.ReasoningKeywords))
	for _, kw := range cfg.ReasoningKeywords {
		trimmed := strings.ToLower(strings.TrimSpace(kw))
		if trimmed != "" {
			keywords = append(keywords, trimmed)
		}
	}

	return func(_ context.Context, req ai.ChatRequest) Classification {
		if hint := strings.ToLower(strings.TrimSpace(req.Metadata["complexity_tier"])); hint != "" {
			switch ComplexityTier(hint) {
			case TierFast:
				return Classification{Tier: TierFast, Score: 0, Reasons: []string{"metadata_override:fast"}}
			case TierStrong:
				return Classification{Tier: TierStrong, Score: cfg.StrongScoreThreshold, Reasons: []string{"metadata_override:strong"}}
			}
		}

		var (
			score     int
			reasons   []string
			totalChar int
			toolCalls int
			hasMedia  bool
			lastUser  string
		)

		for _, m := range req.Messages {
			txt := m.Text()
			totalChar += utf8.RuneCountInString(txt)
			toolCalls += len(m.ToolCalls)
			if m.Role == ai.RoleUser && txt != "" {
				lastUser = txt
			}
			for _, p := range m.Parts {
				if p.Type == ai.PartImageURL || p.Type == ai.PartAudio {
					hasMedia = true
				}
			}
		}

		if len(req.Messages) > cfg.MaxFastMessages {
			score += 2
			reasons = append(reasons, fmt.Sprintf("messages>%d", cfg.MaxFastMessages))
		}
		if totalChar > cfg.MaxFastInputChars {
			score += 2
			reasons = append(reasons, fmt.Sprintf("chars>%d", cfg.MaxFastInputChars))
		}
		if len(req.Tools) > cfg.MaxFastTools {
			score += 2
			reasons = append(reasons, fmt.Sprintf("tools>%d", cfg.MaxFastTools))
		} else if len(req.Tools) > 0 && toolCalls > 0 {
			score++
			reasons = append(reasons, "active_tool_loop")
		}
		if cfg.StrongOnJSONSchema && len(req.JSONSchema) > 0 {
			score++
			reasons = append(reasons, "json_schema")
		}
		if cfg.StrongOnMultimodal && hasMedia {
			score += 2
			reasons = append(reasons, "multimodal_input")
		}

		if lastUser != "" && len(keywords) > 0 {
			lowerUser := strings.ToLower(lastUser)
			matched := 0
			for _, kw := range keywords {
				if strings.Contains(lowerUser, kw) {
					matched++
					reasons = append(reasons, "keyword:"+kw)
					if matched >= 2 {
						break
					}
				}
			}
			if matched == 1 {
				score += 2
			} else if matched >= 2 {
				score += 3
			}
		}

		tier := TierFast
		if score >= cfg.StrongScoreThreshold {
			tier = TierStrong
		}
		return Classification{
			Tier:    tier,
			Score:   score,
			Reasons: reasons,
		}
	}
}

// DecisionHook is called after ComplexityRouter classifies a ChatRequest or Stream request.
type DecisionHook func(ctx context.Context, decision Classification, providerName, model string)

// RouterOption configures a ComplexityRouter.
type RouterOption func(*ComplexityRouter)

// WithRouterName overrides the Name() reported by ComplexityRouter as an ai.Provider.
func WithRouterName(name string) RouterOption {
	return func(r *ComplexityRouter) {
		if strings.TrimSpace(name) != "" {
			r.name = strings.TrimSpace(name)
		}
	}
}

// WithFastModel overrides ChatRequest.Model when routing to TierFast.
func WithFastModel(model string) RouterOption {
	return func(r *ComplexityRouter) {
		r.fastModel = strings.TrimSpace(model)
	}
}

// WithStrongModel overrides ChatRequest.Model when routing to TierStrong.
func WithStrongModel(model string) RouterOption {
	return func(r *ComplexityRouter) {
		r.strongModel = strings.TrimSpace(model)
	}
}

// WithClassifier plugs a custom ClassifierFunc into ComplexityRouter.
func WithClassifier(fn ClassifierFunc) RouterOption {
	return func(r *ComplexityRouter) {
		if fn != nil {
			r.classifier = fn
		}
	}
}

// WithHeuristics configures deterministic heuristic thresholds on ComplexityRouter.
func WithHeuristics(cfg HeuristicConfig) RouterOption {
	return func(r *ComplexityRouter) {
		r.classifier = NewHeuristicClassifier(cfg)
	}
}

// WithFallbackToStrong enables automatic fallback to the TierStrong provider if
// the TierFast provider returns an error during Chat.
func WithFallbackToStrong(enabled bool) RouterOption {
	return func(r *ComplexityRouter) {
		r.fallbackToStrong = enabled
	}
}

// WithDecisionHook attaches an observability callback invoked on every routing decision.
func WithDecisionHook(fn DecisionHook) RouterOption {
	return func(r *ComplexityRouter) {
		r.decisionHook = fn
	}
}

// RouterStats reports atomic routing counters collected by ComplexityRouter.
type RouterStats struct {
	FastCalls     int64 `json:"fast_calls"`
	StrongCalls   int64 `json:"strong_calls"`
	FallbackCalls int64 `json:"fallback_calls"`
}

// ComplexityRouter implements ai.Provider and ai.StreamProvider, dynamically
// routing each request between a fast/economical provider (TierFast) and a
// frontier reasoning provider (TierStrong).
type ComplexityRouter struct {
	name             string
	fast             ai.Provider
	strong           ai.Provider
	fastModel        string
	strongModel      string
	classifier       ClassifierFunc
	fallbackToStrong bool
	decisionHook     DecisionHook

	fastCalls     atomic.Int64
	strongCalls   atomic.Int64
	fallbackCalls atomic.Int64
}

var (
	_ ai.Provider       = (*ComplexityRouter)(nil)
	_ ai.StreamProvider = (*ComplexityRouter)(nil)
)

// NewComplexityRouter creates a ComplexityRouter backed by fast and strong providers.
// Both fast and strong must be non-nil (they may point to the same ai.Provider
// when WithFastModel and WithStrongModel differentiate models on one provider).
func NewComplexityRouter(fast, strong ai.Provider, opts ...RouterOption) (*ComplexityRouter, error) {
	if fast == nil || strong == nil {
		return nil, ErrNilProvider
	}
	cr := &ComplexityRouter{
		name:       "complexity-router",
		fast:       fast,
		strong:     strong,
		classifier: NewHeuristicClassifier(DefaultHeuristicConfig()),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(cr)
		}
	}
	return cr, nil
}

// Name returns the provider identifier of the ComplexityRouter.
func (r *ComplexityRouter) Name() string {
	return r.name
}

// Classify evaluates req without invoking any underlying model provider.
func (r *ComplexityRouter) Classify(ctx context.Context, req ai.ChatRequest) Classification {
	decision := r.classifier(ctx, req)
	if !decision.Tier.Valid() {
		decision.Tier = TierFast
	}
	decision.Reasons = slices.Clone(decision.Reasons)
	return decision
}

// Stats returns a snapshot of TierFast, TierStrong, and fallback call counters.
func (r *ComplexityRouter) Stats() RouterStats {
	return RouterStats{
		FastCalls:     r.fastCalls.Load(),
		StrongCalls:   r.strongCalls.Load(),
		FallbackCalls: r.fallbackCalls.Load(),
	}
}

// Chat classifies req into TierFast or TierStrong, annotates request metadata,
// overrides the target model when configured, and delegates to the chosen provider.
func (r *ComplexityRouter) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	if err := ctx.Err(); err != nil {
		return ai.ChatResponse{}, err
	}

	decision := r.Classify(ctx, req)
	target, prepared := r.prepareTarget(req, decision)

	if decision.Tier == TierStrong {
		r.strongCalls.Add(1)
	} else {
		r.fastCalls.Add(1)
	}

	if r.decisionHook != nil {
		r.decisionHook(ctx, decision, target.Name(), prepared.Model)
	}

	resp, err := target.Chat(ctx, prepared)
	if err == nil {
		if resp.Provider == "" {
			resp.Provider = target.Name()
		}
		if resp.Model == "" {
			resp.Model = prepared.Model
		}
		return resp, nil
	}

	if decision.Tier == TierFast && r.fallbackToStrong && ctx.Err() == nil {
		r.fallbackCalls.Add(1)
		fbDecision := Classification{
			Tier:    TierStrong,
			Score:   decision.Score,
			Reasons: append(slices.Clone(decision.Reasons), "fallback_from_fast_error"),
		}
		strongTarget, strongReq := r.prepareTarget(req, fbDecision)
		if r.decisionHook != nil {
			r.decisionHook(ctx, fbDecision, strongTarget.Name(), strongReq.Model)
		}
		fbResp, fbErr := strongTarget.Chat(ctx, strongReq)
		if fbErr == nil {
			if fbResp.Provider == "" {
				fbResp.Provider = strongTarget.Name()
			}
			if fbResp.Model == "" {
				fbResp.Model = strongReq.Model
			}
			return fbResp, nil
		}
	}

	return ai.ChatResponse{}, err
}

// Stream classifies req and delegates streaming to the selected TierFast or TierStrong
// provider if it implements ai.StreamProvider; otherwise it falls back to emitting
// a single-chunk stream via Chat.
func (r *ComplexityRouter) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	decision := r.Classify(ctx, req)
	target, prepared := r.prepareTarget(req, decision)

	if decision.Tier == TierStrong {
		r.strongCalls.Add(1)
	} else {
		r.fastCalls.Add(1)
	}

	if r.decisionHook != nil {
		r.decisionHook(ctx, decision, target.Name(), prepared.Model)
	}

	if sp, ok := target.(ai.StreamProvider); ok {
		return sp.Stream(ctx, prepared)
	}

	resp, err := target.Chat(ctx, prepared)
	if err != nil {
		return nil, err
	}
	ch := make(chan ai.StreamChunk, 1)
	usage := resp.Usage
	ch <- ai.StreamChunk{
		Delta:        resp.Message.Text(),
		ToolCalls:    resp.Message.Clone().ToolCalls,
		FinishReason: resp.FinishReason,
		Usage:        &usage,
	}
	close(ch)
	return ch, nil
}

func (r *ComplexityRouter) prepareTarget(req ai.ChatRequest, decision Classification) (ai.Provider, ai.ChatRequest) {
	cloned := req.Clone()
	if cloned.Metadata == nil {
		cloned.Metadata = make(map[string]string, 1)
	}
	cloned.Metadata["routed_tier"] = string(decision.Tier)

	if decision.Tier == TierStrong {
		if r.strongModel != "" {
			cloned.Model = r.strongModel
		}
		return r.strong, cloned
	}

	if r.fastModel != "" {
		cloned.Model = r.fastModel
	}
	return r.fast, cloned
}
