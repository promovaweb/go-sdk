# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/google-sheets`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 70 tipo(s), 5 função(ões), 67 método(s), 67 constante(s), 4 variável(is)

## Pacote `sheets`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
```

Package sheets provides a typed Go client for the Composio Google Sheets
toolkit actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].

A Composio account, API key, and a connected Google Sheets account are required.

# Quick Start

Use [NewClientFromEnv] to create both the Composio base connection and the
Google Sheets client from environment variables, or pass an existing
[*composio.Client] to [NewClient] when sharing one Composio connection
across multiple toolkits.

# Pinned Toolkit Version

By default, every call pins [DefaultVersion] ("20261224_00"). Use
[WithVersion] or COMPOSIO_GOOGLESHEETS_VERSION to override the toolkit version.

# Errors and Safety

Upstream Google Sheets API failures returned through Composio are wrapped in
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
while Composio platform failures remain [*composio.ToolExecutionError]
(matching [composio.ErrToolExecution]). Write and destructive actions are
never retried automatically.

### Constantes

- `DefaultVersion` = `"20261224_00"`: DefaultVersion is the pinned Composio Google Sheets toolkit version used by
- `InsertDataInsertRows` = `"INSERT_ROWS"`: InsertDataInsertRows inserts new rows for appended data instead of
- `InsertDataOverwrite` = `"OVERWRITE"`: InsertDataOverwrite overwrites cells below the detected table.
- `SlugAddSheet` = `"GOOGLESHEETS_ADD_SHEET"`: SlugAddSheet is the Composio tool slug for Add Sheet to Existing Spreadsheet.
- `SlugAggregateColumnData` = `"GOOGLESHEETS_AGGREGATE_COLUMN_DATA"`: SlugAggregateColumnData is the Composio tool slug for Aggregate Column Data.
- `SlugAppendDimension` = `"GOOGLESHEETS_APPEND_DIMENSION"`: SlugAppendDimension is the Composio tool slug for Append Dimension.
- `SlugAppendValues` = `"GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND"`: SlugAppendValues is the Composio tool slug for Append Values to Spreadsheet.
- `SlugAutoResizeDimensions` = `"GOOGLESHEETS_AUTO_RESIZE_DIMENSIONS"`: SlugAutoResizeDimensions is the Composio tool slug for Auto-Resize Rows or Columns.
- `SlugBatchClearValues` = `"GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_CLEAR"`: SlugBatchClearValues is the Composio tool slug for Batch Clear Spreadsheet Values.
- `SlugBatchClearValuesByDataFilter` = `"GOOGLESHEETS_BATCH_CLEAR_VALUES_BY_DATA_FILTER"`: SlugBatchClearValuesByDataFilter is the Composio tool slug for Batch Clear Values By Data Filter.
- `SlugBatchGet` = `"GOOGLESHEETS_BATCH_GET"`: SlugBatchGet is the Composio tool slug for Batch get spreadsheet.
- `SlugBatchGetValuesByDataFilter` = `"GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_GET_BY_DATA_FILTER"`: SlugBatchGetValuesByDataFilter is the Composio tool slug for Batch Get Spreadsheet Values by Data Filter.
- `SlugBatchUpdate` = `"GOOGLESHEETS_BATCH_UPDATE"`: SlugBatchUpdate is the Composio tool slug for Batch update spreadsheet (Deprecated).
- `SlugBatchUpdateValuesByDataFilter` = `"GOOGLESHEETS_BATCH_UPDATE_VALUES_BY_DATA_FILTER"`: SlugBatchUpdateValuesByDataFilter is the Composio tool slug for Batch Update Values by Data Filter.
- `SlugClearBasicFilter` = `"GOOGLESHEETS_CLEAR_BASIC_FILTER"`: SlugClearBasicFilter is the Composio tool slug for Clear Basic Filter.
- `SlugClearValues` = `"GOOGLESHEETS_CLEAR_VALUES"`: SlugClearValues is the Composio tool slug for Clear spreadsheet values.
- `SlugCopySheetTo` = `"GOOGLESHEETS_SPREADSHEETS_SHEETS_COPY_TO"`: SlugCopySheetTo is the Composio tool slug for Copy Sheet to Another Spreadsheet.
- `SlugCreateChart` = `"GOOGLESHEETS_CREATE_CHART"`: SlugCreateChart is the Composio tool slug for Create Chart in Google Sheets.
- `SlugCreateColumn` = `"GOOGLESHEETS_CREATE_SPREADSHEET_COLUMN"`: SlugCreateColumn is the Composio tool slug for Create spreadsheet column.
- `SlugCreateRow` = `"GOOGLESHEETS_CREATE_SPREADSHEET_ROW"`: SlugCreateRow is the Composio tool slug for Create spreadsheet row.
- `SlugCreateSpreadsheet` = `"GOOGLESHEETS_CREATE_GOOGLE_SHEET1"`: SlugCreateSpreadsheet is the Composio tool slug for Create a Google Sheet.
- `SlugDeleteChart` = `"GOOGLESHEETS_DELETE_CHART"`: SlugDeleteChart is the Composio tool slug for Delete Chart from Google Sheets.
- `SlugDeleteDimension` = `"GOOGLESHEETS_DELETE_DIMENSION"`: SlugDeleteDimension is the Composio tool slug for Delete Dimension (Rows/Columns).
- `SlugDeleteSheet` = `"GOOGLESHEETS_DELETE_SHEET"`: SlugDeleteSheet is the Composio tool slug for Delete Sheet.
- `SlugExecuteSQL` = `"GOOGLESHEETS_EXECUTE_SQL"`: SlugExecuteSQL is the Composio tool slug for Execute SQL on Spreadsheet.
- `SlugExportDriveFile` = `"GOOGLESHEETS_EXPORT_DRIVE_FILE"`: SlugExportDriveFile is the Composio tool slug for Export Drive Spreadsheet.
- `SlugExportSheetAsPDF` = `"GOOGLESHEETS_EXPORT_SHEET_AS_PDF"`: SlugExportSheetAsPDF is the Composio tool slug for Export Sheet as PDF.
- `SlugFindReplace` = `"GOOGLESHEETS_FIND_REPLACE"`: SlugFindReplace is the Composio tool slug for Find and Replace in Spreadsheet.
- `SlugFindWorksheetByTitle` = `"GOOGLESHEETS_FIND_WORKSHEET_BY_TITLE"`: SlugFindWorksheetByTitle is the Composio tool slug for Find worksheet by title (Deprecated).
- `SlugFormatCell` = `"GOOGLESHEETS_FORMAT_CELL"`: SlugFormatCell is the Composio tool slug for Format cell.
- `SlugGetBatchValues` = `"GOOGLESHEETS_GET_BATCH_VALUES"`: SlugGetBatchValues is the Composio tool slug for Batch Get Spreadsheet Values (Deprecated).
- `SlugGetConditionalFormatRules` = `"GOOGLESHEETS_GET_CONDITIONAL_FORMAT_RULES"`: SlugGetConditionalFormatRules is the Composio tool slug for Get conditional format rules.
- `SlugGetDataValidationRules` = `"GOOGLESHEETS_GET_DATA_VALIDATION_RULES"`: SlugGetDataValidationRules is the Composio tool slug for Get Data Validation Rules.
- `SlugGetDriveFileMetadata` = `"GOOGLESHEETS_GET_DRIVE_FILE_METADATA"`: SlugGetDriveFileMetadata is the Composio tool slug for Get Drive File Metadata.
- `SlugGetSheetNames` = `"GOOGLESHEETS_GET_SHEET_NAMES"`: SlugGetSheetNames is the Composio tool slug for Get sheet names.
- `SlugGetSpreadsheetByDataFilter` = `"GOOGLESHEETS_GET_SPREADSHEET_BY_DATA_FILTER"`: SlugGetSpreadsheetByDataFilter is the Composio tool slug for Get Spreadsheet by Data Filter.
- `SlugGetSpreadsheetInfo` = `"GOOGLESHEETS_GET_SPREADSHEET_INFO"`: SlugGetSpreadsheetInfo is the Composio tool slug for Get spreadsheet info.
- `SlugGetTableSchema` = `"GOOGLESHEETS_GET_TABLE_SCHEMA"`: SlugGetTableSchema is the Composio tool slug for Get Table Schema.
- `SlugGetValues` = `"GOOGLESHEETS_VALUES_GET"`: SlugGetValues is the Composio tool slug for Get spreadsheet values.
- `SlugInsertDimension` = `"GOOGLESHEETS_INSERT_DIMENSION"`: SlugInsertDimension is the Composio tool slug for Insert Dimension in Google Sheet.
- `SlugListCharts` = `"GOOGLESHEETS_LIST_CHARTS"`: SlugListCharts is the Composio tool slug for List Charts in Google Sheets.
- `SlugListDriveChanges` = `"GOOGLESHEETS_LIST_DRIVE_CHANGES"`: SlugListDriveChanges is the Composio tool slug for List Drive Changes.
- `SlugListTables` = `"GOOGLESHEETS_LIST_TABLES"`: SlugListTables is the Composio tool slug for List Tables in Spreadsheet.
- `SlugLookupRow` = `"GOOGLESHEETS_LOOKUP_SPREADSHEET_ROW"`: SlugLookupRow is the Composio tool slug for Look up spreadsheet row.
- `SlugMoveChart` = `"GOOGLESHEETS_MOVE_CHART"`: SlugMoveChart is the Composio tool slug for Move or Resize Chart in Google Sheets.
- `SlugMoveSpreadsheetToFolder` = `"GOOGLESHEETS_MOVE_SPREADSHEET_TO_FOLDER"`: SlugMoveSpreadsheetToFolder is the Composio tool slug for Move Spreadsheet to Folder.
- `SlugMutateConditionalFormatRules` = `"GOOGLESHEETS_MUTATE_CONDITIONAL_FORMAT_RULES"`: SlugMutateConditionalFormatRules is the Composio tool slug for Mutate conditional format rules.
- `SlugQueryTable` = `"GOOGLESHEETS_QUERY_TABLE"`: SlugQueryTable is the Composio tool slug for Query Spreadsheet Table.
- `SlugSearchDeveloperMetadata` = `"GOOGLESHEETS_SEARCH_DEVELOPER_METADATA"`: SlugSearchDeveloperMetadata is the Composio tool slug for Search Developer Metadata.
- `SlugSearchSpreadsheets` = `"GOOGLESHEETS_SEARCH_SPREADSHEETS"`: SlugSearchSpreadsheets is the Composio tool slug for Search Spreadsheets.
- `SlugSetBasicFilter` = `"GOOGLESHEETS_SET_BASIC_FILTER"`: SlugSetBasicFilter is the Composio tool slug for Set Basic Filter.
- `SlugSetDataValidationRule` = `"GOOGLESHEETS_SET_DATA_VALIDATION_RULE"`: SlugSetDataValidationRule is the Composio tool slug for Set Data Validation Rule.
- `SlugSheetFromJSON` = `"GOOGLESHEETS_SHEET_FROM_JSON"`: SlugSheetFromJSON is the Composio tool slug for Create sheet from JSON.
- `SlugSortRange` = `"GOOGLESHEETS_SORT_RANGE"`: SlugSortRange is the Composio tool slug for Sort Range.
- `SlugUpdateChart` = `"GOOGLESHEETS_UPDATE_CHART"`: SlugUpdateChart is the Composio tool slug for Update Chart in Google Sheets.
- `SlugUpdateDimensionProperties` = `"GOOGLESHEETS_UPDATE_DIMENSION_PROPERTIES"`: SlugUpdateDimensionProperties is the Composio tool slug for Update Dimension Properties (Hide/Unhide & Resize).
- `SlugUpdateSheetProperties` = `"GOOGLESHEETS_UPDATE_SHEET_PROPERTIES"`: SlugUpdateSheetProperties is the Composio tool slug for Update Sheet Properties.
- `SlugUpdateSpreadsheetProperties` = `"GOOGLESHEETS_UPDATE_SPREADSHEET_PROPERTIES"`: SlugUpdateSpreadsheetProperties is the Composio tool slug for Update Spreadsheet Properties.
- `SlugUpdateValues` = `"GOOGLESHEETS_VALUES_UPDATE"`: SlugUpdateValues is the Composio tool slug for Update spreadsheet values.
- `SlugUpdateValuesBatch` = `"GOOGLESHEETS_UPDATE_VALUES_BATCH"`: SlugUpdateValuesBatch is the Composio tool slug for Batch update spreadsheet values.
- `SlugUpsertRows` = `"GOOGLESHEETS_UPSERT_ROWS"`: SlugUpsertRows is the Composio tool slug for Upsert Rows (Smart Update/Insert).
- `ValueInputRaw` = `"RAW"`: ValueInputRaw stores values as literal strings without formula evaluation.
- `ValueInputUserEntered` = `"USER_ENTERED"`: ValueInputUserEntered parses values as if typed in the Sheets UI (formulas
- `ValueRenderFormatted` = `"FORMATTED_VALUE"`: ValueRenderFormatted returns values as displayed in the Sheets UI.
- `ValueRenderFormula` = `"FORMULA"`: ValueRenderFormula returns formula text instead of evaluated results.
- `ValueRenderUnformatted` = `"UNFORMATTED_VALUE"`: ValueRenderUnformatted returns raw numbers, booleans, and strings.
- `Version` = `"0.2.1"`: Version is the semantic version of the google-sheets-composio-sdk-go module.

### Variáveis e Erros

- `ErrCreateResultUncertain`: ErrCreateResultUncertain is returned by [Client.Create] when
- `ErrInitialDataNotWritten`: ErrInitialDataNotWritten is returned by [Client.Create] when the
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a Google Sheets tool
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by helpers such as [Client.ReadRows]

### Tipos

#### `type AddSheetParams` (struct)

```go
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
```

AddSheetParams holds input parameters for [Client.AddSheet] (GOOGLESHEETS_ADD_SHEET).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: The name for the new sheet tab.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitzero"``: Properties: Advanced GRID sheet properties such as dimensions, tab color, position, visibility, and text direction.
- `ForceUnique` (`*bool`) — tag ``json:"force_unique,omitzero"``: ForceUnique: When True (default), automatically ensures the sheet name is unique by appending a numeric suffix (e.g., '_2', '_3') if the requested...
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: REQUIRED. Cannot be empty. The ID of the target spreadsheet where the new sheet will be added. This is the long alphanumeric string in...

#### `type AggregateColumnDataParams` (struct)

```go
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
```

AggregateColumnDataParams holds input parameters for [Client.AggregateColumnData] (GOOGLESHEETS_AGGREGATE_COLUMN_DATA).

**Campos:**

- `Operation` (`string`) — tag ``json:"operation"``: Operation: The mathematical operation to perform on the target column values.
- `SheetName` (`string`) — tag ``json:"sheet_name"``: SheetName: The name of the specific sheet within the spreadsheet.
- `SearchValue` (`string`) — tag ``json:"search_value,omitzero"``: SearchValue: The exact value to search for in the search column.
- `SearchColumn` (`string`) — tag ``json:"search_column,omitzero"``: SearchColumn: The column to search in for filtering rows.
- `TargetColumn` (`string`) — tag ``json:"target_column"``: TargetColumn: The column to aggregate data from.
- `CaseSensitive` (`*bool`) — tag ``json:"case_sensitive,omitzero"``: CaseSensitive: Whether the search should be case-sensitive.
- `HasHeaderRow` (`*bool`) — tag ``json:"has_header_row,omitzero"``: HasHeaderRow: Whether the first row contains column headers.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Sheets spreadsheet.
- `PercentageTotal` (`*float64`) — tag ``json:"percentage_total,omitzero"``: PercentageTotal: For percentage operation, the total value to calculate percentage against.
- `AdditionalFilters` (`[]json.RawMessage`) — tag ``json:"additional_filters,omitzero"``: AdditionalFilters: Extra column=value conditions applied with AND logic on top of search_column/search_value.

#### `type AppendDimensionParams` (struct)

```go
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
```

AppendDimensionParams holds input parameters for [Client.AppendDimension] (GOOGLESHEETS_APPEND_DIMENSION).

**Campos:**

- `Length` (`int64`) — tag ``json:"length"``: Length: The number of rows or columns to append.
- `SheetID` (`int64`) — tag ``json:"sheet_id"``: SheetID: The numeric ID of the sheet (not the sheet name).
- `Dimension` (`string`) — tag ``json:"dimension"``: Dimension: Specifies whether to append rows or columns.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the spreadsheet.
- `ResponseRanges` (`[]json.RawMessage`) — tag ``json:"response_ranges,omitzero"``: ResponseRanges: Limits the ranges of the spreadsheet to include in the response.
- `ResponseIncludeGridData` (`*bool`) — tag ``json:"response_include_grid_data,omitzero"``: ResponseIncludeGridData: True if grid data should be included in the response (if includeSpreadsheetInResponse is true).
- `IncludeSpreadsheetInResponse` (`*bool`) — tag ``json:"include_spreadsheet_in_response,omitzero"``: IncludeSpreadsheetInResponse: True if the updated spreadsheet should be included in the response.

#### `type AppendRowsRequest` (struct)

```go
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
```

AppendRowsRequest configures [Client.AppendRows].

**Campos:**

- `SpreadsheetID` (`string`): SpreadsheetID is the Google Spreadsheet identifier.
- `Range` (`string`): Range is the sheet-qualified A1 range (for example, "'Sales'!A:D").
- `Rows` (`[][]any`): Rows holds the 2D rows to append. Empty slices are rejected.
- `ValueInputOption` (`string`): ValueInputOption controls how values are interpreted. Defaults to
- `InsertDataOption` (`string`): InsertDataOption controls whether rows are inserted or overwritten.

#### `type AppendRowsResult` (struct)

```go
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
```

AppendRowsResult holds the recognized update metadata and original payload
returned by [Client.AppendRows].

**Campos:**

- `SpreadsheetID` (`string`): SpreadsheetID is the spreadsheet identifier reported by the response.
- `TableRange` (`string`): TableRange is the range of the table that rows were appended to.
- `UpdatedRange` (`string`): UpdatedRange is the A1 range covering the appended cells.
- `UpdatedRows` (`int`): UpdatedRows is the number of appended rows reported by Google Sheets.
- `UpdatedColumns` (`int`): UpdatedColumns is the number of updated columns reported by Google Sheets.
- `UpdatedCells` (`int`): UpdatedCells is the number of updated cells reported by Google Sheets.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the original JSON data payload returned by the tool.

#### `type AppendValuesParams` (struct)

```go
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
```

AppendValuesParams holds input parameters for [Client.AppendValues] (GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND).

**Campos:**

- `Range` (`string`) — tag ``json:"range"``: Range: A1 notation range used to locate a logical table.
- `Values` (`[]json.RawMessage`) — tag ``json:"values"``: Values: 2D array of values to append.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheetId"``: SpreadsheetID: The spreadsheet ID (typically 44 characters containing letters, numbers, hyphens, and underscores).
- `MajorDimension` (`string`) — tag ``json:"majorDimension,omitzero"``: MajorDimension: How to interpret the 2D values array.
- `InsertDataOption` (`string`) — tag ``json:"insertDataOption,omitzero"``: InsertDataOption: How the input data should be inserted.
- `ValueInputOption` (`string`) — tag ``json:"valueInputOption"``: ValueInputOption: How the input data should be interpreted.
- `IncludeValuesInResponse` (`*bool`) — tag ``json:"includeValuesInResponse,omitzero"``: IncludeValuesInResponse: Determines if the update response should include the values of the cells that were appended.
- `ResponseValueRenderOption` (`string`) — tag ``json:"responseValueRenderOption,omitzero"``: ResponseValueRenderOption: Determines how values in the response should be rendered.
- `ResponseDateTimeRenderOption` (`string`) — tag ``json:"responseDateTimeRenderOption,omitzero"``: ResponseDateTimeRenderOption: Determines how dates, times, and durations in the response should be rendered.

#### `type AutoResizeDimensionsParams` (struct)

```go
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
```

AutoResizeDimensionsParams holds input parameters for [Client.AutoResizeDimensions] (GOOGLESHEETS_AUTO_RESIZE_DIMENSIONS).

**Campos:**

- `SheetID` (`*int64`) — tag ``json:"sheet_id,omitzero"``: SheetID: The numeric ID of the sheet to resize.
- `Dimension` (`string`) — tag ``json:"dimension"``: Dimension: The dimension to auto-resize.
- `EndIndex` (`int64`) — tag ``json:"end_index"``: EndIndex: The zero-based end index of the dimension range to resize (exclusive).
- `SheetName` (`string`) — tag ``json:"sheet_name,omitzero"``: SheetName: The name of the sheet to resize.
- `StartIndex` (`int64`) — tag ``json:"start_index"``: StartIndex: The zero-based start index of the dimension range to resize (inclusive).
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the spreadsheet containing the sheet to resize.

#### `type BatchClearValuesByDataFilterParams` (struct)

```go
type BatchClearValuesByDataFilterParams struct {
	// DataFilters: The DataFilters used to determine which ranges to clear.
	DataFilters []json.RawMessage `json:"dataFilters"`
	// SpreadsheetID: The ID of the spreadsheet to update.
	SpreadsheetID string `json:"spreadsheetId"`
}
```

BatchClearValuesByDataFilterParams holds input parameters for [Client.BatchClearValuesByDataFilter] (GOOGLESHEETS_BATCH_CLEAR_VALUES_BY_DATA_FILTER).

**Campos:**

- `DataFilters` (`[]json.RawMessage`) — tag ``json:"dataFilters"``: DataFilters: The DataFilters used to determine which ranges to clear.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheetId"``: SpreadsheetID: The ID of the spreadsheet to update.

#### `type BatchClearValuesParams` (struct)

```go
type BatchClearValuesParams struct {
	// Ranges: The ranges to clear, in A1 notation (e.g., 'Sheet1!A1:B2') or R1C1 notation.
	Ranges []json.RawMessage `json:"ranges"`
	// SpreadsheetID: The ID of the spreadsheet to update.
	SpreadsheetID string `json:"spreadsheet_id"`
}
```

BatchClearValuesParams holds input parameters for [Client.BatchClearValues] (GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_CLEAR).

**Campos:**

- `Ranges` (`[]json.RawMessage`) — tag ``json:"ranges"``: Ranges: The ranges to clear, in A1 notation (e.g., 'Sheet1!A1:B2') or R1C1 notation.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the spreadsheet to update.

#### `type BatchGetParams` (struct)

```go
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
```

BatchGetParams holds input parameters for [Client.BatchGet] (GOOGLESHEETS_BATCH_GET).

**Campos:**

- `Ranges` (`[]json.RawMessage`) — tag ``json:"ranges,omitzero"``: Ranges: A list of cell ranges in A1 notation from which to retrieve data.
- `MajorDimension` (`string`) — tag ``json:"majorDimension,omitzero"``: MajorDimension: The major dimension for organizing data in results.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Spreadsheet from which data will be retrieved.
- `ValueRenderOption` (`string`) — tag ``json:"valueRenderOption,omitzero"``: ValueRenderOption: How values should be rendered in the output.
- `DateTimeRenderOption` (`string`) — tag ``json:"dateTimeRenderOption,omitzero"``: DateTimeRenderOption: How dates and times should be rendered in the output.
- `EmptyStringsFiltered` (`*bool`) — tag ``json:"empty_strings_filtered,omitzero"``: EmptyStringsFiltered: Indicates whether empty strings were filtered from the response.

#### `type BatchGetValuesByDataFilterParams` (struct)

```go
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
```

BatchGetValuesByDataFilterParams holds input parameters for [Client.BatchGetValuesByDataFilter] (GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_GET_BY_DATA_FILTER).

**Campos:**

- `DataFilters` (`[]json.RawMessage`) — tag ``json:"dataFilters"``: DataFilters: Required. An array of data filter objects used to match ranges of values to retrieve. Each filter can specify either 'a1Range' (e.g.,...
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheetId"``: SpreadsheetID: The ID of the spreadsheet to retrieve data from.
- `MajorDimension` (`string`) — tag ``json:"majorDimension,omitzero"``: MajorDimension: The major dimension that results should use.
- `ValueRenderOption` (`string`) — tag ``json:"valueRenderOption,omitzero"``: ValueRenderOption: How values should be represented in the output.
- `DateTimeRenderOption` (`string`) — tag ``json:"dateTimeRenderOption,omitzero"``: DateTimeRenderOption: How dates, times, and durations should be represented in the output.

#### `type BatchUpdateParams` (struct)

```go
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
```

BatchUpdateParams holds input parameters for [Client.BatchUpdate] (GOOGLESHEETS_BATCH_UPDATE).

**Campos:**

- `Values` (`[]json.RawMessage`) — tag ``json:"values"``: Values: A 2D array of cell values where each inner array represents a row.
- `SheetName` (`string`) — tag ``json:"sheet_name"``: SheetName: The name of the specific sheet (tab) within the spreadsheet to update (required, separate from cell reference).
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Sheets spreadsheet to be updated.
- `ValueInputOption` (`string`) — tag ``json:"value_input_option,omitzero"``: ValueInputOption: How input data should be interpreted.
- `FirstCellLocation` (`string`) — tag ``json:"first_cell_location,omitzero"``: FirstCellLocation: The starting cell for the update range, specified as a single cell in A1 notation WITHOUT sheet prefix (e.g., 'A1', 'B2', 'AA931').
- `IncludeValuesInResponse` (`*bool`) — tag ``json:"include_values_in_response,omitzero"``: IncludeValuesInResponse: If set to True, the response will include the updated values in the 'spreadsheet.responses[].updatedData' field.

#### `type BatchUpdateValuesByDataFilterParams` (struct)

```go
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
```

BatchUpdateValuesByDataFilterParams holds input parameters for [Client.BatchUpdateValuesByDataFilter] (GOOGLESHEETS_BATCH_UPDATE_VALUES_BY_DATA_FILTER).

**Campos:**

- `Data` (`[]json.RawMessage`) — tag ``json:"data"``: Data: The new values to apply to the spreadsheet.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheetId"``: SpreadsheetID: The ID of the spreadsheet to update.
- `ValueInputOption` (`string`) — tag ``json:"valueInputOption"``: ValueInputOption: How the input data should be interpreted.
- `IncludeValuesInResponse` (`*bool`) — tag ``json:"includeValuesInResponse,omitzero"``: IncludeValuesInResponse: Determines if the update response should include the values of the cells that were updated.
- `ResponseValueRenderOption` (`string`) — tag ``json:"responseValueRenderOption,omitzero"``: ResponseValueRenderOption: Determines how values in the response should be rendered.
- `ResponseDateTimeRenderOption` (`string`) — tag ``json:"responseDateTimeRenderOption,omitzero"``: ResponseDateTimeRenderOption: Determines how dates, times, and durations in the response should be rendered.

#### `type ClearBasicFilterParams` (struct)

```go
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
```

ClearBasicFilterParams holds input parameters for [Client.ClearBasicFilter] (GOOGLESHEETS_CLEAR_BASIC_FILTER).

**Campos:**

- `SheetID` (`int64`) — tag ``json:"sheet_id"``: SheetID: The ID of the sheet on which the basic filter should be cleared.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the spreadsheet.
- `ResponseRanges` (`[]json.RawMessage`) — tag ``json:"response_ranges,omitzero"``: ResponseRanges: Limits the ranges included in the response spreadsheet.
- `ResponseIncludeGridData` (`*bool`) — tag ``json:"response_include_grid_data,omitzero"``: ResponseIncludeGridData: True if grid data should be returned in the response.
- `IncludeSpreadsheetInResponse` (`*bool`) — tag ``json:"include_spreadsheet_in_response,omitzero"``: IncludeSpreadsheetInResponse: Determines if the update response should include the spreadsheet resource.

#### `type ClearValuesParams` (struct)

```go
type ClearValuesParams struct {
	// Range: The A1 notation of the range to clear values from (e.g., 'Sheet1!A1:B2', 'MySheet!C:C', or 'A1:D5').
	Range string `json:"range"`
	// SpreadsheetID: The unique identifier of the Google Spreadsheet from which to clear values.
	SpreadsheetID string `json:"spreadsheet_id"`
}
```

ClearValuesParams holds input parameters for [Client.ClearValues] (GOOGLESHEETS_CLEAR_VALUES).

**Campos:**

- `Range` (`string`) — tag ``json:"range"``: Range: The A1 notation of the range to clear values from (e.g., 'Sheet1!A1:B2', 'MySheet!C:C', or 'A1:D5').
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Spreadsheet from which to clear values.

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Google Sheets toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
}
```

Client executes typed Google Sheets toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed Google Sheets [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured Google Sheets [Client].

It also reads optional Google Sheets defaults from
COMPOSIO_GOOGLESHEETS_CONNECTED_ACCOUNT_ID, COMPOSIO_GOOGLESHEETS_USER_ID, and
COMPOSIO_GOOGLESHEETS_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) AddSheet(ctx context.Context, in AddSheetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddSheetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddSheet executes GOOGLESHEETS_ADD_SHEET (Add Sheet to Existing Spreadsheet).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AggregateColumnData(ctx context.Context, in AggregateColumnDataParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AggregateColumnDataParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AggregateColumnData executes GOOGLESHEETS_AGGREGATE_COLUMN_DATA (Aggregate Column Data).

```go
func (c *Client) AppendDimension(ctx context.Context, in AppendDimensionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AppendDimensionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AppendDimension executes GOOGLESHEETS_APPEND_DIMENSION (Append Dimension).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AppendRows(ctx context.Context, req AppendRowsRequest) (AppendRowsResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req AppendRowsRequest`
- **Retornos:** `AppendRowsResult`, `error`

AppendRows appends one or more rows via GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND.

Values are sent with [ValueInputRaw] by default; set [ValueInputUserEntered]
explicitly when formulas or date parsing are intended. This write operation
is never retried automatically.

```go
func (c *Client) AppendValues(ctx context.Context, in AppendValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AppendValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AppendValues executes GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND (Append Values to Spreadsheet).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AutoResizeDimensions(ctx context.Context, in AutoResizeDimensionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AutoResizeDimensionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AutoResizeDimensions executes GOOGLESHEETS_AUTO_RESIZE_DIMENSIONS (Auto-Resize Rows or Columns).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) BatchClearValues(ctx context.Context, in BatchClearValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchClearValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchClearValues executes GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_CLEAR (Batch Clear Spreadsheet Values).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) BatchClearValuesByDataFilter(ctx context.Context, in BatchClearValuesByDataFilterParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchClearValuesByDataFilterParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchClearValuesByDataFilter executes GOOGLESHEETS_BATCH_CLEAR_VALUES_BY_DATA_FILTER (Batch Clear Values By Data Filter).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) BatchGet(ctx context.Context, in BatchGetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchGetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchGet executes GOOGLESHEETS_BATCH_GET (Batch get spreadsheet).

```go
func (c *Client) BatchGetValuesByDataFilter(ctx context.Context, in BatchGetValuesByDataFilterParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchGetValuesByDataFilterParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchGetValuesByDataFilter executes GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_GET_BY_DATA_FILTER (Batch Get Spreadsheet Values by Data Filter).

```go
func (c *Client) BatchUpdate(ctx context.Context, in BatchUpdateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchUpdateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchUpdate executes GOOGLESHEETS_BATCH_UPDATE (Batch update spreadsheet (Deprecated)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) BatchUpdateValuesByDataFilter(ctx context.Context, in BatchUpdateValuesByDataFilterParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchUpdateValuesByDataFilterParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchUpdateValuesByDataFilter executes GOOGLESHEETS_BATCH_UPDATE_VALUES_BY_DATA_FILTER (Batch Update Values by Data Filter).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ClearBasicFilter(ctx context.Context, in ClearBasicFilterParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ClearBasicFilterParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ClearBasicFilter executes GOOGLESHEETS_CLEAR_BASIC_FILTER (Clear Basic Filter).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ClearValues(ctx context.Context, in ClearValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ClearValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ClearValues executes GOOGLESHEETS_CLEAR_VALUES (Clear spreadsheet values).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CopySheetTo(ctx context.Context, in CopySheetToParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CopySheetToParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CopySheetTo executes GOOGLESHEETS_SPREADSHEETS_SHEETS_COPY_TO (Copy Sheet to Another Spreadsheet).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) Create(ctx context.Context, req CreateRequest) (CreateResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req CreateRequest`
- **Retornos:** `CreateResult`, `error`

Create creates a new Google Spreadsheet via GOOGLESHEETS_CREATE_GOOGLE_SHEET1
and, when Headers or Rows are provided, writes them starting at A1 of the
first worksheet returned by the creation response (never assuming "Sheet1").

If the creation succeeds without returning a spreadsheet_id, Create returns
[ErrCreateResultUncertain] with LogID and Raw populated; check Google Drive
before retrying. If writing initial data cannot proceed (missing first sheet
name) or fails, Create returns the partial [CreateResult] containing
SpreadsheetID alongside an error matching [ErrInitialDataNotWritten] (and the
underlying error when the write failed), and never retries automatically.

```go
func (c *Client) CreateChart(ctx context.Context, in CreateChartParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateChartParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateChart executes GOOGLESHEETS_CREATE_CHART (Create Chart in Google Sheets).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateColumn(ctx context.Context, in CreateColumnParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateColumnParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateColumn executes GOOGLESHEETS_CREATE_SPREADSHEET_COLUMN (Create spreadsheet column).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateRow(ctx context.Context, in CreateRowParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateRowParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateRow executes GOOGLESHEETS_CREATE_SPREADSHEET_ROW (Create spreadsheet row).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateSpreadsheet(ctx context.Context, in CreateSpreadsheetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateSpreadsheetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateSpreadsheet executes GOOGLESHEETS_CREATE_GOOGLE_SHEET1 (Create a Google Sheet).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteChart(ctx context.Context, in DeleteChartParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteChartParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteChart executes GOOGLESHEETS_DELETE_CHART (Delete Chart from Google Sheets).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteDimension(ctx context.Context, in DeleteDimensionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteDimensionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteDimension executes GOOGLESHEETS_DELETE_DIMENSION (Delete Dimension (Rows/Columns)).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteSheet(ctx context.Context, in DeleteSheetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteSheetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteSheet executes GOOGLESHEETS_DELETE_SHEET (Delete Sheet).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ExecuteSQL(ctx context.Context, in ExecuteSQLParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExecuteSQLParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ExecuteSQL executes GOOGLESHEETS_EXECUTE_SQL (Execute SQL on Spreadsheet).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) ExportDriveFile(ctx context.Context, in ExportDriveFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExportDriveFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ExportDriveFile executes GOOGLESHEETS_EXPORT_DRIVE_FILE (Export Drive Spreadsheet).

```go
func (c *Client) ExportSheetAsPDF(ctx context.Context, in ExportSheetAsPDFParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExportSheetAsPDFParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ExportSheetAsPDF executes GOOGLESHEETS_EXPORT_SHEET_AS_PDF (Export Sheet as PDF).

```go
func (c *Client) FindReplace(ctx context.Context, in FindReplaceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FindReplaceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FindReplace executes GOOGLESHEETS_FIND_REPLACE (Find and Replace in Spreadsheet).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) FindWorksheetByTitle(ctx context.Context, in FindWorksheetByTitleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FindWorksheetByTitleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FindWorksheetByTitle executes GOOGLESHEETS_FIND_WORKSHEET_BY_TITLE (Find worksheet by title (Deprecated)).

Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) FormatCell(ctx context.Context, in FormatCellParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FormatCellParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FormatCell executes GOOGLESHEETS_FORMAT_CELL (Format cell).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) GetBatchValues(ctx context.Context, in GetBatchValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBatchValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBatchValues executes GOOGLESHEETS_GET_BATCH_VALUES (Batch Get Spreadsheet Values (Deprecated)).

Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) GetConditionalFormatRules(ctx context.Context, in GetConditionalFormatRulesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetConditionalFormatRulesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetConditionalFormatRules executes GOOGLESHEETS_GET_CONDITIONAL_FORMAT_RULES (Get conditional format rules).

```go
func (c *Client) GetDataValidationRules(ctx context.Context, in GetDataValidationRulesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetDataValidationRulesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetDataValidationRules executes GOOGLESHEETS_GET_DATA_VALIDATION_RULES (Get Data Validation Rules).

```go
func (c *Client) GetDriveFileMetadata(ctx context.Context, in GetDriveFileMetadataParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetDriveFileMetadataParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetDriveFileMetadata executes GOOGLESHEETS_GET_DRIVE_FILE_METADATA (Get Drive File Metadata).

```go
func (c *Client) GetSheetNames(ctx context.Context, in GetSheetNamesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetSheetNamesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSheetNames executes GOOGLESHEETS_GET_SHEET_NAMES (Get sheet names).

```go
func (c *Client) GetSpreadsheetByDataFilter(ctx context.Context, in GetSpreadsheetByDataFilterParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetSpreadsheetByDataFilterParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSpreadsheetByDataFilter executes GOOGLESHEETS_GET_SPREADSHEET_BY_DATA_FILTER (Get Spreadsheet by Data Filter).

```go
func (c *Client) GetSpreadsheetInfo(ctx context.Context, in GetSpreadsheetInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetSpreadsheetInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSpreadsheetInfo executes GOOGLESHEETS_GET_SPREADSHEET_INFO (Get spreadsheet info).

```go
func (c *Client) GetTableSchema(ctx context.Context, in GetTableSchemaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetTableSchemaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetTableSchema executes GOOGLESHEETS_GET_TABLE_SCHEMA (Get Table Schema).

Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) GetValues(ctx context.Context, in GetValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetValues executes GOOGLESHEETS_VALUES_GET (Get spreadsheet values).

```go
func (c *Client) InsertDimension(ctx context.Context, in InsertDimensionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertDimensionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertDimension executes GOOGLESHEETS_INSERT_DIMENSION (Insert Dimension in Google Sheet).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ListCharts(ctx context.Context, in ListChartsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListChartsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCharts executes GOOGLESHEETS_LIST_CHARTS (List Charts in Google Sheets).

```go
func (c *Client) ListDriveChanges(ctx context.Context, in ListDriveChangesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListDriveChangesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListDriveChanges executes GOOGLESHEETS_LIST_DRIVE_CHANGES (List Drive Changes).

```go
func (c *Client) ListTables(ctx context.Context, in ListTablesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListTablesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListTables executes GOOGLESHEETS_LIST_TABLES (List Tables in Spreadsheet).

Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) LookupRow(ctx context.Context, in LookupRowParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in LookupRowParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

LookupRow executes GOOGLESHEETS_LOOKUP_SPREADSHEET_ROW (Look up spreadsheet row).

```go
func (c *Client) MoveChart(ctx context.Context, in MoveChartParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MoveChartParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MoveChart executes GOOGLESHEETS_MOVE_CHART (Move or Resize Chart in Google Sheets).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) MoveSpreadsheetToFolder(ctx context.Context, in MoveSpreadsheetToFolderParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MoveSpreadsheetToFolderParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MoveSpreadsheetToFolder executes GOOGLESHEETS_MOVE_SPREADSHEET_TO_FOLDER (Move Spreadsheet to Folder).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) MutateConditionalFormatRules(ctx context.Context, in MutateConditionalFormatRulesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MutateConditionalFormatRulesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MutateConditionalFormatRules executes GOOGLESHEETS_MUTATE_CONDITIONAL_FORMAT_RULES (Mutate conditional format rules).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) QueryTable(ctx context.Context, in QueryTableParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in QueryTableParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

QueryTable executes GOOGLESHEETS_QUERY_TABLE (Query Spreadsheet Table).

```go
func (c *Client) ReadRows(ctx context.Context, req ReadRowsRequest) (ReadRowsResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ReadRowsRequest`
- **Retornos:** `ReadRowsResult`, `error`

ReadRows reads a range via GOOGLESHEETS_VALUES_GET and maps each row after
the first to its corresponding column header.

A recognized Google Sheets response with no values (an empty range) returns
an empty [ReadRowsResult] and a nil error. An unrecognized payload returns
an error matching [ErrUnrecognizedResponse] with LogID and Raw populated.
Cell contents are preserved verbatim without trimming whitespace.

```go
func (c *Client) SearchDeveloperMetadata(ctx context.Context, in SearchDeveloperMetadataParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchDeveloperMetadataParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchDeveloperMetadata executes GOOGLESHEETS_SEARCH_DEVELOPER_METADATA (Search Developer Metadata).

```go
func (c *Client) SearchSpreadsheets(ctx context.Context, in SearchSpreadsheetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchSpreadsheetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchSpreadsheets executes GOOGLESHEETS_SEARCH_SPREADSHEETS (Search Spreadsheets).

```go
func (c *Client) SetBasicFilter(ctx context.Context, in SetBasicFilterParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetBasicFilterParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetBasicFilter executes GOOGLESHEETS_SET_BASIC_FILTER (Set Basic Filter).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetDataValidationRule(ctx context.Context, in SetDataValidationRuleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetDataValidationRuleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetDataValidationRule executes GOOGLESHEETS_SET_DATA_VALIDATION_RULE (Set Data Validation Rule).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SheetFromJSON(ctx context.Context, in SheetFromJSONParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SheetFromJSONParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SheetFromJSON executes GOOGLESHEETS_SHEET_FROM_JSON (Create sheet from JSON).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Google Sheets toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) SortRange(ctx context.Context, in SortRangeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SortRangeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SortRange executes GOOGLESHEETS_SORT_RANGE (Sort Range).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateChart(ctx context.Context, in UpdateChartParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateChartParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateChart executes GOOGLESHEETS_UPDATE_CHART (Update Chart in Google Sheets).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateDimensionProperties(ctx context.Context, in UpdateDimensionPropertiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateDimensionPropertiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateDimensionProperties executes GOOGLESHEETS_UPDATE_DIMENSION_PROPERTIES (Update Dimension Properties (Hide/Unhide & Resize)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateRange(ctx context.Context, req UpdateRangeRequest) (UpdateRangeResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req UpdateRangeRequest`
- **Retornos:** `UpdateRangeResult`, `error`

UpdateRange writes values to a specific cell or range via
GOOGLESHEETS_VALUES_UPDATE.

Values are sent with [ValueInputRaw] by default; set [ValueInputUserEntered]
explicitly when formulas or date parsing are intended. This write operation
is never retried automatically.

```go
func (c *Client) UpdateSheetProperties(ctx context.Context, in UpdateSheetPropertiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateSheetPropertiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateSheetProperties executes GOOGLESHEETS_UPDATE_SHEET_PROPERTIES (Update Sheet Properties).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateSpreadsheetProperties(ctx context.Context, in UpdateSpreadsheetPropertiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateSpreadsheetPropertiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateSpreadsheetProperties executes GOOGLESHEETS_UPDATE_SPREADSHEET_PROPERTIES (Update Spreadsheet Properties).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateValues(ctx context.Context, in UpdateValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateValues executes GOOGLESHEETS_VALUES_UPDATE (Update spreadsheet values).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateValuesBatch(ctx context.Context, in UpdateValuesBatchParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateValuesBatchParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateValuesBatch executes GOOGLESHEETS_UPDATE_VALUES_BATCH (Batch update spreadsheet values).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpsertRows(ctx context.Context, in UpsertRowsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpsertRowsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpsertRows executes GOOGLESHEETS_UPSERT_ROWS (Upsert Rows (Smart Update/Insert)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned Google Sheets toolkit version.

#### `type CopySheetToParams` (struct)

```go
type CopySheetToParams struct {
	// SheetID: The ID of the sheet to copy.
	SheetID int64 `json:"sheet_id"`
	// SpreadsheetID: The ID of the spreadsheet containing the sheet to copy.
	SpreadsheetID string `json:"spreadsheet_id"`
	// DestinationSpreadsheetID: The ID of the spreadsheet to copy the sheet to.
	DestinationSpreadsheetID string `json:"destination_spreadsheet_id"`
}
```

CopySheetToParams holds input parameters for [Client.CopySheetTo] (GOOGLESHEETS_SPREADSHEETS_SHEETS_COPY_TO).

**Campos:**

- `SheetID` (`int64`) — tag ``json:"sheet_id"``: SheetID: The ID of the sheet to copy.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the spreadsheet containing the sheet to copy.
- `DestinationSpreadsheetID` (`string`) — tag ``json:"destination_spreadsheet_id"``: DestinationSpreadsheetID: The ID of the spreadsheet to copy the sheet to.

#### `type CreateChartParams` (struct)

```go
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
```

CreateChartParams holds input parameters for [Client.CreateChart] (GOOGLESHEETS_CREATE_CHART).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Optional title for the chart.
- `SheetID` (`int64`) — tag ``json:"sheet_id"``: SheetID: The numeric sheetId (not the sheet name/title) of the worksheet where the chart will be created.
- `Subtitle` (`string`) — tag ``json:"subtitle,omitzero"``: Subtitle: Optional subtitle for the chart.
- `ChartSpec` (`json.RawMessage`) — tag ``json:"chart_spec,omitzero"``: ChartSpec: Optional full ChartSpec object to send to the Google Sheets API.
- `ChartType` (`string`) — tag ``json:"chart_type"``: ChartType: Type of chart to create.
- `DataRange` (`string`) — tag ``json:"data_range"``: DataRange: A single contiguous range of data for the chart in A1 notation (e.g., 'A1:C10' or 'Sheet1!B2:D20').
- `XAxisTitle` (`string`) — tag ``json:"x_axis_title,omitzero"``: XAxisTitle: Optional title for the X-axis.
- `YAxisTitle` (`string`) — tag ``json:"y_axis_title,omitzero"``: YAxisTitle: Optional title for the Y-axis.
- `BackgroundRed` (`*float64`) — tag ``json:"background_red,omitzero"``: BackgroundRed: Red component of chart background color (0.0-1.0).
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Sheets spreadsheet where the chart will be created.
- `BackgroundBlue` (`*float64`) — tag ``json:"background_blue,omitzero"``: BackgroundBlue: Blue component of chart background color (0.0-1.0).
- `LegendPosition` (`string`) — tag ``json:"legend_position,omitzero"``: LegendPosition: Position of the chart legend.
- `BackgroundGreen` (`*float64`) — tag ``json:"background_green,omitzero"``: BackgroundGreen: Green component of chart background color (0.0-1.0).

#### `type CreateColumnParams` (struct)

```go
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
```

CreateColumnParams holds input parameters for [Client.CreateColumn] (GOOGLESHEETS_CREATE_SPREADSHEET_COLUMN).

**Campos:**

- `SheetID` (`*int64`) — tag ``json:"sheet_id,omitzero"``: SheetID: The numeric identifier of the specific sheet (tab) within the spreadsheet.
- `SheetName` (`string`) — tag ``json:"sheet_name,omitzero"``: SheetName: The name (title) of the sheet/tab where the column will be added.
- `InsertIndex` (`*int64`) — tag ``json:"insert_index,omitzero"``: InsertIndex: The 0-based index at which the new column will be inserted.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Spreadsheet where the column will be created.
- `ResponseRanges` (`[]json.RawMessage`) — tag ``json:"response_ranges,omitzero"``: ResponseRanges: Limits the ranges of the spreadsheet to include in the response.
- `InheritFromBefore` (`*bool`) — tag ``json:"inherit_from_before,omitzero"``: InheritFromBefore: If true, the new column inherits properties (e.g., formatting, width) from the column immediately to its left (the preceding column).
- `ResponseIncludeGridData` (`*bool`) — tag ``json:"response_include_grid_data,omitzero"``: ResponseIncludeGridData: If true, grid data will be included in the response (only used if includeSpreadsheetInResponse is true).
- `IncludeSpreadsheetInResponse` (`*bool`) — tag ``json:"include_spreadsheet_in_response,omitzero"``: IncludeSpreadsheetInResponse: If true, the updated spreadsheet will be included in the response.

#### `type CreateRequest` (struct)

```go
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
```

CreateRequest configures [Client.Create].

**Campos:**

- `Title` (`string`): Title is the optional spreadsheet title.
- `FolderID` (`string`): FolderID is the optional Google Drive folder ID where the spreadsheet is
- `FolderName` (`string`): FolderName is the optional Google Drive folder name where the spreadsheet
- `Headers` (`[]string`): Headers is an optional first row written to the first sheet returned by
- `Rows` (`[][]any`): Rows is an optional set of initial data rows written after Headers.
- `ValueInputOption` (`string`): ValueInputOption controls how initial Headers and Rows are interpreted.

#### `type CreateResult` (struct)

```go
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
```

CreateResult holds the created spreadsheet metadata and original payload
returned by [Client.Create].

**Campos:**

- `SpreadsheetID` (`string`): SpreadsheetID is the newly created Google Spreadsheet identifier.
- `SpreadsheetURL` (`string`): SpreadsheetURL is the spreadsheet URL when returned by Google Sheets.
- `Title` (`string`): Title is the created spreadsheet title when returned by Google Sheets.
- `SheetName` (`string`): SheetName is the title of the first worksheet returned by Google Sheets.
- `UpdatedRange` (`string`): UpdatedRange is the A1 range written when Headers or Rows were supplied.
- `LogID` (`string`): LogID is the Composio execution log identifier of the creation call.
- `Raw` (`json.RawMessage`): Raw is the original JSON data payload returned by the creation call.

#### `type CreateRowParams` (struct)

```go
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
```

CreateRowParams holds input parameters for [Client.CreateRow] (GOOGLESHEETS_CREATE_SPREADSHEET_ROW).

**Campos:**

- `SheetID` (`*int64`) — tag ``json:"sheet_id,omitzero"``: SheetID: The numeric identifier of the sheet (tab) within the spreadsheet where the row will be inserted.
- `SheetName` (`string`) — tag ``json:"sheet_name,omitzero"``: SheetName: The human-readable name of the sheet (tab) within the spreadsheet where the row will be inserted (e.g., 'Sheet1').
- `InsertIndex` (`*int64`) — tag ``json:"insert_index,omitzero"``: InsertIndex: The 0-based index at which the new row should be inserted.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Spreadsheet.
- `ResponseRanges` (`[]json.RawMessage`) — tag ``json:"response_ranges,omitzero"``: ResponseRanges: Limits the ranges included in the response spreadsheet.
- `InheritFromBefore` (`*bool`) — tag ``json:"inherit_from_before,omitzero"``: InheritFromBefore: If True, the newly inserted row will inherit formatting and properties from the row immediately preceding its insertion point.
- `ResponseIncludeGridData` (`*bool`) — tag ``json:"response_include_grid_data,omitzero"``: ResponseIncludeGridData: If True, grid data will be included in the response spreadsheet.
- `IncludeSpreadsheetInResponse` (`*bool`) — tag ``json:"include_spreadsheet_in_response,omitzero"``: IncludeSpreadsheetInResponse: If True, the response will include the full updated Spreadsheet resource.

#### `type CreateSpreadsheetParams` (struct)

```go
type CreateSpreadsheetParams struct {
	// Title: The title for the new Google Sheet.
	Title string `json:"title,omitzero"`
	// FolderID: Google Drive folder ID where the spreadsheet should be created.
	FolderID string `json:"folder_id,omitzero"`
	// FolderName: Google Drive folder name where the spreadsheet should be created.
	FolderName string `json:"folder_name,omitzero"`
}
```

CreateSpreadsheetParams holds input parameters for [Client.CreateSpreadsheet] (GOOGLESHEETS_CREATE_GOOGLE_SHEET1).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: The title for the new Google Sheet.
- `FolderID` (`string`) — tag ``json:"folder_id,omitzero"``: FolderID: Google Drive folder ID where the spreadsheet should be created.
- `FolderName` (`string`) — tag ``json:"folder_name,omitzero"``: FolderName: Google Drive folder name where the spreadsheet should be created.

#### `type DeleteChartParams` (struct)

```go
type DeleteChartParams struct {
	// ChartID: The unique numeric identifier of the chart to delete (also known as objectId or chartId).
	ChartID int64 `json:"chart_id"`
	// SpreadsheetID: The unique identifier of the Google Sheets spreadsheet containing the chart to delete.
	SpreadsheetID string `json:"spreadsheet_id"`
}
```

DeleteChartParams holds input parameters for [Client.DeleteChart] (GOOGLESHEETS_DELETE_CHART).

**Campos:**

- `ChartID` (`int64`) — tag ``json:"chart_id"``: ChartID: The unique numeric identifier of the chart to delete (also known as objectId or chartId).
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Sheets spreadsheet containing the chart to delete.

#### `type DeleteDimensionParams` (struct)

```go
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
```

DeleteDimensionParams holds input parameters for [Client.DeleteDimension] (GOOGLESHEETS_DELETE_DIMENSION).

**Campos:**

- `SheetID` (`*int64`) — tag ``json:"sheet_id,omitzero"``: SheetID: The unique numeric ID of the sheet (not the index/position).
- `Dimension` (`string`) — tag ``json:"dimension,omitzero"``: Dimension: The dimension to delete (ROWS or COLUMNS).
- `EndIndex` (`*int64`) — tag ``json:"end_index,omitzero"``: EndIndex: The zero-based end index of the range to delete, exclusive.
- `SheetName` (`string`) — tag ``json:"sheet_name,omitzero"``: SheetName: The name/title of the sheet from which to delete the dimension.
- `StartIndex` (`*int64`) — tag ``json:"start_index,omitzero"``: StartIndex: The zero-based start index of the range to delete, inclusive.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the spreadsheet.
- `ResponseRanges` (`[]json.RawMessage`) — tag ``json:"response_ranges,omitzero"``: ResponseRanges: Limits the ranges of cells included in the response spreadsheet.
- `DeleteDimensionRequest` (`json.RawMessage`) — tag ``json:"delete_dimension_request,omitzero"``: DeleteDimensionRequest: The details for the delete dimension request object.
- `ResponseIncludeGridData` (`*bool`) — tag ``json:"response_include_grid_data,omitzero"``: ResponseIncludeGridData: True if grid data should be returned.
- `IncludeSpreadsheetInResponse` (`*bool`) — tag ``json:"include_spreadsheet_in_response,omitzero"``: IncludeSpreadsheetInResponse: Determines if the update response should include the spreadsheet resource.

#### `type DeleteSheetParams` (struct)

```go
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
```

DeleteSheetParams holds input parameters for [Client.DeleteSheet] (GOOGLESHEETS_DELETE_SHEET).

**Campos:**

- `SheetID` (`int64`) — tag ``json:"sheetId"``: SheetID: The ID of the sheet to delete.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheetId"``: SpreadsheetID: The ID of the spreadsheet from which to delete the sheet.
- `ResponseRanges` (`[]json.RawMessage`) — tag ``json:"responseRanges,omitzero"``: ResponseRanges: Limits which ranges are returned when includeSpreadsheetInResponse is true.
- `ResponseIncludeGridData` (`*bool`) — tag ``json:"responseIncludeGridData,omitzero"``: ResponseIncludeGridData: True if grid data should be returned in the response spreadsheet.
- `IncludeSpreadsheetInResponse` (`*bool`) — tag ``json:"includeSpreadsheetInResponse,omitzero"``: IncludeSpreadsheetInResponse: Determines if the spreadsheet resource should be returned in the response.

#### `type ExecuteSQLParams` (struct)

```go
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
```

ExecuteSQLParams holds input parameters for [Client.ExecuteSQL] (GOOGLESHEETS_EXECUTE_SQL).

**Campos:**

- `SQL` (`string`) — tag ``json:"sql"``: SQL: Complete SQL query to execute.
- `DryRun` (`*bool`) — tag ``json:"dry_run,omitzero"``: DryRun: Preview changes without applying them (for write operations).
- `DeleteMethod` (`string`) — tag ``json:"delete_method,omitzero"``: DeleteMethod: For DELETE operations: 'clear' preserves row structure, 'remove_rows' shifts data up.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique alphanumeric ID of the Google Spreadsheet extracted from the URL.

#### `type ExportDriveFileParams` (struct)

```go
type ExportDriveFileParams struct {
	// FileID: Opaque Drive file ID of a native Google Sheets spreadsheet, not its title or URL.
	FileID string `json:"file_id"`
	// MIMEType: Official Drive export MIME type for spreadsheets: XLSX, ODS, PDF, zipped HTML, CSV, or TSV.
	MIMEType string `json:"mime_type"`
}
```

ExportDriveFileParams holds input parameters for [Client.ExportDriveFile] (GOOGLESHEETS_EXPORT_DRIVE_FILE).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: Opaque Drive file ID of a native Google Sheets spreadsheet, not its title or URL.
- `MIMEType` (`string`) — tag ``json:"mime_type"``: MIMEType: Official Drive export MIME type for spreadsheets: XLSX, ODS, PDF, zipped HTML, CSV, or TSV.

#### `type ExportSheetAsPDFParams` (struct)

```go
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
```

ExportSheetAsPDFParams holds input parameters for [Client.ExportSheetAsPDF] (GOOGLESHEETS_EXPORT_SHEET_AS_PDF).

**Campos:**

- `Portrait` (`*bool`) — tag ``json:"portrait,omitzero"``: Portrait: Whether to use portrait orientation, mapped to portrait.
- `SheetID` (`int64`) — tag ``json:"sheet_id"``: SheetID: Numeric ID of the sheet tab to export (the gid in a Sheets URL), not the tab title or spreadsheet ID.
- `TopMargin` (`*float64`) — tag ``json:"top_margin,omitzero"``: TopMargin: Top margin passed to the sample-backed top_margin control.
- `LeftMargin` (`*float64`) — tag ``json:"left_margin,omitzero"``: LeftMargin: Left margin passed to the sample-backed left_margin control.
- `FitToWidth` (`*bool`) — tag ``json:"fit_to_width,omitzero"``: FitToWidth: Value for the sample-backed fitw PDF print control.
- `PrintTitles` (`*bool`) — tag ``json:"print_titles,omitzero"``: PrintTitles: Value for the sample-backed printtitle PDF print control.
- `RightMargin` (`*float64`) — tag ``json:"right_margin,omitzero"``: RightMargin: Right margin passed to the sample-backed right_margin control.
- `BottomMargin` (`*float64`) — tag ``json:"bottom_margin,omitzero"``: BottomMargin: Bottom margin passed to the sample-backed bottom_margin control.
- `EndRowIndex` (`*int64`) — tag ``json:"end_row_index,omitzero"``: EndRowIndex: Sample-backed r2 range control.
- `ShowGridlines` (`*bool`) — tag ``json:"show_gridlines,omitzero"``: ShowGridlines: Whether to show sheet gridlines in the PDF.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: Google Sheets spreadsheet ID or original docs.google.com Sheets URL, not the spreadsheet title.
- `ShowSheetName` (`*bool`) — tag ``json:"show_sheet_name,omitzero"``: ShowSheetName: Whether to print the sheet name, mapped to sheetnames.
- `StartRowIndex` (`*int64`) — tag ``json:"start_row_index,omitzero"``: StartRowIndex: Sample-backed r1 range control.
- `EndColumnIndex` (`*int64`) — tag ``json:"end_column_index,omitzero"``: EndColumnIndex: Sample-backed c2 range control.
- `RepeatFrozenRows` (`*bool`) — tag ``json:"repeat_frozen_rows,omitzero"``: RepeatFrozenRows: Value for the sample-backed fzr PDF print control.
- `StartColumnIndex` (`*int64`) — tag ``json:"start_column_index,omitzero"``: StartColumnIndex: Sample-backed c1 range control.

#### `type FindReplaceParams` (struct)

```go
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
```

FindReplaceParams holds input parameters for [Client.FindReplace] (GOOGLESHEETS_FIND_REPLACE).

**Campos:**

- `Find` (`string`) — tag ``json:"find"``: Find: The text to find.
- `Range` (`string`) — tag ``json:"range,omitzero"``: Range: A1 notation range string to search within (e.g., 'A1:B10', 'Sheet1!A1:B10').
- `Replace` (`string`) — tag ``json:"replace"``: Replace: The text to replace the found instances with.
- `SheetID` (`*int64`) — tag ``json:"sheetId,omitzero"``: SheetID: The numeric ID of the sheet to search the entire sheet (e.g., 0 for the first sheet).
- `AllSheets` (`*bool`) — tag ``json:"allSheets,omitzero"``: AllSheets: Whether to search across all sheets in the spreadsheet.
- `MatchCase` (`*bool`) — tag ``json:"matchCase,omitzero"``: MatchCase: Whether the search should be case-sensitive.
- `SheetName` (`string`) — tag ``json:"sheetName,omitzero"``: SheetName: The name/title of the sheet (tab) to search within (e.g., 'Sheet1', 'Sales Data').
- `EndRowIndex` (`*int64`) — tag ``json:"endRowIndex,omitzero"``: EndRowIndex: The end row (0-indexed, exclusive) of the range.
- `RangeSheetID` (`*int64`) — tag ``json:"rangeSheetId,omitzero"``: RangeSheetID: The numeric sheet ID for a GridRange-based search.
- `SearchByRegex` (`*bool`) — tag ``json:"searchByRegex,omitzero"``: SearchByRegex: Whether to treat the find text as a regular expression.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheetId"``: SpreadsheetID: The ID of the spreadsheet to update.
- `StartRowIndex` (`*int64`) — tag ``json:"startRowIndex,omitzero"``: StartRowIndex: The start row (0-indexed, inclusive) of the range.
- `EndColumnIndex` (`*int64`) — tag ``json:"endColumnIndex,omitzero"``: EndColumnIndex: The end column (0-indexed, exclusive) of the range.
- `IncludeFormulas` (`*bool`) — tag ``json:"includeFormulas,omitzero"``: IncludeFormulas: Whether to include cells with formulas in the search.
- `MatchEntireCell` (`*bool`) — tag ``json:"matchEntireCell,omitzero"``: MatchEntireCell: Whether to match only cells that contain the entire search term.
- `StartColumnIndex` (`*int64`) — tag ``json:"startColumnIndex,omitzero"``: StartColumnIndex: The start column (0-indexed, inclusive) of the range.

#### `type FindWorksheetByTitleParams` (struct)

```go
type FindWorksheetByTitleParams struct {
	// SpreadsheetID: The unique identifier of the Google Spreadsheet from the URL (e.g., https://docs.google.com/spreadsheets/d/{spreadsheet_id}/edit).
	SpreadsheetID string `json:"spreadsheet_id"`
	// WorksheetTitle: The exact, case-sensitive title of the worksheet (tab name) to find.
	WorksheetTitle string `json:"worksheet_title"`
}
```

FindWorksheetByTitleParams holds input parameters for [Client.FindWorksheetByTitle] (GOOGLESHEETS_FIND_WORKSHEET_BY_TITLE).

**Campos:**

- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Spreadsheet from the URL (e.g., https://docs.google.com/spreadsheets/d/{spreadsheet_id}/edit).
- `WorksheetTitle` (`string`) — tag ``json:"worksheet_title"``: WorksheetTitle: The exact, case-sensitive title of the worksheet (tab name) to find.

#### `type FormatCellParams` (struct)

```go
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
```

FormatCellParams holds input parameters for [Client.FormatCell] (GOOGLESHEETS_FORMAT_CELL).

**Campos:**

- `Red` (`*float64`) — tag ``json:"red,omitzero"``: Red: Red component of the background color (0.0-1.0).
- `Blue` (`*float64`) — tag ``json:"blue,omitzero"``: Blue: Blue component of the background color (0.0-1.0).
- `Bold` (`*bool`) — tag ``json:"bold,omitzero"``: Bold: Apply bold formatting.
- `Green` (`*float64`) — tag ``json:"green,omitzero"``: Green: Green component of the background color (0.0-1.0).
- `Range` (`string`) — tag ``json:"range,omitzero"``: Range: OPTION 1: Cell range in A1 notation (RECOMMENDED).
- `Italic` (`*bool`) — tag ``json:"italic,omitzero"``: Italic: Apply italic formatting.
- `FontSize` (`*int64`) — tag ``json:"fontSize,omitzero"``: FontSize: Font size in points.
- `TextLink` (`string`) — tag ``json:"text_link,omitzero"``: TextLink: Cell-level text link URI.
- `Underline` (`*bool`) — tag ``json:"underline,omitzero"``: Underline: Apply underline formatting.
- `SheetName` (`string`) — tag ``json:"sheet_name,omitzero"``: SheetName: The worksheet name/title (e.g., 'Sheet1', 'Q3 Report').
- `TextColor` (`string`) — tag ``json:"text_color,omitzero"``: TextColor: Text color as 6-digit hex.
- `FontFamily` (`string`) — tag ``json:"font_family,omitzero"``: FontFamily: Font family.
- `PaddingTop` (`*int64`) — tag ``json:"padding_top,omitzero"``: PaddingTop: Top padding in pixels.
- `BorderColor` (`string`) — tag ``json:"border_color,omitzero"``: BorderColor: Border color as 6-digit hex.
- `BorderStyle` (`string`) — tag ``json:"border_style,omitzero"``: BorderStyle: Border styles supported by Google Sheets.
- `PaddingLeft` (`*int64`) — tag ``json:"padding_left,omitzero"``: PaddingLeft: Left padding in pixels.
- `WorksheetID` (`*int64`) — tag ``json:"worksheet_id,omitzero"``: WorksheetID: The worksheet identifier.
- `EndRowIndex` (`*int64`) — tag ``json:"end_row_index,omitzero"``: EndRowIndex: OPTION 2: 0-based index of the row AFTER the last row (exclusive).
- `PaddingRight` (`*int64`) — tag ``json:"padding_right,omitzero"``: PaddingRight: Right padding in pixels.
- `Strikethrough` (`*bool`) — tag ``json:"strikethrough,omitzero"``: Strikethrough: Apply strikethrough formatting.
- `WrapStrategy` (`string`) — tag ``json:"wrap_strategy,omitzero"``: WrapStrategy: How text wraps within cells.
- `PaddingBottom` (`*int64`) — tag ``json:"padding_bottom,omitzero"``: PaddingBottom: Bottom padding in pixels.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: Identifier of the Google Sheets spreadsheet.
- `TextDirection` (`string`) — tag ``json:"text_direction,omitzero"``: TextDirection: Text direction in a cell.
- `StartRowIndex` (`*int64`) — tag ``json:"start_row_index,omitzero"``: StartRowIndex: OPTION 2: 0-based row index (row 1 = index 0, row 9 = index 8).
- `BackgroundAlpha` (`*float64`) — tag ``json:"background_alpha,omitzero"``: BackgroundAlpha: Background alpha from 0.0 to 1.0.
- `BackgroundColor` (`string`) — tag ``json:"background_color,omitzero"``: BackgroundColor: Background color as 6-digit hex.
- `EndColumnIndex` (`*int64`) — tag ``json:"end_column_index,omitzero"``: EndColumnIndex: OPTION 2: 0-based index of the column AFTER the last column (exclusive).
- `NumberFormatType` (`string`) — tag ``json:"number_format_type,omitzero"``: NumberFormatType: How number values should be represented to the user.
- `StartColumnIndex` (`*int64`) — tag ``json:"start_column_index,omitzero"``: StartColumnIndex: OPTION 2: 0-based column index (A = 0, B = 1, F = 5).
- `VerticalAlignment` (`string`) — tag ``json:"vertical_alignment,omitzero"``: VerticalAlignment: Vertical alignment of text in a cell.
- `TextRotationAngle` (`*int64`) — tag ``json:"text_rotation_angle,omitzero"``: TextRotationAngle: Text rotation angle from -90 to 90.
- `HorizontalAlignment` (`string`) — tag ``json:"horizontal_alignment,omitzero"``: HorizontalAlignment: Horizontal alignment of text in a cell.
- `NumberFormatPattern` (`string`) — tag ``json:"number_format_pattern,omitzero"``: NumberFormatPattern: Optional number/date pattern.
- `HyperlinkDisplayType` (`string`) — tag ``json:"hyperlink_display_type,omitzero"``: HyperlinkDisplayType: How a hyperlink should be displayed in a cell.
- `TextRotationVertical` (`*bool`) — tag ``json:"text_rotation_vertical,omitzero"``: TextRotationVertical: Make text read top to bottom.

#### `type GetBatchValuesParams` (struct)

```go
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
```

GetBatchValuesParams holds input parameters for [Client.GetBatchValues] (GOOGLESHEETS_GET_BATCH_VALUES).

**Campos:**

- `Ranges` (`[]json.RawMessage`) — tag ``json:"ranges"``: Ranges: The A1 notation or R1C1 notation of the ranges to retrieve values from.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the spreadsheet to retrieve data from.
- `MajorDimension` (`string`) — tag ``json:"major_dimension,omitzero"``: MajorDimension: The major dimension for results.
- `ValueRenderOption` (`string`) — tag ``json:"value_render_option,omitzero"``: ValueRenderOption: How values should be rendered in the output.
- `DateTimeRenderOption` (`string`) — tag ``json:"date_time_render_option,omitzero"``: DateTimeRenderOption: How dates, times, and durations should be represented in the output.

#### `type GetConditionalFormatRulesParams` (struct)

```go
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
```

GetConditionalFormatRulesParams holds input parameters for [Client.GetConditionalFormatRules] (GOOGLESHEETS_GET_CONDITIONAL_FORMAT_RULES).

**Campos:**

- `SheetID` (`*int64`) — tag ``json:"sheet_id,omitzero"``: SheetID: Optional filter: return rules only for the sheet with this exact numeric sheetId.
- `SheetTitle` (`string`) — tag ``json:"sheet_title,omitzero"``: SheetTitle: Optional filter: return rules only for the sheet with this exact title.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: Unique identifier of the Google Spreadsheet, typically found in its URL.
- `ExcludeTablesInBandedRanges` (`*bool`) — tag ``json:"exclude_tables_in_banded_ranges,omitzero"``: ExcludeTablesInBandedRanges: True if tables should be excluded in the banded ranges.

#### `type GetDataValidationRulesParams` (struct)

```go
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
```

GetDataValidationRulesParams holds input parameters for [Client.GetDataValidationRules] (GOOGLESHEETS_GET_DATA_VALIDATION_RULES).

**Campos:**

- `Ranges` (`[]json.RawMessage`) — tag ``json:"ranges,omitzero"``: Ranges: Optional list of A1 ranges to scan.
- `SheetID` (`*int64`) — tag ``json:"sheetId,omitzero"``: SheetID: Optional sheet ID to filter by.
- `SheetTitle` (`string`) — tag ``json:"sheetTitle,omitzero"``: SheetTitle: Optional sheet title to filter by.
- `IncludeEmpty` (`*bool`) — tag ``json:"includeEmpty,omitzero"``: IncludeEmpty: If true, include cells without validation rules in the output.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheetId"``: SpreadsheetID: The ID of the spreadsheet to request.

#### `type GetDriveFileMetadataParams` (struct)

```go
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
```

GetDriveFileMetadataParams holds input parameters for [Client.GetDriveFileMetadata] (GOOGLESHEETS_GET_DRIVE_FILE_METADATA).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Google partial-response field mask for any valid Drive File fields, for example id,name,mimeType,modifiedTime or...
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: Opaque Drive file ID to inspect, not a file name.
- `IncludeLabels` (`string`) — tag ``json:"includeLabels,omitzero"``: IncludeLabels: Comma-separated Drive label IDs to include in labelInfo.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the caller supports both My Drive and shared-drive files.
- `IncludePermissionsForView` (`string`) — tag ``json:"includePermissionsForView,omitzero"``: IncludePermissionsForView: Set to published to include permissions for the published view.

#### `type GetSheetNamesParams` (struct)

```go
type GetSheetNamesParams struct {
	// ExcludeHidden: When True, hidden sheets will be excluded from the results.
	ExcludeHidden *bool `json:"exclude_hidden,omitzero"`
	// SpreadsheetID: The unique identifier of the Google Spreadsheet (alphanumeric string, typically 44 characters).
	SpreadsheetID string `json:"spreadsheet_id"`
}
```

GetSheetNamesParams holds input parameters for [Client.GetSheetNames] (GOOGLESHEETS_GET_SHEET_NAMES).

**Campos:**

- `ExcludeHidden` (`*bool`) — tag ``json:"exclude_hidden,omitzero"``: ExcludeHidden: When True, hidden sheets will be excluded from the results.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Spreadsheet (alphanumeric string, typically 44 characters).

#### `type GetSpreadsheetByDataFilterParams` (struct)

```go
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
```

GetSpreadsheetByDataFilterParams holds input parameters for [Client.GetSpreadsheetByDataFilter] (GOOGLESHEETS_GET_SPREADSHEET_BY_DATA_FILTER).

**Campos:**

- `DataFilters` (`[]json.RawMessage`) — tag ``json:"dataFilters,omitzero"``: DataFilters: The DataFilters used to select which ranges to retrieve.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheetId"``: SpreadsheetID: The ID of the spreadsheet to request.
- `IncludeGridData` (`*bool`) — tag ``json:"includeGridData,omitzero"``: IncludeGridData: True if grid data should be returned.
- `ExcludeTablesInBandedRanges` (`*bool`) — tag ``json:"excludeTablesInBandedRanges,omitzero"``: ExcludeTablesInBandedRanges: True if tables should be excluded in the banded ranges.

#### `type GetSpreadsheetInfoParams` (struct)

```go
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
```

GetSpreadsheetInfoParams holds input parameters for [Client.GetSpreadsheetInfo] (GOOGLESHEETS_GET_SPREADSHEET_INFO).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Optional. Field mask specifying which fields to return. Uses Google's field mask syntax (comma-separated, dot-notation for nested...
- `Ranges` (`[]json.RawMessage`) — tag ``json:"ranges,omitzero"``: Ranges: Optional. The ranges to retrieve from the spreadsheet, specified using A1 notation (e.g., 'Sheet1!A1:D5', 'Sheet2!A1:C4'). Multiple...
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id,omitzero"``: SpreadsheetID: Required. The Google Sheets spreadsheet ID or full URL. Accepts either the ID alone (e.g.,...
- `IncludeGridData` (`*bool`) — tag ``json:"include_grid_data,omitzero"``: IncludeGridData: Optional. If true, grid data will be returned. This parameter is ignored if a field mask was set in the request. When false or not...
- `ExcludeTablesInBandedRanges` (`*bool`) — tag ``json:"exclude_tables_in_banded_ranges,omitzero"``: ExcludeTablesInBandedRanges: Optional. If true, tables within banded ranges will be omitted from the response. Default is false when not specified.

#### `type GetTableSchemaParams` (struct)

```go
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
```

GetTableSchemaParams holds input parameters for [Client.GetTableSchema] (GOOGLESHEETS_GET_TABLE_SCHEMA).

**Campos:**

- `SheetName` (`string`) — tag ``json:"sheet_name,omitzero"``: SheetName: Sheet/tab name if table_name is ambiguous across multiple sheets.
- `TableName` (`string`) — tag ``json:"table_name"``: TableName: Table name from LIST_TABLES response OR the visible Google Sheets tab name (e.g., 'Sales Data', 'Projections').
- `SampleSize` (`*int64`) — tag ``json:"sample_size,omitzero"``: SampleSize: Number of rows to sample for type inference.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Spreadsheet.

#### `type GetValuesParams` (struct)

```go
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
```

GetValuesParams holds input parameters for [Client.GetValues] (GOOGLESHEETS_VALUES_GET).

**Campos:**

- `Range` (`string`) — tag ``json:"range"``: Range: The A1 notation or R1C1 notation of the range to retrieve values from.
- `EndRow` (`*int64`) — tag ``json:"end_row,omitzero"``: EndRow: 1-based row number to stop reading at (inclusive).
- `StartRow` (`*int64`) — tag ``json:"start_row,omitzero"``: StartRow: 1-based row number to start reading from (inclusive).
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Spreadsheet from which to retrieve values.
- `MajorDimension` (`string`) — tag ``json:"major_dimension,omitzero"``: MajorDimension: The major dimension for results.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Opaque continuation returned by a preceding bounded call.
- `MaxResponseBytes` (`*int64`) — tag ``json:"max_response_bytes,omitzero"``: MaxResponseBytes: Maximum serialized size of this action's result, from 1 KiB through 5 MiB.
- `ValueRenderOption` (`string`) — tag ``json:"value_render_option,omitzero"``: ValueRenderOption: How values should be rendered in the output.
- `DateTimeRenderOption` (`string`) — tag ``json:"date_time_render_option,omitzero"``: DateTimeRenderOption: How dates, times, and durations should be represented in the output.

#### `type InsertDimensionParams` (struct)

```go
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
```

InsertDimensionParams holds input parameters for [Client.InsertDimension] (GOOGLESHEETS_INSERT_DIMENSION).

**Campos:**

- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the spreadsheet to update.
- `ResponseRanges` (`[]json.RawMessage`) — tag ``json:"response_ranges,omitzero"``: ResponseRanges: Limits the ranges of the spreadsheet to include in the response.
- `InsertDimension` (`json.RawMessage`) — tag ``json:"insert_dimension"``: InsertDimension: The details for the insert dimension request.
- `ResponseIncludeGridData` (`*bool`) — tag ``json:"response_include_grid_data,omitzero"``: ResponseIncludeGridData: True if grid data should be included in the response (if includeSpreadsheetInResponse is true).
- `IncludeSpreadsheetInResponse` (`*bool`) — tag ``json:"include_spreadsheet_in_response,omitzero"``: IncludeSpreadsheetInResponse: True if the updated spreadsheet should be included in the response.

#### `type ListChartsParams` (struct)

```go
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
```

ListChartsParams holds input parameters for [Client.ListCharts] (GOOGLESHEETS_LIST_CHARTS).

**Campos:**

- `ChartID` (`*int64`) — tag ``json:"chart_id,omitzero"``: ChartID: Optional. Filter to a specific chart by its numeric chart ID. When provided, returns only the matching chart if it exists in the...
- `SheetID` (`*int64`) — tag ``json:"sheet_id,omitzero"``: SheetID: Optional. Filter results to a single sheet's charts by providing the numeric sheet ID (not the sheet name). When omitted, returns charts...
- `IncludeSpec` (`*bool`) — tag ``json:"include_spec,omitzero"``: IncludeSpec: When true, include the full ChartSpec dictionary for each chart (contains all chart configuration details including series, axes,...
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: Required. The Google Sheets spreadsheet ID or full URL. Accepts either the ID alone (e.g.,...

#### `type ListDriveChangesParams` (struct)

```go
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
```

ListDriveChangesParams holds input parameters for [Client.ListDriveChanges] (GOOGLESHEETS_LIST_DRIVE_CHANGES).

**Campos:**

- `Spaces` (`string`) — tag ``json:"spaces,omitzero"``: Spaces: Comma-separated Drive spaces to query.
- `DriveID` (`string`) — tag ``json:"drive_id,omitzero"``: DriveID: Shared-drive ID whose change feed to read.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Maximum changes to return in this page (1-1000).
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Opaque token from Drive changes.getStartPageToken or the previous response's next_page_token.
- `IncludeLabels` (`string`) — tag ``json:"include_labels,omitzero"``: IncludeLabels: Comma-separated Drive label IDs whose data should be included in each changed file's labelInfo.
- `IncludeRemoved` (`*bool`) — tag ``json:"include_removed,omitzero"``: IncludeRemoved: Include changes representing deletion or loss of access.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supports_all_drives,omitzero"``: SupportsAllDrives: Declare support for My Drive and shared drives.
- `RestrictToMyDrive` (`*bool`) — tag ``json:"restrict_to_my_drive,omitzero"``: RestrictToMyDrive: Restrict results to the My Drive hierarchy, excluding app data and shared files not added to My Drive.
- `IncludeCorpusRemovals` (`*bool`) — tag ``json:"include_corpus_removals,omitzero"``: IncludeCorpusRemovals: Include the current file resource when it remains accessible even though it was removed from this change corpus.
- `IncludePermissionsForView` (`string`) — tag ``json:"include_permissions_for_view,omitzero"``: IncludePermissionsForView: Set to published to include permissions for the published view; no other value is supported.
- `IncludeItemsFromAllDrives` (`*bool`) — tag ``json:"include_items_from_all_drives,omitzero"``: IncludeItemsFromAllDrives: Include items from My Drive and shared drives.

#### `type ListTablesParams` (struct)

```go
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
```

ListTablesParams holds input parameters for [Client.ListTables] (GOOGLESHEETS_LIST_TABLES).

**Campos:**

- `MinRows` (`*int64`) — tag ``json:"min_rows,omitzero"``: MinRows: Minimum number of data rows to consider a valid table.
- `MinColumns` (`*int64`) — tag ``json:"min_columns,omitzero"``: MinColumns: Minimum number of columns to consider a valid table.
- `MinConfidence` (`*float64`) — tag ``json:"min_confidence,omitzero"``: MinConfidence: Minimum confidence score (0.0-1.0) to consider a valid table.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The actual Google Spreadsheet ID (not a placeholder or spreadsheet name).

#### `type LookupRowParams` (struct)

```go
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
```

LookupRowParams holds input parameters for [Client.LookupRow] (GOOGLESHEETS_LOOKUP_SPREADSHEET_ROW).

**Campos:**

- `Query` (`string`) — tag ``json:"query"``: Query: Exact text value to find; matches the entire content of a cell in a row.
- `Range` (`string`) — tag ``json:"range,omitzero"``: Range: A1 notation range to search within.
- `CaseSensitive` (`*bool`) — tag ``json:"case_sensitive,omitzero"``: CaseSensitive: If `True`, the query string search is case-sensitive.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: Identifier of the Google Spreadsheet to search.
- `ValueRenderOption` (`string`) — tag ``json:"value_render_option,omitzero"``: ValueRenderOption: How cell values are rendered in the returned row data.
- `NormalizeWhitespace` (`*bool`) — tag ``json:"normalize_whitespace,omitzero"``: NormalizeWhitespace: If `True`, strips leading and trailing whitespace from cell values before matching.
- `DateTimeRenderOption` (`string`) — tag ``json:"date_time_render_option,omitzero"``: DateTimeRenderOption: How dates and times are represented.

#### `type MoveChartParams` (struct)

```go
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
```

MoveChartParams holds input parameters for [Client.MoveChart] (GOOGLESHEETS_MOVE_CHART).

**Campos:**

- `ChartID` (`int64`) — tag ``json:"chart_id"``: ChartID: The unique numeric identifier of the chart to move within the spreadsheet.
- `NewSheet` (`*bool`) — tag ``json:"new_sheet,omitzero"``: NewSheet: Set to true to move the chart to a brand-new sheet.
- `WidthPixels` (`*int64`) — tag ``json:"width_pixels,omitzero"``: WidthPixels: Width of the chart in pixels.
- `HeightPixels` (`*int64`) — tag ``json:"height_pixels,omitzero"``: HeightPixels: Height of the chart in pixels.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Sheets spreadsheet containing the chart to move.
- `AnchorSheetID` (`*int64`) — tag ``json:"anchor_sheet_id,omitzero"``: AnchorSheetID: The numeric sheetId of the sheet to anchor the chart onto when repositioning via overlay coordinates.
- `OffsetXPixels` (`*int64`) — tag ``json:"offset_x_pixels,omitzero"``: OffsetXPixels: Horizontal pixel offset from the anchor cell.
- `OffsetYPixels` (`*int64`) — tag ``json:"offset_y_pixels,omitzero"``: OffsetYPixels: Vertical pixel offset from the anchor cell.
- `TargetSheetID` (`*int64`) — tag ``json:"target_sheet_id,omitzero"``: TargetSheetID: The numeric sheetId of an existing sheet to move the chart to.
- `AnchorRowIndex` (`*int64`) — tag ``json:"anchor_row_index,omitzero"``: AnchorRowIndex: The 0-based row index of the anchor cell for overlay positioning.
- `AnchorColumnIndex` (`*int64`) — tag ``json:"anchor_column_index,omitzero"``: AnchorColumnIndex: The 0-based column index of the anchor cell for overlay positioning.

#### `type MoveSpreadsheetToFolderParams` (struct)

```go
type MoveSpreadsheetToFolderParams struct {
	// SpreadsheetID: ID of the existing Google Spreadsheet to move.
	SpreadsheetID string `json:"spreadsheet_id"`
	// DestinationFolderID: ID of the Google Drive folder that should become the spreadsheet's parent.
	DestinationFolderID string `json:"destination_folder_id"`
}
```

MoveSpreadsheetToFolderParams holds input parameters for [Client.MoveSpreadsheetToFolder] (GOOGLESHEETS_MOVE_SPREADSHEET_TO_FOLDER).

**Campos:**

- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: ID of the existing Google Spreadsheet to move.
- `DestinationFolderID` (`string`) — tag ``json:"destination_folder_id"``: DestinationFolderID: ID of the Google Drive folder that should become the spreadsheet's parent.

#### `type MutateConditionalFormatRulesParams` (struct)

```go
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
```

MutateConditionalFormatRulesParams holds input parameters for [Client.MutateConditionalFormatRules] (GOOGLESHEETS_MUTATE_CONDITIONAL_FORMAT_RULES).

**Campos:**

- `Rule` (`json.RawMessage`) — tag ``json:"rule,omitzero"``: Rule: Conditional format rule specification.
- `Index` (`*int64`) — tag ``json:"index,omitzero"``: Index: Zero-based index for the operation.
- `SheetID` (`int64`) — tag ``json:"sheet_id"``: SheetID: The unique numeric identifier of the sheet/tab to modify (NOT a zero-based index).
- `NewIndex` (`*int64`) — tag ``json:"new_index,omitzero"``: NewIndex: Destination index for MOVE operation.
- `Operation` (`string`) — tag ``json:"operation"``: Operation: Operation type: ADD (add new rule), UPDATE (replace rule), DELETE (remove rule), MOVE (change rule order/index).
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the spreadsheet containing the sheet to modify.

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a Google Sheets [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every Google Sheets tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every Google Sheets
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio Google Sheets toolkit version
(default [DefaultVersion]).

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Google Sheets tool slug.
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by the execution.
	Message string
	// Code is the upstream error code or reason extracted from the provider
	// payload when available.
	Code string
	// Status is the upstream HTTP status code when reported.
	Status int
	// Data holds the raw JSON data payload returned alongside the failure,
	// already redacted of request secrets by the Composio base client.
	Data json.RawMessage
	// Err is the underlying [*composio.ToolExecutionError].
	Err *composio.ToolExecutionError
}
```

ProviderError represents a failure that originated in the Google Sheets API
while executing a Composio Google Sheets tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream provider fields such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Google Sheets tool slug.
- `LogID` (`string`): LogID is the Composio execution log identifier for debugging.
- `Message` (`string`): Message is the sanitized error message reported by the execution.
- `Code` (`string`): Code is the upstream error code or reason extracted from the provider
- `Status` (`int`): Status is the upstream HTTP status code when reported.
- `Data` (`json.RawMessage`): Data holds the raw JSON data payload returned alongside the failure,
- `Err` (`*composio.ToolExecutionError`): Err is the underlying [*composio.ToolExecutionError].

**Métodos:**

```go
func (e *ProviderError) Error() string
```

- **Retornos:** `string`

Error implements the error interface with bounded length and sanitized text.

```go
func (e *ProviderError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches [ErrProviderAPI] or
[composio.ErrProviderError].

```go
func (e *ProviderError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying [*composio.ToolExecutionError] so callers can
inspect it with [errors.Is] and [errors.As].

#### `type QueryTableParams` (struct)

```go
type QueryTableParams struct {
	// SQL: SQL SELECT query.
	SQL string `json:"sql"`
	// SpreadsheetID: The unique identifier of a native Google Sheets file.
	SpreadsheetID string `json:"spreadsheet_id"`
	// IncludeFormulas: Whether to return formula text instead of calculated values for formula columns.
	IncludeFormulas *bool `json:"include_formulas,omitzero"`
}
```

QueryTableParams holds input parameters for [Client.QueryTable] (GOOGLESHEETS_QUERY_TABLE).

**Campos:**

- `SQL` (`string`) — tag ``json:"sql"``: SQL: SQL SELECT query.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of a native Google Sheets file.
- `IncludeFormulas` (`*bool`) — tag ``json:"include_formulas,omitzero"``: IncludeFormulas: Whether to return formula text instead of calculated values for formula columns.

#### `type ReadRowsRequest` (struct)

```go
type ReadRowsRequest struct {
	// SpreadsheetID is the Google Spreadsheet identifier.
	SpreadsheetID string
	// Range is the A1 range to read (for example, "'Sales'!A1:E100").
	Range string
	// ValueRenderOption controls how cell values are rendered. Defaults to
	// [ValueRenderFormatted] when empty.
	ValueRenderOption string
}
```

ReadRowsRequest configures [Client.ReadRows].

**Campos:**

- `SpreadsheetID` (`string`): SpreadsheetID is the Google Spreadsheet identifier.
- `Range` (`string`): Range is the A1 range to read (for example, "'Sales'!A1:E100").
- `ValueRenderOption` (`string`): ValueRenderOption controls how cell values are rendered. Defaults to

#### `type ReadRowsResult` (struct)

```go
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
```

ReadRowsResult holds the rows read by [Client.ReadRows], mapped by header
name alongside the raw 2D values and original payload.

**Campos:**

- `Range` (`string`): Range is the resolved A1 range reported by Google Sheets, when present.
- `Headers` (`[]string`): Headers contains the normalized column headers from the first row.
- `Rows` (`[]map[string]string`): Rows maps each data row (starting at row 2) from header name to cell text.
- `Values` (`[][]any`): Values holds the decoded 2D cell matrix using [json.Number] for numbers so
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the original JSON data payload returned by the tool.

#### `type SearchDeveloperMetadataParams` (struct)

```go
type SearchDeveloperMetadataParams struct {
	// DataFilters: The data filters describing the criteria used to determine which DeveloperMetadata entries to return.
	DataFilters []json.RawMessage `json:"dataFilters"`
	// SpreadsheetID: The ID of the spreadsheet to retrieve metadata from.
	SpreadsheetID string `json:"spreadsheetId"`
}
```

SearchDeveloperMetadataParams holds input parameters for [Client.SearchDeveloperMetadata] (GOOGLESHEETS_SEARCH_DEVELOPER_METADATA).

**Campos:**

- `DataFilters` (`[]json.RawMessage`) — tag ``json:"dataFilters"``: DataFilters: The data filters describing the criteria used to determine which DeveloperMetadata entries to return.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheetId"``: SpreadsheetID: The ID of the spreadsheet to retrieve metadata from.

#### `type SearchSpreadsheetsParams` (struct)

```go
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
```

SearchSpreadsheetsParams holds input parameters for [Client.SearchSpreadsheets] (GOOGLESHEETS_SEARCH_SPREADSHEETS).

**Campos:**

- `Query` (`string`) — tag ``json:"query,omitzero"``: Query: Search query to filter spreadsheets.
- `OrderBy` (`string`) — tag ``json:"order_by,omitzero"``: OrderBy: Sort order (comma-separated list for multi-field sorting).
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Token for retrieving the next page of results.
- `MaxResults` (`*int64`) — tag ``json:"max_results,omitzero"``: MaxResults: Maximum number of spreadsheets to return (1-1000).
- `SearchType` (`string`) — tag ``json:"search_type,omitzero"``: SearchType: How to search: 'name' searches filenames only (prefix matching from the START of filenames), 'content' uses fullText search which...
- `StarredOnly` (`*bool`) — tag ``json:"starred_only,omitzero"``: StarredOnly: Whether to return only starred spreadsheets.
- `CreatedAfter` (`string`) — tag ``json:"created_after,omitzero"``: CreatedAfter: Return spreadsheets created after this date.
- `ModifiedAfter` (`string`) — tag ``json:"modified_after,omitzero"``: ModifiedAfter: Return spreadsheets modified after this date.
- `SharedWithMe` (`*bool`) — tag ``json:"shared_with_me,omitzero"``: SharedWithMe: Whether to return only spreadsheets shared with the current user.
- `IncludeTrashed` (`*bool`) — tag ``json:"include_trashed,omitzero"``: IncludeTrashed: Whether to include spreadsheets in trash.
- `IncludeSharedDrives` (`*bool`) — tag ``json:"include_shared_drives,omitzero"``: IncludeSharedDrives: Whether to include spreadsheets from shared drives you have access to.

#### `type SetBasicFilterParams` (struct)

```go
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
```

SetBasicFilterParams holds input parameters for [Client.SetBasicFilter] (GOOGLESHEETS_SET_BASIC_FILTER).

**Campos:**

- `Filter` (`json.RawMessage`) — tag ``json:"filter"``: Filter: The filter to set.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheetId"``: SpreadsheetID: The ID of the spreadsheet.
- `ResponseRanges` (`[]json.RawMessage`) — tag ``json:"responseRanges,omitzero"``: ResponseRanges: Limits the ranges included in the response spreadsheet.
- `ResponseIncludeGridData` (`*bool`) — tag ``json:"responseIncludeGridData,omitzero"``: ResponseIncludeGridData: True if grid data should be returned.
- `IncludeSpreadsheetInResponse` (`*bool`) — tag ``json:"includeSpreadsheetInResponse,omitzero"``: IncludeSpreadsheetInResponse: Determines if the updated spreadsheet resource appears in the response.

#### `type SetDataValidationRuleParams` (struct)

```go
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
```

SetDataValidationRuleParams holds input parameters for [Client.SetDataValidationRule] (GOOGLESHEETS_SET_DATA_VALIDATION_RULE).

**Campos:**

- `Mode` (`string`) — tag ``json:"mode"``: Mode: Operation mode: 'SET' applies a validation rule to the range, 'CLEAR' removes any existing validation from the range.
- `Strict` (`*bool`) — tag ``json:"strict,omitzero"``: Strict: Whether to reject invalid data (true) or show a warning (false).
- `Values` (`[]json.RawMessage`) — tag ``json:"values,omitzero"``: Values: List of allowed values for dropdown.
- `Formula` (`string`) — tag ``json:"formula,omitzero"``: Formula: Custom formula for validation.
- `SheetID` (`int64`) — tag ``json:"sheet_id"``: SheetID: The unique sheet ID (numeric identifier) where the validation rule will be applied.
- `EndRowIndex` (`int64`) — tag ``json:"end_row_index"``: EndRowIndex: Ending row index (0-based, exclusive) for the validation range.
- `InputMessage` (`string`) — tag ``json:"input_message,omitzero"``: InputMessage: Optional message shown to the user when they select the cell.
- `ShowCustomUi` (`*bool`) — tag ``json:"show_custom_ui,omitzero"``: ShowCustomUi: Whether to show a dropdown UI for list-based validation.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Sheets spreadsheet.
- `SourceRangeA1` (`string`) — tag ``json:"source_range_a1,omitzero"``: SourceRangeA1: Source range in A1 notation for dropdown values.
- `StartRowIndex` (`int64`) — tag ``json:"start_row_index"``: StartRowIndex: Starting row index (0-based, inclusive) for the validation range.
- `ValidationType` (`string`) — tag ``json:"validation_type,omitzero"``: ValidationType: Type of validation rule to apply.
- `ConditionValues` (`[]json.RawMessage`) — tag ``json:"condition_values,omitzero"``: ConditionValues: Generic list of condition values for validation types that require specific values (e.g., NUMBER_GREATER requires one value,...
- `EndColumnIndex` (`int64`) — tag ``json:"end_column_index"``: EndColumnIndex: Ending column index (0-based, exclusive) for the validation range.
- `StartColumnIndex` (`int64`) — tag ``json:"start_column_index"``: StartColumnIndex: Starting column index (0-based, inclusive) for the validation range.
- `FilteredRowsIncluded` (`*bool`) — tag ``json:"filtered_rows_included,omitzero"``: FilteredRowsIncluded: Whether to apply validation to rows hidden by filters.

#### `type SheetFromJSONParams` (struct)

```go
type SheetFromJSONParams struct {
	// Title: The desired title for the new Google Spreadsheet.
	Title string `json:"title"`
	// SheetJSON: A list of dictionaries representing the rows of the sheet.
	SheetJSON []json.RawMessage `json:"sheet_json"`
	// SheetName: The name for the first worksheet within the newly created spreadsheet.
	SheetName string `json:"sheet_name"`
}
```

SheetFromJSONParams holds input parameters for [Client.SheetFromJSON] (GOOGLESHEETS_SHEET_FROM_JSON).

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title: The desired title for the new Google Spreadsheet.
- `SheetJSON` (`[]json.RawMessage`) — tag ``json:"sheet_json"``: SheetJSON: A list of dictionaries representing the rows of the sheet.
- `SheetName` (`string`) — tag ``json:"sheet_name"``: SheetName: The name for the first worksheet within the newly created spreadsheet.

#### `type SortRangeParams` (struct)

```go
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
```

SortRangeParams holds input parameters for [Client.SortRange] (GOOGLESHEETS_SORT_RANGE).

**Campos:**

- `Range` (`json.RawMessage`) — tag ``json:"range"``: Range: The range to sort.
- `SortSpecs` (`[]json.RawMessage`) — tag ``json:"sortSpecs"``: SortSpecs: The sort order per column.
- `ResponseRanges` (`[]json.RawMessage`) — tag ``json:"responseRanges,omitzero"``: ResponseRanges: Limits the ranges included in the response spreadsheet.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the spreadsheet.
- `ResponseIncludeGridData` (`*bool`) — tag ``json:"responseIncludeGridData,omitzero"``: ResponseIncludeGridData: True if grid data should be returned.
- `IncludeSpreadsheetInResponse` (`*bool`) — tag ``json:"includeSpreadsheetInResponse,omitzero"``: IncludeSpreadsheetInResponse: Determines if the updated spreadsheet resource appears in the response.

#### `type ToolResult` (struct)

```go
type ToolResult struct {
	// LogID is the Composio execution log identifier.
	LogID string
	// Data holds the raw JSON data returned by the tool.
	Data json.RawMessage
	// SessionInfo holds any session metadata returned alongside the execution.
	SessionInfo json.RawMessage
}
```

ToolResult holds the structured output returned by a Composio Google Sheets
tool execution.

**Campos:**

- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Data` (`json.RawMessage`): Data holds the raw JSON data returned by the tool.
- `SessionInfo` (`json.RawMessage`): SessionInfo holds any session metadata returned alongside the execution.

**Métodos:**

```go
func (r ToolResult) Decode(dst any) error
```

- **Parâmetros:** `dst any`
- **Retornos:** `error`

Decode unmarshals r.Data (handling both JSON objects and JSON-encoded
strings) into dst.

#### `type UpdateChartParams` (struct)

```go
type UpdateChartParams struct {
	// ChartID: The unique numeric identifier of the chart to update within the spreadsheet.
	ChartID int64 `json:"chart_id"`
	// ChartSpec: The complete ChartSpec object defining the updated chart specification.
	ChartSpec json.RawMessage `json:"chart_spec"`
	// SpreadsheetID: The unique identifier of the Google Sheets spreadsheet containing the chart to update.
	SpreadsheetID string `json:"spreadsheet_id"`
}
```

UpdateChartParams holds input parameters for [Client.UpdateChart] (GOOGLESHEETS_UPDATE_CHART).

**Campos:**

- `ChartID` (`int64`) — tag ``json:"chart_id"``: ChartID: The unique numeric identifier of the chart to update within the spreadsheet.
- `ChartSpec` (`json.RawMessage`) — tag ``json:"chart_spec"``: ChartSpec: The complete ChartSpec object defining the updated chart specification.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Sheets spreadsheet containing the chart to update.

#### `type UpdateDimensionPropertiesParams` (struct)

```go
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
```

UpdateDimensionPropertiesParams holds input parameters for [Client.UpdateDimensionProperties] (GOOGLESHEETS_UPDATE_DIMENSION_PROPERTIES).

**Campos:**

- `SheetID` (`*int64`) — tag ``json:"sheet_id,omitzero"``: SheetID: The numeric ID of the sheet (tab).
- `Dimension` (`string`) — tag ``json:"dimension"``: Dimension: Whether to update rows or columns.
- `EndIndex` (`int64`) — tag ``json:"end_index"``: EndIndex: The zero-based end index (exclusive) of the dimension range to update.
- `PixelSize` (`*int64`) — tag ``json:"pixel_size,omitzero"``: PixelSize: The height (for rows) or width (for columns) in pixels.
- `SheetName` (`string`) — tag ``json:"sheet_name,omitzero"``: SheetName: The name of the sheet (tab).
- `StartIndex` (`int64`) — tag ``json:"start_index"``: StartIndex: The zero-based start index (inclusive) of the dimension range to update.
- `HiddenByUser` (`*bool`) — tag ``json:"hidden_by_user,omitzero"``: HiddenByUser: Whether to hide (true) or unhide (false) the specified rows/columns.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the spreadsheet to update.
- `ResponseRanges` (`[]json.RawMessage`) — tag ``json:"response_ranges,omitzero"``: ResponseRanges: Limits the ranges included in the response spreadsheet (only if includeSpreadsheetInResponse is true).
- `ResponseIncludeGridData` (`*bool`) — tag ``json:"response_include_grid_data,omitzero"``: ResponseIncludeGridData: Whether to include grid data in the response (only if includeSpreadsheetInResponse is true).
- `IncludeSpreadsheetInResponse` (`*bool`) — tag ``json:"include_spreadsheet_in_response,omitzero"``: IncludeSpreadsheetInResponse: Whether to include the updated spreadsheet in the response.

#### `type UpdateRangeRequest` (struct)

```go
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
```

UpdateRangeRequest configures [Client.UpdateRange].

**Campos:**

- `SpreadsheetID` (`string`): SpreadsheetID is the Google Spreadsheet identifier.
- `Range` (`string`): Range is the A1 cell or range to update (for example, "'Sales'!B2:C3").
- `Values` (`[][]any`): Values holds the 2D values to write. Empty slices are rejected.
- `ValueInputOption` (`string`): ValueInputOption controls how values are interpreted. Defaults to

#### `type UpdateRangeResult` (struct)

```go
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
```

UpdateRangeResult holds the recognized update metadata and original payload
returned by [Client.UpdateRange].

**Campos:**

- `SpreadsheetID` (`string`): SpreadsheetID is the spreadsheet identifier reported by the response.
- `UpdatedRange` (`string`): UpdatedRange is the A1 range that was updated.
- `UpdatedRows` (`int`): UpdatedRows is the number of updated rows reported by Google Sheets.
- `UpdatedColumns` (`int`): UpdatedColumns is the number of updated columns reported by Google Sheets.
- `UpdatedCells` (`int`): UpdatedCells is the number of updated cells reported by Google Sheets.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the original JSON data payload returned by the tool.

#### `type UpdateSheetPropertiesParams` (struct)

```go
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
```

UpdateSheetPropertiesParams holds input parameters for [Client.UpdateSheetProperties] (GOOGLESHEETS_UPDATE_SHEET_PROPERTIES).

**Campos:**

- `SpreadsheetID` (`string`) — tag ``json:"spreadsheetId"``: SpreadsheetID: The ID of the spreadsheet containing the sheet to update.
- `ResponseRanges` (`[]json.RawMessage`) — tag ``json:"responseRanges,omitzero"``: ResponseRanges: Limits the ranges included in the response spreadsheet.
- `UpdateSheetProperties` (`json.RawMessage`) — tag ``json:"updateSheetProperties"``: UpdateSheetProperties: The details of the sheet properties to update.
- `ResponseIncludeGridData` (`*bool`) — tag ``json:"responseIncludeGridData,omitzero"``: ResponseIncludeGridData: True if grid data should be returned.
- `IncludeSpreadsheetInResponse` (`*bool`) — tag ``json:"includeSpreadsheetInResponse,omitzero"``: IncludeSpreadsheetInResponse: Determines if the update response should include the spreadsheet resource.

#### `type UpdateSpreadsheetPropertiesParams` (struct)

```go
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
```

UpdateSpreadsheetPropertiesParams holds input parameters for [Client.UpdateSpreadsheetProperties] (GOOGLESHEETS_UPDATE_SPREADSHEET_PROPERTIES).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields"``: Fields: Field mask specifying which properties to update (comma-separated for multiple fields).
- `Properties` (`json.RawMessage`) — tag ``json:"properties"``: Properties: The spreadsheet-level properties to update (e.g., title, locale, timeZone, autoRecalc).
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheetId"``: SpreadsheetID: The ID of the spreadsheet to update.
- `ResponseRanges` (`[]json.RawMessage`) — tag ``json:"responseRanges,omitzero"``: ResponseRanges: Limits the ranges included in the response spreadsheet.
- `ResponseIncludeGridData` (`*bool`) — tag ``json:"responseIncludeGridData,omitzero"``: ResponseIncludeGridData: Determines if grid data (cell values) should be included in the response.
- `IncludeSpreadsheetInResponse` (`*bool`) — tag ``json:"includeSpreadsheetInResponse,omitzero"``: IncludeSpreadsheetInResponse: Determines if the update response should include the full spreadsheet resource.

#### `type UpdateValuesBatchParams` (struct)

```go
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
```

UpdateValuesBatchParams holds input parameters for [Client.UpdateValuesBatch] (GOOGLESHEETS_UPDATE_VALUES_BATCH).

**Campos:**

- `Data` (`[]json.RawMessage`) — tag ``json:"data"``: Data: The new values to apply to the spreadsheet.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the spreadsheet to update.
- `ValueInputOption` (`string`) — tag ``json:"valueInputOption"``: ValueInputOption: How the input data should be interpreted.
- `IncludeValuesInResponse` (`*bool`) — tag ``json:"includeValuesInResponse,omitzero"``: IncludeValuesInResponse: Determines if the update response should include the values of the cells that were updated.
- `ResponseValueRenderOption` (`string`) — tag ``json:"responseValueRenderOption,omitzero"``: ResponseValueRenderOption: Determines how values in the response should be rendered.
- `ResponseDateTimeRenderOption` (`string`) — tag ``json:"responseDateTimeRenderOption,omitzero"``: ResponseDateTimeRenderOption: Determines how dates, times, and durations in the response should be rendered.

#### `type UpdateValuesParams` (struct)

```go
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
```

UpdateValuesParams holds input parameters for [Client.UpdateValues] (GOOGLESHEETS_VALUES_UPDATE).

**Campos:**

- `Range` (`string`) — tag ``json:"range"``: Range: The A1 notation of the range to update values in (e.g., 'Sheet1!A1:C2', 'MySheet!C:C', or 'A1:D5').
- `Values` (`[]json.RawMessage`) — tag ``json:"values"``: Values: The data to write.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The unique identifier of the Google Spreadsheet to update.
- `MajorDimension` (`string`) — tag ``json:"major_dimension,omitzero"``: MajorDimension: The major dimension of the values.
- `AutoExpandSheet` (`*bool`) — tag ``json:"auto_expand_sheet,omitzero"``: AutoExpandSheet: If True (default), automatically expands the sheet's dimensions (adds columns/rows) when the target range exceeds the current grid limits.
- `ValueInputOption` (`string`) — tag ``json:"value_input_option"``: ValueInputOption: How the input data should be interpreted.
- `IncludeValuesInResponse` (`*bool`) — tag ``json:"include_values_in_response,omitzero"``: IncludeValuesInResponse: Determines if the update response should include the values of the cells that were updated.
- `ResponseValueRenderOption` (`string`) — tag ``json:"response_value_render_option,omitzero"``: ResponseValueRenderOption: Determines how values in the response should be rendered.
- `ResponseDatetimeRenderOption` (`string`) — tag ``json:"response_datetime_render_option,omitzero"``: ResponseDatetimeRenderOption: Determines how dates, times, and durations in the response should be rendered.

#### `type UpsertRowsParams` (struct)

```go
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
```

UpsertRowsParams holds input parameters for [Client.UpsertRows] (GOOGLESHEETS_UPSERT_ROWS).

**Campos:**

- `Rows` (`[]json.RawMessage`) — tag ``json:"rows"``: Rows: 2D array of data rows to upsert.
- `Headers` (`[]json.RawMessage`) — tag ``json:"headers,omitzero"``: Headers: List of column names for the data.
- `KeyColumn` (`string`) — tag ``json:"keyColumn,omitzero"``: KeyColumn: The column NAME (header text) to use as unique identifier for matching rows.
- `SheetName` (`string`) — tag ``json:"sheetName"``: SheetName: The name of the sheet/tab within the spreadsheet.
- `StrictMode` (`*bool`) — tag ``json:"strictMode,omitzero"``: StrictMode: Controls how rows with mismatched column counts are handled.
- `TableStart` (`string`) — tag ``json:"tableStart,omitzero"``: TableStart: Cell where the table starts (where headers are located).
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheetId"``: SpreadsheetID: The ID of the spreadsheet.
- `KeyColumnIndex` (`string`) — tag ``json:"key_column_index,omitzero"``: KeyColumnIndex: The 0-based column index to use as unique identifier for matching rows.
- `NormalizationMessage` (`string`) — tag ``json:"normalization_message,omitzero"``: NormalizationMessage: Internal field to track input normalization (e.g., row truncation).

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-sheets/examples/clean-and-sort"
```

Command clean-and-sort runs find-and-replace normalization followed by range
sorting in a single flow using GOOGLESHEETS_FIND_REPLACE and
GOOGLESHEETS_SORT_RANGE.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-sheets/examples/export-pdf-report"
```

Command export-pdf-report exports a single worksheet tab as a landscape PDF
fitted to page width using GOOGLESHEETS_EXPORT_SHEET_AS_PDF.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-sheets/examples/monitor-metric-trigger"
```

Command monitor-metric-trigger computes a column aggregate using a shared
composio.Client and shows how to pair it with
GOOGLESHEETS_AGGREGATE_METRIC_CHANGED_TRIGGER.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-sheets/examples/query-sales"
```

Command query-sales runs a read-only SQL SELECT query directly against a
Google Sheets tab using GOOGLESHEETS_QUERY_TABLE.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-sheets/examples/upsert-customers"
```

Command upsert-customers upserts customer rows by email without creating
duplicate entries using GOOGLESHEETS_UPSERT_ROWS.

