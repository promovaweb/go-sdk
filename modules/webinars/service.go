package webinars

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"maps"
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

// ContactSyncFunc sincroniza um participante inscrito com um CRM externo,
// retornando o ContactID associado.
type ContactSyncFunc func(ctx context.Context, reg Registration) (contactID string, err error)

// Option configura o Service de webinars.
type Option func(*Service)

// WithEventBus configura o barramento runtime/events.Bus para publicação de eventos.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithContactSync configura um callback opcional para sincronização de contatos na inscrição.
func WithContactSync(fn ContactSyncFunc) Option {
	return func(s *Service) {
		s.contactSync = fn
	}
}

// WithClock sobrescreve o relógio utilizado pelo Service.
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.clock = fn
		}
	}
}

// WithIDGenerator sobrescreve o gerador de identificadores.
func WithIDGenerator(fn func() string) Option {
	return func(s *Service) {
		if fn != nil {
			s.idGen = fn
		}
	}
}

// Service orquestra operações multi-tenant fail-closed de webinars, séries e inscrições.
type Service struct {
	store       Store
	bus         *events.Bus
	contactSync ContactSyncFunc
	clock       func() time.Time
	idGen       func() string
	regMu       sync.Mutex
}

// NewService cria uma nova instância de Service.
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

func (s *Service) now() time.Time {
	return s.clock().UTC()
}

func (s *Service) publish(ctx context.Context, topic string, payload any) {
	if s.bus == nil {
		return
	}
	_, _ = s.bus.Publish(ctx, topic, payload, events.WithEventType(topic))
}

func actorID(ctx context.Context) string {
	if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
		return actor.ID
	}
	return ""
}

func defaultID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// CreateSeries cria uma nova série de webinars para o tenant do contexto.
func (s *Service) CreateSeries(ctx context.Context, in CreateSeriesInput) (Series, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Series{}, err
	}
	slug := strings.TrimSpace(in.Slug)
	title := strings.TrimSpace(in.Title)
	if slug == "" || title == "" {
		return Series{}, fmt.Errorf("%w: slug and title are required", ErrInvalidInput)
	}
	now := s.now()
	sr := Series{
		ID:          "ser_" + s.idGen(),
		TenantID:    tenantID,
		Slug:        slug,
		Title:       title,
		Description: strings.TrimSpace(in.Description),
		CoverURL:    strings.TrimSpace(in.CoverURL),
		Metadata:    maps.Clone(in.Metadata),
		CreatedBy:   actorID(ctx),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateSeries(ctx, sr); err != nil {
		return Series{}, err
	}
	s.publish(ctx, TopicSeriesCreated, sr)
	return sr, nil
}

// GetSeries retorna uma série pelo ID.
func (s *Service) GetSeries(ctx context.Context, seriesID string) (Series, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Series{}, err
	}
	if strings.TrimSpace(seriesID) == "" {
		return Series{}, ErrInvalidInput
	}
	return s.store.GetSeries(ctx, tenantID, seriesID)
}

// ListSeries lista todas as séries do tenant.
func (s *Service) ListSeries(ctx context.Context) ([]Series, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListSeries(ctx, tenantID)
}

// CreateWebinar cria um novo webinar para o tenant do contexto.
func (s *Service) CreateWebinar(ctx context.Context, in CreateWebinarInput) (Webinar, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Webinar{}, err
	}
	slug := strings.TrimSpace(in.Slug)
	title := strings.TrimSpace(in.Title)
	if slug == "" || title == "" {
		return Webinar{}, fmt.Errorf("%w: slug and title are required", ErrInvalidInput)
	}
	if in.Capacity < 0 || in.PriceCents < 0 {
		return Webinar{}, fmt.Errorf("%w: capacity and price_cents must be >= 0", ErrInvalidInput)
	}
	if in.SeriesID != "" {
		if _, err := s.store.GetSeries(ctx, tenantID, in.SeriesID); err != nil {
			return Webinar{}, err
		}
	}
	status := in.Status
	if status == "" {
		status = StatusScheduled
	}
	if !status.Valid() {
		return Webinar{}, ErrInvalidStatus
	}
	tz := strings.TrimSpace(in.Timezone)
	if tz == "" {
		tz = "UTC"
	}
	currency := strings.TrimSpace(in.Currency)
	if currency == "" {
		currency = "BRL"
	}
	now := s.now()
	w := Webinar{
		ID:               "web_" + s.idGen(),
		TenantID:         tenantID,
		Slug:             slug,
		SeriesID:         in.SeriesID,
		Title:            title,
		Subtitle:         strings.TrimSpace(in.Subtitle),
		Description:      strings.TrimSpace(in.Description),
		CoverURL:         strings.TrimSpace(in.CoverURL),
		ThumbnailURL:     strings.TrimSpace(in.ThumbnailURL),
		Timezone:         tz,
		StartsAt:         in.StartsAt.UTC(),
		EndsAt:           in.EndsAt.UTC(),
		Status:           status,
		Capacity:         in.Capacity,
		PriceCents:       in.PriceCents,
		Currency:         currency,
		Hosts:            slices.Clone(in.Hosts),
		Materials:        slices.Clone(in.Materials),
		RegistrationURL:  strings.TrimSpace(in.RegistrationURL),
		LiveURL:          strings.TrimSpace(in.LiveURL),
		ReplayURL:        strings.TrimSpace(in.ReplayURL),
		ExpiredURL:       strings.TrimSpace(in.ExpiredURL),
		LiveRedirectAt:   cloneTimePtr(in.LiveRedirectAt),
		ReplayRedirectAt: cloneTimePtr(in.ReplayRedirectAt),
		ReplayExpiresAt:  cloneTimePtr(in.ReplayExpiresAt),
		Reminders:        slices.Clone(in.Reminders),
		Metadata:         maps.Clone(in.Metadata),
		CreatedBy:        actorID(ctx),
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := s.store.CreateWebinar(ctx, w); err != nil {
		return Webinar{}, err
	}
	s.publish(ctx, TopicWebinarCreated, w)
	return w, nil
}

// GetWebinar retorna um webinar pelo ID.
func (s *Service) GetWebinar(ctx context.Context, webinarID string) (Webinar, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Webinar{}, err
	}
	if strings.TrimSpace(webinarID) == "" {
		return Webinar{}, ErrInvalidInput
	}
	return s.store.GetWebinar(ctx, tenantID, webinarID)
}

// GetBySlug retorna um webinar pelo slug.
func (s *Service) GetBySlug(ctx context.Context, slug string) (Webinar, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Webinar{}, err
	}
	if strings.TrimSpace(slug) == "" {
		return Webinar{}, ErrInvalidInput
	}
	return s.store.GetWebinarBySlug(ctx, tenantID, slug)
}

// UpdateWebinar atualiza campos de um webinar existente.
func (s *Service) UpdateWebinar(ctx context.Context, webinarID string, in UpdateWebinarInput) (Webinar, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Webinar{}, err
	}
	w, err := s.store.GetWebinar(ctx, tenantID, webinarID)
	if err != nil {
		return Webinar{}, err
	}
	if in.Title != nil {
		t := strings.TrimSpace(*in.Title)
		if t == "" {
			return Webinar{}, ErrInvalidInput
		}
		w.Title = t
	}
	if in.Subtitle != nil {
		w.Subtitle = strings.TrimSpace(*in.Subtitle)
	}
	if in.Description != nil {
		w.Description = strings.TrimSpace(*in.Description)
	}
	if in.CoverURL != nil {
		w.CoverURL = strings.TrimSpace(*in.CoverURL)
	}
	if in.ThumbnailURL != nil {
		w.ThumbnailURL = strings.TrimSpace(*in.ThumbnailURL)
	}
	if in.Timezone != nil {
		w.Timezone = strings.TrimSpace(*in.Timezone)
	}
	if in.StartsAt != nil {
		w.StartsAt = in.StartsAt.UTC()
	}
	if in.EndsAt != nil {
		w.EndsAt = in.EndsAt.UTC()
	}
	if in.Status != nil {
		if !in.Status.Valid() {
			return Webinar{}, ErrInvalidStatus
		}
		w.Status = *in.Status
	}
	if in.Capacity != nil {
		if *in.Capacity < 0 {
			return Webinar{}, ErrInvalidInput
		}
		w.Capacity = *in.Capacity
	}
	if in.PriceCents != nil {
		if *in.PriceCents < 0 {
			return Webinar{}, ErrInvalidInput
		}
		w.PriceCents = *in.PriceCents
	}
	if in.Currency != nil {
		w.Currency = strings.TrimSpace(*in.Currency)
	}
	if in.Hosts != nil {
		w.Hosts = slices.Clone(in.Hosts)
	}
	if in.Materials != nil {
		w.Materials = slices.Clone(in.Materials)
	}
	if in.RegistrationURL != nil {
		w.RegistrationURL = strings.TrimSpace(*in.RegistrationURL)
	}
	if in.LiveURL != nil {
		w.LiveURL = strings.TrimSpace(*in.LiveURL)
	}
	if in.ReplayURL != nil {
		w.ReplayURL = strings.TrimSpace(*in.ReplayURL)
	}
	if in.ExpiredURL != nil {
		w.ExpiredURL = strings.TrimSpace(*in.ExpiredURL)
	}
	if in.LiveRedirectAt != nil {
		w.LiveRedirectAt = cloneTimePtr(in.LiveRedirectAt)
	}
	if in.ReplayRedirectAt != nil {
		w.ReplayRedirectAt = cloneTimePtr(in.ReplayRedirectAt)
	}
	if in.ReplayExpiresAt != nil {
		w.ReplayExpiresAt = cloneTimePtr(in.ReplayExpiresAt)
	}
	if in.Reminders != nil {
		w.Reminders = slices.Clone(in.Reminders)
	}
	if in.Metadata != nil {
		w.Metadata = maps.Clone(in.Metadata)
	}
	w.UpdatedAt = s.now()
	if err := s.store.UpdateWebinar(ctx, w); err != nil {
		return Webinar{}, err
	}
	s.publish(ctx, TopicWebinarUpdated, w)
	return w, nil
}

// ListWebinars lista webinars do tenant aplicando o filtro informado.
func (s *Service) ListWebinars(ctx context.Context, filter ListWebinarsFilter) ([]Webinar, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListWebinars(ctx, tenantID, filter)
}

func isActiveSeat(status RegistrationStatus) bool {
	switch status {
	case RegistrationRegistered, RegistrationConfirmed, RegistrationAttended:
		return true
	default:
		return false
	}
}

// Register inscreve um participante em um webinar respeitando capacidade (lista de espera)
// e cobrança (PriceCents > 0 inicia como registered até ConfirmPayment; gratuito inicia como confirmed).
func (s *Service) Register(ctx context.Context, webinarID string, in RegisterInput) (Registration, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Registration{}, err
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	name := strings.TrimSpace(in.Name)
	if strings.TrimSpace(webinarID) == "" || email == "" || name == "" {
		return Registration{}, fmt.Errorf("%w: webinar_id, email and name are required", ErrInvalidInput)
	}

	s.regMu.Lock()
	defer s.regMu.Unlock()

	w, err := s.store.GetWebinar(ctx, tenantID, webinarID)
	if err != nil {
		return Registration{}, err
	}
	if w.Status == StatusCanceled || w.Status == StatusEnded {
		return Registration{}, ErrRegistrationClosed
	}

	existing, err := s.store.ListRegistrations(ctx, tenantID, webinarID, "")
	if err != nil {
		return Registration{}, err
	}
	activeCount := 0
	for _, r := range existing {
		if strings.EqualFold(r.Email, email) && r.Status != RegistrationCanceled && r.Status != RegistrationRefunded {
			return Registration{}, ErrAlreadyRegistered
		}
		if isActiveSeat(r.Status) {
			activeCount++
		}
	}

	status := RegistrationConfirmed
	if w.PriceCents > 0 {
		status = RegistrationRegistered
	}
	if w.Capacity > 0 && activeCount >= w.Capacity {
		status = RegistrationWaitlisted
	}

	now := s.now()
	reg := Registration{
		ID:          "reg_" + s.idGen(),
		TenantID:    tenantID,
		WebinarID:   w.ID,
		SeriesID:    w.SeriesID,
		Status:      status,
		Email:       email,
		Name:        name,
		Phone:       strings.TrimSpace(in.Phone),
		ContactID:   strings.TrimSpace(in.ContactID),
		UTMSource:   strings.TrimSpace(in.UTMSource),
		UTMMedium:   strings.TrimSpace(in.UTMMedium),
		UTMCampaign: strings.TrimSpace(in.UTMCampaign),
		Answers:     maps.Clone(in.Answers),
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if s.contactSync != nil && reg.ContactID == "" {
		if contactID, syncErr := s.contactSync(ctx, reg); syncErr == nil && contactID != "" {
			reg.ContactID = contactID
		}
	}

	if err := s.store.CreateRegistration(ctx, reg); err != nil {
		return Registration{}, err
	}

	if reg.Status == RegistrationWaitlisted {
		s.publish(ctx, TopicRegistrationWaitlisted, reg)
	} else {
		s.publish(ctx, TopicRegistrationCreated, reg)
	}
	return reg, nil
}

// RegisterSeries inscreve o participante em todos os webinars abertos de uma série.
func (s *Service) RegisterSeries(ctx context.Context, seriesID string, in RegisterInput) ([]Registration, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.GetSeries(ctx, tenantID, seriesID); err != nil {
		return nil, err
	}
	webinars, err := s.store.ListWebinars(ctx, tenantID, ListWebinarsFilter{SeriesID: seriesID})
	if err != nil {
		return nil, err
	}
	var out []Registration
	for _, w := range webinars {
		if w.Status == StatusCanceled || w.Status == StatusEnded {
			continue
		}
		reg, err := s.Register(ctx, w.ID, in)
		if err != nil {
			if err == ErrAlreadyRegistered {
				continue
			}
			return out, err
		}
		out = append(out, reg)
	}
	return out, nil
}

// CancelRegistration cancela uma inscrição e promove automaticamente o primeiro
// participante da lista de espera (waitlisted) caso uma vaga seja liberada.
func (s *Service) CancelRegistration(ctx context.Context, registrationID string) (Registration, *Registration, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Registration{}, nil, err
	}

	s.regMu.Lock()
	defer s.regMu.Unlock()

	reg, err := s.store.GetRegistration(ctx, tenantID, registrationID)
	if err != nil {
		return Registration{}, nil, err
	}
	wasActive := isActiveSeat(reg.Status)
	reg.Status = RegistrationCanceled
	reg.UpdatedAt = s.now()
	if err := s.store.UpdateRegistration(ctx, reg); err != nil {
		return Registration{}, nil, err
	}
	s.publish(ctx, TopicRegistrationCanceled, reg)

	if !wasActive {
		return reg, nil, nil
	}

	w, err := s.store.GetWebinar(ctx, tenantID, reg.WebinarID)
	if err != nil {
		return reg, nil, nil
	}

	waitlist, err := s.store.ListRegistrations(ctx, tenantID, reg.WebinarID, RegistrationWaitlisted)
	if err != nil || len(waitlist) == 0 {
		return reg, nil, nil
	}

	promoted := waitlist[0]
	if w.PriceCents > 0 {
		promoted.Status = RegistrationRegistered
	} else {
		promoted.Status = RegistrationConfirmed
	}
	promoted.UpdatedAt = s.now()
	if err := s.store.UpdateRegistration(ctx, promoted); err != nil {
		return reg, nil, err
	}
	s.publish(ctx, TopicRegistrationPromoted, promoted)
	return reg, &promoted, nil
}

// ConfirmPayment confirma o pagamento de uma inscrição paga, atualizando o status para confirmed.
func (s *Service) ConfirmPayment(ctx context.Context, registrationID string, paidCents int64) (Registration, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Registration{}, err
	}
	if paidCents < 0 {
		return Registration{}, ErrInvalidInput
	}
	reg, err := s.store.GetRegistration(ctx, tenantID, registrationID)
	if err != nil {
		return Registration{}, err
	}
	if reg.Status == RegistrationCanceled || reg.Status == RegistrationRefunded {
		return Registration{}, ErrInvalidStatus
	}
	reg.PaidCents = paidCents
	reg.Status = RegistrationConfirmed
	reg.UpdatedAt = s.now()
	if err := s.store.UpdateRegistration(ctx, reg); err != nil {
		return Registration{}, err
	}
	s.publish(ctx, TopicRegistrationConfirmed, reg)
	return reg, nil
}

// CheckIn registra a presença ao vivo de um participante.
func (s *Service) CheckIn(ctx context.Context, registrationID string) (Registration, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Registration{}, err
	}
	reg, err := s.store.GetRegistration(ctx, tenantID, registrationID)
	if err != nil {
		return Registration{}, err
	}
	if reg.Status == RegistrationCanceled || reg.Status == RegistrationRefunded {
		return Registration{}, ErrInvalidStatus
	}
	now := s.now()
	if reg.CheckedInAt == nil {
		reg.CheckedInAt = &now
	}
	reg.Status = RegistrationAttended
	reg.UpdatedAt = now
	if err := s.store.UpdateRegistration(ctx, reg); err != nil {
		return Registration{}, err
	}
	s.publish(ctx, TopicRegistrationCheckedIn, reg)
	return reg, nil
}

// RecordReplayView registra visualização de replay e acumula segundos assistidos.
func (s *Service) RecordReplayView(ctx context.Context, registrationID string, watchSeconds int) (Registration, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Registration{}, err
	}
	if watchSeconds < 0 {
		return Registration{}, ErrInvalidInput
	}
	reg, err := s.store.GetRegistration(ctx, tenantID, registrationID)
	if err != nil {
		return Registration{}, err
	}
	now := s.now()
	if reg.ReplayViewedAt == nil {
		reg.ReplayViewedAt = &now
	}
	reg.WatchSeconds += watchSeconds
	reg.UpdatedAt = now
	if err := s.store.UpdateRegistration(ctx, reg); err != nil {
		return Registration{}, err
	}
	s.publish(ctx, TopicReplayViewed, reg)
	return reg, nil
}

// MarkNoShow marca como no_show todos os inscritos (registered/confirmed) que não fizeram check-in.
func (s *Service) MarkNoShow(ctx context.Context, webinarID string) ([]Registration, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.GetWebinar(ctx, tenantID, webinarID); err != nil {
		return nil, err
	}
	regs, err := s.store.ListRegistrations(ctx, tenantID, webinarID, "")
	if err != nil {
		return nil, err
	}
	now := s.now()
	var updated []Registration
	for _, reg := range regs {
		if (reg.Status == RegistrationRegistered || reg.Status == RegistrationConfirmed) && reg.CheckedInAt == nil {
			reg.Status = RegistrationNoShow
			reg.UpdatedAt = now
			if err := s.store.UpdateRegistration(ctx, reg); err != nil {
				return updated, err
			}
			s.publish(ctx, TopicRegistrationNoShow, reg)
			updated = append(updated, reg)
		}
	}
	return updated, nil
}

// ExportRegistrationsCSV exporta as inscrições de um webinar em CSV usando infra/csv,
// com filtro opcional por status.
func (s *Service) ExportRegistrationsCSV(
	ctx context.Context,
	webinarID string,
	status RegistrationStatus,
	w io.Writer,
	opts sdkcsv.WriteOptions,
) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if _, err := s.store.GetWebinar(ctx, tenantID, webinarID); err != nil {
		return err
	}
	regs, err := s.store.ListRegistrations(ctx, tenantID, webinarID, status)
	if err != nil {
		return err
	}
	headers := []string{
		"id", "webinar_id", "status", "email", "name", "phone", "contact_id",
		"utm_source", "utm_medium", "utm_campaign", "paid_cents",
		"checked_in_at", "replay_viewed_at", "watch_seconds", "created_at",
	}
	return sdkcsv.Export(ctx, w, headers, regs, func(r Registration) []string {
		checkedIn := ""
		if r.CheckedInAt != nil {
			checkedIn = r.CheckedInAt.UTC().Format(time.RFC3339)
		}
		replayViewed := ""
		if r.ReplayViewedAt != nil {
			replayViewed = r.ReplayViewedAt.UTC().Format(time.RFC3339)
		}
		return []string{
			r.ID,
			r.WebinarID,
			string(r.Status),
			r.Email,
			r.Name,
			r.Phone,
			r.ContactID,
			r.UTMSource,
			r.UTMMedium,
			r.UTMCampaign,
			strconv.FormatInt(r.PaidCents, 10),
			checkedIn,
			replayViewed,
			strconv.Itoa(r.WatchSeconds),
			r.CreatedAt.UTC().Format(time.RFC3339),
		}
	}, opts)
}

// ProcessDueReminders processa de forma idempotente os lembretes vencidos dos webinars
// agendados do tenant e publica eventos no tópico webinar.reminder.due.
func (s *Service) ProcessDueReminders(ctx context.Context, now time.Time) ([]ReminderDispatch, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if now.IsZero() {
		now = s.now()
	}
	webinars, err := s.store.ListWebinars(ctx, tenantID, ListWebinarsFilter{Status: StatusScheduled})
	if err != nil {
		return nil, err
	}

	var dispatched []ReminderDispatch
	for _, w := range webinars {
		for idx, rule := range w.Reminders {
			key := strings.TrimSpace(rule.Key)
			if key == "" {
				key = fmt.Sprintf("rule_%d_%s", idx, rule.OffsetBefore.String())
			}
			scheduledAt := w.StartsAt.Add(-rule.OffsetBefore)
			if now.Before(scheduledAt) {
				continue
			}
			already, err := s.store.HasReminderDispatch(ctx, tenantID, w.ID, key)
			if err != nil {
				return dispatched, err
			}
			if already {
				continue
			}
			d := ReminderDispatch{
				TenantID:     tenantID,
				WebinarID:    w.ID,
				ReminderKey:  key,
				Channel:      rule.Channel,
				Template:     rule.Template,
				ScheduledAt:  scheduledAt.UTC(),
				DispatchedAt: now.UTC(),
			}
			if err := s.store.RecordReminderDispatch(ctx, d); err != nil {
				return dispatched, err
			}
			s.publish(ctx, TopicReminderDue, d)
			dispatched = append(dispatched, d)
		}
	}
	return dispatched, nil
}

// SubmitFeedback registra uma avaliação (1..5) de um participante para um webinar.
func (s *Service) SubmitFeedback(ctx context.Context, webinarID string, in FeedbackInput) (Feedback, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Feedback{}, err
	}
	if in.Rating < 1 || in.Rating > 5 {
		return Feedback{}, fmt.Errorf("%w: rating must be between 1 and 5", ErrInvalidInput)
	}
	if _, err := s.store.GetWebinar(ctx, tenantID, webinarID); err != nil {
		return Feedback{}, err
	}
	fb := Feedback{
		ID:             "fb_" + s.idGen(),
		TenantID:       tenantID,
		WebinarID:      webinarID,
		RegistrationID: strings.TrimSpace(in.RegistrationID),
		Email:          strings.ToLower(strings.TrimSpace(in.Email)),
		Rating:         in.Rating,
		Comment:        strings.TrimSpace(in.Comment),
		CreatedAt:      s.now(),
	}
	if err := s.store.CreateFeedback(ctx, fb); err != nil {
		return Feedback{}, err
	}
	s.publish(ctx, TopicFeedbackSubmitted, fb)
	return fb, nil
}

// GetStats consolida as métricas do webinar (inscrições, waitlist, comparecimento,
// taxa de show-up, replays, receita em centavos, média de avaliação e origem UTM).
func (s *Service) GetStats(ctx context.Context, webinarID string) (WebinarStats, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return WebinarStats{}, err
	}
	if _, err := s.store.GetWebinar(ctx, tenantID, webinarID); err != nil {
		return WebinarStats{}, err
	}
	regs, err := s.store.ListRegistrations(ctx, tenantID, webinarID, "")
	if err != nil {
		return WebinarStats{}, err
	}
	feedbacks, err := s.store.ListFeedbacks(ctx, tenantID, webinarID)
	if err != nil {
		return WebinarStats{}, err
	}

	stats := WebinarStats{
		WebinarID: webinarID,
		ByUTM:     make(map[string]int),
	}
	eligibleForShowUp := 0
	for _, r := range regs {
		if r.Status != RegistrationCanceled && r.Status != RegistrationRefunded {
			if r.Status == RegistrationWaitlisted {
				stats.Waitlisted++
			} else {
				stats.TotalRegistered++
				eligibleForShowUp++
			}
			if r.UTMSource != "" {
				stats.ByUTM[r.UTMSource]++
			}
		}
		if r.Status == RegistrationAttended || r.CheckedInAt != nil {
			stats.Attended++
		}
		if r.Status == RegistrationNoShow {
			stats.NoShow++
		}
		if r.ReplayViewedAt != nil {
			stats.ReplayViews++
		}
		if r.Status != RegistrationRefunded {
			stats.RevenueCents += r.PaidCents
		}
	}
	if eligibleForShowUp > 0 {
		stats.ShowUpRate = float64(stats.Attended) / float64(eligibleForShowUp)
	}
	if len(feedbacks) > 0 {
		sum := 0
		for _, fb := range feedbacks {
			sum += fb.Rating
		}
		stats.AvgRating = float64(sum) / float64(len(feedbacks))
	}
	return stats, nil
}

func cloneTimePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := t.UTC()
	return &v
}
