package chromium

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/infra/pdf"
)

// Engine identifies the headless browser CLI engine used for rendering.
type Engine string

const (
	// EngineChromium uses Chromium or Google Chrome directly in headless mode.
	EngineChromium Engine = "chromium"

	// EnginePlaywright uses the Playwright CLI (playwright or npx playwright).
	EnginePlaywright Engine = "playwright"

	// EnginePuppeteer uses the Puppeteer CLI or Node.js with Puppeteer.
	EnginePuppeteer Engine = "puppeteer"
)

// DefaultTimeout is applied when Config.Timeout is zero or negative.
const DefaultTimeout = 60 * time.Second

// CommandRunner abstracts binary discovery and process execution so the renderer
// can be tested 100% offline without spawning real browsers.
type CommandRunner interface {
	LookPath(file string) (string, error)
	Run(ctx context.Context, binary string, args []string) (stdout []byte, stderr []byte, err error)
}

// ExecRunner executes binaries directly via os/exec without invoking a shell (no sh -c).
type ExecRunner struct{}

// LookPath resolves a binary name using exec.LookPath.
func (ExecRunner) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

// Run executes binary with args directly via exec.CommandContext.
func (ExecRunner) Run(ctx context.Context, binary string, args []string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

// FakeCall records a single Run invocation made against FakeRunner.
type FakeCall struct {
	Binary string
	Args   []string
}

// FakeRunner is a thread-safe CommandRunner for deterministic offline tests.
type FakeRunner struct {
	mu      sync.Mutex
	paths   map[string]string
	runFunc func(ctx context.Context, binary string, args []string) ([]byte, []byte, error)
	calls   []FakeCall
}

// NewFakeRunner creates a FakeRunner with an initialized path registry.
func NewFakeRunner() *FakeRunner {
	return &FakeRunner{
		paths: make(map[string]string),
	}
}

// SetPath registers a binary name as available at resolvedPath.
func (f *FakeRunner) SetPath(name, resolvedPath string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.paths == nil {
		f.paths = make(map[string]string)
	}
	f.paths[name] = resolvedPath
}

// SetRunFunc configures the handler invoked on Run.
func (f *FakeRunner) SetRunFunc(fn func(ctx context.Context, binary string, args []string) ([]byte, []byte, error)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.runFunc = fn
}

// LookPath returns the registered path for file or an exec.ErrNotFound error.
func (f *FakeRunner) LookPath(file string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if p, ok := f.paths[file]; ok && p != "" {
		return p, nil
	}
	return "", &exec.Error{Name: file, Err: exec.ErrNotFound}
}

// Run records the invocation and delegates to the configured RunFunc.
func (f *FakeRunner) Run(ctx context.Context, binary string, args []string) ([]byte, []byte, error) {
	argsCopy := append([]string(nil), args...)
	f.mu.Lock()
	f.calls = append(f.calls, FakeCall{
		Binary: binary,
		Args:   argsCopy,
	})
	fn := f.runFunc
	f.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if fn != nil {
		return fn(ctx, binary, argsCopy)
	}
	return nil, nil, nil
}

// Calls returns a snapshot copy of all recorded Run calls.
func (f *FakeRunner) Calls() []FakeCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]FakeCall, len(f.calls))
	for i, c := range f.calls {
		out[i] = FakeCall{
			Binary: c.Binary,
			Args:   append([]string(nil), c.Args...),
		}
	}
	return out
}

// Reset clears all recorded calls.
func (f *FakeRunner) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = nil
}

// DependencyStatus describes the availability of a rendering engine binary on the host.
type DependencyStatus struct {
	Engine       Engine
	Binary       string
	Found        bool
	ResolvedPath string
	InstallHints map[string]string
}

var engineCandidates = map[Engine][]string{
	EngineChromium:   {"chromium", "chromium-browser", "google-chrome", "google-chrome-stable"},
	EnginePlaywright: {"playwright", "npx"},
	EnginePuppeteer:  {"puppeteer", "node"},
}

var engineInstallHints = map[Engine]map[string]string{
	EngineChromium: {
		"apt":  "sudo apt-get update && sudo apt-get install -y chromium",
		"apk":  "apk add --no-cache chromium",
		"brew": "brew install --cask chromium",
		"npx":  "npx @puppeteer/browsers install chrome@stable",
	},
	EnginePlaywright: {
		"apt":  "sudo apt-get install -y nodejs npm && npx playwright install --with-deps chromium",
		"apk":  "apk add --no-cache nodejs npm chromium && npm i -g playwright",
		"brew": "brew install node && npx playwright install chromium",
		"npx":  "npx playwright install --with-deps chromium",
	},
	EnginePuppeteer: {
		"apt":  "sudo apt-get install -y nodejs npm && npm i -g puppeteer",
		"apk":  "apk add --no-cache nodejs npm chromium && npm i -g puppeteer-core",
		"brew": "brew install node && npm i -g puppeteer",
		"npx":  "npx puppeteer browsers install chrome",
	},
}

// CheckDependencies inspects the availability of Chromium, Playwright, and
// Puppeteer binaries using runner (defaults to ExecRunner when nil) and returns
// installation hints for apt, apk, brew, and npx.
func CheckDependencies(runner CommandRunner) []DependencyStatus {
	if runner == nil {
		runner = ExecRunner{}
	}
	engines := []Engine{EngineChromium, EnginePlaywright, EnginePuppeteer}
	statuses := make([]DependencyStatus, 0, len(engines))
	for _, eng := range engines {
		candidates := engineCandidates[eng]
		status := DependencyStatus{
			Engine:       eng,
			Binary:       candidates[0],
			InstallHints: cloneHints(engineInstallHints[eng]),
		}
		for _, candidate := range candidates {
			if p, err := runner.LookPath(candidate); err == nil && p != "" {
				status.Binary = candidate
				status.Found = true
				status.ResolvedPath = p
				break
			}
		}
		statuses = append(statuses, status)
	}
	return statuses
}

func cloneHints(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// Config configures a local Chromium, Playwright, or Puppeteer Renderer.
type Config struct {
	Engine    Engine
	Binary    string
	NoSandbox bool
	Timeout   time.Duration
	Runner    CommandRunner
	ExtraArgs []string
}

// Renderer implements pdf.Renderer using local headless browser binaries.
type Renderer struct {
	engine    Engine
	binary    string
	noSandbox bool
	timeout   time.Duration
	runner    CommandRunner
	extraArgs []string
}

var _ pdf.Renderer = (*Renderer)(nil)

// New creates a Renderer after validating Config and resolving the target binary.
func New(cfg Config) (*Renderer, error) {
	engine := cfg.Engine
	if engine == "" {
		engine = EngineChromium
	}
	switch engine {
	case EngineChromium, EnginePlaywright, EnginePuppeteer:
	default:
		return nil, fmt.Errorf("%w: unsupported engine %q", pdf.ErrInvalidOption, engine)
	}

	runner := cfg.Runner
	if runner == nil {
		runner = ExecRunner{}
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	resolvedBinary, err := resolveBinary(runner, engine, strings.TrimSpace(cfg.Binary))
	if err != nil {
		return nil, err
	}

	return &Renderer{
		engine:    engine,
		binary:    resolvedBinary,
		noSandbox: cfg.NoSandbox,
		timeout:   timeout,
		runner:    runner,
		extraArgs: append([]string(nil), cfg.ExtraArgs...),
	}, nil
}

func resolveBinary(runner CommandRunner, engine Engine, explicit string) (string, error) {
	if explicit != "" {
		p, err := runner.LookPath(explicit)
		if err != nil {
			return "", fmt.Errorf("%w: binary %q for engine %q not found: %v", pdf.ErrRenderFailed, explicit, engine, err)
		}
		return p, nil
	}

	candidates := engineCandidates[engine]
	for _, candidate := range candidates {
		if p, err := runner.LookPath(candidate); err == nil && p != "" {
			return p, nil
		}
	}
	return "", fmt.Errorf("%w: no binary found for engine %q (tried: %s); run CheckDependencies for install hints",
		pdf.ErrRenderFailed, engine, strings.Join(candidates, ", "))
}

// Binary returns the resolved binary path used by this Renderer.
func (r *Renderer) Binary() string {
	return r.binary
}

// Engine returns the configured Engine.
func (r *Renderer) Engine() Engine {
	return r.engine
}

// RenderPDF renders input to PDF bytes using the configured headless engine.
// When input.HTML is provided, it is written to a temporary directory that is
// always cleaned up before returning.
func (r *Renderer) RenderPDF(ctx context.Context, input pdf.HTMLInput, opts pdf.PDFOptions) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", pdf.ErrRenderFailed, err)
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	tmpDir, err := os.MkdirTemp("", "go-sdk-chromium-pdf-*")
	if err != nil {
		return nil, fmt.Errorf("%w: create temp dir: %v", pdf.ErrRenderFailed, err)
	}
	defer os.RemoveAll(tmpDir)

	target, err := prepareTarget(tmpDir, input)
	if err != nil {
		return nil, err
	}

	outPath := filepath.Join(tmpDir, "output.pdf")
	args := r.buildPDFArgs(target, outPath, opts)

	runCtx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	if _, stderr, err := r.runner.Run(runCtx, r.binary, args); err != nil {
		return nil, formatRunError(r.engine, err, stderr)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		return nil, fmt.Errorf("%w: read generated pdf: %v", pdf.ErrRenderFailed, err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: generated pdf is empty", pdf.ErrRenderFailed)
	}
	return data, nil
}

// RenderScreenshot captures a screenshot of input using the configured headless engine.
func (r *Renderer) RenderScreenshot(ctx context.Context, input pdf.HTMLInput, opts pdf.ScreenshotOptions) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", pdf.ErrRenderFailed, err)
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	tmpDir, err := os.MkdirTemp("", "go-sdk-chromium-shot-*")
	if err != nil {
		return nil, fmt.Errorf("%w: create temp dir: %v", pdf.ErrRenderFailed, err)
	}
	defer os.RemoveAll(tmpDir)

	target, err := prepareTarget(tmpDir, input)
	if err != nil {
		return nil, err
	}

	ext := opts.Type
	if ext == "" {
		ext = pdf.ScreenshotPNG
	}
	outPath := filepath.Join(tmpDir, "output."+ext)
	args := r.buildScreenshotArgs(target, outPath, opts)

	runCtx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	if _, stderr, err := r.runner.Run(runCtx, r.binary, args); err != nil {
		return nil, formatRunError(r.engine, err, stderr)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		return nil, fmt.Errorf("%w: read generated screenshot: %v", pdf.ErrRenderFailed, err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: generated screenshot is empty", pdf.ErrRenderFailed)
	}
	return data, nil
}

func prepareTarget(tmpDir string, input pdf.HTMLInput) (string, error) {
	if strings.TrimSpace(input.HTML) != "" {
		htmlContent := input.HTML
		if strings.TrimSpace(input.CSS) != "" {
			styleTag := "<style>" + input.CSS + "</style>"
			if idx := strings.Index(strings.ToLower(htmlContent), "</head>"); idx >= 0 {
				htmlContent = htmlContent[:idx] + styleTag + htmlContent[idx:]
			} else {
				htmlContent = styleTag + "\n" + htmlContent
			}
		}
		htmlPath := filepath.Join(tmpDir, "input.html")
		if err := os.WriteFile(htmlPath, []byte(htmlContent), 0o600); err != nil {
			return "", fmt.Errorf("%w: write temp html: %v", pdf.ErrRenderFailed, err)
		}
		return "file://" + htmlPath, nil
	}
	return strings.TrimSpace(input.URL), nil
}

func (r *Renderer) buildPDFArgs(target, outPath string, opts pdf.PDFOptions) []string {
	switch r.engine {
	case EnginePlaywright:
		var args []string
		if filepath.Base(r.binary) == "npx" {
			args = append(args, "playwright")
		}
		args = append(args, "pdf")
		if opts.Format != "" {
			args = append(args, "--paper-format="+opts.Format)
		}
		args = append(args, r.extraArgs...)
		args = append(args, target, outPath)
		return args

	case EnginePuppeteer:
		if filepath.Base(r.binary) == "node" {
			args := []string{"-e", puppeteerPDFScript, target, outPath}
			args = append(args, r.extraArgs...)
			return args
		}
		args := []string{"pdf", "--output=" + outPath}
		if opts.Format != "" {
			args = append(args, "--format="+opts.Format)
		}
		if opts.Landscape {
			args = append(args, "--landscape")
		}
		if r.noSandbox {
			args = append(args, "--no-sandbox")
		}
		args = append(args, r.extraArgs...)
		args = append(args, target)
		return args

	default: // EngineChromium
		args := []string{"--headless", "--disable-gpu"}
		if r.noSandbox {
			args = append(args, "--no-sandbox", "--disable-setuid-sandbox")
		}
		if !opts.DisplayHeaderFooter {
			args = append(args, "--no-pdf-header-footer")
		}
		args = append(args, "--print-to-pdf="+outPath)
		args = append(args, r.extraArgs...)
		args = append(args, target)
		return args
	}
}

func (r *Renderer) buildScreenshotArgs(target, outPath string, opts pdf.ScreenshotOptions) []string {
	switch r.engine {
	case EnginePlaywright:
		var args []string
		if filepath.Base(r.binary) == "npx" {
			args = append(args, "playwright")
		}
		args = append(args, "screenshot")
		if opts.FullPage {
			args = append(args, "--full-page")
		}
		if opts.Width > 0 && opts.Height > 0 {
			args = append(args, fmt.Sprintf("--viewport-size=%d,%d", opts.Width, opts.Height))
		}
		args = append(args, r.extraArgs...)
		args = append(args, target, outPath)
		return args

	case EnginePuppeteer:
		if filepath.Base(r.binary) == "node" {
			args := []string{
				"-e", puppeteerScreenshotScript,
				target, outPath,
				fmt.Sprintf("%d", opts.Width),
				fmt.Sprintf("%d", opts.Height),
			}
			args = append(args, r.extraArgs...)
			return args
		}
		args := []string{"screenshot", "--output=" + outPath}
		if opts.Width > 0 && opts.Height > 0 {
			args = append(args, fmt.Sprintf("--window-size=%d,%d", opts.Width, opts.Height))
		}
		if r.noSandbox {
			args = append(args, "--no-sandbox")
		}
		args = append(args, r.extraArgs...)
		args = append(args, target)
		return args

	default: // EngineChromium
		args := []string{"--headless", "--disable-gpu"}
		if r.noSandbox {
			args = append(args, "--no-sandbox", "--disable-setuid-sandbox")
		}
		if opts.Width > 0 && opts.Height > 0 {
			args = append(args, fmt.Sprintf("--window-size=%d,%d", opts.Width, opts.Height))
		}
		if opts.DeviceScaleFactor > 0 {
			args = append(args, fmt.Sprintf("--force-device-scale-factor=%.2f", opts.DeviceScaleFactor))
		}
		args = append(args, "--screenshot="+outPath)
		args = append(args, r.extraArgs...)
		args = append(args, target)
		return args
	}
}

func formatRunError(engine Engine, err error, stderr []byte) error {
	msg := strings.TrimSpace(string(stderr))
	if msg != "" {
		return fmt.Errorf("%w: %s execution failed: %v (stderr: %s)", pdf.ErrRenderFailed, engine, err, msg)
	}
	return fmt.Errorf("%w: %s execution failed: %v", pdf.ErrRenderFailed, engine, err)
}

const puppeteerPDFScript = `const puppeteer = require('puppeteer');
(async () => {
  const [target, outPath] = process.argv.slice(1);
  const browser = await puppeteer.launch({ headless: true });
  try {
    const page = await browser.newPage();
    await page.goto(target, { waitUntil: 'networkidle0' });
    await page.pdf({ path: outPath, printBackground: true });
  } finally {
    await browser.close();
  }
})();`

const puppeteerScreenshotScript = `const puppeteer = require('puppeteer');
(async () => {
  const [target, outPath, w, h] = process.argv.slice(1);
  const browser = await puppeteer.launch({ headless: true });
  try {
    const page = await browser.newPage();
    const width = parseInt(w, 10) || 1280;
    const height = parseInt(h, 10) || 720;
    await page.setViewport({ width, height });
    await page.goto(target, { waitUntil: 'networkidle0' });
    await page.screenshot({ path: outPath });
  } finally {
    await browser.close();
  }
})();`
