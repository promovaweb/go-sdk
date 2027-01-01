<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="n8n SDK para Go" height="96">
</p>

<h1 align="center">n8n SDK para Go</h1>

<p align="center">
  <img src="docs/assets/n8n.svg" alt="n8n" height="48">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o n8n no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/n8n/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/n8n/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/n8n/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/n8n-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/n8n"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/n8n.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/n8n-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/n8n-sdk-go"></a>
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
Quero integrar o n8n neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: listar workflows ativos, consultar execuções com erro hoje e disparar um webhook do n8n quando um pedido for criado]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/n8n-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o n8n ao seu assistente de IA (MCP)**

```text
Quero conectar o n8n ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/n8n-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar a chave de API do n8n e em quais variáveis colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar escrita, disparo de webhooks ou administração) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Zero dependências externas**: 100% biblioteca padrão do Go no `go.mod`.
- **Cobertura completa da API Pública** (`/api/v1`, especificação oficial da tag `n8n@3.7.9`), compatível com n8n 2.x e 3.x:
  - **Automação essencial**: `Workflows` (incluindo `Publish`/`Unpublish` padrão, `Activate`/`Deactivate` para v2, `PublicationStatus` v3+ e `Evaluation` test runs), `Executions`, `Credentials`, `DataTables` (tabelas, colunas e linhas), `Users`, `Projects` e `Folders`, `Tags`, `Variables` e `Audit`.
  - **Operação, pacotes e IA (v3+)**: `SourceControl`, `CommunityPackages`, `Packages` (exportação gzip e importação multipart em fluxo com prazo de inatividade), `Insights` e `Discover`, `Agents` (v3+), `Skills` (v3+) e `AIPreferences`.
  - **Governança Enterprise**: `ExecutionLimits` (v3+), `Promotions` (ambientes, provedores Git/GitLab, previews e revisões), `Policies` (node types e credential types), `Settings` (rate limits, security policy, LDAP, OpenTelemetry, OIDC, SAML e log streaming) e `Roles` (papéis customizados e regras de mapeamento).
- **Disparo de Webhooks fora do `/api/v1`**: `Client.Webhooks` chama `/webhook/{path}` (produção), `/webhook-test/{path}` (teste, com `ErrWebhookNotRegistered` em `404`) e `/webhook-waiting/{executionId}` (nó Wait), suportando JSON, texto, binário, formulário, multipart e streaming (`CallRaw`).
- **Isolamento de credenciais**: `X-N8N-API-KEY` só vai para a API Pública (`/api/v1`) e **nunca** é enviado em chamadas de webhook. Segredos usam `Secret` (`omitzero`), nunca aparecem em logs ou JSON e são redigidos de mensagens de erro junto com dados pessoais ecoados.
- **Pronto para self-hosted**: `WithBaseURL` (ou `N8N_BASE_URL`) obrigatório, preservação de subcaminho (como `https://ops.suaempresa.com.br/n8n`), endereço de webhook separado opcional (`WithWebhookBaseURL` / `N8N_WEBHOOK_URL`) e HTTPS obrigatório por padrão (HTTP liberado em loopback ou com `WithAllowInsecureHTTP()`).
- **Idempotência e proteção contra duplicidade**: `WithIdempotencyKey` validada pelo formato oficial (ASCII visível até 128 caracteres). Apenas leituras repetem por padrão; escritas só repetem com chave de idempotência; webhooks nunca se repetem automaticamente.
- **Servidor falso determinístico**: pacote `n8ntest` para testar integrações sem rede nem credenciais reais.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/n8n
```

## Primeiro uso

Configure a URL da sua instância n8n (por exemplo, rodando em Docker numa VPS StayCloud ou no n8n Cloud) e a chave criada em **Settings → n8n API**:

```bash
export N8N_BASE_URL="https://n8n.suaempresa.com.br"
export N8N_API_KEY="sua-chave-de-api"
# Opcional: quando WEBHOOK_URL fica em outro domínio:
# export N8N_WEBHOOK_URL="https://webhooks.suaempresa.com.br"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	n8n "github.com/promovaweb/go-sdk/connectors/n8n"
)

func main() {
	client, err := n8n.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for wf, err := range client.Workflows.All(context.Background(), n8n.WorkflowListOptions{
		ListOptions: n8n.ListOptions{Limit: 50},
	}) {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(wf.ID, wf.Name, wf.Active)
	}
}
```

Você também pode criar o cliente diretamente sem variáveis de ambiente:

```go
client, err := n8n.NewClient(
	n8n.WithBaseURL("https://ops.suaempresa.com.br/n8n"),
	n8n.WithAPIKey(n8n.NewSecret(apiKey)),
	n8n.WithWebhookBaseURL("https://webhooks.suaempresa.com.br"),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=n8n-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=n8n-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=n8n-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=n8n-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Criar credencial com `Secret` e publicar workflow com idempotência

```go
cred, _, err := client.Credentials.Create(ctx, n8n.CredentialCreate{
	Name: "Webhook Auth",
	Type: "httpHeaderAuth",
	Data: map[string]n8n.Secret{
		"name":  n8n.NewSecret("X-Webhook-Token"),
		"value": n8n.NewSecret(secretToken),
	},
}, n8n.WithIdempotencyKey("create-cred-001"))

wf, _, err := client.Workflows.Publish(ctx, workflowID, &n8n.WorkflowPublishRequest{
	Name: "v1.0",
}, n8n.WithIdempotencyKey("publish-wf-001"))
```

Mais exemplos executáveis em [examples/basic](examples/basic/main.go) e [examples/webhook](examples/webhook/main.go).

## Webhooks

Chamadas de webhook nunca enviam `X-N8N-API-KEY` e usam a autenticação configurada no nó Webhook (`WebhookAuthNone`, `WebhookAuthBasic`, `WebhookAuthHeader` ou `WebhookAuthBearer`):

```go
resp, err := client.Webhooks.Call(ctx, "orders/created", n8n.WebhookRequest{
	Auth: n8n.WebhookAuthHeader("X-Webhook-Token", n8n.NewSecret(hookToken)),
	JSON: map[string]any{"orderId": "ord_42"},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode, resp.Text())
```

Para webhooks em modo teste (`/webhook-test/{path}`), use `CallTest`; se o editor não estiver em *Listen for test event*, o SDK devolve erro compatível com `errors.Is(err, n8n.ErrWebhookNotRegistered)`. Para respostas binárias grandes ou streaming, use `CallRaw`.

## Erros e novas tentativas

Toda resposta não `2xx` retorna `*n8n.APIError`, compatível com `errors.Is` nas sentinelas (`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrRateLimited`, `ErrServer`), com redação automática de credenciais e dados pessoais ecoados pelo servidor.

- **Retries em leitura**: `GET`, `HEAD` e `OPTIONS` repetem falhas transitórias (`408`, `429`, `502`, `503`, `504` e erros de rede), respeitando `Retry-After` e `RateLimit-Reset`.
- **Escritas protegidas**: `POST`, `PUT`, `PATCH` e `DELETE` só repetem quando `WithIdempotencyKey` é informado explicitamente (reutilizando a mesma chave). Se um `2xx` vier com corpo ilegível, o SDK devolve `ErrWriteResponseUnreadable` junto com `*n8n.Response`.
- **Webhooks sem retry**: chamadas em `Client.Webhooks` nunca se repetem automaticamente e nunca seguem redirecionamentos.

Detalhes completos em [Erros](docs/errors.md) e [Transporte HTTP e retries](docs/http.md).

## Testes na sua aplicação

Use o pacote `n8ntest` para testar integrações sem rede nem credenciais reais:

```go
srv := n8ntest.NewServer(t, n8ntest.WithWorkflows(n8n.Workflow{
	ID:   "wf_1",
	Name: "Daily Sync",
}))
client := srv.Client()
```

## Servidor MCP para assistentes de IA

Se você quer consultar workflows ativos, falhas de hoje, contagens de execuções e a estrutura de fluxos do n8n usando um assistente de IA (como Claude, ChatGPT ou Cursor), use o submódulo independente `github.com/promovaweb/go-sdk/connectors/n8n/mcp`:

```bash
go get github.com/promovaweb/go-sdk/connectors/n8n/mcp
```

Ele começa em modo somente leitura, oculta parâmetros sensíveis, segredos de credenciais e valores de variáveis, exige confirmação com prévia completa em alterações e isola dados brutos de execução, disparo de webhooks e administração. Veja [mcp/README.md](mcp/README.md), [mcp/docs/mcp.md](mcp/docs/mcp.md), a referência das ferramentas em [mcp/docs/tools.md](mcp/docs/tools.md) e os exemplos em [mcp/examples/stdio](mcp/examples/stdio/main.go) e [mcp/examples/http](mcp/examples/http/main.go).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Servidor MCP (assistentes de IA)](mcp/docs/mcp.md)
- [Referência das ferramentas MCP](mcp/docs/tools.md)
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
Leia https://raw.githubusercontent.com/promovaweb/n8n-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/n8n-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/n8n/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md) e [LICENSE](LICENSE).

Este SDK é distribuído sob a licença MIT; quem opera uma instância do servidor n8n continua sujeito à [Sustainable Use License (SUL)](https://github.com/n8n-io/n8n/blob/n8n@3.7.9/LICENSE.md) ou à licença Enterprise contratada junto à n8n GmbH.

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
