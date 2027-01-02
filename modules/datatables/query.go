package datatables

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/mail"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ResolvePath extrai o valor em data seguindo um caminho dot-notation
// (ex.: "customer.address.city", "metrics.score", "items.0.sku").
// Se data contiver uma chave literal com ponto (ex.: data["a.b"]), ela tem precedência.
func ResolvePath(data map[string]any, path string) (any, bool) {
	if data == nil {
		return nil, false
	}
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return nil, false
	}
	if v, ok := data[trimmed]; ok {
		return v, true
	}

	parts := strings.Split(trimmed, ".")
	var curr any = data
	for _, part := range parts {
		if part == "" {
			return nil, false
		}
		switch node := curr.(type) {
		case map[string]any:
			val, exists := node[part]
			if !exists {
				return nil, false
			}
			curr = val
		case []any:
			idx, err := strconv.Atoi(part)
			if err != nil || idx < 0 || idx >= len(node) {
				return nil, false
			}
			curr = node[idx]
		case []string:
			idx, err := strconv.Atoi(part)
			if err != nil || idx < 0 || idx >= len(node) {
				return nil, false
			}
			curr = node[idx]
		default:
			return nil, false
		}
	}
	return curr, true
}

// resolveRowField resolve tanto metadados da linha (id, created_at, updated_at) quanto caminhos em Row.Data.
func resolveRowField(row Row, path string) (any, bool) {
	switch strings.TrimSpace(path) {
	case "_id":
		return row.ID, true
	case "_created_at":
		return row.CreatedAt.UTC().Format(time.RFC3339Nano), true
	case "_updated_at":
		return row.UpdatedAt.UTC().Format(time.RFC3339Nano), true
	}
	if v, ok := ResolvePath(row.Data, path); ok {
		return v, true
	}
	switch strings.TrimSpace(path) {
	case "id":
		return row.ID, true
	case "created_at":
		return row.CreatedAt.UTC().Format(time.RFC3339Nano), true
	case "updated_at":
		return row.UpdatedAt.UTC().Format(time.RFC3339Nano), true
	}
	return nil, false
}

// ApplyMergePatch aplica o algoritmo JSON Merge Patch (RFC 7396) sobre target com patch.
// Chaves cujo valor em patch seja nil são removidas; mapas aninhados são mesclados recursivamente;
// arrays e valores escalares substituem o valor anterior. Retorna um novo mapa clonado.
func ApplyMergePatch(target, patch map[string]any) map[string]any {
	out := cloneMap(target)
	if out == nil {
		out = map[string]any{}
	}
	for k, patchVal := range patch {
		if patchVal == nil {
			delete(out, k)
			continue
		}
		patchMap, patchIsMap := patchVal.(map[string]any)
		if patchIsMap {
			existingMap, existingIsMap := out[k].(map[string]any)
			if !existingIsMap {
				existingMap = map[string]any{}
			}
			out[k] = ApplyMergePatch(existingMap, patchMap)
			continue
		}
		out[k] = cloneAny(patchVal)
	}
	return out
}

// ValidateQuery valida operadores de filtro e parâmetros de paginação.
func ValidateQuery(q Query) error {
	if q.Limit < 0 || q.Offset < 0 {
		return fmt.Errorf("%w: negative limit or offset", ErrValidation)
	}
	if q.Filter != nil {
		if err := validateFilter(*q.Filter); err != nil {
			return err
		}
	}
	for _, f := range q.Filters {
		if err := validateFilter(f); err != nil {
			return err
		}
	}
	return nil
}

func validateFilter(f Filter) error {
	if len(f.Filters) > 0 {
		if f.Logic != "" && f.Logic != LogicAnd && f.Logic != LogicOr {
			return fmt.Errorf("%w: invalid filter logic %q", ErrValidation, f.Logic)
		}
		for _, child := range f.Filters {
			if err := validateFilter(child); err != nil {
				return err
			}
		}
		if strings.TrimSpace(f.Field) == "" {
			return nil
		}
	}
	if strings.TrimSpace(f.Field) == "" {
		return fmt.Errorf("%w: filter field must not be empty", ErrValidation)
	}
	op := f.Op
	if op == "" {
		op = OpEq
	}
	if !op.Valid() {
		return fmt.Errorf("%w: unsupported filter operator %q", ErrValidation, op)
	}
	return nil
}

// ExecuteQuery executa filtragem composta (AND/OR), busca textual, ordenação multi-campo
// e paginação sobre um conjunto de linhas em memória.
func ExecuteQuery(rows []Row, q Query) (QueryResult, error) {
	if err := ValidateQuery(q); err != nil {
		return QueryResult{}, err
	}

	searchNeedle := strings.ToLower(strings.TrimSpace(q.Search))
	matched := make([]Row, 0, len(rows))
	for _, row := range rows {
		if !matchesQueryFilters(row, q.Filter, q.Filters, q.Logic) {
			continue
		}
		if searchNeedle != "" && !rowMatchesSearch(row, searchNeedle) {
			continue
		}
		matched = append(matched, row.Clone())
	}

	sortRows(matched, q.Sort)

	total := len(matched)
	start := q.Offset
	if start > total {
		start = total
	}
	end := total
	if q.Limit > 0 && start+q.Limit < end {
		end = start + q.Limit
	}

	page := matched[start:end]
	if page == nil {
		page = []Row{}
	}
	return QueryResult{
		Rows:   page,
		Total:  total,
		Limit:  q.Limit,
		Offset: q.Offset,
	}, nil
}

func matchesQueryFilters(row Row, root *Filter, list []Filter, listLogic LogicOp) bool {
	if root != nil && !evalFilter(row, *root) {
		return false
	}
	if len(list) == 0 {
		return true
	}
	if listLogic == LogicOr {
		for _, f := range list {
			if evalFilter(row, f) {
				return true
			}
		}
		return false
	}
	for _, f := range list {
		if !evalFilter(row, f) {
			return false
		}
	}
	return true
}

func evalFilter(row Row, f Filter) bool {
	hasChildren := len(f.Filters) > 0
	hasLeaf := strings.TrimSpace(f.Field) != ""

	childrenMatch := true
	if hasChildren {
		if f.Logic == LogicOr {
			childrenMatch = false
			for _, child := range f.Filters {
				if evalFilter(row, child) {
					childrenMatch = true
					break
				}
			}
		} else {
			for _, child := range f.Filters {
				if !evalFilter(row, child) {
					childrenMatch = false
					break
				}
			}
		}
	}

	if !hasLeaf {
		return childrenMatch
	}
	if hasChildren && !childrenMatch {
		return false
	}

	op := f.Op
	if op == "" {
		op = OpEq
	}

	actual, exists := resolveRowField(row, f.Field)
	isNull := !exists || actual == nil

	switch op {
	case OpIsNull:
		return isNull
	case OpNotNull:
		return !isNull
	case OpEq:
		if isNull {
			return f.Value == nil
		}
		return valuesEqualOrMember(actual, f.Value)
	case OpNeq:
		if isNull {
			return f.Value != nil
		}
		return !valuesEqualOrMember(actual, f.Value)
	case OpGt:
		if isNull || f.Value == nil {
			return false
		}
		c, ok := compareValuesOrdered(actual, f.Value)
		return ok && c > 0
	case OpGte:
		if isNull || f.Value == nil {
			return false
		}
		c, ok := compareValuesOrdered(actual, f.Value)
		return ok && c >= 0
	case OpLt:
		if isNull || f.Value == nil {
			return false
		}
		c, ok := compareValuesOrdered(actual, f.Value)
		return ok && c < 0
	case OpLte:
		if isNull || f.Value == nil {
			return false
		}
		c, ok := compareValuesOrdered(actual, f.Value)
		return ok && c <= 0
	case OpContains:
		if isNull || f.Value == nil {
			return false
		}
		return evalContains(actual, f.Value)
	case OpStartsWith:
		if isNull || f.Value == nil {
			return false
		}
		return strings.HasPrefix(strings.ToLower(stringifyScalar(actual)), strings.ToLower(stringifyScalar(f.Value)))
	case OpEndsWith:
		if isNull || f.Value == nil {
			return false
		}
		return strings.HasSuffix(strings.ToLower(stringifyScalar(actual)), strings.ToLower(stringifyScalar(f.Value)))
	case OpIn:
		if isNull {
			return false
		}
		return valueInSet(actual, f.Value)
	case OpNotIn:
		if isNull {
			return true
		}
		return !valueInSet(actual, f.Value)
	default:
		return false
	}
}

func valuesEqualOrMember(actual, target any) bool {
	return valuesEqual(actual, target)
}

func valuesEqual(a, b any) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if ab, aIsBool := a.(bool); aIsBool {
		bb, err := toBoolStrict(b)
		return err == nil && ab == bb
	}
	if bb, bIsBool := b.(bool); bIsBool {
		ab, err := toBoolStrict(a)
		return err == nil && ab == bb
	}
	if af, aOK := toNumericComparable(a); aOK {
		if bf, bOK := toNumericComparable(b); bOK {
			return af == bf
		}
	}
	switch av := a.(type) {
	case []string:
		if bs, err := toStringSliceStrict(b); err == nil {
			return slices.Equal(av, bs)
		}
	case []any:
		aj, _ := json.Marshal(av)
		bj, _ := json.Marshal(b)
		return string(aj) == string(bj)
	case map[string]any:
		aj, _ := json.Marshal(av)
		bj, _ := json.Marshal(b)
		return string(aj) == string(bj)
	}
	return stringifyScalar(a) == stringifyScalar(b)
}

func toNumericComparable(v any) (float64, bool) {
	switch val := v.(type) {
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64, json.Number:
		f, err := toFloat64Strict(val)
		return f, err == nil
	default:
		return 0, false
	}
}

func compareValuesOrdered(a, b any) (int, bool) {
	if af, aOK := toNumericComparable(a); aOK {
		if bf, bOK := toNumericComparable(b); bOK {
			return cmp.Compare(af, bf), true
		}
		if bs, ok := b.(string); ok {
			if bf, err := strconv.ParseFloat(strings.TrimSpace(bs), 64); err == nil {
				return cmp.Compare(af, bf), true
			}
		}
	}
	if bf, bOK := toNumericComparable(b); bOK {
		if as, ok := a.(string); ok {
			if af, err := strconv.ParseFloat(strings.TrimSpace(as), 64); err == nil {
				return cmp.Compare(af, bf), true
			}
		}
	}

	if at, aOK := parseComparableTime(a); aOK {
		if bt, bOK := parseComparableTime(b); bOK {
			return at.Compare(bt), true
		}
	}

	as, aIsStr := a.(string)
	bs, bIsStr := b.(string)
	if aIsStr && bIsStr {
		return cmp.Compare(as, bs), true
	}
	return 0, false
}

func parseComparableTime(v any) (time.Time, bool) {
	switch val := v.(type) {
	case time.Time:
		return val.UTC(), true
	case string:
		s := strings.TrimSpace(val)
		if len(s) < 10 {
			return time.Time{}, false
		}
		for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02"} {
			if t, err := time.Parse(layout, s); err == nil {
				return t.UTC(), true
			}
		}
	}
	return time.Time{}, false
}

func evalContains(actual, needle any) bool {
	switch v := actual.(type) {
	case []string:
		target := stringifyScalar(needle)
		for _, elem := range v {
			if strings.EqualFold(elem, target) {
				return true
			}
		}
		return false
	case []any:
		for _, elem := range v {
			if valuesEqual(elem, needle) || strings.EqualFold(stringifyScalar(elem), stringifyScalar(needle)) {
				return true
			}
		}
		return false
	default:
		return strings.Contains(strings.ToLower(stringifyScalar(actual)), strings.ToLower(stringifyScalar(needle)))
	}
}

func valueInSet(actual, setRaw any) bool {
	list := expandSetValues(setRaw)
	if len(list) == 0 {
		return false
	}
	switch arr := actual.(type) {
	case []string:
		for _, item := range arr {
			for _, candidate := range list {
				if valuesEqual(item, candidate) {
					return true
				}
			}
		}
		return false
	case []any:
		for _, item := range arr {
			for _, candidate := range list {
				if valuesEqual(item, candidate) {
					return true
				}
			}
		}
		return false
	}
	for _, candidate := range list {
		if valuesEqual(actual, candidate) {
			return true
		}
	}
	return false
}

func expandSetValues(v any) []any {
	switch s := v.(type) {
	case []any:
		return s
	case []string:
		out := make([]any, len(s))
		for i, item := range s {
			out[i] = item
		}
		return out
	case []int:
		out := make([]any, len(s))
		for i, item := range s {
			out[i] = int64(item)
		}
		return out
	case []int64:
		out := make([]any, len(s))
		for i, item := range s {
			out[i] = item
		}
		return out
	case []float64:
		out := make([]any, len(s))
		for i, item := range s {
			out[i] = item
		}
		return out
	default:
		if v == nil {
			return nil
		}
		return []any{v}
	}
}

func stringifyScalar(v any) string {
	switch val := v.(type) {
	case nil:
		return ""
	case string:
		return val
	case bool:
		return strconv.FormatBool(val)
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case json.Number:
		return val.String()
	case time.Time:
		return val.UTC().Format(time.RFC3339)
	default:
		b, err := json.Marshal(val)
		if err != nil {
			return fmt.Sprint(val)
		}
		return string(b)
	}
}

func rowMatchesSearch(row Row, needleLower string) bool {
	return anyMatchesSearch(row.Data, needleLower)
}

func anyMatchesSearch(v any, needleLower string) bool {
	switch val := v.(type) {
	case nil:
		return false
	case string:
		return strings.Contains(strings.ToLower(val), needleLower)
	case map[string]any:
		for _, child := range val {
			if anyMatchesSearch(child, needleLower) {
				return true
			}
		}
		return false
	case []any:
		for _, child := range val {
			if anyMatchesSearch(child, needleLower) {
				return true
			}
		}
		return false
	case []string:
		for _, child := range val {
			if strings.Contains(strings.ToLower(child), needleLower) {
				return true
			}
		}
		return false
	default:
		return strings.Contains(strings.ToLower(stringifyScalar(val)), needleLower)
	}
}

func sortRows(rows []Row, sorts []SortField) {
	if len(rows) <= 1 {
		return
	}
	if len(sorts) == 0 {
		slices.SortStableFunc(rows, func(a, b Row) int {
			if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
				return c
			}
			return cmp.Compare(a.ID, b.ID)
		})
		return
	}

	slices.SortStableFunc(rows, func(a, b Row) int {
		for _, sf := range sorts {
			av, aExists := resolveRowField(a, sf.Field)
			bv, bExists := resolveRowField(b, sf.Field)
			aNull := !aExists || av == nil
			bNull := !bExists || bv == nil
			if aNull && bNull {
				continue
			}
			// Valores nulos sempre ficam por último para previsibilidade.
			if aNull {
				return 1
			}
			if bNull {
				return -1
			}
			c := compareAnyForSort(av, bv)
			if c != 0 {
				if sf.IsDesc() {
					return -c
				}
				return c
			}
		}
		return cmp.Compare(a.ID, b.ID)
	})
}

func compareAnyForSort(a, b any) int {
	if c, ok := compareValuesOrdered(a, b); ok {
		return c
	}
	if ab, aOK := a.(bool); aOK {
		if bb, bOK := b.(bool); bOK {
			switch {
			case ab == bb:
				return 0
			case !ab && bb:
				return -1
			default:
				return 1
			}
		}
	}
	return cmp.Compare(stringifyScalar(a), stringifyScalar(b))
}

// ExecuteAggregate executa agregações (count, sum, avg, min, max) com GroupBy opcional
// (incluindo caminhos dot-notation aninhados).
func ExecuteAggregate(rows []Row, aq AggregateQuery) (AggregateResult, error) {
	if aq.Filter != nil {
		if err := validateFilter(*aq.Filter); err != nil {
			return AggregateResult{}, err
		}
	}
	for _, f := range aq.Filters {
		if err := validateFilter(f); err != nil {
			return AggregateResult{}, err
		}
	}

	metrics := aq.Metrics
	if len(metrics) == 0 {
		op := aq.Op
		if op == "" {
			op = AggCount
		}
		metrics = []AggregateMetric{{
			Alias: aq.Alias,
			Op:    op,
			Field: aq.Field,
		}}
	}
	for _, m := range metrics {
		if !m.Op.Valid() {
			return AggregateResult{}, fmt.Errorf("%w: unsupported aggregate op %q", ErrValidation, m.Op)
		}
		if m.Op != AggCount && strings.TrimSpace(m.Field) == "" {
			return AggregateResult{}, fmt.Errorf("%w: aggregate op %s requires field", ErrValidation, m.Op)
		}
	}

	searchNeedle := strings.ToLower(strings.TrimSpace(aq.Search))
	filtered := make([]Row, 0, len(rows))
	for _, r := range rows {
		if !matchesQueryFilters(r, aq.Filter, aq.Filters, aq.Logic) {
			continue
		}
		if searchNeedle != "" && !rowMatchesSearch(r, searchNeedle) {
			continue
		}
		filtered = append(filtered, r)
	}

	type bucketAcc struct {
		groupValues map[string]any
		rows        []Row
	}

	var order []string
	bucketsMap := make(map[string]*bucketAcc)

	if len(aq.GroupBy) == 0 {
		order = []string{"__all__"}
		bucketsMap["__all__"] = &bucketAcc{rows: filtered}
	} else {
		for _, r := range filtered {
			grp := make(map[string]any, len(aq.GroupBy))
			var keyParts []string
			for _, gField := range aq.GroupBy {
				val, ok := resolveRowField(r, gField)
				if !ok {
					val = nil
				}
				grp[gField] = cloneAny(val)
				rawKey, _ := json.Marshal(val)
				keyParts = append(keyParts, gField+"="+string(rawKey))
			}
			bKey := strings.Join(keyParts, "|")
			acc, exists := bucketsMap[bKey]
			if !exists {
				acc = &bucketAcc{groupValues: grp}
				bucketsMap[bKey] = acc
				order = append(order, bKey)
			}
			acc.rows = append(acc.rows, r)
		}
	}

	slices.Sort(order)

	outBuckets := make([]AggregateBucket, 0, len(order))
	for _, bKey := range order {
		acc := bucketsMap[bKey]
		values := make(map[string]any, len(metrics))
		var primaryVal any
		for idx, m := range metrics {
			val := computeMetric(acc.rows, m)
			values[m.MetricKey()] = val
			if idx == 0 {
				primaryVal = val
			}
		}
		outBuckets = append(outBuckets, AggregateBucket{
			Group:  acc.groupValues,
			Count:  len(acc.rows),
			Value:  primaryVal,
			Values: values,
		})
	}

	return AggregateResult{
		TotalRows: len(filtered),
		Buckets:   outBuckets,
	}, nil
}

func computeMetric(rows []Row, m AggregateMetric) any {
	field := strings.TrimSpace(m.Field)
	switch m.Op {
	case AggCount:
		if field == "" || field == "*" {
			return int64(len(rows))
		}
		var n int64
		for _, r := range rows {
			if v, ok := resolveRowField(r, field); ok && v != nil {
				n++
			}
		}
		return n

	case AggSum:
		var sum float64
		allInts := true
		var intSum int64
		for _, r := range rows {
			v, ok := resolveRowField(r, field)
			if !ok || v == nil {
				continue
			}
			if i, err := toInt64Strict(v); err == nil {
				if _, isFloat := v.(float64); !isFloat {
					intSum += i
					sum += float64(i)
					continue
				}
			}
			if f, err := toFloat64Strict(v); err == nil {
				allInts = false
				sum += f
			}
		}
		if allInts {
			return intSum
		}
		return sum

	case AggAvg:
		var sum float64
		var count int64
		for _, r := range rows {
			v, ok := resolveRowField(r, field)
			if !ok || v == nil {
				continue
			}
			if f, err := toFloat64Strict(v); err == nil {
				sum += f
				count++
			}
		}
		if count == 0 {
			return float64(0)
		}
		return sum / float64(count)

	case AggMin:
		var best any
		hasBest := false
		for _, r := range rows {
			v, ok := resolveRowField(r, field)
			if !ok || v == nil {
				continue
			}
			if !hasBest || compareAnyForSort(v, best) < 0 {
				best = v
				hasBest = true
			}
		}
		return best

	case AggMax:
		var best any
		hasBest := false
		for _, r := range rows {
			v, ok := resolveRowField(r, field)
			if !ok || v == nil {
				continue
			}
			if !hasBest || compareAnyForSort(v, best) > 0 {
				best = v
				hasBest = true
			}
		}
		return best
	default:
		return nil
	}
}

// inferColumnsFromRows analisa documentos existentes e sugere colunas estruturadas tipadas.
func inferColumnsFromRows(rows []Row) []Column {
	if len(rows) == 0 {
		return []Column{}
	}

	type fieldStats struct {
		key      string
		nonNull  int
		samples  []any
		typesHit map[ColumnType]int
	}

	var keysOrder []string
	statsByKey := make(map[string]*fieldStats)

	for _, r := range rows {
		keys := make([]string, 0, len(r.Data))
		for k := range r.Data {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			st, ok := statsByKey[k]
			if !ok {
				st = &fieldStats{key: k, typesHit: make(map[ColumnType]int)}
				statsByKey[k] = st
				keysOrder = append(keysOrder, k)
			}
			v := r.Data[k]
			if v == nil {
				continue
			}
			st.nonNull++
			st.samples = append(st.samples, v)
			st.typesHit[detectValueColumnType(v)]++
		}
	}

	totalRows := len(rows)
	cols := make([]Column, 0, len(keysOrder))
	for pos, k := range keysOrder {
		st := statsByKey[k]
		colType := pickUnifiedColumnType(st.typesHit)
		required := st.nonNull == totalRows && totalRows > 0
		cols = append(cols, Column{
			Key:      k,
			Name:     humanizeColumnKey(k),
			Type:     colType,
			Required: required,
			Position: pos,
		})
	}
	return cols
}

func detectValueColumnType(v any) ColumnType {
	switch val := v.(type) {
	case bool:
		return ColumnBoolean
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return ColumnInteger
	case float32, float64:
		f, _ := toFloat64Strict(val)
		if float64(int64(f)) == f {
			return ColumnInteger
		}
		return ColumnNumber
	case json.Number:
		if _, err := val.Int64(); err == nil {
			return ColumnInteger
		}
		return ColumnNumber
	case []string:
		return ColumnJSON
	case []any:
		return ColumnJSON
	case map[string]any:
		return ColumnJSON
	case string:
		s := strings.TrimSpace(val)
		if s == "" {
			return ColumnText
		}
		if len(s) == 10 {
			if _, err := time.Parse("2006-01-02", s); err == nil {
				return ColumnDate
			}
		}
		if len(s) >= 20 {
			if _, err := time.Parse(time.RFC3339, s); err == nil {
				return ColumnDatetime
			}
		}
		if strings.Contains(s, "@") && !strings.Contains(s, " ") {
			if addr, err := mail.ParseAddress(s); err == nil && addr.Address == s {
				return ColumnEmail
			}
		}
		if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
			if u, err := url.Parse(s); err == nil && u.Host != "" {
				return ColumnURL
			}
		}
		if strings.Contains(s, "\n") || len(s) > 200 {
			return ColumnTextarea
		}
		return ColumnText
	default:
		return ColumnJSON
	}
}

func pickUnifiedColumnType(hits map[ColumnType]int) ColumnType {
	if len(hits) == 0 {
		return ColumnText
	}
	if len(hits) == 1 {
		for t := range hits {
			return t
		}
	}
	// int + number -> number
	if len(hits) == 2 && hits[ColumnInteger] > 0 && hits[ColumnNumber] > 0 {
		return ColumnNumber
	}
	// text + textarea/email/url/date/datetime -> textarea se houver textarea, senão text
	allStringCompatible := true
	for t := range hits {
		switch t {
		case ColumnText, ColumnTextarea, ColumnEmail, ColumnURL, ColumnDate, ColumnDatetime:
		default:
			allStringCompatible = false
		}
	}
	if allStringCompatible {
		if hits[ColumnTextarea] > 0 {
			return ColumnTextarea
		}
		return ColumnText
	}
	return ColumnJSON
}

func humanizeColumnKey(key string) string {
	replaced := strings.NewReplacer("_", " ", "-", " ").Replace(strings.TrimSpace(key))
	words := strings.Fields(replaced)
	if len(words) == 0 {
		return key
	}
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}
