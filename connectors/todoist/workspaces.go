package todoist

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// WorkspacesService provides access to all 19 Todoist API v1 workspace
// endpoints.
type WorkspacesService struct {
	// client is the parent Todoist API client.
	client *Client
}

// WorkspaceRole identifies a user's role inside a workspace.
type WorkspaceRole string

// Supported workspace roles.
const (
	// WorkspaceRoleAdmin grants administrative workspace access.
	WorkspaceRoleAdmin WorkspaceRole = "ADMIN"
	// WorkspaceRoleMember grants standard member access.
	WorkspaceRoleMember WorkspaceRole = "MEMBER"
	// WorkspaceRoleGuest grants guest access.
	WorkspaceRoleGuest WorkspaceRole = "GUEST"
)

// DefaultCollaborators lists default collaborator user and group IDs for a
// workspace.
type DefaultCollaborators struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// PredefinedGroupIDs lists default collaborator group IDs.
	PredefinedGroupIDs []string `json:"predefined_group_ids,omitempty"`
	// UserIDs lists default collaborator user IDs.
	UserIDs []int64 `json:"user_ids,omitempty"`
}

// UnmarshalJSON decodes [DefaultCollaborators] while preserving unknown fields.
func (d *DefaultCollaborators) UnmarshalJSON(data []byte) error {
	type alias DefaultCollaborators
	return unmarshalWithUnknown(data, (*alias)(d), &d.ExtraFields)
}

// MarshalJSON encodes d while preserving any unknown JSON fields.
func (d DefaultCollaborators) MarshalJSON() ([]byte, error) {
	type alias DefaultCollaborators
	return marshalWithUnknown(alias(d), d.ExtraFields)
}

// WorkspacePlanLimitSettings describes feature flags and quotas for a
// workspace plan tier.
type WorkspacePlanLimitSettings struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// PlanName is the workspace plan name.
	PlanName string `json:"plan_name"`
	// AdminTools reports whether admin tools are enabled.
	AdminTools bool `json:"admin_tools,omitempty"`
	// AdvancedPermissions reports whether advanced permissions are enabled.
	AdvancedPermissions bool `json:"advanced_permissions"`
	// AutomaticBackups reports whether automatic backups are enabled.
	AutomaticBackups bool `json:"automatic_backups"`
	// CalendarLayout reports whether calendar layout is enabled.
	CalendarLayout bool `json:"calendar_layout,omitempty"`
	// Durations reports whether task durations are enabled.
	Durations bool `json:"durations"`
	// EmailAIForwarding reports whether AI email forwarding is enabled.
	EmailAIForwarding bool `json:"email_ai_forwarding,omitempty"`
	// EmailForwarding reports whether email forwarding is enabled.
	EmailForwarding bool `json:"email_forwarding,omitempty"`
	// MaxCollaborators is the maximum collaborators per project.
	MaxCollaborators int `json:"max_collaborators"`
	// MaxFilters is the maximum filters allowed.
	MaxFilters int `json:"max_filters,omitempty"`
	// MaxFoldersPerWorkspace is the maximum folders in the workspace.
	MaxFoldersPerWorkspace int `json:"max_folders_per_workspace"`
	// MaxGuestsPerWorkspace is the maximum guests in the workspace.
	MaxGuestsPerWorkspace int `json:"max_guests_per_workspace"`
	// MaxLiveNotifications is the maximum live notifications retained.
	MaxLiveNotifications int `json:"max_live_notifications,omitempty"`
	// MaxMonthlyCapture is the monthly capture quota.
	MaxMonthlyCapture int `json:"max_monthly_capture,omitempty"`
	// MaxMonthlyRamble is the monthly ramble quota.
	MaxMonthlyRamble int `json:"max_monthly_ramble,omitempty"`
	// MaxProjects is the maximum projects allowed.
	MaxProjects int `json:"max_projects"`
	// MaxWorkspaceTemplates is the maximum workspace templates allowed.
	MaxWorkspaceTemplates int `json:"max_workspace_templates,omitempty"`
	// MaxWorkspaceUsers is the maximum workspace members allowed.
	MaxWorkspaceUsers int `json:"max_workspace_users,omitempty"`
	// MaxWorkspaces is the maximum workspaces allowed.
	MaxWorkspaces int `json:"max_workspaces,omitempty"`
	// ProjectIcons reports whether custom project icons are enabled.
	ProjectIcons bool `json:"project_icons,omitempty"`
	// ProjectInsights reports whether project insights are enabled.
	ProjectInsights bool `json:"project_insights,omitempty"`
	// Reminders reports whether reminders are enabled.
	Reminders bool `json:"reminders"`
	// RemindersAtDue reports whether reminders at due time are enabled.
	RemindersAtDue bool `json:"reminders_at_due"`
	// SecurityControls reports whether workspace security controls are enabled.
	SecurityControls bool `json:"security_controls,omitempty"`
	// TableLayout reports whether table layout is enabled.
	TableLayout bool `json:"table_layout,omitempty"`
	// UploadLimitMB is the maximum upload file size in megabytes.
	UploadLimitMB int `json:"upload_limit_mb"`
}

// UnmarshalJSON decodes [WorkspacePlanLimitSettings] while preserving unknown fields.
func (w *WorkspacePlanLimitSettings) UnmarshalJSON(data []byte) error {
	type alias WorkspacePlanLimitSettings
	return unmarshalWithUnknown(data, (*alias)(w), &w.ExtraFields)
}

// MarshalJSON encodes w while preserving any unknown JSON fields.
func (w WorkspacePlanLimitSettings) MarshalJSON() ([]byte, error) {
	type alias WorkspacePlanLimitSettings
	return marshalWithUnknown(alias(w), w.ExtraFields)
}

// WorkspaceLimits holds current and upcoming workspace plan limits.
type WorkspaceLimits struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Current holds the active plan limits.
	Current WorkspacePlanLimitSettings `json:"current"`
	// Next holds the scheduled next-tier limits, if any.
	Next *WorkspacePlanLimitSettings `json:"next,omitempty"`
}

// UnmarshalJSON decodes [WorkspaceLimits] while preserving unknown fields.
func (w *WorkspaceLimits) UnmarshalJSON(data []byte) error {
	type alias WorkspaceLimits
	return unmarshalWithUnknown(data, (*alias)(w), &w.ExtraFields)
}

// MarshalJSON encodes w while preserving any unknown JSON fields.
func (w WorkspaceLimits) MarshalJSON() ([]byte, error) {
	type alias WorkspaceLimits
	return marshalWithUnknown(alias(w), w.ExtraFields)
}

// Workspace represents a Todoist team workspace (WorkspaceSyncView).
type Workspace struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the workspace ID.
	ID string `json:"id"`
	// Name is the workspace name.
	Name string `json:"name"`
	// Description is the workspace description.
	Description string `json:"description"`
	// Plan is "STARTER" or "BUSINESS".
	Plan string `json:"plan"`
	// Role is the current user's role in the workspace, if any.
	Role WorkspaceRole `json:"role,omitempty"`
	// CreatorID is the user ID that created the workspace.
	CreatorID string `json:"creator_id"`
	// CreatedAt is the RFC 3339 creation timestamp.
	CreatedAt string `json:"created_at,omitempty"`
	// InviteCode is the workspace invite code, if enabled.
	InviteCode string `json:"invite_code,omitempty"`
	// DomainName is the associated email domain name, if configured.
	DomainName string `json:"domain_name,omitempty"`
	// DomainDiscovery reports whether domain-based discovery is enabled.
	DomainDiscovery bool `json:"domain_discovery"`
	// RestrictEmailDomains restricts invites to the configured domain when true.
	RestrictEmailDomains bool `json:"restrict_email_domains"`
	// IsGuestAllowed reports whether guests may join the workspace.
	IsGuestAllowed bool `json:"is_guest_allowed"`
	// IsLinkSharingEnabled reports whether public link sharing is enabled.
	IsLinkSharingEnabled *bool `json:"is_link_sharing_enabled,omitempty"`
	// IsTrialPending reports whether a trial is pending.
	IsTrialPending bool `json:"is_trial_pending"`
	// IsCollapsed reports whether the workspace is collapsed in the sidebar.
	IsCollapsed bool `json:"is_collapsed"`
	// IsDeleted reports whether the workspace has been deleted.
	IsDeleted bool `json:"is_deleted"`
	// AdminSortingApplied reports whether admin project sorting is active.
	AdminSortingApplied bool `json:"admin_sorting_applied"`
	// UserSortingApplied reports whether user project sorting is active.
	UserSortingApplied bool `json:"user_sorting_applied"`
	// ProjectSortPreference is "MANUAL", "A_TO_Z", or "Z_TO_A".
	ProjectSortPreference string `json:"project_sort_preference"`
	// CurrentActiveProjects is the count of active workspace projects.
	CurrentActiveProjects *int `json:"current_active_projects,omitempty"`
	// CurrentMemberCount is the count of active workspace members.
	CurrentMemberCount *int `json:"current_member_count,omitempty"`
	// CurrentTemplateCount is the count of workspace templates.
	CurrentTemplateCount *int `json:"current_template_count,omitempty"`
	// DefaultCollaborators lists default collaborators for new projects.
	DefaultCollaborators DefaultCollaborators `json:"default_collaborators"`
	// Limits holds current and upcoming plan limits.
	Limits WorkspaceLimits `json:"limits"`
	// LogoSmall is the small workspace logo URL.
	LogoSmall string `json:"logo_small,omitempty"`
	// LogoMedium is the medium workspace logo URL.
	LogoMedium string `json:"logo_medium,omitempty"`
	// LogoBig is the big workspace logo URL.
	LogoBig string `json:"logo_big,omitempty"`
	// LogoS640 is the 640px workspace logo URL.
	LogoS640 string `json:"logo_s640,omitempty"`
	// MemberCountByType breaks down member counts by role.
	MemberCountByType map[string]int `json:"member_count_by_type,omitempty"`
	// PendingInvitations lists pending invitation email addresses.
	PendingInvitations []string `json:"pending_invitations"`
	// PendingInvitesByType breaks down pending invitations by role.
	PendingInvitesByType map[string]int `json:"pending_invites_by_type,omitempty"`
	// Properties holds workspace properties with unknown keys preserved in Extra.
	Properties *PublicWorkspaceProperties `json:"properties,omitempty"`
}

// UnmarshalJSON decodes a [Workspace] while preserving unknown JSON fields.
func (w *Workspace) UnmarshalJSON(data []byte) error {
	type alias Workspace
	return unmarshalWithUnknown(data, (*alias)(w), &w.ExtraFields)
}

// MarshalJSON encodes w while preserving any unknown JSON fields.
func (w Workspace) MarshalJSON() ([]byte, error) {
	type alias Workspace
	return marshalWithUnknown(alias(w), w.ExtraFields)
}

// WorkspaceCreationProperties holds optional metadata passed when creating a
// workspace.
type WorkspaceCreationProperties struct {
	// TeamOnboardedVariant is the optional onboarding experiment variant.
	TeamOnboardedVariant string `json:"team_onboarded_variant,omitempty"`
}

// PublicWorkspaceProperties holds public workspace metadata.
type PublicWorkspaceProperties struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// AcquisitionLoopLastShow is the last timestamp the acquisition loop showed.
	AcquisitionLoopLastShow string `json:"acquisition_loop_last_show,omitempty"`
	// AcquisitionSource is the acquisition source label.
	AcquisitionSource string `json:"acquisition_source,omitempty"`
	// BetaEnabled enables beta features when true.
	BetaEnabled *bool `json:"beta_enabled,omitempty"`
	// Country is the workspace country code.
	Country string `json:"country,omitempty"`
	// CreatedPlatform is "web", "ios", or "android".
	CreatedPlatform string `json:"created_platform,omitempty"`
	// CreatedProduct is "todoist", "comms", or "automations".
	CreatedProduct string `json:"created_product,omitempty"`
	// CreatorRole is the creator's role category.
	CreatorRole string `json:"creator_role,omitempty"`
	// DefaultAccessLevel is "restricted" or "team".
	DefaultAccessLevel string `json:"default_access_level,omitempty"`
	// Department is the workspace department category.
	Department string `json:"department,omitempty"`
	// DesktopWorkspaceModal identifies the desktop modal state.
	DesktopWorkspaceModal string `json:"desktop_workspace_modal,omitempty"`
	// Hdyhau records how the creator heard about Todoist.
	Hdyhau string `json:"hdyhau,omitempty"`
	// Industry is the workspace industry category.
	Industry string `json:"industry,omitempty"`
	// IntendedTeamSize is the intended team size bracket.
	IntendedTeamSize string `json:"intended_team_size,omitempty"`
	// OnboardingFilterID is the onboarding filter ID.
	OnboardingFilterID *int64 `json:"onboarding_filter_id,omitempty"`
	// OrganizationSize is the organization size bracket.
	OrganizationSize string `json:"organization_size,omitempty"`
	// Region is the workspace region string.
	Region string `json:"region,omitempty"`
	// TeamAcquisitionCohort is the team acquisition cohort label.
	TeamAcquisitionCohort string `json:"team_acquisition_cohort,omitempty"`
	// TypeOfWork is "projects", "processes", or "both".
	TypeOfWork string `json:"type_of_work,omitempty"`
}

// UnmarshalJSON decodes [PublicWorkspaceProperties] while preserving unknown fields.
func (p *PublicWorkspaceProperties) UnmarshalJSON(data []byte) error {
	type alias PublicWorkspaceProperties
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p PublicWorkspaceProperties) MarshalJSON() ([]byte, error) {
	type alias PublicWorkspaceProperties
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// WorkspaceCreate is the request body for [WorkspacesService.Create].
type WorkspaceCreate struct {
	// Name is the workspace name (required).
	Name string `json:"name"`
	// Description is an optional workspace description.
	Description string `json:"description,omitempty"`
	// DomainName is an optional company domain name.
	DomainName string `json:"domain_name,omitempty"`
	// DomainDiscovery enables domain discovery when true.
	DomainDiscovery *bool `json:"domain_discovery,omitempty"`
	// RestrictEmailDomains restricts membership to DomainName when true.
	RestrictEmailDomains *bool `json:"restrict_email_domains,omitempty"`
	// IsGuestAllowed allows guest users when true.
	IsGuestAllowed *bool `json:"is_guest_allowed,omitempty"`
	// IsLinkSharingEnabled enables link sharing when true.
	IsLinkSharingEnabled *bool `json:"is_link_sharing_enabled,omitempty"`
	// IsTrialPending marks a pending trial when true.
	IsTrialPending *bool `json:"is_trial_pending,omitempty"`
	// CreationProperties holds optional creation-time metadata.
	CreationProperties *WorkspaceCreationProperties `json:"creation_properties,omitempty"`
	// Properties holds optional public workspace properties.
	Properties *PublicWorkspaceProperties `json:"properties,omitempty"`
}

// WorkspaceUpdate is the request body for [WorkspacesService.Update].
type WorkspaceUpdate struct {
	// Name updates the workspace name.
	Name Optional[string] `json:"name,omitzero"`
	// Description updates or clears the workspace description.
	Description Optional[string] `json:"description,omitzero"`
	// DomainName updates or clears the domain name.
	DomainName Optional[string] `json:"domain_name,omitzero"`
	// DomainDiscovery updates domain discovery.
	DomainDiscovery Optional[bool] `json:"domain_discovery,omitzero"`
	// InviteCode updates or clears the invite code.
	InviteCode Optional[string] `json:"invite_code,omitzero"`
	// IsCollapsed updates sidebar collapsed state.
	IsCollapsed Optional[bool] `json:"is_collapsed,omitzero"`
	// IsGuestAllowed updates guest access.
	IsGuestAllowed Optional[bool] `json:"is_guest_allowed,omitzero"`
	// IsLinkSharingEnabled updates public link sharing.
	IsLinkSharingEnabled Optional[bool] `json:"is_link_sharing_enabled,omitzero"`
	// IsTrialPending updates trial pending state.
	IsTrialPending Optional[bool] `json:"is_trial_pending,omitzero"`
	// RestrictEmailDomains updates email domain restriction.
	RestrictEmailDomains Optional[bool] `json:"restrict_email_domains,omitzero"`
	// Properties updates public workspace properties.
	Properties Optional[PublicWorkspaceProperties] `json:"properties,omitzero"`
}

// WorkspaceInvitation represents a pending or resolved workspace invitation.
type WorkspaceInvitation struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the invitation ID.
	ID string `json:"id,omitempty"`
	// WorkspaceID is the target workspace ID.
	WorkspaceID string `json:"workspace_id"`
	// InviterID is the user ID that sent the invitation.
	InviterID string `json:"inviter_id"`
	// UserEmail is the invited email address.
	UserEmail string `json:"user_email"`
	// Role is the invited workspace role.
	Role WorkspaceRole `json:"role"`
	// App is the product app ("todoist", "comms", "automations").
	App string `json:"app,omitempty"`
}

// UnmarshalJSON decodes a [WorkspaceInvitation] while preserving unknown fields.
func (w *WorkspaceInvitation) UnmarshalJSON(data []byte) error {
	type alias WorkspaceInvitation
	return unmarshalWithUnknown(data, (*alias)(w), &w.ExtraFields)
}

// MarshalJSON encodes w while preserving any unknown JSON fields.
func (w WorkspaceInvitation) MarshalJSON() ([]byte, error) {
	type alias WorkspaceInvitation
	return marshalWithUnknown(alias(w), w.ExtraFields)
}

// WorkspaceInvitationDeleteRequest is the request body for
// [WorkspacesService.DeleteInvitation].
type WorkspaceInvitationDeleteRequest struct {
	// WorkspaceID is the workspace ID (required).
	WorkspaceID int64 `json:"workspace_id"`
	// UserEmail is the invited email address to revoke (required).
	UserEmail string `json:"user_email"`
}

// WorkspaceJoinRequest is the request body for [WorkspacesService.Join].
type WorkspaceJoinRequest struct {
	// InviteCode is the workspace invite code, if joining by code.
	InviteCode string `json:"invite_code,omitempty"`
	// WorkspaceID is the workspace ID, if joining by workspace ID.
	WorkspaceID *int64 `json:"workspace_id,omitempty"`
}

// WorkspaceUser represents a user's membership settings in a workspace
// (WorkspaceUserView).
type WorkspaceUser struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// UserID is the user ID.
	UserID string `json:"user_id"`
	// WorkspaceID is the workspace ID.
	WorkspaceID string `json:"workspace_id"`
	// Role is the user's workspace role.
	Role WorkspaceRole `json:"role,omitempty"`
	// CustomSortingApplied reports whether custom project sorting is enabled.
	CustomSortingApplied bool `json:"custom_sorting_applied,omitempty"`
	// ProjectSortPreference is "MANUAL", "A_TO_Z", or "Z_TO_A".
	ProjectSortPreference string `json:"project_sort_preference,omitempty"`
}

// UnmarshalJSON decodes a [WorkspaceUser] while preserving unknown fields.
func (u *WorkspaceUser) UnmarshalJSON(data []byte) error {
	type alias WorkspaceUser
	return unmarshalWithUnknown(data, (*alias)(u), &u.ExtraFields)
}

// MarshalJSON encodes u while preserving any unknown JSON fields.
func (u WorkspaceUser) MarshalJSON() ([]byte, error) {
	type alias WorkspaceUser
	return marshalWithUnknown(alias(u), u.ExtraFields)
}

// WorkspaceMember represents a member returned by [WorkspacesService.ListUsers]
// (MemberView).
type WorkspaceMember struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// UserID is the member's user ID.
	UserID string `json:"user_id"`
	// WorkspaceID is the workspace ID.
	WorkspaceID string `json:"workspace_id"`
	// FullName is the member's display name.
	FullName string `json:"full_name"`
	// UserEmail is the member's email address.
	UserEmail string `json:"user_email"`
	// ImageID is the member's avatar image ID, if set.
	ImageID string `json:"image_id,omitempty"`
	// Role is the member's workspace role.
	Role WorkspaceRole `json:"role"`
	// Timezone is the member's IANA timezone name.
	Timezone string `json:"timezone"`
	// IsAgent reports whether the member is an agent account.
	IsAgent bool `json:"is_agent,omitempty"`
	// IsDeleted reports whether the member account is deleted.
	IsDeleted bool `json:"is_deleted,omitempty"`
}

// UnmarshalJSON decodes a [WorkspaceMember] while preserving unknown fields.
func (m *WorkspaceMember) UnmarshalJSON(data []byte) error {
	type alias WorkspaceMember
	return unmarshalWithUnknown(data, (*alias)(m), &m.ExtraFields)
}

// MarshalJSON encodes m while preserving any unknown JSON fields.
func (m WorkspaceMember) MarshalJSON() ([]byte, error) {
	type alias WorkspaceMember
	return marshalWithUnknown(alias(m), m.ExtraFields)
}

// WorkspaceUsersListOptions configures [WorkspacesService.ListUsers].
type WorkspaceUsersListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// WorkspaceID optionally filters users to a single workspace.
	WorkspaceID *int64
	// Sort orders users by "id" or "name".
	Sort string
}

// WorkspaceUsersResponse is returned by [WorkspacesService.ListUsers].
type WorkspaceUsersResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// WorkspaceUsers contains the members in this page.
	WorkspaceUsers []WorkspaceMember `json:"workspace_users"`
	// HasMore reports whether additional pages exist.
	HasMore bool `json:"has_more"`
	// NextCursor is the opaque pagination cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// UnmarshalJSON decodes a [WorkspaceUsersResponse] while preserving unknown fields.
func (r *WorkspaceUsersResponse) UnmarshalJSON(data []byte) error {
	type alias WorkspaceUsersResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r WorkspaceUsersResponse) MarshalJSON() ([]byte, error) {
	type alias WorkspaceUsersResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// WorkspaceLogoParams configures [WorkspacesService.UpdateLogo].
type WorkspaceLogoParams struct {
	// WorkspaceID is the target workspace ID (required).
	WorkspaceID int64
	// File is the image file stream to upload (required).
	File FileUpload
	// Delete removes the workspace logo when true.
	Delete *bool
}

// TrialGrant describes a workspace trial grant bonus.
type TrialGrant struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// BonusDays is the number of bonus trial days.
	BonusDays int `json:"bonus_days"`
	// TrialDays is the base number of trial days.
	TrialDays int `json:"trial_days"`
	// Source is the trial grant source (for example, "twist_migration").
	Source string `json:"source"`
}

// UnmarshalJSON decodes a [TrialGrant] while preserving unknown JSON fields.
func (t *TrialGrant) UnmarshalJSON(data []byte) error {
	type alias TrialGrant
	return unmarshalWithUnknown(data, (*alias)(t), &t.ExtraFields)
}

// MarshalJSON encodes t while preserving any unknown JSON fields.
func (t TrialGrant) MarshalJSON() ([]byte, error) {
	type alias TrialGrant
	return marshalWithUnknown(alias(t), t.ExtraFields)
}

// FormattedPrice represents a single currency price in a [FormattedPriceListing].
type FormattedPrice struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Currency is the ISO 4217 currency code.
	Currency string `json:"currency"`
	// TaxBehavior describes tax inclusion ("exclusive", "inclusive", etc.).
	TaxBehavior string `json:"tax_behavior"`
	// UnitAmount is the price in the currency's smallest integer unit (cents).
	UnitAmount int64 `json:"unit_amount"`
}

// UnmarshalJSON decodes a [FormattedPrice] while preserving unknown fields.
func (p *FormattedPrice) UnmarshalJSON(data []byte) error {
	type alias FormattedPrice
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p FormattedPrice) MarshalJSON() ([]byte, error) {
	type alias FormattedPrice
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// FormattedPriceListing groups available prices by billing cycle.
type FormattedPriceListing struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// BillingCycle is "monthly" or "yearly".
	BillingCycle string `json:"billing_cycle"`
	// Prices lists currency prices for this billing cycle.
	Prices []FormattedPrice `json:"prices"`
}

// UnmarshalJSON decodes a [FormattedPriceListing] while preserving unknown fields.
func (p *FormattedPriceListing) UnmarshalJSON(data []byte) error {
	type alias FormattedPriceListing
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p FormattedPriceListing) MarshalJSON() ([]byte, error) {
	type alias FormattedPriceListing
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// PlanPrice represents a subscription plan price without using float64.
type PlanPrice struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Amount is the formatted plan price amount string.
	Amount string `json:"amount"`
	// RawAmount is the exact numeric price in the currency's smallest unit.
	RawAmount Decimal `json:"raw_amount"`
	// Currency is the ISO 4217 currency code.
	Currency string `json:"currency"`
	// BillingCycle is "monthly" or "yearly", when known.
	BillingCycle string `json:"billing_cycle,omitempty"`
	// TaxBehavior is "exclusive", "inclusive", or "unspecified".
	TaxBehavior string `json:"tax_behavior"`
}

// UnmarshalJSON decodes a [PlanPrice] while preserving unknown JSON fields.
func (p *PlanPrice) UnmarshalJSON(data []byte) error {
	type alias PlanPrice
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p PlanPrice) MarshalJSON() ([]byte, error) {
	type alias PlanPrice
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// WorkspacePlanDetails is returned by [WorkspacesService.PlanDetails].
type WorkspacePlanDetails struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// WorkspaceID is the numeric workspace ID.
	WorkspaceID int64 `json:"workspace_id"`
	// CurrentPlan is "Business" or "Starter".
	CurrentPlan string `json:"current_plan"`
	// CurrentPlanStatus is "Active", "Downgraded", "Cancelled", or "NeverSubscribed".
	CurrentPlanStatus string `json:"current_plan_status"`
	// CurrentActiveProjects is the current count of active projects.
	CurrentActiveProjects int `json:"current_active_projects"`
	// MaximumActiveProjects is the active project limit.
	MaximumActiveProjects int `json:"maximum_active_projects"`
	// CurrentMemberCount is the current workspace member count.
	CurrentMemberCount int `json:"current_member_count"`
	// CancelAtPeriodEnd reports whether the subscription cancels at period end.
	CancelAtPeriodEnd bool `json:"cancel_at_period_end"`
	// DowngradeAt is the scheduled downgrade timestamp, if any.
	DowngradeAt string `json:"downgrade_at,omitempty"`
	// HasBillingPortal reports whether a billing portal link is available.
	HasBillingPortal bool `json:"has_billing_portal"`
	// HasBillingPortalSwitchToAnnual reports whether annual switch is available.
	HasBillingPortalSwitchToAnnual bool `json:"has_billing_portal_switch_to_annual"`
	// HasTrialed reports whether the workspace has previously used a trial.
	HasTrialed bool `json:"has_trialed"`
	// IsTrialing reports whether the workspace is currently in a trial.
	IsTrialing bool `json:"is_trialing"`
	// TrialEndsAt is the trial end timestamp, if trialing.
	TrialEndsAt string `json:"trial_ends_at,omitempty"`
	// TrialGrant holds trial grant metadata, if any.
	TrialGrant *TrialGrant `json:"trial_grant,omitempty"`
	// PlanPrice holds the active plan price, when known.
	PlanPrice *PlanPrice `json:"plan_price,omitempty"`
	// PriceList lists available plan prices for the workspace country.
	PriceList []FormattedPriceListing `json:"price_list"`
}

// UnmarshalJSON decodes [WorkspacePlanDetails] while preserving unknown fields.
func (d *WorkspacePlanDetails) UnmarshalJSON(data []byte) error {
	type alias WorkspacePlanDetails
	return unmarshalWithUnknown(data, (*alias)(d), &d.ExtraFields)
}

// MarshalJSON encodes d while preserving any unknown JSON fields.
func (d WorkspacePlanDetails) MarshalJSON() ([]byte, error) {
	type alias WorkspacePlanDetails
	return marshalWithUnknown(alias(d), d.ExtraFields)
}

// WorkspaceProjectListItem represents a project summary returned by
// [WorkspacesService.ListActiveProjects] and
// [WorkspacesService.ListArchivedProjects] (WorkspaceProjectListOrderKeyView).
type WorkspaceProjectListItem struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the project ID.
	ProjectID string `json:"project_id"`
	// WorkspaceID is the numeric workspace ID.
	WorkspaceID int64 `json:"workspace_id"`
	// Name is the project name.
	Name string `json:"name,omitempty"`
	// Description is the project description.
	Description string `json:"description,omitempty"`
	// Color is the numeric color ID, if set.
	Color *int `json:"color,omitempty"`
	// Icon is the project icon name, if set.
	Icon string `json:"icon,omitempty"`
	// FolderID is the folder ID, if set.
	FolderID *int64 `json:"folder_id,omitempty"`
	// DefaultOrderKey is the fractional indexing sort key.
	DefaultOrderKey string `json:"default_order_key,omitempty"`
	// Role is the user's collaborator role on the project, if any.
	Role string `json:"_role,omitempty"`
	// Access holds the project visibility and configuration.
	Access *ProjectAccess `json:"access,omitempty"`
	// PublicAccess reports whether the project has public access.
	PublicAccess bool `json:"public_access"`
	// InitiatedByUID is the user ID that created the project.
	InitiatedByUID int64 `json:"initiated_by_uid"`
	// IsArchived reports whether the project is archived.
	IsArchived bool `json:"is_archived,omitempty"`
	// ArchivedDate is the formatted archive date, if archived.
	ArchivedDate string `json:"archived_date,omitempty"`
	// ArchivedTimestamp is the Unix timestamp when archived.
	ArchivedTimestamp int64 `json:"archived_timestamp,omitempty"`
	// IsFrozen reports whether the project is frozen.
	IsFrozen bool `json:"is_frozen,omitempty"`
	// IsInviteOnly reports whether the project is invite-only.
	IsInviteOnly *bool `json:"is_invite_only,omitempty"`
	// IsProjectInsightsEnabled reports whether project insights are enabled.
	IsProjectInsightsEnabled bool `json:"is_project_insights_enabled,omitempty"`
	// Status is the workspace project status.
	Status ProjectStatus `json:"status,omitempty"`
	// ViewStyle is "LIST", "BOARD", "CALENDAR", or "TABLE".
	ViewStyle string `json:"view_style,omitempty"`
}

// UnmarshalJSON decodes a [WorkspaceProjectListItem] while preserving unknown fields.
func (p *WorkspaceProjectListItem) UnmarshalJSON(data []byte) error {
	type alias WorkspaceProjectListItem
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p WorkspaceProjectListItem) MarshalJSON() ([]byte, error) {
	type alias WorkspaceProjectListItem
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// WorkspaceProjectsResponse is returned by
// [WorkspacesService.ListActiveProjects] and
// [WorkspacesService.ListArchivedProjects].
type WorkspaceProjectsResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// WorkspaceProjects contains the projects in this page.
	WorkspaceProjects []WorkspaceProjectListItem `json:"workspace_projects"`
	// HasMore reports whether more projects are available.
	HasMore bool `json:"has_more"`
	// NextCursor is the opaque pagination cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// UnmarshalJSON decodes a [WorkspaceProjectsResponse] while preserving unknown fields.
func (r *WorkspaceProjectsResponse) UnmarshalJSON(data []byte) error {
	type alias WorkspaceProjectsResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r WorkspaceProjectsResponse) MarshalJSON() ([]byte, error) {
	type alias WorkspaceProjectsResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// WorkspaceInviteUsersRequest is the request body for
// [WorkspacesService.InviteUsers].
type WorkspaceInviteUsersRequest struct {
	// EmailList lists the email addresses to invite (required).
	EmailList []string `json:"email_list"`
	// Role sets the invited role ("ADMIN", "MEMBER", or "GUEST").
	Role WorkspaceRole `json:"role,omitempty"`
	// App selects the product app ("todoist", "comms", or "automations").
	App string `json:"app,omitempty"`
}

// MarshalJSON encodes WorkspaceInviteUsersRequest ensuring required EmailList
// never serializes as JSON null without mutating the caller's value.
func (r WorkspaceInviteUsersRequest) MarshalJSON() ([]byte, error) {
	type alias WorkspaceInviteUsersRequest
	out := alias(r)
	if out.EmailList == nil {
		out.EmailList = []string{}
	}
	return json.Marshal(out)
}

// WorkspaceInviteUsersResponse is returned by [WorkspacesService.InviteUsers].
type WorkspaceInviteUsersResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// InvitedEmails lists the email addresses that were sent invitations.
	InvitedEmails []string `json:"invited_emails"`
}

// UnmarshalJSON decodes a [WorkspaceInviteUsersResponse] while preserving unknown fields.
func (r *WorkspaceInviteUsersResponse) UnmarshalJSON(data []byte) error {
	type alias WorkspaceInviteUsersResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r WorkspaceInviteUsersResponse) MarshalJSON() ([]byte, error) {
	type alias WorkspaceInviteUsersResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// WorkspaceUserUpdateRequest is the request body for
// [WorkspacesService.UpdateUser].
type WorkspaceUserUpdateRequest struct {
	// Role is the new workspace role for the user (required).
	Role WorkspaceRole `json:"role"`
}

// List returns all workspaces the authenticated user belongs to
// (GET /api/v1/workspaces).
func (s *WorkspacesService) List(ctx context.Context) ([]Workspace, *Response, error) {
	var out []Workspace
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "workspaces"},
	}, &out)
	return out, resp, err
}

// Create creates a new workspace (POST /api/v1/workspaces). Never retries
// automatically.
func (s *WorkspacesService) Create(ctx context.Context, params WorkspaceCreate) (Workspace, *Response, error) {
	if strings.TrimSpace(params.Name) == "" {
		return Workspace{}, nil, errors.New("todoist: workspace name is required")
	}
	var out Workspace
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "workspaces"},
		body:         params,
	}, &out)
	return out, resp, err
}

// Get retrieves a workspace by ID (GET /api/v1/workspaces/{workspace_id}).
func (s *WorkspacesService) Get(ctx context.Context, workspaceID string) (Workspace, *Response, error) {
	if err := validatePathSegment(workspaceID); err != nil {
		return Workspace{}, nil, err
	}
	var out Workspace
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "workspaces", workspaceID},
	}, &out)
	return out, resp, err
}

// Update modifies a workspace (POST /api/v1/workspaces/{workspace_id}). Never
// retries automatically.
func (s *WorkspacesService) Update(ctx context.Context, workspaceID string, params WorkspaceUpdate) (Workspace, *Response, error) {
	if err := validatePathSegment(workspaceID); err != nil {
		return Workspace{}, nil, err
	}
	var out Workspace
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "workspaces", workspaceID},
		body:         params,
	}, &out)
	return out, resp, err
}

// Delete permanently deletes a workspace and all of its projects and data
// (DELETE /api/v1/workspaces/{workspace_id}).
//
// Destructive operation: permanently deletes workspace data and never retries
// automatically after failure.
func (s *WorkspacesService) Delete(ctx context.Context, workspaceID string) (*Response, error) {
	if err := validatePathSegment(workspaceID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "workspaces", workspaceID},
	}, nil)
}

// ListInvitations returns pending invitation email addresses for a workspace
// (GET /api/v1/workspaces/invitations).
func (s *WorkspacesService) ListInvitations(ctx context.Context, workspaceID int64) ([]string, *Response, error) {
	if workspaceID <= 0 {
		return nil, nil, errors.New("todoist: workspace_id must be positive")
	}
	var out []string
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "workspaces", "invitations"},
		query:        url.Values{"workspace_id": []string{strconv.FormatInt(workspaceID, 10)}},
	}, &out)
	return out, resp, err
}

// ListAllInvitations returns detailed invitation objects for a workspace
// (GET /api/v1/workspaces/invitations/all).
func (s *WorkspacesService) ListAllInvitations(ctx context.Context, workspaceID int64) ([]WorkspaceInvitation, *Response, error) {
	if workspaceID <= 0 {
		return nil, nil, errors.New("todoist: workspace_id must be positive")
	}
	var out []WorkspaceInvitation
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "workspaces", "invitations", "all"},
		query:        url.Values{"workspace_id": []string{strconv.FormatInt(workspaceID, 10)}},
	}, &out)
	return out, resp, err
}

// DeleteInvitation cancels a pending workspace invitation
// (POST /api/v1/workspaces/invitations/delete).
//
// Destructive operation: revokes the pending invitation and never retries
// automatically after failure.
func (s *WorkspacesService) DeleteInvitation(ctx context.Context, params WorkspaceInvitationDeleteRequest) (WorkspaceInvitation, *Response, error) {
	if params.WorkspaceID <= 0 || strings.TrimSpace(params.UserEmail) == "" {
		return WorkspaceInvitation{}, nil, errors.New("todoist: workspace_id and user_email are required")
	}
	var out WorkspaceInvitation
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "workspaces", "invitations", "delete"},
		body:         params,
	}, &out)
	return out, resp, err
}

// AcceptInvitation accepts a workspace invitation by invite code
// (PUT /api/v1/workspaces/invitations/{invite_code}/accept). Never retries
// automatically.
func (s *WorkspacesService) AcceptInvitation(ctx context.Context, inviteCode string) (WorkspaceInvitation, *Response, error) {
	if err := validatePathSegment(inviteCode); err != nil {
		return WorkspaceInvitation{}, nil, err
	}
	var out WorkspaceInvitation
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"api", "v1", "workspaces", "invitations", inviteCode, "accept"},
	}, &out)
	return out, resp, err
}

// RejectInvitation rejects a workspace invitation by invite code
// (PUT /api/v1/workspaces/invitations/{invite_code}/reject). Never retries
// automatically.
func (s *WorkspacesService) RejectInvitation(ctx context.Context, inviteCode string) (WorkspaceInvitation, *Response, error) {
	if err := validatePathSegment(inviteCode); err != nil {
		return WorkspaceInvitation{}, nil, err
	}
	var out WorkspaceInvitation
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"api", "v1", "workspaces", "invitations", inviteCode, "reject"},
	}, &out)
	return out, resp, err
}

// Join joins a workspace via invite code or workspace ID
// (POST /api/v1/workspaces/join). Never retries automatically.
func (s *WorkspacesService) Join(ctx context.Context, params WorkspaceJoinRequest) (WorkspaceUser, *Response, error) {
	var out WorkspaceUser
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "workspaces", "join"},
		body:         params,
	}, &out)
	return out, resp, err
}

// UpdateLogo uploads or deletes a workspace logo via multipart/form-data
// (POST /api/v1/workspaces/logo). Todoist may return null when deleting the
// logo. Never retries automatically.
func (s *WorkspacesService) UpdateLogo(ctx context.Context, params WorkspaceLogoParams) (*Workspace, *Response, error) {
	if params.WorkspaceID <= 0 {
		return nil, nil, errors.New("todoist: workspace_id must be positive")
	}
	fields := map[string]string{
		"workspace_id": strconv.FormatInt(params.WorkspaceID, 10),
	}
	order := []string{"workspace_id"}
	if params.Delete != nil {
		fields["delete"] = strconv.FormatBool(*params.Delete)
		order = append(order, "delete")
	}
	var out *Workspace
	resp, err := s.client.doMultipartUpload(ctx, multipartUploadOptions{
		pathSegments: []string{"api", "v1", "workspaces", "logo"},
		fileField:    "file",
		file:         params.File,
		fields:       fields,
		fieldOrder:   order,
	}, &out)
	return out, resp, err
}

// PlanDetails returns subscription and pricing details for a workspace
// (GET /api/v1/workspaces/plan_details).
func (s *WorkspacesService) PlanDetails(ctx context.Context, workspaceID int64) (WorkspacePlanDetails, *Response, error) {
	if workspaceID <= 0 {
		return WorkspacePlanDetails{}, nil, errors.New("todoist: workspace_id must be positive")
	}
	var out WorkspacePlanDetails
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "workspaces", "plan_details"},
		query:        url.Values{"workspace_id": []string{strconv.FormatInt(workspaceID, 10)}},
	}, &out)
	return out, resp, err
}

// ListUsers returns a page of workspace members (GET /api/v1/workspaces/users).
func (s *WorkspacesService) ListUsers(ctx context.Context, opts WorkspaceUsersListOptions) (WorkspaceUsersResponse, *Response, error) {
	q := url.Values{}
	opts.applyQuery(q)
	if opts.WorkspaceID != nil {
		q.Set("workspace_id", strconv.FormatInt(*opts.WorkspaceID, 10))
	}
	if opts.Sort != "" {
		q.Set("sort", opts.Sort)
	}
	var out WorkspaceUsersResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "workspaces", "users"},
		query:        q,
	}, &out)
	return out, resp, err
}

// ListActiveProjects returns a page of active projects in a workspace
// (GET /api/v1/workspaces/{workspace_id}/projects/active).
func (s *WorkspacesService) ListActiveProjects(ctx context.Context, workspaceID string, opts ListOptions) (WorkspaceProjectsResponse, *Response, error) {
	if err := validatePathSegment(workspaceID); err != nil {
		return WorkspaceProjectsResponse{}, nil, err
	}
	q := url.Values{}
	opts.applyQuery(q)
	var out WorkspaceProjectsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "workspaces", workspaceID, "projects", "active"},
		query:        q,
	}, &out)
	return out, resp, err
}

// ListArchivedProjects returns a page of archived projects in a workspace
// (GET /api/v1/workspaces/{workspace_id}/projects/archived).
func (s *WorkspacesService) ListArchivedProjects(ctx context.Context, workspaceID string, opts ListOptions) (WorkspaceProjectsResponse, *Response, error) {
	if err := validatePathSegment(workspaceID); err != nil {
		return WorkspaceProjectsResponse{}, nil, err
	}
	q := url.Values{}
	opts.applyQuery(q)
	var out WorkspaceProjectsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "workspaces", workspaceID, "projects", "archived"},
		query:        q,
	}, &out)
	return out, resp, err
}

// InviteUsers sends email invitations to join a workspace
// (POST /api/v1/workspaces/{workspace_id}/users/invite).
//
// External side effect: sends invitation emails to people and never retries
// automatically after failure.
func (s *WorkspacesService) InviteUsers(ctx context.Context, workspaceID string, params WorkspaceInviteUsersRequest) (WorkspaceInviteUsersResponse, *Response, error) {
	if err := validatePathSegment(workspaceID); err != nil {
		return WorkspaceInviteUsersResponse{}, nil, err
	}
	if len(params.EmailList) == 0 {
		return WorkspaceInviteUsersResponse{}, nil, errors.New("todoist: email_list must not be empty")
	}
	var out WorkspaceInviteUsersResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "workspaces", workspaceID, "users", "invite"},
		body:         params,
	}, &out)
	return out, resp, err
}

// UpdateUser updates a workspace member's role
// (POST /api/v1/workspaces/{workspace_id}/users/{user_id}). Never retries
// automatically.
func (s *WorkspacesService) UpdateUser(ctx context.Context, workspaceID, userID string, params WorkspaceUserUpdateRequest) (WorkspaceUser, *Response, error) {
	if err := validatePathSegment(workspaceID); err != nil {
		return WorkspaceUser{}, nil, err
	}
	if err := validatePathSegment(userID); err != nil {
		return WorkspaceUser{}, nil, err
	}
	if params.Role == "" {
		return WorkspaceUser{}, nil, errors.New("todoist: workspace user role is required")
	}
	var out WorkspaceUser
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "workspaces", workspaceID, "users", userID},
		body:         params,
	}, &out)
	return out, resp, err
}

// RemoveUser removes a member from a workspace
// (DELETE /api/v1/workspaces/{workspace_id}/users/{user_id}).
//
// Destructive operation: revokes workspace membership and never retries
// automatically after failure.
func (s *WorkspacesService) RemoveUser(ctx context.Context, workspaceID, userID string) (StatusOKResponse, *Response, error) {
	if err := validatePathSegment(workspaceID); err != nil {
		return StatusOKResponse{}, nil, err
	}
	if err := validatePathSegment(userID); err != nil {
		return StatusOKResponse{}, nil, err
	}
	var out StatusOKResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "workspaces", workspaceID, "users", userID},
	}, &out)
	return out, resp, err
}
