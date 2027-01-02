# `ai/provider/ollama`: Provedor Ollama (Local e VPS) para Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/provider/ollama.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/provider/ollama)

O módulo `github.com/promovaweb/go-sdk/ai/provider/ollama` (pacote `ollama`) implementa as interfaces `ai.Provider`, `ai.StreamProvider` e `ai.Embedder` sobre a API HTTP do Ollama (`/api/chat` e `/api/embed`), ideal para execução local ou em VPS dedicada sem custo por token, usando **exclusivamente a biblioteca padrão do Go** (zero dependências externas além de `github.com/promovaweb/go-sdk/ai`).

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
go get github.com/promovaweb/go-sdk/ai/provider/ollama
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/provider/ollama`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas `github.com/promovaweb/go-sdk/ai` e biblioteca padrão do Go.

---

## Recursos Principais

- **Endpoint local ou remoto:** `BaseURL` assume `http://localhost:11434` por padrão e pode apontar para uma VPS dedicada com proxy reverso.
- **`APIKey` opcional com redação automática:** quando informada, é enviada no cabeçalho `Authorization: Bearer ...` e automaticamente redigida em erros via `ai.Secret` e `ai.RedactSecrets`.
- **Streaming NDJSON nativo:** lê cada linha JSON emitida por `POST /api/chat` (`stream: true`) e entrega fragmentos incrementais em `<-chan ai.StreamChunk`.
- **Tool Calling e Structured Output:** suporta `ai.ToolDefinition` / `ai.ToolCall` e envia `req.JSONSchema` no campo `format`.
- **Embeddings via `/api/embed`:** gera vetores `[][]float32` com contabilização de `prompt_eval_count` em `ai.Usage`.
- **Retry automático com `Retry-After`:** backoff exponencial cancelável via `context.Context` em erros transitórios (`429` e `5xx`).

---

## Exemplos de Uso

### 1. Chat Local ou em VPS Protegida por Proxy

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/provider/ollama"
)

func main() {
	provider, err := ollama.New(ollama.Config{
		BaseURL:      os.Getenv("OLLAMA_BASE_URL"), // vazio usa http://localhost:11434
		APIKey:       os.Getenv("OLLAMA_API_KEY"),  // opcional para proxy/VPS
		DefaultModel: "llama3.2",
	})
	if err != nil {
		panic(err)
	}

	resp, err := provider.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{
			ai.SystemMessage("Responda de forma concisa em português."),
			ai.UserMessage("Quais são as vantagens de rodar modelos localmente?"),
		},
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("[%s/%s] %s (tokens=%d)\n",
		resp.Provider, resp.Model, resp.Message.Text(), resp.Usage.TotalTokens)
}
```

### 2. Streaming NDJSON

```go
ch, err := provider.Stream(ctx, ai.ChatRequest{
	Model:    "llama3.2",
	Messages: []ai.Message{ai.UserMessage("Explique NDJSON em uma frase.")},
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

### 3. Embeddings, Tool Calling e Fallback no `ai.Router`

```go
emb, err := provider.Embed(ctx, ai.EmbedRequest{
	Model:  "nomic-embed-text",
	Inputs: []string{"go-sdk", "ollama self-hosted"},
})
if err != nil {
	return err
}
fmt.Printf("Vetores gerados: %d\n", len(emb.Embeddings))

router := ai.NewRouter(provider, cloudBackup).WithDefaultRoutes(
	ai.Route{Provider: "ollama", Model: "llama3.2"},
	ai.Route{Provider: "anthropic", Model: "claude-sonnet-4-20250514"},
)

resp, err := router.Chat(ctx, ai.ChatRequest{
	Messages: []ai.Message{ai.UserMessage("Consulte o estoque do SKU-10.")},
	Tools: []ai.ToolDefinition{{
		Name:        "check_stock",
		Description: "Consulta estoque por SKU",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"sku":{"type":"string"}}}`),
	}},
})
if err != nil {
	return err
}
fmt.Printf("Tool calls: %d\n", len(resp.Message.ToolCalls))
```

---

## Referência da API

| Símbolo | Descrição |
| --- | --- |
| `Config` | `BaseURL`, `APIKey` (opcional), `DefaultModel`, `MaxRetries` |
| `New(cfg, opts...)` | Cria `*Provider` *thread-safe* |
| `WithHTTPClient` | Injeta `*http.Client` customizado |
| `WithMaxRetries` | Define máximo de retentativas em `429`/`5xx` |
| `WithBaseDelay` | Define atraso base do backoff exponencial |
| `(*Provider) Chat` | Executa `POST /api/chat` (`stream: false`) |
| `(*Provider) Stream` | Streaming NDJSON em `<-chan ai.StreamChunk` |
| `(*Provider) Embed` | Executa `POST /api/embed` |

---

## Guia de Operação em Produção

- **Timeouts adequados:** modelos locais podem levar alguns segundos para carregar na primeira chamada; configure `context.WithTimeout` compatível.
- **Proteção de endpoint:** ao expor o Ollama em uma VPS, proteja o acesso com proxy reverso e token Bearer configurado em `Config.APIKey`.
- **Concorrência:** `*Provider` é seguro para uso simultâneo por múltiplas goroutines.
- **Fallback híbrido:** use `ollama` como rota primária no `ai.Router` e um provedor em nuvem como fallback para picos de carga.

### Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

### Testes Offline

```bash
cd ai/provider/ollama && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

### Checklist de Adoção

1. Instale o módulo com `go get github.com/promovaweb/go-sdk/ai/provider/ollama`.
2. Configure `OLLAMA_BASE_URL` (padrão `http://localhost:11434`) para apontar ao servidor local ou VPS.
3. Configure `OLLAMA_API_KEY` quando o endpoint estiver protegido por proxy reverso com Bearer token.
4. Ajuste `WithMaxRetries` e `WithHTTPClient` com timeout adequado ao tamanho do modelo carregado.
5. Plugue o `*ollama.Provider` no `ai.Router` com fallback em nuvem para alta disponibilidade.
6. Valide o módulo offline com `go vet ./...` e `go test -race ./...`.

### Compatibilidade com Outros Módulos do SDK

- Integra-se diretamente ao `ai.Router` com fallback ordenado e `ai.UsageHook`.
- Suporta `ai.Embedder` para indexação vetorial local sem custo por token.
- Funciona com `ai.StructuredOutput[T]` via campo `format` da API Ollama.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
