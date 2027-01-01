package clickup

import (
	"bytes"
	"encoding/json"
)

// CustomRole represents a custom Workspace role assigned to a ClickUp user.
type CustomRole struct {
	// ID is the unique custom role identifier.
	ID StringID `json:"id,omitempty"`
	// TeamID is the Workspace identifier owning this role.
	TeamID StringID `json:"team_id,omitempty"`
	// Name is the human-readable role name.
	Name string `json:"name,omitempty"`
	// InheritedRole is the built-in ClickUp role code this role inherits from.
	InheritedRole FlexInt `json:"inherited_role,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// Members lists user IDs assigned to this role.
	Members []FlexInt `json:"members,omitempty"`
	// Custom reports whether this is a custom role.
	Custom *bool `json:"custom,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes CustomRole, capturing unknown fields in Extra.
func (v *CustomRole) UnmarshalJSON(data []byte) error {
	type alias CustomRole
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes CustomRole, re-emitting any preserved Extra fields.
func (v CustomRole) MarshalJSON() ([]byte, error) {
	type alias CustomRole
	return marshalWithExtra(alias(v), v.Extra)
}

// User represents a ClickUp user across Workspaces, Tasks, Comments, Goals,
// Guests, and Time Entries.
type User struct {
	// ID is the ClickUp user identifier (numeric or string).
	ID StringID `json:"id,omitempty"`
	// Username is the user's display name.
	Username string `json:"username,omitempty"`
	// Email is the user's email address.
	Email string `json:"email,omitempty"`
	// Color is the user's avatar hex color.
	Color string `json:"color,omitempty"`
	// Initials is the user's short initials.
	Initials string `json:"initials,omitempty"`
	// ProfilePicture is the URL of the user's avatar image.
	ProfilePicture string `json:"profilePicture,omitempty"`
	// Role is the built-in ClickUp role code (1=owner, 2=admin, 3=member, 4=guest).
	Role FlexInt `json:"role,omitempty"`
	// RoleSubtype is an optional ClickUp role subtype code.
	RoleSubtype FlexInt `json:"role_subtype,omitempty"`
	// RoleKey is the textual role key (for example, "member", "admin").
	RoleKey string `json:"role_key,omitempty"`
	// CustomRole is the custom role assigned to the user on Enterprise plans.
	CustomRole *CustomRole `json:"custom_role,omitempty"`
	// LastActive is the timestamp of the user's last activity in milliseconds.
	LastActive EpochMillis `json:"last_active,omitempty"`
	// DateJoined is the timestamp when the user joined the Workspace.
	DateJoined EpochMillis `json:"date_joined,omitempty"`
	// DateInvited is the timestamp when the user was invited.
	DateInvited EpochMillis `json:"date_invited,omitempty"`
	// Timezone is the user's IANA timezone name.
	Timezone string `json:"timezone,omitempty"`
	// Timezeone mirrors ClickUp's v2 schema spelling ("timezeone") when returned.
	Timezeone string `json:"timezeone,omitempty"`
	// WeekStartDay is the first day of the week (0=Sunday, 1=Monday).
	WeekStartDay *FlexInt `json:"week_start_day,omitempty"`
	// GlobalFontSupport reports whether global font support is enabled.
	GlobalFontSupport *bool `json:"global_font_support,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes User, accepting a JSON object, plain string (stored in
// Username), or null, and capturing unknown fields in Extra.
func (v *User) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		v.Username = s
		return nil
	}
	type alias User
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes User, re-emitting any preserved Extra fields.
func (v User) MarshalJSON() ([]byte, error) {
	type alias User
	return marshalWithExtra(alias(v), v.Extra)
}

// Member represents a Workspace, Space, List, or Task member entry.
type Member struct {
	// User is the member's ClickUp user profile.
	User User `json:"user,omitzero"`
	// InvitedBy is the user who invited this member, when available.
	InvitedBy *User `json:"invited_by,omitempty"`
	// ID is populated on flat member list endpoints (such as GetTaskMembers and
	// GetListMembers) that return user fields directly on the item.
	ID StringID `json:"id,omitempty"`
	// Username is populated on flat member list endpoints.
	Username string `json:"username,omitempty"`
	// Email is populated on flat member list endpoints.
	Email string `json:"email,omitempty"`
	// Color is populated on flat member list endpoints.
	Color string `json:"color,omitempty"`
	// Initials is populated on flat member list endpoints.
	Initials string `json:"initials,omitempty"`
	// ProfilePicture is populated on flat member list endpoints.
	ProfilePicture string `json:"profilePicture,omitempty"`
	// ProfileInfo is optional profile metadata on flat member list endpoints.
	ProfileInfo *MemberProfileInfo `json:"profileInfo,omitempty"`
	// CanSeeTimeSpent reports whether the member/guest can view tracked time.
	CanSeeTimeSpent *bool `json:"can_see_time_spent,omitempty"`
	// CanSeeTimeEstimated reports whether the member/guest can view time estimates.
	CanSeeTimeEstimated *bool `json:"can_see_time_estimated,omitempty"`
	// CanEditTags reports whether the member/guest can edit tags.
	CanEditTags *bool `json:"can_edit_tags,omitempty"`
	// CanCreateViews reports whether the member/guest can create views.
	CanCreateViews *bool `json:"can_create_views,omitempty"`
	// CanSeePointsEstimated reports whether the member/guest can view sprint points.
	CanSeePointsEstimated *bool `json:"can_see_points_estimated,omitempty"`
	// IsCreator reports whether the member created the parent Goal.
	IsCreator *bool `json:"isCreator,omitempty"`
	// PermissionLevel is the member's permission level on the Goal or Folder.
	PermissionLevel string `json:"permission_level,omitempty"`
	// DateAdded is the timestamp when the member was added in milliseconds.
	DateAdded EpochMillis `json:"date_added,omitempty"`
	// AddedBy is the user ID that added this member.
	AddedBy FlexInt `json:"added_by,omitempty"`
	// Shared holds resources shared with this member when applicable.
	Shared *GuestShared `json:"shared,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Member, capturing unknown fields in Extra.
func (v *Member) UnmarshalJSON(data []byte) error {
	type alias Member
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Member, re-emitting any preserved Extra fields.
func (v Member) MarshalJSON() ([]byte, error) {
	type alias Member
	return marshalWithExtra(alias(v), v.Extra)
}

// MemberProfileInfo holds display profile preferences returned on task/list
// member listings.
type MemberProfileInfo struct {
	// DisplayProfile is the display profile string.
	DisplayProfile string `json:"display_profile,omitempty"`
	// VerifiedAmbassador reports whether the user is a verified ambassador.
	VerifiedAmbassador string `json:"verified_ambassador,omitempty"`
	// VerifiedConsultant reports whether the user is a verified consultant.
	VerifiedConsultant string `json:"verified_consultant,omitempty"`
	// TopTierUser reports top-tier user badge status.
	TopTierUser string `json:"top_tier_user,omitempty"`
	// ViewedVerifiedAmbassador reports ambassador badge view status.
	ViewedVerifiedAmbassador string `json:"viewed_verified_ambassador,omitempty"`
	// ViewedVerifiedConsultant reports consultant badge view status.
	ViewedVerifiedConsultant string `json:"viewed_verified_consultant,omitempty"`
	// ViewedTopTierUser reports top-tier badge view status.
	ViewedTopTierUser string `json:"viewed_top_tier_user,omitempty"`
}

// GuestShared lists tasks, lists, and folders shared with a ClickUp Guest.
type GuestShared struct {
	// Tasks lists tasks shared with the guest.
	Tasks []Task `json:"tasks,omitempty"`
	// Lists lists Lists shared with the guest.
	Lists []List `json:"lists,omitempty"`
	// Folders lists Folders shared with the guest.
	Folders []Folder `json:"folders,omitempty"`
}

// Guest represents a ClickUp Guest in a Workspace.
type Guest struct {
	// User is the guest's user profile.
	User User `json:"user,omitzero"`
	// InvitedBy is the user who invited this guest.
	InvitedBy *User `json:"invited_by,omitempty"`
	// CanSeeTimeSpent reports whether the guest can view tracked time.
	CanSeeTimeSpent *bool `json:"can_see_time_spent,omitempty"`
	// CanSeeTimeEstimated reports whether the guest can view time estimates.
	CanSeeTimeEstimated *bool `json:"can_see_time_estimated,omitempty"`
	// CanEditTags reports whether the guest can edit tags.
	CanEditTags *bool `json:"can_edit_tags,omitempty"`
	// CanCreateViews reports whether the guest can create views.
	CanCreateViews *bool `json:"can_create_views,omitempty"`
	// CanSeePointsEstimated reports whether the guest can view sprint points.
	CanSeePointsEstimated *bool `json:"can_see_points_estimated,omitempty"`
	// Shared holds tasks, lists, and folders shared with the guest.
	Shared *GuestShared `json:"shared,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Guest, capturing unknown fields in Extra.
func (v *Guest) UnmarshalJSON(data []byte) error {
	type alias Guest
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Guest, re-emitting any preserved Extra fields.
func (v Guest) MarshalJSON() ([]byte, error) {
	type alias Guest
	return marshalWithExtra(alias(v), v.Extra)
}

// Status represents a ClickUp workflow status on Spaces, Folders, Lists, and
// Tasks. On unmarshaling it accepts a JSON object, a plain status string, or
// JSON null.
type Status struct {
	// ID is the unique status identifier.
	ID StringID `json:"id,omitempty"`
	// Status is the status label (for example, "to do", "in progress", "complete").
	Status string `json:"status,omitempty"`
	// Color is the hex color code of the status.
	Color string `json:"color,omitempty"`
	// Orderindex is the display order of the status (string or number in ClickUp).
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Type is the status category (for example, "open", "custom", "closed").
	Type string `json:"type,omitempty"`
	// HideLabel reports whether the status label is hidden on List badges.
	HideLabel *bool `json:"hide_label,omitempty"`
	// StatusGroup is the status group identifier on list template responses.
	StatusGroup StringID `json:"status_group,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Status from a JSON object, a plain string, or null,
// capturing unknown fields in Extra.
func (v *Status) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		v.Status = s
		return nil
	}
	type alias Status
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Status, re-emitting any preserved Extra fields.
func (v Status) MarshalJSON() ([]byte, error) {
	type alias Status
	return marshalWithExtra(alias(v), v.Extra)
}

// Priority represents a ClickUp priority badge on Tasks and Lists. On
// unmarshaling it accepts a JSON object, a plain priority string, or JSON null.
type Priority struct {
	// ID is the numeric or string priority identifier ("1"=urgent, "2"=high, "3"=normal, "4"=low).
	ID StringID `json:"id,omitempty"`
	// Priority is the priority name (for example, "urgent", "high", "normal", "low").
	Priority string `json:"priority,omitempty"`
	// Color is the hex color code of the priority flag.
	Color string `json:"color,omitempty"`
	// Orderindex is the ordering value of the priority.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Priority from a JSON object, a plain string, or null,
// capturing unknown fields in Extra.
func (v *Priority) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		v.Priority = s
		return nil
	}
	type alias Priority
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Priority, re-emitting any preserved Extra fields.
func (v Priority) MarshalJSON() ([]byte, error) {
	type alias Priority
	return marshalWithExtra(alias(v), v.Extra)
}

// Tag represents a ClickUp tag on Spaces, Tasks, and Time Entries.
type Tag struct {
	// Name is the tag label.
	Name string `json:"name,omitempty"`
	// TagFg is the foreground hex color.
	TagFg string `json:"tag_fg,omitempty"`
	// TagBg is the background hex color.
	TagBg string `json:"tag_bg,omitempty"`
	// Creator is the numeric user ID of the tag creator.
	Creator FlexInt `json:"creator,omitempty"`
	// ProjectID is the Space identifier that owns the tag, if present.
	ProjectID StringID `json:"project_id,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Tag, capturing unknown fields in Extra.
func (v *Tag) UnmarshalJSON(data []byte) error {
	type alias Tag
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Tag, re-emitting any preserved Extra fields.
func (v Tag) MarshalJSON() ([]byte, error) {
	type alias Tag
	return marshalWithExtra(alias(v), v.Extra)
}

// Workspace represents a ClickUp Workspace (called a "team" in ClickUp API v2).
type Workspace struct {
	// ID is the Workspace identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the Workspace name.
	Name string `json:"name,omitempty"`
	// Color is the Workspace theme color.
	Color string `json:"color,omitempty"`
	// Avatar is the URL of the Workspace avatar image.
	Avatar string `json:"avatar,omitempty"`
	// Members lists members belonging to the Workspace.
	Members []Member `json:"members,omitempty"`
	// Roles lists custom roles available in the Workspace, when returned.
	Roles []CustomRole `json:"roles,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Workspace, capturing unknown fields in Extra.
func (v *Workspace) UnmarshalJSON(data []byte) error {
	type alias Workspace
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Workspace, re-emitting any preserved Extra fields.
func (v Workspace) MarshalJSON() ([]byte, error) {
	type alias Workspace
	return marshalWithExtra(alias(v), v.Extra)
}

// FeatureToggle represents a boolean feature toggle inside [SpaceFeatures].
type FeatureToggle struct {
	// Enabled reports whether this feature is enabled for the Space.
	Enabled bool `json:"enabled,omitempty"`
}

// SpaceDueDatesFeature configures due date behavior on a Space.
type SpaceDueDatesFeature struct {
	// Enabled reports whether due dates are enabled.
	Enabled bool `json:"enabled,omitempty"`
	// StartDate reports whether start dates are enabled.
	StartDate bool `json:"start_date,omitempty"`
	// RemapDueDates reports whether due dates remap automatically.
	RemapDueDates bool `json:"remap_due_dates,omitempty"`
	// RemapClosedDueDate reports whether closed task due dates are remapped.
	RemapClosedDueDate bool `json:"remap_closed_due_date,omitempty"`
}

// SpaceTimeEstimatesFeature configures time estimates on a Space.
type SpaceTimeEstimatesFeature struct {
	// Enabled reports whether time estimates are enabled.
	Enabled bool `json:"enabled,omitempty"`
	// Rollup reports whether subtask time estimates roll up to parent tasks.
	Rollup bool `json:"rollup,omitempty"`
	// PerAssignee reports whether per-assignee time estimates are enabled.
	PerAssignee bool `json:"per_assignee,omitempty"`
}

// SpaceFeatures holds feature flags enabled on a ClickUp Space.
type SpaceFeatures struct {
	// DueDates configures due dates and remapping.
	DueDates *SpaceDueDatesFeature `json:"due_dates,omitempty"`
	// Sprints configures sprint support.
	Sprints *FeatureToggle `json:"sprints,omitempty"`
	// TimeTracking configures time tracking.
	TimeTracking *FeatureToggle `json:"time_tracking,omitempty"`
	// Points configures sprint points.
	Points *FeatureToggle `json:"points,omitempty"`
	// CustomItems configures custom task types.
	CustomItems *FeatureToggle `json:"custom_items,omitempty"`
	// Priorities configures task priorities.
	Priorities *FeatureToggle `json:"priorities,omitempty"`
	// Tags configures task tags.
	Tags *FeatureToggle `json:"tags,omitempty"`
	// TimeEstimates configures time estimates.
	TimeEstimates *SpaceTimeEstimatesFeature `json:"time_estimates,omitempty"`
	// CheckUnresolved configures unresolved item warnings.
	CheckUnresolved *FeatureToggle `json:"check_unresolved,omitempty"`
	// Zoom configures Zoom integration.
	Zoom *FeatureToggle `json:"zoom,omitempty"`
	// Milestones configures milestones.
	Milestones *FeatureToggle `json:"milestones,omitempty"`
	// CustomFields configures custom fields.
	CustomFields *FeatureToggle `json:"custom_fields,omitempty"`
	// RemapDependencies configures dependency date remapping.
	RemapDependencies *FeatureToggle `json:"remap_dependencies,omitempty"`
	// DependencyWarning configures incomplete dependency warnings.
	DependencyWarning *FeatureToggle `json:"dependency_warning,omitempty"`
	// StatusPies configures status pie charts.
	StatusPies *FeatureToggle `json:"status_pies,omitempty"`
	// MultipleAssignees configures multiple assignees per task.
	MultipleAssignees *FeatureToggle `json:"multiple_assignees,omitempty"`
	// Emails configures email integration.
	Emails *FeatureToggle `json:"emails,omitempty"`
	// Checklists configures checklists.
	Checklists *FeatureToggle `json:"checklists,omitempty"`
	// Portfolios configures portfolios.
	Portfolios *FeatureToggle `json:"portfolios,omitempty"`
	// Extra preserves undocumented Space feature toggles across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SpaceFeatures, capturing unknown fields in Extra.
func (v *SpaceFeatures) UnmarshalJSON(data []byte) error {
	type alias SpaceFeatures
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes SpaceFeatures, re-emitting any preserved Extra fields.
func (v SpaceFeatures) MarshalJSON() ([]byte, error) {
	type alias SpaceFeatures
	return marshalWithExtra(alias(v), v.Extra)
}

// Space represents a ClickUp Space inside a Workspace.
type Space struct {
	// ID is the Space identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the Space name.
	Name string `json:"name,omitempty"`
	// Private reports whether the Space is private.
	Private bool `json:"private,omitempty"`
	// Color is the Space hex color.
	Color string `json:"color,omitempty"`
	// Avatar is the URL of the Space avatar.
	Avatar string `json:"avatar,omitempty"`
	// AdminCanManage reports whether Workspace admins can manage this Space.
	AdminCanManage *bool `json:"admin_can_manage,omitempty"`
	// Archived reports whether the Space is archived.
	Archived bool `json:"archived,omitempty"`
	// MultipleAssignees reports whether tasks in this Space allow multiple assignees.
	MultipleAssignees bool `json:"multiple_assignees,omitempty"`
	// Statuses lists workflow statuses configured for the Space.
	Statuses []Status `json:"statuses,omitempty"`
	// Features holds the feature configuration for the Space.
	Features SpaceFeatures `json:"features,omitzero"`
	// Members lists members with access to a private Space.
	Members []Member `json:"members,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Space, capturing unknown fields in Extra.
func (v *Space) UnmarshalJSON(data []byte) error {
	type alias Space
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Space, re-emitting any preserved Extra fields.
func (v Space) MarshalJSON() ([]byte, error) {
	type alias Space
	return marshalWithExtra(alias(v), v.Extra)
}

// SpaceRef is a lightweight reference to a ClickUp Space embedded in Folders,
// Lists, and Tasks.
type SpaceRef struct {
	// ID is the Space identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the Space name, when included.
	Name string `json:"name,omitempty"`
	// Access reports whether the caller has access to the Space.
	Access *bool `json:"access,omitempty"`
}

// FolderRef is a lightweight reference to a ClickUp Folder embedded in Lists
// and Tasks.
type FolderRef struct {
	// ID is the Folder identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the Folder name, when included.
	Name string `json:"name,omitempty"`
	// Hidden reports whether this is a hidden folderless container.
	Hidden bool `json:"hidden,omitempty"`
	// Access reports whether the caller has access to the Folder.
	Access *bool `json:"access,omitempty"`
}

// ListRef is a lightweight reference to a ClickUp List embedded in Tasks.
type ListRef struct {
	// ID is the List identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the List name, when included.
	Name string `json:"name,omitempty"`
	// Access reports whether the caller has access to the List.
	Access *bool `json:"access,omitempty"`
}

// Folder represents a ClickUp Folder inside a Space.
type Folder struct {
	// ID is the Folder identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the Folder name.
	Name string `json:"name,omitempty"`
	// Orderindex is the Folder display order.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// OverrideStatuses reports whether the Folder overrides Space statuses.
	OverrideStatuses bool `json:"override_statuses,omitempty"`
	// Hidden reports whether the Folder is hidden.
	Hidden bool `json:"hidden,omitempty"`
	// Space references the parent Space.
	Space SpaceRef `json:"space,omitzero"`
	// TaskCount is the number of tasks in the Folder.
	TaskCount FlexInt `json:"task_count,omitempty"`
	// Archived reports whether the Folder is archived.
	Archived bool `json:"archived,omitempty"`
	// Statuses lists workflow statuses configured on the Folder.
	Statuses []Status `json:"statuses,omitempty"`
	// Lists lists Lists inside the Folder.
	Lists []List `json:"lists,omitempty"`
	// Folders lists nested child Folders when returned.
	Folders []Folder `json:"folders,omitempty"`
	// Content is the optional Folder description on shared hierarchy responses.
	Content string `json:"content,omitempty"`
	// DueDate is the optional Folder due date in milliseconds on shared hierarchy responses.
	DueDate EpochMillis `json:"due_date,omitempty"`
	// PermissionLevel is the caller's permission level on the Folder.
	PermissionLevel string `json:"permission_level,omitempty"`
	// ParentFolder is the parent folder identifier when nested folders are used.
	ParentFolder StringID `json:"parent_folder,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Folder, capturing unknown fields in Extra.
func (v *Folder) UnmarshalJSON(data []byte) error {
	type alias Folder
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Folder, re-emitting any preserved Extra fields.
func (v Folder) MarshalJSON() ([]byte, error) {
	type alias Folder
	return marshalWithExtra(alias(v), v.Extra)
}

// List represents a ClickUp List inside a Folder or directly under a Space.
type List struct {
	// ID is the List identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the List name.
	Name string `json:"name,omitempty"`
	// Orderindex is the List display order.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Content is the List description.
	Content string `json:"content,omitempty"`
	// Status is the List's own status badge, if set.
	Status *Status `json:"status,omitempty"`
	// Priority is the List's priority badge, if set.
	Priority *Priority `json:"priority,omitempty"`
	// Assignee is the List's assignee, if set.
	Assignee *User `json:"assignee,omitempty"`
	// TaskCount is the number of tasks in the List.
	TaskCount FlexInt `json:"task_count,omitempty"`
	// DueDate is the List due date in Unix epoch milliseconds.
	DueDate EpochMillis `json:"due_date,omitempty"`
	// DueDateTime reports whether DueDate includes a specific time of day.
	DueDateTime *bool `json:"due_date_time,omitempty"`
	// StartDate is the List start date in Unix epoch milliseconds.
	StartDate EpochMillis `json:"start_date,omitempty"`
	// StartDateTime reports whether StartDate includes a specific time of day.
	StartDateTime *bool `json:"start_date_time,omitempty"`
	// Folder references the parent Folder.
	Folder FolderRef `json:"folder,omitzero"`
	// Space references the parent Space.
	Space SpaceRef `json:"space,omitzero"`
	// InboundAddress is the email-to-list address, if enabled.
	InboundAddress string `json:"inbound_address,omitempty"`
	// Archived reports whether the List is archived.
	Archived bool `json:"archived,omitempty"`
	// Deleted reports whether the List is deleted.
	Deleted bool `json:"deleted,omitempty"`
	// OverrideStatuses reports whether the List overrides Folder/Space statuses.
	OverrideStatuses bool `json:"override_statuses,omitempty"`
	// Statuses lists workflow statuses configured on the List.
	Statuses []Status `json:"statuses,omitempty"`
	// PermissionLevel is the caller's permission level on the List.
	PermissionLevel string `json:"permission_level,omitempty"`
	// StatusGroup is the status group identifier on lists created from templates.
	StatusGroup StringID `json:"status_group,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes List, capturing unknown fields in Extra.
func (v *List) UnmarshalJSON(data []byte) error {
	type alias List
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes List, re-emitting any preserved Extra fields.
func (v List) MarshalJSON() ([]byte, error) {
	type alias List
	return marshalWithExtra(alias(v), v.Extra)
}

// UserGroupAvatar represents the avatar configuration of a ClickUp User Group.
type UserGroupAvatar struct {
	// AttachmentID is the avatar attachment identifier.
	AttachmentID StringID `json:"attachment_id,omitempty"`
	// Color is the avatar background color.
	Color string `json:"color,omitempty"`
	// Source is the avatar source type.
	Source string `json:"source,omitempty"`
	// Icon is the avatar icon name.
	Icon string `json:"icon,omitempty"`
}

// UserGroup represents a ClickUp User Group (called "team" or "group" in v2).
type UserGroup struct {
	// ID is the User Group identifier.
	ID StringID `json:"id,omitempty"`
	// TeamID is the Workspace identifier owning the User Group.
	TeamID StringID `json:"team_id,omitempty"`
	// UserID is the creator's user identifier.
	UserID StringID `json:"userid,omitempty"`
	// Name is the group display name.
	Name string `json:"name,omitempty"`
	// Handle is the group mention handle.
	Handle string `json:"handle,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// Initials is the group initials.
	Initials string `json:"initials,omitempty"`
	// Members lists users belonging to the group.
	Members []User `json:"members,omitempty"`
	// Avatar holds the group avatar metadata.
	Avatar *UserGroupAvatar `json:"avatar,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes UserGroup, capturing unknown fields in Extra.
func (v *UserGroup) UnmarshalJSON(data []byte) error {
	type alias UserGroup
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes UserGroup, re-emitting any preserved Extra fields.
func (v UserGroup) MarshalJSON() ([]byte, error) {
	type alias UserGroup
	return marshalWithExtra(alias(v), v.Extra)
}

// ChecklistItem represents a single item inside a ClickUp [Checklist].
type ChecklistItem struct {
	// ID is the checklist item identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the checklist item text.
	Name string `json:"name,omitempty"`
	// Orderindex is the item display order.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Assignee is the user assigned to this checklist item, if any.
	Assignee *User `json:"assignee,omitempty"`
	// GroupAssignee is the user group assigned to this item, if any.
	GroupAssignee *UserGroup `json:"group_assignee,omitempty"`
	// Resolved reports whether the checklist item is checked off.
	Resolved bool `json:"resolved,omitempty"`
	// Parent is the parent checklist item ID for nested items, if any.
	Parent StringID `json:"parent,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// Children lists nested sub-items under this checklist item.
	Children []ChecklistItem `json:"children,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ChecklistItem, capturing unknown fields in Extra.
func (v *ChecklistItem) UnmarshalJSON(data []byte) error {
	type alias ChecklistItem
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ChecklistItem, re-emitting any preserved Extra fields.
func (v ChecklistItem) MarshalJSON() ([]byte, error) {
	type alias ChecklistItem
	return marshalWithExtra(alias(v), v.Extra)
}

// Checklist represents a ClickUp checklist attached to a [Task].
type Checklist struct {
	// ID is the checklist identifier.
	ID StringID `json:"id,omitempty"`
	// TaskID is the parent task identifier.
	TaskID StringID `json:"task_id,omitempty"`
	// Name is the checklist title.
	Name string `json:"name,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// Orderindex is the checklist display order.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Creator is the numeric user ID of the checklist creator.
	Creator FlexInt `json:"creator,omitempty"`
	// Resolved is the count of resolved checklist items.
	Resolved FlexInt `json:"resolved,omitempty"`
	// Unresolved is the count of unresolved checklist items.
	Unresolved FlexInt `json:"unresolved,omitempty"`
	// Items lists the items inside this checklist.
	Items []ChecklistItem `json:"items,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Checklist, capturing unknown fields in Extra.
func (v *Checklist) UnmarshalJSON(data []byte) error {
	type alias Checklist
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Checklist, re-emitting any preserved Extra fields.
func (v Checklist) MarshalJSON() ([]byte, error) {
	type alias Checklist
	return marshalWithExtra(alias(v), v.Extra)
}

// TypeConfigOption represents one selectable option inside a dropdown or label
// Custom Field's [TypeConfig].
type TypeConfigOption struct {
	// ID is the option UUID.
	ID StringID `json:"id,omitempty"`
	// Name is the option display name (dropdown fields).
	Name string `json:"name,omitempty"`
	// Label is the option display label (labels fields).
	Label string `json:"label,omitempty"`
	// Color is the hex color code of the option.
	Color string `json:"color,omitempty"`
	// Orderindex is the option's zero-based order index.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Value is an optional option value.
	Value *FlexInt `json:"value,omitempty"`
	// Type is the optional option type discriminator.
	Type string `json:"type,omitempty"`
}

// AppliedObject identifies a custom task type to which a [CustomField] is scoped.
type AppliedObject struct {
	// ObjectType is the entity type code (19 for custom task type).
	ObjectType FlexInt `json:"object_type,omitempty"`
	// ObjectID is the custom task type identifier matching task custom_item_id.
	ObjectID FlexInt `json:"object_id,omitempty"`
}

// TypeConfigTracking configures progress tracking on automatic_progress Custom
// Fields.
type TypeConfigTracking struct {
	// Subtasks reports whether subtasks contribute to progress.
	Subtasks bool `json:"subtasks,omitempty"`
	// Checklists reports whether checklists contribute to progress.
	Checklists bool `json:"checklists,omitempty"`
	// AssignedComments reports whether assigned comments contribute to progress.
	AssignedComments bool `json:"assigned_comments,omitempty"`
}

// TypeConfig describes the type-specific configuration of a ClickUp
// [CustomField].
type TypeConfig struct {
	// Default holds the optional default value, whose JSON type varies per field
	// type (string, integer, or null). See https://developer.clickup.com/docs/customfields.
	Default json.RawMessage `json:"default,omitempty"`
	// Placeholder is the input placeholder text.
	Placeholder string `json:"placeholder,omitempty"`
	// NewDropDown reports whether the dropdown uses the new format.
	NewDropDown *bool `json:"new_drop_down,omitempty"`
	// SingleUser reports whether a users field allows only one user.
	SingleUser *bool `json:"single_user,omitempty"`
	// IncludeGroups reports whether user groups can be selected.
	IncludeGroups *bool `json:"include_groups,omitempty"`
	// IncludeGuests reports whether guests can be selected.
	IncludeGuests *bool `json:"include_guests,omitempty"`
	// IncludeTeamMembers reports whether workspace members can be selected.
	IncludeTeamMembers *bool `json:"include_team_members,omitempty"`
	// IncludeFollowers reports whether followers are included.
	IncludeFollowers *bool `json:"include_followers,omitempty"`
	// Options lists selectable choices for dropdown and label fields.
	Options []TypeConfigOption `json:"options,omitempty"`
	// Precision is the decimal precision for number/currency fields.
	Precision *FlexInt `json:"precision,omitempty"`
	// CurrencyType is the ISO currency code (for example, "USD", "BRL").
	CurrencyType string `json:"currency_type,omitempty"`
	// Start is the minimum bound for progress fields.
	Start *FlexInt `json:"start,omitempty"`
	// End is the maximum bound for progress fields.
	End *FlexInt `json:"end,omitempty"`
	// Count is the maximum rating count (e.g. 5 stars).
	Count *FlexInt `json:"count,omitempty"`
	// CodePoint is the emoji code point for rating fields.
	CodePoint string `json:"code_point,omitempty"`
	// SubcategoryID is the linked list ID for list relationship fields.
	SubcategoryID StringID `json:"subcategory_id,omitempty"`
	// LinkedSubcategoryAccess reports access to the linked list.
	LinkedSubcategoryAccess *bool `json:"linked_subcategory_access,omitempty"`
	// Tracking configures automatic progress tracking sources.
	Tracking *TypeConfigTracking `json:"tracking,omitempty"`
	// CompleteOn is the status index that marks progress complete.
	CompleteOn *FlexInt `json:"complete_on,omitempty"`
	// Formula is the formula expression for formula custom fields.
	Formula string `json:"formula,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes TypeConfig, capturing unknown fields in Extra.
func (v *TypeConfig) UnmarshalJSON(data []byte) error {
	type alias TypeConfig
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes TypeConfig, re-emitting any preserved Extra fields.
func (v TypeConfig) MarshalJSON() ([]byte, error) {
	type alias TypeConfig
	return marshalWithExtra(alias(v), v.Extra)
}

// CustomField represents a ClickUp Custom Field definition and optional value
// on a [Task].
type CustomField struct {
	// ID is the Custom Field UUID.
	ID StringID `json:"id,omitempty"`
	// Name is the Custom Field display name.
	Name string `json:"name,omitempty"`
	// Type is the Custom Field type (for example, "drop_down", "text", "date", "currency").
	Type string `json:"type,omitempty"`
	// TypeConfig holds the field's type-specific configuration.
	TypeConfig TypeConfig `json:"type_config,omitzero"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// HideFromGuests reports whether the field is hidden from guests.
	HideFromGuests bool `json:"hide_from_guests,omitempty"`
	// Value holds the dynamic field value with typed accessors (Text, Number,
	// Bool, Time, Options, Users, Location).
	Value CustomFieldValue `json:"value,omitzero"`
	// ValueRichtext holds optional rich text representation of a text value.
	ValueRichtext string `json:"value_richtext,omitempty"`
	// ValueMarkdown holds optional Markdown representation of a text value.
	ValueMarkdown string `json:"value_markdown,omitempty"`
	// AppliedObjects lists custom task types where this field is applied.
	AppliedObjects []AppliedObject `json:"applied_objects,omitempty"`
	// Required reports whether the field is marked required on tasks.
	Required bool `json:"required,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes CustomField, capturing unknown fields in Extra.
func (v *CustomField) UnmarshalJSON(data []byte) error {
	type alias CustomField
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes CustomField, re-emitting any preserved Extra fields.
func (v CustomField) MarshalJSON() ([]byte, error) {
	type alias CustomField
	return marshalWithExtra(alias(v), v.Extra)
}

// TaskDependency represents a waiting-on or blocking dependency between tasks.
type TaskDependency struct {
	// TaskID is the dependent task identifier.
	TaskID StringID `json:"task_id,omitempty"`
	// DependsOn is the prerequisite task identifier.
	DependsOn StringID `json:"depends_on,omitempty"`
	// Type is the dependency type code (0=waiting_on, 1=blocking).
	Type FlexInt `json:"type,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// UserID is the user who created the dependency.
	UserID StringID `json:"userid,omitempty"`
	// WorkspaceID is the Workspace identifier.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// ChainID is the optional dependency chain identifier.
	ChainID StringID `json:"chain_id,omitempty"`
}

// TaskLink represents a bidirectional link between two ClickUp tasks.
type TaskLink struct {
	// TaskID is the source task identifier.
	TaskID StringID `json:"task_id,omitempty"`
	// LinkID is the linked task identifier.
	LinkID StringID `json:"link_id,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// UserID is the user who created the link.
	UserID StringID `json:"userid,omitempty"`
	// WorkspaceID is the Workspace identifier.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
}

// TaskSharing describes public sharing settings for a ClickUp [Task].
type TaskSharing struct {
	// Public reports whether the task is publicly shared.
	Public bool `json:"public,omitempty"`
	// PublicShareExpiresOn is the expiration timestamp for public sharing.
	PublicShareExpiresOn EpochMillis `json:"public_share_expires_on,omitempty"`
	// PublicFields lists field names exposed on the public share page.
	PublicFields []string `json:"public_fields,omitempty"`
	// Token is the public share access token wrapped in [Secret].
	Token Secret `json:"token,omitzero"`
	// SEOOptimized reports whether search indexing is enabled for the public link.
	SEOOptimized bool `json:"seo_optimized,omitempty"`
}

// AttachmentEmailData holds optional email metadata associated with an email
// attachment on a task.
type AttachmentEmailData struct {
	// From is the email sender address.
	From string `json:"from,omitempty"`
	// To is the email recipient address.
	To string `json:"to,omitempty"`
	// Subject is the email subject line.
	Subject string `json:"subject,omitempty"`
}

// Attachment represents a file attachment on a ClickUp Task, Comment, Custom
// Field, or Chat Channel (unified across v2 and v3).
type Attachment struct {
	// ID is the attachment identifier.
	ID StringID `json:"id,omitempty"`
	// Version is the attachment version string.
	Version StringID `json:"version,omitempty"`
	// Date is the upload timestamp in milliseconds.
	Date EpochMillis `json:"date,omitempty"`
	// Title is the attachment display title or filename.
	Title string `json:"title,omitempty"`
	// Extension is the file extension without leading dot.
	Extension string `json:"extension,omitempty"`
	// ThumbnailSmall is the URL of the small thumbnail image.
	ThumbnailSmall string `json:"thumbnail_small,omitempty"`
	// ThumbnailMedium is the URL of the medium thumbnail image.
	ThumbnailMedium string `json:"thumbnail_medium,omitempty"`
	// ThumbnailLarge is the URL of the large thumbnail image.
	ThumbnailLarge string `json:"thumbnail_large,omitempty"`
	// URL is the primary attachment URL.
	URL string `json:"url,omitempty"`
	// URLWQuery is the signed attachment URL with query parameters.
	URLWQuery string `json:"url_w_query,omitempty"`
	// URLWHost is the attachment URL with host.
	URLWHost string `json:"url_w_host,omitempty"`
	// IsFolder reports whether the attachment represents a folder.
	IsFolder *bool `json:"is_folder,omitempty"`
	// Mimetype is the MIME media type of the attachment (API v2 spelling).
	Mimetype string `json:"mimetype,omitempty"`
	// MimeType is the MIME media type of the attachment (API v3 spelling).
	MimeType string `json:"mime_type,omitempty"`
	// UserID is the uploader user ID (API v3).
	UserID StringID `json:"user_id,omitempty"`
	// DateCreated is the creation timestamp in milliseconds (API v3).
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// DateUpdated is the last update timestamp in milliseconds (API v3).
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
	// Hidden reports whether the attachment is hidden.
	Hidden bool `json:"hidden,omitempty"`
	// ParentID is the parent entity identifier.
	ParentID StringID `json:"parent_id,omitempty"`
	// Size is the file size in bytes.
	Size FlexInt `json:"size,omitempty"`
	// TotalComments is the total number of comments on the attachment.
	TotalComments FlexInt `json:"total_comments,omitempty"`
	// ResolvedComments is the number of resolved comments on the attachment.
	ResolvedComments FlexInt `json:"resolved_comments,omitempty"`
	// User is the user who uploaded the attachment.
	User *User `json:"user,omitempty"`
	// Deleted reports whether the attachment was deleted.
	Deleted bool `json:"deleted,omitempty"`
	// Orientation is the image orientation, if applicable.
	Orientation string `json:"orientation,omitempty"`
	// Type is the numeric attachment type code.
	Type FlexInt `json:"type,omitempty"`
	// Source is the numeric attachment source code.
	Source FlexInt `json:"source,omitempty"`
	// EmailData holds email metadata when the attachment originated from email.
	EmailData *AttachmentEmailData `json:"email_data,omitempty"`
	// WorkspaceID is the Workspace identifier (populated by API v3).
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// ParentCommentType is the parent comment type code (populated by API v3).
	ParentCommentType FlexInt `json:"parent_comment_type,omitempty"`
	// ParentEntityType is the parent entity type (populated by API v3).
	ParentEntityType string `json:"parent_entity_type,omitempty"`
	// Signed reports whether the attachment URL is signed (populated by API v3).
	Signed *bool `json:"signed,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Attachment, capturing unknown fields in Extra.
func (v *Attachment) UnmarshalJSON(data []byte) error {
	type alias Attachment
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Attachment, re-emitting any preserved Extra fields.
func (v Attachment) MarshalJSON() ([]byte, error) {
	type alias Attachment
	return marshalWithExtra(alias(v), v.Extra)
}

// Task represents a ClickUp Task returned by Get, Create, Update, List,
// ListFiltered, View Tasks, Merge, and CreateFromTemplate.
type Task struct {
	// ID is the unique ClickUp task identifier.
	ID StringID `json:"id,omitempty"`
	// CustomID is the custom task identifier (for example, "PROJ-42"), if enabled.
	CustomID string `json:"custom_id,omitempty"`
	// CustomItemID is the Custom Task Type identifier (0 or null for standard tasks).
	CustomItemID *FlexInt `json:"custom_item_id,omitempty"`
	// Name is the task title.
	Name string `json:"name,omitempty"`
	// TextContent is the plain-text task description.
	TextContent string `json:"text_content,omitempty"`
	// Description is the task description (plain text or formatted).
	Description string `json:"description,omitempty"`
	// MarkdownDescription is the task description in Markdown, when requested.
	MarkdownDescription string `json:"markdown_description,omitempty"`
	// Status is the task's current workflow [Status].
	Status Status `json:"status,omitzero"`
	// Orderindex is the task's ordering position within its List.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// DateUpdated is the last update timestamp in milliseconds.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
	// DateClosed is the timestamp when the task was closed, if closed.
	DateClosed EpochMillis `json:"date_closed,omitempty"`
	// DateDone is the timestamp when the task was marked done, if applicable.
	DateDone EpochMillis `json:"date_done,omitempty"`
	// Archived reports whether the task is archived.
	Archived bool `json:"archived,omitempty"`
	// Creator is the [User] who created the task.
	Creator User `json:"creator,omitzero"`
	// Assignees lists the users assigned to the task.
	Assignees []User `json:"assignees,omitempty"`
	// GroupAssignees lists user groups assigned to the task.
	GroupAssignees []UserGroup `json:"group_assignees,omitempty"`
	// Watchers lists users watching the task.
	Watchers []User `json:"watchers,omitempty"`
	// Checklists lists checklists attached to the task.
	Checklists []Checklist `json:"checklists,omitempty"`
	// Tags lists tags applied to the task.
	Tags []Tag `json:"tags,omitempty"`
	// Parent is the parent task identifier if this task is a subtask.
	Parent StringID `json:"parent,omitempty"`
	// TopLevelParent is the root task identifier for nested subtasks.
	TopLevelParent StringID `json:"top_level_parent,omitempty"`
	// Priority is the task's [Priority], or nil when unset.
	Priority *Priority `json:"priority,omitempty"`
	// DueDate is the due date timestamp in milliseconds.
	DueDate EpochMillis `json:"due_date,omitempty"`
	// DueDateTime reports whether DueDate includes a specific time of day.
	DueDateTime *bool `json:"due_date_time,omitempty"`
	// StartDate is the start date timestamp in milliseconds.
	StartDate EpochMillis `json:"start_date,omitempty"`
	// StartDateTime reports whether StartDate includes a specific time of day.
	StartDateTime *bool `json:"start_date_time,omitempty"`
	// Points is the sprint point estimate, if set.
	Points *float64 `json:"points,omitempty"`
	// TimeEstimate is the estimated duration in milliseconds.
	TimeEstimate FlexInt `json:"time_estimate,omitempty"`
	// TimeSpent is the tracked duration in milliseconds.
	TimeSpent FlexInt `json:"time_spent,omitempty"`
	// CustomFields lists custom fields and values on the task.
	CustomFields []CustomField `json:"custom_fields,omitempty"`
	// Dependencies lists task dependencies.
	Dependencies []TaskDependency `json:"dependencies,omitempty"`
	// LinkedTasks lists linked tasks.
	LinkedTasks []TaskLink `json:"linked_tasks,omitempty"`
	// Locations lists additional Lists (Tasks in Multiple Lists) containing this task.
	Locations []ListRef `json:"locations,omitempty"`
	// TeamID is the Workspace identifier owning this task.
	TeamID StringID `json:"team_id,omitempty"`
	// URL is the ClickUp web URL for the task.
	URL string `json:"url,omitempty"`
	// Sharing describes public sharing settings for the task.
	Sharing *TaskSharing `json:"sharing,omitempty"`
	// PermissionLevel is the caller's permission level on the task.
	PermissionLevel string `json:"permission_level,omitempty"`
	// List references the task's home List.
	List ListRef `json:"list,omitzero"`
	// Project references the task's parent Folder (legacy alias for Folder).
	Project FolderRef `json:"project,omitzero"`
	// Folder references the task's parent Folder.
	Folder FolderRef `json:"folder,omitzero"`
	// Space references the task's parent Space.
	Space SpaceRef `json:"space,omitzero"`
	// Subtasks lists nested subtasks when include_subtasks=true.
	Subtasks []Task `json:"subtasks,omitempty"`
	// Attachments lists file attachments on the task.
	Attachments []Attachment `json:"attachments,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Task, capturing unknown fields in Extra.
func (v *Task) UnmarshalJSON(data []byte) error {
	type alias Task
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Task, re-emitting any preserved Extra fields.
func (v Task) MarshalJSON() ([]byte, error) {
	type alias Task
	return marshalWithExtra(alias(v), v.Extra)
}

// CommentBlockAttributes holds formatting attributes for a rich-text
// [CommentBlock].
type CommentBlockAttributes struct {
	// Bold reports bold text formatting.
	Bold bool `json:"bold,omitempty"`
	// Italic reports italic text formatting.
	Italic bool `json:"italic,omitempty"`
	// Underline reports underline formatting.
	Underline bool `json:"underline,omitempty"`
	// Strike reports strikethrough formatting.
	Strike bool `json:"strike,omitempty"`
	// Code reports inline code formatting.
	Code bool `json:"code,omitempty"`
	// Link is the hyperlink target URL, if present.
	Link string `json:"link,omitempty"`
	// BlockID is the block identifier for structured blocks.
	BlockID string `json:"block-id,omitempty"`
}

// CommentBlock represents one rich-text segment inside a ClickUp [Comment].
type CommentBlock struct {
	// Text is the text content of the block.
	Text string `json:"text,omitempty"`
	// Type is the block type (for example, "tag", "emoticon", "attachment", "frame").
	Type string `json:"type,omitempty"`
	// Attributes holds optional formatting attributes.
	Attributes *CommentBlockAttributes `json:"attributes,omitempty"`
	// User holds the mentioned user when Type is "tag".
	User *User `json:"user,omitempty"`
	// Attachment holds attachment metadata when Type is "attachment".
	Attachment *Attachment `json:"attachment,omitempty"`
	// Extra preserves undocumented block fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes CommentBlock, capturing unknown fields in Extra.
func (v *CommentBlock) UnmarshalJSON(data []byte) error {
	type alias CommentBlock
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes CommentBlock, re-emitting any preserved Extra fields.
func (v CommentBlock) MarshalJSON() ([]byte, error) {
	type alias CommentBlock
	return marshalWithExtra(alias(v), v.Extra)
}

// CommentReaction represents an emoji reaction on a ClickUp [Comment].
type CommentReaction struct {
	// Reaction is the emoji name or shortcode.
	Reaction string `json:"reaction,omitempty"`
	// Date is the reaction timestamp in milliseconds.
	Date EpochMillis `json:"date,omitempty"`
	// User is the user who added the reaction.
	User *User `json:"user,omitempty"`
}

// Comment represents a ClickUp comment on a Task, List, Chat View, or reply
// thread.
type Comment struct {
	// ID is the comment identifier.
	ID StringID `json:"id,omitempty"`
	// Comment holds the rich-text blocks making up the comment body.
	Comment []CommentBlock `json:"comment,omitempty"`
	// CommentText is the plain-text representation of the comment.
	CommentText string `json:"comment_text,omitempty"`
	// User is the author of the comment.
	User User `json:"user,omitzero"`
	// Resolved reports whether an assigned comment has been resolved.
	Resolved bool `json:"resolved,omitempty"`
	// Assignee is the user assigned to the comment, if any.
	Assignee *User `json:"assignee,omitempty"`
	// AssignedBy is the user who assigned the comment, if any.
	AssignedBy *User `json:"assigned_by,omitempty"`
	// Reactions lists emoji reactions on the comment.
	Reactions []CommentReaction `json:"reactions,omitempty"`
	// Date is the creation timestamp in milliseconds.
	Date EpochMillis `json:"date,omitempty"`
	// ReplyCount is the number of threaded replies on the comment.
	ReplyCount FlexInt `json:"reply_count,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Comment, capturing unknown fields in Extra.
func (v *Comment) UnmarshalJSON(data []byte) error {
	type alias Comment
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Comment, re-emitting any preserved Extra fields.
func (v Comment) MarshalJSON() ([]byte, error) {
	type alias Comment
	return marshalWithExtra(alias(v), v.Extra)
}

// ViewParent identifies the hierarchy container owning a ClickUp [View].
type ViewParent struct {
	// ID is the Workspace, Space, Folder, or List identifier.
	ID StringID `json:"id,omitempty"`
	// Type is the hierarchy level code (7=Workspace, 4=Space, 5=Folder, 6=List).
	Type FlexInt `json:"type,omitempty"`
}

// ViewGrouping configures how tasks are grouped in a ClickUp [View].
type ViewGrouping struct {
	// Field is the grouping field ("none", "status", "priority", "assignee", "tag", "dueDate").
	Field string `json:"field,omitempty"`
	// Dir is the sort direction (1 ascending, -1 descending).
	Dir FlexInt `json:"dir,omitempty"`
	// Collapsed lists collapsed group identifiers.
	Collapsed []string `json:"collapsed,omitempty"`
	// Ignore reports whether grouping is ignored.
	Ignore bool `json:"ignore,omitempty"`
}

// ViewDivide configures swimlanes/division in a ClickUp [View].
type ViewDivide struct {
	// Field is the swimlane field name.
	Field string `json:"field,omitempty"`
	// Dir is the swimlane sort direction.
	Dir FlexInt `json:"dir,omitempty"`
	// Collapsed lists collapsed swimlane identifiers.
	Collapsed []string `json:"collapsed,omitempty"`
}

// ViewSortField configures one sort rule in [ViewSorting].
type ViewSortField struct {
	// Field is the field name to sort by.
	Field string `json:"field,omitempty"`
	// Dir is the sort direction (1 ascending, -1 descending).
	Dir FlexInt `json:"dir,omitempty"`
}

// ViewSorting configures sorting rules in a ClickUp [View].
type ViewSorting struct {
	// Fields lists ordered sort rules.
	Fields []ViewSortField `json:"fields,omitempty"`
}

// ViewFilterField represents one filter criterion inside [ViewFilters].
type ViewFilterField struct {
	// Field is the filtered field name.
	Field string `json:"field,omitempty"`
	// Op is the filter operator.
	Op string `json:"op,omitempty"`
	// Values holds the filter comparison values (free-form per field type).
	// See https://developer.clickup.com/reference/getview.
	Values []json.RawMessage `json:"values,omitempty"`
}

// ViewFilters configures task filters on a ClickUp [View].
type ViewFilters struct {
	// Op is the boolean combinator ("AND" or "OR").
	Op string `json:"op,omitempty"`
	// Fields lists individual filter conditions.
	Fields []ViewFilterField `json:"fields,omitempty"`
	// Search is the full-text search query applied to the view.
	Search string `json:"search,omitempty"`
	// ShowClosed reports whether closed tasks are included.
	ShowClosed bool `json:"show_closed,omitempty"`
}

// ViewColumnField describes one visible column in [ViewColumns].
type ViewColumnField struct {
	// Field is the column field identifier.
	Field string `json:"field,omitempty"`
	// Idx is the column position index.
	Idx FlexInt `json:"idx,omitempty"`
	// Width is the column pixel width.
	Width FlexInt `json:"width,omitempty"`
	// Hidden reports whether the column is hidden.
	Hidden bool `json:"hidden,omitempty"`
	// Name is the custom column header name, if any.
	Name string `json:"name,omitempty"`
}

// ViewColumns configures columns displayed in a ClickUp [View].
type ViewColumns struct {
	// Fields lists configured columns.
	Fields []ViewColumnField `json:"fields,omitempty"`
}

// ViewTeamSidebar configures the assignees sidebar on a ClickUp [View].
type ViewTeamSidebar struct {
	// Assignees lists assignee user IDs shown in the sidebar.
	Assignees []StringID `json:"assignees,omitempty"`
	// AssignedComments reports whether assigned comments are shown.
	AssignedComments bool `json:"assigned_comments,omitempty"`
	// UnassignedTasks reports whether unassigned tasks are shown.
	UnassignedTasks bool `json:"unassigned_tasks,omitempty"`
}

// ViewSettings holds display settings for a ClickUp [View].
type ViewSettings struct {
	// ShowTaskLocations reports whether task home locations are displayed.
	ShowTaskLocations bool `json:"show_task_locations,omitempty"`
	// ShowSubtasks controls subtask display mode (1=collapsed, 2=expanded, 3=separate).
	ShowSubtasks FlexInt `json:"show_subtasks,omitempty"`
	// ShowSubtaskParentNames reports whether parent names appear on subtasks.
	ShowSubtaskParentNames bool `json:"show_subtask_parent_names,omitempty"`
	// ShowClosedSubtasks reports whether closed subtasks are shown.
	ShowClosedSubtasks bool `json:"show_closed_subtasks,omitempty"`
	// ShowAssignees reports whether assignees are shown.
	ShowAssignees bool `json:"show_assignees,omitempty"`
	// ShowImages reports whether cover images are shown.
	ShowImages bool `json:"show_images,omitempty"`
	// CollapseEmptyColumns reports whether empty board columns are collapsed.
	CollapseEmptyColumns *bool `json:"collapse_empty_columns,omitempty"`
	// MeComments reports whether Me-mode comments are enabled.
	MeComments bool `json:"me_comments,omitempty"`
	// MeSubtasks reports whether Me-mode subtasks are enabled.
	MeSubtasks bool `json:"me_subtasks,omitempty"`
	// MeChecklists reports whether Me-mode checklists are enabled.
	MeChecklists bool `json:"me_checklists,omitempty"`
}

// View represents a ClickUp View at Workspace, Space, Folder, or List level.
type View struct {
	// ID is the View identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the View display name.
	Name string `json:"name,omitempty"`
	// Type is the View type (for example, "list", "board", "calendar", "gantt").
	Type string `json:"type,omitempty"`
	// Parent identifies the container owning this View.
	Parent ViewParent `json:"parent,omitzero"`
	// Grouping configures how tasks are grouped.
	Grouping ViewGrouping `json:"grouping,omitzero"`
	// Divide configures swimlanes.
	Divide ViewDivide `json:"divide,omitzero"`
	// Sorting configures task sorting rules.
	Sorting ViewSorting `json:"sorting,omitzero"`
	// Filters configures task filters.
	Filters ViewFilters `json:"filters,omitzero"`
	// Columns configures visible columns.
	Columns ViewColumns `json:"columns,omitzero"`
	// TeamSidebar configures the team sidebar.
	TeamSidebar ViewTeamSidebar `json:"team_sidebar,omitzero"`
	// Settings holds view display settings.
	Settings ViewSettings `json:"settings,omitzero"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// Creator is the numeric user ID of the View creator.
	Creator FlexInt `json:"creator,omitempty"`
	// Visibility is the View visibility setting.
	Visibility string `json:"visibility,omitempty"`
	// Protected reports whether the View is protected from edits.
	Protected bool `json:"protected,omitempty"`
	// ProtectedNote is an optional explanation for View protection.
	ProtectedNote string `json:"protected_note,omitempty"`
	// ProtectedBy is the user ID that protected the View.
	ProtectedBy StringID `json:"protected_by,omitempty"`
	// DateProtected is the timestamp when the View was protected.
	DateProtected EpochMillis `json:"date_protected,omitempty"`
	// Orderindex is the display order of the View.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Public reports whether the View is publicly shared.
	Public bool `json:"public,omitempty"`
	// PublicURL is the public share URL when Public is true.
	PublicURL string `json:"public_url,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes View, capturing unknown fields in Extra.
func (v *View) UnmarshalJSON(data []byte) error {
	type alias View
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes View, re-emitting any preserved Extra fields.
func (v View) MarshalJSON() ([]byte, error) {
	type alias View
	return marshalWithExtra(alias(v), v.Extra)
}

// TimeEntryTask holds task summary metadata embedded in a [TimeEntry].
type TimeEntryTask struct {
	// ID is the task identifier.
	ID StringID `json:"id,omitempty"`
	// CustomID is the custom task identifier, if enabled.
	CustomID string `json:"custom_id,omitempty"`
	// Name is the task title.
	Name string `json:"name,omitempty"`
	// Status is the task's workflow status.
	Status Status `json:"status,omitzero"`
	// CustomType is the custom task type identifier, if any.
	CustomType StringID `json:"custom_type,omitempty"`
}

// TimeEntryTaskLocation identifies the List, Folder, and Space of a
// [TimeEntry]'s task.
type TimeEntryTaskLocation struct {
	// ListID is the List identifier.
	ListID StringID `json:"list_id,omitempty"`
	// FolderID is the Folder identifier.
	FolderID StringID `json:"folder_id,omitempty"`
	// SpaceID is the Space identifier.
	SpaceID StringID `json:"space_id,omitempty"`
	// ListName is the List display name.
	ListName string `json:"list_name,omitempty"`
	// FolderName is the Folder display name.
	FolderName string `json:"folder_name,omitempty"`
	// SpaceName is the Space display name.
	SpaceName string `json:"space_name,omitempty"`
}

// TimeEntryApproval holds approval metadata for a [TimeEntry] on plans with
// timesheet approvals enabled.
type TimeEntryApproval struct {
	// ID is the approval record identifier.
	ID StringID `json:"id,omitempty"`
	// Status is the approval status string.
	Status string `json:"status,omitempty"`
}

// TimeEntry represents a ClickUp Time Tracking entry.
type TimeEntry struct {
	// ID is the time entry identifier.
	ID StringID `json:"id,omitempty"`
	// Task holds the associated task summary, if linked to a task.
	Task *TimeEntryTask `json:"task,omitempty"`
	// Wid is the Workspace identifier.
	Wid StringID `json:"wid,omitempty"`
	// User is the user who logged the time entry.
	User User `json:"user,omitzero"`
	// Billable reports whether the time entry is billable.
	Billable bool `json:"billable,omitempty"`
	// Start is the start timestamp in milliseconds.
	Start EpochMillis `json:"start,omitempty"`
	// End is the end timestamp in milliseconds.
	End EpochMillis `json:"end,omitempty"`
	// Duration is the duration in milliseconds (negative while a timer is running).
	Duration FlexInt `json:"duration,omitempty"`
	// Description is the time entry note.
	Description string `json:"description,omitempty"`
	// Tags lists tags applied to the time entry.
	Tags []Tag `json:"tags,omitempty"`
	// Source identifies the client that created the time entry (for example, "clickup").
	Source string `json:"source,omitempty"`
	// At is the last update timestamp in milliseconds.
	At EpochMillis `json:"at,omitempty"`
	// IsLocked reports whether the time entry is locked by a timesheet.
	IsLocked bool `json:"is_locked,omitempty"`
	// ApprovalID is the approval identifier, if any.
	ApprovalID StringID `json:"approval_id,omitempty"`
	// Approval holds approval metadata, if any.
	Approval *TimeEntryApproval `json:"approval,omitempty"`
	// TaskLocation identifies the task's hierarchy location.
	TaskLocation *TimeEntryTaskLocation `json:"task_location,omitempty"`
	// TaskTags lists tags on the associated task.
	TaskTags []Tag `json:"task_tags,omitempty"`
	// TaskURL is the web URL of the associated task.
	TaskURL string `json:"task_url,omitempty"`
	// Assignee is the assigned user ID on direct time entry create responses.
	Assignee FlexInt `json:"assignee,omitempty"`
	// TID is the task ID on direct time entry create responses.
	TID StringID `json:"tid,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes TimeEntry, capturing unknown fields in Extra.
func (v *TimeEntry) UnmarshalJSON(data []byte) error {
	type alias TimeEntry
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes TimeEntry, re-emitting any preserved Extra fields.
func (v TimeEntry) MarshalJSON() ([]byte, error) {
	type alias TimeEntry
	return marshalWithExtra(alias(v), v.Extra)
}

// TimeEntryHistoryItem represents one audit change record returned by
// [TimeTrackingService.History].
type TimeEntryHistoryItem struct {
	// ID is the history item identifier.
	ID StringID `json:"id,omitempty"`
	// Field is the name of the changed field.
	Field string `json:"field,omitempty"`
	// Before is the previous field value (free-form per changed field).
	// See https://developer.clickup.com/reference/gettimeentryhistory.
	Before json.RawMessage `json:"before,omitempty"`
	// After is the updated field value (free-form per changed field).
	// See https://developer.clickup.com/reference/gettimeentryhistory.
	After json.RawMessage `json:"after,omitempty"`
	// Date is the change timestamp in milliseconds.
	Date EpochMillis `json:"date,omitempty"`
	// UserID is the user who performed the change.
	UserID StringID `json:"userid,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes TimeEntryHistoryItem, capturing unknown fields in Extra.
func (v *TimeEntryHistoryItem) UnmarshalJSON(data []byte) error {
	type alias TimeEntryHistoryItem
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes TimeEntryHistoryItem, re-emitting any preserved Extra fields.
func (v TimeEntryHistoryItem) MarshalJSON() ([]byte, error) {
	type alias TimeEntryHistoryItem
	return marshalWithExtra(alias(v), v.Extra)
}

// KeyResult represents a ClickUp Goal Key Result (Target).
type KeyResult struct {
	// ID is the Key Result identifier.
	ID StringID `json:"id,omitempty"`
	// GoalID is the parent Goal identifier.
	GoalID StringID `json:"goal_id,omitempty"`
	// Name is the Key Result name.
	Name string `json:"name,omitempty"`
	// Type is the Key Result type ("number", "currency", "boolean", "percentage", "automatic").
	Type string `json:"type,omitempty"`
	// Creator is the numeric user ID of the creator.
	Creator FlexInt `json:"creator,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// GoalPrettyID is the human-readable Goal ID.
	GoalPrettyID StringID `json:"goal_pretty_id,omitempty"`
	// PercentCompleted is the completion percentage (0..1 or 0..100 depending on endpoint).
	PercentCompleted float64 `json:"percent_completed,omitempty"`
	// Completed reports whether the Key Result is completed.
	Completed bool `json:"completed,omitempty"`
	// TaskIDs lists linked task identifiers.
	TaskIDs []StringID `json:"task_ids,omitempty"`
	// SubcategoryIDs lists linked List identifiers.
	SubcategoryIDs []StringID `json:"subcategory_ids,omitempty"`
	// Owners lists users owning the Key Result.
	Owners []User `json:"owners,omitempty"`
	// LastAction holds the most recent progress update note, if present.
	LastAction *KeyResultAction `json:"last_action,omitempty"`
	// StepsStart is the starting value for numeric targets.
	StepsStart *float64 `json:"steps_start,omitempty"`
	// StepsEnd is the target end value.
	StepsEnd *float64 `json:"steps_end,omitempty"`
	// StepsCurrent is the current progress value.
	StepsCurrent *float64 `json:"steps_current,omitempty"`
	// Unit is the display unit (for example, "km", "$").
	Unit string `json:"unit,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes KeyResult, capturing unknown fields in Extra.
func (v *KeyResult) UnmarshalJSON(data []byte) error {
	type alias KeyResult
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes KeyResult, re-emitting any preserved Extra fields.
func (v KeyResult) MarshalJSON() ([]byte, error) {
	type alias KeyResult
	return marshalWithExtra(alias(v), v.Extra)
}

// KeyResultAction represents the latest progress update on a [KeyResult].
type KeyResultAction struct {
	// ID is the action identifier.
	ID StringID `json:"id,omitempty"`
	// KeyResultID is the parent Key Result identifier.
	KeyResultID StringID `json:"key_result_id,omitempty"`
	// UserID is the user who recorded the update.
	UserID FlexInt `json:"userid,omitempty"`
	// DateModified is the update timestamp in milliseconds.
	DateModified EpochMillis `json:"date_modified,omitempty"`
	// StepsTaken is the step delta recorded.
	StepsTaken *float64 `json:"steps_taken,omitempty"`
	// Note is the update note text.
	Note string `json:"note,omitempty"`
	// StepsBefore is the value before the update.
	StepsBefore *float64 `json:"steps_before,omitempty"`
	// StepsBeforeFloat is the floating-point value before the update.
	StepsBeforeFloat *float64 `json:"steps_before_float,omitempty"`
	// StepsCurrent is the value after the update.
	StepsCurrent *float64 `json:"steps_current,omitempty"`
	// StepsCurrentFloat is the floating-point value after the update.
	StepsCurrentFloat *float64 `json:"steps_current_float,omitempty"`
	// StepsTakenFloat is the floating-point step delta recorded.
	StepsTakenFloat *float64 `json:"steps_taken_float,omitempty"`
}

// GoalHistoryEntry represents a historical progress record on a [Goal].
type GoalHistoryEntry struct {
	// ID is the history entry identifier.
	ID StringID `json:"id,omitempty"`
	// Date is the history timestamp in milliseconds.
	Date EpochMillis `json:"date,omitempty"`
	// PercentCompleted is the completion percentage at this point in time.
	PercentCompleted float64 `json:"percent_completed,omitempty"`
}

// Goal represents a ClickUp Goal inside a Workspace.
type Goal struct {
	// ID is the Goal identifier.
	ID StringID `json:"id,omitempty"`
	// PrettyID is the short display ID (for example, "1").
	PrettyID StringID `json:"pretty_id,omitempty"`
	// Name is the Goal title.
	Name string `json:"name,omitempty"`
	// TeamID is the Workspace identifier.
	TeamID StringID `json:"team_id,omitempty"`
	// Creator is the numeric user ID of the creator.
	Creator FlexInt `json:"creator,omitempty"`
	// Owner is the primary owner user, if single-owner mode.
	Owner *User `json:"owner,omitempty"`
	// Color is the Goal hex color.
	Color string `json:"color,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// StartDate is the start timestamp in milliseconds.
	StartDate EpochMillis `json:"start_date,omitempty"`
	// DueDate is the due timestamp in milliseconds.
	DueDate EpochMillis `json:"due_date,omitempty"`
	// Description is the Goal description.
	Description string `json:"description,omitempty"`
	// Private reports whether the Goal is private.
	Private bool `json:"private,omitempty"`
	// Archived reports whether the Goal is archived.
	Archived bool `json:"archived,omitempty"`
	// MultipleOwners reports whether multiple owners are enabled.
	MultipleOwners bool `json:"multiple_owners,omitempty"`
	// EditorToken is the collaborative editor token wrapped in [Secret].
	EditorToken Secret `json:"editor_token,omitzero"`
	// DateUpdated is the last update timestamp in milliseconds.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
	// LastUpdate is the last update summary text.
	LastUpdate string `json:"last_update,omitempty"`
	// FolderID is the Goal Folder identifier, if any.
	FolderID StringID `json:"folder_id,omitempty"`
	// FolderAccess reports whether the caller can access the parent Goal Folder.
	FolderAccess bool `json:"folder_access,omitempty"`
	// Pinned reports whether the Goal is pinned.
	Pinned bool `json:"pinned,omitempty"`
	// Owners lists Goal owners.
	Owners []User `json:"owners,omitempty"`
	// KeyResultCount is the number of Key Results under the Goal.
	KeyResultCount FlexInt `json:"key_result_count,omitempty"`
	// Members lists members with access to the Goal.
	Members []Member `json:"members,omitempty"`
	// GroupMembers lists user groups with access to the Goal.
	GroupMembers []UserGroup `json:"group_members,omitempty"`
	// PercentCompleted is the overall completion percentage.
	PercentCompleted float64 `json:"percent_completed,omitempty"`
	// KeyResults lists the Goal's Key Results when returned.
	KeyResults []KeyResult `json:"key_results,omitempty"`
	// PrettyURL is the human-readable ClickUp web URL for the Goal.
	PrettyURL string `json:"pretty_url,omitempty"`
	// History lists historical progress entries for the Goal.
	History []GoalHistoryEntry `json:"history,omitempty"`
	// IsCreator reports whether the authenticated user created the Goal.
	IsCreator *bool `json:"isCreator,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Goal, capturing unknown fields in Extra.
func (v *Goal) UnmarshalJSON(data []byte) error {
	type alias Goal
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Goal, re-emitting any preserved Extra fields.
func (v Goal) MarshalJSON() ([]byte, error) {
	type alias Goal
	return marshalWithExtra(alias(v), v.Extra)
}

// GoalFolder represents a folder grouping ClickUp [Goal] items.
type GoalFolder struct {
	// ID is the Goal Folder identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the Goal Folder name.
	Name string `json:"name,omitempty"`
	// TeamID is the Workspace identifier.
	TeamID StringID `json:"team_id,omitempty"`
	// Private reports whether the Goal Folder is private.
	Private bool `json:"private,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// Creator is the numeric user ID of the creator.
	Creator FlexInt `json:"creator,omitempty"`
	// GoalCount is the number of goals inside the folder.
	GoalCount FlexInt `json:"goal_count,omitempty"`
	// Members lists members with access to the folder.
	Members []Member `json:"members,omitempty"`
	// Goals lists goals inside the folder.
	Goals []Goal `json:"goals,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes GoalFolder, capturing unknown fields in Extra.
func (v *GoalFolder) UnmarshalJSON(data []byte) error {
	type alias GoalFolder
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes GoalFolder, re-emitting any preserved Extra fields.
func (v GoalFolder) MarshalJSON() ([]byte, error) {
	type alias GoalFolder
	return marshalWithExtra(alias(v), v.Extra)
}

// WebhookHealth reports the delivery health status of a ClickUp [Webhook].
type WebhookHealth struct {
	// Status is the health state (for example, "active", "failing", "suspended").
	Status string `json:"status,omitempty"`
	// FailCount is the consecutive delivery failure count (suspended at 100).
	FailCount FlexInt `json:"fail_count,omitempty"`
}

// Webhook represents a ClickUp webhook subscription.
type Webhook struct {
	// ID is the webhook identifier.
	ID StringID `json:"id,omitempty"`
	// UserID is the numeric ID of the user who created the webhook.
	UserID FlexInt `json:"userid,omitempty"`
	// TeamID is the Workspace identifier.
	TeamID StringID `json:"team_id,omitempty"`
	// Endpoint is the HTTPS URL receiving webhook POST deliveries.
	Endpoint string `json:"endpoint,omitempty"`
	// ClientID is the OAuth client identifier if created via OAuth.
	ClientID StringID `json:"client_id,omitempty"`
	// Events lists subscribed webhook event names (or "*").
	Events []string `json:"events,omitempty"`
	// TaskID restricts deliveries to a specific task, if set.
	TaskID StringID `json:"task_id,omitempty"`
	// ListID restricts deliveries to a specific list, if set.
	ListID StringID `json:"list_id,omitempty"`
	// FolderID restricts deliveries to a specific folder, if set.
	FolderID StringID `json:"folder_id,omitempty"`
	// SpaceID restricts deliveries to a specific space, if set.
	SpaceID StringID `json:"space_id,omitempty"`
	// Health reports the webhook delivery status and failure count.
	Health WebhookHealth `json:"health,omitzero"`
	// Secret is the HMAC-SHA256 signing secret wrapped in [Secret].
	Secret Secret `json:"secret,omitzero"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Webhook, capturing unknown fields in Extra.
func (v *Webhook) UnmarshalJSON(data []byte) error {
	type alias Webhook
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Webhook, re-emitting any preserved Extra fields.
func (v Webhook) MarshalJSON() ([]byte, error) {
	type alias Webhook
	return marshalWithExtra(alias(v), v.Extra)
}

// DocParent identifies the parent location of a ClickUp v3 [Doc].
type DocParent struct {
	// ID is the parent object identifier.
	ID StringID `json:"id,omitempty"`
	// Type is the parent object type code (4=Space, 5=Folder, 6=List, 7=Everything, 12=Workspace).
	Type FlexInt `json:"type,omitempty"`
}

// DocAvatar represents the icon or emoji avatar of a ClickUp v3 [Doc] or [Page].
type DocAvatar struct {
	// Color is the avatar hex color.
	Color string `json:"color,omitempty"`
	// Value is the icon or emoji value.
	Value string `json:"value,omitempty"`
	// Source is the avatar source type.
	Source string `json:"source,omitempty"`
}

// PageCoverPosition specifies the focal point of a [PageCover] image.
type PageCoverPosition struct {
	// X is the horizontal focal coordinate.
	X *float64 `json:"x,omitempty"`
	// Y is the vertical focal coordinate.
	Y *float64 `json:"y,omitempty"`
}

// PageCover represents the cover banner of a ClickUp v3 [Page].
type PageCover struct {
	// Color is the solid cover color, if used.
	Color string `json:"color,omitempty"`
	// ImageURL is the cover image URL, if used.
	ImageURL string `json:"image_url,omitempty"`
	// Position is the cover focal position.
	Position *PageCoverPosition `json:"position,omitempty"`
}

// PagePresentation holds typography and layout presentation settings for a
// ClickUp v3 [Page] or [Doc] page_defaults.
type PagePresentation struct {
	// Font is the font family name.
	Font string `json:"font,omitempty"`
	// FontSize is the font size preset.
	FontSize string `json:"font_size,omitempty"`
	// LineHeight is the line height preset.
	LineHeight string `json:"line_height,omitempty"`
	// PageWidth is the page width preset.
	PageWidth string `json:"page_width,omitempty"`
	// ParagraphSpacing is the paragraph spacing preset.
	ParagraphSpacing string `json:"paragraph_spacing,omitempty"`
	// ShowAuthorHeader toggles the author header.
	ShowAuthorHeader *bool `json:"show_author_header,omitempty"`
	// ShowContributorHeader toggles the contributor header.
	ShowContributorHeader *bool `json:"show_contributor_header,omitempty"`
	// ShowCoverHeader toggles the cover banner.
	ShowCoverHeader *bool `json:"show_cover_header,omitempty"`
	// ShowDateHeader toggles the date header.
	ShowDateHeader *bool `json:"show_date_header,omitempty"`
	// ShowPageOutline toggles the page outline sidebar.
	ShowPageOutline *bool `json:"show_page_outline,omitempty"`
	// ShowSubPages toggles subpages display.
	ShowSubPages *bool `json:"show_sub_pages,omitempty"`
	// SubPageSize sets the subpage card size.
	SubPageSize string `json:"sub_page_size,omitempty"`
	// ShowSubTitleHeader toggles the subtitle header.
	ShowSubTitleHeader *bool `json:"show_sub_title_header,omitempty"`
	// ShowTitleIconHeader toggles the title icon header.
	ShowTitleIconHeader *bool `json:"show_title_icon_header,omitempty"`
	// ShowRelationships toggles task/doc relationships.
	ShowRelationships *bool `json:"show_relationships,omitempty"`
	// ShowRelationshipsCompact toggles compact relationships view.
	ShowRelationshipsCompact *bool `json:"show_relationships_compact,omitempty"`
	// ShowSubPagesAuthor toggles subpage author display.
	ShowSubPagesAuthor *bool `json:"show_sub_pages_author,omitempty"`
	// ShowSubPagesThumbnail toggles subpage thumbnail display.
	ShowSubPagesThumbnail *bool `json:"show_sub_pages_thumbnail,omitempty"`
	// ShowSubPagesCompact toggles compact subpages display.
	ShowSubPagesCompact *bool `json:"show_sub_pages_compact,omitempty"`
	// SubPagesStyle sets the subpages presentation style.
	SubPagesStyle string `json:"sub_pages_style,omitempty"`
	// Extra preserves undocumented presentation fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes PagePresentation, capturing unknown fields in Extra.
func (v *PagePresentation) UnmarshalJSON(data []byte) error {
	type alias PagePresentation
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes PagePresentation, re-emitting any preserved Extra fields.
func (v PagePresentation) MarshalJSON() ([]byte, error) {
	type alias PagePresentation
	return marshalWithExtra(alias(v), v.Extra)
}

// Doc represents a ClickUp v3 Doc.
type Doc struct {
	// ID is the Doc identifier.
	ID StringID `json:"id,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// DateUpdated is the last update timestamp in milliseconds.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
	// Name is the Doc title.
	Name string `json:"name,omitempty"`
	// Type is the Doc type code.
	Type FlexInt `json:"type,omitempty"`
	// Parent identifies the Doc's parent hierarchy location.
	Parent *DocParent `json:"parent,omitempty"`
	// Public reports whether the Doc is publicly shared.
	Public bool `json:"public,omitempty"`
	// WorkspaceID is the Workspace identifier.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// Creator is the numeric user ID of the Doc creator.
	Creator FlexInt `json:"creator,omitempty"`
	// Avatar holds the Doc's icon/emoji avatar.
	Avatar *DocAvatar `json:"avatar,omitempty"`
	// Deleted reports whether the Doc is deleted.
	Deleted bool `json:"deleted,omitempty"`
	// DateDeleted is the deletion timestamp in milliseconds.
	DateDeleted EpochMillis `json:"date_deleted,omitempty"`
	// DeletedBy is the user ID that deleted the Doc.
	DeletedBy *FlexInt `json:"deleted_by,omitempty"`
	// Archived reports whether the Doc is archived.
	Archived bool `json:"archived,omitempty"`
	// ArchivedBy is the user ID that archived the Doc.
	ArchivedBy *FlexInt `json:"archived_by,omitempty"`
	// DateArchived is the archive timestamp in milliseconds.
	DateArchived EpochMillis `json:"date_archived,omitempty"`
	// PageDefaults holds default page presentation settings for the Doc.
	PageDefaults *PagePresentation `json:"page_defaults,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Doc, capturing unknown fields in Extra.
func (v *Doc) UnmarshalJSON(data []byte) error {
	type alias Doc
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Doc, re-emitting any preserved Extra fields.
func (v Doc) MarshalJSON() ([]byte, error) {
	type alias Doc
	return marshalWithExtra(alias(v), v.Extra)
}

// PageListingItem represents a lightweight page node in a ClickUp v3 Doc page
// listing tree.
type PageListingItem struct {
	// ID is the page identifier.
	ID StringID `json:"id,omitempty"`
	// DocID is the parent Doc identifier.
	DocID StringID `json:"doc_id,omitempty"`
	// ParentPageID is the parent page identifier, if nested.
	ParentPageID StringID `json:"parent_page_id,omitempty"`
	// WorkspaceID is the Workspace identifier.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// Name is the page title.
	Name string `json:"name,omitempty"`
	// Pages lists nested child pages.
	Pages []PageListingItem `json:"pages,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes PageListingItem, capturing unknown fields in Extra.
func (v *PageListingItem) UnmarshalJSON(data []byte) error {
	type alias PageListingItem
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes PageListingItem, re-emitting any preserved Extra fields.
func (v PageListingItem) MarshalJSON() ([]byte, error) {
	type alias PageListingItem
	return marshalWithExtra(alias(v), v.Extra)
}

// Page represents a full ClickUp v3 Doc Page.
type Page struct {
	// ID is the page identifier.
	ID StringID `json:"id,omitempty"`
	// DocID is the parent Doc identifier.
	DocID StringID `json:"doc_id,omitempty"`
	// ParentPageID is the parent page identifier, if nested.
	ParentPageID StringID `json:"parent_page_id,omitempty"`
	// WorkspaceID is the Workspace identifier.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// Name is the page title.
	Name string `json:"name,omitempty"`
	// Pages lists nested child pages.
	Pages []Page `json:"pages,omitempty"`
	// SubTitle is the page subtitle.
	SubTitle string `json:"sub_title,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// DateUpdated is the last update timestamp in milliseconds.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
	// Content is the page body content (Markdown or HTML).
	Content string `json:"content,omitempty"`
	// Avatar holds the page icon/emoji avatar.
	Avatar *DocAvatar `json:"avatar,omitempty"`
	// CreatorID is the numeric user ID of the creator.
	CreatorID FlexInt `json:"creator_id,omitempty"`
	// Deleted reports whether the page is deleted.
	Deleted bool `json:"deleted,omitempty"`
	// DeletedBy is the user ID that deleted the page.
	DeletedBy *FlexInt `json:"deleted_by,omitempty"`
	// DateDeleted is the deletion timestamp in milliseconds.
	DateDeleted EpochMillis `json:"date_deleted,omitempty"`
	// DateEdited is the last edit timestamp in milliseconds.
	DateEdited EpochMillis `json:"date_edited,omitempty"`
	// EditedBy is the user ID that last edited the page.
	EditedBy *FlexInt `json:"edited_by,omitempty"`
	// Archived reports whether the page is archived.
	Archived bool `json:"archived,omitempty"`
	// ArchivedBy is the user ID that archived the page.
	ArchivedBy *FlexInt `json:"archived_by,omitempty"`
	// DateArchived is the archive timestamp in milliseconds.
	DateArchived EpochMillis `json:"date_archived,omitempty"`
	// Authors lists user IDs of page authors.
	Authors []FlexInt `json:"authors,omitempty"`
	// Contributors lists user IDs of page contributors.
	Contributors []FlexInt `json:"contributors,omitempty"`
	// Followers lists user IDs following the page.
	Followers []FlexInt `json:"followers,omitempty"`
	// GroupFollowers lists user group IDs following the page.
	GroupFollowers []StringID `json:"group_followers,omitempty"`
	// Cover holds the page cover banner configuration.
	Cover *PageCover `json:"cover,omitempty"`
	// Protected reports whether the page is protected from edits.
	Protected bool `json:"protected,omitempty"`
	// ProtectedBy is the user ID that protected the page.
	ProtectedBy *FlexInt `json:"protected_by,omitempty"`
	// ProtectedNote is an optional explanation for page protection.
	ProtectedNote string `json:"protected_note,omitempty"`
	// PresentationDetails holds page typography and layout settings.
	PresentationDetails *PagePresentation `json:"presentation_details,omitempty"`
	// OrderIndex is the page display order.
	OrderIndex OrderIndex `json:"order_index,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Page, capturing unknown fields in Extra.
func (v *Page) UnmarshalJSON(data []byte) error {
	type alias Page
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Page, re-emitting any preserved Extra fields.
func (v Page) MarshalJSON() ([]byte, error) {
	type alias Page
	return marshalWithExtra(alias(v), v.Extra)
}

// TimeInStatusDuration holds time-in-status totals for a single status.
type TimeInStatusDuration struct {
	// ByMinute is the duration in minutes.
	ByMinute FlexInt `json:"by_minute,omitempty"`
	// Since is the timestamp when the status started in milliseconds.
	Since EpochMillis `json:"since,omitempty"`
}

// TimeInStatusEntry represents a single status duration entry in a task's
// time-in-status breakdown.
type TimeInStatusEntry struct {
	// Status is the status name.
	Status string `json:"status,omitempty"`
	// Type is the status category (for example, "open", "custom", "closed").
	Type string `json:"type,omitempty"`
	// Color is the status hex color.
	Color string `json:"color,omitempty"`
	// TotalTime holds the duration spent in this status.
	TotalTime TimeInStatusDuration `json:"total_time,omitzero"`
	// Orderindex is the status order index.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
}

// TaskTimeInStatus represents the time-in-status response for a single task.
type TaskTimeInStatus struct {
	// CurrentStatus holds time spent in the task's current status.
	CurrentStatus TimeInStatusEntry `json:"current_status,omitzero"`
	// StatusHistory lists time spent in each historical status.
	StatusHistory []TimeInStatusEntry `json:"status_history,omitempty"`
}

// TaskUserEstimate represents one assignee's time estimate entry returned by
// ClickUp v3 time_estimates_by_user endpoints.
type TaskUserEstimate struct {
	// Assignee is the user ID (string or number).
	Assignee StringID `json:"assignee,omitempty"`
	// GroupID is the user group ID for group estimates, if applicable.
	GroupID StringID `json:"group_id,omitempty"`
	// TimeEstimate is the estimated duration in milliseconds.
	TimeEstimate FlexInt `json:"time_estimate,omitempty"`
}

// LegacyTimeInterval represents one interval in the legacy task time tracking
// endpoint (GET /v2/task/{task_id}/time).
type LegacyTimeInterval struct {
	// ID is the interval identifier.
	ID StringID `json:"id,omitempty"`
	// Start is the start timestamp in milliseconds.
	Start EpochMillis `json:"start,omitempty"`
	// End is the end timestamp in milliseconds.
	End EpochMillis `json:"end,omitempty"`
	// Time is the duration in milliseconds.
	Time FlexInt `json:"time,omitempty"`
	// Source is the source client string.
	Source string `json:"source,omitempty"`
	// DateAdded is the creation timestamp in milliseconds.
	DateAdded EpochMillis `json:"date_added,omitempty"`
}

// LegacyTaskTimeEntry represents one user's tracked intervals returned by
// [TimeTrackingService.ListLegacyTaskTime].
type LegacyTaskTimeEntry struct {
	// User is the user who tracked the time.
	User User `json:"user,omitzero"`
	// Time is the total duration in milliseconds.
	Time FlexInt `json:"time,omitempty"`
	// Intervals lists individual tracked time intervals.
	Intervals []LegacyTimeInterval `json:"intervals,omitempty"`
}
