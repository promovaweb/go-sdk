package trash

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// DefaultRetention is the default retention window before a trashed item
// becomes eligible for permanent purge.
const DefaultRetention = 30 * 24 * time.Hour

// Domain event names emitted on runtime/events.
const (
	EventItemDeleted  = "trash.item.deleted"
	EventItemRestored = "trash.item.restored"
	EventItemPurged   = "trash.item.purged"
)

// Sentinel errors returned by Service and Store implementations.
var (
	ErrNotFound        = errors.New("trash: item not found")
	ErrAlreadyRestored = errors.New("trash: item already restored")
	ErrInvalidInput    = errors.New("trash: invalid input")
	ErrNilDB           = errors.New("trash: nil database handle")
)

// RestoreHandler restores a domain entity from its trash snapshot.
// Returning an error aborts the restore operation and keeps the item in trash.
type RestoreHandler func(ctx context.Context, item TrashItem) error

// PurgeHandler performs cleanup (such as removing blobs from storage) before
// a trash item is permanently removed from the store.
type PurgeHandler func(ctx context.Context, item TrashItem) error

// TrashItem represents a soft-deleted entity stored in the universal trash bin.
type TrashItem struct {
	ID          string            `json:"id"`
	TenantID    string            `json:"tenant_id"`
	EntityType  string            `json:"entity_type"`
	EntityID    string            `json:"entity_id"`
	DisplayName string            `json:"display_name"`
	PayloadJSON json.RawMessage   `json:"payload_json,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	DeletedBy   string            `json:"deleted_by"`
	Reason      string            `json:"reason,omitempty"`
	DeletedAt   time.Time         `json:"deleted_at"`
	PurgeAfter  time.Time         `json:"purge_after"`
	RestoredAt  *time.Time        `json:"restored_at,omitempty"`
	RestoredBy  string            `json:"restored_by,omitempty"`
}

// IsRestored reports whether the item has already been restored.
func (i TrashItem) IsRestored() bool {
	return i.RestoredAt != nil
}

// IsExpired reports whether the item's retention period has elapsed at now.
func (i TrashItem) IsExpired(now time.Time) bool {
	return !i.IsRestored() && !i.PurgeAfter.IsZero() && !i.PurgeAfter.After(now)
}

// MoveInput defines the parameters required to move an entity to the trash bin.
type MoveInput struct {
	ID          string            `json:"id,omitempty"`
	EntityType  string            `json:"entity_type"`
	EntityID    string            `json:"entity_id"`
	DisplayName string            `json:"display_name"`
	PayloadJSON json.RawMessage   `json:"payload_json,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	DeletedBy   string            `json:"deleted_by,omitempty"`
	Reason      string            `json:"reason,omitempty"`
	Retention   time.Duration     `json:"retention,omitempty"`
}

// ListFilter configures listing and pagination of trash items within a tenant.
type ListFilter struct {
	EntityType      string `json:"entity_type,omitempty"`
	DeletedBy       string `json:"deleted_by,omitempty"`
	Query           string `json:"query,omitempty"`
	IncludeRestored bool   `json:"include_restored,omitempty"`
	Limit           int    `json:"limit,omitempty"`
	Offset          int    `json:"offset,omitempty"`
}

// cloneMetadata returns a shallow copy of the metadata map.
func cloneMetadata(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// cloneItem returns a deep copy of a TrashItem safe for concurrent callers.
func cloneItem(src TrashItem) TrashItem {
	dst := src
	if len(src.PayloadJSON) > 0 {
		dst.PayloadJSON = make(json.RawMessage, len(src.PayloadJSON))
		copy(dst.PayloadJSON, src.PayloadJSON)
	}
	dst.Metadata = cloneMetadata(src.Metadata)
	if src.RestoredAt != nil {
		t := *src.RestoredAt
		dst.RestoredAt = &t
	}
	return dst
}
