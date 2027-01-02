package guardrails

import (
	"context"
	"errors"
	"fmt"
)

// Sentinel errors retornados pelo pacote guardrails.
var (
	// ErrBlockedByGuardrail indica que a requisicao ou resposta foi bloqueada
	// por uma politica de seguranca ativa.
	ErrBlockedByGuardrail = errors.New("guardrails: blocked by guardrail")

	// ErrOutputValidationFailed indica que a resposta do modelo falhou na
	// validacao de saida mesmo apos esgotar as tentativas de auto-retry.
	ErrOutputValidationFailed = errors.New("guardrails: output validation failed")

	// ErrNilProvider indica que um ai.Provider nulo foi informado ao
	// construir o GuardedProvider.
	ErrNilProvider = errors.New("guardrails: provider is nil")
)

// Action define o comportamento aplicado quando uma regra detecta uma violacao.
type Action string

const (
	// ActionBlock interrompe imediatamente o processamento e retorna *BlockedError.
	ActionBlock Action = "block"

	// ActionSanitize altera ou remove o trecho suspeito e prossegue com a chamada.
	ActionSanitize Action = "sanitize"

	// ActionWarn apenas registra o achado no relatorio e no hook de auditoria.
	ActionWarn Action = "warn"
)

// Direction identifica o fluxo analisado pelo guardrail.
type Direction string

const (
	// DirectionInput indica analise sobre a requisicao enviada ao modelo.
	DirectionInput Direction = "input"

	// DirectionOutput indica analise sobre a resposta devolvida pelo modelo.
	DirectionOutput Direction = "output"
)

// Finding descreve um achado individual produzido por uma regra de seguranca.
type Finding struct {
	Rule       string `json:"rule"`
	Kind       string `json:"kind"`
	Action     Action `json:"action"`
	Message    string `json:"message"`
	Field      string `json:"field,omitempty"`
	MatchCount int    `json:"match_count,omitempty"`
	Snippet    string `json:"snippet,omitempty"`
}

// GuardReport consolida o resultado de uma execucao de guardrails sobre uma
// requisicao (input) ou resposta (output).
type GuardReport struct {
	Direction     Direction `json:"direction"`
	Blocked       bool      `json:"blocked"`
	Modified      bool      `json:"modified"`
	Retries       int       `json:"retries,omitempty"`
	Findings      []Finding `json:"findings,omitempty"`
	RedactedCount int       `json:"redacted_count,omitempty"`
}

// HasFindings informa se houve ao menos um achado no relatorio.
func (r GuardReport) HasFindings() bool {
	return len(r.Findings) > 0
}

// Merge incorpora os dados de outro relatorio mantendo a direcao atual.
func (r *GuardReport) Merge(other GuardReport) {
	if other.Blocked {
		r.Blocked = true
	}
	if other.Modified {
		r.Modified = true
	}
	r.Retries += other.Retries
	r.RedactedCount += other.RedactedCount
	if len(other.Findings) > 0 {
		r.Findings = append(r.Findings, other.Findings...)
	}
}

// AuditHook recebe notificacoes de auditoria sempre que ocorre um bloqueio,
// redacao, sanitizacao ou alerta.
type AuditHook func(ctx context.Context, report GuardReport)

// BlockedError e o erro tipado retornado quando uma acao ActionBlock e
// disparada, carregando o GuardReport completo.
type BlockedError struct {
	Report GuardReport
}

// Error implementa a interface error.
func (e *BlockedError) Error() string {
	if len(e.Report.Findings) == 0 {
		return ErrBlockedByGuardrail.Error()
	}
	first := e.Report.Findings[0]
	return fmt.Sprintf("%s: [%s] %s", ErrBlockedByGuardrail.Error(), first.Rule, first.Message)
}

// Unwrap permite verificacao com errors.Is(err, ErrBlockedByGuardrail).
func (e *BlockedError) Unwrap() error {
	return ErrBlockedByGuardrail
}

func truncateSnippet(s string, maxLen int) string {
	if maxLen <= 0 || len(s) <= maxLen {
		return s
	}
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
