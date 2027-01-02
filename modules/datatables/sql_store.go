package datatables

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// SQLStoreOption configura o comportamento de SQLStore.
type SQLStoreOption func(*SQLStore)

// WithPostgresPlaceholders reescreve placeholders "?" para "$1, $2, ..."
// para compatibilidade com PostgreSQL e drivers compatíveis.
func WithPostgresPlaceholders() SQLStoreOption {
	return func(s *SQLStore) {
		s.postgres = true
		if s.dialect == DialectGeneric {
			// Mantém DialectGeneric a menos que WithStoreDialect ou Service.WithDialect configure explicitamente.
		}
	}
}

// WithStoreDialect define o dialeto padrão do SQLStore para pushdown SQL opcional.
func WithStoreDialect(d Dialect) SQLStoreOption {
	return func(s *SQLStore) {
		if d.Valid() {
			s.dialect = d
			if d == DialectPostgres {
				s.postgres = true
			}
		}
	}
}

// SQLStore implementa Store e DialectQueryableStore sobre *sql.DB (zero CGO).
type SQLStore struct {
	db       *sql.DB
	postgres bool
	dialect  Dialect
}

// NewSQLStore cria um SQLStore a partir de um *sql.DB existente.
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error) {
	if db == nil {
		return nil, ErrNilDB
	}
	s := &SQLStore{
		db:      db,
		dialect: DialectGeneric,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s, nil
}

// rebind converte placeholders "?" em "$1, $2, ..." quando postgres=true.
func (s *SQLStore) rebind(query string) string {
	if !s.postgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(idx))
			idx++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

func formatSQLTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func parseSQLTime(raw string) time.Time {
	if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return t.UTC()
	}
	t, _ := time.Parse(time.RFC3339, raw)
	return t.UTC()
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func marshalMapJSON(m map[string]any) (string, error) {
	if m == nil {
		return "{}", nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func unmarshalMapJSON(raw string) (map[string]any, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return map[string]any{}, nil
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(trimmed)))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	return normalizeJSONNumbersMap(m), nil
}

func normalizeJSONNumbersMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = normalizeJSONNumbersAny(v)
	}
	return out
}

func normalizeJSONNumbersAny(v any) any {
	switch val := v.(type) {
	case json.Number:
		s := val.String()
		if !strings.ContainsAny(s, ".eE") {
			if i, err := val.Int64(); err == nil {
				return i
			}
		}
		if f, err := val.Float64(); err == nil {
			return f
		}
		return s
	case map[string]any:
		return normalizeJSONNumbersMap(val)
	case []any:
		out := make([]any, len(val))
		for i, elem := range val {
			out[i] = normalizeJSONNumbersAny(elem)
		}
		return out
	default:
		return val
	}
}

func marshalAnyJSON(v any) (string, error) {
	if v == nil {
		return "null", nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func unmarshalAnyJSON(raw string) (any, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(trimmed)))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return normalizeJSONNumbersAny(v), nil
}

func marshalStringSliceJSON(items []string) (string, error) {
	if len(items) == 0 {
		return "[]", nil
	}
	b, err := json.Marshal(items)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func unmarshalStringSliceJSON(raw string) ([]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" || trimmed == "[]" {
		return nil, nil
	}
	var out []string
	if err := json.Unmarshal([]byte(trimmed), &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *SQLStore) CreateTable(ctx context.Context, table Table) error {
	schemaJSON, err := marshalMapJSON(table.JSONSchema)
	if err != nil {
		return err
	}
	q := s.rebind(`INSERT INTO dt_tables (
		id, tenant_id, slug, name, description, mode, json_schema_json, created_by, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	_, err = s.db.ExecContext(ctx, q,
		table.ID, table.TenantID, table.Slug, table.Name, table.Description,
		string(table.Mode), schemaJSON, table.CreatedBy,
		formatSQLTime(table.CreatedAt), formatSQLTime(table.UpdatedAt),
	)
	if err != nil {
		return err
	}
	for _, col := range table.Columns {
		if err := s.insertColumn(ctx, table.TenantID, table.ID, col); err != nil {
			return err
		}
	}
	return nil
}

func (s *SQLStore) insertColumn(ctx context.Context, tenantID, tableID string, col Column) error {
	optsJSON, err := marshalStringSliceJSON(col.Options)
	if err != nil {
		return err
	}
	defJSON, err := marshalAnyJSON(col.DefaultValue)
	if err != nil {
		return err
	}
	q := s.rebind(`INSERT INTO dt_columns (
		id, tenant_id, table_id, col_key, name, description, col_type,
		required, is_unique, options_json, default_value_json, relation_table_id,
		position, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	_, err = s.db.ExecContext(ctx, q,
		col.ID, tenantID, tableID, col.Key, col.Name, col.Description, string(col.Type),
		boolToInt(col.Required), boolToInt(col.Unique), optsJSON, defJSON, col.RelationTableID,
		col.Position, formatSQLTime(col.CreatedAt), formatSQLTime(col.UpdatedAt),
	)
	return err
}

func (s *SQLStore) GetTable(ctx context.Context, tenantID, tableID string) (Table, error) {
	q := s.rebind(`SELECT id, tenant_id, slug, name, description, mode, json_schema_json, created_by, created_at, updated_at
		FROM dt_tables WHERE tenant_id = ? AND id = ?`)
	tbl, err := s.scanSingleTable(ctx, q, tenantID, tableID)
	if err != nil {
		return Table{}, err
	}
	cols, err := s.listColumns(ctx, tenantID, tbl.ID)
	if err != nil {
		return Table{}, err
	}
	tbl.Columns = cols
	return tbl, nil
}

func (s *SQLStore) GetTableBySlug(ctx context.Context, tenantID, slug string) (Table, error) {
	q := s.rebind(`SELECT id, tenant_id, slug, name, description, mode, json_schema_json, created_by, created_at, updated_at
		FROM dt_tables WHERE tenant_id = ? AND slug = ?`)
	tbl, err := s.scanSingleTable(ctx, q, tenantID, slug)
	if err != nil {
		return Table{}, err
	}
	cols, err := s.listColumns(ctx, tenantID, tbl.ID)
	if err != nil {
		return Table{}, err
	}
	tbl.Columns = cols
	return tbl, nil
}

func (s *SQLStore) scanSingleTable(ctx context.Context, query string, args ...any) (Table, error) {
	var t Table
	var modeRaw, schemaRaw, createdRaw, updatedRaw string
	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&t.ID, &t.TenantID, &t.Slug, &t.Name, &t.Description,
		&modeRaw, &schemaRaw, &t.CreatedBy, &createdRaw, &updatedRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Table{}, ErrNotFound
	}
	if err != nil {
		return Table{}, err
	}
	t.Mode = TableMode(modeRaw)
	if strings.TrimSpace(schemaRaw) != "" && strings.TrimSpace(schemaRaw) != "{}" {
		m, err := unmarshalMapJSON(schemaRaw)
		if err != nil {
			return Table{}, err
		}
		if len(m) > 0 {
			t.JSONSchema = m
		}
	}
	t.CreatedAt = parseSQLTime(createdRaw)
	t.UpdatedAt = parseSQLTime(updatedRaw)
	return t, nil
}

func (s *SQLStore) ListTables(ctx context.Context, tenantID string) ([]Table, error) {
	q := s.rebind(`SELECT id, tenant_id, slug, name, description, mode, json_schema_json, created_by, created_at, updated_at
		FROM dt_tables WHERE tenant_id = ? ORDER BY created_at ASC, slug ASC`)
	rows, err := s.db.QueryContext(ctx, q, tenantID)
	if err != nil {
		return nil, err
	}
	var out []Table
	for rows.Next() {
		var t Table
		var modeRaw, schemaRaw, createdRaw, updatedRaw string
		if err := rows.Scan(
			&t.ID, &t.TenantID, &t.Slug, &t.Name, &t.Description,
			&modeRaw, &schemaRaw, &t.CreatedBy, &createdRaw, &updatedRaw,
		); err != nil {
			rows.Close()
			return nil, err
		}
		t.Mode = TableMode(modeRaw)
		if strings.TrimSpace(schemaRaw) != "" && strings.TrimSpace(schemaRaw) != "{}" {
			m, err := unmarshalMapJSON(schemaRaw)
			if err != nil {
				rows.Close()
				return nil, err
			}
			if len(m) > 0 {
				t.JSONSchema = m
			}
		}
		t.CreatedAt = parseSQLTime(createdRaw)
		t.UpdatedAt = parseSQLTime(updatedRaw)
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	if out == nil {
		return []Table{}, nil
	}
	for i := range out {
		cols, err := s.listColumns(ctx, tenantID, out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Columns = cols
	}
	return out, nil
}

func (s *SQLStore) listColumns(ctx context.Context, tenantID, tableID string) ([]Column, error) {
	q := s.rebind(`SELECT id, tenant_id, table_id, col_key, name, description, col_type,
		required, is_unique, options_json, default_value_json, relation_table_id,
		position, created_at, updated_at
		FROM dt_columns WHERE tenant_id = ? AND table_id = ? ORDER BY position ASC, col_key ASC`)
	rows, err := s.db.QueryContext(ctx, q, tenantID, tableID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cols []Column
	for rows.Next() {
		var c Column
		var typeRaw, optsRaw, defRaw, createdRaw, updatedRaw string
		var reqInt, uniqInt int
		if err := rows.Scan(
			&c.ID, &c.TenantID, &c.TableID, &c.Key, &c.Name, &c.Description, &typeRaw,
			&reqInt, &uniqInt, &optsRaw, &defRaw, &c.RelationTableID,
			&c.Position, &createdRaw, &updatedRaw,
		); err != nil {
			return nil, err
		}
		c.Type = ColumnType(typeRaw)
		c.Required = reqInt != 0
		c.Unique = uniqInt != 0
		if c.Options, err = unmarshalStringSliceJSON(optsRaw); err != nil {
			return nil, err
		}
		if c.DefaultValue, err = unmarshalAnyJSON(defRaw); err != nil {
			return nil, err
		}
		c.CreatedAt = parseSQLTime(createdRaw)
		c.UpdatedAt = parseSQLTime(updatedRaw)
		cols = append(cols, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	slices.SortFunc(cols, func(a, b Column) int {
		if a.Position != b.Position {
			return a.Position - b.Position
		}
		return strings.Compare(a.Key, b.Key)
	})
	return cols, nil
}

func (s *SQLStore) UpdateTable(ctx context.Context, table Table) error {
	schemaJSON, err := marshalMapJSON(table.JSONSchema)
	if err != nil {
		return err
	}
	q := s.rebind(`UPDATE dt_tables SET
		slug = ?, name = ?, description = ?, mode = ?, json_schema_json = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, q,
		table.Slug, table.Name, table.Description, string(table.Mode), schemaJSON, formatSQLTime(table.UpdatedAt),
		table.TenantID, table.ID,
	)
	if err != nil {
		return err
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}

	delCols := s.rebind(`DELETE FROM dt_columns WHERE tenant_id = ? AND table_id = ?`)
	if _, err := s.db.ExecContext(ctx, delCols, table.TenantID, table.ID); err != nil {
		return err
	}
	for _, col := range table.Columns {
		if err := s.insertColumn(ctx, table.TenantID, table.ID, col); err != nil {
			return err
		}
	}
	return nil
}

func (s *SQLStore) DeleteTable(ctx context.Context, tenantID, tableID string) error {
	delRows := s.rebind(`DELETE FROM dt_rows WHERE tenant_id = ? AND table_id = ?`)
	if _, err := s.db.ExecContext(ctx, delRows, tenantID, tableID); err != nil {
		return err
	}
	delCols := s.rebind(`DELETE FROM dt_columns WHERE tenant_id = ? AND table_id = ?`)
	if _, err := s.db.ExecContext(ctx, delCols, tenantID, tableID); err != nil {
		return err
	}
	delTbl := s.rebind(`DELETE FROM dt_tables WHERE tenant_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, delTbl, tenantID, tableID)
	if err != nil {
		return err
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) InsertRow(ctx context.Context, row Row) error {
	dataJSON, err := marshalMapJSON(row.Data)
	if err != nil {
		return err
	}
	q := s.rebind(`INSERT INTO dt_rows (
		id, tenant_id, table_id, data_json, created_by, updated_by, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	_, err = s.db.ExecContext(ctx, q,
		row.ID, row.TenantID, row.TableID, dataJSON,
		row.CreatedBy, row.UpdatedBy,
		formatSQLTime(row.CreatedAt), formatSQLTime(row.UpdatedAt),
	)
	return err
}

func (s *SQLStore) GetRow(ctx context.Context, tenantID, tableID, rowID string) (Row, error) {
	q := s.rebind(`SELECT id, tenant_id, table_id, data_json, created_by, updated_by, created_at, updated_at
		FROM dt_rows WHERE tenant_id = ? AND table_id = ? AND id = ?`)
	var r Row
	var dataRaw, createdRaw, updatedRaw string
	err := s.db.QueryRowContext(ctx, q, tenantID, tableID, rowID).Scan(
		&r.ID, &r.TenantID, &r.TableID, &dataRaw,
		&r.CreatedBy, &r.UpdatedBy, &createdRaw, &updatedRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Row{}, ErrNotFound
	}
	if err != nil {
		return Row{}, err
	}
	r.Data, err = unmarshalMapJSON(dataRaw)
	if err != nil {
		return Row{}, err
	}
	r.CreatedAt = parseSQLTime(createdRaw)
	r.UpdatedAt = parseSQLTime(updatedRaw)
	return r, nil
}

func (s *SQLStore) UpdateRow(ctx context.Context, row Row) error {
	dataJSON, err := marshalMapJSON(row.Data)
	if err != nil {
		return err
	}
	q := s.rebind(`UPDATE dt_rows SET
		data_json = ?, updated_by = ?, updated_at = ?
		WHERE tenant_id = ? AND table_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, q,
		dataJSON, row.UpdatedBy, formatSQLTime(row.UpdatedAt),
		row.TenantID, row.TableID, row.ID,
	)
	if err != nil {
		return err
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) DeleteRow(ctx context.Context, tenantID, tableID, rowID string) error {
	q := s.rebind(`DELETE FROM dt_rows WHERE tenant_id = ? AND table_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, q, tenantID, tableID, rowID)
	if err != nil {
		return err
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) ListRows(ctx context.Context, tenantID, tableID string) ([]Row, error) {
	q := s.rebind(`SELECT id, tenant_id, table_id, data_json, created_by, updated_by, created_at, updated_at
		FROM dt_rows WHERE tenant_id = ? AND table_id = ? ORDER BY created_at ASC, id ASC`)
	return s.queryRowsSQL(ctx, q, tenantID, tableID)
}

func (s *SQLStore) queryRowsSQL(ctx context.Context, query string, args ...any) ([]Row, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Row{}
	for rows.Next() {
		var r Row
		var dataRaw, createdRaw, updatedRaw string
		if err := rows.Scan(
			&r.ID, &r.TenantID, &r.TableID, &dataRaw,
			&r.CreatedBy, &r.UpdatedBy, &createdRaw, &updatedRaw,
		); err != nil {
			return nil, err
		}
		dataMap, err := unmarshalMapJSON(dataRaw)
		if err != nil {
			return nil, err
		}
		r.Data = dataMap
		r.CreatedAt = parseSQLTime(createdRaw)
		r.UpdatedAt = parseSQLTime(updatedRaw)
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// QueryRowsWithDialect tenta acelerar filtros simples com SQL nativo do dialeto selecionado
// (DialectSQLite, DialectPostgres, DialectMySQL) e faz fallback automático para o motor
// Go universal (ListRows + ExecuteQuery) quando o filtro usa operadores não pusháveis ou o driver não suporta a função JSON.
func (s *SQLStore) QueryRowsWithDialect(ctx context.Context, tenantID, tableID string, q Query, dialect Dialect) (QueryResult, error) {
	if err := ValidateQuery(q); err != nil {
		return QueryResult{}, err
	}
	effective := dialect
	if effective == "" || effective == DialectGeneric {
		effective = s.dialect
	}
	if effective != DialectGeneric {
		sqlWhere, extraArgs, ok := BuildDialectPushdown(effective, q)
		if ok && sqlWhere != "" {
			rawQuery := `SELECT id, tenant_id, table_id, data_json, created_by, updated_by, created_at, updated_at
				FROM dt_rows WHERE tenant_id = ? AND table_id = ? AND ` + sqlWhere + ` ORDER BY created_at ASC, id ASC`
			bound := s.rebind(rawQuery)
			args := make([]any, 0, 2+len(extraArgs))
			args = append(args, tenantID, tableID)
			args = append(args, extraArgs...)
			if candidateRows, err := s.queryRowsSQL(ctx, bound, args...); err == nil {
				return ExecuteQuery(candidateRows, q)
			}
		}
	}

	allRows, err := s.ListRows(ctx, tenantID, tableID)
	if err != nil {
		return QueryResult{}, err
	}
	return ExecuteQuery(allRows, q)
}

// BuildDialectPushdown constrói uma cláusula SQL parametrizada segura para filtros simples
// nos dialetos SQLite, PostgreSQL e MySQL. Retorna ok=false quando a query deve usar apenas o motor Go.
func BuildDialectPushdown(dialect Dialect, q Query) (string, []any, bool) {
	if dialect == DialectGeneric || !dialect.Valid() {
		return "", nil, false
	}

	var clauses []string
	var args []any

	if q.Filter != nil {
		c, a, ok := buildFilterPushdown(dialect, *q.Filter)
		if !ok {
			return "", nil, false
		}
		if c != "" {
			clauses = append(clauses, c)
			args = append(args, a...)
		}
	}

	if len(q.Filters) > 0 {
		subClauses := make([]string, 0, len(q.Filters))
		for _, f := range q.Filters {
			c, a, ok := buildFilterPushdown(dialect, f)
			if !ok {
				return "", nil, false
			}
			if c != "" {
				subClauses = append(subClauses, c)
				args = append(args, a...)
			}
		}
		if len(subClauses) > 0 {
			joiner := " AND "
			if q.Logic == LogicOr {
				joiner = " OR "
			}
			clauses = append(clauses, "("+strings.Join(subClauses, joiner)+")")
		}
	}

	if strings.TrimSpace(q.Search) != "" {
		clauses = append(clauses, "LOWER(data_json) LIKE ?")
		args = append(args, "%"+strings.ToLower(strings.TrimSpace(q.Search))+"%")
	}

	if len(clauses) == 0 {
		return "", nil, false
	}
	return strings.Join(clauses, " AND "), args, true
}

func buildFilterPushdown(dialect Dialect, f Filter) (string, []any, bool) {
	if len(f.Filters) > 0 || strings.TrimSpace(f.Field) == "" {
		return "", nil, false
	}
	segments, ok := safeJSONPathSegments(f.Field)
	if !ok {
		return "", nil, false
	}
	op := f.Op
	if op == "" {
		op = OpEq
	}
	expr, ok := jsonExtractExpr(dialect, segments)
	if !ok {
		return "", nil, false
	}

	switch op {
	case OpEq:
		s, ok := scalarPushdownString(f.Value)
		if !ok {
			return "", nil, false
		}
		return fmt.Sprintf("%s = ?", expr), []any{s}, true
	case OpNeq:
		s, ok := scalarPushdownString(f.Value)
		if !ok {
			return "", nil, false
		}
		return fmt.Sprintf("(%s IS NULL OR %s <> ?)", expr, expr), []any{s}, true
	case OpIsNull:
		return fmt.Sprintf("%s IS NULL", expr), nil, true
	case OpNotNull:
		return fmt.Sprintf("%s IS NOT NULL", expr), nil, true
	case OpContains:
		s, ok := f.Value.(string)
		if !ok {
			return "", nil, false
		}
		return fmt.Sprintf("LOWER(%s) LIKE ?", expr), []any{"%" + strings.ToLower(s) + "%"}, true
	case OpStartsWith:
		s, ok := f.Value.(string)
		if !ok {
			return "", nil, false
		}
		return fmt.Sprintf("LOWER(%s) LIKE ?", expr), []any{strings.ToLower(s) + "%"}, true
	case OpEndsWith:
		s, ok := f.Value.(string)
		if !ok {
			return "", nil, false
		}
		return fmt.Sprintf("LOWER(%s) LIKE ?", expr), []any{"%" + strings.ToLower(s)}, true
	default:
		return "", nil, false
	}
}

func safeJSONPathSegments(field string) ([]string, bool) {
	parts := strings.Split(strings.TrimSpace(field), ".")
	if len(parts) == 0 {
		return nil, false
	}
	for _, p := range parts {
		if p == "" || len(p) > 64 {
			return nil, false
		}
		for i := 0; i < len(p); i++ {
			c := p[i]
			valid := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
			if !valid {
				return nil, false
			}
		}
	}
	return parts, true
}

func jsonExtractExpr(dialect Dialect, segments []string) (string, bool) {
	switch dialect {
	case DialectSQLite:
		return fmt.Sprintf("CAST(json_extract(data_json, '$.%s') AS TEXT)", strings.Join(segments, ".")), true
	case DialectMySQL:
		return fmt.Sprintf("JSON_UNQUOTE(JSON_EXTRACT(data_json, '$.%s'))", strings.Join(segments, ".")), true
	case DialectPostgres:
		if len(segments) == 1 {
			return fmt.Sprintf("(data_json::jsonb ->> '%s')", segments[0]), true
		}
		return fmt.Sprintf("(data_json::jsonb #>> '{%s}')", strings.Join(segments, ",")), true
	default:
		return "", false
	}
}

func scalarPushdownString(v any) (string, bool) {
	switch val := v.(type) {
	case string:
		return val, true
	case int:
		return strconv.Itoa(val), true
	case int64:
		return strconv.FormatInt(val, 10), true
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64), true
	case bool:
		return strconv.FormatBool(val), true
	default:
		return "", false
	}
}
