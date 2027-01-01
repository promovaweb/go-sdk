<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Orkesio SDK para Go" height="96">
</p>

<h1 align="center">Orkesio SDK para Go</h1>

<p align="center">
  <img src="docs/assets/orkesio.svg" alt="Orkesio" height="48">
</p>

<p align="center">
  SDK da Promovaweb para você integrar a Orkesio no seu sistema desenvolvido em Go. Escrito apenas com a biblioteca padrão do Go (zero dependências externas).
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/orkesio/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/orkesio/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/orkesio/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/orkesio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/orkesio"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/orkesio.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/orkesio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/orkesio-sdk-go"></a>
</p>

<p align="center">
  <a href="https://promovaweb.com/discord"><img alt="Discord: obter ajuda e conversar com a Comunidade" src="https://img.shields.io/badge/Discord-Obter%20ajuda%20e%20conversar%20com%20a%20Comunidade-5865F2?style=for-the-badge&logo=discord&logoColor=white"></a>
</p>

> A API anterior (`*.uazapi.com`) não faz parte deste SDK.

> Este SDK foi criado com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit)
> e as skills do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills),
> e você pode criar o seu próprio SDK em Go seguindo o mesmo modelo.

## Comece com seu agente

Copie o bloco abaixo, troque o trecho entre colchetes pelo que você quer fazer e envie ao seu agente de código (Claude Code, Codex, Cursor, Antigravity ou Muse):

```text
Quero integrar a Orkesio neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: enviar notificações no WhatsApp quando um pedido for aprovado e receber mensagens dos clientes por webhook validando a assinatura]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/orkesio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar a Orkesio ao seu assistente de IA (MCP)**

```text
Quero conectar a Orkesio ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/orkesio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde pegar o Server URL, o token e o inboxid e em quais variáveis colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar envio de mensagens ou alteração de webhooks) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Biblioteca padrão pura**: zero dependências externas no `go.mod`.
- **Cobertura completa da API HTTP**: serviços `Server`, `Inboxes`, `Inbox`, `Accesses`, `Account`, `Proxy`, `Profile`, `Chatwoot`, `Messages`, `Queue`, `Events`, `Webhooks`, `Chats`, `Blocks`, `Contacts`, `Numbers`, `Leads`, `Labels`, `Groups`, `StatusPosts`, `Calls`, `Replies`, `Campaigns`, `Newsletters` e `Business`. As rotas em `preview` estão marcadas como instáveis nos comentários Go e na documentação; apenas o WebSocket `GET /calls/agent` fica fora do núcleo.
- **Autenticação fiel ao contrato da Orkesio**: headers `token` + `inboxid` nas rotas da inbox, `token` nas rotas de acesso/grupo, `admintoken` exclusivo nas rotas administrativas (nunca misturado ao token da inbox) e rotas públicas sem credenciais. Credenciais protegidas no tipo `Secret`; `Authorization: Bearer` e token na URL nunca são usados.
- **Proteção contra envios duplicados**: métodos de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) nunca se repetem sozinhos após falha e nunca seguem redirecionamentos. `status: "queued"` em `POST /messages` significa enfileirado, não enviado nem entregue.
- **Validação local de `one_change_per_request`**: `PATCH /groups`, `PATCH /newsletters` e `PATCH /business-profiles/me` recusam localmente chamadas com zero ou mais de um campo (`ErrOneChangePerRequest`).
- **Dinheiro sem `float64`**: `Millies` (milésimos em string de dígitos, ex.: `"19990"` para R$ 19,99 no catálogo) separado de `DecimalAmount` (número JSON validado para cobranças).
- **Standard Webhooks**: verificação HMAC-SHA256 em tempo constante (`Webhook-Id`, `Webhook-Timestamp`, `Webhook-Signature` com múltiplas assinaturas `v1,<base64>`, chave decodificada de base64 após `whsec_`, janela de 5 minutos) e 26 tipos de evento tipados preservando `Data` bruto para eventos desconhecidos.
- **Eventos em tempo real (SSE)**: `Events.Stream` consome `GET /events` com headers, ignora comentários `:`, deduplica por `id`, reconecta automaticamente e marca `Reconnected: true` quando pode ter ocorrido lacuna (a Orkesio não reenvia eventos perdidos).
- **Download seguro de mídia**: `DownloadMediaTo` (streaming para `io.Writer`, recomendado para arquivos grandes de até 500 MB) e `DownloadMediaURL` (em memória) baixam a URL temporária retornada por `POST /messages/media` sem enviar credenciais, com redirecionamentos restritos a HTTPS e limite de tamanho.
- **Servidor falso rigoroso**: pacote `orkesiotest` em memória para testes determinísticos sem rede.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/orkesio
```

## Primeiro uso

Defina o Server URL da sua conta na Orkesio e as credenciais da inbox:

```bash
export ORKESIO_BASE_URL="https://sua-conta.orkesio.dev"
export ORKESIO_TOKEN="seu-token-da-inbox"
export ORKESIO_INBOX_ID="inb_exemplo_001"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
)

func main() {
	client, err := orkesio.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	msg, _, err := client.Messages.Send(context.Background(), orkesio.SendMessageParams{
		To:   "5511999990001",
		Type: "text",
		Text: "Olá! Mensagem enviada pelo orkesio-sdk-go.",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// "queued" indica que a mensagem entrou na fila da inbox, não que já foi entregue.
	fmt.Println(msg.ID, msg.Status)
}
```

Você também pode criar o cliente diretamente sem variáveis de ambiente:

```go
client, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithToken(orkesio.NewSecret(token)),
	orkesio.WithInboxID(inboxID),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=orkesio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=orkesio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=orkesio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=orkesio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Escutar eventos ao vivo (SSE `GET /events`)

```go
for item, err := range client.Events.Stream(ctx, orkesio.StreamOptions{
	Events:    []orkesio.EventType{orkesio.EventMessageReceived, orkesio.EventMessageStatus},
	Exclude:   []string{"sent_by_api"},
	Reconnect: true,
}) {
	if err != nil {
		return err
	}
	if item.Reconnected {
		// A Orkesio não reenvia eventos perdidos: consulte GET /messages?after=...
	}
	fmt.Println(item.Event.ID, item.Event.Type)
}
```

### Baixar mídia recebida sem vazar credenciais

```go
media, _, err := client.Messages.DownloadMedia(ctx, orkesio.DownloadMediaParams{
	MessageID: messageID,
})
if err != nil {
	return err
}
// Para arquivos pequenos em memória:
bytes, contentType, err := client.DownloadMediaURL(ctx, media.URL, 10<<20)

// Para arquivos grandes (até 500 MB), use DownloadMediaTo com um io.Writer
// (por exemplo, um *os.File), sem carregar tudo na memória:
// n, contentType, err := client.DownloadMediaTo(ctx, media.URL, dstFile, 500<<20)
```

## Webhooks

Verificação no padrão Standard Webhooks (`Webhook-Id`, `Webhook-Timestamp` e `Webhook-Signature`):

```go
ev, err := orkesio.ParseWebhook(rawBody, req.Header, orkesio.NewSecret(webhookSecret))
if err != nil {
	// Retorne HTTP 401 e não processe o evento.
	return err
}
if ev.Type == orkesio.EventMessageReceived {
	var data orkesio.MessageEventData
	if err := ev.DecodeData(&data); err == nil {
		fmt.Println(data.Message.ChatID, data.Message.Text)
	}
}
```

## Erros e novas tentativas

Respostas não-2xx retornam `*orkesio.APIError` compatível com `errors.Is` nas sentinelas (`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrRateLimited`, `ErrDisconnected`, `ErrServer`), com redação automática de credenciais ecoadas pelo servidor.

- **Retries apenas em leitura**: somente `GET`, `HEAD` e `OPTIONS` repetem em falhas transitórias (`408`, `429`, `502`, `503`, `504` e erros de rede), respeitando `Retry-After` e `RateLimit-Reset`.
- **Escritas protegidas**: `POST`, `PUT`, `PATCH` e `DELETE` nunca se repetem sozinhos e nunca seguem redirecionamentos. Se um `2xx` vier com corpo ilegível, o SDK devolve `*orkesio.WriteResponseError` (`ErrWriteResponseUnreadable`) junto com `*Response`.

Detalhes completos em [Erros](docs/errors.md) e [Transporte HTTP, retries e limites](docs/http.md).

## Testes na sua aplicação

Use o pacote `orkesiotest` para testar sem rede:

```go
srv := orkesiotest.NewServer(t)
client, err := srv.Client()
```

## Servidor MCP (assistentes de IA)

Este repositório também traz um módulo Go separado para conectar a Orkesio a assistentes de IA como Claude, ChatGPT, Cursor e n8n pelo protocolo MCP (Model Context Protocol):

```bash
go get github.com/promovaweb/go-sdk/connectors/orkesio/mcp
```

Na prática, o assistente passa a responder perguntas do dia a dia do atendimento diretamente sobre as suas contas de WhatsApp:

- ver quem está esperando resposta há mais de uma hora;
- resumir conversas recentes e conferir se a caixa de entrada está conectada;
- buscar contatos, verificar se um número tem WhatsApp e consultar etiquetas e respostas rápidas;
- enviar mensagens e executar ações em grupos, campanhas ou integrações apenas quando você ligar a escrita e confirmar a prévia na tela.

O servidor começa em modo somente leitura, separa as contas por usuário e exige confirmação explícita com prévia antes de qualquer envio ou alteração sensível. Veja [mcp/README.md](mcp/README.md), [mcp/docs/mcp.md](mcp/docs/mcp.md), a referência de todas as ferramentas em [mcp/docs/tools.md](mcp/docs/tools.md) e os exemplos prontos em [mcp/examples/](mcp/examples/).

## Documentação

- [Índice da documentação](docs/README.md)
- [Referência de métodos do SDK](docs/methods.md)
- [Referência das ferramentas MCP](mcp/docs/tools.md)
- [Servidor MCP](mcp/docs/mcp.md)
- [Primeiros passos](docs/getting-started.md)
- [Autenticação](docs/authentication.md)
- [Configuração](docs/configuration.md)
- [Transporte HTTP, retries e limites](docs/http.md)
- [Erros](docs/errors.md)
- [Paginação](docs/pagination.md)
- [Webhooks e SSE](docs/webhooks.md)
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
Leia https://raw.githubusercontent.com/promovaweb/orkesio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/orkesio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/orkesio/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
