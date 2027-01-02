package orkesiochat

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/chat"
)

const maxWebhookBodyBytes = 4 << 20 // 4 MiB

// NormalizedEventKind classifies a normalized Orkesio webhook or SSE event.
type NormalizedEventKind string

const (
	EventKindMessage  NormalizedEventKind = "message"
	EventKindStatus   NormalizedEventKind = "status"
	EventKindPresence NormalizedEventKind = "presence"
	EventKindUnknown  NormalizedEventKind = "unknown"
)

// StatusUpdate represents a single message delivery status transition.
type StatusUpdate struct {
	MessageExternalID string
	Status            chat.MessageStatus
}

// NormalizedEvent is the channel-agnostic representation of an Orkesio
// webhook or SSE event ready to be applied to a chat.Service.
type NormalizedEvent struct {
	EventID                string
	RawType                orkesio.EventType
	Kind                   NormalizedEventKind
	InboxExternalID        string
	ConversationExternalID string
	Participant            *chat.Participant
	Message                *chat.RemoteMessage
	StatusUpdates          []StatusUpdate
	Presence               *chat.PresenceState
	Timestamp              time.Time
}

// NormalizeWebhookEvent parses and normalizes an Orkesio webhook or SSE JSON
// event envelope into a NormalizedEvent.
func NormalizeWebhookEvent(payload []byte) (NormalizedEvent, error) {
	if len(payload) == 0 {
		return NormalizedEvent{}, ErrInvalidWebhook
	}
	var raw orkesio.Event
	if err := json.Unmarshal(payload, &raw); err != nil {
		return NormalizedEvent{}, fmt.Errorf("%w: %v", ErrInvalidWebhook, err)
	}
	if raw.Type == "" {
		return NormalizedEvent{}, fmt.Errorf("%w: missing event type", ErrInvalidWebhook)
	}
	return normalizeOrkesioEvent(raw)
}

func normalizeOrkesioEvent(raw orkesio.Event) (NormalizedEvent, error) {
	ts := raw.CreatedAt
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	ev := NormalizedEvent{
		EventID:         raw.ID,
		RawType:         raw.Type,
		Kind:            EventKindUnknown,
		InboxExternalID: raw.Inbox.ID,
		Timestamp:       ts,
	}

	switch raw.Type {
	case orkesio.EventMessageReceived:
		var data orkesio.MessageEventData
		if err := raw.DecodeData(&data); err != nil {
			return NormalizedEvent{}, fmt.Errorf("%w: %v", ErrInvalidWebhook, err)
		}
		rm := mapRemoteMessage(data.Message)
		convID := firstNonEmpty(data.Message.ChatID, chatIDFromPtr(data.Chat))
		if convID == "" {
			return NormalizedEvent{}, fmt.Errorf("%w: missing chat_id", ErrInvalidWebhook)
		}
		rm.ConversationID = convID
		ev.Kind = EventKindMessage
		ev.ConversationExternalID = convID
		ev.Message = &rm
		ev.Participant = participantFromEvent(convID, data.Chat, data.Message.Author)
		return ev, nil

	case orkesio.EventMessageStatus:
		var data orkesio.MessageStatusEventData
		if err := raw.DecodeData(&data); err != nil {
			return NormalizedEvent{}, fmt.Errorf("%w: %v", ErrInvalidWebhook, err)
		}
		status := mapOrkesioStatus(data.Status)
		ev.Kind = EventKindStatus
		ev.ConversationExternalID = chatIDFromPtr(data.Chat)
		for _, ref := range data.Messages {
			if strings.TrimSpace(ref.ID) != "" {
				ev.StatusUpdates = append(ev.StatusUpdates, StatusUpdate{
					MessageExternalID: ref.ID,
					Status:            status,
				})
			}
		}
		if data.At != nil && !data.At.IsZero() {
			ev.Timestamp = data.At.UTC()
		}
		return ev, nil

	case orkesio.EventMessageFailed:
		var data orkesio.MessageFailedEventData
		if err := raw.DecodeData(&data); err != nil {
			return NormalizedEvent{}, fmt.Errorf("%w: %v", ErrInvalidWebhook, err)
		}
		ev.Kind = EventKindStatus
		ev.ConversationExternalID = firstNonEmpty(data.Message.ChatID, chatIDFromPtr(data.Chat))
		if strings.TrimSpace(data.Message.ID) != "" {
			ev.StatusUpdates = []StatusUpdate{{
				MessageExternalID: data.Message.ID,
				Status:            chat.MsgFailed,
			}}
		}
		return ev, nil

	case orkesio.EventChatPresence:
		var data orkesio.ChatPresenceEventData
		if err := raw.DecodeData(&data); err != nil {
			return NormalizedEvent{}, fmt.Errorf("%w: %v", ErrInvalidWebhook, err)
		}
		convID := firstNonEmpty(chatIDFromPtr(data.Chat), data.Participant)
		if convID == "" {
			return NormalizedEvent{}, fmt.Errorf("%w: missing chat_id in presence event", ErrInvalidWebhook)
		}
		state := mapOrkesioPresence(data.State)
		ev.Kind = EventKindPresence
		ev.ConversationExternalID = convID
		ev.Presence = &state
		return ev, nil

	default:
		return ev, nil
	}
}

func mapOrkesioPresence(raw string) chat.PresenceState {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "composing", "typing":
		return chat.PresenceComposing
	case "recording":
		return chat.PresenceRecording
	default:
		return chat.PresencePaused
	}
}

func chatIDFromPtr(ch *orkesio.Chat) string {
	if ch == nil {
		return ""
	}
	return ch.ID
}

func participantFromEvent(convID string, ch *orkesio.Chat, author *orkesio.Author) *chat.Participant {
	p := chat.Participant{ExternalID: convID}
	if ch != nil {
		p.Name = firstNonEmpty(ch.Name, ch.ContactName, ch.PushName)
		p.Phone = ch.Phone
		p.Handle = ch.Username
		p.AvatarURL = firstNonEmpty(ch.PictureURL, ch.PicturePreviewURL)
	}
	if author != nil {
		p.Name = firstNonEmpty(p.Name, author.Name, author.Username)
		p.Phone = firstNonEmpty(p.Phone, author.Phone)
		p.Handle = firstNonEmpty(p.Handle, author.Username)
		p.AvatarURL = firstNonEmpty(p.AvatarURL, author.PictureURL)
	}
	if p.Name == "" {
		p.Name = convID
	}
	return &p
}

// applyNormalizedEvent injects a NormalizedEvent into chat.Service, triggering
// real-time SSE events on runtime/events.Bus.
func applyNormalizedEvent(ctx context.Context, svc *chat.Service, inboxID string, ev NormalizedEvent) error {
	if svc == nil {
		return ErrNilService
	}
	if _, err := tenant.Require(ctx); err != nil {
		return err
	}

	switch ev.Kind {
	case EventKindMessage:
		if ev.Message == nil {
			return nil
		}
		participant := chat.Participant{ExternalID: ev.ConversationExternalID}
		if ev.Participant != nil {
			participant = *ev.Participant
		}
		conv, _, err := svc.UpsertConversation(ctx, chat.Conversation{
			InboxID:     inboxID,
			ExternalID:  ev.ConversationExternalID,
			Participant: participant,
		})
		if err != nil {
			return err
		}
		_, _, err = svc.ReceiveMessage(ctx, chat.Message{
			ConversationID:    conv.ID,
			ExternalID:        ev.Message.ExternalID,
			Kind:              ev.Message.Kind,
			Status:            ev.Message.Status,
			SenderID:          ev.Message.SenderID,
			SenderName:        ev.Message.SenderName,
			Body:              ev.Message.Body,
			Media:             ev.Message.Media,
			ReplyToExternalID: ev.Message.ReplyToExternalID,
			Metadata:          ev.Message.Metadata,
			SentAt:            ev.Message.SentAt,
		})
		return err

	case EventKindStatus:
		for _, upd := range ev.StatusUpdates {
			msgID, err := resolveMessageID(ctx, svc, inboxID, ev.ConversationExternalID, upd.MessageExternalID)
			if err != nil {
				if errors.Is(err, chat.ErrNotFound) {
					continue
				}
				return err
			}
			if _, err := svc.UpdateMessageStatus(ctx, msgID, upd.Status); err != nil {
				return err
			}
		}
		return nil

	case EventKindPresence:
		if ev.Presence == nil {
			return nil
		}
		conv, _, err := svc.UpsertConversation(ctx, chat.Conversation{
			InboxID:    inboxID,
			ExternalID: ev.ConversationExternalID,
		})
		if err != nil {
			return err
		}
		return svc.EmitPresence(ctx, conv.ID, *ev.Presence)

	default:
		return nil
	}
}

func resolveMessageID(ctx context.Context, svc *chat.Service, inboxID, convExternalID, msgExternalID string) (string, error) {
	convs, _, err := svc.ListConversations(ctx, chat.ConversationFilter{
		InboxID: inboxID,
		Limit:   200,
	})
	if err != nil {
		return "", err
	}
	for _, conv := range convs {
		if convExternalID != "" && conv.ExternalID != convExternalID {
			continue
		}
		msgs, err := svc.ListMessages(ctx, conv.ID, chat.MessageFilter{Limit: 200})
		if err != nil {
			return "", err
		}
		for _, m := range msgs {
			if m.ExternalID == msgExternalID || m.ID == msgExternalID {
				return m.ID, nil
			}
		}
	}
	return "", chat.ErrNotFound
}

// WebhookOption configures WebhookHandler.
type WebhookOption func(*webhookConfig)

type webhookConfig struct {
	secret         string
	tenantResolver tenant.Extractor
}

// WithWebhookSecret configures secret validation on incoming webhook requests.
// When the Standard Webhooks signature header ("Webhook-Signature") is present,
// it validates the HMAC-SHA256 signature via orkesio.VerifyWebhook; otherwise
// it performs a constant-time comparison against X-Webhook-Secret,
// X-Orkesio-Token, or Authorization Bearer headers.
func WithWebhookSecret(secret string) WebhookOption {
	return func(cfg *webhookConfig) {
		cfg.secret = secret
	}
}

// WithTenantResolver configures a fail-closed tenant extractor for incoming
// webhook HTTP requests.
func WithTenantResolver(fn tenant.Extractor) WebhookOption {
	return func(cfg *webhookConfig) {
		cfg.tenantResolver = fn
	}
}

// WebhookHandler returns an http.Handler that receives POST JSON webhook
// events from Orkesio, validates the secret (when configured) and tenant
// context (fail-closed), normalizes the event, and injects it into chat.Service.
func WebhookHandler(svc *chat.Service, inboxID string, opts ...WebhookOption) http.Handler {
	var cfg webhookConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if svc == nil || strings.TrimSpace(inboxID) == "" {
			http.Error(w, "webhook handler not configured", http.StatusInternalServerError)
			return
		}

		ctx := r.Context()
		if cfg.tenantResolver != nil {
			tenantID, err := cfg.tenantResolver(r)
			if err != nil {
				http.Error(w, "missing or invalid tenant", http.StatusUnauthorized)
				return
			}
			ctx, err = tenant.WithTenant(ctx, tenantID)
			if err != nil {
				http.Error(w, "invalid tenant", http.StatusUnauthorized)
				return
			}
		} else if _, err := tenant.Require(ctx); err != nil {
			http.Error(w, "missing tenant", http.StatusUnauthorized)
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBodyBytes+1))
		if err != nil {
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}
		if len(body) > maxWebhookBodyBytes {
			http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
			return
		}

		if cfg.secret != "" {
			if err := verifyWebhookAuth(body, r.Header, cfg.secret); err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}

		ev, err := NormalizeWebhookEvent(body)
		if err != nil {
			http.Error(w, "invalid webhook payload", http.StatusBadRequest)
			return
		}

		if err := applyNormalizedEvent(ctx, svc, inboxID, ev); err != nil {
			http.Error(w, "failed to process event", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
}

func verifyWebhookAuth(body []byte, header http.Header, secret string) error {
	if header.Get(orkesio.WebhookSignatureHeader) != "" {
		return orkesio.VerifyWebhook(body, header, orkesio.NewSecret(secret))
	}
	candidate := firstNonEmpty(
		header.Get("X-Webhook-Secret"),
		header.Get("X-Orkesio-Token"),
		extractBearerToken(header.Get("Authorization")),
	)
	if candidate == "" {
		return ErrUnauthorized
	}
	if subtle.ConstantTimeCompare([]byte(candidate), []byte(secret)) != 1 {
		return ErrUnauthorized
	}
	return nil
}

func extractBearerToken(authHeader string) string {
	authHeader = strings.TrimSpace(authHeader)
	if len(authHeader) < 7 || !strings.EqualFold(authHeader[:7], "Bearer ") {
		return ""
	}
	return strings.TrimSpace(authHeader[7:])
}

// SSEBridgeOption configures an SSEBridge created with NewSSEBridge.
type SSEBridgeOption func(*SSEBridge)

// WithSSEInboxExternalID binds the SSE stream to a specific Orkesio inbox ID
// (sent in the "inboxid" header) when different from the client default.
func WithSSEInboxExternalID(externalID string) SSEBridgeOption {
	return func(b *SSEBridge) {
		b.inboxExternalID = strings.TrimSpace(externalID)
	}
}

// WithSSEStreamOptions overrides the orkesio.StreamOptions passed to
// client.Events.Stream.
func WithSSEStreamOptions(opts orkesio.StreamOptions) SSEBridgeOption {
	return func(b *SSEBridge) {
		b.streamOpts = opts
		b.customStreamOpts = true
	}
}

// WithSSEErrorHandler registers a callback invoked on non-fatal stream or
// event-processing errors.
func WithSSEErrorHandler(fn func(error)) SSEBridgeOption {
	return func(b *SSEBridge) {
		b.onError = fn
	}
}

// SSEBridge subscribes to the Orkesio Server-Sent Events stream (GET /events)
// and injects incoming events into a chat.Service in real time.
type SSEBridge struct {
	service          *chat.Service
	client           *orkesio.Client
	inboxID          string
	inboxExternalID  string
	streamOpts       orkesio.StreamOptions
	customStreamOpts bool
	onError          func(error)
}

// NewSSEBridge creates a new SSEBridge connecting Orkesio GET /events to svc.
func NewSSEBridge(svc *chat.Service, client *orkesio.Client, inboxID string, opts ...SSEBridgeOption) (*SSEBridge, error) {
	if svc == nil {
		return nil, ErrNilService
	}
	if client == nil {
		return nil, ErrNilClient
	}
	if strings.TrimSpace(inboxID) == "" {
		return nil, chat.ErrInvalidInput
	}
	b := &SSEBridge{
		service: svc,
		client:  client,
		inboxID: inboxID,
		streamOpts: orkesio.StreamOptions{
			Reconnect: true,
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(b)
		}
	}
	return b, nil
}

// Run opens the Orkesio SSE stream and dispatches events into chat.Service
// until ctx is canceled. It requires a valid tenant in ctx (fail-closed).
func (b *SSEBridge) Run(ctx context.Context) error {
	if _, err := tenant.Require(ctx); err != nil {
		return err
	}
	c := b.client
	if b.inboxExternalID != "" {
		var err error
		c, err = b.client.ForInbox(b.inboxExternalID)
		if err != nil {
			return err
		}
	}

	opts := b.streamOpts
	if !b.customStreamOpts {
		opts.Reconnect = true
	}

	for streamEv, err := range c.Events.Stream(ctx, opts) {
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			if b.onError != nil {
				b.onError(err)
			}
			if !opts.Reconnect {
				return err
			}
			continue
		}

		normalized, normErr := normalizeOrkesioEvent(streamEv.Event)
		if normErr != nil {
			if b.onError != nil {
				b.onError(normErr)
			}
			continue
		}
		if applyErr := applyNormalizedEvent(ctx, b.service, b.inboxID, normalized); applyErr != nil {
			if b.onError != nil {
				b.onError(applyErr)
			}
		}
	}
	return nil
}
