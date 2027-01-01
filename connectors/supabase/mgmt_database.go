package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// DatabaseService provides Database operations on the Supabase Management API.
type DatabaseService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// DatabaseGetRestorePointParams holds query parameters for [DatabaseService.GetRestorePoint].
type DatabaseGetRestorePointParams struct {
	// Name sets the "name" query parameter.
	Name string
}

// toValues converts p into URL query values.
func (p *DatabaseGetRestorePointParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Name != "" {
		q.Set("name", p.Name)
	}
	return q
}

// DatabaseRollbackMigrationsParams holds query parameters for [DatabaseService.RollbackMigrations].
type DatabaseRollbackMigrationsParams struct {
	// Gte sets the "gte" query parameter: Rollback migrations greater or equal to this version.
	Gte string
}

// toValues converts p into URL query values.
func (p *DatabaseRollbackMigrationsParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Gte != "" {
		q.Set("gte", p.Gte)
	}
	return q
}

// DatabaseGetDatabaseOpenapiParams holds query parameters for [DatabaseService.GetDatabaseOpenapi].
type DatabaseGetDatabaseOpenapiParams struct {
	// Schema sets the "schema" query parameter: The database schema to generate the OpenAPI spec for.
	Schema string
}

// toValues converts p into URL query values.
func (p *DatabaseGetDatabaseOpenapiParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Schema != "" {
		q.Set("schema", p.Schema)
	}
	return q
}

// DatabaseGenerateTypescriptTypesParams holds query parameters for [DatabaseService.GenerateTypescriptTypes].
type DatabaseGenerateTypescriptTypesParams struct {
	// IncludedSchemas sets the "included_schemas" query parameter.
	IncludedSchemas string
}

// toValues converts p into URL query values.
func (p *DatabaseGenerateTypescriptTypesParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.IncludedSchemas != "" {
		q.Set("included_schemas", p.IncludedSchemas)
	}
	return q
}

// DatabaseListSnippetsParams holds query parameters for [DatabaseService.ListSnippets].
type DatabaseListSnippetsParams struct {
	// ProjectRef sets the "project_ref" query parameter: Project ref.
	ProjectRef string
	// Cursor sets the "cursor" query parameter.
	Cursor string
	// Limit sets the "limit" query parameter.
	Limit string
	// SortBy sets the "sort_by" query parameter.
	SortBy string
	// SortOrder sets the "sort_order" query parameter.
	SortOrder string
}

// toValues converts p into URL query values.
func (p *DatabaseListSnippetsParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.ProjectRef != "" {
		q.Set("project_ref", p.ProjectRef)
	}
	if p.Cursor != "" {
		q.Set("cursor", p.Cursor)
	}
	if p.Limit != "" {
		q.Set("limit", p.Limit)
	}
	if p.SortBy != "" {
		q.Set("sort_by", p.SortBy)
	}
	if p.SortOrder != "" {
		q.Set("sort_order", p.SortOrder)
	}
	return q
}

// DeleteLoginRoles calls DELETE /v1/projects/{ref}/cli/login-role: Delete existing login roles used by CLI.
func (s *DatabaseService) DeleteLoginRoles(ctx context.Context, ref string) (*DeleteRolesResponse, *Response, error) {
	var out DeleteRolesResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "cli", "login-role"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// CreateLoginRole calls POST /v1/projects/{ref}/cli/login-role: Create a login role for CLI with temporary password.
func (s *DatabaseService) CreateLoginRole(ctx context.Context, ref string, body CreateRoleBody) (*CreateRoleResponse, *Response, error) {
	var out CreateRoleResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "cli", "login-role"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProjectPgbouncerConfig calls GET /v1/projects/{ref}/config/database/pgbouncer: Get project's pgbouncer config.
func (s *DatabaseService) GetProjectPgbouncerConfig(ctx context.Context, ref string) (*PgbouncerConfigResponse, *Response, error) {
	var out PgbouncerConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "database", "pgbouncer"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetPoolerConfig calls GET /v1/projects/{ref}/config/database/pooler: Gets project's supavisor config.
func (s *DatabaseService) GetPoolerConfig(ctx context.Context, ref string) ([]SupavisorConfigResponse, *Response, error) {
	var out []SupavisorConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "database", "pooler"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// UpdatePoolerConfig calls PATCH /v1/projects/{ref}/config/database/pooler: Updates project's supavisor config.
func (s *DatabaseService) UpdatePoolerConfig(ctx context.Context, ref string, body UpdateSupavisorConfigBody) (*UpdateSupavisorConfigResponse, *Response, error) {
	var out UpdateSupavisorConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "config", "database", "pooler"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetPostgresConfig calls GET /v1/projects/{ref}/config/database/postgres: Gets project's Postgres config.
func (s *DatabaseService) GetPostgresConfig(ctx context.Context, ref string) (*PostgresConfigResponse, *Response, error) {
	var out PostgresConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "database", "postgres"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// PatchPostgresConfig calls PATCH /v1/projects/{ref}/config/database/postgres: Partially updates project's Postgres config.
func (s *DatabaseService) PatchPostgresConfig(ctx context.Context, ref string, body UpdatePostgresConfigBody) (*PostgresConfigResponse, *Response, error) {
	var out PostgresConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "config", "database", "postgres"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdatePostgresConfig calls PUT /v1/projects/{ref}/config/database/postgres: Updates project's Postgres config.
func (s *DatabaseService) UpdatePostgresConfig(ctx context.Context, ref string, body UpdatePostgresConfigBody) (*PostgresConfigResponse, *Response, error) {
	var out PostgresConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"v1", "projects", ref, "config", "database", "postgres"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// RestorePITR calls POST /v1/projects/{ref}/database/backups/restore-pitr: Restores a PITR backup for a database.
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
func (s *DatabaseService) RestorePITR(ctx context.Context, ref string, body RestorePITRBody) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "database", "backups", "restore-pitr"},
		body:         body,
	}, nil)
}

// GetRestorePoint calls GET /v1/projects/{ref}/database/backups/restore-point: Get restore points for project.
func (s *DatabaseService) GetRestorePoint(ctx context.Context, ref string, params *DatabaseGetRestorePointParams) (*RestorePointResponse, *Response, error) {
	var out RestorePointResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "database", "backups", "restore-point"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// CreateRestorePoint calls POST /v1/projects/{ref}/database/backups/restore-point: Initiates a creation of a restore point for a database.
func (s *DatabaseService) CreateRestorePoint(ctx context.Context, ref string, body RestorePointPostBody) (*RestorePointResponse, *Response, error) {
	var out RestorePointResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "database", "backups", "restore-point"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// RestoreBackup calls POST /v1/projects/{ref}/database/backups/restore: Restores a physical backup for a database.
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
func (s *DatabaseService) RestoreBackup(ctx context.Context, ref string, body RestoreBackupBody) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "database", "backups", "restore"},
		body:         body,
	}, nil)
}

// GetBackupSchedule calls GET /v1/projects/{ref}/database/backups/schedule: Gets the backup schedule for a project.
func (s *DatabaseService) GetBackupSchedule(ctx context.Context, ref string) (*BackupScheduleResponse, *Response, error) {
	var out BackupScheduleResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "database", "backups", "schedule"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateBackupSchedule calls PATCH /v1/projects/{ref}/database/backups/schedule: Updates the backup schedule time for a project.
func (s *DatabaseService) UpdateBackupSchedule(ctx context.Context, ref string, body UpdateBackupScheduleBody) (*BackupScheduleResponse, *Response, error) {
	var out BackupScheduleResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "database", "backups", "schedule"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Undo calls POST /v1/projects/{ref}/database/backups/undo: Initiates an undo to a given restore point.
func (s *DatabaseService) Undo(ctx context.Context, ref string, body UndoBody) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "database", "backups", "undo"},
		body:         body,
	}, nil)
}

// ListBackups calls GET /v1/projects/{ref}/database/backups: Lists all backups.
func (s *DatabaseService) ListBackups(ctx context.Context, ref string) (*BackupsResponse, *Response, error) {
	var out BackupsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "database", "backups"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetDatabaseMetadata calls GET /v1/projects/{ref}/database/context: Gets database metadata for the given project..
func (s *DatabaseService) GetDatabaseMetadata(ctx context.Context, ref string) (*GetProjectDBMetadataResponse, *Response, error) {
	var out GetProjectDBMetadataResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "database", "context"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteJITAccess calls DELETE /v1/projects/{ref}/database/jit/{user_id}: Delete JIT access by user-id.
func (s *DatabaseService) DeleteJITAccess(ctx context.Context, ref string, userID string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "database", "jit", userID},
	}, nil)
}

// DeleteInviteExternalJITAccess calls DELETE /v1/projects/{ref}/database/jit/invite/{invite_id}: Deletes the invite for an external user to a database for JIT access.
func (s *DatabaseService) DeleteInviteExternalJITAccess(ctx context.Context, ref string, inviteID string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "database", "jit", "invite", inviteID},
	}, nil)
}

// AcceptInviteExternalJITAccess calls POST /v1/projects/{ref}/database/jit/invite/accept: Accepts invitation for JIT database access.
func (s *DatabaseService) AcceptInviteExternalJITAccess(ctx context.Context, ref string, body AcceptInviteExternalUserJITAccessBody) (*JITAccessResponse, *Response, error) {
	var out JITAccessResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "database", "jit", "invite", "accept"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// InviteExternalJITAccess calls POST /v1/projects/{ref}/database/jit/invite: Invites an external user to a database for JIT access.
func (s *DatabaseService) InviteExternalJITAccess(ctx context.Context, ref string, body InviteExternalUserJITAccessBody) (*InviteExternalUserJITResponse, *Response, error) {
	var out InviteExternalUserJITResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "database", "jit", "invite"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListJITAccess calls GET /v1/projects/{ref}/database/jit/list: List all user-id to role mappings for JIT access.
func (s *DatabaseService) ListJITAccess(ctx context.Context, ref string) (*JITListAccessResponse, *Response, error) {
	var out JITListAccessResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "database", "jit", "list"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetJITAccess calls GET /v1/projects/{ref}/database/jit: Get user-id to role mappings for JIT access.
func (s *DatabaseService) GetJITAccess(ctx context.Context, ref string) (*JITAccessResponse, *Response, error) {
	var out JITAccessResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "database", "jit"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// AuthorizeJITAccess calls POST /v1/projects/{ref}/database/jit: Authorize user-id to role mappings for JIT access.
func (s *DatabaseService) AuthorizeJITAccess(ctx context.Context, ref string, body AuthorizeJITAccessBody) (*JITAuthorizeAccessResponse, *Response, error) {
	var out JITAuthorizeAccessResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "database", "jit"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateJITAccess calls PUT /v1/projects/{ref}/database/jit: Updates a user mapping for JIT access.
func (s *DatabaseService) UpdateJITAccess(ctx context.Context, ref string, body UpdateJITAccessBody) (*JITAccessResponse, *Response, error) {
	if body.Roles == nil {
		return nil, nil, errors.New("supabase: roles must be set for UpdateJITAccess (pass [] explicitly to clear roles)")
	}
	var out JITAccessResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"v1", "projects", ref, "database", "jit"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetMigration calls GET /v1/projects/{ref}/database/migrations/{version}: Fetch an existing entry from migration history.
func (s *DatabaseService) GetMigration(ctx context.Context, ref string, version string) (*GetMigrationResponse, *Response, error) {
	var out GetMigrationResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "database", "migrations", version},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// PatchMigration calls PATCH /v1/projects/{ref}/database/migrations/{version}: Patch an existing entry in migration history.
func (s *DatabaseService) PatchMigration(ctx context.Context, ref string, version string, body PatchMigrationBody) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "database", "migrations", version},
		body:         body,
	}, nil)
}

// RollbackMigrations calls DELETE /v1/projects/{ref}/database/migrations: Rollback database migrations and remove them from history table.
func (s *DatabaseService) RollbackMigrations(ctx context.Context, ref string, params *DatabaseRollbackMigrationsParams) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "database", "migrations"},
		query:        params.toValues(),
	}, nil)
}

// ListMigrationHistory calls GET /v1/projects/{ref}/database/migrations: List applied migration versions.
func (s *DatabaseService) ListMigrationHistory(ctx context.Context, ref string) ([]Migration, *Response, error) {
	var out []Migration
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "database", "migrations"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// ApplyMigration calls POST /v1/projects/{ref}/database/migrations: Apply a database migration.
func (s *DatabaseService) ApplyMigration(ctx context.Context, ref string, body CreateMigrationBody) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:         http.MethodPost,
		pathSegments:   []string{"v1", "projects", ref, "database", "migrations"},
		body:           body,
		redactedValues: extractSQLRedactions(body.Query, nil),
	}, nil)
}

// UpsertMigration calls PUT /v1/projects/{ref}/database/migrations: Upsert a database migration without applying.
func (s *DatabaseService) UpsertMigration(ctx context.Context, ref string, body UpsertMigrationBody) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:         http.MethodPut,
		pathSegments:   []string{"v1", "projects", ref, "database", "migrations"},
		body:           body,
		redactedValues: extractSQLRedactions(body.Query, nil),
	}, nil)
}

// GetDatabaseOpenapi calls GET /v1/projects/{ref}/database/openapi: Get PostgREST OpenAPI spec.
func (s *DatabaseService) GetDatabaseOpenapi(ctx context.Context, ref string, params *DatabaseGetDatabaseOpenapiParams) (json.RawMessage, *Response, error) {
	var out json.RawMessage
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "database", "openapi"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// UpdateDatabasePassword calls PATCH /v1/projects/{ref}/database/password: Updates the database password.
func (s *DatabaseService) UpdateDatabasePassword(ctx context.Context, ref string, body UpdatePasswordBody) (*UpdatePasswordResponse, *Response, error) {
	var out UpdatePasswordResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "database", "password"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// QueryReadOnly calls POST /v1/projects/{ref}/database/query/read-only: Run a sql query as supabase_read_only_user.
//
// The caller's SQL query and parameter values (>= 3 characters) are never
// included in logs or error messages, and are redacted if echoed back by the
// server. Prefer passing dynamic values in body.Parameters instead of
// interpolating them into body.Query.
func (s *DatabaseService) QueryReadOnly(ctx context.Context, ref string, body ReadOnlyQueryBody) (json.RawMessage, *Response, error) {
	var out json.RawMessage
	resp, err := s.tr.doRaw(ctx, requestOptions{
		method:         http.MethodPost,
		pathSegments:   []string{"v1", "projects", ref, "database", "query", "read-only"},
		body:           body,
		accept:         "application/json",
		redactedValues: extractSQLRedactions(body.Query, body.Parameters),
	}, func(status int, raw []byte) error {
		if status == http.StatusNoContent || len(bytes.TrimSpace(raw)) == 0 {
			return errors.New("supabase: unexpected empty response body")
		}
		if err := decodeJSON(bytes.NewReader(raw), &out); err != nil {
			return fmt.Errorf("supabase: decode response body: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Query calls POST /v1/projects/{ref}/database/query: Run sql query.
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
//
// The caller's SQL query and parameter values (>= 3 characters) are never
// included in logs or error messages, and are redacted if echoed back by the
// server. Prefer passing dynamic values in body.Parameters instead of
// interpolating them into body.Query.
func (s *DatabaseService) Query(ctx context.Context, ref string, body RunQueryBody) (json.RawMessage, *Response, error) {
	var out json.RawMessage
	resp, err := s.tr.do(ctx, requestOptions{
		method:         http.MethodPost,
		pathSegments:   []string{"v1", "projects", ref, "database", "query"},
		body:           body,
		accept:         "application/json",
		redactedValues: extractSQLRedactions(body.Query, body.Parameters),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// EnableDatabaseWebhook calls POST /v1/projects/{ref}/database/webhooks/enable: Enables Database Webhooks on the project.
func (s *DatabaseService) EnableDatabaseWebhook(ctx context.Context, ref string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "database", "webhooks", "enable"},
	}, nil)
}

// GetJITAccessConfig calls GET /v1/projects/{ref}/jit-access: Get project's temporary access configuration.
func (s *DatabaseService) GetJITAccessConfig(ctx context.Context, ref string) (*JitAccessConfigResponse, *Response, error) {
	var out JitAccessConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "jit-access"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateJITAccessConfig calls PUT /v1/projects/{ref}/jit-access: Update project's temporary access configuration.
func (s *DatabaseService) UpdateJITAccessConfig(ctx context.Context, ref string, body JITAccessRequestRequest) (*JitAccessConfigResponse, *Response, error) {
	var out JitAccessConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"v1", "projects", ref, "jit-access"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// RemoveReadReplica calls POST /v1/projects/{ref}/read-replicas/remove: Remove a read replica.
func (s *DatabaseService) RemoveReadReplica(ctx context.Context, ref string, body RemoveReadReplicaBody) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "read-replicas", "remove"},
		body:         body,
	}, nil)
}

// SetupReadReplica calls POST /v1/projects/{ref}/read-replicas/setup: Set up a read replica.
func (s *DatabaseService) SetupReadReplica(ctx context.Context, ref string, body SetUpReadReplicaBody) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "read-replicas", "setup"},
		body:         body,
	}, nil)
}

// DisableReadonlyModeTemporarily calls POST /v1/projects/{ref}/readonly/temporary-disable: Disables project's readonly mode for the next 15 minutes.
func (s *DatabaseService) DisableReadonlyModeTemporarily(ctx context.Context, ref string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "readonly", "temporary-disable"},
	}, nil)
}

// GetReadonlyModeStatus calls GET /v1/projects/{ref}/readonly: Returns project's readonly mode status.
func (s *DatabaseService) GetReadonlyModeStatus(ctx context.Context, ref string) (*ReadOnlyStatusResponse, *Response, error) {
	var out ReadOnlyStatusResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "readonly"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetSSLEnforcementConfig calls GET /v1/projects/{ref}/ssl-enforcement: Get project's SSL enforcement configuration..
func (s *DatabaseService) GetSSLEnforcementConfig(ctx context.Context, ref string) (*SSLEnforcementResponse, *Response, error) {
	var out SSLEnforcementResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "ssl-enforcement"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateSSLEnforcementConfig calls PUT /v1/projects/{ref}/ssl-enforcement: Update project's SSL enforcement configuration..
func (s *DatabaseService) UpdateSSLEnforcementConfig(ctx context.Context, ref string, body SSLEnforcementRequest) (*SSLEnforcementResponse, *Response, error) {
	var out SSLEnforcementResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"v1", "projects", ref, "ssl-enforcement"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GenerateTypescriptTypes calls GET /v1/projects/{ref}/types/typescript: Generate TypeScript types.
func (s *DatabaseService) GenerateTypescriptTypes(ctx context.Context, ref string, params *DatabaseGenerateTypescriptTypesParams) (*TypescriptResponse, *Response, error) {
	var out TypescriptResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "types", "typescript"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetSnippet calls GET /v1/snippets/{id}: Gets a specific SQL snippet.
func (s *DatabaseService) GetSnippet(ctx context.Context, iD string) (*SnippetResponse, *Response, error) {
	var out SnippetResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "snippets", iD},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListSnippets calls GET /v1/snippets: Lists SQL snippets for the logged in user.
func (s *DatabaseService) ListSnippets(ctx context.Context, params *DatabaseListSnippetsParams) (*SnippetList, *Response, error) {
	var out SnippetList
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "snippets"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
