package slack

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
)

// TestAllGeneratedTools exercises every generated method in tools.go:
// required-field validation (including empty batch/delete slices) and a valid
// execution request through the fake Composio server.
func TestAllGeneratedTools(t *testing.T) {
	srv := composiotest.NewServer(t)

	var lastSlug string
	var lastArgs map[string]json.RawMessage
	srv.HandleFunc("POST /api/v3.1/tools/execute/", func(w http.ResponseWriter, r *http.Request) {
		lastSlug = strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		body, _ := io.ReadAll(r.Body)
		var envelope struct {
			Arguments map[string]json.RawMessage `json:"arguments"`
		}
		_ = json.Unmarshal(body, &envelope)
		lastArgs = envelope.Arguments
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_ok","data":{"ok":true}}`))
	})

	c := newTestClient(t, srv)
	ctxVal := reflect.ValueOf(context.Background())
	clientVal := reflect.ValueOf(c)
	clientType := clientVal.Type()

	helperSkip := map[string]bool{
		"Version":      true,
		"WriteMessage": true,
		"ReplyThread":  true,
		"SchedulePost": true,
		"ReadThread":   true,
		"FindMessages": true,
		"UploadStream": true,
		"DownloadTo":   true,
	}

	tested := 0
	for i := range clientType.NumMethod() {
		m := clientType.Method(i)
		if helperSkip[m.Name] {
			continue
		}
		// Generated methods have signature (ctx, <Method>Params) (ToolResult, *composio.Response, error).
		if m.Type.NumIn() != 3 || m.Type.NumOut() != 3 {
			continue
		}
		paramType := m.Type.In(2)
		if paramType.Kind() != reflect.Struct || !strings.HasSuffix(paramType.Name(), "Params") {
			continue
		}
		tested++

		// Identify required fields (json tag without ",omitzero").
		var reqFields []int
		for fi := range paramType.NumField() {
			f := paramType.Field(fi)
			tag := f.Tag.Get("json")
			if tag != "" && !strings.Contains(tag, ",omitzero") {
				reqFields = append(reqFields, fi)
			}
		}

		// Populate a fully valid params struct.
		validParams := reflect.New(paramType).Elem()
		for _, fi := range reqFields {
			fillSampleValue(validParams.Field(fi))
		}

		// Verify each required field triggers a validation error when missing.
		for _, fi := range reqFields {
			f := paramType.Field(fi)
			badParams := reflect.New(paramType).Elem()
			badParams.Set(validParams)
			badParams.Field(fi).Set(reflect.Zero(f.Type))

			out := clientVal.Method(i).Call([]reflect.Value{ctxVal, badParams})
			if out[2].IsNil() && (f.Type.Kind() == reflect.String || f.Type.Kind() == reflect.Slice) {
				t.Errorf("%s: expected validation error when required field %s is zero", m.Name, f.Name)
			}

			// For json.RawMessage, also test explicit "null".
			if f.Type == reflect.TypeOf(json.RawMessage(nil)) {
				badParams.Field(fi).Set(reflect.ValueOf(json.RawMessage("null")))
				outNull := clientVal.Method(i).Call([]reflect.Value{ctxVal, badParams})
				if outNull[2].IsNil() {
					t.Errorf("%s: expected validation error when required json field %s is null", m.Name, f.Name)
				}
			}
		}

		// Execute with all required fields populated.
		lastSlug = ""
		out := clientVal.Method(i).Call([]reflect.Value{ctxVal, validParams})
		if !out[2].IsNil() {
			t.Errorf("%s: unexpected error with valid required fields: %v", m.Name, out[2].Interface())
			continue
		}
		if !strings.HasPrefix(lastSlug, "SLACK_") {
			t.Errorf("%s: unexpected executed slug %q", m.Name, lastSlug)
		}
	}

	if tested != 176 {
		t.Fatalf("tested %d generated tools, want 176", tested)
	}

	// Verify union JSON parameters serialize as real JSON objects/arrays, never
	// string-encoded JSON (K17 rule 4).
	if _, _, err := c.UploadFile(context.Background(), UploadFileParams{
		File: json.RawMessage(`{"name":"report.pdf","mimetype":"application/pdf","s3key":"k1"}`),
	}); err != nil {
		t.Fatalf("UploadFile union json: %v", err)
	}
	if raw := strings.TrimSpace(string(lastArgs["file"])); !strings.HasPrefix(raw, "{") {
		t.Fatalf("UploadFile file argument should be JSON object, got %s", raw)
	}

	if _, _, err := c.CreateSlackList(context.Background(), CreateSlackListParams{
		Name:              "Tasks",
		DescriptionBlocks: json.RawMessage(`[{"type":"rich_text"}]`),
	}); err != nil {
		t.Fatalf("CreateSlackList union json: %v", err)
	}
	if raw := strings.TrimSpace(string(lastArgs["description_blocks"])); !strings.HasPrefix(raw, "[") {
		t.Fatalf("CreateSlackList description_blocks should be JSON array, got %s", raw)
	}

	if _, _, err := c.SetDefaultChannels(context.Background(), SetDefaultChannelsParams{
		ChannelIDs: json.RawMessage(`["C1","C2"]`),
		TeamID:     "T1",
	}); err != nil {
		t.Fatalf("SetDefaultChannels union json: %v", err)
	}
	if raw := strings.TrimSpace(string(lastArgs["channel_ids"])); !strings.HasPrefix(raw, "[") {
		t.Fatalf("SetDefaultChannels channel_ids should be JSON array, got %s", raw)
	}
}

// fillSampleValue populates a non-zero sample value for required parameter reflection tests.
func fillSampleValue(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		v.SetString("sample")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int64:
		v.SetInt(1)
	case reflect.Float64:
		v.SetFloat(1.5)
	case reflect.Slice:
		if v.Type() == reflect.TypeOf(json.RawMessage(nil)) {
			v.Set(reflect.ValueOf(json.RawMessage(`{"k":"v"}`)))
			return
		}
		if v.Type() == reflect.TypeOf([]string(nil)) {
			v.Set(reflect.ValueOf([]string{"item1"}))
			return
		}
		if v.Type() == reflect.TypeOf([]json.RawMessage(nil)) {
			v.Set(reflect.ValueOf([]json.RawMessage{json.RawMessage(`{"id":"F1"}`)}))
			return
		}
	}
}
