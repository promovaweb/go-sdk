// Package accounts provides multi-tenant account management, role-based membership,
// and expiring invitations using fail-closed tenant isolation.
package accounts

import (
	"errors"
	"maps"
	"time"
)

// Role represents a member's permission level within an account.
type Role string

const (
	// RoleOwner has full administrative control over the account, including ownership transfer.
	RoleOwner Role = "owner"
	// RoleAdmin can manage account settings, members, and invitations.
	RoleAdmin Role = "admin"
	// RoleMember is a standard participating account member.
	RoleMember Role = "member"
	// RoleViewer has read-only access to account resources.
	RoleViewer Role = "viewer"
)

// Valid reports whether r is one of the supported account roles.
func (r Role) Valid() bool {
	switch r {
	case RoleOwner, RoleAdmin, RoleMember, RoleViewer:
		return true
	default:
		return false
	}
}

// String returns the string representation of the role.
func (r Role) String() string {
	return string(r)
}

var (
	// ErrAccountNotFound indicates that the requested account does not exist in the tenant.
	ErrAccountNotFound = errors.New("accounts: account not found")
	// ErrAccountExists indicates that an account with the same ID or slug already exists in the tenant.
	ErrAccountExists = errors.New("accounts: account already exists")
	// ErrInvalidAccount indicates that account input fields are invalid.
	ErrInvalidAccount = errors.New("accounts: invalid account")
	// ErrInvalidRole indicates that the provided role is not supported.
	ErrInvalidRole = errors.New("accounts: invalid role")
	// ErrMemberNotFound indicates that the user is not a member of the account.
	ErrMemberNotFound = errors.New("accounts: member not found")
	// ErrMemberExists indicates that the user is already a member of the account.
	ErrMemberExists = errors.New("accounts: member already exists")
	// ErrLastOwner indicates that removing or demoting the last owner of an account is forbidden.
	ErrLastOwner = errors.New("accounts: cannot remove or demote last owner")
	// ErrInvitationNotFound indicates that the invitation does not exist in the tenant.
	ErrInvitationNotFound = errors.New("accounts: invitation not found")
	// ErrInvitationExpired indicates that the invitation has passed its expiration time.
	ErrInvitationExpired = errors.New("accounts: invitation expired")
	// ErrInvitationAccepted indicates that the invitation has already been accepted.
	ErrInvitationAccepted = errors.New("accounts: invitation already accepted")
	// ErrInvalidInvitation indicates that invitation input fields are invalid.
	ErrInvalidInvitation = errors.New("accounts: invalid invitation")
)

// Account represents a tenant-scoped account.
type Account struct {
	ID        string            `json:"id"`
	TenantID  string            `json:"tenant_id"`
	Name      string            `json:"name"`
	Slug      string            `json:"slug"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// Clone returns a deep copy of the account with defensively cloned Metadata.
func (a Account) Clone() Account {
	cloned := a
	cloned.Metadata = maps.Clone(a.Metadata)
	return cloned
}

// Member represents a user's membership and role in an account.
type Member struct {
	AccountID string    `json:"account_id"`
	UserID    string    `json:"user_id"`
	Role      Role      `json:"role"`
	JoinedAt  time.Time `json:"joined_at"`
}

// Invitation represents a pending or accepted invitation to join an account.
type Invitation struct {
	ID         string     `json:"id"`
	TenantID   string     `json:"tenant_id"`
	AccountID  string     `json:"account_id"`
	Email      string     `json:"email"`
	Role       Role       `json:"role"`
	InvitedBy  string     `json:"invited_by"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// Clone returns a deep copy of the invitation with defensively cloned AcceptedAt.
func (i Invitation) Clone() Invitation {
	cloned := i
	if i.AcceptedAt != nil {
		ts := *i.AcceptedAt
		cloned.AcceptedAt = &ts
	}
	return cloned
}

// IsExpired reports whether the invitation has expired relative to now.
func (i Invitation) IsExpired(now time.Time) bool {
	return !i.ExpiresAt.IsZero() && !now.Before(i.ExpiresAt)
}

// IsAccepted reports whether the invitation has already been accepted.
func (i Invitation) IsAccepted() bool {
	return i.AcceptedAt != nil
}
