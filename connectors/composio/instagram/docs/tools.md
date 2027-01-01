# Catálogo das 61 ferramentas

Referência completa das 61 ferramentas do toolkit Instagram expostas pelo
pacote `instagram`.

- **Fonte**: Composio Instagram Toolkit (`https://docs.composio.dev/toolkits/instagram`)
- **Versão fixada padrão (`DefaultVersion`)**: `20261225_00`
- **Data da conferência**: 01/01/2027

## Publicação e containers

| Método Go | Slug Composio | Observação |
| --- | --- | --- |
| `CreateMedia` | `INSTAGRAM_POST_IG_USER_MEDIA` | Cria container de foto, vídeo, Reel ou Story |
| `CreateCarousel` | `INSTAGRAM_CREATE_CAROUSEL_CONTAINER` | Cria container pai de carrossel (2 a 20 filhos) |
| `GetPostStatus` | `INSTAGRAM_GET_POST_STATUS` | Consulta status (`IN_PROGRESS`, `FINISHED`, `ERROR`, `EXPIRED`, `PUBLISHED`) |
| `PublishMedia` | `INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH` | Publica container pronto |
| `GetPublishingLimit` | `INSTAGRAM_GET_IG_USER_CONTENT_PUBLISHING_LIMIT` | Consulta cota de publicação da conta |
| `CreateMediaContainer` | `INSTAGRAM_CREATE_MEDIA_CONTAINER` | `Deprecated:` prefira `CreateMedia` |
| `CreatePost` | `INSTAGRAM_CREATE_POST` | `Deprecated:` prefira `PublishPhoto`/`PublishVideo`/`CreateMedia` |

## Perfil, mídia e insights

| Método Go | Slug Composio |
| --- | --- |
| `GetUserInfo` | `INSTAGRAM_GET_USER_INFO` |
| `GetUserInsights` | `INSTAGRAM_GET_USER_INSIGHTS` |
| `GetMedia` | `INSTAGRAM_GET_IG_MEDIA` |
| `ListMediaChildren` | `INSTAGRAM_GET_IG_MEDIA_CHILDREN` |
| `GetMediaInsights` | `INSTAGRAM_GET_IG_MEDIA_INSIGHTS` |
| `GetPostInsights` | `INSTAGRAM_GET_POST_INSIGHTS` |
| `ListUserMedia` | `INSTAGRAM_GET_IG_USER_MEDIA` |
| `ListMedia` | `INSTAGRAM_GET_USER_MEDIA` |
| `ListStories` | `INSTAGRAM_GET_IG_USER_STORIES` |
| `ListLiveMedia` | `INSTAGRAM_GET_IG_USER_LIVE_MEDIA` |
| `ListTaggedMedia` | `INSTAGRAM_GET_IG_USER_TAGS` |
| `GetMultipleNodes` | `INSTAGRAM_GET_MULTIPLE_NODES` |

## Comentários e menções

| Método Go | Slug Composio |
| --- | --- |
| `ListMediaComments` | `INSTAGRAM_GET_IG_MEDIA_COMMENTS` |
| `ListPostComments` | `INSTAGRAM_GET_POST_COMMENTS` |
| `GetComment` | `INSTAGRAM_GET_COMMENT` |
| `ListCommentReplies` | `INSTAGRAM_GET_IG_COMMENT_REPLIES` |
| `CreateComment` | `INSTAGRAM_POST_IG_MEDIA_COMMENTS` |
| `CreateCommentReply` | `INSTAGRAM_POST_IG_COMMENT_REPLIES` |
| `ReplyToComment` | `INSTAGRAM_REPLY_TO_COMMENT` |
| `ReplyToMention` | `INSTAGRAM_POST_IG_USER_MENTIONS` |
| `SetCommentHidden` | `INSTAGRAM_SET_COMMENT_HIDDEN` |
| `SetCommentsEnabled` | `INSTAGRAM_SET_MEDIA_COMMENT_ENABLED` |
| `DeleteComment` | `INSTAGRAM_DELETE_COMMENT` |
| `SendPrivateReply` | `INSTAGRAM_SEND_PRIVATE_REPLY` |

## Mensagens diretas (DM), anexos e templates

| Método Go | Slug Composio |
| --- | --- |
| `ListConversations` | `INSTAGRAM_LIST_ALL_CONVERSATIONS` |
| `ListPageConversations` | `INSTAGRAM_GET_PAGE_CONVERSATIONS` |
| `GetConversation` | `INSTAGRAM_GET_CONVERSATION` |
| `ListMessages` | `INSTAGRAM_LIST_ALL_MESSAGES` |
| `GetMessage` | `INSTAGRAM_GET_MESSAGE` |
| `GetMessagingUserProfile` | `INSTAGRAM_GET_MESSAGING_USER_PROFILE` |
| `SendTextMessage` | `INSTAGRAM_SEND_TEXT_MESSAGE` |
| `SendImage` | `INSTAGRAM_SEND_IMAGE` |
| `SendImages` | `INSTAGRAM_SEND_IMAGES` |
| `SendAttachment` | `INSTAGRAM_SEND_ATTACHMENT` |
| `UploadAttachment` | `INSTAGRAM_UPLOAD_MESSAGE_ATTACHMENT` |
| `SendQuickReplies` | `INSTAGRAM_SEND_QUICK_REPLIES` |
| `SendButtonTemplate` | `INSTAGRAM_SEND_BUTTON_TEMPLATE` |
| `SendGenericTemplate` | `INSTAGRAM_SEND_GENERIC_TEMPLATE` |
| `SendSticker` | `INSTAGRAM_SEND_STICKER` |
| `SharePostInMessage` | `INSTAGRAM_SHARE_POST_IN_MESSAGE` |
| `ReactToMessage` | `INSTAGRAM_REACT_TO_MESSAGE` |
| `MarkSeen` | `INSTAGRAM_MARK_SEEN` |
| `SetTypingIndicator` | `INSTAGRAM_SET_TYPING_INDICATOR` |

## Perfil do Messenger, fluxos de boas-vindas e webhooks

| Método Go | Slug Composio |
| --- | --- |
| `GetMessengerProfile` | `INSTAGRAM_GET_MESSENGER_PROFILE` |
| `UpdateMessengerProfile` | `INSTAGRAM_UPDATE_MESSENGER_PROFILE` |
| `DeleteMessengerProfile` | `INSTAGRAM_DELETE_MESSENGER_PROFILE` |
| `SetPersistentMenu` | `INSTAGRAM_SET_PERSISTENT_MENU` |
| `CreateWelcomeFlow` | `INSTAGRAM_CREATE_WELCOME_MESSAGE_FLOW` |
| `ListWelcomeFlows` | `INSTAGRAM_LIST_WELCOME_MESSAGE_FLOWS` |
| `GetWelcomeFlow` | `INSTAGRAM_GET_WELCOME_MESSAGE_FLOW` |
| `UpdateWelcomeFlow` | `INSTAGRAM_UPDATE_WELCOME_MESSAGE_FLOW` |
| `DeleteWelcomeFlow` | `INSTAGRAM_DELETE_WELCOME_MESSAGE_FLOW` |
| `EnableWebhooks` | `INSTAGRAM_ENABLE_WEBHOOK_SUBSCRIPTIONS` |
| `ListSubscribedApps` | `INSTAGRAM_LIST_SUBSCRIBED_APPS` |
