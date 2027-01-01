package vault

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

// SettingType identifies the expected value type of a schema-defined setting key.
type SettingType string

const (
	SettingString  SettingType = "string"
	SettingNumber  SettingType = "number"
	SettingBoolean SettingType = "boolean"
	SettingEnum    SettingType = "enum"
)

// SettingDefinition describes a validated setting key in settings.toml.
type SettingDefinition struct {
	Key         string      `json:"key"`
	Type        SettingType `json:"type"`
	Default     any         `json:"default"`
	Description string      `json:"description,omitempty"`
	Values      []string    `json:"values,omitempty"`
}

// Settings holds nested configuration values persisted in settings.toml.
type Settings map[string]any

// FlatEntry is a single dot-notation key/value pair from a flattened Settings tree.
type FlatEntry struct {
	Key   string
	Value any
}

// SettingsStore manages reading, validating, migrating, and atomically writing settings.toml.
type SettingsStore struct {
	paths  *Paths
	schema []SettingDefinition
}

// NewSettingsStore creates a SettingsStore bound to paths with an optional schema.
func NewSettingsStore(paths *Paths, schema ...SettingDefinition) *SettingsStore {
	copied := make([]SettingDefinition, len(schema))
	for i, def := range schema {
		cp := def
		if len(def.Values) > 0 {
			cp.Values = append([]string(nil), def.Values...)
		}
		copied[i] = cp
	}
	return &SettingsStore{
		paths:  paths,
		schema: copied,
	}
}

// Schema returns a defensive copy of the registered setting definitions.
func (s *SettingsStore) Schema() []SettingDefinition {
	out := make([]SettingDefinition, len(s.schema))
	for i, def := range s.schema {
		cp := def
		if len(def.Values) > 0 {
			cp.Values = append([]string(nil), def.Values...)
		}
		out[i] = cp
	}
	return out
}

// DefinitionOf looks up a setting key in the store's schema.
func (s *SettingsStore) DefinitionOf(key string) (SettingDefinition, bool) {
	for _, def := range s.schema {
		if def.Key == key {
			cp := def
			if len(def.Values) > 0 {
				cp.Values = append([]string(nil), def.Values...)
			}
			return cp, true
		}
	}
	return SettingDefinition{}, false
}

// Defaults returns a nested Settings map populated with all schema default values.
func (s *SettingsStore) Defaults() Settings {
	result := Settings{}
	for _, def := range s.schema {
		SetPath(result, def.Key, cloneValue(def.Default))
	}
	return result
}

// Validate checks every schema-defined key present in settings against its declared type.
// Unknown keys outside the schema are preserved without error.
func (s *SettingsStore) Validate(settings Settings) error {
	for _, def := range s.schema {
		val, exists := GetPath(settings, def.Key)
		if !exists {
			continue
		}
		if err := validateValue(def, val); err != nil {
			return err
		}
	}
	return nil
}

// ConvertValue parses a string value according to the schema definition for key.
// Keys outside the schema are returned as plain strings.
func (s *SettingsStore) ConvertValue(key, text string) (any, error) {
	def, ok := s.DefinitionOf(key)
	if !ok {
		return text, nil
	}
	switch def.Type {
	case SettingBoolean:
		switch strings.ToLower(strings.TrimSpace(text)) {
		case "true", "1", "yes", "on":
			return true, nil
		case "false", "0", "no", "off":
			return false, nil
		default:
			return nil, fmt.Errorf("%w: %q expects boolean, got %q", ErrInvalidSettings, key, text)
		}
	case SettingNumber:
		num, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
		if err != nil || math.IsNaN(num) || math.IsInf(num, 0) {
			return nil, fmt.Errorf("%w: %q expects number, got %q", ErrInvalidSettings, key, text)
		}
		if num == math.Trunc(num) && num >= math.MinInt64 && num <= math.MaxInt64 {
			return int64(num), nil
		}
		return num, nil
	case SettingEnum:
		for _, allowed := range def.Values {
			if allowed == text {
				return text, nil
			}
		}
		return nil, fmt.Errorf("%w: %q accepts only [%s], got %q", ErrInvalidSettings, key, strings.Join(def.Values, ", "), text)
	default:
		return text, nil
	}
}

// MigrateLegacy migrates a legacy settings.json file to settings.toml and
// renames settings.json to settings.json.bak. Returns nil if no migration is needed.
func (s *SettingsStore) MigrateLegacy() (Settings, error) {
	legacy := s.paths.LegacySettingsPath()
	if pathExists(s.paths.SettingsPath()) || !pathExists(legacy) {
		return nil, nil
	}
	raw, err := os.ReadFile(legacy)
	if err != nil {
		return nil, fmt.Errorf("vault: read %s: %w", legacy, err)
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, fmt.Errorf("%w: %s does not contain valid JSON", ErrInvalidSettings, legacy)
	}
	obj, ok := decoded.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%w: %s must contain a JSON object", ErrInvalidSettings, legacy)
	}
	data := Settings(obj)
	merged := mergeSettings(s.Defaults(), data)
	if _, err := s.Write(merged); err != nil {
		return nil, err
	}
	if err := os.Rename(legacy, legacy+".bak"); err != nil {
		return nil, fmt.Errorf("vault: rename %s: %w", legacy, err)
	}
	return data, nil
}

// Read loads settings.toml (migrating a legacy settings.json if present),
// merges with schema defaults, and validates schema-defined keys.
func (s *SettingsStore) Read() (Settings, error) {
	if _, err := s.MigrateLegacy(); err != nil {
		return nil, err
	}
	path := s.paths.SettingsPath()
	if !pathExists(path) {
		return s.Defaults(), nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("vault: read %s: %w", path, err)
	}
	parsed, err := ParseTOML(string(raw))
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrInvalidSettings, path, err)
	}
	merged := mergeSettings(s.Defaults(), parsed)
	if err := s.Validate(merged); err != nil {
		return nil, err
	}
	return merged, nil
}

// Write validates settings against the schema and writes settings.toml atomically with mode 0600.
func (s *SettingsStore) Write(settings Settings) (string, error) {
	if settings == nil {
		settings = Settings{}
	}
	if err := s.Validate(settings); err != nil {
		return "", err
	}
	if _, err := s.paths.EnsureBaseDir(); err != nil {
		return "", err
	}
	text, err := StringifyTOML(settings)
	if err != nil {
		return "", fmt.Errorf("%w: encode toml: %v", ErrInvalidSettings, err)
	}
	path := s.paths.SettingsPath()
	if err := writeFileAtomic(path, []byte(text), 0o600); err != nil {
		return "", fmt.Errorf("vault: write %s: %w", path, err)
	}
	return path, nil
}

// Set converts textValue according to the schema, updates key in settings.toml, and persists atomically.
func (s *SettingsStore) Set(key, textValue string) error {
	converted, err := s.ConvertValue(key, textValue)
	if err != nil {
		return err
	}
	current, err := s.Read()
	if err != nil {
		return err
	}
	SetPath(current, key, converted)
	_, err = s.Write(current)
	return err
}

// ParseTOML decodes TOML text into a nested Settings map.
func ParseTOML(raw string) (Settings, error) {
	var data map[string]any
	if _, err := toml.Decode(raw, &data); err != nil {
		return nil, err
	}
	if data == nil {
		data = map[string]any{}
	}
	return Settings(data), nil
}

// StringifyTOML encodes a nested Settings map into TOML text ending with a newline.
func StringifyTOML(settings Settings) (string, error) {
	var buf bytes.Buffer
	enc := toml.NewEncoder(&buf)
	enc.Indent = ""
	if err := enc.Encode(map[string]any(settings)); err != nil {
		return "", err
	}
	text := buf.String()
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text, nil
}

// GetPath reads a value by dot notation and reports whether it exists.
func GetPath(object Settings, key string) (any, bool) {
	parts := strings.Split(key, ".")
	var current any = map[string]any(object)
	for _, part := range parts {
		m, ok := asMap(current)
		if !ok {
			return nil, false
		}
		val, exists := m[part]
		if !exists {
			return nil, false
		}
		current = val
	}
	return current, true
}

// SetPath sets a value by dot notation, creating intermediate maps as needed.
func SetPath(object Settings, key string, value any) {
	parts := strings.Split(key, ".")
	current := map[string]any(object)
	for _, part := range parts[:len(parts)-1] {
		next, ok := asMap(current[part])
		if !ok {
			next = map[string]any{}
			current[part] = next
		}
		current = next
	}
	current[parts[len(parts)-1]] = value
}

// RemovePath deletes a key by dot notation and reports whether it existed.
func RemovePath(object Settings, key string) bool {
	parts := strings.Split(key, ".")
	current := map[string]any(object)
	for _, part := range parts[:len(parts)-1] {
		next, ok := asMap(current[part])
		if !ok {
			return false
		}
		current = next
	}
	last := parts[len(parts)-1]
	if _, exists := current[last]; !exists {
		return false
	}
	delete(current, last)
	return true
}

// Flatten converts a nested Settings map into sorted dot-notation entries.
func Flatten(object Settings) []FlatEntry {
	var entries []FlatEntry
	flattenInto(map[string]any(object), "", &entries)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Key < entries[j].Key
	})
	return entries
}

func validateValue(def SettingDefinition, val any) error {
	switch def.Type {
	case SettingString:
		if _, ok := val.(string); !ok {
			return fmt.Errorf("%w: %q must be a string", ErrInvalidSettings, def.Key)
		}
	case SettingBoolean:
		if _, ok := val.(bool); !ok {
			return fmt.Errorf("%w: %q must be a boolean", ErrInvalidSettings, def.Key)
		}
	case SettingNumber:
		switch val.(type) {
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		default:
			return fmt.Errorf("%w: %q must be a number", ErrInvalidSettings, def.Key)
		}
	case SettingEnum:
		str, ok := val.(string)
		if !ok {
			return fmt.Errorf("%w: %q must be a string enum value", ErrInvalidSettings, def.Key)
		}
		for _, allowed := range def.Values {
			if allowed == str {
				return nil
			}
		}
		return fmt.Errorf("%w: %q accepts only [%s], got %q", ErrInvalidSettings, def.Key, strings.Join(def.Values, ", "), str)
	}
	return nil
}

func flattenInto(m map[string]any, prefix string, out *[]FlatEntry) {
	for k, v := range m {
		full := k
		if prefix != "" {
			full = prefix + "." + k
		}
		if sub, ok := asMap(v); ok {
			flattenInto(sub, full, out)
		} else {
			*out = append(*out, FlatEntry{Key: full, Value: v})
		}
	}
}

func mergeSettings(base, extra Settings) Settings {
	out := Settings{}
	for k, v := range base {
		out[k] = cloneValue(v)
	}
	for k, v := range extra {
		curMap, curIsMap := asMap(out[k])
		newMap, newIsMap := asMap(v)
		if curIsMap && newIsMap {
			out[k] = map[string]any(mergeSettings(Settings(curMap), Settings(newMap)))
		} else {
			out[k] = cloneValue(v)
		}
	}
	return out
}

func cloneValue(v any) any {
	if m, ok := asMap(v); ok {
		cp := make(map[string]any, len(m))
		for k, val := range m {
			cp[k] = cloneValue(val)
		}
		return cp
	}
	return v
}

func asMap(v any) (map[string]any, bool) {
	switch m := v.(type) {
	case map[string]any:
		return m, true
	case Settings:
		return map[string]any(m), true
	default:
		return nil, false
	}
}
