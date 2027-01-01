package vault

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Paths resolves filesystem locations for an application's settings,
// encrypted credentials vault, and master key.
type Paths struct {
	appName   string
	envPrefix string
	baseDir   string
	useXDG    bool
}

// PathOption configures Paths created by NewPaths.
type PathOption func(*Paths)

// WithEnvPrefix overrides the environment variable prefix (default: uppercased appName).
func WithEnvPrefix(prefix string) PathOption {
	return func(p *Paths) {
		if clean := normalizeEnvPrefix(prefix); clean != "" {
			p.envPrefix = clean
		}
	}
}

// WithBaseDir explicitly pins the base directory, taking precedence over
// environment variables and default home/XDG resolution.
func WithBaseDir(dir string) PathOption {
	return func(p *Paths) {
		p.baseDir = strings.TrimSpace(dir)
	}
}

// WithXDG enables XDG Base Directory resolution ($XDG_CONFIG_HOME/<appName> or
// ~/.config/<appName>) when neither WithBaseDir nor <PREFIX>_HOME is set.
func WithXDG(enabled bool) PathOption {
	return func(p *Paths) {
		p.useXDG = enabled
	}
}

// NewPaths creates a Paths resolver for appName.
// appName must be non-empty and contain only [a-zA-Z0-9._-] without path traversal.
func NewPaths(appName string, opts ...PathOption) (*Paths, error) {
	clean := strings.TrimSpace(appName)
	if !isValidAppName(clean) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidAppName, appName)
	}
	p := &Paths{
		appName:   clean,
		envPrefix: normalizeEnvPrefix(clean),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(p)
		}
	}
	return p, nil
}

// AppName returns the application name.
func (p *Paths) AppName() string {
	return p.appName
}

// EnvPrefix returns the environment variable prefix.
func (p *Paths) EnvPrefix() string {
	return p.envPrefix
}

// HomeEnvVar returns the environment variable name that overrides the base directory.
func (p *Paths) HomeEnvVar() string {
	return p.envPrefix + "_HOME"
}

// MasterKeyEnvVar returns the environment variable name that supplies a 64-char hex master key.
func (p *Paths) MasterKeyEnvVar() string {
	return p.envPrefix + "_MASTER_KEY"
}

// BaseDir resolves the configuration root directory with the following precedence:
//  1. explicit WithBaseDir override;
//  2. $<PREFIX>_HOME environment variable;
//  3. XDG config directory ($XDG_CONFIG_HOME/<app> or ~/.config/<app>) when WithXDG(true);
//  4. ~/.<app>.
func (p *Paths) BaseDir() string {
	if p.baseDir != "" {
		return p.baseDir
	}
	if override := strings.TrimSpace(os.Getenv(p.HomeEnvVar())); override != "" {
		return override
	}
	if p.useXDG {
		if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
			return filepath.Join(xdg, p.appName)
		}
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		return filepath.Join(home, ".config", p.appName)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, "."+p.appName)
}

// SettingsPath returns the path to settings.toml.
func (p *Paths) SettingsPath() string {
	return filepath.Join(p.BaseDir(), "settings.toml")
}

// LegacySettingsPath returns the path to a legacy settings.json file.
func (p *Paths) LegacySettingsPath() string {
	return filepath.Join(p.BaseDir(), "settings.json")
}

// CredentialsPath returns the path to credentials.json.
func (p *Paths) CredentialsPath() string {
	return filepath.Join(p.BaseDir(), "credentials.json")
}

// MasterKeyPath returns the path to master.key.
func (p *Paths) MasterKeyPath() string {
	return filepath.Join(p.BaseDir(), "master.key")
}

// EnsureBaseDir creates the base directory with mode 0700 if it does not exist.
func (p *Paths) EnsureBaseDir() (string, error) {
	base := p.BaseDir()
	if err := os.MkdirAll(base, 0o700); err != nil {
		return "", fmt.Errorf("vault: create base dir %s: %w", base, err)
	}
	if err := os.Chmod(base, 0o700); err != nil {
		return "", fmt.Errorf("vault: chmod base dir %s: %w", base, err)
	}
	return base, nil
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isValidAppName(name string) bool {
	if name == "" || len(name) > 64 || name == "." || name == ".." || strings.Contains(name, "..") {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '_' || c == '-'
		if !ok {
			return false
		}
	}
	return true
}

func normalizeEnvPrefix(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z':
			b.WriteByte(c - ('a' - 'A'))
		case (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9'):
			b.WriteByte(c)
		default:
			b.WriteByte('_')
		}
	}
	return strings.Trim(b.String(), "_")
}
