# `ai/provider/openai`: Provedor OpenAI para Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/provider/openai.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/provider/openai)

O módulo `github.com/promovaweb/go-sdk/ai/provider/openai` (pacote `openai`) implementa as interfaces `ai.Provider`, `ai.StreamProvider` e `ai.Embedder` sobre a API HTTP da OpenAI (`/v1/chat/completions` e `/v1/embeddings`), usando **exclusivamente a biblioteca padrão do Go** (zero dependências externas além de `github.com/promovaweb/go-sdk/ai`).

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
go get github.com/promovaweb/go-sdk/ai/provider/openai
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/provider/openai`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas `github.com/promovaweb/go-sdk/ai` e biblioteca padrão do Go.

---

## Arquitetura e Segurança

- **Compatível com `ai.Router`:** satisfaz `ai.Provider`, `ai.StreamProvider` e `ai.Embedder` sem adaptadores extras.
- **Redação automática da `APIKey`:** `*APIError` aplica `ai.RedactSecrets` em mensagens de erro HTTP e transporte.
- **Classificação de retentativa:** `(*APIError).Retryable()` sinaliza HTTP `429` e `5xx`.
- **Transporte injetável:** `WithHTTPClient` permite configurar timeouts, proxies ou `httptest.NewServer` em testes offline.

---

## Exemplos de Uso

### 1. Chat Completion

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/provider/openai"
)

func main() {
	client, err := openai.New(openai.Config{
		APIKey:       os.Getenv("OPENAI_API_KEY"),
		Organization: os.Getenv("OPENAI_ORG_ID"), // opcional
		DefaultModel: "gpt-4o-mini",
	})
	if err != nil {
		panic(err)
	}

	resp, err := client.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{
			ai.SystemMessage("Responda de forma objetiva em português."),
			ai.UserMessage("Resuma o status do projeto."),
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
ch, err := client.Stream(ctx, ai.ChatRequest{
	Model:    "gpt-4o-mini",
	Messages: []ai.Message{ai.UserMessage("Explique streaming SSE em uma frase.")},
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

### 3. Embeddings e Fallback via `ai.Router`

```go
emb, err := client.Embed(ctx, ai.EmbedRequest{
	Model:  "text-embedding-3-small",
	Inputs: []string{"go-sdk", "openai provider"},
})
if err != nil {
	return err
}
fmt.Printf("Vetores gerados: %d\n", len(emb.Embeddings))

router := ai.NewRouter(client)
resp, err := router.ChatWithFallback(ctx, req, []ai.Route{
	{Provider: "openai", Model: "gpt-4o-mini"},
})
```

---

## Referência Completa da API

| Símbolo | Descrição |
| --- | --- |
| `Config` | `APIKey` (obrigatório), `BaseURL` (padrão `https://api.openai.com/v1`), `Organization`, `DefaultModel` |
| `New(cfg Config, opts ...Option)` | Cria o cliente *thread-safe* |
| `WithHTTPClient(*http.Client)` | Injeta cliente HTTP customizado |
| `(*Client) Chat(ctx, ai.ChatRequest)` | Executa `/v1/chat/completions` |
| `(*Client) Stream(ctx, ai.ChatRequest)` | Streaming SSE em canal `<-chan ai.StreamChunk` |
| `(*Client) Embed(ctx, ai.EmbedRequest)` | Executa `/v1/embeddings` |
| `*APIError` | `StatusCode`, `Type`, `Code`, `Param`, `RequestID`, `Retryable()` |

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd ai/provider/openai && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `ai/provider/openai` (`github.com/promovaweb/go-sdk/ai/provider/openai`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Config`, `Option`, `Client`, `APIError`.
- **Opções `With*`:** `WithHTTPClient`.
- **Construtores e funções:** `New`.
- **Métodos principais:** `Name`, `Error`, `Unwrap`, `Retryable`, `Chat`, `Stream`, `Embed`, `UnmarshalJSON`, `String`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/ai/provider/openai`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd ai/provider/openai && GOWORK=off go vet ./...
cd ai/provider/openai && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
