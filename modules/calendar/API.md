# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/calendar`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 37 tipo(s), 12 função(ões), 112 método(s), 4 constante(s), 23 variável(is)

## Pacote `calendar`

```go
import "github.com/promovaweb/go-sdk/modules/calendar"
```

Package calendar provides multi-tenant calendar management, rich events,
availability blocks, slot calculation, recurrence expansion, and conflict detection.

### Constantes

- `TopicBookingCanceled` = `"calendar.booking.canceled"`: TopicBookingCanceled is published on runtime/events.Bus when a booking is canceled.
- `TopicBookingCreated` = `"calendar.booking.created"`: TopicBookingCreated is published on runtime/events.Bus when a booking is created.
- `TopicBookingRescheduled` = `"calendar.booking.rescheduled"`: TopicBookingRescheduled is published on runtime/events.Bus when a booking is rescheduled.
- `TopicReminderDue` = `"calendar.reminder.due"`: TopicReminderDue is published on runtime/events.Bus when a scheduled reminder fires.

### Variáveis e Erros

- `ErrAlreadyExists`: ErrAlreadyExists is returned when creating a resource with an existing ID.
- `ErrBookingLimitReached`: ErrBookingLimitReached is returned when daily or weekly booking limits are reached.
- `ErrCalendarNotFound`: ErrCalendarNotFound is returned when a calendar does not exist in the tenant scope.
- `ErrCancellationNotice`: ErrCancellationNotice is returned when canceling or rescheduling violates CancellationMinNotice.
- `ErrEventTypeInactive`: ErrEventTypeInactive is returned when attempting to book an inactive event type.
- `ErrEventTypeNotFound`: ErrEventTypeNotFound is returned when an event type does not exist in the tenant scope.
- `ErrHoldAlreadyConfirmed`: ErrHoldAlreadyConfirmed is returned when attempting to confirm a hold more than once.
- `ErrHoldExpired`: ErrHoldExpired is returned when attempting to confirm an expired slot hold.
- `ErrHoldNotFound`: ErrHoldNotFound is returned when a slot hold does not exist in the tenant scope.
- `ErrInvalidBlock`: ErrInvalidBlock is returned when an availability block is invalid.
- `ErrInvalidCalendar`: ErrInvalidCalendar is returned when required calendar fields are missing or invalid.
- `ErrInvalidDateOverride`: ErrInvalidDateOverride is returned when a date override has an invalid date or windows.
- `ErrInvalidEvent`: ErrInvalidEvent is returned when required event fields are missing or invalid.
- `ErrInvalidEventType`: ErrInvalidEventType is returned when required event type fields are missing or invalid.
- `ErrInvalidRecurrence`: ErrInvalidRecurrence is returned when recurrence settings are invalid.
- `ErrInvalidTeamMode`: ErrInvalidTeamMode is returned when an unsupported team scheduling mode is provided.
- `ErrInvalidTimeRange`: ErrInvalidTimeRange is returned when a time interval is invalid (e.g., end <= start).
- `ErrMaxAdvanceExceeded`: ErrMaxAdvanceExceeded is returned when a booking exceeds the maximum advance window.
- `ErrMinNoticeNotMet`: ErrMinNoticeNotMet is returned when a booking violates the minimum advance notice.
- `ErrNilDB`: ErrNilDB is returned when NewSQLStore is called with a nil *sql.DB.
- `ErrNotFound`: ErrNotFound is returned when an event or block does not exist in the tenant scope.
- `ErrNotSupported`: ErrNotSupported is returned when the configured Store does not support an optional capability.
- `ErrSlotUnavailable`: ErrSlotUnavailable is returned when a requested slot is no longer available.

### Funções

```go
func ExportCalendarICS(cal Calendar, events []Event) string
```

- **Parâmetros:** `cal Calendar`, `events []Event`
- **Retornos:** `string`

ExportCalendarICS exports a Calendar and its Events as an RFC 5545 iCalendar (.ics) document.

```go
func ExportEventICS(ev Event) string
```

- **Parâmetros:** `ev Event`
- **Retornos:** `string`

ExportEventICS exports a single Event as an RFC 5545 iCalendar (.ics) document.

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
compatible with infra/db.Migrator.

### Tipos

#### `type AttendanceStatus` (named)

```go
type AttendanceStatus string
```

AttendanceStatus tracks whether an attendee showed up for a booked event.

**Métodos:**

```go
func (s AttendanceStatus) IsValid() bool
```

- **Retornos:** `bool`

IsValid reports whether s is a supported attendance status.

#### `type AvailabilityBlock` (struct)

```go
type AvailabilityBlock struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	CalendarID string    `json:"calendar_id"`
	Kind       BlockKind `json:"kind"`
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	Reason     string    `json:"reason,omitempty"`
}
```

AvailabilityBlock defines a one-off free or busy override on a Calendar.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `CalendarID` (`string`) — tag ``json:"calendar_id"``
- `Kind` (`BlockKind`) — tag ``json:"kind"``
- `Start` (`time.Time`) — tag ``json:"start"``
- `End` (`time.Time`) — tag ``json:"end"``
- `Reason` (`string`) — tag ``json:"reason,omitempty"``

#### `type BlockKind` (named)

```go
type BlockKind string
```

BlockKind classifies an AvailabilityBlock as extra free time or blocked busy time.

**Métodos:**

```go
func (k BlockKind) IsValid() bool
```

- **Retornos:** `bool`

IsValid reports whether k is a supported availability block kind.

#### `type BlockStore` (interface)

```go
type BlockStore interface {
	AddBlock(ctx context.Context, block AvailabilityBlock) error
	ListBlocks(ctx context.Context, tenantID, calendarID string) ([]AvailabilityBlock, error)
	DeleteBlock(ctx context.Context, tenantID, blockID string) error
}
```

BlockStore is an optional Store extension for managing availability blocks per calendar.

**Métodos da interface:**

- `AddBlock` (`func(ctx context.Context, block AvailabilityBlock) error`)
- `ListBlocks` (`func(ctx context.Context, tenantID, calendarID string) ([]AvailabilityBlock, error)`)
- `DeleteBlock` (`func(ctx context.Context, tenantID, blockID string) error`)

#### `type BookInput` (struct)

```go
type BookInput struct {
	CalendarID   string
	EventTypeID  string
	Title        string
	Description  string
	Location     string
	StartsAt     time.Time
	EndsAt       time.Time
	Attendees    []string
	Participants []Participant
	Answers      map[string]string
	Metadata     map[string]string
}
```

BookInput configures an atomic booking via Book or ConfirmHold.

**Campos:**

- `CalendarID` (`string`)
- `EventTypeID` (`string`)
- `Title` (`string`)
- `Description` (`string`)
- `Location` (`string`)
- `StartsAt` (`time.Time`)
- `EndsAt` (`time.Time`)
- `Attendees` (`[]string`)
- `Participants` (`[]Participant`)
- `Answers` (`map[string]string`)
- `Metadata` (`map[string]string`)

#### `type BookTeamInput` (struct)

```go
type BookTeamInput struct {
	CalendarIDs  []string
	Mode         TeamMode
	EventTypeID  string
	Title        string
	Description  string
	Location     string
	StartsAt     time.Time
	EndsAt       time.Time
	Attendees    []string
	Participants []Participant
	Answers      map[string]string
	Metadata     map[string]string
}
```

BookTeamInput configures a team booking via BookTeam.

**Campos:**

- `CalendarIDs` (`[]string`)
- `Mode` (`TeamMode`)
- `EventTypeID` (`string`)
- `Title` (`string`)
- `Description` (`string`)
- `Location` (`string`)
- `StartsAt` (`time.Time`)
- `EndsAt` (`time.Time`)
- `Attendees` (`[]string`)
- `Participants` (`[]Participant`)
- `Answers` (`map[string]string`)
- `Metadata` (`map[string]string`)

#### `type BookingQuestion` (struct)

```go
type BookingQuestion struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Type     string   `json:"type,omitempty"`
	Required bool     `json:"required,omitempty"`
	Options  []string `json:"options,omitempty"`
}
```

BookingQuestion defines an intake question presented when booking an EventType.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `Label` (`string`) — tag ``json:"label"``
- `Type` (`string`) — tag ``json:"type,omitempty"``
- `Required` (`bool`) — tag ``json:"required,omitempty"``
- `Options` (`[]string`) — tag ``json:"options,omitempty"``

#### `type Calendar` (struct)

```go
type Calendar struct {
	ID                 string                        `json:"id"`
	TenantID           string                        `json:"tenant_id"`
	Name               string                        `json:"name"`
	Timezone           string                        `json:"timezone,omitempty"`
	OwnerID            string                        `json:"owner_id,omitempty"`
	Color              string                        `json:"color,omitempty"`
	DefaultSlotMinutes int                           `json:"default_slot_minutes,omitempty"`
	BufferBefore       time.Duration                 `json:"buffer_before,omitempty"`
	BufferAfter        time.Duration                 `json:"buffer_after,omitempty"`
	WorkingHours       map[time.Weekday][]TimeWindow `json:"working_hours,omitempty"`
}
```

Calendar represents a tenant-scoped schedule with timezone, buffers, and working hours.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Name` (`string`) — tag ``json:"name"``
- `Timezone` (`string`) — tag ``json:"timezone,omitempty"``
- `OwnerID` (`string`) — tag ``json:"owner_id,omitempty"``
- `Color` (`string`) — tag ``json:"color,omitempty"``
- `DefaultSlotMinutes` (`int`) — tag ``json:"default_slot_minutes,omitempty"``
- `BufferBefore` (`time.Duration`) — tag ``json:"buffer_before,omitempty"``
- `BufferAfter` (`time.Duration`) — tag ``json:"buffer_after,omitempty"``
- `WorkingHours` (`map[time.Weekday][]TimeWindow`) — tag ``json:"working_hours,omitempty"``

**Métodos:**

```go
func (c Calendar) Clone() Calendar
```

- **Retornos:** `Calendar`

Clone returns a deep copy of the Calendar.

#### `type CalendarStore` (interface)

```go
type CalendarStore interface {
	CreateCalendar(ctx context.Context, cal Calendar) error
	GetCalendar(ctx context.Context, tenantID, calendarID string) (Calendar, error)
	ListCalendars(ctx context.Context, tenantID string) ([]Calendar, error)
	UpdateCalendar(ctx context.Context, cal Calendar) error
	DeleteCalendar(ctx context.Context, tenantID, calendarID string) error
}
```

CalendarStore is an optional Store extension for managing multiple calendars per tenant.

**Métodos da interface:**

- `CreateCalendar` (`func(ctx context.Context, cal Calendar) error`)
- `GetCalendar` (`func(ctx context.Context, tenantID, calendarID string) (Calendar, error)`)
- `ListCalendars` (`func(ctx context.Context, tenantID string) ([]Calendar, error)`)
- `UpdateCalendar` (`func(ctx context.Context, cal Calendar) error`)
- `DeleteCalendar` (`func(ctx context.Context, tenantID, calendarID string) error`)

#### `type DateOverride` (struct)

```go
type DateOverride struct {
	ID         string       `json:"id"`
	TenantID   string       `json:"tenant_id"`
	CalendarID string       `json:"calendar_id"`
	Date       string       `json:"date"` // "YYYY-MM-DD"
	Closed     bool         `json:"closed,omitempty"`
	Windows    []TimeWindow `json:"windows,omitempty"`
	Reason     string       `json:"reason,omitempty"`
}
```

DateOverride overrides a calendar's regular WorkingHours for a specific YYYY-MM-DD date.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `CalendarID` (`string`) — tag ``json:"calendar_id"``
- `Date` (`string`) — tag ``json:"date"``: "YYYY-MM-DD"
- `Closed` (`bool`) — tag ``json:"closed,omitempty"``
- `Windows` (`[]TimeWindow`) — tag ``json:"windows,omitempty"``
- `Reason` (`string`) — tag ``json:"reason,omitempty"``

**Métodos:**

```go
func (d DateOverride) Clone() DateOverride
```

- **Retornos:** `DateOverride`

Clone returns a deep copy of the DateOverride.

#### `type DateOverrideStore` (interface)

```go
type DateOverrideStore interface {
	SetDateOverride(ctx context.Context, override DateOverride) error
	ListDateOverrides(ctx context.Context, tenantID, calendarID string) ([]DateOverride, error)
	DeleteDateOverride(ctx context.Context, tenantID, calendarID, date string) error
}
```

DateOverrideStore is an optional Store extension for managing per-date working-hours overrides.

**Métodos da interface:**

- `SetDateOverride` (`func(ctx context.Context, override DateOverride) error`)
- `ListDateOverrides` (`func(ctx context.Context, tenantID, calendarID string) ([]DateOverride, error)`)
- `DeleteDateOverride` (`func(ctx context.Context, tenantID, calendarID, date string) error`)

#### `type Event` (struct)

```go
type Event struct {
	ID               string            `json:"id"`
	TenantID         string            `json:"tenant_id"`
	CalendarID       string            `json:"calendar_id"`
	Title            string            `json:"title"`
	Description      string            `json:"description,omitempty"`
	Location         string            `json:"location,omitempty"`
	MeetingURL       string            `json:"meeting_url,omitempty"`
	StartsAt         time.Time         `json:"starts_at"`
	EndsAt           time.Time         `json:"ends_at"`
	AllDay           bool              `json:"all_day,omitempty"`
	Recurrence       *Recurrence       `json:"recurrence,omitempty"`
	Attendees        []string          `json:"attendees,omitempty"`
	Participants     []Participant     `json:"participants,omitempty"`
	PriceCents       int64             `json:"price_cents,omitempty"`
	Currency         string            `json:"currency,omitempty"`
	ExternalID       string            `json:"external_id,omitempty"`
	ExternalSource   string            `json:"external_source,omitempty"`
	Busy             bool              `json:"busy"`
	Status           EventStatus       `json:"status,omitempty"`
	EventTypeID      string            `json:"event_type_id,omitempty"`
	AttendanceStatus AttendanceStatus  `json:"attendance_status,omitempty"`
	RescheduledFrom  *time.Time        `json:"rescheduled_from,omitempty"`
	CancelReason     string            `json:"cancel_reason,omitempty"`
	Answers          map[string]string `json:"answers,omitempty"`
	CreatedBy        string            `json:"created_by,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty"`
}
```

Event represents a scheduled item inside a tenant calendar.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `CalendarID` (`string`) — tag ``json:"calendar_id"``
- `Title` (`string`) — tag ``json:"title"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Location` (`string`) — tag ``json:"location,omitempty"``
- `MeetingURL` (`string`) — tag ``json:"meeting_url,omitempty"``
- `StartsAt` (`time.Time`) — tag ``json:"starts_at"``
- `EndsAt` (`time.Time`) — tag ``json:"ends_at"``
- `AllDay` (`bool`) — tag ``json:"all_day,omitempty"``
- `Recurrence` (`*Recurrence`) — tag ``json:"recurrence,omitempty"``
- `Attendees` (`[]string`) — tag ``json:"attendees,omitempty"``
- `Participants` (`[]Participant`) — tag ``json:"participants,omitempty"``
- `PriceCents` (`int64`) — tag ``json:"price_cents,omitempty"``
- `Currency` (`string`) — tag ``json:"currency,omitempty"``
- `ExternalID` (`string`) — tag ``json:"external_id,omitempty"``
- `ExternalSource` (`string`) — tag ``json:"external_source,omitempty"``
- `Busy` (`bool`) — tag ``json:"busy"``
- `Status` (`EventStatus`) — tag ``json:"status,omitempty"``
- `EventTypeID` (`string`) — tag ``json:"event_type_id,omitempty"``
- `AttendanceStatus` (`AttendanceStatus`) — tag ``json:"attendance_status,omitempty"``
- `RescheduledFrom` (`*time.Time`) — tag ``json:"rescheduled_from,omitempty"``
- `CancelReason` (`string`) — tag ``json:"cancel_reason,omitempty"``
- `Answers` (`map[string]string`) — tag ``json:"answers,omitempty"``
- `CreatedBy` (`string`) — tag ``json:"created_by,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

**Construtores:**

```go
func NewEvent(calendarID, title string, startsAt, endsAt time.Time) Event
```

- **Parâmetros:** `calendarID string`, `title string`, `startsAt time.Time`, `endsAt time.Time`
- **Retornos:** `Event`

NewEvent constructs an Event with sensible scheduling defaults (Busy=true, Status=EventConfirmed).

**Métodos:**

```go
func (e Event) Clone() Event
```

- **Retornos:** `Event`

Clone returns a deep copy of the Event.

#### `type EventStatus` (named)

```go
type EventStatus string
```

EventStatus represents the confirmation status of an Event.

**Métodos:**

```go
func (s EventStatus) IsValid() bool
```

- **Retornos:** `bool`

IsValid reports whether s is a supported event status.

#### `type EventType` (struct)

```go
type EventType struct {
	ID                    string            `json:"id"`
	TenantID              string            `json:"tenant_id"`
	CalendarID            string            `json:"calendar_id"`
	Slug                  string            `json:"slug"`
	Name                  string            `json:"name"`
	Description           string            `json:"description,omitempty"`
	Duration              time.Duration     `json:"duration"`
	SlotInterval          time.Duration     `json:"slot_interval,omitempty"`
	BufferBefore          time.Duration     `json:"buffer_before,omitempty"`
	BufferAfter           time.Duration     `json:"buffer_after,omitempty"`
	MinNotice             time.Duration     `json:"min_notice,omitempty"`
	MaxAdvanceDays        int               `json:"max_advance_days,omitempty"`
	MaxBookingsPerDay     int               `json:"max_bookings_per_day,omitempty"`
	MaxBookingsPerWeek    int               `json:"max_bookings_per_week,omitempty"`
	MaxSeats              int               `json:"max_seats,omitempty"`
	RequiresConfirmation  bool              `json:"requires_confirmation,omitempty"`
	PriceCents            int64             `json:"price_cents,omitempty"`
	Currency              string            `json:"currency,omitempty"`
	Questions             []BookingQuestion `json:"questions,omitempty"`
	DefaultReminders      []ReminderRule    `json:"default_reminders,omitempty"`
	CancellationMinNotice time.Duration     `json:"cancellation_min_notice,omitempty"`
	Active                bool              `json:"active"`
}
```

EventType defines a bookable service or meeting template attached to a Calendar.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `CalendarID` (`string`) — tag ``json:"calendar_id"``
- `Slug` (`string`) — tag ``json:"slug"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Duration` (`time.Duration`) — tag ``json:"duration"``
- `SlotInterval` (`time.Duration`) — tag ``json:"slot_interval,omitempty"``
- `BufferBefore` (`time.Duration`) — tag ``json:"buffer_before,omitempty"``
- `BufferAfter` (`time.Duration`) — tag ``json:"buffer_after,omitempty"``
- `MinNotice` (`time.Duration`) — tag ``json:"min_notice,omitempty"``
- `MaxAdvanceDays` (`int`) — tag ``json:"max_advance_days,omitempty"``
- `MaxBookingsPerDay` (`int`) — tag ``json:"max_bookings_per_day,omitempty"``
- `MaxBookingsPerWeek` (`int`) — tag ``json:"max_bookings_per_week,omitempty"``
- `MaxSeats` (`int`) — tag ``json:"max_seats,omitempty"``
- `RequiresConfirmation` (`bool`) — tag ``json:"requires_confirmation,omitempty"``
- `PriceCents` (`int64`) — tag ``json:"price_cents,omitempty"``
- `Currency` (`string`) — tag ``json:"currency,omitempty"``
- `Questions` (`[]BookingQuestion`) — tag ``json:"questions,omitempty"``
- `DefaultReminders` (`[]ReminderRule`) — tag ``json:"default_reminders,omitempty"``
- `CancellationMinNotice` (`time.Duration`) — tag ``json:"cancellation_min_notice,omitempty"``
- `Active` (`bool`) — tag ``json:"active"``

**Métodos:**

```go
func (et EventType) Clone() EventType
```

- **Retornos:** `EventType`

Clone returns a deep copy of the EventType.

#### `type EventTypeStore` (interface)

```go
type EventTypeStore interface {
	CreateEventType(ctx context.Context, et EventType) error
	GetEventType(ctx context.Context, tenantID, eventTypeID string) (EventType, error)
	GetEventTypeBySlug(ctx context.Context, tenantID, slug string) (EventType, error)
	ListEventTypes(ctx context.Context, tenantID, calendarID string) ([]EventType, error)
	UpdateEventType(ctx context.Context, et EventType) error
	DeleteEventType(ctx context.Context, tenantID, eventTypeID string) error
}
```

EventTypeStore is an optional Store extension for managing bookable EventTypes.

**Métodos da interface:**

- `CreateEventType` (`func(ctx context.Context, et EventType) error`)
- `GetEventType` (`func(ctx context.Context, tenantID, eventTypeID string) (EventType, error)`)
- `GetEventTypeBySlug` (`func(ctx context.Context, tenantID, slug string) (EventType, error)`)
- `ListEventTypes` (`func(ctx context.Context, tenantID, calendarID string) ([]EventType, error)`)
- `UpdateEventType` (`func(ctx context.Context, et EventType) error`)
- `DeleteEventType` (`func(ctx context.Context, tenantID, eventTypeID string) error`)

#### `type Frequency` (named)

```go
type Frequency string
```

Frequency defines how often a recurring event repeats.

**Métodos:**

```go
func (f Frequency) IsValid() bool
```

- **Retornos:** `bool`

IsValid reports whether f is a supported recurrence frequency.

#### `type HoldSlotInput` (struct)

```go
type HoldSlotInput struct {
	CalendarID  string
	EventTypeID string
	HeldBy      string
	StartsAt    time.Time
	EndsAt      time.Time
	TTL         time.Duration
}
```

HoldSlotInput configures a temporary slot reservation via HoldSlot.

**Campos:**

- `CalendarID` (`string`)
- `EventTypeID` (`string`)
- `HeldBy` (`string`)
- `StartsAt` (`time.Time`)
- `EndsAt` (`time.Time`)
- `TTL` (`time.Duration`)

#### `type HoldStore` (interface)

```go
type HoldStore interface {
	CreateHold(ctx context.Context, hold SlotHold) error
	GetHold(ctx context.Context, tenantID, holdID string) (SlotHold, error)
	UpdateHold(ctx context.Context, hold SlotHold) error
	DeleteHold(ctx context.Context, tenantID, holdID string) error
	ListHoldsByCalendar(ctx context.Context, tenantID, calendarID string) ([]SlotHold, error)
}
```

HoldStore is an optional Store extension for managing temporary slot holds.

**Métodos da interface:**

- `CreateHold` (`func(ctx context.Context, hold SlotHold) error`)
- `GetHold` (`func(ctx context.Context, tenantID, holdID string) (SlotHold, error)`)
- `UpdateHold` (`func(ctx context.Context, hold SlotHold) error`)
- `DeleteHold` (`func(ctx context.Context, tenantID, holdID string) error`)
- `ListHoldsByCalendar` (`func(ctx context.Context, tenantID, calendarID string) ([]SlotHold, error)`)

#### `type MeetingLinkProvider` (interface)

```go
type MeetingLinkProvider interface {
	CreateMeetingLink(ctx context.Context, event Event) (string, error)
}
```

MeetingLinkProvider generates a video/meeting URL for a newly booked Event.

**Métodos da interface:**

- `CreateMeetingLink` (`func(ctx context.Context, event Event) (string, error)`)

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu            sync.RWMutex
	events        map[string]map[string]Event             // tenantID -> eventID -> Event
	calendars     map[string]map[string]Calendar          // tenantID -> calendarID -> Calendar
	blocks        map[string]map[string]AvailabilityBlock // tenantID -> blockID -> AvailabilityBlock
	eventTypes    map[string]map[string]EventType         // tenantID -> eventTypeID -> EventType
	holds         map[string]map[string]SlotHold          // tenantID -> holdID -> SlotHold
	dateOverrides map[string]map[string]DateOverride      // tenantID -> "calendarID|date" -> DateOverride
	reminders     map[string]map[string]ScheduledReminder // tenantID -> reminderID -> ScheduledReminder
}
```

MemoryStore is a thread-safe in-memory implementation of Store, CalendarStore,
BlockStore, EventTypeStore, HoldStore, DateOverrideStore, and ReminderStore
isolated by TenantID.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an empty, thread-safe MemoryStore.

**Métodos:**

```go
func (s *MemoryStore) AddBlock(_ context.Context, block AvailabilityBlock) error
```

- **Parâmetros:** `_ context.Context`, `block AvailabilityBlock`
- **Retornos:** `error`

AddBlock stores a new availability block in the tenant's namespace.

```go
func (s *MemoryStore) Create(_ context.Context, event Event) error
```

- **Parâmetros:** `_ context.Context`, `event Event`
- **Retornos:** `error`

Create stores a new event in the tenant's namespace.

```go
func (s *MemoryStore) CreateCalendar(_ context.Context, cal Calendar) error
```

- **Parâmetros:** `_ context.Context`, `cal Calendar`
- **Retornos:** `error`

CreateCalendar stores a new calendar in the tenant's namespace.

```go
func (s *MemoryStore) CreateEventType(_ context.Context, et EventType) error
```

- **Parâmetros:** `_ context.Context`, `et EventType`
- **Retornos:** `error`

CreateEventType stores a new EventType in the tenant's namespace.

```go
func (s *MemoryStore) CreateHold(_ context.Context, hold SlotHold) error
```

- **Parâmetros:** `_ context.Context`, `hold SlotHold`
- **Retornos:** `error`

CreateHold stores a new SlotHold in the tenant's namespace.

```go
func (s *MemoryStore) CreateReminder(_ context.Context, reminder ScheduledReminder) error
```

- **Parâmetros:** `_ context.Context`, `reminder ScheduledReminder`
- **Retornos:** `error`

CreateReminder stores a new ScheduledReminder in the tenant's namespace.

```go
func (s *MemoryStore) Delete(_ context.Context, tenantID, eventID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `eventID string`
- **Retornos:** `error`

Delete removes an event by ID within the tenant's namespace.

```go
func (s *MemoryStore) DeleteBlock(_ context.Context, tenantID, blockID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `blockID string`
- **Retornos:** `error`

DeleteBlock removes an availability block by ID within the tenant's namespace.

```go
func (s *MemoryStore) DeleteCalendar(_ context.Context, tenantID, calendarID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `error`

DeleteCalendar removes a calendar by ID within the tenant's namespace.

```go
func (s *MemoryStore) DeleteDateOverride(_ context.Context, tenantID, calendarID, date string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `calendarID string`, `date string`
- **Retornos:** `error`

DeleteDateOverride removes a DateOverride for (calendarID, date) within the tenant's namespace.

```go
func (s *MemoryStore) DeleteEventType(_ context.Context, tenantID, eventTypeID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `eventTypeID string`
- **Retornos:** `error`

DeleteEventType removes an EventType by ID within the tenant's namespace.

```go
func (s *MemoryStore) DeleteHold(_ context.Context, tenantID, holdID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `holdID string`
- **Retornos:** `error`

DeleteHold removes a SlotHold by ID within the tenant's namespace.

```go
func (s *MemoryStore) Get(_ context.Context, tenantID, eventID string) (Event, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `eventID string`
- **Retornos:** `Event`, `error`

Get retrieves an event by ID within the tenant's namespace.

```go
func (s *MemoryStore) GetCalendar(_ context.Context, tenantID, calendarID string) (Calendar, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `Calendar`, `error`

GetCalendar retrieves a calendar by ID within the tenant's namespace.

```go
func (s *MemoryStore) GetEventType(_ context.Context, tenantID, eventTypeID string) (EventType, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `eventTypeID string`
- **Retornos:** `EventType`, `error`

GetEventType retrieves an EventType by ID within the tenant's namespace.

```go
func (s *MemoryStore) GetEventTypeBySlug(_ context.Context, tenantID, slug string) (EventType, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `slug string`
- **Retornos:** `EventType`, `error`

GetEventTypeBySlug retrieves an EventType by slug within the tenant's namespace.

```go
func (s *MemoryStore) GetHold(_ context.Context, tenantID, holdID string) (SlotHold, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `holdID string`
- **Retornos:** `SlotHold`, `error`

GetHold retrieves a SlotHold by ID within the tenant's namespace.

```go
func (s *MemoryStore) ListBlocks(_ context.Context, tenantID, calendarID string) ([]AvailabilityBlock, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `[]AvailabilityBlock`, `error`

ListBlocks returns all availability blocks belonging to a calendar within the tenant's namespace.

```go
func (s *MemoryStore) ListByCalendar(_ context.Context, tenantID, calendarID string) ([]Event, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `[]Event`, `error`

ListByCalendar returns all events belonging to a calendar within the tenant's namespace.

```go
func (s *MemoryStore) ListCalendars(_ context.Context, tenantID string) ([]Calendar, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]Calendar`, `error`

ListCalendars returns all calendars belonging to the tenant, ordered by ID.

```go
func (s *MemoryStore) ListDateOverrides(_ context.Context, tenantID, calendarID string) ([]DateOverride, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `[]DateOverride`, `error`

ListDateOverrides returns all DateOverrides for a calendar within the tenant's namespace.

```go
func (s *MemoryStore) ListEventTypes(_ context.Context, tenantID, calendarID string) ([]EventType, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `[]EventType`, `error`

ListEventTypes returns EventTypes in the tenant's namespace, optionally filtered by calendarID.

```go
func (s *MemoryStore) ListHoldsByCalendar(_ context.Context, tenantID, calendarID string) ([]SlotHold, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `[]SlotHold`, `error`

ListHoldsByCalendar returns all SlotHolds for a calendar within the tenant's namespace.

```go
func (s *MemoryStore) ListReminders(_ context.Context, tenantID string) ([]ScheduledReminder, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]ScheduledReminder`, `error`

ListReminders returns all ScheduledReminders in the tenant's namespace, ordered by FireAt.

```go
func (s *MemoryStore) SetDateOverride(_ context.Context, override DateOverride) error
```

- **Parâmetros:** `_ context.Context`, `override DateOverride`
- **Retornos:** `error`

SetDateOverride upserts a DateOverride for (calendarID, date) within the tenant's namespace.

```go
func (s *MemoryStore) Update(_ context.Context, event Event) error
```

- **Parâmetros:** `_ context.Context`, `event Event`
- **Retornos:** `error`

Update replaces an existing event within the tenant's namespace.

```go
func (s *MemoryStore) UpdateCalendar(_ context.Context, cal Calendar) error
```

- **Parâmetros:** `_ context.Context`, `cal Calendar`
- **Retornos:** `error`

UpdateCalendar replaces an existing calendar within the tenant's namespace.

```go
func (s *MemoryStore) UpdateEventType(_ context.Context, et EventType) error
```

- **Parâmetros:** `_ context.Context`, `et EventType`
- **Retornos:** `error`

UpdateEventType replaces an existing EventType within the tenant's namespace.

```go
func (s *MemoryStore) UpdateHold(_ context.Context, hold SlotHold) error
```

- **Parâmetros:** `_ context.Context`, `hold SlotHold`
- **Retornos:** `error`

UpdateHold replaces an existing SlotHold within the tenant's namespace.

```go
func (s *MemoryStore) UpdateReminder(_ context.Context, reminder ScheduledReminder) error
```

- **Parâmetros:** `_ context.Context`, `reminder ScheduledReminder`
- **Retornos:** `error`

UpdateReminder replaces an existing ScheduledReminder within the tenant's namespace.

#### `type Occurrence` (struct)

```go
type Occurrence struct {
	EventID    string    `json:"event_id"`
	CalendarID string    `json:"calendar_id"`
	Title      string    `json:"title"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
}
```

Occurrence represents a concrete instance of an Event within a time range.

**Campos:**

- `EventID` (`string`) — tag ``json:"event_id"``
- `CalendarID` (`string`) — tag ``json:"calendar_id"``
- `Title` (`string`) — tag ``json:"title"``
- `StartsAt` (`time.Time`) — tag ``json:"starts_at"``
- `EndsAt` (`time.Time`) — tag ``json:"ends_at"``

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service instance.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock function used by Service.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus attaches a multi-tenant runtime/events Bus to publish booking
and reminder lifecycle events.

```go
func WithIDGenerator(fn func() string) Option
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `Option`

WithIDGenerator overrides the ID generator used when creating resources without an ID.

```go
func WithMeetingLinkProvider(provider MeetingLinkProvider) Option
```

- **Parâmetros:** `provider MeetingLinkProvider`
- **Retornos:** `Option`

WithMeetingLinkProvider attaches a MeetingLinkProvider invoked automatically
during Book / BookTeam / ConfirmHold when an event has no MeetingURL.

#### `type Participant` (struct)

```go
type Participant struct {
	Name   string            `json:"name,omitempty"`
	Email  string            `json:"email"`
	Role   string            `json:"role,omitempty"`
	Status ParticipantStatus `json:"status,omitempty"`
}
```

Participant represents a structured attendee of an Event.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``
- `Email` (`string`) — tag ``json:"email"``
- `Role` (`string`) — tag ``json:"role,omitempty"``
- `Status` (`ParticipantStatus`) — tag ``json:"status,omitempty"``

#### `type ParticipantStatus` (named)

```go
type ParticipantStatus string
```

ParticipantStatus represents a participant's RSVP status.

**Métodos:**

```go
func (s ParticipantStatus) IsValid() bool
```

- **Retornos:** `bool`

IsValid reports whether s is a supported participant status.

#### `type Recurrence` (struct)

```go
type Recurrence struct {
	Frequency     Frequency  `json:"frequency"`
	Interval      int        `json:"interval,omitempty"`
	Until         *time.Time `json:"until,omitempty"`
	Count         int        `json:"count,omitempty"`
	ExcludedDates []string   `json:"excluded_dates,omitempty"`
}
```

Recurrence describes a simple repetition rule for an Event.

**Campos:**

- `Frequency` (`Frequency`) — tag ``json:"frequency"``
- `Interval` (`int`) — tag ``json:"interval,omitempty"``
- `Until` (`*time.Time`) — tag ``json:"until,omitempty"``
- `Count` (`int`) — tag ``json:"count,omitempty"``
- `ExcludedDates` (`[]string`) — tag ``json:"excluded_dates,omitempty"``

**Métodos:**

```go
func (r *Recurrence) Clone() *Recurrence
```

- **Retornos:** `*Recurrence`

Clone returns a deep copy of the Recurrence.

```go
func (r *Recurrence) Validate() error
```

- **Retornos:** `error`

Validate checks that the recurrence configuration is valid.

#### `type ReminderRule` (struct)

```go
type ReminderRule struct {
	Offset  time.Duration `json:"offset"`
	Channel string        `json:"channel"`
}
```

ReminderRule defines a default reminder offset and delivery channel for an EventType.

**Campos:**

- `Offset` (`time.Duration`) — tag ``json:"offset"``
- `Channel` (`string`) — tag ``json:"channel"``

#### `type ReminderStore` (interface)

```go
type ReminderStore interface {
	CreateReminder(ctx context.Context, reminder ScheduledReminder) error
	UpdateReminder(ctx context.Context, reminder ScheduledReminder) error
	ListReminders(ctx context.Context, tenantID string) ([]ScheduledReminder, error)
}
```

ReminderStore is an optional Store extension for managing scheduled event reminders.

**Métodos da interface:**

- `CreateReminder` (`func(ctx context.Context, reminder ScheduledReminder) error`)
- `UpdateReminder` (`func(ctx context.Context, reminder ScheduledReminder) error`)
- `ListReminders` (`func(ctx context.Context, tenantID string) ([]ScheduledReminder, error)`)

#### `type SQLOption` (named)

```go
type SQLOption func(*SQLStore)
```

SQLOption configures a SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLOption
```

- **Retornos:** `SQLOption`

WithPostgresPlaceholders configures SQLStore to rewrite ? placeholders into
PostgreSQL $1, $2, ... numbered parameters.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implements Store and all optional calendar store extensions over
*sql.DB using standard SQL with zero CGO.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore constructs a SQLStore backed by db.

**Métodos:**

```go
func (s *SQLStore) AddBlock(ctx context.Context, block AvailabilityBlock) error
```

- **Parâmetros:** `ctx context.Context`, `block AvailabilityBlock`
- **Retornos:** `error`

AddBlock inserts an availability block into the tenant's namespace.

```go
func (s *SQLStore) Create(ctx context.Context, ev Event) error
```

- **Parâmetros:** `ctx context.Context`, `ev Event`
- **Retornos:** `error`

Create inserts a new event in the tenant's namespace.

```go
func (s *SQLStore) CreateCalendar(ctx context.Context, cal Calendar) error
```

- **Parâmetros:** `ctx context.Context`, `cal Calendar`
- **Retornos:** `error`

CreateCalendar inserts a calendar into the tenant's namespace.

```go
func (s *SQLStore) CreateEventType(ctx context.Context, et EventType) error
```

- **Parâmetros:** `ctx context.Context`, `et EventType`
- **Retornos:** `error`

CreateEventType inserts a new EventType in the tenant's namespace.

```go
func (s *SQLStore) CreateHold(ctx context.Context, hold SlotHold) error
```

- **Parâmetros:** `ctx context.Context`, `hold SlotHold`
- **Retornos:** `error`

CreateHold inserts a SlotHold in the tenant's namespace.

```go
func (s *SQLStore) CreateReminder(ctx context.Context, reminder ScheduledReminder) error
```

- **Parâmetros:** `ctx context.Context`, `reminder ScheduledReminder`
- **Retornos:** `error`

CreateReminder inserts a ScheduledReminder in the tenant's namespace.

```go
func (s *SQLStore) Delete(ctx context.Context, tenantID, eventID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `eventID string`
- **Retornos:** `error`

Delete removes an event by ID within tenantID.

```go
func (s *SQLStore) DeleteBlock(ctx context.Context, tenantID, blockID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `blockID string`
- **Retornos:** `error`

DeleteBlock removes an availability block by ID within tenantID.

```go
func (s *SQLStore) DeleteCalendar(ctx context.Context, tenantID, calendarID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `error`

DeleteCalendar removes a calendar by ID within tenantID.

```go
func (s *SQLStore) DeleteDateOverride(ctx context.Context, tenantID, calendarID, date string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `calendarID string`, `date string`
- **Retornos:** `error`

DeleteDateOverride removes a DateOverride for (calendarID, date) within tenantID.

```go
func (s *SQLStore) DeleteEventType(ctx context.Context, tenantID, eventTypeID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `eventTypeID string`
- **Retornos:** `error`

DeleteEventType removes an EventType by ID within tenantID.

```go
func (s *SQLStore) DeleteHold(ctx context.Context, tenantID, holdID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `holdID string`
- **Retornos:** `error`

DeleteHold removes a SlotHold by ID within tenantID.

```go
func (s *SQLStore) Get(ctx context.Context, tenantID, eventID string) (Event, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `eventID string`
- **Retornos:** `Event`, `error`

Get retrieves an event by ID within tenantID.

```go
func (s *SQLStore) GetCalendar(ctx context.Context, tenantID, calendarID string) (Calendar, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `Calendar`, `error`

GetCalendar retrieves a calendar by ID within tenantID.

```go
func (s *SQLStore) GetEventType(ctx context.Context, tenantID, eventTypeID string) (EventType, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `eventTypeID string`
- **Retornos:** `EventType`, `error`

GetEventType retrieves an EventType by ID within tenantID.

```go
func (s *SQLStore) GetEventTypeBySlug(ctx context.Context, tenantID, slug string) (EventType, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `slug string`
- **Retornos:** `EventType`, `error`

GetEventTypeBySlug retrieves an EventType by slug within tenantID.

```go
func (s *SQLStore) GetHold(ctx context.Context, tenantID, holdID string) (SlotHold, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `holdID string`
- **Retornos:** `SlotHold`, `error`

GetHold retrieves a SlotHold by ID within tenantID.

```go
func (s *SQLStore) ListBlocks(ctx context.Context, tenantID, calendarID string) ([]AvailabilityBlock, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `[]AvailabilityBlock`, `error`

ListBlocks returns all availability blocks for calendarID within tenantID.

```go
func (s *SQLStore) ListByCalendar(ctx context.Context, tenantID, calendarID string) ([]Event, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `[]Event`, `error`

ListByCalendar returns all events for calendarID within tenantID.

```go
func (s *SQLStore) ListCalendars(ctx context.Context, tenantID string) ([]Calendar, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]Calendar`, `error`

ListCalendars returns all calendars for tenantID ordered by ID.

```go
func (s *SQLStore) ListDateOverrides(ctx context.Context, tenantID, calendarID string) ([]DateOverride, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `[]DateOverride`, `error`

ListDateOverrides returns all DateOverrides for calendarID within tenantID.

```go
func (s *SQLStore) ListEventTypes(ctx context.Context, tenantID, calendarID string) ([]EventType, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `[]EventType`, `error`

ListEventTypes returns EventTypes in tenantID, optionally filtered by calendarID.

```go
func (s *SQLStore) ListHoldsByCalendar(ctx context.Context, tenantID, calendarID string) ([]SlotHold, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `calendarID string`
- **Retornos:** `[]SlotHold`, `error`

ListHoldsByCalendar returns all SlotHolds for calendarID within tenantID.

```go
func (s *SQLStore) ListReminders(ctx context.Context, tenantID string) ([]ScheduledReminder, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]ScheduledReminder`, `error`

ListReminders returns all ScheduledReminders in tenantID ordered by FireAt then ID.

```go
func (s *SQLStore) SetDateOverride(ctx context.Context, override DateOverride) error
```

- **Parâmetros:** `ctx context.Context`, `override DateOverride`
- **Retornos:** `error`

SetDateOverride upserts a DateOverride for (calendarID, date) within tenantID.

```go
func (s *SQLStore) Update(ctx context.Context, ev Event) error
```

- **Parâmetros:** `ctx context.Context`, `ev Event`
- **Retornos:** `error`

Update replaces an existing event within tenantID.

```go
func (s *SQLStore) UpdateCalendar(ctx context.Context, cal Calendar) error
```

- **Parâmetros:** `ctx context.Context`, `cal Calendar`
- **Retornos:** `error`

UpdateCalendar updates an existing calendar within tenantID.

```go
func (s *SQLStore) UpdateEventType(ctx context.Context, et EventType) error
```

- **Parâmetros:** `ctx context.Context`, `et EventType`
- **Retornos:** `error`

UpdateEventType updates an existing EventType within tenantID.

```go
func (s *SQLStore) UpdateHold(ctx context.Context, hold SlotHold) error
```

- **Parâmetros:** `ctx context.Context`, `hold SlotHold`
- **Retornos:** `error`

UpdateHold updates an existing SlotHold within tenantID.

```go
func (s *SQLStore) UpdateReminder(ctx context.Context, reminder ScheduledReminder) error
```

- **Parâmetros:** `ctx context.Context`, `reminder ScheduledReminder`
- **Retornos:** `error`

UpdateReminder updates an existing ScheduledReminder within tenantID.

#### `type ScheduledReminder` (struct)

```go
type ScheduledReminder struct {
	ID       string     `json:"id"`
	TenantID string     `json:"tenant_id"`
	EventID  string     `json:"event_id"`
	Channel  string     `json:"channel"`
	FireAt   time.Time  `json:"fire_at"`
	SentAt   *time.Time `json:"sent_at,omitempty"`
}
```

ScheduledReminder represents a scheduled notification for an upcoming Event.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `EventID` (`string`) — tag ``json:"event_id"``
- `Channel` (`string`) — tag ``json:"channel"``
- `FireAt` (`time.Time`) — tag ``json:"fire_at"``
- `SentAt` (`*time.Time`) — tag ``json:"sent_at,omitempty"``

**Métodos:**

```go
func (r ScheduledReminder) Clone() ScheduledReminder
```

- **Retornos:** `ScheduledReminder`

Clone returns a deep copy of the ScheduledReminder.

#### `type Service` (struct)

```go
type Service struct {
	store           Store
	now             func() time.Time
	idGen           func() string
	eventBus        *events.Bus
	meetingProvider MeetingLinkProvider
	bookMu          sync.Mutex
}
```

Service coordinates multi-tenant calendar operations, availability blocks,
slot calculation, recurrence expansion, conflict detection, event types,
atomic bookings, slot holds, team scheduling, date overrides, and reminders.
All operations are fail-closed on tenant context.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a Service backed by store. If store is nil, a MemoryStore is used.

**Métodos:**

```go
func (s *Service) AddBlock(ctx context.Context, block AvailabilityBlock) (AvailabilityBlock, error)
```

- **Parâmetros:** `ctx context.Context`, `block AvailabilityBlock`
- **Retornos:** `AvailabilityBlock`, `error`

AddBlock validates and stores an availability block (BlockFree or BlockBusy)
in the current tenant's scope.

```go
func (s *Service) AvailableSlots(
	ctx context.Context,
	calendarID string,
	from, to time.Time,
	slotDuration time.Duration,
) ([]Slot, error)
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`, `from time.Time`, `to time.Time`, `slotDuration time.Duration`
- **Retornos:** `[]Slot`, `error`

AvailableSlots calculates bookable slots of slotDuration within [from, to) for calendarID.
If slotDuration <= 0, the calendar's DefaultSlotMinutes is used.
It respects the calendar's WorkingHours (in its configured Timezone), BlockFree overrides,
BlockBusy overrides, existing Busy events (including recurrences, excluding cancelled events),
and the calendar's BufferBefore / BufferAfter durations.

```go
func (s *Service) AvailableSlotsForEventType(
	ctx context.Context,
	eventTypeID string,
	from, to time.Time,
) ([]Slot, error)
```

- **Parâmetros:** `ctx context.Context`, `eventTypeID string`, `from time.Time`, `to time.Time`
- **Retornos:** `[]Slot`, `error`

AvailableSlotsForEventType calculates bookable slots for an EventType within [from, to),
respecting MinNotice, MaxAdvanceDays, MaxBookingsPerDay, MaxBookingsPerWeek, MaxSeats
(remaining seats), SlotInterval, BufferBefore/BufferAfter, DateOverrides, active SlotHolds,
availability blocks, and ExcludedDates on recurring events.

```go
func (s *Service) AvailableTeamSlots(
	ctx context.Context,
	calendarIDs []string,
	mode TeamMode,
	from, to time.Time,
	duration time.Duration,
) ([]TeamSlot, error)
```

- **Parâmetros:** `ctx context.Context`, `calendarIDs []string`, `mode TeamMode`, `from time.Time`, `to time.Time`, `duration time.Duration`
- **Retornos:** `[]TeamSlot`, `error`

AvailableTeamSlots computes available slots across calendarIDs using either
TeamModeRoundRobin (union of free slots with AvailableCalendarIDs) or
TeamModeCollective (intersection where all calendars are free).

```go
func (s *Service) Book(ctx context.Context, input BookInput) (Event, error)
```

- **Parâmetros:** `ctx context.Context`, `input BookInput`
- **Retornos:** `Event`, `error`

Book atomically validates scheduling rules (EventType, MaxSeats, MinNotice,
MaxAdvanceDays, MaxBookingsPerDay/Week, active holds), invokes MeetingLinkProvider
if configured, schedules default reminders, persists the Event, and publishes
TopicBookingCreated on the configured event bus.

```go
func (s *Service) BookTeam(ctx context.Context, input BookTeamInput) (Event, error)
```

- **Parâmetros:** `ctx context.Context`, `input BookTeamInput`
- **Retornos:** `Event`, `error`

BookTeam atomically books a team slot:
  - TeamModeRoundRobin picks the free calendar with the lowest event load
    (breaking ties deterministically by input order) and books it.
  - TeamModeCollective verifies all participating calendars are free and
    creates linked events in every calendar atomically.

```go
func (s *Service) Cancel(ctx context.Context, eventID, reason string) (Event, error)
```

- **Parâmetros:** `ctx context.Context`, `eventID string`, `reason string`
- **Retornos:** `Event`, `error`

Cancel marks a booking as EventCanceled, respecting CancellationMinNotice,
recording CancelReason, and publishing TopicBookingCanceled.

```go
func (s *Service) ConfirmHold(ctx context.Context, holdID string, input BookInput) (Event, error)
```

- **Parâmetros:** `ctx context.Context`, `holdID string`, `input BookInput`
- **Retornos:** `Event`, `error`

ConfirmHold atomically converts an active, non-expired SlotHold into a confirmed Event.

```go
func (s *Service) Conflicts(ctx context.Context, calendarID string, startsAt, endsAt time.Time, excludeEventID string) ([]Occurrence, error)
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`, `startsAt time.Time`, `endsAt time.Time`, `excludeEventID string`
- **Retornos:** `[]Occurrence`, `error`

Conflicts returns all occurrences in calendarID that overlap [startsAt, endsAt),
optionally excluding excludeEventID (useful when updating an existing event).

```go
func (s *Service) Create(ctx context.Context, event Event) (Event, error)
```

- **Parâmetros:** `ctx context.Context`, `event Event`
- **Retornos:** `Event`, `error`

Create validates and stores a new event in the current tenant's scope.

```go
func (s *Service) CreateCalendar(ctx context.Context, cal Calendar) (Calendar, error)
```

- **Parâmetros:** `ctx context.Context`, `cal Calendar`
- **Retornos:** `Calendar`, `error`

CreateCalendar validates and stores a new calendar in the current tenant's scope.

```go
func (s *Service) CreateEventType(ctx context.Context, et EventType) (EventType, error)
```

- **Parâmetros:** `ctx context.Context`, `et EventType`
- **Retornos:** `EventType`, `error`

CreateEventType validates and stores a new EventType in the current tenant's scope.

```go
func (s *Service) Delete(ctx context.Context, eventID string) error
```

- **Parâmetros:** `ctx context.Context`, `eventID string`
- **Retornos:** `error`

Delete removes an event by ID within the current tenant's scope.

```go
func (s *Service) DeleteBlock(ctx context.Context, blockID string) error
```

- **Parâmetros:** `ctx context.Context`, `blockID string`
- **Retornos:** `error`

DeleteBlock removes an availability block by ID within the current tenant's scope.

```go
func (s *Service) DeleteCalendar(ctx context.Context, calendarID string) error
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`
- **Retornos:** `error`

DeleteCalendar removes a calendar by ID within the current tenant's scope.

```go
func (s *Service) DeleteDateOverride(ctx context.Context, calendarID, date string) error
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`, `date string`
- **Retornos:** `error`

DeleteDateOverride removes the DateOverride for (calendarID, date) within the current tenant's scope.

```go
func (s *Service) DeleteEventType(ctx context.Context, eventTypeID string) error
```

- **Parâmetros:** `ctx context.Context`, `eventTypeID string`
- **Retornos:** `error`

DeleteEventType removes an EventType by ID within the current tenant's scope.

```go
func (s *Service) ExcludeOccurrence(ctx context.Context, eventID, date string) error
```

- **Parâmetros:** `ctx context.Context`, `eventID string`, `date string`
- **Retornos:** `error`

ExcludeOccurrence adds a "YYYY-MM-DD" date to a recurring event's ExcludedDates
so that occurrence is skipped during Range, Conflicts, and AvailableSlots.

```go
func (s *Service) FindByExternalID(ctx context.Context, calendarID, source, externalID string) (*Event, error)
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`, `source string`, `externalID string`
- **Retornos:** `*Event`, `error`

FindByExternalID finds an event in calendarID matching source and externalID
within the current tenant's scope, enabling idempotent external synchronization.

```go
func (s *Service) Get(ctx context.Context, eventID string) (Event, error)
```

- **Parâmetros:** `ctx context.Context`, `eventID string`
- **Retornos:** `Event`, `error`

Get retrieves an event by ID within the current tenant's scope.

```go
func (s *Service) GetCalendar(ctx context.Context, calendarID string) (Calendar, error)
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`
- **Retornos:** `Calendar`, `error`

GetCalendar retrieves a calendar by ID within the current tenant's scope.

```go
func (s *Service) GetEventType(ctx context.Context, eventTypeID string) (EventType, error)
```

- **Parâmetros:** `ctx context.Context`, `eventTypeID string`
- **Retornos:** `EventType`, `error`

GetEventType retrieves an EventType by ID within the current tenant's scope.

```go
func (s *Service) GetEventTypeBySlug(ctx context.Context, slug string) (EventType, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`
- **Retornos:** `EventType`, `error`

GetEventTypeBySlug retrieves an EventType by slug within the current tenant's scope.

```go
func (s *Service) HoldSlot(ctx context.Context, input HoldSlotInput) (SlotHold, error)
```

- **Parâmetros:** `ctx context.Context`, `input HoldSlotInput`
- **Retornos:** `SlotHold`, `error`

HoldSlot atomically creates a temporary reservation on a time slot with a TTL,
preventing double-booking while a client completes checkout or confirmation.

```go
func (s *Service) ListBlocks(ctx context.Context, calendarID string, from, to time.Time) ([]AvailabilityBlock, error)
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`, `from time.Time`, `to time.Time`
- **Retornos:** `[]AvailabilityBlock`, `error`

ListBlocks returns availability blocks for calendarID in the current tenant's scope.
If from and to are non-zero, only blocks overlapping [from, to) are returned.

```go
func (s *Service) ListCalendars(ctx context.Context) ([]Calendar, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Calendar`, `error`

ListCalendars returns all calendars in the current tenant's scope.

```go
func (s *Service) ListDateOverrides(ctx context.Context, calendarID string) ([]DateOverride, error)
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`
- **Retornos:** `[]DateOverride`, `error`

ListDateOverrides returns all DateOverrides for calendarID within the current tenant's scope.

```go
func (s *Service) ListEventTypes(ctx context.Context, calendarID string) ([]EventType, error)
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`
- **Retornos:** `[]EventType`, `error`

ListEventTypes returns EventTypes in the current tenant's scope, optionally filtered by calendarID.

```go
func (s *Service) MarkAttended(ctx context.Context, eventID string) (Event, error)
```

- **Parâmetros:** `ctx context.Context`, `eventID string`
- **Retornos:** `Event`, `error`

MarkAttended marks an event's AttendanceStatus as AttendanceAttended.

```go
func (s *Service) MarkNoShow(ctx context.Context, eventID string) (Event, error)
```

- **Parâmetros:** `ctx context.Context`, `eventID string`
- **Retornos:** `Event`, `error`

MarkNoShow marks an event's AttendanceStatus as AttendanceNoShow.

```go
func (s *Service) ProcessDueReminders(ctx context.Context) ([]ScheduledReminder, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]ScheduledReminder`, `error`

ProcessDueReminders finds all unsent reminders with FireAt <= now in the
current tenant's scope, marks SentAt idempotently, and publishes TopicReminderDue
on the configured event bus.

```go
func (s *Service) Range(ctx context.Context, calendarID string, from, to time.Time) ([]Occurrence, error)
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`, `from time.Time`, `to time.Time`
- **Retornos:** `[]Occurrence`, `error`

Range expands single and recurring events in calendarID that overlap [from, to),
returning occurrences ordered by StartsAt ascending.

```go
func (s *Service) ReleaseHold(ctx context.Context, holdID string) error
```

- **Parâmetros:** `ctx context.Context`, `holdID string`
- **Retornos:** `error`

ReleaseHold releases an existing slot hold before its TTL expires.

```go
func (s *Service) Reschedule(ctx context.Context, eventID string, newStart, newEnd time.Time, reason string) (Event, error)
```

- **Parâmetros:** `ctx context.Context`, `eventID string`, `newStart time.Time`, `newEnd time.Time`, `reason string`
- **Retornos:** `Event`, `error`

Reschedule moves an existing booking to [newStart, newEnd), respecting
CancellationMinNotice, recording RescheduledFrom, and publishing TopicBookingRescheduled.

```go
func (s *Service) SetDateOverride(ctx context.Context, override DateOverride) (DateOverride, error)
```

- **Parâmetros:** `ctx context.Context`, `override DateOverride`
- **Retornos:** `DateOverride`, `error`

SetDateOverride upserts a DateOverride for a specific YYYY-MM-DD date on a calendar.

```go
func (s *Service) Update(ctx context.Context, event Event) (Event, error)
```

- **Parâmetros:** `ctx context.Context`, `event Event`
- **Retornos:** `Event`, `error`

Update validates and updates an existing event in the current tenant's scope.

```go
func (s *Service) UpdateCalendar(ctx context.Context, cal Calendar) (Calendar, error)
```

- **Parâmetros:** `ctx context.Context`, `cal Calendar`
- **Retornos:** `Calendar`, `error`

UpdateCalendar validates and updates an existing calendar in the current tenant's scope.

```go
func (s *Service) UpdateEventType(ctx context.Context, et EventType) (EventType, error)
```

- **Parâmetros:** `ctx context.Context`, `et EventType`
- **Retornos:** `EventType`, `error`

UpdateEventType validates and updates an existing EventType in the current tenant's scope.

#### `type Slot` (struct)

```go
type Slot struct {
	Start          time.Time `json:"start"`
	End            time.Time `json:"end"`
	RemainingSeats int       `json:"remaining_seats,omitempty"`
}
```

Slot represents an available bookable time slot returned by AvailableSlots.

**Campos:**

- `Start` (`time.Time`) — tag ``json:"start"``
- `End` (`time.Time`) — tag ``json:"end"``
- `RemainingSeats` (`int`) — tag ``json:"remaining_seats,omitempty"``

#### `type SlotHold` (struct)

```go
type SlotHold struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	CalendarID       string    `json:"calendar_id"`
	EventTypeID      string    `json:"event_type_id,omitempty"`
	HeldBy           string    `json:"held_by,omitempty"`
	StartsAt         time.Time `json:"starts_at"`
	EndsAt           time.Time `json:"ends_at"`
	ExpiresAt        time.Time `json:"expires_at"`
	ConfirmedEventID string    `json:"confirmed_event_id,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}
```

SlotHold represents a temporary reservation on a time slot to prevent double-booking.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `CalendarID` (`string`) — tag ``json:"calendar_id"``
- `EventTypeID` (`string`) — tag ``json:"event_type_id,omitempty"``
- `HeldBy` (`string`) — tag ``json:"held_by,omitempty"``
- `StartsAt` (`time.Time`) — tag ``json:"starts_at"``
- `EndsAt` (`time.Time`) — tag ``json:"ends_at"``
- `ExpiresAt` (`time.Time`) — tag ``json:"expires_at"``
- `ConfirmedEventID` (`string`) — tag ``json:"confirmed_event_id,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type Store` (interface)

```go
type Store interface {
	Create(ctx context.Context, event Event) error
	Get(ctx context.Context, tenantID, eventID string) (Event, error)
	Update(ctx context.Context, event Event) error
	Delete(ctx context.Context, tenantID, eventID string) error
	ListByCalendar(ctx context.Context, tenantID, calendarID string) ([]Event, error)
}
```

Store defines the persistence contract for calendar events, isolated by tenantID.

**Métodos da interface:**

- `Create` (`func(ctx context.Context, event Event) error`)
- `Get` (`func(ctx context.Context, tenantID, eventID string) (Event, error)`)
- `Update` (`func(ctx context.Context, event Event) error`)
- `Delete` (`func(ctx context.Context, tenantID, eventID string) error`)
- `ListByCalendar` (`func(ctx context.Context, tenantID, calendarID string) ([]Event, error)`)

#### `type TeamMode` (named)

```go
type TeamMode string
```

TeamMode defines how availability and bookings are coordinated across multiple calendars.

**Métodos:**

```go
func (m TeamMode) IsValid() bool
```

- **Retornos:** `bool`

IsValid reports whether m is a supported team scheduling mode.

#### `type TeamSlot` (struct)

```go
type TeamSlot struct {
	Start                time.Time `json:"start"`
	End                  time.Time `json:"end"`
	AvailableCalendarIDs []string  `json:"available_calendar_ids"`
}
```

TeamSlot represents an available time slot across a team of calendars.

**Campos:**

- `Start` (`time.Time`) — tag ``json:"start"``
- `End` (`time.Time`) — tag ``json:"end"``
- `AvailableCalendarIDs` (`[]string`) — tag ``json:"available_calendar_ids"``

#### `type TimeWindow` (struct)

```go
type TimeWindow struct {
	Start string `json:"start"` // "HH:MM" (00:00..23:59)
	End   string `json:"end"`   // "HH:MM" (00:01..24:00)
}
```

TimeWindow represents a daily working-hours interval in "HH:MM" 24-hour format.

**Campos:**

- `Start` (`string`) — tag ``json:"start"``: "HH:MM" (00:00..23:59)
- `End` (`string`) — tag ``json:"end"``: "HH:MM" (00:01..24:00)

**Métodos:**

```go
func (w TimeWindow) Validate() error
```

- **Retornos:** `error`

Validate checks that Start and End are valid HH:MM timestamps with End > Start.

