package supabase

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

// ProjectsService provides Projects operations on the Supabase Management API.
type ProjectsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// ProjectsGetProjectsByOrganizationParams holds query parameters for [ProjectsService.GetProjectsByOrganization].
type ProjectsGetProjectsByOrganizationParams struct {
	// Offset sets the "offset" query parameter: Number of projects to skip.
	Offset *int64
	// Limit sets the "limit" query parameter: Number of projects to return per page.
	Limit *int64
	// Search projects by name.
	Search string
	// Sort order for projects.
	Sort string
	// Statuses sets the "statuses" query parameter: A comma-separated list of project statuses to filter by. The following values are supported: `ACTIVE_HEALTHY`, `INACTIVE`.
	Statuses string
}

// toValues converts p into URL query values.
func (p *ProjectsGetProjectsByOrganizationParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Offset != nil {
		q.Set("offset", strconv.FormatInt(*p.Offset, 10))
	}
	if p.Limit != nil {
		q.Set("limit", strconv.FormatInt(*p.Limit, 10))
	}
	if p.Search != "" {
		q.Set("search", p.Search)
	}
	if p.Sort != "" {
		q.Set("sort", p.Sort)
	}
	if p.Statuses != "" {
		q.Set("statuses", p.Statuses)
	}
	return q
}

// ProjectsGetServicesHealthParams holds query parameters for [ProjectsService.GetServicesHealth].
type ProjectsGetServicesHealthParams struct {
	// Services sets the "services" query parameter: Comma-separated list of enums or array of enums.
	Services string
	// TimeoutMs sets the "timeout_ms" query parameter.
	TimeoutMs *int64
}

// toValues converts p into URL query values.
func (p *ProjectsGetServicesHealthParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Services != "" {
		q.Set("services", p.Services)
	}
	if p.TimeoutMs != nil {
		q.Set("timeout_ms", strconv.FormatInt(*p.TimeoutMs, 10))
	}
	return q
}

// ProjectsGetPostgresUpgradeStatusParams holds query parameters for [ProjectsService.GetPostgresUpgradeStatus].
type ProjectsGetPostgresUpgradeStatusParams struct {
	// TrackingID sets the "tracking_id" query parameter.
	TrackingID string
}

// toValues converts p into URL query values.
func (p *ProjectsGetPostgresUpgradeStatusParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.TrackingID != "" {
		q.Set("tracking_id", p.TrackingID)
	}
	return q
}

// ProjectsGetAvailableRegionsParams holds query parameters for [ProjectsService.GetAvailableRegions].
type ProjectsGetAvailableRegionsParams struct {
	// OrganizationSlug sets the "organization_slug" query parameter: Slug of your organization.
	OrganizationSlug string
	// Continent code to determine regional recommendations: NA (North America), SA (South America), EU (Europe), AF (Africa), AS (Asia), OC (Oceania), AN (Antarctica).
	Continent string
	// DesiredInstanceSize sets the "desired_instance_size" query parameter: Desired instance size. Omit this field to always default to the smallest possible size.
	DesiredInstanceSize string
}

// toValues converts p into URL query values.
func (p *ProjectsGetAvailableRegionsParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.OrganizationSlug != "" {
		q.Set("organization_slug", p.OrganizationSlug)
	}
	if p.Continent != "" {
		q.Set("continent", p.Continent)
	}
	if p.DesiredInstanceSize != "" {
		q.Set("desired_instance_size", p.DesiredInstanceSize)
	}
	return q
}

// GetProjectsByOrganization calls GET /v1/organizations/{slug}/projects: Gets all projects for the given organization.
func (s *ProjectsService) GetProjectsByOrganization(ctx context.Context, slug string, params *ProjectsGetProjectsByOrganizationParams) (*OrganizationProjectsResponse, *Response, error) {
	var out OrganizationProjectsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "organizations", slug, "projects"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteProjectClaimToken calls DELETE /v1/projects/{ref}/claim-token: Revokes project claim token.
func (s *ProjectsService) DeleteProjectClaimToken(ctx context.Context, ref string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "claim-token"},
	}, nil)
}

// GetProjectClaimToken calls GET /v1/projects/{ref}/claim-token: Gets project claim token.
func (s *ProjectsService) GetProjectClaimToken(ctx context.Context, ref string) (*ProjectClaimTokenResponse, *Response, error) {
	var out ProjectClaimTokenResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "claim-token"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// CreateProjectClaimToken calls POST /v1/projects/{ref}/claim-token: Creates project claim token.
func (s *ProjectsService) CreateProjectClaimToken(ctx context.Context, ref string) (*CreateProjectClaimTokenResponse, *Response, error) {
	var out CreateProjectClaimTokenResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "claim-token"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProjectDiskAutoscaleConfig calls GET /v1/projects/{ref}/config/disk/autoscale: Gets project disk autoscale config.
func (s *ProjectsService) GetProjectDiskAutoscaleConfig(ctx context.Context, ref string) (*DiskAutoscaleConfig, *Response, error) {
	var out DiskAutoscaleConfig
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "disk", "autoscale"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetDiskUtilization calls GET /v1/projects/{ref}/config/disk/util: Get disk utilization.
func (s *ProjectsService) GetDiskUtilization(ctx context.Context, ref string) (*DiskUtilMetricsResponse, *Response, error) {
	var out DiskUtilMetricsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "disk", "util"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetDatabaseDisk calls GET /v1/projects/{ref}/config/disk: Get database disk attributes.
func (s *ProjectsService) GetDatabaseDisk(ctx context.Context, ref string) (*DiskResponse, *Response, error) {
	var out DiskResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "disk"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ModifyDatabaseDisk calls POST /v1/projects/{ref}/config/disk: Modify database disk.
func (s *ProjectsService) ModifyDatabaseDisk(ctx context.Context, ref string, body DiskRequestBody) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "config", "disk"},
		body:         body,
	}, nil)
}

// GetServicesHealth calls GET /v1/projects/{ref}/health: Gets project's service health status.
func (s *ProjectsService) GetServicesHealth(ctx context.Context, ref string, params *ProjectsGetServicesHealthParams) ([]ServiceHealthResponse, *Response, error) {
	var out []ServiceHealthResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "health"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// ListNetworkBansEnriched calls POST /v1/projects/{ref}/network-bans/retrieve/enriched: Gets project's network bans with additional information about which databases they affect.
func (s *ProjectsService) ListNetworkBansEnriched(ctx context.Context, ref string) (*NetworkBanResponseEnriched, *Response, error) {
	var out NetworkBanResponseEnriched
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "network-bans", "retrieve", "enriched"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListNetworkBans calls POST /v1/projects/{ref}/network-bans/retrieve: Gets project's network bans.
func (s *ProjectsService) ListNetworkBans(ctx context.Context, ref string) (*NetworkBanResponse, *Response, error) {
	var out NetworkBanResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "network-bans", "retrieve"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteNetworkBans calls DELETE /v1/projects/{ref}/network-bans: Remove network bans..
func (s *ProjectsService) DeleteNetworkBans(ctx context.Context, ref string, body RemoveNetworkBanRequest) (*Response, error) {
	if len(body.Ipv4Addresses) == 0 && (body.RequesterIP == nil || !*body.RequesterIP) {
		return nil, errors.New("supabase: ipv4_addresses batch must not be empty unless requester_ip is true")
	}
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "network-bans"},
		body:         body,
	}, nil)
}

// UpdateNetworkRestrictions calls POST /v1/projects/{ref}/network-restrictions/apply: Updates project's network restrictions.
func (s *ProjectsService) UpdateNetworkRestrictions(ctx context.Context, ref string, body NetworkRestrictionsRequest) (*NetworkRestrictionsResponse, *Response, error) {
	var out NetworkRestrictionsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "network-restrictions", "apply"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ReviewNetworkRestrictions calls POST /v1/projects/{ref}/network-restrictions/review: Applies or rejects the change in review in a project's network restrictions.
func (s *ProjectsService) ReviewNetworkRestrictions(ctx context.Context, ref string, body NetworkRestrictionsReviewRequest) (*NetworkRestrictionsResponse, *Response, error) {
	var out NetworkRestrictionsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "network-restrictions", "review"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetNetworkRestrictions calls GET /v1/projects/{ref}/network-restrictions: Gets project's network restrictions.
func (s *ProjectsService) GetNetworkRestrictions(ctx context.Context, ref string) (*NetworkRestrictionsResponse, *Response, error) {
	var out NetworkRestrictionsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "network-restrictions"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// PatchNetworkRestrictions calls PATCH /v1/projects/{ref}/network-restrictions: Updates project's network restrictions by adding or removing CIDRs.
func (s *ProjectsService) PatchNetworkRestrictions(ctx context.Context, ref string, body NetworkRestrictionsPatchRequest) (*NetworkRestrictionsV2Response, *Response, error) {
	var out NetworkRestrictionsV2Response
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "network-restrictions"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// PauseProject calls POST /v1/projects/{ref}/pause: Pauses the given project.
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
func (s *ProjectsService) PauseProject(ctx context.Context, ref string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "pause"},
	}, nil)
}

// RestartProject calls POST /v1/projects/{ref}/restart: Restarts the given project.
func (s *ProjectsService) RestartProject(ctx context.Context, ref string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "restart"},
	}, nil)
}

// CancelProjectRestoration calls POST /v1/projects/{ref}/restore/cancel: Cancels the given project restoration.
func (s *ProjectsService) CancelProjectRestoration(ctx context.Context, ref string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "restore", "cancel"},
	}, nil)
}

// ListAvailableRestoreVersions calls GET /v1/projects/{ref}/restore: Lists available restore versions for the given project.
func (s *ProjectsService) ListAvailableRestoreVersions(ctx context.Context, ref string) (*GetProjectAvailableRestoreVersionsResponse, *Response, error) {
	var out GetProjectAvailableRestoreVersionsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "restore"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// RestoreProject calls POST /v1/projects/{ref}/restore: Restores the given project.
func (s *ProjectsService) RestoreProject(ctx context.Context, ref string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "restore"},
	}, nil)
}

// GetPostgresUpgradeEligibility calls GET /v1/projects/{ref}/upgrade/eligibility: Returns the project's eligibility for upgrades.
func (s *ProjectsService) GetPostgresUpgradeEligibility(ctx context.Context, ref string) (*ProjectUpgradeEligibilityResponse, *Response, error) {
	var out ProjectUpgradeEligibilityResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "upgrade", "eligibility"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetPostgresUpgradeStatus calls GET /v1/projects/{ref}/upgrade/status: Gets the latest status of the project's upgrade.
func (s *ProjectsService) GetPostgresUpgradeStatus(ctx context.Context, ref string, params *ProjectsGetPostgresUpgradeStatusParams) (*DatabaseUpgradeStatusResponse, *Response, error) {
	var out DatabaseUpgradeStatusResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "upgrade", "status"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpgradePostgresVersion calls POST /v1/projects/{ref}/upgrade: Upgrades the project's Postgres version.
func (s *ProjectsService) UpgradePostgresVersion(ctx context.Context, ref string, body UpgradeDatabaseBody) (*ProjectUpgradeInitiateResponse, *Response, error) {
	var out ProjectUpgradeInitiateResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "upgrade"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteProject calls DELETE /v1/projects/{ref}: Deletes the given project.
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
func (s *ProjectsService) DeleteProject(ctx context.Context, ref string) (*ProjectRefResponse, *Response, error) {
	var out ProjectRefResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProject calls GET /v1/projects/{ref}: Gets a specific project that belongs to the authenticated user.
func (s *ProjectsService) GetProject(ctx context.Context, ref string) (*ProjectWithDatabaseResponse, *Response, error) {
	var out ProjectWithDatabaseResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateProject calls PATCH /v1/projects/{ref}: Updates the given project.
func (s *ProjectsService) UpdateProject(ctx context.Context, ref string, body UpdateProjectBody) (*ProjectRefResponse, *Response, error) {
	var out ProjectRefResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetAvailableRegions calls GET /v1/projects/available-regions: Gets the list of available regions that can be used for a new project.
func (s *ProjectsService) GetAvailableRegions(ctx context.Context, params *ProjectsGetAvailableRegionsParams) (*RegionsInfoV1, *Response, error) {
	var out RegionsInfoV1
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", "available-regions"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListProjects calls GET /v1/projects: List all projects.
func (s *ProjectsService) ListProjects(ctx context.Context) ([]ProjectWithDatabaseResponse, *Response, error) {
	var out []ProjectWithDatabaseResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CreateProject calls POST /v1/projects: Create a project.
func (s *ProjectsService) CreateProject(ctx context.Context, body CreateProjectBody) (*ProjectResponse, *Response, error) {
	var redacted []string
	if body.DBSQL != nil {
		redacted = extractSQLRedactions(*body.DBSQL, nil)
	}
	var out ProjectResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:         http.MethodPost,
		pathSegments:   []string{"v1", "projects"},
		body:           body,
		redactedValues: redacted,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
