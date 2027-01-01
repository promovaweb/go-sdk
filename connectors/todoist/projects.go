package todoist

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ProjectsService provides access to all 16 Todoist API v1 project endpoints.
type ProjectsService struct {
	// client is the parent Todoist API client.
	client *Client
}

// ProjectViewStyle identifies how a project is displayed in Todoist.
type ProjectViewStyle string

// Supported project view styles.
const (
	// ProjectViewStyleList displays tasks as a list.
	ProjectViewStyleList ProjectViewStyle = "list"
	// ProjectViewStyleBoard displays tasks as a Kanban board.
	ProjectViewStyleBoard ProjectViewStyle = "board"
	// ProjectViewStyleCalendar displays tasks on a calendar.
	ProjectViewStyleCalendar ProjectViewStyle = "calendar"
	// ProjectViewStyleTable displays tasks in a table.
	ProjectViewStyleTable ProjectViewStyle = "table"
)

// ProjectVisibility identifies the visibility level of a project.
type ProjectVisibility string

// Supported project visibility levels.
const (
	// ProjectVisibilityRestricted restricts access to invited collaborators.
	ProjectVisibilityRestricted ProjectVisibility = "restricted"
	// ProjectVisibilityTeam opens access to workspace members.
	ProjectVisibilityTeam ProjectVisibility = "team"
	// ProjectVisibilityPublic enables public link access.
	ProjectVisibilityPublic ProjectVisibility = "public"
)

// ProjectStatus represents the lifecycle status of a workspace project.
type ProjectStatus string

// Supported workspace project statuses.
const (
	// ProjectStatusPlanned marks a planned project.
	ProjectStatusPlanned ProjectStatus = "PLANNED"
	// ProjectStatusInProgress marks an active project.
	ProjectStatusInProgress ProjectStatus = "IN_PROGRESS"
	// ProjectStatusPaused marks a paused project.
	ProjectStatusPaused ProjectStatus = "PAUSED"
	// ProjectStatusCompleted marks a completed project.
	ProjectStatusCompleted ProjectStatus = "COMPLETED"
	// ProjectStatusCanceled marks a canceled project.
	ProjectStatusCanceled ProjectStatus = "CANCELED"
)

// ProjectAccessConfiguration holds visibility-specific access settings.
type ProjectAccessConfiguration struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// DisableDuplication prevents public viewers from duplicating the project.
	DisableDuplication bool `json:"disable_duplication,omitempty"`
	// HideCollaboratorDetails hides collaborator identities from public viewers.
	HideCollaboratorDetails bool `json:"hide_collaborator_details,omitempty"`
}

// UnmarshalJSON decodes a [ProjectAccessConfiguration] while preserving unknown fields.
func (c *ProjectAccessConfiguration) UnmarshalJSON(data []byte) error {
	type alias ProjectAccessConfiguration
	return unmarshalWithUnknown(data, (*alias)(c), &c.ExtraFields)
}

// MarshalJSON encodes c while preserving any unknown JSON fields.
func (c ProjectAccessConfiguration) MarshalJSON() ([]byte, error) {
	type alias ProjectAccessConfiguration
	return marshalWithUnknown(alias(c), c.ExtraFields)
}

// ProjectAccess describes a project's visibility and configuration.
type ProjectAccess struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Visibility is the project visibility ("restricted", "team", or "public").
	Visibility ProjectVisibility `json:"visibility"`
	// Configuration holds visibility-specific flags.
	Configuration ProjectAccessConfiguration `json:"configuration"`
}

// UnmarshalJSON decodes a [ProjectAccess] while preserving unknown fields.
func (a *ProjectAccess) UnmarshalJSON(data []byte) error {
	type alias ProjectAccess
	return unmarshalWithUnknown(data, (*alias)(a), &a.ExtraFields)
}

// MarshalJSON encodes a while preserving any unknown JSON fields.
func (a ProjectAccess) MarshalJSON() ([]byte, error) {
	type alias ProjectAccess
	return marshalWithUnknown(alias(a), a.ExtraFields)
}

// Project represents a personal or workspace Todoist project returned by REST
// and Sync API v1 endpoints.
type Project struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 project identifier.
	ID string `json:"id"`
	// Name is the project name.
	Name string `json:"name"`
	// Description is the project description.
	Description string `json:"description"`
	// Color is the project color identifier.
	Color string `json:"color"`
	// Icon is the optional project icon name.
	Icon string `json:"icon,omitempty"`
	// ViewStyle is the project layout style ("list", "board", "calendar", "table").
	ViewStyle string `json:"view_style"`
	// ParentID is the parent project ID for personal subprojects.
	ParentID string `json:"parent_id,omitempty"`
	// WorkspaceID is the workspace ID for workspace projects.
	WorkspaceID string `json:"workspace_id,omitempty"`
	// FolderID is the folder ID for workspace projects.
	FolderID string `json:"folder_id,omitempty"`
	// ChildOrder is the sibling order returned by Sync and import views.
	ChildOrder int `json:"child_order,omitempty"`
	// DefaultOrder is the default order returned by Sync and import views.
	DefaultOrder int `json:"default_order,omitempty"`
	// OrderKey is the fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
	// DefaultOrderKey is the default fractional indexing sort key.
	DefaultOrderKey string `json:"default_order_key,omitempty"`
	// PublicKey is the public sharing key of the project.
	PublicKey string `json:"public_key"`
	// Role is the current user's role in the project, if shared.
	Role string `json:"role,omitempty"`
	// CollaboratorRoleDefault is the default role granted to workspace collaborators.
	CollaboratorRoleDefault string `json:"collaborator_role_default,omitempty"`
	// Status is the workspace project status.
	Status ProjectStatus `json:"status,omitempty"`
	// Access holds the project's visibility and access configuration.
	Access *ProjectAccess `json:"access,omitempty"`
	// CanAssignTasks reports whether tasks can be assigned in this project.
	CanAssignTasks bool `json:"can_assign_tasks"`
	// CanComment reports whether comments are allowed in this project.
	CanComment bool `json:"can_comment"`
	// InboxProject reports whether this is the user's Inbox project.
	InboxProject bool `json:"inbox_project,omitempty"`
	// IsArchived reports whether the project is archived.
	IsArchived bool `json:"is_archived"`
	// IsCollapsed reports whether subprojects are collapsed.
	IsCollapsed bool `json:"is_collapsed"`
	// IsDeleted reports whether the project is deleted.
	IsDeleted bool `json:"is_deleted"`
	// IsFavorite reports whether the project is marked as a favorite.
	IsFavorite bool `json:"is_favorite"`
	// IsFrozen reports whether the project is frozen due to plan limits.
	IsFrozen bool `json:"is_frozen"`
	// IsShared reports whether the project is shared with other users.
	IsShared bool `json:"is_shared"`
	// IsInviteOnly reports whether a workspace project requires an explicit invite.
	IsInviteOnly *bool `json:"is_invite_only,omitempty"`
	// IsLinkSharingEnabled reports whether link sharing is enabled.
	IsLinkSharingEnabled bool `json:"is_link_sharing_enabled,omitempty"`
	// IsPendingDefaultCollaboratorInvites reports whether default collaborator invites are pending.
	IsPendingDefaultCollaboratorInvites bool `json:"is_pending_default_collaborator_invites,omitempty"`
	// IsProjectInsightsEnabled reports whether project insights are enabled.
	IsProjectInsightsEnabled bool `json:"is_project_insights_enabled,omitempty"`
	// CreatorUID is the user ID that created the project.
	CreatorUID string `json:"creator_uid,omitempty"`
	// CreatedAt is the RFC 3339 creation timestamp.
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt is the RFC 3339 last update timestamp.
	UpdatedAt string `json:"updated_at,omitempty"`
}

// UnmarshalJSON decodes a [Project] while preserving unknown JSON fields.
func (p *Project) UnmarshalJSON(data []byte) error {
	type alias Project
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p Project) MarshalJSON() ([]byte, error) {
	type alias Project
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// ProjectListOptions configures [ProjectsService.List] and
// [ProjectsService.All].
type ProjectListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// FolderID optionally filters workspace projects by folder ID.
	FolderID *int64
	// WorkspaceID optionally filters projects by workspace ID.
	WorkspaceID *int64
}

// toQuery encodes o into URL query parameters.
func (o ProjectListOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyQuery(q)
	if o.FolderID != nil {
		q.Set("folder_id", strconv.FormatInt(*o.FolderID, 10))
	}
	if o.WorkspaceID != nil {
		q.Set("workspace_id", strconv.FormatInt(*o.WorkspaceID, 10))
	}
	return q
}

// ProjectSearchOptions configures [ProjectsService.Search].
type ProjectSearchOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// Query is the search query string (required).
	Query string
}

// ProjectCreate is the request body for [ProjectsService.Create].
type ProjectCreate struct {
	// Name is the project name (required).
	Name string `json:"name"`
	// Description is an optional project description.
	Description string `json:"description,omitempty"`
	// ParentID nests this project under a parent project.
	ParentID string `json:"parent_id,omitempty"`
	// WorkspaceID creates the project inside a workspace.
	WorkspaceID *int64 `json:"workspace_id,omitempty"`
	// Color is the color name or numeric color ID.
	Color FlexString `json:"color,omitempty"`
	// Icon is an optional project icon name.
	Icon string `json:"icon,omitempty"`
	// IsFavorite marks the project as a favorite when true.
	IsFavorite *bool `json:"is_favorite,omitempty"`
	// ViewStyle sets the initial layout style ("list", "board", "calendar", "table").
	ViewStyle ProjectViewStyle `json:"view_style,omitempty"`
	// OrderKey sets the fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
	// DefaultOrderKey sets the default fractional indexing sort key.
	DefaultOrderKey string `json:"default_order_key,omitempty"`
}

// ProjectUpdate is the request body for [ProjectsService.Update]
// (POST /api/v1/projects/{project_id}).
type ProjectUpdate struct {
	// Name updates the project name.
	Name Optional[string] `json:"name,omitzero"`
	// Description updates or clears the project description.
	Description Optional[string] `json:"description,omitzero"`
	// Color updates the project color.
	Color Optional[FlexString] `json:"color,omitzero"`
	// Icon updates or clears the project icon.
	Icon Optional[string] `json:"icon,omitzero"`
	// FolderID moves a workspace project to a folder or clears it with [Null].
	FolderID Optional[int64] `json:"folder_id,omitzero"`
	// IsCollapsed updates whether subprojects are collapsed.
	IsCollapsed Optional[bool] `json:"is_collapsed,omitzero"`
	// IsFavorite updates whether the project is a favorite.
	IsFavorite Optional[bool] `json:"is_favorite,omitzero"`
	// ViewStyle updates the project layout style.
	ViewStyle Optional[ProjectViewStyle] `json:"view_style,omitzero"`
	// OrderKey updates the fractional indexing sort key.
	OrderKey Optional[string] `json:"order_key,omitzero"`
	// DefaultOrderKey updates the default fractional indexing sort key.
	DefaultOrderKey Optional[string] `json:"default_order_key,omitzero"`
}

// Collaborator represents a user collaborating on a shared project.
type Collaborator struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the collaborator's user ID.
	ID string `json:"id"`
	// Name is the collaborator's display name.
	Name string `json:"name"`
	// Email is the collaborator's email address.
	Email string `json:"email"`
}

// UnmarshalJSON decodes a [Collaborator] while preserving unknown fields.
func (c *Collaborator) UnmarshalJSON(data []byte) error {
	type alias Collaborator
	return unmarshalWithUnknown(data, (*alias)(c), &c.ExtraFields)
}

// MarshalJSON encodes c while preserving any unknown JSON fields.
func (c Collaborator) MarshalJSON() ([]byte, error) {
	type alias Collaborator
	return marshalWithUnknown(alias(c), c.ExtraFields)
}

// CollaboratorListOptions configures [ProjectsService.ListCollaborators].
type CollaboratorListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// PublicKey is an optional public project sharing key.
	PublicKey string
}

// ActionView describes a single permission action name.
type ActionView struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Name is the permission action identifier.
	Name string `json:"name"`
}

// UnmarshalJSON decodes an [ActionView] while preserving unknown fields.
func (a *ActionView) UnmarshalJSON(data []byte) error {
	type alias ActionView
	return unmarshalWithUnknown(data, (*alias)(a), &a.ExtraFields)
}

// MarshalJSON encodes a while preserving any unknown JSON fields.
func (a ActionView) MarshalJSON() ([]byte, error) {
	type alias ActionView
	return marshalWithUnknown(alias(a), a.ExtraFields)
}

// RoleView maps a collaborator or workspace role to its permitted actions.
type RoleView struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Name is the role name (e.g., "ADMIN", "READ_WRITE", "MEMBER").
	Name string `json:"name"`
	// Actions lists the actions permitted for this role.
	Actions []ActionView `json:"actions"`
}

// UnmarshalJSON decodes a [RoleView] while preserving unknown fields.
func (r *RoleView) UnmarshalJSON(data []byte) error {
	type alias RoleView
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r RoleView) MarshalJSON() ([]byte, error) {
	type alias RoleView
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// ProjectPermissions is the response returned by [ProjectsService.Permissions].
type ProjectPermissions struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectCollaboratorActions maps project collaborator roles to actions.
	ProjectCollaboratorActions []RoleView `json:"project_collaborator_actions"`
	// WorkspaceCollaboratorActions maps workspace collaborator roles to actions.
	WorkspaceCollaboratorActions []RoleView `json:"workspace_collaborator_actions"`
}

// UnmarshalJSON decodes [ProjectPermissions] while preserving unknown fields.
func (p *ProjectPermissions) UnmarshalJSON(data []byte) error {
	type alias ProjectPermissions
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p ProjectPermissions) MarshalJSON() ([]byte, error) {
	type alias ProjectPermissions
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// EffectScope describes the scope of a user status effect.
type EffectScope struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Mode is the effect scope mode (typically "all").
	Mode string `json:"mode,omitempty"`
}

// UnmarshalJSON decodes an [EffectScope] while preserving unknown fields.
func (e *EffectScope) UnmarshalJSON(data []byte) error {
	type alias EffectScope
	return unmarshalWithUnknown(data, (*alias)(e), &e.ExtraFields)
}

// MarshalJSON encodes e while preserving any unknown JSON fields.
func (e EffectScope) MarshalJSON() ([]byte, error) {
	type alias EffectScope
	return marshalWithUnknown(alias(e), e.ExtraFields)
}

// UserStatusEffect represents a single pause effect inside [UserStatusEffects].
type UserStatusEffect struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Scope defines what is affected by this status effect.
	Scope EffectScope `json:"scope"`
}

// UnmarshalJSON decodes a [UserStatusEffect] while preserving unknown fields.
func (e *UserStatusEffect) UnmarshalJSON(data []byte) error {
	type alias UserStatusEffect
	return unmarshalWithUnknown(data, (*alias)(e), &e.ExtraFields)
}

// MarshalJSON encodes e while preserving any unknown JSON fields.
func (e UserStatusEffect) MarshalJSON() ([]byte, error) {
	type alias UserStatusEffect
	return marshalWithUnknown(alias(e), e.ExtraFields)
}

// UserStatusEffects describes active side effects of a user's status.
type UserStatusEffects struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// PauseActivity pauses activity tracking when set.
	PauseActivity *UserStatusEffect `json:"pause_activity,omitempty"`
	// PauseNotifications pauses notifications when set.
	PauseNotifications *UserStatusEffect `json:"pause_notifications,omitempty"`
}

// UnmarshalJSON decodes [UserStatusEffects] while preserving unknown fields.
func (e *UserStatusEffects) UnmarshalJSON(data []byte) error {
	type alias UserStatusEffects
	return unmarshalWithUnknown(data, (*alias)(e), &e.ExtraFields)
}

// MarshalJSON encodes e while preserving any unknown JSON fields.
func (e UserStatusEffects) MarshalJSON() ([]byte, error) {
	type alias UserStatusEffects
	return marshalWithUnknown(alias(e), e.ExtraFields)
}

// UserStatus represents a collaborator's current status message and effects.
type UserStatus struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ActiveUntil is the RFC 3339 expiration timestamp of the status.
	ActiveUntil string `json:"active_until,omitempty"`
	// Emoji is the status emoji.
	Emoji string `json:"emoji,omitempty"`
	// Message is the status text.
	Message string `json:"message,omitempty"`
	// Effects holds active pause effects.
	Effects UserStatusEffects `json:"effects"`
}

// UnmarshalJSON decodes a [UserStatus] while preserving unknown fields.
func (s *UserStatus) UnmarshalJSON(data []byte) error {
	type alias UserStatus
	return unmarshalWithUnknown(data, (*alias)(s), &s.ExtraFields)
}

// MarshalJSON encodes s while preserving any unknown JSON fields.
func (s UserStatus) MarshalJSON() ([]byte, error) {
	type alias UserStatus
	return marshalWithUnknown(alias(s), s.ExtraFields)
}

// ExposedCollaborator represents a detailed collaborator returned by
// [ProjectsService.Join].
type ExposedCollaborator struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the collaborator's user ID.
	ID string `json:"id"`
	// Email is the collaborator's email address.
	Email string `json:"email"`
	// FullName is the collaborator's display name.
	FullName string `json:"full_name"`
	// ImageID is the collaborator's avatar image ID, if any.
	ImageID string `json:"image_id,omitempty"`
	// Timezone is the collaborator's IANA timezone name.
	Timezone string `json:"timezone"`
	// IsAgent reports whether the collaborator is an agent account.
	IsAgent bool `json:"is_agent,omitempty"`
	// IsDeleted reports whether the collaborator account is deleted.
	IsDeleted bool `json:"is_deleted,omitempty"`
	// Status holds the collaborator's current status, if set.
	Status *UserStatus `json:"status,omitempty"`
}

// UnmarshalJSON decodes an [ExposedCollaborator] while preserving unknown fields.
func (c *ExposedCollaborator) UnmarshalJSON(data []byte) error {
	type alias ExposedCollaborator
	return unmarshalWithUnknown(data, (*alias)(c), &c.ExtraFields)
}

// MarshalJSON encodes c while preserving any unknown JSON fields.
func (c ExposedCollaborator) MarshalJSON() ([]byte, error) {
	type alias ExposedCollaborator
	return marshalWithUnknown(alias(c), c.ExtraFields)
}

// CollaboratorState describes a collaborator's invitation or membership state
// on a shared project returned by [ProjectsService.Join].
type CollaboratorState struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the shared project ID.
	ProjectID string `json:"project_id,omitempty"`
	// UserID is the collaborator's user ID.
	UserID string `json:"user_id,omitempty"`
	// State is the membership state (for example, "active" or "invited").
	State string `json:"state,omitempty"`
	// IsDeleted reports whether the collaborator relationship is deleted.
	IsDeleted bool `json:"is_deleted,omitempty"`
}

// UnmarshalJSON decodes a [CollaboratorState] while preserving unknown fields.
func (c *CollaboratorState) UnmarshalJSON(data []byte) error {
	type alias CollaboratorState
	return unmarshalWithUnknown(data, (*alias)(c), &c.ExtraFields)
}

// MarshalJSON encodes c while preserving any unknown JSON fields.
func (c CollaboratorState) MarshalJSON() ([]byte, error) {
	type alias CollaboratorState
	return marshalWithUnknown(alias(c), c.ExtraFields)
}

// ProjectJoinResponse is returned by [ProjectsService.Join].
type ProjectJoinResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Project is the joined project, if present.
	Project *Project `json:"project,omitempty"`
	// Folder is the project's workspace folder, if any.
	Folder *Folder `json:"folder,omitempty"`
	// Sections lists the project's sections.
	Sections []Section `json:"sections"`
	// Tasks lists the project's tasks.
	Tasks []Task `json:"tasks"`
	// Comments lists the project-level comments.
	Comments []Comment `json:"comments"`
	// Subprojects lists any child subprojects.
	Subprojects []Project `json:"subprojects"`
	// Collaborators lists collaborators on the project.
	Collaborators []ExposedCollaborator `json:"collaborators"`
	// CollaboratorStates lists collaborator membership states on the project.
	CollaboratorStates []CollaboratorState `json:"collaborator_states"`
}

// UnmarshalJSON decodes a [ProjectJoinResponse] while preserving unknown fields.
func (r *ProjectJoinResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectJoinResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r ProjectJoinResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectJoinResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// ProjectFromTemplateRequest is the request body for
// [ProjectsService.CreateFromTemplate] (POST /api/v1/projects/from_template).
type ProjectFromTemplateRequest struct {
	// TemplateID is the source template ID (required).
	TemplateID string `json:"template_id"`
	// Name is the optional name for the created project.
	Name string `json:"name,omitempty"`
	// Locale is the optional locale code (for example, "en").
	Locale string `json:"locale,omitempty"`
	// WorkspaceID optionally creates the project inside a workspace.
	WorkspaceID string `json:"workspace_id,omitempty"`
	// FolderID optionally places the project inside a workspace folder.
	FolderID string `json:"folder_id,omitempty"`
}

// ProjectImportCreateResult is returned by [ProjectsService.CreateFromTemplate].
type ProjectImportCreateResult struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the newly created project ID.
	ProjectID string `json:"project_id"`
	// Status is the import status string ("ok").
	Status string `json:"status"`
}

// UnmarshalJSON decodes a [ProjectImportCreateResult] while preserving unknown fields.
func (r *ProjectImportCreateResult) UnmarshalJSON(data []byte) error {
	type alias ProjectImportCreateResult
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r ProjectImportCreateResult) MarshalJSON() ([]byte, error) {
	type alias ProjectImportCreateResult
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// DiscardedField describes a field omitted during template or CSV import due
// to plan limitations.
type DiscardedField struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Field is the name of the discarded field ("deadline" or "duration").
	Field string `json:"field"`
	// Reason explains why the field was discarded ("personal_plan_limit" or
	// "workspace_plan_limit").
	Reason string `json:"reason"`
}

// UnmarshalJSON decodes a [DiscardedField] while preserving unknown fields.
func (d *DiscardedField) UnmarshalJSON(data []byte) error {
	type alias DiscardedField
	return unmarshalWithUnknown(data, (*alias)(d), &d.ExtraFields)
}

// MarshalJSON encodes d while preserving any unknown JSON fields.
func (d DiscardedField) MarshalJSON() ([]byte, error) {
	type alias DiscardedField
	return marshalWithUnknown(alias(d), d.ExtraFields)
}

// CalendarSettings describes default calendar view settings for an imported
// project.
type CalendarSettings struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Color is the calendar color mode ("PRIORITY", "LABEL", or "PROJECT").
	Color string `json:"color,omitempty"`
	// Layout is the calendar layout ("WEEK" or "MONTH").
	Layout string `json:"layout,omitempty"`
	// VisibleDayCount is the number of visible days (1, 3, or 7).
	VisibleDayCount *int `json:"visible_day_count,omitempty"`
}

// UnmarshalJSON decodes [CalendarSettings] while preserving unknown fields.
func (c *CalendarSettings) UnmarshalJSON(data []byte) error {
	type alias CalendarSettings
	return unmarshalWithUnknown(data, (*alias)(c), &c.ExtraFields)
}

// MarshalJSON encodes c while preserving any unknown JSON fields.
func (c CalendarSettings) MarshalJSON() ([]byte, error) {
	type alias CalendarSettings
	return marshalWithUnknown(alias(c), c.ExtraFields)
}

// ImportedProjectViewOptionsDefault describes default view options applied to
// an imported project.
type ImportedProjectViewOptionsDefault struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the imported project ID.
	ProjectID string `json:"project_id"`
	// ViewMode is the default view mode ("LIST", "BOARD", "CALENDAR", "TABLE").
	ViewMode string `json:"view_mode"`
	// CalendarSettings holds optional calendar view settings.
	CalendarSettings *CalendarSettings `json:"calendar_settings,omitempty"`
}

// UnmarshalJSON decodes [ImportedProjectViewOptionsDefault] while preserving unknown fields.
func (v *ImportedProjectViewOptionsDefault) UnmarshalJSON(data []byte) error {
	type alias ImportedProjectViewOptionsDefault
	return unmarshalWithUnknown(data, (*alias)(v), &v.ExtraFields)
}

// MarshalJSON encodes v while preserving any unknown JSON fields.
func (v ImportedProjectViewOptionsDefault) MarshalJSON() ([]byte, error) {
	type alias ImportedProjectViewOptionsDefault
	return marshalWithUnknown(alias(v), v.ExtraFields)
}

// ProjectImportResult holds the objects created by importing a CSV or template
// into a new or existing project.
type ProjectImportResult struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the newly created project ID (set when creating a new project).
	ProjectID string `json:"project_id,omitempty"`
	// Status is the import status string ("ok").
	Status string `json:"status"`
	// TemplateType is the template type ("project").
	TemplateType string `json:"template_type"`
	// Projects lists created or updated projects.
	Projects []Project `json:"projects"`
	// Sections lists imported sections.
	Sections []Section `json:"sections"`
	// Tasks lists imported tasks.
	Tasks []Task `json:"tasks"`
	// Comments lists imported task comments.
	Comments []Comment `json:"comments"`
	// ProjectNotes lists imported project-level comments.
	ProjectNotes []Comment `json:"project_notes"`
	// Reminders lists imported reminders.
	Reminders []Reminder `json:"reminders"`
	// DiscardedFields lists fields skipped due to plan limits.
	DiscardedFields []DiscardedField `json:"discarded_fields"`
	// ProjectViewOptionsDefaults lists default view options for imported projects.
	ProjectViewOptionsDefaults []ImportedProjectViewOptionsDefault `json:"project_view_options_defaults"`
}

// UnmarshalJSON decodes a [ProjectImportResult] while preserving unknown fields.
func (r *ProjectImportResult) UnmarshalJSON(data []byte) error {
	type alias ProjectImportResult
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r ProjectImportResult) MarshalJSON() ([]byte, error) {
	type alias ProjectImportResult
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// ProjectImportCSVParams configures [ProjectsService.ImportCSV]
// (POST /api/v1/projects/import).
type ProjectImportCSVParams struct {
	// Name is the name for the new project (required).
	Name string
	// WorkspaceID optionally creates the project inside a workspace.
	WorkspaceID string
	// File is the CSV file stream to upload as multipart/form-data.
	File FileUpload
}

// ProjectImportTemplateRequest is the request body for
// [ProjectsService.ImportTemplate] (POST /api/v1/projects/{project_id}/import_template).
type ProjectImportTemplateRequest struct {
	// TemplateID is the template ID to import (required).
	TemplateID string `json:"template_id"`
	// Locale is the optional locale code.
	Locale string `json:"locale,omitempty"`
}

// List returns a single page of active projects (GET /api/v1/projects).
func (s *ProjectsService) List(ctx context.Context, opts ProjectListOptions) (Page[Project], *Response, error) {
	var page Page[Project]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "projects"},
		query:        opts.toQuery(),
	}, &page)
	return page, resp, err
}

// All iterates over every active project matching opts across all pages.
func (s *ProjectsService) All(ctx context.Context, opts ProjectListOptions) iter.Seq2[Project, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Project], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates a new project (POST /api/v1/projects). Never retries
// automatically.
func (s *ProjectsService) Create(ctx context.Context, params ProjectCreate) (Project, *Response, error) {
	if strings.TrimSpace(params.Name) == "" {
		return Project{}, nil, errors.New("todoist: project name is required")
	}
	var out Project
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "projects"},
		body:         params,
	}, &out)
	return out, resp, err
}

// ListArchived returns a page of archived projects
// (GET /api/v1/projects/archived).
func (s *ProjectsService) ListArchived(ctx context.Context, opts ListOptions) (Page[Project], *Response, error) {
	q := url.Values{}
	opts.applyQuery(q)
	var page Page[Project]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "projects", "archived"},
		query:        q,
	}, &page)
	return page, resp, err
}

// Search searches projects by name (GET /api/v1/projects/search).
func (s *ProjectsService) Search(ctx context.Context, opts ProjectSearchOptions) (Page[Project], *Response, error) {
	if strings.TrimSpace(opts.Query) == "" {
		return Page[Project]{}, nil, errors.New("todoist: project search query is required")
	}
	q := url.Values{"query": []string{opts.Query}}
	opts.applyQuery(q)
	var page Page[Project]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "projects", "search"},
		query:        q,
	}, &page)
	return page, resp, err
}

// Permissions returns the role-to-action permission mappings for projects and
// workspaces (GET /api/v1/projects/permissions).
func (s *ProjectsService) Permissions(ctx context.Context) (ProjectPermissions, *Response, error) {
	var out ProjectPermissions
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "projects", "permissions"},
	}, &out)
	return out, resp, err
}

// Get retrieves a project by ID (GET /api/v1/projects/{project_id}).
func (s *ProjectsService) Get(ctx context.Context, projectID string) (Project, *Response, error) {
	if err := validatePathSegment(projectID); err != nil {
		return Project{}, nil, err
	}
	var out Project
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "projects", projectID},
	}, &out)
	return out, resp, err
}

// Update modifies a project (POST /api/v1/projects/{project_id}). Never
// retries automatically.
func (s *ProjectsService) Update(ctx context.Context, projectID string, params ProjectUpdate) (Project, *Response, error) {
	if err := validatePathSegment(projectID); err != nil {
		return Project{}, nil, err
	}
	var out Project
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "projects", projectID},
		body:         params,
	}, &out)
	return out, resp, err
}

// Delete permanently deletes a project and all of its tasks and sections
// (DELETE /api/v1/projects/{project_id}).
//
// Destructive operation: permanently deletes data and never retries
// automatically after failure.
func (s *ProjectsService) Delete(ctx context.Context, projectID string) (*Response, error) {
	if err := validatePathSegment(projectID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "projects", projectID},
	}, nil)
}

// Archive archives a project (POST /api/v1/projects/{project_id}/archive).
// Never retries automatically.
func (s *ProjectsService) Archive(ctx context.Context, projectID string) (Project, *Response, error) {
	if err := validatePathSegment(projectID); err != nil {
		return Project{}, nil, err
	}
	var out Project
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "projects", projectID, "archive"},
	}, &out)
	return out, resp, err
}

// Unarchive restores an archived project
// (POST /api/v1/projects/{project_id}/unarchive). Never retries automatically.
func (s *ProjectsService) Unarchive(ctx context.Context, projectID string) (Project, *Response, error) {
	if err := validatePathSegment(projectID); err != nil {
		return Project{}, nil, err
	}
	var out Project
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "projects", projectID, "unarchive"},
	}, &out)
	return out, resp, err
}

// ListCollaborators returns a page of collaborators for a shared project
// (GET /api/v1/projects/{project_id}/collaborators).
func (s *ProjectsService) ListCollaborators(ctx context.Context, projectID string, opts CollaboratorListOptions) (Page[Collaborator], *Response, error) {
	if err := validatePathSegment(projectID); err != nil {
		return Page[Collaborator]{}, nil, err
	}
	q := url.Values{}
	opts.applyQuery(q)
	if opts.PublicKey != "" {
		q.Set("public_key", opts.PublicKey)
	}
	var page Page[Collaborator]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "projects", projectID, "collaborators"},
		query:        q,
	}, &page)
	return page, resp, err
}

// Join joins a workspace project (POST /api/v1/projects/{project_id}/join).
// Never retries automatically.
func (s *ProjectsService) Join(ctx context.Context, projectID string) (ProjectJoinResponse, *Response, error) {
	if err := validatePathSegment(projectID); err != nil {
		return ProjectJoinResponse{}, nil, err
	}
	var out ProjectJoinResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "projects", projectID, "join"},
	}, &out)
	return out, resp, err
}

// CreateFromTemplate creates a new project from an existing template
// (POST /api/v1/projects/from_template). Never retries automatically.
func (s *ProjectsService) CreateFromTemplate(ctx context.Context, params ProjectFromTemplateRequest) (ProjectImportCreateResult, *Response, error) {
	if strings.TrimSpace(params.TemplateID) == "" {
		return ProjectImportCreateResult{}, nil, errors.New("todoist: template_id is required")
	}
	var out ProjectImportCreateResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "projects", "from_template"},
		body:         params,
	}, &out)
	return out, resp, err
}

// ImportCSV creates a new project by streaming a CSV file via
// multipart/form-data (POST /api/v1/projects/import). Never retries
// automatically.
func (s *ProjectsService) ImportCSV(ctx context.Context, params ProjectImportCSVParams) (ProjectImportResult, *Response, error) {
	if strings.TrimSpace(params.Name) == "" {
		return ProjectImportResult{}, nil, errors.New("todoist: project name is required")
	}
	fields := map[string]string{"name": params.Name}
	order := []string{"name"}
	q := url.Values{"name": []string{params.Name}}
	if params.WorkspaceID != "" {
		fields["workspace_id"] = params.WorkspaceID
		order = append(order, "workspace_id")
		q.Set("workspace_id", params.WorkspaceID)
	}
	var out ProjectImportResult
	resp, err := s.client.doMultipartUpload(ctx, multipartUploadOptions{
		pathSegments: []string{"api", "v1", "projects", "import"},
		query:        q,
		fileField:    "file",
		file:         params.File,
		fields:       fields,
		fieldOrder:   order,
	}, &out)
	return out, resp, err
}

// ImportCSVIntoProject imports a CSV file into an existing project via
// multipart/form-data (POST /api/v1/projects/{project_id}/import). Never
// retries automatically.
func (s *ProjectsService) ImportCSVIntoProject(ctx context.Context, projectID string, file FileUpload) (ProjectImportResult, *Response, error) {
	if err := validatePathSegment(projectID); err != nil {
		return ProjectImportResult{}, nil, err
	}
	var out ProjectImportResult
	resp, err := s.client.doMultipartUpload(ctx, multipartUploadOptions{
		pathSegments: []string{"api", "v1", "projects", projectID, "import"},
		fileField:    "file",
		file:         file,
	}, &out)
	return out, resp, err
}

// ImportTemplate imports a template into an existing project
// (POST /api/v1/projects/{project_id}/import_template). Never retries
// automatically.
func (s *ProjectsService) ImportTemplate(ctx context.Context, projectID string, params ProjectImportTemplateRequest) (ProjectImportResult, *Response, error) {
	if err := validatePathSegment(projectID); err != nil {
		return ProjectImportResult{}, nil, err
	}
	if strings.TrimSpace(params.TemplateID) == "" {
		return ProjectImportResult{}, nil, errors.New("todoist: template_id is required")
	}
	var out ProjectImportResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "projects", projectID, "import_template"},
		body:         params,
	}, &out)
	return out, resp, err
}
