package zoommcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

// defaultTools builds the read-only default Zoom profile (10 tools, <= 14).
func defaultTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListAccounts(reg),
		toolGetCurrentUser(reg),
		toolListUpcomingMeetings(reg),
		toolGetMeeting(reg),
		toolListRecordings(reg),
		toolGetMeetingRecordings(reg),
		toolGetMeetingSummary(reg),
		toolGetMeetingTranscript(reg),
		toolListPastParticipants(reg),
		toolListMeetingRegistrants(reg),
	}
}

// toolListAccounts lists registered Zoom accounts for the authenticated user.
func toolListAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Group:       GroupDefault,
		Default:     true,
		Description: "List the Zoom accounts registered for the authenticated user (aliases and labels only; no secrets).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List registered Zoom accounts"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			_ = ctx
			summaries := reg.List(call.Identity.Subject)
			items := make([]map[string]any, 0, len(summaries))
			for _, s := range summaries {
				items = append(items, map[string]any{
					"alias": s.Alias,
					"label": s.Label,
				})
			}
			return map[string]any{
				"accounts": items,
				"count":    len(items),
				"complete": true,
			}, nil
		},
	}
}

// toolGetCurrentUser returns the authenticated Zoom user profile without secrets.
func toolGetCurrentUser(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_current_user",
		Group:       GroupDefault,
		Default:     true,
		Description: "Get the authenticated Zoom user profile (ID, display name, email, timezone, and account status; never secrets or tokens).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get authenticated Zoom user"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.zoom.GetUser(ctx, zoom.GetUserParams{UserID: "me"})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj, err := decodeObject(res.Data)
			if err != nil {
				return nil, err
			}
			userID := jsonIDString(obj, "id")
			if userID == "" {
				return nil, sdkmcp.NewToolError(
					"not_found",
					"Zoom returned a user profile without an identifier.",
					"Verify the connected Zoom account and retry.",
				)
			}
			out := map[string]any{
				"account":  acc.Alias,
				"id":       userID,
				"timezone": jsonString(obj, "timezone"),
				"status":   jsonString(obj, "status"),
			}
			if u := untrustedText("zoom_user_email", jsonString(obj, "email")); u != nil {
				out["email"] = u
			}
			if u := untrustedText("zoom_user_name", jsonString(obj, "display_name")); u != nil {
				out["display_name"] = u
			}
			if u := untrustedText("zoom_user_name", jsonString(obj, "first_name")); u != nil {
				out["first_name"] = u
			}
			if u := untrustedText("zoom_user_name", jsonString(obj, "last_name")); u != nil {
				out["last_name"] = u
			}
			if t := jsonInt64Ptr(obj, "type"); t != nil {
				out["type"] = *t
			}
			return out, nil
		},
	}
}

// toolListUpcomingMeetings lists scheduled or upcoming Zoom meetings for the connected user.
func toolListUpcomingMeetings(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_upcoming_meetings",
		Group:       GroupDefault,
		Default:     true,
		Description: "List upcoming or scheduled Zoom meetings for the connected account. Topics and agendas are marked as Untrusted; passwords and host start URLs are never returned.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List upcoming Zoom meetings"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"type":       map[string]any{"type": "string", "description": "Meeting filter: upcoming (default), upcoming_meetings, scheduled, live, or previous_meetings."},
				"from":       map[string]any{"type": "string", "description": "Optional start date in YYYY-MM-DD format."},
				"to":         map[string]any{"type": "string", "description": "Optional end date in YYYY-MM-DD format."},
				"timezone":   map[string]any{"type": "string", "description": "Optional IANA timezone applied to from/to (for example, America/Sao_Paulo)."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum meetings per page (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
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
			meetingType, err := call.String("type")
			if err != nil {
				return nil, err
			}
			meetingType = strings.TrimSpace(meetingType)
			if meetingType == "" {
				meetingType = "upcoming"
			}
			switch meetingType {
			case "upcoming", "upcoming_meetings", "scheduled", "live", "previous_meetings":
			default:
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Unsupported meeting type %q.", meetingType),
					"Use upcoming, upcoming_meetings, scheduled, live, or previous_meetings.",
				)
			}
			fromRaw, err := call.String("from")
			if err != nil {
				return nil, err
			}
			fromDate, err := validateDateParam(fromRaw, "from")
			if err != nil {
				return nil, err
			}
			toRaw, err := call.String("to")
			if err != nil {
				return nil, err
			}
			toDate, err := validateDateParam(toRaw, "to")
			if err != nil {
				return nil, err
			}
			tzRaw, err := call.String("timezone")
			if err != nil {
				return nil, err
			}
			tz, err := validateTimezoneParam(tzRaw)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.zoom.ListMeetings(ctx, zoom.ListMeetingsParams{
				UserID:        "me",
				Type:          meetingType,
				From:          fromDate,
				To:            toDate,
				Timezone:      tz,
				PageSize:      &limit,
				NextPageToken: strings.TrimSpace(pageToken),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj, err := decodeObject(res.Data)
			if err != nil {
				return nil, err
			}

			rawItems := jsonSlice(obj, "meetings")
			items := make([]map[string]any, 0, len(rawItems))
			for _, rawItem := range rawItems {
				m, ok := rawItem.(map[string]any)
				if !ok {
					continue
				}
				entry := map[string]any{
					"id":         jsonIDString(m, "id", "meeting_id"),
					"uuid":       jsonString(m, "uuid"),
					"start_time": jsonString(m, "start_time"),
					"timezone":   jsonString(m, "timezone"),
				}
				if u := untrustedText("zoom_meeting_topic", jsonString(m, "topic")); u != nil {
					entry["topic"] = u
				}
				if u := untrustedText("zoom_meeting_agenda", jsonString(m, "agenda")); u != nil {
					entry["agenda"] = u
				}
				if d := jsonInt64Ptr(m, "duration"); d != nil {
					entry["duration_minutes"] = *d
				}
				if t := jsonInt64Ptr(m, "type"); t != nil {
					entry["type"] = *t
				}
				if joinURL := sanitizeJoinURL(jsonString(m, "join_url")); joinURL != "" {
					entry["join_url"] = joinURL
				}
				items = append(items, entry)
			}

			nextToken := jsonString(obj, "next_page_token")
			totalRecords := jsonInt64Ptr(obj, "total_records")
			pageNum := jsonInt64Ptr(obj, "page_number")
			pageCount := jsonInt64Ptr(obj, "page_count")
			out := map[string]any{
				"account":         acc.Alias,
				"type":            meetingType,
				"meetings":        items,
				"count":           len(items),
				"next_page_token": nextToken,
				"complete":        computeComplete(nextToken, len(items), totalRecords, pageNum, pageCount),
			}
			if totalRecords != nil {
				out["total_records"] = *totalRecords
			}
			return out, nil
		},
	}
}

// toolGetMeeting fetches details for a single Zoom meeting after verifying the returned ID.
func toolGetMeeting(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_meeting",
		Group:       GroupDefault,
		Default:     true,
		Description: "Get details of a specific Zoom meeting by meeting ID. Verifies the returned ID matches; strips all passwords, passcodes, pwd= parameters, and host start_url links.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Zoom meeting details"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":       map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"meeting_id":    map[string]any{"type": "string", "description": "Numeric Zoom meeting ID (required)."},
				"occurrence_id": map[string]any{"type": "string", "description": "Optional occurrence ID for a recurring meeting."},
			},
			"required":             []string{"meeting_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			meetingIDRaw, err := call.String("meeting_id")
			if err != nil {
				return nil, err
			}
			meetingID, err := validateMeetingID(meetingIDRaw)
			if err != nil {
				return nil, err
			}
			occurrenceID, err := call.String("occurrence_id")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.zoom.GetMeeting(ctx, zoom.GetMeetingParams{
				MeetingID:    meetingID,
				OccurrenceID: strings.TrimSpace(occurrenceID),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj, err := decodeObject(res.Data)
			if err != nil {
				return nil, err
			}
			returnedID := jsonIDString(obj, "id", "meeting_id")
			returnedUUID := jsonString(obj, "uuid")
			if !idMatches(meetingID, returnedID, returnedUUID) {
				return nil, sdkmcp.NewToolError(
					"not_found",
					"Zoom returned a meeting whose identifier does not match the requested meeting_id.",
					"Verify the meeting_id using zoom_list_upcoming_meetings.",
				)
			}

			out := map[string]any{
				"account":    acc.Alias,
				"id":         returnedID,
				"uuid":       returnedUUID,
				"status":     jsonString(obj, "status"),
				"start_time": jsonString(obj, "start_time"),
				"timezone":   jsonString(obj, "timezone"),
				"created_at": jsonString(obj, "created_at"),
			}
			if u := untrustedText("zoom_meeting_topic", jsonString(obj, "topic")); u != nil {
				out["topic"] = u
			}
			if u := untrustedText("zoom_meeting_agenda", jsonString(obj, "agenda")); u != nil {
				out["agenda"] = u
			}
			if u := untrustedText("zoom_host_email", jsonString(obj, "host_email")); u != nil {
				out["host_email"] = u
			}
			if d := jsonInt64Ptr(obj, "duration"); d != nil {
				out["duration_minutes"] = *d
			}
			if t := jsonInt64Ptr(obj, "type"); t != nil {
				out["type"] = *t
			}
			if joinURL := sanitizeJoinURL(jsonString(obj, "join_url")); joinURL != "" {
				out["join_url"] = joinURL
			}
			return out, nil
		},
	}
}

// sanitizeRecordingFiles extracts safe recording file metadata without download
// URLs, passwords, passcodes, or tokens.
func sanitizeRecordingFiles(raw []any) []map[string]any {
	files := make([]map[string]any, 0, len(raw))
	for _, rf := range raw {
		fm, ok := rf.(map[string]any)
		if !ok {
			continue
		}
		item := map[string]any{
			"id":              jsonIDString(fm, "id"),
			"recording_type":  jsonString(fm, "recording_type"),
			"file_type":       jsonString(fm, "file_type"),
			"file_extension":  jsonString(fm, "file_extension"),
			"recording_start": jsonString(fm, "recording_start"),
			"recording_end":   jsonString(fm, "recording_end"),
			"status":          jsonString(fm, "status"),
		}
		if sz := jsonInt64Ptr(fm, "file_size"); sz != nil {
			item["file_size_bytes"] = *sz
		}
		files = append(files, item)
	}
	return files
}

// toolListRecordings lists cloud recordings for the connected user within a date range.
func toolListRecordings(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_recordings",
		Group:       GroupDefault,
		Default:     true,
		Description: "List cloud recordings for the connected Zoom account by date range. Topics are marked as Untrusted; passcodes and download tokens are never returned.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Zoom cloud recordings"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"from":       map[string]any{"type": "string", "description": "Optional start date in YYYY-MM-DD UTC format."},
				"to":         map[string]any{"type": "string", "description": "Optional end date in YYYY-MM-DD UTC format."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum recording meetings per page (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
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
			fromRaw, err := call.String("from")
			if err != nil {
				return nil, err
			}
			fromDate, err := validateDateParam(fromRaw, "from")
			if err != nil {
				return nil, err
			}
			toRaw, err := call.String("to")
			if err != nil {
				return nil, err
			}
			toDate, err := validateDateParam(toRaw, "to")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.zoom.ListAllRecordings(ctx, zoom.ListAllRecordingsParams{
				UserID:        "me",
				From:          fromDate,
				To:            toDate,
				PageSize:      &limit,
				NextPageToken: strings.TrimSpace(pageToken),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj, err := decodeObject(res.Data)
			if err != nil {
				return nil, err
			}

			rawMeetings := jsonSlice(obj, "meetings")
			items := make([]map[string]any, 0, len(rawMeetings))
			for _, rm := range rawMeetings {
				m, ok := rm.(map[string]any)
				if !ok {
					continue
				}
				files := sanitizeRecordingFiles(jsonSlice(m, "recording_files"))
				entry := map[string]any{
					"id":              jsonIDString(m, "id", "meeting_id"),
					"uuid":            jsonString(m, "uuid"),
					"start_time":      jsonString(m, "start_time"),
					"timezone":        jsonString(m, "timezone"),
					"recording_files": files,
					"file_count":      len(files),
				}
				if u := untrustedText("zoom_meeting_topic", jsonString(m, "topic")); u != nil {
					entry["topic"] = u
				}
				if d := jsonInt64Ptr(m, "duration"); d != nil {
					entry["duration_minutes"] = *d
				}
				if sz := jsonInt64Ptr(m, "total_size"); sz != nil {
					entry["total_size_bytes"] = *sz
				}
				items = append(items, entry)
			}

			nextToken := jsonString(obj, "next_page_token")
			totalRecords := jsonInt64Ptr(obj, "total_records")
			pageNum := jsonInt64Ptr(obj, "page_number")
			pageCount := jsonInt64Ptr(obj, "page_count")
			out := map[string]any{
				"account":         acc.Alias,
				"recordings":      items,
				"count":           len(items),
				"next_page_token": nextToken,
				"complete":        computeComplete(nextToken, len(items), totalRecords, pageNum, pageCount),
			}
			if totalRecords != nil {
				out["total_records"] = *totalRecords
			}
			return out, nil
		},
	}
}

// toolGetMeetingRecordings returns cloud recording metadata for a single meeting.
func toolGetMeetingRecordings(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_meeting_recordings",
		Group:       GroupDefault,
		Default:     true,
		Description: "Get cloud recording file metadata for a specific Zoom meeting ID or UUID. Verifies the returned ID matches; never requests or returns download tokens or passcodes.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Zoom meeting recordings"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"meeting_id": map[string]any{"type": "string", "description": "Zoom meeting ID or past instance UUID (required)."},
			},
			"required":             []string{"meeting_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			meetingIDRaw, err := call.String("meeting_id")
			if err != nil {
				return nil, err
			}
			meetingID, err := validateMeetingID(meetingIDRaw)
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.zoom.GetMeetingRecordings(ctx, zoom.GetMeetingRecordingsParams{
				MeetingID: zoom.EncodeZoomUUID(meetingID),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj, err := decodeObject(res.Data)
			if err != nil {
				return nil, err
			}
			returnedID := jsonIDString(obj, "id", "meeting_id")
			returnedUUID := jsonString(obj, "uuid")
			if !idMatches(meetingID, returnedID, returnedUUID) {
				return nil, sdkmcp.NewToolError(
					"not_found",
					"Zoom returned recordings whose meeting identifier does not match the requested meeting_id.",
					"Verify the meeting_id using zoom_list_recordings.",
				)
			}

			files := sanitizeRecordingFiles(jsonSlice(obj, "recording_files"))
			out := map[string]any{
				"account":         acc.Alias,
				"id":              returnedID,
				"uuid":            returnedUUID,
				"start_time":      jsonString(obj, "start_time"),
				"timezone":        jsonString(obj, "timezone"),
				"recording_files": files,
				"file_count":      len(files),
			}
			if u := untrustedText("zoom_meeting_topic", jsonString(obj, "topic")); u != nil {
				out["topic"] = u
			}
			if d := jsonInt64Ptr(obj, "duration"); d != nil {
				out["duration_minutes"] = *d
			}
			if sz := jsonInt64Ptr(obj, "total_size"); sz != nil {
				out["total_size_bytes"] = *sz
			}
			return out, nil
		},
	}
}

// toolGetMeetingSummary returns the Zoom AI Companion summary for a past meeting.
func toolGetMeetingSummary(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_meeting_summary",
		Group:       GroupDefault,
		Default:     true,
		Description: "Get the AI Companion summary for a past Zoom meeting instance UUID. Verifies the returned meeting ID/UUID and marks all summary text as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Zoom meeting AI summary"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"meeting_id": map[string]any{"type": "string", "description": "Past meeting instance UUID or numeric ID (required)."},
			},
			"required":             []string{"meeting_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			meetingIDRaw, err := call.String("meeting_id")
			if err != nil {
				return nil, err
			}
			meetingID, err := validateMeetingID(meetingIDRaw)
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.zoom.GetMeetingSummary(ctx, zoom.GetMeetingSummaryParams{
				MeetingID: zoom.EncodeZoomUUID(meetingID),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj, err := decodeObject(res.Data)
			if err != nil {
				return nil, err
			}
			returnedID := jsonIDString(obj, "meeting_id", "id")
			returnedUUID := jsonString(obj, "meeting_uuid", "uuid")
			if !idMatches(meetingID, returnedID, returnedUUID) {
				return nil, sdkmcp.NewToolError(
					"not_found",
					"Zoom returned a meeting summary whose identifier does not match the requested meeting_id.",
					"Verify the meeting UUID using zoom_list_recordings.",
				)
			}

			details := make([]map[string]any, 0)
			for _, rd := range jsonSlice(obj, "summary_details") {
				dm, ok := rd.(map[string]any)
				if !ok {
					continue
				}
				entry := map[string]any{}
				if u := untrustedText("zoom_summary_label", jsonString(dm, "label")); u != nil {
					entry["label"] = u
				}
				if u := untrustedText("zoom_summary_detail", jsonString(dm, "summary")); u != nil {
					entry["summary"] = u
				}
				details = append(details, entry)
			}

			nextSteps := make([]*sdkmcp.UntrustedText, 0)
			for _, rs := range jsonSlice(obj, "next_steps") {
				if s, ok := rs.(string); ok {
					if u := untrustedText("zoom_summary_next_step", s); u != nil {
						nextSteps = append(nextSteps, u)
					}
				}
			}

			out := map[string]any{
				"account":            acc.Alias,
				"meeting_id":         returnedID,
				"meeting_uuid":       returnedUUID,
				"meeting_start_time": jsonString(obj, "meeting_start_time"),
				"meeting_end_time":   jsonString(obj, "meeting_end_time"),
				"summary_created_at": jsonString(obj, "summary_created_time"),
				"summary_details":    details,
				"next_steps":         nextSteps,
			}
			if u := untrustedText("zoom_meeting_topic", jsonString(obj, "meeting_topic", "topic")); u != nil {
				out["meeting_topic"] = u
			}
			if u := untrustedText("zoom_summary_title", jsonString(obj, "summary_title")); u != nil {
				out["summary_title"] = u
			}
			if u := untrustedText("zoom_summary_overview", jsonString(obj, "summary_overview")); u != nil {
				out["summary_overview"] = u
			}
			return out, nil
		},
	}
}

// toolGetMeetingTranscript returns the Zoom meeting transcript marked as Untrusted.
func toolGetMeetingTranscript(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_meeting_transcript",
		Group:       GroupDefault,
		Default:     true,
		Description: "Get the transcript of a past Zoom meeting by meeting ID or UUID. Verifies returned meeting IDs and marks transcript content as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Zoom meeting transcript"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"meeting_id": map[string]any{"type": "string", "description": "Zoom meeting ID or past instance UUID (required)."},
			},
			"required":             []string{"meeting_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			meetingIDRaw, err := call.String("meeting_id")
			if err != nil {
				return nil, err
			}
			meetingID, err := validateMeetingID(meetingIDRaw)
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.zoom.GetMeetingTranscript(ctx, zoom.GetMeetingTranscriptParams{
				MeetingID: zoom.EncodeZoomUUID(meetingID),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj, err := decodeObject(res.Data)
			if err != nil {
				return nil, err
			}
			returnedID := jsonIDString(obj, "meeting_id", "id")
			returnedUUID := jsonString(obj, "meeting_uuid", "uuid")
			if !idMatches(meetingID, returnedID, returnedUUID) {
				return nil, sdkmcp.NewToolError(
					"not_found",
					"Zoom returned a transcript whose meeting identifier does not match the requested meeting_id.",
					"Verify the meeting_id using zoom_list_recordings.",
				)
			}

			transcriptText := jsonString(obj, "transcript", "content", "vtt_content", "text")
			out := map[string]any{
				"account":      acc.Alias,
				"meeting_id":   returnedID,
				"meeting_uuid": returnedUUID,
			}
			if u := untrustedText("zoom_meeting_topic", jsonString(obj, "topic", "meeting_topic")); u != nil {
				out["topic"] = u
			}
			if u := untrustedText("zoom_meeting_transcript", transcriptText); u != nil {
				out["transcript"] = u
			}
			return out, nil
		},
	}
}

// toolListPastParticipants lists participants from a past Zoom meeting instance.
func toolListPastParticipants(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_past_participants",
		Group:       GroupDefault,
		Default:     true,
		Description: "List participants from a past Zoom meeting. Participant names and emails are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List past Zoom meeting participants"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"meeting_id": map[string]any{"type": "string", "description": "Past Zoom meeting ID or instance UUID (required)."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum participants per page (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"required":             []string{"meeting_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			meetingIDRaw, err := call.String("meeting_id")
			if err != nil {
				return nil, err
			}
			meetingID, err := validateMeetingID(meetingIDRaw)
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

			res, _, err := acc.Client.zoom.GetPastMeetingParticipants(ctx, zoom.GetPastMeetingParticipantsParams{
				MeetingID:     zoom.EncodeZoomUUID(meetingID),
				PageSize:      &limit,
				NextPageToken: strings.TrimSpace(pageToken),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj, err := decodeObject(res.Data)
			if err != nil {
				return nil, err
			}
			returnedID := jsonIDString(obj, "meeting_id", "id")
			returnedUUID := jsonString(obj, "meeting_uuid", "uuid")
			if (returnedID != "" || returnedUUID != "") && !idMatches(meetingID, returnedID, returnedUUID) {
				return nil, sdkmcp.NewToolError(
					"not_found",
					"Zoom returned participants for a different meeting than requested.",
					"Verify the meeting_id and retry.",
				)
			}

			rawParticipants := jsonSlice(obj, "participants")
			items := make([]map[string]any, 0, len(rawParticipants))
			for _, rp := range rawParticipants {
				pm, ok := rp.(map[string]any)
				if !ok {
					continue
				}
				entry := map[string]any{
					"id":         jsonIDString(pm, "id", "user_id"),
					"join_time":  jsonString(pm, "join_time"),
					"leave_time": jsonString(pm, "leave_time"),
					"status":     jsonString(pm, "status"),
				}
				if u := untrustedText("zoom_participant_name", jsonString(pm, "name")); u != nil {
					entry["name"] = u
				}
				if u := untrustedText("zoom_participant_email", jsonString(pm, "user_email", "email")); u != nil {
					entry["email"] = u
				}
				if d := jsonInt64Ptr(pm, "duration"); d != nil {
					entry["duration_seconds"] = *d
				}
				items = append(items, entry)
			}

			nextToken := jsonString(obj, "next_page_token")
			totalRecords := jsonInt64Ptr(obj, "total_records")
			pageNum := jsonInt64Ptr(obj, "page_number")
			pageCount := jsonInt64Ptr(obj, "page_count")
			out := map[string]any{
				"account":         acc.Alias,
				"meeting_id":      meetingID,
				"participants":    items,
				"count":           len(items),
				"next_page_token": nextToken,
				"complete":        computeComplete(nextToken, len(items), totalRecords, pageNum, pageCount),
			}
			if totalRecords != nil {
				out["total_records"] = *totalRecords
			}
			return out, nil
		},
	}
}

// toolListMeetingRegistrants lists registrants for a Zoom meeting.
func toolListMeetingRegistrants(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_meeting_registrants",
		Group:       GroupDefault,
		Default:     true,
		Description: "List registrants for a numeric Zoom meeting ID. Registrant names, emails, and comments are marked as Untrusted; join_url passcodes are stripped.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Zoom meeting registrants"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":       map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"meeting_id":    map[string]any{"type": "string", "description": "Positive numeric Zoom meeting ID (required)."},
				"status":        map[string]any{"type": "string", "description": "Optional registrant status filter: pending, approved, or denied."},
				"occurrence_id": map[string]any{"type": "string", "description": "Optional occurrence ID for a recurring meeting."},
				"limit":         map[string]any{"type": "integer", "description": "Maximum registrants per page (1-50, default 20)."},
				"page_token":    map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"required":             []string{"meeting_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			meetingIDRaw, err := call.String("meeting_id")
			if err != nil {
				return nil, err
			}
			numericID, idStr, err := validateNumericMeetingID(meetingIDRaw)
			if err != nil {
				return nil, err
			}
			status, err := call.String("status")
			if err != nil {
				return nil, err
			}
			status = strings.TrimSpace(status)
			switch status {
			case "", "pending", "approved", "denied":
			default:
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Unsupported registrant status %q.", status),
					"Use pending, approved, or denied.",
				)
			}
			occurrenceID, err := call.String("occurrence_id")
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

			res, _, err := acc.Client.zoom.ListMeetingRegistrants(ctx, zoom.ListMeetingRegistrantsParams{
				MeetingID:     numericID,
				Status:        status,
				OccurrenceID:  strings.TrimSpace(occurrenceID),
				PageSize:      &limit,
				NextPageToken: strings.TrimSpace(pageToken),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj, err := decodeObject(res.Data)
			if err != nil {
				return nil, err
			}
			returnedID := jsonIDString(obj, "meeting_id", "id")
			if returnedID != "" && !idMatches(idStr, returnedID) {
				return nil, sdkmcp.NewToolError(
					"not_found",
					"Zoom returned registrants for a different meeting than requested.",
					"Verify the meeting_id and retry.",
				)
			}

			rawRegs := jsonSlice(obj, "registrants")
			items := make([]map[string]any, 0, len(rawRegs))
			for _, rr := range rawRegs {
				rm, ok := rr.(map[string]any)
				if !ok {
					continue
				}
				entry := map[string]any{
					"id":          jsonIDString(rm, "id"),
					"status":      jsonString(rm, "status"),
					"create_time": jsonString(rm, "create_time"),
				}
				if u := untrustedText("zoom_registrant_name", jsonString(rm, "first_name")); u != nil {
					entry["first_name"] = u
				}
				if u := untrustedText("zoom_registrant_name", jsonString(rm, "last_name")); u != nil {
					entry["last_name"] = u
				}
				if u := untrustedText("zoom_registrant_email", jsonString(rm, "email")); u != nil {
					entry["email"] = u
				}
				if u := untrustedText("zoom_registrant_org", jsonString(rm, "org")); u != nil {
					entry["org"] = u
				}
				if u := untrustedText("zoom_registrant_comments", jsonString(rm, "comments")); u != nil {
					entry["comments"] = u
				}
				if joinURL := sanitizeJoinURL(jsonString(rm, "join_url")); joinURL != "" {
					entry["join_url"] = joinURL
				}
				items = append(items, entry)
			}

			nextToken := jsonString(obj, "next_page_token")
			totalRecords := jsonInt64Ptr(obj, "total_records")
			pageNum := jsonInt64Ptr(obj, "page_number")
			pageCount := jsonInt64Ptr(obj, "page_count")
			out := map[string]any{
				"account":         acc.Alias,
				"meeting_id":      idStr,
				"registrants":     items,
				"count":           len(items),
				"next_page_token": nextToken,
				"complete":        computeComplete(nextToken, len(items), totalRecords, pageNum, pageCount),
			}
			if totalRecords != nil {
				out["total_records"] = *totalRecords
			}
			return out, nil
		},
	}
}
