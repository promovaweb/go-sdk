# Lista de ferramentas do toolkit Google Sheets (58 ações)

Referência das 58 ferramentas do toolkit Google Sheets na Composio cobertas pelo pacote `sheets`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/googlesheets>
- **Versão fixada padrão (`DefaultVersion`)**: `20261224_00`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `AddSheet` | `GOOGLESHEETS_ADD_SHEET` | Sheet | Escrita, sem retry |
| `AggregateColumnData` | `GOOGLESHEETS_AGGREGATE_COLUMN_DATA` | Column | Leitura |
| `AppendDimension` | `GOOGLESHEETS_APPEND_DIMENSION` | Dimension | Escrita, sem retry |
| `AppendValues` | `GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND` | Values | Escrita, sem retry |
| `AutoResizeDimensions` | `GOOGLESHEETS_AUTO_RESIZE_DIMENSIONS` | Resize | Escrita, sem retry |
| `BatchClearValues` | `GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_CLEAR` | Values | Exclusão definitiva, sem retry |
| `BatchClearValuesByDataFilter` | `GOOGLESHEETS_BATCH_CLEAR_VALUES_BY_DATA_FILTER` | Clear | Exclusão definitiva, sem retry |
| `BatchGet` | `GOOGLESHEETS_BATCH_GET` | Get | Leitura |
| `BatchGetValuesByDataFilter` | `GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_GET_BY_DATA_FILTER` | Values | Leitura |
| `BatchUpdate` | `GOOGLESHEETS_BATCH_UPDATE` | Update | `Deprecated`; Escrita, sem retry |
| `BatchUpdateValuesByDataFilter` | `GOOGLESHEETS_BATCH_UPDATE_VALUES_BY_DATA_FILTER` | Update | Escrita, sem retry |
| `ClearBasicFilter` | `GOOGLESHEETS_CLEAR_BASIC_FILTER` | Basic | Escrita, sem retry |
| `ClearValues` | `GOOGLESHEETS_CLEAR_VALUES` | Values | Exclusão definitiva, sem retry |
| `CopySheetTo` | `GOOGLESHEETS_SPREADSHEETS_SHEETS_COPY_TO` | Sheets | Escrita, sem retry |
| `CreateChart` | `GOOGLESHEETS_CREATE_CHART` | Chart | Escrita, sem retry |
| `CreateColumn` | `GOOGLESHEETS_CREATE_SPREADSHEET_COLUMN` | Spreadsheet | Escrita, sem retry |
| `CreateRow` | `GOOGLESHEETS_CREATE_SPREADSHEET_ROW` | Spreadsheet | Escrita, sem retry |
| `CreateSpreadsheet` | `GOOGLESHEETS_CREATE_GOOGLE_SHEET1` | Google | Escrita, sem retry |
| `DeleteChart` | `GOOGLESHEETS_DELETE_CHART` | Chart | Exclusão definitiva, sem retry |
| `DeleteDimension` | `GOOGLESHEETS_DELETE_DIMENSION` | Dimension | Exclusão definitiva, sem retry |
| `DeleteSheet` | `GOOGLESHEETS_DELETE_SHEET` | Sheet | Exclusão definitiva, sem retry |
| `ExecuteSQL` | `GOOGLESHEETS_EXECUTE_SQL` | Sql | `Deprecated`; Escrita, sem retry |
| `ExportDriveFile` | `GOOGLESHEETS_EXPORT_DRIVE_FILE` | Drive | Leitura |
| `ExportSheetAsPDF` | `GOOGLESHEETS_EXPORT_SHEET_AS_PDF` | Sheet | Leitura |
| `FindReplace` | `GOOGLESHEETS_FIND_REPLACE` | Replace | Escrita, sem retry |
| `FindWorksheetByTitle` | `GOOGLESHEETS_FIND_WORKSHEET_BY_TITLE` | Worksheet | `Deprecated`; Leitura |
| `FormatCell` | `GOOGLESHEETS_FORMAT_CELL` | Cell | Escrita, sem retry |
| `GetBatchValues` | `GOOGLESHEETS_GET_BATCH_VALUES` | Batch | `Deprecated`; Leitura |
| `GetConditionalFormatRules` | `GOOGLESHEETS_GET_CONDITIONAL_FORMAT_RULES` | Conditional | Leitura |
| `GetDataValidationRules` | `GOOGLESHEETS_GET_DATA_VALIDATION_RULES` | Data | Leitura |
| `GetDriveFileMetadata` | `GOOGLESHEETS_GET_DRIVE_FILE_METADATA` | Drive | Leitura |
| `GetSheetNames` | `GOOGLESHEETS_GET_SHEET_NAMES` | Sheet | Leitura |
| `GetSpreadsheetByDataFilter` | `GOOGLESHEETS_GET_SPREADSHEET_BY_DATA_FILTER` | Spreadsheet | Leitura |
| `GetSpreadsheetInfo` | `GOOGLESHEETS_GET_SPREADSHEET_INFO` | Spreadsheet | Leitura |
| `GetTableSchema` | `GOOGLESHEETS_GET_TABLE_SCHEMA` | Table | `Deprecated`; Leitura |
| `GetValues` | `GOOGLESHEETS_VALUES_GET` | Get | Leitura |
| `InsertDimension` | `GOOGLESHEETS_INSERT_DIMENSION` | Dimension | Escrita, sem retry |
| `ListCharts` | `GOOGLESHEETS_LIST_CHARTS` | Charts | Leitura |
| `ListDriveChanges` | `GOOGLESHEETS_LIST_DRIVE_CHANGES` | Drive | Leitura |
| `ListTables` | `GOOGLESHEETS_LIST_TABLES` | Tables | `Deprecated`; Leitura |
| `LookupRow` | `GOOGLESHEETS_LOOKUP_SPREADSHEET_ROW` | Spreadsheet | Leitura |
| `MoveChart` | `GOOGLESHEETS_MOVE_CHART` | Chart | Escrita, sem retry |
| `MoveSpreadsheetToFolder` | `GOOGLESHEETS_MOVE_SPREADSHEET_TO_FOLDER` | Spreadsheet | Escrita, sem retry |
| `MutateConditionalFormatRules` | `GOOGLESHEETS_MUTATE_CONDITIONAL_FORMAT_RULES` | Conditional | Escrita, sem retry |
| `QueryTable` | `GOOGLESHEETS_QUERY_TABLE` | Table | Leitura |
| `SearchDeveloperMetadata` | `GOOGLESHEETS_SEARCH_DEVELOPER_METADATA` | Developer | Leitura |
| `SearchSpreadsheets` | `GOOGLESHEETS_SEARCH_SPREADSHEETS` | Spreadsheets | Leitura |
| `SetBasicFilter` | `GOOGLESHEETS_SET_BASIC_FILTER` | Basic | Escrita, sem retry |
| `SetDataValidationRule` | `GOOGLESHEETS_SET_DATA_VALIDATION_RULE` | Data | Escrita, sem retry |
| `SheetFromJSON` | `GOOGLESHEETS_SHEET_FROM_JSON` | From | `Deprecated`; Escrita, sem retry |
| `SortRange` | `GOOGLESHEETS_SORT_RANGE` | Range | Escrita, sem retry |
| `UpdateChart` | `GOOGLESHEETS_UPDATE_CHART` | Chart | Escrita, sem retry |
| `UpdateDimensionProperties` | `GOOGLESHEETS_UPDATE_DIMENSION_PROPERTIES` | Dimension | Escrita, sem retry |
| `UpdateSheetProperties` | `GOOGLESHEETS_UPDATE_SHEET_PROPERTIES` | Sheet | Escrita, sem retry |
| `UpdateSpreadsheetProperties` | `GOOGLESHEETS_UPDATE_SPREADSHEET_PROPERTIES` | Spreadsheet | Escrita, sem retry |
| `UpdateValues` | `GOOGLESHEETS_VALUES_UPDATE` | Update | Escrita, sem retry |
| `UpdateValuesBatch` | `GOOGLESHEETS_UPDATE_VALUES_BATCH` | Values | Escrita, sem retry |
| `UpsertRows` | `GOOGLESHEETS_UPSERT_ROWS` | Rows | Escrita, sem retry |
