<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Todoist SDK para Go" height="96">
</p>

<h1 align="center">Todoist SDK para Go</h1>

<p align="center">
  <img src="docs/assets/todoist.svg" alt="Todoist" height="48">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Todoist no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/todoist/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/todoist/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/todoist/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/todoist-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/todoist"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/todoist.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/todoist-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/todoist-sdk-go"></a>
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
Quero integrar o Todoist neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: criar uma tarefa quando entrar um pedido]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/todoist-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Todoist ao seu assistente de IA (MCP)**

```text
Quero conectar o Todoist ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/todoist-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar o token e em qual variável colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar qualquer escrita ou exclusão) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Zero dependências externas**: 100% biblioteca padrão do Go no `go.mod`.
- **Cobertura completa da Todoist API v1**:
  - **API REST** do OpenAPI 3.1.0 oficial em serviços tipados: `Tasks`, `Projects`, `Sections`, `Labels`, `Comments`, `Folders`, `Reminders`, `LocationReminders`, `Uploads`, `User`, `Authorization`, `Activity`, `Backups`, `Filters`, `IDs`, `Emails`, `Workspaces`, `Templates` e `Billing`.
  - **Endpoint `POST /api/v1/sync` completo**: sincronização completa e incremental (`sync_token`, `resource_types`), lotes de até 100 comandos conferidos antes da chamada, `uuid` estável reutilizado em retries de rede, resolução de `temp_id` via `ResolveTempID` e erro tipado `*SyncError` (`ErrSyncPartialFailure`) para que sucesso parcial nunca vire sucesso geral.
  - **OAuth 2.0 completo**: `AuthorizeURL` com `state`, PKCE `S256` (`GeneratePKCE`), separador de escopo por tipo de app (`OAuthAppConsole` com vírgula ou `OAuthAppDynamic` com espaço), `ExchangeCode`, `RefreshTokenSource` com renovação rotativa única por vez, callback `OnTokenRefresh` e descarte automático após HTTP 401.
  - **Webhooks seguros**: `VerifyWebhook`, `ParseWebhook` e `ReadAndParseWebhook` validam `X-Todoist-Hmac-SHA256` em Base64 com tempo constante, limite de tamanho do corpo, deduplicação por `X-Todoist-Delivery-ID` e constantes para os eventos oficiais.
- **Preservação de campos desconhecidos (`Extra`)**: todo recurso lido da API guarda campos novos ou desconhecidos em `Extra` e os devolve intactos ao serializar de volta para JSON.
- **Tipos seguros e fiéis ao Todoist**:
  - **Prioridade invertida explícita**: `Priority1` (`4`) a `Priority4` (`1`), evitando erros de inversão entre UI e API.
  - **Datas de vencimento sem conversão silenciosa**: preserva os três formatos (`YYYY-MM-DD`, flutuante e fuso fixo) e oferece `Optional[T]` de três estados (`Some`, `Null` e omitido) para limpar campos em atualizações.
  - **Segredos sempre em `Secret`**: tokens, senhas e segredos OAuth nunca vazam em logs, JSON ou respostas de erro ecoadas pelo servidor (`[REDACTED]`). Valores monetários não usam `float64`.
- **Upload e download em fluxo**: validação de MIME e nome de arquivo contra injeção de cabeçalho, cancelamento imediato com leitor bloqueado, prazo de inatividade renovado a cada byte (`WithIdleTimeout`) e limite por chamada no download.
- **Servidor falso rigoroso**: pacote `todoisttest` para testes determinísticos sem rede.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/todoist
```

## Primeiro uso

Exporte o seu Personal API Token (ou um access token OAuth 2.0):

```bash
export TODOIST_API_TOKEN="seu-token-do-todoist"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/connectors/todoist"
)

func main() {
	client, err := todoist.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	prio := todoist.Priority1 // Urgente (valor 4 na API)
	task, _, err := client.Tasks.Create(context.Background(), todoist.TaskCreate{
		Content:   "Revisar planejamento semanal",
		Priority:  &prio,
		DueString: "amanhã às 9h",
		DueLang:   "pt",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(task.ID, task.Content)
}
```

Você também pode instanciar diretamente sem variáveis de ambiente:

```go
client, err := todoist.NewClient(
	todoist.WithToken(todoist.NewSecret(token)),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=todoist-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=todoist-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=todoist-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=todoist-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Lote transacional de comandos no Sync (`POST /api/v1/sync`)

```go
projCmd, _ := todoist.SyncProjectAdd(map[string]any{"name": "Lançamento"})
itemCmd, _ := todoist.SyncItemAdd(map[string]any{
	"content":    "Publicar versão 0.1.0",
	"project_id": projCmd.TempID,
})

res, _, err := client.Sync.Do(ctx, todoist.SyncRequest{
	Commands: []todoist.SyncCommand{projCmd, itemCmd},
})
if err != nil {
	// Se houver falha parcial em sync_status, errors.Is(err, todoist.ErrSyncPartialFailure) é true
	// e res ainda contém os comandos bem-sucedidos e TempIDMapping.
}
realProjectID, _ := res.ResolveTempID(projCmd.TempID)
```

Mais exemplos executáveis em [examples/basic](examples/basic/main.go), [examples/oauth2](examples/oauth2/main.go) e [examples/webhook](examples/webhook/main.go).

## Webhooks

O Todoist exige que o receptor responda estritamente **HTTP `200 OK`** (outros códigos como `201` ou `204` podem ser tratados como falha de entrega). Use `X-Todoist-Delivery-ID` (`ev.DeliveryID`) para deduplicar reentregas:

```go
ev, err := todoist.ReadAndParseWebhook(
	r.Body,
	r.Header,
	todoist.NewSecret(clientSecret),
)
if err != nil {
	// ErrInvalidSignature ou ErrWebhookPayloadTooLarge
}
if ev.EventName == todoist.WebhookEventItemCompleted {
	var task todoist.Task
	_ = ev.DecodeEventData(&task)
	fmt.Println(ev.DeliveryID, task.ID, task.Content)
}
w.WriteHeader(http.StatusOK)
```

## Erros e novas tentativas

Toda resposta não `2xx` retorna `*todoist.APIError`, compatível com `errors.Is` nas sentinelas (`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrUnprocessableEntity`, `ErrRateLimited`, `ErrServer`), com redação automática de credenciais ecoadas pelo servidor (`>= 6` bytes).

- **Retries apenas em leituras e Sync com UUID**: operações `GET` repetem em falhas transitórias (`408`, `429`, `502`, `503`, `504` e erros de rede), respeitando `Retry-After`, `RateLimit-Reset` e `error_extra.retry_after`. Lotes do `/api/v1/sync` repetem com o mesmo `uuid` por comando.
- **Escritas REST protegidas**: `POST` (inclusive atualizações), `PUT`, `PATCH` e `DELETE` nunca se repetem automaticamente e nunca seguem redirecionamentos. Se um `2xx` vier com corpo ilegível, o SDK devolve `ErrWriteResponseUnreadable` junto com `*todoist.Response`.

Detalhes completos em [Erros](docs/errors.md) e [Transporte HTTP e retries](docs/http.md).

## Testes na sua aplicação

Use o pacote `todoisttest` para testar integrações sem rede e sem credenciais reais:

```go
srv := todoisttest.NewServer(t,
	todoisttest.WithTasks(todoist.Task{ID: "6task0001", Content: "Demo"}),
)
client := srv.Client()
```

## Servidor MCP

O repositório inclui um servidor MCP em submódulo separado (`github.com/promovaweb/go-sdk/connectors/todoist/mcp`), sem adicionar dependências ao SDK principal. Ele sobe em modo somente leitura por padrão, usa o fuso horário configurado na conta do Todoist, converte prioridades entre `P1`..`P4` e protege toda escrita ou exclusão com confirmação humana.

Veja a instalação, os grupos opcionais, os exemplos (STDIO e HTTP com OAuth 2.1) e a referência das ferramentas em [mcp/README.md](mcp/README.md) e [mcp/docs/tools.md](mcp/docs/tools.md).

## Documentação

- [Servidor MCP](mcp/README.md) e [referência de ferramentas MCP](mcp/docs/tools.md)
- [Referência de métodos](docs/methods.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Autenticação e OAuth 2.0](docs/authentication.md)
- [Configuração](docs/configuration.md)
- [Transporte HTTP e retries](docs/http.md)
- [Erros](docs/errors.md)
- [Paginação](docs/pagination.md)
- [Sync API v1](docs/sync.md)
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
Leia https://raw.githubusercontent.com/promovaweb/todoist-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/todoist-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/todoist/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
