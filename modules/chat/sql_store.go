package chat

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// SQLOption configures a SQLStore created with NewSQLStore.
type SQLOption func(*SQLStore)

// WithPostgresPlaceholders configures SQLStore to use PostgreSQL-style ($1, $2, ...)
// query placeholders instead of the default ? placeholders.
func WithPostgresPlaceholders() SQLOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implements Store and SuiteStore on top of *sql.DB using only
// database/sql (zero CGO, compatible with PostgreSQL and SQLite).
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// Ensure SQLStore implements SuiteStore.
var _ SuiteStore = (*SQLStore)(nil)

// NewSQLStore creates a new SQLStore backed by db.
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error) {
	if db == nil {
		return nil, ErrNilDB
	}
	s := &SQLStore{db: db}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s, nil
}

func (s *SQLStore) rebind(query string) string {
	if !s.postgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			fmt.Fprintf(&b, "$%d", idx)
			idx++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

func marshalJSONString(v any, fallback string) (string, error) {
	if v == nil {
		return fallback, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	if string(b) == "null" {
		return fallback, nil
	}
	return string(b), nil
}

func nullTimeToPtr(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time.UTC()
	return &t
}

func ptrToNullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t.UTC(), Valid: true}
}

// CreateInbox stores a new inbox, enforcing ExternalID uniqueness per tenant and channel.
func (s *SQLStore) CreateInbox(ctx context.Context, inbox Inbox) (Inbox, error) {
	if inbox.ExternalID != "" {
		if _, err := s.GetInboxByExternalID(ctx, inbox.TenantID, inbox.Channel, inbox.ExternalID); err == nil {
			return Inbox{}, ErrDuplicateExternalID
		} else if !errors.Is(err, ErrNotFound) {
			return Inbox{}, err
		}
	}
	metaJSON, err := marshalJSONString(inbox.Metadata, "{}")
	if err != nil {
		return Inbox{}, err
	}
	q := s.rebind(`
		INSERT INTO chat_inboxes (id, tenant_id, name, channel, provider_name, external_id, metadata_json, active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	_, err = s.db.ExecContext(ctx, q,
		inbox.ID, inbox.TenantID, inbox.Name, string(inbox.Channel), inbox.ProviderName,
		inbox.ExternalID, metaJSON, inbox.Active, inbox.CreatedAt.UTC(), inbox.UpdatedAt.UTC(),
	)
	if err != nil {
		return Inbox{}, err
	}
	return inbox.Clone(), nil
}

func scanInbox(row interface{ Scan(dest ...any) error }) (Inbox, error) {
	var in Inbox
	var ch, metaJSON string
	if err := row.Scan(
		&in.ID, &in.TenantID, &in.Name, &ch, &in.ProviderName,
		&in.ExternalID, &metaJSON, &in.Active, &in.CreatedAt, &in.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Inbox{}, ErrNotFound
		}
		return Inbox{}, err
	}
	in.Channel = ChannelKind(ch)
	if metaJSON != "" && metaJSON != "{}" {
		_ = json.Unmarshal([]byte(metaJSON), &in.Metadata)
	}
	return in, nil
}

// GetInbox retrieves an inbox by ID within tenantID.
func (s *SQLStore) GetInbox(ctx context.Context, tenantID, id string) (Inbox, error) {
	q := s.rebind(`
		SELECT id, tenant_id, name, channel, provider_name, external_id, metadata_json, active, created_at, updated_at
		FROM chat_inboxes WHERE tenant_id = ? AND id = ?
	`)
	return scanInbox(s.db.QueryRowContext(ctx, q, tenantID, id))
}

// GetInboxByExternalID retrieves an inbox by channel and external ID within tenantID.
func (s *SQLStore) GetInboxByExternalID(ctx context.Context, tenantID string, channel ChannelKind, externalID string) (Inbox, error) {
	q := s.rebind(`
		SELECT id, tenant_id, name, channel, provider_name, external_id, metadata_json, active, created_at, updated_at
		FROM chat_inboxes WHERE tenant_id = ? AND channel = ? AND external_id = ?
	`)
	return scanInbox(s.db.QueryRowContext(ctx, q, tenantID, string(channel), externalID))
}

// ListInboxes returns all inboxes for tenantID sorted by CreatedAt ascending.
func (s *SQLStore) ListInboxes(ctx context.Context, tenantID string) ([]Inbox, error) {
	q := s.rebind(`
		SELECT id, tenant_id, name, channel, provider_name, external_id, metadata_json, active, created_at, updated_at
		FROM chat_inboxes WHERE tenant_id = ? ORDER BY created_at ASC, id ASC
	`)
	rows, err := s.db.QueryContext(ctx, q, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Inbox
	for rows.Next() {
		in, err := scanInbox(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, in)
	}
	return out, rows.Err()
}

func scanConversation(row interface{ Scan(dest ...any) error }) (Conversation, error) {
	var c Conversation
	var ch, status, assigneeKind, partJSON, watchersJSON, sentimentJSON, tagsJSON, metaJSON string
	var lastMsgAt, firstRespAt, resolvedAt sql.NullTime
	if err := row.Scan(
		&c.ID, &c.TenantID, &c.InboxID, &ch, &c.ExternalID, &c.ContactID,
		&partJSON, &status, &c.AssigneeID, &assigneeKind, &watchersJSON,
		&c.UnreadCount, &c.LastMessagePreview, &lastMsgAt, &firstRespAt, &resolvedAt,
		&c.SLABreached, &sentimentJSON, &tagsJSON, &metaJSON, &c.CreatedAt, &c.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Conversation{}, ErrNotFound
		}
		return Conversation{}, err
	}
	c.Channel = ChannelKind(ch)
	c.Status = ConversationStatus(status)
	c.AssigneeKind = AssigneeKind(assigneeKind)
	c.LastMessageAt = nullTimeToPtr(lastMsgAt)
	c.FirstResponseAt = nullTimeToPtr(firstRespAt)
	c.ResolvedAt = nullTimeToPtr(resolvedAt)
	if partJSON != "" {
		_ = json.Unmarshal([]byte(partJSON), &c.Participant)
	}
	if watchersJSON != "" && watchersJSON != "[]" {
		_ = json.Unmarshal([]byte(watchersJSON), &c.Watchers)
	}
	if sentimentJSON != "" {
		var sr SentimentResult
		if err := json.Unmarshal([]byte(sentimentJSON), &sr); err == nil {
			c.Sentiment = &sr
		}
	}
	if tagsJSON != "" && tagsJSON != "[]" {
		_ = json.Unmarshal([]byte(tagsJSON), &c.Tags)
	}
	if metaJSON != "" && metaJSON != "{}" {
		_ = json.Unmarshal([]byte(metaJSON), &c.Metadata)
	}
	return c, nil
}

const selectConversationCols = `
	id, tenant_id, inbox_id, channel, external_id, contact_id,
	participant_json, status, assignee_id, assignee_kind, watchers_json,
	unread_count, last_message_preview, last_message_at, first_response_at, resolved_at,
	sla_breached, sentiment_json, tags_json, metadata_json, created_at, updated_at
`

// UpsertConversation inserts or updates a conversation keyed by (InboxID, ExternalID).
func (s *SQLStore) UpsertConversation(ctx context.Context, conv Conversation) (Conversation, bool, error) {
	existing, err := s.GetConversationByExternalID(ctx, conv.TenantID, conv.InboxID, conv.ExternalID)
	if err == nil {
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
		if conv.AssigneeKind != "" {
			existing.AssigneeKind = conv.AssigneeKind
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
		updated, uerr := s.UpdateConversation(ctx, existing)
		return updated, false, uerr
	} else if !errors.Is(err, ErrNotFound) {
		return Conversation{}, false, err
	}

	partJSON, _ := marshalJSONString(conv.Participant, "{}")
	watchersJSON, _ := marshalJSONString(conv.Watchers, "[]")
	sentimentJSON := ""
	if conv.Sentiment != nil {
		sentimentJSON, _ = marshalJSONString(conv.Sentiment, "")
	}
	tagsJSON, _ := marshalJSONString(conv.Tags, "[]")
	metaJSON, _ := marshalJSONString(conv.Metadata, "{}")

	q := s.rebind(`
		INSERT INTO chat_conversations (` + selectConversationCols + `)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	_, err = s.db.ExecContext(ctx, q,
		conv.ID, conv.TenantID, conv.InboxID, string(conv.Channel), conv.ExternalID, conv.ContactID,
		partJSON, string(conv.Status), conv.AssigneeID, string(conv.AssigneeKind), watchersJSON,
		conv.UnreadCount, conv.LastMessagePreview, ptrToNullTime(conv.LastMessageAt),
		ptrToNullTime(conv.FirstResponseAt), ptrToNullTime(conv.ResolvedAt),
		conv.SLABreached, sentimentJSON, tagsJSON, metaJSON, conv.CreatedAt.UTC(), conv.UpdatedAt.UTC(),
	)
	if err != nil {
		return Conversation{}, false, err
	}
	return conv.Clone(), true, nil
}

// GetConversation retrieves a conversation by ID within tenantID.
func (s *SQLStore) GetConversation(ctx context.Context, tenantID, id string) (Conversation, error) {
	q := s.rebind(`SELECT ` + selectConversationCols + ` FROM chat_conversations WHERE tenant_id = ? AND id = ?`)
	return scanConversation(s.db.QueryRowContext(ctx, q, tenantID, id))
}

// GetConversationByExternalID retrieves a conversation by inboxID and externalID.
func (s *SQLStore) GetConversationByExternalID(ctx context.Context, tenantID, inboxID, externalID string) (Conversation, error) {
	q := s.rebind(`SELECT ` + selectConversationCols + ` FROM chat_conversations WHERE tenant_id = ? AND inbox_id = ? AND external_id = ?`)
	return scanConversation(s.db.QueryRowContext(ctx, q, tenantID, inboxID, externalID))
}

// UpdateConversation replaces an existing conversation within tenantID.
func (s *SQLStore) UpdateConversation(ctx context.Context, conv Conversation) (Conversation, error) {
	partJSON, _ := marshalJSONString(conv.Participant, "{}")
	watchersJSON, _ := marshalJSONString(conv.Watchers, "[]")
	sentimentJSON := ""
	if conv.Sentiment != nil {
		sentimentJSON, _ = marshalJSONString(conv.Sentiment, "")
	}
	tagsJSON, _ := marshalJSONString(conv.Tags, "[]")
	metaJSON, _ := marshalJSONString(conv.Metadata, "{}")

	q := s.rebind(`
		UPDATE chat_conversations
		SET contact_id = ?, participant_json = ?, status = ?, assignee_id = ?, assignee_kind = ?,
		    watchers_json = ?, unread_count = ?, last_message_preview = ?, last_message_at = ?,
		    first_response_at = ?, resolved_at = ?, sla_breached = ?, sentiment_json = ?,
		    tags_json = ?, metadata_json = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?
	`)
	res, err := s.db.ExecContext(ctx, q,
		conv.ContactID, partJSON, string(conv.Status), conv.AssigneeID, string(conv.AssigneeKind),
		watchersJSON, conv.UnreadCount, conv.LastMessagePreview, ptrToNullTime(conv.LastMessageAt),
		ptrToNullTime(conv.FirstResponseAt), ptrToNullTime(conv.ResolvedAt), conv.SLABreached,
		sentimentJSON, tagsJSON, metaJSON, conv.UpdatedAt.UTC(),
		conv.TenantID, conv.ID,
	)
	if err != nil {
		return Conversation{}, err
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return Conversation{}, ErrNotFound
	}
	return conv.Clone(), nil
}

// ListConversations filters, sorts (most recent activity first), and paginates conversations.
func (s *SQLStore) ListConversations(ctx context.Context, tenantID string, filter ConversationFilter) ([]Conversation, string, error) {
	q := s.rebind(`SELECT ` + selectConversationCols + ` FROM chat_conversations WHERE tenant_id = ?`)
	rows, err := s.db.QueryContext(ctx, q, tenantID)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	search := strings.ToLower(strings.TrimSpace(filter.Search))
	var matched []Conversation
	for rows.Next() {
		conv, err := scanConversation(rows)
		if err != nil {
			return nil, "", err
		}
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
		matched = append(matched, conv)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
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

const selectMessageCols = `
	id, tenant_id, conversation_id, inbox_id, channel, external_id,
	direction, kind, status, sender_id, sender_name, body, media_json,
	reply_to_external_id, internal, metadata_json, compacted, compacted_summary_id,
	edited_at, deleted_at, sent_at, created_at
`

func scanMessage(row interface{ Scan(dest ...any) error }) (Message, error) {
	var m Message
	var ch, dir, kind, status, mediaJSON, metaJSON string
	var editedAt, deletedAt sql.NullTime
	if err := row.Scan(
		&m.ID, &m.TenantID, &m.ConversationID, &m.InboxID, &ch, &m.ExternalID,
		&dir, &kind, &status, &m.SenderID, &m.SenderName, &m.Body, &mediaJSON,
		&m.ReplyToExternalID, &m.Internal, &metaJSON, &m.Compacted, &m.CompactedSummaryID,
		&editedAt, &deletedAt, &m.SentAt, &m.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Message{}, ErrNotFound
		}
		return Message{}, err
	}
	m.Channel = ChannelKind(ch)
	m.Direction = MessageDirection(dir)
	m.Kind = MessageKind(kind)
	m.Status = MessageStatus(status)
	m.EditedAt = nullTimeToPtr(editedAt)
	m.DeletedAt = nullTimeToPtr(deletedAt)
	if mediaJSON != "" {
		var ma MediaAttachment
		if err := json.Unmarshal([]byte(mediaJSON), &ma); err == nil {
			m.Media = &ma
		}
	}
	if metaJSON != "" && metaJSON != "{}" {
		_ = json.Unmarshal([]byte(metaJSON), &m.Metadata)
	}
	return m, nil
}

// SaveMessage persists a message idempotently by (ConversationID, ExternalID).
func (s *SQLStore) SaveMessage(ctx context.Context, msg Message) (Message, bool, error) {
	if msg.ExternalID != "" {
		if existing, err := s.GetMessageByExternalID(ctx, msg.TenantID, msg.ConversationID, msg.ExternalID); err == nil {
			return existing, false, nil
		} else if !errors.Is(err, ErrNotFound) {
			return Message{}, false, err
		}
	}
	mediaJSON := ""
	if msg.Media != nil {
		mediaJSON, _ = marshalJSONString(msg.Media, "")
	}
	metaJSON, _ := marshalJSONString(msg.Metadata, "{}")
	q := s.rebind(`
		INSERT INTO chat_messages (` + selectMessageCols + `)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	_, err := s.db.ExecContext(ctx, q,
		msg.ID, msg.TenantID, msg.ConversationID, msg.InboxID, string(msg.Channel), msg.ExternalID,
		string(msg.Direction), string(msg.Kind), string(msg.Status), msg.SenderID, msg.SenderName,
		msg.Body, mediaJSON, msg.ReplyToExternalID, msg.Internal, metaJSON,
		msg.Compacted, msg.CompactedSummaryID, ptrToNullTime(msg.EditedAt), ptrToNullTime(msg.DeletedAt),
		msg.SentAt.UTC(), msg.CreatedAt.UTC(),
	)
	if err != nil {
		return Message{}, false, err
	}
	return msg.Clone(), true, nil
}

// GetMessage retrieves a message by ID within tenantID.
func (s *SQLStore) GetMessage(ctx context.Context, tenantID, id string) (Message, error) {
	q := s.rebind(`SELECT ` + selectMessageCols + ` FROM chat_messages WHERE tenant_id = ? AND id = ?`)
	return scanMessage(s.db.QueryRowContext(ctx, q, tenantID, id))
}

// GetMessageByExternalID retrieves a message by conversationID and externalID.
func (s *SQLStore) GetMessageByExternalID(ctx context.Context, tenantID, conversationID, externalID string) (Message, error) {
	q := s.rebind(`SELECT ` + selectMessageCols + ` FROM chat_messages WHERE tenant_id = ? AND conversation_id = ? AND external_id = ?`)
	return scanMessage(s.db.QueryRowContext(ctx, q, tenantID, conversationID, externalID))
}

// UpdateMessageStatus updates the delivery status of a message within tenantID.
func (s *SQLStore) UpdateMessageStatus(ctx context.Context, tenantID, id string, status MessageStatus) (Message, error) {
	q := s.rebind(`UPDATE chat_messages SET status = ? WHERE tenant_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, q, string(status), tenantID, id)
	if err != nil {
		return Message{}, err
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return Message{}, ErrNotFound
	}
	return s.GetMessage(ctx, tenantID, id)
}

// UpdateMessage replaces mutable fields of a message within tenantID.
func (s *SQLStore) UpdateMessage(ctx context.Context, msg Message) (Message, error) {
	metaJSON, _ := marshalJSONString(msg.Metadata, "{}")
	q := s.rebind(`
		UPDATE chat_messages
		SET body = ?, status = ?, metadata_json = ?, compacted = ?, compacted_summary_id = ?,
		    edited_at = ?, deleted_at = ?
		WHERE tenant_id = ? AND id = ?
	`)
	res, err := s.db.ExecContext(ctx, q,
		msg.Body, string(msg.Status), metaJSON, msg.Compacted, msg.CompactedSummaryID,
		ptrToNullTime(msg.EditedAt), ptrToNullTime(msg.DeletedAt),
		msg.TenantID, msg.ID,
	)
	if err != nil {
		return Message{}, err
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return Message{}, ErrNotFound
	}
	return msg.Clone(), nil
}

// ListMessages returns messages in chronological order for conversationID.
func (s *SQLStore) ListMessages(ctx context.Context, tenantID, conversationID string, filter MessageFilter) ([]Message, error) {
	q := s.rebind(`
		SELECT ` + selectMessageCols + `
		FROM chat_messages WHERE tenant_id = ? AND conversation_id = ?
		ORDER BY created_at ASC, id ASC
	`)
	rows, err := s.db.QueryContext(ctx, q, tenantID, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var all []Message
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, nil
	}
	end := len(all)
	if filter.BeforeID != "" {
		found := false
		for i, m := range all {
			if m.ID == filter.BeforeID {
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
	return all[start:end], nil
}

// SearchMessages searches messages within tenantID by substring query and filter.
func (s *SQLStore) SearchMessages(ctx context.Context, tenantID, query string, filter MessageSearchFilter) ([]Message, error) {
	q := s.rebind(`SELECT ` + selectMessageCols + ` FROM chat_messages WHERE tenant_id = ?`)
	rows, err := s.db.QueryContext(ctx, q, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	needle := strings.ToLower(strings.TrimSpace(query))
	var out []Message
	for rows.Next() {
		msg, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		if !filter.IncludeDeleted && msg.DeletedAt != nil {
			continue
		}
		if !filter.IncludeInternal && msg.Internal {
			continue
		}
		if filter.ConversationID != "" && msg.ConversationID != filter.ConversationID {
			continue
		}
		if filter.InboxID != "" && msg.InboxID != filter.InboxID {
			continue
		}
		if filter.Channel != "" && msg.Channel != filter.Channel {
			continue
		}
		if filter.SenderID != "" && msg.SenderID != filter.SenderID {
			continue
		}
		if filter.Kind != "" && msg.Kind != filter.Kind {
			continue
		}
		if needle != "" {
			bodyMatch := strings.Contains(strings.ToLower(msg.Body), needle)
			captionMatch := msg.Media != nil && strings.Contains(strings.ToLower(msg.Media.Caption), needle)
			filenameMatch := msg.Media != nil && strings.Contains(strings.ToLower(msg.Media.Filename), needle)
			if !bodyMatch && !captionMatch && !filenameMatch {
				continue
			}
		}
		out = append(out, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].SentAt.Equal(out[j].SentAt) {
			return out[i].SentAt.After(out[j].SentAt)
		}
		return out[i].ID < out[j].ID
	})
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

// AddReaction inserts a reaction idempotently by (TenantID, MessageID, Emoji, ActorID).
func (s *SQLStore) AddReaction(ctx context.Context, r Reaction) (Reaction, bool, error) {
	checkQ := s.rebind(`
		SELECT id, tenant_id, conversation_id, message_id, emoji, actor_id, created_at
		FROM chat_reactions WHERE tenant_id = ? AND message_id = ? AND emoji = ? AND actor_id = ?
	`)
	var existing Reaction
	err := s.db.QueryRowContext(ctx, checkQ, r.TenantID, r.MessageID, r.Emoji, r.ActorID).Scan(
		&existing.ID, &existing.TenantID, &existing.ConversationID, &existing.MessageID,
		&existing.Emoji, &existing.ActorID, &existing.CreatedAt,
	)
	if err == nil {
		return existing, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Reaction{}, false, err
	}
	insQ := s.rebind(`
		INSERT INTO chat_reactions (id, tenant_id, conversation_id, message_id, emoji, actor_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`)
	_, err = s.db.ExecContext(ctx, insQ,
		r.ID, r.TenantID, r.ConversationID, r.MessageID, r.Emoji, r.ActorID, r.CreatedAt.UTC(),
	)
	if err != nil {
		return Reaction{}, false, err
	}
	return r, true, nil
}

// RemoveReaction removes a reaction idempotently.
func (s *SQLStore) RemoveReaction(ctx context.Context, tenantID, messageID, emoji, actorID string) error {
	q := s.rebind(`DELETE FROM chat_reactions WHERE tenant_id = ? AND message_id = ? AND emoji = ? AND actor_id = ?`)
	_, err := s.db.ExecContext(ctx, q, tenantID, messageID, emoji, actorID)
	return err
}

// ListReactions returns all reactions for a message sorted by CreatedAt ascending.
func (s *SQLStore) ListReactions(ctx context.Context, tenantID, messageID string) ([]Reaction, error) {
	q := s.rebind(`
		SELECT id, tenant_id, conversation_id, message_id, emoji, actor_id, created_at
		FROM chat_reactions WHERE tenant_id = ? AND message_id = ? ORDER BY created_at ASC, id ASC
	`)
	rows, err := s.db.QueryContext(ctx, q, tenantID, messageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Reaction
	for rows.Next() {
		var r Reaction
		if err := rows.Scan(&r.ID, &r.TenantID, &r.ConversationID, &r.MessageID, &r.Emoji, &r.ActorID, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SaveAssignment stores an assignment audit record.
func (s *SQLStore) SaveAssignment(ctx context.Context, rec AssignmentRecord) (AssignmentRecord, error) {
	q := s.rebind(`
		INSERT INTO chat_assignments (id, tenant_id, conversation_id, from_assignee_id, from_assignee_kind, to_assignee_id, to_assignee_kind, actor_id, reason, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	_, err := s.db.ExecContext(ctx, q,
		rec.ID, rec.TenantID, rec.ConversationID, rec.FromAssigneeID, string(rec.FromAssigneeKind),
		rec.ToAssigneeID, string(rec.ToAssigneeKind), rec.ActorID, rec.Reason, rec.CreatedAt.UTC(),
	)
	if err != nil {
		return AssignmentRecord{}, err
	}
	return rec, nil
}

// ListAssignments returns assignment history for a conversation in chronological order.
func (s *SQLStore) ListAssignments(ctx context.Context, tenantID, conversationID string) ([]AssignmentRecord, error) {
	q := s.rebind(`
		SELECT id, tenant_id, conversation_id, from_assignee_id, from_assignee_kind, to_assignee_id, to_assignee_kind, actor_id, reason, created_at
		FROM chat_assignments WHERE tenant_id = ? AND conversation_id = ? ORDER BY created_at ASC, id ASC
	`)
	rows, err := s.db.QueryContext(ctx, q, tenantID, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AssignmentRecord
	for rows.Next() {
		var rec AssignmentRecord
		var fromKind, toKind string
		if err := rows.Scan(
			&rec.ID, &rec.TenantID, &rec.ConversationID, &rec.FromAssigneeID, &fromKind,
			&rec.ToAssigneeID, &toKind, &rec.ActorID, &rec.Reason, &rec.CreatedAt,
		); err != nil {
			return nil, err
		}
		rec.FromAssigneeKind = AssigneeKind(fromKind)
		rec.ToAssigneeKind = AssigneeKind(toKind)
		out = append(out, rec)
	}
	return out, rows.Err()
}

// SaveSummary stores a conversation summary or compaction record.
func (s *SQLStore) SaveSummary(ctx context.Context, summary ConversationSummary) (ConversationSummary, error) {
	kpJSON, _ := marshalJSONString(summary.KeyPoints, "[]")
	aiJSON, _ := marshalJSONString(summary.ActionItems, "[]")
	q := s.rebind(`
		INSERT INTO chat_summaries (id, tenant_id, conversation_id, summary, key_points_json, action_items_json, period_start, period_end, message_count, compacted, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	_, err := s.db.ExecContext(ctx, q,
		summary.ID, summary.TenantID, summary.ConversationID, summary.Summary, kpJSON, aiJSON,
		summary.PeriodStart.UTC(), summary.PeriodEnd.UTC(), summary.MessageCount, summary.Compacted, summary.CreatedAt.UTC(),
	)
	if err != nil {
		return ConversationSummary{}, err
	}
	return summary.Clone(), nil
}

// ListSummaries returns summaries for a conversation in chronological order.
func (s *SQLStore) ListSummaries(ctx context.Context, tenantID, conversationID string) ([]ConversationSummary, error) {
	q := s.rebind(`
		SELECT id, tenant_id, conversation_id, summary, key_points_json, action_items_json, period_start, period_end, message_count, compacted, created_at
		FROM chat_summaries WHERE tenant_id = ? AND conversation_id = ? ORDER BY created_at ASC, id ASC
	`)
	rows, err := s.db.QueryContext(ctx, q, tenantID, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ConversationSummary
	for rows.Next() {
		var sm ConversationSummary
		var kpJSON, aiJSON string
		if err := rows.Scan(
			&sm.ID, &sm.TenantID, &sm.ConversationID, &sm.Summary, &kpJSON, &aiJSON,
			&sm.PeriodStart, &sm.PeriodEnd, &sm.MessageCount, &sm.Compacted, &sm.CreatedAt,
		); err != nil {
			return nil, err
		}
		if kpJSON != "" && kpJSON != "[]" {
			_ = json.Unmarshal([]byte(kpJSON), &sm.KeyPoints)
		}
		if aiJSON != "" && aiJSON != "[]" {
			_ = json.Unmarshal([]byte(aiJSON), &sm.ActionItems)
		}
		out = append(out, sm)
	}
	return out, rows.Err()
}

// CreateCannedResponse stores a new canned response with unique shortcut per tenant.
func (s *SQLStore) CreateCannedResponse(ctx context.Context, cr CannedResponse) (CannedResponse, error) {
	if _, err := s.GetCannedResponseByShortcut(ctx, cr.TenantID, cr.Shortcut); err == nil {
		return CannedResponse{}, ErrDuplicateShortcut
	} else if !errors.Is(err, ErrNotFound) {
		return CannedResponse{}, err
	}
	tagsJSON, _ := marshalJSONString(cr.Tags, "[]")
	q := s.rebind(`
		INSERT INTO chat_canned_responses (id, tenant_id, shortcut, title, body, tags_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	_, err := s.db.ExecContext(ctx, q,
		cr.ID, cr.TenantID, strings.ToLower(cr.Shortcut), cr.Title, cr.Body, tagsJSON,
		cr.CreatedAt.UTC(), cr.UpdatedAt.UTC(),
	)
	if err != nil {
		return CannedResponse{}, err
	}
	return cr.Clone(), nil
}

func scanCannedResponse(row interface{ Scan(dest ...any) error }) (CannedResponse, error) {
	var cr CannedResponse
	var tagsJSON string
	if err := row.Scan(&cr.ID, &cr.TenantID, &cr.Shortcut, &cr.Title, &cr.Body, &tagsJSON, &cr.CreatedAt, &cr.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CannedResponse{}, ErrNotFound
		}
		return CannedResponse{}, err
	}
	if tagsJSON != "" && tagsJSON != "[]" {
		_ = json.Unmarshal([]byte(tagsJSON), &cr.Tags)
	}
	return cr, nil
}

// GetCannedResponse retrieves a canned response by ID.
func (s *SQLStore) GetCannedResponse(ctx context.Context, tenantID, id string) (CannedResponse, error) {
	q := s.rebind(`SELECT id, tenant_id, shortcut, title, body, tags_json, created_at, updated_at FROM chat_canned_responses WHERE tenant_id = ? AND id = ?`)
	return scanCannedResponse(s.db.QueryRowContext(ctx, q, tenantID, id))
}

// GetCannedResponseByShortcut retrieves a canned response by shortcut.
func (s *SQLStore) GetCannedResponseByShortcut(ctx context.Context, tenantID, shortcut string) (CannedResponse, error) {
	q := s.rebind(`SELECT id, tenant_id, shortcut, title, body, tags_json, created_at, updated_at FROM chat_canned_responses WHERE tenant_id = ? AND shortcut = ?`)
	return scanCannedResponse(s.db.QueryRowContext(ctx, q, tenantID, strings.ToLower(shortcut)))
}

// UpdateCannedResponse updates an existing canned response.
func (s *SQLStore) UpdateCannedResponse(ctx context.Context, cr CannedResponse) (CannedResponse, error) {
	tagsJSON, _ := marshalJSONString(cr.Tags, "[]")
	q := s.rebind(`
		UPDATE chat_canned_responses
		SET shortcut = ?, title = ?, body = ?, tags_json = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?
	`)
	res, err := s.db.ExecContext(ctx, q,
		strings.ToLower(cr.Shortcut), cr.Title, cr.Body, tagsJSON, cr.UpdatedAt.UTC(),
		cr.TenantID, cr.ID,
	)
	if err != nil {
		return CannedResponse{}, err
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return CannedResponse{}, ErrNotFound
	}
	return cr.Clone(), nil
}

// DeleteCannedResponse deletes a canned response by ID.
func (s *SQLStore) DeleteCannedResponse(ctx context.Context, tenantID, id string) error {
	q := s.rebind(`DELETE FROM chat_canned_responses WHERE tenant_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, q, tenantID, id)
	if err != nil {
		return err
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return ErrNotFound
	}
	return nil
}

// ListCannedResponses returns all canned responses for tenantID sorted by shortcut.
func (s *SQLStore) ListCannedResponses(ctx context.Context, tenantID string) ([]CannedResponse, error) {
	q := s.rebind(`SELECT id, tenant_id, shortcut, title, body, tags_json, created_at, updated_at FROM chat_canned_responses WHERE tenant_id = ? ORDER BY shortcut ASC`)
	rows, err := s.db.QueryContext(ctx, q, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CannedResponse
	for rows.Next() {
		cr, err := scanCannedResponse(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, cr)
	}
	return out, rows.Err()
}

// SaveRating stores or updates the CSAT rating for a conversation.
func (s *SQLStore) SaveRating(ctx context.Context, r Rating) (Rating, error) {
	updQ := s.rebind(`
		UPDATE chat_ratings SET score = ?, comment = ?, actor_id = ?, created_at = ?
		WHERE tenant_id = ? AND conversation_id = ?
	`)
	res, err := s.db.ExecContext(ctx, updQ, r.Score, r.Comment, r.ActorID, r.CreatedAt.UTC(), r.TenantID, r.ConversationID)
	if err != nil {
		return Rating{}, err
	}
	if rows, err := res.RowsAffected(); err == nil && rows > 0 {
		return r, nil
	}
	insQ := s.rebind(`
		INSERT INTO chat_ratings (id, tenant_id, conversation_id, score, comment, actor_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`)
	_, err = s.db.ExecContext(ctx, insQ, r.ID, r.TenantID, r.ConversationID, r.Score, r.Comment, r.ActorID, r.CreatedAt.UTC())
	if err != nil {
		return Rating{}, err
	}
	return r, nil
}

// GetRating retrieves the CSAT rating for a conversation.
func (s *SQLStore) GetRating(ctx context.Context, tenantID, conversationID string) (Rating, error) {
	q := s.rebind(`SELECT id, tenant_id, conversation_id, score, comment, actor_id, created_at FROM chat_ratings WHERE tenant_id = ? AND conversation_id = ?`)
	var r Rating
	if err := s.db.QueryRowContext(ctx, q, tenantID, conversationID).Scan(
		&r.ID, &r.TenantID, &r.ConversationID, &r.Score, &r.Comment, &r.ActorID, &r.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Rating{}, ErrNotFound
		}
		return Rating{}, err
	}
	return r, nil
}

// ListRatings returns ratings created within [from, to] (if non-zero).
func (s *SQLStore) ListRatings(ctx context.Context, tenantID string, from, to time.Time) ([]Rating, error) {
	q := s.rebind(`SELECT id, tenant_id, conversation_id, score, comment, actor_id, created_at FROM chat_ratings WHERE tenant_id = ?`)
	rows, err := s.db.QueryContext(ctx, q, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Rating
	for rows.Next() {
		var r Rating
		if err := rows.Scan(&r.ID, &r.TenantID, &r.ConversationID, &r.Score, &r.Comment, &r.ActorID, &r.CreatedAt); err != nil {
			return nil, err
		}
		if !from.IsZero() && r.CreatedAt.Before(from) {
			continue
		}
		if !to.IsZero() && r.CreatedAt.After(to) {
			continue
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
