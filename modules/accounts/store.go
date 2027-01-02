package accounts

import (
	"context"
	"sort"
	"sync"
)

// Store defines the persistence contract for accounts, members, and invitations.
// All operations must enforce strict isolation by tenantID.
type Store interface {
	CreateAccount(ctx context.Context, account Account) error
	GetAccount(ctx context.Context, tenantID, accountID string) (Account, error)
	ListAccounts(ctx context.Context, tenantID string) ([]Account, error)
	UpdateAccount(ctx context.Context, account Account) error
	DeleteAccount(ctx context.Context, tenantID, accountID string) error

	AddMember(ctx context.Context, tenantID string, member Member) error
	GetMember(ctx context.Context, tenantID, accountID, userID string) (Member, error)
	UpdateMemberRole(ctx context.Context, tenantID, accountID, userID string, role Role) error
	RemoveMember(ctx context.Context, tenantID, accountID, userID string) error
	ListMembers(ctx context.Context, tenantID, accountID string) ([]Member, error)
	ListUserAccounts(ctx context.Context, tenantID, userID string) ([]Account, error)

	CreateInvitation(ctx context.Context, inv Invitation) error
	GetInvitation(ctx context.Context, tenantID, invitationID string) (Invitation, error)
	UpdateInvitation(ctx context.Context, inv Invitation) error
	DeleteInvitation(ctx context.Context, tenantID, invitationID string) error
}

// MemoryStore is a thread-safe, in-memory implementation of Store isolated by TenantID.
type MemoryStore struct {
	mu          sync.RWMutex
	accounts    map[string]map[string]Account           // tenantID -> accountID -> Account
	slugs       map[string]map[string]string            // tenantID -> slug -> accountID
	members     map[string]map[string]map[string]Member // tenantID -> accountID -> userID -> Member
	invitations map[string]map[string]Invitation        // tenantID -> invitationID -> Invitation
}

// NewMemoryStore creates an initialized MemoryStore ready for concurrent use.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		accounts:    make(map[string]map[string]Account),
		slugs:       make(map[string]map[string]string),
		members:     make(map[string]map[string]map[string]Member),
		invitations: make(map[string]map[string]Invitation),
	}
}

// CreateAccount stores a new account within its tenant, rejecting duplicate IDs or slugs.
func (s *MemoryStore) CreateAccount(_ context.Context, account Account) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantAccounts := s.accounts[account.TenantID]
	if tenantAccounts == nil {
		tenantAccounts = make(map[string]Account)
		s.accounts[account.TenantID] = tenantAccounts
	}
	if _, exists := tenantAccounts[account.ID]; exists {
		return ErrAccountExists
	}

	tenantSlugs := s.slugs[account.TenantID]
	if tenantSlugs == nil {
		tenantSlugs = make(map[string]string)
		s.slugs[account.TenantID] = tenantSlugs
	}
	if _, exists := tenantSlugs[account.Slug]; exists {
		return ErrAccountExists
	}

	tenantAccounts[account.ID] = account.Clone()
	tenantSlugs[account.Slug] = account.ID
	return nil
}

// GetAccount retrieves an account by ID within the specified tenant.
func (s *MemoryStore) GetAccount(_ context.Context, tenantID, accountID string) (Account, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	account, ok := s.accounts[tenantID][accountID]
	if !ok {
		return Account{}, ErrAccountNotFound
	}
	return account.Clone(), nil
}

// ListAccounts returns all accounts belonging to the specified tenant, ordered by CreatedAt then ID.
func (s *MemoryStore) ListAccounts(_ context.Context, tenantID string) ([]Account, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantAccounts := s.accounts[tenantID]
	result := make([]Account, 0, len(tenantAccounts))
	for _, account := range tenantAccounts {
		result = append(result, account.Clone())
	}
	sort.Slice(result, func(i, j int) bool {
		if !result[i].CreatedAt.Equal(result[j].CreatedAt) {
			return result[i].CreatedAt.Before(result[j].CreatedAt)
		}
		return result[i].ID < result[j].ID
	})
	return result, nil
}

// UpdateAccount updates an existing account within its tenant, enforcing slug uniqueness.
func (s *MemoryStore) UpdateAccount(_ context.Context, account Account) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantAccounts := s.accounts[account.TenantID]
	existing, ok := tenantAccounts[account.ID]
	if !ok {
		return ErrAccountNotFound
	}

	tenantSlugs := s.slugs[account.TenantID]
	if existing.Slug != account.Slug {
		if ownerID, exists := tenantSlugs[account.Slug]; exists && ownerID != account.ID {
			return ErrAccountExists
		}
		delete(tenantSlugs, existing.Slug)
		tenantSlugs[account.Slug] = account.ID
	}

	tenantAccounts[account.ID] = account.Clone()
	return nil
}

// DeleteAccount removes an account, its members, and its invitations within the specified tenant.
func (s *MemoryStore) DeleteAccount(_ context.Context, tenantID, accountID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantAccounts := s.accounts[tenantID]
	existing, ok := tenantAccounts[accountID]
	if !ok {
		return ErrAccountNotFound
	}

	delete(tenantAccounts, accountID)
	delete(s.slugs[tenantID], existing.Slug)
	delete(s.members[tenantID], accountID)

	for invID, inv := range s.invitations[tenantID] {
		if inv.AccountID == accountID {
			delete(s.invitations[tenantID], invID)
		}
	}
	return nil
}

// AddMember adds a user to an account within the specified tenant.
func (s *MemoryStore) AddMember(_ context.Context, tenantID string, member Member) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.accounts[tenantID][member.AccountID]; !ok {
		return ErrAccountNotFound
	}

	tenantMembers := s.members[tenantID]
	if tenantMembers == nil {
		tenantMembers = make(map[string]map[string]Member)
		s.members[tenantID] = tenantMembers
	}
	accountMembers := tenantMembers[member.AccountID]
	if accountMembers == nil {
		accountMembers = make(map[string]Member)
		tenantMembers[member.AccountID] = accountMembers
	}
	if _, exists := accountMembers[member.UserID]; exists {
		return ErrMemberExists
	}

	accountMembers[member.UserID] = member
	return nil
}

// GetMember retrieves an account member within the specified tenant.
func (s *MemoryStore) GetMember(_ context.Context, tenantID, accountID, userID string) (Member, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.accounts[tenantID][accountID]; !ok {
		return Member{}, ErrAccountNotFound
	}
	member, ok := s.members[tenantID][accountID][userID]
	if !ok {
		return Member{}, ErrMemberNotFound
	}
	return member, nil
}

// UpdateMemberRole updates a member's role, preventing demotion of the last owner.
func (s *MemoryStore) UpdateMemberRole(_ context.Context, tenantID, accountID, userID string, role Role) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.accounts[tenantID][accountID]; !ok {
		return ErrAccountNotFound
	}
	accountMembers := s.members[tenantID][accountID]
	member, ok := accountMembers[userID]
	if !ok {
		return ErrMemberNotFound
	}

	if member.Role == RoleOwner && role != RoleOwner && countOwners(accountMembers) <= 1 {
		return ErrLastOwner
	}

	member.Role = role
	accountMembers[userID] = member
	return nil
}

// RemoveMember removes a user from an account, preventing removal of the last owner.
func (s *MemoryStore) RemoveMember(_ context.Context, tenantID, accountID, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.accounts[tenantID][accountID]; !ok {
		return ErrAccountNotFound
	}
	accountMembers := s.members[tenantID][accountID]
	member, ok := accountMembers[userID]
	if !ok {
		return ErrMemberNotFound
	}

	if member.Role == RoleOwner && countOwners(accountMembers) <= 1 {
		return ErrLastOwner
	}

	delete(accountMembers, userID)
	return nil
}

// ListMembers returns all members of an account within the specified tenant, ordered by JoinedAt then UserID.
func (s *MemoryStore) ListMembers(_ context.Context, tenantID, accountID string) ([]Member, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.accounts[tenantID][accountID]; !ok {
		return nil, ErrAccountNotFound
	}
	accountMembers := s.members[tenantID][accountID]
	result := make([]Member, 0, len(accountMembers))
	for _, m := range accountMembers {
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

// ListUserAccounts returns all accounts in the tenant that the user belongs to, ordered by CreatedAt then ID.
func (s *MemoryStore) ListUserAccounts(_ context.Context, tenantID, userID string) ([]Account, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantAccounts := s.accounts[tenantID]
	tenantMembers := s.members[tenantID]
	var result []Account
	for accountID, accountMembers := range tenantMembers {
		if _, ok := accountMembers[userID]; ok {
			if account, exists := tenantAccounts[accountID]; exists {
				result = append(result, account.Clone())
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

	if _, ok := s.accounts[inv.TenantID][inv.AccountID]; !ok {
		return ErrAccountNotFound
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
