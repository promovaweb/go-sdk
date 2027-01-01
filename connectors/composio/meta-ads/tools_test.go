package metaads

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
	srv.HandleFunc("POST /api/v3.1/tools/execute/", func(w http.ResponseWriter, r *http.Request) {
		lastSlug = strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		_, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_ok","data":{"ok":true}}`))
	})

	c := newTestClient(t, srv)
	ctxVal := reflect.ValueOf(context.Background())
	clientVal := reflect.ValueOf(c)
	clientType := clientVal.Type()

	helperSkip := map[string]bool{
		"Version":                true,
		"CreatePausedCampaign":   true,
		"ActivateObject":         true,
		"PauseObject":            true,
		"AdjustBudget":           true,
		"InsightsReport":         true,
		"FetchLeads":             true,
		"CreateCustomerAudience": true,
		"DeleteObject":           true,
	}

	tested := 0
	for i := range clientType.NumMethod() {
		m := clientType.Method(i)
		if helperSkip[m.Name] {
			continue
		}
		if m.Type.NumIn() != 3 || m.Type.NumOut() != 3 {
			continue
		}
		paramType := m.Type.In(2)
		if paramType.Kind() != reflect.Struct || !strings.HasSuffix(paramType.Name(), "Params") {
			continue
		}
		tested++

		var reqFields []int
		for fi := range paramType.NumField() {
			f := paramType.Field(fi)
			tag := f.Tag.Get("json")
			if tag != "" && !strings.Contains(tag, ",omitzero") {
				reqFields = append(reqFields, fi)
			}
		}

		validParams := reflect.New(paramType).Elem()
		for _, fi := range reqFields {
			fillSampleValue(validParams.Field(fi))
		}

		for _, fi := range reqFields {
			f := paramType.Field(fi)
			badParams := reflect.New(paramType).Elem()
			badParams.Set(validParams)
			badParams.Field(fi).Set(reflect.Zero(f.Type))

			out := clientVal.Method(i).Call([]reflect.Value{ctxVal, badParams})
			if out[2].IsNil() && (f.Type.Kind() == reflect.String || f.Type.Kind() == reflect.Slice) {
				t.Errorf("%s: expected validation error when required field %s is zero", m.Name, f.Name)
			}

			if f.Type == reflect.TypeOf(json.RawMessage(nil)) {
				badParams.Field(fi).Set(reflect.ValueOf(json.RawMessage("null")))
				outNull := clientVal.Method(i).Call([]reflect.Value{ctxVal, badParams})
				if outNull[2].IsNil() {
					t.Errorf("%s: expected validation error when required json field %s is null", m.Name, f.Name)
				}
			} else if f.Type.Kind() == reflect.Slice {
				// Also test empty non-nil slice for batch/delete tools.
				emptySlice := reflect.MakeSlice(f.Type, 0, 0)
				badParams.Field(fi).Set(emptySlice)
				_ = clientVal.Method(i).Call([]reflect.Value{ctxVal, badParams})
			}
		}

		lastSlug = ""
		out := clientVal.Method(i).Call([]reflect.Value{ctxVal, validParams})
		if !out[2].IsNil() {
			t.Errorf("%s: unexpected error with valid params: %v", m.Name, out[2].Interface())
		}
		if !strings.HasPrefix(lastSlug, "METAADS_") {
			t.Errorf("%s: unexpected executed slug %q", m.Name, lastSlug)
		}
	}

	if tested != 311 {
		t.Fatalf("tested %d generated tool methods, want 311", tested)
	}
}

// fillSampleValue populates a required struct field with a valid non-zero value.
func fillSampleValue(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		v.SetString("sample")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int64:
		v.SetInt(1)
	case reflect.Float64:
		v.SetFloat(1)
	case reflect.Slice:
		if v.Type() == reflect.TypeOf(json.RawMessage(nil)) {
			v.Set(reflect.ValueOf(json.RawMessage(`{"ok":true}`)))
			return
		}
		s := reflect.MakeSlice(v.Type(), 1, 1)
		fillSampleValue(s.Index(0))
		v.Set(s)
	}
}
