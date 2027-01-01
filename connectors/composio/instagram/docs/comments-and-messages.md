# Comentários e mensagens

Além de publicação, o pacote cobre todas as ferramentas de comentários,
menções, mensagens diretas (DM), perfil do Messenger e fluxos de boas-vindas do
toolkit Instagram na Composio.

> **Permissões da Meta:** ações de moderação de comentários
> (`instagram_manage_comments`) e mensagens diretas
> (`instagram_manage_messages`) exigem **App Review da Meta** no seu próprio
> Meta Developer App configurado como Custom Auth Config na Composio.

## Comentários

### Listar comentários de uma mídia

```go
res, _, err := ig.ListPostComments(ctx, instagram.ListPostCommentsParams{
	IGPostID: "17900000000000001",
})
if err != nil {
	return err
}
var payload map[string]any
if err := res.Decode(&payload); err != nil {
	return err
}
```

### Responder a um comentário

```go
res, _, err := ig.CreateCommentReply(ctx, instagram.CreateCommentReplyParams{
	IGCommentID: "17900000000000099",
	Message:     "Obrigado pelo comentário!",
})
```

### Moderar comentários

- `SetCommentHidden`: oculta ou exibe um comentário (`Hide: true/false`).
- `DeleteComment`: remove um comentário permanentemente.
- `SetCommentsEnabled`: ativa ou desativa comentários em uma mídia.
- `SendPrivateReply`: envia uma resposta privada em DM a partir de um comentário.
- `ReplyToMention`: responde a uma menção (`INSTAGRAM_POST_IG_USER_MENTIONS`).

## Mensagens diretas (DM)

### Listar conversas e mensagens

```go
convs, _, err := ig.ListConversations(ctx, instagram.ListConversationsParams{
	IGUserID: "17841400000000001",
})
if err != nil {
	return err
}

msgs, _, err := ig.ListMessages(ctx, instagram.ListMessagesParams{
	ConversationID: "conv_123",
})
```

### Enviar mensagem de texto, imagem ou template

- `SendTextMessage`: envia texto simples para um destinatário.
- `SendImage` / `SendImages`: envia uma ou mais imagens em DM.
- `SendAttachment` / `UploadAttachment`: envia anexos de mídia.
- `SendQuickReplies`: envia opções de resposta rápida.
- `SendButtonTemplate` / `SendGenericTemplate`: envia cartões e botões interativos.
- `SendSticker`, `SharePostInMessage`, `ReactToMessage`, `MarkSeen`, `SetTypingIndicator`.

## Fluxos de boas-vindas e perfil do Messenger

- `CreateWelcomeFlow`, `ListWelcomeFlows`, `GetWelcomeFlow`, `UpdateWelcomeFlow`, `DeleteWelcomeFlow`.
- `GetMessengerProfile`, `UpdateMessengerProfile`, `DeleteMessengerProfile`, `SetPersistentMenu`.
- `EnableWebhooks` e `ListSubscribedApps` para assinatura de eventos na conta.

Todas as operações de comentário, envio de mensagem e exclusão são executadas
sem retry automático para evitar mensagens ou respostas duplicadas.
