package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	defaultSchema      = "public"
	defaultHTTPTimeout = 30 * time.Second
	maxErrorBodyBytes  = 1 << 20 // 1 MiB
)

// APIConfig configura o cliente HTTP para a Supabase Data API (PostgREST).
type APIConfig struct {
	// ProjectURL é a URL base do projeto (ex.: "https://xyz.supabase.co").
	// Opcional quando ProjectRef é informado.
	ProjectURL string
	// ProjectRef é o identificador do projeto Supabase, convertido em "https://<ref>.supabase.co"
	// quando ProjectURL está vazio.
	ProjectRef string
	// APIKey é a chave anon ou service_role do projeto (obrigatória).
	APIKey string
	// BearerToken é o token JWT opcional para autenticação por usuário (RLS).
	// Quando vazio, utiliza APIKey como Bearer token.
	BearerToken string
	// Schema define o schema Postgres alvo nos headers Accept-Profile e Content-Profile (padrão: "public").
	Schema string
	// HTTPClient permite injetar um *http.Client customizado.
	HTTPClient *http.Client
}

// Option customiza o Client durante a criação via NewClient.
type Option func(*Client)

// WithHTTPClient define o *http.Client usado pelo Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithSchema define o schema Postgres enviado em Accept-Profile e Content-Profile.
func WithSchema(schema string) Option {
	return func(c *Client) {
		if s := strings.TrimSpace(schema); s != "" {
			c.schema = s
		}
	}
}

// WithBearerToken define o Bearer token inicial (por exemplo JWT de usuário para RLS).
func WithBearerToken(token string) Option {
	return func(c *Client) {
		if t := strings.TrimSpace(token); t != "" {
			c.bearerToken = t
		}
	}
}

// WithTimeout ajusta o timeout do *http.Client do Client.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		if d > 0 {
			copied := *c.httpClient
			copied.Timeout = d
			c.httpClient = &copied
		}
	}
}

// Client acessa a Supabase Data API (PostgREST) usando apenas net/http da biblioteca padrão.
// É seguro para uso concorrente por múltiplas goroutines.
type Client struct {
	baseURL     string
	apiKey      string
	bearerToken string
	schema      string
	httpClient  *http.Client
}

// NewClient cria e valida um novo cliente para a Supabase Data API (PostgREST).
func NewClient(cfg APIConfig, opts ...Option) (*Client, error) {
	rawURL := strings.TrimSpace(cfg.ProjectURL)
	if rawURL == "" {
		if ref := strings.TrimSpace(cfg.ProjectRef); ref != "" {
			rawURL = fmt.Sprintf("https://%s.supabase.co", ref)
		} else {
			return nil, ErrMissingProjectURL
		}
	}

	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("%w: %q", ErrInvalidProjectURL, rawURL)
	}

	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		return nil, ErrMissingAPIKey
	}

	bearer := strings.TrimSpace(cfg.BearerToken)
	if bearer == "" {
		bearer = apiKey
	}

	schema := strings.TrimSpace(cfg.Schema)
	if schema == "" {
		schema = defaultSchema
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultHTTPTimeout}
	}

	c := &Client{
		baseURL:     strings.TrimRight(rawURL, "/"),
		apiKey:      apiKey,
		bearerToken: bearer,
		schema:      schema,
		httpClient:  httpClient,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	return c, nil
}

// WithUserJWT retorna uma cópia leve do Client autenticada com o JWT do usuário final,
// preservando APIKey, schema e HTTPClient para respeitar políticas de Row Level Security (RLS).
// Se token estiver vazio, a cópia utiliza APIKey como Bearer token.
func (c *Client) WithUserJWT(token string) *Client {
	cp := *c
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		cp.bearerToken = c.apiKey
	} else {
		cp.bearerToken = trimmed
	}
	return &cp
}

// From inicia um QueryBuilder para consultas SELECT na tabela informada.
func (c *Client) From(table string) *QueryBuilder {
	return &QueryBuilder{
		client: c,
		table:  strings.TrimSpace(table),
	}
}

// Insert insere um registro ou lote de registros na tabela informada com Prefer: return=representation.
func (c *Client) Insert(ctx context.Context, table string, body any, out any) error {
	tbl := strings.TrimSpace(table)
	if tbl == "" {
		return ErrMissingTable
	}

	endpoint := fmt.Sprintf("%s/rest/v1/%s", c.baseURL, url.PathEscape(tbl))
	headers := map[string]string{
		"Prefer": "return=representation",
	}
	return c.doJSON(ctx, http.MethodPost, endpoint, body, headers, true, out)
}

// Update atualiza registros que correspondem aos filtros informados (fail-closed: exige ao menos 1 filtro).
// Cada valor em filters sem prefixo de operador PostgREST (como "eq.", "gt.", "in.") recebe "eq." automaticamente.
func (c *Client) Update(ctx context.Context, table string, filters map[string]string, body any, out any) error {
	tbl := strings.TrimSpace(table)
	if tbl == "" {
		return ErrMissingTable
	}
	q, err := encodeFilters(filters)
	if err != nil {
		return err
	}

	endpoint := fmt.Sprintf("%s/rest/v1/%s?%s", c.baseURL, url.PathEscape(tbl), q)
	prefer := "return=minimal"
	if out != nil {
		prefer = "return=representation"
	}
	headers := map[string]string{
		"Prefer": prefer,
	}
	return c.doJSON(ctx, http.MethodPatch, endpoint, body, headers, true, out)
}

// Delete remove registros que correspondem aos filtros informados (fail-closed: exige ao menos 1 filtro).
// Cada valor em filters sem prefixo de operador PostgREST recebe "eq." automaticamente.
func (c *Client) Delete(ctx context.Context, table string, filters map[string]string) error {
	tbl := strings.TrimSpace(table)
	if tbl == "" {
		return ErrMissingTable
	}
	q, err := encodeFilters(filters)
	if err != nil {
		return err
	}

	endpoint := fmt.Sprintf("%s/rest/v1/%s?%s", c.baseURL, url.PathEscape(tbl), q)
	return c.doJSON(ctx, http.MethodDelete, endpoint, nil, nil, true, nil)
}

// RPC invoca uma função Postgres exposta via PostgREST em POST /rest/v1/rpc/<fn>.
func (c *Client) RPC(ctx context.Context, fn string, params any, out any) error {
	fnName := strings.TrimSpace(fn)
	if fnName == "" {
		return ErrMissingFunction
	}
	if params == nil {
		params = map[string]any{}
	}

	endpoint := fmt.Sprintf("%s/rest/v1/rpc/%s", c.baseURL, url.PathEscape(fnName))
	return c.doJSON(ctx, http.MethodPost, endpoint, params, nil, true, out)
}

func (c *Client) doJSON(
	ctx context.Context,
	method string,
	endpoint string,
	body any,
	extraHeaders map[string]string,
	isWrite bool,
	out any,
) error {
	if ctx == nil {
		ctx = context.Background()
	}

	var reqBody io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("supabase: marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, reqBody)
	if err != nil {
		return fmt.Errorf("supabase: build request: %s", redactSecrets(err.Error(), c.apiKey, c.bearerToken))
	}

	req.Header.Set("apikey", c.apiKey)
	req.Header.Set("Authorization", "Bearer "+c.bearerToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Profile", c.schema)
	if isWrite {
		req.Header.Set("Content-Profile", c.schema)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("supabase: request failed: %s", redactSecrets(err.Error(), c.apiKey, c.bearerToken))
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return c.parseAPIError(resp)
	}

	if out == nil || resp.StatusCode == http.StatusNoContent {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("supabase: read response body: %s", redactSecrets(err.Error(), c.apiKey, c.bearerToken))
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("supabase: decode response body: %w", err)
	}
	return nil
}

type postgrestErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details"`
	Hint    string `json:"hint"`
}

func (c *Client) parseAPIError(resp *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	bodyStr := strings.TrimSpace(string(raw))

	apiErr := &APIError{
		StatusCode: resp.StatusCode,
		Body:       redactSecrets(bodyStr, c.apiKey, c.bearerToken),
	}

	var parsed postgrestErrorPayload
	if len(raw) > 0 && json.Unmarshal(raw, &parsed) == nil {
		apiErr.Code = redactSecrets(parsed.Code, c.apiKey, c.bearerToken)
		apiErr.Message = redactSecrets(parsed.Message, c.apiKey, c.bearerToken)
		apiErr.Details = redactSecrets(parsed.Details, c.apiKey, c.bearerToken)
		apiErr.Hint = redactSecrets(parsed.Hint, c.apiKey, c.bearerToken)
	}

	return apiErr
}

var postgrestFilterPrefixes = []string{
	"eq.", "neq.", "gt.", "gte.", "lt.", "lte.",
	"like.", "ilike.", "is.", "in.", "cs.", "cd.",
	"sl.", "sr.", "nxl.", "nxr.", "adj.", "ov.",
	"fts.", "plfts.", "phfts.", "wfts.", "not.",
}

func normalizeFilterValue(val string) string {
	for _, prefix := range postgrestFilterPrefixes {
		if strings.HasPrefix(val, prefix) {
			return val
		}
	}
	return "eq." + val
}

func encodeFilters(filters map[string]string) (string, error) {
	if len(filters) == 0 {
		return "", ErrMissingFilters
	}

	cleaned := make(map[string]string, len(filters))
	keys := make([]string, 0, len(filters))
	for k, v := range filters {
		trimmed := strings.TrimSpace(k)
		if trimmed != "" {
			if _, exists := cleaned[trimmed]; !exists {
				keys = append(keys, trimmed)
			}
			cleaned[trimmed] = v
		}
	}
	if len(keys) == 0 {
		return "", ErrMissingFilters
	}
	sort.Strings(keys)

	values := url.Values{}
	for _, k := range keys {
		values.Set(k, normalizeFilterValue(cleaned[k]))
	}
	return values.Encode(), nil
}
