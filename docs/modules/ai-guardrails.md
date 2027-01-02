# Guia do Módulo `ai/guardrails`

O módulo `github.com/promovaweb/go-sdk/ai/guardrails` (pacote `guardrails`) implementa um middleware *fail-closed* para proteger requisições e respostas de qualquer `ai.Provider` em produção.

## Quando usar

Use `ai/guardrails` sempre que uma aplicação Go enviar dados de usuários finais para modelos de linguagem externos e precisar:

- impedir o envio de CPF, CNPJ, e-mail, telefone, cartão de crédito ou chaves de API ao provedor;
- bloquear ou sanitizar tentativas de *prompt injection* e exfiltração de *system prompt*;
- garantir que a saída respeite formato JSON, limite de tamanho e lista de termos proibidos;
- registrar auditoria estruturada de todo bloqueio, redação ou alerta.

## Fluxo de execução

O `GuardedProvider` envolve qualquer `ai.Provider` e executa as etapas abaixo em cada chamada a `Chat`:

1. Executa `Pipeline.RunInput` (regras customizadas de entrada).
2. Executa `InjectionGuard.CheckRequest` sobre mensagens que não sejam `ai.RoleSystem`.
3. Executa `PIIRedactor.RedactRequest`, criando um `RedactionMap` isolado para a requisição.
4. Aciona `AuditHook` se houve bloqueio, modificação ou achado na entrada.
5. Encaminha a requisição já redigida ao `ai.Provider` interno.
6. Executa `Pipeline.RunOutput` e `OutputGuard.Validate` sobre a resposta.
7. Se a saída falhar e `MaxRetries > 0`, anexa o feedback de correção e tenta novamente.
8. Se `RestoreOnOutput` estiver ativo, restaura os placeholders no texto final.
9. Aciona `AuditHook` se houve bloqueio, modificação, achado ou retry na saída.

## Configuração recomendada

```go
redactor := guardrails.NewPIIRedactor(
	guardrails.WithRestoreOnOutput(true),
)

injection := guardrails.NewInjectionGuard(
	guardrails.WithInjectionAction(guardrails.ActionBlock),
)

output := &guardrails.OutputGuard{
	BlockSystemPromptLeak: true,
	LeakMinSubstringLen:   28,
	MaxOutputChars:        8000,
	MaxRetries:            2,
}

gp, err := guardrails.Wrap(
	baseProvider,
	guardrails.WithPIIRedactor(redactor),
	guardrails.WithInjectionGuard(injection),
	guardrails.WithOutputGuard(output),
	guardrails.WithAuditHook(auditFn),
)
```

## Redação e restauração de PII

O `RedactionMap` é criado por requisição e nunca é compartilhado entre goroutines, evitando vazamento cruzado entre tenants ou usuários concorrentes.

Detectores nativos disponíveis:

- `PIICPF`: validação real dos dois dígitos verificadores (módulo 11).
- `PIICNPJ`: validação real dos dois dígitos verificadores (módulo 11).
- `PIIEmail`: formato padrão de e-mail.
- `PIIPhone`: telefone brasileiro ou E.164.
- `PIICreditCard`: validação pelo algoritmo de Luhn.
- `PIIAPIKey`: padrões `Bearer`, `sk-`, `ghp_`, `gho_`, `AIza` e `AKIA`.

Use `WithPIITypes(...)` para restringir os tipos ativos e `WithCustomPattern(name, re)` para incluir identificadores internos do seu domínio.

## Tratamento de *prompt injection*

O `InjectionGuard` suporta três modos via `WithInjectionAction`:

- `ActionBlock`: retorna `*BlockedError` (que desembrulha para `ErrBlockedByGuardrail`).
- `ActionSanitize`: substitui o trecho malicioso por `[REMOVED_INJECTION]`.
- `ActionWarn`: apenas registra o achado no `GuardReport` e no `AuditHook`.

Para segunda camada semântica, forneça `WithClassifier(fn)` com uma função leve que retorne `(flagged, reason, err)`.

## Validação de saída e *auto-retry*

O `OutputGuard` verifica:

- `MaxOutputChars`: tamanho máximo em runas.
- `RequireJSON`: validação estrita com `json.Valid`.
- `ForbiddenTerms`: lista de termos proibidos (case-insensitive).
- `BlockSystemPromptLeak`: janela deslizante que compara a saída com o conteúdo das mensagens `ai.RoleSystem`.
- `CustomValidator`: função arbitrária para regras de negócio.

Quando qualquer verificação falha e `MaxRetries > 0`, o middleware acrescenta uma mensagem de correção e repete a chamada até o limite. Se todas as tentativas falharem, retorna erro que satisfaz tanto `errors.Is(err, ErrOutputValidationFailed)` quanto `errors.Is(err, ErrBlockedByGuardrail)`.

## Auditoria e erros

Inspecione bloqueios com `errors.As`:

```go
var blocked *guardrails.BlockedError
if errors.As(err, &blocked) {
	// blocked.Report contém Direction, Blocked, Findings e RedactedCount
}
```

## Concorrência e segurança

- Todas as operações sobre `ai.ChatRequest` e `ai.ChatResponse` usam `Clone()`.
- O `RedactionMap` tem escopo exclusivo de uma chamada `Chat`.
- O módulo não depende de pacotes externos nem de CGO.

## Validação local

```bash
go vet ./...
go test -race -v ./...
```
