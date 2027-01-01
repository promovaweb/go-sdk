# Changelog

Todas as mudanças relevantes do módulo `github.com/promovaweb/go-sdk/connectors/composio/zoom/mcp` ficam registradas neste arquivo.

## [0.1.0] - 2027-01-01

- Spec: `../pkgspec/0002-mcp-server.md`.
- Primeira versão do servidor MCP do Zoom pelo Composio sobre `go-sdk-mcp`.
- Cadastro de contas por usuário com `UserID` e `ConnectedAccountID` fixos, validação de host oficial e verificação de posse da conta conectada no Composio.
- Privacidade rígida impedindo exposição de senhas/passcodes (`pwd=`), links de anfitrião (`start_url`/`zak=`) e tokens de download de gravações em respostas, prévias, erros e logs.
- Perfil padrão somente leitura com reuniões, gravações, resumos de IA, transcrições, participantes passados e inscritos, listas vazias como `[]`, paginação fiel, conferência de ID e marcação `Untrusted`.
- Escrita opcional (`write`) para atualizar reuniões (antes/depois) e inscrever participantes, além dos grupos isolados `meetings`, `cancel` e `delete_recordings` sob confirmação completa, aviso de trecho mascarado na prévia, validação de tipos de reunião e sinalizadores explícitos de notificação por e-mail.
