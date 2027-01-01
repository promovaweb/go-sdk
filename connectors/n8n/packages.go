package n8n

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// PackagesService provides n8n package export and import operations
// (/n8n-packages/export, /n8n-packages/import, /n8n-packages/import-selection).
type PackagesService struct {
	// client is the owning SDK client.
	client *Client
}

// PackageExportRequest holds parameters for [PackagesService.Export].
type PackageExportRequest struct {
	// WorkflowIDs lists workflow IDs to export.
	WorkflowIDs []string `json:"workflowIds,omitempty"`
	// AgentIDs lists agent IDs to export.
	AgentIDs []string `json:"agentIds,omitempty"`
	// FolderIDs lists folder IDs to export.
	FolderIDs []string `json:"folderIds,omitempty"`
	// ProjectIDs lists project IDs to export.
	ProjectIDs []string `json:"projectIds,omitempty"`
	// SkillIDs lists skill IDs to export.
	SkillIDs []string `json:"skillIds,omitempty"`
	// PreferenceIDs lists AI preference UUIDs to export.
	PreferenceIDs []string `json:"preferenceIds,omitempty"`
	// IncludeArchived includes archived workflows when true.
	IncludeArchived *bool `json:"includeArchived,omitempty"`
	// IncludePreferences includes AI preferences when true.
	IncludePreferences *bool `json:"includePreferences,omitempty"`
	// IncludeSkills includes skills when true.
	IncludeSkills *bool `json:"includeSkills,omitempty"`
	// IncludeTags includes tags when true.
	IncludeTags *bool `json:"includeTags,omitempty"`
	// IncludeVariableValues includes variable values when true.
	IncludeVariableValues *bool `json:"includeVariableValues,omitempty"`
	// CredentialExportPolicy controls credential data export
	// ("expression-values-only", "expressions-and-settings", "no-values").
	CredentialExportPolicy string `json:"credentialExportPolicy,omitempty"`
	// DependencyPolicy controls dependency handling
	// ("fail", "reference-only", "include-in-package").
	DependencyPolicy string `json:"dependencyPolicy,omitempty"`
	// VersionPolicy selects which workflow versions are exported
	// ("published-strict", "prefer-published", "ignore-unpublished", "latest").
	VersionPolicy string `json:"versionPolicy,omitempty"`
}

// PackageExportOptions configures streaming download limits for
// [PackagesService.Export].
type PackageExportOptions struct {
	// MaxBytes overrides the maximum gzip archive size in bytes (defaults to
	// the client's maxResponseBytes).
	MaxBytes int64
	// IdleTimeout sets the per-read inactivity timeout for downloading the
	// archive (defaults to 30s).
	IdleTimeout time.Duration
	// CallOptions are per-call options such as [WithIdempotencyKey].
	CallOptions []CallOption
}

// PackageImportRequest holds parameters for [PackagesService.Import].
// Callers remain responsible for closing Package if it implements [io.Closer];
// after cancellation, Package must not be reused.
type PackageImportRequest struct {
	// Package streams the gzip package archive bytes.
	Package io.Reader
	// FileName is the filename sent in multipart Content-Disposition (default "package.tar.gz").
	FileName string
	// ContentType is the MIME type for the package part (default "application/gzip").
	ContentType string
	// IdleTimeout sets the per-read inactivity timeout during upload (defaults to 30s).
	IdleTimeout time.Duration
	// Bindings is an optional JSON object mapping source IDs to target IDs.
	Bindings string
	// ConflictPolicy controls workflow conflict resolution ("new-version", "fail", "skip").
	ConflictPolicy string
	// CredentialConflictPolicy controls credential conflicts ("keep-existing", "overwrite", "fail").
	CredentialConflictPolicy string
	// CredentialMatchingMode controls credential matching ("id-only", "name-and-type", "type-only").
	CredentialMatchingMode string
	// CredentialMissingMode controls missing credentials ("must-preexist", "create-stub", "create-with-values").
	CredentialMissingMode string
	// DataTableMatchingMode controls data table matching ("by-id").
	DataTableMatchingMode string
	// DataTableMissingMode controls missing data tables ("create", "must-preexist", "do-nothing").
	DataTableMissingMode string
	// DataTableSchemaConflictPolicy controls schema conflicts ("keep-existing", "fail", "overwrite", "overwrite-non-destructive").
	DataTableSchemaConflictPolicy string
	// DeletedPreferenceIDs is a JSON array of preference IDs to remove.
	DeletedPreferenceIDs string
	// DeletedSkillIDs is a JSON array of skill IDs to remove.
	DeletedSkillIDs string
	// FolderConflictPolicy controls folder conflicts ("merge", "fail", "overwrite").
	FolderConflictPolicy string
	// FolderID targets a specific destination folder.
	FolderID string
	// IDPolicy controls ID assignment ("source").
	IDPolicy string
	// MissingNodeTypeMode controls missing node types ("fail", "import-anyway").
	MissingNodeTypeMode string
	// OverwriteDeletionPolicy controls deletions ("archive", "hard-delete").
	OverwriteDeletionPolicy string
	// PreferenceConflictPolicy controls preference conflicts ("fail", "skip", "replace").
	PreferenceConflictPolicy string
	// ProjectConflictPolicy controls project conflicts ("merge", "fail", "overwrite").
	ProjectConflictPolicy string
	// ProjectID targets a specific destination project.
	ProjectID string
	// PublishingPolicy controls post-import publishing ("preserve-published-state", "match-source", "publish-all", "unpublish-all").
	PublishingPolicy string
	// SkillIDs filters which skills to import.
	SkillIDs string
	// TagConflictPolicy controls tag conflicts ("skip", "fail", "rename").
	TagConflictPolicy string
	// TagMissingMode controls missing tags ("create", "do-nothing").
	TagMissingMode string
	// VariableConflictPolicy controls variable conflicts ("keep-existing", "overwrite", "fail").
	VariableConflictPolicy string
	// VariableMissingMode controls missing variables ("do-nothing", "must-preexist", "create-stub", "create-with-value").
	VariableMissingMode string
	// VariableParentPolicy controls variable scope ("project", "global").
	VariableParentPolicy string
}

// PackageImportSelectionRequest holds parameters for
// [PackagesService.ImportSelection]. Callers remain responsible for closing
// Package if it implements [io.Closer]; after cancellation, Package must not
// be reused.
type PackageImportSelectionRequest struct {
	// Package streams the gzip package archive bytes.
	Package io.Reader
	// FileName is the filename sent in multipart Content-Disposition (default "package.tar.gz").
	FileName string
	// ContentType is the MIME type for the package part (default "application/gzip").
	ContentType string
	// IdleTimeout sets the per-read inactivity timeout during upload (defaults to 30s).
	IdleTimeout time.Duration
	// ConflictPolicy controls workflow conflict resolution ("new-version", "fail", "skip").
	ConflictPolicy string
	// DeletedPreferenceIDs is a JSON array of preference IDs to remove.
	DeletedPreferenceIDs string
	// DeletedSkillIDs is a JSON array of skill IDs to remove.
	DeletedSkillIDs string
	// DeletedWorkflowIDs is a JSON array of workflow IDs to remove.
	DeletedWorkflowIDs string
	// IDPolicy controls ID assignment ("source").
	IDPolicy string
	// OverwriteDeletionPolicy controls deletions ("archive", "hard-delete").
	OverwriteDeletionPolicy string
	// PreferenceConflictPolicy controls preference conflicts ("fail", "skip", "replace").
	PreferenceConflictPolicy string
	// SelectedPreferenceIDs is a JSON array of preference IDs to import.
	SelectedPreferenceIDs string
	// SelectedProjectID is the target project ID for the selection.
	SelectedProjectID string
	// SelectedSkillIDs is a JSON array of skill IDs to import.
	SelectedSkillIDs string
	// SelectedWorkflowIDs is a JSON array of workflow IDs to import.
	SelectedWorkflowIDs string
}

// PackageImportMetadata describes the source package imported by
// [PackagesService.Import] or [PackagesService.ImportSelection].
type PackageImportMetadata struct {
	// SourceID is the source instance or package identifier.
	SourceID string `json:"sourceId"`
	// SourceN8nVersion is the n8n version that exported the package.
	SourceN8nVersion string `json:"sourceN8nVersion"`
}

// PackageImportPublishingStatus describes the publishing outcome of an
// imported workflow or agent.
type PackageImportPublishingStatus struct {
	// State is the publishing outcome ("published", "unpublished", "unchanged", "blocked", "failed").
	State string `json:"state"`
	// BlockedReason explains why publishing was blocked, if applicable.
	BlockedReason string `json:"blockedReason,omitempty"`
	// SkippedPublishReason explains why publishing was skipped, if applicable.
	SkippedPublishReason string `json:"skippedPublishReason,omitempty"`
	// Error holds any publishing error message.
	Error string `json:"error,omitempty"`
}

// PackageImportWorkflowEntry summarizes one workflow imported from a package.
type PackageImportWorkflowEntry struct {
	// SourceWorkflowID is the workflow ID in the source package.
	SourceWorkflowID string `json:"sourceWorkflowId"`
	// LocalID is the workflow ID on the target instance.
	LocalID string `json:"localId"`
	// Name is the workflow display name.
	Name string `json:"name"`
	// ProjectID is the destination project identifier.
	ProjectID string `json:"projectId"`
	// ParentFolderID is the destination parent folder identifier, if any.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// ActiveVersionID is the active version identifier after import, if any.
	ActiveVersionID string `json:"activeVersionId,omitempty"`
	// IsArchived reports whether the workflow is archived.
	IsArchived bool `json:"isArchived,omitempty"`
	// Status is the import outcome ("created", "updated", "skipped").
	Status string `json:"status"`
	// Publishing holds the post-import publishing status.
	Publishing *PackageImportPublishingStatus `json:"publishing,omitempty"`
}

// PackageImportAgentChannel represents a channel status for an imported agent
// (either "reused" or "setup-required").
type PackageImportAgentChannel struct {
	// Type is the channel type identifier.
	Type string `json:"type"`
	// Status is "reused" or "setup-required".
	Status string `json:"status"`
	// Reason explains why setup is required ("new-channel", "destination-draft").
	Reason string `json:"reason,omitempty"`
	// SetupURL links to the channel setup screen when Status is "setup-required".
	SetupURL string `json:"setupUrl,omitempty"`
}

// PackageImportSkillRef references a skill used by an imported agent.
type PackageImportSkillRef struct {
	// ID is the skill identifier.
	ID string `json:"id"`
	// Type is the skill reference type.
	Type string `json:"type"`
	// VersionID is the skill snapshot version identifier.
	VersionID string `json:"versionId,omitempty"`
}

// PackageImportAgentEntry summarizes one agent imported from a package.
type PackageImportAgentEntry struct {
	// SourceAgentID is the agent ID in the source package.
	SourceAgentID string `json:"sourceAgentId"`
	// LocalID is the agent ID on the target instance.
	LocalID string `json:"localId"`
	// Name is the agent display name.
	Name string `json:"name"`
	// ProjectID is the destination project identifier.
	ProjectID string `json:"projectId"`
	// ActiveVersionID is the active version identifier after import, if any.
	ActiveVersionID string `json:"activeVersionId,omitempty"`
	// Status is the import outcome ("created", "updated", "skipped").
	Status string `json:"status"`
	// Channels lists channel binding statuses for the imported agent.
	Channels []PackageImportAgentChannel `json:"channels,omitempty"`
	// SkillRefs lists skill references attached to the imported agent.
	SkillRefs []PackageImportSkillRef `json:"skillRefs,omitempty"`
	// Publishing holds the post-import publishing status.
	Publishing *PackageImportPublishingStatus `json:"publishing,omitempty"`
}

// PackageImportProjectEntry summarizes one project imported from a package.
type PackageImportProjectEntry struct {
	// SourceProjectID is the project ID in the source package.
	SourceProjectID string `json:"sourceProjectId"`
	// LocalID is the project ID on the target instance.
	LocalID string `json:"localId"`
	// Name is the project display name.
	Name string `json:"name"`
	// Status is the import outcome ("created", "updated", "skipped").
	Status string `json:"status"`
}

// PackageImportFolderEntry summarizes one folder imported from a package.
type PackageImportFolderEntry struct {
	// SourceFolderID is the folder ID in the source package.
	SourceFolderID string `json:"sourceFolderId"`
	// LocalID is the folder ID on the target instance.
	LocalID string `json:"localId"`
	// Name is the folder display name.
	Name string `json:"name"`
	// ParentFolderID is the destination parent folder identifier, if any.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// Status is the import outcome ("created", "skipped").
	Status string `json:"status"`
}

// PackageImportRemovedFolder summarizes a folder removed during import.
type PackageImportRemovedFolder struct {
	// FolderID is the removed folder identifier.
	FolderID string `json:"folderId"`
	// Name is the folder display name.
	Name string `json:"name"`
	// ProjectID is the owning project identifier.
	ProjectID string `json:"projectId"`
	// ParentFolderID is the parent folder identifier, if any.
	ParentFolderID string `json:"parentFolderId,omitempty"`
}

// PackageImportRemovedWorkflow summarizes a workflow archived or deleted during
// import.
type PackageImportRemovedWorkflow struct {
	// WorkflowID is the affected workflow identifier.
	WorkflowID string `json:"workflowId"`
	// Name is the workflow display name.
	Name string `json:"name"`
	// ProjectID is the owning project identifier.
	ProjectID string `json:"projectId"`
	// ParentFolderID is the parent folder identifier, if any.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// Deletion is "archived" or "deleted".
	Deletion string `json:"deletion"`
}

// PackageImportPreferenceEntry summarizes an imported AI preference.
type PackageImportPreferenceEntry struct {
	// ID is the preference UUID.
	ID string `json:"id"`
	// Scope is "instance", "user", or "project".
	Scope string `json:"scope"`
	// ProjectID is set when Scope is "project".
	ProjectID string `json:"projectId,omitempty"`
	// Status is "created", "updated", "deleted", or "skipped".
	Status string `json:"status"`
}

// SkillSnapshotMapping maps an origin skill version to its imported version.
type SkillSnapshotMapping struct {
	// OriginVersionID is the source skill version UUID.
	OriginVersionID string `json:"originVersionId"`
	// VersionID is the local skill version UUID.
	VersionID string `json:"versionId"`
	// Version is the sequential version number.
	Version int `json:"version"`
}

// SkillSnapshotImportSummary summarizes imported skill version snapshots.
type SkillSnapshotImportSummary struct {
	// CopyPolicy describes how snapshots were copied ("independent-unsynced").
	CopyPolicy string `json:"copyPolicy"`
	// CurrentVersionID is the active local skill version UUID.
	CurrentVersionID string `json:"currentVersionId"`
	// AddedVersionIDs lists newly added local version UUIDs.
	AddedVersionIDs []string `json:"addedVersionIds,omitempty"`
	// PreservationVersionID is the preserved version UUID, if any.
	PreservationVersionID string `json:"preservationVersionId,omitempty"`
	// Mappings maps origin version IDs to local version IDs.
	Mappings []SkillSnapshotMapping `json:"mappings,omitempty"`
}

// PackageImportSkillEntry summarizes one skill imported from a package.
type PackageImportSkillEntry struct {
	// SourceSkillID is the skill ID in the source package.
	SourceSkillID string `json:"sourceSkillId"`
	// LocalID is the skill ID on the target instance.
	LocalID string `json:"localId"`
	// Name is the skill display name.
	Name string `json:"name"`
	// ProjectID is the owning project identifier, if any.
	ProjectID string `json:"projectId,omitempty"`
	// FollowingAgentCount is the number of agents following this skill.
	FollowingAgentCount int `json:"followingAgentCount,omitempty"`
	// Status is "created", "updated", "unchanged", "skipped", or "deleted".
	Status string `json:"status"`
	// Snapshots summarizes imported skill version snapshots.
	Snapshots *SkillSnapshotImportSummary `json:"snapshots,omitempty"`
}

// PackageImportBindings holds source-to-target ID bindings created during
// import.
type PackageImportBindings struct {
	// Agents maps source agent IDs to local agent IDs.
	Agents json.RawMessage `json:"agents,omitempty"`
	// Credentials maps source credential IDs to local credential IDs.
	Credentials json.RawMessage `json:"credentials,omitempty"`
	// Workflows maps source workflow IDs to local workflow IDs.
	Workflows json.RawMessage `json:"workflows,omitempty"`
}

// PackageImportCounts summarizes counts of imported agents, preferences, and
// skills.
type PackageImportCounts struct {
	// Agents holds agent import counts.
	Agents *PackageImportEntityCounts `json:"agents,omitempty"`
	// Preferences holds preference import counts.
	Preferences *PackageImportEntityCounts `json:"preferences,omitempty"`
	// Skills holds skill import counts.
	Skills *PackageImportEntityCounts `json:"skills,omitempty"`
}

// PackageImportEntityCounts holds per-status counts for an imported entity
// kind.
type PackageImportEntityCounts struct {
	// Created is the count of newly created entities.
	Created int `json:"created,omitempty"`
	// Updated is the count of updated entities.
	Updated int `json:"updated,omitempty"`
	// Skipped is the count of skipped entities.
	Skipped int `json:"skipped,omitempty"`
	// Unchanged is the count of unchanged entities.
	Unchanged int `json:"unchanged,omitempty"`
	// Deleted is the count of deleted entities.
	Deleted int `json:"deleted,omitempty"`
	// Removed is the count of removed entities.
	Removed int `json:"removed,omitempty"`
}

// PackageImportCredentialsSummary summarizes credential resolution outcomes.
type PackageImportCredentialsSummary struct {
	// Matched lists matched credential IDs.
	Matched []string `json:"matched,omitempty"`
	// Seeded lists newly seeded credential IDs.
	Seeded []string `json:"seeded,omitempty"`
	// Stubbed lists stubbed credential IDs.
	Stubbed []string `json:"stubbed,omitempty"`
	// Updated lists updated credential IDs.
	Updated []string `json:"updated,omitempty"`
	// Incomplete lists incomplete credential IDs requiring configuration.
	Incomplete []string `json:"incomplete,omitempty"`
}

// PackageImportDataTablesSummary summarizes data table import counts.
type PackageImportDataTablesSummary struct {
	// Created is the number of data tables created.
	Created int `json:"created,omitempty"`
	// Matched is the number of data tables matched.
	Matched int `json:"matched,omitempty"`
	// Updated is the number of data tables updated.
	Updated int `json:"updated,omitempty"`
}

// PackageImportTagsSummary summarizes tag resolution outcomes.
type PackageImportTagsSummary struct {
	// Created lists newly created tags.
	Created []string `json:"created,omitempty"`
	// Matched lists matched tags.
	Matched []string `json:"matched,omitempty"`
	// Reconciled lists reconciled tags.
	Reconciled []string `json:"reconciled,omitempty"`
	// Renamed lists renamed tags.
	Renamed []string `json:"renamed,omitempty"`
	// Skipped lists skipped tags.
	Skipped []string `json:"skipped,omitempty"`
}

// PackageImportVariablesSummary summarizes variable resolution outcomes.
type PackageImportVariablesSummary struct {
	// Created lists newly created variables.
	Created []string `json:"created,omitempty"`
	// Matched lists matched variables.
	Matched []string `json:"matched,omitempty"`
	// Missing lists missing variables.
	Missing []string `json:"missing,omitempty"`
	// Stubbed lists stubbed variables.
	Stubbed []string `json:"stubbed,omitempty"`
	// Updated lists updated variables.
	Updated []string `json:"updated,omitempty"`
}

// PackageImportResult is returned by [PackagesService.Import] and
// [PackagesService.ImportSelection].
type PackageImportResult struct {
	// Package holds metadata about the imported source package.
	Package *PackageImportMetadata `json:"package,omitempty"`
	// Workflows summarizes imported workflows.
	Workflows []PackageImportWorkflowEntry `json:"workflows,omitempty"`
	// Agents summarizes imported agents.
	Agents []PackageImportAgentEntry `json:"agents,omitempty"`
	// Projects summarizes imported projects.
	Projects []PackageImportProjectEntry `json:"projects,omitempty"`
	// Folders summarizes imported folders.
	Folders []PackageImportFolderEntry `json:"folders,omitempty"`
	// Skills summarizes imported skills.
	Skills []PackageImportSkillEntry `json:"skills,omitempty"`
	// Preferences summarizes imported AI preferences.
	Preferences []PackageImportPreferenceEntry `json:"preferences,omitempty"`
	// Credentials summarizes credential resolution outcomes.
	Credentials *PackageImportCredentialsSummary `json:"credentials,omitempty"`
	// DataTables summarizes data table import outcomes.
	DataTables *PackageImportDataTablesSummary `json:"dataTables,omitempty"`
	// Tags summarizes tag import outcomes.
	Tags *PackageImportTagsSummary `json:"tags,omitempty"`
	// Variables summarizes variable import outcomes.
	Variables *PackageImportVariablesSummary `json:"variables,omitempty"`
	// Bindings maps source IDs to local IDs.
	Bindings *PackageImportBindings `json:"bindings,omitempty"`
	// Counts summarizes entity import counts.
	Counts *PackageImportCounts `json:"counts,omitempty"`
	// RemovedFolders lists folders removed during overwrite.
	RemovedFolders []PackageImportRemovedFolder `json:"removedFolders,omitempty"`
	// RemovedWorkflows lists workflows archived or deleted during overwrite.
	RemovedWorkflows []PackageImportRemovedWorkflow `json:"removedWorkflows,omitempty"`
}

// Export exports selected workflows, agents, folders, projects, skills, and
// preferences as a gzip package archive. It uses a per-read inactivity timeout
// and enforces opts.MaxBytes (defaulting to the client's maxResponseBytes).
func (s *PackagesService) Export(ctx context.Context, in PackageExportRequest, opts PackageExportOptions) ([]byte, *Response, error) {
	if ctx == nil {
		return nil, nil, errors.New("n8n: context must not be nil")
	}
	headers, _, err := applyCallOptions(opts.CallOptions)
	if err != nil {
		return nil, nil, err
	}
	reqURL, _ := buildRequestURL(s.client.baseURL, []string{"n8n-packages", "export"}, nil)
	bodyBytes, bodySecrets, _ := encodeRequestBody(in)
	req, _ := http.NewRequestWithContext(withNoRedirect(ctx), http.MethodPost, reqURL.String(), bytes.NewReader(bodyBytes))
	for k, vals := range s.client.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Accept", "application/gzip, application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", s.client.userAgent)
	for k, vals := range headers {
		for _, v := range vals {
			req.Header.Set(k, v)
		}
	}
	var authSecrets []string
	if s.client.auth != nil {
		beforeHeader := req.Header.Clone()
		beforeQuery := req.URL.Query()
		if authErr := s.client.auth.Authenticate(ctx, req); authErr != nil {
			return nil, nil, &authError{err: authErr}
		}
		authSecrets = extractAuthSecrets(req, beforeHeader, beforeQuery)
	}

	httpResp, err := s.client.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		return nil, nil, sanitizeURLError(err)
	}
	defer drainAndClose(httpResp.Body)

	reqID := extractRequestID(httpResp.Header)
	respMeta := &Response{
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		RequestID:  reqID,
		RateLimit:  parseRateLimit(httpResp.Header),
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
		callSecrets := append(authSecrets, bodySecrets...)
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, errBody, reqID, s.client.now(), callSecrets...)
		return nil, respMeta, apiErr
	}

	limit := opts.MaxBytes
	if limit <= 0 {
		limit = s.client.maxResponseBytes
	}
	idle := opts.IdleTimeout
	if idle <= 0 {
		idle = defaultStreamIdleTimeout
	}
	ir := &idleReader{r: httpResp.Body, ctx: ctx, idleTimeout: idle}
	data, err := readLimitedBody(ir, limit)
	if err != nil {
		return nil, respMeta, fmt.Errorf("%w: %w", ErrWriteResponseUnreadable, err)
	}
	return data, respMeta, nil
}

// Import imports a gzip n8n package archive via multipart/form-data streaming.
// Because importing may create, modify, publish, or delete workflows, it is
// never retried automatically.
func (s *PackagesService) Import(ctx context.Context, in PackageImportRequest, opts ...CallOption) (*PackageImportResult, *Response, error) {
	fields := map[string]string{}
	setIfNonEmpty(fields, "bindings", in.Bindings)
	setIfNonEmpty(fields, "conflictPolicy", in.ConflictPolicy)
	setIfNonEmpty(fields, "credentialConflictPolicy", in.CredentialConflictPolicy)
	setIfNonEmpty(fields, "credentialMatchingMode", in.CredentialMatchingMode)
	setIfNonEmpty(fields, "credentialMissingMode", in.CredentialMissingMode)
	setIfNonEmpty(fields, "dataTableMatchingMode", in.DataTableMatchingMode)
	setIfNonEmpty(fields, "dataTableMissingMode", in.DataTableMissingMode)
	setIfNonEmpty(fields, "dataTableSchemaConflictPolicy", in.DataTableSchemaConflictPolicy)
	setIfNonEmpty(fields, "deletedPreferenceIds", in.DeletedPreferenceIDs)
	setIfNonEmpty(fields, "deletedSkillIds", in.DeletedSkillIDs)
	setIfNonEmpty(fields, "folderConflictPolicy", in.FolderConflictPolicy)
	setIfNonEmpty(fields, "folderId", in.FolderID)
	setIfNonEmpty(fields, "idPolicy", in.IDPolicy)
	setIfNonEmpty(fields, "missingNodeTypeMode", in.MissingNodeTypeMode)
	setIfNonEmpty(fields, "overwriteDeletionPolicy", in.OverwriteDeletionPolicy)
	setIfNonEmpty(fields, "preferenceConflictPolicy", in.PreferenceConflictPolicy)
	setIfNonEmpty(fields, "projectConflictPolicy", in.ProjectConflictPolicy)
	setIfNonEmpty(fields, "projectId", in.ProjectID)
	setIfNonEmpty(fields, "publishingPolicy", in.PublishingPolicy)
	setIfNonEmpty(fields, "skillIds", in.SkillIDs)
	setIfNonEmpty(fields, "tagConflictPolicy", in.TagConflictPolicy)
	setIfNonEmpty(fields, "tagMissingMode", in.TagMissingMode)
	setIfNonEmpty(fields, "variableConflictPolicy", in.VariableConflictPolicy)
	setIfNonEmpty(fields, "variableMissingMode", in.VariableMissingMode)
	setIfNonEmpty(fields, "variableParentPolicy", in.VariableParentPolicy)

	return s.doMultipartImport(ctx, []string{"n8n-packages", "import"}, fields, in.Package, in.FileName, in.ContentType, in.IdleTimeout, opts...)
}

// ImportSelection imports a selected subset of resources from a gzip n8n
// package archive via multipart/form-data streaming. Because importing may
// modify or delete workflows, it is never retried automatically.
func (s *PackagesService) ImportSelection(ctx context.Context, in PackageImportSelectionRequest, opts ...CallOption) (*PackageImportResult, *Response, error) {
	fields := map[string]string{}
	setIfNonEmpty(fields, "conflictPolicy", in.ConflictPolicy)
	setIfNonEmpty(fields, "deletedPreferenceIds", in.DeletedPreferenceIDs)
	setIfNonEmpty(fields, "deletedSkillIds", in.DeletedSkillIDs)
	setIfNonEmpty(fields, "deletedWorkflowIds", in.DeletedWorkflowIDs)
	setIfNonEmpty(fields, "idPolicy", in.IDPolicy)
	setIfNonEmpty(fields, "overwriteDeletionPolicy", in.OverwriteDeletionPolicy)
	setIfNonEmpty(fields, "preferenceConflictPolicy", in.PreferenceConflictPolicy)
	setIfNonEmpty(fields, "selectedPreferenceIds", in.SelectedPreferenceIDs)
	setIfNonEmpty(fields, "selectedProjectId", in.SelectedProjectID)
	setIfNonEmpty(fields, "selectedSkillIds", in.SelectedSkillIDs)
	setIfNonEmpty(fields, "selectedWorkflowIds", in.SelectedWorkflowIDs)

	return s.doMultipartImport(ctx, []string{"n8n-packages", "import-selection"}, fields, in.Package, in.FileName, in.ContentType, in.IdleTimeout, opts...)
}

// doMultipartImport streams a multipart/form-data package upload with
// inactivity timeout and decodes the JSON [PackageImportResult].
func (s *PackagesService) doMultipartImport(
	ctx context.Context,
	segments []string,
	fields map[string]string,
	pkg io.Reader,
	fileName string,
	contentType string,
	idleTimeout time.Duration,
	callOpts ...CallOption,
) (*PackageImportResult, *Response, error) {
	if ctx == nil {
		return nil, nil, errors.New("n8n: context must not be nil")
	}
	headers, _, err := applyCallOptions(callOpts)
	if err != nil {
		return nil, nil, err
	}
	if fileName == "" {
		fileName = "package.tar.gz"
	}
	if contentType == "" {
		contentType = "application/gzip"
	}
	if idleTimeout <= 0 {
		idleTimeout = defaultStreamIdleTimeout
	}
	ct, body, err := buildMultipartStream(ctx, fields, []MultipartFile{{
		FieldName:   "package",
		FileName:    fileName,
		ContentType: contentType,
		Reader:      pkg,
	}}, idleTimeout)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = body.Close() }()

	reqURL, _ := buildRequestURL(s.client.baseURL, segments, nil)
	req, _ := http.NewRequestWithContext(withNoRedirect(ctx), http.MethodPost, reqURL.String(), body)
	for k, vals := range s.client.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", ct)
	req.Header.Set("User-Agent", s.client.userAgent)
	for k, vals := range headers {
		for _, v := range vals {
			req.Header.Set(k, v)
		}
	}
	var authSecrets []string
	if s.client.auth != nil {
		beforeHeader := req.Header.Clone()
		beforeQuery := req.URL.Query()
		if authErr := s.client.auth.Authenticate(ctx, req); authErr != nil {
			return nil, nil, &authError{err: authErr}
		}
		authSecrets = extractAuthSecrets(req, beforeHeader, beforeQuery)
	}

	httpResp, err := s.client.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		return nil, nil, sanitizeURLError(err)
	}
	defer drainAndClose(httpResp.Body)

	reqID := extractRequestID(httpResp.Header)
	respMeta := &Response{
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		RequestID:  reqID,
		RateLimit:  parseRateLimit(httpResp.Header),
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, errBody, reqID, s.client.now(), authSecrets...)
		return nil, respMeta, apiErr
	}

	raw, readErr := readLimitedBody(httpResp.Body, s.client.maxResponseBytes)
	if readErr != nil {
		return nil, respMeta, fmt.Errorf("%w: %w", ErrWriteResponseUnreadable, readErr)
	}
	var out PackageImportResult
	if err := decodeJSON(bytes.NewReader(raw), &out); err != nil {
		return nil, respMeta, fmt.Errorf("%w: decode response body: %w", ErrWriteResponseUnreadable, err)
	}
	return &out, respMeta, nil
}

// setIfNonEmpty inserts val into m under key when val is non-empty.
func setIfNonEmpty(m map[string]string, key, val string) {
	if val != "" {
		m[key] = val
	}
}
