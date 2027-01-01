# Arquitetura

## Cliente único para v2 e v3

Um único `*clickup.Client` (base padrão `https://api.clickup.com`) expõe 26
serviços cobrindo todas as **211 operações** das APIs públicas do ClickUp:

- **API v2 (`/api/v2/...`, 138 operações)**: `Auth` (v2), `Workspaces`
  (chamados de `team` na API v2), `Spaces`, `Folders`, `Lists`, `Tasks` (v2),
  `Checklists`, `Tags`, `CustomFields`, `Comments`, `Attachments` (v2),
  `Views`, `Goals`, `Templates`, `TimeTracking` (atual e legado), `Users`,
  `Guests`, `Groups` e `Webhooks`.
- **API v3 (`/api/v3/...`, 73 operações)**: `Auth` (OIDC), `Tasks` (v3),
  `Attachments` (v3), `Docs`, `Chat`, `PersonalPriorities`, `ACLs`,
  `PeopleFields`, `AI` e `AuditLogs`.

## Especificações OpenAPI e camada de overrides

- `openapi/openapi.json`: cópia oficial intacta da API v2 (OpenAPI 3.1.0, 138
  operações).
- `openapi/v3.json`: cópia oficial intacta da API v3 (OpenAPI 3.0.0, 73
  operações).
- `openapi/overrides.json`: camada de correções documentadas com motivo e link
  oficial, sem editar as especificações baixadas:
  1. `query_object_filters`: `custom_fields` em consultas de tarefas é
     serializado como array JSON de `CustomFieldFilter`.
  2. `nullable_task_dates`: `start_date` e `due_date` em `PUT /v2/task/{task_id}`
     aceitam `Nullable[EpochMillis]` (`Null[EpochMillis]()` limpa a data).

## Objetos centrais únicos, `Extra` e `json.RawMessage`

As operações devolvem tipos centrais únicos no pacote (`Task`, `Status`,
`Priority`, `User`, `List`, `Folder`, `Space`, `Workspace`, `Tag`, `Checklist`,
`ChecklistItem`, `CustomField`, `TypeConfig`, `Comment`, `CommentBlock`,
`Attachment`, `View`, `TimeEntry`, `Goal`, `KeyResult`, `Guest`, `Member`,
`Webhook`, `Doc`, `Page`, `PagePresentation`, `UserGroup`). Envelopes próprios
existem apenas quando a API envia um envelope (`TasksListResponse`,
`CommentsResponse`, `GuestResponse`, etc.).

- **Preservação de campos desconhecidos (`Extra`)**: os tipos centrais guardam
  chaves desconhecidas em `Extra map[string]json.RawMessage` na leitura e as
  reemitem ao serializar, sem perda em ida e volta.
- **Normalização ao regravar respostas**: serializar de volta um objeto de
  resposta (`json.Marshal(task)`) produz uma representação normalizada —
  campos vazios, structs zerados (incluindo `Secret` vazio e
  `CustomField.Value` ausente via `omitzero`) e `null` saem do JSON, datas
  (`EpochMillis`) são gravadas como número inteiro em milissegundos e IDs
  (`StringID`) saem como texto. Para alterar um recurso no ClickUp, use sempre
  o struct de pedido da operação (como `TasksUpdateRequest`, com
  `Nullable[EpochMillis]` para limpar datas).
- **`CustomField.Value`**: mantém o valor bruto em `CustomFieldValue.Raw` e
  oferece métodos tipados `Text()`, `Number()`, `Bool()`, `Time()`,
  `Options()`, `Users()` e `Location()`.
- **`json.RawMessage` restrito a campos livres** (9 campos ao todo, cada um
  documentado com link oficial): `TypeConfig.Default`, `ViewFilterField.Values`,
  `TimeEntryHistoryItem.Before`/`After`, `AuditLogs` `EventData`,
  `CustomFieldValue.Raw` e `WebhookHistoryItem.Data`/`Before`/`After`.

Tipos tolerantes usados nas fronteiras JSON do ClickUp:

- `EpochMillis`: decodifica string numérica, inteiro, string vazia ou `null`;
  serializa como inteiro Unix em milissegundos.
- `Nullable[T]`: distingue ausente (`omitzero`), `null` explícito e valor.
- `StringID`: decodifica string, número ou `null`; serializa como string.
- `OrderIndex`: decodifica string decimal (`"1.0000000"`), inteiro, float ou `null`.
- `FlexInt`: decodifica inteiro, string numérica, string vazia ou `null`.
- `Secret`: impede vazamento de credenciais em formatação, log e JSON.
