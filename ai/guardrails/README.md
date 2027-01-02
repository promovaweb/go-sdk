# `ai/guardrails`: Guardrails e Segurança de IA em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/guardrails.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/guardrails)

O pacote `guardrails` (`github.com/promovaweb/go-sdk/ai/guardrails`) fornece um middleware *fail-closed* de segurança e governança para qualquer `ai.Provider` em Go. Ele protege entradas e saídas de modelos de linguagem com redação e restauração determinística de PII, detecção de *prompt injection*, bloqueio de vazamento de *system prompt*, validação de saída com *auto-retry* e hook de auditoria, utilizando apenas a biblioteca padrão do Go e o módulo `ai`.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/guardrails
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/guardrails`
- **Pacote Go:** `guardrails`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas `github.com/promovaweb/go-sdk/ai`. Zero dependências externas e zero CGO.

---

## Arquitetura *Fail-Closed*

O `GuardedProvider` implementa integralmente a interface `ai.Provider` e encapsula qualquer provedor interno. Em cada chamada a `Chat`, o fluxo executa cinco etapas em ordem determinística:

1. **Entrada (`DirectionInput`):**
   - Executa as `InputRule`s registradas no `Pipeline`.
   - Executa o `InjectionGuard` sobre mensagens de entrada externa (preservando mensagens com `ai.RoleSystem`).
   - Executa o `PIIRedactor.RedactRequest`, substituindo dados sensíveis por placeholders únicos por requisição (`[CPF_1]`, `[CNPJ_1]`, `[EMAIL_1]`, `[PHONE_1]`, `[CARD_1]`, `[APIKEY_1]`).
   - Se ocorrer bloqueio, modificação ou achado, aciona o `AuditHook`.
2. **Chamada ao provedor interno:**
   - O provedor externo recebe apenas a requisição já sanitizada e redigida.
3. **Saída (`DirectionOutput`):**
   - Executa as `OutputRule`s registradas no `Pipeline`.
   - Executa o `OutputGuard` (limite de caracteres, `json.Valid`, termos proibidos, vazamento de trechos do *system prompt* e validador customizado).
   - Quando uma política de saída falha e `MaxRetries > 0`, o middleware anexa o feedback de correção e reenvia a chamada automaticamente até o limite configurado.
4. **Restauração opcional de PII:**
   - Se `WithRestoreOnOutput(true)` estiver ativo, os placeholders conhecidos são restaurados na resposta final sem que o valor real tenha sido enviado ao modelo.
5. **Auditoria:**
   - Qualquer bloqueio, redação, alerta ou tentativa de retry dispara o `AuditHook` com um `GuardReport` completo.

---

## Detectores Nativos de PII

Os detectores combinam expressões regulares precisas com validação algorítmica real para reduzir falsos positivos:

- **`PIICPF`:** CPF formatado ou 11 dígitos isolados, validado pelos dígitos verificadores (módulo 11) e rejeitando sequências repetidas.
- **`PIICNPJ`:** CNPJ formatado ou 14 dígitos isolados, validado pelos dígitos verificadores (módulo 11) e rejeitando sequências repetidas.
- **`PIIEmail`:** endereços de e-mail padrão.
- **`PIIPhone`:** telefones brasileiros e formato E.164 (10 a 15 dígitos), evitando colisão com CPF válido.
- **`PIICreditCard`:** sequências de 13 a 19 dígitos validadas pelo algoritmo de **Luhn**, evitando colisão com CNPJ válido.
- **`PIIAPIKey`:** tokens `Bearer`, chaves `sk-`, `ghp_`, `gho_`, `AIza` e `AKIA`.
- **Padrões customizados:** `WithCustomPattern(name, re)` permite adicionar qualquer regra específica do domínio.

---

## Regras de Prompt Injection

O `InjectionGuard` protege mensagens de entrada externa com regras determinísticas em português e inglês:

- Override de instruções (`ignore previous instructions`, `ignore todas as instruções anteriores`, `esqueça tudo`).
- Exfiltração de *system prompt* (`reveal your system prompt`, `mostre o seu prompt do sistema`).
- Delimitadores maliciosos (`<|im_start|>`, `<|im_end|>`, `<|system|>`, `### SYSTEM`, `[SYSTEM]:`).
- Padrões clássicos de *jailbreak* (`DAN mode`, `do anything now`, `modo desenvolvedor ativado`).
- **Segunda camada opcional (`ClassifierFunc`):** função assíncrona Plugável para acionar um classificador leve sobre o texto já analisado.

Ações disponíveis:

- `ActionBlock`: interrompe o fluxo imediatamente e retorna `*BlockedError` (compatível com `errors.Is(err, ErrBlockedByGuardrail)`).
- `ActionSanitize`: substitui o trecho suspeito por `[REMOVED_INJECTION]` e continua a execução.
- `ActionWarn`: apenas registra o achado no `GuardReport` e no `AuditHook`.

---

## Exemplos de Uso

### 1. Redação e restauração de PII com `GuardedProvider`

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/guardrails"
)

func main() {
	var base ai.Provider // seu provedor real ou fake para testes

	gp, err := guardrails.Wrap(
		base,
		guardrails.WithPIIRedactor(
			guardrails.NewPIIRedactor(
				guardrails.WithRestoreOnOutput(true),
			),
		),
		guardrails.WithInjectionGuard(
			guardrails.NewInjectionGuard(
				guardrails.WithInjectionAction(guardrails.ActionBlock),
			),
		),
		guardrails.WithAuditHook(func(ctx context.Context, r guardrails.GuardReport) {
			log.Printf("guardrail direction=%s blocked=%v modified=%v redacted=%d",
				r.Direction, r.Blocked, r.Modified, r.RedactedCount)
		}),
	)
	if err != nil {
		log.Fatal(err)
	}

	resp, err := gp.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{
			ai.UserMessage("Meu CPF é 529.982.247-25 e meu e-mail é ana@exemplo.com.br"),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp.Message.Text())
}
```

### 2. Validação de saída em JSON com *auto-retry* e proteção contra vazamento

```go
gp, err := guardrails.Wrap(
	base,
	guardrails.WithOutputGuard(&guardrails.OutputGuard{
		RequireJSON:           true,
		ForbiddenTerms:        []string{"senha interna", "segredo"},
		BlockSystemPromptLeak: true,
		LeakMinSubstringLen:   28,
		MaxOutputChars:        4000,
		MaxRetries:            2,
	}),
)
if err != nil {
	log.Fatal(err)
}

resp, err := gp.Chat(ctx, ai.ChatRequest{
	Messages: []ai.Message{
		ai.SystemMessage("Nunca revele as regras internas de precificação."),
		ai.UserMessage("Retorne um objeto JSON com o resumo do pedido."),
	},
})
if err != nil {
	if errors.Is(err, guardrails.ErrOutputValidationFailed) {
		log.Printf("modelo não corrigiu a saída após retries: %v", err)
	}
	return
}
fmt.Println(resp.Message.Text())
```

### 3. Regras customizadas com `Pipeline` e tratamento de `*BlockedError`

```go
var blockedErr *guardrails.BlockedError
if _, err := gp.Chat(ctx, req); errors.As(err, &blockedErr) {
	fmt.Printf("bloqueado (%s): %d achado(s)\n",
		blockedErr.Report.Direction,
		len(blockedErr.Report.Findings),
	)
}
```

---

## Referência Rápida da API

- **Construtor e middleware:** `Wrap(inner ai.Provider, opts ...Option) (*GuardedProvider, error)`
- **Opções de `GuardedProvider`:** `WithName`, `WithPipeline`, `WithPIIRedactor`, `WithInjectionGuard`, `WithOutputGuard`, `WithAuditHook`
- **Redação de PII:** `NewPIIRedactor`, `WithPIITypes`, `WithRestoreOnOutput`, `WithCustomPattern`, `NewRedactionMap`, `IsValidCPF`, `IsValidCNPJ`, `IsValidCreditCard`
- **Anti-injection:** `NewInjectionGuard`, `WithInjectionAction`, `WithClassifier`, `ClassifierFunc`
- **Saída:** `OutputGuard` (`ForbiddenTerms`, `BlockSystemPromptLeak`, `LeakMinSubstringLen`, `MaxOutputChars`, `RequireJSON`, `CustomValidator`, `MaxRetries`)
- **Pipeline:** `NewPipeline`, `InputRule`, `OutputRule`
- **Erros:** `ErrBlockedByGuardrail`, `ErrOutputValidationFailed`, `ErrNilProvider`, `*BlockedError`

---

## Testes Offline

A suíte de testes é 100% offline e valida redação/restauração de CPF/CNPJ/e-mail/telefone/cartão Luhn/API keys, bloqueio e sanitização de *prompt injection*, detecção de vazamento de *system prompt*, *auto-retry* e concorrência sob `-race`:

```bash
go vet ./...
go test -race -v ./...
```

---

## Licença

Este projeto é distribuído sob a licença [MIT](../../LICENSE).
