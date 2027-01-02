# Servidor MCP do Zoom pelo Composio

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/zoom/mcp`, package `zoommcp`)
sobre [`go-sdk/mcp`](https://github.com/promovaweb/go-sdk/tree/main/mcp) para expor
reuniões, gravações, resumos, transcrições e participantes do Zoom via Composio
a assistentes de IA com perfil padrão somente leitura, privacidade rígida de
senhas/links de anfitrião, confirmação humana em toda ação de escrita e
isolamento por conta.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/zoom/mcp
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

- **Isolamento por usuário e posse verificada:** cada conta cadastrada no `AccountRegistry` fixa `APIKey`, `UserID` e `ConnectedAccountID` por `subject`. Nenhum desses identificadores é aceito como argumento de ferramenta, e a posse da conta conectada no Composio (incluindo o toolkit `zoom`) é verificada no servidor antes de executar ações.
- **Privacidade crítica:** senhas e passcodes de reunião (`password`, `encrypted_password`, `pstn_password`, `h323_password`, `passcode`, parâmetro `pwd=` em `join_url`), links de início do anfitrião (`start_url`, parâmetro `zak=`) e tokens de download de gravação (`download_token`, `access_token`) jamais são devolvidos em respostas, prévias, erros ou logs.
- **Conteúdo externo marcado como `Untrusted`:** títulos de reuniões, pautas, nomes de participantes, resumos de IA e transcrições saem marcados como `sdkmcp.Untrusted`, com remoção de caracteres invisíveis e mascaramento de segredos.
- **Perfil padrão somente leitura:** expõe consulta de contas, usuário conectado, próximas reuniões, detalhes de reunião, gravações por período, gravações de uma reunião, resumo IA, transcrição, participantes passados e inscritos, com conferência de ID em toda leitura por ID, listas vazias como `[]` e paginação fiel.
- **Escrita comum opcional (`write`):** desligada por padrão (`sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`). Cobre atualização de reunião (mostrando apenas campos alterados com antes/depois e preservando fuso original) e inscrição de participante (exibindo a reunião pelo nome e avisando sobre o e-mail enviado).
- **Grupos isolados desligados por padrão:**
  - `meetings` (`zoommcp.WithCreateMeeting()` + `sdkmcp.AllowWrite()`): criação de reuniões instantâneas (sem `start_time`), agendadas ou recorrentes sem horário fixo (recusando tipo 8 por exigir recorrência), sem expor senha nem `start_url`.
  - `cancel` (`zoommcp.WithCancelMeeting()` + `sdkmcp.AllowDelete()`): cancelamento de reuniões lendo antes o alvo, os inscritos afetados e enviando explicitamente `cancel_meeting_reminder` e `schedule_for_reminder` (`false` por padrão quando omitidos).
  - `delete_recordings` (`zoommcp.WithDeleteRecordings()` + `sdkmcp.AllowDelete()`): separação explícita entre mover gravações para a lixeira de 30 dias (`trash`) e exclusão permanente irreversível (`delete`), listando todos os arquivos afetados na prévia.
- **Operações fora do servidor MCP:** download binário de gravações, Zoom IQ, Zoom Revenue Accelerator (ZRA/CRM), Whiteboards, Projects, Tasks, Marketplace, Webinars e administração de usuários/dispositivos ficam excluídos com motivo objetivo em `OperationCatalog()`.

## Uso rápido (STDIO)

```go
reg := zoommcp.NewAccountRegistry()
_ = reg.Register("local", zoommcp.Account{
	Alias:              "trabalho",
	Label:              "Zoom Equipe",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_ZOOM_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_ZOOM_CONNECTED_ACCOUNT_ID"),
})
srv, _ := zoommcp.NewServer(reg, nil)
_ = srv.RunStdio(ctx)
```

Consulte os exemplos completos em [`examples/stdio/main.go`](examples/stdio/main.go) e [`examples/http/main.go`](examples/http/main.go), e a referência detalhada das ferramentas em [`docs/tools.md`](docs/tools.md).

