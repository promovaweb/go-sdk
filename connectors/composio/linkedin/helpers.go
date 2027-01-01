package linkedin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// LinkedIn media asset status values reported by GetImage, GetDocument, and
// GetVideos.
const (
	// StatusAvailable indicates the uploaded asset finished processing and is
	// ready for use.
	StatusAvailable = "AVAILABLE"
	// StatusProcessing indicates LinkedIn is still processing the uploaded asset.
	StatusProcessing = "PROCESSING"
	// StatusWaitingUpload indicates LinkedIn is waiting for the binary upload.
	StatusWaitingUpload = "WAITING_UPLOAD"
	// StatusFailed indicates processing failed on LinkedIn's servers.
	StatusFailed = "PROCESSING_FAILED"
)

// PublishImagePostRequest configures [Client.PublishImagePost].
type PublishImagePostRequest struct {
	// Author is the LinkedIn author URN ("urn:li:person:..." or "urn:li:organization:...").
	Author string
	// Commentary is the post text shown in the LinkedIn feed.
	Commentary string
	// Visibility controls who can see the post ("PUBLIC", "CONNECTIONS", or "LOGGED_IN").
	// Defaults to "PUBLIC" when empty.
	Visibility string
	// Body supplies the image bytes to stream to the presigned upload URL.
	Body io.Reader
	// ContentType is the image MIME type (for example, "image/jpeg" or "image/png").
	ContentType string
	// ContentLength is the optional byte length of Body.
	ContentLength int64
}

// PublishImagePostResult reports every artifact created during
// [Client.PublishImagePost], including partial progress if a later step fails.
type PublishImagePostResult struct {
	// ImageURN is the LinkedIn image URN created during initialization.
	ImageURN string
	// Status is the last image processing status observed during polling.
	Status string
	// PostID is the created LinkedIn post ID or URN when publication succeeds.
	PostID string
	// PublishLogID is the Composio log ID of the publish call.
	PublishLogID string
}

// PublishImagePost initializes an image upload via
// LINKEDIN_INITIALIZE_IMAGE_UPLOAD, streams the image bytes to the presigned
// upload URL without sending any Composio API keys, polls LINKEDIN_GET_IMAGE
// until status reaches AVAILABLE, and publishes the post with [ImageFromURN]
// via LINKEDIN_CREATE_LINKED_IN_POST.
//
// If any step fails, PublishImagePost returns the [PublishImagePostResult]
// containing the created ImageURN and last observed Status, and never publishes
// unless the image reaches AVAILABLE. Publication is never retried
// automatically; on [composio.ErrWriteResponseUnreadable] or
// [ErrPublishResultUncertain], check the LinkedIn feed before retrying.
func (c *Client) PublishImagePost(ctx context.Context, req PublishImagePostRequest) (PublishImagePostResult, error) {
	var res PublishImagePostResult
	if strings.TrimSpace(req.Author) == "" {
		return res, errors.New("linkedin: author URN is required")
	}
	if strings.TrimSpace(req.Commentary) == "" {
		return res, errors.New("linkedin: commentary is required")
	}
	if req.Body == nil {
		return res, errors.New("linkedin: image body reader is required")
	}
	visibility := req.Visibility
	if visibility == "" {
		visibility = "PUBLIC"
	}

	initRes, _, err := c.InitializeImageUpload(ctx, InitializeImageUploadParams{
		Owner: req.Author,
	})
	if err != nil {
		return res, fmt.Errorf("linkedin: initialize image upload: %w", err)
	}
	imageURN, uploadURL := extractUploadTarget(initRes.Data, "image")
	res.ImageURN = imageURN
	if res.ImageURN == "" || uploadURL == "" {
		return res, errors.New("linkedin: initialize image upload returned incomplete upload target")
	}

	_, err = c.composio.Files.PutPresigned(ctx, uploadURL, req.Body, &composio.PutPresignedOptions{
		ContentType:   req.ContentType,
		ContentLength: req.ContentLength,
	})
	if err != nil {
		return res, fmt.Errorf("linkedin: upload image bytes for %s: %w", res.ImageURN, err)
	}

	status, err := c.waitForAssetReady(ctx, res.ImageURN, func(ctx context.Context) (string, error) {
		st, _, getErr := c.GetImage(ctx, GetImageParams{ImageURN: res.ImageURN})
		if getErr != nil {
			return "", getErr
		}
		return extractAssetStatus(st.Data), nil
	})
	res.Status = status
	if err != nil {
		return res, err
	}

	pub, _, err := c.CreatePost(ctx, CreatePostParams{
		Author:     req.Author,
		Commentary: req.Commentary,
		Visibility: visibility,
		Images:     []ImageAttachment{ImageFromURN(res.ImageURN)},
	})
	res.PublishLogID = pub.LogID
	if err != nil {
		return res, fmt.Errorf("linkedin: publish image post (%s): %w", res.ImageURN, err)
	}
	res.PostID = extractPostID(pub.Data)
	if res.PostID == "" {
		return res, fmt.Errorf("%w (image=%s, log_id=%s)", ErrPublishResultUncertain, res.ImageURN, res.PublishLogID)
	}
	return res, nil
}

// UploadDocumentRequest configures [Client.UploadDocumentAndWait].
type UploadDocumentRequest struct {
	// Owner is the LinkedIn owner URN ("urn:li:person:..." or "urn:li:organization:...").
	Owner string
	// Body supplies the PDF/PPTX/DOCX bytes to stream to the presigned upload URL.
	Body io.Reader
	// ContentType is the document MIME type (for example, "application/pdf").
	ContentType string
	// ContentLength is the optional byte length of Body.
	ContentLength int64
}

// UploadDocumentResult reports the uploaded LinkedIn document URN and its
// processing status returned by [Client.UploadDocumentAndWait].
type UploadDocumentResult struct {
	// DocumentURN is the LinkedIn document URN created during initialization.
	DocumentURN string
	// Status is the last document processing status observed during polling.
	Status string
}

// UploadDocumentAndWait initializes a document upload via
// LINKEDIN_INITIALIZE_DOCUMENT_UPLOAD, streams the document bytes to the
// presigned upload URL without sending any Composio API keys, and polls
// LINKEDIN_GET_DOCUMENT until status reaches AVAILABLE.
//
// UploadDocumentAndWait does NOT publish a post: Composio's LinkedIn toolkit
// documentation does not currently expose a tool parameter to publish a post
// referencing a document URN ("urn:li:document:..."). This helper returns the
// ready DocumentURN (or partial progress on failure) so callers can inspect or
// reference it via LinkedIn's Posts API or future Composio toolkit updates.
func (c *Client) UploadDocumentAndWait(ctx context.Context, req UploadDocumentRequest) (UploadDocumentResult, error) {
	var res UploadDocumentResult
	if strings.TrimSpace(req.Owner) == "" {
		return res, errors.New("linkedin: owner URN is required")
	}
	if req.Body == nil {
		return res, errors.New("linkedin: document body reader is required")
	}

	initRes, _, err := c.InitializeDocumentUpload(ctx, InitializeDocumentUploadParams{
		Owner: req.Owner,
	})
	if err != nil {
		return res, fmt.Errorf("linkedin: initialize document upload: %w", err)
	}
	docURN, uploadURL := extractUploadTarget(initRes.Data, "document")
	res.DocumentURN = docURN
	if res.DocumentURN == "" || uploadURL == "" {
		return res, errors.New("linkedin: initialize document upload returned incomplete upload target")
	}

	_, err = c.composio.Files.PutPresigned(ctx, uploadURL, req.Body, &composio.PutPresignedOptions{
		ContentType:   req.ContentType,
		ContentLength: req.ContentLength,
	})
	if err != nil {
		return res, fmt.Errorf("linkedin: upload document bytes for %s: %w", res.DocumentURN, err)
	}

	status, err := c.waitForAssetReady(ctx, res.DocumentURN, func(ctx context.Context) (string, error) {
		st, _, getErr := c.GetDocument(ctx, GetDocumentParams{DocumentURN: res.DocumentURN})
		if getErr != nil {
			return "", getErr
		}
		return extractAssetStatus(st.Data), nil
	})
	res.Status = status
	if err != nil {
		return res, err
	}
	return res, nil
}

// PublishVideoPostRequest configures [Client.PublishVideoPost].
type PublishVideoPostRequest struct {
	// Commentary is the post text accompanying the video.
	Commentary string
	// Title is the optional video title.
	Title string
	// Visibility controls who can see the post ("PUBLIC", "CONNECTIONS", or "LOGGED_IN").
	// Defaults to "PUBLIC" when empty.
	Visibility string
	// UploadParams supplies the input for LINKEDIN_UPLOAD_VIDEO.
	UploadParams UploadVideoParams
}

// PublishVideoPostResult reports every artifact created during
// [Client.PublishVideoPost], including partial progress on failure.
type PublishVideoPostResult struct {
	// VideoURN is the LinkedIn video URN returned by LINKEDIN_UPLOAD_VIDEO.
	VideoURN string
	// Status is the last video processing status observed during polling.
	Status string
	// PostID is the created LinkedIn post ID or URN when publication succeeds.
	PostID string
	// PublishLogID is the Composio log ID of the publish call.
	PublishLogID string
}

// PublishVideoPost uploads a video via LINKEDIN_UPLOAD_VIDEO, polls
// LINKEDIN_GET_VIDEOS until status reaches AVAILABLE, and publishes the video
// post via LINKEDIN_CREATE_VIDEO_POST.
//
// If any step fails, PublishVideoPost returns [PublishVideoPostResult] with the
// uploaded VideoURN and last observed Status, and never publishes unless the
// video reaches AVAILABLE. Publication is never retried automatically; on
// [composio.ErrWriteResponseUnreadable] or [ErrPublishResultUncertain], check
// the LinkedIn feed before retrying.
func (c *Client) PublishVideoPost(ctx context.Context, req PublishVideoPostRequest) (PublishVideoPostResult, error) {
	var res PublishVideoPostResult
	if strings.TrimSpace(req.Commentary) == "" {
		return res, errors.New("linkedin: commentary is required")
	}
	visibility := req.Visibility
	if visibility == "" {
		visibility = "PUBLIC"
	}

	upRes, _, err := c.UploadVideo(ctx, req.UploadParams)
	if err != nil {
		return res, fmt.Errorf("linkedin: upload video: %w", err)
	}
	res.VideoURN = extractVideoURN(upRes.Data)
	if res.VideoURN == "" {
		return res, errors.New("linkedin: upload video returned empty video URN")
	}

	status, err := c.waitForAssetReady(ctx, res.VideoURN, func(ctx context.Context) (string, error) {
		st, _, getErr := c.GetVideos(ctx, GetVideosParams{VideoURN: res.VideoURN})
		if getErr != nil {
			return "", getErr
		}
		return extractAssetStatus(st.Data), nil
	})
	res.Status = status
	if err != nil {
		return res, err
	}

	pub, _, err := c.CreateVideoPost(ctx, CreateVideoPostParams{
		VideoURN:   res.VideoURN,
		Commentary: req.Commentary,
		Title:      req.Title,
		Visibility: visibility,
	})
	res.PublishLogID = pub.LogID
	if err != nil {
		return res, fmt.Errorf("linkedin: publish video post (%s): %w", res.VideoURN, err)
	}
	res.PostID = extractPostID(pub.Data)
	if res.PostID == "" {
		return res, fmt.Errorf("%w (video=%s, log_id=%s)", ErrPublishResultUncertain, res.VideoURN, res.PublishLogID)
	}
	return res, nil
}

// waitForAssetReady polls checkFn until the returned status is
// [StatusAvailable]. Any terminal failure state or polling exhaustion returns
// [ErrAssetNotReady] without publishing.
func (c *Client) waitForAssetReady(ctx context.Context, assetURN string, checkFn func(context.Context) (string, error)) (string, error) {
	var lastStatus string
	for attempt := 1; attempt <= c.maxPollAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return lastStatus, fmt.Errorf("linkedin: poll asset %s canceled: %w", assetURN, err)
		}
		status, err := checkFn(ctx)
		if err != nil {
			return lastStatus, fmt.Errorf("linkedin: poll asset %s status: %w", assetURN, err)
		}
		lastStatus = status
		switch lastStatus {
		case StatusAvailable:
			return lastStatus, nil
		case StatusFailed:
			return lastStatus, fmt.Errorf("%w: asset %s status is %s", ErrAssetNotReady, assetURN, lastStatus)
		case StatusProcessing, StatusWaitingUpload:
			// Continue polling below.
		default:
			return lastStatus, fmt.Errorf("%w: asset %s returned non-final status %q", ErrAssetNotReady, assetURN, lastStatus)
		}

		if attempt == c.maxPollAttempts {
			break
		}
		if err := sleepContext(ctx, c.pollInterval); err != nil {
			return lastStatus, fmt.Errorf("linkedin: poll asset %s canceled: %w", assetURN, err)
		}
	}
	return lastStatus, fmt.Errorf("%w: asset %s still %s after %d attempts", ErrAssetNotReady, assetURN, lastStatus, c.maxPollAttempts)
}

// sleepContext waits for d or returns ctx.Err() when ctx is canceled first.
func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// extractUploadTarget extracts the asset URN and presigned upload URL from a
// LinkedIn initialize upload response (supporting both JSON objects and
// JSON-encoded strings, and both "uploadUrl" and "upload_url").
func extractUploadTarget(data json.RawMessage, assetKey string) (string, string) {
	var raw map[string]any
	if err := json.Unmarshal(unwrapToolData(data), &raw); err != nil {
		return "", ""
	}
	if val, ok := raw["value"].(map[string]any); ok {
		raw = val
	}
	urn, _ := raw[assetKey].(string)
	if urn == "" {
		urn, _ = raw[assetKey+"_urn"].(string)
	}
	uploadURL, _ := raw["uploadUrl"].(string)
	if uploadURL == "" {
		uploadURL, _ = raw["upload_url"].(string)
	}
	return urn, uploadURL
}

// extractVideoURN extracts a video URN from a LINKEDIN_UPLOAD_VIDEO response
// (object or JSON-encoded string).
func extractVideoURN(data json.RawMessage) string {
	var obj struct {
		VideoURN string `json:"video_urn"`
		Video    string `json:"video"`
		URN      string `json:"urn"`
	}
	if err := json.Unmarshal(unwrapToolData(data), &obj); err != nil {
		return ""
	}
	if obj.VideoURN != "" {
		return obj.VideoURN
	}
	if obj.Video != "" {
		return obj.Video
	}
	return obj.URN
}

// extractAssetStatus extracts the upper-cased status field from a LinkedIn
// asset lookup response (object or JSON-encoded string).
func extractAssetStatus(data json.RawMessage) string {
	var obj struct {
		Status  string `json:"status"`
		Results map[string]struct {
			Status string `json:"status"`
		} `json:"results"`
	}
	if err := json.Unmarshal(unwrapToolData(data), &obj); err != nil {
		return ""
	}
	if obj.Status != "" {
		return strings.ToUpper(strings.TrimSpace(obj.Status))
	}
	for _, v := range obj.Results {
		if v.Status != "" {
			return strings.ToUpper(strings.TrimSpace(v.Status))
		}
	}
	return ""
}

// extractPostID extracts the created post ID or URN from a LinkedIn post
// creation response (object or JSON-encoded string).
func extractPostID(data json.RawMessage) string {
	var obj struct {
		ID      string `json:"id"`
		PostID  string `json:"post_id"`
		PostURN string `json:"post_urn"`
	}
	if err := json.Unmarshal(unwrapToolData(data), &obj); err != nil {
		return ""
	}
	if obj.ID != "" {
		return obj.ID
	}
	if obj.PostID != "" {
		return obj.PostID
	}
	return obj.PostURN
}
