package youtube

import (
	"bytes"
	"context"
	"crypto/md5" //nolint:gosec // Composio Files.RequestUpload requires an MD5 checksum.
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Video privacy status values accepted by [Client.UploadVideoStream].
const (
	// PrivacyPrivate restricts the video to the uploader and explicitly shared users.
	// It is the default used by [Client.UploadVideoStream] when PrivacyStatus is omitted.
	PrivacyPrivate = "private"
	// PrivacyUnlisted makes the video reachable by direct link without listing it publicly.
	PrivacyUnlisted = "unlisted"
	// PrivacyPublic publishes the video publicly on the channel.
	PrivacyPublic = "public"
)

// YouTube API operational limits enforced by high-level helpers.
const (
	// MaxVideoStatsBatchSize is the maximum number of video IDs accepted per
	// YOUTUBE_BATCH_GET_VIDEO_STATS call. [Client.VideoStats] splits larger
	// slices into chunks of this size without dropping any ID.
	MaxVideoStatsBatchSize = 50
	// MaxCaptionBytes is the 100 MiB file size ceiling enforced by YouTube for
	// caption uploads via YOUTUBE_UPLOAD_CAPTION_TRACK.
	MaxCaptionBytes int64 = 100 * 1024 * 1024
)

// Exported sentinel errors returned by high-level YouTube helpers.
var (
	// ErrInvalidPrivacyStatus is returned by [Client.UploadVideoStream] when
	// PrivacyStatus is not empty, "private", "unlisted", or "public".
	ErrInvalidPrivacyStatus = errors.New("youtube: privacy status must be private, unlisted, or public")
	// ErrInvalidThumbnailURL is returned by [Client.SetThumbnail] when the
	// thumbnail URL is empty, malformed, uses an unsupported scheme, or contains
	// control characters.
	ErrInvalidThumbnailURL = errors.New("youtube: thumbnail URL must be a valid https URL")
	// ErrRepeatedPageToken is returned by [Client.ListComments] when the
	// upstream API repeats a pagination cursor. Already-fetched comments are
	// returned alongside this error.
	ErrRepeatedPageToken = errors.New("youtube: pagination cursor repeated")
	// ErrCaptionTooLarge is returned by [Client.UploadCaption] when the caption
	// stream exceeds [MaxCaptionBytes] (100 MiB).
	ErrCaptionTooLarge = errors.New("youtube: caption file exceeds 100 MiB limit")
	// ErrMissingResultField is returned by high-level helpers when a tool
	// execution succeeds without an essential identifier in the response.
	ErrMissingResultField = errors.New("youtube: tool response missing essential field")
)

// seekTempFile rewinds a temporary spool file to offset 0. It is a package
// variable so tests can exercise seek failures deterministically.
var seekTempFile = func(f *os.File) error {
	_, err := f.Seek(0, io.SeekStart)
	return err
}

// uploadedFileRef is the Composio file descriptor sent to YouTube upload tools
// after [composio.FilesService.RequestUpload] and PutPresigned.
type uploadedFileRef struct {
	// Name is the original filename.
	Name string `json:"name"`
	// MIMEType is the file MIME type.
	MIMEType string `json:"mimetype"`
	// S3Key is the Composio storage key.
	S3Key string `json:"s3key"`
}

// UploadVideoStreamInput configures [Client.UploadVideoStream].
type UploadVideoStreamInput struct {
	// FileName is the video filename sent to Composio storage (required).
	FileName string
	// MIMEType is the video MIME type, such as "video/mp4" (required).
	MIMEType string
	// Body supplies the video bytes to upload in a stream (required).
	Body io.Reader
	// ContentLength is the optional byte length of Body. When positive and the
	// actual stream size differs, UploadVideoStream fails before uploading.
	ContentLength int64
	// MD5 is the optional hex-encoded MD5 digest of Body.
	MD5 string
	// Title is the video title (required). Sent verbatim without trimming.
	Title string
	// Description is the video description. Sent verbatim without trimming.
	Description string
	// CategoryID is the YouTube video category ID, such as "22" (required).
	CategoryID string
	// Tags is the optional list of discovery tags.
	Tags []string
	// PrivacyStatus controls video visibility ("private", "unlisted", or
	// "public"). When empty, defaults to [PrivacyPrivate] ("private").
	PrivacyStatus string
	// UseMultipart selects YOUTUBE_MULTIPART_UPLOAD_VIDEO instead of
	// YOUTUBE_UPLOAD_VIDEO.
	UseMultipart bool
}

// UploadVideoStreamResult reports the uploaded video metadata returned by
// [Client.UploadVideoStream].
type UploadVideoStreamResult struct {
	// VideoID is the created YouTube video ID.
	VideoID string
	// Title is the video title reported by YouTube (falls back to input Title).
	Title string
	// PrivacyStatus is the privacy status reported by YouTube in the tool
	// response when present.
	PrivacyStatus string
	// S3Key is the Composio storage key assigned to the uploaded file.
	S3Key string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by the tool.
	Raw json.RawMessage
}

// String returns a redacted summary of r without raw payload contents.
func (r UploadVideoStreamResult) String() string {
	return fmt.Sprintf("youtube.UploadVideoStreamResult{video_id=%q, privacy=%q, log_id=%q}", r.VideoID, r.PrivacyStatus, r.LogID)
}

// UploadVideoStream streams Body to Composio storage without buffering the full
// file in memory and uploads it to YouTube via YOUTUBE_UPLOAD_VIDEO (or
// YOUTUBE_MULTIPART_UPLOAD_VIDEO when UseMultipart is true).
//
// When PrivacyStatus is empty, it always defaults to [PrivacyPrivate] ("private").
// This write operation is never retried automatically.
func (c *Client) UploadVideoStream(ctx context.Context, in UploadVideoStreamInput) (UploadVideoStreamResult, error) {
	var out UploadVideoStreamResult
	fileName := strings.TrimSpace(in.FileName)
	mimeType := strings.TrimSpace(in.MIMEType)
	categoryID := strings.TrimSpace(in.CategoryID)
	if fileName == "" || hasControlChar(fileName) {
		return out, errors.New("youtube: valid upload file name is required")
	}
	if mimeType == "" || hasControlChar(mimeType) {
		return out, errors.New("youtube: valid upload MIME type is required")
	}
	if in.Body == nil {
		return out, errors.New("youtube: upload body reader is required")
	}
	if in.ContentLength < 0 {
		return out, errors.New("youtube: upload content length must not be negative")
	}
	if strings.TrimSpace(in.Title) == "" {
		return out, errors.New("youtube: video title is required")
	}
	if strings.TrimSpace(in.Description) == "" {
		return out, errors.New("youtube: video description is required")
	}
	if categoryID == "" || hasControlChar(categoryID) {
		return out, errors.New("youtube: valid video category ID is required")
	}

	privacy := strings.ToLower(strings.TrimSpace(in.PrivacyStatus))
	if privacy == "" {
		privacy = PrivacyPrivate
	}
	if privacy != PrivacyPrivate && privacy != PrivacyUnlisted && privacy != PrivacyPublic {
		return out, ErrInvalidPrivacyStatus
	}

	uploadReader, md5Hex, contentLen, cleanup, err := prepareUploadStream(in.Body, strings.TrimSpace(in.MD5), in.ContentLength, 0)
	if cleanup != nil {
		defer cleanup()
	}
	if err != nil {
		return out, err
	}

	toolSlug := SlugUploadVideo
	if in.UseMultipart {
		toolSlug = SlugMultipartUploadVideo
	}

	s3Key, err := c.uploadToComposioStorage(ctx, fileName, mimeType, md5Hex, contentLen, toolSlug, uploadReader)
	if err != nil {
		return out, err
	}
	out.S3Key = s3Key

	fileRef := marshalFileRef(uploadedFileRef{
		Name:     fileName,
		MIMEType: mimeType,
		S3Key:    s3Key,
	})

	tags := in.Tags
	if tags == nil {
		tags = []string{}
	}

	var toolRes ToolResult
	if in.UseMultipart {
		toolRes, _, err = c.MultipartUploadVideo(ctx, MultipartUploadVideoParams{
			Title:         in.Title,
			Description:   in.Description,
			CategoryID:    categoryID,
			PrivacyStatus: privacy,
			Tags:          tags,
			VideoFile:     fileRef,
		})
	} else {
		toolRes, _, err = c.UploadVideo(ctx, UploadVideoParams{
			Title:         in.Title,
			Description:   in.Description,
			CategoryID:    categoryID,
			PrivacyStatus: privacy,
			Tags:          tags,
			VideoFilePath: fileRef,
		})
	}
	out.LogID = toolRes.LogID
	out.Raw = toolRes.Data
	if err != nil {
		return out, err
	}

	obj, ok := parseObjectResponse(toolRes.Data, "video", "data", "response_data")
	if !ok {
		return out, ErrUnrecognizedResponse
	}

	out.VideoID = firstString(obj, "id", "video_id", "videoId")
	out.Title = extractTitle(obj)
	if out.Title == "" {
		out.Title = in.Title
	}
	out.PrivacyStatus = extractPrivacyStatus(obj)
	if out.VideoID == "" {
		return out, fmt.Errorf("%w: video id (the video may already exist on YouTube; check before retrying)", ErrMissingResultField)
	}
	return out, nil
}

// SetThumbnailInput configures [Client.SetThumbnail].
type SetThumbnailInput struct {
	// VideoID is the YouTube video ID to update (required).
	VideoID string
	// ThumbnailURL is the publicly accessible https URL of the thumbnail image
	// (JPG, PNG, or GIF under 2 MiB; http is permitted only for local test hosts).
	ThumbnailURL string
}

// SetThumbnailResult reports the outcome of [Client.SetThumbnail].
type SetThumbnailResult struct {
	// VideoID is the updated video ID.
	VideoID string
	// ThumbnailURL is the thumbnail URL submitted to YouTube.
	ThumbnailURL string
	// Thumbnails holds the thumbnails JSON object returned by YouTube when present.
	Thumbnails json.RawMessage
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by the tool.
	Raw json.RawMessage
}

// String returns a redacted summary of r without raw payload contents.
func (r SetThumbnailResult) String() string {
	return fmt.Sprintf("youtube.SetThumbnailResult{video_id=%q, log_id=%q}", r.VideoID, r.LogID)
}

// SetThumbnail updates a video's custom thumbnail via YOUTUBE_UPDATE_THUMBNAIL.
// This write operation is never retried automatically.
func (c *Client) SetThumbnail(ctx context.Context, in SetThumbnailInput) (SetThumbnailResult, error) {
	var out SetThumbnailResult
	videoID := strings.TrimSpace(in.VideoID)
	thumbURL := strings.TrimSpace(in.ThumbnailURL)
	if videoID == "" || hasControlChar(videoID) {
		return out, errors.New("youtube: valid video ID is required")
	}
	if err := validateThumbnailURL(thumbURL); err != nil {
		return out, err
	}

	out.VideoID = videoID
	out.ThumbnailURL = thumbURL

	toolRes, _, err := c.UpdateThumbnail(ctx, UpdateThumbnailParams{
		VideoID:      videoID,
		ThumbnailURL: thumbURL,
	})
	out.LogID = toolRes.LogID
	out.Raw = toolRes.Data
	if err != nil {
		return out, err
	}

	obj, ok := parseObjectResponse(toolRes.Data, "data", "response_data")
	if !ok {
		return out, ErrUnrecognizedResponse
	}

	if itemsRaw, hasItems := obj["items"]; hasItems {
		var items []json.RawMessage
		if err := json.Unmarshal(itemsRaw, &items); err != nil {
			return out, fmt.Errorf("youtube: decode thumbnail items: %w", err)
		}
		if len(items) > 0 {
			out.Thumbnails = items[0]
		}
		return out, nil
	}
	if thumbs, hasThumbs := obj["thumbnails"]; hasThumbs {
		out.Thumbnails = thumbs
		return out, nil
	}
	if _, hasDefault := obj["default"]; hasDefault {
		out.Thumbnails = toolRes.Data
		return out, nil
	}
	if firstString(obj, "kind", "etag", "status", "url", "videoId", "video_id") != "" {
		return out, nil
	}
	return out, ErrUnrecognizedResponse
}

// VideoStatsInput configures [Client.VideoStats].
type VideoStatsInput struct {
	// VideoIDs is the list of YouTube video IDs to inspect (required).
	// Slices larger than [MaxVideoStatsBatchSize] (50) are automatically split
	// across multiple YOUTUBE_BATCH_GET_VIDEO_STATS calls without losing any ID.
	VideoIDs []string
	// Parts selects the video resource parts to request. When empty, defaults
	// to ["id", "snippet", "statistics", "contentDetails"].
	Parts []string
	// OnBehalfOfContentOwner is the optional CMS content owner parameter.
	OnBehalfOfContentOwner string
}

// VideoStatsItem holds normalized metrics and basic metadata for one video
// returned by [Client.VideoStats].
type VideoStatsItem struct {
	// ID is the YouTube video ID.
	ID string
	// Title is the video title when snippet was returned.
	Title string
	// ChannelID is the channel ID when snippet was returned.
	ChannelID string
	// ChannelTitle is the channel display title when snippet was returned.
	ChannelTitle string
	// PublishedAt is the publication timestamp string when snippet was returned.
	PublishedAt string
	// Duration is the ISO 8601 duration when contentDetails was returned.
	Duration string
	// ViewCount is the reported view count, or nil when omitted by YouTube.
	ViewCount *int64
	// LikeCount is the reported like count, or nil when hidden or omitted by YouTube.
	LikeCount *int64
	// CommentCount is the reported comment count, or nil when comments are disabled or omitted.
	CommentCount *int64
	// Raw preserves the original JSON object for this video item.
	Raw json.RawMessage
}

// VideoStatsResult holds aggregated video statistics across all batches
// executed by [Client.VideoStats].
type VideoStatsResult struct {
	// Videos contains all decoded video statistics items in batch order.
	Videos []VideoStatsItem
	// Missing lists requested video IDs that were not returned by YouTube (for
	// example removed or private videos), preserving the first-seen request order.
	Missing []string
	// LogIDs records the Composio execution log ID of each batch call.
	LogIDs []string
	// Raw records the original JSON response payload of each batch call.
	Raw []json.RawMessage
}

// VideoStats retrieves statistics and basic metadata for any number of videos
// by splitting unique VideoIDs into chunks of at most [MaxVideoStatsBatchSize]
// (50) and invoking YOUTUBE_BATCH_GET_VIDEO_STATS for each chunk.
//
// Duplicate IDs in VideoIDs are deduplicated while preserving first-seen order
// so correspondence with Missing is never lost. Requested IDs absent from the
// API response (such as removed or private videos) are reported in Missing.
// If a later batch fails, already-collected videos, Missing IDs from completed
// batches, LogIDs, and Raw payloads are returned alongside the error.
func (c *Client) VideoStats(ctx context.Context, in VideoStatsInput) (VideoStatsResult, error) {
	var out VideoStatsResult
	if len(in.VideoIDs) == 0 {
		return out, errors.New("youtube: at least one video ID is required")
	}

	uniqueIDs := make([]string, 0, len(in.VideoIDs))
	seenIDs := make(map[string]struct{}, len(in.VideoIDs))
	for i, rawID := range in.VideoIDs {
		id := strings.TrimSpace(rawID)
		if id == "" || hasControlChar(id) {
			return out, fmt.Errorf("youtube: video ID at index %d is invalid", i)
		}
		if _, dup := seenIDs[id]; dup {
			continue
		}
		seenIDs[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}

	parts := "id,snippet,statistics,contentDetails"
	if len(in.Parts) > 0 {
		cleanedParts := make([]string, 0, len(in.Parts))
		for i, rawPart := range in.Parts {
			p := strings.TrimSpace(rawPart)
			if p == "" || hasControlChar(p) {
				return out, fmt.Errorf("youtube: part at index %d is invalid", i)
			}
			cleanedParts = append(cleanedParts, p)
		}
		parts = strings.Join(cleanedParts, ",")
	}

	owner := strings.TrimSpace(in.OnBehalfOfContentOwner)
	returnedIDs := make(map[string]struct{}, len(uniqueIDs))
	for start := 0; start < len(uniqueIDs); start += MaxVideoStatsBatchSize {
		end := start + MaxVideoStatsBatchSize
		if end > len(uniqueIDs) {
			end = len(uniqueIDs)
		}
		chunk := uniqueIDs[start:end]

		toolRes, _, err := c.BatchGetVideoStats(ctx, BatchGetVideoStatsParams{
			ID:                     chunk,
			Part:                   parts,
			OnBehalfOfContentOwner: owner,
		})
		out.LogIDs = append(out.LogIDs, toolRes.LogID)
		out.Raw = append(out.Raw, toolRes.Data)
		if err != nil {
			return out, err
		}

		items, err := parseVideoStatsPage(toolRes.Data)
		if err != nil {
			return out, err
		}
		for _, item := range items {
			returnedIDs[item.ID] = struct{}{}
		}
		for _, reqID := range chunk {
			if _, ok := returnedIDs[reqID]; !ok {
				out.Missing = append(out.Missing, reqID)
			}
		}
		out.Videos = append(out.Videos, items...)
	}

	return out, nil
}

// ListCommentsInput configures [Client.ListComments].
type ListCommentsInput struct {
	// VideoID lists comment threads for a specific video.
	// Mutually exclusive with ChannelID and AllThreadsRelatedToChannelID.
	VideoID string
	// ChannelID lists comment threads associated with a specific channel.
	// Mutually exclusive with VideoID and AllThreadsRelatedToChannelID.
	ChannelID string
	// AllThreadsRelatedToChannelID lists all comment threads related to a
	// channel (including its videos).
	AllThreadsRelatedToChannelID string
	// Order controls sorting ("time" or "relevance").
	Order string
	// SearchTerms filters comments matching the given search query.
	SearchTerms string
	// ModerationStatus filters comments by moderation status.
	ModerationStatus string
	// PageToken is the optional initial pagination cursor.
	PageToken string
	// PageSize is the optional maxResults per page (1 to 100).
	PageSize int64
	// MaxPages limits how many pages are fetched. When <= 0, defaults to 1.
	MaxPages int
	// MaxComments optionally caps the total number of returned threads.
	MaxComments int
}

// CommentThread holds normalized fields for a top-level YouTube comment thread
// returned by [Client.ListComments].
type CommentThread struct {
	// ThreadID is the comment thread ID.
	ThreadID string
	// TopLevelCommentID is the top-level comment ID (used as ParentID in [Client.ReplyComment]).
	TopLevelCommentID string
	// VideoID is the associated video ID when present.
	VideoID string
	// AuthorDisplayName is the comment author display name when present.
	AuthorDisplayName string
	// TextOriginal is the original comment text when present.
	TextOriginal string
	// TextDisplay is the rendered comment text when present.
	TextDisplay string
	// LikeCount is the number of likes on the top-level comment.
	LikeCount int64
	// TotalReplyCount is the number of replies in the thread.
	TotalReplyCount int64
	// PublishedAt is the publication timestamp string.
	PublishedAt string
	// Raw preserves the original JSON object for this thread.
	Raw json.RawMessage
}

// ListCommentsResult holds paginated comment threads returned by
// [Client.ListComments].
type ListCommentsResult struct {
	// Comments contains all fetched comment threads across pages.
	Comments []CommentThread
	// NextPageToken is the cursor for the next page when pagination stopped on
	// a complete page boundary. When Truncated is true (MaxComments cut inside
	// the last page), NextPageToken is cleared so callers do not skip omitted
	// comments.
	NextPageToken string
	// Truncated is true when MaxComments cut the last fetched page before its
	// end, dropping remaining items from that page.
	Truncated bool
	// PagesFetched is the number of pages successfully read.
	PagesFetched int
	// LogIDs records the Composio execution log ID of each page request.
	LogIDs []string
	// Raw records the original JSON response payload of each page request.
	Raw []json.RawMessage
}

// ListComments fetches comment threads via YOUTUBE_LIST_COMMENT_THREADS2 across
// one or more pages up to MaxPages (default 1) and MaxComments.
//
// If the upstream API repeats a pagination cursor, ListComments stops
// immediately and returns the threads already read alongside
// [ErrRepeatedPageToken].
func (c *Client) ListComments(ctx context.Context, in ListCommentsInput) (ListCommentsResult, error) {
	var out ListCommentsResult
	videoID := strings.TrimSpace(in.VideoID)
	channelID := strings.TrimSpace(in.ChannelID)
	allThreadsID := strings.TrimSpace(in.AllThreadsRelatedToChannelID)

	selectors := 0
	if videoID != "" {
		selectors++
	}
	if channelID != "" {
		selectors++
	}
	if allThreadsID != "" {
		selectors++
	}
	if selectors == 0 {
		return out, errors.New("youtube: one of VideoID, ChannelID, or AllThreadsRelatedToChannelID is required")
	}
	if selectors > 1 {
		return out, errors.New("youtube: VideoID, ChannelID, and AllThreadsRelatedToChannelID are mutually exclusive")
	}
	if in.PageSize < 0 {
		return out, errors.New("youtube: PageSize must not be negative")
	}
	if in.MaxPages < 0 {
		return out, errors.New("youtube: MaxPages must not be negative")
	}
	if in.MaxComments < 0 {
		return out, errors.New("youtube: MaxComments must not be negative")
	}

	maxPages := in.MaxPages
	if maxPages <= 0 {
		maxPages = 1
	}

	pageToken := strings.TrimSpace(in.PageToken)
	seenTokens := make(map[string]struct{})
	if pageToken != "" {
		seenTokens[pageToken] = struct{}{}
	}

	for page := 0; page < maxPages; page++ {
		params := ListCommentThreadsParams{
			Part:                         "snippet,replies",
			VideoID:                      videoID,
			ChannelID:                    channelID,
			AllThreadsRelatedToChannelID: allThreadsID,
			Order:                        strings.TrimSpace(in.Order),
			SearchTerms:                  in.SearchTerms,
			ModerationStatus:             strings.TrimSpace(in.ModerationStatus),
			PageToken:                    pageToken,
		}
		if in.PageSize > 0 {
			ps := in.PageSize
			params.MaxResults = &ps
		}

		toolRes, _, err := c.ListCommentThreads(ctx, params)
		out.LogIDs = append(out.LogIDs, toolRes.LogID)
		out.Raw = append(out.Raw, toolRes.Data)
		if err != nil {
			return out, err
		}

		threads, nextToken, err := parseCommentThreadsPage(toolRes.Data)
		if err != nil {
			return out, err
		}
		out.PagesFetched++

		if in.MaxComments > 0 && len(out.Comments)+len(threads) >= in.MaxComments {
			remaining := in.MaxComments - len(out.Comments)
			out.Comments = append(out.Comments, threads[:remaining]...)
			if remaining < len(threads) {
				out.Truncated = true
				out.NextPageToken = ""
			} else {
				out.NextPageToken = nextToken
			}
			return out, nil
		}
		out.Comments = append(out.Comments, threads...)
		out.NextPageToken = nextToken

		if nextToken == "" {
			return out, nil
		}
		if _, repeated := seenTokens[nextToken]; repeated {
			return out, ErrRepeatedPageToken
		}
		seenTokens[nextToken] = struct{}{}
		pageToken = nextToken
	}

	return out, nil
}

// ReplyCommentInput configures [Client.ReplyComment].
type ReplyCommentInput struct {
	// ParentID is the ID of the parent comment being replied to (required).
	ParentID string
	// Text is the reply body (required). Sent verbatim without trimming.
	Text string
}

// ReplyCommentResult reports the posted reply returned by [Client.ReplyComment].
type ReplyCommentResult struct {
	// CommentID is the ID of the newly created reply comment.
	CommentID string
	// ParentID is the parent comment ID.
	ParentID string
	// Text is the reply text reported by YouTube (falls back to input Text).
	Text string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by the tool.
	Raw json.RawMessage
}

// String returns a redacted summary of r without comment text or raw payload.
func (r ReplyCommentResult) String() string {
	return fmt.Sprintf("youtube.ReplyCommentResult{comment_id=%q, parent_id=%q, log_id=%q}", r.CommentID, r.ParentID, r.LogID)
}

// ReplyComment posts a reply to an existing YouTube comment via
// YOUTUBE_CREATE_COMMENT_REPLY.
//
// This write operation cannot be undone automatically and is never retried.
func (c *Client) ReplyComment(ctx context.Context, in ReplyCommentInput) (ReplyCommentResult, error) {
	var out ReplyCommentResult
	parentID := strings.TrimSpace(in.ParentID)
	if parentID == "" || hasControlChar(parentID) {
		return out, errors.New("youtube: valid parent comment ID is required")
	}
	if strings.TrimSpace(in.Text) == "" {
		return out, errors.New("youtube: reply text is required")
	}

	out.ParentID = parentID
	out.Text = in.Text

	toolRes, _, err := c.CreateCommentReply(ctx, CreateCommentReplyParams{
		ParentID:     parentID,
		TextOriginal: in.Text,
	})
	out.LogID = toolRes.LogID
	out.Raw = toolRes.Data
	if err != nil {
		return out, err
	}

	obj, ok := parseObjectResponse(toolRes.Data, "comment", "data", "response_data")
	if !ok {
		return out, ErrUnrecognizedResponse
	}
	out.CommentID = firstString(obj, "id", "comment_id", "commentId")
	if out.CommentID == "" {
		return out, fmt.Errorf("%w: comment id (the reply may already be posted on YouTube; check before retrying)", ErrMissingResultField)
	}
	return out, nil
}

// UploadCaptionInput configures [Client.UploadCaption].
type UploadCaptionInput struct {
	// VideoID is the owned YouTube video ID receiving the caption track (required).
	VideoID string
	// Language is the BCP-47 language tag, such as "pt-BR" or "en" (required).
	Language string
	// Name is the viewer-visible caption track name, up to 150 characters (required).
	// Sent verbatim without trimming.
	Name string
	// FileName is the caption filename sent to Composio storage, such as
	// "captions.srt" (required).
	FileName string
	// MIMEType is the optional caption MIME type. Defaults to
	// "application/octet-stream" when empty.
	MIMEType string
	// Body supplies the caption bytes (required, up to [MaxCaptionBytes]).
	Body io.Reader
	// ContentLength is the optional byte length of Body.
	ContentLength int64
	// MD5 is the optional hex-encoded MD5 digest of Body.
	MD5 string
	// IsDraft optionally hides the caption track from viewers as a draft.
	IsDraft *bool
	// OnBehalfOfContentOwner is the optional CMS content owner parameter.
	OnBehalfOfContentOwner string
}

// UploadCaptionResult reports the created caption track returned by
// [Client.UploadCaption].
type UploadCaptionResult struct {
	// CaptionID is the created YouTube caption track ID.
	CaptionID string
	// VideoID is the target video ID.
	VideoID string
	// Language is the BCP-47 language tag.
	Language string
	// Name is the caption track name.
	Name string
	// S3Key is the Composio storage key assigned to the uploaded caption file.
	S3Key string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by the tool.
	Raw json.RawMessage
}

// String returns a redacted summary of r without raw payload contents.
func (r UploadCaptionResult) String() string {
	return fmt.Sprintf("youtube.UploadCaptionResult{caption_id=%q, video_id=%q, language=%q, log_id=%q}", r.CaptionID, r.VideoID, r.Language, r.LogID)
}

// UploadCaption streams a caption file (such as .srt or .vtt, up to 100 MiB)
// to Composio storage and attaches it to an owned video via
// YOUTUBE_UPLOAD_CAPTION_TRACK.
//
// This write operation is never retried automatically.
func (c *Client) UploadCaption(ctx context.Context, in UploadCaptionInput) (UploadCaptionResult, error) {
	var out UploadCaptionResult
	videoID := strings.TrimSpace(in.VideoID)
	language := strings.TrimSpace(in.Language)
	fileName := strings.TrimSpace(in.FileName)
	mimeType := strings.TrimSpace(in.MIMEType)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	if videoID == "" || hasControlChar(videoID) {
		return out, errors.New("youtube: valid video ID is required")
	}
	if language == "" || hasControlChar(language) {
		return out, errors.New("youtube: valid caption language is required")
	}
	if strings.TrimSpace(in.Name) == "" {
		return out, errors.New("youtube: caption track name is required")
	}
	if fileName == "" || hasControlChar(fileName) {
		return out, errors.New("youtube: valid caption file name is required")
	}
	if hasControlChar(in.MIMEType) {
		return out, errors.New("youtube: valid caption MIME type is required")
	}
	if in.Body == nil {
		return out, errors.New("youtube: caption body reader is required")
	}
	if in.ContentLength < 0 {
		return out, errors.New("youtube: caption content length must not be negative")
	}
	if in.ContentLength > MaxCaptionBytes {
		return out, ErrCaptionTooLarge
	}

	out.VideoID = videoID
	out.Language = language
	out.Name = in.Name

	uploadReader, md5Hex, contentLen, cleanup, err := prepareUploadStream(in.Body, strings.TrimSpace(in.MD5), in.ContentLength, MaxCaptionBytes)
	if cleanup != nil {
		defer cleanup()
	}
	if err != nil {
		return out, err
	}

	s3Key, err := c.uploadToComposioStorage(ctx, fileName, mimeType, md5Hex, contentLen, SlugUploadCaptionTrack, uploadReader)
	if err != nil {
		return out, err
	}
	out.S3Key = s3Key

	fileRef := marshalFileRef(uploadedFileRef{
		Name:     fileName,
		MIMEType: mimeType,
		S3Key:    s3Key,
	})

	toolRes, _, err := c.UploadCaptionTrack(ctx, UploadCaptionTrackParams{
		File:                   fileRef,
		VideoID:                videoID,
		Language:               language,
		Name:                   in.Name,
		IsDraft:                in.IsDraft,
		OnBehalfOfContentOwner: strings.TrimSpace(in.OnBehalfOfContentOwner),
	})
	out.LogID = toolRes.LogID
	out.Raw = toolRes.Data
	if err != nil {
		return out, err
	}

	obj, ok := parseObjectResponse(toolRes.Data, "caption", "data", "response_data")
	if !ok {
		return out, ErrUnrecognizedResponse
	}
	out.CaptionID = firstString(obj, "id", "caption_id", "captionId")
	if out.CaptionID == "" {
		return out, fmt.Errorf("%w: caption id (the caption track may already exist on YouTube; check before retrying)", ErrMissingResultField)
	}
	return out, nil
}

// uploadToComposioStorage requests a presigned URL and streams body bytes to
// Composio storage without forwarding API keys to the storage host.
func (c *Client) uploadToComposioStorage(ctx context.Context, fileName, mimeType, md5Hex string, contentLen int64, toolSlug string, body io.Reader) (string, error) {
	upReq, _, err := c.composio.Files.RequestUpload(ctx, composio.FileUploadRequest{
		Filename:    fileName,
		MD5:         md5Hex,
		Mimetype:    mimeType,
		ToolSlug:    toolSlug,
		ToolkitSlug: "youtube",
	})
	if err != nil {
		return "", fmt.Errorf("youtube: request file upload: %w", err)
	}
	if strings.TrimSpace(upReq.Key) == "" {
		return "", fmt.Errorf("%w: upload key", ErrMissingResultField)
	}
	presignedURL := strings.TrimSpace(upReq.NewPresignedURLAlt)
	if presignedURL == "" {
		presignedURL = strings.TrimSpace(upReq.NewPresignedURL)
	}
	if presignedURL == "" {
		return "", fmt.Errorf("%w: presigned upload url", ErrMissingResultField)
	}

	_, err = c.composio.Files.PutPresigned(ctx, presignedURL, body, &composio.PutPresignedOptions{
		ContentType:   mimeType,
		ContentLength: contentLen,
	})
	if err != nil {
		return "", fmt.Errorf("youtube: stream file bytes: %w", err)
	}
	return upReq.Key, nil
}

// prepareUploadStream ensures a valid MD5 hex digest and exact byte length
// without buffering the full payload in memory. When maxBytes > 0 and the
// stream exceeds maxBytes, it returns [ErrCaptionTooLarge].
func prepareUploadStream(body io.Reader, md5Hex string, declaredLen, maxBytes int64) (io.Reader, string, int64, func(), error) {
	if rs, ok := body.(io.ReadSeeker); ok {
		startPos, err := rs.Seek(0, io.SeekCurrent)
		if err == nil {
			if md5Hex != "" {
				endPos, endErr := rs.Seek(0, io.SeekEnd)
				if endErr != nil {
					return nil, "", 0, nil, fmt.Errorf("youtube: measure upload stream: %w", endErr)
				}
				if _, seekErr := rs.Seek(startPos, io.SeekStart); seekErr != nil {
					return nil, "", 0, nil, fmt.Errorf("youtube: rewind upload stream: %w", seekErr)
				}
				actualLen := endPos - startPos
				if maxBytes > 0 && actualLen > maxBytes {
					return nil, "", 0, nil, ErrCaptionTooLarge
				}
				if declaredLen > 0 && actualLen != declaredLen {
					return nil, "", 0, nil, fmt.Errorf("youtube: content length mismatch: declared %d bytes, got %d", declaredLen, actualLen)
				}
				return rs, md5Hex, actualLen, nil, nil
			}
			h := md5.New() //nolint:gosec // Composio Files.RequestUpload requires an MD5 checksum.
			var reader io.Reader = rs
			if maxBytes > 0 {
				reader = io.LimitReader(rs, maxBytes+1)
			}
			n, copyErr := io.Copy(h, reader)
			if copyErr != nil {
				return nil, "", 0, nil, fmt.Errorf("youtube: hash upload stream: %w", copyErr)
			}
			if maxBytes > 0 && n > maxBytes {
				return nil, "", 0, nil, ErrCaptionTooLarge
			}
			if declaredLen > 0 && n != declaredLen {
				return nil, "", 0, nil, fmt.Errorf("youtube: content length mismatch: declared %d bytes, got %d", declaredLen, n)
			}
			if _, seekErr := rs.Seek(startPos, io.SeekStart); seekErr != nil {
				return nil, "", 0, nil, fmt.Errorf("youtube: rewind upload stream: %w", seekErr)
			}
			return rs, hex.EncodeToString(h.Sum(nil)), n, nil, nil
		}
	}

	tmp, err := os.CreateTemp("", "youtube-upload-*")
	if err != nil {
		return nil, "", 0, nil, fmt.Errorf("youtube: create upload spool file: %w", err)
	}
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
	}

	h := md5.New() //nolint:gosec // Composio Files.RequestUpload requires an MD5 checksum.
	reader := body
	if maxBytes > 0 {
		reader = io.LimitReader(body, maxBytes+1)
	}
	n, err := io.Copy(io.MultiWriter(tmp, h), reader)
	if err != nil {
		cleanup()
		return nil, "", 0, nil, fmt.Errorf("youtube: spool upload stream: %w", err)
	}
	if maxBytes > 0 && n > maxBytes {
		cleanup()
		return nil, "", 0, nil, ErrCaptionTooLarge
	}
	if declaredLen > 0 && n != declaredLen {
		cleanup()
		return nil, "", 0, nil, fmt.Errorf("youtube: content length mismatch: declared %d bytes, got %d", declaredLen, n)
	}
	if err := seekTempFile(tmp); err != nil {
		cleanup()
		return nil, "", 0, nil, fmt.Errorf("youtube: rewind upload spool file: %w", err)
	}
	if md5Hex == "" {
		md5Hex = hex.EncodeToString(h.Sum(nil))
	}
	return tmp, md5Hex, n, cleanup, nil
}

// marshalFileRef encodes ref into JSON for Composio file parameters.
func marshalFileRef(ref uploadedFileRef) json.RawMessage {
	raw, _ := json.Marshal(ref)
	return raw
}

// validateThumbnailURL checks that rawURL is a valid https URL (allowing http
// only for loopback test hosts) with no control characters.
func validateThumbnailURL(rawURL string) error {
	if rawURL == "" || hasControlChar(rawURL) {
		return ErrInvalidThumbnailURL
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return ErrInvalidThumbnailURL
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return nil
	case "http":
		if isLoopbackHost(u.Hostname()) {
			return nil
		}
		return ErrInvalidThumbnailURL
	default:
		return ErrInvalidThumbnailURL
	}
}

// isLoopbackHost reports whether host refers to a local loopback address.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// hasControlChar reports whether s contains any ASCII control character.
func hasControlChar(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

// parseObjectResponse unwraps tool data into a JSON object map, descending
// into any matching nested wrapper keys (such as "data" or "response_data").
func parseObjectResponse(data json.RawMessage, wrappers ...string) (map[string]json.RawMessage, bool) {
	raw := unwrapToolData(data)
	if len(raw) == 0 || raw[0] != '{' {
		return nil, false
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, false
	}
	for _, key := range wrappers {
		nested, ok := obj[key]
		if !ok {
			continue
		}
		innerRaw := unwrapToolData(nested)
		if len(innerRaw) > 0 && innerRaw[0] == '{' {
			var inner map[string]json.RawMessage
			if err := json.Unmarshal(innerRaw, &inner); err == nil {
				return inner, true
			}
		}
	}
	return obj, true
}

// firstString returns the first non-empty string value among keys in obj.
func firstString(obj map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var s string
		if err := json.Unmarshal(raw, &s); err == nil && s != "" {
			return s
		}
	}
	return ""
}

// extractTitle extracts a title either at top level or inside snippet.title.
func extractTitle(obj map[string]json.RawMessage) string {
	if t := firstString(obj, "title"); t != "" {
		return t
	}
	if snippetRaw, ok := obj["snippet"]; ok {
		var snippet struct {
			Title string `json:"title"`
		}
		if err := json.Unmarshal(snippetRaw, &snippet); err == nil {
			return snippet.Title
		}
	}
	return ""
}

// extractPrivacyStatus extracts the video privacy status from top-level fields
// or from status.privacyStatus in the tool response.
func extractPrivacyStatus(obj map[string]json.RawMessage) string {
	if p := firstString(obj, "privacyStatus", "privacy_status"); p != "" {
		return p
	}
	if statusRaw, ok := obj["status"]; ok {
		var status struct {
			PrivacyStatus string `json:"privacyStatus"`
		}
		if err := json.Unmarshal(statusRaw, &status); err == nil {
			return status.PrivacyStatus
		}
	}
	return ""
}

// parseVideoStatsPage decodes a single YOUTUBE_BATCH_GET_VIDEO_STATS response.
func parseVideoStatsPage(data json.RawMessage) ([]VideoStatsItem, error) {
	obj, ok := parseObjectResponse(data, "data", "response_data")
	if !ok {
		return nil, ErrUnrecognizedResponse
	}

	rawList, found := findFirstKey(obj, "items", "videos")
	if !found {
		if _, hasKind := obj["kind"]; hasKind {
			return nil, nil
		}
		if _, hasPageInfo := obj["pageInfo"]; hasPageInfo {
			return nil, nil
		}
		return nil, ErrUnrecognizedResponse
	}

	var entries []json.RawMessage
	if err := json.Unmarshal(rawList, &entries); err != nil {
		return nil, fmt.Errorf("youtube: decode video stats list: %w", err)
	}

	items := make([]VideoStatsItem, 0, len(entries))
	for i, entry := range entries {
		var wire struct {
			ID      string `json:"id"`
			Snippet struct {
				Title        string `json:"title"`
				ChannelID    string `json:"channelId"`
				ChannelTitle string `json:"channelTitle"`
				PublishedAt  string `json:"publishedAt"`
			} `json:"snippet"`
			ContentDetails struct {
				Duration string `json:"duration"`
			} `json:"contentDetails"`
			Statistics struct {
				ViewCount    json.RawMessage `json:"viewCount"`
				LikeCount    json.RawMessage `json:"likeCount"`
				CommentCount json.RawMessage `json:"commentCount"`
			} `json:"statistics"`
		}
		if err := json.Unmarshal(entry, &wire); err != nil {
			return nil, fmt.Errorf("youtube: decode video stats item %d: %w", i, err)
		}
		if wire.ID == "" {
			return nil, fmt.Errorf("%w: video stats item %d missing id", ErrMissingResultField, i)
		}
		views, err := parseOptionalInt64(wire.Statistics.ViewCount)
		if err != nil {
			return nil, fmt.Errorf("youtube: decode viewCount for video %s: %w", wire.ID, err)
		}
		likes, err := parseOptionalInt64(wire.Statistics.LikeCount)
		if err != nil {
			return nil, fmt.Errorf("youtube: decode likeCount for video %s: %w", wire.ID, err)
		}
		comments, err := parseOptionalInt64(wire.Statistics.CommentCount)
		if err != nil {
			return nil, fmt.Errorf("youtube: decode commentCount for video %s: %w", wire.ID, err)
		}
		items = append(items, VideoStatsItem{
			ID:           wire.ID,
			Title:        wire.Snippet.Title,
			ChannelID:    wire.Snippet.ChannelID,
			ChannelTitle: wire.Snippet.ChannelTitle,
			PublishedAt:  wire.Snippet.PublishedAt,
			Duration:     wire.ContentDetails.Duration,
			ViewCount:    views,
			LikeCount:    likes,
			CommentCount: comments,
			Raw:          entry,
		})
	}
	return items, nil
}

// parseCommentThreadsPage decodes a single YOUTUBE_LIST_COMMENT_THREADS2 page.
func parseCommentThreadsPage(data json.RawMessage) ([]CommentThread, string, error) {
	obj, ok := parseObjectResponse(data, "data", "response_data")
	if !ok {
		return nil, "", ErrUnrecognizedResponse
	}

	nextToken := firstString(obj, "nextPageToken", "next_page_token")
	rawList, found := findFirstKey(obj, "items", "comments", "comment_threads")
	if !found {
		if nextToken != "" {
			return nil, nextToken, nil
		}
		if _, hasKind := obj["kind"]; hasKind {
			return nil, "", nil
		}
		if _, hasPageInfo := obj["pageInfo"]; hasPageInfo {
			return nil, "", nil
		}
		return nil, "", ErrUnrecognizedResponse
	}

	var entries []json.RawMessage
	if err := json.Unmarshal(rawList, &entries); err != nil {
		return nil, "", fmt.Errorf("youtube: decode comment threads list: %w", err)
	}

	threads := make([]CommentThread, 0, len(entries))
	for i, entry := range entries {
		var wire struct {
			ID      string `json:"id"`
			Snippet struct {
				VideoID         string `json:"videoId"`
				TotalReplyCount int64  `json:"totalReplyCount"`
				TopLevelComment struct {
					ID      string `json:"id"`
					Snippet struct {
						AuthorDisplayName string `json:"authorDisplayName"`
						TextOriginal      string `json:"textOriginal"`
						TextDisplay       string `json:"textDisplay"`
						LikeCount         int64  `json:"likeCount"`
						PublishedAt       string `json:"publishedAt"`
					} `json:"snippet"`
				} `json:"topLevelComment"`
			} `json:"snippet"`
		}
		if err := json.Unmarshal(entry, &wire); err != nil {
			return nil, "", fmt.Errorf("youtube: decode comment thread %d: %w", i, err)
		}
		if wire.ID == "" && wire.Snippet.TopLevelComment.ID == "" {
			return nil, "", fmt.Errorf("%w: comment thread %d missing id", ErrMissingResultField, i)
		}
		topID := wire.Snippet.TopLevelComment.ID
		if topID == "" {
			topID = wire.ID
		}
		threads = append(threads, CommentThread{
			ThreadID:          wire.ID,
			TopLevelCommentID: topID,
			VideoID:           wire.Snippet.VideoID,
			AuthorDisplayName: wire.Snippet.TopLevelComment.Snippet.AuthorDisplayName,
			TextOriginal:      wire.Snippet.TopLevelComment.Snippet.TextOriginal,
			TextDisplay:       wire.Snippet.TopLevelComment.Snippet.TextDisplay,
			LikeCount:         wire.Snippet.TopLevelComment.Snippet.LikeCount,
			TotalReplyCount:   wire.Snippet.TotalReplyCount,
			PublishedAt:       wire.Snippet.TopLevelComment.Snippet.PublishedAt,
			Raw:               entry,
		})
	}
	return threads, nextToken, nil
}

// findFirstKey returns the first present key from obj.
func findFirstKey(obj map[string]json.RawMessage, keys ...string) (json.RawMessage, bool) {
	for _, k := range keys {
		if raw, ok := obj[k]; ok {
			return raw, true
		}
	}
	return nil, false
}

// parseOptionalInt64 decodes YouTube numeric counters that may be omitted or
// null (returning nil, nil) or arrive as JSON strings (such as "12345") or
// JSON numbers. Malformed values return an error.
func parseOptionalInt64(raw json.RawMessage) (*int64, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var n int64
	if err := json.Unmarshal(trimmed, &n); err == nil {
		return &n, nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		s = strings.TrimSpace(s)
		if s == "" {
			return nil, nil
		}
		parsed, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	return nil, fmt.Errorf("invalid integer value %q", string(trimmed))
}
