package customfields

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// SQLStoreOption configures a SQLStore.
type SQLStoreOption func(*SQLStore)

// WithPostgresPlaceholders switches SQL parameter placeholders from ? (SQLite/MySQL/D1)
// to $1, $2, ... (PostgreSQL).
func WithPostgresPlaceholders() SQLStoreOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore persists polymorphic custom field definitions and values in any
// database/sql compatible engine without CGO.
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore constructs a SQLStore wrapping db.
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error) {
	if db == nil {
		return nil, ErrNilDB
	}
	s := &SQLStore{db: db}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s, nil
}

// rebind converts ? placeholders to $1, $2, ... when PostgreSQL mode is enabled.
func (s *SQLStore) rebind(query string) string {
	if !s.postgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			fmt.Fprintf(&b, "$%d", idx)
			idx++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

const selectDefinitionCols = `id, tenant_id, entity_type, field_key, label, description, field_group, position, field_type, validation_json, default_value_json, searchable, read_only, internal_only, active, archived_at, created_at, updated_at`

// CreateDefinition inserts a FieldDefinition into custom_field_definitions.
func (s *SQLStore) CreateDefinition(ctx context.Context, def FieldDefinition) error {
	valBytes, err := json.Marshal(def.Validation)
	if err != nil {
		return fmt.Errorf("customfields: marshal validation: %w", err)
	}
	var defVal sql.NullString
	if def.DefaultValue != nil {
		raw, err := json.Marshal(def.DefaultValue)
		if err != nil {
			return fmt.Errorf("customfields: marshal default_value: %w", err)
		}
		defVal = sql.NullString{String: string(raw), Valid: true}
	}
	var archivedAt sql.NullTime
	if def.ArchivedAt != nil {
		archivedAt = sql.NullTime{Time: def.ArchivedAt.UTC(), Valid: true}
	}

	const q = `INSERT INTO custom_field_definitions (
		id, tenant_id, entity_type, field_key, label, description, field_group,
		position, field_type, validation_json, default_value_json,
		searchable, read_only, internal_only, active, archived_at, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err = s.db.ExecContext(
		ctx,
		s.rebind(q),
		def.ID,
		def.TenantID,
		def.EntityType,
		def.Key,
		def.Label,
		def.Description,
		def.Group,
		def.Position,
		string(def.Type),
		string(valBytes),
		defVal,
		def.Searchable,
		def.ReadOnly,
		def.InternalOnly,
		def.Active,
		archivedAt,
		def.CreatedAt.UTC(),
		def.UpdatedAt.UTC(),
	)
	if err != nil {
		if isUniqueConstraintError(err) {
			return ErrAlreadyExists
		}
		return err
	}
	return nil
}

// UpdateDefinition updates mutable properties of an existing FieldDefinition.
func (s *SQLStore) UpdateDefinition(ctx context.Context, def FieldDefinition) error {
	valBytes, err := json.Marshal(def.Validation)
	if err != nil {
		return fmt.Errorf("customfields: marshal validation: %w", err)
	}
	var defVal sql.NullString
	if def.DefaultValue != nil {
		raw, err := json.Marshal(def.DefaultValue)
		if err != nil {
			return fmt.Errorf("customfields: marshal default_value: %w", err)
		}
		defVal = sql.NullString{String: string(raw), Valid: true}
	}
	var archivedAt sql.NullTime
	if def.ArchivedAt != nil {
		archivedAt = sql.NullTime{Time: def.ArchivedAt.UTC(), Valid: true}
	}

	const q = `UPDATE custom_field_definitions SET
		label = ?, description = ?, field_group = ?, position = ?,
		validation_json = ?, default_value_json = ?,
		searchable = ?, read_only = ?, internal_only = ?,
		active = ?, archived_at = ?, updated_at = ?
	WHERE tenant_id = ? AND id = ?`

	res, err := s.db.ExecContext(
		ctx,
		s.rebind(q),
		def.Label,
		def.Description,
		def.Group,
		def.Position,
		string(valBytes),
		defVal,
		def.Searchable,
		def.ReadOnly,
		def.InternalOnly,
		def.Active,
		archivedAt,
		def.UpdatedAt.UTC(),
		def.TenantID,
		def.ID,
	)
	if err != nil {
		if isUniqueConstraintError(err) {
			return ErrAlreadyExists
		}
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// GetDefinition retrieves a FieldDefinition by tenantID and definition ID.
func (s *SQLStore) GetDefinition(ctx context.Context, tenantID, id string) (FieldDefinition, error) {
	q := `SELECT ` + selectDefinitionCols + ` FROM custom_field_definitions WHERE tenant_id = ? AND id = ?`
	def, err := scanDefinition(s.db.QueryRowContext(ctx, s.rebind(q), tenantID, id))
	if errors.Is(err, sql.ErrNoRows) {
		return FieldDefinition{}, ErrNotFound
	}
	return def, err
}

// GetDefinitionByKey retrieves a FieldDefinition by (tenantID, entityType, key).
func (s *SQLStore) GetDefinitionByKey(ctx context.Context, tenantID, entityType, key string) (FieldDefinition, error) {
	q := `SELECT ` + selectDefinitionCols + ` FROM custom_field_definitions WHERE tenant_id = ? AND entity_type = ? AND field_key = ?`
	def, err := scanDefinition(s.db.QueryRowContext(ctx, s.rebind(q), tenantID, entityType, key))
	if errors.Is(err, sql.ErrNoRows) {
		return FieldDefinition{}, ErrNotFound
	}
	return def, err
}

// ListDefinitions returns definitions matching filter within tenantID.
func (s *SQLStore) ListDefinitions(ctx context.Context, tenantID string, filter ListDefinitionsFilter) ([]FieldDefinition, error) {
	var b strings.Builder
	args := make([]any, 0, 6)
	b.WriteString(`SELECT ` + selectDefinitionCols + ` FROM custom_field_definitions WHERE tenant_id = ?`)
	args = append(args, tenantID)

	if et := strings.TrimSpace(filter.EntityType); et != "" {
		b.WriteString(` AND entity_type = ?`)
		args = append(args, et)
	}
	if grp := strings.TrimSpace(filter.Group); grp != "" {
		b.WriteString(` AND field_group = ?`)
		args = append(args, grp)
	}
	if !filter.IncludeArchived {
		b.WriteString(` AND archived_at IS NULL`)
	}
	if !filter.IncludeInactive {
		b.WriteString(` AND active = ?`)
		args = append(args, true)
	}
	if filter.InternalOnly != nil {
		b.WriteString(` AND internal_only = ?`)
		args = append(args, *filter.InternalOnly)
	}

	b.WriteString(` ORDER BY entity_type ASC, position ASC, field_key ASC`)

	rows, err := s.db.QueryContext(ctx, s.rebind(b.String()), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]FieldDefinition, 0)
	for rows.Next() {
		def, err := scanDefinition(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, def)
	}
	return out, rows.Err()
}

// UpsertValues updates or deletes a subset of field values for an entity.
func (s *SQLStore) UpsertValues(ctx context.Context, tenantID, entityType, entityID string, values []FieldValue, deleteKeys []string) error {
	for _, k := range deleteKeys {
		const delQ = `DELETE FROM custom_field_values WHERE tenant_id = ? AND entity_type = ? AND entity_id = ? AND field_key = ?`
		if _, err := s.db.ExecContext(ctx, s.rebind(delQ), tenantID, entityType, entityID, k); err != nil {
			return err
		}
	}
	for _, fv := range values {
		const delExisting = `DELETE FROM custom_field_values WHERE tenant_id = ? AND entity_type = ? AND entity_id = ? AND field_key = ?`
		if _, err := s.db.ExecContext(ctx, s.rebind(delExisting), tenantID, entityType, entityID, fv.FieldKey); err != nil {
			return err
		}
		if err := s.insertValueRow(ctx, fv); err != nil {
			return err
		}
	}
	return nil
}

// ReplaceValues deletes existing entity values and inserts the replacement set.
func (s *SQLStore) ReplaceValues(ctx context.Context, tenantID, entityType, entityID string, values []FieldValue) error {
	if err := s.DeleteEntityValues(ctx, tenantID, entityType, entityID); err != nil {
		return err
	}
	for _, fv := range values {
		if err := s.insertValueRow(ctx, fv); err != nil {
			return err
		}
	}
	return nil
}

func (s *SQLStore) insertValueRow(ctx context.Context, fv FieldValue) error {
	var valText sql.NullString
	if fv.ValueText != nil {
		valText = sql.NullString{String: *fv.ValueText, Valid: true}
	}
	var valNum sql.NullFloat64
	if fv.ValueNumber != nil {
		valNum = sql.NullFloat64{Float64: *fv.ValueNumber, Valid: true}
	}
	var valInt sql.NullInt64
	if fv.ValueInt != nil {
		valInt = sql.NullInt64{Int64: *fv.ValueInt, Valid: true}
	}
	var valBool sql.NullBool
	if fv.ValueBool != nil {
		valBool = sql.NullBool{Bool: *fv.ValueBool, Valid: true}
	}

	const insQ = `INSERT INTO custom_field_values (
		tenant_id, entity_type, entity_id, field_key, field_type,
		value_json, value_text, value_number, value_int, value_bool,
		updated_by, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := s.db.ExecContext(
		ctx,
		s.rebind(insQ),
		fv.TenantID,
		fv.EntityType,
		fv.EntityID,
		fv.FieldKey,
		string(fv.FieldType),
		fv.ValueJSON,
		valText,
		valNum,
		valInt,
		valBool,
		fv.UpdatedBy,
		fv.UpdatedAt.UTC(),
	)
	return err
}

const selectValueCols = `tenant_id, entity_type, entity_id, field_key, field_type, value_json, value_text, value_number, value_int, value_bool, updated_by, updated_at`

// GetEntityValues retrieves all stored FieldValues for (tenantID, entityType, entityID).
func (s *SQLStore) GetEntityValues(ctx context.Context, tenantID, entityType, entityID string) ([]FieldValue, error) {
	q := `SELECT ` + selectValueCols + ` FROM custom_field_values WHERE tenant_id = ? AND entity_type = ? AND entity_id = ? ORDER BY field_key ASC`
	rows, err := s.db.QueryContext(ctx, s.rebind(q), tenantID, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]FieldValue, 0)
	for rows.Next() {
		fv, err := scanFieldValue(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, fv)
	}
	return out, rows.Err()
}

// DeleteEntityValues removes all stored FieldValues for (tenantID, entityType, entityID).
func (s *SQLStore) DeleteEntityValues(ctx context.Context, tenantID, entityType, entityID string) error {
	const q = `DELETE FROM custom_field_values WHERE tenant_id = ? AND entity_type = ? AND entity_id = ?`
	_, err := s.db.ExecContext(ctx, s.rebind(q), tenantID, entityType, entityID)
	return err
}

// CheckUniqueValue checks whether another entity already holds valueJSON for (tenantID, entityType, fieldKey).
func (s *SQLStore) CheckUniqueValue(ctx context.Context, tenantID, entityType, fieldKey, valueJSON, excludeEntityID string) (bool, error) {
	var q string
	var args []any
	if excludeEntityID != "" {
		q = `SELECT COUNT(1) FROM custom_field_values WHERE tenant_id = ? AND entity_type = ? AND field_key = ? AND value_json = ? AND entity_id <> ?`
		args = []any{tenantID, entityType, fieldKey, valueJSON, excludeEntityID}
	} else {
		q = `SELECT COUNT(1) FROM custom_field_values WHERE tenant_id = ? AND entity_type = ? AND field_key = ? AND value_json = ?`
		args = []any{tenantID, entityType, fieldKey, valueJSON}
	}
	var cnt int64
	if err := s.db.QueryRowContext(ctx, s.rebind(q), args...).Scan(&cnt); err != nil {
		return false, err
	}
	return cnt > 0, nil
}

// FindEntityIDs queries custom_field_values using compound AND/OR predicates with pagination.
func (s *SQLStore) FindEntityIDs(ctx context.Context, tenantID, entityType string, filter QueryFilter) ([]string, error) {
	q, args, err := s.buildFindEntityIDsQuery(tenantID, entityType, filter)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *SQLStore) buildFindEntityIDsQuery(tenantID, entityType string, filter QueryFilter) (string, []any, error) {
	var b strings.Builder
	args := make([]any, 0, 8+len(filter.Clauses)*4)

	b.WriteString(`SELECT DISTINCT base.entity_id FROM custom_field_values base WHERE base.tenant_id = ? AND base.entity_type = ?`)
	args = append(args, tenantID, entityType)

	if len(filter.Clauses) > 0 {
		logic := normalizeLogic(filter.Logic)
		joiner := " AND "
		if logic == LogicOr {
			joiner = " OR "
		}

		subPredicates := make([]string, 0, len(filter.Clauses))
		for _, clause := range filter.Clauses {
			pred, clauseArgs, err := buildClauseSQLPredicate(clause)
			if err != nil {
				return "", nil, err
			}
			subPredicates = append(subPredicates, pred)
			args = append(args, clauseArgs...)
		}
		b.WriteString(` AND (` + strings.Join(subPredicates, joiner) + `)`)
	}

	b.WriteString(` ORDER BY base.entity_id ASC`)
	if filter.Limit > 0 {
		b.WriteString(` LIMIT ?`)
		args = append(args, filter.Limit)
	}
	if filter.Offset > 0 {
		b.WriteString(` OFFSET ?`)
		args = append(args, filter.Offset)
	}

	return s.rebind(b.String()), args, nil
}

func buildClauseSQLPredicate(clause FilterClause) (string, []any, error) {
	if !clause.Op.Valid() {
		return "", nil, fmt.Errorf("%w: invalid filter operator %q", ErrValidation, clause.Op)
	}
	key := strings.TrimSpace(clause.FieldKey)
	if key == "" {
		return "", nil, fmt.Errorf("%w: filter clause field_key is required", ErrValidation)
	}

	const existsPrefix = `EXISTS (SELECT 1 FROM custom_field_values cfv WHERE cfv.tenant_id = base.tenant_id AND cfv.entity_type = base.entity_type AND cfv.entity_id = base.entity_id AND cfv.field_key = ?`

	switch clause.Op {
	case OpIsNull:
		return `NOT ` + existsPrefix + `)`, []any{key}, nil
	case OpNotNull:
		return existsPrefix + `)`, []any{key}, nil
	case OpEq:
		col, arg, err := sqlColumnAndArg(clause.Value)
		if err != nil {
			return "", nil, err
		}
		return existsPrefix + ` AND cfv.` + col + ` = ?)`, []any{key, arg}, nil
	case OpNeq:
		col, arg, err := sqlColumnAndArg(clause.Value)
		if err != nil {
			return "", nil, err
		}
		return existsPrefix + ` AND cfv.` + col + ` <> ?)`, []any{key, arg}, nil
	case OpGt, OpGte, OpLt, OpLte:
		sqlOp := map[FilterOp]string{
			OpGt:  ">",
			OpGte: ">=",
			OpLt:  "<",
			OpLte: "<=",
		}[clause.Op]
		col, arg, err := sqlOrderedColumnAndArg(clause.Value)
		if err != nil {
			return "", nil, err
		}
		return existsPrefix + ` AND cfv.` + col + ` ` + sqlOp + ` ?)`, []any{key, arg}, nil
	case OpContains:
		needle := strings.ToLower(fmt.Sprint(clause.Value))
		return existsPrefix + ` AND LOWER(COALESCE(cfv.value_text, cfv.value_json)) LIKE ?)`, []any{key, "%" + needle + "%"}, nil
	case OpIn:
		col, items, err := sqlInColumnAndArgs(clause.Value)
		if err != nil {
			return "", nil, err
		}
		phs := make([]string, len(items))
		for i := range phs {
			phs[i] = "?"
		}
		args := make([]any, 0, 1+len(items))
		args = append(args, key)
		args = append(args, items...)
		return existsPrefix + ` AND cfv.` + col + ` IN (` + strings.Join(phs, ", ") + `))`, args, nil
	default:
		return "", nil, fmt.Errorf("%w: unsupported filter operator %q", ErrValidation, clause.Op)
	}
}

func sqlColumnAndArg(val any) (string, any, error) {
	if val == nil {
		return "", nil, fmt.Errorf("%w: filter value cannot be nil", ErrValidation)
	}
	switch v := val.(type) {
	case bool:
		return "value_bool", v, nil
	case int, int64, int32, int16, int8, uint, uint64, uint32, uint16, uint8:
		iv, err := coerceStrictInt64(v)
		if err != nil {
			return "", nil, fmt.Errorf("%w: %v", ErrValidation, err)
		}
		return "value_int", iv, nil
	case float64, float32:
		fv, err := coerceFloat64(v)
		if err != nil {
			return "", nil, fmt.Errorf("%w: %v", ErrValidation, err)
		}
		return "value_number", fv, nil
	case string:
		return "value_text", v, nil
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			return "", nil, fmt.Errorf("%w: %v", ErrValidation, err)
		}
		return "value_json", string(raw), nil
	}
}

func sqlOrderedColumnAndArg(val any) (string, any, error) {
	if val == nil {
		return "", nil, fmt.Errorf("%w: ordered filter value cannot be nil", ErrValidation)
	}
	switch v := val.(type) {
	case int, int64, int32, int16, int8, uint, uint64, uint32, uint16, uint8:
		iv, err := coerceStrictInt64(v)
		if err != nil {
			return "", nil, fmt.Errorf("%w: %v", ErrValidation, err)
		}
		return "value_int", iv, nil
	case float64, float32:
		fv, err := coerceFloat64(v)
		if err != nil {
			return "", nil, fmt.Errorf("%w: %v", ErrValidation, err)
		}
		return "value_number", fv, nil
	case string:
		return "value_text", v, nil
	default:
		return "", nil, fmt.Errorf("%w: unsupported ordered filter value type %T", ErrValidation, val)
	}
}

func sqlInColumnAndArgs(val any) (string, []any, error) {
	switch list := val.(type) {
	case []string:
		if len(list) == 0 {
			return "", nil, fmt.Errorf("%w: IN filter slice cannot be empty", ErrValidation)
		}
		out := make([]any, len(list))
		for i, v := range list {
			out[i] = v
		}
		return "value_text", out, nil
	case []int64:
		if len(list) == 0 {
			return "", nil, fmt.Errorf("%w: IN filter slice cannot be empty", ErrValidation)
		}
		out := make([]any, len(list))
		for i, v := range list {
			out[i] = v
		}
		return "value_int", out, nil
	case []int:
		if len(list) == 0 {
			return "", nil, fmt.Errorf("%w: IN filter slice cannot be empty", ErrValidation)
		}
		out := make([]any, len(list))
		for i, v := range list {
			out[i] = int64(v)
		}
		return "value_int", out, nil
	case []float64:
		if len(list) == 0 {
			return "", nil, fmt.Errorf("%w: IN filter slice cannot be empty", ErrValidation)
		}
		out := make([]any, len(list))
		for i, v := range list {
			out[i] = v
		}
		return "value_number", out, nil
	case []any:
		if len(list) == 0 {
			return "", nil, fmt.Errorf("%w: IN filter slice cannot be empty", ErrValidation)
		}
		col, firstArg, err := sqlColumnAndArg(list[0])
		if err != nil {
			return "", nil, err
		}
		out := make([]any, len(list))
		out[0] = firstArg
		for i := 1; i < len(list); i++ {
			_, a, err := sqlColumnAndArg(list[i])
			if err != nil {
				return "", nil, err
			}
			out[i] = a
		}
		return col, out, nil
	default:
		return "", nil, fmt.Errorf("%w: IN filter expects a slice, got %T", ErrValidation, val)
	}
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanDefinition(r rowScanner) (FieldDefinition, error) {
	var (
		def        FieldDefinition
		ft         string
		valJSON    string
		defValJSON sql.NullString
		archivedAt sql.NullTime
	)
	err := r.Scan(
		&def.ID,
		&def.TenantID,
		&def.EntityType,
		&def.Key,
		&def.Label,
		&def.Description,
		&def.Group,
		&def.Position,
		&ft,
		&valJSON,
		&defValJSON,
		&def.Searchable,
		&def.ReadOnly,
		&def.InternalOnly,
		&def.Active,
		&archivedAt,
		&def.CreatedAt,
		&def.UpdatedAt,
	)
	if err != nil {
		return FieldDefinition{}, err
	}
	def.Type = FieldType(ft)
	if valJSON != "" {
		if err := json.Unmarshal([]byte(valJSON), &def.Validation); err != nil {
			return FieldDefinition{}, fmt.Errorf("customfields: unmarshal validation: %w", err)
		}
	}
	if defValJSON.Valid && defValJSON.String != "" {
		val, err := decodeStoredValue(def.Type, defValJSON.String)
		if err != nil {
			return FieldDefinition{}, fmt.Errorf("customfields: unmarshal default_value: %w", err)
		}
		def.DefaultValue = val
	}
	if archivedAt.Valid {
		t := archivedAt.Time.UTC()
		def.ArchivedAt = &t
	}
	def.CreatedAt = def.CreatedAt.UTC()
	def.UpdatedAt = def.UpdatedAt.UTC()
	return def, nil
}

func scanFieldValue(r rowScanner) (FieldValue, error) {
	var (
		fv      FieldValue
		ft      string
		valText sql.NullString
		valNum  sql.NullFloat64
		valInt  sql.NullInt64
		valBool sql.NullBool
	)
	err := r.Scan(
		&fv.TenantID,
		&fv.EntityType,
		&fv.EntityID,
		&fv.FieldKey,
		&ft,
		&fv.ValueJSON,
		&valText,
		&valNum,
		&valInt,
		&valBool,
		&fv.UpdatedBy,
		&fv.UpdatedAt,
	)
	if err != nil {
		return FieldValue{}, err
	}
	fv.FieldType = FieldType(ft)
	if valText.Valid {
		s := valText.String
		fv.ValueText = &s
	}
	if valNum.Valid {
		n := valNum.Float64
		fv.ValueNumber = &n
	}
	if valInt.Valid {
		i := valInt.Int64
		fv.ValueInt = &i
	}
	if valBool.Valid {
		b := valBool.Bool
		fv.ValueBool = &b
	}
	decoded, err := decodeStoredValue(fv.FieldType, fv.ValueJSON)
	if err != nil {
		return FieldValue{}, fmt.Errorf("customfields: decode value_json: %w", err)
	}
	fv.Value = decoded
	fv.UpdatedAt = fv.UpdatedAt.UTC()
	return fv, nil
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate")
}
