package sheets

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Google Sheets toolkit.
const (
	// SlugAddSheet is the Composio tool slug for Add Sheet to Existing Spreadsheet.
	SlugAddSheet = "GOOGLESHEETS_ADD_SHEET"
	// SlugAggregateColumnData is the Composio tool slug for Aggregate Column Data.
	SlugAggregateColumnData = "GOOGLESHEETS_AGGREGATE_COLUMN_DATA"
	// SlugAppendDimension is the Composio tool slug for Append Dimension.
	SlugAppendDimension = "GOOGLESHEETS_APPEND_DIMENSION"
	// SlugAppendValues is the Composio tool slug for Append Values to Spreadsheet.
	SlugAppendValues = "GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND"
	// SlugAutoResizeDimensions is the Composio tool slug for Auto-Resize Rows or Columns.
	SlugAutoResizeDimensions = "GOOGLESHEETS_AUTO_RESIZE_DIMENSIONS"
	// SlugBatchClearValues is the Composio tool slug for Batch Clear Spreadsheet Values.
	SlugBatchClearValues = "GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_CLEAR"
	// SlugBatchClearValuesByDataFilter is the Composio tool slug for Batch Clear Values By Data Filter.
	SlugBatchClearValuesByDataFilter = "GOOGLESHEETS_BATCH_CLEAR_VALUES_BY_DATA_FILTER"
	// SlugBatchGet is the Composio tool slug for Batch get spreadsheet.
	SlugBatchGet = "GOOGLESHEETS_BATCH_GET"
	// SlugBatchGetValuesByDataFilter is the Composio tool slug for Batch Get Spreadsheet Values by Data Filter.
	SlugBatchGetValuesByDataFilter = "GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_GET_BY_DATA_FILTER"
	// SlugBatchUpdate is the Composio tool slug for Batch update spreadsheet (Deprecated).
	SlugBatchUpdate = "GOOGLESHEETS_BATCH_UPDATE"
	// SlugBatchUpdateValuesByDataFilter is the Composio tool slug for Batch Update Values by Data Filter.
	SlugBatchUpdateValuesByDataFilter = "GOOGLESHEETS_BATCH_UPDATE_VALUES_BY_DATA_FILTER"
	// SlugClearBasicFilter is the Composio tool slug for Clear Basic Filter.
	SlugClearBasicFilter = "GOOGLESHEETS_CLEAR_BASIC_FILTER"
	// SlugClearValues is the Composio tool slug for Clear spreadsheet values.
	SlugClearValues = "GOOGLESHEETS_CLEAR_VALUES"
	// SlugCopySheetTo is the Composio tool slug for Copy Sheet to Another Spreadsheet.
	SlugCopySheetTo = "GOOGLESHEETS_SPREADSHEETS_SHEETS_COPY_TO"
	// SlugCreateChart is the Composio tool slug for Create Chart in Google Sheets.
	SlugCreateChart = "GOOGLESHEETS_CREATE_CHART"
	// SlugCreateColumn is the Composio tool slug for Create spreadsheet column.
	SlugCreateColumn = "GOOGLESHEETS_CREATE_SPREADSHEET_COLUMN"
	// SlugCreateRow is the Composio tool slug for Create spreadsheet row.
	SlugCreateRow = "GOOGLESHEETS_CREATE_SPREADSHEET_ROW"
	// SlugCreateSpreadsheet is the Composio tool slug for Create a Google Sheet.
	SlugCreateSpreadsheet = "GOOGLESHEETS_CREATE_GOOGLE_SHEET1"
	// SlugDeleteChart is the Composio tool slug for Delete Chart from Google Sheets.
	SlugDeleteChart = "GOOGLESHEETS_DELETE_CHART"
	// SlugDeleteDimension is the Composio tool slug for Delete Dimension (Rows/Columns).
	SlugDeleteDimension = "GOOGLESHEETS_DELETE_DIMENSION"
	// SlugDeleteSheet is the Composio tool slug for Delete Sheet.
	SlugDeleteSheet = "GOOGLESHEETS_DELETE_SHEET"
	// SlugExecuteSQL is the Composio tool slug for Execute SQL on Spreadsheet.
	SlugExecuteSQL = "GOOGLESHEETS_EXECUTE_SQL"
	// SlugExportDriveFile is the Composio tool slug for Export Drive Spreadsheet.
	SlugExportDriveFile = "GOOGLESHEETS_EXPORT_DRIVE_FILE"
	// SlugExportSheetAsPDF is the Composio tool slug for Export Sheet as PDF.
	SlugExportSheetAsPDF = "GOOGLESHEETS_EXPORT_SHEET_AS_PDF"
	// SlugFindReplace is the Composio tool slug for Find and Replace in Spreadsheet.
	SlugFindReplace = "GOOGLESHEETS_FIND_REPLACE"
	// SlugFindWorksheetByTitle is the Composio tool slug for Find worksheet by title (Deprecated).
	SlugFindWorksheetByTitle = "GOOGLESHEETS_FIND_WORKSHEET_BY_TITLE"
	// SlugFormatCell is the Composio tool slug for Format cell.
	SlugFormatCell = "GOOGLESHEETS_FORMAT_CELL"
	// SlugGetBatchValues is the Composio tool slug for Batch Get Spreadsheet Values (Deprecated).
	SlugGetBatchValues = "GOOGLESHEETS_GET_BATCH_VALUES"
	// SlugGetConditionalFormatRules is the Composio tool slug for Get conditional format rules.
	SlugGetConditionalFormatRules = "GOOGLESHEETS_GET_CONDITIONAL_FORMAT_RULES"
	// SlugGetDataValidationRules is the Composio tool slug for Get Data Validation Rules.
	SlugGetDataValidationRules = "GOOGLESHEETS_GET_DATA_VALIDATION_RULES"
	// SlugGetDriveFileMetadata is the Composio tool slug for Get Drive File Metadata.
	SlugGetDriveFileMetadata = "GOOGLESHEETS_GET_DRIVE_FILE_METADATA"
	// SlugGetSheetNames is the Composio tool slug for Get sheet names.
	SlugGetSheetNames = "GOOGLESHEETS_GET_SHEET_NAMES"
	// SlugGetSpreadsheetByDataFilter is the Composio tool slug for Get Spreadsheet by Data Filter.
	SlugGetSpreadsheetByDataFilter = "GOOGLESHEETS_GET_SPREADSHEET_BY_DATA_FILTER"
	// SlugGetSpreadsheetInfo is the Composio tool slug for Get spreadsheet info.
	SlugGetSpreadsheetInfo = "GOOGLESHEETS_GET_SPREADSHEET_INFO"
	// SlugGetTableSchema is the Composio tool slug for Get Table Schema.
	SlugGetTableSchema = "GOOGLESHEETS_GET_TABLE_SCHEMA"
	// SlugGetValues is the Composio tool slug for Get spreadsheet values.
	SlugGetValues = "GOOGLESHEETS_VALUES_GET"
	// SlugInsertDimension is the Composio tool slug for Insert Dimension in Google Sheet.
	SlugInsertDimension = "GOOGLESHEETS_INSERT_DIMENSION"
	// SlugListCharts is the Composio tool slug for List Charts in Google Sheets.
	SlugListCharts = "GOOGLESHEETS_LIST_CHARTS"
	// SlugListDriveChanges is the Composio tool slug for List Drive Changes.
	SlugListDriveChanges = "GOOGLESHEETS_LIST_DRIVE_CHANGES"
	// SlugListTables is the Composio tool slug for List Tables in Spreadsheet.
	SlugListTables = "GOOGLESHEETS_LIST_TABLES"
	// SlugLookupRow is the Composio tool slug for Look up spreadsheet row.
	SlugLookupRow = "GOOGLESHEETS_LOOKUP_SPREADSHEET_ROW"
	// SlugMoveChart is the Composio tool slug for Move or Resize Chart in Google Sheets.
	SlugMoveChart = "GOOGLESHEETS_MOVE_CHART"
	// SlugMoveSpreadsheetToFolder is the Composio tool slug for Move Spreadsheet to Folder.
	SlugMoveSpreadsheetToFolder = "GOOGLESHEETS_MOVE_SPREADSHEET_TO_FOLDER"
	// SlugMutateConditionalFormatRules is the Composio tool slug for Mutate conditional format rules.
	SlugMutateConditionalFormatRules = "GOOGLESHEETS_MUTATE_CONDITIONAL_FORMAT_RULES"
	// SlugQueryTable is the Composio tool slug for Query Spreadsheet Table.
	SlugQueryTable = "GOOGLESHEETS_QUERY_TABLE"
	// SlugSearchDeveloperMetadata is the Composio tool slug for Search Developer Metadata.
	SlugSearchDeveloperMetadata = "GOOGLESHEETS_SEARCH_DEVELOPER_METADATA"
	// SlugSearchSpreadsheets is the Composio tool slug for Search Spreadsheets.
	SlugSearchSpreadsheets = "GOOGLESHEETS_SEARCH_SPREADSHEETS"
	// SlugSetBasicFilter is the Composio tool slug for Set Basic Filter.
	SlugSetBasicFilter = "GOOGLESHEETS_SET_BASIC_FILTER"
	// SlugSetDataValidationRule is the Composio tool slug for Set Data Validation Rule.
	SlugSetDataValidationRule = "GOOGLESHEETS_SET_DATA_VALIDATION_RULE"
	// SlugSheetFromJSON is the Composio tool slug for Create sheet from JSON.
	SlugSheetFromJSON = "GOOGLESHEETS_SHEET_FROM_JSON"
	// SlugSortRange is the Composio tool slug for Sort Range.
	SlugSortRange = "GOOGLESHEETS_SORT_RANGE"
	// SlugUpdateChart is the Composio tool slug for Update Chart in Google Sheets.
	SlugUpdateChart = "GOOGLESHEETS_UPDATE_CHART"
	// SlugUpdateDimensionProperties is the Composio tool slug for Update Dimension Properties (Hide/Unhide & Resize).
	SlugUpdateDimensionProperties = "GOOGLESHEETS_UPDATE_DIMENSION_PROPERTIES"
	// SlugUpdateSheetProperties is the Composio tool slug for Update Sheet Properties.
	SlugUpdateSheetProperties = "GOOGLESHEETS_UPDATE_SHEET_PROPERTIES"
	// SlugUpdateSpreadsheetProperties is the Composio tool slug for Update Spreadsheet Properties.
	SlugUpdateSpreadsheetProperties = "GOOGLESHEETS_UPDATE_SPREADSHEET_PROPERTIES"
	// SlugUpdateValues is the Composio tool slug for Update spreadsheet values.
	SlugUpdateValues = "GOOGLESHEETS_VALUES_UPDATE"
	// SlugUpdateValuesBatch is the Composio tool slug for Batch update spreadsheet values.
	SlugUpdateValuesBatch = "GOOGLESHEETS_UPDATE_VALUES_BATCH"
	// SlugUpsertRows is the Composio tool slug for Upsert Rows (Smart Update/Insert).
	SlugUpsertRows = "GOOGLESHEETS_UPSERT_ROWS"
)

// AddSheetParams holds input parameters for [Client.AddSheet] (GOOGLESHEETS_ADD_SHEET).
type AddSheetParams struct {
	// Title: The name for the new sheet tab.
	Title string `json:"title,omitzero"`
	// Properties: Advanced GRID sheet properties such as dimensions, tab color, position, visibility, and text direction.
	Properties json.RawMessage `json:"properties,omitzero"`
	// ForceUnique: When True (default), automatically ensures the sheet name is unique by appending a numeric suffix (e.g., '_2', '_3') if the requested...
	ForceUnique *bool `json:"force_unique,omitzero"`
	// SpreadsheetID: REQUIRED. Cannot be empty. The ID of the target spreadsheet where the new sheet will be added. This is the long alphanumeric string in...
	SpreadsheetID string `json:"spreadsheet_id"`
}

// AddSheet executes GOOGLESHEETS_ADD_SHEET (Add Sheet to Existing Spreadsheet).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddSheet(ctx context.Context, in AddSheetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugAddSheet, in)
}

// AggregateColumnDataParams holds input parameters for [Client.AggregateColumnData] (GOOGLESHEETS_AGGREGATE_COLUMN_DATA).
type AggregateColumnDataParams struct {
	// Operation: The mathematical operation to perform on the target column values.
	Operation string `json:"operation"`
	// SheetName: The name of the specific sheet within the spreadsheet.
	SheetName string `json:"sheet_name"`
	// SearchValue: The exact value to search for in the search column.
	SearchValue string `json:"search_value,omitzero"`
	// SearchColumn: The column to search in for filtering rows.
	SearchColumn string `json:"search_column,omitzero"`
	// TargetColumn: The column to aggregate data from.
	TargetColumn string `json:"target_column"`
	// CaseSensitive: Whether the search should be case-sensitive.
	CaseSensitive *bool `json:"case_sensitive,omitzero"`
	// HasHeaderRow: Whether the first row contains column headers.
	HasHeaderRow *bool `json:"has_header_row,omitzero"`
	// SpreadsheetID: The unique identifier of the Google Sheets spreadsheet.
	SpreadsheetID string `json:"spreadsheet_id"`
	// PercentageTotal: For percentage operation, the total value to calculate percentage against.
	PercentageTotal *float64 `json:"percentage_total,omitzero"`
	// AdditionalFilters: Extra column=value conditions applied with AND logic on top of search_column/search_value.
	AdditionalFilters []json.RawMessage `json:"additional_filters,omitzero"`
}

// AggregateColumnData executes GOOGLESHEETS_AGGREGATE_COLUMN_DATA (Aggregate Column Data).
func (c *Client) AggregateColumnData(ctx context.Context, in AggregateColumnDataParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Operation) == "" {
		return ToolResult{}, nil, errors.New("sheets: operation is required")
	}
	if strings.TrimSpace(in.SheetName) == "" {
		return ToolResult{}, nil, errors.New("sheets: sheet_name is required")
	}
	if strings.TrimSpace(in.TargetColumn) == "" {
		return ToolResult{}, nil, errors.New("sheets: target_column is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugAggregateColumnData, in)
}

// AppendDimensionParams holds input parameters for [Client.AppendDimension] (GOOGLESHEETS_APPEND_DIMENSION).
type AppendDimensionParams struct {
	// Length: The number of rows or columns to append.
	Length int64 `json:"length"`
	// SheetID: The numeric ID of the sheet (not the sheet name).
	SheetID int64 `json:"sheet_id"`
	// Dimension: Specifies whether to append rows or columns.
	Dimension string `json:"dimension"`
	// SpreadsheetID: The ID of the spreadsheet.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ResponseRanges: Limits the ranges of the spreadsheet to include in the response.
	ResponseRanges []json.RawMessage `json:"response_ranges,omitzero"`
	// ResponseIncludeGridData: True if grid data should be included in the response (if includeSpreadsheetInResponse is true).
	ResponseIncludeGridData *bool `json:"response_include_grid_data,omitzero"`
	// IncludeSpreadsheetInResponse: True if the updated spreadsheet should be included in the response.
	IncludeSpreadsheetInResponse *bool `json:"include_spreadsheet_in_response,omitzero"`
}

// AppendDimension executes GOOGLESHEETS_APPEND_DIMENSION (Append Dimension).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AppendDimension(ctx context.Context, in AppendDimensionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Dimension) == "" {
		return ToolResult{}, nil, errors.New("sheets: dimension is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugAppendDimension, in)
}

// AppendValuesParams holds input parameters for [Client.AppendValues] (GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND).
type AppendValuesParams struct {
	// Range: A1 notation range used to locate a logical table.
	Range string `json:"range"`
	// Values: 2D array of values to append.
	Values []json.RawMessage `json:"values"`
	// SpreadsheetID: The spreadsheet ID (typically 44 characters containing letters, numbers, hyphens, and underscores).
	SpreadsheetID string `json:"spreadsheetId"`
	// MajorDimension: How to interpret the 2D values array.
	MajorDimension string `json:"majorDimension,omitzero"`
	// InsertDataOption: How the input data should be inserted.
	InsertDataOption string `json:"insertDataOption,omitzero"`
	// ValueInputOption: How the input data should be interpreted.
	ValueInputOption string `json:"valueInputOption"`
	// IncludeValuesInResponse: Determines if the update response should include the values of the cells that were appended.
	IncludeValuesInResponse *bool `json:"includeValuesInResponse,omitzero"`
	// ResponseValueRenderOption: Determines how values in the response should be rendered.
	ResponseValueRenderOption string `json:"responseValueRenderOption,omitzero"`
	// ResponseDateTimeRenderOption: Determines how dates, times, and durations in the response should be rendered.
	ResponseDateTimeRenderOption string `json:"responseDateTimeRenderOption,omitzero"`
}

// AppendValues executes GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND (Append Values to Spreadsheet).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AppendValues(ctx context.Context, in AppendValuesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Range) == "" {
		return ToolResult{}, nil, errors.New("sheets: range is required")
	}
	if in.Values == nil {
		return ToolResult{}, nil, errors.New("sheets: values is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheetId is required")
	}
	if strings.TrimSpace(in.ValueInputOption) == "" {
		return ToolResult{}, nil, errors.New("sheets: valueInputOption is required")
	}
	return c.execute(ctx, SlugAppendValues, in)
}

// AutoResizeDimensionsParams holds input parameters for [Client.AutoResizeDimensions] (GOOGLESHEETS_AUTO_RESIZE_DIMENSIONS).
type AutoResizeDimensionsParams struct {
	// SheetID: The numeric ID of the sheet to resize.
	SheetID *int64 `json:"sheet_id,omitzero"`
	// Dimension: The dimension to auto-resize.
	Dimension string `json:"dimension"`
	// EndIndex: The zero-based end index of the dimension range to resize (exclusive).
	EndIndex int64 `json:"end_index"`
	// SheetName: The name of the sheet to resize.
	SheetName string `json:"sheet_name,omitzero"`
	// StartIndex: The zero-based start index of the dimension range to resize (inclusive).
	StartIndex int64 `json:"start_index"`
	// SpreadsheetID: The ID of the spreadsheet containing the sheet to resize.
	SpreadsheetID string `json:"spreadsheet_id"`
}

// AutoResizeDimensions executes GOOGLESHEETS_AUTO_RESIZE_DIMENSIONS (Auto-Resize Rows or Columns).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AutoResizeDimensions(ctx context.Context, in AutoResizeDimensionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Dimension) == "" {
		return ToolResult{}, nil, errors.New("sheets: dimension is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugAutoResizeDimensions, in)
}

// BatchClearValuesParams holds input parameters for [Client.BatchClearValues] (GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_CLEAR).
type BatchClearValuesParams struct {
	// Ranges: The ranges to clear, in A1 notation (e.g., 'Sheet1!A1:B2') or R1C1 notation.
	Ranges []json.RawMessage `json:"ranges"`
	// SpreadsheetID: The ID of the spreadsheet to update.
	SpreadsheetID string `json:"spreadsheet_id"`
}

// BatchClearValues executes GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_CLEAR (Batch Clear Spreadsheet Values).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) BatchClearValues(ctx context.Context, in BatchClearValuesParams) (ToolResult, *composio.Response, error) {
	if len(in.Ranges) == 0 {
		return ToolResult{}, nil, errors.New("sheets: ranges is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugBatchClearValues, in)
}

// BatchClearValuesByDataFilterParams holds input parameters for [Client.BatchClearValuesByDataFilter] (GOOGLESHEETS_BATCH_CLEAR_VALUES_BY_DATA_FILTER).
type BatchClearValuesByDataFilterParams struct {
	// DataFilters: The DataFilters used to determine which ranges to clear.
	DataFilters []json.RawMessage `json:"dataFilters"`
	// SpreadsheetID: The ID of the spreadsheet to update.
	SpreadsheetID string `json:"spreadsheetId"`
}

// BatchClearValuesByDataFilter executes GOOGLESHEETS_BATCH_CLEAR_VALUES_BY_DATA_FILTER (Batch Clear Values By Data Filter).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) BatchClearValuesByDataFilter(ctx context.Context, in BatchClearValuesByDataFilterParams) (ToolResult, *composio.Response, error) {
	if len(in.DataFilters) == 0 {
		return ToolResult{}, nil, errors.New("sheets: dataFilters is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheetId is required")
	}
	return c.execute(ctx, SlugBatchClearValuesByDataFilter, in)
}

// BatchGetParams holds input parameters for [Client.BatchGet] (GOOGLESHEETS_BATCH_GET).
type BatchGetParams struct {
	// Ranges: A list of cell ranges in A1 notation from which to retrieve data.
	Ranges []json.RawMessage `json:"ranges,omitzero"`
	// MajorDimension: The major dimension for organizing data in results.
	MajorDimension string `json:"majorDimension,omitzero"`
	// SpreadsheetID: The unique identifier of the Google Spreadsheet from which data will be retrieved.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ValueRenderOption: How values should be rendered in the output.
	ValueRenderOption string `json:"valueRenderOption,omitzero"`
	// DateTimeRenderOption: How dates and times should be rendered in the output.
	DateTimeRenderOption string `json:"dateTimeRenderOption,omitzero"`
	// EmptyStringsFiltered: Indicates whether empty strings were filtered from the response.
	EmptyStringsFiltered *bool `json:"empty_strings_filtered,omitzero"`
}

// BatchGet executes GOOGLESHEETS_BATCH_GET (Batch get spreadsheet).
func (c *Client) BatchGet(ctx context.Context, in BatchGetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugBatchGet, in)
}

// BatchGetValuesByDataFilterParams holds input parameters for [Client.BatchGetValuesByDataFilter] (GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_GET_BY_DATA_FILTER).
type BatchGetValuesByDataFilterParams struct {
	// DataFilters: Required. An array of data filter objects used to match ranges of values to retrieve. Each filter can specify either 'a1Range' (e.g.,...
	DataFilters []json.RawMessage `json:"dataFilters"`
	// SpreadsheetID: The ID of the spreadsheet to retrieve data from.
	SpreadsheetID string `json:"spreadsheetId"`
	// MajorDimension: The major dimension that results should use.
	MajorDimension string `json:"majorDimension,omitzero"`
	// ValueRenderOption: How values should be represented in the output.
	ValueRenderOption string `json:"valueRenderOption,omitzero"`
	// DateTimeRenderOption: How dates, times, and durations should be represented in the output.
	DateTimeRenderOption string `json:"dateTimeRenderOption,omitzero"`
}

// BatchGetValuesByDataFilter executes GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_GET_BY_DATA_FILTER (Batch Get Spreadsheet Values by Data Filter).
func (c *Client) BatchGetValuesByDataFilter(ctx context.Context, in BatchGetValuesByDataFilterParams) (ToolResult, *composio.Response, error) {
	if len(in.DataFilters) == 0 {
		return ToolResult{}, nil, errors.New("sheets: dataFilters is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheetId is required")
	}
	return c.execute(ctx, SlugBatchGetValuesByDataFilter, in)
}

// BatchUpdateParams holds input parameters for [Client.BatchUpdate] (GOOGLESHEETS_BATCH_UPDATE).
type BatchUpdateParams struct {
	// Values: A 2D array of cell values where each inner array represents a row.
	Values []json.RawMessage `json:"values"`
	// SheetName: The name of the specific sheet (tab) within the spreadsheet to update (required, separate from cell reference).
	SheetName string `json:"sheet_name"`
	// SpreadsheetID: The unique identifier of the Google Sheets spreadsheet to be updated.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ValueInputOption: How input data should be interpreted.
	ValueInputOption string `json:"value_input_option,omitzero"`
	// FirstCellLocation: The starting cell for the update range, specified as a single cell in A1 notation WITHOUT sheet prefix (e.g., 'A1', 'B2', 'AA931').
	FirstCellLocation string `json:"first_cell_location,omitzero"`
	// IncludeValuesInResponse: If set to True, the response will include the updated values in the 'spreadsheet.responses[].updatedData' field.
	IncludeValuesInResponse *bool `json:"include_values_in_response,omitzero"`
}

// BatchUpdate executes GOOGLESHEETS_BATCH_UPDATE (Batch update spreadsheet (Deprecated)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) BatchUpdate(ctx context.Context, in BatchUpdateParams) (ToolResult, *composio.Response, error) {
	if len(in.Values) == 0 {
		return ToolResult{}, nil, errors.New("sheets: values is required")
	}
	if strings.TrimSpace(in.SheetName) == "" {
		return ToolResult{}, nil, errors.New("sheets: sheet_name is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugBatchUpdate, in)
}

// BatchUpdateValuesByDataFilterParams holds input parameters for [Client.BatchUpdateValuesByDataFilter] (GOOGLESHEETS_BATCH_UPDATE_VALUES_BY_DATA_FILTER).
type BatchUpdateValuesByDataFilterParams struct {
	// Data: The new values to apply to the spreadsheet.
	Data []json.RawMessage `json:"data"`
	// SpreadsheetID: The ID of the spreadsheet to update.
	SpreadsheetID string `json:"spreadsheetId"`
	// ValueInputOption: How the input data should be interpreted.
	ValueInputOption string `json:"valueInputOption"`
	// IncludeValuesInResponse: Determines if the update response should include the values of the cells that were updated.
	IncludeValuesInResponse *bool `json:"includeValuesInResponse,omitzero"`
	// ResponseValueRenderOption: Determines how values in the response should be rendered.
	ResponseValueRenderOption string `json:"responseValueRenderOption,omitzero"`
	// ResponseDateTimeRenderOption: Determines how dates, times, and durations in the response should be rendered.
	ResponseDateTimeRenderOption string `json:"responseDateTimeRenderOption,omitzero"`
}

// BatchUpdateValuesByDataFilter executes GOOGLESHEETS_BATCH_UPDATE_VALUES_BY_DATA_FILTER (Batch Update Values by Data Filter).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) BatchUpdateValuesByDataFilter(ctx context.Context, in BatchUpdateValuesByDataFilterParams) (ToolResult, *composio.Response, error) {
	if len(in.Data) == 0 {
		return ToolResult{}, nil, errors.New("sheets: data is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheetId is required")
	}
	if strings.TrimSpace(in.ValueInputOption) == "" {
		return ToolResult{}, nil, errors.New("sheets: valueInputOption is required")
	}
	return c.execute(ctx, SlugBatchUpdateValuesByDataFilter, in)
}

// ClearBasicFilterParams holds input parameters for [Client.ClearBasicFilter] (GOOGLESHEETS_CLEAR_BASIC_FILTER).
type ClearBasicFilterParams struct {
	// SheetID: The ID of the sheet on which the basic filter should be cleared.
	SheetID int64 `json:"sheet_id"`
	// SpreadsheetID: The ID of the spreadsheet.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ResponseRanges: Limits the ranges included in the response spreadsheet.
	ResponseRanges []json.RawMessage `json:"response_ranges,omitzero"`
	// ResponseIncludeGridData: True if grid data should be returned in the response.
	ResponseIncludeGridData *bool `json:"response_include_grid_data,omitzero"`
	// IncludeSpreadsheetInResponse: Determines if the update response should include the spreadsheet resource.
	IncludeSpreadsheetInResponse *bool `json:"include_spreadsheet_in_response,omitzero"`
}

// ClearBasicFilter executes GOOGLESHEETS_CLEAR_BASIC_FILTER (Clear Basic Filter).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ClearBasicFilter(ctx context.Context, in ClearBasicFilterParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugClearBasicFilter, in)
}

// ClearValuesParams holds input parameters for [Client.ClearValues] (GOOGLESHEETS_CLEAR_VALUES).
type ClearValuesParams struct {
	// Range: The A1 notation of the range to clear values from (e.g., 'Sheet1!A1:B2', 'MySheet!C:C', or 'A1:D5').
	Range string `json:"range"`
	// SpreadsheetID: The unique identifier of the Google Spreadsheet from which to clear values.
	SpreadsheetID string `json:"spreadsheet_id"`
}

// ClearValues executes GOOGLESHEETS_CLEAR_VALUES (Clear spreadsheet values).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ClearValues(ctx context.Context, in ClearValuesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Range) == "" {
		return ToolResult{}, nil, errors.New("sheets: range is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugClearValues, in)
}

// CopySheetToParams holds input parameters for [Client.CopySheetTo] (GOOGLESHEETS_SPREADSHEETS_SHEETS_COPY_TO).
type CopySheetToParams struct {
	// SheetID: The ID of the sheet to copy.
	SheetID int64 `json:"sheet_id"`
	// SpreadsheetID: The ID of the spreadsheet containing the sheet to copy.
	SpreadsheetID string `json:"spreadsheet_id"`
	// DestinationSpreadsheetID: The ID of the spreadsheet to copy the sheet to.
	DestinationSpreadsheetID string `json:"destination_spreadsheet_id"`
}

// CopySheetTo executes GOOGLESHEETS_SPREADSHEETS_SHEETS_COPY_TO (Copy Sheet to Another Spreadsheet).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CopySheetTo(ctx context.Context, in CopySheetToParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	if strings.TrimSpace(in.DestinationSpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: destination_spreadsheet_id is required")
	}
	return c.execute(ctx, SlugCopySheetTo, in)
}

// CreateChartParams holds input parameters for [Client.CreateChart] (GOOGLESHEETS_CREATE_CHART).
type CreateChartParams struct {
	// Title: Optional title for the chart.
	Title string `json:"title,omitzero"`
	// SheetID: The numeric sheetId (not the sheet name/title) of the worksheet where the chart will be created.
	SheetID int64 `json:"sheet_id"`
	// Subtitle: Optional subtitle for the chart.
	Subtitle string `json:"subtitle,omitzero"`
	// ChartSpec: Optional full ChartSpec object to send to the Google Sheets API.
	ChartSpec json.RawMessage `json:"chart_spec,omitzero"`
	// ChartType: Type of chart to create.
	ChartType string `json:"chart_type"`
	// DataRange: A single contiguous range of data for the chart in A1 notation (e.g., 'A1:C10' or 'Sheet1!B2:D20').
	DataRange string `json:"data_range"`
	// XAxisTitle: Optional title for the X-axis.
	XAxisTitle string `json:"x_axis_title,omitzero"`
	// YAxisTitle: Optional title for the Y-axis.
	YAxisTitle string `json:"y_axis_title,omitzero"`
	// BackgroundRed: Red component of chart background color (0.0-1.0).
	BackgroundRed *float64 `json:"background_red,omitzero"`
	// SpreadsheetID: The unique identifier of the Google Sheets spreadsheet where the chart will be created.
	SpreadsheetID string `json:"spreadsheet_id"`
	// BackgroundBlue: Blue component of chart background color (0.0-1.0).
	BackgroundBlue *float64 `json:"background_blue,omitzero"`
	// LegendPosition: Position of the chart legend.
	LegendPosition string `json:"legend_position,omitzero"`
	// BackgroundGreen: Green component of chart background color (0.0-1.0).
	BackgroundGreen *float64 `json:"background_green,omitzero"`
}

// CreateChart executes GOOGLESHEETS_CREATE_CHART (Create Chart in Google Sheets).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateChart(ctx context.Context, in CreateChartParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChartType) == "" {
		return ToolResult{}, nil, errors.New("sheets: chart_type is required")
	}
	if strings.TrimSpace(in.DataRange) == "" {
		return ToolResult{}, nil, errors.New("sheets: data_range is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugCreateChart, in)
}

// CreateColumnParams holds input parameters for [Client.CreateColumn] (GOOGLESHEETS_CREATE_SPREADSHEET_COLUMN).
type CreateColumnParams struct {
	// SheetID: The numeric identifier of the specific sheet (tab) within the spreadsheet.
	SheetID *int64 `json:"sheet_id,omitzero"`
	// SheetName: The name (title) of the sheet/tab where the column will be added.
	SheetName string `json:"sheet_name,omitzero"`
	// InsertIndex: The 0-based index at which the new column will be inserted.
	InsertIndex *int64 `json:"insert_index,omitzero"`
	// SpreadsheetID: The unique identifier of the Google Spreadsheet where the column will be created.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ResponseRanges: Limits the ranges of the spreadsheet to include in the response.
	ResponseRanges []json.RawMessage `json:"response_ranges,omitzero"`
	// InheritFromBefore: If true, the new column inherits properties (e.g., formatting, width) from the column immediately to its left (the preceding column).
	InheritFromBefore *bool `json:"inherit_from_before,omitzero"`
	// ResponseIncludeGridData: If true, grid data will be included in the response (only used if includeSpreadsheetInResponse is true).
	ResponseIncludeGridData *bool `json:"response_include_grid_data,omitzero"`
	// IncludeSpreadsheetInResponse: If true, the updated spreadsheet will be included in the response.
	IncludeSpreadsheetInResponse *bool `json:"include_spreadsheet_in_response,omitzero"`
}

// CreateColumn executes GOOGLESHEETS_CREATE_SPREADSHEET_COLUMN (Create spreadsheet column).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateColumn(ctx context.Context, in CreateColumnParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugCreateColumn, in)
}

// CreateRowParams holds input parameters for [Client.CreateRow] (GOOGLESHEETS_CREATE_SPREADSHEET_ROW).
type CreateRowParams struct {
	// SheetID: The numeric identifier of the sheet (tab) within the spreadsheet where the row will be inserted.
	SheetID *int64 `json:"sheet_id,omitzero"`
	// SheetName: The human-readable name of the sheet (tab) within the spreadsheet where the row will be inserted (e.g., 'Sheet1').
	SheetName string `json:"sheet_name,omitzero"`
	// InsertIndex: The 0-based index at which the new row should be inserted.
	InsertIndex *int64 `json:"insert_index,omitzero"`
	// SpreadsheetID: The unique identifier of the Google Spreadsheet.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ResponseRanges: Limits the ranges included in the response spreadsheet.
	ResponseRanges []json.RawMessage `json:"response_ranges,omitzero"`
	// InheritFromBefore: If True, the newly inserted row will inherit formatting and properties from the row immediately preceding its insertion point.
	InheritFromBefore *bool `json:"inherit_from_before,omitzero"`
	// ResponseIncludeGridData: If True, grid data will be included in the response spreadsheet.
	ResponseIncludeGridData *bool `json:"response_include_grid_data,omitzero"`
	// IncludeSpreadsheetInResponse: If True, the response will include the full updated Spreadsheet resource.
	IncludeSpreadsheetInResponse *bool `json:"include_spreadsheet_in_response,omitzero"`
}

// CreateRow executes GOOGLESHEETS_CREATE_SPREADSHEET_ROW (Create spreadsheet row).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateRow(ctx context.Context, in CreateRowParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugCreateRow, in)
}

// CreateSpreadsheetParams holds input parameters for [Client.CreateSpreadsheet] (GOOGLESHEETS_CREATE_GOOGLE_SHEET1).
type CreateSpreadsheetParams struct {
	// Title: The title for the new Google Sheet.
	Title string `json:"title,omitzero"`
	// FolderID: Google Drive folder ID where the spreadsheet should be created.
	FolderID string `json:"folder_id,omitzero"`
	// FolderName: Google Drive folder name where the spreadsheet should be created.
	FolderName string `json:"folder_name,omitzero"`
}

// CreateSpreadsheet executes GOOGLESHEETS_CREATE_GOOGLE_SHEET1 (Create a Google Sheet).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateSpreadsheet(ctx context.Context, in CreateSpreadsheetParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateSpreadsheet, in)
}

// DeleteChartParams holds input parameters for [Client.DeleteChart] (GOOGLESHEETS_DELETE_CHART).
type DeleteChartParams struct {
	// ChartID: The unique numeric identifier of the chart to delete (also known as objectId or chartId).
	ChartID int64 `json:"chart_id"`
	// SpreadsheetID: The unique identifier of the Google Sheets spreadsheet containing the chart to delete.
	SpreadsheetID string `json:"spreadsheet_id"`
}

// DeleteChart executes GOOGLESHEETS_DELETE_CHART (Delete Chart from Google Sheets).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteChart(ctx context.Context, in DeleteChartParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugDeleteChart, in)
}

// DeleteDimensionParams holds input parameters for [Client.DeleteDimension] (GOOGLESHEETS_DELETE_DIMENSION).
type DeleteDimensionParams struct {
	// SheetID: The unique numeric ID of the sheet (not the index/position).
	SheetID *int64 `json:"sheet_id,omitzero"`
	// Dimension: The dimension to delete (ROWS or COLUMNS).
	Dimension string `json:"dimension,omitzero"`
	// EndIndex: The zero-based end index of the range to delete, exclusive.
	EndIndex *int64 `json:"end_index,omitzero"`
	// SheetName: The name/title of the sheet from which to delete the dimension.
	SheetName string `json:"sheet_name,omitzero"`
	// StartIndex: The zero-based start index of the range to delete, inclusive.
	StartIndex *int64 `json:"start_index,omitzero"`
	// SpreadsheetID: The ID of the spreadsheet.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ResponseRanges: Limits the ranges of cells included in the response spreadsheet.
	ResponseRanges []json.RawMessage `json:"response_ranges,omitzero"`
	// DeleteDimensionRequest: The details for the delete dimension request object.
	DeleteDimensionRequest json.RawMessage `json:"delete_dimension_request,omitzero"`
	// ResponseIncludeGridData: True if grid data should be returned.
	ResponseIncludeGridData *bool `json:"response_include_grid_data,omitzero"`
	// IncludeSpreadsheetInResponse: Determines if the update response should include the spreadsheet resource.
	IncludeSpreadsheetInResponse *bool `json:"include_spreadsheet_in_response,omitzero"`
}

// DeleteDimension executes GOOGLESHEETS_DELETE_DIMENSION (Delete Dimension (Rows/Columns)).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteDimension(ctx context.Context, in DeleteDimensionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugDeleteDimension, in)
}

// DeleteSheetParams holds input parameters for [Client.DeleteSheet] (GOOGLESHEETS_DELETE_SHEET).
type DeleteSheetParams struct {
	// SheetID: The ID of the sheet to delete.
	SheetID int64 `json:"sheetId"`
	// SpreadsheetID: The ID of the spreadsheet from which to delete the sheet.
	SpreadsheetID string `json:"spreadsheetId"`
	// ResponseRanges: Limits which ranges are returned when includeSpreadsheetInResponse is true.
	ResponseRanges []json.RawMessage `json:"responseRanges,omitzero"`
	// ResponseIncludeGridData: True if grid data should be returned in the response spreadsheet.
	ResponseIncludeGridData *bool `json:"responseIncludeGridData,omitzero"`
	// IncludeSpreadsheetInResponse: Determines if the spreadsheet resource should be returned in the response.
	IncludeSpreadsheetInResponse *bool `json:"includeSpreadsheetInResponse,omitzero"`
}

// DeleteSheet executes GOOGLESHEETS_DELETE_SHEET (Delete Sheet).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteSheet(ctx context.Context, in DeleteSheetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheetId is required")
	}
	return c.execute(ctx, SlugDeleteSheet, in)
}

// ExecuteSQLParams holds input parameters for [Client.ExecuteSQL] (GOOGLESHEETS_EXECUTE_SQL).
type ExecuteSQLParams struct {
	// SQL: Complete SQL query to execute.
	SQL string `json:"sql"`
	// DryRun: Preview changes without applying them (for write operations).
	DryRun *bool `json:"dry_run,omitzero"`
	// DeleteMethod: For DELETE operations: 'clear' preserves row structure, 'remove_rows' shifts data up.
	DeleteMethod string `json:"delete_method,omitzero"`
	// SpreadsheetID: The unique alphanumeric ID of the Google Spreadsheet extracted from the URL.
	SpreadsheetID string `json:"spreadsheet_id"`
}

// ExecuteSQL executes GOOGLESHEETS_EXECUTE_SQL (Execute SQL on Spreadsheet).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) ExecuteSQL(ctx context.Context, in ExecuteSQLParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SQL) == "" {
		return ToolResult{}, nil, errors.New("sheets: sql is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugExecuteSQL, in)
}

// ExportDriveFileParams holds input parameters for [Client.ExportDriveFile] (GOOGLESHEETS_EXPORT_DRIVE_FILE).
type ExportDriveFileParams struct {
	// FileID: Opaque Drive file ID of a native Google Sheets spreadsheet, not its title or URL.
	FileID string `json:"file_id"`
	// MIMEType: Official Drive export MIME type for spreadsheets: XLSX, ODS, PDF, zipped HTML, CSV, or TSV.
	MIMEType string `json:"mime_type"`
}

// ExportDriveFile executes GOOGLESHEETS_EXPORT_DRIVE_FILE (Export Drive Spreadsheet).
func (c *Client) ExportDriveFile(ctx context.Context, in ExportDriveFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("sheets: file_id is required")
	}
	if strings.TrimSpace(in.MIMEType) == "" {
		return ToolResult{}, nil, errors.New("sheets: mime_type is required")
	}
	return c.execute(ctx, SlugExportDriveFile, in)
}

// ExportSheetAsPDFParams holds input parameters for [Client.ExportSheetAsPDF] (GOOGLESHEETS_EXPORT_SHEET_AS_PDF).
type ExportSheetAsPDFParams struct {
	// Portrait: Whether to use portrait orientation, mapped to portrait.
	Portrait *bool `json:"portrait,omitzero"`
	// SheetID: Numeric ID of the sheet tab to export (the gid in a Sheets URL), not the tab title or spreadsheet ID.
	SheetID int64 `json:"sheet_id"`
	// TopMargin: Top margin passed to the sample-backed top_margin control.
	TopMargin *float64 `json:"top_margin,omitzero"`
	// LeftMargin: Left margin passed to the sample-backed left_margin control.
	LeftMargin *float64 `json:"left_margin,omitzero"`
	// FitToWidth: Value for the sample-backed fitw PDF print control.
	FitToWidth *bool `json:"fit_to_width,omitzero"`
	// PrintTitles: Value for the sample-backed printtitle PDF print control.
	PrintTitles *bool `json:"print_titles,omitzero"`
	// RightMargin: Right margin passed to the sample-backed right_margin control.
	RightMargin *float64 `json:"right_margin,omitzero"`
	// BottomMargin: Bottom margin passed to the sample-backed bottom_margin control.
	BottomMargin *float64 `json:"bottom_margin,omitzero"`
	// EndRowIndex: Sample-backed r2 range control.
	EndRowIndex *int64 `json:"end_row_index,omitzero"`
	// ShowGridlines: Whether to show sheet gridlines in the PDF.
	ShowGridlines *bool `json:"show_gridlines,omitzero"`
	// SpreadsheetID: Google Sheets spreadsheet ID or original docs.google.com Sheets URL, not the spreadsheet title.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ShowSheetName: Whether to print the sheet name, mapped to sheetnames.
	ShowSheetName *bool `json:"show_sheet_name,omitzero"`
	// StartRowIndex: Sample-backed r1 range control.
	StartRowIndex *int64 `json:"start_row_index,omitzero"`
	// EndColumnIndex: Sample-backed c2 range control.
	EndColumnIndex *int64 `json:"end_column_index,omitzero"`
	// RepeatFrozenRows: Value for the sample-backed fzr PDF print control.
	RepeatFrozenRows *bool `json:"repeat_frozen_rows,omitzero"`
	// StartColumnIndex: Sample-backed c1 range control.
	StartColumnIndex *int64 `json:"start_column_index,omitzero"`
}

// ExportSheetAsPDF executes GOOGLESHEETS_EXPORT_SHEET_AS_PDF (Export Sheet as PDF).
func (c *Client) ExportSheetAsPDF(ctx context.Context, in ExportSheetAsPDFParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugExportSheetAsPDF, in)
}

// FindReplaceParams holds input parameters for [Client.FindReplace] (GOOGLESHEETS_FIND_REPLACE).
type FindReplaceParams struct {
	// Find: The text to find.
	Find string `json:"find"`
	// Range: A1 notation range string to search within (e.g., 'A1:B10', 'Sheet1!A1:B10').
	Range string `json:"range,omitzero"`
	// Replace: The text to replace the found instances with.
	Replace string `json:"replace"`
	// SheetID: The numeric ID of the sheet to search the entire sheet (e.g., 0 for the first sheet).
	SheetID *int64 `json:"sheetId,omitzero"`
	// AllSheets: Whether to search across all sheets in the spreadsheet.
	AllSheets *bool `json:"allSheets,omitzero"`
	// MatchCase: Whether the search should be case-sensitive.
	MatchCase *bool `json:"matchCase,omitzero"`
	// SheetName: The name/title of the sheet (tab) to search within (e.g., 'Sheet1', 'Sales Data').
	SheetName string `json:"sheetName,omitzero"`
	// EndRowIndex: The end row (0-indexed, exclusive) of the range.
	EndRowIndex *int64 `json:"endRowIndex,omitzero"`
	// RangeSheetID: The numeric sheet ID for a GridRange-based search.
	RangeSheetID *int64 `json:"rangeSheetId,omitzero"`
	// SearchByRegex: Whether to treat the find text as a regular expression.
	SearchByRegex *bool `json:"searchByRegex,omitzero"`
	// SpreadsheetID: The ID of the spreadsheet to update.
	SpreadsheetID string `json:"spreadsheetId"`
	// StartRowIndex: The start row (0-indexed, inclusive) of the range.
	StartRowIndex *int64 `json:"startRowIndex,omitzero"`
	// EndColumnIndex: The end column (0-indexed, exclusive) of the range.
	EndColumnIndex *int64 `json:"endColumnIndex,omitzero"`
	// IncludeFormulas: Whether to include cells with formulas in the search.
	IncludeFormulas *bool `json:"includeFormulas,omitzero"`
	// MatchEntireCell: Whether to match only cells that contain the entire search term.
	MatchEntireCell *bool `json:"matchEntireCell,omitzero"`
	// StartColumnIndex: The start column (0-indexed, inclusive) of the range.
	StartColumnIndex *int64 `json:"startColumnIndex,omitzero"`
}

// FindReplace executes GOOGLESHEETS_FIND_REPLACE (Find and Replace in Spreadsheet).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) FindReplace(ctx context.Context, in FindReplaceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Find) == "" {
		return ToolResult{}, nil, errors.New("sheets: find is required")
	}
	if strings.TrimSpace(in.Replace) == "" {
		return ToolResult{}, nil, errors.New("sheets: replace is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheetId is required")
	}
	return c.execute(ctx, SlugFindReplace, in)
}

// FindWorksheetByTitleParams holds input parameters for [Client.FindWorksheetByTitle] (GOOGLESHEETS_FIND_WORKSHEET_BY_TITLE).
type FindWorksheetByTitleParams struct {
	// SpreadsheetID: The unique identifier of the Google Spreadsheet from the URL (e.g., https://docs.google.com/spreadsheets/d/{spreadsheet_id}/edit).
	SpreadsheetID string `json:"spreadsheet_id"`
	// WorksheetTitle: The exact, case-sensitive title of the worksheet (tab name) to find.
	WorksheetTitle string `json:"worksheet_title"`
}

// FindWorksheetByTitle executes GOOGLESHEETS_FIND_WORKSHEET_BY_TITLE (Find worksheet by title (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) FindWorksheetByTitle(ctx context.Context, in FindWorksheetByTitleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	if strings.TrimSpace(in.WorksheetTitle) == "" {
		return ToolResult{}, nil, errors.New("sheets: worksheet_title is required")
	}
	return c.execute(ctx, SlugFindWorksheetByTitle, in)
}

// FormatCellParams holds input parameters for [Client.FormatCell] (GOOGLESHEETS_FORMAT_CELL).
type FormatCellParams struct {
	// Red: Red component of the background color (0.0-1.0).
	Red *float64 `json:"red,omitzero"`
	// Blue: Blue component of the background color (0.0-1.0).
	Blue *float64 `json:"blue,omitzero"`
	// Bold: Apply bold formatting.
	Bold *bool `json:"bold,omitzero"`
	// Green: Green component of the background color (0.0-1.0).
	Green *float64 `json:"green,omitzero"`
	// Range: OPTION 1: Cell range in A1 notation (RECOMMENDED).
	Range string `json:"range,omitzero"`
	// Italic: Apply italic formatting.
	Italic *bool `json:"italic,omitzero"`
	// FontSize: Font size in points.
	FontSize *int64 `json:"fontSize,omitzero"`
	// TextLink: Cell-level text link URI.
	TextLink string `json:"text_link,omitzero"`
	// Underline: Apply underline formatting.
	Underline *bool `json:"underline,omitzero"`
	// SheetName: The worksheet name/title (e.g., 'Sheet1', 'Q3 Report').
	SheetName string `json:"sheet_name,omitzero"`
	// TextColor: Text color as 6-digit hex.
	TextColor string `json:"text_color,omitzero"`
	// FontFamily: Font family.
	FontFamily string `json:"font_family,omitzero"`
	// PaddingTop: Top padding in pixels.
	PaddingTop *int64 `json:"padding_top,omitzero"`
	// BorderColor: Border color as 6-digit hex.
	BorderColor string `json:"border_color,omitzero"`
	// BorderStyle: Border styles supported by Google Sheets.
	BorderStyle string `json:"border_style,omitzero"`
	// PaddingLeft: Left padding in pixels.
	PaddingLeft *int64 `json:"padding_left,omitzero"`
	// WorksheetID: The worksheet identifier.
	WorksheetID *int64 `json:"worksheet_id,omitzero"`
	// EndRowIndex: OPTION 2: 0-based index of the row AFTER the last row (exclusive).
	EndRowIndex *int64 `json:"end_row_index,omitzero"`
	// PaddingRight: Right padding in pixels.
	PaddingRight *int64 `json:"padding_right,omitzero"`
	// Strikethrough: Apply strikethrough formatting.
	Strikethrough *bool `json:"strikethrough,omitzero"`
	// WrapStrategy: How text wraps within cells.
	WrapStrategy string `json:"wrap_strategy,omitzero"`
	// PaddingBottom: Bottom padding in pixels.
	PaddingBottom *int64 `json:"padding_bottom,omitzero"`
	// SpreadsheetID: Identifier of the Google Sheets spreadsheet.
	SpreadsheetID string `json:"spreadsheet_id"`
	// TextDirection: Text direction in a cell.
	TextDirection string `json:"text_direction,omitzero"`
	// StartRowIndex: OPTION 2: 0-based row index (row 1 = index 0, row 9 = index 8).
	StartRowIndex *int64 `json:"start_row_index,omitzero"`
	// BackgroundAlpha: Background alpha from 0.0 to 1.0.
	BackgroundAlpha *float64 `json:"background_alpha,omitzero"`
	// BackgroundColor: Background color as 6-digit hex.
	BackgroundColor string `json:"background_color,omitzero"`
	// EndColumnIndex: OPTION 2: 0-based index of the column AFTER the last column (exclusive).
	EndColumnIndex *int64 `json:"end_column_index,omitzero"`
	// NumberFormatType: How number values should be represented to the user.
	NumberFormatType string `json:"number_format_type,omitzero"`
	// StartColumnIndex: OPTION 2: 0-based column index (A = 0, B = 1, F = 5).
	StartColumnIndex *int64 `json:"start_column_index,omitzero"`
	// VerticalAlignment: Vertical alignment of text in a cell.
	VerticalAlignment string `json:"vertical_alignment,omitzero"`
	// TextRotationAngle: Text rotation angle from -90 to 90.
	TextRotationAngle *int64 `json:"text_rotation_angle,omitzero"`
	// HorizontalAlignment: Horizontal alignment of text in a cell.
	HorizontalAlignment string `json:"horizontal_alignment,omitzero"`
	// NumberFormatPattern: Optional number/date pattern.
	NumberFormatPattern string `json:"number_format_pattern,omitzero"`
	// HyperlinkDisplayType: How a hyperlink should be displayed in a cell.
	HyperlinkDisplayType string `json:"hyperlink_display_type,omitzero"`
	// TextRotationVertical: Make text read top to bottom.
	TextRotationVertical *bool `json:"text_rotation_vertical,omitzero"`
}

// FormatCell executes GOOGLESHEETS_FORMAT_CELL (Format cell).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) FormatCell(ctx context.Context, in FormatCellParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugFormatCell, in)
}

// GetBatchValuesParams holds input parameters for [Client.GetBatchValues] (GOOGLESHEETS_GET_BATCH_VALUES).
type GetBatchValuesParams struct {
	// Ranges: The A1 notation or R1C1 notation of the ranges to retrieve values from.
	Ranges []json.RawMessage `json:"ranges"`
	// SpreadsheetID: The ID of the spreadsheet to retrieve data from.
	SpreadsheetID string `json:"spreadsheet_id"`
	// MajorDimension: The major dimension for results.
	MajorDimension string `json:"major_dimension,omitzero"`
	// ValueRenderOption: How values should be rendered in the output.
	ValueRenderOption string `json:"value_render_option,omitzero"`
	// DateTimeRenderOption: How dates, times, and durations should be represented in the output.
	DateTimeRenderOption string `json:"date_time_render_option,omitzero"`
}

// GetBatchValues executes GOOGLESHEETS_GET_BATCH_VALUES (Batch Get Spreadsheet Values (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) GetBatchValues(ctx context.Context, in GetBatchValuesParams) (ToolResult, *composio.Response, error) {
	if len(in.Ranges) == 0 {
		return ToolResult{}, nil, errors.New("sheets: ranges is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugGetBatchValues, in)
}

// GetConditionalFormatRulesParams holds input parameters for [Client.GetConditionalFormatRules] (GOOGLESHEETS_GET_CONDITIONAL_FORMAT_RULES).
type GetConditionalFormatRulesParams struct {
	// SheetID: Optional filter: return rules only for the sheet with this exact numeric sheetId.
	SheetID *int64 `json:"sheet_id,omitzero"`
	// SheetTitle: Optional filter: return rules only for the sheet with this exact title.
	SheetTitle string `json:"sheet_title,omitzero"`
	// SpreadsheetID: Unique identifier of the Google Spreadsheet, typically found in its URL.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ExcludeTablesInBandedRanges: True if tables should be excluded in the banded ranges.
	ExcludeTablesInBandedRanges *bool `json:"exclude_tables_in_banded_ranges,omitzero"`
}

// GetConditionalFormatRules executes GOOGLESHEETS_GET_CONDITIONAL_FORMAT_RULES (Get conditional format rules).
func (c *Client) GetConditionalFormatRules(ctx context.Context, in GetConditionalFormatRulesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugGetConditionalFormatRules, in)
}

// GetDataValidationRulesParams holds input parameters for [Client.GetDataValidationRules] (GOOGLESHEETS_GET_DATA_VALIDATION_RULES).
type GetDataValidationRulesParams struct {
	// Ranges: Optional list of A1 ranges to scan.
	Ranges []json.RawMessage `json:"ranges,omitzero"`
	// SheetID: Optional sheet ID to filter by.
	SheetID *int64 `json:"sheetId,omitzero"`
	// SheetTitle: Optional sheet title to filter by.
	SheetTitle string `json:"sheetTitle,omitzero"`
	// IncludeEmpty: If true, include cells without validation rules in the output.
	IncludeEmpty *bool `json:"includeEmpty,omitzero"`
	// SpreadsheetID: The ID of the spreadsheet to request.
	SpreadsheetID string `json:"spreadsheetId"`
}

// GetDataValidationRules executes GOOGLESHEETS_GET_DATA_VALIDATION_RULES (Get Data Validation Rules).
func (c *Client) GetDataValidationRules(ctx context.Context, in GetDataValidationRulesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheetId is required")
	}
	return c.execute(ctx, SlugGetDataValidationRules, in)
}

// GetDriveFileMetadataParams holds input parameters for [Client.GetDriveFileMetadata] (GOOGLESHEETS_GET_DRIVE_FILE_METADATA).
type GetDriveFileMetadataParams struct {
	// Fields: Google partial-response field mask for any valid Drive File fields, for example id,name,mimeType,modifiedTime or...
	Fields string `json:"fields,omitzero"`
	// FileID: Opaque Drive file ID to inspect, not a file name.
	FileID string `json:"fileId"`
	// IncludeLabels: Comma-separated Drive label IDs to include in labelInfo.
	IncludeLabels string `json:"includeLabels,omitzero"`
	// SupportsAllDrives: Whether the caller supports both My Drive and shared-drive files.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// IncludePermissionsForView: Set to published to include permissions for the published view.
	IncludePermissionsForView string `json:"includePermissionsForView,omitzero"`
}

// GetDriveFileMetadata executes GOOGLESHEETS_GET_DRIVE_FILE_METADATA (Get Drive File Metadata).
func (c *Client) GetDriveFileMetadata(ctx context.Context, in GetDriveFileMetadataParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("sheets: fileId is required")
	}
	return c.execute(ctx, SlugGetDriveFileMetadata, in)
}

// GetSheetNamesParams holds input parameters for [Client.GetSheetNames] (GOOGLESHEETS_GET_SHEET_NAMES).
type GetSheetNamesParams struct {
	// ExcludeHidden: When True, hidden sheets will be excluded from the results.
	ExcludeHidden *bool `json:"exclude_hidden,omitzero"`
	// SpreadsheetID: The unique identifier of the Google Spreadsheet (alphanumeric string, typically 44 characters).
	SpreadsheetID string `json:"spreadsheet_id"`
}

// GetSheetNames executes GOOGLESHEETS_GET_SHEET_NAMES (Get sheet names).
func (c *Client) GetSheetNames(ctx context.Context, in GetSheetNamesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugGetSheetNames, in)
}

// GetSpreadsheetByDataFilterParams holds input parameters for [Client.GetSpreadsheetByDataFilter] (GOOGLESHEETS_GET_SPREADSHEET_BY_DATA_FILTER).
type GetSpreadsheetByDataFilterParams struct {
	// DataFilters: The DataFilters used to select which ranges to retrieve.
	DataFilters []json.RawMessage `json:"dataFilters,omitzero"`
	// SpreadsheetID: The ID of the spreadsheet to request.
	SpreadsheetID string `json:"spreadsheetId"`
	// IncludeGridData: True if grid data should be returned.
	IncludeGridData *bool `json:"includeGridData,omitzero"`
	// ExcludeTablesInBandedRanges: True if tables should be excluded in the banded ranges.
	ExcludeTablesInBandedRanges *bool `json:"excludeTablesInBandedRanges,omitzero"`
}

// GetSpreadsheetByDataFilter executes GOOGLESHEETS_GET_SPREADSHEET_BY_DATA_FILTER (Get Spreadsheet by Data Filter).
func (c *Client) GetSpreadsheetByDataFilter(ctx context.Context, in GetSpreadsheetByDataFilterParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheetId is required")
	}
	return c.execute(ctx, SlugGetSpreadsheetByDataFilter, in)
}

// GetSpreadsheetInfoParams holds input parameters for [Client.GetSpreadsheetInfo] (GOOGLESHEETS_GET_SPREADSHEET_INFO).
type GetSpreadsheetInfoParams struct {
	// Fields: Optional. Field mask specifying which fields to return. Uses Google's field mask syntax (comma-separated, dot-notation for nested...
	Fields string `json:"fields,omitzero"`
	// Ranges: Optional. The ranges to retrieve from the spreadsheet, specified using A1 notation (e.g., 'Sheet1!A1:D5', 'Sheet2!A1:C4'). Multiple...
	Ranges []json.RawMessage `json:"ranges,omitzero"`
	// SpreadsheetID: Required. The Google Sheets spreadsheet ID or full URL. Accepts either the ID alone (e.g.,...
	SpreadsheetID string `json:"spreadsheet_id,omitzero"`
	// IncludeGridData: Optional. If true, grid data will be returned. This parameter is ignored if a field mask was set in the request. When false or not...
	IncludeGridData *bool `json:"include_grid_data,omitzero"`
	// ExcludeTablesInBandedRanges: Optional. If true, tables within banded ranges will be omitted from the response. Default is false when not specified.
	ExcludeTablesInBandedRanges *bool `json:"exclude_tables_in_banded_ranges,omitzero"`
}

// GetSpreadsheetInfo executes GOOGLESHEETS_GET_SPREADSHEET_INFO (Get spreadsheet info).
func (c *Client) GetSpreadsheetInfo(ctx context.Context, in GetSpreadsheetInfoParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetSpreadsheetInfo, in)
}

// GetTableSchemaParams holds input parameters for [Client.GetTableSchema] (GOOGLESHEETS_GET_TABLE_SCHEMA).
type GetTableSchemaParams struct {
	// SheetName: Sheet/tab name if table_name is ambiguous across multiple sheets.
	SheetName string `json:"sheet_name,omitzero"`
	// TableName: Table name from LIST_TABLES response OR the visible Google Sheets tab name (e.g., 'Sales Data', 'Projections').
	TableName string `json:"table_name"`
	// SampleSize: Number of rows to sample for type inference.
	SampleSize *int64 `json:"sample_size,omitzero"`
	// SpreadsheetID: The unique identifier of the Google Spreadsheet.
	SpreadsheetID string `json:"spreadsheet_id"`
}

// GetTableSchema executes GOOGLESHEETS_GET_TABLE_SCHEMA (Get Table Schema).
//
// Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) GetTableSchema(ctx context.Context, in GetTableSchemaParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TableName) == "" {
		return ToolResult{}, nil, errors.New("sheets: table_name is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugGetTableSchema, in)
}

// GetValuesParams holds input parameters for [Client.GetValues] (GOOGLESHEETS_VALUES_GET).
type GetValuesParams struct {
	// Range: The A1 notation or R1C1 notation of the range to retrieve values from.
	Range string `json:"range"`
	// EndRow: 1-based row number to stop reading at (inclusive).
	EndRow *int64 `json:"end_row,omitzero"`
	// StartRow: 1-based row number to start reading from (inclusive).
	StartRow *int64 `json:"start_row,omitzero"`
	// SpreadsheetID: The unique identifier of the Google Spreadsheet from which to retrieve values.
	SpreadsheetID string `json:"spreadsheet_id"`
	// MajorDimension: The major dimension for results.
	MajorDimension string `json:"major_dimension,omitzero"`
	// NextPageToken: Opaque continuation returned by a preceding bounded call.
	NextPageToken string `json:"next_page_token,omitzero"`
	// MaxResponseBytes: Maximum serialized size of this action's result, from 1 KiB through 5 MiB.
	MaxResponseBytes *int64 `json:"max_response_bytes,omitzero"`
	// ValueRenderOption: How values should be rendered in the output.
	ValueRenderOption string `json:"value_render_option,omitzero"`
	// DateTimeRenderOption: How dates, times, and durations should be represented in the output.
	DateTimeRenderOption string `json:"date_time_render_option,omitzero"`
}

// GetValues executes GOOGLESHEETS_VALUES_GET (Get spreadsheet values).
func (c *Client) GetValues(ctx context.Context, in GetValuesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Range) == "" {
		return ToolResult{}, nil, errors.New("sheets: range is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugGetValues, in)
}

// InsertDimensionParams holds input parameters for [Client.InsertDimension] (GOOGLESHEETS_INSERT_DIMENSION).
type InsertDimensionParams struct {
	// SpreadsheetID: The ID of the spreadsheet to update.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ResponseRanges: Limits the ranges of the spreadsheet to include in the response.
	ResponseRanges []json.RawMessage `json:"response_ranges,omitzero"`
	// InsertDimension: The details for the insert dimension request.
	InsertDimension json.RawMessage `json:"insert_dimension"`
	// ResponseIncludeGridData: True if grid data should be included in the response (if includeSpreadsheetInResponse is true).
	ResponseIncludeGridData *bool `json:"response_include_grid_data,omitzero"`
	// IncludeSpreadsheetInResponse: True if the updated spreadsheet should be included in the response.
	IncludeSpreadsheetInResponse *bool `json:"include_spreadsheet_in_response,omitzero"`
}

// InsertDimension executes GOOGLESHEETS_INSERT_DIMENSION (Insert Dimension in Google Sheet).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertDimension(ctx context.Context, in InsertDimensionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	if raw := bytes.TrimSpace(in.InsertDimension); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("sheets: insert_dimension is required")
	}
	return c.execute(ctx, SlugInsertDimension, in)
}

// ListChartsParams holds input parameters for [Client.ListCharts] (GOOGLESHEETS_LIST_CHARTS).
type ListChartsParams struct {
	// ChartID: Optional. Filter to a specific chart by its numeric chart ID. When provided, returns only the matching chart if it exists in the...
	ChartID *int64 `json:"chart_id,omitzero"`
	// SheetID: Optional. Filter results to a single sheet's charts by providing the numeric sheet ID (not the sheet name). When omitted, returns charts...
	SheetID *int64 `json:"sheet_id,omitzero"`
	// IncludeSpec: When true, include the full ChartSpec dictionary for each chart (contains all chart configuration details including series, axes,...
	IncludeSpec *bool `json:"include_spec,omitzero"`
	// SpreadsheetID: Required. The Google Sheets spreadsheet ID or full URL. Accepts either the ID alone (e.g.,...
	SpreadsheetID string `json:"spreadsheet_id"`
}

// ListCharts executes GOOGLESHEETS_LIST_CHARTS (List Charts in Google Sheets).
func (c *Client) ListCharts(ctx context.Context, in ListChartsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugListCharts, in)
}

// ListDriveChangesParams holds input parameters for [Client.ListDriveChanges] (GOOGLESHEETS_LIST_DRIVE_CHANGES).
type ListDriveChangesParams struct {
	// Spaces: Comma-separated Drive spaces to query.
	Spaces string `json:"spaces,omitzero"`
	// DriveID: Shared-drive ID whose change feed to read.
	DriveID string `json:"drive_id,omitzero"`
	// PageSize: Maximum changes to return in this page (1-1000).
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Opaque token from Drive changes.getStartPageToken or the previous response's next_page_token.
	PageToken string `json:"page_token,omitzero"`
	// IncludeLabels: Comma-separated Drive label IDs whose data should be included in each changed file's labelInfo.
	IncludeLabels string `json:"include_labels,omitzero"`
	// IncludeRemoved: Include changes representing deletion or loss of access.
	IncludeRemoved *bool `json:"include_removed,omitzero"`
	// SupportsAllDrives: Declare support for My Drive and shared drives.
	SupportsAllDrives *bool `json:"supports_all_drives,omitzero"`
	// RestrictToMyDrive: Restrict results to the My Drive hierarchy, excluding app data and shared files not added to My Drive.
	RestrictToMyDrive *bool `json:"restrict_to_my_drive,omitzero"`
	// IncludeCorpusRemovals: Include the current file resource when it remains accessible even though it was removed from this change corpus.
	IncludeCorpusRemovals *bool `json:"include_corpus_removals,omitzero"`
	// IncludePermissionsForView: Set to published to include permissions for the published view; no other value is supported.
	IncludePermissionsForView string `json:"include_permissions_for_view,omitzero"`
	// IncludeItemsFromAllDrives: Include items from My Drive and shared drives.
	IncludeItemsFromAllDrives *bool `json:"include_items_from_all_drives,omitzero"`
}

// ListDriveChanges executes GOOGLESHEETS_LIST_DRIVE_CHANGES (List Drive Changes).
func (c *Client) ListDriveChanges(ctx context.Context, in ListDriveChangesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListDriveChanges, in)
}

// ListTablesParams holds input parameters for [Client.ListTables] (GOOGLESHEETS_LIST_TABLES).
type ListTablesParams struct {
	// MinRows: Minimum number of data rows to consider a valid table.
	MinRows *int64 `json:"min_rows,omitzero"`
	// MinColumns: Minimum number of columns to consider a valid table.
	MinColumns *int64 `json:"min_columns,omitzero"`
	// MinConfidence: Minimum confidence score (0.0-1.0) to consider a valid table.
	MinConfidence *float64 `json:"min_confidence,omitzero"`
	// SpreadsheetID: The actual Google Spreadsheet ID (not a placeholder or spreadsheet name).
	SpreadsheetID string `json:"spreadsheet_id"`
}

// ListTables executes GOOGLESHEETS_LIST_TABLES (List Tables in Spreadsheet).
//
// Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) ListTables(ctx context.Context, in ListTablesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugListTables, in)
}

// LookupRowParams holds input parameters for [Client.LookupRow] (GOOGLESHEETS_LOOKUP_SPREADSHEET_ROW).
type LookupRowParams struct {
	// Query: Exact text value to find; matches the entire content of a cell in a row.
	Query string `json:"query"`
	// Range: A1 notation range to search within.
	Range string `json:"range,omitzero"`
	// CaseSensitive: If `True`, the query string search is case-sensitive.
	CaseSensitive *bool `json:"case_sensitive,omitzero"`
	// SpreadsheetID: Identifier of the Google Spreadsheet to search.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ValueRenderOption: How cell values are rendered in the returned row data.
	ValueRenderOption string `json:"value_render_option,omitzero"`
	// NormalizeWhitespace: If `True`, strips leading and trailing whitespace from cell values before matching.
	NormalizeWhitespace *bool `json:"normalize_whitespace,omitzero"`
	// DateTimeRenderOption: How dates and times are represented.
	DateTimeRenderOption string `json:"date_time_render_option,omitzero"`
}

// LookupRow executes GOOGLESHEETS_LOOKUP_SPREADSHEET_ROW (Look up spreadsheet row).
func (c *Client) LookupRow(ctx context.Context, in LookupRowParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Query) == "" {
		return ToolResult{}, nil, errors.New("sheets: query is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugLookupRow, in)
}

// MoveChartParams holds input parameters for [Client.MoveChart] (GOOGLESHEETS_MOVE_CHART).
type MoveChartParams struct {
	// ChartID: The unique numeric identifier of the chart to move within the spreadsheet.
	ChartID int64 `json:"chart_id"`
	// NewSheet: Set to true to move the chart to a brand-new sheet.
	NewSheet *bool `json:"new_sheet,omitzero"`
	// WidthPixels: Width of the chart in pixels.
	WidthPixels *int64 `json:"width_pixels,omitzero"`
	// HeightPixels: Height of the chart in pixels.
	HeightPixels *int64 `json:"height_pixels,omitzero"`
	// SpreadsheetID: The unique identifier of the Google Sheets spreadsheet containing the chart to move.
	SpreadsheetID string `json:"spreadsheet_id"`
	// AnchorSheetID: The numeric sheetId of the sheet to anchor the chart onto when repositioning via overlay coordinates.
	AnchorSheetID *int64 `json:"anchor_sheet_id,omitzero"`
	// OffsetXPixels: Horizontal pixel offset from the anchor cell.
	OffsetXPixels *int64 `json:"offset_x_pixels,omitzero"`
	// OffsetYPixels: Vertical pixel offset from the anchor cell.
	OffsetYPixels *int64 `json:"offset_y_pixels,omitzero"`
	// TargetSheetID: The numeric sheetId of an existing sheet to move the chart to.
	TargetSheetID *int64 `json:"target_sheet_id,omitzero"`
	// AnchorRowIndex: The 0-based row index of the anchor cell for overlay positioning.
	AnchorRowIndex *int64 `json:"anchor_row_index,omitzero"`
	// AnchorColumnIndex: The 0-based column index of the anchor cell for overlay positioning.
	AnchorColumnIndex *int64 `json:"anchor_column_index,omitzero"`
}

// MoveChart executes GOOGLESHEETS_MOVE_CHART (Move or Resize Chart in Google Sheets).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) MoveChart(ctx context.Context, in MoveChartParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugMoveChart, in)
}

// MoveSpreadsheetToFolderParams holds input parameters for [Client.MoveSpreadsheetToFolder] (GOOGLESHEETS_MOVE_SPREADSHEET_TO_FOLDER).
type MoveSpreadsheetToFolderParams struct {
	// SpreadsheetID: ID of the existing Google Spreadsheet to move.
	SpreadsheetID string `json:"spreadsheet_id"`
	// DestinationFolderID: ID of the Google Drive folder that should become the spreadsheet's parent.
	DestinationFolderID string `json:"destination_folder_id"`
}

// MoveSpreadsheetToFolder executes GOOGLESHEETS_MOVE_SPREADSHEET_TO_FOLDER (Move Spreadsheet to Folder).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) MoveSpreadsheetToFolder(ctx context.Context, in MoveSpreadsheetToFolderParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	if strings.TrimSpace(in.DestinationFolderID) == "" {
		return ToolResult{}, nil, errors.New("sheets: destination_folder_id is required")
	}
	return c.execute(ctx, SlugMoveSpreadsheetToFolder, in)
}

// MutateConditionalFormatRulesParams holds input parameters for [Client.MutateConditionalFormatRules] (GOOGLESHEETS_MUTATE_CONDITIONAL_FORMAT_RULES).
type MutateConditionalFormatRulesParams struct {
	// Rule: Conditional format rule specification.
	Rule json.RawMessage `json:"rule,omitzero"`
	// Index: Zero-based index for the operation.
	Index *int64 `json:"index,omitzero"`
	// SheetID: The unique numeric identifier of the sheet/tab to modify (NOT a zero-based index).
	SheetID int64 `json:"sheet_id"`
	// NewIndex: Destination index for MOVE operation.
	NewIndex *int64 `json:"new_index,omitzero"`
	// Operation: Operation type: ADD (add new rule), UPDATE (replace rule), DELETE (remove rule), MOVE (change rule order/index).
	Operation string `json:"operation"`
	// SpreadsheetID: The ID of the spreadsheet containing the sheet to modify.
	SpreadsheetID string `json:"spreadsheet_id"`
}

// MutateConditionalFormatRules executes GOOGLESHEETS_MUTATE_CONDITIONAL_FORMAT_RULES (Mutate conditional format rules).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) MutateConditionalFormatRules(ctx context.Context, in MutateConditionalFormatRulesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Operation) == "" {
		return ToolResult{}, nil, errors.New("sheets: operation is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugMutateConditionalFormatRules, in)
}

// QueryTableParams holds input parameters for [Client.QueryTable] (GOOGLESHEETS_QUERY_TABLE).
type QueryTableParams struct {
	// SQL: SQL SELECT query.
	SQL string `json:"sql"`
	// SpreadsheetID: The unique identifier of a native Google Sheets file.
	SpreadsheetID string `json:"spreadsheet_id"`
	// IncludeFormulas: Whether to return formula text instead of calculated values for formula columns.
	IncludeFormulas *bool `json:"include_formulas,omitzero"`
}

// QueryTable executes GOOGLESHEETS_QUERY_TABLE (Query Spreadsheet Table).
func (c *Client) QueryTable(ctx context.Context, in QueryTableParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SQL) == "" {
		return ToolResult{}, nil, errors.New("sheets: sql is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugQueryTable, in)
}

// SearchDeveloperMetadataParams holds input parameters for [Client.SearchDeveloperMetadata] (GOOGLESHEETS_SEARCH_DEVELOPER_METADATA).
type SearchDeveloperMetadataParams struct {
	// DataFilters: The data filters describing the criteria used to determine which DeveloperMetadata entries to return.
	DataFilters []json.RawMessage `json:"dataFilters"`
	// SpreadsheetID: The ID of the spreadsheet to retrieve metadata from.
	SpreadsheetID string `json:"spreadsheetId"`
}

// SearchDeveloperMetadata executes GOOGLESHEETS_SEARCH_DEVELOPER_METADATA (Search Developer Metadata).
func (c *Client) SearchDeveloperMetadata(ctx context.Context, in SearchDeveloperMetadataParams) (ToolResult, *composio.Response, error) {
	if in.DataFilters == nil {
		return ToolResult{}, nil, errors.New("sheets: dataFilters is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheetId is required")
	}
	return c.execute(ctx, SlugSearchDeveloperMetadata, in)
}

// SearchSpreadsheetsParams holds input parameters for [Client.SearchSpreadsheets] (GOOGLESHEETS_SEARCH_SPREADSHEETS).
type SearchSpreadsheetsParams struct {
	// Query: Search query to filter spreadsheets.
	Query string `json:"query,omitzero"`
	// OrderBy: Sort order (comma-separated list for multi-field sorting).
	OrderBy string `json:"order_by,omitzero"`
	// PageToken: Token for retrieving the next page of results.
	PageToken string `json:"page_token,omitzero"`
	// MaxResults: Maximum number of spreadsheets to return (1-1000).
	MaxResults *int64 `json:"max_results,omitzero"`
	// SearchType: How to search: 'name' searches filenames only (prefix matching from the START of filenames), 'content' uses fullText search which...
	SearchType string `json:"search_type,omitzero"`
	// StarredOnly: Whether to return only starred spreadsheets.
	StarredOnly *bool `json:"starred_only,omitzero"`
	// CreatedAfter: Return spreadsheets created after this date.
	CreatedAfter string `json:"created_after,omitzero"`
	// ModifiedAfter: Return spreadsheets modified after this date.
	ModifiedAfter string `json:"modified_after,omitzero"`
	// SharedWithMe: Whether to return only spreadsheets shared with the current user.
	SharedWithMe *bool `json:"shared_with_me,omitzero"`
	// IncludeTrashed: Whether to include spreadsheets in trash.
	IncludeTrashed *bool `json:"include_trashed,omitzero"`
	// IncludeSharedDrives: Whether to include spreadsheets from shared drives you have access to.
	IncludeSharedDrives *bool `json:"include_shared_drives,omitzero"`
}

// SearchSpreadsheets executes GOOGLESHEETS_SEARCH_SPREADSHEETS (Search Spreadsheets).
func (c *Client) SearchSpreadsheets(ctx context.Context, in SearchSpreadsheetsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugSearchSpreadsheets, in)
}

// SetBasicFilterParams holds input parameters for [Client.SetBasicFilter] (GOOGLESHEETS_SET_BASIC_FILTER).
type SetBasicFilterParams struct {
	// Filter: The filter to set.
	Filter json.RawMessage `json:"filter"`
	// SpreadsheetID: The ID of the spreadsheet.
	SpreadsheetID string `json:"spreadsheetId"`
	// ResponseRanges: Limits the ranges included in the response spreadsheet.
	ResponseRanges []json.RawMessage `json:"responseRanges,omitzero"`
	// ResponseIncludeGridData: True if grid data should be returned.
	ResponseIncludeGridData *bool `json:"responseIncludeGridData,omitzero"`
	// IncludeSpreadsheetInResponse: Determines if the updated spreadsheet resource appears in the response.
	IncludeSpreadsheetInResponse *bool `json:"includeSpreadsheetInResponse,omitzero"`
}

// SetBasicFilter executes GOOGLESHEETS_SET_BASIC_FILTER (Set Basic Filter).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetBasicFilter(ctx context.Context, in SetBasicFilterParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Filter); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("sheets: filter is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheetId is required")
	}
	return c.execute(ctx, SlugSetBasicFilter, in)
}

// SetDataValidationRuleParams holds input parameters for [Client.SetDataValidationRule] (GOOGLESHEETS_SET_DATA_VALIDATION_RULE).
type SetDataValidationRuleParams struct {
	// Mode: Operation mode: 'SET' applies a validation rule to the range, 'CLEAR' removes any existing validation from the range.
	Mode string `json:"mode"`
	// Strict: Whether to reject invalid data (true) or show a warning (false).
	Strict *bool `json:"strict,omitzero"`
	// Values: List of allowed values for dropdown.
	Values []json.RawMessage `json:"values,omitzero"`
	// Formula: Custom formula for validation.
	Formula string `json:"formula,omitzero"`
	// SheetID: The unique sheet ID (numeric identifier) where the validation rule will be applied.
	SheetID int64 `json:"sheet_id"`
	// EndRowIndex: Ending row index (0-based, exclusive) for the validation range.
	EndRowIndex int64 `json:"end_row_index"`
	// InputMessage: Optional message shown to the user when they select the cell.
	InputMessage string `json:"input_message,omitzero"`
	// ShowCustomUi: Whether to show a dropdown UI for list-based validation.
	ShowCustomUi *bool `json:"show_custom_ui,omitzero"`
	// SpreadsheetID: The unique identifier of the Google Sheets spreadsheet.
	SpreadsheetID string `json:"spreadsheet_id"`
	// SourceRangeA1: Source range in A1 notation for dropdown values.
	SourceRangeA1 string `json:"source_range_a1,omitzero"`
	// StartRowIndex: Starting row index (0-based, inclusive) for the validation range.
	StartRowIndex int64 `json:"start_row_index"`
	// ValidationType: Type of validation rule to apply.
	ValidationType string `json:"validation_type,omitzero"`
	// ConditionValues: Generic list of condition values for validation types that require specific values (e.g., NUMBER_GREATER requires one value,...
	ConditionValues []json.RawMessage `json:"condition_values,omitzero"`
	// EndColumnIndex: Ending column index (0-based, exclusive) for the validation range.
	EndColumnIndex int64 `json:"end_column_index"`
	// StartColumnIndex: Starting column index (0-based, inclusive) for the validation range.
	StartColumnIndex int64 `json:"start_column_index"`
	// FilteredRowsIncluded: Whether to apply validation to rows hidden by filters.
	FilteredRowsIncluded *bool `json:"filtered_rows_included,omitzero"`
}

// SetDataValidationRule executes GOOGLESHEETS_SET_DATA_VALIDATION_RULE (Set Data Validation Rule).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetDataValidationRule(ctx context.Context, in SetDataValidationRuleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Mode) == "" {
		return ToolResult{}, nil, errors.New("sheets: mode is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugSetDataValidationRule, in)
}

// SheetFromJSONParams holds input parameters for [Client.SheetFromJSON] (GOOGLESHEETS_SHEET_FROM_JSON).
type SheetFromJSONParams struct {
	// Title: The desired title for the new Google Spreadsheet.
	Title string `json:"title"`
	// SheetJSON: A list of dictionaries representing the rows of the sheet.
	SheetJSON []json.RawMessage `json:"sheet_json"`
	// SheetName: The name for the first worksheet within the newly created spreadsheet.
	SheetName string `json:"sheet_name"`
}

// SheetFromJSON executes GOOGLESHEETS_SHEET_FROM_JSON (Create sheet from JSON).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) SheetFromJSON(ctx context.Context, in SheetFromJSONParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("sheets: title is required")
	}
	if in.SheetJSON == nil {
		return ToolResult{}, nil, errors.New("sheets: sheet_json is required")
	}
	if strings.TrimSpace(in.SheetName) == "" {
		return ToolResult{}, nil, errors.New("sheets: sheet_name is required")
	}
	return c.execute(ctx, SlugSheetFromJSON, in)
}

// SortRangeParams holds input parameters for [Client.SortRange] (GOOGLESHEETS_SORT_RANGE).
type SortRangeParams struct {
	// Range: The range to sort.
	Range json.RawMessage `json:"range"`
	// SortSpecs: The sort order per column.
	SortSpecs []json.RawMessage `json:"sortSpecs"`
	// ResponseRanges: Limits the ranges included in the response spreadsheet.
	ResponseRanges []json.RawMessage `json:"responseRanges,omitzero"`
	// SpreadsheetID: The ID of the spreadsheet.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ResponseIncludeGridData: True if grid data should be returned.
	ResponseIncludeGridData *bool `json:"responseIncludeGridData,omitzero"`
	// IncludeSpreadsheetInResponse: Determines if the updated spreadsheet resource appears in the response.
	IncludeSpreadsheetInResponse *bool `json:"includeSpreadsheetInResponse,omitzero"`
}

// SortRange executes GOOGLESHEETS_SORT_RANGE (Sort Range).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SortRange(ctx context.Context, in SortRangeParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Range); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("sheets: range is required")
	}
	if in.SortSpecs == nil {
		return ToolResult{}, nil, errors.New("sheets: sortSpecs is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugSortRange, in)
}

// UpdateChartParams holds input parameters for [Client.UpdateChart] (GOOGLESHEETS_UPDATE_CHART).
type UpdateChartParams struct {
	// ChartID: The unique numeric identifier of the chart to update within the spreadsheet.
	ChartID int64 `json:"chart_id"`
	// ChartSpec: The complete ChartSpec object defining the updated chart specification.
	ChartSpec json.RawMessage `json:"chart_spec"`
	// SpreadsheetID: The unique identifier of the Google Sheets spreadsheet containing the chart to update.
	SpreadsheetID string `json:"spreadsheet_id"`
}

// UpdateChart executes GOOGLESHEETS_UPDATE_CHART (Update Chart in Google Sheets).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateChart(ctx context.Context, in UpdateChartParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.ChartSpec); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("sheets: chart_spec is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugUpdateChart, in)
}

// UpdateDimensionPropertiesParams holds input parameters for [Client.UpdateDimensionProperties] (GOOGLESHEETS_UPDATE_DIMENSION_PROPERTIES).
type UpdateDimensionPropertiesParams struct {
	// SheetID: The numeric ID of the sheet (tab).
	SheetID *int64 `json:"sheet_id,omitzero"`
	// Dimension: Whether to update rows or columns.
	Dimension string `json:"dimension"`
	// EndIndex: The zero-based end index (exclusive) of the dimension range to update.
	EndIndex int64 `json:"end_index"`
	// PixelSize: The height (for rows) or width (for columns) in pixels.
	PixelSize *int64 `json:"pixel_size,omitzero"`
	// SheetName: The name of the sheet (tab).
	SheetName string `json:"sheet_name,omitzero"`
	// StartIndex: The zero-based start index (inclusive) of the dimension range to update.
	StartIndex int64 `json:"start_index"`
	// HiddenByUser: Whether to hide (true) or unhide (false) the specified rows/columns.
	HiddenByUser *bool `json:"hidden_by_user,omitzero"`
	// SpreadsheetID: The ID of the spreadsheet to update.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ResponseRanges: Limits the ranges included in the response spreadsheet (only if includeSpreadsheetInResponse is true).
	ResponseRanges []json.RawMessage `json:"response_ranges,omitzero"`
	// ResponseIncludeGridData: Whether to include grid data in the response (only if includeSpreadsheetInResponse is true).
	ResponseIncludeGridData *bool `json:"response_include_grid_data,omitzero"`
	// IncludeSpreadsheetInResponse: Whether to include the updated spreadsheet in the response.
	IncludeSpreadsheetInResponse *bool `json:"include_spreadsheet_in_response,omitzero"`
}

// UpdateDimensionProperties executes GOOGLESHEETS_UPDATE_DIMENSION_PROPERTIES (Update Dimension Properties (Hide/Unhide & Resize)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateDimensionProperties(ctx context.Context, in UpdateDimensionPropertiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Dimension) == "" {
		return ToolResult{}, nil, errors.New("sheets: dimension is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugUpdateDimensionProperties, in)
}

// UpdateSheetPropertiesParams holds input parameters for [Client.UpdateSheetProperties] (GOOGLESHEETS_UPDATE_SHEET_PROPERTIES).
type UpdateSheetPropertiesParams struct {
	// SpreadsheetID: The ID of the spreadsheet containing the sheet to update.
	SpreadsheetID string `json:"spreadsheetId"`
	// ResponseRanges: Limits the ranges included in the response spreadsheet.
	ResponseRanges []json.RawMessage `json:"responseRanges,omitzero"`
	// UpdateSheetProperties: The details of the sheet properties to update.
	UpdateSheetProperties json.RawMessage `json:"updateSheetProperties"`
	// ResponseIncludeGridData: True if grid data should be returned.
	ResponseIncludeGridData *bool `json:"responseIncludeGridData,omitzero"`
	// IncludeSpreadsheetInResponse: Determines if the update response should include the spreadsheet resource.
	IncludeSpreadsheetInResponse *bool `json:"includeSpreadsheetInResponse,omitzero"`
}

// UpdateSheetProperties executes GOOGLESHEETS_UPDATE_SHEET_PROPERTIES (Update Sheet Properties).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateSheetProperties(ctx context.Context, in UpdateSheetPropertiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheetId is required")
	}
	if raw := bytes.TrimSpace(in.UpdateSheetProperties); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("sheets: updateSheetProperties is required")
	}
	return c.execute(ctx, SlugUpdateSheetProperties, in)
}

// UpdateSpreadsheetPropertiesParams holds input parameters for [Client.UpdateSpreadsheetProperties] (GOOGLESHEETS_UPDATE_SPREADSHEET_PROPERTIES).
type UpdateSpreadsheetPropertiesParams struct {
	// Fields: Field mask specifying which properties to update (comma-separated for multiple fields).
	Fields string `json:"fields"`
	// Properties: The spreadsheet-level properties to update (e.g., title, locale, timeZone, autoRecalc).
	Properties json.RawMessage `json:"properties"`
	// SpreadsheetID: The ID of the spreadsheet to update.
	SpreadsheetID string `json:"spreadsheetId"`
	// ResponseRanges: Limits the ranges included in the response spreadsheet.
	ResponseRanges []json.RawMessage `json:"responseRanges,omitzero"`
	// ResponseIncludeGridData: Determines if grid data (cell values) should be included in the response.
	ResponseIncludeGridData *bool `json:"responseIncludeGridData,omitzero"`
	// IncludeSpreadsheetInResponse: Determines if the update response should include the full spreadsheet resource.
	IncludeSpreadsheetInResponse *bool `json:"includeSpreadsheetInResponse,omitzero"`
}

// UpdateSpreadsheetProperties executes GOOGLESHEETS_UPDATE_SPREADSHEET_PROPERTIES (Update Spreadsheet Properties).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateSpreadsheetProperties(ctx context.Context, in UpdateSpreadsheetPropertiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Fields) == "" {
		return ToolResult{}, nil, errors.New("sheets: fields is required")
	}
	if raw := bytes.TrimSpace(in.Properties); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("sheets: properties is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheetId is required")
	}
	return c.execute(ctx, SlugUpdateSpreadsheetProperties, in)
}

// UpdateValuesParams holds input parameters for [Client.UpdateValues] (GOOGLESHEETS_VALUES_UPDATE).
type UpdateValuesParams struct {
	// Range: The A1 notation of the range to update values in (e.g., 'Sheet1!A1:C2', 'MySheet!C:C', or 'A1:D5').
	Range string `json:"range"`
	// Values: The data to write.
	Values []json.RawMessage `json:"values"`
	// SpreadsheetID: The unique identifier of the Google Spreadsheet to update.
	SpreadsheetID string `json:"spreadsheet_id"`
	// MajorDimension: The major dimension of the values.
	MajorDimension string `json:"major_dimension,omitzero"`
	// AutoExpandSheet: If True (default), automatically expands the sheet's dimensions (adds columns/rows) when the target range exceeds the current grid limits.
	AutoExpandSheet *bool `json:"auto_expand_sheet,omitzero"`
	// ValueInputOption: How the input data should be interpreted.
	ValueInputOption string `json:"value_input_option"`
	// IncludeValuesInResponse: Determines if the update response should include the values of the cells that were updated.
	IncludeValuesInResponse *bool `json:"include_values_in_response,omitzero"`
	// ResponseValueRenderOption: Determines how values in the response should be rendered.
	ResponseValueRenderOption string `json:"response_value_render_option,omitzero"`
	// ResponseDatetimeRenderOption: Determines how dates, times, and durations in the response should be rendered.
	ResponseDatetimeRenderOption string `json:"response_datetime_render_option,omitzero"`
}

// UpdateValues executes GOOGLESHEETS_VALUES_UPDATE (Update spreadsheet values).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateValues(ctx context.Context, in UpdateValuesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Range) == "" {
		return ToolResult{}, nil, errors.New("sheets: range is required")
	}
	if in.Values == nil {
		return ToolResult{}, nil, errors.New("sheets: values is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	if strings.TrimSpace(in.ValueInputOption) == "" {
		return ToolResult{}, nil, errors.New("sheets: value_input_option is required")
	}
	return c.execute(ctx, SlugUpdateValues, in)
}

// UpdateValuesBatchParams holds input parameters for [Client.UpdateValuesBatch] (GOOGLESHEETS_UPDATE_VALUES_BATCH).
type UpdateValuesBatchParams struct {
	// Data: The new values to apply to the spreadsheet.
	Data []json.RawMessage `json:"data"`
	// SpreadsheetID: The ID of the spreadsheet to update.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ValueInputOption: How the input data should be interpreted.
	ValueInputOption string `json:"valueInputOption"`
	// IncludeValuesInResponse: Determines if the update response should include the values of the cells that were updated.
	IncludeValuesInResponse *bool `json:"includeValuesInResponse,omitzero"`
	// ResponseValueRenderOption: Determines how values in the response should be rendered.
	ResponseValueRenderOption string `json:"responseValueRenderOption,omitzero"`
	// ResponseDateTimeRenderOption: Determines how dates, times, and durations in the response should be rendered.
	ResponseDateTimeRenderOption string `json:"responseDateTimeRenderOption,omitzero"`
}

// UpdateValuesBatch executes GOOGLESHEETS_UPDATE_VALUES_BATCH (Batch update spreadsheet values).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateValuesBatch(ctx context.Context, in UpdateValuesBatchParams) (ToolResult, *composio.Response, error) {
	if in.Data == nil {
		return ToolResult{}, nil, errors.New("sheets: data is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheet_id is required")
	}
	if strings.TrimSpace(in.ValueInputOption) == "" {
		return ToolResult{}, nil, errors.New("sheets: valueInputOption is required")
	}
	return c.execute(ctx, SlugUpdateValuesBatch, in)
}

// UpsertRowsParams holds input parameters for [Client.UpsertRows] (GOOGLESHEETS_UPSERT_ROWS).
type UpsertRowsParams struct {
	// Rows: 2D array of data rows to upsert.
	Rows []json.RawMessage `json:"rows"`
	// Headers: List of column names for the data.
	Headers []json.RawMessage `json:"headers,omitzero"`
	// KeyColumn: The column NAME (header text) to use as unique identifier for matching rows.
	KeyColumn string `json:"keyColumn,omitzero"`
	// SheetName: The name of the sheet/tab within the spreadsheet.
	SheetName string `json:"sheetName"`
	// StrictMode: Controls how rows with mismatched column counts are handled.
	StrictMode *bool `json:"strictMode,omitzero"`
	// TableStart: Cell where the table starts (where headers are located).
	TableStart string `json:"tableStart,omitzero"`
	// SpreadsheetID: The ID of the spreadsheet.
	SpreadsheetID string `json:"spreadsheetId"`
	// KeyColumnIndex: The 0-based column index to use as unique identifier for matching rows.
	KeyColumnIndex string `json:"key_column_index,omitzero"`
	// NormalizationMessage: Internal field to track input normalization (e.g., row truncation).
	NormalizationMessage string `json:"normalization_message,omitzero"`
}

// UpsertRows executes GOOGLESHEETS_UPSERT_ROWS (Upsert Rows (Smart Update/Insert)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpsertRows(ctx context.Context, in UpsertRowsParams) (ToolResult, *composio.Response, error) {
	if in.Rows == nil {
		return ToolResult{}, nil, errors.New("sheets: rows is required")
	}
	if strings.TrimSpace(in.SheetName) == "" {
		return ToolResult{}, nil, errors.New("sheets: sheetName is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("sheets: spreadsheetId is required")
	}
	return c.execute(ctx, SlugUpsertRows, in)
}
