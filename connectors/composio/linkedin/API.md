# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/linkedin`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 8 pacote(s), 43 tipo(s), 10 função(ões), 41 método(s), 39 constante(s), 3 variável(is)

## Pacote `linkedin`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
```

Package linkedin provides a typed Go client for Composio LinkedIn
toolkit actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].

A Composio account, API key, and a connected LinkedIn account are required.

# Quick Start

Use [NewClientFromEnv] to create both the Composio base connection and the
LinkedIn client from environment variables, or pass an existing
[*composio.Client] to [NewClient] when sharing one Composio connection
across multiple toolkits.

# Requirements and Approvals

Composio's managed LinkedIn OAuth app grants openid, profile, email, and
w_member_social, which only allows publishing to personal member profiles
("urn:li:person:..."). Publishing to Company Pages ("urn:li:organization:...")
or reading organization analytics and comments requires w_organization_social
and r_organization_admin on your own LinkedIn Developer App approved for the
Community Management API, registered as a Custom Auth Config in Composio.

# Pinned Toolkit Version

By default, every call pins [DefaultVersion] ("20261225_00"). Use
[WithVersion] or COMPOSIO_LINKEDIN_VERSION to override the toolkit version.

# Errors and Safety

Upstream LinkedIn API failures returned through Composio are wrapped in
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
while Composio platform failures remain [*composio.ToolExecutionError]
(matching [composio.ErrToolExecution]). Publishing, commenting, uploading,
and deleting actions are never retried automatically. Multi-step helpers
([Client.PublishImagePost], [Client.PublishVideoPost]) return any asset URNs
already created when a step fails, never send Composio API keys to
presigned upload URLs, never publish unless the uploaded asset reaches
status "AVAILABLE", and return [ErrPublishResultUncertain] if publication
succeeds without returning a post ID.

For documents (PDF/PPTX/DOCX), use [Client.UploadDocumentAndWait]: Composio's
LinkedIn toolkit does not currently expose a tool parameter to publish a post
referencing a document URN, so UploadDocumentAndWait uploads and waits for
"AVAILABLE" without publishing.

### Constantes

- `DefaultMaxPollAttempts` = `20`: DefaultMaxPollAttempts is the default maximum number of status checks before
- `DefaultPollInterval` = `3 * time.Second`: DefaultPollInterval is the default delay between asset processing status
- `DefaultVersion` = `"20261225_00"`: DefaultVersion is the pinned Composio LinkedIn toolkit version used by
- `SlugCreateArticleShare` = `"LINKEDIN_CREATE_ARTICLE_OR_URL_SHARE"`: SlugCreateArticleShare is the Composio tool slug for Create article or URL share.
- `SlugCreateComment` = `"LINKEDIN_CREATE_COMMENT_ON_POST"`: SlugCreateComment is the Composio tool slug for Create comment on LinkedIn post.
- `SlugCreatePost` = `"LINKEDIN_CREATE_LINKED_IN_POST"`: SlugCreatePost is the Composio tool slug for Create a LinkedIn post.
- `SlugCreateVideoPost` = `"LINKEDIN_CREATE_VIDEO_POST"`: SlugCreateVideoPost is the Composio tool slug for Create video post.
- `SlugDeleteComment` = `"LINKEDIN_DELETE_COMMENT"`: SlugDeleteComment is the Composio tool slug for Delete Comment.
- `SlugDeletePost` = `"LINKEDIN_DELETE_POST"`: SlugDeletePost is the Composio tool slug for Delete Post.
- `SlugDeleteSharePost` = `"LINKEDIN_DELETE_LINKED_IN_POST"`: SlugDeleteSharePost is the Composio tool slug for Delete LinkedIn Post (share).
- `SlugDeleteUGCPost` = `"LINKEDIN_DELETE_UGC_POST"`: SlugDeleteUGCPost is the Composio tool slug for Delete UGC Post (Legacy).
- `SlugGetAdTargetingFacets` = `"LINKEDIN_GET_AD_TARGETING_FACETS"`: SlugGetAdTargetingFacets is the Composio tool slug for Get ad targeting facets.
- `SlugGetAudienceCounts` = `"LINKEDIN_GET_AUDIENCE_COUNTS"`: SlugGetAudienceCounts is the Composio tool slug for Get audience counts.
- `SlugGetCompanyInfo` = `"LINKEDIN_GET_COMPANY_INFO"`: SlugGetCompanyInfo is the Composio tool slug for Get company info.
- `SlugGetDocument` = `"LINKEDIN_GET_DOCUMENT"`: SlugGetDocument is the Composio tool slug for Get document.
- `SlugGetGroupDefinition` = `"LINKEDIN_GET_GROUP_DEFINITION"`: SlugGetGroupDefinition is the Composio tool slug for Get group definition.
- `SlugGetImage` = `"LINKEDIN_GET_IMAGE"`: SlugGetImage is the Composio tool slug for Get image details.
- `SlugGetImages` = `"LINKEDIN_GET_IMAGES"`: SlugGetImages is the Composio tool slug for Get images.
- `SlugGetMyInfo` = `"LINKEDIN_GET_MY_INFO"`: SlugGetMyInfo is the Composio tool slug for Get my info.
- `SlugGetNetworkSize` = `"LINKEDIN_GET_NETWORK_SIZE"`: SlugGetNetworkSize is the Composio tool slug for Get network size.
- `SlugGetOrgPageStats` = `"LINKEDIN_GET_ORG_PAGE_STATS"`: SlugGetOrgPageStats is the Composio tool slug for Get organization page statistics.
- `SlugGetPerson` = `"LINKEDIN_GET_PERSON"`: SlugGetPerson is the Composio tool slug for Get person profile.
- `SlugGetPostContent` = `"LINKEDIN_GET_POST_CONTENT"`: SlugGetPostContent is the Composio tool slug for Get post content.
- `SlugGetShareStats` = `"LINKEDIN_GET_SHARE_STATS"`: SlugGetShareStats is the Composio tool slug for Get share statistics.
- `SlugGetVideos` = `"LINKEDIN_GET_VIDEOS"`: SlugGetVideos is the Composio tool slug for Get videos.
- `SlugInitializeDocumentUpload` = `"LINKEDIN_INITIALIZE_DOCUMENT_UPLOAD"`: SlugInitializeDocumentUpload is the Composio tool slug for Initialize document upload.
- `SlugInitializeImageUpload` = `"LINKEDIN_INITIALIZE_IMAGE_UPLOAD"`: SlugInitializeImageUpload is the Composio tool slug for Initialize image upload.
- `SlugListReactions` = `"LINKEDIN_LIST_REACTIONS"`: SlugListReactions is the Composio tool slug for List reactions on entity.
- `SlugRegisterImageUpload` = `"LINKEDIN_REGISTER_IMAGE_UPLOAD"`: SlugRegisterImageUpload is the Composio tool slug for Register image upload.
- `SlugSearchAdTargetingEntities` = `"LINKEDIN_SEARCH_AD_TARGETING_ENTITIES"`: SlugSearchAdTargetingEntities is the Composio tool slug for Search ad targeting entities.
- `SlugUploadDocument` = `"LINKEDIN_UPLOAD_DOCUMENT"`: SlugUploadDocument is the Composio tool slug for Upload document.
- `SlugUploadImage` = `"LINKEDIN_UPLOAD_IMAGE"`: SlugUploadImage is the Composio tool slug for Upload image.
- `SlugUploadVideo` = `"LINKEDIN_UPLOAD_VIDEO"`: SlugUploadVideo is the Composio tool slug for Upload video.
- `SlugWhoAmI` = `"LINKEDIN_WHO_AM_I"`: SlugWhoAmI is the Composio tool slug for Who Am I.
- `StatusAvailable` = `"AVAILABLE"`: StatusAvailable indicates the uploaded asset finished processing and is
- `StatusFailed` = `"PROCESSING_FAILED"`: StatusFailed indicates processing failed on LinkedIn's servers.
- `StatusProcessing` = `"PROCESSING"`: StatusProcessing indicates LinkedIn is still processing the uploaded asset.
- `StatusWaitingUpload` = `"WAITING_UPLOAD"`: StatusWaitingUpload indicates LinkedIn is waiting for the binary upload.
- `Version` = `"0.2.1"`: Version is the semantic version of the linkedin-composio-sdk-go module.

### Variáveis e Erros

- `ErrAssetNotReady`: ErrAssetNotReady is returned by multi-step helpers when an uploaded LinkedIn
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a LinkedIn tool
- `ErrPublishResultUncertain`: ErrPublishResultUncertain is returned when a publish call succeeded without

### Funções

```go
func EscapeLittleText(text string) string
```

- **Parâmetros:** `text string`
- **Retornos:** `string`

EscapeLittleText escapes plain text for LinkedIn's "little text" format used
by the Posts API commentary field, prefixing every reserved character
(| { } @ [ ] ( ) < > # \ * _ ~) with a backslash.

Callers invoke EscapeLittleText explicitly when they want literal text
without LinkedIn interpreting reserved characters as mentions, hashtags, or
markup. The SDK never escapes commentary automatically so caller-authored
mentions and hashtags are preserved unchanged.

Reference: https://learn.microsoft.com/en-us/linkedin/marketing/community-management/shares/little-text-format

### Tipos

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned LinkedIn toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
	// pollInterval is the delay between asset status checks.
	pollInterval time.Duration
	// maxPollAttempts is the maximum number of status checks per asset.
	maxPollAttempts int
}
```

Client executes typed LinkedIn toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed LinkedIn [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured LinkedIn [Client].

It also reads optional LinkedIn defaults from
COMPOSIO_LINKEDIN_CONNECTED_ACCOUNT_ID, COMPOSIO_LINKEDIN_USER_ID, and
COMPOSIO_LINKEDIN_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) CreateArticleShare(ctx context.Context, in CreateArticleShareParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateArticleShareParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateArticleShare executes LINKEDIN_CREATE_ARTICLE_OR_URL_SHARE (Create article or URL share).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateComment executes LINKEDIN_CREATE_COMMENT_ON_POST (Create comment on LinkedIn post).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreatePost(ctx context.Context, in CreatePostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePost executes LINKEDIN_CREATE_LINKED_IN_POST (Create a LinkedIn post).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateVideoPost(ctx context.Context, in CreateVideoPostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateVideoPostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateVideoPost executes LINKEDIN_CREATE_VIDEO_POST (Create video post).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteComment executes LINKEDIN_DELETE_COMMENT (Delete Comment).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeletePost(ctx context.Context, in DeletePostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeletePostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeletePost executes LINKEDIN_DELETE_POST (Delete Post).

Prefer DeletePost over [Client.DeleteSharePost] and [Client.DeleteUGCPost]:
it uses the current LinkedIn Posts API and accepts a full post URN
(such as urn:li:share:... or urn:li:ugcPost:...). Use [Client.DeleteSharePost]
only when you have a bare share_id, and avoid the deprecated [Client.DeleteUGCPost].

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteSharePost(ctx context.Context, in DeleteSharePostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteSharePostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteSharePost executes LINKEDIN_DELETE_LINKED_IN_POST (Delete LinkedIn Post).

Use [Client.DeletePost] as the default for posts identified by a full URN
(urn:li:share:... or urn:li:ugcPost:...). Use DeleteSharePost only when you
have a bare share ID (share_id) for the Composio share-deletion action, and
avoid the legacy [Client.DeleteUGCPost] unless migrating older UGC URN code.

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteUGCPost(ctx context.Context, in DeleteUGCPostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteUGCPostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteUGCPost executes LINKEDIN_DELETE_UGC_POST (Delete UGC Post (Legacy)).

Targets the legacy LinkedIn UGC Posts API using a ugc_post_urn. For new code,
prefer [Client.DeletePost] (current Posts API with post_urn) or
[Client.DeleteSharePost] when deleting by bare share_id.

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio LinkedIn toolkit documentation. Prefer [Client.DeletePost].

```go
func (c *Client) GetAdTargetingFacets(ctx context.Context, in GetAdTargetingFacetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdTargetingFacetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdTargetingFacets executes LINKEDIN_GET_AD_TARGETING_FACETS (Get ad targeting facets).

```go
func (c *Client) GetAudienceCounts(ctx context.Context, in GetAudienceCountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAudienceCountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAudienceCounts executes LINKEDIN_GET_AUDIENCE_COUNTS (Get audience counts).

```go
func (c *Client) GetCompanyInfo(ctx context.Context, in GetCompanyInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCompanyInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCompanyInfo executes LINKEDIN_GET_COMPANY_INFO (Get company info).

```go
func (c *Client) GetDocument(ctx context.Context, in GetDocumentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetDocumentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetDocument executes LINKEDIN_GET_DOCUMENT (Get document).

```go
func (c *Client) GetGroupDefinition(ctx context.Context, in GetGroupDefinitionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGroupDefinitionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGroupDefinition executes LINKEDIN_GET_GROUP_DEFINITION (Get group definition).

```go
func (c *Client) GetImage(ctx context.Context, in GetImageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetImageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetImage executes LINKEDIN_GET_IMAGE (Get image details).

```go
func (c *Client) GetImages(ctx context.Context, in GetImagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetImagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetImages executes LINKEDIN_GET_IMAGES (Get images).

```go
func (c *Client) GetMyInfo(ctx context.Context, in GetMyInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMyInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMyInfo executes LINKEDIN_GET_MY_INFO (Get my info).

```go
func (c *Client) GetNetworkSize(ctx context.Context, in GetNetworkSizeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetNetworkSizeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetNetworkSize executes LINKEDIN_GET_NETWORK_SIZE (Get network size).

```go
func (c *Client) GetOrgPageStats(ctx context.Context, in GetOrgPageStatsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetOrgPageStatsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetOrgPageStats executes LINKEDIN_GET_ORG_PAGE_STATS (Get organization page statistics).

```go
func (c *Client) GetPerson(ctx context.Context, in GetPersonParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPersonParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPerson executes LINKEDIN_GET_PERSON (Get person profile).

```go
func (c *Client) GetPostContent(ctx context.Context, in GetPostContentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPostContentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPostContent executes LINKEDIN_GET_POST_CONTENT (Get post content).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) GetShareStats(ctx context.Context, in GetShareStatsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetShareStatsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetShareStats executes LINKEDIN_GET_SHARE_STATS (Get share statistics).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) GetVideos(ctx context.Context, in GetVideosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetVideosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetVideos executes LINKEDIN_GET_VIDEOS (Get videos).

```go
func (c *Client) InitializeDocumentUpload(ctx context.Context, in InitializeDocumentUploadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InitializeDocumentUploadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InitializeDocumentUpload executes LINKEDIN_INITIALIZE_DOCUMENT_UPLOAD (Initialize document upload).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InitializeImageUpload(ctx context.Context, in InitializeImageUploadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InitializeImageUploadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InitializeImageUpload executes LINKEDIN_INITIALIZE_IMAGE_UPLOAD (Initialize image upload).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ListReactions(ctx context.Context, in ListReactionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListReactionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListReactions executes LINKEDIN_LIST_REACTIONS (List reactions on entity).

```go
func (c *Client) PublishImagePost(ctx context.Context, req PublishImagePostRequest) (PublishImagePostResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req PublishImagePostRequest`
- **Retornos:** `PublishImagePostResult`, `error`

PublishImagePost initializes an image upload via
LINKEDIN_INITIALIZE_IMAGE_UPLOAD, streams the image bytes to the presigned
upload URL without sending any Composio API keys, polls LINKEDIN_GET_IMAGE
until status reaches AVAILABLE, and publishes the post with [ImageFromURN]
via LINKEDIN_CREATE_LINKED_IN_POST.

If any step fails, PublishImagePost returns the [PublishImagePostResult]
containing the created ImageURN and last observed Status, and never publishes
unless the image reaches AVAILABLE. Publication is never retried
automatically; on [composio.ErrWriteResponseUnreadable] or
[ErrPublishResultUncertain], check the LinkedIn feed before retrying.

```go
func (c *Client) PublishVideoPost(ctx context.Context, req PublishVideoPostRequest) (PublishVideoPostResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req PublishVideoPostRequest`
- **Retornos:** `PublishVideoPostResult`, `error`

PublishVideoPost uploads a video via LINKEDIN_UPLOAD_VIDEO, polls
LINKEDIN_GET_VIDEOS until status reaches AVAILABLE, and publishes the video
post via LINKEDIN_CREATE_VIDEO_POST.

If any step fails, PublishVideoPost returns [PublishVideoPostResult] with the
uploaded VideoURN and last observed Status, and never publishes unless the
video reaches AVAILABLE. Publication is never retried automatically; on
[composio.ErrWriteResponseUnreadable] or [ErrPublishResultUncertain], check
the LinkedIn feed before retrying.

```go
func (c *Client) RegisterImageUpload(ctx context.Context, in RegisterImageUploadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RegisterImageUploadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RegisterImageUpload executes LINKEDIN_REGISTER_IMAGE_UPLOAD (Register image upload).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio LinkedIn toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) SearchAdTargetingEntities(ctx context.Context, in SearchAdTargetingEntitiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchAdTargetingEntitiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchAdTargetingEntities executes LINKEDIN_SEARCH_AD_TARGETING_ENTITIES (Search ad targeting entities).

```go
func (c *Client) UploadDocument(ctx context.Context, in UploadDocumentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadDocumentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadDocument executes LINKEDIN_UPLOAD_DOCUMENT (Upload document).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadDocumentAndWait(ctx context.Context, req UploadDocumentRequest) (UploadDocumentResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req UploadDocumentRequest`
- **Retornos:** `UploadDocumentResult`, `error`

UploadDocumentAndWait initializes a document upload via
LINKEDIN_INITIALIZE_DOCUMENT_UPLOAD, streams the document bytes to the
presigned upload URL without sending any Composio API keys, and polls
LINKEDIN_GET_DOCUMENT until status reaches AVAILABLE.

UploadDocumentAndWait does NOT publish a post: Composio's LinkedIn toolkit
documentation does not currently expose a tool parameter to publish a post
referencing a document URN ("urn:li:document:..."). This helper returns the
ready DocumentURN (or partial progress on failure) so callers can inspect or
reference it via LinkedIn's Posts API or future Composio toolkit updates.

```go
func (c *Client) UploadImage(ctx context.Context, in UploadImageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadImageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadImage executes LINKEDIN_UPLOAD_IMAGE (Upload image).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadVideo(ctx context.Context, in UploadVideoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadVideoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadVideo executes LINKEDIN_UPLOAD_VIDEO (Upload video).

This operation publishes, comments, sends a message, uploads, or deletes
external content and is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned LinkedIn toolkit version.

```go
func (c *Client) WhoAmI(ctx context.Context, in WhoAmIParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WhoAmIParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

WhoAmI executes LINKEDIN_WHO_AM_I (Who Am I).

#### `type CreateArticleShareParams` (struct)

```go
type CreateArticleShareParams struct {
	// Author: URN of the author (person or organization).
	Author string `json:"author"`
	// Visibility: Visibility settings for the post.
	Visibility json.RawMessage `json:"visibility"`
	// LifecycleState: Publication state of the share (for example, PUBLISHED or DRAFT).
	LifecycleState string `json:"lifecycleState,omitzero"`
	// SpecificContent: Container for the share content including URL, commentary, and media category.
	SpecificContent json.RawMessage `json:"specificContent"`
}
```

CreateArticleShareParams holds input parameters for [Client.CreateArticleShare] (LINKEDIN_CREATE_ARTICLE_OR_URL_SHARE).

**Campos:**

- `Author` (`string`) — tag ``json:"author"``: Author: URN of the author (person or organization).
- `Visibility` (`json.RawMessage`) — tag ``json:"visibility"``: Visibility: Visibility settings for the post.
- `LifecycleState` (`string`) — tag ``json:"lifecycleState,omitzero"``: LifecycleState: Publication state of the share (for example, PUBLISHED or DRAFT).
- `SpecificContent` (`json.RawMessage`) — tag ``json:"specificContent"``: SpecificContent: Container for the share content including URL, commentary, and media category.

#### `type CreateCommentParams` (struct)

```go
type CreateCommentParams struct {
	// Actor: Entity which authored the comment.
	Actor string `json:"actor"`
	// Object: The URN of the share or ugcPost that contains the comment.
	Object string `json:"object"`
	// Content: Array of content entities such as images to include in the comment.
	Content []json.RawMessage `json:"content,omitzero"`
	// Message: The comment message content including text and optional @-mentions.
	Message json.RawMessage `json:"message"`
	// TargetURN: The URN of the share, UGC post, or parent comment where the comment will be created.
	TargetURN string `json:"target_urn"`
	// ParentComment: For nested comments (replies), the URN of the parent comment being replied to.
	ParentComment string `json:"parent_comment,omitzero"`
}
```

CreateCommentParams holds input parameters for [Client.CreateComment] (LINKEDIN_CREATE_COMMENT_ON_POST).

**Campos:**

- `Actor` (`string`) — tag ``json:"actor"``: Actor: Entity which authored the comment.
- `Object` (`string`) — tag ``json:"object"``: Object: The URN of the share or ugcPost that contains the comment.
- `Content` (`[]json.RawMessage`) — tag ``json:"content,omitzero"``: Content: Array of content entities such as images to include in the comment.
- `Message` (`json.RawMessage`) — tag ``json:"message"``: Message: The comment message content including text and optional @-mentions.
- `TargetURN` (`string`) — tag ``json:"target_urn"``: TargetURN: The URN of the share, UGC post, or parent comment where the comment will be created.
- `ParentComment` (`string`) — tag ``json:"parent_comment,omitzero"``: ParentComment: For nested comments (replies), the URN of the parent comment being replied to.

#### `type CreatePostParams` (struct)

```go
type CreatePostParams struct {
	// Author: The URN of the LinkedIn member or organization creating the post.
	Author string `json:"author"`
	// Images: Images attaches 1 to 20 images as URN strings ([ImageFromURN]) or uploaded file objects ([ImageFromFile]); Composio documentation does not standardize one format, and LINKEDIN_INITIALIZE_IMAGE_UPLOAD produces image URNs.
	Images []ImageAttachment `json:"images,omitzero"`
	// Container: Container entity URN for posting within a specific container (e.g., 'urn:li:group:123456' for group posts).
	Container string `json:"container,omitzero"`
	// Commentary: The main text content of the post.
	Commentary string `json:"commentary"`
	// Visibility: Post visibility level accepted by LinkedIn (PUBLIC, CONNECTIONS, or LOGGED_IN).
	Visibility string `json:"visibility,omitzero"`
	// Distribution: Specifies distribution rules for the post, including feed distribution and targeting.
	Distribution json.RawMessage `json:"distribution,omitzero"`
	// LifecycleState: The state of the post.
	LifecycleState string `json:"lifecycleState,omitzero"`
	// ReshareContext: Context for resharing another post.
	ReshareContext json.RawMessage `json:"reshareContext,omitzero"`
	// ContentLandingPage: URL of the landing page that opens when the call-to-action button is clicked.
	ContentLandingPage string `json:"contentLandingPage,omitzero"`
	// ContentCallToActionLabel: Call-to-action button label accepted by LinkedIn (for example, APPLY, DOWNLOAD, LEARN_MORE, SIGN_UP, SUBSCRIBE, REGISTER, JOIN, ATTEND, REQUEST_DEMO, SEE_MORE, BUY_NOW, SHOP_NOW, or VIEW_QUOTE).
	ContentCallToActionLabel string `json:"contentCallToActionLabel,omitzero"`
	// IsReshareDisabledByAuthor: Set to true to prevent others from resharing this post.
	IsReshareDisabledByAuthor *bool `json:"isReshareDisabledByAuthor,omitzero"`
}
```

CreatePostParams holds input parameters for [Client.CreatePost] (LINKEDIN_CREATE_LINKED_IN_POST).

**Campos:**

- `Author` (`string`) — tag ``json:"author"``: Author: The URN of the LinkedIn member or organization creating the post.
- `Images` (`[]ImageAttachment`) — tag ``json:"images,omitzero"``: Images: Images attaches 1 to 20 images as URN strings ([ImageFromURN]) or uploaded file objects ([ImageFromFile]); Composio documentation does not standardize one format, and LINKEDIN_INITIALIZE_IMAGE_UPLOAD produces image URNs.
- `Container` (`string`) — tag ``json:"container,omitzero"``: Container: Container entity URN for posting within a specific container (e.g., 'urn:li:group:123456' for group posts).
- `Commentary` (`string`) — tag ``json:"commentary"``: Commentary: The main text content of the post.
- `Visibility` (`string`) — tag ``json:"visibility,omitzero"``: Visibility: Post visibility level accepted by LinkedIn (PUBLIC, CONNECTIONS, or LOGGED_IN).
- `Distribution` (`json.RawMessage`) — tag ``json:"distribution,omitzero"``: Distribution: Specifies distribution rules for the post, including feed distribution and targeting.
- `LifecycleState` (`string`) — tag ``json:"lifecycleState,omitzero"``: LifecycleState: The state of the post.
- `ReshareContext` (`json.RawMessage`) — tag ``json:"reshareContext,omitzero"``: ReshareContext: Context for resharing another post.
- `ContentLandingPage` (`string`) — tag ``json:"contentLandingPage,omitzero"``: ContentLandingPage: URL of the landing page that opens when the call-to-action button is clicked.
- `ContentCallToActionLabel` (`string`) — tag ``json:"contentCallToActionLabel,omitzero"``: ContentCallToActionLabel: Call-to-action button label accepted by LinkedIn (for example, APPLY, DOWNLOAD, LEARN_MORE, SIGN_UP, SUBSCRIBE, REGISTER, JOIN, ATTEND, REQUEST_DEMO, SEE_MORE, BUY_NOW, SHOP_NOW, or VIEW_QUOTE).
- `IsReshareDisabledByAuthor` (`*bool`) — tag ``json:"isReshareDisabledByAuthor,omitzero"``: IsReshareDisabledByAuthor: Set to true to prevent others from resharing this post.

#### `type CreateVideoPostParams` (struct)

```go
type CreateVideoPostParams struct {
	// Title: Optional title displayed with the video.
	Title string `json:"title,omitzero"`
	// VideoURN: URN of an uploaded LinkedIn video that is ready to publish.
	VideoURN string `json:"video_urn"`
	// Commentary: Text to publish with the video.
	Commentary string `json:"commentary"`
	// Visibility: Post visibility level accepted by LinkedIn (PUBLIC, CONNECTIONS, or LOGGED_IN).
	Visibility string `json:"visibility,omitzero"`
}
```

CreateVideoPostParams holds input parameters for [Client.CreateVideoPost] (LINKEDIN_CREATE_VIDEO_POST).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Optional title displayed with the video.
- `VideoURN` (`string`) — tag ``json:"video_urn"``: VideoURN: URN of an uploaded LinkedIn video that is ready to publish.
- `Commentary` (`string`) — tag ``json:"commentary"``: Commentary: Text to publish with the video.
- `Visibility` (`string`) — tag ``json:"visibility,omitzero"``: Visibility: Post visibility level accepted by LinkedIn (PUBLIC, CONNECTIONS, or LOGGED_IN).

#### `type DeleteCommentParams` (struct)

```go
type DeleteCommentParams struct {
	// Actor: The organization URN deleting the comment on its behalf.
	Actor string `json:"actor,omitzero"`
	// CommentID: The unique identifier of the LinkedIn comment to delete.
	CommentID string `json:"comment_id"`
	// EntityURN: The URN of the post containing the comment, such as a share or UGC post URN.
	EntityURN string `json:"entity_urn"`
}
```

DeleteCommentParams holds input parameters for [Client.DeleteComment] (LINKEDIN_DELETE_COMMENT).

**Campos:**

- `Actor` (`string`) — tag ``json:"actor,omitzero"``: Actor: The organization URN deleting the comment on its behalf.
- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: The unique identifier of the LinkedIn comment to delete.
- `EntityURN` (`string`) — tag ``json:"entity_urn"``: EntityURN: The URN of the post containing the comment, such as a share or UGC post URN.

#### `type DeletePostParams` (struct)

```go
type DeletePostParams struct {
	// PostURN: The URN of the post to delete.
	PostURN string `json:"post_urn"`
}
```

DeletePostParams holds input parameters for [Client.DeletePost] (LINKEDIN_DELETE_POST).

**Campos:**

- `PostURN` (`string`) — tag ``json:"post_urn"``: PostURN: The URN of the post to delete.

#### `type DeleteSharePostParams` (struct)

```go
type DeleteSharePostParams struct {
	// ShareID: Unique identifier of the LinkedIn share (post) to be deleted.
	ShareID string `json:"share_id"`
}
```

DeleteSharePostParams holds input parameters for [Client.DeleteSharePost] (LINKEDIN_DELETE_LINKED_IN_POST).

**Campos:**

- `ShareID` (`string`) — tag ``json:"share_id"``: ShareID: Unique identifier of the LinkedIn share (post) to be deleted.

#### `type DeleteUGCPostParams` (struct)

```go
type DeleteUGCPostParams struct {
	// UGCPostURN: The URN of the UGC post or share to delete.
	UGCPostURN string `json:"ugc_post_urn"`
}
```

DeleteUGCPostParams holds input parameters for [Client.DeleteUGCPost] (LINKEDIN_DELETE_UGC_POST).

**Campos:**

- `UGCPostURN` (`string`) — tag ``json:"ugc_post_urn"``: UGCPostURN: The URN of the UGC post or share to delete.

#### `type GetAdTargetingFacetsParams` (struct)

```go
type GetAdTargetingFacetsParams struct {
}
```

GetAdTargetingFacetsParams holds input parameters for [Client.GetAdTargetingFacets] (LINKEDIN_GET_AD_TARGETING_FACETS).

#### `type GetAudienceCountsParams` (struct)

```go
type GetAudienceCountsParams struct {
	// Q: Query type parameter.
	Q string `json:"q,omitzero"`
	// TargetingCriteria: Targeting criteria with URL-encoded URNs.
	TargetingCriteria string `json:"targetingCriteria"`
}
```

GetAudienceCountsParams holds input parameters for [Client.GetAudienceCounts] (LINKEDIN_GET_AUDIENCE_COUNTS).

**Campos:**

- `Q` (`string`) — tag ``json:"q,omitzero"``: Q: Query type parameter.
- `TargetingCriteria` (`string`) — tag ``json:"targetingCriteria"``: TargetingCriteria: Targeting criteria with URL-encoded URNs.

#### `type GetCompanyInfoParams` (struct)

```go
type GetCompanyInfoParams struct {
	// Role: Optional organization ACL role filter (for example, ADMINISTRATOR, CONTENT_ADMIN, ANALYST, or CURATOR).
	Role string `json:"role,omitzero"`
	// Count: The number of organization ACLs to return per page.
	Count *int64 `json:"count,omitzero"`
	// Start: The starting index for pagination, representing the number of initial ACLs to skip.
	Start *int64 `json:"start,omitzero"`
	// State: Optional organization ACL state filter (for example, APPROVED or REQUESTED).
	State string `json:"state,omitzero"`
}
```

GetCompanyInfoParams holds input parameters for [Client.GetCompanyInfo] (LINKEDIN_GET_COMPANY_INFO).

**Campos:**

- `Role` (`string`) — tag ``json:"role,omitzero"``: Role: Optional organization ACL role filter (for example, ADMINISTRATOR, CONTENT_ADMIN, ANALYST, or CURATOR).
- `Count` (`*int64`) — tag ``json:"count,omitzero"``: Count: The number of organization ACLs to return per page.
- `Start` (`*int64`) — tag ``json:"start,omitzero"``: Start: The starting index for pagination, representing the number of initial ACLs to skip.
- `State` (`string`) — tag ``json:"state,omitzero"``: State: Optional organization ACL state filter (for example, APPROVED or REQUESTED).

#### `type GetDocumentParams` (struct)

```go
type GetDocumentParams struct {
	// DocumentURN: Full LinkedIn document URN or bare document identifier.
	DocumentURN string `json:"document_urn"`
}
```

GetDocumentParams holds input parameters for [Client.GetDocument] (LINKEDIN_GET_DOCUMENT).

**Campos:**

- `DocumentURN` (`string`) — tag ``json:"document_urn"``: DocumentURN: Full LinkedIn document URN or bare document identifier.

#### `type GetGroupDefinitionParams` (struct)

```go
type GetGroupDefinitionParams struct {
	// GroupID: The positive numeric identifier of the LinkedIn group.
	GroupID string `json:"group_id"`
}
```

GetGroupDefinitionParams holds input parameters for [Client.GetGroupDefinition] (LINKEDIN_GET_GROUP_DEFINITION).

**Campos:**

- `GroupID` (`string`) — tag ``json:"group_id"``: GroupID: The positive numeric identifier of the LinkedIn group.

#### `type GetImageParams` (struct)

```go
type GetImageParams struct {
	// ImageURN: The image URN identifier.
	ImageURN string `json:"image_urn"`
}
```

GetImageParams holds input parameters for [Client.GetImage] (LINKEDIN_GET_IMAGE).

**Campos:**

- `ImageURN` (`string`) — tag ``json:"image_urn"``: ImageURN: The image URN identifier.

#### `type GetImagesParams` (struct)

```go
type GetImagesParams struct {
	// IDs: List of image URNs to retrieve.
	IDs []string `json:"ids"`
}
```

GetImagesParams holds input parameters for [Client.GetImages] (LINKEDIN_GET_IMAGES).

**Campos:**

- `IDs` (`[]string`) — tag ``json:"ids"``: IDs: List of image URNs to retrieve.

#### `type GetMyInfoParams` (struct)

```go
type GetMyInfoParams struct {
}
```

GetMyInfoParams holds input parameters for [Client.GetMyInfo] (LINKEDIN_GET_MY_INFO).

#### `type GetNetworkSizeParams` (struct)

```go
type GetNetworkSizeParams struct {
	// EdgeType: The type of network relationship to count.
	EdgeType string `json:"edge_type,omitzero"`
	// OrganizationID: The unique identifier for the LinkedIn organization.
	OrganizationID string `json:"organization_id"`
}
```

GetNetworkSizeParams holds input parameters for [Client.GetNetworkSize] (LINKEDIN_GET_NETWORK_SIZE).

**Campos:**

- `EdgeType` (`string`) — tag ``json:"edge_type,omitzero"``: EdgeType: The type of network relationship to count.
- `OrganizationID` (`string`) — tag ``json:"organization_id"``: OrganizationID: The unique identifier for the LinkedIn organization.

#### `type GetOrgPageStatsParams` (struct)

```go
type GetOrgPageStatsParams struct {
	// Organization: Organization URN in format urn:li:organization:{id}.
	Organization string `json:"organization"`
	// TimeRangeEnd: Inclusive ending timestamp in milliseconds since epoch.
	TimeRangeEnd *int64 `json:"timeRangeEnd,omitzero"`
	// TimeRangeStart: Exclusive starting timestamp in milliseconds since epoch.
	TimeRangeStart *int64 `json:"timeRangeStart,omitzero"`
	// TimeGranularityType: Time bucket granularity for statistics (DAY or MONTH).
	TimeGranularityType string `json:"timeGranularityType,omitzero"`
}
```

GetOrgPageStatsParams holds input parameters for [Client.GetOrgPageStats] (LINKEDIN_GET_ORG_PAGE_STATS).

**Campos:**

- `Organization` (`string`) — tag ``json:"organization"``: Organization: Organization URN in format urn:li:organization:{id}.
- `TimeRangeEnd` (`*int64`) — tag ``json:"timeRangeEnd,omitzero"``: TimeRangeEnd: Inclusive ending timestamp in milliseconds since epoch.
- `TimeRangeStart` (`*int64`) — tag ``json:"timeRangeStart,omitzero"``: TimeRangeStart: Exclusive starting timestamp in milliseconds since epoch.
- `TimeGranularityType` (`string`) — tag ``json:"timeGranularityType,omitzero"``: TimeGranularityType: Time bucket granularity for statistics (DAY or MONTH).

#### `type GetPersonParams` (struct)

```go
type GetPersonParams struct {
	// PersonID: The unique identifier of the LinkedIn member.
	PersonID string `json:"person_id"`
}
```

GetPersonParams holds input parameters for [Client.GetPerson] (LINKEDIN_GET_PERSON).

**Campos:**

- `PersonID` (`string`) — tag ``json:"person_id"``: PersonID: The unique identifier of the LinkedIn member.

#### `type GetPostContentParams` (struct)

```go
type GetPostContentParams struct {
	// PostID: Post URN identifier in the format 'urn:li:ugcPost:{id}' or 'urn:li:share:{id}'.
	PostID string `json:"post_id"`
}
```

GetPostContentParams holds input parameters for [Client.GetPostContent] (LINKEDIN_GET_POST_CONTENT).

**Campos:**

- `PostID` (`string`) — tag ``json:"post_id"``: PostID: Post URN identifier in the format 'urn:li:ugcPost:{id}' or 'urn:li:share:{id}'.

#### `type GetShareStatsParams` (struct)

```go
type GetShareStatsParams struct {
	// TimeIntervals: Time-bound statistics filter in RestLi 2.0 format specifying timeRange and timeGranularityType.
	TimeIntervals string `json:"time_intervals,omitzero"`
	// OrganizationalEntity: The URN of the organization to retrieve share statistics for.
	OrganizationalEntity string `json:"organizational_entity"`
}
```

GetShareStatsParams holds input parameters for [Client.GetShareStats] (LINKEDIN_GET_SHARE_STATS).

**Campos:**

- `TimeIntervals` (`string`) — tag ``json:"time_intervals,omitzero"``: TimeIntervals: Time-bound statistics filter in RestLi 2.0 format specifying timeRange and timeGranularityType.
- `OrganizationalEntity` (`string`) — tag ``json:"organizational_entity"``: OrganizationalEntity: The URN of the organization to retrieve share statistics for.

#### `type GetVideosParams` (struct)

```go
type GetVideosParams struct {
	// VideoIDs: List of video URNs for batch retrieval (e.g., ['urn:li:video:C4D10AQE9WE5n4uJKUg', 'urn:li:video:C5F10AQElP1fVH1Ke6g']); mutually exclusive with video_urn.
	VideoIDs []string `json:"video_ids,omitzero"`
	// VideoURN: Single video URN to retrieve (e.g., 'urn:li:video:C4E10AQGUkQY7trgh-Q'). Use this for single video retrieval. Mutually exclusive with 'video_ids'.
	VideoURN string `json:"video_urn,omitzero"`
}
```

GetVideosParams holds input parameters for [Client.GetVideos] (LINKEDIN_GET_VIDEOS).

**Campos:**

- `VideoIDs` (`[]string`) — tag ``json:"video_ids,omitzero"``: VideoIDs: List of video URNs for batch retrieval (e.g., ['urn:li:video:C4D10AQE9WE5n4uJKUg', 'urn:li:video:C5F10AQElP1fVH1Ke6g']); mutually exclusive with video_urn.
- `VideoURN` (`string`) — tag ``json:"video_urn,omitzero"``: VideoURN: Single video URN to retrieve (e.g., 'urn:li:video:C4E10AQGUkQY7trgh-Q'). Use this for single video retrieval. Mutually exclusive with 'video_ids'.

#### `type ImageAttachment` (struct)

```go
type ImageAttachment struct {
	// urn is the LinkedIn image URN ("urn:li:image:...") when created via [ImageFromURN].
	urn string
	// file is the uploaded file descriptor when created via [ImageFromFile].
	file *ImageFile
}
```

ImageAttachment represents one item in [CreatePostParams.Images].

Composio's LinkedIn documentation does not fix a single element format for
the images array (some examples use image URNs from
LINKEDIN_INITIALIZE_IMAGE_UPLOAD while others describe uploaded file
objects). Construct values with [ImageFromURN] or [ImageFromFile].

**Construtores:**

```go
func ImageFromFile(name, mimeType, s3Key string) ImageAttachment
```

- **Parâmetros:** `name string`, `mimeType string`, `s3Key string`
- **Retornos:** `ImageAttachment`

ImageFromFile returns an [ImageAttachment] serialized as a Composio uploaded
file object with name, mimetype, and s3key.

```go
func ImageFromURN(urn string) ImageAttachment
```

- **Parâmetros:** `urn string`
- **Retornos:** `ImageAttachment`

ImageFromURN returns an [ImageAttachment] serialized as a LinkedIn image URN
string (the format produced by LINKEDIN_INITIALIZE_IMAGE_UPLOAD).

**Métodos:**

```go
func (a ImageAttachment) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a as a JSON string when created with [ImageFromURN], or
as a JSON object when created with [ImageFromFile].

```go
func (a *ImageAttachment) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON string URN, a file object, or null into a.

#### `type ImageFile` (struct)

```go
type ImageFile struct {
	// Name is the original filename (for example, "banner.png").
	Name string `json:"name"`
	// MIMEType is the image MIME type (for example, "image/png").
	MIMEType string `json:"mimetype"`
	// S3Key is the Composio storage key returned by Files.RequestUpload.
	S3Key string `json:"s3key"`
}
```

ImageFile describes an uploaded file reference passed in [ImageAttachment]
when attaching an image uploaded through Composio's file storage.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the original filename (for example, "banner.png").
- `MIMEType` (`string`) — tag ``json:"mimetype"``: MIMEType is the image MIME type (for example, "image/png").
- `S3Key` (`string`) — tag ``json:"s3key"``: S3Key is the Composio storage key returned by Files.RequestUpload.

#### `type InitializeDocumentUploadParams` (struct)

```go
type InitializeDocumentUploadParams struct {
	// Owner: Owner URN (person or organization) that will own the uploaded document.
	Owner string `json:"owner"`
}
```

InitializeDocumentUploadParams holds input parameters for [Client.InitializeDocumentUpload] (LINKEDIN_INITIALIZE_DOCUMENT_UPLOAD).

**Campos:**

- `Owner` (`string`) — tag ``json:"owner"``: Owner: Owner URN (person or organization) that will own the uploaded document.

#### `type InitializeImageUploadParams` (struct)

```go
type InitializeImageUploadParams struct {
	// Owner: Owner URN (person or organization) that will own the uploaded image.
	Owner string `json:"owner"`
}
```

InitializeImageUploadParams holds input parameters for [Client.InitializeImageUpload] (LINKEDIN_INITIALIZE_IMAGE_UPLOAD).

**Campos:**

- `Owner` (`string`) — tag ``json:"owner"``: Owner: Owner URN (person or organization) that will own the uploaded image.

#### `type ListReactionsParams` (struct)

```go
type ListReactionsParams struct {
	// Sort: Sort order for reactions (RELEVANCE or CHRONOLOGICAL).
	Sort string `json:"sort,omitzero"`
	// Count: Number of reactions to return per page.
	Count *int64 `json:"count,omitzero"`
	// Start: Starting index for pagination (number of reactions to skip).
	Start *int64 `json:"start,omitzero"`
	// Entity: The URN of the entity (share, post, or comment) to get reactions for.
	Entity string `json:"entity"`
}
```

ListReactionsParams holds input parameters for [Client.ListReactions] (LINKEDIN_LIST_REACTIONS).

**Campos:**

- `Sort` (`string`) — tag ``json:"sort,omitzero"``: Sort: Sort order for reactions (RELEVANCE or CHRONOLOGICAL).
- `Count` (`*int64`) — tag ``json:"count,omitzero"``: Count: Number of reactions to return per page.
- `Start` (`*int64`) — tag ``json:"start,omitzero"``: Start: Starting index for pagination (number of reactions to skip).
- `Entity` (`string`) — tag ``json:"entity"``: Entity: The URN of the entity (share, post, or comment) to get reactions for.

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a LinkedIn [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every LinkedIn tool execution.

```go
func WithMaxPollAttempts(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithMaxPollAttempts overrides the maximum number of status polls in
multi-step helpers (default [DefaultMaxPollAttempts]).

```go
func WithPollInterval(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithPollInterval overrides the wait interval between status polls in
multi-step helpers (default [DefaultPollInterval]).

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every LinkedIn
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio LinkedIn toolkit version
(default [DefaultVersion]).

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed LinkedIn tool slug.
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by the execution.
	Message string
	// Code is the LinkedIn serviceErrorCode extracted from the provider error
	// payload when available.
	Code string
	// Status is the upstream LinkedIn HTTP status code when reported.
	Status int
	// Data holds the raw JSON data payload returned alongside the failure,
	// already redacted of request secrets by the Composio base client.
	Data json.RawMessage
	// Err is the underlying [*composio.ToolExecutionError].
	Err *composio.ToolExecutionError
}
```

ProviderError represents a failure that originated in the LinkedIn API while
executing a Composio LinkedIn tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds LinkedIn-specific fields such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed LinkedIn tool slug.
- `LogID` (`string`): LogID is the Composio execution log identifier for debugging.
- `Message` (`string`): Message is the sanitized error message reported by the execution.
- `Code` (`string`): Code is the LinkedIn serviceErrorCode extracted from the provider error
- `Status` (`int`): Status is the upstream LinkedIn HTTP status code when reported.
- `Data` (`json.RawMessage`): Data holds the raw JSON data payload returned alongside the failure,
- `Err` (`*composio.ToolExecutionError`): Err is the underlying [*composio.ToolExecutionError].

**Métodos:**

```go
func (e *ProviderError) Error() string
```

- **Retornos:** `string`

Error implements the error interface with bounded length and sanitized text.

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
inspect it with [errors.Is] and [errors.As].

#### `type PublishImagePostRequest` (struct)

```go
type PublishImagePostRequest struct {
	// Author is the LinkedIn author URN ("urn:li:person:..." or "urn:li:organization:...").
	Author string
	// Commentary is the post text shown in the LinkedIn feed.
	Commentary string
	// Visibility controls who can see the post ("PUBLIC", "CONNECTIONS", or "LOGGED_IN").
	// Defaults to "PUBLIC" when empty.
	Visibility string
	// Body supplies the image bytes to stream to the presigned upload URL.
	Body io.Reader
	// ContentType is the image MIME type (for example, "image/jpeg" or "image/png").
	ContentType string
	// ContentLength is the optional byte length of Body.
	ContentLength int64
}
```

PublishImagePostRequest configures [Client.PublishImagePost].

**Campos:**

- `Author` (`string`): Author is the LinkedIn author URN ("urn:li:person:..." or "urn:li:organization:...").
- `Commentary` (`string`): Commentary is the post text shown in the LinkedIn feed.
- `Visibility` (`string`): Visibility controls who can see the post ("PUBLIC", "CONNECTIONS", or "LOGGED_IN").
- `Body` (`io.Reader`): Body supplies the image bytes to stream to the presigned upload URL.
- `ContentType` (`string`): ContentType is the image MIME type (for example, "image/jpeg" or "image/png").
- `ContentLength` (`int64`): ContentLength is the optional byte length of Body.

#### `type PublishImagePostResult` (struct)

```go
type PublishImagePostResult struct {
	// ImageURN is the LinkedIn image URN created during initialization.
	ImageURN string
	// Status is the last image processing status observed during polling.
	Status string
	// PostID is the created LinkedIn post ID or URN when publication succeeds.
	PostID string
	// PublishLogID is the Composio log ID of the publish call.
	PublishLogID string
}
```

PublishImagePostResult reports every artifact created during
[Client.PublishImagePost], including partial progress if a later step fails.

**Campos:**

- `ImageURN` (`string`): ImageURN is the LinkedIn image URN created during initialization.
- `Status` (`string`): Status is the last image processing status observed during polling.
- `PostID` (`string`): PostID is the created LinkedIn post ID or URN when publication succeeds.
- `PublishLogID` (`string`): PublishLogID is the Composio log ID of the publish call.

#### `type PublishVideoPostRequest` (struct)

```go
type PublishVideoPostRequest struct {
	// Commentary is the post text accompanying the video.
	Commentary string
	// Title is the optional video title.
	Title string
	// Visibility controls who can see the post ("PUBLIC", "CONNECTIONS", or "LOGGED_IN").
	// Defaults to "PUBLIC" when empty.
	Visibility string
	// UploadParams supplies the input for LINKEDIN_UPLOAD_VIDEO.
	UploadParams UploadVideoParams
}
```

PublishVideoPostRequest configures [Client.PublishVideoPost].

**Campos:**

- `Commentary` (`string`): Commentary is the post text accompanying the video.
- `Title` (`string`): Title is the optional video title.
- `Visibility` (`string`): Visibility controls who can see the post ("PUBLIC", "CONNECTIONS", or "LOGGED_IN").
- `UploadParams` (`UploadVideoParams`): UploadParams supplies the input for LINKEDIN_UPLOAD_VIDEO.

#### `type PublishVideoPostResult` (struct)

```go
type PublishVideoPostResult struct {
	// VideoURN is the LinkedIn video URN returned by LINKEDIN_UPLOAD_VIDEO.
	VideoURN string
	// Status is the last video processing status observed during polling.
	Status string
	// PostID is the created LinkedIn post ID or URN when publication succeeds.
	PostID string
	// PublishLogID is the Composio log ID of the publish call.
	PublishLogID string
}
```

PublishVideoPostResult reports every artifact created during
[Client.PublishVideoPost], including partial progress on failure.

**Campos:**

- `VideoURN` (`string`): VideoURN is the LinkedIn video URN returned by LINKEDIN_UPLOAD_VIDEO.
- `Status` (`string`): Status is the last video processing status observed during polling.
- `PostID` (`string`): PostID is the created LinkedIn post ID or URN when publication succeeds.
- `PublishLogID` (`string`): PublishLogID is the Composio log ID of the publish call.

#### `type RegisterImageUploadParams` (struct)

```go
type RegisterImageUploadParams struct {
	// Recipe: The digital media recipe URN specifying the processing recipe for the image.
	Recipe string `json:"recipe,omitzero"`
	// OwnerURN: URN of the owner entity that will own the uploaded image.
	OwnerURN string `json:"owner_urn"`
	// SupportedUploadMechanism: Array of supported upload mechanisms.
	SupportedUploadMechanism []json.RawMessage `json:"supported_upload_mechanism,omitzero"`
}
```

RegisterImageUploadParams holds input parameters for [Client.RegisterImageUpload] (LINKEDIN_REGISTER_IMAGE_UPLOAD).

**Campos:**

- `Recipe` (`string`) — tag ``json:"recipe,omitzero"``: Recipe: The digital media recipe URN specifying the processing recipe for the image.
- `OwnerURN` (`string`) — tag ``json:"owner_urn"``: OwnerURN: URN of the owner entity that will own the uploaded image.
- `SupportedUploadMechanism` (`[]json.RawMessage`) — tag ``json:"supported_upload_mechanism,omitzero"``: SupportedUploadMechanism: Array of supported upload mechanisms.

#### `type SearchAdTargetingEntitiesParams` (struct)

```go
type SearchAdTargetingEntitiesParams struct {
	// Count: Maximum number of results to return per page.
	Count *int64 `json:"count,omitzero"`
	// Facet: Ad targeting facet URN specifying the entity type to search (e.g., 'urn:li:adTargetingFacet:locations' for geographic locations).
	Facet string `json:"facet"`
	// Query: Search query string to find targeting entities (e.g., 'united states', 'software engineer', 'technology').
	Query string `json:"query"`
	// Start: Starting index for pagination, representing the number of initial results to skip.
	Start *int64 `json:"start,omitzero"`
	// QueryVersion: Query version for the search request.
	QueryVersion string `json:"queryVersion,omitzero"`
}
```

SearchAdTargetingEntitiesParams holds input parameters for [Client.SearchAdTargetingEntities] (LINKEDIN_SEARCH_AD_TARGETING_ENTITIES).

**Campos:**

- `Count` (`*int64`) — tag ``json:"count,omitzero"``: Count: Maximum number of results to return per page.
- `Facet` (`string`) — tag ``json:"facet"``: Facet: Ad targeting facet URN specifying the entity type to search (e.g., 'urn:li:adTargetingFacet:locations' for geographic locations).
- `Query` (`string`) — tag ``json:"query"``: Query: Search query string to find targeting entities (e.g., 'united states', 'software engineer', 'technology').
- `Start` (`*int64`) — tag ``json:"start,omitzero"``: Start: Starting index for pagination, representing the number of initial results to skip.
- `QueryVersion` (`string`) — tag ``json:"queryVersion,omitzero"``: QueryVersion: Query version for the search request.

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

ToolResult holds the structured output returned by a Composio LinkedIn tool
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

#### `type UploadDocumentParams` (struct)

```go
type UploadDocumentParams struct {
	// File: A file the caller hands IN.
	File json.RawMessage `json:"file,omitzero"`
	// DocumentURL: Public HTTP or HTTPS URL of a PDF, DOC, DOCX, PPT, or PPTX document.
	DocumentURL string `json:"document_url,omitzero"`
}
```

UploadDocumentParams holds input parameters for [Client.UploadDocument] (LINKEDIN_UPLOAD_DOCUMENT).

**Campos:**

- `File` (`json.RawMessage`) — tag ``json:"file,omitzero"``: File: A file the caller hands IN.
- `DocumentURL` (`string`) — tag ``json:"document_url,omitzero"``: DocumentURL: Public HTTP or HTTPS URL of a PDF, DOC, DOCX, PPT, or PPTX document.

#### `type UploadDocumentRequest` (struct)

```go
type UploadDocumentRequest struct {
	// Owner is the LinkedIn owner URN ("urn:li:person:..." or "urn:li:organization:...").
	Owner string
	// Body supplies the PDF/PPTX/DOCX bytes to stream to the presigned upload URL.
	Body io.Reader
	// ContentType is the document MIME type (for example, "application/pdf").
	ContentType string
	// ContentLength is the optional byte length of Body.
	ContentLength int64
}
```

UploadDocumentRequest configures [Client.UploadDocumentAndWait].

**Campos:**

- `Owner` (`string`): Owner is the LinkedIn owner URN ("urn:li:person:..." or "urn:li:organization:...").
- `Body` (`io.Reader`): Body supplies the PDF/PPTX/DOCX bytes to stream to the presigned upload URL.
- `ContentType` (`string`): ContentType is the document MIME type (for example, "application/pdf").
- `ContentLength` (`int64`): ContentLength is the optional byte length of Body.

#### `type UploadDocumentResult` (struct)

```go
type UploadDocumentResult struct {
	// DocumentURN is the LinkedIn document URN created during initialization.
	DocumentURN string
	// Status is the last document processing status observed during polling.
	Status string
}
```

UploadDocumentResult reports the uploaded LinkedIn document URN and its
processing status returned by [Client.UploadDocumentAndWait].

**Campos:**

- `DocumentURN` (`string`): DocumentURN is the LinkedIn document URN created during initialization.
- `Status` (`string`): Status is the last document processing status observed during polling.

#### `type UploadImageParams` (struct)

```go
type UploadImageParams struct {
	// File: JPEG, PNG, or GIF image bytes to upload.
	File json.RawMessage `json:"file"`
}
```

UploadImageParams holds input parameters for [Client.UploadImage] (LINKEDIN_UPLOAD_IMAGE).

**Campos:**

- `File` (`json.RawMessage`) — tag ``json:"file"``: File: JPEG, PNG, or GIF image bytes to upload.

#### `type UploadVideoParams` (struct)

```go
type UploadVideoParams struct {
	// File: A file the caller hands IN.
	File json.RawMessage `json:"file,omitzero"`
	// VideoURL: Public HTTP or HTTPS URL of an MP4 video.
	VideoURL string `json:"video_url,omitzero"`
}
```

UploadVideoParams holds input parameters for [Client.UploadVideo] (LINKEDIN_UPLOAD_VIDEO).

**Campos:**

- `File` (`json.RawMessage`) — tag ``json:"file,omitzero"``: File: A file the caller hands IN.
- `VideoURL` (`string`) — tag ``json:"video_url,omitzero"``: VideoURL: Public HTTP or HTTPS URL of an MP4 video.

#### `type WhoAmIParams` (struct)

```go
type WhoAmIParams struct {
}
```

WhoAmIParams holds input parameters for [Client.WhoAmI] (LINKEDIN_WHO_AM_I).

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/linkedin/examples/comment"
```

Command comment creates a comment on a LinkedIn post through Composio.

Safety guard: set COMPOSIO_CONFIRM_WRITE=yes to allow commenting.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/linkedin/examples/document-upload"
```

Command document-upload uploads a PDF/PPTX/DOCX file to LinkedIn through
Composio and waits until the asset reaches AVAILABLE without publishing.

Safety guard: set COMPOSIO_CONFIRM_WRITE=yes to allow uploading.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/linkedin/examples/image-post"
```

Command image-post uploads an image via presigned URL, waits for AVAILABLE,
and publishes the LinkedIn post.

Safety guard: set COMPOSIO_CONFIRM_WRITE=yes to allow publishing.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/linkedin/examples/profile"
```

Command profile fetches the authenticated LinkedIn member profile via
Composio using environment variables.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/linkedin/examples/shared-client"
```

Command shared-client demonstrates sharing a single composio.Client across
multiple toolkit clients.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/linkedin/examples/text-post"
```

Command text-post publishes a text post on LinkedIn through Composio.

Safety guard: set COMPOSIO_CONFIRM_WRITE=yes to allow publishing.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/linkedin/examples/video-post"
```

Command video-post uploads a video from a public URL, waits for AVAILABLE,
and publishes the LinkedIn video post.

Safety guard: set COMPOSIO_CONFIRM_WRITE=yes to allow publishing.

