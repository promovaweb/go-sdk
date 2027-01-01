# Mensagens, rascunhos e anexos

Além das 63 ferramentas diretas, o cliente `gmail` oferece cinco atalhos de alto nível que dispensam JSON cru, toleram variações de formato da resposta e sempre devolvem o `Raw` original.

## 1. Enviar e-mail (`SendMessage`)

Valida ao menos um destinatário (`To`, `CC` ou `BCC`) e que `Subject` ou `Body` não estejam ambos vazios, e chama `SendEmail` (`GMAIL_SEND_EMAIL`):

```go
res, _, err := cli.SendMessage(ctx, gmail.SendMessageInput{
	To:      "destinatario@example.com",
	Subject: "Resumo semanal",
	Body:    "Segue o resumo das entregas.",
})
```

Envios para pessoas **não se desfazem** e nunca são repetidos automaticamente. Se o serviço responder sucesso sem `message_id`, `SendMessage` devolve `ErrSendResultUncertain` junto com `res.Raw` e `res.LogID` — confira a pasta Enviados antes de tentar de novo.

## 2. Responder na conversa (`ReplyThread`)

Valida `ThreadID` e `Body` e chama `ReplyToThread` (`GMAIL_REPLY_TO_THREAD`):

```go
res, _, err := cli.ReplyThread(ctx, gmail.ReplyThreadInput{
	ThreadID: "18c5f5d1a2b3c4d5",
	To:       "cliente@example.com",
	Body:     "Recebido, obrigado!",
})
```

Também é uma ação irreversível sem retry automático e retorna `ErrSendResultUncertain` se faltar o ID da mensagem enviada.

## 3. Buscar mensagens (`SearchMessages`)

Chama `FetchEmails` (`GMAIL_FETCH_EMAILS`) e devolve uma lista de `MessageSummary` com `ID`, `ThreadID`, `Subject`, `Sender`, `To`, `Date`, `Snippet`, `LabelIDs` e `Raw`, além de `NextPageToken`:

```go
page, _, err := cli.SearchMessages(ctx, gmail.SearchMessagesInput{
	Query:      "is:unread has:attachment",
	MaxResults: 25,
})
```

## 4. Criar rascunho (`ComposeDraft`)

Chama `CreateDraft` (`GMAIL_CREATE_EMAIL_DRAFT`) para preparar respostas com revisão humana antes do envio:

```go
draft, _, err := cli.ComposeDraft(ctx, gmail.ComposeDraftInput{
	ThreadID: "18c5f5d1a2b3c4d5",
	To:       "cliente@example.com",
	Subject:  "Re: Dúvida técnica",
	Body:     "Rascunho para revisão.",
})
```

Se a resposta não trouxer o identificador do rascunho, devolve `ErrDraftResultUncertain` junto com `draft.Raw`.

## 5. Baixar anexo (`DownloadAttachment`)

Chama `GetAttachment` (`GMAIL_GET_ATTACHMENT`) e aceita tanto bytes inline (decodificando `base64url` ou `base64` padrão em `res.Data`) quanto referência de arquivo/URL em `res.FilePath`:

```go
att, _, err := cli.DownloadAttachment(ctx, gmail.DownloadAttachmentInput{
	MessageID:    "18c5f5d1a2b3c4d5",
	AttachmentID: "ANGjdJ8...",
	FileName:     "boleto.pdf",
})
```

O campo `FileName` devolvido pelo serviço é sempre sanitizado para um nome de arquivo simples (sem separadores de diretório nem travessia `..`). Caso `FilePath` contenha uma URL assinada, ela é omitida por `DownloadAttachmentResult.String()` e nunca aparece em erros. Se nenhum dado utilizável nem referência de arquivo vier na resposta, devolve `ErrAttachmentContentMissing`.

## Anexos em envios, respostas e rascunhos

`SendMessage`, `ReplyThread` e `ComposeDraft` aceitam `Attachments []AttachmentInput` (`Name`, `MIMEType` com `/`, `Body io.Reader`). Todos os anexos são validados e limitados a **20 MiB** no total (`MaxAttachmentsBytes`, retornando `ErrAttachmentsTooLarge`) antes de enviar o primeiro arquivo via `Files.RequestUpload` e `Files.PutPresigned` (sem chaves da Composio e sem expor a URL pré-assinada em erros). Um anexo é enviado como objeto JSON; vários anexos, como lista JSON. Quebras de linha (`\r`/`\n`) em assunto, destinatários ou nomes de arquivo, itens em branco em `CC`/`BCC`/`ExtraRecipients` e `ExtraRecipients` sem `To` são recusados antes do envio.

## Ações irreversíveis e exclusões definitivas

As ações abaixo **não se desfazem** e estão marcadas na documentação de cada método e em [Lista de ferramentas](tools.md):

- **Envio para pessoas**: `SendEmail`, `SendDraft`, `ReplyToThread`, `ForwardMessage` (e os atalhos `SendMessage`, `ReplyThread`).
- **Exclusões permanentes**: `DeleteMessage`, `BatchDeleteMessages`, `DeleteThread`, `DeleteDraft`, `DeleteLabel`, `RemoveLabel` (obsoleta) e `DeleteFilter`.

Quando quiser apenas mover para a lixeira com possibilidade de restauração, prefira `MoveToTrash` / `MoveThreadToTrash` (e `UntrashMessage` / `UntrashThread`).
