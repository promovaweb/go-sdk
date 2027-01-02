# Servidor MCP do Google Calendar pelo Composio

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp`, package `calendarmcp`)
sobre [`go-sdk/mcp`](https://github.com/promovaweb/go-sdk/tree/main/mcp) para expor
operações do Google Calendar via Composio a assistentes de IA com perfil padrão
somente leitura, confirmação humana em todas as escritas e isolamento por conta.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp
```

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

## Segurança e garantias

- **Isolamento por usuário e posse verificada:** cada conta cadastrada no `AccountRegistry` fixa `APIKey`, `UserID` e `ConnectedAccountID` por `subject`. Nenhum desses identificadores é aceito como argumento de ferramenta, e a posse da conta conectada no Composio (incluindo o toolkit `googlecalendar`) é verificada no servidor antes de executar ações.
- **Texto externo protegido:** títulos, descrições, locais, nomes de convidados e dados de agendas retornados pelo Google Calendar passam por mascaramento de dados sensíveis e são devolvidos como `sdkmcp.Untrusted`.
- **Perfil padrão somente leitura:** expõe 9 ferramentas para consulta diária (contas cadastradas, agendas, eventos de hoje e da semana com detecção de conflitos, busca de eventos, leitura de evento por ID, horários livres, convites pendentes e instâncias de recorrência).
- **Grupo isolado desligado por padrão:**
  - `events_write` (`calendarmcp.WithEventWrite()`): criar, atualizar, cancelar evento e responder convite (`rsvp_event`). A confirmação mostra conta, agenda, título, fuso horário, horário de início/fim, recorrência, alcance (`ocorrência única` ou `série recorrente inteira`), política de notificação (`send_updates`) e todos os convidados sem cortar, destacando conflitos no mesmo intervalo. Nunca repete automaticamente quando o resultado é incerto.
- **Exclusão e limpeza de agendas fora do MCP:** `DeleteCalendar`, `ClearCalendar`, regras de ACL (`InsertACLRule`, `DeleteACLRule`, etc.) e canais de webhook (`WatchEvents`, `StopChannel`) ficam excluídos com motivo registrado em `OperationCatalog()`.

## Uso rápido (STDIO)

```go
reg := calendarmcp.NewAccountRegistry()
_ = reg.Register("local", calendarmcp.Account{
	Alias:              "trabalho",
	Label:              "Agenda Trabalho",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_GOOGLECALENDAR_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_GOOGLECALENDAR_CONNECTED_ACCOUNT_ID"),
})
srv, _ := calendarmcp.NewServer(reg, nil)
_ = srv.RunStdio(ctx)
```

Consulte os exemplos completos em [`examples/stdio/main.go`](examples/stdio/main.go) e [`examples/http/main.go`](examples/http/main.go), e a referência detalhada das ferramentas em [`docs/tools.md`](docs/tools.md).

