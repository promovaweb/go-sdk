package sysservice

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// RestartPolicy controls whether and when the service manager restarts the
// service process after it exits.
type RestartPolicy string

const (
	// RestartAlways restarts the service unconditionally after exit.
	RestartAlways RestartPolicy = "always"
	// RestartOnFailure restarts the service only when it exits with a non-zero status.
	RestartOnFailure RestartPolicy = "on-failure"
	// RestartNo disables automatic restarts.
	RestartNo RestartPolicy = "no"
)

// Platform identifies the target operating system service manager.
type Platform string

const (
	// PlatformLinux targets systemd unit files and systemctl.
	PlatformLinux Platform = "linux"
	// PlatformDarwin targets launchd property lists and launchctl.
	PlatformDarwin Platform = "darwin"
)

var (
	// ErrInvalidSpec indicates that a ServiceSpec failed validation.
	ErrInvalidSpec = errors.New("sysservice: invalid service spec")
	// ErrUnsupportedPlatform indicates that a requested platform is not supported.
	ErrUnsupportedPlatform = errors.New("sysservice: unsupported platform")
	// ErrInvalidName indicates that a service name contains disallowed characters.
	ErrInvalidName = errors.New("sysservice: invalid service name")

	validServiceName = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
	validEnvKey      = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
)

// ServiceSpec describes a native OS service definition for systemd or launchd.
type ServiceSpec struct {
	// Name is the unique service identifier (must match ^[a-zA-Z0-9._-]+$).
	Name string
	// DisplayName is an optional human-readable label.
	DisplayName string
	// Description explains the purpose of the service (used by systemd).
	Description string
	// Executable is the path to the service binary.
	Executable string
	// Args are optional command-line arguments passed to Executable.
	Args []string
	// WorkingDir is the optional working directory for the service process.
	WorkingDir string
	// Env defines optional environment variables for the service process.
	Env map[string]string
	// UserScope installs the service for the current user (systemd --user / LaunchAgents)
	// rather than system-wide.
	UserScope bool
	// RestartPolicy defines the restart strategy. Defaults to RestartOnFailure when empty.
	RestartPolicy RestartPolicy
	// RestartSec is the delay in seconds before restarting (must be >= 0).
	RestartSec int
	// StdoutLog is an optional file path for standard output logs.
	StdoutLog string
	// StderrLog is an optional file path for standard error logs.
	StderrLog string
}

// ServiceStatus captures the observed runtime and installation state of a service.
type ServiceStatus struct {
	// Installed reports whether the unit or plist file exists on disk.
	Installed bool
	// Running reports whether the service is currently active/running.
	Running bool
	// Enabled reports whether the service is enabled to start automatically.
	Enabled bool
	// PID is the main process ID if running and available, otherwise 0.
	PID int
	// UnitPath is the resolved filesystem path for the unit or plist file.
	UnitPath string
	// RawState holds the raw status output returned by the service manager.
	RawState string
}

// Validate checks that s contains safe and valid values for rendering and
// lifecycle management.
func (s ServiceSpec) Validate() error {
	if err := validateName(s.Name); err != nil {
		return err
	}
	if strings.TrimSpace(s.Executable) == "" {
		return fmt.Errorf("%w: executable is required", ErrInvalidSpec)
	}
	if containsNewlineOrNul(s.Executable) {
		return fmt.Errorf("%w: executable contains newline or NUL byte", ErrInvalidSpec)
	}
	if containsNewlineOrNul(s.DisplayName) {
		return fmt.Errorf("%w: display name contains newline or NUL byte", ErrInvalidSpec)
	}
	if containsNewlineOrNul(s.Description) {
		return fmt.Errorf("%w: description contains newline or NUL byte", ErrInvalidSpec)
	}
	if containsNewlineOrNul(s.WorkingDir) {
		return fmt.Errorf("%w: working directory contains newline or NUL byte", ErrInvalidSpec)
	}
	if containsNewlineOrNul(s.StdoutLog) {
		return fmt.Errorf("%w: stdout log path contains newline or NUL byte", ErrInvalidSpec)
	}
	if containsNewlineOrNul(s.StderrLog) {
		return fmt.Errorf("%w: stderr log path contains newline or NUL byte", ErrInvalidSpec)
	}
	for i, arg := range s.Args {
		if containsNewlineOrNul(arg) {
			return fmt.Errorf("%w: arg[%d] contains newline or NUL byte", ErrInvalidSpec, i)
		}
	}
	for k, v := range s.Env {
		if !validEnvKey.MatchString(k) {
			return fmt.Errorf("%w: invalid env key %q", ErrInvalidSpec, k)
		}
		if containsNewlineOrNul(v) {
			return fmt.Errorf("%w: env %q contains newline or NUL byte", ErrInvalidSpec, k)
		}
	}
	if s.RestartSec < 0 {
		return fmt.Errorf("%w: restart delay cannot be negative", ErrInvalidSpec)
	}
	switch s.RestartPolicy {
	case "", RestartAlways, RestartOnFailure, RestartNo:
	default:
		return fmt.Errorf("%w: invalid restart policy %q", ErrInvalidSpec, s.RestartPolicy)
	}
	return nil
}

func (s ServiceSpec) effectiveRestartPolicy() RestartPolicy {
	if s.RestartPolicy == "" {
		return RestartOnFailure
	}
	return s.RestartPolicy
}

func validateName(name string) error {
	if !validServiceName.MatchString(name) {
		return fmt.Errorf("%w: %q must match %s", ErrInvalidName, name, validServiceName.String())
	}
	if strings.Contains(name, "..") {
		return fmt.Errorf("%w: %q cannot contain '..'", ErrInvalidName, name)
	}
	return nil
}

func containsNewlineOrNul(s string) bool {
	return strings.ContainsAny(s, "\r\n\x00")
}
