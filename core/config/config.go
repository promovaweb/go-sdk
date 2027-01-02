// Package config provides layered configuration management with deterministic
// precedence (defaults -> .env -> environment variables -> per-tenant DB overrides),
// schema validation, typed readers, and secret redaction.
package config

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// RedactedValue is the placeholder used in Snapshot for keys marked as Secret.
const RedactedValue = "[REDACTED]"

var (
	// ErrMissingRequired indicates one or more required schema keys have no value.
	ErrMissingRequired = errors.New("config: missing required key")
	// ErrKeyNotFound indicates a requested key is not present in any layer.
	ErrKeyNotFound = errors.New("config: key not found")
	// ErrInvalidKey indicates a key name is empty or invalid.
	ErrInvalidKey = errors.New("config: invalid key")
	// ErrInvalidValue indicates a value could not be parsed into the requested type.
	ErrInvalidValue = errors.New("config: invalid value")
	// ErrInvalidDotEnv indicates a syntax error while parsing a .env stream.
	ErrInvalidDotEnv = errors.New("config: invalid dotenv syntax")
)

// KeySpec declares metadata and constraints for a configuration key.
type KeySpec struct {
	Key         string
	Default     string
	Required    bool
	Secret      bool
	Description string
}

// Option configures a Loader or Config instance.
type Option func(*Loader)

// Loader builds a Config from layered sources.
type Loader struct {
	specs          []KeySpec
	dotEnvReaders  []io.Reader
	dotEnvFiles    []dotEnvFileSpec
	envMap         map[string]string
	useCustomEnv   bool
	store          Store
}

type dotEnvFileSpec struct {
	path     string
	optional bool
}

// NewLoader creates a Loader configured with opts.
func NewLoader(opts ...Option) *Loader {
	l := &Loader{}
	for _, opt := range opts {
		if opt != nil {
			opt(l)
		}
	}
	return l
}

// WithSchema registers one or more KeySpec definitions.
func WithSchema(specs ...KeySpec) Option {
	return func(l *Loader) {
		l.specs = append(l.specs, specs...)
	}
}

// WithDotEnv adds an io.Reader containing .env formatted entries.
func WithDotEnv(r io.Reader) Option {
	return func(l *Loader) {
		if r != nil {
			l.dotEnvReaders = append(l.dotEnvReaders, r)
		}
	}
}

// WithDotEnvFile loads .env entries from a file path. If the file does not exist,
// Load returns an error.
func WithDotEnvFile(path string) Option {
	return func(l *Loader) {
		if path != "" {
			l.dotEnvFiles = append(l.dotEnvFiles, dotEnvFileSpec{path: path, optional: false})
		}
	}
}

// WithOptionalDotEnvFile loads .env entries from a file path, ignoring os.ErrNotExist.
func WithOptionalDotEnvFile(path string) Option {
	return func(l *Loader) {
		if path != "" {
			l.dotEnvFiles = append(l.dotEnvFiles, dotEnvFileSpec{path: path, optional: true})
		}
	}
}

// WithEnvMap injects an explicit environment variable map instead of reading os.Environ().
// Useful for 100% isolated offline tests.
func WithEnvMap(env map[string]string) Option {
	return func(l *Loader) {
		l.useCustomEnv = true
		if env == nil {
			l.envMap = map[string]string{}
			return
		}
		l.envMap = maps.Clone(env)
	}
}

// WithStore configures the dynamic per-tenant override Store.
func WithStore(store Store) Option {
	return func(l *Loader) {
		l.store = store
	}
}

// Config resolves configuration values across all layers in deterministic order:
//
//  1. Schema defaults (lowest priority)
//  2. .env files / readers
//  3. Environment variables (os.Environ or WithEnvMap)
//  4. Per-tenant overrides from Store (highest priority, when tenant is in ctx)
type Config struct {
	schema map[string]KeySpec
	dotEnv map[string]string
	env    map[string]string
	store  Store
}

// New constructs and loads a Config using the provided options.
func New(opts ...Option) (*Config, error) {
	return NewLoader(opts...).Load()
}

// Load parses all static layers (schema, .env, environment) and returns a ready Config.
func (l *Loader) Load() (*Config, error) {
	schema := make(map[string]KeySpec, len(l.specs))
	for _, spec := range l.specs {
		if strings.TrimSpace(spec.Key) == "" {
			return nil, ErrInvalidKey
		}
		schema[spec.Key] = spec
	}

	dotEnv := make(map[string]string)
	for _, f := range l.dotEnvFiles {
		file, err := os.Open(f.path)
		if err != nil {
			if f.optional && errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("config: opening dotenv file %q: %w", f.path, err)
		}
		parsed, parseErr := ParseDotEnv(file)
		_ = file.Close()
		if parseErr != nil {
			return nil, parseErr
		}
		maps.Copy(dotEnv, parsed)
	}

	for _, r := range l.dotEnvReaders {
		parsed, err := ParseDotEnv(r)
		if err != nil {
			return nil, err
		}
		maps.Copy(dotEnv, parsed)
	}

	var env map[string]string
	if l.useCustomEnv {
		env = maps.Clone(l.envMap)
	} else {
		env = parseOSEnviron()
	}

	return &Config{
		schema: schema,
		dotEnv: dotEnv,
		env:    env,
		store:  l.store,
	}, nil
}

func parseOSEnviron() map[string]string {
	entries := os.Environ()
	out := make(map[string]string, len(entries))
	for _, entry := range entries {
		if k, v, ok := strings.Cut(entry, "="); ok {
			out[k] = v
		}
	}
	return out
}

// Validate verifies that every KeySpec marked as Required resolves to a non-empty value.
// Returns an error wrapping ErrMissingRequired if any required key is missing.
func (c *Config) Validate(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	var missing []string
	for key, spec := range c.schema {
		if !spec.Required {
			continue
		}
		val, ok, err := c.Lookup(ctx, key)
		if err != nil {
			return err
		}
		if !ok || val == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return fmt.Errorf("%w: %s", ErrMissingRequired, strings.Join(missing, ", "))
	}
	return nil
}

// Lookup resolves key across all layers in descending priority order:
// tenant Store -> environment -> .env -> schema default.
func (c *Config) Lookup(ctx context.Context, key string) (string, bool, error) {
	if strings.TrimSpace(key) == "" {
		return "", false, ErrInvalidKey
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return "", false, err
	}

	// 4. Per-tenant override in Store (highest priority)
	if c.store != nil {
		if tenantID, ok := tenant.FromContext(ctx); ok {
			val, found, err := c.store.Get(ctx, tenantID, key)
			if err != nil {
				return "", false, err
			}
			if found {
				return val, true, nil
			}
		}
	}

	// 3. Environment variables
	if val, ok := c.env[key]; ok {
		return val, true, nil
	}

	// 2. .env
	if val, ok := c.dotEnv[key]; ok {
		return val, true, nil
	}

	// 1. Schema default (lowest priority)
	if spec, ok := c.schema[key]; ok && spec.Default != "" {
		return spec.Default, true, nil
	}

	return "", false, nil
}

// String returns the resolved string value for key, or ErrKeyNotFound if absent.
func (c *Config) String(ctx context.Context, key string) (string, error) {
	val, ok, err := c.Lookup(ctx, key)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrKeyNotFound, key)
	}
	return val, nil
}

// Int returns the resolved value for key parsed as an integer.
func (c *Config) Int(ctx context.Context, key string) (int, error) {
	raw, err := c.String(ctx, key)
	if err != nil {
		return 0, err
	}
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("%w: key %q: %v", ErrInvalidValue, key, err)
	}
	return v, nil
}

// Bool returns the resolved value for key parsed as a boolean.
func (c *Config) Bool(ctx context.Context, key string) (bool, error) {
	raw, err := c.String(ctx, key)
	if err != nil {
		return false, err
	}
	v, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return false, fmt.Errorf("%w: key %q: %v", ErrInvalidValue, key, err)
	}
	return v, nil
}

// Duration returns the resolved value for key parsed as a time.Duration.
func (c *Config) Duration(ctx context.Context, key string) (time.Duration, error) {
	raw, err := c.String(ctx, key)
	if err != nil {
		return 0, err
	}
	v, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("%w: key %q: %v", ErrInvalidValue, key, err)
	}
	return v, nil
}

// Slice returns the resolved value for key split by commas, trimming whitespace
// and omitting empty items.
func (c *Config) Slice(ctx context.Context, key string) ([]string, error) {
	raw, err := c.String(ctx, key)
	if err != nil {
		return nil, err
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out, nil
}

// Snapshot returns a map of all effective key-value pairs resolved for ctx.
// Any key declared with Secret: true in the schema is automatically replaced
// with RedactedValue ("[REDACTED]").
func (c *Config) Snapshot(ctx context.Context) (map[string]string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	out := make(map[string]string)

	// 1. Defaults
	for k, spec := range c.schema {
		if spec.Default != "" {
			out[k] = spec.Default
		}
	}

	// 2. .env
	maps.Copy(out, c.dotEnv)

	// 3. Environment
	maps.Copy(out, c.env)

	// 4. Per-tenant overrides
	if c.store != nil {
		if tenantID, ok := tenant.FromContext(ctx); ok {
			overrides, err := c.store.List(ctx, tenantID)
			if err != nil {
				return nil, err
			}
			maps.Copy(out, overrides)
		}
	}

	// Redact secrets
	for k, spec := range c.schema {
		if spec.Secret {
			if _, exists := out[k]; exists {
				out[k] = RedactedValue
			}
		}
	}

	return out, nil
}
