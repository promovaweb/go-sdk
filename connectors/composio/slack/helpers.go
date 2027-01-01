package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Limits and defaults derived from the official Composio Slack tool descriptions.
const (
	// maxScheduleHorizon is the Slack chat.scheduleMessage 120-day ceiling.
	maxScheduleHorizon = 120 * 24 * time.Hour
	// maxOpenDMUsers is the maximum number of user IDs accepted by SLACK_OPEN_DM.
	maxOpenDMUsers = 8
	// defaultThreadMaxPages bounds [Client.ReadThread] pagination when MaxPages is 0.
	defaultThreadMaxPages = 50
	// defaultSearchCount is the Slack search.messages default page size.
	defaultSearchCount = 20
	// maxSearchCount is the Slack search.messages maximum per-page count.
	maxSearchCount = 100
)

// broadcastMentionRe matches Slack broadcast and user-group mention entities:
// <!channel>, <!here>, <!everyone>, and <!subteam^ID>, with optional |label.
// Plain "@channel", "@here", or "@everyone" text in markdown_text does not
// trigger Slack notifications according to Slack's API documentation.
var broadcastMentionRe = regexp.MustCompile(`(?i)<!(?:channel|here|everyone|subteam\^[^|>]+)(?:\|[^>]*)?>`)

// containsBroadcastMention reports whether text contains a Slack broadcast or
// user-group mention entity that notifies multiple people.
func containsBroadcastMention(text string) bool {
	return broadcastMentionRe.MatchString(text)
}

// validateSlackTS validates that ts has Slack's "seconds.microseconds" form.
func validateSlackTS(ts string) error {
	dot := strings.IndexByte(ts, '.')
	if dot <= 0 || dot >= len(ts)-1 {
		return errors.New("slack: thread_ts must be in Slack timestamp format (e.g. 1234567890.123456)")
	}
	if !allDigits(ts[:dot]) || !allDigits(ts[dot+1:]) {
		return errors.New("slack: thread_ts must be in Slack timestamp format (e.g. 1234567890.123456)")
	}
	return nil
}

// allDigits reports whether s is non-empty and consists only of ASCII digits.
func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// compareSlackTS orders two Slack timestamp strings chronologically without
// converting through float64, preserving full microsecond precision.
func compareSlackTS(a, b string) int {
	aSec, aFrac, aOK := splitSlackTS(a)
	bSec, bFrac, bOK := splitSlackTS(b)
	if !aOK || !bOK {
		return strings.Compare(a, b)
	}
	if cmp := compareDecimalDigits(aSec, bSec); cmp != 0 {
		return cmp
	}
	maxLen := max(len(aFrac), len(bFrac))
	for i := range maxLen {
		var ca, cb byte = '0', '0'
		if i < len(aFrac) {
			ca = aFrac[i]
		}
		if i < len(bFrac) {
			cb = bFrac[i]
		}
		if ca != cb {
			if ca < cb {
				return -1
			}
			return 1
		}
	}
	return 0
}

// splitSlackTS splits a Slack timestamp into integer and fractional digit parts.
func splitSlackTS(ts string) (string, string, bool) {
	dot := strings.IndexByte(ts, '.')
	if dot <= 0 || dot >= len(ts)-1 {
		return "", "", false
	}
	sec, frac := ts[:dot], ts[dot+1:]
	if !allDigits(sec) || !allDigits(frac) {
		return "", "", false
	}
	return sec, frac, true
}

// compareDecimalDigits compares two non-negative ASCII decimal integers without
// overflow or floating-point rounding.
func compareDecimalDigits(a, b string) int {
	a = strings.TrimLeft(a, "0")
	b = strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}

// WriteMessageRequest configures [Client.WriteMessage].
type WriteMessageRequest struct {
	// Channel is the destination channel ID or name (mutually exclusive with UserIDs).
	Channel string
	// UserIDs opens or resumes a DM (1 user) or MPIM (2-8 users) via SLACK_OPEN_DM
	// before posting (mutually exclusive with Channel).
	UserIDs []string
	// Markdown is the message content sent via Slack's native markdown_text
	// argument, preserved verbatim without TrimSpace (required).
	Markdown string
	// UnfurlLinks controls URL preview unfurling when non-nil.
	UnfurlLinks *bool
	// UnfurlMedia controls media preview unfurling when non-nil. Slack defaults
	// this to true, so pass a pointer to false to disable previews explicitly.
	UnfurlMedia *bool
	// AllowBroadcastMentions must be true to send <!channel>, <!here>,
	// <!everyone>, or <!subteam^ID> mentions.
	AllowBroadcastMentions bool
}

// ReplyThreadRequest configures [Client.ReplyThread].
type ReplyThreadRequest struct {
	// Channel is the destination channel ID or name (mutually exclusive with UserIDs).
	Channel string
	// UserIDs opens or resumes a DM/MPIM before replying (mutually exclusive with Channel).
	UserIDs []string
	// ThreadTS is the parent message timestamp in Slack format (required).
	ThreadTS string
	// Markdown is the reply content sent via markdown_text, preserved verbatim
	// without TrimSpace (required).
	Markdown string
	// BroadcastToChannel also posts the threaded reply to the main channel.
	BroadcastToChannel bool
	// UnfurlLinks controls URL preview unfurling when non-nil.
	UnfurlLinks *bool
	// UnfurlMedia controls media preview unfurling when non-nil.
	UnfurlMedia *bool
	// AllowBroadcastMentions must be true to send <!channel>, <!here>,
	// <!everyone>, or <!subteam^ID> mentions.
	AllowBroadcastMentions bool
}

// WriteMessageResult reports the outcome of [Client.WriteMessage] or
// [Client.ReplyThread].
type WriteMessageResult struct {
	// Channel is the destination channel ID (including the channel opened via
	// UserIDs even when the subsequent send fails).
	Channel string
	// TS is the posted message timestamp.
	TS string
	// ThreadTS is the parent thread timestamp when replying in a thread.
	ThreadTS string
	// LogID is the Composio execution log identifier of the last tool call.
	LogID string
	// LogIDs records the Composio log identifier of every tool call executed.
	LogIDs []string
	// Raw preserves the raw JSON payload of the last tool call.
	Raw json.RawMessage
	// Raws preserves the raw JSON payload of every tool call executed.
	Raws []json.RawMessage
}

// String formats r without exposing raw payloads or message content.
func (r WriteMessageResult) String() string {
	return fmt.Sprintf("WriteMessageResult{Channel:%q, TS:%q, ThreadTS:%q, LogID:%q}", r.Channel, r.TS, r.ThreadTS, r.LogID)
}

// GoString formats r safely for %#v without exposing raw payloads.
func (r WriteMessageResult) GoString() string {
	return r.String()
}

// WriteMessage posts a Markdown message to a Slack channel, private group, or
// direct message conversation via SLACK_SEND_MESSAGE (opening the DM first via
// SLACK_OPEN_DM when UserIDs is supplied).
//
// Broadcast and user-group mentions (<!channel>, <!here>, <!everyone>,
// <!subteam^ID>) are refused with [ErrBroadcastMentionNotAllowed] unless
// AllowBroadcastMentions is true. This write operation is never retried
// automatically.
func (c *Client) WriteMessage(ctx context.Context, req WriteMessageRequest) (WriteMessageResult, error) {
	if strings.TrimSpace(req.Markdown) == "" {
		return WriteMessageResult{}, errors.New("slack: markdown content is required")
	}
	if !req.AllowBroadcastMentions && containsBroadcastMention(req.Markdown) {
		return WriteMessageResult{}, ErrBroadcastMentionNotAllowed
	}

	channel, userIDs, err := validateDestination(req.Channel, req.UserIDs)
	if err != nil {
		return WriteMessageResult{}, err
	}

	var out WriteMessageResult
	if len(userIDs) > 0 {
		opened, logID, raw, openErr := c.openDMChannel(ctx, userIDs)
		out.LogID = logID
		if logID != "" {
			out.LogIDs = append(out.LogIDs, logID)
		}
		out.Raw = raw
		if len(raw) > 0 {
			out.Raws = append(out.Raws, raw)
		}
		if openErr != nil {
			return out, openErr
		}
		channel = opened
		out.Channel = channel
	} else {
		out.Channel = channel
	}

	toolRes, _, sendErr := c.SendMessage(ctx, SendMessageParams{
		Channel:      channel,
		MarkdownText: req.Markdown,
		UnfurlLinks:  req.UnfurlLinks,
		UnfurlMedia:  req.UnfurlMedia,
	})
	out.LogID = toolRes.LogID
	if toolRes.LogID != "" {
		out.LogIDs = append(out.LogIDs, toolRes.LogID)
	}
	out.Raw = toolRes.Data
	if len(toolRes.Data) > 0 {
		out.Raws = append(out.Raws, toolRes.Data)
	}
	if sendErr != nil {
		return out, sendErr
	}

	return parseWriteMessageOutcome(out, toolRes.Data, "")
}

// ReplyThread posts a Markdown reply to an existing Slack thread via
// SLACK_SEND_MESSAGE (opening the DM first via SLACK_OPEN_DM when UserIDs is
// supplied).
//
// Broadcast and user-group mentions are refused with
// [ErrBroadcastMentionNotAllowed] unless AllowBroadcastMentions is true. This
// write operation is never retried automatically.
func (c *Client) ReplyThread(ctx context.Context, req ReplyThreadRequest) (WriteMessageResult, error) {
	if strings.TrimSpace(req.Markdown) == "" {
		return WriteMessageResult{}, errors.New("slack: markdown content is required")
	}
	if !req.AllowBroadcastMentions && containsBroadcastMention(req.Markdown) {
		return WriteMessageResult{}, ErrBroadcastMentionNotAllowed
	}
	threadTS := strings.TrimSpace(req.ThreadTS)
	if err := validateSlackTS(threadTS); err != nil {
		return WriteMessageResult{}, err
	}

	channel, userIDs, err := validateDestination(req.Channel, req.UserIDs)
	if err != nil {
		return WriteMessageResult{}, err
	}

	var out WriteMessageResult
	out.ThreadTS = threadTS
	if len(userIDs) > 0 {
		opened, logID, raw, openErr := c.openDMChannel(ctx, userIDs)
		out.LogID = logID
		if logID != "" {
			out.LogIDs = append(out.LogIDs, logID)
		}
		out.Raw = raw
		if len(raw) > 0 {
			out.Raws = append(out.Raws, raw)
		}
		if openErr != nil {
			return out, openErr
		}
		channel = opened
		out.Channel = channel
	} else {
		out.Channel = channel
	}

	var broadcast *bool
	if req.BroadcastToChannel {
		v := true
		broadcast = &v
	}

	toolRes, _, sendErr := c.SendMessage(ctx, SendMessageParams{
		Channel:        channel,
		ThreadTs:       threadTS,
		MarkdownText:   req.Markdown,
		ReplyBroadcast: broadcast,
		UnfurlLinks:    req.UnfurlLinks,
		UnfurlMedia:    req.UnfurlMedia,
	})
	out.LogID = toolRes.LogID
	if toolRes.LogID != "" {
		out.LogIDs = append(out.LogIDs, toolRes.LogID)
	}
	out.Raw = toolRes.Data
	if len(toolRes.Data) > 0 {
		out.Raws = append(out.Raws, toolRes.Data)
	}
	if sendErr != nil {
		return out, sendErr
	}

	return parseWriteMessageOutcome(out, toolRes.Data, threadTS)
}

// parseWriteMessageOutcome extracts channel, ts, and thread_ts from a
// SLACK_SEND_MESSAGE payload.
func parseWriteMessageOutcome(out WriteMessageResult, raw json.RawMessage, fallbackThreadTS string) (WriteMessageResult, error) {
	root := unwrapNestedObject(raw, "data", "response_data")
	if root == nil {
		return out, fmt.Errorf("%w: missing message ts", ErrMessageResultUncertain)
	}
	if ch := firstString(root, "channel", "channel_id"); ch != "" {
		out.Channel = ch
	}
	out.TS = firstString(root, "ts", "message_ts")
	if msgObj := parseObject(root["message"]); msgObj != nil {
		if out.TS == "" {
			out.TS = firstString(msgObj, "ts")
		}
		if tts := firstString(msgObj, "thread_ts"); tts != "" {
			out.ThreadTS = tts
		}
	}
	if out.ThreadTS == "" {
		out.ThreadTS = firstString(root, "thread_ts")
	}
	if out.ThreadTS == "" {
		out.ThreadTS = fallbackThreadTS
	}
	if out.TS == "" {
		return out, fmt.Errorf("%w: missing message ts", ErrMessageResultUncertain)
	}
	return out, nil
}

// SchedulePostRequest configures [Client.SchedulePost].
type SchedulePostRequest struct {
	// Channel is the destination channel ID or name (mutually exclusive with UserIDs).
	Channel string
	// UserIDs opens or resumes a DM/MPIM before scheduling (mutually exclusive with Channel).
	UserIDs []string
	// PostAt is the future send time, strictly after now and at most 120 days
	// ahead (required). Slack evaluates timestamps in UTC.
	PostAt time.Time
	// Markdown is the scheduled message content, preserved verbatim without
	// TrimSpace (required).
	Markdown string
	// ThreadTS optionally schedules the message as a reply to a parent thread.
	ThreadTS string
	// BroadcastToChannel also posts a scheduled thread reply to the main
	// channel; requires ThreadTS.
	BroadcastToChannel bool
	// UnfurlLinks controls URL preview unfurling when non-nil. Note: Slack's
	// chat.scheduleMessage has a known limitation where this flag may not be
	// honored on scheduled messages.
	UnfurlLinks *bool
	// UnfurlMedia controls media preview unfurling when non-nil. Note: Slack's
	// chat.scheduleMessage has a known limitation where this flag may not be
	// honored on scheduled messages.
	UnfurlMedia *bool
	// AllowBroadcastMentions must be true to schedule <!channel>, <!here>,
	// <!everyone>, or <!subteam^ID> mentions.
	AllowBroadcastMentions bool
}

// SchedulePostResult reports the outcome of [Client.SchedulePost].
type SchedulePostResult struct {
	// ScheduledMessageID is the Slack scheduled_message_id used to cancel the
	// pending message with [Client.DeleteScheduledMessage].
	ScheduledMessageID string
	// Channel is the destination channel ID (including the channel opened via
	// UserIDs even when the subsequent schedule call fails).
	Channel string
	// PostAt is the scheduled UTC send time.
	PostAt time.Time
	// LogID is the Composio execution log identifier of the last tool call.
	LogID string
	// LogIDs records the Composio log identifier of every tool call executed.
	LogIDs []string
	// Raw preserves the raw JSON payload of the last tool call.
	Raw json.RawMessage
	// Raws preserves the raw JSON payload of every tool call executed.
	Raws []json.RawMessage
}

// String formats r without exposing raw payloads or message content.
func (r SchedulePostResult) String() string {
	return fmt.Sprintf("SchedulePostResult{ScheduledMessageID:%q, Channel:%q, PostAt:%q, LogID:%q}",
		r.ScheduledMessageID, r.Channel, r.PostAt.UTC().Format(time.RFC3339), r.LogID)
}

// GoString formats r safely for %#v without exposing raw payloads.
func (r SchedulePostResult) GoString() string {
	return r.String()
}

// SchedulePost schedules a Markdown message for future delivery via
// SLACK_SCHEDULE_MESSAGE (up to 120 days in advance).
//
// Broadcast and user-group mentions are refused with
// [ErrBroadcastMentionNotAllowed] unless AllowBroadcastMentions is true. This
// write operation is never retried automatically.
func (c *Client) SchedulePost(ctx context.Context, req SchedulePostRequest) (SchedulePostResult, error) {
	if strings.TrimSpace(req.Markdown) == "" {
		return SchedulePostResult{}, errors.New("slack: markdown content is required")
	}
	if !req.AllowBroadcastMentions && containsBroadcastMention(req.Markdown) {
		return SchedulePostResult{}, ErrBroadcastMentionNotAllowed
	}
	if req.PostAt.IsZero() {
		return SchedulePostResult{}, errors.New("slack: post_at is required")
	}
	now := c.now().UTC()
	postAtUTC := req.PostAt.UTC()
	if !postAtUTC.After(now) {
		return SchedulePostResult{}, errors.New("slack: post_at must be strictly in the future")
	}
	if postAtUTC.After(now.Add(maxScheduleHorizon)) {
		return SchedulePostResult{}, errors.New("slack: post_at exceeds Slack's 120-day scheduling limit")
	}

	threadTS := strings.TrimSpace(req.ThreadTS)
	if threadTS != "" {
		if err := validateSlackTS(threadTS); err != nil {
			return SchedulePostResult{}, err
		}
	} else if req.BroadcastToChannel {
		return SchedulePostResult{}, errors.New("slack: broadcast_to_channel requires thread_ts")
	}

	channel, userIDs, err := validateDestination(req.Channel, req.UserIDs)
	if err != nil {
		return SchedulePostResult{}, err
	}

	var out SchedulePostResult
	out.PostAt = postAtUTC
	if len(userIDs) > 0 {
		opened, logID, raw, openErr := c.openDMChannel(ctx, userIDs)
		out.LogID = logID
		if logID != "" {
			out.LogIDs = append(out.LogIDs, logID)
		}
		out.Raw = raw
		if len(raw) > 0 {
			out.Raws = append(out.Raws, raw)
		}
		if openErr != nil {
			return out, openErr
		}
		channel = opened
		out.Channel = channel
	} else {
		out.Channel = channel
	}

	var broadcast *bool
	if req.BroadcastToChannel {
		v := true
		broadcast = &v
	}

	toolRes, _, schedErr := c.ScheduleMessage(ctx, ScheduleMessageParams{
		Channel:        channel,
		PostAt:         strconv.FormatInt(postAtUTC.Unix(), 10),
		MarkdownText:   req.Markdown,
		ThreadTs:       threadTS,
		ReplyBroadcast: broadcast,
		UnfurlLinks:    req.UnfurlLinks,
		UnfurlMedia:    req.UnfurlMedia,
	})
	out.LogID = toolRes.LogID
	if toolRes.LogID != "" {
		out.LogIDs = append(out.LogIDs, toolRes.LogID)
	}
	out.Raw = toolRes.Data
	if len(toolRes.Data) > 0 {
		out.Raws = append(out.Raws, toolRes.Data)
	}
	if schedErr != nil {
		return out, schedErr
	}

	root := unwrapNestedObject(toolRes.Data, "data", "response_data")
	if root == nil {
		return out, fmt.Errorf("%w: missing scheduled_message_id", ErrMessageResultUncertain)
	}
	if ch := firstString(root, "channel", "channel_id"); ch != "" {
		out.Channel = ch
	}
	out.ScheduledMessageID = firstString(root, "scheduled_message_id")
	if tsVal, ok := parseOptionalInt64(root["post_at"]); ok {
		out.PostAt = time.Unix(tsVal, 0).UTC()
	}
	if out.ScheduledMessageID == "" {
		return out, fmt.Errorf("%w: missing scheduled_message_id", ErrMessageResultUncertain)
	}
	return out, nil
}

// ReadThreadRequest configures [Client.ReadThread].
type ReadThreadRequest struct {
	// Channel is the Slack channel or DM ID containing the thread (required).
	Channel string
	// ThreadTS is the parent message timestamp in Slack format (required).
	ThreadTS string
	// PageSize optionally overrides the Slack per-page limit (> 0).
	PageSize int64
	// MaxPages bounds the number of pages fetched (default 50; must be >= 0).
	MaxPages int
	// MaxMessages optionally caps the total number of messages returned (> 0).
	MaxMessages int
	// Oldest optionally restricts messages to timestamps at or after Oldest.
	Oldest string
	// Latest optionally restricts messages to timestamps at or before Latest.
	Latest string
	// Inclusive includes boundary messages when Oldest or Latest is specified.
	// Providing Inclusive without Oldest or Latest is rejected before sending.
	Inclusive *bool
	// IncludeAllMetadata requests full Slack message metadata when true.
	IncludeAllMetadata bool
}

// ThreadMessage represents one message in a Slack thread.
type ThreadMessage struct {
	// TS is the message timestamp.
	TS string
	// ThreadTS is the parent thread timestamp when reported by Slack.
	ThreadTS string
	// User is the author Slack user ID.
	User string
	// BotID is the bot ID when posted by a bot/app.
	BotID string
	// Text is the message text.
	Text string
	// Subtype is the optional Slack message subtype.
	Subtype string
	// ReplyCount is the expected number of replies on the parent message,
	// or nil when not reported.
	ReplyCount *int64
	// LatestReply is the timestamp of the latest reply on the parent message.
	LatestReply string
	// Raw preserves the original JSON object for this message.
	Raw json.RawMessage
}

// String formats m without exposing message text or raw personal data.
func (m ThreadMessage) String() string {
	return fmt.Sprintf("ThreadMessage{TS:%q, ThreadTS:%q, User:%q}", m.TS, m.ThreadTS, m.User)
}

// GoString formats m safely for %#v without exposing message text.
func (m ThreadMessage) GoString() string {
	return m.String()
}

// ThreadResult holds all messages read by [Client.ReadThread] in chronological
// order.
type ThreadResult struct {
	// Channel is the Slack channel ID.
	Channel string
	// ThreadTS is the parent message timestamp.
	ThreadTS string
	// Parent points to the root message of the thread when present.
	Parent *ThreadMessage
	// Messages holds every read message sorted chronologically by TS.
	Messages []ThreadMessage
	// ExpectedReplyCount is the parent message's reply_count when reported.
	ExpectedReplyCount *int64
	// PagesRead is the number of API pages fetched.
	PagesRead int
	// NextCursor holds the cursor to continue reading when stopped by MaxPages;
	// omitted when cut mid-page by MaxMessages so callers never skip items.
	NextCursor string
	// Truncated is true when more messages remained after MaxPages or MaxMessages.
	Truncated bool
	// LogIDs records every Composio log identifier from the paginated calls.
	LogIDs []string
	// Raw holds the raw JSON payload of the last page fetched.
	Raw json.RawMessage
	// Raws holds the raw JSON payload of every page fetched.
	Raws []json.RawMessage
}

// String formats r without exposing message text or raw payloads.
func (r ThreadResult) String() string {
	return fmt.Sprintf("ThreadResult{Channel:%q, ThreadTS:%q, Messages:%d, PagesRead:%d, Truncated:%t}",
		r.Channel, r.ThreadTS, len(r.Messages), r.PagesRead, r.Truncated)
}

// GoString formats r safely for %#v without exposing message text.
func (r ThreadResult) GoString() string {
	return r.String()
}

// ReadThread fetches a complete Slack thread in chronological order via
// SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION.
//
// Pagination stops cleanly when Slack returns no further cursor, when MaxPages
// or MaxMessages is reached, or with [ErrRepeatedCursor] (returning messages
// already read) if Slack repeats a cursor.
func (c *Client) ReadThread(ctx context.Context, req ReadThreadRequest) (ThreadResult, error) {
	channel := strings.TrimSpace(req.Channel)
	if channel == "" {
		return ThreadResult{}, errors.New("slack: channel is required")
	}
	threadTS := strings.TrimSpace(req.ThreadTS)
	if err := validateSlackTS(threadTS); err != nil {
		return ThreadResult{}, err
	}
	if req.PageSize < 0 {
		return ThreadResult{}, errors.New("slack: page_size must not be negative")
	}
	if req.MaxPages < 0 {
		return ThreadResult{}, errors.New("slack: max_pages must not be negative")
	}
	if req.MaxMessages < 0 {
		return ThreadResult{}, errors.New("slack: max_messages must not be negative")
	}
	oldest := strings.TrimSpace(req.Oldest)
	latest := strings.TrimSpace(req.Latest)
	if req.Inclusive != nil && oldest == "" && latest == "" {
		return ThreadResult{}, errors.New("slack: inclusive requires oldest or latest")
	}

	maxPages := req.MaxPages
	if maxPages == 0 {
		maxPages = defaultThreadMaxPages
	}

	out := ThreadResult{
		Channel:  channel,
		ThreadTS: threadTS,
	}

	var limitPtr *int64
	if req.PageSize > 0 {
		v := req.PageSize
		limitPtr = &v
	}
	var metaPtr *bool
	if req.IncludeAllMetadata {
		v := true
		metaPtr = &v
	}

	seenCursors := make(map[string]struct{})
	seenTS := make(map[string]struct{})
	cursor := ""

	for page := range maxPages {
		if cursor != "" {
			seenCursors[cursor] = struct{}{}
		}
		toolRes, _, err := c.FetchThreadReplies(ctx, FetchThreadRepliesParams{
			Channel:            channel,
			Ts:                 threadTS,
			Limit:              limitPtr,
			Cursor:             cursor,
			Oldest:             oldest,
			Latest:             latest,
			Inclusive:          req.Inclusive,
			IncludeAllMetadata: metaPtr,
		})
		if toolRes.LogID != "" {
			out.LogIDs = append(out.LogIDs, toolRes.LogID)
		}
		if len(toolRes.Data) > 0 {
			out.Raw = toolRes.Data
			out.Raws = append(out.Raws, toolRes.Data)
		}
		if err != nil {
			finalizeThreadResult(&out)
			return out, fmt.Errorf("slack: read thread page %d: %w", page+1, err)
		}

		root := unwrapNestedObject(toolRes.Data, "data", "response_data")
		if root == nil {
			finalizeThreadResult(&out)
			return out, fmt.Errorf("%w: expected JSON object", ErrUnrecognizedResponse)
		}
		rawMsgs, hasMsgs := root["messages"]
		if !hasMsgs {
			finalizeThreadResult(&out)
			return out, fmt.Errorf("%w: missing messages field", ErrUnrecognizedResponse)
		}

		msgs, parseErr := parseThreadMessages(rawMsgs)
		if parseErr != nil {
			finalizeThreadResult(&out)
			return out, parseErr
		}
		out.PagesRead++

		cutMidPage := false
		for _, m := range msgs {
			if m.TS != "" {
				if _, dup := seenTS[m.TS]; dup {
					continue
				}
				seenTS[m.TS] = struct{}{}
			}
			if req.MaxMessages > 0 && len(out.Messages) >= req.MaxMessages {
				cutMidPage = true
				break
			}
			out.Messages = append(out.Messages, m)
		}

		nextCursor := extractNextCursor(root)
		hasMore := parseBoolField(root["has_more"])
		if cutMidPage {
			out.Truncated = true
			out.NextCursor = ""
			break
		}
		if req.MaxMessages > 0 && len(out.Messages) >= req.MaxMessages {
			if nextCursor != "" || hasMore {
				out.Truncated = true
				out.NextCursor = nextCursor
			}
			break
		}
		if nextCursor == "" {
			if hasMore {
				out.Truncated = true
			}
			break
		}
		if _, repeated := seenCursors[nextCursor]; repeated {
			finalizeThreadResult(&out)
			return out, ErrRepeatedCursor
		}
		if page+1 >= maxPages {
			out.Truncated = true
			out.NextCursor = nextCursor
			break
		}
		cursor = nextCursor
	}

	finalizeThreadResult(&out)
	return out, nil
}

// finalizeThreadResult sorts thread messages chronologically and populates
// Parent and ExpectedReplyCount when the root message is present.
func finalizeThreadResult(out *ThreadResult) {
	slices.SortStableFunc(out.Messages, func(a, b ThreadMessage) int {
		return compareSlackTS(a.TS, b.TS)
	})
	for i := range out.Messages {
		if out.Messages[i].TS == out.ThreadTS {
			parentCopy := out.Messages[i]
			out.Parent = &parentCopy
			out.ExpectedReplyCount = parentCopy.ReplyCount
			return
		}
	}
}

// parseThreadMessages decodes a JSON array of Slack thread messages.
func parseThreadMessages(raw json.RawMessage) ([]ThreadMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return nil, fmt.Errorf("%w: messages is not an array", ErrUnrecognizedResponse)
	}
	out := make([]ThreadMessage, 0, len(items))
	for i, item := range items {
		obj := parseObject(item)
		if obj == nil {
			return nil, fmt.Errorf("%w: messages[%d] is not a JSON object", ErrUnrecognizedResponse, i)
		}
		var replyCount *int64
		if rc, ok := parseOptionalInt64(obj["reply_count"]); ok {
			replyCount = &rc
		}
		out = append(out, ThreadMessage{
			TS:          firstString(obj, "ts"),
			ThreadTS:    firstString(obj, "thread_ts"),
			User:        firstString(obj, "user"),
			BotID:       firstString(obj, "bot_id"),
			Text:        firstString(obj, "text"),
			Subtype:     firstString(obj, "subtype"),
			ReplyCount:  replyCount,
			LatestReply: firstString(obj, "latest_reply"),
			Raw:         item,
		})
	}
	return out, nil
}

// FindMessagesRequest configures [Client.FindMessages].
type FindMessagesRequest struct {
	// Query is the Slack search query with optional modifiers (such as
	// "in:#general from:@user"), preserved verbatim without TrimSpace (required).
	Query string
	// Sort orders matches by "score" or "timestamp" (optional).
	Sort string
	// SortDir is "asc" or "desc" (optional).
	SortDir string
	// Count is the number of matches per page (1-100; default 20).
	Count int64
	// Cursor is the pagination cursor to start from (use "*" for the first page
	// or leave empty).
	Cursor string
	// MaxPages bounds the number of pages fetched (default 1; must be >= 0).
	MaxPages int
	// Highlight enables search term highlighting when non-nil.
	Highlight *bool
	// TeamID optionally selects a workspace for org-wide Enterprise Grid tokens.
	TeamID string
}

// SearchMatch represents one matched Slack message returned by
// [Client.FindMessages].
type SearchMatch struct {
	// ChannelID is the channel ID where the message was posted.
	ChannelID string
	// ChannelName is the channel name when reported.
	ChannelName string
	// TS is the message timestamp.
	TS string
	// User is the author user ID.
	User string
	// Username is the author username when reported.
	Username string
	// Text is the matched message text.
	Text string
	// Permalink is the official Slack permalink URL for the message.
	Permalink string
	// Raw preserves the original JSON object for this match.
	Raw json.RawMessage
}

// String formats m without exposing message text, usernames, or raw data.
func (m SearchMatch) String() string {
	return fmt.Sprintf("SearchMatch{ChannelID:%q, TS:%q, User:%q}", m.ChannelID, m.TS, m.User)
}

// GoString formats m safely for %#v without exposing message text.
func (m SearchMatch) GoString() string {
	return m.String()
}

// SearchMessagesResult holds the matches returned by [Client.FindMessages].
type SearchMessagesResult struct {
	// Query is the search query that was executed.
	Query string
	// Total is the total number of matches reported by Slack, or nil when absent.
	Total *int64
	// Matches holds all decoded message matches across fetched pages.
	Matches []SearchMatch
	// PagesRead is the number of pages fetched.
	PagesRead int
	// NextCursor holds the cursor for the next page when more results exist.
	NextCursor string
	// Truncated is true when more pages remained after MaxPages.
	Truncated bool
	// LogIDs records every Composio log identifier from the paginated calls.
	LogIDs []string
	// Raw preserves the raw JSON payload of the last page fetched.
	Raw json.RawMessage
	// Raws preserves the raw JSON payload of every page fetched.
	Raws []json.RawMessage
}

// String formats r without exposing query content, message text, or raw payloads.
func (r SearchMessagesResult) String() string {
	return fmt.Sprintf("SearchMessagesResult{Matches:%d, PagesRead:%d, Truncated:%t}",
		len(r.Matches), r.PagesRead, r.Truncated)
}

// GoString formats r safely for %#v without exposing message text.
func (r SearchMessagesResult) GoString() string {
	return r.String()
}

// FindMessages searches workspace messages via SLACK_SEARCH_MESSAGES using
// cursor-based pagination.
func (c *Client) FindMessages(ctx context.Context, req FindMessagesRequest) (SearchMessagesResult, error) {
	if strings.TrimSpace(req.Query) == "" {
		return SearchMessagesResult{}, errors.New("slack: query is required")
	}
	sortBy := strings.TrimSpace(req.Sort)
	if sortBy != "" && sortBy != "score" && sortBy != "timestamp" {
		return SearchMessagesResult{}, errors.New("slack: sort must be \"score\" or \"timestamp\"")
	}
	sortDir := strings.TrimSpace(req.SortDir)
	if sortDir != "" && sortDir != "asc" && sortDir != "desc" {
		return SearchMessagesResult{}, errors.New("slack: sort_dir must be \"asc\" or \"desc\"")
	}
	if req.Count < 0 || req.Count > maxSearchCount {
		return SearchMessagesResult{}, errors.New("slack: count must be between 1 and 100")
	}
	if req.MaxPages < 0 {
		return SearchMessagesResult{}, errors.New("slack: max_pages must not be negative")
	}

	count := req.Count
	if count == 0 {
		count = defaultSearchCount
	}
	maxPages := req.MaxPages
	if maxPages == 0 {
		maxPages = 1
	}

	cursor := strings.TrimSpace(req.Cursor)
	if cursor == "" && maxPages > 1 {
		cursor = "*"
	}

	out := SearchMessagesResult{
		Query: req.Query,
	}
	seenCursors := make(map[string]struct{})
	teamID := strings.TrimSpace(req.TeamID)

	for page := range maxPages {
		if cursor != "" && cursor != "*" {
			seenCursors[cursor] = struct{}{}
		}
		cnt := count
		toolRes, _, err := c.SearchMessages(ctx, SearchMessagesParams{
			Query:     req.Query,
			Sort:      sortBy,
			SortDir:   sortDir,
			Count:     &cnt,
			Cursor:    cursor,
			Highlight: req.Highlight,
			TeamID:    teamID,
		})
		if toolRes.LogID != "" {
			out.LogIDs = append(out.LogIDs, toolRes.LogID)
		}
		if len(toolRes.Data) > 0 {
			out.Raw = toolRes.Data
			out.Raws = append(out.Raws, toolRes.Data)
		}
		if err != nil {
			return out, fmt.Errorf("slack: search messages page %d: %w", page+1, err)
		}

		root := unwrapNestedObject(toolRes.Data, "data", "response_data")
		if root == nil {
			return out, fmt.Errorf("%w: expected JSON object", ErrUnrecognizedResponse)
		}

		container := root
		if msgsObj := parseObject(root["messages"]); msgsObj != nil {
			container = msgsObj
		}

		if total, ok := parseOptionalInt64(container["total"]); ok {
			out.Total = &total
		}

		rawMatches, hasMatches := container["matches"]
		if !hasMatches {
			_, hasPaging := container["paging"]
			_, hasPagination := container["pagination"]
			if out.Total == nil && !hasPaging && !hasPagination {
				return out, fmt.Errorf("%w: missing matches field", ErrUnrecognizedResponse)
			}
			out.PagesRead++
			break
		}

		matches, parseErr := parseSearchMatches(rawMatches)
		if parseErr != nil {
			return out, parseErr
		}
		out.Matches = append(out.Matches, matches...)
		out.PagesRead++

		nextCursor := extractNextCursor(container)
		if nextCursor == "" {
			nextCursor = extractNextCursor(root)
		}
		if nextCursor == "" {
			break
		}
		if _, repeated := seenCursors[nextCursor]; repeated {
			return out, ErrRepeatedCursor
		}
		if page+1 >= maxPages {
			out.Truncated = true
			out.NextCursor = nextCursor
			break
		}
		cursor = nextCursor
	}

	return out, nil
}

// parseSearchMatches decodes a JSON array of Slack search message matches.
func parseSearchMatches(raw json.RawMessage) ([]SearchMatch, error) {
	trimmed := bytes.TrimSpace(raw)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return nil, fmt.Errorf("%w: matches is not an array", ErrUnrecognizedResponse)
	}
	out := make([]SearchMatch, 0, len(items))
	for i, item := range items {
		obj := parseObject(item)
		if obj == nil {
			return nil, fmt.Errorf("%w: matches[%d] is not a JSON object", ErrUnrecognizedResponse, i)
		}
		var chID, chName string
		if chObj := parseObject(obj["channel"]); chObj != nil {
			chID = firstString(chObj, "id")
			chName = firstString(chObj, "name")
		} else {
			chID = firstString(obj, "channel", "channel_id")
		}
		out = append(out, SearchMatch{
			ChannelID:   chID,
			ChannelName: chName,
			TS:          firstString(obj, "ts"),
			User:        firstString(obj, "user"),
			Username:    firstString(obj, "username"),
			Text:        firstString(obj, "text"),
			Permalink:   firstString(obj, "permalink"),
			Raw:         item,
		})
	}
	return out, nil
}

// validateDestination checks that exactly one of channel or userIDs is set and
// trims identifiers.
func validateDestination(channel string, userIDs []string) (string, []string, error) {
	ch := strings.TrimSpace(channel)
	if ch != "" && len(userIDs) > 0 {
		return "", nil, errors.New("slack: specify either channel or user_ids, not both")
	}
	if ch == "" && len(userIDs) == 0 {
		return "", nil, errors.New("slack: channel or user_ids is required")
	}
	if ch != "" {
		return ch, nil, nil
	}
	if len(userIDs) > maxOpenDMUsers {
		return "", nil, errors.New("slack: user_ids supports at most 8 users")
	}
	clean := make([]string, 0, len(userIDs))
	for _, id := range userIDs {
		trimmed := strings.TrimSpace(id)
		if trimmed == "" {
			return "", nil, errors.New("slack: user_ids must not contain empty values")
		}
		clean = append(clean, trimmed)
	}
	return "", clean, nil
}

// openDMChannel invokes SLACK_OPEN_DM for userIDs and extracts the opened
// conversation ID.
func (c *Client) openDMChannel(ctx context.Context, userIDs []string) (string, string, json.RawMessage, error) {
	toolRes, _, err := c.OpenDM(ctx, OpenDMParams{
		Users: strings.Join(userIDs, ","),
	})
	if err != nil {
		return "", toolRes.LogID, toolRes.Data, err
	}
	root := unwrapNestedObject(toolRes.Data, "data", "response_data")
	if root == nil {
		return "", toolRes.LogID, toolRes.Data, fmt.Errorf("%w: open_dm returned non-object payload", ErrUnrecognizedResponse)
	}
	var chID string
	if chObj := parseObject(root["channel"]); chObj != nil {
		chID = firstString(chObj, "id")
	}
	if chID == "" {
		chID = firstString(root, "channel", "channel_id", "id")
	}
	if chID == "" {
		return "", toolRes.LogID, toolRes.Data, fmt.Errorf("%w: open_dm response missing channel id", ErrUnrecognizedResponse)
	}
	return chID, toolRes.LogID, toolRes.Data, nil
}

// unwrapNestedObject decodes raw as a JSON object and descends through wrapper
// keys such as "data" or "response_data" when present.
func unwrapNestedObject(raw json.RawMessage, keys ...string) map[string]json.RawMessage {
	obj := parseObject(unwrapToolData(raw))
	if obj == nil {
		return nil
	}
	for _, key := range keys {
		if inner := parseObject(obj[key]); inner != nil {
			obj = inner
		}
	}
	return obj
}

// parseObject decodes raw into a map when it is a JSON object.
func parseObject(raw json.RawMessage) map[string]json.RawMessage {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &m); err != nil {
		return nil
	}
	return m
}

// firstString returns the first non-empty string value found among keys in obj.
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

// parseOptionalInt64 parses an integer JSON number or numeric string without
// going through float64.
func parseOptionalInt64(raw json.RawMessage) (int64, bool) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return 0, false
	}
	if n, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		return n, true
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		if n, convErr := strconv.ParseInt(strings.TrimSpace(s), 10, 64); convErr == nil {
			return n, true
		}
	}
	return 0, false
}

// parseBoolField parses a JSON boolean value.
func parseBoolField(raw json.RawMessage) bool {
	var b bool
	if err := json.Unmarshal(raw, &b); err == nil {
		return b
	}
	return false
}

// extractNextCursor returns response_metadata.next_cursor or next_cursor when
// present and non-empty.
func extractNextCursor(obj map[string]json.RawMessage) string {
	if meta := parseObject(obj["response_metadata"]); meta != nil {
		if c := strings.TrimSpace(firstString(meta, "next_cursor")); c != "" {
			return c
		}
	}
	return strings.TrimSpace(firstString(obj, "next_cursor"))
}
