package calendar

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Google Calendar toolkit.
const (
	// SlugBatchEvents is the Composio tool slug for Batch Events.
	SlugBatchEvents = "GOOGLECALENDAR_BATCH_EVENTS"
	// SlugClearCalendar is the Composio tool slug for Clear Calendar.
	SlugClearCalendar = "GOOGLECALENDAR_CLEAR_CALENDAR"
	// SlugCreateCalendar is the Composio tool slug for Create a new calendar.
	SlugCreateCalendar = "GOOGLECALENDAR_CREATE_CALENDAR"
	// SlugCreateEvent is the Composio tool slug for Create Event.
	SlugCreateEvent = "GOOGLECALENDAR_CREATE_EVENT"
	// SlugDeleteACL is the Composio tool slug for Delete ACL Rule.
	SlugDeleteACL = "GOOGLECALENDAR_ACL_DELETE"
	// SlugDeleteCalendar is the Composio tool slug for Delete Calendar.
	SlugDeleteCalendar = "GOOGLECALENDAR_CALENDARS_DELETE"
	// SlugDeleteCalendarListEntry is the Composio tool slug for Remove Calendar from List.
	SlugDeleteCalendarListEntry = "GOOGLECALENDAR_CALENDAR_LIST_DELETE"
	// SlugDeleteEvent is the Composio tool slug for Delete event.
	SlugDeleteEvent = "GOOGLECALENDAR_DELETE_EVENT"
	// SlugDuplicateCalendar is the Composio tool slug for Create a calendar.
	SlugDuplicateCalendar = "GOOGLECALENDAR_DUPLICATE_CALENDAR"
	// SlugFindEvent is the Composio tool slug for Find event.
	SlugFindEvent = "GOOGLECALENDAR_FIND_EVENT"
	// SlugFindFreeSlots is the Composio tool slug for Find free slots.
	SlugFindFreeSlots = "GOOGLECALENDAR_FIND_FREE_SLOTS"
	// SlugGetACL is the Composio tool slug for Get ACL Rule.
	SlugGetACL = "GOOGLECALENDAR_ACL_GET"
	// SlugGetCalendar is the Composio tool slug for Get Google Calendar.
	SlugGetCalendar = "GOOGLECALENDAR_GET_CALENDAR"
	// SlugGetCalendarListEntry is the Composio tool slug for Get Single Calendar by ID.
	SlugGetCalendarListEntry = "GOOGLECALENDAR_CALENDAR_LIST_GET"
	// SlugGetCalendarProfile is the Composio tool slug for Get Calendar Profile (Deprecated).
	SlugGetCalendarProfile = "GOOGLECALENDAR_GET_CALENDAR_PROFILE"
	// SlugGetColors is the Composio tool slug for Get Color Definitions.
	SlugGetColors = "GOOGLECALENDAR_COLORS_GET"
	// SlugGetCurrentDateTime is the Composio tool slug for Get current date and time.
	SlugGetCurrentDateTime = "GOOGLECALENDAR_GET_CURRENT_DATE_TIME"
	// SlugGetCurrentUser is the Composio tool slug for Get Current Google Calendar User.
	SlugGetCurrentUser = "GOOGLECALENDAR_GET_CURRENT_USER"
	// SlugGetEvent is the Composio tool slug for Get Event.
	SlugGetEvent = "GOOGLECALENDAR_EVENTS_GET"
	// SlugGetSetting is the Composio tool slug for Get Calendar Setting.
	SlugGetSetting = "GOOGLECALENDAR_SETTINGS_GET"
	// SlugImportEvent is the Composio tool slug for Import Event.
	SlugImportEvent = "GOOGLECALENDAR_EVENTS_IMPORT"
	// SlugInsertACL is the Composio tool slug for Create ACL Rule.
	SlugInsertACL = "GOOGLECALENDAR_ACL_INSERT"
	// SlugInsertCalendarListEntry is the Composio tool slug for Insert Calendar into List.
	SlugInsertCalendarListEntry = "GOOGLECALENDAR_CALENDAR_LIST_INSERT"
	// SlugListACLs is the Composio tool slug for List ACL Rules.
	SlugListACLs = "GOOGLECALENDAR_ACL_LIST"
	// SlugListBuildings is the Composio tool slug for List Buildings.
	SlugListBuildings = "GOOGLECALENDAR_LIST_BUILDINGS"
	// SlugListCalendarResources is the Composio tool slug for List Calendar Resources.
	SlugListCalendarResources = "GOOGLECALENDAR_LIST_CALENDAR_RESOURCES"
	// SlugListCalendars is the Composio tool slug for List Google Calendars.
	SlugListCalendars = "GOOGLECALENDAR_LIST_CALENDARS"
	// SlugListEventInstances is the Composio tool slug for Get Event Instances.
	SlugListEventInstances = "GOOGLECALENDAR_EVENTS_INSTANCES"
	// SlugListEvents is the Composio tool slug for List Events.
	SlugListEvents = "GOOGLECALENDAR_EVENTS_LIST"
	// SlugListEventsAllCalendars is the Composio tool slug for List Events from All Calendars.
	SlugListEventsAllCalendars = "GOOGLECALENDAR_EVENTS_LIST_ALL_CALENDARS"
	// SlugListSettings is the Composio tool slug for List Settings.
	SlugListSettings = "GOOGLECALENDAR_SETTINGS_LIST"
	// SlugListSettingsLegacy is the Composio tool slug for List Calendar Settings (Deprecated).
	SlugListSettingsLegacy = "GOOGLECALENDAR_LIST_SETTINGS"
	// SlugMoveEvent is the Composio tool slug for Move Event.
	SlugMoveEvent = "GOOGLECALENDAR_EVENTS_MOVE"
	// SlugPatchACL is the Composio tool slug for Patch ACL Rule.
	SlugPatchACL = "GOOGLECALENDAR_ACL_PATCH"
	// SlugPatchCalendar is the Composio tool slug for Patch Calendar.
	SlugPatchCalendar = "GOOGLECALENDAR_PATCH_CALENDAR"
	// SlugPatchCalendarListEntry is the Composio tool slug for Patch Calendar List Entry.
	SlugPatchCalendarListEntry = "GOOGLECALENDAR_CALENDAR_LIST_PATCH"
	// SlugPatchEvent is the Composio tool slug for Patch Event.
	SlugPatchEvent = "GOOGLECALENDAR_PATCH_EVENT"
	// SlugQueryFreeBusy is the Composio tool slug for Query Calendar Availability.
	SlugQueryFreeBusy = "GOOGLECALENDAR_FREE_BUSY_QUERY"
	// SlugQuickAddEvent is the Composio tool slug for Quick Add Event.
	SlugQuickAddEvent = "GOOGLECALENDAR_QUICK_ADD"
	// SlugRemoveAttendee is the Composio tool slug for Remove attendee from event.
	SlugRemoveAttendee = "GOOGLECALENDAR_REMOVE_ATTENDEE"
	// SlugStopChannel is the Composio tool slug for Stop Channel.
	SlugStopChannel = "GOOGLECALENDAR_CHANNELS_STOP"
	// SlugSyncEvents is the Composio tool slug for Sync Events (Deprecated).
	SlugSyncEvents = "GOOGLECALENDAR_SYNC_EVENTS"
	// SlugUpdateACL is the Composio tool slug for Update ACL Rule.
	SlugUpdateACL = "GOOGLECALENDAR_ACL_UPDATE"
	// SlugUpdateCalendar is the Composio tool slug for Update Calendar.
	SlugUpdateCalendar = "GOOGLECALENDAR_CALENDARS_UPDATE"
	// SlugUpdateCalendarListEntry is the Composio tool slug for Update Calendar List Entry.
	SlugUpdateCalendarListEntry = "GOOGLECALENDAR_CALENDAR_LIST_UPDATE"
	// SlugUpdateEvent is the Composio tool slug for Update Google event.
	SlugUpdateEvent = "GOOGLECALENDAR_UPDATE_EVENT"
	// SlugWatchACLs is the Composio tool slug for Watch ACL Changes.
	SlugWatchACLs = "GOOGLECALENDAR_ACL_WATCH"
	// SlugWatchCalendarList is the Composio tool slug for Watch Calendar List.
	SlugWatchCalendarList = "GOOGLECALENDAR_CALENDAR_LIST_WATCH"
	// SlugWatchEvents is the Composio tool slug for Watch Events.
	SlugWatchEvents = "GOOGLECALENDAR_EVENTS_WATCH"
	// SlugWatchSettings is the Composio tool slug for Watch Settings.
	SlugWatchSettings = "GOOGLECALENDAR_SETTINGS_WATCH"
)

// BatchEventsParams holds input parameters for [Client.BatchEvents] (GOOGLECALENDAR_BATCH_EVENTS).
type BatchEventsParams struct {
	// FailFast: If true, stop processing after the first batch containing any 4xx error (except 404 on DELETE).
	FailFast *bool `json:"fail_fast,omitzero"`
	// Operations: List of batch operations to execute.
	Operations []json.RawMessage `json:"operations"`
}

// BatchEvents executes GOOGLECALENDAR_BATCH_EVENTS (Batch Events).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) BatchEvents(ctx context.Context, in BatchEventsParams) (ToolResult, *composio.Response, error) {
	if len(in.Operations) == 0 {
		return ToolResult{}, nil, errors.New("calendar: operations is required")
	}
	return c.execute(ctx, SlugBatchEvents, in)
}

// ClearCalendarParams holds input parameters for [Client.ClearCalendar] (GOOGLECALENDAR_CLEAR_CALENDAR).
type ClearCalendarParams struct {
	// CalendarID: Primary calendar to clear: "`primary`" or the account's own email address.
	CalendarID string `json:"calendar_id"`
}

// ClearCalendar executes GOOGLECALENDAR_CLEAR_CALENDAR (Clear Calendar).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ClearCalendar(ctx context.Context, in ClearCalendarParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendar_id is required")
	}
	return c.execute(ctx, SlugClearCalendar, in)
}

// CreateCalendarParams holds input parameters for [Client.CreateCalendar] (GOOGLECALENDAR_CREATE_CALENDAR).
type CreateCalendarParams struct {
	// Summary: Title of the calendar.
	Summary string `json:"summary"`
	// Location: Geographic location of the calendar as free-form text.
	Location string `json:"location,omitzero"`
	// Timezone: The time zone of the calendar, specified as an IANA Time Zone Database name (e.g., 'America/New_York', 'Europe/London', 'Asia/Tokyo').
	Timezone string `json:"timezone,omitzero"`
	// Description: Description of the calendar.
	Description string `json:"description,omitzero"`
}

// CreateCalendar executes GOOGLECALENDAR_CREATE_CALENDAR (Create a new calendar).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateCalendar(ctx context.Context, in CreateCalendarParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Summary) == "" {
		return ToolResult{}, nil, errors.New("calendar: summary is required")
	}
	return c.execute(ctx, SlugCreateCalendar, in)
}

// CreateEventParams holds input parameters for [Client.CreateEvent] (GOOGLECALENDAR_CREATE_EVENT).
type CreateEventParams struct {
	// Summary: Summary (title) of the event.
	Summary string `json:"summary,omitzero"`
	// EndDate: Exclusive end date for an all-day event in YYYY-MM-DD format.
	EndDate string `json:"end_date,omitzero"`
	// Location: Geographic location of the event as free-form text.
	Location string `json:"location,omitzero"`
	// Timezone: IANA timezone name from the timezone database (e.g., 'America/New_York', 'Europe/London', 'Asia/Jerusalem', 'UTC').
	Timezone string `json:"timezone,omitzero"`
	// Attendees: List of attendees.
	Attendees []json.RawMessage `json:"attendees,omitzero"`
	// EventType: Type of the event, immutable post-creation.
	EventType string `json:"eventType,omitzero"`
	// Reminders: Input model for reminders.
	Reminders json.RawMessage `json:"reminders,omitzero"`
	// Recurrence: List of RRULE, EXRULE, RDATE, EXDATE lines for recurring events.
	Recurrence []string `json:"recurrence,omitzero"`
	// StartDate: Inclusive start date for an all-day event in YYYY-MM-DD format.
	StartDate string `json:"start_date,omitzero"`
	// Visibility: Event visibility: 'default', 'public', 'private', or 'confidential'.
	Visibility string `json:"visibility,omitzero"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendar_id,omitzero"`
	// Description: Description of the event.
	Description string `json:"description,omitzero"`
	// EndDatetime: Event end time in ISO 8601 format: YYYY-MM-DDTHH:MM:SS.
	EndDatetime string `json:"end_datetime,omitzero"`
	// SendUpdates: Options for who should receive notifications about event changes.
	SendUpdates string `json:"send_updates,omitzero"`
	// Transparency: 'opaque' (busy) or 'transparent' (available).
	Transparency string `json:"transparency,omitzero"`
	// StartDatetime: Event start time in ISO 8601 format: YYYY-MM-DDTHH:MM:SS.
	StartDatetime string `json:"start_datetime,omitzero"`
	// GuestsCanModify: If True, guests can modify the event.
	GuestsCanModify *bool `json:"guestsCanModify,omitzero"`
	// ExcludeOrganizer: If True, the organizer will NOT be added as an attendee.
	ExcludeOrganizer *bool `json:"exclude_organizer,omitzero"`
	// BirthdayProperties: Properties for birthday events.
	BirthdayProperties json.RawMessage `json:"birthdayProperties,omitzero"`
	// CreateMeetingRoom: Defaults to True.
	CreateMeetingRoom *bool `json:"create_meeting_room,omitzero"`
	// EventDurationHour: Number of hours for the event duration.
	EventDurationHour *int64 `json:"event_duration_hour,omitzero"`
	// ExtendedProperties: Extended properties of the event for storing custom metadata.
	ExtendedProperties json.RawMessage `json:"extended_properties,omitzero"`
	// FocusTimeProperties: Properties for focusTime events.
	FocusTimeProperties json.RawMessage `json:"focusTimeProperties,omitzero"`
	// GuestsCanInviteOthers: Whether attendees other than the organizer can invite others to the event.
	GuestsCanInviteOthers *bool `json:"guestsCanInviteOthers,omitzero"`
	// OutOfOfficeProperties: Properties for outOfOffice events.
	OutOfOfficeProperties json.RawMessage `json:"outOfOfficeProperties,omitzero"`
	// EventDurationMinutes: Duration in minutes (0-59 ONLY).
	EventDurationMinutes *int64 `json:"event_duration_minutes,omitzero"`
	// GuestsCanSeeOtherGuests: Whether attendees other than the organizer can see who the event's attendees are.
	GuestsCanSeeOtherGuests *bool `json:"guestsCanSeeOtherGuests,omitzero"`
	// WorkingLocationProperties: Properties for workingLocation events.
	WorkingLocationProperties json.RawMessage `json:"workingLocationProperties,omitzero"`
}

// CreateEvent executes GOOGLECALENDAR_CREATE_EVENT (Create Event).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateEvent(ctx context.Context, in CreateEventParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateEvent, in)
}

// DeleteACLParams holds input parameters for [Client.DeleteACL] (GOOGLECALENDAR_ACL_DELETE).
type DeleteACLParams struct {
	// RuleID: ACL rule identifier.
	RuleID string `json:"rule_id"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendar_id"`
}

// DeleteACL executes GOOGLECALENDAR_ACL_DELETE (Delete ACL Rule).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeleteACL(ctx context.Context, in DeleteACLParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RuleID) == "" {
		return ToolResult{}, nil, errors.New("calendar: rule_id is required")
	}
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendar_id is required")
	}
	return c.execute(ctx, SlugDeleteACL, in)
}

// DeleteCalendarParams holds input parameters for [Client.DeleteCalendar] (GOOGLECALENDAR_CALENDARS_DELETE).
type DeleteCalendarParams struct {
	// CalendarID: Calendar identifier for a secondary calendar you own or have delete permissions on.
	CalendarID string `json:"calendar_id"`
}

// DeleteCalendar executes GOOGLECALENDAR_CALENDARS_DELETE (Delete Calendar).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteCalendar(ctx context.Context, in DeleteCalendarParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendar_id is required")
	}
	return c.execute(ctx, SlugDeleteCalendar, in)
}

// DeleteCalendarListEntryParams holds input parameters for [Client.DeleteCalendarListEntry] (GOOGLECALENDAR_CALENDAR_LIST_DELETE).
type DeleteCalendarListEntryParams struct {
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendar_id"`
}

// DeleteCalendarListEntry executes GOOGLECALENDAR_CALENDAR_LIST_DELETE (Remove Calendar from List).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeleteCalendarListEntry(ctx context.Context, in DeleteCalendarListEntryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendar_id is required")
	}
	return c.execute(ctx, SlugDeleteCalendarListEntry, in)
}

// DeleteEventParams holds input parameters for [Client.DeleteEvent] (GOOGLECALENDAR_DELETE_EVENT).
type DeleteEventParams struct {
	// EventID: Unique identifier of the event to delete.
	EventID string `json:"event_id"`
	// CalendarID: Identifier of the Google Calendar (e.g., email address, specific ID, or 'primary' for the authenticated user's main calendar) from which...
	CalendarID string `json:"calendar_id,omitzero"`
	// SendUpdates: Options for who should receive notifications about event changes.
	SendUpdates string `json:"send_updates,omitzero"`
	// SendNotifications: Deprecated. Whether to send notifications about the deletion of the event. Note that some emails might still be sent.
	SendNotifications *bool `json:"send_notifications,omitzero"`
}

// DeleteEvent executes GOOGLECALENDAR_DELETE_EVENT (Delete event).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteEvent(ctx context.Context, in DeleteEventParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EventID) == "" {
		return ToolResult{}, nil, errors.New("calendar: event_id is required")
	}
	return c.execute(ctx, SlugDeleteEvent, in)
}

// DuplicateCalendarParams holds input parameters for [Client.DuplicateCalendar] (GOOGLECALENDAR_DUPLICATE_CALENDAR).
type DuplicateCalendarParams struct {
	// Summary: Title for the new Google Calendar to be created.
	Summary string `json:"summary"`
}

// DuplicateCalendar executes GOOGLECALENDAR_DUPLICATE_CALENDAR (Create a calendar).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DuplicateCalendar(ctx context.Context, in DuplicateCalendarParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Summary) == "" {
		return ToolResult{}, nil, errors.New("calendar: summary is required")
	}
	return c.execute(ctx, SlugDuplicateCalendar, in)
}

// FindEventParams holds input parameters for [Client.FindEvent] (GOOGLECALENDAR_FIND_EVENT).
type FindEventParams struct {
	// Query: Free-text search terms to find events.
	Query string `json:"query,omitzero"`
	// OrderBy: Order of events: 'startTime' (ascending by start time) or 'updated' (ascending by last modification time).
	OrderBy string `json:"order_by,omitzero"`
	// TimeMax: Upper bound (exclusive) for an event's start time to filter by.
	TimeMax string `json:"time_max,omitzero"`
	// TimeMin: Lower bound (exclusive) for an event's end time to filter by.
	TimeMin string `json:"time_min,omitzero"`
	// PageToken: Token from a previous response's `nextPageToken` to fetch the subsequent page of results.
	PageToken string `json:"page_token,omitzero"`
	// CalendarID: Identifier of the Google Calendar to query.
	CalendarID string `json:"calendar_id,omitzero"`
	// EventTypes: Event types to include.
	EventTypes []string `json:"event_types,omitzero"`
	// MaxResults: Maximum number of events per page (1-2500).
	MaxResults *int64 `json:"max_results,omitzero"`
	// UpdatedMin: Lower bound (exclusive) for an event's last modification time to filter by.
	UpdatedMin string `json:"updated_min,omitzero"`
	// ShowDeleted: Include events whose status is 'cancelled'.
	ShowDeleted *bool `json:"show_deleted,omitzero"`
	// SingleEvents: When true, recurring event series are expanded into their individual instances.
	SingleEvents *bool `json:"single_events,omitzero"`
}

// FindEvent executes GOOGLECALENDAR_FIND_EVENT (Find event).
func (c *Client) FindEvent(ctx context.Context, in FindEventParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugFindEvent, in)
}

// FindFreeSlotsParams holds input parameters for [Client.FindFreeSlots] (GOOGLECALENDAR_FIND_FREE_SLOTS).
type FindFreeSlotsParams struct {
	// Items: List of calendar identifiers to query for free/busy information.
	Items []string `json:"items,omitzero"`
	// TimeMax: End datetime for the query interval.
	TimeMax string `json:"time_max,omitzero"`
	// TimeMin: Start datetime for the query interval.
	TimeMin string `json:"time_min,omitzero"`
	// Timezone: IANA timezone identifier (e.g., 'America/New_York', 'Europe/London', 'Asia/Tokyo').
	Timezone string `json:"timezone,omitzero"`
	// GroupExpansionMax: Maximum calendar identifiers to return for a single group.
	GroupExpansionMax *int64 `json:"group_expansion_max,omitzero"`
	// CalendarExpansionMax: Maximum calendars for which FreeBusy information is provided.
	CalendarExpansionMax *int64 `json:"calendar_expansion_max,omitzero"`
}

// FindFreeSlots executes GOOGLECALENDAR_FIND_FREE_SLOTS (Find free slots).
func (c *Client) FindFreeSlots(ctx context.Context, in FindFreeSlotsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugFindFreeSlots, in)
}

// GetACLParams holds input parameters for [Client.GetACL] (GOOGLECALENDAR_ACL_GET).
type GetACLParams struct {
	// RuleID: ACL rule identifier.
	RuleID string `json:"rule_id"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendar_id"`
}

// GetACL executes GOOGLECALENDAR_ACL_GET (Get ACL Rule).
func (c *Client) GetACL(ctx context.Context, in GetACLParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RuleID) == "" {
		return ToolResult{}, nil, errors.New("calendar: rule_id is required")
	}
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendar_id is required")
	}
	return c.execute(ctx, SlugGetACL, in)
}

// GetCalendarParams holds input parameters for [Client.GetCalendar] (GOOGLECALENDAR_GET_CALENDAR).
type GetCalendarParams struct {
	// CalendarID: Identifier of the Google Calendar to retrieve.
	CalendarID string `json:"calendar_id,omitzero"`
}

// GetCalendar executes GOOGLECALENDAR_GET_CALENDAR (Get Google Calendar).
func (c *Client) GetCalendar(ctx context.Context, in GetCalendarParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetCalendar, in)
}

// GetCalendarListEntryParams holds input parameters for [Client.GetCalendarListEntry] (GOOGLECALENDAR_CALENDAR_LIST_GET).
type GetCalendarListEntryParams struct {
	// CalendarID: Required. The calendar identifier for the single calendar to retrieve. Use 'primary' for the primary calendar of the authenticated user,...
	CalendarID string `json:"calendarId"`
}

// GetCalendarListEntry executes GOOGLECALENDAR_CALENDAR_LIST_GET (Get Single Calendar by ID).
func (c *Client) GetCalendarListEntry(ctx context.Context, in GetCalendarListEntryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendarId is required")
	}
	return c.execute(ctx, SlugGetCalendarListEntry, in)
}

// GetCalendarProfileParams holds input parameters for [Client.GetCalendarProfile] (GOOGLECALENDAR_GET_CALENDAR_PROFILE).
type GetCalendarProfileParams struct {
}

// GetCalendarProfile executes GOOGLECALENDAR_GET_CALENDAR_PROFILE (Get Calendar Profile (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Google Calendar toolkit documentation. Prefer [Client.GetCalendarListEntry].
func (c *Client) GetCalendarProfile(ctx context.Context, in GetCalendarProfileParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetCalendarProfile, in)
}

// GetColorsParams holds input parameters for [Client.GetColors] (GOOGLECALENDAR_COLORS_GET).
type GetColorsParams struct {
}

// GetColors executes GOOGLECALENDAR_COLORS_GET (Get Color Definitions).
func (c *Client) GetColors(ctx context.Context, in GetColorsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetColors, in)
}

// GetCurrentDateTimeParams holds input parameters for [Client.GetCurrentDateTime] (GOOGLECALENDAR_GET_CURRENT_DATE_TIME).
type GetCurrentDateTimeParams struct {
	// Timezone: Timezone specification.
	Timezone string `json:"timezone,omitzero"`
}

// GetCurrentDateTime executes GOOGLECALENDAR_GET_CURRENT_DATE_TIME (Get current date and time).
func (c *Client) GetCurrentDateTime(ctx context.Context, in GetCurrentDateTimeParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetCurrentDateTime, in)
}

// GetCurrentUserParams holds input parameters for [Client.GetCurrentUser] (GOOGLECALENDAR_GET_CURRENT_USER).
type GetCurrentUserParams struct {
}

// GetCurrentUser executes GOOGLECALENDAR_GET_CURRENT_USER (Get Current Google Calendar User).
func (c *Client) GetCurrentUser(ctx context.Context, in GetCurrentUserParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetCurrentUser, in)
}

// GetEventParams holds input parameters for [Client.GetEvent] (GOOGLECALENDAR_EVENTS_GET).
type GetEventParams struct {
	// EventID: REQUIRED. The unique identifier of the specific event to retrieve. You must already know this ID (e.g., from a previous EVENTS_LIST call...
	EventID string `json:"event_id"`
	// TimeZone: Time zone used in the response.
	TimeZone string `json:"time_zone,omitzero"`
	// CalendarID: Identifier of the Google Calendar (e.g., email address, specific ID, or 'primary' for the authenticated user's main calendar) from which...
	CalendarID string `json:"calendar_id,omitzero"`
	// MaxAttendees: Maximum number of attendees to include in the response.
	MaxAttendees *int64 `json:"max_attendees,omitzero"`
}

// GetEvent executes GOOGLECALENDAR_EVENTS_GET (Get Event).
func (c *Client) GetEvent(ctx context.Context, in GetEventParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EventID) == "" {
		return ToolResult{}, nil, errors.New("calendar: event_id is required")
	}
	return c.execute(ctx, SlugGetEvent, in)
}

// GetSettingParams holds input parameters for [Client.GetSetting] (GOOGLECALENDAR_SETTINGS_GET).
type GetSettingParams struct {
	// Setting: The identifier of the user setting to retrieve.
	Setting string `json:"setting"`
}

// GetSetting executes GOOGLECALENDAR_SETTINGS_GET (Get Calendar Setting).
func (c *Client) GetSetting(ctx context.Context, in GetSettingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Setting) == "" {
		return ToolResult{}, nil, errors.New("calendar: setting is required")
	}
	return c.execute(ctx, SlugGetSetting, in)
}

// ImportEventParams holds input parameters for [Client.ImportEvent] (GOOGLECALENDAR_EVENTS_IMPORT).
type ImportEventParams struct {
	// End: The (exclusive) end time of the event.
	End json.RawMessage `json:"end"`
	// Start: The (inclusive) start time of the event.
	Start json.RawMessage `json:"start"`
	// Source: Source from which the event was created.
	Source json.RawMessage `json:"source,omitzero"`
	// Status: Status of the event.
	Status string `json:"status,omitzero"`
	// ColorID: The color of the event.
	ColorID string `json:"colorId,omitzero"`
	// ICalUid: Event unique identifier as defined in RFC5545.
	ICalUid string `json:"iCalUID"`
	// Summary: Title of the event.
	Summary string `json:"summary,omitzero"`
	// Location: Geographic location of the event as free-form text.
	Location string `json:"location,omitzero"`
	// Sequence: Sequence number as per iCalendar.
	Sequence *int64 `json:"sequence,omitzero"`
	// Attendees: The attendees of the event.
	Attendees []json.RawMessage `json:"attendees,omitzero"`
	// Reminders: Information about the event's reminders for the authenticated user.
	Reminders json.RawMessage `json:"reminders,omitzero"`
	// Recurrence: List of RRULE, EXRULE, RDATE and EXDATE lines for a recurring event, as specified in RFC5545.
	Recurrence []string `json:"recurrence,omitzero"`
	// Visibility: Visibility of the event.
	Visibility string `json:"visibility,omitzero"`
	// Attachments: File attachments for the event.
	Attachments []json.RawMessage `json:"attachments,omitzero"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendar_id,omitzero"`
	// Description: Description of the event.
	Description string `json:"description,omitzero"`
	// Transparency: Whether the event blocks time on the calendar.
	Transparency string `json:"transparency,omitzero"`
	// GuestsCanModify: Whether attendees other than the organizer can modify the event.
	GuestsCanModify *bool `json:"guestsCanModify,omitzero"`
	// ExtendedProperties: Extended properties of the event.
	ExtendedProperties json.RawMessage `json:"extendedProperties,omitzero"`
	// SupportsAttachments: Whether API client performing operation supports event attachments.
	SupportsAttachments *bool `json:"supportsAttachments,omitzero"`
	// ConferenceDataVersion: Version number of conference data supported by the API client.
	ConferenceDataVersion *int64 `json:"conferenceDataVersion,omitzero"`
	// GuestsCanInviteOthers: Whether attendees other than the organizer can invite others to the event.
	GuestsCanInviteOthers *bool `json:"guestsCanInviteOthers,omitzero"`
	// GuestsCanSeeOtherGuests: Whether attendees other than the organizer can see who the event's attendees are.
	GuestsCanSeeOtherGuests *bool `json:"guestsCanSeeOtherGuests,omitzero"`
}

// ImportEvent executes GOOGLECALENDAR_EVENTS_IMPORT (Import Event).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ImportEvent(ctx context.Context, in ImportEventParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.End); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("calendar: end is required")
	}
	if raw := bytes.TrimSpace(in.Start); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("calendar: start is required")
	}
	if strings.TrimSpace(in.ICalUid) == "" {
		return ToolResult{}, nil, errors.New("calendar: iCalUID is required")
	}
	return c.execute(ctx, SlugImportEvent, in)
}

// InsertACLParams holds input parameters for [Client.InsertACL] (GOOGLECALENDAR_ACL_INSERT).
type InsertACLParams struct {
	// Role: The role assigned to the scope.
	Role string `json:"role"`
	// Scope: The extent to which calendar access is granted by this ACL rule.
	Scope json.RawMessage `json:"scope"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendar_id"`
	// SendNotifications: Whether to send notifications about the calendar sharing change.
	SendNotifications *bool `json:"send_notifications,omitzero"`
}

// InsertACL executes GOOGLECALENDAR_ACL_INSERT (Create ACL Rule).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertACL(ctx context.Context, in InsertACLParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Role) == "" {
		return ToolResult{}, nil, errors.New("calendar: role is required")
	}
	if raw := bytes.TrimSpace(in.Scope); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("calendar: scope is required")
	}
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendar_id is required")
	}
	return c.execute(ctx, SlugInsertACL, in)
}

// InsertCalendarListEntryParams holds input parameters for [Client.InsertCalendarListEntry] (GOOGLECALENDAR_CALENDAR_LIST_INSERT).
type InsertCalendarListEntryParams struct {
	// ID: The identifier of the calendar to insert.
	ID string `json:"id"`
	// Hidden: Whether the calendar has been hidden from the list.
	Hidden *bool `json:"hidden,omitzero"`
	// ColorID: The color of the calendar.
	ColorID string `json:"colorId,omitzero"`
	// Selected: Whether the calendar is selected and visible in the calendar list.
	Selected *bool `json:"selected,omitzero"`
	// BackgroundColor: The background color of the calendar in the Web UI.
	BackgroundColor string `json:"backgroundColor,omitzero"`
	// ForegroundColor: The foreground color of the calendar in the Web UI.
	ForegroundColor string `json:"foregroundColor,omitzero"`
	// SummaryOverride: The summary that the authenticated user has set for this calendar.
	SummaryOverride string `json:"summaryOverride,omitzero"`
	// ColorRGBFormat: Whether to use the foregroundColor and backgroundColor fields to write the calendar colors (RGB).
	ColorRGBFormat *bool `json:"color_rgb_format,omitzero"`
	// DefaultReminders: The default reminders that the authenticated user has for this calendar.
	DefaultReminders []json.RawMessage `json:"defaultReminders,omitzero"`
	// NotificationSettings: The notifications that the authenticated user is receiving for this calendar.
	NotificationSettings json.RawMessage `json:"notificationSettings,omitzero"`
}

// InsertCalendarListEntry executes GOOGLECALENDAR_CALENDAR_LIST_INSERT (Insert Calendar into List).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertCalendarListEntry(ctx context.Context, in InsertCalendarListEntryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("calendar: id is required")
	}
	return c.execute(ctx, SlugInsertCalendarListEntry, in)
}

// ListACLsParams holds input parameters for [Client.ListACLs] (GOOGLECALENDAR_ACL_LIST).
type ListACLsParams struct {
	// PageToken: Token specifying which result page to return.
	PageToken string `json:"pageToken,omitzero"`
	// SyncToken: Token obtained from the nextSyncToken field returned on the last page of a previous list operation.
	SyncToken string `json:"syncToken,omitzero"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendarId"`
	// MaxResults: Maximum number of entries returned on one result page.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// ShowDeleted: Whether to include deleted ACLs in the result.
	ShowDeleted *bool `json:"showDeleted,omitzero"`
}

// ListACLs executes GOOGLECALENDAR_ACL_LIST (List ACL Rules).
func (c *Client) ListACLs(ctx context.Context, in ListACLsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendarId is required")
	}
	return c.execute(ctx, SlugListACLs, in)
}

// ListBuildingsParams holds input parameters for [Client.ListBuildings] (GOOGLECALENDAR_LIST_BUILDINGS).
type ListBuildingsParams struct {
	// Customer: The unique ID for the customer's Google Workspace account.
	Customer string `json:"customer,omitzero"`
	// PageToken: Token to specify the next page in the list.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of buildings to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
}

// ListBuildings executes GOOGLECALENDAR_LIST_BUILDINGS (List Buildings).
func (c *Client) ListBuildings(ctx context.Context, in ListBuildingsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListBuildings, in)
}

// ListCalendarResourcesParams holds input parameters for [Client.ListCalendarResources] (GOOGLECALENDAR_LIST_CALENDAR_RESOURCES).
type ListCalendarResourcesParams struct {
	// Query: Search query to filter calendar resources.
	Query string `json:"query,omitzero"`
	// OrderBy: Specifies sorting order for results.
	OrderBy string `json:"orderBy,omitzero"`
	// Customer: The unique ID for the customer's Google Workspace account.
	Customer string `json:"customer,omitzero"`
	// PageToken: Token for retrieving subsequent pages in paginated results.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of results to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
}

// ListCalendarResources executes GOOGLECALENDAR_LIST_CALENDAR_RESOURCES (List Calendar Resources).
func (c *Client) ListCalendarResources(ctx context.Context, in ListCalendarResourcesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListCalendarResources, in)
}

// ListCalendarsParams holds input parameters for [Client.ListCalendars] (GOOGLECALENDAR_LIST_CALENDARS).
type ListCalendarsParams struct {
	// PageToken: Token for the page of results to return, from a previous response.
	PageToken string `json:"page_token,omitzero"`
	// SyncToken: Sync token from a previous list request to get only changed entries; showDeleted, showHidden, and pageToken are ignored if provided.
	SyncToken string `json:"sync_token,omitzero"`
	// MaxResults: Maximum calendars to return on one page.
	MaxResults *int64 `json:"max_results,omitzero"`
	// ShowHidden: Include calendars not typically shown in the UI.
	ShowHidden *bool `json:"show_hidden,omitzero"`
	// ShowDeleted: Include deleted calendars in the result.
	ShowDeleted *bool `json:"show_deleted,omitzero"`
	// MinAccessRole: Minimum access role for returned calendars: 'freeBusyReader', 'reader', 'writerWithoutPrivateAccess', 'writer', or 'owner'.
	MinAccessRole string `json:"min_access_role,omitzero"`
}

// ListCalendars executes GOOGLECALENDAR_LIST_CALENDARS (List Google Calendars).
func (c *Client) ListCalendars(ctx context.Context, in ListCalendarsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListCalendars, in)
}

// ListEventInstancesParams holds input parameters for [Client.ListEventInstances] (GOOGLECALENDAR_EVENTS_INSTANCES).
type ListEventInstancesParams struct {
	// EventID: REQUIRED. The ID of the recurring event whose instances you want to retrieve. You must first use GOOGLECALENDAR_FIND_EVENT or...
	EventID string `json:"eventId"`
	// TimeMax: Upper bound (exclusive) for an event's start time to filter by.
	TimeMax string `json:"timeMax,omitzero"`
	// TimeMin: Lower bound (inclusive) for an event's end time to filter by.
	TimeMin string `json:"timeMin,omitzero"`
	// TimeZone: Time zone used in the response.
	TimeZone string `json:"timeZone,omitzero"`
	// PageToken: Token specifying which result page to return.
	PageToken string `json:"pageToken,omitzero"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendarId"`
	// MaxResults: Maximum number of events returned on one result page.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// ShowDeleted: Whether to include deleted events (with status equals "cancelled") in the result.
	ShowDeleted *bool `json:"showDeleted,omitzero"`
	// MaxAttendees: The maximum number of attendees to include in the response.
	MaxAttendees *int64 `json:"maxAttendees,omitzero"`
	// OriginalStart: The original start time of the instance in the result.
	OriginalStart string `json:"originalStart,omitzero"`
}

// ListEventInstances executes GOOGLECALENDAR_EVENTS_INSTANCES (Get Event Instances).
func (c *Client) ListEventInstances(ctx context.Context, in ListEventInstancesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EventID) == "" {
		return ToolResult{}, nil, errors.New("calendar: eventId is required")
	}
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendarId is required")
	}
	return c.execute(ctx, SlugListEventInstances, in)
}

// ListEventsParams holds input parameters for [Client.ListEvents] (GOOGLECALENDAR_EVENTS_LIST).
type ListEventsParams struct {
	// Query: Free text search terms to find events that match these terms in various fields.
	Query string `json:"query,omitzero"`
	// Fields: Google partial-response selector that limits which fields are returned.
	Fields string `json:"fields,omitzero"`
	// ICalUid: Specifies an event ID in the iCalendar format to be provided in the response.
	ICalUid string `json:"iCalUID,omitzero"`
	// OrderBy: The order of the events returned in the result.
	OrderBy string `json:"orderBy,omitzero"`
	// TimeMax: Upper bound (exclusive) for an event's start time to filter by.
	TimeMax string `json:"timeMax,omitzero"`
	// TimeMin: Lower bound (exclusive) for an event's end time to filter by.
	TimeMin string `json:"timeMin,omitzero"`
	// TimeZone: Time zone used in the response for formatting event times.
	TimeZone string `json:"timeZone,omitzero"`
	// PageToken: Opaque pagination token from a previous response's nextPageToken field.
	PageToken string `json:"pageToken,omitzero"`
	// SyncToken: Token from nextSyncToken to return only entries changed since the last list.
	SyncToken string `json:"syncToken,omitzero"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendarId,omitzero"`
	// EventTypes: Event types to return.
	EventTypes []string `json:"eventTypes,omitzero"`
	// MaxResults: Maximum number of events returned on one result page.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// UpdatedMin: Lower bound for an event's last modification time (RFC3339).
	UpdatedMin string `json:"updatedMin,omitzero"`
	// ShowDeleted: Include cancelled events (status="cancelled").
	ShowDeleted *bool `json:"showDeleted,omitzero"`
	// MaxAttendees: The maximum number of attendees to include in the response.
	MaxAttendees *int64 `json:"maxAttendees,omitzero"`
	// SingleEvents: Whether to expand recurring events into instances and only return single one-off events and instances of recurring events.
	SingleEvents *bool `json:"singleEvents,omitzero"`
	// AlwaysIncludeEmail: Deprecated and ignored.
	AlwaysIncludeEmail *bool `json:"alwaysIncludeEmail,omitzero"`
	// ShowHiddenInvitations: Whether to include hidden invitations in the result.
	ShowHiddenInvitations *bool `json:"showHiddenInvitations,omitzero"`
	// SharedExtendedProperty: Extended properties constraint specified as propertyName=value.
	SharedExtendedProperty string `json:"sharedExtendedProperty,omitzero"`
	// PrivateExtendedProperty: Extended properties constraint specified as propertyName=value.
	PrivateExtendedProperty string `json:"privateExtendedProperty,omitzero"`
}

// ListEvents executes GOOGLECALENDAR_EVENTS_LIST (List Events).
func (c *Client) ListEvents(ctx context.Context, in ListEventsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListEvents, in)
}

// ListEventsAllCalendarsParams holds input parameters for [Client.ListEventsAllCalendars] (GOOGLECALENDAR_EVENTS_LIST_ALL_CALENDARS).
type ListEventsAllCalendarsParams struct {
	// Q: Free text search terms to find events that match these terms in any field, except for extended properties.
	Q string `json:"q,omitzero"`
	// TimeMax: Upper bound (exclusive) for an event's start time to filter by.
	TimeMax string `json:"time_max"`
	// TimeMin: Lower bound (exclusive) for an event's end time to filter by.
	TimeMin string `json:"time_min"`
	// EventTypes: Event types to return.
	EventTypes []string `json:"event_types,omitzero"`
	// CalendarIDs: Optional list of up to 50 specific calendar IDs to query.
	CalendarIDs []string `json:"calendar_ids,omitzero"`
	// ShowDeleted: Whether to include deleted events (with status equals 'cancelled') in the result.
	ShowDeleted *bool `json:"show_deleted,omitzero"`
	// SingleEvents: Whether to expand recurring events into instances and only return single one-off events and instances of recurring events.
	SingleEvents *bool `json:"single_events,omitzero"`
	// ResponseDetail: Level of detail in the response.
	ResponseDetail string `json:"response_detail,omitzero"`
	// MaxResultsPerCalendar: Maximum number of events requested per API page for each calendar, from 1 to 2500.
	MaxResultsPerCalendar *int64 `json:"max_results_per_calendar,omitzero"`
}

// ListEventsAllCalendars executes GOOGLECALENDAR_EVENTS_LIST_ALL_CALENDARS (List Events from All Calendars).
func (c *Client) ListEventsAllCalendars(ctx context.Context, in ListEventsAllCalendarsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TimeMax) == "" {
		return ToolResult{}, nil, errors.New("calendar: time_max is required")
	}
	if strings.TrimSpace(in.TimeMin) == "" {
		return ToolResult{}, nil, errors.New("calendar: time_min is required")
	}
	return c.execute(ctx, SlugListEventsAllCalendars, in)
}

// ListSettingsParams holds input parameters for [Client.ListSettings] (GOOGLECALENDAR_SETTINGS_LIST).
type ListSettingsParams struct {
	// PageToken: Token specifying which result page to return.
	PageToken string `json:"pageToken,omitzero"`
	// SyncToken: Token obtained from the nextSyncToken field returned on the last page of results from the previous list request.
	SyncToken string `json:"syncToken,omitzero"`
	// MaxResults: Maximum number of entries returned on one result page.
	MaxResults *int64 `json:"maxResults,omitzero"`
}

// ListSettings executes GOOGLECALENDAR_SETTINGS_LIST (List Settings).
func (c *Client) ListSettings(ctx context.Context, in ListSettingsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListSettings, in)
}

// ListSettingsLegacyParams holds input parameters for [Client.ListSettingsLegacy] (GOOGLECALENDAR_LIST_SETTINGS).
type ListSettingsLegacyParams struct {
	// PageToken: Token for pagination to retrieve subsequent result pages.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of settings to return.
	MaxResults *int64 `json:"maxResults,omitzero"`
}

// ListSettingsLegacy executes GOOGLECALENDAR_LIST_SETTINGS (List Calendar Settings (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Google Calendar toolkit documentation. Prefer [Client.ListSettings].
func (c *Client) ListSettingsLegacy(ctx context.Context, in ListSettingsLegacyParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListSettingsLegacy, in)
}

// MoveEventParams holds input parameters for [Client.MoveEvent] (GOOGLECALENDAR_EVENTS_MOVE).
type MoveEventParams struct {
	// EventID: Event identifier.
	EventID string `json:"event_id"`
	// CalendarID: Calendar identifier of the source calendar.
	CalendarID string `json:"calendar_id"`
	// Destination: Calendar identifier of the destination calendar.
	Destination string `json:"destination"`
	// SendUpdates: Options for who should receive notifications about event changes.
	SendUpdates string `json:"send_updates,omitzero"`
}

// MoveEvent executes GOOGLECALENDAR_EVENTS_MOVE (Move Event).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) MoveEvent(ctx context.Context, in MoveEventParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EventID) == "" {
		return ToolResult{}, nil, errors.New("calendar: event_id is required")
	}
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendar_id is required")
	}
	if strings.TrimSpace(in.Destination) == "" {
		return ToolResult{}, nil, errors.New("calendar: destination is required")
	}
	return c.execute(ctx, SlugMoveEvent, in)
}

// PatchACLParams holds input parameters for [Client.PatchACL] (GOOGLECALENDAR_ACL_PATCH).
type PatchACLParams struct {
	// Role: The role assigned to the scope.
	Role string `json:"role,omitzero"`
	// Scope: The extent to which calendar access is granted by this ACL rule.
	Scope json.RawMessage `json:"scope,omitzero"`
	// RuleID: ACL rule identifier of an existing rule.
	RuleID string `json:"rule_id"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendar_id"`
	// SendNotifications: Whether to send notifications about the calendar sharing change.
	SendNotifications *bool `json:"send_notifications,omitzero"`
}

// PatchACL executes GOOGLECALENDAR_ACL_PATCH (Patch ACL Rule).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) PatchACL(ctx context.Context, in PatchACLParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RuleID) == "" {
		return ToolResult{}, nil, errors.New("calendar: rule_id is required")
	}
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendar_id is required")
	}
	return c.execute(ctx, SlugPatchACL, in)
}

// PatchCalendarParams holds input parameters for [Client.PatchCalendar] (GOOGLECALENDAR_PATCH_CALENDAR).
type PatchCalendarParams struct {
	// Summary: New title for the calendar; cannot be an empty string when provided.
	Summary string `json:"summary,omitzero"`
	// Location: New geographic location of the calendar (e.g., 'Paris, France').
	Location string `json:"location,omitzero"`
	// Timezone: New IANA Time Zone Database name for the calendar (e.g., 'Europe/Zurich', 'America/New_York').
	Timezone string `json:"timezone,omitzero"`
	// CalendarID: The unique identifier of the Google Calendar to update.
	CalendarID string `json:"calendar_id"`
	// Description: New description for the calendar.
	Description string `json:"description,omitzero"`
}

// PatchCalendar executes GOOGLECALENDAR_PATCH_CALENDAR (Patch Calendar).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) PatchCalendar(ctx context.Context, in PatchCalendarParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendar_id is required")
	}
	return c.execute(ctx, SlugPatchCalendar, in)
}

// PatchCalendarListEntryParams holds input parameters for [Client.PatchCalendarListEntry] (GOOGLECALENDAR_CALENDAR_LIST_PATCH).
type PatchCalendarListEntryParams struct {
	// Hidden: Whether calendar is hidden.
	Hidden *bool `json:"hidden,omitzero"`
	// ColorID: ID for calendar color from colors endpoint.
	ColorID string `json:"colorId,omitzero"`
	// Selected: Whether calendar content shows in UI.
	Selected *bool `json:"selected,omitzero"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendar_id"`
	// ColorRGBFormat: Whether to use RGB for foreground/background colors.
	ColorRGBFormat *bool `json:"colorRgbFormat,omitzero"`
	// BackgroundColor: Hex color for calendar background.
	BackgroundColor string `json:"backgroundColor,omitzero"`
	// ForegroundColor: Hex color for calendar foreground.
	ForegroundColor string `json:"foregroundColor,omitzero"`
	// SummaryOverride: User-set summary for the calendar.
	SummaryOverride string `json:"summaryOverride,omitzero"`
	// DefaultReminders: List of default reminders.
	DefaultReminders []json.RawMessage `json:"defaultReminders,omitzero"`
	// NotificationSettings: Notification settings for the calendar.
	NotificationSettings json.RawMessage `json:"notificationSettings,omitzero"`
}

// PatchCalendarListEntry executes GOOGLECALENDAR_CALENDAR_LIST_PATCH (Patch Calendar List Entry).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) PatchCalendarListEntry(ctx context.Context, in PatchCalendarListEntryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendar_id is required")
	}
	return c.execute(ctx, SlugPatchCalendarListEntry, in)
}

// PatchEventParams holds input parameters for [Client.PatchEvent] (GOOGLECALENDAR_PATCH_EVENT).
type PatchEventParams struct {
	// Source: Input model for event source.
	Source json.RawMessage `json:"source,omitzero"`
	// Status: Status of the event.
	Status string `json:"status,omitzero"`
	// Summary: New title for the event.
	Summary string `json:"summary,omitzero"`
	// ColorID: Color ID for the event (1-11).
	ColorID string `json:"color_id,omitzero"`
	// EndTime: New end time (RFC3339 timestamp, e.g., '2024-07-01T11:00:00-07:00').
	EndTime string `json:"end_time,omitzero"`
	// EventID: The unique technical identifier of the event to update.
	EventID string `json:"event_id"`
	// Location: New geographic location (physical address or virtual meeting link).
	Location string `json:"location,omitzero"`
	// Sequence: Sequence number as per iCalendar specification.
	Sequence *int64 `json:"sequence,omitzero"`
	// Timezone: IANA Time Zone Database name for start/end times (e.g., 'America/Los_Angeles').
	Timezone string `json:"timezone,omitzero"`
	// Attendees: List of valid email addresses for attendees (e.g., 'user@example.com').
	Attendees []string `json:"attendees,omitzero"`
	// Reminders: Input model for reminders.
	Reminders json.RawMessage `json:"reminders,omitzero"`
	// Recurrence: RRULE, EXRULE, RDATE and EXDATE lines per RFC5545 for recurring events.
	Recurrence []string `json:"recurrence,omitzero"`
	// StartTime: New start time (RFC3339 timestamp, e.g., '2024-07-01T10:00:00-07:00').
	StartTime string `json:"start_time,omitzero"`
	// Visibility: Visibility of the event.
	Visibility string `json:"visibility,omitzero"`
	// Attachments: File attachments (max 25).
	Attachments []json.RawMessage `json:"attachments,omitzero"`
	// CalendarID: Identifier of the calendar.
	CalendarID string `json:"calendar_id"`
	// Description: New description for the event; can include HTML.
	Description string `json:"description,omitzero"`
	// SendUpdates: Whether to send update notifications to attendees.
	SendUpdates string `json:"send_updates,omitzero"`
	// Transparency: Whether the event blocks time on the calendar.
	Transparency string `json:"transparency,omitzero"`
	// MaxAttendees: Maximum attendees in response; does not affect invited count.
	MaxAttendees *int64 `json:"max_attendees,omitzero"`
	// RsvpResponse: RSVP response status for the authenticated user.
	RsvpResponse string `json:"rsvp_response,omitzero"`
	// ConferenceData: Input model for conference data.
	ConferenceData json.RawMessage `json:"conference_data,omitzero"`
	// AttendeesOmitted: Whether attendees may have been omitted from the event's representation.
	AttendeesOmitted *bool `json:"attendees_omitted,omitzero"`
	// GuestsCanModify: Whether attendees other than the organizer can modify the event (default: false).
	GuestsCanModify *bool `json:"guests_can_modify,omitzero"`
	// AnyoneCanAddSelf: Whether anyone can invite themselves to the event (default: false).
	AnyoneCanAddSelf *bool `json:"anyone_can_add_self,omitzero"`
	// ExtendedProperties: Input model for extended properties.
	ExtendedProperties json.RawMessage `json:"extended_properties,omitzero"`
	// SupportsAttachments: Client application supports event attachments.
	SupportsAttachments *bool `json:"supports_attachments,omitzero"`
	// FocusTimeProperties: Input model for focus time properties.
	FocusTimeProperties json.RawMessage `json:"focus_time_properties,omitzero"`
	// ConferenceDataVersion: API client's conference data support version.
	ConferenceDataVersion *int64 `json:"conference_data_version,omitzero"`
	// GuestsCanInviteOthers: Whether attendees other than the organizer can invite others (default: true).
	GuestsCanInviteOthers *bool `json:"guests_can_invite_others,omitzero"`
	// OutOfOfficeProperties: Input model for out-of-office properties.
	OutOfOfficeProperties json.RawMessage `json:"out_of_office_properties,omitzero"`
	// GuestsCanSeeOtherGuests: Whether attendees can see who the event's attendees are (default: true).
	GuestsCanSeeOtherGuests *bool `json:"guests_can_see_other_guests,omitzero"`
	// WorkingLocationProperties: Input model for working location properties.
	WorkingLocationProperties json.RawMessage `json:"working_location_properties,omitzero"`
}

// PatchEvent executes GOOGLECALENDAR_PATCH_EVENT (Patch Event).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) PatchEvent(ctx context.Context, in PatchEventParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EventID) == "" {
		return ToolResult{}, nil, errors.New("calendar: event_id is required")
	}
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendar_id is required")
	}
	return c.execute(ctx, SlugPatchEvent, in)
}

// QueryFreeBusyParams holds input parameters for [Client.QueryFreeBusy] (GOOGLECALENDAR_FREE_BUSY_QUERY).
type QueryFreeBusyParams struct {
	// Items: List of calendars and/or groups to query.
	Items []json.RawMessage `json:"items"`
	// TimeMax: The end of the interval for the query formatted as per RFC3339.
	TimeMax string `json:"timeMax"`
	// TimeMin: The start of the interval for the query formatted as per RFC3339.
	TimeMin string `json:"timeMin"`
	// TimeZone: Time zone used in the response.
	TimeZone string `json:"timeZone,omitzero"`
	// GroupExpansionMax: Maximal number of calendar identifiers to be provided for a single group.
	GroupExpansionMax *int64 `json:"groupExpansionMax,omitzero"`
	// CalendarExpansionMax: Maximal number of calendars for which FreeBusy information is to be provided.
	CalendarExpansionMax *int64 `json:"calendarExpansionMax,omitzero"`
}

// QueryFreeBusy executes GOOGLECALENDAR_FREE_BUSY_QUERY (Query Calendar Availability).
func (c *Client) QueryFreeBusy(ctx context.Context, in QueryFreeBusyParams) (ToolResult, *composio.Response, error) {
	if in.Items == nil {
		return ToolResult{}, nil, errors.New("calendar: items is required")
	}
	if strings.TrimSpace(in.TimeMax) == "" {
		return ToolResult{}, nil, errors.New("calendar: timeMax is required")
	}
	if strings.TrimSpace(in.TimeMin) == "" {
		return ToolResult{}, nil, errors.New("calendar: timeMin is required")
	}
	return c.execute(ctx, SlugQueryFreeBusy, in)
}

// QuickAddEventParams holds input parameters for [Client.QuickAddEvent] (GOOGLECALENDAR_QUICK_ADD).
type QuickAddEventParams struct {
	// Text: Required natural language input describing the event.
	Text string `json:"text"`
	// CalendarID: Identifier of the calendar for the event.
	CalendarID string `json:"calendar_id,omitzero"`
	// SendUpdates: Controls whether email notifications about the event creation are sent to attendees.
	SendUpdates string `json:"send_updates,omitzero"`
}

// QuickAddEvent executes GOOGLECALENDAR_QUICK_ADD (Quick Add Event).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) QuickAddEvent(ctx context.Context, in QuickAddEventParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Text) == "" {
		return ToolResult{}, nil, errors.New("calendar: text is required")
	}
	return c.execute(ctx, SlugQuickAddEvent, in)
}

// RemoveAttendeeParams holds input parameters for [Client.RemoveAttendee] (GOOGLECALENDAR_REMOVE_ATTENDEE).
type RemoveAttendeeParams struct {
	// EventID: Unique identifier of the event.
	EventID string `json:"event_id"`
	// CalendarID: Identifier of the Google Calendar to which the event belongs; 'primary' signifies the user's main calendar.
	CalendarID string `json:"calendar_id,omitzero"`
	// AttendeeEmail: Email address of the attendee to remove.
	AttendeeEmail string `json:"attendee_email"`
}

// RemoveAttendee executes GOOGLECALENDAR_REMOVE_ATTENDEE (Remove attendee from event).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RemoveAttendee(ctx context.Context, in RemoveAttendeeParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EventID) == "" {
		return ToolResult{}, nil, errors.New("calendar: event_id is required")
	}
	if strings.TrimSpace(in.AttendeeEmail) == "" {
		return ToolResult{}, nil, errors.New("calendar: attendee_email is required")
	}
	return c.execute(ctx, SlugRemoveAttendee, in)
}

// StopChannelParams holds input parameters for [Client.StopChannel] (GOOGLECALENDAR_CHANNELS_STOP).
type StopChannelParams struct {
	// ID: A UUID or similar unique string that identifies this channel.
	ID string `json:"id"`
	// Token: An arbitrary string delivered to the target address with each notification delivered over this channel.
	Token string `json:"token,omitzero"`
	// ResourceID: An opaque ID that identifies the resource being watched on this channel.
	ResourceID string `json:"resourceId"`
}

// StopChannel executes GOOGLECALENDAR_CHANNELS_STOP (Stop Channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) StopChannel(ctx context.Context, in StopChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("calendar: id is required")
	}
	if strings.TrimSpace(in.ResourceID) == "" {
		return ToolResult{}, nil, errors.New("calendar: resourceId is required")
	}
	return c.execute(ctx, SlugStopChannel, in)
}

// SyncEventsParams holds input parameters for [Client.SyncEvents] (GOOGLECALENDAR_SYNC_EVENTS).
type SyncEventsParams struct {
	// PageToken: Token for paginating results, from a previous response's `nextPageToken`.
	PageToken string `json:"page_token,omitzero"`
	// SyncToken: Token for incremental sync, retrieving only changes since issued.
	SyncToken string `json:"sync_token,omitzero"`
	// CalendarID: Google Calendar identifier; 'primary' refers to the authenticated user's main calendar.
	CalendarID string `json:"calendar_id,omitzero"`
	// EventTypes: Filters events by specified types (e.g., 'default', 'focusTime', 'outOfOffice', 'workingLocation').
	EventTypes []string `json:"event_types,omitzero"`
	// MaxResults: Max events per page (max 2500); Google Calendar's default is used if unspecified.
	MaxResults *int64 `json:"max_results,omitzero"`
	// SingleEvents: If True, expands recurring events into individual instances (excluding master event); otherwise, Google's default handling applies.
	SingleEvents *bool `json:"single_events,omitzero"`
}

// SyncEvents executes GOOGLECALENDAR_SYNC_EVENTS (Sync Events (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Google Calendar toolkit documentation. Prefer [Client.ListEvents].
func (c *Client) SyncEvents(ctx context.Context, in SyncEventsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugSyncEvents, in)
}

// UpdateACLParams holds input parameters for [Client.UpdateACL] (GOOGLECALENDAR_ACL_UPDATE).
type UpdateACLParams struct {
	// Role: The role assigned to the scope.
	Role string `json:"role"`
	// RuleID: ACL rule identifier.
	RuleID string `json:"rule_id"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendar_id"`
	// SendNotifications: Whether to send notifications about the calendar sharing change.
	SendNotifications *bool `json:"send_notifications,omitzero"`
}

// UpdateACL executes GOOGLECALENDAR_ACL_UPDATE (Update ACL Rule).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateACL(ctx context.Context, in UpdateACLParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Role) == "" {
		return ToolResult{}, nil, errors.New("calendar: role is required")
	}
	if strings.TrimSpace(in.RuleID) == "" {
		return ToolResult{}, nil, errors.New("calendar: rule_id is required")
	}
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendar_id is required")
	}
	return c.execute(ctx, SlugUpdateACL, in)
}

// UpdateCalendarParams holds input parameters for [Client.UpdateCalendar] (GOOGLECALENDAR_CALENDARS_UPDATE).
type UpdateCalendarParams struct {
	// Summary: Title of the calendar.
	Summary string `json:"summary"`
	// Location: Geographic location of the calendar as free-form text.
	Location string `json:"location,omitzero"`
	// TimeZone: The time zone of the calendar.
	TimeZone string `json:"timeZone,omitzero"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendarId"`
	// Description: Description of the calendar.
	Description string `json:"description,omitzero"`
}

// UpdateCalendar executes GOOGLECALENDAR_CALENDARS_UPDATE (Update Calendar).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateCalendar(ctx context.Context, in UpdateCalendarParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Summary) == "" {
		return ToolResult{}, nil, errors.New("calendar: summary is required")
	}
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendarId is required")
	}
	return c.execute(ctx, SlugUpdateCalendar, in)
}

// UpdateCalendarListEntryParams holds input parameters for [Client.UpdateCalendarListEntry] (GOOGLECALENDAR_CALENDAR_LIST_UPDATE).
type UpdateCalendarListEntryParams struct {
	// Hidden: Whether calendar is hidden.
	Hidden *bool `json:"hidden,omitzero"`
	// ColorID: ID for calendar color from colors endpoint.
	ColorID string `json:"colorId,omitzero"`
	// Selected: Whether calendar content shows in UI.
	Selected *bool `json:"selected,omitzero"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendar_id"`
	// ColorRGBFormat: Whether to use RGB for foreground/background colors.
	ColorRGBFormat *bool `json:"colorRgbFormat,omitzero"`
	// BackgroundColor: Hex color for calendar background.
	BackgroundColor string `json:"backgroundColor,omitzero"`
	// ForegroundColor: Hex color for calendar foreground.
	ForegroundColor string `json:"foregroundColor,omitzero"`
	// SummaryOverride: User-set summary for the calendar.
	SummaryOverride string `json:"summaryOverride,omitzero"`
	// DefaultReminders: List of default reminders.
	DefaultReminders []json.RawMessage `json:"defaultReminders,omitzero"`
	// NotificationSettings: Notification settings for the calendar.
	NotificationSettings json.RawMessage `json:"notificationSettings,omitzero"`
}

// UpdateCalendarListEntry executes GOOGLECALENDAR_CALENDAR_LIST_UPDATE (Update Calendar List Entry).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateCalendarListEntry(ctx context.Context, in UpdateCalendarListEntryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendar_id is required")
	}
	return c.execute(ctx, SlugUpdateCalendarListEntry, in)
}

// UpdateEventParams holds input parameters for [Client.UpdateEvent] (GOOGLECALENDAR_UPDATE_EVENT).
type UpdateEventParams struct {
	// Summary: Summary (title) of the event.
	Summary string `json:"summary,omitzero"`
	// EventID: REQUIRED. The unique identifier of the event to update. This parameter is MANDATORY - events cannot be updated by title, date, or other...
	EventID string `json:"event_id"`
	// Location: Geographic location of the event as free-form text.
	Location string `json:"location,omitzero"`
	// Timezone: IANA timezone name from the timezone database (e.g., 'America/New_York', 'Europe/London', 'Asia/Jerusalem', 'UTC').
	Timezone string `json:"timezone,omitzero"`
	// Attendees: List of attendees.
	Attendees []json.RawMessage `json:"attendees,omitzero"`
	// EventType: Type of the event, immutable post-creation.
	EventType string `json:"eventType,omitzero"`
	// Recurrence: List of RRULE, EXRULE, RDATE, EXDATE lines for recurring events.
	Recurrence []string `json:"recurrence,omitzero"`
	// Visibility: Event visibility: 'default', 'public', 'private', or 'confidential'.
	Visibility string `json:"visibility,omitzero"`
	// CalendarID: Identifier of the Google Calendar where the event resides.
	CalendarID string `json:"calendar_id,omitzero"`
	// Description: Description of the event.
	Description string `json:"description,omitzero"`
	// EndDatetime: Event end time in ISO 8601 format: YYYY-MM-DDTHH:MM:SS.
	EndDatetime string `json:"end_datetime,omitzero"`
	// SendUpdates: Options for who should receive notifications about event changes.
	SendUpdates string `json:"send_updates,omitzero"`
	// Transparency: 'opaque' (busy) or 'transparent' (available).
	Transparency string `json:"transparency,omitzero"`
	// StartDatetime: REQUIRED. Event start time in ISO 8601 format: YYYY-MM-DDTHH:MM:SS. IMPORTANT: Natural language expressions like 'tomorrow', 'next...
	StartDatetime string `json:"start_datetime"`
	// GuestsCanModify: If True, guests can modify the event.
	GuestsCanModify *bool `json:"guestsCanModify,omitzero"`
	// BirthdayProperties: Properties for birthday events.
	BirthdayProperties json.RawMessage `json:"birthdayProperties,omitzero"`
	// CreateMeetingRoom: Defaults to True.
	CreateMeetingRoom *bool `json:"create_meeting_room,omitzero"`
	// EventDurationHour: Number of hours for the event duration.
	EventDurationHour *int64 `json:"event_duration_hour,omitzero"`
	// ExtendedProperties: Extended properties of the event for storing custom metadata.
	ExtendedProperties json.RawMessage `json:"extended_properties,omitzero"`
	// FocusTimeProperties: Properties for focusTime events.
	FocusTimeProperties json.RawMessage `json:"focusTimeProperties,omitzero"`
	// GuestsCanInviteOthers: Whether attendees other than the organizer can invite others to the event.
	GuestsCanInviteOthers *bool `json:"guestsCanInviteOthers,omitzero"`
	// OutOfOfficeProperties: Properties for outOfOffice events.
	OutOfOfficeProperties json.RawMessage `json:"outOfOfficeProperties,omitzero"`
	// EventDurationMinutes: Duration in minutes (0-59 ONLY).
	EventDurationMinutes *int64 `json:"event_duration_minutes,omitzero"`
	// GuestsCanSeeOtherGuests: Whether attendees other than the organizer can see who the event's attendees are.
	GuestsCanSeeOtherGuests *bool `json:"guestsCanSeeOtherGuests,omitzero"`
	// WorkingLocationProperties: Properties for workingLocation events.
	WorkingLocationProperties json.RawMessage `json:"workingLocationProperties,omitzero"`
}

// UpdateEvent executes GOOGLECALENDAR_UPDATE_EVENT (Update Google event).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateEvent(ctx context.Context, in UpdateEventParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EventID) == "" {
		return ToolResult{}, nil, errors.New("calendar: event_id is required")
	}
	if strings.TrimSpace(in.StartDatetime) == "" {
		return ToolResult{}, nil, errors.New("calendar: start_datetime is required")
	}
	return c.execute(ctx, SlugUpdateEvent, in)
}

// WatchACLsParams holds input parameters for [Client.WatchACLs] (GOOGLECALENDAR_ACL_WATCH).
type WatchACLsParams struct {
	// ID: A UUID or similar unique string that identifies this channel.
	ID string `json:"id"`
	// Type: The type of delivery mechanism used for this channel.
	Type string `json:"type,omitzero"`
	// Token: An arbitrary string delivered to the target address with each notification delivered over this channel.
	Token string `json:"token,omitzero"`
	// Params: Additional parameters controlling delivery channel behavior.
	Params json.RawMessage `json:"params,omitzero"`
	// Address: The address where notifications are delivered for this channel.
	Address string `json:"address"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendarId"`
}

// WatchACLs executes GOOGLECALENDAR_ACL_WATCH (Watch ACL Changes).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) WatchACLs(ctx context.Context, in WatchACLsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("calendar: id is required")
	}
	if strings.TrimSpace(in.Address) == "" {
		return ToolResult{}, nil, errors.New("calendar: address is required")
	}
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendarId is required")
	}
	return c.execute(ctx, SlugWatchACLs, in)
}

// WatchCalendarListParams holds input parameters for [Client.WatchCalendarList] (GOOGLECALENDAR_CALENDAR_LIST_WATCH).
type WatchCalendarListParams struct {
	// ID: A UUID or similar unique string that identifies this channel.
	ID string `json:"id"`
	// Type: The type of delivery mechanism used for this channel.
	Type string `json:"type"`
	// Token: An arbitrary string delivered to the target address with each notification.
	Token string `json:"token,omitzero"`
	// Params: Additional parameters controlling delivery channel behavior.
	Params json.RawMessage `json:"params,omitzero"`
	// Address: The HTTPS URL where notifications are delivered for this channel.
	Address string `json:"address"`
	// Expiration: Unix timestamp in milliseconds indicating when the API should stop sending notifications.
	Expiration *int64 `json:"expiration,omitzero"`
}

// WatchCalendarList executes GOOGLECALENDAR_CALENDAR_LIST_WATCH (Watch Calendar List).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) WatchCalendarList(ctx context.Context, in WatchCalendarListParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("calendar: id is required")
	}
	if strings.TrimSpace(in.Type) == "" {
		return ToolResult{}, nil, errors.New("calendar: type is required")
	}
	if strings.TrimSpace(in.Address) == "" {
		return ToolResult{}, nil, errors.New("calendar: address is required")
	}
	return c.execute(ctx, SlugWatchCalendarList, in)
}

// WatchEventsParams holds input parameters for [Client.WatchEvents] (GOOGLECALENDAR_EVENTS_WATCH).
type WatchEventsParams struct {
	// ID: A UUID or similar unique string that identifies this channel.
	ID string `json:"id"`
	// Type: The type of delivery mechanism used for this channel.
	Type string `json:"type,omitzero"`
	// Token: An arbitrary string delivered to the target address with each notification delivered over this channel.
	Token string `json:"token,omitzero"`
	// Params: Additional parameters controlling delivery channel behavior.
	Params json.RawMessage `json:"params,omitzero"`
	// Address: The address where notifications are delivered for this channel.
	Address string `json:"address"`
	// Payload: A Boolean value to indicate whether payload is wanted.
	Payload *bool `json:"payload,omitzero"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendarId"`
}

// WatchEvents executes GOOGLECALENDAR_EVENTS_WATCH (Watch Events).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) WatchEvents(ctx context.Context, in WatchEventsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("calendar: id is required")
	}
	if strings.TrimSpace(in.Address) == "" {
		return ToolResult{}, nil, errors.New("calendar: address is required")
	}
	if strings.TrimSpace(in.CalendarID) == "" {
		return ToolResult{}, nil, errors.New("calendar: calendarId is required")
	}
	return c.execute(ctx, SlugWatchEvents, in)
}

// WatchSettingsParams holds input parameters for [Client.WatchSettings] (GOOGLECALENDAR_SETTINGS_WATCH).
type WatchSettingsParams struct {
	// ID: A UUID or similar unique string that identifies this channel.
	ID string `json:"id"`
	// Type: The type of delivery mechanism used for this channel.
	Type string `json:"type"`
	// Token: An arbitrary string delivered to the target address with each notification delivered over this channel.
	Token string `json:"token,omitzero"`
	// Params: Additional parameters controlling delivery channel behavior.
	Params json.RawMessage `json:"params,omitzero"`
	// Address: The address where notifications are delivered for this channel.
	Address string `json:"address"`
	// Expiration: Unix timestamp in milliseconds specifying when the API should stop sending notifications for this channel.
	Expiration *int64 `json:"expiration,omitzero"`
}

// WatchSettings executes GOOGLECALENDAR_SETTINGS_WATCH (Watch Settings).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) WatchSettings(ctx context.Context, in WatchSettingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("calendar: id is required")
	}
	if strings.TrimSpace(in.Type) == "" {
		return ToolResult{}, nil, errors.New("calendar: type is required")
	}
	if strings.TrimSpace(in.Address) == "" {
		return ToolResult{}, nil, errors.New("calendar: address is required")
	}
	return c.execute(ctx, SlugWatchSettings, in)
}
