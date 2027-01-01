package supabase

import (
	"context"
	"net/http"
)

// StorageConfigService provides Storage operations on the Supabase Management API.
type StorageConfigService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// GetStorageConfig calls GET /v1/projects/{ref}/config/storage: Gets project's storage config.
func (s *StorageConfigService) GetStorageConfig(ctx context.Context, ref string) (*StorageConfigResponse, *Response, error) {
	var out StorageConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "storage"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateStorageConfig calls PATCH /v1/projects/{ref}/config/storage: Updates project's storage config.
func (s *StorageConfigService) UpdateStorageConfig(ctx context.Context, ref string, body UpdateStorageConfigBody) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "config", "storage"},
		body:         body,
	}, nil)
}

// ListBuckets calls GET /v1/projects/{ref}/storage/buckets: Lists all buckets.
func (s *StorageConfigService) ListBuckets(ctx context.Context, ref string) ([]StorageBucketResponse, *Response, error) {
	var out []StorageBucketResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "storage", "buckets"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}
