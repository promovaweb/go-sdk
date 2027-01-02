// Package supabase implements a storage.Store and storage.Signer backed by the
// Supabase Storage REST API using only the Go standard library.
package supabase

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/storage"
)

const (
	defaultHTTPTimeout = 30 * time.Second
	maxErrorBodyBytes  = 64 * 1024
	redactedValue      = "[REDACTED]"
)

var (
	// Compile-time interface assertions.
	_ storage.Store  = (*Disk)(nil)
	_ storage.Signer = (*Disk)(nil)
)

// Config configures a Supabase Storage Disk.
type Config struct {
	// ProjectURL is the base URL of the Supabase project
	// (e.g. "https://<ref>.supabase.co").
	ProjectURL string
	// APIKey is the Supabase anon or service_role API key sent in both
	// "apikey" and "Authorization: Bearer <APIKey>" headers.
	APIKey string
	// Bucket is the target Supabase Storage bucket name.
	Bucket string
	// Upsert enables overwriting existing objects on Put by sending
	// the "x-upsert: true" header.
	Upsert bool
}

// Option customizes a Disk created with New.
type Option func(*Disk)

// WithHTTPClient overrides the default *http.Client used for REST requests.
func WithHTTPClient(client *http.Client) Option {
	return func(d *Disk) {
		if client != nil {
			d.httpClient = client
		}
	}
}

// APIError represents an error returned by the Supabase Storage REST API.
// All fields are automatically redacted to prevent APIKey leakage.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Code != "" && e.Message != "" {
		return fmt.Sprintf("supabase storage: status %d (%s): %s", e.StatusCode, e.Code, e.Message)
	}
	if e.Message != "" {
		return fmt.Sprintf("supabase storage: status %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("supabase storage: status %d", e.StatusCode)
}

// Disk implements storage.Store, storage.Signer, and Exists over the
// Supabase Storage REST API.
type Disk struct {
	cfg        Config
	projectURL string
	httpClient *http.Client
}

// New validates cfg and creates a new Supabase Storage Disk.
func New(cfg Config, opts ...Option) (*Disk, error) {
	projectURL := strings.TrimRight(strings.TrimSpace(cfg.ProjectURL), "/")
	if projectURL == "" {
		return nil, errors.New("supabase storage: ProjectURL is required")
	}
	parsed, err := url.Parse(projectURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, errors.New("supabase storage: ProjectURL must be a valid http or https URL")
	}

	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		return nil, errors.New("supabase storage: APIKey is required")
	}

	bucket := strings.TrimSpace(cfg.Bucket)
	if bucket == "" {
		return nil, errors.New("supabase storage: Bucket is required")
	}
	if strings.ContainsAny(bucket, "/\\") || bucket == "." || bucket == ".." {
		return nil, errors.New("supabase storage: invalid Bucket name")
	}

	cfg.ProjectURL = projectURL
	cfg.APIKey = apiKey
	cfg.Bucket = bucket

	d := &Disk{
		cfg:        cfg,
		projectURL: projectURL,
		httpClient: &http.Client{Timeout: defaultHTTPTimeout},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(d)
		}
	}
	return d, nil
}

// Put uploads an object to the configured Supabase Storage bucket.
func (d *Disk) Put(ctx context.Context, key string, r io.Reader, opts storage.PutOptions) (storage.ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return storage.ObjectInfo{}, err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return storage.ObjectInfo{}, err
	}
	if r == nil {
		return storage.ObjectInfo{}, errors.New("supabase storage: nil reader")
	}

	var data []byte
	if opts.MaxBytes > 0 {
		limited := io.LimitReader(r, opts.MaxBytes+1)
		data, err = io.ReadAll(limited)
		if err != nil {
			return storage.ObjectInfo{}, err
		}
		if int64(len(data)) > opts.MaxBytes {
			return storage.ObjectInfo{}, storage.ErrTooLarge
		}
	} else {
		data, err = io.ReadAll(r)
		if err != nil {
			return storage.ObjectInfo{}, err
		}
	}

	contentType := opts.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	endpoint := d.objectURL(clean)
	req, err := d.newRequest(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return storage.ObjectInfo{}, err
	}
	req.Header.Set("Content-Type", contentType)
	if d.cfg.Upsert {
		req.Header.Set("x-upsert", "true")
	}
	if len(opts.Metadata) > 0 {
		metaBytes, err := json.Marshal(opts.Metadata)
		if err != nil {
			return storage.ObjectInfo{}, fmt.Errorf("supabase storage: marshal metadata: %w", err)
		}
		req.Header.Set("x-metadata", string(metaBytes))
	}

	resp, err := d.do(req)
	if err != nil {
		return storage.ObjectInfo{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return storage.ObjectInfo{}, d.parseError(resp)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxErrorBodyBytes))

	etag := strings.Trim(resp.Header.Get("ETag"), `"`)
	if etag == "" {
		sum := sha256.Sum256(data)
		etag = hex.EncodeToString(sum[:])
	}

	return storage.ObjectInfo{
		Key:         clean,
		Size:        int64(len(data)),
		ContentType: contentType,
		ETag:        etag,
		Metadata:    maps.Clone(opts.Metadata),
		UpdatedAt:   time.Now().UTC(),
	}, nil
}

// Get downloads an object and returns its body stream and metadata.
func (d *Disk) Get(ctx context.Context, key string) (io.ReadCloser, storage.ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, storage.ObjectInfo{}, err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return nil, storage.ObjectInfo{}, err
	}

	req, err := d.newRequest(ctx, http.MethodGet, d.objectURL(clean), nil)
	if err != nil {
		return nil, storage.ObjectInfo{}, err
	}

	resp, err := d.do(req)
	if err != nil {
		return nil, storage.ObjectInfo{}, err
	}

	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, storage.ObjectInfo{}, storage.ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return nil, storage.ObjectInfo{}, d.parseError(resp)
	}

	info := objectInfoFromHeaders(clean, resp.Header, resp.ContentLength)
	return resp.Body, info, nil
}

// Stat retrieves object metadata without downloading the payload.
func (d *Disk) Stat(ctx context.Context, key string) (storage.ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return storage.ObjectInfo{}, err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return storage.ObjectInfo{}, err
	}

	req, err := d.newRequest(ctx, http.MethodHead, d.objectURL(clean), nil)
	if err != nil {
		return storage.ObjectInfo{}, err
	}

	resp, err := d.do(req)
	if err != nil {
		return storage.ObjectInfo{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return storage.ObjectInfo{}, storage.ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return storage.ObjectInfo{}, d.parseError(resp)
	}

	return objectInfoFromHeaders(clean, resp.Header, resp.ContentLength), nil
}

// Exists reports whether the object exists in the bucket.
func (d *Disk) Exists(ctx context.Context, key string) (bool, error) {
	_, err := d.Stat(ctx, key)
	if errors.Is(err, storage.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// Delete removes an object from the bucket.
func (d *Disk) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return err
	}

	req, err := d.newRequest(ctx, http.MethodDelete, d.objectURL(clean), nil)
	if err != nil {
		return err
	}

	resp, err := d.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return storage.ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return d.parseError(resp)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxErrorBodyBytes))
	return nil
}

type listRequest struct {
	Prefix string     `json:"prefix"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
	SortBy listSortBy `json:"sortBy"`
}

type listSortBy struct {
	Column string `json:"column"`
	Order  string `json:"order"`
}

type listItem struct {
	Name      string `json:"name"`
	UpdatedAt string `json:"updated_at"`
	CreatedAt string `json:"created_at"`
	Metadata  *struct {
		Size     int64  `json:"size"`
		Mimetype string `json:"mimetype"`
		ETag     string `json:"eTag"`
	} `json:"metadata"`
}

// List returns metadata for objects under prefix, sorted by key.
func (d *Disk) List(ctx context.Context, prefix string) ([]storage.ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	cleanPrefix, err := normalizePrefix(prefix)
	if err != nil {
		return nil, err
	}

	payload, err := json.Marshal(listRequest{
		Prefix: cleanPrefix,
		Limit:  1000,
		Offset: 0,
		SortBy: listSortBy{Column: "name", Order: "asc"},
	})
	if err != nil {
		return nil, fmt.Errorf("supabase storage: marshal list request: %w", err)
	}

	endpoint := fmt.Sprintf("%s/storage/v1/object/list/%s", d.projectURL, url.PathEscape(d.cfg.Bucket))
	req, err := d.newRequest(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := d.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, storage.ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, d.parseError(resp)
	}

	var items []listItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, fmt.Errorf("supabase storage: decode list response: %w", err)
	}

	result := make([]storage.ObjectInfo, 0, len(items))
	baseDir := strings.TrimSuffix(cleanPrefix, "/")
	for _, item := range items {
		if item.Name == "" {
			continue
		}
		fullKey := item.Name
		if baseDir != "" && !strings.HasPrefix(fullKey, baseDir+"/") && fullKey != baseDir {
			fullKey = path.Join(baseDir, item.Name)
		}

		info := storage.ObjectInfo{
			Key: fullKey,
		}
		if item.Metadata != nil {
			info.Size = item.Metadata.Size
			info.ContentType = item.Metadata.Mimetype
			info.ETag = strings.Trim(item.Metadata.ETag, `"`)
		}
		if ts := parseTimestamp(item.UpdatedAt); !ts.IsZero() {
			info.UpdatedAt = ts
		} else if ts := parseTimestamp(item.CreatedAt); !ts.IsZero() {
			info.UpdatedAt = ts
		}
		result = append(result, info)
	}

	slices.SortFunc(result, func(a, b storage.ObjectInfo) int {
		return cmp.Compare(a.Key, b.Key)
	})
	return result, nil
}

type signRequest struct {
	ExpiresIn int `json:"expiresIn"`
}

type signResponse struct {
	SignedURL    string `json:"signedURL"`
	SignedURLAlt string `json:"signedUrl"`
}

// SignedURL generates a pre-signed URL for downloading an object via
// POST /storage/v1/object/sign/<bucket>/<key>.
func (d *Disk) SignedURL(ctx context.Context, key string, method string, ttl time.Duration) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return "", err
	}
	if method != "" && !strings.EqualFold(method, http.MethodGet) {
		return "", fmt.Errorf("supabase storage: unsupported signed URL method %q", method)
	}
	if ttl <= 0 {
		return "", errors.New("supabase storage: ttl must be positive")
	}

	expiresIn := int(math.Ceil(ttl.Seconds()))
	if expiresIn < 1 {
		expiresIn = 1
	}

	payload, err := json.Marshal(signRequest{ExpiresIn: expiresIn})
	if err != nil {
		return "", fmt.Errorf("supabase storage: marshal sign request: %w", err)
	}

	endpoint := fmt.Sprintf("%s/storage/v1/object/sign/%s/%s", d.projectURL, url.PathEscape(d.cfg.Bucket), encodeKey(clean))
	req, err := d.newRequest(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := d.do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", storage.ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", d.parseError(resp)
	}

	var sr signResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return "", fmt.Errorf("supabase storage: decode sign response: %w", err)
	}

	raw := sr.SignedURL
	if raw == "" {
		raw = sr.SignedURLAlt
	}
	if raw == "" {
		return "", errors.New("supabase storage: empty signedURL in response")
	}

	return d.resolveSignedURL(raw), nil
}

func (d *Disk) resolveSignedURL(raw string) string {
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw
	}
	if strings.HasPrefix(raw, "/storage/v1/") {
		return d.projectURL + raw
	}
	if strings.HasPrefix(raw, "/") {
		return d.projectURL + "/storage/v1" + raw
	}
	return d.projectURL + "/storage/v1/" + raw
}

func (d *Disk) objectURL(cleanKey string) string {
	return fmt.Sprintf("%s/storage/v1/object/%s/%s", d.projectURL, url.PathEscape(d.cfg.Bucket), encodeKey(cleanKey))
}

func (d *Disk) newRequest(ctx context.Context, method, targetURL string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, targetURL, body)
	if err != nil {
		return nil, d.redactErr(err)
	}
	req.Header.Set("apikey", d.cfg.APIKey)
	req.Header.Set("Authorization", "Bearer "+d.cfg.APIKey)
	return req, nil
}

func (d *Disk) do(req *http.Request) (*http.Response, error) {
	resp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, d.redactErr(err)
	}
	return resp, nil
}

func (d *Disk) parseError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	var payload struct {
		StatusCode any    `json:"statusCode"`
		Error      string `json:"error"`
		Message    string `json:"message"`
	}

	apiErr := &APIError{
		StatusCode: resp.StatusCode,
	}
	if len(body) > 0 && json.Unmarshal(body, &payload) == nil {
		apiErr.Code = d.redact(payload.Error)
		apiErr.Message = d.redact(payload.Message)
	}
	if apiErr.Message == "" && len(body) > 0 {
		apiErr.Message = d.redact(strings.TrimSpace(string(body)))
	}
	if apiErr.Message == "" {
		apiErr.Message = http.StatusText(resp.StatusCode)
	}
	return apiErr
}

func (d *Disk) redact(s string) string {
	if s == "" || d.cfg.APIKey == "" {
		return s
	}
	return strings.ReplaceAll(s, d.cfg.APIKey, redactedValue)
}

func (d *Disk) redactErr(err error) error {
	if err == nil {
		return nil
	}
	redacted := d.redact(err.Error())
	if redacted == err.Error() {
		return err
	}
	return errors.New(redacted)
}

func encodeKey(cleanKey string) string {
	parts := strings.Split(cleanKey, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

func normalizePrefix(prefix string) (string, error) {
	if prefix == "" {
		return "", nil
	}
	trailingSlash := strings.HasSuffix(prefix, "/")
	clean, err := storage.CleanKey(prefix)
	if err != nil {
		return "", err
	}
	if trailingSlash {
		return clean + "/", nil
	}
	return clean, nil
}

func objectInfoFromHeaders(key string, h http.Header, contentLength int64) storage.ObjectInfo {
	size := contentLength
	if size < 0 {
		if cl := h.Get("Content-Length"); cl != "" {
			if parsed, err := strconv.ParseInt(cl, 10, 64); err == nil {
				size = parsed
			}
		}
	}
	if size < 0 {
		size = 0
	}

	var updatedAt time.Time
	if lm := h.Get("Last-Modified"); lm != "" {
		if parsed, err := http.ParseTime(lm); err == nil {
			updatedAt = parsed.UTC()
		}
	}

	return storage.ObjectInfo{
		Key:         key,
		Size:        size,
		ContentType: h.Get("Content-Type"),
		ETag:        strings.Trim(h.Get("ETag"), `"`),
		UpdatedAt:   updatedAt,
	}
}

func parseTimestamp(raw string) time.Time {
	if raw == "" {
		return time.Time{}
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}
