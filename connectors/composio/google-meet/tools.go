package meet

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Google Meet toolkit.
const (
	// SlugBatchUpdateMembers is the Composio tool slug for Batch Update Google Meet Members.
	SlugBatchUpdateMembers = "GOOGLEMEET_BATCH_UPDATE_MEMBERS"
	// SlugCreateMember is the Composio tool slug for Create Member.
	SlugCreateMember = "GOOGLEMEET_CREATE_MEMBER"
	// SlugCreateSpace is the Composio tool slug for Create Google Meet Space.
	SlugCreateSpace = "GOOGLEMEET_CREATE_MEET"
	// SlugDeleteMember is the Composio tool slug for Delete Google Meet Space Member.
	SlugDeleteMember = "GOOGLEMEET_DELETE_MEMBER"
	// SlugEndActiveConference is the Composio tool slug for End active conference.
	SlugEndActiveConference = "GOOGLEMEET_END_ACTIVE_CONFERENCE"
	// SlugGetConferenceRecord is the Composio tool slug for Get conference record by name.
	SlugGetConferenceRecord = "GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME"
	// SlugGetMember is the Composio tool slug for Get Member.
	SlugGetMember = "GOOGLEMEET_GET_MEMBER"
	// SlugGetParticipant is the Composio tool slug for Get Participant.
	SlugGetParticipant = "GOOGLEMEET_GET_PARTICIPANT"
	// SlugGetParticipantSession is the Composio tool slug for Get Participant Details.
	SlugGetParticipantSession = "GOOGLEMEET_GET_PARTICIPANT_SESSION"
	// SlugGetRecording is the Composio tool slug for Get Recording.
	SlugGetRecording = "GOOGLEMEET_GET_RECORDING"
	// SlugGetRecordingsByConference is the Composio tool slug for Get recordings by conference record ID.
	SlugGetRecordingsByConference = "GOOGLEMEET_GET_RECORDINGS_BY_CONFERENCE_RECORD_ID"
	// SlugGetSmartNote is the Composio tool slug for Get Smart Note.
	SlugGetSmartNote = "GOOGLEMEET_GET_SMART_NOTE"
	// SlugGetSpace is the Composio tool slug for Get Meet details.
	SlugGetSpace = "GOOGLEMEET_GET_MEET"
	// SlugGetTranscript is the Composio tool slug for Get Transcript.
	SlugGetTranscript = "GOOGLEMEET_GET_TRANSCRIPT"
	// SlugGetTranscriptEntry is the Composio tool slug for Get Transcript Entry.
	SlugGetTranscriptEntry = "GOOGLEMEET_GET_TRANSCRIPT_ENTRY"
	// SlugListConferenceRecords is the Composio tool slug for List Conference Records.
	SlugListConferenceRecords = "GOOGLEMEET_LIST_CONFERENCE_RECORDS"
	// SlugListMembers is the Composio tool slug for List Members.
	SlugListMembers = "GOOGLEMEET_LIST_MEMBERS"
	// SlugListParticipantSessions is the Composio tool slug for List Participant Sessions.
	SlugListParticipantSessions = "GOOGLEMEET_LIST_PARTICIPANT_SESSIONS"
	// SlugListParticipants is the Composio tool slug for List Participants.
	SlugListParticipants = "GOOGLEMEET_LIST_PARTICIPANTS"
	// SlugListRecordings is the Composio tool slug for List Recordings.
	SlugListRecordings = "GOOGLEMEET_LIST_RECORDINGS"
	// SlugListSmartNotes is the Composio tool slug for List Smart Notes.
	SlugListSmartNotes = "GOOGLEMEET_LIST_SMART_NOTES"
	// SlugListTranscriptEntries is the Composio tool slug for List Transcript Entries.
	SlugListTranscriptEntries = "GOOGLEMEET_LIST_TRANSCRIPT_ENTRIES"
	// SlugListTranscripts is the Composio tool slug for Get transcripts by conference record ID.
	SlugListTranscripts = "GOOGLEMEET_GET_TRANSCRIPTS_BY_CONFERENCE_RECORD_ID"
	// SlugUpdateMember is the Composio tool slug for Update Google Meet Member.
	SlugUpdateMember = "GOOGLEMEET_UPDATE_MEMBER"
	// SlugUpdateSpace is the Composio tool slug for Update Google Meet Space.
	SlugUpdateSpace = "GOOGLEMEET_UPDATE_SPACE"
)

// BatchUpdateMembersParams holds input parameters for [Client.BatchUpdateMembers] (GOOGLEMEET_BATCH_UPDATE_MEMBERS).
type BatchUpdateMembersParams struct {
	// Parent: Required. Shared parent of all members: spaces/{space}.
	Parent string `json:"parent"`
	// Requests: Required. Between 1 and 500 member updates in the same space.
	Requests []json.RawMessage `json:"requests"`
	// UpdateMask: Optional. Member fields to update for every child request, such as 'role' or 'email,role'. With no top-level or child mask, all fields...
	UpdateMask string `json:"updateMask,omitzero"`
}

// BatchUpdateMembers executes GOOGLEMEET_BATCH_UPDATE_MEMBERS (Batch Update Google Meet Members).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) BatchUpdateMembers(ctx context.Context, in BatchUpdateMembersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Parent) == "" {
		return ToolResult{}, nil, errors.New("meet: parent is required")
	}
	if len(in.Requests) == 0 {
		return ToolResult{}, nil, errors.New("meet: requests is required")
	}
	return c.execute(ctx, SlugBatchUpdateMembers, in)
}

// CreateMemberParams holds input parameters for [Client.CreateMember] (GOOGLEMEET_CREATE_MEMBER).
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

// CreateMember executes GOOGLEMEET_CREATE_MEMBER (Create Member).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateMember(ctx context.Context, in CreateMemberParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Email) == "" {
		return ToolResult{}, nil, errors.New("meet: email is required")
	}
	if strings.TrimSpace(in.Parent) == "" {
		return ToolResult{}, nil, errors.New("meet: parent is required")
	}
	return c.execute(ctx, SlugCreateMember, in)
}

// CreateSpaceParams holds input parameters for [Client.CreateSpace] (GOOGLEMEET_CREATE_MEET).
type CreateSpaceParams struct {
	// Config: Optional configuration for the meeting space.
	Config json.RawMessage `json:"config,omitzero"`
}

// CreateSpace executes GOOGLEMEET_CREATE_MEET (Create Google Meet Space).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateSpace(ctx context.Context, in CreateSpaceParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateSpace, in)
}

// DeleteMemberParams holds input parameters for [Client.DeleteMember] (GOOGLEMEET_DELETE_MEMBER).
type DeleteMemberParams struct {
	// Name: Required. Full resource name of the member whose previously assigned space roles should be deleted. Format:...
	Name string `json:"name"`
}

// DeleteMember executes GOOGLEMEET_DELETE_MEMBER (Delete Google Meet Space Member).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteMember(ctx context.Context, in DeleteMemberParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("meet: name is required")
	}
	return c.execute(ctx, SlugDeleteMember, in)
}

// EndActiveConferenceParams holds input parameters for [Client.EndActiveConference] (GOOGLEMEET_END_ACTIVE_CONFERENCE).
type EndActiveConferenceParams struct {
	// SpaceName: REQUIRED. Resource name of the space in the format 'spaces/{space}' where {space} is a unique, case-sensitive server-generated ID....
	SpaceName string `json:"space_name"`
}

// EndActiveConference executes GOOGLEMEET_END_ACTIVE_CONFERENCE (End active conference).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) EndActiveConference(ctx context.Context, in EndActiveConferenceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpaceName) == "" {
		return ToolResult{}, nil, errors.New("meet: space_name is required")
	}
	return c.execute(ctx, SlugEndActiveConference, in)
}

// GetConferenceRecordParams holds input parameters for [Client.GetConferenceRecord] (GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME).
type GetConferenceRecordParams struct {
	// Name: Required. Resource name of the conference record. Format: 'conferenceRecords/{conference_record}' where {conference_record} is a unique...
	Name string `json:"name"`
}

// GetConferenceRecord executes GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME (Get conference record by name).
func (c *Client) GetConferenceRecord(ctx context.Context, in GetConferenceRecordParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("meet: name is required")
	}
	return c.execute(ctx, SlugGetConferenceRecord, in)
}

// GetMemberParams holds input parameters for [Client.GetMember] (GOOGLEMEET_GET_MEMBER).
type GetMemberParams struct {
	// Name: Required. Resource name of the member: spaces/{space}/members/{member}.
	Name string `json:"name"`
	// Fields: Optional partial-response field selector.
	Fields string `json:"fields,omitzero"`
}

// GetMember executes GOOGLEMEET_GET_MEMBER (Get Member).
func (c *Client) GetMember(ctx context.Context, in GetMemberParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("meet: name is required")
	}
	return c.execute(ctx, SlugGetMember, in)
}

// GetParticipantParams holds input parameters for [Client.GetParticipant] (GOOGLEMEET_GET_PARTICIPANT).
type GetParticipantParams struct {
	// Name: Required. Participant resource name: conferenceRecords/{record}/participants/{id}.
	Name string `json:"name"`
}

// GetParticipant executes GOOGLEMEET_GET_PARTICIPANT (Get Participant).
func (c *Client) GetParticipant(ctx context.Context, in GetParticipantParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("meet: name is required")
	}
	return c.execute(ctx, SlugGetParticipant, in)
}

// GetParticipantSessionParams holds input parameters for [Client.GetParticipantSession] (GOOGLEMEET_GET_PARTICIPANT_SESSION).
type GetParticipantSessionParams struct {
	// Name: Required. Full resource name of the participant session to retrieve. Format:...
	Name string `json:"name"`
}

// GetParticipantSession executes GOOGLEMEET_GET_PARTICIPANT_SESSION (Get Participant Details).
func (c *Client) GetParticipantSession(ctx context.Context, in GetParticipantSessionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("meet: name is required")
	}
	return c.execute(ctx, SlugGetParticipantSession, in)
}

// GetRecordingParams holds input parameters for [Client.GetRecording] (GOOGLEMEET_GET_RECORDING).
type GetRecordingParams struct {
	// Name: Required. Resource name of the recording: conferenceRecords/{record}/recordings/{id}.
	Name string `json:"name"`
}

// GetRecording executes GOOGLEMEET_GET_RECORDING (Get Recording).
func (c *Client) GetRecording(ctx context.Context, in GetRecordingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("meet: name is required")
	}
	return c.execute(ctx, SlugGetRecording, in)
}

// GetRecordingsByConferenceParams holds input parameters for [Client.GetRecordingsByConference] (GOOGLEMEET_GET_RECORDINGS_BY_CONFERENCE_RECORD_ID).
type GetRecordingsByConferenceParams struct {
	// ConferenceRecordID: Unique identifier for the conference record.
	ConferenceRecordID string `json:"conference_record_id"`
}

// GetRecordingsByConference executes GOOGLEMEET_GET_RECORDINGS_BY_CONFERENCE_RECORD_ID (Get recordings by conference record ID).
func (c *Client) GetRecordingsByConference(ctx context.Context, in GetRecordingsByConferenceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ConferenceRecordID) == "" {
		return ToolResult{}, nil, errors.New("meet: conference_record_id is required")
	}
	return c.execute(ctx, SlugGetRecordingsByConference, in)
}

// GetSmartNoteParams holds input parameters for [Client.GetSmartNote] (GOOGLEMEET_GET_SMART_NOTE).
type GetSmartNoteParams struct {
	// Name: Required. Resource name of the smart note: conferenceRecords/{record}/smartNotes/{note}.
	Name string `json:"name"`
}

// GetSmartNote executes GOOGLEMEET_GET_SMART_NOTE (Get Smart Note).
func (c *Client) GetSmartNote(ctx context.Context, in GetSmartNoteParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("meet: name is required")
	}
	return c.execute(ctx, SlugGetSmartNote, in)
}

// GetSpaceParams holds input parameters for [Client.GetSpace] (GOOGLEMEET_GET_MEET).
type GetSpaceParams struct {
	// SpaceName: The unique identifier (space ID) for the Google Meet space.
	SpaceName string `json:"space_name"`
}

// GetSpace executes GOOGLEMEET_GET_MEET (Get Meet details).
func (c *Client) GetSpace(ctx context.Context, in GetSpaceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpaceName) == "" {
		return ToolResult{}, nil, errors.New("meet: space_name is required")
	}
	return c.execute(ctx, SlugGetSpace, in)
}

// GetTranscriptParams holds input parameters for [Client.GetTranscript] (GOOGLEMEET_GET_TRANSCRIPT).
type GetTranscriptParams struct {
	// Name: Required. Resource name of the transcript. Format: 'conferenceRecords/{conferenceRecord}/transcripts/{transcript}'. You can obtain this...
	Name string `json:"name"`
}

// GetTranscript executes GOOGLEMEET_GET_TRANSCRIPT (Get Transcript).
func (c *Client) GetTranscript(ctx context.Context, in GetTranscriptParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("meet: name is required")
	}
	return c.execute(ctx, SlugGetTranscript, in)
}

// GetTranscriptEntryParams holds input parameters for [Client.GetTranscriptEntry] (GOOGLEMEET_GET_TRANSCRIPT_ENTRY).
type GetTranscriptEntryParams struct {
	// Name: Required. Full resource name of the transcript entry. Format:...
	Name string `json:"name"`
}

// GetTranscriptEntry executes GOOGLEMEET_GET_TRANSCRIPT_ENTRY (Get Transcript Entry).
func (c *Client) GetTranscriptEntry(ctx context.Context, in GetTranscriptEntryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("meet: name is required")
	}
	return c.execute(ctx, SlugGetTranscriptEntry, in)
}

// ListConferenceRecordsParams holds input parameters for [Client.ListConferenceRecords] (GOOGLEMEET_LIST_CONFERENCE_RECORDS).
type ListConferenceRecordsParams struct {
	// Filter: Optional. User specified filtering condition in EBNF format. Filterable fields: `space.meeting_code`, `space.name`, `start_time`,...
	Filter string `json:"filter,omitzero"`
	// PageSize: Maximum number of conference records to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Page token returned from previous List Call.
	PageToken string `json:"page_token,omitzero"`
}

// ListConferenceRecords executes GOOGLEMEET_LIST_CONFERENCE_RECORDS (List Conference Records).
func (c *Client) ListConferenceRecords(ctx context.Context, in ListConferenceRecordsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListConferenceRecords, in)
}

// ListMembersParams holds input parameters for [Client.ListMembers] (GOOGLEMEET_LIST_MEMBERS).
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

// ListMembers executes GOOGLEMEET_LIST_MEMBERS (List Members).
func (c *Client) ListMembers(ctx context.Context, in ListMembersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Parent) == "" {
		return ToolResult{}, nil, errors.New("meet: parent is required")
	}
	return c.execute(ctx, SlugListMembers, in)
}

// ListParticipantSessionsParams holds input parameters for [Client.ListParticipantSessions] (GOOGLEMEET_LIST_PARTICIPANT_SESSIONS).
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

// ListParticipantSessions executes GOOGLEMEET_LIST_PARTICIPANT_SESSIONS (List Participant Sessions).
func (c *Client) ListParticipantSessions(ctx context.Context, in ListParticipantSessionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ParticipantID) == "" {
		return ToolResult{}, nil, errors.New("meet: participant_id is required")
	}
	if strings.TrimSpace(in.ConferenceRecordID) == "" {
		return ToolResult{}, nil, errors.New("meet: conference_record_id is required")
	}
	return c.execute(ctx, SlugListParticipantSessions, in)
}

// ListParticipantsParams holds input parameters for [Client.ListParticipants] (GOOGLEMEET_LIST_PARTICIPANTS).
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

// ListParticipants executes GOOGLEMEET_LIST_PARTICIPANTS (List Participants).
func (c *Client) ListParticipants(ctx context.Context, in ListParticipantsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Parent) == "" {
		return ToolResult{}, nil, errors.New("meet: parent is required")
	}
	return c.execute(ctx, SlugListParticipants, in)
}

// ListRecordingsParams holds input parameters for [Client.ListRecordings] (GOOGLEMEET_LIST_RECORDINGS).
type ListRecordingsParams struct {
	// Parent: Required. The conference record to list recordings for. Format: conferenceRecords/{conference_record}.
	Parent string `json:"parent"`
	// PageSize: Maximum number of recordings to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Page token returned from a previous list call.
	PageToken string `json:"page_token,omitzero"`
}

// ListRecordings executes GOOGLEMEET_LIST_RECORDINGS (List Recordings).
func (c *Client) ListRecordings(ctx context.Context, in ListRecordingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Parent) == "" {
		return ToolResult{}, nil, errors.New("meet: parent is required")
	}
	return c.execute(ctx, SlugListRecordings, in)
}

// ListSmartNotesParams holds input parameters for [Client.ListSmartNotes] (GOOGLEMEET_LIST_SMART_NOTES).
type ListSmartNotesParams struct {
	// Parent: Required. Conference record to list smart notes for. Format: conferenceRecords/{conference_record}.
	Parent string `json:"parent"`
	// PageSize: Maximum number of smart notes to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Page token returned from a previous list call.
	PageToken string `json:"page_token,omitzero"`
}

// ListSmartNotes executes GOOGLEMEET_LIST_SMART_NOTES (List Smart Notes).
func (c *Client) ListSmartNotes(ctx context.Context, in ListSmartNotesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Parent) == "" {
		return ToolResult{}, nil, errors.New("meet: parent is required")
	}
	return c.execute(ctx, SlugListSmartNotes, in)
}

// ListTranscriptEntriesParams holds input parameters for [Client.ListTranscriptEntries] (GOOGLEMEET_LIST_TRANSCRIPT_ENTRIES).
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

// ListTranscriptEntries executes GOOGLEMEET_LIST_TRANSCRIPT_ENTRIES (List Transcript Entries).
func (c *Client) ListTranscriptEntries(ctx context.Context, in ListTranscriptEntriesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TranscriptID) == "" {
		return ToolResult{}, nil, errors.New("meet: transcript_id is required")
	}
	if strings.TrimSpace(in.ConferenceRecordID) == "" {
		return ToolResult{}, nil, errors.New("meet: conference_record_id is required")
	}
	return c.execute(ctx, SlugListTranscriptEntries, in)
}

// ListTranscriptsParams holds input parameters for [Client.ListTranscripts] (GOOGLEMEET_GET_TRANSCRIPTS_BY_CONFERENCE_RECORD_ID).
type ListTranscriptsParams struct {
	// PageSize: Maximum number of transcripts to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Page token returned from a previous list call, used to retrieve the next page of results.
	PageToken string `json:"page_token,omitzero"`
	// ConferenceRecordID: Unique identifier of the conference record.
	ConferenceRecordID string `json:"conference_record_id"`
}

// ListTranscripts executes GOOGLEMEET_GET_TRANSCRIPTS_BY_CONFERENCE_RECORD_ID (Get transcripts by conference record ID).
func (c *Client) ListTranscripts(ctx context.Context, in ListTranscriptsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ConferenceRecordID) == "" {
		return ToolResult{}, nil, errors.New("meet: conference_record_id is required")
	}
	return c.execute(ctx, SlugListTranscripts, in)
}

// UpdateMemberParams holds input parameters for [Client.UpdateMember] (GOOGLEMEET_UPDATE_MEMBER).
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

// UpdateMember executes GOOGLEMEET_UPDATE_MEMBER (Update Google Meet Member).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateMember(ctx context.Context, in UpdateMemberParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("meet: name is required")
	}
	return c.execute(ctx, SlugUpdateMember, in)
}

// UpdateSpaceParams holds input parameters for [Client.UpdateSpace] (GOOGLEMEET_UPDATE_SPACE).
type UpdateSpaceParams struct {
	// Name: REQUIRED. The unique identifier of the Google Meet space to update. Format: 'spaces/{space}' where {space} is the space ID.
	Name string `json:"name"`
	// Config: Configuration settings to update for the meeting space.
	Config json.RawMessage `json:"config,omitzero"`
	// UpdateMask: Field mask specifying which fields to update.
	UpdateMask string `json:"updateMask,omitzero"`
}

// UpdateSpace executes GOOGLEMEET_UPDATE_SPACE (Update Google Meet Space).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateSpace(ctx context.Context, in UpdateSpaceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("meet: name is required")
	}
	return c.execute(ctx, SlugUpdateSpace, in)
}
