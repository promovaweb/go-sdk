package sysservice

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Option configures a Manager instance.
type Option func(*Manager)

// WithPlatform overrides the target platform (defaults to runtime.GOOS).
func WithPlatform(p Platform) Option {
	return func(m *Manager) {
		m.platform = p
	}
}

// WithRunner sets the CommandRunner used to invoke systemctl/launchctl.
func WithRunner(r CommandRunner) Option {
	return func(m *Manager) {
		if r != nil {
			m.runner = r
		}
	}
}

// WithUnitDir overrides the directory where unit (.service) or plist (.plist)
// files are written and looked up.
func WithUnitDir(dir string) Option {
	return func(m *Manager) {
		m.unitDir = dir
	}
}

// WithDryRun toggles dry-run mode. When enabled, Manager performs validation
// and path resolution without writing/removing files or executing OS commands.
func WithDryRun(dryRun bool) Option {
	return func(m *Manager) {
		m.dryRun = dryRun
	}
}

// Manager installs, removes, controls, and inspects native OS services on Linux
// (systemd) and macOS (launchd).
type Manager struct {
	platform Platform
	runner   CommandRunner
	unitDir  string
	dryRun   bool
}

// NewManager creates a Manager configured with the supplied options.
func NewManager(opts ...Option) *Manager {
	m := &Manager{
		platform: Platform(runtime.GOOS),
		runner:   ExecRunner{},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}
	return m
}

// UnitPath returns the resolved filesystem path for the named service's unit
// or plist file.
func (m *Manager) UnitPath(name string) (string, error) {
	if err := validateName(name); err != nil {
		return "", err
	}
	return m.unitPath(name, true)
}

func (m *Manager) unitPath(name string, userScope bool) (string, error) {
	ext, err := m.unitExtension()
	if err != nil {
		return "", err
	}
	dir := m.unitDir
	if dir == "" {
		dir, err = m.defaultUnitDir(userScope)
		if err != nil {
			return "", err
		}
	}
	return filepath.Join(dir, name+ext), nil
}

func (m *Manager) unitExtension() (string, error) {
	switch m.platform {
	case PlatformLinux:
		return ".service", nil
	case PlatformDarwin:
		return ".plist", nil
	default:
		return "", fmt.Errorf("%w: %q", ErrUnsupportedPlatform, m.platform)
	}
}

func (m *Manager) defaultUnitDir(userScope bool) (string, error) {
	switch m.platform {
	case PlatformLinux:
		if userScope {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("sysservice: resolve home dir: %w", err)
			}
			return filepath.Join(home, ".config", "systemd", "user"), nil
		}
		return "/etc/systemd/system", nil
	case PlatformDarwin:
		if userScope {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("sysservice: resolve home dir: %w", err)
			}
			return filepath.Join(home, "Library", "LaunchAgents"), nil
		}
		return "/Library/LaunchDaemons", nil
	default:
		return "", fmt.Errorf("%w: %q", ErrUnsupportedPlatform, m.platform)
	}
}

// Install renders the native unit or plist file, writes it to disk, reloads the
// service manager, and enables the service.
func (m *Manager) Install(ctx context.Context, spec ServiceSpec) error {
	if err := spec.Validate(); err != nil {
		return err
	}
	var (
		content string
		err     error
	)
	switch m.platform {
	case PlatformLinux:
		content, err = RenderSystemdUnit(spec)
	case PlatformDarwin:
		content, err = RenderLaunchdPlist(spec)
	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedPlatform, m.platform)
	}
	if err != nil {
		return err
	}

	path, err := m.unitPath(spec.Name, spec.UserScope)
	if err != nil {
		return err
	}
	if m.dryRun {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("sysservice: create unit dir: %w", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("sysservice: write unit file: %w", err)
	}

	switch m.platform {
	case PlatformLinux:
		if _, err := m.runner.Run(ctx, "systemctl", systemdArgs(spec.UserScope, "daemon-reload")...); err != nil {
			return err
		}
		_, err = m.runner.Run(ctx, "systemctl", systemdArgs(spec.UserScope, "enable", spec.Name)...)
		return err
	case PlatformDarwin:
		_, err = m.runner.Run(ctx, "launchctl", "load", "-w", path)
		return err
	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedPlatform, m.platform)
	}
}

// Uninstall disables/unloads the service and removes its unit or plist file.
func (m *Manager) Uninstall(ctx context.Context, name string, userScope bool) error {
	if err := validateName(name); err != nil {
		return err
	}
	path, err := m.unitPath(name, userScope)
	if err != nil {
		return err
	}
	if m.dryRun {
		return nil
	}

	switch m.platform {
	case PlatformLinux:
		_, _ = m.runner.Run(ctx, "systemctl", systemdArgs(userScope, "disable", "--now", name)...)
	case PlatformDarwin:
		_, _ = m.runner.Run(ctx, "launchctl", "unload", "-w", path)
	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedPlatform, m.platform)
	}

	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("sysservice: remove unit file: %w", err)
	}

	if m.platform == PlatformLinux {
		_, err = m.runner.Run(ctx, "systemctl", systemdArgs(userScope, "daemon-reload")...)
		return err
	}
	return nil
}

// Start starts the named service.
func (m *Manager) Start(ctx context.Context, name string, userScope bool) error {
	if err := validateName(name); err != nil {
		return err
	}
	if m.dryRun {
		return nil
	}
	switch m.platform {
	case PlatformLinux:
		_, err := m.runner.Run(ctx, "systemctl", systemdArgs(userScope, "start", name)...)
		return err
	case PlatformDarwin:
		_, err := m.runner.Run(ctx, "launchctl", "start", name)
		return err
	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedPlatform, m.platform)
	}
}

// Stop stops the named service.
func (m *Manager) Stop(ctx context.Context, name string, userScope bool) error {
	if err := validateName(name); err != nil {
		return err
	}
	if m.dryRun {
		return nil
	}
	switch m.platform {
	case PlatformLinux:
		_, err := m.runner.Run(ctx, "systemctl", systemdArgs(userScope, "stop", name)...)
		return err
	case PlatformDarwin:
		_, err := m.runner.Run(ctx, "launchctl", "stop", name)
		return err
	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedPlatform, m.platform)
	}
}

// Restart restarts the named service.
func (m *Manager) Restart(ctx context.Context, name string, userScope bool) error {
	if err := validateName(name); err != nil {
		return err
	}
	if m.dryRun {
		return nil
	}
	switch m.platform {
	case PlatformLinux:
		_, err := m.runner.Run(ctx, "systemctl", systemdArgs(userScope, "restart", name)...)
		return err
	case PlatformDarwin:
		if _, err := m.runner.Run(ctx, "launchctl", "stop", name); err != nil {
			return err
		}
		_, err := m.runner.Run(ctx, "launchctl", "start", name)
		return err
	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedPlatform, m.platform)
	}
}

// Status inspects the installation and runtime state of the named service.
func (m *Manager) Status(ctx context.Context, name string, userScope bool) (ServiceStatus, error) {
	if err := validateName(name); err != nil {
		return ServiceStatus{}, err
	}
	path, err := m.unitPath(name, userScope)
	if err != nil {
		return ServiceStatus{}, err
	}
	status := ServiceStatus{UnitPath: path}
	if _, err := os.Stat(path); err == nil {
		status.Installed = true
	}
	if m.dryRun {
		return status, nil
	}

	switch m.platform {
	case PlatformLinux:
		out, err := m.runner.Run(ctx, "systemctl", systemdArgs(userScope, "show", "--property=ActiveState,UnitFileState,MainPID", name)...)
		status.RawState = strings.TrimSpace(string(out))
		if err != nil {
			return status, nil
		}
		for _, line := range strings.Split(status.RawState, "\n") {
			k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
			if !ok {
				continue
			}
			switch k {
			case "ActiveState":
				status.Running = v == "active"
			case "UnitFileState":
				status.Enabled = v == "enabled"
			case "MainPID":
				if pid, perr := strconv.Atoi(v); perr == nil && pid > 0 {
					status.PID = pid
				}
			}
		}
		return status, nil
	case PlatformDarwin:
		out, err := m.runner.Run(ctx, "launchctl", "list", name)
		status.RawState = strings.TrimSpace(string(out))
		if err != nil {
			return status, nil
		}
		status.Enabled = true
		for _, line := range strings.Split(status.RawState, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.Contains(trimmed, `"PID"`) {
				_, rest, ok := strings.Cut(trimmed, "=")
				if ok {
					rest = strings.Trim(strings.TrimSpace(rest), ";")
					if pid, perr := strconv.Atoi(rest); perr == nil && pid > 0 {
						status.PID = pid
						status.Running = true
					}
				}
			}
		}
		return status, nil
	default:
		return ServiceStatus{}, fmt.Errorf("%w: %q", ErrUnsupportedPlatform, m.platform)
	}
}

func systemdArgs(userScope bool, rest ...string) []string {
	if userScope {
		args := make([]string, 0, len(rest)+1)
		args = append(args, "--user")
		return append(args, rest...)
	}
	return rest
}
