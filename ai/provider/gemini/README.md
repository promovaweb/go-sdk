# `ai/provider/gemini`: Provedor Google Gemini para Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/provider/gemini.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/provider/gemini)

O módulo `github.com/promovaweb/go-sdk/ai/provider/gemini` (pacote `gemini`) implementa as interfaces `ai.Provider`, `ai.StreamProvider` e `ai.Embedder` diretamente sobre a Google Gemini API (`/v1beta/models/{model}:generateContent`, `:streamGenerateContent?alt=sse` e `:embedContent`), usando **exclusivamente a biblioteca padrão do Go** (zero dependências externas além de `github.com/promovaweb/go-sdk/ai`).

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
go get github.com/promovaweb/go-sdk/ai/provider/gemini
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/provider/gemini`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas `github.com/promovaweb/go-sdk/ai` e biblioteca padrão do Go.

---

## Recursos Principais

- **Google Gemini API (`/v1beta`):** suporte nativo a `:generateContent`, `:streamGenerateContent?alt=sse` e `:embedContent`.
- **Entrada multimodal nativa:** converte `ai.PartText`, `ai.PartImageURL` (URL externa ou `data:` URI) e `ai.PartAudio` (`inlineData` em base64 com `mimeType`).
- **Structured Output (`JSONSchema`):** envia `generationConfig.responseMimeType = "application/json"` e `generationConfig.responseSchema` automaticamente quando `req.JSONSchema` é fornecido.
- **Context Caching (`WithCachedContent`):** associa um recurso `cachedContents/...` pré-armazenado às requisições de geração.
- **Tool Calling completo:** traduz `ai.ToolDefinition` para `functionDeclarations`, decodifica `functionCall` em `ai.ToolCall` e devolve resultados em `functionResponse`.
- **Retry automático com `Retry-After`:** backoff exponencial cancelável via `context.Context` em HTTP `429` e `5xx`.
- **Redação rigorosa de credenciais:** envia a chave no header `x-goog-api-key`, encapsula o segredo em `ai.Secret` e redige tanto o valor bruto quanto qualquer `?key=...` em erros de transporte ou resposta.

---

## Exemplos de Uso

### 1. Chat Multimodal e JSONSchema

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/provider/gemini"
)

func main() {
	provider, err := gemini.New(
		gemini.Config{
			APIKey:       os.Getenv("GEMINI_API_KEY"),
			DefaultModel: "gemini-2.5-flash",
		},
		gemini.WithCachedContent("cachedContents/meu-contexto"),
	)
	if err != nil {
		panic(err)
	}

	resp, err := provider.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{
			ai.SystemMessage("Extraia o resumo em JSON."),
			{
				Role: ai.RoleUser,
				Parts: []ai.Part{
					ai.TextPart("Descreva a imagem enviada."),
					ai.ImageURLPart("https://example.com/banner.jpg"),
				},
			},
		},
		JSONSchema: json.RawMessage(`{"type":"object","properties":{"resumo":{"type":"string"}}}`),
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
	Model:    "gemini-2.5-flash",
	Messages: []ai.Message{ai.UserMessage("Explique embeddings em uma frase.")},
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

### 3. Embeddings e Fallback no `ai.Router`

```go
emb, err := provider.Embed(ctx, ai.EmbedRequest{
	Model:  "text-embedding-004",
	Inputs: []string{"go-sdk", "gemini provider"},
})
if err != nil {
	return err
}
fmt.Printf("Vetores gerados: %d\n", len(emb.Embeddings))

router := ai.NewRouter(provider, backupProvider).WithDefaultRoutes(
	ai.Route{Provider: "gemini", Model: "gemini-2.5-flash"},
	ai.Route{Provider: "anthropic", Model: "claude-sonnet-4-20250514"},
)
```

---

## Referência da API

| Símbolo | Descrição |
| --- | --- |
| `Config` | `APIKey`, `BaseURL`, `DefaultModel`, `MaxRetries` |
| `New(cfg, opts...)` | Cria `*Provider` *thread-safe* |
| `WithHTTPClient` | Injeta `*http.Client` customizado |
| `WithCachedContent` | Associa recurso de *context caching* |
| `WithMaxRetries` | Define máximo de retentativas em `429`/`5xx` |
| `WithBaseDelay` | Define atraso base do backoff exponencial |
| `(*Provider) Chat` | Executa `:generateContent` |
| `(*Provider) Stream` | Streaming SSE em `<-chan ai.StreamChunk` |
| `(*Provider) Embed` | Executa `:embedContent` |

---

## Guia de Operação em Produção

- **Propagação de contexto:** utilize `context.WithTimeout` em toda chamada de geração ou embedding.
- **Segurança de chaves:** nunca passe chaves de API em logs ou URLs públicas; o provedor redige `x-goog-api-key` e `?key=...` automaticamente em `*ai.ProviderError`.
- **Concorrência:** `*Provider` é seguro para uso concorrente em múltiplas goroutines.
- **Fallback automático:** combine `gemini` com `anthropic` ou `ollama` no `ai.Router` para alta disponibilidade.

### Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

### Testes Offline

```bash
cd ai/provider/gemini && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

### Checklist de Adoção

1. Instale o módulo com `go get github.com/promovaweb/go-sdk/ai/provider/gemini`.
2. Defina `GEMINI_API_KEY` no ambiente de execução e valide na inicialização.
3. Utilize `WithCachedContent` ao reutilizar contextos extensos entre chamadas.
4. Use `req.JSONSchema` ou `ai.StructuredOutput[T]` para saídas JSON determinísticas.
5. Plugue o `*gemini.Provider` no `ai.Router` para fallback automático e contabilidade via `ai.UsageHook`.
6. Valide o módulo offline com `go vet ./...` e `go test -race ./...`.

### Compatibilidade com Outros Módulos do SDK

- Integra-se diretamente ao `ai.Router` com fallback ordenado e `ai.UsageHook`.
- Suporta `ai.Embedder` para pipelines de busca vetorial e RAG.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
