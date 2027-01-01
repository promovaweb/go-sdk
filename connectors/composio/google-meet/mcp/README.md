# Servidor MCP do Google Meet pelo Composio

Módulo separado `github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp`
(package `meetmcp`) construído sobre o
[go-sdk-mcp](https://github.com/promovaweb/go-sdk/mcp) e o
[google-meet-composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio/google-meet)
para conectar assistentes de IA ao Google Meet via Composio com segurança por padrão.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp@latest
```

O módulo principal `github.com/promovaweb/go-sdk/connectors/composio/google-meet` permanece
leve, dependendo apenas do `composio-sdk-go`, sem importar o `go-sdk-mcp`.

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
