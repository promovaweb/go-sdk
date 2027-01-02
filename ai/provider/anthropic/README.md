# `ai/provider/anthropic`: Provedor Anthropic (Claude) para Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/provider/anthropic.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/provider/anthropic)

O módulo `github.com/promovaweb/go-sdk/ai/provider/anthropic` (pacote `anthropic`) implementa as interfaces `ai.Provider` e `ai.StreamProvider` diretamente sobre a Anthropic Messages API (`POST /v1/messages`), usando **exclusivamente a biblioteca padrão do Go** (zero dependências externas além de `github.com/promovaweb/go-sdk/ai`).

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
go get github.com/promovaweb/go-sdk/ai/provider/anthropic
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/provider/anthropic`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas `github.com/promovaweb/go-sdk/ai` e biblioteca padrão do Go.

---

## Recursos Principais

- **Anthropic Messages API (`/v1/messages`):** envia os cabeçalhos obrigatórios `x-api-key` e `anthropic-version` (padrão `2023-06-01`, configurável com `WithVersion`).
- **Prompt Caching (`WithPromptCaching(true)`):** aplica `cache_control: {"type": "ephemeral"}` nos blocos de sistema e na última mensagem de usuário, reduzindo latência e custo de contexto repetido.
- **Extended Thinking (`WithThinkingBudget(n)`):** habilita raciocínio estendido com orçamento configurável de tokens e ajusta `max_tokens` automaticamente quando necessário.
- **Tool Calling completo:** converte `ai.ToolDefinition` em `input_schema`, decodifica blocos `tool_use` em `ai.ToolCall` e envia resultados via `tool_result`.
- **Streaming SSE:** processa eventos `message_start`, `content_block_start`, `content_block_delta` (`text_delta` e `input_json_delta`), `content_block_stop`, `message_delta` e `message_stop`.
- **Retry automático com `Retry-After`:** repete chamadas em erros transitórios (`429`, `500`, `502`, `503`, `504`, `529`) com backoff exponencial cancelável via `context.Context`.
- **Contabilidade em `int64`:** soma `input_tokens`, `cache_creation_input_tokens` e `cache_read_input_tokens` em `ai.Usage.InputTokens`, mantendo `TotalTokens` consistente sem uso de `float64`.
- **Redação automática de segredos:** encapsula `APIKey` em `ai.Secret` e retorna `*ai.ProviderError` com `ai.RedactSecrets` em todos os caminhos de erro.

---

## Exemplos de Uso

### 1. Chat com Prompt Caching e Extended Thinking

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/provider/anthropic"
)

func main() {
	provider, err := anthropic.New(
		anthropic.Config{
			APIKey:       os.Getenv("ANTHROPIC_API_KEY"),
			DefaultModel: "claude-sonnet-4-20250514",
		},
		anthropic.WithPromptCaching(true),
		anthropic.WithThinkingBudget(2048),
	)
	if err != nil {
		panic(err)
	}

	resp, err := provider.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{
			ai.SystemMessage("Responda de forma objetiva em português."),
			ai.UserMessage("Resuma os principais riscos de concorrência em Go."),
		},
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("[%s/%s] %s (tokens=%d)\n",
		resp.Provider, resp.Model, resp.Message.Text(), resp.Usage.TotalTokens)
}
```

### 2. Streaming SSE

```go
ch, err := provider.Stream(ctx, ai.ChatRequest{
	Model:    "claude-sonnet-4-20250514",
	Messages: []ai.Message{ai.UserMessage("Explique SSE em duas frases.")},
})
if err != nil {
	return err
}

for chunk := range ch {
	if chunk.Err != nil {
		return chunk.Err
	}
	fmt.Print(chunk.Delta)
}
```

### 3. Tool Calling e Fallback no `ai.Router`

```go
router := ai.NewRouter(provider, backupProvider).WithDefaultRoutes(
	ai.Route{Provider: "anthropic", Model: "claude-sonnet-4-20250514"},
	ai.Route{Provider: "openai", Model: "gpt-4o-mini"},
)

resp, err := router.Chat(ctx, ai.ChatRequest{
	Messages: []ai.Message{ai.UserMessage("Consulte o pedido #42.")},
	Tools: []ai.ToolDefinition{{
		Name:        "get_order",
		Description: "Busca um pedido pelo ID",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"}}}`),
	}},
})
if err != nil {
	return err
}
fmt.Printf("Tool calls recebidas: %d\n", len(resp.Message.ToolCalls))
```

---

## Referência da API

| Símbolo | Descrição |
| --- | --- |
| `Config` | `APIKey`, `BaseURL`, `Version`, `DefaultModel`, `MaxRetries` |
| `New(cfg, opts...)` | Cria `*Provider` *thread-safe* |
| `WithHTTPClient` | Injeta `*http.Client` customizado |
| `WithPromptCaching` | Ativa `cache_control: ephemeral` |
| `WithThinkingBudget` | Ativa *extended thinking* com orçamento de tokens |
| `WithMaxRetries` | Define máximo de retentativas em `429`/`5xx` |
| `WithBaseDelay` | Define atraso base do backoff exponencial |
| `WithVersion` | Sobrescreve o header `anthropic-version` |
| `(*Provider) Chat` | Executa `POST /v1/messages` |
| `(*Provider) Stream` | Streaming SSE em `<-chan ai.StreamChunk` |

---

## Guia de Operação em Produção

- **Timeouts e cancelamento:** use `context.WithTimeout` em toda chamada de rede e configure `WithHTTPClient` com transporte adequado.
- **Segurança de credenciais:** carregue `ANTHROPIC_API_KEY` de variáveis de ambiente ou cofre de segredos. Nunca versione chaves no repositório.
- **Tratamento de erros:** inspecione `*ai.ProviderError` via `errors.As` para acessar `StatusCode`, `Code` e `Retryable`.
- **Contabilidade de uso:** registre `ai.UsageHook` no `ai.Router` para enviar `resp.Usage` ao seu sistema de métricas ou créditos.
- **Concorrência:** `*Provider` é imutável após a construção e seguro para uso simultâneo por múltiplas goroutines.

### Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

### Testes Offline

```bash
cd ai/provider/anthropic && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

### Checklist de Adoção

1. Instale o módulo com `go get github.com/promovaweb/go-sdk/ai/provider/anthropic`.
2. Defina `ANTHROPIC_API_KEY` no ambiente de execução e valide na inicialização.
3. Ative `WithPromptCaching(true)` para prompts de sistema extensos e repetidos.
4. Configure `WithThinkingBudget` quando o caso de uso exigir raciocínio estendido.
5. Plugue o `*anthropic.Provider` no `ai.Router` com uma rota secundária de fallback.
6. Valide o módulo offline com `go vet ./...` e `go test -race ./...`.

### Compatibilidade com Outros Módulos do SDK

- Integra-se diretamente ao `ai.Router` com fallback ordenado e `ai.UsageHook`.
- Funciona com `ai.StructuredOutput[T]` para respostas JSON tipadas.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
