package comments

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"time"
)

// Domain event topics published to runtime/events.Bus.
const (
	TopicCommentCreated         = "comment.created"
	TopicCommentUpdated         = "comment.updated"
	TopicCommentDeleted         = "comment.deleted"
	TopicCommentMentioned       = "comment.mentioned"
	TopicCommentReactionChanged = "comment.reaction.changed"
	TopicCommentResolved        = "comment.resolved"
)

// Sentinel errors returned by the comments package.
var (
	ErrNotFound           = errors.New("comments: comment not found")
	ErrParentNotFound     = errors.New("comments: parent comment not found")
	ErrInvalidTarget      = errors.New("comments: invalid target")
	ErrInvalidComment     = errors.New("comments: invalid comment")
	ErrInvalidReaction    = errors.New("comments: invalid reaction")
	ErrInvalidAttachment  = errors.New("comments: invalid attachment")
	ErrAttachmentTooLarge = errors.New("comments: attachment exceeds maximum allowed size")
	ErrCommentDeleted     = errors.New("comments: comment is deleted")
	ErrUploaderRequired   = errors.New("comments: attachment uploader is not configured")
	ErrNilDB              = errors.New("comments: nil sql.DB")
)

// Target identifies the polymorphic entity to which a comment belongs
// (for example, Type="task", ID="task-42").
type Target struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// Validate checks that both Type and ID are non-empty.
func (t Target) Validate() error {
	if strings.TrimSpace(t.Type) == "" || strings.TrimSpace(t.ID) == "" {
		return ErrInvalidTarget
	}
	return nil
}

// AttachmentKind classifies the media type of an Attachment.
type AttachmentKind string

const (
	AttachmentImage    AttachmentKind = "image"
	AttachmentAudio    AttachmentKind = "audio"
	AttachmentVideo    AttachmentKind = "video"
	AttachmentDocument AttachmentKind = "document"
)

// Valid reports whether k is a recognized AttachmentKind.
func (k AttachmentKind) Valid() bool {
	switch k {
	case AttachmentImage, AttachmentAudio, AttachmentVideo, AttachmentDocument:
		return true
	default:
		return false
	}
}

// Attachment represents a media file attached to a comment.
type Attachment struct {
	ID             string         `json:"id"`
	Filename       string         `json:"filename"`
	MIMEType       string         `json:"mime_type"`
	Kind           AttachmentKind `json:"kind"`
	ByteSize       int64          `json:"byte_size"`
	StorageKey     string         `json:"storage_key,omitempty"`
	URL            string         `json:"url,omitempty"`
	Width          int            `json:"width,omitempty"`
	Height         int            `json:"height,omitempty"`
	DurationSec    int            `json:"duration_sec,omitempty"`
	ChecksumSHA256 string         `json:"checksum_sha256,omitempty"`
}

// Validate checks that the attachment has required metadata and valid bounds.
func (a Attachment) Validate() error {
	if strings.TrimSpace(a.Filename) == "" {
		return ErrInvalidAttachment
	}
	if strings.TrimSpace(a.MIMEType) == "" {
		return ErrInvalidAttachment
	}
	if !a.Kind.Valid() {
		return ErrInvalidAttachment
	}
	if a.ByteSize < 0 {
		return ErrInvalidAttachment
	}
	return nil
}

// AttachmentUpload describes a raw file payload to be persisted by an
// AttachmentUploader.
type AttachmentUpload struct {
	Filename    string
	MIMEType    string
	Kind        AttachmentKind
	ByteSize    int64
	Width       int
	Height      int
	DurationSec int
	Body        io.Reader
}

// AttachmentUploader persists uploaded media files and returns the stored
// Attachment metadata (such as StorageKey, URL, and ChecksumSHA256).
type AttachmentUploader interface {
	Upload(ctx context.Context, tenantID string, upload AttachmentUpload) (Attachment, error)
}

// EditRecord captures a historical version of a comment before an edit.
type EditRecord struct {
	BodyMarkdown string    `json:"body_markdown"`
	BodyHTML     string    `json:"body_html"`
	EditedBy     string    `json:"edited_by,omitempty"`
	EditedAt     time.Time `json:"edited_at"`
}

// ReactionSummary aggregates users who reacted with a given emoji.
type ReactionSummary struct {
	Emoji string   `json:"emoji"`
	Count int      `json:"count"`
	Users []string `json:"users"`
}

// Comment represents a polymorphic, multi-tenant comment with optional thread
// hierarchy, Markdown rendering, mentions, reactions, attachments, and edit history.
type Comment struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	Target       Target            `json:"target"`
	ParentID     string            `json:"parent_id,omitempty"`
	RootID       string            `json:"root_id,omitempty"`
	AuthorID     string            `json:"author_id"`
	AuthorName   string            `json:"author_name,omitempty"`
	BodyMarkdown string            `json:"body_markdown"`
	BodyHTML     string            `json:"body_html"`
	Attachments  []Attachment      `json:"attachments,omitempty"`
	Mentions     []string          `json:"mentions,omitempty"`
	Reactions    []ReactionSummary `json:"reactions,omitempty"`
	Internal     bool              `json:"internal,omitempty"`
	Pinned       bool              `json:"pinned,omitempty"`
	Resolved     bool              `json:"resolved,omitempty"`
	EditHistory  []EditRecord      `json:"edit_history,omitempty"`
	ReplyCount   int               `json:"reply_count"`
	DeletedAt    *time.Time        `json:"deleted_at,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// Clone returns a deep copy of c so callers cannot mutate internal store state.
func (c Comment) Clone() Comment {
	cp := c
	if c.Attachments != nil {
		cp.Attachments = slices.Clone(c.Attachments)
	}
	if c.Mentions != nil {
		cp.Mentions = slices.Clone(c.Mentions)
	}
	if c.Reactions != nil {
		cp.Reactions = make([]ReactionSummary, len(c.Reactions))
		for i, r := range c.Reactions {
			cp.Reactions[i] = ReactionSummary{
				Emoji: r.Emoji,
				Count: r.Count,
				Users: slices.Clone(r.Users),
			}
		}
	}
	if c.EditHistory != nil {
		cp.EditHistory = slices.Clone(c.EditHistory)
	}
	if c.DeletedAt != nil {
		t := *c.DeletedAt
		cp.DeletedAt = &t
	}
	return cp
}

// Filter defines query criteria for listing comments within a tenant.
type Filter struct {
	Target          *Target
	ParentID        *string
	RootID          string
	AuthorID        string
	IncludeInternal bool
	IncludeDeleted  bool
	OnlyPinned      bool
	Resolved        *bool
	Limit           int
	Offset          int
}

// CreateInput holds parameters for creating a top-level comment or reply.
type CreateInput struct {
	Target      Target
	AuthorID    string
	AuthorName  string
	Body        string
	Internal    bool
	Attachments []Attachment
	Uploads     []AttachmentUpload
}

// EditInput holds parameters for editing an existing comment.
type EditInput struct {
	Body     string
	EditedBy string
}

// Event payloads published on runtime/events.Bus.

// CommentEventPayload is published for comment.created, comment.updated,
// comment.deleted, and comment.resolved events.
type CommentEventPayload struct {
	Comment Comment `json:"comment"`
}

// MentionEventPayload is published for comment.mentioned events.
type MentionEventPayload struct {
	CommentID string   `json:"comment_id"`
	Target    Target   `json:"target"`
	AuthorID  string   `json:"author_id"`
	Mentions  []string `json:"mentions"`
}

// ReactionEventPayload is published for comment.reaction.changed events.
type ReactionEventPayload struct {
	CommentID string `json:"comment_id"`
	Target    Target `json:"target"`
	UserID    string `json:"user_id"`
	Emoji     string `json:"emoji"`
	Action    string `json:"action"` // "added" or "removed"
}
