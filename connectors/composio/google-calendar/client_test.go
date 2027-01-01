package calendar_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

// newInMemoryClient creates a [*composio.Client] backed by a local
// [*composiotest.Server] that records calls and delegates tool execution to fn.
func newInMemoryClient(
	t *testing.T,
	record *[]string,
	fn func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse,
) *composio.Client {
	t.Helper()
	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		var req composio.ToolExecuteRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		if record != nil {
			*record = append(*record, slug)
		}
		resp := fn(slug, req)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})
	client, err := composio.NewClient(
		composio.WithBaseURL(srv.URL()),
		composio.WithAPIKey(composio.NewSecret("ak_synctest_123456")),
	)
	if err != nil {
		t.Fatalf("composio.NewClient() error = %v", err)
	}
	return client
}

// TestNewClientOptions verifies constructor validation, default version, and
// option errors.
func TestNewClientOptions(t *testing.T) {
	t.Parallel()

	if _, err := calendar.NewClient(nil); err == nil {
		t.Fatal("NewClient(nil) succeeded, want error")
	}

	base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: true, LogID: "log_1", Data: json.RawMessage(`{}`)}
	})

	if _, err := calendar.NewClient(base, nil); err == nil {
		t.Fatal("NewClient(base, nil) succeeded, want error")
	}
	if _, err := calendar.NewClient(base, calendar.WithVersion("   ")); err == nil {
		t.Fatal("WithVersion(blank) succeeded, want error")
	}
	if _, err := calendar.NewClient(base, calendar.WithConnectedAccountID("  ")); err == nil {
		t.Fatal("WithConnectedAccountID(blank) succeeded, want error")
	}
	if _, err := calendar.NewClient(base, calendar.WithUserID("")); err == nil {
		t.Fatal("WithUserID(empty) succeeded, want error")
	}

	cal, err := calendar.NewClient(base)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if cal.Version() != calendar.DefaultVersion {
		t.Fatalf("Version() = %q, want %q", cal.Version(), calendar.DefaultVersion)
	}
}

// TestToolResultDecode verifies JSON object decoding, string-encoded JSON
// unwrapping, and empty payload error handling.
func TestToolResultDecode(t *testing.T) {
	t.Parallel()

	var dst struct {
		ID string `json:"id"`
	}
	if err := (calendar.ToolResult{}).Decode(&dst); err == nil {
		t.Fatal("Decode(empty) succeeded, want error")
	}
	if err := (calendar.ToolResult{Data: json.RawMessage(`{"id":"evt_1"}`)}).Decode(&dst); err != nil || dst.ID != "evt_1" {
		t.Fatalf("Decode(object) = %v, dst = %+v", err, dst)
	}
	if err := (calendar.ToolResult{Data: json.RawMessage(`"{\"id\":\"evt_2\"}"`)}).Decode(&dst); err != nil || dst.ID != "evt_2" {
		t.Fatalf("Decode(quoted json) = %v, dst = %+v", err, dst)
	}
	if err := (calendar.ToolResult{Data: json.RawMessage(`"plain"`)}).Decode(&dst); err == nil {
		t.Fatal("Decode(plain string into struct) succeeded, want error")
	}
}

// TestAllGeneratedToolsAndValidation exercises every generated tool method on
// [*calendar.Client] with valid required arguments and also verifies that
// omitting each required field is rejected before any network call.
func TestAllGeneratedToolsAndValidation(t *testing.T) {
	t.Parallel()

	var called []string
	base := newInMemoryClient(t, &called, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_" + slug,
			Data:       json.RawMessage(`{"ok":true}`),
		}
	})
	cal, err := calendar.NewClient(base)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	clientVal := reflect.ValueOf(cal)
	clientType := clientVal.Type()
	ctxVal := reflect.ValueOf(t.Context())
	toolResultType := reflect.TypeOf(calendar.ToolResult{})

	methodCount := 0
	for i := range clientType.NumMethod() {
		m := clientType.Method(i)
		mt := m.Type
		if mt.NumIn() != 3 || mt.NumOut() != 3 || mt.Out(0) != toolResultType {
			continue
		}
		paramType := mt.In(2)
		if paramType.Kind() != reflect.Struct || !strings.HasSuffix(paramType.Name(), "Params") {
			continue
		}
		methodCount++

		// Populate all required fields (those without omitzero in json tag).
		validParams := reflect.New(paramType).Elem()
		var requiredFields []int
		for f := range paramType.NumField() {
			sf := paramType.Field(f)
			tag := sf.Tag.Get("json")
			if strings.Contains(tag, "omitzero") || strings.Contains(tag, "omitempty") {
				continue
			}
			requiredFields = append(requiredFields, f)
			populateRequiredField(validParams.Field(f))
		}

		// 1. Call with valid params -> must succeed.
		out := m.Func.Call([]reflect.Value{clientVal, ctxVal, validParams})
		if !out[2].IsNil() {
			t.Fatalf("%s(valid) error = %v", m.Name, out[2].Interface())
		}

		// 2. Omit each required field one at a time -> must fail before HTTP.
		for _, f := range requiredFields {
			before := len(called)
			badParams := reflect.New(paramType).Elem()
			badParams.Set(validParams)
			badParams.Field(f).Set(reflect.Zero(paramType.Field(f).Type))
			outBad := m.Func.Call([]reflect.Value{clientVal, ctxVal, badParams})
			if outBad[2].IsNil() {
				t.Fatalf("%s with missing required field %s succeeded, want error", m.Name, paramType.Field(f).Name)
			}
			if len(called) != before {
				t.Fatalf("%s made HTTP call despite missing required field %s", m.Name, paramType.Field(f).Name)
			}
		}
	}

	if methodCount != 50 {
		t.Fatalf("tested %d generated tool methods, want 50", methodCount)
	}
}

// populateRequiredField assigns a non-empty synthetic value to a required
// Params struct field for reflection-driven validation tests.
func populateRequiredField(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		v.SetString("val_1")
	case reflect.Slice:
		if v.Type() == reflect.TypeOf(json.RawMessage(nil)) {
			v.Set(reflect.ValueOf(json.RawMessage(`{"ok":true}`)))
		} else if v.Type().Elem() == reflect.TypeOf(json.RawMessage(nil)) {
			v.Set(reflect.ValueOf([]json.RawMessage{json.RawMessage(`{"op":"test"}`)}))
		} else if v.Type().Elem().Kind() == reflect.String {
			v.Set(reflect.ValueOf([]string{"primary"}))
		}
	case reflect.Pointer:
		elem := reflect.New(v.Type().Elem())
		v.Set(elem)
	case reflect.Int64:
		v.SetInt(1)
	case reflect.Float64:
		v.SetFloat(1)
	case reflect.Bool:
		v.SetBool(true)
	}
}

// TestExecuteMarshalError covers JSON encoding errors in Client.execute via an
// invalid json.RawMessage field.
func TestExecuteMarshalError(t *testing.T) {
	t.Parallel()

	base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: true}
	})
	cal, _ := calendar.NewClient(base)
	_, _, err := cal.CreateEvent(t.Context(), calendar.CreateEventParams{
		Summary:   "Bad JSON",
		Reminders: json.RawMessage(`{invalid`),
	})
	if err == nil || !strings.Contains(err.Error(), "encode") {
		t.Fatalf("CreateEvent(invalid raw json) = %v, want encode error", err)
	}
}

// TestCreateMeeting verifies timezone conversion (America/Sao_Paulo and
// America/New_York DST), explicit create_meeting_room=false when WithMeet is
// false, fallback away from "Local", SendUpdates omission, and error paths.
func TestCreateMeeting(t *testing.T) {
	t.Parallel()

	t.Run("with_meet_false_and_sao_paulo_timezone", func(t *testing.T) {
		t.Parallel()

		var gotArgs map[string]any
		base := newInMemoryClient(t, nil, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			if slug != calendar.SlugCreateEvent {
				t.Errorf("slug = %q, want %q", slug, calendar.SlugCreateEvent)
			}
			_ = json.Unmarshal(req.Arguments, &gotArgs)
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_meet_1",
				Data: json.RawMessage(`{
					"response_data": {
						"id": "evt_sp_1",
						"summary": "Revisão semanal",
						"status": "confirmed",
						"htmlLink": "https://calendar.google.com/event?eid=sp1",
						"start": {"dateTime": "2027-01-15T10:00:00-03:00"},
						"end": {"dateTime": "2027-01-15T11:00:00-03:00"}
					}
				}`),
			}
		})
		cal, _ := calendar.NewClient(base)

		// 13:00 UTC == 10:00 America/Sao_Paulo (-03:00).
		start := time.Date(2027, 1, 15, 13, 0, 0, 0, time.UTC)
		end := start.Add(time.Hour)

		res, err := cal.CreateMeeting(t.Context(), calendar.CreateMeetingRequest{
			Summary:   "  Revisão semanal  ",
			Start:     start,
			End:       end,
			TimeZone:  "America/Sao_Paulo",
			Attendees: []string{"ana@example.com"},
			WithMeet:  false,
		})
		if err != nil {
			t.Fatalf("CreateMeeting() error = %v", err)
		}
		if gotArgs["summary"] != "  Revisão semanal  " {
			t.Fatalf("summary = %q, want exact user content without TrimSpace", gotArgs["summary"])
		}
		if res.EventID != "evt_sp_1" || res.LogID != "log_meet_1" || res.Status != "confirmed" || len(res.Raw) == 0 {
			t.Fatalf("unexpected MeetingResult: %+v", res)
		}
		if gotArgs["start_datetime"] != "2027-01-15T10:00:00" || gotArgs["end_datetime"] != "2027-01-15T11:00:00" {
			t.Fatalf("wall-clock times = %v / %v, want 10:00 / 11:00", gotArgs["start_datetime"], gotArgs["end_datetime"])
		}
		if gotArgs["timezone"] != "America/Sao_Paulo" {
			t.Fatalf("timezone = %v, want America/Sao_Paulo", gotArgs["timezone"])
		}
		v, ok := gotArgs["create_meeting_room"]
		if !ok || v != false {
			t.Fatalf("create_meeting_room = %v (present=%v), want explicit false", v, ok)
		}
		if _, hasSendUpdates := gotArgs["send_updates"]; hasSendUpdates {
			t.Fatalf("send_updates should be omitted when empty, got %v", gotArgs["send_updates"])
		}
	})

	t.Run("dst_america_new_york_summer_and_winter", func(t *testing.T) {
		t.Parallel()

		nyLoc, err := time.LoadLocation("America/New_York")
		if err != nil {
			t.Fatalf("LoadLocation(America/New_York) = %v", err)
		}

		var lastArgs map[string]any
		base := newInMemoryClient(t, nil, func(_ string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			_ = json.Unmarshal(req.Arguments, &lastArgs)
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_dst",
				Data: json.RawMessage(`{
					"event_id": "evt_ny_1",
					"summary": "Sync",
					"html_link": "https://calendar.google.com/event?eid=ny1",
					"conferenceData": {
						"entryPoints": [{"entryPointType": "video", "uri": "https://meet.google.com/abc-defg-hij"}]
					},
					"start": "2027-07-15T10:00:00",
					"end": "2027-07-15T10:30:00"
				}`),
			}
		})
		cal, _ := calendar.NewClient(base)

		// Summer (EDT = UTC-4): 14:00 UTC -> 10:00 America/New_York.
		summerStart := time.Date(2027, 7, 15, 14, 0, 0, 0, time.UTC)
		res, err := cal.CreateMeeting(t.Context(), calendar.CreateMeetingRequest{
			Summary:     "Summer Sync",
			Start:       summerStart,
			End:         summerStart.Add(30 * time.Minute),
			TimeZone:    "America/New_York",
			WithMeet:    true,
			SendUpdates: "all",
		})
		if err != nil {
			t.Fatalf("CreateMeeting(summer) error = %v", err)
		}
		if lastArgs["start_datetime"] != "2027-07-15T10:00:00" || lastArgs["timezone"] != "America/New_York" {
			t.Fatalf("summer args = %+v", lastArgs)
		}
		if lastArgs["create_meeting_room"] != true || lastArgs["send_updates"] != "all" {
			t.Fatalf("meet/send_updates args = %+v", lastArgs)
		}
		if res.MeetLink != "https://meet.google.com/abc-defg-hij" || res.HTMLLink == "" {
			t.Fatalf("unexpected links in res = %+v", res)
		}

		// Winter (EST = UTC-5) using Start.Location() without explicit TimeZone.
		winterStart := time.Date(2027, 1, 15, 10, 0, 0, 0, nyLoc)
		_, err = cal.CreateMeeting(t.Context(), calendar.CreateMeetingRequest{
			Summary: "Winter Sync",
			Start:   winterStart,
			End:     winterStart.Add(time.Hour),
		})
		if err != nil {
			t.Fatalf("CreateMeeting(winter) error = %v", err)
		}
		if lastArgs["start_datetime"] != "2027-01-15T10:00:00" || lastArgs["timezone"] != "America/New_York" {
			t.Fatalf("winter args = %+v", lastArgs)
		}
	})

	t.Run("local_location_falls_back_to_utc", func(t *testing.T) {
		t.Parallel()

		var gotArgs map[string]any
		base := newInMemoryClient(t, nil, func(_ string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			_ = json.Unmarshal(req.Arguments, &gotArgs)
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_utc",
				Data:       json.RawMessage(`{"id":"evt_utc","meet_link":"https://meet.google.com/xyz"}`),
			}
		})
		cal, _ := calendar.NewClient(base)

		start := time.Date(2027, 3, 10, 12, 0, 0, 0, time.Local)
		res, err := cal.CreateMeeting(t.Context(), calendar.CreateMeetingRequest{
			Summary: "Local fallback",
			Start:   start,
			End:     start.Add(time.Hour),
		})
		if err != nil {
			t.Fatalf("CreateMeeting(Local) error = %v", err)
		}
		if gotArgs["timezone"] != "UTC" {
			t.Fatalf("timezone = %v, want UTC (never Local)", gotArgs["timezone"])
		}
		if res.MeetLink != "https://meet.google.com/xyz" {
			t.Fatalf("MeetLink = %q", res.MeetLink)
		}
	})

	t.Run("validation_and_uncertain_result", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_no_id",
				Data:       json.RawMessage(`{"status":"confirmed"}`),
			}
		})
		cal, _ := calendar.NewClient(base)
		now := time.Date(2027, 1, 10, 10, 0, 0, 0, time.UTC)

		cases := []calendar.CreateMeetingRequest{
			{Start: now, End: now.Add(time.Hour)},
			{Summary: "No start", End: now.Add(time.Hour)},
			{Summary: "Bad order", Start: now, End: now},
			{Summary: "Local tz", Start: now, End: now.Add(time.Hour), TimeZone: "Local"},
			{Summary: "Invalid tz", Start: now, End: now.Add(time.Hour), TimeZone: "Mars/Olympus"},
			{Summary: "Blank guest", Start: now, End: now.Add(time.Hour), Attendees: []string{"  "}},
		}
		for i, tc := range cases {
			if _, err := cal.CreateMeeting(t.Context(), tc); err == nil {
				t.Fatalf("case %d succeeded, want validation error", i)
			}
		}

		res, err := cal.CreateMeeting(t.Context(), calendar.CreateMeetingRequest{
			Summary: "Missing ID",
			Start:   now,
			End:     now.Add(time.Hour),
		})
		if !errors.Is(err, calendar.ErrEventResultUncertain) {
			t.Fatalf("err = %v, want ErrEventResultUncertain", err)
		}
		if res.LogID != "log_no_id" || len(res.Raw) == 0 {
			t.Fatalf("expected LogID and Raw preserved, got %+v", res)
		}

		// Tool execution failure is propagated with LogID and Raw preserved.
		errBase := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_err",
				Error:      "quota exceeded",
				Data:       json.RawMessage(`{"error":{"code":429}}`),
			}
		})
		errCal, _ := calendar.NewClient(errBase)
		errRes, err := errCal.CreateMeeting(t.Context(), calendar.CreateMeetingRequest{
			Summary: "Err",
			Start:   now,
			End:     now.Add(time.Hour),
		})
		if !errors.Is(err, calendar.ErrProviderAPI) || errRes.LogID != "log_err" || len(errRes.Raw) == 0 {
			t.Fatalf("err = %v, res = %+v, want ErrProviderAPI with LogID and Raw", err, errRes)
		}
	})
}

// TestUpcomingEvents verifies PageToken forwarding, all-day date parsing
// without timezone day shift, tolerant response parsing, and validation.
func TestUpcomingEvents(t *testing.T) {
	t.Parallel()

	var gotArgs map[string]any
	base := newInMemoryClient(t, nil, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		if slug != calendar.SlugListEvents {
			t.Errorf("slug = %q, want %q", slug, calendar.SlugListEvents)
		}
		_ = json.Unmarshal(req.Arguments, &gotArgs)
		return composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_list_1",
			Data: json.RawMessage(`{
				"data": {
					"next_page_token": "tok_page_2",
					"items": [
						{
							"id": "evt_allday",
							"summary": "Feriado",
							"start": {"date": "2027-07-04"},
							"end": {"date": "2027-07-05"},
							"status": "confirmed"
						},
						{
							"event_id": "evt_timed",
							"summary": "Daily",
							"html_link": "https://calendar.google.com/event?eid=daily",
							"hangoutLink": "https://meet.google.com/daily-room",
							"location": "Online",
							"start": {"dateTime": "2027-07-05T09:00:00-03:00"},
							"end": {"dateTime": "2027-07-05T09:30:00-03:00"},
							"attendees": [{"email":"a@example.com"},{"email":"b@example.com"}]
						},
						{
							"id": "evt_str_date",
							"summary": "Compact",
							"start": "2027-07-06",
							"end": null
						},
						{
							"id": "evt_naive_obj_tz",
							"summary": "Naive with object timezone",
							"start": {"dateTime": "2027-01-05T10:00:00", "timeZone": "America/New_York"},
							"end": {"dateTime": "2027-01-05T11:00:00", "timeZone": "America/New_York"}
						},
						{
							"id": "evt_naive_call_tz",
							"summary": "Naive with call timezone",
							"start": {"dateTime": "2027-01-05T10:00:00"},
							"end": {"dateTime": "2027-01-05T11:00:00"}
						}
					]
				}
			}`),
		}
	})
	cal, _ := calendar.NewClient(base)

	from := time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC)
	until := time.Date(2027, 7, 31, 0, 0, 0, 0, time.UTC)
	res, err := cal.UpcomingEvents(t.Context(), calendar.UpcomingEventsRequest{
		From:       from,
		Until:      until,
		MaxResults: 10,
		Query:      "Daily",
		TimeZone:   "America/Sao_Paulo",
		PageToken:  "tok_page_1",
	})
	if err != nil {
		t.Fatalf("UpcomingEvents() error = %v", err)
	}
	if gotArgs["pageToken"] != "tok_page_1" || gotArgs["timeZone"] != "America/Sao_Paulo" || gotArgs["calendarId"] != "primary" {
		t.Fatalf("unexpected args = %+v", gotArgs)
	}
	if res.NextPageToken != "tok_page_2" || len(res.Events) != 5 {
		t.Fatalf("unexpected result = %+v", res)
	}

	allDay := res.Events[0]
	if !allDay.AllDay || allDay.Start.Format("2006-01-02") != "2027-07-04" || allDay.End.Format("2006-01-02") != "2027-07-05" {
		t.Fatalf("all-day event shifted or misparsed: %+v", allDay)
	}
	timed := res.Events[1]
	if timed.AllDay || timed.ID != "evt_timed" || timed.MeetLink != "https://meet.google.com/daily-room" || timed.AttendeesCount != 2 {
		t.Fatalf("timed event misparsed: %+v", timed)
	}
	if !res.Events[2].AllDay {
		t.Fatalf("string date event should be AllDay: %+v", res.Events[2])
	}
	// Naive timestamp with object timeZone uses America/New_York (-05:00 in Jan).
	if res.Events[3].Start.Location().String() != "America/New_York" || res.Events[3].Start.Format(time.RFC3339) != "2027-01-05T10:00:00-05:00" {
		t.Fatalf("naive object tz = %v (%s)", res.Events[3].Start, res.Events[3].Start.Location())
	}
	// Naive timestamp without object timeZone uses call TimeZone (America/Sao_Paulo -03:00).
	if res.Events[4].Start.Location().String() != "America/Sao_Paulo" || res.Events[4].Start.Format(time.RFC3339) != "2027-01-05T10:00:00-03:00" {
		t.Fatalf("naive call tz = %v (%s)", res.Events[4].Start, res.Events[4].Start.Location())
	}

	// Naive timestamp without object timeZone or call TimeZone stays zero (never assumes UTC).
	naiveNoTZBase := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_naive_zero",
			Data: json.RawMessage(`{
				"items": [{
					"id": "evt_zero",
					"summary": "No TZ",
					"start": {"dateTime": "2027-01-05T10:00:00"},
					"end": {"dateTime": "2027-01-05T11:00:00"}
				}]
			}`),
		}
	})
	naiveNoTZCal, _ := calendar.NewClient(naiveNoTZBase)
	naiveRes, err := naiveNoTZCal.UpcomingEvents(t.Context(), calendar.UpcomingEventsRequest{})
	if err != nil || len(naiveRes.Events) != 1 || !naiveRes.Events[0].Start.IsZero() || !naiveRes.Events[0].End.IsZero() {
		t.Fatalf("naive without tz should stay zero: res=%+v err=%v", naiveRes, err)
	}

	// Valid empty list succeeds without error.
	emptyListBase := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: true, LogID: "log_empty_ok", Data: json.RawMessage(`{"items":[]}`)}
	})
	emptyListCal, _ := calendar.NewClient(emptyListBase)
	emptyRes, err := emptyListCal.UpcomingEvents(t.Context(), calendar.UpcomingEventsRequest{})
	if err != nil || len(emptyRes.Events) != 0 {
		t.Fatalf("UpcomingEvents(empty items) = %+v, err = %v", emptyRes, err)
	}

	// Unrecognized payloads and undecodable items return ErrUnrecognizedResponse with LogID and Raw.
	badPayloads := []json.RawMessage{
		json.RawMessage(`"not-json-obj"`),
		json.RawMessage(`{"other":true}`),
		json.RawMessage(`{"items":null}`),
		json.RawMessage(`{"items":[{"id":"1","start":12345}]}`),
	}
	for i, payload := range badPayloads {
		badBase := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{Successful: true, LogID: "log_bad_list", Data: payload}
		})
		badCal, _ := calendar.NewClient(badBase)
		badRes, badErr := badCal.UpcomingEvents(t.Context(), calendar.UpcomingEventsRequest{})
		if !errors.Is(badErr, calendar.ErrUnrecognizedResponse) {
			t.Fatalf("badPayload[%d] err = %v, want ErrUnrecognizedResponse", i, badErr)
		}
		if badRes.LogID != "log_bad_list" || len(badRes.Raw) == 0 {
			t.Fatalf("badPayload[%d] missing LogID/Raw: %+v", i, badRes)
		}
	}

	// Validation errors and API error propagation.
	if _, err := cal.UpcomingEvents(t.Context(), calendar.UpcomingEventsRequest{MaxResults: -1}); err == nil {
		t.Fatal("negative MaxResults succeeded")
	}
	if _, err := cal.UpcomingEvents(t.Context(), calendar.UpcomingEventsRequest{From: until, Until: from}); err == nil {
		t.Fatal("until < from succeeded")
	}
	if _, err := cal.UpcomingEvents(t.Context(), calendar.UpcomingEventsRequest{TimeZone: "Invalid/Zone"}); err == nil {
		t.Fatal("invalid TimeZone succeeded")
	}
	errBase := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: false, LogID: "log_err", Error: "forbidden"}
	})
	errCal, _ := calendar.NewClient(errBase)
	if _, err := errCal.UpcomingEvents(t.Context(), calendar.UpcomingEventsRequest{}); !errors.Is(err, calendar.ErrProviderAPI) {
		t.Fatalf("err = %v, want ErrProviderAPI", err)
	}
}

// TestFreeSlots verifies slot filtering, calendar-level and top-level error
// rejection without leaking calendar emails, and validation errors.
func TestFreeSlots(t *testing.T) {
	t.Parallel()

	from := time.Date(2027, 2, 1, 9, 0, 0, 0, time.UTC)
	until := time.Date(2027, 2, 1, 18, 0, 0, 0, time.UTC)

	t.Run("filters_by_min_duration_and_valid_empty_list", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_slots",
				Data: json.RawMessage(`{
					"free_slots": [
						{"start": "2027-02-01T09:00:00Z", "end": "2027-02-01T09:15:00Z"},
						{"start": "2027-02-01T10:00:00Z", "end": "2027-02-01T11:00:00Z"}
					]
				}`),
			}
		})
		cal, _ := calendar.NewClient(base)
		res, err := cal.FreeSlots(t.Context(), calendar.FreeSlotsRequest{
			From:        from,
			Until:       until,
			MinDuration: 30 * time.Minute,
		})
		if err != nil {
			t.Fatalf("FreeSlots() error = %v", err)
		}
		if len(res.Slots) != 1 || res.Slots[0].Duration != time.Hour {
			t.Fatalf("Slots = %+v, want 1 slot of 1h", res.Slots)
		}

		// Recognized empty list succeeds with nil error.
		emptyBase := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_empty_slots",
				Data:       json.RawMessage(`{"free_slots":[]}`),
			}
		})
		emptyCal, _ := calendar.NewClient(emptyBase)
		emptyRes, err := emptyCal.FreeSlots(t.Context(), calendar.FreeSlotsRequest{From: from, Until: until})
		if err != nil || len(emptyRes.Slots) != 0 {
			t.Fatalf("FreeSlots(empty list) = %+v, err = %v", emptyRes, err)
		}
	})

	t.Run("per_calendar_free_intersection", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_inter",
				Data: json.RawMessage(`{
					"calendars": {
						"cal_a": {
							"errors": [],
							"free": [
								{"start": "2027-02-01T14:00:00Z", "end": "2027-02-01T17:00:00Z"},
								{"start": "2027-02-01T09:00:00Z", "end": "2027-02-01T12:00:00Z"}
							]
						},
						"cal_b": {
							"free": [
								{"start": "2027-02-01T10:00:00Z", "end": "2027-02-01T11:30:00Z"},
								{"start": "2027-02-01T10:00:00Z", "end": "2027-02-01T11:00:00Z"},
								{"start": "2027-02-01T13:00:00Z", "end": "2027-02-01T15:00:00Z"}
							]
						}
					}
				}`),
			}
		})
		cal, _ := calendar.NewClient(base)
		res, err := cal.FreeSlots(t.Context(), calendar.FreeSlotsRequest{
			Calendars: []string{"cal_a", "cal_b"},
			From:      from,
			Until:     until,
		})
		if err != nil {
			t.Fatalf("FreeSlots(calendars) error = %v", err)
		}
		if len(res.Slots) != 3 {
			t.Fatalf("Slots = %+v, want 3 intersected slots", res.Slots)
		}
		if res.Slots[0].Start.Format(time.RFC3339) != "2027-02-01T10:00:00Z" || res.Slots[0].End.Format(time.RFC3339) != "2027-02-01T11:00:00Z" {
			t.Fatalf("slot[0] = %+v", res.Slots[0])
		}
		if res.Slots[1].Start.Format(time.RFC3339) != "2027-02-01T10:00:00Z" || res.Slots[1].End.Format(time.RFC3339) != "2027-02-01T11:30:00Z" {
			t.Fatalf("slot[1] = %+v", res.Slots[1])
		}
		if res.Slots[2].Start.Format(time.RFC3339) != "2027-02-01T14:00:00Z" || res.Slots[2].End.Format(time.RFC3339) != "2027-02-01T15:00:00Z" {
			t.Fatalf("slot[2] = %+v", res.Slots[2])
		}
	})

	t.Run("opaque_non_empty_errors_returns_unavailable", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_opaque",
				Data:       json.RawMessage(`{"calendars":{"primary":{"errors":"access_denied","free":[]}}}`),
			}
		})
		cal, _ := calendar.NewClient(base)
		_, err := cal.FreeSlots(t.Context(), calendar.FreeSlotsRequest{From: from, Until: until})
		if !errors.Is(err, calendar.ErrFreeSlotsUnavailable) {
			t.Fatalf("err = %v, want ErrFreeSlotsUnavailable", err)
		}
	})

	t.Run("calendar_error_returns_error_without_email_leak", func(t *testing.T) {
		t.Parallel()

		const secretEmail = "privado@empresa.example"
		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_cal_err",
				Data: json.RawMessage(`{
					"calendars": {
						"` + secretEmail + `": {
							"errors": [{"domain": "global", "reason": "notFound"}],
							"busy": []
						}
					},
					"free_slots": [{"start": "2027-02-01T09:00:00Z", "end": "2027-02-01T18:00:00Z"}]
				}`),
			}
		})
		cal, _ := calendar.NewClient(base)
		_, err := cal.FreeSlots(t.Context(), calendar.FreeSlotsRequest{
			Calendars: []string{secretEmail},
			From:      from,
			Until:     until,
		})
		if !errors.Is(err, calendar.ErrFreeSlotsUnavailable) {
			t.Fatalf("err = %v, want ErrFreeSlotsUnavailable", err)
		}
		if strings.Contains(err.Error(), secretEmail) {
			t.Fatalf("calendar email leaked in error: %s", err.Error())
		}
		if !strings.Contains(err.Error(), "notFound") {
			t.Fatalf("expected reason in error: %s", err.Error())
		}
	})

	t.Run("top_level_errors_empty_reason", func(t *testing.T) {
		t.Parallel()

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_top_err",
				Data:       json.RawMessage(`{"errors":[{"domain":"global","reason":""}]}`),
			}
		})
		cal, _ := calendar.NewClient(base)
		_, err := cal.FreeSlots(t.Context(), calendar.FreeSlotsRequest{From: from, Until: until})
		if !errors.Is(err, calendar.ErrFreeSlotsUnavailable) {
			t.Fatalf("err = %v, want ErrFreeSlotsUnavailable", err)
		}
	})

	t.Run("unrecognized_payloads_and_validation_errors", func(t *testing.T) {
		t.Parallel()

		badPayloads := []json.RawMessage{
			nil,
			json.RawMessage(`{"unexpected":true}`),
			json.RawMessage(`{"free_slots":null}`),
			json.RawMessage(`{"free_slots":"bad"}`),
			json.RawMessage(`{"free_slots":[{"start":"bad","end":"2027-02-01T12:00:00Z"}]}`),
			json.RawMessage(`{"calendars":{"primary":{"busy":[]}}}`),
			json.RawMessage(`{"calendars":{"primary":{"free":[{"start":"2027-02-01T12:00:00Z","end":"2027-02-01T11:00:00Z"}]}}}`),
		}
		for i, payload := range badPayloads {
			base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
				return composio.ToolExecuteResponse{Successful: true, LogID: "log_unrec", Data: payload}
			})
			cal, _ := calendar.NewClient(base)
			res, err := cal.FreeSlots(t.Context(), calendar.FreeSlotsRequest{From: from, Until: until})
			if !errors.Is(err, calendar.ErrUnrecognizedResponse) {
				t.Fatalf("badPayloads[%d] err = %v, want ErrUnrecognizedResponse", i, err)
			}
			if res.LogID != "log_unrec" {
				t.Fatalf("badPayloads[%d] missing LogID: %+v", i, res)
			}
		}

		base := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{Successful: true, LogID: "log_ok", Data: json.RawMessage(`{"free_slots":[]}`)}
		})
		cal, _ := calendar.NewClient(base)

		cases := []calendar.FreeSlotsRequest{
			{Until: until},
			{From: until, Until: from},
			{From: from, Until: until, MinDuration: -time.Minute},
			{From: from, Until: until, TimeZone: "Invalid/TZ"},
			{From: from, Until: until, Calendars: []string{"  "}},
		}
		for i, tc := range cases {
			if _, err := cal.FreeSlots(t.Context(), tc); err == nil {
				t.Fatalf("case %d succeeded, want validation error", i)
			}
		}

		errBase := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{Successful: false, LogID: "log_err", Error: "quota exceeded"}
		})
		errCal, _ := calendar.NewClient(errBase)
		if _, err := errCal.FreeSlots(t.Context(), calendar.FreeSlotsRequest{From: from, Until: until}); !errors.Is(err, calendar.ErrProviderAPI) {
			t.Fatalf("err = %v, want ErrProviderAPI", err)
		}
	})
}

// TestRescheduleEvent verifies partial PATCH behavior (omitted fields are never
// sent so existing fields are not cleared), timezone conversion, and errors.
func TestRescheduleEvent(t *testing.T) {
	t.Parallel()

	var gotArgs map[string]any
	base := newInMemoryClient(t, nil, func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		if slug != calendar.SlugPatchEvent {
			t.Errorf("slug = %q, want %q", slug, calendar.SlugPatchEvent)
		}
		_ = json.Unmarshal(req.Arguments, &gotArgs)
		return composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_resched",
			Data: json.RawMessage(`{
				"id": "evt_42",
				"summary": "Reunião original",
				"status": "confirmed",
				"start": {"dateTime": "2027-03-01T14:00:00-03:00"},
				"end": {"dateTime": "2027-03-01T15:00:00-03:00"}
			}`),
		}
	})
	cal, _ := calendar.NewClient(base)

	start := time.Date(2027, 3, 1, 17, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	res, err := cal.RescheduleEvent(t.Context(), calendar.RescheduleEventRequest{
		EventID:  "evt_42",
		Start:    start,
		End:      end,
		TimeZone: "America/Sao_Paulo",
	})
	if err != nil {
		t.Fatalf("RescheduleEvent() error = %v", err)
	}
	if res.EventID != "evt_42" || res.Summary != "Reunião original" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if gotArgs["start_time"] != "2027-03-01T14:00:00-03:00" || gotArgs["end_time"] != "2027-03-01T15:00:00-03:00" {
		t.Fatalf("start_time/end_time = %v / %v", gotArgs["start_time"], gotArgs["end_time"])
	}
	for _, omitted := range []string{"summary", "description", "location", "attendees", "send_updates"} {
		if _, present := gotArgs[omitted]; present {
			t.Fatalf("omitted field %q must not be sent in PATCH payload: %+v", omitted, gotArgs)
		}
	}

	// Validation errors.
	cases := []calendar.RescheduleEventRequest{
		{Start: start, End: end},
		{EventID: "evt_42", End: end},
		{EventID: "evt_42", Start: end, End: start},
		{EventID: "evt_42", Start: start, End: end, TimeZone: "Invalid/Zone"},
	}
	for i, tc := range cases {
		if _, err := cal.RescheduleEvent(t.Context(), tc); err == nil {
			t.Fatalf("case %d succeeded, want validation error", i)
		}
	}

	// Uncertain result when response omits event ID.
	noIDBase := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: true, LogID: "log_noid", Data: json.RawMessage(`"bad"`)}
	})
	noIDCal, _ := calendar.NewClient(noIDBase)
	if _, err := noIDCal.RescheduleEvent(t.Context(), calendar.RescheduleEventRequest{
		EventID: "evt_42",
		Start:   start,
		End:     end,
	}); !errors.Is(err, calendar.ErrEventResultUncertain) {
		t.Fatalf("err = %v, want ErrEventResultUncertain", err)
	}

	// Upstream error propagation.
	errBase := newInMemoryClient(t, nil, func(string, composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{Successful: false, LogID: "log_err", Error: "not found"}
	})
	errCal, _ := calendar.NewClient(errBase)
	if _, err := errCal.RescheduleEvent(t.Context(), calendar.RescheduleEventRequest{
		EventID: "evt_42",
		Start:   start,
		End:     end,
	}); !errors.Is(err, calendar.ErrProviderAPI) {
		t.Fatalf("err = %v, want ErrProviderAPI", err)
	}
}
