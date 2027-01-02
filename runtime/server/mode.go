package server

import (
	"errors"
	"fmt"
	"strings"
)

// Mode selects which HTTP surfaces a Server exposes.
type Mode string

const (
	// ModeAPI enables the REST API surface (/api/v1/*).
	ModeAPI Mode = "api"
	// ModeWeb enables the embedded SPA surface (WebFS).
	ModeWeb Mode = "web"
	// ModeMCP enables the MCP HTTP transport and OAuth 2.1 surface (/mcp, /.well-known/*, /oauth/*).
	ModeMCP Mode = "mcp"
	// ModeAll enables all HTTP surfaces (api, web, and mcp).
	ModeAll Mode = "all"
)

// Option customizes a Config passed to New.
type Option func(*Config)

// WithModes configures which HTTP surfaces the Server exposes.
// When no modes are provided, New defaults to ModeAll.
func WithModes(modes ...Mode) Option {
	return func(cfg *Config) {
		cfg.Modes = append([]Mode(nil), modes...)
	}
}

// ParseModes parses a comma-separated list of server modes (for example,
// "api,mcp", "web", or "all"). Empty or unknown modes return an error.
func ParseModes(raw string) ([]Mode, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("server: modes cannot be empty")
	}

	parts := strings.Split(trimmed, ",")
	seen := make(map[Mode]bool, len(parts))
	out := make([]Mode, 0, len(parts))
	hasAll := false

	for _, part := range parts {
		m := Mode(strings.ToLower(strings.TrimSpace(part)))
		if m == "" {
			return nil, fmt.Errorf("server: empty mode in %q", raw)
		}
		if !isValidMode(m) {
			return nil, fmt.Errorf("server: unknown mode %q", m)
		}
		if m == ModeAll {
			hasAll = true
			continue
		}
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}

	if hasAll {
		return []Mode{ModeAll}, nil
	}
	return out, nil
}

func isValidMode(m Mode) bool {
	switch m {
	case ModeAPI, ModeWeb, ModeMCP, ModeAll:
		return true
	default:
		return false
	}
}

func resolveModes(modes []Mode) (map[Mode]bool, []Mode, error) {
	if len(modes) == 0 {
		return map[Mode]bool{
			ModeAPI: true,
			ModeWeb: true,
			ModeMCP: true,
		}, []Mode{ModeAPI, ModeWeb, ModeMCP}, nil
	}

	enabled := make(map[Mode]bool, 3)
	for _, raw := range modes {
		m := Mode(strings.ToLower(strings.TrimSpace(string(raw))))
		if !isValidMode(m) {
			return nil, nil, fmt.Errorf("server: unknown mode %q", raw)
		}
		if m == ModeAll {
			enabled[ModeAPI] = true
			enabled[ModeWeb] = true
			enabled[ModeMCP] = true
		} else {
			enabled[m] = true
		}
	}

	ordered := make([]Mode, 0, 3)
	for _, candidate := range []Mode{ModeAPI, ModeWeb, ModeMCP} {
		if enabled[candidate] {
			ordered = append(ordered, candidate)
		}
	}
	return enabled, ordered, nil
}
