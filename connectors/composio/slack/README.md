<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Slack SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">Slack SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/slack.svg" alt="Slack" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Slack, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/slack/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/slack/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/slack/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/slack-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/slack"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/slack.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/slack-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/slack-composio-sdk-go"></a>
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
Quero integrar o Slack neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: enviar um resumo em Markdown no canal #deploy, responder em thread e buscar decisões recentes]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/slack-composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Slack ao seu assistente de IA (MCP)**

```text
Quero conectar o Slack ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/slack-composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar as credenciais no Composio e em qual variável colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar envio de mensagens, exclusões ou convites) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Ferramentas do toolkit Slack**: métodos tipados com nomes naturais em Go, validação de parâmetros obrigatórios antes do envio e ações de Administração Enterprise marcadas em [docs/tools.md](docs/tools.md).
- **Atalhos seguros para o dia a dia**: `WriteMessage`, `ReplyThread`, `SchedulePost` (limite oficial de 120 dias), `ReadThread` (leitura completa em ordem cronológica sem `float64`), `FindMessages`, `UploadStream` (URL temporária secreta fora de erros e logs) e `DownloadTo` (opt-in explícito `AllowPublicURL` + orientação para revogar com `RevokeFilePublicSharing`).
- **Age como a pessoa, não como bot**: este toolkit usa **User Token** na Composio; menções em massa (`<!channel>`, `<!here>`, `<!everyone>`, `<!subteam^ID>`) exigem `AllowBroadcastMentions: true`.
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente Slack em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261211_01"`) em toda chamada, configurável por `WithVersion` ou `COMPOSIO_SLACK_VERSION`.
- **Erros do Slack separados da Composio**: falhas da API do Slack retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`.
- **Servidor MCP opcional (`mcp/`)**: submódulo separado (`github.com/promovaweb/go-sdk/connectors/composio/slack/mcp`) sobre [go-sdk-mcp](https://github.com/promovaweb/go-sdk/mcp), somente leitura por padrão, com envio, exclusão e convites em grupos isolados sob confirmação humana.
- **Dependência única e leve**: depende apenas de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) (100% biblioteca padrão do Go).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/slack@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela e da sua conta do Slack conectada lá ([como conectar](docs/connect-account.md)). O toolkit usa User Token e age como a pessoa conectada, não como bot.

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta Slack conectada em `COMPOSIO_SLACK_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_SLACK_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=slack-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=slack-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=slack-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=slack-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

Cinco programas curtos em [examples/](examples/README.md) cobrem os fluxos principais (resumo de thread, lembrete agendado, busca de decisões, Slack Lists e envio de arquivo). Exemplos que escrevem exigem `COMPOSIO_CONFIRM_WRITE=yes`.

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_SLACK_CONNECTED_ACCOUNT_ID="ca_sua_conta"
SLACK_SEARCH_QUERY="decisão in:#geral" go run ./examples/search-decisions
```

## Erros e novas tentativas

Falhas vindas da API do Slack retornam `*ProviderError` (`errors.Is(err, slack.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`), separadas de falhas da plataforma Composio (`*composio.ToolExecutionError`). Ações de escrita, envio, agendamento, upload e exclusão **nunca são repetidas automaticamente**; veja todos os detalhes em [docs/errors.md](docs/errors.md).

## Testes na sua aplicação

O cliente base fornece o servidor falso `composiotest.NewServer(t)`, permitindo testar chamadas de ferramentas e atalhos sem chave nem rede; veja [docs/testing.md](docs/testing.md).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar conta no Composio](docs/connect-account.md)
- [Mensagens, threads, busca e arquivos](docs/messages-and-files.md)
- [Lista de ferramentas](docs/tools.md)
- [Tratamento de erros](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites, permissões e Enterprise Grid](docs/limits.md)
- [Arquitetura do pacote](docs/architecture.md)
- [Servidor MCP (módulo separado)](mcp/README.md) e [referência de ferramentas MCP](mcp/docs/tools.md)
- [Exemplos executáveis](examples/README.md)

## Feito com o Go SDK Starter Kit

Este SDK segue o contrato do [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit) e as verificações automáticas do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills).

<!-- colaboracao:inicio -->
## Colabore

Não recebemos pull requests neste repositório. Se você encontrou um erro, teve uma ideia ou quer propor uma melhoria, copie a frase abaixo e cole no seu agente de IA para abrir uma issue:

```text
Leia https://raw.githubusercontent.com/promovaweb/slack-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/slack-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/slack/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
