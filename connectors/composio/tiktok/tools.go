package tiktok

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Tiktok toolkit.
const (
	// SlugAddDataRequest is the Composio tool slug for Add data request.
	SlugAddDataRequest = "TIKTOK_ADD_DATA_REQUEST"
	// SlugCancelDataRequest is the Composio tool slug for Cancel data request.
	SlugCancelDataRequest = "TIKTOK_CANCEL_DATA_REQUEST"
	// SlugCancelURLPull is the Composio tool slug for Cancel URL pull.
	SlugCancelURLPull = "TIKTOK_CANCEL_URL_PULL"
	// SlugCheckCollabEligibility is the Composio tool slug for Check collab eligibility.
	SlugCheckCollabEligibility = "TIKTOK_CHECK_COLLAB_ELIGIBILITY"
	// SlugCheckCollabUsername is the Composio tool slug for Check collab username.
	SlugCheckCollabUsername = "TIKTOK_CHECK_COLLAB_USERNAME"
	// SlugCheckDataRequest is the Composio tool slug for Check data request.
	SlugCheckDataRequest = "TIKTOK_CHECK_DATA_REQUEST"
	// SlugDownloadUserData is the Composio tool slug for Download user data.
	SlugDownloadUserData = "TIKTOK_DOWNLOAD_USER_DATA"
	// SlugFetchPublishStatus is the Composio tool slug for Fetch publish status.
	SlugFetchPublishStatus = "TIKTOK_FETCH_PUBLISH_STATUS"
	// SlugGetCollabInvitationStatus is the Composio tool slug for Get collab invitation status.
	SlugGetCollabInvitationStatus = "TIKTOK_GET_COLLAB_INVITATION_STATUS"
	// SlugGetOEmbed is the Composio tool slug for Get oEmbed.
	SlugGetOEmbed = "TIKTOK_GET_OEMBED"
	// SlugGetUserStats is the Composio tool slug for Get user stats.
	SlugGetUserStats = "TIKTOK_GET_USER_STATS"
	// SlugLeaveCollaboration is the Composio tool slug for Leave collaboration.
	SlugLeaveCollaboration = "TIKTOK_LEAVE_COLLABORATION"
	// SlugListCollabInvitations is the Composio tool slug for List collaboration invitations.
	SlugListCollabInvitations = "TIKTOK_LIST_COLLAB_INVITATIONS"
	// SlugListCollabPosts is the Composio tool slug for List collaboration posts.
	SlugListCollabPosts = "TIKTOK_LIST_COLLAB_POSTS"
	// SlugListVideos is the Composio tool slug for List videos.
	SlugListVideos = "TIKTOK_LIST_VIDEOS"
	// SlugPublishPhoto is the Composio tool slug for Post photo.
	SlugPublishPhoto = "TIKTOK_POST_PHOTO"
	// SlugPublishVideo is the Composio tool slug for Publish video.
	SlugPublishVideo = "TIKTOK_PUBLISH_VIDEO"
	// SlugQueryCreatorInfo is the Composio tool slug for Query creator info.
	SlugQueryCreatorInfo = "TIKTOK_QUERY_CREATOR_INFO"
	// SlugQueryVideos is the Composio tool slug for Query videos.
	SlugQueryVideos = "TIKTOK_QUERY_VIDEOS"
	// SlugRespondToCollabInvitation is the Composio tool slug for Respond to collab invitation.
	SlugRespondToCollabInvitation = "TIKTOK_RESPOND_TO_COLLAB_INVITATION"
	// SlugUploadVideo is the Composio tool slug for Upload video.
	SlugUploadVideo = "TIKTOK_UPLOAD_VIDEO"
	// SlugUploadVideos is the Composio tool slug for Upload videos (batch).
	SlugUploadVideos = "TIKTOK_UPLOAD_VIDEOS"
)

// AddDataRequestParams holds input parameters for [Client.AddDataRequest] (TIKTOK_ADD_DATA_REQUEST).
type AddDataRequestParams struct {
	// Fields: Requested response fields; request_id is the only supported field.
	Fields string `json:"fields,omitzero"`
	// DataFormat: Format of the individual files in the data download.
	DataFormat string `json:"data_format"`
	// CategorySelectionList: Data categories to export.
	CategorySelectionList []string `json:"category_selection_list"`
}

// AddDataRequest executes TIKTOK_ADD_DATA_REQUEST (Add data request).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddDataRequest(ctx context.Context, in AddDataRequestParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DataFormat) == "" {
		return ToolResult{}, nil, errors.New("tiktok: data_format is required")
	}
	if in.CategorySelectionList == nil {
		return ToolResult{}, nil, errors.New("tiktok: category_selection_list is required")
	}
	return c.execute(ctx, SlugAddDataRequest, in)
}

// CancelDataRequestParams holds input parameters for [Client.CancelDataRequest] (TIKTOK_CANCEL_DATA_REQUEST).
type CancelDataRequestParams struct {
	// RequestID: ID returned by Add Data Request, represented as an exact decimal string.
	RequestID string `json:"request_id"`
}

// CancelDataRequest executes TIKTOK_CANCEL_DATA_REQUEST (Cancel data request).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CancelDataRequest(ctx context.Context, in CancelDataRequestParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RequestID) == "" {
		return ToolResult{}, nil, errors.New("tiktok: request_id is required")
	}
	return c.execute(ctx, SlugCancelDataRequest, in)
}

// CancelURLPullParams holds input parameters for [Client.CancelURLPull] (TIKTOK_CANCEL_URL_PULL).
type CancelURLPullParams struct {
	// PublishID: The publish_id returned when initializing the post or upload with PULL_FROM_URL.
	PublishID string `json:"publish_id"`
}

// CancelURLPull executes TIKTOK_CANCEL_URL_PULL (Cancel URL pull).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CancelURLPull(ctx context.Context, in CancelURLPullParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PublishID) == "" {
		return ToolResult{}, nil, errors.New("tiktok: publish_id is required")
	}
	return c.execute(ctx, SlugCancelURLPull, in)
}

// CheckCollabEligibilityParams holds input parameters for [Client.CheckCollabEligibility] (TIKTOK_CHECK_COLLAB_ELIGIBILITY).
type CheckCollabEligibilityParams struct {
}

// CheckCollabEligibility executes TIKTOK_CHECK_COLLAB_ELIGIBILITY (Check collab eligibility).
func (c *Client) CheckCollabEligibility(ctx context.Context, in CheckCollabEligibilityParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCheckCollabEligibility, in)
}

// CheckCollabUsernameParams holds input parameters for [Client.CheckCollabUsername] (TIKTOK_CHECK_COLLAB_USERNAME).
type CheckCollabUsernameParams struct {
	// CreatorUsername: TikTok username without the @ prefix, not the display name.
	CreatorUsername string `json:"creator_username"`
}

// CheckCollabUsername executes TIKTOK_CHECK_COLLAB_USERNAME (Check collab username).
func (c *Client) CheckCollabUsername(ctx context.Context, in CheckCollabUsernameParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CreatorUsername) == "" {
		return ToolResult{}, nil, errors.New("tiktok: creator_username is required")
	}
	return c.execute(ctx, SlugCheckCollabUsername, in)
}

// CheckDataRequestParams holds input parameters for [Client.CheckDataRequest] (TIKTOK_CHECK_DATA_REQUEST).
type CheckDataRequestParams struct {
	// Fields: Required comma-separated response fields: request_id, apply_time, collect_time, status, data_format, category_selection_list.
	Fields string `json:"fields"`
	// RequestID: Unique int64 ID of the data download request, obtained from Add Data Request.
	RequestID string `json:"request_id"`
}

// CheckDataRequest executes TIKTOK_CHECK_DATA_REQUEST (Check data request).
func (c *Client) CheckDataRequest(ctx context.Context, in CheckDataRequestParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Fields) == "" {
		return ToolResult{}, nil, errors.New("tiktok: fields is required")
	}
	if strings.TrimSpace(in.RequestID) == "" {
		return ToolResult{}, nil, errors.New("tiktok: request_id is required")
	}
	return c.execute(ctx, SlugCheckDataRequest, in)
}

// DownloadUserDataParams holds input parameters for [Client.DownloadUserData] (TIKTOK_DOWNLOAD_USER_DATA).
type DownloadUserDataParams struct {
	// RequestID: Int64 request ID returned by Add Data Request.
	RequestID string `json:"request_id"`
}

// DownloadUserData executes TIKTOK_DOWNLOAD_USER_DATA (Download user data).
func (c *Client) DownloadUserData(ctx context.Context, in DownloadUserDataParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RequestID) == "" {
		return ToolResult{}, nil, errors.New("tiktok: request_id is required")
	}
	return c.execute(ctx, SlugDownloadUserData, in)
}

// FetchPublishStatusParams holds input parameters for [Client.FetchPublishStatus] (TIKTOK_FETCH_PUBLISH_STATUS).
type FetchPublishStatusParams struct {
	// PublishID: The unique identifier (max 64 characters) returned from a video upload or photo post initialization.
	PublishID string `json:"publish_id"`
}

// FetchPublishStatus executes TIKTOK_FETCH_PUBLISH_STATUS (Fetch publish status).
func (c *Client) FetchPublishStatus(ctx context.Context, in FetchPublishStatusParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PublishID) == "" {
		return ToolResult{}, nil, errors.New("tiktok: publish_id is required")
	}
	return c.execute(ctx, SlugFetchPublishStatus, in)
}

// GetCollabInvitationStatusParams holds input parameters for [Client.GetCollabInvitationStatus] (TIKTOK_GET_COLLAB_INVITATION_STATUS).
type GetCollabInvitationStatusParams struct {
	// ItemID: Positive video ID (int64), supplied as an exact decimal string.
	ItemID string `json:"item_id"`
}

// GetCollabInvitationStatus executes TIKTOK_GET_COLLAB_INVITATION_STATUS (Get collab invitation status).
func (c *Client) GetCollabInvitationStatus(ctx context.Context, in GetCollabInvitationStatusParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ItemID) == "" {
		return ToolResult{}, nil, errors.New("tiktok: item_id is required")
	}
	return c.execute(ctx, SlugGetCollabInvitationStatus, in)
}

// GetOEmbedParams holds input parameters for [Client.GetOEmbed] (TIKTOK_GET_OEMBED).
type GetOEmbedParams struct {
	// URL: Public TikTok video or creator profile URL, such as https://www.tiktok.com/@scout2015/video/6718335390845095173 or...
	URL string `json:"url"`
}

// GetOEmbed executes TIKTOK_GET_OEMBED (Get oEmbed).
func (c *Client) GetOEmbed(ctx context.Context, in GetOEmbedParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.URL) == "" {
		return ToolResult{}, nil, errors.New("tiktok: url is required")
	}
	return c.execute(ctx, SlugGetOEmbed, in)
}

// GetUserStatsParams holds input parameters for [Client.GetUserStats] (TIKTOK_GET_USER_STATS).
type GetUserStatsParams struct {
	// Fields: List of fields to retrieve.
	Fields []string `json:"fields,omitzero"`
}

// GetUserStats executes TIKTOK_GET_USER_STATS (Get user stats).
func (c *Client) GetUserStats(ctx context.Context, in GetUserStatsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetUserStats, in)
}

// LeaveCollaborationParams holds input parameters for [Client.LeaveCollaboration] (TIKTOK_LEAVE_COLLABORATION).
type LeaveCollaborationParams struct {
	// ItemID: Positive post ID (int64) of a collaboration the authorized creator has accepted.
	ItemID string `json:"item_id"`
}

// LeaveCollaboration executes TIKTOK_LEAVE_COLLABORATION (Leave collaboration).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) LeaveCollaboration(ctx context.Context, in LeaveCollaborationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ItemID) == "" {
		return ToolResult{}, nil, errors.New("tiktok: item_id is required")
	}
	return c.execute(ctx, SlugLeaveCollaboration, in)
}

// ListCollabInvitationsParams holds input parameters for [Client.ListCollabInvitations] (TIKTOK_LIST_COLLAB_INVITATIONS).
type ListCollabInvitationsParams struct {
}

// ListCollabInvitations executes TIKTOK_LIST_COLLAB_INVITATIONS (List collaboration invitations).
func (c *Client) ListCollabInvitations(ctx context.Context, in ListCollabInvitationsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListCollabInvitations, in)
}

// ListCollabPostsParams holds input parameters for [Client.ListCollabPosts] (TIKTOK_LIST_COLLAB_POSTS).
type ListCollabPostsParams struct {
}

// ListCollabPosts executes TIKTOK_LIST_COLLAB_POSTS (List collaboration posts).
func (c *Client) ListCollabPosts(ctx context.Context, in ListCollabPostsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListCollabPosts, in)
}

// ListVideosParams holds input parameters for [Client.ListVideos] (TIKTOK_LIST_VIDEOS).
type ListVideosParams struct {
	// Cursor: Pagination cursor (UTC Unix timestamp in milliseconds) returned from previous call's response.
	Cursor *int64 `json:"cursor,omitzero"`
	// MaxCount: Maximum number of videos to retrieve per page.
	MaxCount *int64 `json:"max_count,omitzero"`
}

// ListVideos executes TIKTOK_LIST_VIDEOS (List videos).
func (c *Client) ListVideos(ctx context.Context, in ListVideosParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListVideos, in)
}

// PublishPhotoParams holds input parameters for [Client.PublishPhoto] (TIKTOK_POST_PHOTO).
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

// PublishPhoto executes TIKTOK_POST_PHOTO (Post photo).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) PublishPhoto(ctx context.Context, in PublishPhotoParams) (ToolResult, *composio.Response, error) {
	if in.PhotoImages == nil {
		return ToolResult{}, nil, errors.New("tiktok: photo_images is required")
	}
	return c.execute(ctx, SlugPublishPhoto, in)
}

// PublishVideoParams holds input parameters for [Client.PublishVideo] (TIKTOK_PUBLISH_VIDEO).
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

// PublishVideo executes TIKTOK_PUBLISH_VIDEO (Publish video).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) PublishVideo(ctx context.Context, in PublishVideoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoURL) == "" {
		return ToolResult{}, nil, errors.New("tiktok: video_url is required")
	}
	if strings.TrimSpace(in.PrivacyLevel) == "" {
		return ToolResult{}, nil, errors.New("tiktok: privacy_level is required")
	}
	return c.execute(ctx, SlugPublishVideo, in)
}

// QueryCreatorInfoParams holds input parameters for [Client.QueryCreatorInfo] (TIKTOK_QUERY_CREATOR_INFO).
type QueryCreatorInfoParams struct {
}

// QueryCreatorInfo executes TIKTOK_QUERY_CREATOR_INFO (Query creator info).
func (c *Client) QueryCreatorInfo(ctx context.Context, in QueryCreatorInfoParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugQueryCreatorInfo, in)
}

// QueryVideosParams holds input parameters for [Client.QueryVideos] (TIKTOK_QUERY_VIDEOS).
type QueryVideosParams struct {
	// VideoIDs: List of TikTok video IDs to fetch metadata for (1-20 per request).
	VideoIDs []string `json:"video_ids"`
}

// QueryVideos executes TIKTOK_QUERY_VIDEOS (Query videos).
func (c *Client) QueryVideos(ctx context.Context, in QueryVideosParams) (ToolResult, *composio.Response, error) {
	if in.VideoIDs == nil {
		return ToolResult{}, nil, errors.New("tiktok: video_ids is required")
	}
	return c.execute(ctx, SlugQueryVideos, in)
}

// RespondToCollabInvitationParams holds input parameters for [Client.RespondToCollabInvitation] (TIKTOK_RESPOND_TO_COLLAB_INVITATION).
type RespondToCollabInvitationParams struct {
	// ItemID: Positive post ID from the selected invitation (int64), exposed as an exact decimal string.
	ItemID string `json:"item_id"`
	// InvitationDecision: The invited creator's explicit choice: integer 0 to accept or 1 to decline.
	InvitationDecision int64 `json:"invitation_decision"`
}

// RespondToCollabInvitation executes TIKTOK_RESPOND_TO_COLLAB_INVITATION (Respond to collab invitation).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RespondToCollabInvitation(ctx context.Context, in RespondToCollabInvitationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ItemID) == "" {
		return ToolResult{}, nil, errors.New("tiktok: item_id is required")
	}
	return c.execute(ctx, SlugRespondToCollabInvitation, in)
}

// UploadVideoParams holds input parameters for [Client.UploadVideo] (TIKTOK_UPLOAD_VIDEO).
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

// UploadVideo executes TIKTOK_UPLOAD_VIDEO (Upload video).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) UploadVideo(ctx context.Context, in UploadVideoParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.FileToUpload); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("tiktok: file_to_upload is required")
	}
	return c.execute(ctx, SlugUploadVideo, in)
}

// UploadVideosParams holds input parameters for [Client.UploadVideos] (TIKTOK_UPLOAD_VIDEOS).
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

// UploadVideos executes TIKTOK_UPLOAD_VIDEOS (Upload videos (batch)).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) UploadVideos(ctx context.Context, in UploadVideosParams) (ToolResult, *composio.Response, error) {
	if len(in.FilesToUpload) == 0 {
		return ToolResult{}, nil, errors.New("tiktok: files_to_upload is required")
	}
	return c.execute(ctx, SlugUploadVideos, in)
}
