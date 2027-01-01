package discord

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// TestAllGeneratedToolMethods exercises every generated tool method on both
// *BotClient (169 tools) and *UserClient (28 tools), covering both happy paths
// and required-parameter validation errors.
func TestAllGeneratedToolMethods(t *testing.T) {
	t.Parallel()

	bot, user := newTestClients(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"ok":true},"log_id":"log_all"}`))
	})

	t.Run("BotClient", func(t *testing.T) {
		t.Parallel()
		count := exerciseAllToolMethods(t, bot)
		if count != 169 {
			t.Fatalf("BotClient tool methods = %d, want 169", count)
		}
	})
	t.Run("UserClient", func(t *testing.T) {
		t.Parallel()
		count := exerciseAllToolMethods(t, user)
		if count != 28 {
			t.Fatalf("UserClient tool methods = %d, want 28", count)
		}
	})
}

// exerciseAllToolMethods invokes every generated tool method on client with valid and missing required params.
func exerciseAllToolMethods(t *testing.T, client any) int {
	t.Helper()
	cv := reflect.ValueOf(client)
	ct := cv.Type()
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	resType := reflect.TypeOf(ToolResult{})
	errType := reflect.TypeOf((*error)(nil)).Elem()

	ctxVal := reflect.ValueOf(context.Background())
	count := 0

	for i := range ct.NumMethod() {
		m := ct.Method(i)
		mt := m.Type
		if mt.NumIn() != 3 || mt.NumOut() != 3 {
			continue
		}
		if !mt.In(1).Implements(ctxType) || mt.In(2).Kind() != reflect.Struct {
			continue
		}
		if mt.Out(0) != resType || mt.Out(2) != errType || !strings.HasSuffix(mt.In(2).Name(), "Params") {
			continue
		}
		count++
		paramsType := mt.In(2)

		// Build a fully populated valid params struct.
		valid := populateRequiredParams(paramsType)
		out := cv.Method(i).Call([]reflect.Value{ctxVal, valid})
		if !out[2].IsNil() {
			t.Fatalf("%s(%s) with valid params failed: %v", m.Name, paramsType.Name(), out[2].Interface())
		}

		// Test each required field left empty/zero one at a time.
		for fIdx := range paramsType.NumField() {
			f := paramsType.Field(fIdx)
			tag := f.Tag.Get("json")
			if strings.Contains(tag, "omitempty") || strings.Contains(tag, "omitzero") {
				continue
			}
			broken := populateRequiredParams(paramsType)
			broken.Field(fIdx).Set(reflect.Zero(f.Type))
			outErr := cv.Method(i).Call([]reflect.Value{ctxVal, broken})
			if outErr[2].IsNil() {
				// Some required bool/int fields accept zero values; only string/slice/raw must fail.
				if f.Type.Kind() == reflect.String || f.Type.Kind() == reflect.Slice {
					t.Fatalf("%s(%s): expected error when required field %s is empty", m.Name, paramsType.Name(), f.Name)
				}
			}
			// Also test empty slice (non-nil length 0) for slice required fields if applicable.
			if f.Type.Kind() == reflect.Slice && f.Type != reflect.TypeOf(json.RawMessage{}) {
				emptySlice := populateRequiredParams(paramsType)
				emptySlice.Field(fIdx).Set(reflect.MakeSlice(f.Type, 0, 0))
				_ = cv.Method(i).Call([]reflect.Value{ctxVal, emptySlice})
			}
		}
	}
	return count
}

// populateRequiredParams builds a Params struct with every required field populated.
func populateRequiredParams(t reflect.Type) reflect.Value {
	v := reflect.New(t).Elem()
	for i := range t.NumField() {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if strings.Contains(tag, "omitempty") || strings.Contains(tag, "omitzero") {
			continue
		}
		fv := v.Field(i)
		switch f.Type.Kind() {
		case reflect.String:
			fv.SetString("123456789012345678")
		case reflect.Int, reflect.Int64:
			fv.SetInt(1)
		case reflect.Float64:
			fv.SetFloat(1)
		case reflect.Bool:
			fv.SetBool(true)
		case reflect.Slice:
			if f.Type == reflect.TypeOf(json.RawMessage{}) {
				fv.SetBytes([]byte(`{"ok":true}`))
			} else if f.Type.Elem().Kind() == reflect.String {
				s := reflect.MakeSlice(f.Type, 1, 1)
				s.Index(0).SetString("123456789012345678")
				fv.Set(s)
			} else if f.Type.Elem() == reflect.TypeOf(json.RawMessage{}) {
				s := reflect.MakeSlice(f.Type, 1, 1)
				s.Index(0).SetBytes([]byte(`{"ok":true}`))
				fv.Set(s)
			}
		}
	}
	return v
}
