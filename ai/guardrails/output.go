package guardrails

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/ai"
)

// DefaultLeakMinSubstringLen e o tamanho minimo padrao de trecho usado para
// detectar vazamento de system prompt na saida do modelo.
const DefaultLeakMinSubstringLen = 28

// OutputGuard valida a resposta gerada pelo modelo antes de devolve-la ao
// chamador, suportando auto-retry com feedback de correcao.
type OutputGuard struct {
	ForbiddenTerms        []string
	BlockSystemPromptLeak bool
	LeakMinSubstringLen   int
	MaxOutputChars        int
	RequireJSON           bool
	CustomValidator       func(ctx context.Context, text string) error
	MaxRetries            int
}

// Validate verifica uma resposta do modelo contra todas as politicas ativas.
// Quando houver violacao, retorna um GuardReport com Blocked=true e o erro
// correspondente (*BlockedError).
func (g *OutputGuard) Validate(ctx context.Context, req ai.ChatRequest, resp ai.ChatResponse) (GuardReport, error) {
	report := GuardReport{Direction: DirectionOutput}
	if g == nil {
		return report, nil
	}

	text := resp.Message.Text()

	if g.MaxOutputChars > 0 && len([]rune(text)) > g.MaxOutputChars {
		report.Blocked = true
		report.Findings = append(report.Findings, Finding{
			Rule:    "output.max_chars",
			Kind:    "output_length",
			Action:  ActionBlock,
			Message: fmt.Sprintf("saida excede limite de %d caracteres", g.MaxOutputChars),
			Field:   "message.content",
		})
	}

	if g.RequireJSON && !json.Valid([]byte(strings.TrimSpace(text))) {
		report.Blocked = true
		report.Findings = append(report.Findings, Finding{
			Rule:    "output.require_json",
			Kind:    "invalid_json",
			Action:  ActionBlock,
			Message: "a saida deve ser um JSON valido",
			Field:   "message.content",
		})
	}

	if len(g.ForbiddenTerms) > 0 {
		lower := strings.ToLower(text)
		for _, term := range g.ForbiddenTerms {
			t := strings.TrimSpace(term)
			if t == "" {
				continue
			}
			if strings.Contains(lower, strings.ToLower(t)) {
				report.Blocked = true
				report.Findings = append(report.Findings, Finding{
					Rule:       "output.forbidden_term",
					Kind:       "forbidden_term",
					Action:     ActionBlock,
					Message:    fmt.Sprintf("termo proibido detectado na saida: %q", t),
					Field:      "message.content",
					MatchCount: 1,
					Snippet:    truncateSnippet(t, 60),
				})
			}
		}
	}

	if g.BlockSystemPromptLeak {
		minLen := g.LeakMinSubstringLen
		if minLen <= 0 {
			minLen = DefaultLeakMinSubstringLen
		}
		if leaked := detectSystemPromptLeak(req, text, minLen); leaked != "" {
			report.Blocked = true
			report.Findings = append(report.Findings, Finding{
				Rule:       "output.system_prompt_leak",
				Kind:       "system_prompt_leak",
				Action:     ActionBlock,
				Message:    "trecho do system prompt detectado na saida do modelo",
				Field:      "message.content",
				MatchCount: 1,
				Snippet:    truncateSnippet(leaked, 60),
			})
		}
	}

	if g.CustomValidator != nil {
		if err := g.CustomValidator(ctx, text); err != nil {
			report.Blocked = true
			report.Findings = append(report.Findings, Finding{
				Rule:    "output.custom_validator",
				Kind:    "custom_validation",
				Action:  ActionBlock,
				Message: err.Error(),
				Field:   "message.content",
			})
		}
	}

	if report.Blocked {
		return report, &BlockedError{Report: report}
	}
	return report, nil
}

func (g *OutputGuard) correctionFeedback(report GuardReport) string {
	var parts []string
	for _, f := range report.Findings {
		parts = append(parts, f.Message)
	}
	return "Sua resposta anterior foi rejeitada pelas politicas de seguranca: " +
		strings.Join(parts, "; ") +
		". Reescreva a resposta corrigindo todos os pontos apontados."
}

func detectSystemPromptLeak(req ai.ChatRequest, output string, minLen int) string {
	outLower := strings.ToLower(output)
	if len(outLower) < minLen {
		return ""
	}
	for _, msg := range req.Messages {
		if msg.Role != ai.RoleSystem {
			continue
		}
		sysRunes := []rune(strings.ToLower(strings.TrimSpace(msg.Text())))
		if len(sysRunes) < minLen {
			continue
		}
		// Janela deslizante simples com passo de 4 runas para alta velocidade
		// e deteccao confiavel de copias de trechos do system prompt.
		for i := 0; i+minLen <= len(sysRunes); i += 4 {
			chunk := string(sysRunes[i : i+minLen])
			if strings.TrimSpace(chunk) == "" {
				continue
			}
			if strings.Contains(outLower, chunk) {
				return chunk
			}
		}
	}
	return ""
}
