# Changelog

Todas as mudanças notáveis do módulo `github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp` serão registradas neste arquivo.

O formato segue [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e
este projeto adota [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [0.1.0] - 2027-01-01

<!-- resumo -->
- Servidor MCP para conectar assistentes de IA ao Google Meet via Composio com perfil padrão somente leitura.
- Grupos isolados sob confirmação humana completa para criar ou alterar salas e encerrar conferências ativas, mostrando apenas quem ainda está na sala.
<!-- /resumo -->

### Adicionado

- Spec: `../pkgspec/0002-mcp-server.md`.
- Módulo independente `github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp` construído sobre `github.com/promovaweb/go-sdk/runtime/mcp v0.3.1` sem `replace`.
- `AccountRegistry` isolado por `subject` com `APIKey`, `UserID` e `ConnectedAccountID` fixos, validação do host oficial da Composio (`WithCustomHosts()` para testes) e verificação server-side de posse e toolkit `googlemeet`.
- Perfil padrão somente leitura (`list_accounts`, `list_conferences`, `get_conference`, `get_space`, `list_participants`, `list_participant_sessions`, `list_transcripts`, `list_transcript_entries`, `list_recordings`, `list_smart_notes`) com conferência do ID devolvido, listas vazias como `[]`, paginação fiel sem total inventado e proteção de dados externos (`MaskSensitiveText` + `untrusted_content`).
- Grupo isolado `spaces_write` (`WithSpacesWrite()`): `create_space` (com aviso para `OPEN` e exibição de `applied_access_type`) e `update_space` (leitura prévia, recusa de valor igual ao atual, aviso de conferência ativa, `"unknown"` para valor ausente e conferência do valor aplicado na resposta).
- Grupo isolado `conference_control` (`WithConferenceControl()`): `end_active_conference` listando apenas participantes ainda presentes (`latest_end_time IS NULL`), recusando espaços sem conferência ativa ou com troca de conferência entre prévia e confirmação, e devolvendo `ended: true` somente mediante confirmação na resposta ou releitura da sala.
- `OperationCatalog()` exaustivo sobre `*meet.Client`, exemplos executáveis em `examples/stdio` e `examples/http`, referência gerada em `docs/tools.md` e `docs/tools.json`, e cobertura de testes de 100%.
