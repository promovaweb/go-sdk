package zoom

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Default and limit constants for high-level Zoom helpers.
const (
	// defaultUserID targets the authenticated Zoom user.
	defaultUserID = "me"
	// defaultMaxPages bounds paginated helper loops when MaxPages is omitted.
	defaultMaxPages = 50
	// maxAgendaRunes is the maximum agenda length documented for ZOOM_CREATE_A_MEETING.
	maxAgendaRunes = 2000
	// meetingTypeScheduled is Zoom's meeting type code for scheduled meetings.
	meetingTypeScheduled int64 = 2
)

// ScheduleMeetingRequest holds parameters for [Client.ScheduleMeeting].
type ScheduleMeetingRequest struct {
	// UserID is the Zoom user ID or email address (defaults to "me").
	UserID string
	// Topic is the meeting title (required; preserved without trimming).
	Topic string
	// Agenda is the optional meeting description (max 2,000 characters;
	// preserved without trimming).
	Agenda string
	// StartTime is the meeting start date and wall-clock time (required).
	// Its wall-clock clock components are preserved in Timezone without
	// shifting the hour.
	StartTime time.Time
	// Timezone is the IANA timezone ID (for example, "America/Sao_Paulo").
	// When empty, StartTime.Location() is used if it is a valid IANA zone
	// (never "Local").
	Timezone string
	// DurationMinutes is the optional scheduled duration in minutes (>= 0).
	DurationMinutes *int64
	// Password is an optional meeting passcode.
	Password string
	// DefaultPassword requests Zoom's default passcode generation when set.
	DefaultPassword *bool
	// WaitingRoom enables or disables the Zoom waiting room when set.
	WaitingRoom *bool
	// JoinBeforeHost enables or disables joining before the host when set.
	JoinBeforeHost *bool
	// MuteUponEntry mutes participants upon entry when set.
	MuteUponEntry *bool
	// AutoRecording controls automatic recording ("local", "cloud", or "none").
	AutoRecording string
}

// ScheduledMeeting holds the parsed result of [Client.ScheduleMeeting].
//
// Host start URLs and meeting passcodes are wrapped in [ProtectedValue], and
// JoinURL (which may embed pwd=) is masked in String and GoString output along
// with Raw.
type ScheduledMeeting struct {
	// ID is the numeric Zoom meeting ID stored as a string to preserve full precision.
	ID string
	// UUID is the Zoom meeting UUID.
	UUID string
	// Topic is the meeting title.
	Topic string
	// StartTime is the start timestamp returned by Zoom.
	StartTime string
	// Timezone is the IANA timezone returned by Zoom.
	Timezone string
	// DurationMinutes is the scheduled duration in minutes, or nil if omitted.
	DurationMinutes *int64
	// JoinURL is the participant join URL (may include an embedded pwd= parameter).
	JoinURL string
	// StartURL is the host start URL granting host access without login.
	StartURL ProtectedValue
	// Password is the meeting passcode.
	Password ProtectedValue
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON response returned by Zoom.
	Raw json.RawMessage
}

// String implements [fmt.Stringer] while masking JoinURL, StartURL, Password, and Raw.
func (m ScheduledMeeting) String() string {
	return fmt.Sprintf("ScheduledMeeting{ID:%q, UUID:%q, Topic:%q, StartTime:%q, Timezone:%q, JoinURL:%q, StartURL:%s, Password:%s, LogID:%q, Raw:%s}",
		m.ID, m.UUID, m.Topic, m.StartTime, m.Timezone, maskJoinURL(m.JoinURL), m.StartURL.String(), m.Password.String(), m.LogID, redactedPlaceholder)
}

// GoString implements [fmt.GoStringer] while masking JoinURL, StartURL, Password, and Raw.
func (m ScheduledMeeting) GoString() string {
	return fmt.Sprintf("zoom.ScheduledMeeting{ID:%q, UUID:%q, Topic:%q, StartTime:%q, Timezone:%q, JoinURL:%q, StartURL:%s, Password:%s, LogID:%q, Raw:%s}",
		m.ID, m.UUID, m.Topic, m.StartTime, m.Timezone, maskJoinURL(m.JoinURL), m.StartURL.GoString(), m.Password.GoString(), m.LogID, redactedPlaceholder)
}

// ScheduleMeeting creates a scheduled Zoom meeting preserving wall-clock time
// in the chosen IANA timezone without shifting the hour.
//
// This write operation is never retried automatically. If Zoom succeeds without
// returning an identifier or join URL, [ErrMeetingResultUncertain] is returned.
func (c *Client) ScheduleMeeting(ctx context.Context, req ScheduleMeetingRequest) (ScheduledMeeting, error) {
	if strings.TrimSpace(req.Topic) == "" {
		return ScheduledMeeting{}, errors.New("zoom: topic is required")
	}
	if req.StartTime.IsZero() {
		return ScheduledMeeting{}, errors.New("zoom: start time is required")
	}
	if utf8.RuneCountInString(req.Agenda) > maxAgendaRunes {
		return ScheduledMeeting{}, fmt.Errorf("zoom: agenda exceeds maximum length of %d characters", maxAgendaRunes)
	}
	if req.DurationMinutes != nil && *req.DurationMinutes < 0 {
		return ScheduledMeeting{}, errors.New("zoom: duration minutes must not be negative")
	}
	autoRec := strings.TrimSpace(req.AutoRecording)
	if autoRec != "" && autoRec != "local" && autoRec != "cloud" && autoRec != "none" {
		return ScheduledMeeting{}, fmt.Errorf("zoom: unsupported auto recording mode %q", autoRec)
	}

	tz, err := resolveScheduleTimezone(req.StartTime, req.Timezone)
	if err != nil {
		return ScheduledMeeting{}, err
	}

	userID := strings.TrimSpace(req.UserID)
	if userID == "" {
		userID = defaultUserID
	}

	startStr := req.StartTime.Format("2006-01-02T15:04:05")
	if tz == "UTC" {
		startStr += "Z"
	}

	meetingType := meetingTypeScheduled
	params := CreateMeetingParams{
		UserID:                 userID,
		Type:                   &meetingType,
		Topic:                  req.Topic,
		Agenda:                 req.Agenda,
		StartTime:              startStr,
		Timezone:               tz,
		Duration:               req.DurationMinutes,
		Password:               req.Password,
		DefaultPassword:        req.DefaultPassword,
		SettingsWaitingRoom:    req.WaitingRoom,
		SettingsJoinBeforeHost: req.JoinBeforeHost,
		SettingsMuteUponEntry:  req.MuteUponEntry,
		SettingsAutoRecording:  autoRec,
	}

	res, _, err := c.CreateMeeting(ctx, params)
	out := ScheduledMeeting{LogID: res.LogID, Raw: res.Data}
	if err != nil {
		return out, err
	}

	obj, ok := decodeJSONObject(res.Data)
	if !ok {
		return out, ErrUnrecognizedResponse
	}

	out.ID = extractIDString(obj, "id", "meeting_id")
	out.UUID = extractString(obj, "uuid")
	out.Topic = extractString(obj, "topic")
	out.StartTime = extractString(obj, "start_time")
	out.Timezone = extractString(obj, "timezone")
	out.DurationMinutes = extractInt64Ptr(obj, "duration")
	out.JoinURL = extractString(obj, "join_url")
	out.StartURL = NewProtectedValue(extractString(obj, "start_url"))
	out.Password = NewProtectedValue(extractString(obj, "password"))

	if out.ID == "" && out.JoinURL == "" {
		return out, ErrMeetingResultUncertain
	}
	return out, nil
}

// resolveScheduleTimezone validates and returns the IANA timezone for
// [Client.ScheduleMeeting], rejecting "Local" to prevent host-dependent shifts.
func resolveScheduleTimezone(start time.Time, explicit string) (string, error) {
	tz := strings.TrimSpace(explicit)
	if tz == "" {
		if loc := start.Location(); loc != nil {
			tz = strings.TrimSpace(loc.String())
		}
	}
	if tz == "" || tz == "Local" {
		return "", errors.New("zoom: explicit IANA timezone is required when start time uses Local or no location")
	}
	if tz == "Etc/UTC" {
		tz = "UTC"
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return "", fmt.Errorf("zoom: invalid timezone %q: %w", tz, err)
	}
	return tz, nil
}

// UpcomingMeetingsRequest holds parameters for [Client.UpcomingMeetings].
type UpcomingMeetingsRequest struct {
	// UserID is the Zoom user ID or email address (defaults to "me").
	UserID string
	// Type selects the meeting filter (defaults to "upcoming"). Accepted values:
	// "upcoming", "upcoming_meetings", "scheduled", "live", "previous_meetings".
	Type string
	// From is an optional start date in YYYY-MM-DD format.
	From string
	// To is an optional end date in YYYY-MM-DD format.
	To string
	// Timezone is an optional IANA timezone applied to From and To.
	Timezone string
	// PageSize overrides the page size per API call (>= 0).
	PageSize int
	// MaxPages bounds the number of pages fetched (defaults to 50; >= 0).
	MaxPages int
	// MaxItems caps the total number of meetings returned (>= 0).
	MaxItems int
}

// MeetingSummary describes a single meeting returned by [Client.UpcomingMeetings].
type MeetingSummary struct {
	// ID is the numeric Zoom meeting ID stored as a string without float64 loss.
	ID string
	// UUID is the Zoom meeting UUID.
	UUID string
	// Topic is the meeting title.
	Topic string
	// Type is the Zoom meeting type code, or nil when omitted.
	Type *int64
	// StartTime is the meeting start timestamp string.
	StartTime string
	// DurationMinutes is the scheduled duration in minutes, or nil when omitted.
	DurationMinutes *int64
	// Timezone is the meeting timezone.
	Timezone string
	// JoinURL is the participant join URL (masked in String and GoString).
	JoinURL string
}

// String implements [fmt.Stringer] while masking any embedded password in JoinURL.
func (m MeetingSummary) String() string {
	return fmt.Sprintf("MeetingSummary{ID:%q, UUID:%q, Topic:%q, StartTime:%q, Timezone:%q, JoinURL:%q}",
		m.ID, m.UUID, m.Topic, m.StartTime, m.Timezone, maskJoinURL(m.JoinURL))
}

// GoString implements [fmt.GoStringer] while masking any embedded password in JoinURL.
func (m MeetingSummary) GoString() string {
	return fmt.Sprintf("zoom.MeetingSummary{ID:%q, UUID:%q, Topic:%q, StartTime:%q, Timezone:%q, JoinURL:%q}",
		m.ID, m.UUID, m.Topic, m.StartTime, m.Timezone, maskJoinURL(m.JoinURL))
}

// UpcomingMeetingsResult holds paginated meetings returned by [Client.UpcomingMeetings].
type UpcomingMeetingsResult struct {
	// Meetings contains the collected meetings across fetched pages.
	Meetings []MeetingSummary
	// PagesRead is the number of API pages successfully fetched.
	PagesRead int
	// Truncated reports whether additional meetings were omitted because
	// MaxPages or MaxItems was reached.
	Truncated bool
	// LogIDs holds the Composio log ID of every API call made.
	LogIDs []string
	// Raw holds the raw JSON payload of the last API call.
	Raw json.RawMessage
	// Raws holds the raw JSON payload of every API call made.
	Raws []json.RawMessage
}

// String implements [fmt.Stringer] without exposing raw payloads or join passcodes.
func (r UpcomingMeetingsResult) String() string {
	return fmt.Sprintf("UpcomingMeetingsResult{Meetings:%d, PagesRead:%d, Truncated:%t, LogIDs:%d, Raw:%s}",
		len(r.Meetings), r.PagesRead, r.Truncated, len(r.LogIDs), redactedPlaceholder)
}

// GoString implements [fmt.GoStringer] without exposing raw payloads or join passcodes.
func (r UpcomingMeetingsResult) GoString() string {
	return fmt.Sprintf("zoom.UpcomingMeetingsResult{Meetings:%d, PagesRead:%d, Truncated:%t, LogIDs:%d, Raw:%s}",
		len(r.Meetings), r.PagesRead, r.Truncated, len(r.LogIDs), redactedPlaceholder)
}

// UpcomingMeetings paginates [Client.ListMeetings] and returns upcoming (or
// filtered) meetings with cursor-loop protection and precision-safe IDs.
func (c *Client) UpcomingMeetings(ctx context.Context, req UpcomingMeetingsRequest) (UpcomingMeetingsResult, error) {
	if req.PageSize < 0 {
		return UpcomingMeetingsResult{}, errors.New("zoom: page size must not be negative")
	}
	if req.MaxPages < 0 {
		return UpcomingMeetingsResult{}, errors.New("zoom: max pages must not be negative")
	}
	if req.MaxItems < 0 {
		return UpcomingMeetingsResult{}, errors.New("zoom: max items must not be negative")
	}

	meetingType := strings.TrimSpace(req.Type)
	if meetingType == "" {
		meetingType = "upcoming"
	}
	switch meetingType {
	case "upcoming", "upcoming_meetings", "scheduled", "live", "previous_meetings":
	default:
		return UpcomingMeetingsResult{}, fmt.Errorf("zoom: unsupported meeting list type %q", meetingType)
	}

	fromStr := strings.TrimSpace(req.From)
	toStr := strings.TrimSpace(req.To)
	if err := validateOptionalDateRange(fromStr, toStr); err != nil {
		return UpcomingMeetingsResult{}, err
	}

	tz := strings.TrimSpace(req.Timezone)
	if tz != "" {
		if _, err := time.LoadLocation(tz); err != nil {
			return UpcomingMeetingsResult{}, fmt.Errorf("zoom: invalid timezone %q: %w", tz, err)
		}
	}

	userID := strings.TrimSpace(req.UserID)
	if userID == "" {
		userID = defaultUserID
	}
	maxPages := req.MaxPages
	if maxPages == 0 {
		maxPages = defaultMaxPages
	}

	var out UpcomingMeetingsResult
	seenTokens := make(map[string]struct{})
	var pageToken string

	for page := 0; page < maxPages; page++ {
		params := ListMeetingsParams{
			UserID:        userID,
			Type:          meetingType,
			From:          fromStr,
			To:            toStr,
			Timezone:      tz,
			NextPageToken: pageToken,
		}
		if req.PageSize > 0 {
			ps := int64(req.PageSize)
			params.PageSize = &ps
		}

		res, _, err := c.ListMeetings(ctx, params)
		appendCallTrace(&out.LogIDs, &out.Raw, &out.Raws, res)
		if err != nil {
			return out, err
		}

		obj, ok := decodeJSONObject(res.Data)
		if !ok {
			return out, ErrUnrecognizedResponse
		}

		rawItems, hasMeetings := extractArray(obj, "meetings")
		if !hasMeetings {
			if _, hasTotal := obj["total_records"]; !hasTotal {
				if _, hasToken := obj["next_page_token"]; !hasToken {
					return out, ErrUnrecognizedResponse
				}
			}
		}

		out.PagesRead++
		for i, rawItem := range rawItems {
			itemObj, itemOK := decodeJSONObject(rawItem)
			if !itemOK {
				return out, fmt.Errorf("%w: meeting item %d is not a JSON object", ErrUnrecognizedResponse, i)
			}
			summary := MeetingSummary{
				ID:              extractIDString(itemObj, "id"),
				UUID:            extractString(itemObj, "uuid"),
				Topic:           extractString(itemObj, "topic"),
				Type:            extractInt64Ptr(itemObj, "type"),
				StartTime:       extractString(itemObj, "start_time"),
				DurationMinutes: extractInt64Ptr(itemObj, "duration"),
				Timezone:        extractString(itemObj, "timezone"),
				JoinURL:         extractString(itemObj, "join_url"),
			}
			if req.MaxItems > 0 && len(out.Meetings) >= req.MaxItems {
				out.Truncated = true
				return out, nil
			}
			out.Meetings = append(out.Meetings, summary)
		}

		nextToken := strings.TrimSpace(extractString(obj, "next_page_token"))
		if nextToken == "" {
			return out, nil
		}
		if _, dup := seenTokens[nextToken]; dup {
			return out, ErrRepeatedPageToken
		}
		seenTokens[nextToken] = struct{}{}
		pageToken = nextToken
	}

	out.Truncated = true
	return out, nil
}

// validateOptionalDateRange validates optional YYYY-MM-DD from/to dates.
func validateOptionalDateRange(fromStr, toStr string) error {
	var fromTime, toTime time.Time
	var err error
	if fromStr != "" {
		fromTime, err = time.Parse("2006-01-02", fromStr)
		if err != nil {
			return fmt.Errorf("zoom: invalid from date %q (expected YYYY-MM-DD): %w", fromStr, err)
		}
	}
	if toStr != "" {
		toTime, err = time.Parse("2006-01-02", toStr)
		if err != nil {
			return fmt.Errorf("zoom: invalid to date %q (expected YYYY-MM-DD): %w", toStr, err)
		}
	}
	if fromStr != "" && toStr != "" && toTime.Before(fromTime) {
		return errors.New("zoom: to date must not be before from date")
	}
	return nil
}

// AttendanceRequest holds parameters for [Client.AttendanceReport].
type AttendanceRequest struct {
	// MeetingID is the numeric meeting ID (latest instance) or instance UUID.
	// UUIDs starting with "/" or containing "//" are double-URL-encoded automatically.
	MeetingID string
	// MeetingEndTime optionally caps open participant sessions that have no
	// leave_time, marking EndEstimated: true instead of Ongoing: true.
	MeetingEndTime *time.Time
	// PageSize overrides the page size per API call (>= 0).
	PageSize int
	// MaxPages bounds the number of pages fetched (defaults to 50; >= 0).
	MaxPages int
}

// AttendanceEntry summarizes total attendance for a single participant.
type AttendanceEntry struct {
	// Key is the deduplication key used to group sessions (email:, user:, id:, or name:).
	Key string
	// UserID is the Zoom participant user_id when reported.
	UserID string
	// Name is the participant display name.
	Name string
	// Email is the participant email address when reported.
	Email string
	// TotalDuration is the merged non-overlapping attendance duration.
	TotalDuration time.Duration
	// Sessions is the number of join/leave records observed for this participant.
	Sessions int
	// FirstJoin is the earliest observed join time, or nil if unavailable.
	FirstJoin *time.Time
	// LastLeave is the latest observed leave time, or nil if unavailable.
	LastLeave *time.Time
	// Ongoing reports whether at least one session had no leave_time and no
	// MeetingEndTime was supplied to bound it.
	Ongoing bool
	// EndEstimated reports whether at least one open session was capped at
	// MeetingEndTime.
	EndEstimated bool
	// IdentityUncertain is true when the participant had neither email nor
	// user_id/id and could only be grouped by display name, meaning distinct
	// attendees sharing the same name cannot be separated.
	IdentityUncertain bool
}

// AttendanceResult holds the aggregated attendance report from
// [Client.AttendanceReport].
type AttendanceResult struct {
	// MeetingID is the normalized meeting identifier queried.
	MeetingID string
	// Entries lists aggregated attendance per participant.
	Entries []AttendanceEntry
	// PagesRead is the number of API pages successfully fetched.
	PagesRead int
	// Truncated reports whether additional pages remained after MaxPages.
	Truncated bool
	// LogIDs holds the Composio log ID of every API call made.
	LogIDs []string
	// Raw holds the raw JSON payload of the last API call.
	Raw json.RawMessage
	// Raws holds the raw JSON payload of every API call made.
	Raws []json.RawMessage
}

// timeInterval represents a closed [start, end] attendance interval.
type timeInterval struct {
	// start is the session join timestamp.
	start time.Time
	// end is the session leave (or estimated end) timestamp.
	end time.Time
}

// attendanceAccumulator gathers raw sessions for a single participant key.
type attendanceAccumulator struct {
	// entry holds the participant metadata and flags.
	entry AttendanceEntry
	// intervals stores closed join/leave spans for overlap merging.
	intervals []timeInterval
	// fallbackDuration sums Zoom's duration field when timestamps are absent.
	fallbackDuration time.Duration
}

// AttendanceReport paginates [Client.GetPastMeetingParticipants] and aggregates
// total attendance per person, merging overlapping sessions so concurrent
// devices are not double-counted.
//
// When a participant has no email, user_id, or id, sessions are grouped by name
// with IdentityUncertain set to true. A participant record with no identifier
// at all returns [ErrUnrecognizedResponse] alongside any partial data already read.
func (c *Client) AttendanceReport(ctx context.Context, req AttendanceRequest) (AttendanceResult, error) {
	if strings.TrimSpace(req.MeetingID) == "" {
		return AttendanceResult{}, errors.New("zoom: meeting id is required")
	}
	if req.PageSize < 0 {
		return AttendanceResult{}, errors.New("zoom: page size must not be negative")
	}
	if req.MaxPages < 0 {
		return AttendanceResult{}, errors.New("zoom: max pages must not be negative")
	}

	meetingID := EncodeZoomUUID(req.MeetingID)
	maxPages := req.MaxPages
	if maxPages == 0 {
		maxPages = defaultMaxPages
	}

	out := AttendanceResult{MeetingID: meetingID}
	accByKey := make(map[string]*attendanceAccumulator)
	seenTokens := make(map[string]struct{})
	var pageToken string

	for page := 0; page < maxPages; page++ {
		params := GetPastMeetingParticipantsParams{
			MeetingID:     meetingID,
			NextPageToken: pageToken,
		}
		if req.PageSize > 0 {
			ps := int64(req.PageSize)
			params.PageSize = &ps
		}

		res, _, err := c.GetPastMeetingParticipants(ctx, params)
		appendCallTrace(&out.LogIDs, &out.Raw, &out.Raws, res)
		if err != nil {
			out.Entries = finalizeAttendance(accByKey)
			return out, err
		}

		obj, ok := decodeJSONObject(res.Data)
		if !ok {
			out.Entries = finalizeAttendance(accByKey)
			return out, ErrUnrecognizedResponse
		}

		rawItems, hasParticipants := extractArray(obj, "participants")
		if !hasParticipants {
			if _, hasTotal := obj["total_records"]; !hasTotal {
				if _, hasToken := obj["next_page_token"]; !hasToken {
					out.Entries = finalizeAttendance(accByKey)
					return out, ErrUnrecognizedResponse
				}
			}
		}

		out.PagesRead++
		for i, rawItem := range rawItems {
			itemObj, itemOK := decodeJSONObject(rawItem)
			if !itemOK {
				out.Entries = finalizeAttendance(accByKey)
				return out, fmt.Errorf("%w: participant item %d is not a JSON object", ErrUnrecognizedResponse, i)
			}
			if err := recordParticipantSession(accByKey, itemObj, req.MeetingEndTime); err != nil {
				out.Entries = finalizeAttendance(accByKey)
				return out, err
			}
		}

		nextToken := strings.TrimSpace(extractString(obj, "next_page_token"))
		if nextToken == "" {
			out.Entries = finalizeAttendance(accByKey)
			return out, nil
		}
		if _, dup := seenTokens[nextToken]; dup {
			out.Entries = finalizeAttendance(accByKey)
			return out, ErrRepeatedPageToken
		}
		seenTokens[nextToken] = struct{}{}
		pageToken = nextToken
	}

	out.Truncated = true
	out.Entries = finalizeAttendance(accByKey)
	return out, nil
}

// recordParticipantSession extracts one Zoom participant record into accByKey.
func recordParticipantSession(accByKey map[string]*attendanceAccumulator, item map[string]json.RawMessage, meetingEnd *time.Time) error {
	email := strings.TrimSpace(extractString(item, "user_email", "email"))
	userID := strings.TrimSpace(extractIDString(item, "user_id"))
	recordID := strings.TrimSpace(extractIDString(item, "id"))
	name := strings.TrimSpace(extractString(item, "name"))

	var key string
	uncertain := false
	switch {
	case email != "":
		key = "email:" + strings.ToLower(email)
	case userID != "":
		key = "user:" + userID
	case recordID != "":
		key = "id:" + recordID
	case name != "":
		key = "name:" + name
		uncertain = true
	default:
		return fmt.Errorf("%w: participant has no identifier", ErrUnrecognizedResponse)
	}

	acc, exists := accByKey[key]
	if !exists {
		acc = &attendanceAccumulator{
			entry: AttendanceEntry{
				Key:               key,
				UserID:            userID,
				Name:              name,
				Email:             email,
				IdentityUncertain: uncertain,
			},
		}
		accByKey[key] = acc
	} else {
		if acc.entry.UserID == "" && userID != "" {
			acc.entry.UserID = userID
		}
		if acc.entry.Name == "" && name != "" {
			acc.entry.Name = name
		}
	}

	acc.entry.Sessions++

	joinStr := strings.TrimSpace(extractString(item, "join_time"))
	leaveStr := strings.TrimSpace(extractString(item, "leave_time"))

	joinTime, hasJoin := parseZoomTimestamp(joinStr)
	leaveTime, hasLeave := parseZoomTimestamp(leaveStr)

	if hasJoin {
		if acc.entry.FirstJoin == nil || joinTime.Before(*acc.entry.FirstJoin) {
			t := joinTime
			acc.entry.FirstJoin = &t
		}
	}
	if hasLeave {
		if acc.entry.LastLeave == nil || leaveTime.After(*acc.entry.LastLeave) {
			t := leaveTime
			acc.entry.LastLeave = &t
		}
	}

	switch {
	case hasJoin && hasLeave:
		if !leaveTime.Before(joinTime) {
			acc.intervals = append(acc.intervals, timeInterval{start: joinTime, end: leaveTime})
		}
	case hasJoin && !hasLeave:
		if meetingEnd != nil {
			if !meetingEnd.Before(joinTime) {
				acc.intervals = append(acc.intervals, timeInterval{start: joinTime, end: *meetingEnd})
				acc.entry.EndEstimated = true
			}
		} else {
			acc.entry.Ongoing = true
		}
	default:
		if durSec := extractInt64Ptr(item, "duration"); durSec != nil && *durSec > 0 {
			acc.fallbackDuration += time.Duration(*durSec) * time.Second
		}
	}
	return nil
}

// finalizeAttendance merges overlapping intervals and returns entries sorted
// deterministically by earliest join time and key.
func finalizeAttendance(accByKey map[string]*attendanceAccumulator) []AttendanceEntry {
	if len(accByKey) == 0 {
		return nil
	}
	entries := make([]AttendanceEntry, 0, len(accByKey))
	for _, acc := range accByKey {
		entry := acc.entry
		entry.TotalDuration = mergeIntervalsDuration(acc.intervals) + acc.fallbackDuration
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.FirstJoin != nil && b.FirstJoin != nil && !a.FirstJoin.Equal(*b.FirstJoin) {
			return a.FirstJoin.Before(*b.FirstJoin)
		}
		if (a.FirstJoin != nil) != (b.FirstJoin != nil) {
			return a.FirstJoin != nil
		}
		return a.Key < b.Key
	})
	return entries
}

// mergeIntervalsDuration merges overlapping intervals and sums their durations.
func mergeIntervalsDuration(intervals []timeInterval) time.Duration {
	if len(intervals) == 0 {
		return 0
	}
	sorted := make([]timeInterval, len(intervals))
	copy(sorted, intervals)
	sort.Slice(sorted, func(i, j int) bool {
		if !sorted[i].start.Equal(sorted[j].start) {
			return sorted[i].start.Before(sorted[j].start)
		}
		return sorted[i].end.Before(sorted[j].end)
	})

	cur := sorted[0]
	var total time.Duration
	for _, iv := range sorted[1:] {
		if !iv.start.After(cur.end) {
			if iv.end.After(cur.end) {
				cur.end = iv.end
			}
			continue
		}
		total += cur.end.Sub(cur.start)
		cur = iv
	}
	total += cur.end.Sub(cur.start)
	return total
}

// MeetingRecordingsRequest holds parameters for [Client.MeetingRecordings].
type MeetingRecordingsRequest struct {
	// MeetingID is the numeric meeting/webinar ID or instance UUID.
	// UUIDs starting with "/" or containing "//" are double-URL-encoded automatically.
	MeetingID string
	// IncludeDownloadToken requests a download_access_token JWT from Zoom.
	IncludeDownloadToken bool
	// TokenTTLSeconds optionally sets the download_access_token TTL in seconds.
	// Rejected if set when IncludeDownloadToken is false or if negative.
	TokenTTLSeconds *int64
}

// RecordingFile describes a single cloud recording file returned by Zoom.
type RecordingFile struct {
	// ID is the unique recording file identifier.
	ID string
	// MeetingID is the owning meeting UUID/ID.
	MeetingID string
	// RecordingStart is the recording start timestamp string.
	RecordingStart string
	// RecordingEnd is the recording end timestamp string.
	RecordingEnd string
	// FileType is the Zoom file type (for example, "MP4", "M4A", "TRANSCRIPT").
	FileType string
	// FileExtension is the file extension (for example, "MP4", "VTT").
	FileExtension string
	// FileSizeBytes is the file size in bytes, or nil when omitted.
	FileSizeBytes *int64
	// PlayURL is the streaming playback URL.
	PlayURL string
	// DownloadURL is the HTTPS download URL.
	DownloadURL string
	// Status is the recording processing status.
	Status string
	// RecordingType is the Zoom recording type (for example, "shared_screen_with_speaker_view").
	RecordingType string
}

// MeetingRecordingsResult holds cloud recording metadata returned by
// [Client.MeetingRecordings].
type MeetingRecordingsResult struct {
	// ID is the numeric meeting ID stored as a string without float64 loss.
	ID string
	// UUID is the meeting instance UUID.
	UUID string
	// Topic is the meeting title.
	Topic string
	// StartTime is the meeting start timestamp string.
	StartTime string
	// DurationMinutes is the recording duration in minutes, or nil when omitted.
	DurationMinutes *int64
	// TotalSizeBytes is the total recording size in bytes, or nil when omitted.
	TotalSizeBytes *int64
	// RecordingCount is the number of recording files reported, or nil when omitted.
	RecordingCount *int64
	// ShareURL is the cloud recording share URL.
	ShareURL string
	// Password is the recording passcode wrapped in [ProtectedValue].
	Password ProtectedValue
	// DownloadAccessToken is the optional JWT download token wrapped in [ProtectedValue].
	DownloadAccessToken ProtectedValue
	// Files lists the individual cloud recording artifacts.
	Files []RecordingFile
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON response returned by Zoom.
	Raw json.RawMessage
}

// String implements [fmt.Stringer] without exposing Password, DownloadAccessToken, or Raw.
func (r MeetingRecordingsResult) String() string {
	return fmt.Sprintf("MeetingRecordingsResult{ID:%q, UUID:%q, Topic:%q, Files:%d, Password:%s, DownloadAccessToken:%s, LogID:%q, Raw:%s}",
		r.ID, r.UUID, r.Topic, len(r.Files), r.Password.String(), r.DownloadAccessToken.String(), r.LogID, redactedPlaceholder)
}

// GoString implements [fmt.GoStringer] without exposing Password, DownloadAccessToken, or Raw.
func (r MeetingRecordingsResult) GoString() string {
	return fmt.Sprintf("zoom.MeetingRecordingsResult{ID:%q, UUID:%q, Topic:%q, Files:%d, Password:%s, DownloadAccessToken:%s, LogID:%q, Raw:%s}",
		r.ID, r.UUID, r.Topic, len(r.Files), r.Password.GoString(), r.DownloadAccessToken.GoString(), r.LogID, redactedPlaceholder)
}

// MeetingRecordings fetches cloud recording metadata for a meeting or webinar,
// protecting any recording password and download access token in [ProtectedValue].
func (c *Client) MeetingRecordings(ctx context.Context, req MeetingRecordingsRequest) (MeetingRecordingsResult, error) {
	if strings.TrimSpace(req.MeetingID) == "" {
		return MeetingRecordingsResult{}, errors.New("zoom: meeting id is required")
	}
	if req.TokenTTLSeconds != nil {
		if !req.IncludeDownloadToken {
			return MeetingRecordingsResult{}, errors.New("zoom: TokenTTLSeconds requires IncludeDownloadToken to be true")
		}
		if *req.TokenTTLSeconds < 0 {
			return MeetingRecordingsResult{}, errors.New("zoom: token ttl seconds must not be negative")
		}
	}

	params := GetMeetingRecordingsParams{
		MeetingID: EncodeZoomUUID(req.MeetingID),
		Ttl:       req.TokenTTLSeconds,
	}
	if req.IncludeDownloadToken {
		params.IncludeFields = "download_access_token"
	}

	res, _, err := c.GetMeetingRecordings(ctx, params)
	out := MeetingRecordingsResult{LogID: res.LogID, Raw: res.Data}
	if err != nil {
		return out, err
	}

	obj, ok := decodeJSONObject(res.Data)
	if !ok {
		return out, ErrUnrecognizedResponse
	}

	rawFiles, hasFiles := extractArray(obj, "recording_files")
	if !hasFiles {
		if !hasAnyKey(obj, "id", "uuid", "topic", "recording_count", "share_url") {
			return out, ErrUnrecognizedResponse
		}
	}

	out.ID = extractIDString(obj, "id")
	out.UUID = extractString(obj, "uuid")
	out.Topic = extractString(obj, "topic")
	out.StartTime = extractString(obj, "start_time")
	out.DurationMinutes = extractInt64Ptr(obj, "duration")
	out.TotalSizeBytes = extractInt64Ptr(obj, "total_size")
	out.RecordingCount = extractInt64Ptr(obj, "recording_count")
	out.ShareURL = extractString(obj, "share_url")
	out.Password = NewProtectedValue(extractString(obj, "password", "recording_play_passcode"))
	out.DownloadAccessToken = NewProtectedValue(extractString(obj, "download_access_token"))

	if len(rawFiles) > 0 {
		out.Files = make([]RecordingFile, 0, len(rawFiles))
		for i, rawFile := range rawFiles {
			fObj, fOK := decodeJSONObject(rawFile)
			if !fOK {
				return out, fmt.Errorf("%w: recording file item %d is not a JSON object", ErrUnrecognizedResponse, i)
			}
			out.Files = append(out.Files, RecordingFile{
				ID:             extractIDString(fObj, "id"),
				MeetingID:      extractIDString(fObj, "meeting_id"),
				RecordingStart: extractString(fObj, "recording_start"),
				RecordingEnd:   extractString(fObj, "recording_end"),
				FileType:       extractString(fObj, "file_type"),
				FileExtension:  extractString(fObj, "file_extension"),
				FileSizeBytes:  extractInt64Ptr(fObj, "file_size"),
				PlayURL:        extractString(fObj, "play_url"),
				DownloadURL:    extractString(fObj, "download_url"),
				Status:         extractString(fObj, "status"),
				RecordingType:  extractString(fObj, "recording_type"),
			})
		}
	}

	return out, nil
}

// DeleteRecordingsRequest holds parameters for [Client.DeleteRecordings].
type DeleteRecordingsRequest struct {
	// MeetingID is the numeric meeting/webinar ID or instance UUID (required).
	// UUIDs starting with "/" or containing "//" are double-URL-encoded automatically.
	MeetingID string
	// RecordingID optionally targets a single recording file via
	// [Client.DeleteRecordingFile]. When empty, all recordings for the meeting
	// are targeted via [Client.DeleteMeetingRecordings].
	RecordingID string
	// Permanent requests permanent deletion ("delete") instead of moving to
	// trash ("trash", the default). Requires ConfirmPermanentDelete to be true.
	Permanent bool
	// ConfirmPermanentDelete must be true when Permanent is true.
	ConfirmPermanentDelete bool
}

// DeleteRecordingsResult holds the outcome of [Client.DeleteRecordings].
type DeleteRecordingsResult struct {
	// MeetingID is the normalized meeting identifier sent to Zoom.
	MeetingID string
	// RecordingID is the targeted recording file ID, if any.
	RecordingID string
	// Action is the delete action sent ("trash" or "delete").
	Action string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON response returned by Zoom.
	Raw json.RawMessage
}

// DeleteRecordings moves cloud recordings to trash by default, or permanently
// deletes them when both Permanent and ConfirmPermanentDelete are true.
//
// This destructive operation is never retried automatically.
func (c *Client) DeleteRecordings(ctx context.Context, req DeleteRecordingsRequest) (DeleteRecordingsResult, error) {
	if strings.TrimSpace(req.MeetingID) == "" {
		return DeleteRecordingsResult{}, errors.New("zoom: meeting id is required")
	}
	if req.Permanent && !req.ConfirmPermanentDelete {
		return DeleteRecordingsResult{}, ErrConfirmationRequired
	}
	if !req.Permanent && req.ConfirmPermanentDelete {
		return DeleteRecordingsResult{}, errors.New("zoom: ConfirmPermanentDelete requires Permanent to be true")
	}

	meetingID := EncodeZoomUUID(req.MeetingID)
	recordingID := strings.TrimSpace(req.RecordingID)
	action := "trash"
	if req.Permanent {
		action = "delete"
	}

	var (
		res ToolResult
		err error
	)
	if recordingID != "" {
		res, _, err = c.DeleteRecordingFile(ctx, DeleteRecordingFileParams{
			MeetingID:   meetingID,
			RecordingID: recordingID,
			Action:      action,
		})
	} else {
		res, _, err = c.DeleteMeetingRecordings(ctx, DeleteMeetingRecordingsParams{
			MeetingID: meetingID,
			Action:    action,
		})
	}

	out := DeleteRecordingsResult{
		MeetingID:   meetingID,
		RecordingID: recordingID,
		Action:      action,
		LogID:       res.LogID,
		Raw:         res.Data,
	}
	if err != nil {
		return out, err
	}
	return out, nil
}

// MeetingTranscriptRequest holds parameters for [Client.MeetingTranscript].
type MeetingTranscriptRequest struct {
	// MeetingID is the numeric meeting ID or instance UUID (required).
	// UUIDs starting with "/" or containing "//" are double-URL-encoded automatically.
	MeetingID string
	// FileName is an optional plain filename hint for the VTT transcript.
	FileName string
}

// TranscriptCue represents one parsed cue from a WebVTT meeting transcript.
type TranscriptCue struct {
	// Start is the cue start timestamp (for example, "00:00:01.000").
	Start string
	// End is the cue end timestamp (for example, "00:00:04.500").
	End string
	// Speaker is the speaker prefix parsed from "Speaker: text" lines, if present.
	Speaker string
	// Text is the cue text preserved without trimming surrounding whitespace.
	Text string
}

// MeetingTranscriptResult holds the transcript returned by
// [Client.MeetingTranscript].
type MeetingTranscriptResult struct {
	// MeetingID is the normalized meeting identifier queried.
	MeetingID string
	// FileName is the transcript file name when reported.
	FileName string
	// Content holds the raw transcript text verbatim (without TrimSpace).
	Content string
	// DownloadURL holds the transcript file URL when Zoom/Composio returned a file reference.
	DownloadURL string
	// Cues contains parsed WebVTT cues when Content is in WebVTT format.
	Cues []TranscriptCue
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON response returned by Zoom.
	Raw json.RawMessage
}

// MeetingTranscript fetches a meeting transcript via [Client.GetMeetingTranscript],
// preserving verbatim text and parsing WebVTT cues when present.
func (c *Client) MeetingTranscript(ctx context.Context, req MeetingTranscriptRequest) (MeetingTranscriptResult, error) {
	if strings.TrimSpace(req.MeetingID) == "" {
		return MeetingTranscriptResult{}, errors.New("zoom: meeting id is required")
	}

	meetingID := EncodeZoomUUID(req.MeetingID)
	res, _, err := c.GetMeetingTranscript(ctx, GetMeetingTranscriptParams{
		MeetingID: meetingID,
		FileName:  strings.TrimSpace(req.FileName),
	})
	out := MeetingTranscriptResult{
		MeetingID: meetingID,
		LogID:     res.LogID,
		Raw:       res.Data,
	}
	if err != nil {
		return out, err
	}

	// Accept either a raw JSON string or a JSON object payload.
	trimmed := bytes.TrimSpace(res.Data)
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var text string
		if uErr := json.Unmarshal(trimmed, &text); uErr == nil {
			inner := bytes.TrimSpace([]byte(text))
			if len(inner) == 0 || (inner[0] != '{' && inner[0] != '[') {
				out.Content = text
				out.Cues = parseVTTCues(text)
				return out, nil
			}
		}
	}

	obj, ok := decodeJSONObject(res.Data)
	if !ok {
		return out, ErrUnrecognizedResponse
	}

	content, hasContent := extractStringPresent(obj, "transcript", "content", "vtt", "text")
	fileName := extractString(obj, "file_name", "filename", "name")
	downloadURL := extractString(obj, "download_url", "s3url", "url")

	if nestedRaw, okNested := obj["file"]; okNested {
		if fObj, fOK := decodeJSONObject(nestedRaw); fOK {
			if fileName == "" {
				fileName = extractString(fObj, "name", "file_name", "filename")
			}
			if downloadURL == "" {
				downloadURL = extractString(fObj, "s3url", "url", "download_url")
			}
			if !hasContent {
				content, hasContent = extractStringPresent(fObj, "content", "text")
			}
		}
	}

	if !hasContent && downloadURL == "" && fileName == "" {
		return out, ErrUnrecognizedResponse
	}

	out.FileName = fileName
	out.DownloadURL = downloadURL
	if hasContent {
		out.Content = content
		out.Cues = parseVTTCues(content)
	}
	return out, nil
}

// parseVTTCues extracts cues from WebVTT content without trimming cue text.
func parseVTTCues(vtt string) []TranscriptCue {
	if !strings.Contains(vtt, "-->") {
		return nil
	}
	normalized := strings.ReplaceAll(vtt, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var cues []TranscriptCue
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if !strings.Contains(line, "-->") {
			continue
		}
		parts := strings.SplitN(line, "-->", 2)
		start := strings.TrimSpace(parts[0])
		endField := strings.Fields(strings.TrimSpace(parts[1]))
		if start == "" || len(endField) == 0 {
			continue
		}
		end := endField[0]

		var textLines []string
		for i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != "" {
			i++
			textLines = append(textLines, lines[i])
		}
		if len(textLines) == 0 {
			continue
		}
		fullText := strings.Join(textLines, "\n")
		speaker := ""
		cueText := fullText
		if colon := strings.Index(fullText, ": "); colon > 0 && !strings.Contains(fullText[:colon], "\n") {
			speaker = strings.TrimSpace(fullText[:colon])
			cueText = fullText[colon+2:]
		}
		cues = append(cues, TranscriptCue{
			Start:   start,
			End:     end,
			Speaker: speaker,
			Text:    cueText,
		})
	}
	return cues
}

// MeetingSummaryRequest holds parameters for [Client.MeetingSummary].
type MeetingSummaryRequest struct {
	// MeetingUUID is the past meeting instance UUID. Mutually exclusive with MeetingID.
	// UUIDs starting with "/" or containing "//" are double-URL-encoded automatically.
	MeetingUUID string
	// MeetingID is a numeric meeting ID whose latest ended instance UUID will be
	// resolved via [Client.ListPastMeetingInstances]. Mutually exclusive with MeetingUUID.
	MeetingID string
}

// SummarySection represents one titled section in a Zoom AI Companion summary.
type SummarySection struct {
	// Label is the section heading.
	Label string
	// Summary is the section body preserved without trimming.
	Summary string
}

// MeetingSummaryResult holds the AI meeting summary returned by
// [Client.MeetingSummary].
type MeetingSummaryResult struct {
	// MeetingUUID is the resolved meeting instance UUID.
	MeetingUUID string
	// MeetingID is the numeric meeting ID when available.
	MeetingID string
	// Topic is the meeting topic or summary title.
	Topic string
	// Overview is the overall AI summary text preserved without trimming.
	Overview string
	// Details lists structured summary sections when provided.
	Details []SummarySection
	// NextSteps lists action items returned by Zoom AI Companion.
	NextSteps []string
	// StartTime is the meeting start timestamp string.
	StartTime string
	// EndTime is the meeting end timestamp string.
	EndTime string
	// LogID is the Composio log ID of the final API call.
	LogID string
	// LogIDs holds the Composio log ID of every API call made.
	LogIDs []string
	// Raw holds the raw JSON payload of the final API call.
	Raw json.RawMessage
	// Raws holds the raw JSON payload of every API call made.
	Raws []json.RawMessage
}

// MeetingSummary retrieves a Zoom AI Companion meeting summary by instance UUID,
// or resolves the latest ended instance UUID from a numeric MeetingID first.
func (c *Client) MeetingSummary(ctx context.Context, req MeetingSummaryRequest) (MeetingSummaryResult, error) {
	uuidArg := strings.TrimSpace(req.MeetingUUID)
	idArg := strings.TrimSpace(req.MeetingID)

	if uuidArg == "" && idArg == "" {
		return MeetingSummaryResult{}, errors.New("zoom: either MeetingUUID or MeetingID is required")
	}
	if uuidArg != "" && idArg != "" {
		return MeetingSummaryResult{}, errors.New("zoom: MeetingUUID and MeetingID are mutually exclusive")
	}

	var out MeetingSummaryResult
	targetUUID := uuidArg

	if idArg != "" {
		if !isNumericDigits(idArg) {
			return MeetingSummaryResult{}, errors.New("zoom: MeetingID must be a numeric meeting ID; use MeetingUUID for instance UUIDs")
		}
		out.MeetingID = idArg

		instRes, _, err := c.ListPastMeetingInstances(ctx, ListPastMeetingInstancesParams{
			MeetingID: idArg,
		})
		appendCallTrace(&out.LogIDs, &out.Raw, &out.Raws, instRes)
		out.LogID = instRes.LogID
		if err != nil {
			return out, err
		}

		instObj, ok := decodeJSONObject(instRes.Data)
		if !ok {
			return out, ErrUnrecognizedResponse
		}
		rawInstances, hasMeetings := extractArray(instObj, "meetings")
		if !hasMeetings {
			return out, ErrUnrecognizedResponse
		}
		if len(rawInstances) == 0 {
			return out, ErrInstanceNotFound
		}

		latestUUID, err := selectLatestInstanceUUID(rawInstances)
		if err != nil {
			return out, err
		}
		targetUUID = latestUUID
	}

	out.MeetingUUID = targetUUID
	sumRes, _, err := c.GetMeetingSummary(ctx, GetMeetingSummaryParams{
		MeetingID: EncodeZoomUUID(targetUUID),
	})
	appendCallTrace(&out.LogIDs, &out.Raw, &out.Raws, sumRes)
	out.LogID = sumRes.LogID
	if err != nil {
		return out, err
	}

	obj, ok := decodeJSONObject(sumRes.Data)
	if !ok {
		return out, ErrUnrecognizedResponse
	}
	if !hasAnyKey(obj, "summary_overview", "summary_title", "summary_details", "next_steps", "meeting_topic", "meeting_uuid", "meeting_id") {
		return out, ErrUnrecognizedResponse
	}

	if parsedUUID := extractString(obj, "meeting_uuid"); parsedUUID != "" {
		out.MeetingUUID = parsedUUID
	}
	if parsedID := extractIDString(obj, "meeting_id"); parsedID != "" {
		out.MeetingID = parsedID
	}
	out.Topic = extractString(obj, "meeting_topic", "summary_title")
	out.Overview = extractString(obj, "summary_overview")
	out.StartTime = extractString(obj, "meeting_start_time", "summary_start_time")
	out.EndTime = extractString(obj, "meeting_end_time", "summary_end_time")

	if rawDetails, hasDetails := extractArray(obj, "summary_details"); hasDetails {
		out.Details = make([]SummarySection, 0, len(rawDetails))
		for i, rawSec := range rawDetails {
			sObj, sOK := decodeJSONObject(rawSec)
			if !sOK {
				return out, fmt.Errorf("%w: summary_details item %d is not a JSON object", ErrUnrecognizedResponse, i)
			}
			out.Details = append(out.Details, SummarySection{
				Label:   extractString(sObj, "label"),
				Summary: extractString(sObj, "summary"),
			})
		}
	}

	if rawSteps, hasSteps := extractArray(obj, "next_steps"); hasSteps {
		out.NextSteps = make([]string, 0, len(rawSteps))
		for i, rawStep := range rawSteps {
			var step string
			if err := json.Unmarshal(rawStep, &step); err != nil {
				return out, fmt.Errorf("%w: next_steps item %d is not a string", ErrUnrecognizedResponse, i)
			}
			out.NextSteps = append(out.NextSteps, step)
		}
	}

	return out, nil
}

// selectLatestInstanceUUID picks the past meeting instance with the latest
// start_time, falling back to the last entry when timestamps are absent.
func selectLatestInstanceUUID(rawInstances []json.RawMessage) (string, error) {
	var (
		bestUUID string
		bestTime time.Time
		hasBest  bool
	)
	for i, rawInst := range rawInstances {
		instObj, ok := decodeJSONObject(rawInst)
		if !ok {
			return "", fmt.Errorf("%w: past instance item %d is not a JSON object", ErrUnrecognizedResponse, i)
		}
		u := strings.TrimSpace(extractString(instObj, "uuid"))
		if u == "" {
			return "", fmt.Errorf("%w: past instance item %d is missing uuid", ErrUnrecognizedResponse, i)
		}
		t, hasT := parseZoomTimestamp(strings.TrimSpace(extractString(instObj, "start_time")))
		if !hasBest || (hasT && t.After(bestTime)) || (!hasT && bestTime.IsZero()) {
			bestUUID = u
			if hasT {
				bestTime = t
			}
			hasBest = true
		}
	}
	return bestUUID, nil
}

// appendCallTrace records a tool execution's LogID and raw JSON payload.
func appendCallTrace(logIDs *[]string, lastRaw *json.RawMessage, raws *[]json.RawMessage, res ToolResult) {
	if res.LogID != "" {
		*logIDs = append(*logIDs, res.LogID)
	}
	if len(res.Data) > 0 {
		*lastRaw = res.Data
		*raws = append(*raws, res.Data)
	}
}

// decodeJSONObject unwraps and parses a JSON object into a map of raw fields.
// If the object wraps its payload inside a single "data" object, it unwraps one level.
func decodeJSONObject(raw json.RawMessage) (map[string]json.RawMessage, bool) {
	unwrapped := unwrapToolData(raw)
	if len(unwrapped) == 0 || unwrapped[0] != '{' {
		return nil, false
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(unwrapped, &m); err != nil || m == nil {
		return nil, false
	}
	if inner, ok := m["data"]; ok && len(m) == 1 {
		if innerObj, innerOK := decodeJSONObject(inner); innerOK {
			return innerObj, true
		}
	}
	return m, true
}

// extractString returns the first non-empty JSON string among keys without trimming.
func extractString(obj map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		if raw, ok := obj[k]; ok {
			var s string
			if err := json.Unmarshal(raw, &s); err == nil && s != "" {
				return s
			}
		}
	}
	return ""
}

// extractStringPresent returns the first JSON string field present among keys
// (even if empty) without trimming.
func extractStringPresent(obj map[string]json.RawMessage, keys ...string) (string, bool) {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return s, true
		}
	}
	return "", false
}

// extractIDString reads a Zoom identifier (JSON string or integer number) as a
// precision-preserving string without ever converting through float64.
func extractIDString(obj map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			continue
		}
		if trimmed[0] == '"' {
			var s string
			if err := json.Unmarshal(trimmed, &s); err == nil && s != "" {
				return s
			}
			continue
		}
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.UseNumber()
		var num json.Number
		if err := dec.Decode(&num); err == nil && num.String() != "" {
			return num.String()
		}
	}
	return ""
}

// extractInt64Ptr parses an optional integer JSON field into *int64 without
// converting nil or absent values into zero.
func extractInt64Ptr(obj map[string]json.RawMessage, keys ...string) *int64 {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			continue
		}
		var n int64
		if err := json.Unmarshal(trimmed, &n); err == nil {
			return &n
		}
		var s string
		if err := json.Unmarshal(trimmed, &s); err == nil {
			if parsed, pErr := strconv.ParseInt(strings.TrimSpace(s), 10, 64); pErr == nil {
				return &parsed
			}
		}
	}
	return nil
}

// extractArray returns the slice of raw JSON items for the first matching array key.
func extractArray(obj map[string]json.RawMessage, keys ...string) ([]json.RawMessage, bool) {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			continue
		}
		var items []json.RawMessage
		if err := json.Unmarshal(trimmed, &items); err == nil {
			return items, true
		}
	}
	return nil, false
}

// hasAnyKey reports whether obj contains at least one of keys.
func hasAnyKey(obj map[string]json.RawMessage, keys ...string) bool {
	for _, k := range keys {
		if _, ok := obj[k]; ok {
			return true
		}
	}
	return false
}

// parseZoomTimestamp parses RFC3339 timestamps returned by Zoom APIs.
func parseZoomTimestamp(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, true
	}
	return time.Time{}, false
}

// isNumericDigits reports whether s consists solely of one or more ASCII digits.
func isNumericDigits(s string) bool {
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
