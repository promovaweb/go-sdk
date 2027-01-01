package zoom

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// decodeExecArgs extracts the "arguments" map from a Composio execute request.
func decodeExecArgs(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	var body struct {
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
	return body.Arguments
}

// TestScheduleMeetingPreservesWallClockAndDST verifies ScheduleMeeting wall-clock preservation across DST zones and secret redaction.
func TestScheduleMeetingPreservesWallClockAndDST(t *testing.T) {
	t.Parallel()

	locNY, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("load America/New_York: %v", err)
	}
	locSP, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatalf("load America/Sao_Paulo: %v", err)
	}

	tests := []struct {
		name      string
		start     time.Time
		tz        string
		wantStart string
		wantTZ    string
	}{
		{
			name:      "DST spring-forward day in New York",
			start:     time.Date(2027, 3, 14, 9, 30, 0, 0, locNY),
			tz:        "",
			wantStart: "2027-03-14T09:30:00",
			wantTZ:    "America/New_York",
		},
		{
			name:      "DST fall-back day in New York with explicit timezone",
			start:     time.Date(2027, 11, 7, 14, 0, 0, 0, time.UTC),
			tz:        "America/New_York",
			wantStart: "2027-11-07T14:00:00",
			wantTZ:    "America/New_York",
		},
		{
			name:      "Sao Paulo explicit timezone",
			start:     time.Date(2027, 5, 20, 10, 15, 0, 0, locSP),
			tz:        "America/Sao_Paulo",
			wantStart: "2027-05-20T10:15:00",
			wantTZ:    "America/Sao_Paulo",
		},
		{
			name:      "UTC appends Z suffix",
			start:     time.Date(2027, 6, 1, 16, 0, 0, 0, time.UTC),
			tz:        "Etc/UTC",
			wantStart: "2027-06-01T16:00:00Z",
			wantTZ:    "UTC",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var gotArgs map[string]any
			var calls atomic.Int32
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				gotArgs = decodeExecArgs(t, r)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{
					"successful": true,
					"log_id": "log_sched_1",
					"data": {
						"id": 8376799181923456789,
						"uuid": "/dst//uuid==",
						"topic": "  Reuniao DST  ",
						"start_time": "2027-03-14T09:30:00",
						"timezone": "America/New_York",
						"duration": 45,
						"join_url": "https://us02web.zoom.us/j/83767991819?pwd=JoinSecret99",
						"start_url": "https://us02web.zoom.us/s/83767991819?zak=HostSecretZAK",
						"password": "PassSecret42"
					}
				}`))
			})

			dur := int64(45)
			wr := true
			res, err := client.ScheduleMeeting(context.Background(), ScheduleMeetingRequest{
				Topic:           "  Reuniao DST  ",
				Agenda:          "  Pauta sem trim  ",
				StartTime:       tc.start,
				Timezone:        tc.tz,
				DurationMinutes: &dur,
				WaitingRoom:     &wr,
				AutoRecording:   "cloud",
			})
			if err != nil {
				t.Fatalf("ScheduleMeeting failed: %v", err)
			}
			if calls.Load() != 1 {
				t.Fatalf("expected 1 HTTP call, got %d", calls.Load())
			}
			if gotArgs["start_time"] != tc.wantStart || gotArgs["timezone"] != tc.wantTZ {
				t.Fatalf("sent start_time=%v timezone=%v, want %q / %q", gotArgs["start_time"], gotArgs["timezone"], tc.wantStart, tc.wantTZ)
			}
			if gotArgs["topic"] != "  Reuniao DST  " || gotArgs["agenda"] != "  Pauta sem trim  " {
				t.Fatalf("topic/agenda must not be trimmed: %v / %v", gotArgs["topic"], gotArgs["agenda"])
			}
			if res.ID != "8376799181923456789" {
				t.Fatalf("ID = %q, want full 64-bit precision string", res.ID)
			}
			if res.JoinURL != "https://us02web.zoom.us/j/83767991819?pwd=JoinSecret99" {
				t.Fatalf("JoinURL field should remain accessible, got %q", res.JoinURL)
			}
			if res.StartURL.Value() != "https://us02web.zoom.us/s/83767991819?zak=HostSecretZAK" {
				t.Fatalf("StartURL.Value() mismatch: %q", res.StartURL.Value())
			}
			if res.Password.Value() != "PassSecret42" {
				t.Fatalf("Password.Value() mismatch: %q", res.Password.Value())
			}
			if res.DurationMinutes == nil || *res.DurationMinutes != 45 {
				t.Fatalf("DurationMinutes = %v, want 45", res.DurationMinutes)
			}

			// Verify secrets and pwd= are masked in String, GoString, %v, %+v, %#v.
			for _, formatted := range []string{
				res.String(),
				res.GoString(),
				fmt.Sprintf("%v", res),
				fmt.Sprintf("%+v", res),
				fmt.Sprintf("%#v", res),
			} {
				for _, leak := range []string{"JoinSecret99", "HostSecretZAK", "PassSecret42"} {
					if strings.Contains(formatted, leak) {
						t.Errorf("secret %q leaked in ScheduledMeeting format: %s", leak, formatted)
					}
				}
			}
		})
	}
}

// TestScheduleMeetingValidationAndErrors verifies ScheduleMeeting input validation and error paths.
func TestScheduleMeetingValidationAndErrors(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		t.Error("unexpected HTTP call on validation failure")
		w.WriteHeader(http.StatusInternalServerError)
	})

	now := time.Date(2027, 4, 1, 10, 0, 0, 0, time.UTC)
	neg := int64(-10)

	cases := []ScheduleMeetingRequest{
		{Topic: "   ", StartTime: now, Timezone: "UTC"},
		{Topic: "Sync", Timezone: "UTC"},
		{Topic: "Sync", StartTime: now, Timezone: "UTC", Agenda: strings.Repeat("a", maxAgendaRunes+1)},
		{Topic: "Sync", StartTime: now, Timezone: "UTC", DurationMinutes: &neg},
		{Topic: "Sync", StartTime: now, Timezone: "UTC", AutoRecording: "invalid"},
		{Topic: "Sync", StartTime: time.Date(2027, 4, 1, 10, 0, 0, 0, time.Local)},
		{Topic: "Sync", StartTime: now, Timezone: "Mars/Olympus"},
	}
	for i, req := range cases {
		if _, err := client.ScheduleMeeting(context.Background(), req); err == nil {
			t.Errorf("case %d: expected validation error", i)
		}
	}

	// Uncertain result when neither ID nor JoinURL is returned.
	uncertainClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_u","data":{"topic":"Sync"}}`))
	})
	res, err := uncertainClient.ScheduleMeeting(context.Background(), ScheduleMeetingRequest{
		Topic:     "Sync",
		StartTime: now,
		Timezone:  "UTC",
	})
	if !errors.Is(err, ErrMeetingResultUncertain) || res.LogID != "log_u" || len(res.Raw) == 0 {
		t.Fatalf("expected ErrMeetingResultUncertain with LogID/Raw, got err=%v res=%+v", err, res)
	}

	// Unrecognized non-object payload.
	badClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_b","data":["not-an-object"]}`))
	})
	res, err = badClient.ScheduleMeeting(context.Background(), ScheduleMeetingRequest{
		Topic:     "Sync",
		StartTime: now,
		Timezone:  "UTC",
	})
	if !errors.Is(err, ErrUnrecognizedResponse) || res.LogID != "log_b" {
		t.Fatalf("expected ErrUnrecognizedResponse, got err=%v logID=%q", err, res.LogID)
	}

	// Upstream API failure must not retry and preserves LogID/Raw.
	var calls atomic.Int32
	errClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":false,"error":"rate limit exceeded","data":{"code":429},"log_id":"log_err"}`))
	})
	res, err = errClient.ScheduleMeeting(context.Background(), ScheduleMeetingRequest{
		Topic:     "Sync",
		StartTime: now,
		Timezone:  "UTC",
	})
	if !errors.Is(err, ErrProviderAPI) || calls.Load() != 1 || res.LogID != "log_err" {
		t.Fatalf("expected single-shot ErrProviderAPI with LogID, got err=%v calls=%d logID=%q", err, calls.Load(), res.LogID)
	}
}

// TestUpcomingMeetingsPaginationAndErrors verifies UpcomingMeetings pagination, truncation, and cursor-loop detection.
func TestUpcomingMeetingsPaginationAndErrors(t *testing.T) {
	t.Parallel()

	var page int
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		page++
		args := decodeExecArgs(t, r)
		w.Header().Set("Content-Type", "application/json")
		if page == 1 {
			if args["user_id"] != "me" || args["type"] != "upcoming" {
				t.Errorf("unexpected page 1 args: %v", args)
			}
			_, _ = w.Write([]byte(`{
				"successful": true,
				"log_id": "log_p1",
				"data": {
					"next_page_token": "tok_2",
					"meetings": [
						{"id": 9007199254740993, "uuid": "u1", "topic": "Aula 1", "type": 2, "duration": "60", "join_url": "https://zoom.us/j/1?pwd=HideMe1"}
					]
				}
			}`))
			return
		}
		if args["next_page_token"] != "tok_2" {
			t.Errorf("expected next_page_token=tok_2, got %v", args["next_page_token"])
		}
		_, _ = w.Write([]byte(`{
			"successful": true,
			"log_id": "log_p2",
			"data": {
				"meetings": [
					{"id": "9007199254740995", "uuid": "u2", "topic": "Aula 2"}
				]
			}
		}`))
	})

	res, err := client.UpcomingMeetings(context.Background(), UpcomingMeetingsRequest{
		From:     "2027-01-01",
		To:       "2027-01-31",
		Timezone: "UTC",
		PageSize: 10,
	})
	if err != nil {
		t.Fatalf("UpcomingMeetings failed: %v", err)
	}
	if res.PagesRead != 2 || len(res.Meetings) != 2 || res.Truncated {
		t.Fatalf("unexpected result: pages=%d count=%d truncated=%v", res.PagesRead, len(res.Meetings), res.Truncated)
	}
	if res.Meetings[0].ID != "9007199254740993" || res.Meetings[1].ID != "9007199254740995" {
		t.Fatalf("IDs lost precision: %q, %q", res.Meetings[0].ID, res.Meetings[1].ID)
	}
	if res.Meetings[1].DurationMinutes != nil || res.Meetings[0].DurationMinutes == nil || *res.Meetings[0].DurationMinutes != 60 {
		t.Fatalf("DurationMinutes mismatch: [0]=%v [1]=%v", res.Meetings[0].DurationMinutes, res.Meetings[1].DurationMinutes)
	}
	if len(res.LogIDs) != 2 || len(res.Raws) != 2 {
		t.Fatalf("expected 2 LogIDs and 2 Raws, got %d / %d", len(res.LogIDs), len(res.Raws))
	}
	for _, s := range []string{res.String(), res.GoString(), res.Meetings[0].String(), res.Meetings[0].GoString()} {
		if strings.Contains(s, "HideMe1") {
			t.Errorf("pwd leaked in formatted output: %s", s)
		}
	}

	// MaxItems truncation without misleading cursor.
	maxItemsClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_mi","data":{"meetings":[{"id":1},{"id":2}]}}`))
	})
	miRes, err := maxItemsClient.UpcomingMeetings(context.Background(), UpcomingMeetingsRequest{MaxItems: 1})
	if err != nil || !miRes.Truncated || len(miRes.Meetings) != 1 {
		t.Fatalf("MaxItems failed: err=%v truncated=%v len=%d", err, miRes.Truncated, len(miRes.Meetings))
	}

	// Repeated page token returns ErrRepeatedPageToken with partial data.
	loopClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_loop","data":{"next_page_token":"same","meetings":[{"id":1}]}}`))
	})
	loopRes, err := loopClient.UpcomingMeetings(context.Background(), UpcomingMeetingsRequest{MaxPages: 5})
	if !errors.Is(err, ErrRepeatedPageToken) || len(loopRes.Meetings) != 2 || len(loopRes.LogIDs) != 2 {
		t.Fatalf("expected ErrRepeatedPageToken with partials, got err=%v len=%d", err, len(loopRes.Meetings))
	}

	// MaxPages reached with more pages remaining sets Truncated.
	truncRes, err := loopClient.UpcomingMeetings(context.Background(), UpcomingMeetingsRequest{MaxPages: 1})
	if err != nil || !truncRes.Truncated || len(truncRes.Meetings) != 1 {
		t.Fatalf("expected Truncated=true on MaxPages=1, got err=%v trunc=%v", err, truncRes.Truncated)
	}

	// Recognized empty response without meetings array (total_records=0).
	emptyClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_e","data":{"total_records":0}}`))
	})
	eRes, err := emptyClient.UpcomingMeetings(context.Background(), UpcomingMeetingsRequest{})
	if err != nil || len(eRes.Meetings) != 0 {
		t.Fatalf("expected empty recognized list, got err=%v len=%d", err, len(eRes.Meetings))
	}

	// Unrecognized response, invalid item, and mid-pagination error.
	badShape := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_x","data":{"unexpected":true}}`))
	})
	if _, err := badShape.UpcomingMeetings(context.Background(), UpcomingMeetingsRequest{}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", err)
	}

	nonObj := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_x","data":"plain"}`))
	})
	if _, err := nonObj.UpcomingMeetings(context.Background(), UpcomingMeetingsRequest{}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for non-object, got %v", err)
	}

	badItem := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_bi","data":{"meetings":["not-an-object"]}}`))
	})
	if _, err := badItem.UpcomingMeetings(context.Background(), UpcomingMeetingsRequest{}); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for bad item, got %v", err)
	}

	errOnPage := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":false,"error":"forbidden","data":{"code":403},"log_id":"log_403"}`))
	})
	if errRes, err := errOnPage.UpcomingMeetings(context.Background(), UpcomingMeetingsRequest{}); !errors.Is(err, ErrProviderAPI) || len(errRes.LogIDs) != 1 {
		t.Fatalf("expected ErrProviderAPI with LogIDs, got err=%v logIDs=%v", err, errRes.LogIDs)
	}

	// Validation errors.
	valCases := []UpcomingMeetingsRequest{
		{PageSize: -1},
		{MaxPages: -1},
		{MaxItems: -1},
		{Type: "bogus"},
		{From: "bad-date"},
		{To: "bad-date"},
		{From: "2027-02-10", To: "2027-02-01"},
		{Timezone: "Invalid/Zone"},
	}
	for i, req := range valCases {
		if _, err := emptyClient.UpcomingMeetings(context.Background(), req); err == nil {
			t.Errorf("valCase %d: expected validation error", i)
		}
	}
}

// TestAttendanceReportOverlapIdentityAndEncoding verifies overlap merging, IdentityUncertain, and UUID double-encoding.
func TestAttendanceReportOverlapIdentityAndEncoding(t *testing.T) {
	t.Parallel()

	var gotMeetingID string
	var page int
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		page++
		args := decodeExecArgs(t, r)
		gotMeetingID, _ = args["meeting_id"].(string)
		w.Header().Set("Content-Type", "application/json")
		if page == 1 {
			// Alice has 2 overlapping sessions (10:00-10:30 and 10:15-10:45 => 45m total)
			// plus a separate session (11:00-11:10 => +10m = 55m total).
			// Bob (identified by email) and another "Bob" with ONLY name must NOT merge!
			_, _ = w.Write([]byte(`{
				"successful": true,
				"log_id": "log_att_1",
				"data": {
					"next_page_token": "att_p2",
					"participants": [
						{"user_email": "alice@example.com", "user_id": "u1", "name": "Alice", "join_time": "2027-01-10T10:00:00Z", "leave_time": "2027-01-10T10:30:00Z"},
						{"user_email": "ALICE@example.com", "name": "Alice Phone", "join_time": "2027-01-10T10:15:00Z", "leave_time": "2027-01-10T10:45:00Z"},
						{"user_email": "alice@example.com", "join_time": "2027-01-10T11:00:00Z", "leave_time": "2027-01-10T11:10:00Z"},
						{"user_email": "bob@example.com", "name": "Bob", "join_time": "2027-01-10T10:05:00Z", "leave_time": "2027-01-10T10:25:00Z"},
						{"name": "Bob", "join_time": "2027-01-10T10:06:00Z", "leave_time": "2027-01-10T10:16:00Z"}
					]
				}
			}`))
			return
		}
		_, _ = w.Write([]byte(`{
			"successful": true,
			"log_id": "log_att_2",
			"data": {
				"participants": [
					{"user_id": "u_ongoing", "name": "Carol", "join_time": "2027-01-10T10:20:00Z"},
					{"id": "rec_only_dur", "name": "Dan", "duration": 180},
					{"user_email": "alice@example.com", "user_id": "u1", "name": "Alice", "join_time": "2027-01-10T10:00:00Z", "leave_time": "2027-01-10T10:20:00Z"}
				]
			}
		}`))
	})

	res, err := client.AttendanceReport(context.Background(), AttendanceRequest{
		MeetingID: "/uuid//withSlashes==",
		PageSize:  50,
	})
	if err != nil {
		t.Fatalf("AttendanceReport failed: %v", err)
	}
	wantEncoded := EncodeZoomUUID("/uuid//withSlashes==")
	if gotMeetingID != wantEncoded || res.MeetingID != wantEncoded {
		t.Fatalf("expected double-encoded UUID %q, got %q", wantEncoded, gotMeetingID)
	}
	if res.PagesRead != 2 || len(res.Entries) != 5 {
		t.Fatalf("expected 2 pages and 5 distinct entries, got pages=%d entries=%d", res.PagesRead, len(res.Entries))
	}

	byKey := make(map[string]AttendanceEntry, len(res.Entries))
	for _, e := range res.Entries {
		byKey[e.Key] = e
	}

	alice := byKey["email:alice@example.com"]
	if alice.TotalDuration != 55*time.Minute || alice.Sessions != 4 || alice.IdentityUncertain {
		t.Fatalf("Alice mismatch: %+v", alice)
	}
	bobEmail := byKey["email:bob@example.com"]
	bobName := byKey["name:Bob"]
	if bobEmail.TotalDuration != 20*time.Minute || bobEmail.IdentityUncertain {
		t.Fatalf("Bob (email) mismatch: %+v", bobEmail)
	}
	if bobName.TotalDuration != 10*time.Minute || !bobName.IdentityUncertain {
		t.Fatalf("Bob (name-only) must have IdentityUncertain=true: %+v", bobName)
	}
	carol := byKey["user:u_ongoing"]
	if !carol.Ongoing || carol.EndEstimated || carol.TotalDuration != 0 {
		t.Fatalf("Carol ongoing mismatch: %+v", carol)
	}
	dan := byKey["id:rec_only_dur"]
	if dan.TotalDuration != 3*time.Minute || dan.FirstJoin != nil {
		t.Fatalf("Dan fallback duration mismatch: %+v", dan)
	}

	// Test MeetingEndTime caps open session with EndEstimated=true.
	endTime := time.Date(2027, 1, 10, 10, 50, 0, 0, time.UTC)
	estClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"successful": true,
			"log_id": "log_est",
			"data": {
				"participants": [
					{"user_id": "u_open", "join_time": "2027-01-10T10:20:00Z"},
					{"user_id": "u_open", "name": "Carol", "user_email": "carol@example.com", "join_time": "2027-01-10T10:10:00Z", "leave_time": "2027-01-10T10:15:00Z"}
				]
			}
		}`))
	})
	estRes, err := estClient.AttendanceReport(context.Background(), AttendanceRequest{
		MeetingID:      "83767991819",
		MeetingEndTime: &endTime,
	})
	if err != nil {
		t.Fatalf("AttendanceReport with MeetingEndTime failed: %v", err)
	}
	if len(estRes.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(estRes.Entries))
	}
	// First entry (10:20 -> 10:50) is EndEstimated=true, 30m.
	var foundEst bool
	for _, e := range estRes.Entries {
		if e.Key == "user:u_open" {
			foundEst = true
			if !e.EndEstimated || e.Ongoing || e.TotalDuration != 30*time.Minute {
				t.Fatalf("EndEstimated entry mismatch: %+v", e)
			}
		}
	}
	if !foundEst {
		t.Fatal("missing user:u_open entry")
	}
}

// TestAttendanceReportEdgeAndErrorCases verifies AttendanceReport validation, missing identifiers, and error handling.
func TestAttendanceReportEdgeAndErrorCases(t *testing.T) {
	t.Parallel()

	// Participant without any identifier returns ErrUnrecognizedResponse + partials.
	noIDClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"successful": true,
			"log_id": "log_noid",
			"data": {
				"participants": [
					{"user_id": "u1", "name": "Alice", "join_time": "2027-01-10T10:00:00Z", "leave_time": "2027-01-10T10:05:00Z"},
					{"join_time": "2027-01-10T10:00:00Z"}
				]
			}
		}`))
	})
	res, err := noIDClient.AttendanceReport(context.Background(), AttendanceRequest{MeetingID: "123"})
	if !errors.Is(err, ErrUnrecognizedResponse) || len(res.Entries) != 1 {
		t.Fatalf("expected ErrUnrecognizedResponse with 1 partial entry, got err=%v entries=%d", err, len(res.Entries))
	}

	// Validation errors.
	if _, err = noIDClient.AttendanceReport(context.Background(), AttendanceRequest{}); err == nil {
		t.Fatal("expected error for empty MeetingID")
	}
	if _, err = noIDClient.AttendanceReport(context.Background(), AttendanceRequest{MeetingID: "1", PageSize: -1}); err == nil {
		t.Fatal("expected error for negative PageSize")
	}
	if _, err = noIDClient.AttendanceReport(context.Background(), AttendanceRequest{MeetingID: "1", MaxPages: -1}); err == nil {
		t.Fatal("expected error for negative MaxPages")
	}

	// Repeated token and MaxPages truncation.
	loopClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_l","data":{"next_page_token":"dup","participants":[{"user_id":"u1","name":"A","duration":60}]}}`))
	})
	if _, lErr := loopClient.AttendanceReport(context.Background(), AttendanceRequest{MeetingID: "1", MaxPages: 3}); !errors.Is(lErr, ErrRepeatedPageToken) {
		t.Fatalf("expected ErrRepeatedPageToken, got %v", lErr)
	}
	if trunc, tErr := loopClient.AttendanceReport(context.Background(), AttendanceRequest{MeetingID: "1", MaxPages: 1}); tErr != nil || !trunc.Truncated {
		t.Fatalf("expected Truncated=true, got err=%v trunc=%v", tErr, trunc.Truncated)
	}

	// Recognized empty response, unrecognized shape, bad item, API error, and backfill metadata.
	emptyClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_e","data":{"total_records":0}}`))
	})
	if eRes, eErr := emptyClient.AttendanceReport(context.Background(), AttendanceRequest{MeetingID: "1"}); eErr != nil || len(eRes.Entries) != 0 {
		t.Fatalf("expected empty recognized attendance, got err=%v len=%d", eErr, len(eRes.Entries))
	}

	unrecClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_u","data":{"foo":"bar"}}`))
	})
	if _, uErr := unrecClient.AttendanceReport(context.Background(), AttendanceRequest{MeetingID: "1"}); !errors.Is(uErr, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse, got %v", uErr)
	}

	nonObjClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_no","data":"str"}`))
	})
	if _, noErr := nonObjClient.AttendanceReport(context.Background(), AttendanceRequest{MeetingID: "1"}); !errors.Is(noErr, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for non-object, got %v", noErr)
	}

	badItemClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_bi","data":{"participants":[123]}}`))
	})
	if _, biErr := badItemClient.AttendanceReport(context.Background(), AttendanceRequest{MeetingID: "1"}); !errors.Is(biErr, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for bad item, got %v", biErr)
	}

	apiErrClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":false,"error":"not found","data":{"code":3001},"log_id":"log_err"}`))
	})
	if _, aErr := apiErrClient.AttendanceReport(context.Background(), AttendanceRequest{MeetingID: "1"}); !errors.Is(aErr, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", aErr)
	}

	// Backfill missing fields on second record for same key & sorting without FirstJoin.
	backfillClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"successful": true,
			"log_id": "log_bf",
			"data": {
				"participants": [
					{"user_email": "bf@example.com", "duration": 10},
					{"user_email": "bf@example.com", "user_id": "u_bf", "name": "Filled", "join_time": "2027-01-10T10:10:00Z", "leave_time": "2027-01-10T10:20:00Z"},
					{"id": "rec2", "join_time": "2027-01-10T10:05:00Z", "leave_time": "2027-01-10T10:08:00Z"},
					{"id": "rec3", "duration": 30},
					{"id": "rec4", "duration": 40}
				]
			}
		}`))
	})
	bfRes, err := backfillClient.AttendanceReport(context.Background(), AttendanceRequest{MeetingID: "1"})
	if err != nil || len(bfRes.Entries) != 4 {
		t.Fatalf("backfill failed: err=%v len=%d", err, len(bfRes.Entries))
	}
}

// TestMeetingRecordingsAndDeleteRecordings verifies recording metadata protection and trash-by-default deletion safety.
func TestMeetingRecordingsAndDeleteRecordings(t *testing.T) {
	t.Parallel()

	var gotArgs map[string]any
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotArgs = decodeExecArgs(t, r)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"successful": true,
			"log_id": "log_rec_1",
			"data": {
				"data": {
					"id": 83767991819,
					"uuid": "/rec//uuid==",
					"topic": "Gravacao",
					"duration": 60,
					"total_size": 1048576,
					"recording_count": 1,
					"share_url": "https://zoom.us/rec/share/abc",
					"password": "RecSecretPassword",
					"download_access_token": "eyJhbGciOi.DownloadTokenSecret",
					"recording_files": [
						{"id": "f1", "meeting_id": "/rec//uuid==", "file_type": "MP4", "file_extension": "MP4", "file_size": 1048576, "download_url": "https://zoom.us/rec/download/1", "status": "completed"}
					]
				}
			}
		}`))
	})

	ttl := int64(3600)
	res, err := client.MeetingRecordings(context.Background(), MeetingRecordingsRequest{
		MeetingID:            "/rec//uuid==",
		IncludeDownloadToken: true,
		TokenTTLSeconds:      &ttl,
	})
	if err != nil {
		t.Fatalf("MeetingRecordings failed: %v", err)
	}
	if gotArgs["meeting_id"] != EncodeZoomUUID("/rec//uuid==") || gotArgs["include_fields"] != "download_access_token" {
		t.Fatalf("unexpected args: %v", gotArgs)
	}
	if len(res.Files) != 1 || res.Password.Value() != "RecSecretPassword" || res.DownloadAccessToken.Value() != "eyJhbGciOi.DownloadTokenSecret" {
		t.Fatalf("unexpected recordings result: %+v", res)
	}
	for _, s := range []string{res.String(), res.GoString(), fmt.Sprintf("%+v", res), fmt.Sprintf("%#v", res)} {
		if strings.Contains(s, "RecSecretPassword") || strings.Contains(s, "DownloadTokenSecret") {
			t.Errorf("recording secret leaked: %s", s)
		}
	}

	// Validation errors (Lesson 1: TokenTTLSeconds without IncludeDownloadToken rejected!).
	neg := int64(-1)
	if _, err = client.MeetingRecordings(context.Background(), MeetingRecordingsRequest{}); err == nil {
		t.Fatal("expected error for empty MeetingID")
	}
	if _, err = client.MeetingRecordings(context.Background(), MeetingRecordingsRequest{MeetingID: "1", TokenTTLSeconds: &ttl}); err == nil {
		t.Fatal("expected error when TokenTTLSeconds set without IncludeDownloadToken")
	}
	if _, err = client.MeetingRecordings(context.Background(), MeetingRecordingsRequest{MeetingID: "1", IncludeDownloadToken: true, TokenTTLSeconds: &neg}); err == nil {
		t.Fatal("expected error for negative TokenTTLSeconds")
	}

	// Unrecognized, non-object, bad file item, and API error.
	for _, payload := range []string{
		`{"successful":true,"log_id":"l","data":"not-obj"}`,
		`{"successful":true,"log_id":"l","data":{"other":1}}`,
		`{"successful":true,"log_id":"l","data":{"recording_files":["bad"]}}`,
	} {
		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(payload))
		})
		if _, rErr := c.MeetingRecordings(context.Background(), MeetingRecordingsRequest{MeetingID: "1"}); !errors.Is(rErr, ErrUnrecognizedResponse) {
			t.Fatalf("payload %s: expected ErrUnrecognizedResponse, got %v", payload, rErr)
		}
	}
	errRec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":false,"error":"not found","data":{"code":3301},"log_id":"l_err"}`))
	})
	if _, rErr := errRec.MeetingRecordings(context.Background(), MeetingRecordingsRequest{MeetingID: "1"}); !errors.Is(rErr, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", rErr)
	}

	// DeleteRecordings: trash by default, permanent requires ConfirmPermanentDelete.
	var lastSlug string
	var delArgs map[string]any
	delClient := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if idx := strings.LastIndex(r.URL.Path, "/"); idx >= 0 {
			lastSlug = r.URL.Path[idx+1:]
		}
		delArgs = decodeExecArgs(t, r)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_del","data":{"deleted":true}}`))
	})

	if _, dErr := delClient.DeleteRecordings(context.Background(), DeleteRecordingsRequest{}); dErr == nil {
		t.Fatal("expected error for empty MeetingID")
	}
	if _, dErr := delClient.DeleteRecordings(context.Background(), DeleteRecordingsRequest{MeetingID: "1", Permanent: true}); !errors.Is(dErr, ErrConfirmationRequired) {
		t.Fatalf("expected ErrConfirmationRequired, got %v", dErr)
	}
	if _, dErr := delClient.DeleteRecordings(context.Background(), DeleteRecordingsRequest{MeetingID: "1", ConfirmPermanentDelete: true}); dErr == nil {
		t.Fatal("expected error when ConfirmPermanentDelete=true without Permanent=true")
	}

	// Default moves whole meeting recordings to trash.
	d1, err := delClient.DeleteRecordings(context.Background(), DeleteRecordingsRequest{MeetingID: "/m//1=="})
	if err != nil || d1.Action != "trash" || lastSlug != SlugDeleteMeetingRecordings || delArgs["action"] != "trash" {
		t.Fatalf("default delete mismatch: err=%v d1=%+v slug=%s args=%v", err, d1, lastSlug, delArgs)
	}
	// Permanent single file delete with explicit confirmation.
	d2, err := delClient.DeleteRecordings(context.Background(), DeleteRecordingsRequest{
		MeetingID:              "83767991819",
		RecordingID:            "file_99",
		Permanent:              true,
		ConfirmPermanentDelete: true,
	})
	if err != nil || d2.Action != "delete" || lastSlug != SlugDeleteRecordingFile || delArgs["action"] != "delete" || delArgs["recordingId"] != "file_99" {
		t.Fatalf("permanent file delete mismatch: err=%v d2=%+v slug=%s args=%v", err, d2, lastSlug, delArgs)
	}
	// Error preserves LogID.
	if dErr, err := errRec.DeleteRecordings(context.Background(), DeleteRecordingsRequest{MeetingID: "1"}); !errors.Is(err, ErrProviderAPI) || dErr.LogID != "l_err" {
		t.Fatalf("expected ErrProviderAPI with LogID, got err=%v logID=%q", err, dErr.LogID)
	}
}

// TestMeetingTranscript verifies verbatim transcript retrieval and WebVTT cue parsing.
func TestMeetingTranscript(t *testing.T) {
	t.Parallel()

	vtt := "WEBVTT\r\n\r\n1\r\n00:00:01.000 --> 00:00:04.500\r\nLuiz:   Ola pessoal  \r\n\r\n2\r\n00:00:05.000 --> 00:00:08.000 align:start\r\nSem locutor  \r\n\r\n3\r\n --> \r\n\r\n4\r\n00:00:09.000 --> 00:00:10.000\r\n\r\n"

	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		raw, _ := json.Marshal(map[string]any{"transcript": vtt, "file_name": "aula.vtt"})
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_tr","data":` + string(raw) + `}`))
	})

	if _, err := client.MeetingTranscript(context.Background(), MeetingTranscriptRequest{}); err == nil {
		t.Fatal("expected error for empty MeetingID")
	}

	res, err := client.MeetingTranscript(context.Background(), MeetingTranscriptRequest{MeetingID: "/tr//1==", FileName: "aula.vtt"})
	if err != nil {
		t.Fatalf("MeetingTranscript failed: %v", err)
	}
	if res.Content != vtt {
		t.Fatalf("Content was modified/trimmed: got %q", res.Content)
	}
	if len(res.Cues) != 2 || res.Cues[0].Speaker != "Luiz" || res.Cues[0].Text != "  Ola pessoal  " || res.Cues[1].Text != "Sem locutor  " {
		t.Fatalf("unexpected cues: %+v", res.Cues)
	}

	// Raw JSON string transcript (non-VTT).
	rawStrClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_s","data":"  plain text  "}`))
	})
	sRes, err := rawStrClient.MeetingTranscript(context.Background(), MeetingTranscriptRequest{MeetingID: "1"})
	if err != nil || sRes.Content != "  plain text  " || len(sRes.Cues) != 0 {
		t.Fatalf("raw string transcript mismatch: err=%v res=%+v", err, sRes)
	}

	// Nested file object metadata.
	fileClient := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_f","data":{"file":{"name":"t.vtt","s3url":"https://s3.example/t.vtt","content":"hello"}}}`))
	})
	fRes, err := fileClient.MeetingTranscript(context.Background(), MeetingTranscriptRequest{MeetingID: "1"})
	if err != nil || fRes.FileName != "t.vtt" || fRes.DownloadURL != "https://s3.example/t.vtt" || fRes.Content != "hello" {
		t.Fatalf("nested file transcript mismatch: err=%v res=%+v", err, fRes)
	}

	// Unrecognized and API error.
	for _, payload := range []string{
		`{"successful":true,"log_id":"l","data":[1,2]}`,
		`{"successful":true,"log_id":"l","data":{"unrelated":true}}`,
	} {
		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(payload))
		})
		if _, err := c.MeetingTranscript(context.Background(), MeetingTranscriptRequest{MeetingID: "1"}); !errors.Is(err, ErrUnrecognizedResponse) {
			t.Fatalf("payload %s: expected ErrUnrecognizedResponse, got %v", payload, err)
		}
	}
	errTr := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":false,"error":"not found","data":{"code":404},"log_id":"l_e"}`))
	})
	if _, err := errTr.MeetingTranscript(context.Background(), MeetingTranscriptRequest{MeetingID: "1"}); !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
}

// TestMeetingSummaryDirectAndRecurringResolution verifies direct UUID and recurring instance resolution for MeetingSummary.
func TestMeetingSummaryDirectAndRecurringResolution(t *testing.T) {
	t.Parallel()

	// Recurring meeting: resolve latest instance UUID via ListPastMeetingInstances,
	// double-URL-encode UUID with leading "/", then call GetMeetingSummary.
	var gotSummaryMeetingID string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, SlugListPastMeetingInstances) {
			_, _ = w.Write([]byte(`{
				"successful": true,
				"log_id": "log_inst",
				"data": {
					"meetings": [
						{"uuid": "old-uuid", "start_time": "2027-01-01T10:00:00Z"},
						{"uuid": "/latest//uuid==", "start_time": "2027-01-08T10:00:00Z"}
					]
				}
			}`))
			return
		}
		args := decodeExecArgs(t, r)
		gotSummaryMeetingID, _ = args["meetingId"].(string)
		_, _ = w.Write([]byte(`{
			"successful": true,
			"log_id": "log_sum",
			"data": {
				"meeting_uuid": "/latest//uuid==",
				"meeting_id": 83767991819,
				"meeting_topic": "Mentoria Semanal",
				"summary_overview": "  Resumo sem trim  ",
				"summary_details": [{"label": "Decisoes", "summary": "  Texto preservado  "}],
				"next_steps": ["Enviar gravacao"],
				"meeting_start_time": "2027-01-08T10:00:00Z",
				"meeting_end_time": "2027-01-08T11:00:00Z"
			}
		}`))
	})

	res, err := client.MeetingSummary(context.Background(), MeetingSummaryRequest{MeetingID: "83767991819"})
	if err != nil {
		t.Fatalf("MeetingSummary recurring failed: %v", err)
	}
	if gotSummaryMeetingID != EncodeZoomUUID("/latest//uuid==") {
		t.Fatalf("expected double-encoded UUID, got %q", gotSummaryMeetingID)
	}
	if res.Overview != "  Resumo sem trim  " || len(res.Details) != 1 || res.Details[0].Summary != "  Texto preservado  " {
		t.Fatalf("summary text was trimmed or missing: %+v", res)
	}
	if len(res.NextSteps) != 1 || res.NextSteps[0] != "Enviar gravacao" {
		t.Fatalf("unexpected NextSteps: %v", res.NextSteps)
	}
	if len(res.LogIDs) != 2 || len(res.Raws) != 2 {
		t.Fatalf("expected 2 LogIDs and 2 Raws, got %d / %d", len(res.LogIDs), len(res.Raws))
	}

	// Direct UUID path.
	directRes, err := client.MeetingSummary(context.Background(), MeetingSummaryRequest{MeetingUUID: "plain-uuid"})
	if err != nil || directRes.MeetingID != "83767991819" || len(directRes.LogIDs) != 1 {
		t.Fatalf("direct MeetingSummary failed: err=%v res=%+v", err, directRes)
	}

	// Validation errors.
	if _, err := client.MeetingSummary(context.Background(), MeetingSummaryRequest{}); err == nil {
		t.Fatal("expected error when both MeetingUUID and MeetingID are empty")
	}
	if _, err := client.MeetingSummary(context.Background(), MeetingSummaryRequest{MeetingUUID: "u", MeetingID: "123"}); err == nil {
		t.Fatal("expected error when both MeetingUUID and MeetingID are set")
	}
	if _, err := client.MeetingSummary(context.Background(), MeetingSummaryRequest{MeetingID: "not-numeric"}); err == nil {
		t.Fatal("expected error for non-numeric MeetingID")
	}

	// Empty past instances -> ErrInstanceNotFound.
	emptyInst := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"l_empty","data":{"meetings":[]}}`))
	})
	if _, err := emptyInst.MeetingSummary(context.Background(), MeetingSummaryRequest{MeetingID: "123"}); !errors.Is(err, ErrInstanceNotFound) {
		t.Fatalf("expected ErrInstanceNotFound, got %v", err)
	}

	// Error paths in ListPastMeetingInstances and GetMeetingSummary.
	errCases := []struct {
		name     string
		req      MeetingSummaryRequest
		instBody string
		sumBody  string
		wantErr  error
	}{
		{name: "inst api err", req: MeetingSummaryRequest{MeetingID: "123"}, instBody: `{"successful":false,"error":"not found","data":{"code":3001},"log_id":"l1"}`, wantErr: ErrProviderAPI},
		{name: "inst non-obj", req: MeetingSummaryRequest{MeetingID: "123"}, instBody: `{"successful":true,"log_id":"l1","data":"str"}`, wantErr: ErrUnrecognizedResponse},
		{name: "inst no meetings key", req: MeetingSummaryRequest{MeetingID: "123"}, instBody: `{"successful":true,"log_id":"l1","data":{"x":1}}`, wantErr: ErrUnrecognizedResponse},
		{name: "inst bad item", req: MeetingSummaryRequest{MeetingID: "123"}, instBody: `{"successful":true,"log_id":"l1","data":{"meetings":[1]}}`, wantErr: ErrUnrecognizedResponse},
		{name: "inst missing uuid", req: MeetingSummaryRequest{MeetingID: "123"}, instBody: `{"successful":true,"log_id":"l1","data":{"meetings":[{"start_time":"2027-01-01T00:00:00Z"}]}}`, wantErr: ErrUnrecognizedResponse},
		{name: "sum api err", req: MeetingSummaryRequest{MeetingUUID: "u1"}, sumBody: `{"successful":false,"error":"forbidden","data":{"code":403},"log_id":"l2"}`, wantErr: ErrProviderAPI},
		{name: "sum non-obj", req: MeetingSummaryRequest{MeetingUUID: "u1"}, sumBody: `{"successful":true,"log_id":"l2","data":[]}`, wantErr: ErrUnrecognizedResponse},
		{name: "sum unrecognized", req: MeetingSummaryRequest{MeetingUUID: "u1"}, sumBody: `{"successful":true,"log_id":"l2","data":{"other":1}}`, wantErr: ErrUnrecognizedResponse},
		{name: "sum bad detail item", req: MeetingSummaryRequest{MeetingUUID: "u1"}, sumBody: `{"successful":true,"log_id":"l2","data":{"summary_details":[1]}}`, wantErr: ErrUnrecognizedResponse},
		{name: "sum bad next_step item", req: MeetingSummaryRequest{MeetingUUID: "u1"}, sumBody: `{"successful":true,"log_id":"l2","data":{"next_steps":[1]}}`, wantErr: ErrUnrecognizedResponse},
	}
	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if strings.HasSuffix(r.URL.Path, SlugListPastMeetingInstances) {
					_, _ = w.Write([]byte(tc.instBody))
					return
				}
				_, _ = w.Write([]byte(tc.sumBody))
			})
			if _, err := c.MeetingSummary(context.Background(), tc.req); !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err=%v, want %v", err, tc.wantErr)
			}
		})
	}

	// Also test small utility edge cases for 100% coverage.
	if isNumericDigits("") {
		t.Fatal("empty string must not be numeric")
	}
	if _, ok := decodeJSONObject(json.RawMessage(`{broken`)); ok {
		t.Fatal("malformed JSON object should return false")
	}
	if _, ok := parseZoomTimestamp("not-a-time"); ok {
		t.Fatal("invalid timestamp should return false")
	}
	if extractIDString(map[string]json.RawMessage{"a": json.RawMessage(`null`), "b": json.RawMessage(`""`)}, "a", "b") != "" {
		t.Fatal("null/empty ID should return empty")
	}
	if extractInt64Ptr(map[string]json.RawMessage{"a": json.RawMessage(`null`)}, "a") != nil {
		t.Fatal("null int64 should return nil")
	}
	if _, ok := extractArray(map[string]json.RawMessage{"a": json.RawMessage(`null`)}, "a"); ok {
		t.Fatal("null array should return false")
	}
	if mergeIntervalsDuration(nil) != 0 {
		t.Fatal("empty intervals should return 0")
	}
	if _, ok := parseZoomTimestamp("2027-01-01T10:00:00Z"); !ok {
		t.Fatal("valid RFC3339 should parse")
	}
	// Tie-breaker in mergeIntervalsDuration (equal start, different end).
	t1 := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2027, 1, 1, 10, 10, 0, 0, time.UTC)
	t3 := time.Date(2027, 1, 1, 10, 20, 0, 0, time.UTC)
	if got := mergeIntervalsDuration([]timeInterval{{start: t1, end: t3}, {start: t1, end: t2}}); got != 20*time.Minute {
		t.Fatalf("mergeIntervalsDuration tie = %v, want 20m", got)
	}
}
