package supabase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
)

// EdgeFunctionsService provides Edge Functions operations on the Supabase Management API.
type EdgeFunctionsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// FunctionsUpdateFunctionParams holds query parameters for [EdgeFunctionsService.UpdateFunction].
type FunctionsUpdateFunctionParams struct {
	// Slug sets the "slug" query parameter.
	Slug string
	// Name sets the "name" query parameter.
	Name string
	// VerifyJWT sets the "verify_jwt" query parameter.
	VerifyJWT string
	// ImportMap sets the "import_map" query parameter.
	ImportMap string
	// EntrypointPath sets the "entrypoint_path" query parameter.
	EntrypointPath string
	// ImportMapPath sets the "import_map_path" query parameter.
	ImportMapPath string
	// SourceSHA256 sets the "source_sha256" query parameter.
	SourceSHA256 string
	// EzbrSHA256 sets the "ezbr_sha256" query parameter.
	EzbrSHA256 string
}

// toValues converts p into URL query values.
func (p *FunctionsUpdateFunctionParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Slug != "" {
		q.Set("slug", p.Slug)
	}
	if p.Name != "" {
		q.Set("name", p.Name)
	}
	if p.VerifyJWT != "" {
		q.Set("verify_jwt", p.VerifyJWT)
	}
	if p.ImportMap != "" {
		q.Set("import_map", p.ImportMap)
	}
	if p.EntrypointPath != "" {
		q.Set("entrypoint_path", p.EntrypointPath)
	}
	if p.ImportMapPath != "" {
		q.Set("import_map_path", p.ImportMapPath)
	}
	if p.SourceSHA256 != "" {
		q.Set("source_sha256", p.SourceSHA256)
	}
	if p.EzbrSHA256 != "" {
		q.Set("ezbr_sha256", p.EzbrSHA256)
	}
	return q
}

// FunctionsDeployParams holds query parameters for [EdgeFunctionsService.Deploy].
type FunctionsDeployParams struct {
	// Slug sets the "slug" query parameter.
	Slug string
	// BundleOnly sets the "bundleOnly" query parameter.
	BundleOnly string
	// ForceBundle sets the "forceBundle" query parameter: forces bundle generation regardless of source changes Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	ForceBundle string
}

// toValues converts p into URL query values.
func (p *FunctionsDeployParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Slug != "" {
		q.Set("slug", p.Slug)
	}
	if p.BundleOnly != "" {
		q.Set("bundleOnly", p.BundleOnly)
	}
	if p.ForceBundle != "" {
		q.Set("forceBundle", p.ForceBundle)
	}
	return q
}

// FunctionsCreateFunctionParams holds query parameters for [EdgeFunctionsService.CreateFunction].
type FunctionsCreateFunctionParams struct {
	// Slug sets the "slug" query parameter.
	Slug string
	// Name sets the "name" query parameter.
	Name string
	// VerifyJWT sets the "verify_jwt" query parameter.
	VerifyJWT string
	// ImportMap sets the "import_map" query parameter.
	ImportMap string
	// EntrypointPath sets the "entrypoint_path" query parameter.
	EntrypointPath string
	// ImportMapPath sets the "import_map_path" query parameter.
	ImportMapPath string
	// SourceSHA256 sets the "source_sha256" query parameter.
	SourceSHA256 string
	// EzbrSHA256 sets the "ezbr_sha256" query parameter.
	EzbrSHA256 string
}

// toValues converts p into URL query values.
func (p *FunctionsCreateFunctionParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Slug != "" {
		q.Set("slug", p.Slug)
	}
	if p.Name != "" {
		q.Set("name", p.Name)
	}
	if p.VerifyJWT != "" {
		q.Set("verify_jwt", p.VerifyJWT)
	}
	if p.ImportMap != "" {
		q.Set("import_map", p.ImportMap)
	}
	if p.EntrypointPath != "" {
		q.Set("entrypoint_path", p.EntrypointPath)
	}
	if p.ImportMapPath != "" {
		q.Set("import_map_path", p.ImportMapPath)
	}
	if p.SourceSHA256 != "" {
		q.Set("source_sha256", p.SourceSHA256)
	}
	if p.EzbrSHA256 != "" {
		q.Set("ezbr_sha256", p.EzbrSHA256)
	}
	return q
}

// DownloadBody calls GET /v1/projects/{ref}/functions/{function_slug}/body: Retrieve a function body.
func (s *EdgeFunctionsService) DownloadBody(ctx context.Context, ref string, functionSlug string) ([]byte, *Response, error) {
	return s.tr.doBytes(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "functions", functionSlug, "body"},
	})
}

// DeleteFunction calls DELETE /v1/projects/{ref}/functions/{function_slug}: Delete a function.
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
func (s *EdgeFunctionsService) DeleteFunction(ctx context.Context, ref string, functionSlug string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "functions", functionSlug},
	}, nil)
}

// GetFunction calls GET /v1/projects/{ref}/functions/{function_slug}: Retrieve a function.
func (s *EdgeFunctionsService) GetFunction(ctx context.Context, ref string, functionSlug string) (*FunctionSlugResponse, *Response, error) {
	var out FunctionSlugResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "functions", functionSlug},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateFunction calls PATCH /v1/projects/{ref}/functions/{function_slug}: Update a function.
func (s *EdgeFunctionsService) UpdateFunction(ctx context.Context, ref string, functionSlug string, body UpdateFunctionBodyJSON, params *FunctionsUpdateFunctionParams) (*FunctionSlugResponse, *Response, error) {
	var out FunctionSlugResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "functions", functionSlug},
		query:        params.toValues(),
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateFunctionESZIP calls PATCH /v1/projects/{ref}/functions/{function_slug} with a raw Brotli-compressed ESZIP binary payload.
func (s *EdgeFunctionsService) UpdateFunctionESZIP(ctx context.Context, ref string, functionSlug string, eszip []byte, params *FunctionsUpdateFunctionParams) (*FunctionSlugResponse, *Response, error) {
	var out FunctionSlugResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "functions", functionSlug},
		query:        params.toValues(),
		rawBody:      eszip,
		contentType:  "application/vnd.denoland.eszip",
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Deploy calls POST /v1/projects/{ref}/functions/deploy: Deploy a function.
func (s *EdgeFunctionsService) Deploy(ctx context.Context, ref string, metadata FunctionDeployBodyMetadata, files []MultipartFile, params *FunctionsDeployParams) (*DeployFunctionResponse, *Response, error) {
	metaBytes, _ := json.Marshal(metadata)
	var out DeployFunctionResponse
	resp, err := s.tr.doMultipart(ctx, http.MethodPost, []string{"v1", "projects", ref, "functions", "deploy"}, params.toValues(), []multipartField{{name: "metadata", value: string(metaBytes)}}, files, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteAll calls DELETE /v1/projects/{ref}/functions: Deletes all Edge Functions from a project.
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
func (s *EdgeFunctionsService) DeleteAll(ctx context.Context, ref string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "functions"},
	}, nil)
}

// ListFunctions calls GET /v1/projects/{ref}/functions: List all functions.
func (s *EdgeFunctionsService) ListFunctions(ctx context.Context, ref string) ([]FunctionResponse, *Response, error) {
	var out []FunctionResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "functions"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CreateFunction calls POST /v1/projects/{ref}/functions: Create a function.
func (s *EdgeFunctionsService) CreateFunction(ctx context.Context, ref string, body CreateFunctionBody, params *FunctionsCreateFunctionParams) (*FunctionResponse, *Response, error) {
	var out FunctionResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "functions"},
		query:        params.toValues(),
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// CreateFunctionESZIP calls POST /v1/projects/{ref}/functions with a raw Brotli-compressed ESZIP binary payload.
func (s *EdgeFunctionsService) CreateFunctionESZIP(ctx context.Context, ref string, eszip []byte, params *FunctionsCreateFunctionParams) (*FunctionResponse, *Response, error) {
	var out FunctionResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "functions"},
		query:        params.toValues(),
		rawBody:      eszip,
		contentType:  "application/vnd.denoland.eszip",
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// BulkUpdateFunctions calls PUT /v1/projects/{ref}/functions: Bulk update functions.
func (s *EdgeFunctionsService) BulkUpdateFunctions(ctx context.Context, ref string, body []BulkUpdateFunctionItem) (*BulkUpdateFunctionResponse, *Response, error) {
	if len(body) == 0 {
		return nil, nil, errors.New("supabase: functions batch to update must not be empty")
	}
	var out BulkUpdateFunctionResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"v1", "projects", ref, "functions"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
