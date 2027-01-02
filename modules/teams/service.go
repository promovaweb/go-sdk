package teams

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"maps"
	"net/mail"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

const defaultInvitationTTL = 7 * 24 * time.Hour

// Option configures a Service instance.
type Option func(*Service)

// WithClock overrides the clock used for timestamps and expiration checks.
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.now = fn
		}
	}
}

// WithIDGenerator overrides the ID generator used for teams and invitations.
func WithIDGenerator(fn func() string) Option {
	return func(s *Service) {
		if fn != nil {
			s.newID = fn
		}
	}
}

// WithInvitationTTL sets the default TTL for newly created invitations.
func WithInvitationTTL(ttl time.Duration) Option {
	return func(s *Service) {
		if ttl > 0 {
			s.invitationTTL = ttl
		}
	}
}

// CreateTeamInput holds parameters for creating a team.
type CreateTeamInput struct {
	Name        string
	Slug        string
	OwnerUserID string
	Metadata    map[string]string
}

// InviteInput holds parameters for inviting a user to a team.
type InviteInput struct {
	TeamID    string
	Email     string
	Role      Role
	InvitedBy string
	TTL       time.Duration
}

// Service manages multi-tenant teams, memberships, and invitations.
// Every method requires a validated tenant in ctx via tenant.FromContext (fail-closed).
type Service struct {
	store         Store
	now           func() time.Time
	newID         func() string
	invitationTTL time.Duration
}

// NewService creates a Service backed by store.
// If store is nil, a new MemoryStore is created automatically.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	svc := &Service{
		store:         store,
		now:           func() time.Time { return time.Now().UTC() },
		newID:         defaultIDGenerator,
		invitationTTL: defaultInvitationTTL,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc
}

// CreateTeam creates a new team in the current tenant.
// If OwnerUserID is provided (or an authenticated actor exists in ctx), that user is added as RoleOwner.
func (s *Service) CreateTeam(ctx context.Context, input CreateTeamInput) (Team, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Team{}, err
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Team{}, fmt.Errorf("%w: name is required", ErrInvalidTeam)
	}

	slug := strings.TrimSpace(input.Slug)
	if slug == "" {
		slug = slugify(name)
	}
	if slug == "" {
		return Team{}, fmt.Errorf("%w: slug is required", ErrInvalidTeam)
	}

	now := s.now().UTC()
	team := Team{
		ID:        "tm_" + s.newID(),
		TenantID:  tenantID,
		Name:      name,
		Slug:      slug,
		Metadata:  maps.Clone(input.Metadata),
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.store.CreateTeam(ctx, team); err != nil {
		return Team{}, err
	}

	ownerID := strings.TrimSpace(input.OwnerUserID)
	if ownerID == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			ownerID = actor.ID
		}
	}
	if ownerID != "" {
		member := Member{
			TeamID:   team.ID,
			UserID:   ownerID,
			Role:     RoleOwner,
			JoinedAt: now,
		}
		if err := s.store.AddMember(ctx, tenantID, member); err != nil {
			return Team{}, err
		}
	}

	return team.Clone(), nil
}

// GetTeam retrieves a team by ID within the current tenant.
func (s *Service) GetTeam(ctx context.Context, teamID string) (Team, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Team{}, err
	}
	if strings.TrimSpace(teamID) == "" {
		return Team{}, ErrTeamNotFound
	}
	return s.store.GetTeam(ctx, tenantID, teamID)
}

// ListTeams returns all teams in the current tenant.
func (s *Service) ListTeams(ctx context.Context) ([]Team, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListTeams(ctx, tenantID)
}

// AddMember adds a user with the given role to a team in the current tenant.
func (s *Service) AddMember(ctx context.Context, teamID, userID string, role Role) (Member, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Member{}, err
	}
	if strings.TrimSpace(teamID) == "" {
		return Member{}, ErrTeamNotFound
	}
	if strings.TrimSpace(userID) == "" {
		return Member{}, fmt.Errorf("%w: user_id is required", ErrInvalidTeam)
	}
	if !role.Valid() {
		return Member{}, ErrInvalidRole
	}

	member := Member{
		TeamID:   teamID,
		UserID:   userID,
		Role:     role,
		JoinedAt: s.now().UTC(),
	}
	if err := s.store.AddMember(ctx, tenantID, member); err != nil {
		return Member{}, err
	}
	return member, nil
}

// UpdateMemberRole changes a member's role in a team.
// Demoting the last RoleOwner returns ErrLastOwner.
func (s *Service) UpdateMemberRole(ctx context.Context, teamID, userID string, role Role) (Member, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Member{}, err
	}
	if !role.Valid() {
		return Member{}, ErrInvalidRole
	}
	if err := s.store.UpdateMemberRole(ctx, tenantID, teamID, userID, role); err != nil {
		return Member{}, err
	}
	return s.store.GetMember(ctx, tenantID, teamID, userID)
}

// RemoveMember removes a user from a team.
// Removing the last RoleOwner returns ErrLastOwner.
func (s *Service) RemoveMember(ctx context.Context, teamID, userID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	return s.store.RemoveMember(ctx, tenantID, teamID, userID)
}

// ListMembers returns all members of a team in the current tenant.
func (s *Service) ListMembers(ctx context.Context, teamID string) ([]Member, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListMembers(ctx, tenantID, teamID)
}

// ListUserTeams returns all teams in the current tenant that userID belongs to.
func (s *Service) ListUserTeams(ctx context.Context, userID string) ([]Team, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(userID) == "" {
		return nil, nil
	}
	return s.store.ListUserTeams(ctx, tenantID, userID)
}

// Invite creates an expiring invitation for an email address to join a team.
// If InvitedBy is empty, the authenticated actor ID from identity.FromContext(ctx) is used.
func (s *Service) Invite(ctx context.Context, input InviteInput) (Invitation, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Invitation{}, err
	}
	if strings.TrimSpace(input.TeamID) == "" {
		return Invitation{}, ErrTeamNotFound
	}

	email := strings.TrimSpace(input.Email)
	if email == "" {
		return Invitation{}, fmt.Errorf("%w: email is required", ErrInvalidInvitation)
	}
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return Invitation{}, fmt.Errorf("%w: invalid email", ErrInvalidInvitation)
	}

	if !input.Role.Valid() {
		return Invitation{}, ErrInvalidRole
	}

	invitedBy := strings.TrimSpace(input.InvitedBy)
	if invitedBy == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			invitedBy = actor.ID
		}
	}

	ttl := input.TTL
	if ttl <= 0 {
		ttl = s.invitationTTL
	}

	now := s.now().UTC()
	inv := Invitation{
		ID:        "inv_" + s.newID(),
		TenantID:  tenantID,
		TeamID:    input.TeamID,
		Email:     strings.ToLower(addr.Address),
		Role:      input.Role,
		InvitedBy: invitedBy,
		ExpiresAt: now.Add(ttl),
		CreatedAt: now,
	}

	if err := s.store.CreateInvitation(ctx, inv); err != nil {
		return Invitation{}, err
	}
	return inv.Clone(), nil
}

// AcceptInvitation validates expiration and acceptance state, adds userID to the team,
// and marks the invitation as accepted.
// If userID is empty, the authenticated actor ID from identity.FromContext(ctx) is used.
func (s *Service) AcceptInvitation(ctx context.Context, invitationID, userID string) (Member, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Member{}, err
	}

	uid := strings.TrimSpace(userID)
	if uid == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			uid = actor.ID
		}
	}
	if uid == "" {
		return Member{}, fmt.Errorf("%w: user_id is required", ErrInvalidInvitation)
	}

	inv, err := s.store.GetInvitation(ctx, tenantID, invitationID)
	if err != nil {
		return Member{}, err
	}
	if inv.IsAccepted() {
		return Member{}, ErrInvitationAccepted
	}

	now := s.now().UTC()
	if inv.IsExpired(now) {
		return Member{}, ErrInvitationExpired
	}

	member := Member{
		TeamID:   inv.TeamID,
		UserID:   uid,
		Role:     inv.Role,
		JoinedAt: now,
	}
	if err := s.store.AddMember(ctx, tenantID, member); err != nil {
		return Member{}, err
	}

	acceptedAt := now
	inv.AcceptedAt = &acceptedAt
	if err := s.store.UpdateInvitation(ctx, inv); err != nil {
		return Member{}, err
	}

	return member, nil
}

// RevokeInvitation deletes a pending invitation in the current tenant.
func (s *Service) RevokeInvitation(ctx context.Context, invitationID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	return s.store.DeleteInvitation(ctx, tenantID, invitationID)
}

func defaultIDGenerator() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func slugify(s string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		isAlnum := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if isAlnum {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
