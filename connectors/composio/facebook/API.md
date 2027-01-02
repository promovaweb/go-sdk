# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/facebook`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 165 tipo(s), 5 função(ões), 161 método(s), 148 constante(s), 7 variável(is)

## Pacote `facebook`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/facebook"
```

Package facebook provides a typed Go client for Composio Facebook
toolkit actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].

A Composio account, API key, and a connected Facebook account are required.

# Quick Start

Use [NewClientFromEnv] to create both the Composio base connection and the
Facebook client from environment variables, or pass an existing
[*composio.Client] to [NewClient] when sharing one Composio connection
across multiple toolkits.

# Pinned Toolkit Version

By default, every call pins [DefaultVersion] ("20261228_00"). Use
[WithVersion] or COMPOSIO_FACEBOOK_VERSION to override the toolkit version.

# Errors and Safety

Upstream Facebook API failures returned through Composio are wrapped in
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
while Composio platform failures remain [*composio.ToolExecutionError]
(matching [composio.ErrToolExecution]). Write and destructive actions are
never retried automatically.

### Constantes

- `DefaultVersion` = `"20261228_00"`: DefaultVersion is the pinned Composio Facebook toolkit version used by
- `SlugAddPageLocation` = `"FACEBOOK_ADD_PAGE_LOCATION"`: SlugAddPageLocation is the Composio tool slug for Add Page Location.
- `SlugAssignPageAgency` = `"FACEBOOK_ASSIGN_PAGE_AGENCY"`: SlugAssignPageAgency is the Composio tool slug for Assign Page Agency.
- `SlugAssignPageTask` = `"FACEBOOK_ASSIGN_PAGE_TASK"`: SlugAssignPageTask is the Composio tool slug for Assign Page Task.
- `SlugBlockPageUsers` = `"FACEBOOK_BLOCK_PAGE_USERS"`: SlugBlockPageUsers is the Composio tool slug for Block Page Users.
- `SlugConfigureMessengerNLP` = `"FACEBOOK_CONFIGURE_MESSENGER_NLP"`: SlugConfigureMessengerNLP is the Composio tool slug for Configure Messenger NLP.
- `SlugCreateAd` = `"FACEBOOK_CREATE_AD"`: SlugCreateAd is the Composio tool slug for Create Ad.
- `SlugCreateAdCreative` = `"FACEBOOK_CREATE_AD_CREATIVE"`: SlugCreateAdCreative is the Composio tool slug for Create Ad Creative.
- `SlugCreateAdSet` = `"FACEBOOK_CREATE_AD_SET"`: SlugCreateAdSet is the Composio tool slug for Create Ad Set.
- `SlugCreateBusiness` = `"FACEBOOK_CREATE_BUSINESS"`: SlugCreateBusiness is the Composio tool slug for Create Business.
- `SlugCreateComment` = `"FACEBOOK_CREATE_COMMENT"`: SlugCreateComment is the Composio tool slug for Create Comment.
- `SlugCreateMessengerPersona` = `"FACEBOOK_CREATE_MESSENGER_PERSONA"`: SlugCreateMessengerPersona is the Composio tool slug for Create Messenger Persona.
- `SlugCreateMultiPhotoPost` = `"FACEBOOK_CREATE_MULTI_PHOTO_POST"`: SlugCreateMultiPhotoPost is the Composio tool slug for Create Multi-Photo Post.
- `SlugCreatePageCanvas` = `"FACEBOOK_CREATE_PAGE_CANVAS"`: SlugCreatePageCanvas is the Composio tool slug for Create Page Canvas.
- `SlugCreatePageCanvasElement` = `"FACEBOOK_CREATE_PAGE_CANVAS_ELEMENT"`: SlugCreatePageCanvasElement is the Composio tool slug for Create Page Canvas Element.
- `SlugCreatePageImageCopyright` = `"FACEBOOK_CREATE_PAGE_IMAGE_COPYRIGHT"`: SlugCreatePageImageCopyright is the Composio tool slug for Create Page Image Copyright.
- `SlugCreatePageLeadForm` = `"FACEBOOK_CREATE_PAGE_LEAD_FORM"`: SlugCreatePageLeadForm is the Composio tool slug for Create Page Lead Form.
- `SlugCreatePageLiveVideo` = `"FACEBOOK_CREATE_PAGE_LIVE_VIDEO"`: SlugCreatePageLiveVideo is the Composio tool slug for Create Page Live Video.
- `SlugCreatePageMessageTemplate` = `"FACEBOOK_CREATE_PAGE_MESSAGE_TEMPLATE"`: SlugCreatePageMessageTemplate is the Composio tool slug for Create Page Message Template.
- `SlugCreatePhotoPost` = `"FACEBOOK_CREATE_PHOTO_POST"`: SlugCreatePhotoPost is the Composio tool slug for Create Photo Post.
- `SlugCreatePost` = `"FACEBOOK_CREATE_POST"`: SlugCreatePost is the Composio tool slug for Create Post.
- `SlugCreateVideoPost` = `"FACEBOOK_CREATE_VIDEO_POST"`: SlugCreateVideoPost is the Composio tool slug for Create Video Post.
- `SlugDeleteComment` = `"FACEBOOK_DELETE_COMMENT"`: SlugDeleteComment is the Composio tool slug for Delete Comment.
- `SlugDeleteMessengerPersona` = `"FACEBOOK_DELETE_MESSENGER_PERSONA"`: SlugDeleteMessengerPersona is the Composio tool slug for Delete Messenger Persona.
- `SlugDeleteMessengerProfileProperties` = `"FACEBOOK_DELETE_MESSENGER_PROFILE_PROPERTIES"`: SlugDeleteMessengerProfileProperties is the Composio tool slug for Delete Messenger Profile Properties.
- `SlugDeletePageMessageTemplate` = `"FACEBOOK_DELETE_PAGE_MESSAGE_TEMPLATE"`: SlugDeletePageMessageTemplate is the Composio tool slug for Delete Page Message Template.
- `SlugDeletePost` = `"FACEBOOK_DELETE_POST"`: SlugDeletePost is the Composio tool slug for Delete Post.
- `SlugExtendMessengerThreadControl` = `"FACEBOOK_EXTEND_MESSENGER_THREAD_CONTROL"`: SlugExtendMessengerThreadControl is the Composio tool slug for Extend Messenger Thread Control.
- `SlugGenerateAdPreview` = `"FACEBOOK_GENERATE_AD_PREVIEW"`: SlugGenerateAdPreview is the Composio tool slug for Generate Ad Preview.
- `SlugGetAdAccountDeliveryEstimate` = `"FACEBOOK_GET_AD_ACCOUNT_DELIVERY_ESTIMATE"`: SlugGetAdAccountDeliveryEstimate is the Composio tool slug for Get Ad Account Delivery Estimate.
- `SlugGetAdInsights` = `"FACEBOOK_GET_AD_INSIGHTS"`: SlugGetAdInsights is the Composio tool slug for Get Ad Insights.
- `SlugGetAdSetDeliveryEstimate` = `"FACEBOOK_GET_AD_SET_DELIVERY_ESTIMATE"`: SlugGetAdSetDeliveryEstimate is the Composio tool slug for Get Ad Set Delivery Estimate.
- `SlugGetComment` = `"FACEBOOK_GET_COMMENT"`: SlugGetComment is the Composio tool slug for Get Comment.
- `SlugGetComments` = `"FACEBOOK_GET_COMMENTS"`: SlugGetComments is the Composio tool slug for Get Comments.
- `SlugGetConversationMessages` = `"FACEBOOK_GET_CONVERSATION_MESSAGES"`: SlugGetConversationMessages is the Composio tool slug for Get Conversation Messages.
- `SlugGetCurrentUser` = `"FACEBOOK_GET_CURRENT_USER"`: SlugGetCurrentUser is the Composio tool slug for Get Current User.
- `SlugGetGraphObject` = `"FACEBOOK_GET_GRAPH_OBJECT"`: SlugGetGraphObject is the Composio tool slug for Get Graph Object.
- `SlugGetGraphObjects` = `"FACEBOOK_GET_GRAPH_OBJECTS"`: SlugGetGraphObjects is the Composio tool slug for Get Graph Objects.
- `SlugGetMessageDetails` = `"FACEBOOK_GET_MESSAGE_DETAILS"`: SlugGetMessageDetails is the Composio tool slug for Get Message Details.
- `SlugGetMessengerCallPermissions` = `"FACEBOOK_GET_MESSENGER_CALL_PERMISSIONS"`: SlugGetMessengerCallPermissions is the Composio tool slug for Get Messenger Call Permissions.
- `SlugGetMessengerCallSettings` = `"FACEBOOK_GET_MESSENGER_CALL_SETTINGS"`: SlugGetMessengerCallSettings is the Composio tool slug for Get Messenger Call Settings.
- `SlugGetMessengerPersona` = `"FACEBOOK_GET_MESSENGER_PERSONA"`: SlugGetMessengerPersona is the Composio tool slug for Get Messenger Persona.
- `SlugGetMessengerProfile` = `"FACEBOOK_GET_MESSENGER_PROFILE"`: SlugGetMessengerProfile is the Composio tool slug for Get Messenger Profile.
- `SlugGetMessengerThreadOwner` = `"FACEBOOK_GET_MESSENGER_THREAD_OWNER"`: SlugGetMessengerThreadOwner is the Composio tool slug for Get Messenger Thread Owner.
- `SlugGetPageChatPlugin` = `"FACEBOOK_GET_PAGE_CHAT_PLUGIN"`: SlugGetPageChatPlugin is the Composio tool slug for Get Page Chat Plugin.
- `SlugGetPageConfiguration` = `"FACEBOOK_GET_PAGE_CONFIGURATION"`: SlugGetPageConfiguration is the Composio tool slug for Get Page Configuration.
- `SlugGetPageConversations` = `"FACEBOOK_GET_PAGE_CONVERSATIONS"`: SlugGetPageConversations is the Composio tool slug for Get Page Conversations.
- `SlugGetPageCustomUserSettings` = `"FACEBOOK_GET_PAGE_CUSTOM_USER_SETTINGS"`: SlugGetPageCustomUserSettings is the Composio tool slug for Get Page Custom User Settings.
- `SlugGetPageDetails` = `"FACEBOOK_GET_PAGE_DETAILS"`: SlugGetPageDetails is the Composio tool slug for Get Page Details.
- `SlugGetPageInsights` = `"FACEBOOK_GET_PAGE_INSIGHTS"`: SlugGetPageInsights is the Composio tool slug for Get Page Insights.
- `SlugGetPageMessagingFeatureReview` = `"FACEBOOK_GET_PAGE_MESSAGING_FEATURE_REVIEW"`: SlugGetPageMessagingFeatureReview is the Composio tool slug for Get Page Messaging Feature Review.
- `SlugGetPageMessagingOptimizationEligibility` = `"FACEBOOK_GET_PAGE_MESSAGING_OPTIMIZATION_ELIGIBILITY"`: SlugGetPageMessagingOptimizationEligibility is the Composio tool slug for Get Page Messaging Optimization Eligibility.
- `SlugGetPagePhotos` = `"FACEBOOK_GET_PAGE_PHOTOS"`: SlugGetPagePhotos is the Composio tool slug for Get Page Photos.
- `SlugGetPagePosts` = `"FACEBOOK_GET_PAGE_POSTS"`: SlugGetPagePosts is the Composio tool slug for Get Page Posts.
- `SlugGetPageProfilePicture` = `"FACEBOOK_GET_PAGE_PROFILE_PICTURE"`: SlugGetPageProfilePicture is the Composio tool slug for Get Page Profile Picture.
- `SlugGetPageRoles` = `"FACEBOOK_GET_PAGE_ROLES"`: SlugGetPageRoles is the Composio tool slug for Get Page Roles.
- `SlugGetPageShopSetupStatus` = `"FACEBOOK_GET_PAGE_SHOP_SETUP_STATUS"`: SlugGetPageShopSetupStatus is the Composio tool slug for Get Page Shop Setup Status.
- `SlugGetPageTaggedPosts` = `"FACEBOOK_GET_PAGE_TAGGED_POSTS"`: SlugGetPageTaggedPosts is the Composio tool slug for Get Page Tagged Posts.
- `SlugGetPageVideos` = `"FACEBOOK_GET_PAGE_VIDEOS"`: SlugGetPageVideos is the Composio tool slug for Get Page Videos.
- `SlugGetPost` = `"FACEBOOK_GET_POST"`: SlugGetPost is the Composio tool slug for Get Post.
- `SlugGetPostInsights` = `"FACEBOOK_GET_POST_INSIGHTS"`: SlugGetPostInsights is the Composio tool slug for Get Post Insights.
- `SlugGetPostReactions` = `"FACEBOOK_GET_POST_REACTIONS"`: SlugGetPostReactions is the Composio tool slug for Get Post Reactions.
- `SlugGetResumableUploadOffset` = `"FACEBOOK_GET_RESUMABLE_UPLOAD_OFFSET"`: SlugGetResumableUploadOffset is the Composio tool slug for Get Resumable Upload Offset.
- `SlugGetScheduledPosts` = `"FACEBOOK_GET_SCHEDULED_POSTS"`: SlugGetScheduledPosts is the Composio tool slug for Get Scheduled Posts.
- `SlugGetUserPages` = `"FACEBOOK_GET_USER_PAGES"`: SlugGetUserPages is the Composio tool slug for Get User Pages (Deprecated).
- `SlugLikePostOrComment` = `"FACEBOOK_LIKE_POST_OR_COMMENT"`: SlugLikePostOrComment is the Composio tool slug for Add Reaction.
- `SlugListAdAccountCampaigns` = `"FACEBOOK_LIST_AD_ACCOUNT_CAMPAIGNS"`: SlugListAdAccountCampaigns is the Composio tool slug for List Ad Account Campaigns.
- `SlugListAdAccounts` = `"FACEBOOK_LIST_AD_ACCOUNTS"`: SlugListAdAccounts is the Composio tool slug for List Ad Accounts.
- `SlugListAds` = `"FACEBOOK_LIST_ADS"`: SlugListAds is the Composio tool slug for List Ads.
- `SlugListAlbumPhotos` = `"FACEBOOK_LIST_ALBUM_PHOTOS"`: SlugListAlbumPhotos is the Composio tool slug for List Album Photos.
- `SlugListAssignedAdAccounts` = `"FACEBOOK_LIST_ASSIGNED_AD_ACCOUNTS"`: SlugListAssignedAdAccounts is the Composio tool slug for List Assigned Ad Accounts.
- `SlugListBusinessAdAccounts` = `"FACEBOOK_LIST_BUSINESS_AD_ACCOUNTS"`: SlugListBusinessAdAccounts is the Composio tool slug for List Business Ad Accounts.
- `SlugListBusinesses` = `"FACEBOOK_LIST_BUSINESSES"`: SlugListBusinesses is the Composio tool slug for List Businesses.
- `SlugListClientPages` = `"FACEBOOK_LIST_CLIENT_PAGES"`: SlugListClientPages is the Composio tool slug for List Client Pages.
- `SlugListGlobalBrandChildPages` = `"FACEBOOK_LIST_GLOBAL_BRAND_CHILD_PAGES"`: SlugListGlobalBrandChildPages is the Composio tool slug for List Global Brand Child Pages.
- `SlugListManagedPages` = `"FACEBOOK_LIST_MANAGED_PAGES"`: SlugListManagedPages is the Composio tool slug for List Managed Pages.
- `SlugListMessengerLeadForms` = `"FACEBOOK_LIST_MESSENGER_LEAD_FORMS"`: SlugListMessengerLeadForms is the Composio tool slug for List Messenger Lead Forms.
- `SlugListMessengerPersonas` = `"FACEBOOK_LIST_MESSENGER_PERSONAS"`: SlugListMessengerPersonas is the Composio tool slug for List Messenger Personas.
- `SlugListObjectAttachments` = `"FACEBOOK_LIST_OBJECT_ATTACHMENTS"`: SlugListObjectAttachments is the Composio tool slug for List Object Attachments.
- `SlugListObjectLikes` = `"FACEBOOK_LIST_OBJECT_LIKES"`: SlugListObjectLikes is the Composio tool slug for List Object Likes.
- `SlugListOwnedAdAccounts` = `"FACEBOOK_LIST_OWNED_AD_ACCOUNTS"`: SlugListOwnedAdAccounts is the Composio tool slug for List Owned Ad Accounts.
- `SlugListOwnedPages` = `"FACEBOOK_LIST_OWNED_PAGES"`: SlugListOwnedPages is the Composio tool slug for List Owned Pages.
- `SlugListPageAdsPosts` = `"FACEBOOK_LIST_PAGE_ADS_POSTS"`: SlugListPageAdsPosts is the Composio tool slug for List Page Ads Posts.
- `SlugListPageAgencies` = `"FACEBOOK_LIST_PAGE_AGENCIES"`: SlugListPageAgencies is the Composio tool slug for List Page Agencies.
- `SlugListPageAlbums` = `"FACEBOOK_LIST_PAGE_ALBUMS"`: SlugListPageAlbums is the Composio tool slug for List Page Albums.
- `SlugListPageAssignedUsers` = `"FACEBOOK_LIST_PAGE_ASSIGNED_USERS"`: SlugListPageAssignedUsers is the Composio tool slug for List Page Assigned Users.
- `SlugListPageAuthoredPosts` = `"FACEBOOK_LIST_PAGE_AUTHORED_POSTS"`: SlugListPageAuthoredPosts is the Composio tool slug for List Page-Authored Posts.
- `SlugListPageBlockedUsers` = `"FACEBOOK_LIST_PAGE_BLOCKED_USERS"`: SlugListPageBlockedUsers is the Composio tool slug for List Page Blocked Users.
- `SlugListPageCallToActions` = `"FACEBOOK_LIST_PAGE_CALL_TO_ACTIONS"`: SlugListPageCallToActions is the Composio tool slug for List Page Call To Actions.
- `SlugListPageCanvasElements` = `"FACEBOOK_LIST_PAGE_CANVAS_ELEMENTS"`: SlugListPageCanvasElements is the Composio tool slug for List Page Canvas Elements.
- `SlugListPageCanvases` = `"FACEBOOK_LIST_PAGE_CANVASES"`: SlugListPageCanvases is the Composio tool slug for List Page Canvases.
- `SlugListPageCrosspostPages` = `"FACEBOOK_LIST_PAGE_CROSSPOST_PAGES"`: SlugListPageCrosspostPages is the Composio tool slug for List Page Crosspost Pages.
- `SlugListPageCustomLabels` = `"FACEBOOK_LIST_PAGE_CUSTOM_LABELS"`: SlugListPageCustomLabels is the Composio tool slug for List Page Custom Labels.
- `SlugListPageEvents` = `"FACEBOOK_LIST_PAGE_EVENTS"`: SlugListPageEvents is the Composio tool slug for List Page Events.
- `SlugListPageImageCopyrights` = `"FACEBOOK_LIST_PAGE_IMAGE_COPYRIGHTS"`: SlugListPageImageCopyrights is the Composio tool slug for List Page Image Copyrights.
- `SlugListPageLeadgenForms` = `"FACEBOOK_LIST_PAGE_LEADGEN_FORMS"`: SlugListPageLeadgenForms is the Composio tool slug for List Page Leadgen Forms.
- `SlugListPageLikedPages` = `"FACEBOOK_LIST_PAGE_LIKED_PAGES"`: SlugListPageLikedPages is the Composio tool slug for List Page Liked Pages.
- `SlugListPageLocations` = `"FACEBOOK_LIST_PAGE_LOCATIONS"`: SlugListPageLocations is the Composio tool slug for List Page Locations.
- `SlugListPageMediaFingerprints` = `"FACEBOOK_LIST_PAGE_MEDIA_FINGERPRINTS"`: SlugListPageMediaFingerprints is the Composio tool slug for List Page Media Fingerprints.
- `SlugListPageMessageTemplates` = `"FACEBOOK_LIST_PAGE_MESSAGE_TEMPLATES"`: SlugListPageMessageTemplates is the Composio tool slug for List Page Message Templates.
- `SlugListPageProductCatalogs` = `"FACEBOOK_LIST_PAGE_PRODUCT_CATALOGS"`: SlugListPageProductCatalogs is the Composio tool slug for List Page Product Catalogs.
- `SlugListPageRecommendations` = `"FACEBOOK_LIST_PAGE_RECOMMENDATIONS"`: SlugListPageRecommendations is the Composio tool slug for List Page Recommendations.
- `SlugListPageReels` = `"FACEBOOK_LIST_PAGE_REELS"`: SlugListPageReels is the Composio tool slug for List Page Reels.
- `SlugListPageStories` = `"FACEBOOK_LIST_PAGE_STORIES"`: SlugListPageStories is the Composio tool slug for List Page Stories.
- `SlugListPageSubscribedApps` = `"FACEBOOK_LIST_PAGE_SUBSCRIBED_APPS"`: SlugListPageSubscribedApps is the Composio tool slug for List Page Subscribed Apps.
- `SlugListPageTabs` = `"FACEBOOK_LIST_PAGE_TABS"`: SlugListPageTabs is the Composio tool slug for List Page Tabs.
- `SlugListPageVideoPlaylists` = `"FACEBOOK_LIST_PAGE_VIDEO_PLAYLISTS"`: SlugListPageVideoPlaylists is the Composio tool slug for List Page Video Playlists.
- `SlugListPageVisitorPosts` = `"FACEBOOK_LIST_PAGE_VISITOR_POSTS"`: SlugListPageVisitorPosts is the Composio tool slug for List Page Visitor Posts.
- `SlugListPermissions` = `"FACEBOOK_LIST_PERMISSIONS"`: SlugListPermissions is the Composio tool slug for List Permissions.
- `SlugListPublishedPagePosts` = `"FACEBOOK_LIST_PUBLISHED_PAGE_POSTS"`: SlugListPublishedPagePosts is the Composio tool slug for List Published Page Posts.
- `SlugListVideoCaptions` = `"FACEBOOK_LIST_VIDEO_CAPTIONS"`: SlugListVideoCaptions is the Composio tool slug for List Video Captions.
- `SlugListVideoTags` = `"FACEBOOK_LIST_VIDEO_TAGS"`: SlugListVideoTags is the Composio tool slug for List Video Tags.
- `SlugListVideoThumbnails` = `"FACEBOOK_LIST_VIDEO_THUMBNAILS"`: SlugListVideoThumbnails is the Composio tool slug for List Video Thumbnails.
- `SlugMarkMessageSeen` = `"FACEBOOK_MARK_MESSAGE_SEEN"`: SlugMarkMessageSeen is the Composio tool slug for Mark Message Seen.
- `SlugPassMessengerThreadControl` = `"FACEBOOK_PASS_MESSENGER_THREAD_CONTROL"`: SlugPassMessengerThreadControl is the Composio tool slug for Pass Messenger Thread Control.
- `SlugPublishPagePhotoStory` = `"FACEBOOK_PUBLISH_PAGE_PHOTO_STORY"`: SlugPublishPagePhotoStory is the Composio tool slug for Publish Page Photo Story.
- `SlugPublishPageReel` = `"FACEBOOK_PUBLISH_PAGE_REEL"`: SlugPublishPageReel is the Composio tool slug for Publish Page Reel.
- `SlugPublishScheduledPost` = `"FACEBOOK_PUBLISH_SCHEDULED_POST"`: SlugPublishScheduledPost is the Composio tool slug for Publish Scheduled Post.
- `SlugRefreshURLScrape` = `"FACEBOOK_REFRESH_URL_SCRAPE"`: SlugRefreshURLScrape is the Composio tool slug for Refresh URL Scrape.
- `SlugReleaseMessengerThreadControl` = `"FACEBOOK_RELEASE_MESSENGER_THREAD_CONTROL"`: SlugReleaseMessengerThreadControl is the Composio tool slug for Release Messenger Thread Control.
- `SlugRemovePageLocation` = `"FACEBOOK_REMOVE_PAGE_LOCATION"`: SlugRemovePageLocation is the Composio tool slug for Remove Page Location.
- `SlugRemovePageTask` = `"FACEBOOK_REMOVE_PAGE_TASK"`: SlugRemovePageTask is the Composio tool slug for Remove Page Task.
- `SlugRequestMessengerThreadControl` = `"FACEBOOK_REQUEST_MESSENGER_THREAD_CONTROL"`: SlugRequestMessengerThreadControl is the Composio tool slug for Request Messenger Thread Control.
- `SlugReschedulePost` = `"FACEBOOK_RESCHEDULE_POST"`: SlugReschedulePost is the Composio tool slug for Reschedule Post.
- `SlugSearchAdTargetingOptions` = `"FACEBOOK_SEARCH_AD_TARGETING_OPTIONS"`: SlugSearchAdTargetingOptions is the Composio tool slug for Search Ad Targeting Options.
- `SlugSearchGeographicTargetingLocations` = `"FACEBOOK_SEARCH_GEOGRAPHIC_TARGETING_LOCATIONS"`: SlugSearchGeographicTargetingLocations is the Composio tool slug for Search Geographic Targeting Locations.
- `SlugSearchPages` = `"FACEBOOK_SEARCH_PAGES"`: SlugSearchPages is the Composio tool slug for Search Pages.
- `SlugSendMediaMessage` = `"FACEBOOK_SEND_MEDIA_MESSAGE"`: SlugSendMediaMessage is the Composio tool slug for Send Media Message.
- `SlugSendMessage` = `"FACEBOOK_SEND_MESSAGE"`: SlugSendMessage is the Composio tool slug for Send Message.
- `SlugSetPageProfilePicture` = `"FACEBOOK_SET_PAGE_PROFILE_PICTURE"`: SlugSetPageProfilePicture is the Composio tool slug for Set Page Profile Picture.
- `SlugSetVideoThumbnail` = `"FACEBOOK_SET_VIDEO_THUMBNAIL"`: SlugSetVideoThumbnail is the Composio tool slug for Set Video Thumbnail.
- `SlugStartResumableUpload` = `"FACEBOOK_START_RESUMABLE_UPLOAD"`: SlugStartResumableUpload is the Composio tool slug for Start Resumable Upload.
- `SlugSubscribePageApp` = `"FACEBOOK_SUBSCRIBE_PAGE_APP"`: SlugSubscribePageApp is the Composio tool slug for Subscribe Page App.
- `SlugTakeMessengerThreadControl` = `"FACEBOOK_TAKE_MESSENGER_THREAD_CONTROL"`: SlugTakeMessengerThreadControl is the Composio tool slug for Take Messenger Thread Control.
- `SlugToggleTypingIndicator` = `"FACEBOOK_TOGGLE_TYPING_INDICATOR"`: SlugToggleTypingIndicator is the Composio tool slug for Toggle Typing Indicator.
- `SlugUnblockPageUser` = `"FACEBOOK_UNBLOCK_PAGE_USER"`: SlugUnblockPageUser is the Composio tool slug for Unblock Page User.
- `SlugUnlikePostOrComment` = `"FACEBOOK_UNLIKE_POST_OR_COMMENT"`: SlugUnlikePostOrComment is the Composio tool slug for Unlike Post or Comment.
- `SlugUpdateComment` = `"FACEBOOK_UPDATE_COMMENT"`: SlugUpdateComment is the Composio tool slug for Update Comment.
- `SlugUpdateMessengerProfile` = `"FACEBOOK_UPDATE_MESSENGER_PROFILE"`: SlugUpdateMessengerProfile is the Composio tool slug for Update Messenger Profile.
- `SlugUpdatePageConfiguration` = `"FACEBOOK_UPDATE_PAGE_CONFIGURATION"`: SlugUpdatePageConfiguration is the Composio tool slug for Update Page Configuration.
- `SlugUpdatePageSettings` = `"FACEBOOK_UPDATE_PAGE_SETTINGS"`: SlugUpdatePageSettings is the Composio tool slug for Update Page Settings.
- `SlugUpdatePost` = `"FACEBOOK_UPDATE_POST"`: SlugUpdatePost is the Composio tool slug for Update Post.
- `SlugUploadAlbumPhoto` = `"FACEBOOK_UPLOAD_ALBUM_PHOTO"`: SlugUploadAlbumPhoto is the Composio tool slug for Upload Album Photo.
- `SlugUploadPhoto` = `"FACEBOOK_UPLOAD_PHOTO"`: SlugUploadPhoto is the Composio tool slug for Upload Photo.
- `SlugUploadPhotosBatch` = `"FACEBOOK_UPLOAD_PHOTOS_BATCH"`: SlugUploadPhotosBatch is the Composio tool slug for Upload Photos Batch.
- `SlugUploadResumableFile` = `"FACEBOOK_UPLOAD_RESUMABLE_FILE"`: SlugUploadResumableFile is the Composio tool slug for Upload Resumable File.
- `SlugUploadVideo` = `"FACEBOOK_UPLOAD_VIDEO"`: SlugUploadVideo is the Composio tool slug for Upload Video (Deprecated).
- `Version` = `"0.2.1"`: Version is the semantic version of the facebook-composio-sdk-go module.

### Variáveis e Erros

- `ErrCommentResultUncertain`: ErrCommentResultUncertain is returned when a comment call succeeded without
- `ErrCursorLoop`: ErrCursorLoop is returned by paginated helpers when the upstream response
- `ErrMessageResultUncertain`: ErrMessageResultUncertain is returned when a Messenger send call succeeded
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a Facebook tool
- `ErrPublishResultUncertain`: ErrPublishResultUncertain is returned when a publish call succeeded without
- `ErrScheduleOutOfRange`: ErrScheduleOutOfRange is returned when a scheduled publish timestamp falls
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by high-level helpers when a tool

### Tipos

#### `type AddPageLocationParams` (struct)

```go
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
```

AddPageLocationParams holds input parameters for [Client.AddPageLocation] (FACEBOOK_ADD_PAGE_LOCATION).

**Campos:**

- `Hours` (`json.RawMessage`) — tag ``json:"hours,omitzero"``: Hours: Opening hours, for example mon_1_open: 17:00 and mon_1_close: 21:15; up to two ranges per day.
- `Phone` (`string`) — tag ``json:"phone,omitzero"``: Phone: Location phone number; required to create a new location Page.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Managed parent Page ID from FACEBOOK_LIST_MANAGED_PAGES.
- `Location` (`json.RawMessage`) — tag ``json:"location,omitzero"``: Location: Physical address; required when creating a new location Page.
- `IsFranchise` (`*bool`) — tag ``json:"is_franchise,omitzero"``: IsFranchise: Whether this is a franchise location.
- `MainPageID` (`string`) — tag ``json:"main_page_id"``: MainPageID: Parent Facebook Page ID (required body field).
- `PlaceTopics` (`[]int64`) — tag ``json:"place_topics,omitzero"``: PlaceTopics: Integer place topic IDs; required to create a new location Page.
- `StoreNumber` (`int64`) — tag ``json:"store_number"``: StoreNumber: Required developer-defined integer location ID.
- `PickupOptions` (`[]string`) — tag ``json:"pickup_options,omitzero"``: PickupOptions: Pickup options offered at this location.
- `IgnoreWarnings` (`*bool`) — tag ``json:"ignore_warnings,omitzero"``: IgnoreWarnings: Disable warnings, not errors (for example an address/coordinate mismatch).
- `LocationPageID` (`string`) — tag ``json:"location_page_id,omitzero"``: LocationPageID: Existing location Page to add or update.
- `TemporaryStatus` (`string`) — tag ``json:"temporary_status,omitzero"``: TemporaryStatus: Temporary operating status of the location.
- `PermanentlyClosed` (`*bool`) — tag ``json:"permanently_closed,omitzero"``: PermanentlyClosed: Whether this location is permanently closed.
- `DifferentlyOpenOfferings` (`json.RawMessage`) — tag ``json:"differently_open_offerings,omitzero"``: DifferentlyOpenOfferings: Offerings enabled or disabled when temporary_status is differently_open.

#### `type AssignPageAgencyParams` (struct)

```go
type AssignPageAgencyParams struct {
	// PageID: Numeric ID of the managed Facebook Page to grant agency access to.
	PageID string `json:"page_id"`
	// Business: Numeric string business ID of the agency to assign to this Page, not a user ID.
	Business string `json:"business"`
	// PermittedTasks: Assignable Page tasks to grant to the agency.
	PermittedTasks []string `json:"permitted_tasks,omitzero"`
}
```

AssignPageAgencyParams holds input parameters for [Client.AssignPageAgency] (FACEBOOK_ASSIGN_PAGE_AGENCY).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of the managed Facebook Page to grant agency access to.
- `Business` (`string`) — tag ``json:"business"``: Business: Numeric string business ID of the agency to assign to this Page, not a user ID.
- `PermittedTasks` (`[]string`) — tag ``json:"permitted_tasks,omitzero"``: PermittedTasks: Assignable Page tasks to grant to the agency.

#### `type AssignPageTaskParams` (struct)

```go
type AssignPageTaskParams struct {
	// User: The business-scoped user ID or system user ID to assign tasks to.
	User string `json:"user"`
	// Tasks: List of tasks to assign.
	Tasks []string `json:"tasks"`
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
}
```

AssignPageTaskParams holds input parameters for [Client.AssignPageTask] (FACEBOOK_ASSIGN_PAGE_TASK).

**Campos:**

- `User` (`string`) — tag ``json:"user"``: User: The business-scoped user ID or system user ID to assign tasks to.
- `Tasks` (`[]string`) — tag ``json:"tasks"``: Tasks: List of tasks to assign.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page.

#### `type BlockPageUsersParams` (struct)

```go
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
```

BlockPageUsersParams holds input parameters for [Client.BlockPageUsers] (FACEBOOK_BLOCK_PAGE_USERS).

**Campos:**

- `Asid` (`[]string`) — tag ``json:"asid,omitzero"``: Asid: App-scoped user IDs to block.
- `Psid` (`[]string`) — tag ``json:"psid,omitzero"``: Psid: Page-scoped user IDs to block.
- `User` (`[]string`) — tag ``json:"user"``: User: User or Page IDs to block (the preferred replacement for deprecated uid).
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit ID of the managed Facebook Page.

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Facebook toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
}
```

Client executes typed Facebook toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed Facebook [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured Facebook [Client].

It also reads optional Facebook defaults from
COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID, COMPOSIO_FACEBOOK_USER_ID, and
COMPOSIO_FACEBOOK_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) AddPageLocation(ctx context.Context, in AddPageLocationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddPageLocationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddPageLocation executes FACEBOOK_ADD_PAGE_LOCATION (Add Page Location).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AssignPageAgency(ctx context.Context, in AssignPageAgencyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AssignPageAgencyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AssignPageAgency executes FACEBOOK_ASSIGN_PAGE_AGENCY (Assign Page Agency).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AssignPageTask(ctx context.Context, in AssignPageTaskParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AssignPageTaskParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AssignPageTask executes FACEBOOK_ASSIGN_PAGE_TASK (Assign Page Task).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) BlockPageUsers(ctx context.Context, in BlockPageUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BlockPageUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BlockPageUsers executes FACEBOOK_BLOCK_PAGE_USERS (Block Page Users).

This write operation affects real users on the Page and is never retried
automatically. If it returns [composio.ErrWriteResponseUnreadable], check
whether the action succeeded before retrying.

```go
func (c *Client) ConfigureMessengerNLP(ctx context.Context, in ConfigureMessengerNLPParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ConfigureMessengerNLPParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ConfigureMessengerNLP executes FACEBOOK_CONFIGURE_MESSENGER_NLP (Configure Messenger NLP).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAd(ctx context.Context, in CreateAdParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAd executes FACEBOOK_CREATE_AD (Create Ad).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateAdCreative(ctx context.Context, in CreateAdCreativeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdCreativeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdCreative executes FACEBOOK_CREATE_AD_CREATIVE (Create Ad Creative).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateAdSet(ctx context.Context, in CreateAdSetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdSetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdSet executes FACEBOOK_CREATE_AD_SET (Create Ad Set).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateBusiness(ctx context.Context, in CreateBusinessParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusiness executes FACEBOOK_CREATE_BUSINESS (Create Business).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateComment executes FACEBOOK_CREATE_COMMENT (Create Comment).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateMessengerPersona(ctx context.Context, in CreateMessengerPersonaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateMessengerPersonaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateMessengerPersona executes FACEBOOK_CREATE_MESSENGER_PERSONA (Create Messenger Persona).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateMultiPhotoPost(ctx context.Context, in CreateMultiPhotoPostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateMultiPhotoPostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateMultiPhotoPost executes FACEBOOK_CREATE_MULTI_PHOTO_POST (Create Multi-Photo Post).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreatePageCanvas(ctx context.Context, in CreatePageCanvasParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePageCanvasParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePageCanvas executes FACEBOOK_CREATE_PAGE_CANVAS (Create Page Canvas).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreatePageCanvasElement(ctx context.Context, in CreatePageCanvasElementParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePageCanvasElementParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePageCanvasElement executes FACEBOOK_CREATE_PAGE_CANVAS_ELEMENT (Create Page Canvas Element).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreatePageImageCopyright(ctx context.Context, in CreatePageImageCopyrightParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePageImageCopyrightParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePageImageCopyright executes FACEBOOK_CREATE_PAGE_IMAGE_COPYRIGHT (Create Page Image Copyright).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreatePageLeadForm(ctx context.Context, in CreatePageLeadFormParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePageLeadFormParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePageLeadForm executes FACEBOOK_CREATE_PAGE_LEAD_FORM (Create Page Lead Form).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreatePageLiveVideo(ctx context.Context, in CreatePageLiveVideoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePageLiveVideoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePageLiveVideo executes FACEBOOK_CREATE_PAGE_LIVE_VIDEO (Create Page Live Video).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreatePageMessageTemplate(ctx context.Context, in CreatePageMessageTemplateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePageMessageTemplateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePageMessageTemplate executes FACEBOOK_CREATE_PAGE_MESSAGE_TEMPLATE (Create Page Message Template).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreatePhotoPost(ctx context.Context, in CreatePhotoPostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePhotoPostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePhotoPost executes FACEBOOK_CREATE_PHOTO_POST (Create Photo Post).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreatePost(ctx context.Context, in CreatePostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePost executes FACEBOOK_CREATE_POST (Create Post).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateVideoPost(ctx context.Context, in CreateVideoPostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateVideoPostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateVideoPost executes FACEBOOK_CREATE_VIDEO_POST (Create Video Post).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteComment executes FACEBOOK_DELETE_COMMENT (Delete Comment).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteMessengerPersona(ctx context.Context, in DeleteMessengerPersonaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteMessengerPersonaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteMessengerPersona executes FACEBOOK_DELETE_MESSENGER_PERSONA (Delete Messenger Persona).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteMessengerProfileProperties(ctx context.Context, in DeleteMessengerProfilePropertiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteMessengerProfilePropertiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteMessengerProfileProperties executes FACEBOOK_DELETE_MESSENGER_PROFILE_PROPERTIES (Delete Messenger Profile Properties).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeletePageMessageTemplate(ctx context.Context, in DeletePageMessageTemplateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeletePageMessageTemplateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeletePageMessageTemplate executes FACEBOOK_DELETE_PAGE_MESSAGE_TEMPLATE (Delete Page Message Template).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeletePost(ctx context.Context, in DeletePostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeletePostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeletePost executes FACEBOOK_DELETE_POST (Delete Post).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ExtendMessengerThreadControl(ctx context.Context, in ExtendMessengerThreadControlParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExtendMessengerThreadControlParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ExtendMessengerThreadControl executes FACEBOOK_EXTEND_MESSENGER_THREAD_CONTROL (Extend Messenger Thread Control).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) GenerateAdPreview(ctx context.Context, in GenerateAdPreviewParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GenerateAdPreviewParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GenerateAdPreview executes FACEBOOK_GENERATE_AD_PREVIEW (Generate Ad Preview).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) GetAdAccountDeliveryEstimate(ctx context.Context, in GetAdAccountDeliveryEstimateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountDeliveryEstimateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountDeliveryEstimate executes FACEBOOK_GET_AD_ACCOUNT_DELIVERY_ESTIMATE (Get Ad Account Delivery Estimate).

```go
func (c *Client) GetAdInsights(ctx context.Context, in GetAdInsightsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdInsightsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdInsights executes FACEBOOK_GET_AD_INSIGHTS (Get Ad Insights).

```go
func (c *Client) GetAdSetDeliveryEstimate(ctx context.Context, in GetAdSetDeliveryEstimateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdSetDeliveryEstimateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdSetDeliveryEstimate executes FACEBOOK_GET_AD_SET_DELIVERY_ESTIMATE (Get Ad Set Delivery Estimate).

```go
func (c *Client) GetComment(ctx context.Context, in GetCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetComment executes FACEBOOK_GET_COMMENT (Get Comment).

```go
func (c *Client) GetComments(ctx context.Context, in GetCommentsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCommentsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetComments executes FACEBOOK_GET_COMMENTS (Get Comments).

```go
func (c *Client) GetConversationMessages(ctx context.Context, in GetConversationMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetConversationMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetConversationMessages executes FACEBOOK_GET_CONVERSATION_MESSAGES (Get Conversation Messages).

```go
func (c *Client) GetCurrentUser(ctx context.Context, in GetCurrentUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCurrentUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCurrentUser executes FACEBOOK_GET_CURRENT_USER (Get Current User).

```go
func (c *Client) GetGraphObject(ctx context.Context, in GetGraphObjectParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGraphObjectParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGraphObject executes FACEBOOK_GET_GRAPH_OBJECT (Get Graph Object).

```go
func (c *Client) GetGraphObjects(ctx context.Context, in GetGraphObjectsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGraphObjectsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGraphObjects executes FACEBOOK_GET_GRAPH_OBJECTS (Get Graph Objects).

```go
func (c *Client) GetMessageDetails(ctx context.Context, in GetMessageDetailsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMessageDetailsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMessageDetails executes FACEBOOK_GET_MESSAGE_DETAILS (Get Message Details).

```go
func (c *Client) GetMessengerCallPermissions(ctx context.Context, in GetMessengerCallPermissionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMessengerCallPermissionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMessengerCallPermissions executes FACEBOOK_GET_MESSENGER_CALL_PERMISSIONS (Get Messenger Call Permissions).

```go
func (c *Client) GetMessengerCallSettings(ctx context.Context, in GetMessengerCallSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMessengerCallSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMessengerCallSettings executes FACEBOOK_GET_MESSENGER_CALL_SETTINGS (Get Messenger Call Settings).

```go
func (c *Client) GetMessengerPersona(ctx context.Context, in GetMessengerPersonaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMessengerPersonaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMessengerPersona executes FACEBOOK_GET_MESSENGER_PERSONA (Get Messenger Persona).

```go
func (c *Client) GetMessengerProfile(ctx context.Context, in GetMessengerProfileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMessengerProfileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMessengerProfile executes FACEBOOK_GET_MESSENGER_PROFILE (Get Messenger Profile).

```go
func (c *Client) GetMessengerThreadOwner(ctx context.Context, in GetMessengerThreadOwnerParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMessengerThreadOwnerParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMessengerThreadOwner executes FACEBOOK_GET_MESSENGER_THREAD_OWNER (Get Messenger Thread Owner).

```go
func (c *Client) GetPageChatPlugin(ctx context.Context, in GetPageChatPluginParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageChatPluginParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageChatPlugin executes FACEBOOK_GET_PAGE_CHAT_PLUGIN (Get Page Chat Plugin).

```go
func (c *Client) GetPageConfiguration(ctx context.Context, in GetPageConfigurationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageConfigurationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageConfiguration executes FACEBOOK_GET_PAGE_CONFIGURATION (Get Page Configuration).

```go
func (c *Client) GetPageConversations(ctx context.Context, in GetPageConversationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageConversationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageConversations executes FACEBOOK_GET_PAGE_CONVERSATIONS (Get Page Conversations).

```go
func (c *Client) GetPageCustomUserSettings(ctx context.Context, in GetPageCustomUserSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageCustomUserSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageCustomUserSettings executes FACEBOOK_GET_PAGE_CUSTOM_USER_SETTINGS (Get Page Custom User Settings).

```go
func (c *Client) GetPageDetails(ctx context.Context, in GetPageDetailsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageDetailsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageDetails executes FACEBOOK_GET_PAGE_DETAILS (Get Page Details).

Security: The upstream response may include a Page access_token field when
requested or returned by Meta. Treat ToolResult.Data as sensitive and never
log it verbatim.

```go
func (c *Client) GetPageInsights(ctx context.Context, in GetPageInsightsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageInsightsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageInsights executes FACEBOOK_GET_PAGE_INSIGHTS (Get Page Insights).

```go
func (c *Client) GetPageMessagingFeatureReview(ctx context.Context, in GetPageMessagingFeatureReviewParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageMessagingFeatureReviewParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageMessagingFeatureReview executes FACEBOOK_GET_PAGE_MESSAGING_FEATURE_REVIEW (Get Page Messaging Feature Review).

```go
func (c *Client) GetPageMessagingOptimizationEligibility(ctx context.Context, in GetPageMessagingOptimizationEligibilityParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageMessagingOptimizationEligibilityParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageMessagingOptimizationEligibility executes FACEBOOK_GET_PAGE_MESSAGING_OPTIMIZATION_ELIGIBILITY (Get Page Messaging Optimization Eligibility).

```go
func (c *Client) GetPagePhotos(ctx context.Context, in GetPagePhotosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPagePhotosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPagePhotos executes FACEBOOK_GET_PAGE_PHOTOS (Get Page Photos).

```go
func (c *Client) GetPagePosts(ctx context.Context, in GetPagePostsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPagePostsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPagePosts executes FACEBOOK_GET_PAGE_POSTS (Get Page Posts).

```go
func (c *Client) GetPageProfilePicture(ctx context.Context, in GetPageProfilePictureParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageProfilePictureParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageProfilePicture executes FACEBOOK_GET_PAGE_PROFILE_PICTURE (Get Page Profile Picture).

```go
func (c *Client) GetPageRoles(ctx context.Context, in GetPageRolesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageRolesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageRoles executes FACEBOOK_GET_PAGE_ROLES (Get Page Roles).

```go
func (c *Client) GetPageShopSetupStatus(ctx context.Context, in GetPageShopSetupStatusParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageShopSetupStatusParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageShopSetupStatus executes FACEBOOK_GET_PAGE_SHOP_SETUP_STATUS (Get Page Shop Setup Status).

```go
func (c *Client) GetPageTaggedPosts(ctx context.Context, in GetPageTaggedPostsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageTaggedPostsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageTaggedPosts executes FACEBOOK_GET_PAGE_TAGGED_POSTS (Get Page Tagged Posts).

```go
func (c *Client) GetPageVideos(ctx context.Context, in GetPageVideosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageVideosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageVideos executes FACEBOOK_GET_PAGE_VIDEOS (Get Page Videos).

```go
func (c *Client) GetPost(ctx context.Context, in GetPostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPost executes FACEBOOK_GET_POST (Get Post).

```go
func (c *Client) GetPostInsights(ctx context.Context, in GetPostInsightsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPostInsightsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPostInsights executes FACEBOOK_GET_POST_INSIGHTS (Get Post Insights).

```go
func (c *Client) GetPostReactions(ctx context.Context, in GetPostReactionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPostReactionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPostReactions executes FACEBOOK_GET_POST_REACTIONS (Get Post Reactions).

```go
func (c *Client) GetResumableUploadOffset(ctx context.Context, in GetResumableUploadOffsetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetResumableUploadOffsetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetResumableUploadOffset executes FACEBOOK_GET_RESUMABLE_UPLOAD_OFFSET (Get Resumable Upload Offset).

```go
func (c *Client) GetScheduledPosts(ctx context.Context, in GetScheduledPostsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetScheduledPostsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetScheduledPosts executes FACEBOOK_GET_SCHEDULED_POSTS (Get Scheduled Posts).

```go
func (c *Client) GetUserPages(ctx context.Context, in GetUserPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUserPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUserPages executes FACEBOOK_GET_USER_PAGES (Get User Pages (Deprecated)).

Security: The upstream response may include Page access_token values
returned by Meta. Treat ToolResult.Data as sensitive and never log it
verbatim.

Deprecated: Marked deprecated in the Composio Facebook toolkit documentation. Prefer [Client.ListManagedPages].

```go
func (c *Client) LikePostOrComment(ctx context.Context, in LikePostOrCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in LikePostOrCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

LikePostOrComment executes FACEBOOK_LIKE_POST_OR_COMMENT (Add Reaction).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ListAdAccountCampaigns(ctx context.Context, in ListAdAccountCampaignsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountCampaignsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountCampaigns executes FACEBOOK_LIST_AD_ACCOUNT_CAMPAIGNS (List Ad Account Campaigns).

```go
func (c *Client) ListAdAccounts(ctx context.Context, in ListAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccounts executes FACEBOOK_LIST_AD_ACCOUNTS (List Ad Accounts).

```go
func (c *Client) ListAds(ctx context.Context, in ListAdsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAds executes FACEBOOK_LIST_ADS (List Ads).

```go
func (c *Client) ListAlbumPhotos(ctx context.Context, in ListAlbumPhotosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAlbumPhotosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAlbumPhotos executes FACEBOOK_LIST_ALBUM_PHOTOS (List Album Photos).

```go
func (c *Client) ListAssignedAdAccounts(ctx context.Context, in ListAssignedAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAssignedAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAssignedAdAccounts executes FACEBOOK_LIST_ASSIGNED_AD_ACCOUNTS (List Assigned Ad Accounts).

```go
func (c *Client) ListBusinessAdAccounts(ctx context.Context, in ListBusinessAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessAdAccounts executes FACEBOOK_LIST_BUSINESS_AD_ACCOUNTS (List Business Ad Accounts).

```go
func (c *Client) ListBusinesses(ctx context.Context, in ListBusinessesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinesses executes FACEBOOK_LIST_BUSINESSES (List Businesses).

```go
func (c *Client) ListClientPages(ctx context.Context, in ListClientPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListClientPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListClientPages executes FACEBOOK_LIST_CLIENT_PAGES (List Client Pages).

```go
func (c *Client) ListGlobalBrandChildPages(ctx context.Context, in ListGlobalBrandChildPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGlobalBrandChildPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGlobalBrandChildPages executes FACEBOOK_LIST_GLOBAL_BRAND_CHILD_PAGES (List Global Brand Child Pages).

```go
func (c *Client) ListManagedPages(ctx context.Context, in ListManagedPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListManagedPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListManagedPages executes FACEBOOK_LIST_MANAGED_PAGES (List Managed Pages).

Security: The upstream response may include Page access_token values
returned by Meta. Prefer [Client.ListPages] to omit tokens from structured
fields and formatted output, and never log ToolResult.Data verbatim.

```go
func (c *Client) ListMessengerLeadForms(ctx context.Context, in ListMessengerLeadFormsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMessengerLeadFormsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMessengerLeadForms executes FACEBOOK_LIST_MESSENGER_LEAD_FORMS (List Messenger Lead Forms).

```go
func (c *Client) ListMessengerPersonas(ctx context.Context, in ListMessengerPersonasParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMessengerPersonasParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMessengerPersonas executes FACEBOOK_LIST_MESSENGER_PERSONAS (List Messenger Personas).

```go
func (c *Client) ListObjectAttachments(ctx context.Context, in ListObjectAttachmentsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListObjectAttachmentsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListObjectAttachments executes FACEBOOK_LIST_OBJECT_ATTACHMENTS (List Object Attachments).

```go
func (c *Client) ListObjectLikes(ctx context.Context, in ListObjectLikesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListObjectLikesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListObjectLikes executes FACEBOOK_LIST_OBJECT_LIKES (List Object Likes).

```go
func (c *Client) ListOwnedAdAccounts(ctx context.Context, in ListOwnedAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListOwnedAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListOwnedAdAccounts executes FACEBOOK_LIST_OWNED_AD_ACCOUNTS (List Owned Ad Accounts).

```go
func (c *Client) ListOwnedPages(ctx context.Context, in ListOwnedPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListOwnedPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListOwnedPages executes FACEBOOK_LIST_OWNED_PAGES (List Owned Pages).

```go
func (c *Client) ListPageAdsPosts(ctx context.Context, in ListPageAdsPostsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageAdsPostsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageAdsPosts executes FACEBOOK_LIST_PAGE_ADS_POSTS (List Page Ads Posts).

```go
func (c *Client) ListPageAgencies(ctx context.Context, in ListPageAgenciesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageAgenciesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageAgencies executes FACEBOOK_LIST_PAGE_AGENCIES (List Page Agencies).

```go
func (c *Client) ListPageAlbums(ctx context.Context, in ListPageAlbumsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageAlbumsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageAlbums executes FACEBOOK_LIST_PAGE_ALBUMS (List Page Albums).

```go
func (c *Client) ListPageAssignedUsers(ctx context.Context, in ListPageAssignedUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageAssignedUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageAssignedUsers executes FACEBOOK_LIST_PAGE_ASSIGNED_USERS (List Page Assigned Users).

```go
func (c *Client) ListPageAuthoredPosts(ctx context.Context, in ListPageAuthoredPostsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageAuthoredPostsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageAuthoredPosts executes FACEBOOK_LIST_PAGE_AUTHORED_POSTS (List Page-Authored Posts).

```go
func (c *Client) ListPageBlockedUsers(ctx context.Context, in ListPageBlockedUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageBlockedUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageBlockedUsers executes FACEBOOK_LIST_PAGE_BLOCKED_USERS (List Page Blocked Users).

```go
func (c *Client) ListPageCallToActions(ctx context.Context, in ListPageCallToActionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageCallToActionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageCallToActions executes FACEBOOK_LIST_PAGE_CALL_TO_ACTIONS (List Page Call To Actions).

```go
func (c *Client) ListPageCanvasElements(ctx context.Context, in ListPageCanvasElementsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageCanvasElementsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageCanvasElements executes FACEBOOK_LIST_PAGE_CANVAS_ELEMENTS (List Page Canvas Elements).

```go
func (c *Client) ListPageCanvases(ctx context.Context, in ListPageCanvasesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageCanvasesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageCanvases executes FACEBOOK_LIST_PAGE_CANVASES (List Page Canvases).

```go
func (c *Client) ListPageCrosspostPages(ctx context.Context, in ListPageCrosspostPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageCrosspostPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageCrosspostPages executes FACEBOOK_LIST_PAGE_CROSSPOST_PAGES (List Page Crosspost Pages).

```go
func (c *Client) ListPageCustomLabels(ctx context.Context, in ListPageCustomLabelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageCustomLabelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageCustomLabels executes FACEBOOK_LIST_PAGE_CUSTOM_LABELS (List Page Custom Labels).

```go
func (c *Client) ListPageEvents(ctx context.Context, in ListPageEventsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageEventsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageEvents executes FACEBOOK_LIST_PAGE_EVENTS (List Page Events).

```go
func (c *Client) ListPageImageCopyrights(ctx context.Context, in ListPageImageCopyrightsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageImageCopyrightsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageImageCopyrights executes FACEBOOK_LIST_PAGE_IMAGE_COPYRIGHTS (List Page Image Copyrights).

```go
func (c *Client) ListPageLeadgenForms(ctx context.Context, in ListPageLeadgenFormsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageLeadgenFormsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageLeadgenForms executes FACEBOOK_LIST_PAGE_LEADGEN_FORMS (List Page Leadgen Forms).

```go
func (c *Client) ListPageLikedPages(ctx context.Context, in ListPageLikedPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageLikedPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageLikedPages executes FACEBOOK_LIST_PAGE_LIKED_PAGES (List Page Liked Pages).

```go
func (c *Client) ListPageLocations(ctx context.Context, in ListPageLocationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageLocationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageLocations executes FACEBOOK_LIST_PAGE_LOCATIONS (List Page Locations).

```go
func (c *Client) ListPageMediaFingerprints(ctx context.Context, in ListPageMediaFingerprintsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageMediaFingerprintsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageMediaFingerprints executes FACEBOOK_LIST_PAGE_MEDIA_FINGERPRINTS (List Page Media Fingerprints).

```go
func (c *Client) ListPageMessageTemplates(ctx context.Context, in ListPageMessageTemplatesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageMessageTemplatesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageMessageTemplates executes FACEBOOK_LIST_PAGE_MESSAGE_TEMPLATES (List Page Message Templates).

```go
func (c *Client) ListPageProductCatalogs(ctx context.Context, in ListPageProductCatalogsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageProductCatalogsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageProductCatalogs executes FACEBOOK_LIST_PAGE_PRODUCT_CATALOGS (List Page Product Catalogs).

```go
func (c *Client) ListPageRecommendations(ctx context.Context, in ListPageRecommendationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageRecommendationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageRecommendations executes FACEBOOK_LIST_PAGE_RECOMMENDATIONS (List Page Recommendations).

```go
func (c *Client) ListPageReels(ctx context.Context, in ListPageReelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageReelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageReels executes FACEBOOK_LIST_PAGE_REELS (List Page Reels).

```go
func (c *Client) ListPageStories(ctx context.Context, in ListPageStoriesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageStoriesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageStories executes FACEBOOK_LIST_PAGE_STORIES (List Page Stories).

```go
func (c *Client) ListPageSubscribedApps(ctx context.Context, in ListPageSubscribedAppsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageSubscribedAppsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageSubscribedApps executes FACEBOOK_LIST_PAGE_SUBSCRIBED_APPS (List Page Subscribed Apps).

```go
func (c *Client) ListPageTabs(ctx context.Context, in ListPageTabsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageTabsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageTabs executes FACEBOOK_LIST_PAGE_TABS (List Page Tabs).

```go
func (c *Client) ListPageVideoPlaylists(ctx context.Context, in ListPageVideoPlaylistsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageVideoPlaylistsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageVideoPlaylists executes FACEBOOK_LIST_PAGE_VIDEO_PLAYLISTS (List Page Video Playlists).

```go
func (c *Client) ListPageVisitorPosts(ctx context.Context, in ListPageVisitorPostsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPageVisitorPostsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPageVisitorPosts executes FACEBOOK_LIST_PAGE_VISITOR_POSTS (List Page Visitor Posts).

```go
func (c *Client) ListPages(ctx context.Context, in ListPagesInput) (ListPagesResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPagesInput`
- **Retornos:** `ListPagesResult`, `error`

ListPages fetches Facebook Pages managed by the connected account across one
or more cursor pages. It stops at MaxPages (default 10) or MaxItems, detects
repeated cursors with [ErrCursorLoop], and never exposes Page access tokens
on [ManagedPage] or [ListPagesResult.String].

```go
func (c *Client) ListPermissions(ctx context.Context, in ListPermissionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPermissionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPermissions executes FACEBOOK_LIST_PERMISSIONS (List Permissions).

```go
func (c *Client) ListPublishedPagePosts(ctx context.Context, in ListPublishedPagePostsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPublishedPagePostsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPublishedPagePosts executes FACEBOOK_LIST_PUBLISHED_PAGE_POSTS (List Published Page Posts).

```go
func (c *Client) ListVideoCaptions(ctx context.Context, in ListVideoCaptionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListVideoCaptionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListVideoCaptions executes FACEBOOK_LIST_VIDEO_CAPTIONS (List Video Captions).

```go
func (c *Client) ListVideoTags(ctx context.Context, in ListVideoTagsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListVideoTagsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListVideoTags executes FACEBOOK_LIST_VIDEO_TAGS (List Video Tags).

```go
func (c *Client) ListVideoThumbnails(ctx context.Context, in ListVideoThumbnailsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListVideoThumbnailsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListVideoThumbnails executes FACEBOOK_LIST_VIDEO_THUMBNAILS (List Video Thumbnails).

```go
func (c *Client) MarkMessageSeen(ctx context.Context, in MarkMessageSeenParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MarkMessageSeenParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MarkMessageSeen executes FACEBOOK_MARK_MESSAGE_SEEN (Mark Message Seen).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) PageMetricsSummary(ctx context.Context, in PageMetricsSummaryInput) (PageMetricsSummaryResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in PageMetricsSummaryInput`
- **Retornos:** `PageMetricsSummaryResult`, `error`

PageMetricsSummary fetches Page-level insights and, when PostIDs is
provided, per-post insights for each post. If a post fails partway through,
already-collected metrics, all LogIDs, per-call raw payloads, and
FailedPostID are returned along with a wrapped error naming the failing post.
Unrecognized response shapes return [ErrUnrecognizedResponse] along with Raw
and LogID.

```go
func (c *Client) PassMessengerThreadControl(ctx context.Context, in PassMessengerThreadControlParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PassMessengerThreadControlParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PassMessengerThreadControl executes FACEBOOK_PASS_MESSENGER_THREAD_CONTROL (Pass Messenger Thread Control).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) PublishPagePhotoStory(ctx context.Context, in PublishPagePhotoStoryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PublishPagePhotoStoryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PublishPagePhotoStory executes FACEBOOK_PUBLISH_PAGE_PHOTO_STORY (Publish Page Photo Story).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) PublishPageReel(ctx context.Context, in PublishPageReelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PublishPageReelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PublishPageReel executes FACEBOOK_PUBLISH_PAGE_REEL (Publish Page Reel).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) PublishPost(ctx context.Context, in PublishPostInput) (PublishPostResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in PublishPostInput`
- **Retornos:** `PublishPostResult`, `error`

PublishPost publishes a text, link, single-photo, or multi-photo post to a
Facebook Page, optionally scheduling text and single-photo posts within
Meta's allowed window. This write action is never retried automatically.

```go
func (c *Client) PublishScheduledPost(ctx context.Context, in PublishScheduledPostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PublishScheduledPostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PublishScheduledPost executes FACEBOOK_PUBLISH_SCHEDULED_POST (Publish Scheduled Post).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RefreshURLScrape(ctx context.Context, in RefreshURLScrapeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RefreshURLScrapeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RefreshURLScrape executes FACEBOOK_REFRESH_URL_SCRAPE (Refresh URL Scrape).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ReleaseMessengerThreadControl(ctx context.Context, in ReleaseMessengerThreadControlParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReleaseMessengerThreadControlParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReleaseMessengerThreadControl executes FACEBOOK_RELEASE_MESSENGER_THREAD_CONTROL (Release Messenger Thread Control).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RemovePageLocation(ctx context.Context, in RemovePageLocationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemovePageLocationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemovePageLocation executes FACEBOOK_REMOVE_PAGE_LOCATION (Remove Page Location).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemovePageTask(ctx context.Context, in RemovePageTaskParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemovePageTaskParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemovePageTask executes FACEBOOK_REMOVE_PAGE_TASK (Remove Page Task).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ReplyComment(ctx context.Context, in ReplyCommentInput) (ReplyCommentResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReplyCommentInput`
- **Retornos:** `ReplyCommentResult`, `error`

ReplyComment publishes a comment on a Page post or replies to an existing
comment. This action cannot be undone automatically and is never retried.

```go
func (c *Client) RequestMessengerThreadControl(ctx context.Context, in RequestMessengerThreadControlParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RequestMessengerThreadControlParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RequestMessengerThreadControl executes FACEBOOK_REQUEST_MESSENGER_THREAD_CONTROL (Request Messenger Thread Control).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ReschedulePost(ctx context.Context, in ReschedulePostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReschedulePostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReschedulePost executes FACEBOOK_RESCHEDULE_POST (Reschedule Post).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RescheduleScheduledPost(ctx context.Context, in RescheduleScheduledPostInput) (RescheduleScheduledPostResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in RescheduleScheduledPostInput`
- **Retornos:** `RescheduleScheduledPostResult`, `error`

RescheduleScheduledPost updates the scheduled publish time of an existing
unpublished Page post after verifying Meta's 10-minute to 6-month window.
This write action is never retried automatically.

```go
func (c *Client) SearchAdTargetingOptions(ctx context.Context, in SearchAdTargetingOptionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchAdTargetingOptionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchAdTargetingOptions executes FACEBOOK_SEARCH_AD_TARGETING_OPTIONS (Search Ad Targeting Options).

```go
func (c *Client) SearchGeographicTargetingLocations(ctx context.Context, in SearchGeographicTargetingLocationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchGeographicTargetingLocationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchGeographicTargetingLocations executes FACEBOOK_SEARCH_GEOGRAPHIC_TARGETING_LOCATIONS (Search Geographic Targeting Locations).

```go
func (c *Client) SearchPages(ctx context.Context, in SearchPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchPages executes FACEBOOK_SEARCH_PAGES (Search Pages).

```go
func (c *Client) SendMediaMessage(ctx context.Context, in SendMediaMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendMediaMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendMediaMessage executes FACEBOOK_SEND_MEDIA_MESSAGE (Send Media Message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SendMessage(ctx context.Context, in SendMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendMessage executes FACEBOOK_SEND_MESSAGE (Send Message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SendMessenger(ctx context.Context, in SendMessengerInput) (SendMessengerResult, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendMessengerInput`
- **Retornos:** `SendMessengerResult`, `error`

SendMessenger sends a text or media message from a Facebook Page to a user
via Messenger. Sent messages cannot be undone and are never retried.

```go
func (c *Client) SetPageProfilePicture(ctx context.Context, in SetPageProfilePictureParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetPageProfilePictureParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetPageProfilePicture executes FACEBOOK_SET_PAGE_PROFILE_PICTURE (Set Page Profile Picture).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetVideoThumbnail(ctx context.Context, in SetVideoThumbnailParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetVideoThumbnailParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetVideoThumbnail executes FACEBOOK_SET_VIDEO_THUMBNAIL (Set Video Thumbnail).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) StartResumableUpload(ctx context.Context, in StartResumableUploadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in StartResumableUploadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

StartResumableUpload executes FACEBOOK_START_RESUMABLE_UPLOAD (Start Resumable Upload).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SubscribePageApp(ctx context.Context, in SubscribePageAppParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SubscribePageAppParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SubscribePageApp executes FACEBOOK_SUBSCRIBE_PAGE_APP (Subscribe Page App).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) TakeMessengerThreadControl(ctx context.Context, in TakeMessengerThreadControlParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in TakeMessengerThreadControlParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

TakeMessengerThreadControl executes FACEBOOK_TAKE_MESSENGER_THREAD_CONTROL (Take Messenger Thread Control).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ToggleTypingIndicator(ctx context.Context, in ToggleTypingIndicatorParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ToggleTypingIndicatorParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ToggleTypingIndicator executes FACEBOOK_TOGGLE_TYPING_INDICATOR (Toggle Typing Indicator).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UnblockPageUser(ctx context.Context, in UnblockPageUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UnblockPageUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UnblockPageUser executes FACEBOOK_UNBLOCK_PAGE_USER (Unblock Page User).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UnlikePostOrComment(ctx context.Context, in UnlikePostOrCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UnlikePostOrCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UnlikePostOrComment executes FACEBOOK_UNLIKE_POST_OR_COMMENT (Unlike Post or Comment).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateComment(ctx context.Context, in UpdateCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateComment executes FACEBOOK_UPDATE_COMMENT (Update Comment).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateMessengerProfile(ctx context.Context, in UpdateMessengerProfileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateMessengerProfileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateMessengerProfile executes FACEBOOK_UPDATE_MESSENGER_PROFILE (Update Messenger Profile).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdatePageConfiguration(ctx context.Context, in UpdatePageConfigurationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdatePageConfigurationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdatePageConfiguration executes FACEBOOK_UPDATE_PAGE_CONFIGURATION (Update Page Configuration).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Facebook toolkit documentation. Prefer [Client.UpdatePageSettings].

```go
func (c *Client) UpdatePageSettings(ctx context.Context, in UpdatePageSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdatePageSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdatePageSettings executes FACEBOOK_UPDATE_PAGE_SETTINGS (Update Page Settings).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdatePost(ctx context.Context, in UpdatePostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdatePostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdatePost executes FACEBOOK_UPDATE_POST (Update Post).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadAlbumPhoto(ctx context.Context, in UploadAlbumPhotoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadAlbumPhotoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadAlbumPhoto executes FACEBOOK_UPLOAD_ALBUM_PHOTO (Upload Album Photo).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) UploadPhoto(ctx context.Context, in UploadPhotoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadPhotoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadPhoto executes FACEBOOK_UPLOAD_PHOTO (Upload Photo).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio Facebook toolkit documentation. Prefer [Client.CreatePhotoPost].

```go
func (c *Client) UploadPhotosBatch(ctx context.Context, in UploadPhotosBatchParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadPhotosBatchParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadPhotosBatch executes FACEBOOK_UPLOAD_PHOTOS_BATCH (Upload Photos Batch).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) UploadResumableFile(ctx context.Context, in UploadResumableFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadResumableFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadResumableFile executes FACEBOOK_UPLOAD_RESUMABLE_FILE (Upload Resumable File).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadVideo(ctx context.Context, in UploadVideoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadVideoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadVideo executes FACEBOOK_UPLOAD_VIDEO (Upload Video (Deprecated)).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio Facebook toolkit documentation. Prefer [Client.CreateVideoPost].

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned Facebook toolkit version.

#### `type ConfigureMessengerNLPParams` (struct)

```go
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
```

ConfigureMessengerNLPParams holds input parameters for [Client.ConfigureMessengerNLP] (FACEBOOK_CONFIGURE_MESSENGER_NLP).

**Campos:**

- `Model` (`string`) — tag ``json:"model,omitzero"``: Model: Built-in language model to use in production.
- `NBest` (`*int64`) — tag ``json:"n_best,omitzero"``: NBest: Number of intents and traits to return besides the best one (int64).
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.
- `APIVersion` (`string`) — tag ``json:"api_version,omitzero"``: APIVersion: NLP API version. Usually omit it.
- `NlpEnabled` (`*bool`) — tag ``json:"nlp_enabled,omitzero"``: NlpEnabled: Enable or disable Built-in NLP for the Page.

#### `type CreateAdCreativeParams` (struct)

```go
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
```

CreateAdCreativeParams holds input parameters for [Client.CreateAdCreative] (FACEBOOK_CREATE_AD_CREATIVE).

**Campos:**

- `Body` (`string`) — tag ``json:"body,omitzero"``: Body: Ad body text; supports emoji.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Creative library name.
- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Title for a Page Likes ad.
- `ActorID` (`string`) — tag ``json:"actor_id,omitzero"``: ActorID: Actor Page ID.
- `Adlabels` (`[]json.RawMessage`) — tag ``json:"adlabels,omitzero"``: Adlabels: Ad label objects.
- `LinkURL` (`string`) — tag ``json:"link_url,omitzero"``: LinkURL: Facebook Page landing-tab URL.
- `URLTags` (`string`) — tag ``json:"url_tags,omitzero"``: URLTags: Tracking query string appended to supported ad URLs.
- `ImageURL` (`string`) — tag ``json:"image_url,omitzero"``: ImageURL: Advertiser-hosted image URL, not a Facebook-returned URL.
- `ObjectID` (`string`) — tag ``json:"object_id,omitzero"``: ObjectID: Relevant Facebook object ID.
- `ImageFile` (`json.RawMessage`) — tag ``json:"image_file,omitzero"``: ImageFile: Image file to upload for this creative, not exceeding 8 MB.
- `ImageHash` (`string`) — tag ``json:"image_hash,omitzero"``: ImageHash: Previously uploaded image hash; ignored when object_story_spec or object_story_id is supplied.
- `LinkOgID` (`string`) — tag ``json:"link_og_id,omitzero"``: LinkOgID: Link Open Graph ID.
- `ObjectURL` (`string`) — tag ``json:"object_url,omitzero"``: ObjectURL: Click destination for a link ad not connected to a Page.
- `ImageCrops` (`json.RawMessage`) — tag ``json:"image_crops,omitzero"``: ImageCrops: Image crop dimensions keyed by aspect ratio.
- `ObjectType` (`string`) — tag ``json:"object_type,omitzero"``: ObjectType: Type of Facebook object advertised.
- `ReferralID` (`string`) — tag ``json:"referral_id,omitzero"``: ReferralID: Referral ad configuration ID.
- `TemplateURL` (`string`) — tag ``json:"template_url,omitzero"``: TemplateURL: Product link URL overriding the catalog feed.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Ad account ID, as bare digits or with the act_ prefix.
- `ThumbnailURL` (`string`) — tag ``json:"thumbnail_url,omitzero"``: ThumbnailURL: Thumbnail image URL.
- `CallToAction` (`json.RawMessage`) — tag ``json:"call_to_action,omitzero"``: CallToAction: Call to action object with required type and optional value.
- `ProductSetID` (`string`) — tag ``json:"product_set_id,omitzero"``: ProductSetID: Dynamic ad product set ID.
- `AssetFeedSpec` (`json.RawMessage`) — tag ``json:"asset_feed_spec,omitzero"``: AssetFeedSpec: Dynamic creative assets, including images, videos, bodies, titles and link_urls.
- `BrandedContent` (`json.RawMessage`) — tag ``json:"branded_content,omitzero"``: BrandedContent: Branded content partnership configuration.
- `ObjectStoryID` (`string`) — tag ``json:"object_story_id,omitzero"``: ObjectStoryID: Existing Facebook Page post ID (PAGE_ID_POST_ID).
- `ThreadsUserID` (`string`) — tag ``json:"threads_user_id,omitzero"``: ThreadsUserID: Threads user ID.
- `BundleFolderID` (`string`) — tag ``json:"bundle_folder_id,omitzero"``: BundleFolderID: Dynamic ad bundle folder ID.
- `DynamicAdVoice` (`string`) — tag ``json:"dynamic_ad_voice,omitzero"``: DynamicAdVoice: Page voice for Dynamic Local Ads.
- `ApplinkTreatment` (`string`) — tag ``json:"applink_treatment,omitzero"``: ApplinkTreatment: Dynamic ad app-link fallback behavior.
- `ExecutionOptions` (`[]string`) — tag ``json:"execution_options,omitzero"``: ExecutionOptions: validate_only checks inputs without mutation and returns success instead of a creative ID.
- `InstagramUserID` (`string`) — tag ``json:"instagram_user_id,omitzero"``: InstagramUserID: Instagram user ID.
- `ObjectStorySpec` (`json.RawMessage`) — tag ``json:"object_story_spec,omitzero"``: ObjectStorySpec: New unpublished Page post spec: page_id and link_data, photo_data, video_data, text_data or template_data.
- `PlacePageSetID` (`string`) — tag ``json:"place_page_set_id,omitzero"``: PlacePageSetID: Place Page Set ID for Dynamic Local Ads.
- `PlayableAssetID` (`string`) — tag ``json:"playable_asset_id,omitzero"``: PlayableAssetID: Playable asset ID.
- `TemplateURLSpec` (`json.RawMessage`) — tag ``json:"template_url_spec,omitzero"``: TemplateURLSpec: Templated web and app-link descriptors.
- `AdDisclaimerSpec` (`json.RawMessage`) — tag ``json:"ad_disclaimer_spec,omitzero"``: AdDisclaimerSpec: Disclaimer object with required title and optional text/url.
- `DestinationSetID` (`string`) — tag ``json:"destination_set_id,omitzero"``: DestinationSetID: Destination catalog product set ID.
- `ExistingPostTitle` (`string`) — tag ``json:"existing_post_title,omitzero"``: ExistingPostTitle: Existing post title.
- `MediaSourcingSpec` (`json.RawMessage`) — tag ``json:"media_sourcing_spec,omitzero"``: MediaSourcingSpec: Additional image/video media sourcing configuration.
- `ContextualMultiAds` (`json.RawMessage`) — tag ``json:"contextual_multi_ads,omitzero"``: ContextualMultiAds: Multi-ad eligibility and enrollment configuration.
- `PageWelcomeMessage` (`string`) — tag ``json:"page_welcome_message,omitzero"``: PageWelcomeMessage: Messenger greeting; for WhatsApp place this under object_story_spec.
- `RecommenderSettings` (`json.RawMessage`) — tag ``json:"recommender_settings,omitzero"``: RecommenderSettings: Dynamic ad recommendation settings.
- `CategoryMediaSource` (`string`) — tag ``json:"category_media_source,omitzero"``: CategoryMediaSource: Dynamic category ad rendering mode.
- `EnableDirectInstall` (`*bool`) — tag ``json:"enable_direct_install,omitzero"``: EnableDirectInstall: Enable Direct Install on supported devices.
- `AuthorizationCategory` (`string`) — tag ``json:"authorization_category,omitzero"``: AuthorizationCategory: Political content authorization category; not for Dynamic Ads.
- `CategorizationCriteria` (`string`) — tag ``json:"categorization_criteria,omitzero"``: CategorizationCriteria: Dynamic category ad categorization criteria.
- `DegreesOfFreedomSpec` (`json.RawMessage`) — tag ``json:"degrees_of_freedom_spec,omitzero"``: DegreesOfFreedomSpec: Creative transformations configuration.
- `InstagramPermalinkURL` (`string`) — tag ``json:"instagram_permalink_url,omitzero"``: InstagramPermalinkURL: Instagram post URL to run as an ad.
- `PlatformCustomizations` (`json.RawMessage`) — tag ``json:"platform_customizations,omitzero"``: PlatformCustomizations: Placement-specific image/video media overrides.
- `PortraitCustomizations` (`json.RawMessage`) — tag ``json:"portrait_customizations,omitzero"``: PortraitCustomizations: Portrait placement appearance customization.
- `UsePageActorOverride` (`*bool`) — tag ``json:"use_page_actor_override,omitzero"``: UsePageActorOverride: Show Page actor for mobile app ads.
- `FacebookBrandedContent` (`json.RawMessage`) — tag ``json:"facebook_branded_content,omitzero"``: FacebookBrandedContent: Facebook sponsor_page_id and shared_to_sponsor_status.
- `EnableLaunchInstantApp` (`*bool`) — tag ``json:"enable_launch_instant_app,omitzero"``: EnableLaunchInstantApp: Enable Instant App on supported devices.
- `InstagramBrandedContent` (`json.RawMessage`) — tag ``json:"instagram_branded_content,omitzero"``: InstagramBrandedContent: Instagram sponsor_id and sponsor_asset_id.
- `SourceInstagramMediaID` (`string`) — tag ``json:"source_instagram_media_id,omitzero"``: SourceInstagramMediaID: Instagram post ID to run as an ad.
- `FormatTransformationSpec` (`[]json.RawMessage`) — tag ``json:"format_transformation_spec,omitzero"``: FormatTransformationSpec: Creative format transformation configurations.
- `InteractiveComponentsSpec` (`json.RawMessage`) — tag ``json:"interactive_components_spec,omitzero"``: InteractiveComponentsSpec: Interactive media overlay components.
- `WamoWhatsappIdentitySpec` (`json.RawMessage`) — tag ``json:"wamo_whatsapp_identity_spec,omitzero"``: WamoWhatsappIdentitySpec: WhatsApp marketing identity ID and phone number.
- `BrandedContentSponsorPageID` (`string`) — tag ``json:"branded_content_sponsor_page_id,omitzero"``: BrandedContentSponsorPageID: Branded content sponsor Page ID.
- `MarketingMessageStructuredSpec` (`json.RawMessage`) — tag ``json:"marketing_message_structured_spec,omitzero"``: MarketingMessageStructuredSpec: Optional WhatsApp marketing message overrides; omitted children fall back to object_story_spec.
- `RegionalRegulationDisclaimerSpec` (`json.RawMessage`) — tag ``json:"regional_regulation_disclaimer_spec,omitzero"``: RegionalRegulationDisclaimerSpec: Region-specific regulatory disclaimer configuration.

#### `type CreateAdParams` (struct)

```go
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
```

CreateAdParams holds input parameters for [Client.CreateAd] (FACEBOOK_CREATE_AD).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the ad; supports emoji.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Defaults to PAUSED to avoid accidental spend.
- `Adlabels` (`[]json.RawMessage`) — tag ``json:"adlabels,omitzero"``: Adlabels: Ad label objects.
- `AdsetID` (`string`) — tag ``json:"adset_id,omitzero"``: AdsetID: Existing ad set ID.
- `Creative` (`json.RawMessage`) — tag ``json:"creative"``: Creative: Required creative object, e.g.
- `Priority` (`*int64`) — tag ``json:"priority,omitzero"``: Priority: Ad priority.
- `AdsetSpec` (`json.RawMessage`) — tag ``json:"adset_spec,omitzero"``: AdsetSpec: Inline ad set spec, as an alternative to adset_id.
- `AudienceID` (`string`) — tag ``json:"audience_id,omitzero"``: AudienceID: Audience ID.
- `DateFormat` (`string`) — tag ``json:"date_format,omitzero"``: DateFormat: Date format.
- `SourceAdID` (`string`) — tag ``json:"source_ad_id,omitzero"``: SourceAdID: Source ad ID, if applicable.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Ad account ID, as bare digits or with the act_ prefix.
- `TrackingSpecs` (`json.RawMessage`) — tag ``json:"tracking_specs,omitzero"``: TrackingSpecs: Tracking specification object or a list of specification objects for multiple trackers.
- `DisplaySequence` (`*int64`) — tag ``json:"display_sequence,omitzero"``: DisplaySequence: Sequence of the ad within its campaign.
- `ConversionDomain` (`string`) — tag ``json:"conversion_domain,omitzero"``: ConversionDomain: Conversion domain (e.g.
- `ExecutionOptions` (`[]string`) — tag ``json:"execution_options,omitzero"``: ExecutionOptions: validate_only performs no mutation and returns success, not an ad ID.
- `EngagementAudience` (`*bool`) — tag ``json:"engagement_audience,omitzero"``: EngagementAudience: Create an audience from people engaging with this ad.
- `AdScheduleEndTime` (`string`) — tag ``json:"ad_schedule_end_time,omitzero"``: AdScheduleEndTime: Individual ad end datetime, for sales and app promotion campaigns only.
- `AdScheduleStartTime` (`string`) — tag ``json:"ad_schedule_start_time,omitzero"``: AdScheduleStartTime: Individual ad start datetime, for sales and app promotion campaigns only.
- `IncludeDemolinkHashes` (`*bool`) — tag ``json:"include_demolink_hashes,omitzero"``: IncludeDemolinkHashes: Include demolink hashes.
- `CreativeAssetGroupsSpec` (`string`) — tag ``json:"creative_asset_groups_spec,omitzero"``: CreativeAssetGroupsSpec: Serialized CreativeAssetGroupsSpec.

#### `type CreateAdSetParams` (struct)

```go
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
```

CreateAdSetParams holds input parameters for [Client.CreateAdSet] (FACEBOOK_CREATE_AD_SET).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Ad set name; supports emoji.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Defaults to PAUSED to avoid accidental spend.
- `Adlabels` (`[]json.RawMessage`) — tag ``json:"adlabels,omitzero"``: Adlabels: Labels to associate with this ad set.
- `EndTime` (`string`) — tag ``json:"end_time,omitzero"``: EndTime: End datetime or UNIX timestamp; required with lifetime_budget.
- `DsaPayor` (`string`) — tag ``json:"dsa_payor,omitzero"``: DsaPayor: Who pays for ads targeting EU/associated territories; account defaults may apply independently.
- `Targeting` (`json.RawMessage`) — tag ``json:"targeting,omitzero"``: Targeting: Targeting object, including geo_locations.countries.
- `TimeStop` (`string`) — tag ``json:"time_stop,omitzero"``: TimeStop: Time stop as datetime or UNIX timestamp.
- `BidAmount` (`*int64`) — tag ``json:"bid_amount,omitzero"``: BidAmount: Bid cap or target cost in the account currency's minimum unit (cents for USD, so 150 = $1.50; whole units for offset-1 currencies such...
- `DailyImps` (`*int64`) — tag ``json:"daily_imps,omitzero"``: DailyImps: Daily impressions; FIXED_CPM campaigns only.
- `StartTime` (`string`) — tag ``json:"start_time,omitzero"``: StartTime: Start datetime or UNIX timestamp.
- `TimeStart` (`string`) — tag ``json:"time_start,omitzero"``: TimeStart: Time start as datetime or UNIX timestamp.
- `AdSetGoal` (`json.RawMessage`) — tag ``json:"ad_set_goal,omitzero"``: AdSetGoal: Customer lifecycle strategy; requires OUTCOME_SALES and account goal access.
- `CampaignID` (`string`) — tag ``json:"campaign_id,omitzero"``: CampaignID: Existing campaign ID; supply this or campaign_spec.
- `PacingType` (`[]string`) — tag ``json:"pacing_type,omitzero"``: PacingType: Pacing types; standard by default or ad scheduling.
- `BidStrategy` (`string`) — tag ``json:"bid_strategy,omitzero"``: BidStrategy: Bidding strategy.
- `DailyBudget` (`*int64`) — tag ``json:"daily_budget,omitzero"``: DailyBudget: Daily budget in the account currency's minimum unit (cents for USD, so 5000 = $50; whole units for offset-1 currencies such as JPY);...
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Ad account ID as digits or with the act_ prefix.
- `BillingEvent` (`string`) — tag ``json:"billing_event,omitzero"``: BillingEvent: Billing event. CLICKS is deprecated; APP_INSTALLS billing is unsupported with APP_INSTALLS optimization.
- `BudgetSource` (`string`) — tag ``json:"budget_source,omitzero"``: BudgetSource: Budget source.
- `CampaignSpec` (`json.RawMessage`) — tag ``json:"campaign_spec,omitzero"``: CampaignSpec: Inline campaign to create instead of supplying campaign_id.
- `LifetimeImps` (`*int64`) — tag ``json:"lifetime_imps,omitzero"``: LifetimeImps: Lifetime impressions; FIXED_CPM campaigns only.
- `AdsetSchedule` (`[]json.RawMessage`) — tag ``json:"adset_schedule,omitzero"``: AdsetSchedule: Delivery schedules by day.
- `RelativeValue` (`*float64`) — tag ``json:"relative_value,omitzero"``: RelativeValue: Relative value.
- `DailySpendCap` (`*int64`) — tag ``json:"daily_spend_cap,omitzero"``: DailySpendCap: Daily spend cap; requires daily campaign budget, in the account currency's minimum unit (cents for USD).
- `DsaBeneficiary` (`string`) — tag ``json:"dsa_beneficiary,omitzero"``: DsaBeneficiary: Who benefits from ads targeting EU/associated territories; account defaults may apply.
- `LifetimeBudget` (`*int64`) — tag ``json:"lifetime_budget,omitzero"``: LifetimeBudget: Lifetime budget in the account currency's minimum unit (cents for USD, so 5000 = $50); requires end_time.
- `PromotedObject` (`json.RawMessage`) — tag ``json:"promoted_object,omitzero"``: PromotedObject: Promoted object, such as page_id, pixel_id/custom_event_type, application_id/object_store_url, or product_set_id.
- `SourceAdsetID` (`string`) — tag ``json:"source_adset_id,omitzero"``: SourceAdsetID: Source ad set ID when copying.
- `AttributionSpec` (`[]json.RawMessage`) — tag ``json:"attribution_spec,omitzero"``: AttributionSpec: Conversion attribution specifications.
- `DestinationType` (`string`) — tag ``json:"destination_type,omitzero"``: DestinationType: Destination of ads in this set.
- `RfPredictionID` (`string`) — tag ``json:"rf_prediction_id,omitzero"``: RfPredictionID: Reach and Frequency prediction ID.
- `CreativeSequence` (`[]string`) — tag ``json:"creative_sequence,omitzero"``: CreativeSequence: Ordered ad IDs for sequential delivery.
- `ExecutionOptions` (`[]string`) — tag ``json:"execution_options,omitzero"``: ExecutionOptions: validate_only performs no mutation and returns success, not a created ID.
- `OptimizationGoal` (`string`) — tag ``json:"optimization_goal,omitzero"``: OptimizationGoal: Optimization goal; availability depends on campaign objective.
- `TuneForCategory` (`string`) — tag ``json:"tune_for_category,omitzero"``: TuneForCategory: Special category tuning.
- `ValueRuleSetID` (`string`) — tag ``json:"value_rule_set_id,omitzero"``: ValueRuleSetID: Value rule set ID.
- `LifetimeSpendCap` (`*int64`) — tag ``json:"lifetime_spend_cap,omitzero"``: LifetimeSpendCap: Lifetime spend cap; requires lifetime campaign budget, in the account currency's minimum unit (cents for USD).
- `BudgetSplitSetID` (`string`) — tag ``json:"budget_split_set_id,omitzero"``: BudgetSplitSetID: Budget split set ID.
- `IsDynamicCreative` (`*bool`) — tag ``json:"is_dynamic_creative,omitzero"``: IsDynamicCreative: Whether this set is restricted to dynamic creatives.
- `ValueRulesApplied` (`*bool`) — tag ``json:"value_rules_applied,omitzero"``: ValueRulesApplied: Whether value rules are applied.
- `CampaignAttribution` (`string`) — tag ``json:"campaign_attribution,omitzero"``: CampaignAttribution: Campaign attribution enum; the create reference does not enumerate its values.
- `BudgetScheduleSpecs` (`[]json.RawMessage`) — tag ``json:"budget_schedule_specs,omitzero"``: BudgetScheduleSpecs: High-demand periods: time_start, time_end, budget_value, budget_value_type (ABSOLUTE/MULTIPLIER), optional recurrence_type and...
- `AutomaticManualState` (`string`) — tag ``json:"automatic_manual_state,omitzero"``: AutomaticManualState: Automatic/manual state.
- `DailyMinSpendTarget` (`*int64`) — tag ``json:"daily_min_spend_target,omitzero"``: DailyMinSpendTarget: Best-effort daily minimum; requires a daily campaign budget, in the account currency's minimum unit (cents for USD).
- `IsDcFollowOptimized` (`*bool`) — tag ``json:"is_dc_follow_optimized,omitzero"``: IsDcFollowOptimized: Whether DC follow optimization is enabled.
- `OptimizationSubEvent` (`string`) — tag ``json:"optimization_sub_event,omitzero"``: OptimizationSubEvent: Optimization sub-event.
- `FrequencyControlSpecs` (`[]json.RawMessage`) — tag ``json:"frequency_control_specs,omitzero"``: FrequencyControlSpecs: Frequency controls; writable for REACH and THRUPLAY performance goals only.
- `ContextualBundlingSpec` (`json.RawMessage`) — tag ``json:"contextual_bundling_spec,omitzero"``: ContextualBundlingSpec: Contextual bundling settings with a status of OPT_OUT or OPT_IN.
- `LifetimeMinSpendTarget` (`*int64`) — tag ``json:"lifetime_min_spend_target,omitzero"``: LifetimeMinSpendTarget: Best-effort lifetime minimum; requires lifetime campaign budget, in the account currency's minimum unit (cents for USD).
- `IsSacCfcaTermsCertified` (`*bool`) — tag ``json:"is_sac_cfca_terms_certified,omitzero"``: IsSacCfcaTermsCertified: Special ad category CFCA terms certification.
- `MaxBudgetSpendPercentage` (`*int64`) — tag ``json:"max_budget_spend_percentage,omitzero"``: MaxBudgetSpendPercentage: Maximum budget spend percentage.
- `MinBudgetSpendPercentage` (`*int64`) — tag ``json:"min_budget_spend_percentage,omitzero"``: MinBudgetSpendPercentage: Minimum budget spend percentage.
- `RegionalRegulatedCategories` (`[]string`) — tag ``json:"regional_regulated_categories,omitzero"``: RegionalRegulatedCategories: Regional regulated categories.
- `MultiOptimizationGoalWeight` (`string`) — tag ``json:"multi_optimization_goal_weight,omitzero"``: MultiOptimizationGoalWeight: Multi-optimization goal weight.
- `RegionalRegulationIdentities` (`json.RawMessage`) — tag ``json:"regional_regulation_identities,omitzero"``: RegionalRegulationIdentities: Verified beneficiary and payer identity IDs corresponding to declared categories, e.g.
- `TimeBasedAdRotationIDBlocks` (`[]json.RawMessage`) — tag ``json:"time_based_ad_rotation_id_blocks,omitzero"``: TimeBasedAdRotationIDBlocks: Ad IDs per rotation interval; use with time_based_ad_rotation_intervals.
- `TimeBasedAdRotationIntervals` (`[]int64`) — tag ``json:"time_based_ad_rotation_intervals,omitzero"``: TimeBasedAdRotationIntervals: UNIX start timestamps per rotation interval; must cover the campaign and end at least one hour before campaign end.
- `ExistingCustomerBudgetPercentage` (`*int64`) — tag ``json:"existing_customer_budget_percentage,omitzero"``: ExistingCustomerBudgetPercentage: Existing customer budget percentage.
- `MultiEventConversionAttributionWindowSeconds` (`*int64`) — tag ``json:"multi_event_conversion_attribution_window_seconds,omitzero"``: MultiEventConversionAttributionWindowSeconds: Multi-event conversion attribution window in seconds.

#### `type CreateBusinessParams` (struct)

```go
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
```

CreateBusinessParams holds input parameters for [Client.CreateBusiness] (FACEBOOK_CREATE_BUSINESS).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the Business Manager business to create.
- `Email` (`string`) — tag ``json:"email,omitzero"``: Email: Business email address of the business admin.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User ID, or me for the user whose access token is connected.
- `Vertical` (`string`) — tag ``json:"vertical"``: Vertical: Required business industry vertical.
- `TimezoneID` (`*int64`) — tag ``json:"timezone_id,omitzero"``: TimezoneID: Meta timezone ID from the documented enum (0-592).
- `PrimaryPage` (`string`) — tag ``json:"primary_page,omitzero"``: PrimaryPage: Primary Facebook Page ID.
- `SalesRepEmail` (`string`) — tag ``json:"sales_rep_email,omitzero"``: SalesRepEmail: Sales representative email address.
- `SurveyNumAssets` (`*int64`) — tag ``json:"survey_num_assets,omitzero"``: SurveyNumAssets: Number of assets in the business (signed int64).
- `SurveyNumPeople` (`*int64`) — tag ``json:"survey_num_people,omitzero"``: SurveyNumPeople: Number of people who will work on the business (signed int64).
- `SurveyBusinessType` (`string`) — tag ``json:"survey_business_type,omitzero"``: SurveyBusinessType: Business type for the setup survey.
- `ChildBusinessExternalID` (`string`) — tag ``json:"child_business_external_id,omitzero"``: ChildBusinessExternalID: External identifier for the child business.

#### `type CreateCommentParams` (struct)

```go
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
```

CreateCommentParams holds input parameters for [Client.CreateComment] (FACEBOOK_CREATE_COMMENT).

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message: The text content of the comment.
- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the post or comment.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: The ID of the post or comment to comment on.
- `AttachmentID` (`string`) — tag ``json:"attachment_id,omitzero"``: AttachmentID: ID of an unpublished photo to attach to the comment.
- `AttachmentURL` (`string`) — tag ``json:"attachment_url,omitzero"``: AttachmentURL: URL of a photo to attach to the comment.
- `AttachmentShareURL` (`string`) — tag ``json:"attachment_share_url,omitzero"``: AttachmentShareURL: URL of a GIF to attach to the comment.

#### `type CreateMessengerPersonaParams` (struct)

```go
type CreateMessengerPersonaParams struct {
	// Name: Persona display name, at most 50 characters.
	Name string `json:"name"`
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// ProfilePictureURL: Profile picture URI.
	ProfilePictureURL string `json:"profile_picture_url"`
}
```

CreateMessengerPersonaParams holds input parameters for [Client.CreateMessengerPersona] (FACEBOOK_CREATE_MESSENGER_PERSONA).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Persona display name, at most 50 characters.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID, not me.
- `ProfilePictureURL` (`string`) — tag ``json:"profile_picture_url"``: ProfilePictureURL: Profile picture URI.

#### `type CreateMultiPhotoPostParams` (struct)

```go
type CreateMultiPhotoPostParams struct {
	// Message: Optional text to publish with the photo post.
	Message string `json:"message,omitzero"`
	// PageID: Numeric ID of the Facebook Page that will publish the post.
	PageID string `json:"page_id"`
	// PhotoURLs: One or more direct, publicly accessible HTTPS image URLs.
	PhotoURLs []string `json:"photo_urls"`
}
```

CreateMultiPhotoPostParams holds input parameters for [Client.CreateMultiPhotoPost] (FACEBOOK_CREATE_MULTI_PHOTO_POST).

**Campos:**

- `Message` (`string`) — tag ``json:"message,omitzero"``: Message: Optional text to publish with the photo post.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of the Facebook Page that will publish the post.
- `PhotoURLs` (`[]string`) — tag ``json:"photo_urls"``: PhotoURLs: One or more direct, publicly accessible HTTPS image URLs.

#### `type CreatePageCanvasElementParams` (struct)

```go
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
```

CreatePageCanvasElementParams holds input parameters for [Client.CreatePageCanvasElement] (FACEBOOK_CREATE_PAGE_CANVAS_ELEMENT).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Managed Facebook Page ID from FACEBOOK_LIST_MANAGED_PAGES, not a profile ID.
- `CanvasText` (`json.RawMessage`) — tag ``json:"canvas_text,omitzero"``: CanvasText: Text object with required rich_text.
- `CanvasPhoto` (`json.RawMessage`) — tag ``json:"canvas_photo,omitzero"``: CanvasPhoto: Photo object: photo_id or photo_url, open_url_action, deep_link, destination_set_id, style (FIT_TO_WIDTH, FIT_TO_WIDTH_EXPANDABLE,...
- `CanvasVideo` (`json.RawMessage`) — tag ``json:"canvas_video,omitzero"``: CanvasVideo: Video object: name, video_id or video_url, style (FIT_TO_WIDTH or FIT_TO_HEIGHT), top_padding, bottom_padding.
- `CanvasButton` (`json.RawMessage`) — tag ``json:"canvas_button,omitzero"``: CanvasButton: Button object with required rich_text.
- `CanvasFooter` (`json.RawMessage`) — tag ``json:"canvas_footer,omitzero"``: CanvasFooter: Footer object with required child_elements (typically button IDs).
- `CanvasHeader` (`json.RawMessage`) — tag ``json:"canvas_header,omitzero"``: CanvasHeader: Header object with optional name, child_elements (numeric string IDs, typically photos), background_color.
- `CanvasCarousel` (`json.RawMessage`) — tag ``json:"canvas_carousel,omitzero"``: CanvasCarousel: Carousel object with required child_elements (element IDs).
- `CanvasLeadForm` (`json.RawMessage`) — tag ``json:"canvas_lead_form,omitzero"``: CanvasLeadForm: Lead-form object with required leadgen_data_id of a published lead form.
- `CanvasProductSet` (`json.RawMessage`) — tag ``json:"canvas_product_set,omitzero"``: CanvasProductSet: Product-set object: name, max_items, product_set_id, top_padding, bottom_padding, image_overlay_spec (required overlay_template,...
- `CanvasProductList` (`json.RawMessage`) — tag ``json:"canvas_product_list,omitzero"``: CanvasProductList: Product-list object: name, product_id_list (int64 list), top_padding, bottom_padding, item_headline, item_description.
- `CanvasExistingPost` (`json.RawMessage`) — tag ``json:"canvas_existing_post,omitzero"``: CanvasExistingPost: Existing-post object: source_instagram_media_id or source_facebook_post_id (numeric string or integer).
- `CanvasStoreLocator` (`json.RawMessage`) — tag ``json:"canvas_store_locator,omitzero"``: CanvasStoreLocator: Store-locator object: name, typeface, header_background_color.
- `CanvasTemplateVideo` (`json.RawMessage`) — tag ``json:"canvas_template_video,omitzero"``: CanvasTemplateVideo: Template-video object with required product_set_id (numeric string) and template_video_spec object.

#### `type CreatePageCanvasParams` (struct)

```go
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
```

CreatePageCanvasParams holds input parameters for [Client.CreatePageCanvas] (FACEBOOK_CREATE_PAGE_CANVAS).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Editor label; Facebook defaults to Untitled Canvas.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Managed Facebook Page ID from FACEBOOK_LIST_MANAGED_PAGES, not a profile ID.
- `IsHidden` (`*bool`) — tag ``json:"is_hidden,omitzero"``: IsHidden: Whether the canvas is hidden.
- `IsPublished` (`*bool`) — tag ``json:"is_published,omitzero"``: IsPublished: Whether to publish the canvas; Facebook defaults to false (draft).
- `BackgroundColor` (`string`) — tag ``json:"background_color,omitzero"``: BackgroundColor: Canvas background color; Facebook defaults to FFFFFFFF.
- `BodyElementIDs` (`[]string`) — tag ``json:"body_element_ids,omitzero"``: BodyElementIDs: Ordered IDs of canvas elements inside this canvas.
- `SourceTemplateID` (`string`) — tag ``json:"source_template_id,omitzero"``: SourceTemplateID: EntRichMediaDocumentTemplate ID from which to create the canvas.
- `EnableSwipeToOpen` (`*bool`) — tag ``json:"enable_swipe_to_open,omitzero"``: EnableSwipeToOpen: Enable swipe to open; Facebook defaults to false.
- `HeroAssetFacebookPostID` (`string`) — tag ``json:"hero_asset_facebook_post_id,omitzero"``: HeroAssetFacebookPostID: Facebook post ID for the hero asset.
- `HeroAssetInstagramMediaID` (`string`) — tag ``json:"hero_asset_instagram_media_id,omitzero"``: HeroAssetInstagramMediaID: Instagram media ID for the hero asset.

#### `type CreatePageImageCopyrightParams` (struct)

```go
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
```

CreatePageImageCopyrightParams holds input parameters for [Client.CreatePageImageCopyright] (FACEBOOK_CREATE_PAGE_IMAGE_COPYRIGHT).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Title of the copyrighted image.
- `Artist` (`string`) — tag ``json:"artist,omitzero"``: Artist: Artist or photographer.
- `Creator` (`string`) — tag ``json:"creator,omitzero"``: Creator: Creator, for agencies.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Page ID from FACEBOOK_LIST_MANAGED_PAGES, not a profile ID.
- `Filename` (`string`) — tag ``json:"filename"``: Filename: Filename of the copyrighted image.
- `CustomID` (`string`) — tag ``json:"custom_id,omitzero"``: CustomID: Copyright holder's internal ID.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description of the copyrighted image.
- `GeoOwnership` (`[]string`) — tag ``json:"geo_ownership"``: GeoOwnership: Territories in which the copyright on the image is held.
- `ReferencePhoto` (`string`) — tag ``json:"reference_photo"``: ReferencePhoto: ID of an uploaded unpublished, temporary photo to protect.
- `AttributionLink` (`string`) — tag ``json:"attribution_link,omitzero"``: AttributionLink: Rights holder link where viewers can license the image.
- `OriginalContentCreationDate` (`*int64`) — tag ``json:"original_content_creation_date,omitzero"``: OriginalContentCreationDate: When the copyrighted image was created, as an int64 timestamp.

#### `type CreatePageLeadFormParams` (struct)

```go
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
```

CreatePageLeadFormParams holds input parameters for [Client.CreatePageLeadForm] (FACEBOOK_CREATE_PAGE_LEAD_FORM).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name identifying the lead form.
- `Locale` (`string`) — tag ``json:"locale,omitzero"``: Locale: Locale for predefined questions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Page ID from FACEBOOK_LIST_MANAGED_PAGES, not a profile ID.
- `Questions` (`[]json.RawMessage`) — tag ``json:"questions"``: Questions: Questions to include in the form.
- `CoverPhoto` (`json.RawMessage`) — tag ``json:"cover_photo,omitzero"``: CoverPhoto: Custom context-card cover image upload; requires pages_manage_posts.
- `ContextCard` (`json.RawMessage`) — tag ``json:"context_card,omitzero"``: ContextCard: Optional intro page.
- `IsForCanvas` (`*bool`) — tag ``json:"is_for_canvas,omitzero"``: IsForCanvas: Use form within a canvas; provider default false.
- `PrivacyPolicy` (`json.RawMessage`) — tag ``json:"privacy_policy,omitzero"``: PrivacyPolicy: Advertiser privacy policy link.
- `ThankYouPage` (`json.RawMessage`) — tag ``json:"thank_you_page,omitzero"``: ThankYouPage: Custom post-submission page.
- `CustomDisclaimer` (`json.RawMessage`) — tag ``json:"custom_disclaimer,omitzero"``: CustomDisclaimer: Custom disclaimer and consent checkboxes.
- `UploadGatedFile` (`json.RawMessage`) — tag ``json:"upload_gated_file,omitzero"``: UploadGatedFile: Gated content upload; use thank_you_page.button_type VIEW_ON_FACEBOOK.
- `TrackingParameters` (`json.RawMessage`) — tag ``json:"tracking_parameters,omitzero"``: TrackingParameters: Additional tracking key/value strings included with form data.
- `FollowUpActionURL` (`string`) — tag ``json:"follow_up_action_url,omitzero"``: FollowUpActionURL: Final destination of the view website button.
- `IsOptimizedForQuality` (`*bool`) — tag ``json:"is_optimized_for_quality,omitzero"``: IsOptimizedForQuality: Optimize form for quality; provider default false.
- `ShouldEnforceWorkEmail` (`*bool`) — tag ``json:"should_enforce_work_email,omitzero"``: ShouldEnforceWorkEmail: Enforce work email addresses.
- `IsPhoneSMSVerifyEnabled` (`*bool`) — tag ``json:"is_phone_sms_verify_enabled,omitzero"``: IsPhoneSMSVerifyEnabled: Require phone SMS verification on submission.
- `AllowOrganicLeadRetrieval` (`*bool`) — tag ``json:"allow_organic_lead_retrieval,omitzero"``: AllowOrganicLeadRetrieval: Deprecated by Meta and ignored; use block_display_for_non_targeted_viewer instead.
- `QuestionPageCustomHeadline` (`string`) — tag ``json:"question_page_custom_headline,omitzero"``: QuestionPageCustomHeadline: Custom question-page headline.
- `IsLeadCaptureAiAgentEnabled` (`*bool`) — tag ``json:"is_lead_capture_ai_agent_enabled,omitzero"``: IsLeadCaptureAiAgentEnabled: Enable lead capture AI agent; provider default false.
- `BlockDisplayForNonTargetedViewer` (`*bool`) — tag ``json:"block_display_for_non_targeted_viewer,omitzero"``: BlockDisplayForNonTargetedViewer: Hide the organic post from viewers outside the ad context.

#### `type CreatePageLiveVideoParams` (struct)

```go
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
```

CreatePageLiveVideoParams holds input parameters for [Client.CreatePageLiveVideo] (FACEBOOK_CREATE_PAGE_LIVE_VIDEO).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Live video title, at most 254 characters.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Broadcast status.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Managed Facebook Page ID from FACEBOOK_LIST_MANAGED_PAGES, not a profile ID.
- `Privacy` (`json.RawMessage`) — tag ``json:"privacy,omitzero"``: Privacy: Facebook Privacy parameter object for this live video.
- `GameShow` (`json.RawMessage`) — tag ``json:"game_show,omitzero"``: GameShow: Configure the stream as a game show.
- `Published` (`*bool`) — tag ``json:"published,omitzero"``: Published: Deprecated by Facebook; prefer status.
- `Targeting` (`json.RawMessage`) — tag ``json:"targeting,omitzero"``: Targeting: Audience restrictions: geo_locations, locales, excluded_countries/regions/cities/zipcodes, timezones, and age_min (13, 15, 18, 21, 25).
- `Projection` (`string`) — tag ``json:"projection,omitzero"``: Projection: 360 projection; Facebook defaults to EQUIRECTANGULAR.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Live video description.
- `ContentTags` (`[]string`) — tag ``json:"content_tags,omitzero"``: ContentTags: Numeric content tag IDs from /search?type=adinterest.
- `EventParams` (`json.RawMessage`) — tag ``json:"event_params,omitzero"``: EventParams: Live Online Event parameters: start_time (Unix timestamp), cover (image URL).
- `IsSpherical` (`*bool`) — tag ``json:"is_spherical,omitzero"``: IsSpherical: Whether this is a 360 live broadcast.
- `OriginalFov` (`*int64`) — tag ``json:"original_fov,omitzero"``: OriginalFov: Original camera field of view (int64).
- `CustomLabels` (`[]string`) — tag ``json:"custom_labels,omitzero"``: CustomLabels: Private labels appearing only in insights.
- `FrontZRotation` (`*float64`) — tag ``json:"front_z_rotation,omitzero"``: FrontZRotation: Front z rotation in degrees for a single fisheye video.
- `EncodingSettings` (`string`) — tag ``json:"encoding_settings,omitzero"``: EncodingSettings: Live-360 encoding preset identifier from /broadcaster_encoding_settings.
- `StereoscopicMode` (`string`) — tag ``json:"stereoscopic_mode,omitzero"``: StereoscopicMode: Stereoscopic mode for this video.
- `CrosspostingActions` (`[]json.RawMessage`) — tag ``json:"crossposting_actions,omitzero"``: CrosspostingActions: Changes to this broadcast's crossposting relationships.
- `EnableBackupIngest` (`*bool`) — tag ``json:"enable_backup_ingest,omitzero"``: EnableBackupIngest: Enable backup ingest; makes stop_on_delete_stream default to false.
- `SpatialAudioFormat` (`string`) — tag ``json:"spatial_audio_format,omitzero"``: SpatialAudioFormat: Spatial audio format; omit for mono/stereo.
- `FisheyeVideoCropped` (`*bool`) — tag ``json:"fisheye_video_cropped,omitzero"``: FisheyeVideoCropped: Whether the single fisheye video is cropped.
- `StopOnDeleteStream` (`*bool`) — tag ``json:"stop_on_delete_stream,omitzero"``: StopOnDeleteStream: Stop the stream when the RTMP deleteStream command is received.
- `DonateButtonCharityID` (`string`) — tag ``json:"donate_button_charity_id,omitzero"``: DonateButtonCharityID: Charity ID for the live video's donate button.
- `ScheduleCustomProfileImage` (`json.RawMessage`) — tag ``json:"schedule_custom_profile_image,omitzero"``: ScheduleCustomProfileImage: Image file for the scheduled live story and lobby.

#### `type CreatePageMessageTemplateParams` (struct)

```go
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
```

CreatePageMessageTemplateParams holds input parameters for [Client.CreatePageMessageTemplate] (FACEBOOK_CREATE_PAGE_MESSAGE_TEMPLATE).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the message template.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Managed Facebook Page ID, not a profile ID.
- `Category` (`string`) — tag ``json:"category"``: Category: Template category; only UTILITY is supported.
- `Language` (`string`) — tag ``json:"language"``: Language: Language of the message, for example en_US.
- `Components` (`[]json.RawMessage`) — tag ``json:"components"``: Components: HEADER, BODY, and BUTTONS component objects.
- `ParameterFormat` (`string`) — tag ``json:"parameter_format,omitzero"``: ParameterFormat: NAMED for named placeholders and named examples; POSITIONAL is the default when omitted.
- `LibraryTemplateName` (`string`) — tag ``json:"library_template_name,omitzero"``: LibraryTemplateName: Name of the library the template belongs to.
- `LibraryTemplateButtonInputs` (`[]json.RawMessage`) — tag ``json:"library_template_button_inputs,omitzero"``: LibraryTemplateButtonInputs: Library button input objects defining button types and contents/actions.

#### `type CreatePhotoPostParams` (struct)

```go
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
```

CreatePhotoPostParams holds input parameters for [Client.CreatePhotoPost] (FACEBOOK_CREATE_PHOTO_POST).

**Campos:**

- `URL` (`string`) — tag ``json:"url,omitzero"``: URL: URL of a publicly accessible image to upload.
- `Media` (`json.RawMessage`) — tag ``json:"media,omitzero"``: Media: Alias for 'photo'.
- `Photo` (`json.RawMessage`) — tag ``json:"photo,omitzero"``: Photo: for uploading a local image file (e.g..jpg.png.gif).
- `Message` (`string`) — tag ``json:"message,omitzero"``: Message: Caption text for the photo.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The numeric ID of the Facebook Page to post to.
- `Published` (`*bool`) — tag ``json:"published,omitzero"``: Published: Set to true to publish immediately, false to save as unpublished.
- `BackdatedTime` (`*int64`) — tag ``json:"backdated_time,omitzero"``: BackdatedTime: Unix timestamp to backdate the post.
- `ScheduledPublishTime` (`*int64`) — tag ``json:"scheduled_publish_time,omitzero"``: ScheduledPublishTime: Unix timestamp for scheduled posts (required if published=false) Must be a future UTC epoch timestamp.
- `BackdatedTimeGranularity` (`string`) — tag ``json:"backdated_time_granularity,omitzero"``: BackdatedTimeGranularity: Granularity of backdated time: year, month, day, hour, or min.

#### `type CreatePostParams` (struct)

```go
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
```

CreatePostParams holds input parameters for [Client.CreatePost] (FACEBOOK_CREATE_POST).

**Campos:**

- `Link` (`string`) — tag ``json:"link,omitzero"``: Link: URL to include in the post.
- `Message` (`string`) — tag ``json:"message"``: Message: The text content of the post At least one of `message` or `link` must be non-empty; omitting both causes a validation error.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The numeric ID of the Facebook Page to post to.
- `Published` (`*bool`) — tag ``json:"published,omitzero"``: Published: Set to true to publish immediately, false to save as draft or schedule.
- `Targeting` (`json.RawMessage`) — tag ``json:"targeting,omitzero"``: Targeting: Audience targeting specifications.
- `ScheduledPublishTime` (`*int64`) — tag ``json:"scheduled_publish_time,omitzero"``: ScheduledPublishTime: Unix timestamp for when the post should be published.

#### `type CreateVideoPostParams` (struct)

```go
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
```

CreateVideoPostParams holds input parameters for [Client.CreateVideoPost] (FACEBOOK_CREATE_VIDEO_POST).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Title of the video.
- `Video` (`json.RawMessage`) — tag ``json:"video,omitzero"``: Video: Local video file to upload with Facebook's resumable protocol.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page Must be a Facebook Page ID (not a personal profile ID); the authenticated token must have manage-level access.
- `FileURL` (`string`) — tag ``json:"file_url,omitzero"``: FileURL: URL of the video file to upload.
- `Published` (`*bool`) — tag ``json:"published,omitzero"``: Published: Whether to publish immediately.
- `Targeting` (`json.RawMessage`) — tag ``json:"targeting,omitzero"``: Targeting: Audience targeting specifications.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description of the video.
- `ScheduledPublishTime` (`*int64`) — tag ``json:"scheduled_publish_time,omitzero"``: ScheduledPublishTime: Unix timestamp to schedule the video post Requires `published=false`; must be a UTC Unix epoch at least ~10 minutes in the future.

#### `type DeleteCommentParams` (struct)

```go
type DeleteCommentParams struct {
	// PageID: ID of the Facebook Page that owns the comment.
	PageID string `json:"page_id,omitzero"`
	// CommentID: The ID of the comment to delete.
	CommentID string `json:"comment_id"`
}
```

DeleteCommentParams holds input parameters for [Client.DeleteComment] (FACEBOOK_DELETE_COMMENT).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the comment.
- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: The ID of the comment to delete.

#### `type DeleteMessengerPersonaParams` (struct)

```go
type DeleteMessengerPersonaParams struct {
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// PersonaID: ID of the Messenger persona to soft-delete from the selected Page.
	PersonaID string `json:"persona_id"`
}
```

DeleteMessengerPersonaParams holds input parameters for [Client.DeleteMessengerPersona] (FACEBOOK_DELETE_MESSENGER_PERSONA).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID, not me.
- `PersonaID` (`string`) — tag ``json:"persona_id"``: PersonaID: ID of the Messenger persona to soft-delete from the selected Page.

#### `type DeleteMessengerProfilePropertiesParams` (struct)

```go
type DeleteMessengerProfilePropertiesParams struct {
	// Fields: Array of Messenger Profile property names to delete.
	Fields []string `json:"fields"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}
```

DeleteMessengerProfilePropertiesParams holds input parameters for [Client.DeleteMessengerProfileProperties] (FACEBOOK_DELETE_MESSENGER_PROFILE_PROPERTIES).

**Campos:**

- `Fields` (`[]string`) — tag ``json:"fields"``: Fields: Array of Messenger Profile property names to delete.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.

#### `type DeletePageMessageTemplateParams` (struct)

```go
type DeletePageMessageTemplateParams struct {
	// Name: Required template name.
	Name string `json:"name"`
	// PageID: Managed Facebook Page ID, not a profile ID.
	PageID string `json:"page_id"`
	// TemplateID: Optional template ID limiting deletion to this template; name is still required.
	TemplateID string `json:"template_id,omitzero"`
}
```

DeletePageMessageTemplateParams holds input parameters for [Client.DeletePageMessageTemplate] (FACEBOOK_DELETE_PAGE_MESSAGE_TEMPLATE).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Required template name.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Managed Facebook Page ID, not a profile ID.
- `TemplateID` (`string`) — tag ``json:"template_id,omitzero"``: TemplateID: Optional template ID limiting deletion to this template; name is still required.

#### `type DeletePostParams` (struct)

```go
type DeletePostParams struct {
	// PageID: ID of the Facebook Page that owns the post.
	PageID string `json:"page_id,omitzero"`
	// PostID: The ID of the post to delete The token must have Page-level delete permissions for this post.
	PostID string `json:"post_id"`
}
```

DeletePostParams holds input parameters for [Client.DeletePost] (FACEBOOK_DELETE_POST).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the post.
- `PostID` (`string`) — tag ``json:"post_id"``: PostID: The ID of the post to delete The token must have Page-level delete permissions for this post.

#### `type ExtendMessengerThreadControlParams` (struct)

```go
type ExtendMessengerThreadControlParams struct {
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// Duration: Optional int64 duration in seconds to extend thread control, up to 7 days (604800 seconds).
	Duration *int64 `json:"duration,omitzero"`
	// Recipient: Recipient object containing the customer's PSID as id.
	Recipient json.RawMessage `json:"recipient"`
}
```

ExtendMessengerThreadControlParams holds input parameters for [Client.ExtendMessengerThreadControl] (FACEBOOK_EXTEND_MESSENGER_THREAD_CONTROL).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID, not me.
- `Duration` (`*int64`) — tag ``json:"duration,omitzero"``: Duration: Optional int64 duration in seconds to extend thread control, up to 7 days (604800 seconds).
- `Recipient` (`json.RawMessage`) — tag ``json:"recipient"``: Recipient: Recipient object containing the customer's PSID as id.

#### `type GenerateAdPreviewParams` (struct)

```go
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
```

GenerateAdPreviewParams holds input parameters for [Client.GenerateAdPreview] (FACEBOOK_GENERATE_AD_PREVIEW).

**Campos:**

- `Post` (`json.RawMessage`) — tag ``json:"post,omitzero"``: Post: Page post spec when creative contains only object_id set to a Page ID.
- `Width` (`*int64`) — tag ``json:"width,omitzero"``: Width: Iframe width in pixels, not the actual ad width; 280 recommended.
- `Height` (`*int64`) — tag ``json:"height,omitzero"``: Height: Iframe height in pixels, not the actual ad height; 280 recommended.
- `Creative` (`json.RawMessage`) — tag ``json:"creative"``: Creative: Required Meta AdCreative specification as a JSON object, not a JSON string.
- `EndDate` (`string`) — tag ``json:"end_date,omitzero"``: EndDate: End date-time for trip.* creative parameters.
- `AdFormat` (`string`) — tag ``json:"ad_format"``: AdFormat: Required placement format for the preview.
- `StartDate` (`string`) — tag ``json:"start_date,omitzero"``: StartDate: Start date-time for trip.* creative parameters.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Ad account ID as ASCII digits, with or without act_.
- `PlacePageID` (`string`) — tag ``json:"place_page_id,omitzero"``: PlacePageID: Place Page ID for a dynamic local ad preview.
- `CreativeFeature` (`string`) — tag ``json:"creative_feature,omitzero"``: CreativeFeature: Creative feature used while rendering.
- `ProductItemIDs` (`[]string`) — tag ``json:"product_item_ids,omitzero"``: ProductItemIDs: Product Item IDs for a dynamic preview.
- `DynamicAssetLabel` (`string`) — tag ``json:"dynamic_asset_label,omitzero"``: DynamicAssetLabel: Label selecting an asset customization variation.
- `DynamicCreativeSpec` (`json.RawMessage`) — tag ``json:"dynamic_creative_spec,omitzero"``: DynamicCreativeSpec: Dynamic creative specification for dynamic ads.
- `DynamicCustomization` (`json.RawMessage`) — tag ``json:"dynamic_customization,omitzero"``: DynamicCustomization: Multilingual dynamic ad customization.

#### `type GetAdAccountDeliveryEstimateParams` (struct)

```go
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
```

GetAdAccountDeliveryEstimateParams holds input parameters for [Client.GetAdAccountDeliveryEstimate] (FACEBOOK_GET_AD_ACCOUNT_DELIVERY_ESTIMATE).

**Campos:**

- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Ad account ID as digits or with the act_ prefix.
- `TargetingSpec` (`json.RawMessage`) — tag ``json:"targeting_spec"``: TargetingSpec: Required targeting object, e.g.
- `PromotedObject` (`json.RawMessage`) — tag ``json:"promoted_object,omitzero"``: PromotedObject: Promoted object in ad-set creation format, e.g.
- `OptimizationGoal` (`string`) — tag ``json:"optimization_goal"``: OptimizationGoal: Required optimization goal.

#### `type GetAdInsightsParams` (struct)

```go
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
```

GetAdInsightsParams holds input parameters for [Client.GetAdInsights] (FACEBOOK_GET_AD_INSIGHTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of insight rows requested for this page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Ads Insights fields to return in each row.
- `DatePreset` (`string`) — tag ``json:"date_preset,omitzero"``: DatePreset: Optional preset date window for the Ads Insights report.
- `AdvertisingObjectID` (`string`) — tag ``json:"advertising_object_id"``: AdvertisingObjectID: Ad account, campaign, ad set, or ad ID to report on.

#### `type GetAdSetDeliveryEstimateParams` (struct)

```go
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
```

GetAdSetDeliveryEstimateParams holds input parameters for [Client.GetAdSetDeliveryEstimate] (FACEBOOK_GET_AD_SET_DELIVERY_ESTIMATE).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional comma-separated delivery estimate fields, such as estimate_mau_lower_bound, estimate_mau_upper_bound, estimate_ready.
- `AdSetID` (`string`) — tag ``json:"ad_set_id"``: AdSetID: Numeric ad set ID, not an act_ ad account ID.
- `TargetingSpec` (`json.RawMessage`) — tag ``json:"targeting_spec,omitzero"``: TargetingSpec: Hypothetical targeting object override, e.g.
- `PromotedObject` (`json.RawMessage`) — tag ``json:"promoted_object,omitzero"``: PromotedObject: Hypothetical promoted object override in ad set creation format, e.g.
- `OptimizationGoal` (`string`) — tag ``json:"optimization_goal,omitzero"``: OptimizationGoal: Hypothetical optimization goal override.

#### `type GetCommentParams` (struct)

```go
type GetCommentParams struct {
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: ID of the Facebook Page that owns the comment.
	PageID string `json:"page_id,omitzero"`
	// CommentID: The ID of the comment to retrieve.
	CommentID string `json:"comment_id"`
}
```

GetCommentParams holds input parameters for [Client.GetComment] (FACEBOOK_GET_COMMENT).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return.
- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the comment.
- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: The ID of the comment to retrieve.

#### `type GetCommentsParams` (struct)

```go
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
```

GetCommentsParams holds input parameters for [Client.GetComments] (FACEBOOK_GET_COMMENTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from `paging.cursors.after` in a previous response.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of comments to return (max 100).
- `Order` (`string`) — tag ``json:"order,omitzero"``: Order: Order of comments: 'chronological' (oldest first) or 'reverse_chronological' (newest first, default).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor from `paging.cursors.before` in a previous response.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each comment.
- `Filter` (`string`) — tag ``json:"filter,omitzero"``: Filter: Filter comments by type: 'stream' returns all comments including replies in flat list (default), 'toplevel' returns only top-level...
- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the post or comment.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: The ID of the post or comment to get comments from.

#### `type GetConversationMessagesParams` (struct)

```go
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
```

GetConversationMessagesParams holds input parameters for [Client.GetConversationMessages] (FACEBOOK_GET_CONVERSATION_MESSAGES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from `paging.cursors.after` in a previous response.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of messages to return (max 25).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor from `paging.cursors.before` in a previous response.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each message.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page that owns the conversation.
- `ConversationID` (`string`) — tag ``json:"conversation_id"``: ConversationID: The ID of the conversation in the format 't_' followed by a numeric ID (e.g., 't_3638640842939952').

#### `type GetCurrentUserParams` (struct)

```go
type GetCurrentUserParams struct {
	// Fields: Comma-separated list of fields to return for the current user Fields are silently omitted or return null if the access token lacks the...
	Fields string `json:"fields,omitzero"`
}
```

GetCurrentUserParams holds input parameters for [Client.GetCurrentUser] (FACEBOOK_GET_CURRENT_USER).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for the current user Fields are silently omitted or return null if the access token lacks the...

#### `type GetGraphObjectParams` (struct)

```go
type GetGraphObjectParams struct {
	// Fields: Optional comma-separated Graph fields to return for this object type.
	Fields string `json:"fields,omitzero"`
	// ObjectID: Facebook Graph object ID, or me for the connected user.
	ObjectID string `json:"object_id"`
}
```

GetGraphObjectParams holds input parameters for [Client.GetGraphObject] (FACEBOOK_GET_GRAPH_OBJECT).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional comma-separated Graph fields to return for this object type.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Facebook Graph object ID, or me for the connected user.

#### `type GetGraphObjectsParams` (struct)

```go
type GetGraphObjectsParams struct {
	// Fields: Optional comma-separated Graph fields to return for every requested object type.
	Fields string `json:"fields,omitzero"`
	// ObjectIDs: Distinct Facebook Graph object IDs to read; use me for the connected user.
	ObjectIDs []string `json:"object_ids"`
}
```

GetGraphObjectsParams holds input parameters for [Client.GetGraphObjects] (FACEBOOK_GET_GRAPH_OBJECTS).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional comma-separated Graph fields to return for every requested object type.
- `ObjectIDs` (`[]string`) — tag ``json:"object_ids"``: ObjectIDs: Distinct Facebook Graph object IDs to read; use me for the connected user.

#### `type GetMessageDetailsParams` (struct)

```go
type GetMessageDetailsParams struct {
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: ID of the Facebook Page that owns the conversation this message is in.
	PageID string `json:"page_id,omitzero"`
	// MessageID: The ID of the message to retrieve details for.
	MessageID string `json:"message_id"`
}
```

GetMessageDetailsParams holds input parameters for [Client.GetMessageDetails] (FACEBOOK_GET_MESSAGE_DETAILS).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return.
- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the conversation this message is in.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: The ID of the message to retrieve details for.

#### `type GetMessengerCallPermissionsParams` (struct)

```go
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
```

GetMessengerCallPermissionsParams holds input parameters for [Client.GetMessengerCallPermissions] (FACEBOOK_GET_MESSENGER_CALL_PERMISSIONS).

**Campos:**

- `Psid` (`string`) — tag ``json:"psid"``: Psid: Required Page-scoped user ID for the person on this Page.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque next-page cursor, if returned.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Optional Graph page size.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque previous-page cursor, if returned.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional comma-separated Graph fields or expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.

#### `type GetMessengerCallSettingsParams` (struct)

```go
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
```

GetMessengerCallSettingsParams holds input parameters for [Client.GetMessengerCallSettings] (FACEBOOK_GET_MESSENGER_CALL_SETTINGS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque next-page cursor returned by Graph.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Optional Graph page size.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque previous-page cursor returned by Graph.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional comma-separated Graph fields or expansions, such as audio_enabled,video_enabled,icon_enabled,call_hours,call_routing.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.

#### `type GetMessengerPersonaParams` (struct)

```go
type GetMessengerPersonaParams struct {
	// Fields: Comma-separated Persona fields or Graph expansions.
	Fields string `json:"fields,omitzero"`
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// PersonaID: ID of the Messenger persona belonging to this Page.
	PersonaID string `json:"persona_id"`
}
```

GetMessengerPersonaParams holds input parameters for [Client.GetMessengerPersona] (FACEBOOK_GET_MESSENGER_PERSONA).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Persona fields or Graph expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID, not me.
- `PersonaID` (`string`) — tag ``json:"persona_id"``: PersonaID: ID of the Messenger persona belonging to this Page.

#### `type GetMessengerProfileParams` (struct)

```go
type GetMessengerProfileParams struct {
	// Fields: Required comma-separated Messenger Profile properties to retrieve:...
	Fields string `json:"fields"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}
```

GetMessengerProfileParams holds input parameters for [Client.GetMessengerProfile] (FACEBOOK_GET_MESSENGER_PROFILE).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields"``: Fields: Required comma-separated Messenger Profile properties to retrieve:...
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.

#### `type GetMessengerThreadOwnerParams` (struct)

```go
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
```

GetMessengerThreadOwnerParams holds input parameters for [Client.GetMessengerThreadOwner] (FACEBOOK_GET_MESSENGER_THREAD_OWNER).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque next-page cursor, if returned.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Optional Graph page size.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque previous-page cursor, if returned.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional comma-separated Graph fields or expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.
- `Recipient` (`string`) — tag ``json:"recipient"``: Recipient: Required numeric-string Page-scoped user ID (PSID) of the thread's recipient on this Page.

#### `type GetPageChatPluginParams` (struct)

```go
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
```

GetPageChatPluginParams holds input parameters for [Client.GetPageChatPlugin] (FACEBOOK_GET_PAGE_CHAT_PLUGIN).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from paging.cursors.after, if returned.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Optional Graph page size.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor from paging.cursors.before, if returned.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional Graph field selection.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit ID of a managed Facebook Page.

#### `type GetPageConfigurationParams` (struct)

```go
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
```

GetPageConfigurationParams holds input parameters for [Client.GetPageConfiguration] (FACEBOOK_GET_PAGE_CONFIGURATION).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque next-page cursor returned by Graph.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Optional Graph page size.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque previous-page cursor returned by Graph.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional comma-separated Graph fields or expansions, such as setting,value.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.

#### `type GetPageConversationsParams` (struct)

```go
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
```

GetPageConversationsParams holds input parameters for [Client.GetPageConversations] (FACEBOOK_GET_PAGE_CONVERSATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from `paging.cursors.after` in a previous response.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of conversations to return (max 25).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor from `paging.cursors.before` in a previous response.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated fields to return for each conversation.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page.

#### `type GetPageCustomUserSettingsParams` (struct)

```go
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
```

GetPageCustomUserSettingsParams holds input parameters for [Client.GetPageCustomUserSettings] (FACEBOOK_GET_PAGE_CUSTOM_USER_SETTINGS).

**Campos:**

- `Psid` (`string`) — tag ``json:"psid"``: Psid: Required recipient Page-scoped user ID (numeric string) for this Page.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque next-page cursor, if returned.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Optional Graph page size.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque previous-page cursor, if returned.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional comma-separated Graph fields or expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit ID of a managed Facebook Page.

#### `type GetPageDetailsParams` (struct)

```go
type GetPageDetailsParams struct {
	// Fields: Comma-separated list of fields to return for the Page.
	Fields string `json:"fields,omitzero"`
	// PageID: The unique numeric ID of the Facebook Page to get details for.
	PageID string `json:"page_id"`
}
```

GetPageDetailsParams holds input parameters for [Client.GetPageDetails] (FACEBOOK_GET_PAGE_DETAILS).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for the Page.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The unique numeric ID of the Facebook Page to get details for.

#### `type GetPageInsightsParams` (struct)

```go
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
```

GetPageInsightsParams holds input parameters for [Client.GetPageInsights] (FACEBOOK_GET_PAGE_INSIGHTS).

**Campos:**

- `Since` (`string`) — tag ``json:"since,omitzero"``: Since: Start of date range as Unix timestamp (e.g., '1704067200'), ISO 8601 datetime (e.g., '2024-10-01T00:00:00+0000', '2024-10-01'), or...
- `Until` (`string`) — tag ``json:"until,omitzero"``: Until: End of date range as Unix timestamp (e.g., '1704672000'), ISO 8601 datetime (e.g., '2025-01-29T05:12:31+0000', '2025-01-29'), or...
- `Period` (`string`) — tag ``json:"period,omitzero"``: Period: Period for the metrics: day, week, days_28, month, lifetime Using `lifetime` with bounded `since`/`until` ranges produces misleading or...
- `Metrics` (`string`) — tag ``json:"metrics,omitzero"``: Metrics: Comma-separated list of metrics to retrieve.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page Must be a numeric Page ID; page names, URLs, and personal profile IDs are invalid.

#### `type GetPageMessagingFeatureReviewParams` (struct)

```go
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
```

GetPageMessagingFeatureReviewParams holds input parameters for [Client.GetPageMessagingFeatureReview] (FACEBOOK_GET_PAGE_MESSAGING_FEATURE_REVIEW).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor for the next page, if returned.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum nodes per page; omit for Meta's default.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for the previous page, if returned.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated fields or Graph expansions, such as feature,status.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID, selected using FACEBOOK_LIST_MANAGED_PAGES.

#### `type GetPageMessagingOptimizationEligibilityParams` (struct)

```go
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
```

GetPageMessagingOptimizationEligibilityParams holds input parameters for [Client.GetPageMessagingOptimizationEligibility] (FACEBOOK_GET_PAGE_MESSAGING_OPTIMIZATION_ELIGIBILITY).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum nodes per page; omit for Meta's default.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated CTXOptimizationEligibility fields or Graph expansions, such as ctm.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID, selected using FACEBOOK_LIST_MANAGED_PAGES.

#### `type GetPagePhotosParams` (struct)

```go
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
```

GetPagePhotosParams holds input parameters for [Client.GetPagePhotos] (FACEBOOK_GET_PAGE_PHOTOS).

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Filter by photo type: uploaded, tagged.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of photos to return (max 100) Use paging cursors from the response to iterate through all available photos in large libraries;...
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of valid Photo fields to return.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The numeric ID of the Facebook Page (e.g., '678594635343968').

#### `type GetPagePostsParams` (struct)

```go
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
```

GetPagePostsParams holds input parameters for [Client.GetPagePosts] (FACEBOOK_GET_PAGE_POSTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of posts to return (max 100).
- `Since` (`string`) — tag ``json:"since,omitzero"``: Since: Filter posts updated after this time.
- `Until` (`string`) — tag ``json:"until,omitzero"``: Until: Filter posts updated before this time.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each post.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page.
- `RemovedDeprecatedFields` (`[]string`) — tag ``json:"removed_deprecated_fields,omitzero"``: RemovedDeprecatedFields: Internal field to track deprecated fields that were automatically removed.

#### `type GetPageProfilePictureParams` (struct)

```go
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
```

GetPageProfilePictureParams holds input parameters for [Client.GetPageProfilePicture] (FACEBOOK_GET_PAGE_PROFILE_PICTURE).

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Picture size preset.
- `Width` (`*int64`) — tag ``json:"width,omitzero"``: Width: Requested picture width in pixels.
- `Height` (`*int64`) — tag ``json:"height,omitzero"``: Height: Requested picture height in pixels.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Page ID, selected using FACEBOOK_LIST_MANAGED_PAGES.
- `Redirect` (`*bool`) — tag ``json:"redirect,omitzero"``: Redirect: Must be false: return JSON metadata, never redirect to image bytes.

#### `type GetPageRolesParams` (struct)

```go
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
```

GetPageRolesParams holds input parameters for [Client.GetPageRoles] (FACEBOOK_GET_PAGE_ROLES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor string for forward pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of roles to return per request.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor string for backward pagination.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page.

#### `type GetPageShopSetupStatusParams` (struct)

```go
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
```

GetPageShopSetupStatusParams holds input parameters for [Client.GetPageShopSetupStatus] (FACEBOOK_GET_PAGE_SHOP_SETUP_STATUS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque next-page cursor.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum nodes per page; omit for Meta's default.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque previous-page cursor.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated CommerceMerchantSettingsSetupStatus fields or Graph expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID, selected using FACEBOOK_LIST_MANAGED_PAGES.

#### `type GetPageTaggedPostsParams` (struct)

```go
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
```

GetPageTaggedPostsParams holds input parameters for [Client.GetPageTaggedPosts] (FACEBOOK_GET_PAGE_TAGGED_POSTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of posts to return (max 100).
- `Since` (`string`) — tag ``json:"since,omitzero"``: Since: Filter posts updated after this time.
- `Until` (`string`) — tag ``json:"until,omitzero"``: Until: Filter posts updated before this time.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each post.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page.

#### `type GetPageVideosParams` (struct)

```go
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
```

GetPageVideosParams holds input parameters for [Client.GetPageVideos] (FACEBOOK_GET_PAGE_VIDEOS).

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Filter by video type: uploaded, tagged.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of videos to return (max 100) Controls only the first batch; iterate through paging cursors (`paging.cursors.after`) until no...
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each video The `source` field returns time-limited URLs; download or process promptly...
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The numeric ID of the Facebook Page.

#### `type GetPostInsightsParams` (struct)

```go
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
```

GetPostInsightsParams holds input parameters for [Client.GetPostInsights] (FACEBOOK_GET_POST_INSIGHTS).

**Campos:**

- `Period` (`string`) — tag ``json:"period,omitzero"``: Period: Period for the metrics (only applicable for some metrics): lifetime Supports since/until parameters in UTC; convert from user timezone...
- `Metrics` (`string`) — tag ``json:"metrics,omitzero"``: Metrics: Comma-separated list of metrics to retrieve.
- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the post.
- `PostID` (`string`) — tag ``json:"post_id"``: PostID: The ID of the post to get insights for.

#### `type GetPostParams` (struct)

```go
type GetPostParams struct {
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: ID of the Facebook Page that owns the post.
	PageID string `json:"page_id,omitzero"`
	// PostID: The ID of the post to retrieve.
	PostID string `json:"post_id"`
}
```

GetPostParams holds input parameters for [Client.GetPost] (FACEBOOK_GET_POST).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return.
- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the post.
- `PostID` (`string`) — tag ``json:"post_id"``: PostID: The ID of the post to retrieve.

#### `type GetPostReactionsParams` (struct)

```go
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
```

GetPostReactionsParams holds input parameters for [Client.GetPostReactions] (FACEBOOK_GET_POST_REACTIONS).

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Filter by reaction type: LIKE, LOVE, WOW, HAHA, SAD, ANGRY, THANKFUL.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of reactions to return (max 100).
- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the post.
- `PostID` (`string`) — tag ``json:"post_id"``: PostID: The ID of the post to get reactions for.
- `Summary` (`*bool`) — tag ``json:"summary,omitzero"``: Summary: Include summary with total count per reaction type.

#### `type GetResumableUploadOffsetParams` (struct)

```go
type GetResumableUploadOffsetParams struct {
	// UploadSessionID: Entire opaque session ID returned by Start Resumable Upload, including upload: and any padding or signature.
	UploadSessionID string `json:"upload_session_id"`
}
```

GetResumableUploadOffsetParams holds input parameters for [Client.GetResumableUploadOffset] (FACEBOOK_GET_RESUMABLE_UPLOAD_OFFSET).

**Campos:**

- `UploadSessionID` (`string`) — tag ``json:"upload_session_id"``: UploadSessionID: Entire opaque session ID returned by Start Resumable Upload, including upload: and any padding or signature.

#### `type GetScheduledPostsParams` (struct)

```go
type GetScheduledPostsParams struct {
	// Limit: Number of posts to return (max 100).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to return for each post.
	Fields string `json:"fields,omitzero"`
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
}
```

GetScheduledPostsParams holds input parameters for [Client.GetScheduledPosts] (FACEBOOK_GET_SCHEDULED_POSTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of posts to return (max 100).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each post.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page.

#### `type GetUserPagesParams` (struct)

```go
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
```

GetUserPagesParams holds input parameters for [Client.GetUserPages] (FACEBOOK_GET_USER_PAGES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor string for pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of pages to return per request.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each page.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The ID of the user whose pages to retrieve.
- `ComposioExecutionMessage` (`string`) — tag ``json:"composio_execution_message,omitzero"``: ComposioExecutionMessage: Execution message from preprocessing.

#### `type LikePostOrCommentParams` (struct)

```go
type LikePostOrCommentParams struct {
	// Type: Reaction type: Currently only LIKE is supported via API.
	Type string `json:"type,omitzero"`
	// PageID: ID of the Facebook Page that owns the post or comment.
	PageID string `json:"page_id,omitzero"`
	// ObjectID: The ID of the post or comment to react to.
	ObjectID string `json:"object_id"`
}
```

LikePostOrCommentParams holds input parameters for [Client.LikePostOrComment] (FACEBOOK_LIKE_POST_OR_COMMENT).

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Reaction type: Currently only LIKE is supported via API.
- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the post or comment.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: The ID of the post or comment to react to.

#### `type ListAdAccountCampaignsParams` (struct)

```go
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
```

ListAdAccountCampaignsParams holds input parameters for [Client.ListAdAccountCampaigns] (FACEBOOK_LIST_AD_ACCOUNT_CAMPAIGNS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of campaigns to request.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Campaign fields to return.
- `TimeRange` (`json.RawMessage`) — tag ``json:"time_range,omitzero"``: TimeRange: Date range used to aggregate insights metrics.
- `DatePreset` (`string`) — tag ``json:"date_preset,omitzero"``: DatePreset: Predefined date range used to aggregate insights metrics.
- `IsCompleted` (`*bool`) — tag ``json:"is_completed,omitzero"``: IsCompleted: Whether to return completed campaigns.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric Facebook ad account ID, with or without the 'act_' prefix.
- `EffectiveStatus` (`[]string`) — tag ``json:"effective_status,omitzero"``: EffectiveStatus: Effective campaign statuses to include.

#### `type ListAdAccountsParams` (struct)

```go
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
```

ListAdAccountsParams holds input parameters for [Client.ListAdAccounts] (FACEBOOK_LIST_AD_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of ad accounts to return per request (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each ad account.

#### `type ListAdsParams` (struct)

```go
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
```

ListAdsParams holds input parameters for [Client.ListAds] (FACEBOOK_LIST_ADS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of ads to request in one page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of Ad fields to return.
- `ParentID` (`string`) — tag ``json:"parent_id"``: ParentID: Advertising parent ID; ad account IDs use the act_ prefix.

#### `type ListAlbumPhotosParams` (struct)

```go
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
```

ListAlbumPhotosParams holds input parameters for [Client.ListAlbumPhotos] (FACEBOOK_LIST_ALBUM_PHOTOS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque paging.cursors.after value.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum photos per response page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque paging.cursors.before value.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph Photo fields and expansions to return, comma-separated.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Page ID used to obtain its Page access token.
- `AlbumID` (`string`) — tag ``json:"album_id"``: AlbumID: ID of an existing album belonging to this Page.

#### `type ListAssignedAdAccountsParams` (struct)

```go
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
```

ListAssignedAdAccountsParams holds input parameters for [Client.ListAssignedAdAccounts] (FACEBOOK_LIST_ASSIGNED_AD_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for forward pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of ad accounts to return in this page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each assigned ad account.
- `BusinessUserID` (`string`) — tag ``json:"business_user_id"``: BusinessUserID: The ID of the business-scoped user whose assigned ad accounts to retrieve.

#### `type ListBusinessAdAccountsParams` (struct)

```go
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
```

ListBusinessAdAccountsParams holds input parameters for [Client.ListBusinessAdAccounts] (FACEBOOK_LIST_BUSINESS_AD_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Forward-pagination cursor from paging.cursors.after in a previous response.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of ad accounts to return (1-100).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated AdAccount fields to return.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Facebook Business ID whose client ad accounts should be listed.
- `SearchQuery` (`string`) — tag ``json:"search_query,omitzero"``: SearchQuery: Search text used to filter the client ad accounts.

#### `type ListBusinessesParams` (struct)

```go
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
```

ListBusinessesParams holds input parameters for [Client.ListBusinesses] (FACEBOOK_LIST_BUSINESSES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque continuation cursor returned by a previous call.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum businesses to return in one page (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Business fields to return.

#### `type ListClientPagesParams` (struct)

```go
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
```

ListClientPagesParams holds input parameters for [Client.ListClientPages] (FACEBOOK_LIST_CLIENT_PAGES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque continuation cursor returned by a previous call.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum client Pages to request in one page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Page fields to return.
- `Summary` (`string`) — tag ``json:"summary,omitzero"``: Summary: Set to total_count to have Facebook return summary.total_count.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Business Manager business ID whose client Pages to list.

#### `type ListGlobalBrandChildPagesParams` (struct)

```go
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
```

ListGlobalBrandChildPagesParams holds input parameters for [Client.ListGlobalBrandChildPages] (FACEBOOK_LIST_GLOBAL_BRAND_CHILD_PAGES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Requested number of Pages per result page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Page fields or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit ID of a managed Facebook Page.

#### `type ListManagedPagesParams` (struct)

```go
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
```

ListManagedPagesParams holds input parameters for [Client.ListManagedPages] (FACEBOOK_LIST_MANAGED_PAGES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor string for forward pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of pages to retrieve per request.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor string for backward pagination.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each managed page.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The ID of the user whose managed pages to retrieve.

#### `type ListMessengerLeadFormsParams` (struct)

```go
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
```

ListMessengerLeadFormsParams holds input parameters for [Client.ListMessengerLeadForms] (FACEBOOK_LIST_MESSENGER_LEAD_FORMS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque next-page cursor returned by Graph.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Optional Graph page size.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque previous-page cursor returned by Graph.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional comma-separated Graph fields or expansions, such as id,privacy_url,first_step_id.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.

#### `type ListMessengerPersonasParams` (struct)

```go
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
```

ListMessengerPersonasParams holds input parameters for [Client.ListMessengerPersonas] (FACEBOOK_LIST_MESSENGER_PERSONAS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Optional Graph page size.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional comma-separated Persona fields or Graph expansions, such as id,name,profile_picture_url.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.

#### `type ListObjectAttachmentsParams` (struct)

```go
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
```

ListObjectAttachmentsParams holds input parameters for [Client.ListObjectAttachments] (FACEBOOK_LIST_OBJECT_ATTACHMENTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum attachments to return (1-100).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated attachment fields to return.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Facebook Graph object ID, typically a composite Page post ID.

#### `type ListObjectLikesParams` (struct)

```go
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
```

ListObjectLikesParams holds input parameters for [Client.ListObjectLikes] (FACEBOOK_LIST_OBJECT_LIKES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque after cursor.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Requested page size.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque before cursor.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated fields or Graph expansions on returned User/Page nodes; availability depends on permissions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Page ID used to resolve a Page access token.
- `Summary` (`*bool`) — tag ``json:"summary,omitzero"``: Summary: Request summary.total_count, an approximate count subject to privacy filtering.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Graph object ID: numeric or underscore-separated numeric segments, including compound comment IDs.

#### `type ListOwnedAdAccountsParams` (struct)

```go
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
```

ListOwnedAdAccountsParams holds input parameters for [Client.ListOwnedAdAccounts] (FACEBOOK_LIST_OWNED_AD_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque continuation cursor returned by a previous call.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum ad accounts to request in one page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated ad account fields to return.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Business Manager business ID whose owned ad accounts to list.
- `SearchQuery` (`string`) — tag ``json:"search_query,omitzero"``: SearchQuery: Meta account search query used to filter the results.
- `IncludeSharedAdAccounts` (`*bool`) — tag ``json:"include_shared_ad_accounts,omitzero"``: IncludeSharedAdAccounts: Whether to include shared ad accounts where Meta supports it.

#### `type ListOwnedPagesParams` (struct)

```go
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
```

ListOwnedPagesParams holds input parameters for [Client.ListOwnedPages] (FACEBOOK_LIST_OWNED_PAGES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of Pages to return per request (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Page fields to return.
- `Summary` (`string`) — tag ``json:"summary,omitzero"``: Summary: Set to 'total_count' to include the total number of owned Pages in summary.total_count.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The Business Manager business ID whose owned Pages to list.

#### `type ListPageAdsPostsParams` (struct)

```go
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
```

ListPageAdsPostsParams holds input parameters for [Client.ListPageAdsPosts] (FACEBOOK_LIST_PAGE_ADS_POSTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Forward cursor returned as next_cursor by a previous call.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of ad-created Page posts to return (1-100).
- `Since` (`string`) — tag ``json:"since,omitzero"``: Since: Lower time boundary accepted by the Graph API, such as a Unix timestamp.
- `Until` (`string`) — tag ``json:"until,omitzero"``: Until: Upper time boundary accepted by the Graph API, such as a Unix timestamp.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Backward cursor from paging.cursors.before in a previous response.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Page post fields to return.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of a Facebook Page managed by the connected account.
- `ExcludeDynamicAds` (`*bool`) — tag ``json:"exclude_dynamic_ads,omitzero"``: ExcludeDynamicAds: Whether to exclude posts created for dynamic ads.
- `IncludeInlineCreate` (`*bool`) — tag ``json:"include_inline_create,omitzero"``: IncludeInlineCreate: Whether to include posts created inline during ad creation.

#### `type ListPageAgenciesParams` (struct)

```go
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
```

ListPageAgenciesParams holds input parameters for [Client.ListPageAgencies] (FACEBOOK_LIST_PAGE_AGENCIES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum businesses per page; Meta may return fewer.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Business fields and agency access fields, or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.

#### `type ListPageAlbumsParams` (struct)

```go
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
```

ListPageAlbumsParams holds input parameters for [Client.ListPageAlbums] (FACEBOOK_LIST_PAGE_ALBUMS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque continuation cursor returned by a previous call.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of albums to request in this page (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Provider cursor from paging.cursors.before for a previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Album fields to return.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of a Facebook Page managed by the connected account.

#### `type ListPageAssignedUsersParams` (struct)

```go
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
```

ListPageAssignedUsersParams holds input parameters for [Client.ListPageAssignedUsers] (FACEBOOK_LIST_PAGE_ASSIGNED_USERS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum users per page (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated AssignedUser fields or Graph field expansions, such as id,name,tasks,permitted_tasks.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Page ID.
- `Summary` (`string`) — tag ``json:"summary,omitzero"``: Summary: Summary fields to request, such as total_count.
- `Business` (`string`) — tag ``json:"business"``: Business: Required numeric ID of the business associated with this Page.

#### `type ListPageAuthoredPostsParams` (struct)

```go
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
```

ListPageAuthoredPostsParams holds input parameters for [Client.ListPageAuthoredPosts] (FACEBOOK_LIST_PAGE_AUTHORED_POSTS).

**Campos:**

- `Q` (`string`) — tag ``json:"q,omitzero"``: Q: Text to search for in Page-authored posts.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque continuation cursor returned by a previous call.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum Page-authored posts to request in one page (1-100).
- `Since` (`string`) — tag ``json:"since,omitzero"``: Since: Lower post-time boundary as a Unix timestamp or ISO 8601 datetime.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Provider cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated post fields to return.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of a Facebook Page managed by the connected account.
- `ShowExpired` (`*bool`) — tag ``json:"show_expired,omitzero"``: ShowExpired: Whether to include expired Page-authored posts.
- `IncludeHidden` (`*bool`) — tag ``json:"include_hidden,omitzero"``: IncludeHidden: Whether to include Page-authored posts that are hidden.
- `LocationFilter` (`string`) — tag ``json:"location_filter,omitzero"``: LocationFilter: Set to LOCATION to return posts associated with a location.

#### `type ListPageBlockedUsersParams` (struct)

```go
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
```

ListPageBlockedUsersParams holds input parameters for [Client.ListPageBlockedUsers] (FACEBOOK_LIST_PAGE_BLOCKED_USERS).

**Campos:**

- `Uid` (`*int64`) — tag ``json:"uid,omitzero"``: Uid: ID of a person blocked from the Page to filter by.
- `User` (`*int64`) — tag ``json:"user,omitzero"``: User: Person blocked from the Page to filter by.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum profiles per page (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional comma-separated Profile fields or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit ID of a managed Facebook Page.

#### `type ListPageCallToActionsParams` (struct)

```go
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
```

ListPageCallToActionsParams holds input parameters for [Client.ListPageCallToActions] (FACEBOOK_LIST_PAGE_CALL_TO_ACTIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum results per page; Meta may return fewer.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated PageCallToAction fields or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Facebook Page ID, not a User ID.

#### `type ListPageCanvasElementsParams` (struct)

```go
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
```

ListPageCanvasElementsParams holds input parameters for [Client.ListPageCanvasElements] (FACEBOOK_LIST_PAGE_CANVAS_ELEMENTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Requested number of elements per page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated CanvasBodyElement fields or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit ID of a managed Facebook Page.

#### `type ListPageCanvasesParams` (struct)

```go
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
```

ListPageCanvasesParams holds input parameters for [Client.ListPageCanvases] (FACEBOOK_LIST_PAGE_CANVASES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum results per page; Meta may return fewer.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Canvas fields or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.
- `IsHidden` (`*bool`) — tag ``json:"is_hidden,omitzero"``: IsHidden: Filter hidden (true) or non-hidden (false) Instant Experiences.
- `IsPublished` (`*bool`) — tag ``json:"is_published,omitzero"``: IsPublished: Filter published (true) or unpublished (false) Instant Experiences.

#### `type ListPageCrosspostPagesParams` (struct)

```go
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
```

ListPageCrosspostPagesParams holds input parameters for [Client.ListPageCrosspostPages] (FACEBOOK_LIST_PAGE_CROSSPOST_PAGES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum results per page; Meta may return fewer.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Page fields or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit ID of a managed Facebook Page.

#### `type ListPageCustomLabelsParams` (struct)

```go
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
```

ListPageCustomLabelsParams holds input parameters for [Client.ListPageCustomLabels] (FACEBOOK_LIST_PAGE_CUSTOM_LABELS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Requested number of labels per page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated PageUserMessageThreadLabel fields or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit ID of a managed Facebook Page.

#### `type ListPageEventsParams` (struct)

```go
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
```

ListPageEventsParams holds input parameters for [Client.ListPageEvents] (FACEBOOK_LIST_PAGE_EVENTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque continuation cursor returned by a previous call.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum events to request in one page (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Provider cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated event fields to return.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of a Facebook Page managed by the connected account.
- `TimeFilter` (`string`) — tag ``json:"time_filter,omitzero"``: TimeFilter: Return only past or upcoming events.

#### `type ListPageImageCopyrightsParams` (struct)

```go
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
```

ListPageImageCopyrightsParams holds input parameters for [Client.ListPageImageCopyrights] (FACEBOOK_LIST_PAGE_IMAGE_COPYRIGHTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Requested number of copyrights per page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated ImageCopyright fields or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit ID of a managed Facebook Page.

#### `type ListPageLeadgenFormsParams` (struct)

```go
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
```

ListPageLeadgenFormsParams holds input parameters for [Client.ListPageLeadgenForms] (FACEBOOK_LIST_PAGE_LEADGEN_FORMS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque continuation cursor returned by a previous call.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of lead forms to return on this page (1-100).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated LeadgenForm metadata fields to return: id, name, status, locale, created_time, leads_count, page_id, and privacy_policy_url.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of a Facebook Page managed by the connected account.

#### `type ListPageLikedPagesParams` (struct)

```go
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
```

ListPageLikedPagesParams holds input parameters for [Client.ListPageLikedPages] (FACEBOOK_LIST_PAGE_LIKED_PAGES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from paging.cursors.after.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Requested page size; Graph may return fewer Pages.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor from paging.cursors.before.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Page fields or Graph field expansions; restricted fields may need additional permissions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.
- `TargetID` (`string`) — tag ``json:"target_id,omitzero"``: TargetID: Optional numeric Page ID to filter the liked Pages (target_id).

#### `type ListPageLocationsParams` (struct)

```go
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
```

ListPageLocationsParams holds input parameters for [Client.ListPageLocations] (FACEBOOK_LIST_PAGE_LOCATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Requested number of location Pages per result page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Page fields or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit ID of a managed parent Facebook Page.

#### `type ListPageMediaFingerprintsParams` (struct)

```go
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
```

ListPageMediaFingerprintsParams holds input parameters for [Client.ListPageMediaFingerprints] (FACEBOOK_LIST_PAGE_MEDIA_FINGERPRINTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Requested number of fingerprints per page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated MediaFingerprint fields or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit ID of a managed Facebook Page.
- `UniversalContentID` (`string`) — tag ``json:"universal_content_id,omitzero"``: UniversalContentID: Filter by the custom ID set by the fingerprint owner.

#### `type ListPageMessageTemplatesParams` (struct)

```go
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
```

ListPageMessageTemplatesParams holds input parameters for [Client.ListPageMessageTemplates] (FACEBOOK_LIST_PAGE_MESSAGE_TEMPLATES).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Filter by template name.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Next-page cursor from paging.cursors.after.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum templates per response page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Previous-page cursor from paging.cursors.before.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated MessengerBusinessTemplate fields or Graph field expansions.
- `Status` (`[]string`) — tag ``json:"status,omitzero"``: Status: Filter by template review statuses.
- `Content` (`string`) — tag ``json:"content,omitzero"``: Content: Filter by template content.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Page ID, selected using FACEBOOK_LIST_MANAGED_PAGES.
- `Category` (`[]string`) — tag ``json:"category,omitzero"``: Category: Filter by template categories; only UTILITY is supported.
- `Language` (`[]string`) — tag ``json:"language,omitzero"``: Language: Filter by template language codes, for example en_US.
- `NameOrContent` (`string`) — tag ``json:"name_or_content,omitzero"``: NameOrContent: Match templates by name or content.

#### `type ListPageProductCatalogsParams` (struct)

```go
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
```

ListPageProductCatalogsParams holds input parameters for [Client.ListPageProductCatalogs] (FACEBOOK_LIST_PAGE_PRODUCT_CATALOGS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Requested page size; Meta may return fewer.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated ProductCatalog fields or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.

#### `type ListPageRecommendationsParams` (struct)

```go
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
```

ListPageRecommendationsParams holds input parameters for [Client.ListPageRecommendations] (FACEBOOK_LIST_PAGE_RECOMMENDATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque paging.cursors.after value from a prior result.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Requested page size; Graph may return fewer items.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque paging.cursors.before value from a prior result.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Recommendation fields or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Page ID.

#### `type ListPageReelsParams` (struct)

```go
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
```

ListPageReelsParams holds input parameters for [Client.ListPageReels] (FACEBOOK_LIST_PAGE_REELS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque continuation cursor returned by a previous call.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Optional maximum number of Reels to request in this page.
- `Since` (`string`) — tag ``json:"since,omitzero"``: Since: Optional lower time boundary accepted by Facebook, such as a Unix timestamp.
- `Until` (`string`) — tag ``json:"until,omitzero"``: Until: Optional upper time boundary accepted by Facebook, such as a Unix timestamp.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Provider cursor from paging.cursors.before for a previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional comma-separated AdVideo fields to return for each Reel.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of a Facebook Page managed by the connected account.

#### `type ListPageStoriesParams` (struct)

```go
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
```

ListPageStoriesParams holds input parameters for [Client.ListPageStories] (FACEBOOK_LIST_PAGE_STORIES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Forward cursor from paging.cursors.after.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Number of stories to return.
- `Since` (`string`) — tag ``json:"since,omitzero"``: Since: Start of the story creation range as an ISO 8601 datetime, Unix timestamp, or strtotime-compatible value.
- `Until` (`string`) — tag ``json:"until,omitzero"``: Until: End of the story creation range as an ISO 8601 datetime, Unix timestamp, or strtotime-compatible value.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Backward cursor from paging.cursors.before.
- `Fields` (`[]string`) — tag ``json:"fields,omitzero"``: Fields: Story fields to return.
- `Status` (`[]string`) — tag ``json:"status,omitzero"``: Status: Story publication statuses to include.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of a Facebook Page managed by the connected account.

#### `type ListPageSubscribedAppsParams` (struct)

```go
type ListPageSubscribedAppsParams struct {
	// After: Opaque continuation cursor returned by a previous call.
	After string `json:"after,omitzero"`
	// Fields: Comma-separated application fields to return.
	Fields string `json:"fields,omitzero"`
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
}
```

ListPageSubscribedAppsParams holds input parameters for [Client.ListPageSubscribedApps] (FACEBOOK_LIST_PAGE_SUBSCRIBED_APPS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque continuation cursor returned by a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated application fields to return.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of a Facebook Page managed by the connected account.

#### `type ListPageTabsParams` (struct)

```go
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
```

ListPageTabsParams holds input parameters for [Client.ListPageTabs] (FACEBOOK_LIST_PAGE_TABS).

**Campos:**

- `Tab` (`[]string`) — tag ``json:"tab,omitzero"``: Tab: Optional list of tab identifiers to filter by.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Requested page size; Meta may return fewer.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated Tab fields or Graph field expansions.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.

#### `type ListPageVideoPlaylistsParams` (struct)

```go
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
```

ListPageVideoPlaylistsParams holds input parameters for [Client.ListPageVideoPlaylists] (FACEBOOK_LIST_PAGE_VIDEO_PLAYLISTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum results per page; Meta may return fewer.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated VideoList fields or Graph expansions: id, title, description, creation_time, last_modified, owner, season_number,...
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.

#### `type ListPageVisitorPostsParams` (struct)

```go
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
```

ListPageVisitorPostsParams holds input parameters for [Client.ListPageVisitorPosts] (FACEBOOK_LIST_PAGE_VISITOR_POSTS).

**Campos:**

- `With` (`string`) — tag ``json:"with,omitzero"``: With: Filter posts to those associated with a location.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of visitor posts to return (positive int64).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated fields to return for each visitor post.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: ASCII numeric ID of the managed Facebook Page to read.
- `ShowExpired` (`*bool`) — tag ``json:"show_expired,omitzero"``: ShowExpired: Whether to include expired posts.
- `IncludeHidden` (`*bool`) — tag ``json:"include_hidden,omitzero"``: IncludeHidden: Whether to include hidden posts.

#### `type ListPagesInput` (struct)

```go
type ListPagesInput struct {
	// UserID is the Facebook user ID whose managed Pages are listed (defaults to "me").
	UserID string
	// Fields is an optional comma-separated list of Graph fields to request.
	Fields string
	// Limit is the maximum number of Pages to request per upstream page.
	Limit int64
	// After is an optional cursor from a previous [ListPagesResult.NextCursor].
	After string
	// MaxPages bounds the number of cursor pages fetched (defaults to 10).
	MaxPages int
	// MaxItems stops fetching additional cursor pages once at least MaxItems
	// Pages have been collected, without discarding Pages already returned in
	// the last fetched page so NextCursor never skips unread Pages.
	MaxItems int
}
```

ListPagesInput configures [Client.ListPages].

**Campos:**

- `UserID` (`string`): UserID is the Facebook user ID whose managed Pages are listed (defaults to "me").
- `Fields` (`string`): Fields is an optional comma-separated list of Graph fields to request.
- `Limit` (`int64`): Limit is the maximum number of Pages to request per upstream page.
- `After` (`string`): After is an optional cursor from a previous [ListPagesResult.NextCursor].
- `MaxPages` (`int`): MaxPages bounds the number of cursor pages fetched (defaults to 10).
- `MaxItems` (`int`): MaxItems stops fetching additional cursor pages once at least MaxItems

#### `type ListPagesResult` (struct)

```go
type ListPagesResult struct {
	// Pages lists the managed Facebook Pages collected across fetched pages.
	Pages []ManagedPage
	// NextCursor is the pagination cursor for fetching more Pages, if available.
	NextCursor string
	// LogID is the Composio execution log identifier from the last request.
	LogID string
	// LogIDs lists every non-empty Composio execution log identifier from each
	// fetched page in execution order.
	LogIDs []string
	// Raw holds the raw JSON payload from the last request. It may contain
	// Page access tokens returned by Meta; handle it as sensitive data.
	Raw json.RawMessage
	// PageRaw holds the raw JSON payload of every fetched page in order. Each
	// entry may contain Page access tokens returned by Meta; handle as sensitive.
	PageRaw []json.RawMessage
}
```

ListPagesResult holds the Pages collected by [Client.ListPages].

Raw and PageRaw contain the raw JSON responses from
FACEBOOK_LIST_MANAGED_PAGES and may include Page access tokens returned by
Meta; never log Raw or PageRaw directly.

**Campos:**

- `Pages` (`[]ManagedPage`): Pages lists the managed Facebook Pages collected across fetched pages.
- `NextCursor` (`string`): NextCursor is the pagination cursor for fetching more Pages, if available.
- `LogID` (`string`): LogID is the Composio execution log identifier from the last request.
- `LogIDs` (`[]string`): LogIDs lists every non-empty Composio execution log identifier from each
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload from the last request. It may contain
- `PageRaw` (`[]json.RawMessage`): PageRaw holds the raw JSON payload of every fetched page in order. Each

**Métodos:**

```go
func (r ListPagesResult) GoString() string
```

- **Retornos:** `string`

GoString returns the same safe summary as [ListPagesResult.String] so %#v
never prints Raw or any Page access token.

```go
func (r ListPagesResult) String() string
```

- **Retornos:** `string`

String returns a safe summary of the listing without exposing Raw or any
Page access token.

#### `type ListPermissionsParams` (struct)

```go
type ListPermissionsParams struct {
	// Status: Permission status to filter.
	Status string `json:"status,omitzero"`
	// Permission: Permission name to filter, such as email or business_management.
	Permission string `json:"permission,omitzero"`
}
```

ListPermissionsParams holds input parameters for [Client.ListPermissions] (FACEBOOK_LIST_PERMISSIONS).

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Permission status to filter.
- `Permission` (`string`) — tag ``json:"permission,omitzero"``: Permission: Permission name to filter, such as email or business_management.

#### `type ListPublishedPagePostsParams` (struct)

```go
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
```

ListPublishedPagePostsParams holds input parameters for [Client.ListPublishedPagePosts] (FACEBOOK_LIST_PUBLISHED_PAGE_POSTS).

**Campos:**

- `With` (`string`) — tag ``json:"with,omitzero"``: With: Filter published posts to those associated with a location.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of published posts to return (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated fields to return for each published Page post.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: ASCII numeric ID of a Facebook Page managed by the connected account.
- `ShowExpired` (`*bool`) — tag ``json:"show_expired,omitzero"``: ShowExpired: Whether to include expired published Page posts.
- `IncludeHidden` (`*bool`) — tag ``json:"include_hidden,omitzero"``: IncludeHidden: Whether to include hidden published Page posts.

#### `type ListVideoCaptionsParams` (struct)

```go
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
```

ListVideoCaptionsParams holds input parameters for [Client.ListVideoCaptions] (FACEBOOK_LIST_VIDEO_CAPTIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum caption tracks to return (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated VideoCaption fields to return.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of the Facebook Page that owns the video.
- `VideoID` (`string`) — tag ``json:"video_id"``: VideoID: Numeric ID of the Facebook Page video whose caption tracks to list.

#### `type ListVideoTagsParams` (struct)

```go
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
```

ListVideoTagsParams holds input parameters for [Client.ListVideoTags] (FACEBOOK_LIST_VIDEO_TAGS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque continuation cursor returned by a previous call.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum tags to request in one page (1-100).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated TaggableSubject fields to return: id and name.
- `VideoID` (`string`) — tag ``json:"video_id"``: VideoID: Facebook video ID whose tags should be listed.

#### `type ListVideoThumbnailsParams` (struct)

```go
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
```

ListVideoThumbnailsParams holds input parameters for [Client.ListVideoThumbnails] (FACEBOOK_LIST_VIDEO_THUMBNAILS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque continuation cursor returned by a previous call.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum thumbnails to request in one page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated thumbnail fields to return.
- `VideoID` (`string`) — tag ``json:"video_id"``: VideoID: Facebook video ID.

#### `type ManagedPage` (struct)

```go
type ManagedPage struct {
	// ID is the numeric Facebook Page identifier.
	ID string
	// Name is the public Page display name.
	Name string
	// Category is the Page primary category when returned.
	Category string
	// Tasks lists the Page roles or tasks granted to the connected account.
	Tasks []string
}
```

ManagedPage describes a Facebook Page returned by [Client.ListPages].

For security, ManagedPage intentionally omits any Page access token returned
by Meta. Callers that need the raw upstream payload should inspect
[ListPagesResult.Raw] with care and never log it.

**Campos:**

- `ID` (`string`): ID is the numeric Facebook Page identifier.
- `Name` (`string`): Name is the public Page display name.
- `Category` (`string`): Category is the Page primary category when returned.
- `Tasks` (`[]string`): Tasks lists the Page roles or tasks granted to the connected account.

**Métodos:**

```go
func (p ManagedPage) GoString() string
```

- **Retornos:** `string`

GoString returns the same safe summary as [ManagedPage.String] so %#v never
leaks sensitive fields.

```go
func (p ManagedPage) String() string
```

- **Retornos:** `string`

String returns a safe single-line summary of the Page without secrets.

#### `type MarkMessageSeenParams` (struct)

```go
type MarkMessageSeenParams struct {
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
	// RecipientID: The ID of the user whose message to mark as seen.
	RecipientID string `json:"recipient_id"`
}
```

MarkMessageSeenParams holds input parameters for [Client.MarkMessageSeen] (FACEBOOK_MARK_MESSAGE_SEEN).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: The ID of the user whose message to mark as seen.

#### `type MetricSeries` (struct)

```go
type MetricSeries struct {
	// Name is the Meta metric name (for example, "page_follows").
	Name string `json:"name"`
	// Period is the aggregation period (for example, "day" or "lifetime").
	Period string `json:"period"`
	// Title is the human-readable metric title when returned.
	Title string `json:"title"`
	// Description is the metric description when returned.
	Description string `json:"description"`
	// Values holds the time-series points for this metric.
	Values []MetricValue `json:"values"`
}
```

MetricSeries describes a single Facebook Insights metric series.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the Meta metric name (for example, "page_follows").
- `Period` (`string`) — tag ``json:"period"``: Period is the aggregation period (for example, "day" or "lifetime").
- `Title` (`string`) — tag ``json:"title"``: Title is the human-readable metric title when returned.
- `Description` (`string`) — tag ``json:"description"``: Description is the metric description when returned.
- `Values` (`[]MetricValue`) — tag ``json:"values"``: Values holds the time-series points for this metric.

#### `type MetricValue` (struct)

```go
type MetricValue struct {
	// Value is the raw JSON metric value (number or breakdown object).
	Value json.RawMessage `json:"value"`
	// EndTime is the ISO 8601 end timestamp for the measurement window.
	EndTime string `json:"end_time"`
}
```

MetricValue holds one data point within a [MetricSeries].

**Campos:**

- `Value` (`json.RawMessage`) — tag ``json:"value"``: Value is the raw JSON metric value (number or breakdown object).
- `EndTime` (`string`) — tag ``json:"end_time"``: EndTime is the ISO 8601 end timestamp for the measurement window.

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a Facebook [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every Facebook tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every Facebook
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio Facebook toolkit version
(default [DefaultVersion]).

#### `type PageMetricsSummaryInput` (struct)

```go
type PageMetricsSummaryInput struct {
	// PageID is the numeric Facebook Page ID (required).
	PageID string
	// Metrics is a comma-separated list of Page insight metric names.
	Metrics string
	// Period is the Page insight aggregation period (for example, "day" or "week").
	Period string
	// Since is the optional start of the date range (Unix timestamp or ISO 8601).
	Since string
	// Until is the optional end of the date range (Unix timestamp or ISO 8601).
	Until string
	// PostIDs lists optional post IDs to fetch per-post insights for.
	PostIDs []string
	// PostMetrics is an optional comma-separated list of post insight metrics.
	PostMetrics string
	// PostPeriod is an optional aggregation period for post insights.
	PostPeriod string
}
```

PageMetricsSummaryInput configures [Client.PageMetricsSummary].

**Campos:**

- `PageID` (`string`): PageID is the numeric Facebook Page ID (required).
- `Metrics` (`string`): Metrics is a comma-separated list of Page insight metric names.
- `Period` (`string`): Period is the Page insight aggregation period (for example, "day" or "week").
- `Since` (`string`): Since is the optional start of the date range (Unix timestamp or ISO 8601).
- `Until` (`string`): Until is the optional end of the date range (Unix timestamp or ISO 8601).
- `PostIDs` (`[]string`): PostIDs lists optional post IDs to fetch per-post insights for.
- `PostMetrics` (`string`): PostMetrics is an optional comma-separated list of post insight metrics.
- `PostPeriod` (`string`): PostPeriod is an optional aggregation period for post insights.

#### `type PageMetricsSummaryResult` (struct)

```go
type PageMetricsSummaryResult struct {
	// PageMetrics holds the decoded Page-level metric series.
	PageMetrics []MetricSeries
	// PostMetrics maps each requested post ID to its decoded metric series.
	PostMetrics map[string][]MetricSeries
	// PageRaw holds the raw JSON payload returned by FACEBOOK_GET_PAGE_INSIGHTS.
	PageRaw json.RawMessage
	// PostRaw maps each requested post ID to the raw JSON payload returned by
	// FACEBOOK_GET_POST_INSIGHTS (including a post that failed).
	PostRaw map[string]json.RawMessage
	// FailedPostID is set when fetching or decoding insights for a specific
	// post fails partway through; earlier metrics remain populated.
	FailedPostID string
	// LogID is the Composio execution log identifier from the last request.
	LogID string
	// LogIDs lists every non-empty Composio execution log identifier returned
	// across the Page and post insight calls in execution order.
	LogIDs []string
	// Raw holds the raw JSON payload from the last request.
	Raw json.RawMessage
}
```

PageMetricsSummaryResult holds Page and optional post insights returned by
[Client.PageMetricsSummary].

**Campos:**

- `PageMetrics` (`[]MetricSeries`): PageMetrics holds the decoded Page-level metric series.
- `PostMetrics` (`map[string][]MetricSeries`): PostMetrics maps each requested post ID to its decoded metric series.
- `PageRaw` (`json.RawMessage`): PageRaw holds the raw JSON payload returned by FACEBOOK_GET_PAGE_INSIGHTS.
- `PostRaw` (`map[string]json.RawMessage`): PostRaw maps each requested post ID to the raw JSON payload returned by
- `FailedPostID` (`string`): FailedPostID is set when fetching or decoding insights for a specific
- `LogID` (`string`): LogID is the Composio execution log identifier from the last request.
- `LogIDs` (`[]string`): LogIDs lists every non-empty Composio execution log identifier returned
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload from the last request.

#### `type PassMessengerThreadControlParams` (struct)

```go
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
```

PassMessengerThreadControlParams holds input parameters for [Client.PassMessengerThreadControl] (FACEBOOK_PASS_MESSENGER_THREAD_CONTROL).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID, not me.
- `Metadata` (`string`) — tag ``json:"metadata,omitzero"``: Metadata: Optional information about the conversation to pass to the next thread owner.
- `Recipient` (`json.RawMessage`) — tag ``json:"recipient"``: Recipient: Recipient object containing the customer's PSID as id.
- `TargetAppID` (`string`) — tag ``json:"target_app_id,omitzero"``: TargetAppID: Destination app ID.

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Facebook tool slug.
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by Meta / Composio.
	Message string
	// Code is the Meta Graph API error code when extracted (for example,
	// "190", "368", "10", or "200").
	Code string
	// Subcode is the Meta Graph API error_subcode when extracted.
	Subcode string
	// Status is the upstream HTTP status code when reported.
	Status int
	// Type is the Meta Graph API error type when present (for example,
	// "OAuthException" or "GraphMethodException").
	Type string
	// FBTraceID is the Meta Graph API trace identifier when present.
	FBTraceID string
	// Data holds the raw JSON data payload returned alongside the failure,
	// already redacted of request secrets by the Composio base client.
	Data json.RawMessage
	// Err is the underlying [*composio.ToolExecutionError].
	Err *composio.ToolExecutionError
}
```

ProviderError represents a failure that originated in the Meta / Facebook
Graph API while executing a Composio Facebook tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream Meta fields such as Code, Subcode, Type,
and FBTraceID.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Facebook tool slug.
- `LogID` (`string`): LogID is the Composio execution log identifier for debugging.
- `Message` (`string`): Message is the sanitized error message reported by Meta / Composio.
- `Code` (`string`): Code is the Meta Graph API error code when extracted (for example,
- `Subcode` (`string`): Subcode is the Meta Graph API error_subcode when extracted.
- `Status` (`int`): Status is the upstream HTTP status code when reported.
- `Type` (`string`): Type is the Meta Graph API error type when present (for example,
- `FBTraceID` (`string`): FBTraceID is the Meta Graph API trace identifier when present.
- `Data` (`json.RawMessage`): Data holds the raw JSON data payload returned alongside the failure,
- `Err` (`*composio.ToolExecutionError`): Err is the underlying [*composio.ToolExecutionError].

**Métodos:**

```go
func (e *ProviderError) Error() string
```

- **Retornos:** `string`

Error implements the error interface with bounded length and single-line
sanitized text without exposing credentials.

```go
func (e *ProviderError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches [ErrProviderAPI] or
[composio.ErrProviderError].

```go
func (e *ProviderError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying [*composio.ToolExecutionError] so callers can
inspect it with [errors.Is] and [errors.As].

#### `type PublishPagePhotoStoryParams` (struct)

```go
type PublishPagePhotoStoryParams struct {
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
	// PhotoID: ID of an existing unpublished photo owned by the Page.
	PhotoID string `json:"photo_id"`
}
```

PublishPagePhotoStoryParams holds input parameters for [Client.PublishPagePhotoStory] (FACEBOOK_PUBLISH_PAGE_PHOTO_STORY).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of a Facebook Page managed by the connected account.
- `PhotoID` (`string`) — tag ``json:"photo_id"``: PhotoID: ID of an existing unpublished photo owned by the Page.

#### `type PublishPageReelParams` (struct)

```go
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
```

PublishPageReelParams holds input parameters for [Client.PublishPageReel] (FACEBOOK_PUBLISH_PAGE_REEL).

**Campos:**

- `Place` (`string`) — tag ``json:"place,omitzero"``: Place: Facebook Page ID of the place associated with the Reel.
- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Optional title to apply when finishing the Reel in the state selected by video_state.
- `Video` (`json.RawMessage`) — tag ``json:"video,omitzero"``: Video: Local Reel video file to upload directly to Facebook.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of a Facebook Page managed by the connected account.
- `FileURL` (`string`) — tag ``json:"file_url,omitzero"``: FileURL: Publicly accessible HTTP or HTTPS URL of the Reel video.
- `Targeting` (`json.RawMessage`) — tag ``json:"targeting,omitzero"``: Targeting: Audience restrictions that determine who can view the Reel, as a Meta targeting object.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Optional description to apply when finishing the Reel in the state selected by video_state.
- `VideoState` (`string`) — tag ``json:"video_state,omitzero"``: VideoState: Final state for the Reel: DRAFT saves it without publishing publicly, SCHEDULED schedules it, and PUBLISHED publishes it publicly.
- `FeedTargeting` (`json.RawMessage`) — tag ``json:"feed_targeting,omitzero"``: FeedTargeting: News Feed distribution preferences for the Reel, as a Meta feed_targeting object; people outside them may still view the Reel.
- `IsAiGenerated` (`*bool`) — tag ``json:"is_ai_generated,omitzero"``: IsAiGenerated: Whether the Reel video was generated by artificial intelligence.
- `ScheduledPublishTime` (`*int64`) — tag ``json:"scheduled_publish_time,omitzero"``: ScheduledPublishTime: Unix timestamp for scheduled publication.

#### `type PublishPostInput` (struct)

```go
type PublishPostInput struct {
	// PageID is the numeric Facebook Page ID (required).
	PageID string
	// Message is the post text or photo caption, sent verbatim.
	Message string
	// Link is an optional URL to attach to a text/link post.
	Link string
	// PhotoURL is a single public HTTPS image URL to publish via CreatePhotoPost.
	PhotoURL string
	// PhotoURLs lists one or more public HTTPS image URLs for CreateMultiPhotoPost.
	PhotoURLs []string
	// ScheduledAt optionally schedules a text or single-photo post.
	// Text/link posts (FACEBOOK_CREATE_POST) require at least 10 minutes in
	// the future; single-photo posts (FACEBOOK_CREATE_PHOTO_POST) require a
	// future UTC timestamp.
	ScheduledAt *time.Time
	// Published optionally controls immediate publication (true) or draft
	// storage (false) when ScheduledAt is nil.
	Published *bool
}
```

PublishPostInput configures [Client.PublishPost].

Message is sent verbatim without trimming whitespace.

**Campos:**

- `PageID` (`string`): PageID is the numeric Facebook Page ID (required).
- `Message` (`string`): Message is the post text or photo caption, sent verbatim.
- `Link` (`string`): Link is an optional URL to attach to a text/link post.
- `PhotoURL` (`string`): PhotoURL is a single public HTTPS image URL to publish via CreatePhotoPost.
- `PhotoURLs` (`[]string`): PhotoURLs lists one or more public HTTPS image URLs for CreateMultiPhotoPost.
- `ScheduledAt` (`*time.Time`): ScheduledAt optionally schedules a text or single-photo post.
- `Published` (`*bool`): Published optionally controls immediate publication (true) or draft

#### `type PublishPostResult` (struct)

```go
type PublishPostResult struct {
	// PostID is the Facebook Page post identifier when returned.
	PostID string
	// PhotoID is the Facebook photo identifier when publishing a photo post.
	PhotoID string
	// ScheduledAt is the scheduled UTC publish time when the post was scheduled.
	ScheduledAt *time.Time
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the original JSON response payload.
	Raw json.RawMessage
}
```

PublishPostResult holds identifiers returned by [Client.PublishPost].

**Campos:**

- `PostID` (`string`): PostID is the Facebook Page post identifier when returned.
- `PhotoID` (`string`): PhotoID is the Facebook photo identifier when publishing a photo post.
- `ScheduledAt` (`*time.Time`): ScheduledAt is the scheduled UTC publish time when the post was scheduled.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the original JSON response payload.

#### `type PublishScheduledPostParams` (struct)

```go
type PublishScheduledPostParams struct {
	// PageID: ID of the Facebook Page that owns the post.
	PageID string `json:"page_id,omitzero"`
	// PostID: The ID of the scheduled/unpublished post to publish.
	PostID string `json:"post_id"`
}
```

PublishScheduledPostParams holds input parameters for [Client.PublishScheduledPost] (FACEBOOK_PUBLISH_SCHEDULED_POST).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the post.
- `PostID` (`string`) — tag ``json:"post_id"``: PostID: The ID of the scheduled/unpublished post to publish.

#### `type RefreshURLScrapeParams` (struct)

```go
type RefreshURLScrapeParams struct {
	// URL: Public HTTP or HTTPS URL whose Facebook scrape metadata should be refreshed.
	URL string `json:"url"`
	// Fields: Optional comma-separated URL metadata fields to return after the refresh.
	Fields string `json:"fields,omitzero"`
}
```

RefreshURLScrapeParams holds input parameters for [Client.RefreshURLScrape] (FACEBOOK_REFRESH_URL_SCRAPE).

**Campos:**

- `URL` (`string`) — tag ``json:"url"``: URL: Public HTTP or HTTPS URL whose Facebook scrape metadata should be refreshed.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional comma-separated URL metadata fields to return after the refresh.

#### `type ReleaseMessengerThreadControlParams` (struct)

```go
type ReleaseMessengerThreadControlParams struct {
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// Recipient: Recipient object containing the customer's PSID as id.
	Recipient json.RawMessage `json:"recipient"`
}
```

ReleaseMessengerThreadControlParams holds input parameters for [Client.ReleaseMessengerThreadControl] (FACEBOOK_RELEASE_MESSENGER_THREAD_CONTROL).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID, not me.
- `Recipient` (`json.RawMessage`) — tag ``json:"recipient"``: Recipient: Recipient object containing the customer's PSID as id.

#### `type RemovePageLocationParams` (struct)

```go
type RemovePageLocationParams struct {
	// PageID: Managed parent Page ID from FACEBOOK_LIST_MANAGED_PAGES.
	PageID string `json:"page_id"`
	// StoreNumbers: Developer-defined store numbers of the locations to detach.
	StoreNumbers []string `json:"store_numbers"`
	// LocationPageIDs: Facebook-defined IDs of the child location Pages to detach, from FACEBOOK_LIST_PAGE_LOCATIONS (request fields=id,store_number).
	LocationPageIDs []string `json:"location_page_ids"`
}
```

RemovePageLocationParams holds input parameters for [Client.RemovePageLocation] (FACEBOOK_REMOVE_PAGE_LOCATION).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Managed parent Page ID from FACEBOOK_LIST_MANAGED_PAGES.
- `StoreNumbers` (`[]string`) — tag ``json:"store_numbers"``: StoreNumbers: Developer-defined store numbers of the locations to detach.
- `LocationPageIDs` (`[]string`) — tag ``json:"location_page_ids"``: LocationPageIDs: Facebook-defined IDs of the child location Pages to detach, from FACEBOOK_LIST_PAGE_LOCATIONS (request fields=id,store_number).

#### `type RemovePageTaskParams` (struct)

```go
type RemovePageTaskParams struct {
	// User: The ID or username of the user to remove Verify this matches the intended collaborator before calling; a mismatch revokes access for the...
	User string `json:"user"`
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
}
```

RemovePageTaskParams holds input parameters for [Client.RemovePageTask] (FACEBOOK_REMOVE_PAGE_TASK).

**Campos:**

- `User` (`string`) — tag ``json:"user"``: User: The ID or username of the user to remove Verify this matches the intended collaborator before calling; a mismatch revokes access for the...
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page.

#### `type ReplyCommentInput` (struct)

```go
type ReplyCommentInput struct {
	// PageID is the optional numeric Page ID that owns the post or comment.
	PageID string
	// ObjectID is the post ID or comment ID to reply to (required).
	ObjectID string
	// Message is the comment body, sent verbatim (required).
	Message string
	// AttachmentID is an optional unpublished photo ID to attach.
	AttachmentID string
	// AttachmentURL is an optional photo URL to attach.
	AttachmentURL string
	// AttachmentShareURL is an optional GIF URL to attach.
	AttachmentShareURL string
}
```

ReplyCommentInput configures [Client.ReplyComment].

Message is sent verbatim without trimming whitespace.

**Campos:**

- `PageID` (`string`): PageID is the optional numeric Page ID that owns the post or comment.
- `ObjectID` (`string`): ObjectID is the post ID or comment ID to reply to (required).
- `Message` (`string`): Message is the comment body, sent verbatim (required).
- `AttachmentID` (`string`): AttachmentID is an optional unpublished photo ID to attach.
- `AttachmentURL` (`string`): AttachmentURL is an optional photo URL to attach.
- `AttachmentShareURL` (`string`): AttachmentShareURL is an optional GIF URL to attach.

#### `type ReplyCommentResult` (struct)

```go
type ReplyCommentResult struct {
	// CommentID is the newly created comment identifier.
	CommentID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the original JSON response payload.
	Raw json.RawMessage
}
```

ReplyCommentResult holds identifiers returned by [Client.ReplyComment].

**Campos:**

- `CommentID` (`string`): CommentID is the newly created comment identifier.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the original JSON response payload.

#### `type RequestMessengerThreadControlParams` (struct)

```go
type RequestMessengerThreadControlParams struct {
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// Metadata: Optional metadata that can be passed to the next thread owner.
	Metadata string `json:"metadata,omitzero"`
	// Recipient: Recipient object containing the customer's PSID as id.
	Recipient json.RawMessage `json:"recipient"`
}
```

RequestMessengerThreadControlParams holds input parameters for [Client.RequestMessengerThreadControl] (FACEBOOK_REQUEST_MESSENGER_THREAD_CONTROL).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID, not me.
- `Metadata` (`string`) — tag ``json:"metadata,omitzero"``: Metadata: Optional metadata that can be passed to the next thread owner.
- `Recipient` (`json.RawMessage`) — tag ``json:"recipient"``: Recipient: Recipient object containing the customer's PSID as id.

#### `type ReschedulePostParams` (struct)

```go
type ReschedulePostParams struct {
	// PageID: ID of the Facebook Page that owns the post.
	PageID string `json:"page_id,omitzero"`
	// PostID: The ID of the scheduled post to reschedule.
	PostID string `json:"post_id"`
	// ScheduledPublishTime: New Unix timestamp for when to publish the post.
	ScheduledPublishTime int64 `json:"scheduled_publish_time"`
}
```

ReschedulePostParams holds input parameters for [Client.ReschedulePost] (FACEBOOK_RESCHEDULE_POST).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the post.
- `PostID` (`string`) — tag ``json:"post_id"``: PostID: The ID of the scheduled post to reschedule.
- `ScheduledPublishTime` (`int64`) — tag ``json:"scheduled_publish_time"``: ScheduledPublishTime: New Unix timestamp for when to publish the post.

#### `type RescheduleScheduledPostInput` (struct)

```go
type RescheduleScheduledPostInput struct {
	// PageID is the optional numeric Page ID that owns the scheduled post.
	PageID string
	// PostID is the scheduled post identifier (required).
	PostID string
	// ScheduledAt is the new UTC publish time (10 minutes to 6 months ahead).
	ScheduledAt time.Time
}
```

RescheduleScheduledPostInput configures [Client.RescheduleScheduledPost].

**Campos:**

- `PageID` (`string`): PageID is the optional numeric Page ID that owns the scheduled post.
- `PostID` (`string`): PostID is the scheduled post identifier (required).
- `ScheduledAt` (`time.Time`): ScheduledAt is the new UTC publish time (10 minutes to 6 months ahead).

#### `type RescheduleScheduledPostResult` (struct)

```go
type RescheduleScheduledPostResult struct {
	// PostID is the rescheduled post identifier.
	PostID string
	// ScheduledAt is the new scheduled UTC publish time.
	ScheduledAt time.Time
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the original JSON response payload.
	Raw json.RawMessage
}
```

RescheduleScheduledPostResult holds the outcome of
[Client.RescheduleScheduledPost].

**Campos:**

- `PostID` (`string`): PostID is the rescheduled post identifier.
- `ScheduledAt` (`time.Time`): ScheduledAt is the new scheduled UTC publish time.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the original JSON response payload.

#### `type SearchAdTargetingOptionsParams` (struct)

```go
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
```

SearchAdTargetingOptionsParams holds input parameters for [Client.SearchAdTargetingOptions] (FACEBOOK_SEARCH_AD_TARGETING_OPTIONS).

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type: Meta targeting search type.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for forward pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of targeting options to return in this page.
- `Query` (`string`) — tag ``json:"query"``: Query: UTF-8 search text sent as Meta's `q` parameter.
- `RegionID` (`string`) — tag ``json:"region_id,omitzero"``: RegionID: Region ID to search within when type=adgeolocation.
- `CountryCode` (`string`) — tag ``json:"country_code,omitzero"``: CountryCode: ISO country code to search within when type=adgeolocation.
- `LocationTypes` (`[]string`) — tag ``json:"location_types,omitzero"``: LocationTypes: Geographic result kinds.
- `MatchCountryCode` (`*bool`) — tag ``json:"match_country_code,omitzero"``: MatchCountryCode: Whether type=adgeolocation should match the query against country codes as well as names.

#### `type SearchGeographicTargetingLocationsParams` (struct)

```go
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
```

SearchGeographicTargetingLocationsParams holds input parameters for [Client.SearchGeographicTargetingLocations] (FACEBOOK_SEARCH_GEOGRAPHIC_TARGETING_LOCATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of locations to return per request (1-1000).
- `Query` (`string`) — tag ``json:"query"``: Query: Text prefix used to autocomplete locations.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor from paging.cursors.before for the previous page.
- `RegionID` (`string`) — tag ``json:"region_id,omitzero"``: RegionID: Meta region ID used to constrain results.
- `CountryCode` (`string`) — tag ``json:"country_code,omitzero"``: CountryCode: ISO country code used to constrain results.
- `LocationTypes` (`[]string`) — tag ``json:"location_types,omitzero"``: LocationTypes: Geographic location categories to include in the search.
- `MatchCountryCode` (`*bool`) — tag ``json:"match_country_code,omitzero"``: MatchCountryCode: Match the query against country codes instead of country names.

#### `type SearchPagesParams` (struct)

```go
type SearchPagesParams struct {
	// Limit: Maximum number of results to return (max 100) A specific target page may not appear in a single response; refine the query string if the...
	Limit *int64 `json:"limit,omitzero"`
	// Query: Search query for finding pages (e.g., business name, topic, etc.).
	Query string `json:"query"`
	// Fields: Comma-separated list of fields to retrieve for each page Returned field data (e.g., fan_count, location) can be sparse or outdated;...
	Fields string `json:"fields,omitzero"`
}
```

SearchPagesParams holds input parameters for [Client.SearchPages] (FACEBOOK_SEARCH_PAGES).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of results to return (max 100) A specific target page may not appear in a single response; refine the query string if the...
- `Query` (`string`) — tag ``json:"query"``: Query: Search query for finding pages (e.g., business name, topic, etc.).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each page Returned field data (e.g., fan_count, location) can be sparse or outdated;...

#### `type SendMediaMessageParams` (struct)

```go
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
```

SendMediaMessageParams holds input parameters for [Client.SendMediaMessage] (FACEBOOK_SEND_MEDIA_MESSAGE).

**Campos:**

- `Tag` (`string`) — tag ``json:"tag,omitzero"``: Tag: Message tag required when messaging_type is MESSAGE_TAG.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page sending the message.
- `MediaURL` (`string`) — tag ``json:"media_url"``: MediaURL: URL of the media to send.
- `MediaType` (`string`) — tag ``json:"media_type"``: MediaType: Type of media: image, video, audio, or file.
- `IsReusable` (`*bool`) — tag ``json:"is_reusable,omitzero"``: IsReusable: Whether the attachment is reusable.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: The ID of the message recipient (user ID or PSID).
- `MessagingType` (`string`) — tag ``json:"messaging_type,omitzero"``: MessagingType: The messaging type - RESPONSE, UPDATE, or MESSAGE_TAG.

#### `type SendMessageParams` (struct)

```go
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
```

SendMessageParams holds input parameters for [Client.SendMessage] (FACEBOOK_SEND_MESSAGE).

**Campos:**

- `Tag` (`string`) — tag ``json:"tag,omitzero"``: Tag: Required when messaging_type is MESSAGE_TAG.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page sending the message Must be a numeric page ID, not a username or alias.
- `MessageText` (`string`) — tag ``json:"message_text"``: MessageText: The text content of the message to send.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: The ID of the message recipient (user ID or PSID) Must be a numeric PSID, not a username or display name.
- `MessagingType` (`string`) — tag ``json:"messaging_type,omitzero"``: MessagingType: The messaging type - RESPONSE, UPDATE, or MESSAGE_TAG.

#### `type SendMessengerInput` (struct)

```go
type SendMessengerInput struct {
	// PageID is the numeric Facebook Page ID sending the message (required).
	PageID string
	// RecipientID is the recipient Page-scoped user ID (PSID) (required).
	RecipientID string
	// Text is the text message body, sent verbatim.
	Text string
	// MediaURL is a public HTTPS media URL to send instead of Text.
	MediaURL string
	// MediaType is one of "image", "video", "audio", or "file" when MediaURL is set.
	MediaType string
	// IsReusable optionally marks a sent media attachment as reusable.
	IsReusable *bool
	// MessagingType is an optional Meta messaging type ("RESPONSE", "UPDATE", "MESSAGE_TAG").
	MessagingType string
	// Tag is an optional Meta message tag (for example, "HUMAN_AGENT").
	Tag string
}
```

SendMessengerInput configures [Client.SendMessenger].

Provide either Text (sent verbatim) or MediaURL + MediaType ("image",
"video", "audio", or "file").

**Campos:**

- `PageID` (`string`): PageID is the numeric Facebook Page ID sending the message (required).
- `RecipientID` (`string`): RecipientID is the recipient Page-scoped user ID (PSID) (required).
- `Text` (`string`): Text is the text message body, sent verbatim.
- `MediaURL` (`string`): MediaURL is a public HTTPS media URL to send instead of Text.
- `MediaType` (`string`): MediaType is one of "image", "video", "audio", or "file" when MediaURL is set.
- `IsReusable` (`*bool`): IsReusable optionally marks a sent media attachment as reusable.
- `MessagingType` (`string`): MessagingType is an optional Meta messaging type ("RESPONSE", "UPDATE", "MESSAGE_TAG").
- `Tag` (`string`): Tag is an optional Meta message tag (for example, "HUMAN_AGENT").

#### `type SendMessengerResult` (struct)

```go
type SendMessengerResult struct {
	// MessageID is the Messenger message identifier.
	MessageID string
	// RecipientID is the recipient PSID echoed by Meta or the request.
	RecipientID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the original JSON response payload.
	Raw json.RawMessage
}
```

SendMessengerResult holds identifiers returned by [Client.SendMessenger].

**Campos:**

- `MessageID` (`string`): MessageID is the Messenger message identifier.
- `RecipientID` (`string`): RecipientID is the recipient PSID echoed by Meta or the request.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the original JSON response payload.

#### `type SetPageProfilePictureParams` (struct)

```go
type SetPageProfilePictureParams struct {
	// PageID: Numeric ID of a Facebook Page managed by the connected account.
	PageID string `json:"page_id"`
	// PictureURL: Publicly accessible HTTP or HTTPS URL of the new Page profile picture.
	PictureURL string `json:"picture_url"`
}
```

SetPageProfilePictureParams holds input parameters for [Client.SetPageProfilePicture] (FACEBOOK_SET_PAGE_PROFILE_PICTURE).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of a Facebook Page managed by the connected account.
- `PictureURL` (`string`) — tag ``json:"picture_url"``: PictureURL: Publicly accessible HTTP or HTTPS URL of the new Page profile picture.

#### `type SetVideoThumbnailParams` (struct)

```go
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
```

SetVideoThumbnailParams holds input parameters for [Client.SetVideoThumbnail] (FACEBOOK_SET_VIDEO_THUMBNAIL).

**Campos:**

- `Source` (`json.RawMessage`) — tag ``json:"source"``: Source: Image file to upload as the video thumbnail.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of the Facebook Page that owns the video.
- `VideoID` (`string`) — tag ``json:"video_id"``: VideoID: Numeric ID of the existing Facebook Page video.
- `IsPreferred` (`*bool`) — tag ``json:"is_preferred,omitzero"``: IsPreferred: Whether to make the uploaded image the video's preferred thumbnail.

#### `type StartResumableUploadParams` (struct)

```go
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
```

StartResumableUploadParams holds input parameters for [Client.StartResumableUpload] (FACEBOOK_START_RESUMABLE_UPLOAD).

**Campos:**

- `AppID` (`string`) — tag ``json:"app_id"``: AppID: Numeric Meta app ID, not a Page or user ID.
- `FileName` (`string`) — tag ``json:"file_name"``: FileName: Name of the file to upload.
- `FileType` (`string`) — tag ``json:"file_type"``: FileType: MIME type of the file to upload.
- `FileLength` (`int64`) — tag ``json:"file_length"``: FileLength: Exact file size in bytes.

#### `type SubscribePageAppParams` (struct)

```go
type SubscribePageAppParams struct {
	// PageID: Explicit ID of the managed Facebook Page.
	PageID string `json:"page_id"`
	// SubscribedFields: Required Page webhook fields, such as feed, messages, messaging_postbacks, message_reads, leadgen, conversations, calls, or...
	SubscribedFields []string `json:"subscribed_fields"`
}
```

SubscribePageAppParams holds input parameters for [Client.SubscribePageApp] (FACEBOOK_SUBSCRIBE_PAGE_APP).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit ID of the managed Facebook Page.
- `SubscribedFields` (`[]string`) — tag ``json:"subscribed_fields"``: SubscribedFields: Required Page webhook fields, such as feed, messages, messaging_postbacks, message_reads, leadgen, conversations, calls, or...

#### `type TakeMessengerThreadControlParams` (struct)

```go
type TakeMessengerThreadControlParams struct {
	// PageID: Explicit managed Facebook Page ID, not me.
	PageID string `json:"page_id"`
	// Metadata: Optional additional information about the conversation.
	Metadata string `json:"metadata,omitzero"`
	// Recipient: Recipient object containing the customer's PSID as id.
	Recipient json.RawMessage `json:"recipient"`
}
```

TakeMessengerThreadControlParams holds input parameters for [Client.TakeMessengerThreadControl] (FACEBOOK_TAKE_MESSENGER_THREAD_CONTROL).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID, not me.
- `Metadata` (`string`) — tag ``json:"metadata,omitzero"``: Metadata: Optional additional information about the conversation.
- `Recipient` (`json.RawMessage`) — tag ``json:"recipient"``: Recipient: Recipient object containing the customer's PSID as id.

#### `type ToggleTypingIndicatorParams` (struct)

```go
type ToggleTypingIndicatorParams struct {
	// PageID: The ID of the Facebook Page.
	PageID string `json:"page_id"`
	// TypingOn: True to show typing indicator, False to hide it.
	TypingOn bool `json:"typing_on"`
	// RecipientID: The Page-Scoped ID (PSID) of the user to show/hide typing indicator for.
	RecipientID string `json:"recipient_id"`
}
```

ToggleTypingIndicatorParams holds input parameters for [Client.ToggleTypingIndicator] (FACEBOOK_TOGGLE_TYPING_INDICATOR).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page.
- `TypingOn` (`bool`) — tag ``json:"typing_on"``: TypingOn: True to show typing indicator, False to hide it.
- `RecipientID` (`string`) — tag ``json:"recipient_id"``: RecipientID: The Page-Scoped ID (PSID) of the user to show/hide typing indicator for.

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

ToolResult holds the structured output returned by a Composio Facebook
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

#### `type UnblockPageUserParams` (struct)

```go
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
```

UnblockPageUserParams holds input parameters for [Client.UnblockPageUser] (FACEBOOK_UNBLOCK_PAGE_USER).

**Campos:**

- `Asid` (`string`) — tag ``json:"asid,omitzero"``: Asid: Individual numeric app-scoped User ID to unblock, instead of user or psid.
- `Psid` (`string`) — tag ``json:"psid,omitzero"``: Psid: Individual numeric Page-scoped User ID to unblock, instead of user or asid.
- `User` (`string`) — tag ``json:"user,omitzero"``: User: Individual numeric User or Page ID to unblock.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of the managed Facebook Page.

#### `type UnlikePostOrCommentParams` (struct)

```go
type UnlikePostOrCommentParams struct {
	// PageID: ID of the Facebook Page that owns the post or comment.
	PageID string `json:"page_id,omitzero"`
	// ObjectID: The ID of the post or comment to unlike.
	ObjectID string `json:"object_id"`
}
```

UnlikePostOrCommentParams holds input parameters for [Client.UnlikePostOrComment] (FACEBOOK_UNLIKE_POST_OR_COMMENT).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the post or comment.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: The ID of the post or comment to unlike.

#### `type UpdateCommentParams` (struct)

```go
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
```

UpdateCommentParams holds input parameters for [Client.UpdateComment] (FACEBOOK_UPDATE_COMMENT).

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message: The new text content of the comment.
- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the comment.
- `IsHidden` (`*bool`) — tag ``json:"is_hidden,omitzero"``: IsHidden: Whether to hide or unhide the comment.
- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: The ID of the comment to update.

#### `type UpdateMessengerProfileParams` (struct)

```go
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
```

UpdateMessengerProfileParams holds input parameters for [Client.UpdateMessengerProfile] (FACEBOOK_UPDATE_MESSENGER_PROFILE).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.
- `Commands` (`[]json.RawMessage`) — tag ``json:"commands,omitzero"``: Commands: Command objects for the bot's command menu.
- `Greeting` (`[]json.RawMessage`) — tag ``json:"greeting,omitzero"``: Greeting: Locale-specific greeting objects for the welcome screen.
- `GetStarted` (`json.RawMessage`) — tag ``json:"get_started,omitzero"``: GetStarted: Get Started button object containing its postback payload.
- `IceBreakers` (`[]json.RawMessage`) — tag ``json:"ice_breakers,omitzero"``: IceBreakers: Ice breaker objects for the Page.
- `PersistentMenu` (`[]json.RawMessage`) — tag ``json:"persistent_menu,omitzero"``: PersistentMenu: Persistent menu objects with call-to-action buttons.
- `AccountLinkingURL` (`string`) — tag ``json:"account_linking_url,omitzero"``: AccountLinkingURL: HTTPS authentication callback URL for account linking.
- `WhitelistedDomains` (`[]string`) — tag ``json:"whitelisted_domains,omitzero"``: WhitelistedDomains: Allowlisted domains for Messenger Extensions and checkbox plugin.

#### `type UpdatePageConfigurationParams` (struct)

```go
type UpdatePageConfigurationParams struct {
	// Option: Dictionary containing exactly ONE documented setting and its value.
	Option json.RawMessage `json:"option"`
	// PageID: Explicit managed Facebook Page ID.
	PageID string `json:"page_id"`
}
```

UpdatePageConfigurationParams holds input parameters for [Client.UpdatePageConfiguration] (FACEBOOK_UPDATE_PAGE_CONFIGURATION).

**Campos:**

- `Option` (`json.RawMessage`) — tag ``json:"option"``: Option: Dictionary containing exactly ONE documented setting and its value.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Explicit managed Facebook Page ID.

#### `type UpdatePageSettingsParams` (struct)

```go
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
```

UpdatePageSettingsParams holds input parameters for [Client.UpdatePageSettings] (FACEBOOK_UPDATE_PAGE_SETTINGS).

**Campos:**

- `About` (`string`) — tag ``json:"about,omitzero"``: About: Updated about section for the page.
- `Phone` (`string`) — tag ``json:"phone,omitzero"``: Phone: Updated phone number.
- `Emails` (`[]string`) — tag ``json:"emails,omitzero"``: Emails: Updated email addresses.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page to update.
- `Website` (`string`) — tag ``json:"website,omitzero"``: Website: Updated website URL.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Updated description for the page.
- `GeneralInfo` (`string`) — tag ``json:"general_info,omitzero"``: GeneralInfo: Updated general information.

#### `type UpdatePostParams` (struct)

```go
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
```

UpdatePostParams holds input parameters for [Client.UpdatePost] (FACEBOOK_UPDATE_POST).

**Campos:**

- `Message` (`string`) — tag ``json:"message,omitzero"``: Message: Updated text content of the post.
- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: ID of the Facebook Page that owns the post.
- `PostID` (`string`) — tag ``json:"post_id"``: PostID: The ID of the post to update.
- `OgPhrase` (`string`) — tag ``json:"og_phrase,omitzero"``: OgPhrase: Open Graph phrase.
- `OgIconID` (`string`) — tag ``json:"og_icon_id,omitzero"``: OgIconID: Open Graph icon ID.
- `OgObjectID` (`string`) — tag ``json:"og_object_id,omitzero"``: OgObjectID: Open Graph object ID.
- `OgActionTypeID` (`string`) — tag ``json:"og_action_type_id,omitzero"``: OgActionTypeID: Open Graph action type ID.
- `OgSuggestionMechanism` (`string`) — tag ``json:"og_suggestion_mechanism,omitzero"``: OgSuggestionMechanism: Open Graph suggestion mechanism.

#### `type UploadAlbumPhotoParams` (struct)

```go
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
```

UploadAlbumPhotoParams holds input parameters for [Client.UploadAlbumPhoto] (FACEBOOK_UPLOAD_ALBUM_PHOTO).

**Campos:**

- `Qn` (`string`) — tag ``json:"qn,omitzero"``: Qn: Photos waterfall ID.
- `URL` (`string`) — tag ``json:"url,omitzero"``: URL: Public image URL Facebook can fetch; alternative to source.
- `Tags` (`[]json.RawMessage`) — tag ``json:"tags,omitzero"``: Tags: Tags on the photo.
- `Place` (`string`) — tag ``json:"place,omitzero"``: Place: Page ID of an associated place.
- `Source` (`json.RawMessage`) — tag ``json:"source,omitzero"``: Source: Image file attachment.
- `Attempt` (`*int64`) — tag ``json:"attempt,omitzero"``: Attempt: Number of upload attempts.
- `Caption` (`string`) — tag ``json:"caption,omitzero"``: Caption: Description of the photo.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric managed Page ID used to obtain the Page access token.
- `Privacy` (`json.RawMessage`) — tag ``json:"privacy,omitzero"``: Privacy: Graph API privacy parameter object; cannot broaden the app grant.
- `AlbumID` (`string`) — tag ``json:"album_id"``: AlbumID: Numeric ID of the destination album belonging to this Page.
- `NoStory` (`*bool`) — tag ``json:"no_story,omitzero"``: NoStory: Suppress the automatically generated News Feed story.
- `OgPhrase` (`string`) — tag ``json:"og_phrase,omitzero"``: OgPhrase: Open Graph phrase.
- `Published` (`*bool`) — tag ``json:"published,omitzero"``: Published: Publish immediately; provider default is true.
- `Targeting` (`json.RawMessage`) — tag ``json:"targeting,omitzero"``: Targeting: Page audience targeting object, including geo_locations and age_min.
- `OfflineID` (`string`) — tag ``json:"offline_id,omitzero"``: OfflineID: Offline ID.
- `OgIconID` (`string`) — tag ``json:"og_icon_id,omitzero"``: OgIconID: Open Graph icon ID.
- `SponsorID` (`string`) — tag ``json:"sponsor_id,omitzero"``: SponsorID: Page ID tagged as sponsor.
- `FilterType` (`*int64`) — tag ``json:"filter_type,omitzero"``: FilterType: Provider filter type.
- `AudienceExp` (`*bool`) — tag ``json:"audience_exp,omitzero"``: AudienceExp: Audience exp flag.
- `OgObjectID` (`string`) — tag ``json:"og_object_id,omitzero"``: OgObjectID: Open Graph object ID or URL.
- `IosBundleID` (`string`) — tag ``json:"ios_bundle_id,omitzero"``: IosBundleID: iOS bundle ID.
- `ApplicationID` (`string`) — tag ``json:"application_id,omitzero"``: ApplicationID: iTunes app ID used by the iOS Share dialog.
- `BackdatedTime` (`string`) — tag ``json:"backdated_time,omitzero"``: BackdatedTime: User-specified creation datetime or Unix timestamp.
- `FeedTargeting` (`json.RawMessage`) — tag ``json:"feed_targeting,omitzero"``: FeedTargeting: Page News Feed targeting object, including geo_locations, locales, age_min/max and interests.
- `ManualPrivacy` (`*bool`) — tag ``json:"manual_privacy,omitzero"``: ManualPrivacy: Manual privacy flag.
- `ProxiedAppID` (`string`) — tag ``json:"proxied_app_id,omitzero"``: ProxiedAppID: Proxied app ID.
- `AltTextCustom` (`string`) — tag ``json:"alt_text_custom,omitzero"``: AltTextCustom: Accessible alternative image description.
- `AndroidKeyHash` (`string`) — tag ``json:"android_key_hash,omitzero"``: AndroidKeyHash: Android key hash.
- `IsExplicitPlace` (`*bool`) — tag ``json:"is_explicit_place,omitzero"``: IsExplicitPlace: Whether the tag is a place rather than a person.
- `OgActionTypeID` (`string`) — tag ``json:"og_action_type_id,omitzero"``: OgActionTypeID: Open Graph action type ID.
- `SphericalMetadata` (`json.RawMessage`) — tag ``json:"spherical_metadata,omitzero"``: SphericalMetadata: Photo Sphere metadata overriding embedded metadata.
- `UserSelectedTags` (`*bool`) — tag ``json:"user_selected_tags,omitzero"``: UserSelectedTags: Whether tags were user selected.
- `ComposerSessionID` (`string`) — tag ``json:"composer_session_id,omitzero"``: ComposerSessionID: Composer session ID.
- `DirectShareStatus` (`*int64`) — tag ``json:"direct_share_status,omitzero"``: DirectShareStatus: Status allowing sponsor direct boosting.
- `IsExplicitLocation` (`*bool`) — tag ``json:"is_explicit_location,omitzero"``: IsExplicitLocation: Whether the location is explicit.
- `OgSetProfileBadge` (`*bool`) — tag ``json:"og_set_profile_badge,omitzero"``: OgSetProfileBadge: Whether to create a profile badge.
- `SponsorRelationship` (`*int64`) — tag ``json:"sponsor_relationship,omitzero"``: SponsorRelationship: Sponsor relationship type.
- `AllowSphericalPhoto` (`*bool`) — tag ``json:"allow_spherical_photo,omitzero"``: AllowSphericalPhoto: Allow interpretation as a spherical photo.
- `OgSuggestionMechanism` (`string`) — tag ``json:"og_suggestion_mechanism,omitzero"``: OgSuggestionMechanism: Open Graph suggestion mechanism.
- `FullResIsComingLater` (`*bool`) — tag ``json:"full_res_is_coming_later,omitzero"``: FullResIsComingLater: Whether full resolution is coming later.
- `TimeSinceOriginalPost` (`*int64`) — tag ``json:"time_since_original_post,omitzero"``: TimeSinceOriginalPost: Creation time as a time delta.
- `UnpublishedContentType` (`string`) — tag ``json:"unpublished_content_type,omitzero"``: UnpublishedContentType: Type of unpublished content.
- `BackdatedTimeGranularity` (`string`) — tag ``json:"backdated_time_granularity,omitzero"``: BackdatedTimeGranularity: Granularity of backdated_time.
- `InitialViewPitchOverrideDegrees` (`*int64`) — tag ``json:"initial_view_pitch_override_degrees,omitzero"``: InitialViewPitchOverrideDegrees: Initial spherical pitch in degrees.
- `InitialViewHeadingOverrideDegrees` (`*int64`) — tag ``json:"initial_view_heading_override_degrees,omitzero"``: InitialViewHeadingOverrideDegrees: Initial spherical heading in degrees.
- `InitialViewVerticalFovOverrideDegrees` (`*int64`) — tag ``json:"initial_view_vertical_fov_override_degrees,omitzero"``: InitialViewVerticalFovOverrideDegrees: Initial spherical vertical field of view.

#### `type UploadPhotoParams` (struct)

```go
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
```

UploadPhotoParams holds input parameters for [Client.UploadPhoto] (FACEBOOK_UPLOAD_PHOTO).

**Campos:**

- `URL` (`string`) — tag ``json:"url,omitzero"``: URL: Public URL of the photo (must be accessible by Facebook servers).
- `Tags` (`[]json.RawMessage`) — tag ``json:"tags,omitzero"``: Tags: List of user tags with format [{'tag_uid': 'USER_ID', 'x': 50, 'y': 50}].
- `Photo` (`json.RawMessage`) — tag ``json:"photo,omitzero"``: Photo: Photo file to upload (max 10MB).
- `Caption` (`string`) — tag ``json:"caption,omitzero"``: Caption: Caption for the photo.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page.
- `Published` (`*bool`) — tag ``json:"published,omitzero"``: Published: Whether to publish the photo immediately.
- `Targeting` (`json.RawMessage`) — tag ``json:"targeting,omitzero"``: Targeting: Audience targeting specifications.
- `ScheduledPublishTime` (`*int64`) — tag ``json:"scheduled_publish_time,omitzero"``: ScheduledPublishTime: Unix timestamp to schedule the post Requires `published=false`; value must be a future UTC epoch in seconds.

#### `type UploadPhotosBatchParams` (struct)

```go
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
```

UploadPhotosBatchParams holds input parameters for [Client.UploadPhotosBatch] (FACEBOOK_UPLOAD_PHOTOS_BATCH).

**Campos:**

- `Photos` (`[]json.RawMessage`) — tag ``json:"photos,omitzero"``: Photos: List of photo files to upload (max 50 photos).
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page.
- `AlbumID` (`string`) — tag ``json:"album_id,omitzero"``: AlbumID: ID of album to add photos to.
- `Published` (`*bool`) — tag ``json:"published,omitzero"``: Published: Whether to publish the photos immediately To schedule, set to false and include `scheduled_publish_time` as a Unix UTC epoch timestamp;...
- `PhotoURLs` (`[]string`) — tag ``json:"photo_urls,omitzero"``: PhotoURLs: List of photo URLs to upload (alternative to 'photos') Must be direct, publicly accessible HTTPS URLs — no redirects, private URLs, or HTTP.

#### `type UploadResumableFileParams` (struct)

```go
type UploadResumableFileParams struct {
	// Source: Binary file or remaining chunk to send verbatim.
	Source json.RawMessage `json:"source"`
	// FileOffset: Starting byte offset in the upload session, sent as a header.
	FileOffset *int64 `json:"file_offset,omitzero"`
	// UploadSessionID: Entire opaque session ID returned by Start Resumable Upload, including upload: and any signature.
	UploadSessionID string `json:"upload_session_id"`
}
```

UploadResumableFileParams holds input parameters for [Client.UploadResumableFile] (FACEBOOK_UPLOAD_RESUMABLE_FILE).

**Campos:**

- `Source` (`json.RawMessage`) — tag ``json:"source"``: Source: Binary file or remaining chunk to send verbatim.
- `FileOffset` (`*int64`) — tag ``json:"file_offset,omitzero"``: FileOffset: Starting byte offset in the upload session, sent as a header.
- `UploadSessionID` (`string`) — tag ``json:"upload_session_id"``: UploadSessionID: Entire opaque session ID returned by Start Resumable Upload, including upload: and any signature.

#### `type UploadVideoParams` (struct)

```go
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
```

UploadVideoParams holds input parameters for [Client.UploadVideo] (FACEBOOK_UPLOAD_VIDEO).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Title of the video.
- `Video` (`json.RawMessage`) — tag ``json:"video,omitzero"``: Video: Video file to upload (max 10GB, recommended under 1GB).
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the Facebook Page.
- `FileURL` (`string`) — tag ``json:"file_url,omitzero"``: FileURL: URL of a publicly accessible video file to upload.
- `Published` (`*bool`) — tag ``json:"published,omitzero"``: Published: Whether to publish immediately.
- `Targeting` (`json.RawMessage`) — tag ``json:"targeting,omitzero"``: Targeting: Audience targeting specifications.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description of the video.
- `ContentTags` (`[]string`) — tag ``json:"content_tags,omitzero"``: ContentTags: List of content tags.
- `CustomLabels` (`[]string`) — tag ``json:"custom_labels,omitzero"``: CustomLabels: Custom labels for the video.
- `ScheduledPublishTime` (`*int64`) — tag ``json:"scheduled_publish_time,omitzero"``: ScheduledPublishTime: Unix timestamp to schedule the video post Requires `published=false`; combining with `published=true` triggers a 400 validation error.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/facebook/examples/carousel-post"
```

Command carousel-post publishes a multi-photo carousel post to a Facebook Page.

Required environment variables:
  - COMPOSIO_API_KEY
  - COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID (or COMPOSIO_FACEBOOK_USER_ID)
  - FACEBOOK_PAGE_ID
  - FACEBOOK_PHOTO_URLS (comma-separated public HTTPS image URLs)
  - COMPOSIO_CONFIRM_WRITE=yes

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/facebook/examples/comment-monitor"
```

Command comment-monitor fetches recent comments on a Facebook Page post and
optionally publishes a reply to a comment.

Required environment variables:
  - COMPOSIO_API_KEY
  - COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID (or COMPOSIO_FACEBOOK_USER_ID)
  - FACEBOOK_POST_ID

Optional for replying:
  - FACEBOOK_PAGE_ID
  - FACEBOOK_COMMENT_ID (target comment ID to reply to)
  - FACEBOOK_REPLY_TEXT
  - COMPOSIO_CONFIRM_WRITE=yes

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/facebook/examples/publish-reel"
```

Command publish-reel uploads a hosted video as a Facebook Page Reel in DRAFT
or SCHEDULED state.

Required environment variables:
  - COMPOSIO_API_KEY
  - COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID (or COMPOSIO_FACEBOOK_USER_ID)
  - FACEBOOK_PAGE_ID
  - FACEBOOK_REEL_URL (public HTTPS video URL)
  - COMPOSIO_CONFIRM_WRITE=yes

Optional:
  - FACEBOOK_REEL_TITLE
  - FACEBOOK_REEL_DESCRIPTION
  - FACEBOOK_REEL_STATE (DRAFT or SCHEDULED, default DRAFT)
  - FACEBOOK_SCHEDULED_AT (RFC3339 UTC timestamp when state is SCHEDULED)

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/facebook/examples/scheduled-queue"
```

Command scheduled-queue lists scheduled posts on a Facebook Page and
optionally reschedules one post to a new UTC timestamp.

Required environment variables:
  - COMPOSIO_API_KEY
  - COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID (or COMPOSIO_FACEBOOK_USER_ID)
  - FACEBOOK_PAGE_ID

Optional for rescheduling:
  - FACEBOOK_POST_ID
  - FACEBOOK_SCHEDULED_AT (RFC3339 UTC timestamp, 10m to 6 months ahead)
  - COMPOSIO_CONFIRM_WRITE=yes

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/facebook/examples/weekly-metrics"
```

Command weekly-metrics fetches Page-level insights and per-post insights for
the most recent posts of a Facebook Page (read-only).

Required environment variables:
  - COMPOSIO_API_KEY
  - COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID (or COMPOSIO_FACEBOOK_USER_ID)
  - FACEBOOK_PAGE_ID

