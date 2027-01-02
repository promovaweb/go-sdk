package sheetsmcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// TestPreviewSafetyHelpersFullCoverage exercises all edge branches of the R8
// A1-range, column-letter, formula-reading, and destructive-preview helpers.
func TestPreviewSafetyHelpersFullCoverage(t *testing.T) {
	t.Parallel()

	if got := columnIndexToLetters(26); got != "AA" {
		t.Fatalf("columnIndexToLetters(26) = %q, want AA", got)
	}

	// parseA1Part edge cases.
	for _, tc := range []struct {
		in     string
		wantOK bool
	}{
		{"", false},
		{"$", false},
		{"a1", true},
		{"A1B", false},
		{"0", false},
	} {
		_, _, ok := parseA1Part(tc.in)
		if ok != tc.wantOK {
			t.Fatalf("parseA1Part(%q) ok=%v, want %v", tc.in, ok, tc.wantOK)
		}
	}

	// validateValuesFitA1Range non-bounded / unparseable forms return nil.
	for _, rng := range []string{
		"Sheet1!",
		"Sheet1!1A",
		"Sheet1!1A:2B",
		"Sheet1!A1:B2:C3",
	} {
		if err := validateValuesFitA1Range(rng, [][]any{{"x"}}); err != nil {
			t.Fatalf("validateValuesFitA1Range(%q) = %v, want nil", rng, err)
		}
	}

	// Quoted sheet name unescaping.
	qRange, name, err := resolveRangeWithSheetName("'Minha ''Aba'''!A1:B2", spreadsheetSummary{})
	if err != nil || qRange != "'Minha ''Aba'''!A1:B2" || name != "Minha 'Aba'" {
		t.Fatalf("resolveRangeWithSheetName quoted = (%q, %q, %v)", qRange, name, err)
	}

	// Stub server covering fetchVerifiedRangeFormulas decode/mismatch errors,
	// prepareDeleteDimension read error, and delete_sheet with omitted gridProperties.
	var mode string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca-1","user_id":"u-1","toolkit":{"slug":"googlesheets"},"status":"ACTIVE"}]}`))
			return
		}
		slug := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		switch slug {
		case "GOOGLESHEETS_GET_SPREADSHEET_INFO":
			_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"sheet-123","properties":{"title":"P"},"sheets":[{"properties":{"sheetId":0,"title":"A"}},{"properties":{"sheetId":1,"title":"B"}}]},"log_id":"l"}`))
		case "GOOGLESHEETS_VALUES_GET":
			switch mode {
			case "bad_json":
				_, _ = w.Write([]byte(`{"successful":true,"data":"not-an-object","log_id":"l"}`))
			case "mismatch_id":
				_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"wrong-id","values":[["=1+1"]]},"log_id":"l"}`))
			case "read_err":
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"err","status":500}`))
			default:
				_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"sheet-123","values":[["ok"]]},"log_id":"l"}`))
			}
		case "GOOGLESHEETS_DELETE_SHEET":
			_, _ = w.Write([]byte(`{"successful":true,"data":"not-an-object","log_id":"l"}`))
		case "GOOGLESHEETS_GET_DRIVE_FILE_METADATA":
			switch mode {
			case "drive_bad_json":
				_, _ = w.Write([]byte(`{"successful":true,"data":"not-an-object","log_id":"l"}`))
			case "drive_mismatch":
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"other-id","name":"X"},"log_id":"l"}`))
			default:
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"fld-1"},"log_id":"l"}`))
			}
		}
	}))
	defer srv.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if regErr := reg.Register("local", Account{
		Alias:              "p",
		APIKey:             composio.NewSecret("k"),
		UserID:             "u-1",
		ConnectedAccountID: "ca-1",
		BaseURL:            srv.URL,
	}); regErr != nil {
		t.Fatalf("Register: %v", regErr)
	}
	acc, err := reg.Resolve("local", "p")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	ctx := context.Background()
	mode = "bad_json"
	if _, unavail := fetchVerifiedRangeFormulas(ctx, acc.Client, "sheet-123", "A!A1:B1"); !unavail {
		t.Fatal("expected unavailable=true on non-object formula payload")
	}
	mode = "mismatch_id"
	if _, unavail := fetchVerifiedRangeFormulas(ctx, acc.Client, "sheet-123", "A!A1:B1"); !unavail {
		t.Fatal("expected unavailable=true on mismatched spreadsheetId in formula payload")
	}

	// prepareDeleteDimension returns error when reading target content fails.
	mode = "read_err"
	rawDim, _ := json.Marshal(map[string]any{
		"spreadsheet_id": "sheet-123",
		"sheet_id":       1,
		"dimension":      "ROWS",
		"start_index":    0,
		"end_index":      1,
	})
	if _, dimErr := prepareDeleteDimension(ctx, reg, sdkmcp.ToolCall{
		Identity:     auth.Identity{Subject: "local"},
		RawArguments: rawDim,
	}); dimErr == nil {
		t.Fatal("prepareDeleteDimension should fail when range read fails")
	}

	// delete_sheet preview when sample read fails (covers prepareDeleteSheet rErr)
	// and delete_dimension handler when prepareDeleteDimension fails.
	mode = "read_err"
	mod := Module(reg, WithDestructive())
	var delSheet, delDim sdkmcp.Tool
	for _, tl := range mod.Tools {
		switch tl.Name {
		case "delete_sheet":
			delSheet = tl
		case "delete_dimension":
			delDim = tl
		}
	}
	rawDel, _ := json.Marshal(map[string]any{
		"spreadsheet_id": "sheet-123",
		"sheet_id":       1,
	})
	if _, prevErr := delSheet.Preview(ctx, sdkmcp.ToolCall{
		Identity:     auth.Identity{Subject: "local"},
		RawArguments: rawDel,
	}); prevErr == nil {
		t.Fatal("delete_sheet preview should fail when sample read fails")
	}
	if _, hErr := delDim.Handler(ctx, sdkmcp.ToolCall{
		Identity:     auth.Identity{Subject: "local"},
		RawArguments: rawDim,
	}); hErr == nil {
		t.Fatal("delete_dimension handler should fail when prepareDeleteDimension fails")
	}

	// delete_sheet preview when gridProperties is omitted, and Handler decode error.
	mode = ""
	prev, err := delSheet.Preview(ctx, sdkmcp.ToolCall{
		Identity:     auth.Identity{Subject: "local"},
		RawArguments: rawDel,
	})
	if err != nil || !strings.Contains(prev.Summary, "dimensions not reported") {
		t.Fatalf("delete_sheet preview without gridProperties = (%q, %v)", prev.Summary, err)
	}
	if _, hErr := delSheet.Handler(ctx, sdkmcp.ToolCall{
		Identity:     auth.Identity{Subject: "local"},
		RawArguments: rawDel,
	}); hErr == nil {
		t.Fatal("delete_sheet handler should fail on non-object response data")
	}

	// R9 internal branch coverage: formatPreviewMatrix partial-row cap & marshal error,
	// formatUserEnteredFormulaWarning non-string/empty cells, lookupDriveFolderName edge cases,
	// and resolveUniqueTabTitle skipping to (3).
	partialRows := make([][]any, 2)
	row1 := make([]any, 195)
	row2 := make([]any, 10)
	for i := range row1 {
		row1[i] = i
	}
	for i := range row2 {
		row2[i] = i
	}
	partialRows[0] = row1
	partialRows[1] = row2
	if got := formatPreviewMatrix(partialRows); !strings.Contains(got, "5 cell(s) omitted") {
		t.Fatalf("formatPreviewMatrix partial row = %q", got)
	}
	badRow := make([]any, 205)
	badRow[0] = make(chan int)
	if got := formatPreviewMatrix([][]any{badRow}); got != "[]" {
		t.Fatalf("formatPreviewMatrix unmarshalable large matrix = %q, want []", got)
	}
	if got := formatUserEnteredFormulaWarning("USER_ENTERED", [][]any{{123, "   ", "plain"}}); got != "" {
		t.Fatalf("formatUserEnteredFormulaWarning non-formula = %q, want empty", got)
	}
	for _, m := range []string{"drive_bad_json", "drive_mismatch", "drive_empty_name"} {
		mode = m
		if _, ok := lookupDriveFolderName(ctx, acc.Client, "fld-1"); ok {
			t.Fatalf("lookupDriveFolderName(mode=%s) = true, want false", m)
		}
	}
	finalTitle, renamed, uErr := resolveUniqueTabTitle("Resumo", []sheetTabInfo{{title: "Resumo"}, {title: "Resumo (2)"}}, true)
	if uErr != nil || !renamed || finalTitle != "Resumo (3)" {
		t.Fatalf("resolveUniqueTabTitle = (%q, %v, %v), want (Resumo (3), true, nil)", finalTitle, renamed, uErr)
	}
}
