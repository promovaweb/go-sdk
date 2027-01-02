package orkesiochat

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
	"github.com/promovaweb/go-sdk/modules/chat"
)

// Compile-time check that Provider implements chat.Provider.
var _ chat.Provider = (*Provider)(nil)

// ProviderName is the canonical identifier returned by Provider.Name.
const ProviderName = "orkesio"

// Sentinel errors returned by orkesiochat.
var (
	ErrNilClient          = errors.New("orkesiochat: orkesio client is required")
	ErrNilService         = errors.New("orkesiochat: chat service is required")
	ErrInvalidWebhook     = errors.New("orkesiochat: invalid webhook payload")
	ErrUnauthorized       = errors.New("orkesiochat: unauthorized webhook request")
	ErrUnsupportedMedia   = errors.New("orkesiochat: unsupported media kind")
)

// ProviderOption configures a Provider created with NewProvider.
type ProviderOption func(*Provider) error

// WithChannel configures the chat.ChannelKind served by the Provider.
// Defaults to chat.ChannelWhatsApp; can be set to chat.ChannelInstagram when
// the Instagram channel on Orkesio is active.
func WithChannel(ch chat.ChannelKind) ProviderOption {
	return func(p *Provider) error {
		if !ch.Valid() {
			return chat.ErrInvalidInput
		}
		p.channel = ch
		return nil
	}
}

// WithRedactSecrets registers additional secret strings to be redacted from
// any error messages returned by the Provider.
func WithRedactSecrets(secrets ...string) ProviderOption {
	return func(p *Provider) error {
		for _, s := range secrets {
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				p.redactSecrets = append(p.redactSecrets, trimmed)
			}
		}
		return nil
	}
}

// Provider implements chat.Provider backed by an *orkesio.Client.
type Provider struct {
	client        *orkesio.Client
	channel       chat.ChannelKind
	redactSecrets []string
}

// NewProvider creates a new Orkesio chat.Provider.
func NewProvider(client *orkesio.Client, opts ...ProviderOption) (*Provider, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	p := &Provider{
		client:  client,
		channel: chat.ChannelWhatsApp,
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(p); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// Name returns "orkesio".
func (p *Provider) Name() string {
	return ProviderName
}

// Channel returns the configured chat.ChannelKind (defaults to chat.ChannelWhatsApp).
func (p *Provider) Channel() chat.ChannelKind {
	return p.channel
}

// Client returns the underlying *orkesio.Client.
func (p *Provider) Client() *orkesio.Client {
	return p.client
}

// SendText dispatches a text message through the Orkesio Messages API.
func (p *Provider) SendText(ctx context.Context, req chat.SendTextRequest) (chat.SendResult, error) {
	if strings.TrimSpace(req.ConversationExternalID) == "" || strings.TrimSpace(req.Body) == "" {
		return chat.SendResult{}, chat.ErrInvalidInput
	}
	c, err := p.clientForInbox(req.InboxExternalID)
	if err != nil {
		return chat.SendResult{}, p.sanitizeError(err)
	}

	msg, _, err := c.Messages.Send(ctx, orkesio.SendMessageParams{
		To:      req.ConversationExternalID,
		Type:    "text",
		Text:    req.Body,
		ReplyTo: req.ReplyToExternalID,
	})
	if err != nil {
		return chat.SendResult{}, p.sanitizeError(err)
	}
	return mapSendResult(msg), nil
}

// SendMedia dispatches an image, audio, video, or document message through
// the Orkesio Messages API.
func (p *Provider) SendMedia(ctx context.Context, req chat.SendMediaRequest) (chat.SendResult, error) {
	if strings.TrimSpace(req.ConversationExternalID) == "" || strings.TrimSpace(req.Media.URL) == "" {
		return chat.SendResult{}, chat.ErrInvalidInput
	}
	mediaType, err := mapOutboundMediaKind(req.Kind)
	if err != nil {
		return chat.SendResult{}, err
	}
	c, err := p.clientForInbox(req.InboxExternalID)
	if err != nil {
		return chat.SendResult{}, p.sanitizeError(err)
	}

	msg, _, err := c.Messages.Send(ctx, orkesio.SendMessageParams{
		To:       req.ConversationExternalID,
		Type:     mediaType,
		URL:      req.Media.URL,
		Text:     req.Media.Caption,
		MimeType: req.Media.MIMEType,
		Filename: req.Media.Filename,
		ReplyTo:  req.ReplyToExternalID,
	})
	if err != nil {
		return chat.SendResult{}, p.sanitizeError(err)
	}
	return mapSendResult(msg), nil
}

// MarkRead marks a message as read on Orkesio.
func (p *Provider) MarkRead(ctx context.Context, inboxExternalID, conversationExternalID, messageExternalID string) error {
	if strings.TrimSpace(messageExternalID) == "" {
		return chat.ErrInvalidInput
	}
	c, err := p.clientForInbox(inboxExternalID)
	if err != nil {
		return p.sanitizeError(err)
	}
	_, _, err = c.Messages.MarkRead(ctx, orkesio.MessageReadParams{
		MessageIDs: []string{messageExternalID},
	})
	if err != nil {
		return p.sanitizeError(err)
	}
	return nil
}

// SendPresence sends a typing, recording, or paused presence indicator on Orkesio.
func (p *Provider) SendPresence(ctx context.Context, inboxExternalID, conversationExternalID string, state chat.PresenceState) error {
	if strings.TrimSpace(conversationExternalID) == "" || !state.Valid() {
		return chat.ErrInvalidInput
	}
	c, err := p.clientForInbox(inboxExternalID)
	if err != nil {
		return p.sanitizeError(err)
	}
	_, err = c.Chats.SendPresence(ctx, orkesio.ChatPresenceParams{
		ChatID: conversationExternalID,
		State:  string(state),
	})
	if err != nil {
		return p.sanitizeError(err)
	}
	return nil
}

// SyncConversations fetches conversations from Orkesio, optionally filtering
// to those updated at or after since.
func (p *Provider) SyncConversations(ctx context.Context, inboxExternalID string, since *time.Time) ([]chat.RemoteConversation, error) {
	c, err := p.clientForInbox(inboxExternalID)
	if err != nil {
		return nil, p.sanitizeError(err)
	}

	var out []chat.RemoteConversation
	for ch, iterErr := range c.Chats.All(ctx, orkesio.ChatListParams{}) {
		if iterErr != nil {
			return nil, p.sanitizeError(iterErr)
		}
		if since != nil && ch.LastMessageAt != nil && ch.LastMessageAt.Before(*since) {
			continue
		}
		out = append(out, mapRemoteConversation(ch))
	}
	return out, nil
}

// SyncMessages fetches messages for a conversation from Orkesio, optionally
// filtering to messages sent after since.
func (p *Provider) SyncMessages(ctx context.Context, inboxExternalID, conversationExternalID string, since *time.Time) ([]chat.RemoteMessage, error) {
	if strings.TrimSpace(conversationExternalID) == "" {
		return nil, chat.ErrInvalidInput
	}
	c, err := p.clientForInbox(inboxExternalID)
	if err != nil {
		return nil, p.sanitizeError(err)
	}

	params := orkesio.MessageListParams{
		ChatID: conversationExternalID,
	}
	if since != nil {
		params.After = since.UTC().Format(time.RFC3339)
	}

	var out []chat.RemoteMessage
	for msg, iterErr := range c.Messages.All(ctx, params) {
		if iterErr != nil {
			return nil, p.sanitizeError(iterErr)
		}
		out = append(out, mapRemoteMessage(msg))
	}
	return out, nil
}

// SyncContacts fetches address-book contacts from Orkesio.
func (p *Provider) SyncContacts(ctx context.Context, inboxExternalID string) ([]chat.RemoteContact, error) {
	c, err := p.clientForInbox(inboxExternalID)
	if err != nil {
		return nil, p.sanitizeError(err)
	}

	var out []chat.RemoteContact
	for ct, iterErr := range c.Contacts.All(ctx, orkesio.ContactListParams{}) {
		if iterErr != nil {
			return nil, p.sanitizeError(iterErr)
		}
		out = append(out, mapRemoteContact(ct))
	}
	return out, nil
}

func (p *Provider) clientForInbox(inboxExternalID string) (*orkesio.Client, error) {
	if strings.TrimSpace(inboxExternalID) == "" {
		return p.client, nil
	}
	return p.client.ForInbox(inboxExternalID)
}

var sensitiveTokenPattern = regexp.MustCompile(`(?i)(token|admintoken|authorization|bearer)([=:\s]+)([^\s&"',;]+)`)

func (p *Provider) sanitizeError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	for _, secret := range p.redactSecrets {
		if secret != "" {
			msg = strings.ReplaceAll(msg, secret, "[REDACTED]")
		}
	}
	msg = sensitiveTokenPattern.ReplaceAllString(msg, "${1}${2}[REDACTED]")
	if msg == err.Error() {
		return err
	}
	return fmt.Errorf("orkesiochat: %s", msg)
}

func mapOutboundMediaKind(kind chat.MessageKind) (string, error) {
	switch kind {
	case chat.KindImage:
		return "image", nil
	case chat.KindAudio:
		return "audio", nil
	case chat.KindVideo:
		return "video", nil
	case chat.KindDocument, "":
		return "document", nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnsupportedMedia, kind)
	}
}

func mapSendResult(msg orkesio.Message) chat.SendResult {
	sentAt := time.Now().UTC()
	if msg.SentAt != nil && !msg.SentAt.IsZero() {
		sentAt = msg.SentAt.UTC()
	}
	return chat.SendResult{
		ExternalID: msg.ID,
		Status:     mapOrkesioStatus(msg.Status),
		SentAt:     sentAt,
	}
}

func mapOrkesioStatus(raw string) chat.MessageStatus {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "queued", "pending", "scheduled":
		return chat.MsgQueued
	case "sent":
		return chat.MsgSent
	case "delivered":
		return chat.MsgDelivered
	case "read", "played":
		return chat.MsgRead
	case "failed":
		return chat.MsgFailed
	default:
		return chat.MsgSent
	}
}

func mapOrkesioKind(raw string) chat.MessageKind {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "text", "":
		return chat.KindText
	case "image", "sticker":
		return chat.KindImage
	case "audio", "voice":
		return chat.KindAudio
	case "video", "video_note":
		return chat.KindVideo
	case "document":
		return chat.KindDocument
	case "story_reply", "story_mention":
		return chat.KindStoryReply
	case "reaction":
		return chat.KindReaction
	default:
		return chat.KindText
	}
}

func mapOrkesioDirection(raw string) chat.MessageDirection {
	if strings.EqualFold(strings.TrimSpace(raw), "out") {
		return chat.DirectionOutbound
	}
	return chat.DirectionInbound
}

func mapRemoteConversation(ch orkesio.Chat) chat.RemoteConversation {
	name := firstNonEmpty(ch.Name, ch.ContactName, ch.PushName, ch.ID)
	avatar := firstNonEmpty(ch.PictureURL, ch.PicturePreviewURL)
	status := chat.StatusOpen
	if ch.Archived {
		status = chat.StatusResolved
	}
	var meta map[string]string
	if ch.Type != "" {
		meta = map[string]string{"chat_type": ch.Type}
	}
	return chat.RemoteConversation{
		ExternalID: ch.ID,
		Participant: chat.Participant{
			ExternalID: ch.ID,
			Name:       name,
			Phone:      ch.Phone,
			Handle:     ch.Username,
			AvatarURL:  avatar,
		},
		Status:        status,
		UnreadCount:   ch.UnreadCount,
		LastMessageAt: ch.LastMessageAt,
		Metadata:      meta,
	}
}

func mapRemoteMessage(msg orkesio.Message) chat.RemoteMessage {
	sentAt := time.Now().UTC()
	if msg.SentAt != nil && !msg.SentAt.IsZero() {
		sentAt = msg.SentAt.UTC()
	}
	kind := mapOrkesioKind(msg.Type)
	body := firstNonEmpty(msg.Text, msg.DisplayText)
	var media *chat.MediaAttachment
	if msg.URL != "" || kind == chat.KindImage || kind == chat.KindAudio || kind == chat.KindVideo || kind == chat.KindDocument {
		if msg.URL != "" {
			media = &chat.MediaAttachment{
				URL:      msg.URL,
				MIMEType: msg.MimeType,
				Filename: msg.Filename,
				Caption:  msg.Text,
				ByteSize: msg.Size,
			}
		}
	}
	senderID := ""
	senderName := ""
	if msg.Author != nil {
		senderID = firstNonEmpty(msg.Author.ID, msg.Author.Phone)
		senderName = firstNonEmpty(msg.Author.Name, msg.Author.Username)
	}
	return chat.RemoteMessage{
		ExternalID:        msg.ID,
		ConversationID:    msg.ChatID,
		Direction:         mapOrkesioDirection(msg.Direction),
		Kind:              kind,
		Status:            mapOrkesioStatus(msg.Status),
		SenderID:          senderID,
		SenderName:        senderName,
		Body:              body,
		Media:             media,
		ReplyToExternalID: msg.ReplyTo,
		SentAt:            sentAt,
	}
}

func mapRemoteContact(ct orkesio.Contact) chat.RemoteContact {
	return chat.RemoteContact{
		ExternalID: ct.ID,
		Name:       firstNonEmpty(ct.Name, ct.PushName, ct.FirstName),
		Phone:      ct.Phone,
		AvatarURL:  ct.PicturePreviewURL,
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
