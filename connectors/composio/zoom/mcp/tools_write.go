package zoommcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

// writeTools builds the optional "write" tool group (disabled by default;
// enabled by the operator via WithGroups(GroupWrite) + WithPermissions(PermissionWrite)).
func writeTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		updateMeetingTool(reg),
		addMeetingRegistrantTool(reg),
	}
}

// updateMeetingInput holds validated arguments for zoom_update_meeting.
type updateMeetingInput struct {
	// meetingID is the parsed numeric Zoom meeting ID.
	meetingID int64
	// meetingIDStr is the canonical decimal string form of meetingID.
	meetingIDStr string
	// topic is the requested new meeting topic.
	topic string
	// hasTopic reports whether a non-empty topic was provided.
	hasTopic bool
	// startTime is the validated ISO-8601 start time.
	startTime string
	// hasStartTime reports whether a start_time was provided.
	hasStartTime bool
	// duration is the optional requested duration in minutes.
	duration *int64
	// timezone is the validated IANA timezone.
	timezone string
	// hasTimezone reports whether a timezone was provided.
	hasTimezone bool
	// agenda is the requested new meeting agenda.
	agenda string
	// hasAgenda reports whether a non-empty agenda was provided.
	hasAgenda bool
	// occurrenceID optionally scopes the update to a single recurring occurrence.
	occurrenceID string
}

// parseUpdateMeetingInput extracts and validates all arguments for zoom_update_meeting.
func parseUpdateMeetingInput(call sdkmcp.ToolCall) (updateMeetingInput, error) {
	rawID, err := call.RequiredString("meeting_id")
	if err != nil {
		return updateMeetingInput{}, err
	}
	idNum, idStr, err := validateNumericMeetingID(rawID)
	if err != nil {
		return updateMeetingInput{}, err
	}

	topic, err := call.String("topic")
	if err != nil {
		return updateMeetingInput{}, err
	}
	startRaw, err := call.String("start_time")
	if err != nil {
		return updateMeetingInput{}, err
	}
	startTime, err := validateStartTime(startRaw)
	if err != nil {
		return updateMeetingInput{}, err
	}
	dur, err := validateDurationParam(call)
	if err != nil {
		return updateMeetingInput{}, err
	}
	tzRaw, err := call.String("timezone")
	if err != nil {
		return updateMeetingInput{}, err
	}
	tz, err := validateTimezoneParam(tzRaw)
	if err != nil {
		return updateMeetingInput{}, err
	}
	agenda, err := call.String("agenda")
	if err != nil {
		return updateMeetingInput{}, err
	}
	occRaw, err := call.String("occurrence_id")
	if err != nil {
		return updateMeetingInput{}, err
	}
	occID, err := validateOccurrenceID("occurrence_id", occRaw, false)
	if err != nil {
		return updateMeetingInput{}, err
	}

	in := updateMeetingInput{
		meetingID:    idNum,
		meetingIDStr: idStr,
		topic:        strings.TrimSpace(topic),
		hasTopic:     strings.TrimSpace(topic) != "",
		startTime:    startTime,
		hasStartTime: startTime != "",
		duration:     dur,
		timezone:     tz,
		hasTimezone:  tz != "",
		agenda:       strings.TrimSpace(agenda),
		hasAgenda:    strings.TrimSpace(agenda) != "",
		occurrenceID: occID,
	}
	if !in.hasTopic && !in.hasStartTime && in.duration == nil && !in.hasTimezone && !in.hasAgenda {
		return updateMeetingInput{}, sdkmcp.NewToolError(
			"invalid_argument",
			"At least one field to update (topic, start_time, duration, timezone, or agenda) is required.",
			"Provide one or more fields to modify.",
		)
	}
	return in, nil
}

// computeMeetingDiff verifies that at least one requested field differs from
// the current meeting and returns the list of changed field names.
func computeMeetingDiff(current meetingPreviewInfo, in updateMeetingInput) ([]string, error) {
	var changed []string
	if in.hasTopic && in.topic != current.Topic {
		changed = append(changed, "topic")
	}
	if in.hasStartTime && in.startTime != current.StartTime {
		changed = append(changed, "start_time")
	}
	if in.duration != nil && (!current.HasDuration || *in.duration != current.Duration) {
		changed = append(changed, "duration")
	}
	if in.hasTimezone && in.timezone != current.Timezone {
		changed = append(changed, "timezone")
	}
	if in.hasAgenda && in.agenda != current.Agenda {
		changed = append(changed, "agenda")
	}
	if len(changed) == 0 {
		return nil, sdkmcp.NewToolError(
			"invalid_argument",
			"All requested fields already match the current Zoom meeting values.",
			"Change at least one field before calling zoom_update_meeting.",
		)
	}
	return changed, nil
}

// describeMeetingScope describes whether an update or cancellation affects a
// single occurrence or the entire recurring series.
func describeMeetingScope(current meetingPreviewInfo, occurrenceID string) string {
	if current.IsRecurring {
		if occurrenceID != "" {
			return fmt.Sprintf("single occurrence (%s) of a recurring meeting", sdkmcp.QuotePreviewLabel(scrubZoomSecrets(occurrenceID)))
		}
		return "entire recurring series (all occurrences)"
	}
	if occurrenceID != "" {
		return fmt.Sprintf("occurrence %s", sdkmcp.QuotePreviewLabel(scrubZoomSecrets(occurrenceID)))
	}
	return "scheduled meeting"
}

// updateMeetingTool implements zoom_update_meeting in the write group.
func updateMeetingTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_meeting",
		Description:         "Updates specific fields of an existing Zoom meeting (topic, start_time, duration, timezone, or agenda) after reading the current meeting and confirming before/after changes.",
		Group:               GroupWrite,
		Default:             false,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update Zoom meeting", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":       map[string]any{"type": "string", "description": "Registered Zoom account alias (optional when only one account is registered)."},
				"meeting_id":    map[string]any{"type": "string", "description": "Numeric Zoom meeting ID to update."},
				"topic":         map[string]any{"type": "string", "description": "New meeting topic."},
				"start_time":    map[string]any{"type": "string", "description": "New start time in RFC3339 (2027-01-10T14:00:00Z) or local ISO format (2027-01-10T11:00:00)."},
				"duration":      map[string]any{"type": "integer", "minimum": 1, "maximum": 1440, "description": "New meeting duration in minutes (1 to 1440)."},
				"timezone":      map[string]any{"type": "string", "description": "New IANA timezone (e.g., America/Sao_Paulo). Preserves the current meeting timezone when omitted."},
				"agenda":        map[string]any{"type": "string", "description": "New meeting agenda/description."},
				"occurrence_id": map[string]any{"type": "string", "description": "Optional occurrence ID to update only a single occurrence of a recurring meeting."},
			},
			"required":             []string{"meeting_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			in, err := parseUpdateMeetingInput(call)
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
			if _, err := computeMeetingDiff(current, in); err != nil {
				return sdkmcp.Preview{}, err
			}

			effectiveTZ := current.Timezone
			if in.hasTimezone {
				effectiveTZ = in.timezone
			}

			var b strings.Builder
			fmt.Fprintf(&b, "Update Zoom meeting in account %s\n", formatAccountDisplay(acc))
			fmt.Fprintf(&b, "Meeting: %s (ID %s)\n", sdkmcp.QuotePreviewLabel(current.Topic), current.ID)
			fmt.Fprintf(&b, "Scope: %s\n", describeMeetingScope(current, in.occurrenceID))
			if current.StartTime != "" && !in.hasStartTime {
				fmt.Fprintf(&b, "Current start time: %s\n", formatMeetingTimeWithWeekday(current.StartTime, current.Timezone))
			}
			b.WriteString("Changes (before -> after):\n")
			if in.hasTopic {
				fmt.Fprintf(&b, "- Topic: %s -> %s\n", sdkmcp.QuotePreviewLabel(current.Topic), sdkmcp.QuotePreviewLabel(scrubZoomSecrets(in.topic)))
			}
			if in.hasStartTime {
				fmt.Fprintf(&b, "- Start time: %s -> %s\n",
					formatMeetingTimeWithWeekday(current.StartTime, current.Timezone),
					formatMeetingTimeWithWeekday(in.startTime, effectiveTZ))
			}
			if in.duration != nil {
				beforeDur := "(not set)"
				if current.HasDuration {
					beforeDur = fmt.Sprintf("%d min", current.Duration)
				}
				fmt.Fprintf(&b, "- Duration: %s -> %d min\n", beforeDur, *in.duration)
			}
			if in.hasTimezone {
				beforeTZ := "(not set)"
				if current.Timezone != "" {
					beforeTZ = sdkmcp.QuotePreviewLabel(scrubZoomSecrets(current.Timezone))
				}
				fmt.Fprintf(&b, "- Timezone: %s -> %s\n", beforeTZ, sdkmcp.QuotePreviewLabel(in.timezone))
			} else if current.Timezone != "" {
				fmt.Fprintf(&b, "- Timezone preserved: %s\n", sdkmcp.QuotePreviewLabel(scrubZoomSecrets(current.Timezone)))
			}
			if in.hasAgenda {
				fmt.Fprintf(&b, "%s\n", sdkmcp.FormatPreviewBody("Current agenda", current.Agenda))
				fmt.Fprintf(&b, "%s\n", sdkmcp.FormatPreviewBody("New agenda", scrubZoomSecrets(in.agenda)))
			}
			if anyInputMasked(in.topic, in.agenda) {
				b.WriteString(maskedInputWarning + "\n")
			}
			return sdkmcp.Preview{Summary: strings.TrimRight(b.String(), "\n")}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			in, err := parseUpdateMeetingInput(call)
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
			changed, err := computeMeetingDiff(current, in)
			if err != nil {
				return nil, err
			}

			effectiveTZ := current.Timezone
			if in.hasTimezone {
				effectiveTZ = in.timezone
			}

			params := zoom.UpdateMeetingParams{
				MeetingID:    in.meetingID,
				OccurrenceID: in.occurrenceID,
				Timezone:     effectiveTZ,
			}
			if in.hasTopic {
				params.Topic = in.topic
			}
			if in.hasStartTime {
				params.StartTime = in.startTime
			}
			if in.duration != nil {
				params.Duration = in.duration
			}
			if in.hasAgenda {
				params.Agenda = in.agenda
			}

			verifyHint := "Call zoom_get_meeting to verify whether the meeting changes were applied before retrying."
			res, _, err := acc.Client.zoom.UpdateMeeting(ctx, params)
			if err != nil {
				return nil, mapWriteError(err, verifyHint)
			}
			if err := verifyDeleteOrUpdateConfirmed(res.Data, "update_meeting", in.meetingIDStr, verifyHint); err != nil {
				return nil, err
			}

			finalTopic := current.Topic
			if in.hasTopic {
				finalTopic = scrubZoomSecrets(in.topic)
			}
			finalStart := current.StartTime
			if in.hasStartTime {
				finalStart = in.startTime
			}
			return map[string]any{
				"updated":            true,
				"account":            acc.Alias,
				"meeting_id":         in.meetingIDStr,
				"topic":              finalTopic,
				"scope":              describeMeetingScope(current, in.occurrenceID),
				"start_time":         finalStart,
				"start_time_display": formatMeetingTimeWithWeekday(finalStart, effectiveTZ),
				"timezone":           effectiveTZ,
				"changed_fields":     changed,
			}, nil
		},
	}
}

// addRegistrantInput holds validated arguments for zoom_add_meeting_registrant.
type addRegistrantInput struct {
	// meetingID is the parsed numeric Zoom meeting ID.
	meetingID int64
	// meetingIDStr is the canonical decimal string form of meetingID.
	meetingIDStr string
	// firstName is the registrant's first name.
	firstName string
	// lastName is the registrant's last name.
	lastName string
	// email is the validated registrant email address.
	email string
	// org is the optional registrant organization.
	org string
	// jobTitle is the optional registrant job title.
	jobTitle string
	// comments holds optional registrant questions or comments.
	comments string
	// autoApprove optionally overrides manual registration approval.
	autoApprove *bool
	// occurrenceIDs optionally limits registration to specific recurring occurrences.
	occurrenceIDs string
}

// parseAddRegistrantInput extracts and validates all arguments for zoom_add_meeting_registrant.
func parseAddRegistrantInput(call sdkmcp.ToolCall) (addRegistrantInput, error) {
	rawID, err := call.RequiredString("meeting_id")
	if err != nil {
		return addRegistrantInput{}, err
	}
	idNum, idStr, err := validateNumericMeetingID(rawID)
	if err != nil {
		return addRegistrantInput{}, err
	}
	firstName, err := call.RequiredString("first_name")
	if err != nil {
		return addRegistrantInput{}, err
	}
	lastName, err := call.RequiredString("last_name")
	if err != nil {
		return addRegistrantInput{}, err
	}
	rawEmail, err := call.RequiredString("email")
	if err != nil {
		return addRegistrantInput{}, err
	}
	email, err := validateSingleEmail("email", rawEmail)
	if err != nil {
		return addRegistrantInput{}, err
	}
	org, err := call.String("org")
	if err != nil {
		return addRegistrantInput{}, err
	}
	jobTitle, err := call.String("job_title")
	if err != nil {
		return addRegistrantInput{}, err
	}
	comments, err := call.String("comments")
	if err != nil {
		return addRegistrantInput{}, err
	}
	autoApprove, err := call.BoolPtr("auto_approve")
	if err != nil {
		return addRegistrantInput{}, err
	}
	occRaw, err := call.String("occurrence_ids")
	if err != nil {
		return addRegistrantInput{}, err
	}
	occIDs, err := validateOccurrenceID("occurrence_ids", occRaw, true)
	if err != nil {
		return addRegistrantInput{}, err
	}

	return addRegistrantInput{
		meetingID:     idNum,
		meetingIDStr:  idStr,
		firstName:     strings.TrimSpace(firstName),
		lastName:      strings.TrimSpace(lastName),
		email:         email,
		org:           strings.TrimSpace(org),
		jobTitle:      strings.TrimSpace(jobTitle),
		comments:      strings.TrimSpace(comments),
		autoApprove:   autoApprove,
		occurrenceIDs: occIDs,
	}, nil
}

// addMeetingRegistrantTool implements zoom_add_meeting_registrant in the write group.
func addMeetingRegistrantTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "add_meeting_registrant",
		Description:         "Registers a participant for an existing Zoom meeting after showing the meeting topic, time, and registrant details for confirmation.",
		Group:               GroupWrite,
		Default:             false,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Add Zoom meeting registrant", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":        map[string]any{"type": "string", "description": "Registered Zoom account alias (optional when only one account is registered)."},
				"meeting_id":     map[string]any{"type": "string", "description": "Numeric Zoom meeting ID."},
				"first_name":     map[string]any{"type": "string", "description": "Registrant first name."},
				"last_name":      map[string]any{"type": "string", "description": "Registrant last name."},
				"email":          map[string]any{"type": "string", "description": "Registrant email address."},
				"org":            map[string]any{"type": "string", "description": "Optional registrant organization."},
				"job_title":      map[string]any{"type": "string", "description": "Optional registrant job title."},
				"comments":       map[string]any{"type": "string", "description": "Optional questions or comments from the registrant."},
				"auto_approve":   map[string]any{"type": "boolean", "description": "Whether to automatically approve the registration when manual approval is configured."},
				"occurrence_ids": map[string]any{"type": "string", "description": "Optional comma-separated list of recurring meeting occurrence IDs."},
			},
			"required":             []string{"meeting_id", "first_name", "last_name", "email"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			in, err := parseAddRegistrantInput(call)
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

			fullName := sdkmcp.QuotePreviewLabel(scrubZoomSecrets(in.firstName + " " + in.lastName))
			var b strings.Builder
			fmt.Fprintf(&b, "Register participant in Zoom meeting (account %s)\n", formatAccountDisplay(acc))
			fmt.Fprintf(&b, "Meeting: %s (ID %s)\n", sdkmcp.QuotePreviewLabel(current.Topic), current.ID)
			fmt.Fprintf(&b, "Scheduled time: %s\n", formatMeetingTimeWithWeekday(current.StartTime, current.Timezone))
			fmt.Fprintf(&b, "Registrant: %s <%s>\n", fullName, in.email)
			if in.org != "" {
				fmt.Fprintf(&b, "Organization: %s\n", sdkmcp.QuotePreviewLabel(scrubZoomSecrets(in.org)))
			}
			if in.jobTitle != "" {
				fmt.Fprintf(&b, "Job title: %s\n", sdkmcp.QuotePreviewLabel(scrubZoomSecrets(in.jobTitle)))
			}
			if in.autoApprove != nil {
				fmt.Fprintf(&b, "Auto-approve: %t\n", *in.autoApprove)
			}
			if in.occurrenceIDs != "" {
				fmt.Fprintf(&b, "Occurrences: %s\n", sdkmcp.QuotePreviewLabel(scrubZoomSecrets(in.occurrenceIDs)))
			}
			if in.comments != "" {
				fmt.Fprintf(&b, "%s\n", sdkmcp.FormatPreviewBody("Comments", scrubZoomSecrets(in.comments)))
			}
			if anyInputMasked(in.firstName, in.lastName, in.org, in.jobTitle, in.occurrenceIDs, in.comments) {
				b.WriteString(maskedInputWarning + "\n")
			}
			fmt.Fprintf(&b, "Email notice: Zoom may send a confirmation email with a personal join link to %s.", in.email)
			return sdkmcp.Preview{Summary: b.String()}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			in, err := parseAddRegistrantInput(call)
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

			verifyHint := "Call zoom_list_meeting_registrants to check whether the participant was already registered before retrying."
			res, _, err := acc.Client.zoom.AddMeetingRegistrant(ctx, zoom.AddMeetingRegistrantParams{
				MeetingID:     in.meetingID,
				FirstName:     in.firstName,
				LastName:      in.lastName,
				Email:         in.email,
				Org:           in.org,
				JobTitle:      in.jobTitle,
				Comments:      in.comments,
				AutoApprove:   in.autoApprove,
				OccurrenceIDs: in.occurrenceIDs,
			})
			if err != nil {
				return nil, mapWriteError(err, verifyHint)
			}
			obj, err := decodeObject(res.Data)
			if err != nil {
				return nil, newUncertainOutcomeError(
					"Zoom returned an unreadable response after adding the meeting registrant.",
					verifyHint,
				)
			}
			regID := jsonIDString(obj, "registrant_id", "id")
			if regID == "" {
				return nil, newUncertainOutcomeError(
					"Zoom did not return a confirmable registrant_id after adding the registrant.",
					verifyHint,
				)
			}
			if respMID := jsonIDString(obj, "meeting_id"); respMID != "" && !idMatches(in.meetingIDStr, respMID) {
				return nil, newUncertainOutcomeError(
					"Zoom returned a different meeting_id than requested after adding the registrant.",
					verifyHint,
				)
			}
			return map[string]any{
				"registered":    true,
				"account":       acc.Alias,
				"meeting_id":    in.meetingIDStr,
				"meeting_topic": current.Topic,
				"registrant_id": regID,
				"name":          scrubZoomSecrets(in.firstName + " " + in.lastName),
				"email":         in.email,
				"join_url":      sanitizeJoinURL(jsonString(obj, "join_url")),
			}, nil
		},
	}
}
