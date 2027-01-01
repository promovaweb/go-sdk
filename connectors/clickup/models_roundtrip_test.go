package clickup_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
	"github.com/promovaweb/go-sdk/connectors/clickup/clickuptest"
)

// TestCentralDomainTypesExtraRoundTrip verifies that every central domain type
// preserves unknown JSON fields in Extra on UnmarshalJSON and re-emits them on
// MarshalJSON without loss, while also cleanly handling JSON null and no-extra
// payloads.
func TestCentralDomainTypesExtraRoundTrip(t *testing.T) {
	t.Parallel()

	typesWithExtra := []reflect.Type{
		reflect.TypeFor[clickup.CustomRole](),
		reflect.TypeFor[clickup.User](),
		reflect.TypeFor[clickup.Member](),
		reflect.TypeFor[clickup.Guest](),
		reflect.TypeFor[clickup.Status](),
		reflect.TypeFor[clickup.Priority](),
		reflect.TypeFor[clickup.Tag](),
		reflect.TypeFor[clickup.Workspace](),
		reflect.TypeFor[clickup.SpaceFeatures](),
		reflect.TypeFor[clickup.Space](),
		reflect.TypeFor[clickup.Folder](),
		reflect.TypeFor[clickup.List](),
		reflect.TypeFor[clickup.UserGroup](),
		reflect.TypeFor[clickup.ChecklistItem](),
		reflect.TypeFor[clickup.Checklist](),
		reflect.TypeFor[clickup.TypeConfig](),
		reflect.TypeFor[clickup.CustomField](),
		reflect.TypeFor[clickup.Attachment](),
		reflect.TypeFor[clickup.Task](),
		reflect.TypeFor[clickup.CommentBlock](),
		reflect.TypeFor[clickup.Comment](),
		reflect.TypeFor[clickup.View](),
		reflect.TypeFor[clickup.TimeEntry](),
		reflect.TypeFor[clickup.TimeEntryHistoryItem](),
		reflect.TypeFor[clickup.KeyResult](),
		reflect.TypeFor[clickup.Goal](),
		reflect.TypeFor[clickup.GoalFolder](),
		reflect.TypeFor[clickup.Webhook](),
		reflect.TypeFor[clickup.PagePresentation](),
		reflect.TypeFor[clickup.Doc](),
		reflect.TypeFor[clickup.PageListingItem](),
		reflect.TypeFor[clickup.Page](),
	}

	for _, rt := range typesWithExtra {
		t.Run(rt.Name(), func(t *testing.T) {
			t.Parallel()
			input := []byte(`{"undocumented_future_field":{"nested":42},"extra_flag":true}`)
			dst := reflect.New(rt)
			if err := json.Unmarshal(input, dst.Interface()); err != nil {
				t.Fatalf("Unmarshal %s: %v", rt.Name(), err)
			}
			extraField := dst.Elem().FieldByName("Extra")
			if !extraField.IsValid() || extraField.Len() != 2 {
				t.Fatalf("%s Extra len = %d, want 2", rt.Name(), extraField.Len())
			}
			encoded, err := json.Marshal(dst.Elem().Interface())
			if err != nil {
				t.Fatalf("Marshal %s: %v", rt.Name(), err)
			}
			var back map[string]any
			if err := json.Unmarshal(encoded, &back); err != nil {
				t.Fatalf("re-unmarshal %s: %v", rt.Name(), err)
			}
			if back["extra_flag"] != true || back["undocumented_future_field"] == nil {
				t.Fatalf("%s lost Extra on round-trip: %s", rt.Name(), string(encoded))
			}

			// Empty object has nil Extra and marshals cleanly without Extra.
			dstEmpty := reflect.New(rt)
			if err := json.Unmarshal([]byte(`{}`), dstEmpty.Interface()); err != nil {
				t.Fatalf("Unmarshal empty %s: %v", rt.Name(), err)
			}
			if _, err := json.Marshal(dstEmpty.Elem().Interface()); err != nil {
				t.Fatalf("Marshal empty %s: %v", rt.Name(), err)
			}

			// JSON null is accepted as a no-op.
			if err := json.Unmarshal([]byte(`null`), dstEmpty.Interface()); err != nil {
				t.Fatalf("Unmarshal null %s: %v", rt.Name(), err)
			}
		})
	}

	// User also accepts plain string representation (used on some legacy endpoints).
	var u clickup.User
	if err := json.Unmarshal([]byte(`"maria"`), &u); err != nil || u.Username != "maria" {
		t.Fatalf("User plain string: %+v %v", u, err)
	}
}

// TestCustomFieldValueTypedAccessorsAndOrderIndex verifies every typed helper
// on CustomFieldValue and OrderIndex.
func TestCustomFieldValueTypedAccessorsAndOrderIndex(t *testing.T) {
	t.Parallel()

	// OrderIndex accepts string, number, null, and rejects booleans.
	var oi clickup.OrderIndex
	for _, raw := range []string{`"1.0000000"`, `0`, `2.5`, `null`} {
		if err := json.Unmarshal([]byte(raw), &oi); err != nil {
			t.Fatalf("OrderIndex Unmarshal(%s): %v", raw, err)
		}
	}
	if oi.String() != "2.5" {
		t.Fatalf("OrderIndex.String() = %q, want 2.5", oi.String())
	}
	if b, err := json.Marshal(oi); err != nil || string(b) != `"2.5"` {
		t.Fatalf("OrderIndex MarshalJSON = %s %v", b, err)
	}
	if err := json.Unmarshal([]byte(`true`), &oi); err == nil {
		t.Fatal("OrderIndex bool should fail")
	}

	// CustomFieldValue: null / unset.
	var cfv clickup.CustomFieldValue
	if !cfv.IsNull() {
		t.Fatal("zero CustomFieldValue should be null")
	}
	if b, err := json.Marshal(cfv); err != nil || string(b) != "null" {
		t.Fatalf("zero CustomFieldValue MarshalJSON = %s %v", b, err)
	}
	if _, ok := cfv.Text(); ok {
		t.Fatal("null Text should be false")
	}
	if _, ok := cfv.Number(); ok {
		t.Fatal("null Number should be false")
	}
	if _, ok := cfv.Bool(); ok {
		t.Fatal("null Bool should be false")
	}
	if _, ok := cfv.Time(); ok {
		t.Fatal("null Time should be false")
	}
	if _, ok := cfv.Options(); ok {
		t.Fatal("null Options should be false")
	}
	if _, ok := cfv.Users(); ok {
		t.Fatal("null Users should be false")
	}
	if _, ok := cfv.Location(); ok {
		t.Fatal("null Location should be false")
	}
	if err := json.Unmarshal([]byte(`null`), &cfv); err != nil || !cfv.IsNull() {
		t.Fatalf("Unmarshal null CustomFieldValue: %v", err)
	}

	// Text.
	_ = json.Unmarshal([]byte(`"hello"`), &cfv)
	if s, ok := cfv.Text(); !ok || s != "hello" {
		t.Fatalf("Text() = %q %v", s, ok)
	}
	if b, err := json.Marshal(cfv); err != nil || string(b) != `"hello"` {
		t.Fatalf("Marshal text CustomFieldValue = %s %v", b, err)
	}
	if _, ok := cfv.Number(); ok {
		t.Fatal("non-numeric text Number() should be false")
	}
	if _, ok := cfv.Bool(); ok {
		t.Fatal("non-bool text Bool() should be false")
	}
	if _, ok := cfv.Time(); ok {
		t.Fatal("non-epoch text Time() should be false")
	}
	if _, ok := cfv.Users(); ok {
		t.Fatal("text Users() should be false")
	}
	if _, ok := cfv.Location(); ok {
		t.Fatal("text Location() should be false")
	}

	// Number (numeric & string).
	_ = json.Unmarshal([]byte(`42.5`), &cfv)
	if n, ok := cfv.Number(); !ok || n != 42.5 {
		t.Fatalf("Number() = %v %v", n, ok)
	}
	if _, ok := cfv.Text(); ok {
		t.Fatal("number Text() should be false")
	}
	_ = json.Unmarshal([]byte(`"19.9"`), &cfv)
	if n, ok := cfv.Number(); !ok || n != 19.9 {
		t.Fatalf("string Number() = %v %v", n, ok)
	}

	// Bool (boolean & string).
	_ = json.Unmarshal([]byte(`true`), &cfv)
	if b, ok := cfv.Bool(); !ok || !b {
		t.Fatalf("Bool() = %v %v", b, ok)
	}
	if _, ok := cfv.Options(); ok {
		t.Fatal("bool Options() should be false")
	}
	_ = json.Unmarshal([]byte(`"false"`), &cfv)
	if b, ok := cfv.Bool(); !ok || b {
		t.Fatalf("string Bool() = %v %v", b, ok)
	}

	// Time.
	_ = json.Unmarshal([]byte(`"1798804800000"`), &cfv)
	if tm, ok := cfv.Time(); !ok || tm.Year() != 2027 {
		t.Fatalf("Time() = %v %v", tm, ok)
	}

	// Options (array & single).
	_ = json.Unmarshal([]byte(`["opt_1","opt_2"]`), &cfv)
	if opts, ok := cfv.Options(); !ok || len(opts) != 2 || opts[0] != "opt_1" {
		t.Fatalf("Options() array = %v %v", opts, ok)
	}
	_ = json.Unmarshal([]byte(`2`), &cfv)
	if opts, ok := cfv.Options(); !ok || len(opts) != 1 || opts[0] != "2" {
		t.Fatalf("Options() single = %v %v", opts, ok)
	}

	// Users.
	_ = json.Unmarshal([]byte(`[{"id":7,"username":"maria"}]`), &cfv)
	if users, ok := cfv.Users(); !ok || len(users) != 1 || users[0].Username != "maria" {
		t.Fatalf("Users() = %+v %v", users, ok)
	}

	// Location.
	_ = json.Unmarshal([]byte(`{"location":{"lat":-23.55,"lng":-46.63},"formatted_address":"SP"}`), &cfv)
	if loc, ok := cfv.Location(); !ok || loc.FormattedAddress != "SP" || loc.Location.Lat != -23.55 {
		t.Fatalf("Location() = %+v %v", loc, ok)
	}
}

// TestTaskTypedEndToEndAndDiscardedResponsesFixed demonstrates ergonomic typed
// access on Task fields (Name, Status, List, Creator, Priority, CustomFields)
// and verifies that previously discarded responses now return typed data.
func TestTaskTypedEndToEndAndDiscardedResponsesFixed(t *testing.T) {
	t.Parallel()

	srv := clickuptest.NewServer(t)
	srv.Handle(http.MethodGet, "/api/v2/task/86abc", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "86abc",
			"name": "Publicar SDK 0.1.0",
			"status": {"id": "st1", "status": "in progress", "color": "#4194f6", "orderindex": 1, "type": "custom"},
			"list": {"id": "901", "name": "Sprint Atual", "access": true},
			"creator": {"id": 42, "username": "maria", "email": "maria@example.com"},
			"priority": {"id": "2", "priority": "high", "color": "#ffcc00", "orderindex": "2"},
			"custom_fields": [{"id": "cf1", "name": "Cliente", "type": "short_text", "value": "Promovaweb"}],
			"future_beta_flag": "keep-me"
		}`))
	})
	srv.Handle(http.MethodGet, "/api/v2/comment/c1/reply", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"comments":[{"id":"r1","comment_text":"Feito!","user":{"id":42,"username":"maria"}}]}`))
	})
	srv.Handle(http.MethodGet, "/api/v2/team/ws1/guest/g1", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"guest":{"user":{"id":99,"username":"convidado"},"can_see_time_spent":true}}`))
	})
	srv.Handle(http.MethodGet, "/api/v2/team/ws1/time_entries/te1/history", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"h1","field":"duration","before":"1000","after":"2000"}]}`))
	})

	client := srv.Client(t)
	ctx := context.Background()

	task, _, err := client.Tasks.Get(ctx, "86abc", nil)
	if err != nil {
		t.Fatalf("Tasks.Get: %v", err)
	}
	if task.Name != "Publicar SDK 0.1.0" ||
		task.Status.Status != "in progress" ||
		task.List.Name != "Sprint Atual" ||
		task.Creator.Username != "maria" ||
		task.Priority == nil || task.Priority.Priority != "high" {
		t.Fatalf("unexpected typed task: %+v", task)
	}
	if val, ok := task.CustomFields[0].Value.Text(); !ok || val != "Promovaweb" {
		t.Fatalf("unexpected custom field value: %q %v", val, ok)
	}
	if string(task.Extra["future_beta_flag"]) != `"keep-me"` {
		t.Fatalf("Extra not preserved on Task: %+v", task.Extra)
	}

	replies, _, err := client.Comments.ListReplies(ctx, "c1")
	if err != nil || len(replies.Comments) != 1 || replies.Comments[0].User.Username != "maria" {
		t.Fatalf("Comments.ListReplies: %+v %v", replies, err)
	}

	guest, _, err := client.Guests.Get(ctx, "ws1", "g1")
	if err != nil || guest.Guest.User.Username != "convidado" {
		t.Fatalf("Guests.Get: %+v %v", guest, err)
	}

	hist, _, err := client.TimeTracking.History(ctx, "ws1", "te1")
	if err != nil || len(hist.Data) != 1 || hist.Data[0].Field != "duration" || !strings.Contains(string(hist.Data[0].After), "2000") {
		t.Fatalf("TimeTracking.History: %+v %v", hist, err)
	}
}

// TestRealisticTaskFormatAndOmitZero verifies decoding and re-marshaling a
// realistic fictional ClickUp v2 Task payload: empty/null Secret (sharing.token)
// and absent CustomField.Value are omitted via omitzero, due_date_time and
// start_date_time bind to Task fields instead of Extra, and unknown fields
// survive round-trip in Extra.
func TestRealisticTaskFormatAndOmitZero(t *testing.T) {
	t.Parallel()

	rawTask := []byte(`{
		"id": "86a1b2c3d",
		"custom_id": "ENG-42",
		"name": "Ship ClickUp SDK 0.1.0",
		"status": {"id": "st_1", "status": "in progress", "color": "#4194f6", "orderindex": 1, "type": "custom"},
		"orderindex": "34567890.0000000",
		"date_created": "1735689600000",
		"date_updated": "1735693200000",
		"due_date": "1735776000000",
		"due_date_time": true,
		"start_date": "1735689600000",
		"start_date_time": false,
		"creator": {"id": 1001, "username": "alice", "email": "alice@example.com"},
		"priority": {"id": "2", "priority": "high", "color": "#ffcc00", "orderindex": "2"},
		"list": {"id": "901234", "name": "Release 0.1", "access": true},
		"folder": {"id": "456789", "name": "SDKs", "hidden": false, "access": true},
		"space": {"id": "123456"},
		"sharing": {
			"public": false,
			"public_share_expires_on": null,
			"public_fields": ["assignees", "priority"],
			"token": null,
			"seo_optimized": false
		},
		"custom_fields": [
			{"id": "cf_empty", "name": "Notes", "type": "text"},
			{"id": "cf_null", "name": "Score", "type": "number", "value": null},
			{"id": "cf_set", "name": "Client", "type": "short_text", "value": "Promovaweb"}
		],
		"undocumented_workspace_meta": {"tier": "beta"}
	}`)

	var task clickup.Task
	if err := json.Unmarshal(rawTask, &task); err != nil {
		t.Fatalf("Unmarshal realistic task: %v", err)
	}
	if task.DueDateTime == nil || !*task.DueDateTime {
		t.Fatalf("DueDateTime = %v, want true", task.DueDateTime)
	}
	if task.StartDateTime == nil || *task.StartDateTime {
		t.Fatalf("StartDateTime = %v, want false", task.StartDateTime)
	}
	if _, inExtra := task.Extra["due_date_time"]; inExtra {
		t.Fatal("due_date_time must bind to Task.DueDateTime, not Extra")
	}
	if _, inExtra := task.Extra["start_date_time"]; inExtra {
		t.Fatal("start_date_time must bind to Task.StartDateTime, not Extra")
	}
	if string(task.Extra["undocumented_workspace_meta"]) != `{"tier": "beta"}` {
		t.Fatalf("unexpected Extra: %+v", task.Extra)
	}
	if task.Sharing == nil || !task.Sharing.Token.IsZero() {
		t.Fatalf("expected zero Sharing.Token, got %+v", task.Sharing)
	}

	remarshaled, err := json.Marshal(task)
	if err != nil {
		t.Fatalf("Marshal realistic task: %v", err)
	}

	var out map[string]any
	if err := json.Unmarshal(remarshaled, &out); err != nil {
		t.Fatalf("re-unmarshal task: %v", err)
	}

	// 1. Empty/null sharing.token must be omitted (never "[REDACTED]").
	sharing, _ := out["sharing"].(map[string]any)
	if _, hasToken := sharing["token"]; hasToken {
		t.Fatalf("empty sharing.token must be omitted, got %v", sharing["token"])
	}
	if strings.Contains(string(remarshaled), "[REDACTED]") {
		t.Fatalf("marshaled task without secrets must not contain [REDACTED]: %s", remarshaled)
	}

	// 2. Absent and null CustomField.Value must be omitted, while set value stays.
	cfs, _ := out["custom_fields"].([]any)
	if len(cfs) != 3 {
		t.Fatalf("custom_fields len = %d, want 3", len(cfs))
	}
	if _, hasVal := cfs[0].(map[string]any)["value"]; hasVal {
		t.Fatalf("absent custom_fields[0].value must be omitted: %+v", cfs[0])
	}
	if _, hasVal := cfs[1].(map[string]any)["value"]; hasVal {
		t.Fatalf("null custom_fields[1].value must be omitted: %+v", cfs[1])
	}
	if cfs[2].(map[string]any)["value"] != "Promovaweb" {
		t.Fatalf("set custom_fields[2].value = %v, want Promovaweb", cfs[2].(map[string]any)["value"])
	}

	// 3. due_date_time, start_date_time, normalized timestamps/IDs, and Extra preserved.
	if out["due_date_time"] != true || out["start_date_time"] != false {
		t.Fatalf("unexpected due_date_time/start_date_time: %v %v", out["due_date_time"], out["start_date_time"])
	}
	if out["undocumented_workspace_meta"] == nil {
		t.Fatalf("Extra field lost on remarshal: %s", remarshaled)
	}
	if creator, _ := out["creator"].(map[string]any); creator["id"] != "1001" {
		t.Fatalf("expected normalized string creator.id, got %#v", creator["id"])
	}
	if _, ok := out["due_date"].(float64); !ok {
		t.Fatalf("expected normalized numeric due_date, got %T (%v)", out["due_date"], out["due_date"])
	}
}
