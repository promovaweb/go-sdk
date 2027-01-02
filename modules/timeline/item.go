// Package timeline provides a multi-tenant chronological feed of events, notes,
// and interactions per entity (CRM, tickets, projects, records).
package timeline

import (
	"errors"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
)

var (
	// ErrNilStore indicates that no Store was provided to Service.
	ErrNilStore = errors.New("timeline: store is required")
	// ErrNotFound indicates that the requested timeline item does not exist.
	ErrNotFound = errors.New("timeline: item not found")
	// ErrDuplicateID indicates that an item with the same ID already exists for the tenant.
	ErrDuplicateID = errors.New("timeline: duplicate item id")
	// ErrEmptyID indicates that an item ID is required.
	ErrEmptyID = errors.New("timeline: item id is required")
	// ErrEmptySubject indicates that SubjectType and SubjectID are required.
	ErrEmptySubject = errors.New("timeline: subject type and id are required")
	// ErrEmptyKind indicates that Kind is required.
	ErrEmptyKind = errors.New("timeline: kind is required")
	// ErrEmptyTitle indicates that Title is required.
	ErrEmptyTitle = errors.New("timeline: title is required")
)

// Item represents a single chronological entry in an entity's timeline.
type Item struct {
	ID          string             `json:"id"`
	TenantID    string             `json:"tenant_id"`
	SubjectType string             `json:"subject_type"`
	SubjectID   string             `json:"subject_id"`
	Kind        string             `json:"kind"`
	Title       string             `json:"title"`
	Body        string             `json:"body,omitempty"`
	ActorID     string             `json:"actor_id,omitempty"`
	ActorType   identity.ActorType `json:"actor_type,omitempty"`
	Pinned      bool               `json:"pinned,omitempty"`
	Archived    bool               `json:"archived,omitempty"`
	Metadata    map[string]any     `json:"metadata,omitempty"`
	OccurredAt  time.Time          `json:"occurred_at"`
	CreatedAt   time.Time          `json:"created_at"`
}

// ListOptions configures filtering and ordering when listing timeline items.
type ListOptions struct {
	SubjectType     string
	SubjectID       string
	Kinds           []string
	IncludeArchived bool
	PinnedFirst     bool
	Before          *time.Time
	After           *time.Time
	Limit           int
}

// Clone returns a deep copy of the Item, defensively cloning Metadata.
func (i Item) Clone() Item {
	cloned := i
	cloned.Metadata = cloneMap(i.Metadata)
	return cloned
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

func cloneValue(v any) any {
	switch typed := v.(type) {
	case map[string]any:
		return cloneMap(typed)
	case []any:
		out := make([]any, len(typed))
		for idx, elem := range typed {
			out[idx] = cloneValue(elem)
		}
		return out
	case []string:
		out := make([]string, len(typed))
		copy(out, typed)
		return out
	default:
		return v
	}
}
