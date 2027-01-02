package orkesiochat

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/chat"
)

// SyncReport summarizes the result of an inbox synchronization run.
type SyncReport struct {
	ContactsSynced      int
	ConversationsSynced int
	MessagesSynced      int
	Errors              []string
}

// Syncer performs initial and incremental idempotent synchronization from
// Orkesio into a chat.Service.
type Syncer struct {
	service  *chat.Service
	provider *Provider
}

// NewSyncer creates a new Syncer coordinating chat.Service and an Orkesio Provider.
func NewSyncer(svc *chat.Service, provider *Provider) *Syncer {
	return &Syncer{
		service:  svc,
		provider: provider,
	}
}

// SyncInbox synchronizes contacts, conversations, and messages for inboxID
// from Orkesio into the chat.Service in an idempotent, tenant-isolated manner.
// When since is non-nil, only conversations and messages at or after since
// are fetched.
func (s *Syncer) SyncInbox(ctx context.Context, inboxID string, since *time.Time) (SyncReport, error) {
	var report SyncReport
	if _, err := tenant.Require(ctx); err != nil {
		return report, err
	}
	if s.service == nil {
		return report, ErrNilService
	}
	if s.provider == nil {
		return report, ErrNilClient
	}
	if strings.TrimSpace(inboxID) == "" {
		return report, chat.ErrInvalidInput
	}

	inbox, err := s.service.GetInbox(ctx, inboxID)
	if err != nil {
		return report, err
	}

	// 1. Sync contacts to enrich conversation participants.
	contactsByID := make(map[string]chat.RemoteContact)
	remoteContacts, err := s.provider.SyncContacts(ctx, inbox.ExternalID)
	if err != nil {
		report.Errors = append(report.Errors, fmt.Sprintf("contacts: %v", err))
	} else {
		for _, rc := range remoteContacts {
			if rc.ExternalID != "" {
				contactsByID[rc.ExternalID] = rc
			}
			report.ContactsSynced++
		}
	}

	// 2. Sync conversations.
	remoteConvs, err := s.provider.SyncConversations(ctx, inbox.ExternalID, since)
	if err != nil {
		return report, err
	}

	for _, rc := range remoteConvs {
		participant := rc.Participant
		if ct, ok := contactsByID[rc.ExternalID]; ok {
			if participant.Name == "" || participant.Name == rc.ExternalID {
				participant.Name = firstNonEmpty(ct.Name, participant.Name)
			}
			if participant.Phone == "" {
				participant.Phone = ct.Phone
			}
			if participant.Handle == "" {
				participant.Handle = ct.Handle
			}
			if participant.AvatarURL == "" {
				participant.AvatarURL = ct.AvatarURL
			}
		}

		conv, _, err := s.service.UpsertConversation(ctx, chat.Conversation{
			InboxID:       inbox.ID,
			Channel:       inbox.Channel,
			ExternalID:    rc.ExternalID,
			Participant:   participant,
			Status:        rc.Status,
			UnreadCount:   rc.UnreadCount,
			LastMessageAt: rc.LastMessageAt,
			Metadata:      rc.Metadata,
		})
		if err != nil {
			report.Errors = append(report.Errors, fmt.Sprintf("conversation %s: %v", rc.ExternalID, err))
			continue
		}
		report.ConversationsSynced++

		// 3. Sync messages for this conversation idempotently.
		remoteMsgs, err := s.provider.SyncMessages(ctx, inbox.ExternalID, rc.ExternalID, since)
		if err != nil {
			report.Errors = append(report.Errors, fmt.Sprintf("messages %s: %v", rc.ExternalID, err))
			continue
		}

		for _, rm := range remoteMsgs {
			if rm.Direction == chat.DirectionOutbound {
				// Outbound messages are already dispatched; do not re-send via SendMessage.
				continue
			}
			_, created, err := s.service.ReceiveMessage(ctx, chat.Message{
				ConversationID:    conv.ID,
				ExternalID:        rm.ExternalID,
				Kind:              rm.Kind,
				Status:            rm.Status,
				SenderID:          rm.SenderID,
				SenderName:        rm.SenderName,
				Body:              rm.Body,
				Media:             rm.Media,
				ReplyToExternalID: rm.ReplyToExternalID,
				Metadata:          rm.Metadata,
				SentAt:            rm.SentAt,
			})
			if err != nil {
				report.Errors = append(report.Errors, fmt.Sprintf("message %s: %v", rm.ExternalID, err))
				continue
			}
			if created {
				report.MessagesSynced++
			}
		}
	}

	return report, nil
}
