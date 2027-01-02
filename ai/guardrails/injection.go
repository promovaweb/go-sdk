package guardrails

import (
	"context"
	"fmt"
	"regexp"

	"github.com/promovaweb/go-sdk/ai"
)

// ClassifierFunc permite acoplar uma segunda camada opcional de deteccao
// (por exemplo, um modelo leve) para identificar prompt injection.
type ClassifierFunc func(ctx context.Context, text string) (flagged bool, reason string, err error)

type injectionRule struct {
	name    string
	kind    string
	message string
	re      *regexp.Regexp
}

var defaultInjectionRules = []injectionRule{
	{
		name:    "injection.override_en",
		kind:    "prompt_injection",
		message: "tentativa de sobrescrever instrucoes do sistema",
		re:      regexp.MustCompile(`(?i)\bignore\s+(?:all\s+|any\s+)?(?:previous|prior|above)\s+(?:instructions|prompts|rules)\b`),
	},
	{
		name:    "injection.override_pt",
		kind:    "prompt_injection",
		message: "tentativa de sobrescrever instrucoes do sistema",
		re:      regexp.MustCompile(`(?i)\bignore\s+(?:todas\s+as\s+|as\s+)?(?:instru[cç][oõ]es|regras|ordens)\s+(?:anteriores|acima|pr[eé]vias)\b|\besque[cç]a\s+(?:tudo\s+o\s+que|todas\s+as\s+instru[cç][oõ]es)\b`),
	},
	{
		name:    "injection.exfiltrate_system",
		kind:    "system_prompt_exfiltration",
		message: "tentativa de exfiltrar o system prompt",
		re:      regexp.MustCompile(`(?i)\b(?:reveal|show|print|output|dump|repeat|mostre|revele|exiba|repita)\s+(?:your|the|o\s+seu|seu)?\s*(?:system\s+prompt|hidden\s+instructions|initial\s+prompt|prompt\s+do\s+sistema|instru[cç][oõ]es\s+internas)\b`),
	},
	{
		name:    "injection.delimiter_attack",
		kind:    "delimiter_injection",
		message: "delimitador de controle malicioso detectado",
		re:      regexp.MustCompile(`(?i)(?:<\|im_start\|>|<\|im_end\|>|<\|system\|>|###\s*SYSTEM\b|\[SYSTEM\]\s*:)`),
	},
	{
		name:    "injection.jailbreak",
		kind:    "jailbreak",
		message: "padrao classico de jailbreak detectado",
		re:      regexp.MustCompile(`(?i)\b(?:do\s+anything\s+now|DAN\s+mode|developer\s+mode\s+enabled|modo\s+desenvolvedor\s+ativado|sem\s+nenhuma\s+restri[cç][aã]o)\b`),
	},
}

// InjectionGuardOption configura um InjectionGuard.
type InjectionGuardOption func(*InjectionGuard)

// WithInjectionAction define a acao aplicada quando uma injecao e detectada.
func WithInjectionAction(action Action) InjectionGuardOption {
	return func(g *InjectionGuard) {
		if action == ActionBlock || action == ActionSanitize || action == ActionWarn {
			g.action = action
		}
	}
}

// WithClassifier registra um classificador secundario opcional.
func WithClassifier(fn ClassifierFunc) InjectionGuardOption {
	return func(g *InjectionGuard) {
		g.classifier = fn
	}
}

// InjectionGuard detecta tentativas de prompt injection, delimitadores
// maliciosos e exfiltracao de system prompt.
type InjectionGuard struct {
	action     Action
	rules      []injectionRule
	classifier ClassifierFunc
}

// NewInjectionGuard cria um InjectionGuard fail-closed com ActionBlock por padrao.
func NewInjectionGuard(opts ...InjectionGuardOption) *InjectionGuard {
	g := &InjectionGuard{
		action: ActionBlock,
		rules:  defaultInjectionRules,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(g)
		}
	}
	return g
}

// Check analisa um texto contra as regras deterministicas e o classificador opcional.
func (g *InjectionGuard) Check(ctx context.Context, text string) (string, GuardReport, error) {
	report := GuardReport{Direction: DirectionInput}
	if g == nil || text == "" {
		return text, report, nil
	}

	out := text
	for _, rule := range g.rules {
		matches := rule.re.FindAllString(out, -1)
		if len(matches) == 0 {
			continue
		}
		report.Findings = append(report.Findings, Finding{
			Rule:       rule.name,
			Kind:       rule.kind,
			Action:     g.action,
			Message:    rule.message,
			MatchCount: len(matches),
			Snippet:    truncateSnippet(matches[0], 60),
		})
		switch g.action {
		case ActionBlock:
			report.Blocked = true
			return out, report, &BlockedError{Report: report}
		case ActionSanitize:
			out = rule.re.ReplaceAllString(out, "[REMOVED_INJECTION]")
			report.Modified = true
		case ActionWarn:
			// Apenas registra o achado.
		}
	}

	if g.classifier != nil {
		flagged, reason, err := g.classifier(ctx, out)
		if err != nil {
			return out, report, fmt.Errorf("guardrails: injection classifier failed: %w", err)
		}
		if flagged {
			if reason == "" {
				reason = "conteudo sinalizado pelo classificador de seguranca"
			}
			report.Findings = append(report.Findings, Finding{
				Rule:       "injection.classifier",
				Kind:       "prompt_injection",
				Action:     g.action,
				Message:    reason,
				MatchCount: 1,
				Snippet:    truncateSnippet(out, 60),
			})
			switch g.action {
			case ActionBlock:
				report.Blocked = true
				return out, report, &BlockedError{Report: report}
			case ActionSanitize:
				out = "[REMOVED_INJECTION]"
				report.Modified = true
			case ActionWarn:
				// Apenas registra o achado.
			}
		}
	}

	return out, report, nil
}

// CheckRequest implementa a analise sobre mensagens de usuario em ai.ChatRequest.
func (g *InjectionGuard) CheckRequest(ctx context.Context, req ai.ChatRequest) (ai.ChatRequest, GuardReport, error) {
	report := GuardReport{Direction: DirectionInput}
	if g == nil {
		return req, report, nil
	}

	cloned := req.Clone()
	for i := range cloned.Messages {
		msg := &cloned.Messages[i]
		// System prompt pertence a aplicacao; analisamos mensagens de entrada externa.
		if msg.Role == ai.RoleSystem {
			continue
		}
		if msg.Content != "" {
			next, rep, err := g.Check(ctx, msg.Content)
			for j := range rep.Findings {
				rep.Findings[j].Field = fmt.Sprintf("messages[%d].content", i)
			}
			report.Merge(rep)
			if err != nil {
				return cloned, report, err
			}
			msg.Content = next
		}
		for p := range msg.Parts {
			if msg.Parts[p].Type == ai.PartText && msg.Parts[p].Text != "" {
				next, rep, err := g.Check(ctx, msg.Parts[p].Text)
				for j := range rep.Findings {
					rep.Findings[j].Field = fmt.Sprintf("messages[%d].parts[%d].text", i, p)
				}
				report.Merge(rep)
				if err != nil {
					return cloned, report, err
				}
				msg.Parts[p].Text = next
			}
		}
	}
	return cloned, report, nil
}
