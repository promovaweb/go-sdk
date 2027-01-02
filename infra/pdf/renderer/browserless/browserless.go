package browserless

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/pdf"
)

// DefaultTimeout is the default HTTP request timeout when Config.Timeout is zero.
const DefaultTimeout = 60 * time.Second

const maxErrorBodyBytes = 4096

// Config configures the Browserless REST API renderer.
type Config struct {
	// Endpoint is the base URL of the Browserless instance
	// (e.g. "http://localhost:3000" or "https://chrome.browserless.io").
	Endpoint string

	// Token is the optional Browserless API token sent via the ?token= query parameter.
	// It is automatically redacted from all returned errors.
	Token string

	// HTTPClient is an optional custom HTTP client. When nil, a default client
	// configured with Timeout is created.
	HTTPClient *http.Client

	// Timeout is the maximum duration for each render request.
	// Defaults to DefaultTimeout (60s) when zero or negative.
	Timeout time.Duration
}

// APIError represents a non-2xx response returned by the Browserless API.
// Any occurrence of the configured API token is automatically redacted from
// Endpoint, Body, and Error().
type APIError struct {
	StatusCode int
	Endpoint   string
	Body       string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Body != "" {
		return fmt.Sprintf("browserless: HTTP %d on %s: %s", e.StatusCode, e.Endpoint, e.Body)
	}
	return fmt.Sprintf("browserless: HTTP %d on %s", e.StatusCode, e.Endpoint)
}

// Unwrap allows errors.Is(err, pdf.ErrRenderFailed) to match APIError.
func (e *APIError) Unwrap() error {
	return pdf.ErrRenderFailed
}

// Renderer implements pdf.Renderer over the Browserless REST API.
// It is safe for concurrent use by multiple goroutines.
type Renderer struct {
	endpoint string
	token    string
	client   *http.Client
	timeout  time.Duration
}

var _ pdf.Renderer = (*Renderer)(nil)

// New creates a new Browserless Renderer from the provided Config.
func New(cfg Config) (*Renderer, error) {
	rawEndpoint := strings.TrimSpace(cfg.Endpoint)
	if rawEndpoint == "" {
		return nil, fmt.Errorf("%w: browserless endpoint is required", pdf.ErrInvalidOption)
	}

	parsed, err := url.Parse(rawEndpoint)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("%w: invalid browserless endpoint %q", pdf.ErrInvalidOption, rawEndpoint)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("%w: unsupported browserless endpoint scheme %q (expected http or https)", pdf.ErrInvalidOption, parsed.Scheme)
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}

	return &Renderer{
		endpoint: strings.TrimRight(rawEndpoint, "/"),
		token:    cfg.Token,
		client:   client,
		timeout:  timeout,
	}, nil
}

type styleTag struct {
	Content string `json:"content"`
}

type gotoOptions struct {
	WaitUntil string `json:"waitUntil,omitempty"`
}

type pdfMargin struct {
	Top    string `json:"top,omitempty"`
	Right  string `json:"right,omitempty"`
	Bottom string `json:"bottom,omitempty"`
	Left   string `json:"left,omitempty"`
}

type pdfRequestOptions struct {
	Format              string     `json:"format,omitempty"`
	Landscape           bool       `json:"landscape,omitempty"`
	PrintBackground     bool       `json:"printBackground"`
	Scale               float64    `json:"scale,omitempty"`
	Margin              *pdfMargin `json:"margin,omitempty"`
	HeaderTemplate      string     `json:"headerTemplate,omitempty"`
	FooterTemplate      string     `json:"footerTemplate,omitempty"`
	DisplayHeaderFooter bool       `json:"displayHeaderFooter,omitempty"`
	PageRanges          string     `json:"pageRanges,omitempty"`
	PreferCSSPageSize   bool       `json:"preferCSSPageSize,omitempty"`
}

type pdfRequest struct {
	HTML        string            `json:"html,omitempty"`
	URL         string            `json:"url,omitempty"`
	AddStyleTag []styleTag        `json:"addStyleTag,omitempty"`
	GotoOptions *gotoOptions      `json:"gotoOptions,omitempty"`
	Options     pdfRequestOptions `json:"options"`
}

type viewportOptions struct {
	Width             int     `json:"width,omitempty"`
	Height            int     `json:"height,omitempty"`
	DeviceScaleFactor float64 `json:"deviceScaleFactor,omitempty"`
}

type screenshotRequestOptions struct {
	FullPage       bool   `json:"fullPage,omitempty"`
	Type           string `json:"type,omitempty"`
	Quality        int    `json:"quality,omitempty"`
	OmitBackground bool   `json:"omitBackground,omitempty"`
}

type screenshotRequest struct {
	HTML        string                   `json:"html,omitempty"`
	URL         string                   `json:"url,omitempty"`
	AddStyleTag []styleTag               `json:"addStyleTag,omitempty"`
	GotoOptions *gotoOptions             `json:"gotoOptions,omitempty"`
	Viewport    *viewportOptions         `json:"viewport,omitempty"`
	Options     screenshotRequestOptions `json:"options"`
}

type contentRequest struct {
	URL         string       `json:"url"`
	GotoOptions *gotoOptions `json:"gotoOptions,omitempty"`
}

// RenderPDF converts HTMLInput into PDF bytes using POST {Endpoint}/pdf.
func (r *Renderer) RenderPDF(ctx context.Context, input pdf.HTMLInput, opts pdf.PDFOptions) ([]byte, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	payload := pdfRequest{
		HTML: input.HTML,
		URL:  input.URL,
		Options: pdfRequestOptions{
			Format:              opts.Format,
			Landscape:           opts.Landscape,
			PrintBackground:     opts.PrintBackground,
			Scale:               opts.Scale,
			HeaderTemplate:      opts.HeaderHTML,
			FooterTemplate:      opts.FooterHTML,
			DisplayHeaderFooter: opts.DisplayHeaderFooter,
			PageRanges:          opts.PageRanges,
			PreferCSSPageSize:   opts.PreferCSSPageSize,
		},
	}

	if strings.TrimSpace(input.CSS) != "" {
		payload.AddStyleTag = []styleTag{{Content: input.CSS}}
	}
	if strings.TrimSpace(input.WaitUntil) != "" {
		payload.GotoOptions = &gotoOptions{WaitUntil: input.WaitUntil}
	}
	if opts.Margins.Top != "" || opts.Margins.Right != "" || opts.Margins.Bottom != "" || opts.Margins.Left != "" {
		payload.Options.Margin = &pdfMargin{
			Top:    opts.Margins.Top,
			Right:  opts.Margins.Right,
			Bottom: opts.Margins.Bottom,
			Left:   opts.Margins.Left,
		}
	}

	return r.postJSON(ctx, "/pdf", "application/pdf", payload)
}

// RenderScreenshot captures a screenshot of HTMLInput using POST {Endpoint}/screenshot.
func (r *Renderer) RenderScreenshot(ctx context.Context, input pdf.HTMLInput, opts pdf.ScreenshotOptions) ([]byte, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	payload := screenshotRequest{
		HTML: input.HTML,
		URL:  input.URL,
		Options: screenshotRequestOptions{
			FullPage:       opts.FullPage,
			Type:           opts.Type,
			Quality:        opts.Quality,
			OmitBackground: opts.OmitBackground,
		},
	}

	if strings.TrimSpace(input.CSS) != "" {
		payload.AddStyleTag = []styleTag{{Content: input.CSS}}
	}
	if strings.TrimSpace(input.WaitUntil) != "" {
		payload.GotoOptions = &gotoOptions{WaitUntil: input.WaitUntil}
	}
	if opts.Width > 0 || opts.Height > 0 || opts.DeviceScaleFactor > 0 {
		payload.Viewport = &viewportOptions{
			Width:             opts.Width,
			Height:            opts.Height,
			DeviceScaleFactor: opts.DeviceScaleFactor,
		}
	}

	return r.postJSON(ctx, "/screenshot", "image/*", payload)
}

// FetchContent retrieves the fully rendered HTML of a target URL (including SPAs)
// using POST {Endpoint}/content.
func (r *Renderer) FetchContent(ctx context.Context, targetURL, waitUntil string) (string, error) {
	trimmedURL := strings.TrimSpace(targetURL)
	if trimmedURL == "" {
		return "", fmt.Errorf("%w: target URL is required", pdf.ErrInvalidOption)
	}

	payload := contentRequest{
		URL: trimmedURL,
	}
	if strings.TrimSpace(waitUntil) != "" {
		payload.GotoOptions = &gotoOptions{WaitUntil: waitUntil}
	}

	body, err := r.postJSON(ctx, "/content", "text/html", payload)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (r *Renderer) postJSON(ctx context.Context, path, accept string, payload any) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && r.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, r.timeout)
		defer cancel()
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: marshal request: %v", pdf.ErrRenderFailed, err)
	}

	safeEndpoint := r.endpoint + path
	reqURL := safeEndpoint
	if r.token != "" {
		reqURL = safeEndpoint + "?token=" + url.QueryEscape(r.token)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("%w: create request for %s: %s", pdf.ErrRenderFailed, safeEndpoint, redactToken(err.Error(), r.token))
	}
	req.Header.Set("Content-Type", "application/json")
	if accept != "" {
		req.Header.Set("Accept", accept)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: request %s failed: %s", pdf.ErrRenderFailed, safeEndpoint, redactToken(err.Error(), r.token))
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			Endpoint:   redactToken(safeEndpoint, r.token),
			Body:       redactToken(strings.TrimSpace(string(errBody)), r.token),
		}
	}

	out, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: read response from %s: %s", pdf.ErrRenderFailed, safeEndpoint, redactToken(err.Error(), r.token))
	}
	return out, nil
}

func redactToken(s, token string) string {
	if token == "" || s == "" {
		return s
	}
	redacted := strings.ReplaceAll(s, token, "[REDACTED]")
	if escaped := url.QueryEscape(token); escaped != token {
		redacted = strings.ReplaceAll(redacted, escaped, "[REDACTED]")
	}
	return redacted
}
