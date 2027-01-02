package guardrails

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai"
)

// GuardedProvider encapsula qualquer ai.Provider aplicando politicas de
// seguranca fail-closed em entrada e saida.
type GuardedProvider struct {
	inner     ai.Provider
	name      string
	pipeline  *Pipeline
	pii       *PIIRedactor
	injection *InjectionGuard
	output    *OutputGuard
	audit     AuditHook
}

var _ ai.Provider = (*GuardedProvider)(nil)

// Option configura um GuardedProvider.
type Option func(*GuardedProvider)

// WithName define um nome customizado para o provedor encapsulado.
func WithName(name string) Option {
	return func(p *GuardedProvider) {
		if name != "" {
			p.name = name
		}
	}
}

// WithPipeline configura o Pipeline de regras customizadas.
func WithPipeline(pl *Pipeline) Option {
	return func(p *GuardedProvider) {
		p.pipeline = pl
	}
}

// WithPIIRedactor configura o redator e restaurador de PII.
func WithPIIRedactor(r *PIIRedactor) Option {
	return func(p *GuardedProvider) {
		p.pii = r
	}
}

// WithInjectionGuard configura o detector de prompt injection.
func WithInjectionGuard(g *InjectionGuard) Option {
	return func(p *GuardedProvider) {
		p.injection = g
	}
}

// WithOutputGuard configura o validador de saida com suporte a auto-retry.
func WithOutputGuard(g *OutputGuard) Option {
	return func(p *GuardedProvider) {
		p.output = g
	}
}

// WithAuditHook registra um hook chamado em bloqueios, redacoes ou alertas.
func WithAuditHook(hook AuditHook) Option {
	return func(p *GuardedProvider) {
		p.audit = hook
	}
}

// Wrap cria um GuardedProvider envolvendo inner. Retorna ErrNilProvider se
// inner for nulo.
func Wrap(inner ai.Provider, opts ...Option) (*GuardedProvider, error) {
	if inner == nil {
		return nil, ErrNilProvider
	}
	gp := &GuardedProvider{
		inner: inner,
		name:  "guarded:" + inner.Name(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(gp)
		}
	}
	return gp, nil
}

// Name implementa ai.Provider.
func (p *GuardedProvider) Name() string {
	return p.name
}

// Chat executa o fluxo completo de guardrails sobre uma requisicao:
//  1. InputRules + InjectionGuard + PIIRedactor.RedactRequest
//  2. Chamada ao ai.Provider interno
//  3. OutputRules + OutputGuard (com auto-retry ate MaxRetries)
//  4. Restauracao opcional de PII (RestoreOnOutput)
//  5. Disparo de AuditHook em qualquer bloqueio, redacao ou alerta.
func (p *GuardedProvider) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	inputReport := GuardReport{Direction: DirectionInput}
	curReq := req.Clone()

	if p.pipeline != nil {
		next, rep, err := p.pipeline.RunInput(ctx, curReq)
		inputReport.Merge(rep)
		if err != nil {
			p.emitAudit(ctx, inputReport)
			return ai.ChatResponse{}, err
		}
		curReq = next
	}

	if p.injection != nil {
		next, rep, err := p.injection.CheckRequest(ctx, curReq)
		inputReport.Merge(rep)
		if err != nil {
			p.emitAudit(ctx, inputReport)
			return ai.ChatResponse{}, err
		}
		curReq = next
	}

	var redactionMap *RedactionMap
	if p.pii != nil {
		next, m, rep := p.pii.RedactRequest(curReq)
		redactionMap = m
		inputReport.Merge(rep)
		curReq = next
	}

	if inputReport.Blocked || inputReport.Modified || inputReport.HasFindings() {
		p.emitAudit(ctx, inputReport)
	}

	maxRetries := 0
	if p.output != nil && p.output.MaxRetries > 0 {
		maxRetries = p.output.MaxRetries
	}

	attemptReq := curReq
	var lastErr error
	outputReport := GuardReport{Direction: DirectionOutput}

	for attempt := 0; attempt <= maxRetries; attempt++ {
		resp, err := p.inner.Chat(ctx, attemptReq)
		if err != nil {
			return ai.ChatResponse{}, err
		}

		attemptReport := GuardReport{
			Direction: DirectionOutput,
			Retries:   attempt,
		}

		if p.pipeline != nil {
			nextResp, rep, err := p.pipeline.RunOutput(ctx, req, resp)
			attemptReport.Merge(rep)
			if err != nil {
				outputReport = attemptReport
				lastErr = err
				if attempt == maxRetries {
					p.emitAudit(ctx, outputReport)
					return ai.ChatResponse{}, err
				}
				attemptReq = appendFeedback(attemptReq, resp.Message, "A resposta anterior violou uma regra de saida. Reescreva em conformidade.")
				continue
			}
			resp = nextResp
		}

		if p.output != nil {
			rep, err := p.output.Validate(ctx, req, resp)
			attemptReport.Merge(rep)
			if err != nil {
				outputReport = attemptReport
				lastErr = err
				if attempt == maxRetries {
					p.emitAudit(ctx, outputReport)
					return ai.ChatResponse{}, fmt.Errorf("%w: %w", ErrOutputValidationFailed, err)
				}
				attemptReq = appendFeedback(attemptReq, resp.Message, p.output.correctionFeedback(rep))
				continue
			}
		}

		if p.pii != nil && p.pii.RestoreOnOutput() && redactionMap != nil {
			resp = p.pii.RestoreResponse(resp, redactionMap)
		}

		if attemptReport.Blocked || attemptReport.Modified || attemptReport.HasFindings() || attemptReport.Retries > 0 {
			p.emitAudit(ctx, attemptReport)
		}
		return resp, nil
	}

	p.emitAudit(ctx, outputReport)
	return ai.ChatResponse{}, fmt.Errorf("%w: %w", ErrOutputValidationFailed, lastErr)
}

func appendFeedback(req ai.ChatRequest, lastAssistant ai.Message, feedback string) ai.ChatRequest {
	next := req.Clone()
	next.Messages = append(next.Messages, lastAssistant, ai.UserMessage(feedback))
	return next
}

func (p *GuardedProvider) emitAudit(ctx context.Context, report GuardReport) {
	if p.audit == nil {
		return
	}
	p.audit(ctx, report)
}
