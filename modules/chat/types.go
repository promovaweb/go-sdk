package chat

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"time"
)

// Sentinel errors returned by the chat module.
var (
	ErrNotFound              = errors.New("chat: not found")
	ErrInvalidInput          = errors.New("chat: invalid input")
	ErrDuplicateExternalID   = errors.New("chat: duplicate external id")
	ErrProviderNotConfigured = errors.New("chat: provider not configured")
	ErrChannelMismatch       = errors.New("chat: channel mismatch")
	ErrNilDB                 = errors.New("chat: nil *sql.DB")
	ErrMessageDeleted        = errors.New("chat: message deleted")
	ErrAnalyzerNotConfigured = errors.New("chat: analyzer not configured")
	ErrDuplicateShortcut     = errors.New("chat: duplicate canned response shortcut")
	ErrUnsupportedStore      = errors.New("chat: store does not implement SuiteStore")
)

// ChannelKind identifies the messaging channel of an inbox or conversation.
type ChannelKind string

const (
	ChannelWhatsApp  ChannelKind = "whatsapp"
	ChannelInstagram ChannelKind = "instagram"
	ChannelWeb       ChannelKind = "web"
	ChannelCustom    ChannelKind = "custom"
)

// Valid reports whether k is a supported ChannelKind.
func (k ChannelKind) Valid() bool {
	switch k {
	case ChannelWhatsApp, ChannelInstagram, ChannelWeb, ChannelCustom:
		return true
	default:
		return false
	}
}

// ConversationStatus represents the lifecycle state of a conversation.
type ConversationStatus string

const (
	StatusOpen     ConversationStatus = "open"
	StatusPending  ConversationStatus = "pending"
	StatusResolved ConversationStatus = "resolved"
	StatusSnoozed  ConversationStatus = "snoozed"
)

// Valid reports whether s is a supported ConversationStatus.
func (s ConversationStatus) Valid() bool {
	switch s {
	case StatusOpen, StatusPending, StatusResolved, StatusSnoozed:
		return true
	default:
		return false
	}
}

// MessageDirection indicates whether a message was received or sent.
type MessageDirection string

const (
	DirectionInbound  MessageDirection = "inbound"
	DirectionOutbound MessageDirection = "outbound"
)

// Valid reports whether d is a supported MessageDirection.
func (d MessageDirection) Valid() bool {
	return d == DirectionInbound || d == DirectionOutbound
}

// MessageKind identifies the content type of a message.
type MessageKind string

const (
	KindText       MessageKind = "text"
	KindImage      MessageKind = "image"
	KindAudio      MessageKind = "audio"
	KindVideo      MessageKind = "video"
	KindDocument   MessageKind = "document"
	KindStoryReply MessageKind = "story_reply"
	KindNote       MessageKind = "note"
	KindReaction   MessageKind = "reaction"
)

// Valid reports whether k is a supported MessageKind.
func (k MessageKind) Valid() bool {
	switch k {
	case KindText, KindImage, KindAudio, KindVideo, KindDocument, KindStoryReply, KindNote, KindReaction:
		return true
	default:
		return false
	}
}

// MessageStatus tracks the delivery state of a message.
type MessageStatus string

const (
	MsgQueued    MessageStatus = "queued"
	MsgSent      MessageStatus = "sent"
	MsgDelivered MessageStatus = "delivered"
	MsgRead      MessageStatus = "read"
	MsgFailed    MessageStatus = "failed"
)

// Valid reports whether s is a supported MessageStatus.
func (s MessageStatus) Valid() bool {
	switch s {
	case MsgQueued, MsgSent, MsgDelivered, MsgRead, MsgFailed:
		return true
	default:
		return false
	}
}

// PresenceState represents a typing or recording indicator.
type PresenceState string

const (
	PresenceComposing PresenceState = "composing"
	PresenceRecording PresenceState = "recording"
	PresencePaused    PresenceState = "paused"
)

// Valid reports whether p is a supported PresenceState.
func (p PresenceState) Valid() bool {
	switch p {
	case PresenceComposing, PresenceRecording, PresencePaused:
		return true
	default:
		return false
	}
}

// SSE event topics published on runtime/events.Bus.
const (
	EventMessageReceived      = "chat.message.received"
	EventMessageSent          = "chat.message.sent"
	EventMessageStatus        = "chat.message.status"
	EventMessageEdited        = "chat.message.edited"
	EventMessageDeleted       = "chat.message.deleted"
	EventReactionUpdated      = "chat.reaction.updated"
	EventConversationUpdated  = "chat.conversation.updated"
	EventConversationAssigned = "chat.conversation.assigned"
	EventPresenceChanged      = "chat.presence.changed"
	EventSentimentUpdated     = "chat.sentiment.updated"
	EventSLABreached          = "chat.sla.breached"
)

// AssigneeKind identifies whether a conversation is handled by a human agent,
// an AI agent, or a team queue.
type AssigneeKind string

const (
	AssigneeHuman   AssigneeKind = "human"
	AssigneeAIAgent AssigneeKind = "ai_agent"
	AssigneeTeam    AssigneeKind = "team"
)

// Valid reports whether k is a supported AssigneeKind.
func (k AssigneeKind) Valid() bool {
	switch k {
	case AssigneeHuman, AssigneeAIAgent, AssigneeTeam:
		return true
	default:
		return false
	}
}

// SentimentLabel classifies the emotional tone or urgency of a conversation.
type SentimentLabel string

const (
	SentimentPositive SentimentLabel = "positive"
	SentimentNeutral  SentimentLabel = "neutral"
	SentimentNegative SentimentLabel = "negative"
	SentimentUrgent   SentimentLabel = "urgent"
)

// Valid reports whether l is a supported SentimentLabel.
func (l SentimentLabel) Valid() bool {
	switch l {
	case SentimentPositive, SentimentNeutral, SentimentNegative, SentimentUrgent:
		return true
	default:
		return false
	}
}

// SentimentResult holds the output of a conversation sentiment analysis.
type SentimentResult struct {
	Label      SentimentLabel `json:"label"`
	Score      float64        `json:"score"`
	Confidence float64        `json:"confidence"`
	Topics     []string       `json:"topics,omitempty"`
	AnalyzedAt time.Time      `json:"analyzed_at"`
}

// Clone returns a deep copy of SentimentResult.
func (s *SentimentResult) Clone() *SentimentResult {
	if s == nil {
		return nil
	}
	cp := *s
	cp.Topics = slices.Clone(s.Topics)
	return &cp
}

// Inbox represents a configured channel endpoint belonging to a tenant.
type Inbox struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	Name         string            `json:"name"`
	Channel      ChannelKind       `json:"channel"`
	ProviderName string            `json:"provider_name,omitempty"`
	ExternalID   string            `json:"external_id,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	Active       bool              `json:"active"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// Clone returns a deep copy of the inbox.
func (i Inbox) Clone() Inbox {
	cp := i
	cp.Metadata = maps.Clone(i.Metadata)
	return cp
}

// Participant describes the external customer or contact in a conversation.
type Participant struct {
	ExternalID string `json:"external_id"`
	Name       string `json:"name,omitempty"`
	Phone      string `json:"phone,omitempty"`
	Handle     string `json:"handle,omitempty"`
	AvatarURL  string `json:"avatar_url,omitempty"`
	ContactID  string `json:"contact_id,omitempty"`
}

// Conversation represents a tenant-scoped omnichannel thread.
type Conversation struct {
	ID                 string             `json:"id"`
	TenantID           string             `json:"tenant_id"`
	InboxID            string             `json:"inbox_id"`
	Channel            ChannelKind        `json:"channel"`
	ExternalID         string             `json:"external_id"`
	ContactID          string             `json:"contact_id,omitempty"`
	Participant        Participant        `json:"participant"`
	Status             ConversationStatus `json:"status"`
	AssigneeID         string             `json:"assignee_id,omitempty"`
	AssigneeKind       AssigneeKind       `json:"assignee_kind,omitempty"`
	Watchers           []string           `json:"watchers,omitempty"`
	UnreadCount        int                `json:"unread_count"`
	LastMessagePreview string             `json:"last_message_preview,omitempty"`
	LastMessageAt      *time.Time         `json:"last_message_at,omitempty"`
	FirstResponseAt    *time.Time         `json:"first_response_at,omitempty"`
	ResolvedAt         *time.Time         `json:"resolved_at,omitempty"`
	SLABreached        bool               `json:"sla_breached,omitempty"`
	Sentiment          *SentimentResult   `json:"sentiment,omitempty"`
	Tags               []string           `json:"tags,omitempty"`
	Metadata           map[string]string  `json:"metadata,omitempty"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
}

// Clone returns a deep copy of the conversation.
func (c Conversation) Clone() Conversation {
	cp := c
	if c.LastMessageAt != nil {
		t := *c.LastMessageAt
		cp.LastMessageAt = &t
	}
	if c.FirstResponseAt != nil {
		t := *c.FirstResponseAt
		cp.FirstResponseAt = &t
	}
	if c.ResolvedAt != nil {
		t := *c.ResolvedAt
		cp.ResolvedAt = &t
	}
	cp.Sentiment = c.Sentiment.Clone()
	cp.Watchers = slices.Clone(c.Watchers)
	cp.Tags = slices.Clone(c.Tags)
	cp.Metadata = maps.Clone(c.Metadata)
	return cp
}

// MediaAttachment describes a media payload attached to a message.
type MediaAttachment struct {
	URL         string `json:"url"`
	MIMEType    string `json:"mime_type,omitempty"`
	Filename    string `json:"filename,omitempty"`
	Caption     string `json:"caption,omitempty"`
	ByteSize    int64  `json:"byte_size,omitempty"`
	DurationSec int    `json:"duration_sec,omitempty"`
}

// Clone returns a deep copy of the media attachment.
func (m *MediaAttachment) Clone() *MediaAttachment {
	if m == nil {
		return nil
	}
	cp := *m
	return &cp
}

// Message represents a single inbound, outbound, or internal note entry.
type Message struct {
	ID                 string            `json:"id"`
	TenantID           string            `json:"tenant_id"`
	ConversationID     string            `json:"conversation_id"`
	InboxID            string            `json:"inbox_id"`
	Channel            ChannelKind       `json:"channel"`
	ExternalID         string            `json:"external_id,omitempty"`
	Direction          MessageDirection  `json:"direction"`
	Kind               MessageKind       `json:"kind"`
	Status             MessageStatus     `json:"status"`
	SenderID           string            `json:"sender_id,omitempty"`
	SenderName         string            `json:"sender_name,omitempty"`
	Body               string            `json:"body,omitempty"`
	Media              *MediaAttachment  `json:"media,omitempty"`
	ReplyToExternalID  string            `json:"reply_to_external_id,omitempty"`
	Internal           bool              `json:"internal,omitempty"`
	Metadata           map[string]string `json:"metadata,omitempty"`
	Compacted          bool              `json:"compacted,omitempty"`
	CompactedSummaryID string            `json:"compacted_summary_id,omitempty"`
	EditedAt           *time.Time        `json:"edited_at,omitempty"`
	DeletedAt          *time.Time        `json:"deleted_at,omitempty"`
	SentAt             time.Time         `json:"sent_at"`
	CreatedAt          time.Time         `json:"created_at"`
}

// Clone returns a deep copy of the message.
func (m Message) Clone() Message {
	cp := m
	cp.Media = m.Media.Clone()
	cp.Metadata = maps.Clone(m.Metadata)
	if m.EditedAt != nil {
		t := *m.EditedAt
		cp.EditedAt = &t
	}
	if m.DeletedAt != nil {
		t := *m.DeletedAt
		cp.DeletedAt = &t
	}
	return cp
}

// ConversationFilter specifies criteria for listing conversations.
type ConversationFilter struct {
	InboxID    string
	Channel    ChannelKind
	Status     ConversationStatus
	AssigneeID string
	Search     string
	UnreadOnly bool
	Limit      int
	Cursor     string
}

// MessageFilter specifies pagination options for listing messages.
type MessageFilter struct {
	Limit    int
	BeforeID string
}

// PresenceEvent is the payload published on EventPresenceChanged.
type PresenceEvent struct {
	TenantID       string        `json:"tenant_id"`
	ConversationID string        `json:"conversation_id"`
	InboxID        string        `json:"inbox_id"`
	Channel        ChannelKind   `json:"channel"`
	State          PresenceState `json:"state"`
	ActorID        string        `json:"actor_id,omitempty"`
	Timestamp      time.Time     `json:"timestamp"`
}

// MessageStatusEvent is the payload published on EventMessageStatus.
type MessageStatusEvent struct {
	TenantID       string        `json:"tenant_id"`
	ConversationID string        `json:"conversation_id"`
	MessageID      string        `json:"message_id"`
	ExternalID     string        `json:"external_id,omitempty"`
	Status         MessageStatus `json:"status"`
	Timestamp      time.Time     `json:"timestamp"`
}

// NormalizePhone strips non-digit characters while preserving a leading '+'.
func NormalizePhone(phone string) string {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(phone))
	for i, r := range phone {
		if r == '+' && i == 0 {
			b.WriteRune(r)
			continue
		}
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	res := b.String()
	if res == "+" {
		return ""
	}
	return res
}

// NormalizeHandle normalizes a social handle to lowercase with a leading '@'.
func NormalizeHandle(handle string) string {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return ""
	}
	handle = strings.TrimLeft(handle, "@")
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return ""
	}
	return "@" + strings.ToLower(handle)
}
