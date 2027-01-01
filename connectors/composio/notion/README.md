<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Notion SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">Notion SDK para Go, pelo Composio</h1>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/notion-dark.svg">
    <img src="docs/assets/notion.svg" alt="Notion" height="48">
  </picture>
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Notion, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/notion/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/notion/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/notion/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/notion-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/notion"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/notion.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/notion-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/notion-composio-sdk-go"></a>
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
Quero integrar o Notion, pelo Composio, neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: buscar páginas na base de conhecimento, consultar itens de uma base de dados e criar uma página em Markdown]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/notion-composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Notion ao seu assistente de IA (MCP)**

```text
Quero conectar o Notion ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/notion-composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar a chave da Composio e conectar a conta do Notion e em quais variáveis colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar escrita ou arquivamento) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Ferramentas do toolkit Notion**: métodos tipados com nomes naturais em Go e validação de parâmetros obrigatórios antes do envio.
- **Cinco atalhos de alto nível**: `CreateMarkdownPage`, `AppendContent` (divide textos acima de 2.000 caracteres sem perder caracteres), `QueryDatabaseSimple`, `CreateDatabaseItem` e `Search`, sempre preservando o `Raw` original.
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente Notion em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261211_00"`) em toda chamada, configurável por `WithVersion` ou `COMPOSIO_NOTION_VERSION`.
- **Erros do Notion separados da Composio**: falhas da API do Notion retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`.
- **Dependência única e leve**: depende apenas de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) (100% biblioteca padrão do Go).
- **Servidor MCP em módulo separado (`mcp/`)**: expõe busca, leitura de páginas e bases, escrita sob confirmação e arquivamento isolado sem adicionar dependências ao módulo raiz. Veja [mcp/README.md](mcp/README.md) e [Referência das ferramentas MCP](mcp/docs/tools.md).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/notion@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela e da sua conta do Notion conectada lá ([como conectar](docs/connect-account.md)).

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta Notion conectada em `COMPOSIO_NOTION_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_NOTION_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

func main() {
	client, err := notion.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	res, _, err := client.Search(context.Background(), notion.SearchInput{
		Query:      "Roadmap",
		ObjectType: "page",
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, item := range res.Items {
		fmt.Printf("%s (%s)\n", item.Title, item.URL)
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=notion-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=notion-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=notion-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=notion-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

Cinco exemplos executáveis em [`examples/`](examples/README.md):

- [`examples/markdown-note`](examples/markdown-note/main.go): cria página em Markdown e lê de volta em Markdown (requer `COMPOSIO_CONFIRM_WRITE=yes`).
- [`examples/crm-upsert`](examples/crm-upsert/main.go): faz upsert de leads sem duplicar com `UpsertRows` (requer `COMPOSIO_CONFIRM_WRITE=yes`).
- [`examples/natural-language-row`](examples/natural-language-row/main.go): cria linha no banco por frase solta com `InsertRowFromNL` (requer `COMPOSIO_CONFIRM_WRITE=yes`).
- [`examples/task-webhook-sync`](examples/task-webhook-sync/main.go): busca páginas recentes ou lê uma página após evento de webhook (somente leitura).
- [`examples/tech-docs`](examples/tech-docs/main.go): monta página técnica com blocos de código e tabela (requer `COMPOSIO_CONFIRM_WRITE=yes`).

## Erros e novas tentativas

Falhas da API do Notion retornam `*ProviderError`, compatível com `errors.Is(err, notion.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`. Erros da plataforma Composio permanecem como `*composio.ToolExecutionError`.

Nenhuma operação de escrita faz retry automático. Se `CreateMarkdownPage` retornar `ErrPageCreateUncertain` ou `CreateDatabaseItem` retornar `ErrItemCreateUncertain`, confira `LogID`, `Raw` e o workspace antes de tentar novamente. Veja [Tratamento de erros](docs/errors.md).

## Testes na sua aplicação

Use `composiotest.Server` do pacote `composio-sdk-go` para testar qualquer fluxo sem chave real nem chamadas externas:

```go
srv := composiotest.NewServer(t)
client, err := notion.NewClient(srv.Client(), notion.WithConnectedAccountID("ca_test"))
```

Veja exemplos completos em [Testes com servidor falso](docs/testing.md).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar conta no Composio](docs/connect-account.md)
- [Atalhos do Notion](docs/shortcuts.md)
- [Lista de ferramentas](docs/tools.md)
- [Servidor MCP (módulo `mcp/`)](mcp/README.md)
- [Ferramentas do servidor MCP](mcp/docs/tools.md)
- [Tratamento de erros](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites do Notion](docs/limits.md)
- [Arquitetura do pacote](docs/architecture.md)

## Feito com o Go SDK Starter Kit

> Este pacote foi criado com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit)
> e as skills do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills).
> Você pode usar o mesmo template e as mesmas skills para criar o seu próprio SDK
> em Go com biblioteca padrão, especificações e testes de contrato.

<!-- colaboracao:inicio -->
## Colabore

Não recebemos pull requests neste repositório. Se você encontrou um erro, teve uma ideia ou quer propor uma melhoria, copie a frase abaixo e cole no seu agente de IA para abrir uma issue:

```text
Leia https://raw.githubusercontent.com/promovaweb/notion-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/notion-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/notion/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
