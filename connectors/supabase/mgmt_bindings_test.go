package supabase_test

import (
	"encoding/json"
	"reflect"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
)

// operationBinding pairs each OpenAPI operation with its Go request and
// response types for reflection-based contract verification.
type operationBinding struct {
	// method is the lowercase OpenAPI HTTP method.
	method string
	// path is the OpenAPI path template.
	path string
	// bodyType is the Go type marshaled as the JSON or form request body, if any.
	bodyType reflect.Type
	// queryNames lists the query parameter names accepted by the operation.
	queryNames []string
	// respType is the Go type decoded from 2xx JSON responses, if any.
	respType reflect.Type
}

// allManagementOperationBindings returns reflection bindings for all 176
// Supabase Management API operations declared in openapi/openapi.json.
func allManagementOperationBindings() []operationBinding {
	return []operationBinding{
		{
			method:   "get",
			path:     "/v1/profile",
			respType: reflect.TypeFor[supabase.ProfileResponse](),
		},
		{
			method:   "get",
			path:     "/v1/organizations/{slug}/entitlements",
			respType: reflect.TypeFor[supabase.ListEntitlementsResponse](),
		},
		{
			method:   "get",
			path:     "/v1/organizations/{slug}/members",
			respType: reflect.TypeFor[[]supabase.OrganizationMemberResponse](),
		},
		{
			method:   "get",
			path:     "/v1/organizations/{slug}/project-claim/{token}",
			respType: reflect.TypeFor[supabase.OrganizationProjectClaimResponse](),
		},
		{
			method: "post",
			path:   "/v1/organizations/{slug}/project-claim/{token}",
		},
		{
			method:   "get",
			path:     "/v1/organizations/{slug}",
			respType: reflect.TypeFor[supabase.OrganizationSlugResponse](),
		},
		{
			method:   "get",
			path:     "/v1/organizations",
			respType: reflect.TypeFor[[]supabase.OrganizationResponseV1](),
		},
		{
			method:   "post",
			path:     "/v1/organizations",
			bodyType: reflect.TypeFor[supabase.CreateOrganizationV1](),
			respType: reflect.TypeFor[supabase.OrganizationResponseV1](),
		},
		{
			method:     "get",
			path:       "/v1/organizations/{slug}/projects",
			queryNames: []string{"offset", "limit", "search", "sort", "statuses"},
			respType:   reflect.TypeFor[supabase.OrganizationProjectsResponse](),
		},
		{
			method: "delete",
			path:   "/v1/projects/{ref}/claim-token",
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/claim-token",
			respType: reflect.TypeFor[supabase.ProjectClaimTokenResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/claim-token",
			respType: reflect.TypeFor[supabase.CreateProjectClaimTokenResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/disk/autoscale",
			respType: reflect.TypeFor[supabase.DiskAutoscaleConfig](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/disk/util",
			respType: reflect.TypeFor[supabase.DiskUtilMetricsResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/disk",
			respType: reflect.TypeFor[supabase.DiskResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/config/disk",
			bodyType: reflect.TypeFor[supabase.DiskRequestBody](),
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/health",
			queryNames: []string{"services", "timeout_ms"},
			respType:   reflect.TypeFor[[]supabase.ServiceHealthResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/network-bans/retrieve/enriched",
			respType: reflect.TypeFor[supabase.NetworkBanResponseEnriched](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/network-bans/retrieve",
			respType: reflect.TypeFor[supabase.NetworkBanResponse](),
		},
		{
			method:   "delete",
			path:     "/v1/projects/{ref}/network-bans",
			bodyType: reflect.TypeFor[supabase.RemoveNetworkBanRequest](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/network-restrictions/apply",
			bodyType: reflect.TypeFor[supabase.NetworkRestrictionsRequest](),
			respType: reflect.TypeFor[supabase.NetworkRestrictionsResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/network-restrictions/review",
			bodyType: reflect.TypeFor[supabase.NetworkRestrictionsReviewRequest](),
			respType: reflect.TypeFor[supabase.NetworkRestrictionsResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/network-restrictions",
			respType: reflect.TypeFor[supabase.NetworkRestrictionsResponse](),
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}/network-restrictions",
			bodyType: reflect.TypeFor[supabase.NetworkRestrictionsPatchRequest](),
			respType: reflect.TypeFor[supabase.NetworkRestrictionsV2Response](),
		},
		{
			method: "post",
			path:   "/v1/projects/{ref}/pause",
		},
		{
			method: "post",
			path:   "/v1/projects/{ref}/restart",
		},
		{
			method: "post",
			path:   "/v1/projects/{ref}/restore/cancel",
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/restore",
			respType: reflect.TypeFor[supabase.GetProjectAvailableRestoreVersionsResponse](),
		},
		{
			method: "post",
			path:   "/v1/projects/{ref}/restore",
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/upgrade/eligibility",
			respType: reflect.TypeFor[supabase.ProjectUpgradeEligibilityResponse](),
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/upgrade/status",
			queryNames: []string{"tracking_id"},
			respType:   reflect.TypeFor[supabase.DatabaseUpgradeStatusResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/upgrade",
			bodyType: reflect.TypeFor[supabase.UpgradeDatabaseBody](),
			respType: reflect.TypeFor[supabase.ProjectUpgradeInitiateResponse](),
		},
		{
			method:   "delete",
			path:     "/v1/projects/{ref}",
			respType: reflect.TypeFor[supabase.ProjectRefResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}",
			respType: reflect.TypeFor[supabase.ProjectWithDatabaseResponse](),
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}",
			bodyType: reflect.TypeFor[supabase.UpdateProjectBody](),
			respType: reflect.TypeFor[supabase.ProjectRefResponse](),
		},
		{
			method:     "get",
			path:       "/v1/projects/available-regions",
			queryNames: []string{"organization_slug", "continent", "desired_instance_size"},
			respType:   reflect.TypeFor[supabase.RegionsInfoV1](),
		},
		{
			method:   "get",
			path:     "/v1/projects",
			respType: reflect.TypeFor[[]supabase.ProjectWithDatabaseResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects",
			bodyType: reflect.TypeFor[supabase.CreateProjectBody](),
			respType: reflect.TypeFor[supabase.ProjectResponse](),
		},
		{
			method:   "delete",
			path:     "/v1/projects/{ref}/cli/login-role",
			respType: reflect.TypeFor[supabase.DeleteRolesResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/cli/login-role",
			bodyType: reflect.TypeFor[supabase.CreateRoleBody](),
			respType: reflect.TypeFor[supabase.CreateRoleResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/database/pgbouncer",
			respType: reflect.TypeFor[supabase.PgbouncerConfigResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/database/pooler",
			respType: reflect.TypeFor[[]supabase.SupavisorConfigResponse](),
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}/config/database/pooler",
			bodyType: reflect.TypeFor[supabase.UpdateSupavisorConfigBody](),
			respType: reflect.TypeFor[supabase.UpdateSupavisorConfigResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/database/postgres",
			respType: reflect.TypeFor[supabase.PostgresConfigResponse](),
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}/config/database/postgres",
			bodyType: reflect.TypeFor[supabase.UpdatePostgresConfigBody](),
			respType: reflect.TypeFor[supabase.PostgresConfigResponse](),
		},
		{
			method:   "put",
			path:     "/v1/projects/{ref}/config/database/postgres",
			bodyType: reflect.TypeFor[supabase.UpdatePostgresConfigBody](),
			respType: reflect.TypeFor[supabase.PostgresConfigResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/database/backups/restore-pitr",
			bodyType: reflect.TypeFor[supabase.RestorePITRBody](),
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/database/backups/restore-point",
			queryNames: []string{"name"},
			respType:   reflect.TypeFor[supabase.RestorePointResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/database/backups/restore-point",
			bodyType: reflect.TypeFor[supabase.RestorePointPostBody](),
			respType: reflect.TypeFor[supabase.RestorePointResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/database/backups/restore",
			bodyType: reflect.TypeFor[supabase.RestoreBackupBody](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/database/backups/schedule",
			respType: reflect.TypeFor[supabase.BackupScheduleResponse](),
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}/database/backups/schedule",
			bodyType: reflect.TypeFor[supabase.UpdateBackupScheduleBody](),
			respType: reflect.TypeFor[supabase.BackupScheduleResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/database/backups/undo",
			bodyType: reflect.TypeFor[supabase.UndoBody](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/database/backups",
			respType: reflect.TypeFor[supabase.BackupsResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/database/context",
			respType: reflect.TypeFor[supabase.GetProjectDBMetadataResponse](),
		},
		{
			method: "delete",
			path:   "/v1/projects/{ref}/database/jit/{user_id}",
		},
		{
			method: "delete",
			path:   "/v1/projects/{ref}/database/jit/invite/{invite_id}",
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/database/jit/invite/accept",
			bodyType: reflect.TypeFor[supabase.AcceptInviteExternalUserJITAccessBody](),
			respType: reflect.TypeFor[supabase.JITAccessResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/database/jit/invite",
			bodyType: reflect.TypeFor[supabase.InviteExternalUserJITAccessBody](),
			respType: reflect.TypeFor[supabase.InviteExternalUserJITResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/database/jit/list",
			respType: reflect.TypeFor[supabase.JITListAccessResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/database/jit",
			respType: reflect.TypeFor[supabase.JITAccessResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/database/jit",
			bodyType: reflect.TypeFor[supabase.AuthorizeJITAccessBody](),
			respType: reflect.TypeFor[supabase.JITAuthorizeAccessResponse](),
		},
		{
			method:   "put",
			path:     "/v1/projects/{ref}/database/jit",
			bodyType: reflect.TypeFor[supabase.UpdateJITAccessBody](),
			respType: reflect.TypeFor[supabase.JITAccessResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/database/migrations/{version}",
			respType: reflect.TypeFor[supabase.GetMigrationResponse](),
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}/database/migrations/{version}",
			bodyType: reflect.TypeFor[supabase.PatchMigrationBody](),
		},
		{
			method:     "delete",
			path:       "/v1/projects/{ref}/database/migrations",
			queryNames: []string{"gte"},
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/database/migrations",
			respType: reflect.TypeFor[[]supabase.Migration](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/database/migrations",
			bodyType: reflect.TypeFor[supabase.CreateMigrationBody](),
		},
		{
			method:   "put",
			path:     "/v1/projects/{ref}/database/migrations",
			bodyType: reflect.TypeFor[supabase.UpsertMigrationBody](),
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/database/openapi",
			queryNames: []string{"schema"},
			respType:   reflect.TypeFor[json.RawMessage](),
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}/database/password",
			bodyType: reflect.TypeFor[supabase.UpdatePasswordBody](),
			respType: reflect.TypeFor[supabase.UpdatePasswordResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/database/query/read-only",
			bodyType: reflect.TypeFor[supabase.ReadOnlyQueryBody](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/database/query",
			bodyType: reflect.TypeFor[supabase.RunQueryBody](),
		},
		{
			method: "post",
			path:   "/v1/projects/{ref}/database/webhooks/enable",
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/jit-access",
			respType: reflect.TypeFor[supabase.JitAccessConfigResponse](),
		},
		{
			method:   "put",
			path:     "/v1/projects/{ref}/jit-access",
			bodyType: reflect.TypeFor[supabase.JITAccessRequestRequest](),
			respType: reflect.TypeFor[supabase.JitAccessConfigResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/read-replicas/remove",
			bodyType: reflect.TypeFor[supabase.RemoveReadReplicaBody](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/read-replicas/setup",
			bodyType: reflect.TypeFor[supabase.SetUpReadReplicaBody](),
		},
		{
			method: "post",
			path:   "/v1/projects/{ref}/readonly/temporary-disable",
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/readonly",
			respType: reflect.TypeFor[supabase.ReadOnlyStatusResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/ssl-enforcement",
			respType: reflect.TypeFor[supabase.SSLEnforcementResponse](),
		},
		{
			method:   "put",
			path:     "/v1/projects/{ref}/ssl-enforcement",
			bodyType: reflect.TypeFor[supabase.SSLEnforcementRequest](),
			respType: reflect.TypeFor[supabase.SSLEnforcementResponse](),
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/types/typescript",
			queryNames: []string{"included_schemas"},
			respType:   reflect.TypeFor[supabase.TypescriptResponse](),
		},
		{
			method:   "get",
			path:     "/v1/snippets/{id}",
			respType: reflect.TypeFor[supabase.SnippetResponse](),
		},
		{
			method:     "get",
			path:       "/v1/snippets",
			queryNames: []string{"project_ref", "cursor", "limit", "sort_by", "sort_order"},
			respType:   reflect.TypeFor[supabase.SnippetList](),
		},
		{
			method:     "delete",
			path:       "/v1/projects/{ref}/api-keys/{id}",
			queryNames: []string{"reveal", "was_compromised", "reason"},
			respType:   reflect.TypeFor[supabase.APIKeyResponse](),
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/api-keys/{id}",
			queryNames: []string{"reveal"},
			respType:   reflect.TypeFor[supabase.APIKeyResponse](),
		},
		{
			method:     "patch",
			path:       "/v1/projects/{ref}/api-keys/{id}",
			bodyType:   reflect.TypeFor[supabase.UpdateAPIKeyBody](),
			queryNames: []string{"reveal"},
			respType:   reflect.TypeFor[supabase.APIKeyResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/api-keys/legacy",
			respType: reflect.TypeFor[supabase.LegacyAPIKeysResponse](),
		},
		{
			method:     "put",
			path:       "/v1/projects/{ref}/api-keys/legacy",
			queryNames: []string{"enabled"},
			respType:   reflect.TypeFor[supabase.LegacyAPIKeysResponse](),
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/api-keys",
			queryNames: []string{"reveal"},
			respType:   reflect.TypeFor[[]supabase.APIKeyResponse](),
		},
		{
			method:     "post",
			path:       "/v1/projects/{ref}/api-keys",
			bodyType:   reflect.TypeFor[supabase.CreateAPIKeyBody](),
			queryNames: []string{"reveal"},
			respType:   reflect.TypeFor[supabase.APIKeyResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/pgsodium",
			respType: reflect.TypeFor[supabase.PgsodiumConfigResponse](),
		},
		{
			method:   "put",
			path:     "/v1/projects/{ref}/pgsodium",
			bodyType: reflect.TypeFor[supabase.UpdatePgsodiumConfigBody](),
			respType: reflect.TypeFor[supabase.PgsodiumConfigResponse](),
		},
		{
			method:   "delete",
			path:     "/v1/projects/{ref}/secrets",
			bodyType: reflect.TypeFor[[]string](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/secrets",
			respType: reflect.TypeFor[[]supabase.SecretResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/secrets",
			bodyType: reflect.TypeFor[[]supabase.SecretInput](),
		},
		{
			method: "get",
			path:   "/v1/projects/{ref}/functions/{function_slug}/body",
		},
		{
			method: "delete",
			path:   "/v1/projects/{ref}/functions/{function_slug}",
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/functions/{function_slug}",
			respType: reflect.TypeFor[supabase.FunctionSlugResponse](),
		},
		{
			method:     "patch",
			path:       "/v1/projects/{ref}/functions/{function_slug}",
			bodyType:   reflect.TypeFor[supabase.UpdateFunctionBodyJSON](),
			queryNames: []string{"slug", "name", "verify_jwt", "import_map", "entrypoint_path", "import_map_path", "source_sha256", "ezbr_sha256"},
			respType:   reflect.TypeFor[supabase.FunctionSlugResponse](),
		},
		{
			method:     "post",
			path:       "/v1/projects/{ref}/functions/deploy",
			bodyType:   reflect.TypeFor[supabase.FunctionDeployBody](),
			queryNames: []string{"slug", "bundleOnly", "forceBundle"},
			respType:   reflect.TypeFor[supabase.DeployFunctionResponse](),
		},
		{
			method: "delete",
			path:   "/v1/projects/{ref}/functions",
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/functions",
			respType: reflect.TypeFor[[]supabase.FunctionResponse](),
		},
		{
			method:     "post",
			path:       "/v1/projects/{ref}/functions",
			bodyType:   reflect.TypeFor[supabase.CreateFunctionBody](),
			queryNames: []string{"slug", "name", "verify_jwt", "import_map", "entrypoint_path", "import_map_path", "source_sha256", "ezbr_sha256"},
			respType:   reflect.TypeFor[supabase.FunctionResponse](),
		},
		{
			method:   "put",
			path:     "/v1/projects/{ref}/functions",
			bodyType: reflect.TypeFor[[]supabase.BulkUpdateFunctionItem](),
			respType: reflect.TypeFor[supabase.BulkUpdateFunctionResponse](),
		},
		{
			method:     "get",
			path:       "/v1/branches/{branch_id_or_ref}/diff",
			queryNames: []string{"included_schemas", "pgdelta"},
		},
		{
			method:   "post",
			path:     "/v1/branches/{branch_id_or_ref}/merge",
			bodyType: reflect.TypeFor[supabase.BranchActionBody](),
			respType: reflect.TypeFor[supabase.BranchUpdateResponse](),
		},
		{
			method:   "post",
			path:     "/v1/branches/{branch_id_or_ref}/push",
			bodyType: reflect.TypeFor[supabase.BranchActionBody](),
			respType: reflect.TypeFor[supabase.BranchUpdateResponse](),
		},
		{
			method:   "post",
			path:     "/v1/branches/{branch_id_or_ref}/reset",
			bodyType: reflect.TypeFor[supabase.BranchActionBody](),
			respType: reflect.TypeFor[supabase.BranchUpdateResponse](),
		},
		{
			method:   "post",
			path:     "/v1/branches/{branch_id_or_ref}/restore",
			respType: reflect.TypeFor[supabase.BranchRestoreResponse](),
		},
		{
			method:     "delete",
			path:       "/v1/branches/{branch_id_or_ref}",
			queryNames: []string{"force"},
			respType:   reflect.TypeFor[supabase.BranchDeleteResponse](),
		},
		{
			method:   "get",
			path:     "/v1/branches/{branch_id_or_ref}",
			respType: reflect.TypeFor[supabase.BranchDetailResponse](),
		},
		{
			method:   "patch",
			path:     "/v1/branches/{branch_id_or_ref}",
			bodyType: reflect.TypeFor[supabase.UpdateBranchBody](),
			respType: reflect.TypeFor[supabase.BranchResponse](),
		},
		{
			method: "get",
			path:   "/v1/projects/{ref}/actions/{run_id}/logs",
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}/actions/{run_id}/status",
			bodyType: reflect.TypeFor[supabase.UpdateRunStatusBody](),
			respType: reflect.TypeFor[supabase.UpdateRunStatusResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/actions/{run_id}",
			respType: reflect.TypeFor[supabase.ActionRunResponse](),
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/actions",
			queryNames: []string{"offset", "limit"},
			respType:   reflect.TypeFor[[]supabase.ActionRun](),
		},
		{
			method: "head",
			path:   "/v1/projects/{ref}/actions",
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/branches/{name}",
			respType: reflect.TypeFor[supabase.BranchResponse](),
		},
		{
			method: "delete",
			path:   "/v1/projects/{ref}/branches",
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/branches",
			respType: reflect.TypeFor[[]supabase.BranchResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/branches",
			bodyType: reflect.TypeFor[supabase.CreateBranchBody](),
			respType: reflect.TypeFor[supabase.BranchResponse](),
		},
		{
			method:   "delete",
			path:     "/v1/projects/{ref}/config/auth/signing-keys/{id}",
			respType: reflect.TypeFor[supabase.SigningKeyResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/auth/signing-keys/{id}",
			respType: reflect.TypeFor[supabase.SigningKeyResponse](),
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}/config/auth/signing-keys/{id}",
			bodyType: reflect.TypeFor[supabase.UpdateSigningKeyBody](),
			respType: reflect.TypeFor[supabase.SigningKeyResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/auth/signing-keys/legacy",
			respType: reflect.TypeFor[supabase.SigningKeyResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/config/auth/signing-keys/legacy",
			respType: reflect.TypeFor[supabase.SigningKeyResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/auth/signing-keys",
			respType: reflect.TypeFor[supabase.SigningKeysResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/config/auth/signing-keys",
			bodyType: reflect.TypeFor[supabase.CreateSigningKeyBody](),
			respType: reflect.TypeFor[supabase.SigningKeyResponse](),
		},
		{
			method:   "delete",
			path:     "/v1/projects/{ref}/config/auth/sso/providers/{provider_id}",
			respType: reflect.TypeFor[supabase.DeleteProviderResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/auth/sso/providers/{provider_id}",
			respType: reflect.TypeFor[supabase.GetProviderResponse](),
		},
		{
			method:   "put",
			path:     "/v1/projects/{ref}/config/auth/sso/providers/{provider_id}",
			bodyType: reflect.TypeFor[supabase.UpdateProviderBody](),
			respType: reflect.TypeFor[supabase.UpdateProviderResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/auth/sso/providers",
			respType: reflect.TypeFor[supabase.ListProvidersResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/config/auth/sso/providers",
			bodyType: reflect.TypeFor[supabase.CreateProviderBody](),
			respType: reflect.TypeFor[supabase.CreateProviderResponse](),
		},
		{
			method:   "delete",
			path:     "/v1/projects/{ref}/config/auth/third-party-auth/{tpa_id}",
			respType: reflect.TypeFor[supabase.ThirdPartyAuth](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/auth/third-party-auth/{tpa_id}",
			respType: reflect.TypeFor[supabase.ThirdPartyAuth](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/auth/third-party-auth",
			respType: reflect.TypeFor[[]supabase.ThirdPartyAuth](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/config/auth/third-party-auth",
			bodyType: reflect.TypeFor[supabase.CreateThirdPartyAuthBody](),
			respType: reflect.TypeFor[supabase.ThirdPartyAuth](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/auth",
			respType: reflect.TypeFor[supabase.AuthConfigResponse](),
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}/config/auth",
			bodyType: reflect.TypeFor[supabase.UpdateAuthConfigBody](),
			respType: reflect.TypeFor[supabase.AuthConfigResponse](),
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/analytics/endpoints/functions.combined-stats",
			queryNames: []string{"interval", "function_id"},
			respType:   reflect.TypeFor[supabase.AnalyticsResponse](),
		},
		{
			method: "get",
			path:   "/v1/projects/{ref}/analytics/endpoints/logs.all",
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/analytics/endpoints/logs",
			queryNames: []string{"sql", "lql", "iso_timestamp_start", "iso_timestamp_end"},
			respType:   reflect.TypeFor[supabase.AnalyticsResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/analytics/endpoints/logs",
			bodyType: reflect.TypeFor[supabase.PostProjectLogsBody](),
			respType: reflect.TypeFor[supabase.AnalyticsResponse](),
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/analytics/endpoints/metrics",
			queryNames: []string{"instance_id"},
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/analytics/endpoints/usage.api-counts",
			queryNames: []string{"interval"},
			respType:   reflect.TypeFor[supabase.GetUsageAPICountResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/analytics/endpoints/usage.api-requests-count",
			respType: reflect.TypeFor[supabase.GetUsageAPIRequestsCountResponse](),
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/analytics/metrics",
			queryNames: []string{"instance_id"},
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/custom-hostname/activate",
			respType: reflect.TypeFor[supabase.UpdateCustomHostnameResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/custom-hostname/initialize",
			bodyType: reflect.TypeFor[supabase.UpdateCustomHostnameBody](),
			respType: reflect.TypeFor[supabase.UpdateCustomHostnameResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/custom-hostname/reverify",
			respType: reflect.TypeFor[supabase.UpdateCustomHostnameResponse](),
		},
		{
			method:     "delete",
			path:       "/v1/projects/{ref}/custom-hostname",
			queryNames: []string{"remove_addon"},
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/custom-hostname",
			respType: reflect.TypeFor[supabase.UpdateCustomHostnameResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/vanity-subdomain/activate",
			bodyType: reflect.TypeFor[supabase.VanitySubdomainBody](),
			respType: reflect.TypeFor[supabase.ActivateVanitySubdomainResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/vanity-subdomain/check-availability",
			bodyType: reflect.TypeFor[supabase.VanitySubdomainBody](),
			respType: reflect.TypeFor[supabase.SubdomainAvailabilityResponse](),
		},
		{
			method: "delete",
			path:   "/v1/projects/{ref}/vanity-subdomain",
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/vanity-subdomain",
			respType: reflect.TypeFor[supabase.VanitySubdomainConfigResponse](),
		},
		{
			method:     "get",
			path:       "/v1/oauth/authorize/project-claim",
			queryNames: []string{"project_ref", "client_id", "response_type", "redirect_uri", "state", "response_mode", "code_challenge", "code_challenge_method"},
		},
		{
			method:     "get",
			path:       "/v1/oauth/authorize",
			queryNames: []string{"client_id", "response_type", "redirect_uri", "scope", "state", "response_mode", "code_challenge", "code_challenge_method", "organization_slug", "project_ref", "target_flow", "idp_hint", "resource"},
		},
		{
			method:   "post",
			path:     "/v1/oauth/revoke",
			bodyType: reflect.TypeFor[supabase.OAUTHRevokeTokenBody](),
		},
		{
			method:   "post",
			path:     "/v1/oauth/token",
			bodyType: reflect.TypeFor[supabase.OAUTHTokenBody](),
			respType: reflect.TypeFor[supabase.OAUTHTokenResponse](),
		},
		{
			method:   "post",
			path:     "/v1/projects/{ref}/oauth/token",
			bodyType: reflect.TypeFor[supabase.ProjectOAUTHTokenBody](),
			respType: reflect.TypeFor[supabase.ProjectOAUTHTokenResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/postgrest",
			respType: reflect.TypeFor[supabase.PostgrestConfigWithJwtsecretResponse](),
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}/postgrest",
			bodyType: reflect.TypeFor[supabase.UpdatePostgrestConfigBody](),
			respType: reflect.TypeFor[supabase.PostgrestConfigResponse](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/storage",
			respType: reflect.TypeFor[supabase.StorageConfigResponse](),
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}/config/storage",
			bodyType: reflect.TypeFor[supabase.UpdateStorageConfigBody](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/storage/buckets",
			respType: reflect.TypeFor[[]supabase.StorageBucketResponse](),
		},
		{
			method: "post",
			path:   "/v1/projects/{ref}/config/realtime/shutdown",
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/config/realtime",
			respType: reflect.TypeFor[supabase.RealtimeConfigResponse](),
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}/config/realtime",
			bodyType: reflect.TypeFor[supabase.UpdateRealtimeConfigBody](),
		},
		{
			method: "delete",
			path:   "/v1/projects/{ref}/billing/addons/{addon_variant}",
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/billing/addons",
			respType: reflect.TypeFor[supabase.ListProjectAddonsResponse](),
		},
		{
			method:   "patch",
			path:     "/v1/projects/{ref}/billing/addons",
			bodyType: reflect.TypeFor[supabase.ApplyProjectAddonBody](),
		},
		{
			method:   "get",
			path:     "/v1/projects/{ref}/advisors/performance",
			respType: reflect.TypeFor[supabase.ProjectAdvisorsResponse](),
		},
		{
			method:     "get",
			path:       "/v1/projects/{ref}/advisors/security",
			queryNames: []string{"lint_type"},
			respType:   reflect.TypeFor[supabase.ProjectAdvisorsResponse](),
		},
	}
}

// allResponseTypes returns every public API response struct type for
// all-null decoding and Extra round-trip verification.
func allResponseTypes() []reflect.Type {
	return []reflect.Type{
		reflect.TypeFor[supabase.APIKeyResponse](),
		reflect.TypeFor[supabase.ActionRun](),
		reflect.TypeFor[supabase.ActionRunResponse](),
		reflect.TypeFor[supabase.ActivateVanitySubdomainResponse](),
		reflect.TypeFor[supabase.AnalyticsResponse](),
		reflect.TypeFor[supabase.AuthConfigResponse](),
		reflect.TypeFor[supabase.BackupScheduleResponse](),
		reflect.TypeFor[supabase.BackupsResponse](),
		reflect.TypeFor[supabase.BranchDeleteResponse](),
		reflect.TypeFor[supabase.BranchDetailResponse](),
		reflect.TypeFor[supabase.BranchResponse](),
		reflect.TypeFor[supabase.BranchRestoreResponse](),
		reflect.TypeFor[supabase.BranchUpdateResponse](),
		reflect.TypeFor[supabase.BulkUpdateFunctionResponse](),
		reflect.TypeFor[supabase.CreateProjectClaimTokenResponse](),
		reflect.TypeFor[supabase.CreateProviderResponse](),
		reflect.TypeFor[supabase.CreateRoleResponse](),
		reflect.TypeFor[supabase.DatabaseUpgradeStatusResponse](),
		reflect.TypeFor[supabase.DeleteProviderResponse](),
		reflect.TypeFor[supabase.DeleteRolesResponse](),
		reflect.TypeFor[supabase.DeployFunctionResponse](),
		reflect.TypeFor[supabase.DiskAutoscaleConfig](),
		reflect.TypeFor[supabase.DiskResponse](),
		reflect.TypeFor[supabase.DiskUtilMetricsResponse](),
		reflect.TypeFor[supabase.FunctionResponse](),
		reflect.TypeFor[supabase.FunctionSlugResponse](),
		reflect.TypeFor[supabase.GetMigrationResponse](),
		reflect.TypeFor[supabase.GetProjectAvailableRestoreVersionsResponse](),
		reflect.TypeFor[supabase.GetProjectDBMetadataResponse](),
		reflect.TypeFor[supabase.GetProviderResponse](),
		reflect.TypeFor[supabase.GetUsageAPICountResponse](),
		reflect.TypeFor[supabase.GetUsageAPIRequestsCountResponse](),
		reflect.TypeFor[supabase.InviteExternalUserJITResponse](),
		reflect.TypeFor[supabase.JITAccessResponse](),
		reflect.TypeFor[supabase.JITAuthorizeAccessResponse](),
		reflect.TypeFor[supabase.JITListAccessResponse](),
		reflect.TypeFor[supabase.JitAccessConfigResponse](),
		reflect.TypeFor[supabase.LegacyAPIKeysResponse](),
		reflect.TypeFor[supabase.ListEntitlementsResponse](),
		reflect.TypeFor[supabase.ListProjectAddonsResponse](),
		reflect.TypeFor[supabase.ListProvidersResponse](),
		reflect.TypeFor[supabase.Migration](),
		reflect.TypeFor[supabase.NetworkBanResponse](),
		reflect.TypeFor[supabase.NetworkBanResponseEnriched](),
		reflect.TypeFor[supabase.NetworkRestrictionsResponse](),
		reflect.TypeFor[supabase.NetworkRestrictionsV2Response](),
		reflect.TypeFor[supabase.OAUTHTokenResponse](),
		reflect.TypeFor[supabase.OrganizationMemberResponse](),
		reflect.TypeFor[supabase.OrganizationProjectClaimResponse](),
		reflect.TypeFor[supabase.OrganizationProjectsResponse](),
		reflect.TypeFor[supabase.OrganizationResponseV1](),
		reflect.TypeFor[supabase.OrganizationSlugResponse](),
		reflect.TypeFor[supabase.PgbouncerConfigResponse](),
		reflect.TypeFor[supabase.PgsodiumConfigResponse](),
		reflect.TypeFor[supabase.PostgresConfigResponse](),
		reflect.TypeFor[supabase.PostgrestConfigResponse](),
		reflect.TypeFor[supabase.PostgrestConfigWithJwtsecretResponse](),
		reflect.TypeFor[supabase.ProfileResponse](),
		reflect.TypeFor[supabase.ProjectAdvisorsResponse](),
		reflect.TypeFor[supabase.ProjectClaimTokenResponse](),
		reflect.TypeFor[supabase.ProjectOAUTHTokenResponse](),
		reflect.TypeFor[supabase.ProjectRefResponse](),
		reflect.TypeFor[supabase.ProjectResponse](),
		reflect.TypeFor[supabase.ProjectUpgradeEligibilityResponse](),
		reflect.TypeFor[supabase.ProjectUpgradeInitiateResponse](),
		reflect.TypeFor[supabase.ProjectWithDatabaseResponse](),
		reflect.TypeFor[supabase.ReadOnlyStatusResponse](),
		reflect.TypeFor[supabase.RealtimeConfigResponse](),
		reflect.TypeFor[supabase.RegionsInfoV1](),
		reflect.TypeFor[supabase.RestorePointResponse](),
		reflect.TypeFor[supabase.SSLEnforcementResponse](),
		reflect.TypeFor[supabase.SecretResponse](),
		reflect.TypeFor[supabase.ServiceHealthResponse](),
		reflect.TypeFor[supabase.SigningKeyResponse](),
		reflect.TypeFor[supabase.SigningKeysResponse](),
		reflect.TypeFor[supabase.SnippetList](),
		reflect.TypeFor[supabase.SnippetResponse](),
		reflect.TypeFor[supabase.StorageBucketResponse](),
		reflect.TypeFor[supabase.StorageConfigResponse](),
		reflect.TypeFor[supabase.SubdomainAvailabilityResponse](),
		reflect.TypeFor[supabase.SupavisorConfigResponse](),
		reflect.TypeFor[supabase.ThirdPartyAuth](),
		reflect.TypeFor[supabase.TypescriptResponse](),
		reflect.TypeFor[supabase.UpdateCustomHostnameResponse](),
		reflect.TypeFor[supabase.UpdatePasswordResponse](),
		reflect.TypeFor[supabase.UpdateProviderResponse](),
		reflect.TypeFor[supabase.UpdateRunStatusResponse](),
		reflect.TypeFor[supabase.UpdateSupavisorConfigResponse](),
		reflect.TypeFor[supabase.VanitySubdomainConfigResponse](),
		reflect.TypeFor[supabase.QueueMessage[json.RawMessage]](),
	}
}
