<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Google Agenda SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">Google Agenda SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/google-calendar.svg" alt="Google Calendar" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Google Agenda, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/google-calendar/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/google-calendar/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/google-calendar/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/google-calendar-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/google-calendar"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/google-calendar.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/google-calendar-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/google-calendar-composio-sdk-go"></a>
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
Quero integrar o Google Agenda, pelo Composio, neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: agendar uma reunião com link do Google Meet quando um cliente reservar um horário]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/google-calendar-composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar no Composio e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Google Agenda ao seu assistente de IA (MCP)**

```text
Quero conectar o Google Agenda, pelo Composio, ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/google-calendar-composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar a chave do Composio e conectar a conta do Google e em quais variáveis colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar qualquer escrita) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Ferramentas do toolkit Google Calendar**: métodos tipados com nomes naturais em Go para eventos, calendários, disponibilidade (FreeBusy e janelas livres), permissões (ACL), canais de notificação (`watch`), configurações e recursos do Google Workspace, com validação de campos obrigatórios antes do envio.
- **Atalhos prontos para o dia a dia**: `CreateMeeting` (com conversão explícita de fuso horário, convidados e opção explícita de Google Meet), `UpcomingEvents` (com paginação via `PageToken` e eventos de dia inteiro `AllDay` sem virar o dia), `FreeSlots` (rejeitando calendários com erro em vez de devolver horário livre falso) e `RescheduleEvent` (`PATCH` parcial que nunca apaga campos omitidos).
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente Google Agenda em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261221_00"`) em toda chamada para evitar quebras silenciosas de `latest`, configurável por `WithVersion` ou `COMPOSIO_GOOGLECALENDAR_VERSION`.
- **Erros do Google Calendar separados da Composio**: falhas da API do Google retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`, preservando a redação de credenciais e dados pessoais.
- **Proteção em escritas e ações irreversíveis**: operações de criação, alteração e exclusão nunca se repetem sozinhas; ações que não se desfazem (`DeleteCalendar`, `ClearCalendar`, `DeleteEvent`, `BatchEvents`) ficam claramente sinalizadas na documentação.
- **Dependência única e leve**: depende apenas de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) (100% biblioteca padrão do Go).
- **Servidor MCP opcional (`mcp/`)**: submódulo separado (`github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp`) sobre [go-sdk-mcp](https://github.com/promovaweb/go-sdk/mcp) com perfil padrão somente leitura, detecção de conflitos, isolamento de conta por usuário e grupo isolado `events_write` sob confirmação humana.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-calendar@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela e da sua conta do Google conectada lá ([como conectar](docs/connect-account.md)).

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta Google conectada em `COMPOSIO_GOOGLECALENDAR_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLECALENDAR_CONNECTED_ACCOUNT_ID="ca_sua_conta_agenda"
```

```go
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

func main() {
	cal, err := calendar.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, err := cal.UpcomingEvents(context.Background(), calendar.UpcomingEventsRequest{
		From:       time.Now().UTC(),
		MaxResults: 5,
		TimeZone:   "America/Sao_Paulo",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, ev := range res.Events {
		fmt.Printf("%s | %s (dia inteiro=%v)\n", ev.Start.Format(time.RFC3339), ev.Summary, ev.AllDay)
	}
}
```

Você também pode criar um `*composio.Client` único e compartilhá-lo com o cliente Google Agenda (e outros toolkits da Composio):

```go
base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
if err != nil {
	return err
}

cal, err := calendar.NewClient(base,
	calendar.WithConnectedAccountID("ca_sua_conta_agenda"),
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
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=google-calendar-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=google-calendar-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=google-calendar-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=google-calendar-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Criar reunião com convidados e Google Meet (`CreateMeeting`)

```go
start := time.Date(2027, 1, 20, 14, 0, 0, 0, time.UTC)
res, err := cal.CreateMeeting(ctx, calendar.CreateMeetingRequest{
	Summary:     "Alinhamento semanal",
	Start:       start,
	End:         start.Add(45 * time.Minute),
	TimeZone:    "America/Sao_Paulo",
	Attendees:   []string{"equipe@example.com"},
	WithMeet:    true,
	SendUpdates: "all",
})
if err != nil {
	return err
}
fmt.Println(res.EventID, res.MeetLink)
```

### Encontrar horários livres (`FreeSlots`)

```go
res, err := cal.FreeSlots(ctx, calendar.FreeSlotsRequest{
	Calendars:   []string{"primary"},
	From:        now,
	Until:       now.Add(7 * 24 * time.Hour),
	TimeZone:    "America/Sao_Paulo",
	MinDuration: 30 * time.Minute,
})
if err != nil {
	return err
}
for _, slot := range res.Slots {
	fmt.Println(slot.Start.Format(time.RFC3339), slot.Duration)
}
```

Exemplos executáveis e curtos em [examples/README.md](examples/README.md) (os de escrita exigem `COMPOSIO_CONFIRM_WRITE=yes`):

- [Achar 3 horários livres](examples/free-slots/main.go)
- [Agendamento em linguagem natural](examples/quick-add/main.go)
- [Resumo matinal de reuniões](examples/morning-summary/main.go)
- [Reagendar em lote](examples/batch-reschedule/main.go)
- [Auditoria de compartilhamento](examples/acl-audit/main.go)

## Erros e novas tentativas

Falhas da API do Google Calendar retornam `*calendar.ProviderError`, compatível com `errors.Is(err, calendar.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`, separando problemas de cota ou permissão do Google de falhas da plataforma Composio (`composio.ErrToolExecution`):

```go
_, _, err := cal.ListEvents(ctx, calendar.ListEventsParams{CalendarID: "primary"})
if errors.Is(err, calendar.ErrProviderAPI) {
	var pe *calendar.ProviderError
	if errors.As(err, &pe) {
		return fmt.Errorf("calendar status=%d code=%s log=%s: %w", pe.Status, pe.Code, pe.LogID, err)
	}
}
```

Detalhes completos em [Erros e segurança em escritas](docs/errors.md) e [Limites e permissões](docs/limits.md).

## Testes na sua aplicação

Use `composiotest.NewServer(t)` de `github.com/promovaweb/go-sdk/connectors/composio/composiotest` para testar chamadas do Google Agenda sem rede e sem criar eventos em contas reais:

```go
srv := composiotest.NewServer(t)
srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
		Successful: true,
		LogID:      "log_1",
		Data:       json.RawMessage(`{"items":[]}`),
	})
})

cal, err := calendar.NewClient(srv.Client(), calendar.WithConnectedAccountID("ca_test"))
if err != nil {
	t.Fatal(err)
}
```

## Documentação

- [Referência de métodos](docs/methods.md)
- [Servidor MCP](mcp/README.md) e [referência de ferramentas MCP](mcp/docs/tools.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar a conta no Composio](docs/connect-account.md)
- [Eventos, reuniões e disponibilidade](docs/events-and-availability.md)
- [Erros e segurança em escritas](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites e permissões](docs/limits.md)
- [Lista de ferramentas](docs/tools.md)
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
Leia https://raw.githubusercontent.com/promovaweb/google-calendar-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/google-calendar-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/google-calendar/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
