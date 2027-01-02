package stripe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	// DefaultBaseURL é a URL base padrão da Stripe REST API.
	DefaultBaseURL = "https://api.stripe.com"

	// DefaultTimeout é o timeout padrão do cliente HTTP.
	DefaultTimeout = 30 * time.Second
)

var (
	// ErrMissingAPIKey indica que Config.APIKey não foi informada.
	ErrMissingAPIKey = errors.New("stripe: APIKey is required")

	// ErrInvalidBaseURL indica que Config.BaseURL não é uma URL válida.
	ErrInvalidBaseURL = errors.New("stripe: invalid BaseURL")

	// ErrMissingID indica que um identificador obrigatório de recurso está vazio.
	ErrMissingID = errors.New("stripe: resource id is required")
)

var stripeSecretKeyPattern = regexp.MustCompile(`\b(?:sk|rk)_(?:live|test)_[A-Za-z0-9_]+\b`)

type idempotencyKeyCtxKey struct{}

// WithIdempotencyKey retorna um novo contexto que instrui o Client a enviar
// o cabeçalho HTTP Idempotency-Key na requisição.
func WithIdempotencyKey(ctx context.Context, key string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, idempotencyKeyCtxKey{}, strings.TrimSpace(key))
}

func idempotencyKeyFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	key, _ := ctx.Value(idempotencyKeyCtxKey{}).(string)
	return key
}

// Config define a configuração de inicialização do Client.
type Config struct {
	// APIKey é a chave secreta do Stripe (obrigatória).
	APIKey string

	// BaseURL sobrescreve a URL base da API (padrão: https://api.stripe.com).
	BaseURL string

	// APIVersion define opcionalmente o cabeçalho Stripe-Version.
	APIVersion string

	// HTTPClient permite injetar um *http.Client customizado.
	HTTPClient *http.Client

	// Timeout define o tempo limite das requisições quando HTTPClient é nil (padrão: 30s).
	Timeout time.Duration
}

// APIError representa um erro retornado pela API REST do Stripe.
type APIError struct {
	StatusCode int
	Type       string
	Code       string
	Param      string
	Message    string
	RequestID  string
}

// Error implementa a interface error com redação automática de chaves de API.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	msg := redactSecrets(e.Message, "")
	typ := redactSecrets(e.Type, "")
	code := redactSecrets(e.Code, "")
	param := redactSecrets(e.Param, "")

	var b strings.Builder
	fmt.Fprintf(&b, "stripe: api error (status=%d", e.StatusCode)
	if typ != "" {
		fmt.Fprintf(&b, ", type=%s", typ)
	}
	if code != "" {
		fmt.Fprintf(&b, ", code=%s", code)
	}
	if param != "" {
		fmt.Fprintf(&b, ", param=%s", param)
	}
	if e.RequestID != "" {
		fmt.Fprintf(&b, ", request_id=%s", e.RequestID)
	}
	b.WriteString(")")
	if msg != "" {
		b.WriteString(": ")
		b.WriteString(msg)
	}
	return b.String()
}

func redactSecrets(s, apiKey string) string {
	if s == "" {
		return ""
	}
	if apiKey != "" {
		s = strings.ReplaceAll(s, apiKey, "[REDACTED]")
	}
	return stripeSecretKeyPattern.ReplaceAllString(s, "[REDACTED]")
}

// Client é o cliente HTTP para a Stripe REST API v1.
// É seguro para uso concorrente por múltiplas goroutines.
type Client struct {
	apiKey     string
	baseURL    string
	apiVersion string
	httpClient *http.Client
}

// New cria um novo Client validando a configuração informada.
func New(cfg Config) (*Client, error) {
	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		return nil, ErrMissingAPIKey
	}

	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("%w: %q", ErrInvalidBaseURL, baseURL)
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		timeout := cfg.Timeout
		if timeout <= 0 {
			timeout = DefaultTimeout
		}
		httpClient = &http.Client{Timeout: timeout}
	}

	return &Client{
		apiKey:     apiKey,
		baseURL:    baseURL,
		apiVersion: strings.TrimSpace(cfg.APIVersion),
		httpClient: httpClient,
	}, nil
}

type apiErrorEnvelope struct {
	Error struct {
		Type    string `json:"type"`
		Code    string `json:"code"`
		Param   string `json:"param"`
		Message string `json:"message"`
	} `json:"error"`
}

func (c *Client) do(ctx context.Context, method, path string, form url.Values, out any) error {
	if ctx == nil {
		ctx = context.Background()
	}

	endpoint := c.baseURL + path
	var body io.Reader

	if method == http.MethodPost {
		encoded := ""
		if form != nil {
			encoded = form.Encode()
		}
		body = strings.NewReader(encoded)
	} else if len(form) > 0 {
		endpoint += "?" + form.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return fmt.Errorf("stripe: create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if c.apiVersion != "" {
		req.Header.Set("Stripe-Version", c.apiVersion)
	}
	if key := idempotencyKeyFromContext(ctx); key != "" {
		req.Header.Set("Idempotency-Key", key)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("stripe: execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("stripe: read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{
			StatusCode: resp.StatusCode,
			RequestID:  resp.Header.Get("Request-Id"),
		}
		var env apiErrorEnvelope
		if len(respBody) > 0 && json.Unmarshal(respBody, &env) == nil && (env.Error.Message != "" || env.Error.Type != "" || env.Error.Code != "") {
			apiErr.Type = redactSecrets(env.Error.Type, c.apiKey)
			apiErr.Code = redactSecrets(env.Error.Code, c.apiKey)
			apiErr.Param = redactSecrets(env.Error.Param, c.apiKey)
			apiErr.Message = redactSecrets(env.Error.Message, c.apiKey)
		} else {
			apiErr.Message = redactSecrets(strings.TrimSpace(string(respBody)), c.apiKey)
		}
		return apiErr
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("stripe: decode response: %w", err)
		}
	}

	return nil
}

func addMetadata(form url.Values, metadata map[string]string) {
	for k, v := range metadata {
		form.Set("metadata["+k+"]", v)
	}
}
