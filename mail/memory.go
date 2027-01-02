package mail

import (
	"context"
	"sync"
	"time"
)

// MemoryMailer is a thread-safe in-memory Mailer implementation intended for
// unit tests and local development without network calls.
type MemoryMailer struct {
	mu       sync.Mutex
	messages []Message
	err      error
}

// NewMemoryMailer creates a new MemoryMailer.
func NewMemoryMailer() *MemoryMailer {
	return &MemoryMailer{}
}

// Send validates msg, checks for a configured error, stores a defensive clone
// in memory, and returns a Result with a generated MessageID.
func (m *MemoryMailer) Send(ctx context.Context, msg Message) (Result, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
	}
	if err := msg.Validate(); err != nil {
		return Result{}, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.err != nil {
		return Result{}, m.err
	}

	m.messages = append(m.messages, msg.Clone())
	return Result{
		MessageID:  generateMessageID(msg.From),
		AcceptedAt: time.Now().UTC(),
	}, nil
}

// Messages returns defensive clones of all messages accepted so far.
func (m *MemoryMailer) Messages() []Message {
	m.mu.Lock()
	defer m.mu.Unlock()

	out := make([]Message, len(m.messages))
	for i, msg := range m.messages {
		out[i] = msg.Clone()
	}
	return out
}

// Last returns a defensive clone of the most recently accepted message.
func (m *MemoryMailer) Last() (Message, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.messages) == 0 {
		return Message{}, false
	}
	return m.messages[len(m.messages)-1].Clone(), true
}

// Reset clears all recorded messages and any configured error.
func (m *MemoryMailer) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = nil
	m.err = nil
}

// SetError configures an error to be returned by subsequent Send calls.
// Pass nil to clear the error.
func (m *MemoryMailer) SetError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.err = err
}
