package supabase

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

const (
	// DefaultQueueName is the default pgmq queue name used when none is configured.
	DefaultQueueName = "jobs"

	// DefaultContentProfile is the PostgREST schema profile exposed by Supabase Queues.
	DefaultContentProfile = "pgmq_public"

	// DefaultVisibilityTimeout is the default pgmq visibility timeout applied on Dequeue.
	DefaultVisibilityTimeout = 30 * time.Second

	// DefaultHTTPTimeout is the default timeout applied to the HTTP client in APIStore.
	DefaultHTTPTimeout = 30 * time.Second

	// DefaultMaxAttempts is the default MaxAttempts applied when a job has MaxAttempts == 0.
	DefaultMaxAttempts = 3
)

var (
	// ErrInvalidConfig is returned when required store configuration is missing or invalid.
	ErrInvalidConfig = errors.New("supabase queue: invalid config")

	// ErrInvalidQueueName is returned when a pgmq queue name contains invalid characters.
	ErrInvalidQueueName = errors.New("supabase queue: invalid queue name")

	// ErrNilDB is returned by NewSQLStore when db is nil.
	ErrNilDB = errors.New("supabase queue: nil *sql.DB")
)

type storeOptions struct {
	queueName          string
	dlqName            string
	contentProfile     string
	visibilityTimeout  time.Duration
	defaultMaxAttempts int
	httpClient         *http.Client
	now                func() time.Time
}

func defaultStoreOptions() storeOptions {
	return storeOptions{
		queueName:          DefaultQueueName,
		contentProfile:     DefaultContentProfile,
		visibilityTimeout:  DefaultVisibilityTimeout,
		defaultMaxAttempts: DefaultMaxAttempts,
		now:                time.Now,
	}
}

// Option configures either an APIStore or a SQLStore.
type Option func(*storeOptions)

// WithQueueName sets the pgmq queue name. The name must match ^[a-zA-Z0-9_]+$.
func WithQueueName(name string) Option {
	return func(o *storeOptions) {
		o.queueName = strings.TrimSpace(name)
	}
}

// WithDeadLetterQueue configures a dedicated pgmq queue name to receive
// dead-lettered jobs instead of archiving them on the main queue.
// The name must match ^[a-zA-Z0-9_]+$.
func WithDeadLetterQueue(name string) Option {
	return func(o *storeOptions) {
		o.dlqName = strings.TrimSpace(name)
	}
}

// WithContentProfile overrides the PostgREST Content-Profile / Accept-Profile
// header used by APIStore (default: "pgmq_public").
func WithContentProfile(profile string) Option {
	return func(o *storeOptions) {
		if trimmed := strings.TrimSpace(profile); trimmed != "" {
			o.contentProfile = trimmed
		}
	}
}

// WithVisibilityTimeout sets the pgmq visibility timeout (sleep_seconds / vt)
// used when claiming messages in Dequeue. Non-positive values are ignored.
func WithVisibilityTimeout(d time.Duration) Option {
	return func(o *storeOptions) {
		if d > 0 {
			o.visibilityTimeout = d
		}
	}
}

// WithDefaultMaxAttempts sets the default MaxAttempts applied when a job has
// MaxAttempts == 0. Non-positive values are ignored.
func WithDefaultMaxAttempts(n int) Option {
	return func(o *storeOptions) {
		if n > 0 {
			o.defaultMaxAttempts = n
		}
	}
}

// WithHTTPClient overrides the *http.Client used by APIStore.
func WithHTTPClient(c *http.Client) Option {
	return func(o *storeOptions) {
		if c != nil {
			o.httpClient = c
		}
	}
}

// WithClock injects a custom clock function, useful for deterministic tests.
func WithClock(fn func() time.Time) Option {
	return func(o *storeOptions) {
		if fn != nil {
			o.now = fn
		}
	}
}

// ValidateQueueName enforces that name is non-empty and contains only ASCII
// letters, digits, and underscores ([a-zA-Z0-9_]), preventing SQL injection in
// pgmq queue and archive table identifiers.
func ValidateQueueName(name string) error {
	if name == "" {
		return fmt.Errorf("%w: queue name is required", ErrInvalidQueueName)
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if !isLetter && !isDigit && c != '_' {
			return fmt.Errorf("%w: %q must contain only [a-zA-Z0-9_]", ErrInvalidQueueName, name)
		}
	}
	return nil
}

type inflightEntry struct {
	msgID int64
	job   queue.Job
}

func prepareJob(job queue.Job, now time.Time, seq uint64, defaultMaxAttempts int) (queue.Job, int, error) {
	if err := job.Validate(); err != nil {
		return queue.Job{}, 0, err
	}

	nowUTC := now.UTC()
	prepared := job.Clone()
	if strings.TrimSpace(prepared.ID) == "" {
		prepared.ID = fmt.Sprintf("sb_%d_%d", nowUTC.UnixNano(), seq)
	}
	if prepared.CreatedAt.IsZero() {
		prepared.CreatedAt = nowUTC
	}
	if prepared.RunAt.IsZero() {
		prepared.RunAt = nowUTC
	}
	if prepared.MaxAttempts == 0 {
		prepared.MaxAttempts = defaultMaxAttempts
	}

	delaySeconds := computeDelaySeconds(nowUTC, prepared.RunAt)
	return prepared, delaySeconds, nil
}

func normalizeClaimedJob(job queue.Job, msgID int64, readCt int64, defaultMaxAttempts int) queue.Job {
	if strings.TrimSpace(job.ID) == "" {
		job.ID = fmt.Sprintf("pgmq_%d", msgID)
	}
	rc := int(readCt)
	if rc <= 0 {
		rc = 1
	}
	job.Attempts += rc
	if job.MaxAttempts <= 0 {
		job.MaxAttempts = defaultMaxAttempts
	}
	return job
}

func computeDelaySeconds(now, target time.Time) int {
	if target.IsZero() || !target.After(now) {
		return 0
	}
	secs := int(math.Ceil(target.Sub(now).Seconds()))
	if secs < 0 {
		return 0
	}
	return secs
}

func visibilitySeconds(d time.Duration) int {
	if d <= 0 {
		d = DefaultVisibilityTimeout
	}
	secs := int(math.Ceil(d.Seconds()))
	if secs < 1 {
		return 1
	}
	return secs
}

func redactSecrets(msg string, secrets ...string) string {
	out := msg
	for _, secret := range secrets {
		if secret != "" {
			out = strings.ReplaceAll(out, secret, "[REDACTED]")
		}
	}
	return out
}
