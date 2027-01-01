<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Gmail SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">Gmail SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/gmail.svg" alt="Gmail" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Gmail, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/gmail/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/gmail/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/gmail/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/gmail-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/gmail"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/gmail.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/gmail-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/gmail-composio-sdk-go"></a>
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
Quero integrar o Gmail pelo Composio neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: buscar mensagens não lidas e enviar notificações por e-mail quando um atendimento for aberto]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/gmail-composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Gmail ao seu assistente de IA (MCP)**

```text
Quero conectar o Gmail ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/gmail-composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga quais credenciais do Composio preciso criar e em quais variáveis colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar envio de mensagens, rascunhos ou exclusões) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Ferramentas do toolkit Gmail**: métodos tipados com nomes naturais em Go para mensagens, conversas, rascunhos, marcadores, filtros, anexos, contatos, histórico, configurações (férias, IMAP, POP, encaminhamento, `send-as`) e segurança (S/MIME, CSE), com validação de campos obrigatórios antes do envio.
- **Cinco atalhos prontos para o dia a dia**: `SendMessage` (enviar e-mail), `ReplyThread` (responder na conversa), `SearchMessages` (buscar mensagens com paginação), `ComposeDraft` (criar rascunho) e `DownloadAttachment` (baixar anexo em bytes ou referência de arquivo), sempre sem JSON cru, com leitura tolerante e devolvendo o `Raw` original.
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente Gmail em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado entre vários serviços.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261216_01"`) em toda chamada para evitar quebras silenciosas de `latest`, configurável por `WithVersion` ou `COMPOSIO_GMAIL_VERSION`.
- **Erros do Gmail separados da Composio**: falhas da API do Gmail retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`, sem vazar conteúdo de mensagens, e-mails, nomes ou tokens.
- **Segurança contra envio duplicado**: envios, respostas, encaminhamentos, alterações e exclusões definitivas nunca se repetem sozinhos; se o retorno vier sem ID, devolve `ErrSendResultUncertain` ou `ErrDraftResultUncertain` junto com o `Raw`.
- **Dependência única e leve**: depende apenas de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) (100% biblioteca padrão do Go).
- **Servidor MCP em módulo separado (`mcp/`)**: expõe triagem diária, leitura protegida contra HTML escondido, rascunhos, organização e envio isolado sob confirmação humana sem adicionar dependências ao módulo raiz. Veja [mcp/README.md](mcp/README.md) e [Referência das ferramentas MCP](mcp/docs/tools.md).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/gmail@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela e da sua conta do Gmail conectada lá ([como conectar](docs/connect-account.md)).

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta Gmail conectada em `COMPOSIO_GMAIL_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GMAIL_CONNECTED_ACCOUNT_ID="ca_sua_conta_gmail"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
)

func main() {
	cli, err := gmail.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, _, err := cli.SearchMessages(context.Background(), gmail.SearchMessagesInput{
		Query:      "is:unread newer_than:7d",
		MaxResults: 10,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("encontradas %d mensagens (log_id=%s)\n", len(res.Messages), res.LogID)
}
```

Você também pode criar um `*composio.Client` único e compartilhá-lo com o cliente Gmail (e outros toolkits da Composio):

```go
base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
if err != nil {
	return err
}

cli, err := gmail.NewClient(base,
	gmail.WithConnectedAccountID("ca_sua_conta_gmail"),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=gmail-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=gmail-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=gmail-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=gmail-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Enviar um e-mail (`SendMessage`)

```go
res, _, err := cli.SendMessage(ctx, gmail.SendMessageInput{
	To:      "destinatario@example.com",
	Subject: "Resumo da semana",
	Body:    "Olá! Segue o resumo combinado.",
})
if err != nil {
	return err
}
fmt.Println(res.MessageID, res.ThreadID)
```

### Criar um rascunho de resposta (`ComposeDraft`)

```go
draft, _, err := cli.ComposeDraft(ctx, gmail.ComposeDraftInput{
	ThreadID: "18c5f5d1a2b3c4d5",
	To:       "cliente@example.com",
	Subject:  "Re: Proposta",
	Body:     "Obrigado pelo retorno. Seguimos com os próximos passos.",
})
if err != nil {
	return err
}
fmt.Println(draft.DraftID)
```

Exemplos executáveis e curtos (veja [examples/README.md](examples/README.md); os de escrita exigem `COMPOSIO_CONFIRM_WRITE=yes`):

- [Triagem da caixa em lote](examples/triage-inbox/main.go)
- [Rascunho automático de resposta em thread](examples/draft-reply/main.go)
- [Extrator de anexos PDF](examples/download-pdfs/main.go)
- [Auditoria de filtros e encaminhamentos](examples/audit-filters/main.go)
- [Modo férias pelo terminal](examples/vacation-mode/main.go)

## Erros e novas tentativas

Falhas da API do Gmail retornam `*gmail.ProviderError`, compatível com `errors.Is(err, gmail.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`, separando limites de cota ou permissão do Google de falhas da plataforma Composio (`composio.ErrToolExecution`):

```go
_, _, err := cli.SendMessage(ctx, gmail.SendMessageInput{
	To:      "destinatario@example.com",
	Subject: "Aviso",
	Body:    "Mensagem",
})
if errors.Is(err, gmail.ErrProviderAPI) {
	var pe *gmail.ProviderError
	if errors.As(err, &pe) {
		return fmt.Errorf("gmail status=%d code=%s log=%s: %w", pe.Status, pe.Code, pe.LogID, err)
	}
}
```

Detalhes completos em [Tratamento de erros](docs/errors.md) e [Limites do Gmail](docs/limits.md).

## Testes na sua aplicação

Use `composiotest.NewServer(t)` de `github.com/promovaweb/go-sdk/connectors/composio/composiotest` para testar chamadas do Gmail sem rede e sem risco de enviar e-mails reais:

```go
srv := composiotest.NewServer(t)
srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
		Successful: true,
		LogID:      "log_1",
		Data:       json.RawMessage(`{"id":"msg_1","threadId":"th_1"}`),
	})
})

cli, err := gmail.NewClient(srv.Client(), gmail.WithConnectedAccountID("ca_test"))
if err != nil {
	t.Fatal(err)
}
```

## Documentação

- [Referência de métodos](docs/methods.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar a conta no Composio](docs/connect-account.md)
- [Mensagens, rascunhos e anexos](docs/messaging.md)
- [Tratamento de erros](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites e permissões do Gmail](docs/limits.md)
- [Lista de ferramentas](docs/tools.md)
- [Servidor MCP (módulo `mcp/`)](mcp/README.md)
- [Ferramentas do servidor MCP](mcp/docs/tools.md)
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
Leia https://raw.githubusercontent.com/promovaweb/gmail-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/gmail-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/gmail/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
