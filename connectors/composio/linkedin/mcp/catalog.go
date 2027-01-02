package linkedinmcp

import (
	"slices"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// CatalogStatus classifies whether an SDK operation is exposed as an MCP tool
// or intentionally excluded.
type CatalogStatus string

const (
	// StatusExposed indicates the SDK method is exposed through an MCP tool.
	StatusExposed CatalogStatus = "exposed"
	// StatusExcluded indicates the SDK method is intentionally not exposed via MCP.
	StatusExcluded CatalogStatus = "excluded"
)

// CatalogEntry maps one exported *linkedin.Client SDK method to its MCP status.
type CatalogEntry struct {
	// SDKMethod is the qualified SDK method name (for example, "Client.GetPostContent").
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

// OperationCatalog returns the exhaustive classification of every exported API
// and helper method with context.Context on *linkedin.Client.
func OperationCatalog() []CatalogEntry {
	return slices.Clone(operationCatalog)
}

// operationCatalog is the canonical table backing OperationCatalog.
var operationCatalog = []CatalogEntry{
	// Default read-only profile.
	{SDKMethod: "Client.GetMyInfo", Status: StatusExposed, ToolName: "linkedin_get_profile", Group: "accounts", Permission: sdkmcp.PermissionRead, Reason: "Inspect the authenticated LinkedIn member profile."},
	{SDKMethod: "Client.GetCompanyInfo", Status: StatusExposed, ToolName: "linkedin_get_company_info", Group: "organizations", Permission: sdkmcp.PermissionRead, Reason: "List LinkedIn organizations and roles administered by the connected account."},
	{SDKMethod: "Client.GetNetworkSize", Status: StatusExposed, ToolName: "linkedin_get_network_size", Group: "organizations", Permission: sdkmcp.PermissionRead, Reason: "Read follower or network size count for a LinkedIn organization."},
	{SDKMethod: "Client.GetOrgPageStats", Status: StatusExposed, ToolName: "linkedin_get_org_page_stats", Group: "analytics", Permission: sdkmcp.PermissionRead, Reason: "Read Company Page view statistics for a LinkedIn organization."},
	{SDKMethod: "Client.GetShareStats", Status: StatusExposed, ToolName: "linkedin_get_share_stats", Group: "analytics", Permission: sdkmcp.PermissionRead, Reason: "Read engagement and share statistics for a LinkedIn organization or post."},
	{SDKMethod: "Client.GetPostContent", Status: StatusExposed, ToolName: "linkedin_get_post", Group: "posts", Permission: sdkmcp.PermissionRead, Reason: "Read a LinkedIn post by URN with strict URN verification and Untrusted wrapping."},
	{SDKMethod: "Client.ListReactions", Status: StatusExposed, ToolName: "linkedin_list_reactions", Group: "posts", Permission: sdkmcp.PermissionRead, Reason: "List reactions on a LinkedIn post or comment with honest pagination."},
	{SDKMethod: "Client.GetPerson", Status: StatusExposed, ToolName: "linkedin_get_person", Group: "people", Permission: sdkmcp.PermissionRead, Reason: "Read a LinkedIn member profile by person ID or URN with strict URN verification."},

	// Isolated publish group (disabled by default; requires WithPublish).
	{SDKMethod: "Client.CreatePost", Status: StatusExposed, ToolName: "linkedin_create_post", Group: GroupPublish, Permission: sdkmcp.PermissionWrite, Reason: "Publish a LinkedIn post after full human confirmation and visibility warning."},
	{SDKMethod: "Client.CreateArticleShare", Status: StatusExposed, ToolName: "linkedin_create_article_share", Group: GroupPublish, Permission: sdkmcp.PermissionWrite, Reason: "Publish a LinkedIn article/link share after full human confirmation."},
	{SDKMethod: "Client.CreateComment", Status: StatusExposed, ToolName: "linkedin_create_comment", Group: GroupPublish, Permission: sdkmcp.PermissionWrite, Reason: "Publish a LinkedIn comment on an existing post after reading the target post and confirming."},

	// Isolated permanent_delete group (disabled by default; requires WithPermanentDelete).
	{SDKMethod: "Client.DeletePost", Status: StatusExposed, ToolName: "linkedin_delete_post", Group: GroupPermanentDelete, Permission: sdkmcp.PermissionDelete, Reason: "Permanently delete a LinkedIn post after reading and previewing its full content."},
	{SDKMethod: "Client.DeleteComment", Status: StatusExposed, ToolName: "linkedin_delete_comment", Group: GroupPermanentDelete, Permission: sdkmcp.PermissionDelete, Reason: "Permanently delete a LinkedIn comment after reading the real comment text from LinkedIn."},

	// Excluded: binary uploads, presigned URLs, and composite binary publish helpers.
	{SDKMethod: "Client.InitializeDocumentUpload", Status: StatusExcluded, Reason: "Presigned binary upload initialization is excluded from MCP to avoid arbitrary file uploads and signed URL handling."},
	{SDKMethod: "Client.InitializeImageUpload", Status: StatusExcluded, Reason: "Presigned binary upload initialization is excluded from MCP to avoid arbitrary file uploads and signed URL handling."},
	{SDKMethod: "Client.RegisterImageUpload", Status: StatusExcluded, Reason: "Legacy presigned binary image upload registration is excluded from MCP."},
	{SDKMethod: "Client.UploadDocument", Status: StatusExcluded, Reason: "Binary document upload transfers raw bytes to presigned URLs and is excluded from MCP."},
	{SDKMethod: "Client.UploadImage", Status: StatusExcluded, Reason: "Binary image upload transfers raw bytes to presigned URLs and is excluded from MCP."},
	{SDKMethod: "Client.UploadVideo", Status: StatusExcluded, Reason: "Binary video upload transfers raw bytes to presigned URLs and is excluded from MCP."},
	{SDKMethod: "Client.CreateVideoPost", Status: StatusExcluded, Reason: "Video post publishing depends on pre-uploaded binary video assets and is excluded from MCP."},
	{SDKMethod: "Client.PublishImagePost", Status: StatusExcluded, Reason: "Composite binary image upload and publish helper is excluded from MCP."},
	{SDKMethod: "Client.PublishVideoPost", Status: StatusExcluded, Reason: "Composite binary video upload and publish helper is excluded from MCP."},
	{SDKMethod: "Client.UploadDocumentAndWait", Status: StatusExcluded, Reason: "Composite binary document upload and polling helper is excluded from MCP."},
	{SDKMethod: "Client.GetDocument", Status: StatusExcluded, Reason: "Document asset retrieval exposes presigned download URLs and is excluded from MCP."},
	{SDKMethod: "Client.GetImage", Status: StatusExcluded, Reason: "Image asset retrieval exposes presigned download URLs and is excluded from MCP."},
	{SDKMethod: "Client.GetImages", Status: StatusExcluded, Reason: "Batch image asset retrieval exposes presigned download URLs and is excluded from MCP."},
	{SDKMethod: "Client.GetVideos", Status: StatusExcluded, Reason: "Batch video asset retrieval exposes presigned download URLs and is excluded from MCP."},

	// Excluded: redundant legacy deletions.
	{SDKMethod: "Client.DeleteSharePost", Status: StatusExcluded, Reason: "Legacy v2 share deletion is superseded by linkedin_delete_post (DeletePost)."},
	{SDKMethod: "Client.DeleteUGCPost", Status: StatusExcluded, Reason: "Legacy UGC post deletion is superseded by linkedin_delete_post (DeletePost)."},

	// Excluded: ad targeting and campaign audience estimation.
	{SDKMethod: "Client.GetAdTargetingFacets", Status: StatusExcluded, Reason: "Paid LinkedIn Ads targeting metadata is outside conversational profile and page MCP workflows."},
	{SDKMethod: "Client.GetAudienceCounts", Status: StatusExcluded, Reason: "Paid LinkedIn Ads audience estimation is outside conversational profile and page MCP workflows."},
	{SDKMethod: "Client.SearchAdTargetingEntities", Status: StatusExcluded, Reason: "Paid LinkedIn Ads targeting search is outside conversational profile and page MCP workflows."},

	// Excluded: group schema metadata and redundant identity helper.
	{SDKMethod: "Client.GetGroupDefinition", Status: StatusExcluded, Reason: "Internal LinkedIn group schema definition metadata is outside assistant workflows."},
	{SDKMethod: "Client.WhoAmI", Status: StatusExcluded, Reason: "Redundant with GetMyInfo exposed by linkedin_get_profile."},
}
