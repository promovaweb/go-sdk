package tmpl

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// FilterFunc transforms a value using an optional string argument (from `:arg`).
type FilterFunc func(val any, arg string) (any, error)

func defaultFilters() map[string]FilterFunc {
	return map[string]FilterFunc{
		"upper":     filterUpper,
		"lower":     filterLower,
		"trim":      filterTrim,
		"title":     filterTitle,
		"truncate":  filterTruncate,
		"default":   filterDefault,
		"money_brl": filterMoneyBRL,
		"date_br":   filterDateBR,
	}
}

func filterUpper(val any, _ string) (any, error) {
	return strings.ToUpper(toString(val)), nil
}

func filterLower(val any, _ string) (any, error) {
	return strings.ToLower(toString(val)), nil
}

func filterTrim(val any, _ string) (any, error) {
	return strings.TrimSpace(toString(val)), nil
}

func filterTitle(val any, _ string) (any, error) {
	s := strings.ToLower(toString(val))
	var b strings.Builder
	b.Grow(len(s))
	capNext := true
	for _, r := range s {
		if unicode.IsSpace(r) || r == '-' || r == '_' || r == '/' {
			capNext = true
			b.WriteRune(r)
			continue
		}
		if capNext {
			b.WriteRune(unicode.ToUpper(r))
			capNext = false
		} else {
			b.WriteRune(r)
		}
	}
	return b.String(), nil
}

func filterTruncate(val any, arg string) (any, error) {
	n, err := strconv.Atoi(strings.TrimSpace(arg))
	if err != nil || n < 0 {
		return nil, fmt.Errorf("%w: invalid truncate length %q", ErrSyntax, arg)
	}
	s := toString(val)
	if utf8.RuneCountInString(s) <= n {
		return s, nil
	}
	if n == 0 {
		return "", nil
	}
	runes := []rune(s)
	return string(runes[:n]), nil
}

func filterDefault(val any, arg string) (any, error) {
	if val == nil || !isTruthy(val) {
		return arg, nil
	}
	s := toString(val)
	if strings.TrimSpace(s) == "" {
		return arg, nil
	}
	return val, nil
}

// filterMoneyBRL formats integer cents as Brazilian Real ("R$ 1.234,56")
// without using float64.
func filterMoneyBRL(val any, _ string) (any, error) {
	cents, ok := toInt64(val)
	if !ok {
		return nil, fmt.Errorf("%w: money_brl expects integer cents, got %T", ErrSyntax, val)
	}
	neg := cents < 0
	if neg {
		cents = -cents
	}
	reais := cents / 100
	rem := cents % 100

	reaisStr := strconv.FormatInt(reais, 10)
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	b.WriteString("R$ ")
	n := len(reaisStr)
	for i := 0; i < n; i++ {
		if i > 0 && (n-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteByte(reaisStr[i])
	}
	b.WriteByte(',')
	if rem < 10 {
		b.WriteByte('0')
	}
	b.WriteString(strconv.FormatInt(rem, 10))
	return b.String(), nil
}

func toInt64(val any) (int64, bool) {
	switch v := val.(type) {
	case int64:
		return v, true
	case int:
		return int64(v), true
	case int32:
		return int64(v), true
	case int16:
		return int64(v), true
	case int8:
		return int64(v), true
	case uint:
		return int64(v), true
	case uint64:
		return int64(v), true
	case uint32:
		return int64(v), true
	case uint16:
		return int64(v), true
	case uint8:
		return int64(v), true
	case string:
		i, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err == nil {
			return i, true
		}
		return 0, false
	default:
		return 0, false
	}
}

// filterDateBR formats time.Time or RFC3339 strings as "DD/MM/AAAA".
func filterDateBR(val any, _ string) (any, error) {
	switch v := val.(type) {
	case time.Time:
		return v.Format("02/01/2006"), nil
	case *time.Time:
		if v == nil {
			return "", nil
		}
		return v.Format("02/01/2006"), nil
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return "", nil
		}
		if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
			return t.Format("02/01/2006"), nil
		}
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			return t.Format("02/01/2006"), nil
		}
		return nil, fmt.Errorf("%w: date_br expects time.Time or RFC3339 string, got %q", ErrSyntax, s)
	default:
		return nil, fmt.Errorf("%w: date_br expects time.Time or RFC3339 string, got %T", ErrSyntax, val)
	}
}

type filterCall struct {
	name string
	arg  string
}

// parseExpr splits "cliente.nome | default:\"Cliente\" | upper" into the
// variable path and the ordered slice of filter calls.
func parseExpr(raw string) (string, []filterCall, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil, fmt.Errorf("%w: empty expression", ErrSyntax)
	}
	parts, err := splitOutsideQuotes(raw, '|')
	if err != nil {
		return "", nil, err
	}
	varPath := strings.TrimSpace(parts[0])
	if varPath == "" {
		return "", nil, fmt.Errorf("%w: empty variable name in %q", ErrSyntax, raw)
	}
	var filters []filterCall
	for _, p := range parts[1:] {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		name, arg, hasArg := strings.Cut(p, ":")
		name = strings.TrimSpace(name)
		if name == "" {
			return "", nil, fmt.Errorf("%w: empty filter name in %q", ErrSyntax, raw)
		}
		if hasArg {
			arg = strings.TrimSpace(arg)
			if len(arg) >= 2 && ((arg[0] == '"' && arg[len(arg)-1] == '"') || (arg[0] == '\'' && arg[len(arg)-1] == '\'')) {
				arg = arg[1 : len(arg)-1]
			}
		}
		filters = append(filters, filterCall{name: name, arg: arg})
	}
	return varPath, filters, nil
}

func splitOutsideQuotes(s string, sep byte) ([]string, error) {
	var out []string
	var quote byte
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		if c == sep {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("%w: unclosed quote in %q", ErrSyntax, s)
	}
	out = append(out, s[start:])
	return out, nil
}
