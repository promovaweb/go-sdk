package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/pdf"
)

const (
	// DefaultBaseURL é a URL base padrão da API REST da Cloudflare.
	DefaultBaseURL = "https://api.cloudflare.com/client/v4"
	// DefaultTimeout é o tempo limite padrão para requisições de renderização.
	DefaultTimeout = 60 * time.Second
)

// Erros sentinela de configuração do driver Cloudflare Browser Rendering.
var (
	ErrMissingAccountID = errors.New("cloudflare: account id is required")
	ErrMissingAPIToken  = errors.New("cloudflare: api token is required")
)

// Config define as configurações do cliente Cloudflare Browser Rendering.
type Config struct {
	AccountID  string
	APIToken   string
	BaseURL    string
	HTTPClient *http.Client
	Timeout    time.Duration
}

// APIError representa um erro retornado pela API da Cloudflare com redação
// automática de credenciais sensíveis.
type APIError struct {
	StatusCode int
	Message    string
	Code       int
}

// Error implementa a interface error.
func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Code != 0 {
		return fmt.Sprintf("cloudflare: http %d (code %d): %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("cloudflare: http %d: %s", e.StatusCode, e.Message)
}

// Unwrap permite a verificação com errors.Is(err, pdf.ErrRenderFailed).
func (e *APIError) Unwrap() error {
	return pdf.ErrRenderFailed
}

// Renderer implementa pdf.Renderer usando a Cloudflare Browser Rendering REST API.
type Renderer struct {
	accountID  string
	apiToken   string
	baseURL    string
	httpClient *http.Client
}

var _ pdf.Renderer = (*Renderer)(nil)

// New cria uma nova instância de Renderer validando AccountID e APIToken.
func New(cfg Config) (*Renderer, error) {
	accountID := strings.TrimSpace(cfg.AccountID)
	if accountID == "" {
		return nil, ErrMissingAccountID
	}

	apiToken := strings.TrimSpace(cfg.APIToken)
	if apiToken == "" {
		return nil, ErrMissingAPIToken
	}

	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}

	return &Renderer{
		accountID:  accountID,
		apiToken:   apiToken,
		baseURL:    baseURL,
		httpClient: client,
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
	Bottom string `json:"bottom,omitempty"`
	Left   string `json:"left,omitempty"`
	Right  string `json:"right,omitempty"`
}

type pdfOptionsPayload struct {
	Format              string     `json:"format,omitempty"`
	Landscape           bool       `json:"landscape,omitempty"`
	PrintBackground     bool       `json:"printBackground,omitempty"`
	Scale               float64    `json:"scale,omitempty"`
	Margin              *pdfMargin `json:"margin,omitempty"`
	HeaderTemplate      string     `json:"headerTemplate,omitempty"`
	FooterTemplate      string     `json:"footerTemplate,omitempty"`
	DisplayHeaderFooter bool       `json:"displayHeaderFooter,omitempty"`
	PageRanges          string     `json:"pageRanges,omitempty"`
	PreferCSSPageSize   bool       `json:"preferCSSPageSize,omitempty"`
}

type pdfRequest struct {
	HTML        string             `json:"html,omitempty"`
	URL         string             `json:"url,omitempty"`
	AddStyleTag []styleTag         `json:"addStyleTag,omitempty"`
	GotoOptions *gotoOptions       `json:"gotoOptions,omitempty"`
	PDFOptions  *pdfOptionsPayload `json:"pdfOptions,omitempty"`
}

type viewportPayload struct {
	Width             int     `json:"width,omitempty"`
	Height            int     `json:"height,omitempty"`
	DeviceScaleFactor float64 `json:"deviceScaleFactor,omitempty"`
}

type screenshotOptionsPayload struct {
	FullPage       bool   `json:"fullPage,omitempty"`
	Type           string `json:"type,omitempty"`
	Quality        int    `json:"quality,omitempty"`
	OmitBackground bool   `json:"omitBackground,omitempty"`
}

type screenshotRequest struct {
	HTML              string                    `json:"html,omitempty"`
	URL               string                    `json:"url,omitempty"`
	AddStyleTag       []styleTag                `json:"addStyleTag,omitempty"`
	GotoOptions       *gotoOptions              `json:"gotoOptions,omitempty"`
	Viewport          *viewportPayload          `json:"viewport,omitempty"`
	ScreenshotOptions *screenshotOptionsPayload `json:"screenshotOptions,omitempty"`
}

type cloudflareErrorEnvelope struct {
	Success bool `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
}

// RenderPDF renderiza HTML ou URL em PDF via Cloudflare Browser Rendering.
func (r *Renderer) RenderPDF(ctx context.Context, input pdf.HTMLInput, opts pdf.PDFOptions) ([]byte, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	reqBody := pdfRequest{
		HTML: input.HTML,
		URL:  input.URL,
	}
	if input.CSS != "" {
		reqBody.AddStyleTag = []styleTag{{Content: input.CSS}}
	}
	if strings.TrimSpace(input.WaitUntil) != "" {
		reqBody.GotoOptions = &gotoOptions{WaitUntil: strings.TrimSpace(input.WaitUntil)}
	}

	pdfOpts := &pdfOptionsPayload{
		Format:              opts.Format,
		Landscape:           opts.Landscape,
		PrintBackground:     opts.PrintBackground,
		Scale:               opts.Scale,
		HeaderTemplate:      opts.HeaderHTML,
		FooterTemplate:      opts.FooterHTML,
		DisplayHeaderFooter: opts.DisplayHeaderFooter,
		PageRanges:          opts.PageRanges,
		PreferCSSPageSize:   opts.PreferCSSPageSize,
	}
	if opts.Margins.Top != "" || opts.Margins.Bottom != "" || opts.Margins.Left != "" || opts.Margins.Right != "" {
		pdfOpts.Margin = &pdfMargin{
			Top:    opts.Margins.Top,
			Bottom: opts.Margins.Bottom,
			Left:   opts.Margins.Left,
			Right:  opts.Margins.Right,
		}
	}
	reqBody.PDFOptions = pdfOpts

	endpoint := fmt.Sprintf("%s/accounts/%s/browser-rendering/pdf", r.baseURL, url.PathEscape(r.accountID))
	return r.doPost(ctx, endpoint, reqBody)
}

// RenderScreenshot renderiza HTML ou URL em imagem via Cloudflare Browser Rendering.
func (r *Renderer) RenderScreenshot(ctx context.Context, input pdf.HTMLInput, opts pdf.ScreenshotOptions) ([]byte, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	reqBody := screenshotRequest{
		HTML: input.HTML,
		URL:  input.URL,
	}
	if input.CSS != "" {
		reqBody.AddStyleTag = []styleTag{{Content: input.CSS}}
	}
	if strings.TrimSpace(input.WaitUntil) != "" {
		reqBody.GotoOptions = &gotoOptions{WaitUntil: strings.TrimSpace(input.WaitUntil)}
	}
	if opts.Width > 0 || opts.Height > 0 || opts.DeviceScaleFactor > 0 {
		reqBody.Viewport = &viewportPayload{
			Width:             opts.Width,
			Height:            opts.Height,
			DeviceScaleFactor: opts.DeviceScaleFactor,
		}
	}
	reqBody.ScreenshotOptions = &screenshotOptionsPayload{
		FullPage:       opts.FullPage,
		Type:           opts.Type,
		Quality:        opts.Quality,
		OmitBackground: opts.OmitBackground,
	}

	endpoint := fmt.Sprintf("%s/accounts/%s/browser-rendering/screenshot", r.baseURL, url.PathEscape(r.accountID))
	return r.doPost(ctx, endpoint, reqBody)
}

func (r *Renderer) doPost(ctx context.Context, endpoint string, payload any) ([]byte, error) {
	rawPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("cloudflare: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(rawPayload))
	if err != nil {
		return nil, fmt.Errorf("cloudflare: build request: %s", r.redact(err.Error()))
	}
	req.Header.Set("Authorization", "Bearer "+r.apiToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cloudflare: request failed: %s", r.redact(err.Error()))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cloudflare: read response: %s", r.redact(err.Error()))
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return body, nil
	}

	return nil, r.parseAPIError(resp.StatusCode, body)
}

func (r *Renderer) parseAPIError(statusCode int, body []byte) *APIError {
	apiErr := &APIError{
		StatusCode: statusCode,
		Message:    http.StatusText(statusCode),
	}

	var env cloudflareErrorEnvelope
	if err := json.Unmarshal(body, &env); err == nil && len(env.Errors) > 0 {
		apiErr.Code = env.Errors[0].Code
		if msg := strings.TrimSpace(env.Errors[0].Message); msg != "" {
			apiErr.Message = msg
		}
	} else if trimmed := strings.TrimSpace(string(body)); trimmed != "" {
		apiErr.Message = trimmed
	}

	apiErr.Message = r.redact(apiErr.Message)
	return apiErr
}

func (r *Renderer) redact(s string) string {
	if r.apiToken == "" || s == "" {
		return s
	}
	return strings.ReplaceAll(s, r.apiToken, "[REDACTED]")
}
