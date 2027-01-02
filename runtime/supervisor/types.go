package supervisor

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Sentinel errors returned by Supervisor and FileLock operations.
var (
	// ErrInvalidServiceName indicates an empty or whitespace-only service name.
	ErrInvalidServiceName = errors.New("supervisor: service name must not be empty")
	// ErrNilServiceFunc indicates a nil ServiceFunc passed to Register.
	ErrNilServiceFunc = errors.New("supervisor: service func must not be nil")
	// ErrDuplicateService indicates a service with the same name is already registered.
	ErrDuplicateService = errors.New("supervisor: duplicate service name")
	// ErrAlreadyRunning indicates Register or Run was called while Supervisor is already running.
	ErrAlreadyRunning = errors.New("supervisor: supervisor is already running")
	// ErrCircuitOpen indicates a service exceeded its maximum restarts within the configured window.
	ErrCircuitOpen = errors.New("supervisor: service circuit breaker open")
	// ErrShutdownTimeout indicates one or more services did not stop within the shutdown timeout.
	ErrShutdownTimeout = errors.New("supervisor: graceful shutdown timed out")
	// ErrLockHeld indicates the file lock is currently held by another active lock handle or process.
	ErrLockHeld = errors.New("supervisor: file lock is already held")
	// ErrInvalidLockPath indicates an empty or whitespace-only file lock path.
	ErrInvalidLockPath = errors.New("supervisor: file lock path must not be empty")
)

// PanicError wraps a recovered panic value from a running ServiceFunc so callers
// can inspect it via errors.As without crashing the entire process.
type PanicError struct {
	Service string
	Value   any
	Stack   []byte
}

// Error formats the recovered panic value and service name.
func (e *PanicError) Error() string {
	return fmt.Sprintf("supervisor: service %q panicked: %v", e.Service, e.Value)
}

// RestartPolicy controls whether and when a terminated service should be restarted.
type RestartPolicy string

const (
	// RestartAlways restarts the service whenever it exits (nil error, non-nil error, or panic),
	// unless the supervisor itself is shutting down.
	RestartAlways RestartPolicy = "always"
	// RestartOnFailure restarts the service only when it returns a non-nil error or panics,
	// unless the supervisor itself is shutting down. This is the default policy.
	RestartOnFailure RestartPolicy = "on_failure"
	// RestartNever runs the service at most once and never restarts it.
	RestartNever RestartPolicy = "never"
)

// Valid reports whether p is one of the recognized RestartPolicy constants.
func (p RestartPolicy) Valid() bool {
	switch p {
	case RestartAlways, RestartOnFailure, RestartNever:
		return true
	default:
		return false
	}
}

// ServiceState represents the lifecycle state of a managed service.
type ServiceState string

const (
	// StateStarting indicates the service is registered or preparing to enter execution.
	StateStarting ServiceState = "starting"
	// StateRunning indicates the service goroutine is actively executing its ServiceFunc.
	StateRunning ServiceState = "running"
	// StateRestarting indicates the service exited and is waiting for its backoff delay before restarting.
	StateRestarting ServiceState = "restarting"
	// StateStopped indicates the service exited cleanly and will not restart.
	StateStopped ServiceState = "stopped"
	// StateFailed indicates the service terminated with an error (or open circuit breaker) and will not restart.
	StateFailed ServiceState = "failed"
)

// ServiceFunc is the execution signature for a supervised worker or long-running service.
// Implementations must respect ctx.Done() to support coordinated graceful shutdown.
type ServiceFunc func(ctx context.Context) error

// ServiceHealth captures a point-in-time health snapshot of an individual supervised service.
type ServiceHealth struct {
	// Name is the unique identifier registered for the service.
	Name string `json:"name"`
	// State is the current lifecycle state (starting, running, restarting, stopped, failed).
	State ServiceState `json:"state"`
	// Restarts is the total number of restart attempts performed so far.
	Restarts int `json:"restarts"`
	// LastError holds the message of the most recent error or panic, if any.
	LastError string `json:"last_error,omitempty"`
	// StartedAt is the UTC timestamp of the most recent service start, or zero if not started yet.
	StartedAt time.Time `json:"started_at,omitempty"`
	// UpdatedAt is the UTC timestamp of the most recent state transition.
	UpdatedAt time.Time `json:"updated_at"`
	// Uptime is the elapsed duration while in StateRunning, or 0 when not currently running.
	Uptime time.Duration `json:"uptime"`
}

type serviceConfig struct {
	policy        RestartPolicy
	minBackoff    time.Duration
	maxBackoff    time.Duration
	maxRestarts   int
	breakerWindow time.Duration
	onStateChange func(ServiceHealth)
}

func defaultServiceConfig() serviceConfig {
	return serviceConfig{
		policy:     RestartOnFailure,
		minBackoff: 100 * time.Millisecond,
		maxBackoff: 10 * time.Second,
	}
}

// ServiceOption customizes the supervision behavior of an individual registered service.
type ServiceOption func(*serviceConfig)

// WithRestartPolicy sets the RestartPolicy for the service.
// Invalid values fall back to RestartOnFailure.
func WithRestartPolicy(policy RestartPolicy) ServiceOption {
	return func(cfg *serviceConfig) {
		if policy.Valid() {
			cfg.policy = policy
		}
	}
}

// WithBackoff configures the minimum and maximum exponential backoff delays between restarts.
// Non-positive values are ignored; if max < min, max is clamped to min.
func WithBackoff(min, max time.Duration) ServiceOption {
	return func(cfg *serviceConfig) {
		if min > 0 {
			cfg.minBackoff = min
		}
		if max > 0 {
			cfg.maxBackoff = max
		}
		if cfg.maxBackoff < cfg.minBackoff {
			cfg.maxBackoff = cfg.minBackoff
		}
	}
}

// WithCircuitBreaker trips the service into StateFailed with ErrCircuitOpen if more than
// maxRestarts restart attempts occur within window. If maxRestarts <= 0 or window <= 0,
// the circuit breaker is disabled.
func WithCircuitBreaker(maxRestarts int, window time.Duration) ServiceOption {
	return func(cfg *serviceConfig) {
		if maxRestarts > 0 && window > 0 {
			cfg.maxRestarts = maxRestarts
			cfg.breakerWindow = window
		} else {
			cfg.maxRestarts = 0
			cfg.breakerWindow = 0
		}
	}
}

// WithOnStateChange registers a callback invoked synchronously in order whenever the service
// transitions state. The callback receives an immutable ServiceHealth snapshot.
func WithOnStateChange(fn func(ServiceHealth)) ServiceOption {
	return func(cfg *serviceConfig) {
		cfg.onStateChange = fn
	}
}

// Option configures global Supervisor behavior.
type Option func(*Supervisor)

// WithShutdownTimeout sets the maximum duration allowed for all services to stop gracefully
// in reverse registration order after Run's context is cancelled. Default is 15 seconds.
func WithShutdownTimeout(timeout time.Duration) Option {
	return func(s *Supervisor) {
		if timeout > 0 {
			s.shutdownTimeout = timeout
		}
	}
}

// WithClock overrides the time source used for timestamps, uptime calculation, and circuit-breaker
// window tracking. Passing nil keeps time.Now.
func WithClock(clock func() time.Time) Option {
	return func(s *Supervisor) {
		if clock != nil {
			s.clock = clock
		}
	}
}
