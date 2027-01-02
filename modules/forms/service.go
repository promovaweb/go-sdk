package forms

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/mail"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	sdkcsv "github.com/promovaweb/go-sdk/infra/csv"
	"github.com/promovaweb/go-sdk/runtime/events"
)

var (
	slugPattern  = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	phonePattern = regexp.MustCompile(`^\+?[0-9][0-9\s\-\(\)]{6,22}$`)
)

// Option configures Service.
type Option func(*Service)

// WithEventBus attaches a runtime/events.Bus to publish lifecycle and submission events.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithClock overrides the clock used by Service for deterministic testing.
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.clock = fn
		}
	}
}

// WithIDGenerator overrides the random identifier generator.
func WithIDGenerator(fn func() string) Option {
	return func(s *Service) {
		if fn != nil {
			s.idGen = fn
		}
	}
}

// WithAttachmentUploader configures an optional AttachmentUploader (compatible with modules/medialibrary).
func WithAttachmentUploader(u AttachmentUploader) Option {
	return func(s *Service) {
		s.uploader = u
	}
}

// WithOnSubmission registers synchronous post-submission hooks invoked for non-spam submissions.
func WithOnSubmission(hooks ...SubmissionHook) Option {
	return func(s *Service) {
		for _, h := range hooks {
			if h != nil {
				s.hooks = append(s.hooks, h)
			}
		}
	}
}

// Service orchestrates fail-closed multi-tenant dynamic forms, surveys, NPS, quizzes, and lead capture.
type Service struct {
	store    Store
	bus      *events.Bus
	clock    func() time.Time
	idGen    func() string
	uploader AttachmentUploader
	hooks    []SubmissionHook
	subMu    sync.Mutex
}

// NewService creates a new Service backed by store (defaults to MemoryStore when nil).
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store: store,
		clock: func() time.Time { return time.Now().UTC() },
		idGen: defaultID,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func defaultID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}

func (s *Service) publish(ctx context.Context, topic string, payload any) {
	if s.bus == nil {
		return
	}
	_, _ = s.bus.Publish(ctx, topic, payload, events.WithEventType(topic))
}

func currentActorID(ctx context.Context) string {
	if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
		return actor.ID
	}
	return ""
}

func normalizeSlug(raw string) (string, error) {
	slug := strings.ToLower(strings.TrimSpace(raw))
	if slug == "" || len(slug) > 128 || !slugPattern.MatchString(slug) {
		return "", fmt.Errorf("%w: invalid slug %q", ErrValidation, raw)
	}
	return slug, nil
}

func validateFields(fields []FormField, honeypot string) ([]FormField, error) {
	seen := make(map[string]struct{}, len(fields))
	out := make([]FormField, 0, len(fields))
	hp := strings.TrimSpace(honeypot)

	for i, f := range fields {
		key := strings.TrimSpace(f.Key)
		if key == "" {
			return nil, fmt.Errorf("%w: field[%d] key is required", ErrValidation, i)
		}
		if hp != "" && key == hp {
			return nil, fmt.Errorf("%w: field key %q conflicts with honeypot_field", ErrValidation, key)
		}
		if _, dup := seen[key]; dup {
			return nil, fmt.Errorf("%w: duplicate field key %q", ErrValidation, key)
		}
		if !f.Type.Valid() {
			return nil, fmt.Errorf("%w: field %q has invalid type %q", ErrValidation, key, f.Type)
		}
		label := strings.TrimSpace(f.Label)
		if label == "" && f.Type != FieldHidden {
			return nil, fmt.Errorf("%w: field %q label is required", ErrValidation, key)
		}
		if f.Step < 0 {
			return nil, fmt.Errorf("%w: field %q step must be >= 0", ErrValidation, key)
		}
		if (f.Type == FieldSelect || f.Type == FieldMultiSelect || f.Type == FieldRadio) && len(f.Options) == 0 {
			return nil, fmt.Errorf("%w: field %q of type %s requires options", ErrValidation, key, f.Type)
		}
		if f.Regex != "" {
			if _, err := regexp.Compile(f.Regex); err != nil {
				return nil, fmt.Errorf("%w: field %q invalid regex: %v", ErrValidation, key, err)
			}
		}
		if f.ShowWhen != nil {
			depKey := strings.TrimSpace(f.ShowWhen.FieldKey)
			if depKey == "" || depKey == key {
				return nil, fmt.Errorf("%w: field %q has invalid show_when.field_key", ErrValidation, key)
			}
			if !f.ShowWhen.Operator.Valid() {
				return nil, fmt.Errorf("%w: field %q has invalid show_when.operator %q", ErrValidation, key, f.ShowWhen.Operator)
			}
		}

		seen[key] = struct{}{}
		clean := f.Clone()
		clean.Key = key
		clean.Label = label
		if clean.Step == 0 {
			clean.Step = 1
		}
		if clean.ShowWhen != nil {
			clean.ShowWhen.FieldKey = strings.TrimSpace(clean.ShowWhen.FieldKey)
		}
		out = append(out, clean)
	}

	for _, f := range out {
		if f.ShowWhen != nil {
			if _, exists := seen[f.ShowWhen.FieldKey]; !exists {
				return nil, fmt.Errorf("%w: field %q show_when references unknown field %q", ErrValidation, f.Key, f.ShowWhen.FieldKey)
			}
		}
	}
	return out, nil
}

func cloneTimePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

// CreateForm creates a new Form for the tenant in ctx.
func (s *Service) CreateForm(ctx context.Context, in CreateFormInput) (Form, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Form{}, err
	}
	slug, err := normalizeSlug(in.Slug)
	if err != nil {
		return Form{}, err
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return Form{}, fmt.Errorf("%w: title is required", ErrValidation)
	}
	if in.MaxSubmissions < 0 {
		return Form{}, fmt.Errorf("%w: max_submissions must be >= 0", ErrValidation)
	}
	if in.OpensAt != nil && in.ClosesAt != nil && in.ClosesAt.Before(*in.OpensAt) {
		return Form{}, fmt.Errorf("%w: closes_at must be after opens_at", ErrValidation)
	}

	status := in.Status
	if status == "" {
		status = FormStatusDraft
	}
	if !status.Valid() {
		return Form{}, fmt.Errorf("%w: invalid form status %q", ErrValidation, status)
	}

	fields, err := validateFields(in.Fields, in.HoneypotField)
	if err != nil {
		return Form{}, err
	}

	now := s.now()
	form := Form{
		ID:              "frm_" + s.idGen(),
		TenantID:        tenantID,
		Slug:            slug,
		Title:           title,
		Description:     strings.TrimSpace(in.Description),
		Status:          status,
		Steps:           slices.Clone(in.Steps),
		Fields:          fields,
		MaxSubmissions:  in.MaxSubmissions,
		OpensAt:         cloneTimePtr(in.OpensAt),
		ClosesAt:        cloneTimePtr(in.ClosesAt),
		RequireAuth:     in.RequireAuth,
		HoneypotField:   strings.TrimSpace(in.HoneypotField),
		RedirectURL:     strings.TrimSpace(in.RedirectURL),
		ThankYouMessage: strings.TrimSpace(in.ThankYouMessage),
		Metadata:        maps.Clone(in.Metadata),
		CreatedBy:       currentActorID(ctx),
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.store.CreateForm(ctx, form); err != nil {
		return Form{}, err
	}
	s.publish(ctx, TopicFormCreated, form)
	return form.Clone(), nil
}

// GetForm retrieves a Form by ID within the caller's tenant.
func (s *Service) GetForm(ctx context.Context, formID string) (Form, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Form{}, err
	}
	id := strings.TrimSpace(formID)
	if id == "" {
		return Form{}, ErrNotFound
	}
	return s.store.GetForm(ctx, tenantID, id)
}

// GetFormBySlug retrieves a Form by slug within the caller's tenant.
func (s *Service) GetFormBySlug(ctx context.Context, slug string) (Form, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Form{}, err
	}
	clean := strings.TrimSpace(slug)
	if clean == "" {
		return Form{}, ErrNotFound
	}
	return s.store.GetFormBySlug(ctx, tenantID, clean)
}

// UpdateForm updates mutable fields of an existing Form within the caller's tenant.
func (s *Service) UpdateForm(ctx context.Context, formID string, in UpdateFormInput) (Form, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Form{}, err
	}
	form, err := s.store.GetForm(ctx, tenantID, strings.TrimSpace(formID))
	if err != nil {
		return Form{}, err
	}

	if in.Slug != nil {
		slug, err := normalizeSlug(*in.Slug)
		if err != nil {
			return Form{}, err
		}
		form.Slug = slug
	}
	if in.Title != nil {
		t := strings.TrimSpace(*in.Title)
		if t == "" {
			return Form{}, fmt.Errorf("%w: title cannot be empty", ErrValidation)
		}
		form.Title = t
	}
	if in.Description != nil {
		form.Description = strings.TrimSpace(*in.Description)
	}
	if in.Status != nil {
		if !in.Status.Valid() {
			return Form{}, fmt.Errorf("%w: invalid form status %q", ErrValidation, *in.Status)
		}
		form.Status = *in.Status
	}
	if in.Steps != nil {
		form.Steps = slices.Clone(in.Steps)
	}
	if in.HoneypotField != nil {
		form.HoneypotField = strings.TrimSpace(*in.HoneypotField)
	}
	if in.Fields != nil {
		fields, err := validateFields(in.Fields, form.HoneypotField)
		if err != nil {
			return Form{}, err
		}
		form.Fields = fields
	} else if in.HoneypotField != nil {
		if _, err := validateFields(form.Fields, form.HoneypotField); err != nil {
			return Form{}, err
		}
	}
	if in.MaxSubmissions != nil {
		if *in.MaxSubmissions < 0 {
			return Form{}, fmt.Errorf("%w: max_submissions must be >= 0", ErrValidation)
		}
		form.MaxSubmissions = *in.MaxSubmissions
	}
	if in.ClearOpensAt {
		form.OpensAt = nil
	} else if in.OpensAt != nil {
		form.OpensAt = cloneTimePtr(in.OpensAt)
	}
	if in.ClearClosesAt {
		form.ClosesAt = nil
	} else if in.ClosesAt != nil {
		form.ClosesAt = cloneTimePtr(in.ClosesAt)
	}
	if form.OpensAt != nil && form.ClosesAt != nil && form.ClosesAt.Before(*form.OpensAt) {
		return Form{}, fmt.Errorf("%w: closes_at must be after opens_at", ErrValidation)
	}
	if in.RequireAuth != nil {
		form.RequireAuth = *in.RequireAuth
	}
	if in.RedirectURL != nil {
		form.RedirectURL = strings.TrimSpace(*in.RedirectURL)
	}
	if in.ThankYouMessage != nil {
		form.ThankYouMessage = strings.TrimSpace(*in.ThankYouMessage)
	}
	if in.Metadata != nil {
		form.Metadata = maps.Clone(in.Metadata)
	}

	form.UpdatedAt = s.now()
	if err := s.store.UpdateForm(ctx, form); err != nil {
		return Form{}, err
	}
	s.publish(ctx, TopicFormUpdated, form)
	return form.Clone(), nil
}

// PublishForm transitions a Form to published status.
func (s *Service) PublishForm(ctx context.Context, formID string) (Form, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Form{}, err
	}
	form, err := s.store.GetForm(ctx, tenantID, strings.TrimSpace(formID))
	if err != nil {
		return Form{}, err
	}
	form.Status = FormStatusPublished
	form.UpdatedAt = s.now()
	if err := s.store.UpdateForm(ctx, form); err != nil {
		return Form{}, err
	}
	s.publish(ctx, TopicFormPublished, form)
	return form.Clone(), nil
}

// CloseForm transitions a Form to closed status.
func (s *Service) CloseForm(ctx context.Context, formID string) (Form, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Form{}, err
	}
	form, err := s.store.GetForm(ctx, tenantID, strings.TrimSpace(formID))
	if err != nil {
		return Form{}, err
	}
	form.Status = FormStatusClosed
	form.UpdatedAt = s.now()
	if err := s.store.UpdateForm(ctx, form); err != nil {
		return Form{}, err
	}
	s.publish(ctx, TopicFormClosed, form)
	return form.Clone(), nil
}

// ListForms lists forms for the caller's tenant.
func (s *Service) ListForms(ctx context.Context, filter ListFormsFilter) ([]Form, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListForms(ctx, tenantID, filter)
}

// Submit validates and records a Submission for formID within the caller's tenant.
//
// Behavior:
//   - Requires published status and active [OpensAt, ClosesAt] window (returns ErrFormClosed otherwise).
//   - When RequireAuth is true on the form, requires an authenticated identity.Actor in ctx.
//   - Deduplicates by non-empty SubmissionKey (returns the existing Submission or ErrDuplicateSubmission).
//   - Enforces MaxSubmissions against non-spam submissions (returns ErrMaxSubmissionsReached).
//   - Silently flags spam when HoneypotField is populated in Answers or HoneypotValue is non-empty,
//     storing Status="spam" without failing validation or consuming MaxSubmissions quota.
//   - Evaluates ShowWhen conditions: hidden fields are neither required nor scored, and omitted from normalized answers.
//   - Computes TotalScore across visible fields' ScoreMap entries and emits "forms.submission.created" for non-spam submissions.
func (s *Service) Submit(ctx context.Context, formID string, input SubmitInput) (Submission, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Submission{}, err
	}

	s.subMu.Lock()
	defer s.subMu.Unlock()

	form, err := s.store.GetForm(ctx, tenantID, strings.TrimSpace(formID))
	if err != nil {
		return Submission{}, err
	}

	now := s.now()
	if form.Status != FormStatusPublished {
		return Submission{}, ErrFormClosed
	}
	if form.OpensAt != nil && now.Before(*form.OpensAt) {
		return Submission{}, ErrFormClosed
	}
	if form.ClosesAt != nil && now.After(*form.ClosesAt) {
		return Submission{}, ErrFormClosed
	}

	actor, hasActor := identity.FromContext(ctx)
	if form.RequireAuth && (!hasActor || !actor.IsAuthenticated()) {
		return Submission{}, fmt.Errorf("%w: authentication required", ErrValidation)
	}

	subKey := strings.TrimSpace(input.SubmissionKey)
	if subKey != "" {
		existing, err := s.store.GetSubmissionByKey(ctx, tenantID, form.ID, subKey)
		if err == nil {
			return existing, ErrDuplicateSubmission
		}
		if !errors.Is(err, ErrNotFound) {
			return Submission{}, err
		}
	}

	// Honeypot anti-spam check: mark as spam silently without breaking or counting toward MaxSubmissions.
	if isHoneypotTriggered(form.HoneypotField, input) {
		spamAnswers := make(map[string]any)
		for k, v := range input.Answers {
			if k == form.HoneypotField {
				continue
			}
			spamAnswers[k] = v
		}
		spamSub := Submission{
			ID:            "sub_" + s.idGen(),
			TenantID:      tenantID,
			FormID:        form.ID,
			SubmissionKey: subKey,
			Status:        SubmissionStatusSpam,
			Answers:       spamAnswers,
			TotalScore:    0,
			UTMSource:     strings.TrimSpace(input.UTMSource),
			UTMMedium:     strings.TrimSpace(input.UTMMedium),
			UTMCampaign:   strings.TrimSpace(input.UTMCampaign),
			Referrer:      strings.TrimSpace(input.Referrer),
			IP:            strings.TrimSpace(input.IP),
			SubmittedBy:   currentActorID(ctx),
			CreatedAt:     now,
		}
		if err := s.store.CreateSubmission(ctx, spamSub); err != nil {
			return Submission{}, err
		}
		return spamSub.Clone(), nil
	}

	if form.MaxSubmissions > 0 {
		count, err := s.store.CountNonSpamSubmissions(ctx, tenantID, form.ID)
		if err != nil {
			return Submission{}, err
		}
		if count >= form.MaxSubmissions {
			return Submission{}, ErrMaxSubmissionsReached
		}
	}

	// Process optional file uploads first so file fields can reference uploaded URLs.
	var uploaded []UploadedAttachment
	filesByField := make(map[string]UploadedAttachment)
	if len(input.Files) > 0 {
		if s.uploader == nil {
			return Submission{}, fmt.Errorf("%w: file attachment received without configured AttachmentUploader", ErrValidation)
		}
		for _, f := range input.Files {
			att, err := s.uploader.UploadFormAttachment(ctx, tenantID, form.ID, f)
			if err != nil {
				return Submission{}, err
			}
			if att.FieldKey == "" {
				att.FieldKey = f.FieldKey
			}
			if att.Filename == "" {
				att.Filename = f.Filename
			}
			uploaded = append(uploaded, att)
			filesByField[att.FieldKey] = att
		}
	}

	normalized, totalScore, err := evaluateAndValidateSubmission(form, input.Answers, filesByField)
	if err != nil {
		return Submission{}, err
	}

	sub := Submission{
		ID:            "sub_" + s.idGen(),
		TenantID:      tenantID,
		FormID:        form.ID,
		SubmissionKey: subKey,
		Status:        SubmissionStatusSubmitted,
		Answers:       normalized,
		Attachments:   uploaded,
		TotalScore:    totalScore,
		UTMSource:     strings.TrimSpace(input.UTMSource),
		UTMMedium:     strings.TrimSpace(input.UTMMedium),
		UTMCampaign:   strings.TrimSpace(input.UTMCampaign),
		Referrer:      strings.TrimSpace(input.Referrer),
		IP:            strings.TrimSpace(input.IP),
		SubmittedBy:   currentActorID(ctx),
		CreatedAt:     now,
	}

	if err := s.store.CreateSubmission(ctx, sub); err != nil {
		return Submission{}, err
	}

	s.publish(ctx, TopicSubmissionCreated, sub)
	for _, hook := range s.hooks {
		hook(ctx, form.Clone(), sub.Clone())
	}
	return sub.Clone(), nil
}

// ReviewSubmission marks an existing submission as reviewed (or updates moderation status).
func (s *Service) ReviewSubmission(ctx context.Context, submissionID string, status SubmissionStatus) (Submission, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Submission{}, err
	}
	if !status.Valid() {
		return Submission{}, fmt.Errorf("%w: invalid submission status %q", ErrValidation, status)
	}
	id := strings.TrimSpace(submissionID)
	if err := s.store.UpdateSubmissionStatus(ctx, tenantID, id, status); err != nil {
		return Submission{}, err
	}
	return s.store.GetSubmission(ctx, tenantID, id)
}

// GetSubmission retrieves a single Submission by ID within the caller's tenant.
func (s *Service) GetSubmission(ctx context.Context, submissionID string) (Submission, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Submission{}, err
	}
	return s.store.GetSubmission(ctx, tenantID, strings.TrimSpace(submissionID))
}

// ListSubmissions lists submissions for formID within the caller's tenant.
// By default spam submissions are excluded unless filter.IncludeSpam is true or filter.Status == "spam".
func (s *Service) ListSubmissions(ctx context.Context, formID string, filter ListSubmissionsFilter) ([]Submission, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.GetForm(ctx, tenantID, strings.TrimSpace(formID)); err != nil {
		return nil, err
	}
	return s.store.ListSubmissions(ctx, tenantID, strings.TrimSpace(formID), filter)
}

// GetFormAnalytics computes submission totals, spam counts, option distributions,
// official Net Promoter Score (((Promoters - Detractors) * 100) / Total, in -100..100),
// average rating_5, and average TotalScore across non-spam submissions.
func (s *Service) GetFormAnalytics(ctx context.Context, formID string) (FormAnalytics, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return FormAnalytics{}, err
	}
	form, err := s.store.GetForm(ctx, tenantID, strings.TrimSpace(formID))
	if err != nil {
		return FormAnalytics{}, err
	}

	allSubs, err := s.store.ListSubmissions(ctx, tenantID, form.ID, ListSubmissionsFilter{IncludeSpam: true})
	if err != nil {
		return FormAnalytics{}, err
	}

	analytics := FormAnalytics{
		OptionCounts: make(map[string]map[string]int64),
	}
	for _, fld := range form.Fields {
		switch fld.Type {
		case FieldSelect, FieldMultiSelect, FieldRadio, FieldCheckbox, FieldRating5, FieldNPS10:
			analytics.OptionCounts[fld.Key] = make(map[string]int64)
		}
	}

	fieldByKey := make(map[string]FormField, len(form.Fields))
	for _, fld := range form.Fields {
		fieldByKey[fld.Key] = fld
	}

	var (
		scoreSum    int64
		ratingSum   int64
		ratingCount int64
		npsTotal    int64
	)

	for _, sub := range allSubs {
		if sub.Status == SubmissionStatusSpam {
			analytics.SpamSubmissions++
			continue
		}
		analytics.TotalSubmissions++
		scoreSum += sub.TotalScore

		for key, rawVal := range sub.Answers {
			fld, ok := fieldByKey[key]
			if !ok {
				continue
			}
			switch fld.Type {
			case FieldSelect, FieldRadio:
				if str := stringifyScalar(rawVal); str != "" {
					analytics.OptionCounts[key][str]++
				}
			case FieldMultiSelect:
				for _, opt := range toStringSlice(rawVal) {
					if opt != "" {
						analytics.OptionCounts[key][opt]++
					}
				}
			case FieldCheckbox:
				if b, ok := toBool(rawVal); ok {
					label := "false"
					if b {
						label = "true"
					}
					analytics.OptionCounts[key][label]++
				}
			case FieldRating5:
				if n, ok := toInt64(rawVal); ok && n >= 1 && n <= 5 {
					analytics.OptionCounts[key][strconv.FormatInt(n, 10)]++
					ratingSum += n
					ratingCount++
				}
			case FieldNPS10:
				if n, ok := toInt64(rawVal); ok && n >= 0 && n <= 10 {
					analytics.OptionCounts[key][strconv.FormatInt(n, 10)]++
					npsTotal++
					switch {
					case n >= 9:
						analytics.NPSPromoters++
					case n >= 7:
						analytics.NPSPassives++
					default:
						analytics.NPSDetractors++
					}
				}
			}
		}
	}

	if analytics.TotalSubmissions > 0 {
		analytics.AvgScore = float64(scoreSum) / float64(analytics.TotalSubmissions)
		analytics.CompletionRate = 1.0
	}
	if ratingCount > 0 {
		analytics.AvgRating = float64(ratingSum) / float64(ratingCount)
	}
	if npsTotal > 0 {
		nps := ((analytics.NPSPromoters - analytics.NPSDetractors) * 100) / npsTotal
		analytics.NPSScore = &nps
	}

	return analytics, nil
}

// ExportSubmissionsCSV writes all non-spam submissions of formID as UTF-8 CSV to w
// using infra/csv with formula-injection protection enabled (`SanitizeFormulas: true`).
func (s *Service) ExportSubmissionsCSV(ctx context.Context, formID string, w io.Writer) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if w == nil {
		return fmt.Errorf("%w: csv writer cannot be nil", ErrValidation)
	}
	form, err := s.store.GetForm(ctx, tenantID, strings.TrimSpace(formID))
	if err != nil {
		return err
	}
	subs, err := s.store.ListSubmissions(ctx, tenantID, form.ID, ListSubmissionsFilter{IncludeSpam: false})
	if err != nil {
		return err
	}

	headers := make([]string, 0, 10+len(form.Fields))
	headers = append(headers,
		"id", "form_id", "submission_key", "status", "total_score",
		"utm_source", "utm_medium", "utm_campaign", "referrer", "ip", "created_at",
	)
	for _, fld := range form.Fields {
		headers = append(headers, fld.Key)
	}

	return sdkcsv.Export(ctx, w, headers, subs, func(sub Submission) []string {
		row := make([]string, 0, len(headers))
		row = append(row,
			sub.ID,
			sub.FormID,
			sub.SubmissionKey,
			string(sub.Status),
			strconv.FormatInt(sub.TotalScore, 10),
			sub.UTMSource,
			sub.UTMMedium,
			sub.UTMCampaign,
			sub.Referrer,
			sub.IP,
			sub.CreatedAt.UTC().Format(time.RFC3339),
		)
		for _, fld := range form.Fields {
			row = append(row, formatAnswerForCSV(sub.Answers[fld.Key]))
		}
		return row
	}, sdkcsv.WriteOptions{
		SanitizeFormulas: true,
	})
}

func isHoneypotTriggered(honeypotField string, input SubmitInput) bool {
	if strings.TrimSpace(input.HoneypotValue) != "" {
		return true
	}
	hp := strings.TrimSpace(honeypotField)
	if hp == "" || len(input.Answers) == 0 {
		return false
	}
	raw, exists := input.Answers[hp]
	if !exists || raw == nil {
		return false
	}
	return strings.TrimSpace(stringifyScalar(raw)) != ""
}

// IsFieldVisible evaluates whether field should be displayed given current answers.
func IsFieldVisible(field FormField, answers map[string]any) bool {
	if field.ShowWhen == nil {
		return true
	}
	cond := field.ShowWhen
	raw, exists := answers[cond.FieldKey]

	switch cond.Operator {
	case OpNotEmpty:
		return exists && !isEmptyAnswer(raw)
	case OpEq:
		if !exists {
			return cond.Value == ""
		}
		for _, item := range answerValuesAsStrings(raw) {
			if item == cond.Value {
				return true
			}
		}
		return false
	case OpNeq:
		if !exists || isEmptyAnswer(raw) {
			return cond.Value != ""
		}
		for _, item := range answerValuesAsStrings(raw) {
			if item == cond.Value {
				return false
			}
		}
		return true
	case OpContains:
		if !exists || isEmptyAnswer(raw) {
			return false
		}
		for _, item := range answerValuesAsStrings(raw) {
			if strings.Contains(item, cond.Value) {
				return true
			}
		}
		return false
	case OpIn:
		if !exists || isEmptyAnswer(raw) {
			return false
		}
		allowed := splitCSVOptions(cond.Value)
		for _, item := range answerValuesAsStrings(raw) {
			if slices.Contains(allowed, item) {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func splitCSVOptions(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		t := strings.TrimSpace(p)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

func evaluateAndValidateSubmission(
	form Form,
	rawAnswers map[string]any,
	uploadedFiles map[string]UploadedAttachment,
) (map[string]any, int64, error) {
	working := make(map[string]any, len(rawAnswers))
	for k, v := range rawAnswers {
		working[k] = v
	}
	for fieldKey, att := range uploadedFiles {
		if _, has := working[fieldKey]; !has {
			working[fieldKey] = att.URL
		}
	}

	normalized := make(map[string]any, len(form.Fields))
	var totalScore int64

	for _, fld := range form.Fields {
		// Evaluate visibility against already-normalized answers merged with raw answers.
		evalCtx := make(map[string]any, len(working)+len(normalized))
		for k, v := range working {
			evalCtx[k] = v
		}
		for k, v := range normalized {
			evalCtx[k] = v
		}

		if !IsFieldVisible(fld, evalCtx) {
			// Hidden conditional fields are neither required nor validated nor scored.
			continue
		}

		rawVal, exists := working[fld.Key]
		if !exists || isEmptyAnswer(rawVal) {
			if fld.Required {
				return nil, 0, fmt.Errorf("%w: field %q is required", ErrValidation, fld.Key)
			}
			continue
		}

		normVal, scoreDelta, err := validateFieldValue(fld, rawVal)
		if err != nil {
			return nil, 0, err
		}
		normalized[fld.Key] = normVal
		totalScore += scoreDelta
	}

	return normalized, totalScore, nil
}

func validateFieldValue(fld FormField, raw any) (any, int64, error) {
	var score int64

	checkRegex := func(val string) error {
		if fld.Regex == "" {
			return nil
		}
		re, err := regexp.Compile(fld.Regex)
		if err != nil || !re.MatchString(val) {
			return fmt.Errorf("%w: field %q does not match required pattern", ErrValidation, fld.Key)
		}
		return nil
	}

	addScore := func(key string) {
		if len(fld.ScoreMap) == 0 {
			return
		}
		if pts, ok := fld.ScoreMap[key]; ok {
			score += pts
		}
	}

	switch fld.Type {
	case FieldText, FieldTextarea, FieldHidden:
		s, ok := toStrictString(raw)
		if !ok {
			return nil, 0, fmt.Errorf("%w: field %q expects text", ErrValidation, fld.Key)
		}
		s = strings.TrimSpace(s)
		if s == "" && fld.Required {
			return nil, 0, fmt.Errorf("%w: field %q is required", ErrValidation, fld.Key)
		}
		if err := checkRegex(s); err != nil {
			return nil, 0, err
		}
		addScore(s)
		return s, score, nil

	case FieldEmail:
		s, ok := toStrictString(raw)
		if !ok {
			return nil, 0, fmt.Errorf("%w: field %q expects email string", ErrValidation, fld.Key)
		}
		s = strings.TrimSpace(s)
		addr, err := mail.ParseAddress(s)
		if err != nil || addr.Address != s || !strings.Contains(s, "@") {
			return nil, 0, fmt.Errorf("%w: field %q has invalid email %q", ErrValidation, fld.Key, s)
		}
		s = strings.ToLower(s)
		if err := checkRegex(s); err != nil {
			return nil, 0, err
		}
		addScore(s)
		return s, score, nil

	case FieldPhone:
		s, ok := toStrictString(raw)
		if !ok {
			return nil, 0, fmt.Errorf("%w: field %q expects phone string", ErrValidation, fld.Key)
		}
		s = strings.TrimSpace(s)
		if !phonePattern.MatchString(s) {
			return nil, 0, fmt.Errorf("%w: field %q has invalid phone %q", ErrValidation, fld.Key, s)
		}
		if err := checkRegex(s); err != nil {
			return nil, 0, err
		}
		addScore(s)
		return s, score, nil

	case FieldNumber:
		if n, ok := toInt64(raw); ok {
			addScore(strconv.FormatInt(n, 10))
			return n, score, nil
		}
		f, ok := toFloat64(raw)
		if !ok {
			return nil, 0, fmt.Errorf("%w: field %q expects number", ErrValidation, fld.Key)
		}
		addScore(strconv.FormatFloat(f, 'f', -1, 64))
		return f, score, nil

	case FieldSelect, FieldRadio:
		s, ok := toStrictString(raw)
		if !ok {
			return nil, 0, fmt.Errorf("%w: field %q expects option string", ErrValidation, fld.Key)
		}
		s = strings.TrimSpace(s)
		if !slices.Contains(fld.Options, s) {
			return nil, 0, fmt.Errorf("%w: field %q value %q not in options", ErrValidation, fld.Key, s)
		}
		if err := checkRegex(s); err != nil {
			return nil, 0, err
		}
		addScore(s)
		return s, score, nil

	case FieldMultiSelect:
		items := toStringSlice(raw)
		if len(items) == 0 {
			if fld.Required {
				return nil, 0, fmt.Errorf("%w: field %q requires at least one option", ErrValidation, fld.Key)
			}
			return []string{}, 0, nil
		}
		clean := make([]string, 0, len(items))
		seen := make(map[string]struct{}, len(items))
		for _, item := range items {
			opt := strings.TrimSpace(item)
			if !slices.Contains(fld.Options, opt) {
				return nil, 0, fmt.Errorf("%w: field %q option %q not allowed", ErrValidation, fld.Key, opt)
			}
			if _, dup := seen[opt]; !dup {
				seen[opt] = struct{}{}
				clean = append(clean, opt)
				addScore(opt)
			}
		}
		return clean, score, nil

	case FieldCheckbox:
		b, ok := toBool(raw)
		if !ok {
			return nil, 0, fmt.Errorf("%w: field %q expects boolean", ErrValidation, fld.Key)
		}
		if fld.Required && !b {
			return nil, 0, fmt.Errorf("%w: field %q must be checked", ErrValidation, fld.Key)
		}
		if b {
			addScore("true")
		} else {
			addScore("false")
		}
		return b, score, nil

	case FieldDate:
		s, ok := toStrictString(raw)
		if !ok {
			if t, isTime := raw.(time.Time); isTime {
				formatted := t.UTC().Format("2006-01-02")
				addScore(formatted)
				return formatted, score, nil
			}
			return nil, 0, fmt.Errorf("%w: field %q expects YYYY-MM-DD date", ErrValidation, fld.Key)
		}
		s = strings.TrimSpace(s)
		if _, err := time.Parse("2006-01-02", s); err != nil {
			if t, errRFC := time.Parse(time.RFC3339, s); errRFC == nil {
				s = t.UTC().Format("2006-01-02")
			} else {
				return nil, 0, fmt.Errorf("%w: field %q invalid date %q (expected YYYY-MM-DD)", ErrValidation, fld.Key, s)
			}
		}
		if err := checkRegex(s); err != nil {
			return nil, 0, err
		}
		addScore(s)
		return s, score, nil

	case FieldRating5:
		n, ok := toInt64(raw)
		if !ok || n < 1 || n > 5 {
			return nil, 0, fmt.Errorf("%w: field %q expects integer rating between 1 and 5", ErrValidation, fld.Key)
		}
		addScore(strconv.FormatInt(n, 10))
		return n, score, nil

	case FieldNPS10:
		n, ok := toInt64(raw)
		if !ok || n < 0 || n > 10 {
			return nil, 0, fmt.Errorf("%w: field %q expects integer NPS score between 0 and 10", ErrValidation, fld.Key)
		}
		addScore(strconv.FormatInt(n, 10))
		return n, score, nil

	case FieldFile:
		s, ok := toStrictString(raw)
		if !ok {
			return nil, 0, fmt.Errorf("%w: field %q expects file URL or identifier", ErrValidation, fld.Key)
		}
		s = strings.TrimSpace(s)
		if s == "" && fld.Required {
			return nil, 0, fmt.Errorf("%w: field %q file is required", ErrValidation, fld.Key)
		}
		if err := checkRegex(s); err != nil {
			return nil, 0, err
		}
		return s, score, nil

	default:
		return nil, 0, fmt.Errorf("%w: unsupported field type %q", ErrValidation, fld.Type)
	}
}

func isEmptyAnswer(v any) bool {
	if v == nil {
		return true
	}
	switch tv := v.(type) {
	case string:
		return strings.TrimSpace(tv) == ""
	case []string:
		return len(tv) == 0
	case []any:
		return len(tv) == 0
	default:
		return false
	}
}

func toStrictString(v any) (string, bool) {
	s, ok := v.(string)
	return s, ok
}

func stringifyScalar(v any) string {
	if v == nil {
		return ""
	}
	switch tv := v.(type) {
	case string:
		return strings.TrimSpace(tv)
	case bool:
		if tv {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(tv)
	case int64:
		return strconv.FormatInt(tv, 10)
	case float64:
		if tv == float64(int64(tv)) {
			return strconv.FormatInt(int64(tv), 10)
		}
		return strconv.FormatFloat(tv, 'f', -1, 64)
	case json.Number:
		return tv.String()
	default:
		return fmt.Sprint(tv)
	}
}

func answerValuesAsStrings(v any) []string {
	switch tv := v.(type) {
	case []string:
		out := make([]string, 0, len(tv))
		for _, item := range tv {
			out = append(out, strings.TrimSpace(item))
		}
		return out
	case []any:
		out := make([]string, 0, len(tv))
		for _, item := range tv {
			out = append(out, stringifyScalar(item))
		}
		return out
	default:
		return []string{stringifyScalar(v)}
	}
}

func toStringSlice(v any) []string {
	switch tv := v.(type) {
	case []string:
		return slices.Clone(tv)
	case []any:
		out := make([]string, 0, len(tv))
		for _, item := range tv {
			if s, ok := item.(string); ok {
				out = append(out, s)
			} else {
				out = append(out, stringifyScalar(item))
			}
		}
		return out
	case string:
		t := strings.TrimSpace(tv)
		if t == "" {
			return nil
		}
		return []string{t}
	default:
		return nil
	}
}

func toBool(v any) (bool, bool) {
	switch tv := v.(type) {
	case bool:
		return tv, true
	case string:
		switch strings.ToLower(strings.TrimSpace(tv)) {
		case "true", "1", "yes", "on":
			return true, true
		case "false", "0", "no", "off":
			return false, true
		}
	}
	return false, false
}

func toInt64(v any) (int64, bool) {
	switch tv := v.(type) {
	case int:
		return int64(tv), true
	case int8:
		return int64(tv), true
	case int16:
		return int64(tv), true
	case int32:
		return int64(tv), true
	case int64:
		return tv, true
	case uint:
		return int64(tv), true
	case uint32:
		return int64(tv), true
	case uint64:
		return int64(tv), true
	case float64:
		if tv == float64(int64(tv)) {
			return int64(tv), true
		}
		return 0, false
	case json.Number:
		n, err := tv.Int64()
		return n, err == nil
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(tv), 10, 64)
		return n, err == nil
	default:
		return 0, false
	}
}

func toFloat64(v any) (float64, bool) {
	switch tv := v.(type) {
	case float64:
		return tv, true
	case float32:
		return float64(tv), true
	case int:
		return float64(tv), true
	case int64:
		return float64(tv), true
	case json.Number:
		f, err := tv.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(tv), 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func formatAnswerForCSV(v any) string {
	if v == nil {
		return ""
	}
	switch tv := v.(type) {
	case []string:
		return strings.Join(tv, "; ")
	case []any:
		parts := make([]string, 0, len(tv))
		for _, item := range tv {
			parts = append(parts, stringifyScalar(item))
		}
		return strings.Join(parts, "; ")
	default:
		return stringifyScalar(v)
	}
}
