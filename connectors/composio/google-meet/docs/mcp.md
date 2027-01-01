# Servidor MCP do Google Meet

O módulo separado `github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp`
expõe o Google Meet via Composio para assistentes de IA compatíveis com MCP
(Model Context Protocol), mantendo o SDK principal sem dependências extras.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp@latest
```

## Modos de operação

- **Perfil padrão (somente leitura)**: consulta contas, conferências, salas, participantes, sessões, transcrições, gravações e notas inteligentes, protegendo dados pessoais e textos externos como `untrusted_content`.
- **Gestão de salas (`spaces_write`)**: desligado por padrão; habilite com `meetmcp.WithSpacesWrite()`, `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("spaces_write")`. Exige confirmação humana com prévia completa antes de criar ou alterar salas.
- **Encerramento de conferência ativa (`conference_control`)**: desligado por padrão; habilite com `meetmcp.WithConferenceControl()`, `sdkmcp.AllowDelete()` e `sdkmcp.WithGroups("conference_control")`. Mostra apenas os participantes ainda presentes na sala e recusa se não houver conferência ativa ou se a conferência mudar antes da confirmação.

## Referência e exemplos

- [README do módulo MCP](../mcp/README.md)
- [Referência completa das ferramentas](../mcp/docs/tools.md)
- [Exemplo STDIO](../mcp/examples/stdio/main.go)
- [Exemplo Streamable HTTP com OAuth 2.1](../mcp/examples/http/main.go)
