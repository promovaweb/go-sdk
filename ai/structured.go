package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// StructuredOutput executa uma chamada de chat no provedor informado, extrai o
// payload JSON da resposta (removendo cercas markdown como ```json quando presentes)
// e decodifica o resultado no tipo generico T. Em caso de falha na extracao ou
// decodificacao JSON, retorna erro envolvendo ErrInvalidJSON.
func StructuredOutput[T any](ctx context.Context, p Provider, req ChatRequest) (T, ChatResponse, error) {
	var zero T
	if p == nil {
		return zero, ChatResponse{}, ErrNilProvider
	}

	resp, err := p.Chat(ctx, req)
	if err != nil {
		return zero, resp, err
	}

	payload := extractJSONPayload(resp.Message.Text())
	if payload == "" {
		return zero, resp, fmt.Errorf("%w: empty response content", ErrInvalidJSON)
	}

	var out T
	if err := json.Unmarshal([]byte(payload), &out); err != nil {
		return zero, resp, fmt.Errorf("%w: %v", ErrInvalidJSON, err)
	}
	return out, resp, nil
}

// extractJSONPayload limpa espacos e extrai o conteudo interno de um bloco
// markdown cercado por ``` (com ou sem rotulo de linguagem como ```json).
func extractJSONPayload(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}

	startFence := strings.Index(trimmed, "```")
	if startFence == -1 {
		return trimmed
	}

	afterOpen := trimmed[startFence+3:]
	// Descarta eventual identificador de linguagem na mesma linha da cerca de abertura.
	if nl := strings.IndexByte(afterOpen, '\n'); nl >= 0 {
		firstLine := strings.TrimSpace(afterOpen[:nl])
		if isFenceLangTag(firstLine) {
			afterOpen = afterOpen[nl+1:]
		}
	}

	endFence := strings.Index(afterOpen, "```")
	if endFence >= 0 {
		return strings.TrimSpace(afterOpen[:endFence])
	}

	return strings.TrimSpace(afterOpen)
}

func isFenceLangTag(line string) bool {
	if line == "" {
		return true
	}
	for i := 0; i < len(line); i++ {
		c := line[i]
		isAlphaNum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		if !isAlphaNum && c != '-' && c != '_' {
			return false
		}
	}
	return true
}
