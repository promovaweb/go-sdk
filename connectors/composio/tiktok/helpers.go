package tiktok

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
	"time"
	"unicode/utf16"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Privacy level values accepted by TikTok's Content Posting API.
// The subset permitted for a specific account is returned by
// [Client.QueryCreatorInfo]. Unaudited apps only allow [PrivacySelfOnly].
const (
	// PrivacyPublicToEveryone makes the post visible to everyone on TikTok.
	PrivacyPublicToEveryone = "PUBLIC_TO_EVERYONE"
	// PrivacyMutualFollowFriends restricts the post to mutual friends.
	PrivacyMutualFollowFriends = "MUTUAL_FOLLOW_FRIENDS"
	// PrivacyFollowerOfCreator restricts the post to the creator's followers.
	PrivacyFollowerOfCreator = "FOLLOWER_OF_CREATOR"
	// PrivacySelfOnly keeps the post visible only to the creator.
	PrivacySelfOnly = "SELF_ONLY"
)

// Photo post mode values accepted by [Client.PublishPhotos] and [Client.PublishPhoto].
const (
	// PhotoModeMediaUpload sends photos to the creator's inbox as a draft
	// (default in [Client.PublishPhotos]).
	PhotoModeMediaUpload = "MEDIA_UPLOAD"
	// PhotoModeDirectPost publishes the photo post directly to the creator's profile.
	PhotoModeDirectPost = "DIRECT_POST"
)

// Normalized publication states returned by [Client.WaitPublishStatus].
const (
	// PublishStateReady indicates the post finished publishing (PUBLISH_COMPLETE).
	PublishStateReady = "ready"
	// PublishStateInInbox indicates the content arrived in the creator's inbox
	// as a draft (SEND_TO_USER_INBOX) and still needs to be completed in the
	// TikTok app.
	PublishStateInInbox = "in_inbox"
	// PublishStateProcessing indicates TikTok is still uploading, downloading,
	// or moderating the content.
	PublishStateProcessing = "processing"
	// PublishStateFailed indicates TikTok reported a terminal FAILED status.
	PublishStateFailed = "failed"
)

// TikTok API operational limits documented on the toolkit actions.
const (
	// MinPhotoImages is the minimum number of image URLs in TIKTOK_POST_PHOTO.
	MinPhotoImages = 1
	// MaxPhotoImages is the maximum number of image URLs in TIKTOK_POST_PHOTO.
	MaxPhotoImages = 35
	// MaxQueryVideoIDs is the maximum number of video IDs per TIKTOK_QUERY_VIDEOS call.
	MaxQueryVideoIDs = 20
	// MaxListVideosPageSize is the maximum max_count accepted by TIKTOK_LIST_VIDEOS.
	MaxListVideosPageSize = 20
	// MaxCaptionUTF16 is the maximum video caption length in UTF-16 code units.
	MaxCaptionUTF16 = 2200
	// MaxPhotoTitleUTF16 is the maximum photo title length in UTF-16 code units.
	MaxPhotoTitleUTF16 = 90
	// MaxPhotoDescriptionUTF16 is the maximum photo description length in UTF-16 code units.
	MaxPhotoDescriptionUTF16 = 4000
	// MinChunkSizeBytes is the minimum custom multipart chunk size in bytes.
	MinChunkSizeBytes int64 = 5_000_000
	// MaxChunkSizeBytes is the maximum custom multipart chunk size in bytes.
	MaxChunkSizeBytes int64 = 64_000_000
	// DefaultPublishTimeout is the default maximum wait duration in [Client.WaitPublishStatus].
	DefaultPublishTimeout = 2 * time.Minute
	// DefaultPublishInitialInterval is the initial polling delay in [Client.WaitPublishStatus].
	DefaultPublishInitialInterval = 5 * time.Second
	// MaxPublishPollInterval caps exponential backoff in [Client.WaitPublishStatus].
	MaxPublishPollInterval = 20 * time.Second
)

// Exported sentinel errors returned by high-level TikTok helpers.
var (
	// ErrInvalidPrivacyLevel is returned when a privacy level is not one of the
	// four TikTok Content Posting API values.
	ErrInvalidPrivacyLevel = errors.New("tiktok: invalid privacy level")
	// ErrPrivacyLevelNotAllowed is returned when the requested privacy level is
	// not present in the creator's privacy_level_options returned by
	// TIKTOK_QUERY_CREATOR_INFO.
	ErrPrivacyLevelNotAllowed = errors.New("tiktok: privacy level not allowed for this creator account")
	// ErrInvalidPhotoMode is returned by [Client.PublishPhotos] when Mode is not
	// empty, MEDIA_UPLOAD, or DIRECT_POST.
	ErrInvalidPhotoMode = errors.New("tiktok: photo post mode must be MEDIA_UPLOAD or DIRECT_POST")
	// ErrInvalidPhotoURL is returned by [Client.PublishPhotos] when an image URL is
	// empty, malformed, uses an unsupported scheme, or contains control characters.
	ErrInvalidPhotoURL = errors.New("tiktok: photo URL must be a valid https URL")
	// ErrConfirmationRequired is returned by [Client.LeaveCollab] when
	// ConfirmLeave is not explicitly set to true.
	ErrConfirmationRequired = errors.New("tiktok: explicit confirmation is required")
	// ErrPublishFailed is returned by [Client.WaitPublishStatus] when TikTok
	// reports status FAILED.
	ErrPublishFailed = errors.New("tiktok: publish failed")
	// ErrPublishPending is returned by [Client.WaitPublishStatus] when polling
	// stops due to timeout, MaxAttempts, or context cancellation while the post
	// is still processing.
	ErrPublishPending = errors.New("tiktok: publish still processing")
	// ErrRepeatedCursor is returned by [Client.RecentVideosSummary] when
	// TIKTOK_LIST_VIDEOS repeats a pagination cursor.
	ErrRepeatedCursor = errors.New("tiktok: pagination cursor repeated")
	// ErrMissingResultField is returned when a tool execution succeeds without
	// an essential identifier in the response.
	ErrMissingResultField = errors.New("tiktok: tool response missing essential field")
)

// uploadedFileRef is the Composio file descriptor sent to TIKTOK_UPLOAD_VIDEO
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
	// ContentLength is the optional exact byte length of Body. When provided and
	// the actual stream length differs, UploadVideoStream fails before uploading.
	ContentLength *int64
	// MD5 is the optional hex-encoded MD5 digest of Body.
	MD5 string
	// Publish selects direct posting when true. When false (default), the video
	// is always uploaded to the creator's inbox as a draft.
	Publish bool
	// PrivacyLevel is required when Publish is true and rejected when Publish is false.
	PrivacyLevel string
	// Caption is the optional video caption (max 2200 UTF-16 units), valid only
	// when Publish is true. Sent verbatim without trimming.
	Caption string
	// IsAIGC labels the video as AI-generated content (Publish=true only).
	IsAIGC *bool
	// DisableDuet disables duets when true (Publish=true only).
	DisableDuet *bool
	// DisableStitch disables stitches when true (Publish=true only).
	DisableStitch *bool
	// DisableComment disables comments when true (Publish=true only).
	DisableComment *bool
	// BrandContentToggle marks paid third-party promotion (Publish=true only).
	BrandContentToggle *bool
	// BrandOrganicToggle marks creator's own business promotion (Publish=true only).
	BrandOrganicToggle *bool
	// VideoCoverTimestampMS selects the cover frame timestamp in ms (Publish=true only).
	VideoCoverTimestampMS *int64
	// ChunkSizeBytes overrides TikTok's chunk size (5,000,000 to 64,000,000 bytes).
	ChunkSizeBytes *int64
}

// UploadVideoStreamResult reports the outcome of [Client.UploadVideoStream].
type UploadVideoStreamResult struct {
	// PublishID is the TikTok publish identifier used with [Client.WaitPublishStatus].
	PublishID string
	// Published reflects whether direct posting was requested (true) or inbox
	// draft upload was used (false).
	Published bool
	// S3Key is the Composio storage key assigned to the uploaded video file.
	S3Key string
	// LogID is the Composio execution log identifier of the upload call.
	LogID string
	// LogIDs holds the Composio execution log identifiers of all calls made
	// (including QueryCreatorInfo when Publish is true).
	LogIDs []string
	// Raw preserves the original JSON data returned by TIKTOK_UPLOAD_VIDEO.
	Raw json.RawMessage
	// Raws preserves the raw JSON data returned by every call made.
	Raws []json.RawMessage
}

// String returns a concise summary of r without raw payload contents.
func (r UploadVideoStreamResult) String() string {
	return fmt.Sprintf("tiktok.UploadVideoStreamResult{publish_id=%q, published=%t, log_id=%q}", r.PublishID, r.Published, r.LogID)
}

// GoString returns a redacted representation of r safe for %#v formatting.
func (r UploadVideoStreamResult) GoString() string {
	return r.String()
}

// UploadVideoStream streams Body to Composio storage without buffering the full
// file in memory and invokes TIKTOK_UPLOAD_VIDEO.
//
// When Publish is false (the default), the video is uploaded to the creator's
// inbox as a draft (explicit publish=false) and direct-post options are
// rejected before sending. When Publish is true, UploadVideoStream first calls
// [Client.QueryCreatorInfo] and rejects any PrivacyLevel not allowed for the
// authenticated account. This write operation is never retried automatically.
func (c *Client) UploadVideoStream(ctx context.Context, in UploadVideoStreamInput) (UploadVideoStreamResult, error) {
	var out UploadVideoStreamResult
	fileName := strings.TrimSpace(in.FileName)
	mimeType := strings.TrimSpace(in.MIMEType)
	if fileName == "" || hasControlChar(fileName) {
		return out, errors.New("tiktok: valid upload file name is required")
	}
	if mimeType == "" || hasControlChar(mimeType) {
		return out, errors.New("tiktok: valid upload MIME type is required")
	}
	if in.Body == nil {
		return out, errors.New("tiktok: upload body reader is required")
	}
	if in.ContentLength != nil && *in.ContentLength < 0 {
		return out, errors.New("tiktok: upload content length must not be negative")
	}
	if in.ChunkSizeBytes != nil && (*in.ChunkSizeBytes < MinChunkSizeBytes || *in.ChunkSizeBytes > MaxChunkSizeBytes) {
		return out, fmt.Errorf("tiktok: chunk_size_bytes must be between %d and %d", MinChunkSizeBytes, MaxChunkSizeBytes)
	}

	privacy := strings.TrimSpace(in.PrivacyLevel)
	if !in.Publish {
		if privacy != "" || in.Caption != "" || in.IsAIGC != nil || in.DisableDuet != nil ||
			in.DisableStitch != nil || in.DisableComment != nil || in.BrandContentToggle != nil ||
			in.BrandOrganicToggle != nil || in.VideoCoverTimestampMS != nil {
			return out, errors.New("tiktok: direct-post options require Publish=true")
		}
	} else {
		if !isValidPrivacyLevel(privacy) {
			return out, ErrInvalidPrivacyLevel
		}
		if utf16Len(in.Caption) > MaxCaptionUTF16 {
			return out, fmt.Errorf("tiktok: caption exceeds %d UTF-16 code units", MaxCaptionUTF16)
		}
		if in.VideoCoverTimestampMS != nil && *in.VideoCoverTimestampMS < 0 {
			return out, errors.New("tiktok: video_cover_timestamp_ms must not be negative")
		}
	}

	if in.Publish {
		logID, raw, err := c.verifyCreatorPrivacyLevel(ctx, privacy)
		if logID != "" {
			out.LogIDs = append(out.LogIDs, logID)
		}
		if len(raw) > 0 {
			out.Raws = append(out.Raws, raw)
		}
		if err != nil {
			out.LogID = logID
			out.Raw = raw
			return out, err
		}
	}

	uploadReader, md5Hex, contentLen, cleanup, err := c.prepareUploadStream(in.Body, strings.TrimSpace(in.MD5), in.ContentLength)
	if cleanup != nil {
		defer cleanup()
	}
	if err != nil {
		return out, err
	}

	s3Key, err := c.uploadToComposioStorage(ctx, fileName, mimeType, md5Hex, contentLen, SlugUploadVideo, uploadReader)
	if err != nil {
		return out, err
	}
	out.S3Key = s3Key

	publishFlag := in.Publish
	params := UploadVideoParams{
		FileToUpload: marshalFileRef(uploadedFileRef{
			Name:     fileName,
			MIMEType: mimeType,
			S3Key:    s3Key,
		}),
		Publish:        &publishFlag,
		ChunkSizeBytes: in.ChunkSizeBytes,
	}
	if in.Publish {
		params.PrivacyLevel = privacy
		params.Caption = in.Caption
		params.IsAigc = in.IsAIGC
		params.DisableDuet = in.DisableDuet
		params.DisableStitch = in.DisableStitch
		params.DisableComment = in.DisableComment
		params.BrandContentToggle = in.BrandContentToggle
		params.BrandOrganicToggle = in.BrandOrganicToggle
		params.VideoCoverTimestampMs = in.VideoCoverTimestampMS
	}

	toolRes, _, err := c.UploadVideo(ctx, params)
	out.LogID = toolRes.LogID
	out.Raw = toolRes.Data
	out.Published = in.Publish
	if toolRes.LogID != "" {
		out.LogIDs = append(out.LogIDs, toolRes.LogID)
	}
	if len(toolRes.Data) > 0 {
		out.Raws = append(out.Raws, toolRes.Data)
	}
	if err != nil {
		return out, err
	}

	obj, ok := parseObjectResponse(toolRes.Data, "data", "response_data")
	if !ok {
		return out, ErrUnrecognizedResponse
	}
	out.PublishID = firstString(obj, "publish_id", "publishId")
	if out.PublishID == "" {
		return out, fmt.Errorf("%w: publish_id (the video may already exist on TikTok; check before retrying)", ErrMissingResultField)
	}
	return out, nil
}

// PublishPhotosInput configures [Client.PublishPhotos].
type PublishPhotosInput struct {
	// PhotoURLs lists 1 to 35 publicly accessible HTTPS image URLs from a
	// TikTok-verified domain (required).
	PhotoURLs []string
	// CoverIndex is the zero-based index in PhotoURLs used as the cover image.
	CoverIndex int64
	// Mode selects MEDIA_UPLOAD (default, draft in inbox) or DIRECT_POST.
	Mode string
	// PrivacyLevel is required for DIRECT_POST and rejected for MEDIA_UPLOAD.
	PrivacyLevel string
	// Title is the optional photo post title (max 90 UTF-16 units). Sent verbatim.
	Title string
	// Description is the optional photo post description (max 4000 UTF-16 units). Sent verbatim.
	Description string
	// AutoAddMusic adds recommended music automatically (DIRECT_POST only).
	AutoAddMusic *bool
	// DisableComment disables comments when true (DIRECT_POST only).
	DisableComment *bool
	// BrandContentToggle marks paid third-party promotion (DIRECT_POST only).
	BrandContentToggle *bool
	// BrandOrganicToggle marks creator's own business promotion (DIRECT_POST only).
	BrandOrganicToggle *bool
}

// PublishPhotosResult reports the outcome of [Client.PublishPhotos].
type PublishPhotosResult struct {
	// PublishID is the TikTok publish identifier used with [Client.WaitPublishStatus].
	PublishID string
	// Mode is the post mode sent to TikTok (MEDIA_UPLOAD or DIRECT_POST).
	Mode string
	// LogID is the Composio execution log identifier of the PublishPhoto call.
	LogID string
	// LogIDs holds the Composio execution log identifiers of all calls made.
	LogIDs []string
	// Raw preserves the original JSON data returned by TIKTOK_POST_PHOTO.
	Raw json.RawMessage
	// Raws preserves the raw JSON data returned by every call made.
	Raws []json.RawMessage
}

// String returns a concise summary of r without raw payload contents.
func (r PublishPhotosResult) String() string {
	return fmt.Sprintf("tiktok.PublishPhotosResult{publish_id=%q, mode=%q, log_id=%q}", r.PublishID, r.Mode, r.LogID)
}

// GoString returns a redacted representation of r safe for %#v formatting.
func (r PublishPhotosResult) GoString() string {
	return r.String()
}

// PublishPhotos uploads 1 to 35 photo URLs to TikTok via TIKTOK_POST_PHOTO.
//
// When Mode is omitted, it defaults to [PhotoModeMediaUpload] (inbox draft) and
// rejects DIRECT_POST-only options. When Mode is [PhotoModeDirectPost], it
// first queries [Client.QueryCreatorInfo] and rejects any PrivacyLevel not
// allowed for the account. This write operation is never retried automatically.
func (c *Client) PublishPhotos(ctx context.Context, in PublishPhotosInput) (PublishPhotosResult, error) {
	var out PublishPhotosResult
	if len(in.PhotoURLs) < MinPhotoImages || len(in.PhotoURLs) > MaxPhotoImages {
		return out, fmt.Errorf("tiktok: photo_images must contain between %d and %d URLs", MinPhotoImages, MaxPhotoImages)
	}
	urls := make([]string, len(in.PhotoURLs))
	for i, rawURL := range in.PhotoURLs {
		clean := strings.TrimSpace(rawURL)
		if err := validatePhotoURL(clean); err != nil {
			return out, fmt.Errorf("%w (index %d)", err, i)
		}
		urls[i] = clean
	}
	if in.CoverIndex < 0 || in.CoverIndex >= int64(len(urls)) {
		return out, fmt.Errorf("tiktok: photo_cover_index must be between 0 and %d", len(urls)-1)
	}
	if utf16Len(in.Title) > MaxPhotoTitleUTF16 {
		return out, fmt.Errorf("tiktok: title exceeds %d UTF-16 code units", MaxPhotoTitleUTF16)
	}
	if utf16Len(in.Description) > MaxPhotoDescriptionUTF16 {
		return out, fmt.Errorf("tiktok: description exceeds %d UTF-16 code units", MaxPhotoDescriptionUTF16)
	}

	mode := strings.TrimSpace(in.Mode)
	if mode == "" {
		mode = PhotoModeMediaUpload
	}
	if mode != PhotoModeMediaUpload && mode != PhotoModeDirectPost {
		return out, ErrInvalidPhotoMode
	}

	privacy := strings.TrimSpace(in.PrivacyLevel)
	if mode == PhotoModeMediaUpload {
		if privacy != "" || in.AutoAddMusic != nil || in.DisableComment != nil ||
			in.BrandContentToggle != nil || in.BrandOrganicToggle != nil {
			return out, errors.New("tiktok: privacy and interaction options require Mode=DIRECT_POST")
		}
	} else {
		if !isValidPrivacyLevel(privacy) {
			return out, ErrInvalidPrivacyLevel
		}
		logID, raw, err := c.verifyCreatorPrivacyLevel(ctx, privacy)
		if logID != "" {
			out.LogIDs = append(out.LogIDs, logID)
		}
		if len(raw) > 0 {
			out.Raws = append(out.Raws, raw)
		}
		if err != nil {
			out.LogID = logID
			out.Raw = raw
			return out, err
		}
	}

	toolRes, _, err := c.PublishPhoto(ctx, PublishPhotoParams{
		Title:              in.Title,
		PostMode:           mode,
		Description:        in.Description,
		PhotoImages:        urls,
		PrivacyLevel:       privacy,
		AutoAddMusic:       in.AutoAddMusic,
		DisableComment:     in.DisableComment,
		PhotoCoverIndex:    in.CoverIndex,
		BrandContentToggle: in.BrandContentToggle,
		BrandOrganicToggle: in.BrandOrganicToggle,
	})
	out.Mode = mode
	out.LogID = toolRes.LogID
	out.Raw = toolRes.Data
	if toolRes.LogID != "" {
		out.LogIDs = append(out.LogIDs, toolRes.LogID)
	}
	if len(toolRes.Data) > 0 {
		out.Raws = append(out.Raws, toolRes.Data)
	}
	if err != nil {
		return out, err
	}

	obj, ok := parseObjectResponse(toolRes.Data, "data", "response_data")
	if !ok {
		return out, ErrUnrecognizedResponse
	}
	out.PublishID = firstString(obj, "publish_id", "publishId")
	if out.PublishID == "" {
		return out, fmt.Errorf("%w: publish_id (the photo post may already exist on TikTok; check before retrying)", ErrMissingResultField)
	}
	return out, nil
}

// WaitPublishStatusInput configures [Client.WaitPublishStatus].
type WaitPublishStatusInput struct {
	// PublishID is the identifier returned by UploadVideoStream, PublishPhotos, or
	// PublishVideo (required).
	PublishID string
	// Timeout limits the total polling time (defaults to [DefaultPublishTimeout]).
	Timeout time.Duration
	// InitialInterval sets the first sleep duration between polls (defaults to
	// [DefaultPublishInitialInterval], backing off up to [MaxPublishPollInterval]).
	InitialInterval time.Duration
	// MaxAttempts caps the number of FetchPublishStatus calls (0 = until Timeout or ctx).
	MaxAttempts int
}

// PublishStatusResult reports the normalized state of a TikTok publish job.
type PublishStatusResult struct {
	// PublishID is the polled publish identifier.
	PublishID string
	// State is one of [PublishStateReady], [PublishStateInInbox],
	// [PublishStateProcessing], or [PublishStateFailed].
	State string
	// RawStatus is the exact status string returned by TikTok.
	RawStatus string
	// FailReason is the failure reason reported by TikTok when State is failed.
	FailReason string
	// PublicPostIDs holds exact decimal post IDs returned by TikTok when public.
	PublicPostIDs []string
	// UploadedBytes holds the uploaded byte count when reported by TikTok.
	UploadedBytes *int64
	// Attempts is the number of FetchPublishStatus calls executed.
	Attempts int
	// LogID is the Composio log ID of the latest FetchPublishStatus call.
	LogID string
	// LogIDs holds the Composio log IDs of all FetchPublishStatus calls.
	LogIDs []string
	// Raw is the raw JSON data of the latest FetchPublishStatus call.
	Raw json.RawMessage
	// Raws holds the raw JSON data of all FetchPublishStatus calls.
	Raws []json.RawMessage
}

// String returns a concise summary of r without raw payload contents.
func (r PublishStatusResult) String() string {
	return fmt.Sprintf("tiktok.PublishStatusResult{publish_id=%q, state=%q, raw_status=%q, attempts=%d, log_id=%q}",
		r.PublishID, r.State, r.RawStatus, r.Attempts, r.LogID)
}

// GoString returns a redacted representation of r safe for %#v formatting.
func (r PublishStatusResult) GoString() string {
	return r.String()
}

// WaitPublishStatus polls TIKTOK_FETCH_PUBLISH_STATUS with exponential backoff
// until the job reaches a terminal state, MaxAttempts is reached, Timeout
// elapses, or ctx is canceled.
//
// PUBLISH_COMPLETE maps to [PublishStateReady] with nil error.
// SEND_TO_USER_INBOX maps to [PublishStateInInbox] with nil error (the content
// is in the creator's inbox as a draft and still requires completion in the
// TikTok app). FAILED maps to [PublishStateFailed] and [ErrPublishFailed].
// Non-terminal statuses that do not finish before Timeout, MaxAttempts, or ctx
// cancellation return [PublishStateProcessing] and [ErrPublishPending].
func (c *Client) WaitPublishStatus(ctx context.Context, in WaitPublishStatusInput) (PublishStatusResult, error) {
	var out PublishStatusResult
	publishID := strings.TrimSpace(in.PublishID)
	if publishID == "" || hasControlChar(publishID) {
		return out, errors.New("tiktok: valid publish_id is required")
	}
	if in.Timeout < 0 {
		return out, errors.New("tiktok: timeout must not be negative")
	}
	if in.InitialInterval < 0 {
		return out, errors.New("tiktok: initial interval must not be negative")
	}
	if in.MaxAttempts < 0 {
		return out, errors.New("tiktok: max attempts must not be negative")
	}

	out.PublishID = publishID
	timeout := in.Timeout
	if timeout == 0 {
		timeout = DefaultPublishTimeout
	}
	interval := in.InitialInterval
	if interval == 0 {
		interval = DefaultPublishInitialInterval
	}
	deadline := c.now().Add(timeout)

	for {
		toolRes, _, err := c.FetchPublishStatus(ctx, FetchPublishStatusParams{PublishID: publishID})
		out.Attempts++
		out.LogID = toolRes.LogID
		out.Raw = toolRes.Data
		if toolRes.LogID != "" {
			out.LogIDs = append(out.LogIDs, toolRes.LogID)
		}
		if len(toolRes.Data) > 0 {
			out.Raws = append(out.Raws, toolRes.Data)
		}
		if err != nil {
			return out, err
		}

		parsed, err := parsePublishStatus(toolRes.Data)
		if err != nil {
			return out, err
		}
		out.RawStatus = parsed.rawStatus
		out.FailReason = parsed.failReason
		out.PublicPostIDs = parsed.publicPostIDs
		out.UploadedBytes = parsed.uploadedBytes

		switch strings.ToUpper(parsed.rawStatus) {
		case "PUBLISH_COMPLETE":
			out.State = PublishStateReady
			return out, nil
		case "SEND_TO_USER_INBOX":
			out.State = PublishStateInInbox
			return out, nil
		case "FAILED":
			out.State = PublishStateFailed
			reason := sanitizeErrorText(parsed.failReason)
			if reason == "" {
				reason = "unknown reason"
			}
			return out, fmt.Errorf("%w: %s", ErrPublishFailed, reason)
		case "PROCESSING_UPLOAD", "PROCESSING_DOWNLOAD", "PROCESSING_MODERATION", "PUBLISH_IN_PROGRESS":
			out.State = PublishStateProcessing
			if in.MaxAttempts > 0 && out.Attempts >= in.MaxAttempts {
				return out, ErrPublishPending
			}
			remaining := deadline.Sub(c.now())
			if remaining <= 0 {
				return out, ErrPublishPending
			}
			wait := min(interval, remaining)
			if sleepErr := c.sleep(ctx, wait); sleepErr != nil {
				return out, fmt.Errorf("%w: %w", ErrPublishPending, sleepErr)
			}
			interval = min(interval*2, MaxPublishPollInterval)
		default:
			return out, ErrUnrecognizedResponse
		}
	}
}

// RecentVideosInput configures [Client.RecentVideosSummary].
type RecentVideosInput struct {
	// VideoIDs queries specific video IDs directly (skipping TIKTOK_LIST_VIDEOS).
	// When non-empty, Cursor, PageSize, MaxPages, and MaxVideos must be zero/nil.
	VideoIDs []string
	// Cursor is the optional pagination cursor for TIKTOK_LIST_VIDEOS.
	Cursor *int64
	// PageSize sets max_count per TIKTOK_LIST_VIDEOS page (1 to 20).
	PageSize int64
	// MaxPages limits the number of TIKTOK_LIST_VIDEOS pages read (default 1).
	MaxPages int
	// MaxVideos caps the total number of listed videos to inspect.
	MaxVideos int
}

// VideoSummary holds normalized metadata and metrics for one TikTok video.
// Absent numeric fields are nil rather than zero.
type VideoSummary struct {
	// ID is the exact decimal TikTok video identifier.
	ID string
	// Title is the video title when present.
	Title string
	// Description is the video description when present.
	Description string
	// ShareURL is the public TikTok video link when present.
	ShareURL string
	// CoverImageURL is the cover thumbnail URL when present.
	CoverImageURL string
	// CreateTime is the Unix creation timestamp in seconds when present.
	CreateTime *int64
	// DurationSec is the video duration in seconds when present.
	DurationSec *int64
	// ViewCount is the view count when present.
	ViewCount *int64
	// LikeCount is the like count when present.
	LikeCount *int64
	// CommentCount is the comment count when present.
	CommentCount *int64
	// ShareCount is the share count when present.
	ShareCount *int64
	// Raw preserves the original JSON object returned for this video.
	Raw json.RawMessage
}

// String returns a concise summary of v without raw payload contents.
func (v VideoSummary) String() string {
	return fmt.Sprintf("tiktok.VideoSummary{id=%q}", v.ID)
}

// GoString returns a redacted representation of v safe for %#v formatting.
func (v VideoSummary) GoString() string {
	return v.String()
}

// RecentVideosResult reports the videos and metrics collected by
// [Client.RecentVideosSummary].
type RecentVideosResult struct {
	// Videos holds the videos returned by TIKTOK_QUERY_VIDEOS (or partial
	// results collected before a failure).
	Videos []VideoSummary
	// MissingIDs lists requested video IDs not returned by TIKTOK_QUERY_VIDEOS.
	MissingIDs []string
	// NextCursor is the pagination cursor to continue listing when another full
	// page remains. It is nil when MaxVideos cut mid-page.
	NextCursor *int64
	// HasMore reports the last has_more value returned by TIKTOK_LIST_VIDEOS.
	HasMore *bool
	// Truncated is true when MaxPages or MaxVideos stopped listing before the end.
	Truncated bool
	// PagesFetched is the number of TIKTOK_LIST_VIDEOS pages read.
	PagesFetched int
	// LogIDs holds the Composio log IDs of all ListVideos and QueryVideos calls.
	LogIDs []string
	// Raws holds the raw JSON data of all ListVideos and QueryVideos calls.
	Raws []json.RawMessage
}

// String returns a concise summary of r without raw payload contents.
func (r RecentVideosResult) String() string {
	return fmt.Sprintf("tiktok.RecentVideosResult{videos=%d, missing=%d, pages=%d, truncated=%t}",
		len(r.Videos), len(r.MissingIDs), r.PagesFetched, r.Truncated)
}

// GoString returns a redacted representation of r safe for %#v formatting.
func (r RecentVideosResult) GoString() string {
	return r.String()
}

// RecentVideosSummary lists the authenticated creator's public videos (or uses
// explicit VideoIDs) and queries their detailed metrics in batches of up to 20
// IDs per TIKTOK_QUERY_VIDEOS call.
//
// When MaxVideos cuts in the middle of a page, Truncated is set to true and
// NextCursor is cleared so callers do not skip unread videos. If a pagination
// cursor repeats, it stops and returns [ErrRepeatedCursor] alongside already
// collected results.
func (c *Client) RecentVideosSummary(ctx context.Context, in RecentVideosInput) (RecentVideosResult, error) {
	var out RecentVideosResult
	if in.PageSize < 0 {
		return out, errors.New("tiktok: page size must not be negative")
	}
	if in.MaxPages < 0 {
		return out, errors.New("tiktok: max pages must not be negative")
	}
	if in.MaxVideos < 0 {
		return out, errors.New("tiktok: max videos must not be negative")
	}
	if in.Cursor != nil && *in.Cursor < 0 {
		return out, errors.New("tiktok: cursor must not be negative")
	}

	var targetIDs []string
	if len(in.VideoIDs) > 0 {
		if in.Cursor != nil || in.PageSize != 0 || in.MaxPages != 0 || in.MaxVideos != 0 {
			return out, errors.New("tiktok: listing options cannot be combined with VideoIDs")
		}
		var err error
		targetIDs, err = normalizeVideoIDs(in.VideoIDs)
		if err != nil {
			return out, err
		}
	} else {
		if in.PageSize > MaxListVideosPageSize {
			return out, fmt.Errorf("tiktok: page size must not exceed %d", MaxListVideosPageSize)
		}
		maxPages := in.MaxPages
		if maxPages == 0 {
			maxPages = 1
		}
		var listed []VideoSummary
		seenCursors := make(map[int64]struct{})
		cursor := in.Cursor
		if cursor != nil {
			seenCursors[*cursor] = struct{}{}
		}
		var maxCount *int64
		if in.PageSize > 0 {
			ps := in.PageSize
			maxCount = &ps
		}

		for {
			toolRes, _, err := c.ListVideos(ctx, ListVideosParams{
				Cursor:   cursor,
				MaxCount: maxCount,
			})
			out.PagesFetched++
			if toolRes.LogID != "" {
				out.LogIDs = append(out.LogIDs, toolRes.LogID)
			}
			if len(toolRes.Data) > 0 {
				out.Raws = append(out.Raws, toolRes.Data)
			}
			if err != nil {
				out.Videos = listed
				return out, err
			}

			page, err := parseVideoListPage(toolRes.Data)
			if err != nil {
				out.Videos = listed
				return out, err
			}
			out.HasMore = page.hasMore

			if in.MaxVideos > 0 && len(listed)+len(page.videos) > in.MaxVideos {
				remaining := in.MaxVideos - len(listed)
				listed = append(listed, page.videos[:remaining]...)
				out.Truncated = true
				out.NextCursor = nil
				break
			}
			listed = append(listed, page.videos...)

			if in.MaxVideos > 0 && len(listed) >= in.MaxVideos {
				if page.hasMore != nil && *page.hasMore && page.cursor != nil {
					out.Truncated = true
					out.NextCursor = page.cursor
				}
				break
			}
			if page.hasMore == nil || !*page.hasMore || page.cursor == nil {
				break
			}
			if out.PagesFetched >= maxPages {
				out.Truncated = true
				out.NextCursor = page.cursor
				break
			}
			if _, exists := seenCursors[*page.cursor]; exists {
				out.Videos = listed
				return out, ErrRepeatedCursor
			}
			seenCursors[*page.cursor] = struct{}{}
			cursor = page.cursor
		}

		seenIDs := make(map[string]struct{}, len(listed))
		for _, v := range listed {
			if _, ok := seenIDs[v.ID]; ok {
				continue
			}
			seenIDs[v.ID] = struct{}{}
			targetIDs = append(targetIDs, v.ID)
		}
	}

	if len(targetIDs) == 0 {
		return out, nil
	}

	foundIDs := make(map[string]struct{}, len(targetIDs))
	for start, batchNum := 0, 1; start < len(targetIDs); start, batchNum = start+MaxQueryVideoIDs, batchNum+1 {
		end := min(start+MaxQueryVideoIDs, len(targetIDs))
		batch := targetIDs[start:end]

		toolRes, _, err := c.QueryVideos(ctx, QueryVideosParams{VideoIDs: batch})
		if toolRes.LogID != "" {
			out.LogIDs = append(out.LogIDs, toolRes.LogID)
		}
		if len(toolRes.Data) > 0 {
			out.Raws = append(out.Raws, toolRes.Data)
		}
		if err != nil {
			return out, fmt.Errorf("tiktok: query videos batch %d (first id %s): %w", batchNum, batch[0], err)
		}

		videos, err := parseQueryVideosPage(toolRes.Data)
		if err != nil {
			return out, fmt.Errorf("tiktok: query videos batch %d (first id %s): %w", batchNum, batch[0], err)
		}
		for _, v := range videos {
			foundIDs[v.ID] = struct{}{}
			out.Videos = append(out.Videos, v)
		}
	}

	for _, id := range targetIDs {
		if _, ok := foundIDs[id]; !ok {
			out.MissingIDs = append(out.MissingIDs, id)
		}
	}
	return out, nil
}

// LeaveCollabInput configures [Client.LeaveCollab].
type LeaveCollabInput struct {
	// ItemID is the positive decimal post ID of the accepted collaboration (required).
	ItemID string
	// ConfirmLeave must be explicitly set to true because leaving a
	// collaboration is irreversible for that invitation.
	ConfirmLeave bool
}

// LeaveCollabResult reports the outcome of [Client.LeaveCollab].
type LeaveCollabResult struct {
	// ItemID is the collaboration post ID left by the creator.
	ItemID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by TIKTOK_LEAVE_COLLABORATION.
	Raw json.RawMessage
}

// String returns a concise summary of r without raw payload contents.
func (r LeaveCollabResult) String() string {
	return fmt.Sprintf("tiktok.LeaveCollabResult{item_id=%q, log_id=%q}", r.ItemID, r.LogID)
}

// GoString returns a redacted representation of r safe for %#v formatting.
func (r LeaveCollabResult) GoString() string {
	return r.String()
}

// LeaveCollab removes the authenticated invitee from an accepted collaboration
// via TIKTOK_LEAVE_COLLABORATION. Leaving is final for that invitation and
// requires ConfirmLeave set to true. This action is never retried automatically.
func (c *Client) LeaveCollab(ctx context.Context, in LeaveCollabInput) (LeaveCollabResult, error) {
	var out LeaveCollabResult
	itemID := strings.TrimSpace(in.ItemID)
	if !isPositiveDecimalString(itemID) {
		return out, errors.New("tiktok: valid positive decimal item_id is required")
	}
	if !in.ConfirmLeave {
		return out, ErrConfirmationRequired
	}
	out.ItemID = itemID

	toolRes, _, err := c.LeaveCollaboration(ctx, LeaveCollaborationParams{ItemID: itemID})
	out.LogID = toolRes.LogID
	out.Raw = toolRes.Data
	if err != nil {
		return out, err
	}
	return out, nil
}

// verifyCreatorPrivacyLevel calls TIKTOK_QUERY_CREATOR_INFO and verifies that
// requested is listed in privacy_level_options.
func (c *Client) verifyCreatorPrivacyLevel(ctx context.Context, requested string) (string, json.RawMessage, error) {
	toolRes, _, err := c.QueryCreatorInfo(ctx, QueryCreatorInfoParams{})
	if err != nil {
		return toolRes.LogID, toolRes.Data, err
	}
	obj, ok := parseObjectResponse(toolRes.Data, "data", "response_data")
	if !ok {
		return toolRes.LogID, toolRes.Data, ErrUnrecognizedResponse
	}
	rawOpts, found := obj["privacy_level_options"]
	if !found {
		return toolRes.LogID, toolRes.Data, ErrUnrecognizedResponse
	}
	var options []string
	if err := json.Unmarshal(rawOpts, &options); err != nil {
		return toolRes.LogID, toolRes.Data, ErrUnrecognizedResponse
	}
	for _, opt := range options {
		if strings.TrimSpace(opt) == requested {
			return toolRes.LogID, toolRes.Data, nil
		}
	}
	return toolRes.LogID, toolRes.Data, fmt.Errorf("%w: %s", ErrPrivacyLevelNotAllowed, requested)
}

// uploadToComposioStorage requests a presigned URL and streams body bytes to
// Composio storage without forwarding API keys to the storage host.
func (c *Client) uploadToComposioStorage(ctx context.Context, fileName, mimeType, md5Hex string, contentLen int64, toolSlug string, body io.Reader) (string, error) {
	upReq, _, err := c.composio.Files.RequestUpload(ctx, composio.FileUploadRequest{
		Filename:    fileName,
		MD5:         md5Hex,
		Mimetype:    mimeType,
		ToolSlug:    toolSlug,
		ToolkitSlug: "tiktok",
	})
	if err != nil {
		return "", fmt.Errorf("tiktok: request file upload: %w", err)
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
		return "", fmt.Errorf("tiktok: stream file bytes: %w", err)
	}
	return upReq.Key, nil
}

// prepareUploadStream ensures an MD5 hex digest and exact byte length without
// buffering the full payload in memory.
func (c *Client) prepareUploadStream(body io.Reader, md5Hex string, declaredLen *int64) (io.Reader, string, int64, func(), error) {
	if rs, ok := body.(io.ReadSeeker); ok {
		startPos, err := rs.Seek(0, io.SeekCurrent)
		if err == nil {
			if md5Hex != "" {
				endPos, endErr := rs.Seek(0, io.SeekEnd)
				if endErr != nil {
					return nil, "", 0, nil, fmt.Errorf("tiktok: measure upload stream: %w", endErr)
				}
				if _, seekErr := rs.Seek(startPos, io.SeekStart); seekErr != nil {
					return nil, "", 0, nil, fmt.Errorf("tiktok: rewind upload stream: %w", seekErr)
				}
				actualLen := endPos - startPos
				if actualLen == 0 {
					return nil, "", 0, nil, errors.New("tiktok: upload body must not be empty")
				}
				if declaredLen != nil && actualLen != *declaredLen {
					return nil, "", 0, nil, fmt.Errorf("tiktok: content length mismatch: declared %d bytes, got %d", *declaredLen, actualLen)
				}
				return rs, md5Hex, actualLen, nil, nil
			}
			h := md5.New() //nolint:gosec // Composio Files.RequestUpload requires an MD5 checksum.
			n, copyErr := io.Copy(h, rs)
			if copyErr != nil {
				return nil, "", 0, nil, fmt.Errorf("tiktok: hash upload stream: %w", copyErr)
			}
			if n == 0 {
				return nil, "", 0, nil, errors.New("tiktok: upload body must not be empty")
			}
			if declaredLen != nil && n != *declaredLen {
				return nil, "", 0, nil, fmt.Errorf("tiktok: content length mismatch: declared %d bytes, got %d", *declaredLen, n)
			}
			if _, seekErr := rs.Seek(startPos, io.SeekStart); seekErr != nil {
				return nil, "", 0, nil, fmt.Errorf("tiktok: rewind upload stream: %w", seekErr)
			}
			return rs, hex.EncodeToString(h.Sum(nil)), n, nil, nil
		}
	}

	tmp, err := os.CreateTemp("", "tiktok-upload-*")
	if err != nil {
		return nil, "", 0, nil, fmt.Errorf("tiktok: create upload spool file: %w", err)
	}
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
	}

	h := md5.New() //nolint:gosec // Composio Files.RequestUpload requires an MD5 checksum.
	n, err := io.Copy(io.MultiWriter(tmp, h), body)
	if err != nil {
		cleanup()
		return nil, "", 0, nil, fmt.Errorf("tiktok: spool upload stream: %w", err)
	}
	if n == 0 {
		cleanup()
		return nil, "", 0, nil, errors.New("tiktok: upload body must not be empty")
	}
	if declaredLen != nil && n != *declaredLen {
		cleanup()
		return nil, "", 0, nil, fmt.Errorf("tiktok: content length mismatch: declared %d bytes, got %d", *declaredLen, n)
	}
	if err := c.seekTempFile(tmp); err != nil {
		cleanup()
		return nil, "", 0, nil, fmt.Errorf("tiktok: rewind upload spool file: %w", err)
	}
	if md5Hex == "" {
		md5Hex = hex.EncodeToString(h.Sum(nil))
	}
	return tmp, md5Hex, n, cleanup, nil
}

// parsedPublishStatus holds fields extracted from TIKTOK_FETCH_PUBLISH_STATUS.
type parsedPublishStatus struct {
	// rawStatus is the raw TikTok status string.
	rawStatus string
	// failReason is the failure reason reported by TikTok when failed.
	failReason string
	// publicPostIDs holds exact decimal post IDs returned when public.
	publicPostIDs []string
	// uploadedBytes holds the uploaded byte count when present.
	uploadedBytes *int64
}

// parsePublishStatus decodes a TIKTOK_FETCH_PUBLISH_STATUS payload.
func parsePublishStatus(data json.RawMessage) (parsedPublishStatus, error) {
	var out parsedPublishStatus
	obj, ok := parseObjectResponse(data, "data", "response_data")
	if !ok {
		return out, ErrUnrecognizedResponse
	}
	out.rawStatus = firstString(obj, "status")
	if out.rawStatus == "" {
		return out, ErrUnrecognizedResponse
	}
	out.failReason = firstString(obj, "fail_reason", "failReason")
	if rawBytes, found := findFirstKey(obj, "uploaded_bytes", "uploadedBytes"); found {
		n, err := parseOptionalInt64(rawBytes)
		if err != nil {
			return out, fmt.Errorf("tiktok: decode uploaded_bytes: %w", err)
		}
		out.uploadedBytes = n
	}
	if rawIDs, found := findFirstKey(obj, "publicaly_available_post_id", "publicly_available_post_id"); found { //nolint:misspell // TikTok API spells this key "publicaly_available_post_id".
		ids, err := parseExactIDList(rawIDs)
		if err != nil {
			return out, fmt.Errorf("tiktok: decode public post IDs: %w", err)
		}
		out.publicPostIDs = ids
	}
	return out, nil
}

// parsedVideoListPage holds one decoded page of TIKTOK_LIST_VIDEOS.
type parsedVideoListPage struct {
	// videos holds the decoded video entries on this page.
	videos []VideoSummary
	// cursor is the pagination cursor for the next page when present.
	cursor *int64
	// hasMore indicates whether additional pages exist when present.
	hasMore *bool
}

// parseVideoListPage decodes a TIKTOK_LIST_VIDEOS response payload.
func parseVideoListPage(data json.RawMessage) (parsedVideoListPage, error) {
	var out parsedVideoListPage
	obj, ok := parseObjectResponse(data, "data", "response_data")
	if !ok {
		return out, ErrUnrecognizedResponse
	}
	if rawCursor, found := obj["cursor"]; found {
		cur, err := parseOptionalInt64(rawCursor)
		if err != nil {
			return out, fmt.Errorf("tiktok: decode cursor: %w", err)
		}
		out.cursor = cur
	}
	if rawHasMore, found := obj["has_more"]; found {
		hm, err := parseOptionalBool(rawHasMore)
		if err != nil {
			return out, fmt.Errorf("tiktok: decode has_more: %w", err)
		}
		out.hasMore = hm
	}

	rawList, found := obj["videos"]
	if !found {
		if out.cursor != nil || out.hasMore != nil {
			return out, nil
		}
		return out, ErrUnrecognizedResponse
	}
	videos, err := decodeVideoEntries(rawList)
	if err != nil {
		return out, err
	}
	out.videos = videos
	return out, nil
}

// parseQueryVideosPage decodes a TIKTOK_QUERY_VIDEOS response payload.
func parseQueryVideosPage(data json.RawMessage) ([]VideoSummary, error) {
	obj, ok := parseObjectResponse(data, "data", "response_data")
	if !ok {
		return nil, ErrUnrecognizedResponse
	}
	rawList, found := obj["videos"]
	if !found {
		return nil, ErrUnrecognizedResponse
	}
	return decodeVideoEntries(rawList)
}

// decodeVideoEntries decodes a JSON array of TikTok video objects without
// converting long IDs through float64.
func decodeVideoEntries(rawList json.RawMessage) ([]VideoSummary, error) {
	var entries []json.RawMessage
	if err := json.Unmarshal(rawList, &entries); err != nil {
		return nil, fmt.Errorf("tiktok: decode videos list: %w", err)
	}
	out := make([]VideoSummary, 0, len(entries))
	for i, entry := range entries {
		var wire struct {
			ID            json.RawMessage `json:"id"`
			Title         string          `json:"title"`
			Description   string          `json:"video_description"`
			ShareURL      string          `json:"share_url"`
			CoverImageURL string          `json:"cover_image_url"`
			CreateTime    json.RawMessage `json:"create_time"`
			Duration      json.RawMessage `json:"duration"`
			ViewCount     json.RawMessage `json:"view_count"`
			LikeCount     json.RawMessage `json:"like_count"`
			CommentCount  json.RawMessage `json:"comment_count"`
			ShareCount    json.RawMessage `json:"share_count"`
		}
		if err := json.Unmarshal(entry, &wire); err != nil {
			return nil, fmt.Errorf("tiktok: decode video item %d: %w", i, err)
		}
		id, err := parseExactID(wire.ID)
		if err != nil || id == "" {
			return nil, fmt.Errorf("%w: video item %d missing valid id", ErrMissingResultField, i)
		}
		createTime, err := parseOptionalInt64(wire.CreateTime)
		if err != nil {
			return nil, fmt.Errorf("tiktok: decode create_time for video %s: %w", id, err)
		}
		duration, err := parseOptionalInt64(wire.Duration)
		if err != nil {
			return nil, fmt.Errorf("tiktok: decode duration for video %s: %w", id, err)
		}
		views, err := parseOptionalInt64(wire.ViewCount)
		if err != nil {
			return nil, fmt.Errorf("tiktok: decode view_count for video %s: %w", id, err)
		}
		likes, err := parseOptionalInt64(wire.LikeCount)
		if err != nil {
			return nil, fmt.Errorf("tiktok: decode like_count for video %s: %w", id, err)
		}
		comments, err := parseOptionalInt64(wire.CommentCount)
		if err != nil {
			return nil, fmt.Errorf("tiktok: decode comment_count for video %s: %w", id, err)
		}
		shares, err := parseOptionalInt64(wire.ShareCount)
		if err != nil {
			return nil, fmt.Errorf("tiktok: decode share_count for video %s: %w", id, err)
		}
		out = append(out, VideoSummary{
			ID:            id,
			Title:         wire.Title,
			Description:   wire.Description,
			ShareURL:      wire.ShareURL,
			CoverImageURL: wire.CoverImageURL,
			CreateTime:    createTime,
			DurationSec:   duration,
			ViewCount:     views,
			LikeCount:     likes,
			CommentCount:  comments,
			ShareCount:    shares,
			Raw:           entry,
		})
	}
	return out, nil
}

// normalizeVideoIDs validates and deduplicates video IDs while preserving order.
func normalizeVideoIDs(ids []string) ([]string, error) {
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for i, raw := range ids {
		id := strings.TrimSpace(raw)
		if id == "" || hasControlChar(id) {
			return nil, fmt.Errorf("tiktok: video_ids[%d] must not be empty", i)
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}

// parseExactID extracts an identifier from a JSON string or integer token
// without passing through float64.
func parseExactID(raw json.RawMessage) (string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return "", nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return "", err
	}
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x), nil
	case json.Number:
		s := x.String()
		if strings.ContainsAny(s, ".eE") {
			return "", fmt.Errorf("non-integer id %q", s)
		}
		return s, nil
	default:
		return "", fmt.Errorf("unexpected id token %q", string(trimmed))
	}
}

// parseExactIDList decodes a JSON array (or null) of exact string/integer IDs.
func parseExactIDList(raw json.RawMessage) ([]string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		id, err := parseExactID(item)
		if err != nil || id == "" {
			return nil, fmt.Errorf("invalid post id %q", string(bytes.TrimSpace(item)))
		}
		out = append(out, id)
	}
	return out, nil
}

// isValidPrivacyLevel reports whether v is a documented TikTok privacy level.
func isValidPrivacyLevel(v string) bool {
	switch v {
	case PrivacyPublicToEveryone, PrivacyMutualFollowFriends, PrivacyFollowerOfCreator, PrivacySelfOnly:
		return true
	default:
		return false
	}
}

// isPositiveDecimalString reports whether s is a non-empty base-10 positive integer.
func isPositiveDecimalString(s string) bool {
	if s == "" {
		return false
	}
	hasNonZero := false
	for i := range len(s) {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return false
		}
		if ch != '0' {
			hasNonZero = true
		}
	}
	return hasNonZero
}

// utf16Len counts UTF-16 code units in s (matching TikTok's length limits).
func utf16Len(s string) int {
	return len(utf16.Encode([]rune(s)))
}

// marshalFileRef encodes ref into JSON for Composio file parameters.
func marshalFileRef(ref uploadedFileRef) json.RawMessage {
	raw, _ := json.Marshal(ref)
	return raw
}

// validatePhotoURL checks that rawURL is a valid https URL (allowing http only
// for loopback hosts in tests) with no control characters.
func validatePhotoURL(rawURL string) error {
	if rawURL == "" || hasControlChar(rawURL) {
		return ErrInvalidPhotoURL
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return ErrInvalidPhotoURL
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return nil
	case "http":
		if isLoopbackHost(u.Hostname()) {
			return nil
		}
		return ErrInvalidPhotoURL
	default:
		return ErrInvalidPhotoURL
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

// findFirstKey returns the first present key from obj.
func findFirstKey(obj map[string]json.RawMessage, keys ...string) (json.RawMessage, bool) {
	for _, k := range keys {
		if raw, ok := obj[k]; ok {
			return raw, true
		}
	}
	return nil, false
}

// parseOptionalInt64 decodes an optional integer field that may be omitted,
// null, a JSON integer, or a decimal JSON string.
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

// parseOptionalBool decodes an optional boolean field that may be omitted or null.
func parseOptionalBool(raw json.RawMessage) (*bool, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var b bool
	if err := json.Unmarshal(trimmed, &b); err != nil {
		return nil, err
	}
	return &b, nil
}
