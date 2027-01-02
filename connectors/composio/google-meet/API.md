# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/google-meet`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 47 tipo(s), 5 função(ões), 36 método(s), 27 constante(s), 7 variável(is)

## Pacote `meet`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
```

Package meet provides a typed Go client for the Composio Google Meet
toolkit actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].

A Composio account, API key, and a connected Google Meet account are required.

# Quick Start

Use [NewClientFromEnv] to create both the Composio base connection and the
Google Meet client from environment variables, or pass an existing
[*composio.Client] to [NewClient] when sharing one Composio connection
across multiple toolkits.

# Pinned Toolkit Version

By default, every call pins [DefaultVersion] ("20261125_00"). Use
[WithVersion] or COMPOSIO_GOOGLEMEET_VERSION to override the toolkit version.

# Errors and Safety

Upstream Google Meet API failures returned through Composio are wrapped in
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
while Composio platform failures remain [*composio.ToolExecutionError]
(matching [composio.ErrToolExecution]). Write and destructive actions are
never retried automatically.

### Constantes

- `DefaultVersion` = `"20261125_00"`: DefaultVersion is the pinned Composio Google Meet toolkit version used by
- `SlugBatchUpdateMembers` = `"GOOGLEMEET_BATCH_UPDATE_MEMBERS"`: SlugBatchUpdateMembers is the Composio tool slug for Batch Update Google Meet Members.
- `SlugCreateMember` = `"GOOGLEMEET_CREATE_MEMBER"`: SlugCreateMember is the Composio tool slug for Create Member.
- `SlugCreateSpace` = `"GOOGLEMEET_CREATE_MEET"`: SlugCreateSpace is the Composio tool slug for Create Google Meet Space.
- `SlugDeleteMember` = `"GOOGLEMEET_DELETE_MEMBER"`: SlugDeleteMember is the Composio tool slug for Delete Google Meet Space Member.
- `SlugEndActiveConference` = `"GOOGLEMEET_END_ACTIVE_CONFERENCE"`: SlugEndActiveConference is the Composio tool slug for End active conference.
- `SlugGetConferenceRecord` = `"GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME"`: SlugGetConferenceRecord is the Composio tool slug for Get conference record by name.
- `SlugGetMember` = `"GOOGLEMEET_GET_MEMBER"`: SlugGetMember is the Composio tool slug for Get Member.
- `SlugGetParticipant` = `"GOOGLEMEET_GET_PARTICIPANT"`: SlugGetParticipant is the Composio tool slug for Get Participant.
- `SlugGetParticipantSession` = `"GOOGLEMEET_GET_PARTICIPANT_SESSION"`: SlugGetParticipantSession is the Composio tool slug for Get Participant Details.
- `SlugGetRecording` = `"GOOGLEMEET_GET_RECORDING"`: SlugGetRecording is the Composio tool slug for Get Recording.
- `SlugGetRecordingsByConference` = `"GOOGLEMEET_GET_RECORDINGS_BY_CONFERENCE_RECORD_ID"`: SlugGetRecordingsByConference is the Composio tool slug for Get recordings by conference record ID.
- `SlugGetSmartNote` = `"GOOGLEMEET_GET_SMART_NOTE"`: SlugGetSmartNote is the Composio tool slug for Get Smart Note.
- `SlugGetSpace` = `"GOOGLEMEET_GET_MEET"`: SlugGetSpace is the Composio tool slug for Get Meet details.
- `SlugGetTranscript` = `"GOOGLEMEET_GET_TRANSCRIPT"`: SlugGetTranscript is the Composio tool slug for Get Transcript.
- `SlugGetTranscriptEntry` = `"GOOGLEMEET_GET_TRANSCRIPT_ENTRY"`: SlugGetTranscriptEntry is the Composio tool slug for Get Transcript Entry.
- `SlugListConferenceRecords` = `"GOOGLEMEET_LIST_CONFERENCE_RECORDS"`: SlugListConferenceRecords is the Composio tool slug for List Conference Records.
- `SlugListMembers` = `"GOOGLEMEET_LIST_MEMBERS"`: SlugListMembers is the Composio tool slug for List Members.
- `SlugListParticipantSessions` = `"GOOGLEMEET_LIST_PARTICIPANT_SESSIONS"`: SlugListParticipantSessions is the Composio tool slug for List Participant Sessions.
- `SlugListParticipants` = `"GOOGLEMEET_LIST_PARTICIPANTS"`: SlugListParticipants is the Composio tool slug for List Participants.
- `SlugListRecordings` = `"GOOGLEMEET_LIST_RECORDINGS"`: SlugListRecordings is the Composio tool slug for List Recordings.
- `SlugListSmartNotes` = `"GOOGLEMEET_LIST_SMART_NOTES"`: SlugListSmartNotes is the Composio tool slug for List Smart Notes.
- `SlugListTranscriptEntries` = `"GOOGLEMEET_LIST_TRANSCRIPT_ENTRIES"`: SlugListTranscriptEntries is the Composio tool slug for List Transcript Entries.
- `SlugListTranscripts` = `"GOOGLEMEET_GET_TRANSCRIPTS_BY_CONFERENCE_RECORD_ID"`: SlugListTranscripts is the Composio tool slug for Get transcripts by conference record ID.
- `SlugUpdateMember` = `"GOOGLEMEET_UPDATE_MEMBER"`: SlugUpdateMember is the Composio tool slug for Update Google Meet Member.
- `SlugUpdateSpace` = `"GOOGLEMEET_UPDATE_SPACE"`: SlugUpdateSpace is the Composio tool slug for Update Google Meet Space.
- `Version` = `"0.2.1"`: Version is the semantic version of the google-meet-composio-sdk-go module.

### Variáveis e Erros

- `ErrConferenceNotFound`: ErrConferenceNotFound is returned by [Client.LatestConference] when the
- `ErrConfirmationRequired`: ErrConfirmationRequired is returned by [Client.EndConference] when
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a Google Meet tool
- `ErrRepeatedPageToken`: ErrRepeatedPageToken is returned by paginated helpers when the upstream
- `ErrRoomResultUncertain`: ErrRoomResultUncertain is returned by [Client.CreateRoom] when the tool
- `ErrTranscriptNotFound`: ErrTranscriptNotFound is returned by [Client.FullTranscript] when a
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by high-level helpers when a tool

### Tipos

#### `type AttendanceEntry` (struct)

```go
type AttendanceEntry struct {
	// ParticipantName is the participant resource name.
	ParticipantName string
	// ParticipantID is the raw participant identifier.
	ParticipantID string
	// DisplayName is the participant display name when available.
	DisplayName string
	// Email is the participant email address when available.
	Email string
	// UserType classifies the identity: "signedin", "anonymous", "phone", or "".
	UserType string
	// FirstJoin is the earliest recorded join time.
	FirstJoin time.Time
	// LastLeave is the latest recorded leave time (zero if still ongoing).
	LastLeave time.Time
	// TotalDuration is the merged duration across all sessions, counting
	// overlapping sessions only once.
	TotalDuration time.Duration
	// Ongoing reports whether any session for this participant is still ongoing
	// in an active conference.
	Ongoing bool
	// EndEstimated reports whether any session end time was estimated from the
	// conference end time.
	EndEstimated bool
	// Sessions holds the individual join/leave sessions sorted by StartTime.
	Sessions []SessionInterval
}
```

AttendanceEntry aggregates presence and total duration for one participant.

**Campos:**

- `ParticipantName` (`string`): ParticipantName is the participant resource name.
- `ParticipantID` (`string`): ParticipantID is the raw participant identifier.
- `DisplayName` (`string`): DisplayName is the participant display name when available.
- `Email` (`string`): Email is the participant email address when available.
- `UserType` (`string`): UserType classifies the identity: "signedin", "anonymous", "phone", or "".
- `FirstJoin` (`time.Time`): FirstJoin is the earliest recorded join time.
- `LastLeave` (`time.Time`): LastLeave is the latest recorded leave time (zero if still ongoing).
- `TotalDuration` (`time.Duration`): TotalDuration is the merged duration across all sessions, counting
- `Ongoing` (`bool`): Ongoing reports whether any session for this participant is still ongoing
- `EndEstimated` (`bool`): EndEstimated reports whether any session end time was estimated from the
- `Sessions` (`[]SessionInterval`): Sessions holds the individual join/leave sessions sorted by StartTime.

#### `type AttendanceRequest` (struct)

```go
type AttendanceRequest struct {
	// ConferenceRecordID is the conference record ID or resource name
	// ("conferenceRecords/{id}"). Required.
	ConferenceRecordID string
	// MaxPages caps the number of pages fetched per list endpoint (default 50).
	MaxPages int
	// PageSize optionally sets the requested page size per list call.
	PageSize int64
	// Now is the reference timestamp used to compute elapsed time for ongoing
	// sessions that have no end time. Defaults to time.Now().UTC().
	Now time.Time
}
```

AttendanceRequest configures [Client.AttendanceReport].

**Campos:**

- `ConferenceRecordID` (`string`): ConferenceRecordID is the conference record ID or resource name
- `MaxPages` (`int`): MaxPages caps the number of pages fetched per list endpoint (default 50).
- `PageSize` (`int64`): PageSize optionally sets the requested page size per list call.
- `Now` (`time.Time`): Now is the reference timestamp used to compute elapsed time for ongoing

#### `type AttendanceResult` (struct)

```go
type AttendanceResult struct {
	// ConferenceRecordID is the normalized conference record ID.
	ConferenceRecordID string
	// ConferenceEndTime is the conference end time reported by Google Meet, or
	// zero when the conference is still active.
	ConferenceEndTime time.Time
	// Entries lists attendance details for each participant.
	Entries []AttendanceEntry
	// PagesRead is the total number of list pages fetched.
	PagesRead int
	// Truncated reports whether pagination stopped because MaxPages was reached
	// while more pages remained available.
	Truncated bool
	// LogIDs collects the Composio execution log IDs of all calls made.
	LogIDs []string
	// Raw holds the raw JSON payload returned by the last tool execution.
	Raw json.RawMessage
	// Raws collects the raw JSON payload returned by every tool execution in order.
	Raws []json.RawMessage
}
```

AttendanceResult holds the attendance report returned by
[Client.AttendanceReport].

**Campos:**

- `ConferenceRecordID` (`string`): ConferenceRecordID is the normalized conference record ID.
- `ConferenceEndTime` (`time.Time`): ConferenceEndTime is the conference end time reported by Google Meet, or
- `Entries` (`[]AttendanceEntry`): Entries lists attendance details for each participant.
- `PagesRead` (`int`): PagesRead is the total number of list pages fetched.
- `Truncated` (`bool`): Truncated reports whether pagination stopped because MaxPages was reached
- `LogIDs` (`[]string`): LogIDs collects the Composio execution log IDs of all calls made.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload returned by the last tool execution.
- `Raws` (`[]json.RawMessage`): Raws collects the raw JSON payload returned by every tool execution in order.

#### `type BatchUpdateMembersParams` (struct)

```go
type BatchUpdateMembersParams struct {
	// Parent: Required. Shared parent of all members: spaces/{space}.
	Parent string `json:"parent"`
	// Requests: Required. Between 1 and 500 member updates in the same space.
	Requests []json.RawMessage `json:"requests"`
	// UpdateMask: Optional. Member fields to update for every child request, such as 'role' or 'email,role'. With no top-level or child mask, all fields...
	UpdateMask string `json:"updateMask,omitzero"`
}
```

BatchUpdateMembersParams holds input parameters for [Client.BatchUpdateMembers] (GOOGLEMEET_BATCH_UPDATE_MEMBERS).

**Campos:**

- `Parent` (`string`) — tag ``json:"parent"``: Parent: Required. Shared parent of all members: spaces/{space}.
- `Requests` (`[]json.RawMessage`) — tag ``json:"requests"``: Requests: Required. Between 1 and 500 member updates in the same space.
- `UpdateMask` (`string`) — tag ``json:"updateMask,omitzero"``: UpdateMask: Optional. Member fields to update for every child request, such as 'role' or 'email,role'. With no top-level or child mask, all fields...

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Google Meet toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
}
```

Client executes typed Google Meet toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed Google Meet [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured Google Meet [Client].

It also reads optional Google Meet defaults from
COMPOSIO_GOOGLEMEET_CONNECTED_ACCOUNT_ID, COMPOSIO_GOOGLEMEET_USER_ID, and
COMPOSIO_GOOGLEMEET_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) AttendanceReport(ctx context.Context, req AttendanceRequest) (AttendanceResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req AttendanceRequest`
- **Retornos:** `AttendanceResult`, `error`

AttendanceReport reads the conference record once, then lists all
participants and their sessions, computing each participant's total presence
duration without double-counting overlapping sessions.

A session without an end time is marked Ongoing only when the conference
itself has not ended. If the conference already has an end time, open
sessions are capped at that conference end time with EndEstimated set to
true and never counted up to Now.

If pagination fails or a cursor repeats partway through, AttendanceReport
returns the entries already collected alongside the error.

```go
func (c *Client) BatchUpdateMembers(ctx context.Context, in BatchUpdateMembersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchUpdateMembersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchUpdateMembers executes GOOGLEMEET_BATCH_UPDATE_MEMBERS (Batch Update Google Meet Members).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ConferenceRecordings(ctx context.Context, req RecordingsRequest) (RecordingsResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req RecordingsRequest`
- **Retornos:** `RecordingsResult`, `error`

ConferenceRecordings lists all recordings for a conference record across
pages, stopping at MaxPages or on a repeated cursor. Partial results are
returned alongside any error.

```go
func (c *Client) CreateMember(ctx context.Context, in CreateMemberParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateMemberParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateMember executes GOOGLEMEET_CREATE_MEMBER (Create Member).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateRoom(ctx context.Context, req CreateRoomRequest) (RoomResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req CreateRoomRequest`
- **Retornos:** `RoomResult`, `error`

CreateRoom creates a Google Meet space with optional moderation, artifact
settings, and co-host members.

This write operation is never retried automatically. When CoHosts are
provided and a member call fails partway through, CreateRoom returns the
already-created RoomResult and CoHostsAdded alongside the error so callers
do not create a duplicate space.

```go
func (c *Client) CreateSpace(ctx context.Context, in CreateSpaceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateSpaceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateSpace executes GOOGLEMEET_CREATE_MEET (Create Google Meet Space).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteMember(ctx context.Context, in DeleteMemberParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteMemberParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteMember executes GOOGLEMEET_DELETE_MEMBER (Delete Google Meet Space Member).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) EndActiveConference(ctx context.Context, in EndActiveConferenceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EndActiveConferenceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EndActiveConference executes GOOGLEMEET_END_ACTIVE_CONFERENCE (End active conference).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) EndConference(ctx context.Context, req EndConferenceRequest) (EndConferenceResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req EndConferenceRequest`
- **Retornos:** `EndConferenceResult`, `error`

EndConference terminates an active Google Meet conference in the given space,
immediately disconnecting all participants.

This action cannot be undone and is never retried automatically. Callers must
set ConfirmEndActive to true explicitly; otherwise EndConference returns
[ErrConfirmationRequired] without calling the API.

```go
func (c *Client) FullTranscript(ctx context.Context, req TranscriptRequest) (TranscriptResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req TranscriptRequest`
- **Retornos:** `TranscriptResult`, `error`

FullTranscript retrieves all pages of a conference transcript, sorts dated
spoken segments chronologically by StartTime while keeping segments with
missing or invalid timestamps in their arrival position, preserves spoken
text verbatim, and optionally resolves speaker names via conference
participants.

If pagination or speaker resolution fails partway through, FullTranscript
returns the entries already read alongside the error.

```go
func (c *Client) GetConferenceRecord(ctx context.Context, in GetConferenceRecordParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetConferenceRecordParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetConferenceRecord executes GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME (Get conference record by name).

```go
func (c *Client) GetMember(ctx context.Context, in GetMemberParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMemberParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMember executes GOOGLEMEET_GET_MEMBER (Get Member).

```go
func (c *Client) GetParticipant(ctx context.Context, in GetParticipantParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetParticipantParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetParticipant executes GOOGLEMEET_GET_PARTICIPANT (Get Participant).

```go
func (c *Client) GetParticipantSession(ctx context.Context, in GetParticipantSessionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetParticipantSessionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetParticipantSession executes GOOGLEMEET_GET_PARTICIPANT_SESSION (Get Participant Details).

```go
func (c *Client) GetRecording(ctx context.Context, in GetRecordingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetRecordingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetRecording executes GOOGLEMEET_GET_RECORDING (Get Recording).

```go
func (c *Client) GetRecordingsByConference(ctx context.Context, in GetRecordingsByConferenceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetRecordingsByConferenceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetRecordingsByConference executes GOOGLEMEET_GET_RECORDINGS_BY_CONFERENCE_RECORD_ID (Get recordings by conference record ID).

```go
func (c *Client) GetSmartNote(ctx context.Context, in GetSmartNoteParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetSmartNoteParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSmartNote executes GOOGLEMEET_GET_SMART_NOTE (Get Smart Note).

```go
func (c *Client) GetSpace(ctx context.Context, in GetSpaceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetSpaceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSpace executes GOOGLEMEET_GET_MEET (Get Meet details).

```go
func (c *Client) GetTranscript(ctx context.Context, in GetTranscriptParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetTranscriptParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetTranscript executes GOOGLEMEET_GET_TRANSCRIPT (Get Transcript).

```go
func (c *Client) GetTranscriptEntry(ctx context.Context, in GetTranscriptEntryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetTranscriptEntryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetTranscriptEntry executes GOOGLEMEET_GET_TRANSCRIPT_ENTRY (Get Transcript Entry).

```go
func (c *Client) LatestConference(ctx context.Context, req LatestConferenceRequest) (ConferenceResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req LatestConferenceRequest`
- **Retornos:** `ConferenceResult`, `error`

LatestConference retrieves the most recent Google Meet conference record
matching the optional filter criteria, selecting by StartTime rather than
relying on provider ordering.

```go
func (c *Client) ListConferenceRecords(ctx context.Context, in ListConferenceRecordsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListConferenceRecordsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListConferenceRecords executes GOOGLEMEET_LIST_CONFERENCE_RECORDS (List Conference Records).

```go
func (c *Client) ListMembers(ctx context.Context, in ListMembersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMembersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMembers executes GOOGLEMEET_LIST_MEMBERS (List Members).

```go
func (c *Client) ListParticipantSessions(ctx context.Context, in ListParticipantSessionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListParticipantSessionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListParticipantSessions executes GOOGLEMEET_LIST_PARTICIPANT_SESSIONS (List Participant Sessions).

```go
func (c *Client) ListParticipants(ctx context.Context, in ListParticipantsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListParticipantsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListParticipants executes GOOGLEMEET_LIST_PARTICIPANTS (List Participants).

```go
func (c *Client) ListRecordings(ctx context.Context, in ListRecordingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListRecordingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListRecordings executes GOOGLEMEET_LIST_RECORDINGS (List Recordings).

```go
func (c *Client) ListSmartNotes(ctx context.Context, in ListSmartNotesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListSmartNotesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListSmartNotes executes GOOGLEMEET_LIST_SMART_NOTES (List Smart Notes).

```go
func (c *Client) ListTranscriptEntries(ctx context.Context, in ListTranscriptEntriesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListTranscriptEntriesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListTranscriptEntries executes GOOGLEMEET_LIST_TRANSCRIPT_ENTRIES (List Transcript Entries).

```go
func (c *Client) ListTranscripts(ctx context.Context, in ListTranscriptsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListTranscriptsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListTranscripts executes GOOGLEMEET_GET_TRANSCRIPTS_BY_CONFERENCE_RECORD_ID (Get transcripts by conference record ID).

```go
func (c *Client) UpdateMember(ctx context.Context, in UpdateMemberParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateMemberParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateMember executes GOOGLEMEET_UPDATE_MEMBER (Update Google Meet Member).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateSpace(ctx context.Context, in UpdateSpaceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateSpaceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateSpace executes GOOGLEMEET_UPDATE_SPACE (Update Google Meet Space).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned Google Meet toolkit version.

#### `type ConferenceResult` (struct)

```go
type ConferenceResult struct {
	// Conference is the most recent matching conference record.
	Conference ConferenceSummary
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON payload returned by Google Meet.
	Raw json.RawMessage
}
```

ConferenceResult holds the conference returned by [Client.LatestConference].

**Campos:**

- `Conference` (`ConferenceSummary`): Conference is the most recent matching conference record.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload returned by Google Meet.

#### `type ConferenceSummary` (struct)

```go
type ConferenceSummary struct {
	// Name is the resource name (conferenceRecords/{id}).
	Name string
	// ID is the raw conference record identifier without "conferenceRecords/".
	ID string
	// Space is the space resource name associated with the conference.
	Space string
	// StartTime is when the conference started.
	StartTime time.Time
	// EndTime is when the conference ended (zero when still active).
	EndTime time.Time
	// Active reports whether the conference has no recorded end time.
	Active bool
}
```

ConferenceSummary describes a single Google Meet conference record.

**Campos:**

- `Name` (`string`): Name is the resource name (conferenceRecords/{id}).
- `ID` (`string`): ID is the raw conference record identifier without "conferenceRecords/".
- `Space` (`string`): Space is the space resource name associated with the conference.
- `StartTime` (`time.Time`): StartTime is when the conference started.
- `EndTime` (`time.Time`): EndTime is when the conference ended (zero when still active).
- `Active` (`bool`): Active reports whether the conference has no recorded end time.

#### `type CreateMemberParams` (struct)

```go
type CreateMemberParams struct {
	// Name: Optional. Identifier of the member. Format: spaces/{space}/members/{member}.
	Name string `json:"name,omitzero"`
	// Role: Optional. Meeting role assigned to the member. COHOST assigns the co-host role. ROLE_UNSPECIFIED leaves the contributor or viewer role...
	Role string `json:"role,omitzero"`
	// Email: Required for creation.
	Email string `json:"email"`
	// Fields: Optional partial-response field selector.
	Fields string `json:"fields,omitzero"`
	// Parent: Required. Resource name of the meeting space. Format: spaces/{space}.
	Parent string `json:"parent"`
}
```

CreateMemberParams holds input parameters for [Client.CreateMember] (GOOGLEMEET_CREATE_MEMBER).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Optional. Identifier of the member. Format: spaces/{space}/members/{member}.
- `Role` (`string`) — tag ``json:"role,omitzero"``: Role: Optional. Meeting role assigned to the member. COHOST assigns the co-host role. ROLE_UNSPECIFIED leaves the contributor or viewer role...
- `Email` (`string`) — tag ``json:"email"``: Email: Required for creation.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional partial-response field selector.
- `Parent` (`string`) — tag ``json:"parent"``: Parent: Required. Resource name of the meeting space. Format: spaces/{space}.

#### `type CreateRoomRequest` (struct)

```go
type CreateRoomRequest struct {
	// AccessType sets the space access type (for example, "OPEN", "TRUSTED", or "RESTRICTED").
	AccessType string
	// EntryPointAccess sets entry point restrictions (for example, "ALL" or "CREATOR_APP_ONLY").
	EntryPointAccess string
	// Moderation sets host moderation ("ON" or "OFF").
	Moderation string
	// AutoRecording enables or disables automatic recording when non-nil.
	AutoRecording *bool
	// AutoTranscription enables or disables automatic transcription when non-nil.
	AutoTranscription *bool
	// AutoSmartNotes enables or disables automatic Gemini Smart Notes when non-nil.
	AutoSmartNotes *bool
	// CoHosts lists optional email addresses to register as COHOST members after
	// the space is created.
	CoHosts []string
}
```

CreateRoomRequest configures [Client.CreateRoom].

**Campos:**

- `AccessType` (`string`): AccessType sets the space access type (for example, "OPEN", "TRUSTED", or "RESTRICTED").
- `EntryPointAccess` (`string`): EntryPointAccess sets entry point restrictions (for example, "ALL" or "CREATOR_APP_ONLY").
- `Moderation` (`string`): Moderation sets host moderation ("ON" or "OFF").
- `AutoRecording` (`*bool`): AutoRecording enables or disables automatic recording when non-nil.
- `AutoTranscription` (`*bool`): AutoTranscription enables or disables automatic transcription when non-nil.
- `AutoSmartNotes` (`*bool`): AutoSmartNotes enables or disables automatic Gemini Smart Notes when non-nil.
- `CoHosts` (`[]string`): CoHosts lists optional email addresses to register as COHOST members after

#### `type CreateSpaceParams` (struct)

```go
type CreateSpaceParams struct {
	// Config: Optional configuration for the meeting space.
	Config json.RawMessage `json:"config,omitzero"`
}
```

CreateSpaceParams holds input parameters for [Client.CreateSpace] (GOOGLEMEET_CREATE_MEET).

**Campos:**

- `Config` (`json.RawMessage`) — tag ``json:"config,omitzero"``: Config: Optional configuration for the meeting space.

#### `type DeleteMemberParams` (struct)

```go
type DeleteMemberParams struct {
	// Name: Required. Full resource name of the member whose previously assigned space roles should be deleted. Format:...
	Name string `json:"name"`
}
```

DeleteMemberParams holds input parameters for [Client.DeleteMember] (GOOGLEMEET_DELETE_MEMBER).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Required. Full resource name of the member whose previously assigned space roles should be deleted. Format:...

#### `type EndActiveConferenceParams` (struct)

```go
type EndActiveConferenceParams struct {
	// SpaceName: REQUIRED. Resource name of the space in the format 'spaces/{space}' where {space} is a unique, case-sensitive server-generated ID....
	SpaceName string `json:"space_name"`
}
```

EndActiveConferenceParams holds input parameters for [Client.EndActiveConference] (GOOGLEMEET_END_ACTIVE_CONFERENCE).

**Campos:**

- `SpaceName` (`string`) — tag ``json:"space_name"``: SpaceName: REQUIRED. Resource name of the space in the format 'spaces/{space}' where {space} is a unique, case-sensitive server-generated ID....

#### `type EndConferenceRequest` (struct)

```go
type EndConferenceRequest struct {
	// SpaceName is the space resource name ("spaces/{id}") or raw space ID.
	// Required.
	SpaceName string
	// ConfirmEndActive must be set to true to confirm disconnecting all active
	// participants. Leaving it false returns [ErrConfirmationRequired].
	ConfirmEndActive bool
}
```

EndConferenceRequest configures [Client.EndConference].

**Campos:**

- `SpaceName` (`string`): SpaceName is the space resource name ("spaces/{id}") or raw space ID.
- `ConfirmEndActive` (`bool`): ConfirmEndActive must be set to true to confirm disconnecting all active

#### `type EndConferenceResult` (struct)

```go
type EndConferenceResult struct {
	// SpaceName is the normalized space resource name ("spaces/{id}").
	SpaceName string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON payload returned by Google Meet.
	Raw json.RawMessage
}
```

EndConferenceResult holds the result of [Client.EndConference].

**Campos:**

- `SpaceName` (`string`): SpaceName is the normalized space resource name ("spaces/{id}").
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload returned by Google Meet.

#### `type GetConferenceRecordParams` (struct)

```go
type GetConferenceRecordParams struct {
	// Name: Required. Resource name of the conference record. Format: 'conferenceRecords/{conference_record}' where {conference_record} is a unique...
	Name string `json:"name"`
}
```

GetConferenceRecordParams holds input parameters for [Client.GetConferenceRecord] (GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Required. Resource name of the conference record. Format: 'conferenceRecords/{conference_record}' where {conference_record} is a unique...

#### `type GetMemberParams` (struct)

```go
type GetMemberParams struct {
	// Name: Required. Resource name of the member: spaces/{space}/members/{member}.
	Name string `json:"name"`
	// Fields: Optional partial-response field selector.
	Fields string `json:"fields,omitzero"`
}
```

GetMemberParams holds input parameters for [Client.GetMember] (GOOGLEMEET_GET_MEMBER).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Required. Resource name of the member: spaces/{space}/members/{member}.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional partial-response field selector.

#### `type GetParticipantParams` (struct)

```go
type GetParticipantParams struct {
	// Name: Required. Participant resource name: conferenceRecords/{record}/participants/{id}.
	Name string `json:"name"`
}
```

GetParticipantParams holds input parameters for [Client.GetParticipant] (GOOGLEMEET_GET_PARTICIPANT).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Required. Participant resource name: conferenceRecords/{record}/participants/{id}.

#### `type GetParticipantSessionParams` (struct)

```go
type GetParticipantSessionParams struct {
	// Name: Required. Full resource name of the participant session to retrieve. Format:...
	Name string `json:"name"`
}
```

GetParticipantSessionParams holds input parameters for [Client.GetParticipantSession] (GOOGLEMEET_GET_PARTICIPANT_SESSION).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Required. Full resource name of the participant session to retrieve. Format:...

#### `type GetRecordingParams` (struct)

```go
type GetRecordingParams struct {
	// Name: Required. Resource name of the recording: conferenceRecords/{record}/recordings/{id}.
	Name string `json:"name"`
}
```

GetRecordingParams holds input parameters for [Client.GetRecording] (GOOGLEMEET_GET_RECORDING).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Required. Resource name of the recording: conferenceRecords/{record}/recordings/{id}.

#### `type GetRecordingsByConferenceParams` (struct)

```go
type GetRecordingsByConferenceParams struct {
	// ConferenceRecordID: Unique identifier for the conference record.
	ConferenceRecordID string `json:"conference_record_id"`
}
```

GetRecordingsByConferenceParams holds input parameters for [Client.GetRecordingsByConference] (GOOGLEMEET_GET_RECORDINGS_BY_CONFERENCE_RECORD_ID).

**Campos:**

- `ConferenceRecordID` (`string`) — tag ``json:"conference_record_id"``: ConferenceRecordID: Unique identifier for the conference record.

#### `type GetSmartNoteParams` (struct)

```go
type GetSmartNoteParams struct {
	// Name: Required. Resource name of the smart note: conferenceRecords/{record}/smartNotes/{note}.
	Name string `json:"name"`
}
```

GetSmartNoteParams holds input parameters for [Client.GetSmartNote] (GOOGLEMEET_GET_SMART_NOTE).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Required. Resource name of the smart note: conferenceRecords/{record}/smartNotes/{note}.

#### `type GetSpaceParams` (struct)

```go
type GetSpaceParams struct {
	// SpaceName: The unique identifier (space ID) for the Google Meet space.
	SpaceName string `json:"space_name"`
}
```

GetSpaceParams holds input parameters for [Client.GetSpace] (GOOGLEMEET_GET_MEET).

**Campos:**

- `SpaceName` (`string`) — tag ``json:"space_name"``: SpaceName: The unique identifier (space ID) for the Google Meet space.

#### `type GetTranscriptEntryParams` (struct)

```go
type GetTranscriptEntryParams struct {
	// Name: Required. Full resource name of the transcript entry. Format:...
	Name string `json:"name"`
}
```

GetTranscriptEntryParams holds input parameters for [Client.GetTranscriptEntry] (GOOGLEMEET_GET_TRANSCRIPT_ENTRY).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Required. Full resource name of the transcript entry. Format:...

#### `type GetTranscriptParams` (struct)

```go
type GetTranscriptParams struct {
	// Name: Required. Resource name of the transcript. Format: 'conferenceRecords/{conferenceRecord}/transcripts/{transcript}'. You can obtain this...
	Name string `json:"name"`
}
```

GetTranscriptParams holds input parameters for [Client.GetTranscript] (GOOGLEMEET_GET_TRANSCRIPT).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Required. Resource name of the transcript. Format: 'conferenceRecords/{conferenceRecord}/transcripts/{transcript}'. You can obtain this...

#### `type LatestConferenceRequest` (struct)

```go
type LatestConferenceRequest struct {
	// SpaceName filters by space resource name ("spaces/{id}") or raw space ID.
	SpaceName string
	// MeetingCode filters by meeting code (for example, "abc-defg-hij").
	MeetingCode string
	// Filter is a raw EBNF filter expression. Cannot be combined with SpaceName
	// or MeetingCode.
	Filter string
	// PageSize optionally limits the number of conference records fetched.
	PageSize int64
}
```

LatestConferenceRequest configures [Client.LatestConference].

**Campos:**

- `SpaceName` (`string`): SpaceName filters by space resource name ("spaces/{id}") or raw space ID.
- `MeetingCode` (`string`): MeetingCode filters by meeting code (for example, "abc-defg-hij").
- `Filter` (`string`): Filter is a raw EBNF filter expression. Cannot be combined with SpaceName
- `PageSize` (`int64`): PageSize optionally limits the number of conference records fetched.

#### `type ListConferenceRecordsParams` (struct)

```go
type ListConferenceRecordsParams struct {
	// Filter: Optional. User specified filtering condition in EBNF format. Filterable fields: `space.meeting_code`, `space.name`, `start_time`,...
	Filter string `json:"filter,omitzero"`
	// PageSize: Maximum number of conference records to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Page token returned from previous List Call.
	PageToken string `json:"page_token,omitzero"`
}
```

ListConferenceRecordsParams holds input parameters for [Client.ListConferenceRecords] (GOOGLEMEET_LIST_CONFERENCE_RECORDS).

**Campos:**

- `Filter` (`string`) — tag ``json:"filter,omitzero"``: Filter: Optional. User specified filtering condition in EBNF format. Filterable fields: `space.meeting_code`, `space.name`, `start_time`,...
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Maximum number of conference records to return.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Page token returned from previous List Call.

#### `type ListMembersParams` (struct)

```go
type ListMembersParams struct {
	// Fields: Optional system partial-response field selector.
	Fields string `json:"fields,omitzero"`
	// Parent: Required. Space to list configured members for. Format: spaces/{space}.
	Parent string `json:"parent"`
	// PageSize: Maximum number of members to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Page token returned from a previous list call.
	PageToken string `json:"page_token,omitzero"`
}
```

ListMembersParams holds input parameters for [Client.ListMembers] (GOOGLEMEET_LIST_MEMBERS).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional system partial-response field selector.
- `Parent` (`string`) — tag ``json:"parent"``: Parent: Required. Space to list configured members for. Format: spaces/{space}.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Maximum number of members to return.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Page token returned from a previous list call.

#### `type ListParticipantSessionsParams` (struct)

```go
type ListParticipantSessionsParams struct {
	// Filter: Optional. User-specified filtering condition in EBNF format. Filterable fields include `start_time` and `end_time`. Time values must use...
	Filter string `json:"filter,omitzero"`
	// PageSize: Optional. Maximum number of participant sessions to return. The service might return fewer than this value. If unspecified, at most 100...
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Optional. Page token returned from a previous list call, used to retrieve the next page of results. Iterate using successive...
	PageToken string `json:"page_token,omitzero"`
	// ParticipantID: Required. The unique identifier of the participant within the conference. Example: 'xyz-456'.
	ParticipantID string `json:"participant_id"`
	// ConferenceRecordID: Required. The unique identifier of the conference record. Example: 'abc-123-def'.
	ConferenceRecordID string `json:"conference_record_id"`
}
```

ListParticipantSessionsParams holds input parameters for [Client.ListParticipantSessions] (GOOGLEMEET_LIST_PARTICIPANT_SESSIONS).

**Campos:**

- `Filter` (`string`) — tag ``json:"filter,omitzero"``: Filter: Optional. User-specified filtering condition in EBNF format. Filterable fields include `start_time` and `end_time`. Time values must use...
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Optional. Maximum number of participant sessions to return. The service might return fewer than this value. If unspecified, at most 100...
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Optional. Page token returned from a previous list call, used to retrieve the next page of results. Iterate using successive...
- `ParticipantID` (`string`) — tag ``json:"participant_id"``: ParticipantID: Required. The unique identifier of the participant within the conference. Example: 'xyz-456'.
- `ConferenceRecordID` (`string`) — tag ``json:"conference_record_id"``: ConferenceRecordID: Required. The unique identifier of the conference record. Example: 'abc-123-def'.

#### `type ListParticipantsParams` (struct)

```go
type ListParticipantsParams struct {
	// Filter: Optional. User-specified filtering condition in EBNF format. Filterable fields: `earliest_start_time`, `latest_end_time`. Example:...
	Filter string `json:"filter,omitzero"`
	// Parent: Required. Format: conferenceRecords/{conference_record}. The conference record ID can be obtained from the LIST_CONFERENCE_RECORDS action.
	Parent string `json:"parent"`
	// PageSize: Optional. Maximum number of participants to return. The service might return fewer than this value. If unspecified, at most 100...
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Optional. Page token returned from a previous list call, used to retrieve the next page of results.
	PageToken string `json:"page_token,omitzero"`
}
```

ListParticipantsParams holds input parameters for [Client.ListParticipants] (GOOGLEMEET_LIST_PARTICIPANTS).

**Campos:**

- `Filter` (`string`) — tag ``json:"filter,omitzero"``: Filter: Optional. User-specified filtering condition in EBNF format. Filterable fields: `earliest_start_time`, `latest_end_time`. Example:...
- `Parent` (`string`) — tag ``json:"parent"``: Parent: Required. Format: conferenceRecords/{conference_record}. The conference record ID can be obtained from the LIST_CONFERENCE_RECORDS action.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Optional. Maximum number of participants to return. The service might return fewer than this value. If unspecified, at most 100...
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Optional. Page token returned from a previous list call, used to retrieve the next page of results.

#### `type ListRecordingsParams` (struct)

```go
type ListRecordingsParams struct {
	// Parent: Required. The conference record to list recordings for. Format: conferenceRecords/{conference_record}.
	Parent string `json:"parent"`
	// PageSize: Maximum number of recordings to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Page token returned from a previous list call.
	PageToken string `json:"page_token,omitzero"`
}
```

ListRecordingsParams holds input parameters for [Client.ListRecordings] (GOOGLEMEET_LIST_RECORDINGS).

**Campos:**

- `Parent` (`string`) — tag ``json:"parent"``: Parent: Required. The conference record to list recordings for. Format: conferenceRecords/{conference_record}.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Maximum number of recordings to return.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Page token returned from a previous list call.

#### `type ListSmartNotesParams` (struct)

```go
type ListSmartNotesParams struct {
	// Parent: Required. Conference record to list smart notes for. Format: conferenceRecords/{conference_record}.
	Parent string `json:"parent"`
	// PageSize: Maximum number of smart notes to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Page token returned from a previous list call.
	PageToken string `json:"page_token,omitzero"`
}
```

ListSmartNotesParams holds input parameters for [Client.ListSmartNotes] (GOOGLEMEET_LIST_SMART_NOTES).

**Campos:**

- `Parent` (`string`) — tag ``json:"parent"``: Parent: Required. Conference record to list smart notes for. Format: conferenceRecords/{conference_record}.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Maximum number of smart notes to return.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Page token returned from a previous list call.

#### `type ListTranscriptEntriesParams` (struct)

```go
type ListTranscriptEntriesParams struct {
	// PageSize: Maximum number of transcript entries to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Page token returned from a previous list call, used to retrieve the next page of results.
	PageToken string `json:"page_token,omitzero"`
	// TranscriptID: The unique identifier of the transcript within the conference record.
	TranscriptID string `json:"transcript_id"`
	// ConferenceRecordID: The unique identifier of the conference record.
	ConferenceRecordID string `json:"conference_record_id"`
}
```

ListTranscriptEntriesParams holds input parameters for [Client.ListTranscriptEntries] (GOOGLEMEET_LIST_TRANSCRIPT_ENTRIES).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Maximum number of transcript entries to return.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Page token returned from a previous list call, used to retrieve the next page of results.
- `TranscriptID` (`string`) — tag ``json:"transcript_id"``: TranscriptID: The unique identifier of the transcript within the conference record.
- `ConferenceRecordID` (`string`) — tag ``json:"conference_record_id"``: ConferenceRecordID: The unique identifier of the conference record.

#### `type ListTranscriptsParams` (struct)

```go
type ListTranscriptsParams struct {
	// PageSize: Maximum number of transcripts to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Page token returned from a previous list call, used to retrieve the next page of results.
	PageToken string `json:"page_token,omitzero"`
	// ConferenceRecordID: Unique identifier of the conference record.
	ConferenceRecordID string `json:"conference_record_id"`
}
```

ListTranscriptsParams holds input parameters for [Client.ListTranscripts] (GOOGLEMEET_GET_TRANSCRIPTS_BY_CONFERENCE_RECORD_ID).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Maximum number of transcripts to return.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Page token returned from a previous list call, used to retrieve the next page of results.
- `ConferenceRecordID` (`string`) — tag ``json:"conference_record_id"``: ConferenceRecordID: Unique identifier of the conference record.

#### `type MemberSummary` (struct)

```go
type MemberSummary struct {
	// Name is the member resource name (spaces/{space}/members/{member}).
	Name string
	// Email is the member email address.
	Email string
	// Role is the assigned meeting role (for example, "COHOST").
	Role string
}
```

MemberSummary describes a configured Google Meet space member.

**Campos:**

- `Name` (`string`): Name is the member resource name (spaces/{space}/members/{member}).
- `Email` (`string`): Email is the member email address.
- `Role` (`string`): Role is the assigned meeting role (for example, "COHOST").

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a Google Meet [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every Google Meet tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every Google Meet
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio Google Meet toolkit version
(default [DefaultVersion]).

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Google Meet tool slug.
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

ProviderError represents a failure that originated in the Google Meet API
while executing a Composio Google Meet tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream provider fields such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Google Meet tool slug.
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

#### `type RecordingSummary` (struct)

```go
type RecordingSummary struct {
	// Name is the recording resource name.
	Name string
	// ID is the raw recording identifier.
	ID string
	// State is the recording generation state (for example, "FILE_GENERATED").
	State string
	// StartTime is when recording started.
	StartTime time.Time
	// EndTime is when recording ended.
	EndTime time.Time
	// DriveFileID is the Google Drive file ID of the MP4 recording when available.
	DriveFileID string
	// ExportURI is the Google Drive link to the recording when available.
	ExportURI string
}
```

RecordingSummary describes a single Google Meet recording stored in Drive.

**Campos:**

- `Name` (`string`): Name is the recording resource name.
- `ID` (`string`): ID is the raw recording identifier.
- `State` (`string`): State is the recording generation state (for example, "FILE_GENERATED").
- `StartTime` (`time.Time`): StartTime is when recording started.
- `EndTime` (`time.Time`): EndTime is when recording ended.
- `DriveFileID` (`string`): DriveFileID is the Google Drive file ID of the MP4 recording when available.
- `ExportURI` (`string`): ExportURI is the Google Drive link to the recording when available.

#### `type RecordingsRequest` (struct)

```go
type RecordingsRequest struct {
	// ConferenceRecordID is the conference record ID or resource name
	// ("conferenceRecords/{id}"). Required.
	ConferenceRecordID string
	// MaxPages caps the number of pages fetched (default 50).
	MaxPages int
	// PageSize optionally sets the requested page size per list call.
	PageSize int64
}
```

RecordingsRequest configures [Client.ConferenceRecordings].

**Campos:**

- `ConferenceRecordID` (`string`): ConferenceRecordID is the conference record ID or resource name
- `MaxPages` (`int`): MaxPages caps the number of pages fetched (default 50).
- `PageSize` (`int64`): PageSize optionally sets the requested page size per list call.

#### `type RecordingsResult` (struct)

```go
type RecordingsResult struct {
	// ConferenceRecordID is the normalized conference record ID.
	ConferenceRecordID string
	// Recordings lists all fetched recording summaries.
	Recordings []RecordingSummary
	// PagesRead is the number of pages fetched.
	PagesRead int
	// Truncated reports whether pagination stopped because MaxPages was reached
	// while more pages remained available.
	Truncated bool
	// LogIDs collects the Composio execution log IDs of all calls made.
	LogIDs []string
	// Raw holds the raw JSON payload returned by the last tool execution.
	Raw json.RawMessage
	// Raws collects the raw JSON payload returned by every tool execution in order.
	Raws []json.RawMessage
}
```

RecordingsResult holds the recordings returned by
[Client.ConferenceRecordings].

**Campos:**

- `ConferenceRecordID` (`string`): ConferenceRecordID is the normalized conference record ID.
- `Recordings` (`[]RecordingSummary`): Recordings lists all fetched recording summaries.
- `PagesRead` (`int`): PagesRead is the number of pages fetched.
- `Truncated` (`bool`): Truncated reports whether pagination stopped because MaxPages was reached
- `LogIDs` (`[]string`): LogIDs collects the Composio execution log IDs of all calls made.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload returned by the last tool execution.
- `Raws` (`[]json.RawMessage`): Raws collects the raw JSON payload returned by every tool execution in order.

#### `type RoomResult` (struct)

```go
type RoomResult struct {
	// Name is the space resource name (spaces/{space}).
	Name string
	// SpaceID is the raw space identifier without the "spaces/" prefix.
	SpaceID string
	// MeetingURI is the joinable Google Meet URL.
	MeetingURI string
	// MeetingCode is the human-readable meeting code (for example, "abc-defg-hij").
	MeetingCode string
	// AccessType is the space access type returned by Google Meet when present.
	AccessType string
	// CoHostsAdded lists the co-host members added after space creation.
	CoHostsAdded []MemberSummary
	// CoHostRaws collects the raw JSON payload returned by each co-host
	// creation call in order.
	CoHostRaws []json.RawMessage
	// LogID is the Composio execution log ID of the space creation call.
	LogID string
	// LogIDs collects the Composio execution log IDs of all calls made.
	LogIDs []string
	// Raw holds the raw JSON payload returned by the space creation call.
	Raw json.RawMessage
	// Raws collects the raw JSON payload returned by every tool execution in order.
	Raws []json.RawMessage
}
```

RoomResult holds the created room details returned by [Client.CreateRoom].

**Campos:**

- `Name` (`string`): Name is the space resource name (spaces/{space}).
- `SpaceID` (`string`): SpaceID is the raw space identifier without the "spaces/" prefix.
- `MeetingURI` (`string`): MeetingURI is the joinable Google Meet URL.
- `MeetingCode` (`string`): MeetingCode is the human-readable meeting code (for example, "abc-defg-hij").
- `AccessType` (`string`): AccessType is the space access type returned by Google Meet when present.
- `CoHostsAdded` (`[]MemberSummary`): CoHostsAdded lists the co-host members added after space creation.
- `CoHostRaws` (`[]json.RawMessage`): CoHostRaws collects the raw JSON payload returned by each co-host
- `LogID` (`string`): LogID is the Composio execution log ID of the space creation call.
- `LogIDs` (`[]string`): LogIDs collects the Composio execution log IDs of all calls made.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload returned by the space creation call.
- `Raws` (`[]json.RawMessage`): Raws collects the raw JSON payload returned by every tool execution in order.

#### `type SessionInterval` (struct)

```go
type SessionInterval struct {
	// Name is the participant session resource name when available.
	Name string
	// StartTime is when the session started.
	StartTime time.Time
	// EndTime is when the session ended (zero when still ongoing; set to the
	// conference end time when EndEstimated is true).
	EndTime time.Time
	// Ongoing reports whether the session has no recorded end time and the
	// conference itself has not ended.
	Ongoing bool
	// EndEstimated reports whether EndTime was estimated from the conference
	// record's end time because the session had no recorded leave time.
	EndEstimated bool
}
```

SessionInterval represents a single participant join/leave session.

**Campos:**

- `Name` (`string`): Name is the participant session resource name when available.
- `StartTime` (`time.Time`): StartTime is when the session started.
- `EndTime` (`time.Time`): EndTime is when the session ended (zero when still ongoing; set to the
- `Ongoing` (`bool`): Ongoing reports whether the session has no recorded end time and the
- `EndEstimated` (`bool`): EndEstimated reports whether EndTime was estimated from the conference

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

ToolResult holds the structured output returned by a Composio Google Meet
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

#### `type TranscriptLine` (struct)

```go
type TranscriptLine struct {
	// Name is the transcript entry resource name.
	Name string
	// Participant is the participant resource name of the speaker.
	Participant string
	// SpeakerName is the resolved speaker display name when available.
	SpeakerName string
	// Text is the spoken text preserved verbatim without trimming.
	Text string
	// LanguageCode is the BCP-47 language code reported for the segment.
	LanguageCode string
	// StartTime is when the spoken segment started.
	StartTime time.Time
	// EndTime is when the spoken segment ended.
	EndTime time.Time
}
```

TranscriptLine holds a single spoken segment from a Google Meet transcript.

**Campos:**

- `Name` (`string`): Name is the transcript entry resource name.
- `Participant` (`string`): Participant is the participant resource name of the speaker.
- `SpeakerName` (`string`): SpeakerName is the resolved speaker display name when available.
- `Text` (`string`): Text is the spoken text preserved verbatim without trimming.
- `LanguageCode` (`string`): LanguageCode is the BCP-47 language code reported for the segment.
- `StartTime` (`time.Time`): StartTime is when the spoken segment started.
- `EndTime` (`time.Time`): EndTime is when the spoken segment ended.

#### `type TranscriptRequest` (struct)

```go
type TranscriptRequest struct {
	// ConferenceRecordID is the conference record ID or resource name
	// ("conferenceRecords/{id}"). Required.
	ConferenceRecordID string
	// TranscriptID optionally selects a specific transcript. When empty,
	// FullTranscript lists transcripts for the conference and picks the latest.
	TranscriptID string
	// MaxPages caps the number of pages fetched (default 100).
	MaxPages int
	// PageSize optionally sets the requested page size per list call.
	PageSize int64
	// ResolveSpeakers optionally fetches conference participants to populate
	// SpeakerName on each [TranscriptLine].
	ResolveSpeakers bool
}
```

TranscriptRequest configures [Client.FullTranscript].

**Campos:**

- `ConferenceRecordID` (`string`): ConferenceRecordID is the conference record ID or resource name
- `TranscriptID` (`string`): TranscriptID optionally selects a specific transcript. When empty,
- `MaxPages` (`int`): MaxPages caps the number of pages fetched (default 100).
- `PageSize` (`int64`): PageSize optionally sets the requested page size per list call.
- `ResolveSpeakers` (`bool`): ResolveSpeakers optionally fetches conference participants to populate

#### `type TranscriptResult` (struct)

```go
type TranscriptResult struct {
	// ConferenceRecordID is the normalized conference record ID.
	ConferenceRecordID string
	// TranscriptID is the normalized transcript ID.
	TranscriptID string
	// State is the transcript generation state (for example, "FILE_GENERATED").
	State string
	// DocsDocumentID is the Google Docs document ID when exported.
	DocsDocumentID string
	// ExportURI is the Google Docs export URL when available.
	ExportURI string
	// Entries lists all spoken segments sorted chronologically by StartTime.
	Entries []TranscriptLine
	// PagesRead is the number of transcript entry pages fetched.
	PagesRead int
	// Truncated reports whether pagination stopped because MaxPages was reached
	// while more pages remained available.
	Truncated bool
	// LogIDs collects the Composio execution log IDs of all calls made.
	LogIDs []string
	// Raw holds the raw JSON payload returned by the last tool execution.
	Raw json.RawMessage
	// Raws collects the raw JSON payload returned by every tool execution in order.
	Raws []json.RawMessage
}
```

TranscriptResult holds the complete ordered transcript returned by
[Client.FullTranscript].

**Campos:**

- `ConferenceRecordID` (`string`): ConferenceRecordID is the normalized conference record ID.
- `TranscriptID` (`string`): TranscriptID is the normalized transcript ID.
- `State` (`string`): State is the transcript generation state (for example, "FILE_GENERATED").
- `DocsDocumentID` (`string`): DocsDocumentID is the Google Docs document ID when exported.
- `ExportURI` (`string`): ExportURI is the Google Docs export URL when available.
- `Entries` (`[]TranscriptLine`): Entries lists all spoken segments sorted chronologically by StartTime.
- `PagesRead` (`int`): PagesRead is the number of transcript entry pages fetched.
- `Truncated` (`bool`): Truncated reports whether pagination stopped because MaxPages was reached
- `LogIDs` (`[]string`): LogIDs collects the Composio execution log IDs of all calls made.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload returned by the last tool execution.
- `Raws` (`[]json.RawMessage`): Raws collects the raw JSON payload returned by every tool execution in order.

#### `type UpdateMemberParams` (struct)

```go
type UpdateMemberParams struct {
	// Name: Required. Member resource name: spaces/{space}/members/{member}. Used as both the path and the Member body identifier.
	Name string `json:"name"`
	// Role: Meeting role: COHOST assigns co-host privileges; ROLE_UNSPECIFIED leaves the contributor/viewer role to the meeting configuration.
	Role string `json:"role,omitzero"`
	// Email: Email for the member.
	Email string `json:"email,omitzero"`
	// UpdateMask: Comma-separated Member fields to update, for example 'role' or 'email,role'.
	UpdateMask string `json:"update_mask,omitzero"`
}
```

UpdateMemberParams holds input parameters for [Client.UpdateMember] (GOOGLEMEET_UPDATE_MEMBER).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Required. Member resource name: spaces/{space}/members/{member}. Used as both the path and the Member body identifier.
- `Role` (`string`) — tag ``json:"role,omitzero"``: Role: Meeting role: COHOST assigns co-host privileges; ROLE_UNSPECIFIED leaves the contributor/viewer role to the meeting configuration.
- `Email` (`string`) — tag ``json:"email,omitzero"``: Email: Email for the member.
- `UpdateMask` (`string`) — tag ``json:"update_mask,omitzero"``: UpdateMask: Comma-separated Member fields to update, for example 'role' or 'email,role'.

#### `type UpdateSpaceParams` (struct)

```go
type UpdateSpaceParams struct {
	// Name: REQUIRED. The unique identifier of the Google Meet space to update. Format: 'spaces/{space}' where {space} is the space ID.
	Name string `json:"name"`
	// Config: Configuration settings to update for the meeting space.
	Config json.RawMessage `json:"config,omitzero"`
	// UpdateMask: Field mask specifying which fields to update.
	UpdateMask string `json:"updateMask,omitzero"`
}
```

UpdateSpaceParams holds input parameters for [Client.UpdateSpace] (GOOGLEMEET_UPDATE_SPACE).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: REQUIRED. The unique identifier of the Google Meet space to update. Format: 'spaces/{space}' where {space} is the space ID.
- `Config` (`json.RawMessage`) — tag ``json:"config,omitzero"``: Config: Configuration settings to update for the meeting space.
- `UpdateMask` (`string`) — tag ``json:"updateMask,omitzero"``: UpdateMask: Field mask specifying which fields to update.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-meet/examples/attendance_report"
```

Command attendance_report builds a conference attendance sheet with merged
presence duration per participant, marking active sessions as ongoing.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-meet/examples/create_room"
```

Command create_room creates a moderated Google Meet space with automatic
recording and optional co-hosts. Requires COMPOSIO_CONFIRM_WRITE=yes.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-meet/examples/smart_notes"
```

Command smart_notes lists Gemini Smart Notes metadata for the latest Google
Meet conference so client meetings can be cataloged with their Docs links.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-meet/examples/transcript_minutes"
```

Command transcript_minutes reads the latest Google Meet conference and prints
its chronological transcript with resolved speaker names.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-meet/examples/weekly_recordings"
```

Command weekly_recordings lists Google Meet conferences from the last 7 days
and prints the Google Drive file IDs for every available recording.

