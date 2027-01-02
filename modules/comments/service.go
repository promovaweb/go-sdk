package comments

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

const defaultMaxAttachmentBytes int64 = 25 * 1024 * 1024 // 25 MiB

// Option configures a Service.
type Option func(*Service)

// WithEventBus attaches a runtime/events.Bus for publishing domain events.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithUploader configures the AttachmentUploader used for CreateInput.Uploads.
func WithUploader(uploader AttachmentUploader) Option {
	return func(s *Service) {
		s.uploader = uploader
	}
}

// WithMaxAttachmentBytes sets the maximum permitted size in bytes for any
// single attachment. Values <= 0 disable the size limit.
func WithMaxAttachmentBytes(maxBytes int64) Option {
	return func(s *Service) {
		s.maxAttachmentBytes = maxBytes
	}
}

// WithClock overrides the clock used for timestamps.
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.clock = fn
		}
	}
}

// WithIDGenerator overrides the ID generator for comments and attachments.
func WithIDGenerator(fn func() string) Option {
	return func(s *Service) {
		if fn != nil {
			s.idGen = fn
		}
	}
}

// Service implements fail-closed multi-tenant comment operations.
type Service struct {
	store              Store
	bus                *events.Bus
	uploader           AttachmentUploader
	maxAttachmentBytes int64
	clock              func() time.Time
	idGen              func() string
	seq                atomic.Uint64
}

// NewService creates a new Service backed by store.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	svc := &Service{
		store:              store,
		maxAttachmentBytes: defaultMaxAttachmentBytes,
		clock:              func() time.Time { return time.Now().UTC() },
	}
	svc.idGen = func() string {
		return fmt.Sprintf("cmt-%d", svc.seq.Add(1))
	}
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc
}

// Create creates a new top-level comment for the tenant in ctx.
func (s *Service) Create(ctx context.Context, input CreateInput) (Comment, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Comment{}, err
	}
	if err := input.Target.Validate(); err != nil {
		return Comment{}, err
	}
	return s.createComment(ctx, tenantID, "", "", input)
}

// Reply creates a threaded reply under parentID for the tenant in ctx.
func (s *Service) Reply(ctx context.Context, parentID string, input CreateInput) (Comment, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Comment{}, err
	}
	if strings.TrimSpace(parentID) == "" {
		return Comment{}, ErrParentNotFound
	}

	parent, err := s.store.Get(ctx, tenantID, parentID)
	if err != nil {
		if err == ErrNotFound {
			return Comment{}, ErrParentNotFound
		}
		return Comment{}, err
	}
	if parent.DeletedAt != nil {
		return Comment{}, ErrCommentDeleted
	}

	if strings.TrimSpace(input.Target.Type) == "" && strings.TrimSpace(input.Target.ID) == "" {
		input.Target = parent.Target
	} else if err := input.Target.Validate(); err != nil {
		return Comment{}, err
	}

	rootID := parent.RootID
	if rootID == "" {
		rootID = parent.ID
	}

	c, err := s.createComment(ctx, tenantID, parent.ID, rootID, input)
	if err != nil {
		return Comment{}, err
	}

	if err := s.store.IncrementReplyCount(ctx, tenantID, parent.ID, 1); err != nil {
		return Comment{}, err
	}
	if rootID != parent.ID {
		if err := s.store.IncrementReplyCount(ctx, tenantID, rootID, 1); err != nil {
			return Comment{}, err
		}
	}
	return c, nil
}

func (s *Service) createComment(ctx context.Context, tenantID, parentID, rootID string, input CreateInput) (Comment, error) {
	body := strings.TrimSpace(input.Body)
	if body == "" && len(input.Attachments) == 0 && len(input.Uploads) == 0 {
		return Comment{}, ErrInvalidComment
	}

	authorID, authorName := resolveAuthor(ctx, input.AuthorID, input.AuthorName)
	if authorID == "" {
		return Comment{}, ErrInvalidComment
	}

	attachments, err := s.processAttachments(ctx, tenantID, input.Attachments, input.Uploads)
	if err != nil {
		return Comment{}, err
	}

	now := s.clock()
	c := Comment{
		ID:           s.idGen(),
		TenantID:     tenantID,
		Target:       input.Target,
		ParentID:     parentID,
		RootID:       rootID,
		AuthorID:     authorID,
		AuthorName:   authorName,
		BodyMarkdown: input.Body,
		BodyHTML:     RenderMarkdownHTML(input.Body),
		Attachments:  attachments,
		Mentions:     ExtractMentions(input.Body),
		Internal:     input.Internal,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.store.Create(ctx, c); err != nil {
		return Comment{}, err
	}

	s.publish(ctx, TopicCommentCreated, CommentEventPayload{Comment: c})
	if len(c.Mentions) > 0 {
		s.publish(ctx, TopicCommentMentioned, MentionEventPayload{
			CommentID: c.ID,
			Target:    c.Target,
			AuthorID:  c.AuthorID,
			Mentions:  slices.Clone(c.Mentions),
		})
	}
	return c.Clone(), nil
}

// Get returns a comment by id within the tenant in ctx.
func (s *Service) Get(ctx context.Context, id string) (Comment, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Comment{}, err
	}
	return s.store.Get(ctx, tenantID, id)
}

// List returns comments matching filter within the tenant in ctx.
func (s *Service) List(ctx context.Context, filter Filter) ([]Comment, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.List(ctx, tenantID, filter)
}

// Edit updates a comment's body, recording the previous version in EditHistory.
func (s *Service) Edit(ctx context.Context, id string, input EditInput) (Comment, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Comment{}, err
	}
	if strings.TrimSpace(input.Body) == "" {
		return Comment{}, ErrInvalidComment
	}

	c, err := s.store.Get(ctx, tenantID, id)
	if err != nil {
		return Comment{}, err
	}
	if c.DeletedAt != nil {
		return Comment{}, ErrCommentDeleted
	}

	editedBy := strings.TrimSpace(input.EditedBy)
	if editedBy == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			editedBy = actor.ID
		} else {
			editedBy = c.AuthorID
		}
	}

	now := s.clock()
	c.EditHistory = append(c.EditHistory, EditRecord{
		BodyMarkdown: c.BodyMarkdown,
		BodyHTML:     c.BodyHTML,
		EditedBy:     editedBy,
		EditedAt:     now,
	})

	prevMentions := c.Mentions
	c.BodyMarkdown = input.Body
	c.BodyHTML = RenderMarkdownHTML(input.Body)
	c.Mentions = ExtractMentions(input.Body)
	c.UpdatedAt = now

	if err := s.store.Update(ctx, c); err != nil {
		return Comment{}, err
	}

	s.publish(ctx, TopicCommentUpdated, CommentEventPayload{Comment: c})

	var newMentions []string
	for _, m := range c.Mentions {
		if !slices.Contains(prevMentions, m) {
			newMentions = append(newMentions, m)
		}
	}
	if len(newMentions) > 0 {
		s.publish(ctx, TopicCommentMentioned, MentionEventPayload{
			CommentID: c.ID,
			Target:    c.Target,
			AuthorID:  editedBy,
			Mentions:  newMentions,
		})
	}

	return c.Clone(), nil
}

// SoftDelete marks a comment as deleted while preserving its thread structure
// and replies.
func (s *Service) SoftDelete(ctx context.Context, id string) (Comment, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Comment{}, err
	}

	c, err := s.store.Get(ctx, tenantID, id)
	if err != nil {
		return Comment{}, err
	}
	if c.DeletedAt != nil {
		return c.Clone(), nil
	}

	now := s.clock()
	c.DeletedAt = &now
	c.BodyMarkdown = ""
	c.BodyHTML = ""
	c.UpdatedAt = now

	if err := s.store.Update(ctx, c); err != nil {
		return Comment{}, err
	}

	s.publish(ctx, TopicCommentDeleted, CommentEventPayload{Comment: c})
	return c.Clone(), nil
}

// AddReaction idempotently adds an emoji reaction by userID to commentID.
func (s *Service) AddReaction(ctx context.Context, commentID, emoji, userID string) (Comment, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Comment{}, err
	}
	emoji = strings.TrimSpace(emoji)
	userID = strings.TrimSpace(userID)
	if userID == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			userID = actor.ID
		}
	}
	if emoji == "" || userID == "" {
		return Comment{}, ErrInvalidReaction
	}

	c, err := s.store.Get(ctx, tenantID, commentID)
	if err != nil {
		return Comment{}, err
	}
	if c.DeletedAt != nil {
		return Comment{}, ErrCommentDeleted
	}

	added, err := s.store.AddReaction(ctx, tenantID, commentID, emoji, userID, s.clock())
	if err != nil {
		return Comment{}, err
	}

	updated, err := s.store.Get(ctx, tenantID, commentID)
	if err != nil {
		return Comment{}, err
	}
	if added {
		s.publish(ctx, TopicCommentReactionChanged, ReactionEventPayload{
			CommentID: updated.ID,
			Target:    updated.Target,
			UserID:    userID,
			Emoji:     emoji,
			Action:    "added",
		})
	}
	return updated, nil
}

// RemoveReaction idempotently removes an emoji reaction by userID from commentID.
func (s *Service) RemoveReaction(ctx context.Context, commentID, emoji, userID string) (Comment, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Comment{}, err
	}
	emoji = strings.TrimSpace(emoji)
	userID = strings.TrimSpace(userID)
	if userID == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			userID = actor.ID
		}
	}
	if emoji == "" || userID == "" {
		return Comment{}, ErrInvalidReaction
	}

	removed, err := s.store.RemoveReaction(ctx, tenantID, commentID, emoji, userID)
	if err != nil {
		return Comment{}, err
	}

	updated, err := s.store.Get(ctx, tenantID, commentID)
	if err != nil {
		return Comment{}, err
	}
	if removed {
		s.publish(ctx, TopicCommentReactionChanged, ReactionEventPayload{
			CommentID: updated.ID,
			Target:    updated.Target,
			UserID:    userID,
			Emoji:     emoji,
			Action:    "removed",
		})
	}
	return updated, nil
}

// Pin pins a comment to the top of its target list.
func (s *Service) Pin(ctx context.Context, id string) (Comment, error) {
	return s.setPinned(ctx, id, true)
}

// Unpin removes the pinned flag from a comment.
func (s *Service) Unpin(ctx context.Context, id string) (Comment, error) {
	return s.setPinned(ctx, id, false)
}

func (s *Service) setPinned(ctx context.Context, id string, pinned bool) (Comment, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Comment{}, err
	}
	c, err := s.store.Get(ctx, tenantID, id)
	if err != nil {
		return Comment{}, err
	}
	if c.DeletedAt != nil {
		return Comment{}, ErrCommentDeleted
	}
	c.Pinned = pinned
	c.UpdatedAt = s.clock()
	if err := s.store.Update(ctx, c); err != nil {
		return Comment{}, err
	}
	s.publish(ctx, TopicCommentUpdated, CommentEventPayload{Comment: c})
	return c.Clone(), nil
}

// Resolve marks a comment thread as resolved and publishes comment.resolved.
func (s *Service) Resolve(ctx context.Context, id string) (Comment, error) {
	return s.setResolved(ctx, id, true)
}

// Reopen marks a previously resolved comment thread as open again.
func (s *Service) Reopen(ctx context.Context, id string) (Comment, error) {
	return s.setResolved(ctx, id, false)
}

func (s *Service) setResolved(ctx context.Context, id string, resolved bool) (Comment, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Comment{}, err
	}
	c, err := s.store.Get(ctx, tenantID, id)
	if err != nil {
		return Comment{}, err
	}
	if c.DeletedAt != nil {
		return Comment{}, ErrCommentDeleted
	}
	c.Resolved = resolved
	c.UpdatedAt = s.clock()
	if err := s.store.Update(ctx, c); err != nil {
		return Comment{}, err
	}
	if resolved {
		s.publish(ctx, TopicCommentResolved, CommentEventPayload{Comment: c})
	} else {
		s.publish(ctx, TopicCommentUpdated, CommentEventPayload{Comment: c})
	}
	return c.Clone(), nil
}

func (s *Service) processAttachments(ctx context.Context, tenantID string, direct []Attachment, uploads []AttachmentUpload) ([]Attachment, error) {
	total := len(direct) + len(uploads)
	if total == 0 {
		return nil, nil
	}

	out := make([]Attachment, 0, total)
	for _, a := range direct {
		if err := a.Validate(); err != nil {
			return nil, err
		}
		if s.maxAttachmentBytes > 0 && a.ByteSize > s.maxAttachmentBytes {
			return nil, ErrAttachmentTooLarge
		}
		if a.ID == "" {
			a.ID = s.idGen()
		}
		out = append(out, a)
	}

	if len(uploads) > 0 {
		if s.uploader == nil {
			return nil, ErrUploaderRequired
		}
		for _, u := range uploads {
			if strings.TrimSpace(u.Filename) == "" || strings.TrimSpace(u.MIMEType) == "" || !u.Kind.Valid() || u.ByteSize < 0 {
				return nil, ErrInvalidAttachment
			}
			if s.maxAttachmentBytes > 0 && u.ByteSize > s.maxAttachmentBytes {
				return nil, ErrAttachmentTooLarge
			}
			stored, err := s.uploader.Upload(ctx, tenantID, u)
			if err != nil {
				return nil, err
			}
			if stored.ID == "" {
				stored.ID = s.idGen()
			}
			if s.maxAttachmentBytes > 0 && stored.ByteSize > s.maxAttachmentBytes {
				return nil, ErrAttachmentTooLarge
			}
			if err := stored.Validate(); err != nil {
				return nil, err
			}
			out = append(out, stored)
		}
	}
	return out, nil
}

func resolveAuthor(ctx context.Context, authorID, authorName string) (string, string) {
	id := strings.TrimSpace(authorID)
	name := strings.TrimSpace(authorName)
	if id == "" || name == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			if id == "" {
				id = actor.ID
			}
			if name == "" {
				name = actor.Name
			}
		}
	}
	return id, name
}

func (s *Service) publish(ctx context.Context, topic string, payload any) {
	if s.bus == nil {
		return
	}
	_, _ = s.bus.Publish(ctx, topic, payload)
}
