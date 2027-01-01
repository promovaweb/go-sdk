package youtube

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the YouTube toolkit.
const (
	// SlugAddVideoToPlaylist is the Composio tool slug for Add Video to Playlist.
	SlugAddVideoToPlaylist = "YOUTUBE_ADD_VIDEO_TO_PLAYLIST"
	// SlugBatchGetVideoStats is the Composio tool slug for Batch Get Video Stats.
	SlugBatchGetVideoStats = "YOUTUBE_BATCH_GET_VIDEO_STATS"
	// SlugBindLiveBroadcast is the Composio tool slug for Bind Live Broadcast.
	SlugBindLiveBroadcast = "YOUTUBE_BIND_LIVE_BROADCAST"
	// SlugCreateAbuseReport is the Composio tool slug for Create Abuse Report.
	SlugCreateAbuseReport = "YOUTUBE_CREATE_ABUSE_REPORT"
	// SlugCreateAnalyticsGroup is the Composio tool slug for Create Analytics Group.
	SlugCreateAnalyticsGroup = "YOUTUBE_CREATE_ANALYTICS_GROUP"
	// SlugCreateAnalyticsGroupItem is the Composio tool slug for Create Analytics Group Item.
	SlugCreateAnalyticsGroupItem = "YOUTUBE_CREATE_ANALYTICS_GROUP_ITEM"
	// SlugCreateChannelSection is the Composio tool slug for Insert Channel Section.
	SlugCreateChannelSection = "YOUTUBE_CREATE_CHANNEL_SECTION"
	// SlugCreateComment is the Composio tool slug for Post Comment on Video.
	SlugCreateComment = "YOUTUBE_POST_COMMENT"
	// SlugCreateCommentReply is the Composio tool slug for Insert Comment Reply.
	SlugCreateCommentReply = "YOUTUBE_CREATE_COMMENT_REPLY"
	// SlugCreateLiveBroadcast is the Composio tool slug for Create Live Broadcast.
	SlugCreateLiveBroadcast = "YOUTUBE_CREATE_LIVE_BROADCAST"
	// SlugCreateLiveChatBan is the Composio tool slug for Create Live Chat Ban.
	SlugCreateLiveChatBan = "YOUTUBE_CREATE_LIVE_CHAT_BAN"
	// SlugCreateLiveChatMessage is the Composio tool slug for Create Live Chat Message.
	SlugCreateLiveChatMessage = "YOUTUBE_CREATE_LIVE_CHAT_MESSAGE"
	// SlugCreateLiveChatModerator is the Composio tool slug for Create Live Chat Moderator.
	SlugCreateLiveChatModerator = "YOUTUBE_CREATE_LIVE_CHAT_MODERATOR"
	// SlugCreateLiveStream is the Composio tool slug for Create YouTube Live Stream.
	SlugCreateLiveStream = "YOUTUBE_CREATE_LIVE_STREAM"
	// SlugCreatePlaylist is the Composio tool slug for Create Playlist.
	SlugCreatePlaylist = "YOUTUBE_CREATE_PLAYLIST"
	// SlugCreatePlaylistImage is the Composio tool slug for Create Playlist Image.
	SlugCreatePlaylistImage = "YOUTUBE_CREATE_PLAYLIST_IMAGE"
	// SlugCreatePost is the Composio tool slug for Create YouTube Post.
	SlugCreatePost = "YOUTUBE_CREATE_POST"
	// SlugCreateReportingJob is the Composio tool slug for Create YouTube Reporting Job.
	SlugCreateReportingJob = "YOUTUBE_CREATE_REPORTING_JOB"
	// SlugCreateTestItem is the Composio tool slug for Create Test Item.
	SlugCreateTestItem = "YOUTUBE_CREATE_TEST_ITEM"
	// SlugCreateThirdPartyLink is the Composio tool slug for Create YouTube Third Party Link.
	SlugCreateThirdPartyLink = "YOUTUBE_CREATE_THIRD_PARTY_LINK"
	// SlugDeleteAnalyticsGroup is the Composio tool slug for Delete Analytics Group.
	SlugDeleteAnalyticsGroup = "YOUTUBE_DELETE_ANALYTICS_GROUP"
	// SlugDeleteAnalyticsGroupItem is the Composio tool slug for Delete Analytics Group Item.
	SlugDeleteAnalyticsGroupItem = "YOUTUBE_DELETE_ANALYTICS_GROUP_ITEM"
	// SlugDeleteCaptionTrack is the Composio tool slug for Delete caption track.
	SlugDeleteCaptionTrack = "YOUTUBE_DELETE_CAPTION_TRACK"
	// SlugDeleteChannelSection is the Composio tool slug for Delete Channel Section.
	SlugDeleteChannelSection = "YOUTUBE_DELETE_CHANNEL_SECTION"
	// SlugDeleteComment is the Composio tool slug for Delete Comment.
	SlugDeleteComment = "YOUTUBE_DELETE_COMMENT"
	// SlugDeleteLiveBroadcast is the Composio tool slug for Delete Live Broadcast.
	SlugDeleteLiveBroadcast = "YOUTUBE_DELETE_LIVE_BROADCAST"
	// SlugDeleteLiveChatBan is the Composio tool slug for Delete Live Chat Ban.
	SlugDeleteLiveChatBan = "YOUTUBE_DELETE_LIVE_CHAT_BAN"
	// SlugDeleteLiveChatMessage is the Composio tool slug for Delete Live Chat Message.
	SlugDeleteLiveChatMessage = "YOUTUBE_DELETE_LIVE_CHAT_MESSAGE"
	// SlugDeleteLiveChatModerator is the Composio tool slug for Delete Live Chat Moderator.
	SlugDeleteLiveChatModerator = "YOUTUBE_DELETE_LIVE_CHAT_MODERATOR"
	// SlugDeleteLiveStream is the Composio tool slug for Delete Live Stream.
	SlugDeleteLiveStream = "YOUTUBE_DELETE_LIVE_STREAM"
	// SlugDeletePlaylist is the Composio tool slug for Delete Playlist.
	SlugDeletePlaylist = "YOUTUBE_DELETE_PLAYLIST"
	// SlugDeletePlaylistImage is the Composio tool slug for Delete Playlist Image.
	SlugDeletePlaylistImage = "YOUTUBE_DELETE_PLAYLIST_IMAGE"
	// SlugDeletePlaylistItem is the Composio tool slug for Delete Playlist Item.
	SlugDeletePlaylistItem = "YOUTUBE_DELETE_PLAYLIST_ITEM"
	// SlugDeletePost is the Composio tool slug for Delete Post.
	SlugDeletePost = "YOUTUBE_DELETE_POST"
	// SlugDeleteReportingJob is the Composio tool slug for Delete YouTube Reporting Job.
	SlugDeleteReportingJob = "YOUTUBE_DELETE_REPORTING_JOB"
	// SlugDeleteThirdPartyLink is the Composio tool slug for Delete Third Party Link.
	SlugDeleteThirdPartyLink = "YOUTUBE_DELETE_THIRD_PARTY_LINK"
	// SlugDeleteVideo is the Composio tool slug for Delete Video.
	SlugDeleteVideo = "YOUTUBE_DELETE_VIDEO"
	// SlugDownloadReportingMedia is the Composio tool slug for Download YouTube Reporting Media.
	SlugDownloadReportingMedia = "YOUTUBE_DOWNLOAD_REPORTING_MEDIA"
	// SlugGetChannelActivities is the Composio tool slug for Get Channel Activities.
	SlugGetChannelActivities = "YOUTUBE_GET_CHANNEL_ACTIVITIES"
	// SlugGetChannelIDByHandle is the Composio tool slug for Get channel ID by handle.
	SlugGetChannelIDByHandle = "YOUTUBE_GET_CHANNEL_ID_BY_HANDLE"
	// SlugGetChannelStatistics is the Composio tool slug for Get Channel Statistics.
	SlugGetChannelStatistics = "YOUTUBE_GET_CHANNEL_STATISTICS"
	// SlugGetJobReport is the Composio tool slug for Get YouTube Job Report.
	SlugGetJobReport = "YOUTUBE_GET_JOB_REPORT"
	// SlugGetPlaylistsByID is the Composio tool slug for Get Playlists by ID.
	SlugGetPlaylistsByID = "YOUTUBE_GET_PLAYLISTS_BY_ID"
	// SlugGetReportingJob is the Composio tool slug for Get YouTube Reporting Job.
	SlugGetReportingJob = "YOUTUBE_GET_REPORTING_JOB"
	// SlugGetVideoDetailsBatch is the Composio tool slug for Video Details Batch.
	SlugGetVideoDetailsBatch = "YOUTUBE_GET_VIDEO_DETAILS_BATCH"
	// SlugGetVideoRating is the Composio tool slug for Get Video Rating.
	SlugGetVideoRating = "YOUTUBE_GET_VIDEO_RATING"
	// SlugGetVideoTrainability is the Composio tool slug for Get Video Trainability.
	SlugGetVideoTrainability = "YOUTUBE_GET_VIDEO_TRAINABILITY"
	// SlugInsertLiveBroadcastCuepoint is the Composio tool slug for Insert Live Broadcast Cuepoint.
	SlugInsertLiveBroadcastCuepoint = "YOUTUBE_INSERT_LIVE_BROADCAST_CUEPOINT"
	// SlugListAnalyticsGroupItems is the Composio tool slug for List Analytics Group Items.
	SlugListAnalyticsGroupItems = "YOUTUBE_LIST_ANALYTICS_GROUP_ITEMS"
	// SlugListAnalyticsGroups is the Composio tool slug for List Analytics Groups.
	SlugListAnalyticsGroups = "YOUTUBE_LIST_ANALYTICS_GROUPS"
	// SlugListCaptionTracks is the Composio tool slug for List captions.
	SlugListCaptionTracks = "YOUTUBE_LIST_CAPTION_TRACK"
	// SlugListChannelMembers is the Composio tool slug for List Channel Members.
	SlugListChannelMembers = "YOUTUBE_LIST_CHANNEL_MEMBERS"
	// SlugListChannelSections is the Composio tool slug for List Channel Sections.
	SlugListChannelSections = "YOUTUBE_LIST_CHANNEL_SECTIONS"
	// SlugListChannelVideos is the Composio tool slug for List channel videos.
	SlugListChannelVideos = "YOUTUBE_LIST_CHANNEL_VIDEOS"
	// SlugListChannels is the Composio tool slug for List Channels.
	SlugListChannels = "YOUTUBE_LIST_CHANNELS"
	// SlugListCommentReplies is the Composio tool slug for List Comments.
	SlugListCommentReplies = "YOUTUBE_LIST_COMMENTS"
	// SlugListCommentThreads is the Composio tool slug for List Comment Threads.
	SlugListCommentThreads = "YOUTUBE_LIST_COMMENT_THREADS2"
	// SlugListCommentThreadsLegacy is the Composio tool slug for List Comment Threads (Deprecated).
	SlugListCommentThreadsLegacy = "YOUTUBE_LIST_COMMENT_THREADS"
	// SlugListI18nLanguages is the Composio tool slug for List I18n Languages.
	SlugListI18nLanguages = "YOUTUBE_LIST_I18N_LANGUAGES"
	// SlugListI18nRegions is the Composio tool slug for List I18n Regions.
	SlugListI18nRegions = "YOUTUBE_LIST_I18N_REGIONS"
	// SlugListJobReports is the Composio tool slug for List YouTube Job Reports.
	SlugListJobReports = "YOUTUBE_LIST_JOB_REPORTS"
	// SlugListLiveBroadcasts is the Composio tool slug for List Live Broadcasts.
	SlugListLiveBroadcasts = "YOUTUBE_LIST_LIVE_BROADCASTS"
	// SlugListLiveChatMessages is the Composio tool slug for List Live Chat Messages.
	SlugListLiveChatMessages = "YOUTUBE_LIST_LIVE_CHAT_MESSAGES"
	// SlugListLiveChatModerators is the Composio tool slug for List Live Chat Moderators.
	SlugListLiveChatModerators = "YOUTUBE_LIST_LIVE_CHAT_MODERATORS"
	// SlugListLiveStreams is the Composio tool slug for List Live Streams.
	SlugListLiveStreams = "YOUTUBE_LIST_LIVE_STREAMS"
	// SlugListMembershipLevels is the Composio tool slug for List Membership Levels.
	SlugListMembershipLevels = "YOUTUBE_LIST_MEMBERSHIP_LEVELS"
	// SlugListMostPopularVideos is the Composio tool slug for List Most Popular Videos.
	SlugListMostPopularVideos = "YOUTUBE_LIST_MOST_POPULAR_VIDEOS"
	// SlugListPlaylistImages is the Composio tool slug for List Playlist Images.
	SlugListPlaylistImages = "YOUTUBE_LIST_PLAYLIST_IMAGES"
	// SlugListPlaylistItems is the Composio tool slug for List Playlist Items.
	SlugListPlaylistItems = "YOUTUBE_LIST_PLAYLIST_ITEMS"
	// SlugListPosts is the Composio tool slug for List Posts.
	SlugListPosts = "YOUTUBE_LIST_POSTS"
	// SlugListRatedVideos is the Composio tool slug for List Rated Videos.
	SlugListRatedVideos = "YOUTUBE_LIST_RATED_VIDEOS"
	// SlugListReportTypes is the Composio tool slug for List YouTube Report Types.
	SlugListReportTypes = "YOUTUBE_LIST_REPORT_TYPES"
	// SlugListReportingJobs is the Composio tool slug for List YouTube Reporting Jobs.
	SlugListReportingJobs = "YOUTUBE_LIST_REPORTING_JOBS"
	// SlugListSuperChatEvents is the Composio tool slug for List Super Chat Events.
	SlugListSuperChatEvents = "YOUTUBE_LIST_SUPER_CHAT_EVENTS"
	// SlugListThirdPartyLinks is the Composio tool slug for List Third Party Links.
	SlugListThirdPartyLinks = "YOUTUBE_LIST_THIRD_PARTY_LINKS"
	// SlugListUserPlaylists is the Composio tool slug for List user playlists.
	SlugListUserPlaylists = "YOUTUBE_LIST_USER_PLAYLISTS"
	// SlugListUserSubscriptions is the Composio tool slug for List user subscriptions.
	SlugListUserSubscriptions = "YOUTUBE_LIST_USER_SUBSCRIPTIONS"
	// SlugListVideoAbuseReportReasons is the Composio tool slug for List Video Abuse Report Reasons.
	SlugListVideoAbuseReportReasons = "YOUTUBE_LIST_VIDEO_ABUSE_REPORT_REASONS"
	// SlugListVideoCategories is the Composio tool slug for List Video Categories.
	SlugListVideoCategories = "YOUTUBE_LIST_VIDEO_CATEGORIES"
	// SlugLoadCaptions is the Composio tool slug for Download YouTube caption track.
	SlugLoadCaptions = "YOUTUBE_LOAD_CAPTIONS"
	// SlugMarkCommentAsSpam is the Composio tool slug for Mark Comment as Spam.
	SlugMarkCommentAsSpam = "YOUTUBE_MARK_COMMENT_AS_SPAM"
	// SlugMultipartUploadVideo is the Composio tool slug for Multipart upload video.
	SlugMultipartUploadVideo = "YOUTUBE_MULTIPART_UPLOAD_VIDEO"
	// SlugQueryAnalytics is the Composio tool slug for Query YouTube Analytics.
	SlugQueryAnalytics = "YOUTUBE_QUERY_ANALYTICS"
	// SlugRateVideo is the Composio tool slug for Rate Video.
	SlugRateVideo = "YOUTUBE_RATE_VIDEO"
	// SlugReportVideoAbuse is the Composio tool slug for Report Video for Abuse.
	SlugReportVideoAbuse = "YOUTUBE_REPORT_VIDEO_ABUSE"
	// SlugSearch is the Composio tool slug for Search YouTube.
	SlugSearch = "YOUTUBE_SEARCH_YOU_TUBE"
	// SlugSetChannelWatermark is the Composio tool slug for Set Channel Watermark.
	SlugSetChannelWatermark = "YOUTUBE_SET_CHANNEL_WATERMARK"
	// SlugSetCommentModerationStatus is the Composio tool slug for Set Comment Moderation Status.
	SlugSetCommentModerationStatus = "YOUTUBE_SET_COMMENT_MODERATION_STATUS"
	// SlugStreamLiveChatMessages is the Composio tool slug for Stream Live Chat Messages.
	SlugStreamLiveChatMessages = "YOUTUBE_STREAM_LIVE_CHAT_MESSAGES"
	// SlugSubscribeChannel is the Composio tool slug for Subscribe to channel.
	SlugSubscribeChannel = "YOUTUBE_SUBSCRIBE_CHANNEL"
	// SlugTransitionLiveBroadcast is the Composio tool slug for Transition Live Broadcast.
	SlugTransitionLiveBroadcast = "YOUTUBE_TRANSITION_LIVE_BROADCAST"
	// SlugTransitionLiveChatMessage is the Composio tool slug for Transition Live Chat Message.
	SlugTransitionLiveChatMessage = "YOUTUBE_TRANSITION_LIVE_CHAT_MESSAGE"
	// SlugUnsetChannelWatermark is the Composio tool slug for Unset Channel Watermark.
	SlugUnsetChannelWatermark = "YOUTUBE_UNSET_CHANNEL_WATERMARK"
	// SlugUnsubscribeChannel is the Composio tool slug for Unsubscribe from channel.
	SlugUnsubscribeChannel = "YOUTUBE_UNSUBSCRIBE_CHANNEL"
	// SlugUpdateAnalyticsGroup is the Composio tool slug for Update Analytics Group.
	SlugUpdateAnalyticsGroup = "YOUTUBE_UPDATE_ANALYTICS_GROUP"
	// SlugUpdateCaption is the Composio tool slug for Update caption track.
	SlugUpdateCaption = "YOUTUBE_UPDATE_CAPTION"
	// SlugUpdateChannel is the Composio tool slug for Update channel.
	SlugUpdateChannel = "YOUTUBE_UPDATE_CHANNEL"
	// SlugUpdateChannelSection is the Composio tool slug for Update Channel Section.
	SlugUpdateChannelSection = "YOUTUBE_UPDATE_CHANNEL_SECTION"
	// SlugUpdateComment is the Composio tool slug for Update Comment.
	SlugUpdateComment = "YOUTUBE_UPDATE_COMMENT"
	// SlugUpdateLiveBroadcast is the Composio tool slug for Update Live Broadcast.
	SlugUpdateLiveBroadcast = "YOUTUBE_UPDATE_LIVE_BROADCAST"
	// SlugUpdateLiveStream is the Composio tool slug for Update Live Stream.
	SlugUpdateLiveStream = "YOUTUBE_UPDATE_LIVE_STREAM"
	// SlugUpdatePlaylist is the Composio tool slug for Update Playlist.
	SlugUpdatePlaylist = "YOUTUBE_UPDATE_PLAYLIST"
	// SlugUpdatePlaylistImage is the Composio tool slug for Update Playlist Image.
	SlugUpdatePlaylistImage = "YOUTUBE_UPDATE_PLAYLIST_IMAGE"
	// SlugUpdatePlaylistItem is the Composio tool slug for Update Playlist Item.
	SlugUpdatePlaylistItem = "YOUTUBE_UPDATE_PLAYLIST_ITEM"
	// SlugUpdatePost is the Composio tool slug for Update Post.
	SlugUpdatePost = "YOUTUBE_UPDATE_POST"
	// SlugUpdateThirdPartyLink is the Composio tool slug for Update Third Party Link.
	SlugUpdateThirdPartyLink = "YOUTUBE_UPDATE_THIRD_PARTY_LINK"
	// SlugUpdateThumbnail is the Composio tool slug for Update thumbnail.
	SlugUpdateThumbnail = "YOUTUBE_UPDATE_THUMBNAIL"
	// SlugUpdateVideo is the Composio tool slug for Update video.
	SlugUpdateVideo = "YOUTUBE_UPDATE_VIDEO"
	// SlugUploadCaptionMedia is the Composio tool slug for Upload caption media.
	SlugUploadCaptionMedia = "YOUTUBE_UPLOAD_CAPTION_MEDIA"
	// SlugUploadCaptionTrack is the Composio tool slug for Upload caption track.
	SlugUploadCaptionTrack = "YOUTUBE_UPLOAD_CAPTION_TRACK"
	// SlugUploadChannelBanner is the Composio tool slug for Upload channel banner.
	SlugUploadChannelBanner = "YOUTUBE_UPLOAD_CHANNEL_BANNER"
	// SlugUploadPostImage is the Composio tool slug for Upload YouTube Post Image.
	SlugUploadPostImage = "YOUTUBE_UPLOAD_POST_IMAGE"
	// SlugUploadVideo is the Composio tool slug for Upload video.
	SlugUploadVideo = "YOUTUBE_UPLOAD_VIDEO"
)

// AddVideoToPlaylistParams holds input parameters for [Client.AddVideoToPlaylist] (YOUTUBE_ADD_VIDEO_TO_PLAYLIST).
type AddVideoToPlaylistParams struct {
	// VideoID: The YouTube video ID to add to the playlist (typically an 11-character string).
	VideoID string `json:"videoId"`
	// Position: The position (zero-based index) where the video should be inserted in the playlist.
	Position *int64 `json:"position,omitzero"`
	// PlaylistID: The ID of the playlist to add the video to.
	PlaylistID string `json:"playlistId"`
}

// AddVideoToPlaylist executes YOUTUBE_ADD_VIDEO_TO_PLAYLIST (Add Video to Playlist).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddVideoToPlaylist(ctx context.Context, in AddVideoToPlaylistParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("youtube: videoId is required")
	}
	if strings.TrimSpace(in.PlaylistID) == "" {
		return ToolResult{}, nil, errors.New("youtube: playlistId is required")
	}
	return c.execute(ctx, SlugAddVideoToPlaylist, in)
}

// BatchGetVideoStatsParams holds input parameters for [Client.BatchGetVideoStats] (YOUTUBE_BATCH_GET_VIDEO_STATS).
type BatchGetVideoStatsParams struct {
	// ID: Required list of up to 50 YouTube video IDs to retrieve statistics for.
	ID []string `json:"id"`
	// Part: Required comma-separated videoStat resource parts to return.
	Part string `json:"part"`
	// OnBehalfOfContentOwner: For YouTube content partners: the content owner on whose behalf the authenticated, linked CMS user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// BatchGetVideoStats executes YOUTUBE_BATCH_GET_VIDEO_STATS (Batch Get Video Stats).
func (c *Client) BatchGetVideoStats(ctx context.Context, in BatchGetVideoStatsParams) (ToolResult, *composio.Response, error) {
	if len(in.ID) == 0 {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugBatchGetVideoStats, in)
}

// BindLiveBroadcastParams holds input parameters for [Client.BindLiveBroadcast] (YOUTUBE_BIND_LIVE_BROADCAST).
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

// BindLiveBroadcast executes YOUTUBE_BIND_LIVE_BROADCAST (Bind Live Broadcast).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) BindLiveBroadcast(ctx context.Context, in BindLiveBroadcastParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugBindLiveBroadcast, in)
}

// CreateAbuseReportParams holds input parameters for [Client.CreateAbuseReport] (YOUTUBE_CREATE_ABUSE_REPORT).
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

// CreateAbuseReport executes YOUTUBE_CREATE_ABUSE_REPORT (Create Abuse Report).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateAbuseReport(ctx context.Context, in CreateAbuseReportParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugCreateAbuseReport, in)
}

// CreateAnalyticsGroupParams holds input parameters for [Client.CreateAnalyticsGroup] (YOUTUBE_CREATE_ANALYTICS_GROUP).
type CreateAnalyticsGroupParams struct {
	// Snippet: Required group name.
	Snippet json.RawMessage `json:"snippet"`
	// ContentDetails: Required resource type.
	ContentDetails json.RawMessage `json:"contentDetails"`
	// OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the linked authenticated CMS user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// CreateAnalyticsGroup executes YOUTUBE_CREATE_ANALYTICS_GROUP (Create Analytics Group).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAnalyticsGroup(ctx context.Context, in CreateAnalyticsGroupParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Snippet); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: snippet is required")
	}
	if raw := bytes.TrimSpace(in.ContentDetails); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: contentDetails is required")
	}
	return c.execute(ctx, SlugCreateAnalyticsGroup, in)
}

// CreateAnalyticsGroupItemParams holds input parameters for [Client.CreateAnalyticsGroupItem] (YOUTUBE_CREATE_ANALYTICS_GROUP_ITEM).
type CreateAnalyticsGroupItemParams struct {
	// GroupID: ID of the Analytics group to add the resource to.
	GroupID string `json:"groupId"`
	// Resource: Resource to add; resource.id is required.
	Resource json.RawMessage `json:"resource"`
	// OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the linked authenticated CMS user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// CreateAnalyticsGroupItem executes YOUTUBE_CREATE_ANALYTICS_GROUP_ITEM (Create Analytics Group Item).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAnalyticsGroupItem(ctx context.Context, in CreateAnalyticsGroupItemParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GroupID) == "" {
		return ToolResult{}, nil, errors.New("youtube: groupId is required")
	}
	if raw := bytes.TrimSpace(in.Resource); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: resource is required")
	}
	return c.execute(ctx, SlugCreateAnalyticsGroupItem, in)
}

// CreateChannelSectionParams holds input parameters for [Client.CreateChannelSection] (YOUTUBE_CREATE_CHANNEL_SECTION).
type CreateChannelSectionParams struct {
	// Snippet: The snippet object contains details about the channel section including its type, title, and position.
	Snippet json.RawMessage `json:"snippet"`
	// ContentDetails: Content details for the channel section.
	ContentDetails json.RawMessage `json:"contentDetails,omitzero"`
}

// CreateChannelSection executes YOUTUBE_CREATE_CHANNEL_SECTION (Insert Channel Section).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateChannelSection(ctx context.Context, in CreateChannelSectionParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Snippet); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: snippet is required")
	}
	return c.execute(ctx, SlugCreateChannelSection, in)
}

// CreateCommentParams holds input parameters for [Client.CreateComment] (YOUTUBE_POST_COMMENT).
type CreateCommentParams struct {
	// VideoID: The ID of the video to comment on.
	VideoID string `json:"videoId"`
	// ChannelID: The ID of the channel that uploaded the video.
	ChannelID string `json:"channelId"`
	// TextOriginal: The text content of the comment.
	TextOriginal string `json:"textOriginal"`
}

// CreateComment executes YOUTUBE_POST_COMMENT (Post Comment on Video).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("youtube: videoId is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("youtube: channelId is required")
	}
	if strings.TrimSpace(in.TextOriginal) == "" {
		return ToolResult{}, nil, errors.New("youtube: textOriginal is required")
	}
	return c.execute(ctx, SlugCreateComment, in)
}

// CreateCommentReplyParams holds input parameters for [Client.CreateCommentReply] (YOUTUBE_CREATE_COMMENT_REPLY).
type CreateCommentReplyParams struct {
	// ParentID: The ID of the parent comment being replied to.
	ParentID string `json:"parentId"`
	// TextOriginal: The text content of the reply comment.
	TextOriginal string `json:"textOriginal"`
}

// CreateCommentReply executes YOUTUBE_CREATE_COMMENT_REPLY (Insert Comment Reply).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateCommentReply(ctx context.Context, in CreateCommentReplyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ParentID) == "" {
		return ToolResult{}, nil, errors.New("youtube: parentId is required")
	}
	if strings.TrimSpace(in.TextOriginal) == "" {
		return ToolResult{}, nil, errors.New("youtube: textOriginal is required")
	}
	return c.execute(ctx, SlugCreateCommentReply, in)
}

// CreateLiveBroadcastParams holds input parameters for [Client.CreateLiveBroadcast] (YOUTUBE_CREATE_LIVE_BROADCAST).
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

// CreateLiveBroadcast executes YOUTUBE_CREATE_LIVE_BROADCAST (Create Live Broadcast).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateLiveBroadcast(ctx context.Context, in CreateLiveBroadcastParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("youtube: title is required")
	}
	if strings.TrimSpace(in.PrivacyStatus) == "" {
		return ToolResult{}, nil, errors.New("youtube: privacyStatus is required")
	}
	if strings.TrimSpace(in.ScheduledStartTime) == "" {
		return ToolResult{}, nil, errors.New("youtube: scheduledStartTime is required")
	}
	return c.execute(ctx, SlugCreateLiveBroadcast, in)
}

// CreateLiveChatBanParams holds input parameters for [Client.CreateLiveChatBan] (YOUTUBE_CREATE_LIVE_CHAT_BAN).
type CreateLiveChatBanParams struct {
	// Part: Resource part to write and return.
	Part string `json:"part"`
	// Snippet: Chat, user, and ban settings.
	Snippet json.RawMessage `json:"snippet"`
}

// CreateLiveChatBan executes YOUTUBE_CREATE_LIVE_CHAT_BAN (Create Live Chat Ban).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateLiveChatBan(ctx context.Context, in CreateLiveChatBanParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	if raw := bytes.TrimSpace(in.Snippet); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: snippet is required")
	}
	return c.execute(ctx, SlugCreateLiveChatBan, in)
}

// CreateLiveChatMessageParams holds input parameters for [Client.CreateLiveChatMessage] (YOUTUBE_CREATE_LIVE_CHAT_MESSAGE).
type CreateLiveChatMessageParams struct {
	// Part: Resource parts to write and return.
	Part []string `json:"part"`
	// Snippet: Target chat and either a text message or a poll.
	Snippet json.RawMessage `json:"snippet"`
}

// CreateLiveChatMessage executes YOUTUBE_CREATE_LIVE_CHAT_MESSAGE (Create Live Chat Message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateLiveChatMessage(ctx context.Context, in CreateLiveChatMessageParams) (ToolResult, *composio.Response, error) {
	if in.Part == nil {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	if raw := bytes.TrimSpace(in.Snippet); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: snippet is required")
	}
	return c.execute(ctx, SlugCreateLiveChatMessage, in)
}

// CreateLiveChatModeratorParams holds input parameters for [Client.CreateLiveChatModerator] (YOUTUBE_CREATE_LIVE_CHAT_MODERATOR).
type CreateLiveChatModeratorParams struct {
	// Part: Resource part to write and return.
	Part string `json:"part"`
	// ChannelID: YouTube channel ID of the user to add as a standard moderator (snippet.moderatorDetails.channelId).
	ChannelID string `json:"channelId"`
	// LiveChatID: ID of a live chat on the channel, from the broadcast's snippet.liveChatId.
	LiveChatID string `json:"liveChatId"`
}

// CreateLiveChatModerator executes YOUTUBE_CREATE_LIVE_CHAT_MODERATOR (Create Live Chat Moderator).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateLiveChatModerator(ctx context.Context, in CreateLiveChatModeratorParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("youtube: channelId is required")
	}
	if strings.TrimSpace(in.LiveChatID) == "" {
		return ToolResult{}, nil, errors.New("youtube: liveChatId is required")
	}
	return c.execute(ctx, SlugCreateLiveChatModerator, in)
}

// CreateLiveStreamParams holds input parameters for [Client.CreateLiveStream] (YOUTUBE_CREATE_LIVE_STREAM).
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

// CreateLiveStream executes YOUTUBE_CREATE_LIVE_STREAM (Create YouTube Live Stream).
//
// Security: Responses may include live stream ingestion keys (streamName,
// RTMP/RTMPS URLs). Treat them as secrets and never log raw payloads.
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateLiveStream(ctx context.Context, in CreateLiveStreamParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("youtube: title is required")
	}
	if strings.TrimSpace(in.FrameRate) == "" {
		return ToolResult{}, nil, errors.New("youtube: frame_rate is required")
	}
	if strings.TrimSpace(in.Resolution) == "" {
		return ToolResult{}, nil, errors.New("youtube: resolution is required")
	}
	if strings.TrimSpace(in.IngestionType) == "" {
		return ToolResult{}, nil, errors.New("youtube: ingestion_type is required")
	}
	return c.execute(ctx, SlugCreateLiveStream, in)
}

// CreatePlaylistParams holds input parameters for [Client.CreatePlaylist] (YOUTUBE_CREATE_PLAYLIST).
type CreatePlaylistParams struct {
	// Title: The title of the new playlist.
	Title string `json:"title"`
	// Description: The playlist's description.
	Description string `json:"description,omitzero"`
	// PrivacyStatus: The playlist's privacy status.
	PrivacyStatus string `json:"privacyStatus,omitzero"`
}

// CreatePlaylist executes YOUTUBE_CREATE_PLAYLIST (Create Playlist).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreatePlaylist(ctx context.Context, in CreatePlaylistParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("youtube: title is required")
	}
	return c.execute(ctx, SlugCreatePlaylist, in)
}

// CreatePlaylistImageParams holds input parameters for [Client.CreatePlaylistImage] (YOUTUBE_CREATE_PLAYLIST_IMAGE).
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

// CreatePlaylistImage executes YOUTUBE_CREATE_PLAYLIST_IMAGE (Create Playlist Image).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreatePlaylistImage(ctx context.Context, in CreatePlaylistImageParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.File); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: file is required")
	}
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	if raw := bytes.TrimSpace(in.Snippet); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: snippet is required")
	}
	return c.execute(ctx, SlugCreatePlaylistImage, in)
}

// CreatePostParams holds input parameters for [Client.CreatePost] (YOUTUBE_CREATE_POST).
type CreatePostParams struct {
	// Body: Post to publish PUBLICLY and IMMEDIATELY.
	Body json.RawMessage `json:"body"`
	// Part: Required comma-separated parts: snippet, attachments, id, status.
	Part string `json:"part"`
}

// CreatePost executes YOUTUBE_CREATE_POST (Create YouTube Post).
//
// PILOT-ONLY: YouTube posts actions require an approved Google Cloud project.
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreatePost(ctx context.Context, in CreatePostParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Body); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: body is required")
	}
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugCreatePost, in)
}

// CreateReportingJobParams holds input parameters for [Client.CreateReportingJob] (YOUTUBE_CREATE_REPORTING_JOB).
type CreateReportingJobParams struct {
	// Name: Human-readable job name (at most 100 characters).
	Name string `json:"name"`
	// ReportTypeID: Report type ID returned by List Report Types.
	ReportTypeID string `json:"reportTypeId"`
	// OnBehalfOfContentOwner: Content owner external ID to act for.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// CreateReportingJob executes YOUTUBE_CREATE_REPORTING_JOB (Create YouTube Reporting Job).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateReportingJob(ctx context.Context, in CreateReportingJobParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("youtube: name is required")
	}
	if strings.TrimSpace(in.ReportTypeID) == "" {
		return ToolResult{}, nil, errors.New("youtube: reportTypeId is required")
	}
	return c.execute(ctx, SlugCreateReportingJob, in)
}

// CreateTestItemParams holds input parameters for [Client.CreateTestItem] (YOUTUBE_CREATE_TEST_ITEM).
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

// CreateTestItem executes YOUTUBE_CREATE_TEST_ITEM (Create Test Item).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateTestItem(ctx context.Context, in CreateTestItemParams) (ToolResult, *composio.Response, error) {
	if in.Part == nil {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugCreateTestItem, in)
}

// CreateThirdPartyLinkParams holds input parameters for [Client.CreateThirdPartyLink] (YOUTUBE_CREATE_THIRD_PARTY_LINK).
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

// CreateThirdPartyLink executes YOUTUBE_CREATE_THIRD_PARTY_LINK (Create YouTube Third Party Link).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateThirdPartyLink(ctx context.Context, in CreateThirdPartyLinkParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugCreateThirdPartyLink, in)
}

// DeleteAnalyticsGroupParams holds input parameters for [Client.DeleteAnalyticsGroup] (YOUTUBE_DELETE_ANALYTICS_GROUP).
type DeleteAnalyticsGroupParams struct {
	// ID: YouTube Analytics group ID of the group to delete.
	ID string `json:"id"`
	// OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the authenticated user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// DeleteAnalyticsGroup executes YOUTUBE_DELETE_ANALYTICS_GROUP (Delete Analytics Group).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteAnalyticsGroup(ctx context.Context, in DeleteAnalyticsGroupParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeleteAnalyticsGroup, in)
}

// DeleteAnalyticsGroupItemParams holds input parameters for [Client.DeleteAnalyticsGroupItem] (YOUTUBE_DELETE_ANALYTICS_GROUP_ITEM).
type DeleteAnalyticsGroupItemParams struct {
	// ID: YouTube Analytics group item ID to remove, not the group ID or the underlying video/channel ID.
	ID string `json:"id"`
	// OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the authenticated user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// DeleteAnalyticsGroupItem executes YOUTUBE_DELETE_ANALYTICS_GROUP_ITEM (Delete Analytics Group Item).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteAnalyticsGroupItem(ctx context.Context, in DeleteAnalyticsGroupItemParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeleteAnalyticsGroupItem, in)
}

// DeleteCaptionTrackParams holds input parameters for [Client.DeleteCaptionTrack] (YOUTUBE_DELETE_CAPTION_TRACK).
type DeleteCaptionTrackParams struct {
	// ID: The unique YouTube caption track ID to delete.
	ID string `json:"id"`
	// ConfirmDelete: Explicit confirmation required to permanently delete the caption track.
	ConfirmDelete bool `json:"confirmDelete"`
	// OnBehalfOfContentOwner: YouTube content owner for whom the request is made.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// DeleteCaptionTrack executes YOUTUBE_DELETE_CAPTION_TRACK (Delete caption track).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteCaptionTrack(ctx context.Context, in DeleteCaptionTrackParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeleteCaptionTrack, in)
}

// DeleteChannelSectionParams holds input parameters for [Client.DeleteChannelSection] (YOUTUBE_DELETE_CHANNEL_SECTION).
type DeleteChannelSectionParams struct {
	// ID: The YouTube channelSection ID for the resource that is being deleted.
	ID string `json:"id"`
	// OnBehalfOfContentOwner: This parameter is intended exclusively for YouTube content partners.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// DeleteChannelSection executes YOUTUBE_DELETE_CHANNEL_SECTION (Delete Channel Section).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteChannelSection(ctx context.Context, in DeleteChannelSectionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeleteChannelSection, in)
}

// DeleteCommentParams holds input parameters for [Client.DeleteComment] (YOUTUBE_DELETE_COMMENT).
type DeleteCommentParams struct {
	// ID: The comment ID to delete.
	ID string `json:"id"`
}

// DeleteComment executes YOUTUBE_DELETE_COMMENT (Delete Comment).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeleteComment, in)
}

// DeleteLiveBroadcastParams holds input parameters for [Client.DeleteLiveBroadcast] (YOUTUBE_DELETE_LIVE_BROADCAST).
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

// DeleteLiveBroadcast executes YOUTUBE_DELETE_LIVE_BROADCAST (Delete Live Broadcast).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteLiveBroadcast(ctx context.Context, in DeleteLiveBroadcastParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeleteLiveBroadcast, in)
}

// DeleteLiveChatBanParams holds input parameters for [Client.DeleteLiveChatBan] (YOUTUBE_DELETE_LIVE_CHAT_BAN).
type DeleteLiveChatBanParams struct {
	// ID: ID returned by liveChatBans.insert for the permanent ban to remove.
	ID string `json:"id"`
}

// DeleteLiveChatBan executes YOUTUBE_DELETE_LIVE_CHAT_BAN (Delete Live Chat Ban).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteLiveChatBan(ctx context.Context, in DeleteLiveChatBanParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeleteLiveChatBan, in)
}

// DeleteLiveChatMessageParams holds input parameters for [Client.DeleteLiveChatMessage] (YOUTUBE_DELETE_LIVE_CHAT_MESSAGE).
type DeleteLiveChatMessageParams struct {
	// ID: ID of the YouTube live chat message to delete, not the live chat ID.
	ID string `json:"id"`
}

// DeleteLiveChatMessage executes YOUTUBE_DELETE_LIVE_CHAT_MESSAGE (Delete Live Chat Message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteLiveChatMessage(ctx context.Context, in DeleteLiveChatMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeleteLiveChatMessage, in)
}

// DeleteLiveChatModeratorParams holds input parameters for [Client.DeleteLiveChatModerator] (YOUTUBE_DELETE_LIVE_CHAT_MODERATOR).
type DeleteLiveChatModeratorParams struct {
	// ID: ID of the live chat moderator resource to remove, identifying both the moderator and the chat, not a channel ID.
	ID string `json:"id"`
}

// DeleteLiveChatModerator executes YOUTUBE_DELETE_LIVE_CHAT_MODERATOR (Delete Live Chat Moderator).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteLiveChatModerator(ctx context.Context, in DeleteLiveChatModeratorParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeleteLiveChatModerator, in)
}

// DeleteLiveStreamParams holds input parameters for [Client.DeleteLiveStream] (YOUTUBE_DELETE_LIVE_STREAM).
type DeleteLiveStreamParams struct {
	// ID: The YouTube live stream ID to permanently delete.
	ID string `json:"id"`
	// OnBehalfOfContentOwner: For YouTube content partners, the content owner linked to the authenticated CMS account.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
	// OnBehalfOfContentOwnerChannel: For YouTube content partners, the channel linked to the specified content owner.
	OnBehalfOfContentOwnerChannel string `json:"onBehalfOfContentOwnerChannel,omitzero"`
}

// DeleteLiveStream executes YOUTUBE_DELETE_LIVE_STREAM (Delete Live Stream).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteLiveStream(ctx context.Context, in DeleteLiveStreamParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeleteLiveStream, in)
}

// DeletePlaylistParams holds input parameters for [Client.DeletePlaylist] (YOUTUBE_DELETE_PLAYLIST).
type DeletePlaylistParams struct {
	// ID: Specifies the YouTube playlist ID for the playlist being deleted.
	ID string `json:"id"`
	// ConfirmDelete: Explicit boolean confirmation required to execute the deletion.
	ConfirmDelete bool `json:"confirmDelete"`
	// OnBehalfOfContentOwner: Indicates that the request's authorization credentials identify a YouTube CMS user acting on behalf of the content owner specified in...
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// DeletePlaylist executes YOUTUBE_DELETE_PLAYLIST (Delete Playlist).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeletePlaylist(ctx context.Context, in DeletePlaylistParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeletePlaylist, in)
}

// DeletePlaylistImageParams holds input parameters for [Client.DeletePlaylistImage] (YOUTUBE_DELETE_PLAYLIST_IMAGE).
type DeletePlaylistImageParams struct {
	// ID: The YouTube playlist image ID to delete, as returned by playlistImages.list; not the playlist ID.
	ID string `json:"id"`
	// OnBehalfOfContentOwner: For YouTube content partners only: the content owner on whose behalf to delete the image.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// DeletePlaylistImage executes YOUTUBE_DELETE_PLAYLIST_IMAGE (Delete Playlist Image).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeletePlaylistImage(ctx context.Context, in DeletePlaylistImageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeletePlaylistImage, in)
}

// DeletePlaylistItemParams holds input parameters for [Client.DeletePlaylistItem] (YOUTUBE_DELETE_PLAYLIST_ITEM).
type DeletePlaylistItemParams struct {
	// ID: The YouTube playlist item ID for the playlist item that is being deleted.
	ID string `json:"id"`
}

// DeletePlaylistItem executes YOUTUBE_DELETE_PLAYLIST_ITEM (Delete Playlist Item).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeletePlaylistItem(ctx context.Context, in DeletePlaylistItemParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeletePlaylistItem, in)
}

// DeletePostParams holds input parameters for [Client.DeletePost] (YOUTUBE_DELETE_POST).
type DeletePostParams struct {
	// ID: Required ID of the YouTube post to delete.
	ID string `json:"id"`
}

// DeletePost executes YOUTUBE_DELETE_POST (Delete Post).
//
// PILOT-ONLY: YouTube posts actions require an approved Google Cloud project.
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeletePost(ctx context.Context, in DeletePostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugDeletePost, in)
}

// DeleteReportingJobParams holds input parameters for [Client.DeleteReportingJob] (YOUTUBE_DELETE_REPORTING_JOB).
type DeleteReportingJobParams struct {
	// JobID: ID of the reporting job to delete, from List Reporting Jobs.
	JobID string `json:"jobId"`
	// OnBehalfOfContentOwner: Content owner external ID to act for.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// DeleteReportingJob executes YOUTUBE_DELETE_REPORTING_JOB (Delete YouTube Reporting Job).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteReportingJob(ctx context.Context, in DeleteReportingJobParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.JobID) == "" {
		return ToolResult{}, nil, errors.New("youtube: jobId is required")
	}
	return c.execute(ctx, SlugDeleteReportingJob, in)
}

// DeleteThirdPartyLinkParams holds input parameters for [Client.DeleteThirdPartyLink] (YOUTUBE_DELETE_THIRD_PARTY_LINK).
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

// DeleteThirdPartyLink executes YOUTUBE_DELETE_THIRD_PARTY_LINK (Delete Third Party Link).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteThirdPartyLink(ctx context.Context, in DeleteThirdPartyLinkParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Type) == "" {
		return ToolResult{}, nil, errors.New("youtube: type is required")
	}
	if strings.TrimSpace(in.LinkingToken) == "" {
		return ToolResult{}, nil, errors.New("youtube: linkingToken is required")
	}
	return c.execute(ctx, SlugDeleteThirdPartyLink, in)
}

// DeleteVideoParams holds input parameters for [Client.DeleteVideo] (YOUTUBE_DELETE_VIDEO).
type DeleteVideoParams struct {
	// VideoID: The YouTube video ID (typically an 11-character string) to be deleted.
	VideoID string `json:"videoId"`
	// ConfirmDelete: Explicit boolean confirmation required to execute the deletion.
	ConfirmDelete bool `json:"confirmDelete"`
	// OnBehalfOfContentOwner: Optional parameter used by YouTube content partners to indicate the request is being made on behalf of a content owner whose content is...
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// DeleteVideo executes YOUTUBE_DELETE_VIDEO (Delete Video).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteVideo(ctx context.Context, in DeleteVideoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("youtube: videoId is required")
	}
	return c.execute(ctx, SlugDeleteVideo, in)
}

// DownloadReportingMediaParams holds input parameters for [Client.DownloadReportingMedia] (YOUTUBE_DOWNLOAD_REPORTING_MEDIA).
type DownloadReportingMediaParams struct {
	// Filename: Filename for the downloaded report; defaults to youtube-report.csv.
	Filename string `json:"filename,omitzero"`
	// ResourceName: Media resource name: the path suffix after /v1/media/ in a report's downloadUrl.
	ResourceName string `json:"resourceName"`
}

// DownloadReportingMedia executes YOUTUBE_DOWNLOAD_REPORTING_MEDIA (Download YouTube Reporting Media).
func (c *Client) DownloadReportingMedia(ctx context.Context, in DownloadReportingMediaParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ResourceName) == "" {
		return ToolResult{}, nil, errors.New("youtube: resourceName is required")
	}
	return c.execute(ctx, SlugDownloadReportingMedia, in)
}

// GetChannelActivitiesParams holds input parameters for [Client.GetChannelActivities] (YOUTUBE_GET_CHANNEL_ACTIVITIES).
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

// GetChannelActivities executes YOUTUBE_GET_CHANNEL_ACTIVITIES (Get Channel Activities).
func (c *Client) GetChannelActivities(ctx context.Context, in GetChannelActivitiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("youtube: channelId is required")
	}
	return c.execute(ctx, SlugGetChannelActivities, in)
}

// GetChannelIDByHandleParams holds input parameters for [Client.GetChannelIDByHandle] (YOUTUBE_GET_CHANNEL_ID_BY_HANDLE).
type GetChannelIDByHandleParams struct {
	// ChannelHandle: The YouTube channel handle (e.g., '@Google' or 'Google').
	ChannelHandle string `json:"channel_handle"`
}

// GetChannelIDByHandle executes YOUTUBE_GET_CHANNEL_ID_BY_HANDLE (Get channel ID by handle).
func (c *Client) GetChannelIDByHandle(ctx context.Context, in GetChannelIDByHandleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelHandle) == "" {
		return ToolResult{}, nil, errors.New("youtube: channel_handle is required")
	}
	return c.execute(ctx, SlugGetChannelIDByHandle, in)
}

// GetChannelStatisticsParams holds input parameters for [Client.GetChannelStatistics] (YOUTUBE_GET_CHANNEL_STATISTICS).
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

// GetChannelStatistics executes YOUTUBE_GET_CHANNEL_STATISTICS (Get Channel Statistics).
func (c *Client) GetChannelStatistics(ctx context.Context, in GetChannelStatisticsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetChannelStatistics, in)
}

// GetJobReportParams holds input parameters for [Client.GetJobReport] (YOUTUBE_GET_JOB_REPORT).
type GetJobReportParams struct {
	// JobID: ID of the reporting job that generated the report.
	JobID string `json:"jobId"`
	// ReportID: ID of the generated report whose metadata should be retrieved.
	ReportID string `json:"reportId"`
	// OnBehalfOfContentOwner: Content owner ID to act for.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// GetJobReport executes YOUTUBE_GET_JOB_REPORT (Get YouTube Job Report).
func (c *Client) GetJobReport(ctx context.Context, in GetJobReportParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.JobID) == "" {
		return ToolResult{}, nil, errors.New("youtube: jobId is required")
	}
	if strings.TrimSpace(in.ReportID) == "" {
		return ToolResult{}, nil, errors.New("youtube: reportId is required")
	}
	return c.execute(ctx, SlugGetJobReport, in)
}

// GetPlaylistsByIDParams holds input parameters for [Client.GetPlaylistsByID] (YOUTUBE_GET_PLAYLISTS_BY_ID).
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

// GetPlaylistsByID executes YOUTUBE_GET_PLAYLISTS_BY_ID (Get Playlists by ID).
func (c *Client) GetPlaylistsByID(ctx context.Context, in GetPlaylistsByIDParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugGetPlaylistsByID, in)
}

// GetReportingJobParams holds input parameters for [Client.GetReportingJob] (YOUTUBE_GET_REPORTING_JOB).
type GetReportingJobParams struct {
	// JobID: Reporting job ID to retrieve, available from List Reporting Jobs.
	JobID string `json:"jobId"`
	// OnBehalfOfContentOwner: Content owner external ID to act for.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// GetReportingJob executes YOUTUBE_GET_REPORTING_JOB (Get YouTube Reporting Job).
func (c *Client) GetReportingJob(ctx context.Context, in GetReportingJobParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.JobID) == "" {
		return ToolResult{}, nil, errors.New("youtube: jobId is required")
	}
	return c.execute(ctx, SlugGetReportingJob, in)
}

// GetVideoDetailsBatchParams holds input parameters for [Client.GetVideoDetailsBatch] (YOUTUBE_GET_VIDEO_DETAILS_BATCH).
type GetVideoDetailsBatchParams struct {
	// Hl: Language for localized metadata (snippet.localized); IETF language tag, e.g., 'en'.
	Hl string `json:"hl,omitzero"`
	// ID: List of YouTube video IDs to retrieve.
	ID []string `json:"id"`
	// Parts: Video resource properties to include.
	Parts []string `json:"parts,omitzero"`
}

// GetVideoDetailsBatch executes YOUTUBE_GET_VIDEO_DETAILS_BATCH (Video Details Batch).
func (c *Client) GetVideoDetailsBatch(ctx context.Context, in GetVideoDetailsBatchParams) (ToolResult, *composio.Response, error) {
	if len(in.ID) == 0 {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugGetVideoDetailsBatch, in)
}

// GetVideoRatingParams holds input parameters for [Client.GetVideoRating] (YOUTUBE_GET_VIDEO_RATING).
type GetVideoRatingParams struct {
	// ID: A comma-separated list of the YouTube video ID(s) for the resource(s) for which rating data is being retrieved.
	ID string `json:"id"`
	// OnBehalfOfContentOwner: For YouTube content partners only.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// GetVideoRating executes YOUTUBE_GET_VIDEO_RATING (Get Video Rating).
func (c *Client) GetVideoRating(ctx context.Context, in GetVideoRatingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugGetVideoRating, in)
}

// GetVideoTrainabilityParams holds input parameters for [Client.GetVideoTrainability] (YOUTUBE_GET_VIDEO_TRAINABILITY).
type GetVideoTrainabilityParams struct {
	// ID: The ID of the video to retrieve.
	ID string `json:"id"`
}

// GetVideoTrainability executes YOUTUBE_GET_VIDEO_TRAINABILITY (Get Video Trainability).
func (c *Client) GetVideoTrainability(ctx context.Context, in GetVideoTrainabilityParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugGetVideoTrainability, in)
}

// InsertLiveBroadcastCuepointParams holds input parameters for [Client.InsertLiveBroadcastCuepoint] (YOUTUBE_INSERT_LIVE_BROADCAST_CUEPOINT).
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

// InsertLiveBroadcastCuepoint executes YOUTUBE_INSERT_LIVE_BROADCAST_CUEPOINT (Insert Live Broadcast Cuepoint).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) InsertLiveBroadcastCuepoint(ctx context.Context, in InsertLiveBroadcastCuepointParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugInsertLiveBroadcastCuepoint, in)
}

// ListAnalyticsGroupItemsParams holds input parameters for [Client.ListAnalyticsGroupItems] (YOUTUBE_LIST_ANALYTICS_GROUP_ITEMS).
type ListAnalyticsGroupItemsParams struct {
	// GroupID: ID of the YouTube Analytics group whose items should be retrieved.
	GroupID string `json:"groupId"`
	// OnBehalfOfContentOwner: For YouTube content partners, the content owner ID.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// ListAnalyticsGroupItems executes YOUTUBE_LIST_ANALYTICS_GROUP_ITEMS (List Analytics Group Items).
func (c *Client) ListAnalyticsGroupItems(ctx context.Context, in ListAnalyticsGroupItemsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GroupID) == "" {
		return ToolResult{}, nil, errors.New("youtube: groupId is required")
	}
	return c.execute(ctx, SlugListAnalyticsGroupItems, in)
}

// ListAnalyticsGroupsParams holds input parameters for [Client.ListAnalyticsGroups] (YOUTUBE_LIST_ANALYTICS_GROUPS).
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

// ListAnalyticsGroups executes YOUTUBE_LIST_ANALYTICS_GROUPS (List Analytics Groups).
func (c *Client) ListAnalyticsGroups(ctx context.Context, in ListAnalyticsGroupsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListAnalyticsGroups, in)
}

// ListCaptionTracksParams holds input parameters for [Client.ListCaptionTracks] (YOUTUBE_LIST_CAPTION_TRACK).
type ListCaptionTracksParams struct {
	// Part: Specifies a comma-separated list of one or more caption resource parts that the API response will include.
	Part string `json:"part,omitzero"`
	// VideoID: The YouTube video ID for which the API should return caption tracks.
	VideoID string `json:"video_id"`
}

// ListCaptionTracks executes YOUTUBE_LIST_CAPTION_TRACK (List captions).
func (c *Client) ListCaptionTracks(ctx context.Context, in ListCaptionTracksParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("youtube: video_id is required")
	}
	return c.execute(ctx, SlugListCaptionTracks, in)
}

// ListChannelMembersParams holds input parameters for [Client.ListChannelMembers] (YOUTUBE_LIST_CHANNEL_MEMBERS).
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

// ListChannelMembers executes YOUTUBE_LIST_CHANNEL_MEMBERS (List Channel Members).
func (c *Client) ListChannelMembers(ctx context.Context, in ListChannelMembersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugListChannelMembers, in)
}

// ListChannelSectionsParams holds input parameters for [Client.ListChannelSections] (YOUTUBE_LIST_CHANNEL_SECTIONS).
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

// ListChannelSections executes YOUTUBE_LIST_CHANNEL_SECTIONS (List Channel Sections).
func (c *Client) ListChannelSections(ctx context.Context, in ListChannelSectionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugListChannelSections, in)
}

// ListChannelVideosParams holds input parameters for [Client.ListChannelVideos] (YOUTUBE_LIST_CHANNEL_VIDEOS).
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

// ListChannelVideos executes YOUTUBE_LIST_CHANNEL_VIDEOS (List channel videos).
func (c *Client) ListChannelVideos(ctx context.Context, in ListChannelVideosParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListChannelVideos, in)
}

// ListChannelsParams holds input parameters for [Client.ListChannels] (YOUTUBE_LIST_CHANNELS).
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

// ListChannels executes YOUTUBE_LIST_CHANNELS (List Channels).
func (c *Client) ListChannels(ctx context.Context, in ListChannelsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListChannels, in)
}

// ListCommentRepliesParams holds input parameters for [Client.ListCommentReplies] (YOUTUBE_LIST_COMMENTS).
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

// ListCommentReplies executes YOUTUBE_LIST_COMMENTS (List Comments).
func (c *Client) ListCommentReplies(ctx context.Context, in ListCommentRepliesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListCommentReplies, in)
}

// ListCommentThreadsParams holds input parameters for [Client.ListCommentThreads] (YOUTUBE_LIST_COMMENT_THREADS2).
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

// ListCommentThreads executes YOUTUBE_LIST_COMMENT_THREADS2 (List Comment Threads).
func (c *Client) ListCommentThreads(ctx context.Context, in ListCommentThreadsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugListCommentThreads, in)
}

// ListCommentThreadsLegacyParams holds input parameters for [Client.ListCommentThreadsLegacy] (YOUTUBE_LIST_COMMENT_THREADS).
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

// ListCommentThreadsLegacy executes YOUTUBE_LIST_COMMENT_THREADS (List Comment Threads (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio YouTube toolkit documentation. Prefer [Client.ListCommentThreads].
func (c *Client) ListCommentThreadsLegacy(ctx context.Context, in ListCommentThreadsLegacyParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListCommentThreadsLegacy, in)
}

// ListI18nLanguagesParams holds input parameters for [Client.ListI18nLanguages] (YOUTUBE_LIST_I18N_LANGUAGES).
type ListI18nLanguagesParams struct {
	// Hl: The hl parameter specifies the language that should be used for text values in the API response.
	Hl string `json:"hl,omitzero"`
	// Part: The part parameter specifies the i18nLanguage resource properties that the API response will include.
	Part string `json:"part,omitzero"`
}

// ListI18nLanguages executes YOUTUBE_LIST_I18N_LANGUAGES (List I18n Languages).
func (c *Client) ListI18nLanguages(ctx context.Context, in ListI18nLanguagesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListI18nLanguages, in)
}

// ListI18nRegionsParams holds input parameters for [Client.ListI18nRegions] (YOUTUBE_LIST_I18N_REGIONS).
type ListI18nRegionsParams struct {
	// Hl: Language code that specifies the language for text values in the API response (e.g., 'en_US', 'es', 'fr').
	Hl string `json:"hl,omitzero"`
	// Part: The part parameter specifies the i18nRegion resource properties that the API response will include.
	Part string `json:"part,omitzero"`
}

// ListI18nRegions executes YOUTUBE_LIST_I18N_REGIONS (List I18n Regions).
func (c *Client) ListI18nRegions(ctx context.Context, in ListI18nRegionsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListI18nRegions, in)
}

// ListJobReportsParams holds input parameters for [Client.ListJobReports] (YOUTUBE_LIST_JOB_REPORTS).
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

// ListJobReports executes YOUTUBE_LIST_JOB_REPORTS (List YouTube Job Reports).
func (c *Client) ListJobReports(ctx context.Context, in ListJobReportsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.JobID) == "" {
		return ToolResult{}, nil, errors.New("youtube: jobId is required")
	}
	return c.execute(ctx, SlugListJobReports, in)
}

// ListLiveBroadcastsParams holds input parameters for [Client.ListLiveBroadcasts] (YOUTUBE_LIST_LIVE_BROADCASTS).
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

// ListLiveBroadcasts executes YOUTUBE_LIST_LIVE_BROADCASTS (List Live Broadcasts).
func (c *Client) ListLiveBroadcasts(ctx context.Context, in ListLiveBroadcastsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugListLiveBroadcasts, in)
}

// ListLiveChatMessagesParams holds input parameters for [Client.ListLiveChatMessages] (YOUTUBE_LIST_LIVE_CHAT_MESSAGES).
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

// ListLiveChatMessages executes YOUTUBE_LIST_LIVE_CHAT_MESSAGES (List Live Chat Messages).
func (c *Client) ListLiveChatMessages(ctx context.Context, in ListLiveChatMessagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.LiveChatID) == "" {
		return ToolResult{}, nil, errors.New("youtube: liveChatId is required")
	}
	return c.execute(ctx, SlugListLiveChatMessages, in)
}

// ListLiveChatModeratorsParams holds input parameters for [Client.ListLiveChatModerators] (YOUTUBE_LIST_LIVE_CHAT_MODERATORS).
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

// ListLiveChatModerators executes YOUTUBE_LIST_LIVE_CHAT_MODERATORS (List Live Chat Moderators).
func (c *Client) ListLiveChatModerators(ctx context.Context, in ListLiveChatModeratorsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	if strings.TrimSpace(in.LiveChatID) == "" {
		return ToolResult{}, nil, errors.New("youtube: liveChatId is required")
	}
	return c.execute(ctx, SlugListLiveChatModerators, in)
}

// ListLiveStreamsParams holds input parameters for [Client.ListLiveStreams] (YOUTUBE_LIST_LIVE_STREAMS).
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

// ListLiveStreams executes YOUTUBE_LIST_LIVE_STREAMS (List Live Streams).
//
// Security: Responses may include live stream ingestion keys (streamName,
// RTMP/RTMPS URLs). Treat them as secrets and never log raw payloads.
func (c *Client) ListLiveStreams(ctx context.Context, in ListLiveStreamsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugListLiveStreams, in)
}

// ListMembershipLevelsParams holds input parameters for [Client.ListMembershipLevels] (YOUTUBE_LIST_MEMBERSHIP_LEVELS).
type ListMembershipLevelsParams struct {
	// Part: Comma-separated membership level parts to return: id, snippet, or both.
	Part string `json:"part"`
}

// ListMembershipLevels executes YOUTUBE_LIST_MEMBERSHIP_LEVELS (List Membership Levels).
func (c *Client) ListMembershipLevels(ctx context.Context, in ListMembershipLevelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugListMembershipLevels, in)
}

// ListMostPopularVideosParams holds input parameters for [Client.ListMostPopularVideos] (YOUTUBE_LIST_MOST_POPULAR_VIDEOS).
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

// ListMostPopularVideos executes YOUTUBE_LIST_MOST_POPULAR_VIDEOS (List Most Popular Videos).
func (c *Client) ListMostPopularVideos(ctx context.Context, in ListMostPopularVideosParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListMostPopularVideos, in)
}

// ListPlaylistImagesParams holds input parameters for [Client.ListPlaylistImages] (YOUTUBE_LIST_PLAYLIST_IMAGES).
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

// ListPlaylistImages executes YOUTUBE_LIST_PLAYLIST_IMAGES (List Playlist Images).
func (c *Client) ListPlaylistImages(ctx context.Context, in ListPlaylistImagesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListPlaylistImages, in)
}

// ListPlaylistItemsParams holds input parameters for [Client.ListPlaylistItems] (YOUTUBE_LIST_PLAYLIST_ITEMS).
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

// ListPlaylistItems executes YOUTUBE_LIST_PLAYLIST_ITEMS (List Playlist Items).
func (c *Client) ListPlaylistItems(ctx context.Context, in ListPlaylistItemsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PlaylistID) == "" {
		return ToolResult{}, nil, errors.New("youtube: playlistId is required")
	}
	return c.execute(ctx, SlugListPlaylistItems, in)
}

// ListPostsParams holds input parameters for [Client.ListPosts] (YOUTUBE_LIST_POSTS).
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

// ListPosts executes YOUTUBE_LIST_POSTS (List Posts).
//
// PILOT-ONLY: YouTube posts actions require an approved Google Cloud project.
func (c *Client) ListPosts(ctx context.Context, in ListPostsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugListPosts, in)
}

// ListRatedVideosParams holds input parameters for [Client.ListRatedVideos] (YOUTUBE_LIST_RATED_VIDEOS).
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

// ListRatedVideos executes YOUTUBE_LIST_RATED_VIDEOS (List Rated Videos).
func (c *Client) ListRatedVideos(ctx context.Context, in ListRatedVideosParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	if strings.TrimSpace(in.Rating) == "" {
		return ToolResult{}, nil, errors.New("youtube: rating is required")
	}
	return c.execute(ctx, SlugListRatedVideos, in)
}

// ListReportTypesParams holds input parameters for [Client.ListReportTypes] (YOUTUBE_LIST_REPORT_TYPES).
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

// ListReportTypes executes YOUTUBE_LIST_REPORT_TYPES (List YouTube Report Types).
func (c *Client) ListReportTypes(ctx context.Context, in ListReportTypesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListReportTypes, in)
}

// ListReportingJobsParams holds input parameters for [Client.ListReportingJobs] (YOUTUBE_LIST_REPORTING_JOBS).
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

// ListReportingJobs executes YOUTUBE_LIST_REPORTING_JOBS (List YouTube Reporting Jobs).
func (c *Client) ListReportingJobs(ctx context.Context, in ListReportingJobsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListReportingJobs, in)
}

// ListSuperChatEventsParams holds input parameters for [Client.ListSuperChatEvents] (YOUTUBE_LIST_SUPER_CHAT_EVENTS).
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

// ListSuperChatEvents executes YOUTUBE_LIST_SUPER_CHAT_EVENTS (List Super Chat Events).
func (c *Client) ListSuperChatEvents(ctx context.Context, in ListSuperChatEventsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListSuperChatEvents, in)
}

// ListThirdPartyLinksParams holds input parameters for [Client.ListThirdPartyLinks] (YOUTUBE_LIST_THIRD_PARTY_LINKS).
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

// ListThirdPartyLinks executes YOUTUBE_LIST_THIRD_PARTY_LINKS (List Third Party Links).
func (c *Client) ListThirdPartyLinks(ctx context.Context, in ListThirdPartyLinksParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugListThirdPartyLinks, in)
}

// ListUserPlaylistsParams holds input parameters for [Client.ListUserPlaylists] (YOUTUBE_LIST_USER_PLAYLISTS).
type ListUserPlaylistsParams struct {
	// Part: Specifies a comma-separated list of one or more playlist resource properties to include in the response.
	Part string `json:"part,omitzero"`
	// PageToken: Token for pagination to retrieve a specific page of results.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of playlists to return.
	MaxResults *int64 `json:"maxResults,omitzero"`
}

// ListUserPlaylists executes YOUTUBE_LIST_USER_PLAYLISTS (List user playlists).
func (c *Client) ListUserPlaylists(ctx context.Context, in ListUserPlaylistsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListUserPlaylists, in)
}

// ListUserSubscriptionsParams holds input parameters for [Client.ListUserSubscriptions] (YOUTUBE_LIST_USER_SUBSCRIPTIONS).
type ListUserSubscriptionsParams struct {
	// Part: Specifies the comma-separated subscription resource parts to include.
	Part string `json:"part,omitzero"`
	// PageToken: Token for a specific page of results, obtained from a previous response.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of subscription items to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
}

// ListUserSubscriptions executes YOUTUBE_LIST_USER_SUBSCRIPTIONS (List user subscriptions).
func (c *Client) ListUserSubscriptions(ctx context.Context, in ListUserSubscriptionsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListUserSubscriptions, in)
}

// ListVideoAbuseReportReasonsParams holds input parameters for [Client.ListVideoAbuseReportReasons] (YOUTUBE_LIST_VIDEO_ABUSE_REPORT_REASONS).
type ListVideoAbuseReportReasonsParams struct {
	// Hl: Language code for text displayed in the API response (BCP-47 format, e.g., 'en_US', 'fr_FR', 'ja_JP').
	Hl string `json:"hl,omitzero"`
	// Part: Comma-separated list of videoAbuseReportReason resource parts to include in the response.
	Part string `json:"part,omitzero"`
}

// ListVideoAbuseReportReasons executes YOUTUBE_LIST_VIDEO_ABUSE_REPORT_REASONS (List Video Abuse Report Reasons).
func (c *Client) ListVideoAbuseReportReasons(ctx context.Context, in ListVideoAbuseReportReasonsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListVideoAbuseReportReasons, in)
}

// ListVideoCategoriesParams holds input parameters for [Client.ListVideoCategories] (YOUTUBE_LIST_VIDEO_CATEGORIES).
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

// ListVideoCategories executes YOUTUBE_LIST_VIDEO_CATEGORIES (List Video Categories).
func (c *Client) ListVideoCategories(ctx context.Context, in ListVideoCategoriesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListVideoCategories, in)
}

// LoadCaptionsParams holds input parameters for [Client.LoadCaptions] (YOUTUBE_LOAD_CAPTIONS).
type LoadCaptionsParams struct {
	// ID: The unique caption track ID assigned by YouTube.
	ID string `json:"id"`
	// Tfmt: Desired format for the caption track.
	Tfmt string `json:"tfmt,omitzero"`
}

// LoadCaptions executes YOUTUBE_LOAD_CAPTIONS (Download YouTube caption track).
func (c *Client) LoadCaptions(ctx context.Context, in LoadCaptionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugLoadCaptions, in)
}

// MarkCommentAsSpamParams holds input parameters for [Client.MarkCommentAsSpam] (YOUTUBE_MARK_COMMENT_AS_SPAM).
type MarkCommentAsSpamParams struct {
	// ID: Comma-separated list of comment IDs to mark as spam.
	ID string `json:"id"`
}

// MarkCommentAsSpam executes YOUTUBE_MARK_COMMENT_AS_SPAM (Mark Comment as Spam).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio YouTube toolkit documentation. Prefer [Client.SetCommentModerationStatus].
func (c *Client) MarkCommentAsSpam(ctx context.Context, in MarkCommentAsSpamParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugMarkCommentAsSpam, in)
}

// MultipartUploadVideoParams holds input parameters for [Client.MultipartUploadVideo] (YOUTUBE_MULTIPART_UPLOAD_VIDEO).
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

// MultipartUploadVideo executes YOUTUBE_MULTIPART_UPLOAD_VIDEO (Multipart upload video).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) MultipartUploadVideo(ctx context.Context, in MultipartUploadVideoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("youtube: title is required")
	}
	if raw := bytes.TrimSpace(in.VideoFile); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: videoFile is required")
	}
	if strings.TrimSpace(in.CategoryID) == "" {
		return ToolResult{}, nil, errors.New("youtube: categoryId is required")
	}
	if strings.TrimSpace(in.Description) == "" {
		return ToolResult{}, nil, errors.New("youtube: description is required")
	}
	if strings.TrimSpace(in.PrivacyStatus) == "" {
		return ToolResult{}, nil, errors.New("youtube: privacyStatus is required")
	}
	return c.execute(ctx, SlugMultipartUploadVideo, in)
}

// QueryAnalyticsParams holds input parameters for [Client.QueryAnalytics] (YOUTUBE_QUERY_ANALYTICS).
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

// QueryAnalytics executes YOUTUBE_QUERY_ANALYTICS (Query YouTube Analytics).
func (c *Client) QueryAnalytics(ctx context.Context, in QueryAnalyticsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IDs) == "" {
		return ToolResult{}, nil, errors.New("youtube: ids is required")
	}
	if strings.TrimSpace(in.EndDate) == "" {
		return ToolResult{}, nil, errors.New("youtube: endDate is required")
	}
	if strings.TrimSpace(in.Metrics) == "" {
		return ToolResult{}, nil, errors.New("youtube: metrics is required")
	}
	if strings.TrimSpace(in.StartDate) == "" {
		return ToolResult{}, nil, errors.New("youtube: startDate is required")
	}
	return c.execute(ctx, SlugQueryAnalytics, in)
}

// RateVideoParams holds input parameters for [Client.RateVideo] (YOUTUBE_RATE_VIDEO).
type RateVideoParams struct {
	// ID: The YouTube video ID to rate or remove rating from (typically an 11-character string like 'dQw4w9WgXcQ').
	ID string `json:"id"`
	// Rating: The rating to apply to the video.
	Rating string `json:"rating"`
}

// RateVideo executes YOUTUBE_RATE_VIDEO (Rate Video).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RateVideo(ctx context.Context, in RateVideoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if strings.TrimSpace(in.Rating) == "" {
		return ToolResult{}, nil, errors.New("youtube: rating is required")
	}
	return c.execute(ctx, SlugRateVideo, in)
}

// ReportVideoAbuseParams holds input parameters for [Client.ReportVideoAbuse] (YOUTUBE_REPORT_VIDEO_ABUSE).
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

// ReportVideoAbuse executes YOUTUBE_REPORT_VIDEO_ABUSE (Report Video for Abuse).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ReportVideoAbuse(ctx context.Context, in ReportVideoAbuseParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("youtube: videoId is required")
	}
	if strings.TrimSpace(in.ReasonID) == "" {
		return ToolResult{}, nil, errors.New("youtube: reasonId is required")
	}
	return c.execute(ctx, SlugReportVideoAbuse, in)
}

// SearchParams holds input parameters for [Client.Search] (YOUTUBE_SEARCH_YOU_TUBE).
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

// Search executes YOUTUBE_SEARCH_YOU_TUBE (Search YouTube).
func (c *Client) Search(ctx context.Context, in SearchParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Q) == "" {
		return ToolResult{}, nil, errors.New("youtube: q is required")
	}
	return c.execute(ctx, SlugSearch, in)
}

// SetChannelWatermarkParams holds input parameters for [Client.SetChannelWatermark] (YOUTUBE_SET_CHANNEL_WATERMARK).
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

// SetChannelWatermark executes YOUTUBE_SET_CHANNEL_WATERMARK (Set Channel Watermark).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetChannelWatermark(ctx context.Context, in SetChannelWatermarkParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.File); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: file is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("youtube: channelId is required")
	}
	return c.execute(ctx, SlugSetChannelWatermark, in)
}

// SetCommentModerationStatusParams holds input parameters for [Client.SetCommentModerationStatus] (YOUTUBE_SET_COMMENT_MODERATION_STATUS).
type SetCommentModerationStatusParams struct {
	// ID: Comma-separated list of IDs that identify the comments for which you are updating the moderation status.
	ID string `json:"id"`
	// BanAuthor: If set to true, the author of the comment gets added to the ban list.
	BanAuthor *bool `json:"banAuthor,omitzero"`
	// ModerationStatus: Identifies the new moderation status of the specified comments.
	ModerationStatus string `json:"moderationStatus"`
}

// SetCommentModerationStatus executes YOUTUBE_SET_COMMENT_MODERATION_STATUS (Set Comment Moderation Status).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetCommentModerationStatus(ctx context.Context, in SetCommentModerationStatusParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if strings.TrimSpace(in.ModerationStatus) == "" {
		return ToolResult{}, nil, errors.New("youtube: moderationStatus is required")
	}
	return c.execute(ctx, SlugSetCommentModerationStatus, in)
}

// StreamLiveChatMessagesParams holds input parameters for [Client.StreamLiveChatMessages] (YOUTUBE_STREAM_LIVE_CHAT_MESSAGES).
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

// StreamLiveChatMessages executes YOUTUBE_STREAM_LIVE_CHAT_MESSAGES (Stream Live Chat Messages).
func (c *Client) StreamLiveChatMessages(ctx context.Context, in StreamLiveChatMessagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	if strings.TrimSpace(in.LiveChatID) == "" {
		return ToolResult{}, nil, errors.New("youtube: liveChatId is required")
	}
	return c.execute(ctx, SlugStreamLiveChatMessages, in)
}

// SubscribeChannelParams holds input parameters for [Client.SubscribeChannel] (YOUTUBE_SUBSCRIBE_CHANNEL).
type SubscribeChannelParams struct {
	// ChannelID: Unique identifier (ID) of the YouTube channel to subscribe to (typically starts with 'UC').
	ChannelID string `json:"channelId"`
}

// SubscribeChannel executes YOUTUBE_SUBSCRIBE_CHANNEL (Subscribe to channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SubscribeChannel(ctx context.Context, in SubscribeChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("youtube: channelId is required")
	}
	return c.execute(ctx, SlugSubscribeChannel, in)
}

// TransitionLiveBroadcastParams holds input parameters for [Client.TransitionLiveBroadcast] (YOUTUBE_TRANSITION_LIVE_BROADCAST).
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

// TransitionLiveBroadcast executes YOUTUBE_TRANSITION_LIVE_BROADCAST (Transition Live Broadcast).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) TransitionLiveBroadcast(ctx context.Context, in TransitionLiveBroadcastParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	if strings.TrimSpace(in.BroadcastStatus) == "" {
		return ToolResult{}, nil, errors.New("youtube: broadcastStatus is required")
	}
	return c.execute(ctx, SlugTransitionLiveBroadcast, in)
}

// TransitionLiveChatMessageParams holds input parameters for [Client.TransitionLiveChatMessage] (YOUTUBE_TRANSITION_LIVE_CHAT_MESSAGE).
type TransitionLiveChatMessageParams struct {
	// ID: ID of the active live chat poll message to close.
	ID string `json:"id"`
	// Part: Comma-separated response parts: id, snippet, authorDetails.
	Part string `json:"part,omitzero"`
	// Status: Target status. Only closed is supported; the poll must currently be active.
	Status string `json:"status"`
}

// TransitionLiveChatMessage executes YOUTUBE_TRANSITION_LIVE_CHAT_MESSAGE (Transition Live Chat Message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) TransitionLiveChatMessage(ctx context.Context, in TransitionLiveChatMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if strings.TrimSpace(in.Status) == "" {
		return ToolResult{}, nil, errors.New("youtube: status is required")
	}
	return c.execute(ctx, SlugTransitionLiveChatMessage, in)
}

// UnsetChannelWatermarkParams holds input parameters for [Client.UnsetChannelWatermark] (YOUTUBE_UNSET_CHANNEL_WATERMARK).
type UnsetChannelWatermarkParams struct {
	// ChannelID: YouTube channel ID whose API-configured watermark will be removed.
	ChannelID string `json:"channelId"`
	// OnBehalfOfContentOwner: For YouTube content partners only: content owner on whose behalf the authenticated CMS user acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// UnsetChannelWatermark executes YOUTUBE_UNSET_CHANNEL_WATERMARK (Unset Channel Watermark).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UnsetChannelWatermark(ctx context.Context, in UnsetChannelWatermarkParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("youtube: channelId is required")
	}
	return c.execute(ctx, SlugUnsetChannelWatermark, in)
}

// UnsubscribeChannelParams holds input parameters for [Client.UnsubscribeChannel] (YOUTUBE_UNSUBSCRIBE_CHANNEL).
type UnsubscribeChannelParams struct {
	// SubscriptionID: The unique subscription ID to delete.
	SubscriptionID string `json:"subscriptionId"`
}

// UnsubscribeChannel executes YOUTUBE_UNSUBSCRIBE_CHANNEL (Unsubscribe from channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UnsubscribeChannel(ctx context.Context, in UnsubscribeChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SubscriptionID) == "" {
		return ToolResult{}, nil, errors.New("youtube: subscriptionId is required")
	}
	return c.execute(ctx, SlugUnsubscribeChannel, in)
}

// UpdateAnalyticsGroupParams holds input parameters for [Client.UpdateAnalyticsGroup] (YOUTUBE_UPDATE_ANALYTICS_GROUP).
type UpdateAnalyticsGroupParams struct {
	// ID: The ID of the Analytics group to update.
	ID string `json:"id"`
	// Snippet: The group's metadata.
	Snippet json.RawMessage `json:"snippet"`
	// OnBehalfOfContentOwner: For YouTube content partners only: the content owner on whose behalf the linked authenticated account acts.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// UpdateAnalyticsGroup executes YOUTUBE_UPDATE_ANALYTICS_GROUP (Update Analytics Group).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateAnalyticsGroup(ctx context.Context, in UpdateAnalyticsGroupParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if raw := bytes.TrimSpace(in.Snippet); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: snippet is required")
	}
	return c.execute(ctx, SlugUpdateAnalyticsGroup, in)
}

// UpdateCaptionParams holds input parameters for [Client.UpdateCaption] (YOUTUBE_UPDATE_CAPTION).
type UpdateCaptionParams struct {
	// ID: The unique caption track ID assigned by YouTube.
	ID string `json:"id"`
	// Snippet: Snippet object containing the caption properties to update.
	Snippet json.RawMessage `json:"snippet"`
}

// UpdateCaption executes YOUTUBE_UPDATE_CAPTION (Update caption track).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateCaption(ctx context.Context, in UpdateCaptionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if raw := bytes.TrimSpace(in.Snippet); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: snippet is required")
	}
	return c.execute(ctx, SlugUpdateCaption, in)
}

// UpdateChannelParams holds input parameters for [Client.UpdateChannel] (YOUTUBE_UPDATE_CHANNEL).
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

// UpdateChannel executes YOUTUBE_UPDATE_CHANNEL (Update channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateChannel(ctx context.Context, in UpdateChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugUpdateChannel, in)
}

// UpdateChannelSectionParams holds input parameters for [Client.UpdateChannelSection] (YOUTUBE_UPDATE_CHANNEL_SECTION).
type UpdateChannelSectionParams struct {
	// ID: The ID that YouTube uses to uniquely identify the channel section to update.
	ID string `json:"id"`
	// Snippet: Snippet details for the channel section update.
	Snippet json.RawMessage `json:"snippet,omitzero"`
	// ContentDetails: Content details for the channel section.
	ContentDetails json.RawMessage `json:"contentDetails,omitzero"`
}

// UpdateChannelSection executes YOUTUBE_UPDATE_CHANNEL_SECTION (Update Channel Section).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateChannelSection(ctx context.Context, in UpdateChannelSectionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	return c.execute(ctx, SlugUpdateChannelSection, in)
}

// UpdateCommentParams holds input parameters for [Client.UpdateComment] (YOUTUBE_UPDATE_COMMENT).
type UpdateCommentParams struct {
	// ID: The unique ID of the comment to update.
	ID string `json:"id"`
	// TextOriginal: The new text content for the comment.
	TextOriginal string `json:"textOriginal"`
}

// UpdateComment executes YOUTUBE_UPDATE_COMMENT (Update Comment).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateComment(ctx context.Context, in UpdateCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if strings.TrimSpace(in.TextOriginal) == "" {
		return ToolResult{}, nil, errors.New("youtube: textOriginal is required")
	}
	return c.execute(ctx, SlugUpdateComment, in)
}

// UpdateLiveBroadcastParams holds input parameters for [Client.UpdateLiveBroadcast] (YOUTUBE_UPDATE_LIVE_BROADCAST).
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

// UpdateLiveBroadcast executes YOUTUBE_UPDATE_LIVE_BROADCAST (Update Live Broadcast).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateLiveBroadcast(ctx context.Context, in UpdateLiveBroadcastParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BroadcastID) == "" {
		return ToolResult{}, nil, errors.New("youtube: broadcastId is required")
	}
	return c.execute(ctx, SlugUpdateLiveBroadcast, in)
}

// UpdateLiveStreamParams holds input parameters for [Client.UpdateLiveStream] (YOUTUBE_UPDATE_LIVE_STREAM).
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

// UpdateLiveStream executes YOUTUBE_UPDATE_LIVE_STREAM (Update Live Stream).
//
// Security: Responses may include live stream ingestion keys (streamName,
// RTMP/RTMPS URLs). Treat them as secrets and never log raw payloads.
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateLiveStream(ctx context.Context, in UpdateLiveStreamParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	if raw := bytes.TrimSpace(in.Snippet); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: snippet is required")
	}
	return c.execute(ctx, SlugUpdateLiveStream, in)
}

// UpdatePlaylistParams holds input parameters for [Client.UpdatePlaylist] (YOUTUBE_UPDATE_PLAYLIST).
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

// UpdatePlaylist executes YOUTUBE_UPDATE_PLAYLIST (Update Playlist).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdatePlaylist(ctx context.Context, in UpdatePlaylistParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if raw := bytes.TrimSpace(in.Snippet); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: snippet is required")
	}
	return c.execute(ctx, SlugUpdatePlaylist, in)
}

// UpdatePlaylistImageParams holds input parameters for [Client.UpdatePlaylistImage] (YOUTUBE_UPDATE_PLAYLIST_IMAGE).
type UpdatePlaylistImageParams struct {
	// ID: Existing playlist image ID returned by playlistImages.list or playlistImages.insert (not just a playlist ID).
	ID string `json:"id"`
	// File: Required replacement JPEG or PNG image, at most 50 MiB, square (1:1) within 5% tolerance.
	File json.RawMessage `json:"file"`
	// OnBehalfOfContentOwner: Content-owner ID for authorized YouTube CMS partners acting on that owner's behalf.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// UpdatePlaylistImage executes YOUTUBE_UPDATE_PLAYLIST_IMAGE (Update Playlist Image).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdatePlaylistImage(ctx context.Context, in UpdatePlaylistImageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if raw := bytes.TrimSpace(in.File); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: file is required")
	}
	return c.execute(ctx, SlugUpdatePlaylistImage, in)
}

// UpdatePlaylistItemParams holds input parameters for [Client.UpdatePlaylistItem] (YOUTUBE_UPDATE_PLAYLIST_ITEM).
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

// UpdatePlaylistItem executes YOUTUBE_UPDATE_PLAYLIST_ITEM (Update Playlist Item).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdatePlaylistItem(ctx context.Context, in UpdatePlaylistItemParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if raw := bytes.TrimSpace(in.Snippet); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: snippet is required")
	}
	return c.execute(ctx, SlugUpdatePlaylistItem, in)
}

// UpdatePostParams holds input parameters for [Client.UpdatePost] (YOUTUBE_UPDATE_POST).
type UpdatePostParams struct {
	// ID: ID of the post to update.
	ID string `json:"id"`
	// Part: Required comma-separated parts.
	Part string `json:"part"`
	// Snippet: Required replacement text.
	Snippet json.RawMessage `json:"snippet"`
}

// UpdatePost executes YOUTUBE_UPDATE_POST (Update Post).
//
// PILOT-ONLY: YouTube posts actions require an approved Google Cloud project.
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdatePost(ctx context.Context, in UpdatePostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	if raw := bytes.TrimSpace(in.Snippet); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: snippet is required")
	}
	return c.execute(ctx, SlugUpdatePost, in)
}

// UpdateThirdPartyLinkParams holds input parameters for [Client.UpdateThirdPartyLink] (YOUTUBE_UPDATE_THIRD_PARTY_LINK).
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

// UpdateThirdPartyLink executes YOUTUBE_UPDATE_THIRD_PARTY_LINK (Update Third Party Link).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateThirdPartyLink(ctx context.Context, in UpdateThirdPartyLinkParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Part) == "" {
		return ToolResult{}, nil, errors.New("youtube: part is required")
	}
	return c.execute(ctx, SlugUpdateThirdPartyLink, in)
}

// UpdateThumbnailParams holds input parameters for [Client.UpdateThumbnail] (YOUTUBE_UPDATE_THUMBNAIL).
type UpdateThumbnailParams struct {
	// VideoID: Identifier of the YouTube video for which to update the thumbnail.
	VideoID string `json:"videoId"`
	// ThumbnailURL: Publicly accessible URL of the new thumbnail image.
	ThumbnailURL string `json:"thumbnailUrl"`
}

// UpdateThumbnail executes YOUTUBE_UPDATE_THUMBNAIL (Update thumbnail).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateThumbnail(ctx context.Context, in UpdateThumbnailParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("youtube: videoId is required")
	}
	if strings.TrimSpace(in.ThumbnailURL) == "" {
		return ToolResult{}, nil, errors.New("youtube: thumbnailUrl is required")
	}
	return c.execute(ctx, SlugUpdateThumbnail, in)
}

// UpdateVideoParams holds input parameters for [Client.UpdateVideo] (YOUTUBE_UPDATE_VIDEO).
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

// UpdateVideo executes YOUTUBE_UPDATE_VIDEO (Update video).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateVideo(ctx context.Context, in UpdateVideoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("youtube: video_id is required")
	}
	return c.execute(ctx, SlugUpdateVideo, in)
}

// UploadCaptionMediaParams holds input parameters for [Client.UploadCaptionMedia] (YOUTUBE_UPLOAD_CAPTION_MEDIA).
type UploadCaptionMediaParams struct {
	// ID: The YouTube caption track ID whose media will be replaced.
	ID string `json:"id"`
	// CaptionFile: Caption file to upload, up to 100 MB.
	CaptionFile json.RawMessage `json:"captionFile"`
	// OnBehalfOfContentOwner: YouTube content owner for whom the request is made.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// UploadCaptionMedia executes YOUTUBE_UPLOAD_CAPTION_MEDIA (Upload caption media).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadCaptionMedia(ctx context.Context, in UploadCaptionMediaParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("youtube: id is required")
	}
	if raw := bytes.TrimSpace(in.CaptionFile); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: captionFile is required")
	}
	return c.execute(ctx, SlugUploadCaptionMedia, in)
}

// UploadCaptionTrackParams holds input parameters for [Client.UploadCaptionTrack] (YOUTUBE_UPLOAD_CAPTION_TRACK).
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

// UploadCaptionTrack executes YOUTUBE_UPLOAD_CAPTION_TRACK (Upload caption track).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadCaptionTrack(ctx context.Context, in UploadCaptionTrackParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.File); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: file is required")
	}
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("youtube: name is required")
	}
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("youtube: videoId is required")
	}
	if strings.TrimSpace(in.Language) == "" {
		return ToolResult{}, nil, errors.New("youtube: language is required")
	}
	return c.execute(ctx, SlugUploadCaptionTrack, in)
}

// UploadChannelBannerParams holds input parameters for [Client.UploadChannelBanner] (YOUTUBE_UPLOAD_CHANNEL_BANNER).
type UploadChannelBannerParams struct {
	// BannerFile: JPEG or PNG channel banner image to upload, up to 6 MiB.
	BannerFile json.RawMessage `json:"bannerFile"`
	// OnBehalfOfContentOwner: YouTube content owner for whom the request is made.
	OnBehalfOfContentOwner string `json:"onBehalfOfContentOwner,omitzero"`
}

// UploadChannelBanner executes YOUTUBE_UPLOAD_CHANNEL_BANNER (Upload channel banner).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadChannelBanner(ctx context.Context, in UploadChannelBannerParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.BannerFile); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: bannerFile is required")
	}
	return c.execute(ctx, SlugUploadChannelBanner, in)
}

// UploadPostImageParams holds input parameters for [Client.UploadPostImage] (YOUTUBE_UPLOAD_POST_IMAGE).
type UploadPostImageParams struct {
	// File: Nonempty JPEG, PNG, GIF, or WebP image, at most 16 MiB, with aspect ratio between 2:5 and 5:2 inclusive.
	File json.RawMessage `json:"file"`
	// ChannelID: Channel that will publish the post using this image.
	ChannelID string `json:"channelId"`
}

// UploadPostImage executes YOUTUBE_UPLOAD_POST_IMAGE (Upload YouTube Post Image).
//
// PILOT-ONLY: YouTube posts actions require an approved Google Cloud project.
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadPostImage(ctx context.Context, in UploadPostImageParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.File); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: file is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("youtube: channelId is required")
	}
	return c.execute(ctx, SlugUploadPostImage, in)
}

// UploadVideoParams holds input parameters for [Client.UploadVideo] (YOUTUBE_UPLOAD_VIDEO).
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

// UploadVideo executes YOUTUBE_UPLOAD_VIDEO (Upload video).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) UploadVideo(ctx context.Context, in UploadVideoParams) (ToolResult, *composio.Response, error) {
	if in.Tags == nil {
		return ToolResult{}, nil, errors.New("youtube: tags is required")
	}
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("youtube: title is required")
	}
	if strings.TrimSpace(in.CategoryID) == "" {
		return ToolResult{}, nil, errors.New("youtube: categoryId is required")
	}
	if strings.TrimSpace(in.Description) == "" {
		return ToolResult{}, nil, errors.New("youtube: description is required")
	}
	if strings.TrimSpace(in.PrivacyStatus) == "" {
		return ToolResult{}, nil, errors.New("youtube: privacyStatus is required")
	}
	if raw := bytes.TrimSpace(in.VideoFilePath); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("youtube: videoFilePath is required")
	}
	return c.execute(ctx, SlugUploadVideo, in)
}
