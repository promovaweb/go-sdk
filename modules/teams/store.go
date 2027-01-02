package teams

import (
	"context"
	"sort"
	"sync"
)

// Store defines the persistence contract for teams, members, and invitations.
// All operations must enforce strict isolation by tenantID.
type Store interface {
	CreateTeam(ctx context.Context, team Team) error
	GetTeam(ctx context.Context, tenantID, teamID string) (Team, error)
	ListTeams(ctx context.Context, tenantID string) ([]Team, error)

	AddMember(ctx context.Context, tenantID string, member Member) error
	GetMember(ctx context.Context, tenantID, teamID, userID string) (Member, error)
	UpdateMemberRole(ctx context.Context, tenantID, teamID, userID string, role Role) error
	RemoveMember(ctx context.Context, tenantID, teamID, userID string) error
	ListMembers(ctx context.Context, tenantID, teamID string) ([]Member, error)
	ListUserTeams(ctx context.Context, tenantID, userID string) ([]Team, error)

	CreateInvitation(ctx context.Context, inv Invitation) error
	GetInvitation(ctx context.Context, tenantID, invitationID string) (Invitation, error)
	UpdateInvitation(ctx context.Context, inv Invitation) error
	DeleteInvitation(ctx context.Context, tenantID, invitationID string) error
}

// MemoryStore is a thread-safe, in-memory implementation of Store isolated by TenantID.
type MemoryStore struct {
	mu          sync.RWMutex
	teams       map[string]map[string]Team              // tenantID -> teamID -> Team
	slugs       map[string]map[string]string            // tenantID -> slug -> teamID
	members     map[string]map[string]map[string]Member // tenantID -> teamID -> userID -> Member
	invitations map[string]map[string]Invitation        // tenantID -> invitationID -> Invitation
}

// NewMemoryStore creates an initialized MemoryStore ready for concurrent use.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		teams:       make(map[string]map[string]Team),
		slugs:       make(map[string]map[string]string),
		members:     make(map[string]map[string]map[string]Member),
		invitations: make(map[string]map[string]Invitation),
	}
}

// CreateTeam stores a new team within its tenant, rejecting duplicate IDs or slugs.
func (s *MemoryStore) CreateTeam(_ context.Context, team Team) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantTeams := s.teams[team.TenantID]
	if tenantTeams == nil {
		tenantTeams = make(map[string]Team)
		s.teams[team.TenantID] = tenantTeams
	}
	if _, exists := tenantTeams[team.ID]; exists {
		return ErrTeamExists
	}

	tenantSlugs := s.slugs[team.TenantID]
	if tenantSlugs == nil {
		tenantSlugs = make(map[string]string)
		s.slugs[team.TenantID] = tenantSlugs
	}
	if _, exists := tenantSlugs[team.Slug]; exists {
		return ErrTeamExists
	}

	tenantTeams[team.ID] = team.Clone()
	tenantSlugs[team.Slug] = team.ID
	return nil
}

// GetTeam retrieves a team by ID within the specified tenant.
func (s *MemoryStore) GetTeam(_ context.Context, tenantID, teamID string) (Team, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	team, ok := s.teams[tenantID][teamID]
	if !ok {
		return Team{}, ErrTeamNotFound
	}
	return team.Clone(), nil
}

// ListTeams returns all teams belonging to the specified tenant, ordered by CreatedAt then ID.
func (s *MemoryStore) ListTeams(_ context.Context, tenantID string) ([]Team, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantTeams := s.teams[tenantID]
	result := make([]Team, 0, len(tenantTeams))
	for _, team := range tenantTeams {
		result = append(result, team.Clone())
	}
	sort.Slice(result, func(i, j int) bool {
		if !result[i].CreatedAt.Equal(result[j].CreatedAt) {
			return result[i].CreatedAt.Before(result[j].CreatedAt)
		}
		return result[i].ID < result[j].ID
	})
	return result, nil
}

// AddMember adds a user to a team within the specified tenant.
func (s *MemoryStore) AddMember(_ context.Context, tenantID string, member Member) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.teams[tenantID][member.TeamID]; !ok {
		return ErrTeamNotFound
	}

	tenantMembers := s.members[tenantID]
	if tenantMembers == nil {
		tenantMembers = make(map[string]map[string]Member)
		s.members[tenantID] = tenantMembers
	}
	teamMembers := tenantMembers[member.TeamID]
	if teamMembers == nil {
		teamMembers = make(map[string]Member)
		tenantMembers[member.TeamID] = teamMembers
	}
	if _, exists := teamMembers[member.UserID]; exists {
		return ErrMemberExists
	}

	teamMembers[member.UserID] = member
	return nil
}

// GetMember retrieves a team member within the specified tenant.
func (s *MemoryStore) GetMember(_ context.Context, tenantID, teamID, userID string) (Member, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.teams[tenantID][teamID]; !ok {
		return Member{}, ErrTeamNotFound
	}
	member, ok := s.members[tenantID][teamID][userID]
	if !ok {
		return Member{}, ErrMemberNotFound
	}
	return member, nil
}

// UpdateMemberRole updates a member's role, preventing demotion of the last owner.
func (s *MemoryStore) UpdateMemberRole(_ context.Context, tenantID, teamID, userID string, role Role) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.teams[tenantID][teamID]; !ok {
		return ErrTeamNotFound
	}
	teamMembers := s.members[tenantID][teamID]
	member, ok := teamMembers[userID]
	if !ok {
		return ErrMemberNotFound
	}

	if member.Role == RoleOwner && role != RoleOwner && countOwners(teamMembers) <= 1 {
		return ErrLastOwner
	}

	member.Role = role
	teamMembers[userID] = member
	return nil
}

// RemoveMember removes a user from a team, preventing removal of the last owner.
func (s *MemoryStore) RemoveMember(_ context.Context, tenantID, teamID, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.teams[tenantID][teamID]; !ok {
		return ErrTeamNotFound
	}
	teamMembers := s.members[tenantID][teamID]
	member, ok := teamMembers[userID]
	if !ok {
		return ErrMemberNotFound
	}

	if member.Role == RoleOwner && countOwners(teamMembers) <= 1 {
		return ErrLastOwner
	}

	delete(teamMembers, userID)
	return nil
}

// ListMembers returns all members of a team within the specified tenant, ordered by JoinedAt then UserID.
func (s *MemoryStore) ListMembers(_ context.Context, tenantID, teamID string) ([]Member, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.teams[tenantID][teamID]; !ok {
		return nil, ErrTeamNotFound
	}
	teamMembers := s.members[tenantID][teamID]
	result := make([]Member, 0, len(teamMembers))
	for _, m := range teamMembers {
		result = append(result, m)
	}
	sort.Slice(result, func(i, j int) bool {
		if !result[i].JoinedAt.Equal(result[j].JoinedAt) {
			return result[i].JoinedAt.Before(result[j].JoinedAt)
		}
		return result[i].UserID < result[j].UserID
	})
	return result, nil
}

// ListUserTeams returns all teams in the tenant that the user belongs to, ordered by CreatedAt then ID.
func (s *MemoryStore) ListUserTeams(_ context.Context, tenantID, userID string) ([]Team, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantTeams := s.teams[tenantID]
	tenantMembers := s.members[tenantID]
	var result []Team
	for teamID, teamMembers := range tenantMembers {
		if _, ok := teamMembers[userID]; ok {
			if team, exists := tenantTeams[teamID]; exists {
				result = append(result, team.Clone())
			}
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if !result[i].CreatedAt.Equal(result[j].CreatedAt) {
			return result[i].CreatedAt.Before(result[j].CreatedAt)
		}
		return result[i].ID < result[j].ID
	})
	return result, nil
}

// CreateInvitation stores a new invitation within its tenant.
func (s *MemoryStore) CreateInvitation(_ context.Context, inv Invitation) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.teams[inv.TenantID][inv.TeamID]; !ok {
		return ErrTeamNotFound
	}
	tenantInvs := s.invitations[inv.TenantID]
	if tenantInvs == nil {
		tenantInvs = make(map[string]Invitation)
		s.invitations[inv.TenantID] = tenantInvs
	}
	tenantInvs[inv.ID] = inv.Clone()
	return nil
}

// GetInvitation retrieves an invitation by ID within the specified tenant.
func (s *MemoryStore) GetInvitation(_ context.Context, tenantID, invitationID string) (Invitation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	inv, ok := s.invitations[tenantID][invitationID]
	if !ok {
		return Invitation{}, ErrInvitationNotFound
	}
	return inv.Clone(), nil
}

// UpdateInvitation updates an existing invitation within its tenant.
func (s *MemoryStore) UpdateInvitation(_ context.Context, inv Invitation) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantInvs := s.invitations[inv.TenantID]
	if _, ok := tenantInvs[inv.ID]; !ok {
		return ErrInvitationNotFound
	}
	tenantInvs[inv.ID] = inv.Clone()
	return nil
}

// DeleteInvitation removes an invitation by ID within the specified tenant.
func (s *MemoryStore) DeleteInvitation(_ context.Context, tenantID, invitationID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantInvs := s.invitations[tenantID]
	if _, ok := tenantInvs[invitationID]; !ok {
		return ErrInvitationNotFound
	}
	delete(tenantInvs, invitationID)
	return nil
}

func countOwners(members map[string]Member) int {
	owners := 0
	for _, m := range members {
		if m.Role == RoleOwner {
			owners++
		}
	}
	return owners
}
