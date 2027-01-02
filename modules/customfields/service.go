package customfields

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// Option configures a Service.
type Option func(*Service)

// WithEventBus attaches a runtime/events bus for publishing definition and value lifecycle events.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithClock overrides the clock used for CreatedAt, UpdatedAt, and ArchivedAt timestamps.
func WithClock(clock func() time.Time) Option {
	return func(s *Service) {
		if clock != nil {
			s.clock = clock
		}
	}
}

// Service manages polymorphic custom field definitions, strict value validation,
// uniqueness enforcement, public vs internal value projection, compound entity
// queries, and JSON Schema Draft 2020-12 export with fail-closed multi-tenant isolation.
type Service struct {
	store   Store
	bus     *events.Bus
	clock   func() time.Time
	writeMu sync.Mutex
}

// NewService constructs a Service backed by store (defaults to NewMemoryStore if nil).
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store: store,
		clock: time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// CreateDefinition validates and creates a new FieldDefinition in the current tenant.
func (s *Service) CreateDefinition(ctx context.Context, input CreateDefinitionInput) (FieldDefinition, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return FieldDefinition{}, err
	}

	active := true
	if input.Active != nil {
		active = *input.Active
	}
	id := strings.TrimSpace(input.ID)
	if id == "" {
		id = newID("cfd_")
	}
	now := s.clock().UTC()

	def := FieldDefinition{
		ID:           id,
		TenantID:     tenantID,
		EntityType:   strings.ToLower(strings.TrimSpace(input.EntityType)),
		Key:          strings.ToLower(strings.TrimSpace(input.Key)),
		Label:        strings.TrimSpace(input.Label),
		Description:  strings.TrimSpace(input.Description),
		Group:        strings.TrimSpace(input.Group),
		Position:     input.Position,
		Type:         input.Type,
		Validation:   cloneValidationRules(input.Validation),
		DefaultValue: cloneValueAny(input.DefaultValue),
		Searchable:   input.Searchable,
		ReadOnly:     input.ReadOnly,
		InternalOnly: input.InternalOnly,
		Active:       active,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := validateDefinitionRules(def); err != nil {
		return FieldDefinition{}, err
	}

	if def.DefaultValue != nil {
		norm, err := normalizeAndValidateValue(def, def.DefaultValue)
		if err != nil {
			return FieldDefinition{}, err
		}
		def.DefaultValue = norm.Value
	}

	if err := s.store.CreateDefinition(ctx, def); err != nil {
		return FieldDefinition{}, err
	}

	s.emit(ctx, EventDefinitionCreated, map[string]any{
		"tenant_id":   tenantID,
		"id":          def.ID,
		"entity_type": def.EntityType,
		"key":         def.Key,
		"type":        def.Type,
	})
	return cloneDefinition(def), nil
}

// UpdateDefinition updates mutable attributes of an existing FieldDefinition.
func (s *Service) UpdateDefinition(ctx context.Context, id string, input UpdateDefinitionInput) (FieldDefinition, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return FieldDefinition{}, err
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return FieldDefinition{}, fmt.Errorf("%w: definition id is required", ErrValidation)
	}

	def, err := s.store.GetDefinition(ctx, tenantID, id)
	if err != nil {
		return FieldDefinition{}, err
	}

	if input.Label != nil {
		def.Label = strings.TrimSpace(*input.Label)
	}
	if input.Description != nil {
		def.Description = strings.TrimSpace(*input.Description)
	}
	if input.Group != nil {
		def.Group = strings.TrimSpace(*input.Group)
	}
	if input.Position != nil {
		def.Position = *input.Position
	}
	if input.Validation != nil {
		def.Validation = cloneValidationRules(*input.Validation)
	}
	if input.UpdateDefaultValue || input.DefaultValue != nil {
		def.DefaultValue = cloneValueAny(input.DefaultValue)
	}
	if input.Searchable != nil {
		def.Searchable = *input.Searchable
	}
	if input.ReadOnly != nil {
		def.ReadOnly = *input.ReadOnly
	}
	if input.InternalOnly != nil {
		def.InternalOnly = *input.InternalOnly
	}
	if input.Active != nil {
		def.Active = *input.Active
	}

	if err := validateDefinitionRules(def); err != nil {
		return FieldDefinition{}, err
	}
	if def.DefaultValue != nil {
		norm, err := normalizeAndValidateValue(def, def.DefaultValue)
		if err != nil {
			return FieldDefinition{}, err
		}
		def.DefaultValue = norm.Value
	}

	def.UpdatedAt = s.clock().UTC()
	if err := s.store.UpdateDefinition(ctx, def); err != nil {
		return FieldDefinition{}, err
	}

	s.emit(ctx, EventDefinitionUpdated, map[string]any{
		"tenant_id":   tenantID,
		"id":          def.ID,
		"entity_type": def.EntityType,
		"key":         def.Key,
	})
	return cloneDefinition(def), nil
}

// ArchiveDefinition soft-archives a FieldDefinition, deactivating it from active validation and schema export.
func (s *Service) ArchiveDefinition(ctx context.Context, id string) (FieldDefinition, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return FieldDefinition{}, err
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return FieldDefinition{}, fmt.Errorf("%w: definition id is required", ErrValidation)
	}

	def, err := s.store.GetDefinition(ctx, tenantID, id)
	if err != nil {
		return FieldDefinition{}, err
	}

	now := s.clock().UTC()
	def.Active = false
	def.ArchivedAt = &now
	def.UpdatedAt = now

	if err := s.store.UpdateDefinition(ctx, def); err != nil {
		return FieldDefinition{}, err
	}

	s.emit(ctx, EventDefinitionArchived, map[string]any{
		"tenant_id":   tenantID,
		"id":          def.ID,
		"entity_type": def.EntityType,
		"key":         def.Key,
		"archived_at": now,
	})
	return cloneDefinition(def), nil
}

// GetDefinition retrieves a single FieldDefinition by ID in the current tenant.
func (s *Service) GetDefinition(ctx context.Context, id string) (FieldDefinition, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return FieldDefinition{}, err
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return FieldDefinition{}, fmt.Errorf("%w: definition id is required", ErrValidation)
	}
	return s.store.GetDefinition(ctx, tenantID, id)
}

// ListDefinitions lists FieldDefinitions in the current tenant according to filter.
func (s *Service) ListDefinitions(ctx context.Context, filter ListDefinitionsFilter) ([]FieldDefinition, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	filter.EntityType = strings.ToLower(strings.TrimSpace(filter.EntityType))
	return s.store.ListDefinitions(ctx, tenantID, filter)
}

// SetValues validates and replaces the full set of custom field values for an entity against all active definitions.
// Default values are automatically applied for omitted fields when configured,Required constraints are checked across all active definitions,
// ReadOnly fields reject changes once initialized (or reject initial writes unless matching DefaultValue),
// and Unique constraints are enforced within (tenant_id, entity_type, field_key).
func (s *Service) SetValues(ctx context.Context, entityType, entityID string, values map[string]any) (map[string]any, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	entityType = strings.ToLower(strings.TrimSpace(entityType))
	entityID = strings.TrimSpace(entityID)
	if err := ValidateEntityType(entityType); err != nil {
		return nil, err
	}
	if entityID == "" {
		return nil, fmt.Errorf("%w: entity_id is required", ErrValidation)
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	defs, defByKey, err := s.loadActiveDefinitions(ctx, tenantID, entityType)
	if err != nil {
		return nil, err
	}

	for key := range values {
		if _, ok := defByKey[key]; !ok {
			return nil, fmt.Errorf("%w: unknown or inactive custom field %q for entity_type %q", ErrValidation, key, entityType)
		}
	}

	existingList, err := s.store.GetEntityValues(ctx, tenantID, entityType, entityID)
	if err != nil {
		return nil, err
	}
	existingByKey := make(map[string]FieldValue, len(existingList))
	for _, fv := range existingList {
		existingByKey[fv.FieldKey] = fv
	}

	actorID := resolveActorID(ctx)
	now := s.clock().UTC()

	toStore := make([]FieldValue, 0, len(defs))
	result := make(map[string]any, len(defs))

	for _, def := range defs {
		raw, provided := values[def.Key]
		prev, hadPrev := existingByKey[def.Key]

		if def.ReadOnly {
			if provided {
				if hadPrev {
					norm, err := normalizeAndValidateValue(def, raw)
					if err != nil || norm.ValueJSON != prev.ValueJSON {
						return nil, fmt.Errorf("%w: cannot modify read-only field %q", ErrReadOnly, def.Key)
					}
				} else if def.DefaultValue != nil {
					if !valuesEqual(raw, def.DefaultValue) {
						return nil, fmt.Errorf("%w: cannot set read-only field %q", ErrReadOnly, def.Key)
					}
				} else if !isEmptyValue(raw) {
					return nil, fmt.Errorf("%w: cannot set read-only field %q", ErrReadOnly, def.Key)
				}
			}
			if hadPrev {
				toStore = append(toStore, prev)
				result[def.Key] = cloneValueAny(prev.Value)
				continue
			}
		}

		if !provided || raw == nil {
			if !provided && def.DefaultValue != nil {
				raw = def.DefaultValue
			} else {
				if def.Validation.Required {
					return nil, fmt.Errorf("%w: required field %q is missing", ErrValidation, def.Key)
				}
				continue
			}
		}

		if def.Validation.Required && isEmptyValue(raw) {
			return nil, fmt.Errorf("%w: required field %q cannot be empty", ErrValidation, def.Key)
		}
		if !def.Validation.Required && isEmptyValue(raw) && raw == "" && def.Type != FieldTypeText && def.Type != FieldTypeTextarea {
			continue
		}

		norm, err := normalizeAndValidateValue(def, raw)
		if err != nil {
			return nil, err
		}

		if def.Validation.Unique {
			conflict, err := s.store.CheckUniqueValue(ctx, tenantID, entityType, def.Key, norm.ValueJSON, entityID)
			if err != nil {
				return nil, err
			}
			if conflict {
				return nil, fmt.Errorf("%w: value for field %q already exists in %s", ErrUniqueViolation, def.Key, entityType)
			}
		}

		fv := FieldValue{
			TenantID:    tenantID,
			EntityType:  entityType,
			EntityID:    entityID,
			FieldKey:    def.Key,
			FieldType:   def.Type,
			Value:       norm.Value,
			ValueText:   norm.ValueText,
			ValueNumber: norm.ValueNumber,
			ValueInt:    norm.ValueInt,
			ValueBool:   norm.ValueBool,
			ValueJSON:   norm.ValueJSON,
			UpdatedBy:   actorID,
			UpdatedAt:   now,
		}
		toStore = append(toStore, fv)
		result[def.Key] = cloneValueAny(norm.Value)
	}

	if err := s.store.ReplaceValues(ctx, tenantID, entityType, entityID, toStore); err != nil {
		return nil, err
	}

	s.emit(ctx, EventValuesUpdated, map[string]any{
		"tenant_id":   tenantID,
		"entity_type": entityType,
		"entity_id":   entityID,
		"mode":        "set",
		"updated_by":  actorID,
	})
	return result, nil
}

// PatchValues partially updates custom field values for an entity, preserving untouched keys.
// Passing nil for a non-required key clears its stored value; passing nil for a Required key returns ErrValidation.
func (s *Service) PatchValues(ctx context.Context, entityType, entityID string, patch map[string]any) (map[string]any, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	entityType = strings.ToLower(strings.TrimSpace(entityType))
	entityID = strings.TrimSpace(entityID)
	if err := ValidateEntityType(entityType); err != nil {
		return nil, err
	}
	if entityID == "" {
		return nil, fmt.Errorf("%w: entity_id is required", ErrValidation)
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	_, defByKey, err := s.loadActiveDefinitions(ctx, tenantID, entityType)
	if err != nil {
		return nil, err
	}

	existingList, err := s.store.GetEntityValues(ctx, tenantID, entityType, entityID)
	if err != nil {
		return nil, err
	}
	existingByKey := make(map[string]FieldValue, len(existingList))
	for _, fv := range existingList {
		existingByKey[fv.FieldKey] = fv
	}

	actorID := resolveActorID(ctx)
	now := s.clock().UTC()

	upserts := make([]FieldValue, 0, len(patch))
	deleteKeys := make([]string, 0)

	for key, raw := range patch {
		def, ok := defByKey[key]
		if !ok {
			return nil, fmt.Errorf("%w: unknown or inactive custom field %q for entity_type %q", ErrValidation, key, entityType)
		}
		if def.ReadOnly {
			prev, hadPrev := existingByKey[key]
			if !hadPrev || raw == nil {
				return nil, fmt.Errorf("%w: cannot modify read-only field %q", ErrReadOnly, key)
			}
			norm, err := normalizeAndValidateValue(def, raw)
			if err != nil || norm.ValueJSON != prev.ValueJSON {
				return nil, fmt.Errorf("%w: cannot modify read-only field %q", ErrReadOnly, key)
			}
			continue
		}

		if raw == nil {
			if def.Validation.Required {
				return nil, fmt.Errorf("%w: cannot clear required field %q", ErrValidation, key)
			}
			deleteKeys = append(deleteKeys, key)
			delete(existingByKey, key)
			continue
		}

		if def.Validation.Required && isEmptyValue(raw) {
			return nil, fmt.Errorf("%w: required field %q cannot be empty", ErrValidation, key)
		}

		norm, err := normalizeAndValidateValue(def, raw)
		if err != nil {
			return nil, err
		}

		if def.Validation.Unique {
			conflict, err := s.store.CheckUniqueValue(ctx, tenantID, entityType, key, norm.ValueJSON, entityID)
			if err != nil {
				return nil, err
			}
			if conflict {
				return nil, fmt.Errorf("%w: value for field %q already exists in %s", ErrUniqueViolation, key, entityType)
			}
		}

		fv := FieldValue{
			TenantID:    tenantID,
			EntityType:  entityType,
			EntityID:    entityID,
			FieldKey:    key,
			FieldType:   def.Type,
			Value:       norm.Value,
			ValueText:   norm.ValueText,
			ValueNumber: norm.ValueNumber,
			ValueInt:    norm.ValueInt,
			ValueBool:   norm.ValueBool,
			ValueJSON:   norm.ValueJSON,
			UpdatedBy:   actorID,
			UpdatedAt:   now,
		}
		upserts = append(upserts, fv)
		existingByKey[key] = fv
	}

	if len(upserts) > 0 || len(deleteKeys) > 0 {
		if err := s.store.UpsertValues(ctx, tenantID, entityType, entityID, upserts, deleteKeys); err != nil {
			return nil, err
		}
		s.emit(ctx, EventValuesUpdated, map[string]any{
			"tenant_id":   tenantID,
			"entity_type": entityType,
			"entity_id":   entityID,
			"mode":        "patch",
			"updated_by":  actorID,
		})
	}

	result := make(map[string]any, len(existingByKey))
	for key, fv := range existingByKey {
		if _, active := defByKey[key]; active {
			result[key] = cloneValueAny(fv.Value)
		}
	}
	return result, nil
}

// GetValues returns all active custom field values (including InternalOnly fields) for an entity.
func (s *Service) GetValues(ctx context.Context, entityType, entityID string) (map[string]any, error) {
	return s.getValuesProjected(ctx, entityType, entityID, false)
}

// GetPublicValues returns active custom field values for an entity while omitting fields marked InternalOnly.
func (s *Service) GetPublicValues(ctx context.Context, entityType, entityID string) (map[string]any, error) {
	return s.getValuesProjected(ctx, entityType, entityID, true)
}

func (s *Service) getValuesProjected(ctx context.Context, entityType, entityID string, publicOnly bool) (map[string]any, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	entityType = strings.ToLower(strings.TrimSpace(entityType))
	entityID = strings.TrimSpace(entityID)
	if err := ValidateEntityType(entityType); err != nil {
		return nil, err
	}
	if entityID == "" {
		return nil, fmt.Errorf("%w: entity_id is required", ErrValidation)
	}

	_, defByKey, err := s.loadActiveDefinitions(ctx, tenantID, entityType)
	if err != nil {
		return nil, err
	}

	stored, err := s.store.GetEntityValues(ctx, tenantID, entityType, entityID)
	if err != nil {
		return nil, err
	}

	out := make(map[string]any, len(stored))
	for _, fv := range stored {
		def, ok := defByKey[fv.FieldKey]
		if !ok {
			continue
		}
		if publicOnly && def.InternalOnly {
			continue
		}
		out[fv.FieldKey] = cloneValueAny(fv.Value)
	}
	return out, nil
}

// DeleteByEntity deletes all custom field values associated with (entityType, entityID) in the current tenant.
func (s *Service) DeleteByEntity(ctx context.Context, entityType, entityID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	entityType = strings.ToLower(strings.TrimSpace(entityType))
	entityID = strings.TrimSpace(entityID)
	if err := ValidateEntityType(entityType); err != nil {
		return err
	}
	if entityID == "" {
		return fmt.Errorf("%w: entity_id is required", ErrValidation)
	}

	if err := s.store.DeleteEntityValues(ctx, tenantID, entityType, entityID); err != nil {
		return err
	}

	s.emit(ctx, EventValuesDeleted, map[string]any{
		"tenant_id":   tenantID,
		"entity_type": entityType,
		"entity_id":   entityID,
		"deleted_by":  resolveActorID(ctx),
	})
	return nil
}

// FindEntityIDs queries entity IDs of entityType matching compound AND/OR clauses over custom field values.
func (s *Service) FindEntityIDs(ctx context.Context, entityType string, filter QueryFilter) ([]string, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	entityType = strings.ToLower(strings.TrimSpace(entityType))
	if err := ValidateEntityType(entityType); err != nil {
		return nil, err
	}
	for i := range filter.Clauses {
		filter.Clauses[i].FieldKey = strings.ToLower(strings.TrimSpace(filter.Clauses[i].FieldKey))
		if filter.Clauses[i].FieldKey == "" {
			return nil, fmt.Errorf("%w: clause field_key is required", ErrValidation)
		}
		if !filter.Clauses[i].Op.Valid() {
			return nil, fmt.Errorf("%w: invalid filter operator %q", ErrValidation, filter.Clauses[i].Op)
		}
	}
	return s.store.FindEntityIDs(ctx, tenantID, entityType, filter)
}

// ExportJSONSchema generates a JSON Schema Draft 2020-12 object for all active definitions of entityType
// within the current tenant, ready for front-end form validation and ai/agents tool schemas.
func (s *Service) ExportJSONSchema(ctx context.Context, entityType string) (map[string]any, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	entityType = strings.ToLower(strings.TrimSpace(entityType))
	if err := ValidateEntityType(entityType); err != nil {
		return nil, err
	}
	defs, _, err := s.loadActiveDefinitions(ctx, tenantID, entityType)
	if err != nil {
		return nil, err
	}
	return buildJSONSchema(entityType, defs, false), nil
}

// ExportPublicJSONSchema generates a JSON Schema Draft 2020-12 object omitting InternalOnly fields.
func (s *Service) ExportPublicJSONSchema(ctx context.Context, entityType string) (map[string]any, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	entityType = strings.ToLower(strings.TrimSpace(entityType))
	if err := ValidateEntityType(entityType); err != nil {
		return nil, err
	}
	defs, _, err := s.loadActiveDefinitions(ctx, tenantID, entityType)
	if err != nil {
		return nil, err
	}
	return buildJSONSchema(entityType, defs, true), nil
}

func (s *Service) loadActiveDefinitions(ctx context.Context, tenantID, entityType string) ([]FieldDefinition, map[string]FieldDefinition, error) {
	defs, err := s.store.ListDefinitions(ctx, tenantID, ListDefinitionsFilter{
		EntityType:      entityType,
		IncludeInactive: false,
		IncludeArchived: false,
	})
	if err != nil {
		return nil, nil, err
	}
	byKey := make(map[string]FieldDefinition, len(defs))
	for _, d := range defs {
		byKey[d.Key] = d
	}
	return defs, byKey, nil
}

func (s *Service) emit(ctx context.Context, topic string, payload map[string]any) {
	if s.bus == nil {
		return
	}
	if actor, ok := identity.FromContext(ctx); ok && actor.ID != "" {
		if _, exists := payload["actor_id"]; !exists {
			payload["actor_id"] = actor.ID
		}
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	_, _ = s.bus.Publish(ctx, topic, json.RawMessage(raw), events.WithEventType(topic))
}

func resolveActorID(ctx context.Context) string {
	if actor, ok := identity.FromContext(ctx); ok && strings.TrimSpace(actor.ID) != "" {
		return actor.ID
	}
	return "system"
}

func newID(prefix string) string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s%d", prefix, time.Now().UnixNano())
	}
	return prefix + hex.EncodeToString(b[:])
}
