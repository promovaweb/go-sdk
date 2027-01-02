package agents

import (
	"context"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/ai"
)

// ContextCompactor resume um bloco de mensagens antigas de uma sessao em uma
// unica mensagem consolidada para manter o historico dentro da janela de contexto.
type ContextCompactor interface {
	Compact(ctx context.Context, messages []ai.Message) (ai.Message, error)
}

// SummaryFunc e uma funcao customizada de sumarizacao usada pelo SummaryCompactor.
type SummaryFunc func(ctx context.Context, messages []ai.Message) (string, error)

// SummaryCompactor implementa ContextCompactor usando uma funcao de resumo
// configuravel ou um ai.Provider. Se ambos forem nil, gera um resumo textual
// deterministico preservando o conteudo essencial das mensagens antigas.
type SummaryCompactor struct {
	Provider ai.Provider
	Model    string
	Prompt   string
	Summary  SummaryFunc
}

const defaultCompactionPrompt = "Resuma de forma concisa o historico anterior preservando fatos, decisoes e contexto relevantes para continuar a conversa."

// NewSummaryCompactor cria um SummaryCompactor baseado em ai.Provider.
func NewSummaryCompactor(provider ai.Provider, model string) *SummaryCompactor {
	return &SummaryCompactor{
		Provider: provider,
		Model:    model,
		Prompt:   defaultCompactionPrompt,
	}
}

// NewSummaryFuncCompactor cria um SummaryCompactor baseado em uma funcao customizada.
func NewSummaryFuncCompactor(fn SummaryFunc) *SummaryCompactor {
	return &SummaryCompactor{
		Summary: fn,
	}
}

// Compact consolida as mensagens antigas em uma unica mensagem de sistema.
func (c *SummaryCompactor) Compact(ctx context.Context, messages []ai.Message) (ai.Message, error) {
	if err := ctx.Err(); err != nil {
		return ai.Message{}, err
	}
	if len(messages) == 0 {
		return ai.SystemMessage(""), nil
	}

	if c != nil && c.Summary != nil {
		text, err := c.Summary(ctx, messages)
		if err != nil {
			return ai.Message{}, fmt.Errorf("agents: compact summary func: %w", err)
		}
		return ai.SystemMessage("Resumo do historico anterior:\n" + strings.TrimSpace(text)), nil
	}

	if c != nil && c.Provider != nil {
		prompt := c.Prompt
		if strings.TrimSpace(prompt) == "" {
			prompt = defaultCompactionPrompt
		}
		reqMsgs := make([]ai.Message, 0, len(messages)+1)
		reqMsgs = append(reqMsgs, ai.SystemMessage(prompt))
		reqMsgs = append(reqMsgs, messages...)

		resp, err := c.Provider.Chat(ctx, ai.ChatRequest{
			Model:    c.Model,
			Messages: reqMsgs,
		})
		if err != nil {
			return ai.Message{}, fmt.Errorf("agents: compact provider: %w", err)
		}
		return ai.SystemMessage("Resumo do historico anterior:\n" + strings.TrimSpace(resp.Message.Text())), nil
	}

	// Fallback deterministico offline.
	var sb strings.Builder
	sb.WriteString("Resumo do historico anterior:\n")
	for _, m := range messages {
		text := strings.TrimSpace(m.Text())
		if text == "" {
			continue
		}
		sb.WriteString("- [")
		sb.WriteString(string(m.Role))
		sb.WriteString("] ")
		sb.WriteString(text)
		sb.WriteByte('\n')
	}
	return ai.SystemMessage(strings.TrimSpace(sb.String())), nil
}

// EstimateTokens estima o total de tokens de uma lista de mensagens usando
// heuristica deterministica (~4 caracteres por token + overhead minimo por mensagem).
func EstimateTokens(messages ...ai.Message) int64 {
	var total int64
	for _, m := range messages {
		chars := len(m.Content)
		for _, p := range m.Parts {
			chars += len(p.Text) + len(p.URL)
		}
		for _, tc := range m.ToolCalls {
			chars += len(tc.Name) + len(tc.Arguments)
		}
		tokens := int64((chars + 3) / 4)
		if tokens < 1 {
			tokens = 1
		}
		total += tokens + 4
	}
	return total
}

func compactHistory(
	ctx context.Context,
	history []ai.Message,
	maxTokens int64,
	keepRecent int,
	compactor ContextCompactor,
) ([]ai.Message, bool, error) {
	if maxTokens <= 0 || compactor == nil || len(history) == 0 {
		return history, false, nil
	}
	if keepRecent < 0 {
		keepRecent = 0
	}
	if len(history) <= keepRecent {
		return history, false, nil
	}
	if EstimateTokens(history...) <= maxTokens {
		return history, false, nil
	}

	splitIdx := len(history) - keepRecent
	older := history[:splitIdx]
	recent := history[splitIdx:]

	summaryMsg, err := compactor.Compact(ctx, older)
	if err != nil {
		return nil, false, err
	}

	compacted := make([]ai.Message, 0, 1+len(recent))
	compacted = append(compacted, summaryMsg)
	for _, m := range recent {
		compacted = append(compacted, m.Clone())
	}
	return compacted, true, nil
}
