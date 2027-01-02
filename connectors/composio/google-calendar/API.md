# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/google-calendar`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 63 tipo(s), 5 função(ões), 59 método(s), 52 constante(s), 4 variável(is)

## Pacote `calendar`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
```

Package calendar provides a typed Go client for the Google
Calendar toolkit tools executed through Composio
(https://github.com/promovaweb/go-sdk/connectors/composio).

Start quickly from environment variables with [NewClientFromEnv], or share an
existing [*composio.Client] across multiple toolkits with [NewClient].

Alongside the direct tool methods, the package provides four high-level
shortcuts: [Client.CreateMeeting], [Client.UpcomingEvents],
[Client.FreeSlots], and [Client.RescheduleEvent]. Write operations are never
retried automatically, and upstream Google Calendar API failures are wrapped
in [*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]).

### Constantes

- `DefaultVersion` = `"20261221_00"`: DefaultVersion is the pinned Composio Google Calendar toolkit version used by
- `SlugBatchEvents` = `"GOOGLECALENDAR_BATCH_EVENTS"`: SlugBatchEvents is the Composio tool slug for Batch Events.
- `SlugClearCalendar` = `"GOOGLECALENDAR_CLEAR_CALENDAR"`: SlugClearCalendar is the Composio tool slug for Clear Calendar.
- `SlugCreateCalendar` = `"GOOGLECALENDAR_CREATE_CALENDAR"`: SlugCreateCalendar is the Composio tool slug for Create a new calendar.
- `SlugCreateEvent` = `"GOOGLECALENDAR_CREATE_EVENT"`: SlugCreateEvent is the Composio tool slug for Create Event.
- `SlugDeleteACL` = `"GOOGLECALENDAR_ACL_DELETE"`: SlugDeleteACL is the Composio tool slug for Delete ACL Rule.
- `SlugDeleteCalendar` = `"GOOGLECALENDAR_CALENDARS_DELETE"`: SlugDeleteCalendar is the Composio tool slug for Delete Calendar.
- `SlugDeleteCalendarListEntry` = `"GOOGLECALENDAR_CALENDAR_LIST_DELETE"`: SlugDeleteCalendarListEntry is the Composio tool slug for Remove Calendar from List.
- `SlugDeleteEvent` = `"GOOGLECALENDAR_DELETE_EVENT"`: SlugDeleteEvent is the Composio tool slug for Delete event.
- `SlugDuplicateCalendar` = `"GOOGLECALENDAR_DUPLICATE_CALENDAR"`: SlugDuplicateCalendar is the Composio tool slug for Create a calendar.
- `SlugFindEvent` = `"GOOGLECALENDAR_FIND_EVENT"`: SlugFindEvent is the Composio tool slug for Find event.
- `SlugFindFreeSlots` = `"GOOGLECALENDAR_FIND_FREE_SLOTS"`: SlugFindFreeSlots is the Composio tool slug for Find free slots.
- `SlugGetACL` = `"GOOGLECALENDAR_ACL_GET"`: SlugGetACL is the Composio tool slug for Get ACL Rule.
- `SlugGetCalendar` = `"GOOGLECALENDAR_GET_CALENDAR"`: SlugGetCalendar is the Composio tool slug for Get Google Calendar.
- `SlugGetCalendarListEntry` = `"GOOGLECALENDAR_CALENDAR_LIST_GET"`: SlugGetCalendarListEntry is the Composio tool slug for Get Single Calendar by ID.
- `SlugGetCalendarProfile` = `"GOOGLECALENDAR_GET_CALENDAR_PROFILE"`: SlugGetCalendarProfile is the Composio tool slug for Get Calendar Profile (Deprecated).
- `SlugGetColors` = `"GOOGLECALENDAR_COLORS_GET"`: SlugGetColors is the Composio tool slug for Get Color Definitions.
- `SlugGetCurrentDateTime` = `"GOOGLECALENDAR_GET_CURRENT_DATE_TIME"`: SlugGetCurrentDateTime is the Composio tool slug for Get current date and time.
- `SlugGetCurrentUser` = `"GOOGLECALENDAR_GET_CURRENT_USER"`: SlugGetCurrentUser is the Composio tool slug for Get Current Google Calendar User.
- `SlugGetEvent` = `"GOOGLECALENDAR_EVENTS_GET"`: SlugGetEvent is the Composio tool slug for Get Event.
- `SlugGetSetting` = `"GOOGLECALENDAR_SETTINGS_GET"`: SlugGetSetting is the Composio tool slug for Get Calendar Setting.
- `SlugImportEvent` = `"GOOGLECALENDAR_EVENTS_IMPORT"`: SlugImportEvent is the Composio tool slug for Import Event.
- `SlugInsertACL` = `"GOOGLECALENDAR_ACL_INSERT"`: SlugInsertACL is the Composio tool slug for Create ACL Rule.
- `SlugInsertCalendarListEntry` = `"GOOGLECALENDAR_CALENDAR_LIST_INSERT"`: SlugInsertCalendarListEntry is the Composio tool slug for Insert Calendar into List.
- `SlugListACLs` = `"GOOGLECALENDAR_ACL_LIST"`: SlugListACLs is the Composio tool slug for List ACL Rules.
- `SlugListBuildings` = `"GOOGLECALENDAR_LIST_BUILDINGS"`: SlugListBuildings is the Composio tool slug for List Buildings.
- `SlugListCalendarResources` = `"GOOGLECALENDAR_LIST_CALENDAR_RESOURCES"`: SlugListCalendarResources is the Composio tool slug for List Calendar Resources.
- `SlugListCalendars` = `"GOOGLECALENDAR_LIST_CALENDARS"`: SlugListCalendars is the Composio tool slug for List Google Calendars.
- `SlugListEventInstances` = `"GOOGLECALENDAR_EVENTS_INSTANCES"`: SlugListEventInstances is the Composio tool slug for Get Event Instances.
- `SlugListEvents` = `"GOOGLECALENDAR_EVENTS_LIST"`: SlugListEvents is the Composio tool slug for List Events.
- `SlugListEventsAllCalendars` = `"GOOGLECALENDAR_EVENTS_LIST_ALL_CALENDARS"`: SlugListEventsAllCalendars is the Composio tool slug for List Events from All Calendars.
- `SlugListSettings` = `"GOOGLECALENDAR_SETTINGS_LIST"`: SlugListSettings is the Composio tool slug for List Settings.
- `SlugListSettingsLegacy` = `"GOOGLECALENDAR_LIST_SETTINGS"`: SlugListSettingsLegacy is the Composio tool slug for List Calendar Settings (Deprecated).
- `SlugMoveEvent` = `"GOOGLECALENDAR_EVENTS_MOVE"`: SlugMoveEvent is the Composio tool slug for Move Event.
- `SlugPatchACL` = `"GOOGLECALENDAR_ACL_PATCH"`: SlugPatchACL is the Composio tool slug for Patch ACL Rule.
- `SlugPatchCalendar` = `"GOOGLECALENDAR_PATCH_CALENDAR"`: SlugPatchCalendar is the Composio tool slug for Patch Calendar.
- `SlugPatchCalendarListEntry` = `"GOOGLECALENDAR_CALENDAR_LIST_PATCH"`: SlugPatchCalendarListEntry is the Composio tool slug for Patch Calendar List Entry.
- `SlugPatchEvent` = `"GOOGLECALENDAR_PATCH_EVENT"`: SlugPatchEvent is the Composio tool slug for Patch Event.
- `SlugQueryFreeBusy` = `"GOOGLECALENDAR_FREE_BUSY_QUERY"`: SlugQueryFreeBusy is the Composio tool slug for Query Calendar Availability.
- `SlugQuickAddEvent` = `"GOOGLECALENDAR_QUICK_ADD"`: SlugQuickAddEvent is the Composio tool slug for Quick Add Event.
- `SlugRemoveAttendee` = `"GOOGLECALENDAR_REMOVE_ATTENDEE"`: SlugRemoveAttendee is the Composio tool slug for Remove attendee from event.
- `SlugStopChannel` = `"GOOGLECALENDAR_CHANNELS_STOP"`: SlugStopChannel is the Composio tool slug for Stop Channel.
- `SlugSyncEvents` = `"GOOGLECALENDAR_SYNC_EVENTS"`: SlugSyncEvents is the Composio tool slug for Sync Events (Deprecated).
- `SlugUpdateACL` = `"GOOGLECALENDAR_ACL_UPDATE"`: SlugUpdateACL is the Composio tool slug for Update ACL Rule.
- `SlugUpdateCalendar` = `"GOOGLECALENDAR_CALENDARS_UPDATE"`: SlugUpdateCalendar is the Composio tool slug for Update Calendar.
- `SlugUpdateCalendarListEntry` = `"GOOGLECALENDAR_CALENDAR_LIST_UPDATE"`: SlugUpdateCalendarListEntry is the Composio tool slug for Update Calendar List Entry.
- `SlugUpdateEvent` = `"GOOGLECALENDAR_UPDATE_EVENT"`: SlugUpdateEvent is the Composio tool slug for Update Google event.
- `SlugWatchACLs` = `"GOOGLECALENDAR_ACL_WATCH"`: SlugWatchACLs is the Composio tool slug for Watch ACL Changes.
- `SlugWatchCalendarList` = `"GOOGLECALENDAR_CALENDAR_LIST_WATCH"`: SlugWatchCalendarList is the Composio tool slug for Watch Calendar List.
- `SlugWatchEvents` = `"GOOGLECALENDAR_EVENTS_WATCH"`: SlugWatchEvents is the Composio tool slug for Watch Events.
- `SlugWatchSettings` = `"GOOGLECALENDAR_SETTINGS_WATCH"`: SlugWatchSettings is the Composio tool slug for Watch Settings.
- `Version` = `"0.2.2"`: Version is the semantic version of the google-calendar-composio-sdk-go module.

### Variáveis e Erros

- `ErrEventResultUncertain`: ErrEventResultUncertain is returned when a write shortcut succeeded without
- `ErrFreeSlotsUnavailable`: ErrFreeSlotsUnavailable is returned by [Client.FreeSlots] when the upstream
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a Google Calendar tool
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by shortcuts when a tool execution

### Tipos

#### `type BatchEventsParams` (struct)

```go
type BatchEventsParams struct {
	// FailFast: If true, stop processing after the first batch containing any 4xx error (except 404 on DELETE).
	FailFast *bool `json:"fail_fast,omitzero"`
	// Operations: List of batch operations to execute.
	Operations []json.RawMessage `json:"operations"`
}
```

BatchEventsParams holds input parameters for [Client.BatchEvents] (GOOGLECALENDAR_BATCH_EVENTS).

**Campos:**

- `FailFast` (`*bool`) — tag ``json:"fail_fast,omitzero"``: FailFast: If true, stop processing after the first batch containing any 4xx error (except 404 on DELETE).
- `Operations` (`[]json.RawMessage`) — tag ``json:"operations"``: Operations: List of batch operations to execute.

#### `type ClearCalendarParams` (struct)

```go
type ClearCalendarParams struct {
	// CalendarID: Primary calendar to clear: "`primary`" or the account's own email address.
	CalendarID string `json:"calendar_id"`
}
```

ClearCalendarParams holds input parameters for [Client.ClearCalendar] (GOOGLECALENDAR_CLEAR_CALENDAR).

**Campos:**

- `CalendarID` (`string`) — tag ``json:"calendar_id"``: CalendarID: Primary calendar to clear: "`primary`" or the account's own email address.

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Google Calendar toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
}
```

Client executes typed Google Calendar toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed Google Calendar [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured Google Calendar [Client].

It also reads optional Google Calendar defaults from
COMPOSIO_GOOGLECALENDAR_CONNECTED_ACCOUNT_ID, COMPOSIO_GOOGLECALENDAR_USER_ID, and
COMPOSIO_GOOGLECALENDAR_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) BatchEvents(ctx context.Context, in BatchEventsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchEventsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchEvents executes GOOGLECALENDAR_BATCH_EVENTS (Batch Events).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ClearCalendar(ctx context.Context, in ClearCalendarParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ClearCalendarParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ClearCalendar executes GOOGLECALENDAR_CLEAR_CALENDAR (Clear Calendar).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateCalendar(ctx context.Context, in CreateCalendarParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCalendarParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateCalendar executes GOOGLECALENDAR_CREATE_CALENDAR (Create a new calendar).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateEvent(ctx context.Context, in CreateEventParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateEventParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateEvent executes GOOGLECALENDAR_CREATE_EVENT (Create Event).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateMeeting(ctx context.Context, req CreateMeetingRequest) (MeetingResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req CreateMeetingRequest`
- **Retornos:** `MeetingResult`, `error`

CreateMeeting creates a timed Google Calendar meeting via
GOOGLECALENDAR_CREATE_EVENT with explicit timezone conversion, guest list,
and Google Meet toggle.

CreateMeeting never retries automatically. On
[composio.ErrWriteResponseUnreadable] or [ErrEventResultUncertain], inspect
the calendar before retrying to avoid duplicate meetings.

```go
func (c *Client) DeleteACL(ctx context.Context, in DeleteACLParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteACLParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteACL executes GOOGLECALENDAR_ACL_DELETE (Delete ACL Rule).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteCalendar(ctx context.Context, in DeleteCalendarParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteCalendarParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteCalendar executes GOOGLECALENDAR_CALENDARS_DELETE (Delete Calendar).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteCalendarListEntry(ctx context.Context, in DeleteCalendarListEntryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteCalendarListEntryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteCalendarListEntry executes GOOGLECALENDAR_CALENDAR_LIST_DELETE (Remove Calendar from List).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteEvent(ctx context.Context, in DeleteEventParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteEventParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteEvent executes GOOGLECALENDAR_DELETE_EVENT (Delete event).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DuplicateCalendar(ctx context.Context, in DuplicateCalendarParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DuplicateCalendarParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DuplicateCalendar executes GOOGLECALENDAR_DUPLICATE_CALENDAR (Create a calendar).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) FindEvent(ctx context.Context, in FindEventParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FindEventParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FindEvent executes GOOGLECALENDAR_FIND_EVENT (Find event).

```go
func (c *Client) FindFreeSlots(ctx context.Context, in FindFreeSlotsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FindFreeSlotsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FindFreeSlots executes GOOGLECALENDAR_FIND_FREE_SLOTS (Find free slots).

```go
func (c *Client) FreeSlots(ctx context.Context, req FreeSlotsRequest) (FreeSlotsResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req FreeSlotsRequest`
- **Retornos:** `FreeSlotsResult`, `error`

FreeSlots queries available time windows via GOOGLECALENDAR_FIND_FREE_SLOTS.

If the upstream response reports an error for any requested calendar (in a
structured or unrecognized non-empty errors field), FreeSlots returns
[ErrFreeSlotsUnavailable] instead of returning false free time. If the
response is empty, invalid, contains an invalid slot interval, or lacks a
recognized free-slot shape (free_slots, freeSlots, slots, or
calendars.<id>.free), FreeSlots returns [ErrUnrecognizedResponse] with LogID
and Raw populated. When multiple calendars return per-calendar free lists,
FreeSlots returns only their intersection (windows free in every calendar).

```go
func (c *Client) GetACL(ctx context.Context, in GetACLParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetACLParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetACL executes GOOGLECALENDAR_ACL_GET (Get ACL Rule).

```go
func (c *Client) GetCalendar(ctx context.Context, in GetCalendarParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCalendarParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCalendar executes GOOGLECALENDAR_GET_CALENDAR (Get Google Calendar).

```go
func (c *Client) GetCalendarListEntry(ctx context.Context, in GetCalendarListEntryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCalendarListEntryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCalendarListEntry executes GOOGLECALENDAR_CALENDAR_LIST_GET (Get Single Calendar by ID).

```go
func (c *Client) GetCalendarProfile(ctx context.Context, in GetCalendarProfileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCalendarProfileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCalendarProfile executes GOOGLECALENDAR_GET_CALENDAR_PROFILE (Get Calendar Profile (Deprecated)).

Deprecated: Marked deprecated in the Composio Google Calendar toolkit documentation. Prefer [Client.GetCalendarListEntry].

```go
func (c *Client) GetColors(ctx context.Context, in GetColorsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetColorsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetColors executes GOOGLECALENDAR_COLORS_GET (Get Color Definitions).

```go
func (c *Client) GetCurrentDateTime(ctx context.Context, in GetCurrentDateTimeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCurrentDateTimeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCurrentDateTime executes GOOGLECALENDAR_GET_CURRENT_DATE_TIME (Get current date and time).

```go
func (c *Client) GetCurrentUser(ctx context.Context, in GetCurrentUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCurrentUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCurrentUser executes GOOGLECALENDAR_GET_CURRENT_USER (Get Current Google Calendar User).

```go
func (c *Client) GetEvent(ctx context.Context, in GetEventParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetEventParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetEvent executes GOOGLECALENDAR_EVENTS_GET (Get Event).

```go
func (c *Client) GetSetting(ctx context.Context, in GetSettingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetSettingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSetting executes GOOGLECALENDAR_SETTINGS_GET (Get Calendar Setting).

```go
func (c *Client) ImportEvent(ctx context.Context, in ImportEventParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ImportEventParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ImportEvent executes GOOGLECALENDAR_EVENTS_IMPORT (Import Event).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InsertACL(ctx context.Context, in InsertACLParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertACLParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertACL executes GOOGLECALENDAR_ACL_INSERT (Create ACL Rule).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InsertCalendarListEntry(ctx context.Context, in InsertCalendarListEntryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertCalendarListEntryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertCalendarListEntry executes GOOGLECALENDAR_CALENDAR_LIST_INSERT (Insert Calendar into List).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ListACLs(ctx context.Context, in ListACLsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListACLsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListACLs executes GOOGLECALENDAR_ACL_LIST (List ACL Rules).

```go
func (c *Client) ListBuildings(ctx context.Context, in ListBuildingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBuildingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBuildings executes GOOGLECALENDAR_LIST_BUILDINGS (List Buildings).

```go
func (c *Client) ListCalendarResources(ctx context.Context, in ListCalendarResourcesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCalendarResourcesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCalendarResources executes GOOGLECALENDAR_LIST_CALENDAR_RESOURCES (List Calendar Resources).

```go
func (c *Client) ListCalendars(ctx context.Context, in ListCalendarsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCalendarsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCalendars executes GOOGLECALENDAR_LIST_CALENDARS (List Google Calendars).

```go
func (c *Client) ListEventInstances(ctx context.Context, in ListEventInstancesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListEventInstancesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListEventInstances executes GOOGLECALENDAR_EVENTS_INSTANCES (Get Event Instances).

```go
func (c *Client) ListEvents(ctx context.Context, in ListEventsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListEventsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListEvents executes GOOGLECALENDAR_EVENTS_LIST (List Events).

```go
func (c *Client) ListEventsAllCalendars(ctx context.Context, in ListEventsAllCalendarsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListEventsAllCalendarsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListEventsAllCalendars executes GOOGLECALENDAR_EVENTS_LIST_ALL_CALENDARS (List Events from All Calendars).

```go
func (c *Client) ListSettings(ctx context.Context, in ListSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListSettings executes GOOGLECALENDAR_SETTINGS_LIST (List Settings).

```go
func (c *Client) ListSettingsLegacy(ctx context.Context, in ListSettingsLegacyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListSettingsLegacyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListSettingsLegacy executes GOOGLECALENDAR_LIST_SETTINGS (List Calendar Settings (Deprecated)).

Deprecated: Marked deprecated in the Composio Google Calendar toolkit documentation. Prefer [Client.ListSettings].

```go
func (c *Client) MoveEvent(ctx context.Context, in MoveEventParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MoveEventParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MoveEvent executes GOOGLECALENDAR_EVENTS_MOVE (Move Event).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) PatchACL(ctx context.Context, in PatchACLParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PatchACLParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PatchACL executes GOOGLECALENDAR_ACL_PATCH (Patch ACL Rule).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) PatchCalendar(ctx context.Context, in PatchCalendarParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PatchCalendarParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PatchCalendar executes GOOGLECALENDAR_PATCH_CALENDAR (Patch Calendar).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) PatchCalendarListEntry(ctx context.Context, in PatchCalendarListEntryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PatchCalendarListEntryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PatchCalendarListEntry executes GOOGLECALENDAR_CALENDAR_LIST_PATCH (Patch Calendar List Entry).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) PatchEvent(ctx context.Context, in PatchEventParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PatchEventParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PatchEvent executes GOOGLECALENDAR_PATCH_EVENT (Patch Event).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) QueryFreeBusy(ctx context.Context, in QueryFreeBusyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in QueryFreeBusyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

QueryFreeBusy executes GOOGLECALENDAR_FREE_BUSY_QUERY (Query Calendar Availability).

```go
func (c *Client) QuickAddEvent(ctx context.Context, in QuickAddEventParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in QuickAddEventParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

QuickAddEvent executes GOOGLECALENDAR_QUICK_ADD (Quick Add Event).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RemoveAttendee(ctx context.Context, in RemoveAttendeeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveAttendeeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveAttendee executes GOOGLECALENDAR_REMOVE_ATTENDEE (Remove attendee from event).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RescheduleEvent(ctx context.Context, req RescheduleEventRequest) (MeetingResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req RescheduleEventRequest`
- **Retornos:** `MeetingResult`, `error`

RescheduleEvent moves an existing Google Calendar event to a new time window
via GOOGLECALENDAR_PATCH_EVENT without clearing fields left empty in req.

RescheduleEvent never retries automatically. On
[composio.ErrWriteResponseUnreadable] or [ErrEventResultUncertain], inspect
the calendar before retrying.

```go
func (c *Client) StopChannel(ctx context.Context, in StopChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in StopChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

StopChannel executes GOOGLECALENDAR_CHANNELS_STOP (Stop Channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SyncEvents(ctx context.Context, in SyncEventsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SyncEventsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SyncEvents executes GOOGLECALENDAR_SYNC_EVENTS (Sync Events (Deprecated)).

Deprecated: Marked deprecated in the Composio Google Calendar toolkit documentation. Prefer [Client.ListEvents].

```go
func (c *Client) UpcomingEvents(ctx context.Context, req UpcomingEventsRequest) (UpcomingEventsResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req UpcomingEventsRequest`
- **Retornos:** `UpcomingEventsResult`, `error`

UpcomingEvents lists upcoming single events and expanded recurring instances
via GOOGLECALENDAR_EVENTS_LIST, ordered by start time. If the response lacks
a recognized list (items or events) or contains an undecodable item,
UpcomingEvents returns [ErrUnrecognizedResponse] with LogID and Raw
populated.

```go
func (c *Client) UpdateACL(ctx context.Context, in UpdateACLParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateACLParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateACL executes GOOGLECALENDAR_ACL_UPDATE (Update ACL Rule).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateCalendar(ctx context.Context, in UpdateCalendarParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateCalendarParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateCalendar executes GOOGLECALENDAR_CALENDARS_UPDATE (Update Calendar).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateCalendarListEntry(ctx context.Context, in UpdateCalendarListEntryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateCalendarListEntryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateCalendarListEntry executes GOOGLECALENDAR_CALENDAR_LIST_UPDATE (Update Calendar List Entry).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateEvent(ctx context.Context, in UpdateEventParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateEventParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateEvent executes GOOGLECALENDAR_UPDATE_EVENT (Update Google event).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned Google Calendar toolkit version.

```go
func (c *Client) WatchACLs(ctx context.Context, in WatchACLsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WatchACLsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

WatchACLs executes GOOGLECALENDAR_ACL_WATCH (Watch ACL Changes).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) WatchCalendarList(ctx context.Context, in WatchCalendarListParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WatchCalendarListParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

WatchCalendarList executes GOOGLECALENDAR_CALENDAR_LIST_WATCH (Watch Calendar List).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) WatchEvents(ctx context.Context, in WatchEventsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WatchEventsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

WatchEvents executes GOOGLECALENDAR_EVENTS_WATCH (Watch Events).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) WatchSettings(ctx context.Context, in WatchSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WatchSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

WatchSettings executes GOOGLECALENDAR_SETTINGS_WATCH (Watch Settings).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

#### `type CreateCalendarParams` (struct)

```go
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
```

CreateCalendarParams holds input parameters for [Client.CreateCalendar] (GOOGLECALENDAR_CREATE_CALENDAR).

**Campos:**

- `Summary` (`string`) — tag ``json:"summary"``: Summary: Title of the calendar.
- `Location` (`string`) — tag ``json:"location,omitzero"``: Location: Geographic location of the calendar as free-form text.
- `Timezone` (`string`) — tag ``json:"timezone,omitzero"``: Timezone: The time zone of the calendar, specified as an IANA Time Zone Database name (e.g., 'America/New_York', 'Europe/London', 'Asia/Tokyo').
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description of the calendar.

#### `type CreateEventParams` (struct)

```go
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
```

CreateEventParams holds input parameters for [Client.CreateEvent] (GOOGLECALENDAR_CREATE_EVENT).

**Campos:**

- `Summary` (`string`) — tag ``json:"summary,omitzero"``: Summary: Summary (title) of the event.
- `EndDate` (`string`) — tag ``json:"end_date,omitzero"``: EndDate: Exclusive end date for an all-day event in YYYY-MM-DD format.
- `Location` (`string`) — tag ``json:"location,omitzero"``: Location: Geographic location of the event as free-form text.
- `Timezone` (`string`) — tag ``json:"timezone,omitzero"``: Timezone: IANA timezone name from the timezone database (e.g., 'America/New_York', 'Europe/London', 'Asia/Jerusalem', 'UTC').
- `Attendees` (`[]json.RawMessage`) — tag ``json:"attendees,omitzero"``: Attendees: List of attendees.
- `EventType` (`string`) — tag ``json:"eventType,omitzero"``: EventType: Type of the event, immutable post-creation.
- `Reminders` (`json.RawMessage`) — tag ``json:"reminders,omitzero"``: Reminders: Input model for reminders.
- `Recurrence` (`[]string`) — tag ``json:"recurrence,omitzero"``: Recurrence: List of RRULE, EXRULE, RDATE, EXDATE lines for recurring events.
- `StartDate` (`string`) — tag ``json:"start_date,omitzero"``: StartDate: Inclusive start date for an all-day event in YYYY-MM-DD format.
- `Visibility` (`string`) — tag ``json:"visibility,omitzero"``: Visibility: Event visibility: 'default', 'public', 'private', or 'confidential'.
- `CalendarID` (`string`) — tag ``json:"calendar_id,omitzero"``: CalendarID: Calendar identifier.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description of the event.
- `EndDatetime` (`string`) — tag ``json:"end_datetime,omitzero"``: EndDatetime: Event end time in ISO 8601 format: YYYY-MM-DDTHH:MM:SS.
- `SendUpdates` (`string`) — tag ``json:"send_updates,omitzero"``: SendUpdates: Options for who should receive notifications about event changes.
- `Transparency` (`string`) — tag ``json:"transparency,omitzero"``: Transparency: 'opaque' (busy) or 'transparent' (available).
- `StartDatetime` (`string`) — tag ``json:"start_datetime,omitzero"``: StartDatetime: Event start time in ISO 8601 format: YYYY-MM-DDTHH:MM:SS.
- `GuestsCanModify` (`*bool`) — tag ``json:"guestsCanModify,omitzero"``: GuestsCanModify: If True, guests can modify the event.
- `ExcludeOrganizer` (`*bool`) — tag ``json:"exclude_organizer,omitzero"``: ExcludeOrganizer: If True, the organizer will NOT be added as an attendee.
- `BirthdayProperties` (`json.RawMessage`) — tag ``json:"birthdayProperties,omitzero"``: BirthdayProperties: Properties for birthday events.
- `CreateMeetingRoom` (`*bool`) — tag ``json:"create_meeting_room,omitzero"``: CreateMeetingRoom: Defaults to True.
- `EventDurationHour` (`*int64`) — tag ``json:"event_duration_hour,omitzero"``: EventDurationHour: Number of hours for the event duration.
- `ExtendedProperties` (`json.RawMessage`) — tag ``json:"extended_properties,omitzero"``: ExtendedProperties: Extended properties of the event for storing custom metadata.
- `FocusTimeProperties` (`json.RawMessage`) — tag ``json:"focusTimeProperties,omitzero"``: FocusTimeProperties: Properties for focusTime events.
- `GuestsCanInviteOthers` (`*bool`) — tag ``json:"guestsCanInviteOthers,omitzero"``: GuestsCanInviteOthers: Whether attendees other than the organizer can invite others to the event.
- `OutOfOfficeProperties` (`json.RawMessage`) — tag ``json:"outOfOfficeProperties,omitzero"``: OutOfOfficeProperties: Properties for outOfOffice events.
- `EventDurationMinutes` (`*int64`) — tag ``json:"event_duration_minutes,omitzero"``: EventDurationMinutes: Duration in minutes (0-59 ONLY).
- `GuestsCanSeeOtherGuests` (`*bool`) — tag ``json:"guestsCanSeeOtherGuests,omitzero"``: GuestsCanSeeOtherGuests: Whether attendees other than the organizer can see who the event's attendees are.
- `WorkingLocationProperties` (`json.RawMessage`) — tag ``json:"workingLocationProperties,omitzero"``: WorkingLocationProperties: Properties for workingLocation events.

#### `type CreateMeetingRequest` (struct)

```go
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
```

CreateMeetingRequest configures [Client.CreateMeeting].

**Campos:**

- `CalendarID` (`string`): CalendarID is the target Google Calendar identifier. Defaults to "primary"
- `Summary` (`string`): Summary is the required meeting title.
- `Start` (`time.Time`): Start is the required meeting start instant.
- `End` (`time.Time`): End is the required meeting end instant; it must be after Start.
- `Description` (`string`): Description is an optional meeting description.
- `Location` (`string`): Location is an optional physical or virtual meeting location.
- `TimeZone` (`string`): TimeZone is an optional IANA timezone name (for example,
- `Attendees` (`[]string`): Attendees is an optional list of guest email addresses.
- `WithMeet` (`bool`): WithMeet controls whether a Google Meet conference room is created.
- `SendUpdates` (`string`): SendUpdates controls who receives email notifications for the new event:

#### `type DeleteACLParams` (struct)

```go
type DeleteACLParams struct {
	// RuleID: ACL rule identifier.
	RuleID string `json:"rule_id"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendar_id"`
}
```

DeleteACLParams holds input parameters for [Client.DeleteACL] (GOOGLECALENDAR_ACL_DELETE).

**Campos:**

- `RuleID` (`string`) — tag ``json:"rule_id"``: RuleID: ACL rule identifier.
- `CalendarID` (`string`) — tag ``json:"calendar_id"``: CalendarID: Calendar identifier.

#### `type DeleteCalendarListEntryParams` (struct)

```go
type DeleteCalendarListEntryParams struct {
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendar_id"`
}
```

DeleteCalendarListEntryParams holds input parameters for [Client.DeleteCalendarListEntry] (GOOGLECALENDAR_CALENDAR_LIST_DELETE).

**Campos:**

- `CalendarID` (`string`) — tag ``json:"calendar_id"``: CalendarID: Calendar identifier.

#### `type DeleteCalendarParams` (struct)

```go
type DeleteCalendarParams struct {
	// CalendarID: Calendar identifier for a secondary calendar you own or have delete permissions on.
	CalendarID string `json:"calendar_id"`
}
```

DeleteCalendarParams holds input parameters for [Client.DeleteCalendar] (GOOGLECALENDAR_CALENDARS_DELETE).

**Campos:**

- `CalendarID` (`string`) — tag ``json:"calendar_id"``: CalendarID: Calendar identifier for a secondary calendar you own or have delete permissions on.

#### `type DeleteEventParams` (struct)

```go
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
```

DeleteEventParams holds input parameters for [Client.DeleteEvent] (GOOGLECALENDAR_DELETE_EVENT).

**Campos:**

- `EventID` (`string`) — tag ``json:"event_id"``: EventID: Unique identifier of the event to delete.
- `CalendarID` (`string`) — tag ``json:"calendar_id,omitzero"``: CalendarID: Identifier of the Google Calendar (e.g., email address, specific ID, or 'primary' for the authenticated user's main calendar) from which...
- `SendUpdates` (`string`) — tag ``json:"send_updates,omitzero"``: SendUpdates: Options for who should receive notifications about event changes.
- `SendNotifications` (`*bool`) — tag ``json:"send_notifications,omitzero"``: SendNotifications: Deprecated. Whether to send notifications about the deletion of the event. Note that some emails might still be sent.

#### `type DuplicateCalendarParams` (struct)

```go
type DuplicateCalendarParams struct {
	// Summary: Title for the new Google Calendar to be created.
	Summary string `json:"summary"`
}
```

DuplicateCalendarParams holds input parameters for [Client.DuplicateCalendar] (GOOGLECALENDAR_DUPLICATE_CALENDAR).

**Campos:**

- `Summary` (`string`) — tag ``json:"summary"``: Summary: Title for the new Google Calendar to be created.

#### `type EventSummary` (struct)

```go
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
```

EventSummary holds the recognized fields of a single calendar event returned
by [Client.UpcomingEvents].

**Campos:**

- `ID` (`string`): ID is the Google Calendar event identifier.
- `Summary` (`string`): Summary is the event title.
- `Start` (`time.Time`): Start is the event start time. For all-day events (AllDay == true), Start
- `End` (`time.Time`): End is the event end time. For all-day events (AllDay == true), End is
- `AllDay` (`bool`): AllDay reports whether the event is an all-day date event rather than a
- `HTMLLink` (`string`): HTMLLink is the Google Calendar web URL when available.
- `MeetLink` (`string`): MeetLink is the Google Meet join URL when available.
- `Location` (`string`): Location is the event location when available.
- `Status` (`string`): Status is the event status when available.
- `AttendeesCount` (`int`): AttendeesCount is the number of attendees listed on the event.

#### `type FindEventParams` (struct)

```go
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
```

FindEventParams holds input parameters for [Client.FindEvent] (GOOGLECALENDAR_FIND_EVENT).

**Campos:**

- `Query` (`string`) — tag ``json:"query,omitzero"``: Query: Free-text search terms to find events.
- `OrderBy` (`string`) — tag ``json:"order_by,omitzero"``: OrderBy: Order of events: 'startTime' (ascending by start time) or 'updated' (ascending by last modification time).
- `TimeMax` (`string`) — tag ``json:"time_max,omitzero"``: TimeMax: Upper bound (exclusive) for an event's start time to filter by.
- `TimeMin` (`string`) — tag ``json:"time_min,omitzero"``: TimeMin: Lower bound (exclusive) for an event's end time to filter by.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Token from a previous response's `nextPageToken` to fetch the subsequent page of results.
- `CalendarID` (`string`) — tag ``json:"calendar_id,omitzero"``: CalendarID: Identifier of the Google Calendar to query.
- `EventTypes` (`[]string`) — tag ``json:"event_types,omitzero"``: EventTypes: Event types to include.
- `MaxResults` (`*int64`) — tag ``json:"max_results,omitzero"``: MaxResults: Maximum number of events per page (1-2500).
- `UpdatedMin` (`string`) — tag ``json:"updated_min,omitzero"``: UpdatedMin: Lower bound (exclusive) for an event's last modification time to filter by.
- `ShowDeleted` (`*bool`) — tag ``json:"show_deleted,omitzero"``: ShowDeleted: Include events whose status is 'cancelled'.
- `SingleEvents` (`*bool`) — tag ``json:"single_events,omitzero"``: SingleEvents: When true, recurring event series are expanded into their individual instances.

#### `type FindFreeSlotsParams` (struct)

```go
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
```

FindFreeSlotsParams holds input parameters for [Client.FindFreeSlots] (GOOGLECALENDAR_FIND_FREE_SLOTS).

**Campos:**

- `Items` (`[]string`) — tag ``json:"items,omitzero"``: Items: List of calendar identifiers to query for free/busy information.
- `TimeMax` (`string`) — tag ``json:"time_max,omitzero"``: TimeMax: End datetime for the query interval.
- `TimeMin` (`string`) — tag ``json:"time_min,omitzero"``: TimeMin: Start datetime for the query interval.
- `Timezone` (`string`) — tag ``json:"timezone,omitzero"``: Timezone: IANA timezone identifier (e.g., 'America/New_York', 'Europe/London', 'Asia/Tokyo').
- `GroupExpansionMax` (`*int64`) — tag ``json:"group_expansion_max,omitzero"``: GroupExpansionMax: Maximum calendar identifiers to return for a single group.
- `CalendarExpansionMax` (`*int64`) — tag ``json:"calendar_expansion_max,omitzero"``: CalendarExpansionMax: Maximum calendars for which FreeBusy information is provided.

#### `type FreeSlotsRequest` (struct)

```go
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
```

FreeSlotsRequest configures [Client.FreeSlots].

**Campos:**

- `Calendars` (`[]string`): Calendars lists the calendar IDs to check. Defaults to ["primary"] when
- `From` (`time.Time`): From is the required start of the search window.
- `Until` (`time.Time`): Until is the required end of the search window; it must be after From.
- `TimeZone` (`string`): TimeZone is an optional IANA timezone name. Defaults to From.Location()'s
- `MinDuration` (`time.Duration`): MinDuration filters out free slots shorter than this duration when

#### `type FreeSlotsResult` (struct)

```go
type FreeSlotsResult struct {
	// Slots lists the recognized free time windows matching MinDuration.
	Slots []TimeSlot
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the original JSON payload returned by the tool.
	Raw json.RawMessage
}
```

FreeSlotsResult holds the parsed free windows and the original JSON payload
returned by Composio.

**Campos:**

- `Slots` (`[]TimeSlot`): Slots lists the recognized free time windows matching MinDuration.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the original JSON payload returned by the tool.

#### `type GetACLParams` (struct)

```go
type GetACLParams struct {
	// RuleID: ACL rule identifier.
	RuleID string `json:"rule_id"`
	// CalendarID: Calendar identifier.
	CalendarID string `json:"calendar_id"`
}
```

GetACLParams holds input parameters for [Client.GetACL] (GOOGLECALENDAR_ACL_GET).

**Campos:**

- `RuleID` (`string`) — tag ``json:"rule_id"``: RuleID: ACL rule identifier.
- `CalendarID` (`string`) — tag ``json:"calendar_id"``: CalendarID: Calendar identifier.

#### `type GetCalendarListEntryParams` (struct)

```go
type GetCalendarListEntryParams struct {
	// CalendarID: Required. The calendar identifier for the single calendar to retrieve. Use 'primary' for the primary calendar of the authenticated user,...
	CalendarID string `json:"calendarId"`
}
```

GetCalendarListEntryParams holds input parameters for [Client.GetCalendarListEntry] (GOOGLECALENDAR_CALENDAR_LIST_GET).

**Campos:**

- `CalendarID` (`string`) — tag ``json:"calendarId"``: CalendarID: Required. The calendar identifier for the single calendar to retrieve. Use 'primary' for the primary calendar of the authenticated user,...

#### `type GetCalendarParams` (struct)

```go
type GetCalendarParams struct {
	// CalendarID: Identifier of the Google Calendar to retrieve.
	CalendarID string `json:"calendar_id,omitzero"`
}
```

GetCalendarParams holds input parameters for [Client.GetCalendar] (GOOGLECALENDAR_GET_CALENDAR).

**Campos:**

- `CalendarID` (`string`) — tag ``json:"calendar_id,omitzero"``: CalendarID: Identifier of the Google Calendar to retrieve.

#### `type GetCalendarProfileParams` (struct)

```go
type GetCalendarProfileParams struct {
}
```

GetCalendarProfileParams holds input parameters for [Client.GetCalendarProfile] (GOOGLECALENDAR_GET_CALENDAR_PROFILE).

#### `type GetColorsParams` (struct)

```go
type GetColorsParams struct {
}
```

GetColorsParams holds input parameters for [Client.GetColors] (GOOGLECALENDAR_COLORS_GET).

#### `type GetCurrentDateTimeParams` (struct)

```go
type GetCurrentDateTimeParams struct {
	// Timezone: Timezone specification.
	Timezone string `json:"timezone,omitzero"`
}
```

GetCurrentDateTimeParams holds input parameters for [Client.GetCurrentDateTime] (GOOGLECALENDAR_GET_CURRENT_DATE_TIME).

**Campos:**

- `Timezone` (`string`) — tag ``json:"timezone,omitzero"``: Timezone: Timezone specification.

#### `type GetCurrentUserParams` (struct)

```go
type GetCurrentUserParams struct {
}
```

GetCurrentUserParams holds input parameters for [Client.GetCurrentUser] (GOOGLECALENDAR_GET_CURRENT_USER).

#### `type GetEventParams` (struct)

```go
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
```

GetEventParams holds input parameters for [Client.GetEvent] (GOOGLECALENDAR_EVENTS_GET).

**Campos:**

- `EventID` (`string`) — tag ``json:"event_id"``: EventID: REQUIRED. The unique identifier of the specific event to retrieve. You must already know this ID (e.g., from a previous EVENTS_LIST call...
- `TimeZone` (`string`) — tag ``json:"time_zone,omitzero"``: TimeZone: Time zone used in the response.
- `CalendarID` (`string`) — tag ``json:"calendar_id,omitzero"``: CalendarID: Identifier of the Google Calendar (e.g., email address, specific ID, or 'primary' for the authenticated user's main calendar) from which...
- `MaxAttendees` (`*int64`) — tag ``json:"max_attendees,omitzero"``: MaxAttendees: Maximum number of attendees to include in the response.

#### `type GetSettingParams` (struct)

```go
type GetSettingParams struct {
	// Setting: The identifier of the user setting to retrieve.
	Setting string `json:"setting"`
}
```

GetSettingParams holds input parameters for [Client.GetSetting] (GOOGLECALENDAR_SETTINGS_GET).

**Campos:**

- `Setting` (`string`) — tag ``json:"setting"``: Setting: The identifier of the user setting to retrieve.

#### `type ImportEventParams` (struct)

```go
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
```

ImportEventParams holds input parameters for [Client.ImportEvent] (GOOGLECALENDAR_EVENTS_IMPORT).

**Campos:**

- `End` (`json.RawMessage`) — tag ``json:"end"``: End: The (exclusive) end time of the event.
- `Start` (`json.RawMessage`) — tag ``json:"start"``: Start: The (inclusive) start time of the event.
- `Source` (`json.RawMessage`) — tag ``json:"source,omitzero"``: Source: Source from which the event was created.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Status of the event.
- `ColorID` (`string`) — tag ``json:"colorId,omitzero"``: ColorID: The color of the event.
- `ICalUid` (`string`) — tag ``json:"iCalUID"``: ICalUid: Event unique identifier as defined in RFC5545.
- `Summary` (`string`) — tag ``json:"summary,omitzero"``: Summary: Title of the event.
- `Location` (`string`) — tag ``json:"location,omitzero"``: Location: Geographic location of the event as free-form text.
- `Sequence` (`*int64`) — tag ``json:"sequence,omitzero"``: Sequence: Sequence number as per iCalendar.
- `Attendees` (`[]json.RawMessage`) — tag ``json:"attendees,omitzero"``: Attendees: The attendees of the event.
- `Reminders` (`json.RawMessage`) — tag ``json:"reminders,omitzero"``: Reminders: Information about the event's reminders for the authenticated user.
- `Recurrence` (`[]string`) — tag ``json:"recurrence,omitzero"``: Recurrence: List of RRULE, EXRULE, RDATE and EXDATE lines for a recurring event, as specified in RFC5545.
- `Visibility` (`string`) — tag ``json:"visibility,omitzero"``: Visibility: Visibility of the event.
- `Attachments` (`[]json.RawMessage`) — tag ``json:"attachments,omitzero"``: Attachments: File attachments for the event.
- `CalendarID` (`string`) — tag ``json:"calendar_id,omitzero"``: CalendarID: Calendar identifier.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description of the event.
- `Transparency` (`string`) — tag ``json:"transparency,omitzero"``: Transparency: Whether the event blocks time on the calendar.
- `GuestsCanModify` (`*bool`) — tag ``json:"guestsCanModify,omitzero"``: GuestsCanModify: Whether attendees other than the organizer can modify the event.
- `ExtendedProperties` (`json.RawMessage`) — tag ``json:"extendedProperties,omitzero"``: ExtendedProperties: Extended properties of the event.
- `SupportsAttachments` (`*bool`) — tag ``json:"supportsAttachments,omitzero"``: SupportsAttachments: Whether API client performing operation supports event attachments.
- `ConferenceDataVersion` (`*int64`) — tag ``json:"conferenceDataVersion,omitzero"``: ConferenceDataVersion: Version number of conference data supported by the API client.
- `GuestsCanInviteOthers` (`*bool`) — tag ``json:"guestsCanInviteOthers,omitzero"``: GuestsCanInviteOthers: Whether attendees other than the organizer can invite others to the event.
- `GuestsCanSeeOtherGuests` (`*bool`) — tag ``json:"guestsCanSeeOtherGuests,omitzero"``: GuestsCanSeeOtherGuests: Whether attendees other than the organizer can see who the event's attendees are.

#### `type InsertACLParams` (struct)

```go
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
```

InsertACLParams holds input parameters for [Client.InsertACL] (GOOGLECALENDAR_ACL_INSERT).

**Campos:**

- `Role` (`string`) — tag ``json:"role"``: Role: The role assigned to the scope.
- `Scope` (`json.RawMessage`) — tag ``json:"scope"``: Scope: The extent to which calendar access is granted by this ACL rule.
- `CalendarID` (`string`) — tag ``json:"calendar_id"``: CalendarID: Calendar identifier.
- `SendNotifications` (`*bool`) — tag ``json:"send_notifications,omitzero"``: SendNotifications: Whether to send notifications about the calendar sharing change.

#### `type InsertCalendarListEntryParams` (struct)

```go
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
```

InsertCalendarListEntryParams holds input parameters for [Client.InsertCalendarListEntry] (GOOGLECALENDAR_CALENDAR_LIST_INSERT).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The identifier of the calendar to insert.
- `Hidden` (`*bool`) — tag ``json:"hidden,omitzero"``: Hidden: Whether the calendar has been hidden from the list.
- `ColorID` (`string`) — tag ``json:"colorId,omitzero"``: ColorID: The color of the calendar.
- `Selected` (`*bool`) — tag ``json:"selected,omitzero"``: Selected: Whether the calendar is selected and visible in the calendar list.
- `BackgroundColor` (`string`) — tag ``json:"backgroundColor,omitzero"``: BackgroundColor: The background color of the calendar in the Web UI.
- `ForegroundColor` (`string`) — tag ``json:"foregroundColor,omitzero"``: ForegroundColor: The foreground color of the calendar in the Web UI.
- `SummaryOverride` (`string`) — tag ``json:"summaryOverride,omitzero"``: SummaryOverride: The summary that the authenticated user has set for this calendar.
- `ColorRGBFormat` (`*bool`) — tag ``json:"color_rgb_format,omitzero"``: ColorRGBFormat: Whether to use the foregroundColor and backgroundColor fields to write the calendar colors (RGB).
- `DefaultReminders` (`[]json.RawMessage`) — tag ``json:"defaultReminders,omitzero"``: DefaultReminders: The default reminders that the authenticated user has for this calendar.
- `NotificationSettings` (`json.RawMessage`) — tag ``json:"notificationSettings,omitzero"``: NotificationSettings: The notifications that the authenticated user is receiving for this calendar.

#### `type ListACLsParams` (struct)

```go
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
```

ListACLsParams holds input parameters for [Client.ListACLs] (GOOGLECALENDAR_ACL_LIST).

**Campos:**

- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token specifying which result page to return.
- `SyncToken` (`string`) — tag ``json:"syncToken,omitzero"``: SyncToken: Token obtained from the nextSyncToken field returned on the last page of a previous list operation.
- `CalendarID` (`string`) — tag ``json:"calendarId"``: CalendarID: Calendar identifier.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of entries returned on one result page.
- `ShowDeleted` (`*bool`) — tag ``json:"showDeleted,omitzero"``: ShowDeleted: Whether to include deleted ACLs in the result.

#### `type ListBuildingsParams` (struct)

```go
type ListBuildingsParams struct {
	// Customer: The unique ID for the customer's Google Workspace account.
	Customer string `json:"customer,omitzero"`
	// PageToken: Token to specify the next page in the list.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of buildings to return per page.
	MaxResults *int64 `json:"maxResults,omitzero"`
}
```

ListBuildingsParams holds input parameters for [Client.ListBuildings] (GOOGLECALENDAR_LIST_BUILDINGS).

**Campos:**

- `Customer` (`string`) — tag ``json:"customer,omitzero"``: Customer: The unique ID for the customer's Google Workspace account.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token to specify the next page in the list.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of buildings to return per page.

#### `type ListCalendarResourcesParams` (struct)

```go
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
```

ListCalendarResourcesParams holds input parameters for [Client.ListCalendarResources] (GOOGLECALENDAR_LIST_CALENDAR_RESOURCES).

**Campos:**

- `Query` (`string`) — tag ``json:"query,omitzero"``: Query: Search query to filter calendar resources.
- `OrderBy` (`string`) — tag ``json:"orderBy,omitzero"``: OrderBy: Specifies sorting order for results.
- `Customer` (`string`) — tag ``json:"customer,omitzero"``: Customer: The unique ID for the customer's Google Workspace account.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token for retrieving subsequent pages in paginated results.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of results to return per page.

#### `type ListCalendarsParams` (struct)

```go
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
```

ListCalendarsParams holds input parameters for [Client.ListCalendars] (GOOGLECALENDAR_LIST_CALENDARS).

**Campos:**

- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Token for the page of results to return, from a previous response.
- `SyncToken` (`string`) — tag ``json:"sync_token,omitzero"``: SyncToken: Sync token from a previous list request to get only changed entries; showDeleted, showHidden, and pageToken are ignored if provided.
- `MaxResults` (`*int64`) — tag ``json:"max_results,omitzero"``: MaxResults: Maximum calendars to return on one page.
- `ShowHidden` (`*bool`) — tag ``json:"show_hidden,omitzero"``: ShowHidden: Include calendars not typically shown in the UI.
- `ShowDeleted` (`*bool`) — tag ``json:"show_deleted,omitzero"``: ShowDeleted: Include deleted calendars in the result.
- `MinAccessRole` (`string`) — tag ``json:"min_access_role,omitzero"``: MinAccessRole: Minimum access role for returned calendars: 'freeBusyReader', 'reader', 'writerWithoutPrivateAccess', 'writer', or 'owner'.

#### `type ListEventInstancesParams` (struct)

```go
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
```

ListEventInstancesParams holds input parameters for [Client.ListEventInstances] (GOOGLECALENDAR_EVENTS_INSTANCES).

**Campos:**

- `EventID` (`string`) — tag ``json:"eventId"``: EventID: REQUIRED. The ID of the recurring event whose instances you want to retrieve. You must first use GOOGLECALENDAR_FIND_EVENT or...
- `TimeMax` (`string`) — tag ``json:"timeMax,omitzero"``: TimeMax: Upper bound (exclusive) for an event's start time to filter by.
- `TimeMin` (`string`) — tag ``json:"timeMin,omitzero"``: TimeMin: Lower bound (inclusive) for an event's end time to filter by.
- `TimeZone` (`string`) — tag ``json:"timeZone,omitzero"``: TimeZone: Time zone used in the response.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token specifying which result page to return.
- `CalendarID` (`string`) — tag ``json:"calendarId"``: CalendarID: Calendar identifier.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of events returned on one result page.
- `ShowDeleted` (`*bool`) — tag ``json:"showDeleted,omitzero"``: ShowDeleted: Whether to include deleted events (with status equals "cancelled") in the result.
- `MaxAttendees` (`*int64`) — tag ``json:"maxAttendees,omitzero"``: MaxAttendees: The maximum number of attendees to include in the response.
- `OriginalStart` (`string`) — tag ``json:"originalStart,omitzero"``: OriginalStart: The original start time of the instance in the result.

#### `type ListEventsAllCalendarsParams` (struct)

```go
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
```

ListEventsAllCalendarsParams holds input parameters for [Client.ListEventsAllCalendars] (GOOGLECALENDAR_EVENTS_LIST_ALL_CALENDARS).

**Campos:**

- `Q` (`string`) — tag ``json:"q,omitzero"``: Q: Free text search terms to find events that match these terms in any field, except for extended properties.
- `TimeMax` (`string`) — tag ``json:"time_max"``: TimeMax: Upper bound (exclusive) for an event's start time to filter by.
- `TimeMin` (`string`) — tag ``json:"time_min"``: TimeMin: Lower bound (exclusive) for an event's end time to filter by.
- `EventTypes` (`[]string`) — tag ``json:"event_types,omitzero"``: EventTypes: Event types to return.
- `CalendarIDs` (`[]string`) — tag ``json:"calendar_ids,omitzero"``: CalendarIDs: Optional list of up to 50 specific calendar IDs to query.
- `ShowDeleted` (`*bool`) — tag ``json:"show_deleted,omitzero"``: ShowDeleted: Whether to include deleted events (with status equals 'cancelled') in the result.
- `SingleEvents` (`*bool`) — tag ``json:"single_events,omitzero"``: SingleEvents: Whether to expand recurring events into instances and only return single one-off events and instances of recurring events.
- `ResponseDetail` (`string`) — tag ``json:"response_detail,omitzero"``: ResponseDetail: Level of detail in the response.
- `MaxResultsPerCalendar` (`*int64`) — tag ``json:"max_results_per_calendar,omitzero"``: MaxResultsPerCalendar: Maximum number of events requested per API page for each calendar, from 1 to 2500.

#### `type ListEventsParams` (struct)

```go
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
```

ListEventsParams holds input parameters for [Client.ListEvents] (GOOGLECALENDAR_EVENTS_LIST).

**Campos:**

- `Query` (`string`) — tag ``json:"query,omitzero"``: Query: Free text search terms to find events that match these terms in various fields.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Google partial-response selector that limits which fields are returned.
- `ICalUid` (`string`) — tag ``json:"iCalUID,omitzero"``: ICalUid: Specifies an event ID in the iCalendar format to be provided in the response.
- `OrderBy` (`string`) — tag ``json:"orderBy,omitzero"``: OrderBy: The order of the events returned in the result.
- `TimeMax` (`string`) — tag ``json:"timeMax,omitzero"``: TimeMax: Upper bound (exclusive) for an event's start time to filter by.
- `TimeMin` (`string`) — tag ``json:"timeMin,omitzero"``: TimeMin: Lower bound (exclusive) for an event's end time to filter by.
- `TimeZone` (`string`) — tag ``json:"timeZone,omitzero"``: TimeZone: Time zone used in the response for formatting event times.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Opaque pagination token from a previous response's nextPageToken field.
- `SyncToken` (`string`) — tag ``json:"syncToken,omitzero"``: SyncToken: Token from nextSyncToken to return only entries changed since the last list.
- `CalendarID` (`string`) — tag ``json:"calendarId,omitzero"``: CalendarID: Calendar identifier.
- `EventTypes` (`[]string`) — tag ``json:"eventTypes,omitzero"``: EventTypes: Event types to return.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of events returned on one result page.
- `UpdatedMin` (`string`) — tag ``json:"updatedMin,omitzero"``: UpdatedMin: Lower bound for an event's last modification time (RFC3339).
- `ShowDeleted` (`*bool`) — tag ``json:"showDeleted,omitzero"``: ShowDeleted: Include cancelled events (status="cancelled").
- `MaxAttendees` (`*int64`) — tag ``json:"maxAttendees,omitzero"``: MaxAttendees: The maximum number of attendees to include in the response.
- `SingleEvents` (`*bool`) — tag ``json:"singleEvents,omitzero"``: SingleEvents: Whether to expand recurring events into instances and only return single one-off events and instances of recurring events.
- `AlwaysIncludeEmail` (`*bool`) — tag ``json:"alwaysIncludeEmail,omitzero"``: AlwaysIncludeEmail: Deprecated and ignored.
- `ShowHiddenInvitations` (`*bool`) — tag ``json:"showHiddenInvitations,omitzero"``: ShowHiddenInvitations: Whether to include hidden invitations in the result.
- `SharedExtendedProperty` (`string`) — tag ``json:"sharedExtendedProperty,omitzero"``: SharedExtendedProperty: Extended properties constraint specified as propertyName=value.
- `PrivateExtendedProperty` (`string`) — tag ``json:"privateExtendedProperty,omitzero"``: PrivateExtendedProperty: Extended properties constraint specified as propertyName=value.

#### `type ListSettingsLegacyParams` (struct)

```go
type ListSettingsLegacyParams struct {
	// PageToken: Token for pagination to retrieve subsequent result pages.
	PageToken string `json:"pageToken,omitzero"`
	// MaxResults: Maximum number of settings to return.
	MaxResults *int64 `json:"maxResults,omitzero"`
}
```

ListSettingsLegacyParams holds input parameters for [Client.ListSettingsLegacy] (GOOGLECALENDAR_LIST_SETTINGS).

**Campos:**

- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token for pagination to retrieve subsequent result pages.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of settings to return.

#### `type ListSettingsParams` (struct)

```go
type ListSettingsParams struct {
	// PageToken: Token specifying which result page to return.
	PageToken string `json:"pageToken,omitzero"`
	// SyncToken: Token obtained from the nextSyncToken field returned on the last page of results from the previous list request.
	SyncToken string `json:"syncToken,omitzero"`
	// MaxResults: Maximum number of entries returned on one result page.
	MaxResults *int64 `json:"maxResults,omitzero"`
}
```

ListSettingsParams holds input parameters for [Client.ListSettings] (GOOGLECALENDAR_SETTINGS_LIST).

**Campos:**

- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token specifying which result page to return.
- `SyncToken` (`string`) — tag ``json:"syncToken,omitzero"``: SyncToken: Token obtained from the nextSyncToken field returned on the last page of results from the previous list request.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of entries returned on one result page.

#### `type MeetingResult` (struct)

```go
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
```

MeetingResult holds the fields recognized from a meeting creation or
rescheduling response, alongside the raw JSON payload returned by Composio.

**Campos:**

- `EventID` (`string`): EventID is the Google Calendar event identifier.
- `Summary` (`string`): Summary is the event title reported by Google Calendar.
- `Start` (`time.Time`): Start is the parsed event start time when present in the response. If the
- `End` (`time.Time`): End is the parsed event end time when present in the response. If the
- `HTMLLink` (`string`): HTMLLink is the Google Calendar web URL for the event when available.
- `MeetLink` (`string`): MeetLink is the Google Meet join URL when available.
- `Status` (`string`): Status is the event status (for example, "confirmed") when available.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the original JSON payload returned by the tool.

#### `type MoveEventParams` (struct)

```go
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
```

MoveEventParams holds input parameters for [Client.MoveEvent] (GOOGLECALENDAR_EVENTS_MOVE).

**Campos:**

- `EventID` (`string`) — tag ``json:"event_id"``: EventID: Event identifier.
- `CalendarID` (`string`) — tag ``json:"calendar_id"``: CalendarID: Calendar identifier of the source calendar.
- `Destination` (`string`) — tag ``json:"destination"``: Destination: Calendar identifier of the destination calendar.
- `SendUpdates` (`string`) — tag ``json:"send_updates,omitzero"``: SendUpdates: Options for who should receive notifications about event changes.

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a Google Calendar [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every Google Calendar tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every Google Calendar
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio Google Calendar toolkit version
(default [DefaultVersion]).

#### `type PatchACLParams` (struct)

```go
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
```

PatchACLParams holds input parameters for [Client.PatchACL] (GOOGLECALENDAR_ACL_PATCH).

**Campos:**

- `Role` (`string`) — tag ``json:"role,omitzero"``: Role: The role assigned to the scope.
- `Scope` (`json.RawMessage`) — tag ``json:"scope,omitzero"``: Scope: The extent to which calendar access is granted by this ACL rule.
- `RuleID` (`string`) — tag ``json:"rule_id"``: RuleID: ACL rule identifier of an existing rule.
- `CalendarID` (`string`) — tag ``json:"calendar_id"``: CalendarID: Calendar identifier.
- `SendNotifications` (`*bool`) — tag ``json:"send_notifications,omitzero"``: SendNotifications: Whether to send notifications about the calendar sharing change.

#### `type PatchCalendarListEntryParams` (struct)

```go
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
```

PatchCalendarListEntryParams holds input parameters for [Client.PatchCalendarListEntry] (GOOGLECALENDAR_CALENDAR_LIST_PATCH).

**Campos:**

- `Hidden` (`*bool`) — tag ``json:"hidden,omitzero"``: Hidden: Whether calendar is hidden.
- `ColorID` (`string`) — tag ``json:"colorId,omitzero"``: ColorID: ID for calendar color from colors endpoint.
- `Selected` (`*bool`) — tag ``json:"selected,omitzero"``: Selected: Whether calendar content shows in UI.
- `CalendarID` (`string`) — tag ``json:"calendar_id"``: CalendarID: Calendar identifier.
- `ColorRGBFormat` (`*bool`) — tag ``json:"colorRgbFormat,omitzero"``: ColorRGBFormat: Whether to use RGB for foreground/background colors.
- `BackgroundColor` (`string`) — tag ``json:"backgroundColor,omitzero"``: BackgroundColor: Hex color for calendar background.
- `ForegroundColor` (`string`) — tag ``json:"foregroundColor,omitzero"``: ForegroundColor: Hex color for calendar foreground.
- `SummaryOverride` (`string`) — tag ``json:"summaryOverride,omitzero"``: SummaryOverride: User-set summary for the calendar.
- `DefaultReminders` (`[]json.RawMessage`) — tag ``json:"defaultReminders,omitzero"``: DefaultReminders: List of default reminders.
- `NotificationSettings` (`json.RawMessage`) — tag ``json:"notificationSettings,omitzero"``: NotificationSettings: Notification settings for the calendar.

#### `type PatchCalendarParams` (struct)

```go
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
```

PatchCalendarParams holds input parameters for [Client.PatchCalendar] (GOOGLECALENDAR_PATCH_CALENDAR).

**Campos:**

- `Summary` (`string`) — tag ``json:"summary,omitzero"``: Summary: New title for the calendar; cannot be an empty string when provided.
- `Location` (`string`) — tag ``json:"location,omitzero"``: Location: New geographic location of the calendar (e.g., 'Paris, France').
- `Timezone` (`string`) — tag ``json:"timezone,omitzero"``: Timezone: New IANA Time Zone Database name for the calendar (e.g., 'Europe/Zurich', 'America/New_York').
- `CalendarID` (`string`) — tag ``json:"calendar_id"``: CalendarID: The unique identifier of the Google Calendar to update.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New description for the calendar.

#### `type PatchEventParams` (struct)

```go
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
```

PatchEventParams holds input parameters for [Client.PatchEvent] (GOOGLECALENDAR_PATCH_EVENT).

**Campos:**

- `Source` (`json.RawMessage`) — tag ``json:"source,omitzero"``: Source: Input model for event source.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Status of the event.
- `Summary` (`string`) — tag ``json:"summary,omitzero"``: Summary: New title for the event.
- `ColorID` (`string`) — tag ``json:"color_id,omitzero"``: ColorID: Color ID for the event (1-11).
- `EndTime` (`string`) — tag ``json:"end_time,omitzero"``: EndTime: New end time (RFC3339 timestamp, e.g., '2024-07-01T11:00:00-07:00').
- `EventID` (`string`) — tag ``json:"event_id"``: EventID: The unique technical identifier of the event to update.
- `Location` (`string`) — tag ``json:"location,omitzero"``: Location: New geographic location (physical address or virtual meeting link).
- `Sequence` (`*int64`) — tag ``json:"sequence,omitzero"``: Sequence: Sequence number as per iCalendar specification.
- `Timezone` (`string`) — tag ``json:"timezone,omitzero"``: Timezone: IANA Time Zone Database name for start/end times (e.g., 'America/Los_Angeles').
- `Attendees` (`[]string`) — tag ``json:"attendees,omitzero"``: Attendees: List of valid email addresses for attendees (e.g., 'user@example.com').
- `Reminders` (`json.RawMessage`) — tag ``json:"reminders,omitzero"``: Reminders: Input model for reminders.
- `Recurrence` (`[]string`) — tag ``json:"recurrence,omitzero"``: Recurrence: RRULE, EXRULE, RDATE and EXDATE lines per RFC5545 for recurring events.
- `StartTime` (`string`) — tag ``json:"start_time,omitzero"``: StartTime: New start time (RFC3339 timestamp, e.g., '2024-07-01T10:00:00-07:00').
- `Visibility` (`string`) — tag ``json:"visibility,omitzero"``: Visibility: Visibility of the event.
- `Attachments` (`[]json.RawMessage`) — tag ``json:"attachments,omitzero"``: Attachments: File attachments (max 25).
- `CalendarID` (`string`) — tag ``json:"calendar_id"``: CalendarID: Identifier of the calendar.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New description for the event; can include HTML.
- `SendUpdates` (`string`) — tag ``json:"send_updates,omitzero"``: SendUpdates: Whether to send update notifications to attendees.
- `Transparency` (`string`) — tag ``json:"transparency,omitzero"``: Transparency: Whether the event blocks time on the calendar.
- `MaxAttendees` (`*int64`) — tag ``json:"max_attendees,omitzero"``: MaxAttendees: Maximum attendees in response; does not affect invited count.
- `RsvpResponse` (`string`) — tag ``json:"rsvp_response,omitzero"``: RsvpResponse: RSVP response status for the authenticated user.
- `ConferenceData` (`json.RawMessage`) — tag ``json:"conference_data,omitzero"``: ConferenceData: Input model for conference data.
- `AttendeesOmitted` (`*bool`) — tag ``json:"attendees_omitted,omitzero"``: AttendeesOmitted: Whether attendees may have been omitted from the event's representation.
- `GuestsCanModify` (`*bool`) — tag ``json:"guests_can_modify,omitzero"``: GuestsCanModify: Whether attendees other than the organizer can modify the event (default: false).
- `AnyoneCanAddSelf` (`*bool`) — tag ``json:"anyone_can_add_self,omitzero"``: AnyoneCanAddSelf: Whether anyone can invite themselves to the event (default: false).
- `ExtendedProperties` (`json.RawMessage`) — tag ``json:"extended_properties,omitzero"``: ExtendedProperties: Input model for extended properties.
- `SupportsAttachments` (`*bool`) — tag ``json:"supports_attachments,omitzero"``: SupportsAttachments: Client application supports event attachments.
- `FocusTimeProperties` (`json.RawMessage`) — tag ``json:"focus_time_properties,omitzero"``: FocusTimeProperties: Input model for focus time properties.
- `ConferenceDataVersion` (`*int64`) — tag ``json:"conference_data_version,omitzero"``: ConferenceDataVersion: API client's conference data support version.
- `GuestsCanInviteOthers` (`*bool`) — tag ``json:"guests_can_invite_others,omitzero"``: GuestsCanInviteOthers: Whether attendees other than the organizer can invite others (default: true).
- `OutOfOfficeProperties` (`json.RawMessage`) — tag ``json:"out_of_office_properties,omitzero"``: OutOfOfficeProperties: Input model for out-of-office properties.
- `GuestsCanSeeOtherGuests` (`*bool`) — tag ``json:"guests_can_see_other_guests,omitzero"``: GuestsCanSeeOtherGuests: Whether attendees can see who the event's attendees are (default: true).
- `WorkingLocationProperties` (`json.RawMessage`) — tag ``json:"working_location_properties,omitzero"``: WorkingLocationProperties: Input model for working location properties.

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Google Calendar tool slug.
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by the execution.
	Message string
	// Code is the upstream error code or reason extracted from the provider
	// payload when available.
	Code string
	// Status is the upstream HTTP status code when reported.
	Status int
	// Data holds the raw JSON data payload returned alongside the failure,
	// already redacted of request secrets by the Composio base client.
	Data json.RawMessage
	// Err is the underlying [*composio.ToolExecutionError].
	Err *composio.ToolExecutionError
}
```

ProviderError represents a failure that originated in the Google Calendar API
while executing a Composio Google Calendar tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream provider fields such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Google Calendar tool slug.
- `LogID` (`string`): LogID is the Composio execution log identifier for debugging.
- `Message` (`string`): Message is the sanitized error message reported by the execution.
- `Code` (`string`): Code is the upstream error code or reason extracted from the provider
- `Status` (`int`): Status is the upstream HTTP status code when reported.
- `Data` (`json.RawMessage`): Data holds the raw JSON data payload returned alongside the failure,
- `Err` (`*composio.ToolExecutionError`): Err is the underlying [*composio.ToolExecutionError].

**Métodos:**

```go
func (e *ProviderError) Error() string
```

- **Retornos:** `string`

Error implements the error interface with bounded length and sanitized text.

```go
func (e *ProviderError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches [ErrProviderAPI] or
[composio.ErrProviderError].

```go
func (e *ProviderError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying [*composio.ToolExecutionError] so callers can
inspect it with [errors.Is] and [errors.As].

#### `type QueryFreeBusyParams` (struct)

```go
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
```

QueryFreeBusyParams holds input parameters for [Client.QueryFreeBusy] (GOOGLECALENDAR_FREE_BUSY_QUERY).

**Campos:**

- `Items` (`[]json.RawMessage`) — tag ``json:"items"``: Items: List of calendars and/or groups to query.
- `TimeMax` (`string`) — tag ``json:"timeMax"``: TimeMax: The end of the interval for the query formatted as per RFC3339.
- `TimeMin` (`string`) — tag ``json:"timeMin"``: TimeMin: The start of the interval for the query formatted as per RFC3339.
- `TimeZone` (`string`) — tag ``json:"timeZone,omitzero"``: TimeZone: Time zone used in the response.
- `GroupExpansionMax` (`*int64`) — tag ``json:"groupExpansionMax,omitzero"``: GroupExpansionMax: Maximal number of calendar identifiers to be provided for a single group.
- `CalendarExpansionMax` (`*int64`) — tag ``json:"calendarExpansionMax,omitzero"``: CalendarExpansionMax: Maximal number of calendars for which FreeBusy information is to be provided.

#### `type QuickAddEventParams` (struct)

```go
type QuickAddEventParams struct {
	// Text: Required natural language input describing the event.
	Text string `json:"text"`
	// CalendarID: Identifier of the calendar for the event.
	CalendarID string `json:"calendar_id,omitzero"`
	// SendUpdates: Controls whether email notifications about the event creation are sent to attendees.
	SendUpdates string `json:"send_updates,omitzero"`
}
```

QuickAddEventParams holds input parameters for [Client.QuickAddEvent] (GOOGLECALENDAR_QUICK_ADD).

**Campos:**

- `Text` (`string`) — tag ``json:"text"``: Text: Required natural language input describing the event.
- `CalendarID` (`string`) — tag ``json:"calendar_id,omitzero"``: CalendarID: Identifier of the calendar for the event.
- `SendUpdates` (`string`) — tag ``json:"send_updates,omitzero"``: SendUpdates: Controls whether email notifications about the event creation are sent to attendees.

#### `type RemoveAttendeeParams` (struct)

```go
type RemoveAttendeeParams struct {
	// EventID: Unique identifier of the event.
	EventID string `json:"event_id"`
	// CalendarID: Identifier of the Google Calendar to which the event belongs; 'primary' signifies the user's main calendar.
	CalendarID string `json:"calendar_id,omitzero"`
	// AttendeeEmail: Email address of the attendee to remove.
	AttendeeEmail string `json:"attendee_email"`
}
```

RemoveAttendeeParams holds input parameters for [Client.RemoveAttendee] (GOOGLECALENDAR_REMOVE_ATTENDEE).

**Campos:**

- `EventID` (`string`) — tag ``json:"event_id"``: EventID: Unique identifier of the event.
- `CalendarID` (`string`) — tag ``json:"calendar_id,omitzero"``: CalendarID: Identifier of the Google Calendar to which the event belongs; 'primary' signifies the user's main calendar.
- `AttendeeEmail` (`string`) — tag ``json:"attendee_email"``: AttendeeEmail: Email address of the attendee to remove.

#### `type RescheduleEventRequest` (struct)

```go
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
```

RescheduleEventRequest configures [Client.RescheduleEvent].

**Campos:**

- `CalendarID` (`string`): CalendarID is the Google Calendar identifier. Defaults to "primary" when
- `EventID` (`string`): EventID is the required identifier of the event to reschedule.
- `Start` (`time.Time`): Start is the required new start instant.
- `End` (`time.Time`): End is the required new end instant; it must be after Start.
- `TimeZone` (`string`): TimeZone is an optional IANA timezone name. Start and End are converted to
- `Summary` (`string`): Summary optionally updates the event title. Leave empty to keep the
- `Description` (`string`): Description optionally updates the event description. Leave empty to keep
- `Location` (`string`): Location optionally updates the event location. Leave empty to keep the
- `SendUpdates` (`string`): SendUpdates controls who receives email notifications about the schedule

#### `type StopChannelParams` (struct)

```go
type StopChannelParams struct {
	// ID: A UUID or similar unique string that identifies this channel.
	ID string `json:"id"`
	// Token: An arbitrary string delivered to the target address with each notification delivered over this channel.
	Token string `json:"token,omitzero"`
	// ResourceID: An opaque ID that identifies the resource being watched on this channel.
	ResourceID string `json:"resourceId"`
}
```

StopChannelParams holds input parameters for [Client.StopChannel] (GOOGLECALENDAR_CHANNELS_STOP).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: A UUID or similar unique string that identifies this channel.
- `Token` (`string`) — tag ``json:"token,omitzero"``: Token: An arbitrary string delivered to the target address with each notification delivered over this channel.
- `ResourceID` (`string`) — tag ``json:"resourceId"``: ResourceID: An opaque ID that identifies the resource being watched on this channel.

#### `type SyncEventsParams` (struct)

```go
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
```

SyncEventsParams holds input parameters for [Client.SyncEvents] (GOOGLECALENDAR_SYNC_EVENTS).

**Campos:**

- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Token for paginating results, from a previous response's `nextPageToken`.
- `SyncToken` (`string`) — tag ``json:"sync_token,omitzero"``: SyncToken: Token for incremental sync, retrieving only changes since issued.
- `CalendarID` (`string`) — tag ``json:"calendar_id,omitzero"``: CalendarID: Google Calendar identifier; 'primary' refers to the authenticated user's main calendar.
- `EventTypes` (`[]string`) — tag ``json:"event_types,omitzero"``: EventTypes: Filters events by specified types (e.g., 'default', 'focusTime', 'outOfOffice', 'workingLocation').
- `MaxResults` (`*int64`) — tag ``json:"max_results,omitzero"``: MaxResults: Max events per page (max 2500); Google Calendar's default is used if unspecified.
- `SingleEvents` (`*bool`) — tag ``json:"single_events,omitzero"``: SingleEvents: If True, expands recurring events into individual instances (excluding master event); otherwise, Google's default handling applies.

#### `type TimeSlot` (struct)

```go
type TimeSlot struct {
	// Start is the start of the free window.
	Start time.Time
	// End is the end of the free window.
	End time.Time
	// Duration is End.Sub(Start).
	Duration time.Duration
}
```

TimeSlot represents a single available time window returned by
[Client.FreeSlots].

**Campos:**

- `Start` (`time.Time`): Start is the start of the free window.
- `End` (`time.Time`): End is the end of the free window.
- `Duration` (`time.Duration`): Duration is End.Sub(Start).

#### `type ToolResult` (struct)

```go
type ToolResult struct {
	// LogID is the Composio execution log identifier.
	LogID string
	// Data holds the raw JSON data returned by the tool.
	Data json.RawMessage
	// SessionInfo holds any session metadata returned alongside the execution.
	SessionInfo json.RawMessage
}
```

ToolResult holds the structured output returned by a Composio Google Calendar
tool execution.

**Campos:**

- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Data` (`json.RawMessage`): Data holds the raw JSON data returned by the tool.
- `SessionInfo` (`json.RawMessage`): SessionInfo holds any session metadata returned alongside the execution.

**Métodos:**

```go
func (r ToolResult) Decode(dst any) error
```

- **Parâmetros:** `dst any`
- **Retornos:** `error`

Decode unmarshals r.Data (handling both JSON objects and JSON-encoded
strings) into dst.

#### `type UpcomingEventsRequest` (struct)

```go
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
```

UpcomingEventsRequest configures [Client.UpcomingEvents].

**Campos:**

- `CalendarID` (`string`): CalendarID is the Google Calendar identifier. Defaults to "primary" when
- `From` (`time.Time`): From is the lower bound (inclusive) for returned events. Defaults to
- `Until` (`time.Time`): Until is an optional upper bound (exclusive) for returned events. When
- `MaxResults` (`int`): MaxResults limits the number of events returned per page when positive.
- `Query` (`string`): Query filters events by free-text search terms when non-empty.
- `TimeZone` (`string`): TimeZone is an optional IANA timezone name for formatting returned times.
- `PageToken` (`string`): PageToken requests a specific page returned by a previous call's

#### `type UpcomingEventsResult` (struct)

```go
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
```

UpcomingEventsResult holds the parsed upcoming events and the original JSON
payload returned by Composio.

**Campos:**

- `Events` (`[]EventSummary`): Events lists the recognized events in chronological order.
- `NextPageToken` (`string`): NextPageToken is the pagination cursor for the next page when present.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the original JSON payload returned by the tool.

#### `type UpdateACLParams` (struct)

```go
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
```

UpdateACLParams holds input parameters for [Client.UpdateACL] (GOOGLECALENDAR_ACL_UPDATE).

**Campos:**

- `Role` (`string`) — tag ``json:"role"``: Role: The role assigned to the scope.
- `RuleID` (`string`) — tag ``json:"rule_id"``: RuleID: ACL rule identifier.
- `CalendarID` (`string`) — tag ``json:"calendar_id"``: CalendarID: Calendar identifier.
- `SendNotifications` (`*bool`) — tag ``json:"send_notifications,omitzero"``: SendNotifications: Whether to send notifications about the calendar sharing change.

#### `type UpdateCalendarListEntryParams` (struct)

```go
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
```

UpdateCalendarListEntryParams holds input parameters for [Client.UpdateCalendarListEntry] (GOOGLECALENDAR_CALENDAR_LIST_UPDATE).

**Campos:**

- `Hidden` (`*bool`) — tag ``json:"hidden,omitzero"``: Hidden: Whether calendar is hidden.
- `ColorID` (`string`) — tag ``json:"colorId,omitzero"``: ColorID: ID for calendar color from colors endpoint.
- `Selected` (`*bool`) — tag ``json:"selected,omitzero"``: Selected: Whether calendar content shows in UI.
- `CalendarID` (`string`) — tag ``json:"calendar_id"``: CalendarID: Calendar identifier.
- `ColorRGBFormat` (`*bool`) — tag ``json:"colorRgbFormat,omitzero"``: ColorRGBFormat: Whether to use RGB for foreground/background colors.
- `BackgroundColor` (`string`) — tag ``json:"backgroundColor,omitzero"``: BackgroundColor: Hex color for calendar background.
- `ForegroundColor` (`string`) — tag ``json:"foregroundColor,omitzero"``: ForegroundColor: Hex color for calendar foreground.
- `SummaryOverride` (`string`) — tag ``json:"summaryOverride,omitzero"``: SummaryOverride: User-set summary for the calendar.
- `DefaultReminders` (`[]json.RawMessage`) — tag ``json:"defaultReminders,omitzero"``: DefaultReminders: List of default reminders.
- `NotificationSettings` (`json.RawMessage`) — tag ``json:"notificationSettings,omitzero"``: NotificationSettings: Notification settings for the calendar.

#### `type UpdateCalendarParams` (struct)

```go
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
```

UpdateCalendarParams holds input parameters for [Client.UpdateCalendar] (GOOGLECALENDAR_CALENDARS_UPDATE).

**Campos:**

- `Summary` (`string`) — tag ``json:"summary"``: Summary: Title of the calendar.
- `Location` (`string`) — tag ``json:"location,omitzero"``: Location: Geographic location of the calendar as free-form text.
- `TimeZone` (`string`) — tag ``json:"timeZone,omitzero"``: TimeZone: The time zone of the calendar.
- `CalendarID` (`string`) — tag ``json:"calendarId"``: CalendarID: Calendar identifier.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description of the calendar.

#### `type UpdateEventParams` (struct)

```go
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
```

UpdateEventParams holds input parameters for [Client.UpdateEvent] (GOOGLECALENDAR_UPDATE_EVENT).

**Campos:**

- `Summary` (`string`) — tag ``json:"summary,omitzero"``: Summary: Summary (title) of the event.
- `EventID` (`string`) — tag ``json:"event_id"``: EventID: REQUIRED. The unique identifier of the event to update. This parameter is MANDATORY - events cannot be updated by title, date, or other...
- `Location` (`string`) — tag ``json:"location,omitzero"``: Location: Geographic location of the event as free-form text.
- `Timezone` (`string`) — tag ``json:"timezone,omitzero"``: Timezone: IANA timezone name from the timezone database (e.g., 'America/New_York', 'Europe/London', 'Asia/Jerusalem', 'UTC').
- `Attendees` (`[]json.RawMessage`) — tag ``json:"attendees,omitzero"``: Attendees: List of attendees.
- `EventType` (`string`) — tag ``json:"eventType,omitzero"``: EventType: Type of the event, immutable post-creation.
- `Recurrence` (`[]string`) — tag ``json:"recurrence,omitzero"``: Recurrence: List of RRULE, EXRULE, RDATE, EXDATE lines for recurring events.
- `Visibility` (`string`) — tag ``json:"visibility,omitzero"``: Visibility: Event visibility: 'default', 'public', 'private', or 'confidential'.
- `CalendarID` (`string`) — tag ``json:"calendar_id,omitzero"``: CalendarID: Identifier of the Google Calendar where the event resides.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description of the event.
- `EndDatetime` (`string`) — tag ``json:"end_datetime,omitzero"``: EndDatetime: Event end time in ISO 8601 format: YYYY-MM-DDTHH:MM:SS.
- `SendUpdates` (`string`) — tag ``json:"send_updates,omitzero"``: SendUpdates: Options for who should receive notifications about event changes.
- `Transparency` (`string`) — tag ``json:"transparency,omitzero"``: Transparency: 'opaque' (busy) or 'transparent' (available).
- `StartDatetime` (`string`) — tag ``json:"start_datetime"``: StartDatetime: REQUIRED. Event start time in ISO 8601 format: YYYY-MM-DDTHH:MM:SS. IMPORTANT: Natural language expressions like 'tomorrow', 'next...
- `GuestsCanModify` (`*bool`) — tag ``json:"guestsCanModify,omitzero"``: GuestsCanModify: If True, guests can modify the event.
- `BirthdayProperties` (`json.RawMessage`) — tag ``json:"birthdayProperties,omitzero"``: BirthdayProperties: Properties for birthday events.
- `CreateMeetingRoom` (`*bool`) — tag ``json:"create_meeting_room,omitzero"``: CreateMeetingRoom: Defaults to True.
- `EventDurationHour` (`*int64`) — tag ``json:"event_duration_hour,omitzero"``: EventDurationHour: Number of hours for the event duration.
- `ExtendedProperties` (`json.RawMessage`) — tag ``json:"extended_properties,omitzero"``: ExtendedProperties: Extended properties of the event for storing custom metadata.
- `FocusTimeProperties` (`json.RawMessage`) — tag ``json:"focusTimeProperties,omitzero"``: FocusTimeProperties: Properties for focusTime events.
- `GuestsCanInviteOthers` (`*bool`) — tag ``json:"guestsCanInviteOthers,omitzero"``: GuestsCanInviteOthers: Whether attendees other than the organizer can invite others to the event.
- `OutOfOfficeProperties` (`json.RawMessage`) — tag ``json:"outOfOfficeProperties,omitzero"``: OutOfOfficeProperties: Properties for outOfOffice events.
- `EventDurationMinutes` (`*int64`) — tag ``json:"event_duration_minutes,omitzero"``: EventDurationMinutes: Duration in minutes (0-59 ONLY).
- `GuestsCanSeeOtherGuests` (`*bool`) — tag ``json:"guestsCanSeeOtherGuests,omitzero"``: GuestsCanSeeOtherGuests: Whether attendees other than the organizer can see who the event's attendees are.
- `WorkingLocationProperties` (`json.RawMessage`) — tag ``json:"workingLocationProperties,omitzero"``: WorkingLocationProperties: Properties for workingLocation events.

#### `type WatchACLsParams` (struct)

```go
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
```

WatchACLsParams holds input parameters for [Client.WatchACLs] (GOOGLECALENDAR_ACL_WATCH).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: A UUID or similar unique string that identifies this channel.
- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: The type of delivery mechanism used for this channel.
- `Token` (`string`) — tag ``json:"token,omitzero"``: Token: An arbitrary string delivered to the target address with each notification delivered over this channel.
- `Params` (`json.RawMessage`) — tag ``json:"params,omitzero"``: Params: Additional parameters controlling delivery channel behavior.
- `Address` (`string`) — tag ``json:"address"``: Address: The address where notifications are delivered for this channel.
- `CalendarID` (`string`) — tag ``json:"calendarId"``: CalendarID: Calendar identifier.

#### `type WatchCalendarListParams` (struct)

```go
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
```

WatchCalendarListParams holds input parameters for [Client.WatchCalendarList] (GOOGLECALENDAR_CALENDAR_LIST_WATCH).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: A UUID or similar unique string that identifies this channel.
- `Type` (`string`) — tag ``json:"type"``: Type: The type of delivery mechanism used for this channel.
- `Token` (`string`) — tag ``json:"token,omitzero"``: Token: An arbitrary string delivered to the target address with each notification.
- `Params` (`json.RawMessage`) — tag ``json:"params,omitzero"``: Params: Additional parameters controlling delivery channel behavior.
- `Address` (`string`) — tag ``json:"address"``: Address: The HTTPS URL where notifications are delivered for this channel.
- `Expiration` (`*int64`) — tag ``json:"expiration,omitzero"``: Expiration: Unix timestamp in milliseconds indicating when the API should stop sending notifications.

#### `type WatchEventsParams` (struct)

```go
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
```

WatchEventsParams holds input parameters for [Client.WatchEvents] (GOOGLECALENDAR_EVENTS_WATCH).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: A UUID or similar unique string that identifies this channel.
- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: The type of delivery mechanism used for this channel.
- `Token` (`string`) — tag ``json:"token,omitzero"``: Token: An arbitrary string delivered to the target address with each notification delivered over this channel.
- `Params` (`json.RawMessage`) — tag ``json:"params,omitzero"``: Params: Additional parameters controlling delivery channel behavior.
- `Address` (`string`) — tag ``json:"address"``: Address: The address where notifications are delivered for this channel.
- `Payload` (`*bool`) — tag ``json:"payload,omitzero"``: Payload: A Boolean value to indicate whether payload is wanted.
- `CalendarID` (`string`) — tag ``json:"calendarId"``: CalendarID: Calendar identifier.

#### `type WatchSettingsParams` (struct)

```go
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
```

WatchSettingsParams holds input parameters for [Client.WatchSettings] (GOOGLECALENDAR_SETTINGS_WATCH).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: A UUID or similar unique string that identifies this channel.
- `Type` (`string`) — tag ``json:"type"``: Type: The type of delivery mechanism used for this channel.
- `Token` (`string`) — tag ``json:"token,omitzero"``: Token: An arbitrary string delivered to the target address with each notification delivered over this channel.
- `Params` (`json.RawMessage`) — tag ``json:"params,omitzero"``: Params: Additional parameters controlling delivery channel behavior.
- `Address` (`string`) — tag ``json:"address"``: Address: The address where notifications are delivered for this channel.
- `Expiration` (`*int64`) — tag ``json:"expiration,omitzero"``: Expiration: Unix timestamp in milliseconds specifying when the API should stop sending notifications for this channel.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/examples/acl-audit"
```

Command acl-audit lists access control rules (ACLs) for a Google Calendar
using GOOGLECALENDAR_ACL_LIST to review who has access.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/examples/batch-reschedule"
```

Command batch-reschedule moves one or more events to a new afternoon slot in
a single GOOGLECALENDAR_BATCH_EVENTS call. Requires COMPOSIO_CONFIRM_WRITE=yes.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/examples/free-slots"
```

Command free-slots queries the next 7 days of availability and prints up to
three free time windows of at least 30 minutes.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/examples/morning-summary"
```

Command morning-summary lists all events across accessible calendars for the
current day using GOOGLECALENDAR_EVENTS_LIST_ALL_CALENDARS.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/examples/quick-add"
```

Command quick-add creates a Google Calendar event from a natural-language
sentence using GOOGLECALENDAR_QUICK_ADD. Requires COMPOSIO_CONFIRM_WRITE=yes.

