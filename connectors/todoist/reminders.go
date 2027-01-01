package todoist

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strings"
)

// RemindersService provides access to all 5 Todoist API v1 time-based reminder
// endpoints.
type RemindersService struct {
	// client is the parent Todoist API client.
	client *Client
}

// LocationRemindersService provides access to all 5 Todoist API v1
// location-based reminder endpoints.
type LocationRemindersService struct {
	// client is the parent Todoist API client.
	client *Client
}

// ReminderType classifies a time-based reminder.
type ReminderType string

// Supported time-based reminder types.
const (
	// ReminderTypeAbsolute fires at a specific date and time.
	ReminderTypeAbsolute ReminderType = "absolute"
	// ReminderTypeRelative fires at a minute offset before the task due time.
	ReminderTypeRelative ReminderType = "relative"
)

// ReminderServiceChannel identifies the delivery channel for a reminder.
type ReminderServiceChannel string

// Supported reminder delivery channels.
const (
	// ReminderServiceEmail delivers reminders by email.
	ReminderServiceEmail ReminderServiceChannel = "email"
	// ReminderServicePush delivers reminders via push notification.
	ReminderServicePush ReminderServiceChannel = "push"
)

// LocationTrigger specifies whether a location reminder fires on entering or
// leaving a geofence.
type LocationTrigger string

// Supported location reminder triggers.
const (
	// LocationTriggerOnEnter fires when arriving at the location.
	LocationTriggerOnEnter LocationTrigger = "on_enter"
	// LocationTriggerOnLeave fires when leaving the location.
	LocationTriggerOnLeave LocationTrigger = "on_leave"
)

// Reminder represents a time-based Todoist reminder (NotificationSyncView).
type Reminder struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 reminder identifier.
	ID string `json:"id"`
	// ItemID is the task ID associated with the reminder.
	ItemID string `json:"item_id"`
	// NotifyUID is the user ID that receives the reminder.
	NotifyUID string `json:"notify_uid"`
	// Type is "absolute" or "relative".
	Type ReminderType `json:"type"`
	// Due holds the absolute due date/time for absolute reminders.
	Due *Due `json:"due,omitempty"`
	// MinuteOffset is the minutes before due time for relative reminders.
	MinuteOffset *int `json:"minute_offset,omitempty"`
	// IsUrgent reports whether this is an urgent reminder.
	IsUrgent bool `json:"is_urgent"`
	// IsDeleted reports whether the reminder has been deleted.
	IsDeleted bool `json:"is_deleted"`
}

// UnmarshalJSON decodes a [Reminder] while preserving unknown JSON fields.
func (r *Reminder) UnmarshalJSON(data []byte) error {
	type alias Reminder
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r Reminder) MarshalJSON() ([]byte, error) {
	type alias Reminder
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// ReminderListOptions configures [RemindersService.List] and
// [LocationRemindersService.List].
type ReminderListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// TaskID optionally filters reminders for a specific task.
	TaskID string
}

// toQuery encodes o into URL query parameters.
func (o ReminderListOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyQuery(q)
	if o.TaskID != "" {
		q.Set("task_id", o.TaskID)
	}
	return q
}

// ReminderDueInput describes the due date object accepted when creating or
// updating an absolute reminder (ReminderDueAttribute).
type ReminderDueInput struct {
	// Date is the due date or date-time string.
	Date string `json:"date,omitempty"`
	// Timezone is the IANA timezone name for fixed-timezone reminders.
	Timezone string `json:"timezone,omitempty"`
	// String is the natural language due string.
	String string `json:"string,omitempty"`
	// Lang is the two-letter language code for String.
	Lang string `json:"lang,omitempty"`
	// IsRecurring indicates whether the reminder recurs.
	IsRecurring *bool `json:"is_recurring,omitempty"`
}

// ReminderCreate is the request body for [RemindersService.Create].
type ReminderCreate struct {
	// TaskID is the target task ID (required).
	TaskID string `json:"task_id"`
	// ReminderType is "absolute" or "relative".
	ReminderType ReminderType `json:"reminder_type,omitempty"`
	// Due sets the due date/time for absolute reminders.
	Due *ReminderDueInput `json:"due,omitempty"`
	// MinuteOffset sets the minutes before due time for relative reminders.
	MinuteOffset *int `json:"minute_offset,omitempty"`
	// NotifyUID overrides the user ID to notify.
	NotifyUID string `json:"notify_uid,omitempty"`
	// Service selects "email" or "push".
	Service ReminderServiceChannel `json:"service,omitempty"`
	// IsUrgent marks the reminder as urgent when true.
	IsUrgent *bool `json:"is_urgent,omitempty"`
}

// ReminderUpdate is the request body for [RemindersService.Update].
type ReminderUpdate struct {
	// Due updates or clears the due date/time.
	Due Optional[ReminderDueInput] `json:"due,omitzero"`
	// MinuteOffset updates or clears the minute offset.
	MinuteOffset Optional[int] `json:"minute_offset,omitzero"`
	// NotifyUID updates or clears the notified user ID.
	NotifyUID Optional[string] `json:"notify_uid,omitzero"`
	// Service updates the delivery channel ("email" or "push").
	Service ReminderServiceChannel `json:"service,omitempty"`
	// IsUrgent updates whether the reminder is urgent.
	IsUrgent *bool `json:"is_urgent,omitempty"`
}

// List returns a single page of time-based reminders (GET /api/v1/reminders).
func (s *RemindersService) List(ctx context.Context, opts ReminderListOptions) (Page[Reminder], *Response, error) {
	var page Page[Reminder]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "reminders"},
		query:        opts.toQuery(),
	}, &page)
	return page, resp, err
}

// All iterates over every time-based reminder across all pages.
func (s *RemindersService) All(ctx context.Context, opts ReminderListOptions) iter.Seq2[Reminder, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Reminder], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates a time-based reminder (POST /api/v1/reminders). Never retries
// automatically.
func (s *RemindersService) Create(ctx context.Context, params ReminderCreate) (Reminder, *Response, error) {
	if strings.TrimSpace(params.TaskID) == "" {
		return Reminder{}, nil, errors.New("todoist: reminder task_id is required")
	}
	var out Reminder
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "reminders"},
		body:         params,
	}, &out)
	return out, resp, err
}

// Get retrieves a time-based reminder by ID (GET /api/v1/reminders/{reminder_id}).
func (s *RemindersService) Get(ctx context.Context, reminderID string) (Reminder, *Response, error) {
	if err := validatePathSegment(reminderID); err != nil {
		return Reminder{}, nil, err
	}
	var out Reminder
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "reminders", reminderID},
	}, &out)
	return out, resp, err
}

// Update modifies a time-based reminder (POST /api/v1/reminders/{reminder_id}).
// Never retries automatically.
func (s *RemindersService) Update(ctx context.Context, reminderID string, params ReminderUpdate) (Reminder, *Response, error) {
	if err := validatePathSegment(reminderID); err != nil {
		return Reminder{}, nil, err
	}
	var out Reminder
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "reminders", reminderID},
		body:         params,
	}, &out)
	return out, resp, err
}

// Delete permanently deletes a time-based reminder
// (DELETE /api/v1/reminders/{reminder_id}).
//
// Destructive operation: permanently deletes data and never retries
// automatically after failure.
func (s *RemindersService) Delete(ctx context.Context, reminderID string) (*Response, error) {
	if err := validatePathSegment(reminderID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "reminders", reminderID},
	}, nil)
}

// LocationReminder represents a geofenced Todoist location reminder
// (NotificationLocationSyncView).
type LocationReminder struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 reminder identifier.
	ID string `json:"id"`
	// ItemID is the task ID associated with the reminder.
	ItemID string `json:"item_id"`
	// ProjectID is the project ID containing the task.
	ProjectID string `json:"project_id"`
	// NotifyUID is the user ID that receives the reminder.
	NotifyUID string `json:"notify_uid"`
	// Type is always "location".
	Type string `json:"type"`
	// Name is the human-readable location name.
	Name string `json:"name"`
	// LocLat is the latitude string.
	LocLat string `json:"loc_lat"`
	// LocLong is the longitude string.
	LocLong string `json:"loc_long"`
	// LocTrigger is "on_enter" or "on_leave".
	LocTrigger LocationTrigger `json:"loc_trigger"`
	// Radius is the geofence radius in meters.
	Radius int `json:"radius"`
	// IsDeleted reports whether the reminder has been deleted.
	IsDeleted bool `json:"is_deleted"`
}

// UnmarshalJSON decodes a [LocationReminder] while preserving unknown fields.
func (r *LocationReminder) UnmarshalJSON(data []byte) error {
	type alias LocationReminder
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r LocationReminder) MarshalJSON() ([]byte, error) {
	type alias LocationReminder
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// LocationReminderCreate is the request body for
// [LocationRemindersService.Create].
type LocationReminderCreate struct {
	// TaskID is the target task ID (required).
	TaskID string `json:"task_id"`
	// Name is the location name (required).
	Name string `json:"name"`
	// LocLat is the latitude string (required).
	LocLat string `json:"loc_lat"`
	// LocLong is the longitude string (required).
	LocLong string `json:"loc_long"`
	// LocTrigger is "on_enter" or "on_leave" (required).
	LocTrigger LocationTrigger `json:"loc_trigger"`
	// Radius is the optional geofence radius in meters.
	Radius *int `json:"radius,omitempty"`
	// NotifyUID overrides the user ID to notify.
	NotifyUID string `json:"notify_uid,omitempty"`
}

// LocationReminderUpdate is the request body for
// [LocationRemindersService.Update].
type LocationReminderUpdate struct {
	// Name updates the location name.
	Name Optional[string] `json:"name,omitzero"`
	// LocLat updates the latitude string.
	LocLat Optional[string] `json:"loc_lat,omitzero"`
	// LocLong updates the longitude string.
	LocLong Optional[string] `json:"loc_long,omitzero"`
	// LocTrigger updates the trigger ("on_enter" or "on_leave").
	LocTrigger Optional[LocationTrigger] `json:"loc_trigger,omitzero"`
	// Radius updates the geofence radius in meters.
	Radius Optional[int] `json:"radius,omitzero"`
	// NotifyUID updates the notified user ID.
	NotifyUID Optional[string] `json:"notify_uid,omitzero"`
}

// List returns a single page of location reminders
// (GET /api/v1/location_reminders).
func (s *LocationRemindersService) List(ctx context.Context, opts ReminderListOptions) (Page[LocationReminder], *Response, error) {
	var page Page[LocationReminder]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "location_reminders"},
		query:        opts.toQuery(),
	}, &page)
	return page, resp, err
}

// All iterates over every location reminder across all pages.
func (s *LocationRemindersService) All(ctx context.Context, opts ReminderListOptions) iter.Seq2[LocationReminder, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[LocationReminder], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates a location reminder (POST /api/v1/location_reminders). Never
// retries automatically.
func (s *LocationRemindersService) Create(ctx context.Context, params LocationReminderCreate) (LocationReminder, *Response, error) {
	if strings.TrimSpace(params.TaskID) == "" {
		return LocationReminder{}, nil, errors.New("todoist: location reminder task_id is required")
	}
	if strings.TrimSpace(params.Name) == "" {
		return LocationReminder{}, nil, errors.New("todoist: location reminder name is required")
	}
	if strings.TrimSpace(params.LocLat) == "" || strings.TrimSpace(params.LocLong) == "" {
		return LocationReminder{}, nil, errors.New("todoist: location reminder loc_lat and loc_long are required")
	}
	if params.LocTrigger == "" {
		return LocationReminder{}, nil, errors.New("todoist: location reminder loc_trigger is required")
	}
	var out LocationReminder
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "location_reminders"},
		body:         params,
	}, &out)
	return out, resp, err
}

// Get retrieves a location reminder by ID
// (GET /api/v1/location_reminders/{reminder_id}).
func (s *LocationRemindersService) Get(ctx context.Context, reminderID string) (LocationReminder, *Response, error) {
	if err := validatePathSegment(reminderID); err != nil {
		return LocationReminder{}, nil, err
	}
	var out LocationReminder
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "location_reminders", reminderID},
	}, &out)
	return out, resp, err
}

// Update modifies a location reminder
// (POST /api/v1/location_reminders/{reminder_id}). Never retries automatically.
func (s *LocationRemindersService) Update(ctx context.Context, reminderID string, params LocationReminderUpdate) (LocationReminder, *Response, error) {
	if err := validatePathSegment(reminderID); err != nil {
		return LocationReminder{}, nil, err
	}
	var out LocationReminder
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "location_reminders", reminderID},
		body:         params,
	}, &out)
	return out, resp, err
}

// Delete permanently deletes a location reminder
// (DELETE /api/v1/location_reminders/{reminder_id}).
//
// Destructive operation: permanently deletes data and never retries
// automatically after failure.
func (s *LocationRemindersService) Delete(ctx context.Context, reminderID string) (*Response, error) {
	if err := validatePathSegment(reminderID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "location_reminders", reminderID},
	}, nil)
}
