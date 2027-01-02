package notify

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"maps"
	"slices"
	"sync"
	"time"
)

// DeliveryResult records the delivery outcome for a single channel.
type DeliveryResult struct {
	Channel string    `json:"channel"`
	Sent    bool      `json:"sent"`
	Error   string    `json:"error,omitempty"`
	SentAt  time.Time `json:"sent_at,omitempty"`
}

// NotificationRecord represents a persisted notification for in-app inbox and audit history.
type NotificationRecord struct {
	ID          string                    `json:"id"`
	TenantID    string                    `json:"tenant_id,omitempty"`
	RecipientID string                    `json:"recipient_id,omitempty"`
	Category    string                    `json:"category,omitempty"`
	Title       string                    `json:"title,omitempty"`
	Body        string                    `json:"body"`
	Severity    Severity                  `json:"severity"`
	Channels    []string                  `json:"channels,omitempty"`
	Deliveries  map[string]DeliveryResult `json:"deliveries,omitempty"`
	Metadata    map[string]string         `json:"metadata,omitempty"`
	ReadAt      *time.Time                `json:"read_at,omitempty"`
	CreatedAt   time.Time                 `json:"created_at"`
}

// Clone returns a deep copy of the NotificationRecord.
func (r NotificationRecord) Clone() NotificationRecord {
	r.Channels = slices.Clone(r.Channels)
	r.Deliveries = maps.Clone(r.Deliveries)
	r.Metadata = maps.Clone(r.Metadata)
	if r.ReadAt != nil {
		t := *r.ReadAt
		r.ReadAt = &t
	}
	return r
}

// Filter defines query parameters for listing persisted notifications.
type Filter struct {
	TenantID    string
	RecipientID string
	Category    string
	Severity    Severity
	UnreadOnly  bool
	Limit       int
	Offset      int
}

// Store defines the persistence contract for in-app notifications.
type Store interface {
	Save(ctx context.Context, record NotificationRecord) error
	Get(ctx context.Context, tenantID, recipientID, id string) (NotificationRecord, error)
	List(ctx context.Context, filter Filter) ([]NotificationRecord, error)
	MarkRead(ctx context.Context, tenantID, recipientID, id string) error
	MarkAllRead(ctx context.Context, tenantID, recipientID string) error
	UnreadCount(ctx context.Context, tenantID, recipientID string) (int, error)
}

// MemoryStore is a thread-safe in-memory implementation of Store.
type MemoryStore struct {
	mu      sync.RWMutex
	records map[string]NotificationRecord
}

// NewMemoryStore creates a new empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		records: make(map[string]NotificationRecord),
	}
}

// Save stores or updates a NotificationRecord in memory.
func (s *MemoryStore) Save(ctx context.Context, record NotificationRecord) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}

	rec := record.Clone()
	if rec.ID == "" {
		rec.ID = generateRecordID()
	}
	if rec.Severity == "" {
		rec.Severity = SeverityInfo
	}
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now().UTC()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.records[rec.ID] = rec
	return nil
}

// Get retrieves a single NotificationRecord scoped to tenantID and recipientID.
func (s *MemoryStore) Get(ctx context.Context, tenantID, recipientID, id string) (NotificationRecord, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return NotificationRecord{}, err
		}
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	rec, ok := s.records[id]
	if !ok || rec.TenantID != tenantID || rec.RecipientID != recipientID {
		return NotificationRecord{}, ErrNotFound
	}
	return rec.Clone(), nil
}

// List returns persisted notifications matching the provided Filter, ordered by CreatedAt descending.
func (s *MemoryStore) List(ctx context.Context, filter Filter) ([]NotificationRecord, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	matched := make([]NotificationRecord, 0, len(s.records))
	for _, rec := range s.records {
		if filter.TenantID != "" && rec.TenantID != filter.TenantID {
			continue
		}
		if filter.RecipientID != "" && rec.RecipientID != filter.RecipientID {
			continue
		}
		if filter.Category != "" && rec.Category != filter.Category {
			continue
		}
		if filter.Severity != "" && rec.Severity != filter.Severity {
			continue
		}
		if filter.UnreadOnly && rec.ReadAt != nil {
			continue
		}
		matched = append(matched, rec.Clone())
	}

	slices.SortFunc(matched, func(a, b NotificationRecord) int {
		if !a.CreatedAt.Equal(b.CreatedAt) {
			if a.CreatedAt.After(b.CreatedAt) {
				return -1
			}
			return 1
		}
		return cmp.Compare(b.ID, a.ID)
	})

	if filter.Offset > 0 {
		if filter.Offset >= len(matched) {
			return []NotificationRecord{}, nil
		}
		matched = matched[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(matched) {
		matched = matched[:filter.Limit]
	}

	return matched, nil
}

// MarkRead marks a single notification as read for the given tenant and recipient.
func (s *MemoryStore) MarkRead(ctx context.Context, tenantID, recipientID, id string) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	rec, ok := s.records[id]
	if !ok || rec.TenantID != tenantID || rec.RecipientID != recipientID {
		return ErrNotFound
	}
	if rec.ReadAt == nil {
		now := time.Now().UTC()
		rec.ReadAt = &now
		s.records[id] = rec
	}
	return nil
}

// MarkAllRead marks all unread notifications for the given tenant and recipient as read.
func (s *MemoryStore) MarkAllRead(ctx context.Context, tenantID, recipientID string) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	for id, rec := range s.records {
		if rec.TenantID == tenantID && rec.RecipientID == recipientID && rec.ReadAt == nil {
			t := now
			rec.ReadAt = &t
			s.records[id] = rec
		}
	}
	return nil
}

// UnreadCount returns the number of unread notifications for the given tenant and recipient.
func (s *MemoryStore) UnreadCount(ctx context.Context, tenantID, recipientID string) (int, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	count := 0
	for _, rec := range s.records {
		if rec.TenantID == tenantID && rec.RecipientID == recipientID && rec.ReadAt == nil {
			count++
		}
	}
	return count, nil
}

func generateRecordID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "ntf_" + time.Now().UTC().Format("20060102150405.000000000")
	}
	return "ntf_" + hex.EncodeToString(b[:])
}
