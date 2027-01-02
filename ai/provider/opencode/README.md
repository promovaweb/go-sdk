# `ai/provider/opencode`: Provedor OpenCode para `go-sdk/ai`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/provider/opencode.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/provider/opencode)

O pacote `opencode` implementa os contratos `ai.Provider` e `ai.StreamProvider` do `github.com/promovaweb/go-sdk/ai` para integrar aplicações Go com o **OpenCode**, usando exclusivamente a biblioteca padrão do Go (zero dependências externas).

Ele oferece dois modos de operação:

- **Cliente HTTP (`New`)**: conecta a um servidor OpenCode local ou remoto pela API nativa de sessões (`POST /session`, `POST /session/{id}/message`, `GET /event` SSE) ou pelo endpoint compatível com OpenAI (`/v1/chat/completions`), com suporte a autenticação Basic/Bearer e redação automática de segredos em erros.
- **Runner CLI (`NewCLIClient`)**: aciona o binário `opencode` em modo headless (`opencode run --format json`) por meio da interface injetável `CommandRunner`, permitindo automações sem servidor HTTP e testes 100% offline com `FakeRunner`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/provider/opencode
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/provider/opencode`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/ai` e biblioteca padrão do Go.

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
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos de Uso

### 1. Cliente HTTP (API Nativa de Sessões)

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/provider/opencode"
)

func main() {
	client := opencode.New(
		opencode.WithBaseURL("http://127.0.0.1:4096"),
		opencode.WithBasicAuth("opencode", "sua-senha"),
		opencode.WithDefaultModel("anthropic/claude-sonnet-4"),
	)

	resp, err := client.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{
			ai.SystemMessage("Responda em português de forma objetiva."),
			ai.UserMessage("Resuma os principais arquivos do projeto."),
		},
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("[%s/%s] %s (tokens=%d)\n",
		resp.Provider, resp.Model, resp.Message.Text(), resp.Usage.TotalTokens)
}
```

### 2. Cliente HTTP (Modo Compatível com OpenAI + Streaming)

```go
client := opencode.New(
	opencode.WithBaseURL("http://127.0.0.1:4096"),
	opencode.WithOpenAICompatible(true),
	opencode.WithBearerToken("seu-token"),
	opencode.WithDefaultModel("qwen-2.5-coder"),
)

stream, err := client.Stream(context.Background(), ai.ChatRequest{
	Messages: []ai.Message{ai.UserMessage("Explique goroutines em 3 frases.")},
})
if err != nil {
	panic(err)
}

for chunk := range stream {
	if chunk.Err != nil {
		panic(chunk.Err)
	}
	fmt.Print(chunk.Delta)
}
```

### 3. Runner CLI Headless (`NewCLIClient`)

```go
cli := opencode.NewCLIClient(
	opencode.WithBinary("opencode"),
	opencode.WithCLIDefaultModel("anthropic/claude-sonnet-4"),
	opencode.WithCLIDir("/caminho/do/repositorio"),
)

resp, err := cli.Chat(context.Background(), ai.ChatRequest{
	Messages: []ai.Message{ai.UserMessage("Liste os testes que falharam.")},
})
if err != nil {
	panic(err)
}

fmt.Println(resp.Message.Text())
```

---

## Opções Principais

### Cliente HTTP (`New`)

- `WithBaseURL(url)`: endereço base do servidor (padrão `http://127.0.0.1:4096`).
- `WithEndpointMode(mode)` / `WithOpenAICompatible(bool)`: alterna entre `ModeSession` e `ModeOpenAI`.
- `WithBasicAuth(user, pass)` / `WithBearerToken(token)`: autenticação HTTP com redação automática via `ai.Secret`.
- `WithDefaultModel(model)`: modelo padrão (aceita `provider/model` no modo sessão).
- `WithSessionID(id)` / `WithDirectory(dir)` / `WithAgent(agent)`: controle de sessão, diretório (`x-opencode-directory`) e agente.
- `WithHTTPClient(hc)` / `WithName(name)`: customização de transporte e nome do provedor.

### Runner CLI (`NewCLIClient`)

- `WithBinary(path)`: caminho do binário (padrão `"opencode"`).
- `WithRunner(CommandRunner)`: injeta executor customizado (padrão `ExecRunner{}`).
- `WithCLIDefaultModel(model)` / `WithCLISessionID(id)` / `WithCLIAgent(agent)`: flags `--model`, `--session` e `--agent`.
- `WithCLIDir(dir)` / `WithCLIEnv(env...)` / `WithCLIExtraArgs(args...)`: diretório, ambiente e flags adicionais.
- `WithCLISecrets(secrets...)`: segredos redigidos em mensagens de erro.

---

## Testes Offline

```bash
cd ai/provider/opencode && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

