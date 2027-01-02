package traces

import (
	"context"
	"maps"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/core/tenant"
)

const defaultPreviewMaxChars = 500

// ProviderOption configura o comportamento de TracedProvider.
type ProviderOption func(*TracedProvider)

// WithPricingTable define a tabela de precos usada para estimar CostMicroCents.
func WithPricingTable(table *PricingTable) ProviderOption {
	return func(p *TracedProvider) {
		if table != nil {
			p.pricing = table
		}
	}
}

// WithRedactor define uma funcao aplicada aos previews de prompt e resposta
// antes de gravar o TraceRecord.
func WithRedactor(fn func(string) string) ProviderOption {
	return func(p *TracedProvider) {
		p.redactor = fn
	}
}

// WithPreviewMaxChars define o limite maximo de caracteres (runes) dos previews.
func WithPreviewMaxChars(max int) ProviderOption {
	return func(p *TracedProvider) {
		if max >= 0 {
			p.previewMaxChars = max
		}
	}
}

// WithClock define o relogio usado para medir latencia, TTFT e CreatedAt.
func WithClock(clock func() time.Time) ProviderOption {
	return func(p *TracedProvider) {
		if clock != nil {
			p.clock = clock
		}
	}
}

// WithOnTrace registra um callback opcional invocado apos a gravacao do trace.
func WithOnTrace(fn func(context.Context, TraceRecord)) ProviderOption {
	return func(p *TracedProvider) {
		p.onTrace = fn
	}
}

// TracedProvider envolve um ai.Provider (e opcionalmente ai.StreamProvider)
// registrando automaticamente latencia, TTFT em streaming, tokens, custo em
// micro-cents inteiros e previews truncados/redigidos no Service.
type TracedProvider struct {
	inner           ai.Provider
	service         *Service
	pricing         *PricingTable
	redactor        func(string) string
	previewMaxChars int
	clock           func() time.Time
	onTrace         func(context.Context, TraceRecord)
}

var (
	_ ai.Provider       = (*TracedProvider)(nil)
	_ ai.StreamProvider = (*TracedProvider)(nil)
)

// NewTracedProvider cria um middleware TracedProvider sobre inner.
func NewTracedProvider(inner ai.Provider, service *Service, opts ...ProviderOption) (*TracedProvider, error) {
	if inner == nil {
		return nil, ErrNilProvider
	}
	if service == nil {
		service = NewService(NewMemoryStore())
	}
	tp := &TracedProvider{
		inner:           inner,
		service:         service,
		pricing:         DefaultPricingTable(),
		previewMaxChars: defaultPreviewMaxChars,
		clock:           func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(tp)
		}
	}
	return tp, nil
}

// Name retorna o nome do provedor encapsulado.
func (p *TracedProvider) Name() string {
	return p.inner.Name()
}

// Chat executa a chamada no provedor encapsulado e grava o TraceRecord.
func (p *TracedProvider) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	start := p.clock()
	resp, err := p.inner.Chat(ctx, req)
	end := p.clock()

	rec := p.baseRecord(ctx, req, start)
	rec.Latency = end.Sub(start)

	if err != nil {
		rec.Status = StatusError
		rec.ErrorMessage = err.Error()
		p.persist(ctx, rec)
		return resp, err
	}

	if resp.Provider != "" {
		rec.Provider = resp.Provider
	}
	if resp.Model != "" {
		rec.Model = resp.Model
	}
	rec.Status = StatusOK
	rec.InputTokens = resp.Usage.InputTokens
	rec.OutputTokens = resp.Usage.OutputTokens
	rec.TotalTokens = resp.Usage.TotalTokens
	if rec.TotalTokens == 0 {
		rec.TotalTokens = rec.InputTokens + rec.OutputTokens
	}
	if resp.Usage.CostMicroCents > 0 {
		rec.CostMicroCents = resp.Usage.CostMicroCents
	} else {
		rec.CostMicroCents = p.pricing.EstimateCost(rec.Provider, rec.Model, rec.InputTokens, rec.OutputTokens, rec.CachedInputTokens)
	}
	rec.ToolCalls = len(resp.Message.ToolCalls)
	rec.ResponsePreview = p.preview(resp.Message.Text())

	p.persist(ctx, rec)
	return resp, nil
}

// Stream executa streaming no provedor encapsulado, mede o TTFT real no primeiro
// chunk e grava o TraceRecord quando o canal e encerrado.
func (p *TracedProvider) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	streamer, ok := p.inner.(ai.StreamProvider)
	if !ok {
		return nil, ai.ErrProviderNotFound
	}
	start := p.clock()
	in, err := streamer.Stream(ctx, req)
	if err != nil {
		rec := p.baseRecord(ctx, req, start)
		rec.Latency = p.clock().Sub(start)
		rec.Status = StatusError
		rec.ErrorMessage = err.Error()
		p.persist(ctx, rec)
		return nil, err
	}

	out := make(chan ai.StreamChunk)
	go func() {
		defer close(out)
		rec := p.baseRecord(ctx, req, start)
		var respBuf strings.Builder
		var gotFirst bool
		var streamErr error

		for chunk := range in {
			if !gotFirst {
				gotFirst = true
				rec.TTFT = p.clock().Sub(start)
			}
			if chunk.Delta != "" {
				respBuf.WriteString(chunk.Delta)
			}
			if len(chunk.ToolCalls) > 0 {
				rec.ToolCalls += len(chunk.ToolCalls)
			}
			if chunk.Usage != nil {
				rec.InputTokens = chunk.Usage.InputTokens
				rec.OutputTokens = chunk.Usage.OutputTokens
				rec.TotalTokens = chunk.Usage.TotalTokens
				if chunk.Usage.CostMicroCents > 0 {
					rec.CostMicroCents = chunk.Usage.CostMicroCents
				}
			}
			if chunk.Err != nil {
				streamErr = chunk.Err
			}
			out <- chunk
		}

		rec.Latency = p.clock().Sub(start)
		if rec.TotalTokens == 0 {
			rec.TotalTokens = rec.InputTokens + rec.OutputTokens
		}
		if rec.CostMicroCents == 0 {
			rec.CostMicroCents = p.pricing.EstimateCost(rec.Provider, rec.Model, rec.InputTokens, rec.OutputTokens, rec.CachedInputTokens)
		}
		rec.ResponsePreview = p.preview(respBuf.String())
		if streamErr != nil {
			rec.Status = StatusError
			rec.ErrorMessage = streamErr.Error()
		} else {
			rec.Status = StatusOK
		}
		p.persist(ctx, rec)
	}()

	return out, nil
}

func (p *TracedProvider) baseRecord(ctx context.Context, req ai.ChatRequest, start time.Time) TraceRecord {
	var meta map[string]string
	if len(req.Metadata) > 0 {
		meta = maps.Clone(req.Metadata)
	}
	var actorID, agentID, sessionID string
	if tm, ok := TraceMetaFromContext(ctx); ok {
		actorID = tm.ActorID
		agentID = tm.AgentID
		sessionID = tm.SessionID
		if len(tm.Metadata) > 0 {
			if meta == nil {
				meta = make(map[string]string, len(tm.Metadata))
			}
			maps.Copy(meta, tm.Metadata)
		}
	}
	return TraceRecord{
		ActorID:       actorID,
		AgentID:       agentID,
		SessionID:     sessionID,
		Provider:      p.inner.Name(),
		Model:         req.Model,
		PromptPreview: p.preview(promptText(req)),
		Metadata:      meta,
		CreatedAt:     start,
	}
}

func (p *TracedProvider) persist(ctx context.Context, rec TraceRecord) {
	if _, err := tenant.Require(ctx); err != nil {
		return
	}
	saved, err := p.service.RecordTrace(ctx, rec)
	if err == nil && p.onTrace != nil {
		p.onTrace(ctx, saved)
	}
}

func (p *TracedProvider) preview(s string) string {
	if p.previewMaxChars == 0 || s == "" {
		return ""
	}
	if p.redactor != nil {
		s = p.redactor(s)
	}
	if utf8.RuneCountInString(s) <= p.previewMaxChars {
		return s
	}
	runes := []rune(s)
	return string(runes[:p.previewMaxChars])
}

func promptText(req ai.ChatRequest) string {
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == ai.RoleUser {
			return req.Messages[i].Text()
		}
	}
	if len(req.Messages) > 0 {
		return req.Messages[len(req.Messages)-1].Text()
	}
	return ""
}
