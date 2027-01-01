<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Chatwoot SDK para Go" height="96">
</p>

<h1 align="center">Chatwoot SDK para Go</h1>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/chatwoot-dark.svg">
    <img src="docs/assets/chatwoot.svg" alt="Chatwoot" height="48">
  </picture>
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Chatwoot no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/chatwoot/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/chatwoot/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/chatwoot/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/chatwoot-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/chatwoot"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/chatwoot.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/chatwoot-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/chatwoot-sdk-go"></a>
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
Quero integrar o Chatwoot neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: registrar uma nota interna numa conversa quando um evento do meu sistema acontecer e receber webhooks assinados]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/chatwoot-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Chatwoot ao seu assistente de IA (MCP)**

```text
Quero conectar o Chatwoot ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/chatwoot-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga quais variáveis configurar para a minha instância self-hosted, suba com o perfil padrão somente leitura (pergunte antes de ligar escrita, resposta ao cliente ou Platform API) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Zero dependências externas**: 100% biblioteca padrão do Go no `go.mod`.
- **Cobertura completa do OpenAPI 3.1.0 do Chatwoot** nas três APIs:
  - **Application API** (`Client`): Profile, Account, Contacts, Conversations, Messages (com anexos em stream), Inboxes, Agents, Teams, Labels, Webhooks, Account AgentBots, Canned Responses, Custom Attributes, Custom Filters, Automation Rules, Campaigns, Integrations, Reports v1/v2 (com CSV em stream), Data Exports (com download em stream), Help Center e Audit Logs.
  - **Client API** (`PublicClient`): Inboxes, Contacts, Conversations e Messages sob `/public/api/v1`.
  - **Platform API** (`PlatformClient`): Accounts, Account Users, Users (com SSO login e rotação de token) e AgentBots sob `/platform/api/v1`.
- **Foco em self-hosted**: URL base sempre explícita (`WithBaseURL` ou `CHATWOOT_BASE_URL`); HTTPS obrigatório por padrão, com HTTP permitido em loopback ou via `WithAllowInsecureHTTP()`.
- **Isolamento de credenciais por superfície**: três clientes separados (`Client`, `PlatformClient` e `PublicClient`) impedem que um token siga para a API errada. Credenciais sempre em `Secret`, sem vazar em logs, erros ou JSON.
- **Autenticação dual**: padrão `Authorization: Bearer` (Chatwoot `v4.19.0+`) e opção `WithAPIKey` (`api_access_token`) para instâncias self-hosted anteriores à `v4.19.0`.
- **Proteção contra duplicidade e danos**: escritas (`POST`, `PUT`, `PATCH`, `DELETE`) nunca se repetem automaticamente após falha e nunca seguem redirecionamentos.
- **Tipos tolerantes**: `Timestamp` aceita Unix epoch (inteiro/float/texto) e RFC 3339; `MessageType` aceita inteiro (`0`..`3`) e texto (`"incoming"`, `"outgoing"`, `"activity"`, `"template"`).
- **Webhooks seguros**: `VerifyWebhook`, `ParseWebhook` e `ReadAndParseWebhook` validam `X-Chatwoot-Signature` (`sha256=...`) em tempo constante, janela do `X-Chatwoot-Timestamp` e limite de tamanho do corpo.
- **Servidor falso rigoroso**: pacote `chatwoottest` para testes determinísticos sem rede.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/chatwoot
```

## Primeiro uso

Defina a URL da sua instância self-hosted e o token de usuário ou bot:

```bash
export CHATWOOT_BASE_URL="https://chat.suaempresa.com.br"
export CHATWOOT_API_TOKEN="seu-token-de-api"
# Para instâncias anteriores à v4.19.0:
# export CHATWOOT_AUTH_HEADER="api_key"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/connectors/chatwoot"
)

func main() {
	client, err := chatwoot.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	msg, _, err := client.Messages.Create(context.Background(), 1, 100, chatwoot.MessageCreate{
		Content:     "Olá! Como posso ajudar?",
		MessageType: chatwoot.MessageTypeOutgoing,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(msg.ID, msg.MessageType)
}
```

Você também pode instanciar diretamente sem variáveis de ambiente:

```go
client, err := chatwoot.NewClient(
	chatwoot.WithBaseURL("https://chat.suaempresa.com.br"),
	chatwoot.WithBearerToken(chatwoot.NewSecret(token)),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=chatwoot-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=chatwoot-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=chatwoot-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=chatwoot-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Platform API (Super Admin) e Client API (pública)

```go
platform, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.suaempresa.com.br"),
	chatwoot.WithBearerToken(chatwoot.NewSecret(platformToken)),
)

pub, err := chatwoot.NewPublicClient(
	chatwoot.WithBaseURL("https://chat.suaempresa.com.br"),
)
```

Mais exemplos executáveis em [examples/basic](examples/basic/main.go) e [examples/webhook](examples/webhook/main.go).

## Webhooks

```go
ev, err := chatwoot.ReadAndParseWebhook(
	r.Body,
	r.Header,
	chatwoot.NewSecret(webhookSecret),
)
if err != nil {
	// ErrInvalidSignature ou ErrWebhookPayloadTooLarge
}
if ev.Event == chatwoot.WebhookEventMessageCreated {
	fmt.Println(ev.ID, ev.MessageType, ev.Content)
}
```

## Erros e novas tentativas

Toda resposta não `2xx` retorna `*chatwoot.APIError`, compatível com `errors.Is` nas sentinelas (`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrUnprocessableEntity`, `ErrRateLimited`, `ErrServer`), com redação automática de credenciais ecoadas pelo servidor.

- **Retries apenas em leitura**: operações de leitura repetem em falhas transitórias (`408`, `429`, `502`, `503`, `504` e erros de rede), respeitando `Retry-After` e `RateLimit-Reset`.
- **Escritas protegidas**: `POST`, `PUT`, `PATCH` e `DELETE` nunca se repetem automaticamente e nunca seguem redirecionamentos. Se um `2xx` vier com corpo ilegível, o SDK devolve `*chatwoot.WriteResponseError` (`ErrWriteResponseUnreadable`) junto com `*chatwoot.Response`.

Detalhes completos em [Erros](docs/errors.md) e [Transporte HTTP e retries](docs/http.md).

## Testes na sua aplicação

Use o pacote `chatwoottest` para testar integrações sem rede:

```go
srv := chatwoottest.NewServer(t)
client, err := srv.Client()
```

## Servidor MCP

O servidor MCP para assistentes fica no módulo separado `github.com/promovaweb/go-sdk/connectors/chatwoot/mcp`, mantendo o SDK principal só na biblioteca padrão do Go. Ele começa em modo somente leitura para consultar filas de espera, resumo de conversas abertas, histórico de contatos e conversas sem responsável; escrita exige confirmação humana com prévia completa, e resposta externa ao cliente e Platform API ficam em grupos isolados.

Veja o [guia do servidor MCP](docs/mcp.md) e o [catálogo de ferramentas](mcp/docs/tools.md).

## Próximos passos

Eventos ao vivo via **Action Cable (WebSocket)** ficaram fora da `v0.1.0` para manter o módulo raiz 100% na biblioteca padrão do Go e estão planejados como subpacote opcional em versão futura.

## Documentação

- [Servidor MCP](docs/mcp.md) e [catálogo de ferramentas](mcp/docs/tools.md)
- [Referência de métodos](docs/methods.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Autenticação](docs/authentication.md)
- [Configuração](docs/configuration.md)
- [Transporte HTTP e retries](docs/http.md)
- [Erros](docs/errors.md)
- [Paginação](docs/pagination.md)
- [Webhooks](docs/webhooks.md)
- [Testes e servidor falso](docs/testing.md)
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
Leia https://raw.githubusercontent.com/promovaweb/chatwoot-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/chatwoot-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/chatwoot/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
