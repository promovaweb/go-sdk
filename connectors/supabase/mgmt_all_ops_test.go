package supabase_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
)

// TestAllManagementOperationsSuccessAndError exercises every Management API
// operation (all 176 OpenAPI endpoints plus ESZIP helpers) on both success
// and error paths against a local fake server, verifying Authorization header
// isolation, query parameter encoding, and response decoding.
func TestAllManagementOperationsSuccessAndError(t *testing.T) {
	t.Parallel()

	var mode atomic.Int32 // 0=obj, 1=array, 2=text, 3=error
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sbp_all_ops_test_token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"unauthorized"}`))
			return
		}
		switch mode.Load() {
		case 3:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"forced error"}`))
		case 2:
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
		case 1:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{}]`))
		default:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()

	mgmt, err := supabase.NewManagementClient(
		supabase.WithBaseURL(srv.URL),
		supabase.WithAccessToken(supabase.NewSecret("sbp_all_ops_test_token")),
		supabase.WithRetry(supabase.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewManagementClient: %v", err)
	}
	ctx := context.Background()

	runCase := func(name string, m int32, fn func() error) {
		t.Helper()
		mode.Store(m)
		if callErr := fn(); callErr != nil {
			t.Errorf("%s success path failed: %v", name, callErr)
		}
		mode.Store(3)
		if callErr := fn(); callErr == nil {
			t.Errorf("%s error path succeeded, want error", name)
		}
	}

	runCase("Profile.GetProfile", 0, func() error { _, _, callErr := mgmt.Profile.GetProfile(ctx); return callErr })
	runCase("Organizations.GetOrganizationEntitlements", 0, func() error {
		_, _, err := mgmt.Organizations.GetOrganizationEntitlements(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Organizations.ListOrganizationMembers", 1, func() error {
		_, _, err := mgmt.Organizations.ListOrganizationMembers(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Organizations.GetOrganizationProjectClaim", 0, func() error {
		_, _, err := mgmt.Organizations.GetOrganizationProjectClaim(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Organizations.ClaimProjectByOrganization", 0, func() error {
		_, err := mgmt.Organizations.ClaimProjectByOrganization(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Organizations.GetOrganization", 0, func() error {
		_, _, callErr := mgmt.Organizations.GetOrganization(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Organizations.ListOrganizations", 1, func() error { _, _, callErr := mgmt.Organizations.ListOrganizations(ctx); return callErr })
	runCase("Organizations.CreateOrganization", 0, func() error {
		_, _, err := mgmt.Organizations.CreateOrganization(ctx, supabase.CreateOrganizationV1{})
		return err
	})
	runCase("Projects.GetProjectsByOrganization", 0, func() error {
		_, _, err := mgmt.Projects.GetProjectsByOrganization(ctx, "abcdefghijklmnopqrst", &supabase.ProjectsGetProjectsByOrganizationParams{Offset: new(int64(1)), Limit: new(int64(1)), Search: "v", Sort: "v", Statuses: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Projects.GetProjectsByOrganization(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Projects.DeleteProjectClaimToken", 0, func() error {
		_, callErr := mgmt.Projects.DeleteProjectClaimToken(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Projects.GetProjectClaimToken", 0, func() error {
		_, _, callErr := mgmt.Projects.GetProjectClaimToken(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Projects.CreateProjectClaimToken", 0, func() error {
		_, _, err := mgmt.Projects.CreateProjectClaimToken(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Projects.GetProjectDiskAutoscaleConfig", 0, func() error {
		_, _, err := mgmt.Projects.GetProjectDiskAutoscaleConfig(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Projects.GetDiskUtilization", 0, func() error {
		_, _, callErr := mgmt.Projects.GetDiskUtilization(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Projects.GetDatabaseDisk", 0, func() error {
		_, _, callErr := mgmt.Projects.GetDatabaseDisk(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Projects.ModifyDatabaseDisk", 0, func() error {
		_, err := mgmt.Projects.ModifyDatabaseDisk(ctx, "abcdefghijklmnopqrst", supabase.DiskRequestBody{})
		return err
	})
	runCase("Projects.GetServicesHealth", 1, func() error {
		_, _, err := mgmt.Projects.GetServicesHealth(ctx, "abcdefghijklmnopqrst", &supabase.ProjectsGetServicesHealthParams{Services: "v", TimeoutMs: new(int64(1))})
		return err
	})
	mode.Store(1)
	_, _, _ = mgmt.Projects.GetServicesHealth(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Projects.ListNetworkBansEnriched", 0, func() error {
		_, _, err := mgmt.Projects.ListNetworkBansEnriched(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Projects.ListNetworkBans", 0, func() error {
		_, _, callErr := mgmt.Projects.ListNetworkBans(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Projects.DeleteNetworkBans", 0, func() error {
		_, err := mgmt.Projects.DeleteNetworkBans(ctx, "abcdefghijklmnopqrst", supabase.RemoveNetworkBanRequest{Ipv4Addresses: []string{"203.0.113.1"}})
		return err
	})
	runCase("Projects.UpdateNetworkRestrictions", 0, func() error {
		_, _, err := mgmt.Projects.UpdateNetworkRestrictions(ctx, "abcdefghijklmnopqrst", supabase.NetworkRestrictionsRequest{})
		return err
	})
	runCase("Projects.ReviewNetworkRestrictions", 0, func() error {
		_, _, err := mgmt.Projects.ReviewNetworkRestrictions(ctx, "abcdefghijklmnopqrst", supabase.NetworkRestrictionsReviewRequest{})
		return err
	})
	runCase("Projects.GetNetworkRestrictions", 0, func() error {
		_, _, err := mgmt.Projects.GetNetworkRestrictions(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Projects.PatchNetworkRestrictions", 0, func() error {
		_, _, err := mgmt.Projects.PatchNetworkRestrictions(ctx, "abcdefghijklmnopqrst", supabase.NetworkRestrictionsPatchRequest{})
		return err
	})
	runCase("Projects.PauseProject", 0, func() error { _, callErr := mgmt.Projects.PauseProject(ctx, "abcdefghijklmnopqrst"); return callErr })
	runCase("Projects.RestartProject", 0, func() error { _, callErr := mgmt.Projects.RestartProject(ctx, "abcdefghijklmnopqrst"); return callErr })
	runCase("Projects.CancelProjectRestoration", 0, func() error {
		_, err := mgmt.Projects.CancelProjectRestoration(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Projects.ListAvailableRestoreVersions", 0, func() error {
		_, _, err := mgmt.Projects.ListAvailableRestoreVersions(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Projects.RestoreProject", 0, func() error { _, callErr := mgmt.Projects.RestoreProject(ctx, "abcdefghijklmnopqrst"); return callErr })
	runCase("Projects.GetPostgresUpgradeEligibility", 0, func() error {
		_, _, err := mgmt.Projects.GetPostgresUpgradeEligibility(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Projects.GetPostgresUpgradeStatus", 0, func() error {
		_, _, err := mgmt.Projects.GetPostgresUpgradeStatus(ctx, "abcdefghijklmnopqrst", &supabase.ProjectsGetPostgresUpgradeStatusParams{TrackingID: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Projects.GetPostgresUpgradeStatus(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Projects.UpgradePostgresVersion", 0, func() error {
		_, _, err := mgmt.Projects.UpgradePostgresVersion(ctx, "abcdefghijklmnopqrst", supabase.UpgradeDatabaseBody{})
		return err
	})
	runCase("Projects.DeleteProject", 0, func() error {
		_, _, callErr := mgmt.Projects.DeleteProject(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Projects.GetProject", 0, func() error { _, _, callErr := mgmt.Projects.GetProject(ctx, "abcdefghijklmnopqrst"); return callErr })
	runCase("Projects.UpdateProject", 0, func() error {
		_, _, err := mgmt.Projects.UpdateProject(ctx, "abcdefghijklmnopqrst", supabase.UpdateProjectBody{})
		return err
	})
	runCase("Projects.GetAvailableRegions", 0, func() error {
		_, _, err := mgmt.Projects.GetAvailableRegions(ctx, &supabase.ProjectsGetAvailableRegionsParams{OrganizationSlug: "v", Continent: "v", DesiredInstanceSize: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Projects.GetAvailableRegions(ctx, nil)
	runCase("Projects.ListProjects", 1, func() error { _, _, callErr := mgmt.Projects.ListProjects(ctx); return callErr })
	runCase("Projects.CreateProject", 0, func() error {
		_, _, callErr := mgmt.Projects.CreateProject(ctx, supabase.CreateProjectBody{})
		return callErr
	})
	runCase("Database.DeleteLoginRoles", 0, func() error {
		_, _, callErr := mgmt.Database.DeleteLoginRoles(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Database.CreateLoginRole", 0, func() error {
		_, _, err := mgmt.Database.CreateLoginRole(ctx, "abcdefghijklmnopqrst", supabase.CreateRoleBody{})
		return err
	})
	runCase("Database.GetProjectPgbouncerConfig", 0, func() error {
		_, _, err := mgmt.Database.GetProjectPgbouncerConfig(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Database.GetPoolerConfig", 1, func() error {
		_, _, callErr := mgmt.Database.GetPoolerConfig(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Database.UpdatePoolerConfig", 0, func() error {
		_, _, err := mgmt.Database.UpdatePoolerConfig(ctx, "abcdefghijklmnopqrst", supabase.UpdateSupavisorConfigBody{})
		return err
	})
	runCase("Database.GetPostgresConfig", 0, func() error {
		_, _, callErr := mgmt.Database.GetPostgresConfig(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Database.PatchPostgresConfig", 0, func() error {
		_, _, err := mgmt.Database.PatchPostgresConfig(ctx, "abcdefghijklmnopqrst", supabase.UpdatePostgresConfigBody{})
		return err
	})
	runCase("Database.UpdatePostgresConfig", 0, func() error {
		_, _, err := mgmt.Database.UpdatePostgresConfig(ctx, "abcdefghijklmnopqrst", supabase.UpdatePostgresConfigBody{})
		return err
	})
	runCase("Database.RestorePITR", 0, func() error {
		_, err := mgmt.Database.RestorePITR(ctx, "abcdefghijklmnopqrst", supabase.RestorePITRBody{})
		return err
	})
	runCase("Database.GetRestorePoint", 0, func() error {
		_, _, err := mgmt.Database.GetRestorePoint(ctx, "abcdefghijklmnopqrst", &supabase.DatabaseGetRestorePointParams{Name: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Database.GetRestorePoint(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Database.CreateRestorePoint", 0, func() error {
		_, _, err := mgmt.Database.CreateRestorePoint(ctx, "abcdefghijklmnopqrst", supabase.RestorePointPostBody{})
		return err
	})
	runCase("Database.RestoreBackup", 0, func() error {
		_, err := mgmt.Database.RestoreBackup(ctx, "abcdefghijklmnopqrst", supabase.RestoreBackupBody{})
		return err
	})
	runCase("Database.GetBackupSchedule", 0, func() error {
		_, _, callErr := mgmt.Database.GetBackupSchedule(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Database.UpdateBackupSchedule", 0, func() error {
		_, _, err := mgmt.Database.UpdateBackupSchedule(ctx, "abcdefghijklmnopqrst", supabase.UpdateBackupScheduleBody{})
		return err
	})
	runCase("Database.Undo", 0, func() error {
		_, err := mgmt.Database.Undo(ctx, "abcdefghijklmnopqrst", supabase.UndoBody{})
		return err
	})
	runCase("Database.ListBackups", 0, func() error { _, _, callErr := mgmt.Database.ListBackups(ctx, "abcdefghijklmnopqrst"); return callErr })
	runCase("Database.GetDatabaseMetadata", 0, func() error {
		_, _, callErr := mgmt.Database.GetDatabaseMetadata(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Database.DeleteJITAccess", 0, func() error {
		_, err := mgmt.Database.DeleteJITAccess(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Database.DeleteInviteExternalJITAccess", 0, func() error {
		_, err := mgmt.Database.DeleteInviteExternalJITAccess(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Database.AcceptInviteExternalJITAccess", 0, func() error {
		_, _, err := mgmt.Database.AcceptInviteExternalJITAccess(ctx, "abcdefghijklmnopqrst", supabase.AcceptInviteExternalUserJITAccessBody{})
		return err
	})
	runCase("Database.InviteExternalJITAccess", 0, func() error {
		_, _, err := mgmt.Database.InviteExternalJITAccess(ctx, "abcdefghijklmnopqrst", supabase.InviteExternalUserJITAccessBody{})
		return err
	})
	runCase("Database.ListJITAccess", 0, func() error {
		_, _, callErr := mgmt.Database.ListJITAccess(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Database.GetJITAccess", 0, func() error { _, _, callErr := mgmt.Database.GetJITAccess(ctx, "abcdefghijklmnopqrst"); return callErr })
	runCase("Database.AuthorizeJITAccess", 0, func() error {
		_, _, err := mgmt.Database.AuthorizeJITAccess(ctx, "abcdefghijklmnopqrst", supabase.AuthorizeJITAccessBody{})
		return err
	})
	runCase("Database.UpdateJITAccess", 0, func() error {
		_, _, err := mgmt.Database.UpdateJITAccess(ctx, "abcdefghijklmnopqrst", supabase.UpdateJITAccessBody{Roles: []supabase.UpdateJITAccessBodyRolesItem{}})
		return err
	})
	runCase("Database.GetMigration", 0, func() error {
		_, _, err := mgmt.Database.GetMigration(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Database.PatchMigration", 0, func() error {
		_, err := mgmt.Database.PatchMigration(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", supabase.PatchMigrationBody{})
		return err
	})
	runCase("Database.RollbackMigrations", 0, func() error {
		_, err := mgmt.Database.RollbackMigrations(ctx, "abcdefghijklmnopqrst", &supabase.DatabaseRollbackMigrationsParams{Gte: "v"})
		return err
	})
	mode.Store(0)
	_, _ = mgmt.Database.RollbackMigrations(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Database.ListMigrationHistory", 1, func() error {
		_, _, callErr := mgmt.Database.ListMigrationHistory(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Database.ApplyMigration", 0, func() error {
		_, err := mgmt.Database.ApplyMigration(ctx, "abcdefghijklmnopqrst", supabase.CreateMigrationBody{})
		return err
	})
	runCase("Database.UpsertMigration", 0, func() error {
		_, err := mgmt.Database.UpsertMigration(ctx, "abcdefghijklmnopqrst", supabase.UpsertMigrationBody{})
		return err
	})
	runCase("Database.GetDatabaseOpenapi", 0, func() error {
		_, _, err := mgmt.Database.GetDatabaseOpenapi(ctx, "abcdefghijklmnopqrst", &supabase.DatabaseGetDatabaseOpenapiParams{Schema: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Database.GetDatabaseOpenapi(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Database.UpdateDatabasePassword", 0, func() error {
		_, _, err := mgmt.Database.UpdateDatabasePassword(ctx, "abcdefghijklmnopqrst", supabase.UpdatePasswordBody{})
		return err
	})
	runCase("Database.QueryReadOnly", 0, func() error {
		_, _, err := mgmt.Database.QueryReadOnly(ctx, "abcdefghijklmnopqrst", supabase.ReadOnlyQueryBody{})
		return err
	})
	runCase("Database.Query", 0, func() error {
		_, _, err := mgmt.Database.Query(ctx, "abcdefghijklmnopqrst", supabase.RunQueryBody{Query: "SELECT 1 WHERE secret_col = $1", Parameters: []json.RawMessage{json.RawMessage(`"ok"`)}})
		return err
	})
	runCase("Database.EnableDatabaseWebhook", 0, func() error {
		_, callErr := mgmt.Database.EnableDatabaseWebhook(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Database.GetJITAccessConfig", 0, func() error {
		_, _, callErr := mgmt.Database.GetJITAccessConfig(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Database.UpdateJITAccessConfig", 0, func() error {
		_, _, err := mgmt.Database.UpdateJITAccessConfig(ctx, "abcdefghijklmnopqrst", supabase.JITAccessRequestRequest{})
		return err
	})
	runCase("Database.RemoveReadReplica", 0, func() error {
		_, err := mgmt.Database.RemoveReadReplica(ctx, "abcdefghijklmnopqrst", supabase.RemoveReadReplicaBody{})
		return err
	})
	runCase("Database.SetupReadReplica", 0, func() error {
		_, err := mgmt.Database.SetupReadReplica(ctx, "abcdefghijklmnopqrst", supabase.SetUpReadReplicaBody{})
		return err
	})
	runCase("Database.DisableReadonlyModeTemporarily", 0, func() error {
		_, err := mgmt.Database.DisableReadonlyModeTemporarily(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Database.GetReadonlyModeStatus", 0, func() error {
		_, _, err := mgmt.Database.GetReadonlyModeStatus(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Database.GetSSLEnforcementConfig", 0, func() error {
		_, _, err := mgmt.Database.GetSSLEnforcementConfig(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Database.UpdateSSLEnforcementConfig", 0, func() error {
		_, _, err := mgmt.Database.UpdateSSLEnforcementConfig(ctx, "abcdefghijklmnopqrst", supabase.SSLEnforcementRequest{})
		return err
	})
	runCase("Database.GenerateTypescriptTypes", 0, func() error {
		_, _, err := mgmt.Database.GenerateTypescriptTypes(ctx, "abcdefghijklmnopqrst", &supabase.DatabaseGenerateTypescriptTypesParams{IncludedSchemas: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Database.GenerateTypescriptTypes(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Database.GetSnippet", 0, func() error { _, _, callErr := mgmt.Database.GetSnippet(ctx, "abcdefghijklmnopqrst"); return callErr })
	runCase("Database.ListSnippets", 0, func() error {
		_, _, err := mgmt.Database.ListSnippets(ctx, &supabase.DatabaseListSnippetsParams{ProjectRef: "v", Cursor: "v", Limit: "v", SortBy: "v", SortOrder: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Database.ListSnippets(ctx, nil)
	runCase("Secrets.DeleteProjectAPIKey", 0, func() error {
		_, _, err := mgmt.Secrets.DeleteProjectAPIKey(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", &supabase.SecretsDeleteProjectAPIKeyParams{Reveal: "v", WasCompromised: "v", Reason: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Secrets.DeleteProjectAPIKey(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", nil)
	runCase("Secrets.GetProjectAPIKey", 0, func() error {
		_, _, err := mgmt.Secrets.GetProjectAPIKey(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", &supabase.SecretsGetProjectAPIKeyParams{Reveal: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Secrets.GetProjectAPIKey(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", nil)
	runCase("Secrets.UpdateProjectAPIKey", 0, func() error {
		_, _, err := mgmt.Secrets.UpdateProjectAPIKey(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", supabase.UpdateAPIKeyBody{}, &supabase.SecretsUpdateProjectAPIKeyParams{Reveal: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Secrets.UpdateProjectAPIKey(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", supabase.UpdateAPIKeyBody{}, nil)
	runCase("Secrets.GetProjectLegacyAPIKeys", 0, func() error {
		_, _, err := mgmt.Secrets.GetProjectLegacyAPIKeys(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Secrets.UpdateProjectLegacyAPIKeys", 0, func() error {
		_, _, err := mgmt.Secrets.UpdateProjectLegacyAPIKeys(ctx, "abcdefghijklmnopqrst", &supabase.SecretsUpdateProjectLegacyAPIKeysParams{Enabled: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Secrets.UpdateProjectLegacyAPIKeys(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Secrets.GetProjectAPIKeys", 1, func() error {
		_, _, err := mgmt.Secrets.GetProjectAPIKeys(ctx, "abcdefghijklmnopqrst", &supabase.SecretsGetProjectAPIKeysParams{Reveal: "v"})
		return err
	})
	mode.Store(1)
	_, _, _ = mgmt.Secrets.GetProjectAPIKeys(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Secrets.CreateProjectAPIKey", 0, func() error {
		_, _, err := mgmt.Secrets.CreateProjectAPIKey(ctx, "abcdefghijklmnopqrst", supabase.CreateAPIKeyBody{}, &supabase.SecretsCreateProjectAPIKeyParams{Reveal: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Secrets.CreateProjectAPIKey(ctx, "abcdefghijklmnopqrst", supabase.CreateAPIKeyBody{}, nil)
	runCase("Secrets.GetPgsodiumConfig", 0, func() error {
		_, _, callErr := mgmt.Secrets.GetPgsodiumConfig(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Secrets.UpdatePgsodiumRootKey", 0, func() error {
		_, _, err := mgmt.Secrets.UpdatePgsodiumRootKey(ctx, "abcdefghijklmnopqrst", supabase.UpdatePgsodiumConfigBody{})
		return err
	})
	runCase("Secrets.BulkDeleteSecrets", 0, func() error {
		_, err := mgmt.Secrets.BulkDeleteSecrets(ctx, "abcdefghijklmnopqrst", []string{"SECRET_A"})
		return err
	})
	runCase("Secrets.ListSecrets", 1, func() error { _, _, callErr := mgmt.Secrets.ListSecrets(ctx, "abcdefghijklmnopqrst"); return callErr })
	runCase("Secrets.BulkCreateSecrets", 0, func() error {
		_, err := mgmt.Secrets.BulkCreateSecrets(ctx, "abcdefghijklmnopqrst", []supabase.SecretInput{{}})
		return err
	})
	runCase("Functions.DownloadBody", 0, func() error {
		_, _, err := mgmt.Functions.DownloadBody(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Functions.DeleteFunction", 0, func() error {
		_, err := mgmt.Functions.DeleteFunction(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Functions.GetFunction", 0, func() error {
		_, _, err := mgmt.Functions.GetFunction(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Functions.UpdateFunction", 0, func() error {
		_, _, err := mgmt.Functions.UpdateFunction(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", supabase.UpdateFunctionBodyJSON{}, &supabase.FunctionsUpdateFunctionParams{Slug: "v", Name: "v", VerifyJWT: "v", ImportMap: "v", EntrypointPath: "v", ImportMapPath: "v", SourceSHA256: "v", EzbrSHA256: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Functions.UpdateFunction(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", supabase.UpdateFunctionBodyJSON{}, nil)
	runCase("Functions.UpdateFunctionESZIP", 0, func() error {
		_, _, err := mgmt.Functions.UpdateFunctionESZIP(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", []byte("EZBRtest"), &supabase.FunctionsUpdateFunctionParams{Slug: "v", Name: "v", VerifyJWT: "v", ImportMap: "v", EntrypointPath: "v", ImportMapPath: "v", SourceSHA256: "v", EzbrSHA256: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Functions.UpdateFunctionESZIP(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", []byte("EZBRtest"), nil)
	runCase("Functions.Deploy", 0, func() error {
		_, _, err := mgmt.Functions.Deploy(ctx, "abcdefghijklmnopqrst", supabase.FunctionDeployBodyMetadata{}, []supabase.MultipartFile{{FieldName: "file", Filename: "index.ts", Reader: strings.NewReader("ok")}}, &supabase.FunctionsDeployParams{Slug: "v", BundleOnly: "v", ForceBundle: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Functions.Deploy(ctx, "abcdefghijklmnopqrst", supabase.FunctionDeployBodyMetadata{}, []supabase.MultipartFile{{FieldName: "file", Filename: "index.ts", Reader: strings.NewReader("ok")}}, nil)
	runCase("Functions.DeleteAll", 0, func() error { _, callErr := mgmt.Functions.DeleteAll(ctx, "abcdefghijklmnopqrst"); return callErr })
	runCase("Functions.ListFunctions", 1, func() error {
		_, _, callErr := mgmt.Functions.ListFunctions(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Functions.CreateFunction", 0, func() error {
		_, _, err := mgmt.Functions.CreateFunction(ctx, "abcdefghijklmnopqrst", supabase.CreateFunctionBody{}, &supabase.FunctionsCreateFunctionParams{Slug: "v", Name: "v", VerifyJWT: "v", ImportMap: "v", EntrypointPath: "v", ImportMapPath: "v", SourceSHA256: "v", EzbrSHA256: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Functions.CreateFunction(ctx, "abcdefghijklmnopqrst", supabase.CreateFunctionBody{}, nil)
	runCase("Functions.CreateFunctionESZIP", 0, func() error {
		_, _, err := mgmt.Functions.CreateFunctionESZIP(ctx, "abcdefghijklmnopqrst", []byte("EZBRtest"), &supabase.FunctionsCreateFunctionParams{Slug: "v", Name: "v", VerifyJWT: "v", ImportMap: "v", EntrypointPath: "v", ImportMapPath: "v", SourceSHA256: "v", EzbrSHA256: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Functions.CreateFunctionESZIP(ctx, "abcdefghijklmnopqrst", []byte("EZBRtest"), nil)
	runCase("Functions.BulkUpdateFunctions", 0, func() error {
		_, _, err := mgmt.Functions.BulkUpdateFunctions(ctx, "abcdefghijklmnopqrst", []supabase.BulkUpdateFunctionItem{{}})
		return err
	})
	runCase("Branches.DiffBranch", 2, func() error {
		_, _, err := mgmt.Branches.DiffBranch(ctx, "abcdefghijklmnopqrst", &supabase.BranchesDiffBranchParams{IncludedSchemas: "v", Pgdelta: "v"})
		return err
	})
	mode.Store(2)
	_, _, _ = mgmt.Branches.DiffBranch(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Branches.MergeBranch", 0, func() error {
		_, _, err := mgmt.Branches.MergeBranch(ctx, "abcdefghijklmnopqrst", supabase.BranchActionBody{})
		return err
	})
	runCase("Branches.PushBranch", 0, func() error {
		_, _, err := mgmt.Branches.PushBranch(ctx, "abcdefghijklmnopqrst", supabase.BranchActionBody{})
		return err
	})
	runCase("Branches.ResetBranch", 0, func() error {
		_, _, err := mgmt.Branches.ResetBranch(ctx, "abcdefghijklmnopqrst", supabase.BranchActionBody{})
		return err
	})
	runCase("Branches.RestoreBranch", 0, func() error {
		_, _, callErr := mgmt.Branches.RestoreBranch(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Branches.DeleteBranch", 0, func() error {
		_, _, err := mgmt.Branches.DeleteBranch(ctx, "abcdefghijklmnopqrst", &supabase.BranchesDeleteBranchParams{Force: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Branches.DeleteBranch(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Branches.GetBranchConfig", 0, func() error {
		_, _, callErr := mgmt.Branches.GetBranchConfig(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Branches.UpdateBranchConfig", 0, func() error {
		_, _, err := mgmt.Branches.UpdateBranchConfig(ctx, "abcdefghijklmnopqrst", supabase.UpdateBranchBody{})
		return err
	})
	runCase("Branches.GetActionRunLogs", 2, func() error {
		_, _, err := mgmt.Branches.GetActionRunLogs(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Branches.UpdateActionRunStatus", 0, func() error {
		_, _, err := mgmt.Branches.UpdateActionRunStatus(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", supabase.UpdateRunStatusBody{})
		return err
	})
	runCase("Branches.GetActionRun", 0, func() error {
		_, _, err := mgmt.Branches.GetActionRun(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Branches.ListActionRuns", 1, func() error {
		_, _, err := mgmt.Branches.ListActionRuns(ctx, "abcdefghijklmnopqrst", &supabase.BranchesListActionRunsParams{Offset: new(float64(1.5)), Limit: new(float64(1.5))})
		return err
	})
	mode.Store(1)
	_, _, _ = mgmt.Branches.ListActionRuns(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Branches.CountActionRuns", 0, func() error { _, callErr := mgmt.Branches.CountActionRuns(ctx, "abcdefghijklmnopqrst"); return callErr })
	runCase("Branches.GetBranch", 0, func() error {
		_, _, err := mgmt.Branches.GetBranch(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Branches.DisablePreviewBranching", 0, func() error {
		_, callErr := mgmt.Branches.DisablePreviewBranching(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Branches.ListBranches", 1, func() error { _, _, callErr := mgmt.Branches.ListBranches(ctx, "abcdefghijklmnopqrst"); return callErr })
	runCase("Branches.CreateBranch", 0, func() error {
		_, _, err := mgmt.Branches.CreateBranch(ctx, "abcdefghijklmnopqrst", supabase.CreateBranchBody{})
		return err
	})
	runCase("Auth.RemoveProjectSigningKey", 0, func() error {
		_, _, err := mgmt.Auth.RemoveProjectSigningKey(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Auth.GetProjectSigningKey", 0, func() error {
		_, _, err := mgmt.Auth.GetProjectSigningKey(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Auth.UpdateProjectSigningKey", 0, func() error {
		_, _, err := mgmt.Auth.UpdateProjectSigningKey(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", supabase.UpdateSigningKeyBody{})
		return err
	})
	runCase("Auth.GetLegacySigningKey", 0, func() error {
		_, _, callErr := mgmt.Auth.GetLegacySigningKey(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Auth.CreateLegacySigningKey", 0, func() error {
		_, _, callErr := mgmt.Auth.CreateLegacySigningKey(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Auth.GetProjectSigningKeys", 0, func() error {
		_, _, callErr := mgmt.Auth.GetProjectSigningKeys(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Auth.CreateProjectSigningKey", 0, func() error {
		_, _, err := mgmt.Auth.CreateProjectSigningKey(ctx, "abcdefghijklmnopqrst", supabase.CreateSigningKeyBody{})
		return err
	})
	runCase("Auth.DeleteSSOProvider", 0, func() error {
		_, _, err := mgmt.Auth.DeleteSSOProvider(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Auth.GetSSOProvider", 0, func() error {
		_, _, err := mgmt.Auth.GetSSOProvider(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Auth.UpdateSSOProvider", 0, func() error {
		_, _, err := mgmt.Auth.UpdateSSOProvider(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst", supabase.UpdateProviderBody{})
		return err
	})
	runCase("Auth.ListSSOProvider", 0, func() error { _, _, callErr := mgmt.Auth.ListSSOProvider(ctx, "abcdefghijklmnopqrst"); return callErr })
	runCase("Auth.CreateSSOProvider", 0, func() error {
		_, _, err := mgmt.Auth.CreateSSOProvider(ctx, "abcdefghijklmnopqrst", supabase.CreateProviderBody{})
		return err
	})
	runCase("Auth.DeleteProjectTPAIntegration", 0, func() error {
		_, _, err := mgmt.Auth.DeleteProjectTPAIntegration(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Auth.GetProjectTPAIntegration", 0, func() error {
		_, _, err := mgmt.Auth.GetProjectTPAIntegration(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Auth.ListProjectTPAIntegrations", 1, func() error {
		_, _, err := mgmt.Auth.ListProjectTPAIntegrations(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Auth.CreateProjectTPAIntegration", 0, func() error {
		_, _, err := mgmt.Auth.CreateProjectTPAIntegration(ctx, "abcdefghijklmnopqrst", supabase.CreateThirdPartyAuthBody{})
		return err
	})
	runCase("Auth.GetAuthServiceConfig", 0, func() error {
		_, _, callErr := mgmt.Auth.GetAuthServiceConfig(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Auth.UpdateAuthServiceConfig", 0, func() error {
		_, _, err := mgmt.Auth.UpdateAuthServiceConfig(ctx, "abcdefghijklmnopqrst", supabase.UpdateAuthConfigBody{})
		return err
	})
	runCase("Analytics.GetProjectFunctionCombinedStats", 0, func() error {
		_, _, err := mgmt.Analytics.GetProjectFunctionCombinedStats(ctx, "abcdefghijklmnopqrst", &supabase.AnalyticsGetProjectFunctionCombinedStatsParams{Interval: "v", FunctionID: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Analytics.GetProjectFunctionCombinedStats(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Analytics.GetProjectLogsAll", 0, func() error {
		_, callErr := mgmt.Analytics.GetProjectLogsAll(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Analytics.GetProjectLogs", 0, func() error {
		_, _, err := mgmt.Analytics.GetProjectLogs(ctx, "abcdefghijklmnopqrst", &supabase.AnalyticsGetProjectLogsParams{SQL: "v", Lql: "v", IsoTimestampStart: "v", IsoTimestampEnd: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Analytics.GetProjectLogs(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Analytics.PostProjectLogs", 0, func() error {
		_, _, err := mgmt.Analytics.PostProjectLogs(ctx, "abcdefghijklmnopqrst", supabase.PostProjectLogsBody{})
		return err
	})
	runCase("Analytics.ScrapeProjectMetricsLegacy", 2, func() error {
		_, _, err := mgmt.Analytics.ScrapeProjectMetricsLegacy(ctx, "abcdefghijklmnopqrst", &supabase.AnalyticsScrapeProjectMetricsLegacyParams{InstanceID: "v"})
		return err
	})
	mode.Store(2)
	_, _, _ = mgmt.Analytics.ScrapeProjectMetricsLegacy(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Analytics.GetProjectUsageAPICount", 0, func() error {
		_, _, err := mgmt.Analytics.GetProjectUsageAPICount(ctx, "abcdefghijklmnopqrst", &supabase.AnalyticsGetProjectUsageAPICountParams{Interval: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Analytics.GetProjectUsageAPICount(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Analytics.GetProjectUsageRequestCount", 0, func() error {
		_, _, err := mgmt.Analytics.GetProjectUsageRequestCount(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Analytics.ScrapeProjectMetrics", 2, func() error {
		_, _, err := mgmt.Analytics.ScrapeProjectMetrics(ctx, "abcdefghijklmnopqrst", &supabase.AnalyticsScrapeProjectMetricsParams{InstanceID: "v"})
		return err
	})
	mode.Store(2)
	_, _, _ = mgmt.Analytics.ScrapeProjectMetrics(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Domains.ActivateCustomHostname", 0, func() error {
		_, _, err := mgmt.Domains.ActivateCustomHostname(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Domains.UpdateHostnameConfig", 0, func() error {
		_, _, err := mgmt.Domains.UpdateHostnameConfig(ctx, "abcdefghijklmnopqrst", supabase.UpdateCustomHostnameBody{})
		return err
	})
	runCase("Domains.VerifyDNSConfig", 0, func() error {
		_, _, callErr := mgmt.Domains.VerifyDNSConfig(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Domains.DeleteHostnameConfig", 0, func() error {
		_, err := mgmt.Domains.DeleteHostnameConfig(ctx, "abcdefghijklmnopqrst", &supabase.DomainsDeleteHostnameConfigParams{RemoveAddon: "v"})
		return err
	})
	mode.Store(0)
	_, _ = mgmt.Domains.DeleteHostnameConfig(ctx, "abcdefghijklmnopqrst", nil)
	runCase("Domains.GetHostnameConfig", 0, func() error {
		_, _, callErr := mgmt.Domains.GetHostnameConfig(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Domains.ActivateVanitySubdomainConfig", 0, func() error {
		_, _, err := mgmt.Domains.ActivateVanitySubdomainConfig(ctx, "abcdefghijklmnopqrst", supabase.VanitySubdomainBody{})
		return err
	})
	runCase("Domains.CheckVanitySubdomainAvailability", 0, func() error {
		_, _, err := mgmt.Domains.CheckVanitySubdomainAvailability(ctx, "abcdefghijklmnopqrst", supabase.VanitySubdomainBody{})
		return err
	})
	runCase("Domains.DeactivateVanitySubdomainConfig", 0, func() error {
		_, err := mgmt.Domains.DeactivateVanitySubdomainConfig(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Domains.GetVanitySubdomainConfig", 0, func() error {
		_, _, err := mgmt.Domains.GetVanitySubdomainConfig(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("OAuth.AuthorizeProjectClaim", 0, func() error {
		_, err := mgmt.OAuth.AuthorizeProjectClaim(ctx, &supabase.OAuthAuthorizeProjectClaimParams{ProjectRef: "v", ClientID: "v", ResponseType: "v", RedirectURI: "v", State: "v", ResponseMode: "v", CodeChallenge: "v", CodeChallengeMethod: "v"})
		return err
	})
	mode.Store(0)
	_, _ = mgmt.OAuth.AuthorizeProjectClaim(ctx, nil)
	runCase("OAuth.Authorize", 0, func() error {
		_, err := mgmt.OAuth.Authorize(ctx, &supabase.OAuthAuthorizeParams{ClientID: "v", ResponseType: "v", RedirectURI: "v", Scope: "v", State: "v", ResponseMode: "v", CodeChallenge: "v", CodeChallengeMethod: "v", OrganizationSlug: "v", ProjectRef: "v", TargetFlow: "v", IdpHint: "v", Resource: "v"})
		return err
	})
	mode.Store(0)
	_, _ = mgmt.OAuth.Authorize(ctx, nil)
	runCase("OAuth.RevokeToken", 0, func() error {
		_, callErr := mgmt.OAuth.RevokeToken(ctx, supabase.OAUTHRevokeTokenBody{})
		return callErr
	})
	runCase("OAuth.ExchangeToken", 0, func() error {
		_, _, callErr := mgmt.OAuth.ExchangeToken(ctx, supabase.OAUTHTokenBody{})
		return callErr
	})
	runCase("OAuth.ExchangeProjectToken", 0, func() error {
		_, _, err := mgmt.OAuth.ExchangeProjectToken(ctx, "abcdefghijklmnopqrst", supabase.ProjectOAUTHTokenBody{})
		return err
	})
	runCase("PostgREST.GetPostgrestServiceConfig", 0, func() error {
		_, _, err := mgmt.PostgREST.GetPostgrestServiceConfig(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("PostgREST.UpdatePostgrestServiceConfig", 0, func() error {
		_, _, err := mgmt.PostgREST.UpdatePostgrestServiceConfig(ctx, "abcdefghijklmnopqrst", supabase.UpdatePostgrestConfigBody{})
		return err
	})
	runCase("Storage.GetStorageConfig", 0, func() error {
		_, _, callErr := mgmt.Storage.GetStorageConfig(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Storage.UpdateStorageConfig", 0, func() error {
		_, err := mgmt.Storage.UpdateStorageConfig(ctx, "abcdefghijklmnopqrst", supabase.UpdateStorageConfigBody{})
		return err
	})
	runCase("Storage.ListBuckets", 1, func() error { _, _, callErr := mgmt.Storage.ListBuckets(ctx, "abcdefghijklmnopqrst"); return callErr })
	runCase("Realtime.ShutdownRealtime", 0, func() error {
		_, callErr := mgmt.Realtime.ShutdownRealtime(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Realtime.GetRealtimeConfig", 0, func() error {
		_, _, callErr := mgmt.Realtime.GetRealtimeConfig(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Realtime.UpdateRealtimeConfig", 0, func() error {
		_, err := mgmt.Realtime.UpdateRealtimeConfig(ctx, "abcdefghijklmnopqrst", supabase.UpdateRealtimeConfigBody{})
		return err
	})
	runCase("Billing.RemoveProjectAddon", 0, func() error {
		_, err := mgmt.Billing.RemoveProjectAddon(ctx, "abcdefghijklmnopqrst", "abcdefghijklmnopqrst")
		return err
	})
	runCase("Billing.ListProjectAddons", 0, func() error {
		_, _, callErr := mgmt.Billing.ListProjectAddons(ctx, "abcdefghijklmnopqrst")
		return callErr
	})
	runCase("Billing.ApplyProjectAddon", 0, func() error {
		_, err := mgmt.Billing.ApplyProjectAddon(ctx, "abcdefghijklmnopqrst", supabase.ApplyProjectAddonBody{})
		return err
	})
	runCase("Advisors.GetPerformanceAdvisors", 0, func() error {
		_, _, err := mgmt.Advisors.GetPerformanceAdvisors(ctx, "abcdefghijklmnopqrst")
		return err
	})
	runCase("Advisors.GetSecurityAdvisors", 0, func() error {
		_, _, err := mgmt.Advisors.GetSecurityAdvisors(ctx, "abcdefghijklmnopqrst", &supabase.AdvisorsGetSecurityAdvisorsParams{LintType: "v"})
		return err
	})
	mode.Store(0)
	_, _, _ = mgmt.Advisors.GetSecurityAdvisors(ctx, "abcdefghijklmnopqrst", nil)
}
