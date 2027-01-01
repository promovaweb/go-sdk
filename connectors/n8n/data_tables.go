package n8n

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"time"
)

// DataTablesService provides operations on n8n Data Tables, columns, and rows.
type DataTablesService struct {
	// client is the owning SDK client.
	client *Client
}

// DataTableColumnType identifies the data type of a Data Table column.
type DataTableColumnType string

// Documented Data Table column types.
const (
	DataTableColumnTypeString  DataTableColumnType = "string"
	DataTableColumnTypeNumber  DataTableColumnType = "number"
	DataTableColumnTypeBoolean DataTableColumnType = "boolean"
	DataTableColumnTypeDate    DataTableColumnType = "date"
)

// DataTable represents an n8n Data Table.
type DataTable struct {
	// ID is the unique data table identifier.
	ID string `json:"id"`
	// Name is the table display name.
	Name string `json:"name"`
	// ProjectID is the owning project identifier.
	ProjectID string `json:"projectId,omitempty"`
	// SizeBytes is the approximate storage size in bytes.
	SizeBytes int64 `json:"sizeBytes,omitempty"`
	// Columns holds the column definitions of the table.
	Columns []DataTableColumn `json:"columns,omitempty"`
	// CreatedAt is the timestamp when the table was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the table was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [DataTable] while preserving unknown fields in Extra.
func (d *DataTable) UnmarshalJSON(data []byte) error {
	type alias DataTable
	return unmarshalWithExtra(data, (*alias)(d), &d.Extra)
}

// MarshalJSON encodes a [DataTable] including any unknown fields in Extra.
func (d DataTable) MarshalJSON() ([]byte, error) {
	type alias DataTable
	return marshalWithExtra(alias(d), d.Extra)
}

// DataTableColumn represents a column in an n8n Data Table.
type DataTableColumn struct {
	// ID is the unique column identifier.
	ID string `json:"id,omitempty"`
	// DataTableID is the owning data table identifier.
	DataTableID string `json:"dataTableId,omitempty"`
	// Name is the column name.
	Name string `json:"name"`
	// Type is the column data type ("string", "number", "boolean", "date").
	Type DataTableColumnType `json:"type"`
	// Index is the zero-based column display order.
	Index int `json:"index,omitempty"`
	// CSVColumnName maps a CSV source column name during CSV table creation.
	CSVColumnName string `json:"csvColumnName,omitempty"`
	// CreatedAt is the timestamp when the column was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the column was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [DataTableColumn] while preserving unknown fields in Extra.
func (c *DataTableColumn) UnmarshalJSON(data []byte) error {
	type alias DataTableColumn
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes a [DataTableColumn] including any unknown fields in Extra.
func (c DataTableColumn) MarshalJSON() ([]byte, error) {
	type alias DataTableColumn
	return marshalWithExtra(alias(c), c.Extra)
}

// DataTableListOptions configures [DataTablesService.List] and
// [DataTablesService.All].
type DataTableListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Filter is an optional JSON-encoded filter string.
	Filter string
	// SortBy specifies the sort field and direction (for example, "name:asc").
	SortBy string
}

// toQuery converts DataTableListOptions into URL query parameters.
func (o DataTableListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if o.Filter != "" {
		q.Set("filter", o.Filter)
	}
	if o.SortBy != "" {
		q.Set("sortBy", o.SortBy)
	}
	return q
}

// DataTableCreate holds parameters for [DataTablesService.Create].
type DataTableCreate struct {
	// Name is the name of the new data table.
	Name string `json:"name"`
	// Columns defines the initial columns of the table.
	Columns []DataTableColumn `json:"columns,omitempty"`
	// ProjectID optionally sets the owning project.
	ProjectID string `json:"projectId,omitempty"`
	// FileID optionally references an uploaded CSV file to populate the table.
	FileID string `json:"fileId,omitempty"`
	// HasHeaders indicates whether the CSV file referenced by FileID has a header row.
	HasHeaders *bool `json:"hasHeaders,omitempty"`
}

// DataTableUpdate holds parameters for [DataTablesService.Update].
type DataTableUpdate struct {
	// Name is the new display name for the table.
	Name string `json:"name"`
}

// DataTableColumnCreate holds parameters for [DataTablesService.CreateColumn].
type DataTableColumnCreate struct {
	// Name is the column name.
	Name string `json:"name"`
	// Type is the column data type ("string", "number", "boolean", "date").
	Type DataTableColumnType `json:"type"`
	// Index is the optional zero-based column position.
	Index *int `json:"index,omitempty"`
}

// DataTableColumnUpdate holds parameters for [DataTablesService.UpdateColumn].
type DataTableColumnUpdate struct {
	// Name updates the column name.
	Name string `json:"name,omitempty"`
	// Index updates the zero-based column position.
	Index *int `json:"index,omitempty"`
}

// DataTableRow represents a single row in a Data Table. Standard metadata
// fields (id, createdAt, updatedAt, dryRunState) are decoded into typed fields
// and all user-defined column values are preserved in Values.
type DataTableRow struct {
	// ID is the auto-incrementing row identifier.
	ID int64 `json:"id,omitempty"`
	// CreatedAt is the row creation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the row last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// DryRunState is set to "before" or "after" when dryRun is enabled.
	DryRunState string `json:"dryRunState,omitempty"`
	// Values holds the full JSON object including user-defined column values.
	Values map[string]any `json:"-"`
}

// UnmarshalJSON decodes a Data Table row object (or null) while preserving
// user-defined column values in Values.
func (r *DataTableRow) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*r = DataTableRow{}
		return nil
	}
	type alias DataTableRow
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	var vals map[string]any
	_ = json.Unmarshal(data, &vals)
	*r = DataTableRow(a)
	r.Values = vals
	return nil
}

// DataTableRowFilterCondition defines a single predicate inside
// [DataTableRowFilter].
type DataTableRowFilterCondition struct {
	// ColumnName is the column to test.
	ColumnName string `json:"columnName"`
	// Condition is the comparison operator (for example, "eq", "neq", "gt").
	Condition string `json:"condition"`
	// Value is the comparison value (string, number, boolean, or null).
	Value any `json:"value"`
}

// DataTableRowFilter groups filter conditions with "and" or "or" logic.
type DataTableRowFilter struct {
	// Type is the boolean combinator ("and" or "or").
	Type string `json:"type"`
	// Filters holds the list of column filter predicates.
	Filters []DataTableRowFilterCondition `json:"filters"`
}

// DataTableRowsListOptions configures [DataTablesService.ListRows].
type DataTableRowsListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Filter is an optional JSON-encoded filter expression.
	Filter string
	// SortBy specifies the sort column and direction.
	SortBy string
	// Search filters rows by substring search.
	Search string
}

// toQuery converts DataTableRowsListOptions into URL query parameters.
func (o DataTableRowsListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if o.Filter != "" {
		q.Set("filter", o.Filter)
	}
	if o.SortBy != "" {
		q.Set("sortBy", o.SortBy)
	}
	if o.Search != "" {
		q.Set("search", o.Search)
	}
	return q
}

// DataTableRowsInsertRequest holds parameters for [DataTablesService.InsertRows].
type DataTableRowsInsertRequest struct {
	// Data holds the list of row objects to insert.
	Data []map[string]any `json:"data"`
	// ReturnType controls the response format ("all", "count", or "id").
	ReturnType string `json:"returnType,omitempty"`
}

// DataTableRowsInsertResult holds the response from [DataTablesService.InsertRows],
// which varies depending on ReturnType ("count", "id", or "all").
type DataTableRowsInsertResult struct {
	// Success is true when ReturnType is "count".
	Success bool `json:"success,omitempty"`
	// InsertedRows is the inserted row count when ReturnType is "count".
	InsertedRows int `json:"insertedRows,omitempty"`
	// Rows holds inserted rows (or row IDs) when ReturnType is "all" or "id".
	Rows []DataTableRow `json:"-"`
	// Raw preserves the raw JSON payload for custom decoding.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes any of the three insert response shapes (count object,
// ID array, full row array) or JSON null.
func (r *DataTableRowsInsertResult) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*r = DataTableRowsInsertResult{}
		return nil
	}
	r.Raw = append(json.RawMessage(nil), data...)
	if len(data) > 0 && data[0] == '[' {
		var rows []DataTableRow
		if err := json.Unmarshal(data, &rows); err != nil {
			return err
		}
		r.Rows = rows
		r.Success = true
		r.InsertedRows = len(rows)
		return nil
	}
	type countObj struct {
		Success      bool `json:"success"`
		InsertedRows int  `json:"insertedRows"`
	}
	var c countObj
	if err := json.Unmarshal(data, &c); err != nil {
		return err
	}
	r.Success = c.Success
	r.InsertedRows = c.InsertedRows
	return nil
}

// DataTableRowsMutationRequest holds parameters for
// [DataTablesService.UpdateRows] and [DataTablesService.UpsertRow].
type DataTableRowsMutationRequest struct {
	// Filter selects which rows to update or match for upsert.
	Filter DataTableRowFilter `json:"filter"`
	// Data holds the column values to set.
	Data map[string]any `json:"data"`
	// ReturnData requests the affected rows in the response when true.
	ReturnData *bool `json:"returnData,omitempty"`
	// DryRun previews changes without modifying rows when true.
	DryRun *bool `json:"dryRun,omitempty"`
}

// DataTableRowsDeleteOptions configures [DataTablesService.DeleteRows].
type DataTableRowsDeleteOptions struct {
	// Filter is the JSON-encoded filter selecting rows to delete.
	Filter string
	// ReturnData requests the deleted rows in the response when true.
	ReturnData *bool
	// DryRun previews deletions without removing rows when true.
	DryRun *bool
}

// toQuery converts DataTableRowsDeleteOptions into URL query parameters.
func (o DataTableRowsDeleteOptions) toQuery() url.Values {
	q := url.Values{}
	if o.Filter != "" {
		q.Set("filter", o.Filter)
	}
	if v, ok := formatQueryBool(o.ReturnData); ok {
		q.Set("returnData", v)
	}
	if v, ok := formatQueryBool(o.DryRun); ok {
		q.Set("dryRun", v)
	}
	return q
}

// DataTableRowsMutationResult holds the response from
// [DataTablesService.UpdateRows], [DataTablesService.UpsertRow], and
// [DataTablesService.DeleteRows], which may be a boolean or an array of rows.
type DataTableRowsMutationResult struct {
	// OK is set when the server returns a boolean status (returnData=false).
	OK bool `json:"-"`
	// Rows holds the affected or previewed rows when returnData or dryRun is true.
	Rows []DataTableRow `json:"-"`
	// Raw preserves the raw JSON response payload.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes either a JSON boolean, an array of rows, or JSON null.
func (r *DataTableRowsMutationResult) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*r = DataTableRowsMutationResult{}
		return nil
	}
	r.Raw = append(json.RawMessage(nil), data...)
	if len(data) > 0 && data[0] == '[' {
		var rows []DataTableRow
		if err := json.Unmarshal(data, &rows); err != nil {
			return err
		}
		r.Rows = rows
		r.OK = true
		return nil
	}
	var ok bool
	if err := json.Unmarshal(data, &ok); err != nil {
		return err
	}
	r.OK = ok
	return nil
}

// DataTableClearResult is returned by [DataTablesService.ClearRows].
type DataTableClearResult struct {
	// DeletedCount is the number of rows removed from the table.
	DeletedCount int `json:"deletedCount"`
}

// List returns a single page of data tables.
func (s *DataTablesService) List(ctx context.Context, opts DataTableListOptions) (Page[DataTable], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[DataTable]{}, nil, err
	}
	var out Page[DataTable]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"data-tables"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// All returns an iterator over all data tables matching opts.
func (s *DataTablesService) All(ctx context.Context, opts DataTableListOptions) iter.Seq2[DataTable, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[DataTable], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates a new data table.
func (s *DataTablesService) Create(ctx context.Context, in DataTableCreate, opts ...CallOption) (*DataTable, *Response, error) {
	var out DataTable
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"data-tables"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Get retrieves a data table by ID.
func (s *DataTablesService) Get(ctx context.Context, dataTableID string) (*DataTable, *Response, error) {
	var out DataTable
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"data-tables", dataTableID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Update renames a data table.
func (s *DataTablesService) Update(ctx context.Context, dataTableID string, in DataTableUpdate, opts ...CallOption) (*DataTable, *Response, error) {
	var out DataTable
	resp, err := s.client.doAPI(ctx, http.MethodPatch, []string{"data-tables", dataTableID}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Delete permanently deletes a data table and all of its rows. This operation
// deletes data and is never retried automatically unless [WithIdempotencyKey]
// is supplied.
func (s *DataTablesService) Delete(ctx context.Context, dataTableID string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"data-tables", dataTableID}, nil, nil, nil, opts...)
}

// Dependencies returns a page of workflows or resources that depend on a data
// table.
func (s *DataTablesService) Dependencies(ctx context.Context, dataTableID string, opts ListOptions) (*DependencyList, *Response, error) {
	if err := opts.validate(); err != nil {
		return nil, nil, err
	}
	var out DependencyList
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"data-tables", dataTableID, "dependencies"}, opts.toQuery(), nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListColumns returns all columns of a data table.
func (s *DataTablesService) ListColumns(ctx context.Context, dataTableID string) ([]DataTableColumn, *Response, error) {
	var out []DataTableColumn
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"data-tables", dataTableID, "columns"}, nil, nil, &out)
	return out, resp, err
}

// CreateColumn adds a column to a data table.
func (s *DataTablesService) CreateColumn(ctx context.Context, dataTableID string, in DataTableColumnCreate, opts ...CallOption) (*DataTableColumn, *Response, error) {
	var out DataTableColumn
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"data-tables", dataTableID, "columns"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateColumn updates a column in a data table.
func (s *DataTablesService) UpdateColumn(ctx context.Context, dataTableID, columnID string, in DataTableColumnUpdate, opts ...CallOption) (*DataTableColumn, *Response, error) {
	var out DataTableColumn
	resp, err := s.client.doAPI(ctx, http.MethodPatch, []string{"data-tables", dataTableID, "columns", columnID}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteColumn permanently removes a column and its stored values from a data
// table. This operation deletes data and is never retried automatically unless
// [WithIdempotencyKey] is supplied.
func (s *DataTablesService) DeleteColumn(ctx context.Context, dataTableID, columnID string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"data-tables", dataTableID, "columns", columnID}, nil, nil, nil, opts...)
}

// ListRows returns a page of rows from a data table.
func (s *DataTablesService) ListRows(ctx context.Context, dataTableID string, opts DataTableRowsListOptions) (Page[DataTableRow], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[DataTableRow]{}, nil, err
	}
	var out Page[DataTableRow]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"data-tables", dataTableID, "rows"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// InsertRows inserts one or more rows into a data table.
func (s *DataTablesService) InsertRows(ctx context.Context, dataTableID string, in DataTableRowsInsertRequest, opts ...CallOption) (*DataTableRowsInsertResult, *Response, error) {
	var out DataTableRowsInsertResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"data-tables", dataTableID, "rows"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpsertRow inserts or updates rows matching in.Filter.
func (s *DataTablesService) UpsertRow(ctx context.Context, dataTableID string, in DataTableRowsMutationRequest, opts ...CallOption) (*DataTableRowsMutationResult, *Response, error) {
	var out DataTableRowsMutationResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"data-tables", dataTableID, "rows", "upsert"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateRows updates rows matching in.Filter.
func (s *DataTablesService) UpdateRows(ctx context.Context, dataTableID string, in DataTableRowsMutationRequest, opts ...CallOption) (*DataTableRowsMutationResult, *Response, error) {
	var out DataTableRowsMutationResult
	resp, err := s.client.doAPI(ctx, http.MethodPatch, []string{"data-tables", dataTableID, "rows", "update"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteRows permanently deletes rows matching opts.Filter. This operation
// deletes data and is never retried automatically unless [WithIdempotencyKey]
// is supplied.
func (s *DataTablesService) DeleteRows(ctx context.Context, dataTableID string, opts DataTableRowsDeleteOptions, callOpts ...CallOption) (*DataTableRowsMutationResult, *Response, error) {
	var out DataTableRowsMutationResult
	resp, err := s.client.doAPI(ctx, http.MethodDelete, []string{"data-tables", dataTableID, "rows", "delete"}, opts.toQuery(), nil, &out, callOpts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ClearRows permanently deletes all rows in a data table (truncates the table).
// This operation deletes data and is never retried automatically unless
// [WithIdempotencyKey] is supplied.
func (s *DataTablesService) ClearRows(ctx context.Context, dataTableID string, opts ...CallOption) (*DataTableClearResult, *Response, error) {
	var out DataTableClearResult
	resp, err := s.client.doAPI(ctx, http.MethodDelete, []string{"data-tables", dataTableID, "rows", "clear"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
