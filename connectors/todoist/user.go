package todoist

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// UserService provides access to all 3 Todoist API v1 user and productivity
// endpoints.
type UserService struct {
	// client is the parent Todoist API client.
	client *Client
}

// CaptureUsage reports capture session quota usage for the current user.
type CaptureUsage struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// CurrentCount is the number of capture sessions used in the period.
	CurrentCount int `json:"current_count"`
	// Limit is the total capture session limit.
	Limit int `json:"limit"`
	// Remaining is the remaining capture sessions available.
	Remaining int `json:"remaining"`
	// ResetDate is the RFC 3339 date when usage resets.
	ResetDate string `json:"reset_date"`
}

// UnmarshalJSON decodes [CaptureUsage] while preserving unknown JSON fields.
func (c *CaptureUsage) UnmarshalJSON(data []byte) error {
	type alias CaptureUsage
	return unmarshalWithUnknown(data, (*alias)(c), &c.ExtraFields)
}

// MarshalJSON encodes c while preserving any unknown JSON fields.
func (c CaptureUsage) MarshalJSON() ([]byte, error) {
	type alias CaptureUsage
	return marshalWithUnknown(alias(c), c.ExtraFields)
}

// GettingStartedGuideProject describes an onboarding guide project on the user
// profile.
type GettingStartedGuideProject struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the onboarding project ID.
	ProjectID string `json:"project_id"`
	// OnboardingUseCase is the onboarding use case name.
	OnboardingUseCase string `json:"onboarding_use_case"`
	// Completed reports whether the guide project is completed.
	Completed bool `json:"completed"`
	// Closed reports whether the guide project was closed.
	Closed bool `json:"closed,omitempty"`
}

// UnmarshalJSON decodes a [GettingStartedGuideProject] while preserving unknown fields.
func (g *GettingStartedGuideProject) UnmarshalJSON(data []byte) error {
	type alias GettingStartedGuideProject
	return unmarshalWithUnknown(data, (*alias)(g), &g.ExtraFields)
}

// MarshalJSON encodes g while preserving any unknown JSON fields.
func (g GettingStartedGuideProject) MarshalJSON() ([]byte, error) {
	type alias GettingStartedGuideProject
	return marshalWithUnknown(alias(g), g.ExtraFields)
}

// TimezoneInfo describes the user's configured timezone metadata.
type TimezoneInfo struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Timezone is the IANA timezone name.
	Timezone string `json:"timezone"`
	// GMTString is the formatted UTC offset string (for example, "-03:00").
	GMTString string `json:"gmt_string"`
	// Hours is the UTC offset hours component.
	Hours int `json:"hours"`
	// Minutes is the UTC offset minutes component.
	Minutes int `json:"minutes"`
	// IsDST is 1 when daylight saving time is active, or 0 otherwise.
	IsDST int `json:"is_dst"`
}

// UnmarshalJSON decodes [TimezoneInfo] while preserving unknown JSON fields.
func (t *TimezoneInfo) UnmarshalJSON(data []byte) error {
	type alias TimezoneInfo
	return unmarshalWithUnknown(data, (*alias)(t), &t.ExtraFields)
}

// MarshalJSON encodes t while preserving any unknown JSON fields.
func (t TimezoneInfo) MarshalJSON() ([]byte, error) {
	type alias TimezoneInfo
	return marshalWithUnknown(alias(t), t.ExtraFields)
}

// UrgentReminderDevice describes a mobile device registered for urgent
// reminders. DeviceToken is wrapped in [Secret].
type UrgentReminderDevice struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// DeviceID is the device identifier.
	DeviceID string `json:"device_id"`
	// DeviceName is the human-readable device name, if set.
	DeviceName string `json:"device_name,omitempty"`
	// DevicePlatform is "ios" or "android".
	DevicePlatform string `json:"device_platform"`
	// DeviceToken is the push notification token wrapped in [Secret].
	DeviceToken Secret `json:"device_token"`
}

// UnmarshalJSON decodes an [UrgentReminderDevice] while preserving unknown fields.
func (u *UrgentReminderDevice) UnmarshalJSON(data []byte) error {
	type alias UrgentReminderDevice
	return unmarshalWithUnknown(data, (*alias)(u), &u.ExtraFields)
}

// MarshalJSON encodes u while preserving any unknown JSON fields.
func (u UrgentReminderDevice) MarshalJSON() ([]byte, error) {
	type alias UrgentReminderDevice
	return marshalWithUnknown(alias(u), u.ExtraFields)
}

// User represents the authenticated Todoist user profile (UserSyncView).
// The personal API token field is wrapped in [Secret].
type User struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the user ID.
	ID string `json:"id"`
	// Email is the user's email address.
	Email string `json:"email"`
	// FullName is the user's display name.
	FullName string `json:"full_name"`
	// Token is the user's personal API token wrapped in [Secret], when returned.
	Token Secret `json:"token,omitempty"`
	// ActivatedUser reports whether the account is activated.
	ActivatedUser bool `json:"activated_user"`
	// AutoReminder is the default automatic reminder offset in minutes.
	AutoReminder int `json:"auto_reminder"`
	// AvatarSmall is the small avatar URL.
	AvatarSmall string `json:"avatar_small,omitempty"`
	// AvatarMedium is the medium avatar URL.
	AvatarMedium string `json:"avatar_medium,omitempty"`
	// AvatarBig is the big avatar URL.
	AvatarBig string `json:"avatar_big,omitempty"`
	// AvatarS640 is the 640px avatar URL.
	AvatarS640 string `json:"avatar_s640,omitempty"`
	// ImageID is the avatar image identifier, if set.
	ImageID string `json:"image_id,omitempty"`
	// BusinessAccountID is the legacy business account ID, if any.
	BusinessAccountID string `json:"business_account_id,omitempty"`
	// InboxProjectID is the user's Inbox project ID.
	InboxProjectID string `json:"inbox_project_id,omitempty"`
	// CaptureSessionsUsage reports capture session quota usage.
	CaptureSessionsUsage CaptureUsage `json:"capture_sessions_usage"`
	// CompletedCount is the total completed tasks count.
	CompletedCount int `json:"completed_count,omitempty"`
	// CompletedToday is the number of tasks completed today.
	CompletedToday int `json:"completed_today,omitempty"`
	// DailyGoal is the daily completed tasks goal.
	DailyGoal int `json:"daily_goal"`
	// WeeklyGoal is the weekly completed tasks goal.
	WeeklyGoal int `json:"weekly_goal"`
	// DateFormat is 0 (DD-MM-YYYY) or 1 (MM-DD-YYYY).
	DateFormat int `json:"date_format"`
	// TimeFormat is 0 (24h) or 1 (12h), if set.
	TimeFormat *int `json:"time_format,omitempty"`
	// DaysOff lists weekday numbers (1..7) ignored for karma streaks.
	DaysOff []int `json:"days_off"`
	// DeletedAt is the deletion timestamp, if deleted.
	DeletedAt string `json:"deleted_at,omitempty"`
	// FeatureIdentifier is the feature bucketing identifier.
	FeatureIdentifier string `json:"feature_identifier"`
	// Features holds feature flags enabled for the user.
	Features json.RawMessage `json:"features"`
	// FreeTrialExpiresAt is the free trial expiration timestamp, if any.
	FreeTrialExpiresAt string `json:"free_trial_expires_at,omitempty"`
	// GettingStartedGuideProjects lists onboarding guide projects.
	GettingStartedGuideProjects []GettingStartedGuideProject `json:"getting_started_guide_projects,omitempty"`
	// HasAcceptedSupportAssistantTerms reports support assistant terms acceptance.
	HasAcceptedSupportAssistantTerms *bool `json:"has_accepted_support_assistant_terms,omitempty"`
	// HasMagicNumber reports whether a magic number is configured.
	HasMagicNumber bool `json:"has_magic_number"`
	// HasPassword reports whether the account has a password set.
	HasPassword bool `json:"has_password"`
	// HasStartedATrial reports whether the user has started a trial.
	HasStartedATrial bool `json:"has_started_a_trial"`
	// IsCelebrationsEnabled reports whether completion celebrations are enabled.
	IsCelebrationsEnabled bool `json:"is_celebrations_enabled"`
	// IsDeleted reports whether the user account is deleted.
	IsDeleted bool `json:"is_deleted,omitempty"`
	// IsOnboarded reports whether personal onboarding is finished.
	IsOnboarded *bool `json:"is_onboarded,omitempty"`
	// IsPremium reports whether the user has a paid subscription.
	IsPremium bool `json:"is_premium"`
	// IsTeamOnboarded reports whether team onboarding is finished.
	IsTeamOnboarded *bool `json:"is_team_onboarded,omitempty"`
	// JoinableWorkspace holds optional joinable workspace metadata.
	JoinableWorkspace json.RawMessage `json:"joinable_workspace,omitempty"`
	// JoinedAt is the RFC 3339 registration timestamp.
	JoinedAt string `json:"joined_at,omitempty"`
	// Karma is the user's karma score.
	Karma Decimal `json:"karma"`
	// KarmaTrend is "up", "down", or "-".
	KarmaTrend string `json:"karma_trend,omitempty"`
	// Lang is the user's UI language code (for example, "pt_BR" or "en").
	Lang string `json:"lang"`
	// MFAEnabled reports whether multi-factor authentication is enabled.
	MFAEnabled bool `json:"mfa_enabled"`
	// NextWeek is the weekday number (1..7) interpreted as "next week".
	NextWeek int `json:"next_week"`
	// OnboardedDatedTasksCreated tracks onboarding milestone completion.
	OnboardedDatedTasksCreated *bool `json:"onboarded_dated_tasks_created,omitempty"`
	// OnboardedDesktopAccessed tracks desktop onboarding access.
	OnboardedDesktopAccessed *bool `json:"onboarded_desktop_accessed,omitempty"`
	// OnboardedDesktopSkipped tracks desktop onboarding skip.
	OnboardedDesktopSkipped *bool `json:"onboarded_desktop_skipped,omitempty"`
	// OnboardedMobileAccessed tracks mobile onboarding access.
	OnboardedMobileAccessed *bool `json:"onboarded_mobile_accessed,omitempty"`
	// OnboardedTasksCompleted tracks onboarding task completion.
	OnboardedTasksCompleted *bool `json:"onboarded_tasks_completed,omitempty"`
	// OnboardingCompleted reports whether onboarding is complete.
	OnboardingCompleted bool `json:"onboarding_completed"`
	// OnboardingInitiated reports whether onboarding was initiated.
	OnboardingInitiated bool `json:"onboarding_initiated"`
	// OnboardingLevel is "beginner", "intermediate", or "pro".
	OnboardingLevel string `json:"onboarding_level,omitempty"`
	// OnboardingPersona is the selected onboarding persona.
	OnboardingPersona string `json:"onboarding_persona,omitempty"`
	// OnboardingRole is the selected onboarding role.
	OnboardingRole string `json:"onboarding_role,omitempty"`
	// OnboardingStarted reports whether onboarding started.
	OnboardingStarted bool `json:"onboarding_started"`
	// OnboardingTeamMode reports whether team onboarding mode was enabled.
	OnboardingTeamMode *bool `json:"onboarding_team_mode,omitempty"`
	// OnboardingUseCases lists selected onboarding use cases.
	OnboardingUseCases []string `json:"onboarding_use_cases,omitempty"`
	// PremiumStatus describes the user's subscription tier.
	PremiumStatus string `json:"premium_status,omitempty"`
	// PremiumUntil is the subscription expiration timestamp, if set.
	PremiumUntil string `json:"premium_until,omitempty"`
	// ShareLimit is the maximum number of project collaborators.
	ShareLimit int `json:"share_limit"`
	// SortOrder is the default project sort order (0 or 1).
	SortOrder int `json:"sort_order"`
	// StartDay is the first day of the week (1..7).
	StartDay int `json:"start_day"`
	// StartPage is the default start page identifier.
	StartPage string `json:"start_page"`
	// Status holds the user's current status, if set.
	Status *UserStatus `json:"status,omitempty"`
	// TeamOnboardedProjectCreated tracks team onboarding project creation.
	TeamOnboardedProjectCreated *bool `json:"team_onboarded_project_created,omitempty"`
	// TeamOnboardedTeammateInvited tracks team onboarding teammate invite.
	TeamOnboardedTeammateInvited *bool `json:"team_onboarded_teammate_invited,omitempty"`
	// TeamOnboardedTemplateCreated tracks team onboarding template creation.
	TeamOnboardedTemplateCreated *bool `json:"team_onboarded_template_created,omitempty"`
	// TeamOnboardedToolkitAccessed tracks team onboarding toolkit access.
	TeamOnboardedToolkitAccessed *bool `json:"team_onboarded_toolkit_accessed,omitempty"`
	// TeamOnboardedVariant is the team onboarding experiment variant.
	TeamOnboardedVariant string `json:"team_onboarded_variant,omitempty"`
	// TeamOnboardedWorkspaceID is the workspace ID from team onboarding.
	TeamOnboardedWorkspaceID string `json:"team_onboarded_workspace_id,omitempty"`
	// ThemeAppearance is "light", "dark", or "system".
	ThemeAppearance string `json:"theme_appearance"`
	// ThemeID is the selected UI theme identifier.
	ThemeID string `json:"theme_id"`
	// TZInfo holds the user's timezone details.
	TZInfo TimezoneInfo `json:"tz_info"`
	// UrgentReminderDevice holds the device registered for urgent reminders.
	UrgentReminderDevice *UrgentReminderDevice `json:"urgent_reminder_device,omitempty"`
	// VerificationStatus is "unverified", "verified", "blocked", or "legacy".
	VerificationStatus string `json:"verification_status"`
	// WebsocketURL is the internal Todoist realtime URL string.
	WebsocketURL string `json:"websocket_url"`
	// WeekendStartDay is the weekday number (1..7) starting the weekend.
	WeekendStartDay int `json:"weekend_start_day"`
}

// UnmarshalJSON decodes a [User] while preserving unknown JSON fields.
func (u *User) UnmarshalJSON(data []byte) error {
	type alias User
	return unmarshalWithUnknown(data, (*alias)(u), &u.ExtraFields)
}

// MarshalJSON encodes u while preserving any unknown JSON fields.
func (u User) MarshalJSON() ([]byte, error) {
	type alias User
	return marshalWithUnknown(alias(u), u.ExtraFields)
}

// ProjectCompletedItem counts completed tasks for one project in a day or week.
type ProjectCompletedItem struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the project ID.
	ID string `json:"id"`
	// Completed is the number of tasks completed in this project.
	Completed int `json:"completed"`
}

// UnmarshalJSON decodes a [ProjectCompletedItem] while preserving unknown fields.
func (p *ProjectCompletedItem) UnmarshalJSON(data []byte) error {
	type alias ProjectCompletedItem
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p ProjectCompletedItem) MarshalJSON() ([]byte, error) {
	type alias ProjectCompletedItem
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// DailyCompletionItem summarizes completed tasks on a single day.
type DailyCompletionItem struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Date is the date in "YYYY-MM-DD" format.
	Date string `json:"date"`
	// Items breaks down completed tasks by project.
	Items []ProjectCompletedItem `json:"items"`
	// TotalCompleted is the total tasks completed on Date.
	TotalCompleted int `json:"total_completed"`
}

// UnmarshalJSON decodes a [DailyCompletionItem] while preserving unknown fields.
func (d *DailyCompletionItem) UnmarshalJSON(data []byte) error {
	type alias DailyCompletionItem
	return unmarshalWithUnknown(data, (*alias)(d), &d.ExtraFields)
}

// MarshalJSON encodes d while preserving any unknown JSON fields.
func (d DailyCompletionItem) MarshalJSON() ([]byte, error) {
	type alias DailyCompletionItem
	return marshalWithUnknown(alias(d), d.ExtraFields)
}

// WeeklyCompletionItem summarizes completed tasks across a week range.
type WeeklyCompletionItem struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// From is the week start date.
	From string `json:"from"`
	// To is the week end date.
	To string `json:"to"`
	// Items breaks down completed tasks by project.
	Items []ProjectCompletedItem `json:"items"`
	// TotalCompleted is the total tasks completed in the week.
	TotalCompleted int `json:"total_completed"`
}

// UnmarshalJSON decodes a [WeeklyCompletionItem] while preserving unknown fields.
func (w *WeeklyCompletionItem) UnmarshalJSON(data []byte) error {
	type alias WeeklyCompletionItem
	return unmarshalWithUnknown(data, (*alias)(w), &w.ExtraFields)
}

// MarshalJSON encodes w while preserving any unknown JSON fields.
func (w WeeklyCompletionItem) MarshalJSON() ([]byte, error) {
	type alias WeeklyCompletionItem
	return marshalWithUnknown(alias(w), w.ExtraFields)
}

// StreakInfo describes a daily or weekly goal streak.
type StreakInfo struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Count is the length of the streak.
	Count int `json:"count"`
	// Start is the streak start date.
	Start string `json:"start,omitempty"`
	// End is the streak end date.
	End string `json:"end,omitempty"`
}

// UnmarshalJSON decodes a [StreakInfo] while preserving unknown fields.
func (s *StreakInfo) UnmarshalJSON(data []byte) error {
	type alias StreakInfo
	return unmarshalWithUnknown(data, (*alias)(s), &s.ExtraFields)
}

// MarshalJSON encodes s while preserving any unknown JSON fields.
func (s StreakInfo) MarshalJSON() ([]byte, error) {
	type alias StreakInfo
	return marshalWithUnknown(alias(s), s.ExtraFields)
}

// GoalsSettings holds the user's karma goals and streak statistics.
type GoalsSettings struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// User is the user identifier string.
	User string `json:"user"`
	// UserID is the user ID.
	UserID string `json:"user_id"`
	// DailyGoal is the daily task goal.
	DailyGoal int `json:"daily_goal"`
	// WeeklyGoal is the weekly task goal.
	WeeklyGoal int `json:"weekly_goal"`
	// IgnoreDays lists weekday numbers ignored for streaks.
	IgnoreDays []int `json:"ignore_days"`
	// KarmaDisabled is 1 when karma tracking is disabled.
	KarmaDisabled int `json:"karma_disabled"`
	// VacationMode is 1 when vacation mode is active.
	VacationMode int `json:"vacation_mode"`
	// CurrentDailyStreak is the active daily streak.
	CurrentDailyStreak StreakInfo `json:"current_daily_streak"`
	// CurrentWeeklyStreak is the active weekly streak.
	CurrentWeeklyStreak StreakInfo `json:"current_weekly_streak"`
	// LastDailyStreak is the previous daily streak.
	LastDailyStreak StreakInfo `json:"last_daily_streak"`
	// LastWeeklyStreak is the previous weekly streak.
	LastWeeklyStreak StreakInfo `json:"last_weekly_streak"`
	// MaxDailyStreak is the longest daily streak achieved.
	MaxDailyStreak StreakInfo `json:"max_daily_streak"`
	// MaxWeeklyStreak is the longest weekly streak achieved.
	MaxWeeklyStreak StreakInfo `json:"max_weekly_streak"`
}

// UnmarshalJSON decodes [GoalsSettings] while preserving unknown fields.
func (g *GoalsSettings) UnmarshalJSON(data []byte) error {
	type alias GoalsSettings
	return unmarshalWithUnknown(data, (*alias)(g), &g.ExtraFields)
}

// MarshalJSON encodes g while preserving any unknown JSON fields.
func (g GoalsSettings) MarshalJSON() ([]byte, error) {
	type alias GoalsSettings
	return marshalWithUnknown(alias(g), g.ExtraFields)
}

// GraphPoint is a single karma history data point.
type GraphPoint struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Date is the date string.
	Date string `json:"date"`
	// KarmaAvg is the average karma value on Date.
	KarmaAvg int `json:"karma_avg"`
}

// UnmarshalJSON decodes a [GraphPoint] while preserving unknown fields.
func (g *GraphPoint) UnmarshalJSON(data []byte) error {
	type alias GraphPoint
	return unmarshalWithUnknown(data, (*alias)(g), &g.ExtraFields)
}

// MarshalJSON encodes g while preserving any unknown JSON fields.
func (g GraphPoint) MarshalJSON() ([]byte, error) {
	type alias GraphPoint
	return marshalWithUnknown(alias(g), g.ExtraFields)
}

// KarmaUpdateReasonEntry describes a karma change event and its reasons.
type KarmaUpdateReasonEntry struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// NewKarma is the resulting karma score.
	NewKarma Decimal `json:"new_karma"`
	// PositiveKarma is the karma gained.
	PositiveKarma Decimal `json:"positive_karma"`
	// NegativeKarma is the karma lost.
	NegativeKarma Decimal `json:"negative_karma"`
	// PositiveKarmaReasons lists numeric positive karma reason codes.
	PositiveKarmaReasons []int `json:"positive_karma_reasons"`
	// NegativeKarmaReasons lists numeric negative karma reason codes.
	NegativeKarmaReasons []int `json:"negative_karma_reasons"`
	// Time is the timestamp of the karma update, if present.
	Time string `json:"time,omitempty"`
}

// UnmarshalJSON decodes a [KarmaUpdateReasonEntry] while preserving unknown fields.
func (k *KarmaUpdateReasonEntry) UnmarshalJSON(data []byte) error {
	type alias KarmaUpdateReasonEntry
	return unmarshalWithUnknown(data, (*alias)(k), &k.ExtraFields)
}

// MarshalJSON encodes k while preserving any unknown JSON fields.
func (k KarmaUpdateReasonEntry) MarshalJSON() ([]byte, error) {
	type alias KarmaUpdateReasonEntry
	return marshalWithUnknown(alias(k), k.ExtraFields)
}

// ProductivityStatsResponse is returned by [UserService.ProductivityStats]
// (GET /api/v1/tasks/completed/stats).
type ProductivityStatsResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// CompletedCount is the total number of completed tasks.
	CompletedCount int `json:"completed_count"`
	// DaysItems holds daily completion breakdowns.
	DaysItems []DailyCompletionItem `json:"days_items"`
	// WeekItems holds weekly completion breakdowns.
	WeekItems []WeeklyCompletionItem `json:"week_items"`
	// Goals holds the user's goal settings and streaks.
	Goals GoalsSettings `json:"goals"`
	// Karma is the current karma score.
	Karma Decimal `json:"karma"`
	// KarmaLastUpdate is the most recent karma delta.
	KarmaLastUpdate Decimal `json:"karma_last_update"`
	// KarmaTrend is the karma direction ("up", "down", or "-").
	KarmaTrend string `json:"karma_trend"`
	// KarmaGraphData holds historical karma graph points.
	KarmaGraphData []GraphPoint `json:"karma_graph_data"`
	// KarmaUpdateReasons lists recent karma update reasons.
	KarmaUpdateReasons []KarmaUpdateReasonEntry `json:"karma_update_reasons"`
	// ProjectColors maps project IDs to their color names.
	ProjectColors map[string]string `json:"project_colors"`
}

// UnmarshalJSON decodes a [ProductivityStatsResponse] while preserving unknown fields.
func (p *ProductivityStatsResponse) UnmarshalJSON(data []byte) error {
	type alias ProductivityStatsResponse
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p ProductivityStatsResponse) MarshalJSON() ([]byte, error) {
	type alias ProductivityStatsResponse
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// NotificationSettingUpdate is the request body for
// [UserService.UpdateNotificationSetting] (PUT /api/v1/notification_setting).
type NotificationSettingUpdate struct {
	// NotificationType is the notification event type (required).
	NotificationType string `json:"notification_type"`
	// Service is the notification channel ("email" or "push", required).
	Service ReminderServiceChannel `json:"service"`
	// DontNotify disables notifications for this event and channel when true.
	DontNotify bool `json:"dont_notify"`
}

// Get retrieves the authenticated user's profile (GET /api/v1/user).
func (s *UserService) Get(ctx context.Context) (User, *Response, error) {
	var out User
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "user"},
	}, &out)
	return out, resp, err
}

// ProductivityStats returns the user's completed task statistics and karma
// details (GET /api/v1/tasks/completed/stats).
func (s *UserService) ProductivityStats(ctx context.Context) (ProductivityStatsResponse, *Response, error) {
	var out ProductivityStatsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "tasks", "completed", "stats"},
	}, &out)
	return out, resp, err
}

// UpdateNotificationSetting updates a notification channel preference
// (PUT /api/v1/notification_setting). Never retries automatically.
func (s *UserService) UpdateNotificationSetting(ctx context.Context, params NotificationSettingUpdate) (map[string]map[string]bool, *Response, error) {
	if strings.TrimSpace(params.NotificationType) == "" {
		return nil, nil, errors.New("todoist: notification_type is required")
	}
	if params.Service == "" {
		return nil, nil, errors.New("todoist: notification service is required")
	}
	var out map[string]map[string]bool
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"api", "v1", "notification_setting"},
		body:         params,
	}, &out)
	return out, resp, err
}
