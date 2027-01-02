package agents

import (
	"context"
	"errors"
	"sync"

	"github.com/promovaweb/go-sdk/ai"
)

// SessionStore define o contrato de persistencia do historico de mensagens
// de uma sessao de conversa, isolado por TenantID e SessionID.
type SessionStore interface {
	Append(ctx context.Context, tenantID, sessionID string, msgs ...ai.Message) error
	History(ctx context.Context, tenantID, sessionID string) ([]ai.Message, error)
	Clear(ctx context.Context, tenantID, sessionID string) error
}

// MemorySessionStore e uma implementacao thread-safe em memoria de SessionStore
// com isolamento estrito por TenantID e SessionID e limite configuravel de mensagens.
type MemorySessionStore struct {
	mu          sync.RWMutex
	maxMessages int
	sessions    map[sessionKey][]ai.Message
}

type sessionKey struct {
	tenantID  string
	sessionID string
}

// NewMemorySessionStore cria um MemorySessionStore retendo no maximo maxMessages
// mensagens por sessao. Se maxMessages <= 0, utiliza DefaultMaxSessionMessages.
func NewMemorySessionStore(maxMessages int) *MemorySessionStore {
	if maxMessages <= 0 {
		maxMessages = DefaultMaxSessionMessages
	}
	return &MemorySessionStore{
		maxMessages: maxMessages,
		sessions:    make(map[sessionKey][]ai.Message),
	}
}

// Append adiciona mensagens ao historico da sessao, aplicando o limite maximo
// configurado (mantendo as mensagens mais recentes).
func (s *MemorySessionStore) Append(ctx context.Context, tenantID, sessionID string, msgs ...ai.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if tenantID == "" || sessionID == "" {
		return errors.New("agents: tenantID and sessionID are required")
	}
	if len(msgs) == 0 {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	key := sessionKey{tenantID: tenantID, sessionID: sessionID}
	history := s.sessions[key]
	for _, m := range msgs {
		history = append(history, m.Clone())
	}
	if len(history) > s.maxMessages {
		trimmed := make([]ai.Message, s.maxMessages)
		copy(trimmed, history[len(history)-s.maxMessages:])
		history = trimmed
	}
	s.sessions[key] = history
	return nil
}

// History retorna uma copia defensiva das mensagens armazenadas para a sessao.
func (s *MemorySessionStore) History(ctx context.Context, tenantID, sessionID string) ([]ai.Message, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if tenantID == "" || sessionID == "" {
		return nil, nil
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	key := sessionKey{tenantID: tenantID, sessionID: sessionID}
	stored := s.sessions[key]
	if len(stored) == 0 {
		return nil, nil
	}
	out := make([]ai.Message, len(stored))
	for i, m := range stored {
		out[i] = m.Clone()
	}
	return out, nil
}

// Clear remove todas as mensagens da sessao informada.
func (s *MemorySessionStore) Clear(ctx context.Context, tenantID, sessionID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if tenantID == "" || sessionID == "" {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, sessionKey{tenantID: tenantID, sessionID: sessionID})
	return nil
}
