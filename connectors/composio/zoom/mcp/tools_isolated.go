package zoommcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

// maskedInputWarning is added to confirmation previews whenever scrubZoomSecrets
// masks part of a user-provided input that will still be sent verbatim to Zoom.
const maskedInputWarning = "WARNING: Sensitive text was masked in this preview for safety, but the original unmasked text will be sent to Zoom."

// anyInputMasked reports whether scrubZoomSecrets alters any of values.
func anyInputMasked(values ...string) bool {
	for _, v := range values {
		if v != "" && scrubZoomSecrets(v) != v {
			return true
		}
	}
	return false
}

// passwordOmittedNotice explains why meeting passcodes and start_url are
// withheld and where the user can view them in Zoom.
const passwordOmittedNotice = "Meeting passcode and host start_url are omitted for security. View the passcode in the Zoom web portal (Meetings > meeting details) or in the Zoom desktop/mobile app."

// meetingTools builds the isolated "meetings" tool group (create_meeting).
func meetingTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		createMeetingTool(reg),
	}
}

// cancelTools builds the isolated "cancel" tool group (cancel_meeting).
func cancelTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		cancelMeetingTool(reg),
	}
}

// deleteRecordingsTools builds the isolated "delete_recordings" tool group.
func deleteRecordingsTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		deleteMeetingRecordingsTool(reg),
	}
}

// createMeetingInput holds validated arguments for zoom_create_meeting.
type createMeetingInput struct {
	// topic is the required meeting title.
	topic string
	// startTime is the optional validated ISO-8601 start time.
	startTime string
	// duration is the optional scheduled duration in minutes.
	duration *int64
	// timezone is the optional validated IANA timezone.
	timezone string
	// agenda is the optional meeting description.
	agenda string
	// meetingType is the Zoom meeting type (1, 2, 3, or 8; default 2).
	meetingType int64
}

// parseCreateMeetingInput extracts and validates all arguments for zoom_create_meeting.
func parseCreateMeetingInput(call sdkmcp.ToolCall) (createMeetingInput, error) {
	topic, err := call.RequiredString("topic")
	if err != nil {
		return createMeetingInput{}, err
	}
	startRaw, err := call.String("start_time")
	if err != nil {
		return createMeetingInput{}, err
	}
	startTime, err := validateStartTime(startRaw)
	if err != nil {
		return createMeetingInput{}, err
	}
	dur, err := validateDurationParam(call)
	if err != nil {
		return createMeetingInput{}, err
	}
	tzRaw, err := call.String("timezone")
	if err != nil {
		return createMeetingInput{}, err
	}
	tz, err := validateTimezoneParam(tzRaw)
	if err != nil {
		return createMeetingInput{}, err
	}
	agenda, err := call.String("agenda")
	if err != nil {
		return createMeetingInput{}, err
	}
	typePtr, err := call.IntPtr("type")
	if err != nil {
		return createMeetingInput{}, err
	}
	mt := int64(2)
	if typePtr != nil {
		switch *typePtr {
		case 1, 2, 3:
			mt = int64(*typePtr)
		case 8:
			return createMeetingInput{}, sdkmcp.NewToolError(
				"invalid_argument",
				"Meeting type 8 (recurring with fixed time) requires a recurrence schedule object, which zoom_create_meeting does not accept.",
				"Use type 2 for a single scheduled meeting or type 3 for a recurring meeting without a fixed time.",
			)
		default:
			return createMeetingInput{}, sdkmcp.NewToolError(
				"invalid_argument",
				fmt.Sprintf("Parameter \"type\" must be 1 (instant), 2 (scheduled), or 3 (recurring no fixed time); got %d.", *typePtr),
				"Use type 2 for a standard scheduled meeting.",
			)
		}
	}
	if mt == 1 && startTime != "" {
		return createMeetingInput{}, sdkmcp.NewToolError(
			"invalid_argument",
			"Instant meetings (type 1) start immediately and cannot be combined with start_time.",
			"Remove start_time for an instant meeting, or use type 2 for a scheduled meeting.",
		)
	}
	return createMeetingInput{
		topic:       strings.TrimSpace(topic),
		startTime:   startTime,
		duration:    dur,
		timezone:    tz,
		agenda:      strings.TrimSpace(agenda),
		meetingType: mt,
	}, nil
}

// meetingTypeLabel returns a readable English label for a Zoom meeting type.
func meetingTypeLabel(mt int64) string {
	switch mt {
	case 1:
		return "instant (1)"
	case 3:
		return "recurring without fixed time (3)"
	case 8:
		return "recurring with fixed time (8)"
	default:
		return "scheduled (2)"
	}
}

// createMeetingTool implements zoom_create_meeting in the isolated meetings group.
func createMeetingTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_meeting",
		Description:         "Creates a new Zoom meeting on the authenticated user's account after full human confirmation. Meeting passcodes and host start_url are never returned.",
		Group:               GroupMeetings,
		Default:             false,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Zoom meeting", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered Zoom account alias (optional when only one account is registered)."},
				"topic":      map[string]any{"type": "string", "description": "Meeting topic/title."},
				"start_time": map[string]any{"type": "string", "description": "Start time in RFC3339 (2027-01-10T14:00:00Z) or local ISO format (2027-01-10T11:00:00)."},
				"duration":   map[string]any{"type": "integer", "minimum": 1, "maximum": 1440, "description": "Scheduled duration in minutes (1 to 1440)."},
				"timezone":   map[string]any{"type": "string", "description": "IANA timezone for start_time (e.g., America/Sao_Paulo)."},
				"agenda":     map[string]any{"type": "string", "description": "Optional meeting agenda or description."},
				"type":       map[string]any{"type": "integer", "enum": []int{1, 2, 3}, "description": "Zoom meeting type: 1 (instant, no start_time), 2 (scheduled, default), or 3 (recurring no fixed time). Type 8 requires recurrence and is not supported here."},
			},
			"required":             []string{"topic"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			in, err := parseCreateMeetingInput(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}

			var b strings.Builder
			fmt.Fprintf(&b, "Create Zoom meeting in account %s\n", formatAccountDisplay(acc))
			fmt.Fprintf(&b, "Topic: %s\n", sdkmcp.QuotePreviewLabel(scrubZoomSecrets(in.topic)))
			fmt.Fprintf(&b, "Type: %s\n", meetingTypeLabel(in.meetingType))
			if in.startTime != "" {
				fmt.Fprintf(&b, "Start time: %s\n", formatMeetingTimeWithWeekday(in.startTime, in.timezone))
			} else {
				b.WriteString("Start time: (Zoom default / immediate)\n")
			}
			if in.duration != nil {
				fmt.Fprintf(&b, "Duration: %d min\n", *in.duration)
			}
			if in.timezone != "" {
				fmt.Fprintf(&b, "Timezone: %s\n", sdkmcp.QuotePreviewLabel(in.timezone))
			}
			if in.agenda != "" {
				fmt.Fprintf(&b, "%s\n", sdkmcp.FormatPreviewBody("Agenda", scrubZoomSecrets(in.agenda)))
			}
			if anyInputMasked(in.topic, in.agenda) {
				b.WriteString(maskedInputWarning + "\n")
			}
			b.WriteString("Security: passcode and host start_url will not be shown in tool responses.")
			return sdkmcp.Preview{Summary: b.String()}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			in, err := parseCreateMeetingInput(call)
			if err != nil {
				return nil, err
			}
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}

			mt := in.meetingType
			verifyHint := "Call zoom_list_upcoming_meetings to check whether the meeting was created before retrying."
			res, _, err := acc.Client.zoom.CreateMeeting(ctx, zoom.CreateMeetingParams{
				UserID:    "me",
				Topic:     in.topic,
				StartTime: in.startTime,
				Duration:  in.duration,
				Timezone:  in.timezone,
				Agenda:    in.agenda,
				Type:      &mt,
			})
			if err != nil {
				return nil, mapWriteError(err, verifyHint)
			}
			obj, err := decodeObject(res.Data)
			if err != nil {
				return nil, newUncertainOutcomeError(
					"Zoom returned an unreadable response after creating the meeting.",
					verifyHint,
				)
			}
			meetingID := jsonIDString(obj, "id")
			if meetingID == "" {
				return nil, newUncertainOutcomeError(
					"Zoom did not return a confirmable meeting ID after creating the meeting.",
					verifyHint,
				)
			}
			respStart := jsonString(obj, "start_time")
			if respStart == "" {
				respStart = in.startTime
			}
			respTZ := jsonString(obj, "timezone")
			if respTZ == "" {
				respTZ = in.timezone
			}
			respTopic := scrubZoomSecrets(jsonString(obj, "topic"))
			if respTopic == "" {
				respTopic = scrubZoomSecrets(in.topic)
			}
			return map[string]any{
				"created":            true,
				"account":            acc.Alias,
				"meeting_id":         meetingID,
				"topic":              respTopic,
				"type":               in.meetingType,
				"start_time":         respStart,
				"start_time_display": formatMeetingTimeWithWeekday(respStart, respTZ),
				"timezone":           respTZ,
				"join_url":           sanitizeJoinURL(jsonString(obj, "join_url")),
				"password_notice":    passwordOmittedNotice,
			}, nil
		},
	}
}

// cancelMeetingInput holds validated arguments for zoom_cancel_meeting.
type cancelMeetingInput struct {
	// meetingID is the parsed numeric Zoom meeting ID.
	meetingID int64
	// meetingIDStr is the canonical decimal string form of meetingID.
	meetingIDStr string
	// occurrenceID optionally scopes cancellation to a single recurring occurrence.
	occurrenceID string
	// cancelMeetingReminder controls whether Zoom emails registered participants (explicitly sent; default false).
	cancelMeetingReminder bool
	// scheduleForReminder controls whether Zoom emails the host and alternative hosts (explicitly sent; default false).
	scheduleForReminder bool
}

// parseCancelMeetingInput extracts and validates all arguments for zoom_cancel_meeting.
func parseCancelMeetingInput(call sdkmcp.ToolCall) (cancelMeetingInput, error) {
	rawID, err := call.RequiredString("meeting_id")
	if err != nil {
		return cancelMeetingInput{}, err
	}
	idNum, idStr, err := validateNumericMeetingID(rawID)
	if err != nil {
		return cancelMeetingInput{}, err
	}
	occRaw, err := call.String("occurrence_id")
	if err != nil {
		return cancelMeetingInput{}, err
	}
	occID, err := validateOccurrenceID("occurrence_id", occRaw, false)
	if err != nil {
		return cancelMeetingInput{}, err
	}
	cancelRem, err := call.BoolPtr("cancel_meeting_reminder")
	if err != nil {
		return cancelMeetingInput{}, err
	}
	schedRem, err := call.BoolPtr("schedule_for_reminder")
	if err != nil {
		return cancelMeetingInput{}, err
	}
	return cancelMeetingInput{
		meetingID:             idNum,
		meetingIDStr:          idStr,
		occurrenceID:          occID,
		cancelMeetingReminder: cancelRem != nil && *cancelRem,
		scheduleForReminder:   schedRem != nil && *schedRem,
	}, nil
}

// cancelMeetingTool implements zoom_cancel_meeting in the isolated cancel group.
func cancelMeetingTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "cancel_meeting",
		Description:         "Cancels (deletes) an existing Zoom meeting after showing the meeting topic, scheduled time, affected registrants, and email notification settings for confirmation.",
		Group:               GroupCancel,
		Default:             false,
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Cancel Zoom meeting", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":                 map[string]any{"type": "string", "description": "Registered Zoom account alias (optional when only one account is registered)."},
				"meeting_id":              map[string]any{"type": "string", "description": "Numeric Zoom meeting ID to cancel."},
				"occurrence_id":           map[string]any{"type": "string", "description": "Optional occurrence ID to cancel only one occurrence of a recurring meeting."},
				"cancel_meeting_reminder": map[string]any{"type": "boolean", "description": "Whether Zoom should email registered participants about the cancellation."},
				"schedule_for_reminder":   map[string]any{"type": "boolean", "description": "Whether Zoom should email the host and alternative hosts about the cancellation."},
			},
			"required":             []string{"meeting_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			in, err := parseCancelMeetingInput(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			current, err := fetchMeetingForPreview(ctx, acc.Client.zoom, in.meetingIDStr)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			regs := fetchRegistrantsSummaryForPreview(ctx, acc.Client.zoom, in.meetingID)

			var b strings.Builder
			fmt.Fprintf(&b, "Cancel Zoom meeting in account %s\n", formatAccountDisplay(acc))
			fmt.Fprintf(&b, "Meeting: %s (ID %s)\n", sdkmcp.QuotePreviewLabel(current.Topic), current.ID)
			fmt.Fprintf(&b, "Scheduled time: %s\n", formatMeetingTimeWithWeekday(current.StartTime, current.Timezone))
			fmt.Fprintf(&b, "Scope: %s\n", describeMeetingScope(current, in.occurrenceID))

			switch {
			case regs.Unknown:
				b.WriteString("Affected registrants: unknown (could not be loaded)\n")
			case regs.Total == 0:
				b.WriteString("Affected registrants: 0\n")
			default:
				truncNote := ""
				if regs.Truncated {
					truncNote = fmt.Sprintf(" (showing first %d of %d)", len(regs.Names), regs.Total)
				}
				fmt.Fprintf(&b, "Affected registrants: %d%s — %s\n", regs.Total, truncNote, strings.Join(regs.Names, ", "))
			}

			if in.cancelMeetingReminder {
				b.WriteString("Registrant email notification: YES (cancel_meeting_reminder=true; Zoom will email registrants)\n")
			} else {
				b.WriteString("Registrant email notification: NO (cancel_meeting_reminder=false; Zoom will not send cancellation emails to registrants)\n")
			}
			if in.scheduleForReminder {
				b.WriteString("Host email notification: YES (schedule_for_reminder=true; Zoom will email the host and alternative hosts)\n")
			} else {
				b.WriteString("Host email notification: NO (schedule_for_reminder=false; Zoom will not notify host/alternative hosts by email)\n")
			}
			b.WriteString("Effect: the meeting will be removed from Zoom and join links will stop working.")
			return sdkmcp.Preview{Summary: b.String()}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			in, err := parseCancelMeetingInput(call)
			if err != nil {
				return nil, err
			}
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			current, err := fetchMeetingForPreview(ctx, acc.Client.zoom, in.meetingIDStr)
			if err != nil {
				return nil, err
			}

			verifyHint := "Call zoom_get_meeting to verify whether the meeting was canceled before retrying."
			cancelRem := in.cancelMeetingReminder
			schedRem := in.scheduleForReminder
			res, _, err := acc.Client.zoom.DeleteMeeting(ctx, zoom.DeleteMeetingParams{
				MeetingID:             in.meetingIDStr,
				OccurrenceID:          in.occurrenceID,
				CancelMeetingReminder: &cancelRem,
				ScheduleForReminder:   &schedRem,
			})
			if err != nil {
				return nil, mapWriteError(err, verifyHint)
			}
			if err := verifyDeleteOrUpdateConfirmed(res.Data, "cancel_meeting", in.meetingIDStr, verifyHint); err != nil {
				return nil, err
			}

			return map[string]any{
				"canceled":                true,
				"account":                 acc.Alias,
				"meeting_id":              in.meetingIDStr,
				"topic":                   current.Topic,
				"scope":                   describeMeetingScope(current, in.occurrenceID),
				"cancel_meeting_reminder": in.cancelMeetingReminder,
				"schedule_for_reminder":   in.scheduleForReminder,
			}, nil
		},
	}
}

// deleteRecordingsInput holds validated arguments for zoom_delete_meeting_recordings.
type deleteRecordingsInput struct {
	// meetingID is the validated Zoom meeting ID or UUID.
	meetingID string
	// action is either "trash" (default, 30-day Zoom trash) or "delete" (permanent).
	action string
}

// parseDeleteRecordingsInput extracts and validates all arguments for zoom_delete_meeting_recordings.
func parseDeleteRecordingsInput(call sdkmcp.ToolCall) (deleteRecordingsInput, error) {
	rawID, err := call.RequiredString("meeting_id")
	if err != nil {
		return deleteRecordingsInput{}, err
	}
	idStr, err := validateMeetingID(rawID)
	if err != nil {
		return deleteRecordingsInput{}, err
	}
	actionRaw, err := call.String("action")
	if err != nil {
		return deleteRecordingsInput{}, err
	}
	action := strings.ToLower(strings.TrimSpace(actionRaw))
	if action == "" {
		action = "trash"
	}
	if action != "trash" && action != "delete" {
		return deleteRecordingsInput{}, sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter \"action\" must be \"trash\" or \"delete\" (got %q).", actionRaw),
			"Use \"trash\" (default, recoverable in Zoom trash for 30 days) or \"delete\" (permanent, irreversible).",
		)
	}
	return deleteRecordingsInput{
		meetingID: idStr,
		action:    action,
	}, nil
}

// deleteMeetingRecordingsTool implements zoom_delete_meeting_recordings in the
// isolated delete_recordings group.
func deleteMeetingRecordingsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_meeting_recordings",
		Description:         "Moves a meeting's cloud recordings to Zoom trash (default, recoverable for 30 days) or permanently deletes them after listing every affected file for confirmation.",
		Group:               GroupDeleteRecordings,
		Default:             false,
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Delete Zoom cloud recordings", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered Zoom account alias (optional when only one account is registered)."},
				"meeting_id": map[string]any{"type": "string", "description": "Zoom meeting ID or UUID whose cloud recordings will be deleted."},
				"action":     map[string]any{"type": "string", "enum": []string{"trash", "delete"}, "description": "Delete mode: \"trash\" (default, moves recordings to Zoom trash where they can be recovered for 30 days) or \"delete\" (permanent, irreversible deletion)."},
			},
			"required":             []string{"meeting_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			in, err := parseDeleteRecordingsInput(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rec, err := fetchRecordingsForPreview(ctx, acc.Client.zoom, in.meetingID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}

			var b strings.Builder
			fmt.Fprintf(&b, "Delete Zoom cloud recordings in account %s\n", formatAccountDisplay(acc))
			fmt.Fprintf(&b, "Meeting: %s (ID %s)\n", sdkmcp.QuotePreviewLabel(rec.Topic), rec.ID)
			fmt.Fprintf(&b, "Recorded at: %s\n", formatMeetingTimeWithWeekday(rec.StartTime, rec.Timezone))
			if in.action == "delete" {
				b.WriteString("Action: PERMANENT DELETE (action=delete; irreversible, files cannot be recovered)\n")
			} else {
				b.WriteString("Action: Move to Zoom trash (action=trash; recoverable in Zoom trash for 30 days before permanent deletion)\n")
			}
			fmt.Fprintf(&b, "Files affected: %d file(s), total %s\n", len(rec.Files), formatBytes(rec.TotalSize))
			for _, f := range rec.Files {
				kind := f.RecordingType
				if kind == "" {
					kind = f.FileType
				}
				ext := f.FileExtension
				if ext == "" {
					ext = f.FileType
				}
				fmt.Fprintf(&b, "- %s (%s, %s)\n", sdkmcp.QuotePreviewLabel(kind), sdkmcp.QuotePreviewLabel(ext), formatBytes(f.FileSize))
			}
			return sdkmcp.Preview{Summary: strings.TrimRight(b.String(), "\n")}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			in, err := parseDeleteRecordingsInput(call)
			if err != nil {
				return nil, err
			}
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rec, err := fetchRecordingsForPreview(ctx, acc.Client.zoom, in.meetingID)
			if err != nil {
				return nil, err
			}

			verifyHint := "Call zoom_get_meeting_recordings to verify whether the cloud recordings were removed before retrying."
			res, _, err := acc.Client.zoom.DeleteMeetingRecordings(ctx, zoom.DeleteMeetingRecordingsParams{
				MeetingID: in.meetingID,
				Action:    in.action,
			})
			if err != nil {
				return nil, mapWriteError(err, verifyHint)
			}
			if err := verifyDeleteOrUpdateConfirmed(res.Data, "delete_meeting_recordings", in.meetingID, verifyHint); err != nil {
				return nil, err
			}

			return map[string]any{
				"deleted":       true,
				"account":       acc.Alias,
				"meeting_id":    rec.ID,
				"topic":         rec.Topic,
				"action":        in.action,
				"files_removed": len(rec.Files),
				"total_size":    rec.TotalSize,
			}, nil
		},
	}
}
