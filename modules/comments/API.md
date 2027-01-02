# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/comments`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 20 tipo(s), 12 função(ões), 30 método(s), 6 constante(s), 10 variável(is)

## Pacote `comments`

```go
import "github.com/promovaweb/go-sdk/modules/comments"
```

Package comments provides a fail-closed, multi-tenant polymorphic commenting
engine built exclusively on the Go standard library and internal go-sdk
packages.

Features include safe anti-XSS Markdown rendering, threaded replies with
root tracking and reply counts, @username mention extraction, idempotent
reactions, edit history, media attachments with pluggable uploaders,
embedded SQL migrations, an in-memory store, and a *sql.DB store.

### Constantes

- `TopicCommentCreated` = `"comment.created"`: Domain event topics published to runtime/events.Bus.
- `TopicCommentDeleted` = `"comment.deleted"`: Domain event topics published to runtime/events.Bus.
- `TopicCommentMentioned` = `"comment.mentioned"`: Domain event topics published to runtime/events.Bus.
- `TopicCommentReactionChanged` = `"comment.reaction.changed"`: Domain event topics published to runtime/events.Bus.
- `TopicCommentResolved` = `"comment.resolved"`: Domain event topics published to runtime/events.Bus.
- `TopicCommentUpdated` = `"comment.updated"`: Domain event topics published to runtime/events.Bus.

### Variáveis e Erros

- `ErrAttachmentTooLarge`: Sentinel errors returned by the comments package.
- `ErrCommentDeleted`: Sentinel errors returned by the comments package.
- `ErrInvalidAttachment`: Sentinel errors returned by the comments package.
- `ErrInvalidComment`: Sentinel errors returned by the comments package.
- `ErrInvalidReaction`: Sentinel errors returned by the comments package.
- `ErrInvalidTarget`: Sentinel errors returned by the comments package.
- `ErrNilDB`: Sentinel errors returned by the comments package.
- `ErrNotFound`: Sentinel errors returned by the comments package.
- `ErrParentNotFound`: Sentinel errors returned by the comments package.
- `ErrUploaderRequired`: Sentinel errors returned by the comments package.

### Funções

```go
func ExtractMentions(md string) []string
```

- **Parâmetros:** `md string`
- **Retornos:** `[]string`

ExtractMentions parses unique @username mentions from Markdown text,
ignoring fenced code blocks, inline code spans, and email addresses.

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
compatible with infra/db.Migrator.

```go
func RenderMarkdownHTML(md string) string
```

- **Parâmetros:** `md string`
- **Retornos:** `string`

RenderMarkdownHTML renders a safe subset of Markdown into HTML using only the
Go standard library. All raw HTML is escaped to prevent XSS, and link/image
URLs are validated to block dangerous schemes such as javascript:, data:, and
vbscript:.

### Tipos

#### `type Attachment` (struct)

```go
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
```

Attachment represents a media file attached to a comment.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Filename` (`string`) — tag ``json:"filename"``
- `MIMEType` (`string`) — tag ``json:"mime_type"``
- `Kind` (`AttachmentKind`) — tag ``json:"kind"``
- `ByteSize` (`int64`) — tag ``json:"byte_size"``
- `StorageKey` (`string`) — tag ``json:"storage_key,omitempty"``
- `URL` (`string`) — tag ``json:"url,omitempty"``
- `Width` (`int`) — tag ``json:"width,omitempty"``
- `Height` (`int`) — tag ``json:"height,omitempty"``
- `DurationSec` (`int`) — tag ``json:"duration_sec,omitempty"``
- `ChecksumSHA256` (`string`) — tag ``json:"checksum_sha256,omitempty"``

**Métodos:**

```go
func (a Attachment) Validate() error
```

- **Retornos:** `error`

Validate checks that the attachment has required metadata and valid bounds.

#### `type AttachmentKind` (named)

```go
type AttachmentKind string
```

AttachmentKind classifies the media type of an Attachment.

**Métodos:**

```go
func (k AttachmentKind) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether k is a recognized AttachmentKind.

#### `type AttachmentUpload` (struct)

```go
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
```

AttachmentUpload describes a raw file payload to be persisted by an
AttachmentUploader.

**Campos:**

- `Filename` (`string`)
- `MIMEType` (`string`)
- `Kind` (`AttachmentKind`)
- `ByteSize` (`int64`)
- `Width` (`int`)
- `Height` (`int`)
- `DurationSec` (`int`)
- `Body` (`io.Reader`)

#### `type AttachmentUploader` (interface)

```go
type AttachmentUploader interface {
	Upload(ctx context.Context, tenantID string, upload AttachmentUpload) (Attachment, error)
}
```

AttachmentUploader persists uploaded media files and returns the stored
Attachment metadata (such as StorageKey, URL, and ChecksumSHA256).

**Métodos da interface:**

- `Upload` (`func(ctx context.Context, tenantID string, upload AttachmentUpload) (Attachment, error)`)

#### `type Comment` (struct)

```go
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
```

Comment represents a polymorphic, multi-tenant comment with optional thread
hierarchy, Markdown rendering, mentions, reactions, attachments, and edit history.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Target` (`Target`) — tag ``json:"target"``
- `ParentID` (`string`) — tag ``json:"parent_id,omitempty"``
- `RootID` (`string`) — tag ``json:"root_id,omitempty"``
- `AuthorID` (`string`) — tag ``json:"author_id"``
- `AuthorName` (`string`) — tag ``json:"author_name,omitempty"``
- `BodyMarkdown` (`string`) — tag ``json:"body_markdown"``
- `BodyHTML` (`string`) — tag ``json:"body_html"``
- `Attachments` (`[]Attachment`) — tag ``json:"attachments,omitempty"``
- `Mentions` (`[]string`) — tag ``json:"mentions,omitempty"``
- `Reactions` (`[]ReactionSummary`) — tag ``json:"reactions,omitempty"``
- `Internal` (`bool`) — tag ``json:"internal,omitempty"``
- `Pinned` (`bool`) — tag ``json:"pinned,omitempty"``
- `Resolved` (`bool`) — tag ``json:"resolved,omitempty"``
- `EditHistory` (`[]EditRecord`) — tag ``json:"edit_history,omitempty"``
- `ReplyCount` (`int`) — tag ``json:"reply_count"``
- `DeletedAt` (`*time.Time`) — tag ``json:"deleted_at,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (c Comment) Clone() Comment
```

- **Retornos:** `Comment`

Clone returns a deep copy of c so callers cannot mutate internal store state.

#### `type CommentEventPayload` (struct)

```go
type CommentEventPayload struct {
	Comment Comment `json:"comment"`
}
```

CommentEventPayload is published for comment.created, comment.updated,
comment.deleted, and comment.resolved events.

**Campos:**

- `Comment` (`Comment`) — tag ``json:"comment"``

#### `type CreateInput` (struct)

```go
type CreateInput struct {
	Target      Target
	AuthorID    string
	AuthorName  string
	Body        string
	Internal    bool
	Attachments []Attachment
	Uploads     []AttachmentUpload
}
```

CreateInput holds parameters for creating a top-level comment or reply.

**Campos:**

- `Target` (`Target`)
- `AuthorID` (`string`)
- `AuthorName` (`string`)
- `Body` (`string`)
- `Internal` (`bool`)
- `Attachments` (`[]Attachment`)
- `Uploads` (`[]AttachmentUpload`)

#### `type EditInput` (struct)

```go
type EditInput struct {
	Body     string
	EditedBy string
}
```

EditInput holds parameters for editing an existing comment.

**Campos:**

- `Body` (`string`)
- `EditedBy` (`string`)

#### `type EditRecord` (struct)

```go
type EditRecord struct {
	BodyMarkdown string    `json:"body_markdown"`
	BodyHTML     string    `json:"body_html"`
	EditedBy     string    `json:"edited_by,omitempty"`
	EditedAt     time.Time `json:"edited_at"`
}
```

EditRecord captures a historical version of a comment before an edit.

**Campos:**

- `BodyMarkdown` (`string`) — tag ``json:"body_markdown"``
- `BodyHTML` (`string`) — tag ``json:"body_html"``
- `EditedBy` (`string`) — tag ``json:"edited_by,omitempty"``
- `EditedAt` (`time.Time`) — tag ``json:"edited_at"``

#### `type Filter` (struct)

```go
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
```

Filter defines query criteria for listing comments within a tenant.

**Campos:**

- `Target` (`*Target`)
- `ParentID` (`*string`)
- `RootID` (`string`)
- `AuthorID` (`string`)
- `IncludeInternal` (`bool`)
- `IncludeDeleted` (`bool`)
- `OnlyPinned` (`bool`)
- `Resolved` (`*bool`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]map[string]Comment
}
```

MemoryStore is a thread-safe, in-memory Store isolated by TenantID.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an empty MemoryStore.

**Métodos:**

```go
func (s *MemoryStore) AddReaction(_ context.Context, tenantID, commentID, emoji, userID string, _ time.Time) (bool, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `commentID string`, `emoji string`, `userID string`, `_ time.Time`
- **Retornos:** `bool`, `error`

AddReaction idempotently adds userID's emoji reaction to a comment.

```go
func (s *MemoryStore) Create(_ context.Context, c Comment) error
```

- **Parâmetros:** `_ context.Context`, `c Comment`
- **Retornos:** `error`

Create stores a new comment in the tenant partition.

```go
func (s *MemoryStore) Get(_ context.Context, tenantID, id string) (Comment, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Comment`, `error`

Get retrieves a comment by tenantID and id.

```go
func (s *MemoryStore) IncrementReplyCount(_ context.Context, tenantID, id string, delta int) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`, `delta int`
- **Retornos:** `error`

IncrementReplyCount adjusts ReplyCount on a comment by delta.

```go
func (s *MemoryStore) List(_ context.Context, tenantID string, filter Filter) ([]Comment, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter Filter`
- **Retornos:** `[]Comment`, `error`

List returns comments matching filter for tenantID, ordered with pinned
comments first and then by CreatedAt ascending.

```go
func (s *MemoryStore) RemoveReaction(_ context.Context, tenantID, commentID, emoji, userID string) (bool, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `commentID string`, `emoji string`, `userID string`
- **Retornos:** `bool`, `error`

RemoveReaction idempotently removes userID's emoji reaction from a comment.

```go
func (s *MemoryStore) Update(_ context.Context, c Comment) error
```

- **Parâmetros:** `_ context.Context`, `c Comment`
- **Retornos:** `error`

Update replaces an existing comment within its tenant partition.

#### `type MentionEventPayload` (struct)

```go
type MentionEventPayload struct {
	CommentID string   `json:"comment_id"`
	Target    Target   `json:"target"`
	AuthorID  string   `json:"author_id"`
	Mentions  []string `json:"mentions"`
}
```

MentionEventPayload is published for comment.mentioned events.

**Campos:**

- `CommentID` (`string`) — tag ``json:"comment_id"``
- `Target` (`Target`) — tag ``json:"target"``
- `AuthorID` (`string`) — tag ``json:"author_id"``
- `Mentions` (`[]string`) — tag ``json:"mentions"``

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for timestamps.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus attaches a runtime/events.Bus for publishing domain events.

```go
func WithIDGenerator(fn func() string) Option
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `Option`

WithIDGenerator overrides the ID generator for comments and attachments.

```go
func WithMaxAttachmentBytes(maxBytes int64) Option
```

- **Parâmetros:** `maxBytes int64`
- **Retornos:** `Option`

WithMaxAttachmentBytes sets the maximum permitted size in bytes for any
single attachment. Values <= 0 disable the size limit.

```go
func WithUploader(uploader AttachmentUploader) Option
```

- **Parâmetros:** `uploader AttachmentUploader`
- **Retornos:** `Option`

WithUploader configures the AttachmentUploader used for CreateInput.Uploads.

#### `type ReactionEventPayload` (struct)

```go
type ReactionEventPayload struct {
	CommentID string `json:"comment_id"`
	Target    Target `json:"target"`
	UserID    string `json:"user_id"`
	Emoji     string `json:"emoji"`
	Action    string `json:"action"` // "added" or "removed"
}
```

ReactionEventPayload is published for comment.reaction.changed events.

**Campos:**

- `CommentID` (`string`) — tag ``json:"comment_id"``
- `Target` (`Target`) — tag ``json:"target"``
- `UserID` (`string`) — tag ``json:"user_id"``
- `Emoji` (`string`) — tag ``json:"emoji"``
- `Action` (`string`) — tag ``json:"action"``: "added" or "removed"

#### `type ReactionSummary` (struct)

```go
type ReactionSummary struct {
	Emoji string   `json:"emoji"`
	Count int      `json:"count"`
	Users []string `json:"users"`
}
```

ReactionSummary aggregates users who reacted with a given emoji.

**Campos:**

- `Emoji` (`string`) — tag ``json:"emoji"``
- `Count` (`int`) — tag ``json:"count"``
- `Users` (`[]string`) — tag ``json:"users"``

#### `type SQLOption` (named)

```go
type SQLOption func(*SQLStore)
```

SQLOption configures a SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLOption
```

- **Retornos:** `SQLOption`

WithPostgresPlaceholders configures SQLStore to rewrite ? placeholders into
PostgreSQL $1, $2, ... numbered parameters.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implements Store over *sql.DB using standard SQL with zero CGO.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore constructs a SQLStore backed by db.

**Métodos:**

```go
func (s *SQLStore) AddReaction(ctx context.Context, tenantID, commentID, emoji, userID string, now time.Time) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `commentID string`, `emoji string`, `userID string`, `now time.Time`
- **Retornos:** `bool`, `error`

AddReaction idempotently inserts a reaction row.

```go
func (s *SQLStore) Create(ctx context.Context, c Comment) error
```

- **Parâmetros:** `ctx context.Context`, `c Comment`
- **Retornos:** `error`

Create inserts a comment and its attachments into the database.

```go
func (s *SQLStore) Get(ctx context.Context, tenantID, id string) (Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Comment`, `error`

Get fetches a comment along with its attachments, reactions, and edit history.

```go
func (s *SQLStore) IncrementReplyCount(ctx context.Context, tenantID, id string, delta int) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`, `delta int`
- **Retornos:** `error`

IncrementReplyCount updates reply_count atomically for a comment.

```go
func (s *SQLStore) List(ctx context.Context, tenantID string, filter Filter) ([]Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter Filter`
- **Retornos:** `[]Comment`, `error`

List queries comments for tenantID matching filter.

```go
func (s *SQLStore) RemoveReaction(ctx context.Context, tenantID, commentID, emoji, userID string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `commentID string`, `emoji string`, `userID string`
- **Retornos:** `bool`, `error`

RemoveReaction idempotently deletes a reaction row.

```go
func (s *SQLStore) Update(ctx context.Context, c Comment) error
```

- **Parâmetros:** `ctx context.Context`, `c Comment`
- **Retornos:** `error`

Update persists changes to a comment and appends any new edit history records.

#### `type Service` (struct)

```go
type Service struct {
	store              Store
	bus                *events.Bus
	uploader           AttachmentUploader
	maxAttachmentBytes int64
	clock              func() time.Time
	idGen              func() string
	seq                atomic.Uint64
}
```

Service implements fail-closed multi-tenant comment operations.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a new Service backed by store.

**Métodos:**

```go
func (s *Service) AddReaction(ctx context.Context, commentID, emoji, userID string) (Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `commentID string`, `emoji string`, `userID string`
- **Retornos:** `Comment`, `error`

AddReaction idempotently adds an emoji reaction by userID to commentID.

```go
func (s *Service) Create(ctx context.Context, input CreateInput) (Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `input CreateInput`
- **Retornos:** `Comment`, `error`

Create creates a new top-level comment for the tenant in ctx.

```go
func (s *Service) Edit(ctx context.Context, id string, input EditInput) (Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `input EditInput`
- **Retornos:** `Comment`, `error`

Edit updates a comment's body, recording the previous version in EditHistory.

```go
func (s *Service) Get(ctx context.Context, id string) (Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Comment`, `error`

Get returns a comment by id within the tenant in ctx.

```go
func (s *Service) List(ctx context.Context, filter Filter) ([]Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `filter Filter`
- **Retornos:** `[]Comment`, `error`

List returns comments matching filter within the tenant in ctx.

```go
func (s *Service) Pin(ctx context.Context, id string) (Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Comment`, `error`

Pin pins a comment to the top of its target list.

```go
func (s *Service) RemoveReaction(ctx context.Context, commentID, emoji, userID string) (Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `commentID string`, `emoji string`, `userID string`
- **Retornos:** `Comment`, `error`

RemoveReaction idempotently removes an emoji reaction by userID from commentID.

```go
func (s *Service) Reopen(ctx context.Context, id string) (Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Comment`, `error`

Reopen marks a previously resolved comment thread as open again.

```go
func (s *Service) Reply(ctx context.Context, parentID string, input CreateInput) (Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `parentID string`, `input CreateInput`
- **Retornos:** `Comment`, `error`

Reply creates a threaded reply under parentID for the tenant in ctx.

```go
func (s *Service) Resolve(ctx context.Context, id string) (Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Comment`, `error`

Resolve marks a comment thread as resolved and publishes comment.resolved.

```go
func (s *Service) SoftDelete(ctx context.Context, id string) (Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Comment`, `error`

SoftDelete marks a comment as deleted while preserving its thread structure
and replies.

```go
func (s *Service) Unpin(ctx context.Context, id string) (Comment, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Comment`, `error`

Unpin removes the pinned flag from a comment.

#### `type Store` (interface)

```go
type Store interface {
	Create(ctx context.Context, c Comment) error
	Get(ctx context.Context, tenantID, id string) (Comment, error)
	Update(ctx context.Context, c Comment) error
	List(ctx context.Context, tenantID string, filter Filter) ([]Comment, error)
	IncrementReplyCount(ctx context.Context, tenantID, id string, delta int) error
	AddReaction(ctx context.Context, tenantID, commentID, emoji, userID string, now time.Time) (added bool, err error)
	RemoveReaction(ctx context.Context, tenantID, commentID, emoji, userID string) (removed bool, err error)
}
```

Store defines the persistence contract for comments, isolated by tenantID.

**Métodos da interface:**

- `Create` (`func(ctx context.Context, c Comment) error`)
- `Get` (`func(ctx context.Context, tenantID, id string) (Comment, error)`)
- `Update` (`func(ctx context.Context, c Comment) error`)
- `List` (`func(ctx context.Context, tenantID string, filter Filter) ([]Comment, error)`)
- `IncrementReplyCount` (`func(ctx context.Context, tenantID, id string, delta int) error`)
- `AddReaction` (`func(ctx context.Context, tenantID, commentID, emoji, userID string, now time.Time) (added bool, err error)`)
- `RemoveReaction` (`func(ctx context.Context, tenantID, commentID, emoji, userID string) (removed bool, err error)`)

#### `type Target` (struct)

```go
type Target struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}
```

Target identifies the polymorphic entity to which a comment belongs
(for example, Type="task", ID="task-42").

**Campos:**

- `Type` (`string`) — tag ``json:"type"``
- `ID` (`string`) — tag ``json:"id"``

**Métodos:**

```go
func (t Target) Validate() error
```

- **Retornos:** `error`

Validate checks that both Type and ID are non-empty.

