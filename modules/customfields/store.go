package customfields

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Store defines the persistence contract for polymorphic custom field definitions and values.
// Every method is scoped by tenantID to enforce multi-tenant isolation.
type Store interface {
	CreateDefinition(ctx context.Context, def FieldDefinition) error
	UpdateDefinition(ctx context.Context, def FieldDefinition) error
	GetDefinition(ctx context.Context, tenantID, id string) (FieldDefinition, error)
	GetDefinitionByKey(ctx context.Context, tenantID, entityType, key string) (FieldDefinition, error)
	ListDefinitions(ctx context.Context, tenantID string, filter ListDefinitionsFilter) ([]FieldDefinition, error)

	UpsertValues(ctx context.Context, tenantID, entityType, entityID string, values []FieldValue, deleteKeys []string) error
	ReplaceValues(ctx context.Context, tenantID, entityType, entityID string, values []FieldValue) error
	GetEntityValues(ctx context.Context, tenantID, entityType, entityID string) ([]FieldValue, error)
	DeleteEntityValues(ctx context.Context, tenantID, entityType, entityID string) error
	CheckUniqueValue(ctx context.Context, tenantID, entityType, fieldKey, valueJSON, excludeEntityID string) (bool, error)
	FindEntityIDs(ctx context.Context, tenantID, entityType string, filter QueryFilter) ([]string, error)
}

// MemoryStore is a thread-safe in-memory implementation of Store.
type MemoryStore struct {
	mu     sync.RWMutex
	defs   map[string]map[string]FieldDefinition             // tenantID -> defID -> FieldDefinition
	values map[string]map[string]map[string]map[string]FieldValue // tenantID -> entityType -> entityID -> fieldKey -> FieldValue
}

// NewMemoryStore constructs an empty thread-safe MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		defs:   make(map[string]map[string]FieldDefinition),
		values: make(map[string]map[string]map[string]map[string]FieldValue),
	}
}

// CreateDefinition stores a new FieldDefinition within its tenant partition.
func (m *MemoryStore) CreateDefinition(_ context.Context, def FieldDefinition) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.defs[def.TenantID]
	if bucket == nil {
		bucket = make(map[string]FieldDefinition)
		m.defs[def.TenantID] = bucket
	}
	if _, exists := bucket[def.ID]; exists {
		return ErrAlreadyExists
	}
	for _, existing := range bucket {
		if existing.EntityType == def.EntityType && existing.Key == def.Key {
			return ErrAlreadyExists
		}
	}
	bucket[def.ID] = cloneDefinition(def)
	return nil
}

// UpdateDefinition updates an existing FieldDefinition within its tenant partition.
func (m *MemoryStore) UpdateDefinition(_ context.Context, def FieldDefinition) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.defs[def.TenantID]
	if bucket == nil {
		return ErrNotFound
	}
	if _, exists := bucket[def.ID]; !exists {
		return ErrNotFound
	}
	for _, existing := range bucket {
		if existing.ID != def.ID && existing.EntityType == def.EntityType && existing.Key == def.Key {
			return ErrAlreadyExists
		}
	}
	bucket[def.ID] = cloneDefinition(def)
	return nil
}

// GetDefinition retrieves a FieldDefinition by tenantID and definition ID.
func (m *MemoryStore) GetDefinition(_ context.Context, tenantID, id string) (FieldDefinition, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.defs[tenantID]
	if bucket == nil {
		return FieldDefinition{}, ErrNotFound
	}
	def, ok := bucket[id]
	if !ok {
		return FieldDefinition{}, ErrNotFound
	}
	return cloneDefinition(def), nil
}

// GetDefinitionByKey retrieves a FieldDefinition by (tenantID, entityType, key).
func (m *MemoryStore) GetDefinitionByKey(_ context.Context, tenantID, entityType, key string) (FieldDefinition, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.defs[tenantID]
	for _, def := range bucket {
		if def.EntityType == entityType && def.Key == key {
			return cloneDefinition(def), nil
		}
	}
	return FieldDefinition{}, ErrNotFound
}

// ListDefinitions returns definitions matching filter ordered by Position ascending, then Key ascending.
func (m *MemoryStore) ListDefinitions(_ context.Context, tenantID string, filter ListDefinitionsFilter) ([]FieldDefinition, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.defs[tenantID]
	if len(bucket) == 0 {
		return []FieldDefinition{}, nil
	}

	entityType := strings.TrimSpace(filter.EntityType)
	group := strings.TrimSpace(filter.Group)

	out := make([]FieldDefinition, 0, len(bucket))
	for _, def := range bucket {
		if entityType != "" && def.EntityType != entityType {
			continue
		}
		if group != "" && def.Group != group {
			continue
		}
		if !filter.IncludeArchived && def.ArchivedAt != nil {
			continue
		}
		if !filter.IncludeInactive && !def.Active {
			continue
		}
		if filter.InternalOnly != nil && def.InternalOnly != *filter.InternalOnly {
			continue
		}
		out = append(out, cloneDefinition(def))
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].EntityType != out[j].EntityType {
			return out[i].EntityType < out[j].EntityType
		}
		if out[i].Position != out[j].Position {
			return out[i].Position < out[j].Position
		}
		return out[i].Key < out[j].Key
	})
	return out, nil
}

func (m *MemoryStore) ensureEntityBucketLocked(tenantID, entityType, entityID string) map[string]FieldValue {
	byTenant := m.values[tenantID]
	if byTenant == nil {
		byTenant = make(map[string]map[string]map[string]FieldValue)
		m.values[tenantID] = byTenant
	}
	byType := byTenant[entityType]
	if byType == nil {
		byType = make(map[string]map[string]FieldValue)
		byTenant[entityType] = byType
	}
	byEntity := byType[entityID]
	if byEntity == nil {
		byEntity = make(map[string]FieldValue)
		byType[entityID] = byEntity
	}
	return byEntity
}

// UpsertValues writes or deletes a subset of field values for an entity atomically.
func (m *MemoryStore) UpsertValues(_ context.Context, tenantID, entityType, entityID string, values []FieldValue, deleteKeys []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.ensureEntityBucketLocked(tenantID, entityType, entityID)
	for _, k := range deleteKeys {
		delete(bucket, k)
	}
	for _, fv := range values {
		bucket[fv.FieldKey] = cloneFieldValue(fv)
	}
	if len(bucket) == 0 {
		delete(m.values[tenantID][entityType], entityID)
	}
	return nil
}

// ReplaceValues replaces all stored field values for an entity atomically.
func (m *MemoryStore) ReplaceValues(_ context.Context, tenantID, entityType, entityID string, values []FieldValue) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(values) == 0 {
		if m.values[tenantID] != nil && m.values[tenantID][entityType] != nil {
			delete(m.values[tenantID][entityType], entityID)
		}
		return nil
	}
	fresh := make(map[string]FieldValue, len(values))
	for _, fv := range values {
		fresh[fv.FieldKey] = cloneFieldValue(fv)
	}
	_ = m.ensureEntityBucketLocked(tenantID, entityType, entityID)
	m.values[tenantID][entityType][entityID] = fresh
	return nil
}

// GetEntityValues returns all stored FieldValues for (tenantID, entityType, entityID).
func (m *MemoryStore) GetEntityValues(_ context.Context, tenantID, entityType, entityID string) ([]FieldValue, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	byTenant := m.values[tenantID]
	if byTenant == nil {
		return []FieldValue{}, nil
	}
	byType := byTenant[entityType]
	if byType == nil {
		return []FieldValue{}, nil
	}
	byEntity := byType[entityID]
	if len(byEntity) == 0 {
		return []FieldValue{}, nil
	}

	out := make([]FieldValue, 0, len(byEntity))
	for _, fv := range byEntity {
		out = append(out, cloneFieldValue(fv))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].FieldKey < out[j].FieldKey
	})
	return out, nil
}

// DeleteEntityValues removes all stored FieldValues for an entity.
func (m *MemoryStore) DeleteEntityValues(_ context.Context, tenantID, entityType, entityID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.values[tenantID] == nil || m.values[tenantID][entityType] == nil {
		return nil
	}
	delete(m.values[tenantID][entityType], entityID)
	return nil
}

// CheckUniqueValue reports whether another entity already holds valueJSON for (tenantID, entityType, fieldKey).
func (m *MemoryStore) CheckUniqueValue(_ context.Context, tenantID, entityType, fieldKey, valueJSON, excludeEntityID string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	byTenant := m.values[tenantID]
	if byTenant == nil {
		return false, nil
	}
	byType := byTenant[entityType]
	for entID, fields := range byType {
		if excludeEntityID != "" && entID == excludeEntityID {
			continue
		}
		if fv, ok := fields[fieldKey]; ok && fv.ValueJSON == valueJSON {
			return true, nil
		}
	}
	return false, nil
}

// FindEntityIDs evaluates QueryFilter across entities with stored custom field values in (tenantID, entityType).
func (m *MemoryStore) FindEntityIDs(_ context.Context, tenantID, entityType string, filter QueryFilter) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	byTenant := m.values[tenantID]
	if byTenant == nil {
		return []string{}, nil
	}
	byType := byTenant[entityType]
	if len(byType) == 0 {
		return []string{}, nil
	}

	logic := normalizeLogic(filter.Logic)
	matched := make([]string, 0)

	for entID, fields := range byType {
		if len(fields) == 0 {
			continue
		}
		ok, err := evaluateClausesInMemory(fields, logic, filter.Clauses)
		if err != nil {
			return nil, err
		}
		if ok {
			matched = append(matched, entID)
		}
	}

	sort.Strings(matched)

	if filter.Offset > 0 {
		if filter.Offset >= len(matched) {
			return []string{}, nil
		}
		matched = matched[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(matched) {
		matched = matched[:filter.Limit]
	}
	return matched, nil
}

func normalizeLogic(logic FilterLogic) FilterLogic {
	if strings.EqualFold(string(logic), string(LogicOr)) {
		return LogicOr
	}
	return LogicAnd
}

func evaluateClausesInMemory(fields map[string]FieldValue, logic FilterLogic, clauses []FilterClause) (bool, error) {
	if len(clauses) == 0 {
		return true, nil
	}
	if logic == LogicOr {
		for _, c := range clauses {
			ok, err := matchClauseInMemory(fields, c)
			if err != nil {
				return false, err
			}
			if ok {
				return true, nil
			}
		}
		return false, nil
	}

	for _, c := range clauses {
		ok, err := matchClauseInMemory(fields, c)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
	}
	return true, nil
}

func matchClauseInMemory(fields map[string]FieldValue, clause FilterClause) (bool, error) {
	if !clause.Op.Valid() {
		return false, fmt.Errorf("%w: invalid filter operator %q", ErrValidation, clause.Op)
	}
	fv, exists := fields[clause.FieldKey]

	switch clause.Op {
	case OpIsNull:
		return !exists || fv.Value == nil, nil
	case OpNotNull:
		return exists && fv.Value != nil, nil
	}

	if !exists || fv.Value == nil {
		return false, nil
	}

	switch clause.Op {
	case OpEq:
		return compareEqual(fv, clause.Value), nil
	case OpNeq:
		return !compareEqual(fv, clause.Value), nil
	case OpGt, OpGte, OpLt, OpLte:
		cmp, ok := compareOrdered(fv, clause.Value)
		if !ok {
			return false, nil
		}
		switch clause.Op {
		case OpGt:
			return cmp > 0, nil
		case OpGte:
			return cmp >= 0, nil
		case OpLt:
			return cmp < 0, nil
		case OpLte:
			return cmp <= 0, nil
		}
	case OpContains:
		return matchContains(fv, clause.Value), nil
	case OpIn:
		return matchIn(fv, clause.Value), nil
	}
	return false, nil
}

func compareEqual(fv FieldValue, target any) bool {
	if target == nil {
		return fv.Value == nil
	}
	switch fv.FieldType {
	case FieldTypeInteger, FieldTypeMoneyCents:
		if fv.ValueInt == nil {
			return false
		}
		tv, err := coerceStrictInt64(target)
		return err == nil && *fv.ValueInt == tv
	case FieldTypeNumber:
		if fv.ValueNumber == nil {
			return false
		}
		tv, err := coerceFloat64(target)
		return err == nil && *fv.ValueNumber == tv
	case FieldTypeBoolean:
		if fv.ValueBool == nil {
			return false
		}
		tb, ok := target.(bool)
		return ok && *fv.ValueBool == tb
	case FieldTypeMultiSelect:
		if s, ok := target.(string); ok {
			if items, ok2 := fv.Value.([]string); ok2 {
				for _, item := range items {
					if item == s {
						return true
					}
				}
			}
			return false
		}
		return valuesEqual(fv.Value, target)
	default:
		if fv.ValueText != nil {
			if ts, ok := target.(string); ok {
				return *fv.ValueText == ts
			}
		}
		return valuesEqual(fv.Value, target)
	}
}

func compareOrdered(fv FieldValue, target any) (int, bool) {
	switch fv.FieldType {
	case FieldTypeInteger, FieldTypeMoneyCents:
		if fv.ValueInt == nil {
			return 0, false
		}
		tv, err := coerceStrictInt64(target)
		if err != nil {
			return 0, false
		}
		switch {
		case *fv.ValueInt < tv:
			return -1, true
		case *fv.ValueInt > tv:
			return 1, true
		default:
			return 0, true
		}
	case FieldTypeNumber:
		if fv.ValueNumber == nil {
			return 0, false
		}
		tv, err := coerceFloat64(target)
		if err != nil {
			return 0, false
		}
		switch {
		case *fv.ValueNumber < tv:
			return -1, true
		case *fv.ValueNumber > tv:
			return 1, true
		default:
			return 0, true
		}
	case FieldTypeDate, FieldTypeDateTime, FieldTypeText, FieldTypeTextarea, FieldTypeEmail, FieldTypeURL, FieldTypePhone, FieldTypeSelect, FieldTypeRelation:
		if fv.ValueText == nil {
			return 0, false
		}
		ts, ok := target.(string)
		if !ok {
			return 0, false
		}
		return strings.Compare(*fv.ValueText, ts), true
	default:
		return 0, false
	}
}

func matchContains(fv FieldValue, target any) bool {
	ts := fmt.Sprint(target)
	if ts == "" {
		return false
	}
	if fv.FieldType == FieldTypeMultiSelect {
		if items, ok := fv.Value.([]string); ok {
			for _, item := range items {
				if item == ts || strings.Contains(strings.ToLower(item), strings.ToLower(ts)) {
					return true
				}
			}
		}
		return false
	}
	if fv.ValueText != nil {
		return strings.Contains(strings.ToLower(*fv.ValueText), strings.ToLower(ts))
	}
	return strings.Contains(strings.ToLower(fv.ValueJSON), strings.ToLower(ts))
}

func matchIn(fv FieldValue, target any) bool {
	switch list := target.(type) {
	case []string:
		for _, item := range list {
			if compareEqual(fv, item) {
				return true
			}
		}
	case []int64:
		for _, item := range list {
			if compareEqual(fv, item) {
				return true
			}
		}
	case []int:
		for _, item := range list {
			if compareEqual(fv, item) {
				return true
			}
		}
	case []float64:
		for _, item := range list {
			if compareEqual(fv, item) {
				return true
			}
		}
	case []any:
		for _, item := range list {
			if compareEqual(fv, item) {
				return true
			}
		}
	}
	return false
}
