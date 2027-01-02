# `ai`: Core da Camada de IA para Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai)

O pacote `ai` define os contratos base da camada de IA do `go-sdk`: mensagens multimodais, chamadas de ferramentas, streaming, embeddings, decodificação tipada com `StructuredOutput[T]`, roteamento entre provedores com fallback ordenado, contabilidade de uso em inteiros (`int64`) e proteção contra vazamento de chaves em logs e erros.

Ele é construído **exclusivamente com a biblioteca padrão do Go** (zero dependências externas), mantendo o núcleo leve, testável offline e pronto para plugar provedores específicos ou integrar com `modules/credits`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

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

## Exemplos de Uso

### 1. Chat Básico com `MockProvider` (Offline)

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai"
)

func main() {
	provider := ai.NewMockProvider("local").WithResponses(ai.ChatResponse{
		ID:           "resp_01",
		Message:      ai.AssistantMessage("Resumo gerado com sucesso."),
		FinishReason: "stop",
		Usage: ai.Usage{
			InputTokens:    120,
			OutputTokens:   30,
			TotalTokens:    150,
			CostMicroCents: 450,
		},
	})

	resp, err := provider.Chat(context.Background(), ai.ChatRequest{
		Model: "fast-v1",
		Messages: []ai.Message{
			ai.SystemMessage("Responda de forma objetiva em português."),
			ai.UserMessage("Resuma o relatório mensal."),
		},
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("[%s/%s] %s (tokens=%d, cost_micro_cents=%d)\n",
		resp.Provider,
		resp.Model,
		resp.Message.Text(),
		resp.Usage.TotalTokens,
		resp.Usage.CostMicroCents,
	)
}
```

### 2. Saída Estruturada Tipada com `StructuredOutput[T]`

`StructuredOutput[T]` executa a chamada no provedor, remove automaticamente cercas markdown (como ` ```json `) caso o modelo devolva JSON formatado em bloco de código e decodifica o payload diretamente em `T`. Se o conteúdo não for JSON válido, retorna erro envolvendo `ai.ErrInvalidJSON`.

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/promovaweb/go-sdk/ai"
)

type TicketTriage struct {
	Category string   `json:"category"`
	Priority int      `json:"priority"`
	Tags     []string `json:"tags"`
}

func main() {
	provider := ai.NewMockProvider("classifier").WithResponses(ai.ChatResponse{
		ID: "resp_02",
		Message: ai.AssistantMessage("```json\n" +
			`{"category":"billing","priority":1,"tags":["invoice","urgent"]}` +
			"\n```"),
	})

	schema := json.RawMessage(`{"type":"object","required":["category","priority","tags"]}`)

	triage, resp, err := ai.StructuredOutput[TicketTriage](context.Background(), provider, ai.ChatRequest{
		Model:      "structured-v1",
		JSONSchema: schema,
		Messages: []ai.Message{
			ai.UserMessage("Classifique o chamado: cobrança duplicada na fatura."),
		},
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("ID=%s | Categoria=%s | Prioridade=%d | Tags=%v\n",
		resp.ID, triage.Category, triage.Priority, triage.Tags)
}
```

### 3. Roteamento com Fallback e Hook de Uso (`Router`)

O `Router` tenta provedores e modelos na ordem definida em `[]ai.Route`. Quando uma rota tem sucesso, os hooks registrados com `WithUsageHook` recebem `ai.Usage` (em `int64`, sem `float64`) e a `ai.ChatResponse`, facilitando o débito direto em carteiras de `modules/credits`.

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai"
)

func main() {
	primary := ai.NewMockProvider("primary").WithErrors(
		ai.NewProviderError("primary", "fast-1", 429, "rate_limit", "limite excedido", nil).
			WithRetryable(true),
	)
	backup := ai.NewMockProvider("backup").WithResponses(ai.ChatResponse{
		ID:           "resp_fallback",
		Message:      ai.AssistantMessage("Atendido pelo provedor reserva."),
		FinishReason: "stop",
		Usage: ai.Usage{
			InputTokens:    80,
			OutputTokens:   20,
			TotalTokens:    100,
			CostMicroCents: 1500,
		},
	})

	router := ai.NewRouter(primary, backup).WithUsageHook(func(ctx context.Context, u ai.Usage, resp ai.ChatResponse) {
		// Ponto de integração com modules/credits ou telemetria.
		fmt.Printf("uso contabilizado: provider=%s model=%s micro_cents=%d\n",
			resp.Provider, resp.Model, u.CostMicroCents)
	})

	resp, err := router.ChatWithFallback(
		context.Background(),
		ai.ChatRequest{Messages: []ai.Message{ai.UserMessage("Olá!")}},
		[]ai.Route{
			{Provider: "primary", Model: "fast-1"},
			{Provider: "backup", Model: "reliable-2"},
		},
	)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Resposta final (%s/%s): %s\n", resp.Provider, resp.Model, resp.Message.Text())
}
```

---

## Referência da API

### Interfaces Principais

- **`Provider`**: contrato base de chat completion com `Name() string` e `Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)`.
- **`StreamProvider`**: contrato opcional de streaming com `Stream(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)`.
- **`Embedder`**: contrato de geração de embeddings com `Embed(ctx context.Context, req EmbedRequest) (EmbedResponse, error)`.

### Tipos de Mensagens e Ferramentas

- **`Role`**: constantes `RoleSystem` (`"system"`), `RoleUser` (`"user"`), `RoleAssistant` (`"assistant"`) e `RoleTool` (`"tool"`).
- **`PartType`** e **`Part`**: suporte multimodal com `PartText` (`"text"`), `PartImageURL` (`"image_url"`) e `PartAudio` (`"audio"`), campos `Type`, `Text`, `URL`, `MIMEType`, `Data []byte` e construtores `TextPart`, `ImageURLPart` e `AudioPart`.
- **`Message`**: `Role`, `Content`, `Parts`, `ToolCallID` e `ToolCalls`, com construtores `SystemMessage`, `UserMessage`, `AssistantMessage`, `ToolMessage` e métodos `Text()` e `Clone()`.
- **`ToolDefinition`**: `Name`, `Description` e `Parameters json.RawMessage`.
- **`ToolCall`**: `ID`, `Name` e `Arguments json.RawMessage`.

### Requisições, Respostas, Streaming e Uso

- **`Usage`**: contadores inteiros `InputTokens int64`, `OutputTokens int64`, `TotalTokens int64` e `CostMicroCents int64` (sem ponto flutuante), além do método `Add(Usage) Usage`.
- **`ChatRequest`**: `Model`, `Messages`, `Tools`, `Temperature *float64`, `MaxTokens`, `JSONSchema json.RawMessage` e `Metadata map[string]string`, com método `Clone()`.
- **`ChatResponse`**: `ID`, `Model`, `Provider`, `Message`, `FinishReason` e `Usage`, com método `Clone()`.
- **`StreamChunk`**: `Delta`, `ToolCalls`, `FinishReason`, `Usage *Usage` e `Err error`.
- **`EmbedRequest`** e **`EmbedResponse`**: entrada (`Model`, `Inputs`, `Metadata`) e saída (`Model`, `Provider`, `Embeddings [][]float32`, `Usage`).

### Structured Output, Router e Mock

- **`StructuredOutput[T any](ctx, p, req) (T, ChatResponse, error)`**: chama `p.Chat`, extrai JSON puro ou dentro de cercas markdown e decodifica em `T`.
- **`Route`**: `Provider string` e `Model string`.
- **`UsageHook`**: `func(ctx context.Context, usage Usage, resp ChatResponse)`.
- **`Router`**: criado via `NewRouter(providers ...Provider)`; oferece `Register`, `Provider`, `WithUsageHook`, `WithDefaultRoutes`, `Chat` e `ChatWithFallback`.
- **`MockProvider`**: provedor thread-safe em memória (`NewMockProvider(name)`) que implementa `Provider`, `StreamProvider` e `Embedder`, com `WithResponses`, `WithErrors`, `WithChatFunc`, `WithStreamFunc`, `WithEmbedFunc`, `Calls`, `CallCount` e `Reset`.

### Segurança, Segredos e Erros

- **`Secret`**: tipo de credencial sensível que retorna `"[REDACTED]"` em `String()`, `GoString()`, `LogValue()` (`log/slog`), `MarshalText()` e `MarshalJSON()`, expondo o valor bruto apenas via `Value()`.
- **`RedactSecrets(text string, secrets ...Secret) string`**: remove segredos explícitos e padrões comuns de chaves de API de textos de erro ou log.
- **`ProviderError`**: erro estruturado (`Provider`, `Model`, `StatusCode`, `Code`, `Message`, `Retryable`, `Err`) criado por `NewProviderError(...)`, com redação automática de credenciais na mensagem e no erro encadeado (`Unwrap()`).
- **Erros sentinela**: `ErrProviderNotFound`, `ErrNoRoutes`, `ErrAllRoutesFailed`, `ErrInvalidJSON` e `ErrNilProvider`.

---

## Testes Offline

```bash
cd ai && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

