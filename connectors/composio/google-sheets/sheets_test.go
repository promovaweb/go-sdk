package sheets

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
)

// newTestClient constructs a sheets Client backed by srv for unit tests.
func newTestClient(t *testing.T, srv *composiotest.Server) *Client {
	t.Helper()
	base := srv.Client()
	c, err := NewClient(base)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	return c
}

// TestNewClientOptionsAndDecode verifies client options, Version, and ToolResult.Decode.
func TestNewClientOptionsAndDecode(t *testing.T) {
	t.Parallel()

	if _, err := NewClient(nil); err == nil {
		t.Fatal("expected error for nil base client")
	}

	srv := composiotest.NewServer(t)
	base := srv.Client()

	if _, err := NewClient(base, nil); err == nil {
		t.Fatal("expected error for nil option")
	}
	if _, err := NewClient(base, WithVersion("  ")); err == nil {
		t.Fatal("expected error for empty version")
	}
	if _, err := NewClient(base, WithConnectedAccountID("  ")); err == nil {
		t.Fatal("expected error for empty connected account id")
	}
	if _, err := NewClient(base, WithUserID("  ")); err == nil {
		t.Fatal("expected error for empty user id")
	}

	c, err := NewClient(base,
		WithVersion("20261224_05"),
		WithConnectedAccountID("ca_123"),
		WithUserID("usr_456"),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if c.Version() != "20261224_05" {
		t.Fatalf("Version() = %q, want 20261224_05", c.Version())
	}

	// ToolResult.Decode variants.
	var obj map[string]string
	if err := (ToolResult{}).Decode(&obj); err == nil {
		t.Fatal("expected error decoding empty ToolResult")
	}
	if err := (ToolResult{Data: json.RawMessage(`{"k":"v"}`)}).Decode(&obj); err != nil || obj["k"] != "v" {
		t.Fatalf("Decode object = %v, %v", obj, err)
	}
	var obj2 map[string]string
	if err := (ToolResult{Data: json.RawMessage(`"{\"k\":\"quoted\"}"`)}).Decode(&obj2); err != nil || obj2["k"] != "quoted" {
		t.Fatalf("Decode quoted JSON string = %v, %v", obj2, err)
	}
	// Plain string (not JSON object/array) remains as-is.
	var plain string
	if err := (ToolResult{Data: json.RawMessage(`"hello"`)}).Decode(&plain); err != nil || plain != "hello" {
		t.Fatalf("Decode plain string = %q, %v", plain, err)
	}

	// execute marshal error branch.
	if _, _, err := c.execute(context.Background(), SlugGetValues, make(chan int)); err == nil {
		t.Fatal("expected marshal error for channel argument")
	}
}

// TestAllToolMethodsCoverage verifies R1: exercises every generated tool method and its required-field checks.
func TestAllToolMethodsCoverage(t *testing.T) {
	t.Parallel()

	var called atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"ok":true},"log_id":"log_cov"}`))
	}))
	t.Cleanup(srv.Close)

	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("ak_test")),
		composio.WithBaseURL(srv.URL),
	)
	if err != nil {
		t.Fatalf("composio.NewClient: %v", err)
	}
	client, err := NewClient(base, WithConnectedAccountID("ca_1"), WithUserID("u_1"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":false,"error":"Quota exceeded","data":{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}},"log_id":"log_err"}`))
	}))
	t.Cleanup(failSrv.Close)

	failBase, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("ak_test")),
		composio.WithBaseURL(failSrv.URL),
	)
	if err != nil {
		t.Fatalf("composio.NewClient fail: %v", err)
	}
	failClient, err := NewClient(failBase)
	if err != nil {
		t.Fatalf("NewClient fail: %v", err)
	}

	clientType := reflect.TypeOf(client)
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	resType := reflect.TypeOf(ToolResult{})
	respType := reflect.TypeOf((*composio.Response)(nil))
	errType := reflect.TypeOf((*error)(nil)).Elem()

	toolCount := 0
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
		toolCount++

		paramType := mt.In(2)
		filled := buildFilledParams(paramType)

		// 1. Happy path.
		out := m.Func.Call([]reflect.Value{
			reflect.ValueOf(client),
			reflect.ValueOf(context.Background()),
			filled,
		})
		if !out[2].IsNil() {
			t.Fatalf("%s happy path error: %v", m.Name, out[2].Interface())
		}

		// 2. For every required field (no omitzero), verify missing/empty triggers validation.
		for j := range paramType.NumField() {
			f := paramType.Field(j)
			tag := f.Tag.Get("json")
			if strings.Contains(tag, "omitzero") || strings.Contains(tag, "omitempty") {
				continue
			}
			// Test zero value (nil for slices, "" for strings, etc.).
			missing := reflect.New(paramType).Elem()
			missing.Set(filled)
			missing.Field(j).Set(reflect.Zero(f.Type))

			outMissing := m.Func.Call([]reflect.Value{
				reflect.ValueOf(failClient),
				reflect.ValueOf(context.Background()),
				missing,
			})
			if outMissing[2].IsNil() {
				// Pointer or bool required fields might not have a zero check if non-nil,
				// but for string/slice/raw we expect an error.
				if f.Type.Kind() == reflect.String || f.Type.Kind() == reflect.Slice {
					t.Fatalf("%s did not reject zero required field %s", m.Name, f.Name)
				}
			}

			// Also test empty non-nil slice for batch/delete/update slice validation branches.
			if f.Type.Kind() == reflect.Slice && f.Type != reflect.TypeOf(json.RawMessage(nil)) {
				emptySlice := reflect.New(paramType).Elem()
				emptySlice.Set(filled)
				emptySlice.Field(j).Set(reflect.MakeSlice(f.Type, 0, 0))
				_ = m.Func.Call([]reflect.Value{
					reflect.ValueOf(failClient),
					reflect.ValueOf(context.Background()),
					emptySlice,
				})
			}
		}
	}

	if toolCount != 58 {
		t.Fatalf("discovered %d tool methods, want 58", toolCount)
	}

	// Verify provider error classification through execute.
	_, _, err = failClient.GetValues(context.Background(), GetValuesParams{
		SpreadsheetID: "sheet_1",
		Range:         "A1:B2",
	})
	if !errors.Is(err, ErrProviderAPI) {
		t.Fatalf("expected ErrProviderAPI, got %v", err)
	}
}

// TestReadRows verifies R4: header normalization, UseNumber precision, empty ranges, and errors.
func TestReadRows(t *testing.T) {
	t.Parallel()

	t.Run("validation errors", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		c := newTestClient(t, srv)

		if _, err := c.ReadRows(context.Background(), ReadRowsRequest{Range: "A1:B2"}); err == nil {
			t.Fatal("expected error when SpreadsheetID is empty")
		}
		if _, err := c.ReadRows(context.Background(), ReadRowsRequest{SpreadsheetID: "sp_1"}); err == nil {
			t.Fatal("expected error when Range is empty")
		}
	})

	t.Run("headers deduplication extra cols large numbers", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		srv.HandleTool(SlugGetValues, func(_ string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			var args map[string]any
			_ = json.Unmarshal(req.Arguments, &args)
			if args["value_render_option"] != ValueRenderFormatted {
				t.Errorf("value_render_option = %v, want %s", args["value_render_option"], ValueRenderFormatted)
			}
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_read_1",
				Data: json.RawMessage(`{
					"range": "'Vendas'!A1:E4",
					"majorDimension": "ROWS",
					"values": [
						["Nome", "Nome", "Nome_2", "", "Ativo"],
						["  Ana  ", 9007199254740993, null, "extra_h", true, "beyond_header"],
						["Bruno"]
					]
				}`),
			}
		})

		c := newTestClient(t, srv)
		res, err := c.ReadRows(context.Background(), ReadRowsRequest{
			SpreadsheetID: "sp_1",
			Range:         "'Vendas'!A1:E4",
		})
		if err != nil {
			t.Fatalf("ReadRows() error = %v", err)
		}
		if res.LogID != "log_read_1" || res.Range != "'Vendas'!A1:E4" {
			t.Fatalf("unexpected metadata: %+v", res)
		}
		wantHeaders := []string{"Nome", "Nome_2", "Nome_2_2", "col_4", "Ativo"}
		if !reflect.DeepEqual(res.Headers, wantHeaders) {
			t.Fatalf("Headers = %v, want %v", res.Headers, wantHeaders)
		}
		if len(res.Rows) != 2 {
			t.Fatalf("len(Rows) = %d, want 2", len(res.Rows))
		}
		// Cell whitespace must be preserved verbatim (no TrimSpace).
		if res.Rows[0]["Nome"] != "  Ana  " {
			t.Fatalf("cell whitespace trimmed: got %q, want %q", res.Rows[0]["Nome"], "  Ana  ")
		}
		// Large integer must preserve exact digits via UseNumber().
		if res.Rows[0]["Nome_2"] != "9007199254740993" {
			t.Fatalf("large number = %q, want 9007199254740993", res.Rows[0]["Nome_2"])
		}
		if res.Rows[0]["Nome_2_2"] != "" {
			t.Fatalf("null cell = %q, want empty", res.Rows[0]["Nome_2_2"])
		}
		if res.Rows[0]["Ativo"] != "true" {
			t.Fatalf("bool cell = %q, want true", res.Rows[0]["Ativo"])
		}
		if res.Rows[0]["col_6"] != "beyond_header" {
			t.Fatalf("extra col = %q, want beyond_header", res.Rows[0]["col_6"])
		}
		// Shorter row fills missing cells with "".
		if res.Rows[1]["Nome"] != "Bruno" || res.Rows[1]["Ativo"] != "" {
			t.Fatalf("row 1 = %v", res.Rows[1])
		}
		if len(res.Raw) == 0 {
			t.Fatal("expected Raw payload to be preserved")
		}
	})

	t.Run("header only and empty ranges return nil error", func(t *testing.T) {
		cases := []struct {
			name string
			data string
		}{
			{"range only no values", `{"range":"Sheet1!A1:C10","majorDimension":"ROWS"}`},
			{"null values", `{"range":"Sheet1!A1:C10","values":null}`},
			{"empty values", `{"range":"Sheet1!A1:C10","values":[]}`},
			{"empty valueRanges", `{"valueRanges":[]}`},
			{"wrapped valueRanges header only", `{"valueRanges":[{"range":"A1:B1","values":[["A","B"]]}]}`},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				srv := composiotest.NewServer(t)
				srv.HandleTool(SlugGetValues, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
					return composio.ToolExecuteResponse{
						Successful: true,
						LogID:      "log_empty",
						Data:       json.RawMessage(tc.data),
					}
				})
				c := newTestClient(t, srv)
				res, err := c.ReadRows(context.Background(), ReadRowsRequest{
					SpreadsheetID:     "sp_1",
					Range:             "Sheet1!A1:C10",
					ValueRenderOption: ValueRenderUnformatted,
				})
				if err != nil {
					t.Fatalf("unexpected error for %s: %v", tc.name, err)
				}
				if len(res.Rows) != 0 {
					t.Fatalf("expected 0 data rows, got %d", len(res.Rows))
				}
			})
		}
	})

	t.Run("unrecognized payloads return error", func(t *testing.T) {
		cases := []struct {
			name string
			data string
		}{
			{"null data", `null`},
			{"quoted non-json string", `"{not-json"`},
			{"non object json", `[1,2,3]`},
			{"unrelated object", `{"foo":"bar"}`},
			{"values not array", `{"range":"A1","values":"bad"}`},
			{"row not array", `{"range":"A1","values":["bad-row"]}`},
			{"bad valueRanges entry", `{"valueRanges":["not-an-object"]}`},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				srv := composiotest.NewServer(t)
				srv.HandleTool(SlugGetValues, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
					return composio.ToolExecuteResponse{
						Successful: true,
						LogID:      "log_unrec",
						Data:       json.RawMessage(tc.data),
					}
				})
				c := newTestClient(t, srv)
				res, err := c.ReadRows(context.Background(), ReadRowsRequest{
					SpreadsheetID: "sp_1",
					Range:         "A1:B2",
				})
				if !errors.Is(err, ErrUnrecognizedResponse) {
					t.Fatalf("expected ErrUnrecognizedResponse for %s, got %v", tc.name, err)
				}
				if res.LogID != "log_unrec" {
					t.Fatalf("expected LogID on ErrUnrecognizedResponse for %s, got %+v", tc.name, res)
				}
			})
		}
	})

	t.Run("upstream error preserves LogID and Raw and formatCellValue fallback", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		srv.HandleTool(SlugGetValues, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_read_err",
				Error:      "Requested entity was not found.",
				Data:       json.RawMessage(`{"error":{"code":404,"status":"NOT_FOUND"}}`),
			}
		})
		c := newTestClient(t, srv)
		errRes, err := c.ReadRows(context.Background(), ReadRowsRequest{
			SpreadsheetID: "sp_missing",
			Range:         "A1:B2",
		})
		if !errors.Is(err, ErrProviderAPI) {
			t.Fatalf("expected ErrProviderAPI, got %v", err)
		}
		if errRes.LogID != "log_read_err" || len(errRes.Raw) == 0 {
			t.Fatalf("expected LogID and Raw on error, got %+v", errRes)
		}

		if got := formatCellValue(map[string]any{"a": 1}); got != `{"a":1}` {
			t.Fatalf("formatCellValue map = %q", got)
		}
		if got := formatCellValue(make(chan int)); got != "" {
			t.Fatalf("formatCellValue chan = %q, want empty", got)
		}
		if _, _, err := extractValuesMatrix(nil); err == nil {
			t.Fatal("expected error for nil data in extractValuesMatrix")
		}
	})
}

// TestAppendRows verifies R4 and R5: RAW defaults, option overrides, and response parsing.
func TestAppendRows(t *testing.T) {
	t.Parallel()

	t.Run("validation errors", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		c := newTestClient(t, srv)

		if _, err := c.AppendRows(context.Background(), AppendRowsRequest{Range: "A:B", Rows: [][]any{{"x"}}}); err == nil {
			t.Fatal("expected error for empty SpreadsheetID")
		}
		if _, err := c.AppendRows(context.Background(), AppendRowsRequest{SpreadsheetID: "sp_1", Rows: [][]any{{"x"}}}); err == nil {
			t.Fatal("expected error for empty Range")
		}
		if _, err := c.AppendRows(context.Background(), AppendRowsRequest{SpreadsheetID: "sp_1", Range: "A:B"}); err == nil {
			t.Fatal("expected error for empty Rows")
		}
		if _, err := c.AppendRows(context.Background(), AppendRowsRequest{
			SpreadsheetID: "sp_1",
			Range:         "A:B",
			Rows:          [][]any{{make(chan int)}},
		}); err == nil {
			t.Fatal("expected encode error for invalid cell value")
		}
	})

	t.Run("defaults to RAW and INSERT_ROWS and parses nested updates", func(t *testing.T) {
		var calls atomic.Int32
		srv := composiotest.NewServer(t)
		srv.HandleTool(SlugAppendValues, func(_ string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			calls.Add(1)
			var args map[string]any
			_ = json.Unmarshal(req.Arguments, &args)
			if args["valueInputOption"] != ValueInputRaw {
				t.Errorf("valueInputOption = %v, want %s", args["valueInputOption"], ValueInputRaw)
			}
			if args["insertDataOption"] != InsertDataInsertRows {
				t.Errorf("insertDataOption = %v, want %s", args["insertDataOption"], InsertDataInsertRows)
			}
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_app_1",
				Data: json.RawMessage(`{
					"tableRange": "'Vendas'!A1:C1",
					"updates": {
						"spreadsheetId": "sp_1",
						"updatedRange": "'Vendas'!A2:C3",
						"updatedRows": 2,
						"updatedColumns": 3,
						"updatedCells": 6
					}
				}`),
			}
		})

		c := newTestClient(t, srv)
		res, err := c.AppendRows(context.Background(), AppendRowsRequest{
			SpreadsheetID: "sp_1",
			Range:         "'Vendas'!A:C",
			Rows:          [][]any{{"=SUM(A1)", 10, true}, nil},
		})
		if err != nil {
			t.Fatalf("AppendRows() error = %v", err)
		}
		if calls.Load() != 1 {
			t.Fatalf("calls = %d, want 1", calls.Load())
		}
		if res.SpreadsheetID != "sp_1" || res.TableRange != "'Vendas'!A1:C1" || res.UpdatedRange != "'Vendas'!A2:C3" || res.UpdatedRows != 2 || res.UpdatedColumns != 3 || res.UpdatedCells != 6 {
			t.Fatalf("unexpected result: %+v", res)
		}
	})

	t.Run("explicit USER_ENTERED and fallback spreadsheetId and error", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		srv.HandleTool(SlugAppendValues, func(_ string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			var args map[string]any
			_ = json.Unmarshal(req.Arguments, &args)
			if args["valueInputOption"] != ValueInputUserEntered {
				t.Errorf("valueInputOption = %v, want USER_ENTERED", args["valueInputOption"])
			}
			if args["insertDataOption"] != InsertDataOverwrite {
				t.Errorf("insertDataOption = %v, want OVERWRITE", args["insertDataOption"])
			}
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{}`),
			}
		})
		c := newTestClient(t, srv)
		res, err := c.AppendRows(context.Background(), AppendRowsRequest{
			SpreadsheetID:    "sp_fallback",
			Range:            "'Vendas'!A:B",
			Rows:             [][]any{{"=1+1", "ok"}},
			ValueInputOption: ValueInputUserEntered,
			InsertDataOption: InsertDataOverwrite,
		})
		if err != nil {
			t.Fatalf("AppendRows() error = %v", err)
		}
		if res.SpreadsheetID != "sp_fallback" {
			t.Fatalf("SpreadsheetID = %q, want sp_fallback", res.SpreadsheetID)
		}

		// Upstream error preserves LogID and Raw.
		srv.HandleTool(SlugAppendValues, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_app_err",
				Error:      "Quota exceeded",
				Data:       json.RawMessage(`{"error":{"code":429}}`),
			}
		})
		appErrRes, err := c.AppendRows(context.Background(), AppendRowsRequest{
			SpreadsheetID: "sp_fallback",
			Range:         "'Vendas'!A:B",
			Rows:          [][]any{{"a"}},
		})
		if !errors.Is(err, ErrProviderAPI) {
			t.Fatalf("expected ErrProviderAPI, got %v", err)
		}
		if appErrRes.LogID != "log_app_err" || len(appErrRes.Raw) == 0 {
			t.Fatalf("expected LogID and Raw on error, got %+v", appErrRes)
		}
	})
}

// TestUpdateRange verifies RAW defaults, validation, and response parsing.
func TestUpdateRange(t *testing.T) {
	t.Parallel()

	t.Run("validation errors", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		c := newTestClient(t, srv)

		if _, err := c.UpdateRange(context.Background(), UpdateRangeRequest{Range: "A1", Values: [][]any{{"x"}}}); err == nil {
			t.Fatal("expected error for empty SpreadsheetID")
		}
		if _, err := c.UpdateRange(context.Background(), UpdateRangeRequest{SpreadsheetID: "sp_1", Values: [][]any{{"x"}}}); err == nil {
			t.Fatal("expected error for empty Range")
		}
		if _, err := c.UpdateRange(context.Background(), UpdateRangeRequest{SpreadsheetID: "sp_1", Range: "A1"}); err == nil {
			t.Fatal("expected error for empty Values")
		}
		if _, err := c.UpdateRange(context.Background(), UpdateRangeRequest{
			SpreadsheetID: "sp_1",
			Range:         "A1",
			Values:        [][]any{{make(chan int)}},
		}); err == nil {
			t.Fatal("expected encode error")
		}
	})

	t.Run("defaults to RAW and handles response and error", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		srv.HandleTool(SlugUpdateValues, func(_ string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			var args map[string]any
			_ = json.Unmarshal(req.Arguments, &args)
			if args["value_input_option"] != ValueInputRaw {
				t.Errorf("value_input_option = %v, want RAW", args["value_input_option"])
			}
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_upd_1",
				Data:       json.RawMessage(`{"updatedRange":"'Vendas'!B2","updatedRows":1,"updatedColumns":1,"updatedCells":1}`),
			}
		})

		c := newTestClient(t, srv)
		res, err := c.UpdateRange(context.Background(), UpdateRangeRequest{
			SpreadsheetID: "sp_1",
			Range:         "'Vendas'!B2",
			Values:        [][]any{{"=CMD|'/C calc'!A0"}},
		})
		if err != nil {
			t.Fatalf("UpdateRange() error = %v", err)
		}
		if res.SpreadsheetID != "sp_1" || res.UpdatedRange != "'Vendas'!B2" || res.UpdatedCells != 1 {
			t.Fatalf("unexpected UpdateRangeResult: %+v", res)
		}

		// Malformed or empty update meta stays tolerant.
		if meta := extractUpdateMeta(nil); meta.UpdatedCells != 0 {
			t.Fatalf("unexpected meta for nil: %+v", meta)
		}
		if meta := extractUpdateMeta(json.RawMessage(`not-json`)); meta.UpdatedCells != 0 {
			t.Fatalf("unexpected meta for invalid json: %+v", meta)
		}

		srv.HandleTool(SlugUpdateValues, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_upd_err",
				Error:      "Forbidden",
				Data:       json.RawMessage(`{"status":403}`),
			}
		})
		updErrRes, err := c.UpdateRange(context.Background(), UpdateRangeRequest{
			SpreadsheetID: "sp_1",
			Range:         "'Vendas'!B2",
			Values:        [][]any{{"ok"}},
		})
		if !errors.Is(err, ErrProviderAPI) {
			t.Fatalf("expected ErrProviderAPI, got %v", err)
		}
		if updErrRes.LogID != "log_upd_err" || len(updErrRes.Raw) == 0 {
			t.Fatalf("expected LogID and Raw on error, got %+v", updErrRes)
		}
	})
}

// TestCreate verifies spreadsheet creation and initial data writes using the returned sheet name.
func TestCreate(t *testing.T) {
	t.Parallel()

	t.Run("create without initial data", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		srv.HandleTool(SlugCreateSpreadsheet, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_cr_1",
				Data: json.RawMessage(`{
					"spreadsheetId": "sp_new_1",
					"spreadsheetUrl": "https://docs.google.com/spreadsheets/d/sp_new_1/edit",
					"properties": {"title": "Pipeline 2027"},
					"sheets": [{"properties": {"title": "Página1"}}]
				}`),
			}
		})
		c := newTestClient(t, srv)
		res, err := c.Create(context.Background(), CreateRequest{Title: "Pipeline 2027"})
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if res.SpreadsheetID != "sp_new_1" || res.Title != "Pipeline 2027" || res.SheetName != "Página1" || res.SpreadsheetURL == "" {
			t.Fatalf("unexpected CreateResult: %+v", res)
		}
	})

	t.Run("create with headers and rows uses returned first sheet name", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		srv.HandleTool(SlugCreateSpreadsheet, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_cr_2",
				Data: json.RawMessage(`{
					"spreadsheet_id": "sp_new_2",
					"spreadsheet_url": "https://docs.google.com/spreadsheets/d/sp_new_2/edit",
					"title": "Customers",
					"sheets": [{"properties": {"title": "Dados '27"}}]
				}`),
			}
		})
		srv.HandleTool(SlugUpdateValues, func(_ string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			var args map[string]any
			_ = json.Unmarshal(req.Arguments, &args)
			if args["range"] != "'Dados ''27'!A1" {
				t.Errorf("range = %v, want 'Dados ''27'!A1", args["range"])
			}
			if args["value_input_option"] != ValueInputRaw {
				t.Errorf("value_input_option = %v, want RAW", args["value_input_option"])
			}
			return composio.ToolExecuteResponse{
				Successful: true,
				Data:       json.RawMessage(`{"updatedRange":"'Dados ''27'!A1:B2","updatedRows":2}`),
			}
		})
		c := newTestClient(t, srv)
		res, err := c.Create(context.Background(), CreateRequest{
			Title:   "Customers",
			Headers: []string{"Email", "Nome"},
			Rows:    [][]any{{"ana@example.com", "Ana"}},
		})
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if res.UpdatedRange != "'Dados ''27'!A1:B2" || res.SheetName != "Dados '27" {
			t.Fatalf("unexpected CreateResult: %+v", res)
		}
	})

	t.Run("create error paths", func(t *testing.T) {
		// 1. Upstream error on CreateSpreadsheet preserves LogID and Raw.
		srv := composiotest.NewServer(t)
		srv.HandleTool(SlugCreateSpreadsheet, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_cr_err",
				Error:      "Forbidden",
				Data:       json.RawMessage(`{"status":403}`),
			}
		})
		c := newTestClient(t, srv)
		crErrRes, err := c.Create(context.Background(), CreateRequest{Title: "Fail"})
		if !errors.Is(err, ErrProviderAPI) {
			t.Fatalf("expected ErrProviderAPI, got %v", err)
		}
		if crErrRes.LogID != "log_cr_err" || len(crErrRes.Raw) == 0 {
			t.Fatalf("expected LogID and Raw on Create error, got %+v", crErrRes)
		}

		// 2. Missing spreadsheet_id in response returns ErrCreateResultUncertain.
		srv.HandleTool(SlugCreateSpreadsheet, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_cr_noid",
				Data:       json.RawMessage(`{"title":"NoID"}`),
			}
		})
		noIDRes, err := c.Create(context.Background(), CreateRequest{Title: "NoID"})
		if !errors.Is(err, ErrCreateResultUncertain) {
			t.Fatalf("expected ErrCreateResultUncertain, got %v", err)
		}
		if noIDRes.LogID != "log_cr_noid" || len(noIDRes.Raw) == 0 {
			t.Fatalf("expected LogID and Raw on uncertain Create, got %+v", noIDRes)
		}

		// 3. Missing first sheet name when Headers/Rows requested returns ErrInitialDataNotWritten.
		srv.HandleTool(SlugCreateSpreadsheet, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_cr_nosheet",
				Data:       json.RawMessage(`{"spreadsheetId":"sp_no_sheet"}`),
			}
		})
		partial, err := c.Create(context.Background(), CreateRequest{
			Title:   "NoSheet",
			Headers: []string{"Col1"},
		})
		if !errors.Is(err, ErrInitialDataNotWritten) || partial.SpreadsheetID != "sp_no_sheet" {
			t.Fatalf("expected ErrInitialDataNotWritten with sp_no_sheet, got %+v, %v", partial, err)
		}

		// 4. Write failure after creation preserves both ErrInitialDataNotWritten and ErrProviderAPI.
		srv.HandleTool(SlugCreateSpreadsheet, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_cr_partial",
				Data: json.RawMessage(`{
					"spreadsheetId": "sp_partial",
					"sheets": [{"properties": {"title": "Aba1"}}]
				}`),
			}
		})
		srv.HandleTool(SlugUpdateValues, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
			return composio.ToolExecuteResponse{
				Successful: false,
				LogID:      "log_upd_partial_err",
				Error:      "Quota exceeded",
				Data:       json.RawMessage(`{"error":{"code":429}}`),
			}
		})
		partial2, err := c.Create(context.Background(), CreateRequest{
			Title: "Partial",
			Rows:  [][]any{{"v1"}},
		})
		if !errors.Is(err, ErrInitialDataNotWritten) || !errors.Is(err, ErrProviderAPI) || partial2.SpreadsheetID != "sp_partial" || partial2.LogID != "log_cr_partial" {
			t.Fatalf("expected ErrInitialDataNotWritten + ErrProviderAPI with sp_partial, got %+v, %v", partial2, err)
		}

		// extractCreatedSpreadsheet edge cases.
		if got := extractCreatedSpreadsheet(nil); got.SpreadsheetID != "" {
			t.Fatalf("unexpected non-empty for nil: %+v", got)
		}
		if got := extractCreatedSpreadsheet(json.RawMessage(`{bad`)); got.SpreadsheetID != "" {
			t.Fatalf("unexpected non-empty for invalid json: %+v", got)
		}
	})
}
