package meetmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	meet "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
)

// defaultTools returns the 10 read-only tools exposed in the default profile.
func defaultTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		newListAccountsTool(reg),
		newListConferencesTool(reg),
		newGetConferenceTool(reg),
		newGetSpaceTool(reg),
		newListParticipantsTool(reg),
		newListParticipantSessionsTool(reg),
		newListTranscriptsTool(reg),
		newListTranscriptEntriesTool(reg),
		newListRecordingsTool(reg),
		newListSmartNotesTool(reg),
	}
}

// accountSummaryOutput is the secret-free account summary returned by
// meet_list_accounts.
type accountSummaryOutput struct {
	// Alias is the unique account alias for the authenticated subject.
	Alias string `json:"alias"`
	// Label is the optional human-readable description.
	Label string `json:"label,omitempty"`
}

// newListAccountsTool creates meet_list_accounts.
func newListAccountsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Description: "List the Google Meet accounts registered for the current authenticated user (without secrets).",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Meet Accounts"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties":           map[string]any{},
		}),
		Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
			summaries := reg.List(call.Identity.Subject)
			items := make([]accountSummaryOutput, 0, len(summaries))
			for _, s := range summaries {
				items = append(items, accountSummaryOutput{
					Alias: s.Alias,
					Label: s.Label,
				})
			}
			return map[string]any{
				"items":    items,
				"count":    len(items),
				"complete": true,
			}, nil
		},
	}
}

// conferenceOutput represents one conference record returned by Google Meet.
type conferenceOutput struct {
	// Name is the resource name (conferenceRecords/{id}).
	Name string `json:"name"`
	// ConferenceRecordID is the raw conference record identifier.
	ConferenceRecordID string `json:"conference_record_id"`
	// Space is the associated meeting space resource name, wrapped as Untrusted.
	Space sdkmcp.UntrustedText `json:"space"`
	// StartTime is the RFC 3339 start timestamp when present.
	StartTime string `json:"start_time,omitempty"`
	// EndTime is the RFC 3339 end timestamp when present.
	EndTime string `json:"end_time,omitempty"`
	// Active reports whether the conference has a start time and no end time.
	Active bool `json:"active"`
	// ExpireTime is the RFC 3339 retention expiration timestamp when present.
	ExpireTime string `json:"expire_time,omitempty"`
}

// parseConferenceOutput converts a decoded conference JSON object into a
// conferenceOutput.
func parseConferenceOutput(obj map[string]json.RawMessage) conferenceOutput {
	name := firstJSONString(obj, "name")
	start := firstJSONString(obj, "startTime", "start_time")
	end := firstJSONString(obj, "endTime", "end_time")
	space := firstJSONString(obj, "space")
	return conferenceOutput{
		Name:               name,
		ConferenceRecordID: strings.TrimPrefix(name, "conferenceRecords/"),
		Space:              untrustedText(space),
		StartTime:          start,
		EndTime:            end,
		Active:             start != "" && end == "",
		ExpireTime:         firstJSONString(obj, "expireTime", "expire_time"),
	}
}

// newListConferencesTool creates meet_list_conferences.
func newListConferencesTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_conferences",
		Description: "List Google Meet conference records with optional EBNF filter and pagination.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Meet Conferences"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"filter": map[string]any{
					"type":        "string",
					"description": "Optional Google Meet EBNF filter (for example, space.meeting_code = \"abc-defg-hij\" or end_time IS NULL).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of conference records to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"page_token": map[string]any{
					"type":        "string",
					"description": "Pagination token returned by a previous call.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			filter, err := call.String("filter")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.meet.ListConferenceRecords(ctx, meet.ListConferenceRecordsParams{
				Filter:    strings.TrimSpace(filter),
				PageSize:  int64Ptr(limit),
				PageToken: strings.TrimSpace(pageToken),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs, nextToken, ok := extractListObjects(res.Data, "conferenceRecords", "conference_records", "items")
			if !ok {
				return nil, sdkmcp.NewToolError("upstream_error", "Google Meet returned an unrecognized conference list payload.", "Retry or inspect the account connection.")
			}
			items := make([]conferenceOutput, 0, len(objs))
			for _, obj := range objs {
				items = append(items, parseConferenceOutput(obj))
			}
			return map[string]any{
				"account":         acc.Alias,
				"items":           items,
				"count":           len(items),
				"next_page_token": nextToken,
				"complete":        nextToken == "",
			}, nil
		},
	}
}

// newGetConferenceTool creates meet_get_conference.
func newGetConferenceTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_conference",
		Description: "Read a single Google Meet conference record by ID or resource name, verifying the returned ID matches.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Google Meet Conference"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"conference_record_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"conference_record_id": map[string]any{
					"type":        "string",
					"description": "Conference record ID or full resource name (conferenceRecords/{id}).",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawID, err := call.RequiredString("conference_record_id")
			if err != nil {
				return nil, err
			}
			fullName, _, err := normalizeResourceName("conference_record_id", rawID, "conferenceRecords/")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.meet.GetConferenceRecord(ctx, meet.GetConferenceRecordParams{
				Name: fullName,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapObject(res.Data, "conferenceRecord", "conference_record", "data", "response_data")
			if obj == nil {
				return nil, sdkmcp.NewToolError("not_found", fmt.Sprintf("Conference record %q returned an unrecognized payload.", fullName), "Verify conference_record_id using meet_list_conferences.")
			}
			returnedName := firstJSONString(obj, "name")
			if returnedName == "" || returnedName != fullName {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Google Meet returned conference record %q instead of requested %q.", returnedName, fullName),
					"Verify conference_record_id using meet_list_conferences.",
				)
			}
			return map[string]any{
				"account":    acc.Alias,
				"conference": parseConferenceOutput(obj),
			}, nil
		},
	}
}

// spaceOutput represents a Google Meet space with external fields marked
// Untrusted.
type spaceOutput struct {
	// Name is the space resource name (spaces/{space}), wrapped as Untrusted.
	Name sdkmcp.UntrustedText `json:"name"`
	// SpaceID is the raw space identifier without the "spaces/" prefix.
	SpaceID string `json:"space_id"`
	// MeetingURI is the joinable meeting URL, wrapped as Untrusted.
	MeetingURI sdkmcp.UntrustedText `json:"meeting_uri"`
	// MeetingCode is the human-readable meeting code, wrapped as Untrusted.
	MeetingCode sdkmcp.UntrustedText `json:"meeting_code"`
	// AccessType is the space access policy (OPEN, TRUSTED, RESTRICTED) when present.
	AccessType string `json:"access_type,omitempty"`
	// EntryPointAccess is the entry point restriction when present.
	EntryPointAccess string `json:"entry_point_access,omitempty"`
	// Moderation is the host moderation state (ON, OFF) when present.
	Moderation string `json:"moderation,omitempty"`
	// ActiveConference is the currently active conference record name, if any.
	ActiveConference string `json:"active_conference,omitempty"`
}

// newGetSpaceTool creates meet_get_space.
func newGetSpaceTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_space",
		Description: "Read Google Meet space details and configuration by space name or meeting code, verifying the returned space matches.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Google Meet Space"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"space_name"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"space_name": map[string]any{
					"type":        "string",
					"description": "Space resource name (spaces/{space}), raw space ID, or meeting code (abc-defg-hij).",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawSpace, err := call.RequiredString("space_name")
			if err != nil {
				return nil, err
			}
			fullName, rawID, err := normalizeResourceName("space_name", rawSpace, "spaces/")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.meet.GetSpace(ctx, meet.GetSpaceParams{
				SpaceName: fullName,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapObject(res.Data, "space", "data", "response_data")
			if obj == nil {
				return nil, sdkmcp.NewToolError("not_found", fmt.Sprintf("Space %q returned an unrecognized payload.", fullName), "Verify space_name and try again.")
			}
			returnedName := firstJSONString(obj, "name")
			meetingCode := firstJSONString(obj, "meetingCode", "meeting_code")
			if returnedName == "" || (returnedName != fullName && meetingCode != rawID) {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Google Meet returned space %q instead of requested %q.", returnedName, fullName),
					"Verify space_name and try again.",
				)
			}
			out := spaceOutput{
				Name:        untrustedText(returnedName),
				SpaceID:     strings.TrimPrefix(returnedName, "spaces/"),
				MeetingURI:  untrustedText(firstJSONString(obj, "meetingUri", "meeting_uri")),
				MeetingCode: untrustedText(meetingCode),
			}
			if cfgObj := nestedJSONObject(obj, "config"); cfgObj != nil {
				out.AccessType = firstJSONString(cfgObj, "accessType", "access_type")
				out.EntryPointAccess = firstJSONString(cfgObj, "entryPointAccess", "entry_point_access")
				out.Moderation = firstJSONString(cfgObj, "moderation")
			}
			if activeObj := nestedJSONObject(obj, "activeConference", "active_conference"); activeObj != nil {
				out.ActiveConference = firstJSONString(activeObj, "conferenceRecord", "conference_record")
			}
			return map[string]any{
				"account": acc.Alias,
				"space":   out,
			}, nil
		},
	}
}

// participantOutput represents a conference participant with personal fields
// masked and wrapped as Untrusted.
type participantOutput struct {
	// Name is the participant resource name.
	Name string `json:"name"`
	// ParticipantID is the raw participant identifier.
	ParticipantID string `json:"participant_id"`
	// UserType classifies the participant as signedin, anonymous, phone, or unknown.
	UserType string `json:"user_type"`
	// DisplayName is the participant display name (or phone label), masked and Untrusted.
	DisplayName sdkmcp.UntrustedText `json:"display_name"`
	// Email is the participant email when present, masked and Untrusted.
	Email sdkmcp.UntrustedText `json:"email"`
	// EarliestStartTime is the first join timestamp when present.
	EarliestStartTime string `json:"earliest_start_time,omitempty"`
	// LatestEndTime is the last leave timestamp when present.
	LatestEndTime string `json:"latest_end_time,omitempty"`
}

// parseParticipantOutput extracts participant fields and wraps personal text
// through MaskSensitiveText and Untrusted.
func parseParticipantOutput(obj map[string]json.RawMessage) participantOutput {
	name := firstJSONString(obj, "name")
	partID := name
	if idx := strings.LastIndex(name, "/participants/"); idx >= 0 {
		partID = name[idx+len("/participants/"):]
	}
	displayName := firstJSONString(obj, "displayName", "display_name")
	email := firstJSONString(obj, "email")
	userType := "unknown"
	switch {
	case nestedJSONObject(obj, "signedinUser", "signedin_user") != nil:
		sub := nestedJSONObject(obj, "signedinUser", "signedin_user")
		userType = "signedin"
		if dn := firstJSONString(sub, "displayName", "display_name"); dn != "" {
			displayName = dn
		}
		if em := firstJSONString(sub, "email"); em != "" {
			email = em
		}
	case nestedJSONObject(obj, "anonymousUser", "anonymous_user") != nil:
		sub := nestedJSONObject(obj, "anonymousUser", "anonymous_user")
		userType = "anonymous"
		if dn := firstJSONString(sub, "displayName", "display_name"); dn != "" {
			displayName = dn
		}
	case nestedJSONObject(obj, "phoneUser", "phone_user") != nil:
		sub := nestedJSONObject(obj, "phoneUser", "phone_user")
		userType = "phone"
		if dn := firstJSONString(sub, "displayName", "display_name"); dn != "" {
			displayName = dn
		}
	}
	return participantOutput{
		Name:              name,
		ParticipantID:     partID,
		UserType:          userType,
		DisplayName:       untrustedText(displayName),
		Email:             untrustedText(email),
		EarliestStartTime: firstJSONString(obj, "earliestStartTime", "earliest_start_time"),
		LatestEndTime:     firstJSONString(obj, "latestEndTime", "latest_end_time"),
	}
}

// newListParticipantsTool creates meet_list_participants.
func newListParticipantsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_participants",
		Description: "List participants of a Google Meet conference record, protecting personal data as Untrusted.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Meet Participants"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"conference_record_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"conference_record_id": map[string]any{
					"type":        "string",
					"description": "Conference record ID or resource name (conferenceRecords/{id}).",
				},
				"filter": map[string]any{
					"type":        "string",
					"description": "Optional Google Meet EBNF filter (for example, latest_end_time IS NULL).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of participants to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"page_token": map[string]any{
					"type":        "string",
					"description": "Pagination token returned by a previous call.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawConf, err := call.RequiredString("conference_record_id")
			if err != nil {
				return nil, err
			}
			parent, _, err := normalizeResourceName("conference_record_id", rawConf, "conferenceRecords/")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			filter, err := call.String("filter")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.meet.ListParticipants(ctx, meet.ListParticipantsParams{
				Parent:    parent,
				Filter:    strings.TrimSpace(filter),
				PageSize:  int64Ptr(limit),
				PageToken: strings.TrimSpace(pageToken),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs, nextToken, ok := extractListObjects(res.Data, "participants", "items")
			if !ok {
				return nil, sdkmcp.NewToolError("upstream_error", "Google Meet returned an unrecognized participants payload.", "Verify conference_record_id using meet_list_conferences.")
			}
			items := make([]participantOutput, 0, len(objs))
			for _, obj := range objs {
				items = append(items, parseParticipantOutput(obj))
			}
			return map[string]any{
				"account":         acc.Alias,
				"conference":      parent,
				"items":           items,
				"count":           len(items),
				"next_page_token": nextToken,
				"complete":        nextToken == "",
			}, nil
		},
	}
}

// participantSessionOutput represents one join/leave session of a participant.
type participantSessionOutput struct {
	// Name is the participant session resource name.
	Name string `json:"name"`
	// StartTime is when the session started.
	StartTime string `json:"start_time,omitempty"`
	// EndTime is when the session ended (empty if still ongoing).
	EndTime string `json:"end_time,omitempty"`
	// Ongoing reports whether the session has a start time and no end time.
	Ongoing bool `json:"ongoing"`
}

// newListParticipantSessionsTool creates meet_list_participant_sessions.
func newListParticipantSessionsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_participant_sessions",
		Description: "List join and leave sessions for a specific participant in a Google Meet conference record.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Meet Participant Sessions"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"conference_record_id", "participant_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"conference_record_id": map[string]any{
					"type":        "string",
					"description": "Conference record ID or resource name (conferenceRecords/{id}).",
				},
				"participant_id": map[string]any{
					"type":        "string",
					"description": "Participant ID or resource name (conferenceRecords/{id}/participants/{participant_id}).",
				},
				"filter": map[string]any{
					"type":        "string",
					"description": "Optional EBNF filter on start_time or end_time.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of sessions to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"page_token": map[string]any{
					"type":        "string",
					"description": "Pagination token returned by a previous call.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawConf, err := call.RequiredString("conference_record_id")
			if err != nil {
				return nil, err
			}
			_, confID, err := normalizeResourceName("conference_record_id", rawConf, "conferenceRecords/")
			if err != nil {
				return nil, err
			}
			rawPart, err := call.RequiredString("participant_id")
			if err != nil {
				return nil, err
			}
			partID, err := validateChildSegmentID("participant_id", rawPart, "/participants/")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			filter, err := call.String("filter")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.meet.ListParticipantSessions(ctx, meet.ListParticipantSessionsParams{
				ConferenceRecordID: confID,
				ParticipantID:      partID,
				Filter:             strings.TrimSpace(filter),
				PageSize:           int64Ptr(limit),
				PageToken:          strings.TrimSpace(pageToken),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs, nextToken, ok := extractListObjects(res.Data, "participantSessions", "participant_sessions", "sessions", "items")
			if !ok {
				return nil, sdkmcp.NewToolError("upstream_error", "Google Meet returned an unrecognized participant sessions payload.", "Verify conference_record_id and participant_id.")
			}
			items := make([]participantSessionOutput, 0, len(objs))
			for _, obj := range objs {
				start := firstJSONString(obj, "startTime", "start_time")
				end := firstJSONString(obj, "endTime", "end_time")
				items = append(items, participantSessionOutput{
					Name:      firstJSONString(obj, "name"),
					StartTime: start,
					EndTime:   end,
					Ongoing:   start != "" && end == "",
				})
			}
			return map[string]any{
				"account":              acc.Alias,
				"conference_record_id": confID,
				"participant_id":       partID,
				"items":                items,
				"count":                len(items),
				"next_page_token":      nextToken,
				"complete":             nextToken == "",
			}, nil
		},
	}
}

// transcriptOutput represents one conference transcript metadata item.
type transcriptOutput struct {
	// Name is the transcript resource name.
	Name string `json:"name"`
	// TranscriptID is the raw transcript identifier.
	TranscriptID string `json:"transcript_id"`
	// State is the transcript generation state (for example, FILE_GENERATED).
	State string `json:"state,omitempty"`
	// StartTime is when transcription started.
	StartTime string `json:"start_time,omitempty"`
	// EndTime is when transcription ended.
	EndTime string `json:"end_time,omitempty"`
	// DocsDocumentID is the exported Google Docs ID when present.
	DocsDocumentID string `json:"docs_document_id,omitempty"`
	// ExportURI is the Google Docs link when present, wrapped as Untrusted.
	ExportURI sdkmcp.UntrustedText `json:"export_uri"`
}

// newListTranscriptsTool creates meet_list_transcripts.
func newListTranscriptsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_transcripts",
		Description: "List transcripts generated for a Google Meet conference record.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Meet Transcripts"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"conference_record_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"conference_record_id": map[string]any{
					"type":        "string",
					"description": "Conference record ID or resource name (conferenceRecords/{id}).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of transcripts to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"page_token": map[string]any{
					"type":        "string",
					"description": "Pagination token returned by a previous call.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawConf, err := call.RequiredString("conference_record_id")
			if err != nil {
				return nil, err
			}
			_, confID, err := normalizeResourceName("conference_record_id", rawConf, "conferenceRecords/")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.meet.ListTranscripts(ctx, meet.ListTranscriptsParams{
				ConferenceRecordID: confID,
				PageSize:           int64Ptr(limit),
				PageToken:          strings.TrimSpace(pageToken),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs, nextToken, ok := extractListObjects(res.Data, "transcripts", "items")
			if !ok {
				return nil, sdkmcp.NewToolError("upstream_error", "Google Meet returned an unrecognized transcripts payload.", "Verify conference_record_id using meet_list_conferences.")
			}
			items := make([]transcriptOutput, 0, len(objs))
			for _, obj := range objs {
				name := firstJSONString(obj, "name")
				trID := name
				if idx := strings.LastIndex(name, "/transcripts/"); idx >= 0 {
					trID = name[idx+len("/transcripts/"):]
				}
				var docID, exportURI string
				if dest := nestedJSONObject(obj, "docsDestination", "docs_destination"); dest != nil {
					docID = firstJSONString(dest, "document")
					exportURI = firstJSONString(dest, "exportUri", "export_uri")
				}
				items = append(items, transcriptOutput{
					Name:           name,
					TranscriptID:   trID,
					State:          firstJSONString(obj, "state"),
					StartTime:      firstJSONString(obj, "startTime", "start_time"),
					EndTime:        firstJSONString(obj, "endTime", "end_time"),
					DocsDocumentID: docID,
					ExportURI:      untrustedText(exportURI),
				})
			}
			return map[string]any{
				"account":              acc.Alias,
				"conference_record_id": confID,
				"items":                items,
				"count":                len(items),
				"next_page_token":      nextToken,
				"complete":             nextToken == "",
			}, nil
		},
	}
}

// transcriptEntryOutput represents one spoken line in a conference transcript.
type transcriptEntryOutput struct {
	// Name is the transcript entry resource name.
	Name string `json:"name"`
	// Participant is the speaker participant resource name.
	Participant string `json:"participant,omitempty"`
	// Text is the spoken text, masked and wrapped as Untrusted.
	Text sdkmcp.UntrustedText `json:"text"`
	// LanguageCode is the BCP-47 language code when present.
	LanguageCode string `json:"language_code,omitempty"`
	// StartTime is when the spoken segment started.
	StartTime string `json:"start_time,omitempty"`
	// EndTime is when the spoken segment ended.
	EndTime string `json:"end_time,omitempty"`
}

// newListTranscriptEntriesTool creates meet_list_transcript_entries.
func newListTranscriptEntriesTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_transcript_entries",
		Description: "List spoken transcript entries for a Google Meet transcript, protecting spoken content as Untrusted.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Meet Transcript Entries"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"conference_record_id", "transcript_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"conference_record_id": map[string]any{
					"type":        "string",
					"description": "Conference record ID or resource name (conferenceRecords/{id}).",
				},
				"transcript_id": map[string]any{
					"type":        "string",
					"description": "Transcript ID or resource name (conferenceRecords/{id}/transcripts/{transcript_id}).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of transcript entries to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"page_token": map[string]any{
					"type":        "string",
					"description": "Pagination token returned by a previous call.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawConf, err := call.RequiredString("conference_record_id")
			if err != nil {
				return nil, err
			}
			_, confID, err := normalizeResourceName("conference_record_id", rawConf, "conferenceRecords/")
			if err != nil {
				return nil, err
			}
			rawTr, err := call.RequiredString("transcript_id")
			if err != nil {
				return nil, err
			}
			trID, err := validateChildSegmentID("transcript_id", rawTr, "/transcripts/")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.meet.ListTranscriptEntries(ctx, meet.ListTranscriptEntriesParams{
				ConferenceRecordID: confID,
				TranscriptID:       trID,
				PageSize:           int64Ptr(limit),
				PageToken:          strings.TrimSpace(pageToken),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs, nextToken, ok := extractListObjects(res.Data, "transcriptEntries", "transcript_entries", "entries", "items")
			if !ok {
				return nil, sdkmcp.NewToolError("upstream_error", "Google Meet returned an unrecognized transcript entries payload.", "Verify conference_record_id and transcript_id.")
			}
			items := make([]transcriptEntryOutput, 0, len(objs))
			for _, obj := range objs {
				items = append(items, transcriptEntryOutput{
					Name:         firstJSONString(obj, "name"),
					Participant:  firstJSONString(obj, "participant"),
					Text:         untrustedText(firstJSONString(obj, "text")),
					LanguageCode: firstJSONString(obj, "languageCode", "language_code"),
					StartTime:    firstJSONString(obj, "startTime", "start_time"),
					EndTime:      firstJSONString(obj, "endTime", "end_time"),
				})
			}
			return map[string]any{
				"account":              acc.Alias,
				"conference_record_id": confID,
				"transcript_id":        trID,
				"items":                items,
				"count":                len(items),
				"next_page_token":      nextToken,
				"complete":             nextToken == "",
			}, nil
		},
	}
}

// recordingOutput represents one Google Meet recording stored in Drive.
type recordingOutput struct {
	// Name is the recording resource name.
	Name string `json:"name"`
	// RecordingID is the raw recording identifier.
	RecordingID string `json:"recording_id"`
	// State is the recording generation state (for example, FILE_GENERATED).
	State string `json:"state,omitempty"`
	// StartTime is when recording started.
	StartTime string `json:"start_time,omitempty"`
	// EndTime is when recording ended.
	EndTime string `json:"end_time,omitempty"`
	// DriveFileID is the Google Drive file ID when present.
	DriveFileID string `json:"drive_file_id,omitempty"`
	// ExportURI is the Google Drive link when present, wrapped as Untrusted.
	ExportURI sdkmcp.UntrustedText `json:"export_uri"`
}

// newListRecordingsTool creates meet_list_recordings.
func newListRecordingsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_recordings",
		Description: "List recordings generated for a Google Meet conference record.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Meet Recordings"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"conference_record_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"conference_record_id": map[string]any{
					"type":        "string",
					"description": "Conference record ID or resource name (conferenceRecords/{id}).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of recordings to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"page_token": map[string]any{
					"type":        "string",
					"description": "Pagination token returned by a previous call.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawConf, err := call.RequiredString("conference_record_id")
			if err != nil {
				return nil, err
			}
			parent, _, err := normalizeResourceName("conference_record_id", rawConf, "conferenceRecords/")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.meet.ListRecordings(ctx, meet.ListRecordingsParams{
				Parent:    parent,
				PageSize:  int64Ptr(limit),
				PageToken: strings.TrimSpace(pageToken),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs, nextToken, ok := extractListObjects(res.Data, "recordings", "items")
			if !ok {
				return nil, sdkmcp.NewToolError("upstream_error", "Google Meet returned an unrecognized recordings payload.", "Verify conference_record_id using meet_list_conferences.")
			}
			items := make([]recordingOutput, 0, len(objs))
			for _, obj := range objs {
				name := firstJSONString(obj, "name")
				recID := name
				if idx := strings.LastIndex(name, "/recordings/"); idx >= 0 {
					recID = name[idx+len("/recordings/"):]
				}
				var fileID, exportURI string
				if dest := nestedJSONObject(obj, "driveDestination", "drive_destination"); dest != nil {
					fileID = firstJSONString(dest, "file")
					exportURI = firstJSONString(dest, "exportUri", "export_uri")
				}
				items = append(items, recordingOutput{
					Name:        name,
					RecordingID: recID,
					State:       firstJSONString(obj, "state"),
					StartTime:   firstJSONString(obj, "startTime", "start_time"),
					EndTime:     firstJSONString(obj, "endTime", "end_time"),
					DriveFileID: fileID,
					ExportURI:   untrustedText(exportURI),
				})
			}
			return map[string]any{
				"account":         acc.Alias,
				"conference":      parent,
				"items":           items,
				"count":           len(items),
				"next_page_token": nextToken,
				"complete":        nextToken == "",
			}, nil
		},
	}
}

// smartNoteOutput represents one Gemini Smart Note artifact for a conference.
type smartNoteOutput struct {
	// Name is the smart note resource name.
	Name string `json:"name"`
	// SmartNoteID is the raw smart note identifier.
	SmartNoteID string `json:"smart_note_id"`
	// State is the generation state (for example, FILE_GENERATED).
	State string `json:"state,omitempty"`
	// StartTime is when smart note generation started.
	StartTime string `json:"start_time,omitempty"`
	// EndTime is when smart note generation ended.
	EndTime string `json:"end_time,omitempty"`
	// DocsDocumentID is the exported Google Docs ID when present.
	DocsDocumentID string `json:"docs_document_id,omitempty"`
	// ExportURI is the Google Docs link when present, wrapped as Untrusted.
	ExportURI sdkmcp.UntrustedText `json:"export_uri"`
	// Summary is optional summary text when present, masked and wrapped as Untrusted.
	Summary sdkmcp.UntrustedText `json:"summary"`
}

// newListSmartNotesTool creates meet_list_smart_notes.
func newListSmartNotesTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_smart_notes",
		Description: "List Gemini Smart Notes generated for a Google Meet conference record.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Meet Smart Notes"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"conference_record_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"conference_record_id": map[string]any{
					"type":        "string",
					"description": "Conference record ID or resource name (conferenceRecords/{id}).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of smart notes to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"page_token": map[string]any{
					"type":        "string",
					"description": "Pagination token returned by a previous call.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawConf, err := call.RequiredString("conference_record_id")
			if err != nil {
				return nil, err
			}
			parent, _, err := normalizeResourceName("conference_record_id", rawConf, "conferenceRecords/")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.meet.ListSmartNotes(ctx, meet.ListSmartNotesParams{
				Parent:    parent,
				PageSize:  int64Ptr(limit),
				PageToken: strings.TrimSpace(pageToken),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs, nextToken, ok := extractListObjects(res.Data, "smartNotes", "smart_notes", "items")
			if !ok {
				return nil, sdkmcp.NewToolError("upstream_error", "Google Meet returned an unrecognized smart notes payload.", "Verify conference_record_id using meet_list_conferences.")
			}
			items := make([]smartNoteOutput, 0, len(objs))
			for _, obj := range objs {
				name := firstJSONString(obj, "name")
				noteID := name
				if idx := strings.LastIndex(name, "/smartNotes/"); idx >= 0 {
					noteID = name[idx+len("/smartNotes/"):]
				}
				var docID, exportURI string
				if dest := nestedJSONObject(obj, "docsDestination", "docs_destination"); dest != nil {
					docID = firstJSONString(dest, "document")
					exportURI = firstJSONString(dest, "exportUri", "export_uri")
				}
				items = append(items, smartNoteOutput{
					Name:           name,
					SmartNoteID:    noteID,
					State:          firstJSONString(obj, "state"),
					StartTime:      firstJSONString(obj, "startTime", "start_time"),
					EndTime:        firstJSONString(obj, "endTime", "end_time"),
					DocsDocumentID: docID,
					ExportURI:      untrustedText(exportURI),
					Summary:        untrustedText(firstJSONString(obj, "summary", "text", "title")),
				})
			}
			return map[string]any{
				"account":         acc.Alias,
				"conference":      parent,
				"items":           items,
				"count":           len(items),
				"next_page_token": nextToken,
				"complete":        nextToken == "",
			}, nil
		},
	}
}
