package activitylog

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

const (
	// DefaultLogName is used when no log name is specified on the builder or logger.
	DefaultLogName = "default"
)

var (
	// ErrNilStore indicates that a Logger was created or used without a Store.
	ErrNilStore = errors.New("activitylog: nil store")
	// ErrEmptyDescription indicates that Write was called with an empty description.
	ErrEmptyDescription = errors.New("activitylog: description is required")
)

var fallbackSeq atomic.Uint64

// Option configures a Logger.
type Option func(*Logger)

// WithDefaultLogName sets the default log name used when InLog is not called.
func WithDefaultLogName(name string) Option {
	return func(l *Logger) {
		if name != "" {
			l.defaultLogName = name
		}
	}
}

// WithClock overrides the clock used to timestamp entries.
func WithClock(fn func() time.Time) Option {
	return func(l *Logger) {
		if fn != nil {
			l.now = fn
		}
	}
}

// WithIDGenerator overrides the ID generator used for new entries.
func WithIDGenerator(fn func() string) Option {
	return func(l *Logger) {
		if fn != nil {
			l.newID = fn
		}
	}
}

// Logger records and queries multi-tenant audit entries.
type Logger struct {
	store          Store
	defaultLogName string
	now            func() time.Time
	newID          func() string
}

// NewLogger creates a Logger backed by store.
func NewLogger(store Store, opts ...Option) *Logger {
	l := &Logger{
		store:          store,
		defaultLogName: DefaultLogName,
		now:            func() time.Time { return time.Now().UTC() },
		newID:          defaultIDGenerator,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(l)
		}
	}
	return l
}

// Log starts a fluent Builder bound to ctx.
func (l *Logger) Log(ctx context.Context) *Builder {
	logName := DefaultLogName
	if l != nil && l.defaultLogName != "" {
		logName = l.defaultLogName
	}
	return &Builder{
		logger:  l,
		ctx:     ctx,
		logName: logName,
	}
}

// Query lists entries for the tenant present in ctx. It is fail-closed when
// no valid tenant is found in ctx.
func (l *Logger) Query(ctx context.Context, q Query) ([]Entry, error) {
	if l == nil || l.store == nil {
		return nil, ErrNilStore
	}
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return l.store.List(ctx, tenantID, q)
}

// Builder constructs and persists an immutable audit Entry using a fluent API.
type Builder struct {
	logger       *Logger
	ctx          context.Context
	logName      string
	event        string
	subjectType  string
	subjectID    string
	causer       *identity.Actor
	properties   map[string]any
	oldValues    map[string]any
	newValues    map[string]any
}

// InLog sets the logical log channel name (for example, "billing" or "auth").
func (b *Builder) InLog(name string) *Builder {
	if name != "" {
		b.logName = name
	}
	return b
}

// PerformedOn sets the target entity type and identifier affected by the action.
func (b *Builder) PerformedOn(subjectType, subjectID string) *Builder {
	b.subjectType = subjectType
	b.subjectID = subjectID
	return b
}

// Event sets the machine-readable event name (for example, "created", "updated", "paid").
func (b *Builder) Event(event string) *Builder {
	b.event = event
	return b
}

// CausedBy explicitly overrides the actor recorded as the causer of the entry.
func (b *Builder) CausedBy(actor identity.Actor) *Builder {
	cloned := actor.Clone()
	b.causer = &cloned
	return b
}

// WithProperty adds or replaces a single key-value pair in the entry properties.
func (b *Builder) WithProperty(key string, value any) *Builder {
	if key == "" {
		return b
	}
	if b.properties == nil {
		b.properties = make(map[string]any)
	}
	b.properties[key] = cloneValue(value)
	return b
}

// WithProperties merges props into the entry properties using defensive copies.
func (b *Builder) WithProperties(props map[string]any) *Builder {
	if len(props) == 0 {
		return b
	}
	if b.properties == nil {
		b.properties = make(map[string]any, len(props))
	}
	for k, v := range props {
		b.properties[k] = cloneValue(v)
	}
	return b
}

// WithDiff records the before and after attribute snapshots on the entry.
func (b *Builder) WithDiff(oldValues, newValues map[string]any) *Builder {
	b.oldValues = cloneMap(oldValues)
	b.newValues = cloneMap(newValues)
	return b
}

// Write validates the context and description, automatically captures tenant and
// identity.Actor from ctx, and appends the immutable Entry to the Store.
func (b *Builder) Write(description string) (Entry, error) {
	if b == nil || b.logger == nil || b.logger.store == nil {
		return Entry{}, ErrNilStore
	}
	if description == "" {
		return Entry{}, ErrEmptyDescription
	}

	tenantID, err := tenant.Require(b.ctx)
	if err != nil {
		return Entry{}, err
	}

	var actor identity.Actor
	if b.causer != nil {
		actor = *b.causer
	} else {
		actor, _ = identity.FromContext(b.ctx)
	}

	logName := b.logName
	if logName == "" {
		logName = DefaultLogName
	}

	entry := Entry{
		ID:          b.logger.newID(),
		TenantID:    tenantID,
		LogName:     logName,
		Event:       b.event,
		Description: description,
		SubjectType: b.subjectType,
		SubjectID:   b.subjectID,
		CauserID:    actor.ID,
		CauserType:  actor.Type,
		Properties:  cloneMap(b.properties),
		Old:         cloneMap(b.oldValues),
		New:         cloneMap(b.newValues),
		CreatedAt:   b.logger.now().UTC(),
	}

	if err := b.logger.store.Append(b.ctx, entry); err != nil {
		return Entry{}, err
	}

	return entry.Clone(), nil
}

func defaultIDGenerator() string {
	var buf [12]byte
	if _, err := rand.Read(buf[:]); err == nil {
		return "act_" + hex.EncodeToString(buf[:])
	}
	seq := fallbackSeq.Add(1)
	return fmt.Sprintf("act_%d_%d", time.Now().UTC().UnixNano(), seq)
}
