package tiktokmcp

import (
	"slices"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// OperationStatus classifies whether an exported *tiktok.Client method is
// exposed as an MCP tool or intentionally excluded.
type OperationStatus string

const (
	// StatusExposed indicates the SDK method is exposed through an MCP tool.
	StatusExposed OperationStatus = "exposed"
	// StatusExcluded indicates the SDK method is intentionally not exposed via MCP.
	StatusExcluded OperationStatus = "excluded"
)

// CatalogEntry maps one exported *tiktok.Client method to its MCP status.
type CatalogEntry struct {
	// SDKMethod is the qualified SDK method name (for example, "Client.GetUserStats").
	SDKMethod string
	// Status is StatusExposed or StatusExcluded.
	Status OperationStatus
	// ToolName is the MCP tool name when Status is StatusExposed.
	ToolName string
	// Group is the tool group name when Status is StatusExposed.
	Group string
	// Permission is the required MCP permission level when Status is StatusExposed.
	Permission sdkmcp.Permission
	// Reason explains the classification, mandatory for StatusExcluded entries.
	Reason string
}

// OperationCatalog returns the exhaustive classification of all 28 exported
// methods of *tiktok.Client.
func OperationCatalog() []CatalogEntry {
	return slices.Clone(operationCatalog)
}

// operationCatalog is the canonical table backing OperationCatalog.
var operationCatalog = []CatalogEntry{
	// Default read-only profile.
	{SDKMethod: "Client.GetUserStats", Status: StatusExposed, ToolName: "tiktok_get_user_stats", Group: "default", Permission: sdkmcp.PermissionRead, Reason: "Read TikTok creator profile summary and engagement totals with Untrusted text fields."},
	{SDKMethod: "Client.QueryCreatorInfo", Status: StatusExposed, ToolName: "tiktok_query_creator_info", Group: "default", Permission: sdkmcp.PermissionRead, Reason: "Read allowed privacy levels, duration limits, and interaction flags for the creator."},
	{SDKMethod: "Client.ListVideos", Status: StatusExposed, ToolName: "tiktok_list_videos", Group: "default", Permission: sdkmcp.PermissionRead, Reason: "List public TikTok videos with explicit pagination completeness."},
	{SDKMethod: "Client.QueryVideos", Status: StatusExposed, ToolName: "tiktok_query_videos", Group: "default", Permission: sdkmcp.PermissionRead, Reason: "Query 1 to 20 TikTok videos by exact string ID with server-side ID verification."},
	{SDKMethod: "Client.RecentVideosSummary", Status: StatusExposed, ToolName: "tiktok_recent_videos_summary", Group: "default", Permission: sdkmcp.PermissionRead, Reason: "Fetch a paginated summary of recent public videos and engagement metrics."},
	{SDKMethod: "Client.FetchPublishStatus", Status: StatusExposed, ToolName: "tiktok_fetch_publish_status", Group: "default", Permission: sdkmcp.PermissionRead, Reason: "Perform a single status check for a publish_id without long-running polling."},
	{SDKMethod: "Client.GetOEmbed", Status: StatusExposed, ToolName: "tiktok_get_oembed", Group: "default", Permission: sdkmcp.PermissionRead, Reason: "Fetch public oEmbed metadata for tiktok.com URLs without fetching external links directly."},
	{SDKMethod: "Client.ListCollabInvitations", Status: StatusExposed, ToolName: "tiktok_list_collab_invitations", Group: "default", Permission: sdkmcp.PermissionRead, Reason: "List collaboration invitations capped at 100 items with Untrusted text fields."},
	{SDKMethod: "Client.ListCollabPosts", Status: StatusExposed, ToolName: "tiktok_list_collab_posts", Group: "default", Permission: sdkmcp.PermissionRead, Reason: "List collaborative posts capped at 100 items with Untrusted text fields."},
	{SDKMethod: "Client.GetCollabInvitationStatus", Status: StatusExposed, ToolName: "tiktok_get_collab_invitation_status", Group: "default", Permission: sdkmcp.PermissionRead, Reason: "Check collaboration invitation status by exact string item_id."},
	{SDKMethod: "Client.CheckCollabEligibility", Status: StatusExposed, ToolName: "tiktok_check_collab_eligibility", Group: "default", Permission: sdkmcp.PermissionRead, Reason: "Check whether the connected TikTok account is eligible for collaborations."},
	{SDKMethod: "Client.CheckCollabUsername", Status: StatusExposed, ToolName: "tiktok_check_collab_username", Group: "default", Permission: sdkmcp.PermissionRead, Reason: "Check whether a TikTok username can be invited to collaborate."},

	// Optional write group (disabled by default; requires WithWrite()).
	{SDKMethod: "Client.UploadVideo", Status: StatusExposed, ToolName: "tiktok_upload_video_draft", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Upload a video by HTTPS URL to the creator inbox as a draft (publish=false fixed) under confirmation."},
	{SDKMethod: "Client.PublishPhotos", Status: StatusExposed, ToolName: "tiktok_upload_photo_draft", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Upload 1 to 35 HTTPS photo URLs to the creator inbox as a draft (MEDIA_UPLOAD fixed) under confirmation."},
	{SDKMethod: "Client.CancelURLPull", Status: StatusExposed, ToolName: "tiktok_cancel_url_pull", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Cancel an active URL pull after inspecting current publish status under confirmation."},
	{SDKMethod: "Client.RespondToCollabInvitation", Status: StatusExposed, ToolName: "tiktok_respond_to_collab_invitation", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Accept or decline a collaboration invitation with public-link warning under confirmation."},

	// Isolated publish group (disabled by default; requires WithPublish()).
	{SDKMethod: "Client.PublishVideo", Status: StatusExposed, ToolName: "tiktok_publish_video", Group: "publish", Permission: sdkmcp.PermissionWrite, Reason: "Directly publish a video by HTTPS URL with QueryCreatorInfo privacy gate and commercial disclosure preview."},
	{SDKMethod: "Client.PublishPhotos", Status: StatusExposed, ToolName: "tiktok_publish_photo", Group: "publish", Permission: sdkmcp.PermissionWrite, Reason: "Directly publish 1 to 35 HTTPS photo URLs (DIRECT_POST) with QueryCreatorInfo privacy gate and commercial disclosure preview."},

	// Isolated destructive group (disabled by default; requires WithDestructive()).
	{SDKMethod: "Client.LeaveCollab", Status: StatusExposed, ToolName: "tiktok_leave_collaboration", Group: "destructive", Permission: sdkmcp.PermissionDelete, Reason: "Irreversibly leave an accepted collaboration (ConfirmLeave=true) under destructive confirmation."},

	// Excluded methods with objective justifications.
	{SDKMethod: "Client.Version", Status: StatusExcluded, Reason: "Local toolkit version metadata with no remote API call."},
	{SDKMethod: "Client.UploadVideoStream", Status: StatusExcluded, Reason: "Requires a local io.Reader video stream; the MCP server never reads local files from disk or streams binary media over MCP."},
	{SDKMethod: "Client.UploadVideos", Status: StatusExcluded, Reason: "Batch upload of multiple local video files; excluded from MCP to avoid bulk disk reads and multi-post side effects in one call."},
	{SDKMethod: "Client.WaitPublishStatus", Status: StatusExcluded, Reason: "Long-running polling loop with backoff; MCP assistants inspect status on demand via tiktok_fetch_publish_status."},
	{SDKMethod: "Client.PublishPhoto", Status: StatusExcluded, Reason: "Low-level raw wrapper covered by the validated Client.PublishPhotos helper (1-35 HTTPS URLs, cover_index, and QueryCreatorInfo gate)."},
	{SDKMethod: "Client.LeaveCollaboration", Status: StatusExcluded, Reason: "Low-level raw wrapper covered by Client.LeaveCollab with explicit ConfirmLeave=true."},
	{SDKMethod: "Client.AddDataRequest", Status: StatusExcluded, Reason: "Administrative personal data portability request; excluded from MCP for privacy and data-protection safety."},
	{SDKMethod: "Client.CancelDataRequest", Status: StatusExcluded, Reason: "Administrative personal data portability cancellation; excluded from MCP alongside AddDataRequest."},
	{SDKMethod: "Client.CheckDataRequest", Status: StatusExcluded, Reason: "Administrative personal data portability status; excluded from MCP alongside AddDataRequest."},
	{SDKMethod: "Client.DownloadUserData", Status: StatusExcluded, Reason: "Downloads sensitive personal account data archives (.zip); excluded from MCP for privacy and security."},
}
