# `ai/provider/opencode` — Provedor OpenCode (Sessão Nativa, OpenAI e CLI)

## Visão Geral e Casos de Uso

O pacote `ai/provider/opencode` implementa `ai.Provider` e `ai.StreamProvider` contra um servidor OpenCode local ou remoto, suportando dois protocolos HTTP (`ModeSession` nativo via `/session` + `/event` SSE, e `ModeOpenAI` via `/v1/chat/completions`), além de execução headless via CLI (`cli.go`). É **stdlib pura**.

- **Termfy Go**: integra agentes Go diretamente ao servidor OpenCode local (`http://127.0.0.1:4096`).
- **Full-Stack Go**: reaproveita sessões existentes (`WithSessionID`) e define diretório/agente (`WithDirectory`, `WithAgent`).
- **Laravel Go**: troca facilmente entre `ModeSession` e `ModeOpenAI` via `WithEndpointMode` ou `WithOpenAICompatible`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/provider/opencode
```

Dependência interna: `github.com/promovaweb/go-sdk/ai`.

## Arquitetura e Segurança

- **Credenciais protegidas**: `WithBearerToken` e `WithBasicAuth` armazenam segredos como `ai.Secret`.
- **Timeout padrão explícito**: `DefaultTimeout = 60s` no `http.Client` interno.
- **Flexibilidade de protocolo**: `ModeSession` usa sessões nativas; `ModeOpenAI` usa `/v1/chat/completions`.

## Exemplos Completos de Código em Go

### Exemplo 1: Cliente em modo sessão nativa com Bearer token

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/provider/opencode"
)

func main() {
	client := opencode.New(
		opencode.WithBaseURL("http://127.0.0.1:4096"),
		opencode.WithEndpointMode(opencode.ModeSession),
		opencode.WithDirectory("/workspace/meu-projeto"),
		opencode.WithBearerToken(os.Getenv("OPENCODE_TOKEN")),
	)

	resp, err := client.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Liste os módulos principais deste projeto.")},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.Message.Text())
}
```

### Exemplo 2: Modo compatível com OpenAI

```go
package main

import "github.com/promovaweb/go-sdk/ai/provider/opencode"

func newOpenAICompat() *opencode.Client {
	return opencode.New(
		opencode.WithBaseURL("http://127.0.0.1:4096"),
		opencode.WithOpenAICompatible(true),
		opencode.WithDefaultModel("default"),
	)
}
```

## Referência Completa da API

### Constantes e modos

- `DefaultProviderName = "opencode"`.
- `DefaultBaseURL = "http://127.0.0.1:4096"`.
- `DefaultTimeout = 60 * time.Second`.
- `EndpointMode`: `ModeSession` (`"session"`), `ModeOpenAI` (`"openai"`).

### Opções `With*`

- `WithName(name)`, `WithBaseURL(rawURL)`, `WithEndpointMode(mode)`, `WithOpenAICompatible(enabled)`.
- `WithDefaultModel(model)`, `WithSessionID(sessionID)`, `WithDirectory(dir)`, `WithAgent(agent)`.
- `WithBearerToken(token)`, `WithBasicAuth(username, password)`, `WithHTTPClient(hc)`.

### Construtor

- `New(opts ...Option) *Client` — implementa `ai.Provider` e `ai.StreamProvider`.

## Testes Offline

```bash
cd ai && go test -race ./provider/opencode/...
```

- Use `httptest.NewServer` + `WithBaseURL` para testar ambos os modos (`ModeSession` e `ModeOpenAI`), autenticação e headers `x-opencode-directory`.
