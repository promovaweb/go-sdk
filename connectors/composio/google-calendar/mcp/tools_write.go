package calendarmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

// eventWriteTools returns the isolated "events_write" tool group (requires
// WithEventWrite() + write/delete permission + explicit group "events_write").
func eventWriteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		createEventTool(reg),
		updateEventTool(reg),
		cancelEventTool(reg),
		rsvpEventTool(reg),
	}
}

// formatAttendeePreviewLines lists EVERY attendee without truncation so the
// human reviewer sees every person who will receive an invitation or update.
func formatAttendeePreviewLines(label string, emails []string) []string {
	if len(emails) == 0 {
		return []string{fmt.Sprintf("%s: none", label)}
	}
	lines := []string{fmt.Sprintf("%s (%d):", label, len(emails))}
	for _, e := range emails {
		lines = append(lines, fmt.Sprintf("  - %s", sanitizeIdentifier(e)))
	}
	return lines
}

// parseRFC3339Arg parses and validates a required RFC 3339 timestamp string.
func parseRFC3339Arg(raw, field string) (time.Time, string, error) {
	clean := strings.TrimSpace(raw)
	ts, err := time.Parse(time.RFC3339, clean)
	if err != nil {
		return time.Time{}, "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Invalid RFC 3339 timestamp %q for %q.", sdkmcp.SanitizePreviewLine(raw, 40), field),
			"Pass an RFC 3339 timestamp such as 2027-01-15T14:00:00-03:00.",
		)
	}
	return ts, clean, nil
}

// createEventTool creates a Google Calendar event showing every attendee,
// timezone, recurrence rule, notification policy, and full description in Preview.
func createEventTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_event",
		Description:         "Create a Google Calendar event (isolated events_write group). Shows every attendee, timezone, recurrence, email notification policy, and full description before confirmation.",
		Group:               "events_write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Google Calendar create event", false),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"summary", "start_time", "end_time"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Google Calendar account alias.",
				},
				"calendar_id": map[string]any{
					"type":        "string",
					"description": "Calendar ID (default: primary).",
				},
				"summary": map[string]any{
					"type":        "string",
					"description": "Event title.",
				},
				"start_time": map[string]any{
					"type":        "string",
					"description": "Event start time in RFC 3339 format (for example, 2027-01-15T14:00:00-03:00).",
				},
				"end_time": map[string]any{
					"type":        "string",
					"description": "Event end time in RFC 3339 format (must be after start_time).",
				},
				"timezone": map[string]any{
					"type":        "string",
					"description": "IANA timezone name (default: America/Sao_Paulo).",
				},
				"description": map[string]any{
					"type":        "string",
					"description": "Optional event description.",
				},
				"location": map[string]any{
					"type":        "string",
					"description": "Optional physical address or meeting link.",
				},
				"attendees": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Optional list of attendee email addresses (one bare email per entry).",
				},
				"recurrence": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Optional RFC 5545 recurrence rules (for example, [\"RRULE:FREQ=WEEKLY;COUNT=4\"]).",
				},
				"send_updates": map[string]any{
					"type":        "string",
					"enum":        validSendUpdates,
					"description": "Email notification policy for attendees: all (default), externalOnly, or none.",
				},
			},
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, tz, attendees, err := parseCreateEventArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			calInfo := fetchCalendarPreviewInfo(ctx, acc.Client.cal, in.CalendarID)
			recDesc := "Single one-off event (no recurrence)"
			if len(in.Recurrence) > 0 {
				recDesc = fmt.Sprintf("RECURRING SERIES (%s)", strings.Join(in.Recurrence, "; "))
			}
			lines := []string{
				"Action: Create Google Calendar event",
			}
			lines = append(lines, formatCalendarPreviewLines(in.CalendarID, calInfo)...)
			lines = append(lines,
				fmt.Sprintf("Title: %s", sdkmcp.QuotePreviewLabel(in.Summary)),
				fmt.Sprintf("Start: %s", in.StartDatetime),
				fmt.Sprintf("End: %s", in.EndDatetime),
				fmt.Sprintf("Timezone: %s", tz),
				fmt.Sprintf("Recurrence: %s", recDesc),
				fmt.Sprintf("Location: %s", sdkmcp.QuotePreviewLabel(in.Location)),
				fmt.Sprintf("Email notifications (send_updates): %s", in.SendUpdates),
			)
			lines = append(lines, formatAttendeePreviewLines("Attendees", attendees)...)
			if in.Description != "" {
				lines = append(lines, sdkmcp.FormatPreviewBody("Description", in.Description))
			}
			if len(attendees) > 0 && in.SendUpdates != "none" {
				lines = append(lines, fmt.Sprintf("Effect: Creates the event and emails invitations to %d attendee(s).", len(attendees)))
			} else {
				lines = append(lines, "Effect: Creates the event on Google Calendar.")
			}
			return makePreview(acc, lines...), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			in, _, _, err := parseCreateEventArgs(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.cal.CreateEvent(ctx, in)
			if err != nil {
				return nil, mapWriteError(err, "gcal_find_events")
			}
			ev, err := decodeSingleEvent(res, "")
			if err != nil {
				return nil, err
			}
			out := summarizeEvent(ev)
			out["account"] = acc.Alias
			out["calendar_id"] = in.CalendarID
			return out, nil
		},
	}
}

// parseCreateEventArgs validates create_event arguments.
func parseCreateEventArgs(call sdkmcp.ToolCall) (calendar.CreateEventParams, string, []string, error) {
	calID, err := call.String("calendar_id")
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	if strings.TrimSpace(calID) == "" {
		calID = "primary"
	}
	summary, err := call.RequiredString("summary")
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	rawStart, err := call.RequiredString("start_time")
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	startTS, startStr, err := parseRFC3339Arg(rawStart, "start_time")
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	rawEnd, err := call.RequiredString("end_time")
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	endTS, endStr, err := parseRFC3339Arg(rawEnd, "end_time")
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	if !endTS.After(startTS) {
		return calendar.CreateEventParams{}, "", nil, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"end_time must be after start_time.",
			"Pass an end_time strictly later than start_time.",
		)
	}
	rawTZ, err := call.String("timezone")
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	tz, _, err := validateTimezone(rawTZ)
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	desc, err := call.String("description")
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	loc, err := call.String("location")
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	rawAttendees, err := call.StringSlice("attendees")
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	attendees, err := validateAttendees(rawAttendees)
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	recurrence, err := call.StringSlice("recurrence")
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	rawSendUpdates, err := call.String("send_updates")
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}
	sendUpdates, err := validateSendUpdates(rawSendUpdates)
	if err != nil {
		return calendar.CreateEventParams{}, "", nil, err
	}

	rawAttJSON := make([]json.RawMessage, 0, len(attendees))
	for _, e := range attendees {
		b, _ := json.Marshal(e)
		rawAttJSON = append(rawAttJSON, b)
	}

	return calendar.CreateEventParams{
		CalendarID:    calID,
		Summary:       summary,
		StartDatetime: startStr,
		EndDatetime:   endStr,
		Timezone:      tz,
		Description:   desc,
		Location:      loc,
		Attendees:     rawAttJSON,
		Recurrence:    recurrence,
		SendUpdates:   sendUpdates,
	}, tz, attendees, nil
}

// updateEventTool patches an existing Google Calendar event after pre-reading
// it and verifying ID match.
func updateEventTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_event",
		Description:         "Update an existing Google Calendar event (isolated events_write group). Shows before/after, every attendee, timezone, recurrence, and whether it affects one occurrence or the series.",
		Group:               "events_write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Google Calendar update event", true),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"event_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Google Calendar account alias.",
				},
				"calendar_id": map[string]any{
					"type":        "string",
					"description": "Calendar ID (default: primary).",
				},
				"event_id": map[string]any{
					"type":        "string",
					"description": "Event ID (occurrence ID for a single instance, or master ID for a series).",
				},
				"summary": map[string]any{
					"type":        "string",
					"description": "Optional new title.",
				},
				"start_time": map[string]any{
					"type":        "string",
					"description": "Optional new start time (RFC 3339).",
				},
				"end_time": map[string]any{
					"type":        "string",
					"description": "Optional new end time (RFC 3339).",
				},
				"timezone": map[string]any{
					"type":        "string",
					"description": "Optional IANA timezone name.",
				},
				"description": map[string]any{
					"type":        "string",
					"description": "Optional new description.",
				},
				"location": map[string]any{
					"type":        "string",
					"description": "Optional new location.",
				},
				"attendees": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Optional replacement attendee email list.",
				},
				"recurrence": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Optional replacement recurrence rules.",
				},
				"send_updates": map[string]any{
					"type":        "string",
					"enum":        validSendUpdates,
					"description": "Notification policy: all (default), externalOnly, or none.",
				},
			},
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			upd, err := parseUpdateEventArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			curRes, _, err := acc.Client.cal.GetEvent(ctx, calendar.GetEventParams{
				CalendarID: upd.params.CalendarID,
				EventID:    upd.params.EventID,
			})
			if err != nil {
				return sdkmcp.Preview{}, mapReadError(err)
			}
			cur, err := decodeSingleEvent(curRes, upd.params.EventID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if isOrganizedByOther(cur) && !cur.GuestsCanModify {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"forbidden",
					fmt.Sprintf("This event is organized by %s and guests cannot modify it.", sanitizeIdentifier(cur.Organizer.Email)),
					"Use gcal_rsvp_event to change your attendance response, or ask the organizer to update the event.",
				)
			}
			if err := validateUpdateTimeOrder(upd, cur); err != nil {
				return sdkmcp.Preview{}, err
			}
			calInfo := fetchCalendarPreviewInfo(ctx, acc.Client.cal, upd.params.CalendarID)

			existingEmails := make([]string, 0, len(cur.Attendees))
			for _, a := range cur.Attendees {
				if strings.TrimSpace(a.Email) != "" {
					existingEmails = append(existingEmails, a.Email)
				}
			}

			lines := []string{
				"Action: Update Google Calendar event",
			}
			lines = append(lines, formatCalendarPreviewLines(upd.params.CalendarID, calInfo)...)
			lines = append(lines,
				fmt.Sprintf("Event ID: %s", sanitizeIdentifier(cur.ID)),
				fmt.Sprintf("Event: %s", sdkmcp.QuotePreviewLabel(cur.Summary)),
				fmt.Sprintf("Scope: %s", describeRecurrenceScope(cur)),
			)
			if isOrganizedByOther(cur) {
				lines = append(lines, fmt.Sprintf("WARNING: Event is organized by another person (%s); guestsCanModify is enabled so your edits will update the shared event.", sanitizeIdentifier(cur.Organizer.Email)))
			}
			if upd.hasSummary {
				lines = append(lines, fmt.Sprintf("Title: %s -> %s", sdkmcp.QuotePreviewLabel(cur.Summary), sdkmcp.QuotePreviewLabel(upd.params.Summary)))
			}
			if upd.hasStart {
				lines = append(lines, fmt.Sprintf("Start time: %s -> %s", cur.Start.label(), upd.params.StartTime))
			}
			if upd.hasEnd {
				lines = append(lines, fmt.Sprintf("End time: %s -> %s", cur.End.label(), upd.params.EndTime))
			}
			if upd.hasTimezone {
				lines = append(lines, fmt.Sprintf("Timezone: %s -> %s", sanitizeIdentifier(cur.Start.TimeZone), upd.params.Timezone))
			}
			if upd.hasLocation {
				lines = append(lines, fmt.Sprintf("Location: %s -> %s", sdkmcp.QuotePreviewLabel(cur.Location), sdkmcp.QuotePreviewLabel(upd.params.Location)))
			}
			if upd.hasRecurrence {
				lines = append(lines, fmt.Sprintf("Recurrence: %s -> %s", strings.Join(cur.Recurrence, "; "), strings.Join(upd.params.Recurrence, "; ")))
			}
			lines = append(lines, fmt.Sprintf("Email notifications (send_updates): %s", upd.params.SendUpdates))

			totalNotified := len(existingEmails)
			removedCount := 0
			if upd.hasAttendees {
				added, removed, unchanged := diffAttendees(existingEmails, upd.params.Attendees)
				removedCount = len(removed)
				totalNotified = len(added) + len(removed) + len(unchanged)
				lines = append(lines, formatAttendeePreviewLines("Attendees added", added)...)
				lines = append(lines, formatAttendeePreviewLines("Attendees removed (will receive cancellation)", removed)...)
				lines = append(lines, formatAttendeePreviewLines("Attendees unchanged", unchanged)...)
			} else {
				lines = append(lines, formatAttendeePreviewLines("Affected attendees", existingEmails)...)
			}

			if upd.hasDesc {
				lines = append(lines, sdkmcp.FormatPreviewBody("Current description", cur.Description))
				lines = append(lines, sdkmcp.FormatPreviewBody("New description", upd.params.Description))
			}

			switch {
			case totalNotified > 0 && upd.params.SendUpdates != "none" && removedCount > 0:
				lines = append(lines, fmt.Sprintf("Effect: Updates the event and emails notifications to %d attendee(s) (including cancellation emails to %d removed attendee(s)).", totalNotified, removedCount))
			case totalNotified > 0 && upd.params.SendUpdates != "none":
				lines = append(lines, fmt.Sprintf("Effect: Updates the event and emails change notifications to %d attendee(s).", totalNotified))
			default:
				lines = append(lines, "Effect: Updates the event on Google Calendar.")
			}
			return makePreview(acc, lines...), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			upd, err := parseUpdateEventArgs(call)
			if err != nil {
				return nil, err
			}
			curRes, _, err := acc.Client.cal.GetEvent(ctx, calendar.GetEventParams{
				CalendarID: upd.params.CalendarID,
				EventID:    upd.params.EventID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			cur, err := decodeSingleEvent(curRes, upd.params.EventID)
			if err != nil {
				return nil, err
			}
			if isOrganizedByOther(cur) && !cur.GuestsCanModify {
				return nil, sdkmcp.NewToolError(
					"forbidden",
					fmt.Sprintf("This event is organized by %s and guests cannot modify it.", sanitizeIdentifier(cur.Organizer.Email)),
					"Use gcal_rsvp_event to change your attendance response, or ask the organizer to update the event.",
				)
			}
			if err = validateUpdateTimeOrder(upd, cur); err != nil {
				return nil, err
			}
			res, _, err := acc.Client.cal.PatchEvent(ctx, upd.params)
			if err != nil {
				return nil, mapWriteError(err, "gcal_get_event")
			}
			ev, err := decodeSingleEvent(res, upd.params.EventID)
			if err != nil {
				return nil, err
			}
			out := summarizeEvent(ev)
			out["account"] = acc.Alias
			out["calendar_id"] = upd.params.CalendarID
			return out, nil
		},
	}
}

// parsedUpdateEvent holds validated update_event parameters together with
// explicit flags indicating which fields the caller requested to change.
type parsedUpdateEvent struct {
	// params is the PatchEventParams sent to the Calendar SDK.
	params calendar.PatchEventParams
	// hasSummary reports whether a new summary/title was requested.
	hasSummary bool
	// hasStart reports whether a new start_time was requested.
	hasStart bool
	// startTS is the parsed start_time when hasStart is true.
	startTS time.Time
	// hasEnd reports whether a new end_time was requested.
	hasEnd bool
	// endTS is the parsed end_time when hasEnd is true.
	endTS time.Time
	// hasTimezone reports whether an explicit timezone was requested.
	hasTimezone bool
	// hasDesc reports whether a new description was requested.
	hasDesc bool
	// hasLocation reports whether a new location was requested.
	hasLocation bool
	// hasAttendees reports whether a replacement attendees list was requested.
	hasAttendees bool
	// hasRecurrence reports whether replacement recurrence rules were requested.
	hasRecurrence bool
}

// diffAttendees splits existing and requested attendee lists into added,
// removed, and unchanged slices using case-insensitive email comparison.
func diffAttendees(existing, requested []string) (added, removed, unchanged []string) {
	existingSet := make(map[string]string, len(existing))
	for _, e := range existing {
		existingSet[strings.ToLower(strings.TrimSpace(e))] = e
	}
	reqSet := make(map[string]struct{}, len(requested))
	for _, r := range requested {
		key := strings.ToLower(strings.TrimSpace(r))
		reqSet[key] = struct{}{}
		if _, ok := existingSet[key]; ok {
			unchanged = append(unchanged, r)
		} else {
			added = append(added, r)
		}
	}
	for _, e := range existing {
		key := strings.ToLower(strings.TrimSpace(e))
		if _, ok := reqSet[key]; !ok {
			removed = append(removed, e)
		}
	}
	return added, removed, unchanged
}

// validateUpdateTimeOrder verifies that a partial start_time or end_time update
// remains strictly ordered relative to the event's current opposite boundary.
func validateUpdateTimeOrder(upd parsedUpdateEvent, cur calendarEvent) error {
	if upd.hasStart && !upd.hasEnd {
		if curEnd, ok := cur.End.parsedTime(); ok && !curEnd.After(upd.startTS) {
			return sdkmcp.NewToolError(
				sdkmcp.CodeInvalidArguments,
				"start_time must be before the event's current end_time.",
				"Pass a start_time earlier than the current end_time, or also pass a new end_time.",
			)
		}
	}
	if upd.hasEnd && !upd.hasStart {
		if curStart, ok := cur.Start.parsedTime(); ok && !upd.endTS.After(curStart) {
			return sdkmcp.NewToolError(
				sdkmcp.CodeInvalidArguments,
				"end_time must be after the event's current start_time.",
				"Pass an end_time later than the current start_time, or also pass a new start_time.",
			)
		}
	}
	return nil
}

// parseUpdateEventArgs validates update_event arguments without overriding the
// event's timezone when timezone is omitted.
func parseUpdateEventArgs(call sdkmcp.ToolCall) (parsedUpdateEvent, error) {
	calID, err := call.String("calendar_id")
	if err != nil {
		return parsedUpdateEvent{}, err
	}
	if strings.TrimSpace(calID) == "" {
		calID = "primary"
	}
	eventID, err := call.RequiredString("event_id")
	if err != nil {
		return parsedUpdateEvent{}, err
	}
	summary, err := call.String("summary")
	if err != nil {
		return parsedUpdateEvent{}, err
	}
	rawStart, err := call.String("start_time")
	if err != nil {
		return parsedUpdateEvent{}, err
	}
	var startTS time.Time
	var startStr string
	if strings.TrimSpace(rawStart) != "" {
		startTS, startStr, err = parseRFC3339Arg(rawStart, "start_time")
		if err != nil {
			return parsedUpdateEvent{}, err
		}
	}
	rawEnd, err := call.String("end_time")
	if err != nil {
		return parsedUpdateEvent{}, err
	}
	var endTS time.Time
	var endStr string
	if strings.TrimSpace(rawEnd) != "" {
		endTS, endStr, err = parseRFC3339Arg(rawEnd, "end_time")
		if err != nil {
			return parsedUpdateEvent{}, err
		}
	}
	if !startTS.IsZero() && !endTS.IsZero() && !endTS.After(startTS) {
		return parsedUpdateEvent{}, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "end_time must be after start_time.", "Pass an end_time strictly after start_time.")
	}
	rawTZ, err := call.String("timezone")
	if err != nil {
		return parsedUpdateEvent{}, err
	}
	var tz string
	hasTZ := strings.TrimSpace(rawTZ) != ""
	if hasTZ {
		tz, _, err = validateTimezone(rawTZ)
		if err != nil {
			return parsedUpdateEvent{}, err
		}
	}
	desc, err := call.String("description")
	if err != nil {
		return parsedUpdateEvent{}, err
	}
	loc, err := call.String("location")
	if err != nil {
		return parsedUpdateEvent{}, err
	}
	rawAttendees, err := call.StringSlice("attendees")
	if err != nil {
		return parsedUpdateEvent{}, err
	}
	attendees, err := validateAttendees(rawAttendees)
	if err != nil {
		return parsedUpdateEvent{}, err
	}
	recurrence, err := call.StringSlice("recurrence")
	if err != nil {
		return parsedUpdateEvent{}, err
	}
	rawSendUpdates, err := call.String("send_updates")
	if err != nil {
		return parsedUpdateEvent{}, err
	}
	sendUpdates, err := validateSendUpdates(rawSendUpdates)
	if err != nil {
		return parsedUpdateEvent{}, err
	}

	upd := parsedUpdateEvent{
		params: calendar.PatchEventParams{
			CalendarID:  calID,
			EventID:     eventID,
			Summary:     summary,
			StartTime:   startStr,
			EndTime:     endStr,
			Timezone:    tz,
			Description: desc,
			Location:    loc,
			Attendees:   attendees,
			Recurrence:  recurrence,
			SendUpdates: sendUpdates,
		},
		hasSummary:    strings.TrimSpace(summary) != "",
		hasStart:      !startTS.IsZero(),
		startTS:       startTS,
		hasEnd:        !endTS.IsZero(),
		endTS:         endTS,
		hasTimezone:   hasTZ,
		hasDesc:       strings.TrimSpace(desc) != "",
		hasLocation:   strings.TrimSpace(loc) != "",
		hasAttendees:  len(attendees) > 0,
		hasRecurrence: len(recurrence) > 0,
	}
	if !upd.hasSummary && !upd.hasStart && !upd.hasEnd && !upd.hasTimezone && !upd.hasDesc && !upd.hasLocation && !upd.hasAttendees && !upd.hasRecurrence {
		return parsedUpdateEvent{}, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"update_event requires at least one field to change.",
			"Provide at least one of: summary, start_time, end_time, timezone, description, location, attendees, or recurrence.",
		)
	}
	return upd, nil
}

// cancelEventTool deletes/cancels a Google Calendar event after pre-reading it,
// listing every attendee, and stating whether it cancels one occurrence or the series.
func cancelEventTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "cancel_event",
		Description:         "Cancel (delete) a Google Calendar event (isolated events_write group). Shows every attendee, timezone, and whether it cancels only this occurrence or the entire series.",
		Group:               "events_write",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Google Calendar cancel event", false),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"event_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Google Calendar account alias.",
				},
				"calendar_id": map[string]any{
					"type":        "string",
					"description": "Calendar ID (default: primary).",
				},
				"event_id": map[string]any{
					"type":        "string",
					"description": "Event ID (occurrence ID for one instance, or master ID for the entire series).",
				},
				"send_updates": map[string]any{
					"type":        "string",
					"enum":        validSendUpdates,
					"description": "Notification policy: all (default), externalOnly, or none.",
				},
			},
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			calID, eventID, sendUpdates, err := parseCancelEventArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			curRes, _, err := acc.Client.cal.GetEvent(ctx, calendar.GetEventParams{
				CalendarID: calID,
				EventID:    eventID,
			})
			if err != nil {
				return sdkmcp.Preview{}, mapReadError(err)
			}
			cur, err := decodeSingleEvent(curRes, eventID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if strings.EqualFold(strings.TrimSpace(cur.Status), "cancelled") {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					"This event is already cancelled.",
					"No further cancellation is needed.",
				)
			}
			calInfo := fetchCalendarPreviewInfo(ctx, acc.Client.cal, calID)
			emails := make([]string, 0, len(cur.Attendees))
			for _, a := range cur.Attendees {
				if strings.TrimSpace(a.Email) != "" {
					emails = append(emails, a.Email)
				}
			}
			lines := []string{
				"Action: Cancel (permanently delete) Google Calendar event",
			}
			lines = append(lines, formatCalendarPreviewLines(calID, calInfo)...)
			lines = append(lines,
				fmt.Sprintf("Event ID: %s", sanitizeIdentifier(cur.ID)),
				fmt.Sprintf("Title: %s", sdkmcp.QuotePreviewLabel(cur.Summary)),
				fmt.Sprintf("Time: %s -> %s (tz=%s)", cur.Start.label(), cur.End.label(), sanitizeIdentifier(cur.Start.TimeZone)),
				fmt.Sprintf("Scope: %s", describeRecurrenceScope(cur)),
				fmt.Sprintf("Email notifications (send_updates): %s", sendUpdates),
			)
			if isOrganizedByOther(cur) {
				lines = append(lines,
					fmt.Sprintf("WARNING: Organized by another person (%s) — deleting only removes this event from your calendar and does NOT cancel the meeting for the organizer or other attendees.", sanitizeIdentifier(cur.Organizer.Email)),
					"Effect: Removes this event only from your calendar (use gcal_rsvp_event to decline instead).",
				)
			} else {
				lines = append(lines, formatAttendeePreviewLines("Attendees notified", emails)...)
				lines = append(lines, "Effect: Permanently cancels and removes this event (or series) from Google Calendar.")
			}
			return makePreview(acc, lines...), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			calID, eventID, sendUpdates, err := parseCancelEventArgs(call)
			if err != nil {
				return nil, err
			}
			curRes, _, err := acc.Client.cal.GetEvent(ctx, calendar.GetEventParams{
				CalendarID: calID,
				EventID:    eventID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			cur, err := decodeSingleEvent(curRes, eventID)
			if err != nil {
				return nil, err
			}
			if strings.EqualFold(strings.TrimSpace(cur.Status), "cancelled") {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					"This event is already cancelled.",
					"No further cancellation is needed.",
				)
			}
			if _, _, err := acc.Client.cal.DeleteEvent(ctx, calendar.DeleteEventParams{
				CalendarID:  calID,
				EventID:     eventID,
				SendUpdates: sendUpdates,
			}); err != nil {
				return nil, mapWriteError(err, "gcal_get_event")
			}
			return map[string]any{
				"account":      acc.Alias,
				"calendar_id":  calID,
				"event_id":     eventID,
				"send_updates": sendUpdates,
				"status":       "cancelled",
			}, nil
		},
	}
}

// parseCancelEventArgs validates cancel_event arguments.
func parseCancelEventArgs(call sdkmcp.ToolCall) (string, string, string, error) {
	calID, err := call.String("calendar_id")
	if err != nil {
		return "", "", "", err
	}
	if strings.TrimSpace(calID) == "" {
		calID = "primary"
	}
	eventID, err := call.RequiredString("event_id")
	if err != nil {
		return "", "", "", err
	}
	rawSendUpdates, err := call.String("send_updates")
	if err != nil {
		return "", "", "", err
	}
	sendUpdates, err := validateSendUpdates(rawSendUpdates)
	if err != nil {
		return "", "", "", err
	}
	return calID, eventID, sendUpdates, nil
}

// rsvpEventTool updates the authenticated user's RSVP response on an invitation.
func rsvpEventTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "rsvp_event",
		Description:         "Respond to a Google Calendar invitation (accepted, declined, or tentative) in the isolated events_write group.",
		Group:               "events_write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Google Calendar RSVP", true),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"event_id", "response"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Google Calendar account alias.",
				},
				"calendar_id": map[string]any{
					"type":        "string",
					"description": "Calendar ID (default: primary).",
				},
				"event_id": map[string]any{
					"type":        "string",
					"description": "Invitation event ID.",
				},
				"response": map[string]any{
					"type":        "string",
					"enum":        validRSVPResponses,
					"description": "RSVP response: accepted, declined, or tentative.",
				},
			},
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			calID, eventID, resp, err := parseRSVPArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			curRes, _, err := acc.Client.cal.GetEvent(ctx, calendar.GetEventParams{
				CalendarID: calID,
				EventID:    eventID,
			})
			if err != nil {
				return sdkmcp.Preview{}, mapReadError(err)
			}
			cur, err := decodeSingleEvent(curRes, eventID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			selfAtt, ok := findSelfAttendee(cur)
			if !ok {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					"You are not listed as an attendee on this event and cannot submit an RSVP response.",
					"Verify that you were invited to this event before responding.",
				)
			}
			currentRSVP := strings.TrimSpace(selfAtt.ResponseStatus)
			if currentRSVP == "" {
				currentRSVP = "needsAction"
			}
			calInfo := fetchCalendarPreviewInfo(ctx, acc.Client.cal, calID)
			lines := []string{
				"Action: Respond to Google Calendar invitation (RSVP)",
			}
			lines = append(lines, formatCalendarPreviewLines(calID, calInfo)...)
			lines = append(lines,
				fmt.Sprintf("Event ID: %s", sanitizeIdentifier(cur.ID)),
				fmt.Sprintf("Title: %s", sdkmcp.QuotePreviewLabel(cur.Summary)),
				fmt.Sprintf("Organizer: %s (%s)", sdkmcp.QuotePreviewLabel(cur.Organizer.DisplayName), sanitizeIdentifier(cur.Organizer.Email)),
				fmt.Sprintf("Time: %s -> %s (tz=%s)", cur.Start.label(), cur.End.label(), sanitizeIdentifier(cur.Start.TimeZone)),
				fmt.Sprintf("Scope: %s", describeRecurrenceScope(cur)),
				fmt.Sprintf("RSVP response: %s -> %s", currentRSVP, resp),
				"Effect: Updates your attendance status and notifies the event organizer.",
			)
			return makePreview(acc, lines...), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			calID, eventID, resp, err := parseRSVPArgs(call)
			if err != nil {
				return nil, err
			}
			curRes, _, err := acc.Client.cal.GetEvent(ctx, calendar.GetEventParams{
				CalendarID: calID,
				EventID:    eventID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			cur, err := decodeSingleEvent(curRes, eventID)
			if err != nil {
				return nil, err
			}
			if _, ok := findSelfAttendee(cur); !ok {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					"You are not listed as an attendee on this event and cannot submit an RSVP response.",
					"Verify that you were invited to this event before responding.",
				)
			}
			res, _, err := acc.Client.cal.PatchEvent(ctx, calendar.PatchEventParams{
				CalendarID:   calID,
				EventID:      eventID,
				RsvpResponse: resp,
			})
			if err != nil {
				return nil, mapWriteError(err, "gcal_get_event")
			}
			ev, err := decodeSingleEvent(res, eventID)
			if err != nil {
				return nil, err
			}
			out := summarizeEvent(ev)
			out["account"] = acc.Alias
			out["calendar_id"] = calID
			out["rsvp_response"] = resp
			return out, nil
		},
	}
}

// parseRSVPArgs validates rsvp_event arguments.
func parseRSVPArgs(call sdkmcp.ToolCall) (string, string, string, error) {
	calID, err := call.String("calendar_id")
	if err != nil {
		return "", "", "", err
	}
	if strings.TrimSpace(calID) == "" {
		calID = "primary"
	}
	eventID, err := call.RequiredString("event_id")
	if err != nil {
		return "", "", "", err
	}
	resp, err := call.RequiredString("response")
	if err != nil {
		return "", "", "", err
	}
	if !slices.Contains(validRSVPResponses, resp) {
		return "", "", "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Invalid RSVP response %q.", sdkmcp.SanitizePreviewLine(resp, 40)),
			"Use one of: accepted, declined, tentative.",
		)
	}
	return calID, eventID, resp, nil
}
