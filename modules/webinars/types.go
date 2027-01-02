package webinars

import (
	"errors"
	"maps"
	"slices"
	"time"
)

// Erros sentinelas do módulo webinars.
var (
	ErrNotFound            = errors.New("webinars: not found")
	ErrInvalidInput        = errors.New("webinars: invalid input")
	ErrDuplicateSlug       = errors.New("webinars: duplicate slug")
	ErrAlreadyRegistered   = errors.New("webinars: already registered")
	ErrInvalidStatus       = errors.New("webinars: invalid status")
	ErrRegistrationClosed  = errors.New("webinars: registration closed")
	ErrRedirectUnavailable = errors.New("webinars: redirect target unavailable")
	ErrNilDB               = errors.New("webinars: nil sql.DB")
)

// Tópicos de eventos publicados no runtime/events.Bus.
const (
	TopicSeriesCreated          = "webinar.series.created"
	TopicWebinarCreated         = "webinar.created"
	TopicWebinarUpdated         = "webinar.updated"
	TopicRegistrationCreated    = "webinar.registration.created"
	TopicRegistrationWaitlisted = "webinar.registration.waitlisted"
	TopicRegistrationPromoted   = "webinar.registration.promoted"
	TopicRegistrationConfirmed  = "webinar.registration.confirmed"
	TopicRegistrationCanceled   = "webinar.registration.canceled"
	TopicRegistrationCheckedIn  = "webinar.registration.checked_in"
	TopicReplayViewed           = "webinar.replay.viewed"
	TopicRegistrationNoShow     = "webinar.registration.no_show"
	TopicReminderDue            = "webinar.reminder.due"
	TopicFeedbackSubmitted      = "webinar.feedback.submitted"
)

// WebinarStatus representa o ciclo de vida de um webinar.
type WebinarStatus string

const (
	StatusDraft     WebinarStatus = "draft"
	StatusScheduled WebinarStatus = "scheduled"
	StatusLive      WebinarStatus = "live"
	StatusEnded     WebinarStatus = "ended"
	StatusCanceled  WebinarStatus = "canceled"
)

// Valid informa se o status do webinar é válido.
func (s WebinarStatus) Valid() bool {
	switch s {
	case StatusDraft, StatusScheduled, StatusLive, StatusEnded, StatusCanceled:
		return true
	default:
		return false
	}
}

// RegistrationStatus representa o estado de uma inscrição em webinar.
type RegistrationStatus string

const (
	RegistrationRegistered RegistrationStatus = "registered"
	RegistrationWaitlisted RegistrationStatus = "waitlisted"
	RegistrationConfirmed  RegistrationStatus = "confirmed"
	RegistrationAttended   RegistrationStatus = "attended"
	RegistrationNoShow     RegistrationStatus = "no_show"
	RegistrationCanceled   RegistrationStatus = "canceled"
	RegistrationRefunded   RegistrationStatus = "refunded"
)

// Valid informa se o status de inscrição é válido.
func (s RegistrationStatus) Valid() bool {
	switch s {
	case RegistrationRegistered,
		RegistrationWaitlisted,
		RegistrationConfirmed,
		RegistrationAttended,
		RegistrationNoShow,
		RegistrationCanceled,
		RegistrationRefunded:
		return true
	default:
		return false
	}
}

// RedirectPhase identifica a fase temporal de redirecionamento de um webinar.
type RedirectPhase string

const (
	PhasePre     RedirectPhase = "pre"
	PhaseLive    RedirectPhase = "live"
	PhaseReplay  RedirectPhase = "replay"
	PhaseExpired RedirectPhase = "expired"
)

// Host descreve um apresentador ou convidado do webinar.
type Host struct {
	Name      string `json:"name"`
	Role      string `json:"role,omitempty"`
	Bio       string `json:"bio,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

// Material descreve um material de apoio vinculado ao webinar.
type Material struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
}

// ReminderRule define uma regra de lembrete antes do início do webinar.
type ReminderRule struct {
	Key          string `json:"key"`
	OffsetBefore time.Duration `json:"offset_before"`
	Channel      string `json:"channel,omitempty"`
	Template     string `json:"template,omitempty"`
}

// Series agrupa múltiplos webinars relacionados.
type Series struct {
	ID          string            `json:"id"`
	TenantID    string            `json:"tenant_id"`
	Slug        string            `json:"slug"`
	Title       string            `json:"title"`
	Description string            `json:"description,omitempty"`
	CoverURL    string            `json:"cover_url,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedBy   string            `json:"created_by,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// Clone retorna uma cópia defensiva da série.
func (s Series) Clone() Series {
	c := s
	c.Metadata = maps.Clone(s.Metadata)
	return c
}

// Webinar representa um evento online ao vivo.
type Webinar struct {
	ID               string            `json:"id"`
	TenantID         string            `json:"tenant_id"`
	Slug             string            `json:"slug"`
	SeriesID         string            `json:"series_id,omitempty"`
	Title            string            `json:"title"`
	Subtitle         string            `json:"subtitle,omitempty"`
	Description      string            `json:"description,omitempty"`
	CoverURL         string            `json:"cover_url,omitempty"`
	ThumbnailURL     string            `json:"thumbnail_url,omitempty"`
	Timezone         string            `json:"timezone,omitempty"`
	StartsAt         time.Time         `json:"starts_at"`
	EndsAt           time.Time         `json:"ends_at"`
	Status           WebinarStatus     `json:"status"`
	Capacity         int               `json:"capacity"`
	PriceCents       int64             `json:"price_cents"`
	Currency         string            `json:"currency,omitempty"`
	Hosts            []Host            `json:"hosts,omitempty"`
	Materials        []Material        `json:"materials,omitempty"`
	RegistrationURL  string            `json:"registration_url,omitempty"`
	LiveURL          string            `json:"live_url,omitempty"`
	ReplayURL        string            `json:"replay_url,omitempty"`
	ExpiredURL       string            `json:"expired_url,omitempty"`
	LiveRedirectAt   *time.Time        `json:"live_redirect_at,omitempty"`
	ReplayRedirectAt *time.Time        `json:"replay_redirect_at,omitempty"`
	ReplayExpiresAt  *time.Time        `json:"replay_expires_at,omitempty"`
	Reminders        []ReminderRule    `json:"reminders,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty"`
	CreatedBy        string            `json:"created_by,omitempty"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

// Clone retorna uma cópia defensiva do webinar.
func (w Webinar) Clone() Webinar {
	c := w
	c.Hosts = slices.Clone(w.Hosts)
	c.Materials = slices.Clone(w.Materials)
	c.Reminders = slices.Clone(w.Reminders)
	c.Metadata = maps.Clone(w.Metadata)
	if w.LiveRedirectAt != nil {
		t := *w.LiveRedirectAt
		c.LiveRedirectAt = &t
	}
	if w.ReplayRedirectAt != nil {
		t := *w.ReplayRedirectAt
		c.ReplayRedirectAt = &t
	}
	if w.ReplayExpiresAt != nil {
		t := *w.ReplayExpiresAt
		c.ReplayExpiresAt = &t
	}
	return c
}

// Registration representa a inscrição de um participante em um webinar.
type Registration struct {
	ID             string             `json:"id"`
	TenantID       string             `json:"tenant_id"`
	WebinarID      string             `json:"webinar_id"`
	SeriesID       string             `json:"series_id,omitempty"`
	Status         RegistrationStatus `json:"status"`
	Email          string             `json:"email"`
	Name           string             `json:"name"`
	Phone          string             `json:"phone,omitempty"`
	ContactID      string             `json:"contact_id,omitempty"`
	UTMSource      string             `json:"utm_source,omitempty"`
	UTMMedium      string             `json:"utm_medium,omitempty"`
	UTMCampaign    string             `json:"utm_campaign,omitempty"`
	Answers        map[string]string  `json:"answers,omitempty"`
	PaidCents      int64              `json:"paid_cents"`
	CheckedInAt    *time.Time         `json:"checked_in_at,omitempty"`
	ReplayViewedAt *time.Time         `json:"replay_viewed_at,omitempty"`
	WatchSeconds   int                `json:"watch_seconds"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}

// Clone retorna uma cópia defensiva da inscrição.
func (r Registration) Clone() Registration {
	c := r
	c.Answers = maps.Clone(r.Answers)
	if r.CheckedInAt != nil {
		t := *r.CheckedInAt
		c.CheckedInAt = &t
	}
	if r.ReplayViewedAt != nil {
		t := *r.ReplayViewedAt
		c.ReplayViewedAt = &t
	}
	return c
}

// Feedback registra a avaliação de um participante sobre um webinar.
type Feedback struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	WebinarID      string    `json:"webinar_id"`
	RegistrationID string    `json:"registration_id,omitempty"`
	Email          string    `json:"email,omitempty"`
	Rating         int       `json:"rating"`
	Comment        string    `json:"comment,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// WebinarStats consolida métricas de inscrições, comparecimento, replay, receita e avaliação.
type WebinarStats struct {
	WebinarID       string         `json:"webinar_id"`
	TotalRegistered int            `json:"total_registered"`
	Waitlisted      int            `json:"waitlisted"`
	Attended        int            `json:"attended"`
	NoShow          int            `json:"no_show"`
	ShowUpRate      float64        `json:"show_up_rate"`
	ReplayViews     int            `json:"replay_views"`
	RevenueCents    int64          `json:"revenue_cents"`
	AvgRating       float64        `json:"avg_rating"`
	ByUTM           map[string]int `json:"by_utm,omitempty"`
}

// RedirectResult representa o destino calculado para redirecionamento de um webinar.
type RedirectResult struct {
	Phase     RedirectPhase `json:"phase"`
	TargetURL string        `json:"target_url"`
	WebinarID string        `json:"webinar_id"`
}

// ReminderDispatch registra o envio idempotente de um lembrete de webinar.
type ReminderDispatch struct {
	TenantID    string    `json:"tenant_id"`
	WebinarID   string    `json:"webinar_id"`
	ReminderKey string    `json:"reminder_key"`
	Channel     string    `json:"channel,omitempty"`
	Template    string    `json:"template,omitempty"`
	ScheduledAt time.Time `json:"scheduled_at"`
	DispatchedAt time.Time `json:"dispatched_at"`
}

// CreateSeriesInput define os dados para criação de uma série.
type CreateSeriesInput struct {
	Slug        string
	Title       string
	Description string
	CoverURL    string
	Metadata    map[string]string
}

// CreateWebinarInput define os dados para criação de um webinar.
type CreateWebinarInput struct {
	Slug             string
	SeriesID         string
	Title            string
	Subtitle         string
	Description      string
	CoverURL         string
	ThumbnailURL     string
	Timezone         string
	StartsAt         time.Time
	EndsAt           time.Time
	Status           WebinarStatus
	Capacity         int
	PriceCents       int64
	Currency         string
	Hosts            []Host
	Materials        []Material
	RegistrationURL  string
	LiveURL          string
	ReplayURL        string
	ExpiredURL       string
	LiveRedirectAt   *time.Time
	ReplayRedirectAt *time.Time
	ReplayExpiresAt  *time.Time
	Reminders        []ReminderRule
	Metadata         map[string]string
}

// UpdateWebinarInput define os campos atualizáveis de um webinar.
type UpdateWebinarInput struct {
	Title            *string
	Subtitle         *string
	Description      *string
	CoverURL         *string
	ThumbnailURL     *string
	Timezone         *string
	StartsAt         *time.Time
	EndsAt           *time.Time
	Status           *WebinarStatus
	Capacity         *int
	PriceCents       *int64
	Currency         *string
	Hosts            []Host
	Materials        []Material
	RegistrationURL  *string
	LiveURL          *string
	ReplayURL        *string
	ExpiredURL       *string
	LiveRedirectAt   *time.Time
	ReplayRedirectAt *time.Time
	ReplayExpiresAt  *time.Time
	Reminders        []ReminderRule
	Metadata         map[string]string
}

// ListWebinarsFilter filtra webinars na listagem.
type ListWebinarsFilter struct {
	SeriesID string
	Status   WebinarStatus
}

// RegisterInput define os dados para inscrição em um webinar ou série.
type RegisterInput struct {
	Email       string
	Name        string
	Phone       string
	ContactID   string
	UTMSource   string
	UTMMedium   string
	UTMCampaign string
	Answers     map[string]string
}

// FeedbackInput define os dados para envio de feedback.
type FeedbackInput struct {
	RegistrationID string
	Email          string
	Rating         int
	Comment        string
}
