package sharelinks

import (
	"context"
	"errors"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// EventAccessed é o nome do evento publicado no runtime/events quando um link é acessado.
const EventAccessed = "sharelinks.accessed"

// ServiceOption configura opções do Service.
type ServiceOption func(*Service)

// WithEventBus conecta um barramento runtime/events para emissão de sharelinks.accessed.
func WithEventBus(bus *events.Bus) ServiceOption {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithClock permite injetar um relógio customizado em testes determinísticos.
func WithClock(now func() time.Time) ServiceOption {
	return func(s *Service) {
		if now != nil {
			s.now = now
		}
	}
}

// Service orquestra criação, resolução pública, revogação e auditoria de links.
type Service struct {
	store Store
	bus   *events.Bus
	now   func() time.Time
}

// NewService cria um Service sobre a implementação Store informada.
func NewService(store Store, opts ...ServiceOption) *Service {
	s := &Service{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// Create gera um novo ShareLink no tenant atual e devolve o token opaco em texto puro
// apenas nesta chamada. O token não é persistido.
func (s *Service) Create(ctx context.Context, in CreateInput) (ShareLink, string, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return ShareLink{}, "", err
	}
	if in.ResourceType == "" || in.ResourceID == "" || !in.Scope.Valid() || in.MaxViews < 0 {
		return ShareLink{}, "", ErrInvalidInput
	}
	id, err := generateID("lnk")
	if err != nil {
		return ShareLink{}, "", err
	}
	plainToken, err := generateOpaqueToken()
	if err != nil {
		return ShareLink{}, "", err
	}
	pwHash, err := HashPassword(in.Password)
	if err != nil {
		return ShareLink{}, "", err
	}
	var createdBy string
	if actor, ok := identity.FromContext(ctx); ok && actor.ID != "" {
		createdBy = actor.ID
	}
	link := ShareLink{
		ID:           id,
		TenantID:     t,
		TokenHash:    HashToken(plainToken),
		ResourceType: in.ResourceType,
		ResourceID:   in.ResourceID,
		Scope:        in.Scope,
		PasswordHash: pwHash,
		MaxViews:     in.MaxViews,
		ViewCount:    0,
		ExpiresAt:    CloneTime(in.ExpiresAt),
		CreatedBy:    createdBy,
		Metadata:     CloneMetadata(in.Metadata),
		CreatedAt:    s.now(),
	}
	if err := s.store.Create(ctx, link); err != nil {
		return ShareLink{}, "", err
	}
	return link, plainToken, nil
}

// Resolve valida um token opaco público (sem exigir tenant no contexto),
// aplica revogação, expiração, senha opcional e limite MaxViews, incrementa
// ViewCount atomicamente, grava AccessLog e emite sharelinks.accessed.
func (s *Service) Resolve(ctx context.Context, plainToken string, in ResolveInput) (ShareLink, error) {
	if plainToken == "" {
		return ShareLink{}, ErrNotFound
	}
	tokenHash := HashToken(plainToken)
	link, err := s.store.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return ShareLink{}, err
	}
	if !VerifyTokenHash(plainToken, link.TokenHash) {
		return ShareLink{}, ErrNotFound
	}

	now := s.now()
	if link.RevokedAt != nil {
		s.recordAccess(ctx, link, in, false, "revoked", now)
		return ShareLink{}, ErrRevoked
	}
	if link.ExpiresAt != nil && now.After(*link.ExpiresAt) {
		s.recordAccess(ctx, link, in, false, "expired", now)
		return ShareLink{}, ErrExpired
	}
	if link.PasswordHash != "" {
		if in.Password == "" {
			s.recordAccess(ctx, link, in, false, "password_required", now)
			return ShareLink{}, ErrPasswordRequired
		}
		if !VerifyPassword(in.Password, link.PasswordHash) {
			s.recordAccess(ctx, link, in, false, "invalid_password", now)
			return ShareLink{}, ErrInvalidPassword
		}
	}

	updated, err := s.store.IncrementViewCount(ctx, link.ID, link.MaxViews)
	if err != nil {
		if errors.Is(err, ErrMaxViewsReached) {
			s.recordAccess(ctx, link, in, false, "max_views_reached", now)
		}
		return ShareLink{}, err
	}

	s.recordAccess(ctx, updated, in, true, "ok", now)
	return updated, nil
}

func (s *Service) recordAccess(ctx context.Context, link ShareLink, in ResolveInput, allowed bool, reason string, at time.Time) {
	logID, err := generateID("lgl")
	if err != nil {
		return
	}
	entry := AccessLog{
		ID:         logID,
		TenantID:   link.TenantID,
		LinkID:     link.ID,
		IP:         in.IP,
		UserAgent:  in.UserAgent,
		Allowed:    allowed,
		Reason:     reason,
		AccessedAt: at,
	}
	_ = s.store.AppendAccessLog(ctx, entry)

	if s.bus != nil {
		payload := map[string]any{
			"link_id":       link.ID,
			"tenant_id":     link.TenantID,
			"resource_type": link.ResourceType,
			"resource_id":   link.ResourceID,
			"scope":         string(link.Scope),
			"allowed":       allowed,
			"reason":        reason,
			"ip":            in.IP,
			"accessed_at":   at,
		}
		_, _ = s.bus.Publish(ctx, EventAccessed, payload)
	}
}

// Revoke revoga imediatamente um link pertencente ao tenant atual.
func (s *Service) Revoke(ctx context.Context, id string) error {
	t, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if id == "" {
		return ErrInvalidInput
	}
	return s.store.Revoke(ctx, t, id, s.now())
}

// ListByResource lista os links criados para um recurso no tenant atual.
func (s *Service) ListByResource(ctx context.Context, resourceType, resourceID string) ([]ShareLink, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if resourceType == "" || resourceID == "" {
		return nil, ErrInvalidInput
	}
	return s.store.ListByResource(ctx, t, resourceType, resourceID)
}

// ListAccessLogs lista os logs de acesso de um link no tenant atual.
func (s *Service) ListAccessLogs(ctx context.Context, linkID string) ([]AccessLog, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if linkID == "" {
		return nil, ErrInvalidInput
	}
	return s.store.ListAccessLogs(ctx, t, linkID)
}

// PruneExpired remove links expirados do tenant atual.
func (s *Service) PruneExpired(ctx context.Context) (int64, error) {
	t, err := tenant.Require(ctx)
	if err != nil {
		return 0, err
	}
	return s.store.PruneExpired(ctx, t, s.now())
}
