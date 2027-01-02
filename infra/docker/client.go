package docker

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultHTTPTimeout = 30 * time.Second

// Client communicates with a Docker Engine and Docker Swarm REST API endpoint.
// A Client is safe for concurrent use by multiple goroutines.
type Client struct {
	baseURL    string
	apiVersion string
	socketPath string
	httpClient *http.Client
	userAgent  string
	tlsConfig  *tls.Config
}

// Option configures a Client during construction.
type Option func(*Client)

// WithAPIVersion sets the Docker Engine API version prefix (for example "v1.45").
// Passing an empty string disables the version prefix in request paths.
func WithAPIVersion(version string) Option {
	return func(c *Client) {
		v := strings.TrimSpace(version)
		v = strings.Trim(v, "/")
		if v != "" && !strings.HasPrefix(v, "v") {
			v = "v" + v
		}
		c.apiVersion = v
	}
}

// WithUnversionedAPI disables the /v1.XX URL path prefix when talking to proxies
// or mock servers that expose unprefixed endpoints.
func WithUnversionedAPI() Option {
	return func(c *Client) {
		c.apiVersion = ""
	}
}

// WithHTTPClient overrides the underlying *http.Client used for API requests.
// For Unix socket clients created via NewUnixClient, if client.Transport is nil,
// a Unix domain socket transport is automatically attached to a cloned client.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		if client != nil {
			cloned := *client
			c.httpClient = &cloned
		}
	}
}

// WithTLSConfig configures TLS for HTTP/HTTPS Docker Engine connections.
// If the base URL uses "http://" or "tcp://", it is upgraded to "https://".
func WithTLSConfig(cfg *tls.Config) Option {
	return func(c *Client) {
		if cfg != nil {
			c.tlsConfig = cfg.Clone()
		}
	}
}

// WithUserAgent sets a custom User-Agent header sent on every Docker API call.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if trimmed := strings.TrimSpace(ua); trimmed != "" {
			c.userAgent = trimmed
		}
	}
}

// NewUnixClient creates a Client that connects to Docker Engine over a Unix
// domain socket. When socketPath is empty, [DefaultUnixSocket] ("/var/run/docker.sock")
// is used. An optional "unix://" prefix is stripped automatically.
func NewUnixClient(socketPath string, opts ...Option) *Client {
	cleaned := strings.TrimSpace(socketPath)
	cleaned = strings.TrimPrefix(cleaned, "unix://")
	if cleaned == "" {
		cleaned = DefaultUnixSocket
	}

	c := &Client{
		baseURL:    "http://localhost",
		apiVersion: DefaultAPIVersion,
		socketPath: cleaned,
		userAgent:  "promovaweb-go-sdk-docker/1.0",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	unixTransport := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "unix", c.socketPath)
		},
		MaxIdleConns:          16,
		IdleConnTimeout:       90 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	if c.httpClient == nil {
		c.httpClient = &http.Client{
			Transport: unixTransport,
			Timeout:   defaultHTTPTimeout,
		}
	} else if c.httpClient.Transport == nil {
		c.httpClient.Transport = unixTransport
	}

	return c
}

// NewHTTPClient creates a Client that connects to Docker Engine over HTTP or HTTPS/TLS.
// Supported schemes include "http://", "https://", "tcp://", and "unix://".
func NewHTTPClient(baseURL string, opts ...Option) (*Client, error) {
	raw := strings.TrimSpace(baseURL)
	if raw == "" {
		return nil, ErrInvalidBaseURL
	}

	if strings.HasPrefix(raw, "unix://") {
		sock := strings.TrimPrefix(raw, "unix://")
		if strings.TrimSpace(sock) == "" {
			return nil, ErrInvalidBaseURL
		}
		return NewUnixClient(sock, opts...), nil
	}

	c := &Client{
		apiVersion: DefaultAPIVersion,
		userAgent:  "promovaweb-go-sdk-docker/1.0",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	if strings.HasPrefix(raw, "tcp://") {
		if c.tlsConfig != nil {
			raw = "https://" + strings.TrimPrefix(raw, "tcp://")
		} else {
			raw = "http://" + strings.TrimPrefix(raw, "tcp://")
		}
	}

	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("%w: %q", ErrInvalidBaseURL, baseURL)
	}

	if c.tlsConfig != nil && parsed.Scheme == "http" {
		parsed.Scheme = "https"
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawQuery = ""
	parsed.Fragment = ""
	c.baseURL = parsed.String()

	if c.httpClient == nil {
		tr := &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
			MaxIdleConns:          32,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		}
		if c.tlsConfig != nil {
			tr.TLSClientConfig = c.tlsConfig
		}
		c.httpClient = &http.Client{
			Transport: tr,
			Timeout:   defaultHTTPTimeout,
		}
	} else if c.tlsConfig != nil {
		switch tr := c.httpClient.Transport.(type) {
		case nil:
			c.httpClient.Transport = &http.Transport{
				Proxy:           http.ProxyFromEnvironment,
				TLSClientConfig: c.tlsConfig,
			}
		case *http.Transport:
			clonedTr := tr.Clone()
			clonedTr.TLSClientConfig = c.tlsConfig
			c.httpClient.Transport = clonedTr
		}
	}

	return c, nil
}

// APIVersion returns the configured Docker Engine API version (for example "v1.45").
func (c *Client) APIVersion() string {
	return c.apiVersion
}

// BaseURL returns the normalized base URL used for HTTP requests.
func (c *Client) BaseURL() string {
	return c.baseURL
}

// SocketPath returns the configured Unix socket path, or empty string for TCP/HTTP clients.
func (c *Client) SocketPath() string {
	return c.socketPath
}

// Ping checks connectivity to the Docker Engine daemon via GET /_ping.
func (c *Client) Ping(ctx context.Context) (PingResponse, error) {
	resp, err := c.doRaw(ctx, http.MethodGet, "/_ping", nil, nil, false)
	if err != nil {
		return PingResponse{}, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return PingResponse{}, fmt.Errorf("docker: read ping response: %w", err)
	}

	return PingResponse{
		Status:       strings.TrimSpace(string(bodyBytes)),
		APIVersion:   resp.Header.Get("Api-Version"),
		OSType:       resp.Header.Get("Ostype"),
		Experimental: strings.EqualFold(resp.Header.Get("Docker-Experimental"), "true"),
		Builder:      resp.Header.Get("Builder-Version"),
		Swarm:        resp.Header.Get("Swarm"),
	}, nil
}

// SystemInfo retrieves host and daemon metadata via GET /info.
func (c *Client) SystemInfo(ctx context.Context) (SystemInfo, error) {
	var info SystemInfo
	if err := c.doJSON(ctx, http.MethodGet, "/info", nil, nil, &info); err != nil {
		return SystemInfo{}, err
	}
	return info, nil
}

func (c *Client) endpointURL(path string, query url.Values, versioned bool) (string, string) {
	cleanPath := path
	if !strings.HasPrefix(cleanPath, "/") {
		cleanPath = "/" + cleanPath
	}
	endpoint := cleanPath
	if versioned && c.apiVersion != "" {
		endpoint = "/" + c.apiVersion + cleanPath
	}
	full := c.baseURL + endpoint
	if len(query) > 0 {
		encoded := query.Encode()
		full += "?" + encoded
		endpoint += "?" + encoded
	}
	return full, endpoint
}

func (c *Client) doRaw(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	body any,
	versioned bool,
) (*http.Response, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	var bodyReader io.Reader
	var hasJSONBody bool
	if body != nil {
		switch v := body.(type) {
		case io.Reader:
			bodyReader = v
		case []byte:
			bodyReader = bytes.NewReader(v)
		default:
			encoded, err := json.Marshal(body)
			if err != nil {
				return nil, fmt.Errorf("docker: marshal request body: %w", err)
			}
			bodyReader = bytes.NewReader(encoded)
			hasJSONBody = true
		}
	}

	fullURL, endpoint := c.endpointURL(path, query, versioned)
	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("docker: build request %s %s: %w", method, endpoint, err)
	}

	req.Header.Set("Accept", "application/json")
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	if hasJSONBody {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("docker: request %s %s: %w", method, endpoint, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return nil, parseAPIError(resp, method+" "+endpoint)
	}

	return resp, nil
}

func (c *Client) doJSON(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	reqBody any,
	out any,
) error {
	resp, err := c.doRaw(ctx, method, path, query, reqBody, true)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if out == nil || resp.StatusCode == http.StatusNoContent {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64*1024))
		return nil
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("docker: read response body: %w", err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("docker: decode response JSON: %w", err)
	}
	return nil
}

type daemonErrorEnvelope struct {
	Message string `json:"message"`
}

func parseAPIError(resp *http.Response, endpoint string) error {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	trimmed := strings.TrimSpace(string(raw))

	var env daemonErrorEnvelope
	if len(raw) > 0 && json.Unmarshal(raw, &env) == nil && strings.TrimSpace(env.Message) != "" {
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    strings.TrimSpace(env.Message),
			Endpoint:   endpoint,
		}
	}

	msg := trimmed
	if msg == "" {
		msg = http.StatusText(resp.StatusCode)
	}
	return &APIError{
		StatusCode: resp.StatusCode,
		Message:    msg,
		Endpoint:   endpoint,
	}
}

func encodeFilters(filters map[string][]string) (string, error) {
	if len(filters) == 0 {
		return "", nil
	}
	clean := make(map[string]map[string]bool, len(filters))
	for k, vals := range filters {
		key := strings.TrimSpace(k)
		if key == "" || len(vals) == 0 {
			continue
		}
		inner := make(map[string]bool, len(vals))
		for _, v := range vals {
			inner[v] = true
		}
		clean[key] = inner
	}
	if len(clean) == 0 {
		return "", nil
	}
	raw, err := json.Marshal(clean)
	if err != nil {
		return "", fmt.Errorf("docker: marshal filters: %w", err)
	}
	return string(raw), nil
}
