<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Supabase SDK para Go" height="96">
</p>

<h1 align="center">Supabase SDK para Go</h1>

<p align="center">
  <img src="docs/assets/supabase.svg" alt="Supabase" height="48">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Supabase no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/supabase/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/supabase/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/supabase/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/supabase-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/supabase"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/supabase.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/supabase-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/supabase-sdk-go"></a>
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
Quero integrar o Supabase neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: listar projetos no ManagementClient e enfileirar jobs com QueuesClient]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/supabase-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Supabase ao seu assistente de IA (MCP)**

```text
Quero conectar o Supabase ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/supabase-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar o token pessoal ou chave do projeto e em qual variável colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar SQL, operações de fila ou administração) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Zero dependências externas**: 100% biblioteca padrão do Go no `go.mod`.
- **Três clientes isolados por superfície e credencial**:
  - **`ManagementClient`** (OpenAPI 3.0.0 oficial em `https://api.supabase.com/v1`): Profile, Organizations, Projects, Database (SQL, somente leitura, migrações, backups/PITR, tipos TypeScript, Postgres/pooler, JIT, réplicas, SSL, snippets), Secrets, API Keys, pgsodium, Edge Functions (deploy multipart e ESZIP), Branches, Auth Config, Analytics & Logs, Domains, OAuth, PostgREST, Storage Config, Realtime Config, Billing e Advisors. Disponível apenas no Supabase Cloud.
  - **`QueuesClient`** (6 funções RPC do schema `pgmq_public` via PostgREST): `send`, `send_batch`, `read`, `pop`, `archive` e `delete`, com mensagens tipadas por genéricos (`QueueMessage[T]`), controle de tempo de invisibilidade (`vt`) e `read_ct`. Funciona em Supabase Cloud e em instâncias self-hosted.
  - **`FunctionsClient`** (`/functions/v1/{slug}`): invocação de Edge Functions com resposta em JSON, texto, binário e fluxo (`InvokeStream`) com prazo de inatividade e limite de bytes por chamada. Funciona em Supabase Cloud e self-hosted.
- **Isolamento estrito de credenciais**: `ManagementClient` aceita apenas token pessoal (`sbp_...`) ou OAuth 2.0; `QueuesClient` e `FunctionsClient` enviam a chave do projeto (`sb_secret_...` ou `sb_publishable_...`) somente no cabeçalho `apikey` e o JWT opcional de pessoa usuária em `Authorization: Bearer`. Um cliente nunca aceita nem envia a credencial do outro.
- **Proteção contra danos e vazamentos**: operações perigosas (`DeleteProject`, `DeleteAll`, `UpdatePgsodiumRootKey`, `RestoreBackup`, `RestorePITR`, `Query`, `PauseProject`) e operações de fila (`Send`, `SendBatch`, `Read`, `Pop`, `Archive`, `Delete`) nunca se repetem automaticamente e nunca seguem redirecionamentos. Segredos usam `Secret` com `omitzero` e o SQL enviado nunca aparece em erros ou logs.
- **Limites de taxa nativos**: leitura de `x-ratelimit-limit`, `x-ratelimit-remaining`, `x-ratelimit-reset` e `Retry-After`.
- **Servidor falso rigoroso**: pacote `supabasetest` para testes determinísticos das três superfícies sem rede.

> **Tabelas, Auth, Storage e Realtime:** para consultas PostgREST em tabelas,
> login/Auth e Storage de arquivos, use o SDK oficial
> [supabase/supabase-go](https://github.com/supabase/supabase-go) (atualmente em
> **alpha público**). Para `pgmq` direto via SQL PostgreSQL, use `pgx/v5` ou
> [craigpastro/pgmq-go](https://github.com/craigpastro/pgmq-go).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/supabase
```

## Primeiro uso

Defina o Personal Access Token da sua conta Supabase para usar a Management API:

```bash
export SUPABASE_ACCESS_TOKEN="sbp_seu_token_pessoal"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/connectors/supabase"
)

func main() {
	mgmt, err := supabase.NewManagementClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	projects, _, err := mgmt.Projects.ListProjects(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, p := range projects {
		fmt.Println(p.ID, p.Name, p.Status)
	}
}
```

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=supabase-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=supabase-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=supabase-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=supabase-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Filas (`pgmq_public`) com mensagens tipadas

```go
queues, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://abcdefghijklmnopqrst.supabase.co"),
	supabase.WithAPIKey(supabase.NewSecret(projectAPIKey)),
)

type Job struct {
	OrderID string `json:"order_id"`
}

id, _, err := supabase.SendQueueMessage(ctx, queues, "orders", Job{OrderID: "ord_1"}, 0)
msgs, _, err := supabase.ReadQueueMessages[Job](ctx, queues, "orders", 30, 5)
```

### Invocação de Edge Functions (JSON e fluxo)

```go
fns, err := supabase.NewFunctionsClient(
	supabase.WithProjectURL("https://abcdefghijklmnopqrst.supabase.co"),
	supabase.WithAPIKey(supabase.NewSecret(projectAPIKey)),
)

rc, _, err := fns.InvokeStream(ctx, "generate-report", &supabase.InvokeOptions{
	Body:     map[string]string{"month": "2027-01"},
	Download: &supabase.DownloadOptions{MaxBytes: 4 << 20},
})
defer rc.Close()
```

Mais exemplos executáveis em [examples/basic](examples/basic/main.go) e [examples/oauth2](examples/oauth2/main.go).

## Erros e novas tentativas

Toda resposta fora da faixa `2xx` retorna `*supabase.APIError`, compatível com `errors.Is` nas sentinelas (`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrRateLimited`, `ErrServer`), com redação automática de credenciais e SQL ecoados pelo servidor.

- **Retries apenas em leitura**: requisições idempotentes (`GET`, `HEAD`, `OPTIONS`) repetem em falhas transitórias (`408`, `429`, `502`, `503`, `504` e erros de rede), respeitando `Retry-After` e `x-ratelimit-reset`.
- **Escritas e filas protegidas**: `POST`, `PUT`, `PATCH`, `DELETE`, `QueuesClient` e `FunctionsClient` nunca se repetem automaticamente e nunca seguem redirecionamentos. Se um `2xx` vier com corpo ilegível, o SDK devolve `ErrWriteResponseUnreadable` junto com `*supabase.Response`.

Detalhes completos em [Erros](docs/errors.md) e [Transporte HTTP e retries](docs/http.md).

## Testes na sua aplicação

Use o pacote `supabasetest` para testar Management API, filas e Edge Functions sem rede:

```go
srv := supabasetest.NewServer()
defer srv.Close()

mgmt, err := srv.ManagementClient()
queues, err := srv.QueuesClient()
fns, err := srv.FunctionsClient()
```

## Servidor MCP

O módulo separado `github.com/promovaweb/go-sdk/connectors/supabase/mcp` expõe o Supabase
a assistentes de IA sobre o [go-sdk-mcp](https://github.com/promovaweb/go-sdk-mcp),
mantendo o pacote principal sem dependências externas. O perfil padrão liga
apenas consultas de leitura sem expor chaves ou segredos; SQL livre, operações
mutáveis de fila e ações administrativas ficam em grupos isolados e exigem
ativação explícita e confirmação humana.

Veja o módulo em [mcp/README.md](mcp/README.md) e o catálogo em
[mcp/docs/tools.md](mcp/docs/tools.md).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Ferramentas MCP](mcp/docs/tools.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Banco de dados (SQL, migrações, backups e configuração)](docs/database.md)
- [Filas (pgmq_public)](docs/queues.md)
- [Edge Functions](docs/functions.md)
- [Autenticação](docs/authentication.md)
- [Configuração](docs/configuration.md)
- [Transporte HTTP e retries](docs/http.md)
- [Erros](docs/errors.md)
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
Leia https://raw.githubusercontent.com/promovaweb/supabase-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/supabase-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/supabase/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
