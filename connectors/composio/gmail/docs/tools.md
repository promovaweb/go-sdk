# Lista de ferramentas do toolkit Gmail (63 ações)

Referência das 63 ferramentas do toolkit Gmail na Composio cobertas pelo pacote `gmail`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/gmail>
- **Versão fixada padrão (`DefaultVersion`)**: `20261216_01`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `BatchDeleteMessages` | `GMAIL_BATCH_DELETE_MESSAGES` | Mensagens | Exclusão definitiva, sem retry |
| `BatchModifyMessages` | `GMAIL_BATCH_MODIFY_MESSAGES` | Marcadores | Escrita, sem retry |
| `CreateDraft` | `GMAIL_CREATE_EMAIL_DRAFT` | Rascunhos | Escrita, sem retry |
| `CreateFilter` | `GMAIL_CREATE_FILTER` | Filtros | Escrita, sem retry |
| `CreateLabel` | `GMAIL_CREATE_LABEL` | Marcadores | Escrita, sem retry |
| `DeleteDraft` | `GMAIL_DELETE_DRAFT` | Rascunhos | Exclusão definitiva, sem retry |
| `DeleteFilter` | `GMAIL_DELETE_FILTER` | Filtros | Exclusão definitiva, sem retry |
| `DeleteLabel` | `GMAIL_DELETE_LABEL` | Marcadores | Exclusão definitiva, sem retry |
| `DeleteMessage` | `GMAIL_DELETE_MESSAGE` | Mensagens | Exclusão definitiva, sem retry |
| `DeleteThread` | `GMAIL_DELETE_THREAD` | Conversas | Exclusão definitiva, sem retry |
| `FetchEmails` | `GMAIL_FETCH_EMAILS` | Mensagens | Leitura |
| `ForwardMessage` | `GMAIL_FORWARD_MESSAGE` | Envio | Escrita irreversível, sem retry |
| `GetAttachment` | `GMAIL_GET_ATTACHMENT` | Anexos | Leitura |
| `GetAutoForwarding` | `GMAIL_GET_AUTO_FORWARDING` | Configurações | Leitura |
| `GetContacts` | `GMAIL_GET_CONTACTS` | Contatos | Leitura |
| `GetDraft` | `GMAIL_GET_DRAFT` | Rascunhos | Leitura |
| `GetFilter` | `GMAIL_GET_FILTER` | Filtros | Leitura |
| `GetIMAPSettings` | `GMAIL_SETTINGS_GET_IMAP` | Configurações | Leitura |
| `GetLabel` | `GMAIL_GET_LABEL` | Marcadores | Leitura |
| `GetLanguageSettings` | `GMAIL_GET_LANGUAGE_SETTINGS` | Configurações | Leitura |
| `GetMessage` | `GMAIL_FETCH_MESSAGE_BY_MESSAGE_ID` | Mensagens | Leitura |
| `GetPOPSettings` | `GMAIL_SETTINGS_GET_POP` | Configurações | Leitura |
| `GetPeople` | `GMAIL_GET_PEOPLE` | Contatos | Leitura |
| `GetProfile` | `GMAIL_GET_PROFILE` | Perfil | Leitura |
| `GetSendAs` | `GMAIL_SETTINGS_SEND_AS_GET` | Configurações | Leitura |
| `GetThread` | `GMAIL_FETCH_MESSAGE_BY_THREAD_ID` | Conversas | Leitura |
| `GetVacationSettings` | `GMAIL_GET_VACATION_SETTINGS` | Configurações | Leitura |
| `ImportMessage` | `GMAIL_IMPORT_MESSAGE` | Mensagens | Escrita, sem retry |
| `InsertMessage` | `GMAIL_INSERT_MESSAGE` | Mensagens | Escrita, sem retry |
| `ListCSEIdentities` | `GMAIL_LIST_CSE_IDENTITIES` | Segurança | Leitura |
| `ListCSEKeypairs` | `GMAIL_LIST_CSE_KEYPAIRS` | Segurança | Leitura |
| `ListDrafts` | `GMAIL_LIST_DRAFTS` | Rascunhos | Leitura |
| `ListFilters` | `GMAIL_LIST_FILTERS` | Filtros | Leitura |
| `ListForwardingAddresses` | `GMAIL_LIST_FORWARDING_ADDRESSES` | Configurações | Leitura |
| `ListHistory` | `GMAIL_LIST_HISTORY` | Histórico | Leitura |
| `ListLabels` | `GMAIL_LIST_LABELS` | Marcadores | Leitura |
| `ListMessages` | `GMAIL_LIST_MESSAGES` | Mensagens | `Deprecated`, prefira `FetchEmails`; Leitura |
| `ListSMIMEInfo` | `GMAIL_LIST_SMIME_INFO` | Segurança | Leitura |
| `ListSendAs` | `GMAIL_LIST_SEND_AS` | Configurações | Leitura |
| `ListThreads` | `GMAIL_LIST_THREADS` | Conversas | Leitura |
| `ModifyMessageLabels` | `GMAIL_ADD_LABEL_TO_EMAIL` | Marcadores | Escrita, sem retry |
| `ModifyThreadLabels` | `GMAIL_MODIFY_THREAD_LABELS` | Marcadores | Escrita, sem retry |
| `MoveThreadToTrash` | `GMAIL_MOVE_THREAD_TO_TRASH` | Conversas | Escrita, sem retry |
| `MoveToTrash` | `GMAIL_MOVE_TO_TRASH` | Mensagens | Escrita, sem retry |
| `PatchLabel` | `GMAIL_PATCH_LABEL` | Marcadores | Escrita, sem retry |
| `PatchSendAs` | `GMAIL_PATCH_SEND_AS` | Configurações | Escrita, sem retry |
| `RemoveLabel` | `GMAIL_REMOVE_LABEL` | Marcadores | `Deprecated`, prefira `DeleteLabel`; Exclusão definitiva, sem retry |
| `ReplyToThread` | `GMAIL_REPLY_TO_THREAD` | Envio | Escrita irreversível, sem retry |
| `SearchPeople` | `GMAIL_SEARCH_PEOPLE` | Contatos | Leitura |
| `SendDraft` | `GMAIL_SEND_DRAFT` | Envio | Escrita irreversível, sem retry |
| `SendEmail` | `GMAIL_SEND_EMAIL` | Envio | Escrita irreversível, sem retry |
| `StopWatch` | `GMAIL_STOP_WATCH` | Configurações | Escrita, sem retry |
| `UntrashMessage` | `GMAIL_UNTRASH_MESSAGE` | Mensagens | Escrita, sem retry |
| `UntrashThread` | `GMAIL_UNTRASH_THREAD` | Conversas | Escrita, sem retry |
| `UpdateContact` | `GMAIL_UPDATE_CONTACT` | Contatos | Escrita, sem retry |
| `UpdateDraft` | `GMAIL_UPDATE_DRAFT` | Rascunhos | Escrita, sem retry |
| `UpdateIMAPSettings` | `GMAIL_UPDATE_IMAP_SETTINGS` | Configurações | Escrita, sem retry |
| `UpdateLabel` | `GMAIL_UPDATE_LABEL` | Marcadores | Escrita, sem retry |
| `UpdateLanguageSettings` | `GMAIL_UPDATE_LANGUAGE_SETTINGS` | Configurações | Escrita, sem retry |
| `UpdatePOPSettings` | `GMAIL_UPDATE_POP_SETTINGS` | Configurações | Escrita, sem retry |
| `UpdateSendAs` | `GMAIL_UPDATE_SEND_AS` | Configurações | Escrita, sem retry |
| `UpdateVacationSettings` | `GMAIL_UPDATE_VACATION_SETTINGS` | Configurações | Escrita, sem retry |
| `WhoAmI` | `GMAIL_WHO_AM_I` | Perfil | Leitura |

## Atalhos de alto nível

Além das 63 ações diretas, o cliente oferece cinco atalhos sem JSON cru, com leitura tolerante e preservação do `Raw` original:

- `SendMessage`: valida destinatários, cabeçalhos e anexos (até 20 MiB via `Files.RequestUpload` + `PutPresigned`), executa `SendEmail` (irreversível, sem retry) e devolve `MessageID`, `ThreadID`, `LogID` e `Raw` (ou `ErrSendResultUncertain`).
- `ReplyThread`: valida `ThreadID`, `Body`, destinatários e anexos, executa `ReplyToThread` (irreversível, sem retry) e devolve `MessageID`, `ThreadID`, `LogID` e `Raw` (ou `ErrSendResultUncertain`).
- `SearchMessages`: executa `FetchEmails`, extrai `Messages` (`MessageSummary`) e `NextPageToken` com tolerância, devolve `ErrUnrecognizedResponse` se a resposta não for reconhecida e preserva `Raw`.
- `ComposeDraft`: valida entrada e anexos, executa `CreateDraft` e devolve `DraftID`, `MessageID`, `ThreadID`, `LogID` e `Raw` (ou `ErrDraftResultUncertain`).
- `DownloadAttachment`: executa `GetAttachment`, sanitiza `FileName` (nunca caminho), decodifica bytes inline (`base64url`/`base64` com ou sem padding, inclusive arquivo vazio de 0 byte) ou extrai referência `FilePath` (redigida em `String()`) e devolve `Raw`.
