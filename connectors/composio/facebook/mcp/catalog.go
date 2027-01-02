package facebookmcp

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

// CatalogEntry maps one exported *facebook.Client SDK method to its MCP status.
type CatalogEntry struct {
	// SDKMethod is the qualified SDK method name (for example, "Client.GetPagePosts").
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
// and helper method on *facebook.Client.
func OperationCatalog() []CatalogEntry {
	return slices.Clone(operationCatalog)
}

// operationCatalog is the canonical table backing OperationCatalog.
var operationCatalog = []CatalogEntry{
	// Default read-only profile.
	{SDKMethod: "Client.GetCurrentUser", Status: StatusExposed, ToolName: "facebook_get_current_user", Group: "accounts", Permission: sdkmcp.PermissionRead, Reason: "Inspect connected Facebook user profile."},
	{SDKMethod: "Client.ListPages", Status: StatusExposed, ToolName: "facebook_list_pages", Group: "pages", Permission: sdkmcp.PermissionRead, Reason: "List managed Facebook Pages without exposing Page access tokens."},
	{SDKMethod: "Client.ListManagedPages", Status: StatusExposed, ToolName: "facebook_list_pages", Group: "pages", Permission: sdkmcp.PermissionRead, Reason: "Underlying managed Pages query invoked by facebook_list_pages."},
	{SDKMethod: "Client.GetPageDetails", Status: StatusExposed, ToolName: "facebook_get_page_details", Group: "pages", Permission: sdkmcp.PermissionRead, Reason: "Inspect metadata of a specific managed Facebook Page."},
	{SDKMethod: "Client.GetPagePosts", Status: StatusExposed, ToolName: "facebook_list_page_posts", Group: "posts", Permission: sdkmcp.PermissionRead, Reason: "List recent published posts of a Facebook Page."},
	{SDKMethod: "Client.GetPost", Status: StatusExposed, ToolName: "facebook_get_post", Group: "posts", Permission: sdkmcp.PermissionRead, Reason: "Read one Facebook Page post by ID with strict ID verification."},
	{SDKMethod: "Client.GetScheduledPosts", Status: StatusExposed, ToolName: "facebook_list_scheduled_posts", Group: "posts", Permission: sdkmcp.PermissionRead, Reason: "List upcoming scheduled posts of a Facebook Page."},
	{SDKMethod: "Client.GetComments", Status: StatusExposed, ToolName: "facebook_list_comments", Group: "comments", Permission: sdkmcp.PermissionRead, Reason: "List public comments on a post or parent comment."},
	{SDKMethod: "Client.GetPageInsights", Status: StatusExposed, ToolName: "facebook_get_page_insights", Group: "insights", Permission: sdkmcp.PermissionRead, Reason: "Read aggregated Facebook Page performance metrics."},
	{SDKMethod: "Client.PageMetricsSummary", Status: StatusExposed, ToolName: "facebook_get_page_insights", Group: "insights", Permission: sdkmcp.PermissionRead, Reason: "Page metrics summary covered by facebook_get_page_insights and facebook_get_post_insights."},
	{SDKMethod: "Client.GetPostInsights", Status: StatusExposed, ToolName: "facebook_get_post_insights", Group: "insights", Permission: sdkmcp.PermissionRead, Reason: "Read aggregated performance metrics for one post."},
	{SDKMethod: "Client.GetPageConversations", Status: StatusExposed, ToolName: "facebook_list_conversations", Group: "messenger_read", Permission: sdkmcp.PermissionRead, Reason: "List recent Messenger inbox conversations for a Facebook Page."},
	{SDKMethod: "Client.GetConversationMessages", Status: StatusExposed, ToolName: "facebook_get_conversation_messages", Group: "messenger_read", Permission: sdkmcp.PermissionRead, Reason: "Read messages in one Page Messenger conversation."},

	// Optional standard write group (confirmation required).
	{SDKMethod: "Client.UpdatePost", Status: StatusExposed, ToolName: "facebook_update_post", Group: GroupWrite, Permission: sdkmcp.PermissionWrite, Reason: "Edit an existing Page post with before/after confirmation."},
	{SDKMethod: "Client.ReschedulePost", Status: StatusExposed, ToolName: "facebook_reschedule_post", Group: GroupWrite, Permission: sdkmcp.PermissionWrite, Reason: "Reschedule a scheduled Page post within Meta's scheduling window."},
	{SDKMethod: "Client.RescheduleScheduledPost", Status: StatusExposed, ToolName: "facebook_reschedule_post", Group: GroupWrite, Permission: sdkmcp.PermissionWrite, Reason: "Helper delegating to FACEBOOK_RESCHEDULE_POST via facebook_reschedule_post."},
	{SDKMethod: "Client.CreateComment", Status: StatusExposed, ToolName: "facebook_create_comment", Group: GroupWrite, Permission: sdkmcp.PermissionWrite, Reason: "Create a public comment or reply with human confirmation."},
	{SDKMethod: "Client.ReplyComment", Status: StatusExposed, ToolName: "facebook_create_comment", Group: GroupWrite, Permission: sdkmcp.PermissionWrite, Reason: "Helper delegating to FACEBOOK_CREATE_COMMENT via facebook_create_comment."},
	{SDKMethod: "Client.UpdateComment", Status: StatusExposed, ToolName: "facebook_update_comment", Group: GroupWrite, Permission: sdkmcp.PermissionWrite, Reason: "Edit or hide/unhide a comment with before/after confirmation."},
	{SDKMethod: "Client.GetComment", Status: StatusExposed, ToolName: "facebook_update_comment", Group: GroupWrite, Permission: sdkmcp.PermissionWrite, Reason: "Reads current comment content and author during update and delete previews."},

	// Isolated publish group (disabled by default; requires WithPublish).
	{SDKMethod: "Client.CreatePost", Status: StatusExposed, ToolName: "facebook_publish_post", Group: GroupPublish, Permission: sdkmcp.PermissionWrite, Reason: "Publish a public Page post after explicit confirmation."},
	{SDKMethod: "Client.PublishPost", Status: StatusExposed, ToolName: "facebook_publish_post", Group: GroupPublish, Permission: sdkmcp.PermissionWrite, Reason: "Helper delegating to FACEBOOK_CREATE_POST via facebook_publish_post."},
	{SDKMethod: "Client.CreatePhotoPost", Status: StatusExposed, ToolName: "facebook_publish_photo_post", Group: GroupPublish, Permission: sdkmcp.PermissionWrite, Reason: "Publish a public photo post from an https:// URL after confirmation."},
	{SDKMethod: "Client.PublishScheduledPost", Status: StatusExposed, ToolName: "facebook_publish_scheduled_post", Group: GroupPublish, Permission: sdkmcp.PermissionWrite, Reason: "Schedule a public Page post for future publication after confirmation."},

	// Isolated messenger group (disabled by default; requires WithMessenger).
	{SDKMethod: "Client.SendMessage", Status: StatusExposed, ToolName: "facebook_send_message", Group: GroupMessenger, Permission: sdkmcp.PermissionWrite, Reason: "Send a private Messenger message to an external person after confirmation."},
	{SDKMethod: "Client.SendMessenger", Status: StatusExposed, ToolName: "facebook_send_message", Group: GroupMessenger, Permission: sdkmcp.PermissionWrite, Reason: "Helper delegating to FACEBOOK_SEND_MESSAGE via facebook_send_message."},

	// Isolated delete group (disabled by default; requires WithDelete).
	{SDKMethod: "Client.DeletePost", Status: StatusExposed, ToolName: "facebook_delete_post", Group: GroupDelete, Permission: sdkmcp.PermissionDelete, Reason: "Permanently delete a Page post showing lost content and comment counts."},
	{SDKMethod: "Client.DeleteComment", Status: StatusExposed, ToolName: "facebook_delete_comment", Group: GroupDelete, Permission: sdkmcp.PermissionDelete, Reason: "Permanently delete a comment showing lost content and reply counts."},

	// Excluded: Meta Ads and ad accounts (dedicated meta-ads-composio-sdk-go package; financial spend).
	{SDKMethod: "Client.CreateAd", Status: StatusExcluded, Reason: "Paid Meta Ads campaign creation involves financial spend and belongs to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.CreateAdCreative", Status: StatusExcluded, Reason: "Meta Ads creative administration belongs to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.CreateAdSet", Status: StatusExcluded, Reason: "Paid Meta Ads budget and targeting creation belongs to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.GenerateAdPreview", Status: StatusExcluded, Reason: "Meta Ads preview generation belongs to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.GetAdAccountDeliveryEstimate", Status: StatusExcluded, Reason: "Meta Ads delivery estimates belong to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.GetAdInsights", Status: StatusExcluded, Reason: "Meta Ads campaign insights belong to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.GetAdSetDeliveryEstimate", Status: StatusExcluded, Reason: "Meta Ads delivery estimates belong to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.ListAdAccountCampaigns", Status: StatusExcluded, Reason: "Meta Ads campaign listing belongs to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.ListAdAccounts", Status: StatusExcluded, Reason: "Meta Ads account listing belongs to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.ListAds", Status: StatusExcluded, Reason: "Meta Ads listing belongs to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.ListAssignedAdAccounts", Status: StatusExcluded, Reason: "Meta Ads account assignment belongs to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.ListBusinessAdAccounts", Status: StatusExcluded, Reason: "Meta Ads business accounts belong to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.ListOwnedAdAccounts", Status: StatusExcluded, Reason: "Meta Ads owned accounts belong to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.ListPageAdsPosts", Status: StatusExcluded, Reason: "Meta Ads dark posts belong to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.SearchAdTargetingOptions", Status: StatusExcluded, Reason: "Meta Ads audience targeting search belongs to meta-ads-composio-sdk-go."},
	{SDKMethod: "Client.SearchGeographicTargetingLocations", Status: StatusExcluded, Reason: "Meta Ads geographic targeting search belongs to meta-ads-composio-sdk-go."},

	// Excluded: Page administration, roles, agencies, apps, settings, and user blocking.
	{SDKMethod: "Client.AddPageLocation", Status: StatusExcluded, Reason: "Physical location hierarchy administration is outside conversational Page workflows."},
	{SDKMethod: "Client.AssignPageAgency", Status: StatusExcluded, Reason: "Granting agency access alters Page governance and security boundaries."},
	{SDKMethod: "Client.AssignPageTask", Status: StatusExcluded, Reason: "Assigning Page administrative tasks alters access control permissions."},
	{SDKMethod: "Client.BlockPageUsers", Status: StatusExcluded, Reason: "Blocking Page users is a moderation enforcement action excluded from automated assistant tools."},
	{SDKMethod: "Client.CreateBusiness", Status: StatusExcluded, Reason: "Creating Meta Business Manager entities is corporate administration outside assistant scope."},
	{SDKMethod: "Client.GetPageConfiguration", Status: StatusExcluded, Reason: "Low-level Page configuration inspection is outside routine Page content workflows."},
	{SDKMethod: "Client.GetPageRoles", Status: StatusExcluded, Reason: "Enumerating Page administrators and roles is excluded to avoid permission reconnaissance."},
	{SDKMethod: "Client.GetPageShopSetupStatus", Status: StatusExcluded, Reason: "Commerce shop setup diagnostics are outside routine Page workflows."},
	{SDKMethod: "Client.ListBusinesses", Status: StatusExcluded, Reason: "Business Manager portfolio listing is administrative and outside Page content workflows."},
	{SDKMethod: "Client.ListClientPages", Status: StatusExcluded, Reason: "Agency client Page portfolio listing is Business Manager administration."},
	{SDKMethod: "Client.ListGlobalBrandChildPages", Status: StatusExcluded, Reason: "Global Brand hierarchy administration is outside routine Page workflows."},
	{SDKMethod: "Client.ListOwnedPages", Status: StatusExcluded, Reason: "Business-owned Page portfolio listing is Business Manager administration; use facebook_list_pages."},
	{SDKMethod: "Client.ListPageAgencies", Status: StatusExcluded, Reason: "Enumerating connected agencies is administrative access governance."},
	{SDKMethod: "Client.ListPageAssignedUsers", Status: StatusExcluded, Reason: "Enumerating assigned Business Manager users is administrative access governance."},
	{SDKMethod: "Client.ListPageBlockedUsers", Status: StatusExcluded, Reason: "Blocked user lists are moderation administration outside routine Page inspection."},
	{SDKMethod: "Client.ListPageLocations", Status: StatusExcluded, Reason: "Physical location listing is outside routine Page content workflows."},
	{SDKMethod: "Client.ListPageSubscribedApps", Status: StatusExcluded, Reason: "Webhook app subscription listing is developer integration administration."},
	{SDKMethod: "Client.ListPermissions", Status: StatusExcluded, Reason: "OAuth permission introspection is developer diagnostics outside assistant workflows."},
	{SDKMethod: "Client.RemovePageLocation", Status: StatusExcluded, Reason: "Removing physical Page locations is administrative hierarchy management."},
	{SDKMethod: "Client.RemovePageTask", Status: StatusExcluded, Reason: "Revoking Page tasks alters access control permissions."},
	{SDKMethod: "Client.SetPageProfilePicture", Status: StatusExcluded, Reason: "Changing Page brand identity imagery requires direct Page administration."},
	{SDKMethod: "Client.SubscribePageApp", Status: StatusExcluded, Reason: "Subscribing webhook apps alters backend integration routing and security."},
	{SDKMethod: "Client.UnblockPageUser", Status: StatusExcluded, Reason: "Unblocking Page users is a moderation enforcement action excluded from assistants."},
	{SDKMethod: "Client.UpdatePageConfiguration", Status: StatusExcluded, Reason: "Modifying Page configuration affects global Page behavior and belongs in Meta Business Suite."},
	{SDKMethod: "Client.UpdatePageSettings", Status: StatusExcluded, Reason: "Modifying Page settings alters visibility and moderation policy globally."},

	// Excluded: Binary uploads, resumable transfers, and rich media formats (Reels, Stories, Live, Canvas).
	{SDKMethod: "Client.CreateMultiPhotoPost", Status: StatusExcluded, Reason: "Multi-photo carousel orchestration depends on pre-uploaded unpublished media IDs outside assistant scope."},
	{SDKMethod: "Client.CreatePageCanvas", Status: StatusExcluded, Reason: "Instant Experience Canvas authoring requires rich layout builders outside text MCP tools."},
	{SDKMethod: "Client.CreatePageCanvasElement", Status: StatusExcluded, Reason: "Instant Experience Canvas elements belong to dedicated visual editors."},
	{SDKMethod: "Client.CreatePageImageCopyright", Status: StatusExcluded, Reason: "Rights Manager copyright claims carry legal consequences outside assistant scope."},
	{SDKMethod: "Client.CreatePageLeadForm", Status: StatusExcluded, Reason: "Leadgen form creation involves privacy policy and legal data collection terms."},
	{SDKMethod: "Client.CreatePageLiveVideo", Status: StatusExcluded, Reason: "Live video broadcast sessions require real-time streaming encoders outside MCP."},
	{SDKMethod: "Client.CreateVideoPost", Status: StatusExcluded, Reason: "Video publishing requires binary media ingestion and transcoding workflows outside MCP."},
	{SDKMethod: "Client.GetPagePhotos", Status: StatusExcluded, Reason: "Raw Page photo library browsing is outside the focused text/post assistant surface."},
	{SDKMethod: "Client.GetPageProfilePicture", Status: StatusExcluded, Reason: "Binary profile image metadata is outside routine Page text workflows."},
	{SDKMethod: "Client.GetPageVideos", Status: StatusExcluded, Reason: "Video library browsing is outside the focused Page post assistant surface."},
	{SDKMethod: "Client.GetResumableUploadOffset", Status: StatusExcluded, Reason: "Resumable binary upload protocol state is a low-level transfer primitive."},
	{SDKMethod: "Client.ListAlbumPhotos", Status: StatusExcluded, Reason: "Album photo browsing is outside the focused Page post assistant surface."},
	{SDKMethod: "Client.ListPageAlbums", Status: StatusExcluded, Reason: "Photo album management is outside the focused Page post assistant surface."},
	{SDKMethod: "Client.ListPageMediaFingerprints", Status: StatusExcluded, Reason: "Rights Manager media fingerprints are copyright administration."},
	{SDKMethod: "Client.ListPageReels", Status: StatusExcluded, Reason: "Reels catalog management is outside the focused Page post assistant surface."},
	{SDKMethod: "Client.ListPageStories", Status: StatusExcluded, Reason: "Ephemeral Stories inspection is outside the focused Page post assistant surface."},
	{SDKMethod: "Client.ListPageVideoPlaylists", Status: StatusExcluded, Reason: "Video playlist management is outside the focused Page post assistant surface."},
	{SDKMethod: "Client.ListVideoCaptions", Status: StatusExcluded, Reason: "Video subtitle tracks are media production assets outside assistant scope."},
	{SDKMethod: "Client.ListVideoTags", Status: StatusExcluded, Reason: "Video tag metadata is media production detail outside assistant scope."},
	{SDKMethod: "Client.ListVideoThumbnails", Status: StatusExcluded, Reason: "Video thumbnail selection is media production detail outside assistant scope."},
	{SDKMethod: "Client.PublishPagePhotoStory", Status: StatusExcluded, Reason: "Ephemeral Story publishing is outside the focused Page post MCP surface."},
	{SDKMethod: "Client.PublishPageReel", Status: StatusExcluded, Reason: "Reel publishing requires video processing workflows outside MCP."},
	{SDKMethod: "Client.SetVideoThumbnail", Status: StatusExcluded, Reason: "Video thumbnail updates are media production operations outside MCP."},
	{SDKMethod: "Client.StartResumableUpload", Status: StatusExcluded, Reason: "Binary resumable uploads are excluded from MCP tools."},
	{SDKMethod: "Client.UploadAlbumPhoto", Status: StatusExcluded, Reason: "Binary photo uploads are excluded from MCP tools; use facebook_publish_photo_post with an https:// URL."},
	{SDKMethod: "Client.UploadPhoto", Status: StatusExcluded, Reason: "Binary photo uploads are excluded from MCP tools; use facebook_publish_photo_post with an https:// URL."},
	{SDKMethod: "Client.UploadPhotosBatch", Status: StatusExcluded, Reason: "Batch binary photo uploads are excluded from MCP tools."},
	{SDKMethod: "Client.UploadResumableFile", Status: StatusExcluded, Reason: "Binary chunk uploads are excluded from MCP tools."},
	{SDKMethod: "Client.UploadVideo", Status: StatusExcluded, Reason: "Binary video uploads are excluded from MCP tools."},

	// Excluded: Messenger handover, NLP, personas, templates, call settings, and read/typing signals.
	{SDKMethod: "Client.ConfigureMessengerNLP", Status: StatusExcluded, Reason: "Messenger NLP integration settings alter bot automation pipelines."},
	{SDKMethod: "Client.CreateMessengerPersona", Status: StatusExcluded, Reason: "Messenger persona administration alters apparent sender identity."},
	{SDKMethod: "Client.CreatePageMessageTemplate", Status: StatusExcluded, Reason: "Message template governance belongs to Meta Business administration."},
	{SDKMethod: "Client.DeleteMessengerPersona", Status: StatusExcluded, Reason: "Messenger persona deletion is bot configuration administration."},
	{SDKMethod: "Client.DeleteMessengerProfileProperties", Status: StatusExcluded, Reason: "Deleting Messenger profile properties alters greeting and persistent menus globally."},
	{SDKMethod: "Client.DeletePageMessageTemplate", Status: StatusExcluded, Reason: "Deleting message templates is administrative configuration."},
	{SDKMethod: "Client.ExtendMessengerThreadControl", Status: StatusExcluded, Reason: "Handover protocol thread control belongs to dedicated bot routers."},
	{SDKMethod: "Client.GetMessageDetails", Status: StatusExcluded, Reason: "Single message lookup is superseded by facebook_get_conversation_messages."},
	{SDKMethod: "Client.GetMessengerCallPermissions", Status: StatusExcluded, Reason: "Messenger voice/video call permissions are outside text messaging workflows."},
	{SDKMethod: "Client.GetMessengerCallSettings", Status: StatusExcluded, Reason: "Messenger call configuration is outside text messaging workflows."},
	{SDKMethod: "Client.GetMessengerPersona", Status: StatusExcluded, Reason: "Messenger persona inspection is bot configuration administration."},
	{SDKMethod: "Client.GetMessengerProfile", Status: StatusExcluded, Reason: "Messenger profile configuration is bot administration."},
	{SDKMethod: "Client.GetMessengerThreadOwner", Status: StatusExcluded, Reason: "Handover protocol ownership inspection belongs to bot routers."},
	{SDKMethod: "Client.GetPageChatPlugin", Status: StatusExcluded, Reason: "Website chat plugin widget settings are frontend administration."},
	{SDKMethod: "Client.GetPageCustomUserSettings", Status: StatusExcluded, Reason: "Per-user Messenger custom settings are bot administration."},
	{SDKMethod: "Client.GetPageMessagingFeatureReview", Status: StatusExcluded, Reason: "App review feature status is developer diagnostics."},
	{SDKMethod: "Client.GetPageMessagingOptimizationEligibility", Status: StatusExcluded, Reason: "Messaging optimization eligibility is developer diagnostics."},
	{SDKMethod: "Client.ListMessengerLeadForms", Status: StatusExcluded, Reason: "Leadgen form records contain regulated personal lead data outside Page inbox triage."},
	{SDKMethod: "Client.ListMessengerPersonas", Status: StatusExcluded, Reason: "Messenger persona listing is bot configuration administration."},
	{SDKMethod: "Client.ListPageMessageTemplates", Status: StatusExcluded, Reason: "Message template listing is administrative configuration."},
	{SDKMethod: "Client.MarkMessageSeen", Status: StatusExcluded, Reason: "Automatic seen receipts alter customer-visible inbox state without human confirmation."},
	{SDKMethod: "Client.PassMessengerThreadControl", Status: StatusExcluded, Reason: "Handover protocol routing belongs to dedicated bot orchestrators."},
	{SDKMethod: "Client.ReleaseMessengerThreadControl", Status: StatusExcluded, Reason: "Handover protocol routing belongs to dedicated bot orchestrators."},
	{SDKMethod: "Client.RequestMessengerThreadControl", Status: StatusExcluded, Reason: "Handover protocol routing belongs to dedicated bot orchestrators."},
	{SDKMethod: "Client.SendMediaMessage", Status: StatusExcluded, Reason: "Sending external media attachments via Messenger is excluded; use facebook_send_message for audited text replies."},
	{SDKMethod: "Client.TakeMessengerThreadControl", Status: StatusExcluded, Reason: "Handover protocol routing belongs to dedicated bot orchestrators."},
	{SDKMethod: "Client.ToggleTypingIndicator", Status: StatusExcluded, Reason: "Transient typing indicators are real-time UI signals unsuitable for tool calls."},
	{SDKMethod: "Client.UpdateMessengerProfile", Status: StatusExcluded, Reason: "Updating Messenger profile settings alters persistent menus and greeting text globally."},

	// Excluded: Specialized Page objects, low-level Graph queries, reactions, and redundant listings.
	{SDKMethod: "Client.GetGraphObject", Status: StatusExcluded, Reason: "Arbitrary Graph object lookup bypasses typed resource scoping and ID verification."},
	{SDKMethod: "Client.GetGraphObjects", Status: StatusExcluded, Reason: "Arbitrary batch Graph lookup bypasses typed resource scoping and ID verification."},
	{SDKMethod: "Client.GetPageTaggedPosts", Status: StatusExcluded, Reason: "Third-party tagged posts are outside managed Page authoring workflows."},
	{SDKMethod: "Client.GetPostReactions", Status: StatusExcluded, Reason: "Granular reaction breakdown is outside the focused default Page profile."},
	{SDKMethod: "Client.GetUserPages", Status: StatusExcluded, Reason: "Superseded by facebook_list_pages (which enforces token-free pagination)."},
	{SDKMethod: "Client.LikePostOrComment", Status: StatusExcluded, Reason: "Automated social likes are excluded from assistant tools."},
	{SDKMethod: "Client.ListObjectAttachments", Status: StatusExcluded, Reason: "Low-level attachment node listing is outside the focused Page profile."},
	{SDKMethod: "Client.ListObjectLikes", Status: StatusExcluded, Reason: "Enumerating individual users who liked an object exposes personal profiles outside Page summary scope."},
	{SDKMethod: "Client.ListPageAuthoredPosts", Status: StatusExcluded, Reason: "Superseded by facebook_list_page_posts."},
	{SDKMethod: "Client.ListPageCallToActions", Status: StatusExcluded, Reason: "Page CTA button configuration is outside routine post workflows."},
	{SDKMethod: "Client.ListPageCanvasElements", Status: StatusExcluded, Reason: "Instant Experience Canvas elements are outside routine post workflows."},
	{SDKMethod: "Client.ListPageCanvases", Status: StatusExcluded, Reason: "Instant Experience Canvas listings are outside routine post workflows."},
	{SDKMethod: "Client.ListPageCrosspostPages", Status: StatusExcluded, Reason: "Crossposting partner governance is administrative."},
	{SDKMethod: "Client.ListPageCustomLabels", Status: StatusExcluded, Reason: "Messenger broadcast custom labels are outside routine Page workflows."},
	{SDKMethod: "Client.ListPageEvents", Status: StatusExcluded, Reason: "Page Events management is outside the focused post/comment/Messenger profile."},
	{SDKMethod: "Client.ListPageImageCopyrights", Status: StatusExcluded, Reason: "Rights Manager copyright records are legal administration."},
	{SDKMethod: "Client.ListPageLeadgenForms", Status: StatusExcluded, Reason: "Leadgen forms handle regulated personal lead data outside Page inbox triage."},
	{SDKMethod: "Client.ListPageLikedPages", Status: StatusExcluded, Reason: "Pages liked by the Page are outside routine Page operations."},
	{SDKMethod: "Client.ListPageProductCatalogs", Status: StatusExcluded, Reason: "Commerce product catalogs are outside Page content workflows."},
	{SDKMethod: "Client.ListPageRecommendations", Status: StatusExcluded, Reason: "Page reviews/recommendations are outside the focused post/comment profile."},
	{SDKMethod: "Client.ListPageTabs", Status: StatusExcluded, Reason: "Page tab layout inspection is frontend administration."},
	{SDKMethod: "Client.ListPageVisitorPosts", Status: StatusExcluded, Reason: "Visitor wall posts are outside managed Page authoring workflows."},
	{SDKMethod: "Client.ListPublishedPagePosts", Status: StatusExcluded, Reason: "Superseded by facebook_list_page_posts."},
	{SDKMethod: "Client.RefreshURLScrape", Status: StatusExcluded, Reason: "Triggering Meta Open Graph crawler scrapes causes outbound fetches to arbitrary URLs."},
	{SDKMethod: "Client.SearchPages", Status: StatusExcluded, Reason: "Global Facebook Page directory search is outside managing the caller's own connected Pages."},
	{SDKMethod: "Client.UnlikePostOrComment", Status: StatusExcluded, Reason: "Automated social unlikes are excluded from assistant tools."},
}
