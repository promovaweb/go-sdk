package herdrcore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// ServerService exposes core lifecycle and status operations (`server.*`).
type ServerService struct {
	// client is the owning SDK client.
	client *Client
}

// HolderInfo describes one terminal holder process managed by the core.
type HolderInfo struct {
	// PID is the holder process ID.
	PID uint32 `json:"pid"`
	// Instance identifies this holder instance.
	Instance string `json:"instance"`
	// Current is true when this holder matches the core build and accepts new terminals.
	Current bool `json:"current"`
	// Terminals is the count of live terminals owned by this holder.
	Terminals uint64 `json:"terminals"`
}

// ServerStatus is returned by [ServerService.Status] (`server.status`).
type ServerStatus struct {
	// Core identifies the running herdr-core instance.
	Core CoreInfo `json:"core"`
	// Version is the herdr-core version string.
	Version string `json:"version"`
	// PID is the core process ID.
	PID uint32 `json:"pid"`
	// UptimeMS is how long the core has been running, in milliseconds.
	UptimeMS uint64 `json:"uptime_ms"`
	// Holder is the active holder receiving new terminals, or nil if none.
	Holder *HolderInfo `json:"holder,omitempty"`
	// Holders lists all active and draining holders.
	Holders []HolderInfo `json:"holders"`
	// Live is the number of live terminals.
	Live uint64 `json:"live"`
	// Finished is the number of finished terminals still retained.
	Finished uint64 `json:"finished"`
	// InstalledBy names the package manager that installed hc (nil for plain installs).
	InstalledBy *string `json:"installed_by,omitempty"`
	// KeepsRunningAfterLogout reports whether systemd lingering is enabled.
	KeepsRunningAfterLogout *bool `json:"keeps_running_after_logout,omitempty"`
	// LogoutLingerUser is the account for `loginctl enable-linger`, when applicable.
	LogoutLingerUser *string `json:"logout_linger_user,omitempty"`
}

// Uptime returns the core uptime as a [time.Duration].
func (s ServerStatus) Uptime() time.Duration {
	const maxMS = uint64(1<<63-1) / uint64(time.Millisecond)
	if s.UptimeMS > maxMS {
		return time.Duration(1<<63 - 1)
	}
	return time.Duration(s.UptimeMS) * time.Millisecond
}

// StopResult is returned by [ServerService.Stop] and [ServerService.Restart].
type StopResult struct {
	// Stopped reports whether the core accepted the stop or restart request.
	Stopped bool `json:"stopped"`
}

// RestartOptions configures [ServerService.Restart] (`server.restart`).
type RestartOptions struct {
	// Environment optionally replaces the environment for the next core process
	// (must include PATH when set). Values are never logged or included in errors.
	Environment map[string]string
}

// LogValue redacts Environment values so secrets never appear in slog output.
func (o RestartOptions) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Int("environment_keys", len(o.Environment)),
	)
}

// String redacts Environment values so secrets never appear in formatted output.
func (o RestartOptions) String() string {
	return fmt.Sprintf("RestartOptions{environment_keys:%d}", len(o.Environment))
}

// restartRequest is the wire payload for `server.restart`.
type restartRequest struct {
	// Environment replaces the core environment when non-nil.
	Environment map[string]string `json:"environment,omitempty"`
}

// Status returns the running core's identity, version, PID, uptime, holders,
// and terminal counts (`server.status`).
func (s *ServerService) Status(ctx context.Context) (ServerStatus, error) {
	var out ServerStatus
	if err := s.client.callWithOptions(ctx, "server.status", struct{}{}, &out, callOptions{
		validateResponse: func(_ json.RawMessage) error {
			if out.Version == "" {
				return errors.New("missing version in server.status result")
			}
			return nil
		},
	}); err != nil {
		return ServerStatus{}, err
	}
	return out, nil
}

// Stop stops the core and its programs (`server.stop`). Kept terminals remain
// pending and recover when the core next starts. This call is mutating and is
// never retried automatically.
func (s *ServerService) Stop(ctx context.Context) (StopResult, error) {
	var out StopResult
	if err := s.client.callWithOptions(ctx, "server.stop", struct{}{}, &out, callOptions{
		mutating: true,
		validateResponse: func(raw json.RawMessage) error {
			return requireJSONKey(raw, "stopped")
		},
	}); err != nil {
		return StopResult{}, err
	}
	return out, nil
}

// Restart performs a planned restart of the core while keeping running programs
// alive for adoption by the next core (`server.restart`). This call is mutating
// and is never retried automatically.
func (s *ServerService) Restart(ctx context.Context, opts *RestartOptions) (StopResult, error) {
	var req restartRequest
	if opts != nil && opts.Environment != nil {
		req.Environment = opts.Environment
	}
	var out StopResult
	if err := s.client.callWithOptions(ctx, "server.restart", req, &out, callOptions{
		mutating: true,
		validateResponse: func(raw json.RawMessage) error {
			return requireJSONKey(raw, "stopped")
		},
	}); err != nil {
		return StopResult{}, err
	}
	return out, nil
}
