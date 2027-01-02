package sheetsmcp_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"

	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// fakeSheetsConfig customizes fake Composio + Google Sheets responses for tests.
type fakeSheetsConfig struct {
	// mu guards concurrent reads and writes from tests and HTTP handlers.
	mu sync.Mutex
	// ownerUserID overrides the user_id returned by GET /api/v3/connected_accounts.
	ownerUserID string
	// ownerAccountID overrides the connected account id returned by GET /api/v3/connected_accounts.
	ownerAccountID string
	// ownerToolkit overrides the toolkit slug returned by GET /api/v3/connected_accounts.
	ownerToolkit string
	// omitOwner returns an empty connected accounts list.
	omitOwner bool
	// failStatus forces an HTTP error status on tool execution.
	failStatus int
	// failToolSlug restricts failStatus to one Composio tool slug when non-empty.
	failToolSlug string
	// returnMismatchedID makes Google Sheets tool responses return a wrong spreadsheetId.
	returnMismatchedID bool
	// returnEmptyID makes GetSpreadsheetInfo omit spreadsheetId.
	returnEmptyID bool
	// nextPageToken sets nextPageToken on search and value reads.
	nextPageToken string
	// extraRows generates more than 200 rows to test row-cap truncation.
	extraRows int
	// rawDataOverride overrides the "data" field returned by tool execution.
	rawDataOverride string
	// toolFailure returns successful=false from Composio tool execution.
	toolFailure bool
	// toolFailureSlug restricts toolFailure to one Composio tool slug when non-empty.
	toolFailureSlug string
	// mutateTitle changes the spreadsheet title returned by GetSpreadsheetInfo.
	mutateTitle string
	// mutateCellValue changes the cell value returned by GetValues.
	mutateCellValue string
	// emptyWriteResp causes write/destructive responses to omit ID/range.
	emptyWriteResp bool
	// singleTab makes GetSpreadsheetInfo return only one worksheet tab.
	singleTab bool
	// noTabs makes GetSpreadsheetInfo return zero worksheet tabs.
	noTabs bool
	// gridRows overrides gridProperties.rowCount (defaults to 100).
	gridRows int64
	// gridCols overrides gridProperties.columnCount (defaults to 26).
	gridCols int64
	// omitGridProps omits gridProperties from GetSpreadsheetInfo tabs when true.
	omitGridProps bool
	// formulaValues overrides values returned when value_render_option is FORMULA.
	formulaValues [][]any
	// failFormulaRead forces an HTTP 500 when value_render_option is FORMULA.
	failFormulaRead bool
	// driveFolderName overrides the folder name returned by GetDriveFileMetadata.
	driveFolderName string
	// failDriveMetadata forces an HTTP 404 on GetDriveFileMetadata.
	failDriveMetadata bool
}

// newFakeSheetsServer starts an httptest.Server mocking Composio Platform API
// v3.1 connected accounts and Google Sheets tool execution.
func newFakeSheetsServer(rec *mcptest.RequestRecorder, cfg *fakeSheetsConfig) *httptest.Server {
	if cfg == nil {
		cfg = &fakeSheetsConfig{}
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rec != nil {
			rec.Record(r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")

		cfg.mu.Lock()
		ownerUser := cfg.ownerUserID
		if ownerUser == "" {
			ownerUser = "user-1"
		}
		ownerAcct := cfg.ownerAccountID
		if ownerAcct == "" {
			ownerAcct = "ca-sheets-1"
		}
		ownerSlug := cfg.ownerToolkit
		if ownerSlug == "" {
			ownerSlug = "googlesheets"
		}
		omitOwner := cfg.omitOwner
		failStatus := cfg.failStatus
		failToolSlug := cfg.failToolSlug
		mismatchID := cfg.returnMismatchedID
		emptyID := cfg.returnEmptyID
		nextToken := cfg.nextPageToken
		extraRows := cfg.extraRows
		rawOverride := cfg.rawDataOverride
		toolFailure := cfg.toolFailure
		toolFailureSlug := cfg.toolFailureSlug
		mutateTitle := cfg.mutateTitle
		mutateCellValue := cfg.mutateCellValue
		emptyWriteResp := cfg.emptyWriteResp
		singleTab := cfg.singleTab
		noTabs := cfg.noTabs
		gridRows := cfg.gridRows
		if gridRows == 0 {
			gridRows = 100
		}
		gridCols := cfg.gridCols
		if gridCols == 0 {
			gridCols = 26
		}
		formulaValues := cfg.formulaValues
		failFormulaRead := cfg.failFormulaRead
		driveFolderName := cfg.driveFolderName
		failDriveMetadata := cfg.failDriveMetadata
		cfg.mu.Unlock()

		p := r.URL.Path
		if r.Method == http.MethodGet && strings.HasSuffix(p, "/connected_accounts") {
			if failStatus != 0 && failToolSlug == "CONNECTED_ACCOUNTS" {
				w.WriteHeader(failStatus)
				_, _ = fmt.Fprintf(w, `{"message":"simulated error","status":%d}`, failStatus)
				return
			}
			if omitOwner {
				_, _ = w.Write([]byte(`{"items":[]}`))
				return
			}
			_, _ = fmt.Fprintf(w, `{"items":[{"id":%q,"user_id":%q,"toolkit":{"slug":%q},"status":"ACTIVE"}]}`, ownerAcct, ownerUser, ownerSlug)
			return
		}

		if r.Method == http.MethodPost && strings.Contains(p, "/tools/execute/") {
			slug := p[strings.LastIndex(p, "/")+1:]
			if failStatus != 0 && (failToolSlug == "" || failToolSlug == slug) {
				w.WriteHeader(failStatus)
				_, _ = fmt.Fprintf(w, `{"message":"simulated upstream error","status":%d}`, failStatus)
				return
			}
			var body struct {
				Arguments map[string]any `json:"arguments"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if toolFailure && (toolFailureSlug == "" || toolFailureSlug == slug) {
				_, _ = w.Write([]byte(`{"successful":false,"error":"spreadsheet unavailable","log_id":"log-err"}`))
				return
			}
			if rawOverride != "" {
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":%s,"log_id":"log-override"}`, rawOverride)
				return
			}

			reqID, _ := body.Arguments["spreadsheet_id"].(string)
			if reqID == "" {
				reqID, _ = body.Arguments["spreadsheetId"].(string)
			}
			respID := reqID
			if mismatchID {
				respID = "wrong-spreadsheet-999"
			}
			if emptyID {
				respID = ""
			}

			switch slug {
			case "GOOGLESHEETS_SEARCH_SPREADSHEETS":
				files := []map[string]any{
					{"id": "sheet-123", "name": "Financeiro 2027 Bearer secret-tok-123", "modifiedTime": "2027-01-01T10:00:00Z"},
					{"id": "sheet-456", "name": "Roadmap Q1"},
				}
				payload := map[string]any{"files": files}
				if nextToken != "" {
					payload["nextPageToken"] = nextToken
				}
				b, _ := json.Marshal(payload)
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":%s,"log_id":"log-search"}`, b)

			case "GOOGLESHEETS_GET_SPREADSHEET_INFO":
				title := "Orcamento ghp_abcdefghijklmnopqrstuvwxyz1234567890"
				if mutateTitle != "" {
					title = mutateTitle
				}
				var sheetsList []map[string]any
				if !noTabs {
					tab0Props := map[string]any{
						"sheetId": 0,
						"title":   "Resumo",
						"index":   0,
						"hidden":  false,
					}
					if !cfg.omitGridProps {
						tab0Props["gridProperties"] = map[string]any{"rowCount": gridRows, "columnCount": gridCols}
					}
					sheetsList = append(sheetsList, map[string]any{"properties": tab0Props})
					if !singleTab {
						tab1Props := map[string]any{
							"sheetId": 1,
							"title":   "Notas",
							"index":   1,
							"hidden":  true,
						}
						if !cfg.omitGridProps {
							tab1Props["gridProperties"] = map[string]any{"rowCount": gridRows, "columnCount": gridCols}
						}
						sheetsList = append(sheetsList, map[string]any{"properties": tab1Props})
					}
				}
				payload := map[string]any{
					"spreadsheetId": respID,
					"properties": map[string]any{
						"title":    title,
						"locale":   "pt_BR",
						"timeZone": "America/Sao_Paulo",
					},
					"sheets": sheetsList,
				}
				b, _ := json.Marshal(payload)
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":%s,"log_id":"log-info"}`, b)

			case "GOOGLESHEETS_GET_SHEET_NAMES":
				payload := map[string]any{
					"spreadsheet_id": respID,
					"sheet_names":    []string{"Resumo", "Vendas"},
				}
				b, _ := json.Marshal(payload)
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":%s,"log_id":"log-names"}`, b)

			case "GOOGLESHEETS_VALUES_GET":
				renderOpt, _ := body.Arguments["value_render_option"].(string)
				if renderOpt == "FORMULA" {
					if failFormulaRead {
						w.WriteHeader(http.StatusInternalServerError)
						_, _ = w.Write([]byte(`{"message":"formula read failed","status":500}`))
						return
					}
					rows := formulaValues
					if rows == nil {
						rows = [][]any{
							{"id", "cliente", "nota"},
							{json.Number("1"), "Maria", "ok"},
						}
					}
					payload := map[string]any{
						"spreadsheetId": respID,
						"range":         "Resumo!A1:C3",
						"values":        rows,
					}
					b, _ := json.Marshal(payload)
					_, _ = fmt.Fprintf(w, `{"successful":true,"data":%s,"log_id":"log-vals-formula"}`, b)
					return
				}
				mariaVal := "Maria"
				if mutateCellValue != "" {
					mariaVal = mutateCellValue
				}
				rows := [][]any{
					{"id", "cliente", "nota"},
					{json.Number("9007199254740993"), mariaVal, "API_KEY=sk-ant-secretvalue999999999999"},
					{json.Number("2"), "Joao", "postgres://admin:hunter2@db.internal:5432/prod"},
				}
				for i := 0; i < extraRows; i++ {
					rows = append(rows, []any{i + 10, fmt.Sprintf("row-%d", i), "ok"})
				}
				payload := map[string]any{
					"spreadsheetId": respID,
					"range":         "Resumo!A1:C3",
					"values":        rows,
				}
				if nextToken != "" {
					payload["nextPageToken"] = nextToken
				}
				b, _ := json.Marshal(payload)
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":%s,"log_id":"log-vals"}`, b)

			case "GOOGLESHEETS_LOOKUP_SPREADSHEET_ROW":
				payload := map[string]any{
					"spreadsheet_id": respID,
					"row_number":     2,
					"values":         []any{"Maria", "Bearer super-secret-jwt-999"},
				}
				b, _ := json.Marshal(payload)
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":%s,"log_id":"log-lookup"}`, b)

			case "GOOGLESHEETS_BATCH_GET":
				rows := [][]any{{"a", "Bearer secret-batch-1"}}
				for i := 0; i < extraRows; i++ {
					rows = append(rows, []any{i, "val"})
				}
				payload := map[string]any{
					"spreadsheetId": respID,
					"valueRanges": []map[string]any{
						{"range": "Resumo!A1:B2", "values": rows},
					},
				}
				b, _ := json.Marshal(payload)
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":%s,"log_id":"log-batch"}`, b)

			case "GOOGLESHEETS_GET_DRIVE_FILE_METADATA":
				if failDriveMetadata {
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"message":"folder not found","status":404}`))
					return
				}
				fileID, _ := body.Arguments["file_id"].(string)
				name := driveFolderName
				if name == "" {
					name = "Financeiro 2027"
				}
				payload := map[string]any{
					"id":       fileID,
					"name":     name,
					"mimeType": "application/vnd.google-apps.folder",
				}
				b, _ := json.Marshal(payload)
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":%s,"log_id":"log-drive"}`, b)

			case "GOOGLESHEETS_CREATE_GOOGLE_SHEET1":
				if emptyWriteResp {
					_, _ = w.Write([]byte(`{"successful":true,"data":{},"log_id":"log-create-empty"}`))
					return
				}
				_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"sheet-new-1","properties":{"title":"Nova Planilha"},"sheets":[{"properties":{"title":"Sheet1"}}]},"log_id":"log-create"}`))

			case "GOOGLESHEETS_ADD_SHEET":
				if emptyWriteResp {
					_, _ = w.Write([]byte(`{"successful":true,"data":{},"log_id":"log-add-empty"}`))
					return
				}
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":{"spreadsheetId":%q,"replies":[{"addSheet":{"properties":{"sheetId":7,"title":"NovaAba"}}}]},"log_id":"log-add"}`, respID)

			case "GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND":
				if emptyWriteResp {
					_, _ = w.Write([]byte(`{"successful":true,"data":{"updates":{}},"log_id":"log-append-empty"}`))
					return
				}
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":{"spreadsheetId":%q,"updates":{"updatedRange":"Resumo!A4:C4","updatedRows":1}},"log_id":"log-append"}`, respID)

			case "GOOGLESHEETS_VALUES_UPDATE":
				if emptyWriteResp {
					_, _ = w.Write([]byte(`{"successful":true,"data":{},"log_id":"log-upd-empty"}`))
					return
				}
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":{"spreadsheetId":%q,"updatedRange":"Resumo!A2:C2","updatedCells":3},"log_id":"log-upd"}`, respID)

			case "GOOGLESHEETS_CLEAR_VALUES":
				if emptyWriteResp {
					_, _ = w.Write([]byte(`{"successful":true,"data":{},"log_id":"log-clr-empty"}`))
					return
				}
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":{"spreadsheetId":%q,"clearedRange":"Resumo!A2:C3"},"log_id":"log-clr"}`, respID)

			case "GOOGLESHEETS_DELETE_SHEET":
				if emptyWriteResp {
					_, _ = w.Write([]byte(`{"successful":true,"data":{},"log_id":"log-delsh-empty"}`))
					return
				}
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":{"spreadsheetId":%q,"replies":[{}]},"log_id":"log-delsh"}`, respID)

			case "GOOGLESHEETS_DELETE_DIMENSION":
				if emptyWriteResp {
					_, _ = w.Write([]byte(`{"successful":true,"data":{},"log_id":"log-deldim-empty"}`))
					return
				}
				_, _ = fmt.Fprintf(w, `{"successful":true,"data":{"spreadsheetId":%q,"replies":[{}]},"log_id":"log-deldim"}`, respID)

			default:
				w.WriteHeader(http.StatusNotFound)
				_, _ = fmt.Fprintf(w, `{"message":"unmocked tool %s"}`, slug)
			}
			return
		}

		w.WriteHeader(http.StatusNotFound)
		_, _ = fmt.Fprintf(w, `{"message":"unmocked route %s %s"}`, r.Method, p)
	}))
}
