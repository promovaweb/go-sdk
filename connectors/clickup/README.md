<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="ClickUp SDK para Go" height="96">
</p>

<h1 align="center">ClickUp SDK para Go</h1>

<p align="center">
  <img src="docs/assets/clickup.svg" alt="ClickUp" height="48">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o ClickUp no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/clickup/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/clickup/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/clickup/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/clickup-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/clickup"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/clickup.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/clickup-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/clickup-sdk-go"></a>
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
Quero integrar o ClickUp neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: criar uma tarefa numa lista quando um chamado abrir e receber atualizações por webhook]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/clickup-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o ClickUp ao seu assistente de IA (MCP)**

```text
Quero conectar o ClickUp ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/clickup-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar o token e em qual variável colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar escrita, lote ou exclusões) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Zero dependências externas**: 100% biblioteca padrão do Go no `go.mod`.
- **Cliente único para v2 e v3**:
  - **API v2**: Auth, Workspaces (chamados de `team` na API v2), Spaces, Folders, Lists, Tasks (com `CustomTaskIDOptions` validando `team_id` localmente e `CustomFieldFilter` em JSON), Checklists, Tags, Custom Fields, Comments (com cursor duplo `start` + `start_id`), Attachments v2, Views, Goals & Key Results, Templates, Time Tracking (atual e legado), Users, Guests, Groups e Webhooks.
  - **API v3**: Docs e Pages, Chat (canais, mensagens, reações, replies, seguidores, agendadas), Attachments v3, Tasks v3 (`Move` de `home_list`, `time_estimates_by_user`, `point_estimates`, `group_watchers`, `lists`, `tags`), Personal Priorities, Privacy & Access (ACLs), People Fields, AI Skills & Credit Usage, Audit Logs e OIDC (`userinfo` e `jwks`).
- **Autenticação fiel ao ClickUp**: Personal API Token (`WithPersonalToken`, header `Authorization: pk_...` sem `Bearer`) e OAuth 2.0 (`WithOAuthToken`, header `Authorization: Bearer ...`), sem mistura (`ErrConflictingCredentials`), mais `AuthorizeURL` com `state` obrigatório e `Auth.ExchangeOAuthCode`.
- **Segredos protegidos**: credenciais e campos sensíveis (`access_token`, `client_secret`, `editor_token`, `secret`, `token`) usam `Secret`, com redação automática em erros e logs.
- **Proteção contra duplicidade e danos**: retries automáticos apenas em `GET` e `HEAD` (respeitando `Retry-After` e `X-RateLimit-Reset` em timestamp Unix em segundos). Escritas (`POST`, `PUT`, `PATCH`, `DELETE`) nunca se repetem automaticamente e nunca seguem redirecionamentos.
- **Tipos centrais únicos e sem `json.RawMessage` em objetos conhecidos**: `Task`, `Status`, `Priority`, `User`, `List`, `Folder`, `Space`, `Workspace`, `Tag`, `Checklist`, `CustomField` (com `Value.Text()`, `Number()`, `Bool()`, `Time()`, `Options()`, `Users()`, `Location()`), `Comment`, `Attachment`, `View`, `TimeEntry`, `Goal`, `Guest`, `Member`, `Webhook`, `Doc` e `Page`. Campos desconhecidos ficam preservados em `Extra` em ida e volta.
- **Tipos tolerantes**: `EpochMillis` (aceita texto, número e `null`), `Nullable[T]` (três estados: ausente, `null`, valor — ideal para limpar `start_date`/`due_date`), `StringID` (aceita texto e número), `OrderIndex` e `FlexInt`.
- **Anexos em fluxo até 1 GiB**: upload `multipart/form-data` com prazo de inatividade renovado a cada byte, validação de `Content-Type` com `mime.ParseMediaType`, `multipart.FileContentDisposition` e retorno imediato ao cancelar o `context.Context`.
- **Webhooks seguros**: `VerifyWebhook`, `ParseWebhook` e `ParseWebhookRequest` validam `X-Signature` (HMAC-SHA256 em hexadecimal) em tempo constante, com limite de corpo e preservação de eventos desconhecidos.
- **Servidor falso rigoroso**: pacote `clickuptest` com validação das rotas para testes determinísticos sem rede.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/clickup
```

## Primeiro uso

Defina o token pessoal (ou token OAuth em `CLICKUP_OAUTH_TOKEN`) nas variáveis de ambiente:

```bash
export CLICKUP_PERSONAL_TOKEN="pk_seu_token_aqui"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/connectors/clickup"
)

func main() {
	client, err := clickup.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	task, _, err := client.Tasks.Get(context.Background(), "86abc123", nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(task.Name, task.Status.Status, task.List.Name)
}
```

Você também pode instanciar o cliente diretamente no código:

```go
client, err := clickup.NewClient(
	clickup.WithPersonalToken(clickup.NewSecret(token)),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=clickup-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=clickup-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=clickup-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=clickup-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Limpar data de entrega de uma tarefa (`Nullable`)

```go
_, _, err := client.Tasks.Update(ctx, "86abc123", clickup.TasksUpdateRequest{
	DueDate: clickup.Null[clickup.EpochMillis](),
}, nil)
```

### Buscar tarefa por ID personalizado (`CustomTaskIDOptions`)

```go
task, _, err := client.Tasks.Get(ctx, "PROJ-42", &clickup.TasksGetOptions{
	CustomTaskIDOptions: clickup.CustomTaskIDOptions{
		CustomTaskIDs: true,
		TeamID:        "9001",
	},
})
```

### Iterar páginas de tarefas e comentários (`iter.Seq2`)

```go
for task, err := range client.Tasks.All(ctx, listID, nil) {
	if err != nil {
		return err
	}
	fmt.Println(task.ID, task.Name)
}
```

Mais exemplos executáveis em [examples/basic](examples/basic/main.go), [examples/oauth2](examples/oauth2/main.go) e [examples/webhook](examples/webhook/main.go).

## Webhooks

```go
ev, err := clickup.ParseWebhookRequest(r, clickup.NewSecret(webhookSecret))
if err != nil {
	// ErrInvalidSignature ou ErrResponseTooLarge
	http.Error(w, "unauthorized", http.StatusUnauthorized)
	return
}
if ev.Event == clickup.WebhookEventTaskUpdated {
	fmt.Println(ev.TaskID, len(ev.HistoryItems))
}
```

O ClickUp assina o corpo bruto com HMAC-SHA256 em hexadecimal no header `X-Signature` e não envia timestamp assinado. Veja recomendações de deduplicação em [Webhooks](docs/webhooks.md).

## Erros e novas tentativas

Toda resposta não `2xx` retorna `*clickup.APIError`, normalizando os três envelopes do ClickUp (v2 `err`/`ECODE`, v3 `status`/`message`/`trace_id` e OIDC `error`/`error_description`), compatível com `errors.Is` nas sentinelas (`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrRateLimited`, `ErrServer`), com redação automática de credenciais ecoadas (`>= 6` caracteres).

- **Retries apenas em `GET` e `HEAD`**: repetem em falhas transitórias (`408`, `429`, `502`, `503`, `504` e erros de rede), respeitando `Retry-After` e `X-RateLimit-Reset` (timestamp Unix em segundos).
- **Escritas protegidas**: `POST`, `PUT`, `PATCH` e `DELETE` nunca se repetem automaticamente e nunca seguem redirecionamentos. Se um `2xx` vier com corpo vazio, cortado, inválido ou acima do limite, o SDK devolve `ErrWriteResponseUnreadable` junto com `*clickup.Response`.

Detalhes completos em [Erros](docs/errors.md) e [Transporte HTTP e retries](docs/http.md).

## Testes na sua aplicação

Use o pacote `clickuptest` para testar integrações sem rede contra um servidor falso rigoroso:

```go
srv := clickuptest.NewServer(t)
client := srv.Client(t)
```

## Servidor MCP

O repositório inclui um servidor MCP em submódulo separado (`github.com/promovaweb/go-sdk/connectors/clickup/mcp`), sem adicionar dependências ao SDK principal. Ele sobe em modo somente leitura por padrão, interpreta datas no fuso horário configurado e protege qualquer criação, edição ou exclusão com confirmação humana.

Veja a instalação, os grupos opcionais, os exemplos (STDIO e HTTP com OAuth 2.1) e a referência das ferramentas em [mcp/README.md](mcp/README.md) e [mcp/docs/tools.md](mcp/docs/tools.md).

## Documentação

- [Servidor MCP](mcp/README.md) e [referência de ferramentas MCP](mcp/docs/tools.md)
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
Leia https://raw.githubusercontent.com/promovaweb/clickup-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/clickup-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/clickup/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
