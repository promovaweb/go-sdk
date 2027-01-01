package supabase

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// BranchesService provides Environments operations on the Supabase Management API.
type BranchesService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// BranchesDiffBranchParams holds query parameters for [BranchesService.DiffBranch].
type BranchesDiffBranchParams struct {
	// IncludedSchemas sets the "included_schemas" query parameter.
	IncludedSchemas string
	// Pgdelta sets the "pgdelta" query parameter: Use pg-delta instead of Migra for diffing when true. Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	Pgdelta string
}

// toValues converts p into URL query values.
func (p *BranchesDiffBranchParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.IncludedSchemas != "" {
		q.Set("included_schemas", p.IncludedSchemas)
	}
	if p.Pgdelta != "" {
		q.Set("pgdelta", p.Pgdelta)
	}
	return q
}

// BranchesDeleteBranchParams holds query parameters for [BranchesService.DeleteBranch].
type BranchesDeleteBranchParams struct {
	// Force sets the "force" query parameter: If set to false, schedule deletion with 1-hour grace period (only when soft deletion is enabled).
	Force string
}

// toValues converts p into URL query values.
func (p *BranchesDeleteBranchParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Force != "" {
		q.Set("force", p.Force)
	}
	return q
}

// BranchesListActionRunsParams holds query parameters for [BranchesService.ListActionRuns].
type BranchesListActionRunsParams struct {
	// Offset sets the "offset" query parameter.
	Offset *float64
	// Limit sets the "limit" query parameter.
	Limit *float64
}

// toValues converts p into URL query values.
func (p *BranchesListActionRunsParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Offset != nil {
		q.Set("offset", strconv.FormatFloat(*p.Offset, 'f', -1, 64))
	}
	if p.Limit != nil {
		q.Set("limit", strconv.FormatFloat(*p.Limit, 'f', -1, 64))
	}
	return q
}

// DiffBranch calls GET /v1/branches/{branch_id_or_ref}/diff: Diffs a database branch.
func (s *BranchesService) DiffBranch(ctx context.Context, branchIDOrRef string, params *BranchesDiffBranchParams) (string, *Response, error) {
	return s.tr.doText(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "branches", branchIDOrRef, "diff"},
		query:        params.toValues(),
	})
}

// MergeBranch calls POST /v1/branches/{branch_id_or_ref}/merge: Merges a database branch.
func (s *BranchesService) MergeBranch(ctx context.Context, branchIDOrRef string, body BranchActionBody) (*BranchUpdateResponse, *Response, error) {
	var out BranchUpdateResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "branches", branchIDOrRef, "merge"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// PushBranch calls POST /v1/branches/{branch_id_or_ref}/push: Pushes a database branch.
func (s *BranchesService) PushBranch(ctx context.Context, branchIDOrRef string, body BranchActionBody) (*BranchUpdateResponse, *Response, error) {
	var out BranchUpdateResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "branches", branchIDOrRef, "push"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ResetBranch calls POST /v1/branches/{branch_id_or_ref}/reset: Resets a database branch.
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
func (s *BranchesService) ResetBranch(ctx context.Context, branchIDOrRef string, body BranchActionBody) (*BranchUpdateResponse, *Response, error) {
	var out BranchUpdateResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "branches", branchIDOrRef, "reset"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// RestoreBranch calls POST /v1/branches/{branch_id_or_ref}/restore: Restore a scheduled branch deletion.
func (s *BranchesService) RestoreBranch(ctx context.Context, branchIDOrRef string) (*BranchRestoreResponse, *Response, error) {
	var out BranchRestoreResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "branches", branchIDOrRef, "restore"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteBranch calls DELETE /v1/branches/{branch_id_or_ref}: Delete a database branch.
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
func (s *BranchesService) DeleteBranch(ctx context.Context, branchIDOrRef string, params *BranchesDeleteBranchParams) (*BranchDeleteResponse, *Response, error) {
	var out BranchDeleteResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "branches", branchIDOrRef},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetBranchConfig calls GET /v1/branches/{branch_id_or_ref}: Get database branch config.
func (s *BranchesService) GetBranchConfig(ctx context.Context, branchIDOrRef string) (*BranchDetailResponse, *Response, error) {
	var out BranchDetailResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "branches", branchIDOrRef},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateBranchConfig calls PATCH /v1/branches/{branch_id_or_ref}: Update database branch config.
func (s *BranchesService) UpdateBranchConfig(ctx context.Context, branchIDOrRef string, body UpdateBranchBody) (*BranchResponse, *Response, error) {
	var out BranchResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "branches", branchIDOrRef},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetActionRunLogs calls GET /v1/projects/{ref}/actions/{run_id}/logs: Get the logs of an action run.
func (s *BranchesService) GetActionRunLogs(ctx context.Context, ref string, runID string) (string, *Response, error) {
	return s.tr.doText(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "actions", runID, "logs"},
	})
}

// UpdateActionRunStatus calls PATCH /v1/projects/{ref}/actions/{run_id}/status: Update the status of an action run.
func (s *BranchesService) UpdateActionRunStatus(ctx context.Context, ref string, runID string, body UpdateRunStatusBody) (*UpdateRunStatusResponse, *Response, error) {
	var out UpdateRunStatusResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "actions", runID, "status"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetActionRun calls GET /v1/projects/{ref}/actions/{run_id}: Get the status of an action run.
func (s *BranchesService) GetActionRun(ctx context.Context, ref string, runID string) (*ActionRunResponse, *Response, error) {
	var out ActionRunResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "actions", runID},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListActionRuns calls GET /v1/projects/{ref}/actions: List all action runs.
func (s *BranchesService) ListActionRuns(ctx context.Context, ref string, params *BranchesListActionRunsParams) ([]ActionRun, *Response, error) {
	var out []ActionRun
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "actions"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CountActionRuns calls HEAD /v1/projects/{ref}/actions: Count the number of action runs.
func (s *BranchesService) CountActionRuns(ctx context.Context, ref string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodHead,
		pathSegments: []string{"v1", "projects", ref, "actions"},
	}, nil)
}

// GetBranch calls GET /v1/projects/{ref}/branches/{name}: Get a database branch.
func (s *BranchesService) GetBranch(ctx context.Context, ref string, name string) (*BranchResponse, *Response, error) {
	var out BranchResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "branches", name},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DisablePreviewBranching calls DELETE /v1/projects/{ref}/branches: Disables preview branching.
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
func (s *BranchesService) DisablePreviewBranching(ctx context.Context, ref string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "branches"},
	}, nil)
}

// ListBranches calls GET /v1/projects/{ref}/branches: List all database branches.
func (s *BranchesService) ListBranches(ctx context.Context, ref string) ([]BranchResponse, *Response, error) {
	var out []BranchResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "branches"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CreateBranch calls POST /v1/projects/{ref}/branches: Create a database branch.
func (s *BranchesService) CreateBranch(ctx context.Context, ref string, body CreateBranchBody) (*BranchResponse, *Response, error) {
	var out BranchResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "branches"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
