# Arquitetura

## Organização dos arquivos

- **Núcleo**: `client.go`, `options.go`, `env.go`, `environment.go`, `auth.go`, `secret.go`, `request.go`, `retry.go`, `ratelimit.go`, `errors.go`, `pagination.go`, `files.go`, `optional.go`, `types.go`.
- **OAuth 2.0 e Webhooks**: `oauth2.go`, `webhook.go`.
- **Sync API v1**: `sync.go`.
- **Serviços REST v1 (126 operações)**: `tasks.go`, `projects.go`, `sections.go`, `labels.go`, `comments.go`, `folders.go`, `reminders.go`, `uploads.go`, `user.go`, `authorization.go`, `misc_services.go` (Activity, Backups, Filters, IDs, Emails), `workspaces.go`, `templates.go`, `billing.go`.
- **Servidor falso de testes**: `todoisttest/`.

## O que é tipado e o que fica bruto

- **Objetos centrais únicos**: `Task`, `Project`, `Section`, `Label`, `Comment`, `Folder`, `Reminder`, `LocationReminder`, `Filter`, `Workspace`, `User` e `Template` são compartilhados de forma consistente entre operações REST, Sync e templates.
- **Tipagem de contratos incompletos**: objetos sem propriedades explícitas no OpenAPI mas documentados pelo Todoist também receberam tipos próprios (`CommentAttachment`, `CollaboratorState`, `PublicWorkspaceProperties`).
- **Preservação de campos desconhecidos (`Extra`)**: todos os recursos públicos embutem `ExtraFields` (`Extra map[string]json.RawMessage`), preservando campos novos ou desconhecidos em ciclos de leitura e gravação JSON e aceitando `null` em qualquer campo.
- **Campos mantidos em `json.RawMessage` (contrato livre ou polimórfico)**:
  - `ActivityEvent.ExtraData` (varia por tipo de evento de atividade);
  - `UsageHistoryEntry.Refs` (referências livres por tipo de lançamento);
  - `QuickAddResponse.Meta` (metadados livres do parser Quick Add);
  - `User.Features` e `User.JoinableWorkspace` (feature flags livres);
  - `SyncCommandError.ErrorExtra` e `SyncResponse.SyncStatus` (union `"ok"` ou objeto de erro por UUID);
  - `WebhookEvent.EventData` (polimórfico entre os 25 eventos, decodificado via `DecodeEventData`) e `WebhookEvent.EventDataExtra`.
