package facebook

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Facebook toolkit.
const (
	// SlugAddPageLocation is the Composio tool slug for Add Page Location.
	SlugAddPageLocation = "FACEBOOK_ADD_PAGE_LOCATION"
	// SlugAssignPageAgency is the Composio tool slug for Assign Page Agency.
	SlugAssignPageAgency = "FACEBOOK_ASSIGN_PAGE_AGENCY"
	// SlugAssignPageTask is the Composio tool slug for Assign Page Task.
	SlugAssignPageTask = "FACEBOOK_ASSIGN_PAGE_TASK"
	// SlugBlockPageUsers is the Composio tool slug for Block Page Users.
	SlugBlockPageUsers = "FACEBOOK_BLOCK_PAGE_USERS"
	// SlugConfigureMessengerNLP is the Composio tool slug for Configure Messenger NLP.
	SlugConfigureMessengerNLP = "FACEBOOK_CONFIGURE_MESSENGER_NLP"
	// SlugCreateAd is the Composio tool slug for Create Ad.
	SlugCreateAd = "FACEBOOK_CREATE_AD"
	// SlugCreateAdCreative is the Composio tool slug for Create Ad Creative.
	SlugCreateAdCreative = "FACEBOOK_CREATE_AD_CREATIVE"
	// SlugCreateAdSet is the Composio tool slug for Create Ad Set.
	SlugCreateAdSet = "FACEBOOK_CREATE_AD_SET"
	// SlugCreateBusiness is the Composio tool slug for Create Business.
	SlugCreateBusiness = "FACEBOOK_CREATE_BUSINESS"
	// SlugCreateComment is the Composio tool slug for Create Comment.
	SlugCreateComment = "FACEBOOK_CREATE_COMMENT"
	// SlugCreateMessengerPersona is the Composio tool slug for Create Messenger Persona.
	SlugCreateMessengerPersona = "FACEBOOK_CREATE_MESSENGER_PERSONA"
	// SlugCreateMultiPhotoPost is the Composio tool slug for Create Multi-Photo Post.
	SlugCreateMultiPhotoPost = "FACEBOOK_CREATE_MULTI_PHOTO_POST"
	// SlugCreatePageCanvas is the Composio tool slug for Create Page Canvas.
	SlugCreatePageCanvas = "FACEBOOK_CREATE_PAGE_CANVAS"
	// SlugCreatePageCanvasElement is the Composio tool slug for Create Page Canvas Element.
	SlugCreatePageCanvasElement = "FACEBOOK_CREATE_PAGE_CANVAS_ELEMENT"
	// SlugCreatePageImageCopyright is the Composio tool slug for Create Page Image Copyright.
	SlugCreatePageImageCopyright = "FACEBOOK_CREATE_PAGE_IMAGE_COPYRIGHT"
	// SlugCreatePageLeadForm is the Composio tool slug for Create Page Lead Form.
	SlugCreatePageLeadForm = "FACEBOOK_CREATE_PAGE_LEAD_FORM"
	// SlugCreatePageLiveVideo is the Composio tool slug for Create Page Live Video.
	SlugCreatePageLiveVideo = "FACEBOOK_CREATE_PAGE_LIVE_VIDEO"
	// SlugCreatePageMessageTemplate is the Composio tool slug for Create Page Message Template.
	SlugCreatePageMessageTemplate = "FACEBOOK_CREATE_PAGE_MESSAGE_TEMPLATE"
	// SlugCreatePhotoPost is the Composio tool slug for Create Photo Post.
	SlugCreatePhotoPost = "FACEBOOK_CREATE_PHOTO_POST"
	// SlugCreatePost is the Composio tool slug for Create Post.
	SlugCreatePost = "FACEBOOK_CREATE_POST"
	// SlugCreateVideoPost is the Composio tool slug for Create Video Post.
	SlugCreateVideoPost = "FACEBOOK_CREATE_VIDEO_POST"
	// SlugDeleteComment is the Composio tool slug for Delete Comment.
	SlugDeleteComment = "FACEBOOK_DELETE_COMMENT"
	// SlugDeleteMessengerPersona is the Composio tool slug for Delete Messenger Persona.
	SlugDeleteMessengerPersona = "FACEBOOK_DELETE_MESSENGER_PERSONA"
	// SlugDeleteMessengerProfileProperties is the Composio tool slug for Delete Messenger Profile Properties.
	SlugDeleteMessengerProfileProperties = "FACEBOOK_DELETE_MESSENGER_PROFILE_PROPERTIES"
	// SlugDeletePageMessageTemplate is the Composio tool slug for Delete Page Message Template.
	SlugDeletePageMessageTemplate = "FACEBOOK_DELETE_PAGE_MESSAGE_TEMPLATE"
	// SlugDeletePost is the Composio tool slug for Delete Post.
	SlugDeletePost = "FACEBOOK_DELETE_POST"
	// SlugExtendMessengerThreadControl is the Composio tool slug for Extend Messenger Thread Control.
	SlugExtendMessengerThreadControl = "FACEBOOK_EXTEND_MESSENGER_THREAD_CONTROL"
	// SlugGenerateAdPreview is the Composio tool slug for Generate Ad Preview.
	SlugGenerateAdPreview = "FACEBOOK_GENERATE_AD_PREVIEW"
	// SlugGetAdAccountDeliveryEstimate is the Composio tool slug for Get Ad Account Delivery Estimate.
	SlugGetAdAccountDeliveryEstimate = "FACEBOOK_GET_AD_ACCOUNT_DELIVERY_ESTIMATE"
	// SlugGetAdInsights is the Composio tool slug for Get Ad Insights.
	SlugGetAdInsights = "FACEBOOK_GET_AD_INSIGHTS"
	// SlugGetAdSetDeliveryEstimate is the Composio tool slug for Get Ad Set Delivery Estimate.
	SlugGetAdSetDeliveryEstimate = "FACEBOOK_GET_AD_SET_DELIVERY_ESTIMATE"
	// SlugGetComment is the Composio tool slug for Get Comment.
	SlugGetComment = "FACEBOOK_GET_COMMENT"
	// SlugGetComments is the Composio tool slug for Get Comments.
	SlugGetComments = "FACEBOOK_GET_COMMENTS"
	// SlugGetConversationMessages is the Composio tool slug for Get Conversation Messages.
	SlugGetConversationMessages = "FACEBOOK_GET_CONVERSATION_MESSAGES"
	// SlugGetCurrentUser is the Composio tool slug for Get Current User.
	SlugGetCurrentUser = "FACEBOOK_GET_CURRENT_USER"
	// SlugGetGraphObject is the Composio tool slug for Get Graph Object.
	SlugGetGraphObject = "FACEBOOK_GET_GRAPH_OBJECT"
	// SlugGetGraphObjects is the Composio tool slug for Get Graph Objects.
	SlugGetGraphObjects = "FACEBOOK_GET_GRAPH_OBJECTS"
	// SlugGetMessageDetails is the Composio tool slug for Get Message Details.
	SlugGetMessageDetails = "FACEBOOK_GET_MESSAGE_DETAILS"
	// SlugGetMessengerCallPermissions is the Composio tool slug for Get Messenger Call Permissions.
	SlugGetMessengerCallPermissions = "FACEBOOK_GET_MESSENGER_CALL_PERMISSIONS"
	// SlugGetMessengerCallSettings is the Composio tool slug for Get Messenger Call Settings.
	SlugGetMessengerCallSettings = "FACEBOOK_GET_MESSENGER_CALL_SETTINGS"
	// SlugGetMessengerPersona is the Composio tool slug for Get Messenger Persona.
	SlugGetMessengerPersona = "FACEBOOK_GET_MESSENGER_PERSONA"
	// SlugGetMessengerProfile is the Composio tool slug for Get Messenger Profile.
	SlugGetMessengerProfile = "FACEBOOK_GET_MESSENGER_PROFILE"
	// SlugGetMessengerThreadOwner is the Composio tool slug for Get Messenger Thread Owner.
	SlugGetMessengerThreadOwner = "FACEBOOK_GET_MESSENGER_THREAD_OWNER"
	// SlugGetPageChatPlugin is the Composio tool slug for Get Page Chat Plugin.
	SlugGetPageChatPlugin = "FACEBOOK_GET_PAGE_CHAT_PLUGIN"
	// SlugGetPageConfiguration is the Composio tool slug for Get Page Configuration.
	SlugGetPageConfiguration = "FACEBOOK_GET_PAGE_CONFIGURATION"
	// SlugGetPageConversations is the Composio tool slug for Get Page Conversations.
	SlugGetPageConversations = "FACEBOOK_GET_PAGE_CONVERSATIONS"
	// SlugGetPageCustomUserSettings is the Composio tool slug for Get Page Custom User Settings.
	SlugGetPageCustomUserSettings = "FACEBOOK_GET_PAGE_CUSTOM_USER_SETTINGS"
	// SlugGetPageDetails is the Composio tool slug for Get Page Details.
	SlugGetPageDetails = "FACEBOOK_GET_PAGE_DETAILS"
	// SlugGetPageInsights is the Composio tool slug for Get Page Insights.
	SlugGetPageInsights = "FACEBOOK_GET_PAGE_INSIGHTS"
	// SlugGetPageMessagingFeatureReview is the Composio tool slug for Get Page Messaging Feature Review.
	SlugGetPageMessagingFeatureReview = "FACEBOOK_GET_PAGE_MESSAGING_FEATURE_REVIEW"
	// SlugGetPageMessagingOptimizationEligibility is the Composio tool slug for Get Page Messaging Optimization Eligibility.
	SlugGetPageMessagingOptimizationEligibility = "FACEBOOK_GET_PAGE_MESSAGING_OPTIMIZATION_ELIGIBILITY"
	// SlugGetPagePhotos is the Composio tool slug for Get Page Photos.
	SlugGetPagePhotos = "FACEBOOK_GET_PAGE_PHOTOS"
	// SlugGetPagePosts is the Composio tool slug for Get Page Posts.
	SlugGetPagePosts = "FACEBOOK_GET_PAGE_POSTS"
	// SlugGetPageProfilePicture is the Composio tool slug for Get Page Profile Picture.
	SlugGetPageProfilePicture = "FACEBOOK_GET_PAGE_PROFILE_PICTURE"
	// SlugGetPageRoles is the Composio tool slug for Get Page Roles.
	SlugGetPageRoles = "FACEBOOK_GET_PAGE_ROLES"
	// SlugGetPageShopSetupStatus is the Composio tool slug for Get Page Shop Setup Status.
	SlugGetPageShopSetupStatus = "FACEBOOK_GET_PAGE_SHOP_SETUP_STATUS"
	// SlugGetPageTaggedPosts is the Composio tool slug for Get Page Tagged Posts.
	SlugGetPageTaggedPosts = "FACEBOOK_GET_PAGE_TAGGED_POSTS"
	// SlugGetPageVideos is the Composio tool slug for Get Page Videos.
	SlugGetPageVideos = "FACEBOOK_GET_PAGE_VIDEOS"
	// SlugGetPost is the Composio tool slug for Get Post.
	SlugGetPost = "FACEBOOK_GET_POST"
	// SlugGetPostInsights is the Composio tool slug for Get Post Insights.
	SlugGetPostInsights = "FACEBOOK_GET_POST_INSIGHTS"
	// SlugGetPostReactions is the Composio tool slug for Get Post Reactions.
	SlugGetPostReactions = "FACEBOOK_GET_POST_REACTIONS"
	// SlugGetResumableUploadOffset is the Composio tool slug for Get Resumable Upload Offset.
	SlugGetResumableUploadOffset = "FACEBOOK_GET_RESUMABLE_UPLOAD_OFFSET"
	// SlugGetScheduledPosts is the Composio tool slug for Get Scheduled Posts.
	SlugGetScheduledPosts = "FACEBOOK_GET_SCHEDULED_POSTS"
	// SlugGetUserPages is the Composio tool slug for Get User Pages (Deprecated).
	SlugGetUserPages = "FACEBOOK_GET_USER_PAGES"
	// SlugLikePostOrComment is the Composio tool slug for Add Reaction.
	SlugLikePostOrComment = "FACEBOOK_LIKE_POST_OR_COMMENT"
	// SlugListAdAccountCampaigns is the Composio tool slug for List Ad Account Campaigns.
	SlugListAdAccountCampaigns = "FACEBOOK_LIST_AD_ACCOUNT_CAMPAIGNS"
	// SlugListAdAccounts is the Composio tool slug for List Ad Accounts.
	SlugListAdAccounts = "FACEBOOK_LIST_AD_ACCOUNTS"
	// SlugListAds is the Composio tool slug for List Ads.
	SlugListAds = "FACEBOOK_LIST_ADS"
	// SlugListAlbumPhotos is the Composio tool slug for List Album Photos.
	SlugListAlbumPhotos = "FACEBOOK_LIST_ALBUM_PHOTOS"
	// SlugListAssignedAdAccounts is the Composio tool slug for List Assigned Ad Accounts.
	SlugListAssignedAdAccounts = "FACEBOOK_LIST_ASSIGNED_AD_ACCOUNTS"
	// SlugListBusinessAdAccounts is the Composio tool slug for List Business Ad Accounts.
	SlugListBusinessAdAccounts = "FACEBOOK_LIST_BUSINESS_AD_ACCOUNTS"
	// SlugListBusinesses is the Composio tool slug for List Businesses.
	SlugListBusinesses = "FACEBOOK_LIST_BUSINESSES"
	// SlugListClientPages is the Composio tool slug for List Client Pages.
	SlugListClientPages = "FACEBOOK_LIST_CLIENT_PAGES"
	// SlugListGlobalBrandChildPages is the Composio tool slug for List Global Brand Child Pages.
	SlugListGlobalBrandChildPages = "FACEBOOK_LIST_GLOBAL_BRAND_CHILD_PAGES"
	// SlugListManagedPages is the Composio tool slug for List Managed Pages.
	SlugListManagedPages = "FACEBOOK_LIST_MANAGED_PAGES"
	// SlugListMessengerLeadForms is the Composio tool slug for List Messenger Lead Forms.
	SlugListMessengerLeadForms = "FACEBOOK_LIST_MESSENGER_LEAD_FORMS"
	// SlugListMessengerPersonas is the Composio tool slug for List Messenger Personas.
	SlugListMessengerPersonas = "FACEBOOK_LIST_MESSENGER_PERSONAS"
	// SlugListObjectAttachments is the Composio tool slug for List Object Attachments.
	SlugListObjectAttachments = "FACEBOOK_LIST_OBJECT_ATTACHMENTS"
	// SlugListObjectLikes is the Composio tool slug for List Object Likes.
	SlugListObjectLikes = "FACEBOOK_LIST_OBJECT_LIKES"
	// SlugListOwnedAdAccounts is the Composio tool slug for List Owned Ad Accounts.
	SlugListOwnedAdAccounts = "FACEBOOK_LIST_OWNED_AD_ACCOUNTS"
	// SlugListOwnedPages is the Composio tool slug for List Owned Pages.
	SlugListOwnedPages = "FACEBOOK_LIST_OWNED_PAGES"
	// SlugListPageAdsPosts is the Composio tool slug for List Page Ads Posts.
	SlugListPageAdsPosts = "FACEBOOK_LIST_PAGE_ADS_POSTS"
	// SlugListPageAgencies is the Composio tool slug for List Page Agencies.
	SlugListPageAgencies = "FACEBOOK_LIST_PAGE_AGENCIES"
	// SlugListPageAlbums is the Composio tool slug for List Page Albums.
	SlugListPageAlbums = "FACEBOOK_LIST_PAGE_ALBUMS"
	// SlugListPageAssignedUsers is the Composio tool slug for List Page Assigned Users.
	SlugListPageAssignedUsers = "FACEBOOK_LIST_PAGE_ASSIGNED_USERS"
	// SlugListPageAuthoredPosts is the Composio tool slug for List Page-Authored Posts.
	SlugListPageAuthoredPosts = "FACEBOOK_LIST_PAGE_AUTHORED_POSTS"
	// SlugListPageBlockedUsers is the Composio tool slug for List Page Blocked Users.
	SlugListPageBlockedUsers = "FACEBOOK_LIST_PAGE_BLOCKED_USERS"
	// SlugListPageCallToActions is the Composio tool slug for List Page Call To Actions.
	SlugListPageCallToActions = "FACEBOOK_LIST_PAGE_CALL_TO_ACTIONS"
	// SlugListPageCanvasElements is the Composio tool slug for List Page Canvas Elements.
	SlugListPageCanvasElements = "FACEBOOK_LIST_PAGE_CANVAS_ELEMENTS"
	// SlugListPageCanvases is the Composio tool slug for List Page Canvases.
	SlugListPageCanvases = "FACEBOOK_LIST_PAGE_CANVASES"
	// SlugListPageCrosspostPages is the Composio tool slug for List Page Crosspost Pages.
	SlugListPageCrosspostPages = "FACEBOOK_LIST_PAGE_CROSSPOST_PAGES"
	// SlugListPageCustomLabels is the Composio tool slug for List Page Custom Labels.
	SlugListPageCustomLabels = "FACEBOOK_LIST_PAGE_CUSTOM_LABELS"
	// SlugListPageEvents is the Composio tool slug for List Page Events.
	SlugListPageEvents = "FACEBOOK_LIST_PAGE_EVENTS"
	// SlugListPageImageCopyrights is the Composio tool slug for List Page Image Copyrights.
	SlugListPageImageCopyrights = "FACEBOOK_LIST_PAGE_IMAGE_COPYRIGHTS"
	// SlugListPageLeadgenForms is the Composio tool slug for List Page Leadgen Forms.
	SlugListPageLeadgenForms = "FACEBOOK_LIST_PAGE_LEADGEN_FORMS"
	// SlugListPageLikedPages is the Composio tool slug for List Page Liked Pages.
	SlugListPageLikedPages = "FACEBOOK_LIST_PAGE_LIKED_PAGES"
	// SlugListPageLocations is the Composio tool slug for List Page Locations.
	SlugListPageLocations = "FACEBOOK_LIST_PAGE_LOCATIONS"
	// SlugListPageMediaFingerprints is the Composio tool slug for List Page Media Fingerprints.
	SlugListPageMediaFingerprints = "FACEBOOK_LIST_PAGE_MEDIA_FINGERPRINTS"
	// SlugListPageMessageTemplates is the Composio tool slug for List Page Message Templates.
	SlugListPageMessageTemplates = "FACEBOOK_LIST_PAGE_MESSAGE_TEMPLATES"
	// SlugListPageProductCatalogs is the Composio tool slug for List Page Product Catalogs.
	SlugListPageProductCatalogs = "FACEBOOK_LIST_PAGE_PRODUCT_CATALOGS"
	// SlugListPageRecommendations is the Composio tool slug for List Page Recommendations.
	SlugListPageRecommendations = "FACEBOOK_LIST_PAGE_RECOMMENDATIONS"
	// SlugListPageReels is the Composio tool slug for List Page Reels.
	SlugListPageReels = "FACEBOOK_LIST_PAGE_REELS"
	// SlugListPageStories is the Composio tool slug for List Page Stories.
	SlugListPageStories = "FACEBOOK_LIST_PAGE_STORIES"
	// SlugListPageSubscribedApps is the Composio tool slug for List Page Subscribed Apps.
	SlugListPageSubscribedApps = "FACEBOOK_LIST_PAGE_SUBSCRIBED_APPS"
	// SlugListPageTabs is the Composio tool slug for List Page Tabs.
	SlugListPageTabs = "FACEBOOK_LIST_PAGE_TABS"
	// SlugListPageVideoPlaylists is the Composio tool slug for List Page Video Playlists.
	SlugListPageVideoPlaylists = "FACEBOOK_LIST_PAGE_VIDEO_PLAYLISTS"
	// SlugListPageVisitorPosts is the Composio tool slug for List Page Visitor Posts.
	SlugListPageVisitorPosts = "FACEBOOK_LIST_PAGE_VISITOR_POSTS"
	// SlugListPermissions is the Composio tool slug for List Permissions.
	SlugListPermissions = "FACEBOOK_LIST_PERMISSIONS"
	// SlugListPublishedPagePosts is the Composio tool slug for List Published Page Posts.
	SlugListPublishedPagePosts = "FACEBOOK_LIST_PUBLISHED_PAGE_POSTS"
	// SlugListVideoCaptions is the Composio tool slug for List Video Captions.
	SlugListVideoCaptions = "FACEBOOK_LIST_VIDEO_CAPTIONS"
	// SlugListVideoTags is the Composio tool slug for List Video Tags.
	SlugListVideoTags = "FACEBOOK_LIST_VIDEO_TAGS"
	// SlugListVideoThumbnails is the Composio tool slug for List Video Thumbnails.
	SlugListVideoThumbnails = "FACEBOOK_LIST_VIDEO_THUMBNAILS"
	// SlugMarkMessageSeen is the Composio tool slug for Mark Message Seen.
	SlugMarkMessageSeen = "FACEBOOK_MARK_MESSAGE_SEEN"
	// SlugPassMessengerThreadControl is the Composio tool slug for Pass Messenger Thread Control.
	SlugPassMessengerThreadControl = "FACEBOOK_PASS_MESSENGER_THREAD_CONTROL"
	// SlugPublishPagePhotoStory is the Composio tool slug for Publish Page Photo Story.
	SlugPublishPagePhotoStory = "FACEBOOK_PUBLISH_PAGE_PHOTO_STORY"
	// SlugPublishPageReel is the Composio tool slug for Publish Page Reel.
	SlugPublishPageReel = "FACEBOOK_PUBLISH_PAGE_REEL"
	// SlugPublishScheduledPost is the Composio tool slug for Publish Scheduled Post.
	SlugPublishScheduledPost = "FACEBOOK_PUBLISH_SCHEDULED_POST"
	// SlugRefreshURLScrape is the Composio tool slug for Refresh URL Scrape.
	SlugRefreshURLScrape = "FACEBOOK_REFRESH_URL_SCRAPE"
	// SlugReleaseMessengerThreadControl is the Composio tool slug for Release Messenger Thread Control.
	SlugReleaseMessengerThreadControl = "FACEBOOK_RELEASE_MESSENGER_THREAD_CONTROL"
	// SlugRemovePageLocation is the Composio tool slug for Remove Page Location.
	SlugRemovePageLocation = "FACEBOOK_REMOVE_PAGE_LOCATION"
	// SlugRemovePageTask is the Composio tool slug for Remove Page Task.
	SlugRemovePageTask = "FACEBOOK_REMOVE_PAGE_TASK"
	// SlugRequestMessengerThreadControl is the Composio tool slug for Request Messenger Thread Control.
	SlugRequestMessengerThreadControl = "FACEBOOK_REQUEST_MESSENGER_THREAD_CONTROL"
	// SlugReschedulePost is the Composio tool slug for Reschedule Post.
	SlugReschedulePost = "FACEBOOK_RESCHEDULE_POST"
	// SlugSearchAdTargetingOptions is the Composio tool slug for Search Ad Targeting Options.
	SlugSearchAdTargetingOptions = "FACEBOOK_SEARCH_AD_TARGETING_OPTIONS"
	// SlugSearchGeographicTargetingLocations is the Composio tool slug for Search Geographic Targeting Locations.
	SlugSearchGeographicTargetingLocations = "FACEBOOK_SEARCH_GEOGRAPHIC_TARGETING_LOCATIONS"
	// SlugSearchPages is the Composio tool slug for Search Pages.
	SlugSearchPages = "FACEBOOK_SEARCH_PAGES"
	// SlugSendMediaMessage is the Composio tool slug for Send Media Message.
	SlugSendMediaMessage = "FACEBOOK_SEND_MEDIA_MESSAGE"
	// SlugSendMessage is the Composio tool slug for Send Message.
	SlugSendMessage = "FACEBOOK_SEND_MESSAGE"
	// SlugSetPageProfilePicture is the Composio tool slug for Set Page Profile Picture.
	SlugSetPageProfilePicture = "FACEBOOK_SET_PAGE_PROFILE_PICTURE"
	// SlugSetVideoThumbnail is the Composio tool slug for Set Video Thumbnail.
	SlugSetVideoThumbnail = "FACEBOOK_SET_VIDEO_THUMBNAIL"
	// SlugStartResumableUpload is the Composio tool slug for Start Resumable Upload.
	SlugStartResumableUpload = "FACEBOOK_START_RESUMABLE_UPLOAD"
	// SlugSubscribePageApp is the Composio tool slug for Subscribe Page App.
	SlugSubscribePageApp = "FACEBOOK_SUBSCRIBE_PAGE_APP"
	// SlugTakeMessengerThreadControl is the Composio tool slug for Take Messenger Thread Control.
	SlugTakeMessengerThreadControl = "FACEBOOK_TAKE_MESSENGER_THREAD_CONTROL"
	// SlugToggleTypingIndicator is the Composio tool slug for Toggle Typing Indicator.
	SlugToggleTypingIndicator = "FACEBOOK_TOGGLE_TYPING_INDICATOR"
	// SlugUnblockPageUser is the Composio tool slug for Unblock Page User.
	SlugUnblockPageUser = "FACEBOOK_UNBLOCK_PAGE_USER"
	// SlugUnlikePostOrComment is the Composio tool slug for Unlike Post or Comment.
	SlugUnlikePostOrComment = "FACEBOOK_UNLIKE_POST_OR_COMMENT"
	// SlugUpdateComment is the Composio tool slug for Update Comment.
	SlugUpdateComment = "FACEBOOK_UPDATE_COMMENT"
	// SlugUpdateMessengerProfile is the Composio tool slug for Update Messenger Profile.
	SlugUpdateMessengerProfile = "FACEBOOK_UPDATE_MESSENGER_PROFILE"
	// SlugUpdatePageConfiguration is the Composio tool slug for Update Page Configuration.
	SlugUpdatePageConfiguration = "FACEBOOK_UPDATE_PAGE_CONFIGURATION"
	// SlugUpdatePageSettings is the Composio tool slug for Update Page Settings.
	SlugUpdatePageSettings = "FACEBOOK_UPDATE_PAGE_SETTINGS"
	// SlugUpdatePost is the Composio tool slug for Update Post.
	SlugUpdatePost = "FACEBOOK_UPDATE_POST"
	// SlugUploadAlbumPhoto is the Composio tool slug for Upload Album Photo.
	SlugUploadAlbumPhoto = "FACEBOOK_UPLOAD_ALBUM_PHOTO"
	// SlugUploadPhoto is the Composio tool slug for Upload Photo.
	SlugUploadPhoto = "FACEBOOK_UPLOAD_PHOTO"
	// SlugUploadPhotosBatch is the Composio tool slug for Upload Photos Batch.
	SlugUploadPhotosBatch = "FACEBOOK_UPLOAD_PHOTOS_BATCH"
	// SlugUploadResumableFile is the Composio tool slug for Upload Resumable File.
	SlugUploadResumableFile = "FACEBOOK_UPLOAD_RESUMABLE_FILE"
	// SlugUploadVideo is the Composio tool slug for Upload Video (Deprecated).
	SlugUploadVideo = "FACEBOOK_UPLOAD_VIDEO"
)

// AddPageLocationParams holds input parameters for [Client.AddPageLocation] (FACEBOOK_ADD_PAGE_LOCATION).
type AddPageLocationParams struct {
	// Hours: Opening hours, for example mon_1_open: 17:00 and mon_1_close: 21:15; up to two ranges per day.
	Hours json.RawMessage `json:"hours,omitzero"`
	// Phone: Location phone number; required to create a new location Page.
	Phone string `json:"phone,omitzero"`
	// PageID: Managed parent Page ID from FACEBOOK_LIST_MANAGED_PAGES.
	PageID string `json:"page_id"`
	// Location: Physical address; required when creating a new location Page.
	Location json.RawMessage `json:"location,omitzero"`
	// IsFranchise: Whether this is a franchise location.
	IsFranchise *bool `json:"is_franchise,omitzero"`
	// MainPageID: Parent Facebook Page ID (required body field).
	MainPageID string `json:"main_page_id"`
	// PlaceTopics: Integer place topic IDs; required to create a new location Page.
	PlaceTopics []int64 `json:"place_topics,omitzero"`
	// StoreNumber: Required developer-defined integer location ID.
	StoreNumber int64 `json:"store_number"`
	// PickupOptions: Pickup options offered at this location.
	PickupOptions []string `json:"pickup_options,omitzero"`
	// IgnoreWarnings: Disable warnings, not errors (for example an address/coordinate mismatch).
	IgnoreWarnings *bool `json:"ignore_warnings,omitzero"`
	// LocationPageID: Existing location Page to add or update.
	LocationPageID string `json:"location_page_id,omitzero"`
	// TemporaryStatus: Temporary operating status of the location.
	TemporaryStatus string `json:"temporary_status,omitzero"`
	// PermanentlyClosed: Whether this location is permanently closed.
	PermanentlyClosed *bool `json:"permanently_closed,omitzero"`
	// DifferentlyOpenOfferings: Offerings enabled or disabled when temporary_status is differently_open.
	DifferentlyOpenOfferings json.RawMessage `json:"differently_open_offerings,omitzero"`
}

// AddPageLocation executes FACEBOOK_ADD_PAGE_LOCATION (Add Page Location).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddPageLocation(ctx context.Context, in AddPageLocationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.MainPageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: main_page_id is required")
	}
	return c.execute(ctx, SlugAddPageLocation, in)
}

// AssignPageAgencyParams holds input parameters for [Client.AssignPageAgency] (FACEBOOK_ASSIGN_PAGE_AGENCY).
type AssignPageAgencyParams struct {
	// PageID: Numeric ID of the managed Facebook Page to grant agency access to.
	PageID string `json:"page_id"`
	// Business: Numeric string business ID of the agency to assign to this Page, not a user ID.
	Business string `json:"business"`
	// PermittedTasks: Assignable Page tasks to grant to the agency.
	PermittedTasks []string `json:"permitted_tasks,omitzero"`
}

// AssignPageAgency executes FACEBOOK_ASSIGN_PAGE_AGENCY (Assign Page Agency).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AssignPageAgency(ctx context.Context, in AssignPageAgencyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.Business) == "" {
		return ToolResult{}, nil, errors.New("facebook: business is required")
	}
	return c.execute(ctx, SlugAssignPageAgency, in)
}

// AssignPageTaskParams holds input parameters for [Client.AssignPageTask] (FACEBOOK_ASSIGN_PAGE_TASK).
type AssignPageTaskParams struct {
	// User: The business-scoped user ID or system user ID to assign tasks to.
	User string `json:"user"`
	// Tasks: List of tasks to assign.
	Tasks []string `json:"tasks"`
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
}

// AssignPageTask executes FACEBOOK_ASSIGN_PAGE_TASK (Assign Page Task).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AssignPageTask(ctx context.Context, in AssignPageTaskParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.User) == "" {
		return ToolResult{}, nil, errors.New("facebook: user is required")
	}
	if in.Tasks == nil {
		return ToolResult{}, nil, errors.New("facebook: tasks is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugAssignPageTask, in)
}

// BlockPageUsersParams holds input parameters for [Client.BlockPageUsers] (FACEBOOK_BLOCK_PAGE_USERS).
type BlockPageUsersParams struct {
	// Asid: App-scoped user IDs to block.
	Asid []string `json:"asid,omitzero"`
	// Psid: Page-scoped user IDs to block.
	Psid []string `json:"psid,omitzero"`
	// User: User or Page IDs to block (the preferred replacement for deprecated uid).
	User []string `json:"user"`
	// PageID: Explicit ID of the managed Facebook Page.
	PageID string `json:"page_id"`
}

// BlockPageUsers executes FACEBOOK_BLOCK_PAGE_USERS (Block Page Users).
//
// This write operation affects real users on the Page and is never retried
// automatically. If it returns [composio.ErrWriteResponseUnreadable], check
// whether the action succeeded before retrying.
func (c *Client) BlockPageUsers(ctx context.Context, in BlockPageUsersParams) (ToolResult, *composio.Response, error) {
	if in.User == nil {
		return ToolResult{}, nil, errors.New("facebook: user is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugBlockPageUsers, in)
}

// ConfigureMessengerNLPParams holds input parameters for [Client.ConfigureMessengerNLP] (FACEBOOK_CONFIGURE_MESSENGER_NLP).
type ConfigureMessengerNLPParams struct {
	// Model: Built-in language model to use in production.
	Model string `json:"model,omitzero"`
	// NBest: Number of intents and traits to return besides the best one (int64).
	NBest *int64 `json:"n_best,omitzero"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
	// APIVersion: NLP API version. Usually omit it.
	APIVersion string `json:"api_version,omitzero"`
	// NlpEnabled: Enable or disable Built-in NLP for the Page.
	NlpEnabled *bool `json:"nlp_enabled,omitzero"`
}

// ConfigureMessengerNLP executes FACEBOOK_CONFIGURE_MESSENGER_NLP (Configure Messenger NLP).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ConfigureMessengerNLP(ctx context.Context, in ConfigureMessengerNLPParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugConfigureMessengerNLP, in)
}

// CreateAdParams holds input parameters for [Client.CreateAd] (FACEBOOK_CREATE_AD).
type CreateAdParams struct {
	// Name: Name of the ad; supports emoji.
	Name string `json:"name"`
	// Status: Defaults to PAUSED to avoid accidental spend.
	Status string `json:"status,omitzero"`
	// Adlabels: Ad label objects.
	Adlabels []json.RawMessage `json:"adlabels,omitzero"`
	// AdsetID: Existing ad set ID.
	AdsetID string `json:"adset_id,omitzero"`
	// Creative: Required creative object, e.g.
	Creative json.RawMessage `json:"creative"`
	// Priority: Ad priority.
	Priority *int64 `json:"priority,omitzero"`
	// AdsetSpec: Inline ad set spec, as an alternative to adset_id.
	AdsetSpec json.RawMessage `json:"adset_spec,omitzero"`
	// AudienceID: Audience ID.
	AudienceID string `json:"audience_id,omitzero"`
	// DateFormat: Date format.
	DateFormat string `json:"date_format,omitzero"`
	// SourceAdID: Source ad ID, if applicable.
	SourceAdID string `json:"source_ad_id,omitzero"`
	// AdAccountID: Ad account ID, as bare digits or with the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
	// TrackingSpecs: Tracking specification object or a list of specification objects for multiple trackers.
	TrackingSpecs json.RawMessage `json:"tracking_specs,omitzero"`
	// DisplaySequence: Sequence of the ad within its campaign.
	DisplaySequence *int64 `json:"display_sequence,omitzero"`
	// ConversionDomain: Conversion domain (e.g.
	ConversionDomain string `json:"conversion_domain,omitzero"`
	// ExecutionOptions: validate_only performs no mutation and returns success, not an ad ID.
	ExecutionOptions []string `json:"execution_options,omitzero"`
	// EngagementAudience: Create an audience from people engaging with this ad.
	EngagementAudience *bool `json:"engagement_audience,omitzero"`
	// AdScheduleEndTime: Individual ad end datetime, for sales and app promotion campaigns only.
	AdScheduleEndTime string `json:"ad_schedule_end_time,omitzero"`
	// AdScheduleStartTime: Individual ad start datetime, for sales and app promotion campaigns only.
	AdScheduleStartTime string `json:"ad_schedule_start_time,omitzero"`
	// IncludeDemolinkHashes: Include demolink hashes.
	IncludeDemolinkHashes *bool `json:"include_demolink_hashes,omitzero"`
	// CreativeAssetGroupsSpec: Serialized CreativeAssetGroupsSpec.
	CreativeAssetGroupsSpec string `json:"creative_asset_groups_spec,omitzero"`
}

// CreateAd executes FACEBOOK_CREATE_AD (Create Ad).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateAd(ctx context.Context, in CreateAdParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("facebook: name is required")
	}
	if raw := bytes.TrimSpace(in.Creative); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("facebook: creative is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("facebook: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAd, in)
}

// CreateAdCreativeParams holds input parameters for [Client.CreateAdCreative] (FACEBOOK_CREATE_AD_CREATIVE).
type CreateAdCreativeParams struct {
	// Body: Ad body text; supports emoji.
	Body string `json:"body,omitzero"`
	// Name: Creative library name.
	Name string `json:"name,omitzero"`
	// Title: Title for a Page Likes ad.
	Title string `json:"title,omitzero"`
	// ActorID: Actor Page ID.
	ActorID string `json:"actor_id,omitzero"`
	// Adlabels: Ad label objects.
	Adlabels []json.RawMessage `json:"adlabels,omitzero"`
	// LinkURL: Facebook Page landing-tab URL.
	LinkURL string `json:"link_url,omitzero"`
	// URLTags: Tracking query string appended to supported ad URLs.
	URLTags string `json:"url_tags,omitzero"`
	// ImageURL: Advertiser-hosted image URL, not a Facebook-returned URL.
	ImageURL string `json:"image_url,omitzero"`
	// ObjectID: Relevant Facebook object ID.
	ObjectID string `json:"object_id,omitzero"`
	// ImageFile: Image file to upload for this creative, not exceeding 8 MB.
	ImageFile json.RawMessage `json:"image_file,omitzero"`
	// ImageHash: Previously uploaded image hash; ignored when object_story_spec or object_story_id is supplied.
	ImageHash string `json:"image_hash,omitzero"`
	// LinkOgID: Link Open Graph ID.
	LinkOgID string `json:"link_og_id,omitzero"`
	// ObjectURL: Click destination for a link ad not connected to a Page.
	ObjectURL string `json:"object_url,omitzero"`
	// ImageCrops: Image crop dimensions keyed by aspect ratio.
	ImageCrops json.RawMessage `json:"image_crops,omitzero"`
	// ObjectType: Type of Facebook object advertised.
	ObjectType string `json:"object_type,omitzero"`
	// ReferralID: Referral ad configuration ID.
	ReferralID string `json:"referral_id,omitzero"`
	// TemplateURL: Product link URL overriding the catalog feed.
	TemplateURL string `json:"template_url,omitzero"`
	// AdAccountID: Ad account ID, as bare digits or with the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
	// ThumbnailURL: Thumbnail image URL.
	ThumbnailURL string `json:"thumbnail_url,omitzero"`
	// CallToAction: Call to action object with required type and optional value.
	CallToAction json.RawMessage `json:"call_to_action,omitzero"`
	// ProductSetID: Dynamic ad product set ID.
	ProductSetID string `json:"product_set_id,omitzero"`
	// AssetFeedSpec: Dynamic creative assets, including images, videos, bodies, titles and link_urls.
	AssetFeedSpec json.RawMessage `json:"asset_feed_spec,omitzero"`
	// BrandedContent: Branded content partnership configuration.
	BrandedContent json.RawMessage `json:"branded_content,omitzero"`
	// ObjectStoryID: Existing Facebook Page post ID (PAGE_ID_POST_ID).
	ObjectStoryID string `json:"object_story_id,omitzero"`
	// ThreadsUserID: Threads user ID.
	ThreadsUserID string `json:"threads_user_id,omitzero"`
	// BundleFolderID: Dynamic ad bundle folder ID.
	BundleFolderID string `json:"bundle_folder_id,omitzero"`
	// DynamicAdVoice: Page voice for Dynamic Local Ads.
	DynamicAdVoice string `json:"dynamic_ad_voice,omitzero"`
	// ApplinkTreatment: Dynamic ad app-link fallback behavior.
	ApplinkTreatment string `json:"applink_treatment,omitzero"`
	// ExecutionOptions: validate_only checks inputs without mutation and returns success instead of a creative ID.
	ExecutionOptions []string `json:"execution_options,omitzero"`
	// InstagramUserID: Instagram user ID.
	InstagramUserID string `json:"instagram_user_id,omitzero"`
	// ObjectStorySpec: New unpublished Page post spec: page_id and link_data, photo_data, video_data, text_data or template_data.
	ObjectStorySpec json.RawMessage `json:"object_story_spec,omitzero"`
	// PlacePageSetID: Place Page Set ID for Dynamic Local Ads.
	PlacePageSetID string `json:"place_page_set_id,omitzero"`
	// PlayableAssetID: Playable asset ID.
	PlayableAssetID string `json:"playable_asset_id,omitzero"`
	// TemplateURLSpec: Templated web and app-link descriptors.
	TemplateURLSpec json.RawMessage `json:"template_url_spec,omitzero"`
	// AdDisclaimerSpec: Disclaimer object with required title and optional text/url.
	AdDisclaimerSpec json.RawMessage `json:"ad_disclaimer_spec,omitzero"`
	// DestinationSetID: Destination catalog product set ID.
	DestinationSetID string `json:"destination_set_id,omitzero"`
	// ExistingPostTitle: Existing post title.
	ExistingPostTitle string `json:"existing_post_title,omitzero"`
	// MediaSourcingSpec: Additional image/video media sourcing configuration.
	MediaSourcingSpec json.RawMessage `json:"media_sourcing_spec,omitzero"`
	// ContextualMultiAds: Multi-ad eligibility and enrollment configuration.
	ContextualMultiAds json.RawMessage `json:"contextual_multi_ads,omitzero"`
	// PageWelcomeMessage: Messenger greeting; for WhatsApp place this under object_story_spec.
	PageWelcomeMessage string `json:"page_welcome_message,omitzero"`
	// RecommenderSettings: Dynamic ad recommendation settings.
	RecommenderSettings json.RawMessage `json:"recommender_settings,omitzero"`
	// CategoryMediaSource: Dynamic category ad rendering mode.
	CategoryMediaSource string `json:"category_media_source,omitzero"`
	// EnableDirectInstall: Enable Direct Install on supported devices.
	EnableDirectInstall *bool `json:"enable_direct_install,omitzero"`
	// AuthorizationCategory: Political content authorization category; not for Dynamic Ads.
	AuthorizationCategory string `json:"authorization_category,omitzero"`
	// CategorizationCriteria: Dynamic category ad categorization criteria.
	CategorizationCriteria string `json:"categorization_criteria,omitzero"`
	// DegreesOfFreedomSpec: Creative transformations configuration.
	DegreesOfFreedomSpec json.RawMessage `json:"degrees_of_freedom_spec,omitzero"`
	// InstagramPermalinkURL: Instagram post URL to run as an ad.
	InstagramPermalinkURL string `json:"instagram_permalink_url,omitzero"`
	// PlatformCustomizations: Placement-specific image/video media overrides.
	PlatformCustomizations json.RawMessage `json:"platform_customizations,omitzero"`
	// PortraitCustomizations: Portrait placement appearance customization.
	PortraitCustomizations json.RawMessage `json:"portrait_customizations,omitzero"`
	// UsePageActorOverride: Show Page actor for mobile app ads.
	UsePageActorOverride *bool `json:"use_page_actor_override,omitzero"`
	// FacebookBrandedContent: Facebook sponsor_page_id and shared_to_sponsor_status.
	FacebookBrandedContent json.RawMessage `json:"facebook_branded_content,omitzero"`
	// EnableLaunchInstantApp: Enable Instant App on supported devices.
	EnableLaunchInstantApp *bool `json:"enable_launch_instant_app,omitzero"`
	// InstagramBrandedContent: Instagram sponsor_id and sponsor_asset_id.
	InstagramBrandedContent json.RawMessage `json:"instagram_branded_content,omitzero"`
	// SourceInstagramMediaID: Instagram post ID to run as an ad.
	SourceInstagramMediaID string `json:"source_instagram_media_id,omitzero"`
	// FormatTransformationSpec: Creative format transformation configurations.
	FormatTransformationSpec []json.RawMessage `json:"format_transformation_spec,omitzero"`
	// InteractiveComponentsSpec: Interactive media overlay components.
	InteractiveComponentsSpec json.RawMessage `json:"interactive_components_spec,omitzero"`
	// WamoWhatsappIdentitySpec: WhatsApp marketing identity ID and phone number.
	WamoWhatsappIdentitySpec json.RawMessage `json:"wamo_whatsapp_identity_spec,omitzero"`
	// BrandedContentSponsorPageID: Branded content sponsor Page ID.
	BrandedContentSponsorPageID string `json:"branded_content_sponsor_page_id,omitzero"`
	// MarketingMessageStructuredSpec: Optional WhatsApp marketing message overrides; omitted children fall back to object_story_spec.
	MarketingMessageStructuredSpec json.RawMessage `json:"marketing_message_structured_spec,omitzero"`
	// RegionalRegulationDisclaimerSpec: Region-specific regulatory disclaimer configuration.
	RegionalRegulationDisclaimerSpec json.RawMessage `json:"regional_regulation_disclaimer_spec,omitzero"`
}

// CreateAdCreative executes FACEBOOK_CREATE_AD_CREATIVE (Create Ad Creative).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateAdCreative(ctx context.Context, in CreateAdCreativeParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("facebook: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAdCreative, in)
}

// CreateAdSetParams holds input parameters for [Client.CreateAdSet] (FACEBOOK_CREATE_AD_SET).
type CreateAdSetParams struct {
	// Name: Ad set name; supports emoji.
	Name string `json:"name"`
	// Status: Defaults to PAUSED to avoid accidental spend.
	Status string `json:"status,omitzero"`
	// Adlabels: Labels to associate with this ad set.
	Adlabels []json.RawMessage `json:"adlabels,omitzero"`
	// EndTime: End datetime or UNIX timestamp; required with lifetime_budget.
	EndTime string `json:"end_time,omitzero"`
	// DsaPayor: Who pays for ads targeting EU/associated territories; account defaults may apply independently.
	DsaPayor string `json:"dsa_payor,omitzero"`
	// Targeting: Targeting object, including geo_locations.countries.
	Targeting json.RawMessage `json:"targeting,omitzero"`
	// TimeStop: Time stop as datetime or UNIX timestamp.
	TimeStop string `json:"time_stop,omitzero"`
	// BidAmount: Bid cap or target cost in the account currency's minimum unit (cents for USD, so 150 = $1.50; whole units for offset-1 currencies such...
	BidAmount *int64 `json:"bid_amount,omitzero"`
	// DailyImps: Daily impressions; FIXED_CPM campaigns only.
	DailyImps *int64 `json:"daily_imps,omitzero"`
	// StartTime: Start datetime or UNIX timestamp.
	StartTime string `json:"start_time,omitzero"`
	// TimeStart: Time start as datetime or UNIX timestamp.
	TimeStart string `json:"time_start,omitzero"`
	// AdSetGoal: Customer lifecycle strategy; requires OUTCOME_SALES and account goal access.
	AdSetGoal json.RawMessage `json:"ad_set_goal,omitzero"`
	// CampaignID: Existing campaign ID; supply this or campaign_spec.
	CampaignID string `json:"campaign_id,omitzero"`
	// PacingType: Pacing types; standard by default or ad scheduling.
	PacingType []string `json:"pacing_type,omitzero"`
	// BidStrategy: Bidding strategy.
	BidStrategy string `json:"bid_strategy,omitzero"`
	// DailyBudget: Daily budget in the account currency's minimum unit (cents for USD, so 5000 = $50; whole units for offset-1 currencies such as JPY);...
	DailyBudget *int64 `json:"daily_budget,omitzero"`
	// AdAccountID: Ad account ID as digits or with the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
	// BillingEvent: Billing event. CLICKS is deprecated; APP_INSTALLS billing is unsupported with APP_INSTALLS optimization.
	BillingEvent string `json:"billing_event,omitzero"`
	// BudgetSource: Budget source.
	BudgetSource string `json:"budget_source,omitzero"`
	// CampaignSpec: Inline campaign to create instead of supplying campaign_id.
	CampaignSpec json.RawMessage `json:"campaign_spec,omitzero"`
	// LifetimeImps: Lifetime impressions; FIXED_CPM campaigns only.
	LifetimeImps *int64 `json:"lifetime_imps,omitzero"`
	// AdsetSchedule: Delivery schedules by day.
	AdsetSchedule []json.RawMessage `json:"adset_schedule,omitzero"`
	// RelativeValue: Relative value.
	RelativeValue *float64 `json:"relative_value,omitzero"`
	// DailySpendCap: Daily spend cap; requires daily campaign budget, in the account currency's minimum unit (cents for USD).
	DailySpendCap *int64 `json:"daily_spend_cap,omitzero"`
	// DsaBeneficiary: Who benefits from ads targeting EU/associated territories; account defaults may apply.
	DsaBeneficiary string `json:"dsa_beneficiary,omitzero"`
	// LifetimeBudget: Lifetime budget in the account currency's minimum unit (cents for USD, so 5000 = $50); requires end_time.
	LifetimeBudget *int64 `json:"lifetime_budget,omitzero"`
	// PromotedObject: Promoted object, such as page_id, pixel_id/custom_event_type, application_id/object_store_url, or product_set_id.
	PromotedObject json.RawMessage `json:"promoted_object,omitzero"`
	// SourceAdsetID: Source ad set ID when copying.
	SourceAdsetID string `json:"source_adset_id,omitzero"`
	// AttributionSpec: Conversion attribution specifications.
	AttributionSpec []json.RawMessage `json:"attribution_spec,omitzero"`
	// DestinationType: Destination of ads in this set.
	DestinationType string `json:"destination_type,omitzero"`
	// RfPredictionID: Reach and Frequency prediction ID.
	RfPredictionID string `json:"rf_prediction_id,omitzero"`
	// CreativeSequence: Ordered ad IDs for sequential delivery.
	CreativeSequence []string `json:"creative_sequence,omitzero"`
	// ExecutionOptions: validate_only performs no mutation and returns success, not a created ID.
	ExecutionOptions []string `json:"execution_options,omitzero"`
	// OptimizationGoal: Optimization goal; availability depends on campaign objective.
	OptimizationGoal string `json:"optimization_goal,omitzero"`
	// TuneForCategory: Special category tuning.
	TuneForCategory string `json:"tune_for_category,omitzero"`
	// ValueRuleSetID: Value rule set ID.
	ValueRuleSetID string `json:"value_rule_set_id,omitzero"`
	// LifetimeSpendCap: Lifetime spend cap; requires lifetime campaign budget, in the account currency's minimum unit (cents for USD).
	LifetimeSpendCap *int64 `json:"lifetime_spend_cap,omitzero"`
	// BudgetSplitSetID: Budget split set ID.
	BudgetSplitSetID string `json:"budget_split_set_id,omitzero"`
	// IsDynamicCreative: Whether this set is restricted to dynamic creatives.
	IsDynamicCreative *bool `json:"is_dynamic_creative,omitzero"`
	// ValueRulesApplied: Whether value rules are applied.
	ValueRulesApplied *bool `json:"value_rules_applied,omitzero"`
	// CampaignAttribution: Campaign attribution enum; the create reference does not enumerate its values.
	CampaignAttribution string `json:"campaign_attribution,omitzero"`
	// BudgetScheduleSpecs: High-demand periods: time_start, time_end, budget_value, budget_value_type (ABSOLUTE/MULTIPLIER), optional recurrence_type and...
	BudgetScheduleSpecs []json.RawMessage `json:"budget_schedule_specs,omitzero"`
	// AutomaticManualState: Automatic/manual state.
	AutomaticManualState string `json:"automatic_manual_state,omitzero"`
	// DailyMinSpendTarget: Best-effort daily minimum; requires a daily campaign budget, in the account currency's minimum unit (cents for USD).
	DailyMinSpendTarget *int64 `json:"daily_min_spend_target,omitzero"`
	// IsDcFollowOptimized: Whether DC follow optimization is enabled.
	IsDcFollowOptimized *bool `json:"is_dc_follow_optimized,omitzero"`
	// OptimizationSubEvent: Optimization sub-event.
	OptimizationSubEvent string `json:"optimization_sub_event,omitzero"`
	// FrequencyControlSpecs: Frequency controls; writable for REACH and THRUPLAY performance goals only.
	FrequencyControlSpecs []json.RawMessage `json:"frequency_control_specs,omitzero"`
	// ContextualBundlingSpec: Contextual bundling settings with a status of OPT_OUT or OPT_IN.
	ContextualBundlingSpec json.RawMessage `json:"contextual_bundling_spec,omitzero"`
	// LifetimeMinSpendTarget: Best-effort lifetime minimum; requires lifetime campaign budget, in the account currency's minimum unit (cents for USD).
	LifetimeMinSpendTarget *int64 `json:"lifetime_min_spend_target,omitzero"`
	// IsSacCfcaTermsCertified: Special ad category CFCA terms certification.
	IsSacCfcaTermsCertified *bool `json:"is_sac_cfca_terms_certified,omitzero"`
	// MaxBudgetSpendPercentage: Maximum budget spend percentage.
	MaxBudgetSpendPercentage *int64 `json:"max_budget_spend_percentage,omitzero"`
	// MinBudgetSpendPercentage: Minimum budget spend percentage.
	MinBudgetSpendPercentage *int64 `json:"min_budget_spend_percentage,omitzero"`
	// RegionalRegulatedCategories: Regional regulated categories.
	RegionalRegulatedCategories []string `json:"regional_regulated_categories,omitzero"`
	// MultiOptimizationGoalWeight: Multi-optimization goal weight.
	MultiOptimizationGoalWeight string `json:"multi_optimization_goal_weight,omitzero"`
	// RegionalRegulationIdentities: Verified beneficiary and payer identity IDs corresponding to declared categories, e.g.
	RegionalRegulationIdentities json.RawMessage `json:"regional_regulation_identities,omitzero"`
	// TimeBasedAdRotationIDBlocks: Ad IDs per rotation interval; use with time_based_ad_rotation_intervals.
	TimeBasedAdRotationIDBlocks []json.RawMessage `json:"time_based_ad_rotation_id_blocks,omitzero"`
	// TimeBasedAdRotationIntervals: UNIX start timestamps per rotation interval; must cover the campaign and end at least one hour before campaign end.
	TimeBasedAdRotationIntervals []int64 `json:"time_based_ad_rotation_intervals,omitzero"`
	// ExistingCustomerBudgetPercentage: Existing customer budget percentage.
	ExistingCustomerBudgetPercentage *int64 `json:"existing_customer_budget_percentage,omitzero"`
	// MultiEventConversionAttributionWindowSeconds: Multi-event conversion attribution window in seconds.
	MultiEventConversionAttributionWindowSeconds *int64 `json:"multi_event_conversion_attribution_window_seconds,omitzero"`
}

// CreateAdSet executes FACEBOOK_CREATE_AD_SET (Create Ad Set).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateAdSet(ctx context.Context, in CreateAdSetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("facebook: name is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("facebook: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAdSet, in)
}

// CreateBusinessParams holds input parameters for [Client.CreateBusiness] (FACEBOOK_CREATE_BUSINESS).
type CreateBusinessParams struct {
	// Name: Name of the Business Manager business to create.
	Name string `json:"name"`
	// Email: Business email address of the business admin.
	Email string `json:"email,omitzero"`
	// UserID: User ID, or me for the user whose access token is connected.
	UserID string `json:"user_id,omitzero"`
	// Vertical: Required business industry vertical.
	Vertical string `json:"vertical"`
	// TimezoneID: Meta timezone ID from the documented enum (0-592).
	TimezoneID *int64 `json:"timezone_id,omitzero"`
	// PrimaryPage: Primary Facebook Page ID.
	PrimaryPage string `json:"primary_page,omitzero"`
	// SalesRepEmail: Sales representative email address.
	SalesRepEmail string `json:"sales_rep_email,omitzero"`
	// SurveyNumAssets: Number of assets in the business (signed int64).
	SurveyNumAssets *int64 `json:"survey_num_assets,omitzero"`
	// SurveyNumPeople: Number of people who will work on the business (signed int64).
	SurveyNumPeople *int64 `json:"survey_num_people,omitzero"`
	// SurveyBusinessType: Business type for the setup survey.
	SurveyBusinessType string `json:"survey_business_type,omitzero"`
	// ChildBusinessExternalID: External identifier for the child business.
	ChildBusinessExternalID string `json:"child_business_external_id,omitzero"`
}

// CreateBusiness executes FACEBOOK_CREATE_BUSINESS (Create Business).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateBusiness(ctx context.Context, in CreateBusinessParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("facebook: name is required")
	}
	if strings.TrimSpace(in.Vertical) == "" {
		return ToolResult{}, nil, errors.New("facebook: vertical is required")
	}
	return c.execute(ctx, SlugCreateBusiness, in)
}

// CreateCommentParams holds input parameters for [Client.CreateComment] (FACEBOOK_CREATE_COMMENT).
type CreateCommentParams struct {
	// Message: The text content of the comment.
	Message string `json:"message"`
	// PageID: ID of the Facebook Page that owns the post or comment.
	PageID string `json:"page_id,omitzero"`
	// ObjectID: The ID of the post or comment to comment on.
	ObjectID string `json:"object_id"`
	// AttachmentID: ID of an unpublished photo to attach to the comment.
	AttachmentID string `json:"attachment_id,omitzero"`
	// AttachmentURL: URL of a photo to attach to the comment.
	AttachmentURL string `json:"attachment_url,omitzero"`
	// AttachmentShareURL: URL of a GIF to attach to the comment.
	AttachmentShareURL string `json:"attachment_share_url,omitzero"`
}

// CreateComment executes FACEBOOK_CREATE_COMMENT (Create Comment).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Message) == "" {
		return ToolResult{}, nil, errors.New("facebook: message is required")
	}
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("facebook: object_id is required")
	}
	return c.execute(ctx, SlugCreateComment, in)
}

// CreateMessengerPersonaParams holds input parameters for [Client.CreateMessengerPersona] (FACEBOOK_CREATE_MESSENGER_PERSONA).
type CreateMessengerPersonaParams struct {
	// Name: Persona display name, at most 50 characters.
	Name string `json:"name"`
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// ProfilePictureURL: Profile picture URI.
	ProfilePictureURL string `json:"profile_picture_url"`
}

// CreateMessengerPersona executes FACEBOOK_CREATE_MESSENGER_PERSONA (Create Messenger Persona).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateMessengerPersona(ctx context.Context, in CreateMessengerPersonaParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("facebook: name is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.ProfilePictureURL) == "" {
		return ToolResult{}, nil, errors.New("facebook: profile_picture_url is required")
	}
	return c.execute(ctx, SlugCreateMessengerPersona, in)
}

// CreateMultiPhotoPostParams holds input parameters for [Client.CreateMultiPhotoPost] (FACEBOOK_CREATE_MULTI_PHOTO_POST).
type CreateMultiPhotoPostParams struct {
	// Message: Optional text to publish with the photo post.
	Message string `json:"message,omitzero"`
	// PageID: Numeric ID of the Facebook Page that will publish the post.
	PageID string `json:"page_id"`
	// PhotoURLs: One or more direct, publicly accessible HTTPS image URLs.
	PhotoURLs []string `json:"photo_urls"`
}

// CreateMultiPhotoPost executes FACEBOOK_CREATE_MULTI_PHOTO_POST (Create Multi-Photo Post).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateMultiPhotoPost(ctx context.Context, in CreateMultiPhotoPostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if in.PhotoURLs == nil {
		return ToolResult{}, nil, errors.New("facebook: photo_urls is required")
	}
	return c.execute(ctx, SlugCreateMultiPhotoPost, in)
}

// CreatePageCanvasParams holds input parameters for [Client.CreatePageCanvas] (FACEBOOK_CREATE_PAGE_CANVAS).
type CreatePageCanvasParams struct {
	// Name: Editor label; Facebook defaults to Untitled Canvas.
	Name string `json:"name,omitzero"`
	// PageID: Managed Facebook Page ID from FACEBOOK_LIST_MANAGED_PAGES, not a profile ID.
	PageID string `json:"page_id"`
	// IsHidden: Whether the canvas is hidden.
	IsHidden *bool `json:"is_hidden,omitzero"`
	// IsPublished: Whether to publish the canvas; Facebook defaults to false (draft).
	IsPublished *bool `json:"is_published,omitzero"`
	// BackgroundColor: Canvas background color; Facebook defaults to FFFFFFFF.
	BackgroundColor string `json:"background_color,omitzero"`
	// BodyElementIDs: Ordered IDs of canvas elements inside this canvas.
	BodyElementIDs []string `json:"body_element_ids,omitzero"`
	// SourceTemplateID: EntRichMediaDocumentTemplate ID from which to create the canvas.
	SourceTemplateID string `json:"source_template_id,omitzero"`
	// EnableSwipeToOpen: Enable swipe to open; Facebook defaults to false.
	EnableSwipeToOpen *bool `json:"enable_swipe_to_open,omitzero"`
	// HeroAssetFacebookPostID: Facebook post ID for the hero asset.
	HeroAssetFacebookPostID string `json:"hero_asset_facebook_post_id,omitzero"`
	// HeroAssetInstagramMediaID: Instagram media ID for the hero asset.
	HeroAssetInstagramMediaID string `json:"hero_asset_instagram_media_id,omitzero"`
}

// CreatePageCanvas executes FACEBOOK_CREATE_PAGE_CANVAS (Create Page Canvas).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreatePageCanvas(ctx context.Context, in CreatePageCanvasParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugCreatePageCanvas, in)
}

// CreatePageCanvasElementParams holds input parameters for [Client.CreatePageCanvasElement] (FACEBOOK_CREATE_PAGE_CANVAS_ELEMENT).
type CreatePageCanvasElementParams struct {
	// PageID: Managed Facebook Page ID from FACEBOOK_LIST_MANAGED_PAGES, not a profile ID.
	PageID string `json:"page_id"`
	// CanvasText: Text object with required rich_text.
	CanvasText json.RawMessage `json:"canvas_text,omitzero"`
	// CanvasPhoto: Photo object: photo_id or photo_url, open_url_action, deep_link, destination_set_id, style (FIT_TO_WIDTH, FIT_TO_WIDTH_EXPANDABLE,...
	CanvasPhoto json.RawMessage `json:"canvas_photo,omitzero"`
	// CanvasVideo: Video object: name, video_id or video_url, style (FIT_TO_WIDTH or FIT_TO_HEIGHT), top_padding, bottom_padding.
	CanvasVideo json.RawMessage `json:"canvas_video,omitzero"`
	// CanvasButton: Button object with required rich_text.
	CanvasButton json.RawMessage `json:"canvas_button,omitzero"`
	// CanvasFooter: Footer object with required child_elements (typically button IDs).
	CanvasFooter json.RawMessage `json:"canvas_footer,omitzero"`
	// CanvasHeader: Header object with optional name, child_elements (numeric string IDs, typically photos), background_color.
	CanvasHeader json.RawMessage `json:"canvas_header,omitzero"`
	// CanvasCarousel: Carousel object with required child_elements (element IDs).
	CanvasCarousel json.RawMessage `json:"canvas_carousel,omitzero"`
	// CanvasLeadForm: Lead-form object with required leadgen_data_id of a published lead form.
	CanvasLeadForm json.RawMessage `json:"canvas_lead_form,omitzero"`
	// CanvasProductSet: Product-set object: name, max_items, product_set_id, top_padding, bottom_padding, image_overlay_spec (required overlay_template,...
	CanvasProductSet json.RawMessage `json:"canvas_product_set,omitzero"`
	// CanvasProductList: Product-list object: name, product_id_list (int64 list), top_padding, bottom_padding, item_headline, item_description.
	CanvasProductList json.RawMessage `json:"canvas_product_list,omitzero"`
	// CanvasExistingPost: Existing-post object: source_instagram_media_id or source_facebook_post_id (numeric string or integer).
	CanvasExistingPost json.RawMessage `json:"canvas_existing_post,omitzero"`
	// CanvasStoreLocator: Store-locator object: name, typeface, header_background_color.
	CanvasStoreLocator json.RawMessage `json:"canvas_store_locator,omitzero"`
	// CanvasTemplateVideo: Template-video object with required product_set_id (numeric string) and template_video_spec object.
	CanvasTemplateVideo json.RawMessage `json:"canvas_template_video,omitzero"`
}

// CreatePageCanvasElement executes FACEBOOK_CREATE_PAGE_CANVAS_ELEMENT (Create Page Canvas Element).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreatePageCanvasElement(ctx context.Context, in CreatePageCanvasElementParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugCreatePageCanvasElement, in)
}

// CreatePageImageCopyrightParams holds input parameters for [Client.CreatePageImageCopyright] (FACEBOOK_CREATE_PAGE_IMAGE_COPYRIGHT).
type CreatePageImageCopyrightParams struct {
	// Title: Title of the copyrighted image.
	Title string `json:"title,omitzero"`
	// Artist: Artist or photographer.
	Artist string `json:"artist,omitzero"`
	// Creator: Creator, for agencies.
	Creator string `json:"creator,omitzero"`
	// PageID: Explicit managed Page ID from FACEBOOK_LIST_MANAGED_PAGES, not a profile ID.
	PageID string `json:"page_id"`
	// Filename: Filename of the copyrighted image.
	Filename string `json:"filename"`
	// CustomID: Copyright holder's internal ID.
	CustomID string `json:"custom_id,omitzero"`
	// Description: Description of the copyrighted image.
	Description string `json:"description,omitzero"`
	// GeoOwnership: Territories in which the copyright on the image is held.
	GeoOwnership []string `json:"geo_ownership"`
	// ReferencePhoto: ID of an uploaded unpublished, temporary photo to protect.
	ReferencePhoto string `json:"reference_photo"`
	// AttributionLink: Rights holder link where viewers can license the image.
	AttributionLink string `json:"attribution_link,omitzero"`
	// OriginalContentCreationDate: When the copyrighted image was created, as an int64 timestamp.
	OriginalContentCreationDate *int64 `json:"original_content_creation_date,omitzero"`
}

// CreatePageImageCopyright executes FACEBOOK_CREATE_PAGE_IMAGE_COPYRIGHT (Create Page Image Copyright).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreatePageImageCopyright(ctx context.Context, in CreatePageImageCopyrightParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.Filename) == "" {
		return ToolResult{}, nil, errors.New("facebook: filename is required")
	}
	if in.GeoOwnership == nil {
		return ToolResult{}, nil, errors.New("facebook: geo_ownership is required")
	}
	if strings.TrimSpace(in.ReferencePhoto) == "" {
		return ToolResult{}, nil, errors.New("facebook: reference_photo is required")
	}
	return c.execute(ctx, SlugCreatePageImageCopyright, in)
}

// CreatePageLeadFormParams holds input parameters for [Client.CreatePageLeadForm] (FACEBOOK_CREATE_PAGE_LEAD_FORM).
type CreatePageLeadFormParams struct {
	// Name: Name identifying the lead form.
	Name string `json:"name"`
	// Locale: Locale for predefined questions.
	Locale string `json:"locale,omitzero"`
	// PageID: Explicit managed Page ID from FACEBOOK_LIST_MANAGED_PAGES, not a profile ID.
	PageID string `json:"page_id"`
	// Questions: Questions to include in the form.
	Questions []json.RawMessage `json:"questions"`
	// CoverPhoto: Custom context-card cover image upload; requires pages_manage_posts.
	CoverPhoto json.RawMessage `json:"cover_photo,omitzero"`
	// ContextCard: Optional intro page.
	ContextCard json.RawMessage `json:"context_card,omitzero"`
	// IsForCanvas: Use form within a canvas; provider default false.
	IsForCanvas *bool `json:"is_for_canvas,omitzero"`
	// PrivacyPolicy: Advertiser privacy policy link.
	PrivacyPolicy json.RawMessage `json:"privacy_policy,omitzero"`
	// ThankYouPage: Custom post-submission page.
	ThankYouPage json.RawMessage `json:"thank_you_page,omitzero"`
	// CustomDisclaimer: Custom disclaimer and consent checkboxes.
	CustomDisclaimer json.RawMessage `json:"custom_disclaimer,omitzero"`
	// UploadGatedFile: Gated content upload; use thank_you_page.button_type VIEW_ON_FACEBOOK.
	UploadGatedFile json.RawMessage `json:"upload_gated_file,omitzero"`
	// TrackingParameters: Additional tracking key/value strings included with form data.
	TrackingParameters json.RawMessage `json:"tracking_parameters,omitzero"`
	// FollowUpActionURL: Final destination of the view website button.
	FollowUpActionURL string `json:"follow_up_action_url,omitzero"`
	// IsOptimizedForQuality: Optimize form for quality; provider default false.
	IsOptimizedForQuality *bool `json:"is_optimized_for_quality,omitzero"`
	// ShouldEnforceWorkEmail: Enforce work email addresses.
	ShouldEnforceWorkEmail *bool `json:"should_enforce_work_email,omitzero"`
	// IsPhoneSMSVerifyEnabled: Require phone SMS verification on submission.
	IsPhoneSMSVerifyEnabled *bool `json:"is_phone_sms_verify_enabled,omitzero"`
	// AllowOrganicLeadRetrieval: Deprecated by Meta and ignored; use block_display_for_non_targeted_viewer instead.
	AllowOrganicLeadRetrieval *bool `json:"allow_organic_lead_retrieval,omitzero"`
	// QuestionPageCustomHeadline: Custom question-page headline.
	QuestionPageCustomHeadline string `json:"question_page_custom_headline,omitzero"`
	// IsLeadCaptureAiAgentEnabled: Enable lead capture AI agent; provider default false.
	IsLeadCaptureAiAgentEnabled *bool `json:"is_lead_capture_ai_agent_enabled,omitzero"`
	// BlockDisplayForNonTargetedViewer: Hide the organic post from viewers outside the ad context.
	BlockDisplayForNonTargetedViewer *bool `json:"block_display_for_non_targeted_viewer,omitzero"`
}

// CreatePageLeadForm executes FACEBOOK_CREATE_PAGE_LEAD_FORM (Create Page Lead Form).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreatePageLeadForm(ctx context.Context, in CreatePageLeadFormParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("facebook: name is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if in.Questions == nil {
		return ToolResult{}, nil, errors.New("facebook: questions is required")
	}
	return c.execute(ctx, SlugCreatePageLeadForm, in)
}

// CreatePageLiveVideoParams holds input parameters for [Client.CreatePageLiveVideo] (FACEBOOK_CREATE_PAGE_LIVE_VIDEO).
type CreatePageLiveVideoParams struct {
	// Title: Live video title, at most 254 characters.
	Title string `json:"title,omitzero"`
	// Status: Broadcast status.
	Status string `json:"status,omitzero"`
	// PageID: Managed Facebook Page ID from FACEBOOK_LIST_MANAGED_PAGES, not a profile ID.
	PageID string `json:"page_id"`
	// Privacy: Facebook Privacy parameter object for this live video.
	Privacy json.RawMessage `json:"privacy,omitzero"`
	// GameShow: Configure the stream as a game show.
	GameShow json.RawMessage `json:"game_show,omitzero"`
	// Published: Deprecated by Facebook; prefer status.
	Published *bool `json:"published,omitzero"`
	// Targeting: Audience restrictions: geo_locations, locales, excluded_countries/regions/cities/zipcodes, timezones, and age_min (13, 15, 18, 21, 25).
	Targeting json.RawMessage `json:"targeting,omitzero"`
	// Projection: 360 projection; Facebook defaults to EQUIRECTANGULAR.
	Projection string `json:"projection,omitzero"`
	// Description: Live video description.
	Description string `json:"description,omitzero"`
	// ContentTags: Numeric content tag IDs from /search?type=adinterest.
	ContentTags []string `json:"content_tags,omitzero"`
	// EventParams: Live Online Event parameters: start_time (Unix timestamp), cover (image URL).
	EventParams json.RawMessage `json:"event_params,omitzero"`
	// IsSpherical: Whether this is a 360 live broadcast.
	IsSpherical *bool `json:"is_spherical,omitzero"`
	// OriginalFov: Original camera field of view (int64).
	OriginalFov *int64 `json:"original_fov,omitzero"`
	// CustomLabels: Private labels appearing only in insights.
	CustomLabels []string `json:"custom_labels,omitzero"`
	// FrontZRotation: Front z rotation in degrees for a single fisheye video.
	FrontZRotation *float64 `json:"front_z_rotation,omitzero"`
	// EncodingSettings: Live-360 encoding preset identifier from /broadcaster_encoding_settings.
	EncodingSettings string `json:"encoding_settings,omitzero"`
	// StereoscopicMode: Stereoscopic mode for this video.
	StereoscopicMode string `json:"stereoscopic_mode,omitzero"`
	// CrosspostingActions: Changes to this broadcast's crossposting relationships.
	CrosspostingActions []json.RawMessage `json:"crossposting_actions,omitzero"`
	// EnableBackupIngest: Enable backup ingest; makes stop_on_delete_stream default to false.
	EnableBackupIngest *bool `json:"enable_backup_ingest,omitzero"`
	// SpatialAudioFormat: Spatial audio format; omit for mono/stereo.
	SpatialAudioFormat string `json:"spatial_audio_format,omitzero"`
	// FisheyeVideoCropped: Whether the single fisheye video is cropped.
	FisheyeVideoCropped *bool `json:"fisheye_video_cropped,omitzero"`
	// StopOnDeleteStream: Stop the stream when the RTMP deleteStream command is received.
	StopOnDeleteStream *bool `json:"stop_on_delete_stream,omitzero"`
	// DonateButtonCharityID: Charity ID for the live video's donate button.
	DonateButtonCharityID string `json:"donate_button_charity_id,omitzero"`
	// ScheduleCustomProfileImage: Image file for the scheduled live story and lobby.
	ScheduleCustomProfileImage json.RawMessage `json:"schedule_custom_profile_image,omitzero"`
}

// CreatePageLiveVideo executes FACEBOOK_CREATE_PAGE_LIVE_VIDEO (Create Page Live Video).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreatePageLiveVideo(ctx context.Context, in CreatePageLiveVideoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugCreatePageLiveVideo, in)
}

// CreatePageMessageTemplateParams holds input parameters for [Client.CreatePageMessageTemplate] (FACEBOOK_CREATE_PAGE_MESSAGE_TEMPLATE).
type CreatePageMessageTemplateParams struct {
	// Name: Name of the message template.
	Name string `json:"name"`
	// PageID: Managed Facebook Page ID, not a profile ID.
	PageID string `json:"page_id"`
	// Category: Template category; only UTILITY is supported.
	Category string `json:"category"`
	// Language: Language of the message, for example en_US.
	Language string `json:"language"`
	// Components: HEADER, BODY, and BUTTONS component objects.
	Components []json.RawMessage `json:"components"`
	// ParameterFormat: NAMED for named placeholders and named examples; POSITIONAL is the default when omitted.
	ParameterFormat string `json:"parameter_format,omitzero"`
	// LibraryTemplateName: Name of the library the template belongs to.
	LibraryTemplateName string `json:"library_template_name,omitzero"`
	// LibraryTemplateButtonInputs: Library button input objects defining button types and contents/actions.
	LibraryTemplateButtonInputs []json.RawMessage `json:"library_template_button_inputs,omitzero"`
}

// CreatePageMessageTemplate executes FACEBOOK_CREATE_PAGE_MESSAGE_TEMPLATE (Create Page Message Template).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreatePageMessageTemplate(ctx context.Context, in CreatePageMessageTemplateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("facebook: name is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.Category) == "" {
		return ToolResult{}, nil, errors.New("facebook: category is required")
	}
	if strings.TrimSpace(in.Language) == "" {
		return ToolResult{}, nil, errors.New("facebook: language is required")
	}
	if in.Components == nil {
		return ToolResult{}, nil, errors.New("facebook: components is required")
	}
	return c.execute(ctx, SlugCreatePageMessageTemplate, in)
}

// CreatePhotoPostParams holds input parameters for [Client.CreatePhotoPost] (FACEBOOK_CREATE_PHOTO_POST).
type CreatePhotoPostParams struct {
	// URL: URL of a publicly accessible image to upload.
	URL string `json:"url,omitzero"`
	// Media: Alias for 'photo'.
	Media json.RawMessage `json:"media,omitzero"`
	// Photo: for uploading a local image file (e.g..jpg.png.gif).
	Photo json.RawMessage `json:"photo,omitzero"`
	// Message: Caption text for the photo.
	Message string `json:"message,omitzero"`
	// PageID: The numeric ID of the Facebook Page to post to.
	PageID string `json:"page_id"`
	// Published: Set to true to publish immediately, false to save as unpublished.
	Published *bool `json:"published,omitzero"`
	// BackdatedTime: Unix timestamp to backdate the post.
	BackdatedTime *int64 `json:"backdated_time,omitzero"`
	// ScheduledPublishTime: Unix timestamp for scheduled posts (required if published=false) Must be a future UTC epoch timestamp.
	ScheduledPublishTime *int64 `json:"scheduled_publish_time,omitzero"`
	// BackdatedTimeGranularity: Granularity of backdated time: year, month, day, hour, or min.
	BackdatedTimeGranularity string `json:"backdated_time_granularity,omitzero"`
}

// CreatePhotoPost executes FACEBOOK_CREATE_PHOTO_POST (Create Photo Post).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreatePhotoPost(ctx context.Context, in CreatePhotoPostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugCreatePhotoPost, in)
}

// CreatePostParams holds input parameters for [Client.CreatePost] (FACEBOOK_CREATE_POST).
type CreatePostParams struct {
	// Link: URL to include in the post.
	Link string `json:"link,omitzero"`
	// Message: The text content of the post At least one of `message` or `link` must be non-empty; omitting both causes a validation error.
	Message string `json:"message"`
	// PageID: The numeric ID of the Facebook Page to post to.
	PageID string `json:"page_id"`
	// Published: Set to true to publish immediately, false to save as draft or schedule.
	Published *bool `json:"published,omitzero"`
	// Targeting: Audience targeting specifications.
	Targeting json.RawMessage `json:"targeting,omitzero"`
	// ScheduledPublishTime: Unix timestamp for when the post should be published.
	ScheduledPublishTime *int64 `json:"scheduled_publish_time,omitzero"`
}

// CreatePost executes FACEBOOK_CREATE_POST (Create Post).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreatePost(ctx context.Context, in CreatePostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Message) == "" {
		return ToolResult{}, nil, errors.New("facebook: message is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugCreatePost, in)
}

// CreateVideoPostParams holds input parameters for [Client.CreateVideoPost] (FACEBOOK_CREATE_VIDEO_POST).
type CreateVideoPostParams struct {
	// Title: Title of the video.
	Title string `json:"title,omitzero"`
	// Video: Local video file to upload with Facebook's resumable protocol.
	Video json.RawMessage `json:"video,omitzero"`
	// PageID: The ID of the Facebook Page Must be a Facebook Page ID (not a personal profile ID); the authenticated token must have manage-level access.
	PageID string `json:"page_id"`
	// FileURL: URL of the video file to upload.
	FileURL string `json:"file_url,omitzero"`
	// Published: Whether to publish immediately.
	Published *bool `json:"published,omitzero"`
	// Targeting: Audience targeting specifications.
	Targeting json.RawMessage `json:"targeting,omitzero"`
	// Description: Description of the video.
	Description string `json:"description,omitzero"`
	// ScheduledPublishTime: Unix timestamp to schedule the video post Requires `published=false`; must be a UTC Unix epoch at least ~10 minutes in the future.
	ScheduledPublishTime *int64 `json:"scheduled_publish_time,omitzero"`
}

// CreateVideoPost executes FACEBOOK_CREATE_VIDEO_POST (Create Video Post).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateVideoPost(ctx context.Context, in CreateVideoPostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugCreateVideoPost, in)
}

// DeleteCommentParams holds input parameters for [Client.DeleteComment] (FACEBOOK_DELETE_COMMENT).
type DeleteCommentParams struct {
	// PageID: ID of the Facebook Page that owns the comment.
	PageID string `json:"page_id,omitzero"`
	// CommentID: The ID of the comment to delete.
	CommentID string `json:"comment_id"`
}

// DeleteComment executes FACEBOOK_DELETE_COMMENT (Delete Comment).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("facebook: comment_id is required")
	}
	return c.execute(ctx, SlugDeleteComment, in)
}

// DeleteMessengerPersonaParams holds input parameters for [Client.DeleteMessengerPersona] (FACEBOOK_DELETE_MESSENGER_PERSONA).
type DeleteMessengerPersonaParams struct {
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// PersonaID: ID of the Messenger persona to soft-delete from the selected Page.
	PersonaID string `json:"persona_id"`
}

// DeleteMessengerPersona executes FACEBOOK_DELETE_MESSENGER_PERSONA (Delete Messenger Persona).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteMessengerPersona(ctx context.Context, in DeleteMessengerPersonaParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.PersonaID) == "" {
		return ToolResult{}, nil, errors.New("facebook: persona_id is required")
	}
	return c.execute(ctx, SlugDeleteMessengerPersona, in)
}

// DeleteMessengerProfilePropertiesParams holds input parameters for [Client.DeleteMessengerProfileProperties] (FACEBOOK_DELETE_MESSENGER_PROFILE_PROPERTIES).
type DeleteMessengerProfilePropertiesParams struct {
	// Fields: Array of Messenger Profile property names to delete.
	Fields []string `json:"fields"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}

// DeleteMessengerProfileProperties executes FACEBOOK_DELETE_MESSENGER_PROFILE_PROPERTIES (Delete Messenger Profile Properties).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteMessengerProfileProperties(ctx context.Context, in DeleteMessengerProfilePropertiesParams) (ToolResult, *composio.Response, error) {
	if len(in.Fields) == 0 {
		return ToolResult{}, nil, errors.New("facebook: fields is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugDeleteMessengerProfileProperties, in)
}

// DeletePageMessageTemplateParams holds input parameters for [Client.DeletePageMessageTemplate] (FACEBOOK_DELETE_PAGE_MESSAGE_TEMPLATE).
type DeletePageMessageTemplateParams struct {
	// Name: Required template name.
	Name string `json:"name"`
	// PageID: Managed Facebook Page ID, not a profile ID.
	PageID string `json:"page_id"`
	// TemplateID: Optional template ID limiting deletion to this template; name is still required.
	TemplateID string `json:"template_id,omitzero"`
}

// DeletePageMessageTemplate executes FACEBOOK_DELETE_PAGE_MESSAGE_TEMPLATE (Delete Page Message Template).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeletePageMessageTemplate(ctx context.Context, in DeletePageMessageTemplateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("facebook: name is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugDeletePageMessageTemplate, in)
}

// DeletePostParams holds input parameters for [Client.DeletePost] (FACEBOOK_DELETE_POST).
type DeletePostParams struct {
	// PageID: ID of the Facebook Page that owns the post.
	PageID string `json:"page_id,omitzero"`
	// PostID: The ID of the post to delete The token must have Page-level delete permissions for this post.
	PostID string `json:"post_id"`
}

// DeletePost executes FACEBOOK_DELETE_POST (Delete Post).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeletePost(ctx context.Context, in DeletePostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PostID) == "" {
		return ToolResult{}, nil, errors.New("facebook: post_id is required")
	}
	return c.execute(ctx, SlugDeletePost, in)
}

// ExtendMessengerThreadControlParams holds input parameters for [Client.ExtendMessengerThreadControl] (FACEBOOK_EXTEND_MESSENGER_THREAD_CONTROL).
type ExtendMessengerThreadControlParams struct {
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// Duration: Optional int64 duration in seconds to extend thread control, up to 7 days (604800 seconds).
	Duration *int64 `json:"duration,omitzero"`
	// Recipient: Recipient object containing the customer's PSID as id.
	Recipient json.RawMessage `json:"recipient"`
}

// ExtendMessengerThreadControl executes FACEBOOK_EXTEND_MESSENGER_THREAD_CONTROL (Extend Messenger Thread Control).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ExtendMessengerThreadControl(ctx context.Context, in ExtendMessengerThreadControlParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if raw := bytes.TrimSpace(in.Recipient); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("facebook: recipient is required")
	}
	return c.execute(ctx, SlugExtendMessengerThreadControl, in)
}

// GenerateAdPreviewParams holds input parameters for [Client.GenerateAdPreview] (FACEBOOK_GENERATE_AD_PREVIEW).
type GenerateAdPreviewParams struct {
	// Post: Page post spec when creative contains only object_id set to a Page ID.
	Post json.RawMessage `json:"post,omitzero"`
	// Width: Iframe width in pixels, not the actual ad width; 280 recommended.
	Width *int64 `json:"width,omitzero"`
	// Height: Iframe height in pixels, not the actual ad height; 280 recommended.
	Height *int64 `json:"height,omitzero"`
	// Creative: Required Meta AdCreative specification as a JSON object, not a JSON string.
	Creative json.RawMessage `json:"creative"`
	// EndDate: End date-time for trip.* creative parameters.
	EndDate string `json:"end_date,omitzero"`
	// AdFormat: Required placement format for the preview.
	AdFormat string `json:"ad_format"`
	// StartDate: Start date-time for trip.* creative parameters.
	StartDate string `json:"start_date,omitzero"`
	// AdAccountID: Ad account ID as ASCII digits, with or without act_.
	AdAccountID string `json:"ad_account_id"`
	// PlacePageID: Place Page ID for a dynamic local ad preview.
	PlacePageID string `json:"place_page_id,omitzero"`
	// CreativeFeature: Creative feature used while rendering.
	CreativeFeature string `json:"creative_feature,omitzero"`
	// ProductItemIDs: Product Item IDs for a dynamic preview.
	ProductItemIDs []string `json:"product_item_ids,omitzero"`
	// DynamicAssetLabel: Label selecting an asset customization variation.
	DynamicAssetLabel string `json:"dynamic_asset_label,omitzero"`
	// DynamicCreativeSpec: Dynamic creative specification for dynamic ads.
	DynamicCreativeSpec json.RawMessage `json:"dynamic_creative_spec,omitzero"`
	// DynamicCustomization: Multilingual dynamic ad customization.
	DynamicCustomization json.RawMessage `json:"dynamic_customization,omitzero"`
}

// GenerateAdPreview executes FACEBOOK_GENERATE_AD_PREVIEW (Generate Ad Preview).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) GenerateAdPreview(ctx context.Context, in GenerateAdPreviewParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Creative); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("facebook: creative is required")
	}
	if strings.TrimSpace(in.AdFormat) == "" {
		return ToolResult{}, nil, errors.New("facebook: ad_format is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("facebook: ad_account_id is required")
	}
	return c.execute(ctx, SlugGenerateAdPreview, in)
}

// GetAdAccountDeliveryEstimateParams holds input parameters for [Client.GetAdAccountDeliveryEstimate] (FACEBOOK_GET_AD_ACCOUNT_DELIVERY_ESTIMATE).
type GetAdAccountDeliveryEstimateParams struct {
	// AdAccountID: Ad account ID as digits or with the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
	// TargetingSpec: Required targeting object, e.g.
	TargetingSpec json.RawMessage `json:"targeting_spec"`
	// PromotedObject: Promoted object in ad-set creation format, e.g.
	PromotedObject json.RawMessage `json:"promoted_object,omitzero"`
	// OptimizationGoal: Required optimization goal.
	OptimizationGoal string `json:"optimization_goal"`
}

// GetAdAccountDeliveryEstimate executes FACEBOOK_GET_AD_ACCOUNT_DELIVERY_ESTIMATE (Get Ad Account Delivery Estimate).
func (c *Client) GetAdAccountDeliveryEstimate(ctx context.Context, in GetAdAccountDeliveryEstimateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("facebook: ad_account_id is required")
	}
	if raw := bytes.TrimSpace(in.TargetingSpec); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("facebook: targeting_spec is required")
	}
	if strings.TrimSpace(in.OptimizationGoal) == "" {
		return ToolResult{}, nil, errors.New("facebook: optimization_goal is required")
	}
	return c.execute(ctx, SlugGetAdAccountDeliveryEstimate, in)
}

// GetAdInsightsParams holds input parameters for [Client.GetAdInsights] (FACEBOOK_GET_AD_INSIGHTS).
type GetAdInsightsParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of insight rows requested for this page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Ads Insights fields to return in each row.
	Fields string `json:"fields,omitzero"`
	// DatePreset: Optional preset date window for the Ads Insights report.
	DatePreset string `json:"date_preset,omitzero"`
	// AdvertisingObjectID: Ad account, campaign, ad set, or ad ID to report on.
	AdvertisingObjectID string `json:"advertising_object_id"`
}

// GetAdInsights executes FACEBOOK_GET_AD_INSIGHTS (Get Ad Insights).
func (c *Client) GetAdInsights(ctx context.Context, in GetAdInsightsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdvertisingObjectID) == "" {
		return ToolResult{}, nil, errors.New("facebook: advertising_object_id is required")
	}
	return c.execute(ctx, SlugGetAdInsights, in)
}

// GetAdSetDeliveryEstimateParams holds input parameters for [Client.GetAdSetDeliveryEstimate] (FACEBOOK_GET_AD_SET_DELIVERY_ESTIMATE).
type GetAdSetDeliveryEstimateParams struct {
	// Fields: Optional comma-separated delivery estimate fields, such as estimate_mau_lower_bound, estimate_mau_upper_bound, estimate_ready.
	Fields string `json:"fields,omitzero"`
	// AdSetID: Numeric ad set ID, not an act_ ad account ID.
	AdSetID string `json:"ad_set_id"`
	// TargetingSpec: Hypothetical targeting object override, e.g.
	TargetingSpec json.RawMessage `json:"targeting_spec,omitzero"`
	// PromotedObject: Hypothetical promoted object override in ad set creation format, e.g.
	PromotedObject json.RawMessage `json:"promoted_object,omitzero"`
	// OptimizationGoal: Hypothetical optimization goal override.
	OptimizationGoal string `json:"optimization_goal,omitzero"`
}

// GetAdSetDeliveryEstimate executes FACEBOOK_GET_AD_SET_DELIVERY_ESTIMATE (Get Ad Set Delivery Estimate).
func (c *Client) GetAdSetDeliveryEstimate(ctx context.Context, in GetAdSetDeliveryEstimateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdSetID) == "" {
		return ToolResult{}, nil, errors.New("facebook: ad_set_id is required")
	}
	return c.execute(ctx, SlugGetAdSetDeliveryEstimate, in)
}

// GetCommentParams holds input parameters for [Client.GetComment] (FACEBOOK_GET_COMMENT).
type GetCommentParams struct {
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: ID of the Facebook Page that owns the comment.
	PageID string `json:"page_id,omitzero"`
	// CommentID: The ID of the comment to retrieve.
	CommentID string `json:"comment_id"`
}

// GetComment executes FACEBOOK_GET_COMMENT (Get Comment).
func (c *Client) GetComment(ctx context.Context, in GetCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("facebook: comment_id is required")
	}
	return c.execute(ctx, SlugGetComment, in)
}

// GetCommentsParams holds input parameters for [Client.GetComments] (FACEBOOK_GET_COMMENTS).
type GetCommentsParams struct {
	// After: Opaque cursor from `paging.cursors.after` in a previous response.
	After string `json:"after,omitzero"`
	// Limit: Number of comments to return (max 100).
	Limit *int64 `json:"limit,omitzero"`
	// Order: Order of comments: 'chronological' (oldest first) or 'reverse_chronological' (newest first, default).
	Order string `json:"order,omitzero"`
	// Before: Opaque cursor from `paging.cursors.before` in a previous response.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to return for each comment.
	Fields string `json:"fields,omitzero"`
	// Filter: Filter comments by type: 'stream' returns all comments including replies in flat list (default), 'toplevel' returns only top-level...
	Filter string `json:"filter,omitzero"`
	// PageID: ID of the Facebook Page that owns the post or comment.
	PageID string `json:"page_id,omitzero"`
	// ObjectID: The ID of the post or comment to get comments from.
	ObjectID string `json:"object_id"`
}

// GetComments executes FACEBOOK_GET_COMMENTS (Get Comments).
func (c *Client) GetComments(ctx context.Context, in GetCommentsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("facebook: object_id is required")
	}
	return c.execute(ctx, SlugGetComments, in)
}

// GetConversationMessagesParams holds input parameters for [Client.GetConversationMessages] (FACEBOOK_GET_CONVERSATION_MESSAGES).
type GetConversationMessagesParams struct {
	// After: Opaque cursor from `paging.cursors.after` in a previous response.
	After string `json:"after,omitzero"`
	// Limit: Number of messages to return (max 25).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor from `paging.cursors.before` in a previous response.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to return for each message.
	Fields string `json:"fields,omitzero"`
	// PageID: The ID of the Facebook Page that owns the conversation.
	PageID string `json:"page_id"`
	// ConversationID: The ID of the conversation in the format 't_' followed by a numeric ID (e.g., 't_3638640842939952').
	ConversationID string `json:"conversation_id"`
}

// GetConversationMessages executes FACEBOOK_GET_CONVERSATION_MESSAGES (Get Conversation Messages).
func (c *Client) GetConversationMessages(ctx context.Context, in GetConversationMessagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.ConversationID) == "" {
		return ToolResult{}, nil, errors.New("facebook: conversation_id is required")
	}
	return c.execute(ctx, SlugGetConversationMessages, in)
}

// GetCurrentUserParams holds input parameters for [Client.GetCurrentUser] (FACEBOOK_GET_CURRENT_USER).
type GetCurrentUserParams struct {
	// Fields: Comma-separated list of fields to return for the current user Fields are silently omitted or return null if the access token lacks the...
	Fields string `json:"fields,omitzero"`
}

// GetCurrentUser executes FACEBOOK_GET_CURRENT_USER (Get Current User).
func (c *Client) GetCurrentUser(ctx context.Context, in GetCurrentUserParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetCurrentUser, in)
}

// GetGraphObjectParams holds input parameters for [Client.GetGraphObject] (FACEBOOK_GET_GRAPH_OBJECT).
type GetGraphObjectParams struct {
	// Fields: Optional comma-separated Graph fields to return for this object type.
	Fields string `json:"fields,omitzero"`
	// ObjectID: Facebook Graph object ID, or me for the connected user.
	ObjectID string `json:"object_id"`
}

// GetGraphObject executes FACEBOOK_GET_GRAPH_OBJECT (Get Graph Object).
func (c *Client) GetGraphObject(ctx context.Context, in GetGraphObjectParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("facebook: object_id is required")
	}
	return c.execute(ctx, SlugGetGraphObject, in)
}

// GetGraphObjectsParams holds input parameters for [Client.GetGraphObjects] (FACEBOOK_GET_GRAPH_OBJECTS).
type GetGraphObjectsParams struct {
	// Fields: Optional comma-separated Graph fields to return for every requested object type.
	Fields string `json:"fields,omitzero"`
	// ObjectIDs: Distinct Facebook Graph object IDs to read; use me for the connected user.
	ObjectIDs []string `json:"object_ids"`
}

// GetGraphObjects executes FACEBOOK_GET_GRAPH_OBJECTS (Get Graph Objects).
func (c *Client) GetGraphObjects(ctx context.Context, in GetGraphObjectsParams) (ToolResult, *composio.Response, error) {
	if in.ObjectIDs == nil {
		return ToolResult{}, nil, errors.New("facebook: object_ids is required")
	}
	return c.execute(ctx, SlugGetGraphObjects, in)
}

// GetMessageDetailsParams holds input parameters for [Client.GetMessageDetails] (FACEBOOK_GET_MESSAGE_DETAILS).
type GetMessageDetailsParams struct {
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: ID of the Facebook Page that owns the conversation this message is in.
	PageID string `json:"page_id,omitzero"`
	// MessageID: The ID of the message to retrieve details for.
	MessageID string `json:"message_id"`
}

// GetMessageDetails executes FACEBOOK_GET_MESSAGE_DETAILS (Get Message Details).
func (c *Client) GetMessageDetails(ctx context.Context, in GetMessageDetailsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: message_id is required")
	}
	return c.execute(ctx, SlugGetMessageDetails, in)
}

// GetMessengerCallPermissionsParams holds input parameters for [Client.GetMessengerCallPermissions] (FACEBOOK_GET_MESSENGER_CALL_PERMISSIONS).
type GetMessengerCallPermissionsParams struct {
	// Psid: Required Page-scoped user ID for the person on this Page.
	Psid string `json:"psid"`
	// After: Opaque next-page cursor, if returned.
	After string `json:"after,omitzero"`
	// Limit: Optional Graph page size.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque previous-page cursor, if returned.
	Before string `json:"before,omitzero"`
	// Fields: Optional comma-separated Graph fields or expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}

// GetMessengerCallPermissions executes FACEBOOK_GET_MESSENGER_CALL_PERMISSIONS (Get Messenger Call Permissions).
func (c *Client) GetMessengerCallPermissions(ctx context.Context, in GetMessengerCallPermissionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Psid) == "" {
		return ToolResult{}, nil, errors.New("facebook: psid is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetMessengerCallPermissions, in)
}

// GetMessengerCallSettingsParams holds input parameters for [Client.GetMessengerCallSettings] (FACEBOOK_GET_MESSENGER_CALL_SETTINGS).
type GetMessengerCallSettingsParams struct {
	// After: Opaque next-page cursor returned by Graph.
	After string `json:"after,omitzero"`
	// Limit: Optional Graph page size.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque previous-page cursor returned by Graph.
	Before string `json:"before,omitzero"`
	// Fields: Optional comma-separated Graph fields or expansions, such as audio_enabled,video_enabled,icon_enabled,call_hours,call_routing.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}

// GetMessengerCallSettings executes FACEBOOK_GET_MESSENGER_CALL_SETTINGS (Get Messenger Call Settings).
func (c *Client) GetMessengerCallSettings(ctx context.Context, in GetMessengerCallSettingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetMessengerCallSettings, in)
}

// GetMessengerPersonaParams holds input parameters for [Client.GetMessengerPersona] (FACEBOOK_GET_MESSENGER_PERSONA).
type GetMessengerPersonaParams struct {
	// Fields: Comma-separated Persona fields or Graph expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// PersonaID: ID of the Messenger persona belonging to this Page.
	PersonaID string `json:"persona_id"`
}

// GetMessengerPersona executes FACEBOOK_GET_MESSENGER_PERSONA (Get Messenger Persona).
func (c *Client) GetMessengerPersona(ctx context.Context, in GetMessengerPersonaParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.PersonaID) == "" {
		return ToolResult{}, nil, errors.New("facebook: persona_id is required")
	}
	return c.execute(ctx, SlugGetMessengerPersona, in)
}

// GetMessengerProfileParams holds input parameters for [Client.GetMessengerProfile] (FACEBOOK_GET_MESSENGER_PROFILE).
type GetMessengerProfileParams struct {
	// Fields: Required comma-separated Messenger Profile properties to retrieve:...
	Fields string `json:"fields"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}

// GetMessengerProfile executes FACEBOOK_GET_MESSENGER_PROFILE (Get Messenger Profile).
func (c *Client) GetMessengerProfile(ctx context.Context, in GetMessengerProfileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Fields) == "" {
		return ToolResult{}, nil, errors.New("facebook: fields is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetMessengerProfile, in)
}

// GetMessengerThreadOwnerParams holds input parameters for [Client.GetMessengerThreadOwner] (FACEBOOK_GET_MESSENGER_THREAD_OWNER).
type GetMessengerThreadOwnerParams struct {
	// After: Opaque next-page cursor, if returned.
	After string `json:"after,omitzero"`
	// Limit: Optional Graph page size.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque previous-page cursor, if returned.
	Before string `json:"before,omitzero"`
	// Fields: Optional comma-separated Graph fields or expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
	// Recipient: Required numeric-string Page-scoped user ID (PSID) of the thread's recipient on this Page.
	Recipient string `json:"recipient"`
}

// GetMessengerThreadOwner executes FACEBOOK_GET_MESSENGER_THREAD_OWNER (Get Messenger Thread Owner).
func (c *Client) GetMessengerThreadOwner(ctx context.Context, in GetMessengerThreadOwnerParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.Recipient) == "" {
		return ToolResult{}, nil, errors.New("facebook: recipient is required")
	}
	return c.execute(ctx, SlugGetMessengerThreadOwner, in)
}

// GetPageChatPluginParams holds input parameters for [Client.GetPageChatPlugin] (FACEBOOK_GET_PAGE_CHAT_PLUGIN).
type GetPageChatPluginParams struct {
	// After: Opaque cursor from paging.cursors.after, if returned.
	After string `json:"after,omitzero"`
	// Limit: Optional Graph page size.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor from paging.cursors.before, if returned.
	Before string `json:"before,omitzero"`
	// Fields: Optional Graph field selection.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit ID of a managed Facebook Page.
	PageID string `json:"page_id"`
}

// GetPageChatPlugin executes FACEBOOK_GET_PAGE_CHAT_PLUGIN (Get Page Chat Plugin).
func (c *Client) GetPageChatPlugin(ctx context.Context, in GetPageChatPluginParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPageChatPlugin, in)
}

// GetPageConfigurationParams holds input parameters for [Client.GetPageConfiguration] (FACEBOOK_GET_PAGE_CONFIGURATION).
type GetPageConfigurationParams struct {
	// After: Opaque next-page cursor returned by Graph.
	After string `json:"after,omitzero"`
	// Limit: Optional Graph page size.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque previous-page cursor returned by Graph.
	Before string `json:"before,omitzero"`
	// Fields: Optional comma-separated Graph fields or expansions, such as setting,value.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}

// GetPageConfiguration executes FACEBOOK_GET_PAGE_CONFIGURATION (Get Page Configuration).
func (c *Client) GetPageConfiguration(ctx context.Context, in GetPageConfigurationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPageConfiguration, in)
}

// GetPageConversationsParams holds input parameters for [Client.GetPageConversations] (FACEBOOK_GET_PAGE_CONVERSATIONS).
type GetPageConversationsParams struct {
	// After: Opaque cursor from `paging.cursors.after` in a previous response.
	After string `json:"after,omitzero"`
	// Limit: Number of conversations to return (max 25).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor from `paging.cursors.before` in a previous response.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated fields to return for each conversation.
	Fields string `json:"fields,omitzero"`
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
}

// GetPageConversations executes FACEBOOK_GET_PAGE_CONVERSATIONS (Get Page Conversations).
func (c *Client) GetPageConversations(ctx context.Context, in GetPageConversationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPageConversations, in)
}

// GetPageCustomUserSettingsParams holds input parameters for [Client.GetPageCustomUserSettings] (FACEBOOK_GET_PAGE_CUSTOM_USER_SETTINGS).
type GetPageCustomUserSettingsParams struct {
	// Psid: Required recipient Page-scoped user ID (numeric string) for this Page.
	Psid string `json:"psid"`
	// After: Opaque next-page cursor, if returned.
	After string `json:"after,omitzero"`
	// Limit: Optional Graph page size.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque previous-page cursor, if returned.
	Before string `json:"before,omitzero"`
	// Fields: Optional comma-separated Graph fields or expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit ID of a managed Facebook Page.
	PageID string `json:"page_id"`
}

// GetPageCustomUserSettings executes FACEBOOK_GET_PAGE_CUSTOM_USER_SETTINGS (Get Page Custom User Settings).
func (c *Client) GetPageCustomUserSettings(ctx context.Context, in GetPageCustomUserSettingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Psid) == "" {
		return ToolResult{}, nil, errors.New("facebook: psid is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPageCustomUserSettings, in)
}

// GetPageDetailsParams holds input parameters for [Client.GetPageDetails] (FACEBOOK_GET_PAGE_DETAILS).
type GetPageDetailsParams struct {
	// Fields: Comma-separated list of fields to return for the Page.
	Fields string `json:"fields,omitzero"`
	// PageID: The unique numeric ID of the Facebook Page to get details for.
	PageID string `json:"page_id"`
}

// GetPageDetails executes FACEBOOK_GET_PAGE_DETAILS (Get Page Details).
//
// Security: The upstream response may include a Page access_token field when
// requested or returned by Meta. Treat ToolResult.Data as sensitive and never
// log it verbatim.
func (c *Client) GetPageDetails(ctx context.Context, in GetPageDetailsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPageDetails, in)
}

// GetPageInsightsParams holds input parameters for [Client.GetPageInsights] (FACEBOOK_GET_PAGE_INSIGHTS).
type GetPageInsightsParams struct {
	// Since: Start of date range as Unix timestamp (e.g., '1704067200'), ISO 8601 datetime (e.g., '2024-10-01T00:00:00+0000', '2024-10-01'), or...
	Since string `json:"since,omitzero"`
	// Until: End of date range as Unix timestamp (e.g., '1704672000'), ISO 8601 datetime (e.g., '2025-01-29T05:12:31+0000', '2025-01-29'), or...
	Until string `json:"until,omitzero"`
	// Period: Period for the metrics: day, week, days_28, month, lifetime Using `lifetime` with bounded `since`/`until` ranges produces misleading or...
	Period string `json:"period,omitzero"`
	// Metrics: Comma-separated list of metrics to retrieve.
	Metrics string `json:"metrics,omitzero"`
	// PageID: The ID of the Facebook Page Must be a numeric Page ID; page names, URLs, and personal profile IDs are invalid.
	PageID string `json:"page_id"`
}

// GetPageInsights executes FACEBOOK_GET_PAGE_INSIGHTS (Get Page Insights).
func (c *Client) GetPageInsights(ctx context.Context, in GetPageInsightsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPageInsights, in)
}

// GetPageMessagingFeatureReviewParams holds input parameters for [Client.GetPageMessagingFeatureReview] (FACEBOOK_GET_PAGE_MESSAGING_FEATURE_REVIEW).
type GetPageMessagingFeatureReviewParams struct {
	// After: Opaque cursor for the next page, if returned.
	After string `json:"after,omitzero"`
	// Limit: Maximum nodes per page; omit for Meta's default.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for the previous page, if returned.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated fields or Graph expansions, such as feature,status.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID, selected using FACEBOOK_LIST_MANAGED_PAGES.
	PageID string `json:"page_id"`
}

// GetPageMessagingFeatureReview executes FACEBOOK_GET_PAGE_MESSAGING_FEATURE_REVIEW (Get Page Messaging Feature Review).
func (c *Client) GetPageMessagingFeatureReview(ctx context.Context, in GetPageMessagingFeatureReviewParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPageMessagingFeatureReview, in)
}

// GetPageMessagingOptimizationEligibilityParams holds input parameters for [Client.GetPageMessagingOptimizationEligibility] (FACEBOOK_GET_PAGE_MESSAGING_OPTIMIZATION_ELIGIBILITY).
type GetPageMessagingOptimizationEligibilityParams struct {
	// After: Opaque cursor for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum nodes per page; omit for Meta's default.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated CTXOptimizationEligibility fields or Graph expansions, such as ctm.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID, selected using FACEBOOK_LIST_MANAGED_PAGES.
	PageID string `json:"page_id"`
}

// GetPageMessagingOptimizationEligibility executes FACEBOOK_GET_PAGE_MESSAGING_OPTIMIZATION_ELIGIBILITY (Get Page Messaging Optimization Eligibility).
func (c *Client) GetPageMessagingOptimizationEligibility(ctx context.Context, in GetPageMessagingOptimizationEligibilityParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPageMessagingOptimizationEligibility, in)
}

// GetPagePhotosParams holds input parameters for [Client.GetPagePhotos] (FACEBOOK_GET_PAGE_PHOTOS).
type GetPagePhotosParams struct {
	// Type: Filter by photo type: uploaded, tagged.
	Type string `json:"type,omitzero"`
	// Limit: Number of photos to return (max 100) Use paging cursors from the response to iterate through all available photos in large libraries;...
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of valid Photo fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: The numeric ID of the Facebook Page (e.g., '678594635343968').
	PageID string `json:"page_id"`
}

// GetPagePhotos executes FACEBOOK_GET_PAGE_PHOTOS (Get Page Photos).
func (c *Client) GetPagePhotos(ctx context.Context, in GetPagePhotosParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPagePhotos, in)
}

// GetPagePostsParams holds input parameters for [Client.GetPagePosts] (FACEBOOK_GET_PAGE_POSTS).
type GetPagePostsParams struct {
	// Limit: Number of posts to return (max 100).
	Limit *int64 `json:"limit,omitzero"`
	// Since: Filter posts updated after this time.
	Since string `json:"since,omitzero"`
	// Until: Filter posts updated before this time.
	Until string `json:"until,omitzero"`
	// Fields: Comma-separated list of fields to return for each post.
	Fields string `json:"fields,omitzero"`
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
	// RemovedDeprecatedFields: Internal field to track deprecated fields that were automatically removed.
	RemovedDeprecatedFields []string `json:"removed_deprecated_fields,omitzero"`
}

// GetPagePosts executes FACEBOOK_GET_PAGE_POSTS (Get Page Posts).
func (c *Client) GetPagePosts(ctx context.Context, in GetPagePostsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPagePosts, in)
}

// GetPageProfilePictureParams holds input parameters for [Client.GetPageProfilePicture] (FACEBOOK_GET_PAGE_PROFILE_PICTURE).
type GetPageProfilePictureParams struct {
	// Type: Picture size preset.
	Type string `json:"type,omitzero"`
	// Width: Requested picture width in pixels.
	Width *int64 `json:"width,omitzero"`
	// Height: Requested picture height in pixels.
	Height *int64 `json:"height,omitzero"`
	// PageID: Explicit managed Page ID, selected using FACEBOOK_LIST_MANAGED_PAGES.
	PageID string `json:"page_id"`
	// Redirect: Must be false: return JSON metadata, never redirect to image bytes.
	Redirect *bool `json:"redirect,omitzero"`
}

// GetPageProfilePicture executes FACEBOOK_GET_PAGE_PROFILE_PICTURE (Get Page Profile Picture).
func (c *Client) GetPageProfilePicture(ctx context.Context, in GetPageProfilePictureParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPageProfilePicture, in)
}

// GetPageRolesParams holds input parameters for [Client.GetPageRoles] (FACEBOOK_GET_PAGE_ROLES).
type GetPageRolesParams struct {
	// After: Cursor string for forward pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of roles to return per request.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor string for backward pagination.
	Before string `json:"before,omitzero"`
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
}

// GetPageRoles executes FACEBOOK_GET_PAGE_ROLES (Get Page Roles).
func (c *Client) GetPageRoles(ctx context.Context, in GetPageRolesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPageRoles, in)
}

// GetPageShopSetupStatusParams holds input parameters for [Client.GetPageShopSetupStatus] (FACEBOOK_GET_PAGE_SHOP_SETUP_STATUS).
type GetPageShopSetupStatusParams struct {
	// After: Opaque next-page cursor.
	After string `json:"after,omitzero"`
	// Limit: Maximum nodes per page; omit for Meta's default.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque previous-page cursor.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated CommerceMerchantSettingsSetupStatus fields or Graph expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID, selected using FACEBOOK_LIST_MANAGED_PAGES.
	PageID string `json:"page_id"`
}

// GetPageShopSetupStatus executes FACEBOOK_GET_PAGE_SHOP_SETUP_STATUS (Get Page Shop Setup Status).
func (c *Client) GetPageShopSetupStatus(ctx context.Context, in GetPageShopSetupStatusParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPageShopSetupStatus, in)
}

// GetPageTaggedPostsParams holds input parameters for [Client.GetPageTaggedPosts] (FACEBOOK_GET_PAGE_TAGGED_POSTS).
type GetPageTaggedPostsParams struct {
	// Limit: Number of posts to return (max 100).
	Limit *int64 `json:"limit,omitzero"`
	// Since: Filter posts updated after this time.
	Since string `json:"since,omitzero"`
	// Until: Filter posts updated before this time.
	Until string `json:"until,omitzero"`
	// Fields: Comma-separated list of fields to return for each post.
	Fields string `json:"fields,omitzero"`
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
}

// GetPageTaggedPosts executes FACEBOOK_GET_PAGE_TAGGED_POSTS (Get Page Tagged Posts).
func (c *Client) GetPageTaggedPosts(ctx context.Context, in GetPageTaggedPostsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPageTaggedPosts, in)
}

// GetPageVideosParams holds input parameters for [Client.GetPageVideos] (FACEBOOK_GET_PAGE_VIDEOS).
type GetPageVideosParams struct {
	// Type: Filter by video type: uploaded, tagged.
	Type string `json:"type,omitzero"`
	// Limit: Number of videos to return (max 100) Controls only the first batch; iterate through paging cursors (`paging.cursors.after`) until no...
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to return for each video The `source` field returns time-limited URLs; download or process promptly...
	Fields string `json:"fields,omitzero"`
	// PageID: The numeric ID of the Facebook Page.
	PageID string `json:"page_id"`
}

// GetPageVideos executes FACEBOOK_GET_PAGE_VIDEOS (Get Page Videos).
func (c *Client) GetPageVideos(ctx context.Context, in GetPageVideosParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetPageVideos, in)
}

// GetPostParams holds input parameters for [Client.GetPost] (FACEBOOK_GET_POST).
type GetPostParams struct {
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: ID of the Facebook Page that owns the post.
	PageID string `json:"page_id,omitzero"`
	// PostID: The ID of the post to retrieve.
	PostID string `json:"post_id"`
}

// GetPost executes FACEBOOK_GET_POST (Get Post).
func (c *Client) GetPost(ctx context.Context, in GetPostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PostID) == "" {
		return ToolResult{}, nil, errors.New("facebook: post_id is required")
	}
	return c.execute(ctx, SlugGetPost, in)
}

// GetPostInsightsParams holds input parameters for [Client.GetPostInsights] (FACEBOOK_GET_POST_INSIGHTS).
type GetPostInsightsParams struct {
	// Period: Period for the metrics (only applicable for some metrics): lifetime Supports since/until parameters in UTC; convert from user timezone...
	Period string `json:"period,omitzero"`
	// Metrics: Comma-separated list of metrics to retrieve.
	Metrics string `json:"metrics,omitzero"`
	// PageID: ID of the Facebook Page that owns the post.
	PageID string `json:"page_id,omitzero"`
	// PostID: The ID of the post to get insights for.
	PostID string `json:"post_id"`
}

// GetPostInsights executes FACEBOOK_GET_POST_INSIGHTS (Get Post Insights).
func (c *Client) GetPostInsights(ctx context.Context, in GetPostInsightsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PostID) == "" {
		return ToolResult{}, nil, errors.New("facebook: post_id is required")
	}
	return c.execute(ctx, SlugGetPostInsights, in)
}

// GetPostReactionsParams holds input parameters for [Client.GetPostReactions] (FACEBOOK_GET_POST_REACTIONS).
type GetPostReactionsParams struct {
	// Type: Filter by reaction type: LIKE, LOVE, WOW, HAHA, SAD, ANGRY, THANKFUL.
	Type string `json:"type,omitzero"`
	// Limit: Number of reactions to return (max 100).
	Limit *int64 `json:"limit,omitzero"`
	// PageID: ID of the Facebook Page that owns the post.
	PageID string `json:"page_id,omitzero"`
	// PostID: The ID of the post to get reactions for.
	PostID string `json:"post_id"`
	// Summary: Include summary with total count per reaction type.
	Summary *bool `json:"summary,omitzero"`
}

// GetPostReactions executes FACEBOOK_GET_POST_REACTIONS (Get Post Reactions).
func (c *Client) GetPostReactions(ctx context.Context, in GetPostReactionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PostID) == "" {
		return ToolResult{}, nil, errors.New("facebook: post_id is required")
	}
	return c.execute(ctx, SlugGetPostReactions, in)
}

// GetResumableUploadOffsetParams holds input parameters for [Client.GetResumableUploadOffset] (FACEBOOK_GET_RESUMABLE_UPLOAD_OFFSET).
type GetResumableUploadOffsetParams struct {
	// UploadSessionID: Entire opaque session ID returned by Start Resumable Upload, including upload: and any padding or signature.
	UploadSessionID string `json:"upload_session_id"`
}

// GetResumableUploadOffset executes FACEBOOK_GET_RESUMABLE_UPLOAD_OFFSET (Get Resumable Upload Offset).
func (c *Client) GetResumableUploadOffset(ctx context.Context, in GetResumableUploadOffsetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UploadSessionID) == "" {
		return ToolResult{}, nil, errors.New("facebook: upload_session_id is required")
	}
	return c.execute(ctx, SlugGetResumableUploadOffset, in)
}

// GetScheduledPostsParams holds input parameters for [Client.GetScheduledPosts] (FACEBOOK_GET_SCHEDULED_POSTS).
type GetScheduledPostsParams struct {
	// Limit: Number of posts to return (max 100).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to return for each post.
	Fields string `json:"fields,omitzero"`
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
}

// GetScheduledPosts executes FACEBOOK_GET_SCHEDULED_POSTS (Get Scheduled Posts).
func (c *Client) GetScheduledPosts(ctx context.Context, in GetScheduledPostsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugGetScheduledPosts, in)
}

// GetUserPagesParams holds input parameters for [Client.GetUserPages] (FACEBOOK_GET_USER_PAGES).
type GetUserPagesParams struct {
	// After: Cursor string for pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of pages to return per request.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to return for each page.
	Fields string `json:"fields,omitzero"`
	// UserID: The ID of the user whose pages to retrieve.
	UserID string `json:"user_id,omitzero"`
	// ComposioExecutionMessage: Execution message from preprocessing.
	ComposioExecutionMessage string `json:"composio_execution_message,omitzero"`
}

// GetUserPages executes FACEBOOK_GET_USER_PAGES (Get User Pages (Deprecated)).
//
// Security: The upstream response may include Page access_token values
// returned by Meta. Treat ToolResult.Data as sensitive and never log it
// verbatim.
//
// Deprecated: Marked deprecated in the Composio Facebook toolkit documentation. Prefer [Client.ListManagedPages].
func (c *Client) GetUserPages(ctx context.Context, in GetUserPagesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetUserPages, in)
}

// LikePostOrCommentParams holds input parameters for [Client.LikePostOrComment] (FACEBOOK_LIKE_POST_OR_COMMENT).
type LikePostOrCommentParams struct {
	// Type: Reaction type: Currently only LIKE is supported via API.
	Type string `json:"type,omitzero"`
	// PageID: ID of the Facebook Page that owns the post or comment.
	PageID string `json:"page_id,omitzero"`
	// ObjectID: The ID of the post or comment to react to.
	ObjectID string `json:"object_id"`
}

// LikePostOrComment executes FACEBOOK_LIKE_POST_OR_COMMENT (Add Reaction).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) LikePostOrComment(ctx context.Context, in LikePostOrCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("facebook: object_id is required")
	}
	return c.execute(ctx, SlugLikePostOrComment, in)
}

// ListAdAccountCampaignsParams holds input parameters for [Client.ListAdAccountCampaigns] (FACEBOOK_LIST_AD_ACCOUNT_CAMPAIGNS).
type ListAdAccountCampaignsParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of campaigns to request.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Campaign fields to return.
	Fields string `json:"fields,omitzero"`
	// TimeRange: Date range used to aggregate insights metrics.
	TimeRange json.RawMessage `json:"time_range,omitzero"`
	// DatePreset: Predefined date range used to aggregate insights metrics.
	DatePreset string `json:"date_preset,omitzero"`
	// IsCompleted: Whether to return completed campaigns.
	IsCompleted *bool `json:"is_completed,omitzero"`
	// AdAccountID: Numeric Facebook ad account ID, with or without the 'act_' prefix.
	AdAccountID string `json:"ad_account_id"`
	// EffectiveStatus: Effective campaign statuses to include.
	EffectiveStatus []string `json:"effective_status,omitzero"`
}

// ListAdAccountCampaigns executes FACEBOOK_LIST_AD_ACCOUNT_CAMPAIGNS (List Ad Account Campaigns).
func (c *Client) ListAdAccountCampaigns(ctx context.Context, in ListAdAccountCampaignsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("facebook: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountCampaigns, in)
}

// ListAdAccountsParams holds input parameters for [Client.ListAdAccounts] (FACEBOOK_LIST_AD_ACCOUNTS).
type ListAdAccountsParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of ad accounts to return per request (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to return for each ad account.
	Fields string `json:"fields,omitzero"`
}

// ListAdAccounts executes FACEBOOK_LIST_AD_ACCOUNTS (List Ad Accounts).
func (c *Client) ListAdAccounts(ctx context.Context, in ListAdAccountsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListAdAccounts, in)
}

// ListAdsParams holds input parameters for [Client.ListAds] (FACEBOOK_LIST_ADS).
type ListAdsParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of ads to request in one page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of Ad fields to return.
	Fields string `json:"fields,omitzero"`
	// ParentID: Advertising parent ID; ad account IDs use the act_ prefix.
	ParentID string `json:"parent_id"`
}

// ListAds executes FACEBOOK_LIST_ADS (List Ads).
func (c *Client) ListAds(ctx context.Context, in ListAdsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ParentID) == "" {
		return ToolResult{}, nil, errors.New("facebook: parent_id is required")
	}
	return c.execute(ctx, SlugListAds, in)
}

// ListAlbumPhotosParams holds input parameters for [Client.ListAlbumPhotos] (FACEBOOK_LIST_ALBUM_PHOTOS).
type ListAlbumPhotosParams struct {
	// After: Opaque paging.cursors.after value.
	After string `json:"after,omitzero"`
	// Limit: Maximum photos per response page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque paging.cursors.before value.
	Before string `json:"before,omitzero"`
	// Fields: Graph Photo fields and expansions to return, comma-separated.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Page ID used to obtain its Page access token.
	PageID string `json:"page_id"`
	// AlbumID: ID of an existing album belonging to this Page.
	AlbumID string `json:"album_id"`
}

// ListAlbumPhotos executes FACEBOOK_LIST_ALBUM_PHOTOS (List Album Photos).
func (c *Client) ListAlbumPhotos(ctx context.Context, in ListAlbumPhotosParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.AlbumID) == "" {
		return ToolResult{}, nil, errors.New("facebook: album_id is required")
	}
	return c.execute(ctx, SlugListAlbumPhotos, in)
}

// ListAssignedAdAccountsParams holds input parameters for [Client.ListAssignedAdAccounts] (FACEBOOK_LIST_ASSIGNED_AD_ACCOUNTS).
type ListAssignedAdAccountsParams struct {
	// After: Cursor for forward pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of ad accounts to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to return for each assigned ad account.
	Fields string `json:"fields,omitzero"`
	// BusinessUserID: The ID of the business-scoped user whose assigned ad accounts to retrieve.
	BusinessUserID string `json:"business_user_id"`
}

// ListAssignedAdAccounts executes FACEBOOK_LIST_ASSIGNED_AD_ACCOUNTS (List Assigned Ad Accounts).
func (c *Client) ListAssignedAdAccounts(ctx context.Context, in ListAssignedAdAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessUserID) == "" {
		return ToolResult{}, nil, errors.New("facebook: business_user_id is required")
	}
	return c.execute(ctx, SlugListAssignedAdAccounts, in)
}

// ListBusinessAdAccountsParams holds input parameters for [Client.ListBusinessAdAccounts] (FACEBOOK_LIST_BUSINESS_AD_ACCOUNTS).
type ListBusinessAdAccountsParams struct {
	// After: Forward-pagination cursor from paging.cursors.after in a previous response.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of ad accounts to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated AdAccount fields to return.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Facebook Business ID whose client ad accounts should be listed.
	BusinessID string `json:"business_id"`
	// SearchQuery: Search text used to filter the client ad accounts.
	SearchQuery string `json:"search_query,omitzero"`
}

// ListBusinessAdAccounts executes FACEBOOK_LIST_BUSINESS_AD_ACCOUNTS (List Business Ad Accounts).
func (c *Client) ListBusinessAdAccounts(ctx context.Context, in ListBusinessAdAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("facebook: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessAdAccounts, in)
}

// ListBusinessesParams holds input parameters for [Client.ListBusinesses] (FACEBOOK_LIST_BUSINESSES).
type ListBusinessesParams struct {
	// After: Opaque continuation cursor returned by a previous call.
	After string `json:"after,omitzero"`
	// Limit: Maximum businesses to return in one page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Business fields to return.
	Fields string `json:"fields,omitzero"`
}

// ListBusinesses executes FACEBOOK_LIST_BUSINESSES (List Businesses).
func (c *Client) ListBusinesses(ctx context.Context, in ListBusinessesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListBusinesses, in)
}

// ListClientPagesParams holds input parameters for [Client.ListClientPages] (FACEBOOK_LIST_CLIENT_PAGES).
type ListClientPagesParams struct {
	// After: Opaque continuation cursor returned by a previous call.
	After string `json:"after,omitzero"`
	// Limit: Maximum client Pages to request in one page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Page fields to return.
	Fields string `json:"fields,omitzero"`
	// Summary: Set to total_count to have Facebook return summary.total_count.
	Summary string `json:"summary,omitzero"`
	// BusinessID: Business Manager business ID whose client Pages to list.
	BusinessID string `json:"business_id"`
}

// ListClientPages executes FACEBOOK_LIST_CLIENT_PAGES (List Client Pages).
func (c *Client) ListClientPages(ctx context.Context, in ListClientPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("facebook: business_id is required")
	}
	return c.execute(ctx, SlugListClientPages, in)
}

// ListGlobalBrandChildPagesParams holds input parameters for [Client.ListGlobalBrandChildPages] (FACEBOOK_LIST_GLOBAL_BRAND_CHILD_PAGES).
type ListGlobalBrandChildPagesParams struct {
	// After: Opaque paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Requested number of Pages per result page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Page fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit ID of a managed Facebook Page.
	PageID string `json:"page_id"`
}

// ListGlobalBrandChildPages executes FACEBOOK_LIST_GLOBAL_BRAND_CHILD_PAGES (List Global Brand Child Pages).
func (c *Client) ListGlobalBrandChildPages(ctx context.Context, in ListGlobalBrandChildPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListGlobalBrandChildPages, in)
}

// ListManagedPagesParams holds input parameters for [Client.ListManagedPages] (FACEBOOK_LIST_MANAGED_PAGES).
type ListManagedPagesParams struct {
	// After: Cursor string for forward pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of pages to retrieve per request.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor string for backward pagination.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to return for each managed page.
	Fields string `json:"fields,omitzero"`
	// UserID: The ID of the user whose managed pages to retrieve.
	UserID string `json:"user_id,omitzero"`
}

// ListManagedPages executes FACEBOOK_LIST_MANAGED_PAGES (List Managed Pages).
//
// Security: The upstream response may include Page access_token values
// returned by Meta. Prefer [Client.ListPages] to omit tokens from structured
// fields and formatted output, and never log ToolResult.Data verbatim.
func (c *Client) ListManagedPages(ctx context.Context, in ListManagedPagesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListManagedPages, in)
}

// ListMessengerLeadFormsParams holds input parameters for [Client.ListMessengerLeadForms] (FACEBOOK_LIST_MESSENGER_LEAD_FORMS).
type ListMessengerLeadFormsParams struct {
	// After: Opaque next-page cursor returned by Graph.
	After string `json:"after,omitzero"`
	// Limit: Optional Graph page size.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque previous-page cursor returned by Graph.
	Before string `json:"before,omitzero"`
	// Fields: Optional comma-separated Graph fields or expansions, such as id,privacy_url,first_step_id.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}

// ListMessengerLeadForms executes FACEBOOK_LIST_MESSENGER_LEAD_FORMS (List Messenger Lead Forms).
func (c *Client) ListMessengerLeadForms(ctx context.Context, in ListMessengerLeadFormsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListMessengerLeadForms, in)
}

// ListMessengerPersonasParams holds input parameters for [Client.ListMessengerPersonas] (FACEBOOK_LIST_MESSENGER_PERSONAS).
type ListMessengerPersonasParams struct {
	// After: Opaque paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Optional Graph page size.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Optional comma-separated Persona fields or Graph expansions, such as id,name,profile_picture_url.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}

// ListMessengerPersonas executes FACEBOOK_LIST_MESSENGER_PERSONAS (List Messenger Personas).
func (c *Client) ListMessengerPersonas(ctx context.Context, in ListMessengerPersonasParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListMessengerPersonas, in)
}

// ListObjectAttachmentsParams holds input parameters for [Client.ListObjectAttachments] (FACEBOOK_LIST_OBJECT_ATTACHMENTS).
type ListObjectAttachmentsParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum attachments to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated attachment fields to return.
	Fields string `json:"fields,omitzero"`
	// ObjectID: Facebook Graph object ID, typically a composite Page post ID.
	ObjectID string `json:"object_id"`
}

// ListObjectAttachments executes FACEBOOK_LIST_OBJECT_ATTACHMENTS (List Object Attachments).
func (c *Client) ListObjectAttachments(ctx context.Context, in ListObjectAttachmentsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("facebook: object_id is required")
	}
	return c.execute(ctx, SlugListObjectAttachments, in)
}

// ListObjectLikesParams holds input parameters for [Client.ListObjectLikes] (FACEBOOK_LIST_OBJECT_LIKES).
type ListObjectLikesParams struct {
	// After: Opaque after cursor.
	After string `json:"after,omitzero"`
	// Limit: Requested page size.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque before cursor.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated fields or Graph expansions on returned User/Page nodes; availability depends on permissions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Page ID used to resolve a Page access token.
	PageID string `json:"page_id"`
	// Summary: Request summary.total_count, an approximate count subject to privacy filtering.
	Summary *bool `json:"summary,omitzero"`
	// ObjectID: Graph object ID: numeric or underscore-separated numeric segments, including compound comment IDs.
	ObjectID string `json:"object_id"`
}

// ListObjectLikes executes FACEBOOK_LIST_OBJECT_LIKES (List Object Likes).
func (c *Client) ListObjectLikes(ctx context.Context, in ListObjectLikesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("facebook: object_id is required")
	}
	return c.execute(ctx, SlugListObjectLikes, in)
}

// ListOwnedAdAccountsParams holds input parameters for [Client.ListOwnedAdAccounts] (FACEBOOK_LIST_OWNED_AD_ACCOUNTS).
type ListOwnedAdAccountsParams struct {
	// After: Opaque continuation cursor returned by a previous call.
	After string `json:"after,omitzero"`
	// Limit: Maximum ad accounts to request in one page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated ad account fields to return.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Business Manager business ID whose owned ad accounts to list.
	BusinessID string `json:"business_id"`
	// SearchQuery: Meta account search query used to filter the results.
	SearchQuery string `json:"search_query,omitzero"`
	// IncludeSharedAdAccounts: Whether to include shared ad accounts where Meta supports it.
	IncludeSharedAdAccounts *bool `json:"include_shared_ad_accounts,omitzero"`
}

// ListOwnedAdAccounts executes FACEBOOK_LIST_OWNED_AD_ACCOUNTS (List Owned Ad Accounts).
func (c *Client) ListOwnedAdAccounts(ctx context.Context, in ListOwnedAdAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("facebook: business_id is required")
	}
	return c.execute(ctx, SlugListOwnedAdAccounts, in)
}

// ListOwnedPagesParams holds input parameters for [Client.ListOwnedPages] (FACEBOOK_LIST_OWNED_PAGES).
type ListOwnedPagesParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of Pages to return per request (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Page fields to return.
	Fields string `json:"fields,omitzero"`
	// Summary: Set to 'total_count' to include the total number of owned Pages in summary.total_count.
	Summary string `json:"summary,omitzero"`
	// BusinessID: The Business Manager business ID whose owned Pages to list.
	BusinessID string `json:"business_id"`
}

// ListOwnedPages executes FACEBOOK_LIST_OWNED_PAGES (List Owned Pages).
func (c *Client) ListOwnedPages(ctx context.Context, in ListOwnedPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("facebook: business_id is required")
	}
	return c.execute(ctx, SlugListOwnedPages, in)
}

// ListPageAdsPostsParams holds input parameters for [Client.ListPageAdsPosts] (FACEBOOK_LIST_PAGE_ADS_POSTS).
type ListPageAdsPostsParams struct {
	// After: Forward cursor returned as next_cursor by a previous call.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of ad-created Page posts to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Since: Lower time boundary accepted by the Graph API, such as a Unix timestamp.
	Since string `json:"since,omitzero"`
	// Until: Upper time boundary accepted by the Graph API, such as a Unix timestamp.
	Until string `json:"until,omitzero"`
	// Before: Backward cursor from paging.cursors.before in a previous response.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Page post fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
	// ExcludeDynamicAds: Whether to exclude posts created for dynamic ads.
	ExcludeDynamicAds *bool `json:"exclude_dynamic_ads,omitzero"`
	// IncludeInlineCreate: Whether to include posts created inline during ad creation.
	IncludeInlineCreate *bool `json:"include_inline_create,omitzero"`
}

// ListPageAdsPosts executes FACEBOOK_LIST_PAGE_ADS_POSTS (List Page Ads Posts).
func (c *Client) ListPageAdsPosts(ctx context.Context, in ListPageAdsPostsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageAdsPosts, in)
}

// ListPageAgenciesParams holds input parameters for [Client.ListPageAgencies] (FACEBOOK_LIST_PAGE_AGENCIES).
type ListPageAgenciesParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum businesses per page; Meta may return fewer.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Business fields and agency access fields, or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}

// ListPageAgencies executes FACEBOOK_LIST_PAGE_AGENCIES (List Page Agencies).
func (c *Client) ListPageAgencies(ctx context.Context, in ListPageAgenciesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageAgencies, in)
}

// ListPageAlbumsParams holds input parameters for [Client.ListPageAlbums] (FACEBOOK_LIST_PAGE_ALBUMS).
type ListPageAlbumsParams struct {
	// After: Opaque continuation cursor returned by a previous call.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of albums to request in this page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Provider cursor from paging.cursors.before for a previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Album fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
}

// ListPageAlbums executes FACEBOOK_LIST_PAGE_ALBUMS (List Page Albums).
func (c *Client) ListPageAlbums(ctx context.Context, in ListPageAlbumsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageAlbums, in)
}

// ListPageAssignedUsersParams holds input parameters for [Client.ListPageAssignedUsers] (FACEBOOK_LIST_PAGE_ASSIGNED_USERS).
type ListPageAssignedUsersParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum users per page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated AssignedUser fields or Graph field expansions, such as id,name,tasks,permitted_tasks.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Page ID.
	PageID string `json:"page_id"`
	// Summary: Summary fields to request, such as total_count.
	Summary string `json:"summary,omitzero"`
	// Business: Required numeric ID of the business associated with this Page.
	Business string `json:"business"`
}

// ListPageAssignedUsers executes FACEBOOK_LIST_PAGE_ASSIGNED_USERS (List Page Assigned Users).
func (c *Client) ListPageAssignedUsers(ctx context.Context, in ListPageAssignedUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.Business) == "" {
		return ToolResult{}, nil, errors.New("facebook: business is required")
	}
	return c.execute(ctx, SlugListPageAssignedUsers, in)
}

// ListPageAuthoredPostsParams holds input parameters for [Client.ListPageAuthoredPosts] (FACEBOOK_LIST_PAGE_AUTHORED_POSTS).
type ListPageAuthoredPostsParams struct {
	// Q: Text to search for in Page-authored posts.
	Q string `json:"q,omitzero"`
	// After: Opaque continuation cursor returned by a previous call.
	After string `json:"after,omitzero"`
	// Limit: Maximum Page-authored posts to request in one page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Since: Lower post-time boundary as a Unix timestamp or ISO 8601 datetime.
	Since string `json:"since,omitzero"`
	// Before: Provider cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated post fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
	// ShowExpired: Whether to include expired Page-authored posts.
	ShowExpired *bool `json:"show_expired,omitzero"`
	// IncludeHidden: Whether to include Page-authored posts that are hidden.
	IncludeHidden *bool `json:"include_hidden,omitzero"`
	// LocationFilter: Set to LOCATION to return posts associated with a location.
	LocationFilter string `json:"location_filter,omitzero"`
}

// ListPageAuthoredPosts executes FACEBOOK_LIST_PAGE_AUTHORED_POSTS (List Page-Authored Posts).
func (c *Client) ListPageAuthoredPosts(ctx context.Context, in ListPageAuthoredPostsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageAuthoredPosts, in)
}

// ListPageBlockedUsersParams holds input parameters for [Client.ListPageBlockedUsers] (FACEBOOK_LIST_PAGE_BLOCKED_USERS).
type ListPageBlockedUsersParams struct {
	// Uid: ID of a person blocked from the Page to filter by.
	Uid *int64 `json:"uid,omitzero"`
	// User: Person blocked from the Page to filter by.
	User *int64 `json:"user,omitzero"`
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum profiles per page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Optional comma-separated Profile fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit ID of a managed Facebook Page.
	PageID string `json:"page_id"`
}

// ListPageBlockedUsers executes FACEBOOK_LIST_PAGE_BLOCKED_USERS (List Page Blocked Users).
func (c *Client) ListPageBlockedUsers(ctx context.Context, in ListPageBlockedUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageBlockedUsers, in)
}

// ListPageCallToActionsParams holds input parameters for [Client.ListPageCallToActions] (FACEBOOK_LIST_PAGE_CALL_TO_ACTIONS).
type ListPageCallToActionsParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum results per page; Meta may return fewer.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated PageCallToAction fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Facebook Page ID, not a User ID.
	PageID string `json:"page_id"`
}

// ListPageCallToActions executes FACEBOOK_LIST_PAGE_CALL_TO_ACTIONS (List Page Call To Actions).
func (c *Client) ListPageCallToActions(ctx context.Context, in ListPageCallToActionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageCallToActions, in)
}

// ListPageCanvasElementsParams holds input parameters for [Client.ListPageCanvasElements] (FACEBOOK_LIST_PAGE_CANVAS_ELEMENTS).
type ListPageCanvasElementsParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Requested number of elements per page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated CanvasBodyElement fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit ID of a managed Facebook Page.
	PageID string `json:"page_id"`
}

// ListPageCanvasElements executes FACEBOOK_LIST_PAGE_CANVAS_ELEMENTS (List Page Canvas Elements).
func (c *Client) ListPageCanvasElements(ctx context.Context, in ListPageCanvasElementsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageCanvasElements, in)
}

// ListPageCanvasesParams holds input parameters for [Client.ListPageCanvases] (FACEBOOK_LIST_PAGE_CANVASES).
type ListPageCanvasesParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum results per page; Meta may return fewer.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Canvas fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
	// IsHidden: Filter hidden (true) or non-hidden (false) Instant Experiences.
	IsHidden *bool `json:"is_hidden,omitzero"`
	// IsPublished: Filter published (true) or unpublished (false) Instant Experiences.
	IsPublished *bool `json:"is_published,omitzero"`
}

// ListPageCanvases executes FACEBOOK_LIST_PAGE_CANVASES (List Page Canvases).
func (c *Client) ListPageCanvases(ctx context.Context, in ListPageCanvasesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageCanvases, in)
}

// ListPageCrosspostPagesParams holds input parameters for [Client.ListPageCrosspostPages] (FACEBOOK_LIST_PAGE_CROSSPOST_PAGES).
type ListPageCrosspostPagesParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum results per page; Meta may return fewer.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Page fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit ID of a managed Facebook Page.
	PageID string `json:"page_id"`
}

// ListPageCrosspostPages executes FACEBOOK_LIST_PAGE_CROSSPOST_PAGES (List Page Crosspost Pages).
func (c *Client) ListPageCrosspostPages(ctx context.Context, in ListPageCrosspostPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageCrosspostPages, in)
}

// ListPageCustomLabelsParams holds input parameters for [Client.ListPageCustomLabels] (FACEBOOK_LIST_PAGE_CUSTOM_LABELS).
type ListPageCustomLabelsParams struct {
	// After: Opaque paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Requested number of labels per page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated PageUserMessageThreadLabel fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit ID of a managed Facebook Page.
	PageID string `json:"page_id"`
}

// ListPageCustomLabels executes FACEBOOK_LIST_PAGE_CUSTOM_LABELS (List Page Custom Labels).
func (c *Client) ListPageCustomLabels(ctx context.Context, in ListPageCustomLabelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageCustomLabels, in)
}

// ListPageEventsParams holds input parameters for [Client.ListPageEvents] (FACEBOOK_LIST_PAGE_EVENTS).
type ListPageEventsParams struct {
	// After: Opaque continuation cursor returned by a previous call.
	After string `json:"after,omitzero"`
	// Limit: Maximum events to request in one page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Provider cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated event fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
	// TimeFilter: Return only past or upcoming events.
	TimeFilter string `json:"time_filter,omitzero"`
}

// ListPageEvents executes FACEBOOK_LIST_PAGE_EVENTS (List Page Events).
func (c *Client) ListPageEvents(ctx context.Context, in ListPageEventsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageEvents, in)
}

// ListPageImageCopyrightsParams holds input parameters for [Client.ListPageImageCopyrights] (FACEBOOK_LIST_PAGE_IMAGE_COPYRIGHTS).
type ListPageImageCopyrightsParams struct {
	// After: Opaque paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Requested number of copyrights per page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated ImageCopyright fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit ID of a managed Facebook Page.
	PageID string `json:"page_id"`
}

// ListPageImageCopyrights executes FACEBOOK_LIST_PAGE_IMAGE_COPYRIGHTS (List Page Image Copyrights).
func (c *Client) ListPageImageCopyrights(ctx context.Context, in ListPageImageCopyrightsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageImageCopyrights, in)
}

// ListPageLeadgenFormsParams holds input parameters for [Client.ListPageLeadgenForms] (FACEBOOK_LIST_PAGE_LEADGEN_FORMS).
type ListPageLeadgenFormsParams struct {
	// After: Opaque continuation cursor returned by a previous call.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of lead forms to return on this page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated LeadgenForm metadata fields to return: id, name, status, locale, created_time, leads_count, page_id, and privacy_policy_url.
	Fields string `json:"fields,omitzero"`
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
}

// ListPageLeadgenForms executes FACEBOOK_LIST_PAGE_LEADGEN_FORMS (List Page Leadgen Forms).
func (c *Client) ListPageLeadgenForms(ctx context.Context, in ListPageLeadgenFormsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageLeadgenForms, in)
}

// ListPageLikedPagesParams holds input parameters for [Client.ListPageLikedPages] (FACEBOOK_LIST_PAGE_LIKED_PAGES).
type ListPageLikedPagesParams struct {
	// After: Opaque cursor from paging.cursors.after.
	After string `json:"after,omitzero"`
	// Limit: Requested page size; Graph may return fewer Pages.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor from paging.cursors.before.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Page fields or Graph field expansions; restricted fields may need additional permissions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
	// TargetID: Optional numeric Page ID to filter the liked Pages (target_id).
	TargetID string `json:"target_id,omitzero"`
}

// ListPageLikedPages executes FACEBOOK_LIST_PAGE_LIKED_PAGES (List Page Liked Pages).
func (c *Client) ListPageLikedPages(ctx context.Context, in ListPageLikedPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageLikedPages, in)
}

// ListPageLocationsParams holds input parameters for [Client.ListPageLocations] (FACEBOOK_LIST_PAGE_LOCATIONS).
type ListPageLocationsParams struct {
	// After: Opaque paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Requested number of location Pages per result page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Page fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit ID of a managed parent Facebook Page.
	PageID string `json:"page_id"`
}

// ListPageLocations executes FACEBOOK_LIST_PAGE_LOCATIONS (List Page Locations).
func (c *Client) ListPageLocations(ctx context.Context, in ListPageLocationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageLocations, in)
}

// ListPageMediaFingerprintsParams holds input parameters for [Client.ListPageMediaFingerprints] (FACEBOOK_LIST_PAGE_MEDIA_FINGERPRINTS).
type ListPageMediaFingerprintsParams struct {
	// After: Opaque paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Requested number of fingerprints per page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated MediaFingerprint fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit ID of a managed Facebook Page.
	PageID string `json:"page_id"`
	// UniversalContentID: Filter by the custom ID set by the fingerprint owner.
	UniversalContentID string `json:"universal_content_id,omitzero"`
}

// ListPageMediaFingerprints executes FACEBOOK_LIST_PAGE_MEDIA_FINGERPRINTS (List Page Media Fingerprints).
func (c *Client) ListPageMediaFingerprints(ctx context.Context, in ListPageMediaFingerprintsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageMediaFingerprints, in)
}

// ListPageMessageTemplatesParams holds input parameters for [Client.ListPageMessageTemplates] (FACEBOOK_LIST_PAGE_MESSAGE_TEMPLATES).
type ListPageMessageTemplatesParams struct {
	// Name: Filter by template name.
	Name string `json:"name,omitzero"`
	// After: Next-page cursor from paging.cursors.after.
	After string `json:"after,omitzero"`
	// Limit: Maximum templates per response page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Previous-page cursor from paging.cursors.before.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated MessengerBusinessTemplate fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// Status: Filter by template review statuses.
	Status []string `json:"status,omitzero"`
	// Content: Filter by template content.
	Content string `json:"content,omitzero"`
	// PageID: Explicit managed Page ID, selected using FACEBOOK_LIST_MANAGED_PAGES.
	PageID string `json:"page_id"`
	// Category: Filter by template categories; only UTILITY is supported.
	Category []string `json:"category,omitzero"`
	// Language: Filter by template language codes, for example en_US.
	Language []string `json:"language,omitzero"`
	// NameOrContent: Match templates by name or content.
	NameOrContent string `json:"name_or_content,omitzero"`
}

// ListPageMessageTemplates executes FACEBOOK_LIST_PAGE_MESSAGE_TEMPLATES (List Page Message Templates).
func (c *Client) ListPageMessageTemplates(ctx context.Context, in ListPageMessageTemplatesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageMessageTemplates, in)
}

// ListPageProductCatalogsParams holds input parameters for [Client.ListPageProductCatalogs] (FACEBOOK_LIST_PAGE_PRODUCT_CATALOGS).
type ListPageProductCatalogsParams struct {
	// After: Opaque paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Requested page size; Meta may return fewer.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated ProductCatalog fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}

// ListPageProductCatalogs executes FACEBOOK_LIST_PAGE_PRODUCT_CATALOGS (List Page Product Catalogs).
func (c *Client) ListPageProductCatalogs(ctx context.Context, in ListPageProductCatalogsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageProductCatalogs, in)
}

// ListPageRecommendationsParams holds input parameters for [Client.ListPageRecommendations] (FACEBOOK_LIST_PAGE_RECOMMENDATIONS).
type ListPageRecommendationsParams struct {
	// After: Opaque paging.cursors.after value from a prior result.
	After string `json:"after,omitzero"`
	// Limit: Requested page size; Graph may return fewer items.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque paging.cursors.before value from a prior result.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Recommendation fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Page ID.
	PageID string `json:"page_id"`
}

// ListPageRecommendations executes FACEBOOK_LIST_PAGE_RECOMMENDATIONS (List Page Recommendations).
func (c *Client) ListPageRecommendations(ctx context.Context, in ListPageRecommendationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageRecommendations, in)
}

// ListPageReelsParams holds input parameters for [Client.ListPageReels] (FACEBOOK_LIST_PAGE_REELS).
type ListPageReelsParams struct {
	// After: Opaque continuation cursor returned by a previous call.
	After string `json:"after,omitzero"`
	// Limit: Optional maximum number of Reels to request in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Since: Optional lower time boundary accepted by Facebook, such as a Unix timestamp.
	Since string `json:"since,omitzero"`
	// Until: Optional upper time boundary accepted by Facebook, such as a Unix timestamp.
	Until string `json:"until,omitzero"`
	// Before: Provider cursor from paging.cursors.before for a previous page.
	Before string `json:"before,omitzero"`
	// Fields: Optional comma-separated AdVideo fields to return for each Reel.
	Fields string `json:"fields,omitzero"`
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
}

// ListPageReels executes FACEBOOK_LIST_PAGE_REELS (List Page Reels).
func (c *Client) ListPageReels(ctx context.Context, in ListPageReelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageReels, in)
}

// ListPageStoriesParams holds input parameters for [Client.ListPageStories] (FACEBOOK_LIST_PAGE_STORIES).
type ListPageStoriesParams struct {
	// After: Forward cursor from paging.cursors.after.
	After string `json:"after,omitzero"`
	// Limit: Number of stories to return.
	Limit *int64 `json:"limit,omitzero"`
	// Since: Start of the story creation range as an ISO 8601 datetime, Unix timestamp, or strtotime-compatible value.
	Since string `json:"since,omitzero"`
	// Until: End of the story creation range as an ISO 8601 datetime, Unix timestamp, or strtotime-compatible value.
	Until string `json:"until,omitzero"`
	// Before: Backward cursor from paging.cursors.before.
	Before string `json:"before,omitzero"`
	// Fields: Story fields to return.
	Fields []string `json:"fields,omitzero"`
	// Status: Story publication statuses to include.
	Status []string `json:"status,omitzero"`
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
}

// ListPageStories executes FACEBOOK_LIST_PAGE_STORIES (List Page Stories).
func (c *Client) ListPageStories(ctx context.Context, in ListPageStoriesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageStories, in)
}

// ListPageSubscribedAppsParams holds input parameters for [Client.ListPageSubscribedApps] (FACEBOOK_LIST_PAGE_SUBSCRIBED_APPS).
type ListPageSubscribedAppsParams struct {
	// After: Opaque continuation cursor returned by a previous call.
	After string `json:"after,omitzero"`
	// Fields: Comma-separated application fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
}

// ListPageSubscribedApps executes FACEBOOK_LIST_PAGE_SUBSCRIBED_APPS (List Page Subscribed Apps).
func (c *Client) ListPageSubscribedApps(ctx context.Context, in ListPageSubscribedAppsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageSubscribedApps, in)
}

// ListPageTabsParams holds input parameters for [Client.ListPageTabs] (FACEBOOK_LIST_PAGE_TABS).
type ListPageTabsParams struct {
	// Tab: Optional list of tab identifiers to filter by.
	Tab []string `json:"tab,omitzero"`
	// After: Opaque paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Requested page size; Meta may return fewer.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated Tab fields or Graph field expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}

// ListPageTabs executes FACEBOOK_LIST_PAGE_TABS (List Page Tabs).
func (c *Client) ListPageTabs(ctx context.Context, in ListPageTabsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageTabs, in)
}

// ListPageVideoPlaylistsParams holds input parameters for [Client.ListPageVideoPlaylists] (FACEBOOK_LIST_PAGE_VIDEO_PLAYLISTS).
type ListPageVideoPlaylistsParams struct {
	// After: Opaque paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum results per page; Meta may return fewer.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated VideoList fields or Graph expansions: id, title, description, creation_time, last_modified, owner, season_number,...
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}

// ListPageVideoPlaylists executes FACEBOOK_LIST_PAGE_VIDEO_PLAYLISTS (List Page Video Playlists).
func (c *Client) ListPageVideoPlaylists(ctx context.Context, in ListPageVideoPlaylistsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageVideoPlaylists, in)
}

// ListPageVisitorPostsParams holds input parameters for [Client.ListPageVisitorPosts] (FACEBOOK_LIST_PAGE_VISITOR_POSTS).
type ListPageVisitorPostsParams struct {
	// With: Filter posts to those associated with a location.
	With string `json:"with,omitzero"`
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of visitor posts to return (positive int64).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated fields to return for each visitor post.
	Fields string `json:"fields,omitzero"`
	// PageID: ASCII numeric ID of the managed Facebook Page to read.
	PageID string `json:"page_id"`
	// ShowExpired: Whether to include expired posts.
	ShowExpired *bool `json:"show_expired,omitzero"`
	// IncludeHidden: Whether to include hidden posts.
	IncludeHidden *bool `json:"include_hidden,omitzero"`
}

// ListPageVisitorPosts executes FACEBOOK_LIST_PAGE_VISITOR_POSTS (List Page Visitor Posts).
func (c *Client) ListPageVisitorPosts(ctx context.Context, in ListPageVisitorPostsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPageVisitorPosts, in)
}

// ListPermissionsParams holds input parameters for [Client.ListPermissions] (FACEBOOK_LIST_PERMISSIONS).
type ListPermissionsParams struct {
	// Status: Permission status to filter.
	Status string `json:"status,omitzero"`
	// Permission: Permission name to filter, such as email or business_management.
	Permission string `json:"permission,omitzero"`
}

// ListPermissions executes FACEBOOK_LIST_PERMISSIONS (List Permissions).
func (c *Client) ListPermissions(ctx context.Context, in ListPermissionsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListPermissions, in)
}

// ListPublishedPagePostsParams holds input parameters for [Client.ListPublishedPagePosts] (FACEBOOK_LIST_PUBLISHED_PAGE_POSTS).
type ListPublishedPagePostsParams struct {
	// With: Filter published posts to those associated with a location.
	With string `json:"with,omitzero"`
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of published posts to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated fields to return for each published Page post.
	Fields string `json:"fields,omitzero"`
	// PageID: ASCII numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
	// ShowExpired: Whether to include expired published Page posts.
	ShowExpired *bool `json:"show_expired,omitzero"`
	// IncludeHidden: Whether to include hidden published Page posts.
	IncludeHidden *bool `json:"include_hidden,omitzero"`
}

// ListPublishedPagePosts executes FACEBOOK_LIST_PUBLISHED_PAGE_POSTS (List Published Page Posts).
func (c *Client) ListPublishedPagePosts(ctx context.Context, in ListPublishedPagePostsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugListPublishedPagePosts, in)
}

// ListVideoCaptionsParams holds input parameters for [Client.ListVideoCaptions] (FACEBOOK_LIST_VIDEO_CAPTIONS).
type ListVideoCaptionsParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum caption tracks to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated VideoCaption fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: Numeric ID of the Facebook Page that owns the video.
	PageID string `json:"page_id"`
	// VideoID: Numeric ID of the Facebook Page video whose caption tracks to list.
	VideoID string `json:"video_id"`
}

// ListVideoCaptions executes FACEBOOK_LIST_VIDEO_CAPTIONS (List Video Captions).
func (c *Client) ListVideoCaptions(ctx context.Context, in ListVideoCaptionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("facebook: video_id is required")
	}
	return c.execute(ctx, SlugListVideoCaptions, in)
}

// ListVideoTagsParams holds input parameters for [Client.ListVideoTags] (FACEBOOK_LIST_VIDEO_TAGS).
type ListVideoTagsParams struct {
	// After: Opaque continuation cursor returned by a previous call.
	After string `json:"after,omitzero"`
	// Limit: Maximum tags to request in one page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated TaggableSubject fields to return: id and name.
	Fields string `json:"fields,omitzero"`
	// VideoID: Facebook video ID whose tags should be listed.
	VideoID string `json:"video_id"`
}

// ListVideoTags executes FACEBOOK_LIST_VIDEO_TAGS (List Video Tags).
func (c *Client) ListVideoTags(ctx context.Context, in ListVideoTagsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("facebook: video_id is required")
	}
	return c.execute(ctx, SlugListVideoTags, in)
}

// ListVideoThumbnailsParams holds input parameters for [Client.ListVideoThumbnails] (FACEBOOK_LIST_VIDEO_THUMBNAILS).
type ListVideoThumbnailsParams struct {
	// After: Opaque continuation cursor returned by a previous call.
	After string `json:"after,omitzero"`
	// Limit: Maximum thumbnails to request in one page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated thumbnail fields to return.
	Fields string `json:"fields,omitzero"`
	// VideoID: Facebook video ID.
	VideoID string `json:"video_id"`
}

// ListVideoThumbnails executes FACEBOOK_LIST_VIDEO_THUMBNAILS (List Video Thumbnails).
func (c *Client) ListVideoThumbnails(ctx context.Context, in ListVideoThumbnailsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("facebook: video_id is required")
	}
	return c.execute(ctx, SlugListVideoThumbnails, in)
}

// MarkMessageSeenParams holds input parameters for [Client.MarkMessageSeen] (FACEBOOK_MARK_MESSAGE_SEEN).
type MarkMessageSeenParams struct {
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
	// RecipientID: The ID of the user whose message to mark as seen.
	RecipientID string `json:"recipient_id"`
}

// MarkMessageSeen executes FACEBOOK_MARK_MESSAGE_SEEN (Mark Message Seen).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) MarkMessageSeen(ctx context.Context, in MarkMessageSeenParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("facebook: recipient_id is required")
	}
	return c.execute(ctx, SlugMarkMessageSeen, in)
}

// PassMessengerThreadControlParams holds input parameters for [Client.PassMessengerThreadControl] (FACEBOOK_PASS_MESSENGER_THREAD_CONTROL).
type PassMessengerThreadControlParams struct {
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// Metadata: Optional information about the conversation to pass to the next thread owner.
	Metadata string `json:"metadata,omitzero"`
	// Recipient: Recipient object containing the customer's PSID as id.
	Recipient json.RawMessage `json:"recipient"`
	// TargetAppID: Destination app ID.
	TargetAppID string `json:"target_app_id,omitzero"`
}

// PassMessengerThreadControl executes FACEBOOK_PASS_MESSENGER_THREAD_CONTROL (Pass Messenger Thread Control).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) PassMessengerThreadControl(ctx context.Context, in PassMessengerThreadControlParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if raw := bytes.TrimSpace(in.Recipient); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("facebook: recipient is required")
	}
	return c.execute(ctx, SlugPassMessengerThreadControl, in)
}

// PublishPagePhotoStoryParams holds input parameters for [Client.PublishPagePhotoStory] (FACEBOOK_PUBLISH_PAGE_PHOTO_STORY).
type PublishPagePhotoStoryParams struct {
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
	// PhotoID: ID of an existing unpublished photo owned by the Page.
	PhotoID string `json:"photo_id"`
}

// PublishPagePhotoStory executes FACEBOOK_PUBLISH_PAGE_PHOTO_STORY (Publish Page Photo Story).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) PublishPagePhotoStory(ctx context.Context, in PublishPagePhotoStoryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.PhotoID) == "" {
		return ToolResult{}, nil, errors.New("facebook: photo_id is required")
	}
	return c.execute(ctx, SlugPublishPagePhotoStory, in)
}

// PublishPageReelParams holds input parameters for [Client.PublishPageReel] (FACEBOOK_PUBLISH_PAGE_REEL).
type PublishPageReelParams struct {
	// Place: Facebook Page ID of the place associated with the Reel.
	Place string `json:"place,omitzero"`
	// Title: Optional title to apply when finishing the Reel in the state selected by video_state.
	Title string `json:"title,omitzero"`
	// Video: Local Reel video file to upload directly to Facebook.
	Video json.RawMessage `json:"video,omitzero"`
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
	// FileURL: Publicly accessible HTTP or HTTPS URL of the Reel video.
	FileURL string `json:"file_url,omitzero"`
	// Targeting: Audience restrictions that determine who can view the Reel, as a Meta targeting object.
	Targeting json.RawMessage `json:"targeting,omitzero"`
	// Description: Optional description to apply when finishing the Reel in the state selected by video_state.
	Description string `json:"description,omitzero"`
	// VideoState: Final state for the Reel: DRAFT saves it without publishing publicly, SCHEDULED schedules it, and PUBLISHED publishes it publicly.
	VideoState string `json:"video_state,omitzero"`
	// FeedTargeting: News Feed distribution preferences for the Reel, as a Meta feed_targeting object; people outside them may still view the Reel.
	FeedTargeting json.RawMessage `json:"feed_targeting,omitzero"`
	// IsAiGenerated: Whether the Reel video was generated by artificial intelligence.
	IsAiGenerated *bool `json:"is_ai_generated,omitzero"`
	// ScheduledPublishTime: Unix timestamp for scheduled publication.
	ScheduledPublishTime *int64 `json:"scheduled_publish_time,omitzero"`
}

// PublishPageReel executes FACEBOOK_PUBLISH_PAGE_REEL (Publish Page Reel).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) PublishPageReel(ctx context.Context, in PublishPageReelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugPublishPageReel, in)
}

// PublishScheduledPostParams holds input parameters for [Client.PublishScheduledPost] (FACEBOOK_PUBLISH_SCHEDULED_POST).
type PublishScheduledPostParams struct {
	// PageID: ID of the Facebook Page that owns the post.
	PageID string `json:"page_id,omitzero"`
	// PostID: The ID of the scheduled/unpublished post to publish.
	PostID string `json:"post_id"`
}

// PublishScheduledPost executes FACEBOOK_PUBLISH_SCHEDULED_POST (Publish Scheduled Post).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) PublishScheduledPost(ctx context.Context, in PublishScheduledPostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PostID) == "" {
		return ToolResult{}, nil, errors.New("facebook: post_id is required")
	}
	return c.execute(ctx, SlugPublishScheduledPost, in)
}

// RefreshURLScrapeParams holds input parameters for [Client.RefreshURLScrape] (FACEBOOK_REFRESH_URL_SCRAPE).
type RefreshURLScrapeParams struct {
	// URL: Public HTTP or HTTPS URL whose Facebook scrape metadata should be refreshed.
	URL string `json:"url"`
	// Fields: Optional comma-separated URL metadata fields to return after the refresh.
	Fields string `json:"fields,omitzero"`
}

// RefreshURLScrape executes FACEBOOK_REFRESH_URL_SCRAPE (Refresh URL Scrape).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RefreshURLScrape(ctx context.Context, in RefreshURLScrapeParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.URL) == "" {
		return ToolResult{}, nil, errors.New("facebook: url is required")
	}
	return c.execute(ctx, SlugRefreshURLScrape, in)
}

// ReleaseMessengerThreadControlParams holds input parameters for [Client.ReleaseMessengerThreadControl] (FACEBOOK_RELEASE_MESSENGER_THREAD_CONTROL).
type ReleaseMessengerThreadControlParams struct {
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// Recipient: Recipient object containing the customer's PSID as id.
	Recipient json.RawMessage `json:"recipient"`
}

// ReleaseMessengerThreadControl executes FACEBOOK_RELEASE_MESSENGER_THREAD_CONTROL (Release Messenger Thread Control).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ReleaseMessengerThreadControl(ctx context.Context, in ReleaseMessengerThreadControlParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if raw := bytes.TrimSpace(in.Recipient); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("facebook: recipient is required")
	}
	return c.execute(ctx, SlugReleaseMessengerThreadControl, in)
}

// RemovePageLocationParams holds input parameters for [Client.RemovePageLocation] (FACEBOOK_REMOVE_PAGE_LOCATION).
type RemovePageLocationParams struct {
	// PageID: Managed parent Page ID from FACEBOOK_LIST_MANAGED_PAGES.
	PageID string `json:"page_id"`
	// StoreNumbers: Developer-defined store numbers of the locations to detach.
	StoreNumbers []string `json:"store_numbers"`
	// LocationPageIDs: Facebook-defined IDs of the child location Pages to detach, from FACEBOOK_LIST_PAGE_LOCATIONS (request fields=id,store_number).
	LocationPageIDs []string `json:"location_page_ids"`
}

// RemovePageLocation executes FACEBOOK_REMOVE_PAGE_LOCATION (Remove Page Location).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemovePageLocation(ctx context.Context, in RemovePageLocationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if len(in.StoreNumbers) == 0 {
		return ToolResult{}, nil, errors.New("facebook: store_numbers is required")
	}
	if len(in.LocationPageIDs) == 0 {
		return ToolResult{}, nil, errors.New("facebook: location_page_ids is required")
	}
	return c.execute(ctx, SlugRemovePageLocation, in)
}

// RemovePageTaskParams holds input parameters for [Client.RemovePageTask] (FACEBOOK_REMOVE_PAGE_TASK).
type RemovePageTaskParams struct {
	// User: The ID or username of the user to remove Verify this matches the intended collaborator before calling; a mismatch revokes access for the...
	User string `json:"user"`
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
}

// RemovePageTask executes FACEBOOK_REMOVE_PAGE_TASK (Remove Page Task).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemovePageTask(ctx context.Context, in RemovePageTaskParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.User) == "" {
		return ToolResult{}, nil, errors.New("facebook: user is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugRemovePageTask, in)
}

// RequestMessengerThreadControlParams holds input parameters for [Client.RequestMessengerThreadControl] (FACEBOOK_REQUEST_MESSENGER_THREAD_CONTROL).
type RequestMessengerThreadControlParams struct {
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// Metadata: Optional metadata that can be passed to the next thread owner.
	Metadata string `json:"metadata,omitzero"`
	// Recipient: Recipient object containing the customer's PSID as id.
	Recipient json.RawMessage `json:"recipient"`
}

// RequestMessengerThreadControl executes FACEBOOK_REQUEST_MESSENGER_THREAD_CONTROL (Request Messenger Thread Control).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RequestMessengerThreadControl(ctx context.Context, in RequestMessengerThreadControlParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if raw := bytes.TrimSpace(in.Recipient); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("facebook: recipient is required")
	}
	return c.execute(ctx, SlugRequestMessengerThreadControl, in)
}

// ReschedulePostParams holds input parameters for [Client.ReschedulePost] (FACEBOOK_RESCHEDULE_POST).
type ReschedulePostParams struct {
	// PageID: ID of the Facebook Page that owns the post.
	PageID string `json:"page_id,omitzero"`
	// PostID: The ID of the scheduled post to reschedule.
	PostID string `json:"post_id"`
	// ScheduledPublishTime: New Unix timestamp for when to publish the post.
	ScheduledPublishTime int64 `json:"scheduled_publish_time"`
}

// ReschedulePost executes FACEBOOK_RESCHEDULE_POST (Reschedule Post).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ReschedulePost(ctx context.Context, in ReschedulePostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PostID) == "" {
		return ToolResult{}, nil, errors.New("facebook: post_id is required")
	}
	return c.execute(ctx, SlugReschedulePost, in)
}

// SearchAdTargetingOptionsParams holds input parameters for [Client.SearchAdTargetingOptions] (FACEBOOK_SEARCH_AD_TARGETING_OPTIONS).
type SearchAdTargetingOptionsParams struct {
	// Type: Meta targeting search type.
	Type string `json:"type"`
	// After: Cursor for forward pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of targeting options to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Query: UTF-8 search text sent as Meta's `q` parameter.
	Query string `json:"query"`
	// RegionID: Region ID to search within when type=adgeolocation.
	RegionID string `json:"region_id,omitzero"`
	// CountryCode: ISO country code to search within when type=adgeolocation.
	CountryCode string `json:"country_code,omitzero"`
	// LocationTypes: Geographic result kinds.
	LocationTypes []string `json:"location_types,omitzero"`
	// MatchCountryCode: Whether type=adgeolocation should match the query against country codes as well as names.
	MatchCountryCode *bool `json:"match_country_code,omitzero"`
}

// SearchAdTargetingOptions executes FACEBOOK_SEARCH_AD_TARGETING_OPTIONS (Search Ad Targeting Options).
func (c *Client) SearchAdTargetingOptions(ctx context.Context, in SearchAdTargetingOptionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Type) == "" {
		return ToolResult{}, nil, errors.New("facebook: type is required")
	}
	if strings.TrimSpace(in.Query) == "" {
		return ToolResult{}, nil, errors.New("facebook: query is required")
	}
	return c.execute(ctx, SlugSearchAdTargetingOptions, in)
}

// SearchGeographicTargetingLocationsParams holds input parameters for [Client.SearchGeographicTargetingLocations] (FACEBOOK_SEARCH_GEOGRAPHIC_TARGETING_LOCATIONS).
type SearchGeographicTargetingLocationsParams struct {
	// After: Cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of locations to return per request (1-1000).
	Limit *int64 `json:"limit,omitzero"`
	// Query: Text prefix used to autocomplete locations.
	Query string `json:"query"`
	// Before: Cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// RegionID: Meta region ID used to constrain results.
	RegionID string `json:"region_id,omitzero"`
	// CountryCode: ISO country code used to constrain results.
	CountryCode string `json:"country_code,omitzero"`
	// LocationTypes: Geographic location categories to include in the search.
	LocationTypes []string `json:"location_types,omitzero"`
	// MatchCountryCode: Match the query against country codes instead of country names.
	MatchCountryCode *bool `json:"match_country_code,omitzero"`
}

// SearchGeographicTargetingLocations executes FACEBOOK_SEARCH_GEOGRAPHIC_TARGETING_LOCATIONS (Search Geographic Targeting Locations).
func (c *Client) SearchGeographicTargetingLocations(ctx context.Context, in SearchGeographicTargetingLocationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Query) == "" {
		return ToolResult{}, nil, errors.New("facebook: query is required")
	}
	return c.execute(ctx, SlugSearchGeographicTargetingLocations, in)
}

// SearchPagesParams holds input parameters for [Client.SearchPages] (FACEBOOK_SEARCH_PAGES).
type SearchPagesParams struct {
	// Limit: Maximum number of results to return (max 100) A specific target page may not appear in a single response; refine the query string if the...
	Limit *int64 `json:"limit,omitzero"`
	// Query: Search query for finding pages (e.g., business name, topic, etc.).
	Query string `json:"query"`
	// Fields: Comma-separated list of fields to retrieve for each page Returned field data (e.g., fan_count, location) can be sparse or outdated;...
	Fields string `json:"fields,omitzero"`
}

// SearchPages executes FACEBOOK_SEARCH_PAGES (Search Pages).
func (c *Client) SearchPages(ctx context.Context, in SearchPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Query) == "" {
		return ToolResult{}, nil, errors.New("facebook: query is required")
	}
	return c.execute(ctx, SlugSearchPages, in)
}

// SendMediaMessageParams holds input parameters for [Client.SendMediaMessage] (FACEBOOK_SEND_MEDIA_MESSAGE).
type SendMediaMessageParams struct {
	// Tag: Message tag required when messaging_type is MESSAGE_TAG.
	Tag string `json:"tag,omitzero"`
	// PageID: The ID of the Facebook Page sending the message.
	PageID string `json:"page_id"`
	// MediaURL: URL of the media to send.
	MediaURL string `json:"media_url"`
	// MediaType: Type of media: image, video, audio, or file.
	MediaType string `json:"media_type"`
	// IsReusable: Whether the attachment is reusable.
	IsReusable *bool `json:"is_reusable,omitzero"`
	// RecipientID: The ID of the message recipient (user ID or PSID).
	RecipientID string `json:"recipient_id"`
	// MessagingType: The messaging type - RESPONSE, UPDATE, or MESSAGE_TAG.
	MessagingType string `json:"messaging_type,omitzero"`
}

// SendMediaMessage executes FACEBOOK_SEND_MEDIA_MESSAGE (Send Media Message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) SendMediaMessage(ctx context.Context, in SendMediaMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.MediaURL) == "" {
		return ToolResult{}, nil, errors.New("facebook: media_url is required")
	}
	if strings.TrimSpace(in.MediaType) == "" {
		return ToolResult{}, nil, errors.New("facebook: media_type is required")
	}
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("facebook: recipient_id is required")
	}
	return c.execute(ctx, SlugSendMediaMessage, in)
}

// SendMessageParams holds input parameters for [Client.SendMessage] (FACEBOOK_SEND_MESSAGE).
type SendMessageParams struct {
	// Tag: Required when messaging_type is MESSAGE_TAG.
	Tag string `json:"tag,omitzero"`
	// PageID: The ID of the Facebook Page sending the message Must be a numeric page ID, not a username or alias.
	PageID string `json:"page_id"`
	// MessageText: The text content of the message to send.
	MessageText string `json:"message_text"`
	// RecipientID: The ID of the message recipient (user ID or PSID) Must be a numeric PSID, not a username or display name.
	RecipientID string `json:"recipient_id"`
	// MessagingType: The messaging type - RESPONSE, UPDATE, or MESSAGE_TAG.
	MessagingType string `json:"messaging_type,omitzero"`
}

// SendMessage executes FACEBOOK_SEND_MESSAGE (Send Message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) SendMessage(ctx context.Context, in SendMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.MessageText) == "" {
		return ToolResult{}, nil, errors.New("facebook: message_text is required")
	}
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("facebook: recipient_id is required")
	}
	return c.execute(ctx, SlugSendMessage, in)
}

// SetPageProfilePictureParams holds input parameters for [Client.SetPageProfilePicture] (FACEBOOK_SET_PAGE_PROFILE_PICTURE).
type SetPageProfilePictureParams struct {
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
	// PictureURL: Publicly accessible HTTP or HTTPS URL of the new Page profile picture.
	PictureURL string `json:"picture_url"`
}

// SetPageProfilePicture executes FACEBOOK_SET_PAGE_PROFILE_PICTURE (Set Page Profile Picture).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetPageProfilePicture(ctx context.Context, in SetPageProfilePictureParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.PictureURL) == "" {
		return ToolResult{}, nil, errors.New("facebook: picture_url is required")
	}
	return c.execute(ctx, SlugSetPageProfilePicture, in)
}

// SetVideoThumbnailParams holds input parameters for [Client.SetVideoThumbnail] (FACEBOOK_SET_VIDEO_THUMBNAIL).
type SetVideoThumbnailParams struct {
	// Source: Image file to upload as the video thumbnail.
	Source json.RawMessage `json:"source"`
	// PageID: Numeric ID of the Facebook Page that owns the video.
	PageID string `json:"page_id"`
	// VideoID: Numeric ID of the existing Facebook Page video.
	VideoID string `json:"video_id"`
	// IsPreferred: Whether to make the uploaded image the video's preferred thumbnail.
	IsPreferred *bool `json:"is_preferred,omitzero"`
}

// SetVideoThumbnail executes FACEBOOK_SET_VIDEO_THUMBNAIL (Set Video Thumbnail).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetVideoThumbnail(ctx context.Context, in SetVideoThumbnailParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Source); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("facebook: source is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("facebook: video_id is required")
	}
	return c.execute(ctx, SlugSetVideoThumbnail, in)
}

// StartResumableUploadParams holds input parameters for [Client.StartResumableUpload] (FACEBOOK_START_RESUMABLE_UPLOAD).
type StartResumableUploadParams struct {
	// AppID: Numeric Meta app ID, not a Page or user ID.
	AppID string `json:"app_id"`
	// FileName: Name of the file to upload.
	FileName string `json:"file_name"`
	// FileType: MIME type of the file to upload.
	FileType string `json:"file_type"`
	// FileLength: Exact file size in bytes.
	FileLength int64 `json:"file_length"`
}

// StartResumableUpload executes FACEBOOK_START_RESUMABLE_UPLOAD (Start Resumable Upload).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) StartResumableUpload(ctx context.Context, in StartResumableUploadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AppID) == "" {
		return ToolResult{}, nil, errors.New("facebook: app_id is required")
	}
	if strings.TrimSpace(in.FileName) == "" {
		return ToolResult{}, nil, errors.New("facebook: file_name is required")
	}
	if strings.TrimSpace(in.FileType) == "" {
		return ToolResult{}, nil, errors.New("facebook: file_type is required")
	}
	return c.execute(ctx, SlugStartResumableUpload, in)
}

// SubscribePageAppParams holds input parameters for [Client.SubscribePageApp] (FACEBOOK_SUBSCRIBE_PAGE_APP).
type SubscribePageAppParams struct {
	// PageID: Explicit ID of the managed Facebook Page.
	PageID string `json:"page_id"`
	// SubscribedFields: Required Page webhook fields, such as feed, messages, messaging_postbacks, message_reads, leadgen, conversations, calls, or...
	SubscribedFields []string `json:"subscribed_fields"`
}

// SubscribePageApp executes FACEBOOK_SUBSCRIBE_PAGE_APP (Subscribe Page App).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SubscribePageApp(ctx context.Context, in SubscribePageAppParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if in.SubscribedFields == nil {
		return ToolResult{}, nil, errors.New("facebook: subscribed_fields is required")
	}
	return c.execute(ctx, SlugSubscribePageApp, in)
}

// TakeMessengerThreadControlParams holds input parameters for [Client.TakeMessengerThreadControl] (FACEBOOK_TAKE_MESSENGER_THREAD_CONTROL).
type TakeMessengerThreadControlParams struct {
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// Metadata: Optional additional information about the conversation.
	Metadata string `json:"metadata,omitzero"`
	// Recipient: Recipient object containing the customer's PSID as id.
	Recipient json.RawMessage `json:"recipient"`
}

// TakeMessengerThreadControl executes FACEBOOK_TAKE_MESSENGER_THREAD_CONTROL (Take Messenger Thread Control).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) TakeMessengerThreadControl(ctx context.Context, in TakeMessengerThreadControlParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if raw := bytes.TrimSpace(in.Recipient); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("facebook: recipient is required")
	}
	return c.execute(ctx, SlugTakeMessengerThreadControl, in)
}

// ToggleTypingIndicatorParams holds input parameters for [Client.ToggleTypingIndicator] (FACEBOOK_TOGGLE_TYPING_INDICATOR).
type ToggleTypingIndicatorParams struct {
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
	// TypingOn: True to show typing indicator, False to hide it.
	TypingOn bool `json:"typing_on"`
	// RecipientID: The Page-Scoped ID (PSID) of the user to show/hide typing indicator for.
	RecipientID string `json:"recipient_id"`
}

// ToggleTypingIndicator executes FACEBOOK_TOGGLE_TYPING_INDICATOR (Toggle Typing Indicator).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ToggleTypingIndicator(ctx context.Context, in ToggleTypingIndicatorParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.RecipientID) == "" {
		return ToolResult{}, nil, errors.New("facebook: recipient_id is required")
	}
	return c.execute(ctx, SlugToggleTypingIndicator, in)
}

// UnblockPageUserParams holds input parameters for [Client.UnblockPageUser] (FACEBOOK_UNBLOCK_PAGE_USER).
type UnblockPageUserParams struct {
	// Asid: Individual numeric app-scoped User ID to unblock, instead of user or psid.
	Asid string `json:"asid,omitzero"`
	// Psid: Individual numeric Page-scoped User ID to unblock, instead of user or asid.
	Psid string `json:"psid,omitzero"`
	// User: Individual numeric User or Page ID to unblock.
	User string `json:"user,omitzero"`
	// PageID: Numeric ID of the managed Facebook Page.
	PageID string `json:"page_id"`
}

// UnblockPageUser executes FACEBOOK_UNBLOCK_PAGE_USER (Unblock Page User).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UnblockPageUser(ctx context.Context, in UnblockPageUserParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugUnblockPageUser, in)
}

// UnlikePostOrCommentParams holds input parameters for [Client.UnlikePostOrComment] (FACEBOOK_UNLIKE_POST_OR_COMMENT).
type UnlikePostOrCommentParams struct {
	// PageID: ID of the Facebook Page that owns the post or comment.
	PageID string `json:"page_id,omitzero"`
	// ObjectID: The ID of the post or comment to unlike.
	ObjectID string `json:"object_id"`
}

// UnlikePostOrComment executes FACEBOOK_UNLIKE_POST_OR_COMMENT (Unlike Post or Comment).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UnlikePostOrComment(ctx context.Context, in UnlikePostOrCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("facebook: object_id is required")
	}
	return c.execute(ctx, SlugUnlikePostOrComment, in)
}

// UpdateCommentParams holds input parameters for [Client.UpdateComment] (FACEBOOK_UPDATE_COMMENT).
type UpdateCommentParams struct {
	// Message: The new text content of the comment.
	Message string `json:"message"`
	// PageID: ID of the Facebook Page that owns the comment.
	PageID string `json:"page_id,omitzero"`
	// IsHidden: Whether to hide or unhide the comment.
	IsHidden *bool `json:"is_hidden,omitzero"`
	// CommentID: The ID of the comment to update.
	CommentID string `json:"comment_id"`
}

// UpdateComment executes FACEBOOK_UPDATE_COMMENT (Update Comment).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateComment(ctx context.Context, in UpdateCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Message) == "" {
		return ToolResult{}, nil, errors.New("facebook: message is required")
	}
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("facebook: comment_id is required")
	}
	return c.execute(ctx, SlugUpdateComment, in)
}

// UpdateMessengerProfileParams holds input parameters for [Client.UpdateMessengerProfile] (FACEBOOK_UPDATE_MESSENGER_PROFILE).
type UpdateMessengerProfileParams struct {
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
	// Commands: Command objects for the bot's command menu.
	Commands []json.RawMessage `json:"commands,omitzero"`
	// Greeting: Locale-specific greeting objects for the welcome screen.
	Greeting []json.RawMessage `json:"greeting,omitzero"`
	// GetStarted: Get Started button object containing its postback payload.
	GetStarted json.RawMessage `json:"get_started,omitzero"`
	// IceBreakers: Ice breaker objects for the Page.
	IceBreakers []json.RawMessage `json:"ice_breakers,omitzero"`
	// PersistentMenu: Persistent menu objects with call-to-action buttons.
	PersistentMenu []json.RawMessage `json:"persistent_menu,omitzero"`
	// AccountLinkingURL: HTTPS authentication callback URL for account linking.
	AccountLinkingURL string `json:"account_linking_url,omitzero"`
	// WhitelistedDomains: Allowlisted domains for Messenger Extensions and checkbox plugin.
	WhitelistedDomains []string `json:"whitelisted_domains,omitzero"`
}

// UpdateMessengerProfile executes FACEBOOK_UPDATE_MESSENGER_PROFILE (Update Messenger Profile).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateMessengerProfile(ctx context.Context, in UpdateMessengerProfileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugUpdateMessengerProfile, in)
}

// UpdatePageConfigurationParams holds input parameters for [Client.UpdatePageConfiguration] (FACEBOOK_UPDATE_PAGE_CONFIGURATION).
type UpdatePageConfigurationParams struct {
	// Option: Dictionary containing exactly ONE documented setting and its value.
	Option json.RawMessage `json:"option"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}

// UpdatePageConfiguration executes FACEBOOK_UPDATE_PAGE_CONFIGURATION (Update Page Configuration).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Facebook toolkit documentation. Prefer [Client.UpdatePageSettings].
func (c *Client) UpdatePageConfiguration(ctx context.Context, in UpdatePageConfigurationParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Option); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("facebook: option is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugUpdatePageConfiguration, in)
}

// UpdatePageSettingsParams holds input parameters for [Client.UpdatePageSettings] (FACEBOOK_UPDATE_PAGE_SETTINGS).
type UpdatePageSettingsParams struct {
	// About: Updated about section for the page.
	About string `json:"about,omitzero"`
	// Phone: Updated phone number.
	Phone string `json:"phone,omitzero"`
	// Emails: Updated email addresses.
	Emails []string `json:"emails,omitzero"`
	// PageID: The ID of the Facebook Page to update.
	PageID string `json:"page_id"`
	// Website: Updated website URL.
	Website string `json:"website,omitzero"`
	// Description: Updated description for the page.
	Description string `json:"description,omitzero"`
	// GeneralInfo: Updated general information.
	GeneralInfo string `json:"general_info,omitzero"`
}

// UpdatePageSettings executes FACEBOOK_UPDATE_PAGE_SETTINGS (Update Page Settings).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdatePageSettings(ctx context.Context, in UpdatePageSettingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugUpdatePageSettings, in)
}

// UpdatePostParams holds input parameters for [Client.UpdatePost] (FACEBOOK_UPDATE_POST).
type UpdatePostParams struct {
	// Message: Updated text content of the post.
	Message string `json:"message,omitzero"`
	// PageID: ID of the Facebook Page that owns the post.
	PageID string `json:"page_id,omitzero"`
	// PostID: The ID of the post to update.
	PostID string `json:"post_id"`
	// OgPhrase: Open Graph phrase.
	OgPhrase string `json:"og_phrase,omitzero"`
	// OgIconID: Open Graph icon ID.
	OgIconID string `json:"og_icon_id,omitzero"`
	// OgObjectID: Open Graph object ID.
	OgObjectID string `json:"og_object_id,omitzero"`
	// OgActionTypeID: Open Graph action type ID.
	OgActionTypeID string `json:"og_action_type_id,omitzero"`
	// OgSuggestionMechanism: Open Graph suggestion mechanism.
	OgSuggestionMechanism string `json:"og_suggestion_mechanism,omitzero"`
}

// UpdatePost executes FACEBOOK_UPDATE_POST (Update Post).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdatePost(ctx context.Context, in UpdatePostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PostID) == "" {
		return ToolResult{}, nil, errors.New("facebook: post_id is required")
	}
	return c.execute(ctx, SlugUpdatePost, in)
}

// UploadAlbumPhotoParams holds input parameters for [Client.UploadAlbumPhoto] (FACEBOOK_UPLOAD_ALBUM_PHOTO).
type UploadAlbumPhotoParams struct {
	// Qn: Photos waterfall ID.
	Qn string `json:"qn,omitzero"`
	// URL: Public image URL Facebook can fetch; alternative to source.
	URL string `json:"url,omitzero"`
	// Tags: Tags on the photo.
	Tags []json.RawMessage `json:"tags,omitzero"`
	// Place: Page ID of an associated place.
	Place string `json:"place,omitzero"`
	// Source: Image file attachment.
	Source json.RawMessage `json:"source,omitzero"`
	// Attempt: Number of upload attempts.
	Attempt *int64 `json:"attempt,omitzero"`
	// Caption: Description of the photo.
	Caption string `json:"caption,omitzero"`
	// PageID: Numeric managed Page ID used to obtain the Page access token.
	PageID string `json:"page_id"`
	// Privacy: Graph API privacy parameter object; cannot broaden the app grant.
	Privacy json.RawMessage `json:"privacy,omitzero"`
	// AlbumID: Numeric ID of the destination album belonging to this Page.
	AlbumID string `json:"album_id"`
	// NoStory: Suppress the automatically generated News Feed story.
	NoStory *bool `json:"no_story,omitzero"`
	// OgPhrase: Open Graph phrase.
	OgPhrase string `json:"og_phrase,omitzero"`
	// Published: Publish immediately; provider default is true.
	Published *bool `json:"published,omitzero"`
	// Targeting: Page audience targeting object, including geo_locations and age_min.
	Targeting json.RawMessage `json:"targeting,omitzero"`
	// OfflineID: Offline ID.
	OfflineID string `json:"offline_id,omitzero"`
	// OgIconID: Open Graph icon ID.
	OgIconID string `json:"og_icon_id,omitzero"`
	// SponsorID: Page ID tagged as sponsor.
	SponsorID string `json:"sponsor_id,omitzero"`
	// FilterType: Provider filter type.
	FilterType *int64 `json:"filter_type,omitzero"`
	// AudienceExp: Audience exp flag.
	AudienceExp *bool `json:"audience_exp,omitzero"`
	// OgObjectID: Open Graph object ID or URL.
	OgObjectID string `json:"og_object_id,omitzero"`
	// IosBundleID: iOS bundle ID.
	IosBundleID string `json:"ios_bundle_id,omitzero"`
	// ApplicationID: iTunes app ID used by the iOS Share dialog.
	ApplicationID string `json:"application_id,omitzero"`
	// BackdatedTime: User-specified creation datetime or Unix timestamp.
	BackdatedTime string `json:"backdated_time,omitzero"`
	// FeedTargeting: Page News Feed targeting object, including geo_locations, locales, age_min/max and interests.
	FeedTargeting json.RawMessage `json:"feed_targeting,omitzero"`
	// ManualPrivacy: Manual privacy flag.
	ManualPrivacy *bool `json:"manual_privacy,omitzero"`
	// ProxiedAppID: Proxied app ID.
	ProxiedAppID string `json:"proxied_app_id,omitzero"`
	// AltTextCustom: Accessible alternative image description.
	AltTextCustom string `json:"alt_text_custom,omitzero"`
	// AndroidKeyHash: Android key hash.
	AndroidKeyHash string `json:"android_key_hash,omitzero"`
	// IsExplicitPlace: Whether the tag is a place rather than a person.
	IsExplicitPlace *bool `json:"is_explicit_place,omitzero"`
	// OgActionTypeID: Open Graph action type ID.
	OgActionTypeID string `json:"og_action_type_id,omitzero"`
	// SphericalMetadata: Photo Sphere metadata overriding embedded metadata.
	SphericalMetadata json.RawMessage `json:"spherical_metadata,omitzero"`
	// UserSelectedTags: Whether tags were user selected.
	UserSelectedTags *bool `json:"user_selected_tags,omitzero"`
	// ComposerSessionID: Composer session ID.
	ComposerSessionID string `json:"composer_session_id,omitzero"`
	// DirectShareStatus: Status allowing sponsor direct boosting.
	DirectShareStatus *int64 `json:"direct_share_status,omitzero"`
	// IsExplicitLocation: Whether the location is explicit.
	IsExplicitLocation *bool `json:"is_explicit_location,omitzero"`
	// OgSetProfileBadge: Whether to create a profile badge.
	OgSetProfileBadge *bool `json:"og_set_profile_badge,omitzero"`
	// SponsorRelationship: Sponsor relationship type.
	SponsorRelationship *int64 `json:"sponsor_relationship,omitzero"`
	// AllowSphericalPhoto: Allow interpretation as a spherical photo.
	AllowSphericalPhoto *bool `json:"allow_spherical_photo,omitzero"`
	// OgSuggestionMechanism: Open Graph suggestion mechanism.
	OgSuggestionMechanism string `json:"og_suggestion_mechanism,omitzero"`
	// FullResIsComingLater: Whether full resolution is coming later.
	FullResIsComingLater *bool `json:"full_res_is_coming_later,omitzero"`
	// TimeSinceOriginalPost: Creation time as a time delta.
	TimeSinceOriginalPost *int64 `json:"time_since_original_post,omitzero"`
	// UnpublishedContentType: Type of unpublished content.
	UnpublishedContentType string `json:"unpublished_content_type,omitzero"`
	// BackdatedTimeGranularity: Granularity of backdated_time.
	BackdatedTimeGranularity string `json:"backdated_time_granularity,omitzero"`
	// InitialViewPitchOverrideDegrees: Initial spherical pitch in degrees.
	InitialViewPitchOverrideDegrees *int64 `json:"initial_view_pitch_override_degrees,omitzero"`
	// InitialViewHeadingOverrideDegrees: Initial spherical heading in degrees.
	InitialViewHeadingOverrideDegrees *int64 `json:"initial_view_heading_override_degrees,omitzero"`
	// InitialViewVerticalFovOverrideDegrees: Initial spherical vertical field of view.
	InitialViewVerticalFovOverrideDegrees *int64 `json:"initial_view_vertical_fov_override_degrees,omitzero"`
}

// UploadAlbumPhoto executes FACEBOOK_UPLOAD_ALBUM_PHOTO (Upload Album Photo).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) UploadAlbumPhoto(ctx context.Context, in UploadAlbumPhotoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	if strings.TrimSpace(in.AlbumID) == "" {
		return ToolResult{}, nil, errors.New("facebook: album_id is required")
	}
	return c.execute(ctx, SlugUploadAlbumPhoto, in)
}

// UploadPhotoParams holds input parameters for [Client.UploadPhoto] (FACEBOOK_UPLOAD_PHOTO).
type UploadPhotoParams struct {
	// URL: Public URL of the photo (must be accessible by Facebook servers).
	URL string `json:"url,omitzero"`
	// Tags: List of user tags with format [{'tag_uid': 'USER_ID', 'x': 50, 'y': 50}].
	Tags []json.RawMessage `json:"tags,omitzero"`
	// Photo: Photo file to upload (max 10MB).
	Photo json.RawMessage `json:"photo,omitzero"`
	// Caption: Caption for the photo.
	Caption string `json:"caption,omitzero"`
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
	// Published: Whether to publish the photo immediately.
	Published *bool `json:"published,omitzero"`
	// Targeting: Audience targeting specifications.
	Targeting json.RawMessage `json:"targeting,omitzero"`
	// ScheduledPublishTime: Unix timestamp to schedule the post Requires `published=false`; value must be a future UTC epoch in seconds.
	ScheduledPublishTime *int64 `json:"scheduled_publish_time,omitzero"`
}

// UploadPhoto executes FACEBOOK_UPLOAD_PHOTO (Upload Photo).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio Facebook toolkit documentation. Prefer [Client.CreatePhotoPost].
func (c *Client) UploadPhoto(ctx context.Context, in UploadPhotoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugUploadPhoto, in)
}

// UploadPhotosBatchParams holds input parameters for [Client.UploadPhotosBatch] (FACEBOOK_UPLOAD_PHOTOS_BATCH).
type UploadPhotosBatchParams struct {
	// Photos: List of photo files to upload (max 50 photos).
	Photos []json.RawMessage `json:"photos,omitzero"`
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
	// AlbumID: ID of album to add photos to.
	AlbumID string `json:"album_id,omitzero"`
	// Published: Whether to publish the photos immediately To schedule, set to false and include `scheduled_publish_time` as a Unix UTC epoch timestamp;...
	Published *bool `json:"published,omitzero"`
	// PhotoURLs: List of photo URLs to upload (alternative to 'photos') Must be direct, publicly accessible HTTPS URLs — no redirects, private URLs, or HTTP.
	PhotoURLs []string `json:"photo_urls,omitzero"`
}

// UploadPhotosBatch executes FACEBOOK_UPLOAD_PHOTOS_BATCH (Upload Photos Batch).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) UploadPhotosBatch(ctx context.Context, in UploadPhotosBatchParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugUploadPhotosBatch, in)
}

// UploadResumableFileParams holds input parameters for [Client.UploadResumableFile] (FACEBOOK_UPLOAD_RESUMABLE_FILE).
type UploadResumableFileParams struct {
	// Source: Binary file or remaining chunk to send verbatim.
	Source json.RawMessage `json:"source"`
	// FileOffset: Starting byte offset in the upload session, sent as a header.
	FileOffset *int64 `json:"file_offset,omitzero"`
	// UploadSessionID: Entire opaque session ID returned by Start Resumable Upload, including upload: and any signature.
	UploadSessionID string `json:"upload_session_id"`
}

// UploadResumableFile executes FACEBOOK_UPLOAD_RESUMABLE_FILE (Upload Resumable File).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadResumableFile(ctx context.Context, in UploadResumableFileParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Source); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("facebook: source is required")
	}
	if strings.TrimSpace(in.UploadSessionID) == "" {
		return ToolResult{}, nil, errors.New("facebook: upload_session_id is required")
	}
	return c.execute(ctx, SlugUploadResumableFile, in)
}

// UploadVideoParams holds input parameters for [Client.UploadVideo] (FACEBOOK_UPLOAD_VIDEO).
type UploadVideoParams struct {
	// Title: Title of the video.
	Title string `json:"title,omitzero"`
	// Video: Video file to upload (max 10GB, recommended under 1GB).
	Video json.RawMessage `json:"video,omitzero"`
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
	// FileURL: URL of a publicly accessible video file to upload.
	FileURL string `json:"file_url,omitzero"`
	// Published: Whether to publish immediately.
	Published *bool `json:"published,omitzero"`
	// Targeting: Audience targeting specifications.
	Targeting json.RawMessage `json:"targeting,omitzero"`
	// Description: Description of the video.
	Description string `json:"description,omitzero"`
	// ContentTags: List of content tags.
	ContentTags []string `json:"content_tags,omitzero"`
	// CustomLabels: Custom labels for the video.
	CustomLabels []string `json:"custom_labels,omitzero"`
	// ScheduledPublishTime: Unix timestamp to schedule the video post Requires `published=false`; combining with `published=true` triggers a 400 validation error.
	ScheduledPublishTime *int64 `json:"scheduled_publish_time,omitzero"`
}

// UploadVideo executes FACEBOOK_UPLOAD_VIDEO (Upload Video (Deprecated)).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio Facebook toolkit documentation. Prefer [Client.CreateVideoPost].
func (c *Client) UploadVideo(ctx context.Context, in UploadVideoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("facebook: page_id is required")
	}
	return c.execute(ctx, SlugUploadVideo, in)
}
