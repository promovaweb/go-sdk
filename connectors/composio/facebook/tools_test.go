package facebook

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// TestAllToolsGeneratedMethods exercises every generated tool method on *Client
// for both valid execution and required-field validation, guaranteeing 100%
// coverage of tools.go.
func TestAllToolsGeneratedMethods(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"ok":true},"log_id":"log_tool"}`))
	})

	failClient := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected HTTP request to %s on invalid params", r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	})

	clientType := reflect.TypeOf(c)
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	resType := reflect.TypeOf(ToolResult{})
	respType := reflect.TypeOf((*composio.Response)(nil))
	errType := reflect.TypeOf((*error)(nil)).Elem()
	rawMsgType := reflect.TypeOf(json.RawMessage(nil))

	count := 0
	for i := range clientType.NumMethod() {
		m := clientType.Method(i)
		mt := m.Type
		if mt.NumIn() != 3 || mt.NumOut() != 3 {
			continue
		}
		if !mt.In(1).Implements(ctxType) || mt.In(2).Kind() != reflect.Struct || !strings.HasSuffix(mt.In(2).Name(), "Params") {
			continue
		}
		if mt.Out(0) != resType || mt.Out(1) != respType || !mt.Out(2).Implements(errType) {
			continue
		}
		count++

		paramsType := mt.In(2)

		// 1. Valid call with all required fields populated.
		filled := buildFilledParams(paramsType)
		out := m.Func.Call([]reflect.Value{
			reflect.ValueOf(c),
			reflect.ValueOf(context.Background()),
			filled,
		})
		if !out[2].IsNil() {
			t.Fatalf("method %s failed with valid params: %v", m.Name, out[2].Interface())
		}

		// 2. Missing each required string/object/array field must fail before HTTP.
		for j := range paramsType.NumField() {
			sf := paramsType.Field(j)
			tag := sf.Tag.Get("json")
			if strings.Contains(tag, ",omitzero") || strings.Contains(tag, ",omitempty") {
				continue
			}
			isValidated := sf.Type == rawMsgType || sf.Type.Kind() == reflect.String || sf.Type.Kind() == reflect.Slice
			if !isValidated {
				continue
			}
			missing := buildFilledParams(paramsType)
			missing.Field(j).Set(reflect.Zero(sf.Type))
			outErr := m.Func.Call([]reflect.Value{
				reflect.ValueOf(failClient),
				reflect.ValueOf(context.Background()),
				missing,
			})
			if outErr[2].IsNil() {
				t.Errorf("method %s: expected error when required field %s is empty", m.Name, sf.Name)
			}
		}
	}

	if count != 146 {
		t.Fatalf("tested %d tool methods, want 146", count)
	}
}

// TestCreateAdTrackingSpecsJSON verifies that TrackingSpecs (documented as a
// union of object or list of objects) is marshaled as raw JSON rather than a
// JSON-encoded string.
func TestCreateAdTrackingSpecsJSON(t *testing.T) {
	t.Parallel()

	var capturedBody []byte
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		capturedBody = payload["arguments"]
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"ad_1"},"log_id":"log_ad"}`))
	})

	_, _, err := c.CreateAd(context.Background(), CreateAdParams{
		AdAccountID:   "act_123",
		Name:          "Test Ad",
		Creative:      json.RawMessage(`{"creative_id":"cr_1"}`),
		TrackingSpecs: json.RawMessage(`[{"action.type":["offsite_conversion"],"fb_pixel":["123"]}]`),
	})
	if err != nil {
		t.Fatalf("CreateAd: %v", err)
	}

	var args map[string]json.RawMessage
	if err := json.Unmarshal(capturedBody, &args); err != nil {
		t.Fatalf("unmarshal arguments: %v", err)
	}
	raw := strings.TrimSpace(string(args["tracking_specs"]))
	if !strings.HasPrefix(raw, "[") {
		t.Fatalf("tracking_specs must be JSON array, got %s", raw)
	}
}
