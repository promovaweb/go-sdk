// Package users provides multi-tenant user management, status lifecycle,
// role assignment, and conversion to identity.Actor using only the Go standard
// library plus go-sdk/identity and go-sdk/tenant.
package users

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// Status represents the lifecycle state of a user account.
type Status string

const (
	// StatusActive indicates an active user able to authenticate and operate.
	StatusActive Status = "active"
	// StatusInvited indicates a user who has been invited but has not yet activated.
	StatusInvited Status = "invited"
	// StatusSuspended indicates a user whose access is temporarily or permanently blocked.
	StatusSuspended Status = "suspended"
)

// IsValid reports whether s is a recognized user status.
func (s Status) IsValid() bool {
	switch s {
	case StatusActive, StatusInvited, StatusSuspended:
		return true
	default:
		return false
	}
}

var (
	// ErrNotFound indicates that the requested user does not exist in the tenant.
	ErrNotFound = errors.New("users: user not found")
	// ErrDuplicateEmail indicates that another user in the same tenant already uses the email.
	ErrDuplicateEmail = errors.New("users: email already exists in tenant")
	// ErrInvalidEmail indicates that the provided email address is empty or malformed.
	ErrInvalidEmail = errors.New("users: invalid email")
	// ErrInvalidStatus indicates that the provided status is not supported.
	ErrInvalidStatus = errors.New("users: invalid status")
	// ErrInvalidUserID indicates that the provided user identifier is empty.
	ErrInvalidUserID = errors.New("users: invalid user id")
	// ErrInvalidRole indicates that the provided role name is empty.
	ErrInvalidRole = errors.New("users: invalid role")
)

// User represents a tenant-scoped user record.
type User struct {
	ID        string            `json:"id"`
	TenantID  string            `json:"tenant_id"`
	Email     string            `json:"email"`
	Name      string            `json:"name,omitempty"`
	Status    Status            `json:"status"`
	Roles     []string          `json:"roles,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// Clone returns a deep copy of u with defensively cloned slices and metadata.
func (u User) Clone() User {
	cloned := u
	cloned.Roles = slices.Clone(u.Roles)
	cloned.Metadata = maps.Clone(u.Metadata)
	return cloned
}

// ToActor converts the user into an immutable identity.Actor of type identity.TypeUser.
func (u User) ToActor() identity.Actor {
	return identity.Actor{
		ID:       u.ID,
		Type:     identity.TypeUser,
		TenantID: u.TenantID,
		Email:    u.Email,
		Name:     u.Name,
		Roles:    slices.Clone(u.Roles),
		Metadata: maps.Clone(u.Metadata),
	}
}

// ListFilter defines optional filtering and pagination parameters for listing users.
type ListFilter struct {
	Query  string
	Status Status
	Role   string
	Limit  int
	Offset int
}

// Store defines the persistence contract for multi-tenant user management.
// Implementations must enforce strict isolation by tenantID.
type Store interface {
	Create(ctx context.Context, user User) (User, error)
	Get(ctx context.Context, tenantID, id string) (User, error)
	GetByEmail(ctx context.Context, tenantID, email string) (User, error)
	Update(ctx context.Context, user User) (User, error)
	Delete(ctx context.Context, tenantID, id string) error
	List(ctx context.Context, tenantID string, filter ListFilter) ([]User, error)
}

// MemoryStore is a thread-safe, in-memory implementation of Store with strict
// fail-closed tenant isolation and per-tenant email uniqueness.
type MemoryStore struct {
	mu      sync.RWMutex
	byID    map[string]map[string]User   // tenantID -> userID -> User
	byEmail map[string]map[string]string // tenantID -> normalizedEmail -> userID
}

// NewMemoryStore creates an initialized, empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		byID:    make(map[string]map[string]User),
		byEmail: make(map[string]map[string]string),
	}
}

// Create stores a new user within its tenant, enforcing per-tenant email uniqueness.
func (m *MemoryStore) Create(_ context.Context, user User) (User, error) {
	if err := tenant.Validate(user.TenantID); err != nil {
		return User{}, err
	}
	if strings.TrimSpace(user.ID) == "" {
		return User{}, ErrInvalidUserID
	}
	email := normalizeEmail(user.Email)
	if !isValidEmail(email) {
		return User{}, ErrInvalidEmail
	}
	if !user.Status.IsValid() {
		return User{}, ErrInvalidStatus
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	tenantUsers, ok := m.byID[user.TenantID]
	if !ok {
		tenantUsers = make(map[string]User)
		m.byID[user.TenantID] = tenantUsers
	}
	tenantEmails, ok := m.byEmail[user.TenantID]
	if !ok {
		tenantEmails = make(map[string]string)
		m.byEmail[user.TenantID] = tenantEmails
	}

	if _, exists := tenantEmails[email]; exists {
		return User{}, ErrDuplicateEmail
	}

	stored := user.Clone()
	stored.Email = email
	stored.Roles = normalizeRoles(stored.Roles)
	tenantUsers[stored.ID] = stored
	tenantEmails[email] = stored.ID
	return stored.Clone(), nil
}

// Get retrieves a user by ID within the given tenant.
func (m *MemoryStore) Get(_ context.Context, tenantID, id string) (User, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return User{}, err
	}
	if strings.TrimSpace(id) == "" {
		return User{}, ErrInvalidUserID
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	tenantUsers, ok := m.byID[tenantID]
	if !ok {
		return User{}, ErrNotFound
	}
	user, ok := tenantUsers[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return user.Clone(), nil
}

// GetByEmail retrieves a user by normalized email within the given tenant.
func (m *MemoryStore) GetByEmail(_ context.Context, tenantID, email string) (User, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return User{}, err
	}
	normalized := normalizeEmail(email)
	if !isValidEmail(normalized) {
		return User{}, ErrInvalidEmail
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	tenantEmails, ok := m.byEmail[tenantID]
	if !ok {
		return User{}, ErrNotFound
	}
	id, ok := tenantEmails[normalized]
	if !ok {
		return User{}, ErrNotFound
	}
	user, ok := m.byID[tenantID][id]
	if !ok {
		return User{}, ErrNotFound
	}
	return user.Clone(), nil
}

// Update replaces an existing user within its tenant, preserving per-tenant email uniqueness.
func (m *MemoryStore) Update(_ context.Context, user User) (User, error) {
	if err := tenant.Validate(user.TenantID); err != nil {
		return User{}, err
	}
	if strings.TrimSpace(user.ID) == "" {
		return User{}, ErrInvalidUserID
	}
	email := normalizeEmail(user.Email)
	if !isValidEmail(email) {
		return User{}, ErrInvalidEmail
	}
	if !user.Status.IsValid() {
		return User{}, ErrInvalidStatus
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	tenantUsers, ok := m.byID[user.TenantID]
	if !ok {
		return User{}, ErrNotFound
	}
	existing, ok := tenantUsers[user.ID]
	if !ok {
		return User{}, ErrNotFound
	}

	tenantEmails := m.byEmail[user.TenantID]
	if ownerID, exists := tenantEmails[email]; exists && ownerID != user.ID {
		return User{}, ErrDuplicateEmail
	}

	if existing.Email != email {
		delete(tenantEmails, existing.Email)
		tenantEmails[email] = user.ID
	}

	stored := user.Clone()
	stored.Email = email
	stored.Roles = normalizeRoles(stored.Roles)
	tenantUsers[stored.ID] = stored
	return stored.Clone(), nil
}

// Delete removes a user by ID within the given tenant.
func (m *MemoryStore) Delete(_ context.Context, tenantID, id string) error {
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return ErrInvalidUserID
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	tenantUsers, ok := m.byID[tenantID]
	if !ok {
		return ErrNotFound
	}
	existing, ok := tenantUsers[id]
	if !ok {
		return ErrNotFound
	}

	delete(tenantUsers, id)
	if tenantEmails, ok := m.byEmail[tenantID]; ok {
		delete(tenantEmails, existing.Email)
	}
	return nil
}

// List returns users belonging to tenantID matching filter, ordered deterministically
// by CreatedAt ascending and then ID ascending.
func (m *MemoryStore) List(_ context.Context, tenantID string, filter ListFilter) ([]User, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}
	if filter.Status != "" && !filter.Status.IsValid() {
		return nil, ErrInvalidStatus
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	tenantUsers, ok := m.byID[tenantID]
	if !ok {
		return []User{}, nil
	}

	query := strings.ToLower(strings.TrimSpace(filter.Query))
	role := strings.TrimSpace(filter.Role)

	matched := make([]User, 0, len(tenantUsers))
	for _, u := range tenantUsers {
		if filter.Status != "" && u.Status != filter.Status {
			continue
		}
		if role != "" && !slices.Contains(u.Roles, role) {
			continue
		}
		if query != "" {
			if !strings.Contains(strings.ToLower(u.Email), query) &&
				!strings.Contains(strings.ToLower(u.Name), query) {
				continue
			}
		}
		matched = append(matched, u.Clone())
	}

	sort.Slice(matched, func(i, j int) bool {
		if !matched[i].CreatedAt.Equal(matched[j].CreatedAt) {
			return matched[i].CreatedAt.Before(matched[j].CreatedAt)
		}
		return matched[i].ID < matched[j].ID
	})

	if filter.Offset > 0 {
		if filter.Offset >= len(matched) {
			return []User{}, nil
		}
		matched = matched[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(matched) {
		matched = matched[:filter.Limit]
	}

	return matched, nil
}

// Option configures a Service instance.
type Option func(*Service)

// WithClock overrides the clock function used to stamp CreatedAt and UpdatedAt.
func WithClock(clock func() time.Time) Option {
	return func(s *Service) {
		if clock != nil {
			s.now = clock
		}
	}
}

// WithIDGenerator overrides the identifier generator used when creating users without an ID.
func WithIDGenerator(gen func() string) Option {
	return func(s *Service) {
		if gen != nil {
			s.genID = gen
		}
	}
}

// WithDefaultStatus sets the initial status assigned when Create receives an empty Status.
func WithDefaultStatus(status Status) Option {
	return func(s *Service) {
		if status.IsValid() {
			s.defaultStatus = status
		}
	}
}

// Service coordinates multi-tenant user operations on top of a Store.
// Every operation is fail-closed and requires a valid tenant in ctx via tenant.FromContext.
type Service struct {
	store         Store
	now           func() time.Time
	genID         func() string
	defaultStatus Status
}

// NewService creates a new Service backed by store.
// If store is nil, an in-memory MemoryStore is created automatically.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	svc := &Service{
		store:         store,
		now:           func() time.Time { return time.Now().UTC() },
		genID:         defaultIDGenerator,
		defaultStatus: StatusActive,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc
}

// Create creates a new user inside the tenant resolved from ctx.
// Email is normalized to lowercase, and any TenantID set on input is overwritten
// with the context tenant to guarantee strict tenant isolation.
func (s *Service) Create(ctx context.Context, user User) (User, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return User{}, err
	}

	email := normalizeEmail(user.Email)
	if !isValidEmail(email) {
		return User{}, ErrInvalidEmail
	}

	status := user.Status
	if status == "" {
		status = s.defaultStatus
	}
	if !status.IsValid() {
		return User{}, ErrInvalidStatus
	}

	id := strings.TrimSpace(user.ID)
	if id == "" {
		id = s.genID()
	}

	now := s.now().UTC()
	record := user.Clone()
	record.ID = id
	record.TenantID = tenantID
	record.Email = email
	record.Name = strings.TrimSpace(user.Name)
	record.Status = status
	record.Roles = normalizeRoles(user.Roles)
	record.CreatedAt = now
	record.UpdatedAt = now

	return s.store.Create(ctx, record)
}

// Get retrieves a user by ID within the tenant resolved from ctx.
func (s *Service) Get(ctx context.Context, id string) (User, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return User{}, err
	}
	if strings.TrimSpace(id) == "" {
		return User{}, ErrInvalidUserID
	}
	return s.store.Get(ctx, tenantID, id)
}

// GetByEmail retrieves a user by email (case-insensitive) within the tenant resolved from ctx.
func (s *Service) GetByEmail(ctx context.Context, email string) (User, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return User{}, err
	}
	normalized := normalizeEmail(email)
	if !isValidEmail(normalized) {
		return User{}, ErrInvalidEmail
	}
	return s.store.GetByEmail(ctx, tenantID, normalized)
}

// Update updates an existing user within the tenant resolved from ctx.
// CreatedAt is preserved from the stored record and UpdatedAt is refreshed.
func (s *Service) Update(ctx context.Context, user User) (User, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return User{}, err
	}
	id := strings.TrimSpace(user.ID)
	if id == "" {
		return User{}, ErrInvalidUserID
	}

	existing, err := s.store.Get(ctx, tenantID, id)
	if err != nil {
		return User{}, err
	}

	email := normalizeEmail(user.Email)
	if email == "" {
		email = existing.Email
	}
	if !isValidEmail(email) {
		return User{}, ErrInvalidEmail
	}

	status := user.Status
	if status == "" {
		status = existing.Status
	}
	if !status.IsValid() {
		return User{}, ErrInvalidStatus
	}

	updated := user.Clone()
	updated.ID = existing.ID
	updated.TenantID = tenantID
	updated.Email = email
	updated.Name = strings.TrimSpace(user.Name)
	updated.Status = status
	updated.Roles = normalizeRoles(user.Roles)
	updated.CreatedAt = existing.CreatedAt
	updated.UpdatedAt = s.now().UTC()

	return s.store.Update(ctx, updated)
}

// Delete removes a user by ID within the tenant resolved from ctx.
func (s *Service) Delete(ctx context.Context, id string) error {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return ErrInvalidUserID
	}
	return s.store.Delete(ctx, tenantID, id)
}

// Suspend transitions a user's status to StatusSuspended within the tenant resolved from ctx.
func (s *Service) Suspend(ctx context.Context, id string) (User, error) {
	return s.setStatus(ctx, id, StatusSuspended)
}

// Activate transitions a user's status to StatusActive within the tenant resolved from ctx.
func (s *Service) Activate(ctx context.Context, id string) (User, error) {
	return s.setStatus(ctx, id, StatusActive)
}

func (s *Service) setStatus(ctx context.Context, id string, status Status) (User, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return User{}, err
	}
	if strings.TrimSpace(id) == "" {
		return User{}, ErrInvalidUserID
	}

	existing, err := s.store.Get(ctx, tenantID, id)
	if err != nil {
		return User{}, err
	}

	existing.Status = status
	existing.UpdatedAt = s.now().UTC()
	return s.store.Update(ctx, existing)
}

// AssignRole adds role to the user if not already present (idempotent).
func (s *Service) AssignRole(ctx context.Context, id, role string) (User, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return User{}, err
	}
	if strings.TrimSpace(id) == "" {
		return User{}, ErrInvalidUserID
	}
	role = strings.TrimSpace(role)
	if role == "" {
		return User{}, ErrInvalidRole
	}

	existing, err := s.store.Get(ctx, tenantID, id)
	if err != nil {
		return User{}, err
	}

	if !slices.Contains(existing.Roles, role) {
		existing.Roles = append(existing.Roles, role)
	}
	existing.UpdatedAt = s.now().UTC()
	return s.store.Update(ctx, existing)
}

// RevokeRole removes role from the user if present (idempotent).
func (s *Service) RevokeRole(ctx context.Context, id, role string) (User, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return User{}, err
	}
	if strings.TrimSpace(id) == "" {
		return User{}, ErrInvalidUserID
	}
	role = strings.TrimSpace(role)
	if role == "" {
		return User{}, ErrInvalidRole
	}

	existing, err := s.store.Get(ctx, tenantID, id)
	if err != nil {
		return User{}, err
	}

	filtered := make([]string, 0, len(existing.Roles))
	for _, r := range existing.Roles {
		if r != role {
			filtered = append(filtered, r)
		}
	}
	existing.Roles = filtered
	existing.UpdatedAt = s.now().UTC()
	return s.store.Update(ctx, existing)
}

// List returns users within the tenant resolved from ctx matching filter.
func (s *Service) List(ctx context.Context, filter ListFilter) ([]User, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.List(ctx, tenantID, filter)
}

func requireTenant(ctx context.Context) (string, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return "", tenant.ErrMissingTenant
	}
	return tenantID, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func isValidEmail(email string) bool {
	if email == "" || strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	at := strings.IndexByte(email, '@')
	if at <= 0 || at == len(email)-1 {
		return false
	}
	if strings.IndexByte(email[at+1:], '@') != -1 {
		return false
	}
	return true
}

func normalizeRoles(roles []string) []string {
	if len(roles) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(roles))
	out := make([]string, 0, len(roles))
	for _, r := range roles {
		trimmed := strings.TrimSpace(r)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func defaultIDGenerator() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("usr_%d", time.Now().UTC().UnixNano())
	}
	return "usr_" + hex.EncodeToString(b[:])
}
