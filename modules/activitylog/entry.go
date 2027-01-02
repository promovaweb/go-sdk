// Package activitylog provides an immutable, multi-tenant audit trail with a
// fluent builder API that automatically captures identity.Actor and tenant
// context.
package activitylog

import (
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
)

// Entry represents a single immutable audit log record scoped to a tenant.
type Entry struct {
	ID          string             `json:"id"`
	TenantID    string             `json:"tenant_id"`
	LogName     string             `json:"log_name"`
	Event       string             `json:"event,omitempty"`
	Description string             `json:"description"`
	SubjectType string             `json:"subject_type,omitempty"`
	SubjectID   string             `json:"subject_id,omitempty"`
	CauserID    string             `json:"causer_id,omitempty"`
	CauserType  identity.ActorType `json:"causer_type,omitempty"`
	Properties  map[string]any     `json:"properties,omitempty"`
	Old         map[string]any     `json:"old,omitempty"`
	New         map[string]any     `json:"new,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
}

// Clone returns a deep copy of the entry so callers cannot mutate stored state.
func (e Entry) Clone() Entry {
	cloned := e
	cloned.Properties = cloneMap(e.Properties)
	cloned.Old = cloneMap(e.Old)
	cloned.New = cloneMap(e.New)
	return cloned
}

// Query defines optional filters and pagination for listing audit entries.
type Query struct {
	LogName     string
	Event       string
	SubjectType string
	SubjectID   string
	CauserID    string
	From        *time.Time
	To          *time.Time
	Limit       int
	Offset      int
}

func cloneMap(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = cloneValue(v)
	}
	return dst
}

func cloneSlice(src []any) []any {
	if src == nil {
		return nil
	}
	dst := make([]any, len(src))
	for i, v := range src {
		dst[i] = cloneValue(v)
	}
	return dst
}

func cloneValue(v any) any {
	switch typed := v.(type) {
	case map[string]any:
		return cloneMap(typed)
	case []any:
		return cloneSlice(typed)
	default:
		return v
	}
}
