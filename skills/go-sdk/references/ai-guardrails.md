# Referência para Agentes: `ai/guardrails`

Módulo `github.com/promovaweb/go-sdk/ai/guardrails` (pacote `guardrails`).
Middleware *fail-closed* sobre `ai.Provider` em biblioteca padrão pura + `ai`.

## Quando usar

- Sempre que um agente ou serviço enviar entrada de usuário a um `ai.Provider`.
- Para redigir PII antes da chamada externa e restaurar placeholders na resposta.
- Para bloquear ou sanitizar *prompt injection* em PT-BR e EN.
- Para validar saída (JSON, termos proibidos, vazamento de *system prompt*, limite de caracteres) com *auto-retry*.

## Tipos e funções principais

- `Wrap(inner ai.Provider, opts ...Option) (*GuardedProvider, error)`
- `Option`: `WithName`, `WithPipeline`, `WithPIIRedactor`, `WithInjectionGuard`, `WithOutputGuard`, `WithAuditHook`
- `Action`: `ActionBlock`, `ActionSanitize`, `ActionWarn`
- `Direction`: `DirectionInput`, `DirectionOutput`
- `Finding`: `Rule`, `Kind`, `Action`, `Message`, `Field`, `MatchCount`, `Snippet`
- `GuardReport`: `Direction`, `Blocked`, `Modified`, `Retries`, `Findings`, `RedactedCount`
- `AuditHook`: `func(ctx context.Context, report GuardReport)`
- Erros: `ErrBlockedByGuardrail`, `ErrOutputValidationFailed`, `ErrNilProvider`, `*BlockedError`

## Redação de PII

- `PIIType`: `PIICPF`, `PIICNPJ`, `PIIEmail`, `PIIPhone`, `PIICreditCard`, `PIIAPIKey`
- `NewPIIRedactor(opts ...PIIRedactorOption)`
- Opções: `WithPIITypes(...)`, `WithRestoreOnOutput(bool)`, `WithCustomPattern(name, re)`
- Validadores puros: `IsValidCPF`, `IsValidCNPJ`, `IsValidCreditCard` (Luhn)
- `RedactionMap`: criado por requisição, seguro para concorrência.

## Anti-injection

- `NewInjectionGuard(opts ...InjectionGuardOption)`
- Opções: `WithInjectionAction(Action)`, `WithClassifier(ClassifierFunc)`
- `ClassifierFunc`: `func(ctx context.Context, text string) (bool, string, error)`
- Regras nativas cobrem override PT-BR/EN, exfiltração de *system prompt*, delimitadores (`<|im_start|>`, `### SYSTEM`) e *jailbreak*.
- Mensagens `ai.RoleSystem` são preservadas pelo `CheckRequest`.

## Validação de saída

- `OutputGuard`: `ForbiddenTerms`, `BlockSystemPromptLeak`, `LeakMinSubstringLen`, `MaxOutputChars`, `RequireJSON`, `CustomValidator`, `MaxRetries`.
- Em caso de falha com `MaxRetries > 0`, o middleware reenvia feedback de correção ao modelo.
- Esgotadas as tentativas, retorna erro que satisfaz `errors.Is(err, ErrOutputValidationFailed)` e `errors.Is(err, ErrBlockedByGuardrail)`.

## Pipeline customizado

- Interfaces: `InputRule` e `OutputRule`.
- `NewPipeline(input []InputRule, output []OutputRule)`.
- Executado antes das regras nativas de entrada e saída.

## Exemplo mínimo

```go
gp, err := guardrails.Wrap(
	base,
	guardrails.WithPIIRedactor(guardrails.NewPIIRedactor(guardrails.WithRestoreOnOutput(true))),
	guardrails.WithInjectionGuard(guardrails.NewInjectionGuard(guardrails.WithInjectionAction(guardrails.ActionBlock))),
	guardrails.WithOutputGuard(&guardrails.OutputGuard{
		BlockSystemPromptLeak: true,
		RequireJSON:           true,
		MaxRetries:            2,
	}),
)
```

## Restrições importantes

- Zero `replace` no `go.mod`.
- Não compartilhar `RedactionMap` entre requisições.
- Não editar `go.work` da raiz ao testar isoladamente; usar `GOWORK` temporário.
- Validar com `go vet ./...` e `go test -race -v ./...`.
