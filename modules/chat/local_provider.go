package chat

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// LocalProvider implements Provider for 100% standalone web/in-app chat
// without any external messaging gateway.
type LocalProvider struct {
	name    string
	channel ChannelKind
	clock   func() time.Time
	seq     atomic.Uint64

	mu           sync.RWMutex
	sent         []SendTextRequest
	sentMedia    []SendMediaRequest
	readReceipts []LocalReadReceipt
	presences    []LocalPresenceRecord
}

// LocalReadReceipt records a MarkRead call handled by LocalProvider.
type LocalReadReceipt struct {
	InboxExternalID        string
	ConversationExternalID string
	MessageExternalID      string
	Timestamp              time.Time
}

// LocalPresenceRecord records a SendPresence call handled by LocalProvider.
type LocalPresenceRecord struct {
	InboxExternalID        string
	ConversationExternalID string
	State                  PresenceState
	Timestamp              time.Time
}

// LocalProviderOption configures a LocalProvider.
type LocalProviderOption func(*LocalProvider)

// WithLocalChannel overrides the channel reported by LocalProvider (default: ChannelWeb).
func WithLocalChannel(ch ChannelKind) LocalProviderOption {
	return func(p *LocalProvider) {
		if ch.Valid() {
			p.channel = ch
		}
	}
}

// WithLocalName overrides the name reported by LocalProvider (default: "local").
func WithLocalName(name string) LocalProviderOption {
	return func(p *LocalProvider) {
		if name != "" {
			p.name = name
		}
	}
}

// WithLocalClock overrides the clock used by LocalProvider.
func WithLocalClock(fn func() time.Time) LocalProviderOption {
	return func(p *LocalProvider) {
		if fn != nil {
			p.clock = fn
		}
	}
}

// NewLocalProvider creates a standalone in-app/web Provider.
func NewLocalProvider(opts ...LocalProviderOption) *LocalProvider {
	p := &LocalProvider{
		name:    "local",
		channel: ChannelWeb,
		clock:   func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(p)
		}
	}
	return p
}

// Name returns the provider identifier.
func (p *LocalProvider) Name() string { return p.name }

// Channel returns the channel handled by this provider.
func (p *LocalProvider) Channel() ChannelKind { return p.channel }

// SendText accepts an outbound text message locally and marks it as delivered.
func (p *LocalProvider) SendText(_ context.Context, req SendTextRequest) (SendResult, error) {
	now := p.clock()
	id := fmt.Sprintf("local_msg_%d", p.seq.Add(1))
	p.mu.Lock()
	p.sent = append(p.sent, req)
	p.mu.Unlock()
	return SendResult{
		ExternalID: id,
		Status:     MsgDelivered,
		SentAt:     now,
	}, nil
}

// SendMedia accepts an outbound media message locally and marks it as delivered.
func (p *LocalProvider) SendMedia(_ context.Context, req SendMediaRequest) (SendResult, error) {
	now := p.clock()
	id := fmt.Sprintf("local_media_%d", p.seq.Add(1))
	p.mu.Lock()
	p.sentMedia = append(p.sentMedia, req)
	p.mu.Unlock()
	return SendResult{
		ExternalID: id,
		Status:     MsgDelivered,
		SentAt:     now,
	}, nil
}

// MarkRead records a local read receipt.
func (p *LocalProvider) MarkRead(_ context.Context, inboxExternalID, conversationExternalID, messageExternalID string) error {
	p.mu.Lock()
	p.readReceipts = append(p.readReceipts, LocalReadReceipt{
		InboxExternalID:        inboxExternalID,
		ConversationExternalID: conversationExternalID,
		MessageExternalID:      messageExternalID,
		Timestamp:              p.clock(),
	})
	p.mu.Unlock()
	return nil
}

// SendPresence records a local typing/recording indicator.
func (p *LocalProvider) SendPresence(_ context.Context, inboxExternalID, conversationExternalID string, state PresenceState) error {
	p.mu.Lock()
	p.presences = append(p.presences, LocalPresenceRecord{
		InboxExternalID:        inboxExternalID,
		ConversationExternalID: conversationExternalID,
		State:                  state,
		Timestamp:              p.clock(),
	})
	p.mu.Unlock()
	return nil
}

// SyncConversations returns no remote conversations (all state is local).
func (p *LocalProvider) SyncConversations(_ context.Context, _ string, _ *time.Time) ([]RemoteConversation, error) {
	return nil, nil
}

// SyncMessages returns no remote messages (all state is local).
func (p *LocalProvider) SyncMessages(_ context.Context, _, _ string, _ *time.Time) ([]RemoteMessage, error) {
	return nil, nil
}

// SyncContacts returns no remote contacts (all state is local).
func (p *LocalProvider) SyncContacts(_ context.Context, _ string) ([]RemoteContact, error) {
	return nil, nil
}

// SentTexts returns a copy of all text requests dispatched through this provider.
func (p *LocalProvider) SentTexts() []SendTextRequest {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make([]SendTextRequest, len(p.sent))
	copy(out, p.sent)
	return out
}

// SentMedia returns a copy of all media requests dispatched through this provider.
func (p *LocalProvider) SentMedia() []SendMediaRequest {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make([]SendMediaRequest, len(p.sentMedia))
	copy(out, p.sentMedia)
	return out
}

// ReadReceipts returns a copy of all read receipts recorded by this provider.
func (p *LocalProvider) ReadReceipts() []LocalReadReceipt {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make([]LocalReadReceipt, len(p.readReceipts))
	copy(out, p.readReceipts)
	return out
}

// Presences returns a copy of all presence updates recorded by this provider.
func (p *LocalProvider) Presences() []LocalPresenceRecord {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make([]LocalPresenceRecord, len(p.presences))
	copy(out, p.presences)
	return out
}
