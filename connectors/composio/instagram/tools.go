package instagram

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Instagram toolkit.
const (
	// SlugCreateCarousel is the Composio tool slug for Create Carousel Container.
	SlugCreateCarousel = "INSTAGRAM_CREATE_CAROUSEL_CONTAINER"
	// SlugCreateMediaContainer is the Composio tool slug for Create Media Container (Deprecated).
	SlugCreateMediaContainer = "INSTAGRAM_CREATE_MEDIA_CONTAINER"
	// SlugCreatePost is the Composio tool slug for Create Post (Deprecated).
	SlugCreatePost = "INSTAGRAM_CREATE_POST"
	// SlugCreateWelcomeFlow is the Composio tool slug for Create Welcome Message Flow.
	SlugCreateWelcomeFlow = "INSTAGRAM_CREATE_WELCOME_MESSAGE_FLOW"
	// SlugDeleteComment is the Composio tool slug for Delete Comment.
	SlugDeleteComment = "INSTAGRAM_DELETE_COMMENT"
	// SlugDeleteMessengerProfile is the Composio tool slug for Delete Messenger Profile.
	SlugDeleteMessengerProfile = "INSTAGRAM_DELETE_MESSENGER_PROFILE"
	// SlugDeleteWelcomeFlow is the Composio tool slug for Delete Welcome Message Flow.
	SlugDeleteWelcomeFlow = "INSTAGRAM_DELETE_WELCOME_MESSAGE_FLOW"
	// SlugEnableWebhooks is the Composio tool slug for Enable Webhook Subscriptions.
	SlugEnableWebhooks = "INSTAGRAM_ENABLE_WEBHOOK_SUBSCRIPTIONS"
	// SlugGetComment is the Composio tool slug for Get Comment.
	SlugGetComment = "INSTAGRAM_GET_COMMENT"
	// SlugGetConversation is the Composio tool slug for Get Conversation.
	SlugGetConversation = "INSTAGRAM_GET_CONVERSATION"
	// SlugListCommentReplies is the Composio tool slug for Get IG Comment Replies.
	SlugListCommentReplies = "INSTAGRAM_GET_IG_COMMENT_REPLIES"
	// SlugGetMedia is the Composio tool slug for Get Instagram Media.
	SlugGetMedia = "INSTAGRAM_GET_IG_MEDIA"
	// SlugListMediaChildren is the Composio tool slug for Get IG Media Children.
	SlugListMediaChildren = "INSTAGRAM_GET_IG_MEDIA_CHILDREN"
	// SlugListMediaComments is the Composio tool slug for List Media Comments.
	SlugListMediaComments = "INSTAGRAM_GET_IG_MEDIA_COMMENTS"
	// SlugGetMediaInsights is the Composio tool slug for Get IG Media Insights.
	SlugGetMediaInsights = "INSTAGRAM_GET_IG_MEDIA_INSIGHTS"
	// SlugGetPublishingLimit is the Composio tool slug for Get IG User Content Publishing Limit.
	SlugGetPublishingLimit = "INSTAGRAM_GET_IG_USER_CONTENT_PUBLISHING_LIMIT"
	// SlugListLiveMedia is the Composio tool slug for Get IG User Live Media.
	SlugListLiveMedia = "INSTAGRAM_GET_IG_USER_LIVE_MEDIA"
	// SlugListUserMedia is the Composio tool slug for List User Media.
	SlugListUserMedia = "INSTAGRAM_GET_IG_USER_MEDIA"
	// SlugListStories is the Composio tool slug for Get IG User Stories.
	SlugListStories = "INSTAGRAM_GET_IG_USER_STORIES"
	// SlugListTaggedMedia is the Composio tool slug for Get IG User Tags.
	SlugListTaggedMedia = "INSTAGRAM_GET_IG_USER_TAGS"
	// SlugGetMessage is the Composio tool slug for Get Message.
	SlugGetMessage = "INSTAGRAM_GET_MESSAGE"
	// SlugGetMessagingUserProfile is the Composio tool slug for Get Messaging User Profile.
	SlugGetMessagingUserProfile = "INSTAGRAM_GET_MESSAGING_USER_PROFILE"
	// SlugGetMessengerProfile is the Composio tool slug for Get Messenger Profile.
	SlugGetMessengerProfile = "INSTAGRAM_GET_MESSENGER_PROFILE"
	// SlugGetMultipleNodes is the Composio tool slug for Get Multiple Graph Nodes.
	SlugGetMultipleNodes = "INSTAGRAM_GET_MULTIPLE_NODES"
	// SlugListPageConversations is the Composio tool slug for Get Page Conversations.
	SlugListPageConversations = "INSTAGRAM_GET_PAGE_CONVERSATIONS"
	// SlugListPostComments is the Composio tool slug for Get Post Comments (Deprecated).
	SlugListPostComments = "INSTAGRAM_GET_POST_COMMENTS"
	// SlugGetPostInsights is the Composio tool slug for Get Post Insights (Deprecated).
	SlugGetPostInsights = "INSTAGRAM_GET_POST_INSIGHTS"
	// SlugGetPostStatus is the Composio tool slug for Get Post Status (Deprecated).
	SlugGetPostStatus = "INSTAGRAM_GET_POST_STATUS"
	// SlugGetUserInfo is the Composio tool slug for Get User Info.
	SlugGetUserInfo = "INSTAGRAM_GET_USER_INFO"
	// SlugGetUserInsights is the Composio tool slug for Get User Insights.
	SlugGetUserInsights = "INSTAGRAM_GET_USER_INSIGHTS"
	// SlugListMedia is the Composio tool slug for Get User Media (Deprecated).
	SlugListMedia = "INSTAGRAM_GET_USER_MEDIA"
	// SlugGetWelcomeFlow is the Composio tool slug for Get Welcome Message Flow.
	SlugGetWelcomeFlow = "INSTAGRAM_GET_WELCOME_MESSAGE_FLOW"
	// SlugListConversations is the Composio tool slug for List All Conversations.
	SlugListConversations = "INSTAGRAM_LIST_ALL_CONVERSATIONS"
	// SlugListMessages is the Composio tool slug for List All Messages.
	SlugListMessages = "INSTAGRAM_LIST_ALL_MESSAGES"
	// SlugListSubscribedApps is the Composio tool slug for List Subscribed Apps.
	SlugListSubscribedApps = "INSTAGRAM_LIST_SUBSCRIBED_APPS"
	// SlugListWelcomeFlows is the Composio tool slug for List Welcome Message Flows.
	SlugListWelcomeFlows = "INSTAGRAM_LIST_WELCOME_MESSAGE_FLOWS"
	// SlugMarkSeen is the Composio tool slug for Mark Seen.
	SlugMarkSeen = "INSTAGRAM_MARK_SEEN"
	// SlugCreateCommentReply is the Composio tool slug for Post IG Comment Replies.
	SlugCreateCommentReply = "INSTAGRAM_POST_IG_COMMENT_REPLIES"
	// SlugCreateComment is the Composio tool slug for Post IG Media Comments.
	SlugCreateComment = "INSTAGRAM_POST_IG_MEDIA_COMMENTS"
	// SlugCreateMedia is the Composio tool slug for Post IG User Media.
	SlugCreateMedia = "INSTAGRAM_POST_IG_USER_MEDIA"
	// SlugPublishMedia is the Composio tool slug for Publish IG User Media.
	SlugPublishMedia = "INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH"
	// SlugReplyToMention is the Composio tool slug for Reply to IG User Mentions.
	SlugReplyToMention = "INSTAGRAM_POST_IG_USER_MENTIONS"
	// SlugReactToMessage is the Composio tool slug for React To Message.
	SlugReactToMessage = "INSTAGRAM_REACT_TO_MESSAGE"
	// SlugReplyToComment is the Composio tool slug for Reply To Comment (Deprecated).
	SlugReplyToComment = "INSTAGRAM_REPLY_TO_COMMENT"
	// SlugSendAttachment is the Composio tool slug for Send Attachment.
	SlugSendAttachment = "INSTAGRAM_SEND_ATTACHMENT"
	// SlugSendButtonTemplate is the Composio tool slug for Send Button Template.
	SlugSendButtonTemplate = "INSTAGRAM_SEND_BUTTON_TEMPLATE"
	// SlugSendGenericTemplate is the Composio tool slug for Send Generic Template.
	SlugSendGenericTemplate = "INSTAGRAM_SEND_GENERIC_TEMPLATE"
	// SlugSendImage is the Composio tool slug for Send Image.
	SlugSendImage = "INSTAGRAM_SEND_IMAGE"
	// SlugSendImages is the Composio tool slug for Send Images.
	SlugSendImages = "INSTAGRAM_SEND_IMAGES"
	// SlugSendPrivateReply is the Composio tool slug for Send Private Reply.
	SlugSendPrivateReply = "INSTAGRAM_SEND_PRIVATE_REPLY"
	// SlugSendQuickReplies is the Composio tool slug for Send Quick Replies.
	SlugSendQuickReplies = "INSTAGRAM_SEND_QUICK_REPLIES"
	// SlugSendSticker is the Composio tool slug for Send Sticker.
	SlugSendSticker = "INSTAGRAM_SEND_STICKER"
	// SlugSendTextMessage is the Composio tool slug for Send Text Message.
	SlugSendTextMessage = "INSTAGRAM_SEND_TEXT_MESSAGE"
	// SlugSetCommentHidden is the Composio tool slug for Set Comment Hidden.
	SlugSetCommentHidden = "INSTAGRAM_SET_COMMENT_HIDDEN"
	// SlugSetCommentsEnabled is the Composio tool slug for Set Media Comment Availability.
	SlugSetCommentsEnabled = "INSTAGRAM_SET_MEDIA_COMMENT_ENABLED"
	// SlugSetPersistentMenu is the Composio tool slug for Set Persistent Menu.
	SlugSetPersistentMenu = "INSTAGRAM_SET_PERSISTENT_MENU"
	// SlugSetTypingIndicator is the Composio tool slug for Set Typing Indicator.
	SlugSetTypingIndicator = "INSTAGRAM_SET_TYPING_INDICATOR"
	// SlugSharePostInMessage is the Composio tool slug for Share Post In Message.
	SlugSharePostInMessage = "INSTAGRAM_SHARE_POST_IN_MESSAGE"
	// SlugUpdateMessengerProfile is the Composio tool slug for Update Messenger Profile.
	SlugUpdateMessengerProfile = "INSTAGRAM_UPDATE_MESSENGER_PROFILE"
	// SlugUpdateWelcomeFlow is the Composio tool slug for Update Welcome Message Flow.
	SlugUpdateWelcomeFlow = "INSTAGRAM_UPDATE_WELCOME_MESSAGE_FLOW"
	// SlugUploadAttachment is the Composio tool slug for Upload Message Attachment.
	SlugUploadAttachment = "INSTAGRAM_UPLOAD_MESSAGE_ATTACHMENT"
)

// CreateCarouselParams holds input parameters for [Client.CreateCarousel] (INSTAGRAM_CREATE_CAROUSEL_CONTAINER).
type CreateCarouselParams struct {
	// Caption: Caption for the carousel post (maximum 2,200 characters) Maximum 30 hashtags.
	Caption string `json:"caption,omitzero"`
	// Children: List of child creation_ids (image/video items).
	Children []string `json:"children,omitzero"`
	// IGUserID: Instagram Business Account ID Must be a Business or Creator account; personal accounts are rejected.
	IGUserID string `json:"ig_user_id"`
	// LocationID: Facebook Page ID of a location to tag on the carousel.
	LocationID string `json:"location_id,omitzero"`
	// TrialParams: Trial publishing settings accepted by Instagram.
	TrialParams json.RawMessage `json:"trial_params,omitzero"`
	// Collaborators: Up to 3 Instagram usernames to invite as collaborators.
	Collaborators []json.RawMessage `json:"collaborators,omitzero"`
	// ShareToFeed: Retained for compatibility but ignored because Instagram does not accept share_to_feed on carousel containers.
	ShareToFeed *bool `json:"share_to_feed,omitzero"`
	// IsAiGenerated: Whether this carousel was generated with AI.
	IsAiGenerated *bool `json:"is_ai_generated,omitzero"`
	// ChildImageURLs: List of image URLs to include as carousel children.
	ChildImageURLs []json.RawMessage `json:"child_image_urls,omitzero"`
	// ChildVideoURLs: List of video URLs to include as carousel children.
	ChildVideoURLs []json.RawMessage `json:"child_video_urls,omitzero"`
	// ChildImageFiles: List of local image files to include as carousel children.
	ChildImageFiles []json.RawMessage `json:"child_image_files,omitzero"`
	// ChildVideoFiles: List of local video files to include as carousel children.
	ChildVideoFiles []json.RawMessage `json:"child_video_files,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// CreateCarousel executes INSTAGRAM_CREATE_CAROUSEL_CONTAINER (Create Carousel Container).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateCarousel(ctx context.Context, in CreateCarouselParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGUserID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_user_id is required")
	}
	return c.execute(ctx, SlugCreateCarousel, in)
}

// CreateMediaContainerParams holds input parameters for [Client.CreateMediaContainer] (INSTAGRAM_CREATE_MEDIA_CONTAINER).
type CreateMediaContainerParams struct {
	// Caption: Post caption text.
	Caption string `json:"caption,omitzero"`
	// AltText: Custom accessibility alt text for a single image or an image carousel child.
	AltText string `json:"alt_text,omitzero"`
	// CoverURL: Cover image URL for videos/Reels.
	CoverURL string `json:"cover_url,omitzero"`
	// ImageURL: Public URL of the image.
	ImageURL string `json:"image_url,omitzero"`
	// UserTags: Array of user tag objects for tagging public Instagram accounts.
	UserTags []json.RawMessage `json:"user_tags,omitzero"`
	// VideoURL: Public URL of the video.
	VideoURL string `json:"video_url,omitzero"`
	// AudioName: For Reels, the custom name for the audio track.
	AudioName string `json:"audio_name,omitzero"`
	// IGUserID: Instagram Business Account ID (numeric string like '17841400008460056').
	IGUserID string `json:"ig_user_id,omitzero"`
	// ImageFile: Image file to upload to a temporary public URL for Instagram to fetch.
	ImageFile json.RawMessage `json:"image_file,omitzero"`
	// MediaType: Media type for the container, such as IMAGE, VIDEO, REELS, STORIES, or CAROUSEL.
	MediaType string `json:"media_type,omitzero"`
	// VideoFile: Video file to upload to a temporary public URL for Instagram to fetch.
	VideoFile json.RawMessage `json:"video_file,omitzero"`
	// LocationID: Facebook Page ID of a location to tag.
	LocationID string `json:"location_id,omitzero"`
	// ContentType: Content format to publish, such as photo, video, reel, or story.
	ContentType string `json:"content_type,omitzero"`
	// ThumbOffset: For videos/Reels - millisecond offset used to capture the cover thumbnail frame.
	ThumbOffset *int64 `json:"thumb_offset,omitzero"`
	// TrialParams: Trial Reel settings accepted by Instagram, such as the graduation strategy.
	TrialParams json.RawMessage `json:"trial_params,omitzero"`
	// Collaborators: Up to 3 Instagram usernames to invite as collaborators.
	Collaborators []json.RawMessage `json:"collaborators,omitzero"`
	// ShareToFeed: For Reels - whether to also show the Reel in the main feed.
	ShareToFeed *bool `json:"share_to_feed,omitzero"`
	// IsAiGenerated: Whether this media was generated with AI.
	IsAiGenerated *bool `json:"is_ai_generated,omitzero"`
	// IsCarouselItem: Legacy parameter to mark media as a carousel item.
	IsCarouselItem *bool `json:"is_carousel_item,omitzero"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// CreateMediaContainer executes INSTAGRAM_CREATE_MEDIA_CONTAINER (Create Media Container (Deprecated)).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) CreateMediaContainer(ctx context.Context, in CreateMediaContainerParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateMediaContainer, in)
}

// CreatePostParams holds input parameters for [Client.CreatePost] (INSTAGRAM_CREATE_POST).
type CreatePostParams struct {
	// IGUserID: Instagram Business Account ID.
	IGUserID string `json:"ig_user_id"`
	// CreationID: The media container ID returned in the 'id' field from INSTAGRAM_CREATE_MEDIA_CONTAINER or INSTAGRAM_CREATE_CAROUSEL_CONTAINER.
	CreationID string `json:"creation_id"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// CreatePost executes INSTAGRAM_CREATE_POST (Create Post (Deprecated)).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) CreatePost(ctx context.Context, in CreatePostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGUserID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_user_id is required")
	}
	if strings.TrimSpace(in.CreationID) == "" {
		return ToolResult{}, nil, errors.New("instagram: creation_id is required")
	}
	return c.execute(ctx, SlugCreatePost, in)
}

// CreateWelcomeFlowParams holds input parameters for [Client.CreateWelcomeFlow] (INSTAGRAM_CREATE_WELCOME_MESSAGE_FLOW).
type CreateWelcomeFlowParams struct {
	// Name: Name of the welcome message flow.
	Name string `json:"name"`
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// EligiblePlatforms: Platforms where the flow can be used.
	EligiblePlatforms []json.RawMessage `json:"eligible_platforms,omitzero"`
	// WelcomeMessageFlow: Ordered welcome message steps.
	WelcomeMessageFlow []json.RawMessage `json:"welcome_message_flow"`
}

// CreateWelcomeFlow executes INSTAGRAM_CREATE_WELCOME_MESSAGE_FLOW (Create Welcome Message Flow).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateWelcomeFlow(ctx context.Context, in CreateWelcomeFlowParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("instagram: name is required")
	}
	if len(in.WelcomeMessageFlow) == 0 {
		return ToolResult{}, nil, errors.New("instagram: welcome_message_flow is required")
	}
	return c.execute(ctx, SlugCreateWelcomeFlow, in)
}

// DeleteCommentParams holds input parameters for [Client.DeleteComment] (INSTAGRAM_DELETE_COMMENT).
type DeleteCommentParams struct {
	// IGCommentID: The unique identifier of the Instagram comment to delete.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// DeleteComment executes INSTAGRAM_DELETE_COMMENT (Delete Comment).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGCommentID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_comment_id is required")
	}
	return c.execute(ctx, SlugDeleteComment, in)
}

// DeleteMessengerProfileParams holds input parameters for [Client.DeleteMessengerProfile] (INSTAGRAM_DELETE_MESSENGER_PROFILE).
type DeleteMessengerProfileParams struct {
	// Fields: Array of Instagram messenger profile properties to delete.
	Fields []string `json:"fields"`
	// IGUserID: Instagram Business Account ID whose messenger profile settings will be deleted.
	IGUserID string `json:"ig_user_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// DeleteMessengerProfile executes INSTAGRAM_DELETE_MESSENGER_PROFILE (Delete Messenger Profile).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeleteMessengerProfile(ctx context.Context, in DeleteMessengerProfileParams) (ToolResult, *composio.Response, error) {
	if len(in.Fields) == 0 {
		return ToolResult{}, nil, errors.New("instagram: fields is required")
	}
	if strings.TrimSpace(in.IGUserID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_user_id is required")
	}
	return c.execute(ctx, SlugDeleteMessengerProfile, in)
}

// DeleteWelcomeFlowParams holds input parameters for [Client.DeleteWelcomeFlow] (INSTAGRAM_DELETE_WELCOME_MESSAGE_FLOW).
type DeleteWelcomeFlowParams struct {
	// FlowID: Welcome message flow ID.
	FlowID string `json:"flow_id"`
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// DeleteWelcomeFlow executes INSTAGRAM_DELETE_WELCOME_MESSAGE_FLOW (Delete Welcome Message Flow).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeleteWelcomeFlow(ctx context.Context, in DeleteWelcomeFlowParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FlowID) == "" {
		return ToolResult{}, nil, errors.New("instagram: flow_id is required")
	}
	return c.execute(ctx, SlugDeleteWelcomeFlow, in)
}

// EnableWebhooksParams holds input parameters for [Client.EnableWebhooks] (INSTAGRAM_ENABLE_WEBHOOK_SUBSCRIPTIONS).
type EnableWebhooksParams struct {
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// SubscribedFields: Unique Instagram Login webhook fields to enable for account delivery.
	SubscribedFields []json.RawMessage `json:"subscribed_fields"`
}

// EnableWebhooks executes INSTAGRAM_ENABLE_WEBHOOK_SUBSCRIPTIONS (Enable Webhook Subscriptions).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) EnableWebhooks(ctx context.Context, in EnableWebhooksParams) (ToolResult, *composio.Response, error) {
	if len(in.SubscribedFields) == 0 {
		return ToolResult{}, nil, errors.New("instagram: subscribed_fields is required")
	}
	return c.execute(ctx, SlugEnableWebhooks, in)
}

// GetCommentParams holds input parameters for [Client.GetComment] (INSTAGRAM_GET_COMMENT).
type GetCommentParams struct {
	// Fields: Comma-separated IG Comment fields to return.
	Fields string `json:"fields,omitzero"`
	// IGCommentID: Numeric Instagram comment ID.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetComment executes INSTAGRAM_GET_COMMENT (Get Comment).
func (c *Client) GetComment(ctx context.Context, in GetCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGCommentID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_comment_id is required")
	}
	return c.execute(ctx, SlugGetComment, in)
}

// GetConversationParams holds input parameters for [Client.GetConversation] (INSTAGRAM_GET_CONVERSATION).
type GetConversationParams struct {
	// ConversationID: The unique identifier for the Instagram conversation thread.
	ConversationID string `json:"conversation_id"`
	// GraphAPIVersion: The Graph API version to use (e.g., 'v26.0'). Defaults to 'v26.0'.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetConversation executes INSTAGRAM_GET_CONVERSATION (Get Conversation).
func (c *Client) GetConversation(ctx context.Context, in GetConversationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ConversationID) == "" {
		return ToolResult{}, nil, errors.New("instagram: conversation_id is required")
	}
	return c.execute(ctx, SlugGetConversation, in)
}

// ListCommentRepliesParams holds input parameters for [Client.ListCommentReplies] (INSTAGRAM_GET_IG_COMMENT_REPLIES).
type ListCommentRepliesParams struct {
	// After: Cursor for forward pagination - get replies after this cursor.
	After string `json:"after,omitzero"`
	// Limit: Number of replies to return per page (max 100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for backward pagination - get replies before this cursor.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// IGCommentID: Instagram Comment ID to get replies for.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ListCommentReplies executes INSTAGRAM_GET_IG_COMMENT_REPLIES (Get IG Comment Replies).
func (c *Client) ListCommentReplies(ctx context.Context, in ListCommentRepliesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGCommentID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_comment_id is required")
	}
	return c.execute(ctx, SlugListCommentReplies, in)
}

// GetMediaParams holds input parameters for [Client.GetMedia] (INSTAGRAM_GET_IG_MEDIA).
type GetMediaParams struct {
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// IGMediaID: The numeric ID of the Instagram media object from the Graph API (e.g., '17858625294504375'); must be a numeric string, not a URL shortcode.
	IGMediaID string `json:"ig_media_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetMedia executes INSTAGRAM_GET_IG_MEDIA (Get Instagram Media).
func (c *Client) GetMedia(ctx context.Context, in GetMediaParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGMediaID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_media_id is required")
	}
	return c.execute(ctx, SlugGetMedia, in)
}

// ListMediaChildrenParams holds input parameters for [Client.ListMediaChildren] (INSTAGRAM_GET_IG_MEDIA_CHILDREN).
type ListMediaChildrenParams struct {
	// Fields: Comma-separated list of fields to return for each child media item.
	Fields string `json:"fields,omitzero"`
	// IGMediaID: The ID of a CAROUSEL_ALBUM media post (not a user ID).
	IGMediaID string `json:"ig_media_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ListMediaChildren executes INSTAGRAM_GET_IG_MEDIA_CHILDREN (Get IG Media Children).
func (c *Client) ListMediaChildren(ctx context.Context, in ListMediaChildrenParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGMediaID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_media_id is required")
	}
	return c.execute(ctx, SlugListMediaChildren, in)
}

// ListMediaCommentsParams holds input parameters for [Client.ListMediaComments] (INSTAGRAM_GET_IG_MEDIA_COMMENTS).
type ListMediaCommentsParams struct {
	// After: Cursor for forward pagination.
	After string `json:"after,omitzero"`
	// Limit: Number of comments to return per page (typically 50-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for backward pagination.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each comment.
	Fields string `json:"fields,omitzero"`
	// IGMediaID: The ID of the Instagram media object (post/photo/video/album) to retrieve comments from.
	IGMediaID string `json:"ig_media_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ListMediaComments executes INSTAGRAM_GET_IG_MEDIA_COMMENTS (List Media Comments).
//
// Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) ListMediaComments(ctx context.Context, in ListMediaCommentsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGMediaID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_media_id is required")
	}
	return c.execute(ctx, SlugListMediaComments, in)
}

// GetMediaInsightsParams holds input parameters for [Client.GetMediaInsights] (INSTAGRAM_GET_IG_MEDIA_INSIGHTS).
type GetMediaInsightsParams struct {
	// Metric: List of metrics to retrieve.
	Metric []json.RawMessage `json:"metric"`
	// Period: The time period for metric aggregation.
	Period string `json:"period,omitzero"`
	// Breakdown: Optional dimension used to segment media insights (for example, media_product_type or follow_type).
	Breakdown string `json:"breakdown,omitzero"`
	// IGMediaID: The ID of the Instagram media object (photo, video, reel, carousel album) for which to retrieve insights.
	IGMediaID string `json:"ig_media_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetMediaInsights executes INSTAGRAM_GET_IG_MEDIA_INSIGHTS (Get IG Media Insights).
func (c *Client) GetMediaInsights(ctx context.Context, in GetMediaInsightsParams) (ToolResult, *composio.Response, error) {
	if len(in.Metric) == 0 {
		return ToolResult{}, nil, errors.New("instagram: metric is required")
	}
	if strings.TrimSpace(in.IGMediaID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_media_id is required")
	}
	return c.execute(ctx, SlugGetMediaInsights, in)
}

// GetPublishingLimitParams holds input parameters for [Client.GetPublishingLimit] (INSTAGRAM_GET_IG_USER_CONTENT_PUBLISHING_LIMIT).
type GetPublishingLimitParams struct {
	// Since: Unix timestamp marking the start of the 24-hour window to measure usage from.
	Since *int64 `json:"since,omitzero"`
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// IGUserID: Instagram Business Account ID (IG User ID).
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Facebook Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetPublishingLimit executes INSTAGRAM_GET_IG_USER_CONTENT_PUBLISHING_LIMIT (Get IG User Content Publishing Limit).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) GetPublishingLimit(ctx context.Context, in GetPublishingLimitParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetPublishingLimit, in)
}

// ListLiveMediaParams holds input parameters for [Client.ListLiveMedia] (INSTAGRAM_GET_IG_USER_LIVE_MEDIA).
type ListLiveMediaParams struct {
	// Since: Unix timestamp limiting results to live media created at or after this time.
	Since *int64 `json:"since,omitzero"`
	// Until: Unix timestamp limiting results to live media created at or before this time.
	Until *int64 `json:"until,omitzero"`
	// Fields: Comma-separated list of fields to return for the live media object.
	Fields string `json:"fields,omitzero"`
	// IGUserID: Instagram Business or Creator Account ID (optional, defaults to 'me' for current user).
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Facebook Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ListLiveMedia executes INSTAGRAM_GET_IG_USER_LIVE_MEDIA (Get IG User Live Media).
func (c *Client) ListLiveMedia(ctx context.Context, in ListLiveMediaParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListLiveMedia, in)
}

// ListUserMediaParams holds input parameters for [Client.ListUserMedia] (INSTAGRAM_GET_IG_USER_MEDIA).
type ListUserMediaParams struct {
	// After: Forward-pagination cursor from paging.cursors.after in the previous response; omit for the first page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of media objects to return in this page (default 25, maximum 100).
	Limit *int64 `json:"limit,omitzero"`
	// Since: Unix timestamp - filter results to media created after this time.
	Since *int64 `json:"since,omitzero"`
	// Until: Unix timestamp - filter results to media created before this time.
	Until *int64 `json:"until,omitzero"`
	// Before: Cursor for backward pagination - retrieve media before this cursor.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated projection of fields to select for each media object.
	Fields string `json:"fields,omitzero"`
	// IGUserID: Instagram Business or Creator Account ID.
	IGUserID string `json:"ig_user_id"`
	// GraphAPIVersion: Instagram Graph API version to use (e.g., 'v21.0').
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// AutoResolveFbPageID: Deprecated no-op retained for backwards compatibility.
	AutoResolveFbPageID *bool `json:"auto_resolve_fb_page_id,omitzero"`
}

// ListUserMedia executes INSTAGRAM_GET_IG_USER_MEDIA (List User Media).
//
// Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) ListUserMedia(ctx context.Context, in ListUserMediaParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGUserID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_user_id is required")
	}
	return c.execute(ctx, SlugListUserMedia, in)
}

// ListStoriesParams holds input parameters for [Client.ListStories] (INSTAGRAM_GET_IG_USER_STORIES).
type ListStoriesParams struct {
	// After: Cursor for pagination to get the next page of results.
	After string `json:"after,omitzero"`
	// Limit: Number of stories to return per page for pagination.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for pagination to get the previous page of results.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to return for each story.
	Fields string `json:"fields,omitzero"`
	// IGUserID: Instagram Business or Creator Account ID (optional, defaults to 'me' for current user).
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Facebook Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ListStories executes INSTAGRAM_GET_IG_USER_STORIES (Get IG User Stories).
func (c *Client) ListStories(ctx context.Context, in ListStoriesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListStories, in)
}

// ListTaggedMediaParams holds input parameters for [Client.ListTaggedMedia] (INSTAGRAM_GET_IG_USER_TAGS).
type ListTaggedMediaParams struct {
	// After: Cursor for forward pagination - retrieve media after this cursor.
	After string `json:"after,omitzero"`
	// Limit: Number of tagged media items to return per page (default: 25, max: 100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for backward pagination - retrieve media before this cursor.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// IGUserID: Instagram Business or Creator Account ID.
	IGUserID string `json:"ig_user_id"`
	// GraphAPIVersion: Instagram Graph API version (e.g., 'v26.0'). If not specified, uses v26.0 as default.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ListTaggedMedia executes INSTAGRAM_GET_IG_USER_TAGS (Get IG User Tags).
func (c *Client) ListTaggedMedia(ctx context.Context, in ListTaggedMediaParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGUserID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_user_id is required")
	}
	return c.execute(ctx, SlugListTaggedMedia, in)
}

// GetMessageParams holds input parameters for [Client.GetMessage] (INSTAGRAM_GET_MESSAGE).
type GetMessageParams struct {
	// Fields: Comma-separated message fields to return.
	Fields string `json:"fields,omitzero"`
	// MessageID: Opaque Instagram message ID.
	MessageID string `json:"message_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetMessage executes INSTAGRAM_GET_MESSAGE (Get Message).
func (c *Client) GetMessage(ctx context.Context, in GetMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("instagram: message_id is required")
	}
	return c.execute(ctx, SlugGetMessage, in)
}

// GetMessagingUserProfileParams holds input parameters for [Client.GetMessagingUserProfile] (INSTAGRAM_GET_MESSAGING_USER_PROFILE).
type GetMessagingUserProfileParams struct {
	// Fields: Comma-separated messaging user profile fields to return.
	Fields string `json:"fields,omitzero"`
	// RecipientID: Numeric Instagram-scoped ID (IGSID) received from a messaging webhook.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetMessagingUserProfile executes INSTAGRAM_GET_MESSAGING_USER_PROFILE (Get Messaging User Profile).
func (c *Client) GetMessagingUserProfile(ctx context.Context, in GetMessagingUserProfileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("instagram: recipient_id is required")
	}
	return c.execute(ctx, SlugGetMessagingUserProfile, in)
}

// GetMessengerProfileParams holds input parameters for [Client.GetMessengerProfile] (INSTAGRAM_GET_MESSENGER_PROFILE).
type GetMessengerProfileParams struct {
	// Fields: Comma-separated list of messenger profile fields to retrieve.
	Fields string `json:"fields,omitzero"`
	// IGUserID: The Instagram User ID for which to retrieve messenger profile settings.
	IGUserID string `json:"ig_user_id"`
	// GraphAPIVersion: The Graph API version to use (e.g., 'v26.0'). Defaults to 'v26.0'.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetMessengerProfile executes INSTAGRAM_GET_MESSENGER_PROFILE (Get Messenger Profile).
func (c *Client) GetMessengerProfile(ctx context.Context, in GetMessengerProfileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGUserID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_user_id is required")
	}
	return c.execute(ctx, SlugGetMessengerProfile, in)
}

// GetMultipleNodesParams holds input parameters for [Client.GetMultipleNodes] (INSTAGRAM_GET_MULTIPLE_NODES).
type GetMultipleNodesParams struct {
	// Fields: Optional exact comma-separated field projection valid for every requested node.
	Fields string `json:"fields,omitzero"`
	// ObjectIDs: Instagram Graph node IDs to retrieve, up to 50 per action call.
	ObjectIDs []string `json:"object_ids"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetMultipleNodes executes INSTAGRAM_GET_MULTIPLE_NODES (Get Multiple Graph Nodes).
func (c *Client) GetMultipleNodes(ctx context.Context, in GetMultipleNodesParams) (ToolResult, *composio.Response, error) {
	if len(in.ObjectIDs) == 0 {
		return ToolResult{}, nil, errors.New("instagram: object_ids is required")
	}
	return c.execute(ctx, SlugGetMultipleNodes, in)
}

// ListPageConversationsParams holds input parameters for [Client.ListPageConversations] (INSTAGRAM_GET_PAGE_CONVERSATIONS).
type ListPageConversationsParams struct {
	// After: Cursor for pagination to get the next page of results.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of conversations to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Optional exact comma-separated projection for each conversation.
	Fields string `json:"fields,omitzero"`
	// UserID: Optional Instagram-scoped user ID (IGSID) to find the conversation with a specific person.
	UserID string `json:"user_id,omitzero"`
	// Platform: Platform to filter conversations.
	Platform string `json:"platform,omitzero"`
	// IGUserID: Instagram Business Account ID to get conversations for.
	IGUserID string `json:"ig_user_id"`
	// GraphAPIVersion: The Graph API version to use (e.g., 'v26.0'). Defaults to 'v26.0'.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ListPageConversations executes INSTAGRAM_GET_PAGE_CONVERSATIONS (Get Page Conversations).
func (c *Client) ListPageConversations(ctx context.Context, in ListPageConversationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGUserID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_user_id is required")
	}
	return c.execute(ctx, SlugListPageConversations, in)
}

// ListPostCommentsParams holds input parameters for [Client.ListPostComments] (INSTAGRAM_GET_POST_COMMENTS).
type ListPostCommentsParams struct {
	// After: Cursor for forward pagination - get comments after this cursor.
	After string `json:"after,omitzero"`
	// Limit: Number of comments to return (max 100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for backward pagination - get comments before this cursor.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to return for each comment.
	Fields string `json:"fields,omitzero"`
	// IGPostID: Instagram Post ID.
	IGPostID string `json:"ig_post_id"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ListPostComments executes INSTAGRAM_GET_POST_COMMENTS (Get Post Comments (Deprecated)).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) ListPostComments(ctx context.Context, in ListPostCommentsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGPostID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_post_id is required")
	}
	return c.execute(ctx, SlugListPostComments, in)
}

// GetPostInsightsParams holds input parameters for [Client.GetPostInsights] (INSTAGRAM_GET_POST_INSIGHTS).
type GetPostInsightsParams struct {
	// Metric: Metrics to retrieve for the media.
	Metric string `json:"metric,omitzero"`
	// Breakdown: Optional dimension used to segment post insights (for example, media_product_type or follow_type).
	Breakdown string `json:"breakdown,omitzero"`
	// IGPostID: Numeric Instagram Media ID from the Graph API (e.g., '17895695668004196'). This must be the numeric ID, NOT the shortcode from Instagram URLs.
	IGPostID string `json:"ig_post_id"`
	// MetricPreset: Preset metric bundle to query (for example, video_basic, image_basic, or reels_basic).
	MetricPreset string `json:"metric_preset,omitzero"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetPostInsights executes INSTAGRAM_GET_POST_INSIGHTS (Get Post Insights (Deprecated)).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) GetPostInsights(ctx context.Context, in GetPostInsightsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGPostID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_post_id is required")
	}
	return c.execute(ctx, SlugGetPostInsights, in)
}

// GetPostStatusParams holds input parameters for [Client.GetPostStatus] (INSTAGRAM_GET_POST_STATUS).
type GetPostStatusParams struct {
	// Fields: Comma-separated fields to request.
	Fields string `json:"fields,omitzero"`
	// CreationID: The media container ID returned from INSTAGRAM_CREATE_MEDIA_CONTAINER action.
	CreationID string `json:"creation_id"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetPostStatus executes INSTAGRAM_GET_POST_STATUS (Get Post Status (Deprecated)).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) GetPostStatus(ctx context.Context, in GetPostStatusParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CreationID) == "" {
		return ToolResult{}, nil, errors.New("instagram: creation_id is required")
	}
	return c.execute(ctx, SlugGetPostStatus, in)
}

// GetUserInfoParams holds input parameters for [Client.GetUserInfo] (INSTAGRAM_GET_USER_INFO).
type GetUserInfoParams struct {
	// Fields: Optional exact comma-separated projection of Instagram user fields.
	Fields string `json:"fields,omitzero"`
	// IGUserID: Instagram Business Account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetUserInfo executes INSTAGRAM_GET_USER_INFO (Get User Info).
func (c *Client) GetUserInfo(ctx context.Context, in GetUserInfoParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetUserInfo, in)
}

// GetUserInsightsParams holds input parameters for [Client.GetUserInsights] (INSTAGRAM_GET_USER_INSIGHTS).
type GetUserInsightsParams struct {
	// Since: Start of time range (inclusive) as a Unix timestamp (seconds).
	Since *int64 `json:"since,omitzero"`
	// Until: End of time range (inclusive) as a Unix timestamp (seconds).
	Until *int64 `json:"until,omitzero"`
	// Metric: List or comma-separated metrics.
	Metric []json.RawMessage `json:"metric,omitzero"`
	// Period: Aggregation period for user insights (for example, day, week, days_28, or lifetime).
	Period string `json:"period,omitzero"`
	// Breakdown: Optional dimension used to segment user insights (for example, media_product_type or follow_type).
	Breakdown string `json:"breakdown,omitzero"`
	// Timeframe: Optional rolling timeframe for demographic or audience metrics (for example, last_14_days, last_30_days, or last_90_days).
	Timeframe string `json:"timeframe,omitzero"`
	// IGUserID: Instagram Business Account ID - must be a numeric ID (e.g., '17841400008460056'). Content API IDs with 'ca_' prefix are not supported. Optional.
	IGUserID string `json:"ig_user_id,omitzero"`
	// MetricType: Metric aggregation type accepted by the Graph API (for example, time_series or total_value).
	MetricType string `json:"metric_type,omitzero"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetUserInsights executes INSTAGRAM_GET_USER_INSIGHTS (Get User Insights).
func (c *Client) GetUserInsights(ctx context.Context, in GetUserInsightsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetUserInsights, in)
}

// ListMediaParams holds input parameters for [Client.ListMedia] (INSTAGRAM_GET_USER_MEDIA).
type ListMediaParams struct {
	// After: Cursor for pagination - get media after this cursor Chain calls using `paging.cursors.after` from the response to paginate; set an upper bound.
	After string `json:"after,omitzero"`
	// Limit: Number of media items to return (max 100) A single call may not return all media; paginate via `after` for complete results.
	Limit *int64 `json:"limit,omitzero"`
	// IGUserID: Numeric Instagram Business Account ID (NOT username).
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ListMedia executes INSTAGRAM_GET_USER_MEDIA (Get User Media (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) ListMedia(ctx context.Context, in ListMediaParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListMedia, in)
}

// GetWelcomeFlowParams holds input parameters for [Client.GetWelcomeFlow] (INSTAGRAM_GET_WELCOME_MESSAGE_FLOW).
type GetWelcomeFlowParams struct {
	// FlowID: Welcome message flow ID.
	FlowID string `json:"flow_id"`
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// GetWelcomeFlow executes INSTAGRAM_GET_WELCOME_MESSAGE_FLOW (Get Welcome Message Flow).
func (c *Client) GetWelcomeFlow(ctx context.Context, in GetWelcomeFlowParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FlowID) == "" {
		return ToolResult{}, nil, errors.New("instagram: flow_id is required")
	}
	return c.execute(ctx, SlugGetWelcomeFlow, in)
}

// ListConversationsParams holds input parameters for [Client.ListConversations] (INSTAGRAM_LIST_ALL_CONVERSATIONS).
type ListConversationsParams struct {
	// After: Forward-pagination cursor from paging.cursors.after in the previous response; omit for the first page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of conversations to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Optional exact comma-separated projection for each conversation.
	Fields string `json:"fields,omitzero"`
	// UserID: Optional Instagram-scoped user ID (IGSID) to find the conversation with a specific person.
	UserID string `json:"user_id,omitzero"`
	// Platform: Platform to filter conversations.
	Platform string `json:"platform,omitzero"`
	// IGUserID: Instagram Business/Creator Account ID whose conversations to list.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ListConversations executes INSTAGRAM_LIST_ALL_CONVERSATIONS (List All Conversations).
func (c *Client) ListConversations(ctx context.Context, in ListConversationsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListConversations, in)
}

// ListMessagesParams holds input parameters for [Client.ListMessages] (INSTAGRAM_LIST_ALL_MESSAGES).
type ListMessagesParams struct {
	// After: Cursor for pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of messages to return.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Exact comma-separated projection for each message.
	Fields string `json:"fields,omitzero"`
	// ConversationID: Unique identifier for the Instagram conversation.
	ConversationID string `json:"conversation_id"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ListMessages executes INSTAGRAM_LIST_ALL_MESSAGES (List All Messages).
func (c *Client) ListMessages(ctx context.Context, in ListMessagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ConversationID) == "" {
		return ToolResult{}, nil, errors.New("instagram: conversation_id is required")
	}
	return c.execute(ctx, SlugListMessages, in)
}

// ListSubscribedAppsParams holds input parameters for [Client.ListSubscribedApps] (INSTAGRAM_LIST_SUBSCRIBED_APPS).
type ListSubscribedAppsParams struct {
	// GraphAPIVersion: Meta Graph API version to use (for example, 'v26.0'). Defaults to 'v26.0'.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ListSubscribedApps executes INSTAGRAM_LIST_SUBSCRIBED_APPS (List Subscribed Apps).
func (c *Client) ListSubscribedApps(ctx context.Context, in ListSubscribedAppsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListSubscribedApps, in)
}

// ListWelcomeFlowsParams holds input parameters for [Client.ListWelcomeFlows] (INSTAGRAM_LIST_WELCOME_MESSAGE_FLOWS).
type ListWelcomeFlowsParams struct {
	// After: Forward pagination cursor.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of flows to return.
	Limit *int64 `json:"limit,omitzero"`
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ListWelcomeFlows executes INSTAGRAM_LIST_WELCOME_MESSAGE_FLOWS (List Welcome Message Flows).
func (c *Client) ListWelcomeFlows(ctx context.Context, in ListWelcomeFlowsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListWelcomeFlows, in)
}

// MarkSeenParams holds input parameters for [Client.MarkSeen] (INSTAGRAM_MARK_SEEN).
type MarkSeenParams struct {
	// IGUserID: Instagram Business Account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-Scoped User ID (IGSID) of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use (e.g., 'v21.0').
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// MarkSeen executes INSTAGRAM_MARK_SEEN (Mark Seen).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) MarkSeen(ctx context.Context, in MarkSeenParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("instagram: recipient_id is required")
	}
	return c.execute(ctx, SlugMarkSeen, in)
}

// CreateCommentReplyParams holds input parameters for [Client.CreateCommentReply] (INSTAGRAM_POST_IG_COMMENT_REPLIES).
type CreateCommentReplyParams struct {
	// Message: The text content of the reply to be posted.
	Message string `json:"message"`
	// IGCommentID: The unique identifier of the Instagram comment to which you want to reply.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// CreateCommentReply executes INSTAGRAM_POST_IG_COMMENT_REPLIES (Post IG Comment Replies).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateCommentReply(ctx context.Context, in CreateCommentReplyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Message) == "" {
		return ToolResult{}, nil, errors.New("instagram: message is required")
	}
	if strings.TrimSpace(in.IGCommentID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_comment_id is required")
	}
	return c.execute(ctx, SlugCreateCommentReply, in)
}

// CreateCommentParams holds input parameters for [Client.CreateComment] (INSTAGRAM_POST_IG_MEDIA_COMMENTS).
type CreateCommentParams struct {
	// Message: The text content of the comment to be posted on the media object.
	Message string `json:"message"`
	// IGMediaID: The unique identifier of the Instagram media object where the comment will be posted.
	IGMediaID string `json:"ig_media_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// CreateComment executes INSTAGRAM_POST_IG_MEDIA_COMMENTS (Post IG Media Comments).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Message) == "" {
		return ToolResult{}, nil, errors.New("instagram: message is required")
	}
	if strings.TrimSpace(in.IGMediaID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_media_id is required")
	}
	return c.execute(ctx, SlugCreateComment, in)
}

// CreateMediaParams holds input parameters for [Client.CreateMedia] (INSTAGRAM_POST_IG_USER_MEDIA).
type CreateMediaParams struct {
	// Caption: Caption text for the post.
	Caption string `json:"caption,omitzero"`
	// AltText: Custom accessibility alt text for a single image or an image carousel child.
	AltText string `json:"alt_text,omitzero"`
	// Children: For carousel posts - array of container IDs (2-20 items) from previously created media containers.
	Children []string `json:"children,omitzero"`
	// CoverURL: For Reels - MUST be a valid HTTP/HTTPS URL pointing to a custom cover image that Meta can fetch.
	CoverURL string `json:"cover_url,omitzero"`
	// ImageURL: MUST be a valid HTTP/HTTPS URL pointing to a JPEG image file that Meta can fetch.
	ImageURL string `json:"image_url,omitzero"`
	// UserTags: Array of user tag objects for tagging public Instagram accounts.
	UserTags []json.RawMessage `json:"user_tags,omitzero"`
	// VideoURL: MUST be a valid HTTP/HTTPS URL pointing to a video or Reel MP4 file that Meta can fetch.
	VideoURL string `json:"video_url,omitzero"`
	// AudioName: For Reels - custom name for the audio track (default: 'Original Audio').
	AudioName string `json:"audio_name,omitzero"`
	// IGUserID: The unique identifier of the Instagram Business account (IG User ID) to create media for.
	IGUserID string `json:"ig_user_id"`
	// ImageFile: Image file to upload.
	ImageFile json.RawMessage `json:"image_file,omitzero"`
	// MediaType: Media type for the container, such as IMAGE, VIDEO, REELS, STORIES, or CAROUSEL.
	MediaType string `json:"media_type,omitzero"`
	// VideoFile: Video file to upload.
	VideoFile json.RawMessage `json:"video_file,omitzero"`
	// LocationID: Facebook Page ID of a location to tag.
	LocationID string `json:"location_id,omitzero"`
	// ThumbOffset: For videos/Reels - millisecond offset for thumbnail frame (default: 0).
	ThumbOffset *int64 `json:"thumb_offset,omitzero"`
	// TrialParams: Trial Reel settings accepted by Instagram, such as the graduation strategy.
	TrialParams json.RawMessage `json:"trial_params,omitzero"`
	// Collaborators: Up to 3 Instagram usernames to invite as collaborators.
	Collaborators []json.RawMessage `json:"collaborators,omitzero"`
	// ShareToFeed: For Reels - whether to share to both Feed and Reels tabs.
	ShareToFeed *bool `json:"share_to_feed,omitzero"`
	// IsAiGenerated: Whether this media was generated with AI.
	IsAiGenerated *bool `json:"is_ai_generated,omitzero"`
	// IsCarouselItem: Indicates this container is part of a carousel.
	IsCarouselItem *bool `json:"is_carousel_item,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// CreateMedia executes INSTAGRAM_POST_IG_USER_MEDIA (Post IG User Media).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateMedia(ctx context.Context, in CreateMediaParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGUserID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_user_id is required")
	}
	return c.execute(ctx, SlugCreateMedia, in)
}

// PublishMediaParams holds input parameters for [Client.PublishMedia] (INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH).
type PublishMediaParams struct {
	// IGUserID: Instagram Business Account ID (numeric string) or 'me' for the authenticated user.
	IGUserID string `json:"ig_user_id"`
	// CreationID: Container ID returned by INSTAGRAM_CREATE_MEDIA_CONTAINER (numeric string).
	CreationID string `json:"creation_id"`
	// MaxWaitSeconds: Maximum time in seconds to wait for the container to reach FINISHED status before publishing.
	MaxWaitSeconds *int64 `json:"max_wait_seconds,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// PollIntervalSeconds: Interval in seconds between status checks while waiting for the container to be ready.
	PollIntervalSeconds *float64 `json:"poll_interval_seconds,omitzero"`
}

// PublishMedia executes INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH (Publish IG User Media).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) PublishMedia(ctx context.Context, in PublishMediaParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGUserID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_user_id is required")
	}
	if strings.TrimSpace(in.CreationID) == "" {
		return ToolResult{}, nil, errors.New("instagram: creation_id is required")
	}
	return c.execute(ctx, SlugPublishMedia, in)
}

// ReplyToMentionParams holds input parameters for [Client.ReplyToMention] (INSTAGRAM_POST_IG_USER_MENTIONS).
type ReplyToMentionParams struct {
	// Message: The text content of your reply to the mention.
	Message string `json:"message"`
	// MediaID: The ID of the Instagram media object (post, photo, video, or carousel) where your account was mentioned.
	MediaID string `json:"media_id"`
	// CommentID: Optional ID of a specific comment where you were mentioned.
	CommentID string `json:"comment_id,omitzero"`
	// IGUserID: The unique identifier of the Instagram Business or Creator account that was mentioned.
	IGUserID string `json:"ig_user_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ReplyToMention executes INSTAGRAM_POST_IG_USER_MENTIONS (Reply to IG User Mentions).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ReplyToMention(ctx context.Context, in ReplyToMentionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Message) == "" {
		return ToolResult{}, nil, errors.New("instagram: message is required")
	}
	if strings.TrimSpace(in.MediaID) == "" {
		return ToolResult{}, nil, errors.New("instagram: media_id is required")
	}
	if strings.TrimSpace(in.IGUserID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_user_id is required")
	}
	return c.execute(ctx, SlugReplyToMention, in)
}

// ReactToMessageParams holds input parameters for [Client.ReactToMessage] (INSTAGRAM_REACT_TO_MESSAGE).
type ReactToMessageParams struct {
	// Action: Reaction action to perform on the message (react or unreact).
	Action string `json:"action,omitzero"`
	// Reaction: Non-empty UTF-8 emoji to add.
	Reaction string `json:"reaction,omitzero"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// MessageID: Message ID to react or unreact to.
	MessageID string `json:"message_id"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ReactToMessage executes INSTAGRAM_REACT_TO_MESSAGE (React To Message).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ReactToMessage(ctx context.Context, in ReactToMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("instagram: message_id is required")
	}
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("instagram: recipient_id is required")
	}
	return c.execute(ctx, SlugReactToMessage, in)
}

// ReplyToCommentParams holds input parameters for [Client.ReplyToComment] (INSTAGRAM_REPLY_TO_COMMENT).
type ReplyToCommentParams struct {
	// Message: Reply message text Must comply with Instagram content policies; overly long or policy-violating text may be rejected.
	Message string `json:"message"`
	// IGCommentID: Instagram Comment ID to reply to Must belong to media owned by the authenticated Instagram account; replies to other accounts' media are not permitted.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: The Facebook Graph API version to use for the request.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// ReplyToComment executes INSTAGRAM_REPLY_TO_COMMENT (Reply To Comment (Deprecated)).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Instagram toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) ReplyToComment(ctx context.Context, in ReplyToCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Message) == "" {
		return ToolResult{}, nil, errors.New("instagram: message is required")
	}
	if strings.TrimSpace(in.IGCommentID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_comment_id is required")
	}
	return c.execute(ctx, SlugReplyToComment, in)
}

// SendAttachmentParams holds input parameters for [Client.SendAttachment] (INSTAGRAM_SEND_ATTACHMENT).
type SendAttachmentParams struct {
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// AttachmentURL: Public URL of the audio, video, or PDF file.
	AttachmentURL string `json:"attachment_url,omitzero"`
	// AttachmentFile: Audio, video, or PDF file to expose through a temporary public URL.
	AttachmentFile json.RawMessage `json:"attachment_file,omitzero"`
	// AttachmentType: Attachment kind to send (audio, video, or file).
	AttachmentType string `json:"attachment_type,omitzero"`
	// GraphAPIVersion: Instagram Graph API version.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}

// SendAttachment executes INSTAGRAM_SEND_ATTACHMENT (Send Attachment).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SendAttachment(ctx context.Context, in SendAttachmentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("instagram: recipient_id is required")
	}
	return c.execute(ctx, SlugSendAttachment, in)
}

// SendButtonTemplateParams holds input parameters for [Client.SendButtonTemplate] (INSTAGRAM_SEND_BUTTON_TEMPLATE).
type SendButtonTemplateParams struct {
	// Text: Text displayed above the buttons.
	Text string `json:"text"`
	// Buttons: Buttons displayed below the text.
	Buttons []json.RawMessage `json:"buttons"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}

// SendButtonTemplate executes INSTAGRAM_SEND_BUTTON_TEMPLATE (Send Button Template).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SendButtonTemplate(ctx context.Context, in SendButtonTemplateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Text) == "" {
		return ToolResult{}, nil, errors.New("instagram: text is required")
	}
	if len(in.Buttons) == 0 {
		return ToolResult{}, nil, errors.New("instagram: buttons is required")
	}
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("instagram: recipient_id is required")
	}
	return c.execute(ctx, SlugSendButtonTemplate, in)
}

// SendGenericTemplateParams holds input parameters for [Client.SendGenericTemplate] (INSTAGRAM_SEND_GENERIC_TEMPLATE).
type SendGenericTemplateParams struct {
	// Elements: Template cards to send.
	Elements []json.RawMessage `json:"elements"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}

// SendGenericTemplate executes INSTAGRAM_SEND_GENERIC_TEMPLATE (Send Generic Template).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SendGenericTemplate(ctx context.Context, in SendGenericTemplateParams) (ToolResult, *composio.Response, error) {
	if len(in.Elements) == 0 {
		return ToolResult{}, nil, errors.New("instagram: elements is required")
	}
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("instagram: recipient_id is required")
	}
	return c.execute(ctx, SlugSendGenericTemplate, in)
}

// SendImageParams holds input parameters for [Client.SendImage] (INSTAGRAM_SEND_IMAGE).
type SendImageParams struct {
	// ImageURL: Publicly accessible URL of the image to send.
	ImageURL string `json:"image_url"`
	// IGUserID: Instagram Business Account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Recipient's IGSID (Instagram Scoped User ID).
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use (e.g., 'v21.0').
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}

// SendImage executes INSTAGRAM_SEND_IMAGE (Send Image).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SendImage(ctx context.Context, in SendImageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ImageURL) == "" {
		return ToolResult{}, nil, errors.New("instagram: image_url is required")
	}
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("instagram: recipient_id is required")
	}
	return c.execute(ctx, SlugSendImage, in)
}

// SendImagesParams holds input parameters for [Client.SendImages] (INSTAGRAM_SEND_IMAGES).
type SendImagesParams struct {
	// Images: Images to send in one message.
	Images []string `json:"images"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}

// SendImages executes INSTAGRAM_SEND_IMAGES (Send Images).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SendImages(ctx context.Context, in SendImagesParams) (ToolResult, *composio.Response, error) {
	if len(in.Images) == 0 {
		return ToolResult{}, nil, errors.New("instagram: images is required")
	}
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("instagram: recipient_id is required")
	}
	return c.execute(ctx, SlugSendImages, in)
}

// SendPrivateReplyParams holds input parameters for [Client.SendPrivateReply] (INSTAGRAM_SEND_PRIVATE_REPLY).
type SendPrivateReplyParams struct {
	// Message: Text to send.
	Message string `json:"message"`
	// IGUserID: Instagram professional account ID sending the private reply.
	IGUserID string `json:"ig_user_id,omitzero"`
	// IGCommentID: Numeric ID of the comment whose author will receive the private reply.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// SendPrivateReply executes INSTAGRAM_SEND_PRIVATE_REPLY (Send Private Reply).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SendPrivateReply(ctx context.Context, in SendPrivateReplyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Message) == "" {
		return ToolResult{}, nil, errors.New("instagram: message is required")
	}
	if strings.TrimSpace(in.IGCommentID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_comment_id is required")
	}
	return c.execute(ctx, SlugSendPrivateReply, in)
}

// SendQuickRepliesParams holds input parameters for [Client.SendQuickReplies] (INSTAGRAM_SEND_QUICK_REPLIES).
type SendQuickRepliesParams struct {
	// Text: Message text above the replies.
	Text string `json:"text"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// QuickReplies: Quick reply choices to display.
	QuickReplies []json.RawMessage `json:"quick_replies"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}

// SendQuickReplies executes INSTAGRAM_SEND_QUICK_REPLIES (Send Quick Replies).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SendQuickReplies(ctx context.Context, in SendQuickRepliesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Text) == "" {
		return ToolResult{}, nil, errors.New("instagram: text is required")
	}
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("instagram: recipient_id is required")
	}
	if len(in.QuickReplies) == 0 {
		return ToolResult{}, nil, errors.New("instagram: quick_replies is required")
	}
	return c.execute(ctx, SlugSendQuickReplies, in)
}

// SendStickerParams holds input parameters for [Client.SendSticker] (INSTAGRAM_SEND_STICKER).
type SendStickerParams struct {
	// Sticker: Instagram sticker to send.
	Sticker string `json:"sticker,omitzero"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}

// SendSticker executes INSTAGRAM_SEND_STICKER (Send Sticker).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SendSticker(ctx context.Context, in SendStickerParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("instagram: recipient_id is required")
	}
	return c.execute(ctx, SlugSendSticker, in)
}

// SendTextMessageParams holds input parameters for [Client.SendTextMessage] (INSTAGRAM_SEND_TEXT_MESSAGE).
type SendTextMessageParams struct {
	// Text: Message text to send.
	Text string `json:"text"`
	// IGUserID: Instagram Business Account ID (optional when using /me/messages).
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Recipient PSID (Instagram-scoped ID) Must be a real PSID obtained from INSTAGRAM_LIST_ALL_CONVERSATIONS or INSTAGRAM_LIST_ALL_MESSAGES .
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// ReplyToMessageID: Message ID (mid) to reply to.
	ReplyToMessageID string `json:"reply_to_message_id,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}

// SendTextMessage executes INSTAGRAM_SEND_TEXT_MESSAGE (Send Text Message).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SendTextMessage(ctx context.Context, in SendTextMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Text) == "" {
		return ToolResult{}, nil, errors.New("instagram: text is required")
	}
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("instagram: recipient_id is required")
	}
	return c.execute(ctx, SlugSendTextMessage, in)
}

// SetCommentHiddenParams holds input parameters for [Client.SetCommentHidden] (INSTAGRAM_SET_COMMENT_HIDDEN).
type SetCommentHiddenParams struct {
	// Hide: True hides the comment; false makes it visible again.
	Hide bool `json:"hide"`
	// IGCommentID: Numeric ID of a comment on media owned by the account.
	IGCommentID string `json:"ig_comment_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// SetCommentHidden executes INSTAGRAM_SET_COMMENT_HIDDEN (Set Comment Hidden).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetCommentHidden(ctx context.Context, in SetCommentHiddenParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGCommentID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_comment_id is required")
	}
	return c.execute(ctx, SlugSetCommentHidden, in)
}

// SetCommentsEnabledParams holds input parameters for [Client.SetCommentsEnabled] (INSTAGRAM_SET_MEDIA_COMMENT_ENABLED).
type SetCommentsEnabledParams struct {
	// IGMediaID: Numeric Graph API ID of owned, published Instagram media.
	IGMediaID string `json:"ig_media_id"`
	// CommentEnabled: True enables new comments; false disables them.
	CommentEnabled bool `json:"comment_enabled"`
	// GraphAPIVersion: Meta Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// SetCommentsEnabled executes INSTAGRAM_SET_MEDIA_COMMENT_ENABLED (Set Media Comment Availability).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetCommentsEnabled(ctx context.Context, in SetCommentsEnabledParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGMediaID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_media_id is required")
	}
	return c.execute(ctx, SlugSetCommentsEnabled, in)
}

// SetPersistentMenuParams holds input parameters for [Client.SetPersistentMenu] (INSTAGRAM_SET_PERSISTENT_MENU).
type SetPersistentMenuParams struct {
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// PersistentMenu: Default and optional localized menu definitions.
	PersistentMenu []json.RawMessage `json:"persistent_menu"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// SetPersistentMenu executes INSTAGRAM_SET_PERSISTENT_MENU (Set Persistent Menu).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetPersistentMenu(ctx context.Context, in SetPersistentMenuParams) (ToolResult, *composio.Response, error) {
	if len(in.PersistentMenu) == 0 {
		return ToolResult{}, nil, errors.New("instagram: persistent_menu is required")
	}
	return c.execute(ctx, SlugSetPersistentMenu, in)
}

// SetTypingIndicatorParams holds input parameters for [Client.SetTypingIndicator] (INSTAGRAM_SET_TYPING_INDICATOR).
type SetTypingIndicatorParams struct {
	// IsTyping: True to show, false to hide the indicator.
	IsTyping bool `json:"is_typing"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// SetTypingIndicator executes INSTAGRAM_SET_TYPING_INDICATOR (Set Typing Indicator).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetTypingIndicator(ctx context.Context, in SetTypingIndicatorParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("instagram: recipient_id is required")
	}
	return c.execute(ctx, SlugSetTypingIndicator, in)
}

// SharePostInMessageParams holds input parameters for [Client.SharePostInMessage] (INSTAGRAM_SHARE_POST_IN_MESSAGE).
type SharePostInMessageParams struct {
	// IGPostID: ID of a published post owned by the business.
	IGPostID string `json:"ig_post_id"`
	// IGUserID: Instagram professional account ID; defaults to me.
	IGUserID string `json:"ig_user_id,omitzero"`
	// RecipientID: Instagram-scoped ID of the recipient.
	RecipientID string `json:"recipient_id"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// UseHumanAgentTag: Use Meta's HUMAN_AGENT message tag for an eligible human reply.
	UseHumanAgentTag *bool `json:"use_human_agent_tag,omitzero"`
}

// SharePostInMessage executes INSTAGRAM_SHARE_POST_IN_MESSAGE (Share Post In Message).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SharePostInMessage(ctx context.Context, in SharePostInMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGPostID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_post_id is required")
	}
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("instagram: recipient_id is required")
	}
	return c.execute(ctx, SlugSharePostInMessage, in)
}

// UpdateMessengerProfileParams holds input parameters for [Client.UpdateMessengerProfile] (INSTAGRAM_UPDATE_MESSENGER_PROFILE).
type UpdateMessengerProfileParams struct {
	// Locale: Locale for ice_breakers.
	Locale string `json:"locale,omitzero"`
	// IGUserID: Instagram Business Account ID whose messenger profile will be updated.
	IGUserID string `json:"ig_user_id"`
	// IceBreakers: Array of ice breaker objects to configure for the messenger profile.
	IceBreakers []json.RawMessage `json:"ice_breakers"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// LocalizedIceBreakers: Optional additional locale-specific ice breaker sets.
	LocalizedIceBreakers []json.RawMessage `json:"localized_ice_breakers,omitzero"`
}

// UpdateMessengerProfile executes INSTAGRAM_UPDATE_MESSENGER_PROFILE (Update Messenger Profile).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateMessengerProfile(ctx context.Context, in UpdateMessengerProfileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGUserID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_user_id is required")
	}
	if len(in.IceBreakers) == 0 {
		return ToolResult{}, nil, errors.New("instagram: ice_breakers is required")
	}
	return c.execute(ctx, SlugUpdateMessengerProfile, in)
}

// UpdateWelcomeFlowParams holds input parameters for [Client.UpdateWelcomeFlow] (INSTAGRAM_UPDATE_WELCOME_MESSAGE_FLOW).
type UpdateWelcomeFlowParams struct {
	// Name: New name for the welcome message flow.
	Name string `json:"name,omitzero"`
	// FlowID: Welcome message flow ID.
	FlowID string `json:"flow_id"`
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id,omitzero"`
	// GraphAPIVersion: Instagram Graph API version to use.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
	// EligiblePlatforms: Replacement platforms where the flow can be used.
	EligiblePlatforms []json.RawMessage `json:"eligible_platforms,omitzero"`
	// WelcomeMessageFlow: Replacement welcome message steps.
	WelcomeMessageFlow []json.RawMessage `json:"welcome_message_flow,omitzero"`
}

// UpdateWelcomeFlow executes INSTAGRAM_UPDATE_WELCOME_MESSAGE_FLOW (Update Welcome Message Flow).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateWelcomeFlow(ctx context.Context, in UpdateWelcomeFlowParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FlowID) == "" {
		return ToolResult{}, nil, errors.New("instagram: flow_id is required")
	}
	return c.execute(ctx, SlugUpdateWelcomeFlow, in)
}

// UploadAttachmentParams holds input parameters for [Client.UploadAttachment] (INSTAGRAM_UPLOAD_MESSAGE_ATTACHMENT).
type UploadAttachmentParams struct {
	// ImageURL: Public URL of the image to upload for reuse.
	ImageURL string `json:"image_url,omitzero"`
	// IGUserID: Instagram professional account ID.
	IGUserID string `json:"ig_user_id"`
	// ImageFile: Image file to expose through a temporary public URL and upload.
	ImageFile json.RawMessage `json:"image_file,omitzero"`
	// GraphAPIVersion: Instagram Graph API version.
	GraphAPIVersion string `json:"graph_api_version,omitzero"`
}

// UploadAttachment executes INSTAGRAM_UPLOAD_MESSAGE_ATTACHMENT (Upload Message Attachment).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadAttachment(ctx context.Context, in UploadAttachmentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.IGUserID) == "" {
		return ToolResult{}, nil, errors.New("instagram: ig_user_id is required")
	}
	return c.execute(ctx, SlugUploadAttachment, in)
}
