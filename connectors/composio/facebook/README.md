<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../../assets/logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="../../../assets/logo-light.svg">
    <img src="../../../assets/logo-light.svg" alt="Facebook SDK para Go, pelo Composio" width="260">
  </picture>
</p>

<h1 align="center">Facebook SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/facebook.svg" alt="Facebook" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Facebook, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/go-sdk"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/facebook"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/facebook.svg"></a>
  <a href="../../../LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/go-sdk"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white"></a>
</p>

<p align="center">
  <a href="https://promovaweb.com/discord"><img alt="Discord: obter ajuda e conversar com a Comunidade" src="https://img.shields.io/badge/Discord-Obter%20ajuda%20e%20conversar%20com%20a%20Comunidade-5865F2?style=for-the-badge&logo=discord&logoColor=white"></a>
</p>

> Este connector faz parte do **[Promovaweb Go SDK](https://github.com/promovaweb/go-sdk)**.
> Instale a skill oficial no seu agente de IA com `npx skills add promovaweb/go-sdk`.

## Comece com seu agente

Copie o bloco abaixo, troque o trecho entre colchetes pelo que você quer fazer e envie ao seu agente de código (Claude Code, Codex, Cursor, Antigravity ou Muse):

```text
Quero integrar o Facebook neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: listar as Páginas gerenciadas e publicar ou agendar um post na Página]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/go-sdk/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Facebook ao seu assistente de IA (MCP)**

```text
Quero conectar o Facebook ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/go-sdk/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde obter a chave da API do Composio e o ID da conta conectada do Facebook e em quais variáveis colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar escrita, publicação, Messenger ou exclusões) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](../../../COMECE-COM-AGENTE.md).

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
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Recursos

- **Ferramentas do toolkit Facebook**: métodos tipados com nomes naturais em Go e validação de parâmetros obrigatórios antes do envio.
- **Atalhos seguros para Páginas**: `ListPages` (sem expor Page access token em campos comuns nem em `String()` e com proteção contra loop de cursor), `PublishPost` (texto, foto, várias fotos e agendamento com verificação de janela), `RescheduleScheduledPost`, `ReplyComment`, `SendMessenger` e `PageMetricsSummary`.
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente Facebook em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261228_00"`) em toda chamada, configurável por `WithVersion` ou `COMPOSIO_FACEBOOK_VERSION`.
- **Erros da Meta separados da Composio**: falhas da Meta Graph API retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Subcode`, `Status`, `Type`, `FBTraceID` e `Unwrap()` para `*composio.ToolExecutionError`.
- **Servidor MCP pronto para assistentes de IA**: módulo separado [`mcp/`](mcp/README.md) sobre [`go-sdk/mcp`](https://github.com/promovaweb/go-sdk/tree/main/mcp), somente leitura por padrão, com confirmação humana nas escritas e grupos isolados para publicação, Messenger e exclusão permanente.
- **Dependência única e leve**: depende apenas de [`connectors/composio`](https://github.com/promovaweb/go-sdk/tree/main/connectors/composio) (100% biblioteca padrão do Go).

## Instalação

Requer Go 1.27 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/facebook@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela (`COMPOSIO_API_KEY`) e de uma conta do Facebook conectada lá com acesso às suas **Páginas do Facebook** ([como conectar](docs/connect-account.md)); o pacote atua exclusivamente sobre Páginas, não sobre perfis pessoais.

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta Facebook conectada em `COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	facebook "github.com/promovaweb/go-sdk/connectors/composio/facebook"
)

func main() {
	client, err := facebook.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	pages, err := client.ListPages(context.Background(), facebook.ListPagesInput{
		MaxPages: 3,
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, page := range pages.Pages {
		fmt.Printf("Página %s (%s)\n", page.Name, page.ID)
	}
}
```

## Exemplos

Cinco exemplos executáveis em [`examples/`](examples/README.md), prontos para demonstrar o pacote no dia a dia:

- [`examples/carousel-post`](examples/carousel-post/main.go): publicar carrossel de fotos na Página (`COMPOSIO_CONFIRM_WRITE=yes`).
- [`examples/scheduled-queue`](examples/scheduled-queue/main.go): listar posts agendados e remarcar horário.
- [`examples/comment-monitor`](examples/comment-monitor/main.go): ler comentários de um post e responder.
- [`examples/weekly-metrics`](examples/weekly-metrics/main.go): puxar métricas semanais da Página e dos 5 posts recentes.
- [`examples/publish-reel`](examples/publish-reel/main.go): publicar Reel como rascunho ou agendado (`COMPOSIO_CONFIRM_WRITE=yes`).

## Erros e novas tentativas

Falhas da Meta Graph API retornam `*ProviderError` (compatível com `errors.Is(err, facebook.ErrProviderAPI)` e `composio.ErrProviderError`), expondo `Code`, `Subcode`, `Status`, `Type`, `FBTraceID` e `Unwrap()` para `*composio.ToolExecutionError`. Erros da plataforma Composio permanecem `*composio.ToolExecutionError`.

Ações que publicam, comentam, enviam mensagem no Messenger ou apagam conteúdo **nunca** são repetidas automaticamente. Veja detalhes em [docs/errors.md](docs/errors.md).

## Testes na sua aplicação

O cliente funciona com qualquer `httptest.Server` apontado via `composio.WithBaseURL(srv.URL)`, sem precisar de conta real nem chave da Composio em CI. Veja o guia completo em [docs/testing.md](docs/testing.md).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Servidor MCP](mcp/README.md) e [referência de ferramentas MCP](mcp/docs/tools.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar conta no Composio](docs/connect-account.md)
- [Publicação, agendamento, comentários e Messenger](docs/publishing.md)
- [Lista de ferramentas](docs/tools.md)
- [Tratamento de erros](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites do Facebook](docs/limits.md)
- [Arquitetura do pacote](docs/architecture.md)
- [Exemplos executáveis](examples/README.md)

## Parte do Promovaweb Go SDK

> Este módulo faz parte do [Promovaweb Go SDK](https://github.com/promovaweb/go-sdk), com módulos independentes, testes 100% offline e skill oficial (`npx skills add promovaweb/go-sdk`).

<!-- colaboracao:inicio -->
## Colabore

Não recebemos pull requests neste repositório. Se você encontrou um erro, teve uma ideia ou quer propor uma melhoria, copie a frase abaixo e cole no seu agente de IA para abrir uma issue:

```text
Leia https://raw.githubusercontent.com/promovaweb/go-sdk/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/go-sdk. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](../../../CONTRIBUTING.md), [CHANGELOG.md](../../../CHANGELOG.md) e [LICENSE](../../../LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.

