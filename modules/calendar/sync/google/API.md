# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/calendar/sync/google`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 7 tipo(s), 7 função(ões), 8 método(s), 2 constante(s), 5 variável(is)

## Pacote `google`

```go
import "github.com/promovaweb/go-sdk/modules/calendar/sync/google"
```

Package google provides bidirectional synchronization between modules/calendar
and Google Calendar via connectors/composio/google-calendar.

### Constantes

- `DefaultRemoteCalendarID` = `"primary"`: DefaultRemoteCalendarID is the default Google Calendar identifier used when
- `ExternalSource` = `"google"`: ExternalSource is the canonical ExternalSource identifier stored on local

### Variáveis e Erros

- `ErrInvalidCalendarID`: ErrInvalidCalendarID is returned when a local calendar ID is empty.
- `ErrInvalidClient`: ErrInvalidClient is returned when a nil Google Calendar connector client is passed.
- `ErrInvalidEventID`: ErrInvalidEventID is returned when a local event ID is empty.
- `ErrInvalidSyncer`: ErrInvalidSyncer is returned when Syncer is missing required dependencies.
- `ErrInvalidTimeRange`: ErrInvalidTimeRange is returned when a sync time range is invalid (e.g. to <= from).

### Tipos

#### `type AdapterOption` (named)

```go
type AdapterOption func(*ComposioAdapter)
```

AdapterOption configures a ComposioAdapter.

**Construtores:**

```go
func WithAdapterTimezone(tz string) AdapterOption
```

- **Parâmetros:** `tz string`
- **Retornos:** `AdapterOption`

WithAdapterTimezone sets the default IANA timezone used when sending
wall-clock timestamps to Google Calendar (default "UTC").

```go
func WithCreateMeetingRoom(enabled bool) AdapterOption
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `AdapterOption`

WithCreateMeetingRoom controls whether CreateEvent requests a Google Meet
conference room by default (default false).

```go
func WithSendUpdates(mode string) AdapterOption
```

- **Parâmetros:** `mode string`
- **Retornos:** `AdapterOption`

WithSendUpdates configures Google Calendar's send_updates parameter
("all", "externalOnly", "none").

#### `type ComposioAdapter` (struct)

```go
type ComposioAdapter struct {
	client            composioExecutor
	timezone          string
	createMeetingRoom bool
	sendUpdates       string
}
```

ComposioAdapter implements RemoteClient backed by connectors/composio/google-calendar.
Authentication (ConnectedAccountID / UserID) is configured on the *gcal.Client
via gcal.WithConnectedAccountID and gcal.WithUserID.

**Construtores:**

```go
func NewComposioAdapter(client *gcal.Client, opts ...AdapterOption) (*ComposioAdapter, error)
```

- **Parâmetros:** `client *gcal.Client`, `opts ...AdapterOption`
- **Retornos:** `*ComposioAdapter`, `error`

NewComposioAdapter creates a RemoteClient backed by a configured *gcal.Client.

**Métodos:**

```go
func (a *ComposioAdapter) CreateEvent(ctx context.Context, remoteCalendarID string, ev RemoteEvent) (RemoteEvent, error)
```

- **Parâmetros:** `ctx context.Context`, `remoteCalendarID string`, `ev RemoteEvent`
- **Retornos:** `RemoteEvent`, `error`

CreateEvent creates a new event on Google Calendar via GOOGLECALENDAR_CREATE_EVENT.

```go
func (a *ComposioAdapter) DeleteEvent(ctx context.Context, remoteCalendarID, remoteEventID string) error
```

- **Parâmetros:** `ctx context.Context`, `remoteCalendarID string`, `remoteEventID string`
- **Retornos:** `error`

DeleteEvent deletes an event from Google Calendar via GOOGLECALENDAR_DELETE_EVENT.

```go
func (a *ComposioAdapter) ListEvents(ctx context.Context, remoteCalendarID string, from, to time.Time) ([]RemoteEvent, error)
```

- **Parâmetros:** `ctx context.Context`, `remoteCalendarID string`, `from time.Time`, `to time.Time`
- **Retornos:** `[]RemoteEvent`, `error`

ListEvents lists events from Google Calendar overlapping [from, to) via
GOOGLECALENDAR_EVENTS_LIST, following pagination tokens automatically.

```go
func (a *ComposioAdapter) UpdateEvent(ctx context.Context, remoteCalendarID string, ev RemoteEvent) (RemoteEvent, error)
```

- **Parâmetros:** `ctx context.Context`, `remoteCalendarID string`, `ev RemoteEvent`
- **Retornos:** `RemoteEvent`, `error`

UpdateEvent updates an existing Google Calendar event via GOOGLECALENDAR_UPDATE_EVENT.

#### `type RemoteClient` (interface)

```go
type RemoteClient interface {
	CreateEvent(ctx context.Context, remoteCalendarID string, ev RemoteEvent) (RemoteEvent, error)
	UpdateEvent(ctx context.Context, remoteCalendarID string, ev RemoteEvent) (RemoteEvent, error)
	DeleteEvent(ctx context.Context, remoteCalendarID, remoteEventID string) error
	ListEvents(ctx context.Context, remoteCalendarID string, from, to time.Time) ([]RemoteEvent, error)
}
```

RemoteClient abstracts Google Calendar event operations so Syncer can work
with ComposioAdapter in production or offline fakes in tests.

**Métodos da interface:**

- `CreateEvent` (`func(ctx context.Context, remoteCalendarID string, ev RemoteEvent) (RemoteEvent, error)`)
- `UpdateEvent` (`func(ctx context.Context, remoteCalendarID string, ev RemoteEvent) (RemoteEvent, error)`)
- `DeleteEvent` (`func(ctx context.Context, remoteCalendarID, remoteEventID string) error`)
- `ListEvents` (`func(ctx context.Context, remoteCalendarID string, from, to time.Time) ([]RemoteEvent, error)`)

#### `type RemoteEvent` (struct)

```go
type RemoteEvent struct {
	ID           string                 `json:"id,omitempty"`
	Title        string                 `json:"title"`
	Description  string                 `json:"description,omitempty"`
	Location     string                 `json:"location,omitempty"`
	MeetingURL   string                 `json:"meeting_url,omitempty"`
	StartsAt     time.Time              `json:"starts_at"`
	EndsAt       time.Time              `json:"ends_at"`
	AllDay       bool                   `json:"all_day,omitempty"`
	Attendees    []string               `json:"attendees,omitempty"`
	Participants []calendar.Participant `json:"participants,omitempty"`
	Status       calendar.EventStatus   `json:"status,omitempty"`
	Busy         bool                   `json:"busy"`
}
```

RemoteEvent is the normalized representation of a Google Calendar event
exchanged between Syncer and RemoteClient.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``
- `Title` (`string`) — tag ``json:"title"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Location` (`string`) — tag ``json:"location,omitempty"``
- `MeetingURL` (`string`) — tag ``json:"meeting_url,omitempty"``
- `StartsAt` (`time.Time`) — tag ``json:"starts_at"``
- `EndsAt` (`time.Time`) — tag ``json:"ends_at"``
- `AllDay` (`bool`) — tag ``json:"all_day,omitempty"``
- `Attendees` (`[]string`) — tag ``json:"attendees,omitempty"``
- `Participants` (`[]calendar.Participant`) — tag ``json:"participants,omitempty"``
- `Status` (`calendar.EventStatus`) — tag ``json:"status,omitempty"``
- `Busy` (`bool`) — tag ``json:"busy"``

#### `type SyncOption` (named)

```go
type SyncOption func(*Syncer)
```

SyncOption configures a Syncer instance.

**Construtores:**

```go
func WithRemoteCalendarID(remoteCalendarID string) SyncOption
```

- **Parâmetros:** `remoteCalendarID string`
- **Retornos:** `SyncOption`

WithRemoteCalendarID sets the default remote Google Calendar identifier used
by PushEvent and when remoteCalendarID is empty (default "primary").

```go
func WithSource(source string) SyncOption
```

- **Parâmetros:** `source string`
- **Retornos:** `SyncOption`

WithSource overrides the ExternalSource tag written on synchronized events
(default "google").

#### `type SyncReport` (struct)

```go
type SyncReport struct {
	CreatedLocal  int
	UpdatedLocal  int
	CreatedRemote int
	UpdatedRemote int
	Errors        []error
}
```

SyncReport summarizes the outcome of a PullRange or bidirectional Sync run.

**Campos:**

- `CreatedLocal` (`int`)
- `UpdatedLocal` (`int`)
- `CreatedRemote` (`int`)
- `UpdatedRemote` (`int`)
- `Errors` (`[]error`)

#### `type Syncer` (struct)

```go
type Syncer struct {
	calSvc           *calendar.Service
	remote           RemoteClient
	remoteCalendarID string
	source           string
}
```

Syncer synchronizes events between a multi-tenant modules/calendar Service
and Google Calendar via a RemoteClient. All operations are fail-closed on
tenant context.

**Construtores:**

```go
func NewSyncer(calSvc *calendar.Service, remote RemoteClient, opts ...SyncOption) *Syncer
```

- **Parâmetros:** `calSvc *calendar.Service`, `remote RemoteClient`, `opts ...SyncOption`
- **Retornos:** `*Syncer`

NewSyncer creates a new Syncer coordinating calSvc and remote.

**Métodos:**

```go
func (s *Syncer) PullRange(ctx context.Context, calendarID, remoteCalendarID string, from, to time.Time) (SyncReport, error)
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`, `remoteCalendarID string`, `from time.Time`, `to time.Time`
- **Retornos:** `SyncReport`, `error`

PullRange imports or updates Google Calendar events overlapping [from, to)
into calendarID. Idempotency is guaranteed via FindByExternalID using
ExternalSource ("google") and the remote event ID.

```go
func (s *Syncer) PushEvent(ctx context.Context, calendarID, eventID string) (calendar.Event, error)
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`, `eventID string`
- **Retornos:** `calendar.Event`, `error`

PushEvent pushes a single local event to Google Calendar. If the event does
not yet have an ExternalID for this source, it creates a new remote event;
otherwise it updates the existing remote event idempotently. After pushing,
ExternalSource and ExternalID are persisted on the local event.

```go
func (s *Syncer) PushEventTo(ctx context.Context, calendarID, remoteCalendarID, eventID string) (calendar.Event, error)
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`, `remoteCalendarID string`, `eventID string`
- **Retornos:** `calendar.Event`, `error`

PushEventTo pushes a single local event to the specified remoteCalendarID.

```go
func (s *Syncer) Sync(ctx context.Context, calendarID, remoteCalendarID string, from, to time.Time) (SyncReport, error)
```

- **Parâmetros:** `ctx context.Context`, `calendarID string`, `remoteCalendarID string`, `from time.Time`, `to time.Time`
- **Retornos:** `SyncReport`, `error`

Sync performs bidirectional synchronization for [from, to):
 1. Pulls remote events into calendarID (creating or updating local events).
 2. Pushes local events in [from, to) that were not just pulled in step 1
    (creating new remote events or updating existing ones).

