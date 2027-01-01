package facebook

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Scheduling bounds enforced by Meta for scheduled Page posts.
const (
	// minScheduleAhead is Meta's minimum lead time for scheduled posts.
	minScheduleAhead = 10 * time.Minute
	// maxScheduleMonths is Meta's maximum horizon (6 months) for scheduled posts.
	maxScheduleMonths = 6
	// defaultMaxPages bounds cursor-based pagination when MaxPages is omitted.
	defaultMaxPages = 10
)

// nowFunc returns the current time and is overridden in tests.
var nowFunc = time.Now

// ManagedPage describes a Facebook Page returned by [Client.ListPages].
//
// For security, ManagedPage intentionally omits any Page access token returned
// by Meta. Callers that need the raw upstream payload should inspect
// [ListPagesResult.Raw] with care and never log it.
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

// String returns a safe single-line summary of the Page without secrets.
func (p ManagedPage) String() string {
	return fmt.Sprintf("ManagedPage{ID:%q, Name:%q, Category:%q}", p.ID, p.Name, p.Category)
}

// GoString returns the same safe summary as [ManagedPage.String] so %#v never
// leaks sensitive fields.
func (p ManagedPage) GoString() string {
	return p.String()
}

// ListPagesInput configures [Client.ListPages].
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

// ListPagesResult holds the Pages collected by [Client.ListPages].
//
// Raw and PageRaw contain the raw JSON responses from
// FACEBOOK_LIST_MANAGED_PAGES and may include Page access tokens returned by
// Meta; never log Raw or PageRaw directly.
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

// String returns a safe summary of the listing without exposing Raw or any
// Page access token.
func (r ListPagesResult) String() string {
	return fmt.Sprintf("ListPagesResult{Pages:%d, HasNext:%t, LogID:%q}", len(r.Pages), r.NextCursor != "", r.LogID)
}

// GoString returns the same safe summary as [ListPagesResult.String] so %#v
// never prints Raw or any Page access token.
func (r ListPagesResult) GoString() string {
	return r.String()
}

// ListPages fetches Facebook Pages managed by the connected account across one
// or more cursor pages. It stops at MaxPages (default 10) or MaxItems, detects
// repeated cursors with [ErrCursorLoop], and never exposes Page access tokens
// on [ManagedPage] or [ListPagesResult.String].
func (c *Client) ListPages(ctx context.Context, in ListPagesInput) (ListPagesResult, error) {
	if in.Limit < 0 {
		return ListPagesResult{}, errors.New("facebook: limit must not be negative")
	}
	if in.MaxPages < 0 {
		return ListPagesResult{}, errors.New("facebook: max_pages must not be negative")
	}
	if in.MaxItems < 0 {
		return ListPagesResult{}, errors.New("facebook: max_items must not be negative")
	}

	maxPages := in.MaxPages
	if maxPages == 0 {
		maxPages = defaultMaxPages
	}

	var result ListPagesResult
	seenCursors := make(map[string]struct{})
	cursor := strings.TrimSpace(in.After)
	if cursor != "" {
		seenCursors[cursor] = struct{}{}
	}

	for pageNum := 0; pageNum < maxPages; pageNum++ {
		params := ListManagedPagesParams{
			UserID: strings.TrimSpace(in.UserID),
			Fields: strings.TrimSpace(in.Fields),
			After:  cursor,
		}
		if in.Limit > 0 {
			limit := in.Limit
			params.Limit = &limit
		}

		res, _, err := c.ListManagedPages(ctx, params)
		result.LogID = res.LogID
		result.Raw = res.Data
		if res.LogID != "" {
			result.LogIDs = append(result.LogIDs, res.LogID)
		}
		if len(res.Data) > 0 {
			result.PageRaw = append(result.PageRaw, res.Data)
		}
		if err != nil {
			return result, err
		}

		pages, nextCursor, err := decodeManagedPages(res.Data)
		if err != nil {
			return result, err
		}

		result.Pages = append(result.Pages, pages...)
		result.NextCursor = nextCursor

		if in.MaxItems > 0 && len(result.Pages) >= in.MaxItems {
			return result, nil
		}
		if nextCursor == "" {
			return result, nil
		}
		if _, seen := seenCursors[nextCursor]; seen {
			return result, ErrCursorLoop
		}
		seenCursors[nextCursor] = struct{}{}
		cursor = nextCursor
	}

	return result, nil
}

// PublishPostInput configures [Client.PublishPost].
//
// Message is sent verbatim without trimming whitespace.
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

// PublishPostResult holds identifiers returned by [Client.PublishPost].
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

// PublishPost publishes a text, link, single-photo, or multi-photo post to a
// Facebook Page, optionally scheduling text and single-photo posts within
// Meta's allowed window. This write action is never retried automatically.
func (c *Client) PublishPost(ctx context.Context, in PublishPostInput) (PublishPostResult, error) {
	pageID := strings.TrimSpace(in.PageID)
	if pageID == "" {
		return PublishPostResult{}, errors.New("facebook: page_id is required")
	}

	photoURL := strings.TrimSpace(in.PhotoURL)
	link := strings.TrimSpace(in.Link)

	cleanedPhotos := make([]string, 0, len(in.PhotoURLs))
	for _, u := range in.PhotoURLs {
		trimmed := strings.TrimSpace(u)
		if trimmed == "" {
			return PublishPostResult{}, errors.New("facebook: photo_urls must not contain empty URLs")
		}
		cleanedPhotos = append(cleanedPhotos, trimmed)
	}

	if photoURL != "" && len(cleanedPhotos) > 0 {
		return PublishPostResult{}, errors.New("facebook: specify either photo_url or photo_urls, not both")
	}
	if link != "" && (photoURL != "" || len(cleanedPhotos) > 0) {
		return PublishPostResult{}, errors.New("facebook: link cannot be combined with photo_url or photo_urls")
	}
	if len(cleanedPhotos) > 0 && in.Published != nil {
		return PublishPostResult{}, errors.New("facebook: published is not supported for multi-photo posts")
	}

	var scheduledUnix *int64
	var scheduledUTC *time.Time
	if in.ScheduledAt != nil {
		if in.Published != nil && *in.Published {
			return PublishPostResult{}, errors.New("facebook: scheduled_at cannot be combined with published=true")
		}
		if len(cleanedPhotos) > 0 {
			return PublishPostResult{}, errors.New("facebook: scheduled_at is not supported for multi-photo posts")
		}
		var schedErr error
		if photoURL != "" {
			schedErr = validateFutureScheduleTime(*in.ScheduledAt)
		} else {
			schedErr = validateMinAheadScheduleTime(*in.ScheduledAt)
		}
		if schedErr != nil {
			return PublishPostResult{}, schedErr
		}
		t := in.ScheduledAt.UTC()
		unix := t.Unix()
		scheduledUTC = &t
		scheduledUnix = &unix
	}

	var (
		res ToolResult
		err error
	)

	switch {
	case len(cleanedPhotos) > 0:
		res, _, err = c.CreateMultiPhotoPost(ctx, CreateMultiPhotoPostParams{
			PageID:    pageID,
			Message:   in.Message,
			PhotoURLs: cleanedPhotos,
		})
	case photoURL != "":
		params := CreatePhotoPostParams{
			PageID:  pageID,
			URL:     photoURL,
			Message: in.Message,
		}
		if scheduledUnix != nil {
			f := false
			params.Published = &f
			params.ScheduledPublishTime = scheduledUnix
		} else if in.Published != nil {
			p := *in.Published
			params.Published = &p
		}
		res, _, err = c.CreatePhotoPost(ctx, params)
	default:
		if strings.TrimSpace(in.Message) == "" {
			return PublishPostResult{}, errors.New("facebook: message is required for text and link posts")
		}
		params := CreatePostParams{
			PageID:  pageID,
			Message: in.Message,
			Link:    link,
		}
		if scheduledUnix != nil {
			f := false
			params.Published = &f
			params.ScheduledPublishTime = scheduledUnix
		} else if in.Published != nil {
			p := *in.Published
			params.Published = &p
		}
		res, _, err = c.CreatePost(ctx, params)
	}

	out := PublishPostResult{
		ScheduledAt: scheduledUTC,
		LogID:       res.LogID,
		Raw:         res.Data,
	}
	if err != nil {
		return out, err
	}

	postID, photoID := extractPublishIDs(res.Data)
	out.PostID = postID
	out.PhotoID = photoID
	if postID == "" && photoID == "" {
		return out, ErrPublishResultUncertain
	}
	return out, nil
}

// RescheduleScheduledPostInput configures [Client.RescheduleScheduledPost].
type RescheduleScheduledPostInput struct {
	// PageID is the optional numeric Page ID that owns the scheduled post.
	PageID string
	// PostID is the scheduled post identifier (required).
	PostID string
	// ScheduledAt is the new UTC publish time (10 minutes to 6 months ahead).
	ScheduledAt time.Time
}

// RescheduleScheduledPostResult holds the outcome of
// [Client.RescheduleScheduledPost].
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

// RescheduleScheduledPost updates the scheduled publish time of an existing
// unpublished Page post after verifying Meta's 10-minute to 6-month window.
// This write action is never retried automatically.
func (c *Client) RescheduleScheduledPost(ctx context.Context, in RescheduleScheduledPostInput) (RescheduleScheduledPostResult, error) {
	postID := strings.TrimSpace(in.PostID)
	if postID == "" {
		return RescheduleScheduledPostResult{}, errors.New("facebook: post_id is required")
	}
	if err := validateRescheduleTime(in.ScheduledAt); err != nil {
		return RescheduleScheduledPostResult{}, err
	}

	scheduledUTC := in.ScheduledAt.UTC()
	res, _, err := c.ReschedulePost(ctx, ReschedulePostParams{
		PageID:               strings.TrimSpace(in.PageID),
		PostID:               postID,
		ScheduledPublishTime: scheduledUTC.Unix(),
	})
	out := RescheduleScheduledPostResult{
		PostID:      postID,
		ScheduledAt: scheduledUTC,
		LogID:       res.LogID,
		Raw:         res.Data,
	}
	if err != nil {
		return out, err
	}
	if !isRecognizedObject(res.Data) {
		return out, ErrUnrecognizedResponse
	}
	return out, nil
}

// ReplyCommentInput configures [Client.ReplyComment].
//
// Message is sent verbatim without trimming whitespace.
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

// ReplyCommentResult holds identifiers returned by [Client.ReplyComment].
type ReplyCommentResult struct {
	// CommentID is the newly created comment identifier.
	CommentID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the original JSON response payload.
	Raw json.RawMessage
}

// ReplyComment publishes a comment on a Page post or replies to an existing
// comment. This action cannot be undone automatically and is never retried.
func (c *Client) ReplyComment(ctx context.Context, in ReplyCommentInput) (ReplyCommentResult, error) {
	objectID := strings.TrimSpace(in.ObjectID)
	if objectID == "" {
		return ReplyCommentResult{}, errors.New("facebook: object_id is required")
	}
	if strings.TrimSpace(in.Message) == "" {
		return ReplyCommentResult{}, errors.New("facebook: message is required")
	}

	res, _, err := c.CreateComment(ctx, CreateCommentParams{
		PageID:             strings.TrimSpace(in.PageID),
		ObjectID:           objectID,
		Message:            in.Message,
		AttachmentID:       strings.TrimSpace(in.AttachmentID),
		AttachmentURL:      strings.TrimSpace(in.AttachmentURL),
		AttachmentShareURL: strings.TrimSpace(in.AttachmentShareURL),
	})
	out := ReplyCommentResult{
		LogID: res.LogID,
		Raw:   res.Data,
	}
	if err != nil {
		return out, err
	}

	commentID := extractFirstString(res.Data, "comment_id", "id")
	out.CommentID = commentID
	if commentID == "" {
		return out, ErrCommentResultUncertain
	}
	return out, nil
}

// SendMessengerInput configures [Client.SendMessenger].
//
// Provide either Text (sent verbatim) or MediaURL + MediaType ("image",
// "video", "audio", or "file").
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

// SendMessengerResult holds identifiers returned by [Client.SendMessenger].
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

// SendMessenger sends a text or media message from a Facebook Page to a user
// via Messenger. Sent messages cannot be undone and are never retried.
func (c *Client) SendMessenger(ctx context.Context, in SendMessengerInput) (SendMessengerResult, error) {
	pageID := strings.TrimSpace(in.PageID)
	if pageID == "" {
		return SendMessengerResult{}, errors.New("facebook: page_id is required")
	}
	recipientID := strings.TrimSpace(in.RecipientID)
	if recipientID == "" {
		return SendMessengerResult{}, errors.New("facebook: recipient_id is required")
	}

	mediaURL := strings.TrimSpace(in.MediaURL)
	mediaType := strings.ToLower(strings.TrimSpace(in.MediaType))
	hasText := strings.TrimSpace(in.Text) != ""
	hasMedia := mediaURL != ""

	if hasText && hasMedia {
		return SendMessengerResult{}, errors.New("facebook: specify either text or media_url, not both")
	}
	if !hasText && !hasMedia {
		return SendMessengerResult{}, errors.New("facebook: either text or media_url is required")
	}
	if hasText && (mediaType != "" || in.IsReusable != nil) {
		return SendMessengerResult{}, errors.New("facebook: media_type and is_reusable require media_url")
	}

	var (
		res ToolResult
		err error
	)
	if hasMedia {
		switch mediaType {
		case "image", "video", "audio", "file":
		default:
			return SendMessengerResult{}, errors.New("facebook: media_type must be one of image, video, audio, or file")
		}
		res, _, err = c.SendMediaMessage(ctx, SendMediaMessageParams{
			PageID:        pageID,
			RecipientID:   recipientID,
			MediaURL:      mediaURL,
			MediaType:     mediaType,
			IsReusable:    in.IsReusable,
			MessagingType: strings.TrimSpace(in.MessagingType),
			Tag:           strings.TrimSpace(in.Tag),
		})
	} else {
		res, _, err = c.SendMessage(ctx, SendMessageParams{
			PageID:        pageID,
			RecipientID:   recipientID,
			MessageText:   in.Text,
			MessagingType: strings.TrimSpace(in.MessagingType),
			Tag:           strings.TrimSpace(in.Tag),
		})
	}

	out := SendMessengerResult{
		RecipientID: recipientID,
		LogID:       res.LogID,
		Raw:         res.Data,
	}
	if err != nil {
		return out, err
	}

	if rec := extractFirstString(res.Data, "recipient_id"); rec != "" {
		out.RecipientID = rec
	}
	out.MessageID = extractFirstString(res.Data, "message_id", "id")
	if out.MessageID == "" {
		return out, ErrMessageResultUncertain
	}
	return out, nil
}

// MetricValue holds one data point within a [MetricSeries].
type MetricValue struct {
	// Value is the raw JSON metric value (number or breakdown object).
	Value json.RawMessage `json:"value"`
	// EndTime is the ISO 8601 end timestamp for the measurement window.
	EndTime string `json:"end_time"`
}

// MetricSeries describes a single Facebook Insights metric series.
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

// PageMetricsSummaryInput configures [Client.PageMetricsSummary].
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

// PageMetricsSummaryResult holds Page and optional post insights returned by
// [Client.PageMetricsSummary].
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

// PageMetricsSummary fetches Page-level insights and, when PostIDs is
// provided, per-post insights for each post. If a post fails partway through,
// already-collected metrics, all LogIDs, per-call raw payloads, and
// FailedPostID are returned along with a wrapped error naming the failing post.
// Unrecognized response shapes return [ErrUnrecognizedResponse] along with Raw
// and LogID.
func (c *Client) PageMetricsSummary(ctx context.Context, in PageMetricsSummaryInput) (PageMetricsSummaryResult, error) {
	pageID := strings.TrimSpace(in.PageID)
	if pageID == "" {
		return PageMetricsSummaryResult{}, errors.New("facebook: page_id is required")
	}

	cleanedPosts := make([]string, 0, len(in.PostIDs))
	for _, id := range in.PostIDs {
		trimmed := strings.TrimSpace(id)
		if trimmed == "" {
			return PageMetricsSummaryResult{}, errors.New("facebook: post_ids must not contain empty IDs")
		}
		cleanedPosts = append(cleanedPosts, trimmed)
	}
	if len(cleanedPosts) == 0 && (strings.TrimSpace(in.PostMetrics) != "" || strings.TrimSpace(in.PostPeriod) != "") {
		return PageMetricsSummaryResult{}, errors.New("facebook: post_metrics and post_period require post_ids")
	}

	pageRes, _, err := c.GetPageInsights(ctx, GetPageInsightsParams{
		PageID:  pageID,
		Metrics: strings.TrimSpace(in.Metrics),
		Period:  strings.TrimSpace(in.Period),
		Since:   strings.TrimSpace(in.Since),
		Until:   strings.TrimSpace(in.Until),
	})
	out := PageMetricsSummaryResult{
		PageRaw: pageRes.Data,
		LogID:   pageRes.LogID,
		Raw:     pageRes.Data,
	}
	if pageRes.LogID != "" {
		out.LogIDs = append(out.LogIDs, pageRes.LogID)
	}
	if err != nil {
		return out, err
	}

	pageMetrics, err := decodeMetricSeries(pageRes.Data)
	if err != nil {
		return out, err
	}
	out.PageMetrics = pageMetrics

	if len(cleanedPosts) > 0 {
		out.PostMetrics = make(map[string][]MetricSeries, len(cleanedPosts))
		out.PostRaw = make(map[string]json.RawMessage, len(cleanedPosts))
		for _, postID := range cleanedPosts {
			postRes, _, postErr := c.GetPostInsights(ctx, GetPostInsightsParams{
				PageID:  pageID,
				PostID:  postID,
				Metrics: strings.TrimSpace(in.PostMetrics),
				Period:  strings.TrimSpace(in.PostPeriod),
			})
			out.LogID = postRes.LogID
			out.Raw = postRes.Data
			out.PostRaw[postID] = postRes.Data
			if postRes.LogID != "" {
				out.LogIDs = append(out.LogIDs, postRes.LogID)
			}
			if postErr != nil {
				out.FailedPostID = postID
				return out, fmt.Errorf("facebook: post %s insights failed: %w", postID, postErr)
			}
			series, decErr := decodeMetricSeries(postRes.Data)
			if decErr != nil {
				out.FailedPostID = postID
				return out, fmt.Errorf("facebook: post %s insights failed: %w", postID, decErr)
			}
			out.PostMetrics[postID] = series
		}
	}

	return out, nil
}

// validateFutureScheduleTime verifies t is strictly in the future (required by
// FACEBOOK_CREATE_PHOTO_POST).
func validateFutureScheduleTime(t time.Time) error {
	if t.IsZero() || !t.UTC().After(nowFunc().UTC()) {
		return fmt.Errorf("%w: photo post requires a future UTC timestamp", ErrScheduleOutOfRange)
	}
	return nil
}

// validateMinAheadScheduleTime verifies t is at least 10 minutes in the future
// (required by FACEBOOK_CREATE_POST).
func validateMinAheadScheduleTime(t time.Time) error {
	if t.IsZero() || t.UTC().Before(nowFunc().UTC().Add(minScheduleAhead)) {
		return fmt.Errorf("%w: text post must be scheduled at least 10 minutes in the future", ErrScheduleOutOfRange)
	}
	return nil
}

// validateRescheduleTime verifies t lies within Meta's accepted rescheduling
// window of 10 minutes to 6 months ahead (required by FACEBOOK_RESCHEDULE_POST).
func validateRescheduleTime(t time.Time) error {
	if t.IsZero() {
		return fmt.Errorf("%w: rescheduled post requires a timestamp between 10 minutes and 6 months in the future", ErrScheduleOutOfRange)
	}
	now := nowFunc().UTC()
	target := t.UTC()
	minAllowed := now.Add(minScheduleAhead)
	maxAllowed := now.AddDate(0, maxScheduleMonths, 0)
	if target.Before(minAllowed) {
		return fmt.Errorf("%w: rescheduled post must be at least 10 minutes in the future", ErrScheduleOutOfRange)
	}
	if target.After(maxAllowed) {
		return fmt.Errorf("%w: rescheduled post must be no more than 6 months in the future", ErrScheduleOutOfRange)
	}
	return nil
}

// decodeManagedPages parses a FACEBOOK_LIST_MANAGED_PAGES payload into
// [ManagedPage] values without extracting any access_token field.
func decodeManagedPages(raw json.RawMessage) ([]ManagedPage, string, error) {
	unwrapped := unwrapToolData(raw)
	if len(unwrapped) == 0 {
		return nil, "", ErrUnrecognizedResponse
	}

	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(unwrapped, &envelope); err != nil {
		return nil, "", ErrUnrecognizedResponse
	}

	// Unwrap nested "response_data" when present.
	if nested, ok := envelope["response_data"]; ok {
		var nestedMap map[string]json.RawMessage
		if err := json.Unmarshal(nested, &nestedMap); err == nil {
			envelope = nestedMap
		}
	}

	var rawItems json.RawMessage
	for _, key := range []string{"pages", "data", "items"} {
		if v, ok := envelope[key]; ok {
			rawItems = v
			break
		}
	}
	if len(rawItems) == 0 {
		return nil, "", ErrUnrecognizedResponse
	}

	var items []json.RawMessage
	if err := json.Unmarshal(rawItems, &items); err != nil {
		return nil, "", fmt.Errorf("facebook: decode managed pages list: %w", err)
	}

	pages := make([]ManagedPage, 0, len(items))
	for i, item := range items {
		var wire struct {
			ID       string   `json:"id"`
			Name     string   `json:"name"`
			Category string   `json:"category"`
			Tasks    []string `json:"tasks"`
		}
		if err := json.Unmarshal(item, &wire); err != nil {
			return nil, "", fmt.Errorf("facebook: decode managed page at index %d: %w", i, err)
		}
		pages = append(pages, ManagedPage{
			ID:       wire.ID,
			Name:     wire.Name,
			Category: wire.Category,
			Tasks:    wire.Tasks,
		})
	}

	nextCursor := extractNextCursor(envelope)
	return pages, nextCursor, nil
}

// extractNextCursor extracts paging.cursors.after or top-level next_cursor
// from a Meta Graph API list envelope.
func extractNextCursor(envelope map[string]json.RawMessage) string {
	if rawPaging, ok := envelope["paging"]; ok {
		var paging struct {
			Next    string `json:"next"`
			Cursors struct {
				After string `json:"after"`
			} `json:"cursors"`
		}
		if err := json.Unmarshal(rawPaging, &paging); err == nil {
			if paging.Next != "" && strings.TrimSpace(paging.Cursors.After) != "" {
				return strings.TrimSpace(paging.Cursors.After)
			}
		}
	}
	for _, key := range []string{"next_cursor", "after"} {
		if rawVal, ok := envelope[key]; ok {
			var s string
			if err := json.Unmarshal(rawVal, &s); err == nil && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

// decodeMetricSeries parses a Page or post insights payload into [MetricSeries].
func decodeMetricSeries(raw json.RawMessage) ([]MetricSeries, error) {
	unwrapped := unwrapToolData(raw)
	if len(unwrapped) == 0 {
		return nil, ErrUnrecognizedResponse
	}

	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(unwrapped, &envelope); err != nil {
		return nil, ErrUnrecognizedResponse
	}

	if nested, ok := envelope["response_data"]; ok {
		var nestedMap map[string]json.RawMessage
		if err := json.Unmarshal(nested, &nestedMap); err == nil {
			envelope = nestedMap
		}
	}

	var rawItems json.RawMessage
	for _, key := range []string{"data", "insights", "metrics"} {
		if v, ok := envelope[key]; ok {
			rawItems = v
			break
		}
	}
	if len(rawItems) == 0 {
		return nil, ErrUnrecognizedResponse
	}

	var items []json.RawMessage
	if err := json.Unmarshal(rawItems, &items); err != nil {
		return nil, fmt.Errorf("facebook: decode metrics list: %w", err)
	}

	series := make([]MetricSeries, 0, len(items))
	for i, item := range items {
		var s MetricSeries
		if err := json.Unmarshal(item, &s); err != nil {
			return nil, fmt.Errorf("facebook: decode metric at index %d: %w", i, err)
		}
		series = append(series, s)
	}
	return series, nil
}

// extractPublishIDs extracts post_id and photo_id from a publish tool response.
func extractPublishIDs(raw json.RawMessage) (postID, photoID string) {
	unwrapped := unwrapToolData(raw)
	if len(unwrapped) == 0 {
		return "", ""
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(unwrapped, &obj); err != nil {
		return "", ""
	}
	if nested, ok := obj["response_data"]; ok {
		var nestedMap map[string]json.RawMessage
		if err := json.Unmarshal(nested, &nestedMap); err == nil {
			obj = nestedMap
		}
	}
	postID = firstStringInMap(obj, "post_id", "id")
	photoID = firstStringInMap(obj, "photo_id")
	if photoID == "" && postID != "" && firstStringInMap(obj, "post_id") != "" {
		photoID = firstStringInMap(obj, "id")
	}
	return postID, photoID
}

// extractFirstString unwraps raw and returns the first non-empty string field
// matching keys.
func extractFirstString(raw json.RawMessage, keys ...string) string {
	unwrapped := unwrapToolData(raw)
	if len(unwrapped) == 0 {
		return ""
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(unwrapped, &obj); err != nil {
		return ""
	}
	if nested, ok := obj["response_data"]; ok {
		var nestedMap map[string]json.RawMessage
		if err := json.Unmarshal(nested, &nestedMap); err == nil {
			obj = nestedMap
		}
	}
	return firstStringInMap(obj, keys...)
}

// firstStringInMap returns the first non-empty scalar string value for keys.
func firstStringInMap(obj map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		if raw, ok := obj[k]; ok {
			if s := strings.TrimSpace(parseJSONScalar(raw)); s != "" {
				return s
			}
		}
	}
	return ""
}

// isRecognizedObject reports whether raw unwraps to a non-empty JSON object.
func isRecognizedObject(raw json.RawMessage) bool {
	unwrapped := unwrapToolData(raw)
	if len(unwrapped) == 0 {
		return false
	}
	var obj map[string]json.RawMessage
	return json.Unmarshal(unwrapped, &obj) == nil && obj != nil
}
