# Compartilhamento, permissões e ações irreversíveis

## Compartilhar arquivos e pastas (`Share`)

`Share` envolve `GOOGLEDRIVE_CREATE_PERMISSION` com travas explícitas contra exposições acidentais:

- **Acesso público (`Type: "anyone"`):** recusado com `ErrPublicShareRequiresOptIn` a menos que `AllowPublic: true` seja informado.
- **Transferência de propriedade (`Role: "owner"`):** recusada com `ErrOwnershipTransferRequiresOptIn` a menos que `AllowOwnershipTransfer: true` seja informado.
- **Privacidade em erros:** e-mails e mensagens de notificação nunca aparecem em erros de validação.

```go
// Compartilhar com uma pessoa específica
perm, err := client.Share(ctx, drive.ShareRequest{
	FileID:       "id_do_arquivo",
	Type:         "user",
	Role:         "reader",
	EmailAddress: "pessoa@exemplo.com",
})

// Compartilhar com qualquer pessoa com o link (exige AllowPublic: true)
pub, err := client.Share(ctx, drive.ShareRequest{
	FileID:      "id_do_arquivo",
	Type:        "anyone",
	Role:        "reader",
	AllowPublic: true,
})
```

## Operações de escrita e exclusões irreversíveis

Nenhuma operação de escrita ou exclusão é repetida automaticamente pelo cliente. Em caso de `composio.ErrWriteResponseUnreadable`, verifique o estado no Google Drive antes de tentar novamente.

As ferramentas abaixo **não se desfazem** após executadas:

- `EmptyTrash` (`GOOGLEDRIVE_EMPTY_TRASH`) — esvazia toda a lixeira permanentemente.
- `DeleteFileOrFolder` (`GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION`) e a legada `DeleteFile` — apagam arquivo ou pasta sem passar pela lixeira.
- `DeleteDrive` (`GOOGLEDRIVE_DELETE_DRIVE`) e `DeleteTeamDrive` — removem um Drive compartilhado permanentemente.
- `DeleteComment`, `DeleteReply` e `DeleteRevision` — removem comentários, respostas e revisões de forma definitiva.
- `ClearSpreadsheetValues` — limpa permanentemente os valores de um intervalo na planilha.

Quando quiser remoção reversível, prefira `TrashFile` e `UntrashFile`.
