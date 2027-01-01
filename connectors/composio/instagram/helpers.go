package instagram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Instagram media container status codes reported by INSTAGRAM_GET_POST_STATUS.
const (
	// StatusFinished indicates the media container finished processing and is
	// safe to publish.
	StatusFinished = "FINISHED"
	// StatusInProgress indicates Meta is still processing the media container.
	StatusInProgress = "IN_PROGRESS"
	// StatusPublished indicates the container was already published.
	StatusPublished = "PUBLISHED"
	// StatusError indicates media processing failed on Meta's servers.
	StatusError = "ERROR"
	// StatusExpired indicates the container expired before publication.
	StatusExpired = "EXPIRED"
)

// PublishPhotoRequest configures [Client.PublishPhoto].
type PublishPhotoRequest struct {
	// IGUserID is the Instagram Business or Creator account ID.
	IGUserID string
	// ImageURL is the publicly accessible HTTP/HTTPS URL of the image.
	ImageURL string
	// Caption is the optional post caption (up to 2,200 characters).
	Caption string
	// AltText is the optional accessibility alt text (up to 1,000 characters).
	AltText string
}

// PublishPhotoResult reports every artifact created by [Client.PublishPhoto],
// including partial progress when a later step fails.
type PublishPhotoResult struct {
	// ContainerID is the draft media container ID created in step 1.
	ContainerID string
	// Status is the final container status observed before publishing.
	Status string
	// MediaID is the published Instagram media ID when publication succeeds.
	MediaID string
	// PublishLogID is the Composio log ID of the publish call.
	PublishLogID string
}

// PublishPhoto creates an image container via INSTAGRAM_POST_IG_USER_MEDIA,
// always polls INSTAGRAM_GET_POST_STATUS until status reaches FINISHED, and
// publishes via INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH.
//
// If any step fails, PublishPhoto returns the [PublishPhotoResult] containing
// any ContainerID already created alongside the error. It never retries
// publication automatically, never publishes unless the container reaches
// FINISHED, and returns [ErrPublishResultUncertain] if publication succeeds
// without returning a media ID. If it returns
// [composio.ErrWriteResponseUnreadable] or [ErrPublishResultUncertain], check
// the account before retrying.
func (c *Client) PublishPhoto(ctx context.Context, req PublishPhotoRequest) (PublishPhotoResult, error) {
	var res PublishPhotoResult
	if strings.TrimSpace(req.IGUserID) == "" {
		return res, errors.New("instagram: ig_user_id is required")
	}
	if strings.TrimSpace(req.ImageURL) == "" {
		return res, errors.New("instagram: image_url is required")
	}

	created, _, err := c.CreateMedia(ctx, CreateMediaParams{
		IGUserID: req.IGUserID,
		ImageURL: req.ImageURL,
		Caption:  req.Caption,
		AltText:  req.AltText,
	})
	if err != nil {
		return res, fmt.Errorf("instagram: create photo container: %w", err)
	}
	res.ContainerID = extractID(created.Data)
	if res.ContainerID == "" {
		return res, errors.New("instagram: create photo container returned empty container id")
	}

	status, pollErr := c.waitForContainerReady(ctx, res.ContainerID)
	res.Status = status
	if pollErr != nil {
		return res, pollErr
	}

	pub, _, err := c.PublishMedia(ctx, PublishMediaParams{
		IGUserID:   req.IGUserID,
		CreationID: res.ContainerID,
	})
	res.PublishLogID = pub.LogID
	if err != nil {
		return res, fmt.Errorf("instagram: publish photo container %s: %w", res.ContainerID, err)
	}
	res.MediaID = extractID(pub.Data)
	if res.MediaID == "" {
		return res, fmt.Errorf("%w (container=%s, log_id=%s)", ErrPublishResultUncertain, res.ContainerID, res.PublishLogID)
	}
	return res, nil
}

// PublishVideoRequest configures [Client.PublishVideo].
type PublishVideoRequest struct {
	// IGUserID is the Instagram Business or Creator account ID.
	IGUserID string
	// VideoURL is the publicly accessible HTTP/HTTPS URL of the video.
	VideoURL string
	// MediaType is the Instagram media type (for example, "REELS" or "STORIES").
	// Defaults to "REELS" when empty.
	MediaType string
	// Caption is the optional caption (up to 2,200 characters).
	Caption string
	// CoverURL is the optional publicly accessible cover image URL.
	CoverURL string
}

// PublishVideoResult reports every artifact created by [Client.PublishVideo],
// including partial progress when polling or publication fails.
type PublishVideoResult struct {
	// ContainerID is the draft video container ID created in step 1.
	ContainerID string
	// Status is the last processing status observed during polling.
	Status string
	// MediaID is the published Instagram media ID when publication succeeds.
	MediaID string
	// PublishLogID is the Composio log ID of the publish call.
	PublishLogID string
}

// PublishVideo creates a video/Reel container via INSTAGRAM_POST_IG_USER_MEDIA,
// polls INSTAGRAM_GET_POST_STATUS until status reaches FINISHED, and publishes
// via INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH.
//
// PublishVideo never calls publish unless the container reaches FINISHED. If
// polling or publishing fails, it returns the [PublishVideoResult] containing
// the created ContainerID and last observed Status. It never retries
// publication automatically; on [composio.ErrWriteResponseUnreadable] or
// [ErrPublishResultUncertain], check the account before retrying.
func (c *Client) PublishVideo(ctx context.Context, req PublishVideoRequest) (PublishVideoResult, error) {
	var res PublishVideoResult
	if strings.TrimSpace(req.IGUserID) == "" {
		return res, errors.New("instagram: ig_user_id is required")
	}
	if strings.TrimSpace(req.VideoURL) == "" {
		return res, errors.New("instagram: video_url is required")
	}
	mediaType := req.MediaType
	if mediaType == "" {
		mediaType = "REELS"
	}

	created, _, err := c.CreateMedia(ctx, CreateMediaParams{
		IGUserID:  req.IGUserID,
		VideoURL:  req.VideoURL,
		MediaType: mediaType,
		Caption:   req.Caption,
		CoverURL:  req.CoverURL,
	})
	if err != nil {
		return res, fmt.Errorf("instagram: create video container: %w", err)
	}
	res.ContainerID = extractID(created.Data)
	if res.ContainerID == "" {
		return res, errors.New("instagram: create video container returned empty container id")
	}

	status, err := c.waitForContainerReady(ctx, res.ContainerID)
	res.Status = status
	if err != nil {
		return res, err
	}

	pub, _, err := c.PublishMedia(ctx, PublishMediaParams{
		IGUserID:   req.IGUserID,
		CreationID: res.ContainerID,
	})
	res.PublishLogID = pub.LogID
	if err != nil {
		return res, fmt.Errorf("instagram: publish video container %s: %w", res.ContainerID, err)
	}
	res.MediaID = extractID(pub.Data)
	if res.MediaID == "" {
		return res, fmt.Errorf("%w (container=%s, log_id=%s)", ErrPublishResultUncertain, res.ContainerID, res.PublishLogID)
	}
	return res, nil
}

// CarouselItem defines one child slide in [PublishCarouselRequest].
type CarouselItem struct {
	// ImageURL is the public image URL for a photo slide.
	ImageURL string
	// VideoURL is the public video URL for a video slide.
	VideoURL string
	// AltText is optional accessibility alt text (images only, up to 1,000 chars).
	AltText string
}

// PublishCarouselRequest configures [Client.PublishCarousel].
type PublishCarouselRequest struct {
	// IGUserID is the Instagram Business or Creator account ID.
	IGUserID string
	// Items contains between 2 and 20 carousel slides.
	Items []CarouselItem
	// Caption is the optional carousel caption (up to 2,200 characters).
	Caption string
}

// PublishCarouselResult reports every container created during
// [Client.PublishCarousel], including partial progress if any step fails.
type PublishCarouselResult struct {
	// ChildContainerIDs holds the draft container IDs created for each slide so far.
	ChildContainerIDs []string
	// CarouselContainerID is the parent carousel container ID once created.
	CarouselContainerID string
	// LastStatus is the last container status observed during polling.
	LastStatus string
	// MediaID is the published Instagram media ID when publication succeeds.
	MediaID string
	// PublishLogID is the Composio log ID of the publish call.
	PublishLogID string
}

// PublishCarousel creates 2 to 20 child containers, waits until each reaches
// FINISHED, creates the parent carousel container via
// INSTAGRAM_CREATE_CAROUSEL_CONTAINER, waits until it reaches FINISHED, and
// publishes via INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH.
//
// If any step fails, PublishCarousel returns all container IDs created up to
// that point in [PublishCarouselResult] and never publishes unless every
// container reaches FINISHED. It never retries publication automatically; on
// [composio.ErrWriteResponseUnreadable] or [ErrPublishResultUncertain], check
// the account before retrying.
func (c *Client) PublishCarousel(ctx context.Context, req PublishCarouselRequest) (PublishCarouselResult, error) {
	var res PublishCarouselResult
	if strings.TrimSpace(req.IGUserID) == "" {
		return res, errors.New("instagram: ig_user_id is required")
	}
	if len(req.Items) < 2 || len(req.Items) > 20 {
		return res, fmt.Errorf("instagram: carousel requires between 2 and 20 items, got %d", len(req.Items))
	}

	isCarousel := true
	for i, item := range req.Items {
		if strings.TrimSpace(item.ImageURL) == "" && strings.TrimSpace(item.VideoURL) == "" {
			return res, fmt.Errorf("instagram: carousel item %d requires image_url or video_url", i)
		}
		params := CreateMediaParams{
			IGUserID:       req.IGUserID,
			ImageURL:       item.ImageURL,
			VideoURL:       item.VideoURL,
			AltText:        item.AltText,
			IsCarouselItem: &isCarousel,
		}
		if item.VideoURL != "" {
			params.MediaType = "VIDEO"
		}
		created, _, err := c.CreateMedia(ctx, params)
		if err != nil {
			return res, fmt.Errorf("instagram: create carousel child %d: %w", i, err)
		}
		childID := extractID(created.Data)
		if childID == "" {
			return res, fmt.Errorf("instagram: create carousel child %d returned empty container id", i)
		}
		res.ChildContainerIDs = append(res.ChildContainerIDs, childID)

		status, err := c.waitForContainerReady(ctx, childID)
		res.LastStatus = status
		if err != nil {
			return res, fmt.Errorf("instagram: carousel child %d (%s): %w", i, childID, err)
		}
	}

	parent, _, err := c.CreateCarousel(ctx, CreateCarouselParams{
		IGUserID: req.IGUserID,
		Children: res.ChildContainerIDs,
		Caption:  req.Caption,
	})
	if err != nil {
		return res, fmt.Errorf("instagram: create carousel container: %w", err)
	}
	res.CarouselContainerID = extractID(parent.Data)
	if res.CarouselContainerID == "" {
		return res, errors.New("instagram: create carousel container returned empty container id")
	}

	status, err := c.waitForContainerReady(ctx, res.CarouselContainerID)
	res.LastStatus = status
	if err != nil {
		return res, err
	}

	pub, _, err := c.PublishMedia(ctx, PublishMediaParams{
		IGUserID:   req.IGUserID,
		CreationID: res.CarouselContainerID,
	})
	res.PublishLogID = pub.LogID
	if err != nil {
		return res, fmt.Errorf("instagram: publish carousel %s: %w", res.CarouselContainerID, err)
	}
	res.MediaID = extractID(pub.Data)
	if res.MediaID == "" {
		return res, fmt.Errorf("%w (container=%s, log_id=%s)", ErrPublishResultUncertain, res.CarouselContainerID, res.PublishLogID)
	}
	return res, nil
}

// waitForContainerReady polls [Client.GetPostStatus] until containerID reaches
// [StatusFinished]. Any terminal failure state (ERROR, EXPIRED) or exhaustion
// of maxPollAttempts returns [ErrMediaNotReady].
func (c *Client) waitForContainerReady(ctx context.Context, containerID string) (string, error) {
	var lastStatus string
	for attempt := 1; attempt <= c.maxPollAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return lastStatus, fmt.Errorf("instagram: poll container %s canceled: %w", containerID, err)
		}
		res, _, err := c.GetPostStatus(ctx, GetPostStatusParams{
			CreationID: containerID,
		})
		if err != nil {
			return lastStatus, fmt.Errorf("instagram: poll container %s status: %w", containerID, err)
		}
		lastStatus = extractStatusCode(res.Data)
		switch lastStatus {
		case StatusFinished:
			return lastStatus, nil
		case StatusError, StatusExpired:
			return lastStatus, fmt.Errorf("%w: container %s status is %s", ErrMediaNotReady, containerID, lastStatus)
		case StatusInProgress:
			// Continue polling below.
		default:
			return lastStatus, fmt.Errorf("%w: container %s returned non-final status %q", ErrMediaNotReady, containerID, lastStatus)
		}

		if attempt == c.maxPollAttempts {
			break
		}
		if err := sleepContext(ctx, c.pollInterval); err != nil {
			return lastStatus, fmt.Errorf("instagram: poll container %s canceled: %w", containerID, err)
		}
	}
	return lastStatus, fmt.Errorf("%w: container %s still %s after %d attempts", ErrMediaNotReady, containerID, lastStatus, c.maxPollAttempts)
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

// extractID extracts an "id" or "creation_id" string from a tool result JSON
// object or JSON-encoded string.
func extractID(data json.RawMessage) string {
	var obj struct {
		ID         string `json:"id"`
		CreationID string `json:"creation_id"`
	}
	if err := json.Unmarshal(unwrapToolData(data), &obj); err != nil {
		return ""
	}
	if obj.ID != "" {
		return obj.ID
	}
	return obj.CreationID
}

// extractStatusCode extracts the upper-cased "status_code" or "status" field
// from a GetPostStatus JSON payload or JSON-encoded string.
func extractStatusCode(data json.RawMessage) string {
	var obj struct {
		StatusCode string `json:"status_code"`
		Status     string `json:"status"`
	}
	if err := json.Unmarshal(unwrapToolData(data), &obj); err != nil {
		return ""
	}
	if obj.StatusCode != "" {
		return strings.ToUpper(strings.TrimSpace(obj.StatusCode))
	}
	return strings.ToUpper(strings.TrimSpace(obj.Status))
}
