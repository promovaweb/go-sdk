package calendar

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// localDateTimeLayout formats wall-clock timestamps without a UTC offset for
// Google Calendar tools that take separate local datetimes and an IANA
// timezone name.
const localDateTimeLayout = "2006-01-02T15:04:05"

// dateOnlyLayout parses and formats YYYY-MM-DD all-day event dates without
// applying any timezone shift.
const dateOnlyLayout = "2006-01-02"

// ErrEventResultUncertain is returned when a write shortcut succeeded without
// returning an event ID. The event may already exist or have been updated on
// Google Calendar; inspect the calendar before retrying to avoid duplicates.
var ErrEventResultUncertain = errors.New("calendar: event write succeeded without returning an event id; inspect the calendar before retrying")

// ErrFreeSlotsUnavailable is returned by [Client.FreeSlots] when the upstream
// response reports an error for one or more requested calendars instead of
// returning reliable availability data.
var ErrFreeSlotsUnavailable = errors.New("calendar: free slots response reported calendar errors")

// ErrUnrecognizedResponse is returned by shortcuts when a tool execution
// succeeded with an empty, invalid, or unrecognized JSON payload instead of
// the expected response structure.
var ErrUnrecognizedResponse = errors.New("calendar: unrecognized response shape")

// CreateMeetingRequest configures [Client.CreateMeeting].
type CreateMeetingRequest struct {
	// CalendarID is the target Google Calendar identifier. Defaults to "primary"
	// when empty.
	CalendarID string
	// Summary is the required meeting title.
	Summary string
	// Start is the required meeting start instant.
	Start time.Time
	// End is the required meeting end instant; it must be after Start.
	End time.Time
	// Description is an optional meeting description.
	Description string
	// Location is an optional physical or virtual meeting location.
	Location string
	// TimeZone is an optional IANA timezone name (for example,
	// "America/Sao_Paulo" or "America/New_York"). Start and End are converted to
	// this timezone before sending wall-clock times. When empty, the IANA name
	// from Start.Location() is used, falling back to "UTC" (never "Local").
	TimeZone string
	// Attendees is an optional list of guest email addresses.
	Attendees []string
	// WithMeet controls whether a Google Meet conference room is created.
	// Because the upstream tool defaults create_meeting_room to true,
	// CreateMeeting always sends this boolean explicitly (false sends false).
	WithMeet bool
	// SendUpdates controls who receives email notifications for the new event:
	// "all" notifies all guests, "externalOnly" notifies non-Google Calendar
	// guests, and "none" suppresses notifications. When empty, the field is
	// omitted from the request so Google Calendar applies its default behavior.
	SendUpdates string
}

// MeetingResult holds the fields recognized from a meeting creation or
// rescheduling response, alongside the raw JSON payload returned by Composio.
type MeetingResult struct {
	// EventID is the Google Calendar event identifier.
	EventID string
	// Summary is the event title reported by Google Calendar.
	Summary string
	// Start is the parsed event start time when present in the response. If the
	// upstream timestamp has no UTC offset and neither the event object nor the
	// call specifies an IANA timezone, Start is left zero rather than assuming
	// UTC.
	Start time.Time
	// End is the parsed event end time when present in the response. If the
	// upstream timestamp has no UTC offset and neither the event object nor the
	// call specifies an IANA timezone, End is left zero rather than assuming
	// UTC.
	End time.Time
	// HTMLLink is the Google Calendar web URL for the event when available.
	HTMLLink string
	// MeetLink is the Google Meet join URL when available.
	MeetLink string
	// Status is the event status (for example, "confirmed") when available.
	Status string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the original JSON payload returned by the tool.
	Raw json.RawMessage
}

// CreateMeeting creates a timed Google Calendar meeting via
// GOOGLECALENDAR_CREATE_EVENT with explicit timezone conversion, guest list,
// and Google Meet toggle.
//
// CreateMeeting never retries automatically. On
// [composio.ErrWriteResponseUnreadable] or [ErrEventResultUncertain], inspect
// the calendar before retrying to avoid duplicate meetings.
func (c *Client) CreateMeeting(ctx context.Context, req CreateMeetingRequest) (MeetingResult, error) {
	var res MeetingResult
	if strings.TrimSpace(req.Summary) == "" {
		return res, errors.New("calendar: meeting summary is required")
	}
	if req.Start.IsZero() || req.End.IsZero() {
		return res, errors.New("calendar: meeting start and end times are required")
	}
	if !req.End.After(req.Start) {
		return res, errors.New("calendar: meeting end time must be after start time")
	}

	loc, tzName, err := resolveLocation(req.TimeZone, req.Start.Location())
	if err != nil {
		return res, err
	}

	var attendees []json.RawMessage
	if len(req.Attendees) > 0 {
		attendees = make([]json.RawMessage, 0, len(req.Attendees))
		for _, email := range req.Attendees {
			trimmed := strings.TrimSpace(email)
			if trimmed == "" {
				return res, errors.New("calendar: attendee email must not be empty")
			}
			encoded, _ := json.Marshal(trimmed)
			attendees = append(attendees, encoded)
		}
	}

	calendarID := strings.TrimSpace(req.CalendarID)
	if calendarID == "" {
		calendarID = "primary"
	}

	createMeet := req.WithMeet
	params := CreateEventParams{
		CalendarID:        calendarID,
		Summary:           req.Summary,
		StartDatetime:     req.Start.In(loc).Format(localDateTimeLayout),
		EndDatetime:       req.End.In(loc).Format(localDateTimeLayout),
		Timezone:          tzName,
		Description:       req.Description,
		Location:          req.Location,
		Attendees:         attendees,
		CreateMeetingRoom: &createMeet,
		SendUpdates:       strings.TrimSpace(req.SendUpdates),
	}

	toolRes, _, err := c.CreateEvent(ctx, params)
	res.LogID = toolRes.LogID
	res.Raw = toolRes.Data
	if err != nil {
		return res, err
	}

	parsed := parseMeetingFromData(toolRes.Data, loc)
	res.EventID = parsed.EventID
	res.Summary = parsed.Summary
	res.Start = parsed.Start
	res.End = parsed.End
	res.HTMLLink = parsed.HTMLLink
	res.MeetLink = parsed.MeetLink
	res.Status = parsed.Status
	if res.EventID == "" {
		return res, ErrEventResultUncertain
	}
	return res, nil
}

// UpcomingEventsRequest configures [Client.UpcomingEvents].
type UpcomingEventsRequest struct {
	// CalendarID is the Google Calendar identifier. Defaults to "primary" when
	// empty.
	CalendarID string
	// From is the lower bound (inclusive) for returned events. Defaults to
	// time.Now().UTC() when zero.
	From time.Time
	// Until is an optional upper bound (exclusive) for returned events. When
	// non-zero, it must be after From.
	Until time.Time
	// MaxResults limits the number of events returned per page when positive.
	MaxResults int
	// Query filters events by free-text search terms when non-empty.
	Query string
	// TimeZone is an optional IANA timezone name for formatting returned times.
	// It is also used as fallback when an event's start/end timestamp has no UTC
	// offset and no object-level timeZone.
	TimeZone string
	// PageToken requests a specific page returned by a previous call's
	// NextPageToken.
	PageToken string
}

// EventSummary holds the recognized fields of a single calendar event returned
// by [Client.UpcomingEvents].
type EventSummary struct {
	// ID is the Google Calendar event identifier.
	ID string
	// Summary is the event title.
	Summary string
	// Start is the event start time. For all-day events (AllDay == true), Start
	// is midnight UTC on the exact YYYY-MM-DD calendar date without timezone
	// shift. For naive timestamps without a UTC offset, Start uses the event
	// object's timeZone, then the request's TimeZone, or remains zero if neither
	// is available.
	Start time.Time
	// End is the event end time. For all-day events (AllDay == true), End is
	// midnight UTC on the exclusive YYYY-MM-DD end date without timezone shift.
	// For naive timestamps without a UTC offset, End follows the same timezone
	// resolution as Start and remains zero when no timezone is known.
	End time.Time
	// AllDay reports whether the event is an all-day date event rather than a
	// timed event.
	AllDay bool
	// HTMLLink is the Google Calendar web URL when available.
	HTMLLink string
	// MeetLink is the Google Meet join URL when available.
	MeetLink string
	// Location is the event location when available.
	Location string
	// Status is the event status when available.
	Status string
	// AttendeesCount is the number of attendees listed on the event.
	AttendeesCount int
}

// UpcomingEventsResult holds the parsed upcoming events and the original JSON
// payload returned by Composio.
type UpcomingEventsResult struct {
	// Events lists the recognized events in chronological order.
	Events []EventSummary
	// NextPageToken is the pagination cursor for the next page when present.
	NextPageToken string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the original JSON payload returned by the tool.
	Raw json.RawMessage
}

// UpcomingEvents lists upcoming single events and expanded recurring instances
// via GOOGLECALENDAR_EVENTS_LIST, ordered by start time. If the response lacks
// a recognized list (items or events) or contains an undecodable item,
// UpcomingEvents returns [ErrUnrecognizedResponse] with LogID and Raw
// populated.
func (c *Client) UpcomingEvents(ctx context.Context, req UpcomingEventsRequest) (UpcomingEventsResult, error) {
	var res UpcomingEventsResult
	if req.MaxResults < 0 {
		return res, errors.New("calendar: max results must not be negative")
	}

	from := req.From
	if from.IsZero() {
		from = time.Now().UTC()
	}
	if !req.Until.IsZero() && !req.Until.After(from) {
		return res, errors.New("calendar: until time must be after from time")
	}

	calendarID := strings.TrimSpace(req.CalendarID)
	if calendarID == "" {
		calendarID = "primary"
	}

	singleEvents := true
	params := ListEventsParams{
		CalendarID:   calendarID,
		TimeMin:      from.Format(time.RFC3339),
		SingleEvents: &singleEvents,
		OrderBy:      "startTime",
		Query:        req.Query,
		PageToken:    strings.TrimSpace(req.PageToken),
	}
	if !req.Until.IsZero() {
		params.TimeMax = req.Until.Format(time.RFC3339)
	}
	if req.MaxResults > 0 {
		maxRes := int64(req.MaxResults)
		params.MaxResults = &maxRes
	}
	var callLoc *time.Location
	if tz := strings.TrimSpace(req.TimeZone); tz != "" {
		loc, tzName, err := resolveLocation(tz, time.UTC)
		if err != nil {
			return res, err
		}
		callLoc = loc
		params.TimeZone = tzName
	}

	toolRes, _, err := c.ListEvents(ctx, params)
	res.LogID = toolRes.LogID
	res.Raw = toolRes.Data
	if err != nil {
		return res, err
	}

	events, nextToken, err := parseEventList(toolRes.Data, callLoc)
	if err != nil {
		return res, err
	}
	res.Events = events
	res.NextPageToken = nextToken
	return res, nil
}

// FreeSlotsRequest configures [Client.FreeSlots].
type FreeSlotsRequest struct {
	// Calendars lists the calendar IDs to check. Defaults to ["primary"] when
	// empty.
	Calendars []string
	// From is the required start of the search window.
	From time.Time
	// Until is the required end of the search window; it must be after From.
	Until time.Time
	// TimeZone is an optional IANA timezone name. Defaults to From.Location()'s
	// IANA name or "UTC" (never "Local").
	TimeZone string
	// MinDuration filters out free slots shorter than this duration when
	// positive.
	MinDuration time.Duration
}

// TimeSlot represents a single available time window returned by
// [Client.FreeSlots].
type TimeSlot struct {
	// Start is the start of the free window.
	Start time.Time
	// End is the end of the free window.
	End time.Time
	// Duration is End.Sub(Start).
	Duration time.Duration
}

// FreeSlotsResult holds the parsed free windows and the original JSON payload
// returned by Composio.
type FreeSlotsResult struct {
	// Slots lists the recognized free time windows matching MinDuration.
	Slots []TimeSlot
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the original JSON payload returned by the tool.
	Raw json.RawMessage
}

// FreeSlots queries available time windows via GOOGLECALENDAR_FIND_FREE_SLOTS.
//
// If the upstream response reports an error for any requested calendar (in a
// structured or unrecognized non-empty errors field), FreeSlots returns
// [ErrFreeSlotsUnavailable] instead of returning false free time. If the
// response is empty, invalid, contains an invalid slot interval, or lacks a
// recognized free-slot shape (free_slots, freeSlots, slots, or
// calendars.<id>.free), FreeSlots returns [ErrUnrecognizedResponse] with LogID
// and Raw populated. When multiple calendars return per-calendar free lists,
// FreeSlots returns only their intersection (windows free in every calendar).
func (c *Client) FreeSlots(ctx context.Context, req FreeSlotsRequest) (FreeSlotsResult, error) {
	var res FreeSlotsResult
	if req.From.IsZero() || req.Until.IsZero() {
		return res, errors.New("calendar: free slots from and until times are required")
	}
	if !req.Until.After(req.From) {
		return res, errors.New("calendar: free slots until time must be after from time")
	}
	if req.MinDuration < 0 {
		return res, errors.New("calendar: min duration must not be negative")
	}

	loc, tzName, err := resolveLocation(req.TimeZone, req.From.Location())
	if err != nil {
		return res, err
	}

	items := make([]string, 0, len(req.Calendars))
	for _, cal := range req.Calendars {
		trimmed := strings.TrimSpace(cal)
		if trimmed == "" {
			return res, errors.New("calendar: calendar identifier must not be empty")
		}
		items = append(items, trimmed)
	}
	if len(items) == 0 {
		items = []string{"primary"}
	}

	params := FindFreeSlotsParams{
		Items:    items,
		TimeMin:  req.From.In(loc).Format(time.RFC3339),
		TimeMax:  req.Until.In(loc).Format(time.RFC3339),
		Timezone: tzName,
	}

	toolRes, _, err := c.FindFreeSlots(ctx, params)
	res.LogID = toolRes.LogID
	res.Raw = toolRes.Data
	if err != nil {
		return res, err
	}

	if calErr := detectFreeSlotsCalendarError(toolRes.Data); calErr != nil {
		return res, calErr
	}

	slots, err := parseFreeSlots(toolRes.Data, req.MinDuration)
	if err != nil {
		return res, err
	}
	res.Slots = slots
	return res, nil
}

// RescheduleEventRequest configures [Client.RescheduleEvent].
type RescheduleEventRequest struct {
	// CalendarID is the Google Calendar identifier. Defaults to "primary" when
	// empty.
	CalendarID string
	// EventID is the required identifier of the event to reschedule.
	EventID string
	// Start is the required new start instant.
	Start time.Time
	// End is the required new end instant; it must be after Start.
	End time.Time
	// TimeZone is an optional IANA timezone name. Start and End are converted to
	// this timezone before formatting RFC3339 timestamps. When empty, the IANA
	// name from Start.Location() is used, falling back to "UTC" (never "Local").
	TimeZone string
	// Summary optionally updates the event title. Leave empty to keep the
	// existing title untouched.
	Summary string
	// Description optionally updates the event description. Leave empty to keep
	// the existing description untouched.
	Description string
	// Location optionally updates the event location. Leave empty to keep the
	// existing location untouched.
	Location string
	// SendUpdates controls who receives email notifications about the schedule
	// change: "all" notifies all guests, "externalOnly" notifies non-Google
	// Calendar guests, and "none" suppresses notifications. When empty, the field
	// is omitted from the request so Google Calendar applies its default behavior.
	SendUpdates string
}

// RescheduleEvent moves an existing Google Calendar event to a new time window
// via GOOGLECALENDAR_PATCH_EVENT without clearing fields left empty in req.
//
// RescheduleEvent never retries automatically. On
// [composio.ErrWriteResponseUnreadable] or [ErrEventResultUncertain], inspect
// the calendar before retrying.
func (c *Client) RescheduleEvent(ctx context.Context, req RescheduleEventRequest) (MeetingResult, error) {
	var res MeetingResult
	eventID := strings.TrimSpace(req.EventID)
	if eventID == "" {
		return res, errors.New("calendar: event id is required")
	}
	if req.Start.IsZero() || req.End.IsZero() {
		return res, errors.New("calendar: new start and end times are required")
	}
	if !req.End.After(req.Start) {
		return res, errors.New("calendar: new end time must be after start time")
	}

	loc, tzName, err := resolveLocation(req.TimeZone, req.Start.Location())
	if err != nil {
		return res, err
	}

	calendarID := strings.TrimSpace(req.CalendarID)
	if calendarID == "" {
		calendarID = "primary"
	}

	params := PatchEventParams{
		CalendarID:  calendarID,
		EventID:     eventID,
		StartTime:   req.Start.In(loc).Format(time.RFC3339),
		EndTime:     req.End.In(loc).Format(time.RFC3339),
		Timezone:    tzName,
		Summary:     req.Summary,
		Description: req.Description,
		Location:    req.Location,
		SendUpdates: strings.TrimSpace(req.SendUpdates),
	}

	toolRes, _, err := c.PatchEvent(ctx, params)
	res.LogID = toolRes.LogID
	res.Raw = toolRes.Data
	if err != nil {
		return res, err
	}

	parsed := parseMeetingFromData(toolRes.Data, loc)
	res.EventID = parsed.EventID
	res.Summary = parsed.Summary
	res.Start = parsed.Start
	res.End = parsed.End
	res.HTMLLink = parsed.HTMLLink
	res.MeetLink = parsed.MeetLink
	res.Status = parsed.Status
	if res.EventID == "" {
		return res, ErrEventResultUncertain
	}
	return res, nil
}

// resolveLocation returns a [*time.Location] and a valid IANA timezone name
// (never "Local").
func resolveLocation(explicit string, fallback *time.Location) (*time.Location, string, error) {
	tz := strings.TrimSpace(explicit)
	if tz != "" {
		if strings.EqualFold(tz, "Local") {
			return nil, "", errors.New("calendar: timezone must be an IANA name, not Local")
		}
		loc, err := time.LoadLocation(tz)
		if err != nil {
			return nil, "", fmt.Errorf("calendar: invalid timezone: %w", err)
		}
		return loc, loc.String(), nil
	}
	if fallback != nil {
		name := fallback.String()
		if name != "" && name != "Local" {
			if loc, err := time.LoadLocation(name); err == nil {
				return loc, loc.String(), nil
			}
		}
	}
	return time.UTC, "UTC", nil
}

// unwrapDataEnvelope peels common Composio response wrappers ("response_data",
// "event_data", "data") until reaching the inner JSON object.
func unwrapDataEnvelope(raw json.RawMessage) map[string]json.RawMessage {
	unwrapped := unwrapToolData(raw)
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(unwrapped, &obj); err != nil {
		return nil
	}
	for _, key := range []string{"response_data", "event_data", "data"} {
		if nested, ok := obj[key]; ok {
			var inner map[string]json.RawMessage
			if err := json.Unmarshal(unwrapToolData(nested), &inner); err == nil && len(inner) > 0 {
				return inner
			}
		}
	}
	return obj
}

// rawEvent mirrors the Google Calendar event fields recognized by shortcuts.
type rawEvent struct {
	// ID is the standard Google Calendar event identifier.
	ID string `json:"id"`
	// EventID is an alternate event identifier key used by some responses.
	EventID string `json:"event_id"`
	// Summary is the event title.
	Summary string `json:"summary"`
	// HTMLLink is the Google Calendar web URL in camelCase.
	HTMLLink string `json:"htmlLink"`
	// HTMLURL is the Google Calendar web URL in snake_case.
	HTMLURL string `json:"html_link"`
	// HangoutLink is the Google Meet URL in camelCase.
	HangoutLink string `json:"hangoutLink"`
	// MeetLink is the Google Meet URL in snake_case.
	MeetLink string `json:"meet_link"`
	// Location is the event location.
	Location string `json:"location"`
	// Status is the event status.
	Status string `json:"status"`
	// Start holds the event start timestamp or all-day date.
	Start rawEventTime `json:"start"`
	// End holds the event end timestamp or all-day date.
	End rawEventTime `json:"end"`
	// Attendees holds the raw attendee entries.
	Attendees []json.RawMessage `json:"attendees"`
	// ConferenceData holds structured conference entry points such as Meet links.
	ConferenceData struct {
		EntryPoints []struct {
			EntryPointType string `json:"entryPointType"`
			URI            string `json:"uri"`
		} `json:"entryPoints"`
	} `json:"conferenceData"`
}

// rawEventTime handles both Google Calendar's object form
// ({"dateTime": "...", "date": "...", "timeZone": "..."}) and a flat string
// timestamp.
type rawEventTime struct {
	// DateTime holds a timed RFC3339 or local ISO 8601 timestamp.
	DateTime string
	// Date holds a YYYY-MM-DD all-day date string.
	Date string
	// TimeZone holds an optional IANA timezone name from the start/end object.
	TimeZone string
}

// UnmarshalJSON decodes either an object with dateTime/date/timeZone, null, or
// a plain string.
func (t *rawEventTime) UnmarshalJSON(b []byte) error {
	trimmed := bytes.TrimSpace(b)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		if len(s) == len(dateOnlyLayout) && !strings.Contains(s, "T") {
			t.Date = s
		} else {
			t.DateTime = s
		}
		return nil
	}
	var obj struct {
		DateTime string `json:"dateTime"`
		Date     string `json:"date"`
		TimeZone string `json:"timeZone"`
	}
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return err
	}
	t.DateTime = obj.DateTime
	t.Date = obj.Date
	t.TimeZone = obj.TimeZone
	return nil
}

// parseTime parses an event boundary and reports whether it is an all-day date.
// Naive datetimes without a UTC offset use t.TimeZone first, then callLoc, and
// remain zero when neither timezone is available.
func (t rawEventTime) parseTime(callLoc *time.Location) (time.Time, bool) {
	if d := strings.TrimSpace(t.Date); d != "" && strings.TrimSpace(t.DateTime) == "" {
		if parsed, err := time.Parse(dateOnlyLayout, d); err == nil {
			return parsed, true
		}
	}
	if dt := strings.TrimSpace(t.DateTime); dt != "" {
		if parsed, err := time.Parse(time.RFC3339, dt); err == nil {
			return parsed, false
		}
		loc := resolveEventLocation(t.TimeZone, callLoc)
		if loc != nil {
			if parsed, err := time.ParseInLocation(localDateTimeLayout, dt, loc); err == nil {
				return parsed, false
			}
		}
	}
	return time.Time{}, false
}

// resolveEventLocation returns the location to interpret a naive wall-clock
// event timestamp: objectTZ first (if valid IANA and not "Local"), then
// callLoc, or nil when neither is known.
func resolveEventLocation(objectTZ string, callLoc *time.Location) *time.Location {
	if tz := strings.TrimSpace(objectTZ); tz != "" && !strings.EqualFold(tz, "Local") {
		if loc, err := time.LoadLocation(tz); err == nil {
			return loc
		}
	}
	return callLoc
}

// extractMeetLink returns the Google Meet URL from hangoutLink, meet_link, or
// conferenceData.entryPoints.
func (e rawEvent) extractMeetLink() string {
	if e.HangoutLink != "" {
		return e.HangoutLink
	}
	if e.MeetLink != "" {
		return e.MeetLink
	}
	for _, ep := range e.ConferenceData.EntryPoints {
		if ep.URI != "" && (ep.EntryPointType == "" || ep.EntryPointType == "video") {
			return ep.URI
		}
	}
	return ""
}

// parseMeetingFromData extracts recognized meeting fields from a tool response.
func parseMeetingFromData(raw json.RawMessage, callLoc *time.Location) MeetingResult {
	obj := unwrapDataEnvelope(raw)
	if len(obj) == 0 {
		return MeetingResult{}
	}
	reencoded, _ := json.Marshal(obj)
	var ev rawEvent
	_ = json.Unmarshal(reencoded, &ev)

	id := ev.ID
	if id == "" {
		id = ev.EventID
	}
	htmlLink := ev.HTMLLink
	if htmlLink == "" {
		htmlLink = ev.HTMLURL
	}
	start, _ := ev.Start.parseTime(callLoc)
	end, _ := ev.End.parseTime(callLoc)

	return MeetingResult{
		EventID:  id,
		Summary:  ev.Summary,
		Start:    start,
		End:      end,
		HTMLLink: htmlLink,
		MeetLink: ev.extractMeetLink(),
		Status:   ev.Status,
	}
}

// parseEventList extracts EventSummary entries and nextPageToken from a list
// events tool response, returning [ErrUnrecognizedResponse] when no recognized
// event list is present or any item fails to decode.
func parseEventList(raw json.RawMessage, callLoc *time.Location) ([]EventSummary, string, error) {
	obj := unwrapDataEnvelope(raw)
	if len(obj) == 0 {
		return nil, "", ErrUnrecognizedResponse
	}
	var nextToken string
	for _, key := range []string{"nextPageToken", "next_page_token"} {
		if v, ok := obj[key]; ok {
			var s string
			if err := json.Unmarshal(v, &s); err == nil && s != "" {
				nextToken = s
				break
			}
		}
	}

	var listRaw json.RawMessage
	found := false
	for _, key := range []string{"items", "events"} {
		if v, ok := obj[key]; ok {
			listRaw = bytes.TrimSpace(v)
			found = true
			break
		}
	}
	if !found || len(listRaw) == 0 || bytes.Equal(listRaw, []byte("null")) {
		return nil, "", ErrUnrecognizedResponse
	}

	var rawItems []rawEvent
	if err := json.Unmarshal(listRaw, &rawItems); err != nil {
		return nil, "", fmt.Errorf("%w: decode events list", ErrUnrecognizedResponse)
	}

	events := make([]EventSummary, 0, len(rawItems))
	for _, ev := range rawItems {
		id := ev.ID
		if id == "" {
			id = ev.EventID
		}
		htmlLink := ev.HTMLLink
		if htmlLink == "" {
			htmlLink = ev.HTMLURL
		}
		start, startAllDay := ev.Start.parseTime(callLoc)
		end, endAllDay := ev.End.parseTime(callLoc)
		events = append(events, EventSummary{
			ID:             id,
			Summary:        ev.Summary,
			Start:          start,
			End:            end,
			AllDay:         startAllDay || endAllDay,
			HTMLLink:       htmlLink,
			MeetLink:       ev.extractMeetLink(),
			Location:       ev.Location,
			Status:         ev.Status,
			AttendeesCount: len(ev.Attendees),
		})
	}
	return events, nextToken, nil
}

// calendarErrorItem represents a single error entry in Google Calendar
// free/busy responses without exposing calendar email identifiers.
type calendarErrorItem struct {
	// Domain identifies the error category reported by Google Calendar.
	Domain string `json:"domain"`
	// Reason identifies the specific error code reported by Google Calendar.
	Reason string `json:"reason"`
}

// detectFreeSlotsCalendarError inspects the response payload for top-level or
// per-calendar error fields (including opaque non-empty error formats) and
// returns [ErrFreeSlotsUnavailable] when any are present. Calendar keys (which
// may be user emails) are intentionally excluded from the returned error
// string.
func detectFreeSlotsCalendarError(raw json.RawMessage) error {
	obj := unwrapDataEnvelope(raw)
	if len(obj) == 0 {
		return nil
	}

	if errsRaw, ok := obj["errors"]; ok {
		if err := checkRawCalendarErrors(errsRaw); err != nil {
			return err
		}
	}

	if calsRaw, ok := obj["calendars"]; ok {
		var cals map[string]struct {
			Errors json.RawMessage `json:"errors"`
		}
		if err := json.Unmarshal(calsRaw, &cals); err == nil {
			keys := make([]string, 0, len(cals))
			for k := range cals {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			for _, k := range keys {
				if err := checkRawCalendarErrors(cals[k].Errors); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// checkRawCalendarErrors reports [ErrFreeSlotsUnavailable] when raw represents
// a non-empty error payload, whether structured as []calendarErrorItem or in
// an unrecognized non-empty JSON form.
func checkRawCalendarErrors(raw json.RawMessage) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 ||
		bytes.Equal(trimmed, []byte("null")) ||
		bytes.Equal(trimmed, []byte("[]")) ||
		bytes.Equal(trimmed, []byte("{}")) ||
		bytes.Equal(trimmed, []byte(`""`)) {
		return nil
	}
	var errs []calendarErrorItem
	if err := json.Unmarshal(trimmed, &errs); err != nil {
		return ErrFreeSlotsUnavailable
	}
	return formatFreeSlotsError(errs[0].Reason)
}

// formatFreeSlotsError wraps [ErrFreeSlotsUnavailable] with a sanitized reason
// when available.
func formatFreeSlotsError(reason string) error {
	clean := sanitizeErrorText(reason)
	if clean == "" {
		return ErrFreeSlotsUnavailable
	}
	return fmt.Errorf("%w: %s", ErrFreeSlotsUnavailable, clean)
}

// parseFreeSlots extracts free windows from top-level lists (free_slots,
// freeSlots, slots) or per-calendar lists (calendars.<id>.free, intersected
// across all calendars), validates every slot interval, and filters by
// minDuration when positive.
func parseFreeSlots(raw json.RawMessage, minDuration time.Duration) ([]TimeSlot, error) {
	obj := unwrapDataEnvelope(raw)
	if len(obj) == 0 {
		return nil, ErrUnrecognizedResponse
	}

	for _, key := range []string{"free_slots", "freeSlots", "slots"} {
		if v, ok := obj[key]; ok {
			slots, err := decodeSlotList(v)
			if err != nil {
				return nil, err
			}
			return filterSlotsByDuration(slots, minDuration), nil
		}
	}

	if calsRaw, ok := obj["calendars"]; ok {
		var cals map[string]map[string]json.RawMessage
		if err := json.Unmarshal(calsRaw, &cals); err == nil && len(cals) > 0 {
			keys := make([]string, 0, len(cals))
			for k := range cals {
				keys = append(keys, k)
			}
			slices.Sort(keys)

			perCal := make([][]TimeSlot, 0, len(keys))
			for _, k := range keys {
				freeRaw, hasFree := cals[k]["free"]
				if !hasFree {
					return nil, ErrUnrecognizedResponse
				}
				slots, err := decodeSlotList(freeRaw)
				if err != nil {
					return nil, err
				}
				perCal = append(perCal, slots)
			}
			intersected := intersectSlotLists(perCal)
			return filterSlotsByDuration(intersected, minDuration), nil
		}
	}

	return nil, ErrUnrecognizedResponse
}

// decodeSlotList decodes a JSON array of {start, end} RFC3339 intervals,
// returning [ErrUnrecognizedResponse] if the list is null, malformed, or
// contains any invalid timestamp or non-positive interval.
func decodeSlotList(raw json.RawMessage) ([]TimeSlot, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, ErrUnrecognizedResponse
	}
	var rawSlots []struct {
		Start string `json:"start"`
		End   string `json:"end"`
	}
	if err := json.Unmarshal(trimmed, &rawSlots); err != nil {
		return nil, fmt.Errorf("%w: decode free slots", ErrUnrecognizedResponse)
	}

	slots := make([]TimeSlot, 0, len(rawSlots))
	for _, s := range rawSlots {
		start, err1 := time.Parse(time.RFC3339, s.Start)
		end, err2 := time.Parse(time.RFC3339, s.End)
		if err1 != nil || err2 != nil || !end.After(start) {
			return nil, fmt.Errorf("%w: invalid free slot interval", ErrUnrecognizedResponse)
		}
		slots = append(slots, TimeSlot{
			Start:    start,
			End:      end,
			Duration: end.Sub(start),
		})
	}
	return slots, nil
}

// intersectSlotLists computes the chronological intersection of free windows
// across all calendars so only intervals free in every calendar are returned.
func intersectSlotLists(lists [][]TimeSlot) []TimeSlot {
	current := lists[0]
	for _, next := range lists[1:] {
		var overlap []TimeSlot
		for _, a := range current {
			for _, b := range next {
				start := a.Start
				if b.Start.After(start) {
					start = b.Start
				}
				end := a.End
				if b.End.Before(end) {
					end = b.End
				}
				if end.After(start) {
					overlap = append(overlap, TimeSlot{
						Start:    start,
						End:      end,
						Duration: end.Sub(start),
					})
				}
			}
		}
		current = overlap
	}
	slices.SortFunc(current, func(a, b TimeSlot) int {
		if !a.Start.Equal(b.Start) {
			return a.Start.Compare(b.Start)
		}
		return a.End.Compare(b.End)
	})
	return current
}

// filterSlotsByDuration returns slots whose duration is at least minDuration.
func filterSlotsByDuration(slots []TimeSlot, minDuration time.Duration) []TimeSlot {
	if minDuration <= 0 {
		return slots
	}
	filtered := make([]TimeSlot, 0, len(slots))
	for _, s := range slots {
		if s.Duration >= minDuration {
			filtered = append(filtered, s)
		}
	}
	return filtered
}
