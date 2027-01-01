package instagrammcp

// OperationStatus classifies whether an SDK method is exposed by this MCP
// module or deliberately excluded.
type OperationStatus string

const (
	// StatusExposed marks an SDK method exposed via one or more MCP tools.
	StatusExposed OperationStatus = "exposed"
	// StatusExcluded marks an SDK method deliberately excluded from MCP.
	StatusExcluded OperationStatus = "excluded"
)

// CatalogEntry documents the MCP exposure decision for one exported method on
// *instagram.Client.
type CatalogEntry struct {
	// SDKMethod documents CatalogEntry.SDKMethod in the Instagram MCP module.
	SDKMethod string
	// Status documents CatalogEntry.Status in the Instagram MCP module.
	Status OperationStatus
	// ToolName documents CatalogEntry.ToolName in the Instagram MCP module.
	ToolName string
	// Reason documents CatalogEntry.Reason in the Instagram MCP module.
	Reason string
}

// OperationCatalog classifies every exported context.Context method on
// *instagram.Client as exposed or excluded with an explicit reason.
func OperationCatalog() []CatalogEntry {
	return []CatalogEntry{
		{SDKMethod: "Client.CreateCarousel", Status: StatusExcluded, Reason: "Low-level container creation is wrapped by instagram_publish_carousel (isolated)."},
		{SDKMethod: "Client.CreateComment", Status: StatusExcluded, Reason: "Direct top-level comment creation on arbitrary media is excluded; use instagram_reply_comment (isolated)."},
		{SDKMethod: "Client.CreateCommentReply", Status: StatusExposed, ToolName: "instagram_reply_comment"},
		{SDKMethod: "Client.CreateMedia", Status: StatusExcluded, Reason: "Low-level container creation is wrapped by instagram_publish_photo and instagram_publish_video (isolated)."},
		{SDKMethod: "Client.CreateMediaContainer", Status: StatusExcluded, Reason: "Low-level container creation is wrapped by instagram_publish_photo, instagram_publish_video, and instagram_publish_carousel."},
		{SDKMethod: "Client.CreatePost", Status: StatusExcluded, Reason: "Low-level post creation is wrapped by instagram_publish_photo and instagram_publish_video (isolated)."},
		{SDKMethod: "Client.CreateWelcomeFlow", Status: StatusExcluded, Reason: "Messenger automation and welcome flows are excluded from MCP."},
		{SDKMethod: "Client.DeleteComment", Status: StatusExposed, ToolName: "instagram_delete_comment"},
		{SDKMethod: "Client.DeleteMessengerProfile", Status: StatusExcluded, Reason: "Messenger profile administration is excluded from MCP."},
		{SDKMethod: "Client.DeleteWelcomeFlow", Status: StatusExcluded, Reason: "Messenger automation and welcome flows are excluded from MCP."},
		{SDKMethod: "Client.EnableWebhooks", Status: StatusExcluded, Reason: "Webhook subscription administration is excluded from MCP."},
		{SDKMethod: "Client.GetComment", Status: StatusExposed, ToolName: "instagram_set_comment_hidden"},
		{SDKMethod: "Client.GetConversation", Status: StatusExcluded, Reason: "Direct messages contain private user conversations and are excluded from MCP."},
		{SDKMethod: "Client.GetMedia", Status: StatusExposed, ToolName: "instagram_get_post"},
		{SDKMethod: "Client.GetMediaInsights", Status: StatusExposed, ToolName: "instagram_get_post_insights"},
		{SDKMethod: "Client.GetMessage", Status: StatusExcluded, Reason: "Direct messages contain private user conversations and are excluded from MCP."},
		{SDKMethod: "Client.GetMessagingUserProfile", Status: StatusExcluded, Reason: "Direct messaging user profiles are excluded from MCP."},
		{SDKMethod: "Client.GetMessengerProfile", Status: StatusExcluded, Reason: "Messenger profile administration is excluded from MCP."},
		{SDKMethod: "Client.GetMultipleNodes", Status: StatusExcluded, Reason: "Batch arbitrary node lookup is excluded; use instagram_get_post."},
		{SDKMethod: "Client.GetPostInsights", Status: StatusExcluded, Reason: "Deprecated in Composio toolkit; superseded by instagram_get_post_insights (GetMediaInsights)."},
		{SDKMethod: "Client.GetPostStatus", Status: StatusExcluded, Reason: "Container status polling is handled internally by publish helpers."},
		{SDKMethod: "Client.GetPublishingLimit", Status: StatusExposed, ToolName: "instagram_get_profile"},
		{SDKMethod: "Client.GetUserInfo", Status: StatusExposed, ToolName: "instagram_get_profile"},
		{SDKMethod: "Client.GetUserInsights", Status: StatusExposed, ToolName: "instagram_get_account_insights"},
		{SDKMethod: "Client.GetWelcomeFlow", Status: StatusExcluded, Reason: "Messenger automation and welcome flows are excluded from MCP."},
		{SDKMethod: "Client.ListCommentReplies", Status: StatusExposed, ToolName: "instagram_list_comment_replies"},
		{SDKMethod: "Client.ListConversations", Status: StatusExcluded, Reason: "Direct messages contain private user conversations and are excluded from MCP."},
		{SDKMethod: "Client.ListLiveMedia", Status: StatusExcluded, Reason: "Live broadcast listing is excluded from the core MCP surface."},
		{SDKMethod: "Client.ListMedia", Status: StatusExposed, ToolName: "instagram_list_posts"},
		{SDKMethod: "Client.ListMediaChildren", Status: StatusExcluded, Reason: "Carousel child listing is excluded from the core MCP surface."},
		{SDKMethod: "Client.ListMediaComments", Status: StatusExcluded, Reason: "Deprecated in Composio toolkit; superseded by instagram_list_comments (ListPostComments)."},
		{SDKMethod: "Client.ListMessages", Status: StatusExcluded, Reason: "Direct messages contain private user conversations and are excluded from MCP."},
		{SDKMethod: "Client.ListPageConversations", Status: StatusExcluded, Reason: "Direct messages contain private user conversations and are excluded from MCP."},
		{SDKMethod: "Client.ListPostComments", Status: StatusExposed, ToolName: "instagram_list_comments"},
		{SDKMethod: "Client.ListStories", Status: StatusExcluded, Reason: "Ephemeral stories listing is excluded from the core MCP surface."},
		{SDKMethod: "Client.ListSubscribedApps", Status: StatusExcluded, Reason: "Webhook subscription administration is excluded from MCP."},
		{SDKMethod: "Client.ListTaggedMedia", Status: StatusExcluded, Reason: "Tagged media listing is excluded from the core MCP surface."},
		{SDKMethod: "Client.ListUserMedia", Status: StatusExcluded, Reason: "Deprecated in Composio toolkit; superseded by instagram_list_posts (ListMedia)."},
		{SDKMethod: "Client.ListWelcomeFlows", Status: StatusExcluded, Reason: "Messenger automation and welcome flows are excluded from MCP."},
		{SDKMethod: "Client.MarkSeen", Status: StatusExcluded, Reason: "Direct message state mutations are excluded from MCP."},
		{SDKMethod: "Client.PublishCarousel", Status: StatusExposed, ToolName: "instagram_publish_carousel"},
		{SDKMethod: "Client.PublishMedia", Status: StatusExcluded, Reason: "Low-level container publish is wrapped by instagram_publish_photo, instagram_publish_video, and instagram_publish_carousel."},
		{SDKMethod: "Client.PublishPhoto", Status: StatusExposed, ToolName: "instagram_publish_photo"},
		{SDKMethod: "Client.PublishVideo", Status: StatusExposed, ToolName: "instagram_publish_video"},
		{SDKMethod: "Client.ReactToMessage", Status: StatusExcluded, Reason: "Direct message reactions are excluded from MCP."},
		{SDKMethod: "Client.ReplyToComment", Status: StatusExcluded, Reason: "Superseded by instagram_reply_comment (CreateCommentReply)."},
		{SDKMethod: "Client.ReplyToMention", Status: StatusExcluded, Reason: "Mention replies are excluded from MCP."},
		{SDKMethod: "Client.SendAttachment", Status: StatusExcluded, Reason: "Direct message sending is excluded from MCP."},
		{SDKMethod: "Client.SendButtonTemplate", Status: StatusExcluded, Reason: "Direct message sending is excluded from MCP."},
		{SDKMethod: "Client.SendGenericTemplate", Status: StatusExcluded, Reason: "Direct message sending is excluded from MCP."},
		{SDKMethod: "Client.SendImage", Status: StatusExcluded, Reason: "Direct message sending is excluded from MCP."},
		{SDKMethod: "Client.SendImages", Status: StatusExcluded, Reason: "Direct message sending is excluded from MCP."},
		{SDKMethod: "Client.SendPrivateReply", Status: StatusExcluded, Reason: "Private DM replies to comments are excluded from MCP."},
		{SDKMethod: "Client.SendQuickReplies", Status: StatusExcluded, Reason: "Direct message sending is excluded from MCP."},
		{SDKMethod: "Client.SendSticker", Status: StatusExcluded, Reason: "Direct message sending is excluded from MCP."},
		{SDKMethod: "Client.SendTextMessage", Status: StatusExcluded, Reason: "Direct message sending is excluded from MCP."},
		{SDKMethod: "Client.SetCommentHidden", Status: StatusExposed, ToolName: "instagram_set_comment_hidden"},
		{SDKMethod: "Client.SetCommentsEnabled", Status: StatusExcluded, Reason: "Global post comment toggle is excluded from MCP."},
		{SDKMethod: "Client.SetPersistentMenu", Status: StatusExcluded, Reason: "Messenger menu administration is excluded from MCP."},
		{SDKMethod: "Client.SetTypingIndicator", Status: StatusExcluded, Reason: "Direct message typing indicators are excluded from MCP."},
		{SDKMethod: "Client.SharePostInMessage", Status: StatusExcluded, Reason: "Direct message sending is excluded from MCP."},
		{SDKMethod: "Client.UpdateMessengerProfile", Status: StatusExcluded, Reason: "Messenger profile administration is excluded from MCP."},
		{SDKMethod: "Client.UpdateWelcomeFlow", Status: StatusExcluded, Reason: "Messenger automation and welcome flows are excluded from MCP."},
		{SDKMethod: "Client.UploadAttachment", Status: StatusExcluded, Reason: "Direct message attachment uploads are excluded from MCP."},
	}
}
