package n8n

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

// PromotionsService provides operations on environment promotions, Git
// providers, project bindings, change previews, reviews, and promotion
// settings. Requires a paid n8n Enterprise license (reviews and several
// environment operations are n8n v3+).
type PromotionsService struct {
	// client is the owning SDK client.
	client *Client
}

// PromotionNamedRef identifies a project, workflow, or folder by ID and name.
type PromotionNamedRef struct {
	// ID is the resource identifier.
	ID string `json:"id"`
	// Name is the resource display name.
	Name string `json:"name"`
}

// PromotionGitRef identifies a Git branch and commit SHA.
type PromotionGitRef struct {
	// BranchName is the Git branch name.
	BranchName string `json:"branchName"`
	// CommitSHA is the Git commit hash.
	CommitSHA string `json:"commitSha"`
}

// PromotionExpectedSource identifies the expected source environment, branch,
// and commit when applying promoted changes.
type PromotionExpectedSource struct {
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// BranchName is the expected Git branch name.
	BranchName string `json:"branchName"`
	// CommitSHA is the expected Git commit SHA.
	CommitSHA string `json:"commitSha"`
}

// PromotionRemote configures the Git remote URL for a promotion environment.
type PromotionRemote struct {
	// RemoteURL is the Git repository remote URL.
	RemoteURL string `json:"remoteUrl"`
	// RepositoryPath is the repository path within the provider, when returned.
	RepositoryPath string `json:"repositoryPath,omitempty"`
	// SchemaVersion is the remote schema version (1).
	SchemaVersion int `json:"schemaVersion"`
}

// PromotionEnvironmentSettings holds branch settings for an "apply" or
// "promote" promotion environment.
type PromotionEnvironmentSettings struct {
	// BranchName is the target branch for "apply" environments.
	BranchName string `json:"branchName,omitempty"`
	// BaseBranchName is the base branch for "promote" environments.
	BaseBranchName string `json:"baseBranchName,omitempty"`
	// CreateBranchOnPromotion creates a new branch on promotion when true.
	CreateBranchOnPromotion *bool `json:"createBranchOnPromotion,omitempty"`
	// SchemaVersion is the settings schema version (1).
	SchemaVersion int `json:"schemaVersion"`
}

// PromotionEnvironmentCheckout reports local checkout status for an environment.
type PromotionEnvironmentCheckout struct {
	// HasCheckout reports whether a local Git checkout exists.
	HasCheckout bool `json:"hasCheckout"`
	// MatchesEnvironment reports whether the checkout matches the configured remote.
	MatchesEnvironment bool `json:"matchesEnvironment"`
}

// PromotionProviderConfig holds configuration for a Git or GitLab promotion
// provider.
type PromotionProviderConfig struct {
	// SchemaVersion is the provider config schema version (1).
	SchemaVersion int `json:"schemaVersion,omitempty"`
	// BaseURL is the custom GitLab base URL, if any.
	BaseURL string `json:"baseUrl,omitempty"`
	// KeyType is the SSH key algorithm ("ed25519" or "rsa").
	KeyType string `json:"keyType,omitempty"`
	// PublicKey is the generated SSH public key (public material, not secret).
	PublicKey string `json:"publicKey,omitempty"`
}

// PromotionProvider represents a configured Git or GitLab provider for
// environment promotions (Enterprise).
type PromotionProvider struct {
	// ID is the unique provider identifier.
	ID string `json:"id"`
	// Name is the provider display name.
	Name string `json:"name"`
	// Type is "git" or "gitlab".
	Type string `json:"type"`
	// AuthType is "ssh-key" or "token".
	AuthType string `json:"authType"`
	// Config holds provider-specific configuration.
	Config *PromotionProviderConfig `json:"config,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [PromotionProvider] and preserves unknown fields in Extra.
func (p *PromotionProvider) UnmarshalJSON(data []byte) error {
	type alias PromotionProvider
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes a [PromotionProvider] including any unknown fields preserved in Extra.
func (p PromotionProvider) MarshalJSON() ([]byte, error) {
	type alias PromotionProvider
	return marshalWithExtra(alias(p), p.Extra)
}

// PromotionProviderAuth configures SSH key or token authentication when
// creating or updating a [PromotionProvider]. Password uses [Secret] so it is
// never logged or leaked in errors.
type PromotionProviderAuth struct {
	// AuthType is "ssh-key" or "token".
	AuthType string `json:"authType"`
	// KeyType is "ed25519" or "rsa" when AuthType is "ssh-key".
	KeyType string `json:"keyType,omitempty"`
	// Username is the Git username when AuthType is "token".
	Username string `json:"username,omitempty"`
	// Password is the Git access token or password stored as [Secret].
	Password Secret `json:"password,omitzero"`
}

// PromotionProviderCreate holds parameters for
// [PromotionsService.CreateProvider].
type PromotionProviderCreate struct {
	// Name is the provider display name.
	Name string `json:"name"`
	// Type is "git" or "gitlab".
	Type string `json:"type"`
	// Auth holds SSH key or token credentials.
	Auth PromotionProviderAuth `json:"auth"`
	// Config holds optional provider configuration (such as GitLab baseUrl).
	Config *PromotionProviderConfig `json:"config,omitempty"`
}

// PromotionProviderCreateResponse is returned by
// [PromotionsService.CreateProvider].
type PromotionProviderCreateResponse struct {
	// Provider is the created provider.
	Provider PromotionProvider `json:"provider"`
	// PublicKey is the generated SSH public key when authType is "ssh-key".
	PublicKey string `json:"publicKey,omitempty"`
}

// PromotionProviderUpdate holds parameters for
// [PromotionsService.UpdateProvider].
type PromotionProviderUpdate struct {
	// Name updates the provider display name.
	Name string `json:"name,omitempty"`
	// Auth updates provider credentials.
	Auth *PromotionProviderAuth `json:"auth,omitempty"`
	// Config updates provider configuration.
	Config *PromotionProviderConfig `json:"config,omitempty"`
}

// PromotionRepository represents a Git repository discovered on a provider.
type PromotionRepository struct {
	// ID is the provider-specific repository identifier.
	ID string `json:"id"`
	// Name is the repository short name.
	Name string `json:"name"`
	// FullPath is the full namespace/repository path.
	FullPath string `json:"fullPath"`
	// RemoteURL is the cloneable remote URL.
	RemoteURL string `json:"remoteUrl"`
	// DefaultBranch is the repository default branch name, if known.
	DefaultBranch string `json:"defaultBranch,omitempty"`
}

// PromotionBranch represents a branch on a provider repository.
type PromotionBranch struct {
	// Name is the branch name.
	Name string `json:"name"`
	// IsDefault reports whether this is the default branch.
	IsDefault bool `json:"isDefault"`
}

// PromotionSearchOptions configures paginated search on provider repositories
// and branches.
type PromotionSearchOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Search filters repositories or branches by substring.
	Search string
}

// toQuery converts PromotionSearchOptions into URL query parameters.
func (o PromotionSearchOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if o.Search != "" {
		q.Set("search", o.Search)
	}
	return q
}

// PromotionEnvironment represents a configured promotion environment
// (direction "apply" or "promote") (Enterprise).
type PromotionEnvironment struct {
	// ID is the unique environment UUID.
	ID string `json:"id,omitempty"`
	// Name is the environment display name.
	Name string `json:"name"`
	// Scope is "instance" or "projects".
	Scope string `json:"scope,omitempty"`
	// Direction is "apply" or "promote".
	Direction string `json:"direction,omitempty"`
	// ProviderID is the provider ID when creating or updating an environment.
	ProviderID string `json:"providerId,omitempty"`
	// Provider holds embedded provider metadata when returned.
	Provider *PromotionProvider `json:"provider,omitempty"`
	// Remote configures the Git remote.
	Remote PromotionRemote `json:"remote"`
	// Settings configures branch settings.
	Settings PromotionEnvironmentSettings `json:"settings"`
	// Projects lists projects bound to this environment.
	Projects []PromotionNamedRef `json:"projects,omitempty"`
	// Checkout holds local checkout status when returned on Get.
	Checkout *PromotionEnvironmentCheckout `json:"checkout,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [PromotionEnvironment] and preserves unknown fields in Extra.
func (e *PromotionEnvironment) UnmarshalJSON(data []byte) error {
	type alias PromotionEnvironment
	return unmarshalWithExtra(data, (*alias)(e), &e.Extra)
}

// MarshalJSON encodes a [PromotionEnvironment] including any unknown fields preserved in Extra.
func (e PromotionEnvironment) MarshalJSON() ([]byte, error) {
	type alias PromotionEnvironment
	return marshalWithExtra(alias(e), e.Extra)
}

// PromotionEnvironmentListOptions configures
// [PromotionsService.ListEnvironments].
type PromotionEnvironmentListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Scope filters by "instance" or "projects".
	Scope string
	// Direction filters by "apply" or "promote".
	Direction string
	// ProviderID filters by provider identifier.
	ProviderID string
}

// toQuery converts PromotionEnvironmentListOptions into URL query parameters.
func (o PromotionEnvironmentListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if o.Scope != "" {
		q.Set("scope", o.Scope)
	}
	if o.Direction != "" {
		q.Set("direction", o.Direction)
	}
	if o.ProviderID != "" {
		q.Set("providerId", o.ProviderID)
	}
	return q
}

// PromotionCheckoutStatus is returned by [PromotionsService.ConnectCheckout]
// and [PromotionsService.DisconnectCheckout].
type PromotionCheckoutStatus struct {
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// Direction is "apply" or "promote".
	Direction string `json:"direction"`
	// BranchName is the checked-out branch name.
	BranchName string `json:"branchName"`
	// HasCheckout reports whether the checkout is active.
	HasCheckout bool `json:"hasCheckout"`
}

// PromotionMissingProject describes a project present in a promotion branch
// that does not yet exist locally.
type PromotionMissingProject struct {
	// ID is the source project identifier.
	ID string `json:"id"`
	// Name is the project display name.
	Name string `json:"name"`
	// Description is the project description.
	Description string `json:"description,omitempty"`
	// Icon holds optional project icon metadata.
	Icon *ProjectIcon `json:"icon,omitempty"`
	// CustomTelemetryTags holds custom telemetry tags for the project.
	CustomTelemetryTags []TelemetryTag `json:"customTelemetryTags,omitempty"`
}

// PromotionMissingProjectsResponse is returned by
// [PromotionsService.GetMissingProjects].
type PromotionMissingProjectsResponse struct {
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// Git holds the branch and commit inspected.
	Git *PromotionGitRef `json:"git,omitempty"`
	// Data lists missing projects.
	Data []PromotionMissingProject `json:"data"`
}

// PromotionEnvironmentProjectsResponse is returned by
// [PromotionsService.GetEnvironmentProjects].
type PromotionEnvironmentProjectsResponse struct {
	// ProjectIDs lists the project IDs linked to the environment.
	ProjectIDs []string `json:"projectIds"`
}

// PromotionEnvironmentProjectBinding is returned by
// [PromotionsService.AddProjectToEnvironment].
type PromotionEnvironmentProjectBinding struct {
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// ProjectID is the bound project identifier.
	ProjectID string `json:"projectId"`
}

// PromotionConsumer identifies workflows in a project that reference a
// dependency or conflict.
type PromotionConsumer struct {
	// Project identifies the consuming project.
	Project PromotionNamedRef `json:"project"`
	// Workflows lists consuming workflows.
	Workflows []PromotionNamedRef `json:"workflows"`
}

// PromotionMissingDependency describes a dependency missing during promote or
// apply.
type PromotionMissingDependency struct {
	// ID is the dependency identifier.
	ID string `json:"id"`
	// Name is the dependency display name.
	Name string `json:"name"`
	// Kind is "credential", "variable", or "workflow".
	Kind string `json:"kind"`
	// CredentialType is set when Kind is "credential".
	CredentialType string `json:"credentialType,omitempty"`
	// Group categorizes the dependency ("needs-action", "outside-access", "other-project", "personal").
	Group string `json:"group,omitempty"`
	// Reason explains why the dependency is missing.
	Reason string `json:"reason,omitempty"`
	// Condition is "target-selected" or "target-not-selected".
	Condition string `json:"condition,omitempty"`
	// Accessible reports whether the caller can access the dependency.
	Accessible bool `json:"accessible,omitempty"`
	// Blocking reports whether the missing dependency blocks the operation.
	Blocking bool `json:"blocking,omitempty"`
	// Project identifies the owning project.
	Project *PromotionNamedRef `json:"project,omitempty"`
	// Consumers lists projects and workflows referencing this dependency.
	Consumers []PromotionConsumer `json:"consumers,omitempty"`
}

// PromotionDependencyWarning describes a non-blocking dependency warning.
type PromotionDependencyWarning struct {
	// Code is the warning code (for example, "missing-on-source").
	Code string `json:"code"`
	// ID is the dependency identifier.
	ID string `json:"id"`
	// Name is the dependency display name.
	Name string `json:"name"`
	// Kind is "credential", "variable", or "workflow".
	Kind string `json:"kind"`
	// Consumers lists consuming projects and workflows.
	Consumers []PromotionConsumer `json:"consumers,omitempty"`
}

// PromotionApplyWarning describes a non-blocking warning during apply (such as
// a shadowed variable).
type PromotionApplyWarning struct {
	// Code is the warning code (for example, "variable-shadowed").
	Code string `json:"code"`
	// Kind is the affected resource kind (for example, "variable").
	Kind string `json:"kind"`
	// Name is the affected resource name.
	Name string `json:"name"`
	// Scope describes the shadowing scope.
	Scope *PromotionVariableScope `json:"scope,omitempty"`
	// Consumers lists consuming projects and workflows.
	Consumers []PromotionConsumer `json:"consumers,omitempty"`
}

// PromotionVariableScope describes whether a variable is global or project
// scoped.
type PromotionVariableScope struct {
	// Kind is "global" or "project".
	Kind string `json:"kind"`
	// Project is set when Kind is "project".
	Project *PromotionNamedRef `json:"project,omitempty"`
}

// PromotionAccessRequirement describes a credential that requires access before
// apply.
type PromotionAccessRequirement struct {
	// Code is "access-required".
	Code string `json:"code"`
	// Kind is "credential".
	Kind string `json:"kind"`
	// SourceID is the source credential identifier.
	SourceID string `json:"sourceId"`
	// Name is the credential name.
	Name string `json:"name"`
	// CredentialType is the credential type name.
	CredentialType string `json:"credentialType"`
	// Consumers lists consuming projects and workflows.
	Consumers []PromotionConsumer `json:"consumers,omitempty"`
}

// PromotionDataTableChange represents a single schema diff operation on a
// promoted data table.
type PromotionDataTableChange struct {
	// Kind is "add-column", "remove-column", "change-column-type",
	// "rename-column", "reorder-columns", or "rename-table".
	Kind string `json:"kind"`
	// Destructive reports whether the change may cause data loss.
	Destructive bool `json:"destructive"`
	// Column is the affected column name when applicable.
	Column string `json:"column,omitempty"`
	// Type is the column type for add/remove operations.
	Type string `json:"type,omitempty"`
	// From is the previous column type or name for change/rename operations.
	From string `json:"from,omitempty"`
	// To is the new column type or name for change/rename operations.
	To string `json:"to,omitempty"`
}

// PromotionApplyConflict represents a conflict blocking a promotion apply.
// Kind and Code identify the specific conflict variant.
type PromotionApplyConflict struct {
	// Kind is "credential", "variable", "project", "data-table", "workflow",
	// "folder", or "tag".
	Kind string `json:"kind"`
	// Code is the conflict code (for example, "missing-id", "type-mismatch").
	Code string `json:"code"`
	// ID is the resource identifier when applicable.
	ID string `json:"id,omitempty"`
	// SourceID is the source credential identifier when applicable.
	SourceID string `json:"sourceId,omitempty"`
	// Name is the resource display name.
	Name string `json:"name,omitempty"`
	// Reason explains the conflict cause.
	Reason string `json:"reason,omitempty"`
	// FilePath is the repository file path when applicable.
	FilePath string `json:"filePath,omitempty"`
	// ReferenceFiles lists files referencing the conflicting resource.
	ReferenceFiles []string `json:"referenceFiles,omitempty"`
	// ExpectedTypes lists expected credential types.
	ExpectedTypes []string `json:"expectedTypes,omitempty"`
	// TargetType is the conflicting target credential type.
	TargetType string `json:"targetType,omitempty"`
	// UsageScope is the credential usage scope when incompatible.
	UsageScope string `json:"usageScope,omitempty"`
	// Project identifies the affected project when applicable.
	Project *PromotionNamedRef `json:"project,omitempty"`
	// InstanceProject identifies the current local project on moved conflicts.
	InstanceProject *PromotionNamedRef `json:"instanceProject,omitempty"`
	// ProjectExists reports whether the target project exists on moved conflicts.
	ProjectExists bool `json:"projectExists,omitempty"`
	// Workflows lists affected workflows on project conflicts.
	Workflows []PromotionNamedRef `json:"workflows,omitempty"`
	// Changes lists destructive data table schema changes.
	Changes []PromotionDataTableChange `json:"changes,omitempty"`
	// Consumers lists projects and workflows referencing the resource.
	Consumers []PromotionConsumer `json:"consumers,omitempty"`
}

// PromotionMissingBinding represents a credential or variable binding required
// before applying a promotion.
type PromotionMissingBinding struct {
	// Kind is "credential" or "variable".
	Kind string `json:"kind"`
	// SourceID is the source credential ID when Kind is "credential".
	SourceID string `json:"sourceId,omitempty"`
	// Name is the credential or variable name.
	Name string `json:"name"`
	// CredentialType is the credential type name when Kind is "credential".
	CredentialType string `json:"credentialType,omitempty"`
	// ExpressionData holds non-secret expression metadata for credential bindings.
	ExpressionData json.RawMessage `json:"expressionData,omitempty"`
	// OwnerProject identifies the owning project for credential bindings.
	OwnerProject *PromotionNamedRef `json:"ownerProject,omitempty"`
	// VariableType is the variable type ("string") when Kind is "variable".
	VariableType string `json:"variableType,omitempty"`
	// SourceValue is the source variable value when Kind is "variable".
	SourceValue string `json:"sourceValue,omitempty"`
	// Scope identifies whether the variable is global or project-scoped.
	Scope *PromotionVariableScope `json:"scope,omitempty"`
	// Consumers lists consuming projects and workflows.
	Consumers []PromotionConsumer `json:"consumers,omitempty"`
}

// PromotionMovedResource describes a workflow or folder that moved across
// projects in a promotion apply preview.
type PromotionMovedResource struct {
	// ID is the moved resource identifier.
	ID string `json:"id"`
	// Name is the moved resource display name.
	Name string `json:"name"`
	// Project is the target project in the promotion branch.
	Project PromotionNamedRef `json:"project"`
	// InstanceProject is the current local project on the instance.
	InstanceProject PromotionNamedRef `json:"instanceProject"`
	// ProjectExists reports whether the target project exists locally.
	ProjectExists bool `json:"projectExists,omitempty"`
}

// PromotionApplyCheck holds pre-apply conflict, binding, and warning checks.
type PromotionApplyCheck struct {
	// AccessRequirements lists credentials requiring access.
	AccessRequirements []PromotionAccessRequirement `json:"accessRequirements,omitempty"`
	// Conflicts holds blocking conflict entries.
	Conflicts []PromotionApplyConflict `json:"conflicts,omitempty"`
	// MissingBindings holds missing credential or variable bindings.
	MissingBindings []PromotionMissingBinding `json:"missingBindings,omitempty"`
	// MissingDependencies lists missing dependencies.
	MissingDependencies []PromotionMissingDependency `json:"missingDependencies,omitempty"`
	// MissingProjects lists projects missing from the target instance.
	MissingProjects []PromotionMissingProject `json:"missingProjects,omitempty"`
	// Warnings lists non-blocking apply warnings.
	Warnings []PromotionApplyWarning `json:"warnings,omitempty"`
	// MovedFolders lists folders that moved across projects, when reported.
	MovedFolders []PromotionMovedResource `json:"movedFolders,omitempty"`
	// MovedWorkflows lists workflows that moved across projects, when reported.
	MovedWorkflows []PromotionMovedResource `json:"movedWorkflows,omitempty"`
}

// PromotionResourceRevision holds before/after revision hashes for a resource.
type PromotionResourceRevision struct {
	// Before is the revision hash before the change.
	Before string `json:"before,omitempty"`
	// After is the revision hash after the change.
	After string `json:"after,omitempty"`
}

// PromotionResource represents one changed resource in a promotion preview.
type PromotionResource struct {
	// Key is the unique resource key in the preview.
	Key string `json:"key"`
	// ID is the resource identifier.
	ID string `json:"id"`
	// Name is the resource display name.
	Name string `json:"name"`
	// Type is "project", "folder", "workflow", "credential", "dataTable", "variable", or "tag".
	Type string `json:"type"`
	// Change is "added", "modified", "archived", "deleted", or "unchanged".
	Change string `json:"change"`
	// Selectable reports whether the resource can be individually selected.
	Selectable bool `json:"selectable"`
	// ParentKey is the parent resource key, if nested.
	ParentKey string `json:"parentKey,omitempty"`
	// PreviousID is the previous identifier if renamed or moved.
	PreviousID string `json:"previousId,omitempty"`
	// PreviousName is the previous name if renamed.
	PreviousName string `json:"previousName,omitempty"`
	// PreviousParentKey is the previous parent key if moved.
	PreviousParentKey string `json:"previousParentKey,omitempty"`
	// MovedFromProject identifies the origin project when moved.
	MovedFromProject *PromotionNamedRef `json:"movedFromProject,omitempty"`
	// MovedToProject identifies the destination project when moved.
	MovedToProject *PromotionNamedRef `json:"movedToProject,omitempty"`
	// Revision holds before and after revision hashes.
	Revision *PromotionResourceRevision `json:"revision,omitempty"`
}

// PromotionChangeDependency links a workflow key to a required resource key in
// a change preview.
type PromotionChangeDependency struct {
	// WorkflowKey is the workflow resource key.
	WorkflowKey string `json:"workflowKey"`
	// ResourceKey is the depended-upon resource key.
	ResourceKey string `json:"resourceKey"`
	// Included reports whether the dependency is already included.
	Included bool `json:"included"`
}

// PromotionChangeEnvironment summarizes the environment in a change preview.
type PromotionChangeEnvironment struct {
	// Name is the environment display name.
	Name string `json:"name"`
	// ProviderType is "git" or "gitlab".
	ProviderType string `json:"providerType"`
	// CreateBranchOnPromotion reports whether promotion creates a branch.
	CreateBranchOnPromotion bool `json:"createBranchOnPromotion"`
}

// PromotionChangeSource identifies the source branch and environment of a
// change preview.
type PromotionChangeSource struct {
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// BranchName is the Git branch name.
	BranchName string `json:"branchName"`
}

// PromotionChangeBlocker describes an open review blocking promotion changes.
type PromotionChangeBlocker struct {
	// Code is "reviewOpen".
	Code string `json:"code"`
	// ReviewID is the blocking review identifier.
	ReviewID string `json:"reviewId"`
	// ViewerCanRead reports whether the caller can read the blocking review.
	ViewerCanRead bool `json:"viewerCanRead"`
}

// PromotionChangesResponse is returned by
// [PromotionsService.GetInstanceApplyChanges] and
// [PromotionsService.GetProjectChanges].
type PromotionChangesResponse struct {
	// Revision is the preview revision token to pass back on apply/promote.
	Revision string `json:"revision"`
	// CommitSHA is the inspected Git commit SHA, if any.
	CommitSHA string `json:"commitSha,omitempty"`
	// Environment summarizes the promotion environment.
	Environment PromotionChangeEnvironment `json:"environment"`
	// Source identifies the source branch and environment.
	Source *PromotionChangeSource `json:"source,omitempty"`
	// Blocker is non-nil when an open review blocks changes.
	Blocker *PromotionChangeBlocker `json:"blocker,omitempty"`
	// Check holds apply conflict and binding checks.
	Check *PromotionApplyCheck `json:"check,omitempty"`
	// Resources lists changed resources.
	Resources []PromotionResource `json:"resources"`
	// Dependencies lists workflow-to-resource dependencies.
	Dependencies []PromotionChangeDependency `json:"dependencies,omitempty"`
	// MissingDependencies lists missing dependencies.
	MissingDependencies []PromotionMissingDependency `json:"missingDependencies,omitempty"`
	// Warnings lists non-blocking dependency warnings.
	Warnings []PromotionDependencyWarning `json:"warnings,omitempty"`
}

// PromotionChangeDetailsRequest holds parameters for
// [PromotionsService.GetInstanceApplyChangeDetails] and
// [PromotionsService.GetProjectChangeDetails].
type PromotionChangeDetailsRequest struct {
	// Keys lists resource keys whose detailed before/after diffs are requested.
	Keys []string `json:"keys"`
	// CommitSHA optionally pins the Git commit SHA to inspect.
	CommitSHA string `json:"commitSha,omitempty"`
}

// PromotionResourceSnapshot holds the before or after state of a promoted
// resource (project, folder, workflow, credential, dataTable, variable, or tag).
type PromotionResourceSnapshot struct {
	// ID is the resource identifier.
	ID string `json:"id,omitempty"`
	// Name is the resource display name.
	Name string `json:"name,omitempty"`
	// Description is the optional description.
	Description string `json:"description,omitempty"`
	// Type is the credential or variable type when applicable.
	Type string `json:"type,omitempty"`
	// ResourceType is "workflow" or "agent" for folder snapshots.
	ResourceType string `json:"resourceType,omitempty"`
	// ParentFolderID is the parent folder identifier for workflows and folders.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// IsArchived reports whether a workflow snapshot is archived.
	IsArchived bool `json:"isArchived,omitempty"`
	// TagIDs lists tag IDs attached to a workflow snapshot.
	TagIDs []string `json:"tagIds,omitempty"`
	// Nodes holds workflow nodes when inspecting a workflow diff.
	Nodes []WorkflowNode `json:"nodes,omitempty"`
	// Connections holds workflow connections when inspecting a workflow diff.
	Connections json.RawMessage `json:"connections,omitempty"`
	// NodeGroups holds workflow node groups when inspecting a workflow diff.
	NodeGroups []WorkflowNodeGroup `json:"nodeGroups,omitempty"`
	// Settings holds workflow settings when inspecting a workflow diff.
	Settings json.RawMessage `json:"settings,omitempty"`
	// Data holds non-secret credential data when inspecting a credential diff.
	Data json.RawMessage `json:"data,omitempty"`
	// DataIsComplete reports whether all credential fields are present.
	DataIsComplete bool `json:"dataIsComplete,omitempty"`
	// OmittedFields lists redacted credential field names.
	OmittedFields []string `json:"omittedFields,omitempty"`
	// Columns holds data table columns when inspecting a data table diff.
	Columns []DataTableColumn `json:"columns,omitempty"`
	// Value holds the variable value when inspecting a variable diff.
	Value string `json:"value,omitempty"`
	// Icon holds project icon metadata when inspecting a project diff.
	Icon *ProjectIcon `json:"icon,omitempty"`
	// CustomTelemetryTags holds project telemetry tags when inspecting a project diff.
	CustomTelemetryTags []TelemetryTag `json:"customTelemetryTags,omitempty"`
}

// PromotionResourceDetail represents the detailed before/after diff for one
// promoted resource (project, folder, workflow, credential, dataTable,
// variable, or tag).
type PromotionResourceDetail struct {
	// Key is the unique resource key.
	Key string `json:"key"`
	// Type is "project", "folder", "workflow", "credential", "dataTable", "variable", or "tag".
	Type string `json:"type"`
	// Revision holds before and after revision hashes.
	Revision *PromotionResourceRevision `json:"revision,omitempty"`
	// Before holds the resource state before the change.
	Before *PromotionResourceSnapshot `json:"before,omitempty"`
	// After holds the resource state after the change.
	After *PromotionResourceSnapshot `json:"after,omitempty"`
	// DataTableChanges lists structured column/table diff operations when Type is "dataTable".
	DataTableChanges []PromotionDataTableChange `json:"dataTableChanges,omitempty"`
	// ValueHidden reports whether variable values were hidden when Type is "variable".
	ValueHidden bool `json:"valueHidden,omitempty"`
}

// PromotionResourceDetailsResponse is returned by
// [PromotionsService.GetInstanceApplyChangeDetails] and
// [PromotionsService.GetProjectChangeDetails].
type PromotionResourceDetailsResponse struct {
	// Details holds per-resource diff details.
	Details []PromotionResourceDetail `json:"details"`
	// MissingKeys lists requested keys that were not found.
	MissingKeys []string `json:"missingKeys,omitempty"`
}

// PromotionApplyRequest holds parameters for [PromotionsService.ApplyPackage],
// [PromotionsService.ContinueApplyPackage],
// [PromotionsService.ApplyProjectSelection], and
// [PromotionsService.ContinueApplyProjectSelection].
type PromotionApplyRequest struct {
	// ExpectedPreviewRevision is the preview revision token from changes.
	ExpectedPreviewRevision string `json:"expectedPreviewRevision"`
	// ExpectedSource pins the expected environment, branch, and commit SHA.
	ExpectedSource PromotionExpectedSource `json:"expectedSource"`
	// ConfirmDestructiveChanges confirms destructive data table changes on continue.
	ConfirmDestructiveChanges *bool `json:"confirmDestructiveChanges,omitempty"`
	// ConfirmMissingDependencies confirms proceeding with missing dependencies on continue.
	ConfirmMissingDependencies *bool `json:"confirmMissingDependencies,omitempty"`
	// WorkflowIDs selects workflows for project-scoped apply.
	WorkflowIDs []string `json:"workflowIds,omitempty"`
	// CredentialIDs selects credentials for project-scoped apply.
	CredentialIDs []string `json:"credentialIds,omitempty"`
	// FolderIDs selects folders for project-scoped apply.
	FolderIDs []string `json:"folderIds,omitempty"`
}

// PromotionApplyWorkflowPublishingCounts holds publishing outcome counts for
// applied workflows.
type PromotionApplyWorkflowPublishingCounts struct {
	// Published is the count of workflows published.
	Published int `json:"published,omitempty"`
	// Unpublished is the count of workflows unpublished.
	Unpublished int `json:"unpublished,omitempty"`
	// Unchanged is the count of workflows whose publish state did not change.
	Unchanged int `json:"unchanged,omitempty"`
	// Blocked is the count of workflows whose publishing was blocked.
	Blocked int `json:"blocked,omitempty"`
	// Failed is the count of workflows whose publishing failed.
	Failed int `json:"failed,omitempty"`
}

// PromotionApplyWorkflowCounts holds workflow counts in [PromotionApplyCounts].
type PromotionApplyWorkflowCounts struct {
	// Created is the count of created workflows.
	Created int `json:"created,omitempty"`
	// Updated is the count of updated workflows.
	Updated int `json:"updated,omitempty"`
	// Skipped is the count of skipped workflows.
	Skipped int `json:"skipped,omitempty"`
	// Moved is the count of moved workflows.
	Moved int `json:"moved,omitempty"`
	// Archived is the count of archived workflows.
	Archived int `json:"archived,omitempty"`
	// Deleted is the count of deleted workflows.
	Deleted int `json:"deleted,omitempty"`
	// Publishing holds workflow publishing counts.
	Publishing *PromotionApplyWorkflowPublishingCounts `json:"publishing,omitempty"`
}

// PromotionApplyFolderCounts holds folder counts in [PromotionApplyCounts].
type PromotionApplyFolderCounts struct {
	// Created is the count of created folders.
	Created int `json:"created,omitempty"`
	// Updated is the count of updated folders.
	Updated int `json:"updated,omitempty"`
	// Skipped is the count of skipped folders.
	Skipped int `json:"skipped,omitempty"`
	// Moved is the count of moved folders.
	Moved int `json:"moved,omitempty"`
	// Renamed is the count of renamed folders.
	Renamed int `json:"renamed,omitempty"`
	// Removed is the count of removed folders.
	Removed int `json:"removed,omitempty"`
}

// PromotionApplyProjectCounts holds project counts in [PromotionApplyCounts].
type PromotionApplyProjectCounts struct {
	// Created is the count of created projects.
	Created int `json:"created,omitempty"`
	// Updated is the count of updated projects.
	Updated int `json:"updated,omitempty"`
	// Skipped is the count of skipped projects.
	Skipped int `json:"skipped,omitempty"`
	// Deleted is the count of deleted projects.
	Deleted int `json:"deleted,omitempty"`
}

// PromotionApplyCredentialCounts holds credential counts in [PromotionApplyCounts].
type PromotionApplyCredentialCounts struct {
	// Matched is the count of matched credentials.
	Matched int `json:"matched,omitempty"`
	// Stubbed is the count of stubbed credentials.
	Stubbed int `json:"stubbed,omitempty"`
	// Updated is the count of updated credentials.
	Updated int `json:"updated,omitempty"`
}

// PromotionApplyTagCounts holds tag counts in [PromotionApplyCounts].
type PromotionApplyTagCounts struct {
	// Created is the count of created tags.
	Created int `json:"created,omitempty"`
	// Matched is the count of matched tags.
	Matched int `json:"matched,omitempty"`
	// Reconciled is the count of reconciled tags.
	Reconciled int `json:"reconciled,omitempty"`
	// Renamed is the count of renamed tags.
	Renamed int `json:"renamed,omitempty"`
	// Skipped is the count of skipped tags.
	Skipped int `json:"skipped,omitempty"`
}

// PromotionApplyVariableCounts holds variable counts in [PromotionApplyCounts].
type PromotionApplyVariableCounts struct {
	// Created is the count of created variables.
	Created int `json:"created,omitempty"`
	// Matched is the count of matched variables.
	Matched int `json:"matched,omitempty"`
	// Missing is the count of missing variables.
	Missing int `json:"missing,omitempty"`
	// Stubbed is the count of stubbed variables.
	Stubbed int `json:"stubbed,omitempty"`
	// Updated is the count of updated variables.
	Updated int `json:"updated,omitempty"`
}

// PromotionApplyCounts summarizes all entity counts from a completed apply.
type PromotionApplyCounts struct {
	// Workflows holds workflow apply counts.
	Workflows *PromotionApplyWorkflowCounts `json:"workflows,omitempty"`
	// Credentials holds credential apply counts.
	Credentials *PromotionApplyCredentialCounts `json:"credentials,omitempty"`
	// DataTables holds data table apply counts.
	DataTables *PackageImportDataTablesSummary `json:"dataTables,omitempty"`
	// Folders holds folder apply counts.
	Folders *PromotionApplyFolderCounts `json:"folders,omitempty"`
	// Projects holds project apply counts.
	Projects *PromotionApplyProjectCounts `json:"projects,omitempty"`
	// Tags holds tag apply counts.
	Tags *PromotionApplyTagCounts `json:"tags,omitempty"`
	// Variables holds variable apply counts.
	Variables *PromotionApplyVariableCounts `json:"variables,omitempty"`
}

// PromotionApplyResult is returned by apply and continue-apply operations.
// Status distinguishes between "applied", "blocked", "source-changed", and
// "preview-changed".
type PromotionApplyResult struct {
	// Status is "applied", "blocked", "source-changed", or "preview-changed".
	Status string `json:"status"`
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// Git holds the applied or inspected branch and commit SHA.
	Git *PromotionGitRef `json:"git,omitempty"`
	// Counts holds per-entity apply counts when Status is "applied".
	Counts *PromotionApplyCounts `json:"counts,omitempty"`
	// Check holds blocking conflicts when Status is "blocked".
	Check *PromotionApplyCheck `json:"check,omitempty"`
	// MissingDependencies lists missing dependencies when Status is "applied".
	MissingDependencies []PromotionMissingDependency `json:"missingDependencies,omitempty"`
	// Warnings lists non-blocking apply warnings when Status is "applied".
	Warnings []PromotionApplyWarning `json:"warnings,omitempty"`
}

// PromotionPromoteRequest holds parameters for
// [PromotionsService.PromotePackage] and
// [PromotionsService.PromoteProjectSelection].
type PromotionPromoteRequest struct {
	// CommitMessage is the Git commit message for the promotion.
	CommitMessage string `json:"commitMessage"`
	// ExpectedPreviewRevision is the preview revision token from changes/check.
	ExpectedPreviewRevision string `json:"expectedPreviewRevision,omitempty"`
	// ConfirmMissingDependencies confirms promoting despite missing dependencies.
	ConfirmMissingDependencies *bool `json:"confirmMissingDependencies,omitempty"`
	// Force forces promotion when true (instance-level promote).
	Force *bool `json:"force,omitempty"`
	// WorkflowIDs selects workflows for project-scoped promote.
	WorkflowIDs []string `json:"workflowIds,omitempty"`
	// CredentialIDs selects credentials for project-scoped promote.
	CredentialIDs []string `json:"credentialIds,omitempty"`
	// FolderIDs selects folders for project-scoped promote.
	FolderIDs []string `json:"folderIds,omitempty"`
}

// PromotionPromoteCheckResponse is returned by
// [PromotionsService.GetPromoteCheck].
type PromotionPromoteCheckResponse struct {
	// Revision is the preview revision token.
	Revision string `json:"revision"`
	// MissingDependencies lists missing dependencies.
	MissingDependencies []PromotionMissingDependency `json:"missingDependencies"`
	// Warnings lists non-blocking dependency warnings.
	Warnings []PromotionDependencyWarning `json:"warnings"`
}

// PromotionPromoteCounts holds per-entity counts for a completed promotion.
type PromotionPromoteCounts struct {
	// Workflows is the number of promoted workflows.
	Workflows int `json:"workflows"`
	// Credentials is the number of promoted credentials.
	Credentials int `json:"credentials"`
	// DataTables is the number of promoted data tables.
	DataTables int `json:"dataTables"`
	// Folders is the number of promoted folders.
	Folders int `json:"folders"`
	// Tags is the number of promoted tags.
	Tags int `json:"tags"`
	// Variables is the number of promoted variables.
	Variables int `json:"variables"`
}

// PromotionReviewRef links a completed promotion to its created review/MR.
type PromotionReviewRef struct {
	// ReviewID is the review identifier.
	ReviewID string `json:"reviewId"`
	// Number is the provider merge/pull request number.
	Number int `json:"number"`
	// WebURL is the browser URL of the review.
	WebURL string `json:"webUrl"`
}

// PromotionWarningLink represents a warning with an optional help URL.
type PromotionWarningLink struct {
	// Message is the warning text.
	Message string `json:"message"`
	// LinkURL is an optional documentation or detail URL.
	LinkURL string `json:"linkUrl,omitempty"`
}

// PromotionPromoteResult is returned by [PromotionsService.PromotePackage] and
// [PromotionsService.PromoteProjectSelection]. Status distinguishes between
// "promoted", "preview-changed", and "missing-dependencies".
type PromotionPromoteResult struct {
	// Status is "promoted", "preview-changed", or "missing-dependencies".
	Status string `json:"status"`
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// Git holds the created branch and commit SHA when Status is "promoted".
	Git *PromotionGitRef `json:"git,omitempty"`
	// Counts holds promoted entity counts when Status is "promoted".
	Counts *PromotionPromoteCounts `json:"counts,omitempty"`
	// Review holds review/MR metadata when reviews are enabled.
	Review *PromotionReviewRef `json:"review,omitempty"`
	// MissingDependencies lists missing dependencies.
	MissingDependencies []PromotionMissingDependency `json:"missingDependencies,omitempty"`
	// DependencyWarnings lists dependency warnings when Status is "missing-dependencies".
	DependencyWarnings []PromotionDependencyWarning `json:"dependencyWarnings,omitempty"`
	// Warnings lists non-blocking promotion warnings when Status is "promoted".
	Warnings []PromotionWarningLink `json:"warnings,omitempty"`
}

// PromotionReviewUser summarizes the requester or approver of a promotion
// review.
type PromotionReviewUser struct {
	// ID is the user identifier.
	ID string `json:"id"`
	// Email is the user email address.
	Email string `json:"email,omitempty"`
	// FirstName is the user first name.
	FirstName string `json:"firstName,omitempty"`
	// LastName is the user last name.
	LastName string `json:"lastName,omitempty"`
}

// PromotionReview represents a promotion review / merge request (v3+,
// Enterprise).
type PromotionReview struct {
	// ID is the unique review UUID.
	ID string `json:"id"`
	// Title is the review title.
	Title string `json:"title,omitempty"`
	// State is "open" or "closed".
	State string `json:"state"`
	// ReviewState is "open", "changes_requested", "merged", or "closed".
	ReviewState string `json:"reviewState"`
	// ReviewType is the provider review type (for example, "gitlab").
	ReviewType string `json:"reviewType"`
	// EnvironmentName is the promotion environment display name.
	EnvironmentName string `json:"environmentName,omitempty"`
	// BranchName is the Git branch name for the review.
	BranchName string `json:"branchName,omitempty"`
	// HeadCommitSHA is the latest commit SHA on the review branch.
	HeadCommitSHA string `json:"headCommitSha,omitempty"`
	// RunCommitSHA is the commit SHA evaluated in the last run.
	RunCommitSHA string `json:"runCommitSha,omitempty"`
	// HasConflicts reports whether the review has Git merge conflicts.
	HasConflicts bool `json:"hasConflicts"`
	// RemoteError holds a provider connectivity error code, if any.
	RemoteError string `json:"remoteError,omitempty"`
	// WebURL is the browser URL of the review on the Git provider.
	WebURL string `json:"webUrl,omitempty"`
	// Requester is the user who opened the review.
	Requester *PromotionReviewUser `json:"requester,omitempty"`
	// Approver is the user who approved the review, if any.
	Approver *PromotionReviewUser `json:"approver,omitempty"`
	// CreatedAt is the creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp string.
	UpdatedAt string `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [PromotionReview] and preserves unknown fields in Extra.
func (r *PromotionReview) UnmarshalJSON(data []byte) error {
	type alias PromotionReview
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// MarshalJSON encodes a [PromotionReview] including any unknown fields preserved in Extra.
func (r PromotionReview) MarshalJSON() ([]byte, error) {
	type alias PromotionReview
	return marshalWithExtra(alias(r), r.Extra)
}

// PromotionReviewListOptions configures [PromotionsService.ListReviews].
type PromotionReviewListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// State filters reviews by "open" or "closed".
	State string
}

// toQuery converts PromotionReviewListOptions into URL query parameters.
func (o PromotionReviewListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if o.State != "" {
		q.Set("state", o.State)
	}
	return q
}

// PromotionSettings configures instance-wide promotion permissions and review
// requirements (Enterprise).
type PromotionSettings struct {
	// ProjectEnvironments enables project-level promotion environments.
	ProjectEnvironments *bool `json:"projectEnvironments,omitempty"`
	// ReviewsEnabled enables promotion reviews.
	ReviewsEnabled *bool `json:"reviewsEnabled,omitempty"`
	// RequireApproval is "whenConfigured" or "alwaysRequired".
	RequireApproval string `json:"requireApproval,omitempty"`
	// WhoCanPromote is "instanceAdmins", "projectAdmins", or "projectAdminsAndEditors".
	WhoCanPromote string `json:"whoCanPromote,omitempty"`
	// WhoCanApply is "instanceAdmins", "projectAdmins", or "projectAdminsAndEditors".
	WhoCanApply string `json:"whoCanApply,omitempty"`
	// WhoCanApprove is "instanceAdmins", "projectAdmins", or "projectAdminsAndEditors".
	WhoCanApprove string `json:"whoCanApprove,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [PromotionSettings] and preserves unknown fields in Extra.
func (s *PromotionSettings) UnmarshalJSON(data []byte) error {
	type alias PromotionSettings
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes a [PromotionSettings] including any unknown fields preserved in Extra.
func (s PromotionSettings) MarshalJSON() ([]byte, error) {
	type alias PromotionSettings
	return marshalWithExtra(alias(s), s.Extra)
}

// --- Environments (16 operations) ---

// ListEnvironments returns a page of promotion environments (Enterprise).
func (s *PromotionsService) ListEnvironments(ctx context.Context, opts PromotionEnvironmentListOptions) (Page[PromotionEnvironment], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[PromotionEnvironment]{}, nil, err
	}
	var out Page[PromotionEnvironment]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "environments"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// promotionRemoteWrite holds only the writable fields of [PromotionRemote]
// (omitting read-only repositoryPath).
type promotionRemoteWrite struct {
	// RemoteURL is the Git repository remote URL.
	RemoteURL string `json:"remoteUrl"`
	// SchemaVersion is the remote schema version (1).
	SchemaVersion int `json:"schemaVersion"`
}

// promotionEnvCreatePayload holds only the writable fields accepted by
// POST /promotions/environments.
type promotionEnvCreatePayload struct {
	// Name is the environment display name.
	Name string `json:"name"`
	// Scope is "instance" or "projects".
	Scope string `json:"scope,omitempty"`
	// Direction is "apply" or "promote".
	Direction string `json:"direction,omitempty"`
	// ProviderID is the Git provider identifier.
	ProviderID string `json:"providerId,omitempty"`
	// Remote configures the Git remote.
	Remote promotionRemoteWrite `json:"remote"`
	// Settings configures branch settings.
	Settings PromotionEnvironmentSettings `json:"settings"`
}

// promotionEnvUpdatePayload holds only the writable fields accepted by
// PUT /promotions/environments/{promotionEnvironmentId}.
type promotionEnvUpdatePayload struct {
	// Name is the environment display name.
	Name string `json:"name"`
	// ProviderID is the Git provider identifier.
	ProviderID string `json:"providerId,omitempty"`
	// Remote configures the Git remote.
	Remote promotionRemoteWrite `json:"remote"`
	// Settings configures branch settings.
	Settings PromotionEnvironmentSettings `json:"settings"`
}

// CreateEnvironment creates a new promotion environment (Enterprise).
// Read-only fields and Extra on in are omitted.
func (s *PromotionsService) CreateEnvironment(ctx context.Context, in PromotionEnvironment, opts ...CallOption) (*PromotionEnvironment, *Response, error) {
	payload := promotionEnvCreatePayload{
		Name:       in.Name,
		Scope:      in.Scope,
		Direction:  in.Direction,
		ProviderID: in.ProviderID,
		Remote: promotionRemoteWrite{
			RemoteURL:     in.Remote.RemoteURL,
			SchemaVersion: in.Remote.SchemaVersion,
		},
		Settings: in.Settings,
	}
	var out PromotionEnvironment
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"promotions", "environments"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetEnvironment retrieves a promotion environment by UUID (Enterprise).
func (s *PromotionsService) GetEnvironment(ctx context.Context, environmentID string) (*PromotionEnvironment, *Response, error) {
	var out PromotionEnvironment
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "environments", environmentID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateEnvironment updates a promotion environment by UUID (Enterprise).
// Read-only fields and Extra on in are omitted.
func (s *PromotionsService) UpdateEnvironment(ctx context.Context, environmentID string, in PromotionEnvironment, opts ...CallOption) (*PromotionEnvironment, *Response, error) {
	payload := promotionEnvUpdatePayload{
		Name:       in.Name,
		ProviderID: in.ProviderID,
		Remote: promotionRemoteWrite{
			RemoteURL:     in.Remote.RemoteURL,
			SchemaVersion: in.Remote.SchemaVersion,
		},
		Settings: in.Settings,
	}
	var out PromotionEnvironment
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"promotions", "environments", environmentID}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteEnvironment permanently deletes a promotion environment (Enterprise).
// This operation deletes configuration and is never retried automatically
// unless [WithIdempotencyKey] is supplied.
func (s *PromotionsService) DeleteEnvironment(ctx context.Context, environmentID string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"promotions", "environments", environmentID}, nil, nil, nil, opts...)
}

// ApplyPackage applies promoted changes to an instance environment (Enterprise).
// Because apply mutates workflows and credentials, it is never retried
// automatically unless [WithIdempotencyKey] is supplied.
func (s *PromotionsService) ApplyPackage(ctx context.Context, environmentID string, in PromotionApplyRequest, opts ...CallOption) (*PromotionApplyResult, *Response, error) {
	var out PromotionApplyResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"promotions", "environments", environmentID, "apply"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ContinueApplyPackage continues an instance apply after confirming warnings or
// destructive changes (Enterprise). Never retried automatically unless
// [WithIdempotencyKey] is supplied.
func (s *PromotionsService) ContinueApplyPackage(ctx context.Context, environmentID string, in PromotionApplyRequest, opts ...CallOption) (*PromotionApplyResult, *Response, error) {
	var out PromotionApplyResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"promotions", "environments", environmentID, "apply", "continue"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetInstanceApplyChanges previews pending apply changes for an environment (Enterprise).
func (s *PromotionsService) GetInstanceApplyChanges(ctx context.Context, environmentID string) (*PromotionChangesResponse, *Response, error) {
	var out PromotionChangesResponse
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "environments", environmentID, "changes"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetInstanceApplyChangeDetails fetches detailed diffs for selected keys in an
// environment apply preview (Enterprise).
func (s *PromotionsService) GetInstanceApplyChangeDetails(ctx context.Context, environmentID string, in PromotionChangeDetailsRequest, opts ...CallOption) (*PromotionResourceDetailsResponse, *Response, error) {
	var out PromotionResourceDetailsResponse
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"promotions", "environments", environmentID, "changes", "details"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ConnectCheckout initializes or connects the local Git checkout for an
// environment (Enterprise).
func (s *PromotionsService) ConnectCheckout(ctx context.Context, environmentID string, opts ...CallOption) (*PromotionCheckoutStatus, *Response, error) {
	var out PromotionCheckoutStatus
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"promotions", "environments", environmentID, "connect"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DisconnectCheckout disconnects the local Git checkout for an environment (Enterprise).
func (s *PromotionsService) DisconnectCheckout(ctx context.Context, environmentID string, opts ...CallOption) (*PromotionCheckoutStatus, *Response, error) {
	var out PromotionCheckoutStatus
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"promotions", "environments", environmentID, "disconnect"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetMissingProjects returns projects referenced in the environment branch that
// do not exist locally (Enterprise).
func (s *PromotionsService) GetMissingProjects(ctx context.Context, environmentID string) (*PromotionMissingProjectsResponse, *Response, error) {
	var out PromotionMissingProjectsResponse
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "environments", environmentID, "missing-projects"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetEnvironmentProjects returns the project IDs linked to an environment (Enterprise).
func (s *PromotionsService) GetEnvironmentProjects(ctx context.Context, environmentID string) (*PromotionEnvironmentProjectsResponse, *Response, error) {
	var out PromotionEnvironmentProjectsResponse
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "environments", environmentID, "projects"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// AddProjectToEnvironment binds a project to a promotion environment (Enterprise).
func (s *PromotionsService) AddProjectToEnvironment(ctx context.Context, environmentID, projectID string, opts ...CallOption) (*PromotionEnvironmentProjectBinding, *Response, error) {
	var out PromotionEnvironmentProjectBinding
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"promotions", "environments", environmentID, "projects", projectID}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// RemoveProjectFromEnvironment unbinds a project from a promotion environment (Enterprise).
// Never retried automatically unless [WithIdempotencyKey] is supplied.
func (s *PromotionsService) RemoveProjectFromEnvironment(ctx context.Context, environmentID, projectID string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"promotions", "environments", environmentID, "projects", projectID}, nil, nil, nil, opts...)
}

// PromotePackage promotes instance changes to the environment's Git repository (Enterprise).
func (s *PromotionsService) PromotePackage(ctx context.Context, environmentID string, in PromotionPromoteRequest, opts ...CallOption) (*PromotionPromoteResult, *Response, error) {
	var out PromotionPromoteResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"promotions", "environments", environmentID, "promote"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetPromoteCheck checks for missing dependencies before promoting (Enterprise).
func (s *PromotionsService) GetPromoteCheck(ctx context.Context, environmentID string) (*PromotionPromoteCheckResponse, *Response, error) {
	var out PromotionPromoteCheckResponse
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "environments", environmentID, "promote", "check"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// --- Project Promotions (5 operations) ---

// ApplyProjectSelection applies selected promoted resources to a project (Enterprise).
// Never retried automatically unless [WithIdempotencyKey] is supplied.
func (s *PromotionsService) ApplyProjectSelection(ctx context.Context, projectID string, in PromotionApplyRequest, opts ...CallOption) (*PromotionApplyResult, *Response, error) {
	var out PromotionApplyResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"promotions", "projects", projectID, "apply"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ContinueApplyProjectSelection continues a project-scoped apply after
// confirming warnings or destructive changes (Enterprise). Never retried
// automatically unless [WithIdempotencyKey] is supplied.
func (s *PromotionsService) ContinueApplyProjectSelection(ctx context.Context, projectID string, in PromotionApplyRequest, opts ...CallOption) (*PromotionApplyResult, *Response, error) {
	var out PromotionApplyResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"promotions", "projects", projectID, "apply", "continue"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProjectChanges previews pending project promotion changes for direction
// ("apply" or "promote") (Enterprise).
func (s *PromotionsService) GetProjectChanges(ctx context.Context, projectID, direction string) (*PromotionChangesResponse, *Response, error) {
	var out PromotionChangesResponse
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "projects", projectID, "changes", direction}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProjectChangeDetails fetches detailed diffs for selected keys in a project
// promotion preview (Enterprise).
func (s *PromotionsService) GetProjectChangeDetails(ctx context.Context, projectID, direction string, in PromotionChangeDetailsRequest, opts ...CallOption) (*PromotionResourceDetailsResponse, *Response, error) {
	var out PromotionResourceDetailsResponse
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"promotions", "projects", projectID, "changes", direction, "details"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// PromoteProjectSelection promotes selected project resources (Enterprise).
func (s *PromotionsService) PromoteProjectSelection(ctx context.Context, projectID string, in PromotionPromoteRequest, opts ...CallOption) (*PromotionPromoteResult, *Response, error) {
	var out PromotionPromoteResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"promotions", "projects", projectID, "promote"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// --- Providers (7 operations) ---

// ListProviders returns a page of Git promotion providers (Enterprise).
func (s *PromotionsService) ListProviders(ctx context.Context, opts ListOptions) (Page[PromotionProvider], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[PromotionProvider]{}, nil, err
	}
	var out Page[PromotionProvider]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "providers"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// CreateProvider creates a new Git promotion provider (Enterprise).
func (s *PromotionsService) CreateProvider(ctx context.Context, in PromotionProviderCreate, opts ...CallOption) (*PromotionProviderCreateResponse, *Response, error) {
	var out PromotionProviderCreateResponse
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"promotions", "providers"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProvider retrieves a Git promotion provider by ID (Enterprise).
func (s *PromotionsService) GetProvider(ctx context.Context, providerID string) (*PromotionProvider, *Response, error) {
	var out PromotionProvider
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "providers", providerID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateProvider updates a Git promotion provider by ID (Enterprise).
func (s *PromotionsService) UpdateProvider(ctx context.Context, providerID string, in PromotionProviderUpdate, opts ...CallOption) (*PromotionProvider, *Response, error) {
	var out PromotionProvider
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"promotions", "providers", providerID}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteProvider permanently deletes a Git promotion provider (Enterprise).
// Never retried automatically unless [WithIdempotencyKey] is supplied.
func (s *PromotionsService) DeleteProvider(ctx context.Context, providerID string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"promotions", "providers", providerID}, nil, nil, nil, opts...)
}

// ListProviderRepositories lists repositories accessible through a provider (Enterprise).
func (s *PromotionsService) ListProviderRepositories(ctx context.Context, providerID string, opts PromotionSearchOptions) (Page[PromotionRepository], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[PromotionRepository]{}, nil, err
	}
	var out Page[PromotionRepository]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "providers", providerID, "repositories"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// ListProviderRepositoryBranches lists branches of a provider repository (Enterprise).
func (s *PromotionsService) ListProviderRepositoryBranches(ctx context.Context, providerID, repositoryID string, opts PromotionSearchOptions) (Page[PromotionBranch], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[PromotionBranch]{}, nil, err
	}
	var out Page[PromotionBranch]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "providers", providerID, "repositories", repositoryID, "branches"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// --- Reviews (2 operations, v3+) ---

// ListReviews returns a page of promotion reviews (v3+, Enterprise).
func (s *PromotionsService) ListReviews(ctx context.Context, opts PromotionReviewListOptions) (Page[PromotionReview], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[PromotionReview]{}, nil, err
	}
	var out Page[PromotionReview]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "reviews"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// GetReview retrieves a promotion review by UUID (v3+, Enterprise).
func (s *PromotionsService) GetReview(ctx context.Context, reviewID string) (*PromotionReview, *Response, error) {
	var out PromotionReview
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "reviews", reviewID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// --- Settings (2 operations) ---

// GetSettings retrieves global promotion settings (Enterprise).
func (s *PromotionsService) GetSettings(ctx context.Context) (*PromotionSettings, *Response, error) {
	var out PromotionSettings
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"promotions", "settings"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateSettings updates global promotion settings (Enterprise). Root Extra
// fields on in are omitted because the schema forbids additional properties.
func (s *PromotionsService) UpdateSettings(ctx context.Context, in PromotionSettings, opts ...CallOption) (*PromotionSettings, *Response, error) {
	type promotionSettingsWrite PromotionSettings
	var out PromotionSettings
	resp, err := s.client.doAPI(ctx, http.MethodPatch, []string{"promotions", "settings"}, nil, promotionSettingsWrite(in), &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
