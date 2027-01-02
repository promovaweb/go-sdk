package meetmcp

import (
	"slices"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// OperationStatus classifies whether an SDK operation is exposed as an MCP
// tool or intentionally excluded.
type OperationStatus string

const (
	// StatusExposed indicates the SDK method is exposed through an MCP tool.
	StatusExposed OperationStatus = "exposed"
	// StatusExcluded indicates the SDK method is intentionally not exposed via MCP.
	StatusExcluded OperationStatus = "excluded"
)

// CatalogEntry maps one exported *meet.Client SDK method to its MCP status.
type CatalogEntry struct {
	// SDKMethod is the qualified SDK method name (for example, "Client.GetSpace").
	SDKMethod string
	// Status is StatusExposed or StatusExcluded.
	Status OperationStatus
	// ToolName is the MCP tool name when Status is StatusExposed.
	ToolName string
	// Group is the tool group name when Status is StatusExposed.
	Group string
	// Permission is the required MCP permission level when Status is StatusExposed.
	Permission sdkmcp.Permission
	// Reason explains the classification, mandatory for StatusExcluded entries.
	Reason string
}

// OperationCatalog returns the exhaustive classification of every exported API
// and helper method with context.Context on *meet.Client.
func OperationCatalog() []CatalogEntry {
	return slices.Clone(operationCatalog)
}

// operationCatalog is the canonical table backing OperationCatalog.
var operationCatalog = []CatalogEntry{
	// Default read-only profile.
	{SDKMethod: "Client.ListConferenceRecords", Status: StatusExposed, ToolName: "meet_list_conferences", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List past and active Google Meet conference records."},
	{SDKMethod: "Client.GetConferenceRecord", Status: StatusExposed, ToolName: "meet_get_conference", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "Read one conference record with server-side ID verification."},
	{SDKMethod: "Client.GetSpace", Status: StatusExposed, ToolName: "meet_get_space", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "Read space settings, join URI, and active conference status."},
	{SDKMethod: "Client.ListParticipants", Status: StatusExposed, ToolName: "meet_list_participants", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List conference participants with masked personal identifiers in Untrusted wrappers."},
	{SDKMethod: "Client.ListParticipantSessions", Status: StatusExposed, ToolName: "meet_list_participant_sessions", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List join/leave intervals for a conference participant."},
	{SDKMethod: "Client.ListTranscripts", Status: StatusExposed, ToolName: "meet_list_transcripts", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List transcripts generated for a conference."},
	{SDKMethod: "Client.ListTranscriptEntries", Status: StatusExposed, ToolName: "meet_list_transcript_entries", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "Read transcript utterances wrapped as Untrusted external content."},
	{SDKMethod: "Client.ListRecordings", Status: StatusExposed, ToolName: "meet_list_recordings", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List conference recordings and Drive destinations."},
	{SDKMethod: "Client.ListSmartNotes", Status: StatusExposed, ToolName: "meet_list_smart_notes", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List conference Smart Notes wrapped as Untrusted external content."},

	// Isolated spaces_write group (disabled by default; requires WithSpacesWrite).
	{SDKMethod: "Client.CreateSpace", Status: StatusExposed, ToolName: "meet_create_space", Group: GroupSpacesWrite, Permission: sdkmcp.PermissionWrite, Reason: "Create a meeting space under confirmation with OPEN-access warning."},
	{SDKMethod: "Client.UpdateSpace", Status: StatusExposed, ToolName: "meet_update_space", Group: GroupSpacesWrite, Permission: sdkmcp.PermissionWrite, Reason: "Update space access, entry point, or moderation with before/after confirmation."},

	// Isolated conference_control group (disabled by default; requires WithConferenceControl).
	{SDKMethod: "Client.EndActiveConference", Status: StatusExposed, ToolName: "meet_end_active_conference", Group: GroupConferenceControl, Permission: sdkmcp.PermissionDelete, Reason: "Immediately end an active conference under destructive confirmation showing active participants."},

	// Excluded: permanent space member and co-host role management.
	{SDKMethod: "Client.CreateMember", Status: StatusExcluded, Reason: "Permanent space member and co-host role management is excluded from MCP to prevent privilege escalation."},
	{SDKMethod: "Client.UpdateMember", Status: StatusExcluded, Reason: "Permanent space member role changes are excluded from MCP to prevent privilege escalation."},
	{SDKMethod: "Client.DeleteMember", Status: StatusExcluded, Reason: "Permanent space member removal is excluded from MCP; manage co-hosts directly in Google Meet."},
	{SDKMethod: "Client.BatchUpdateMembers", Status: StatusExcluded, Reason: "Bulk space member role changes without individual confirmation are excluded from MCP."},
	{SDKMethod: "Client.GetMember", Status: StatusExcluded, Reason: "Member inspection is excluded alongside space member role management."},
	{SDKMethod: "Client.ListMembers", Status: StatusExcluded, Reason: "Member listing is excluded alongside space member role management."},

	// Excluded: redundant granular read operations already covered by list tools.
	{SDKMethod: "Client.GetParticipant", Status: StatusExcluded, Reason: "Redundant granular read already covered by meet_list_participants."},
	{SDKMethod: "Client.GetParticipantSession", Status: StatusExcluded, Reason: "Redundant granular read already covered by meet_list_participant_sessions."},
	{SDKMethod: "Client.GetRecording", Status: StatusExcluded, Reason: "Redundant granular read already covered by meet_list_recordings."},
	{SDKMethod: "Client.GetRecordingsByConference", Status: StatusExcluded, Reason: "Redundant alias of ListRecordings already covered by meet_list_recordings."},
	{SDKMethod: "Client.GetSmartNote", Status: StatusExcluded, Reason: "Redundant granular read already covered by meet_list_smart_notes."},
	{SDKMethod: "Client.GetTranscript", Status: StatusExcluded, Reason: "Redundant granular read already covered by meet_list_transcripts."},
	{SDKMethod: "Client.GetTranscriptEntry", Status: StatusExcluded, Reason: "Redundant granular read already covered by meet_list_transcript_entries."},

	// Excluded: high-level Go convenience helpers that compose base operations.
	{SDKMethod: "Client.CreateRoom", Status: StatusExcluded, Reason: "Go convenience helper composing CreateSpace; MCP exposes meet_create_space directly with confirmation."},
	{SDKMethod: "Client.LatestConference", Status: StatusExcluded, Reason: "Go convenience helper composing ListConferenceRecords; MCP exposes meet_list_conferences directly."},
	{SDKMethod: "Client.AttendanceReport", Status: StatusExcluded, Reason: "Go convenience helper paginating participants and sessions; MCP exposes meet_list_participants and meet_list_participant_sessions with explicit pagination."},
	{SDKMethod: "Client.FullTranscript", Status: StatusExcluded, Reason: "Go convenience helper paginating transcripts and entries; MCP exposes meet_list_transcripts and meet_list_transcript_entries with explicit pagination."},
	{SDKMethod: "Client.ConferenceRecordings", Status: StatusExcluded, Reason: "Go convenience helper paginating recordings; MCP exposes meet_list_recordings directly."},
	{SDKMethod: "Client.EndConference", Status: StatusExcluded, Reason: "Go convenience helper wrapping EndActiveConference; MCP exposes meet_end_active_conference with human confirmation."},
}
