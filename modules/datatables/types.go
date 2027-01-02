package datatables

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/mail"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Erros sentinela do módulo datatables.
var (
	// ErrNotFound indica que a tabela, coluna ou linha solicitada não existe no tenant atual.
	ErrNotFound = errors.New("datatables: resource not found")
	// ErrAlreadyExists indica conflito de slug de tabela ou chave de coluna duplicada.
	ErrAlreadyExists = errors.New("datatables: resource already exists")
	// ErrValidation indica falha de validação de schema, tipo de coluna, opção ou entrada inválida.
	ErrValidation = errors.New("datatables: validation error")
	// ErrUniqueViolation indica violação de unicidade em coluna marcada com Unique: true.
	ErrUniqueViolation = errors.New("datatables: unique constraint violation")
	// ErrNilDB indica que NewSQLStore recebeu um *sql.DB nulo.
	ErrNilDB = errors.New("datatables: nil *sql.DB")
)

// Tópicos de eventos publicados no runtime/events.Bus.
const (
	TopicTableCreated       = "datatables.table.created"
	TopicTableUpdated       = "datatables.table.updated"
	TopicTableDeleted       = "datatables.table.deleted"
	TopicTableColumnAdded   = "datatables.table.column_added"
	TopicTableColumnUpdated = "datatables.table.column_updated"
	TopicTableColumnRemoved = "datatables.table.column_removed"
	TopicTableColumnOrder   = "datatables.table.columns_reordered"
	TopicRowCreated         = "datatables.row.created"
	TopicRowUpdated         = "datatables.row.updated"
	TopicRowDeleted         = "datatables.row.deleted"
)

// TableMode define o modo operacional de uma tabela dinâmica.
type TableMode string

const (
	// ModeStructured exige e valida linhas conforme as colunas tipadas declaradas na tabela.
	ModeStructured TableMode = "structured"
	// ModeDocument opera como coleção JSON livre, com JSONSchema opcional.
	ModeDocument TableMode = "document"
)

// Valid informa se o modo de tabela é suportado.
func (m TableMode) Valid() bool {
	return m == ModeStructured || m == ModeDocument
}

// Dialect identifica o dialeto SQL para pushdown opcional de consultas no SQLStore.
type Dialect string

const (
	// DialectGeneric usa SQL universal 100% portável e avalia expressões JSON em Go.
	DialectGeneric Dialect = "generic"
	// DialectPostgres habilita pushdown SQL para expressões JSON simples em PostgreSQL.
	DialectPostgres Dialect = "postgres"
	// DialectSQLite habilita pushdown SQL via json_extract em SQLite e Cloudflare D1.
	DialectSQLite Dialect = "sqlite"
	// DialectMySQL habilita pushdown SQL via JSON_UNQUOTE(JSON_EXTRACT(...)) em MySQL/MariaDB.
	DialectMySQL Dialect = "mysql"
)

// Valid informa se o dialeto é reconhecido.
func (d Dialect) Valid() bool {
	switch d {
	case DialectGeneric, DialectPostgres, DialectSQLite, DialectMySQL:
		return true
	default:
		return false
	}
}

// ColumnType identifica o tipo de dado de uma coluna no modo estruturado.
type ColumnType string

const (
	ColumnText        ColumnType = "text"
	ColumnTextarea    ColumnType = "textarea"
	ColumnInteger     ColumnType = "integer"
	ColumnNumber      ColumnType = "number"
	ColumnMoneyCents  ColumnType = "money_cents"
	ColumnBoolean     ColumnType = "boolean"
	ColumnDate        ColumnType = "date"
	ColumnDatetime    ColumnType = "datetime"
	ColumnSelect      ColumnType = "select"
	ColumnMultiSelect ColumnType = "multi_select"
	ColumnEmail       ColumnType = "email"
	ColumnURL         ColumnType = "url"
	ColumnJSON        ColumnType = "json"
	ColumnRelation    ColumnType = "relation"
)

// Valid informa se o tipo de coluna pertence ao conjunto suportado.
func (ct ColumnType) Valid() bool {
	switch ct {
	case ColumnText, ColumnTextarea, ColumnInteger, ColumnNumber, ColumnMoneyCents,
		ColumnBoolean, ColumnDate, ColumnDatetime, ColumnSelect, ColumnMultiSelect,
		ColumnEmail, ColumnURL, ColumnJSON, ColumnRelation:
		return true
	default:
		return false
	}
}

// Column descreve uma coluna tipada de uma tabela dinâmica.
type Column struct {
	ID              string     `json:"id"`
	TableID         string     `json:"table_id,omitempty"`
	TenantID        string     `json:"tenant_id,omitempty"`
	Key             string     `json:"key"`
	Name            string     `json:"name"`
	Description     string     `json:"description,omitempty"`
	Type            ColumnType `json:"type"`
	Required        bool       `json:"required"`
	Unique          bool       `json:"unique"`
	Options         []string   `json:"options,omitempty"`
	DefaultValue    any        `json:"default_value,omitempty"`
	RelationTableID string     `json:"relation_table_id,omitempty"`
	Position        int        `json:"position"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// Clone retorna uma cópia profunda de Column.
func (c Column) Clone() Column {
	cp := c
	if c.Options != nil {
		cp.Options = slices.Clone(c.Options)
	}
	cp.DefaultValue = cloneAny(c.DefaultValue)
	return cp
}

// Table representa a definição de uma tabela dinâmica ou coleção JSON de um tenant.
type Table struct {
	ID          string         `json:"id"`
	TenantID    string         `json:"tenant_id"`
	Slug        string         `json:"slug"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Mode        TableMode      `json:"mode"`
	Columns     []Column       `json:"columns,omitempty"`
	JSONSchema  map[string]any `json:"json_schema,omitempty"`
	CreatedBy   string         `json:"created_by,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// Clone retorna uma cópia profunda de Table.
func (t Table) Clone() Table {
	cp := t
	if t.Columns != nil {
		cp.Columns = make([]Column, len(t.Columns))
		for i, col := range t.Columns {
			cp.Columns[i] = col.Clone()
		}
	}
	if t.JSONSchema != nil {
		cp.JSONSchema = cloneMap(t.JSONSchema)
	}
	return cp
}

// Row representa um registro armazenado em uma tabela dinâmica ou coleção JSON.
type Row struct {
	ID        string         `json:"id"`
	TenantID  string         `json:"tenant_id"`
	TableID   string         `json:"table_id"`
	Data      map[string]any `json:"data"`
	CreatedBy string         `json:"created_by,omitempty"`
	UpdatedBy string         `json:"updated_by,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// Clone retorna uma cópia profunda de Row.
func (r Row) Clone() Row {
	cp := r
	cp.Data = cloneMap(r.Data)
	if cp.Data == nil {
		cp.Data = map[string]any{}
	}
	return cp
}

// FilterOp define os operadores de filtragem suportados pelo motor de query.
type FilterOp string

const (
	OpEq         FilterOp = "eq"
	OpNeq        FilterOp = "neq"
	OpGt         FilterOp = "gt"
	OpGte        FilterOp = "gte"
	OpLt         FilterOp = "lt"
	OpLte        FilterOp = "lte"
	OpContains   FilterOp = "contains"
	OpStartsWith FilterOp = "starts_with"
	OpEndsWith   FilterOp = "ends_with"
	OpIn         FilterOp = "in"
	OpNotIn      FilterOp = "not_in"
	OpIsNull     FilterOp = "is_null"
	OpNotNull    FilterOp = "not_null"
)

// Valid informa se o operador de filtro é suportado.
func (op FilterOp) Valid() bool {
	switch op {
	case OpEq, OpNeq, OpGt, OpGte, OpLt, OpLte,
		OpContains, OpStartsWith, OpEndsWith,
		OpIn, OpNotIn, OpIsNull, OpNotNull:
		return true
	default:
		return false
	}
}

// LogicOp define o combinador booleano de um grupo de filtros.
type LogicOp string

const (
	LogicAnd LogicOp = "and"
	LogicOr  LogicOp = "or"
)

// Filter representa uma condição individual ou um grupo composto (AND/OR) sobre caminhos dot-notation.
type Filter struct {
	// Field é o nome da coluna ou caminho dot-notation (ex.: "status", "customer.address.city").
	Field string `json:"field,omitempty"`
	// Op é o operador de comparação quando Field está definido.
	Op FilterOp `json:"op,omitempty"`
	// Value é o operando esperado para operadores binários ou listas (OpIn/OpNotIn).
	Value any `json:"value,omitempty"`

	// Logic define como subfiltros em Filters são combinados ("and" por padrão, ou "or").
	Logic LogicOp `json:"logic,omitempty"`
	// Filters permite aninhar grupos compostos AND/OR.
	Filters []Filter `json:"filters,omitempty"`
}

// SortDirection indica a direção de ordenação ("asc" ou "desc").
type SortDirection string

const (
	SortAsc  SortDirection = "asc"
	SortDesc SortDirection = "desc"
)

// SortField define um critério de ordenação por campo ou caminho dot-notation.
type SortField struct {
	Field string        `json:"field"`
	Desc  bool          `json:"desc,omitempty"`
	Dir   SortDirection `json:"dir,omitempty"`
}

// IsDesc informa se a ordenação do campo é decrescente.
func (sf SortField) IsDesc() bool {
	if sf.Desc {
		return true
	}
	return strings.EqualFold(string(sf.Dir), string(SortDesc))
}

// Query define os parâmetros de consulta, filtragem, busca, ordenação e paginação de linhas.
type Query struct {
	// Filter aplica uma árvore opcional de condições (simples ou composta).
	Filter *Filter `json:"filter,omitempty"`
	// Filters aplica uma lista de condições combinadas por Logic (padrão AND).
	Filters []Filter `json:"filters,omitempty"`
	// Logic combina os elementos de Filters ("and" padrão ou "or").
	Logic LogicOp `json:"logic,omitempty"`
	// Search executa busca textual case-insensitive em todos os valores escalares da linha.
	Search string `json:"search,omitempty"`
	// Sort define a ordenação multi-campo (suporta dot-notation e campos de sistema created_at/updated_at/id).
	Sort []SortField `json:"sort,omitempty"`
	// Limit limita a quantidade de linhas retornadas (0 = todas as correspondentes).
	Limit int `json:"limit,omitempty"`
	// Offset desloca a janela de paginação.
	Offset int `json:"offset,omitempty"`
}

// QueryResult contém a página de linhas resultante e o total antes da paginação.
type QueryResult struct {
	Rows   []Row `json:"rows"`
	Total  int   `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}

// AggregateOp define as funções de agregação suportadas.
type AggregateOp string

const (
	AggCount AggregateOp = "count"
	AggSum   AggregateOp = "sum"
	AggAvg   AggregateOp = "avg"
	AggMin   AggregateOp = "min"
	AggMax   AggregateOp = "max"
)

// Valid informa se a operação de agregação é válida.
func (op AggregateOp) Valid() bool {
	switch op {
	case AggCount, AggSum, AggAvg, AggMin, AggMax:
		return true
	default:
		return false
	}
}

// AggregateMetric descreve uma métrica solicitada em uma AggregateQuery.
type AggregateMetric struct {
	// Alias define a chave de saída em Values (padrão: "<op>_<field>" ou "count").
	Alias string `json:"alias,omitempty"`
	// Op é a função de agregação (count, sum, avg, min, max).
	Op AggregateOp `json:"op"`
	// Field é o caminho dot-notation do campo agregado (opcional para count de linhas).
	Field string `json:"field,omitempty"`
}

// MetricKey retorna o identificador efetivo da métrica no mapa de resultados.
func (m AggregateMetric) MetricKey() string {
	if a := strings.TrimSpace(m.Alias); a != "" {
		return a
	}
	f := strings.TrimSpace(m.Field)
	if f == "" || f == "*" {
		return string(m.Op)
	}
	return string(m.Op) + "_" + f
}

// AggregateQuery define uma consulta analítica com métricas, filtros opcionais e agrupamento GroupBy.
type AggregateQuery struct {
	// Op permite especificar uma agregação simples sem preencher Metrics.
	Op AggregateOp `json:"op,omitempty"`
	// Field acompanha Op em agregações de métrica única.
	Field string `json:"field,omitempty"`
	// Alias opcional para agregação de métrica única.
	Alias string `json:"alias,omitempty"`
	// Metrics permite calcular múltiplas agregações simultâneas sobre os mesmos grupos.
	Metrics []AggregateMetric `json:"metrics,omitempty"`
	// GroupBy lista os campos ou caminhos JSON (dot-notation) usados para agrupar resultados.
	GroupBy []string `json:"group_by,omitempty"`
	// Filter restringe as linhas antes de agregar.
	Filter *Filter `json:"filter,omitempty"`
	// Filters restringe as linhas combinando condições por Logic (padrão AND).
	Filters []Filter `json:"filters,omitempty"`
	// Logic combina Filters ("and" padrão ou "or").
	Logic LogicOp `json:"logic,omitempty"`
	// Search filtra linhas por texto livre antes de agregar.
	Search string `json:"search,omitempty"`
}

// AggregateBucket representa um grupo resultante de uma agregação.
type AggregateBucket struct {
	Group  map[string]any `json:"group,omitempty"`
	Count  int            `json:"count"`
	Value  any            `json:"value,omitempty"`
	Values map[string]any `json:"values"`
}

// AggregateResult consolida os grupos calculados por Aggregate.
type AggregateResult struct {
	TotalRows int               `json:"total_rows"`
	Buckets   []AggregateBucket `json:"buckets"`
}

// UpsertResult informa a linha resultante e se ela foi criada (Created=true) ou atualizada.
type UpsertResult struct {
	Row     Row  `json:"row"`
	Created bool `json:"created"`
}

// cloneAny realiza cópia defensiva de valores JSON/Go arbitrariamente aninhados.
func cloneAny(v any) any {
	switch val := v.(type) {
	case nil:
		return nil
	case map[string]any:
		return cloneMap(val)
	case []any:
		out := make([]any, len(val))
		for i, elem := range val {
			out[i] = cloneAny(elem)
		}
		return out
	case []string:
		return slices.Clone(val)
	default:
		return val
	}
}

func cloneMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = cloneAny(v)
	}
	return out
}

func normalizeSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_':
			b.WriteRune(r)
			lastDash = false
		case r == '-' || r == ' ' || r == '.':
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func validateIdentifierKey(key string) error {
	k := strings.TrimSpace(key)
	if k == "" {
		return fmt.Errorf("%w: column key must not be empty", ErrValidation)
	}
	if len(k) > 128 {
		return fmt.Errorf("%w: column key %q exceeds 128 chars", ErrValidation, k)
	}
	for i := 0; i < len(k); i++ {
		c := k[i]
		valid := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-'
		if !valid {
			return fmt.Errorf("%w: column key %q contains invalid char %q", ErrValidation, k, c)
		}
	}
	return nil
}

func validateColumnDefinition(col *Column) error {
	col.Key = strings.TrimSpace(col.Key)
	if col.Name == "" {
		col.Name = col.Key
	}
	col.Name = strings.TrimSpace(col.Name)
	if err := validateIdentifierKey(col.Key); err != nil {
		return err
	}
	if !col.Type.Valid() {
		return fmt.Errorf("%w: unsupported column type %q", ErrValidation, col.Type)
	}
	if col.Type == ColumnSelect || col.Type == ColumnMultiSelect {
		cleaned := make([]string, 0, len(col.Options))
		seen := make(map[string]struct{}, len(col.Options))
		for _, opt := range col.Options {
			trimmed := strings.TrimSpace(opt)
			if trimmed == "" {
				continue
			}
			if _, ok := seen[trimmed]; !ok {
				seen[trimmed] = struct{}{}
				cleaned = append(cleaned, trimmed)
			}
		}
		if len(cleaned) == 0 {
			return fmt.Errorf("%w: column %q of type %s requires non-empty options", ErrValidation, col.Key, col.Type)
		}
		col.Options = cleaned
	}
	if col.Type == ColumnRelation && strings.TrimSpace(col.RelationTableID) == "" {
		return fmt.Errorf("%w: relation column %q requires relation_table_id", ErrValidation, col.Key)
	}
	if col.DefaultValue != nil {
		coerced, err := coerceColumnValue(*col, col.DefaultValue)
		if err != nil {
			return fmt.Errorf("%w: invalid default_value for column %q: %v", ErrValidation, col.Key, err)
		}
		col.DefaultValue = coerced
	}
	return nil
}

// coerceColumnValue valida e normaliza o valor de uma célula conforme o ColumnType.
func coerceColumnValue(col Column, raw any) (any, error) {
	if raw == nil {
		return nil, nil
	}

	switch col.Type {
	case ColumnText, ColumnTextarea:
		switch v := raw.(type) {
		case string:
			return v, nil
		case fmt.Stringer:
			return v.String(), nil
		default:
			return "", fmt.Errorf("%w: column %q expects text string, got %T", ErrValidation, col.Key, raw)
		}

	case ColumnInteger:
		n, err := toInt64Strict(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: column %q expects integer: %v", ErrValidation, col.Key, err)
		}
		return n, nil

	case ColumnMoneyCents:
		n, err := toInt64Strict(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: column %q expects money_cents (int64): %v", ErrValidation, col.Key, err)
		}
		return n, nil

	case ColumnNumber:
		f, err := toFloat64Strict(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: column %q expects number: %v", ErrValidation, col.Key, err)
		}
		return f, nil

	case ColumnBoolean:
		b, err := toBoolStrict(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: column %q expects boolean: %v", ErrValidation, col.Key, err)
		}
		return b, nil

	case ColumnDate:
		s, err := toDateString(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: column %q expects date (YYYY-MM-DD): %v", ErrValidation, col.Key, err)
		}
		return s, nil

	case ColumnDatetime:
		s, err := toDatetimeString(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: column %q expects RFC3339 datetime: %v", ErrValidation, col.Key, err)
		}
		return s, nil

	case ColumnSelect:
		s, ok := raw.(string)
		if !ok {
			return nil, fmt.Errorf("%w: column %q expects string option", ErrValidation, col.Key)
		}
		s = strings.TrimSpace(s)
		if len(col.Options) > 0 && !slices.Contains(col.Options, s) {
			return nil, fmt.Errorf("%w: column %q value %q not in allowed options %v", ErrValidation, col.Key, s, col.Options)
		}
		return s, nil

	case ColumnMultiSelect:
		items, err := toStringSliceStrict(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: column %q expects []string: %v", ErrValidation, col.Key, err)
		}
		out := make([]string, 0, len(items))
		for _, item := range items {
			trimmed := strings.TrimSpace(item)
			if trimmed == "" {
				continue
			}
			if len(col.Options) > 0 && !slices.Contains(col.Options, trimmed) {
				return nil, fmt.Errorf("%w: column %q value %q not in allowed options %v", ErrValidation, col.Key, trimmed, col.Options)
			}
			if !slices.Contains(out, trimmed) {
				out = append(out, trimmed)
			}
		}
		return out, nil

	case ColumnEmail:
		s, ok := raw.(string)
		if !ok {
			return nil, fmt.Errorf("%w: column %q expects email string", ErrValidation, col.Key)
		}
		s = strings.TrimSpace(s)
		addr, err := mail.ParseAddress(s)
		if err != nil || addr.Address != s {
			return nil, fmt.Errorf("%w: column %q invalid email %q", ErrValidation, col.Key, s)
		}
		return strings.ToLower(s), nil

	case ColumnURL:
		s, ok := raw.(string)
		if !ok {
			return nil, fmt.Errorf("%w: column %q expects url string", ErrValidation, col.Key)
		}
		s = strings.TrimSpace(s)
		u, err := url.Parse(s)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return nil, fmt.Errorf("%w: column %q invalid http(s) url %q", ErrValidation, col.Key, s)
		}
		return s, nil

	case ColumnJSON:
		// Garante serializabilidade JSON e normaliza via round-trip leve quando necessário.
		switch v := raw.(type) {
		case map[string]any:
			return cloneMap(v), nil
		case []any:
			return cloneAny(v), nil
		case string:
			trimmed := strings.TrimSpace(v)
			if (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")) ||
				(strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]")) {
				var parsed any
				if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
					return parsed, nil
				}
			}
			return v, nil
		default:
			b, err := json.Marshal(v)
			if err != nil {
				return nil, fmt.Errorf("%w: column %q invalid json value: %v", ErrValidation, col.Key, err)
			}
			var parsed any
			if err := json.Unmarshal(b, &parsed); err != nil {
				return nil, fmt.Errorf("%w: column %q invalid json value: %v", ErrValidation, col.Key, err)
			}
			return parsed, nil
		}

	case ColumnRelation:
		switch v := raw.(type) {
		case string:
			s := strings.TrimSpace(v)
			if s == "" {
				return nil, nil
			}
			return s, nil
		default:
			return nil, fmt.Errorf("%w: column %q expects relation row ID string", ErrValidation, col.Key)
		}

	default:
		return nil, fmt.Errorf("%w: unsupported column type %q", ErrValidation, col.Type)
	}
}

func toInt64Strict(v any) (int64, error) {
	switch n := v.(type) {
	case int:
		return int64(n), nil
	case int8:
		return int64(n), nil
	case int16:
		return int64(n), nil
	case int32:
		return int64(n), nil
	case int64:
		return n, nil
	case uint:
		return int64(n), nil
	case uint8:
		return int64(n), nil
	case uint16:
		return int64(n), nil
	case uint32:
		return int64(n), nil
	case uint64:
		return int64(n), nil
	case float64:
		if float64(int64(n)) != n {
			return 0, fmt.Errorf("non-integer float %v", n)
		}
		return int64(n), nil
	case float32:
		if float32(int64(n)) != n {
			return 0, fmt.Errorf("non-integer float %v", n)
		}
		return int64(n), nil
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return i, nil
		}
		f, err := n.Float64()
		if err != nil || float64(int64(f)) != f {
			return 0, fmt.Errorf("invalid integer %q", n.String())
		}
		return int64(f), nil
	case string:
		s := strings.TrimSpace(n)
		return strconv.ParseInt(s, 10, 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to int64", v)
	}
}

func toFloat64Strict(v any) (float64, error) {
	switch n := v.(type) {
	case float64:
		return n, nil
	case float32:
		return float64(n), nil
	case int:
		return float64(n), nil
	case int8:
		return float64(n), nil
	case int16:
		return float64(n), nil
	case int32:
		return float64(n), nil
	case int64:
		return float64(n), nil
	case uint:
		return float64(n), nil
	case uint8:
		return float64(n), nil
	case uint16:
		return float64(n), nil
	case uint32:
		return float64(n), nil
	case uint64:
		return float64(n), nil
	case json.Number:
		return n.Float64()
	case string:
		return strconv.ParseFloat(strings.TrimSpace(n), 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", v)
	}
}

func toBoolStrict(v any) (bool, error) {
	switch b := v.(type) {
	case bool:
		return b, nil
	case string:
		switch strings.ToLower(strings.TrimSpace(b)) {
		case "true", "1", "yes", "sim":
			return true, nil
		case "false", "0", "no", "nao", "não":
			return false, nil
		default:
			return false, fmt.Errorf("invalid boolean %q", b)
		}
	case int:
		if b == 0 || b == 1 {
			return b == 1, nil
		}
	case int64:
		if b == 0 || b == 1 {
			return b == 1, nil
		}
	case float64:
		if b == 0 || b == 1 {
			return b == 1, nil
		}
	}
	return false, fmt.Errorf("cannot convert %T to bool", v)
}

func toDateString(v any) (string, error) {
	switch d := v.(type) {
	case time.Time:
		return d.UTC().Format("2006-01-02"), nil
	case string:
		s := strings.TrimSpace(d)
		if t, err := time.Parse("2006-01-02", s); err == nil {
			return t.Format("2006-01-02"), nil
		}
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			return t.UTC().Format("2006-01-02"), nil
		}
		return "", fmt.Errorf("invalid date %q", s)
	default:
		return "", fmt.Errorf("cannot convert %T to date", v)
	}
}

func toDatetimeString(v any) (string, error) {
	switch d := v.(type) {
	case time.Time:
		return d.UTC().Format(time.RFC3339), nil
	case string:
		s := strings.TrimSpace(d)
		for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
			if t, err := time.Parse(layout, s); err == nil {
				return t.UTC().Format(time.RFC3339), nil
			}
		}
		return "", fmt.Errorf("invalid datetime %q", s)
	default:
		return "", fmt.Errorf("cannot convert %T to datetime", v)
	}
}

func toStringSliceStrict(v any) ([]string, error) {
	switch s := v.(type) {
	case []string:
		return slices.Clone(s), nil
	case []any:
		out := make([]string, 0, len(s))
		for _, elem := range s {
			str, ok := elem.(string)
			if !ok {
				return nil, fmt.Errorf("element %T is not string", elem)
			}
			out = append(out, str)
		}
		return out, nil
	case string:
		trimmed := strings.TrimSpace(s)
		if trimmed == "" {
			return []string{}, nil
		}
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			var parsed []string
			if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
				return parsed, nil
			}
		}
		sep := ","
		if strings.Contains(trimmed, "|") {
			sep = "|"
		}
		parts := strings.Split(trimmed, sep)
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if item := strings.TrimSpace(p); item != "" {
				out = append(out, item)
			}
		}
		return out, nil
	default:
		return nil, fmt.Errorf("cannot convert %T to []string", v)
	}
}

// validateJSONSchemaSubset valida um documento frente a um subconjunto prático de JSON Schema
// (type, required, properties, enum, minimum, maximum, minLength, maxLength, additionalProperties).
func validateJSONSchemaSubset(schema map[string]any, data map[string]any) error {
	if len(schema) == 0 {
		return nil
	}
	return validateJSONSchemaValue(schema, data, "$")
}

func validateJSONSchemaValue(schema map[string]any, val any, path string) error {
	if val == nil {
		if t, ok := schema["type"].(string); ok && t != "null" {
			return fmt.Errorf("%w: %s cannot be null (expected %s)", ErrValidation, path, t)
		}
		return nil
	}

	if expectedType, ok := schema["type"].(string); ok && expectedType != "" {
		if !matchesJSONSchemaType(expectedType, val) {
			return fmt.Errorf("%w: %s expected type %s, got %T", ErrValidation, path, expectedType, val)
		}
	}

	if rawEnum, ok := schema["enum"]; ok {
		allowed := toAnySlice(rawEnum)
		if len(allowed) > 0 {
			matched := false
			for _, candidate := range allowed {
				if valuesEqual(val, candidate) {
					matched = true
					break
				}
			}
			if !matched {
				return fmt.Errorf("%w: %s value %v not in enum %v", ErrValidation, path, val, allowed)
			}
		}
	}

	if str, ok := val.(string); ok {
		if minLen, ok := toFloat64OK(schema["minLength"]); ok && float64(len(str)) < minLen {
			return fmt.Errorf("%w: %s length %d < minLength %v", ErrValidation, path, len(str), minLen)
		}
		if maxLen, ok := toFloat64OK(schema["maxLength"]); ok && float64(len(str)) > maxLen {
			return fmt.Errorf("%w: %s length %d > maxLength %v", ErrValidation, path, len(str), maxLen)
		}
	}

	if num, ok := toFloat64OK(val); ok {
		if _, isBool := val.(bool); !isBool {
			if minVal, ok := toFloat64OK(schema["minimum"]); ok && num < minVal {
				return fmt.Errorf("%w: %s value %v < minimum %v", ErrValidation, path, num, minVal)
			}
			if maxVal, ok := toFloat64OK(schema["maximum"]); ok && num > maxVal {
				return fmt.Errorf("%w: %s value %v > maximum %v", ErrValidation, path, num, maxVal)
			}
		}
	}

	if obj, ok := val.(map[string]any); ok {
		if reqRaw, hasReq := schema["required"]; hasReq {
			for _, reqField := range toStringList(reqRaw) {
				v, exists := obj[reqField]
				if !exists || v == nil {
					return fmt.Errorf("%w: %s.%s is required by json_schema", ErrValidation, path, reqField)
				}
			}
		}
		props, _ := schema["properties"].(map[string]any)
		if addProps, ok := schema["additionalProperties"].(bool); ok && !addProps && props != nil {
			for k := range obj {
				if _, declared := props[k]; !declared {
					return fmt.Errorf("%w: %s.%s is not allowed by additionalProperties=false", ErrValidation, path, k)
				}
			}
		}
		for propName, propSchemaRaw := range props {
			propVal, exists := obj[propName]
			if !exists {
				continue
			}
			if propSchema, ok := propSchemaRaw.(map[string]any); ok {
				if err := validateJSONSchemaValue(propSchema, propVal, path+"."+propName); err != nil {
					return err
				}
			}
		}
	}

	if arr, ok := val.([]any); ok {
		if itemSchema, ok := schema["items"].(map[string]any); ok {
			for i, elem := range arr {
				if err := validateJSONSchemaValue(itemSchema, elem, fmt.Sprintf("%s[%d]", path, i)); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func matchesJSONSchemaType(expected string, val any) bool {
	switch expected {
	case "object":
		_, ok := val.(map[string]any)
		return ok
	case "array":
		switch val.(type) {
		case []any, []string:
			return true
		default:
			return false
		}
	case "string":
		_, ok := val.(string)
		return ok
	case "boolean":
		_, ok := val.(bool)
		return ok
	case "integer":
		if _, isBool := val.(bool); isBool {
			return false
		}
		if _, isStr := val.(string); isStr {
			return false
		}
		_, err := toInt64Strict(val)
		return err == nil
	case "number":
		if _, isBool := val.(bool); isBool {
			return false
		}
		if _, isStr := val.(string); isStr {
			return false
		}
		_, err := toFloat64Strict(val)
		return err == nil
	case "null":
		return val == nil
	default:
		return true
	}
}

func toFloat64OK(v any) (float64, bool) {
	switch v.(type) {
	case nil, bool, string:
		return 0, false
	default:
		f, err := toFloat64Strict(v)
		return f, err == nil
	}
}

func toAnySlice(v any) []any {
	switch s := v.(type) {
	case []any:
		return s
	case []string:
		out := make([]any, len(s))
		for i, item := range s {
			out[i] = item
		}
		return out
	default:
		return nil
	}
}

func toStringList(v any) []string {
	switch s := v.(type) {
	case []string:
		return s
	case []any:
		out := make([]string, 0, len(s))
		for _, elem := range s {
			if str, ok := elem.(string); ok {
				out = append(out, str)
			}
		}
		return out
	default:
		return nil
	}
}

func copyShallowMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return maps.Clone(m)
}
