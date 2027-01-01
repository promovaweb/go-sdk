<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Mautic SDK para Go" height="96">
</p>

<h1 align="center">Mautic SDK para Go</h1>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/mautic-dark.svg">
    <img src="docs/assets/mautic.svg" alt="Mautic" height="48">
  </picture>
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Mautic no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/mautic/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/mautic/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/mautic/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/mautic-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/mautic"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/mautic.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/mautic-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/mautic-sdk-go"></a>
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
Quero integrar o Mautic neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: criar ou atualizar contatos com campos personalizados, adicioná-los a uma campanha e verificar webhooks com Webhook-Signature]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/mautic-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Mautic ao seu assistente de IA (MCP)**

```text
Quero conectar o Mautic ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/mautic-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga quais credenciais configurar na minha instância do Mautic e em quais variáveis colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar envio de e-mail, remoção de Do Not Contact ou exclusões) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Biblioteca padrão pura**: zero dependências externas no `go.mod`.
- **Cobertura completa da API REST v1**: contatos, segmentos, campanhas, eventos de campanha, e-mails, formulários, empresas, pontos, gatilhos, grupos, insights, tags, webhooks, campos personalizados, notas, estágios, categorias, dispositivos, projetos (Mautic 7+), ativos, landing pages, conteúdo dinâmico, SMS, relatórios, estatísticas, usuários, papéis, arquivos, temas, dashboard, mensagens de marketing, notificações, Focus e tweets.
- **Self-hosted por padrão**: URL base obrigatória (`WithBaseURL` ou `MAUTIC_BASE_URL`), aceitando subpasta (`/mautic`) e normalizando `/api`. HTTPS obrigatório fora de loopback, com opt-in explícito via `WithAllowInsecureHTTP`.
- **Autenticação completa e redação de segredos**: HTTP Basic (`BasicAuth`), Bearer (`BearerAuth`) e OAuth 2.0 (`ClientCredentials`, `AuthorizationCodeURL` com `state` obrigatório, `ExchangeAuthorizationCode` e `RefreshTokenSource` com rotação automática e callback `OnToken`). Renovação single-flight, cancelamento isolado por chamador, invalidação de token em HTTP 401 com uma única nova tentativa em `GET` seguro e redação de credenciais (Basic, Bearer, OAuth 2.0 e `Secret`s no corpo) em forma crua, URL-encoded e base64 nos erros.
- **Decodificação resiliente para PHP/Mautic**: `ListMap[T]` decodifica objetos indexados por ID com ordem estável, arrays e `[]` vazio; `FlexInt` e `FlexValue` aceitam os tipos variáveis do PHP; `Timestamp` aceita RFC 3339, `YYYY-MM-DD HH:MM:SS` e `YYYY-MM-DD`; filtros, campos/ações de formulário, eventos de gatilho e canais tipados (`FilterRule`, `ReportFilter`, `FormField`, `FormAction`, `FormSubmissionResults`, `PointTriggerEvent`, `MarketingMessageChannel`); campos customizados em `Fields`/`CustomFields`; campos desconhecidos preservados em `Extra`; todos os tipos aceitam `null`.
- **Proteção contra efeitos colaterais duplicados**: escritas (`POST`, `PUT`, `PATCH`, `DELETE`) e `GET /api/smses/{id}/contact/{contactId}/send` nunca repetem sozinhas, nunca seguem redirecionamentos e devolvem `*AcceptedWriteError` (casando com `ErrAcceptedWriteResponse`) quando uma resposta 2xx vem ilegível ou com erro embutido.
- **Sucesso parcial em lotes**: `BatchResult[T]` devolve itens, `StatusCodes` e erros por índice sem esconder falhas parciais.
- **Upload e download seguros**: upload multipart com validação `mime.ParseMediaType`, `multipart.FileContentDisposition`, retorno imediato ao cancelar contexto e prazo de inatividade; download em stream com limite de bytes por chamada e prazo de inatividade renovado a cada byte.
- **Webhooks**: verificação em tempo constante do header `Webhook-Signature` (HMAC-SHA256 em base64), limite de corpo e decodificação multi-evento com as 14 constantes de evento do Mautic.
- **Rastreamento no servidor sem credenciais (`Tracker`)**: visitas de página (`POST /mtc/event`), pixel (`GET /mtracking.gif` e formato `d`), identificação por campos *publicly updatable*, consulta de contato (`GET /mtc`), pixel de abertura de e-mail (`GET /email/{idHash}.gif`), resolução de link rastreado sem seguir `302` (`GET /r/{redirectId}`), envio de formulário público (`POST /form/submit?ajax=1`) e conteúdo dinâmico (`GET /dwc/{objectAlias}`), com sessão isolada por visitante (`TrackingSession` em `Secret`), zero retries e orientações de consentimento/LGPD.
- **Servidor falso rigoroso**: pacote `mautictest` em memória (incluindo rotas públicas de rastreamento e `srv.Tracker()`) para testes determinísticos sem rede.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/mautic
```

## Primeiro uso

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/connectors/mautic"
)

func main() {
	client, err := mautic.NewClient(
		mautic.WithBaseURL("https://mautic.suaempresa.com.br"),
		mautic.WithAuth(mautic.BasicAuth("api-user", mautic.NewSecret(os.Getenv("MAUTIC_PASSWORD")))),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	user, resp, err := client.Users.Self(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(user.Username, resp.ServerVersion)
}
```

Você também pode carregar a configuração de variáveis de ambiente com `mautic.NewClientFromEnv()` (`MAUTIC_BASE_URL`, `MAUTIC_USERNAME`/`MAUTIC_PASSWORD`, `MAUTIC_CLIENT_ID`/`MAUTIC_CLIENT_SECRET` ou `MAUTIC_ACCESS_TOKEN`).

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=mautic-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=mautic-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=mautic-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=mautic-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

- [Autenticação Basic e listagem de contatos](examples/basic/main.go)
- [OAuth 2.0 Client Credentials e paginação com `All`](examples/oauth2/main.go)
- [Recebimento e verificação de webhooks](examples/webhook/main.go)
- [Rastreamento no servidor com checagem de consentimento (LGPD)](examples/tracking/main.go)

## Webhooks

```go
payload, err := mautic.ReadAndParseWebhook(
	r.Body,
	r.Header,
	mautic.NewSecret(webhookSecret),
)
if err != nil {
	// ErrInvalidWebhookSignature ou ErrWebhookPayloadTooLarge
}
for _, ev := range payload.Events {
	fmt.Println(ev.Event, ev.Timestamp)
}
```

## Erros e novas tentativas

Toda resposta não `2xx` (e também respostas `200` do Mautic contendo apenas `{"errors":[...]}`) retorna `*mautic.APIError`, compatível com `errors.Is` nas sentinelas (`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrRateLimited`, `ErrServer`), com redação automática de segredos ecoados pelo servidor.

- **Retries apenas em leitura**: operações de leitura repetem em falhas transitórias (`408`, `429`, `502`, `503`, `504` e erros de rede) e em HTTP `401` uma única vez quando o token OAuth 2.0 em cache é invalidado.
- **Escritas protegidas**: `POST`, `PUT`, `PATCH`, `DELETE` e `SMSesService.SendToContact` nunca se repetem automaticamente e nunca seguem redirecionamentos. Quando um `2xx` vem com corpo ilegível ou erro embutido, o SDK devolve `*mautic.AcceptedWriteError` (`ErrAcceptedWriteResponse`) junto com `*mautic.Response`.

Detalhes completos em [Erros](docs/errors.md) e [Transporte HTTP, retries e limites](docs/http.md).

## Testes na sua aplicação

Use o pacote `mautictest` para testar integrações sem rede:

```go
srv := mautictest.NewServer()
defer srv.Close()

client, err := srv.Client()
tracker, err := srv.Tracker()
```

## Rastreamento no servidor

Para registrar visitas, identificar contatos por campos públicos ou enviar formulários sem usar credenciais da API REST, use `mautic.NewTracker` e `mautic.TrackingSession` (respeitando sempre a base legal e a recusa de consentimento do visitante):

```go
tracker, err := mautic.NewTracker(
	mautic.WithTrackerBaseURL("https://mautic.suaempresa.com.br"),
)
session := mautic.ImportTrackingSessionFromHTTP(r.Cookies())
res, _, err := tracker.TrackPageView(ctx, session, mautic.PageViewEvent{
	PageURL:   "https://app.suaempresa.com.br/planos",
	PageTitle: "Planos",
})
```

Detalhes completos sobre cookies, campos *publicly updatable*, LGPD e consentimento em [Rastreamento no servidor](docs/tracking.md).

## Servidor MCP

O submódulo independente `github.com/promovaweb/go-sdk/connectors/mautic/mcp` conecta assistentes de IA às suas instâncias auto-hospedadas do Mautic, construído sobre o [go-sdk-mcp](https://github.com/promovaweb/go-sdk-mcp) sem adicionar dependências ao módulo raiz:

- **Somente leitura por padrão**: consulta de contatos, segmentos com contagem real, desempenho de e-mails, campanhas, formulários, submissões e tags.
- **Privacidade e DNC**: mascaramento de e-mail, telefone, IP e endereço, conteúdo externo em `untrusted_content`, respeito rigoroso a Do Not Contact e grupos isolados desligados por padrão (`email_send`, `dnc_override`, `destructive`).
- **STDIO e Streamable HTTP + OAuth 2.1**: prontos para uso nos exemplos de `mcp/examples/`.

Veja [mcp/README.md](mcp/README.md), [mcp/docs/mcp.md](mcp/docs/mcp.md) e [mcp/docs/tools.md](mcp/docs/tools.md).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Servidor MCP (guia)](mcp/docs/mcp.md)
- [Servidor MCP (ferramentas e prévias)](mcp/docs/tools.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Catálogo de serviços e tipos](docs/services.md)
- [Autenticação (Basic e OAuth 2.0)](docs/authentication.md)
- [Configuração e variáveis de ambiente](docs/configuration.md)
- [Transporte HTTP, retries e limites](docs/http.md)
- [Erros e escrita aceita com resposta ilegível](docs/errors.md)
- [Paginação](docs/pagination.md)
- [Webhooks](docs/webhooks.md)
- [Rastreamento no servidor e LGPD](docs/tracking.md)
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
Leia https://raw.githubusercontent.com/promovaweb/mautic-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/mautic-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/mautic/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
