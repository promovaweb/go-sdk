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
    <img src="../../../assets/logo-light.svg" alt="Ícone do Discord SDK para Go, pelo Composio" width="260">
  </picture>
</p>

<h1 align="center">Discord SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/discord.svg" alt="Discord" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Discord, pelo Composio, no seu sistema desenvolvido em Go. Oferece clientes tipados para bot e usuário OAuth2, com atalhos seguros para mensagens, embeds, tópicos, DMs, histórico, webhooks e moderação.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/go-sdk"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/discord"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/discord.svg"></a>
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
Quero integrar o Discord neste projeto com o SDK da Promovaweb para Go pelo Composio.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: enviar um alerta em um canal do Discord sem disparar menções quando ocorrer um evento no meu sistema]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/go-sdk/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Discord ao seu assistente de IA (MCP)**

```text
Quero conectar o Discord ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go pelo Composio.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/go-sdk/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar a chave do Composio e o ID da conta conectada do bot, suba com o perfil padrão somente leitura (pergunte antes de ligar escrita ou exclusão permanente) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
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

- **Dois clientes no mesmo pacote, sem colisão**: `*BotClient` (`discordbot`) e `*UserClient` (`discord`, com gatilho `TriggerNewMessage`), cada um com conta conectada, versão e variáveis de ambiente próprias (`COMPOSIO_DISCORDBOT_*` e `COMPOSIO_DISCORD_*`).
- **Atalhos seguros para o dia a dia**: `SendMessage`, `ReplyMessage`, `OpenThread`, `SendDirectMessage`, `ReadChannelHistory` (ordem cronológica por snowflake `uint64`), `ConnectedGuild`, `ListChannels`, `user.ListGuilds` e `SendWebhook`.
- **Padrão seguro de menções**: envia `allowed_mentions: {"parse":[]}` por padrão — ninguém é notificado (nem `<@id>`). `@everyone`, `@here` e cargos `<@&id>` exigem opt-in explícito, e pessoas escolhidas podem ser liberadas via `UserIDs`.
- **Limites oficiais e segredos protegidos**: valida limites de texto e embed em code points Unicode (incluindo emojis compostos ZWJ), restringe `WebhookURL` aos hosts oficiais do Discord (`https`), protege tokens/URLs em `Secret` e omite `Raw` em `String()`/`GoString()`.
- **Confirmação explícita em ações destrutivas**: `BanMember`, `BulkBanMembers`, `KickMember`, `PurgeMessages` (validando a janela de 14 dias), `RemoveChannel` e `RemoveGuild` exigem `Confirm: true` e nunca são repetidas automaticamente.
- **Dependência única e leve**: depende apenas de [`connectors/composio`](https://github.com/promovaweb/go-sdk/tree/main/connectors/composio) (100% biblioteca padrão do Go).

## Instalação

Requer Go 1.27 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/discord@latest
```

## Primeiro uso

O pacote executa as chamadas pela [Composio](https://composio.dev) e exige uma conta no Composio, a chave de API (`COMPOSIO_API_KEY`) e a(s) conta(s) do Discord conectada(s) na plataforma; veja o passo a passo em [docs/connect-account.md](docs/connect-account.md).

Defina sua chave da Composio e a conta conectada do bot (e, se usar o cliente OAuth2 de usuário, a conta `COMPOSIO_DISCORD_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_DISCORDBOT_CONNECTED_ACCOUNT_ID="ca_seu_bot"
```

```go
bot, err := discord.NewBotClientFromEnv()
if err != nil {
	log.Fatal(err)
}

msg, err := bot.SendMessage(ctx, discord.SendMessageRequest{
	ChannelID: "111111111111111111",
	Content:   "Olá comunidade!",
})
```

## Exemplos

Cinco programas curtos em [examples/](examples/README.md) cobrem os fluxos principais (anúncio com embed e tópico, histórico cronológico, servidores e canais, alerta por webhook e mensagem direta). Exemplos que escrevem exigem `COMPOSIO_CONFIRM_WRITE=yes`.

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_DISCORDBOT_CONNECTED_ACCOUNT_ID="ca_seu_bot"
DISCORD_CHANNEL_ID="111111111111111111" go run ./examples/channel-history
```

## Erros e novas tentativas

Falhas vindas da API do Discord retornam `*ProviderError` (`errors.Is(err, discord.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`), separadas de falhas da plataforma Composio (`*composio.ToolExecutionError`). Operações de escrita, envio, webhook e moderação **nunca são repetidas automaticamente**; veja [docs/errors.md](docs/errors.md).

## Testes na sua aplicação

Passe um `*composio.Client` apontando para `httptest.NewServer` ou `composiotest.NewServer(t)` para testar offline sem chave nem rede; veja [docs/testing.md](docs/testing.md).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar contas no Composio](docs/connect-account.md)
- [Mensagens, tópicos, histórico, webhooks e moderação](docs/messages-and-webhooks.md)
- [Limites e contagem de caracteres](docs/limits.md)
- [Erros e novas tentativas](docs/errors.md)
- [Testes na sua aplicação](docs/testing.md)
- [Arquitetura](docs/architecture.md)
- [Catálogo completo de ferramentas](docs/tools.md)
- [Servidor MCP do Discord Bot](mcp/README.md)
- [Ferramentas MCP](mcp/docs/tools.md)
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

---

## Guia de Integração e Boas Práticas

O módulo `connectors/composio/discord` (`github.com/promovaweb/go-sdk/connectors/composio/discord`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `ToolResult`, `BotOption`, `BotClient`, `UserOption`, `UserClient`, `ProviderError`, `MentionPolicy`, `Embed`, `EmbedFooter`, `EmbedMedia`, `EmbedAuthor`, `EmbedField`, `SendMessageRequest`, `ReplyMessageRequest`, `MessageResult`, `ThreadInitialMessage`, `CreateThreadRequest`, `ThreadResult`.
- **Opções `With*`:** `WithBotVersion`, `WithBotConnectedAccountID`, `WithBotUserID`, `WithUserVersion`, `WithUserConnectedAccountID`, `WithUserUserID`.
- **Construtores e funções:** `NewBotClient`, `NewUserClient`, `NewBotClientFromEnv`, `NewUserClientFromEnv`, `NewSecret`.
- **Métodos principais:** `String`, `GoString`, `Decode`, `Version`, `Unwrap`, `Is`, `Error`, `SendMessage`, `ReplyMessage`, `OpenThread`, `SendDirectMessage`, `ReadChannelHistory`, `ListGuilds`, `ConnectedGuild`, `ListChannels`, `Expose`.
- **Erros sentinela:** `ErrProviderAPI`, `ErrUnrecognizedResponse`, `ErrMentionNotAllowed`, `ErrConfirmationRequired`, `ErrMessageResultUncertain`, `ErrActionResultUncertain`, `ErrRepeatedCursor`, `ErrBulkBanPartial`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/connectors/composio/discord`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd connectors/composio/discord && GOWORK=off go vet ./...
cd connectors/composio/discord && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

