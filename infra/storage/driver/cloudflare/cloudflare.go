// Package cloudflare implements storage.Store and storage.Signer over the
// Cloudflare R2 S3-compatible API using only the Go standard library.
package cloudflare

import (
	"bytes"
	"cmp"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/storage"
)

const (
	defaultHTTPTimeout = 30 * time.Second
	maxErrorBodyBytes  = 4096
)

var (
	// ErrMissingAccountID is returned when Config.AccountID is empty and no custom Endpoint is set.
	ErrMissingAccountID = errors.New("cloudflare storage: missing account id")
	// ErrMissingBucket is returned when Config.Bucket is empty.
	ErrMissingBucket = errors.New("cloudflare storage: missing bucket")
	// ErrMissingAccessKeyID is returned when Config.AccessKeyID is empty.
	ErrMissingAccessKeyID = errors.New("cloudflare storage: missing access key id")
	// ErrMissingSecretAccessKey is returned when Config.SecretAccessKey is empty.
	ErrMissingSecretAccessKey = errors.New("cloudflare storage: missing secret access key")
	// ErrInvalidTTL is returned when a presigned URL TTL is <= 0 or exceeds 7 days.
	ErrInvalidTTL = errors.New("cloudflare storage: invalid presign ttl")
	// ErrUnsupportedMethod is returned when SignedURL receives an unsupported HTTP method.
	ErrUnsupportedMethod = errors.New("cloudflare storage: unsupported http method")
)

var (
	_ storage.Store  = (*Store)(nil)
	_ storage.Signer = (*Store)(nil)
)

// APIError represents an error returned by the Cloudflare R2 S3-compatible API.
// Sensitive credentials are always redacted from Code and Message.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Code != "" && e.Message != "" {
		return fmt.Sprintf("cloudflare storage: api error (status %d, %s): %s", e.StatusCode, e.Code, e.Message)
	}
	if e.Message != "" {
		return fmt.Sprintf("cloudflare storage: api error (status %d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("cloudflare storage: api error (status %d)", e.StatusCode)
}

// Config configures a Cloudflare R2 storage driver.
type Config struct {
	AccountID       string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	Endpoint        string
	PublicBaseURL   string
}

// Option customizes a Store instance.
type Option func(*Store)

// WithHTTPClient overrides the default HTTP client used by the driver.
func WithHTTPClient(client *http.Client) Option {
	return func(s *Store) {
		if client != nil {
			s.httpClient = client
		}
	}
}

// WithClock overrides the clock function used for SigV4 signing timestamps.
func WithClock(clock func() time.Time) Option {
	return func(s *Store) {
		if clock != nil {
			s.clock = clock
		}
	}
}

// Store implements storage.Store and storage.Signer backed by Cloudflare R2.
type Store struct {
	accountID       string
	bucket          string
	accessKeyID     string
	secretAccessKey string
	endpoint        string
	publicBaseURL   string
	httpClient      *http.Client
	clock           func() time.Time
}

// New creates a new Cloudflare R2 Store from cfg and optional functional options.
func New(cfg Config, opts ...Option) (*Store, error) {
	accountID := strings.TrimSpace(cfg.AccountID)
	bucket := strings.TrimSpace(cfg.Bucket)
	accessKeyID := strings.TrimSpace(cfg.AccessKeyID)
	secretAccessKey := strings.TrimSpace(cfg.SecretAccessKey)
	endpoint := strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")
	publicBaseURL := strings.TrimRight(strings.TrimSpace(cfg.PublicBaseURL), "/")

	if endpoint == "" && accountID == "" {
		return nil, ErrMissingAccountID
	}
	if bucket == "" {
		return nil, ErrMissingBucket
	}
	if accessKeyID == "" {
		return nil, ErrMissingAccessKeyID
	}
	if secretAccessKey == "" {
		return nil, ErrMissingSecretAccessKey
	}

	if endpoint == "" {
		endpoint = fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountID)
	}

	s := &Store{
		accountID:       accountID,
		bucket:          bucket,
		accessKeyID:     accessKeyID,
		secretAccessKey: secretAccessKey,
		endpoint:        endpoint,
		publicBaseURL:   publicBaseURL,
		httpClient:      &http.Client{Timeout: defaultHTTPTimeout},
		clock:           func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s, nil
}

// Put uploads an object to Cloudflare R2, computing its SHA-256 payload hash
// for SigV4 and enforcing opts.MaxBytes when greater than zero.
func (s *Store) Put(ctx context.Context, key string, r io.Reader, opts storage.PutOptions) (storage.ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return storage.ObjectInfo{}, err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return storage.ObjectInfo{}, err
	}
	if r == nil {
		return storage.ObjectInfo{}, errors.New("cloudflare storage: nil reader")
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

	payloadHash := sha256Hex(data)
	contentType := opts.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, s.objectURL(clean), bytes.NewReader(data))
	if err != nil {
		return storage.ObjectInfo{}, s.redactError(err)
	}
	req.ContentLength = int64(len(data))
	req.Header.Set("Content-Type", contentType)
	for k, v := range opts.Metadata {
		mk := strings.TrimSpace(strings.ToLower(k))
		if mk != "" {
			req.Header.Set("X-Amz-Meta-"+mk, v)
		}
	}

	signRequest(req, payloadHash, s.clock(), s.accessKeyID, s.secretAccessKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return storage.ObjectInfo{}, s.redactError(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return storage.ObjectInfo{}, s.parseAPIError(resp)
	}

	etag := strings.Trim(resp.Header.Get("ETag"), "\"")
	if etag == "" {
		etag = payloadHash
	}

	info := storage.ObjectInfo{
		Key:         clean,
		Size:        int64(len(data)),
		ContentType: contentType,
		ETag:        etag,
		Metadata:    opts.Metadata,
		UpdatedAt:   s.clock().UTC(),
	}
	return info.Clone(), nil
}

// Get downloads an object and its metadata from Cloudflare R2.
func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, storage.ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, storage.ObjectInfo{}, err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return nil, storage.ObjectInfo{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.objectURL(clean), nil)
	if err != nil {
		return nil, storage.ObjectInfo{}, s.redactError(err)
	}
	signRequest(req, emptyPayloadHash, s.clock(), s.accessKeyID, s.secretAccessKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, storage.ObjectInfo{}, s.redactError(err)
	}

	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, storage.ObjectInfo{}, storage.ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := s.parseAPIError(resp)
		resp.Body.Close()
		return nil, storage.ObjectInfo{}, apiErr
	}

	info := objectInfoFromHeaders(clean, resp.Header, resp.ContentLength)
	return resp.Body, info, nil
}

// Stat retrieves object metadata via an HTTP HEAD request without downloading the payload.
func (s *Store) Stat(ctx context.Context, key string) (storage.ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return storage.ObjectInfo{}, err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return storage.ObjectInfo{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, s.objectURL(clean), nil)
	if err != nil {
		return storage.ObjectInfo{}, s.redactError(err)
	}
	signRequest(req, emptyPayloadHash, s.clock(), s.accessKeyID, s.secretAccessKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return storage.ObjectInfo{}, s.redactError(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return storage.ObjectInfo{}, storage.ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return storage.ObjectInfo{}, s.parseAPIError(resp)
	}

	return objectInfoFromHeaders(clean, resp.Header, resp.ContentLength), nil
}

// Exists reports whether an object exists in Cloudflare R2 using a HEAD request.
func (s *Store) Exists(ctx context.Context, key string) (bool, error) {
	_, err := s.Stat(ctx, key)
	if errors.Is(err, storage.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// Delete removes an object from Cloudflare R2.
func (s *Store) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, s.objectURL(clean), nil)
	if err != nil {
		return s.redactError(err)
	}
	signRequest(req, emptyPayloadHash, s.clock(), s.accessKeyID, s.secretAccessKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return s.redactError(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return storage.ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return s.parseAPIError(resp)
	}
	return nil
}

type listBucketResult struct {
	Contents              []listObject `xml:"Contents"`
	IsTruncated           bool         `xml:"IsTruncated"`
	NextContinuationToken string       `xml:"NextContinuationToken"`
}

type listObject struct {
	Key          string `xml:"Key"`
	Size         int64  `xml:"Size"`
	ETag         string `xml:"ETag"`
	LastModified string `xml:"LastModified"`
}

// List returns metadata for all objects matching prefix using S3 ListObjectsV2,
// following pagination via continuation-token and sorting results by key.
func (s *Store) List(ctx context.Context, prefix string) ([]storage.ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cleanPref, err := cleanPrefix(prefix)
	if err != nil {
		return nil, err
	}

	result := make([]storage.ObjectInfo, 0)
	continuationToken := ""

	for {
		u, err := url.Parse(s.bucketURL())
		if err != nil {
			return nil, s.redactError(err)
		}
		q := u.Query()
		q.Set("list-type", "2")
		if cleanPref != "" {
			q.Set("prefix", cleanPref)
		}
		if continuationToken != "" {
			q.Set("continuation-token", continuationToken)
		}
		u.RawQuery = q.Encode()

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, s.redactError(err)
		}
		signRequest(req, emptyPayloadHash, s.clock(), s.accessKeyID, s.secretAccessKey)

		resp, err := s.httpClient.Do(req)
		if err != nil {
			return nil, s.redactError(err)
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			apiErr := s.parseAPIError(resp)
			resp.Body.Close()
			return nil, apiErr
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, s.redactError(err)
		}

		var parsed listBucketResult
		if err := xml.Unmarshal(body, &parsed); err != nil {
			return nil, fmt.Errorf("cloudflare storage: failed to decode ListObjectsV2 response: %w", err)
		}

		for _, obj := range parsed.Contents {
			updatedAt, _ := parseS3Time(obj.LastModified)
			result = append(result, storage.ObjectInfo{
				Key:       obj.Key,
				Size:      obj.Size,
				ETag:      strings.Trim(obj.ETag, "\""),
				UpdatedAt: updatedAt,
			})
		}

		if !parsed.IsTruncated || parsed.NextContinuationToken == "" {
			break
		}
		continuationToken = parsed.NextContinuationToken
	}

	slices.SortFunc(result, func(a, b storage.ObjectInfo) int {
		return cmp.Compare(a.Key, b.Key)
	})
	return result, nil
}

// PresignGet generates a SigV4 query-string presigned URL for downloading key.
func (s *Store) PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return s.SignedURL(ctx, key, http.MethodGet, ttl)
}

// PresignPut generates a SigV4 query-string presigned URL for uploading key.
func (s *Store) PresignPut(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return s.SignedURL(ctx, key, http.MethodPut, ttl)
}

// SignedURL implements storage.Signer by generating a SigV4 query-string
// presigned URL for GET, PUT, HEAD, or DELETE requests.
func (s *Store) SignedURL(ctx context.Context, key string, method string, ttl time.Duration) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return "", err
	}

	upper := strings.ToUpper(strings.TrimSpace(method))
	switch upper {
	case http.MethodGet, http.MethodPut, http.MethodHead, http.MethodDelete:
	default:
		return "", ErrUnsupportedMethod
	}

	signed, err := presignURL(upper, s.objectURL(clean), s.clock(), ttl, s.accessKeyID, s.secretAccessKey)
	if err != nil {
		return "", s.redactError(err)
	}
	return signed, nil
}

// PublicURL returns the public URL for key when Config.PublicBaseURL is configured.
func (s *Store) PublicURL(key string) (string, error) {
	clean, err := storage.CleanKey(key)
	if err != nil {
		return "", err
	}
	if s.publicBaseURL == "" {
		return "", errors.New("cloudflare storage: public base url not configured")
	}
	return s.publicBaseURL + "/" + escapeObjectKey(clean), nil
}

func (s *Store) bucketURL() string {
	return s.endpoint + "/" + url.PathEscape(s.bucket)
}

func (s *Store) objectURL(cleanKey string) string {
	return s.bucketURL() + "/" + escapeObjectKey(cleanKey)
}

func escapeObjectKey(cleanKey string) string {
	parts := strings.Split(cleanKey, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

func cleanPrefix(prefix string) (string, error) {
	if prefix == "" {
		return "", nil
	}
	trailingSlash := strings.HasSuffix(prefix, "/")
	cleaned, err := storage.CleanKey(prefix)
	if err != nil {
		return "", err
	}
	if trailingSlash {
		return cleaned + "/", nil
	}
	return cleaned, nil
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

	var meta map[string]string
	for k, vals := range h {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "x-amz-meta-") && len(vals) > 0 {
			if meta == nil {
				meta = make(map[string]string)
			}
			meta[strings.TrimPrefix(lk, "x-amz-meta-")] = vals[0]
		}
	}

	var updatedAt time.Time
	if lm := h.Get("Last-Modified"); lm != "" {
		updatedAt, _ = http.ParseTime(lm)
		updatedAt = updatedAt.UTC()
	}

	return storage.ObjectInfo{
		Key:         key,
		Size:        size,
		ContentType: h.Get("Content-Type"),
		ETag:        strings.Trim(h.Get("ETag"), "\""),
		Metadata:    meta,
		UpdatedAt:   updatedAt,
	}
}

func parseS3Time(v string) (time.Time, error) {
	if v == "" {
		return time.Time{}, nil
	}
	if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t.UTC(), nil
	}
	return http.ParseTime(v)
}

type s3ErrorXML struct {
	Code    string `xml:"Code"`
	Message string `xml:"Message"`
}

func (s *Store) parseAPIError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	var parsed s3ErrorXML
	if len(body) > 0 && xml.Unmarshal(body, &parsed) == nil && (parsed.Code != "" || parsed.Message != "") {
		return &APIError{
			StatusCode: resp.StatusCode,
			Code:       s.redact(parsed.Code),
			Message:    s.redact(parsed.Message),
		}
	}
	msg := strings.TrimSpace(string(body))
	if msg == "" {
		msg = http.StatusText(resp.StatusCode)
	}
	return &APIError{
		StatusCode: resp.StatusCode,
		Message:    s.redact(msg),
	}
}

func (s *Store) redact(input string) string {
	out := input
	if s.secretAccessKey != "" {
		out = strings.ReplaceAll(out, s.secretAccessKey, "[REDACTED]")
	}
	if s.accessKeyID != "" {
		out = strings.ReplaceAll(out, s.accessKeyID, "[REDACTED]")
	}
	return out
}

func (s *Store) redactError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	redacted := s.redact(msg)
	if redacted == msg {
		return err
	}
	return errors.New(redacted)
}
