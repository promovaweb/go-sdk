package guardrails

import (
	"context"

	"github.com/promovaweb/go-sdk/ai"
)

// InputRule define uma regra customizada executada antes do envio ao modelo.
type InputRule interface {
	ApplyInput(ctx context.Context, req ai.ChatRequest) (ai.ChatRequest, GuardReport, error)
}

// OutputRule define uma regra customizada executada sobre a resposta do modelo.
type OutputRule interface {
	ApplyOutput(ctx context.Context, req ai.ChatRequest, resp ai.ChatResponse) (ai.ChatResponse, GuardReport, error)
}

// Pipeline compoe regras de entrada e saida em ordem deterministica.
type Pipeline struct {
	InputRules  []InputRule
	OutputRules []OutputRule
}

// NewPipeline cria um Pipeline vazio pronto para composicao de regras.
func NewPipeline(input []InputRule, output []OutputRule) *Pipeline {
	return &Pipeline{
		InputRules:  input,
		OutputRules: output,
	}
}

// RunInput executa todas as InputRules em sequencia.
func (p *Pipeline) RunInput(ctx context.Context, req ai.ChatRequest) (ai.ChatRequest, GuardReport, error) {
	report := GuardReport{Direction: DirectionInput}
	if p == nil || len(p.InputRules) == 0 {
		return req, report, nil
	}
	cur := req
	for _, rule := range p.InputRules {
		if rule == nil {
			continue
		}
		next, rep, err := rule.ApplyInput(ctx, cur)
		report.Merge(rep)
		if err != nil {
			return next, report, err
		}
		cur = next
	}
	return cur, report, nil
}

// RunOutput executa todas as OutputRules em sequencia.
func (p *Pipeline) RunOutput(ctx context.Context, req ai.ChatRequest, resp ai.ChatResponse) (ai.ChatResponse, GuardReport, error) {
	report := GuardReport{Direction: DirectionOutput}
	if p == nil || len(p.OutputRules) == 0 {
		return resp, report, nil
	}
	cur := resp
	for _, rule := range p.OutputRules {
		if rule == nil {
			continue
		}
		next, rep, err := rule.ApplyOutput(ctx, req, cur)
		report.Merge(rep)
		if err != nil {
			return next, report, err
		}
		cur = next
	}
	return cur, report, nil
}
