package forms

import (
	"context"
	"errors"
	"io"
	"maps"
	"slices"
	"time"
)

// Sentinel errors returned by the forms package.
var (
	ErrNotFound             = errors.New("forms: not found")
	ErrFormClosed           = errors.New("forms: form is closed or outside active window")
	ErrMaxSubmissionsReached = errors.New("forms: maximum submissions reached")
	ErrValidation           = errors.New("forms: validation error")
	ErrDuplicateSubmission  = errors.New("forms: duplicate submission")
	ErrNilDB                = errors.New("forms: nil sql.DB")
)

// Event topics emitted on runtime/events.Bus.
const (
	TopicFormCreated       = "forms.form.created"
	TopicFormUpdated       = "forms.form.updated"
	TopicFormPublished     = "forms.form.published"
	TopicFormClosed        = "forms.form.closed"
	TopicSubmissionCreated = "forms.submission.created"
)

// FieldType defines the supported input types for a FormField.
type FieldType string

const (
	FieldText        FieldType = "text"
	FieldTextarea    FieldType = "textarea"
	FieldEmail       FieldType = "email"
	FieldPhone       FieldType = "phone"
	FieldNumber      FieldType = "number"
	FieldSelect      FieldType = "select"
	FieldMultiSelect FieldType = "multi_select"
	FieldRadio       FieldType = "radio"
	FieldCheckbox    FieldType = "checkbox"
	FieldDate        FieldType = "date"
	FieldRating5     FieldType = "rating_5"
	FieldNPS10       FieldType = "nps_10"
	FieldFile        FieldType = "file"
	FieldHidden      FieldType = "hidden"
)

// Valid reports whether the field type is supported.
func (t FieldType) Valid() bool {
	switch t {
	case FieldText, FieldTextarea, FieldEmail, FieldPhone, FieldNumber,
		FieldSelect, FieldMultiSelect, FieldRadio, FieldCheckbox,
		FieldDate, FieldRating5, FieldNPS10, FieldFile, FieldHidden:
		return true
	default:
		return false
	}
}

// ConditionOperator defines comparison operators used by ShowCondition.
type ConditionOperator string

const (
	OpEq       ConditionOperator = "eq"
	OpNeq      ConditionOperator = "neq"
	OpContains ConditionOperator = "contains"
	OpIn       ConditionOperator = "in"
	OpNotEmpty ConditionOperator = "not_empty"
)

// Valid reports whether the condition operator is supported.
func (o ConditionOperator) Valid() bool {
	switch o {
	case OpEq, OpNeq, OpContains, OpIn, OpNotEmpty:
		return true
	default:
		return false
	}
}

// ShowCondition defines conditional visibility rules for a FormField.
// When ShowWhen is configured on a field and evaluates to false against prior
// answers, the field is treated as hidden and is neither required nor validated.
type ShowCondition struct {
	FieldKey string            `json:"field_key"`
	Operator ConditionOperator `json:"operator"`
	Value    string            `json:"value,omitempty"`
}

// Clone returns a defensive copy of ShowCondition.
func (c *ShowCondition) Clone() *ShowCondition {
	if c == nil {
		return nil
	}
	cp := *c
	return &cp
}

// FormStep optionally describes metadata for a step in a multi-step form.
type FormStep struct {
	Step        int    `json:"step"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

// FormField defines a single field within a dynamic Form.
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

// Clone returns a deep copy of FormField.
func (f FormField) Clone() FormField {
	cp := f
	cp.Options = slices.Clone(f.Options)
	cp.ScoreMap = maps.Clone(f.ScoreMap)
	cp.ShowWhen = f.ShowWhen.Clone()
	return cp
}

// FormStatus represents the lifecycle state of a Form.
type FormStatus string

const (
	FormStatusDraft     FormStatus = "draft"
	FormStatusPublished FormStatus = "published"
	FormStatusClosed    FormStatus = "closed"
)

// Valid reports whether the form status is valid.
func (s FormStatus) Valid() bool {
	switch s {
	case FormStatusDraft, FormStatusPublished, FormStatusClosed:
		return true
	default:
		return false
	}
}

// Form represents a dynamic form, survey, quiz, or lead capture definition.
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

// Clone returns a deep defensive copy of Form.
func (f Form) Clone() Form {
	cp := f
	cp.Steps = slices.Clone(f.Steps)
	if f.Fields != nil {
		cp.Fields = make([]FormField, len(f.Fields))
		for i, fld := range f.Fields {
			cp.Fields[i] = fld.Clone()
		}
	}
	if f.OpensAt != nil {
		t := f.OpensAt.UTC()
		cp.OpensAt = &t
	}
	if f.ClosesAt != nil {
		t := f.ClosesAt.UTC()
		cp.ClosesAt = &t
	}
	cp.Metadata = maps.Clone(f.Metadata)
	return cp
}

// SubmissionStatus represents the review/moderation state of a Submission.
type SubmissionStatus string

const (
	SubmissionStatusSubmitted SubmissionStatus = "submitted"
	SubmissionStatusReviewed  SubmissionStatus = "reviewed"
	SubmissionStatusSpam      SubmissionStatus = "spam"
)

// Valid reports whether the submission status is valid.
func (s SubmissionStatus) Valid() bool {
	switch s {
	case SubmissionStatusSubmitted, SubmissionStatusReviewed, SubmissionStatusSpam:
		return true
	default:
		return false
	}
}

// AttachmentUpload represents an incoming file attachment to upload via AttachmentUploader.
type AttachmentUpload struct {
	FieldKey    string
	Filename    string
	ContentType string
	Size        int64
	Reader      io.Reader
}

// UploadedAttachment represents a stored attachment reference persisted in Submission.Attachments.
type UploadedAttachment struct {
	FieldKey    string `json:"field_key"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type,omitempty"`
	Size        int64  `json:"size,omitempty"`
	URL         string `json:"url"`
	StorageKey  string `json:"storage_key,omitempty"`
}

// AttachmentUploader uploads file attachments (pluggable into modules/medialibrary).
type AttachmentUploader interface {
	UploadFormAttachment(ctx context.Context, tenantID, formID string, file AttachmentUpload) (UploadedAttachment, error)
}

// AttachmentUploaderFunc adapts a function into an AttachmentUploader.
type AttachmentUploaderFunc func(ctx context.Context, tenantID, formID string, file AttachmentUpload) (UploadedAttachment, error)

// UploadFormAttachment implements AttachmentUploader.
func (fn AttachmentUploaderFunc) UploadFormAttachment(ctx context.Context, tenantID, formID string, file AttachmentUpload) (UploadedAttachment, error) {
	return fn(ctx, tenantID, formID, file)
}

// Submission represents a recorded response to a Form.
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

// Clone returns a deep defensive copy of Submission.
func (s Submission) Clone() Submission {
	cp := s
	cp.Answers = cloneAnswersMap(s.Answers)
	cp.Attachments = slices.Clone(s.Attachments)
	return cp
}

func cloneAnswersMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		switch tv := v.(type) {
		case []string:
			out[k] = slices.Clone(tv)
		case []any:
			s := make([]any, len(tv))
			copy(s, tv)
			out[k] = s
		default:
			out[k] = v
		}
	}
	return out
}

// FormAnalytics aggregates response metrics, option distributions, NPS, ratings, and quiz scores.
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

// CreateFormInput defines parameters for creating a new Form.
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

// UpdateFormInput defines mutable fields when updating an existing Form.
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

// ListFormsFilter filters forms within a tenant.
type ListFormsFilter struct {
	Status FormStatus
	Query  string
	Limit  int
	Offset int
}

// SubmitInput carries user answers, tracking metadata, idempotency key, and optional attachments.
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

// ListSubmissionsFilter filters submissions for a Form.
type ListSubmissionsFilter struct {
	Status      SubmissionStatus
	IncludeSpam bool
	Limit       int
	Offset      int
}

// SubmissionHook is an optional synchronous post-submission callback executed for valid non-spam submissions.
type SubmissionHook func(ctx context.Context, form Form, sub Submission)
