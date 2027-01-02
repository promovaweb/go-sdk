package calendarmcp

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

// defaultTools returns the 9 read-only tools enabled in the default profile.
func defaultTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		listAccountsTool(reg),
		listCalendarsTool(reg),
		getTodayEventsTool(reg, cfg),
		getWeekEventsTool(reg, cfg),
		findEventsTool(reg),
		getEventTool(reg),
		findFreeSlotsTool(reg, cfg),
		listPendingInvitesTool(reg, cfg),
		listEventInstancesTool(reg),
	}
}

// boolPtr returns a pointer to v.
func boolPtr(v bool) *bool { return &v }

// int64Ptr returns a pointer to v.
func int64Ptr(v int64) *int64 { return &v }

// listAccountsTool lists registered Google Calendar accounts without credentials.
func listAccountsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Description: "List the Google Calendar accounts configured for the current user without exposing credentials.",
		Group:       "accounts",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Google Calendar read query"),
		InputSchema: mustSchema(map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		}),
		Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
			return map[string]any{
				"accounts": reg.List(call.Identity.Subject),
			}, nil
		},
	}
}

// listCalendarsTool lists all Google Calendars accessible by the connected account.
func listCalendarsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_calendars",
		Description: "List Google Calendars accessible by the connected account with ID, summary, timezone, and access role.",
		Group:       "calendars",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Google Calendar read query"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Google Calendar account alias.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxListLimit,
					"description": "Maximum calendars to return (1 to 50, default 25).",
				},
				"page_token": map[string]any{
					"type":        "string",
					"description": "Optional pagination token from a previous call.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveLimit(call)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.cal.ListCalendars(ctx, calendar.ListCalendarsParams{
				MaxResults: int64Ptr(limit),
				PageToken:  pageToken,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			type calItem struct {
				ID          string `json:"id"`
				Summary     string `json:"summary"`
				TimeZone    string `json:"timeZone"`
				AccessRole  string `json:"accessRole"`
				Primary     bool   `json:"primary"`
				Description string `json:"description"`
			}
			var env struct {
				Items         []calItem `json:"items"`
				NextPageToken string    `json:"nextPageToken"`
			}
			if err := res.Decode(&env); err != nil {
				return nil, sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "Failed to decode calendar list response.", "Try again.")
			}
			items := make([]map[string]any, 0, len(env.Items))
			for _, c := range env.Items {
				items = append(items, map[string]any{
					"id":          c.ID,
					"summary":     untrustedSafe("calendar_summary", c.Summary),
					"description": untrustedSafe("calendar_description", c.Description),
					"timezone":    c.TimeZone,
					"access_role": c.AccessRole,
					"primary":     c.Primary,
				})
			}
			return map[string]any{
				"account":         acc.Alias,
				"complete":        strings.TrimSpace(env.NextPageToken) == "",
				"next_page_token": env.NextPageToken,
				"items":           items,
			}, nil
		},
	}
}

// fetchWindowEvents fetches expanded single events in [start, end] and detects conflicts.
func fetchWindowEvents(ctx context.Context, acc resolvedAccount, calID string, start, end time.Time, tz string) (map[string]any, error) {
	if strings.TrimSpace(calID) == "" {
		calID = "primary"
	}
	res, _, err := acc.Client.cal.ListEvents(ctx, calendar.ListEventsParams{
		CalendarID:   calID,
		TimeMin:      start.Format(time.RFC3339),
		TimeMax:      end.Format(time.RFC3339),
		TimeZone:     tz,
		SingleEvents: boolPtr(true),
		OrderBy:      "startTime",
		MaxResults:   int64Ptr(maxListLimit),
	})
	if err != nil {
		return nil, mapReadError(err)
	}
	env, err := decodeEventList(res)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(env.Items))
	for _, ev := range env.Items {
		items = append(items, summarizeEvent(ev))
	}
	conflicts := detectConflicts(env.Items)
	return map[string]any{
		"account":         acc.Alias,
		"calendar_id":     calID,
		"timezone":        tz,
		"window_start":    start.Format(time.RFC3339),
		"window_end":      end.Format(time.RFC3339),
		"complete":        strings.TrimSpace(env.NextPageToken) == "",
		"next_page_token": env.NextPageToken,
		"conflict_count":  len(conflicts),
		"conflicts":       conflicts,
		"items":           items,
	}, nil
}

// getTodayEventsTool lists today's events in America/Sao_Paulo (or requested timezone) with conflicts.
func getTodayEventsTool(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_today_events",
		Description: "List today's events on Google Calendar (default timezone America/Sao_Paulo) and highlight overlapping conflicts.",
		Group:       "events",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Google Calendar read query"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Google Calendar account alias.",
				},
				"calendar_id": map[string]any{
					"type":        "string",
					"description": "Calendar ID (default: primary).",
				},
				"timezone": map[string]any{
					"type":        "string",
					"description": "IANA timezone name (default: America/Sao_Paulo).",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			calID, err := call.String("calendar_id")
			if err != nil {
				return nil, err
			}
			rawTZ, err := call.String("timezone")
			if err != nil {
				return nil, err
			}
			tz, loc, err := validateTimezone(rawTZ)
			if err != nil {
				return nil, err
			}
			now := cfg.now().In(loc)
			start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
			end := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, loc)
			return fetchWindowEvents(ctx, acc, calID, start, end, tz)
		},
	}
}

// getWeekEventsTool lists the next 7 days of events with overlapping conflict detection.
func getWeekEventsTool(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_week_events",
		Description: "List events for the next 7 days on Google Calendar (default timezone America/Sao_Paulo) and detect overlapping conflicts.",
		Group:       "events",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Google Calendar read query"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Google Calendar account alias.",
				},
				"calendar_id": map[string]any{
					"type":        "string",
					"description": "Calendar ID (default: primary).",
				},
				"timezone": map[string]any{
					"type":        "string",
					"description": "IANA timezone name (default: America/Sao_Paulo).",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			calID, err := call.String("calendar_id")
			if err != nil {
				return nil, err
			}
			rawTZ, err := call.String("timezone")
			if err != nil {
				return nil, err
			}
			tz, loc, err := validateTimezone(rawTZ)
			if err != nil {
				return nil, err
			}
			now := cfg.now().In(loc)
			start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
			end := start.AddDate(0, 0, 7).Add(-time.Second)
			return fetchWindowEvents(ctx, acc, calID, start, end, tz)
		},
	}
}

// findEventsTool searches events by free-text query and optional date range.
func findEventsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "find_events",
		Description: "Search Google Calendar events by query text and optional date window.",
		Group:       "events",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Google Calendar read query"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Google Calendar account alias.",
				},
				"calendar_id": map[string]any{
					"type":        "string",
					"description": "Calendar ID (default: primary).",
				},
				"query": map[string]any{
					"type":        "string",
					"description": "Optional search text matching title, description, location, or attendee.",
				},
				"start_date": map[string]any{
					"type":        "string",
					"description": "Optional inclusive start date (YYYY-MM-DD).",
				},
				"end_date": map[string]any{
					"type":        "string",
					"description": "Optional inclusive end date (YYYY-MM-DD).",
				},
				"timezone": map[string]any{
					"type":        "string",
					"description": "IANA timezone name (default: America/Sao_Paulo).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxListLimit,
					"description": "Maximum events to return (1 to 50, default 25).",
				},
				"page_token": map[string]any{
					"type":        "string",
					"description": "Optional pagination token.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			calID, err := call.String("calendar_id")
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(calID) == "" {
				calID = "primary"
			}
			query, err := call.String("query")
			if err != nil {
				return nil, err
			}
			sd, hasStart, err := call.Date("start_date")
			if err != nil {
				return nil, err
			}
			ed, hasEnd, err := call.Date("end_date")
			if err != nil {
				return nil, err
			}
			rawTZ, err := call.String("timezone")
			if err != nil {
				return nil, err
			}
			tz, loc, err := validateTimezone(rawTZ)
			if err != nil {
				return nil, err
			}
			limit, err := resolveLimit(call)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			params := calendar.FindEventParams{
				CalendarID:   calID,
				Query:        query,
				MaxResults:   int64Ptr(limit),
				PageToken:    pageToken,
				SingleEvents: boolPtr(true),
				OrderBy:      "startTime",
			}
			if hasStart {
				params.TimeMin = time.Date(sd.Year(), sd.Month(), sd.Day(), 0, 0, 0, 0, loc).Format(time.RFC3339)
			}
			if hasEnd {
				params.TimeMax = time.Date(ed.Year(), ed.Month(), ed.Day(), 23, 59, 59, 0, loc).Format(time.RFC3339)
			}
			res, _, err := acc.Client.cal.FindEvent(ctx, params)
			if err != nil {
				return nil, mapReadError(err)
			}
			env, err := decodeEventList(res)
			if err != nil {
				return nil, err
			}
			items := make([]map[string]any, 0, len(env.Items))
			for _, ev := range env.Items {
				items = append(items, summarizeEvent(ev))
			}
			return map[string]any{
				"account":         acc.Alias,
				"calendar_id":     calID,
				"timezone":        tz,
				"complete":        strings.TrimSpace(env.NextPageToken) == "",
				"next_page_token": env.NextPageToken,
				"items":           items,
			}, nil
		},
	}
}

// getEventTool fetches a single Google Calendar event and verifies returned ID == requested ID.
func getEventTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_event",
		Description: "Fetch full details of a Google Calendar event by ID, verifying the returned ID matches the requested ID.",
		Group:       "events",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Google Calendar read query"),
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
					"description": "Google Calendar event ID.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			calID, err := call.String("calendar_id")
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(calID) == "" {
				calID = "primary"
			}
			eventID, err := call.RequiredString("event_id")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.cal.GetEvent(ctx, calendar.GetEventParams{
				CalendarID: calID,
				EventID:    eventID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			ev, err := decodeSingleEvent(res, eventID)
			if err != nil {
				return nil, err
			}
			out := summarizeEvent(ev)
			out["account"] = acc.Alias
			out["calendar_id"] = calID
			return out, nil
		},
	}
}

// findFreeSlotsTool queries busy/free intervals in a date window.
func findFreeSlotsTool(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "find_free_slots",
		Description: "Find busy and free time slots across one or more Google Calendars in a date range.",
		Group:       "availability",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Google Calendar read query"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Google Calendar account alias.",
				},
				"calendar_ids": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Calendar IDs to check (default: [\"primary\"]).",
				},
				"start_date": map[string]any{
					"type":        "string",
					"description": "Start date YYYY-MM-DD (default: today).",
				},
				"end_date": map[string]any{
					"type":        "string",
					"description": "End date YYYY-MM-DD (default: start_date).",
				},
				"timezone": map[string]any{
					"type":        "string",
					"description": "IANA timezone name (default: America/Sao_Paulo).",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			calIDs, err := call.StringSlice("calendar_ids")
			if err != nil {
				return nil, err
			}
			if len(calIDs) == 0 {
				calIDs = []string{"primary"}
			}
			sd, hasStart, err := call.Date("start_date")
			if err != nil {
				return nil, err
			}
			ed, hasEnd, err := call.Date("end_date")
			if err != nil {
				return nil, err
			}
			rawTZ, err := call.String("timezone")
			if err != nil {
				return nil, err
			}
			tz, loc, err := validateTimezone(rawTZ)
			if err != nil {
				return nil, err
			}
			now := cfg.now().In(loc)
			if !hasStart {
				sd = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
			}
			if !hasEnd {
				ed = sd
			}
			start := time.Date(sd.Year(), sd.Month(), sd.Day(), 0, 0, 0, 0, loc)
			end := time.Date(ed.Year(), ed.Month(), ed.Day(), 23, 59, 59, 0, loc)
			if end.Before(start) {
				return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "end_date must not be before start_date.", "Pass an end_date >= start_date.")
			}

			res, _, err := acc.Client.cal.FindFreeSlots(ctx, calendar.FindFreeSlotsParams{
				Items:    calIDs,
				TimeMin:  start.Format(time.RFC3339),
				TimeMax:  end.Format(time.RFC3339),
				Timezone: tz,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			var decoded json.RawMessage
			if err := res.Decode(&decoded); err != nil {
				return nil, sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "Failed to decode free/busy response.", "Try again.")
			}
			return map[string]any{
				"account":      acc.Alias,
				"calendar_ids": calIDs,
				"timezone":     tz,
				"window_start": start.Format(time.RFC3339),
				"window_end":   end.Format(time.RFC3339),
				"complete":     true,
				"availability": untrustedSafe("free_busy_data", string(decoded)),
			}, nil
		},
	}
}

// listPendingInvitesTool finds upcoming events where the user has not responded yet (needsAction).
func listPendingInvitesTool(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_pending_invites",
		Description: "List upcoming Google Calendar invitations awaiting the user's response (responseStatus=needsAction).",
		Group:       "events",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Google Calendar read query"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Google Calendar account alias.",
				},
				"calendar_id": map[string]any{
					"type":        "string",
					"description": "Calendar ID (default: primary).",
				},
				"days": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     90,
					"description": "How many days ahead to scan (1 to 90, default 30).",
				},
				"timezone": map[string]any{
					"type":        "string",
					"description": "IANA timezone name (default: America/Sao_Paulo).",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			calID, err := call.String("calendar_id")
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(calID) == "" {
				calID = "primary"
			}
			daysPtr, err := call.IntPtr("days")
			if err != nil {
				return nil, err
			}
			days := 30
			if daysPtr != nil {
				if *daysPtr < 1 || *daysPtr > 90 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "days must be between 1 and 90.", "Pass an integer between 1 and 90.")
				}
				days = *daysPtr
			}
			rawTZ, err := call.String("timezone")
			if err != nil {
				return nil, err
			}
			tz, loc, err := validateTimezone(rawTZ)
			if err != nil {
				return nil, err
			}
			now := cfg.now().In(loc)
			start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
			end := start.AddDate(0, 0, days)

			res, _, err := acc.Client.cal.ListEvents(ctx, calendar.ListEventsParams{
				CalendarID:   calID,
				TimeMin:      start.Format(time.RFC3339),
				TimeMax:      end.Format(time.RFC3339),
				TimeZone:     tz,
				SingleEvents: boolPtr(true),
				OrderBy:      "startTime",
				MaxResults:   int64Ptr(maxListLimit),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			env, err := decodeEventList(res)
			if err != nil {
				return nil, err
			}
			pending := make([]map[string]any, 0)
			for _, ev := range env.Items {
				if strings.EqualFold(ev.Status, "cancelled") {
					continue
				}
				for _, a := range ev.Attendees {
					if a.Self && strings.EqualFold(a.ResponseStatus, "needsAction") {
						pending = append(pending, summarizeEvent(ev))
						break
					}
				}
			}
			return map[string]any{
				"account":         acc.Alias,
				"calendar_id":     calID,
				"timezone":        tz,
				"window_start":    start.Format(time.RFC3339),
				"window_end":      end.Format(time.RFC3339),
				"complete":        strings.TrimSpace(env.NextPageToken) == "",
				"next_page_token": env.NextPageToken,
				"items":           pending,
			}, nil
		},
	}
}

// listEventInstancesTool lists occurrences of a recurring Google Calendar event.
func listEventInstancesTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_event_instances",
		Description: "List individual occurrences of a recurring Google Calendar event.",
		Group:       "events",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Google Calendar read query"),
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
					"description": "Recurring event ID.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxListLimit,
					"description": "Maximum instances to return (1 to 50, default 25).",
				},
				"page_token": map[string]any{
					"type":        "string",
					"description": "Optional pagination token.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			calID, err := call.String("calendar_id")
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(calID) == "" {
				calID = "primary"
			}
			eventID, err := call.RequiredString("event_id")
			if err != nil {
				return nil, err
			}
			limit, err := resolveLimit(call)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.cal.ListEventInstances(ctx, calendar.ListEventInstancesParams{
				CalendarID: calID,
				EventID:    eventID,
				MaxResults: int64Ptr(limit),
				PageToken:  pageToken,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			env, err := decodeEventList(res)
			if err != nil {
				return nil, err
			}
			items := make([]map[string]any, 0, len(env.Items))
			for _, ev := range env.Items {
				items = append(items, summarizeEvent(ev))
			}
			return map[string]any{
				"account":         acc.Alias,
				"calendar_id":     calID,
				"event_id":        eventID,
				"complete":        strings.TrimSpace(env.NextPageToken) == "",
				"next_page_token": env.NextPageToken,
				"items":           items,
			}, nil
		},
	}
}
