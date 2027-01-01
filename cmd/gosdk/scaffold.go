package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var scaffoldNamePattern = regexp.MustCompile(`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`)

func runScaffold(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("scaffold", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	root := fs.String("root", ".", "repository root directory")

	pos, err := parseInterspersed(fs, args, nil)
	if err != nil {
		return fmt.Errorf("scaffold: %w", err)
	}
	if len(pos) < 2 {
		return fmt.Errorf("scaffold: usage: gosdk scaffold <connector|module> <name> [--root <dir>]")
	}
	if len(pos) > 2 {
		return fmt.Errorf("scaffold: unexpected argument %q", pos[2])
	}

	kind := pos[0]
	name := pos[1]

	var subdir string
	switch kind {
	case "connector":
		subdir = "connectors"
	case "module":
		subdir = "modules"
	default:
		return fmt.Errorf("scaffold: unknown target %q (expected connector or module)", kind)
	}

	if !scaffoldNamePattern.MatchString(name) {
		return fmt.Errorf("scaffold: invalid name %q (use lowercase ASCII letters, digits, and single hyphens)", name)
	}

	targetDir := filepath.Join(*root, subdir, name)
	if _, err := os.Stat(targetDir); err == nil {
		return fmt.Errorf("scaffold: target directory already exists: %s", targetDir)
	}

	pkgName := strings.ReplaceAll(name, "-", "")
	fileBase := strings.ReplaceAll(name, "-", "_")
	modulePath := fmt.Sprintf("github.com/promovaweb/go-sdk/%s/%s", subdir, name)

	files := buildScaffoldFiles(kind, name, pkgName, fileBase, modulePath)

	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return fmt.Errorf("scaffold: create directory %s: %w", targetDir, err)
	}

	for _, f := range files {
		fullPath := filepath.Join(targetDir, f.name)
		if err := os.WriteFile(fullPath, []byte(f.content), 0o644); err != nil {
			return fmt.Errorf("scaffold: write %s: %w", fullPath, err)
		}
		fmt.Fprintf(stdout, "created %s\n", filepath.ToSlash(filepath.Join(subdir, name, f.name)))
	}

	return nil
}

type scaffoldFile struct {
	name    string
	content string
}

func buildScaffoldFiles(kind, name, pkgName, fileBase, modulePath string) []scaffoldFile {
	goMod := fmt.Sprintf("module %s\n\ngo 1.27\n", modulePath)

	if kind == "connector" {
		docGo := fmt.Sprintf(`// Package %s provides a pure Go standard library client for the %s API.
package %s
`, pkgName, name, pkgName)

		mainGo := fmt.Sprintf(`package %s

import (
	"errors"
	"net/http"
	"strings"
)

// DefaultBaseURL is the default API base URL for %s.
const DefaultBaseURL = "https://api.%s.example.com"

// ErrInvalidBaseURL is returned when an empty or invalid base URL is configured.
var ErrInvalidBaseURL = errors.New("%s: base URL must not be empty")

// Client communicates with the %s HTTP API using only the Go standard library.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// Option configures a [Client].
type Option func(*Client) error

// WithBaseURL overrides the default API base URL.
func WithBaseURL(rawURL string) Option {
	return func(c *Client) error {
		trimmed := strings.TrimRight(strings.TrimSpace(rawURL), "/")
		if trimmed == "" {
			return ErrInvalidBaseURL
		}
		c.baseURL = trimmed
		return nil
	}
}

// WithHTTPClient sets a custom [http.Client] for outbound requests.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) error {
		if hc != nil {
			c.httpClient = hc
		}
		return nil
	}
}

// NewClient creates a new [Client] configured with the given options.
func NewClient(opts ...Option) (*Client, error) {
	c := &Client{
		baseURL:    DefaultBaseURL,
		httpClient: http.DefaultClient,
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// BaseURL returns the configured API base URL.
func (c *Client) BaseURL() string {
	return c.baseURL
}
`, pkgName, name, name, pkgName, name)

		testGo := fmt.Sprintf(`package %s

import (
	"errors"
	"testing"
)

func TestNewClientDefaults(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient() error = %%v", err)
	}
	if client.BaseURL() != DefaultBaseURL {
		t.Fatalf("BaseURL() = %%q, want %%q", client.BaseURL(), DefaultBaseURL)
	}
}

func TestNewClientWithBaseURL(t *testing.T) {
	client, err := NewClient(WithBaseURL("https://sandbox.example.com/"))
	if err != nil {
		t.Fatalf("NewClient() error = %%v", err)
	}
	if client.BaseURL() != "https://sandbox.example.com" {
		t.Fatalf("BaseURL() = %%q, want %%q", client.BaseURL(), "https://sandbox.example.com")
	}

	_, err = NewClient(WithBaseURL("   "))
	if !errors.Is(err, ErrInvalidBaseURL) {
		t.Fatalf("NewClient(empty) error = %%v, want ErrInvalidBaseURL", err)
	}
}
`, pkgName)

		readmeMd := fmt.Sprintf("# %s\n\nPure Go standard library connector for the %s API (`%s`).\n", name, name, modulePath)

		return []scaffoldFile{
			{name: "go.mod", content: goMod},
			{name: "README.md", content: readmeMd},
			{name: "doc.go", content: docGo},
			{name: fileBase + ".go", content: mainGo},
			{name: fileBase + "_test.go", content: testGo},
		}
	}

	// Domain module scaffold.
	docGo := fmt.Sprintf(`// Package %s implements the %s domain module using only the Go standard library.
package %s
`, pkgName, name, pkgName)

	mainGo := fmt.Sprintf(`package %s

import (
	"errors"
	"strings"
)

// ErrEmptyName is returned when a service is configured with an empty name.
var ErrEmptyName = errors.New("%s: name must not be empty")

// Service exposes the %s domain operations.
type Service struct {
	name string
}

// Option configures a [Service].
type Option func(*Service) error

// WithName overrides the default service name.
func WithName(name string) Option {
	return func(s *Service) error {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			return ErrEmptyName
		}
		s.name = trimmed
		return nil
	}
}

// New constructs a [Service] with the provided options.
func New(opts ...Option) (*Service, error) {
	s := &Service{
		name: %q,
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(s); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Name returns the configured service name.
func (s *Service) Name() string {
	return s.name
}
`, pkgName, pkgName, name, name)

	testGo := fmt.Sprintf(`package %s

import (
	"errors"
	"testing"
)

func TestNewDefaults(t *testing.T) {
	svc, err := New()
	if err != nil {
		t.Fatalf("New() error = %%v", err)
	}
	if svc.Name() != %q {
		t.Fatalf("Name() = %%q, want %%q", svc.Name(), %q)
	}
}

func TestNewWithName(t *testing.T) {
	svc, err := New(WithName("custom"))
	if err != nil {
		t.Fatalf("New() error = %%v", err)
	}
	if svc.Name() != "custom" {
		t.Fatalf("Name() = %%q, want %%q", svc.Name(), "custom")
	}

	_, err = New(WithName("   "))
	if !errors.Is(err, ErrEmptyName) {
		t.Fatalf("New(empty) error = %%v, want ErrEmptyName", err)
	}
}
`, pkgName, name, name)

	readmeMd := fmt.Sprintf("# %s\n\nDomain module `%s` implemented with only the Go standard library.\n", name, modulePath)

	return []scaffoldFile{
		{name: "go.mod", content: goMod},
		{name: "README.md", content: readmeMd},
		{name: "doc.go", content: docGo},
		{name: fileBase + ".go", content: mainGo},
		{name: fileBase + "_test.go", content: testGo},
	}
}
