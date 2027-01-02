package customfields

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/mail"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	keySlugPattern    = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	entityTypePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)
	phonePattern      = regexp.MustCompile(`^\+?[0-9][0-9\s().-]{5,24}$`)
)

// ValidateSlugKey checks that key is a valid lowercase snake_case identifier.
func ValidateSlugKey(key string) error {
	if !keySlugPattern.MatchString(key) {
		return fmt.Errorf("%w: invalid field key %q (must match ^[a-z][a-z0-9_]{0,63}$)", ErrValidation, key)
	}
	return nil
}

// ValidateEntityType checks that entityType is a valid normalized entity identifier.
func ValidateEntityType(entityType string) error {
	if !entityTypePattern.MatchString(entityType) {
		return fmt.Errorf("%w: invalid entity_type %q (must match ^[a-z][a-z0-9_-]{0,63}$)", ErrValidation, entityType)
	}
	return nil
}

// validateDefinitionRules validates structural consistency of a FieldDefinition and its ValidationRules.
func validateDefinitionRules(def FieldDefinition) error {
	if err := ValidateEntityType(def.EntityType); err != nil {
		return err
	}
	if err := ValidateSlugKey(def.Key); err != nil {
		return err
	}
	if strings.TrimSpace(def.Label) == "" {
		return fmt.Errorf("%w: field label is required", ErrValidation)
	}
	if !def.Type.Valid() {
		return fmt.Errorf("%w: unsupported field type %q", ErrValidation, def.Type)
	}

	rules := def.Validation
	if rules.Min != nil && rules.Max != nil && *rules.Min > *rules.Max {
		return fmt.Errorf("%w: validation min (%v) cannot exceed max (%v)", ErrValidation, *rules.Min, *rules.Max)
	}
	if rules.MinLen < 0 || rules.MaxLen < 0 {
		return fmt.Errorf("%w: min_len and max_len must be non-negative", ErrValidation)
	}
	if rules.MinLen > 0 && rules.MaxLen > 0 && rules.MinLen > rules.MaxLen {
		return fmt.Errorf("%w: min_len (%d) cannot exceed max_len (%d)", ErrValidation, rules.MinLen, rules.MaxLen)
	}
	if rules.Regex != "" {
		if _, err := regexp.Compile(rules.Regex); err != nil {
			return fmt.Errorf("%w: invalid validation regex %q: %v", ErrValidation, rules.Regex, err)
		}
	}

	if def.Type == FieldTypeSelect || def.Type == FieldTypeMultiSelect {
		if len(rules.Options) == 0 {
			return fmt.Errorf("%w: field %q of type %s requires at least one option", ErrValidation, def.Key, def.Type)
		}
		seen := make(map[string]struct{}, len(rules.Options))
		for _, opt := range rules.Options {
			v := strings.TrimSpace(opt.Value)
			if v == "" {
				return fmt.Errorf("%w: select option value cannot be empty on field %q", ErrValidation, def.Key)
			}
			if _, dup := seen[v]; dup {
				return fmt.Errorf("%w: duplicate option value %q on field %q", ErrValidation, v, def.Key)
			}
			seen[v] = struct{}{}
		}
	}

	if def.Type == FieldTypeRelation && strings.TrimSpace(rules.RelationEntityType) != "" {
		if err := ValidateEntityType(strings.TrimSpace(rules.RelationEntityType)); err != nil {
			return fmt.Errorf("%w: invalid relation_entity_type %q", ErrValidation, rules.RelationEntityType)
		}
	}

	if def.DefaultValue != nil {
		if _, err := normalizeAndValidateValue(def, def.DefaultValue); err != nil {
			return fmt.Errorf("%w: invalid default_value for field %q: %v", ErrValidation, def.Key, err)
		}
	}

	return nil
}

// normalizedColumnValues holds typed projections for indexing and filtering alongside canonical Value.
type normalizedColumnValues struct {
	Value       any
	ValueText   *string
	ValueNumber *float64
	ValueInt    *int64
	ValueBool   *bool
	ValueJSON   string
}

func isEmptyValue(v any) bool {
	if v == nil {
		return true
	}
	switch typed := v.(type) {
	case string:
		return strings.TrimSpace(typed) == ""
	case []string:
		return len(typed) == 0
	case []any:
		return len(typed) == 0
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr && rv.IsNil() {
		return true
	}
	return false
}

// normalizeAndValidateValue validates raw against def and returns canonical + typed projections.
// Assumes raw is non-nil (caller handles nil/Required logic).
func normalizeAndValidateValue(def FieldDefinition, raw any) (normalizedColumnValues, error) {
	if raw == nil {
		return normalizedColumnValues{}, fmt.Errorf("%w: nil value for field %q", ErrValidation, def.Key)
	}
	rv := reflect.ValueOf(raw)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return normalizedColumnValues{}, fmt.Errorf("%w: nil value for field %q", ErrValidation, def.Key)
		}
		raw = rv.Elem().Interface()
	}

	var out normalizedColumnValues

	switch def.Type {
	case FieldTypeText, FieldTypeTextarea:
		s, ok := raw.(string)
		if !ok {
			return out, fmt.Errorf("%w: field %q expects string, got %T", ErrValidation, def.Key, raw)
		}
		if err := checkStringRules(def, s); err != nil {
			return out, err
		}
		out.Value = s
		out.ValueText = &s

	case FieldTypeEmail:
		s, ok := raw.(string)
		if !ok {
			return out, fmt.Errorf("%w: field %q expects email string, got %T", ErrValidation, def.Key, raw)
		}
		s = strings.TrimSpace(s)
		addr, err := mail.ParseAddress(s)
		if err != nil || addr.Address != s || !strings.Contains(addr.Address, "@") {
			return out, fmt.Errorf("%w: field %q invalid email %q", ErrValidation, def.Key, s)
		}
		parts := strings.Split(addr.Address, "@")
		if len(parts) != 2 || parts[0] == "" || !strings.Contains(parts[1], ".") || strings.HasPrefix(parts[1], ".") || strings.HasSuffix(parts[1], ".") {
			return out, fmt.Errorf("%w: field %q invalid email domain %q", ErrValidation, def.Key, s)
		}
		if err := checkStringRules(def, s); err != nil {
			return out, err
		}
		out.Value = s
		out.ValueText = &s

	case FieldTypeURL:
		s, ok := raw.(string)
		if !ok {
			return out, fmt.Errorf("%w: field %q expects url string, got %T", ErrValidation, def.Key, raw)
		}
		s = strings.TrimSpace(s)
		u, err := url.Parse(s)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return out, fmt.Errorf("%w: field %q invalid http/https url %q", ErrValidation, def.Key, s)
		}
		if err := checkStringRules(def, s); err != nil {
			return out, err
		}
		out.Value = s
		out.ValueText = &s

	case FieldTypePhone:
		s, ok := raw.(string)
		if !ok {
			return out, fmt.Errorf("%w: field %q expects phone string, got %T", ErrValidation, def.Key, raw)
		}
		s = strings.TrimSpace(s)
		if !phonePattern.MatchString(s) {
			return out, fmt.Errorf("%w: field %q invalid phone %q", ErrValidation, def.Key, s)
		}
		if err := checkStringRules(def, s); err != nil {
			return out, err
		}
		out.Value = s
		out.ValueText = &s

	case FieldTypeDate:
		s, ok := raw.(string)
		if !ok {
			return out, fmt.Errorf("%w: field %q expects YYYY-MM-DD date string, got %T", ErrValidation, def.Key, raw)
		}
		s = strings.TrimSpace(s)
		parsed, err := time.Parse("2006-01-02", s)
		if err != nil || parsed.Format("2006-01-02") != s {
			return out, fmt.Errorf("%w: field %q invalid YYYY-MM-DD date %q", ErrValidation, def.Key, s)
		}
		if err := checkStringRules(def, s); err != nil {
			return out, err
		}
		unix := parsed.UTC().Unix()
		f := float64(unix)
		out.Value = s
		out.ValueText = &s
		out.ValueInt = &unix
		out.ValueNumber = &f

	case FieldTypeDateTime:
		var formatted string
		var parsed time.Time
		switch t := raw.(type) {
		case time.Time:
			parsed = t.UTC()
			formatted = parsed.Format(time.RFC3339Nano)
		case string:
			s := strings.TrimSpace(t)
			p, err := time.Parse(time.RFC3339Nano, s)
			if err != nil {
				p, err = time.Parse(time.RFC3339, s)
				if err != nil {
					return out, fmt.Errorf("%w: field %q invalid RFC3339 datetime %q", ErrValidation, def.Key, s)
				}
			}
			parsed = p.UTC()
			formatted = s
			if err := checkStringRules(def, formatted); err != nil {
				return out, err
			}
		default:
			return out, fmt.Errorf("%w: field %q expects RFC3339 datetime string or time.Time, got %T", ErrValidation, def.Key, raw)
		}
		unix := parsed.UnixNano()
		f := float64(parsed.Unix())
		out.Value = formatted
		out.ValueText = &formatted
		out.ValueInt = &unix
		out.ValueNumber = &f

	case FieldTypeInteger, FieldTypeMoneyCents:
		iv, err := coerceStrictInt64(raw)
		if err != nil {
			return out, fmt.Errorf("%w: field %q expects integer (%s): %v", ErrValidation, def.Key, def.Type, err)
		}
		fv := float64(iv)
		if err := checkNumericRules(def, fv); err != nil {
			return out, err
		}
		txt := strconv.FormatInt(iv, 10)
		out.Value = iv
		out.ValueInt = &iv
		out.ValueNumber = &fv
		out.ValueText = &txt

	case FieldTypeNumber:
		fv, err := coerceFloat64(raw)
		if err != nil {
			return out, fmt.Errorf("%w: field %q expects number: %v", ErrValidation, def.Key, err)
		}
		if math.IsNaN(fv) || math.IsInf(fv, 0) {
			return out, fmt.Errorf("%w: field %q rejects NaN/Inf", ErrValidation, def.Key)
		}
		if err := checkNumericRules(def, fv); err != nil {
			return out, err
		}
		txt := strconv.FormatFloat(fv, 'f', -1, 64)
		out.Value = fv
		out.ValueNumber = &fv
		out.ValueText = &txt

	case FieldTypeBoolean:
		b, ok := raw.(bool)
		if !ok {
			return out, fmt.Errorf("%w: field %q expects boolean, got %T", ErrValidation, def.Key, raw)
		}
		txt := strconv.FormatBool(b)
		out.Value = b
		out.ValueBool = &b
		out.ValueText = &txt

	case FieldTypeSelect:
		s, ok := raw.(string)
		if !ok {
			return out, fmt.Errorf("%w: field %q expects select option string, got %T", ErrValidation, def.Key, raw)
		}
		if !hasSelectOption(def.Validation.Options, s) {
			return out, fmt.Errorf("%w: field %q value %q is not an allowed option", ErrValidation, def.Key, s)
		}
		if err := checkStringRules(def, s); err != nil {
			return out, err
		}
		out.Value = s
		out.ValueText = &s

	case FieldTypeMultiSelect:
		items, err := coerceStringSlice(raw)
		if err != nil {
			return out, fmt.Errorf("%w: field %q expects []string for multi_select: %v", ErrValidation, def.Key, err)
		}
		if def.Validation.MinLen > 0 && len(items) < def.Validation.MinLen {
			return out, fmt.Errorf("%w: field %q requires at least %d selected options", ErrValidation, def.Key, def.Validation.MinLen)
		}
		if def.Validation.MaxLen > 0 && len(items) > def.Validation.MaxLen {
			return out, fmt.Errorf("%w: field %q allows at most %d selected options", ErrValidation, def.Key, def.Validation.MaxLen)
		}
		dedup := make([]string, 0, len(items))
		seen := make(map[string]struct{}, len(items))
		for _, item := range items {
			if !hasSelectOption(def.Validation.Options, item) {
				return out, fmt.Errorf("%w: field %q value %q is not an allowed option", ErrValidation, def.Key, item)
			}
			if _, ok := seen[item]; !ok {
				seen[item] = struct{}{}
				dedup = append(dedup, item)
			}
		}
		joined := strings.Join(dedup, ",")
		out.Value = dedup
		out.ValueText = &joined

	case FieldTypeRelation:
		s, ok := raw.(string)
		if !ok {
			return out, fmt.Errorf("%w: field %q expects relation target ID string, got %T", ErrValidation, def.Key, raw)
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return out, fmt.Errorf("%w: field %q relation ID cannot be empty", ErrValidation, def.Key)
		}
		if err := checkStringRules(def, s); err != nil {
			return out, err
		}
		out.Value = s
		out.ValueText = &s

	case FieldTypeJSON:
		var normalized any
		switch j := raw.(type) {
		case json.RawMessage:
			if !json.Valid(j) {
				return out, fmt.Errorf("%w: field %q contains invalid JSON", ErrValidation, def.Key)
			}
			if err := json.Unmarshal(j, &normalized); err != nil {
				return out, fmt.Errorf("%w: field %q invalid JSON: %v", ErrValidation, def.Key, err)
			}
		default:
			marshaled, err := json.Marshal(j)
			if err != nil {
				return out, fmt.Errorf("%w: field %q value is not JSON-serializable: %v", ErrValidation, def.Key, err)
			}
			if err := json.Unmarshal(marshaled, &normalized); err != nil {
				return out, fmt.Errorf("%w: field %q invalid JSON: %v", ErrValidation, def.Key, err)
			}
		}
		rawBytes, err := json.Marshal(normalized)
		if err != nil {
			return out, fmt.Errorf("%w: field %q failed JSON encoding: %v", ErrValidation, def.Key, err)
		}
		txt := string(rawBytes)
		out.Value = normalized
		out.ValueText = &txt
		out.ValueJSON = txt
		return out, nil

	default:
		return out, fmt.Errorf("%w: unsupported field type %q", ErrValidation, def.Type)
	}

	rawBytes, err := json.Marshal(out.Value)
	if err != nil {
		return out, fmt.Errorf("%w: marshal value for field %q: %v", ErrValidation, def.Key, err)
	}
	out.ValueJSON = string(rawBytes)
	return out, nil
}

func checkStringRules(def FieldDefinition, s string) error {
	length := utf8.RuneCountInString(s)
	if def.Validation.MinLen > 0 && length < def.Validation.MinLen {
		return fmt.Errorf("%w: field %q length %d is less than min_len %d", ErrValidation, def.Key, length, def.Validation.MinLen)
	}
	if def.Validation.MaxLen > 0 && length > def.Validation.MaxLen {
		return fmt.Errorf("%w: field %q length %d exceeds max_len %d", ErrValidation, def.Key, length, def.Validation.MaxLen)
	}
	if def.Validation.Regex != "" {
		re, err := regexp.Compile(def.Validation.Regex)
		if err != nil || !re.MatchString(s) {
			return fmt.Errorf("%w: field %q does not match pattern %q", ErrValidation, def.Key, def.Validation.Regex)
		}
	}
	return nil
}

func checkNumericRules(def FieldDefinition, v float64) error {
	if def.Validation.Min != nil && v < *def.Validation.Min {
		return fmt.Errorf("%w: field %q value %v is below min %v", ErrValidation, def.Key, v, *def.Validation.Min)
	}
	if def.Validation.Max != nil && v > *def.Validation.Max {
		return fmt.Errorf("%w: field %q value %v exceeds max %v", ErrValidation, def.Key, v, *def.Validation.Max)
	}
	return nil
}

func hasSelectOption(opts []SelectOption, val string) bool {
	for _, opt := range opts {
		if opt.Value == val {
			return true
		}
	}
	return false
}

func coerceStrictInt64(raw any) (int64, error) {
	switch n := raw.(type) {
	case int64:
		return n, nil
	case int:
		return int64(n), nil
	case int32:
		return int64(n), nil
	case int16:
		return int64(n), nil
	case int8:
		return int64(n), nil
	case uint:
		if uint64(n) > math.MaxInt64 {
			return 0, errors.New("uint overflows int64")
		}
		return int64(n), nil
	case uint64:
		if n > math.MaxInt64 {
			return 0, errors.New("uint64 overflows int64")
		}
		return int64(n), nil
	case uint32:
		return int64(n), nil
	case uint16:
		return int64(n), nil
	case uint8:
		return int64(n), nil
	case json.Number:
		return n.Int64()
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n {
			return 0, fmt.Errorf("fractional float %v is not a valid integer", n)
		}
		if n > float64(math.MaxInt64) || n < float64(math.MinInt64) {
			return 0, fmt.Errorf("float %v overflows int64", n)
		}
		return int64(n), nil
	case float32:
		f := float64(n)
		if math.IsNaN(f) || math.IsInf(f, 0) || math.Trunc(f) != f {
			return 0, fmt.Errorf("fractional float %v is not a valid integer", n)
		}
		return int64(f), nil
	default:
		return 0, fmt.Errorf("cannot convert %T to int64", raw)
	}
}

func coerceFloat64(raw any) (float64, error) {
	switch n := raw.(type) {
	case float64:
		return n, nil
	case float32:
		return float64(n), nil
	case int:
		return float64(n), nil
	case int64:
		return float64(n), nil
	case int32:
		return float64(n), nil
	case int16:
		return float64(n), nil
	case int8:
		return float64(n), nil
	case uint:
		return float64(n), nil
	case uint64:
		return float64(n), nil
	case uint32:
		return float64(n), nil
	case uint16:
		return float64(n), nil
	case uint8:
		return float64(n), nil
	case json.Number:
		return n.Float64()
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", raw)
	}
}

func coerceStringSlice(raw any) ([]string, error) {
	switch v := raw.(type) {
	case []string:
		out := make([]string, len(v))
		copy(out, v)
		return out, nil
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("element %T is not a string", item)
			}
			out = append(out, s)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unsupported slice type %T", raw)
	}
}

func decodeStoredValue(ft FieldType, valueJSON string) (any, error) {
	if valueJSON == "" {
		return nil, nil
	}
	switch ft {
	case FieldTypeInteger, FieldTypeMoneyCents:
		dec := json.NewDecoder(strings.NewReader(valueJSON))
		dec.UseNumber()
		var num json.Number
		if err := dec.Decode(&num); err != nil {
			return nil, err
		}
		return num.Int64()
	case FieldTypeNumber:
		var f float64
		if err := json.Unmarshal([]byte(valueJSON), &f); err != nil {
			return nil, err
		}
		return f, nil
	case FieldTypeBoolean:
		var b bool
		if err := json.Unmarshal([]byte(valueJSON), &b); err != nil {
			return nil, err
		}
		return b, nil
	case FieldTypeMultiSelect:
		var list []string
		if err := json.Unmarshal([]byte(valueJSON), &list); err != nil {
			return nil, err
		}
		return list, nil
	case FieldTypeJSON:
		var v any
		if err := json.Unmarshal([]byte(valueJSON), &v); err != nil {
			return nil, err
		}
		return v, nil
	default:
		var s string
		if err := json.Unmarshal([]byte(valueJSON), &s); err != nil {
			return nil, err
		}
		return s, nil
	}
}

func valuesEqual(a, b any) bool {
	ja, errA := json.Marshal(a)
	jb, errB := json.Marshal(b)
	if errA != nil || errB != nil {
		return reflect.DeepEqual(a, b)
	}
	return string(ja) == string(jb)
}
