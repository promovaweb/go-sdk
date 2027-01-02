// Binary identity metadata used by help, OpenCLI, version and skill rendering.
package cli

import (
	"regexp"
	"strings"
	"sync"
)

// Link is an external link associated with the binary.
type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Manifest holds the static identity of the executable.
type Manifest struct {
	Stack       string
	Bin         string
	Title       string
	Version     string
	Description string
	Author      string
	Site        string
	Repository  string
	License     string
	StarterKit  string
	Links       []Link
	EnvPrefix   string
}

var (
	manifestMu sync.RWMutex
	manifest   = normalizeManifest(Manifest{})
	nonAlnumRe = regexp.MustCompile(`[^a-zA-Z0-9]`)
)

func normalizeManifest(m Manifest) Manifest {
	m.Bin = strings.TrimSpace(m.Bin)
	if m.Bin == "" {
		m.Bin = "cli"
	}
	m.Title = strings.TrimSpace(m.Title)
	if m.Title == "" {
		m.Title = m.Bin
	}
	m.License = strings.TrimSpace(m.License)
	if m.License == "" {
		m.License = "UNLICENSED"
	}
	m.Stack = strings.TrimSpace(m.Stack)
	if m.Stack == "" {
		m.Stack = "go"
	}
	m.Version = strings.TrimSpace(m.Version)
	m.Description = strings.TrimSpace(m.Description)
	m.Author = strings.TrimSpace(m.Author)
	m.Site = strings.TrimSpace(m.Site)
	m.Repository = strings.TrimSpace(m.Repository)
	m.StarterKit = strings.TrimSpace(m.StarterKit)
	if strings.TrimSpace(m.EnvPrefix) == "" {
		m.EnvPrefix = strings.ToUpper(nonAlnumRe.ReplaceAllString(m.Bin, "_"))
	}
	if len(m.Links) > 0 {
		links := make([]Link, 0, len(m.Links))
		for _, l := range m.Links {
			label, url := strings.TrimSpace(l.Label), strings.TrimSpace(l.URL)
			if label == "" || !strings.HasPrefix(url, "https://") {
				continue
			}
			links = append(links, Link{Label: label, URL: url})
		}
		m.Links = links
	}
	return m
}

// SetManifest sets the default binary manifest used when no per-run manifest is supplied.
func SetManifest(m Manifest) {
	manifestMu.Lock()
	manifest = normalizeManifest(m)
	manifestMu.Unlock()
}

// GetManifest returns the currently configured binary manifest.
func GetManifest() Manifest {
	manifestMu.RLock()
	m := manifest
	manifestMu.RUnlock()
	return m
}

func resolveManifest(override *Manifest, root *Command) Manifest {
	if override != nil {
		m := *override
		if strings.TrimSpace(m.Bin) == "" && root != nil && root.Name != "" {
			m.Bin = root.Name
		}
		return normalizeManifest(m)
	}
	return GetManifest()
}
