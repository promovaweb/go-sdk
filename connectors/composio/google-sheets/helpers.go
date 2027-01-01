package sheets

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Common Google Sheets value input, insert data, and value render options used
// by the package helpers.
const (
	// ValueInputRaw stores values as literal strings without formula evaluation.
	// It is the default for write helpers to prevent formula injection from
	// untrusted input.
	ValueInputRaw = "RAW"
	// ValueInputUserEntered parses values as if typed in the Sheets UI (formulas
	// starting with '=' are evaluated). Use only with trusted input.
	ValueInputUserEntered = "USER_ENTERED"

	// InsertDataInsertRows inserts new rows for appended data instead of
	// overwriting existing cells below the table.
	InsertDataInsertRows = "INSERT_ROWS"
	// InsertDataOverwrite overwrites cells below the detected table.
	InsertDataOverwrite = "OVERWRITE"

	// ValueRenderFormatted returns values as displayed in the Sheets UI.
	ValueRenderFormatted = "FORMATTED_VALUE"
	// ValueRenderUnformatted returns raw numbers, booleans, and strings.
	ValueRenderUnformatted = "UNFORMATTED_VALUE"
	// ValueRenderFormula returns formula text instead of evaluated results.
	ValueRenderFormula = "FORMULA"
)

// Sentinel errors returned by high-level helpers when a response is
// unrecognized or a write outcome requires caller verification before retrying.
var (
	// ErrUnrecognizedResponse is returned by helpers such as [Client.ReadRows]
	// when a tool response does not match any recognized payload structure.
	// LogID and Raw remain populated on the returned result for inspection.
	ErrUnrecognizedResponse = errors.New("sheets: unrecognized tool response payload")
	// ErrCreateResultUncertain is returned by [Client.Create] when
	// GOOGLESHEETS_CREATE_GOOGLE_SHEET1 succeeded without returning a
	// spreadsheet_id. Check Google Drive before retrying to avoid duplicate
	// spreadsheets.
	ErrCreateResultUncertain = errors.New("sheets: create spreadsheet succeeded without returning spreadsheet_id; check Google Drive before retrying")
	// ErrInitialDataNotWritten is returned by [Client.Create] when the
	// spreadsheet was created (SpreadsheetID is set in [CreateResult]) but
	// writing the requested Headers or Rows could not be completed.
	ErrInitialDataNotWritten = errors.New("sheets: spreadsheet created but initial data was not written")
)

// ReadRowsRequest configures [Client.ReadRows].
type ReadRowsRequest struct {
	// SpreadsheetID is the Google Spreadsheet identifier.
	SpreadsheetID string
	// Range is the A1 range to read (for example, "'Sales'!A1:E100").
	Range string
	// ValueRenderOption controls how cell values are rendered. Defaults to
	// [ValueRenderFormatted] when empty.
	ValueRenderOption string
}

// ReadRowsResult holds the rows read by [Client.ReadRows], mapped by header
// name alongside the raw 2D values and original payload.
type ReadRowsResult struct {
	// Range is the resolved A1 range reported by Google Sheets, when present.
	Range string
	// Headers contains the normalized column headers from the first row.
	// Empty headers become "col_N" and duplicate headers receive "_2", "_3"
	// suffixes without dropping any column.
	Headers []string
	// Rows maps each data row (starting at row 2) from header name to cell text.
	// Extra cells beyond the header length use "col_N" keys.
	Rows []map[string]string
	// Values holds the decoded 2D cell matrix using [json.Number] for numbers so
	// large integers do not lose precision.
	Values [][]any
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the original JSON data payload returned by the tool.
	Raw json.RawMessage
}

// ReadRows reads a range via GOOGLESHEETS_VALUES_GET and maps each row after
// the first to its corresponding column header.
//
// A recognized Google Sheets response with no values (an empty range) returns
// an empty [ReadRowsResult] and a nil error. An unrecognized payload returns
// an error matching [ErrUnrecognizedResponse] with LogID and Raw populated.
// Cell contents are preserved verbatim without trimming whitespace.
func (c *Client) ReadRows(ctx context.Context, req ReadRowsRequest) (ReadRowsResult, error) {
	var res ReadRowsResult
	if strings.TrimSpace(req.SpreadsheetID) == "" {
		return res, errors.New("sheets: spreadsheet_id is required")
	}
	if strings.TrimSpace(req.Range) == "" {
		return res, errors.New("sheets: range is required")
	}

	renderOpt := strings.TrimSpace(req.ValueRenderOption)
	if renderOpt == "" {
		renderOpt = ValueRenderFormatted
	}

	toolRes, _, err := c.GetValues(ctx, GetValuesParams{
		SpreadsheetID:     req.SpreadsheetID,
		Range:             req.Range,
		MajorDimension:    "ROWS",
		ValueRenderOption: renderOpt,
	})
	res.LogID = toolRes.LogID
	res.Raw = toolRes.Data
	if err != nil {
		return res, err
	}

	resolvedRange, values, err := extractValuesMatrix(toolRes.Data)
	if err != nil {
		return res, err
	}
	res.Range = resolvedRange
	if len(values) == 0 {
		return res, nil
	}

	res.Values = values
	headers := normalizeHeaders(values[0])
	res.Headers = headers

	if len(values) == 1 {
		return res, nil
	}

	rows := make([]map[string]string, 0, len(values)-1)
	for _, rawRow := range values[1:] {
		rowMap := make(map[string]string, max(len(headers), len(rawRow)))
		used := make(map[string]struct{}, len(headers))
		for i, h := range headers {
			used[h] = struct{}{}
			if i < len(rawRow) {
				rowMap[h] = formatCellValue(rawRow[i])
			} else {
				rowMap[h] = ""
			}
		}
		for i := len(headers); i < len(rawRow); i++ {
			key := uniqueHeaderName(fmt.Sprintf("col_%d", i+1), used)
			used[key] = struct{}{}
			rowMap[key] = formatCellValue(rawRow[i])
		}
		rows = append(rows, rowMap)
	}
	res.Rows = rows
	return res, nil
}

// AppendRowsRequest configures [Client.AppendRows].
type AppendRowsRequest struct {
	// SpreadsheetID is the Google Spreadsheet identifier.
	SpreadsheetID string
	// Range is the sheet-qualified A1 range (for example, "'Sales'!A:D").
	Range string
	// Rows holds the 2D rows to append. Empty slices are rejected.
	// In Google Sheets, nil (JSON null) leaves a cell skipped/empty and ""
	// writes an empty string.
	Rows [][]any
	// ValueInputOption controls how values are interpreted. Defaults to
	// [ValueInputRaw] to avoid formula evaluation on untrusted data.
	ValueInputOption string
	// InsertDataOption controls whether rows are inserted or overwritten.
	// Defaults to [InsertDataInsertRows].
	InsertDataOption string
}

// AppendRowsResult holds the recognized update metadata and original payload
// returned by [Client.AppendRows].
type AppendRowsResult struct {
	// SpreadsheetID is the spreadsheet identifier reported by the response.
	SpreadsheetID string
	// TableRange is the range of the table that rows were appended to.
	TableRange string
	// UpdatedRange is the A1 range covering the appended cells.
	UpdatedRange string
	// UpdatedRows is the number of appended rows reported by Google Sheets.
	UpdatedRows int
	// UpdatedColumns is the number of updated columns reported by Google Sheets.
	UpdatedColumns int
	// UpdatedCells is the number of updated cells reported by Google Sheets.
	UpdatedCells int
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the original JSON data payload returned by the tool.
	Raw json.RawMessage
}

// AppendRows appends one or more rows via GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND.
//
// Values are sent with [ValueInputRaw] by default; set [ValueInputUserEntered]
// explicitly when formulas or date parsing are intended. This write operation
// is never retried automatically.
func (c *Client) AppendRows(ctx context.Context, req AppendRowsRequest) (AppendRowsResult, error) {
	var res AppendRowsResult
	if strings.TrimSpace(req.SpreadsheetID) == "" {
		return res, errors.New("sheets: spreadsheet_id is required")
	}
	if strings.TrimSpace(req.Range) == "" {
		return res, errors.New("sheets: range is required")
	}
	if len(req.Rows) == 0 {
		return res, errors.New("sheets: at least one row is required")
	}

	encodedRows, err := encodeRows(req.Rows)
	if err != nil {
		return res, err
	}

	valueInput := strings.TrimSpace(req.ValueInputOption)
	if valueInput == "" {
		valueInput = ValueInputRaw
	}
	insertOpt := strings.TrimSpace(req.InsertDataOption)
	if insertOpt == "" {
		insertOpt = InsertDataInsertRows
	}

	toolRes, _, err := c.AppendValues(ctx, AppendValuesParams{
		SpreadsheetID:    req.SpreadsheetID,
		Range:            req.Range,
		Values:           encodedRows,
		MajorDimension:   "ROWS",
		ValueInputOption: valueInput,
		InsertDataOption: insertOpt,
	})
	res.LogID = toolRes.LogID
	res.Raw = toolRes.Data
	if err != nil {
		return res, err
	}
	meta := extractUpdateMeta(toolRes.Data)
	res.SpreadsheetID = meta.SpreadsheetID
	if res.SpreadsheetID == "" {
		res.SpreadsheetID = req.SpreadsheetID
	}
	res.TableRange = meta.TableRange
	res.UpdatedRange = meta.UpdatedRange
	res.UpdatedRows = meta.UpdatedRows
	res.UpdatedColumns = meta.UpdatedColumns
	res.UpdatedCells = meta.UpdatedCells
	return res, nil
}

// UpdateRangeRequest configures [Client.UpdateRange].
type UpdateRangeRequest struct {
	// SpreadsheetID is the Google Spreadsheet identifier.
	SpreadsheetID string
	// Range is the A1 cell or range to update (for example, "'Sales'!B2:C3").
	Range string
	// Values holds the 2D values to write. Empty slices are rejected.
	// Per the Google Sheets API, a nil cell (JSON null) skips the cell and keeps
	// its existing value unchanged, whereas an empty string ("") clears the cell.
	Values [][]any
	// ValueInputOption controls how values are interpreted. Defaults to
	// [ValueInputRaw] to avoid formula evaluation on untrusted data.
	ValueInputOption string
}

// UpdateRangeResult holds the recognized update metadata and original payload
// returned by [Client.UpdateRange].
type UpdateRangeResult struct {
	// SpreadsheetID is the spreadsheet identifier reported by the response.
	SpreadsheetID string
	// UpdatedRange is the A1 range that was updated.
	UpdatedRange string
	// UpdatedRows is the number of updated rows reported by Google Sheets.
	UpdatedRows int
	// UpdatedColumns is the number of updated columns reported by Google Sheets.
	UpdatedColumns int
	// UpdatedCells is the number of updated cells reported by Google Sheets.
	UpdatedCells int
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the original JSON data payload returned by the tool.
	Raw json.RawMessage
}

// UpdateRange writes values to a specific cell or range via
// GOOGLESHEETS_VALUES_UPDATE.
//
// Values are sent with [ValueInputRaw] by default; set [ValueInputUserEntered]
// explicitly when formulas or date parsing are intended. This write operation
// is never retried automatically.
func (c *Client) UpdateRange(ctx context.Context, req UpdateRangeRequest) (UpdateRangeResult, error) {
	var res UpdateRangeResult
	if strings.TrimSpace(req.SpreadsheetID) == "" {
		return res, errors.New("sheets: spreadsheet_id is required")
	}
	if strings.TrimSpace(req.Range) == "" {
		return res, errors.New("sheets: range is required")
	}
	if len(req.Values) == 0 {
		return res, errors.New("sheets: at least one row of values is required")
	}

	encodedRows, err := encodeRows(req.Values)
	if err != nil {
		return res, err
	}

	valueInput := strings.TrimSpace(req.ValueInputOption)
	if valueInput == "" {
		valueInput = ValueInputRaw
	}

	toolRes, _, err := c.UpdateValues(ctx, UpdateValuesParams{
		SpreadsheetID:    req.SpreadsheetID,
		Range:            req.Range,
		Values:           encodedRows,
		MajorDimension:   "ROWS",
		ValueInputOption: valueInput,
	})
	res.LogID = toolRes.LogID
	res.Raw = toolRes.Data
	if err != nil {
		return res, err
	}
	meta := extractUpdateMeta(toolRes.Data)
	res.SpreadsheetID = meta.SpreadsheetID
	if res.SpreadsheetID == "" {
		res.SpreadsheetID = req.SpreadsheetID
	}
	res.UpdatedRange = meta.UpdatedRange
	res.UpdatedRows = meta.UpdatedRows
	res.UpdatedColumns = meta.UpdatedColumns
	res.UpdatedCells = meta.UpdatedCells
	return res, nil
}

// CreateRequest configures [Client.Create].
type CreateRequest struct {
	// Title is the optional spreadsheet title.
	Title string
	// FolderID is the optional Google Drive folder ID where the spreadsheet is
	// created. Takes precedence over FolderName.
	FolderID string
	// FolderName is the optional Google Drive folder name where the spreadsheet
	// is created when FolderID is empty.
	FolderName string
	// Headers is an optional first row written to the first sheet returned by
	// Google Sheets after creation.
	Headers []string
	// Rows is an optional set of initial data rows written after Headers.
	Rows [][]any
	// ValueInputOption controls how initial Headers and Rows are interpreted.
	// Defaults to [ValueInputRaw].
	ValueInputOption string
}

// CreateResult holds the created spreadsheet metadata and original payload
// returned by [Client.Create].
type CreateResult struct {
	// SpreadsheetID is the newly created Google Spreadsheet identifier.
	SpreadsheetID string
	// SpreadsheetURL is the spreadsheet URL when returned by Google Sheets.
	SpreadsheetURL string
	// Title is the created spreadsheet title when returned by Google Sheets.
	Title string
	// SheetName is the title of the first worksheet returned by Google Sheets.
	SheetName string
	// UpdatedRange is the A1 range written when Headers or Rows were supplied.
	UpdatedRange string
	// LogID is the Composio execution log identifier of the creation call.
	LogID string
	// Raw is the original JSON data payload returned by the creation call.
	Raw json.RawMessage
}

// Create creates a new Google Spreadsheet via GOOGLESHEETS_CREATE_GOOGLE_SHEET1
// and, when Headers or Rows are provided, writes them starting at A1 of the
// first worksheet returned by the creation response (never assuming "Sheet1").
//
// If the creation succeeds without returning a spreadsheet_id, Create returns
// [ErrCreateResultUncertain] with LogID and Raw populated; check Google Drive
// before retrying. If writing initial data cannot proceed (missing first sheet
// name) or fails, Create returns the partial [CreateResult] containing
// SpreadsheetID alongside an error matching [ErrInitialDataNotWritten] (and the
// underlying error when the write failed), and never retries automatically.
func (c *Client) Create(ctx context.Context, req CreateRequest) (CreateResult, error) {
	var res CreateResult

	toolRes, _, err := c.CreateSpreadsheet(ctx, CreateSpreadsheetParams{
		Title:      req.Title,
		FolderID:   req.FolderID,
		FolderName: req.FolderName,
	})
	res.LogID = toolRes.LogID
	res.Raw = toolRes.Data
	if err != nil {
		return res, err
	}

	created := extractCreatedSpreadsheet(toolRes.Data)
	res.SpreadsheetID = created.SpreadsheetID
	res.SpreadsheetURL = created.SpreadsheetURL
	res.Title = created.Title
	res.SheetName = created.SheetName

	if res.SpreadsheetID == "" {
		return res, ErrCreateResultUncertain
	}

	if len(req.Headers) == 0 && len(req.Rows) == 0 {
		return res, nil
	}

	if res.SheetName == "" {
		return res, fmt.Errorf("%w: create response missing first sheet name", ErrInitialDataNotWritten)
	}

	matrix := make([][]any, 0, len(req.Rows)+1)
	if len(req.Headers) > 0 {
		headerRow := make([]any, len(req.Headers))
		for i, h := range req.Headers {
			headerRow[i] = h
		}
		matrix = append(matrix, headerRow)
	}
	matrix = append(matrix, req.Rows...)

	targetRange := quoteSheetName(res.SheetName) + "!A1"
	upd, err := c.UpdateRange(ctx, UpdateRangeRequest{
		SpreadsheetID:    res.SpreadsheetID,
		Range:            targetRange,
		Values:           matrix,
		ValueInputOption: req.ValueInputOption,
	})
	if err != nil {
		return res, fmt.Errorf("%w for spreadsheet %s: %w", ErrInitialDataNotWritten, res.SpreadsheetID, err)
	}
	res.UpdatedRange = upd.UpdatedRange
	return res, nil
}

// encodeRows marshals each row into a [json.RawMessage] without leaking cell
// values in error messages.
func encodeRows(rows [][]any) ([]json.RawMessage, error) {
	out := make([]json.RawMessage, len(rows))
	for i, row := range rows {
		if row == nil {
			out[i] = json.RawMessage("[]")
			continue
		}
		b, err := json.Marshal(row)
		if err != nil {
			return nil, fmt.Errorf("sheets: encode row %d: invalid value type", i)
		}
		out[i] = json.RawMessage(b)
	}
	return out, nil
}

// extractValuesMatrix decodes a Google Sheets values payload using UseNumber so
// large numbers keep exact digits. A recognized payload without "values"
// represents an empty range and returns (range, nil, nil).
func extractValuesMatrix(data json.RawMessage) (string, [][]any, error) {
	raw := unwrapToolData(data)
	if len(raw) == 0 {
		return "", nil, fmt.Errorf("%w: empty values response", ErrUnrecognizedResponse)
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	var obj map[string]any
	if err := dec.Decode(&obj); err != nil || obj == nil {
		return "", nil, fmt.Errorf("%w: expected JSON object", ErrUnrecognizedResponse)
	}

	// Support wrapped valueRanges[0] responses as well as direct ValueRange objects.
	if vr, ok := obj["valueRanges"]; ok {
		if list, ok := vr.([]any); ok {
			if len(list) == 0 {
				return "", nil, nil
			}
			first, ok := list[0].(map[string]any)
			if !ok || first == nil {
				return "", nil, fmt.Errorf("%w: valueRanges[0] is not an object", ErrUnrecognizedResponse)
			}
			obj = first
		}
	}

	resolvedRange, hasRange := asString(obj["range"])
	_, hasMajor := obj["majorDimension"]
	rawVals, hasValues := obj["values"]

	if !hasRange && !hasMajor && !hasValues {
		return "", nil, fmt.Errorf("%w: missing values, range, and majorDimension", ErrUnrecognizedResponse)
	}
	if !hasValues || rawVals == nil {
		return resolvedRange, nil, nil
	}

	list, ok := rawVals.([]any)
	if !ok {
		return "", nil, fmt.Errorf("%w: values field is not an array", ErrUnrecognizedResponse)
	}
	matrix := make([][]any, len(list))
	for i, item := range list {
		row, ok := item.([]any)
		if !ok {
			return "", nil, fmt.Errorf("%w: values row %d is not an array", ErrUnrecognizedResponse, i)
		}
		matrix[i] = row
	}
	return resolvedRange, matrix, nil
}

// normalizeHeaders builds unique, non-empty column header names from row 0
// without trimming non-blank header text.
func normalizeHeaders(row []any) []string {
	headers := make([]string, len(row))
	used := make(map[string]struct{}, len(row))
	for i, cell := range row {
		base := formatCellValue(cell)
		if strings.TrimSpace(base) == "" {
			base = fmt.Sprintf("col_%d", i+1)
		}
		name := uniqueHeaderName(base, used)
		used[name] = struct{}{}
		headers[i] = name
	}
	return headers
}

// uniqueHeaderName returns base if unused, or base_2, base_3, ... until unique.
func uniqueHeaderName(base string, used map[string]struct{}) string {
	if _, exists := used[base]; !exists {
		return base
	}
	for n := 2; ; n++ {
		candidate := fmt.Sprintf("%s_%d", base, n)
		if _, exists := used[candidate]; !exists {
			return candidate
		}
	}
}

// formatCellValue converts a decoded JSON cell value to its string form without
// losing precision on [json.Number].
func formatCellValue(v any) string {
	switch val := v.(type) {
	case nil:
		return ""
	case string:
		return val
	case json.Number:
		return val.String()
	case bool:
		return strconv.FormatBool(val)
	default:
		b, err := json.Marshal(val)
		if err != nil {
			return ""
		}
		return string(b)
	}
}

// updateMeta holds normalized fields extracted from append or update responses.
type updateMeta struct {
	// SpreadsheetID is the spreadsheet identifier reported in the response.
	SpreadsheetID string
	// TableRange is the table range reported by append responses.
	TableRange string
	// UpdatedRange is the A1 range of updated cells.
	UpdatedRange string
	// UpdatedRows is the count of updated rows.
	UpdatedRows int
	// UpdatedColumns is the count of updated columns.
	UpdatedColumns int
	// UpdatedCells is the count of updated cells.
	UpdatedCells int
}

// extractUpdateMeta tolerantly extracts update counts and ranges from either
// the top-level object or a nested "updates" object.
func extractUpdateMeta(data json.RawMessage) updateMeta {
	raw := unwrapToolData(data)
	if len(raw) == 0 {
		return updateMeta{}
	}
	var payload struct {
		SpreadsheetID  string `json:"spreadsheetId"`
		SpreadsheetID2 string `json:"spreadsheet_id"`
		TableRange     string `json:"tableRange"`
		UpdatedRange   string `json:"updatedRange"`
		UpdatedRows    int    `json:"updatedRows"`
		UpdatedColumns int    `json:"updatedColumns"`
		UpdatedCells   int    `json:"updatedCells"`
		Updates        *struct {
			SpreadsheetID  string `json:"spreadsheetId"`
			UpdatedRange   string `json:"updatedRange"`
			UpdatedRows    int    `json:"updatedRows"`
			UpdatedColumns int    `json:"updatedColumns"`
			UpdatedCells   int    `json:"updatedCells"`
		} `json:"updates"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return updateMeta{}
	}
	meta := updateMeta{
		SpreadsheetID:  firstNonEmpty(payload.SpreadsheetID, payload.SpreadsheetID2),
		TableRange:     payload.TableRange,
		UpdatedRange:   payload.UpdatedRange,
		UpdatedRows:    payload.UpdatedRows,
		UpdatedColumns: payload.UpdatedColumns,
		UpdatedCells:   payload.UpdatedCells,
	}
	if payload.Updates != nil {
		meta.SpreadsheetID = firstNonEmpty(meta.SpreadsheetID, payload.Updates.SpreadsheetID)
		meta.UpdatedRange = firstNonEmpty(meta.UpdatedRange, payload.Updates.UpdatedRange)
		if meta.UpdatedRows == 0 {
			meta.UpdatedRows = payload.Updates.UpdatedRows
		}
		if meta.UpdatedColumns == 0 {
			meta.UpdatedColumns = payload.Updates.UpdatedColumns
		}
		if meta.UpdatedCells == 0 {
			meta.UpdatedCells = payload.Updates.UpdatedCells
		}
	}
	return meta
}

// createdSpreadsheet holds normalized fields extracted from CreateSpreadsheet.
type createdSpreadsheet struct {
	// SpreadsheetID is the created spreadsheet identifier.
	SpreadsheetID string
	// SpreadsheetURL is the created spreadsheet URL.
	SpreadsheetURL string
	// Title is the created spreadsheet title.
	Title string
	// SheetName is the title of the first worksheet returned in sheets[0].
	SheetName string
}

// extractCreatedSpreadsheet tolerantly extracts spreadsheet metadata from a
// GOOGLESHEETS_CREATE_GOOGLE_SHEET1 response.
func extractCreatedSpreadsheet(data json.RawMessage) createdSpreadsheet {
	raw := unwrapToolData(data)
	if len(raw) == 0 {
		return createdSpreadsheet{}
	}
	var payload struct {
		SpreadsheetID   string `json:"spreadsheetId"`
		SpreadsheetID2  string `json:"spreadsheet_id"`
		SpreadsheetURL  string `json:"spreadsheetUrl"`
		SpreadsheetURL2 string `json:"spreadsheet_url"`
		Title           string `json:"title"`
		Properties      *struct {
			Title string `json:"title"`
		} `json:"properties"`
		Sheets []struct {
			Properties struct {
				Title string `json:"title"`
			} `json:"properties"`
		} `json:"sheets"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return createdSpreadsheet{}
	}
	out := createdSpreadsheet{
		SpreadsheetID:  firstNonEmpty(payload.SpreadsheetID, payload.SpreadsheetID2),
		SpreadsheetURL: firstNonEmpty(payload.SpreadsheetURL, payload.SpreadsheetURL2),
		Title:          payload.Title,
	}
	if payload.Properties != nil {
		out.Title = firstNonEmpty(out.Title, payload.Properties.Title)
	}
	if len(payload.Sheets) > 0 {
		out.SheetName = strings.TrimSpace(payload.Sheets[0].Properties.Title)
	}
	return out
}

// quoteSheetName wraps a worksheet title in single quotes for A1 notation,
// escaping embedded single quotes by doubling them.
func quoteSheetName(name string) string {
	return "'" + strings.ReplaceAll(name, "'", "''") + "'"
}

// asString returns v as a string when its concrete type is string.
func asString(v any) (string, bool) {
	s, ok := v.(string)
	return s, ok
}

// firstNonEmpty returns the first non-blank string in values.
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
