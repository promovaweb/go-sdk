# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/tiktok`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 37 tipo(s), 5 função(ões), 44 método(s), 46 constante(s), 11 variável(is)

## Pacote `tiktok`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
```

Package tiktok provides a typed Go client for Composio TikTok
toolkit actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].

A Composio account, API key, and a connected TikTok account are required.

# Quick Start

Use [NewClientFromEnv] to create both the Composio base connection and the
TikTok client from environment variables, or pass an existing
[*composio.Client] to [NewClient] when sharing one Composio connection
across multiple toolkits.

# Pinned Toolkit Version

By default, every call pins [DefaultVersion] ("20261228_00"). Use
[WithVersion] or COMPOSIO_TIKTOK_VERSION to override the toolkit version.

# Errors and Safety

Upstream TikTok API failures returned through Composio are wrapped in
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
while Composio platform failures remain [*composio.ToolExecutionError]
(matching [composio.ErrToolExecution]). Write and destructive actions are
never retried automatically.

### Constantes

- `DefaultPublishInitialInterval` = `5 * time.Second`: DefaultPublishInitialInterval is the initial polling delay in [Client.WaitPublishStatus].
- `DefaultPublishTimeout` = `2 * time.Minute`: DefaultPublishTimeout is the default maximum wait duration in [Client.WaitPublishStatus].
- `DefaultVersion` = `"20261228_00"`: DefaultVersion is the pinned Composio TikTok toolkit version used by
- `MaxCaptionUTF16` = `2200`: MaxCaptionUTF16 is the maximum video caption length in UTF-16 code units.
- `MaxChunkSizeBytes` (`int64`) = `64_000_000`: MaxChunkSizeBytes is the maximum custom multipart chunk size in bytes.
- `MaxListVideosPageSize` = `20`: MaxListVideosPageSize is the maximum max_count accepted by TIKTOK_LIST_VIDEOS.
- `MaxPhotoDescriptionUTF16` = `4000`: MaxPhotoDescriptionUTF16 is the maximum photo description length in UTF-16 code units.
- `MaxPhotoImages` = `35`: MaxPhotoImages is the maximum number of image URLs in TIKTOK_POST_PHOTO.
- `MaxPhotoTitleUTF16` = `90`: MaxPhotoTitleUTF16 is the maximum photo title length in UTF-16 code units.
- `MaxPublishPollInterval` = `20 * time.Second`: MaxPublishPollInterval caps exponential backoff in [Client.WaitPublishStatus].
- `MaxQueryVideoIDs` = `20`: MaxQueryVideoIDs is the maximum number of video IDs per TIKTOK_QUERY_VIDEOS call.
- `MinChunkSizeBytes` (`int64`) = `5_000_000`: MinChunkSizeBytes is the minimum custom multipart chunk size in bytes.
- `MinPhotoImages` = `1`: MinPhotoImages is the minimum number of image URLs in TIKTOK_POST_PHOTO.
- `PhotoModeDirectPost` = `"DIRECT_POST"`: PhotoModeDirectPost publishes the photo post directly to the creator's profile.
- `PhotoModeMediaUpload` = `"MEDIA_UPLOAD"`: PhotoModeMediaUpload sends photos to the creator's inbox as a draft
- `PrivacyFollowerOfCreator` = `"FOLLOWER_OF_CREATOR"`: PrivacyFollowerOfCreator restricts the post to the creator's followers.
- `PrivacyMutualFollowFriends` = `"MUTUAL_FOLLOW_FRIENDS"`: PrivacyMutualFollowFriends restricts the post to mutual friends.
- `PrivacyPublicToEveryone` = `"PUBLIC_TO_EVERYONE"`: PrivacyPublicToEveryone makes the post visible to everyone on TikTok.
- `PrivacySelfOnly` = `"SELF_ONLY"`: PrivacySelfOnly keeps the post visible only to the creator.
- `PublishStateFailed` = `"failed"`: PublishStateFailed indicates TikTok reported a terminal FAILED status.
- `PublishStateInInbox` = `"in_inbox"`: PublishStateInInbox indicates the content arrived in the creator's inbox
- `PublishStateProcessing` = `"processing"`: PublishStateProcessing indicates TikTok is still uploading, downloading,
- `PublishStateReady` = `"ready"`: PublishStateReady indicates the post finished publishing (PUBLISH_COMPLETE).
- `SlugAddDataRequest` = `"TIKTOK_ADD_DATA_REQUEST"`: SlugAddDataRequest is the Composio tool slug for Add data request.
- `SlugCancelDataRequest` = `"TIKTOK_CANCEL_DATA_REQUEST"`: SlugCancelDataRequest is the Composio tool slug for Cancel data request.
- `SlugCancelURLPull` = `"TIKTOK_CANCEL_URL_PULL"`: SlugCancelURLPull is the Composio tool slug for Cancel URL pull.
- `SlugCheckCollabEligibility` = `"TIKTOK_CHECK_COLLAB_ELIGIBILITY"`: SlugCheckCollabEligibility is the Composio tool slug for Check collab eligibility.
- `SlugCheckCollabUsername` = `"TIKTOK_CHECK_COLLAB_USERNAME"`: SlugCheckCollabUsername is the Composio tool slug for Check collab username.
- `SlugCheckDataRequest` = `"TIKTOK_CHECK_DATA_REQUEST"`: SlugCheckDataRequest is the Composio tool slug for Check data request.
- `SlugDownloadUserData` = `"TIKTOK_DOWNLOAD_USER_DATA"`: SlugDownloadUserData is the Composio tool slug for Download user data.
- `SlugFetchPublishStatus` = `"TIKTOK_FETCH_PUBLISH_STATUS"`: SlugFetchPublishStatus is the Composio tool slug for Fetch publish status.
- `SlugGetCollabInvitationStatus` = `"TIKTOK_GET_COLLAB_INVITATION_STATUS"`: SlugGetCollabInvitationStatus is the Composio tool slug for Get collab invitation status.
- `SlugGetOEmbed` = `"TIKTOK_GET_OEMBED"`: SlugGetOEmbed is the Composio tool slug for Get oEmbed.
- `SlugGetUserStats` = `"TIKTOK_GET_USER_STATS"`: SlugGetUserStats is the Composio tool slug for Get user stats.
- `SlugLeaveCollaboration` = `"TIKTOK_LEAVE_COLLABORATION"`: SlugLeaveCollaboration is the Composio tool slug for Leave collaboration.
- `SlugListCollabInvitations` = `"TIKTOK_LIST_COLLAB_INVITATIONS"`: SlugListCollabInvitations is the Composio tool slug for List collaboration invitations.
- `SlugListCollabPosts` = `"TIKTOK_LIST_COLLAB_POSTS"`: SlugListCollabPosts is the Composio tool slug for List collaboration posts.
- `SlugListVideos` = `"TIKTOK_LIST_VIDEOS"`: SlugListVideos is the Composio tool slug for List videos.
- `SlugPublishPhoto` = `"TIKTOK_POST_PHOTO"`: SlugPublishPhoto is the Composio tool slug for Post photo.
- `SlugPublishVideo` = `"TIKTOK_PUBLISH_VIDEO"`: SlugPublishVideo is the Composio tool slug for Publish video.
- `SlugQueryCreatorInfo` = `"TIKTOK_QUERY_CREATOR_INFO"`: SlugQueryCreatorInfo is the Composio tool slug for Query creator info.
- `SlugQueryVideos` = `"TIKTOK_QUERY_VIDEOS"`: SlugQueryVideos is the Composio tool slug for Query videos.
- `SlugRespondToCollabInvitation` = `"TIKTOK_RESPOND_TO_COLLAB_INVITATION"`: SlugRespondToCollabInvitation is the Composio tool slug for Respond to collab invitation.
- `SlugUploadVideo` = `"TIKTOK_UPLOAD_VIDEO"`: SlugUploadVideo is the Composio tool slug for Upload video.
- `SlugUploadVideos` = `"TIKTOK_UPLOAD_VIDEOS"`: SlugUploadVideos is the Composio tool slug for Upload videos (batch).
- `Version` = `"0.2.0"`: Version is the semantic version of the tiktok-composio-sdk-go module.

### Variáveis e Erros

- `ErrConfirmationRequired`: ErrConfirmationRequired is returned by [Client.LeaveCollab] when
- `ErrInvalidPhotoMode`: ErrInvalidPhotoMode is returned by [Client.PublishPhotos] when Mode is not
- `ErrInvalidPhotoURL`: ErrInvalidPhotoURL is returned by [Client.PublishPhotos] when an image URL is
- `ErrInvalidPrivacyLevel`: ErrInvalidPrivacyLevel is returned when a privacy level is not one of the
- `ErrMissingResultField`: ErrMissingResultField is returned when a tool execution succeeds without
- `ErrPrivacyLevelNotAllowed`: ErrPrivacyLevelNotAllowed is returned when the requested privacy level is
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a TikTok tool
- `ErrPublishFailed`: ErrPublishFailed is returned by [Client.WaitPublishStatus] when TikTok
- `ErrPublishPending`: ErrPublishPending is returned by [Client.WaitPublishStatus] when polling
- `ErrRepeatedCursor`: ErrRepeatedCursor is returned by [Client.RecentVideosSummary] when
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by high-level helpers when a tool

### Tipos

#### `type AddDataRequestParams` (struct)

```go
type AddDataRequestParams struct {
	// Fields: Requested response fields; request_id is the only supported field.
	Fields string `json:"fields,omitzero"`
	// DataFormat: Format of the individual files in the data download.
	DataFormat string `json:"data_format"`
	// CategorySelectionList: Data categories to export.
	CategorySelectionList []string `json:"category_selection_list"`
}
```

AddDataRequestParams holds input parameters for [Client.AddDataRequest] (TIKTOK_ADD_DATA_REQUEST).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Requested response fields; request_id is the only supported field.
- `DataFormat` (`string`) — tag ``json:"data_format"``: DataFormat: Format of the individual files in the data download.
- `CategorySelectionList` (`[]string`) — tag ``json:"category_selection_list"``: CategorySelectionList: Data categories to export.

#### `type CancelDataRequestParams` (struct)

```go
type CancelDataRequestParams struct {
	// RequestID: ID returned by Add Data Request, represented as an exact decimal string.
	RequestID string `json:"request_id"`
}
```

CancelDataRequestParams holds input parameters for [Client.CancelDataRequest] (TIKTOK_CANCEL_DATA_REQUEST).

**Campos:**

- `RequestID` (`string`) — tag ``json:"request_id"``: RequestID: ID returned by Add Data Request, represented as an exact decimal string.

#### `type CancelURLPullParams` (struct)

```go
type CancelURLPullParams struct {
	// PublishID: The publish_id returned when initializing the post or upload with PULL_FROM_URL.
	PublishID string `json:"publish_id"`
}
```

CancelURLPullParams holds input parameters for [Client.CancelURLPull] (TIKTOK_CANCEL_URL_PULL).

**Campos:**

- `PublishID` (`string`) — tag ``json:"publish_id"``: PublishID: The publish_id returned when initializing the post or upload with PULL_FROM_URL.

#### `type CheckCollabEligibilityParams` (struct)

```go
type CheckCollabEligibilityParams struct {
}
```

CheckCollabEligibilityParams holds input parameters for [Client.CheckCollabEligibility] (TIKTOK_CHECK_COLLAB_ELIGIBILITY).

#### `type CheckCollabUsernameParams` (struct)

```go
type CheckCollabUsernameParams struct {
	// CreatorUsername: TikTok username without the @ prefix, not the display name.
	CreatorUsername string `json:"creator_username"`
}
```

CheckCollabUsernameParams holds input parameters for [Client.CheckCollabUsername] (TIKTOK_CHECK_COLLAB_USERNAME).

**Campos:**

- `CreatorUsername` (`string`) — tag ``json:"creator_username"``: CreatorUsername: TikTok username without the @ prefix, not the display name.

#### `type CheckDataRequestParams` (struct)

```go
type CheckDataRequestParams struct {
	// Fields: Required comma-separated response fields: request_id, apply_time, collect_time, status, data_format, category_selection_list.
	Fields string `json:"fields"`
	// RequestID: Unique int64 ID of the data download request, obtained from Add Data Request.
	RequestID string `json:"request_id"`
}
```

CheckDataRequestParams holds input parameters for [Client.CheckDataRequest] (TIKTOK_CHECK_DATA_REQUEST).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields"``: Fields: Required comma-separated response fields: request_id, apply_time, collect_time, status, data_format, category_selection_list.
- `RequestID` (`string`) — tag ``json:"request_id"``: RequestID: Unique int64 ID of the data download request, obtained from Add Data Request.

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned TikTok toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
	// now returns the current wall clock time; overridable in tests.
	now func() time.Time
	// sleep waits for d or until ctx finishes; overridable in tests.
	sleep func(context.Context, time.Duration) error
	// seekTempFile rewinds a temporary upload spool file; overridable in tests.
	seekTempFile func(*os.File) error
}
```

Client executes typed TikTok toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed TikTok [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured TikTok [Client].

It also reads optional TikTok defaults from
COMPOSIO_TIKTOK_CONNECTED_ACCOUNT_ID, COMPOSIO_TIKTOK_USER_ID, and
COMPOSIO_TIKTOK_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) AddDataRequest(ctx context.Context, in AddDataRequestParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddDataRequestParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddDataRequest executes TIKTOK_ADD_DATA_REQUEST (Add data request).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CancelDataRequest(ctx context.Context, in CancelDataRequestParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CancelDataRequestParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CancelDataRequest executes TIKTOK_CANCEL_DATA_REQUEST (Cancel data request).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CancelURLPull(ctx context.Context, in CancelURLPullParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CancelURLPullParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CancelURLPull executes TIKTOK_CANCEL_URL_PULL (Cancel URL pull).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CheckCollabEligibility(ctx context.Context, in CheckCollabEligibilityParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CheckCollabEligibilityParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CheckCollabEligibility executes TIKTOK_CHECK_COLLAB_ELIGIBILITY (Check collab eligibility).

```go
func (c *Client) CheckCollabUsername(ctx context.Context, in CheckCollabUsernameParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CheckCollabUsernameParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CheckCollabUsername executes TIKTOK_CHECK_COLLAB_USERNAME (Check collab username).

```go
func (c *Client) CheckDataRequest(ctx context.Context, in CheckDataRequestParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CheckDataRequestParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CheckDataRequest executes TIKTOK_CHECK_DATA_REQUEST (Check data request).

```go
func (c *Client) DownloadUserData(ctx context.Context, in DownloadUserDataParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DownloadUserDataParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DownloadUserData executes TIKTOK_DOWNLOAD_USER_DATA (Download user data).

```go
func (c *Client) FetchPublishStatus(ctx context.Context, in FetchPublishStatusParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FetchPublishStatusParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FetchPublishStatus executes TIKTOK_FETCH_PUBLISH_STATUS (Fetch publish status).

```go
func (c *Client) GetCollabInvitationStatus(ctx context.Context, in GetCollabInvitationStatusParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCollabInvitationStatusParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCollabInvitationStatus executes TIKTOK_GET_COLLAB_INVITATION_STATUS (Get collab invitation status).

```go
func (c *Client) GetOEmbed(ctx context.Context, in GetOEmbedParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetOEmbedParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetOEmbed executes TIKTOK_GET_OEMBED (Get oEmbed).

```go
func (c *Client) GetUserStats(ctx context.Context, in GetUserStatsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUserStatsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUserStats executes TIKTOK_GET_USER_STATS (Get user stats).

```go
func (c *Client) LeaveCollab(ctx context.Context, in LeaveCollabInput) (LeaveCollabResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in LeaveCollabInput`
- **Retornos:** `LeaveCollabResult`, `error`

LeaveCollab removes the authenticated invitee from an accepted collaboration
via TIKTOK_LEAVE_COLLABORATION. Leaving is final for that invitation and
requires ConfirmLeave set to true. This action is never retried automatically.

```go
func (c *Client) LeaveCollaboration(ctx context.Context, in LeaveCollaborationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in LeaveCollaborationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

LeaveCollaboration executes TIKTOK_LEAVE_COLLABORATION (Leave collaboration).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ListCollabInvitations(ctx context.Context, in ListCollabInvitationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCollabInvitationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCollabInvitations executes TIKTOK_LIST_COLLAB_INVITATIONS (List collaboration invitations).

```go
func (c *Client) ListCollabPosts(ctx context.Context, in ListCollabPostsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCollabPostsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCollabPosts executes TIKTOK_LIST_COLLAB_POSTS (List collaboration posts).

```go
func (c *Client) ListVideos(ctx context.Context, in ListVideosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListVideosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListVideos executes TIKTOK_LIST_VIDEOS (List videos).

```go
func (c *Client) PublishPhoto(ctx context.Context, in PublishPhotoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PublishPhotoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PublishPhoto executes TIKTOK_POST_PHOTO (Post photo).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) PublishPhotos(ctx context.Context, in PublishPhotosInput) (PublishPhotosResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in PublishPhotosInput`
- **Retornos:** `PublishPhotosResult`, `error`

PublishPhotos uploads 1 to 35 photo URLs to TikTok via TIKTOK_POST_PHOTO.

When Mode is omitted, it defaults to [PhotoModeMediaUpload] (inbox draft) and
rejects DIRECT_POST-only options. When Mode is [PhotoModeDirectPost], it
first queries [Client.QueryCreatorInfo] and rejects any PrivacyLevel not
allowed for the account. This write operation is never retried automatically.

```go
func (c *Client) PublishVideo(ctx context.Context, in PublishVideoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PublishVideoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PublishVideo executes TIKTOK_PUBLISH_VIDEO (Publish video).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) QueryCreatorInfo(ctx context.Context, in QueryCreatorInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in QueryCreatorInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

QueryCreatorInfo executes TIKTOK_QUERY_CREATOR_INFO (Query creator info).

```go
func (c *Client) QueryVideos(ctx context.Context, in QueryVideosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in QueryVideosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

QueryVideos executes TIKTOK_QUERY_VIDEOS (Query videos).

```go
func (c *Client) RecentVideosSummary(ctx context.Context, in RecentVideosInput) (RecentVideosResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in RecentVideosInput`
- **Retornos:** `RecentVideosResult`, `error`

RecentVideosSummary lists the authenticated creator's public videos (or uses
explicit VideoIDs) and queries their detailed metrics in batches of up to 20
IDs per TIKTOK_QUERY_VIDEOS call.

When MaxVideos cuts in the middle of a page, Truncated is set to true and
NextCursor is cleared so callers do not skip unread videos. If a pagination
cursor repeats, it stops and returns [ErrRepeatedCursor] alongside already
collected results.

```go
func (c *Client) RespondToCollabInvitation(ctx context.Context, in RespondToCollabInvitationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RespondToCollabInvitationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RespondToCollabInvitation executes TIKTOK_RESPOND_TO_COLLAB_INVITATION (Respond to collab invitation).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) UploadVideo(ctx context.Context, in UploadVideoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadVideoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadVideo executes TIKTOK_UPLOAD_VIDEO (Upload video).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) UploadVideoStream(ctx context.Context, in UploadVideoStreamInput) (UploadVideoStreamResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadVideoStreamInput`
- **Retornos:** `UploadVideoStreamResult`, `error`

UploadVideoStream streams Body to Composio storage without buffering the full
file in memory and invokes TIKTOK_UPLOAD_VIDEO.

When Publish is false (the default), the video is uploaded to the creator's
inbox as a draft (explicit publish=false) and direct-post options are
rejected before sending. When Publish is true, UploadVideoStream first calls
[Client.QueryCreatorInfo] and rejects any PrivacyLevel not allowed for the
authenticated account. This write operation is never retried automatically.

```go
func (c *Client) UploadVideos(ctx context.Context, in UploadVideosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadVideosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadVideos executes TIKTOK_UPLOAD_VIDEOS (Upload videos (batch)).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned TikTok toolkit version.

```go
func (c *Client) WaitPublishStatus(ctx context.Context, in WaitPublishStatusInput) (PublishStatusResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in WaitPublishStatusInput`
- **Retornos:** `PublishStatusResult`, `error`

WaitPublishStatus polls TIKTOK_FETCH_PUBLISH_STATUS with exponential backoff
until the job reaches a terminal state, MaxAttempts is reached, Timeout
elapses, or ctx is canceled.

PUBLISH_COMPLETE maps to [PublishStateReady] with nil error.
SEND_TO_USER_INBOX maps to [PublishStateInInbox] with nil error (the content
is in the creator's inbox as a draft and still requires completion in the
TikTok app). FAILED maps to [PublishStateFailed] and [ErrPublishFailed].
Non-terminal statuses that do not finish before Timeout, MaxAttempts, or ctx
cancellation return [PublishStateProcessing] and [ErrPublishPending].

#### `type DownloadUserDataParams` (struct)

```go
type DownloadUserDataParams struct {
	// RequestID: Int64 request ID returned by Add Data Request.
	RequestID string `json:"request_id"`
}
```

DownloadUserDataParams holds input parameters for [Client.DownloadUserData] (TIKTOK_DOWNLOAD_USER_DATA).

**Campos:**

- `RequestID` (`string`) — tag ``json:"request_id"``: RequestID: Int64 request ID returned by Add Data Request.

#### `type FetchPublishStatusParams` (struct)

```go
type FetchPublishStatusParams struct {
	// PublishID: The unique identifier (max 64 characters) returned from a video upload or photo post initialization.
	PublishID string `json:"publish_id"`
}
```

FetchPublishStatusParams holds input parameters for [Client.FetchPublishStatus] (TIKTOK_FETCH_PUBLISH_STATUS).

**Campos:**

- `PublishID` (`string`) — tag ``json:"publish_id"``: PublishID: The unique identifier (max 64 characters) returned from a video upload or photo post initialization.

#### `type GetCollabInvitationStatusParams` (struct)

```go
type GetCollabInvitationStatusParams struct {
	// ItemID: Positive video ID (int64), supplied as an exact decimal string.
	ItemID string `json:"item_id"`
}
```

GetCollabInvitationStatusParams holds input parameters for [Client.GetCollabInvitationStatus] (TIKTOK_GET_COLLAB_INVITATION_STATUS).

**Campos:**

- `ItemID` (`string`) — tag ``json:"item_id"``: ItemID: Positive video ID (int64), supplied as an exact decimal string.

#### `type GetOEmbedParams` (struct)

```go
type GetOEmbedParams struct {
	// URL: Public TikTok video or creator profile URL, such as https://www.tiktok.com/@scout2015/video/6718335390845095173 or...
	URL string `json:"url"`
}
```

GetOEmbedParams holds input parameters for [Client.GetOEmbed] (TIKTOK_GET_OEMBED).

**Campos:**

- `URL` (`string`) — tag ``json:"url"``: URL: Public TikTok video or creator profile URL, such as https://www.tiktok.com/@scout2015/video/6718335390845095173 or...

#### `type GetUserStatsParams` (struct)

```go
type GetUserStatsParams struct {
	// Fields: List of fields to retrieve.
	Fields []string `json:"fields,omitzero"`
}
```

GetUserStatsParams holds input parameters for [Client.GetUserStats] (TIKTOK_GET_USER_STATS).

**Campos:**

- `Fields` (`[]string`) — tag ``json:"fields,omitzero"``: Fields: List of fields to retrieve.

#### `type LeaveCollabInput` (struct)

```go
type LeaveCollabInput struct {
	// ItemID is the positive decimal post ID of the accepted collaboration (required).
	ItemID string
	// ConfirmLeave must be explicitly set to true because leaving a
	// collaboration is irreversible for that invitation.
	ConfirmLeave bool
}
```

LeaveCollabInput configures [Client.LeaveCollab].

**Campos:**

- `ItemID` (`string`): ItemID is the positive decimal post ID of the accepted collaboration (required).
- `ConfirmLeave` (`bool`): ConfirmLeave must be explicitly set to true because leaving a

#### `type LeaveCollabResult` (struct)

```go
type LeaveCollabResult struct {
	// ItemID is the collaboration post ID left by the creator.
	ItemID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by TIKTOK_LEAVE_COLLABORATION.
	Raw json.RawMessage
}
```

LeaveCollabResult reports the outcome of [Client.LeaveCollab].

**Campos:**

- `ItemID` (`string`): ItemID is the collaboration post ID left by the creator.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON data returned by TIKTOK_LEAVE_COLLABORATION.

**Métodos:**

```go
func (r LeaveCollabResult) GoString() string
```

- **Retornos:** `string`

GoString returns a redacted representation of r safe for %#v formatting.

```go
func (r LeaveCollabResult) String() string
```

- **Retornos:** `string`

String returns a concise summary of r without raw payload contents.

#### `type LeaveCollaborationParams` (struct)

```go
type LeaveCollaborationParams struct {
	// ItemID: Positive post ID (int64) of a collaboration the authorized creator has accepted.
	ItemID string `json:"item_id"`
}
```

LeaveCollaborationParams holds input parameters for [Client.LeaveCollaboration] (TIKTOK_LEAVE_COLLABORATION).

**Campos:**

- `ItemID` (`string`) — tag ``json:"item_id"``: ItemID: Positive post ID (int64) of a collaboration the authorized creator has accepted.

#### `type ListCollabInvitationsParams` (struct)

```go
type ListCollabInvitationsParams struct {
}
```

ListCollabInvitationsParams holds input parameters for [Client.ListCollabInvitations] (TIKTOK_LIST_COLLAB_INVITATIONS).

#### `type ListCollabPostsParams` (struct)

```go
type ListCollabPostsParams struct {
}
```

ListCollabPostsParams holds input parameters for [Client.ListCollabPosts] (TIKTOK_LIST_COLLAB_POSTS).

#### `type ListVideosParams` (struct)

```go
type ListVideosParams struct {
	// Cursor: Pagination cursor (UTC Unix timestamp in milliseconds) returned from previous call's response.
	Cursor *int64 `json:"cursor,omitzero"`
	// MaxCount: Maximum number of videos to retrieve per page.
	MaxCount *int64 `json:"max_count,omitzero"`
}
```

ListVideosParams holds input parameters for [Client.ListVideos] (TIKTOK_LIST_VIDEOS).

**Campos:**

- `Cursor` (`*int64`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor (UTC Unix timestamp in milliseconds) returned from previous call's response.
- `MaxCount` (`*int64`) — tag ``json:"max_count,omitzero"``: MaxCount: Maximum number of videos to retrieve per page.

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a TikTok [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every TikTok tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every TikTok
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio TikTok toolkit version
(default [DefaultVersion]).

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed TikTok tool slug.
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by the execution.
	Message string
	// Code is the upstream error code or reason extracted from the provider
	// payload when available.
	Code string
	// Status is the upstream HTTP status code when reported.
	Status int
	// Data holds the raw JSON data payload returned alongside the failure,
	// already redacted of request secrets by the Composio base client.
	Data json.RawMessage
	// Err is the underlying [*composio.ToolExecutionError].
	Err *composio.ToolExecutionError
}
```

ProviderError represents a failure that originated in the TikTok API
while executing a Composio TikTok tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream provider fields such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed TikTok tool slug.
- `LogID` (`string`): LogID is the Composio execution log identifier for debugging.
- `Message` (`string`): Message is the sanitized error message reported by the execution.
- `Code` (`string`): Code is the upstream error code or reason extracted from the provider
- `Status` (`int`): Status is the upstream HTTP status code when reported.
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

#### `type PublishPhotoParams` (struct)

```go
type PublishPhotoParams struct {
	// Title: Post title (<= 90 UTF-16 runes).
	Title string `json:"title,omitzero"`
	// PostMode: Use DIRECT_POST to publish immediately (requires video.publish), or MEDIA_UPLOAD to send to inbox for editing (requires video.upload).
	PostMode string `json:"post_mode,omitzero"`
	// Description: Post description (<= 4000 UTF-16 runes).
	Description string `json:"description,omitzero"`
	// PhotoImages: List of 1-35 publicly accessible HTTPS image URLs (JPG, JPEG, or WEBP format).
	PhotoImages []string `json:"photo_images"`
	// PrivacyLevel: Privacy levels accepted by TikTok's Content Posting API.
	PrivacyLevel string `json:"privacy_level,omitzero"`
	// AutoAddMusic: DIRECT_POST only.
	AutoAddMusic *bool `json:"auto_add_music,omitzero"`
	// DisableComment: DIRECT_POST only.
	DisableComment *bool `json:"disable_comment,omitzero"`
	// PhotoCoverIndex: Zero-based index (0 to len(photo_images)-1) indicating which image to use as the cover/thumbnail.
	PhotoCoverIndex int64 `json:"photo_cover_index"`
	// BrandContentToggle: DIRECT_POST only.
	BrandContentToggle *bool `json:"brand_content_toggle,omitzero"`
	// BrandOrganicToggle: DIRECT_POST only.
	BrandOrganicToggle *bool `json:"brand_organic_toggle,omitzero"`
}
```

PublishPhotoParams holds input parameters for [Client.PublishPhoto] (TIKTOK_POST_PHOTO).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Post title (<= 90 UTF-16 runes).
- `PostMode` (`string`) — tag ``json:"post_mode,omitzero"``: PostMode: Use DIRECT_POST to publish immediately (requires video.publish), or MEDIA_UPLOAD to send to inbox for editing (requires video.upload).
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Post description (<= 4000 UTF-16 runes).
- `PhotoImages` (`[]string`) — tag ``json:"photo_images"``: PhotoImages: List of 1-35 publicly accessible HTTPS image URLs (JPG, JPEG, or WEBP format).
- `PrivacyLevel` (`string`) — tag ``json:"privacy_level,omitzero"``: PrivacyLevel: Privacy levels accepted by TikTok's Content Posting API.
- `AutoAddMusic` (`*bool`) — tag ``json:"auto_add_music,omitzero"``: AutoAddMusic: DIRECT_POST only.
- `DisableComment` (`*bool`) — tag ``json:"disable_comment,omitzero"``: DisableComment: DIRECT_POST only.
- `PhotoCoverIndex` (`int64`) — tag ``json:"photo_cover_index"``: PhotoCoverIndex: Zero-based index (0 to len(photo_images)-1) indicating which image to use as the cover/thumbnail.
- `BrandContentToggle` (`*bool`) — tag ``json:"brand_content_toggle,omitzero"``: BrandContentToggle: DIRECT_POST only.
- `BrandOrganicToggle` (`*bool`) — tag ``json:"brand_organic_toggle,omitzero"``: BrandOrganicToggle: DIRECT_POST only.

#### `type PublishPhotosInput` (struct)

```go
type PublishPhotosInput struct {
	// PhotoURLs lists 1 to 35 publicly accessible HTTPS image URLs from a
	// TikTok-verified domain (required).
	PhotoURLs []string
	// CoverIndex is the zero-based index in PhotoURLs used as the cover image.
	CoverIndex int64
	// Mode selects MEDIA_UPLOAD (default, draft in inbox) or DIRECT_POST.
	Mode string
	// PrivacyLevel is required for DIRECT_POST and rejected for MEDIA_UPLOAD.
	PrivacyLevel string
	// Title is the optional photo post title (max 90 UTF-16 units). Sent verbatim.
	Title string
	// Description is the optional photo post description (max 4000 UTF-16 units). Sent verbatim.
	Description string
	// AutoAddMusic adds recommended music automatically (DIRECT_POST only).
	AutoAddMusic *bool
	// DisableComment disables comments when true (DIRECT_POST only).
	DisableComment *bool
	// BrandContentToggle marks paid third-party promotion (DIRECT_POST only).
	BrandContentToggle *bool
	// BrandOrganicToggle marks creator's own business promotion (DIRECT_POST only).
	BrandOrganicToggle *bool
}
```

PublishPhotosInput configures [Client.PublishPhotos].

**Campos:**

- `PhotoURLs` (`[]string`): PhotoURLs lists 1 to 35 publicly accessible HTTPS image URLs from a
- `CoverIndex` (`int64`): CoverIndex is the zero-based index in PhotoURLs used as the cover image.
- `Mode` (`string`): Mode selects MEDIA_UPLOAD (default, draft in inbox) or DIRECT_POST.
- `PrivacyLevel` (`string`): PrivacyLevel is required for DIRECT_POST and rejected for MEDIA_UPLOAD.
- `Title` (`string`): Title is the optional photo post title (max 90 UTF-16 units). Sent verbatim.
- `Description` (`string`): Description is the optional photo post description (max 4000 UTF-16 units). Sent verbatim.
- `AutoAddMusic` (`*bool`): AutoAddMusic adds recommended music automatically (DIRECT_POST only).
- `DisableComment` (`*bool`): DisableComment disables comments when true (DIRECT_POST only).
- `BrandContentToggle` (`*bool`): BrandContentToggle marks paid third-party promotion (DIRECT_POST only).
- `BrandOrganicToggle` (`*bool`): BrandOrganicToggle marks creator's own business promotion (DIRECT_POST only).

#### `type PublishPhotosResult` (struct)

```go
type PublishPhotosResult struct {
	// PublishID is the TikTok publish identifier used with [Client.WaitPublishStatus].
	PublishID string
	// Mode is the post mode sent to TikTok (MEDIA_UPLOAD or DIRECT_POST).
	Mode string
	// LogID is the Composio execution log identifier of the PublishPhoto call.
	LogID string
	// LogIDs holds the Composio execution log identifiers of all calls made.
	LogIDs []string
	// Raw preserves the original JSON data returned by TIKTOK_POST_PHOTO.
	Raw json.RawMessage
	// Raws preserves the raw JSON data returned by every call made.
	Raws []json.RawMessage
}
```

PublishPhotosResult reports the outcome of [Client.PublishPhotos].

**Campos:**

- `PublishID` (`string`): PublishID is the TikTok publish identifier used with [Client.WaitPublishStatus].
- `Mode` (`string`): Mode is the post mode sent to TikTok (MEDIA_UPLOAD or DIRECT_POST).
- `LogID` (`string`): LogID is the Composio execution log identifier of the PublishPhoto call.
- `LogIDs` (`[]string`): LogIDs holds the Composio execution log identifiers of all calls made.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON data returned by TIKTOK_POST_PHOTO.
- `Raws` (`[]json.RawMessage`): Raws preserves the raw JSON data returned by every call made.

**Métodos:**

```go
func (r PublishPhotosResult) GoString() string
```

- **Retornos:** `string`

GoString returns a redacted representation of r safe for %#v formatting.

```go
func (r PublishPhotosResult) String() string
```

- **Retornos:** `string`

String returns a concise summary of r without raw payload contents.

#### `type PublishStatusResult` (struct)

```go
type PublishStatusResult struct {
	// PublishID is the polled publish identifier.
	PublishID string
	// State is one of [PublishStateReady], [PublishStateInInbox],
	// [PublishStateProcessing], or [PublishStateFailed].
	State string
	// RawStatus is the exact status string returned by TikTok.
	RawStatus string
	// FailReason is the failure reason reported by TikTok when State is failed.
	FailReason string
	// PublicPostIDs holds exact decimal post IDs returned by TikTok when public.
	PublicPostIDs []string
	// UploadedBytes holds the uploaded byte count when reported by TikTok.
	UploadedBytes *int64
	// Attempts is the number of FetchPublishStatus calls executed.
	Attempts int
	// LogID is the Composio log ID of the latest FetchPublishStatus call.
	LogID string
	// LogIDs holds the Composio log IDs of all FetchPublishStatus calls.
	LogIDs []string
	// Raw is the raw JSON data of the latest FetchPublishStatus call.
	Raw json.RawMessage
	// Raws holds the raw JSON data of all FetchPublishStatus calls.
	Raws []json.RawMessage
}
```

PublishStatusResult reports the normalized state of a TikTok publish job.

**Campos:**

- `PublishID` (`string`): PublishID is the polled publish identifier.
- `State` (`string`): State is one of [PublishStateReady], [PublishStateInInbox],
- `RawStatus` (`string`): RawStatus is the exact status string returned by TikTok.
- `FailReason` (`string`): FailReason is the failure reason reported by TikTok when State is failed.
- `PublicPostIDs` (`[]string`): PublicPostIDs holds exact decimal post IDs returned by TikTok when public.
- `UploadedBytes` (`*int64`): UploadedBytes holds the uploaded byte count when reported by TikTok.
- `Attempts` (`int`): Attempts is the number of FetchPublishStatus calls executed.
- `LogID` (`string`): LogID is the Composio log ID of the latest FetchPublishStatus call.
- `LogIDs` (`[]string`): LogIDs holds the Composio log IDs of all FetchPublishStatus calls.
- `Raw` (`json.RawMessage`): Raw is the raw JSON data of the latest FetchPublishStatus call.
- `Raws` (`[]json.RawMessage`): Raws holds the raw JSON data of all FetchPublishStatus calls.

**Métodos:**

```go
func (r PublishStatusResult) GoString() string
```

- **Retornos:** `string`

GoString returns a redacted representation of r safe for %#v formatting.

```go
func (r PublishStatusResult) String() string
```

- **Retornos:** `string`

String returns a concise summary of r without raw payload contents.

#### `type PublishVideoParams` (struct)

```go
type PublishVideoParams struct {
	// Caption: Optional caption/title text for the video post.
	Caption string `json:"caption,omitzero"`
	// IsAigc: Set true to label the video as AI-generated content.
	IsAigc *bool `json:"is_aigc,omitzero"`
	// VideoURL: A publicly accessible URL of the video to publish.
	VideoURL string `json:"video_url"`
	// DisableDuet: Whether to disable duets on the video.
	DisableDuet *bool `json:"disable_duet,omitzero"`
	// PrivacyLevel: Privacy level selected by the user for the published video.
	PrivacyLevel string `json:"privacy_level"`
	// DisableStitch: Whether to disable stitches on the video.
	DisableStitch *bool `json:"disable_stitch,omitzero"`
	// DisableComment: Whether to disable comments on the video.
	DisableComment *bool `json:"disable_comment,omitzero"`
	// BrandContentToggle: Set true if the content is a paid partnership promoting a third-party business.
	BrandContentToggle *bool `json:"brand_content_toggle,omitzero"`
	// BrandOrganicToggle: Set true if the content promotes the creator's own business.
	BrandOrganicToggle *bool `json:"brand_organic_toggle,omitzero"`
	// VideoCoverTimestampMs: Timestamp in milliseconds to use as video cover/thumbnail.
	VideoCoverTimestampMs *int64 `json:"video_cover_timestamp_ms,omitzero"`
}
```

PublishVideoParams holds input parameters for [Client.PublishVideo] (TIKTOK_PUBLISH_VIDEO).

**Campos:**

- `Caption` (`string`) — tag ``json:"caption,omitzero"``: Caption: Optional caption/title text for the video post.
- `IsAigc` (`*bool`) — tag ``json:"is_aigc,omitzero"``: IsAigc: Set true to label the video as AI-generated content.
- `VideoURL` (`string`) — tag ``json:"video_url"``: VideoURL: A publicly accessible URL of the video to publish.
- `DisableDuet` (`*bool`) — tag ``json:"disable_duet,omitzero"``: DisableDuet: Whether to disable duets on the video.
- `PrivacyLevel` (`string`) — tag ``json:"privacy_level"``: PrivacyLevel: Privacy level selected by the user for the published video.
- `DisableStitch` (`*bool`) — tag ``json:"disable_stitch,omitzero"``: DisableStitch: Whether to disable stitches on the video.
- `DisableComment` (`*bool`) — tag ``json:"disable_comment,omitzero"``: DisableComment: Whether to disable comments on the video.
- `BrandContentToggle` (`*bool`) — tag ``json:"brand_content_toggle,omitzero"``: BrandContentToggle: Set true if the content is a paid partnership promoting a third-party business.
- `BrandOrganicToggle` (`*bool`) — tag ``json:"brand_organic_toggle,omitzero"``: BrandOrganicToggle: Set true if the content promotes the creator's own business.
- `VideoCoverTimestampMs` (`*int64`) — tag ``json:"video_cover_timestamp_ms,omitzero"``: VideoCoverTimestampMs: Timestamp in milliseconds to use as video cover/thumbnail.

#### `type QueryCreatorInfoParams` (struct)

```go
type QueryCreatorInfoParams struct {
}
```

QueryCreatorInfoParams holds input parameters for [Client.QueryCreatorInfo] (TIKTOK_QUERY_CREATOR_INFO).

#### `type QueryVideosParams` (struct)

```go
type QueryVideosParams struct {
	// VideoIDs: List of TikTok video IDs to fetch metadata for (1-20 per request).
	VideoIDs []string `json:"video_ids"`
}
```

QueryVideosParams holds input parameters for [Client.QueryVideos] (TIKTOK_QUERY_VIDEOS).

**Campos:**

- `VideoIDs` (`[]string`) — tag ``json:"video_ids"``: VideoIDs: List of TikTok video IDs to fetch metadata for (1-20 per request).

#### `type RecentVideosInput` (struct)

```go
type RecentVideosInput struct {
	// VideoIDs queries specific video IDs directly (skipping TIKTOK_LIST_VIDEOS).
	// When non-empty, Cursor, PageSize, MaxPages, and MaxVideos must be zero/nil.
	VideoIDs []string
	// Cursor is the optional pagination cursor for TIKTOK_LIST_VIDEOS.
	Cursor *int64
	// PageSize sets max_count per TIKTOK_LIST_VIDEOS page (1 to 20).
	PageSize int64
	// MaxPages limits the number of TIKTOK_LIST_VIDEOS pages read (default 1).
	MaxPages int
	// MaxVideos caps the total number of listed videos to inspect.
	MaxVideos int
}
```

RecentVideosInput configures [Client.RecentVideosSummary].

**Campos:**

- `VideoIDs` (`[]string`): VideoIDs queries specific video IDs directly (skipping TIKTOK_LIST_VIDEOS).
- `Cursor` (`*int64`): Cursor is the optional pagination cursor for TIKTOK_LIST_VIDEOS.
- `PageSize` (`int64`): PageSize sets max_count per TIKTOK_LIST_VIDEOS page (1 to 20).
- `MaxPages` (`int`): MaxPages limits the number of TIKTOK_LIST_VIDEOS pages read (default 1).
- `MaxVideos` (`int`): MaxVideos caps the total number of listed videos to inspect.

#### `type RecentVideosResult` (struct)

```go
type RecentVideosResult struct {
	// Videos holds the videos returned by TIKTOK_QUERY_VIDEOS (or partial
	// results collected before a failure).
	Videos []VideoSummary
	// MissingIDs lists requested video IDs not returned by TIKTOK_QUERY_VIDEOS.
	MissingIDs []string
	// NextCursor is the pagination cursor to continue listing when another full
	// page remains. It is nil when MaxVideos cut mid-page.
	NextCursor *int64
	// HasMore reports the last has_more value returned by TIKTOK_LIST_VIDEOS.
	HasMore *bool
	// Truncated is true when MaxPages or MaxVideos stopped listing before the end.
	Truncated bool
	// PagesFetched is the number of TIKTOK_LIST_VIDEOS pages read.
	PagesFetched int
	// LogIDs holds the Composio log IDs of all ListVideos and QueryVideos calls.
	LogIDs []string
	// Raws holds the raw JSON data of all ListVideos and QueryVideos calls.
	Raws []json.RawMessage
}
```

RecentVideosResult reports the videos and metrics collected by
[Client.RecentVideosSummary].

**Campos:**

- `Videos` (`[]VideoSummary`): Videos holds the videos returned by TIKTOK_QUERY_VIDEOS (or partial
- `MissingIDs` (`[]string`): MissingIDs lists requested video IDs not returned by TIKTOK_QUERY_VIDEOS.
- `NextCursor` (`*int64`): NextCursor is the pagination cursor to continue listing when another full
- `HasMore` (`*bool`): HasMore reports the last has_more value returned by TIKTOK_LIST_VIDEOS.
- `Truncated` (`bool`): Truncated is true when MaxPages or MaxVideos stopped listing before the end.
- `PagesFetched` (`int`): PagesFetched is the number of TIKTOK_LIST_VIDEOS pages read.
- `LogIDs` (`[]string`): LogIDs holds the Composio log IDs of all ListVideos and QueryVideos calls.
- `Raws` (`[]json.RawMessage`): Raws holds the raw JSON data of all ListVideos and QueryVideos calls.

**Métodos:**

```go
func (r RecentVideosResult) GoString() string
```

- **Retornos:** `string`

GoString returns a redacted representation of r safe for %#v formatting.

```go
func (r RecentVideosResult) String() string
```

- **Retornos:** `string`

String returns a concise summary of r without raw payload contents.

#### `type RespondToCollabInvitationParams` (struct)

```go
type RespondToCollabInvitationParams struct {
	// ItemID: Positive post ID from the selected invitation (int64), exposed as an exact decimal string.
	ItemID string `json:"item_id"`
	// InvitationDecision: The invited creator's explicit choice: integer 0 to accept or 1 to decline.
	InvitationDecision int64 `json:"invitation_decision"`
}
```

RespondToCollabInvitationParams holds input parameters for [Client.RespondToCollabInvitation] (TIKTOK_RESPOND_TO_COLLAB_INVITATION).

**Campos:**

- `ItemID` (`string`) — tag ``json:"item_id"``: ItemID: Positive post ID from the selected invitation (int64), exposed as an exact decimal string.
- `InvitationDecision` (`int64`) — tag ``json:"invitation_decision"``: InvitationDecision: The invited creator's explicit choice: integer 0 to accept or 1 to decline.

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

ToolResult holds the structured output returned by a Composio TikTok
tool execution.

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

#### `type UploadVideoParams` (struct)

```go
type UploadVideoParams struct {
	// Caption: Optional caption/title used when publish=true.
	Caption string `json:"caption,omitzero"`
	// IsAigc: Set true to label the video as AI-generated content.
	IsAigc *bool `json:"is_aigc,omitzero"`
	// Publish: If true, attempts to publish after upload using the returned publish_id.
	Publish *bool `json:"publish,omitzero"`
	// DisableDuet: Whether to disable duets on the video.
	DisableDuet *bool `json:"disable_duet,omitzero"`
	// PrivacyLevel: Privacy levels accepted by TikTok's Content Posting API.
	PrivacyLevel string `json:"privacy_level,omitzero"`
	// DisableStitch: Whether to disable stitches on the video.
	DisableStitch *bool `json:"disable_stitch,omitzero"`
	// FileToUpload: Video file to upload to TikTok.
	FileToUpload json.RawMessage `json:"file_to_upload"`
	// DisableComment: Whether to disable comments on the video.
	DisableComment *bool `json:"disable_comment,omitzero"`
	// ChunkSizeBytes: Optional chunk size for multipart uploads.
	ChunkSizeBytes *int64 `json:"chunk_size_bytes,omitzero"`
	// BrandContentToggle: Set true if the content is a paid partnership promoting a third-party business.
	BrandContentToggle *bool `json:"brand_content_toggle,omitzero"`
	// BrandOrganicToggle: Set true if the content promotes the creator's own business.
	BrandOrganicToggle *bool `json:"brand_organic_toggle,omitzero"`
	// VideoCoverTimestampMs: Timestamp in milliseconds to use as video cover/thumbnail (e.g., 1000 for 1 second into video).
	VideoCoverTimestampMs *int64 `json:"video_cover_timestamp_ms,omitzero"`
}
```

UploadVideoParams holds input parameters for [Client.UploadVideo] (TIKTOK_UPLOAD_VIDEO).

**Campos:**

- `Caption` (`string`) — tag ``json:"caption,omitzero"``: Caption: Optional caption/title used when publish=true.
- `IsAigc` (`*bool`) — tag ``json:"is_aigc,omitzero"``: IsAigc: Set true to label the video as AI-generated content.
- `Publish` (`*bool`) — tag ``json:"publish,omitzero"``: Publish: If true, attempts to publish after upload using the returned publish_id.
- `DisableDuet` (`*bool`) — tag ``json:"disable_duet,omitzero"``: DisableDuet: Whether to disable duets on the video.
- `PrivacyLevel` (`string`) — tag ``json:"privacy_level,omitzero"``: PrivacyLevel: Privacy levels accepted by TikTok's Content Posting API.
- `DisableStitch` (`*bool`) — tag ``json:"disable_stitch,omitzero"``: DisableStitch: Whether to disable stitches on the video.
- `FileToUpload` (`json.RawMessage`) — tag ``json:"file_to_upload"``: FileToUpload: Video file to upload to TikTok.
- `DisableComment` (`*bool`) — tag ``json:"disable_comment,omitzero"``: DisableComment: Whether to disable comments on the video.
- `ChunkSizeBytes` (`*int64`) — tag ``json:"chunk_size_bytes,omitzero"``: ChunkSizeBytes: Optional chunk size for multipart uploads.
- `BrandContentToggle` (`*bool`) — tag ``json:"brand_content_toggle,omitzero"``: BrandContentToggle: Set true if the content is a paid partnership promoting a third-party business.
- `BrandOrganicToggle` (`*bool`) — tag ``json:"brand_organic_toggle,omitzero"``: BrandOrganicToggle: Set true if the content promotes the creator's own business.
- `VideoCoverTimestampMs` (`*int64`) — tag ``json:"video_cover_timestamp_ms,omitzero"``: VideoCoverTimestampMs: Timestamp in milliseconds to use as video cover/thumbnail (e.g., 1000 for 1 second into video).

#### `type UploadVideoStreamInput` (struct)

```go
type UploadVideoStreamInput struct {
	// FileName is the video filename sent to Composio storage (required).
	FileName string
	// MIMEType is the video MIME type, such as "video/mp4" (required).
	MIMEType string
	// Body supplies the video bytes to upload in a stream (required).
	Body io.Reader
	// ContentLength is the optional exact byte length of Body. When provided and
	// the actual stream length differs, UploadVideoStream fails before uploading.
	ContentLength *int64
	// MD5 is the optional hex-encoded MD5 digest of Body.
	MD5 string
	// Publish selects direct posting when true. When false (default), the video
	// is always uploaded to the creator's inbox as a draft.
	Publish bool
	// PrivacyLevel is required when Publish is true and rejected when Publish is false.
	PrivacyLevel string
	// Caption is the optional video caption (max 2200 UTF-16 units), valid only
	// when Publish is true. Sent verbatim without trimming.
	Caption string
	// IsAIGC labels the video as AI-generated content (Publish=true only).
	IsAIGC *bool
	// DisableDuet disables duets when true (Publish=true only).
	DisableDuet *bool
	// DisableStitch disables stitches when true (Publish=true only).
	DisableStitch *bool
	// DisableComment disables comments when true (Publish=true only).
	DisableComment *bool
	// BrandContentToggle marks paid third-party promotion (Publish=true only).
	BrandContentToggle *bool
	// BrandOrganicToggle marks creator's own business promotion (Publish=true only).
	BrandOrganicToggle *bool
	// VideoCoverTimestampMS selects the cover frame timestamp in ms (Publish=true only).
	VideoCoverTimestampMS *int64
	// ChunkSizeBytes overrides TikTok's chunk size (5,000,000 to 64,000,000 bytes).
	ChunkSizeBytes *int64
}
```

UploadVideoStreamInput configures [Client.UploadVideoStream].

**Campos:**

- `FileName` (`string`): FileName is the video filename sent to Composio storage (required).
- `MIMEType` (`string`): MIMEType is the video MIME type, such as "video/mp4" (required).
- `Body` (`io.Reader`): Body supplies the video bytes to upload in a stream (required).
- `ContentLength` (`*int64`): ContentLength is the optional exact byte length of Body. When provided and
- `MD5` (`string`): MD5 is the optional hex-encoded MD5 digest of Body.
- `Publish` (`bool`): Publish selects direct posting when true. When false (default), the video
- `PrivacyLevel` (`string`): PrivacyLevel is required when Publish is true and rejected when Publish is false.
- `Caption` (`string`): Caption is the optional video caption (max 2200 UTF-16 units), valid only
- `IsAIGC` (`*bool`): IsAIGC labels the video as AI-generated content (Publish=true only).
- `DisableDuet` (`*bool`): DisableDuet disables duets when true (Publish=true only).
- `DisableStitch` (`*bool`): DisableStitch disables stitches when true (Publish=true only).
- `DisableComment` (`*bool`): DisableComment disables comments when true (Publish=true only).
- `BrandContentToggle` (`*bool`): BrandContentToggle marks paid third-party promotion (Publish=true only).
- `BrandOrganicToggle` (`*bool`): BrandOrganicToggle marks creator's own business promotion (Publish=true only).
- `VideoCoverTimestampMS` (`*int64`): VideoCoverTimestampMS selects the cover frame timestamp in ms (Publish=true only).
- `ChunkSizeBytes` (`*int64`): ChunkSizeBytes overrides TikTok's chunk size (5,000,000 to 64,000,000 bytes).

#### `type UploadVideoStreamResult` (struct)

```go
type UploadVideoStreamResult struct {
	// PublishID is the TikTok publish identifier used with [Client.WaitPublishStatus].
	PublishID string
	// Published reflects whether direct posting was requested (true) or inbox
	// draft upload was used (false).
	Published bool
	// S3Key is the Composio storage key assigned to the uploaded video file.
	S3Key string
	// LogID is the Composio execution log identifier of the upload call.
	LogID string
	// LogIDs holds the Composio execution log identifiers of all calls made
	// (including QueryCreatorInfo when Publish is true).
	LogIDs []string
	// Raw preserves the original JSON data returned by TIKTOK_UPLOAD_VIDEO.
	Raw json.RawMessage
	// Raws preserves the raw JSON data returned by every call made.
	Raws []json.RawMessage
}
```

UploadVideoStreamResult reports the outcome of [Client.UploadVideoStream].

**Campos:**

- `PublishID` (`string`): PublishID is the TikTok publish identifier used with [Client.WaitPublishStatus].
- `Published` (`bool`): Published reflects whether direct posting was requested (true) or inbox
- `S3Key` (`string`): S3Key is the Composio storage key assigned to the uploaded video file.
- `LogID` (`string`): LogID is the Composio execution log identifier of the upload call.
- `LogIDs` (`[]string`): LogIDs holds the Composio execution log identifiers of all calls made
- `Raw` (`json.RawMessage`): Raw preserves the original JSON data returned by TIKTOK_UPLOAD_VIDEO.
- `Raws` (`[]json.RawMessage`): Raws preserves the raw JSON data returned by every call made.

**Métodos:**

```go
func (r UploadVideoStreamResult) GoString() string
```

- **Retornos:** `string`

GoString returns a redacted representation of r safe for %#v formatting.

```go
func (r UploadVideoStreamResult) String() string
```

- **Retornos:** `string`

String returns a concise summary of r without raw payload contents.

#### `type UploadVideosParams` (struct)

```go
type UploadVideosParams struct {
	// Caption: Optional caption/title used when publish=true.
	Caption string `json:"caption,omitzero"`
	// IsAigc: Set true to label the videos as AI-generated content.
	IsAigc *bool `json:"is_aigc,omitzero"`
	// Publish: If true, attempts to publish after each upload using direct publish flow.
	Publish *bool `json:"publish,omitzero"`
	// MaxWorkers: Maximum number of parallel uploads.
	MaxWorkers *int64 `json:"max_workers,omitzero"`
	// DisableDuet: Whether to disable duets on the videos.
	DisableDuet *bool `json:"disable_duet,omitzero"`
	// PrivacyLevel: Privacy levels accepted by TikTok's Content Posting API.
	PrivacyLevel string `json:"privacy_level,omitzero"`
	// DisableStitch: Whether to disable stitches on the videos.
	DisableStitch *bool `json:"disable_stitch,omitzero"`
	// DisableComment: Whether to disable comments on the videos.
	DisableComment *bool `json:"disable_comment,omitzero"`
	// FilesToUpload: List of video files to upload to TikTok in parallel (at least one).
	FilesToUpload []json.RawMessage `json:"files_to_upload"`
	// ChunkSizeBytes: Optional chunk size for multipart uploads.
	ChunkSizeBytes *int64 `json:"chunk_size_bytes,omitzero"`
	// BrandContentToggle: Set true if the content is a paid partnership promoting a third-party business.
	BrandContentToggle *bool `json:"brand_content_toggle,omitzero"`
	// BrandOrganicToggle: Set true if the content promotes the creator's own business.
	BrandOrganicToggle *bool `json:"brand_organic_toggle,omitzero"`
	// VideoCoverTimestampMs: Timestamp in milliseconds to use as video cover/thumbnail.
	VideoCoverTimestampMs *int64 `json:"video_cover_timestamp_ms,omitzero"`
}
```

UploadVideosParams holds input parameters for [Client.UploadVideos] (TIKTOK_UPLOAD_VIDEOS).

**Campos:**

- `Caption` (`string`) — tag ``json:"caption,omitzero"``: Caption: Optional caption/title used when publish=true.
- `IsAigc` (`*bool`) — tag ``json:"is_aigc,omitzero"``: IsAigc: Set true to label the videos as AI-generated content.
- `Publish` (`*bool`) — tag ``json:"publish,omitzero"``: Publish: If true, attempts to publish after each upload using direct publish flow.
- `MaxWorkers` (`*int64`) — tag ``json:"max_workers,omitzero"``: MaxWorkers: Maximum number of parallel uploads.
- `DisableDuet` (`*bool`) — tag ``json:"disable_duet,omitzero"``: DisableDuet: Whether to disable duets on the videos.
- `PrivacyLevel` (`string`) — tag ``json:"privacy_level,omitzero"``: PrivacyLevel: Privacy levels accepted by TikTok's Content Posting API.
- `DisableStitch` (`*bool`) — tag ``json:"disable_stitch,omitzero"``: DisableStitch: Whether to disable stitches on the videos.
- `DisableComment` (`*bool`) — tag ``json:"disable_comment,omitzero"``: DisableComment: Whether to disable comments on the videos.
- `FilesToUpload` (`[]json.RawMessage`) — tag ``json:"files_to_upload"``: FilesToUpload: List of video files to upload to TikTok in parallel (at least one).
- `ChunkSizeBytes` (`*int64`) — tag ``json:"chunk_size_bytes,omitzero"``: ChunkSizeBytes: Optional chunk size for multipart uploads.
- `BrandContentToggle` (`*bool`) — tag ``json:"brand_content_toggle,omitzero"``: BrandContentToggle: Set true if the content is a paid partnership promoting a third-party business.
- `BrandOrganicToggle` (`*bool`) — tag ``json:"brand_organic_toggle,omitzero"``: BrandOrganicToggle: Set true if the content promotes the creator's own business.
- `VideoCoverTimestampMs` (`*int64`) — tag ``json:"video_cover_timestamp_ms,omitzero"``: VideoCoverTimestampMs: Timestamp in milliseconds to use as video cover/thumbnail.

#### `type VideoSummary` (struct)

```go
type VideoSummary struct {
	// ID is the exact decimal TikTok video identifier.
	ID string
	// Title is the video title when present.
	Title string
	// Description is the video description when present.
	Description string
	// ShareURL is the public TikTok video link when present.
	ShareURL string
	// CoverImageURL is the cover thumbnail URL when present.
	CoverImageURL string
	// CreateTime is the Unix creation timestamp in seconds when present.
	CreateTime *int64
	// DurationSec is the video duration in seconds when present.
	DurationSec *int64
	// ViewCount is the view count when present.
	ViewCount *int64
	// LikeCount is the like count when present.
	LikeCount *int64
	// CommentCount is the comment count when present.
	CommentCount *int64
	// ShareCount is the share count when present.
	ShareCount *int64
	// Raw preserves the original JSON object returned for this video.
	Raw json.RawMessage
}
```

VideoSummary holds normalized metadata and metrics for one TikTok video.
Absent numeric fields are nil rather than zero.

**Campos:**

- `ID` (`string`): ID is the exact decimal TikTok video identifier.
- `Title` (`string`): Title is the video title when present.
- `Description` (`string`): Description is the video description when present.
- `ShareURL` (`string`): ShareURL is the public TikTok video link when present.
- `CoverImageURL` (`string`): CoverImageURL is the cover thumbnail URL when present.
- `CreateTime` (`*int64`): CreateTime is the Unix creation timestamp in seconds when present.
- `DurationSec` (`*int64`): DurationSec is the video duration in seconds when present.
- `ViewCount` (`*int64`): ViewCount is the view count when present.
- `LikeCount` (`*int64`): LikeCount is the like count when present.
- `CommentCount` (`*int64`): CommentCount is the comment count when present.
- `ShareCount` (`*int64`): ShareCount is the share count when present.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON object returned for this video.

**Métodos:**

```go
func (v VideoSummary) GoString() string
```

- **Retornos:** `string`

GoString returns a redacted representation of v safe for %#v formatting.

```go
func (v VideoSummary) String() string
```

- **Retornos:** `string`

String returns a concise summary of v without raw payload contents.

#### `type WaitPublishStatusInput` (struct)

```go
type WaitPublishStatusInput struct {
	// PublishID is the identifier returned by UploadVideoStream, PublishPhotos, or
	// PublishVideo (required).
	PublishID string
	// Timeout limits the total polling time (defaults to [DefaultPublishTimeout]).
	Timeout time.Duration
	// InitialInterval sets the first sleep duration between polls (defaults to
	// [DefaultPublishInitialInterval], backing off up to [MaxPublishPollInterval]).
	InitialInterval time.Duration
	// MaxAttempts caps the number of FetchPublishStatus calls (0 = until Timeout or ctx).
	MaxAttempts int
}
```

WaitPublishStatusInput configures [Client.WaitPublishStatus].

**Campos:**

- `PublishID` (`string`): PublishID is the identifier returned by UploadVideoStream, PublishPhotos, or
- `Timeout` (`time.Duration`): Timeout limits the total polling time (defaults to [DefaultPublishTimeout]).
- `InitialInterval` (`time.Duration`): InitialInterval sets the first sleep duration between polls (defaults to
- `MaxAttempts` (`int`): MaxAttempts caps the number of FetchPublishStatus calls (0 = until Timeout or ctx).

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/tiktok/examples/oembed"
```

Command oembed fetches public TikTok embed HTML and metadata for a video or
creator profile URL using TIKTOK_GET_OEMBED.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/tiktok/examples/post-photos"
```

Command post-photos uploads a photo carousel (1 to 35 HTTPS URLs) to TikTok
and polls its publish status.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/tiktok/examples/recent-videos"
```

Command recent-videos lists the creator's recent public TikTok videos and
queries their metrics in batches of up to 20 IDs.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/tiktok/examples/upload-batch"
```

Command upload-batch sends multiple pre-uploaded video file descriptors to
TikTok's inbox concurrently via TIKTOK_UPLOAD_VIDEOS.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/tiktok/examples/upload-draft"
```

Command upload-draft streams a local video file to the creator's TikTok inbox
as a draft and polls its status until it arrives in the inbox.

