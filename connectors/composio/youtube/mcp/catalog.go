package youtubemcp

import (
	"slices"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// CatalogStatus classifies whether an exported *youtube.Client method is
// exposed as an MCP tool or intentionally excluded.
type CatalogStatus string

const (
	// StatusExposed indicates the SDK method is exposed through an MCP tool.
	StatusExposed CatalogStatus = "exposed"
	// StatusExcluded indicates the SDK method is intentionally not exposed via MCP.
	StatusExcluded CatalogStatus = "excluded"
)

// CatalogEntry maps one exported *youtube.Client method to its MCP status.
type CatalogEntry struct {
	// SDKMethod is the qualified SDK method name (for example, "Client.ListChannels").
	SDKMethod string
	// Status is StatusExposed or StatusExcluded.
	Status CatalogStatus
	// ToolName is the MCP tool name when Status is StatusExposed.
	ToolName string
	// Group is the tool group name when Status is StatusExposed.
	Group string
	// Permission is the required MCP permission level when Status is StatusExposed.
	Permission sdkmcp.Permission
	// Reason explains the classification, mandatory for StatusExcluded entries.
	Reason string
}

// OperationCatalog returns the exhaustive classification of every exported
// method on *youtube.Client.
func OperationCatalog() []CatalogEntry {
	return slices.Clone(operationCatalog)
}

// operationCatalog is the canonical table backing OperationCatalog.
var operationCatalog = []CatalogEntry{
	{SDKMethod: "Client.ListChannels", Status: StatusExposed, ToolName: "youtube_list_channels", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List YouTube channels with Untrusted titles and descriptions."},
	{SDKMethod: "Client.GetChannelStatistics", Status: StatusExposed, ToolName: "youtube_get_channel_statistics", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "Read YouTube channel subscriber, view, and video statistics."},
	{SDKMethod: "Client.ListChannelVideos", Status: StatusExposed, ToolName: "youtube_list_channel_videos", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List videos belonging to a YouTube channel with faithful pagination."},
	{SDKMethod: "Client.GetVideoDetailsBatch", Status: StatusExposed, ToolName: "youtube_get_video_details", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "Read details and engagement metrics for up to 50 videos by exact ID."},
	{SDKMethod: "Client.Search", Status: StatusExposed, ToolName: "youtube_search", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "Search YouTube videos, channels, or playlists with Untrusted snippets."},
	{SDKMethod: "Client.ListUserPlaylists", Status: StatusExposed, ToolName: "youtube_list_playlists", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List playlists owned by the authenticated YouTube channel."},
	{SDKMethod: "Client.GetPlaylistsByID", Status: StatusExposed, ToolName: "youtube_list_playlists", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "Fetch specific playlists by ID through youtube_list_playlists with server-side ID verification."},
	{SDKMethod: "Client.ListPlaylistItems", Status: StatusExposed, ToolName: "youtube_list_playlist_items", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List videos inside a playlist with Untrusted titles and faithful pagination."},
	{SDKMethod: "Client.ListCommentThreads", Status: StatusExposed, ToolName: "youtube_list_comments", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List top-level comment threads on a video with Untrusted author and text fields."},
	{SDKMethod: "Client.ListCommentReplies", Status: StatusExposed, ToolName: "youtube_list_comment_replies", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List replies to a top-level comment with Untrusted text fields."},
	{SDKMethod: "Client.QueryAnalytics", Status: StatusExposed, ToolName: "youtube_query_analytics", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "Query YouTube Analytics metrics and dimensions for the authenticated channel."},
	{SDKMethod: "Client.ListCaptionTracks", Status: StatusExposed, ToolName: "youtube_list_caption_tracks", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List available caption tracks for a video without downloading binary subtitle files."},
	{SDKMethod: "Client.CreatePlaylist", Status: StatusExposed, ToolName: "youtube_create_playlist", Group: GroupWrite, Permission: sdkmcp.PermissionWrite, Reason: "Create a YouTube playlist under confirmation with public visibility warning."},
	{SDKMethod: "Client.UpdatePlaylist", Status: StatusExposed, ToolName: "youtube_update_playlist", Group: GroupWrite, Permission: sdkmcp.PermissionWrite, Reason: "Update a YouTube playlist after reading and preserving unmodified fields under confirmation."},
	{SDKMethod: "Client.AddVideoToPlaylist", Status: StatusExposed, ToolName: "youtube_add_video_to_playlist", Group: GroupWrite, Permission: sdkmcp.PermissionWrite, Reason: "Add a video to a playlist showing both video and playlist names under confirmation."},
	{SDKMethod: "Client.UpdateVideo", Status: StatusExposed, ToolName: "youtube_update_video_metadata", Group: GroupWrite, Permission: sdkmcp.PermissionWrite, Reason: "Update video title, description, tags, or category under confirmation without changing privacy status."},
	{SDKMethod: "Client.UpdateVideo", Status: StatusExposed, ToolName: "youtube_set_video_privacy", Group: GroupPublish, Permission: sdkmcp.PermissionWrite, Reason: "Change video visibility/publication status in the isolated publish group under confirmation."},
	{SDKMethod: "Client.CreateComment", Status: StatusExposed, ToolName: "youtube_post_comment", Group: GroupComments, Permission: sdkmcp.PermissionWrite, Reason: "Post a public top-level comment on a video in the isolated comments group under confirmation."},
	{SDKMethod: "Client.CreateCommentReply", Status: StatusExposed, ToolName: "youtube_reply_comment", Group: GroupComments, Permission: sdkmcp.PermissionWrite, Reason: "Post a public reply to an existing comment in the isolated comments group under confirmation."},
	{SDKMethod: "Client.UpdateComment", Status: StatusExposed, ToolName: "youtube_update_comment", Group: GroupComments, Permission: sdkmcp.PermissionWrite, Reason: "Edit an existing public comment with before/after preview in the isolated comments group."},
	{SDKMethod: "Client.DeleteVideo", Status: StatusExposed, ToolName: "youtube_delete_video", Group: GroupDelete, Permission: sdkmcp.PermissionDelete, Reason: "Permanently delete a channel video in the isolated delete group under destructive confirmation."},
	{SDKMethod: "Client.DeletePlaylist", Status: StatusExposed, ToolName: "youtube_delete_playlist", Group: GroupDelete, Permission: sdkmcp.PermissionDelete, Reason: "Permanently delete a playlist in the isolated delete group under destructive confirmation."},
	{SDKMethod: "Client.DeletePlaylistItem", Status: StatusExposed, ToolName: "youtube_delete_playlist_item", Group: GroupDelete, Permission: sdkmcp.PermissionDelete, Reason: "Remove an item from a playlist in the isolated delete group under destructive confirmation."},
	{SDKMethod: "Client.DeleteComment", Status: StatusExposed, ToolName: "youtube_delete_comment", Group: GroupDelete, Permission: sdkmcp.PermissionDelete, Reason: "Permanently delete a comment (showing lost reply count) in the isolated delete group."},
	{SDKMethod: "Client.BatchGetVideoStats", Status: StatusExcluded, Reason: "Go convenience helper composing base operations already exposed directly as MCP tools."},
	{SDKMethod: "Client.BindLiveBroadcast", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.CreateAbuseReport", Status: StatusExcluded, Reason: "Spam, abuse reporting, and comment moderation actions are excluded from MCP."},
	{SDKMethod: "Client.CreateAnalyticsGroup", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.CreateAnalyticsGroupItem", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.CreateChannelSection", Status: StatusExcluded, Reason: "Advanced channel administration, memberships, and test endpoints are excluded from MCP."},
	{SDKMethod: "Client.CreateLiveBroadcast", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.CreateLiveChatBan", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.CreateLiveChatMessage", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.CreateLiveChatModerator", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.CreateLiveStream", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.CreatePlaylistImage", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.CreatePost", Status: StatusExcluded, Reason: "YouTube Posts (PILOT-ONLY API) are excluded from MCP."},
	{SDKMethod: "Client.CreateReportingJob", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.CreateTestItem", Status: StatusExcluded, Reason: "Advanced channel administration, memberships, and test endpoints are excluded from MCP."},
	{SDKMethod: "Client.CreateThirdPartyLink", Status: StatusExcluded, Reason: "Advanced channel administration, memberships, and test endpoints are excluded from MCP."},
	{SDKMethod: "Client.DeleteAnalyticsGroup", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.DeleteAnalyticsGroupItem", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.DeleteCaptionTrack", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.DeleteChannelSection", Status: StatusExcluded, Reason: "Advanced channel administration, memberships, and test endpoints are excluded from MCP."},
	{SDKMethod: "Client.DeleteLiveBroadcast", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.DeleteLiveChatBan", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.DeleteLiveChatMessage", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.DeleteLiveChatModerator", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.DeleteLiveStream", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.DeletePlaylistImage", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.DeletePost", Status: StatusExcluded, Reason: "YouTube Posts (PILOT-ONLY API) are excluded from MCP."},
	{SDKMethod: "Client.DeleteReportingJob", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.DeleteThirdPartyLink", Status: StatusExcluded, Reason: "Advanced channel administration, memberships, and test endpoints are excluded from MCP."},
	{SDKMethod: "Client.DownloadReportingMedia", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.GetChannelActivities", Status: StatusExcluded, Reason: "Auxiliary read or legacy endpoint covered by the core YouTube MCP tools or excluded from the default profile."},
	{SDKMethod: "Client.GetChannelIDByHandle", Status: StatusExcluded, Reason: "Auxiliary read or legacy endpoint covered by the core YouTube MCP tools or excluded from the default profile."},
	{SDKMethod: "Client.GetJobReport", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.GetReportingJob", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.GetVideoRating", Status: StatusExcluded, Reason: "Channel subscription and video rating mutations are excluded from MCP."},
	{SDKMethod: "Client.GetVideoTrainability", Status: StatusExcluded, Reason: "Auxiliary read or legacy endpoint covered by the core YouTube MCP tools or excluded from the default profile."},
	{SDKMethod: "Client.InsertLiveBroadcastCuepoint", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.ListAnalyticsGroupItems", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.ListAnalyticsGroups", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.ListChannelMembers", Status: StatusExcluded, Reason: "Advanced channel administration, memberships, and test endpoints are excluded from MCP."},
	{SDKMethod: "Client.ListChannelSections", Status: StatusExcluded, Reason: "Advanced channel administration, memberships, and test endpoints are excluded from MCP."},
	{SDKMethod: "Client.ListCommentThreadsLegacy", Status: StatusExcluded, Reason: "Auxiliary read or legacy endpoint covered by the core YouTube MCP tools or excluded from the default profile."},
	{SDKMethod: "Client.ListComments", Status: StatusExcluded, Reason: "Auxiliary read or legacy endpoint covered by the core YouTube MCP tools or excluded from the default profile."},
	{SDKMethod: "Client.ListI18nLanguages", Status: StatusExcluded, Reason: "Auxiliary read or legacy endpoint covered by the core YouTube MCP tools or excluded from the default profile."},
	{SDKMethod: "Client.ListI18nRegions", Status: StatusExcluded, Reason: "Auxiliary read or legacy endpoint covered by the core YouTube MCP tools or excluded from the default profile."},
	{SDKMethod: "Client.ListJobReports", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.ListLiveBroadcasts", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.ListLiveChatMessages", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.ListLiveChatModerators", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.ListLiveStreams", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.ListMembershipLevels", Status: StatusExcluded, Reason: "Advanced channel administration, memberships, and test endpoints are excluded from MCP."},
	{SDKMethod: "Client.ListMostPopularVideos", Status: StatusExcluded, Reason: "Auxiliary read or legacy endpoint covered by the core YouTube MCP tools or excluded from the default profile."},
	{SDKMethod: "Client.ListPlaylistImages", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.ListPosts", Status: StatusExcluded, Reason: "YouTube Posts (PILOT-ONLY API) are excluded from MCP."},
	{SDKMethod: "Client.ListRatedVideos", Status: StatusExcluded, Reason: "Channel subscription and video rating mutations are excluded from MCP."},
	{SDKMethod: "Client.ListReportTypes", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.ListReportingJobs", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.ListSuperChatEvents", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.ListThirdPartyLinks", Status: StatusExcluded, Reason: "Advanced channel administration, memberships, and test endpoints are excluded from MCP."},
	{SDKMethod: "Client.ListUserSubscriptions", Status: StatusExcluded, Reason: "Auxiliary read or legacy endpoint covered by the core YouTube MCP tools or excluded from the default profile."},
	{SDKMethod: "Client.ListVideoAbuseReportReasons", Status: StatusExcluded, Reason: "Spam, abuse reporting, and comment moderation actions are excluded from MCP."},
	{SDKMethod: "Client.ListVideoCategories", Status: StatusExcluded, Reason: "Auxiliary read or legacy endpoint covered by the core YouTube MCP tools or excluded from the default profile."},
	{SDKMethod: "Client.LoadCaptions", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.MarkCommentAsSpam", Status: StatusExcluded, Reason: "Spam, abuse reporting, and comment moderation actions are excluded from MCP."},
	{SDKMethod: "Client.MultipartUploadVideo", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.RateVideo", Status: StatusExcluded, Reason: "Channel subscription and video rating mutations are excluded from MCP."},
	{SDKMethod: "Client.ReplyComment", Status: StatusExcluded, Reason: "Go convenience helper composing base operations already exposed directly as MCP tools."},
	{SDKMethod: "Client.ReportVideoAbuse", Status: StatusExcluded, Reason: "Spam, abuse reporting, and comment moderation actions are excluded from MCP."},
	{SDKMethod: "Client.SetChannelWatermark", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.SetCommentModerationStatus", Status: StatusExcluded, Reason: "Spam, abuse reporting, and comment moderation actions are excluded from MCP."},
	{SDKMethod: "Client.SetThumbnail", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.StreamLiveChatMessages", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.SubscribeChannel", Status: StatusExcluded, Reason: "Channel subscription and video rating mutations are excluded from MCP."},
	{SDKMethod: "Client.TransitionLiveBroadcast", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.TransitionLiveChatMessage", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.UnsetChannelWatermark", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.UnsubscribeChannel", Status: StatusExcluded, Reason: "Auxiliary read or legacy endpoint covered by the core YouTube MCP tools or excluded from the default profile."},
	{SDKMethod: "Client.UpdateAnalyticsGroup", Status: StatusExcluded, Reason: "Bulk Reporting API jobs and Analytics group administration are excluded from MCP."},
	{SDKMethod: "Client.UpdateCaption", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.UpdateChannel", Status: StatusExcluded, Reason: "Advanced channel administration, memberships, and test endpoints are excluded from MCP."},
	{SDKMethod: "Client.UpdateChannelSection", Status: StatusExcluded, Reason: "Advanced channel administration, memberships, and test endpoints are excluded from MCP."},
	{SDKMethod: "Client.UpdateLiveBroadcast", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.UpdateLiveStream", Status: StatusExcluded, Reason: "Live broadcasts, RTMP stream keys, live chat, and Super Chat are excluded from MCP for stream security and scope."},
	{SDKMethod: "Client.UpdatePlaylistImage", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.UpdatePlaylistItem", Status: StatusExcluded, Reason: "Auxiliary read or legacy endpoint covered by the core YouTube MCP tools or excluded from the default profile."},
	{SDKMethod: "Client.UpdatePost", Status: StatusExcluded, Reason: "YouTube Posts (PILOT-ONLY API) are excluded from MCP."},
	{SDKMethod: "Client.UpdateThirdPartyLink", Status: StatusExcluded, Reason: "Advanced channel administration, memberships, and test endpoints are excluded from MCP."},
	{SDKMethod: "Client.UpdateThumbnail", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.UploadCaption", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.UploadCaptionMedia", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.UploadCaptionTrack", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.UploadChannelBanner", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.UploadPostImage", Status: StatusExcluded, Reason: "YouTube Posts (PILOT-ONLY API) are excluded from MCP."},
	{SDKMethod: "Client.UploadVideo", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.UploadVideoStream", Status: StatusExcluded, Reason: "Binary media upload, download, or visual branding asset mutation is excluded from MCP."},
	{SDKMethod: "Client.Version", Status: StatusExcluded, Reason: "Local toolkit version metadata with no remote API call."},
	{SDKMethod: "Client.VideoStats", Status: StatusExcluded, Reason: "Go convenience helper composing base operations already exposed directly as MCP tools."},
}
