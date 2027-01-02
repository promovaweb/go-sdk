package chat

import (
	"context"
	"sort"
	"strings"
	"sync"
)

// Store defines the persistence contract for multi-tenant chat state.
// Every method receives tenantID explicitly to enforce tenant isolation.
type Store interface {
	CreateInbox(ctx context.Context, inbox Inbox) (Inbox, error)
	GetInbox(ctx context.Context, tenantID, id string) (Inbox, error)
	GetInboxByExternalID(ctx context.Context, tenantID string, channel ChannelKind, externalID string) (Inbox, error)
	ListInboxes(ctx context.Context, tenantID string) ([]Inbox, error)

	UpsertConversation(ctx context.Context, conv Conversation) (Conversation, bool, error)
	GetConversation(ctx context.Context, tenantID, id string) (Conversation, error)
	GetConversationByExternalID(ctx context.Context, tenantID, inboxID, externalID string) (Conversation, error)
	UpdateConversation(ctx context.Context, conv Conversation) (Conversation, error)
	ListConversations(ctx context.Context, tenantID string, filter ConversationFilter) ([]Conversation, string, error)

	SaveMessage(ctx context.Context, msg Message) (Message, bool, error)
	GetMessage(ctx context.Context, tenantID, id string) (Message, error)
	GetMessageByExternalID(ctx context.Context, tenantID, conversationID, externalID string) (Message, error)
	UpdateMessageStatus(ctx context.Context, tenantID, id string, status MessageStatus) (Message, error)
	ListMessages(ctx context.Context, tenantID, conversationID string, filter MessageFilter) ([]Message, error)
}

type tenantBucket struct {
	inboxes      map[string]Inbox
	inboxByExt   map[string]string // channel + ":" + externalID -> inboxID
	convs        map[string]Conversation
	convByExt    map[string]string // inboxID + ":" + externalID -> convID
	msgs         map[string]Message
	msgOrder     map[string][]string // convID -> []msgID in insertion/chronological order
	msgByExt     map[string]string   // convID + ":" + externalID -> msgID
}

func newTenantBucket() *tenantBucket {
	return &tenantBucket{
		inboxes:    make(map[string]Inbox),
		inboxByExt: make(map[string]string),
		convs:      make(map[string]Conversation),
		convByExt:  make(map[string]string),
		msgs:       make(map[string]Message),
		msgOrder:   make(map[string][]string),
		msgByExt:   make(map[string]string),
	}
}

// MemoryStore is a thread-safe in-memory implementation of Store isolated by TenantID.
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantBucket
}

// NewMemoryStore creates a new empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tenants: make(map[string]*tenantBucket),
	}
}

func (s *MemoryStore) bucket(tenantID string) *tenantBucket {
	b := s.tenants[tenantID]
	if b == nil {
		b = newTenantBucket()
		s.tenants[tenantID] = b
	}
	return b
}

func inboxExtKey(channel ChannelKind, externalID string) string {
	return string(channel) + ":" + externalID
}

func convExtKey(inboxID, externalID string) string {
	return inboxID + ":" + externalID
}

func msgExtKey(convID, externalID string) string {
	return convID + ":" + externalID
}

// CreateInbox stores a new inbox, enforcing ExternalID uniqueness per tenant and channel.
func (s *MemoryStore) CreateInbox(_ context.Context, inbox Inbox) (Inbox, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	b := s.bucket(inbox.TenantID)
	if inbox.ExternalID != "" {
		key := inboxExtKey(inbox.Channel, inbox.ExternalID)
		if _, exists := b.inboxByExt[key]; exists {
			return Inbox{}, ErrDuplicateExternalID
		}
		b.inboxByExt[key] = inbox.ID
	}
	cp := inbox.Clone()
	b.inboxes[cp.ID] = cp
	return cp.Clone(), nil
}

// GetInbox retrieves an inbox by ID within tenantID.
func (s *MemoryStore) GetInbox(_ context.Context, tenantID, id string) (Inbox, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	b := s.tenants[tenantID]
	if b == nil {
		return Inbox{}, ErrNotFound
	}
	inbox, ok := b.inboxes[id]
	if !ok {
		return Inbox{}, ErrNotFound
	}
	return inbox.Clone(), nil
}

// GetInboxByExternalID retrieves an inbox by channel and external ID within tenantID.
func (s *MemoryStore) GetInboxByExternalID(_ context.Context, tenantID string, channel ChannelKind, externalID string) (Inbox, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	b := s.tenants[tenantID]
	if b == nil {
		return Inbox{}, ErrNotFound
	}
	id, ok := b.inboxByExt[inboxExtKey(channel, externalID)]
	if !ok {
		return Inbox{}, ErrNotFound
	}
	return b.inboxes[id].Clone(), nil
}

// ListInboxes returns all inboxes for tenantID sorted by CreatedAt ascending.
func (s *MemoryStore) ListInboxes(_ context.Context, tenantID string) ([]Inbox, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	b := s.tenants[tenantID]
	if b == nil {
		return nil, nil
	}
	out := make([]Inbox, 0, len(b.inboxes))
	for _, inbox := range b.inboxes {
		out = append(out, inbox.Clone())
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// UpsertConversation inserts or updates a conversation keyed by (InboxID, ExternalID).
// It returns the stored conversation and true if a new conversation was created.
func (s *MemoryStore) UpsertConversation(_ context.Context, conv Conversation) (Conversation, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	b := s.bucket(conv.TenantID)
	key := convExtKey(conv.InboxID, conv.ExternalID)
	if existingID, exists := b.convByExt[key]; exists {
		existing := b.convs[existingID].Clone()
		if conv.Participant.Name != "" {
			existing.Participant.Name = conv.Participant.Name
		}
		if conv.Participant.Phone != "" {
			existing.Participant.Phone = conv.Participant.Phone
		}
		if conv.Participant.Handle != "" {
			existing.Participant.Handle = conv.Participant.Handle
		}
		if conv.Participant.AvatarURL != "" {
			existing.Participant.AvatarURL = conv.Participant.AvatarURL
		}
		if conv.ContactID != "" {
			existing.ContactID = conv.ContactID
			existing.Participant.ContactID = conv.ContactID
		} else if conv.Participant.ContactID != "" {
			existing.ContactID = conv.Participant.ContactID
			existing.Participant.ContactID = conv.Participant.ContactID
		}
		if conv.AssigneeID != "" {
			existing.AssigneeID = conv.AssigneeID
		}
		if len(conv.Tags) > 0 {
			existing.Tags = append([]string(nil), conv.Tags...)
		}
		if len(conv.Metadata) > 0 {
			if existing.Metadata == nil {
				existing.Metadata = make(map[string]string, len(conv.Metadata))
			}
			for k, v := range conv.Metadata {
				existing.Metadata[k] = v
			}
		}
		existing.UpdatedAt = conv.UpdatedAt
		b.convs[existingID] = existing
		return existing.Clone(), false, nil
	}

	cp := conv.Clone()
	b.convs[cp.ID] = cp
	b.convByExt[key] = cp.ID
	return cp.Clone(), true, nil
}

// GetConversation retrieves a conversation by ID within tenantID.
func (s *MemoryStore) GetConversation(_ context.Context, tenantID, id string) (Conversation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	b := s.tenants[tenantID]
	if b == nil {
		return Conversation{}, ErrNotFound
	}
	conv, ok := b.convs[id]
	if !ok {
		return Conversation{}, ErrNotFound
	}
	return conv.Clone(), nil
}

// GetConversationByExternalID retrieves a conversation by inboxID and externalID.
func (s *MemoryStore) GetConversationByExternalID(_ context.Context, tenantID, inboxID, externalID string) (Conversation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	b := s.tenants[tenantID]
	if b == nil {
		return Conversation{}, ErrNotFound
	}
	id, ok := b.convByExt[convExtKey(inboxID, externalID)]
	if !ok {
		return Conversation{}, ErrNotFound
	}
	return b.convs[id].Clone(), nil
}

// UpdateConversation replaces an existing conversation within tenantID.
func (s *MemoryStore) UpdateConversation(_ context.Context, conv Conversation) (Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	b := s.tenants[conv.TenantID]
	if b == nil {
		return Conversation{}, ErrNotFound
	}
	if _, ok := b.convs[conv.ID]; !ok {
		return Conversation{}, ErrNotFound
	}
	cp := conv.Clone()
	b.convs[cp.ID] = cp
	return cp.Clone(), nil
}

// ListConversations filters, sorts (most recent activity first), and paginates conversations.
func (s *MemoryStore) ListConversations(_ context.Context, tenantID string, filter ConversationFilter) ([]Conversation, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	b := s.tenants[tenantID]
	if b == nil {
		return nil, "", nil
	}

	search := strings.ToLower(strings.TrimSpace(filter.Search))
	matched := make([]Conversation, 0, len(b.convs))
	for _, conv := range b.convs {
		if filter.InboxID != "" && conv.InboxID != filter.InboxID {
			continue
		}
		if filter.Channel != "" && conv.Channel != filter.Channel {
			continue
		}
		if filter.Status != "" && conv.Status != filter.Status {
			continue
		}
		if filter.AssigneeID != "" && conv.AssigneeID != filter.AssigneeID {
			continue
		}
		if filter.UnreadOnly && conv.UnreadCount <= 0 {
			continue
		}
		if search != "" && !matchesConversationSearch(conv, search) {
			continue
		}
		matched = append(matched, conv.Clone())
	}

	sort.Slice(matched, func(i, j int) bool {
		ti := matched[i].CreatedAt
		if matched[i].LastMessageAt != nil {
			ti = *matched[i].LastMessageAt
		}
		tj := matched[j].CreatedAt
		if matched[j].LastMessageAt != nil {
			tj = *matched[j].LastMessageAt
		}
		if !ti.Equal(tj) {
			return ti.After(tj)
		}
		return matched[i].ID < matched[j].ID
	})

	start := 0
	if filter.Cursor != "" {
		found := false
		for i, conv := range matched {
			if conv.ID == filter.Cursor {
				start = i + 1
				found = true
				break
			}
		}
		if !found {
			return nil, "", nil
		}
	}

	if start >= len(matched) {
		return nil, "", nil
	}
	matched = matched[start:]

	nextCursor := ""
	if filter.Limit > 0 && len(matched) > filter.Limit {
		matched = matched[:filter.Limit]
		nextCursor = matched[len(matched)-1].ID
	}

	return matched, nextCursor, nil
}

func matchesConversationSearch(c Conversation, q string) bool {
	return strings.Contains(strings.ToLower(c.Participant.Name), q) ||
		strings.Contains(strings.ToLower(c.Participant.Phone), q) ||
		strings.Contains(strings.ToLower(c.Participant.Handle), q) ||
		strings.Contains(strings.ToLower(c.Participant.ExternalID), q) ||
		strings.Contains(strings.ToLower(c.ExternalID), q) ||
		strings.Contains(strings.ToLower(c.LastMessagePreview), q)
}

// SaveMessage persists a message idempotently by (ConversationID, ExternalID).
// If ExternalID is non-empty and already stored, it returns the existing message and created=false.
func (s *MemoryStore) SaveMessage(_ context.Context, msg Message) (Message, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	b := s.bucket(msg.TenantID)
	if msg.ExternalID != "" {
		key := msgExtKey(msg.ConversationID, msg.ExternalID)
		if existingID, exists := b.msgByExt[key]; exists {
			return b.msgs[existingID].Clone(), false, nil
		}
		b.msgByExt[key] = msg.ID
	}
	cp := msg.Clone()
	b.msgs[cp.ID] = cp
	b.msgOrder[cp.ConversationID] = append(b.msgOrder[cp.ConversationID], cp.ID)
	return cp.Clone(), true, nil
}

// GetMessage retrieves a message by ID within tenantID.
func (s *MemoryStore) GetMessage(_ context.Context, tenantID, id string) (Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	b := s.tenants[tenantID]
	if b == nil {
		return Message{}, ErrNotFound
	}
	msg, ok := b.msgs[id]
	if !ok {
		return Message{}, ErrNotFound
	}
	return msg.Clone(), nil
}

// GetMessageByExternalID retrieves a message by conversationID and externalID.
func (s *MemoryStore) GetMessageByExternalID(_ context.Context, tenantID, conversationID, externalID string) (Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	b := s.tenants[tenantID]
	if b == nil {
		return Message{}, ErrNotFound
	}
	id, ok := b.msgByExt[msgExtKey(conversationID, externalID)]
	if !ok {
		return Message{}, ErrNotFound
	}
	return b.msgs[id].Clone(), nil
}

// UpdateMessageStatus updates the delivery status of a message within tenantID.
func (s *MemoryStore) UpdateMessageStatus(_ context.Context, tenantID, id string, status MessageStatus) (Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	b := s.tenants[tenantID]
	if b == nil {
		return Message{}, ErrNotFound
	}
	msg, ok := b.msgs[id]
	if !ok {
		return Message{}, ErrNotFound
	}
	msg.Status = status
	b.msgs[id] = msg
	return msg.Clone(), nil
}

// ListMessages returns messages in chronological order for conversationID,
// supporting cursor pagination via BeforeID and Limit.
func (s *MemoryStore) ListMessages(_ context.Context, tenantID, conversationID string, filter MessageFilter) ([]Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	b := s.tenants[tenantID]
	if b == nil {
		return nil, nil
	}
	ids := b.msgOrder[conversationID]
	if len(ids) == 0 {
		return nil, nil
	}

	end := len(ids)
	if filter.BeforeID != "" {
		found := false
		for i, id := range ids {
			if id == filter.BeforeID {
				end = i
				found = true
				break
			}
		}
		if !found {
			return nil, nil
		}
	}

	start := 0
	if filter.Limit > 0 && end-start > filter.Limit {
		start = end - filter.Limit
	}

	out := make([]Message, 0, end-start)
	for i := start; i < end; i++ {
		out = append(out, b.msgs[ids[i]].Clone())
	}
	return out, nil
}
