package tickets

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"sync"
)

// Store defines the persistence contract for tickets and thread messages.
type Store interface {
	NextNumber(ctx context.Context, tenantID string) (string, error)
	CreateTicket(ctx context.Context, t Ticket) error
	GetTicket(ctx context.Context, tenantID, id string) (Ticket, error)
	UpdateTicket(ctx context.Context, t Ticket) error
	ListTickets(ctx context.Context, tenantID string, filter Filter) ([]Ticket, error)
	AddMessage(ctx context.Context, msg TicketMessage) error
	ListMessages(ctx context.Context, tenantID, ticketID string) ([]TicketMessage, error)
}

// MemoryStore is a thread-safe in-memory implementation of Store suitable for
// offline tests and local development.
type MemoryStore struct {
	mu       sync.RWMutex
	seq      map[string]int
	tickets  map[string]map[string]Ticket
	messages map[string]map[string][]TicketMessage
}

// NewMemoryStore creates an initialized MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		seq:      make(map[string]int),
		tickets:  make(map[string]map[string]Ticket),
		messages: make(map[string]map[string][]TicketMessage),
	}
}

// NextNumber generates the next sequential ticket number (e.g., TKT-00001)
// scoped to tenantID.
func (s *MemoryStore) NextNumber(_ context.Context, tenantID string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq[tenantID]++
	return fmt.Sprintf("TKT-%05d", s.seq[tenantID]), nil
}

// CreateTicket stores a new ticket.
func (s *MemoryStore) CreateTicket(_ context.Context, t Ticket) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tickets[t.TenantID] == nil {
		s.tickets[t.TenantID] = make(map[string]Ticket)
	}
	s.tickets[t.TenantID][t.ID] = t.Clone()
	return nil
}

// GetTicket retrieves a ticket by tenantID and id.
func (s *MemoryStore) GetTicket(_ context.Context, tenantID, id string) (Ticket, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	byTenant := s.tickets[tenantID]
	if byTenant == nil {
		return Ticket{}, ErrNotFound
	}
	t, ok := byTenant[id]
	if !ok {
		return Ticket{}, ErrNotFound
	}
	return t.Clone(), nil
}

// UpdateTicket replaces an existing ticket.
func (s *MemoryStore) UpdateTicket(_ context.Context, t Ticket) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	byTenant := s.tickets[t.TenantID]
	if byTenant == nil {
		return ErrNotFound
	}
	if _, ok := byTenant[t.ID]; !ok {
		return ErrNotFound
	}
	byTenant[t.ID] = t.Clone()
	return nil
}

// ListTickets returns tickets for tenantID matching filter, ordered by CreatedAt ascending.
func (s *MemoryStore) ListTickets(_ context.Context, tenantID string, filter Filter) ([]Ticket, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	byTenant := s.tickets[tenantID]
	if len(byTenant) == 0 {
		return nil, nil
	}

	out := make([]Ticket, 0, len(byTenant))
	for _, t := range byTenant {
		if !matchesFilter(t, filter) {
			continue
		}
		out = append(out, t.Clone())
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].Number < out[j].Number
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})

	if filter.Offset > 0 {
		if filter.Offset >= len(out) {
			return nil, nil
		}
		out = out[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(out) {
		out = out[:filter.Limit]
	}
	return out, nil
}

// AddMessage appends a message to a ticket thread.
func (s *MemoryStore) AddMessage(_ context.Context, msg TicketMessage) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	byTenant := s.tickets[msg.TenantID]
	if byTenant == nil {
		return ErrNotFound
	}
	if _, ok := byTenant[msg.TicketID]; !ok {
		return ErrNotFound
	}
	if s.messages[msg.TenantID] == nil {
		s.messages[msg.TenantID] = make(map[string][]TicketMessage)
	}
	s.messages[msg.TenantID][msg.TicketID] = append(s.messages[msg.TenantID][msg.TicketID], msg.Clone())
	return nil
}

// ListMessages returns all messages for a ticket ordered by CreatedAt ascending.
func (s *MemoryStore) ListMessages(_ context.Context, tenantID, ticketID string) ([]TicketMessage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	byTenant := s.messages[tenantID]
	if byTenant == nil {
		return nil, nil
	}
	msgs := byTenant[ticketID]
	if len(msgs) == 0 {
		return nil, nil
	}
	out := make([]TicketMessage, len(msgs))
	for i, m := range msgs {
		out[i] = m.Clone()
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

func matchesFilter(t Ticket, f Filter) bool {
	if f.Status != "" && t.Status != f.Status {
		return false
	}
	if f.Priority != "" && t.Priority != f.Priority {
		return false
	}
	if f.AssigneeID != "" && t.AssigneeID != f.AssigneeID {
		return false
	}
	if f.SLAState != "" && t.SLAState != f.SLAState {
		return false
	}
	if f.RequesterID != "" && t.RequesterID != f.RequesterID {
		return false
	}
	if f.AccountID != "" && t.AccountID != f.AccountID {
		return false
	}
	if f.Queue != "" && t.Queue != f.Queue {
		return false
	}
	if f.Category != "" && t.Category != f.Category {
		return false
	}
	if f.Tag != "" && !slices.Contains(t.Tags, f.Tag) {
		return false
	}
	return true
}
