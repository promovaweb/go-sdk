# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/youtube`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 131 tipo(s), 5 função(ões), 130 método(s), 120 constante(s), 7 variável(is)

## Pacote `youtube`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/youtube"
```

Package youtube provides a typed Go client for Composio YouTube
toolkit actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].

A Composio account, API key, and a connected YouTube account are required.

# Quick Start

Use [NewClientFromEnv] to create both the Composio base connection and the
YouTube client from environment variables, or pass an existing
[*composio.Client] to [NewClient] when sharing one Composio connection
across multiple toolkits.

# Pinned Toolkit Version

By default, every call pins [DefaultVersion] ("20261221_00"). Use
[WithVersion] or COMPOSIO_YOUTUBE_VERSION to override the toolkit version.

# Errors and Safety

Upstream YouTube API failures returned through Composio are wrapped in
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
while Composio platform failures remain [*composio.ToolExecutionError]
(matching [composio.ErrToolExecution]). Write and destructive actions are
never retried automatically.

### Constantes

- `DefaultVersion` = `"20261221_00"`: DefaultVersion is the pinned Composio YouTube toolkit version used by
- `MaxCaptionBytes` (`int64`) = `100 * 1024 * 1024`: MaxCaptionBytes is the 100 MiB file size ceiling enforced by YouTube for
- `MaxVideoStatsBatchSize` = `50`: MaxVideoStatsBatchSize is the maximum number of video IDs accepted per
- `PrivacyPrivate` = `"private"`: PrivacyPrivate restricts the video to the uploader and explicitly shared users.
- `PrivacyPublic` = `"public"`: PrivacyPublic publishes the video publicly on the channel.
- `PrivacyUnlisted` = `"unlisted"`: PrivacyUnlisted makes the video reachable by direct link without listing it publicly.
- `SlugAddVideoToPlaylist` = `"YOUTUBE_ADD_VIDEO_TO_PLAYLIST"`: SlugAddVideoToPlaylist is the Composio tool slug for Add Video to Playlist.
- `SlugBatchGetVideoStats` = `"YOUTUBE_BATCH_GET_VIDEO_STATS"`: SlugBatchGetVideoStats is the Composio tool slug for Batch Get Video Stats.
- `SlugBindLiveBroadcast` = `"YOUTUBE_BIND_LIVE_BROADCAST"`: SlugBindLiveBroadcast is the Composio tool slug for Bind Live Broadcast.
- `SlugCreateAbuseReport` = `"YOUTUBE_CREATE_ABUSE_REPORT"`: SlugCreateAbuseReport is the Composio tool slug for Create Abuse Report.
- `SlugCreateAnalyticsGroup` = `"YOUTUBE_CREATE_ANALYTICS_GROUP"`: SlugCreateAnalyticsGroup is the Composio tool slug for Create Analytics Group.
- `SlugCreateAnalyticsGroupItem` = `"YOUTUBE_CREATE_ANALYTICS_GROUP_ITEM"`: SlugCreateAnalyticsGroupItem is the Composio tool slug for Create Analytics Group Item.
- `SlugCreateChannelSection` = `"YOUTUBE_CREATE_CHANNEL_SECTION"`: SlugCreateChannelSection is the Composio tool slug for Insert Channel Section.
- `SlugCreateComment` = `"YOUTUBE_POST_COMMENT"`: SlugCreateComment is the Composio tool slug for Post Comment on Video.
- `SlugCreateCommentReply` = `"YOUTUBE_CREATE_COMMENT_REPLY"`: SlugCreateCommentReply is the Composio tool slug for Insert Comment Reply.
- `SlugCreateLiveBroadcast` = `"YOUTUBE_CREATE_LIVE_BROADCAST"`: SlugCreateLiveBroadcast is the Composio tool slug for Create Live Broadcast.
- `SlugCreateLiveChatBan` = `"YOUTUBE_CREATE_LIVE_CHAT_BAN"`: SlugCreateLiveChatBan is the Composio tool slug for Create Live Chat Ban.
- `SlugCreateLiveChatMessage` = `"YOUTUBE_CREATE_LIVE_CHAT_MESSAGE"`: SlugCreateLiveChatMessage is the Composio tool slug for Create Live Chat Message.
- `SlugCreateLiveChatModerator` = `"YOUTUBE_CREATE_LIVE_CHAT_MODERATOR"`: SlugCreateLiveChatModerator is the Composio tool slug for Create Live Chat Moderator.
- `SlugCreateLiveStream` = `"YOUTUBE_CREATE_LIVE_STREAM"`: SlugCreateLiveStream is the Composio tool slug for Create YouTube Live Stream.
- `SlugCreatePlaylist` = `"YOUTUBE_CREATE_PLAYLIST"`: SlugCreatePlaylist is the Composio tool slug for Create Playlist.
- `SlugCreatePlaylistImage` = `"YOUTUBE_CREATE_PLAYLIST_IMAGE"`: SlugCreatePlaylistImage is the Composio tool slug for Create Playlist Image.
- `SlugCreatePost` = `"YOUTUBE_CREATE_POST"`: SlugCreatePost is the Composio tool slug for Create YouTube Post.
- `SlugCreateReportingJob` = `"YOUTUBE_CREATE_REPORTING_JOB"`: SlugCreateReportingJob is the Composio tool slug for Create YouTube Reporting Job.
- `SlugCreateTestItem` = `"YOUTUBE_CREATE_TEST_ITEM"`: SlugCreateTestItem is the Composio tool slug for Create Test Item.
- `SlugCreateThirdPartyLink` = `"YOUTUBE_CREATE_THIRD_PARTY_LINK"`: SlugCreateThirdPartyLink is the Composio tool slug for Create YouTube Third Party Link.
- `SlugDeleteAnalyticsGroup` = `"YOUTUBE_DELETE_ANALYTICS_GROUP"`: SlugDeleteAnalyticsGroup is the Composio tool slug for Delete Analytics Group.
- `SlugDeleteAnalyticsGroupItem` = `"YOUTUBE_DELETE_ANALYTICS_GROUP_ITEM"`: SlugDeleteAnalyticsGroupItem is the Composio tool slug for Delete Analytics Group Item.
- `SlugDeleteCaptionTrack` = `"YOUTUBE_DELETE_CAPTION_TRACK"`: SlugDeleteCaptionTrack is the Composio tool slug for Delete caption track.
- `SlugDeleteChannelSection` = `"YOUTUBE_DELETE_CHANNEL_SECTION"`: SlugDeleteChannelSection is the Composio tool slug for Delete Channel Section.
- `SlugDeleteComment` = `"YOUTUBE_DELETE_COMMENT"`: SlugDeleteComment is the Composio tool slug for Delete Comment.
- `SlugDeleteLiveBroadcast` = `"YOUTUBE_DELETE_LIVE_BROADCAST"`: SlugDeleteLiveBroadcast is the Composio tool slug for Delete Live Broadcast.
- `SlugDeleteLiveChatBan` = `"YOUTUBE_DELETE_LIVE_CHAT_BAN"`: SlugDeleteLiveChatBan is the Composio tool slug for Delete Live Chat Ban.
- `SlugDeleteLiveChatMessage` = `"YOUTUBE_DELETE_LIVE_CHAT_MESSAGE"`: SlugDeleteLiveChatMessage is the Composio tool slug for Delete Live Chat Message.
- `SlugDeleteLiveChatModerator` = `"YOUTUBE_DELETE_LIVE_CHAT_MODERATOR"`: SlugDeleteLiveChatModerator is the Composio tool slug for Delete Live Chat Moderator.
- `SlugDeleteLiveStream` = `"YOUTUBE_DELETE_LIVE_STREAM"`: SlugDeleteLiveStream is the Composio tool slug for Delete Live Stream.
- `SlugDeletePlaylist` = `"YOUTUBE_DELETE_PLAYLIST"`: SlugDeletePlaylist is the Composio tool slug for Delete Playlist.
- `SlugDeletePlaylistImage` = `"YOUTUBE_DELETE_PLAYLIST_IMAGE"`: SlugDeletePlaylistImage is the Composio tool slug for Delete Playlist Image.
- `SlugDeletePlaylistItem` = `"YOUTUBE_DELETE_PLAYLIST_ITEM"`: SlugDeletePlaylistItem is the Composio tool slug for Delete Playlist Item.
- `SlugDeletePost` = `"YOUTUBE_DELETE_POST"`: SlugDeletePost is the Composio tool slug for Delete Post.
- `SlugDeleteReportingJob` = `"YOUTUBE_DELETE_REPORTING_JOB"`: SlugDeleteReportingJob is the Composio tool slug for Delete YouTube Reporting Job.
- `SlugDeleteThirdPartyLink` = `"YOUTUBE_DELETE_THIRD_PARTY_LINK"`: SlugDeleteThirdPartyLink is the Composio tool slug for Delete Third Party Link.
- `SlugDeleteVideo` = `"YOUTUBE_DELETE_VIDEO"`: SlugDeleteVideo is the Composio tool slug for Delete Video.
- `SlugDownloadReportingMedia` = `"YOUTUBE_DOWNLOAD_REPORTING_MEDIA"`: SlugDownloadReportingMedia is the Composio tool slug for Download YouTube Reporting Media.
- `SlugGetChannelActivities` = `"YOUTUBE_GET_CHANNEL_ACTIVITIES"`: SlugGetChannelActivities is the Composio tool slug for Get Channel Activities.
- `SlugGetChannelIDByHandle` = `"YOUTUBE_GET_CHANNEL_ID_BY_HANDLE"`: SlugGetChannelIDByHandle is the Composio tool slug for Get channel ID by handle.
- `SlugGetChannelStatistics` = `"YOUTUBE_GET_CHANNEL_STATISTICS"`: SlugGetChannelStatistics is the Composio tool slug for Get Channel Statistics.
- `SlugGetJobReport` = `"YOUTUBE_GET_JOB_REPORT"`: SlugGetJobReport is the Composio tool slug for Get YouTube Job Report.
- `SlugGetPlaylistsByID` = `"YOUTUBE_GET_PLAYLISTS_BY_ID"`: SlugGetPlaylistsByID is the Composio tool slug for Get Playlists by ID.
- `SlugGetReportingJob` = `"YOUTUBE_GET_REPORTING_JOB"`: SlugGetReportingJob is the Composio tool slug for Get YouTube Reporting Job.
- `SlugGetVideoDetailsBatch` = `"YOUTUBE_GET_VIDEO_DETAILS_BATCH"`: SlugGetVideoDetailsBatch is the Composio tool slug for Video Details Batch.
- `SlugGetVideoRating` = `"YOUTUBE_GET_VIDEO_RATING"`: SlugGetVideoRating is the Composio tool slug for Get Video Rating.
- `SlugGetVideoTrainability` = `"YOUTUBE_GET_VIDEO_TRAINABILITY"`: SlugGetVideoTrainability is the Composio tool slug for Get Video Trainability.
- `SlugInsertLiveBroadcastCuepoint` = `"YOUTUBE_INSERT_LIVE_BROADCAST_CUEPOINT"`: SlugInsertLiveBroadcastCuepoint is the Composio tool slug for Insert Live Broadcast Cuepoint.
- `SlugListAnalyticsGroupItems` = `"YOUTUBE_LIST_ANALYTICS_GROUP_ITEMS"`: SlugListAnalyticsGroupItems is the Composio tool slug for List Analytics Group Items.
- `SlugListAnalyticsGroups` = `"YOUTUBE_LIST_ANALYTICS_GROUPS"`: SlugListAnalyticsGroups is the Composio tool slug for List Analytics Groups.
- `SlugListCaptionTracks` = `"YOUTUBE_LIST_CAPTION_TRACK"`: SlugListCaptionTracks is the Composio tool slug for List captions.
- `SlugListChannelMembers` = `"YOUTUBE_LIST_CHANNEL_MEMBERS"`: SlugListChannelMembers is the Composio tool slug for List Channel Members.
- `SlugListChannelSections` = `"YOUTUBE_LIST_CHANNEL_SECTIONS"`: SlugListChannelSections is the Composio tool slug for List Channel Sections.
- `SlugListChannelVideos` = `"YOUTUBE_LIST_CHANNEL_VIDEOS"`: SlugListChannelVideos is the Composio tool slug for List channel videos.
- `SlugListChannels` = `"YOUTUBE_LIST_CHANNELS"`: SlugListChannels is the Composio tool slug for List Channels.
- `SlugListCommentReplies` = `"YOUTUBE_LIST_COMMENTS"`: SlugListCommentReplies is the Composio tool slug for List Comments.
- `SlugListCommentThreads` = `"YOUTUBE_LIST_COMMENT_THREADS2"`: SlugListCommentThreads is the Composio tool slug for List Comment Threads.
- `SlugListCommentThreadsLegacy` = `"YOUTUBE_LIST_COMMENT_THREADS"`: SlugListCommentThreadsLegacy is the Composio tool slug for List Comment Threads (Deprecated).
- `SlugListI18nLanguages` = `"YOUTUBE_LIST_I18N_LANGUAGES"`: SlugListI18nLanguages is the Composio tool slug for List I18n Languages.
- `SlugListI18nRegions` = `"YOUTUBE_LIST_I18N_REGIONS"`: SlugListI18nRegions is the Composio tool slug for List I18n Regions.
- `SlugListJobReports` = `"YOUTUBE_LIST_JOB_REPORTS"`: SlugListJobReports is the Composio tool slug for List YouTube Job Reports.
- `SlugListLiveBroadcasts` = `"YOUTUBE_LIST_LIVE_BROADCASTS"`: SlugListLiveBroadcasts is the Composio tool slug for List Live Broadcasts.
- `SlugListLiveChatMessages` = `"YOUTUBE_LIST_LIVE_CHAT_MESSAGES"`: SlugListLiveChatMessages is the Composio tool slug for List Live Chat Messages.
- `SlugListLiveChatModerators` = `"YOUTUBE_LIST_LIVE_CHAT_MODERATORS"`: SlugListLiveChatModerators is the Composio tool slug for List Live Chat Moderators.
- `SlugListLiveStreams` = `"YOUTUBE_LIST_LIVE_STREAMS"`: SlugListLiveStreams is the Composio tool slug for List Live Streams.
- `SlugListMembershipLevels` = `"YOUTUBE_LIST_MEMBERSHIP_LEVELS"`: SlugListMembershipLevels is the Composio tool slug for List Membership Levels.
- `SlugListMostPopularVideos` = `"YOUTUBE_LIST_MOST_POPULAR_VIDEOS"`: SlugListMostPopularVideos is the Composio tool slug for List Most Popular Videos.
- `SlugListPlaylistImages` = `"YOUTUBE_LIST_PLAYLIST_IMAGES"`: SlugListPlaylistImages is the Composio tool slug for List Playlist Images.
- `SlugListPlaylistItems` = `"YOUTUBE_LIST_PLAYLIST_ITEMS"`: SlugListPlaylistItems is the Composio tool slug for List Playlist Items.
- `SlugListPosts` = `"YOUTUBE_LIST_POSTS"`: SlugListPosts is the Composio tool slug for List Posts.
- `SlugListRatedVideos` = `"YOUTUBE_LIST_RATED_VIDEOS"`: SlugListRatedVideos is the Composio tool slug for List Rated Videos.
- `SlugListReportTypes` = `"YOUTUBE_LIST_REPORT_TYPES"`: SlugListReportTypes is the Composio tool slug for List YouTube Report Types.
- `SlugListReportingJobs` = `"YOUTUBE_LIST_REPORTING_JOBS"`: SlugListReportingJobs is the Composio tool slug for List YouTube Reporting Jobs.
- `SlugListSuperChatEvents` = `"YOUTUBE_LIST_SUPER_CHAT_EVENTS"`: SlugListSuperChatEvents is the Composio tool slug for List Super Chat Events.
- `SlugListThirdPartyLinks` = `"YOUTUBE_LIST_THIRD_PARTY_LINKS"`: SlugListThirdPartyLinks is the Composio tool slug for List Third Party Links.
- `SlugListUserPlaylists` = `"YOUTUBE_LIST_USER_PLAYLISTS"`: SlugListUserPlaylists is the Composio tool slug for List user playlists.
- `SlugListUserSubscriptions` = `"YOUTUBE_LIST_USER_SUBSCRIPTIONS"`: SlugListUserSubscriptions is the Composio tool slug for List user subscriptions.
- `SlugListVideoAbuseReportReasons` = `"YOUTUBE_LIST_VIDEO_ABUSE_REPORT_REASONS"`: SlugListVideoAbuseReportReasons is the Composio tool slug for List Video Abuse Report Reasons.
- `SlugListVideoCategories` = `"YOUTUBE_LIST_VIDEO_CATEGORIES"`: SlugListVideoCategories is the Composio tool slug for List Video Categories.
- `SlugLoadCaptions` = `"YOUTUBE_LOAD_CAPTIONS"`: SlugLoadCaptions is the Composio tool slug for Download YouTube caption track.
- `SlugMarkCommentAsSpam` = `"YOUTUBE_MARK_COMMENT_AS_SPAM"`: SlugMarkCommentAsSpam is the Composio tool slug for Mark Comment as Spam.
- `SlugMultipartUploadVideo` = `"YOUTUBE_MULTIPART_UPLOAD_VIDEO"`: SlugMultipartUploadVideo is the Composio tool slug for Multipart upload video.
- `SlugQueryAnalytics` = `"YOUTUBE_QUERY_ANALYTICS"`: SlugQueryAnalytics is the Composio tool slug for Query YouTube Analytics.
- `SlugRateVideo` = `"YOUTUBE_RATE_VIDEO"`: SlugRateVideo is the Composio tool slug for Rate Video.
- `SlugReportVideoAbuse` = `"YOUTUBE_REPORT_VIDEO_ABUSE"`: SlugReportVideoAbuse is the Composio tool slug for Report Video for Abuse.
- `SlugSearch` = `"YOUTUBE_SEARCH_YOU_TUBE"`: SlugSearch is the Composio tool slug for Search YouTube.
- `SlugSetChannelWatermark` = `"YOUTUBE_SET_CHANNEL_WATERMARK"`: SlugSetChannelWatermark is the Composio tool slug for Set Channel Watermark.
- `SlugSetCommentModerationStatus` = `"YOUTUBE_SET_COMMENT_MODERATION_STATUS"`: SlugSetCommentModerationStatus is the Composio tool slug for Set Comment Moderation Status.
- `SlugStreamLiveChatMessages` = `"YOUTUBE_STREAM_LIVE_CHAT_MESSAGES"`: SlugStreamLiveChatMessages is the Composio tool slug for Stream Live Chat Messages.
- `SlugSubscribeChannel` = `"YOUTUBE_SUBSCRIBE_CHANNEL"`: SlugSubscribeChannel is the Composio tool slug for Subscribe to channel.
- `SlugTransitionLiveBroadcast` = `"YOUTUBE_TRANSITION_LIVE_BROADCAST"`: SlugTransitionLiveBroadcast is the Composio tool slug for Transition Live Broadcast.
- `SlugTransitionLiveChatMessage` = `"YOUTUBE_TRANSITION_LIVE_CHAT_MESSAGE"`: SlugTransitionLiveChatMessage is the Composio tool slug for Transition Live Chat Message.
- `SlugUnsetChannelWatermark` = `"YOUTUBE_UNSET_CHANNEL_WATERMARK"`: SlugUnsetChannelWatermark is the Composio tool slug for Unset Channel Watermark.
- `SlugUnsubscribeChannel` = `"YOUTUBE_UNSUBSCRIBE_CHANNEL"`: SlugUnsubscribeChannel is the Composio tool slug for Unsubscribe from channel.
- `SlugUpdateAnalyticsGroup` = `"YOUTUBE_UPDATE_ANALYTICS_GROUP"`: SlugUpdateAnalyticsGroup is the Composio tool slug for Update Analytics Group.
- `SlugUpdateCaption` = `"YOUTUBE_UPDATE_CAPTION"`: SlugUpdateCaption is the Composio tool slug for Update caption track.
- `SlugUpdateChannel` = `"YOUTUBE_UPDATE_CHANNEL"`: SlugUpdateChannel is the Composio tool slug for Update channel.
- `SlugUpdateChannelSection` = `"YOUTUBE_UPDATE_CHANNEL_SECTION"`: SlugUpdateChannelSection is the Composio tool slug for Update Channel Section.
- `SlugUpdateComment` = `"YOUTUBE_UPDATE_COMMENT"`: SlugUpdateComment is the Composio tool slug for Update Comment.
- `SlugUpdateLiveBroadcast` = `"YOUTUBE_UPDATE_LIVE_BROADCAST"`: SlugUpdateLiveBroadcast is the Composio tool slug for Update Live Broadcast.
- `SlugUpdateLiveStream` = `"YOUTUBE_UPDATE_LIVE_STREAM"`: SlugUpdateLiveStream is the Composio tool slug for Update Live Stream.
- `SlugUpdatePlaylist` = `"YOUTUBE_UPDATE_PLAYLIST"`: SlugUpdatePlaylist is the Composio tool slug for Update Playlist.
- `SlugUpdatePlaylistImage` = `"YOUTUBE_UPDATE_PLAYLIST_IMAGE"`: SlugUpdatePlaylistImage is the Composio tool slug for Update Playlist Image.
- `SlugUpdatePlaylistItem` = `"YOUTUBE_UPDATE_PLAYLIST_ITEM"`: SlugUpdatePlaylistItem is the Composio tool slug for Update Playlist Item.
- `SlugUpdatePost` = `"YOUTUBE_UPDATE_POST"`: SlugUpdatePost is the Composio tool slug for Update Post.
- `SlugUpdateThirdPartyLink` = `"YOUTUBE_UPDATE_THIRD_PARTY_LINK"`: SlugUpdateThirdPartyLink is the Composio tool slug for Update Third Party Link.
- `SlugUpdateThumbnail` = `"YOUTUBE_UPDATE_THUMBNAIL"`: SlugUpdateThumbnail is the Composio tool slug for Update thumbnail.
- `SlugUpdateVideo` = `"YOUTUBE_UPDATE_VIDEO"`: SlugUpdateVideo is the Composio tool slug for Update video.
- `SlugUploadCaptionMedia` = `"YOUTUBE_UPLOAD_CAPTION_MEDIA"`: SlugUploadCaptionMedia is the Composio tool slug for Upload caption media.
- `SlugUploadCaptionTrack` = `"YOUTUBE_UPLOAD_CAPTION_TRACK"`: SlugUploadCaptionTrack is the Composio tool slug for Upload caption track.
- `SlugUploadChannelBanner` = `"YOUTUBE_UPLOAD_CHANNEL_BANNER"`: SlugUploadChannelBanner is the Composio tool slug for Upload channel banner.
- `SlugUploadPostImage` = `"YOUTUBE_UPLOAD_POST_IMAGE"`: SlugUploadPostImage is the Composio tool slug for Upload YouTube Post Image.
- `SlugUploadVideo` = `"YOUTUBE_UPLOAD_VIDEO"`: SlugUploadVideo is the Composio tool slug for Upload video.
- `Version` = `"0.2.0"`: Version is the semantic version of the youtube-composio-sdk-go module.

### Variáveis e Erros

- `ErrCaptionTooLarge`: ErrCaptionTooLarge is returned by [Client.UploadCaption] when the caption
- `ErrInvalidPrivacyStatus`: ErrInvalidPrivacyStatus is returned by [Client.UploadVideoStream] when
- `ErrInvalidThumbnailURL`: ErrInvalidThumbnailURL is returned by [Client.SetThumbnail] when the
- `ErrMissingResultField`: ErrMissingResultField is returned by high-level helpers when a tool
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a YouTube tool
- `ErrRepeatedPageToken`: ErrRepeatedPageToken is returned by [Client.ListComments] when the
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by high-level helpers when a tool

### Tipos

#### `type AddVideoToPlaylistParams` (struct)

```go
type AddVideoToPlaylistParams struct {
	// VideoID: The YouTube video ID to add to the playlist (typically an 11-character string).
	VideoID string `json:"videoId"`
	// Position: The position (zero-based index) where the video should be inserted in the playlist.
	Position *int64 `json:"position,omitzero"`
	// PlaylistID: The ID of the playlist to add the video to.
	PlaylistID string `json:"playlistId"`
}
```

AddVideoToPlaylistParams holds input parameters for [Client.AddVideoToPlaylist] (YOUTUBE_ADD_VIDEO_TO_PLAYLIST).

**Campos:**

- `VideoID` (`string`) — tag ``json:"videoId"``: VideoID: The YouTube video ID to add to the playlist (typically an 11-character string).
- `Position` (`*int64`) — tag ``json:"position,omitzero"``: Position: The position (zero-based index) where the video should be inserted in the playlist.
- `PlaylistID` (`string`) — tag ``json:"playlistId"``: PlaylistID: The ID of the playlist to add the video to.

#### `type BatchGetVideoStatsParams` (struct)

```go
type BatchGetVideoStatsParams struct {
	// ID: Required list of up to 50 YouTube video IDs to retrieve statistics for.
	ID []string `json:"id"`
	// Part: Required comma-separated videoStat resource parts to return.
	Part string `json:"part"`
	// OnBehalfOfContentOwner: For YouTube content partners: the content owner on whose behalf the authenticated, linked CMS user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

BatchGetVideoStatsParams holds input parameters for [Client.BatchGetVideoStats] (YOUTUBE_BATCH_GET_VIDEO_STATS).

**Campos:**

- `ID` (`[]string`) — tag ``json:"id"``: ID: Required list of up to 50 YouTube video IDs to retrieve statistics for.
- `Part` (`string`) — tag ``json:"part"``: Part: Required comma-separated videoStat resource parts to return.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners: the content owner on whose behalf the authenticated, linked CMS user acts.

#### `type BindLiveBroadcastParams` (struct)

```go
type BindLiveBroadcastParams struct {
	// ID: The unique ID of the live broadcast to bind or unbind.
	ID string `json:"id"`
	// Part: Comma-separated liveBroadcast resource parts to include in the response.
	Part string `json:"part"`
	// StreamID: The unique ID of the live stream to bind.
	StreamID string `json:"streamId,omitzero"`
	// OnBehalfOfContentOwner: For YouTube content partners, the content owner on whose behalf an authorized CMS user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// OnBehalfOfContentOwnerChannel: For YouTube content partners, the channel whose broadcast is being bound.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

BindLiveBroadcastParams holds input parameters for [Client.BindLiveBroadcast] (YOUTUBE_BIND_LIVE_BROADCAST).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique ID of the live broadcast to bind or unbind.
- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated liveBroadcast resource parts to include in the response.
- `StreamID` (`string`) — tag ``json:"streamId,omitzero"``: StreamID: The unique ID of the live stream to bind.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners, the content owner on whose behalf an authorized CMS user acts.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: For YouTube content partners, the channel whose broadcast is being bound.

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned YouTube toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
}
```

Client executes typed YouTube toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed YouTube [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured YouTube [Client].

It also reads optional YouTube defaults from
COMPOSIO_YOUTUBE_CONNECTED_ACCOUNT_ID, COMPOSIO_YOUTUBE_USER_ID, and
COMPOSIO_YOUTUBE_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) AddVideoToPlaylist(ctx context.Context, in AddVideoToPlaylistParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddVideoToPlaylistParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddVideoToPlaylist executes YOUTUBE_ADD_VIDEO_TO_PLAYLIST (Add Video to Playlist).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) BatchGetVideoStats(ctx context.Context, in BatchGetVideoStatsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchGetVideoStatsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchGetVideoStats executes YOUTUBE_BATCH_GET_VIDEO_STATS (Batch Get Video Stats).

```go
func (c *Client) BindLiveBroadcast(ctx context.Context, in BindLiveBroadcastParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BindLiveBroadcastParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BindLiveBroadcast executes YOUTUBE_BIND_LIVE_BROADCAST (Bind Live Broadcast).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAbuseReport(ctx context.Context, in CreateAbuseReportParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAbuseReportParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAbuseReport executes YOUTUBE_CREATE_ABUSE_REPORT (Create Abuse Report).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateAnalyticsGroup(ctx context.Context, in CreateAnalyticsGroupParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAnalyticsGroupParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAnalyticsGroup executes YOUTUBE_CREATE_ANALYTICS_GROUP (Create Analytics Group).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAnalyticsGroupItem(ctx context.Context, in CreateAnalyticsGroupItemParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAnalyticsGroupItemParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAnalyticsGroupItem executes YOUTUBE_CREATE_ANALYTICS_GROUP_ITEM (Create Analytics Group Item).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateChannelSection(ctx context.Context, in CreateChannelSectionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateChannelSectionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateChannelSection executes YOUTUBE_CREATE_CHANNEL_SECTION (Insert Channel Section).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateComment executes YOUTUBE_POST_COMMENT (Post Comment on Video).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateCommentReply(ctx context.Context, in CreateCommentReplyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCommentReplyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateCommentReply executes YOUTUBE_CREATE_COMMENT_REPLY (Insert Comment Reply).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateLiveBroadcast(ctx context.Context, in CreateLiveBroadcastParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateLiveBroadcastParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateLiveBroadcast executes YOUTUBE_CREATE_LIVE_BROADCAST (Create Live Broadcast).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateLiveChatBan(ctx context.Context, in CreateLiveChatBanParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateLiveChatBanParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateLiveChatBan executes YOUTUBE_CREATE_LIVE_CHAT_BAN (Create Live Chat Ban).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateLiveChatMessage(ctx context.Context, in CreateLiveChatMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateLiveChatMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateLiveChatMessage executes YOUTUBE_CREATE_LIVE_CHAT_MESSAGE (Create Live Chat Message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateLiveChatModerator(ctx context.Context, in CreateLiveChatModeratorParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateLiveChatModeratorParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateLiveChatModerator executes YOUTUBE_CREATE_LIVE_CHAT_MODERATOR (Create Live Chat Moderator).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateLiveStream(ctx context.Context, in CreateLiveStreamParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateLiveStreamParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateLiveStream executes YOUTUBE_CREATE_LIVE_STREAM (Create YouTube Live Stream).

Security: Responses may include live stream ingestion keys (streamName,
RTMP/RTMPS URLs). Treat them as secrets and never log raw payloads.

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreatePlaylist(ctx context.Context, in CreatePlaylistParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePlaylistParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePlaylist executes YOUTUBE_CREATE_PLAYLIST (Create Playlist).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreatePlaylistImage(ctx context.Context, in CreatePlaylistImageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePlaylistImageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePlaylistImage executes YOUTUBE_CREATE_PLAYLIST_IMAGE (Create Playlist Image).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreatePost(ctx context.Context, in CreatePostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePost executes YOUTUBE_CREATE_POST (Create YouTube Post).

PILOT-ONLY: YouTube posts actions require an approved Google Cloud project.

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateReportingJob(ctx context.Context, in CreateReportingJobParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateReportingJobParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateReportingJob executes YOUTUBE_CREATE_REPORTING_JOB (Create YouTube Reporting Job).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateTestItem(ctx context.Context, in CreateTestItemParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateTestItemParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateTestItem executes YOUTUBE_CREATE_TEST_ITEM (Create Test Item).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateThirdPartyLink(ctx context.Context, in CreateThirdPartyLinkParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateThirdPartyLinkParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateThirdPartyLink executes YOUTUBE_CREATE_THIRD_PARTY_LINK (Create YouTube Third Party Link).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteAnalyticsGroup(ctx context.Context, in DeleteAnalyticsGroupParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteAnalyticsGroupParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteAnalyticsGroup executes YOUTUBE_DELETE_ANALYTICS_GROUP (Delete Analytics Group).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteAnalyticsGroupItem(ctx context.Context, in DeleteAnalyticsGroupItemParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteAnalyticsGroupItemParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteAnalyticsGroupItem executes YOUTUBE_DELETE_ANALYTICS_GROUP_ITEM (Delete Analytics Group Item).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteCaptionTrack(ctx context.Context, in DeleteCaptionTrackParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteCaptionTrackParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteCaptionTrack executes YOUTUBE_DELETE_CAPTION_TRACK (Delete caption track).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteChannelSection(ctx context.Context, in DeleteChannelSectionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteChannelSectionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteChannelSection executes YOUTUBE_DELETE_CHANNEL_SECTION (Delete Channel Section).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteComment executes YOUTUBE_DELETE_COMMENT (Delete Comment).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteLiveBroadcast(ctx context.Context, in DeleteLiveBroadcastParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteLiveBroadcastParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteLiveBroadcast executes YOUTUBE_DELETE_LIVE_BROADCAST (Delete Live Broadcast).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteLiveChatBan(ctx context.Context, in DeleteLiveChatBanParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteLiveChatBanParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteLiveChatBan executes YOUTUBE_DELETE_LIVE_CHAT_BAN (Delete Live Chat Ban).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteLiveChatMessage(ctx context.Context, in DeleteLiveChatMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteLiveChatMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteLiveChatMessage executes YOUTUBE_DELETE_LIVE_CHAT_MESSAGE (Delete Live Chat Message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteLiveChatModerator(ctx context.Context, in DeleteLiveChatModeratorParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteLiveChatModeratorParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteLiveChatModerator executes YOUTUBE_DELETE_LIVE_CHAT_MODERATOR (Delete Live Chat Moderator).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteLiveStream(ctx context.Context, in DeleteLiveStreamParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteLiveStreamParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteLiveStream executes YOUTUBE_DELETE_LIVE_STREAM (Delete Live Stream).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeletePlaylist(ctx context.Context, in DeletePlaylistParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeletePlaylistParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeletePlaylist executes YOUTUBE_DELETE_PLAYLIST (Delete Playlist).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeletePlaylistImage(ctx context.Context, in DeletePlaylistImageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeletePlaylistImageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeletePlaylistImage executes YOUTUBE_DELETE_PLAYLIST_IMAGE (Delete Playlist Image).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeletePlaylistItem(ctx context.Context, in DeletePlaylistItemParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeletePlaylistItemParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeletePlaylistItem executes YOUTUBE_DELETE_PLAYLIST_ITEM (Delete Playlist Item).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeletePost(ctx context.Context, in DeletePostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeletePostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeletePost executes YOUTUBE_DELETE_POST (Delete Post).

PILOT-ONLY: YouTube posts actions require an approved Google Cloud project.

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteReportingJob(ctx context.Context, in DeleteReportingJobParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteReportingJobParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteReportingJob executes YOUTUBE_DELETE_REPORTING_JOB (Delete YouTube Reporting Job).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteThirdPartyLink(ctx context.Context, in DeleteThirdPartyLinkParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteThirdPartyLinkParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteThirdPartyLink executes YOUTUBE_DELETE_THIRD_PARTY_LINK (Delete Third Party Link).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteVideo(ctx context.Context, in DeleteVideoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteVideoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteVideo executes YOUTUBE_DELETE_VIDEO (Delete Video).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DownloadReportingMedia(ctx context.Context, in DownloadReportingMediaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DownloadReportingMediaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DownloadReportingMedia executes YOUTUBE_DOWNLOAD_REPORTING_MEDIA (Download YouTube Reporting Media).

```go
func (c *Client) GetChannelActivities(ctx context.Context, in GetChannelActivitiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetChannelActivitiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetChannelActivities executes YOUTUBE_GET_CHANNEL_ACTIVITIES (Get Channel Activities).

```go
func (c *Client) GetChannelIDByHandle(ctx context.Context, in GetChannelIDByHandleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetChannelIDByHandleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetChannelIDByHandle executes YOUTUBE_GET_CHANNEL_ID_BY_HANDLE (Get channel ID by handle).

```go
func (c *Client) GetChannelStatistics(ctx context.Context, in GetChannelStatisticsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetChannelStatisticsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetChannelStatistics executes YOUTUBE_GET_CHANNEL_STATISTICS (Get Channel Statistics).

```go
func (c *Client) GetJobReport(ctx context.Context, in GetJobReportParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetJobReportParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetJobReport executes YOUTUBE_GET_JOB_REPORT (Get YouTube Job Report).

```go
func (c *Client) GetPlaylistsByID(ctx context.Context, in GetPlaylistsByIDParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPlaylistsByIDParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPlaylistsByID executes YOUTUBE_GET_PLAYLISTS_BY_ID (Get Playlists by ID).

```go
func (c *Client) GetReportingJob(ctx context.Context, in GetReportingJobParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetReportingJobParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetReportingJob executes YOUTUBE_GET_REPORTING_JOB (Get YouTube Reporting Job).

```go
func (c *Client) GetVideoDetailsBatch(ctx context.Context, in GetVideoDetailsBatchParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetVideoDetailsBatchParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetVideoDetailsBatch executes YOUTUBE_GET_VIDEO_DETAILS_BATCH (Video Details Batch).

```go
func (c *Client) GetVideoRating(ctx context.Context, in GetVideoRatingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetVideoRatingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetVideoRating executes YOUTUBE_GET_VIDEO_RATING (Get Video Rating).

```go
func (c *Client) GetVideoTrainability(ctx context.Context, in GetVideoTrainabilityParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetVideoTrainabilityParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetVideoTrainability executes YOUTUBE_GET_VIDEO_TRAINABILITY (Get Video Trainability).

```go
func (c *Client) InsertLiveBroadcastCuepoint(ctx context.Context, in InsertLiveBroadcastCuepointParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertLiveBroadcastCuepointParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertLiveBroadcastCuepoint executes YOUTUBE_INSERT_LIVE_BROADCAST_CUEPOINT (Insert Live Broadcast Cuepoint).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ListAnalyticsGroupItems(ctx context.Context, in ListAnalyticsGroupItemsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAnalyticsGroupItemsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAnalyticsGroupItems executes YOUTUBE_LIST_ANALYTICS_GROUP_ITEMS (List Analytics Group Items).

```go
func (c *Client) ListAnalyticsGroups(ctx context.Context, in ListAnalyticsGroupsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAnalyticsGroupsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAnalyticsGroups executes YOUTUBE_LIST_ANALYTICS_GROUPS (List Analytics Groups).

```go
func (c *Client) ListCaptionTracks(ctx context.Context, in ListCaptionTracksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCaptionTracksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCaptionTracks executes YOUTUBE_LIST_CAPTION_TRACK (List captions).

```go
func (c *Client) ListChannelMembers(ctx context.Context, in ListChannelMembersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListChannelMembersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListChannelMembers executes YOUTUBE_LIST_CHANNEL_MEMBERS (List Channel Members).

```go
func (c *Client) ListChannelSections(ctx context.Context, in ListChannelSectionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListChannelSectionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListChannelSections executes YOUTUBE_LIST_CHANNEL_SECTIONS (List Channel Sections).

```go
func (c *Client) ListChannelVideos(ctx context.Context, in ListChannelVideosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListChannelVideosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListChannelVideos executes YOUTUBE_LIST_CHANNEL_VIDEOS (List channel videos).

```go
func (c *Client) ListChannels(ctx context.Context, in ListChannelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListChannelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListChannels executes YOUTUBE_LIST_CHANNELS (List Channels).

```go
func (c *Client) ListCommentReplies(ctx context.Context, in ListCommentRepliesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCommentRepliesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCommentReplies executes YOUTUBE_LIST_COMMENTS (List Comments).

```go
func (c *Client) ListCommentThreads(ctx context.Context, in ListCommentThreadsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCommentThreadsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCommentThreads executes YOUTUBE_LIST_COMMENT_THREADS2 (List Comment Threads).

```go
func (c *Client) ListCommentThreadsLegacy(ctx context.Context, in ListCommentThreadsLegacyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCommentThreadsLegacyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCommentThreadsLegacy executes YOUTUBE_LIST_COMMENT_THREADS (List Comment Threads (Deprecated)).

Deprecated: Marked deprecated in the Composio YouTube toolkit documentation. Prefer [Client.ListCommentThreads].

```go
func (c *Client) ListComments(ctx context.Context, in ListCommentsInput) (ListCommentsResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCommentsInput`
- **Retornos:** `ListCommentsResult`, `error`

ListComments fetches comment threads via YOUTUBE_LIST_COMMENT_THREADS2 across
one or more pages up to MaxPages (default 1) and MaxComments.

If the upstream API repeats a pagination cursor, ListComments stops
immediately and returns the threads already read alongside
[ErrRepeatedPageToken].

```go
func (c *Client) ListI18nLanguages(ctx context.Context, in ListI18nLanguagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListI18nLanguagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListI18nLanguages executes YOUTUBE_LIST_I18N_LANGUAGES (List I18n Languages).

```go
func (c *Client) ListI18nRegions(ctx context.Context, in ListI18nRegionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListI18nRegionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListI18nRegions executes YOUTUBE_LIST_I18N_REGIONS (List I18n Regions).

```go
func (c *Client) ListJobReports(ctx context.Context, in ListJobReportsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListJobReportsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListJobReports executes YOUTUBE_LIST_JOB_REPORTS (List YouTube Job Reports).

```go
func (c *Client) ListLiveBroadcasts(ctx context.Context, in ListLiveBroadcastsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListLiveBroadcastsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListLiveBroadcasts executes YOUTUBE_LIST_LIVE_BROADCASTS (List Live Broadcasts).

```go
func (c *Client) ListLiveChatMessages(ctx context.Context, in ListLiveChatMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListLiveChatMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListLiveChatMessages executes YOUTUBE_LIST_LIVE_CHAT_MESSAGES (List Live Chat Messages).

```go
func (c *Client) ListLiveChatModerators(ctx context.Context, in ListLiveChatModeratorsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListLiveChatModeratorsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListLiveChatModerators executes YOUTUBE_LIST_LIVE_CHAT_MODERATORS (List Live Chat Moderators).

```go
func (c *Client) ListLiveStreams(ctx context.Context, in ListLiveStreamsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListLiveStreamsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListLiveStreams executes YOUTUBE_LIST_LIVE_STREAMS (List Live Streams).

Security: Responses may include live stream ingestion keys (streamName,
RTMP/RTMPS URLs). Treat them as secrets and never log raw payloads.

```go
func (c *Client) ListMembershipLevels(ctx context.Context, in ListMembershipLevelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMembershipLevelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMembershipLevels executes YOUTUBE_LIST_MEMBERSHIP_LEVELS (List Membership Levels).

```go
func (c *Client) ListMostPopularVideos(ctx context.Context, in ListMostPopularVideosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMostPopularVideosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMostPopularVideos executes YOUTUBE_LIST_MOST_POPULAR_VIDEOS (List Most Popular Videos).

```go
func (c *Client) ListPlaylistImages(ctx context.Context, in ListPlaylistImagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPlaylistImagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPlaylistImages executes YOUTUBE_LIST_PLAYLIST_IMAGES (List Playlist Images).

```go
func (c *Client) ListPlaylistItems(ctx context.Context, in ListPlaylistItemsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPlaylistItemsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPlaylistItems executes YOUTUBE_LIST_PLAYLIST_ITEMS (List Playlist Items).

```go
func (c *Client) ListPosts(ctx context.Context, in ListPostsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPostsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPosts executes YOUTUBE_LIST_POSTS (List Posts).

PILOT-ONLY: YouTube posts actions require an approved Google Cloud project.

```go
func (c *Client) ListRatedVideos(ctx context.Context, in ListRatedVideosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListRatedVideosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListRatedVideos executes YOUTUBE_LIST_RATED_VIDEOS (List Rated Videos).

```go
func (c *Client) ListReportTypes(ctx context.Context, in ListReportTypesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListReportTypesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListReportTypes executes YOUTUBE_LIST_REPORT_TYPES (List YouTube Report Types).

```go
func (c *Client) ListReportingJobs(ctx context.Context, in ListReportingJobsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListReportingJobsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListReportingJobs executes YOUTUBE_LIST_REPORTING_JOBS (List YouTube Reporting Jobs).

```go
func (c *Client) ListSuperChatEvents(ctx context.Context, in ListSuperChatEventsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListSuperChatEventsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListSuperChatEvents executes YOUTUBE_LIST_SUPER_CHAT_EVENTS (List Super Chat Events).

```go
func (c *Client) ListThirdPartyLinks(ctx context.Context, in ListThirdPartyLinksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListThirdPartyLinksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListThirdPartyLinks executes YOUTUBE_LIST_THIRD_PARTY_LINKS (List Third Party Links).

```go
func (c *Client) ListUserPlaylists(ctx context.Context, in ListUserPlaylistsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListUserPlaylistsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListUserPlaylists executes YOUTUBE_LIST_USER_PLAYLISTS (List user playlists).

```go
func (c *Client) ListUserSubscriptions(ctx context.Context, in ListUserSubscriptionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListUserSubscriptionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListUserSubscriptions executes YOUTUBE_LIST_USER_SUBSCRIPTIONS (List user subscriptions).

```go
func (c *Client) ListVideoAbuseReportReasons(ctx context.Context, in ListVideoAbuseReportReasonsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListVideoAbuseReportReasonsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListVideoAbuseReportReasons executes YOUTUBE_LIST_VIDEO_ABUSE_REPORT_REASONS (List Video Abuse Report Reasons).

```go
func (c *Client) ListVideoCategories(ctx context.Context, in ListVideoCategoriesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListVideoCategoriesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListVideoCategories executes YOUTUBE_LIST_VIDEO_CATEGORIES (List Video Categories).

```go
func (c *Client) LoadCaptions(ctx context.Context, in LoadCaptionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in LoadCaptionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

LoadCaptions executes YOUTUBE_LOAD_CAPTIONS (Download YouTube caption track).

```go
func (c *Client) MarkCommentAsSpam(ctx context.Context, in MarkCommentAsSpamParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MarkCommentAsSpamParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MarkCommentAsSpam executes YOUTUBE_MARK_COMMENT_AS_SPAM (Mark Comment as Spam).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio YouTube toolkit documentation. Prefer [Client.SetCommentModerationStatus].

```go
func (c *Client) MultipartUploadVideo(ctx context.Context, in MultipartUploadVideoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MultipartUploadVideoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MultipartUploadVideo executes YOUTUBE_MULTIPART_UPLOAD_VIDEO (Multipart upload video).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) QueryAnalytics(ctx context.Context, in QueryAnalyticsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in QueryAnalyticsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

QueryAnalytics executes YOUTUBE_QUERY_ANALYTICS (Query YouTube Analytics).

```go
func (c *Client) RateVideo(ctx context.Context, in RateVideoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RateVideoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RateVideo executes YOUTUBE_RATE_VIDEO (Rate Video).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ReplyComment(ctx context.Context, in ReplyCommentInput) (ReplyCommentResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReplyCommentInput`
- **Retornos:** `ReplyCommentResult`, `error`

ReplyComment posts a reply to an existing YouTube comment via
YOUTUBE_CREATE_COMMENT_REPLY.

This write operation cannot be undone automatically and is never retried.

```go
func (c *Client) ReportVideoAbuse(ctx context.Context, in ReportVideoAbuseParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReportVideoAbuseParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReportVideoAbuse executes YOUTUBE_REPORT_VIDEO_ABUSE (Report Video for Abuse).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) Search(ctx context.Context, in SearchParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

Search executes YOUTUBE_SEARCH_YOU_TUBE (Search YouTube).

```go
func (c *Client) SetChannelWatermark(ctx context.Context, in SetChannelWatermarkParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetChannelWatermarkParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetChannelWatermark executes YOUTUBE_SET_CHANNEL_WATERMARK (Set Channel Watermark).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetCommentModerationStatus(ctx context.Context, in SetCommentModerationStatusParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetCommentModerationStatusParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetCommentModerationStatus executes YOUTUBE_SET_COMMENT_MODERATION_STATUS (Set Comment Moderation Status).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetThumbnail(ctx context.Context, in SetThumbnailInput) (SetThumbnailResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetThumbnailInput`
- **Retornos:** `SetThumbnailResult`, `error`

SetThumbnail updates a video's custom thumbnail via YOUTUBE_UPDATE_THUMBNAIL.
This write operation is never retried automatically.

```go
func (c *Client) StreamLiveChatMessages(ctx context.Context, in StreamLiveChatMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in StreamLiveChatMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

StreamLiveChatMessages executes YOUTUBE_STREAM_LIVE_CHAT_MESSAGES (Stream Live Chat Messages).

```go
func (c *Client) SubscribeChannel(ctx context.Context, in SubscribeChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SubscribeChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SubscribeChannel executes YOUTUBE_SUBSCRIBE_CHANNEL (Subscribe to channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) TransitionLiveBroadcast(ctx context.Context, in TransitionLiveBroadcastParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in TransitionLiveBroadcastParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

TransitionLiveBroadcast executes YOUTUBE_TRANSITION_LIVE_BROADCAST (Transition Live Broadcast).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) TransitionLiveChatMessage(ctx context.Context, in TransitionLiveChatMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in TransitionLiveChatMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

TransitionLiveChatMessage executes YOUTUBE_TRANSITION_LIVE_CHAT_MESSAGE (Transition Live Chat Message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) UnsetChannelWatermark(ctx context.Context, in UnsetChannelWatermarkParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UnsetChannelWatermarkParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UnsetChannelWatermark executes YOUTUBE_UNSET_CHANNEL_WATERMARK (Unset Channel Watermark).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UnsubscribeChannel(ctx context.Context, in UnsubscribeChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UnsubscribeChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UnsubscribeChannel executes YOUTUBE_UNSUBSCRIBE_CHANNEL (Unsubscribe from channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateAnalyticsGroup(ctx context.Context, in UpdateAnalyticsGroupParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateAnalyticsGroupParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateAnalyticsGroup executes YOUTUBE_UPDATE_ANALYTICS_GROUP (Update Analytics Group).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateCaption(ctx context.Context, in UpdateCaptionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateCaptionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateCaption executes YOUTUBE_UPDATE_CAPTION (Update caption track).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateChannel(ctx context.Context, in UpdateChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateChannel executes YOUTUBE_UPDATE_CHANNEL (Update channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateChannelSection(ctx context.Context, in UpdateChannelSectionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateChannelSectionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateChannelSection executes YOUTUBE_UPDATE_CHANNEL_SECTION (Update Channel Section).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateComment(ctx context.Context, in UpdateCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateComment executes YOUTUBE_UPDATE_COMMENT (Update Comment).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateLiveBroadcast(ctx context.Context, in UpdateLiveBroadcastParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateLiveBroadcastParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateLiveBroadcast executes YOUTUBE_UPDATE_LIVE_BROADCAST (Update Live Broadcast).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateLiveStream(ctx context.Context, in UpdateLiveStreamParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateLiveStreamParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateLiveStream executes YOUTUBE_UPDATE_LIVE_STREAM (Update Live Stream).

Security: Responses may include live stream ingestion keys (streamName,
RTMP/RTMPS URLs). Treat them as secrets and never log raw payloads.

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdatePlaylist(ctx context.Context, in UpdatePlaylistParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdatePlaylistParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdatePlaylist executes YOUTUBE_UPDATE_PLAYLIST (Update Playlist).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdatePlaylistImage(ctx context.Context, in UpdatePlaylistImageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdatePlaylistImageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdatePlaylistImage executes YOUTUBE_UPDATE_PLAYLIST_IMAGE (Update Playlist Image).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdatePlaylistItem(ctx context.Context, in UpdatePlaylistItemParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdatePlaylistItemParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdatePlaylistItem executes YOUTUBE_UPDATE_PLAYLIST_ITEM (Update Playlist Item).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdatePost(ctx context.Context, in UpdatePostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdatePostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdatePost executes YOUTUBE_UPDATE_POST (Update Post).

PILOT-ONLY: YouTube posts actions require an approved Google Cloud project.

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateThirdPartyLink(ctx context.Context, in UpdateThirdPartyLinkParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateThirdPartyLinkParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateThirdPartyLink executes YOUTUBE_UPDATE_THIRD_PARTY_LINK (Update Third Party Link).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateThumbnail(ctx context.Context, in UpdateThumbnailParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateThumbnailParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateThumbnail executes YOUTUBE_UPDATE_THUMBNAIL (Update thumbnail).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateVideo(ctx context.Context, in UpdateVideoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateVideoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateVideo executes YOUTUBE_UPDATE_VIDEO (Update video).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadCaption(ctx context.Context, in UploadCaptionInput) (UploadCaptionResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadCaptionInput`
- **Retornos:** `UploadCaptionResult`, `error`

UploadCaption streams a caption file (such as .srt or .vtt, up to 100 MiB)
to Composio storage and attaches it to an owned video via
YOUTUBE_UPLOAD_CAPTION_TRACK.

This write operation is never retried automatically.

```go
func (c *Client) UploadCaptionMedia(ctx context.Context, in UploadCaptionMediaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadCaptionMediaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadCaptionMedia executes YOUTUBE_UPLOAD_CAPTION_MEDIA (Upload caption media).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadCaptionTrack(ctx context.Context, in UploadCaptionTrackParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadCaptionTrackParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadCaptionTrack executes YOUTUBE_UPLOAD_CAPTION_TRACK (Upload caption track).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadChannelBanner(ctx context.Context, in UploadChannelBannerParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadChannelBannerParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadChannelBanner executes YOUTUBE_UPLOAD_CHANNEL_BANNER (Upload channel banner).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadPostImage(ctx context.Context, in UploadPostImageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadPostImageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadPostImage executes YOUTUBE_UPLOAD_POST_IMAGE (Upload YouTube Post Image).

PILOT-ONLY: YouTube posts actions require an approved Google Cloud project.

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadVideo(ctx context.Context, in UploadVideoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadVideoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadVideo executes YOUTUBE_UPLOAD_VIDEO (Upload video).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) UploadVideoStream(ctx context.Context, in UploadVideoStreamInput) (UploadVideoStreamResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadVideoStreamInput`
- **Retornos:** `UploadVideoStreamResult`, `error`

UploadVideoStream streams Body to Composio storage without buffering the full
file in memory and uploads it to YouTube via YOUTUBE_UPLOAD_VIDEO (or
YOUTUBE_MULTIPART_UPLOAD_VIDEO when UseMultipart is true).

When PrivacyStatus is empty, it always defaults to [PrivacyPrivate] ("private").
This write operation is never retried automatically.

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned YouTube toolkit version.

```go
func (c *Client) VideoStats(ctx context.Context, in VideoStatsInput) (VideoStatsResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in VideoStatsInput`
- **Retornos:** `VideoStatsResult`, `error`

VideoStats retrieves statistics and basic metadata for any number of videos
by splitting unique VideoIDs into chunks of at most [MaxVideoStatsBatchSize]
(50) and invoking YOUTUBE_BATCH_GET_VIDEO_STATS for each chunk.

Duplicate IDs in VideoIDs are deduplicated while preserving first-seen order
so correspondence with Missing is never lost. Requested IDs absent from the
API response (such as removed or private videos) are reported in Missing.
If a later batch fails, already-collected videos, Missing IDs from completed
batches, LogIDs, and Raw payloads are returned alongside the error.

#### `type CommentThread` (struct)

```go
type CommentThread struct {
	// ThreadID is the comment thread ID.
	ThreadID string
	// TopLevelCommentID is the top-level comment ID (used as ParentID in [Client.ReplyComment]).
	TopLevelCommentID string
	// VideoID is the associated video ID when present.
	VideoID string
	// AuthorDisplayName is the comment author display name when present.
	AuthorDisplayName string
	// TextOriginal is the original comment text when present.
	TextOriginal string
	// TextDisplay is the rendered comment text when present.
	TextDisplay string
	// LikeCount is the number of likes on the top-level comment.
	LikeCount int64
	// TotalReplyCount is the number of replies in the thread.
	TotalReplyCount int64
	// PublishedAt is the publication timestamp string.
	PublishedAt string
	// Raw preserves the original JSON object for this thread.
	Raw json.RawMessage
}
```

CommentThread holds normalized fields for a top-level YouTube comment thread
returned by [Client.ListComments].

**Campos:**

- `ThreadID` (`string`): ThreadID is the comment thread ID.
- `TopLevelCommentID` (`string`): TopLevelCommentID is the top-level comment ID (used as ParentID in [Client.ReplyComment]).
- `VideoID` (`string`): VideoID is the associated video ID when present.
- `AuthorDisplayName` (`string`): AuthorDisplayName is the comment author display name when present.
- `TextOriginal` (`string`): TextOriginal is the original comment text when present.
- `TextDisplay` (`string`): TextDisplay is the rendered comment text when present.
- `LikeCount` (`int64`): LikeCount is the number of likes on the top-level comment.
- `TotalReplyCount` (`int64`): TotalReplyCount is the number of replies in the thread.
- `PublishedAt` (`string`): PublishedAt is the publication timestamp string.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON object for this thread.

#### `type CreateAbuseReportParams` (struct)

```go
type CreateAbuseReportParams struct {
	// Part: Comma-separated resource properties to set and include in the response.
	Part string `json:"part"`
	// Subject: AbuseReport subject field.
	Subject json.RawMessage `json:"subject,omitzero"`
	// AbuseTypes: AbuseReport abuseTypes field.
	AbuseTypes []json.RawMessage `json:"abuseTypes,omitzero"`
	// Description: AbuseReport description field.
	Description string `json:"description,omitzero"`
	// RelatedEntities: AbuseReport relatedEntities field.
	RelatedEntities []json.RawMessage `json:"relatedEntities,omitzero"`
}
```

CreateAbuseReportParams holds input parameters for [Client.CreateAbuseReport] (YOUTUBE_CREATE_ABUSE_REPORT).

**Campos:**

- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated resource properties to set and include in the response.
- `Subject` (`json.RawMessage`) — tag ``json:"subject,omitzero"``: Subject: AbuseReport subject field.
- `AbuseTypes` (`[]json.RawMessage`) — tag ``json:"abuseTypes,omitzero"``: AbuseTypes: AbuseReport abuseTypes field.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: AbuseReport description field.
- `RelatedEntities` (`[]json.RawMessage`) — tag ``json:"relatedEntities,omitzero"``: RelatedEntities: AbuseReport relatedEntities field.

#### `type CreateAnalyticsGroupItemParams` (struct)

```go
type CreateAnalyticsGroupItemParams struct {
	// GroupID: ID of the Analytics group to add the resource to.
	GroupID string `json:"groupId"`
	// Resource: Resource to add; resource.id is required.
	Resource json.RawMessage `json:"resource"`
	// OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the linked authenticated CMS user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

CreateAnalyticsGroupItemParams holds input parameters for [Client.CreateAnalyticsGroupItem] (YOUTUBE_CREATE_ANALYTICS_GROUP_ITEM).

**Campos:**

- `GroupID` (`string`) — tag ``json:"groupId"``: GroupID: ID of the Analytics group to add the resource to.
- `Resource` (`json.RawMessage`) — tag ``json:"resource"``: Resource: Resource to add; resource.id is required.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the linked authenticated CMS user acts.

#### `type CreateAnalyticsGroupParams` (struct)

```go
type CreateAnalyticsGroupParams struct {
	// Snippet: Required group name.
	Snippet json.RawMessage `json:"snippet"`
	// ContentDetails: Required resource type.
	ContentDetails json.RawMessage `json:"contentDetails"`
	// OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the linked authenticated CMS user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

CreateAnalyticsGroupParams holds input parameters for [Client.CreateAnalyticsGroup] (YOUTUBE_CREATE_ANALYTICS_GROUP).

**Campos:**

- `Snippet` (`json.RawMessage`) — tag ``json:"snippet"``: Snippet: Required group name.
- `ContentDetails` (`json.RawMessage`) — tag ``json:"contentDetails"``: ContentDetails: Required resource type.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the linked authenticated CMS user acts.

#### `type CreateChannelSectionParams` (struct)

```go
type CreateChannelSectionParams struct {
	// Snippet: The snippet object contains details about the channel section including its type, title, and position.
	Snippet json.RawMessage `json:"snippet"`
	// ContentDetails: Content details for the channel section.
	ContentDetails json.RawMessage `json:"contentDetails,omitzero"`
}
```

CreateChannelSectionParams holds input parameters for [Client.CreateChannelSection] (YOUTUBE_CREATE_CHANNEL_SECTION).

**Campos:**

- `Snippet` (`json.RawMessage`) — tag ``json:"snippet"``: Snippet: The snippet object contains details about the channel section including its type, title, and position.
- `ContentDetails` (`json.RawMessage`) — tag ``json:"contentDetails,omitzero"``: ContentDetails: Content details for the channel section.

#### `type CreateCommentParams` (struct)

```go
type CreateCommentParams struct {
	// VideoID: The ID of the video to comment on.
	VideoID string `json:"videoId"`
	// ChannelID: The ID of the channel that uploaded the video.
	ChannelID string `json:"channelId"`
	// TextOriginal: The text content of the comment.
	TextOriginal string `json:"textOriginal"`
}
```

CreateCommentParams holds input parameters for [Client.CreateComment] (YOUTUBE_POST_COMMENT).

**Campos:**

- `VideoID` (`string`) — tag ``json:"videoId"``: VideoID: The ID of the video to comment on.
- `ChannelID` (`string`) — tag ``json:"channelId"``: ChannelID: The ID of the channel that uploaded the video.
- `TextOriginal` (`string`) — tag ``json:"textOriginal"``: TextOriginal: The text content of the comment.

#### `type CreateCommentReplyParams` (struct)

```go
type CreateCommentReplyParams struct {
	// ParentID: The ID of the parent comment being replied to.
	ParentID string `json:"parentId"`
	// TextOriginal: The text content of the reply comment.
	TextOriginal string `json:"textOriginal"`
}
```

CreateCommentReplyParams holds input parameters for [Client.CreateCommentReply] (YOUTUBE_CREATE_COMMENT_REPLY).

**Campos:**

- `ParentID` (`string`) — tag ``json:"parentId"``: ParentID: The ID of the parent comment being replied to.
- `TextOriginal` (`string`) — tag ``json:"textOriginal"``: TextOriginal: The text content of the reply comment.

#### `type CreateLiveBroadcastParams` (struct)

```go
type CreateLiveBroadcastParams struct {
	// Title: Title of the live broadcast (1-100 characters).
	Title string `json:"title"`
	// EnableDvr: Whether viewers can use DVR controls during the broadcast.
	EnableDvr *bool `json:"enableDvr,omitzero"`
	// CategoryID: YouTube video category ID for the broadcast.
	CategoryID string `json:"categoryId,omitzero"`
	// Description: Broadcast description, up to 5000 characters.
	Description string `json:"description,omitzero"`
	// EnableEmbed: Whether the broadcast may be played in an embedded player.
	EnableEmbed *bool `json:"enableEmbed,omitzero"`
	// PrivacyStatus: Visibility of the live broadcast.
	PrivacyStatus string `json:"privacyStatus"`
	// EnableAutoStop: Whether the broadcast stops automatically after its bound stream becomes inactive.
	EnableAutoStop *bool `json:"enableAutoStop,omitzero"`
	// EnableAutoStart: Whether the broadcast starts automatically when its bound stream becomes active.
	EnableAutoStart *bool `json:"enableAutoStart,omitzero"`
	// RecordFromStart: Whether YouTube starts recording automatically when the broadcast goes live.
	RecordFromStart *bool `json:"recordFromStart,omitzero"`
	// ScheduledEndTime: Optional ISO 8601 scheduled end time; it must be later than scheduledStartTime.
	ScheduledEndTime string `json:"scheduledEndTime,omitzero"`
	// AvailabilityConfig: Optional global exclusions or region-specific availability for the upcoming broadcast.
	AvailabilityConfig json.RawMessage `json:"availabilityConfig,omitzero"`
	// ScheduledStartTime: Future ISO 8601 date-time when the broadcast is scheduled to start; a timezone is required.
	ScheduledStartTime string `json:"scheduledStartTime"`
	// EnableMonitorStream: Whether to enable the private monitor stream used for testing and broadcast delay.
	EnableMonitorStream *bool `json:"enableMonitorStream,omitzero"`
	// EnableClosedCaptions: Whether HTTP POST closed captions are enabled.
	EnableClosedCaptions *bool `json:"enableClosedCaptions,omitzero"`
	// BroadcastStreamDelayMs: Monitor-stream broadcast delay in milliseconds.
	BroadcastStreamDelayMs *int64 `json:"broadcastStreamDelayMs,omitzero"`
	// OnBehalfOfContentOwner: For authorized YouTube CMS users, the content owner on whose behalf to create the broadcast.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// SelfDeclaredMadeForKids: Whether the channel owner designates this broadcast as made for kids.
	SelfDeclaredMadeForKids *bool `json:"selfDeclaredMadeForKids,omitzero"`
	// OnBehalfOfContentOwnerChannel: Channel linked to onBehalfOfContentOwner.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

CreateLiveBroadcastParams holds input parameters for [Client.CreateLiveBroadcast] (YOUTUBE_CREATE_LIVE_BROADCAST).

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title: Title of the live broadcast (1-100 characters).
- `EnableDvr` (`*bool`) — tag ``json:"enableDvr,omitzero"``: EnableDvr: Whether viewers can use DVR controls during the broadcast.
- `CategoryID` (`string`) — tag ``json:"categoryId,omitzero"``: CategoryID: YouTube video category ID for the broadcast.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Broadcast description, up to 5000 characters.
- `EnableEmbed` (`*bool`) — tag ``json:"enableEmbed,omitzero"``: EnableEmbed: Whether the broadcast may be played in an embedded player.
- `PrivacyStatus` (`string`) — tag ``json:"privacyStatus"``: PrivacyStatus: Visibility of the live broadcast.
- `EnableAutoStop` (`*bool`) — tag ``json:"enableAutoStop,omitzero"``: EnableAutoStop: Whether the broadcast stops automatically after its bound stream becomes inactive.
- `EnableAutoStart` (`*bool`) — tag ``json:"enableAutoStart,omitzero"``: EnableAutoStart: Whether the broadcast starts automatically when its bound stream becomes active.
- `RecordFromStart` (`*bool`) — tag ``json:"recordFromStart,omitzero"``: RecordFromStart: Whether YouTube starts recording automatically when the broadcast goes live.
- `ScheduledEndTime` (`string`) — tag ``json:"scheduledEndTime,omitzero"``: ScheduledEndTime: Optional ISO 8601 scheduled end time; it must be later than scheduledStartTime.
- `AvailabilityConfig` (`json.RawMessage`) — tag ``json:"availabilityConfig,omitzero"``: AvailabilityConfig: Optional global exclusions or region-specific availability for the upcoming broadcast.
- `ScheduledStartTime` (`string`) — tag ``json:"scheduledStartTime"``: ScheduledStartTime: Future ISO 8601 date-time when the broadcast is scheduled to start; a timezone is required.
- `EnableMonitorStream` (`*bool`) — tag ``json:"enableMonitorStream,omitzero"``: EnableMonitorStream: Whether to enable the private monitor stream used for testing and broadcast delay.
- `EnableClosedCaptions` (`*bool`) — tag ``json:"enableClosedCaptions,omitzero"``: EnableClosedCaptions: Whether HTTP POST closed captions are enabled.
- `BroadcastStreamDelayMs` (`*int64`) — tag ``json:"broadcastStreamDelayMs,omitzero"``: BroadcastStreamDelayMs: Monitor-stream broadcast delay in milliseconds.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For authorized YouTube CMS users, the content owner on whose behalf to create the broadcast.
- `SelfDeclaredMadeForKids` (`*bool`) — tag ``json:"selfDeclaredMadeForKids,omitzero"``: SelfDeclaredMadeForKids: Whether the channel owner designates this broadcast as made for kids.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: Channel linked to onBehalfOfContentOwner.

#### `type CreateLiveChatBanParams` (struct)

```go
type CreateLiveChatBanParams struct {
	// Part: Resource part to write and return.
	Part string `json:"part"`
	// Snippet: Chat, user, and ban settings.
	Snippet json.RawMessage `json:"snippet"`
}
```

CreateLiveChatBanParams holds input parameters for [Client.CreateLiveChatBan] (YOUTUBE_CREATE_LIVE_CHAT_BAN).

**Campos:**

- `Part` (`string`) — tag ``json:"part"``: Part: Resource part to write and return.
- `Snippet` (`json.RawMessage`) — tag ``json:"snippet"``: Snippet: Chat, user, and ban settings.

#### `type CreateLiveChatMessageParams` (struct)

```go
type CreateLiveChatMessageParams struct {
	// Part: Resource parts to write and return.
	Part []string `json:"part"`
	// Snippet: Target chat and either a text message or a poll.
	Snippet json.RawMessage `json:"snippet"`
}
```

CreateLiveChatMessageParams holds input parameters for [Client.CreateLiveChatMessage] (YOUTUBE_CREATE_LIVE_CHAT_MESSAGE).

**Campos:**

- `Part` (`[]string`) — tag ``json:"part"``: Part: Resource parts to write and return.
- `Snippet` (`json.RawMessage`) — tag ``json:"snippet"``: Snippet: Target chat and either a text message or a poll.

#### `type CreateLiveChatModeratorParams` (struct)

```go
type CreateLiveChatModeratorParams struct {
	// Part: Resource part to write and return.
	Part string `json:"part"`
	// ChannelID: YouTube channel ID of the user to add as a standard moderator (snippet.moderatorDetails.channelId).
	ChannelID string `json:"channelId"`
	// LiveChatID: ID of a live chat on the channel, from the broadcast's snippet.liveChatId.
	LiveChatID string `json:"liveChatId"`
}
```

CreateLiveChatModeratorParams holds input parameters for [Client.CreateLiveChatModerator] (YOUTUBE_CREATE_LIVE_CHAT_MODERATOR).

**Campos:**

- `Part` (`string`) — tag ``json:"part"``: Part: Resource part to write and return.
- `ChannelID` (`string`) — tag ``json:"channelId"``: ChannelID: YouTube channel ID of the user to add as a standard moderator (snippet.moderatorDetails.channelId).
- `LiveChatID` (`string`) — tag ``json:"liveChatId"``: LiveChatID: ID of a live chat on the channel, from the broadcast's snippet.liveChatId.

#### `type CreateLiveStreamParams` (struct)

```go
type CreateLiveStreamParams struct {
	// Title: Stream title, from 1 to 128 characters.
	Title string `json:"title"`
	// FrameRate: Frame rate of the inbound video.
	FrameRate string `json:"frame_rate"`
	// Resolution: Resolution of the inbound video.
	Resolution string `json:"resolution"`
	// Description: Optional stream description, up to 10000 characters.
	Description string `json:"description,omitzero"`
	// IsReusable: Whether the stream can be bound to multiple broadcasts.
	IsReusable *bool `json:"is_reusable,omitzero"`
	// IngestionType: Protocol used to send the stream to YouTube: rtmp, dash, or hls.
	IngestionType string `json:"ingestion_type"`
	// OnBehalfOfContentOwner: For an authorized CMS user, the content owner on whose behalf to create the stream.
	OnBehalfOfContentOwner string `json:"on_behalf_of_content_owner,omitzero"`
	// OnBehalfOfContentOwnerChannel: Channel linked to on_behalf_of_content_owner.
	OnBehalfOfContentOwnerChannel string `json:"on_behalf_of_content_owner_channel,omitzero"`
}
```

CreateLiveStreamParams holds input parameters for [Client.CreateLiveStream] (YOUTUBE_CREATE_LIVE_STREAM).

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title: Stream title, from 1 to 128 characters.
- `FrameRate` (`string`) — tag ``json:"frame_rate"``: FrameRate: Frame rate of the inbound video.
- `Resolution` (`string`) — tag ``json:"resolution"``: Resolution: Resolution of the inbound video.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Optional stream description, up to 10000 characters.
- `IsReusable` (`*bool`) — tag ``json:"is_reusable,omitzero"``: IsReusable: Whether the stream can be bound to multiple broadcasts.
- `IngestionType` (`string`) — tag ``json:"ingestion_type"``: IngestionType: Protocol used to send the stream to YouTube: rtmp, dash, or hls.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"on_behalf_of_content_owner,omitzero"``: OnBehalfOfContentOwner: For an authorized CMS user, the content owner on whose behalf to create the stream.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"on_behalf_of_content_owner_channel,omitzero"``: OnBehalfOfContentOwnerChannel: Channel linked to on_behalf_of_content_owner.

#### `type CreatePlaylistImageParams` (struct)

```go
type CreatePlaylistImageParams struct {
	// File: Image at most 50 MiB, square (1:1) within 5% tolerance.
	File json.RawMessage `json:"file"`
	// Part: Response properties to include.
	Part string `json:"part"`
	// Snippet: Playlist ID and image type; dimensions are read-only.
	Snippet json.RawMessage `json:"snippet"`
	// OnBehalfOfContentOwner: Content-owner ID for an authorized YouTube CMS partner.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// OnBehalfOfContentOwnerChannel: Optional channel linked to the content owner; requires the owner ID.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

CreatePlaylistImageParams holds input parameters for [Client.CreatePlaylistImage] (YOUTUBE_CREATE_PLAYLIST_IMAGE).

**Campos:**

- `File` (`json.RawMessage`) — tag ``json:"file"``: File: Image at most 50 MiB, square (1:1) within 5% tolerance.
- `Part` (`string`) — tag ``json:"part"``: Part: Response properties to include.
- `Snippet` (`json.RawMessage`) — tag ``json:"snippet"``: Snippet: Playlist ID and image type; dimensions are read-only.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: Content-owner ID for an authorized YouTube CMS partner.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: Optional channel linked to the content owner; requires the owner ID.

#### `type CreatePlaylistParams` (struct)

```go
type CreatePlaylistParams struct {
	// Title: The title of the new playlist.
	Title string `json:"title"`
	// Description: The playlist's description.
	Description string `json:"description,omitzero"`
	// PrivacyStatus: The playlist's privacy status.
	PrivacyStatus string `json:"privacyStatus,omitzero"`
}
```

CreatePlaylistParams holds input parameters for [Client.CreatePlaylist] (YOUTUBE_CREATE_PLAYLIST).

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title: The title of the new playlist.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: The playlist's description.
- `PrivacyStatus` (`string`) — tag ``json:"privacyStatus,omitzero"``: PrivacyStatus: The playlist's privacy status.

#### `type CreatePostParams` (struct)

```go
type CreatePostParams struct {
	// Body: Post to publish PUBLICLY and IMMEDIATELY.
	Body json.RawMessage `json:"body"`
	// Part: Required comma-separated parts: snippet, attachments, id, status.
	Part string `json:"part"`
}
```

CreatePostParams holds input parameters for [Client.CreatePost] (YOUTUBE_CREATE_POST).

**Campos:**

- `Body` (`json.RawMessage`) — tag ``json:"body"``: Body: Post to publish PUBLICLY and IMMEDIATELY.
- `Part` (`string`) — tag ``json:"part"``: Part: Required comma-separated parts: snippet, attachments, id, status.

#### `type CreateReportingJobParams` (struct)

```go
type CreateReportingJobParams struct {
	// Name: Human-readable job name (at most 100 characters).
	Name string `json:"name"`
	// ReportTypeID: Report type ID returned by List Report Types.
	ReportTypeID string `json:"reportTypeId"`
	// OnBehalfOfContentOwner: Content owner external ID to act for.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

CreateReportingJobParams holds input parameters for [Client.CreateReportingJob] (YOUTUBE_CREATE_REPORTING_JOB).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable job name (at most 100 characters).
- `ReportTypeID` (`string`) — tag ``json:"reportTypeId"``: ReportTypeID: Report type ID returned by List Report Types.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: Content owner external ID to act for.

#### `type CreateTestItemParams` (struct)

```go
type CreateTestItemParams struct {
	// ID: TestItem string body field.
	ID string `json:"id,omitzero"`
	// ETag: TestItem body field: Etag for the resource.
	ETag string `json:"etag,omitzero"`
	// Gaia: TestItem int64-format string body field.
	Gaia string `json:"gaia,omitzero"`
	// Part: Required repeated string query with at least one element.
	Part []string `json:"part"`
	// Snippet: Discovery declares an object with no documented properties.
	Snippet json.RawMessage `json:"snippet,omitzero"`
	// FeaturedPart: TestItem boolean body field.
	FeaturedPart *bool `json:"featuredPart,omitzero"`
	// ExternalChannelID: Optional string query.
	ExternalChannelID string `json:"externalChannelId,omitzero"`
	// OnBehalfOfContentOwnerChannel: Optional string query.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

CreateTestItemParams holds input parameters for [Client.CreateTestItem] (YOUTUBE_CREATE_TEST_ITEM).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: TestItem string body field.
- `ETag` (`string`) — tag ``json:"etag,omitzero"``: ETag: TestItem body field: Etag for the resource.
- `Gaia` (`string`) — tag ``json:"gaia,omitzero"``: Gaia: TestItem int64-format string body field.
- `Part` (`[]string`) — tag ``json:"part"``: Part: Required repeated string query with at least one element.
- `Snippet` (`json.RawMessage`) — tag ``json:"snippet,omitzero"``: Snippet: Discovery declares an object with no documented properties.
- `FeaturedPart` (`*bool`) — tag ``json:"featuredPart,omitzero"``: FeaturedPart: TestItem boolean body field.
- `ExternalChannelID` (`string`) — tag ``json:"externalChannelId,omitzero"``: ExternalChannelID: Optional string query.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: Optional string query.

#### `type CreateThirdPartyLinkParams` (struct)

```go
type CreateThirdPartyLinkParams struct {
	// ETag: ETag of the resource, if supplied.
	ETag string `json:"etag,omitzero"`
	// Kind: Resource kind, if supplied.
	Kind string `json:"kind,omitzero"`
	// Part: Comma-separated resource parts included in the request and response: linkingToken, status, snippet.
	Part string `json:"part"`
	// Status: Information about the status of the link.
	Status json.RawMessage `json:"status,omitzero"`
	// Snippet: Basic link details and type-specific information.
	Snippet json.RawMessage `json:"snippet,omitzero"`
	// LinkingToken: Token identifying the YouTube account and channel to link.
	LinkingToken string `json:"linkingToken,omitzero"`
	// ExternalChannelID: Channel ID to which changes should be applied, for delegation.
	ExternalChannelID string `json:"externalChannelId,omitzero"`
}
```

CreateThirdPartyLinkParams holds input parameters for [Client.CreateThirdPartyLink] (YOUTUBE_CREATE_THIRD_PARTY_LINK).

**Campos:**

- `ETag` (`string`) — tag ``json:"etag,omitzero"``: ETag: ETag of the resource, if supplied.
- `Kind` (`string`) — tag ``json:"kind,omitzero"``: Kind: Resource kind, if supplied.
- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated resource parts included in the request and response: linkingToken, status, snippet.
- `Status` (`json.RawMessage`) — tag ``json:"status,omitzero"``: Status: Information about the status of the link.
- `Snippet` (`json.RawMessage`) — tag ``json:"snippet,omitzero"``: Snippet: Basic link details and type-specific information.
- `LinkingToken` (`string`) — tag ``json:"linkingToken,omitzero"``: LinkingToken: Token identifying the YouTube account and channel to link.
- `ExternalChannelID` (`string`) — tag ``json:"externalChannelId,omitzero"``: ExternalChannelID: Channel ID to which changes should be applied, for delegation.

#### `type DeleteAnalyticsGroupItemParams` (struct)

```go
type DeleteAnalyticsGroupItemParams struct {
	// ID: YouTube Analytics group item ID to remove, not the group ID or the underlying video/channel ID.
	ID string `json:"id"`
	// OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the authenticated user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

DeleteAnalyticsGroupItemParams holds input parameters for [Client.DeleteAnalyticsGroupItem] (YOUTUBE_DELETE_ANALYTICS_GROUP_ITEM).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: YouTube Analytics group item ID to remove, not the group ID or the underlying video/channel ID.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the authenticated user acts.

#### `type DeleteAnalyticsGroupParams` (struct)

```go
type DeleteAnalyticsGroupParams struct {
	// ID: YouTube Analytics group ID of the group to delete.
	ID string `json:"id"`
	// OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the authenticated user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

DeleteAnalyticsGroupParams holds input parameters for [Client.DeleteAnalyticsGroup] (YOUTUBE_DELETE_ANALYTICS_GROUP).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: YouTube Analytics group ID of the group to delete.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the authenticated user acts.

#### `type DeleteCaptionTrackParams` (struct)

```go
type DeleteCaptionTrackParams struct {
	// ID: The unique YouTube caption track ID to delete.
	ID string `json:"id"`
	// ConfirmDelete: Explicit confirmation required to permanently delete the caption track.
	ConfirmDelete bool `json:"confirmDelete"`
	// OnBehalfOfContentOwner: YouTube content owner for whom the request is made.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

DeleteCaptionTrackParams holds input parameters for [Client.DeleteCaptionTrack] (YOUTUBE_DELETE_CAPTION_TRACK).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique YouTube caption track ID to delete.
- `ConfirmDelete` (`bool`) — tag ``json:"confirmDelete"``: ConfirmDelete: Explicit confirmation required to permanently delete the caption track.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: YouTube content owner for whom the request is made.

#### `type DeleteChannelSectionParams` (struct)

```go
type DeleteChannelSectionParams struct {
	// ID: The YouTube channelSection ID for the resource that is being deleted.
	ID string `json:"id"`
	// OnBehalfOfContentOwner: This parameter is intended exclusively for YouTube content partners.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

DeleteChannelSectionParams holds input parameters for [Client.DeleteChannelSection] (YOUTUBE_DELETE_CHANNEL_SECTION).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The YouTube channelSection ID for the resource that is being deleted.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: This parameter is intended exclusively for YouTube content partners.

#### `type DeleteCommentParams` (struct)

```go
type DeleteCommentParams struct {
	// ID: The comment ID to delete.
	ID string `json:"id"`
}
```

DeleteCommentParams holds input parameters for [Client.DeleteComment] (YOUTUBE_DELETE_COMMENT).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The comment ID to delete.

#### `type DeleteLiveBroadcastParams` (struct)

```go
type DeleteLiveBroadcastParams struct {
	// ID: The ID of the YouTube live broadcast to permanently delete.
	ID string `json:"id"`
	// ConfirmDelete: Explicit confirmation for this permanent deletion.
	ConfirmDelete bool `json:"confirmDelete"`
	// OnBehalfOfContentOwner: For YouTube content partners, the content owner on whose behalf the request is made.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// OnBehalfOfContentOwnerChannel: For YouTube content partners, the channel whose live broadcast is being deleted.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

DeleteLiveBroadcastParams holds input parameters for [Client.DeleteLiveBroadcast] (YOUTUBE_DELETE_LIVE_BROADCAST).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the YouTube live broadcast to permanently delete.
- `ConfirmDelete` (`bool`) — tag ``json:"confirmDelete"``: ConfirmDelete: Explicit confirmation for this permanent deletion.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners, the content owner on whose behalf the request is made.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: For YouTube content partners, the channel whose live broadcast is being deleted.

#### `type DeleteLiveChatBanParams` (struct)

```go
type DeleteLiveChatBanParams struct {
	// ID: ID returned by liveChatBans.insert for the permanent ban to remove.
	ID string `json:"id"`
}
```

DeleteLiveChatBanParams holds input parameters for [Client.DeleteLiveChatBan] (YOUTUBE_DELETE_LIVE_CHAT_BAN).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID returned by liveChatBans.insert for the permanent ban to remove.

#### `type DeleteLiveChatMessageParams` (struct)

```go
type DeleteLiveChatMessageParams struct {
	// ID: ID of the YouTube live chat message to delete, not the live chat ID.
	ID string `json:"id"`
}
```

DeleteLiveChatMessageParams holds input parameters for [Client.DeleteLiveChatMessage] (YOUTUBE_DELETE_LIVE_CHAT_MESSAGE).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the YouTube live chat message to delete, not the live chat ID.

#### `type DeleteLiveChatModeratorParams` (struct)

```go
type DeleteLiveChatModeratorParams struct {
	// ID: ID of the live chat moderator resource to remove, identifying both the moderator and the chat, not a channel ID.
	ID string `json:"id"`
}
```

DeleteLiveChatModeratorParams holds input parameters for [Client.DeleteLiveChatModerator] (YOUTUBE_DELETE_LIVE_CHAT_MODERATOR).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the live chat moderator resource to remove, identifying both the moderator and the chat, not a channel ID.

#### `type DeleteLiveStreamParams` (struct)

```go
type DeleteLiveStreamParams struct {
	// ID: The YouTube live stream ID to permanently delete.
	ID string `json:"id"`
	// OnBehalfOfContentOwner: For YouTube content partners, the content owner linked to the authenticated CMS account.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// OnBehalfOfContentOwnerChannel: For YouTube content partners, the channel linked to the specified content owner.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

DeleteLiveStreamParams holds input parameters for [Client.DeleteLiveStream] (YOUTUBE_DELETE_LIVE_STREAM).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The YouTube live stream ID to permanently delete.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners, the content owner linked to the authenticated CMS account.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: For YouTube content partners, the channel linked to the specified content owner.

#### `type DeletePlaylistImageParams` (struct)

```go
type DeletePlaylistImageParams struct {
	// ID: The YouTube playlist image ID to delete, as returned by playlistImages.list; not the playlist ID.
	ID string `json:"id"`
	// OnBehalfOfContentOwner: For YouTube content partners only: the content owner on whose behalf to delete the image.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

DeletePlaylistImageParams holds input parameters for [Client.DeletePlaylistImage] (YOUTUBE_DELETE_PLAYLIST_IMAGE).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The YouTube playlist image ID to delete, as returned by playlistImages.list; not the playlist ID.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners only: the content owner on whose behalf to delete the image.

#### `type DeletePlaylistItemParams` (struct)

```go
type DeletePlaylistItemParams struct {
	// ID: The YouTube playlist item ID for the playlist item that is being deleted.
	ID string `json:"id"`
}
```

DeletePlaylistItemParams holds input parameters for [Client.DeletePlaylistItem] (YOUTUBE_DELETE_PLAYLIST_ITEM).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The YouTube playlist item ID for the playlist item that is being deleted.

#### `type DeletePlaylistParams` (struct)

```go
type DeletePlaylistParams struct {
	// ID: Specifies the YouTube playlist ID for the playlist being deleted.
	ID string `json:"id"`
	// ConfirmDelete: Explicit boolean confirmation required to execute the deletion.
	ConfirmDelete bool `json:"confirmDelete"`
	// OnBehalfOfContentOwner: Indicates that the request's authorization credentials identify a YouTube CMS user acting on behalf of the content owner specified in...
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

DeletePlaylistParams holds input parameters for [Client.DeletePlaylist] (YOUTUBE_DELETE_PLAYLIST).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Specifies the YouTube playlist ID for the playlist being deleted.
- `ConfirmDelete` (`bool`) — tag ``json:"confirmDelete"``: ConfirmDelete: Explicit boolean confirmation required to execute the deletion.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: Indicates that the request's authorization credentials identify a YouTube CMS user acting on behalf of the content owner specified in...

#### `type DeletePostParams` (struct)

```go
type DeletePostParams struct {
	// ID: Required ID of the YouTube post to delete.
	ID string `json:"id"`
}
```

DeletePostParams holds input parameters for [Client.DeletePost] (YOUTUBE_DELETE_POST).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Required ID of the YouTube post to delete.

#### `type DeleteReportingJobParams` (struct)

```go
type DeleteReportingJobParams struct {
	// JobID: ID of the reporting job to delete, from List Reporting Jobs.
	JobID string `json:"jobId"`
	// OnBehalfOfContentOwner: Content owner external ID to act for.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

DeleteReportingJobParams holds input parameters for [Client.DeleteReportingJob] (YOUTUBE_DELETE_REPORTING_JOB).

**Campos:**

- `JobID` (`string`) — tag ``json:"jobId"``: JobID: ID of the reporting job to delete, from List Reporting Jobs.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: Content owner external ID to act for.

#### `type DeleteThirdPartyLinkParams` (struct)

```go
type DeleteThirdPartyLinkParams struct {
	// Part: Do not use. Repeated query parameter retained only for provider compatibility; omit it for deletion.
	Part []string `json:"part,omitzero"`
	// Type: Type of the third-party link to delete.
	Type string `json:"type"`
	// LinkingToken: Delete the partner links with this linking token.
	LinkingToken string `json:"linkingToken"`
	// ExternalChannelID: Channel ID to which changes should be applied, for delegation.
	ExternalChannelID string `json:"externalChannelId,omitzero"`
}
```

DeleteThirdPartyLinkParams holds input parameters for [Client.DeleteThirdPartyLink] (YOUTUBE_DELETE_THIRD_PARTY_LINK).

**Campos:**

- `Part` (`[]string`) — tag ``json:"part,omitzero"``: Part: Do not use. Repeated query parameter retained only for provider compatibility; omit it for deletion.
- `Type` (`string`) — tag ``json:"type"``: Type: Type of the third-party link to delete.
- `LinkingToken` (`string`) — tag ``json:"linkingToken"``: LinkingToken: Delete the partner links with this linking token.
- `ExternalChannelID` (`string`) — tag ``json:"externalChannelId,omitzero"``: ExternalChannelID: Channel ID to which changes should be applied, for delegation.

#### `type DeleteVideoParams` (struct)

```go
type DeleteVideoParams struct {
	// VideoID: The YouTube video ID (typically an 11-character string) to be deleted.
	VideoID string `json:"videoId"`
	// ConfirmDelete: Explicit boolean confirmation required to execute the deletion.
	ConfirmDelete bool `json:"confirmDelete"`
	// OnBehalfOfContentOwner: Optional parameter used by YouTube content partners to indicate the request is being made on behalf of a content owner whose content is...
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

DeleteVideoParams holds input parameters for [Client.DeleteVideo] (YOUTUBE_DELETE_VIDEO).

**Campos:**

- `VideoID` (`string`) — tag ``json:"videoId"``: VideoID: The YouTube video ID (typically an 11-character string) to be deleted.
- `ConfirmDelete` (`bool`) — tag ``json:"confirmDelete"``: ConfirmDelete: Explicit boolean confirmation required to execute the deletion.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: Optional parameter used by YouTube content partners to indicate the request is being made on behalf of a content owner whose content is...

#### `type DownloadReportingMediaParams` (struct)

```go
type DownloadReportingMediaParams struct {
	// Filename: Filename for the downloaded report; defaults to youtube-report.csv.
	Filename string `json:"filename,omitzero"`
	// ResourceName: Media resource name: the path suffix after /v1/media/ in a report's downloadUrl.
	ResourceName string `json:"resourceName"`
}
```

DownloadReportingMediaParams holds input parameters for [Client.DownloadReportingMedia] (YOUTUBE_DOWNLOAD_REPORTING_MEDIA).

**Campos:**

- `Filename` (`string`) — tag ``json:"filename,omitzero"``: Filename: Filename for the downloaded report; defaults to youtube-report.csv.
- `ResourceName` (`string`) — tag ``json:"resourceName"``: ResourceName: Media resource name: the path suffix after /v1/media/ in a report's downloadUrl.

#### `type GetChannelActivitiesParams` (struct)

```go
type GetChannelActivitiesParams struct {
	// Part: Comma-separated list of activity resource properties to include (e.g., 'snippet', 'contentDetails', 'id').
	Part string `json:"part,omitzero"`
	// ChannelID: The YouTube channel ID to retrieve activities for.
	ChannelID string `json:"channelId"`
	// PageToken: Pagination token from a previous response to get the next page of results.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of activities to return.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// PublishedAfter: Return activities published after this date-time (RFC 3339 format: YYYY-MM-DDTHH:MM:SSZ).
	PublishedAfter string `json:"publishedAfter,omitzero"`
	// PublishedBefore: Return activities published before this date-time (RFC 3339 format: YYYY-MM-DDTHH:MM:SSZ).
	PublishedBefore string `json:"publishedBefore,omitzero"`
}
```

GetChannelActivitiesParams holds input parameters for [Client.GetChannelActivities] (YOUTUBE_GET_CHANNEL_ACTIVITIES).

**Campos:**

- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated list of activity resource properties to include (e.g., 'snippet', 'contentDetails', 'id').
- `ChannelID` (`string`) — tag ``json:"channelId"``: ChannelID: The YouTube channel ID to retrieve activities for.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Pagination token from a previous response to get the next page of results.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of activities to return.
- `PublishedAfter` (`string`) — tag ``json:"publishedAfter,omitzero"``: PublishedAfter: Return activities published after this date-time (RFC 3339 format: YYYY-MM-DDTHH:MM:SSZ).
- `PublishedBefore` (`string`) — tag ``json:"publishedBefore,omitzero"``: PublishedBefore: Return activities published before this date-time (RFC 3339 format: YYYY-MM-DDTHH:MM:SSZ).

#### `type GetChannelIDByHandleParams` (struct)

```go
type GetChannelIDByHandleParams struct {
	// ChannelHandle: The YouTube channel handle (e.g., '@Google' or 'Google').
	ChannelHandle string `json:"channel_handle"`
}
```

GetChannelIDByHandleParams holds input parameters for [Client.GetChannelIDByHandle] (YOUTUBE_GET_CHANNEL_ID_BY_HANDLE).

**Campos:**

- `ChannelHandle` (`string`) — tag ``json:"channel_handle"``: ChannelHandle: The YouTube channel handle (e.g., '@Google' or 'Google').

#### `type GetChannelStatisticsParams` (struct)

```go
type GetChannelStatisticsParams struct {
	// ID: Comma-separated list of YouTube channel IDs (e.g., 'UCddiUEpeqJcYeBxX1IVBKvQ').
	ID string `json:"id,omitzero"`
	// Mine: Set to true to retrieve the channel owned by the authenticated user.
	Mine *bool `json:"mine,omitzero"`
	// Part: Comma-separated list of channel resource properties to include.
	Part string `json:"part,omitzero"`
	// ForHandle: YouTube channel handle (e.g., '@Google' or 'GoogleDevelopers').
	ForHandle string `json:"forHandle,omitzero"`
	// ForUsername: YouTube username to identify the channel.
	ForUsername string `json:"forUsername,omitzero"`
}
```

GetChannelStatisticsParams holds input parameters for [Client.GetChannelStatistics] (YOUTUBE_GET_CHANNEL_STATISTICS).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: Comma-separated list of YouTube channel IDs (e.g., 'UCddiUEpeqJcYeBxX1IVBKvQ').
- `Mine` (`*bool`) — tag ``json:"mine,omitzero"``: Mine: Set to true to retrieve the channel owned by the authenticated user.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated list of channel resource properties to include.
- `ForHandle` (`string`) — tag ``json:"forHandle,omitzero"``: ForHandle: YouTube channel handle (e.g., '@Google' or 'GoogleDevelopers').
- `ForUsername` (`string`) — tag ``json:"forUsername,omitzero"``: ForUsername: YouTube username to identify the channel.

#### `type GetJobReportParams` (struct)

```go
type GetJobReportParams struct {
	// JobID: ID of the reporting job that generated the report.
	JobID string `json:"jobId"`
	// ReportID: ID of the generated report whose metadata should be retrieved.
	ReportID string `json:"reportId"`
	// OnBehalfOfContentOwner: Content owner ID to act for.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

GetJobReportParams holds input parameters for [Client.GetJobReport] (YOUTUBE_GET_JOB_REPORT).

**Campos:**

- `JobID` (`string`) — tag ``json:"jobId"``: JobID: ID of the reporting job that generated the report.
- `ReportID` (`string`) — tag ``json:"reportId"``: ReportID: ID of the generated report whose metadata should be retrieved.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: Content owner ID to act for.

#### `type GetPlaylistsByIDParams` (struct)

```go
type GetPlaylistsByIDParams struct {
	// Hl: Language code used for localized resource metadata when available.
	Hl string `json:"hl,omitzero"`
	// ID: Comma-separated YouTube playlist IDs to retrieve.
	ID string `json:"id"`
	// Part: Comma-separated playlist resource parts to include.
	Part string `json:"part"`
	// PageToken: Token identifying the result page to retrieve.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of matching playlists to return, from 0 to 50.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// OnBehalfOfContentOwner: For YouTube content partners, the content owner on whose behalf the authenticated CMS user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// OnBehalfOfContentOwnerChannel: For YouTube content partners, the channel whose playlists are requested.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

GetPlaylistsByIDParams holds input parameters for [Client.GetPlaylistsByID] (YOUTUBE_GET_PLAYLISTS_BY_ID).

**Campos:**

- `Hl` (`string`) — tag ``json:"hl,omitzero"``: Hl: Language code used for localized resource metadata when available.
- `ID` (`string`) — tag ``json:"id"``: ID: Comma-separated YouTube playlist IDs to retrieve.
- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated playlist resource parts to include.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token identifying the result page to retrieve.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of matching playlists to return, from 0 to 50.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners, the content owner on whose behalf the authenticated CMS user acts.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: For YouTube content partners, the channel whose playlists are requested.

#### `type GetReportingJobParams` (struct)

```go
type GetReportingJobParams struct {
	// JobID: Reporting job ID to retrieve, available from List Reporting Jobs.
	JobID string `json:"jobId"`
	// OnBehalfOfContentOwner: Content owner external ID to act for.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

GetReportingJobParams holds input parameters for [Client.GetReportingJob] (YOUTUBE_GET_REPORTING_JOB).

**Campos:**

- `JobID` (`string`) — tag ``json:"jobId"``: JobID: Reporting job ID to retrieve, available from List Reporting Jobs.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: Content owner external ID to act for.

#### `type GetVideoDetailsBatchParams` (struct)

```go
type GetVideoDetailsBatchParams struct {
	// Hl: Language for localized metadata (snippet.localized); IETF language tag, e.g., 'en'.
	Hl string `json:"hl,omitzero"`
	// ID: List of YouTube video IDs to retrieve.
	ID []string `json:"id"`
	// Parts: Video resource properties to include.
	Parts []string `json:"parts,omitzero"`
}
```

GetVideoDetailsBatchParams holds input parameters for [Client.GetVideoDetailsBatch] (YOUTUBE_GET_VIDEO_DETAILS_BATCH).

**Campos:**

- `Hl` (`string`) — tag ``json:"hl,omitzero"``: Hl: Language for localized metadata (snippet.localized); IETF language tag, e.g., 'en'.
- `ID` (`[]string`) — tag ``json:"id"``: ID: List of YouTube video IDs to retrieve.
- `Parts` (`[]string`) — tag ``json:"parts,omitzero"``: Parts: Video resource properties to include.

#### `type GetVideoRatingParams` (struct)

```go
type GetVideoRatingParams struct {
	// ID: A comma-separated list of the YouTube video ID(s) for the resource(s) for which rating data is being retrieved.
	ID string `json:"id"`
	// OnBehalfOfContentOwner: For YouTube content partners only.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

GetVideoRatingParams holds input parameters for [Client.GetVideoRating] (YOUTUBE_GET_VIDEO_RATING).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: A comma-separated list of the YouTube video ID(s) for the resource(s) for which rating data is being retrieved.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners only.

#### `type GetVideoTrainabilityParams` (struct)

```go
type GetVideoTrainabilityParams struct {
	// ID: The ID of the video to retrieve.
	ID string `json:"id"`
}
```

GetVideoTrainabilityParams holds input parameters for [Client.GetVideoTrainability] (YOUTUBE_GET_VIDEO_TRAINABILITY).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the video to retrieve.

#### `type InsertLiveBroadcastCuepointParams` (struct)

```go
type InsertLiveBroadcastCuepointParams struct {
	// ID: Required ID of the actively streaming broadcast into which the ad cuepoint should be inserted.
	ID string `json:"id"`
	// Part: Comma-separated response parts: id, snippet, contentDetails, status.
	Part string `json:"part,omitzero"`
	// Cuepoint: Cuepoint settings sent as the JSON request body.
	Cuepoint json.RawMessage `json:"cuepoint,omitzero"`
	// OnBehalfOfContentOwner: YouTube content partner's content owner; requires an authorized linked CMS account and onBehalfOfContentOwnerChannel.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// OnBehalfOfContentOwnerChannel: Channel linked to the specified content owner.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

InsertLiveBroadcastCuepointParams holds input parameters for [Client.InsertLiveBroadcastCuepoint] (YOUTUBE_INSERT_LIVE_BROADCAST_CUEPOINT).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Required ID of the actively streaming broadcast into which the ad cuepoint should be inserted.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated response parts: id, snippet, contentDetails, status.
- `Cuepoint` (`json.RawMessage`) — tag ``json:"cuepoint,omitzero"``: Cuepoint: Cuepoint settings sent as the JSON request body.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: YouTube content partner's content owner; requires an authorized linked CMS account and onBehalfOfContentOwnerChannel.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: Channel linked to the specified content owner.

#### `type ListAnalyticsGroupItemsParams` (struct)

```go
type ListAnalyticsGroupItemsParams struct {
	// GroupID: ID of the YouTube Analytics group whose items should be retrieved.
	GroupID string `json:"groupId"`
	// OnBehalfOfContentOwner: For YouTube content partners, the content owner ID.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

ListAnalyticsGroupItemsParams holds input parameters for [Client.ListAnalyticsGroupItems] (YOUTUBE_LIST_ANALYTICS_GROUP_ITEMS).

**Campos:**

- `GroupID` (`string`) — tag ``json:"groupId"``: GroupID: ID of the YouTube Analytics group whose items should be retrieved.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners, the content owner ID.

#### `type ListAnalyticsGroupsParams` (struct)

```go
type ListAnalyticsGroupsParams struct {
	// ID: Comma-separated IDs of groups owned by the authenticated user.
	ID string `json:"id,omitzero"`
	// Mine: Set to true to list all groups owned by the authenticated user; omit when specifying id.
	Mine *bool `json:"mine,omitzero"`
	// PageToken: nextPageToken from a previous response to retrieve the next page.
	PageToken string `json:"pageToken,omitzero"`
	// OnBehalfOfContentOwner: YouTube content partner owner ID.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

ListAnalyticsGroupsParams holds input parameters for [Client.ListAnalyticsGroups] (YOUTUBE_LIST_ANALYTICS_GROUPS).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: Comma-separated IDs of groups owned by the authenticated user.
- `Mine` (`*bool`) — tag ``json:"mine,omitzero"``: Mine: Set to true to list all groups owned by the authenticated user; omit when specifying id.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: nextPageToken from a previous response to retrieve the next page.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: YouTube content partner owner ID.

#### `type ListCaptionTracksParams` (struct)

```go
type ListCaptionTracksParams struct {
	// Part: Specifies a comma-separated list of one or more caption resource parts that the API response will include.
	Part string `json:"part,omitzero"`
	// VideoID: The YouTube video ID for which the API should return caption tracks.
	VideoID string `json:"video_id"`
}
```

ListCaptionTracksParams holds input parameters for [Client.ListCaptionTracks] (YOUTUBE_LIST_CAPTION_TRACK).

**Campos:**

- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Specifies a comma-separated list of one or more caption resource parts that the API response will include.
- `VideoID` (`string`) — tag ``json:"video_id"``: VideoID: The YouTube video ID for which the API should return caption tracks.

#### `type ListChannelMembersParams` (struct)

```go
type ListChannelMembersParams struct {
	// Mode: Defaults to all_current (newest members first).
	Mode string `json:"mode,omitzero"`
	// Part: Member resource part to return.
	Part string `json:"part"`
	// PageToken: Token from a previous response using the same mode.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum members per page, from 0 to 1000.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// HasAccessToLevel: Membership level ID specifying the minimum access level to include.
	HasAccessToLevel string `json:"hasAccessToLevel,omitzero"`
	// FilterByMemberChannelID: Comma-separated channel IDs to check for membership, at most 100 per call.
	FilterByMemberChannelID string `json:"filterByMemberChannelId,omitzero"`
}
```

ListChannelMembersParams holds input parameters for [Client.ListChannelMembers] (YOUTUBE_LIST_CHANNEL_MEMBERS).

**Campos:**

- `Mode` (`string`) — tag ``json:"mode,omitzero"``: Mode: Defaults to all_current (newest members first).
- `Part` (`string`) — tag ``json:"part"``: Part: Member resource part to return.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token from a previous response using the same mode.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum members per page, from 0 to 1000.
- `HasAccessToLevel` (`string`) — tag ``json:"hasAccessToLevel,omitzero"``: HasAccessToLevel: Membership level ID specifying the minimum access level to include.
- `FilterByMemberChannelID` (`string`) — tag ``json:"filterByMemberChannelId,omitzero"``: FilterByMemberChannelID: Comma-separated channel IDs to check for membership, at most 100 per call.

#### `type ListChannelSectionsParams` (struct)

```go
type ListChannelSectionsParams struct {
	// Hl: Deprecated parameter for localized metadata.
	Hl string `json:"hl,omitzero"`
	// ID: Comma-separated list of channel section IDs to retrieve.
	ID string `json:"id,omitzero"`
	// Mine: When set to true, retrieves channel sections for the authenticated user's channel.
	Mine *bool `json:"mine,omitzero"`
	// Part: Comma-separated list of channelSection resource properties to include in the response.
	Part string `json:"part"`
	// ChannelID: Retrieves channel sections for a specific YouTube channel ID (e.g., 'UCddiUEpeqJcYeBxX1IVBKvQ').
	ChannelID string `json:"channelId,omitzero"`
	// OnBehalfOfContentOwner: For YouTube content partners only.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

ListChannelSectionsParams holds input parameters for [Client.ListChannelSections] (YOUTUBE_LIST_CHANNEL_SECTIONS).

**Campos:**

- `Hl` (`string`) — tag ``json:"hl,omitzero"``: Hl: Deprecated parameter for localized metadata.
- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: Comma-separated list of channel section IDs to retrieve.
- `Mine` (`*bool`) — tag ``json:"mine,omitzero"``: Mine: When set to true, retrieves channel sections for the authenticated user's channel.
- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated list of channelSection resource properties to include in the response.
- `ChannelID` (`string`) — tag ``json:"channelId,omitzero"``: ChannelID: Retrieves channel sections for a specific YouTube channel ID (e.g., 'UCddiUEpeqJcYeBxX1IVBKvQ').
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners only.

#### `type ListChannelVideosParams` (struct)

```go
type ListChannelVideosParams struct {
	// Mine: Set to true to list videos from the authenticated user's channel.
	Mine *bool `json:"mine,omitzero"`
	// Part: This parameter specifies which parts of the playlist item resource to return.
	Part string `json:"part,omitzero"`
	// ChannelID: The YouTube channel identifier (exactly 24 characters for UC IDs).
	ChannelID string `json:"channelId,omitzero"`
	// PageToken: Token for pagination; use `nextPageToken` from a previous response for the next page, or `prevPageToken` for the previous page.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: The maximum number of videos to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
}
```

ListChannelVideosParams holds input parameters for [Client.ListChannelVideos] (YOUTUBE_LIST_CHANNEL_VIDEOS).

**Campos:**

- `Mine` (`*bool`) — tag ``json:"mine,omitzero"``: Mine: Set to true to list videos from the authenticated user's channel.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: This parameter specifies which parts of the playlist item resource to return.
- `ChannelID` (`string`) — tag ``json:"channelId,omitzero"``: ChannelID: The YouTube channel identifier (exactly 24 characters for UC IDs).
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token for pagination; use `nextPageToken` from a previous response for the next page, or `prevPageToken` for the previous page.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: The maximum number of videos to return per page.

#### `type ListChannelsParams` (struct)

```go
type ListChannelsParams struct {
	// Hl: Language code (BCP-47) for localized channel metadata.
	Hl string `json:"hl,omitzero"`
	// ID: Comma-separated list of YouTube channel IDs to retrieve (e.g., 'UCddiUEpeqJcYeBxX1IVBKvQ').
	ID string `json:"id,omitzero"`
	// Mine: Set to true to retrieve channels owned by the authenticated user.
	Mine *bool `json:"mine,omitzero"`
	// Part: Comma-separated list of channel resource properties to include in the response.
	Part string `json:"part,omitzero"`
	// ForHandle: YouTube channel handle to retrieve (e.g., '@Google' or 'GoogleDevelopers').
	ForHandle string `json:"forHandle,omitzero"`
	// PageToken: Token for retrieving a specific page of results.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of channels to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// ForUsername: YouTube username to identify the channel.
	ForUsername string `json:"forUsername,omitzero"`
	// ManagedByMe: Set to true to retrieve channels managed by the authenticated user (YouTube content partners only).
	ManagedByMe *bool `json:"managedByMe,omitzero"`
	// OnBehalfOfContentOwner: For YouTube content partners only.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

ListChannelsParams holds input parameters for [Client.ListChannels] (YOUTUBE_LIST_CHANNELS).

**Campos:**

- `Hl` (`string`) — tag ``json:"hl,omitzero"``: Hl: Language code (BCP-47) for localized channel metadata.
- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: Comma-separated list of YouTube channel IDs to retrieve (e.g., 'UCddiUEpeqJcYeBxX1IVBKvQ').
- `Mine` (`*bool`) — tag ``json:"mine,omitzero"``: Mine: Set to true to retrieve channels owned by the authenticated user.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated list of channel resource properties to include in the response.
- `ForHandle` (`string`) — tag ``json:"forHandle,omitzero"``: ForHandle: YouTube channel handle to retrieve (e.g., '@Google' or 'GoogleDevelopers').
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token for retrieving a specific page of results.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of channels to return per page.
- `ForUsername` (`string`) — tag ``json:"forUsername,omitzero"``: ForUsername: YouTube username to identify the channel.
- `ManagedByMe` (`*bool`) — tag ``json:"managedByMe,omitzero"``: ManagedByMe: Set to true to retrieve channels managed by the authenticated user (YouTube content partners only).
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners only.

#### `type ListCommentRepliesParams` (struct)

```go
type ListCommentRepliesParams struct {
	// ID: Comma-separated list of comment IDs to retrieve.
	ID string `json:"id,omitzero"`
	// Part: Comma-separated list of comment resource properties that the API response will include.
	Part string `json:"part,omitzero"`
	// ParentID: ID of the parent comment for which replies should be retrieved.
	ParentID string `json:"parentId,omitzero"`
	// PageToken: Token for pagination; use nextPageToken from a previous response to retrieve the next page of results.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of comments to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// TextFormat: Format for text fields in the response.
	TextFormat string `json:"textFormat,omitzero"`
}
```

ListCommentRepliesParams holds input parameters for [Client.ListCommentReplies] (YOUTUBE_LIST_COMMENTS).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: Comma-separated list of comment IDs to retrieve.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated list of comment resource properties that the API response will include.
- `ParentID` (`string`) — tag ``json:"parentId,omitzero"``: ParentID: ID of the parent comment for which replies should be retrieved.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token for pagination; use nextPageToken from a previous response to retrieve the next page of results.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of comments to return per page.
- `TextFormat` (`string`) — tag ``json:"textFormat,omitzero"``: TextFormat: Format for text fields in the response.

#### `type ListCommentThreadsLegacyParams` (struct)

```go
type ListCommentThreadsLegacyParams struct {
	// ID: Comma-separated list of comment thread IDs to retrieve.
	ID string `json:"id,omitzero"`
	// Part: Comma-separated list of commentThread resource parts.
	Part string `json:"part,omitzero"`
	// Order: Sorting order for comment threads.
	Order string `json:"order,omitzero"`
	// VideoID: Returns comment threads associated with the specified video ID.
	VideoID string `json:"videoId,omitzero"`
	// PageToken: Token for pagination; use nextPageToken from a previous response to retrieve the next page of results.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of comment threads to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// TextFormat: Format for text fields in the response.
	TextFormat string `json:"textFormat,omitzero"`
	// SearchTerms: Filter comment threads to only those matching the search query.
	SearchTerms string `json:"searchTerms,omitzero"`
	// AllThreadsRelatedToChannelID: Returns all comment threads associated with the specified channel ID (comments on the channel page itself, not video comments).
	AllThreadsRelatedToChannelID string `json:"allThreadsRelatedToChannelId,omitzero"`
}
```

ListCommentThreadsLegacyParams holds input parameters for [Client.ListCommentThreadsLegacy] (YOUTUBE_LIST_COMMENT_THREADS).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: Comma-separated list of comment thread IDs to retrieve.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated list of commentThread resource parts.
- `Order` (`string`) — tag ``json:"order,omitzero"``: Order: Sorting order for comment threads.
- `VideoID` (`string`) — tag ``json:"videoId,omitzero"``: VideoID: Returns comment threads associated with the specified video ID.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token for pagination; use nextPageToken from a previous response to retrieve the next page of results.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of comment threads to return per page.
- `TextFormat` (`string`) — tag ``json:"textFormat,omitzero"``: TextFormat: Format for text fields in the response.
- `SearchTerms` (`string`) — tag ``json:"searchTerms,omitzero"``: SearchTerms: Filter comment threads to only those matching the search query.
- `AllThreadsRelatedToChannelID` (`string`) — tag ``json:"allThreadsRelatedToChannelId,omitzero"``: AllThreadsRelatedToChannelID: Returns all comment threads associated with the specified channel ID (comments on the channel page itself, not video comments).

#### `type ListCommentThreadsParams` (struct)

```go
type ListCommentThreadsParams struct {
	// ID: Comma-separated list of comment thread IDs to retrieve.
	ID string `json:"id,omitzero"`
	// Part: Comma-separated list of commentThread resource properties to include in the API response.
	Part string `json:"part"`
	// Order: Sorting order for comment threads.
	Order string `json:"order,omitzero"`
	// VideoID: Returns comment threads associated with the specified video ID.
	VideoID string `json:"videoId,omitzero"`
	// ChannelID: Returns comment threads for the specified channel ID.
	ChannelID string `json:"channelId,omitzero"`
	// PageToken: Token for pagination.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of comment threads to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// TextFormat: Format for text fields in the response.
	TextFormat string `json:"textFormat,omitzero"`
	// SearchTerms: Filter comment threads to only those matching the search query.
	SearchTerms string `json:"searchTerms,omitzero"`
	// ModerationStatus: Filter comment threads by moderation status.
	ModerationStatus string `json:"moderationStatus,omitzero"`
	// AllThreadsRelatedToChannelID: Returns all comment threads associated with the specified channel ID.
	AllThreadsRelatedToChannelID string `json:"allThreadsRelatedToChannelId,omitzero"`
}
```

ListCommentThreadsParams holds input parameters for [Client.ListCommentThreads] (YOUTUBE_LIST_COMMENT_THREADS2).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: Comma-separated list of comment thread IDs to retrieve.
- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated list of commentThread resource properties to include in the API response.
- `Order` (`string`) — tag ``json:"order,omitzero"``: Order: Sorting order for comment threads.
- `VideoID` (`string`) — tag ``json:"videoId,omitzero"``: VideoID: Returns comment threads associated with the specified video ID.
- `ChannelID` (`string`) — tag ``json:"channelId,omitzero"``: ChannelID: Returns comment threads for the specified channel ID.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token for pagination.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of comment threads to return per page.
- `TextFormat` (`string`) — tag ``json:"textFormat,omitzero"``: TextFormat: Format for text fields in the response.
- `SearchTerms` (`string`) — tag ``json:"searchTerms,omitzero"``: SearchTerms: Filter comment threads to only those matching the search query.
- `ModerationStatus` (`string`) — tag ``json:"moderationStatus,omitzero"``: ModerationStatus: Filter comment threads by moderation status.
- `AllThreadsRelatedToChannelID` (`string`) — tag ``json:"allThreadsRelatedToChannelId,omitzero"``: AllThreadsRelatedToChannelID: Returns all comment threads associated with the specified channel ID.

#### `type ListCommentsInput` (struct)

```go
type ListCommentsInput struct {
	// VideoID lists comment threads for a specific video.
	// Mutually exclusive with ChannelID and AllThreadsRelatedToChannelID.
	VideoID string
	// ChannelID lists comment threads associated with a specific channel.
	// Mutually exclusive with VideoID and AllThreadsRelatedToChannelID.
	ChannelID string
	// AllThreadsRelatedToChannelID lists all comment threads related to a
	// channel (including its videos).
	AllThreadsRelatedToChannelID string
	// Order controls sorting ("time" or "relevance").
	Order string
	// SearchTerms filters comments matching the given search query.
	SearchTerms string
	// ModerationStatus filters comments by moderation status.
	ModerationStatus string
	// PageToken is the optional initial pagination cursor.
	PageToken string
	// PageSize is the optional maxResults per page (1 to 100).
	PageSize int64
	// MaxPages limits how many pages are fetched. When <= 0, defaults to 1.
	MaxPages int
	// MaxComments optionally caps the total number of returned threads.
	MaxComments int
}
```

ListCommentsInput configures [Client.ListComments].

**Campos:**

- `VideoID` (`string`): VideoID lists comment threads for a specific video.
- `ChannelID` (`string`): ChannelID lists comment threads associated with a specific channel.
- `AllThreadsRelatedToChannelID` (`string`): AllThreadsRelatedToChannelID lists all comment threads related to a
- `Order` (`string`): Order controls sorting ("time" or "relevance").
- `SearchTerms` (`string`): SearchTerms filters comments matching the given search query.
- `ModerationStatus` (`string`): ModerationStatus filters comments by moderation status.
- `PageToken` (`string`): PageToken is the optional initial pagination cursor.
- `PageSize` (`int64`): PageSize is the optional maxResults per page (1 to 100).
- `MaxPages` (`int`): MaxPages limits how many pages are fetched. When <= 0, defaults to 1.
- `MaxComments` (`int`): MaxComments optionally caps the total number of returned threads.

#### `type ListCommentsResult` (struct)

```go
type ListCommentsResult struct {
	// Comments contains all fetched comment threads across pages.
	Comments []CommentThread
	// NextPageToken is the cursor for the next page when pagination stopped on
	// a complete page boundary. When Truncated is true (MaxComments cut inside
	// the last page), NextPageToken is cleared so callers do not skip omitted
	// comments.
	NextPageToken string
	// Truncated is true when MaxComments cut the last fetched page before its
	// end, dropping remaining items from that page.
	Truncated bool
	// PagesFetched is the number of pages successfully read.
	PagesFetched int
	// LogIDs records the Composio execution log ID of each page request.
	LogIDs []string
	// Raw records the original JSON response payload of each page request.
	Raw []json.RawMessage
}
```

ListCommentsResult holds paginated comment threads returned by
[Client.ListComments].

**Campos:**

- `Comments` (`[]CommentThread`): Comments contains all fetched comment threads across pages.
- `NextPageToken` (`string`): NextPageToken is the cursor for the next page when pagination stopped on
- `Truncated` (`bool`): Truncated is true when MaxComments cut the last fetched page before its
- `PagesFetched` (`int`): PagesFetched is the number of pages successfully read.
- `LogIDs` (`[]string`): LogIDs records the Composio execution log ID of each page request.
- `Raw` (`[]json.RawMessage`): Raw records the original JSON response payload of each page request.

#### `type ListI18nLanguagesParams` (struct)

```go
type ListI18nLanguagesParams struct {
	// Hl: The hl parameter specifies the language that should be used for text values in the API response.
	Hl string `json:"hl,omitzero"`
	// Part: The part parameter specifies the i18nLanguage resource properties that the API response will include.
	Part string `json:"part,omitzero"`
}
```

ListI18nLanguagesParams holds input parameters for [Client.ListI18nLanguages] (YOUTUBE_LIST_I18N_LANGUAGES).

**Campos:**

- `Hl` (`string`) — tag ``json:"hl,omitzero"``: Hl: The hl parameter specifies the language that should be used for text values in the API response.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: The part parameter specifies the i18nLanguage resource properties that the API response will include.

#### `type ListI18nRegionsParams` (struct)

```go
type ListI18nRegionsParams struct {
	// Hl: Language code that specifies the language for text values in the API response (e.g., 'en_US', 'es', 'fr').
	Hl string `json:"hl,omitzero"`
	// Part: The part parameter specifies the i18nRegion resource properties that the API response will include.
	Part string `json:"part,omitzero"`
}
```

ListI18nRegionsParams holds input parameters for [Client.ListI18nRegions] (YOUTUBE_LIST_I18N_REGIONS).

**Campos:**

- `Hl` (`string`) — tag ``json:"hl,omitzero"``: Hl: Language code that specifies the language for text values in the API response (e.g., 'en_US', 'es', 'fr').
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: The part parameter specifies the i18nRegion resource properties that the API response will include.

#### `type ListJobReportsParams` (struct)

```go
type ListJobReportsParams struct {
	// JobID: Reporting job ID whose generated reports should be listed.
	JobID string `json:"jobId"`
	// PageSize: Requested number of reports in this page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: Token from a previous response's nextPageToken.
	PageToken string `json:"pageToken,omitzero"`
	// CreatedAfter: Return reports created after this RFC 3339 UTC timestamp.
	CreatedAfter string `json:"createdAfter,omitzero"`
	// StartTimeBefore: Return reports whose covered period starts before this RFC 3339 UTC timestamp.
	StartTimeBefore string `json:"startTimeBefore,omitzero"`
	// StartTimeAtOrAfter: Return reports whose covered period starts at or after this RFC 3339 UTC timestamp.
	StartTimeAtOrAfter string `json:"startTimeAtOrAfter,omitzero"`
	// OnBehalfOfContentOwner: Content owner ID to act for.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

ListJobReportsParams holds input parameters for [Client.ListJobReports] (YOUTUBE_LIST_JOB_REPORTS).

**Campos:**

- `JobID` (`string`) — tag ``json:"jobId"``: JobID: Reporting job ID whose generated reports should be listed.
- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: Requested number of reports in this page.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token from a previous response's nextPageToken.
- `CreatedAfter` (`string`) — tag ``json:"createdAfter,omitzero"``: CreatedAfter: Return reports created after this RFC 3339 UTC timestamp.
- `StartTimeBefore` (`string`) — tag ``json:"startTimeBefore,omitzero"``: StartTimeBefore: Return reports whose covered period starts before this RFC 3339 UTC timestamp.
- `StartTimeAtOrAfter` (`string`) — tag ``json:"startTimeAtOrAfter,omitzero"``: StartTimeAtOrAfter: Return reports whose covered period starts at or after this RFC 3339 UTC timestamp.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: Content owner ID to act for.

#### `type ListLiveBroadcastsParams` (struct)

```go
type ListLiveBroadcastsParams struct {
	// ID: Comma-separated broadcast IDs to retrieve.
	ID string `json:"id,omitzero"`
	// Mine: Set to true to return broadcasts owned by the authenticated user.
	Mine *bool `json:"mine,omitzero"`
	// Part: Comma-separated liveBroadcast resource parts to include.
	Part string `json:"part"`
	// PageToken: Page token from nextPageToken or prevPageToken in an earlier response.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum broadcasts to return, from 0 to 50.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// BroadcastType: Filter by broadcast type.
	BroadcastType string `json:"broadcastType,omitzero"`
	// BroadcastStatus: Return broadcasts with this lifecycle status.
	BroadcastStatus string `json:"broadcastStatus,omitzero"`
	// OnBehalfOfContentOwner: YouTube content owner for whom an authorized CMS user is acting.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// OnBehalfOfContentOwnerChannel: Channel linked to onBehalfOfContentOwner.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

ListLiveBroadcastsParams holds input parameters for [Client.ListLiveBroadcasts] (YOUTUBE_LIST_LIVE_BROADCASTS).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: Comma-separated broadcast IDs to retrieve.
- `Mine` (`*bool`) — tag ``json:"mine,omitzero"``: Mine: Set to true to return broadcasts owned by the authenticated user.
- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated liveBroadcast resource parts to include.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Page token from nextPageToken or prevPageToken in an earlier response.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum broadcasts to return, from 0 to 50.
- `BroadcastType` (`string`) — tag ``json:"broadcastType,omitzero"``: BroadcastType: Filter by broadcast type.
- `BroadcastStatus` (`string`) — tag ``json:"broadcastStatus,omitzero"``: BroadcastStatus: Return broadcasts with this lifecycle status.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: YouTube content owner for whom an authorized CMS user is acting.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: Channel linked to onBehalfOfContentOwner.

#### `type ListLiveChatMessagesParams` (struct)

```go
type ListLiveChatMessagesParams struct {
	// Hl: Language code for localized currency display in Super Chat events.
	Hl string `json:"hl,omitzero"`
	// Part: Comma-separated list of liveChatMessage resource parts that the API response will include.
	Part string `json:"part,omitzero"`
	// PageToken: Token that identifies a specific page in the result set.
	PageToken string `json:"pageToken,omitzero"`
	// LiveChatID: The ID of the chat whose messages will be returned.
	LiveChatID string `json:"liveChatId"`
	// MaxResults: Maximum number of messages to return.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// ProfileImageSize: Size of user profile pictures in pixels.
	ProfileImageSize *int64 `json:"profileImageSize,omitzero"`
}
```

ListLiveChatMessagesParams holds input parameters for [Client.ListLiveChatMessages] (YOUTUBE_LIST_LIVE_CHAT_MESSAGES).

**Campos:**

- `Hl` (`string`) — tag ``json:"hl,omitzero"``: Hl: Language code for localized currency display in Super Chat events.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated list of liveChatMessage resource parts that the API response will include.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token that identifies a specific page in the result set.
- `LiveChatID` (`string`) — tag ``json:"liveChatId"``: LiveChatID: The ID of the chat whose messages will be returned.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of messages to return.
- `ProfileImageSize` (`*int64`) — tag ``json:"profileImageSize,omitzero"``: ProfileImageSize: Size of user profile pictures in pixels.

#### `type ListLiveChatModeratorsParams` (struct)

```go
type ListLiveChatModeratorsParams struct {
	// Part: Comma-separated resource parts to return: id and/or snippet.
	Part string `json:"part"`
	// PageToken: A nextPageToken or prevPageToken from an earlier response.
	PageToken string `json:"pageToken,omitzero"`
	// LiveChatID: Live chat ID from a broadcast's snippet.liveChatId.
	LiveChatID string `json:"liveChatId"`
	// MaxResults: Maximum moderators per page, from 0 to 50.
	MaxResults *int64 `json:"maxResults,omitzero"`
}
```

ListLiveChatModeratorsParams holds input parameters for [Client.ListLiveChatModerators] (YOUTUBE_LIST_LIVE_CHAT_MODERATORS).

**Campos:**

- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated resource parts to return: id and/or snippet.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: A nextPageToken or prevPageToken from an earlier response.
- `LiveChatID` (`string`) — tag ``json:"liveChatId"``: LiveChatID: Live chat ID from a broadcast's snippet.liveChatId.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum moderators per page, from 0 to 50.

#### `type ListLiveStreamsParams` (struct)

```go
type ListLiveStreamsParams struct {
	// ID: Comma-separated live stream IDs to retrieve.
	ID string `json:"id,omitzero"`
	// Mine: Set to true to list streams owned by the authenticated user.
	Mine *bool `json:"mine,omitzero"`
	// Part: Comma-separated liveStream resource parts to include.
	Part string `json:"part"`
	// PageToken: Token identifying the result page to retrieve.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of live streams to return per page, from 0 to 50.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// OnBehalfOfContentOwner: For YouTube content partners, the content owner on whose behalf the authenticated CMS user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// OnBehalfOfContentOwnerChannel: For YouTube content partners, the channel whose streams are requested.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

ListLiveStreamsParams holds input parameters for [Client.ListLiveStreams] (YOUTUBE_LIST_LIVE_STREAMS).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: Comma-separated live stream IDs to retrieve.
- `Mine` (`*bool`) — tag ``json:"mine,omitzero"``: Mine: Set to true to list streams owned by the authenticated user.
- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated liveStream resource parts to include.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token identifying the result page to retrieve.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of live streams to return per page, from 0 to 50.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners, the content owner on whose behalf the authenticated CMS user acts.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: For YouTube content partners, the channel whose streams are requested.

#### `type ListMembershipLevelsParams` (struct)

```go
type ListMembershipLevelsParams struct {
	// Part: Comma-separated membership level parts to return: id, snippet, or both.
	Part string `json:"part"`
}
```

ListMembershipLevelsParams holds input parameters for [Client.ListMembershipLevels] (YOUTUBE_LIST_MEMBERSHIP_LEVELS).

**Campos:**

- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated membership level parts to return: id, snippet, or both.

#### `type ListMostPopularVideosParams` (struct)

```go
type ListMostPopularVideosParams struct {
	// Part: Comma-separated list of video resource parts that the API response will include.
	Part string `json:"part,omitzero"`
	// Chart: Identifies the chart to retrieve.
	Chart string `json:"chart,omitzero"`
	// PageToken: Token for pagination; use 'nextPageToken' from a previous response to retrieve the next page of results.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of items to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// RegionCode: ISO 3166-1 alpha-2 country code (e.g., 'US', 'GB', 'JP') for regional chart selection.
	RegionCode string `json:"regionCode,omitzero"`
	// VideoCategoryID: YouTube video category ID to restrict the chart to a specific category.
	VideoCategoryID string `json:"videoCategoryId,omitzero"`
}
```

ListMostPopularVideosParams holds input parameters for [Client.ListMostPopularVideos] (YOUTUBE_LIST_MOST_POPULAR_VIDEOS).

**Campos:**

- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated list of video resource parts that the API response will include.
- `Chart` (`string`) — tag ``json:"chart,omitzero"``: Chart: Identifies the chart to retrieve.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token for pagination; use 'nextPageToken' from a previous response to retrieve the next page of results.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of items to return per page.
- `RegionCode` (`string`) — tag ``json:"regionCode,omitzero"``: RegionCode: ISO 3166-1 alpha-2 country code (e.g., 'US', 'GB', 'JP') for regional chart selection.
- `VideoCategoryID` (`string`) — tag ``json:"videoCategoryId,omitzero"``: VideoCategoryID: YouTube video category ID to restrict the chart to a specific category.

#### `type ListPlaylistImagesParams` (struct)

```go
type ListPlaylistImagesParams struct {
	// ID: Specifies comma-separated playlist image IDs to retrieve.
	ID string `json:"id,omitzero"`
	// Part: Comma-separated list of one or more playlistImage resource properties that the API response will include.
	Part string `json:"part,omitzero"`
	// Parent: Specifies the unique ID of the playlist for which you want to retrieve images.
	Parent string `json:"parent,omitzero"`
	// PageToken: Token for pagination; use nextPageToken from a previous response to retrieve the next page of results.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of images to return.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// OnBehalfOfContentOwner: For YouTube content partners only.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// OnBehalfOfContentOwnerChannel: For YouTube content partners only.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

ListPlaylistImagesParams holds input parameters for [Client.ListPlaylistImages] (YOUTUBE_LIST_PLAYLIST_IMAGES).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: Specifies comma-separated playlist image IDs to retrieve.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated list of one or more playlistImage resource properties that the API response will include.
- `Parent` (`string`) — tag ``json:"parent,omitzero"``: Parent: Specifies the unique ID of the playlist for which you want to retrieve images.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token for pagination; use nextPageToken from a previous response to retrieve the next page of results.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of images to return.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners only.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: For YouTube content partners only.

#### `type ListPlaylistItemsParams` (struct)

```go
type ListPlaylistItemsParams struct {
	// Part: Comma-separated list of playlistItem resource parts to include in the response.
	Part string `json:"part,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// VideoID: Filter results to only those containing the specified video ID.
	VideoID string `json:"videoId,omitzero"`
	// PageToken: The token for the page of results to retrieve.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: The maximum number of items to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// PlaylistID: The unique playlist ID.
	PlaylistID string `json:"playlistId"`
	// OnBehalfOfContentOwner: Note: For YouTube content partners.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

ListPlaylistItemsParams holds input parameters for [Client.ListPlaylistItems] (YOUTUBE_LIST_PLAYLIST_ITEMS).

**Campos:**

- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated list of playlistItem resource parts to include in the response.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `VideoID` (`string`) — tag ``json:"videoId,omitzero"``: VideoID: Filter results to only those containing the specified video ID.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: The token for the page of results to retrieve.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: The maximum number of items to return per page.
- `PlaylistID` (`string`) — tag ``json:"playlistId"``: PlaylistID: The unique playlist ID.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: Note: For YouTube content partners.

#### `type ListPostsParams` (struct)

```go
type ListPostsParams struct {
	// Part: Required comma-separated resource parts: attachments, id, snippet, statistics, status.
	Part string `json:"part"`
	// PostID: Post IDs as CSV or a list.
	PostID string `json:"postId,omitzero"`
	// ChannelID: Channel to list. Specify exactly one of channelId and postId. Owners/managers can retrieve scheduled and archived posts; others see only...
	ChannelID string `json:"channelId,omitzero"`
	// PageToken: nextPageToken from the previous response; applies only with channelId.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Page size for channelId (1–50; provider default 20).
	MaxResults *int64 `json:"maxResults,omitzero"`
}
```

ListPostsParams holds input parameters for [Client.ListPosts] (YOUTUBE_LIST_POSTS).

**Campos:**

- `Part` (`string`) — tag ``json:"part"``: Part: Required comma-separated resource parts: attachments, id, snippet, statistics, status.
- `PostID` (`string`) — tag ``json:"postId,omitzero"``: PostID: Post IDs as CSV or a list.
- `ChannelID` (`string`) — tag ``json:"channelId,omitzero"``: ChannelID: Channel to list. Specify exactly one of channelId and postId. Owners/managers can retrieve scheduled and archived posts; others see only...
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: nextPageToken from the previous response; applies only with channelId.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Page size for channelId (1–50; provider default 20).

#### `type ListRatedVideosParams` (struct)

```go
type ListRatedVideosParams struct {
	// Part: Comma-separated video resource parts to include: brandPartner, contentDetails, fileDetails, id, liveStreamingDetails, localizations,...
	Part string `json:"part"`
	// Rating: Return videos that the authenticated user rated with this value: like or dislike.
	Rating string `json:"rating"`
	// MaxWidth: Maximum width, from 72 through 8192 pixels, of the embedded player returned in the player part.
	MaxWidth *int64 `json:"max_width,omitzero"`
	// MaxHeight: Maximum height, from 72 through 8192 pixels, of the embedded player returned in the player part.
	MaxHeight *int64 `json:"max_height,omitzero"`
	// PageToken: Token from nextPageToken or prevPageToken for the page to retrieve.
	PageToken string `json:"page_token,omitzero"`
	// MaxResults: Maximum number of videos to return, from 1 through 50.
	MaxResults *int64 `json:"max_results,omitzero"`
	// ContentOwnerID: YouTube content partner owner ID on whose behalf to make the request.
	ContentOwnerID string `json:"content_owner_id,omitzero"`
	// LocalizationLanguage: Language code used to localize text in the returned video metadata; sent to YouTube as hl.
	LocalizationLanguage string `json:"localization_language,omitzero"`
}
```

ListRatedVideosParams holds input parameters for [Client.ListRatedVideos] (YOUTUBE_LIST_RATED_VIDEOS).

**Campos:**

- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated video resource parts to include: brandPartner, contentDetails, fileDetails, id, liveStreamingDetails, localizations,...
- `Rating` (`string`) — tag ``json:"rating"``: Rating: Return videos that the authenticated user rated with this value: like or dislike.
- `MaxWidth` (`*int64`) — tag ``json:"max_width,omitzero"``: MaxWidth: Maximum width, from 72 through 8192 pixels, of the embedded player returned in the player part.
- `MaxHeight` (`*int64`) — tag ``json:"max_height,omitzero"``: MaxHeight: Maximum height, from 72 through 8192 pixels, of the embedded player returned in the player part.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Token from nextPageToken or prevPageToken for the page to retrieve.
- `MaxResults` (`*int64`) — tag ``json:"max_results,omitzero"``: MaxResults: Maximum number of videos to return, from 1 through 50.
- `ContentOwnerID` (`string`) — tag ``json:"content_owner_id,omitzero"``: ContentOwnerID: YouTube content partner owner ID on whose behalf to make the request.
- `LocalizationLanguage` (`string`) — tag ``json:"localization_language,omitzero"``: LocalizationLanguage: Language code used to localize text in the returned video metadata; sent to YouTube as hl.

#### `type ListReportTypesParams` (struct)

```go
type ListReportTypesParams struct {
	// PageSize: Requested number of report types in this page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: Token from a previous response's nextPageToken.
	PageToken string `json:"pageToken,omitzero"`
	// IncludeSystemManaged: Include system-managed report types available to eligible content owners.
	IncludeSystemManaged *bool `json:"includeSystemManaged,omitzero"`
	// OnBehalfOfContentOwner: Content owner ID to act for.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

ListReportTypesParams holds input parameters for [Client.ListReportTypes] (YOUTUBE_LIST_REPORT_TYPES).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: Requested number of report types in this page.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token from a previous response's nextPageToken.
- `IncludeSystemManaged` (`*bool`) — tag ``json:"includeSystemManaged,omitzero"``: IncludeSystemManaged: Include system-managed report types available to eligible content owners.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: Content owner ID to act for.

#### `type ListReportingJobsParams` (struct)

```go
type ListReportingJobsParams struct {
	// PageSize: Requested number of jobs in this page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: Token from a previous response's nextPageToken.
	PageToken string `json:"pageToken,omitzero"`
	// IncludeSystemManaged: Include provider-managed jobs that cannot be modified or deleted.
	IncludeSystemManaged *bool `json:"includeSystemManaged,omitzero"`
	// OnBehalfOfContentOwner: Content owner external ID to act for.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

ListReportingJobsParams holds input parameters for [Client.ListReportingJobs] (YOUTUBE_LIST_REPORTING_JOBS).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: Requested number of jobs in this page.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token from a previous response's nextPageToken.
- `IncludeSystemManaged` (`*bool`) — tag ``json:"includeSystemManaged,omitzero"``: IncludeSystemManaged: Include provider-managed jobs that cannot be modified or deleted.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: Content owner external ID to act for.

#### `type ListSuperChatEventsParams` (struct)

```go
type ListSuperChatEventsParams struct {
	// Hl: Language code for formatting the displayString according to language conventions.
	Hl string `json:"hl,omitzero"`
	// Part: Comma-separated list of superChatEvent resource parts to include in the response.
	Part string `json:"part,omitzero"`
	// PageToken: Token for pagination.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of Super Chat events to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
}
```

ListSuperChatEventsParams holds input parameters for [Client.ListSuperChatEvents] (YOUTUBE_LIST_SUPER_CHAT_EVENTS).

**Campos:**

- `Hl` (`string`) — tag ``json:"hl,omitzero"``: Hl: Language code for formatting the displayString according to language conventions.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated list of superChatEvent resource parts to include in the response.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token for pagination.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of Super Chat events to return per page.

#### `type ListThirdPartyLinksParams` (struct)

```go
type ListThirdPartyLinksParams struct {
	// Part: Comma-separated resource parts to return: linkingToken, status, snippet.
	Part string `json:"part"`
	// Type: Filter by the third-party link type.
	Type string `json:"type,omitzero"`
	// LinkingToken: Filter by the given linking token.
	LinkingToken string `json:"linkingToken,omitzero"`
	// ExternalChannelID: Channel ID for delegated access.
	ExternalChannelID string `json:"externalChannelId,omitzero"`
}
```

ListThirdPartyLinksParams holds input parameters for [Client.ListThirdPartyLinks] (YOUTUBE_LIST_THIRD_PARTY_LINKS).

**Campos:**

- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated resource parts to return: linkingToken, status, snippet.
- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Filter by the third-party link type.
- `LinkingToken` (`string`) — tag ``json:"linkingToken,omitzero"``: LinkingToken: Filter by the given linking token.
- `ExternalChannelID` (`string`) — tag ``json:"externalChannelId,omitzero"``: ExternalChannelID: Channel ID for delegated access.

#### `type ListUserPlaylistsParams` (struct)

```go
type ListUserPlaylistsParams struct {
	// Part: Specifies a comma-separated list of one or more playlist resource properties to include in the response.
	Part string `json:"part,omitzero"`
	// PageToken: Token for pagination to retrieve a specific page of results.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of playlists to return.
	MaxResults *int64 `json:"maxResults,omitzero"`
}
```

ListUserPlaylistsParams holds input parameters for [Client.ListUserPlaylists] (YOUTUBE_LIST_USER_PLAYLISTS).

**Campos:**

- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Specifies a comma-separated list of one or more playlist resource properties to include in the response.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token for pagination to retrieve a specific page of results.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of playlists to return.

#### `type ListUserSubscriptionsParams` (struct)

```go
type ListUserSubscriptionsParams struct {
	// Part: Specifies the comma-separated subscription resource parts to include.
	Part string `json:"part,omitzero"`
	// PageToken: Token for a specific page of results, obtained from a previous response.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of subscription items to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
}
```

ListUserSubscriptionsParams holds input parameters for [Client.ListUserSubscriptions] (YOUTUBE_LIST_USER_SUBSCRIPTIONS).

**Campos:**

- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Specifies the comma-separated subscription resource parts to include.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token for a specific page of results, obtained from a previous response.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of subscription items to return per page.

#### `type ListVideoAbuseReportReasonsParams` (struct)

```go
type ListVideoAbuseReportReasonsParams struct {
	// Hl: Language code for text displayed in the API response (BCP-47 format, e.g., 'en_US', 'fr_FR', 'ja_JP').
	Hl string `json:"hl,omitzero"`
	// Part: Comma-separated list of videoAbuseReportReason resource parts to include in the response.
	Part string `json:"part,omitzero"`
}
```

ListVideoAbuseReportReasonsParams holds input parameters for [Client.ListVideoAbuseReportReasons] (YOUTUBE_LIST_VIDEO_ABUSE_REPORT_REASONS).

**Campos:**

- `Hl` (`string`) — tag ``json:"hl,omitzero"``: Hl: Language code for text displayed in the API response (BCP-47 format, e.g., 'en_US', 'fr_FR', 'ja_JP').
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated list of videoAbuseReportReason resource parts to include in the response.

#### `type ListVideoCategoriesParams` (struct)

```go
type ListVideoCategoriesParams struct {
	// Hl: Language code for text values in the API response (e.g., 'en_US', 'es_ES').
	Hl string `json:"hl,omitzero"`
	// ID: Comma-separated list of video category IDs for the resources being retrieved.
	ID string `json:"id,omitzero"`
	// Part: The part parameter specifies the videoCategory resource properties that the API response will include.
	Part string `json:"part,omitzero"`
	// RegionCode: ISO 3166-1 alpha-2 country code (e.g., 'US', 'GB', 'JP') to return categories available in that region.
	RegionCode string `json:"regionCode,omitzero"`
}
```

ListVideoCategoriesParams holds input parameters for [Client.ListVideoCategories] (YOUTUBE_LIST_VIDEO_CATEGORIES).

**Campos:**

- `Hl` (`string`) — tag ``json:"hl,omitzero"``: Hl: Language code for text values in the API response (e.g., 'en_US', 'es_ES').
- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: Comma-separated list of video category IDs for the resources being retrieved.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: The part parameter specifies the videoCategory resource properties that the API response will include.
- `RegionCode` (`string`) — tag ``json:"regionCode,omitzero"``: RegionCode: ISO 3166-1 alpha-2 country code (e.g., 'US', 'GB', 'JP') to return categories available in that region.

#### `type LoadCaptionsParams` (struct)

```go
type LoadCaptionsParams struct {
	// ID: The unique caption track ID assigned by YouTube.
	ID string `json:"id"`
	// Tfmt: Desired format for the caption track.
	Tfmt string `json:"tfmt,omitzero"`
}
```

LoadCaptionsParams holds input parameters for [Client.LoadCaptions] (YOUTUBE_LOAD_CAPTIONS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique caption track ID assigned by YouTube.
- `Tfmt` (`string`) — tag ``json:"tfmt,omitzero"``: Tfmt: Desired format for the caption track.

#### `type MarkCommentAsSpamParams` (struct)

```go
type MarkCommentAsSpamParams struct {
	// ID: Comma-separated list of comment IDs to mark as spam.
	ID string `json:"id"`
}
```

MarkCommentAsSpamParams holds input parameters for [Client.MarkCommentAsSpam] (YOUTUBE_MARK_COMMENT_AS_SPAM).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Comma-separated list of comment IDs to mark as spam.

#### `type MultipartUploadVideoParams` (struct)

```go
type MultipartUploadVideoParams struct {
	// Tags: List of keyword tags (strings) for the video, used to improve discoverability.
	Tags []string `json:"tags,omitzero"`
	// Title: The title for the video.
	Title string `json:"title"`
	// VideoFile: Video file to upload to YouTube.
	VideoFile json.RawMessage `json:"videoFile"`
	// CategoryID: YouTube category ID (e.g., '22' for People & Blogs).
	CategoryID string `json:"categoryId"`
	// Description: Detailed description of the video content.
	Description string `json:"description"`
	// PrivacyStatus: Privacy status: 'public', 'private' (uploader/specified users only), or 'unlisted' (link accessible, not publicly listed).
	PrivacyStatus string `json:"privacyStatus"`
}
```

MultipartUploadVideoParams holds input parameters for [Client.MultipartUploadVideo] (YOUTUBE_MULTIPART_UPLOAD_VIDEO).

**Campos:**

- `Tags` (`[]string`) — tag ``json:"tags,omitzero"``: Tags: List of keyword tags (strings) for the video, used to improve discoverability.
- `Title` (`string`) — tag ``json:"title"``: Title: The title for the video.
- `VideoFile` (`json.RawMessage`) — tag ``json:"videoFile"``: VideoFile: Video file to upload to YouTube.
- `CategoryID` (`string`) — tag ``json:"categoryId"``: CategoryID: YouTube category ID (e.g., '22' for People & Blogs).
- `Description` (`string`) — tag ``json:"description"``: Description: Detailed description of the video content.
- `PrivacyStatus` (`string`) — tag ``json:"privacyStatus"``: PrivacyStatus: Privacy status: 'public', 'private' (uploader/specified users only), or 'unlisted' (link accessible, not publicly listed).

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a YouTube [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every YouTube tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every YouTube
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio YouTube toolkit version
(default [DefaultVersion]).

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed YouTube tool slug.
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
	// redacted of request secrets and live stream ingestion keys.
	Data json.RawMessage
	// Err is the underlying [*composio.ToolExecutionError].
	Err *composio.ToolExecutionError
}
```

ProviderError represents a failure that originated in the YouTube API
while executing a Composio YouTube tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream provider fields such as Code and Status.
Live stream keys and ingestion URLs are redacted from Message, Data, and
Error() output.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed YouTube tool slug.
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
func (e *ProviderError) String() string
```

- **Retornos:** `string`

String returns the same bounded, redacted representation as [ProviderError.Error].

```go
func (e *ProviderError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying [*composio.ToolExecutionError] so callers can
inspect it with [errors.Is] and [errors.As].

#### `type QueryAnalyticsParams` (struct)

```go
type QueryAnalyticsParams struct {
	// IDs: Channel or content owner to report on, such as 'channel==MINE', 'channel==CHANNEL_ID', or 'contentOwner==OWNER_NAME'.
	IDs string `json:"ids"`
	// Sort: Comma-separated dimensions or metrics used to sort rows.
	Sort string `json:"sort,omitzero"`
	// EndDate: Last requested date, in YYYY-MM-DD format.
	EndDate string `json:"endDate"`
	// Filters: Filters joined with semicolons, such as 'video==VIDEO_ID;country==IT'.
	Filters string `json:"filters,omitzero"`
	// Metrics: Comma-separated YouTube Analytics metrics to return, such as 'views' or 'likes,dislikes'.
	Metrics string `json:"metrics"`
	// StartDate: First date to include, in YYYY-MM-DD format.
	StartDate string `json:"startDate"`
	// Dimensions: Comma-separated dimensions used to group the report rows, such as 'day' or 'ageGroup,gender'.
	Dimensions string `json:"dimensions,omitzero"`
	// MaxResults: Maximum number of report rows to return.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// StartIndex: One-based index of the first row to return.
	StartIndex *int64 `json:"startIndex,omitzero"`
	// IncludeHistoricalChannelData: For content owner reports, include watch-time and view data from before channels were linked to the content owner.
	IncludeHistoricalChannelData *bool `json:"includeHistoricalChannelData,omitzero"`
}
```

QueryAnalyticsParams holds input parameters for [Client.QueryAnalytics] (YOUTUBE_QUERY_ANALYTICS).

**Campos:**

- `IDs` (`string`) — tag ``json:"ids"``: IDs: Channel or content owner to report on, such as 'channel==MINE', 'channel==CHANNEL_ID', or 'contentOwner==OWNER_NAME'.
- `Sort` (`string`) — tag ``json:"sort,omitzero"``: Sort: Comma-separated dimensions or metrics used to sort rows.
- `EndDate` (`string`) — tag ``json:"endDate"``: EndDate: Last requested date, in YYYY-MM-DD format.
- `Filters` (`string`) — tag ``json:"filters,omitzero"``: Filters: Filters joined with semicolons, such as 'video==VIDEO_ID;country==IT'.
- `Metrics` (`string`) — tag ``json:"metrics"``: Metrics: Comma-separated YouTube Analytics metrics to return, such as 'views' or 'likes,dislikes'.
- `StartDate` (`string`) — tag ``json:"startDate"``: StartDate: First date to include, in YYYY-MM-DD format.
- `Dimensions` (`string`) — tag ``json:"dimensions,omitzero"``: Dimensions: Comma-separated dimensions used to group the report rows, such as 'day' or 'ageGroup,gender'.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of report rows to return.
- `StartIndex` (`*int64`) — tag ``json:"startIndex,omitzero"``: StartIndex: One-based index of the first row to return.
- `IncludeHistoricalChannelData` (`*bool`) — tag ``json:"includeHistoricalChannelData,omitzero"``: IncludeHistoricalChannelData: For content owner reports, include watch-time and view data from before channels were linked to the content owner.

#### `type RateVideoParams` (struct)

```go
type RateVideoParams struct {
	// ID: The YouTube video ID to rate or remove rating from (typically an 11-character string like 'dQw4w9WgXcQ').
	ID string `json:"id"`
	// Rating: The rating to apply to the video.
	Rating string `json:"rating"`
}
```

RateVideoParams holds input parameters for [Client.RateVideo] (YOUTUBE_RATE_VIDEO).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The YouTube video ID to rate or remove rating from (typically an 11-character string like 'dQw4w9WgXcQ').
- `Rating` (`string`) — tag ``json:"rating"``: Rating: The rating to apply to the video.

#### `type ReplyCommentInput` (struct)

```go
type ReplyCommentInput struct {
	// ParentID is the ID of the parent comment being replied to (required).
	ParentID string
	// Text is the reply body (required). Sent verbatim without trimming.
	Text string
}
```

ReplyCommentInput configures [Client.ReplyComment].

**Campos:**

- `ParentID` (`string`): ParentID is the ID of the parent comment being replied to (required).
- `Text` (`string`): Text is the reply body (required). Sent verbatim without trimming.

#### `type ReplyCommentResult` (struct)

```go
type ReplyCommentResult struct {
	// CommentID is the ID of the newly created reply comment.
	CommentID string
	// ParentID is the parent comment ID.
	ParentID string
	// Text is the reply text reported by YouTube (falls back to input Text).
	Text string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by the tool.
	Raw json.RawMessage
}
```

ReplyCommentResult reports the posted reply returned by [Client.ReplyComment].

**Campos:**

- `CommentID` (`string`): CommentID is the ID of the newly created reply comment.
- `ParentID` (`string`): ParentID is the parent comment ID.
- `Text` (`string`): Text is the reply text reported by YouTube (falls back to input Text).
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON data returned by the tool.

**Métodos:**

```go
func (r ReplyCommentResult) String() string
```

- **Retornos:** `string`

String returns a redacted summary of r without comment text or raw payload.

#### `type ReportVideoAbuseParams` (struct)

```go
type ReportVideoAbuseParams struct {
	// VideoID: Identifies the video that is being reported for containing abusive content.
	VideoID string `json:"videoId"`
	// Comments: Provides any additional information that the reporter wants to add.
	Comments string `json:"comments,omitzero"`
	// Language: Identifies a language spoken by the reporter (e.g., 'en' for English, 'es' for Spanish).
	Language string `json:"language,omitzero"`
	// ReasonID: Specifies the reason that the video is being reported for containing abusive content.
	ReasonID string `json:"reasonId"`
	// SecondaryReasonID: Specifies the secondary reason.
	SecondaryReasonID string `json:"secondaryReasonId,omitzero"`
}
```

ReportVideoAbuseParams holds input parameters for [Client.ReportVideoAbuse] (YOUTUBE_REPORT_VIDEO_ABUSE).

**Campos:**

- `VideoID` (`string`) — tag ``json:"videoId"``: VideoID: Identifies the video that is being reported for containing abusive content.
- `Comments` (`string`) — tag ``json:"comments,omitzero"``: Comments: Provides any additional information that the reporter wants to add.
- `Language` (`string`) — tag ``json:"language,omitzero"``: Language: Identifies a language spoken by the reporter (e.g., 'en' for English, 'es' for Spanish).
- `ReasonID` (`string`) — tag ``json:"reasonId"``: ReasonID: Specifies the reason that the video is being reported for containing abusive content.
- `SecondaryReasonID` (`string`) — tag ``json:"secondaryReasonId,omitzero"``: SecondaryReasonID: Specifies the secondary reason.

#### `type SearchParams` (struct)

```go
type SearchParams struct {
	// Q: Search query term.
	Q string `json:"q"`
	// Part: The part parameter specifies properties to include in the response.
	Part string `json:"part,omitzero"`
	// Type: Restricts search to 'video', 'channel', or 'playlist'; comma-separate for multiple types (e.g., 'video,channel').
	Type string `json:"type,omitzero"`
	// Order: Sort order for YouTube search results.
	Order string `json:"order,omitzero"`
	// ChannelID: Return only resources created by this YouTube channel ID.
	ChannelID string `json:"channelId,omitzero"`
	// EventType: Filter broadcast events by status.
	EventType string `json:"eventType,omitzero"`
	// PageToken: Pagination token from a previous response's 'nextPageToken' or 'prevPageToken', used to retrieve a specific page of results.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of items to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// RegionCode: Return search results for videos viewable in the specified country.
	RegionCode string `json:"regionCode,omitzero"`
	// VideoDuration: Filter videos by duration.
	VideoDuration string `json:"videoDuration,omitzero"`
	// PublishedAfter: Filter results to only include resources created at or after the specified time.
	PublishedAfter string `json:"publishedAfter,omitzero"`
	// PublishedBefore: Filter results to only include resources created before or at the specified time.
	PublishedBefore string `json:"publishedBefore,omitzero"`
	// VideoCategoryID: Filter videos by YouTube video category ID.
	VideoCategoryID string `json:"videoCategoryId,omitzero"`
	// RelevanceLanguage: Return results most relevant to the specified language.
	RelevanceLanguage string `json:"relevanceLanguage,omitzero"`
}
```

SearchParams holds input parameters for [Client.Search] (YOUTUBE_SEARCH_YOU_TUBE).

**Campos:**

- `Q` (`string`) — tag ``json:"q"``: Q: Search query term.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: The part parameter specifies properties to include in the response.
- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Restricts search to 'video', 'channel', or 'playlist'; comma-separate for multiple types (e.g., 'video,channel').
- `Order` (`string`) — tag ``json:"order,omitzero"``: Order: Sort order for YouTube search results.
- `ChannelID` (`string`) — tag ``json:"channelId,omitzero"``: ChannelID: Return only resources created by this YouTube channel ID.
- `EventType` (`string`) — tag ``json:"eventType,omitzero"``: EventType: Filter broadcast events by status.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Pagination token from a previous response's 'nextPageToken' or 'prevPageToken', used to retrieve a specific page of results.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of items to return per page.
- `RegionCode` (`string`) — tag ``json:"regionCode,omitzero"``: RegionCode: Return search results for videos viewable in the specified country.
- `VideoDuration` (`string`) — tag ``json:"videoDuration,omitzero"``: VideoDuration: Filter videos by duration.
- `PublishedAfter` (`string`) — tag ``json:"publishedAfter,omitzero"``: PublishedAfter: Filter results to only include resources created at or after the specified time.
- `PublishedBefore` (`string`) — tag ``json:"publishedBefore,omitzero"``: PublishedBefore: Filter results to only include resources created before or at the specified time.
- `VideoCategoryID` (`string`) — tag ``json:"videoCategoryId,omitzero"``: VideoCategoryID: Filter videos by YouTube video category ID.
- `RelevanceLanguage` (`string`) — tag ``json:"relevanceLanguage,omitzero"``: RelevanceLanguage: Return results most relevant to the specified language.

#### `type SetChannelWatermarkParams` (struct)

```go
type SetChannelWatermarkParams struct {
	// File: JPEG or PNG watermark image, square (1:1), 150x150 to 1920x1920 pixels, up to 1 MiB (1048576 bytes).
	File json.RawMessage `json:"file"`
	// Timing: Watermark display timing.
	Timing json.RawMessage `json:"timing,omitzero"`
	// ChannelID: YouTube channel ID whose watermark will be set.
	ChannelID string `json:"channelId"`
	// TargetChannelID: Channel linked by the watermark; defaults to channelId when omitted.
	TargetChannelID string `json:"targetChannelId,omitzero"`
	// OnBehalfOfContentOwner: Content owner represented by an authorized YouTube CMS user.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

SetChannelWatermarkParams holds input parameters for [Client.SetChannelWatermark] (YOUTUBE_SET_CHANNEL_WATERMARK).

**Campos:**

- `File` (`json.RawMessage`) — tag ``json:"file"``: File: JPEG or PNG watermark image, square (1:1), 150x150 to 1920x1920 pixels, up to 1 MiB (1048576 bytes).
- `Timing` (`json.RawMessage`) — tag ``json:"timing,omitzero"``: Timing: Watermark display timing.
- `ChannelID` (`string`) — tag ``json:"channelId"``: ChannelID: YouTube channel ID whose watermark will be set.
- `TargetChannelID` (`string`) — tag ``json:"targetChannelId,omitzero"``: TargetChannelID: Channel linked by the watermark; defaults to channelId when omitted.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: Content owner represented by an authorized YouTube CMS user.

#### `type SetCommentModerationStatusParams` (struct)

```go
type SetCommentModerationStatusParams struct {
	// ID: Comma-separated list of IDs that identify the comments for which you are updating the moderation status.
	ID string `json:"id"`
	// BanAuthor: If set to true, the author of the comment gets added to the ban list.
	BanAuthor *bool `json:"banAuthor,omitzero"`
	// ModerationStatus: Identifies the new moderation status of the specified comments.
	ModerationStatus string `json:"moderationStatus"`
}
```

SetCommentModerationStatusParams holds input parameters for [Client.SetCommentModerationStatus] (YOUTUBE_SET_COMMENT_MODERATION_STATUS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Comma-separated list of IDs that identify the comments for which you are updating the moderation status.
- `BanAuthor` (`*bool`) — tag ``json:"banAuthor,omitzero"``: BanAuthor: If set to true, the author of the comment gets added to the ban list.
- `ModerationStatus` (`string`) — tag ``json:"moderationStatus"``: ModerationStatus: Identifies the new moderation status of the specified comments.

#### `type SetThumbnailInput` (struct)

```go
type SetThumbnailInput struct {
	// VideoID is the YouTube video ID to update (required).
	VideoID string
	// ThumbnailURL is the publicly accessible https URL of the thumbnail image
	// (JPG, PNG, or GIF under 2 MiB; http is permitted only for local test hosts).
	ThumbnailURL string
}
```

SetThumbnailInput configures [Client.SetThumbnail].

**Campos:**

- `VideoID` (`string`): VideoID is the YouTube video ID to update (required).
- `ThumbnailURL` (`string`): ThumbnailURL is the publicly accessible https URL of the thumbnail image

#### `type SetThumbnailResult` (struct)

```go
type SetThumbnailResult struct {
	// VideoID is the updated video ID.
	VideoID string
	// ThumbnailURL is the thumbnail URL submitted to YouTube.
	ThumbnailURL string
	// Thumbnails holds the thumbnails JSON object returned by YouTube when present.
	Thumbnails json.RawMessage
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by the tool.
	Raw json.RawMessage
}
```

SetThumbnailResult reports the outcome of [Client.SetThumbnail].

**Campos:**

- `VideoID` (`string`): VideoID is the updated video ID.
- `ThumbnailURL` (`string`): ThumbnailURL is the thumbnail URL submitted to YouTube.
- `Thumbnails` (`json.RawMessage`): Thumbnails holds the thumbnails JSON object returned by YouTube when present.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON data returned by the tool.

**Métodos:**

```go
func (r SetThumbnailResult) String() string
```

- **Retornos:** `string`

String returns a redacted summary of r without raw payload contents.

#### `type StreamLiveChatMessagesParams` (struct)

```go
type StreamLiveChatMessagesParams struct {
	// Hl: Localization language returned by i18nLanguages.list; provider default en-US.
	Hl string `json:"hl,omitzero"`
	// Part: Required resource parts: id, snippet, authorDetails.
	Part string `json:"part"`
	// PageToken: Previous nextPageToken to resume this streaming route.
	PageToken string `json:"pageToken,omitzero"`
	// LiveChatID: Live chat ID from liveBroadcast.snippet.liveChatId or video.liveStreamingDetails.activeLiveChatId.
	LiveChatID string `json:"liveChatId"`
	// MaxBatches: Local cap on batches whose messages are retained in full, including empty batches.
	MaxBatches *int64 `json:"maxBatches,omitzero"`
	// MaxResults: Provider batch size, 200–2000; default 500.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// MaxMessages: Local message cap across batches.
	MaxMessages *int64 `json:"maxMessages,omitzero"`
	// WindowSeconds: Local collection window including connection setup.
	WindowSeconds *float64 `json:"windowSeconds,omitzero"`
	// ProfileImageSize: Square profile image size in pixels (uint32 integer).
	ProfileImageSize *int64 `json:"profileImageSize,omitzero"`
}
```

StreamLiveChatMessagesParams holds input parameters for [Client.StreamLiveChatMessages] (YOUTUBE_STREAM_LIVE_CHAT_MESSAGES).

**Campos:**

- `Hl` (`string`) — tag ``json:"hl,omitzero"``: Hl: Localization language returned by i18nLanguages.list; provider default en-US.
- `Part` (`string`) — tag ``json:"part"``: Part: Required resource parts: id, snippet, authorDetails.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Previous nextPageToken to resume this streaming route.
- `LiveChatID` (`string`) — tag ``json:"liveChatId"``: LiveChatID: Live chat ID from liveBroadcast.snippet.liveChatId or video.liveStreamingDetails.activeLiveChatId.
- `MaxBatches` (`*int64`) — tag ``json:"maxBatches,omitzero"``: MaxBatches: Local cap on batches whose messages are retained in full, including empty batches.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Provider batch size, 200–2000; default 500.
- `MaxMessages` (`*int64`) — tag ``json:"maxMessages,omitzero"``: MaxMessages: Local message cap across batches.
- `WindowSeconds` (`*float64`) — tag ``json:"windowSeconds,omitzero"``: WindowSeconds: Local collection window including connection setup.
- `ProfileImageSize` (`*int64`) — tag ``json:"profileImageSize,omitzero"``: ProfileImageSize: Square profile image size in pixels (uint32 integer).

#### `type SubscribeChannelParams` (struct)

```go
type SubscribeChannelParams struct {
	// ChannelID: Unique identifier (ID) of the YouTube channel to subscribe to (typically starts with 'UC').
	ChannelID string `json:"channelId"`
}
```

SubscribeChannelParams holds input parameters for [Client.SubscribeChannel] (YOUTUBE_SUBSCRIBE_CHANNEL).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channelId"``: ChannelID: Unique identifier (ID) of the YouTube channel to subscribe to (typically starts with 'UC').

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

ToolResult holds the structured output returned by a Composio YouTube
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

```go
func (r ToolResult) String() string
```

- **Retornos:** `string`

String returns a redacted summary of r that never exposes raw response
payloads, personal data, or live stream ingestion keys.

#### `type TransitionLiveBroadcastParams` (struct)

```go
type TransitionLiveBroadcastParams struct {
	// ID: Unique ID of the live broadcast to transition.
	ID string `json:"id"`
	// Part: Comma-separated liveBroadcast resource parts to include in the response.
	Part string `json:"part"`
	// BroadcastStatus: Target lifecycle status.
	BroadcastStatus string `json:"broadcastStatus"`
	// OnBehalfOfContentOwner: For YouTube content partners, the content owner on whose behalf the authorized CMS user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// OnBehalfOfContentOwnerChannel: For YouTube content partners, the channel whose broadcast is transitioned.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

TransitionLiveBroadcastParams holds input parameters for [Client.TransitionLiveBroadcast] (YOUTUBE_TRANSITION_LIVE_BROADCAST).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Unique ID of the live broadcast to transition.
- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated liveBroadcast resource parts to include in the response.
- `BroadcastStatus` (`string`) — tag ``json:"broadcastStatus"``: BroadcastStatus: Target lifecycle status.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners, the content owner on whose behalf the authorized CMS user acts.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: For YouTube content partners, the channel whose broadcast is transitioned.

#### `type TransitionLiveChatMessageParams` (struct)

```go
type TransitionLiveChatMessageParams struct {
	// ID: ID of the active live chat poll message to close.
	ID string `json:"id"`
	// Part: Comma-separated response parts: id, snippet, authorDetails.
	Part string `json:"part,omitzero"`
	// Status: Target status. Only closed is supported; the poll must currently be active.
	Status string `json:"status"`
}
```

TransitionLiveChatMessageParams holds input parameters for [Client.TransitionLiveChatMessage] (YOUTUBE_TRANSITION_LIVE_CHAT_MESSAGE).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the active live chat poll message to close.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated response parts: id, snippet, authorDetails.
- `Status` (`string`) — tag ``json:"status"``: Status: Target status. Only closed is supported; the poll must currently be active.

#### `type UnsetChannelWatermarkParams` (struct)

```go
type UnsetChannelWatermarkParams struct {
	// ChannelID: YouTube channel ID whose API-configured watermark will be removed.
	ChannelID string `json:"channelId"`
	// OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the authenticated CMS user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

UnsetChannelWatermarkParams holds input parameters for [Client.UnsetChannelWatermark] (YOUTUBE_UNSET_CHANNEL_WATERMARK).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channelId"``: ChannelID: YouTube channel ID whose API-configured watermark will be removed.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the authenticated CMS user acts.

#### `type UnsubscribeChannelParams` (struct)

```go
type UnsubscribeChannelParams struct {
	// SubscriptionID: The unique subscription ID to delete.
	SubscriptionID string `json:"subscriptionId"`
}
```

UnsubscribeChannelParams holds input parameters for [Client.UnsubscribeChannel] (YOUTUBE_UNSUBSCRIBE_CHANNEL).

**Campos:**

- `SubscriptionID` (`string`) — tag ``json:"subscriptionId"``: SubscriptionID: The unique subscription ID to delete.

#### `type UpdateAnalyticsGroupParams` (struct)

```go
type UpdateAnalyticsGroupParams struct {
	// ID: The ID of the Analytics group to update.
	ID string `json:"id"`
	// Snippet: The group's metadata.
	Snippet json.RawMessage `json:"snippet"`
	// OnBehalfOfContentOwner: For YouTube content partners only: the content owner on whose behalf the linked authenticated account acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

UpdateAnalyticsGroupParams holds input parameters for [Client.UpdateAnalyticsGroup] (YOUTUBE_UPDATE_ANALYTICS_GROUP).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the Analytics group to update.
- `Snippet` (`json.RawMessage`) — tag ``json:"snippet"``: Snippet: The group's metadata.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners only: the content owner on whose behalf the linked authenticated account acts.

#### `type UpdateCaptionParams` (struct)

```go
type UpdateCaptionParams struct {
	// ID: The unique caption track ID assigned by YouTube.
	ID string `json:"id"`
	// Snippet: Snippet object containing the caption properties to update.
	Snippet json.RawMessage `json:"snippet"`
}
```

UpdateCaptionParams holds input parameters for [Client.UpdateCaption] (YOUTUBE_UPDATE_CAPTION).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique caption track ID assigned by YouTube.
- `Snippet` (`json.RawMessage`) — tag ``json:"snippet"``: Snippet: Snippet object containing the caption properties to update.

#### `type UpdateChannelParams` (struct)

```go
type UpdateChannelParams struct {
	// ID: The channel ID being updated.
	ID string `json:"id"`
	// Part: Comma-separated list of channel resource properties to update.
	Part string `json:"part,omitzero"`
	// Localizations: Translated metadata for the channel, keyed by BCP-47 language code (e.g., 'es' for Spanish, 'fr' for French).
	Localizations json.RawMessage `json:"localizations,omitzero"`
	// BrandingSettings: Container for channel branding settings.
	BrandingSettings json.RawMessage `json:"brandingSettings,omitzero"`
	// InvideoPromotion: The invideoPromotion object encapsulates information about a promotional campaign associated with the channel.
	InvideoPromotion json.RawMessage `json:"invideoPromotion,omitzero"`
	// OnBehalfOfContentOwner: For authorized requests only.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

UpdateChannelParams holds input parameters for [Client.UpdateChannel] (YOUTUBE_UPDATE_CHANNEL).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The channel ID being updated.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated list of channel resource properties to update.
- `Localizations` (`json.RawMessage`) — tag ``json:"localizations,omitzero"``: Localizations: Translated metadata for the channel, keyed by BCP-47 language code (e.g., 'es' for Spanish, 'fr' for French).
- `BrandingSettings` (`json.RawMessage`) — tag ``json:"brandingSettings,omitzero"``: BrandingSettings: Container for channel branding settings.
- `InvideoPromotion` (`json.RawMessage`) — tag ``json:"invideoPromotion,omitzero"``: InvideoPromotion: The invideoPromotion object encapsulates information about a promotional campaign associated with the channel.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For authorized requests only.

#### `type UpdateChannelSectionParams` (struct)

```go
type UpdateChannelSectionParams struct {
	// ID: The ID that YouTube uses to uniquely identify the channel section to update.
	ID string `json:"id"`
	// Snippet: Snippet details for the channel section update.
	Snippet json.RawMessage `json:"snippet,omitzero"`
	// ContentDetails: Content details for the channel section.
	ContentDetails json.RawMessage `json:"contentDetails,omitzero"`
}
```

UpdateChannelSectionParams holds input parameters for [Client.UpdateChannelSection] (YOUTUBE_UPDATE_CHANNEL_SECTION).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID that YouTube uses to uniquely identify the channel section to update.
- `Snippet` (`json.RawMessage`) — tag ``json:"snippet,omitzero"``: Snippet: Snippet details for the channel section update.
- `ContentDetails` (`json.RawMessage`) — tag ``json:"contentDetails,omitzero"``: ContentDetails: Content details for the channel section.

#### `type UpdateCommentParams` (struct)

```go
type UpdateCommentParams struct {
	// ID: The unique ID of the comment to update.
	ID string `json:"id"`
	// TextOriginal: The new text content for the comment.
	TextOriginal string `json:"textOriginal"`
}
```

UpdateCommentParams holds input parameters for [Client.UpdateComment] (YOUTUBE_UPDATE_COMMENT).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique ID of the comment to update.
- `TextOriginal` (`string`) — tag ``json:"textOriginal"``: TextOriginal: The new text content for the comment.

#### `type UpdateLiveBroadcastParams` (struct)

```go
type UpdateLiveBroadcastParams struct {
	// Title: New broadcast title.
	Title string `json:"title,omitzero"`
	// EnableDvr: Whether viewers can use DVR controls.
	EnableDvr *bool `json:"enableDvr,omitzero"`
	// CategoryID: New YouTube video category ID for the broadcast.
	CategoryID string `json:"categoryId,omitzero"`
	// BroadcastID: ID of the owned live broadcast to update.
	BroadcastID string `json:"broadcastId"`
	// Description: New broadcast description, up to 5000 characters.
	Description string `json:"description,omitzero"`
	// EnableEmbed: Whether the broadcast can play in an embedded player.
	EnableEmbed *bool `json:"enableEmbed,omitzero"`
	// PrivacyStatus: New broadcast visibility.
	PrivacyStatus string `json:"privacyStatus,omitzero"`
	// EnableAutoStop: Whether the broadcast stops when its bound stream becomes inactive.
	EnableAutoStop *bool `json:"enableAutoStop,omitzero"`
	// EnableAutoStart: Whether the broadcast starts when its bound stream becomes active.
	EnableAutoStart *bool `json:"enableAutoStart,omitzero"`
	// RecordFromStart: Whether recording starts automatically when the broadcast goes live.
	RecordFromStart *bool `json:"recordFromStart,omitzero"`
	// ScheduledEndTime: New ISO 8601 scheduled end time; a timezone is required.
	ScheduledEndTime string `json:"scheduledEndTime,omitzero"`
	// AvailabilityConfig: New global exclusions or region-specific broadcast availability.
	AvailabilityConfig json.RawMessage `json:"availabilityConfig,omitzero"`
	// ScheduledStartTime: New ISO 8601 scheduled start time; a timezone is required.
	ScheduledStartTime string `json:"scheduledStartTime,omitzero"`
	// EnableMonitorStream: Whether the private monitor stream is enabled.
	EnableMonitorStream *bool `json:"enableMonitorStream,omitzero"`
	// EnableClosedCaptions: Whether HTTP POST closed captions are enabled.
	EnableClosedCaptions *bool `json:"enableClosedCaptions,omitzero"`
	// BroadcastStreamDelayMs: Monitor-stream broadcast delay in milliseconds.
	BroadcastStreamDelayMs *int64 `json:"broadcastStreamDelayMs,omitzero"`
	// OnBehalfOfContentOwner: For authorized CMS users, the content owner on whose behalf to update.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// OnBehalfOfContentOwnerChannel: Channel linked to onBehalfOfContentOwner; both CMS fields are required together.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

UpdateLiveBroadcastParams holds input parameters for [Client.UpdateLiveBroadcast] (YOUTUBE_UPDATE_LIVE_BROADCAST).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: New broadcast title.
- `EnableDvr` (`*bool`) — tag ``json:"enableDvr,omitzero"``: EnableDvr: Whether viewers can use DVR controls.
- `CategoryID` (`string`) — tag ``json:"categoryId,omitzero"``: CategoryID: New YouTube video category ID for the broadcast.
- `BroadcastID` (`string`) — tag ``json:"broadcastId"``: BroadcastID: ID of the owned live broadcast to update.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New broadcast description, up to 5000 characters.
- `EnableEmbed` (`*bool`) — tag ``json:"enableEmbed,omitzero"``: EnableEmbed: Whether the broadcast can play in an embedded player.
- `PrivacyStatus` (`string`) — tag ``json:"privacyStatus,omitzero"``: PrivacyStatus: New broadcast visibility.
- `EnableAutoStop` (`*bool`) — tag ``json:"enableAutoStop,omitzero"``: EnableAutoStop: Whether the broadcast stops when its bound stream becomes inactive.
- `EnableAutoStart` (`*bool`) — tag ``json:"enableAutoStart,omitzero"``: EnableAutoStart: Whether the broadcast starts when its bound stream becomes active.
- `RecordFromStart` (`*bool`) — tag ``json:"recordFromStart,omitzero"``: RecordFromStart: Whether recording starts automatically when the broadcast goes live.
- `ScheduledEndTime` (`string`) — tag ``json:"scheduledEndTime,omitzero"``: ScheduledEndTime: New ISO 8601 scheduled end time; a timezone is required.
- `AvailabilityConfig` (`json.RawMessage`) — tag ``json:"availabilityConfig,omitzero"``: AvailabilityConfig: New global exclusions or region-specific broadcast availability.
- `ScheduledStartTime` (`string`) — tag ``json:"scheduledStartTime,omitzero"``: ScheduledStartTime: New ISO 8601 scheduled start time; a timezone is required.
- `EnableMonitorStream` (`*bool`) — tag ``json:"enableMonitorStream,omitzero"``: EnableMonitorStream: Whether the private monitor stream is enabled.
- `EnableClosedCaptions` (`*bool`) — tag ``json:"enableClosedCaptions,omitzero"``: EnableClosedCaptions: Whether HTTP POST closed captions are enabled.
- `BroadcastStreamDelayMs` (`*int64`) — tag ``json:"broadcastStreamDelayMs,omitzero"``: BroadcastStreamDelayMs: Monitor-stream broadcast delay in milliseconds.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For authorized CMS users, the content owner on whose behalf to update.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: Channel linked to onBehalfOfContentOwner; both CMS fields are required together.

#### `type UpdateLiveStreamParams` (struct)

```go
type UpdateLiveStreamParams struct {
	// ID: ID of the live stream to update.
	ID string `json:"id"`
	// Cdn: Optional existing immutable CDN settings; must match the stream being updated.
	Cdn json.RawMessage `json:"cdn,omitzero"`
	// Part: Comma-separated parts: cdn, contentDetails, id, snippet, status.
	Part string `json:"part"`
	// Snippet: Required stream title and optional replacement description.
	Snippet json.RawMessage `json:"snippet"`
	// ContentDetails: Optional existing immutable reusability; must match the stream.
	ContentDetails json.RawMessage `json:"contentDetails,omitzero"`
	// OnBehalfOfContentOwner: For YouTube content partners: content owner ID linked to the authenticated CMS account.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// OnBehalfOfContentOwnerChannel: For YouTube content partners: target channel ID linked to the specified content owner.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}
```

UpdateLiveStreamParams holds input parameters for [Client.UpdateLiveStream] (YOUTUBE_UPDATE_LIVE_STREAM).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the live stream to update.
- `Cdn` (`json.RawMessage`) — tag ``json:"cdn,omitzero"``: Cdn: Optional existing immutable CDN settings; must match the stream being updated.
- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated parts: cdn, contentDetails, id, snippet, status.
- `Snippet` (`json.RawMessage`) — tag ``json:"snippet"``: Snippet: Required stream title and optional replacement description.
- `ContentDetails` (`json.RawMessage`) — tag ``json:"contentDetails,omitzero"``: ContentDetails: Optional existing immutable reusability; must match the stream.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners: content owner ID linked to the authenticated CMS account.
- `OnBehalfOfContentOwnerChannel` (`string`) — tag ``json:"onBehalfOfContentOwnerChannel,omitzero"``: OnBehalfOfContentOwnerChannel: For YouTube content partners: target channel ID linked to the specified content owner.

#### `type UpdatePlaylistImageParams` (struct)

```go
type UpdatePlaylistImageParams struct {
	// ID: Existing playlist image ID returned by playlistImages.list or playlistImages.insert (not just a playlist ID).
	ID string `json:"id"`
	// File: Required replacement JPEG or PNG image, at most 50 MiB, square (1:1) within 5% tolerance.
	File json.RawMessage `json:"file"`
	// OnBehalfOfContentOwner: Content-owner ID for authorized YouTube CMS partners acting on that owner's behalf.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

UpdatePlaylistImageParams holds input parameters for [Client.UpdatePlaylistImage] (YOUTUBE_UPDATE_PLAYLIST_IMAGE).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Existing playlist image ID returned by playlistImages.list or playlistImages.insert (not just a playlist ID).
- `File` (`json.RawMessage`) — tag ``json:"file"``: File: Required replacement JPEG or PNG image, at most 50 MiB, square (1:1) within 5% tolerance.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: Content-owner ID for authorized YouTube CMS partners acting on that owner's behalf.

#### `type UpdatePlaylistItemParams` (struct)

```go
type UpdatePlaylistItemParams struct {
	// ID: The ID of the playlist item to update.
	ID string `json:"id"`
	// Part: Comma-separated list of playlistItem resource properties to include in the API response.
	Part string `json:"part,omitzero"`
	// Status: Status object for updating playlist item privacy.
	Status json.RawMessage `json:"status,omitzero"`
	// Snippet: The snippet object contains basic details about the playlist item that can be modified.
	Snippet json.RawMessage `json:"snippet"`
	// ContentDetails: Content details containing additional modifiable properties.
	ContentDetails json.RawMessage `json:"contentDetails,omitzero"`
	// OnBehalfOfContentOwner: For YouTube content partners only.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

UpdatePlaylistItemParams holds input parameters for [Client.UpdatePlaylistItem] (YOUTUBE_UPDATE_PLAYLIST_ITEM).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the playlist item to update.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: Comma-separated list of playlistItem resource properties to include in the API response.
- `Status` (`json.RawMessage`) — tag ``json:"status,omitzero"``: Status: Status object for updating playlist item privacy.
- `Snippet` (`json.RawMessage`) — tag ``json:"snippet"``: Snippet: The snippet object contains basic details about the playlist item that can be modified.
- `ContentDetails` (`json.RawMessage`) — tag ``json:"contentDetails,omitzero"``: ContentDetails: Content details containing additional modifiable properties.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: For YouTube content partners only.

#### `type UpdatePlaylistParams` (struct)

```go
type UpdatePlaylistParams struct {
	// ID: The playlist's unique YouTube ID.
	ID string `json:"id"`
	// Part: The part parameter specifies a comma-separated list of playlist resource properties that the API response will include.
	Part string `json:"part,omitzero"`
	// Status: Information about the playlist's privacy and podcast status.
	Status json.RawMessage `json:"status,omitzero"`
	// Snippet: The snippet object contains basic details about the playlist, including title and description.
	Snippet json.RawMessage `json:"snippet"`
	// OnBehalfOfContentOwner: This parameter is intended exclusively for YouTube content partners.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

UpdatePlaylistParams holds input parameters for [Client.UpdatePlaylist] (YOUTUBE_UPDATE_PLAYLIST).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The playlist's unique YouTube ID.
- `Part` (`string`) — tag ``json:"part,omitzero"``: Part: The part parameter specifies a comma-separated list of playlist resource properties that the API response will include.
- `Status` (`json.RawMessage`) — tag ``json:"status,omitzero"``: Status: Information about the playlist's privacy and podcast status.
- `Snippet` (`json.RawMessage`) — tag ``json:"snippet"``: Snippet: The snippet object contains basic details about the playlist, including title and description.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: This parameter is intended exclusively for YouTube content partners.

#### `type UpdatePostParams` (struct)

```go
type UpdatePostParams struct {
	// ID: ID of the post to update.
	ID string `json:"id"`
	// Part: Required comma-separated parts.
	Part string `json:"part"`
	// Snippet: Required replacement text.
	Snippet json.RawMessage `json:"snippet"`
}
```

UpdatePostParams holds input parameters for [Client.UpdatePost] (YOUTUBE_UPDATE_POST).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the post to update.
- `Part` (`string`) — tag ``json:"part"``: Part: Required comma-separated parts.
- `Snippet` (`json.RawMessage`) — tag ``json:"snippet"``: Snippet: Required replacement text.

#### `type UpdateThirdPartyLinkParams` (struct)

```go
type UpdateThirdPartyLinkParams struct {
	// ETag: ETag of the resource, if supplied.
	ETag string `json:"etag,omitzero"`
	// Kind: Resource kind, if supplied.
	Kind string `json:"kind,omitzero"`
	// Part: Comma-separated request and response parts: linkingToken, status, snippet.
	Part string `json:"part"`
	// Status: Link status to update when status is selected.
	Status json.RawMessage `json:"status,omitzero"`
	// Snippet: Basic link details to update when snippet is selected.
	Snippet json.RawMessage `json:"snippet,omitzero"`
	// LinkingToken: Token identifying the linked YouTube account and channel.
	LinkingToken string `json:"linkingToken,omitzero"`
	// ExternalChannelID: Channel ID to which changes should be applied, for delegation.
	ExternalChannelID string `json:"externalChannelId,omitzero"`
}
```

UpdateThirdPartyLinkParams holds input parameters for [Client.UpdateThirdPartyLink] (YOUTUBE_UPDATE_THIRD_PARTY_LINK).

**Campos:**

- `ETag` (`string`) — tag ``json:"etag,omitzero"``: ETag: ETag of the resource, if supplied.
- `Kind` (`string`) — tag ``json:"kind,omitzero"``: Kind: Resource kind, if supplied.
- `Part` (`string`) — tag ``json:"part"``: Part: Comma-separated request and response parts: linkingToken, status, snippet.
- `Status` (`json.RawMessage`) — tag ``json:"status,omitzero"``: Status: Link status to update when status is selected.
- `Snippet` (`json.RawMessage`) — tag ``json:"snippet,omitzero"``: Snippet: Basic link details to update when snippet is selected.
- `LinkingToken` (`string`) — tag ``json:"linkingToken,omitzero"``: LinkingToken: Token identifying the linked YouTube account and channel.
- `ExternalChannelID` (`string`) — tag ``json:"externalChannelId,omitzero"``: ExternalChannelID: Channel ID to which changes should be applied, for delegation.

#### `type UpdateThumbnailParams` (struct)

```go
type UpdateThumbnailParams struct {
	// VideoID: Identifier of the YouTube video for which to update the thumbnail.
	VideoID string `json:"videoId"`
	// ThumbnailURL: Publicly accessible URL of the new thumbnail image.
	ThumbnailURL string `json:"thumbnailUrl"`
}
```

UpdateThumbnailParams holds input parameters for [Client.UpdateThumbnail] (YOUTUBE_UPDATE_THUMBNAIL).

**Campos:**

- `VideoID` (`string`) — tag ``json:"videoId"``: VideoID: Identifier of the YouTube video for which to update the thumbnail.
- `ThumbnailURL` (`string`) — tag ``json:"thumbnailUrl"``: ThumbnailURL: Publicly accessible URL of the new thumbnail image.

#### `type UpdateVideoParams` (struct)

```go
type UpdateVideoParams struct {
	// Tags: New tags as a list of strings.
	Tags []string `json:"tags,omitzero"`
	// Title: New video title as a string.
	Title string `json:"title,omitzero"`
	// VideoID: The video's unique YouTube ID (string).
	VideoID string `json:"video_id"`
	// CategoryID: New YouTube category ID as a string.
	CategoryID string `json:"category_id,omitzero"`
	// Description: New video description as a string.
	Description string `json:"description,omitzero"`
	// PrivacyStatus: New privacy status.
	PrivacyStatus string `json:"privacy_status,omitzero"`
	// ComposioExecutionMessage: Internal field for execution messages about input processing.
	ComposioExecutionMessage string `json:"composio_execution_message,omitzero"`
}
```

UpdateVideoParams holds input parameters for [Client.UpdateVideo] (YOUTUBE_UPDATE_VIDEO).

**Campos:**

- `Tags` (`[]string`) — tag ``json:"tags,omitzero"``: Tags: New tags as a list of strings.
- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: New video title as a string.
- `VideoID` (`string`) — tag ``json:"video_id"``: VideoID: The video's unique YouTube ID (string).
- `CategoryID` (`string`) — tag ``json:"category_id,omitzero"``: CategoryID: New YouTube category ID as a string.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New video description as a string.
- `PrivacyStatus` (`string`) — tag ``json:"privacy_status,omitzero"``: PrivacyStatus: New privacy status.
- `ComposioExecutionMessage` (`string`) — tag ``json:"composio_execution_message,omitzero"``: ComposioExecutionMessage: Internal field for execution messages about input processing.

#### `type UploadCaptionInput` (struct)

```go
type UploadCaptionInput struct {
	// VideoID is the owned YouTube video ID receiving the caption track (required).
	VideoID string
	// Language is the BCP-47 language tag, such as "pt-BR" or "en" (required).
	Language string
	// Name is the viewer-visible caption track name, up to 150 characters (required).
	// Sent verbatim without trimming.
	Name string
	// FileName is the caption filename sent to Composio storage, such as
	// "captions.srt" (required).
	FileName string
	// MIMEType is the optional caption MIME type. Defaults to
	// "application/octet-stream" when empty.
	MIMEType string
	// Body supplies the caption bytes (required, up to [MaxCaptionBytes]).
	Body io.Reader
	// ContentLength is the optional byte length of Body.
	ContentLength int64
	// MD5 is the optional hex-encoded MD5 digest of Body.
	MD5 string
	// IsDraft optionally hides the caption track from viewers as a draft.
	IsDraft *bool
	// OnBehalfOfContentOwner is the optional CMS content owner parameter.
	OnBehalfOfContentOwner string
}
```

UploadCaptionInput configures [Client.UploadCaption].

**Campos:**

- `VideoID` (`string`): VideoID is the owned YouTube video ID receiving the caption track (required).
- `Language` (`string`): Language is the BCP-47 language tag, such as "pt-BR" or "en" (required).
- `Name` (`string`): Name is the viewer-visible caption track name, up to 150 characters (required).
- `FileName` (`string`): FileName is the caption filename sent to Composio storage, such as
- `MIMEType` (`string`): MIMEType is the optional caption MIME type. Defaults to
- `Body` (`io.Reader`): Body supplies the caption bytes (required, up to [MaxCaptionBytes]).
- `ContentLength` (`int64`): ContentLength is the optional byte length of Body.
- `MD5` (`string`): MD5 is the optional hex-encoded MD5 digest of Body.
- `IsDraft` (`*bool`): IsDraft optionally hides the caption track from viewers as a draft.
- `OnBehalfOfContentOwner` (`string`): OnBehalfOfContentOwner is the optional CMS content owner parameter.

#### `type UploadCaptionMediaParams` (struct)

```go
type UploadCaptionMediaParams struct {
	// ID: The YouTube caption track ID whose media will be replaced.
	ID string `json:"id"`
	// CaptionFile: Caption file to upload, up to 100 MB.
	CaptionFile json.RawMessage `json:"captionFile"`
	// OnBehalfOfContentOwner: YouTube content owner for whom the request is made.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

UploadCaptionMediaParams holds input parameters for [Client.UploadCaptionMedia] (YOUTUBE_UPLOAD_CAPTION_MEDIA).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The YouTube caption track ID whose media will be replaced.
- `CaptionFile` (`json.RawMessage`) — tag ``json:"captionFile"``: CaptionFile: Caption file to upload, up to 100 MB.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: YouTube content owner for whom the request is made.

#### `type UploadCaptionResult` (struct)

```go
type UploadCaptionResult struct {
	// CaptionID is the created YouTube caption track ID.
	CaptionID string
	// VideoID is the target video ID.
	VideoID string
	// Language is the BCP-47 language tag.
	Language string
	// Name is the caption track name.
	Name string
	// S3Key is the Composio storage key assigned to the uploaded caption file.
	S3Key string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by the tool.
	Raw json.RawMessage
}
```

UploadCaptionResult reports the created caption track returned by
[Client.UploadCaption].

**Campos:**

- `CaptionID` (`string`): CaptionID is the created YouTube caption track ID.
- `VideoID` (`string`): VideoID is the target video ID.
- `Language` (`string`): Language is the BCP-47 language tag.
- `Name` (`string`): Name is the caption track name.
- `S3Key` (`string`): S3Key is the Composio storage key assigned to the uploaded caption file.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON data returned by the tool.

**Métodos:**

```go
func (r UploadCaptionResult) String() string
```

- **Retornos:** `string`

String returns a redacted summary of r without raw payload contents.

#### `type UploadCaptionTrackParams` (struct)

```go
type UploadCaptionTrackParams struct {
	// File: Caption file to upload, up to 100 MB.
	File json.RawMessage `json:"file"`
	// Name: Viewer-visible caption track name, up to 150 characters.
	Name string `json:"name"`
	// IsDraft: Whether the new caption track is hidden from viewers as a draft.
	IsDraft *bool `json:"isDraft,omitzero"`
	// VideoID: The ID of the owned YouTube video that will receive the caption track.
	VideoID string `json:"videoId"`
	// Language: BCP-47 language tag for the caption track, such as en or es.
	Language string `json:"language"`
	// OnBehalfOfContentOwner: YouTube content owner for whom the request is made.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

UploadCaptionTrackParams holds input parameters for [Client.UploadCaptionTrack] (YOUTUBE_UPLOAD_CAPTION_TRACK).

**Campos:**

- `File` (`json.RawMessage`) — tag ``json:"file"``: File: Caption file to upload, up to 100 MB.
- `Name` (`string`) — tag ``json:"name"``: Name: Viewer-visible caption track name, up to 150 characters.
- `IsDraft` (`*bool`) — tag ``json:"isDraft,omitzero"``: IsDraft: Whether the new caption track is hidden from viewers as a draft.
- `VideoID` (`string`) — tag ``json:"videoId"``: VideoID: The ID of the owned YouTube video that will receive the caption track.
- `Language` (`string`) — tag ``json:"language"``: Language: BCP-47 language tag for the caption track, such as en or es.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: YouTube content owner for whom the request is made.

#### `type UploadChannelBannerParams` (struct)

```go
type UploadChannelBannerParams struct {
	// BannerFile: JPEG or PNG channel banner image to upload, up to 6 MiB.
	BannerFile json.RawMessage `json:"bannerFile"`
	// OnBehalfOfContentOwner: YouTube content owner for whom the request is made.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}
```

UploadChannelBannerParams holds input parameters for [Client.UploadChannelBanner] (YOUTUBE_UPLOAD_CHANNEL_BANNER).

**Campos:**

- `BannerFile` (`json.RawMessage`) — tag ``json:"bannerFile"``: BannerFile: JPEG or PNG channel banner image to upload, up to 6 MiB.
- `OnBehalfOfContentOwner` (`string`) — tag ``json:"onBehalfOfContentOwner,omitzero"``: OnBehalfOfContentOwner: YouTube content owner for whom the request is made.

#### `type UploadPostImageParams` (struct)

```go
type UploadPostImageParams struct {
	// File: Nonempty JPEG, PNG, GIF, or WebP image, at most 16 MiB, with aspect ratio between 2:5 and 5:2 inclusive.
	File json.RawMessage `json:"file"`
	// ChannelID: Channel that will publish the post using this image.
	ChannelID string `json:"channelId"`
}
```

UploadPostImageParams holds input parameters for [Client.UploadPostImage] (YOUTUBE_UPLOAD_POST_IMAGE).

**Campos:**

- `File` (`json.RawMessage`) — tag ``json:"file"``: File: Nonempty JPEG, PNG, GIF, or WebP image, at most 16 MiB, with aspect ratio between 2:5 and 5:2 inclusive.
- `ChannelID` (`string`) — tag ``json:"channelId"``: ChannelID: Channel that will publish the post using this image.

#### `type UploadVideoParams` (struct)

```go
type UploadVideoParams struct {
	// Tags: List of keyword tags (strings) for the video, used to improve discoverability.
	Tags []string `json:"tags"`
	// Title: The title for the video.
	Title string `json:"title"`
	// CategoryID: YouTube category ID (e.g., '22' for People & Blogs).
	CategoryID string `json:"categoryId"`
	// Description: Detailed description of the video content, optionally including keywords and context.
	Description string `json:"description"`
	// PrivacyStatus: Privacy status.
	PrivacyStatus string `json:"privacyStatus"`
	// VideoFilePath: Video file to upload to YouTube.
	VideoFilePath json.RawMessage `json:"videoFilePath"`
}
```

UploadVideoParams holds input parameters for [Client.UploadVideo] (YOUTUBE_UPLOAD_VIDEO).

**Campos:**

- `Tags` (`[]string`) — tag ``json:"tags"``: Tags: List of keyword tags (strings) for the video, used to improve discoverability.
- `Title` (`string`) — tag ``json:"title"``: Title: The title for the video.
- `CategoryID` (`string`) — tag ``json:"categoryId"``: CategoryID: YouTube category ID (e.g., '22' for People & Blogs).
- `Description` (`string`) — tag ``json:"description"``: Description: Detailed description of the video content, optionally including keywords and context.
- `PrivacyStatus` (`string`) — tag ``json:"privacyStatus"``: PrivacyStatus: Privacy status.
- `VideoFilePath` (`json.RawMessage`) — tag ``json:"videoFilePath"``: VideoFilePath: Video file to upload to YouTube.

#### `type UploadVideoStreamInput` (struct)

```go
type UploadVideoStreamInput struct {
	// FileName is the video filename sent to Composio storage (required).
	FileName string
	// MIMEType is the video MIME type, such as "video/mp4" (required).
	MIMEType string
	// Body supplies the video bytes to upload in a stream (required).
	Body io.Reader
	// ContentLength is the optional byte length of Body. When positive and the
	// actual stream size differs, UploadVideoStream fails before uploading.
	ContentLength int64
	// MD5 is the optional hex-encoded MD5 digest of Body.
	MD5 string
	// Title is the video title (required). Sent verbatim without trimming.
	Title string
	// Description is the video description. Sent verbatim without trimming.
	Description string
	// CategoryID is the YouTube video category ID, such as "22" (required).
	CategoryID string
	// Tags is the optional list of discovery tags.
	Tags []string
	// PrivacyStatus controls video visibility ("private", "unlisted", or
	// "public"). When empty, defaults to [PrivacyPrivate] ("private").
	PrivacyStatus string
	// UseMultipart selects YOUTUBE_MULTIPART_UPLOAD_VIDEO instead of
	// YOUTUBE_UPLOAD_VIDEO.
	UseMultipart bool
}
```

UploadVideoStreamInput configures [Client.UploadVideoStream].

**Campos:**

- `FileName` (`string`): FileName is the video filename sent to Composio storage (required).
- `MIMEType` (`string`): MIMEType is the video MIME type, such as "video/mp4" (required).
- `Body` (`io.Reader`): Body supplies the video bytes to upload in a stream (required).
- `ContentLength` (`int64`): ContentLength is the optional byte length of Body. When positive and the
- `MD5` (`string`): MD5 is the optional hex-encoded MD5 digest of Body.
- `Title` (`string`): Title is the video title (required). Sent verbatim without trimming.
- `Description` (`string`): Description is the video description. Sent verbatim without trimming.
- `CategoryID` (`string`): CategoryID is the YouTube video category ID, such as "22" (required).
- `Tags` (`[]string`): Tags is the optional list of discovery tags.
- `PrivacyStatus` (`string`): PrivacyStatus controls video visibility ("private", "unlisted", or
- `UseMultipart` (`bool`): UseMultipart selects YOUTUBE_MULTIPART_UPLOAD_VIDEO instead of

#### `type UploadVideoStreamResult` (struct)

```go
type UploadVideoStreamResult struct {
	// VideoID is the created YouTube video ID.
	VideoID string
	// Title is the video title reported by YouTube (falls back to input Title).
	Title string
	// PrivacyStatus is the privacy status reported by YouTube in the tool
	// response when present.
	PrivacyStatus string
	// S3Key is the Composio storage key assigned to the uploaded file.
	S3Key string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by the tool.
	Raw json.RawMessage
}
```

UploadVideoStreamResult reports the uploaded video metadata returned by
[Client.UploadVideoStream].

**Campos:**

- `VideoID` (`string`): VideoID is the created YouTube video ID.
- `Title` (`string`): Title is the video title reported by YouTube (falls back to input Title).
- `PrivacyStatus` (`string`): PrivacyStatus is the privacy status reported by YouTube in the tool
- `S3Key` (`string`): S3Key is the Composio storage key assigned to the uploaded file.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON data returned by the tool.

**Métodos:**

```go
func (r UploadVideoStreamResult) String() string
```

- **Retornos:** `string`

String returns a redacted summary of r without raw payload contents.

#### `type VideoStatsInput` (struct)

```go
type VideoStatsInput struct {
	// VideoIDs is the list of YouTube video IDs to inspect (required).
	// Slices larger than [MaxVideoStatsBatchSize] (50) are automatically split
	// across multiple YOUTUBE_BATCH_GET_VIDEO_STATS calls without losing any ID.
	VideoIDs []string
	// Parts selects the video resource parts to request. When empty, defaults
	// to ["id", "snippet", "statistics", "contentDetails"].
	Parts []string
	// OnBehalfOfContentOwner is the optional CMS content owner parameter.
	OnBehalfOfContentOwner string
}
```

VideoStatsInput configures [Client.VideoStats].

**Campos:**

- `VideoIDs` (`[]string`): VideoIDs is the list of YouTube video IDs to inspect (required).
- `Parts` (`[]string`): Parts selects the video resource parts to request. When empty, defaults
- `OnBehalfOfContentOwner` (`string`): OnBehalfOfContentOwner is the optional CMS content owner parameter.

#### `type VideoStatsItem` (struct)

```go
type VideoStatsItem struct {
	// ID is the YouTube video ID.
	ID string
	// Title is the video title when snippet was returned.
	Title string
	// ChannelID is the channel ID when snippet was returned.
	ChannelID string
	// ChannelTitle is the channel display title when snippet was returned.
	ChannelTitle string
	// PublishedAt is the publication timestamp string when snippet was returned.
	PublishedAt string
	// Duration is the ISO 8601 duration when contentDetails was returned.
	Duration string
	// ViewCount is the reported view count, or nil when omitted by YouTube.
	ViewCount *int64
	// LikeCount is the reported like count, or nil when hidden or omitted by YouTube.
	LikeCount *int64
	// CommentCount is the reported comment count, or nil when comments are disabled or omitted.
	CommentCount *int64
	// Raw preserves the original JSON object for this video item.
	Raw json.RawMessage
}
```

VideoStatsItem holds normalized metrics and basic metadata for one video
returned by [Client.VideoStats].

**Campos:**

- `ID` (`string`): ID is the YouTube video ID.
- `Title` (`string`): Title is the video title when snippet was returned.
- `ChannelID` (`string`): ChannelID is the channel ID when snippet was returned.
- `ChannelTitle` (`string`): ChannelTitle is the channel display title when snippet was returned.
- `PublishedAt` (`string`): PublishedAt is the publication timestamp string when snippet was returned.
- `Duration` (`string`): Duration is the ISO 8601 duration when contentDetails was returned.
- `ViewCount` (`*int64`): ViewCount is the reported view count, or nil when omitted by YouTube.
- `LikeCount` (`*int64`): LikeCount is the reported like count, or nil when hidden or omitted by YouTube.
- `CommentCount` (`*int64`): CommentCount is the reported comment count, or nil when comments are disabled or omitted.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON object for this video item.

#### `type VideoStatsResult` (struct)

```go
type VideoStatsResult struct {
	// Videos contains all decoded video statistics items in batch order.
	Videos []VideoStatsItem
	// Missing lists requested video IDs that were not returned by YouTube (for
	// example removed or private videos), preserving the first-seen request order.
	Missing []string
	// LogIDs records the Composio execution log ID of each batch call.
	LogIDs []string
	// Raw records the original JSON response payload of each batch call.
	Raw []json.RawMessage
}
```

VideoStatsResult holds aggregated video statistics across all batches
executed by [Client.VideoStats].

**Campos:**

- `Videos` (`[]VideoStatsItem`): Videos contains all decoded video statistics items in batch order.
- `Missing` (`[]string`): Missing lists requested video IDs that were not returned by YouTube (for
- `LogIDs` (`[]string`): LogIDs records the Composio execution log ID of each batch call.
- `Raw` (`[]json.RawMessage`): Raw records the original JSON response payload of each batch call.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/youtube/examples/moderate-comments"
```

Command moderate-comments lists recent comment threads on a video and
optionally replies to the first comment when COMPOSIO_CONFIRM_WRITE=yes and
YOUTUBE_REPLY_TEXT are set.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/youtube/examples/organize-playlist"
```

Command organize-playlist adds a video to an existing YouTube playlist using
[youtube.Client.AddVideoToPlaylist].

Requires COMPOSIO_CONFIRM_WRITE=yes because it modifies the playlist.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/youtube/examples/upload-captions"
```

Command upload-captions streams a local .srt or .vtt caption file to an owned
YouTube video using [youtube.Client.UploadCaption].

Requires COMPOSIO_CONFIRM_WRITE=yes because it writes to the channel.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/youtube/examples/video-xray"
```

Command video-xray fetches views, likes, and comments for a list of YouTube
videos in batches of up to 50 IDs using [youtube.Client.VideoStats].

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/youtube/examples/weekly-analytics"
```

Command weekly-analytics queries YouTube Analytics for the last 7 days and
prints the top 5 videos by views using [youtube.Client.QueryAnalytics].

