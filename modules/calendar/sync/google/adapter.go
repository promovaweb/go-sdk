package google

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	gcal "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
	"github.com/promovaweb/go-sdk/modules/calendar"
)

const (
	localDateTimeLayout = "2006-01-02T15:04:05"
	dateOnlyLayout      = "2006-01-02"
)

// composioExecutor is the subset of *gcal.Client used by ComposioAdapter.
// Keeping it as an internal interface enables 100% offline unit tests without
// coupling to HTTP transport.
type composioExecutor interface {
	CreateEvent(ctx context.Context, in gcal.CreateEventParams) (gcal.ToolResult, error)
	UpdateEvent(ctx context.Context, in gcal.UpdateEventParams) (gcal.ToolResult, error)
	DeleteEvent(ctx context.Context, in gcal.DeleteEventParams) (gcal.ToolResult, error)
	ListEvents(ctx context.Context, in gcal.ListEventsParams) (gcal.ToolResult, error)
}

type gcalClientExecutor struct {
	client *gcal.Client
}

func (e gcalClientExecutor) CreateEvent(ctx context.Context, in gcal.CreateEventParams) (gcal.ToolResult, error) {
	res, _, err := e.client.CreateEvent(ctx, in)
	return res, err
}

func (e gcalClientExecutor) UpdateEvent(ctx context.Context, in gcal.UpdateEventParams) (gcal.ToolResult, error) {
	res, _, err := e.client.UpdateEvent(ctx, in)
	return res, err
}

func (e gcalClientExecutor) DeleteEvent(ctx context.Context, in gcal.DeleteEventParams) (gcal.ToolResult, error) {
	res, _, err := e.client.DeleteEvent(ctx, in)
	return res, err
}

func (e gcalClientExecutor) ListEvents(ctx context.Context, in gcal.ListEventsParams) (gcal.ToolResult, error) {
	res, _, err := e.client.ListEvents(ctx, in)
	return res, err
}

// AdapterOption configures a ComposioAdapter.
type AdapterOption func(*ComposioAdapter)

// WithAdapterTimezone sets the default IANA timezone used when sending
// wall-clock timestamps to Google Calendar (default "UTC").
func WithAdapterTimezone(tz string) AdapterOption {
	return func(a *ComposioAdapter) {
		if strings.TrimSpace(tz) != "" {
			a.timezone = strings.TrimSpace(tz)
		}
	}
}

// WithCreateMeetingRoom controls whether CreateEvent requests a Google Meet
// conference room by default (default false).
func WithCreateMeetingRoom(enabled bool) AdapterOption {
	return func(a *ComposioAdapter) {
		a.createMeetingRoom = enabled
	}
}

// WithSendUpdates configures Google Calendar's send_updates parameter
// ("all", "externalOnly", "none").
func WithSendUpdates(mode string) AdapterOption {
	return func(a *ComposioAdapter) {
		a.sendUpdates = strings.TrimSpace(mode)
	}
}

// ComposioAdapter implements RemoteClient backed by connectors/composio/google-calendar.
// Authentication (ConnectedAccountID / UserID) is configured on the *gcal.Client
// via gcal.WithConnectedAccountID and gcal.WithUserID.
type ComposioAdapter struct {
	client            composioExecutor
	timezone          string
	createMeetingRoom bool
	sendUpdates       string
}

// NewComposioAdapter creates a RemoteClient backed by a configured *gcal.Client.
func NewComposioAdapter(client *gcal.Client, opts ...AdapterOption) (*ComposioAdapter, error) {
	if client == nil {
		return nil, ErrInvalidClient
	}
	return newComposioAdapter(gcalClientExecutor{client: client}, opts...), nil
}

func newComposioAdapter(exec composioExecutor, opts ...AdapterOption) *ComposioAdapter {
	a := &ComposioAdapter{
		client:   exec,
		timezone: "UTC",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(a)
		}
	}
	return a
}

// CreateEvent creates a new event on Google Calendar via GOOGLECALENDAR_CREATE_EVENT.
func (a *ComposioAdapter) CreateEvent(ctx context.Context, remoteCalendarID string, ev RemoteEvent) (RemoteEvent, error) {
	calID := normalizeRemoteCalendarID(remoteCalendarID)
	loc, tzName := resolveTimezone(a.timezone, ev.StartsAt)

	createMeet := a.createMeetingRoom
	params := gcal.CreateEventParams{
		CalendarID:        calID,
		Summary:           ev.Title,
		Description:       ev.Description,
		Location:          ev.Location,
		Timezone:          tzName,
		Attendees:         encodeAttendees(ev),
		Transparency:      busyToTransparency(ev.Busy),
		CreateMeetingRoom: &createMeet,
		SendUpdates:       a.sendUpdates,
	}
	if ev.AllDay {
		params.StartDate = ev.StartsAt.In(loc).Format(dateOnlyLayout)
		params.EndDate = ev.EndsAt.In(loc).Format(dateOnlyLayout)
	} else {
		params.StartDatetime = ev.StartsAt.In(loc).Format(localDateTimeLayout)
		params.EndDatetime = ev.EndsAt.In(loc).Format(localDateTimeLayout)
	}

	res, err := a.client.CreateEvent(ctx, params)
	if err != nil {
		return RemoteEvent{}, fmt.Errorf("google sync: create remote event: %w", err)
	}

	parsed, err := decodeSingleEvent(res, loc, ev)
	if err != nil {
		return RemoteEvent{}, err
	}
	if strings.TrimSpace(parsed.ID) == "" {
		return RemoteEvent{}, errors.New("google sync: remote create returned empty event id")
	}
	return parsed, nil
}

// UpdateEvent updates an existing Google Calendar event via GOOGLECALENDAR_UPDATE_EVENT.
func (a *ComposioAdapter) UpdateEvent(ctx context.Context, remoteCalendarID string, ev RemoteEvent) (RemoteEvent, error) {
	if strings.TrimSpace(ev.ID) == "" {
		return RemoteEvent{}, errors.New("google sync: remote event id is required for update")
	}
	calID := normalizeRemoteCalendarID(remoteCalendarID)
	loc, tzName := resolveTimezone(a.timezone, ev.StartsAt)

	createMeet := a.createMeetingRoom
	params := gcal.UpdateEventParams{
		CalendarID:        calID,
		EventID:           ev.ID,
		Summary:           ev.Title,
		Description:       ev.Description,
		Location:          ev.Location,
		StartDatetime:     ev.StartsAt.In(loc).Format(localDateTimeLayout),
		EndDatetime:       ev.EndsAt.In(loc).Format(localDateTimeLayout),
		Timezone:          tzName,
		Attendees:         encodeAttendees(ev),
		Transparency:      busyToTransparency(ev.Busy),
		CreateMeetingRoom: &createMeet,
		SendUpdates:       a.sendUpdates,
	}

	res, err := a.client.UpdateEvent(ctx, params)
	if err != nil {
		return RemoteEvent{}, fmt.Errorf("google sync: update remote event %q: %w", ev.ID, err)
	}

	parsed, err := decodeSingleEvent(res, loc, ev)
	if err != nil {
		return RemoteEvent{}, err
	}
	if strings.TrimSpace(parsed.ID) == "" {
		parsed.ID = ev.ID
	}
	return parsed, nil
}

// DeleteEvent deletes an event from Google Calendar via GOOGLECALENDAR_DELETE_EVENT.
func (a *ComposioAdapter) DeleteEvent(ctx context.Context, remoteCalendarID, remoteEventID string) error {
	if strings.TrimSpace(remoteEventID) == "" {
		return errors.New("google sync: remote event id is required for delete")
	}
	calID := normalizeRemoteCalendarID(remoteCalendarID)
	_, err := a.client.DeleteEvent(ctx, gcal.DeleteEventParams{
		CalendarID:  calID,
		EventID:     remoteEventID,
		SendUpdates: a.sendUpdates,
	})
	if err != nil {
		return fmt.Errorf("google sync: delete remote event %q: %w", remoteEventID, err)
	}
	return nil
}

// ListEvents lists events from Google Calendar overlapping [from, to) via
// GOOGLECALENDAR_EVENTS_LIST, following pagination tokens automatically.
func (a *ComposioAdapter) ListEvents(ctx context.Context, remoteCalendarID string, from, to time.Time) ([]RemoteEvent, error) {
	if from.IsZero() || to.IsZero() || !to.After(from) {
		return nil, ErrInvalidTimeRange
	}
	calID := normalizeRemoteCalendarID(remoteCalendarID)
	loc, tzName := resolveTimezone(a.timezone, from)
	singleEvents := true

	var all []RemoteEvent
	pageToken := ""
	for {
		res, err := a.client.ListEvents(ctx, gcal.ListEventsParams{
			CalendarID:   calID,
			TimeMin:      from.UTC().Format(time.RFC3339),
			TimeMax:      to.UTC().Format(time.RFC3339),
			TimeZone:     tzName,
			SingleEvents: &singleEvents,
			OrderBy:      "startTime",
			PageToken:    pageToken,
		})
		if err != nil {
			return nil, fmt.Errorf("google sync: list remote events: %w", err)
		}

		items, nextToken, err := decodeEventList(res, loc)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if nextToken == "" {
			break
		}
		pageToken = nextToken
	}

	return all, nil
}

func normalizeRemoteCalendarID(id string) string {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return DefaultRemoteCalendarID
	}
	return trimmed
}

func resolveTimezone(preferred string, t time.Time) (*time.Location, string) {
	if strings.TrimSpace(preferred) != "" {
		if loc, err := time.LoadLocation(strings.TrimSpace(preferred)); err == nil {
			return loc, loc.String()
		}
	}
	if !t.IsZero() && t.Location() != nil {
		name := t.Location().String()
		if name != "" && name != "Local" {
			return t.Location(), name
		}
	}
	return time.UTC, "UTC"
}

func busyToTransparency(busy bool) string {
	if busy {
		return "opaque"
	}
	return "transparent"
}

func encodeAttendees(ev RemoteEvent) []json.RawMessage {
	seen := make(map[string]struct{})
	emails := make([]string, 0, len(ev.Attendees)+len(ev.Participants))
	for _, p := range ev.Participants {
		email := strings.TrimSpace(p.Email)
		if email == "" {
			continue
		}
		key := strings.ToLower(email)
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			emails = append(emails, email)
		}
	}
	for _, raw := range ev.Attendees {
		email := strings.TrimSpace(raw)
		if email == "" {
			continue
		}
		key := strings.ToLower(email)
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			emails = append(emails, email)
		}
	}
	if len(emails) == 0 {
		return nil
	}
	out := make([]json.RawMessage, 0, len(emails))
	for _, email := range emails {
		b, _ := json.Marshal(email)
		out = append(out, b)
	}
	return out
}

type googleEventPayload struct {
	ID             string `json:"id"`
	Summary        string `json:"summary"`
	Description    string `json:"description"`
	Location       string `json:"location"`
	Status         string `json:"status"`
	Transparency   string `json:"transparency"`
	HangoutLink    string `json:"hangoutLink"`
	HTMLLink       string `json:"htmlLink"`
	Start          *googleTimePayload `json:"start"`
	End            *googleTimePayload `json:"end"`
	ConferenceData *struct {
		EntryPoints []struct {
			EntryPointType string `json:"entryPointType"`
			URI            string `json:"uri"`
		} `json:"entryPoints"`
	} `json:"conferenceData"`
	Attendees []struct {
		Email          string `json:"email"`
		DisplayName    string `json:"displayName"`
		ResponseStatus string `json:"responseStatus"`
		Organizer      bool   `json:"organizer"`
	} `json:"attendees"`
}

type googleTimePayload struct {
	DateTime string `json:"dateTime"`
	Date     string `json:"date"`
	TimeZone string `json:"timeZone"`
}

type googleEventEnvelope struct {
	googleEventPayload
	ResponseData *googleEventPayload `json:"response_data"`
	Event        *googleEventPayload `json:"event"`
	Data         *googleEventPayload `json:"data"`
}

type googleEventListEnvelope struct {
	Items         []googleEventPayload `json:"items"`
	Events        []googleEventPayload `json:"events"`
	NextPageToken string               `json:"nextPageToken"`
	ResponseData  *struct {
		Items         []googleEventPayload `json:"items"`
		Events        []googleEventPayload `json:"events"`
		NextPageToken string               `json:"nextPageToken"`
	} `json:"response_data"`
}

func decodeSingleEvent(res gcal.ToolResult, fallbackLoc *time.Location, fallback RemoteEvent) (RemoteEvent, error) {
	var env googleEventEnvelope
	if err := res.Decode(&env); err != nil {
		return RemoteEvent{}, fmt.Errorf("google sync: decode remote event: %w", err)
	}
	payload := env.googleEventPayload
	switch {
	case payload.ID != "":
	case env.ResponseData != nil && env.ResponseData.ID != "":
		payload = *env.ResponseData
	case env.Event != nil && env.Event.ID != "":
		payload = *env.Event
	case env.Data != nil && env.Data.ID != "":
		payload = *env.Data
	}

	ev := payloadToRemoteEvent(payload, fallbackLoc)
	if ev.Title == "" {
		ev.Title = fallback.Title
	}
	if ev.StartsAt.IsZero() {
		ev.StartsAt = fallback.StartsAt
	}
	if ev.EndsAt.IsZero() {
		ev.EndsAt = fallback.EndsAt
	}
	if ev.Description == "" {
		ev.Description = fallback.Description
	}
	if ev.Location == "" {
		ev.Location = fallback.Location
	}
	if ev.MeetingURL == "" {
		ev.MeetingURL = fallback.MeetingURL
	}
	if len(ev.Participants) == 0 && len(fallback.Participants) > 0 {
		ev.Participants = slices.Clone(fallback.Participants)
	}
	if len(ev.Attendees) == 0 && len(fallback.Attendees) > 0 {
		ev.Attendees = slices.Clone(fallback.Attendees)
	}
	return ev, nil
}

func decodeEventList(res gcal.ToolResult, fallbackLoc *time.Location) ([]RemoteEvent, string, error) {
	var env googleEventListEnvelope
	if err := res.Decode(&env); err != nil {
		return nil, "", fmt.Errorf("google sync: decode remote event list: %w", err)
	}

	rawItems := env.Items
	nextToken := env.NextPageToken
	if len(rawItems) == 0 && len(env.Events) > 0 {
		rawItems = env.Events
	}
	if len(rawItems) == 0 && env.ResponseData != nil {
		if len(env.ResponseData.Items) > 0 {
			rawItems = env.ResponseData.Items
		} else {
			rawItems = env.ResponseData.Events
		}
		if nextToken == "" {
			nextToken = env.ResponseData.NextPageToken
		}
	}

	out := make([]RemoteEvent, 0, len(rawItems))
	for _, item := range rawItems {
		out = append(out, payloadToRemoteEvent(item, fallbackLoc))
	}
	return out, nextToken, nil
}

func payloadToRemoteEvent(p googleEventPayload, fallbackLoc *time.Location) RemoteEvent {
	start, allDayStart := parseGoogleTime(p.Start, fallbackLoc)
	end, allDayEnd := parseGoogleTime(p.End, fallbackLoc)

	meetingURL := strings.TrimSpace(p.HangoutLink)
	if meetingURL == "" && p.ConferenceData != nil {
		for _, ep := range p.ConferenceData.EntryPoints {
			if strings.EqualFold(ep.EntryPointType, "video") && strings.TrimSpace(ep.URI) != "" {
				meetingURL = strings.TrimSpace(ep.URI)
				break
			}
		}
	}

	var attendees []string
	var participants []calendar.Participant
	for _, att := range p.Attendees {
		email := strings.TrimSpace(att.Email)
		if email == "" {
			continue
		}
		attendees = append(attendees, email)
		role := "attendee"
		if att.Organizer {
			role = "organizer"
		}
		participants = append(participants, calendar.Participant{
			Name:   strings.TrimSpace(att.DisplayName),
			Email:  email,
			Role:   role,
			Status: mapGoogleParticipantStatus(att.ResponseStatus),
		})
	}

	return RemoteEvent{
		ID:           strings.TrimSpace(p.ID),
		Title:        strings.TrimSpace(p.Summary),
		Description:  p.Description,
		Location:     p.Location,
		MeetingURL:   meetingURL,
		StartsAt:     start,
		EndsAt:       end,
		AllDay:       allDayStart || allDayEnd,
		Attendees:    attendees,
		Participants: participants,
		Status:       mapGoogleEventStatus(p.Status),
		Busy:         !strings.EqualFold(strings.TrimSpace(p.Transparency), "transparent"),
	}
}

func parseGoogleTime(t *googleTimePayload, fallbackLoc *time.Location) (time.Time, bool) {
	if t == nil {
		return time.Time{}, false
	}
	if d := strings.TrimSpace(t.Date); d != "" {
		if parsed, err := time.Parse(dateOnlyLayout, d); err == nil {
			return parsed.UTC(), true
		}
	}
	dt := strings.TrimSpace(t.DateTime)
	if dt == "" {
		return time.Time{}, false
	}
	if parsed, err := time.Parse(time.RFC3339, dt); err == nil {
		return parsed, false
	}
	loc := fallbackLoc
	if tz := strings.TrimSpace(t.TimeZone); tz != "" {
		if loaded, err := time.LoadLocation(tz); err == nil {
			loc = loaded
		}
	}
	if loc == nil {
		loc = time.UTC
	}
	if parsed, err := time.ParseInLocation(localDateTimeLayout, dt, loc); err == nil {
		return parsed, false
	}
	return time.Time{}, false
}

func mapGoogleEventStatus(status string) calendar.EventStatus {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "tentative":
		return calendar.EventTentative
	case "cancelled":
		return calendar.EventCancelled
	default:
		return calendar.EventConfirmed
	}
}

func mapGoogleParticipantStatus(status string) calendar.ParticipantStatus {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "accepted":
		return calendar.ParticipantAccepted
	case "declined":
		return calendar.ParticipantDeclined
	default:
		return calendar.ParticipantPending
	}
}
