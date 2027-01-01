package sheetsmcp

// CatalogEntry maps one exported context method of *sheets.Client either to
// the MCP group and exposed tool name implementing it, or to the objective
// reason it is intentionally excluded.
type CatalogEntry struct {
	// Method is the qualified exported method name (Client.*).
	Method string
	// Group is the MCP tool group exposing this operation (empty when excluded).
	Group string
	// Tool is the exposed MCP tool name (empty when excluded).
	Tool string
	// ExcludedReason explains why the operation is excluded (empty when exposed).
	ExcludedReason string
}

// OperationCatalog returns the complete, exhaustive catalog of all exported
// context operations on *sheets.Client.
func OperationCatalog() []CatalogEntry {
	return []CatalogEntry{
		{Method: "Client.AddSheet", Group: "write", Tool: "sheets_add_sheet"},
		{Method: "Client.AggregateColumnData", ExcludedReason: "analytical aggregation helper is outside the core read/write MCP scope; assistants read bounded rows directly"},
		{Method: "Client.AppendDimension", ExcludedReason: "low-level grid geometry mutation is excluded from the MCP server"},
		{Method: "Client.AppendRows", Group: "write", Tool: "sheets_append_rows"},
		{Method: "Client.AppendValues", ExcludedReason: "raw append endpoint is superseded by the validated sheets_append_rows tool (Client.AppendRows)"},
		{Method: "Client.AutoResizeDimensions", ExcludedReason: "visual layout formatting is outside the core MCP operational scope"},
		{Method: "Client.BatchClearValues", ExcludedReason: "multi-range bulk clearing is excluded from the MCP server; use single-range sheets_clear_values"},
		{Method: "Client.BatchClearValuesByDataFilter", ExcludedReason: "filter-driven bulk clearing can erase unexpected ranges without explicit range review"},
		{Method: "Client.BatchGet", Group: "values", Tool: "sheets_read_batch_values"},
		{Method: "Client.BatchGetValuesByDataFilter", ExcludedReason: "developer-metadata filter reads are outside the standard A1-range MCP workflow"},
		{Method: "Client.BatchUpdate", ExcludedReason: "raw spreadsheet batchUpdate accepts arbitrary structural and destructive mutations bypassing per-action confirmation"},
		{Method: "Client.BatchUpdateValuesByDataFilter", ExcludedReason: "filter-driven bulk updates can modify unexpected ranges without explicit A1 confirmation"},
		{Method: "Client.ClearBasicFilter", ExcludedReason: "view filter administration is outside the core MCP operational scope"},
		{Method: "Client.ClearValues", Group: "destructive", Tool: "sheets_clear_values"},
		{Method: "Client.CopySheetTo", ExcludedReason: "cross-spreadsheet duplication can copy data into external spreadsheets outside single-destination review"},
		{Method: "Client.Create", Group: "write", Tool: "sheets_create_spreadsheet"},
		{Method: "Client.CreateChart", ExcludedReason: "chart authoring is outside the core tabular data MCP scope"},
		{Method: "Client.CreateColumn", ExcludedReason: "low-level column creation is superseded by structured range writes in the MCP server"},
		{Method: "Client.CreateRow", ExcludedReason: "low-level row insertion is superseded by sheets_append_rows"},
		{Method: "Client.CreateSpreadsheet", ExcludedReason: "raw creation endpoint is superseded by the validated sheets_create_spreadsheet tool (Client.Create)"},
		{Method: "Client.DeleteChart", ExcludedReason: "chart management is outside the core tabular data MCP scope"},
		{Method: "Client.DeleteDimension", Group: "destructive", Tool: "sheets_delete_dimension"},
		{Method: "Client.DeleteSheet", Group: "destructive", Tool: "sheets_delete_sheet"},
		{Method: "Client.ExecuteSQL", ExcludedReason: "arbitrary SQL execution over spreadsheets is permanently excluded from the MCP server"},
		{Method: "Client.ExportDriveFile", ExcludedReason: "binary Drive file export is excluded from the MCP server to avoid unbounded downloads"},
		{Method: "Client.ExportSheetAsPDF", ExcludedReason: "binary PDF export is excluded from the MCP server to avoid unbounded downloads"},
		{Method: "Client.FindReplace", ExcludedReason: "global find-and-replace can alter many cells across sheets without cell-by-cell confirmation"},
		{Method: "Client.FindWorksheetByTitle", ExcludedReason: "worksheet lookup is covered by sheets_list_sheets and sheets_get_spreadsheet_info"},
		{Method: "Client.FormatCell", ExcludedReason: "visual cell styling is outside the core tabular data MCP scope"},
		{Method: "Client.GetBatchValues", ExcludedReason: "alternate batch-get endpoint is covered by sheets_read_batch_values (Client.BatchGet)"},
		{Method: "Client.GetConditionalFormatRules", ExcludedReason: "visual conditional formatting metadata is outside the core MCP operational scope"},
		{Method: "Client.GetDataValidationRules", ExcludedReason: "validation rule administration is outside the core MCP operational scope"},
		{Method: "Client.GetDriveFileMetadata", ExcludedReason: "Drive-level metadata administration is outside the Sheets MCP scope"},
		{Method: "Client.GetSheetNames", Group: "spreadsheets", Tool: "sheets_list_sheets"},
		{Method: "Client.GetSpreadsheetByDataFilter", ExcludedReason: "developer-metadata filter reads are outside the standard MCP workflow"},
		{Method: "Client.GetSpreadsheetInfo", Group: "spreadsheets", Tool: "sheets_get_spreadsheet_info"},
		{Method: "Client.GetTableSchema", ExcludedReason: "table schema inference is covered by sheets_read_rows with headers"},
		{Method: "Client.GetValues", Group: "values", Tool: "sheets_read_values"},
		{Method: "Client.InsertDimension", ExcludedReason: "low-level grid geometry mutation is outside the core MCP operational scope"},
		{Method: "Client.ListCharts", ExcludedReason: "chart inspection is outside the core tabular data MCP scope"},
		{Method: "Client.ListDriveChanges", ExcludedReason: "Drive-wide change feeds expose activity across unrelated files outside the Sheets MCP scope"},
		{Method: "Client.ListTables", ExcludedReason: "table listing is covered by sheets_list_sheets and sheets_get_spreadsheet_info"},
		{Method: "Client.LookupRow", Group: "values", Tool: "sheets_lookup_row"},
		{Method: "Client.MoveChart", ExcludedReason: "chart layout management is outside the core tabular data MCP scope"},
		{Method: "Client.MoveSpreadsheetToFolder", ExcludedReason: "Drive folder organization and sharing-scope changes are excluded from the MCP server"},
		{Method: "Client.MutateConditionalFormatRules", ExcludedReason: "visual conditional formatting mutations are outside the core MCP operational scope"},
		{Method: "Client.QueryTable", ExcludedReason: "ad-hoc query engine is excluded from the MCP server; use sheets_read_rows or sheets_lookup_row"},
		{Method: "Client.ReadRows", Group: "values", Tool: "sheets_read_rows"},
		{Method: "Client.SearchDeveloperMetadata", ExcludedReason: "internal developer metadata search is outside the user-facing MCP scope"},
		{Method: "Client.SearchSpreadsheets", Group: "spreadsheets", Tool: "sheets_search_spreadsheets"},
		{Method: "Client.SetBasicFilter", ExcludedReason: "view filter administration is outside the core MCP operational scope"},
		{Method: "Client.SetDataValidationRule", ExcludedReason: "validation rule administration is outside the core MCP operational scope"},
		{Method: "Client.SheetFromJSON", ExcludedReason: "bulk JSON-to-sheet import bypasses row-bounded confirmation and is excluded from the MCP server"},
		{Method: "Client.SortRange", ExcludedReason: "in-place range sorting can reorder large datasets without cell-level diff review"},
		{Method: "Client.UpdateChart", ExcludedReason: "chart management is outside the core tabular data MCP scope"},
		{Method: "Client.UpdateDimensionProperties", ExcludedReason: "visual row/column sizing and hiding are outside the core MCP operational scope"},
		{Method: "Client.UpdateRange", Group: "write", Tool: "sheets_update_range"},
		{Method: "Client.UpdateSheetProperties", ExcludedReason: "sheet metadata/protection administration is outside the core MCP operational scope"},
		{Method: "Client.UpdateSpreadsheetProperties", ExcludedReason: "spreadsheet locale/timezone administration is outside the core MCP operational scope"},
		{Method: "Client.UpdateValues", ExcludedReason: "raw update endpoint is superseded by the validated sheets_update_range tool (Client.UpdateRange)"},
		{Method: "Client.UpdateValuesBatch", ExcludedReason: "multi-range batch update is excluded from the MCP server; use single-range sheets_update_range"},
		{Method: "Client.UpsertRows", ExcludedReason: "conditional bulk upsert can overwrite matching rows without pre-read before/after confirmation"},
	}
}
