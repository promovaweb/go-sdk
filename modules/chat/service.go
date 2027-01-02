package chat

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// Option configures a Service created with NewService.
type Option func(*Service)

// WithEventBus attaches a runtime/events.Bus for real-time SSE event publishing.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithContactSync registers a hook called during UpsertConversation to link or
// upsert participants in an external contacts store.
func WithContactSync(fn ContactSyncFunc) Option {
	return func(s *Service) {
		s.contactSync = fn
	}
}

// WithClock overrides the clock used to timestamp records and events.
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.clock = fn
		}
	}
}

// WithIDGenerator overrides the ID generator for inboxes, conversations, and messages.
func WithIDGenerator(fn func(prefix string) string) Option {
	return func(s *Service) {
		if fn != nil {
			s.idGen = fn
		}
	}
}

// WithAnalyzer attaches an AI Analyzer for sentiment analysis, summarization,
// and history compaction.
func WithAnalyzer(a Analyzer) Option {
	return func(s *Service) {
		s.analyzer = a
	}
}

// WithSLAPolicy configures the SLA policy evaluated by CheckSLAs.
func WithSLAPolicy(policy SLAPolicy) Option {
	return func(s *Service) {
		s.slaPolicy = policy
	}
}

// WithBusinessHours configures the operating schedule evaluated by IsWithinBusinessHours.
func WithBusinessHours(bh BusinessHours) Option {
	return func(s *Service) {
		s.businessHours = bh
	}
}

// Service coordinates multi-tenant omnichannel chat operations in fail-closed mode.
type Service struct {
	store       Store
	bus         *events.Bus
	contactSync ContactSyncFunc
	clock       func() time.Time
	idGen       func(prefix string) string
	seq         atomic.Uint64
	rrSeq       atomic.Uint64

	mu            sync.RWMutex
	providers     map[string]Provider
	analyzer      Analyzer
	slaPolicy     SLAPolicy
	businessHours BusinessHours
}

// NewService creates a new chat Service backed by store.
// If store is nil, an in-memory MemoryStore is created automatically.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store:     store,
		clock:     func() time.Time { return time.Now().UTC() },
		providers: make(map[string]Provider),
	}
	s.idGen = func(prefix string) string {
		return fmt.Sprintf("%s_%d", prefix, s.seq.Add(1))
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// RegisterProvider binds a channel Provider to an inboxID.
// Passing nil removes any previously registered provider for inboxID.
func (s *Service) RegisterProvider(inboxID string, p Provider) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p == nil {
		delete(s.providers, inboxID)
		return
	}
	s.providers[inboxID] = p
}

func (s *Service) getProvider(inboxID string) (Provider, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.providers[inboxID]
	return p, ok
}

// CreateInbox creates a new tenant-scoped channel inbox.
func (s *Service) CreateInbox(ctx context.Context, inbox Inbox) (Inbox, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Inbox{}, err
	}
	inbox.Name = strings.TrimSpace(inbox.Name)
	if inbox.Name == "" || !inbox.Channel.Valid() {
		return Inbox{}, ErrInvalidInput
	}
	now := s.clock()
	if inbox.ID == "" {
		inbox.ID = s.idGen("inb")
	}
	inbox.TenantID = tenantID
	if !inbox.Active {
		inbox.Active = true
	}
	inbox.CreatedAt = now
	inbox.UpdatedAt = now
	return s.store.CreateInbox(ctx, inbox)
}

// GetInbox retrieves an inbox by ID for the active tenant.
func (s *Service) GetInbox(ctx context.Context, id string) (Inbox, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Inbox{}, err
	}
	if strings.TrimSpace(id) == "" {
		return Inbox{}, ErrInvalidInput
	}
	return s.store.GetInbox(ctx, tenantID, id)
}

// ListInboxes lists all inboxes belonging to the active tenant.
func (s *Service) ListInboxes(ctx context.Context) ([]Inbox, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListInboxes(ctx, tenantID)
}

// UpsertConversation creates or updates a conversation for an inbox.
// It normalizes Participant.Phone and Participant.Handle and invokes the
// configured ContactSyncFunc when ContactID is not yet populated.
func (s *Service) UpsertConversation(ctx context.Context, conv Conversation) (Conversation, bool, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Conversation{}, false, err
	}
	if strings.TrimSpace(conv.InboxID) == "" || strings.TrimSpace(conv.ExternalID) == "" {
		return Conversation{}, false, ErrInvalidInput
	}

	inbox, err := s.store.GetInbox(ctx, tenantID, conv.InboxID)
	if err != nil {
		return Conversation{}, false, err
	}
	if conv.Channel == "" {
		conv.Channel = inbox.Channel
	} else if conv.Channel != inbox.Channel {
		return Conversation{}, false, ErrChannelMismatch
	}

	conv.Participant.Phone = NormalizePhone(conv.Participant.Phone)
	conv.Participant.Handle = NormalizeHandle(conv.Participant.Handle)
	if conv.Participant.ExternalID == "" {
		conv.Participant.ExternalID = conv.ExternalID
	}

	if conv.ContactID == "" && conv.Participant.ContactID != "" {
		conv.ContactID = conv.Participant.ContactID
	}
	if conv.ContactID == "" && s.contactSync != nil {
		cid, syncErr := s.contactSync(ctx, conv.Participant)
		if syncErr != nil {
			return Conversation{}, false, syncErr
		}
		conv.ContactID = cid
		conv.Participant.ContactID = cid
	}

	now := s.clock()
	if conv.ID == "" {
		conv.ID = s.idGen("cnv")
	}
	conv.TenantID = tenantID
	if conv.Status == "" {
		conv.Status = StatusOpen
	} else if !conv.Status.Valid() {
		return Conversation{}, false, ErrInvalidInput
	}
	conv.CreatedAt = now
	conv.UpdatedAt = now

	saved, created, err := s.store.UpsertConversation(ctx, conv)
	if err != nil {
		return Conversation{}, false, err
	}
	s.publish(ctx, EventConversationUpdated, saved)
	return saved, created, nil
}

// GetConversation retrieves a conversation by ID for the active tenant.
func (s *Service) GetConversation(ctx context.Context, id string) (Conversation, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Conversation{}, err
	}
	if strings.TrimSpace(id) == "" {
		return Conversation{}, ErrInvalidInput
	}
	return s.store.GetConversation(ctx, tenantID, id)
}

// ListConversations lists conversations matching filter for the active tenant.
func (s *Service) ListConversations(ctx context.Context, filter ConversationFilter) ([]Conversation, string, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, "", err
	}
	return s.store.ListConversations(ctx, tenantID, filter)
}

// ReceiveMessage ingests an inbound message idempotently by ExternalID.
// When newly stored, it increments UnreadCount, updates LastMessageAt and
// LastMessagePreview, and publishes chat.message.received on the event bus.
func (s *Service) ReceiveMessage(ctx context.Context, msg Message) (Message, bool, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Message{}, false, err
	}
	if strings.TrimSpace(msg.ConversationID) == "" {
		return Message{}, false, ErrInvalidInput
	}

	conv, err := s.store.GetConversation(ctx, tenantID, msg.ConversationID)
	if err != nil {
		return Message{}, false, err
	}

	now := s.clock()
	if msg.ID == "" {
		msg.ID = s.idGen("msg")
	}
	msg.TenantID = tenantID
	msg.InboxID = conv.InboxID
	msg.Channel = conv.Channel
	msg.Direction = DirectionInbound
	msg.Internal = false
	if msg.Kind == "" {
		msg.Kind = KindText
	} else if !msg.Kind.Valid() {
		return Message{}, false, ErrInvalidInput
	}
	if msg.Status == "" {
		msg.Status = MsgDelivered
	} else if !msg.Status.Valid() {
		return Message{}, false, ErrInvalidInput
	}
	if msg.SentAt.IsZero() {
		msg.SentAt = now
	}
	msg.CreatedAt = now

	saved, created, err := s.store.SaveMessage(ctx, msg)
	if err != nil {
		return Message{}, false, err
	}
	if !created {
		return saved, false, nil
	}

	sentAt := saved.SentAt
	conv.UnreadCount++
	conv.LastMessageAt = &sentAt
	conv.LastMessagePreview = messagePreview(saved)
	conv.UpdatedAt = now
	if conv.Status == StatusResolved {
		conv.Status = StatusOpen
	}
	updatedConv, err := s.store.UpdateConversation(ctx, conv)
	if err != nil {
		return saved, true, err
	}

	s.publish(ctx, EventMessageReceived, saved)
	s.publish(ctx, EventConversationUpdated, updatedConv)
	return saved, true, nil
}

// SendMessage dispatches an outbound message for a conversation.
// If a Provider is registered for the conversation's inbox, it calls SendMedia
// (when Media is non-nil) or SendText; otherwise the message is persisted with
// status MsgQueued. Publishes chat.message.sent on the event bus.
func (s *Service) SendMessage(ctx context.Context, msg Message) (Message, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Message{}, err
	}
	if strings.TrimSpace(msg.ConversationID) == "" {
		return Message{}, ErrInvalidInput
	}
	if strings.TrimSpace(msg.Body) == "" && msg.Media == nil {
		return Message{}, ErrInvalidInput
	}

	conv, err := s.store.GetConversation(ctx, tenantID, msg.ConversationID)
	if err != nil {
		return Message{}, err
	}
	inbox, err := s.store.GetInbox(ctx, tenantID, conv.InboxID)
	if err != nil {
		return Message{}, err
	}

	if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
		if msg.SenderID == "" {
			msg.SenderID = actor.ID
		}
		if msg.SenderName == "" {
			msg.SenderName = actor.Name
		}
	}

	now := s.clock()
	if msg.ID == "" {
		msg.ID = s.idGen("msg")
	}
	msg.TenantID = tenantID
	msg.InboxID = conv.InboxID
	msg.Channel = conv.Channel
	msg.Direction = DirectionOutbound
	msg.Internal = false
	if msg.Kind == "" {
		if msg.Media != nil {
			msg.Kind = KindDocument
		} else {
			msg.Kind = KindText
		}
	} else if !msg.Kind.Valid() {
		return Message{}, ErrInvalidInput
	}
	msg.Status = MsgQueued
	msg.SentAt = now
	msg.CreatedAt = now

	if provider, ok := s.getProvider(conv.InboxID); ok {
		if provider.Channel() != conv.Channel {
			return Message{}, ErrChannelMismatch
		}
		var res SendResult
		var sendErr error
		if msg.Media != nil {
			res, sendErr = provider.SendMedia(ctx, SendMediaRequest{
				InboxExternalID:        inbox.ExternalID,
				ConversationExternalID: conv.ExternalID,
				Kind:                   msg.Kind,
				Media:                  *msg.Media,
				ReplyToExternalID:      msg.ReplyToExternalID,
				Metadata:               msg.Metadata,
			})
		} else {
			res, sendErr = provider.SendText(ctx, SendTextRequest{
				InboxExternalID:        inbox.ExternalID,
				ConversationExternalID: conv.ExternalID,
				Body:                   msg.Body,
				ReplyToExternalID:      msg.ReplyToExternalID,
				Metadata:               msg.Metadata,
			})
		}
		if sendErr != nil {
			msg.Status = MsgFailed
			_, _, _ = s.store.SaveMessage(ctx, msg)
			return Message{}, sendErr
		}
		if res.ExternalID != "" {
			msg.ExternalID = res.ExternalID
		}
		if res.Status.Valid() {
			msg.Status = res.Status
		} else {
			msg.Status = MsgSent
		}
		if !res.SentAt.IsZero() {
			msg.SentAt = res.SentAt
		}
	}

	saved, _, err := s.store.SaveMessage(ctx, msg)
	if err != nil {
		return Message{}, err
	}

	sentAt := saved.SentAt
	if conv.FirstResponseAt == nil {
		fr := sentAt
		conv.FirstResponseAt = &fr
	}
	conv.LastMessageAt = &sentAt
	conv.LastMessagePreview = messagePreview(saved)
	conv.UpdatedAt = now
	updatedConv, err := s.store.UpdateConversation(ctx, conv)
	if err != nil {
		return saved, err
	}

	s.publish(ctx, EventMessageSent, saved)
	s.publish(ctx, EventConversationUpdated, updatedConv)
	return saved, nil
}

// UpdateMessageStatus updates a message's delivery status and publishes chat.message.status.
func (s *Service) UpdateMessageStatus(ctx context.Context, messageID string, status MessageStatus) (Message, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Message{}, err
	}
	if strings.TrimSpace(messageID) == "" || !status.Valid() {
		return Message{}, ErrInvalidInput
	}
	updated, err := s.store.UpdateMessageStatus(ctx, tenantID, messageID, status)
	if err != nil {
		return Message{}, err
	}
	s.publish(ctx, EventMessageStatus, MessageStatusEvent{
		TenantID:       tenantID,
		ConversationID: updated.ConversationID,
		MessageID:      updated.ID,
		ExternalID:     updated.ExternalID,
		Status:         updated.Status,
		Timestamp:      s.clock(),
	})
	return updated, nil
}

// AddInternalNote records a private agent note (KindNote, Internal: true) on a
// conversation without calling any external Provider.
func (s *Service) AddInternalNote(ctx context.Context, conversationID, body string) (Message, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Message{}, err
	}
	body = strings.TrimSpace(body)
	if strings.TrimSpace(conversationID) == "" || body == "" {
		return Message{}, ErrInvalidInput
	}

	conv, err := s.store.GetConversation(ctx, tenantID, conversationID)
	if err != nil {
		return Message{}, err
	}

	now := s.clock()
	msg := Message{
		ID:             s.idGen("msg"),
		TenantID:       tenantID,
		ConversationID: conv.ID,
		InboxID:        conv.InboxID,
		Channel:        conv.Channel,
		Direction:      DirectionOutbound,
		Kind:           KindNote,
		Status:         MsgSent,
		Body:           body,
		Internal:       true,
		SentAt:         now,
		CreatedAt:      now,
	}
	if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
		msg.SenderID = actor.ID
		msg.SenderName = actor.Name
	}

	saved, _, err := s.store.SaveMessage(ctx, msg)
	if err != nil {
		return Message{}, err
	}
	s.publish(ctx, EventMessageSent, saved)
	return saved, nil
}

// ListMessages lists messages for a conversation in chronological order.
func (s *Service) ListMessages(ctx context.Context, conversationID string, filter MessageFilter) ([]Message, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(conversationID) == "" {
		return nil, ErrInvalidInput
	}
	if _, err := s.store.GetConversation(ctx, tenantID, conversationID); err != nil {
		return nil, err
	}
	return s.store.ListMessages(ctx, tenantID, conversationID, filter)
}

// MarkRead resets UnreadCount to 0, notifies the registered Provider if present,
// and publishes chat.conversation.updated.
func (s *Service) MarkRead(ctx context.Context, conversationID, lastMessageExternalID string) (Conversation, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Conversation{}, err
	}
	if strings.TrimSpace(conversationID) == "" {
		return Conversation{}, ErrInvalidInput
	}

	conv, err := s.store.GetConversation(ctx, tenantID, conversationID)
	if err != nil {
		return Conversation{}, err
	}
	inbox, err := s.store.GetInbox(ctx, tenantID, conv.InboxID)
	if err != nil {
		return Conversation{}, err
	}

	if provider, ok := s.getProvider(conv.InboxID); ok {
		if err := provider.MarkRead(ctx, inbox.ExternalID, conv.ExternalID, lastMessageExternalID); err != nil {
			return Conversation{}, err
		}
	}

	conv.UnreadCount = 0
	conv.UpdatedAt = s.clock()
	updated, err := s.store.UpdateConversation(ctx, conv)
	if err != nil {
		return Conversation{}, err
	}
	s.publish(ctx, EventConversationUpdated, updated)
	return updated, nil
}

// Assign sets the AssigneeID of a conversation and publishes chat.conversation.updated.
func (s *Service) Assign(ctx context.Context, conversationID, assigneeID string) (Conversation, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Conversation{}, err
	}
	if strings.TrimSpace(conversationID) == "" {
		return Conversation{}, ErrInvalidInput
	}

	conv, err := s.store.GetConversation(ctx, tenantID, conversationID)
	if err != nil {
		return Conversation{}, err
	}
	conv.AssigneeID = strings.TrimSpace(assigneeID)
	conv.UpdatedAt = s.clock()
	updated, err := s.store.UpdateConversation(ctx, conv)
	if err != nil {
		return Conversation{}, err
	}
	s.publish(ctx, EventConversationUpdated, updated)
	return updated, nil
}

// UpdateStatus transitions a conversation's status and publishes chat.conversation.updated.
func (s *Service) UpdateStatus(ctx context.Context, conversationID string, status ConversationStatus) (Conversation, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Conversation{}, err
	}
	if strings.TrimSpace(conversationID) == "" || !status.Valid() {
		return Conversation{}, ErrInvalidInput
	}

	conv, err := s.store.GetConversation(ctx, tenantID, conversationID)
	if err != nil {
		return Conversation{}, err
	}
	conv.Status = status
	now := s.clock()
	if status == StatusResolved && conv.ResolvedAt == nil {
		resAt := now
		conv.ResolvedAt = &resAt
	}
	conv.UpdatedAt = now
	updated, err := s.store.UpdateConversation(ctx, conv)
	if err != nil {
		return Conversation{}, err
	}
	s.publish(ctx, EventConversationUpdated, updated)
	return updated, nil
}

// EmitPresence sends a presence indicator via the registered Provider (when
// present) and publishes chat.presence.changed on the event bus.
func (s *Service) EmitPresence(ctx context.Context, conversationID string, state PresenceState) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(conversationID) == "" || !state.Valid() {
		return ErrInvalidInput
	}

	conv, err := s.store.GetConversation(ctx, tenantID, conversationID)
	if err != nil {
		return err
	}
	inbox, err := s.store.GetInbox(ctx, tenantID, conv.InboxID)
	if err != nil {
		return err
	}

	if provider, ok := s.getProvider(conv.InboxID); ok {
		if err := provider.SendPresence(ctx, inbox.ExternalID, conv.ExternalID, state); err != nil {
			return err
		}
	}

	actorID := ""
	if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
		actorID = actor.ID
	}
	s.publish(ctx, EventPresenceChanged, PresenceEvent{
		TenantID:       tenantID,
		ConversationID: conv.ID,
		InboxID:        conv.InboxID,
		Channel:        conv.Channel,
		State:          state,
		ActorID:        actorID,
		Timestamp:      s.clock(),
	})
	return nil
}

func (s *Service) publish(ctx context.Context, topic string, payload any) {
	if s.bus == nil {
		return
	}
	_, _ = s.bus.Publish(ctx, topic, payload, events.WithEventType(topic))
}

func messagePreview(m Message) string {
	text := strings.TrimSpace(m.Body)
	if text == "" && m.Media != nil {
		if c := strings.TrimSpace(m.Media.Caption); c != "" {
			text = c
		} else if fn := strings.TrimSpace(m.Media.Filename); fn != "" {
			text = fn
		} else {
			text = "[" + string(m.Kind) + "]"
		}
	}
	const maxRunes = 120
	runes := []rune(text)
	if len(runes) > maxRunes {
		return string(runes[:maxRunes]) + "..."
	}
	return text
}
