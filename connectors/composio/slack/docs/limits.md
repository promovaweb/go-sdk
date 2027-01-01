# Limites, permissões e Enterprise Grid

## Limites conhecidos das ações

| Ação / Atalho | Limite oficial |
| --- | --- |
| `SchedulePost` / `SLACK_SCHEDULE_MESSAGE` | Agendamento estritamente no futuro e até **120 dias** à frente (UTC). |
| `WriteMessage` / `ReplyThread` / `SchedulePost` com `UserIDs` (`SLACK_OPEN_DM`) | 1 usuário para DM ou 2 a 8 usuários para MPIM. |
| `FindMessages` / `SLACK_SEARCH_MESSAGES` | Até **100** resultados por página (padrão 20). |
| `UploadStream` (`AltText`) | Até **1.000** caracteres. |
| `UploadStream` (`Channels`) | Até **100** canais/usuários por chamada. |
| `GetUsersDNDStatus` (`SLACK_GET_USER_DND_STATUS`) | Até **50** usuários por chamada. |
| `SendMessage` (`SLACK_SEND_MESSAGE`) | ~1 req/seg por canal (HTTP 429 com `Retry-After`). |
| `FetchConversationHistory` | Até 999 mensagens por página (apps fora do Marketplace podem receber páginas menores, como 15). |

## Permissões e escopos

- Este toolkit usa **User Token Scopes** (atua como a pessoa conectada, não como bot).
- `search:read` só existe como User Scope no Slack.
- `bookmarks:read` e `bookmarks:write` não vêm habilitados por padrão na Composio.
- Workspaces com aprovação obrigatória de apps podem impedir a conexão por usuários sem privilégio de administrador.

## Ações de Administração Enterprise

As **43 ações** marcadas com a categoria **`Administração Enterprise`** em [docs/tools.md](tools.md) (como `DeleteChannel`, `ConvertChannelToPrivate`, `RemoveUserFromWorkspace`, `ResetUserSessions`, `SetWorkspaceOwner`, `SetAdminUser`, `ReadAuditLogs` e listagens `admin.*`) exigem:

1. Plano **Slack Enterprise Grid**.
2. Token instalado no nível da organização (*org-wide token*) com os escopos `admin.*` correspondentes.
3. Uso de **IDs de canal** (`C...`) em vez de nomes de canal (tokens de organização não resolvem nomes).

## Ações irreversíveis e dados pessoais

- Ações que publicam, enviam mensagens, encerram chamadas, apagam itens permanentemente, removem usuários, resetam sessões ou promovem administradores/donos **nunca são repetidas automaticamente** e estão marcadas em [docs/tools.md](tools.md).
- Respostas de mensagens, DMs, arquivos, perfis, presença e logs de auditoria contêm dados pessoais e corporativos sensíveis: evite registrar `Raw`/`Raws` diretamente em logs.
