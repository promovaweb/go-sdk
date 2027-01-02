// Package supervisor orchestrates long-running services and workers in a single Go binary
// with restart policies, exponential backoff with jitter, circuit breaking, panic recovery,
// ordered graceful shutdown, and cross-process single-instance file locking.
//
// Services are registered via Supervisor.Register with configurable ServiceOption modifiers
// (WithRestartPolicy, WithBackoff, WithCircuitBreaker, WithOnStateChange) and executed
// concurrently via Supervisor.Run. When the root context is cancelled, services are stopped
// gracefully in reverse registration order within the configured shutdown timeout.
//
// FileLock provides advisory cross-process mutual exclusion (Acquire, TryAcquire, Release)
// backed by OS file locks, recording the holder PID and UTC timestamp so single-node binaries
// avoid concurrent corruption of local SQLite databases or state directories.
package supervisor
