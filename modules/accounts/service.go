package accounts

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

// WithIDGenerator overrides the ID generator used for accounts and invitations.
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

// CreateAccountInput holds parameters for creating an account.
type CreateAccountInput struct {
	Name        string
	Slug        string
	OwnerUserID string
	Metadata    map[string]string
}

// UpdateAccountInput holds parameters for updating an account.
type UpdateAccountInput struct {
	Name     string
	Slug     string
	Metadata map[string]string
}

// InviteInput holds parameters for inviting a user to an account.
type InviteInput struct {
	AccountID string
	Email     string
	Role      Role
	InvitedBy string
	TTL       time.Duration
}

// Service manages multi-tenant accounts, memberships, and invitations.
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

// CreateAccount creates a new account in the current tenant.
// If OwnerUserID is provided (or an authenticated actor exists in ctx), that user is added as RoleOwner.
func (s *Service) CreateAccount(ctx context.Context, input CreateAccountInput) (Account, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Account{}, err
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Account{}, fmt.Errorf("%w: name is required", ErrInvalidAccount)
	}

	slug := strings.TrimSpace(input.Slug)
	if slug == "" {
		slug = slugify(name)
	}
	if slug == "" {
		return Account{}, fmt.Errorf("%w: slug is required", ErrInvalidAccount)
	}

	now := s.now().UTC()
	account := Account{
		ID:        "acc_" + s.newID(),
		TenantID:  tenantID,
		Name:      name,
		Slug:      slug,
		Metadata:  maps.Clone(input.Metadata),
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.store.CreateAccount(ctx, account); err != nil {
		return Account{}, err
	}

	ownerID := strings.TrimSpace(input.OwnerUserID)
	if ownerID == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			ownerID = actor.ID
		}
	}
	if ownerID != "" {
		member := Member{
			AccountID: account.ID,
			UserID:    ownerID,
			Role:      RoleOwner,
			JoinedAt:  now,
		}
		if err := s.store.AddMember(ctx, tenantID, member); err != nil {
			return Account{}, err
		}
	}

	return account.Clone(), nil
}

// GetAccount retrieves an account by ID within the current tenant.
func (s *Service) GetAccount(ctx context.Context, accountID string) (Account, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Account{}, err
	}
	if strings.TrimSpace(accountID) == "" {
		return Account{}, ErrAccountNotFound
	}
	return s.store.GetAccount(ctx, tenantID, accountID)
}

// ListAccounts returns all accounts in the current tenant.
func (s *Service) ListAccounts(ctx context.Context) ([]Account, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListAccounts(ctx, tenantID)
}

// UpdateAccount updates an account's name, slug, and/or metadata within the current tenant.
func (s *Service) UpdateAccount(ctx context.Context, accountID string, input UpdateAccountInput) (Account, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Account{}, err
	}
	if strings.TrimSpace(accountID) == "" {
		return Account{}, ErrAccountNotFound
	}

	existing, err := s.store.GetAccount(ctx, tenantID, accountID)
	if err != nil {
		return Account{}, err
	}

	if name := strings.TrimSpace(input.Name); name != "" {
		existing.Name = name
	}
	if slug := strings.TrimSpace(input.Slug); slug != "" {
		existing.Slug = slug
	}
	if input.Metadata != nil {
		existing.Metadata = maps.Clone(input.Metadata)
	}
	existing.UpdatedAt = s.now().UTC()

	if err := s.store.UpdateAccount(ctx, existing); err != nil {
		return Account{}, err
	}
	return existing.Clone(), nil
}

// DeleteAccount removes an account and its associated memberships and invitations in the current tenant.
func (s *Service) DeleteAccount(ctx context.Context, accountID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(accountID) == "" {
		return ErrAccountNotFound
	}
	return s.store.DeleteAccount(ctx, tenantID, accountID)
}

// AddMember adds a user with the given role to an account in the current tenant.
func (s *Service) AddMember(ctx context.Context, accountID, userID string, role Role) (Member, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Member{}, err
	}
	if strings.TrimSpace(accountID) == "" {
		return Member{}, ErrAccountNotFound
	}
	if strings.TrimSpace(userID) == "" {
		return Member{}, fmt.Errorf("%w: user_id is required", ErrInvalidAccount)
	}
	if !role.Valid() {
		return Member{}, ErrInvalidRole
	}

	member := Member{
		AccountID: accountID,
		UserID:    userID,
		Role:      role,
		JoinedAt:  s.now().UTC(),
	}
	if err := s.store.AddMember(ctx, tenantID, member); err != nil {
		return Member{}, err
	}
	return member, nil
}

// UpdateMemberRole changes a member's role in an account.
// Demoting the last RoleOwner returns ErrLastOwner.
func (s *Service) UpdateMemberRole(ctx context.Context, accountID, userID string, role Role) (Member, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Member{}, err
	}
	if !role.Valid() {
		return Member{}, ErrInvalidRole
	}
	if err := s.store.UpdateMemberRole(ctx, tenantID, accountID, userID, role); err != nil {
		return Member{}, err
	}
	return s.store.GetMember(ctx, tenantID, accountID, userID)
}

// RemoveMember removes a user from an account.
// Removing the last RoleOwner returns ErrLastOwner.
func (s *Service) RemoveMember(ctx context.Context, accountID, userID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	return s.store.RemoveMember(ctx, tenantID, accountID, userID)
}

// ListMembers returns all members of an account in the current tenant.
func (s *Service) ListMembers(ctx context.Context, accountID string) ([]Member, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListMembers(ctx, tenantID, accountID)
}

// ListUserAccounts returns all accounts in the current tenant that userID belongs to.
func (s *Service) ListUserAccounts(ctx context.Context, userID string) ([]Account, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(userID) == "" {
		return nil, nil
	}
	return s.store.ListUserAccounts(ctx, tenantID, userID)
}

// Invite creates an expiring invitation for an email address to join an account.
// If InvitedBy is empty, the authenticated actor ID from identity.FromContext(ctx) is used.
func (s *Service) Invite(ctx context.Context, input InviteInput) (Invitation, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Invitation{}, err
	}
	if strings.TrimSpace(input.AccountID) == "" {
		return Invitation{}, ErrAccountNotFound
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
		AccountID: input.AccountID,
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

// AcceptInvitation validates expiration and acceptance state, adds userID to the account,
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
		AccountID: inv.AccountID,
		UserID:    uid,
		Role:      inv.Role,
		JoinedAt:  now,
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
