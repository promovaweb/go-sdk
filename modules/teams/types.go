// Package teams provides multi-tenant team management, role-based membership,
// and expiring invitations using fail-closed tenant isolation.
package teams

import (
	"errors"
	"maps"
	"time"
)

// Role represents a member's permission level within a team.
type Role string

const (
	// RoleOwner has full administrative control over the team, including ownership transfer.
	RoleOwner Role = "owner"
	// RoleAdmin can manage team settings, members, and invitations.
	RoleAdmin Role = "admin"
	// RoleMember is a standard participating team member.
	RoleMember Role = "member"
	// RoleViewer has read-only access to team resources.
	RoleViewer Role = "viewer"
)

// Valid reports whether r is one of the supported team roles.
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
	// ErrTeamNotFound indicates that the requested team does not exist in the tenant.
	ErrTeamNotFound = errors.New("teams: team not found")
	// ErrTeamExists indicates that a team with the same ID or slug already exists in the tenant.
	ErrTeamExists = errors.New("teams: team already exists")
	// ErrInvalidTeam indicates that team input fields are invalid.
	ErrInvalidTeam = errors.New("teams: invalid team")
	// ErrInvalidRole indicates that the provided role is not supported.
	ErrInvalidRole = errors.New("teams: invalid role")
	// ErrMemberNotFound indicates that the user is not a member of the team.
	ErrMemberNotFound = errors.New("teams: member not found")
	// ErrMemberExists indicates that the user is already a member of the team.
	ErrMemberExists = errors.New("teams: member already exists")
	// ErrLastOwner indicates that removing or demoting the last owner of a team is forbidden.
	ErrLastOwner = errors.New("teams: cannot remove or demote last owner")
	// ErrInvitationNotFound indicates that the invitation does not exist in the tenant.
	ErrInvitationNotFound = errors.New("teams: invitation not found")
	// ErrInvitationExpired indicates that the invitation has passed its expiration time.
	ErrInvitationExpired = errors.New("teams: invitation expired")
	// ErrInvitationAccepted indicates that the invitation has already been accepted.
	ErrInvitationAccepted = errors.New("teams: invitation already accepted")
	// ErrInvalidInvitation indicates that invitation input fields are invalid.
	ErrInvalidInvitation = errors.New("teams: invalid invitation")
)

// Team represents a tenant-scoped team.
type Team struct {
	ID        string            `json:"id"`
	TenantID  string            `json:"tenant_id"`
	Name      string            `json:"name"`
	Slug      string            `json:"slug"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// Clone returns a deep copy of the team with defensively cloned Metadata.
func (t Team) Clone() Team {
	cloned := t
	cloned.Metadata = maps.Clone(t.Metadata)
	return cloned
}

// Member represents a user's membership and role in a team.
type Member struct {
	TeamID   string    `json:"team_id"`
	UserID   string    `json:"user_id"`
	Role     Role      `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

// Invitation represents a pending or accepted invitation to join a team.
type Invitation struct {
	ID         string     `json:"id"`
	TenantID   string     `json:"tenant_id"`
	TeamID     string     `json:"team_id"`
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
