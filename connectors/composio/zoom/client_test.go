package zoom

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// newTestClient creates a Zoom *Client backed by a local httptest.Server.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-api-key")),
		composio.WithBaseURL(srv.URL),
	)
	if err != nil {
		t.Fatalf("new composio client: %v", err)
	}
	client, err := NewClient(base)
	if err != nil {
		t.Fatalf("new zoom client: %v", err)
	}
	return client
}

// TestNewClientAndOptions verifies NewClient validation and option application.
func TestNewClientAndOptions(t *testing.T) {
	t.Parallel()

	if _, err := NewClient(nil); err == nil {
		t.Fatal("expected error for nil composio client")
	}

	base, err := composio.NewClient(composio.WithAPIKey(composio.NewSecret("test-key")))
	if err != nil {
		t.Fatalf("new composio client: %v", err)
	}

	if _, err = NewClient(base, nil); err == nil {
		t.Fatal("expected error for nil option")
	}
	if _, err = NewClient(base, WithVersion("   ")); err == nil {
		t.Fatal("expected error for empty version")
	}
	if _, err = NewClient(base, WithConnectedAccountID("  ")); err == nil {
		t.Fatal("expected error for empty connected account id")
	}
	if _, err = NewClient(base, WithUserID("")); err == nil {
		t.Fatal("expected error for empty user id")
	}

	c, err := NewClient(
		base,
		WithVersion(" 20261210_01 "),
		WithConnectedAccountID(" ca_zoom_1 "),
		WithUserID(" usr_zoom_1 "),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Version() != "20261210_01" {
		t.Fatalf("Version() = %q, want 20261210_01", c.Version())
	}
	if c.connectedAccountID != "ca_zoom_1" || c.userID != "usr_zoom_1" {
		t.Fatalf("unexpected defaults: ca=%q user=%q", c.connectedAccountID, c.userID)
	}
}

// TestNewClientFromEnv verifies environment variable loading and option precedence.
func TestNewClientFromEnv(t *testing.T) {
	t.Setenv("COMPOSIO_API_KEY", "")
	if _, err := NewClientFromEnv(); err == nil {
		t.Fatal("expected error when COMPOSIO_API_KEY is missing")
	}

	t.Setenv("COMPOSIO_API_KEY", "test-key")
	t.Setenv(envConnectedAccountID, "ca_env")
	t.Setenv(envUserID, "usr_env")
	t.Setenv(envVersion, "20261210_99")

	c, err := NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv failed: %v", err)
	}
	if c.connectedAccountID != "ca_env" || c.userID != "usr_env" || c.Version() != "20261210_99" {
		t.Fatalf("unexpected env config: ca=%q user=%q ver=%q", c.connectedAccountID, c.userID, c.Version())
	}

	c2, err := NewClientFromEnv(WithVersion("20261210_00"))
	if err != nil {
		t.Fatalf("NewClientFromEnv override failed: %v", err)
	}
	if c2.Version() != "20261210_00" {
		t.Fatalf("expected explicit option to override env version, got %q", c2.Version())
	}
}

// TestToolResultDecodeAndExecuteErrors verifies ToolResult.Decode and execute error paths.
func TestToolResultDecodeAndExecuteErrors(t *testing.T) {
	t.Parallel()

	var dst map[string]string
	if err := (ToolResult{}).Decode(&dst); err == nil {
		t.Fatal("expected error on empty ToolResult.Data")
	}

	r1 := ToolResult{Data: json.RawMessage(`{"topic":"Sprint"}`)}
	if err := r1.Decode(&dst); err != nil || dst["topic"] != "Sprint" {
		t.Fatalf("Decode object failed: err=%v dst=%v", err, dst)
	}

	r2 := ToolResult{Data: json.RawMessage(`"{\"topic\":\"Encoded\"}"`)}
	dst = nil
	if err := r2.Decode(&dst); err != nil || dst["topic"] != "Encoded" {
		t.Fatalf("Decode quoted JSON failed: err=%v dst=%v", err, dst)
	}

	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":false,"error":"Zoom API not found","data":{"code":3001},"log_id":"log_fail"}`))
	})

	if _, _, err := c.execute(context.Background(), SlugGetMeeting, make(chan int)); err == nil {
		t.Fatal("expected marshal error for unsupported argument type")
	}

	res, _, err := c.GetMeeting(context.Background(), GetMeetingParams{MeetingID: "12345"})
	if err == nil {
		t.Fatal("expected error from failed execution")
	}
	if res.LogID != "log_fail" {
		t.Fatalf("LogID = %q, want log_fail", res.LogID)
	}
}

// TestAllGeneratedToolsCoverage invokes every generated tool method on *Client
// with valid required fields and verifies every required-field validation
// branch so tools.go maintains 100% statement coverage without needing
// COMPOSIO_TOOLKIT_CATALOG set.
func TestAllGeneratedToolsCoverage(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{},"log_id":"log_ok"}`))
	})

	clientType := reflect.TypeOf(client)
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	resType := reflect.TypeOf(ToolResult{})
	respType := reflect.TypeOf((*composio.Response)(nil))
	errType := reflect.TypeOf((*error)(nil)).Elem()

	count := 0
	for i := range clientType.NumMethod() {
		m := clientType.Method(i)
		mt := m.Type
		if mt.NumIn() != 3 || mt.NumOut() != 3 {
			continue
		}
		if !mt.In(1).Implements(ctxType) || mt.In(2).Kind() != reflect.Struct {
			continue
		}
		if !strings.HasSuffix(mt.In(2).Name(), "Params") {
			continue
		}
		if mt.Out(0) != resType || mt.Out(1) != respType || !mt.Out(2).Implements(errType) {
			continue
		}
		count++

		paramsType := mt.In(2)
		filled := buildFilledParams(paramsType)

		// Valid call succeeds.
		out := m.Func.Call([]reflect.Value{
			reflect.ValueOf(client),
			reflect.ValueOf(context.Background()),
			filled,
		})
		if !out[2].IsNil() {
			t.Fatalf("%s failed with valid params: %v", m.Name, out[2].Interface())
		}

		// Zeroing each required field must fail validation before HTTP.
		for fi := range paramsType.NumField() {
			sf := paramsType.Field(fi)
			tag := sf.Tag.Get("json")
			if strings.Contains(tag, ",omitzero") || strings.Contains(tag, ",omitempty") {
				continue
			}
			if sf.Type.Kind() == reflect.Bool || sf.Type.Kind() == reflect.Int64 || sf.Type.Kind() == reflect.Float64 {
				continue
			}
			bad := buildFilledParams(paramsType)
			bad.FieldByIndex(sf.Index).Set(reflect.Zero(sf.Type))
			outBad := m.Func.Call([]reflect.Value{
				reflect.ValueOf(client),
				reflect.ValueOf(context.Background()),
				bad,
			})
			if outBad[2].IsNil() {
				t.Errorf("%s: expected validation error when required field %s is zero", m.Name, sf.Name)
			}
		}
	}

	if count != 113 {
		t.Fatalf("discovered %d generated tool methods, want 113", count)
	}
}
