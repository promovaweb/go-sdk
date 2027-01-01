package linkedin

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the LinkedIn toolkit.
const (
	// SlugCreateArticleShare is the Composio tool slug for Create article or URL share.
	SlugCreateArticleShare = "LINKEDIN_CREATE_ARTICLE_OR_URL_SHARE"
	// SlugCreateComment is the Composio tool slug for Create comment on LinkedIn post.
	SlugCreateComment = "LINKEDIN_CREATE_COMMENT_ON_POST"
	// SlugCreatePost is the Composio tool slug for Create a LinkedIn post.
	SlugCreatePost = "LINKEDIN_CREATE_LINKED_IN_POST"
	// SlugCreateVideoPost is the Composio tool slug for Create video post.
	SlugCreateVideoPost = "LINKEDIN_CREATE_VIDEO_POST"
	// SlugDeleteComment is the Composio tool slug for Delete Comment.
	SlugDeleteComment = "LINKEDIN_DELETE_COMMENT"
	// SlugDeleteSharePost is the Composio tool slug for Delete LinkedIn Post (share).
	SlugDeleteSharePost = "LINKEDIN_DELETE_LINKED_IN_POST"
	// SlugDeletePost is the Composio tool slug for Delete Post.
	SlugDeletePost = "LINKEDIN_DELETE_POST"
	// SlugDeleteUGCPost is the Composio tool slug for Delete UGC Post (Legacy).
	SlugDeleteUGCPost = "LINKEDIN_DELETE_UGC_POST"
	// SlugGetAdTargetingFacets is the Composio tool slug for Get ad targeting facets.
	SlugGetAdTargetingFacets = "LINKEDIN_GET_AD_TARGETING_FACETS"
	// SlugGetAudienceCounts is the Composio tool slug for Get audience counts.
	SlugGetAudienceCounts = "LINKEDIN_GET_AUDIENCE_COUNTS"
	// SlugGetCompanyInfo is the Composio tool slug for Get company info.
	SlugGetCompanyInfo = "LINKEDIN_GET_COMPANY_INFO"
	// SlugGetDocument is the Composio tool slug for Get document.
	SlugGetDocument = "LINKEDIN_GET_DOCUMENT"
	// SlugGetGroupDefinition is the Composio tool slug for Get group definition.
	SlugGetGroupDefinition = "LINKEDIN_GET_GROUP_DEFINITION"
	// SlugGetImage is the Composio tool slug for Get image details.
	SlugGetImage = "LINKEDIN_GET_IMAGE"
	// SlugGetImages is the Composio tool slug for Get images.
	SlugGetImages = "LINKEDIN_GET_IMAGES"
	// SlugGetMyInfo is the Composio tool slug for Get my info.
	SlugGetMyInfo = "LINKEDIN_GET_MY_INFO"
	// SlugGetNetworkSize is the Composio tool slug for Get network size.
	SlugGetNetworkSize = "LINKEDIN_GET_NETWORK_SIZE"
	// SlugGetOrgPageStats is the Composio tool slug for Get organization page statistics.
	SlugGetOrgPageStats = "LINKEDIN_GET_ORG_PAGE_STATS"
	// SlugGetPerson is the Composio tool slug for Get person profile.
	SlugGetPerson = "LINKEDIN_GET_PERSON"
	// SlugGetPostContent is the Composio tool slug for Get post content.
	SlugGetPostContent = "LINKEDIN_GET_POST_CONTENT"
	// SlugGetShareStats is the Composio tool slug for Get share statistics.
	SlugGetShareStats = "LINKEDIN_GET_SHARE_STATS"
	// SlugGetVideos is the Composio tool slug for Get videos.
	SlugGetVideos = "LINKEDIN_GET_VIDEOS"
	// SlugInitializeDocumentUpload is the Composio tool slug for Initialize document upload.
	SlugInitializeDocumentUpload = "LINKEDIN_INITIALIZE_DOCUMENT_UPLOAD"
	// SlugInitializeImageUpload is the Composio tool slug for Initialize image upload.
	SlugInitializeImageUpload = "LINKEDIN_INITIALIZE_IMAGE_UPLOAD"
	// SlugListReactions is the Composio tool slug for List reactions on entity.
	SlugListReactions = "LINKEDIN_LIST_REACTIONS"
	// SlugRegisterImageUpload is the Composio tool slug for Register image upload.
	SlugRegisterImageUpload = "LINKEDIN_REGISTER_IMAGE_UPLOAD"
	// SlugSearchAdTargetingEntities is the Composio tool slug for Search ad targeting entities.
	SlugSearchAdTargetingEntities = "LINKEDIN_SEARCH_AD_TARGETING_ENTITIES"
	// SlugUploadDocument is the Composio tool slug for Upload document.
	SlugUploadDocument = "LINKEDIN_UPLOAD_DOCUMENT"
	// SlugUploadImage is the Composio tool slug for Upload image.
	SlugUploadImage = "LINKEDIN_UPLOAD_IMAGE"
	// SlugUploadVideo is the Composio tool slug for Upload video.
	SlugUploadVideo = "LINKEDIN_UPLOAD_VIDEO"
	// SlugWhoAmI is the Composio tool slug for Who Am I.
	SlugWhoAmI = "LINKEDIN_WHO_AM_I"
)

// CreateArticleShareParams holds input parameters for [Client.CreateArticleShare] (LINKEDIN_CREATE_ARTICLE_OR_URL_SHARE).
type CreateArticleShareParams struct {
	// Author: URN of the author (person or organization).
	Author string `json:"author"`
	// Visibility: Visibility settings for the post.
	Visibility json.RawMessage `json:"visibility"`
	// LifecycleState: Publication state of the share (for example, PUBLISHED or DRAFT).
	LifecycleState string `json:"lifecycleState,omitzero"`
	// SpecificContent: Container for the share content including URL, commentary, and media category.
	SpecificContent json.RawMessage `json:"specificContent"`
}

// CreateArticleShare executes LINKEDIN_CREATE_ARTICLE_OR_URL_SHARE (Create article or URL share).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateArticleShare(ctx context.Context, in CreateArticleShareParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Author) == "" {
		return ToolResult{}, nil, errors.New("linkedin: author is required")
	}
	if len(in.Visibility) == 0 {
		return ToolResult{}, nil, errors.New("linkedin: visibility is required")
	}
	if len(in.SpecificContent) == 0 {
		return ToolResult{}, nil, errors.New("linkedin: specificContent is required")
	}
	return c.execute(ctx, SlugCreateArticleShare, in)
}

// CreateCommentParams holds input parameters for [Client.CreateComment] (LINKEDIN_CREATE_COMMENT_ON_POST).
type CreateCommentParams struct {
	// Actor: Entity which authored the comment.
	Actor string `json:"actor"`
	// Object: The URN of the share or ugcPost that contains the comment.
	Object string `json:"object"`
	// Content: Array of content entities such as images to include in the comment.
	Content []json.RawMessage `json:"content,omitzero"`
	// Message: The comment message content including text and optional @-mentions.
	Message json.RawMessage `json:"message"`
	// TargetURN: The URN of the share, UGC post, or parent comment where the comment will be created.
	TargetURN string `json:"target_urn"`
	// ParentComment: For nested comments (replies), the URN of the parent comment being replied to.
	ParentComment string `json:"parent_comment,omitzero"`
}

// CreateComment executes LINKEDIN_CREATE_COMMENT_ON_POST (Create comment on LinkedIn post).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Actor) == "" {
		return ToolResult{}, nil, errors.New("linkedin: actor is required")
	}
	if strings.TrimSpace(in.Object) == "" {
		return ToolResult{}, nil, errors.New("linkedin: object is required")
	}
	if len(in.Message) == 0 {
		return ToolResult{}, nil, errors.New("linkedin: message is required")
	}
	if strings.TrimSpace(in.TargetURN) == "" {
		return ToolResult{}, nil, errors.New("linkedin: target_urn is required")
	}
	return c.execute(ctx, SlugCreateComment, in)
}

// CreatePostParams holds input parameters for [Client.CreatePost] (LINKEDIN_CREATE_LINKED_IN_POST).
type CreatePostParams struct {
	// Author: The URN of the LinkedIn member or organization creating the post.
	Author string `json:"author"`
	// Images: Images attaches 1 to 20 images as URN strings ([ImageFromURN]) or uploaded file objects ([ImageFromFile]); Composio documentation does not standardize one format, and LINKEDIN_INITIALIZE_IMAGE_UPLOAD produces image URNs.
	Images []ImageAttachment `json:"images,omitzero"`
	// Container: Container entity URN for posting within a specific container (e.g., 'urn:li:group:123456' for group posts).
	Container string `json:"container,omitzero"`
	// Commentary: The main text content of the post.
	Commentary string `json:"commentary"`
	// Visibility: Post visibility level accepted by LinkedIn (PUBLIC, CONNECTIONS, or LOGGED_IN).
	Visibility string `json:"visibility,omitzero"`
	// Distribution: Specifies distribution rules for the post, including feed distribution and targeting.
	Distribution json.RawMessage `json:"distribution,omitzero"`
	// LifecycleState: The state of the post.
	LifecycleState string `json:"lifecycleState,omitzero"`
	// ReshareContext: Context for resharing another post.
	ReshareContext json.RawMessage `json:"reshareContext,omitzero"`
	// ContentLandingPage: URL of the landing page that opens when the call-to-action button is clicked.
	ContentLandingPage string `json:"contentLandingPage,omitzero"`
	// ContentCallToActionLabel: Call-to-action button label accepted by LinkedIn (for example, APPLY, DOWNLOAD, LEARN_MORE, SIGN_UP, SUBSCRIBE, REGISTER, JOIN, ATTEND, REQUEST_DEMO, SEE_MORE, BUY_NOW, SHOP_NOW, or VIEW_QUOTE).
	ContentCallToActionLabel string `json:"contentCallToActionLabel,omitzero"`
	// IsReshareDisabledByAuthor: Set to true to prevent others from resharing this post.
	IsReshareDisabledByAuthor *bool `json:"isReshareDisabledByAuthor,omitzero"`
}

// CreatePost executes LINKEDIN_CREATE_LINKED_IN_POST (Create a LinkedIn post).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreatePost(ctx context.Context, in CreatePostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Author) == "" {
		return ToolResult{}, nil, errors.New("linkedin: author is required")
	}
	if strings.TrimSpace(in.Commentary) == "" {
		return ToolResult{}, nil, errors.New("linkedin: commentary is required")
	}
	return c.execute(ctx, SlugCreatePost, in)
}

// CreateVideoPostParams holds input parameters for [Client.CreateVideoPost] (LINKEDIN_CREATE_VIDEO_POST).
type CreateVideoPostParams struct {
	// Title: Optional title displayed with the video.
	Title string `json:"title,omitzero"`
	// VideoURN: URN of an uploaded LinkedIn video that is ready to publish.
	VideoURN string `json:"video_urn"`
	// Commentary: Text to publish with the video.
	Commentary string `json:"commentary"`
	// Visibility: Post visibility level accepted by LinkedIn (PUBLIC, CONNECTIONS, or LOGGED_IN).
	Visibility string `json:"visibility,omitzero"`
}

// CreateVideoPost executes LINKEDIN_CREATE_VIDEO_POST (Create video post).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateVideoPost(ctx context.Context, in CreateVideoPostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoURN) == "" {
		return ToolResult{}, nil, errors.New("linkedin: video_urn is required")
	}
	if strings.TrimSpace(in.Commentary) == "" {
		return ToolResult{}, nil, errors.New("linkedin: commentary is required")
	}
	return c.execute(ctx, SlugCreateVideoPost, in)
}

// DeleteCommentParams holds input parameters for [Client.DeleteComment] (LINKEDIN_DELETE_COMMENT).
type DeleteCommentParams struct {
	// Actor: The organization URN deleting the comment on its behalf.
	Actor string `json:"actor,omitzero"`
	// CommentID: The unique identifier of the LinkedIn comment to delete.
	CommentID string `json:"comment_id"`
	// EntityURN: The URN of the post containing the comment, such as a share or UGC post URN.
	EntityURN string `json:"entity_urn"`
}

// DeleteComment executes LINKEDIN_DELETE_COMMENT (Delete Comment).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("linkedin: comment_id is required")
	}
	if strings.TrimSpace(in.EntityURN) == "" {
		return ToolResult{}, nil, errors.New("linkedin: entity_urn is required")
	}
	return c.execute(ctx, SlugDeleteComment, in)
}

// DeleteSharePostParams holds input parameters for [Client.DeleteSharePost] (LINKEDIN_DELETE_LINKED_IN_POST).
type DeleteSharePostParams struct {
	// ShareID: Unique identifier of the LinkedIn share (post) to be deleted.
	ShareID string `json:"share_id"`
}

// DeleteSharePost executes LINKEDIN_DELETE_LINKED_IN_POST (Delete LinkedIn Post).
//
// Use [Client.DeletePost] as the default for posts identified by a full URN
// (urn:li:share:... or urn:li:ugcPost:...). Use DeleteSharePost only when you
// have a bare share ID (share_id) for the Composio share-deletion action, and
// avoid the legacy [Client.DeleteUGCPost] unless migrating older UGC URN code.
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeleteSharePost(ctx context.Context, in DeleteSharePostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ShareID) == "" {
		return ToolResult{}, nil, errors.New("linkedin: share_id is required")
	}
	return c.execute(ctx, SlugDeleteSharePost, in)
}

// DeletePostParams holds input parameters for [Client.DeletePost] (LINKEDIN_DELETE_POST).
type DeletePostParams struct {
	// PostURN: The URN of the post to delete.
	PostURN string `json:"post_urn"`
}

// DeletePost executes LINKEDIN_DELETE_POST (Delete Post).
//
// Prefer DeletePost over [Client.DeleteSharePost] and [Client.DeleteUGCPost]:
// it uses the current LinkedIn Posts API and accepts a full post URN
// (such as urn:li:share:... or urn:li:ugcPost:...). Use [Client.DeleteSharePost]
// only when you have a bare share_id, and avoid the deprecated [Client.DeleteUGCPost].
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeletePost(ctx context.Context, in DeletePostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PostURN) == "" {
		return ToolResult{}, nil, errors.New("linkedin: post_urn is required")
	}
	return c.execute(ctx, SlugDeletePost, in)
}

// DeleteUGCPostParams holds input parameters for [Client.DeleteUGCPost] (LINKEDIN_DELETE_UGC_POST).
type DeleteUGCPostParams struct {
	// UGCPostURN: The URN of the UGC post or share to delete.
	UGCPostURN string `json:"ugc_post_urn"`
}

// DeleteUGCPost executes LINKEDIN_DELETE_UGC_POST (Delete UGC Post (Legacy)).
//
// Targets the legacy LinkedIn UGC Posts API using a ugc_post_urn. For new code,
// prefer [Client.DeletePost] (current Posts API with post_urn) or
// [Client.DeleteSharePost] when deleting by bare share_id.
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio LinkedIn toolkit documentation. Prefer [Client.DeletePost].
func (c *Client) DeleteUGCPost(ctx context.Context, in DeleteUGCPostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UGCPostURN) == "" {
		return ToolResult{}, nil, errors.New("linkedin: ugc_post_urn is required")
	}
	return c.execute(ctx, SlugDeleteUGCPost, in)
}

// GetAdTargetingFacetsParams holds input parameters for [Client.GetAdTargetingFacets] (LINKEDIN_GET_AD_TARGETING_FACETS).
type GetAdTargetingFacetsParams struct {
}

// GetAdTargetingFacets executes LINKEDIN_GET_AD_TARGETING_FACETS (Get ad targeting facets).
func (c *Client) GetAdTargetingFacets(ctx context.Context, in GetAdTargetingFacetsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetAdTargetingFacets, in)
}

// GetAudienceCountsParams holds input parameters for [Client.GetAudienceCounts] (LINKEDIN_GET_AUDIENCE_COUNTS).
type GetAudienceCountsParams struct {
	// Q: Query type parameter.
	Q string `json:"q,omitzero"`
	// TargetingCriteria: Targeting criteria with URL-encoded URNs.
	TargetingCriteria string `json:"targetingCriteria"`
}

// GetAudienceCounts executes LINKEDIN_GET_AUDIENCE_COUNTS (Get audience counts).
func (c *Client) GetAudienceCounts(ctx context.Context, in GetAudienceCountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TargetingCriteria) == "" {
		return ToolResult{}, nil, errors.New("linkedin: targetingCriteria is required")
	}
	return c.execute(ctx, SlugGetAudienceCounts, in)
}

// GetCompanyInfoParams holds input parameters for [Client.GetCompanyInfo] (LINKEDIN_GET_COMPANY_INFO).
type GetCompanyInfoParams struct {
	// Role: Optional organization ACL role filter (for example, ADMINISTRATOR, CONTENT_ADMIN, ANALYST, or CURATOR).
	Role string `json:"role,omitzero"`
	// Count: The number of organization ACLs to return per page.
	Count *int64 `json:"count,omitzero"`
	// Start: The starting index for pagination, representing the number of initial ACLs to skip.
	Start *int64 `json:"start,omitzero"`
	// State: Optional organization ACL state filter (for example, APPROVED or REQUESTED).
	State string `json:"state,omitzero"`
}

// GetCompanyInfo executes LINKEDIN_GET_COMPANY_INFO (Get company info).
func (c *Client) GetCompanyInfo(ctx context.Context, in GetCompanyInfoParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetCompanyInfo, in)
}

// GetDocumentParams holds input parameters for [Client.GetDocument] (LINKEDIN_GET_DOCUMENT).
type GetDocumentParams struct {
	// DocumentURN: Full LinkedIn document URN or bare document identifier.
	DocumentURN string `json:"document_urn"`
}

// GetDocument executes LINKEDIN_GET_DOCUMENT (Get document).
func (c *Client) GetDocument(ctx context.Context, in GetDocumentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentURN) == "" {
		return ToolResult{}, nil, errors.New("linkedin: document_urn is required")
	}
	return c.execute(ctx, SlugGetDocument, in)
}

// GetGroupDefinitionParams holds input parameters for [Client.GetGroupDefinition] (LINKEDIN_GET_GROUP_DEFINITION).
type GetGroupDefinitionParams struct {
	// GroupID: The positive numeric identifier of the LinkedIn group.
	GroupID string `json:"group_id"`
}

// GetGroupDefinition executes LINKEDIN_GET_GROUP_DEFINITION (Get group definition).
func (c *Client) GetGroupDefinition(ctx context.Context, in GetGroupDefinitionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GroupID) == "" {
		return ToolResult{}, nil, errors.New("linkedin: group_id is required")
	}
	return c.execute(ctx, SlugGetGroupDefinition, in)
}

// GetImageParams holds input parameters for [Client.GetImage] (LINKEDIN_GET_IMAGE).
type GetImageParams struct {
	// ImageURN: The image URN identifier.
	ImageURN string `json:"image_urn"`
}

// GetImage executes LINKEDIN_GET_IMAGE (Get image details).
func (c *Client) GetImage(ctx context.Context, in GetImageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ImageURN) == "" {
		return ToolResult{}, nil, errors.New("linkedin: image_urn is required")
	}
	return c.execute(ctx, SlugGetImage, in)
}

// GetImagesParams holds input parameters for [Client.GetImages] (LINKEDIN_GET_IMAGES).
type GetImagesParams struct {
	// IDs: List of image URNs to retrieve.
	IDs []string `json:"ids"`
}

// GetImages executes LINKEDIN_GET_IMAGES (Get images).
func (c *Client) GetImages(ctx context.Context, in GetImagesParams) (ToolResult, *composio.Response, error) {
	if len(in.IDs) == 0 {
		return ToolResult{}, nil, errors.New("linkedin: ids is required")
	}
	return c.execute(ctx, SlugGetImages, in)
}

// GetMyInfoParams holds input parameters for [Client.GetMyInfo] (LINKEDIN_GET_MY_INFO).
type GetMyInfoParams struct {
}

// GetMyInfo executes LINKEDIN_GET_MY_INFO (Get my info).
func (c *Client) GetMyInfo(ctx context.Context, in GetMyInfoParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetMyInfo, in)
}

// GetNetworkSizeParams holds input parameters for [Client.GetNetworkSize] (LINKEDIN_GET_NETWORK_SIZE).
type GetNetworkSizeParams struct {
	// EdgeType: The type of network relationship to count.
	EdgeType string `json:"edge_type,omitzero"`
	// OrganizationID: The unique identifier for the LinkedIn organization.
	OrganizationID string `json:"organization_id"`
}

// GetNetworkSize executes LINKEDIN_GET_NETWORK_SIZE (Get network size).
func (c *Client) GetNetworkSize(ctx context.Context, in GetNetworkSizeParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.OrganizationID) == "" {
		return ToolResult{}, nil, errors.New("linkedin: organization_id is required")
	}
	return c.execute(ctx, SlugGetNetworkSize, in)
}

// GetOrgPageStatsParams holds input parameters for [Client.GetOrgPageStats] (LINKEDIN_GET_ORG_PAGE_STATS).
type GetOrgPageStatsParams struct {
	// Organization: Organization URN in format urn:li:organization:{id}.
	Organization string `json:"organization"`
	// TimeRangeEnd: Inclusive ending timestamp in milliseconds since epoch.
	TimeRangeEnd *int64 `json:"timeRangeEnd,omitzero"`
	// TimeRangeStart: Exclusive starting timestamp in milliseconds since epoch.
	TimeRangeStart *int64 `json:"timeRangeStart,omitzero"`
	// TimeGranularityType: Time bucket granularity for statistics (DAY or MONTH).
	TimeGranularityType string `json:"timeGranularityType,omitzero"`
}

// GetOrgPageStats executes LINKEDIN_GET_ORG_PAGE_STATS (Get organization page statistics).
func (c *Client) GetOrgPageStats(ctx context.Context, in GetOrgPageStatsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Organization) == "" {
		return ToolResult{}, nil, errors.New("linkedin: organization is required")
	}
	return c.execute(ctx, SlugGetOrgPageStats, in)
}

// GetPersonParams holds input parameters for [Client.GetPerson] (LINKEDIN_GET_PERSON).
type GetPersonParams struct {
	// PersonID: The unique identifier of the LinkedIn member.
	PersonID string `json:"person_id"`
}

// GetPerson executes LINKEDIN_GET_PERSON (Get person profile).
func (c *Client) GetPerson(ctx context.Context, in GetPersonParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PersonID) == "" {
		return ToolResult{}, nil, errors.New("linkedin: person_id is required")
	}
	return c.execute(ctx, SlugGetPerson, in)
}

// GetPostContentParams holds input parameters for [Client.GetPostContent] (LINKEDIN_GET_POST_CONTENT).
type GetPostContentParams struct {
	// PostID: Post URN identifier in the format 'urn:li:ugcPost:{id}' or 'urn:li:share:{id}'.
	PostID string `json:"post_id"`
}

// GetPostContent executes LINKEDIN_GET_POST_CONTENT (Get post content).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) GetPostContent(ctx context.Context, in GetPostContentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PostID) == "" {
		return ToolResult{}, nil, errors.New("linkedin: post_id is required")
	}
	return c.execute(ctx, SlugGetPostContent, in)
}

// GetShareStatsParams holds input parameters for [Client.GetShareStats] (LINKEDIN_GET_SHARE_STATS).
type GetShareStatsParams struct {
	// TimeIntervals: Time-bound statistics filter in RestLi 2.0 format specifying timeRange and timeGranularityType.
	TimeIntervals string `json:"time_intervals,omitzero"`
	// OrganizationalEntity: The URN of the organization to retrieve share statistics for.
	OrganizationalEntity string `json:"organizational_entity"`
}

// GetShareStats executes LINKEDIN_GET_SHARE_STATS (Get share statistics).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) GetShareStats(ctx context.Context, in GetShareStatsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.OrganizationalEntity) == "" {
		return ToolResult{}, nil, errors.New("linkedin: organizational_entity is required")
	}
	return c.execute(ctx, SlugGetShareStats, in)
}

// GetVideosParams holds input parameters for [Client.GetVideos] (LINKEDIN_GET_VIDEOS).
type GetVideosParams struct {
	// VideoIDs: List of video URNs for batch retrieval (e.g., ['urn:li:video:C4D10AQE9WE5n4uJKUg', 'urn:li:video:C5F10AQElP1fVH1Ke6g']); mutually exclusive with video_urn.
	VideoIDs []string `json:"video_ids,omitzero"`
	// VideoURN: Single video URN to retrieve (e.g., 'urn:li:video:C4E10AQGUkQY7trgh-Q'). Use this for single video retrieval. Mutually exclusive with 'video_ids'.
	VideoURN string `json:"video_urn,omitzero"`
}

// GetVideos executes LINKEDIN_GET_VIDEOS (Get videos).
func (c *Client) GetVideos(ctx context.Context, in GetVideosParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetVideos, in)
}

// InitializeDocumentUploadParams holds input parameters for [Client.InitializeDocumentUpload] (LINKEDIN_INITIALIZE_DOCUMENT_UPLOAD).
type InitializeDocumentUploadParams struct {
	// Owner: Owner URN (person or organization) that will own the uploaded document.
	Owner string `json:"owner"`
}

// InitializeDocumentUpload executes LINKEDIN_INITIALIZE_DOCUMENT_UPLOAD (Initialize document upload).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InitializeDocumentUpload(ctx context.Context, in InitializeDocumentUploadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Owner) == "" {
		return ToolResult{}, nil, errors.New("linkedin: owner is required")
	}
	return c.execute(ctx, SlugInitializeDocumentUpload, in)
}

// InitializeImageUploadParams holds input parameters for [Client.InitializeImageUpload] (LINKEDIN_INITIALIZE_IMAGE_UPLOAD).
type InitializeImageUploadParams struct {
	// Owner: Owner URN (person or organization) that will own the uploaded image.
	Owner string `json:"owner"`
}

// InitializeImageUpload executes LINKEDIN_INITIALIZE_IMAGE_UPLOAD (Initialize image upload).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InitializeImageUpload(ctx context.Context, in InitializeImageUploadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Owner) == "" {
		return ToolResult{}, nil, errors.New("linkedin: owner is required")
	}
	return c.execute(ctx, SlugInitializeImageUpload, in)
}

// ListReactionsParams holds input parameters for [Client.ListReactions] (LINKEDIN_LIST_REACTIONS).
type ListReactionsParams struct {
	// Sort: Sort order for reactions (RELEVANCE or CHRONOLOGICAL).
	Sort string `json:"sort,omitzero"`
	// Count: Number of reactions to return per page.
	Count *int64 `json:"count,omitzero"`
	// Start: Starting index for pagination (number of reactions to skip).
	Start *int64 `json:"start,omitzero"`
	// Entity: The URN of the entity (share, post, or comment) to get reactions for.
	Entity string `json:"entity"`
}

// ListReactions executes LINKEDIN_LIST_REACTIONS (List reactions on entity).
func (c *Client) ListReactions(ctx context.Context, in ListReactionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Entity) == "" {
		return ToolResult{}, nil, errors.New("linkedin: entity is required")
	}
	return c.execute(ctx, SlugListReactions, in)
}

// RegisterImageUploadParams holds input parameters for [Client.RegisterImageUpload] (LINKEDIN_REGISTER_IMAGE_UPLOAD).
type RegisterImageUploadParams struct {
	// Recipe: The digital media recipe URN specifying the processing recipe for the image.
	Recipe string `json:"recipe,omitzero"`
	// OwnerURN: URN of the owner entity that will own the uploaded image.
	OwnerURN string `json:"owner_urn"`
	// SupportedUploadMechanism: Array of supported upload mechanisms.
	SupportedUploadMechanism []json.RawMessage `json:"supported_upload_mechanism,omitzero"`
}

// RegisterImageUpload executes LINKEDIN_REGISTER_IMAGE_UPLOAD (Register image upload).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio LinkedIn toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) RegisterImageUpload(ctx context.Context, in RegisterImageUploadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.OwnerURN) == "" {
		return ToolResult{}, nil, errors.New("linkedin: owner_urn is required")
	}
	return c.execute(ctx, SlugRegisterImageUpload, in)
}

// SearchAdTargetingEntitiesParams holds input parameters for [Client.SearchAdTargetingEntities] (LINKEDIN_SEARCH_AD_TARGETING_ENTITIES).
type SearchAdTargetingEntitiesParams struct {
	// Count: Maximum number of results to return per page.
	Count *int64 `json:"count,omitzero"`
	// Facet: Ad targeting facet URN specifying the entity type to search (e.g., 'urn:li:adTargetingFacet:locations' for geographic locations).
	Facet string `json:"facet"`
	// Query: Search query string to find targeting entities (e.g., 'united states', 'software engineer', 'technology').
	Query string `json:"query"`
	// Start: Starting index for pagination, representing the number of initial results to skip.
	Start *int64 `json:"start,omitzero"`
	// QueryVersion: Query version for the search request.
	QueryVersion string `json:"queryVersion,omitzero"`
}

// SearchAdTargetingEntities executes LINKEDIN_SEARCH_AD_TARGETING_ENTITIES (Search ad targeting entities).
func (c *Client) SearchAdTargetingEntities(ctx context.Context, in SearchAdTargetingEntitiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Facet) == "" {
		return ToolResult{}, nil, errors.New("linkedin: facet is required")
	}
	if strings.TrimSpace(in.Query) == "" {
		return ToolResult{}, nil, errors.New("linkedin: query is required")
	}
	return c.execute(ctx, SlugSearchAdTargetingEntities, in)
}

// UploadDocumentParams holds input parameters for [Client.UploadDocument] (LINKEDIN_UPLOAD_DOCUMENT).
type UploadDocumentParams struct {
	// File: A file the caller hands IN.
	File json.RawMessage `json:"file,omitzero"`
	// DocumentURL: Public HTTP or HTTPS URL of a PDF, DOC, DOCX, PPT, or PPTX document.
	DocumentURL string `json:"document_url,omitzero"`
}

// UploadDocument executes LINKEDIN_UPLOAD_DOCUMENT (Upload document).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadDocument(ctx context.Context, in UploadDocumentParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUploadDocument, in)
}

// UploadImageParams holds input parameters for [Client.UploadImage] (LINKEDIN_UPLOAD_IMAGE).
type UploadImageParams struct {
	// File: JPEG, PNG, or GIF image bytes to upload.
	File json.RawMessage `json:"file"`
}

// UploadImage executes LINKEDIN_UPLOAD_IMAGE (Upload image).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadImage(ctx context.Context, in UploadImageParams) (ToolResult, *composio.Response, error) {
	if len(in.File) == 0 {
		return ToolResult{}, nil, errors.New("linkedin: file is required")
	}
	return c.execute(ctx, SlugUploadImage, in)
}

// UploadVideoParams holds input parameters for [Client.UploadVideo] (LINKEDIN_UPLOAD_VIDEO).
type UploadVideoParams struct {
	// File: A file the caller hands IN.
	File json.RawMessage `json:"file,omitzero"`
	// VideoURL: Public HTTP or HTTPS URL of an MP4 video.
	VideoURL string `json:"video_url,omitzero"`
}

// UploadVideo executes LINKEDIN_UPLOAD_VIDEO (Upload video).
//
// This operation publishes, comments, sends a message, uploads, or deletes
// external content and is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadVideo(ctx context.Context, in UploadVideoParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUploadVideo, in)
}

// WhoAmIParams holds input parameters for [Client.WhoAmI] (LINKEDIN_WHO_AM_I).
type WhoAmIParams struct {
}

// WhoAmI executes LINKEDIN_WHO_AM_I (Who Am I).
func (c *Client) WhoAmI(ctx context.Context, in WhoAmIParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugWhoAmI, in)
}
