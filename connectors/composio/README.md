<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Composio SDK para Go" height="96">
</p>

<h1 align="center">Composio SDK para Go</h1>

<p align="center">
  <img src="docs/assets/composio.svg" alt="Composio" height="48">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Composio no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/composio-sdk-go"></a>
</p>

<p align="center">
  <a href="https://promovaweb.com/discord"><img alt="Discord: obter ajuda e conversar com a Comunidade" src="https://img.shields.io/badge/Discord-Obter%20ajuda%20e%20conversar%20com%20a%20Comunidade-5865F2?style=for-the-badge&logo=discord&logoColor=white"></a>
</p>

> Este SDK foi criado com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit)
> e as skills do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills),
> e você pode criar o seu próprio SDK em Go seguindo o mesmo modelo.

## Comece com seu agente

Copie o bloco abaixo, troque o trecho entre colchetes pelo que você quer fazer e envie ao seu agente de código (Claude Code, Codex, Cursor, Antigravity ou Muse):

```text
Quero integrar o Composio neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: gerar um link de conexão OAuth para o usuário e executar uma ferramenta do Gmail tratando erros do provedor]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Composio ao seu assistente de IA (MCP)**

```text
Quero conectar o Composio ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar a chave da API e em qual variável colocar, suba com o perfil padrão somente leitura isolado por UserID (pergunte antes de ligar escrita, desconexão ou execução de ferramentas) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Zero dependências externas**: 100% biblioteca padrão do Go no `go.mod`.
- **Platform API v3.1**: cobertura integral do contrato OpenAPI v3.1 em serviços tipados (`Tools`, `ConnectedAccounts`, `AuthConfigs`, `Toolkits`, `Files`, `Logs`, `Triggers`, `WebhookSubscriptions`, `WebhookEndpoints`, `ToolRouter`, `MCP`, `Projects`, `Org`, `Auth`), com preservação de campos extras em `Extra`.
- **Três chaves isoladas por rota**: `x-api-key` (`WithAPIKey`), `x-org-api-key` (`WithOrgAPIKey`) e `x-user-api-key` (`WithUserAPIKey`) enviadas apenas nas rotas que aceitam cada esquema. Credenciais em `Secret` e redação automática de segredos e dados pessoais ecoados em erros.
- **Upload seguro para URLs pré-assinadas**: `Files.PutPresigned` envia em fluxo com prazo de inatividade, sem enviar nenhuma chave da Composio e sem expor a URL pré-assinada em erros ou logs.
- **Erros lógicos e de provedor separados**: HTTP 200 com `successful: false` retorna `*ToolExecutionError` (`ErrToolExecution`), distinguindo falhas de provedores externos (`ErrProviderError`) de falhas da plataforma Composio e expondo slug, código, subcódigo, status e mensagem já protegidos.
- **Proteção contra duplicação**: operações de escrita, exclusão e execução de ferramentas nunca se repetem sozinhas nem seguem redirecionamentos; resposta 2xx ilegível retorna `ErrWriteResponseUnreadable`.
- **Standard Webhooks**: `VerifyWebhook` e `ParseWebhook` com headers `webhook-id`, `webhook-timestamp` e `webhook-signature`, suporte a `whsec_` em base64 e rotação de chaves.
- **Servidor falso em memória**: pacote `composiotest` para testes determinísticos sem rede.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio@latest
```

## Primeiro uso

Defina a chave do projeto na variável `COMPOSIO_API_KEY`:

```bash
export COMPOSIO_API_KEY="sua-chave"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

func main() {
	client, err := composio.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, resp, err := client.Tools.Execute(context.Background(), "GMAIL_FETCH_EMAILS", composio.ToolExecuteRequest{
		UserID:  "user_demo",
		Version: "20261225_00",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("log=%s req=%s data=%s\n", res.LogID, resp.RequestID, string(res.Data))
}
```

Você também pode configurar o cliente diretamente sem variáveis de ambiente:

```go
client, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
```

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Listar ferramentas com iterador

```go
for tool, err := range client.Tools.All(ctx, &composio.ToolListOptions{
	ToolkitSlug: "gmail",
}) {
	if err != nil {
		return err
	}
	fmt.Println(tool.Slug, tool.Name)
}
```

### Criar link de conexão para uma conta

```go
link, _, err := client.ConnectedAccounts.Link(ctx, composio.ConnectLinkRequest{
	AuthConfigID: "ac_123",
	UserID:       "user_demo",
})
if err != nil {
	return err
}
fmt.Println(link.ConnectedAccountID, link.RedirectURL)
```

Mais exemplos executáveis em [examples/basic](examples/basic/main.go) e [examples/webhook](examples/webhook/main.go).

## Webhooks

`ParseWebhook` valida assinaturas no padrão **Standard Webhooks** (`webhook-id`, `webhook-timestamp` e `webhook-signature`) com janela de tolerância de 5 minutos e suporte a segredos `whsec_` em base64 e rotação de chaves:

```go
event, err := composio.ParseWebhook(body, r.Header, secret)
if err != nil {
	if errors.Is(err, composio.ErrInvalidSignature) {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}
	http.Error(w, "invalid event payload", http.StatusBadRequest)
	return
}
fmt.Println(event.ID, event.Type)
```

## Erros e novas tentativas

Respostas não `2xx` retornam `*composio.APIError`, compatível com `errors.Is` nas sentinelas (`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrRateLimited`, `ErrServer`). Quando `Tools.Execute` retorna HTTP `200` com `successful: false`, o SDK devolve `*composio.ToolExecutionError`:

```go
res, _, err := client.Tools.Execute(ctx, "GMAIL_FETCH_EMAILS", req)
if err != nil {
	var toolErr *composio.ToolExecutionError
	if errors.As(err, &toolErr) {
		fmt.Printf("ferramenta=%s origem=%s codigo=%s log=%s\n",
			toolErr.ToolSlug, toolErr.Source, toolErr.ProviderCode, toolErr.LogID)
	}
	if errors.Is(err, composio.ErrWriteResponseUnreadable) {
		// O servidor aceitou a escrita (2xx), mas o corpo não pôde ser lido.
		// Confira o estado da conta antes de tentar novamente.
	}
	return err
}
fmt.Println(res.LogID)
```

Detalhes completos em [Erros](docs/errors.md), [HTTP, retry e logs](docs/http.md) e [Configuração](docs/configuration.md).

## Testes na sua aplicação

Use o pacote `composiotest` para simular execuções de ferramentas, webhooks e uploads pré-assinados sem rede:

```go
srv := composiotest.NewServer(t)
srv.HandleTool("GMAIL_FETCH_EMAILS", func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
	return composio.ToolExecuteResponse{
		Successful: true,
		LogID:      "log_1",
		Data:       json.RawMessage(`{"messages":[{"id":"msg_1"}]}`),
	}
})
client := srv.Client()
```

## Servidor MCP

O submódulo [`github.com/promovaweb/go-sdk/connectors/composio/mcp`](mcp/README.md) oferece um servidor MCP pronto para administrar contas conectadas, serviços, ferramentas, registros de execução e gatilhos no Composio a partir de assistentes de IA. Ele começa somente leitura e isolado por `UserID`, exige confirmação humana com prévia completa antes de qualquer escrita e mantém desconexão (`disconnect`) e execução controlada (`tool_execute` via `WithAllowedTools`) em grupos isolados.

Veja o guia em [mcp/README.md](mcp/README.md) e a referência das ferramentas em [mcp/docs/tools.md](mcp/docs/tools.md).

## Pacotes prontos

Se você quer chamadas tipadas e atalhos de publicação sobre esta base, use os pacotes prontos por rede:

- [Instagram SDK para Go, pelo Composio](https://github.com/promovaweb/instagram-composio-sdk-go)
- [LinkedIn SDK para Go, pelo Composio](https://github.com/promovaweb/linkedin-composio-sdk-go)

## Documentação

- [Servidor MCP](mcp/README.md) e [referência de ferramentas MCP](mcp/docs/tools.md)
- [Referência de métodos](docs/methods.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Autenticação](docs/authentication.md)
- [Configuração](docs/configuration.md)
- [HTTP, retry e logs](docs/http.md)
- [Erros](docs/errors.md)
- [Paginação](docs/pagination.md)
- [Webhooks](docs/webhooks.md)
- [Testes com `composiotest`](docs/testing.md)
- [Arquitetura](docs/architecture.md)

## Feito com o Go SDK Starter Kit

> Este pacote foi criado com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit)
> e as skills do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills).
> Você pode usar o mesmo template e as mesmas skills para criar o seu próprio SDK
> em Go com biblioteca padrão, especificações e testes de contrato.

<!-- colaboracao:inicio -->
## Colabore

Não recebemos pull requests neste repositório. Se você encontrou um erro, teve uma ideia ou quer propor uma melhoria, copie a frase abaixo e cole no seu agente de IA para abrir uma issue:

```text
Leia https://raw.githubusercontent.com/promovaweb/composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
