package chat

import (
	"context"
	"time"
)

// SendTextRequest carries the parameters required to dispatch a text message
// through a channel Provider.
type SendTextRequest struct {
	InboxExternalID        string
	ConversationExternalID string
	Body                   string
	ReplyToExternalID      string
	Metadata               map[string]string
}

// SendMediaRequest carries the parameters required to dispatch a media message
// through a channel Provider.
type SendMediaRequest struct {
	InboxExternalID        string
	ConversationExternalID string
	Kind                   MessageKind
	Media                  MediaAttachment
	ReplyToExternalID      string
	Metadata               map[string]string
}

// SendResult is returned by a Provider after dispatching an outbound message.
type SendResult struct {
	ExternalID string
	Status     MessageStatus
	SentAt     time.Time
	Metadata   map[string]string
}

// RemoteConversation represents a conversation fetched from an external provider.
type RemoteConversation struct {
	ExternalID    string
	Participant   Participant
	Status        ConversationStatus
	UnreadCount   int
	LastMessageAt *time.Time
	Metadata      map[string]string
}

// RemoteMessage represents a message fetched from an external provider.
type RemoteMessage struct {
	ExternalID        string
	ConversationID    string
	Direction         MessageDirection
	Kind              MessageKind
	Status            MessageStatus
	SenderID          string
	SenderName        string
	Body              string
	Media             *MediaAttachment
	ReplyToExternalID string
	Metadata          map[string]string
	SentAt            time.Time
}

// RemoteContact represents a contact fetched from an external provider.
type RemoteContact struct {
	ExternalID string
	Name       string
	Phone      string
	Handle     string
	AvatarURL  string
	Metadata   map[string]string
}

// Provider defines the transport contract implemented by channel adapters
// (e.g. WhatsApp, Instagram, Web, or custom gateways).
type Provider interface {
	Name() string
	Channel() ChannelKind
	SendText(ctx context.Context, req SendTextRequest) (SendResult, error)
	SendMedia(ctx context.Context, req SendMediaRequest) (SendResult, error)
	MarkRead(ctx context.Context, inboxExternalID, conversationExternalID, messageExternalID string) error
	SendPresence(ctx context.Context, inboxExternalID, conversationExternalID string, state PresenceState) error
	SyncConversations(ctx context.Context, inboxExternalID string, since *time.Time) ([]RemoteConversation, error)
	SyncMessages(ctx context.Context, inboxExternalID, conversationExternalID string, since *time.Time) ([]RemoteMessage, error)
	SyncContacts(ctx context.Context, inboxExternalID string) ([]RemoteContact, error)
}

// ContactSyncFunc is a pluggable hook invoked during UpsertConversation to link
// or upsert a Participant in an external contacts store (such as modules/contacts)
// without coupling modules/chat to a concrete contacts implementation.
type ContactSyncFunc func(ctx context.Context, p Participant) (contactID string, err error)
