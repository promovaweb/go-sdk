# Servidor MCP do Google Meet pelo Composio

Módulo separado `github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp`
(package `meetmcp`) construído sobre o
[go-sdk-mcp](https://github.com/promovaweb/go-sdk/runtime/mcp) e o
[google-meet-go-sdk/connectors/composio](https://github.com/promovaweb/go-sdk/tree/main/connectors/composio/google-meet)
para conectar assistentes de IA ao Google Meet via Composio com segurança por padrão.

## Instalação

Requer Go 1.27 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp@latest
```

O módulo principal `github.com/promovaweb/go-sdk/connectors/composio/google-meet` permanece
leve, dependendo apenas do `go-sdk/connectors/composio`, sem importar o `go-sdk-mcp`.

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

## Segurança por padrão

- **Perfil padrão somente leitura**: consulta contas, conferências, salas, participantes, sessões, transcrições, gravações e notas inteligentes sem alterar nem encerrar reuniões.
- **Isolamento por usuário**: `UserID` e `ConnectedAccountID` são fixados no cadastro da conta no `AccountRegistry`, nunca aceitos como parâmetro de ferramenta, com verificação server-side de posse e toolkit `googlemeet`.
- **Proteção de dados externos**: nomes de participantes, e-mails, telefones, falas de transcrição, links e notas inteligentes passam por mascaramento e saem marcados em `untrusted_content`.
- **Grupos isolados desligados por padrão**: criação e edição de salas ficam em `spaces_write` (`WithSpacesWrite()`) e encerramento imediato de conferência ativa fica em `conference_control` (`WithConferenceControl()`), ambos sob confirmação humana com prévia completa e recusa em caso de mudança de estado (`preview_changed`).
- **Gerenciamento de membros excluído**: operações de criação, edição ou exclusão de membros e co-organizadores de sala permanecem fora do servidor MCP.

## Uso rápido

```go
reg := meetmcp.NewAccountRegistry()
if err := reg.Register("local", meetmcp.Account{
	Alias:              "trabalho",
	Label:              "Meet Trabalho",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_GOOGLEMEET_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_GOOGLEMEET_CONNECTED_ACCOUNT_ID"),
}); err != nil {
	log.Fatal(err)
}

srv, err := meetmcp.NewServer(reg, nil)
if err != nil {
	log.Fatal(err)
}
log.Fatal(srv.RunStdio(ctx))
```

## Exemplos e referência

- [Referência completa das ferramentas](docs/tools.md) (e [espelho JSON](docs/tools.json))
- [Exemplo STDIO](examples/stdio/main.go)
- [Exemplo Streamable HTTP com OAuth 2.1](examples/http/main.go)
- [Changelog do módulo MCP](CHANGELOG.md)

