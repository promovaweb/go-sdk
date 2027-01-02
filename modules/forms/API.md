# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/forms`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 26 tipo(s), 11 função(ões), 44 método(s), 5 constante(s), 6 variável(is)

## Pacote `forms`

```go
import "github.com/promovaweb/go-sdk/modules/forms"
```

Package forms provides fail-closed multi-tenant dynamic forms, multi-step
surveys, NPS/CSAT questionnaires, quizzes with automatic scoring, and lead
capture with conditional field visibility (ShowWhen), honeypot anti-spam,
idempotent submissions, CSV export, runtime event emission, and SQL
persistence without CGO.

### Constantes

- `TopicFormClosed` = `"forms.form.closed"`: Event topics emitted on runtime/events.Bus.
- `TopicFormCreated` = `"forms.form.created"`: Event topics emitted on runtime/events.Bus.
- `TopicFormPublished` = `"forms.form.published"`: Event topics emitted on runtime/events.Bus.
- `TopicFormUpdated` = `"forms.form.updated"`: Event topics emitted on runtime/events.Bus.
- `TopicSubmissionCreated` = `"forms.submission.created"`: Event topics emitted on runtime/events.Bus.

### Variáveis e Erros

- `ErrDuplicateSubmission`: Sentinel errors returned by the forms package.
- `ErrFormClosed`: Sentinel errors returned by the forms package.
- `ErrMaxSubmissionsReached`: Sentinel errors returned by the forms package.
- `ErrNilDB`: Sentinel errors returned by the forms package.
- `ErrNotFound`: Sentinel errors returned by the forms package.
- `ErrValidation`: Sentinel errors returned by the forms package.

### Funções

```go
func IsFieldVisible(field FormField, answers map[string]any) bool
```

- **Parâmetros:** `field FormField`, `answers map[string]any`
- **Retornos:** `bool`

IsFieldVisible evaluates whether field should be displayed given current answers.

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns the embedded filesystem containing SQL migrations for
modules/forms, ready for use with infra/db.Migrator.

### Tipos

#### `type AttachmentUpload` (struct)

```go
type AttachmentUpload struct {
	FieldKey    string
	Filename    string
	ContentType string
	Size        int64
	Reader      io.Reader
}
```

AttachmentUpload represents an incoming file attachment to upload via AttachmentUploader.

**Campos:**

- `FieldKey` (`string`)
- `Filename` (`string`)
- `ContentType` (`string`)
- `Size` (`int64`)
- `Reader` (`io.Reader`)

#### `type AttachmentUploader` (interface)

```go
type AttachmentUploader interface {
	UploadFormAttachment(ctx context.Context, tenantID, formID string, file AttachmentUpload) (UploadedAttachment, error)
}
```

AttachmentUploader uploads file attachments (pluggable into modules/medialibrary).

**Métodos da interface:**

- `UploadFormAttachment` (`func(ctx context.Context, tenantID, formID string, file AttachmentUpload) (UploadedAttachment, error)`)

#### `type AttachmentUploaderFunc` (named)

```go
type AttachmentUploaderFunc func(ctx context.Context, tenantID, formID string, file AttachmentUpload) (UploadedAttachment, error)
```

AttachmentUploaderFunc adapts a function into an AttachmentUploader.

**Métodos:**

```go
func (fn AttachmentUploaderFunc) UploadFormAttachment(ctx context.Context, tenantID, formID string, file AttachmentUpload) (UploadedAttachment, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `formID string`, `file AttachmentUpload`
- **Retornos:** `UploadedAttachment`, `error`

UploadFormAttachment implements AttachmentUploader.

#### `type ConditionOperator` (named)

```go
type ConditionOperator string
```

ConditionOperator defines comparison operators used by ShowCondition.

**Métodos:**

```go
func (o ConditionOperator) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether the condition operator is supported.

#### `type CreateFormInput` (struct)

```go
type CreateFormInput struct {
	Slug            string
	Title           string
	Description     string
	Status          FormStatus
	Steps           []FormStep
	Fields          []FormField
	MaxSubmissions  int64
	OpensAt         *time.Time
	ClosesAt        *time.Time
	RequireAuth     bool
	HoneypotField   string
	RedirectURL     string
	ThankYouMessage string
	Metadata        map[string]string
}
```

CreateFormInput defines parameters for creating a new Form.

**Campos:**

- `Slug` (`string`)
- `Title` (`string`)
- `Description` (`string`)
- `Status` (`FormStatus`)
- `Steps` (`[]FormStep`)
- `Fields` (`[]FormField`)
- `MaxSubmissions` (`int64`)
- `OpensAt` (`*time.Time`)
- `ClosesAt` (`*time.Time`)
- `RequireAuth` (`bool`)
- `HoneypotField` (`string`)
- `RedirectURL` (`string`)
- `ThankYouMessage` (`string`)
- `Metadata` (`map[string]string`)

#### `type FieldType` (named)

```go
type FieldType string
```

FieldType defines the supported input types for a FormField.

**Métodos:**

```go
func (t FieldType) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether the field type is supported.

#### `type Form` (struct)

```go
type Form struct {
	ID              string            `json:"id"`
	TenantID        string            `json:"tenant_id"`
	Slug            string            `json:"slug"`
	Title           string            `json:"title"`
	Description     string            `json:"description,omitempty"`
	Status          FormStatus        `json:"status"`
	Steps           []FormStep        `json:"steps,omitempty"`
	Fields          []FormField       `json:"fields"`
	MaxSubmissions  int64             `json:"max_submissions,omitempty"`
	OpensAt         *time.Time        `json:"opens_at,omitempty"`
	ClosesAt        *time.Time        `json:"closes_at,omitempty"`
	RequireAuth     bool              `json:"require_auth,omitempty"`
	HoneypotField   string            `json:"honeypot_field,omitempty"`
	RedirectURL     string            `json:"redirect_url,omitempty"`
	ThankYouMessage string            `json:"thank_you_message,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
	CreatedBy       string            `json:"created_by,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}
```

Form represents a dynamic form, survey, quiz, or lead capture definition.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Slug` (`string`) — tag ``json:"slug"``
- `Title` (`string`) — tag ``json:"title"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Status` (`FormStatus`) — tag ``json:"status"``
- `Steps` (`[]FormStep`) — tag ``json:"steps,omitempty"``
- `Fields` (`[]FormField`) — tag ``json:"fields"``
- `MaxSubmissions` (`int64`) — tag ``json:"max_submissions,omitempty"``
- `OpensAt` (`*time.Time`) — tag ``json:"opens_at,omitempty"``
- `ClosesAt` (`*time.Time`) — tag ``json:"closes_at,omitempty"``
- `RequireAuth` (`bool`) — tag ``json:"require_auth,omitempty"``
- `HoneypotField` (`string`) — tag ``json:"honeypot_field,omitempty"``
- `RedirectURL` (`string`) — tag ``json:"redirect_url,omitempty"``
- `ThankYouMessage` (`string`) — tag ``json:"thank_you_message,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedBy` (`string`) — tag ``json:"created_by,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (f Form) Clone() Form
```

- **Retornos:** `Form`

Clone returns a deep defensive copy of Form.

#### `type FormAnalytics` (struct)

```go
type FormAnalytics struct {
	TotalSubmissions int64                       `json:"total_submissions"`
	SpamSubmissions  int64                       `json:"spam_submissions"`
	CompletionRate   float64                     `json:"completion_rate"`
	OptionCounts     map[string]map[string]int64 `json:"option_counts"`
	NPSScore         *int64                      `json:"nps_score,omitempty"`
	NPSPromoters     int64                       `json:"nps_promoters"`
	NPSPassives      int64                       `json:"nps_passives"`
	NPSDetractors    int64                       `json:"nps_detractors"`
	AvgRating        float64                     `json:"avg_rating"`
	AvgScore         float64                     `json:"avg_score"`
}
```

FormAnalytics aggregates response metrics, option distributions, NPS, ratings, and quiz scores.

**Campos:**

- `TotalSubmissions` (`int64`) — tag ``json:"total_submissions"``
- `SpamSubmissions` (`int64`) — tag ``json:"spam_submissions"``
- `CompletionRate` (`float64`) — tag ``json:"completion_rate"``
- `OptionCounts` (`map[string]map[string]int64`) — tag ``json:"option_counts"``
- `NPSScore` (`*int64`) — tag ``json:"nps_score,omitempty"``
- `NPSPromoters` (`int64`) — tag ``json:"nps_promoters"``
- `NPSPassives` (`int64`) — tag ``json:"nps_passives"``
- `NPSDetractors` (`int64`) — tag ``json:"nps_detractors"``
- `AvgRating` (`float64`) — tag ``json:"avg_rating"``
- `AvgScore` (`float64`) — tag ``json:"avg_score"``

#### `type FormField` (struct)

```go
type FormField struct {
	Key         string           `json:"key"`
	Label       string           `json:"label"`
	Type        FieldType        `json:"type"`
	Step        int              `json:"step,omitempty"`
	Required    bool             `json:"required,omitempty"`
	Options     []string         `json:"options,omitempty"`
	ScoreMap    map[string]int64 `json:"score_map,omitempty"`
	ShowWhen    *ShowCondition   `json:"show_when,omitempty"`
	Placeholder string           `json:"placeholder,omitempty"`
	Regex       string           `json:"regex,omitempty"`
}
```

FormField defines a single field within a dynamic Form.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `Label` (`string`) — tag ``json:"label"``
- `Type` (`FieldType`) — tag ``json:"type"``
- `Step` (`int`) — tag ``json:"step,omitempty"``
- `Required` (`bool`) — tag ``json:"required,omitempty"``
- `Options` (`[]string`) — tag ``json:"options,omitempty"``
- `ScoreMap` (`map[string]int64`) — tag ``json:"score_map,omitempty"``
- `ShowWhen` (`*ShowCondition`) — tag ``json:"show_when,omitempty"``
- `Placeholder` (`string`) — tag ``json:"placeholder,omitempty"``
- `Regex` (`string`) — tag ``json:"regex,omitempty"``

**Métodos:**

```go
func (f FormField) Clone() FormField
```

- **Retornos:** `FormField`

Clone returns a deep copy of FormField.

#### `type FormStatus` (named)

```go
type FormStatus string
```

FormStatus represents the lifecycle state of a Form.

**Métodos:**

```go
func (s FormStatus) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether the form status is valid.

#### `type FormStep` (struct)

```go
type FormStep struct {
	Step        int    `json:"step"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}
```

FormStep optionally describes metadata for a step in a multi-step form.

**Campos:**

- `Step` (`int`) — tag ``json:"step"``
- `Title` (`string`) — tag ``json:"title"``
- `Description` (`string`) — tag ``json:"description,omitempty"``

#### `type ListFormsFilter` (struct)

```go
type ListFormsFilter struct {
	Status FormStatus
	Query  string
	Limit  int
	Offset int
}
```

ListFormsFilter filters forms within a tenant.

**Campos:**

- `Status` (`FormStatus`)
- `Query` (`string`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type ListSubmissionsFilter` (struct)

```go
type ListSubmissionsFilter struct {
	Status      SubmissionStatus
	IncludeSpam bool
	Limit       int
	Offset      int
}
```

ListSubmissionsFilter filters submissions for a Form.

**Campos:**

- `Status` (`SubmissionStatus`)
- `IncludeSpam` (`bool`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu          sync.RWMutex
	forms       map[string]map[string]Form
	submissions map[string]map[string]Submission
}
```

MemoryStore is a thread-safe in-memory implementation of Store for offline tests and prototyping.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an initialized MemoryStore.

**Métodos:**

```go
func (m *MemoryStore) CountNonSpamSubmissions(_ context.Context, tenantID, formID string) (int64, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `formID string`
- **Retornos:** `int64`, `error`

CountNonSpamSubmissions counts non-spam submissions for a form within the tenant.

```go
func (m *MemoryStore) CreateForm(_ context.Context, form Form) error
```

- **Parâmetros:** `_ context.Context`, `form Form`
- **Retornos:** `error`

CreateForm stores a new form, enforcing slug uniqueness within the tenant.

```go
func (m *MemoryStore) CreateSubmission(_ context.Context, sub Submission) error
```

- **Parâmetros:** `_ context.Context`, `sub Submission`
- **Retornos:** `error`

CreateSubmission saves a submission, rejecting duplicate non-empty SubmissionKey for the same form.

```go
func (m *MemoryStore) GetForm(_ context.Context, tenantID, formID string) (Form, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `formID string`
- **Retornos:** `Form`, `error`

GetForm retrieves a form by ID within the tenant.

```go
func (m *MemoryStore) GetFormBySlug(_ context.Context, tenantID, slug string) (Form, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `slug string`
- **Retornos:** `Form`, `error`

GetFormBySlug retrieves a form by slug within the tenant.

```go
func (m *MemoryStore) GetSubmission(_ context.Context, tenantID, submissionID string) (Submission, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `submissionID string`
- **Retornos:** `Submission`, `error`

GetSubmission retrieves a single submission by ID within the tenant.

```go
func (m *MemoryStore) GetSubmissionByKey(_ context.Context, tenantID, formID, submissionKey string) (Submission, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `formID string`, `submissionKey string`
- **Retornos:** `Submission`, `error`

GetSubmissionByKey retrieves a submission matching (tenantID, formID, submissionKey).

```go
func (m *MemoryStore) ListForms(_ context.Context, tenantID string, filter ListFormsFilter) ([]Form, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter ListFormsFilter`
- **Retornos:** `[]Form`, `error`

ListForms lists forms belonging to tenantID ordered chronologically.

```go
func (m *MemoryStore) ListSubmissions(_ context.Context, tenantID, formID string, filter ListSubmissionsFilter) ([]Submission, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `formID string`, `filter ListSubmissionsFilter`
- **Retornos:** `[]Submission`, `error`

ListSubmissions lists submissions for a form ordered by creation time.

```go
func (m *MemoryStore) UpdateForm(_ context.Context, form Form) error
```

- **Parâmetros:** `_ context.Context`, `form Form`
- **Retornos:** `error`

UpdateForm updates an existing form within the tenant, enforcing slug uniqueness.

```go
func (m *MemoryStore) UpdateSubmissionStatus(_ context.Context, tenantID, submissionID string, status SubmissionStatus) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `submissionID string`, `status SubmissionStatus`
- **Retornos:** `error`

UpdateSubmissionStatus updates the moderation status of an existing submission.

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures Service.

**Construtores:**

```go
func WithAttachmentUploader(u AttachmentUploader) Option
```

- **Parâmetros:** `u AttachmentUploader`
- **Retornos:** `Option`

WithAttachmentUploader configures an optional AttachmentUploader (compatible with modules/medialibrary).

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used by Service for deterministic testing.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus attaches a runtime/events.Bus to publish lifecycle and submission events.

```go
func WithIDGenerator(fn func() string) Option
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `Option`

WithIDGenerator overrides the random identifier generator.

```go
func WithOnSubmission(hooks ...SubmissionHook) Option
```

- **Parâmetros:** `hooks ...SubmissionHook`
- **Retornos:** `Option`

WithOnSubmission registers synchronous post-submission hooks invoked for non-spam submissions.

#### `type SQLOption` (named)

```go
type SQLOption func(*SQLStore)
```

SQLOption configures SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLOption
```

- **Retornos:** `SQLOption`

WithPostgresPlaceholders switches query placeholders from '?' to '$1, $2, ...' for PostgreSQL.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implements Store over *sql.DB without CGO, compatible with SQLite, MySQL, D1, and PostgreSQL.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore constructs a SQLStore from a non-nil *sql.DB.

**Métodos:**

```go
func (s *SQLStore) CountNonSpamSubmissions(ctx context.Context, tenantID, formID string) (int64, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `formID string`
- **Retornos:** `int64`, `error`

CountNonSpamSubmissions returns the total non-spam submissions for (tenant_id, form_id).

```go
func (s *SQLStore) CreateForm(ctx context.Context, form Form) error
```

- **Parâmetros:** `ctx context.Context`, `form Form`
- **Retornos:** `error`

CreateForm inserts a new Form row into the forms table.

```go
func (s *SQLStore) CreateSubmission(ctx context.Context, sub Submission) error
```

- **Parâmetros:** `ctx context.Context`, `sub Submission`
- **Retornos:** `error`

CreateSubmission inserts a new row into form_submissions.

```go
func (s *SQLStore) GetForm(ctx context.Context, tenantID, formID string) (Form, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `formID string`
- **Retornos:** `Form`, `error`

GetForm fetches a Form by (tenant_id, id).

```go
func (s *SQLStore) GetFormBySlug(ctx context.Context, tenantID, slug string) (Form, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `slug string`
- **Retornos:** `Form`, `error`

GetFormBySlug fetches a Form by (tenant_id, slug).

```go
func (s *SQLStore) GetSubmission(ctx context.Context, tenantID, submissionID string) (Submission, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `submissionID string`
- **Retornos:** `Submission`, `error`

GetSubmission fetches a Submission by (tenant_id, id).

```go
func (s *SQLStore) GetSubmissionByKey(ctx context.Context, tenantID, formID, submissionKey string) (Submission, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `formID string`, `submissionKey string`
- **Retornos:** `Submission`, `error`

GetSubmissionByKey fetches a Submission by (tenant_id, form_id, submission_key).

```go
func (s *SQLStore) ListForms(ctx context.Context, tenantID string, filter ListFormsFilter) ([]Form, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter ListFormsFilter`
- **Retornos:** `[]Form`, `error`

ListForms queries forms belonging to tenantID with optional filtering and pagination.

```go
func (s *SQLStore) ListSubmissions(ctx context.Context, tenantID, formID string, filter ListSubmissionsFilter) ([]Submission, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `formID string`, `filter ListSubmissionsFilter`
- **Retornos:** `[]Submission`, `error`

ListSubmissions lists submissions for a form within the tenant.

```go
func (s *SQLStore) UpdateForm(ctx context.Context, form Form) error
```

- **Parâmetros:** `ctx context.Context`, `form Form`
- **Retornos:** `error`

UpdateForm updates an existing Form row scoped by (tenant_id, id).

```go
func (s *SQLStore) UpdateSubmissionStatus(ctx context.Context, tenantID, submissionID string, status SubmissionStatus) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `submissionID string`, `status SubmissionStatus`
- **Retornos:** `error`

UpdateSubmissionStatus updates the moderation status of a Submission.

#### `type Service` (struct)

```go
type Service struct {
	store    Store
	bus      *events.Bus
	clock    func() time.Time
	idGen    func() string
	uploader AttachmentUploader
	hooks    []SubmissionHook
	subMu    sync.Mutex
}
```

Service orchestrates fail-closed multi-tenant dynamic forms, surveys, NPS, quizzes, and lead capture.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a new Service backed by store (defaults to MemoryStore when nil).

**Métodos:**

```go
func (s *Service) CloseForm(ctx context.Context, formID string) (Form, error)
```

- **Parâmetros:** `ctx context.Context`, `formID string`
- **Retornos:** `Form`, `error`

CloseForm transitions a Form to closed status.

```go
func (s *Service) CreateForm(ctx context.Context, in CreateFormInput) (Form, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateFormInput`
- **Retornos:** `Form`, `error`

CreateForm creates a new Form for the tenant in ctx.

```go
func (s *Service) ExportSubmissionsCSV(ctx context.Context, formID string, w io.Writer) error
```

- **Parâmetros:** `ctx context.Context`, `formID string`, `w io.Writer`
- **Retornos:** `error`

ExportSubmissionsCSV writes all non-spam submissions of formID as UTF-8 CSV to w
using infra/csv with formula-injection protection enabled (`SanitizeFormulas: true`).

```go
func (s *Service) GetForm(ctx context.Context, formID string) (Form, error)
```

- **Parâmetros:** `ctx context.Context`, `formID string`
- **Retornos:** `Form`, `error`

GetForm retrieves a Form by ID within the caller's tenant.

```go
func (s *Service) GetFormAnalytics(ctx context.Context, formID string) (FormAnalytics, error)
```

- **Parâmetros:** `ctx context.Context`, `formID string`
- **Retornos:** `FormAnalytics`, `error`

GetFormAnalytics computes submission totals, spam counts, option distributions,
official Net Promoter Score (((Promoters - Detractors) * 100) / Total, in -100..100),
average rating_5, and average TotalScore across non-spam submissions.

```go
func (s *Service) GetFormBySlug(ctx context.Context, slug string) (Form, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`
- **Retornos:** `Form`, `error`

GetFormBySlug retrieves a Form by slug within the caller's tenant.

```go
func (s *Service) GetSubmission(ctx context.Context, submissionID string) (Submission, error)
```

- **Parâmetros:** `ctx context.Context`, `submissionID string`
- **Retornos:** `Submission`, `error`

GetSubmission retrieves a single Submission by ID within the caller's tenant.

```go
func (s *Service) ListForms(ctx context.Context, filter ListFormsFilter) ([]Form, error)
```

- **Parâmetros:** `ctx context.Context`, `filter ListFormsFilter`
- **Retornos:** `[]Form`, `error`

ListForms lists forms for the caller's tenant.

```go
func (s *Service) ListSubmissions(ctx context.Context, formID string, filter ListSubmissionsFilter) ([]Submission, error)
```

- **Parâmetros:** `ctx context.Context`, `formID string`, `filter ListSubmissionsFilter`
- **Retornos:** `[]Submission`, `error`

ListSubmissions lists submissions for formID within the caller's tenant.
By default spam submissions are excluded unless filter.IncludeSpam is true or filter.Status == "spam".

```go
func (s *Service) PublishForm(ctx context.Context, formID string) (Form, error)
```

- **Parâmetros:** `ctx context.Context`, `formID string`
- **Retornos:** `Form`, `error`

PublishForm transitions a Form to published status.

```go
func (s *Service) ReviewSubmission(ctx context.Context, submissionID string, status SubmissionStatus) (Submission, error)
```

- **Parâmetros:** `ctx context.Context`, `submissionID string`, `status SubmissionStatus`
- **Retornos:** `Submission`, `error`

ReviewSubmission marks an existing submission as reviewed (or updates moderation status).

```go
func (s *Service) Submit(ctx context.Context, formID string, input SubmitInput) (Submission, error)
```

- **Parâmetros:** `ctx context.Context`, `formID string`, `input SubmitInput`
- **Retornos:** `Submission`, `error`

Submit validates and records a Submission for formID within the caller's tenant.

Behavior:
  - Requires published status and active [OpensAt, ClosesAt] window (returns ErrFormClosed otherwise).
  - When RequireAuth is true on the form, requires an authenticated identity.Actor in ctx.
  - Deduplicates by non-empty SubmissionKey (returns the existing Submission or ErrDuplicateSubmission).
  - Enforces MaxSubmissions against non-spam submissions (returns ErrMaxSubmissionsReached).
  - Silently flags spam when HoneypotField is populated in Answers or HoneypotValue is non-empty,
    storing Status="spam" without failing validation or consuming MaxSubmissions quota.
  - Evaluates ShowWhen conditions: hidden fields are neither required nor scored, and omitted from normalized answers.
  - Computes TotalScore across visible fields' ScoreMap entries and emits "forms.submission.created" for non-spam submissions.

```go
func (s *Service) UpdateForm(ctx context.Context, formID string, in UpdateFormInput) (Form, error)
```

- **Parâmetros:** `ctx context.Context`, `formID string`, `in UpdateFormInput`
- **Retornos:** `Form`, `error`

UpdateForm updates mutable fields of an existing Form within the caller's tenant.

#### `type ShowCondition` (struct)

```go
type ShowCondition struct {
	FieldKey string            `json:"field_key"`
	Operator ConditionOperator `json:"operator"`
	Value    string            `json:"value,omitempty"`
}
```

ShowCondition defines conditional visibility rules for a FormField.
When ShowWhen is configured on a field and evaluates to false against prior
answers, the field is treated as hidden and is neither required nor validated.

**Campos:**

- `FieldKey` (`string`) — tag ``json:"field_key"``
- `Operator` (`ConditionOperator`) — tag ``json:"operator"``
- `Value` (`string`) — tag ``json:"value,omitempty"``

**Métodos:**

```go
func (c *ShowCondition) Clone() *ShowCondition
```

- **Retornos:** `*ShowCondition`

Clone returns a defensive copy of ShowCondition.

#### `type Store` (interface)

```go
type Store interface {
	CreateForm(ctx context.Context, form Form) error
	GetForm(ctx context.Context, tenantID, formID string) (Form, error)
	GetFormBySlug(ctx context.Context, tenantID, slug string) (Form, error)
	UpdateForm(ctx context.Context, form Form) error
	ListForms(ctx context.Context, tenantID string, filter ListFormsFilter) ([]Form, error)

	CreateSubmission(ctx context.Context, sub Submission) error
	GetSubmission(ctx context.Context, tenantID, submissionID string) (Submission, error)
	GetSubmissionByKey(ctx context.Context, tenantID, formID, submissionKey string) (Submission, error)
	UpdateSubmissionStatus(ctx context.Context, tenantID, submissionID string, status SubmissionStatus) error
	ListSubmissions(ctx context.Context, tenantID, formID string, filter ListSubmissionsFilter) ([]Submission, error)
	CountNonSpamSubmissions(ctx context.Context, tenantID, formID string) (int64, error)
}
```

Store defines the multi-tenant persistence contract for modules/forms.

**Métodos da interface:**

- `CreateForm` (`func(ctx context.Context, form Form) error`)
- `GetForm` (`func(ctx context.Context, tenantID, formID string) (Form, error)`)
- `GetFormBySlug` (`func(ctx context.Context, tenantID, slug string) (Form, error)`)
- `UpdateForm` (`func(ctx context.Context, form Form) error`)
- `ListForms` (`func(ctx context.Context, tenantID string, filter ListFormsFilter) ([]Form, error)`)
- `CreateSubmission` (`func(ctx context.Context, sub Submission) error`)
- `GetSubmission` (`func(ctx context.Context, tenantID, submissionID string) (Submission, error)`)
- `GetSubmissionByKey` (`func(ctx context.Context, tenantID, formID, submissionKey string) (Submission, error)`)
- `UpdateSubmissionStatus` (`func(ctx context.Context, tenantID, submissionID string, status SubmissionStatus) error`)
- `ListSubmissions` (`func(ctx context.Context, tenantID, formID string, filter ListSubmissionsFilter) ([]Submission, error)`)
- `CountNonSpamSubmissions` (`func(ctx context.Context, tenantID, formID string) (int64, error)`)

#### `type Submission` (struct)

```go
type Submission struct {
	ID            string               `json:"id"`
	TenantID      string               `json:"tenant_id"`
	FormID        string               `json:"form_id"`
	SubmissionKey string               `json:"submission_key,omitempty"`
	Status        SubmissionStatus     `json:"status"`
	Answers       map[string]any       `json:"answers"`
	Attachments   []UploadedAttachment `json:"attachments,omitempty"`
	TotalScore    int64                `json:"total_score"`
	UTMSource     string               `json:"utm_source,omitempty"`
	UTMMedium     string               `json:"utm_medium,omitempty"`
	UTMCampaign   string               `json:"utm_campaign,omitempty"`
	Referrer      string               `json:"referrer,omitempty"`
	IP            string               `json:"ip,omitempty"`
	SubmittedBy   string               `json:"submitted_by,omitempty"`
	CreatedAt     time.Time            `json:"created_at"`
}
```

Submission represents a recorded response to a Form.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `FormID` (`string`) — tag ``json:"form_id"``
- `SubmissionKey` (`string`) — tag ``json:"submission_key,omitempty"``
- `Status` (`SubmissionStatus`) — tag ``json:"status"``
- `Answers` (`map[string]any`) — tag ``json:"answers"``
- `Attachments` (`[]UploadedAttachment`) — tag ``json:"attachments,omitempty"``
- `TotalScore` (`int64`) — tag ``json:"total_score"``
- `UTMSource` (`string`) — tag ``json:"utm_source,omitempty"``
- `UTMMedium` (`string`) — tag ``json:"utm_medium,omitempty"``
- `UTMCampaign` (`string`) — tag ``json:"utm_campaign,omitempty"``
- `Referrer` (`string`) — tag ``json:"referrer,omitempty"``
- `IP` (`string`) — tag ``json:"ip,omitempty"``
- `SubmittedBy` (`string`) — tag ``json:"submitted_by,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

**Métodos:**

```go
func (s Submission) Clone() Submission
```

- **Retornos:** `Submission`

Clone returns a deep defensive copy of Submission.

#### `type SubmissionHook` (named)

```go
type SubmissionHook func(ctx context.Context, form Form, sub Submission)
```

SubmissionHook is an optional synchronous post-submission callback executed for valid non-spam submissions.

#### `type SubmissionStatus` (named)

```go
type SubmissionStatus string
```

SubmissionStatus represents the review/moderation state of a Submission.

**Métodos:**

```go
func (s SubmissionStatus) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether the submission status is valid.

#### `type SubmitInput` (struct)

```go
type SubmitInput struct {
	SubmissionKey string
	Answers       map[string]any
	HoneypotValue string
	Files         []AttachmentUpload
	StartedCount  int64
	UTMSource     string
	UTMMedium     string
	UTMCampaign   string
	Referrer      string
	IP            string
}
```

SubmitInput carries user answers, tracking metadata, idempotency key, and optional attachments.

**Campos:**

- `SubmissionKey` (`string`)
- `Answers` (`map[string]any`)
- `HoneypotValue` (`string`)
- `Files` (`[]AttachmentUpload`)
- `StartedCount` (`int64`)
- `UTMSource` (`string`)
- `UTMMedium` (`string`)
- `UTMCampaign` (`string`)
- `Referrer` (`string`)
- `IP` (`string`)

#### `type UpdateFormInput` (struct)

```go
type UpdateFormInput struct {
	Slug            *string
	Title           *string
	Description     *string
	Status          *FormStatus
	Steps           []FormStep
	Fields          []FormField
	MaxSubmissions  *int64
	OpensAt         *time.Time
	ClearOpensAt    bool
	ClosesAt        *time.Time
	ClearClosesAt   bool
	RequireAuth     *bool
	HoneypotField   *string
	RedirectURL     *string
	ThankYouMessage *string
	Metadata        map[string]string
}
```

UpdateFormInput defines mutable fields when updating an existing Form.

**Campos:**

- `Slug` (`*string`)
- `Title` (`*string`)
- `Description` (`*string`)
- `Status` (`*FormStatus`)
- `Steps` (`[]FormStep`)
- `Fields` (`[]FormField`)
- `MaxSubmissions` (`*int64`)
- `OpensAt` (`*time.Time`)
- `ClearOpensAt` (`bool`)
- `ClosesAt` (`*time.Time`)
- `ClearClosesAt` (`bool`)
- `RequireAuth` (`*bool`)
- `HoneypotField` (`*string`)
- `RedirectURL` (`*string`)
- `ThankYouMessage` (`*string`)
- `Metadata` (`map[string]string`)

#### `type UploadedAttachment` (struct)

```go
type UploadedAttachment struct {
	FieldKey    string `json:"field_key"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type,omitempty"`
	Size        int64  `json:"size,omitempty"`
	URL         string `json:"url"`
	StorageKey  string `json:"storage_key,omitempty"`
}
```

UploadedAttachment represents a stored attachment reference persisted in Submission.Attachments.

**Campos:**

- `FieldKey` (`string`) — tag ``json:"field_key"``
- `Filename` (`string`) — tag ``json:"filename"``
- `ContentType` (`string`) — tag ``json:"content_type,omitempty"``
- `Size` (`int64`) — tag ``json:"size,omitempty"``
- `URL` (`string`) — tag ``json:"url"``
- `StorageKey` (`string`) — tag ``json:"storage_key,omitempty"``

