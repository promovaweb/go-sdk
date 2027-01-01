package notion

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
)

// TestNewClientValidation verifies constructor and option validation rules.
func TestNewClientValidation(t *testing.T) {
	t.Parallel()

	if _, err := NewClient(nil); err == nil {
		t.Fatal("expected error for nil composio client")
	}
	srv := composiotest.NewServer(t)
	if _, err := NewClient(srv.Client(), nil); err == nil {
		t.Fatal("expected error for nil option")
	}
	if _, err := NewClient(srv.Client(), WithVersion("  ")); err == nil {
		t.Fatal("expected error for empty version")
	}
	if _, err := NewClient(srv.Client(), WithConnectedAccountID("  ")); err == nil {
		t.Fatal("expected error for empty connected account id")
	}
	if _, err := NewClient(srv.Client(), WithUserID("  ")); err == nil {
		t.Fatal("expected error for empty user id")
	}

	c, err := NewClient(srv.Client(), WithVersion("20261211_00"), WithConnectedAccountID("ca_1"), WithUserID("u_1"))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if c.Version() != "20261211_00" {
		t.Fatalf("Version() = %q", c.Version())
	}
}

// TestToolResultDecodeAndExecuteError verifies ToolResult.Decode edge cases
// and execute argument encoding failures.
func TestToolResultDecodeAndExecuteError(t *testing.T) {
	t.Parallel()

	var dst map[string]any
	if err := (ToolResult{}).Decode(&dst); err == nil {
		t.Fatal("expected error decoding empty ToolResult")
	}

	wrapped := ToolResult{Data: json.RawMessage(`"{\"id\":\"p1\"}"`)}
	if err := wrapped.Decode(&dst); err != nil || dst["id"] != "p1" {
		t.Fatalf("Decode wrapped = %v, %v", dst, err)
	}

	var str string
	plainStr := ToolResult{Data: json.RawMessage(`"hello"`)}
	if err := plainStr.Decode(&str); err != nil || str != "hello" {
		t.Fatalf("Decode plain string = %q, %v", str, err)
	}

	if decodeObject(json.RawMessage(`{invalid`)) != nil {
		t.Fatal("expected nil for invalid JSON object")
	}
	if extractObjectTitle(nil) != "" {
		t.Fatal("expected empty title for nil object")
	}
	if _, ok := extractResultsArray(map[string]json.RawMessage{"ok": json.RawMessage("true")}); ok {
		t.Fatal("expected false when results key is absent")
	}
	if _, ok := extractResultsArray(map[string]json.RawMessage{"results": json.RawMessage("[invalid")}); ok {
		t.Fatal("expected false for invalid results array JSON")
	}
	if firstBoolField(map[string]json.RawMessage{}, "has_more") {
		t.Fatal("expected false when bool key is absent")
	}

	srv := composiotest.NewServer(t)
	c, err := NewClient(srv.Client())
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if _, _, err := c.execute(context.Background(), SlugWhoAmI, make(chan int)); err == nil {
		t.Fatal("expected marshal error from execute()")
	}
}

// TestAllGeneratedToolMethodsAndRequiredValidation invokes all 62 generated
// tool methods and verifies required parameter validation before network I/O
// (Spec 0001: R1, R4).
func TestAllGeneratedToolMethodsAndRequiredValidation(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_all",
			Data:       json.RawMessage(`{"ok":true}`),
		})
	})

	c, err := NewClient(srv.Client())
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	cVal := reflect.ValueOf(c)
	cType := cVal.Type()
	ctxVal := reflect.ValueOf(context.Background())

	tested := 0
	for i := 0; i < cType.NumMethod(); i++ {
		m := cType.Method(i)
		if m.Type.NumIn() != 3 || m.Type.NumOut() != 3 {
			continue
		}
		paramType := m.Type.In(2)
		if paramType.Kind() != reflect.Struct || !strings.HasSuffix(paramType.Name(), "Params") {
			continue
		}
		tested++

		validParams := reflect.New(paramType).Elem()
		var reqIndices []int
		for f := 0; f < paramType.NumField(); f++ {
			sf := paramType.Field(f)
			tag := sf.Tag.Get("json")
			if strings.Contains(tag, "omitzero") {
				continue
			}
			reqIndices = append(reqIndices, f)
			populateRequiredField(validParams.Field(f))
		}

		out := cVal.Method(i).Call([]reflect.Value{ctxVal, validParams})
		if !out[2].IsNil() {
			t.Fatalf("%s(%v) unexpected error: %v", m.Name, validParams.Interface(), out[2].Interface())
		}

		for _, idx := range reqIndices {
			badParams := reflect.New(paramType).Elem()
			badParams.Set(validParams)
			badParams.Field(idx).Set(reflect.Zero(paramType.Field(idx).Type))
			outBad := cVal.Method(i).Call([]reflect.Value{ctxVal, badParams})
			if outBad[2].IsNil() {
				t.Fatalf("%s: expected validation error when required field %s is zero", m.Name, paramType.Field(idx).Name)
			}
		}
	}

	if tested != 62 {
		t.Fatalf("expected 62 generated tool methods tested, got %d", tested)
	}
}

// TestAddPageContentSendsJSONObjectOnWire verifies that the union parameter
// content_block is serialized as a JSON object in the HTTP request body rather
// than a JSON-encoded string.
func TestAddPageContentSendsJSONObjectOnWire(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	var rawBody []byte
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		var req composio.ToolExecuteRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode req: %v", err)
		}
		rawBody = req.Arguments
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_wire",
			Data:       json.RawMessage(`{"ok":true}`),
		})
	})

	c, err := NewClient(srv.Client())
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	//nolint:staticcheck // testing deprecated union parameter serialization on the wire
	if _, _, err := c.AddPageContent(context.Background(), AddPageContentParams{
		ParentBlockID: "pg-1",
		ContentBlock:  json.RawMessage(`{"block_property":"paragraph","content":"hello"}`),
	}); err != nil {
		t.Fatalf("AddPageContent() error = %v", err)
	}
	var wire map[string]json.RawMessage
	if err := json.Unmarshal(rawBody, &wire); err != nil {
		t.Fatalf("unmarshal wire arguments: %v", err)
	}
	cb := strings.TrimSpace(string(wire["content_block"]))
	if !strings.HasPrefix(cb, "{") {
		t.Fatalf("expected content_block as JSON object on wire, got %s", cb)
	}
}

// populateRequiredField assigns a non-zero test value to a required Params field.
func populateRequiredField(fv reflect.Value) {
	switch fv.Kind() {
	case reflect.String:
		fv.SetString("test-value")
	case reflect.Bool:
		fv.SetBool(true)
	case reflect.Int64:
		fv.SetInt(1)
	case reflect.Float64:
		fv.SetFloat(1.0)
	case reflect.Slice:
		if fv.Type() == reflect.TypeOf(json.RawMessage(nil)) {
			fv.Set(reflect.ValueOf(json.RawMessage(`{"ok":true}`)))
			return
		}
		elemType := fv.Type().Elem()
		slice := reflect.MakeSlice(fv.Type(), 1, 1)
		switch elemType.Kind() {
		case reflect.String:
			slice.Index(0).SetString("item")
		case reflect.Slice:
			if elemType == reflect.TypeOf(json.RawMessage(nil)) {
				slice.Index(0).Set(reflect.ValueOf(json.RawMessage(`{"ok":true}`)))
			}
		}
		fv.Set(slice)
	}
}
