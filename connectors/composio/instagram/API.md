# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/instagram`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 7 pacote(s), 72 tipo(s), 7 função(ões), 69 método(s), 70 constante(s), 6 variável(is)

## Pacote `instagram`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/instagram"
```

Package instagram provides a typed Go client for Instagram actions
executed through Composio on top of [composio.Client.Tools.Execute].

Using it requires a Composio account, a Composio API key, and an Instagram
Business or Creator account connected in Composio.

# Quick Start

Call [NewClientFromEnv] to create both the underlying Composio connection
and the Instagram client from environment variables, or pass an existing
[*composio.Client] to [NewClient] when sharing one Composio connection
across multiple integrations.

# Requirements and Approvals

Instagram publishing and management actions require an Instagram Business or
Creator account connected to Meta/Facebook. Personal accounts are rejected
by Meta. Advanced permissions such as comment management
(instagram_manage_comments) and messaging require Meta App Review on your
own Meta Developer App configured as a Custom Auth Config in Composio.

# Pinned Toolkit Version

By default, every call pins [DefaultVersion] ("20261225_00") so upstream
schema changes do not break typed payloads silently. Use [WithVersion] to
override the version.

# Safety

Publishing, commenting, sending messages, and deleting actions are never
retried automatically. Multi-step helpers ([Client.PublishPhoto],
[Client.PublishVideo], [Client.PublishCarousel]) always wait until media
status reaches "FINISHED", return any container IDs already created when a
step fails, and return [ErrPublishResultUncertain] if publication succeeds
without returning a media ID. Meta Graph API failures are classified as
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]).

### Constantes

- `DefaultMaxPollAttempts` = `20`: DefaultMaxPollAttempts is the default maximum number of status checks before
- `DefaultPollInterval` = `3 * time.Second`: DefaultPollInterval is the default delay between media processing status
- `DefaultVersion` = `"20261225_00"`: DefaultVersion is the pinned Composio Instagram toolkit version used by
- `SlugCreateCarousel` = `"INSTAGRAM_CREATE_CAROUSEL_CONTAINER"`: SlugCreateCarousel is the Composio tool slug for Create Carousel Container.
- `SlugCreateComment` = `"INSTAGRAM_POST_IG_MEDIA_COMMENTS"`: SlugCreateComment is the Composio tool slug for Post IG Media Comments.
- `SlugCreateCommentReply` = `"INSTAGRAM_POST_IG_COMMENT_REPLIES"`: SlugCreateCommentReply is the Composio tool slug for Post IG Comment Replies.
- `SlugCreateMedia` = `"INSTAGRAM_POST_IG_USER_MEDIA"`: SlugCreateMedia is the Composio tool slug for Post IG User Media.
- `SlugCreateMediaContainer` = `"INSTAGRAM_CREATE_MEDIA_CONTAINER"`: SlugCreateMediaContainer is the Composio tool slug for Create Media Container (Deprecated).
- `SlugCreatePost` = `"INSTAGRAM_CREATE_POST"`: SlugCreatePost is the Composio tool slug for Create Post (Deprecated).
- `SlugCreateWelcomeFlow` = `"INSTAGRAM_CREATE_WELCOME_MESSAGE_FLOW"`: SlugCreateWelcomeFlow is the Composio tool slug for Create Welcome Message Flow.
- `SlugDeleteComment` = `"INSTAGRAM_DELETE_COMMENT"`: SlugDeleteComment is the Composio tool slug for Delete Comment.
- `SlugDeleteMessengerProfile` = `"INSTAGRAM_DELETE_MESSENGER_PROFILE"`: SlugDeleteMessengerProfile is the Composio tool slug for Delete Messenger Profile.
- `SlugDeleteWelcomeFlow` = `"INSTAGRAM_DELETE_WELCOME_MESSAGE_FLOW"`: SlugDeleteWelcomeFlow is the Composio tool slug for Delete Welcome Message Flow.
- `SlugEnableWebhooks` = `"INSTAGRAM_ENABLE_WEBHOOK_SUBSCRIPTIONS"`: SlugEnableWebhooks is the Composio tool slug for Enable Webhook Subscriptions.
- `SlugGetComment` = `"INSTAGRAM_GET_COMMENT"`: SlugGetComment is the Composio tool slug for Get Comment.
- `SlugGetConversation` = `"INSTAGRAM_GET_CONVERSATION"`: SlugGetConversation is the Composio tool slug for Get Conversation.
- `SlugGetMedia` = `"INSTAGRAM_GET_IG_MEDIA"`: SlugGetMedia is the Composio tool slug for Get Instagram Media.
- `SlugGetMediaInsights` = `"INSTAGRAM_GET_IG_MEDIA_INSIGHTS"`: SlugGetMediaInsights is the Composio tool slug for Get IG Media Insights.
- `SlugGetMessage` = `"INSTAGRAM_GET_MESSAGE"`: SlugGetMessage is the Composio tool slug for Get Message.
- `SlugGetMessagingUserProfile` = `"INSTAGRAM_GET_MESSAGING_USER_PROFILE"`: SlugGetMessagingUserProfile is the Composio tool slug for Get Messaging User Profile.
- `SlugGetMessengerProfile` = `"INSTAGRAM_GET_MESSENGER_PROFILE"`: SlugGetMessengerProfile is the Composio tool slug for Get Messenger Profile.
- `SlugGetMultipleNodes` = `"INSTAGRAM_GET_MULTIPLE_NODES"`: SlugGetMultipleNodes is the Composio tool slug for Get Multiple Graph Nodes.
- `SlugGetPostInsights` = `"INSTAGRAM_GET_POST_INSIGHTS"`: SlugGetPostInsights is the Composio tool slug for Get Post Insights (Deprecated).
- `SlugGetPostStatus` = `"INSTAGRAM_GET_POST_STATUS"`: SlugGetPostStatus is the Composio tool slug for Get Post Status (Deprecated).
- `SlugGetPublishingLimit` = `"INSTAGRAM_GET_IG_USER_CONTENT_PUBLISHING_LIMIT"`: SlugGetPublishingLimit is the Composio tool slug for Get IG User Content Publishing Limit.
- `SlugGetUserInfo` = `"INSTAGRAM_GET_USER_INFO"`: SlugGetUserInfo is the Composio tool slug for Get User Info.
- `SlugGetUserInsights` = `"INSTAGRAM_GET_USER_INSIGHTS"`: SlugGetUserInsights is the Composio tool slug for Get User Insights.
- `SlugGetWelcomeFlow` = `"INSTAGRAM_GET_WELCOME_MESSAGE_FLOW"`: SlugGetWelcomeFlow is the Composio tool slug for Get Welcome Message Flow.
- `SlugListCommentReplies` = `"INSTAGRAM_GET_IG_COMMENT_REPLIES"`: SlugListCommentReplies is the Composio tool slug for Get IG Comment Replies.
- `SlugListConversations` = `"INSTAGRAM_LIST_ALL_CONVERSATIONS"`: SlugListConversations is the Composio tool slug for List All Conversations.
- `SlugListLiveMedia` = `"INSTAGRAM_GET_IG_USER_LIVE_MEDIA"`: SlugListLiveMedia is the Composio tool slug for Get IG User Live Media.
- `SlugListMedia` = `"INSTAGRAM_GET_USER_MEDIA"`: SlugListMedia is the Composio tool slug for Get User Media (Deprecated).
- `SlugListMediaChildren` = `"INSTAGRAM_GET_IG_MEDIA_CHILDREN"`: SlugListMediaChildren is the Composio tool slug for Get IG Media Children.
- `SlugListMediaComments` = `"INSTAGRAM_GET_IG_MEDIA_COMMENTS"`: SlugListMediaComments is the Composio tool slug for List Media Comments.
- `SlugListMessages` = `"INSTAGRAM_LIST_ALL_MESSAGES"`: SlugListMessages is the Composio tool slug for List All Messages.
- `SlugListPageConversations` = `"INSTAGRAM_GET_PAGE_CONVERSATIONS"`: SlugListPageConversations is the Composio tool slug for Get Page Conversations.
- `SlugListPostComments` = `"INSTAGRAM_GET_POST_COMMENTS"`: SlugListPostComments is the Composio tool slug for Get Post Comments (Deprecated).
- `SlugListStories` = `"INSTAGRAM_GET_IG_USER_STORIES"`: SlugListStories is the Composio tool slug for Get IG User Stories.
- `SlugListSubscribedApps` = `"INSTAGRAM_LIST_SUBSCRIBED_APPS"`: SlugListSubscribedApps is the Composio tool slug for List Subscribed Apps.
- `SlugListTaggedMedia` = `"INSTAGRAM_GET_IG_USER_TAGS"`: SlugListTaggedMedia is the Composio tool slug for Get IG User Tags.
- `SlugListUserMedia` = `"INSTAGRAM_GET_IG_USER_MEDIA"`: SlugListUserMedia is the Composio tool slug for List User Media.
- `SlugListWelcomeFlows` = `"INSTAGRAM_LIST_WELCOME_MESSAGE_FLOWS"`: SlugListWelcomeFlows is the Composio tool slug for List Welcome Message Flows.
- `SlugMarkSeen` = `"INSTAGRAM_MARK_SEEN"`: SlugMarkSeen is the Composio tool slug for Mark Seen.
- `SlugPublishMedia` = `"INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH"`: SlugPublishMedia is the Composio tool slug for Publish IG User Media.
- `SlugReactToMessage` = `"INSTAGRAM_REACT_TO_MESSAGE"`: SlugReactToMessage is the Composio tool slug for React To Message.
- `SlugReplyToComment` = `"INSTAGRAM_REPLY_TO_COMMENT"`: SlugReplyToComment is the Composio tool slug for Reply To Comment (Deprecated).
- `SlugReplyToMention` = `"INSTAGRAM_POST_IG_USER_MENTIONS"`: SlugReplyToMention is the Composio tool slug for Reply to IG User Mentions.
- `SlugSendAttachment` = `"INSTAGRAM_SEND_ATTACHMENT"`: SlugSendAttachment is the Composio tool slug for Send Attachment.
- `SlugSendButtonTemplate` = `"INSTAGRAM_SEND_BUTTON_TEMPLATE"`: SlugSendButtonTemplate is the Composio tool slug for Send Button Template.
- `SlugSendGenericTemplate` = `"INSTAGRAM_SEND_GENERIC_TEMPLATE"`: SlugSendGenericTemplate is the Composio tool slug for Send Generic Template.
- `SlugSendImage` = `"INSTAGRAM_SEND_IMAGE"`: SlugSendImage is the Composio tool slug for Send Image.
- `SlugSendImages` = `"INSTAGRAM_SEND_IMAGES"`: SlugSendImages is the Composio tool slug for Send Images.
- `SlugSendPrivateReply` = `"INSTAGRAM_SEND_PRIVATE_REPLY"`: SlugSendPrivateReply is the Composio tool slug for Send Private Reply.
- `SlugSendQuickReplies` = `"INSTAGRAM_SEND_QUICK_REPLIES"`: SlugSendQuickReplies is the Composio tool slug for Send Quick Replies.
- `SlugSendSticker` = `"INSTAGRAM_SEND_STICKER"`: SlugSendSticker is the Composio tool slug for Send Sticker.
- `SlugSendTextMessage` = `"INSTAGRAM_SEND_TEXT_MESSAGE"`: SlugSendTextMessage is the Composio tool slug for Send Text Message.
- `SlugSetCommentHidden` = `"INSTAGRAM_SET_COMMENT_HIDDEN"`: SlugSetCommentHidden is the Composio tool slug for Set Comment Hidden.
- `SlugSetCommentsEnabled` = `"INSTAGRAM_SET_MEDIA_COMMENT_ENABLED"`: SlugSetCommentsEnabled is the Composio tool slug for Set Media Comment Availability.
- `SlugSetPersistentMenu` = `"INSTAGRAM_SET_PERSISTENT_MENU"`: SlugSetPersistentMenu is the Composio tool slug for Set Persistent Menu.
- `SlugSetTypingIndicator` = `"INSTAGRAM_SET_TYPING_INDICATOR"`: SlugSetTypingIndicator is the Composio tool slug for Set Typing Indicator.
- `SlugSharePostInMessage` = `"INSTAGRAM_SHARE_POST_IN_MESSAGE"`: SlugSharePostInMessage is the Composio tool slug for Share Post In Message.
- `SlugUpdateMessengerProfile` = `"INSTAGRAM_UPDATE_MESSENGER_PROFILE"`: SlugUpdateMessengerProfile is the Composio tool slug for Update Messenger Profile.
- `SlugUpdateWelcomeFlow` = `"INSTAGRAM_UPDATE_WELCOME_MESSAGE_FLOW"`: SlugUpdateWelcomeFlow is the Composio tool slug for Update Welcome Message Flow.
- `SlugUploadAttachment` = `"INSTAGRAM_UPLOAD_MESSAGE_ATTACHMENT"`: SlugUploadAttachment is the Composio tool slug for Upload Message Attachment.
- `StatusError` = `"ERROR"`: StatusError indicates media processing failed on Meta's servers.
- `StatusExpired` = `"EXPIRED"`: StatusExpired indicates the container expired before publication.
- `StatusFinished` = `"FINISHED"`: StatusFinished indicates the media container finished processing and is
- `StatusInProgress` = `"IN_PROGRESS"`: StatusInProgress indicates Meta is still processing the media container.
- `StatusPublished` = `"PUBLISHED"`: StatusPublished indicates the container was already published.
- `Version` = `"0.2.1"`: Version is the semantic version of the instagram-composio-sdk-go module.

### Variáveis e Erros

- `ErrMediaNotReady`: ErrMediaNotReady is returned by multi-step publishing helpers when a media
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when an Instagram tool
- `ErrPublishResultUncertain`: ErrPublishResultUncertain is returned when the publish call succeeded

### Tipos

#### `type CarouselItem` (struct)

```go
type CarouselItem struct {
	// ImageURL is the public image URL for a photo slide.
	ImageURL string
	// VideoURL is the public video URL for a video slide.
	VideoURL string
	// AltText is optional accessibility alt text (images only, up to 1,000 chars).
	AltText string
}
```

CarouselItem defines one child slide in [PublishCarouselRequest].

**Campos:**

- `ImageURL` (`string`): ImageURL is the public image URL for a photo slide.
- `VideoURL` (`string`): VideoURL is the public video URL for a video slide.
- `AltText` (`string`): AltText is optional accessibility alt text (images only, up to 1,000 chars).

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Instagram toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
	// pollInterval is the delay between media status checks.
	pollInterval time.Duration
	// maxPollAttempts is the maximum number of status checks per container.
	maxPollAttempts int
}
```

Client executes typed Instagram toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed Instagram [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates the underlying Composio connection via
[composio.NewClientFromEnv] (using COMPOSIO_API_KEY and optional
COMPOSIO_BASE_URL / COMPOSIO_TIMEOUT) and constructs an Instagram [Client].

It also reads optional Instagram defaults from
COMPOSIO_INSTAGRAM_CONNECTED_ACCOUNT_ID, COMPOSIO_INSTAGRAM_USER_ID, and
COMPOSIO_INSTAGRAM_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) CreateCarousel(ctx context.Context, in CreateCarouselParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCarouselParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateCarousel executes INSTAGRAM_CREATE_CAROUSEL_CONTAINER (Create Carousel Container).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateComment executes INSTAGRAM_POST_IG_MEDIA_COMMENTS (Post IG Media Comments).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateCommentReply(ctx context.Context, in CreateCommentReplyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCommentReplyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateCommentReply executes INSTAGRAM_POST_IG_COMMENT_REPLIES (Post IG Comment Replies).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateMedia(ctx context.Context, in CreateMediaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateMediaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateMedia executes INSTAGRAM_POST_IG_USER_MEDIA (Post IG User Media).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateMediaContainer(ctx context.Context, in CreateMediaContainerParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateMediaContainerParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateMediaContainer executes INSTAGRAM_CREATE_MEDIA_CONTAINER (Create Media Container (Deprecated)).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) CreatePost(ctx context.Context, in CreatePostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePost executes INSTAGRAM_CREATE_POST (Create Post (Deprecated)).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) CreateWelcomeFlow(ctx context.Context, in CreateWelcomeFlowParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateWelcomeFlowParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateWelcomeFlow executes INSTAGRAM_CREATE_WELCOME_MESSAGE_FLOW (Create Welcome Message Flow).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteComment executes INSTAGRAM_DELETE_COMMENT (Delete Comment).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteMessengerProfile(ctx context.Context, in DeleteMessengerProfileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteMessengerProfileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteMessengerProfile executes INSTAGRAM_DELETE_MESSENGER_PROFILE (Delete Messenger Profile).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteWelcomeFlow(ctx context.Context, in DeleteWelcomeFlowParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteWelcomeFlowParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteWelcomeFlow executes INSTAGRAM_DELETE_WELCOME_MESSAGE_FLOW (Delete Welcome Message Flow).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) EnableWebhooks(ctx context.Context, in EnableWebhooksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EnableWebhooksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EnableWebhooks executes INSTAGRAM_ENABLE_WEBHOOK_SUBSCRIPTIONS (Enable Webhook Subscriptions).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) GetComment(ctx context.Context, in GetCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetComment executes INSTAGRAM_GET_COMMENT (Get Comment).

```go
func (c *Client) GetConversation(ctx context.Context, in GetConversationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetConversationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetConversation executes INSTAGRAM_GET_CONVERSATION (Get Conversation).

```go
func (c *Client) GetMedia(ctx context.Context, in GetMediaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMediaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMedia executes INSTAGRAM_GET_IG_MEDIA (Get Instagram Media).

```go
func (c *Client) GetMediaInsights(ctx context.Context, in GetMediaInsightsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMediaInsightsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMediaInsights executes INSTAGRAM_GET_IG_MEDIA_INSIGHTS (Get IG Media Insights).

```go
func (c *Client) GetMessage(ctx context.Context, in GetMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMessage executes INSTAGRAM_GET_MESSAGE (Get Message).

```go
func (c *Client) GetMessagingUserProfile(ctx context.Context, in GetMessagingUserProfileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMessagingUserProfileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMessagingUserProfile executes INSTAGRAM_GET_MESSAGING_USER_PROFILE (Get Messaging User Profile).

```go
func (c *Client) GetMessengerProfile(ctx context.Context, in GetMessengerProfileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMessengerProfileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMessengerProfile executes INSTAGRAM_GET_MESSENGER_PROFILE (Get Messenger Profile).

```go
func (c *Client) GetMultipleNodes(ctx context.Context, in GetMultipleNodesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMultipleNodesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMultipleNodes executes INSTAGRAM_GET_MULTIPLE_NODES (Get Multiple Graph Nodes).

```go
func (c *Client) GetPostInsights(ctx context.Context, in GetPostInsightsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPostInsightsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPostInsights executes INSTAGRAM_GET_POST_INSIGHTS (Get Post Insights (Deprecated)).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) GetPostStatus(ctx context.Context, in GetPostStatusParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPostStatusParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPostStatus executes INSTAGRAM_GET_POST_STATUS (Get Post Status (Deprecated)).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) GetPublishingLimit(ctx context.Context, in GetPublishingLimitParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPublishingLimitParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPublishingLimit executes INSTAGRAM_GET_IG_USER_CONTENT_PUBLISHING_LIMIT (Get IG User Content Publishing Limit).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) GetUserInfo(ctx context.Context, in GetUserInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUserInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUserInfo executes INSTAGRAM_GET_USER_INFO (Get User Info).

```go
func (c *Client) GetUserInsights(ctx context.Context, in GetUserInsightsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUserInsightsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUserInsights executes INSTAGRAM_GET_USER_INSIGHTS (Get User Insights).

```go
func (c *Client) GetWelcomeFlow(ctx context.Context, in GetWelcomeFlowParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetWelcomeFlowParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetWelcomeFlow executes INSTAGRAM_GET_WELCOME_MESSAGE_FLOW (Get Welcome Message Flow).

```go
func (c *Client) ListCommentReplies(ctx context.Context, in ListCommentRepliesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCommentRepliesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCommentReplies executes INSTAGRAM_GET_IG_COMMENT_REPLIES (Get IG Comment Replies).

```go
func (c *Client) ListConversations(ctx context.Context, in ListConversationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListConversationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListConversations executes INSTAGRAM_LIST_ALL_CONVERSATIONS (List All Conversations).

```go
func (c *Client) ListLiveMedia(ctx context.Context, in ListLiveMediaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListLiveMediaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListLiveMedia executes INSTAGRAM_GET_IG_USER_LIVE_MEDIA (Get IG User Live Media).

```go
func (c *Client) ListMedia(ctx context.Context, in ListMediaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMediaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMedia executes INSTAGRAM_GET_USER_MEDIA (Get User Media (Deprecated)).

Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) ListMediaChildren(ctx context.Context, in ListMediaChildrenParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMediaChildrenParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMediaChildren executes INSTAGRAM_GET_IG_MEDIA_CHILDREN (Get IG Media Children).

```go
func (c *Client) ListMediaComments(ctx context.Context, in ListMediaCommentsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMediaCommentsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMediaComments executes INSTAGRAM_GET_IG_MEDIA_COMMENTS (List Media Comments).

Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) ListMessages(ctx context.Context, in ListMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMessages executes INSTAGRAM_LIST_ALL_MESSAGES (List All Messages).

```go
func (c *Client) ListPageConversations(ctx context.Context, in ListPageConversationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageConversationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageConversations executes INSTAGRAM_GET_PAGE_CONVERSATIONS (Get Page Conversations).

```go
func (c *Client) ListPostComments(ctx context.Context, in ListPostCommentsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPostCommentsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPostComments executes INSTAGRAM_GET_POST_COMMENTS (Get Post Comments (Deprecated)).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) ListStories(ctx context.Context, in ListStoriesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListStoriesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListStories executes INSTAGRAM_GET_IG_USER_STORIES (Get IG User Stories).

```go
func (c *Client) ListSubscribedApps(ctx context.Context, in ListSubscribedAppsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListSubscribedAppsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListSubscribedApps executes INSTAGRAM_LIST_SUBSCRIBED_APPS (List Subscribed Apps).

```go
func (c *Client) ListTaggedMedia(ctx context.Context, in ListTaggedMediaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListTaggedMediaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListTaggedMedia executes INSTAGRAM_GET_IG_USER_TAGS (Get IG User Tags).

```go
func (c *Client) ListUserMedia(ctx context.Context, in ListUserMediaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListUserMediaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListUserMedia executes INSTAGRAM_GET_IG_USER_MEDIA (List User Media).

Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) ListWelcomeFlows(ctx context.Context, in ListWelcomeFlowsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListWelcomeFlowsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListWelcomeFlows executes INSTAGRAM_LIST_WELCOME_MESSAGE_FLOWS (List Welcome Message Flows).

```go
func (c *Client) MarkSeen(ctx context.Context, in MarkSeenParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MarkSeenParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MarkSeen executes INSTAGRAM_MARK_SEEN (Mark Seen).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) PublishCarousel(ctx context.Context, req PublishCarouselRequest) (PublishCarouselResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req PublishCarouselRequest`
- **Retornos:** `PublishCarouselResult`, `error`

PublishCarousel creates 2 to 20 child containers, waits until each reaches
FINISHED, creates the parent carousel container via
INSTAGRAM_CREATE_CAROUSEL_CONTAINER, waits until it reaches FINISHED, and
publishes via INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH.

If any step fails, PublishCarousel returns all container IDs created up to
that point in [PublishCarouselResult] and never publishes unless every
container reaches FINISHED. It never retries publication automatically; on
[composio.ErrWriteResponseUnreadable] or [ErrPublishResultUncertain], check
the account before retrying.

```go
func (c *Client) PublishMedia(ctx context.Context, in PublishMediaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PublishMediaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PublishMedia executes INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH (Publish IG User Media).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) PublishPhoto(ctx context.Context, req PublishPhotoRequest) (PublishPhotoResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req PublishPhotoRequest`
- **Retornos:** `PublishPhotoResult`, `error`

PublishPhoto creates an image container via INSTAGRAM_POST_IG_USER_MEDIA,
always polls INSTAGRAM_GET_POST_STATUS until status reaches FINISHED, and
publishes via INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH.

If any step fails, PublishPhoto returns the [PublishPhotoResult] containing
any ContainerID already created alongside the error. It never retries
publication automatically, never publishes unless the container reaches
FINISHED, and returns [ErrPublishResultUncertain] if publication succeeds
without returning a media ID. If it returns
[composio.ErrWriteResponseUnreadable] or [ErrPublishResultUncertain], check
the account before retrying.

```go
func (c *Client) PublishVideo(ctx context.Context, req PublishVideoRequest) (PublishVideoResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req PublishVideoRequest`
- **Retornos:** `PublishVideoResult`, `error`

PublishVideo creates a video/Reel container via INSTAGRAM_POST_IG_USER_MEDIA,
polls INSTAGRAM_GET_POST_STATUS until status reaches FINISHED, and publishes
via INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH.

PublishVideo never calls publish unless the container reaches FINISHED. If
polling or publishing fails, it returns the [PublishVideoResult] containing
the created ContainerID and last observed Status. It never retries
publication automatically; on [composio.ErrWriteResponseUnreadable] or
[ErrPublishResultUncertain], check the account before retrying.

```go
func (c *Client) ReactToMessage(ctx context.Context, in ReactToMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReactToMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReactToMessage executes INSTAGRAM_REACT_TO_MESSAGE (React To Message).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ReplyToComment(ctx context.Context, in ReplyToCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReplyToCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReplyToComment executes INSTAGRAM_REPLY_TO_COMMENT (Reply To Comment (Deprecated)).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) ReplyToMention(ctx context.Context, in ReplyToMentionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReplyToMentionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReplyToMention executes INSTAGRAM_POST_IG_USER_MENTIONS (Reply to IG User Mentions).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SendAttachment(ctx context.Context, in SendAttachmentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendAttachmentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendAttachment executes INSTAGRAM_SEND_ATTACHMENT (Send Attachment).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SendButtonTemplate(ctx context.Context, in SendButtonTemplateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendButtonTemplateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendButtonTemplate executes INSTAGRAM_SEND_BUTTON_TEMPLATE (Send Button Template).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SendGenericTemplate(ctx context.Context, in SendGenericTemplateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendGenericTemplateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendGenericTemplate executes INSTAGRAM_SEND_GENERIC_TEMPLATE (Send Generic Template).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SendImage(ctx context.Context, in SendImageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendImageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendImage executes INSTAGRAM_SEND_IMAGE (Send Image).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SendImages(ctx context.Context, in SendImagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendImagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendImages executes INSTAGRAM_SEND_IMAGES (Send Images).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SendPrivateReply(ctx context.Context, in SendPrivateReplyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendPrivateReplyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendPrivateReply executes INSTAGRAM_SEND_PRIVATE_REPLY (Send Private Reply).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SendQuickReplies(ctx context.Context, in SendQuickRepliesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendQuickRepliesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendQuickReplies executes INSTAGRAM_SEND_QUICK_REPLIES (Send Quick Replies).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SendSticker(ctx context.Context, in SendStickerParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendStickerParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendSticker executes INSTAGRAM_SEND_STICKER (Send Sticker).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SendTextMessage(ctx context.Context, in SendTextMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendTextMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendTextMessage executes INSTAGRAM_SEND_TEXT_MESSAGE (Send Text Message).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetCommentHidden(ctx context.Context, in SetCommentHiddenParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetCommentHiddenParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetCommentHidden executes INSTAGRAM_SET_COMMENT_HIDDEN (Set Comment Hidden).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetCommentsEnabled(ctx context.Context, in SetCommentsEnabledParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetCommentsEnabledParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetCommentsEnabled executes INSTAGRAM_SET_MEDIA_COMMENT_ENABLED (Set Media Comment Availability).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetPersistentMenu(ctx context.Context, in SetPersistentMenuParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetPersistentMenuParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetPersistentMenu executes INSTAGRAM_SET_PERSISTENT_MENU (Set Persistent Menu).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetTypingIndicator(ctx context.Context, in SetTypingIndicatorParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetTypingIndicatorParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetTypingIndicator executes INSTAGRAM_SET_TYPING_INDICATOR (Set Typing Indicator).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SharePostInMessage(ctx context.Context, in SharePostInMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SharePostInMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SharePostInMessage executes INSTAGRAM_SHARE_POST_IN_MESSAGE (Share Post In Message).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateMessengerProfile(ctx context.Context, in UpdateMessengerProfileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateMessengerProfileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateMessengerProfile executes INSTAGRAM_UPDATE_MESSENGER_PROFILE (Update Messenger Profile).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateWelcomeFlow(ctx context.Context, in UpdateWelcomeFlowParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateWelcomeFlowParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateWelcomeFlow executes INSTAGRAM_UPDATE_WELCOME_MESSAGE_FLOW (Update Welcome Message Flow).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadAttachment(ctx context.Context, in UploadAttachmentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadAttachmentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadAttachment executes INSTAGRAM_UPLOAD_MESSAGE_ATTACHMENT (Upload Message Attachment).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned Instagram toolkit version.

#### `type CreateCarouselParams` (struct)

```go
type CreateCarouselParams struct {
	// Caption: Caption for the carousel post (maximum 2,200 characters) Maximum 30 hashtags.
	Caption string `json:"caption,omitzero"`
	// Children: List of child creation_ids (image/video items).
	Children []string `json:"children,omitzero"`
	// IGUserID: Instagram Business Account ID Must be a Business or Creator account; personal accounts are rejected.
	IGUserID string `json:"ig_user_id"`
	// LocationID: Facebook Page ID of a location to tag on the carousel.
	LocationID string `json:"location_id,omitzero"`
	// TrialParams: Trial publishing settings accepted by Instagram.
	TrialParams json.RawMessage `json:"trial_params,omitzero"`
	// Collaborators: Up to 3 Instagram usernames to invite as collaborators.
	Collaborators []json.RawMessage `json:"collaborators,omitzero"`
	// ShareToFeed: Retained for compatibility but ignored because Instagram does not accept share_to_feed on carousel containers.
	ShareToFeed *bool `json:"share_to_feed,omitzero"`
	// IsAiGenerated: Whether this carousel was generated with AI.
	IsAiGenerated *bool `json:"is_ai_generated,omitzero"`
	// ChildImageURLs: List of image URLs to include as carousel children.
	ChildImageURLs []json.RawMessage `json:"child_image_urls,omitzero"`
	// ChildVideoURLs: List of video URLs to include as carousel children.
	ChildVideoURLs []json.RawMessage `json:"child_video_urls,omitzero"`
	// ChildImageFiles: List of local image files to include as carousel children.
	ChildImageFiles []json.RawMessage `json:"child_image_files,omitzero"`
	// ChildVideoFiles: List of local video files to include as carousel children.
	ChildVideoFiles []json.RawMessage `json:"child_video_files,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

CreateCarouselParams holds input parameters for [Client.CreateCarousel] (INSTAGRAM_CREATE_CAROUSEL_CONTAINER).

**Campos:**

- `Caption` (`string`) — tag ``json:"caption,omitzero"``: Caption: Caption for the carousel post (maximum 2,200 characters) Maximum 30 hashtags.
- `Children` (`[]string`) — tag ``json:"children,omitzero"``: Children: List of child creation_ids (image/video items).
- `IGUserID` (`string`) — tag ``json:"ig_user_id"``: IGUserID: Instagram Business Account ID Must be a Business or Creator account; personal accounts are rejected.
- `LocationID` (`string`) — tag ``json:"location_id,omitzero"``: LocationID: Facebook Page ID of a location to tag on the carousel.
- `TrialParams` (`json.RawMessage`) — tag ``json:"trial_params,omitzero"``: TrialParams: Trial publishing settings accepted by Instagram.
- `Collaborators` (`[]json.RawMessage`) — tag ``json:"collaborators,omitzero"``: Collaborators: Up to 3 Instagram usernames to invite as collaborators.
- `ShareToFeed` (`*bool`) — tag ``json:"share_to_feed,omitzero"``: ShareToFeed: Retained for compatibility but ignored because Instagram does not accept share_to_feed on carousel containers.
- `IsAiGenerated` (`*bool`) — tag ``json:"is_ai_generated,omitzero"``: IsAiGenerated: Whether this carousel was generated with AI.
- `ChildImageURLs` (`[]json.RawMessage`) — tag ``json:"child_image_urls,omitzero"``: ChildImageURLs: List of image URLs to include as carousel children.
- `ChildVideoURLs` (`[]json.RawMessage`) — tag ``json:"child_video_urls,omitzero"``: ChildVideoURLs: List of video URLs to include as carousel children.
- `ChildImageFiles` (`[]json.RawMessage`) — tag ``json:"child_image_files,omitzero"``: ChildImageFiles: List of local image files to include as carousel children.
- `ChildVideoFiles` (`[]json.RawMessage`) — tag ``json:"child_video_files,omitzero"``: ChildVideoFiles: List of local video files to include as carousel children.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type CreateCommentParams` (struct)

```go
type CreateCommentParams struct {
	// Message: The text content of the comment to be posted on the media object.
	Message string `json:"message"`
	// IGMediaID: The unique identifier of the Instagram media object where the comment will be posted.
	IGMediaID string `json:"ig_media_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

CreateCommentParams holds input parameters for [Client.CreateComment] (INSTAGRAM_POST_IG_MEDIA_COMMENTS).

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message: The text content of the comment to be posted on the media object.
- `IGMediaID` (`string`) — tag ``json:"ig_media_id"``: IGMediaID: The unique identifier of the Instagram media object where the comment will be posted.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type CreateCommentReplyParams` (struct)

```go
type CreateCommentReplyParams struct {
	// Message: The text content of the reply to be posted.
	Message string `json:"message"`
	// IGCommentID: The unique identifier of the Instagram comment to which you want to reply.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

CreateCommentReplyParams holds input parameters for [Client.CreateCommentReply] (INSTAGRAM_POST_IG_COMMENT_REPLIES).

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message: The text content of the reply to be posted.
- `IGCommentID` (`string`) — tag ``json:"ig_comment_id"``: IGCommentID: The unique identifier of the Instagram comment to which you want to reply.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type CreateMediaContainerParams` (struct)

```go
type CreateMediaContainerParams struct {
	// Caption: Post caption text.
	Caption string `json:"caption,omitzero"`
	// AltText: Custom accessibility alt text for a single image or an image carousel child.
	AltText string `json:"alt_text,omitzero"`
	// CoverURL: Cover image URL for videos/Reels.
	CoverURL string `json:"cover_url,omitzero"`
	// ImageURL: Public URL of the image.
	ImageURL string `json:"image_url,omitzero"`
	// UserTags: Array of user tag objects for tagging public Instagram accounts.
	UserTags []json.RawMessage `json:"user_tags,omitzero"`
	// VideoURL: Public URL of the video.
	VideoURL string `json:"video_url,omitzero"`
	// AudioName: For Reels, the custom name for the audio track.
	AudioName string `json:"audio_name,omitzero"`
	// IGUserID: Instagram Business Account ID (numeric string like '17841400008460056').
	IGUserID string `json:"ig_user_id,omitzero"`
	// ImageFile: Image file to upload to a temporary public URL for Instagram to fetch.
	ImageFile json.RawMessage `json:"image_file,omitzero"`
	// MediaType: Media type for the container, such as IMAGE, VIDEO, REELS, STORIES, or CAROUSEL.
	MediaType string `json:"media_type,omitzero"`
	// VideoFile: Video file to upload to a temporary public URL for Instagram to fetch.
	VideoFile json.RawMessage `json:"video_file,omitzero"`
	// LocationID: Facebook Page ID of a location to tag.
	LocationID string `json:"location_id,omitzero"`
	// ContentType: Content format to publish, such as photo, video, reel, or story.
	ContentType string `json:"content_type,omitzero"`
	// ThumbOffset: For videos/Reels - millisecond offset used to capture the cover thumbnail frame.
	ThumbOffset *int64 `json:"thumb_offset,omitzero"`
	// TrialParams: Trial Reel settings accepted by Instagram, such as the graduation strategy.
	TrialParams json.RawMessage `json:"trial_params,omitzero"`
	// Collaborators: Up to 3 Instagram usernames to invite as collaborators.
	Collaborators []json.RawMessage `json:"collaborators,omitzero"`
	// ShareToFeed: For Reels - whether to also show the Reel in the main feed.
	ShareToFeed *bool `json:"share_to_feed,omitzero"`
	// IsAiGenerated: Whether this media was generated with AI.
	IsAiGenerated *bool `json:"is_ai_generated,omitzero"`
	// IsCarouselItem: Legacy parameter to mark media as a carousel item.
	IsCarouselItem *bool `json:"is_carousel_item,omitzero"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

CreateMediaContainerParams holds input parameters for [Client.CreateMediaContainer] (INSTAGRAM_CREATE_MEDIA_CONTAINER).

**Campos:**

- `Caption` (`string`) — tag ``json:"caption,omitzero"``: Caption: Post caption text.
- `AltText` (`string`) — tag ``json:"alt_text,omitzero"``: AltText: Custom accessibility alt text for a single image or an image carousel child.
- `CoverURL` (`string`) — tag ``json:"cover_url,omitzero"``: CoverURL: Cover image URL for videos/Reels.
- `ImageURL` (`string`) — tag ``json:"image_url,omitzero"``: ImageURL: Public URL of the image.
- `UserTags` (`[]json.RawMessage`) — tag ``json:"user_tags,omitzero"``: UserTags: Array of user tag objects for tagging public Instagram accounts.
- `VideoURL` (`string`) — tag ``json:"video_url,omitzero"``: VideoURL: Public URL of the video.
- `AudioName` (`string`) — tag ``json:"audio_name,omitzero"``: AudioName: For Reels, the custom name for the audio track.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram Business Account ID (numeric string like '17841400008460056').
- `ImageFile` (`json.RawMessage`) — tag ``json:"image_file,omitzero"``: ImageFile: Image file to upload to a temporary public URL for Instagram to fetch.
- `MediaType` (`string`) — tag ``json:"media_type,omitzero"``: MediaType: Media type for the container, such as IMAGE, VIDEO, REELS, STORIES, or CAROUSEL.
- `VideoFile` (`json.RawMessage`) — tag ``json:"video_file,omitzero"``: VideoFile: Video file to upload to a temporary public URL for Instagram to fetch.
- `LocationID` (`string`) — tag ``json:"location_id,omitzero"``: LocationID: Facebook Page ID of a location to tag.
- `ContentType` (`string`) — tag ``json:"content_type,omitzero"``: ContentType: Content format to publish, such as photo, video, reel, or story.
- `ThumbOffset` (`*int64`) — tag ``json:"thumb_offset,omitzero"``: ThumbOffset: For videos/Reels - millisecond offset used to capture the cover thumbnail frame.
- `TrialParams` (`json.RawMessage`) — tag ``json:"trial_params,omitzero"``: TrialParams: Trial Reel settings accepted by Instagram, such as the graduation strategy.
- `Collaborators` (`[]json.RawMessage`) — tag ``json:"collaborators,omitzero"``: Collaborators: Up to 3 Instagram usernames to invite as collaborators.
- `ShareToFeed` (`*bool`) — tag ``json:"share_to_feed,omitzero"``: ShareToFeed: For Reels - whether to also show the Reel in the main feed.
- `IsAiGenerated` (`*bool`) — tag ``json:"is_ai_generated,omitzero"``: IsAiGenerated: Whether this media was generated with AI.
- `IsCarouselItem` (`*bool`) — tag ``json:"is_carousel_item,omitzero"``: IsCarouselItem: Legacy parameter to mark media as a carousel item.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Facebook Graph API version to use for the request.

#### `type CreateMediaParams` (struct)

```go
type CreateMediaParams struct {
	// Caption: Caption text for the post.
	Caption string `json:"caption,omitzero"`
	// AltText: Custom accessibility alt text for a single image or an image carousel child.
	AltText string `json:"alt_text,omitzero"`
	// Children: For carousel posts - array of container IDs (2-20 items) from previously created media containers.
	Children []string `json:"children,omitzero"`
	// CoverURL: For Reels - MUST be a valid HTTP/HTTPS URL pointing to a custom cover image that Meta can fetch.
	CoverURL string `json:"cover_url,omitzero"`
	// ImageURL: MUST be a valid HTTP/HTTPS URL pointing to a JPEG image file that Meta can fetch.
	ImageURL string `json:"image_url,omitzero"`
	// UserTags: Array of user tag objects for tagging public Instagram accounts.
	UserTags []json.RawMessage `json:"user_tags,omitzero"`
	// VideoURL: MUST be a valid HTTP/HTTPS URL pointing to a video or Reel MP4 file that Meta can fetch.
	VideoURL string `json:"video_url,omitzero"`
	// AudioName: For Reels - custom name for the audio track (default: 'Original Audio').
	AudioName string `json:"audio_name,omitzero"`
	// IGUserID: The unique identifier of the Instagram Business account (IG User ID) to create media for.
	IGUserID string `json:"ig_user_id"`
	// ImageFile: Image file to upload.
	ImageFile json.RawMessage `json:"image_file,omitzero"`
	// MediaType: Media type for the container, such as IMAGE, VIDEO, REELS, STORIES, or CAROUSEL.
	MediaType string `json:"media_type,omitzero"`
	// VideoFile: Video file to upload.
	VideoFile json.RawMessage `json:"video_file,omitzero"`
	// LocationID: Facebook Page ID of a location to tag.
	LocationID string `json:"location_id,omitzero"`
	// ThumbOffset: For videos/Reels - millisecond offset for thumbnail frame (default: 0).
	ThumbOffset *int64 `json:"thumb_offset,omitzero"`
	// TrialParams: Trial Reel settings accepted by Instagram, such as the graduation strategy.
	TrialParams json.RawMessage `json:"trial_params,omitzero"`
	// Collaborators: Up to 3 Instagram usernames to invite as collaborators.
	Collaborators []json.RawMessage `json:"collaborators,omitzero"`
	// ShareToFeed: For Reels - whether to share to both Feed and Reels tabs.
	ShareToFeed *bool `json:"share_to_feed,omitzero"`
	// IsAiGenerated: Whether this media was generated with AI.
	IsAiGenerated *bool `json:"is_ai_generated,omitzero"`
	// IsCarouselItem: Indicates this container is part of a carousel.
	IsCarouselItem *bool `json:"is_carousel_item,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

CreateMediaParams holds input parameters for [Client.CreateMedia] (INSTAGRAM_POST_IG_USER_MEDIA).

**Campos:**

- `Caption` (`string`) — tag ``json:"caption,omitzero"``: Caption: Caption text for the post.
- `AltText` (`string`) — tag ``json:"alt_text,omitzero"``: AltText: Custom accessibility alt text for a single image or an image carousel child.
- `Children` (`[]string`) — tag ``json:"children,omitzero"``: Children: For carousel posts - array of container IDs (2-20 items) from previously created media containers.
- `CoverURL` (`string`) — tag ``json:"cover_url,omitzero"``: CoverURL: For Reels - MUST be a valid HTTP/HTTPS URL pointing to a custom cover image that Meta can fetch.
- `ImageURL` (`string`) — tag ``json:"image_url,omitzero"``: ImageURL: MUST be a valid HTTP/HTTPS URL pointing to a JPEG image file that Meta can fetch.
- `UserTags` (`[]json.RawMessage`) — tag ``json:"user_tags,omitzero"``: UserTags: Array of user tag objects for tagging public Instagram accounts.
- `VideoURL` (`string`) — tag ``json:"video_url,omitzero"``: VideoURL: MUST be a valid HTTP/HTTPS URL pointing to a video or Reel MP4 file that Meta can fetch.
- `AudioName` (`string`) — tag ``json:"audio_name,omitzero"``: AudioName: For Reels - custom name for the audio track (default: 'Original Audio').
- `IGUserID` (`string`) — tag ``json:"ig_user_id"``: IGUserID: The unique identifier of the Instagram Business account (IG User ID) to create media for.
- `ImageFile` (`json.RawMessage`) — tag ``json:"image_file,omitzero"``: ImageFile: Image file to upload.
- `MediaType` (`string`) — tag ``json:"media_type,omitzero"``: MediaType: Media type for the container, such as IMAGE, VIDEO, REELS, STORIES, or CAROUSEL.
- `VideoFile` (`json.RawMessage`) — tag ``json:"video_file,omitzero"``: VideoFile: Video file to upload.
- `LocationID` (`string`) — tag ``json:"location_id,omitzero"``: LocationID: Facebook Page ID of a location to tag.
- `ThumbOffset` (`*int64`) — tag ``json:"thumb_offset,omitzero"``: ThumbOffset: For videos/Reels - millisecond offset for thumbnail frame (default: 0).
- `TrialParams` (`json.RawMessage`) — tag ``json:"trial_params,omitzero"``: TrialParams: Trial Reel settings accepted by Instagram, such as the graduation strategy.
- `Collaborators` (`[]json.RawMessage`) — tag ``json:"collaborators,omitzero"``: Collaborators: Up to 3 Instagram usernames to invite as collaborators.
- `ShareToFeed` (`*bool`) — tag ``json:"share_to_feed,omitzero"``: ShareToFeed: For Reels - whether to share to both Feed and Reels tabs.
- `IsAiGenerated` (`*bool`) — tag ``json:"is_ai_generated,omitzero"``: IsAiGenerated: Whether this media was generated with AI.
- `IsCarouselItem` (`*bool`) — tag ``json:"is_carousel_item,omitzero"``: IsCarouselItem: Indicates this container is part of a carousel.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type CreatePostParams` (struct)

```go
type CreatePostParams struct {
	// IGUserID: Instagram Business Account ID.
	IGUserID string `json:"ig_user_id"`
	// CreationID: The media container ID returned in the 'id' field from INSTAGRAM_CREATE_MEDIA_CONTAINER or INSTAGRAM_CREATE_CAROUSEL_CONTAINER.
	CreationID string `json:"creation_id"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

CreatePostParams holds input parameters for [Client.CreatePost] (INSTAGRAM_CREATE_POST).

**Campos:**

- `IGUserID` (`string`) — tag ``json:"ig_user_id"``: IGUserID: Instagram Business Account ID.
- `CreationID` (`string`) — tag ``json:"creation_id"``: CreationID: The media container ID returned in the 'id' field from INSTAGRAM_CREATE_MEDIA_CONTAINER or INSTAGRAM_CREATE_CAROUSEL_CONTAINER.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Facebook Graph API version to use for the request.

#### `type CreateWelcomeFlowParams` (struct)

```go
type CreateWelcomeFlowParams struct {
	// Name: Name of the welcome message flow.
	Name string `json:"name"`
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// EligiblePlatforms: Platforms where the flow can be used.
	EligiblePlatforms []json.RawMessage `json:"eligible_platforms,omitzero"`
	// WelcomeMessageFlow: Ordered welcome message steps.
	WelcomeMessageFlow []json.RawMessage `json:"welcome_message_flow"`
}
```

CreateWelcomeFlowParams holds input parameters for [Client.CreateWelcomeFlow] (INSTAGRAM_CREATE_WELCOME_MESSAGE_FLOW).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the welcome message flow.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.
- `EligiblePlatforms` (`[]json.RawMessage`) — tag ``json:"eligible_platforms,omitzero"``: EligiblePlatforms: Platforms where the flow can be used.
- `WelcomeMessageFlow` (`[]json.RawMessage`) — tag ``json:"welcome_message_flow"``: WelcomeMessageFlow: Ordered welcome message steps.

#### `type DeleteCommentParams` (struct)

```go
type DeleteCommentParams struct {
	// IGCommentID: The unique identifier of the Instagram comment to delete.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

DeleteCommentParams holds input parameters for [Client.DeleteComment] (INSTAGRAM_DELETE_COMMENT).

**Campos:**

- `IGCommentID` (`string`) — tag ``json:"ig_comment_id"``: IGCommentID: The unique identifier of the Instagram comment to delete.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type DeleteMessengerProfileParams` (struct)

```go
type DeleteMessengerProfileParams struct {
	// Fields: Array of Instagram messenger profile properties to delete.
	Fields []string `json:"fields"`
	// IGUserID: Instagram Business Account ID whose messenger profile settings will be deleted.
	IGUserID string `json:"ig_user_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

DeleteMessengerProfileParams holds input parameters for [Client.DeleteMessengerProfile] (INSTAGRAM_DELETE_MESSENGER_PROFILE).

**Campos:**

- `Fields` (`[]string`) — tag ``json:"fields"``: Fields: Array of Instagram messenger profile properties to delete.
- `IGUserID` (`string`) — tag ``json:"ig_user_id"``: IGUserID: Instagram Business Account ID whose messenger profile settings will be deleted.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type DeleteWelcomeFlowParams` (struct)

```go
type DeleteWelcomeFlowParams struct {
	// FlowID: Welcome message flow ID.
	FlowID string `json:"flow_id"`
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

DeleteWelcomeFlowParams holds input parameters for [Client.DeleteWelcomeFlow] (INSTAGRAM_DELETE_WELCOME_MESSAGE_FLOW).

**Campos:**

- `FlowID` (`string`) — tag ``json:"flow_id"``: FlowID: Welcome message flow ID.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type EnableWebhooksParams` (struct)

```go
type EnableWebhooksParams struct {
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// SubscribedFields: Unique Instagram Login webhook fields to enable for account delivery.
	SubscribedFields []json.RawMessage `json:"subscribed_fields"`
}
```

EnableWebhooksParams holds input parameters for [Client.EnableWebhooks] (INSTAGRAM_ENABLE_WEBHOOK_SUBSCRIPTIONS).

**Campos:**

- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.
- `SubscribedFields` (`[]json.RawMessage`) — tag ``json:"subscribed_fields"``: SubscribedFields: Unique Instagram Login webhook fields to enable for account delivery.

#### `type GetCommentParams` (struct)

```go
type GetCommentParams struct {
	// Fields: Comma-separated IG Comment fields to return.
	Fields string `json:"fields,omitzero"`
	// IGCommentID: Numeric Instagram comment ID.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetCommentParams holds input parameters for [Client.GetComment] (INSTAGRAM_GET_COMMENT).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated IG Comment fields to return.
- `IGCommentID` (`string`) — tag ``json:"ig_comment_id"``: IGCommentID: Numeric Instagram comment ID.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type GetConversationParams` (struct)

```go
type GetConversationParams struct {
	// ConversationID: The unique identifier for the Instagram conversation thread.
	ConversationID string `json:"conversation_id"`
	// GraphAPIVersion: The Graph API version to use (e.g., 'v26.0'). Defaults to 'v26.0'.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetConversationParams holds input parameters for [Client.GetConversation] (INSTAGRAM_GET_CONVERSATION).

**Campos:**

- `ConversationID` (`string`) — tag ``json:"conversation_id"``: ConversationID: The unique identifier for the Instagram conversation thread.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Graph API version to use (e.g., 'v26.0'). Defaults to 'v26.0'.

#### `type GetMediaInsightsParams` (struct)

```go
type GetMediaInsightsParams struct {
	// Metric: List of metrics to retrieve.
	Metric []json.RawMessage `json:"metric"`
	// Period: The time period for metric aggregation.
	Period string `json:"period,omitzero"`
	// Breakdown: Optional dimension used to segment media insights (for example, media_product_type or follow_type).
	Breakdown string `json:"breakdown,omitzero"`
	// IGMediaID: The ID of the Instagram media object (photo, video, reel, carousel album) for which to retrieve insights.
	IGMediaID string `json:"ig_media_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetMediaInsightsParams holds input parameters for [Client.GetMediaInsights] (INSTAGRAM_GET_IG_MEDIA_INSIGHTS).

**Campos:**

- `Metric` (`[]json.RawMessage`) — tag ``json:"metric"``: Metric: List of metrics to retrieve.
- `Period` (`string`) — tag ``json:"period,omitzero"``: Period: The time period for metric aggregation.
- `Breakdown` (`string`) — tag ``json:"breakdown,omitzero"``: Breakdown: Optional dimension used to segment media insights (for example, media_product_type or follow_type).
- `IGMediaID` (`string`) — tag ``json:"ig_media_id"``: IGMediaID: The ID of the Instagram media object (photo, video, reel, carousel album) for which to retrieve insights.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type GetMediaParams` (struct)

```go
type GetMediaParams struct {
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// IGMediaID: The numeric ID of the Instagram media object from the Graph API (e.g., '17858625294504375'); must be a numeric string, not a URL shortcode.
	IGMediaID string `json:"ig_media_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetMediaParams holds input parameters for [Client.GetMedia] (INSTAGRAM_GET_IG_MEDIA).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return.
- `IGMediaID` (`string`) — tag ``json:"ig_media_id"``: IGMediaID: The numeric ID of the Instagram media object from the Graph API (e.g., '17858625294504375'); must be a numeric string, not a URL shortcode.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type GetMessageParams` (struct)

```go
type GetMessageParams struct {
	// Fields: Comma-separated message fields to return.
	Fields string `json:"fields,omitzero"`
	// MessageID: Opaque Instagram message ID.
	MessageID string `json:"message_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetMessageParams holds input parameters for [Client.GetMessage] (INSTAGRAM_GET_MESSAGE).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated message fields to return.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: Opaque Instagram message ID.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type GetMessagingUserProfileParams` (struct)

```go
type GetMessagingUserProfileParams struct {
	// Fields: Comma-separated messaging user profile fields to return.
	Fields string `json:"fields,omitzero"`
	// RecipientID: Numeric Instagram-scoped ID (IGSID) received from a messaging webhook.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetMessagingUserProfileParams holds input parameters for [Client.GetMessagingUserProfile] (INSTAGRAM_GET_MESSAGING_USER_PROFILE).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated messaging user profile fields to return.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: Numeric Instagram-scoped ID (IGSID) received from a messaging webhook.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type GetMessengerProfileParams` (struct)

```go
type GetMessengerProfileParams struct {
	// Fields: Comma-separated list of messenger profile fields to retrieve.
	Fields string `json:"fields,omitzero"`
	// IGUserID: The Instagram User ID for which to retrieve messenger profile settings.
	IGUserID string `json:"ig_user_id"`
	// GraphAPIVersion: The Graph API version to use (e.g., 'v26.0'). Defaults to 'v26.0'.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetMessengerProfileParams holds input parameters for [Client.GetMessengerProfile] (INSTAGRAM_GET_MESSENGER_PROFILE).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of messenger profile fields to retrieve.
- `IGUserID` (`string`) — tag ``json:"ig_user_id"``: IGUserID: The Instagram User ID for which to retrieve messenger profile settings.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Graph API version to use (e.g., 'v26.0'). Defaults to 'v26.0'.

#### `type GetMultipleNodesParams` (struct)

```go
type GetMultipleNodesParams struct {
	// Fields: Optional exact comma-separated field projection valid for every requested node.
	Fields string `json:"fields,omitzero"`
	// ObjectIDs: Instagram Graph node IDs to retrieve, up to 50 per action call.
	ObjectIDs []string `json:"object_ids"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetMultipleNodesParams holds input parameters for [Client.GetMultipleNodes] (INSTAGRAM_GET_MULTIPLE_NODES).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional exact comma-separated field projection valid for every requested node.
- `ObjectIDs` (`[]string`) — tag ``json:"object_ids"``: ObjectIDs: Instagram Graph node IDs to retrieve, up to 50 per action call.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type GetPostInsightsParams` (struct)

```go
type GetPostInsightsParams struct {
	// Metric: Metrics to retrieve for the media.
	Metric string `json:"metric,omitzero"`
	// Breakdown: Optional dimension used to segment post insights (for example, media_product_type or follow_type).
	Breakdown string `json:"breakdown,omitzero"`
	// IGPostID: Numeric Instagram Media ID from the Graph API (e.g., '17895695668004196'). This must be the numeric ID, NOT the shortcode from Instagram URLs.
	IGPostID string `json:"ig_post_id"`
	// MetricPreset: Preset metric bundle to query (for example, video_basic, image_basic, or reels_basic).
	MetricPreset string `json:"metric_preset,omitzero"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetPostInsightsParams holds input parameters for [Client.GetPostInsights] (INSTAGRAM_GET_POST_INSIGHTS).

**Campos:**

- `Metric` (`string`) — tag ``json:"metric,omitzero"``: Metric: Metrics to retrieve for the media.
- `Breakdown` (`string`) — tag ``json:"breakdown,omitzero"``: Breakdown: Optional dimension used to segment post insights (for example, media_product_type or follow_type).
- `IGPostID` (`string`) — tag ``json:"ig_post_id"``: IGPostID: Numeric Instagram Media ID from the Graph API (e.g., '17895695668004196'). This must be the numeric ID, NOT the shortcode from Instagram URLs.
- `MetricPreset` (`string`) — tag ``json:"metric_preset,omitzero"``: MetricPreset: Preset metric bundle to query (for example, video_basic, image_basic, or reels_basic).
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Facebook Graph API version to use for the request.

#### `type GetPostStatusParams` (struct)

```go
type GetPostStatusParams struct {
	// Fields: Comma-separated fields to request.
	Fields string `json:"fields,omitzero"`
	// CreationID: The media container ID returned from INSTAGRAM_CREATE_MEDIA_CONTAINER action.
	CreationID string `json:"creation_id"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetPostStatusParams holds input parameters for [Client.GetPostStatus] (INSTAGRAM_GET_POST_STATUS).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated fields to request.
- `CreationID` (`string`) — tag ``json:"creation_id"``: CreationID: The media container ID returned from INSTAGRAM_CREATE_MEDIA_CONTAINER action.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Facebook Graph API version to use for the request.

#### `type GetPublishingLimitParams` (struct)

```go
type GetPublishingLimitParams struct {
	// Since: Unix timestamp marking the start of the 24-hour window to measure usage from.
	Since *int64 `json:"since,omitzero"`
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// IGUserID: Instagram Business Account ID (IG User ID).
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Facebook Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetPublishingLimitParams holds input parameters for [Client.GetPublishingLimit] (INSTAGRAM_GET_IG_USER_CONTENT_PUBLISHING_LIMIT).

**Campos:**

- `Since` (`*int64`) — tag ``json:"since,omitzero"``: Since: Unix timestamp marking the start of the 24-hour window to measure usage from.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram Business Account ID (IG User ID).
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Facebook Graph API version to use.

#### `type GetUserInfoParams` (struct)

```go
type GetUserInfoParams struct {
	// Fields: Optional exact comma-separated projection of Instagram user fields.
	Fields string `json:"fields,omitzero"`
	// IGUserID: Instagram Business Account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetUserInfoParams holds input parameters for [Client.GetUserInfo] (INSTAGRAM_GET_USER_INFO).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional exact comma-separated projection of Instagram user fields.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram Business Account ID.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Facebook Graph API version to use for the request.

#### `type GetUserInsightsParams` (struct)

```go
type GetUserInsightsParams struct {
	// Since: Start of time range (inclusive) as a Unix timestamp (seconds).
	Since *int64 `json:"since,omitzero"`
	// Until: End of time range (inclusive) as a Unix timestamp (seconds).
	Until *int64 `json:"until,omitzero"`
	// Metric: List or comma-separated metrics.
	Metric []json.RawMessage `json:"metric,omitzero"`
	// Period: Aggregation period for user insights (for example, day, week, days_28, or lifetime).
	Period string `json:"period,omitzero"`
	// Breakdown: Optional dimension used to segment user insights (for example, media_product_type or follow_type).
	Breakdown string `json:"breakdown,omitzero"`
	// Timeframe: Optional rolling timeframe for demographic or audience metrics (for example, last_14_days, last_30_days, or last_90_days).
	Timeframe string `json:"timeframe,omitzero"`
	// IGUserID: Instagram Business Account ID - must be a numeric ID (e.g., '17841400008460056'). Content API IDs with 'ca_' prefix are not supported. Optional.
	IGUserID string `json:"ig_user_id,omitzero"`
	// MetricType: Metric aggregation type accepted by the Graph API (for example, time_series or total_value).
	MetricType string `json:"metric_type,omitzero"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetUserInsightsParams holds input parameters for [Client.GetUserInsights] (INSTAGRAM_GET_USER_INSIGHTS).

**Campos:**

- `Since` (`*int64`) — tag ``json:"since,omitzero"``: Since: Start of time range (inclusive) as a Unix timestamp (seconds).
- `Until` (`*int64`) — tag ``json:"until,omitzero"``: Until: End of time range (inclusive) as a Unix timestamp (seconds).
- `Metric` (`[]json.RawMessage`) — tag ``json:"metric,omitzero"``: Metric: List or comma-separated metrics.
- `Period` (`string`) — tag ``json:"period,omitzero"``: Period: Aggregation period for user insights (for example, day, week, days_28, or lifetime).
- `Breakdown` (`string`) — tag ``json:"breakdown,omitzero"``: Breakdown: Optional dimension used to segment user insights (for example, media_product_type or follow_type).
- `Timeframe` (`string`) — tag ``json:"timeframe,omitzero"``: Timeframe: Optional rolling timeframe for demographic or audience metrics (for example, last_14_days, last_30_days, or last_90_days).
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram Business Account ID - must be a numeric ID (e.g., '17841400008460056'). Content API IDs with 'ca_' prefix are not supported. Optional.
- `MetricType` (`string`) — tag ``json:"metric_type,omitzero"``: MetricType: Metric aggregation type accepted by the Graph API (for example, time_series or total_value).
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Facebook Graph API version to use for the request.

#### `type GetWelcomeFlowParams` (struct)

```go
type GetWelcomeFlowParams struct {
	// FlowID: Welcome message flow ID.
	FlowID string `json:"flow_id"`
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

GetWelcomeFlowParams holds input parameters for [Client.GetWelcomeFlow] (INSTAGRAM_GET_WELCOME_MESSAGE_FLOW).

**Campos:**

- `FlowID` (`string`) — tag ``json:"flow_id"``: FlowID: Welcome message flow ID.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type ListCommentRepliesParams` (struct)

```go
type ListCommentRepliesParams struct {
	// After: Cursor for forward pagination - get replies after this cursor.
	After string `json:"after,omitzero"`
	// Limit: Number of replies to return per page (max 100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for backward pagination - get replies before this cursor.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// IGCommentID: Instagram Comment ID to get replies for.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ListCommentRepliesParams holds input parameters for [Client.ListCommentReplies] (INSTAGRAM_GET_IG_COMMENT_REPLIES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for forward pagination - get replies after this cursor.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of replies to return per page (max 100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor for backward pagination - get replies before this cursor.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return.
- `IGCommentID` (`string`) — tag ``json:"ig_comment_id"``: IGCommentID: Instagram Comment ID to get replies for.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Graph API version to use.

#### `type ListConversationsParams` (struct)

```go
type ListConversationsParams struct {
	// After: Forward-pagination cursor from paging.cursors.after in the previous response; omit for the first page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of conversations to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Optional exact comma-separated projection for each conversation.
	Fields string `json:"fields,omitzero"`
	// UserID: Optional Instagram-scoped user ID (IGSID) to find the conversation with a specific person.
	UserID string `json:"user_id,omitzero"`
	// Platform: Platform to filter conversations.
	Platform string `json:"platform,omitzero"`
	// IGUserID: Instagram Business/Creator Account ID whose conversations to list.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ListConversationsParams holds input parameters for [Client.ListConversations] (INSTAGRAM_LIST_ALL_CONVERSATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Forward-pagination cursor from paging.cursors.after in the previous response; omit for the first page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of conversations to return in this page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional exact comma-separated projection for each conversation.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: Optional Instagram-scoped user ID (IGSID) to find the conversation with a specific person.
- `Platform` (`string`) — tag ``json:"platform,omitzero"``: Platform: Platform to filter conversations.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram Business/Creator Account ID whose conversations to list.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Facebook Graph API version to use for the request.

#### `type ListLiveMediaParams` (struct)

```go
type ListLiveMediaParams struct {
	// Since: Unix timestamp limiting results to live media created at or after this time.
	Since *int64 `json:"since,omitzero"`
	// Until: Unix timestamp limiting results to live media created at or before this time.
	Until *int64 `json:"until,omitzero"`
	// Fields: Comma-separated list of fields to return for the live media object.
	Fields string `json:"fields,omitzero"`
	// IGUserID: Instagram Business or Creator Account ID (optional, defaults to 'me' for current user).
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Facebook Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ListLiveMediaParams holds input parameters for [Client.ListLiveMedia] (INSTAGRAM_GET_IG_USER_LIVE_MEDIA).

**Campos:**

- `Since` (`*int64`) — tag ``json:"since,omitzero"``: Since: Unix timestamp limiting results to live media created at or after this time.
- `Until` (`*int64`) — tag ``json:"until,omitzero"``: Until: Unix timestamp limiting results to live media created at or before this time.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for the live media object.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram Business or Creator Account ID (optional, defaults to 'me' for current user).
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Facebook Graph API version to use.

#### `type ListMediaChildrenParams` (struct)

```go
type ListMediaChildrenParams struct {
	// Fields: Comma-separated list of fields to return for each child media item.
	Fields string `json:"fields,omitzero"`
	// IGMediaID: The ID of a CAROUSEL_ALBUM media post (not a user ID).
	IGMediaID string `json:"ig_media_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ListMediaChildrenParams holds input parameters for [Client.ListMediaChildren] (INSTAGRAM_GET_IG_MEDIA_CHILDREN).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each child media item.
- `IGMediaID` (`string`) — tag ``json:"ig_media_id"``: IGMediaID: The ID of a CAROUSEL_ALBUM media post (not a user ID).
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type ListMediaCommentsParams` (struct)

```go
type ListMediaCommentsParams struct {
	// After: Cursor for forward pagination.
	After string `json:"after,omitzero"`
	// Limit: Number of comments to return per page (typically 50-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for backward pagination.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each comment.
	Fields string `json:"fields,omitzero"`
	// IGMediaID: The ID of the Instagram media object (post/photo/video/album) to retrieve comments from.
	IGMediaID string `json:"ig_media_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ListMediaCommentsParams holds input parameters for [Client.ListMediaComments] (INSTAGRAM_GET_IG_MEDIA_COMMENTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for forward pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of comments to return per page (typically 50-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor for backward pagination.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each comment.
- `IGMediaID` (`string`) — tag ``json:"ig_media_id"``: IGMediaID: The ID of the Instagram media object (post/photo/video/album) to retrieve comments from.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type ListMediaParams` (struct)

```go
type ListMediaParams struct {
	// After: Cursor for pagination - get media after this cursor Chain calls using `paging.cursors.after` from the response to paginate; set an upper bound.
	After string `json:"after,omitzero"`
	// Limit: Number of media items to return (max 100) A single call may not return all media; paginate via `after` for complete results.
	Limit *int64 `json:"limit,omitzero"`
	// IGUserID: Numeric Instagram Business Account ID (NOT username).
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ListMediaParams holds input parameters for [Client.ListMedia] (INSTAGRAM_GET_USER_MEDIA).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for pagination - get media after this cursor Chain calls using `paging.cursors.after` from the response to paginate; set an upper bound.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of media items to return (max 100) A single call may not return all media; paginate via `after` for complete results.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Numeric Instagram Business Account ID (NOT username).
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Facebook Graph API version to use for the request.

#### `type ListMessagesParams` (struct)

```go
type ListMessagesParams struct {
	// After: Cursor for pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of messages to return.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Exact comma-separated projection for each message.
	Fields string `json:"fields,omitzero"`
	// ConversationID: Unique identifier for the Instagram conversation.
	ConversationID string `json:"conversation_id"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ListMessagesParams holds input parameters for [Client.ListMessages] (INSTAGRAM_LIST_ALL_MESSAGES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of messages to return.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Exact comma-separated projection for each message.
- `ConversationID` (`string`) — tag ``json:"conversation_id"``: ConversationID: Unique identifier for the Instagram conversation.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Facebook Graph API version to use for the request.

#### `type ListPageConversationsParams` (struct)

```go
type ListPageConversationsParams struct {
	// After: Cursor for pagination to get the next page of results.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of conversations to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Optional exact comma-separated projection for each conversation.
	Fields string `json:"fields,omitzero"`
	// UserID: Optional Instagram-scoped user ID (IGSID) to find the conversation with a specific person.
	UserID string `json:"user_id,omitzero"`
	// Platform: Platform to filter conversations.
	Platform string `json:"platform,omitzero"`
	// IGUserID: Instagram Business Account ID to get conversations for.
	IGUserID string `json:"ig_user_id"`
	// GraphAPIVersion: The Graph API version to use (e.g., 'v26.0'). Defaults to 'v26.0'.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ListPageConversationsParams holds input parameters for [Client.ListPageConversations] (INSTAGRAM_GET_PAGE_CONVERSATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for pagination to get the next page of results.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of conversations to return per page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional exact comma-separated projection for each conversation.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: Optional Instagram-scoped user ID (IGSID) to find the conversation with a specific person.
- `Platform` (`string`) — tag ``json:"platform,omitzero"``: Platform: Platform to filter conversations.
- `IGUserID` (`string`) — tag ``json:"ig_user_id"``: IGUserID: Instagram Business Account ID to get conversations for.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Graph API version to use (e.g., 'v26.0'). Defaults to 'v26.0'.

#### `type ListPostCommentsParams` (struct)

```go
type ListPostCommentsParams struct {
	// After: Cursor for forward pagination - get comments after this cursor.
	After string `json:"after,omitzero"`
	// Limit: Number of comments to return (max 100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for backward pagination - get comments before this cursor.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to return for each comment.
	Fields string `json:"fields,omitzero"`
	// IGPostID: Instagram Post ID.
	IGPostID string `json:"ig_post_id"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ListPostCommentsParams holds input parameters for [Client.ListPostComments] (INSTAGRAM_GET_POST_COMMENTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for forward pagination - get comments after this cursor.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of comments to return (max 100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor for backward pagination - get comments before this cursor.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each comment.
- `IGPostID` (`string`) — tag ``json:"ig_post_id"``: IGPostID: Instagram Post ID.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Facebook Graph API version to use for the request.

#### `type ListStoriesParams` (struct)

```go
type ListStoriesParams struct {
	// After: Cursor for pagination to get the next page of results.
	After string `json:"after,omitzero"`
	// Limit: Number of stories to return per page for pagination.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for pagination to get the previous page of results.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to return for each story.
	Fields string `json:"fields,omitzero"`
	// IGUserID: Instagram Business or Creator Account ID (optional, defaults to 'me' for current user).
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Facebook Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ListStoriesParams holds input parameters for [Client.ListStories] (INSTAGRAM_GET_IG_USER_STORIES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for pagination to get the next page of results.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of stories to return per page for pagination.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor for pagination to get the previous page of results.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each story.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram Business or Creator Account ID (optional, defaults to 'me' for current user).
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Facebook Graph API version to use.

#### `type ListSubscribedAppsParams` (struct)

```go
type ListSubscribedAppsParams struct {
	// GraphAPIVersion: Meta Graph API version to use (for example, 'v26.0'). Defaults to 'v26.0'.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ListSubscribedAppsParams holds input parameters for [Client.ListSubscribedApps] (INSTAGRAM_LIST_SUBSCRIBED_APPS).

**Campos:**

- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Meta Graph API version to use (for example, 'v26.0'). Defaults to 'v26.0'.

#### `type ListTaggedMediaParams` (struct)

```go
type ListTaggedMediaParams struct {
	// After: Cursor for forward pagination - retrieve media after this cursor.
	After string `json:"after,omitzero"`
	// Limit: Number of tagged media items to return per page (default: 25, max: 100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for backward pagination - retrieve media before this cursor.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// IGUserID: Instagram Business or Creator Account ID.
	IGUserID string `json:"ig_user_id"`
	// GraphAPIVersion: Instagram Graph API version (e.g., 'v26.0'). If not specified, uses v26.0 as default.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ListTaggedMediaParams holds input parameters for [Client.ListTaggedMedia] (INSTAGRAM_GET_IG_USER_TAGS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for forward pagination - retrieve media after this cursor.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of tagged media items to return per page (default: 25, max: 100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor for backward pagination - retrieve media before this cursor.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return.
- `IGUserID` (`string`) — tag ``json:"ig_user_id"``: IGUserID: Instagram Business or Creator Account ID.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version (e.g., 'v26.0'). If not specified, uses v26.0 as default.

#### `type ListUserMediaParams` (struct)

```go
type ListUserMediaParams struct {
	// After: Forward-pagination cursor from paging.cursors.after in the previous response; omit for the first page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of media objects to return in this page (default 25, maximum 100).
	Limit *int64 `json:"limit,omitzero"`
	// Since: Unix timestamp - filter results to media created after this time.
	Since *int64 `json:"since,omitzero"`
	// Until: Unix timestamp - filter results to media created before this time.
	Until *int64 `json:"until,omitzero"`
	// Before: Cursor for backward pagination - retrieve media before this cursor.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated projection of fields to select for each media object.
	Fields string `json:"fields,omitzero"`
	// IGUserID: Instagram Business or Creator Account ID.
	IGUserID string `json:"ig_user_id"`
	// GraphAPIVersion: Instagram Graph API version to use (e.g., 'v21.0').
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// AutoResolveFbPageID: Deprecated no-op retained for backwards compatibility.
	AutoResolveFbPageID *bool `json:"auto_resolve_fb_page_id,omitzero"`
}
```

ListUserMediaParams holds input parameters for [Client.ListUserMedia] (INSTAGRAM_GET_IG_USER_MEDIA).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Forward-pagination cursor from paging.cursors.after in the previous response; omit for the first page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of media objects to return in this page (default 25, maximum 100).
- `Since` (`*int64`) — tag ``json:"since,omitzero"``: Since: Unix timestamp - filter results to media created after this time.
- `Until` (`*int64`) — tag ``json:"until,omitzero"``: Until: Unix timestamp - filter results to media created before this time.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor for backward pagination - retrieve media before this cursor.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated projection of fields to select for each media object.
- `IGUserID` (`string`) — tag ``json:"ig_user_id"``: IGUserID: Instagram Business or Creator Account ID.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use (e.g., 'v21.0').
- `AutoResolveFbPageID` (`*bool`) — tag ``json:"auto_resolve_fb_page_id,omitzero"``: AutoResolveFbPageID: Deprecated no-op retained for backwards compatibility.

#### `type ListWelcomeFlowsParams` (struct)

```go
type ListWelcomeFlowsParams struct {
	// After: Forward pagination cursor.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of flows to return.
	Limit *int64 `json:"limit,omitzero"`
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ListWelcomeFlowsParams holds input parameters for [Client.ListWelcomeFlows] (INSTAGRAM_LIST_WELCOME_MESSAGE_FLOWS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Forward pagination cursor.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of flows to return.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type MarkSeenParams` (struct)

```go
type MarkSeenParams struct {
	// IGUserID: Instagram Business Account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-Scoped User ID (IGSID) of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use (e.g., 'v21.0').
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

MarkSeenParams holds input parameters for [Client.MarkSeen] (INSTAGRAM_MARK_SEEN).

**Campos:**

- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram Business Account ID.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: Instagram-Scoped User ID (IGSID) of the recipient.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use (e.g., 'v21.0').

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures an Instagram [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every Instagram tool execution.

```go
func WithMaxPollAttempts(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithMaxPollAttempts overrides the maximum number of status polls in
multi-step publishing helpers (default [DefaultMaxPollAttempts]).

```go
func WithPollInterval(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithPollInterval overrides the wait interval between status polls in
multi-step publishing helpers (default [DefaultPollInterval]).

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every Instagram
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio Instagram toolkit version
(default [DefaultVersion]).

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Instagram tool slug.
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by Meta / Composio.
	Message string
	// Code is the Meta Graph API error code when extracted (for example,
	// "9007", "190", "368", or "10").
	Code string
	// Subcode is the Meta Graph API error_subcode when extracted.
	Subcode string
	// Status is the upstream HTTP status code when reported.
	Status int
	// Type is the Meta Graph API error type when present (for example,
	// "OAuthException" or "IGApiException").
	Type string
	// FBTraceID is the Meta Graph API trace identifier when present.
	FBTraceID string
	// Data holds the raw JSON payload returned alongside the failure, already
	// redacted by the underlying Composio client.
	Data json.RawMessage
	// err is the underlying [*composio.ToolExecutionError].
	err *composio.ToolExecutionError
}
```

ProviderError represents an upstream Meta / Instagram Graph API failure
returned during a Composio Instagram tool execution. It wraps the underlying
[*composio.ToolExecutionError] (already redacted of credentials and personal
data) and matches both [ErrProviderAPI] and [composio.ErrProviderError] via
[errors.Is].

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Instagram tool slug.
- `LogID` (`string`): LogID is the Composio execution log identifier for debugging.
- `Message` (`string`): Message is the sanitized error message reported by Meta / Composio.
- `Code` (`string`): Code is the Meta Graph API error code when extracted (for example,
- `Subcode` (`string`): Subcode is the Meta Graph API error_subcode when extracted.
- `Status` (`int`): Status is the upstream HTTP status code when reported.
- `Type` (`string`): Type is the Meta Graph API error type when present (for example,
- `FBTraceID` (`string`): FBTraceID is the Meta Graph API trace identifier when present.
- `Data` (`json.RawMessage`): Data holds the raw JSON payload returned alongside the failure, already

**Métodos:**

```go
func (e *ProviderError) Error() string
```

- **Retornos:** `string`

Error implements the error interface with bounded length and single-line
sanitized text without exposing credentials.

```go
func (e *ProviderError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches [ErrProviderAPI] or
[composio.ErrProviderError].

```go
func (e *ProviderError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying [*composio.ToolExecutionError] so callers can
also inspect it with [errors.As] or match [composio.ErrToolExecution].

#### `type PublishCarouselRequest` (struct)

```go
type PublishCarouselRequest struct {
	// IGUserID is the Instagram Business or Creator account ID.
	IGUserID string
	// Items contains between 2 and 20 carousel slides.
	Items []CarouselItem
	// Caption is the optional carousel caption (up to 2,200 characters).
	Caption string
}
```

PublishCarouselRequest configures [Client.PublishCarousel].

**Campos:**

- `IGUserID` (`string`): IGUserID is the Instagram Business or Creator account ID.
- `Items` (`[]CarouselItem`): Items contains between 2 and 20 carousel slides.
- `Caption` (`string`): Caption is the optional carousel caption (up to 2,200 characters).

#### `type PublishCarouselResult` (struct)

```go
type PublishCarouselResult struct {
	// ChildContainerIDs holds the draft container IDs created for each slide so far.
	ChildContainerIDs []string
	// CarouselContainerID is the parent carousel container ID once created.
	CarouselContainerID string
	// LastStatus is the last container status observed during polling.
	LastStatus string
	// MediaID is the published Instagram media ID when publication succeeds.
	MediaID string
	// PublishLogID is the Composio log ID of the publish call.
	PublishLogID string
}
```

PublishCarouselResult reports every container created during
[Client.PublishCarousel], including partial progress if any step fails.

**Campos:**

- `ChildContainerIDs` (`[]string`): ChildContainerIDs holds the draft container IDs created for each slide so far.
- `CarouselContainerID` (`string`): CarouselContainerID is the parent carousel container ID once created.
- `LastStatus` (`string`): LastStatus is the last container status observed during polling.
- `MediaID` (`string`): MediaID is the published Instagram media ID when publication succeeds.
- `PublishLogID` (`string`): PublishLogID is the Composio log ID of the publish call.

#### `type PublishMediaParams` (struct)

```go
type PublishMediaParams struct {
	// IGUserID: Instagram Business Account ID (numeric string) or 'me' for the authenticated user.
	IGUserID string `json:"ig_user_id"`
	// CreationID: Container ID returned by INSTAGRAM_CREATE_MEDIA_CONTAINER (numeric string).
	CreationID string `json:"creation_id"`
	// MaxWaitSeconds: Maximum time in seconds to wait for the container to reach FINISHED status before publishing.
	MaxWaitSeconds *int64 `json:"max_wait_seconds,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// PollIntervalSeconds: Interval in seconds between status checks while waiting for the container to be ready.
	PollIntervalSeconds *float64 `json:"poll_interval_seconds,omitzero"`
}
```

PublishMediaParams holds input parameters for [Client.PublishMedia] (INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH).

**Campos:**

- `IGUserID` (`string`) — tag ``json:"ig_user_id"``: IGUserID: Instagram Business Account ID (numeric string) or 'me' for the authenticated user.
- `CreationID` (`string`) — tag ``json:"creation_id"``: CreationID: Container ID returned by INSTAGRAM_CREATE_MEDIA_CONTAINER (numeric string).
- `MaxWaitSeconds` (`*int64`) — tag ``json:"max_wait_seconds,omitzero"``: MaxWaitSeconds: Maximum time in seconds to wait for the container to reach FINISHED status before publishing.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.
- `PollIntervalSeconds` (`*float64`) — tag ``json:"poll_interval_seconds,omitzero"``: PollIntervalSeconds: Interval in seconds between status checks while waiting for the container to be ready.

#### `type PublishPhotoRequest` (struct)

```go
type PublishPhotoRequest struct {
	// IGUserID is the Instagram Business or Creator account ID.
	IGUserID string
	// ImageURL is the publicly accessible HTTP/HTTPS URL of the image.
	ImageURL string
	// Caption is the optional post caption (up to 2,200 characters).
	Caption string
	// AltText is the optional accessibility alt text (up to 1,000 characters).
	AltText string
}
```

PublishPhotoRequest configures [Client.PublishPhoto].

**Campos:**

- `IGUserID` (`string`): IGUserID is the Instagram Business or Creator account ID.
- `ImageURL` (`string`): ImageURL is the publicly accessible HTTP/HTTPS URL of the image.
- `Caption` (`string`): Caption is the optional post caption (up to 2,200 characters).
- `AltText` (`string`): AltText is the optional accessibility alt text (up to 1,000 characters).

#### `type PublishPhotoResult` (struct)

```go
type PublishPhotoResult struct {
	// ContainerID is the draft media container ID created in step 1.
	ContainerID string
	// Status is the final container status observed before publishing.
	Status string
	// MediaID is the published Instagram media ID when publication succeeds.
	MediaID string
	// PublishLogID is the Composio log ID of the publish call.
	PublishLogID string
}
```

PublishPhotoResult reports every artifact created by [Client.PublishPhoto],
including partial progress when a later step fails.

**Campos:**

- `ContainerID` (`string`): ContainerID is the draft media container ID created in step 1.
- `Status` (`string`): Status is the final container status observed before publishing.
- `MediaID` (`string`): MediaID is the published Instagram media ID when publication succeeds.
- `PublishLogID` (`string`): PublishLogID is the Composio log ID of the publish call.

#### `type PublishVideoRequest` (struct)

```go
type PublishVideoRequest struct {
	// IGUserID is the Instagram Business or Creator account ID.
	IGUserID string
	// VideoURL is the publicly accessible HTTP/HTTPS URL of the video.
	VideoURL string
	// MediaType is the Instagram media type (for example, "REELS" or "STORIES").
	// Defaults to "REELS" when empty.
	MediaType string
	// Caption is the optional caption (up to 2,200 characters).
	Caption string
	// CoverURL is the optional publicly accessible cover image URL.
	CoverURL string
}
```

PublishVideoRequest configures [Client.PublishVideo].

**Campos:**

- `IGUserID` (`string`): IGUserID is the Instagram Business or Creator account ID.
- `VideoURL` (`string`): VideoURL is the publicly accessible HTTP/HTTPS URL of the video.
- `MediaType` (`string`): MediaType is the Instagram media type (for example, "REELS" or "STORIES").
- `Caption` (`string`): Caption is the optional caption (up to 2,200 characters).
- `CoverURL` (`string`): CoverURL is the optional publicly accessible cover image URL.

#### `type PublishVideoResult` (struct)

```go
type PublishVideoResult struct {
	// ContainerID is the draft video container ID created in step 1.
	ContainerID string
	// Status is the last processing status observed during polling.
	Status string
	// MediaID is the published Instagram media ID when publication succeeds.
	MediaID string
	// PublishLogID is the Composio log ID of the publish call.
	PublishLogID string
}
```

PublishVideoResult reports every artifact created by [Client.PublishVideo],
including partial progress when polling or publication fails.

**Campos:**

- `ContainerID` (`string`): ContainerID is the draft video container ID created in step 1.
- `Status` (`string`): Status is the last processing status observed during polling.
- `MediaID` (`string`): MediaID is the published Instagram media ID when publication succeeds.
- `PublishLogID` (`string`): PublishLogID is the Composio log ID of the publish call.

#### `type ReactToMessageParams` (struct)

```go
type ReactToMessageParams struct {
	// Action: Reaction action to perform on the message (react or unreact).
	Action string `json:"action,omitzero"`
	// Reaction: Non-empty UTF-8 emoji to add.
	Reaction string `json:"reaction,omitzero"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// MessageID: Message ID to react or unreact to.
	MessageID string `json:"message_id"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ReactToMessageParams holds input parameters for [Client.ReactToMessage] (INSTAGRAM_REACT_TO_MESSAGE).

**Campos:**

- `Action` (`string`) — tag ``json:"action,omitzero"``: Action: Reaction action to perform on the message (react or unreact).
- `Reaction` (`string`) — tag ``json:"reaction,omitzero"``: Reaction: Non-empty UTF-8 emoji to add.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID; defaults to me.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: Message ID to react or unreact to.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: Instagram-scoped ID of the recipient.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type ReplyToCommentParams` (struct)

```go
type ReplyToCommentParams struct {
	// Message: Reply message text Must comply with Instagram content policies; overly long or policy-violating text may be rejected.
	Message string `json:"message"`
	// IGCommentID: Instagram Comment ID to reply to Must belong to media owned by the authenticated Instagram account; replies to other accounts' media are not permitted.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ReplyToCommentParams holds input parameters for [Client.ReplyToComment] (INSTAGRAM_REPLY_TO_COMMENT).

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message: Reply message text Must comply with Instagram content policies; overly long or policy-violating text may be rejected.
- `IGCommentID` (`string`) — tag ``json:"ig_comment_id"``: IGCommentID: Instagram Comment ID to reply to Must belong to media owned by the authenticated Instagram account; replies to other accounts' media are not permitted.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: The Facebook Graph API version to use for the request.

#### `type ReplyToMentionParams` (struct)

```go
type ReplyToMentionParams struct {
	// Message: The text content of your reply to the mention.
	Message string `json:"message"`
	// MediaID: The ID of the Instagram media object (post, photo, video, or carousel) where your account was mentioned.
	MediaID string `json:"media_id"`
	// CommentID: Optional ID of a specific comment where you were mentioned.
	CommentID string `json:"comment_id,omitzero"`
	// IGUserID: The unique identifier of the Instagram Business or Creator account that was mentioned.
	IGUserID string `json:"ig_user_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

ReplyToMentionParams holds input parameters for [Client.ReplyToMention] (INSTAGRAM_POST_IG_USER_MENTIONS).

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message: The text content of your reply to the mention.
- `MediaID` (`string`) — tag ``json:"media_id"``: MediaID: The ID of the Instagram media object (post, photo, video, or carousel) where your account was mentioned.
- `CommentID` (`string`) — tag ``json:"comment_id,omitzero"``: CommentID: Optional ID of a specific comment where you were mentioned.
- `IGUserID` (`string`) — tag ``json:"ig_user_id"``: IGUserID: The unique identifier of the Instagram Business or Creator account that was mentioned.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type SendAttachmentParams` (struct)

```go
type SendAttachmentParams struct {
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// AttachmentURL: Public URL of the audio, video, or PDF file.
	AttachmentURL string `json:"attachment_url,omitzero"`
	// AttachmentFile: Audio, video, or PDF file to expose through a temporary public URL.
	AttachmentFile json.RawMessage `json:"attachment_file,omitzero"`
	// AttachmentType: Attachment kind to send (audio, video, or file).
	AttachmentType string `json:"attachment_type,omitzero"`
	// GraphAPIVersion: Instagram Graph API version.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}
```

SendAttachmentParams holds input parameters for [Client.SendAttachment] (INSTAGRAM_SEND_ATTACHMENT).

**Campos:**

- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID; defaults to me.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: Instagram-scoped ID of the recipient.
- `AttachmentURL` (`string`) — tag ``json:"attachment_url,omitzero"``: AttachmentURL: Public URL of the audio, video, or PDF file.
- `AttachmentFile` (`json.RawMessage`) — tag ``json:"attachment_file,omitzero"``: AttachmentFile: Audio, video, or PDF file to expose through a temporary public URL.
- `AttachmentType` (`string`) — tag ``json:"attachment_type,omitzero"``: AttachmentType: Attachment kind to send (audio, video, or file).
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version.
- `UseHumanAgentTag` (`*bool`) — tag ``json:"use_human_agent_tag,omitzero"``: UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.

#### `type SendButtonTemplateParams` (struct)

```go
type SendButtonTemplateParams struct {
	// Text: Text displayed above the buttons.
	Text string `json:"text"`
	// Buttons: Buttons displayed below the text.
	Buttons []json.RawMessage `json:"buttons"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}
```

SendButtonTemplateParams holds input parameters for [Client.SendButtonTemplate] (INSTAGRAM_SEND_BUTTON_TEMPLATE).

**Campos:**

- `Text` (`string`) — tag ``json:"text"``: Text: Text displayed above the buttons.
- `Buttons` (`[]json.RawMessage`) — tag ``json:"buttons"``: Buttons: Buttons displayed below the text.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID; defaults to me.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: Instagram-scoped ID of the recipient.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.
- `UseHumanAgentTag` (`*bool`) — tag ``json:"use_human_agent_tag,omitzero"``: UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.

#### `type SendGenericTemplateParams` (struct)

```go
type SendGenericTemplateParams struct {
	// Elements: Template cards to send.
	Elements []json.RawMessage `json:"elements"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}
```

SendGenericTemplateParams holds input parameters for [Client.SendGenericTemplate] (INSTAGRAM_SEND_GENERIC_TEMPLATE).

**Campos:**

- `Elements` (`[]json.RawMessage`) — tag ``json:"elements"``: Elements: Template cards to send.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID; defaults to me.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: Instagram-scoped ID of the recipient.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.
- `UseHumanAgentTag` (`*bool`) — tag ``json:"use_human_agent_tag,omitzero"``: UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.

#### `type SendImageParams` (struct)

```go
type SendImageParams struct {
	// ImageURL: Publicly accessible URL of the image to send.
	ImageURL string `json:"image_url"`
	// IGUserID: Instagram Business Account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Recipient's IGSID (Instagram Scoped User ID).
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use (e.g., 'v21.0').
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}
```

SendImageParams holds input parameters for [Client.SendImage] (INSTAGRAM_SEND_IMAGE).

**Campos:**

- `ImageURL` (`string`) — tag ``json:"image_url"``: ImageURL: Publicly accessible URL of the image to send.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram Business Account ID.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: Recipient's IGSID (Instagram Scoped User ID).
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use (e.g., 'v21.0').
- `UseHumanAgentTag` (`*bool`) — tag ``json:"use_human_agent_tag,omitzero"``: UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.

#### `type SendImagesParams` (struct)

```go
type SendImagesParams struct {
	// Images: Images to send in one message.
	Images []string `json:"images"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}
```

SendImagesParams holds input parameters for [Client.SendImages] (INSTAGRAM_SEND_IMAGES).

**Campos:**

- `Images` (`[]string`) — tag ``json:"images"``: Images: Images to send in one message.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID; defaults to me.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: Instagram-scoped ID of the recipient.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version.
- `UseHumanAgentTag` (`*bool`) — tag ``json:"use_human_agent_tag,omitzero"``: UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.

#### `type SendPrivateReplyParams` (struct)

```go
type SendPrivateReplyParams struct {
	// Message: Text to send.
	Message string `json:"message"`
	// IGUserID: Instagram professional account ID sending the private reply.
	IGUserID string `json:"ig_user_id,omitzero"`
	// IGCommentID: Numeric ID of the comment whose author will receive the private reply.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

SendPrivateReplyParams holds input parameters for [Client.SendPrivateReply] (INSTAGRAM_SEND_PRIVATE_REPLY).

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message: Text to send.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID sending the private reply.
- `IGCommentID` (`string`) — tag ``json:"ig_comment_id"``: IGCommentID: Numeric ID of the comment whose author will receive the private reply.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type SendQuickRepliesParams` (struct)

```go
type SendQuickRepliesParams struct {
	// Text: Message text above the replies.
	Text string `json:"text"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// QuickReplies: Quick reply choices to display.
	QuickReplies []json.RawMessage `json:"quick_replies"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}
```

SendQuickRepliesParams holds input parameters for [Client.SendQuickReplies] (INSTAGRAM_SEND_QUICK_REPLIES).

**Campos:**

- `Text` (`string`) — tag ``json:"text"``: Text: Message text above the replies.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID; defaults to me.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: Instagram-scoped ID of the recipient.
- `QuickReplies` (`[]json.RawMessage`) — tag ``json:"quick_replies"``: QuickReplies: Quick reply choices to display.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.
- `UseHumanAgentTag` (`*bool`) — tag ``json:"use_human_agent_tag,omitzero"``: UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.

#### `type SendStickerParams` (struct)

```go
type SendStickerParams struct {
	// Sticker: Instagram sticker to send.
	Sticker string `json:"sticker,omitzero"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}
```

SendStickerParams holds input parameters for [Client.SendSticker] (INSTAGRAM_SEND_STICKER).

**Campos:**

- `Sticker` (`string`) — tag ``json:"sticker,omitzero"``: Sticker: Instagram sticker to send.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID; defaults to me.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: Instagram-scoped ID of the recipient.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.
- `UseHumanAgentTag` (`*bool`) — tag ``json:"use_human_agent_tag,omitzero"``: UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.

#### `type SendTextMessageParams` (struct)

```go
type SendTextMessageParams struct {
	// Text: Message text to send.
	Text string `json:"text"`
	// IGUserID: Instagram Business Account ID (optional when using /me/messages).
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Recipient PSID (Instagram-scoped ID) Must be a real PSID obtained from INSTAGRAM_LIST_ALL_CONVERSATIONS or INSTAGRAM_LIST_ALL_MESSAGES .
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// ReplyToMessageID: Message ID (mid) to reply to.
	ReplyToMessageID string `json:"reply_to_message_id,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}
```

SendTextMessageParams holds input parameters for [Client.SendTextMessage] (INSTAGRAM_SEND_TEXT_MESSAGE).

**Campos:**

- `Text` (`string`) — tag ``json:"text"``: Text: Message text to send.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram Business Account ID (optional when using /me/messages).
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: Recipient PSID (Instagram-scoped ID) Must be a real PSID obtained from INSTAGRAM_LIST_ALL_CONVERSATIONS or INSTAGRAM_LIST_ALL_MESSAGES .
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version.
- `ReplyToMessageID` (`string`) — tag ``json:"reply_to_message_id,omitzero"``: ReplyToMessageID: Message ID (mid) to reply to.
- `UseHumanAgentTag` (`*bool`) — tag ``json:"use_human_agent_tag,omitzero"``: UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.

#### `type SetCommentHiddenParams` (struct)

```go
type SetCommentHiddenParams struct {
	// Hide: True hides the comment; false makes it visible again.
	Hide bool `json:"hide"`
	// IGCommentID: Numeric ID of a comment on media owned by the account.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

SetCommentHiddenParams holds input parameters for [Client.SetCommentHidden] (INSTAGRAM_SET_COMMENT_HIDDEN).

**Campos:**

- `Hide` (`bool`) — tag ``json:"hide"``: Hide: True hides the comment; false makes it visible again.
- `IGCommentID` (`string`) — tag ``json:"ig_comment_id"``: IGCommentID: Numeric ID of a comment on media owned by the account.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type SetCommentsEnabledParams` (struct)

```go
type SetCommentsEnabledParams struct {
	// IGMediaID: Numeric Graph API ID of owned, published Instagram media.
	IGMediaID string `json:"ig_media_id"`
	// CommentEnabled: True enables new comments; false disables them.
	CommentEnabled bool `json:"comment_enabled"`
	// GraphAPIVersion: Meta Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

SetCommentsEnabledParams holds input parameters for [Client.SetCommentsEnabled] (INSTAGRAM_SET_MEDIA_COMMENT_ENABLED).

**Campos:**

- `IGMediaID` (`string`) — tag ``json:"ig_media_id"``: IGMediaID: Numeric Graph API ID of owned, published Instagram media.
- `CommentEnabled` (`bool`) — tag ``json:"comment_enabled"``: CommentEnabled: True enables new comments; false disables them.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Meta Graph API version to use.

#### `type SetPersistentMenuParams` (struct)

```go
type SetPersistentMenuParams struct {
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// PersistentMenu: Default and optional localized menu definitions.
	PersistentMenu []json.RawMessage `json:"persistent_menu"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

SetPersistentMenuParams holds input parameters for [Client.SetPersistentMenu] (INSTAGRAM_SET_PERSISTENT_MENU).

**Campos:**

- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID.
- `PersistentMenu` (`[]json.RawMessage`) — tag ``json:"persistent_menu"``: PersistentMenu: Default and optional localized menu definitions.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type SetTypingIndicatorParams` (struct)

```go
type SetTypingIndicatorParams struct {
	// IsTyping: True to show, false to hide the indicator.
	IsTyping bool `json:"is_typing"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

SetTypingIndicatorParams holds input parameters for [Client.SetTypingIndicator] (INSTAGRAM_SET_TYPING_INDICATOR).

**Campos:**

- `IsTyping` (`bool`) — tag ``json:"is_typing"``: IsTyping: True to show, false to hide the indicator.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID; defaults to me.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: Instagram-scoped ID of the recipient.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.

#### `type SharePostInMessageParams` (struct)

```go
type SharePostInMessageParams struct {
	// IGPostID: ID of a published post owned by the business.
	IGPostID string `json:"ig_post_id"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}
```

SharePostInMessageParams holds input parameters for [Client.SharePostInMessage] (INSTAGRAM_SHARE_POST_IN_MESSAGE).

**Campos:**

- `IGPostID` (`string`) — tag ``json:"ig_post_id"``: IGPostID: ID of a published post owned by the business.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID; defaults to me.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: Instagram-scoped ID of the recipient.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.
- `UseHumanAgentTag` (`*bool`) — tag ``json:"use_human_agent_tag,omitzero"``: UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.

#### `type ToolResult` (struct)

```go
type ToolResult struct {
	// LogID is the Composio execution log identifier.
	LogID string
	// Data holds the raw JSON data returned by the tool.
	Data json.RawMessage
	// SessionInfo holds any session metadata returned alongside the execution.
	SessionInfo json.RawMessage
}
```

ToolResult holds the structured output returned by a Composio Instagram tool
execution.

**Campos:**

- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Data` (`json.RawMessage`): Data holds the raw JSON data returned by the tool.
- `SessionInfo` (`json.RawMessage`): SessionInfo holds any session metadata returned alongside the execution.

**Métodos:**

```go
func (r ToolResult) Decode(dst any) error
```

- **Parâmetros:** `dst any`
- **Retornos:** `error`

Decode unmarshals r.Data (handling both JSON objects and JSON-encoded
strings) into dst.

#### `type UpdateMessengerProfileParams` (struct)

```go
type UpdateMessengerProfileParams struct {
	// Locale: Locale for ice_breakers.
	Locale string `json:"locale,omitzero"`
	// IGUserID: Instagram Business Account ID whose messenger profile will be updated.
	IGUserID string `json:"ig_user_id"`
	// IceBreakers: Array of ice breaker objects to configure for the messenger profile.
	IceBreakers []json.RawMessage `json:"ice_breakers"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// LocalizedIceBreakers: Optional additional locale-specific ice breaker sets.
	LocalizedIceBreakers []json.RawMessage `json:"localized_ice_breakers,omitzero"`
}
```

UpdateMessengerProfileParams holds input parameters for [Client.UpdateMessengerProfile] (INSTAGRAM_UPDATE_MESSENGER_PROFILE).

**Campos:**

- `Locale` (`string`) — tag ``json:"locale,omitzero"``: Locale: Locale for ice_breakers.
- `IGUserID` (`string`) — tag ``json:"ig_user_id"``: IGUserID: Instagram Business Account ID whose messenger profile will be updated.
- `IceBreakers` (`[]json.RawMessage`) — tag ``json:"ice_breakers"``: IceBreakers: Array of ice breaker objects to configure for the messenger profile.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.
- `LocalizedIceBreakers` (`[]json.RawMessage`) — tag ``json:"localized_ice_breakers,omitzero"``: LocalizedIceBreakers: Optional additional locale-specific ice breaker sets.

#### `type UpdateWelcomeFlowParams` (struct)

```go
type UpdateWelcomeFlowParams struct {
	// Name: New name for the welcome message flow.
	Name string `json:"name,omitzero"`
	// FlowID: Welcome message flow ID.
	FlowID string `json:"flow_id"`
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// EligiblePlatforms: Replacement platforms where the flow can be used.
	EligiblePlatforms []json.RawMessage `json:"eligible_platforms,omitzero"`
	// WelcomeMessageFlow: Replacement welcome message steps.
	WelcomeMessageFlow []json.RawMessage `json:"welcome_message_flow,omitzero"`
}
```

UpdateWelcomeFlowParams holds input parameters for [Client.UpdateWelcomeFlow] (INSTAGRAM_UPDATE_WELCOME_MESSAGE_FLOW).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name for the welcome message flow.
- `FlowID` (`string`) — tag ``json:"flow_id"``: FlowID: Welcome message flow ID.
- `IGUserID` (`string`) — tag ``json:"ig_user_id,omitzero"``: IGUserID: Instagram professional account ID.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version to use.
- `EligiblePlatforms` (`[]json.RawMessage`) — tag ``json:"eligible_platforms,omitzero"``: EligiblePlatforms: Replacement platforms where the flow can be used.
- `WelcomeMessageFlow` (`[]json.RawMessage`) — tag ``json:"welcome_message_flow,omitzero"``: WelcomeMessageFlow: Replacement welcome message steps.

#### `type UploadAttachmentParams` (struct)

```go
type UploadAttachmentParams struct {
	// ImageURL: Public URL of the image to upload for reuse.
	ImageURL string `json:"image_url,omitzero"`
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id"`
	// ImageFile: Image file to expose through a temporary public URL and upload.
	ImageFile json.RawMessage `json:"image_file,omitzero"`
	// GraphAPIVersion: Instagram Graph API version.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}
```

UploadAttachmentParams holds input parameters for [Client.UploadAttachment] (INSTAGRAM_UPLOAD_MESSAGE_ATTACHMENT).

**Campos:**

- `ImageURL` (`string`) — tag ``json:"image_url,omitzero"``: ImageURL: Public URL of the image to upload for reuse.
- `IGUserID` (`string`) — tag ``json:"ig_user_id"``: IGUserID: Instagram professional account ID.
- `ImageFile` (`json.RawMessage`) — tag ``json:"image_file,omitzero"``: ImageFile: Image file to expose through a temporary public URL and upload.
- `GraphAPIVersion` (`string`) — tag ``json:"graph_api_version,omitzero"``: GraphAPIVersion: Instagram Graph API version.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/instagram/examples/comments"
```

Command comments inspects a comment and its replies on Instagram and
optionally posts a reply when COMPOSIO_CONFIRM_WRITE=yes is set.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/instagram/examples/profile"
```

Command profile fetches the connected Instagram Business or Creator profile
and lists its most recent media items using Composio.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/instagram/examples/publish-carousel"
```

Command publish-carousel publishes a multi-slide carousel to Instagram using
PublishCarousel.

Safety guard: this command refuses to publish unless
COMPOSIO_CONFIRM_WRITE=yes is set.

### Variáveis e Erros

- `ErrPublishNotConfirmed`: ErrPublishNotConfirmed is returned when COMPOSIO_CONFIRM_WRITE is not "yes".

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/instagram/examples/publish-photo"
```

Command publish-photo publishes a photo to Instagram using PublishPhoto.

Safety guard: this command refuses to publish unless
COMPOSIO_CONFIRM_WRITE=yes is set.

### Variáveis e Erros

- `ErrPublishNotConfirmed`: ErrPublishNotConfirmed is returned when COMPOSIO_CONFIRM_WRITE is not "yes".

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/instagram/examples/publish-reel"
```

Command publish-reel publishes a Reel to Instagram using PublishVideo.

Safety guard: this command refuses to publish unless
COMPOSIO_CONFIRM_WRITE=yes is set.

### Variáveis e Erros

- `ErrPublishNotConfirmed`: ErrPublishNotConfirmed is returned when COMPOSIO_CONFIRM_WRITE is not "yes".

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/instagram/examples/shared-client"
```

Command shared-client shows how to construct a single composio.Client and
pass it to instagram.NewClient when sharing one Composio connection across
multiple integrations.

