package supervisor

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

const defaultShutdownTimeout = 15 * time.Second

type managedService struct {
	name string
	fn   ServiceFunc
	cfg  serviceConfig

	state       ServiceState
	restarts    int
	lastErr     error
	startedAt   time.Time
	updatedAt   time.Time
	restartLog  []time.Time
	cancel      context.CancelFunc
	doneCh      chan struct{}
}

// Supervisor coordinates the lifecycle, automatic restarts, health reporting, and ordered
// graceful shutdown of multiple named long-running services.
type Supervisor struct {
	mu              sync.RWMutex
	clock           func() time.Time
	shutdownTimeout time.Duration
	running         bool
	services        []*managedService
	byName          map[string]*managedService
}

// New constructs a Supervisor configured with the provided Option modifiers.
func New(opts ...Option) *Supervisor {
	s := &Supervisor{
		clock:           time.Now,
		shutdownTimeout: defaultShutdownTimeout,
		byName:          make(map[string]*managedService),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func (s *Supervisor) nowUTC() time.Time {
	return s.clock().UTC()
}

// Register adds a named service to the Supervisor before Run is called.
// Services are started concurrently when Run begins and stopped in reverse registration
// order when Run's context is cancelled.
func (s *Supervisor) Register(name string, fn ServiceFunc, opts ...ServiceOption) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return ErrInvalidServiceName
	}
	if fn == nil {
		return ErrNilServiceFunc
	}

	cfg := defaultServiceConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return ErrAlreadyRunning
	}
	if _, exists := s.byName[trimmed]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicateService, trimmed)
	}

	now := s.nowUTC()
	svc := &managedService{
		name:      trimmed,
		fn:        fn,
		cfg:       cfg,
		state:     StateStarting,
		updatedAt: now,
	}
	s.services = append(s.services, svc)
	s.byName[trimmed] = svc
	return nil
}

// HealthSnapshot returns a point-in-time health snapshot of all registered services,
// ordered strictly by their registration sequence.
func (s *Supervisor) HealthSnapshot() []ServiceHealth {
	s.mu.RLock()
	defer s.mu.RUnlock()

	now := s.nowUTC()
	out := make([]ServiceHealth, len(s.services))
	for i, svc := range s.services {
		out[i] = snapshotLocked(svc, now)
	}
	return out
}

func snapshotLocked(svc *managedService, now time.Time) ServiceHealth {
	var errMsg string
	if svc.lastErr != nil {
		errMsg = svc.lastErr.Error()
	}
	var uptime time.Duration
	if svc.state == StateRunning && !svc.startedAt.IsZero() {
		if d := now.Sub(svc.startedAt); d > 0 {
			uptime = d
		}
	}
	return ServiceHealth{
		Name:      svc.name,
		State:     svc.state,
		Restarts:  svc.restarts,
		LastError: errMsg,
		StartedAt: svc.startedAt,
		UpdatedAt: svc.updatedAt,
		Uptime:    uptime,
	}
}

// Run starts all registered services in isolated goroutines and supervises them until either:
//   - ctx is cancelled (triggering reverse-order graceful shutdown within ShutdownTimeout), or
//   - all registered services have naturally reached a terminal state (StateStopped or StateFailed).
//
// If no services are registered, Run returns nil immediately (or ctx.Err() if ctx is already cancelled).
// Any terminal service errors (such as ErrCircuitOpen, unrecovered failure under RestartNever, or
// ErrShutdownTimeout) are combined via errors.Join and returned.
func (s *Supervisor) Run(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return ErrAlreadyRunning
	}
	if len(s.services) == 0 {
		s.mu.Unlock()
		return ctx.Err()
	}
	s.running = true

	services := make([]*managedService, len(s.services))
	copy(services, s.services)

	svcContexts := make([]context.Context, len(services))
	now := s.nowUTC()
	for i, svc := range services {
		svcCtx, cancel := context.WithCancel(context.Background())
		svc.cancel = cancel
		svc.doneCh = make(chan struct{})
		svc.state = StateStarting
		svc.restarts = 0
		svc.lastErr = nil
		svc.startedAt = time.Time{}
		svc.updatedAt = now
		svc.restartLog = nil
		svcContexts[i] = svcCtx
	}
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()

	allDone := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(len(services))

	for i, svc := range services {
		svcCtx := svcContexts[i]
		go func(ms *managedService, runCtx context.Context) {
			defer wg.Done()
			defer close(ms.doneCh)
			s.runServiceLoop(runCtx, ctx, ms)
		}(svc, svcCtx)
	}

	go func() {
		wg.Wait()
		close(allDone)
	}()

	var shutdownErr error
	select {
	case <-allDone:
		// All services finished on their own before root ctx cancellation.
	case <-ctx.Done():
		shutdownErr = s.shutdownReverse(services)
	}

	// Collect terminal failure errors in registration order.
	var errs []error
	s.mu.RLock()
	for _, svc := range services {
		if svc.state == StateFailed && svc.lastErr != nil {
			errs = append(errs, fmt.Errorf("service %q: %w", svc.name, svc.lastErr))
		}
	}
	s.mu.RUnlock()

	if shutdownErr != nil {
		errs = append(errs, shutdownErr)
	}
	return errors.Join(errs...)
}

func (s *Supervisor) shutdownReverse(services []*managedService) error {
	deadlineCtx, cancelDeadline := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancelDeadline()

	var timedOut []string

	// Stop services strictly in reverse registration order.
	for i := len(services) - 1; i >= 0; i-- {
		svc := services[i]
		s.mu.RLock()
		cancelFn := svc.cancel
		doneCh := svc.doneCh
		s.mu.RUnlock()

		if cancelFn != nil {
			cancelFn()
		}

		select {
		case <-doneCh:
			// Service stopped cleanly within remaining shutdown budget.
		case <-deadlineCtx.Done():
			timedOut = append(timedOut, svc.name)
			// Cancel all remaining earlier services immediately so they begin tearing down too.
			for j := i - 1; j >= 0; j-- {
				rem := services[j]
				s.mu.RLock()
				remCancel := rem.cancel
				s.mu.RUnlock()
				if remCancel != nil {
					remCancel()
				}
			}
			// Collect any remaining services that have not already exited.
			for j := i - 1; j >= 0; j-- {
				rem := services[j]
				select {
				case <-rem.doneCh:
				default:
					timedOut = append(timedOut, rem.name)
				}
			}
			return fmt.Errorf("%w: pending services [%s]", ErrShutdownTimeout, strings.Join(timedOut, ", "))
		}
	}

	return nil
}

func (s *Supervisor) transition(svc *managedService, next ServiceState, started bool, lastErr error, incRestart bool) {
	s.mu.Lock()
	now := s.nowUTC()
	svc.state = next
	svc.updatedAt = now
	if started {
		svc.startedAt = now
	}
	if lastErr != nil {
		svc.lastErr = lastErr
	}
	if incRestart {
		svc.restarts++
	}
	snap := snapshotLocked(svc, now)
	cb := svc.cfg.onStateChange
	s.mu.Unlock()

	if cb != nil {
		// Invoke user callback outside Supervisor mutex to prevent deadlocks if callback reads HealthSnapshot.
		safeInvokeCallback(cb, snap)
	}
}

func safeInvokeCallback(cb func(ServiceHealth), snap ServiceHealth) {
	defer func() {
		_ = recover()
	}()
	cb(snap)
}

func (s *Supervisor) runServiceLoop(svcCtx context.Context, rootCtx context.Context, svc *managedService) {
	attempt := 0

	for {
		if svcCtx.Err() != nil || rootCtx.Err() != nil {
			s.transition(svc, StateStopped, false, nil, false)
			return
		}

		s.transition(svc, StateRunning, true, nil, false)
		err := invokeServiceSafely(svcCtx, svc.name, svc.fn)

		// Check if termination happened due to supervisor shutdown or explicit service cancellation.
		shuttingDown := svcCtx.Err() != nil || rootCtx.Err() != nil
		if shuttingDown {
			// Context cancellation during shutdown is considered a clean stop.
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || err == nil {
				s.transition(svc, StateStopped, false, nil, false)
			} else {
				// Preserve non-context error visibility while marking service stopped on shutdown.
				s.transition(svc, StateStopped, false, err, false)
			}
			return
		}

		// Evaluate RestartPolicy when supervisor is NOT shutting down.
		shouldRestart := false
		switch svc.cfg.policy {
		case RestartAlways:
			shouldRestart = true
		case RestartOnFailure:
			shouldRestart = err != nil
		case RestartNever:
			shouldRestart = false
		default:
			shouldRestart = err != nil
		}

		if !shouldRestart {
			if err != nil {
				s.transition(svc, StateFailed, false, err, false)
			} else {
				s.transition(svc, StateStopped, false, nil, false)
			}
			return
		}

		// Evaluate circuit breaker before scheduling a restart.
		if tripped, tripErr := s.checkAndRecordRestart(svc, err); tripped {
			s.transition(svc, StateFailed, false, tripErr, false)
			return
		}

		delay := computeBackoffWithJitter(attempt, svc.cfg.minBackoff, svc.cfg.maxBackoff)
		attempt++

		s.transition(svc, StateRestarting, false, err, true)

		timer := time.NewTimer(delay)
		select {
		case <-timer.C:
			// Ready for next execution attempt.
		case <-svcCtx.Done():
			timer.Stop()
			s.transition(svc, StateStopped, false, nil, false)
			return
		case <-rootCtx.Done():
			timer.Stop()
			// Wait for shutdownReverse to cancel svcCtx in reverse order, or exit immediately
			// because the service is idle in backoff (not actively running work).
			<-svcCtx.Done()
			s.transition(svc, StateStopped, false, nil, false)
			return
		}
	}
}

func (s *Supervisor) checkAndRecordRestart(svc *managedService, cause error) (bool, error) {
	if svc.cfg.maxRestarts <= 0 || svc.cfg.breakerWindow <= 0 {
		return false, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.nowUTC()
	cutoff := now.Add(-svc.cfg.breakerWindow)

	valid := svc.restartLog[:0]
	for _, ts := range svc.restartLog {
		if !ts.Before(cutoff) {
			valid = append(valid, ts)
		}
	}
	svc.restartLog = valid

	if len(svc.restartLog) >= svc.cfg.maxRestarts {
		if cause != nil {
			return true, fmt.Errorf("%w (max %d within %s): last error: %w",
				ErrCircuitOpen, svc.cfg.maxRestarts, svc.cfg.breakerWindow, cause)
		}
		return true, fmt.Errorf("%w (max %d within %s)",
			ErrCircuitOpen, svc.cfg.maxRestarts, svc.cfg.breakerWindow)
	}

	svc.restartLog = append(svc.restartLog, now)
	return false, nil
}

func invokeServiceSafely(ctx context.Context, name string, fn ServiceFunc) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &PanicError{
				Service: name,
				Value:   r,
				Stack:   debug.Stack(),
			}
		}
	}()
	return fn(ctx)
}

func computeBackoffWithJitter(attempt int, minDelay, maxDelay time.Duration) time.Duration {
	if minDelay <= 0 {
		minDelay = 100 * time.Millisecond
	}
	if maxDelay < minDelay {
		maxDelay = minDelay
	}

	// Cap shift to avoid integer overflow.
	shift := attempt
	if shift > 30 {
		shift = 30
	}

	base := minDelay
	for i := 0; i < shift; i++ {
		if base >= maxDelay/2 {
			base = maxDelay
			break
		}
		base *= 2
	}
	if base > maxDelay {
		base = maxDelay
	}

	// Equal jitter: [0.5 * base, 1.0 * base], bounded by [minDelay, maxDelay].
	half := base / 2
	if half <= 0 {
		return minDelay
	}
	jitterRange := base - half
	var jitter time.Duration
	if jitterRange > 0 {
		jitter = time.Duration(cryptoRandInt63n(int64(jitterRange) + 1))
	}
	res := half + jitter
	if res < minDelay {
		res = minDelay
	}
	if res > maxDelay {
		res = maxDelay
	}
	return res
}

func cryptoRandInt63n(n int64) int64 {
	if n <= 1 {
		return 0
	}
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return n / 2
	}
	val := int64(binary.LittleEndian.Uint64(buf[:]) & 0x7fffffffffffffff)
	return val % n
}
