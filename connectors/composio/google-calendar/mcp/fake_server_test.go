package calendarmcp_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"
)

// fixedClock returns a deterministic timestamp (2027-01-04 10:00:00 America/Sao_Paulo = 13:00:00 UTC).
func fixedClock() time.Time {
	return time.Date(2027, 1, 4, 13, 0, 0, 0, time.UTC)
}

// fakeCalendarServer simulates the Composio API v3 endpoints used by the
// Google Calendar MCP module without making any real network calls.
type fakeCalendarServer struct {
	// srv is the underlying httptest server.
	srv *httptest.Server

	// mu guards all mutable test state.
	mu sync.Mutex
	// connectedAccounts holds the mock connected accounts returned by /connected_accounts.
	connectedAccounts []map[string]any
	// connectedAccountsErr forces an HTTP error status on /connected_accounts when > 0.
	connectedAccountsErr int
	// slugErrors maps a Composio tool slug to an HTTP error status code.
	slugErrors map[string]int
	// slugUnsuccessful maps a Composio tool slug to a successful:false error message.
	slugUnsuccessful map[string]string
	// slugProviderError maps a Composio tool slug to an upstream Google error code.
	slugProviderError map[string]int
	// slugMismatchedEventID forces GOOGLECALENDAR_EVENTS_GET to return a wrong event ID.
	slugMismatchedEventID bool
	// calendars holds the mock calendars returned by GOOGLECALENDAR_LIST_CALENDARS.
	calendars []map[string]any
	// events holds the mock events keyed by event ID.
	events map[string]map[string]any
	// instances holds mock recurring event instances keyed by parent event ID.
	instances map[string][]map[string]any
	// freeSlots holds mock free slot windows.
	freeSlots []map[string]any
	// nextPageToken optionally sets nextPageToken on list responses.
	nextPageToken string
	// executedCalls records every executed tool slug and arguments.
	executedCalls []executedCall
}

// executedCall records a single Composio tool execution made against the fake server.
type executedCall struct {
	// Slug is the executed Composio tool slug.
	Slug string
	// Arguments holds the decoded request arguments.
	Arguments map[string]any
}

// newFakeCalendarServer creates and starts a deterministic fake Composio server.
func newFakeCalendarServer() *fakeCalendarServer {
	f := &fakeCalendarServer{
		slugErrors:        make(map[string]int),
		slugUnsuccessful:  make(map[string]string),
		slugProviderError: make(map[string]int),
		connectedAccounts: []map[string]any{
			{
				"id":      "ca_alice_gcal",
				"user_id": "user_alice",
				"status":  "ACTIVE",
				"toolkit": map[string]any{"slug": "googlecalendar"},
			},
			{
				"id":      "ca_bob_gcal",
				"user_id": "user_bob",
				"status":  "ACTIVE",
				"toolkit": map[string]any{"slug": "googlecalendar"},
			},
		},
		calendars: []map[string]any{
			{
				"id":          "primary",
				"summary":     "Agenda Principal",
				"description": "Compromissos de trabalho",
				"timeZone":    "America/Sao_Paulo",
				"accessRole":  "owner",
				"primary":     true,
			},
			{
				"id":          "team@group.calendar.google.com",
				"summary":     "Time Produto",
				"description": "Reuniões do time",
				"timeZone":    "America/Sao_Paulo",
				"accessRole":  "writer",
				"primary":     false,
			},
		},
		events: map[string]map[string]any{
			"evt_1": {
				"id":          "evt_1",
				"status":      "confirmed",
				"summary":     "Alinhamento Semanal",
				"description": "Pauta da semana e metas.",
				"location":    "Sala 2",
				"htmlLink":    "https://calendar.google.com/event?eid=evt_1",
				"start":       map[string]any{"dateTime": "2027-01-04T14:00:00-03:00", "timeZone": "America/Sao_Paulo"},
				"end":         map[string]any{"dateTime": "2027-01-04T15:00:00-03:00", "timeZone": "America/Sao_Paulo"},
				"organizer":   map[string]any{"email": "alice@example.com", "displayName": "Alice", "self": true},
				"attendees": []map[string]any{
					{"email": "alice@example.com", "displayName": "Alice", "responseStatus": "accepted", "self": true},
					{"email": "bob@example.com", "displayName": "Bob", "responseStatus": "accepted"},
				},
			},
			"evt_2": {
				"id":          "evt_2",
				"status":      "confirmed",
				"summary":     "Revisão de Arquitetura",
				"description": "Conflita parcialmente com Alinhamento Semanal.",
				"location":    "Google Meet",
				"htmlLink":    "https://calendar.google.com/event?eid=evt_2",
				"start":       map[string]any{"dateTime": "2027-01-04T14:30:00-03:00", "timeZone": "America/Sao_Paulo"},
				"end":         map[string]any{"dateTime": "2027-01-04T15:30:00-03:00", "timeZone": "America/Sao_Paulo"},
				"organizer":   map[string]any{"email": "carol@example.com", "displayName": "Carol"},
				"attendees": []map[string]any{
					{"email": "alice@example.com", "displayName": "Alice", "responseStatus": "needsAction", "self": true},
					{"email": "carol@example.com", "displayName": "Carol", "responseStatus": "accepted"},
				},
			},
			"evt_rec": {
				"id":          "evt_rec",
				"status":      "confirmed",
				"summary":     "Daily Engenharia",
				"description": "Encontro diário recorrente.",
				"start":       map[string]any{"dateTime": "2027-01-05T09:00:00-03:00", "timeZone": "America/Sao_Paulo"},
				"end":         map[string]any{"dateTime": "2027-01-05T09:15:00-03:00", "timeZone": "America/Sao_Paulo"},
				"recurrence":  []string{"RRULE:FREQ=DAILY;COUNT=5"},
				"organizer":   map[string]any{"email": "alice@example.com", "displayName": "Alice", "self": true},
				"attendees": []map[string]any{
					{"email": "bob@example.com", "displayName": "Bob", "responseStatus": "accepted"},
				},
			},
		},
		instances: map[string][]map[string]any{
			"evt_rec": {
				{
					"id":               "evt_rec_20270105T120000Z",
					"recurringEventId": "evt_rec",
					"status":           "confirmed",
					"summary":          "Daily Engenharia",
					"start":            map[string]any{"dateTime": "2027-01-05T09:00:00-03:00", "timeZone": "America/Sao_Paulo"},
					"end":              map[string]any{"dateTime": "2027-01-05T09:15:00-03:00", "timeZone": "America/Sao_Paulo"},
				},
				{
					"id":               "evt_rec_20270106T120000Z",
					"recurringEventId": "evt_rec",
					"status":           "confirmed",
					"summary":          "Daily Engenharia",
					"start":            map[string]any{"dateTime": "2027-01-06T09:00:00-03:00", "timeZone": "America/Sao_Paulo"},
					"end":              map[string]any{"dateTime": "2027-01-06T09:15:00-03:00", "timeZone": "America/Sao_Paulo"},
				},
			},
		},
		freeSlots: []map[string]any{
			{
				"start": "2027-01-04T15:30:00-03:00",
				"end":   "2027-01-04T18:00:00-03:00",
			},
		},
	}

	f.srv = httptest.NewServer(http.HandlerFunc(f.handle))
	return f
}

// URL returns the base URL of the fake server.
func (f *fakeCalendarServer) URL() string {
	return f.srv.URL
}

// Close shuts down the fake HTTP server.
func (f *fakeCalendarServer) Close() {
	f.srv.Close()
}

// countCalls returns the number of recorded executions for the given slug.
func (f *fakeCalendarServer) countCalls(slug string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.executedCalls {
		if c.Slug == slug {
			n++
		}
	}
	return n
}

// handle serves mock Composio v3.1 connected_accounts and tool execute requests.
func (f *fakeCalendarServer) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")

	if r.URL.Path == "/api/v3.1/connected_accounts" {
		if f.connectedAccountsErr > 0 {
			w.WriteHeader(f.connectedAccountsErr)
			_ = json.NewEncoder(w).Encode(map[string]any{"message": "connected accounts error"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": f.connectedAccounts,
		})
		return
	}

	const prefix = "/api/v3.1/tools/execute/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "not found"})
		return
	}
	slug := strings.TrimPrefix(r.URL.Path, prefix)

	var reqBody struct {
		Arguments map[string]any `json:"arguments"`
	}
	_ = json.NewDecoder(r.Body).Decode(&reqBody)
	if reqBody.Arguments == nil {
		reqBody.Arguments = map[string]any{}
	}
	f.executedCalls = append(f.executedCalls, executedCall{Slug: slug, Arguments: reqBody.Arguments})

	if code, ok := f.slugErrors[slug]; ok && code > 0 {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "upstream failure"})
		return
	}
	if msg, ok := f.slugUnsuccessful[slug]; ok && msg != "" {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": false,
			"error":      msg,
			"data":       map[string]any{},
		})
		return
	}
	if code, ok := f.slugProviderError[slug]; ok && code > 0 {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data": map[string]any{
				"error": map[string]any{
					"code":    code,
					"message": "Google Calendar provider error",
				},
			},
		})
		return
	}

	switch slug {
	case "GOOGLECALENDAR_LIST_CALENDARS":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data": map[string]any{
				"items":         f.calendars,
				"nextPageToken": f.nextPageToken,
			},
		})
	case "GOOGLECALENDAR_EVENTS_LIST", "GOOGLECALENDAR_FIND_EVENT":
		items := make([]map[string]any, 0, len(f.events))
		q, _ := reqBody.Arguments["query"].(string)
		for _, id := range []string{"evt_1", "evt_2", "evt_rec"} {
			ev, ok := f.events[id]
			if !ok {
				continue
			}
			if q != "" {
				sum, _ := ev["summary"].(string)
				if !strings.Contains(strings.ToLower(sum), strings.ToLower(q)) {
					continue
				}
			}
			items = append(items, ev)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data": map[string]any{
				"items":         items,
				"nextPageToken": f.nextPageToken,
			},
		})
	case "GOOGLECALENDAR_EVENTS_GET":
		evID, _ := reqBody.Arguments["event_id"].(string)
		ev, ok := f.events[evID]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{"message": "event not found"})
			return
		}
		out := make(map[string]any, len(ev))
		for k, v := range ev {
			out[k] = v
		}
		if f.slugMismatchedEventID {
			out["id"] = "evt_wrong_other"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data":       out,
		})
	case "GOOGLECALENDAR_EVENTS_INSTANCES":
		evID, _ := reqBody.Arguments["event_id"].(string)
		inst := f.instances[evID]
		if inst == nil {
			inst = []map[string]any{}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data": map[string]any{
				"items":         inst,
				"nextPageToken": f.nextPageToken,
			},
		})
	case "GOOGLECALENDAR_FIND_FREE_SLOTS":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data": map[string]any{
				"free_slots": f.freeSlots,
				"calendars": map[string]any{
					"primary": map[string]any{
						"busy": []map[string]any{
							{"start": "2027-01-04T14:00:00-03:00", "end": "2027-01-04T15:30:00-03:00"},
						},
					},
				},
			},
		})
	case "GOOGLECALENDAR_CREATE_EVENT":
		created := map[string]any{
			"id":       "evt_new_1",
			"status":   "confirmed",
			"summary":  reqBody.Arguments["summary"],
			"htmlLink": "https://calendar.google.com/event?eid=evt_new_1",
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data":       created,
		})
	case "GOOGLECALENDAR_PATCH_EVENT":
		evID, _ := reqBody.Arguments["event_id"].(string)
		ev := f.events[evID]
		if ev == nil {
			ev = map[string]any{"id": evID, "status": "confirmed"}
		}
		out := make(map[string]any, len(ev))
		for k, v := range ev {
			out[k] = v
		}
		if s, ok := reqBody.Arguments["summary"].(string); ok && s != "" {
			out["summary"] = s
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data":       out,
		})
	case "GOOGLECALENDAR_DELETE_EVENT":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data":       map[string]any{"deleted": true},
		})
	default:
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "unknown slug " + slug})
	}
}
