package todoist

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// TemplatesService provides access to all 17 Todoist API v1 template
// endpoints.
type TemplatesService struct {
	// client is the parent Todoist API client.
	client *Client
}

// ContentfulSEO holds SEO title and description metadata for a template or
// category.
type ContentfulSEO struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Title is the SEO page title.
	Title string `json:"title"`
	// Description is the optional SEO description.
	Description string `json:"description,omitempty"`
}

// UnmarshalJSON decodes [ContentfulSEO] while preserving unknown JSON fields.
func (s *ContentfulSEO) UnmarshalJSON(data []byte) error {
	type alias ContentfulSEO
	return unmarshalWithUnknown(data, (*alias)(s), &s.ExtraFields)
}

// MarshalJSON encodes s while preserving any unknown JSON fields.
func (s ContentfulSEO) MarshalJSON() ([]byte, error) {
	type alias ContentfulSEO
	return marshalWithUnknown(alias(s), s.ExtraFields)
}

// ContentfulLink describes a related resource link on a template.
type ContentfulLink struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Title is the link text.
	Title string `json:"title"`
	// URL is the link target URL.
	URL string `json:"url"`
}

// UnmarshalJSON decodes a [ContentfulLink] while preserving unknown fields.
func (l *ContentfulLink) UnmarshalJSON(data []byte) error {
	type alias ContentfulLink
	return unmarshalWithUnknown(data, (*alias)(l), &l.ExtraFields)
}

// MarshalJSON encodes l while preserving any unknown JSON fields.
func (l ContentfulLink) MarshalJSON() ([]byte, error) {
	type alias ContentfulLink
	return marshalWithUnknown(alias(l), l.ExtraFields)
}

// TemplatePerson identifies a template creator or editor (Person).
type TemplatePerson struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// UserID is the Todoist user ID, if applicable.
	UserID string `json:"user_id,omitempty"`
	// Name is the person's display name.
	Name string `json:"name"`
	// Position is the person's title or role.
	Position string `json:"position"`
	// Avatar is the avatar image URL.
	Avatar string `json:"avatar"`
}

// UnmarshalJSON decodes a [TemplatePerson] while preserving unknown fields.
func (p *TemplatePerson) UnmarshalJSON(data []byte) error {
	type alias TemplatePerson
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p TemplatePerson) MarshalJSON() ([]byte, error) {
	type alias TemplatePerson
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// Template represents a public or user-owned Todoist template
// (PublicTemplate / CreateUserTemplateResponse / UpdateUserTemplateResponse).
type Template struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the template identifier.
	ID string `json:"id"`
	// Name is the template name.
	Name string `json:"name"`
	// ShortDescription is the summary description.
	ShortDescription string `json:"short_description"`
	// LongDescription is the full template description.
	LongDescription string `json:"long_description"`
	// Instructions holds optional usage instructions.
	Instructions string `json:"instructions,omitempty"`
	// TemplateType is "project" or "setup".
	TemplateType string `json:"template_type"`
	// TemplateSource is "todoist" or "user".
	TemplateSource string `json:"template_source"`
	// TemplateColor is the color identifier, if set.
	TemplateColor string `json:"template_color,omitempty"`
	// BackgroundColor is the light-mode background color.
	BackgroundColor string `json:"background_color,omitempty"`
	// BackgroundColorDark is the dark-mode background color.
	BackgroundColorDark string `json:"background_color_dark,omitempty"`
	// CoverImage is the cover image URL.
	CoverImage string `json:"cover_image,omitempty"`
	// PreviewImage is the preview image URL.
	PreviewImage string `json:"preview_image,omitempty"`
	// ThumbnailImage is the light-mode thumbnail image URL.
	ThumbnailImage string `json:"thumbnail_image,omitempty"`
	// ThumbnailImageDark is the dark-mode thumbnail image URL.
	ThumbnailImageDark string `json:"thumbnail_image_dark,omitempty"`
	// VideoURL is the optional walkthrough video URL.
	VideoURL string `json:"video_url,omitempty"`
	// VideoPreviewImageURL is the video preview image URL.
	VideoPreviewImageURL string `json:"video_preview_image_url,omitempty"`
	// VideoThumbnailImage is the video thumbnail image URL.
	VideoThumbnailImage string `json:"video_thumbnail_image,omitempty"`
	// ImportURL is the template import URL, if any.
	ImportURL string `json:"import_url,omitempty"`
	// CategoryIDs lists category identifiers for this template.
	CategoryIDs []string `json:"category_ids"`
	// MoreResources lists related resource links.
	MoreResources []ContentfulLink `json:"more_resources"`
	// Creator identifies the template author.
	Creator TemplatePerson `json:"creator"`
	// LastEditedBy identifies the last editor, if any.
	LastEditedBy *TemplatePerson `json:"last_edited_by,omitempty"`
	// LastEditedAt is the RFC 3339 last edit timestamp.
	LastEditedAt string `json:"last_edited_at,omitempty"`
	// SEO holds optional SEO metadata.
	SEO *ContentfulSEO `json:"seo,omitempty"`
	// ViewType is the default project view style ("list", "board", "calendar", "table").
	ViewType ProjectViewStyle `json:"view_type,omitempty"`
	// WorkspaceID is the owning workspace ID, if any.
	WorkspaceID string `json:"workspace_id,omitempty"`
	// CanEdit reports whether the authenticated user can edit this template.
	CanEdit bool `json:"can_edit,omitempty"`
	// SharedWithWorkspaceMembers reports whether workspace members can access it.
	SharedWithWorkspaceMembers bool `json:"shared_with_workspace_members,omitempty"`
	// FilterCount is the number of filters in a setup template.
	FilterCount *int `json:"filter_count,omitempty"`
	// LabelCount is the number of labels in a setup template.
	LabelCount *int `json:"label_count,omitempty"`
	// ProjectCount is the number of projects in a setup template.
	ProjectCount *int `json:"project_count,omitempty"`
	// Status is "ok" when returned by [TemplatesService.UpdateUserTemplate].
	Status string `json:"status,omitempty"`
}

// UnmarshalJSON decodes a [Template] while preserving unknown JSON fields.
func (t *Template) UnmarshalJSON(data []byte) error {
	type alias Template
	return unmarshalWithUnknown(data, (*alias)(t), &t.ExtraFields)
}

// MarshalJSON encodes t while preserving any unknown JSON fields.
func (t Template) MarshalJSON() ([]byte, error) {
	type alias Template
	return marshalWithUnknown(alias(t), t.ExtraFields)
}

// TemplateCategory represents a template gallery category (ContentfulCategory).
type TemplateCategory struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the category identifier.
	ID string `json:"id"`
	// Name is the category name.
	Name string `json:"name"`
	// Description is the optional category description.
	Description string `json:"description,omitempty"`
	// SEO holds SEO metadata for the category.
	SEO ContentfulSEO `json:"seo"`
}

// UnmarshalJSON decodes a [TemplateCategory] while preserving unknown fields.
func (c *TemplateCategory) UnmarshalJSON(data []byte) error {
	type alias TemplateCategory
	return unmarshalWithUnknown(data, (*alias)(c), &c.ExtraFields)
}

// MarshalJSON encodes c while preserving any unknown JSON fields.
func (c TemplateCategory) MarshalJSON() ([]byte, error) {
	type alias TemplateCategory
	return marshalWithUnknown(alias(c), c.ExtraFields)
}

// TemplateCategoriesResponse is returned by [TemplatesService.Categories].
type TemplateCategoriesResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Categories lists available template categories.
	Categories []TemplateCategory `json:"categories"`
}

// UnmarshalJSON decodes [TemplateCategoriesResponse] while preserving unknown fields.
func (r *TemplateCategoriesResponse) UnmarshalJSON(data []byte) error {
	type alias TemplateCategoriesResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r TemplateCategoriesResponse) MarshalJSON() ([]byte, error) {
	type alias TemplateCategoriesResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// TemplateListOptions configures [TemplatesService.List].
type TemplateListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// TemplateType filters by "setup", "project", or "all".
	TemplateType string
	// TemplateSource filters by "todoist", "user", "workspace", or "all".
	TemplateSource string
	// Locale sets the language locale.
	Locale string
	// Query filters templates by search text.
	Query string
	// CategoryID filters templates by category ID.
	CategoryID string
	// IDs filters templates by comma-separated IDs.
	IDs []string
}

// TemplateCategoriesOptions configures [TemplatesService.Categories].
type TemplateCategoriesOptions struct {
	// TemplateType filters by "setup", "project", or "all".
	TemplateType string
	// Locale sets the language locale.
	Locale string
}

// TemplateFileOptions configures [TemplatesService.ExportFile] and
// [TemplatesService.ExportURL].
type TemplateFileOptions struct {
	// ProjectID is the project ID to export (required).
	ProjectID string
	// UseRelativeDates exports relative due dates when true.
	UseRelativeDates *bool
	// DownloadOptions controls streaming limits for [TemplatesService.ExportFile].
	DownloadOptions
}

// FileURLResponse is returned by [TemplatesService.ExportURL].
type FileURLResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// FileName is the exported template file name.
	FileName string `json:"file_name"`
	// FileURL is the downloadable URL of the exported template.
	FileURL string `json:"file_url"`
}

// UnmarshalJSON decodes a [FileURLResponse] while preserving unknown fields.
func (r *FileURLResponse) UnmarshalJSON(data []byte) error {
	type alias FileURLResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r FileURLResponse) MarshalJSON() ([]byte, error) {
	type alias FileURLResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// TemplateGenerateDescriptionRequest is the request body for
// [TemplatesService.GenerateDescription].
type TemplateGenerateDescriptionRequest struct {
	// ProjectID is the source project ID, if generating from a project.
	ProjectID string `json:"project_id,omitempty"`
	// TemplateID is the source template ID, if generating from a template.
	TemplateID string `json:"template_id,omitempty"`
	// Locale is the target language locale.
	Locale string `json:"locale,omitempty"`
}

// GenerateDescriptionResponse is returned by
// [TemplatesService.GenerateDescription].
type GenerateDescriptionResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Description is the generated template description.
	Description string `json:"description"`
}

// UnmarshalJSON decodes a [GenerateDescriptionResponse] while preserving unknown fields.
func (r *GenerateDescriptionResponse) UnmarshalJSON(data []byte) error {
	type alias GenerateDescriptionResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r GenerateDescriptionResponse) MarshalJSON() ([]byte, error) {
	type alias GenerateDescriptionResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// TemplateImportIntoProjectRequest is the request body for
// [TemplatesService.ImportIntoProjectFromTemplateID].
type TemplateImportIntoProjectRequest struct {
	// ProjectID is the target project ID (required).
	ProjectID string `json:"project_id"`
	// TemplateID is the source template ID (required).
	TemplateID string `json:"template_id"`
	// Locale is the optional language locale.
	Locale string `json:"locale,omitempty"`
}

// TemplateImportIntoProjectFileParams configures
// [TemplatesService.ImportIntoProjectFromFile].
type TemplateImportIntoProjectFileParams struct {
	// ProjectID is the target project ID (required).
	ProjectID string
	// File is the template CSV file stream (required).
	File FileUpload
}

// ContentCalendarSettings configures calendar settings inside [TemplateContent].
type ContentCalendarSettings struct {
	// Color is "PRIORITY", "LABEL", or "PROJECT".
	Color string `json:"color,omitempty"`
	// Layout is "WEEK" or "MONTH".
	Layout string `json:"layout,omitempty"`
	// VisibleDayCount is 1, 3, or 7.
	VisibleDayCount *int `json:"visible_day_count,omitempty"`
}

// ContentProjectViewOptionsDefaults holds default calendar settings for a
// template project.
type ContentProjectViewOptionsDefaults struct {
	// CalendarSettings holds the default calendar settings.
	CalendarSettings ContentCalendarSettings `json:"calendar_settings"`
}

// ContentDeadline describes a deadline inside [ContentItem] (covers both
// ContentDeadlineObject and ContentRawDeadline).
type ContentDeadline struct {
	// Date is the deadline date ("YYYY-MM-DD") for structured deadlines.
	Date string `json:"date,omitempty"`
	// String is the natural language deadline for raw deadlines.
	String string `json:"string,omitempty"`
	// Lang is the two-letter language code.
	Lang string `json:"lang,omitempty"`
}

// ContentDue describes a due date inside [ContentItem] (covers both
// ContentDueObject and ContentRawDue).
type ContentDue struct {
	// Date is the due date or date-time string for structured due dates.
	Date string `json:"date,omitempty"`
	// String is the natural language due string.
	String string `json:"string,omitempty"`
	// Lang is the two-letter language code.
	Lang string `json:"lang,omitempty"`
	// Time is the optional time string for raw due dates.
	Time string `json:"time,omitempty"`
	// Timezone is the IANA timezone name.
	Timezone string `json:"timezone,omitempty"`
	// DateType is "floating_date", "floating_datetime", or "fixed_datetime".
	DateType string `json:"date_type,omitempty"`
	// IsRecurring reports whether the due date recurs.
	IsRecurring bool `json:"is_recurring,omitempty"`
}

// ContentFileAttachment describes a file attachment inside template notes.
type ContentFileAttachment struct {
	// FileName is the attached file name.
	FileName string `json:"file_name"`
	// FileSize is the file size in bytes.
	FileSize *int64 `json:"file_size,omitempty"`
	// FileType is the MIME type.
	FileType string `json:"file_type,omitempty"`
	// FileURL is the attachment URL.
	FileURL string `json:"file_url,omitempty"`
	// Image is the preview image URL.
	Image string `json:"image,omitempty"`
	// UploadState is the upload status string.
	UploadState string `json:"upload_state,omitempty"`
}

// ContentItem describes a task inside [TemplateContent].
type ContentItem struct {
	// ID is the local template task identifier.
	ID string `json:"id"`
	// Content is the task title.
	Content string `json:"content,omitempty"`
	// Description is the task description.
	Description string `json:"description,omitempty"`
	// Priority is the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
	Priority Priority `json:"priority,omitempty"`
	// Labels lists label names attached to the task.
	Labels []string `json:"labels,omitempty"`
	// ParentID references a parent [ContentItem.ID].
	ParentID string `json:"parent_id,omitempty"`
	// SectionID references a [ContentSection.ID].
	SectionID string `json:"section_id,omitempty"`
	// AssignedByUID is the assigning user ID.
	AssignedByUID string `json:"assigned_by_uid,omitempty"`
	// ResponsibleUID is the assigned collaborator user ID.
	ResponsibleUID string `json:"responsible_uid,omitempty"`
	// Due holds the due date specification.
	Due *ContentDue `json:"due,omitempty"`
	// Deadline holds the deadline specification.
	Deadline *ContentDeadline `json:"deadline,omitempty"`
	// Duration holds the estimated task duration.
	Duration *Duration `json:"duration,omitempty"`
}

// ContentNote describes a task comment inside [TemplateContent].
type ContentNote struct {
	// ItemID references a [ContentItem.ID].
	ItemID string `json:"item_id"`
	// Content is the comment text.
	Content string `json:"content,omitempty"`
	// FileAttachment holds optional attachment metadata.
	FileAttachment *ContentFileAttachment `json:"file_attachment,omitempty"`
	// PostedAt is the creation timestamp.
	PostedAt string `json:"posted_at,omitempty"`
	// PostedUID is the author user ID.
	PostedUID string `json:"posted_uid,omitempty"`
}

// ContentProjectNote describes a project-level comment inside [TemplateContent].
type ContentProjectNote struct {
	// Content is the comment text.
	Content string `json:"content,omitempty"`
	// FileAttachment holds optional attachment metadata.
	FileAttachment *ContentFileAttachment `json:"file_attachment,omitempty"`
	// PostedAt is the creation timestamp.
	PostedAt string `json:"posted_at,omitempty"`
	// PostedUID is the author user ID.
	PostedUID string `json:"posted_uid,omitempty"`
}

// ContentProject describes project metadata inside [TemplateContent].
type ContentProject struct {
	// Description is the project description.
	Description string `json:"description,omitempty"`
	// Icon is the optional project icon name.
	Icon string `json:"icon,omitempty"`
	// ViewStyle is "list", "board", "calendar", or "table".
	ViewStyle ProjectViewStyle `json:"view_style,omitempty"`
}

// ContentSection describes a section inside [TemplateContent].
type ContentSection struct {
	// ID is the local template section identifier.
	ID string `json:"id"`
	// Name is the section name.
	Name string `json:"name"`
	// Description is the optional section description.
	Description string `json:"description,omitempty"`
}

// TemplateContent holds the structured content of a user-defined template.
type TemplateContent struct {
	// Projects holds project settings.
	Projects []ContentProject `json:"projects,omitempty"`
	// Sections holds template sections.
	Sections []ContentSection `json:"sections,omitempty"`
	// Items holds template tasks.
	Items []ContentItem `json:"items,omitempty"`
	// Notes holds task comments.
	Notes []ContentNote `json:"notes,omitempty"`
	// ProjectNotes holds project-level comments.
	ProjectNotes []ContentProjectNote `json:"project_notes,omitempty"`
	// ProjectViewOptionsDefaults holds default calendar view options.
	ProjectViewOptionsDefaults []ContentProjectViewOptionsDefaults `json:"project_view_options_defaults,omitempty"`
}

// UserTemplateCreate is the request body for
// [TemplatesService.CreateUserTemplate].
type UserTemplateCreate struct {
	// Name is the template name (required).
	Name string `json:"name"`
	// Description is the template description (required).
	Description string `json:"description"`
	// Color is the template color name or numeric ID (required).
	Color FlexString `json:"color"`
	// ProjectID is the source project ID (required).
	ProjectID string `json:"project_id"`
	// TemplateType is "project" (defaults to "project" when empty).
	TemplateType string `json:"template_type"`
	// ForWorkspace shares the template with the workspace when true.
	ForWorkspace *bool `json:"for_workspace,omitempty"`
	// Content holds optional explicit template content.
	Content *TemplateContent `json:"content,omitempty"`
}

// UserTemplateImportRequest is the JSON request body for
// [TemplatesService.ImportUserTemplate].
type UserTemplateImportRequest struct {
	// Name is the template name (required).
	Name string `json:"name"`
	// Description is the template description.
	Description string `json:"description,omitempty"`
	// Color is the template color name or numeric ID.
	Color FlexString `json:"color,omitempty"`
	// TemplateType is "project" (defaults to "project" when empty).
	TemplateType string `json:"template_type,omitempty"`
	// UploadedFileName references a previously uploaded template file name.
	UploadedFileName string `json:"uploaded_file_name,omitempty"`
	// Content holds optional explicit template content.
	Content *TemplateContent `json:"content,omitempty"`
}

// UserTemplateImportFileParams configures
// [TemplatesService.ImportUserTemplateFile] (multipart/form-data).
type UserTemplateImportFileParams struct {
	// Name is the template name (required).
	Name string
	// Description is the template description (required).
	Description string
	// Color is the template color name or numeric ID (required).
	Color FlexString
	// TemplateType is "project" (defaults to "project" when empty).
	TemplateType string
	// UploadedFileName is an optional uploaded file reference.
	UploadedFileName string
	// File is the CSV template file stream (required).
	File FileUpload
}

// UserTemplateUpdate is the request body for
// [TemplatesService.UpdateUserTemplate].
type UserTemplateUpdate struct {
	// Name updates the template name.
	Name Optional[string] `json:"name,omitzero"`
	// Description updates the template description.
	Description Optional[string] `json:"description,omitzero"`
	// Color updates the template color.
	Color Optional[FlexString] `json:"color,omitzero"`
	// ProjectID updates the source project ID.
	ProjectID Optional[string] `json:"project_id,omitzero"`
	// WorkspaceID updates the workspace ID.
	WorkspaceID Optional[string] `json:"workspace_id,omitzero"`
	// SharedWithWorkspaceMembers updates workspace sharing.
	SharedWithWorkspaceMembers Optional[bool] `json:"shared_with_workspace_members,omitzero"`
	// Content updates the structured template content.
	Content Optional[TemplateContent] `json:"content,omitzero"`
}

// PropertyAttributes describes visibility and width of a table view column.
type PropertyAttributes struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// IsHidden hides the column when true.
	IsHidden *bool `json:"is_hidden,omitempty"`
	// Width is the column width in pixels.
	Width *int `json:"width,omitempty"`
}

// UnmarshalJSON decodes [PropertyAttributes] while preserving unknown fields.
func (p *PropertyAttributes) UnmarshalJSON(data []byte) error {
	type alias PropertyAttributes
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p PropertyAttributes) MarshalJSON() ([]byte, error) {
	type alias PropertyAttributes
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// PropertySettings configures column order and attributes for table views.
type PropertySettings struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Order lists column names in display order.
	Order []string `json:"order,omitempty"`
	// Properties maps column names to their attributes.
	Properties map[string]PropertyAttributes `json:"properties,omitempty"`
}

// UnmarshalJSON decodes [PropertySettings] while preserving unknown fields.
func (p *PropertySettings) UnmarshalJSON(data []byte) error {
	type alias PropertySettings
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p PropertySettings) MarshalJSON() ([]byte, error) {
	type alias PropertySettings
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// UserViewOptions represents saved view preferences in setup templates and
// Sync responses (UserViewOptionsSyncView).
type UserViewOptions struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the view options identifier.
	ID string `json:"id"`
	// ObjectID is the associated project, label, or filter ID, if any.
	ObjectID string `json:"object_id,omitempty"`
	// ViewType is the view target ("PROJECT", "TODAY", "UPCOMING", etc.).
	ViewType string `json:"view_type"`
	// ViewMode is "LIST", "BOARD", "CALENDAR", or "TABLE".
	ViewMode string `json:"view_mode"`
	// FilteredBy is the active filter expression, if any.
	FilteredBy string `json:"filtered_by,omitempty"`
	// GroupedBy is the active grouping key, if any.
	GroupedBy string `json:"grouped_by,omitempty"`
	// SortedBy is the active sort key, if any.
	SortedBy string `json:"sorted_by,omitempty"`
	// SortOrder is "ASC" or "DESC".
	SortOrder string `json:"sort_order"`
	// ShowCompletedTasks reports whether completed tasks are displayed.
	ShowCompletedTasks bool `json:"show_completed_tasks"`
	// IsDeleted is false for active view options.
	IsDeleted bool `json:"is_deleted,omitempty"`
	// CalendarSettings holds optional calendar settings.
	CalendarSettings *CalendarSettings `json:"calendar_settings,omitempty"`
	// PropertySettings holds optional table column settings.
	PropertySettings *PropertySettings `json:"property_settings,omitempty"`
}

// UnmarshalJSON decodes [UserViewOptions] while preserving unknown fields.
func (v *UserViewOptions) UnmarshalJSON(data []byte) error {
	type alias UserViewOptions
	return unmarshalWithUnknown(data, (*alias)(v), &v.ExtraFields)
}

// MarshalJSON encodes v while preserving any unknown JSON fields.
func (v UserViewOptions) MarshalJSON() ([]byte, error) {
	type alias UserViewOptions
	return marshalWithUnknown(alias(v), v.ExtraFields)
}

// TemplateProjectViewOptionsDefaultsSnapshot wraps default calendar settings in
// template preview responses.
type TemplateProjectViewOptionsDefaultsSnapshot struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// CalendarSettings holds the template's default calendar settings.
	CalendarSettings CalendarSettings `json:"calendar_settings"`
}

// UnmarshalJSON decodes [TemplateProjectViewOptionsDefaultsSnapshot] while preserving unknown fields.
func (s *TemplateProjectViewOptionsDefaultsSnapshot) UnmarshalJSON(data []byte) error {
	type alias TemplateProjectViewOptionsDefaultsSnapshot
	return unmarshalWithUnknown(data, (*alias)(s), &s.ExtraFields)
}

// MarshalJSON encodes s while preserving any unknown JSON fields.
func (s TemplateProjectViewOptionsDefaultsSnapshot) MarshalJSON() ([]byte, error) {
	type alias TemplateProjectViewOptionsDefaultsSnapshot
	return marshalWithUnknown(alias(s), s.ExtraFields)
}

// TemplatePreviewResponse holds previewed objects returned by template preview
// endpoints (covering ProjectTemplatePreviewResponse,
// SetupTemplatePreviewResponse, and PreviewFromFileResponse).
type TemplatePreviewResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// TemplateType is "project" or "setup".
	TemplateType string `json:"template_type"`
	// WorkspaceID is the target workspace ID, if applicable.
	WorkspaceID string `json:"workspace_id,omitempty"`
	// UploadedFileName is the stored file reference returned by PreviewUserTemplate.
	UploadedFileName string `json:"uploaded_file_name,omitempty"`
	// Projects lists previewed projects.
	Projects []Project `json:"projects"`
	// Folders lists previewed workspace folders (setup templates).
	Folders []Folder `json:"folders,omitempty"`
	// Sections lists previewed sections.
	Sections []Section `json:"sections"`
	// Items lists previewed tasks.
	Items []Task `json:"items"`
	// Notes lists previewed task comments.
	Notes []Comment `json:"notes"`
	// ProjectNotes lists previewed project comments.
	ProjectNotes []Comment `json:"project_notes"`
	// Reminders lists previewed reminders.
	Reminders []Reminder `json:"reminders"`
	// Labels lists previewed labels (setup templates).
	Labels []Label `json:"labels,omitempty"`
	// Filters lists previewed filters (setup templates).
	Filters []Filter `json:"filters,omitempty"`
	// ViewOptions lists previewed view options (setup templates).
	ViewOptions []UserViewOptions `json:"view_options,omitempty"`
	// ProjectViewOptionsDefaults lists default calendar settings for project templates.
	ProjectViewOptionsDefaults []TemplateProjectViewOptionsDefaultsSnapshot `json:"project_view_options_defaults,omitempty"`
}

// UnmarshalJSON decodes a [TemplatePreviewResponse] while preserving unknown fields.
func (r *TemplatePreviewResponse) UnmarshalJSON(data []byte) error {
	type alias TemplatePreviewResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r TemplatePreviewResponse) MarshalJSON() ([]byte, error) {
	type alias TemplatePreviewResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// TemplateProjectRef identifies a project created by [TemplatesService.Use]
// (ProjectResponse).
type TemplateProjectRef struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the created project ID.
	ProjectID string `json:"project_id"`
}

// UnmarshalJSON decodes a [TemplateProjectRef] while preserving unknown fields.
func (p *TemplateProjectRef) UnmarshalJSON(data []byte) error {
	type alias TemplateProjectRef
	return unmarshalWithUnknown(data, (*alias)(p), &p.ExtraFields)
}

// MarshalJSON encodes p while preserving any unknown JSON fields.
func (p TemplateProjectRef) MarshalJSON() ([]byte, error) {
	type alias TemplateProjectRef
	return marshalWithUnknown(alias(p), p.ExtraFields)
}

// TemplateUseRequest is the request body for [TemplatesService.Use].
type TemplateUseRequest struct {
	// Locale is the optional language locale.
	Locale string `json:"locale,omitempty"`
	// WorkspaceID optionally creates the project inside a workspace.
	WorkspaceID string `json:"workspace_id,omitempty"`
	// FolderID optionally places the project inside a workspace folder.
	FolderID string `json:"folder_id,omitempty"`
}

// TemplateUseResponse is returned by [TemplatesService.Use]
// (CreateFromTemplateIdResponse).
type TemplateUseResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Status is "ok".
	Status string `json:"status"`
	// TemplateType is "project" or "setup".
	TemplateType string `json:"template_type"`
	// ProjectIDs lists references to created projects.
	ProjectIDs []TemplateProjectRef `json:"project_ids"`
	// LabelIDs lists IDs of created labels.
	LabelIDs []string `json:"label_ids"`
	// FilterIDs lists IDs of created filters.
	FilterIDs []string `json:"filter_ids"`
	// Projects lists created projects.
	Projects []Project `json:"projects"`
	// Sections lists created sections.
	Sections []Section `json:"sections"`
	// Items lists created tasks.
	Items []Task `json:"items"`
	// Notes lists created task comments.
	Notes []Comment `json:"notes"`
	// ProjectNotes lists created project comments.
	ProjectNotes []Comment `json:"project_notes"`
	// Reminders lists created reminders.
	Reminders []Reminder `json:"reminders"`
	// Labels lists created labels.
	Labels []Label `json:"labels"`
	// Filters lists created filters.
	Filters []Filter `json:"filters"`
	// ViewOptions lists created view options.
	ViewOptions []UserViewOptions `json:"view_options"`
}

// UnmarshalJSON decodes a [TemplateUseResponse] while preserving unknown fields.
func (r *TemplateUseResponse) UnmarshalJSON(data []byte) error {
	type alias TemplateUseResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r TemplateUseResponse) MarshalJSON() ([]byte, error) {
	type alias TemplateUseResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// TemplatePreviewOptions configures [TemplatesService.PreviewByID].
type TemplatePreviewOptions struct {
	// Locale sets the language locale.
	Locale string
	// ForWorkspace previews the template in workspace context when true.
	ForWorkspace *bool
	// ResolveDates resolves relative due dates when true.
	ResolveDates *bool
}

// TemplateGetOptions configures [TemplatesService.Get].
type TemplateGetOptions struct {
	// Locale sets the language locale.
	Locale string
}

// List returns a page of templates (GET /api/v1/templates).
func (s *TemplatesService) List(ctx context.Context, opts TemplateListOptions) (Page[Template], *Response, error) {
	q := url.Values{}
	opts.applyQuery(q)
	setIfNonEmpty(q, "template_type", opts.TemplateType)
	setIfNonEmpty(q, "template_source", opts.TemplateSource)
	setIfNonEmpty(q, "locale", opts.Locale)
	setIfNonEmpty(q, "query", opts.Query)
	setIfNonEmpty(q, "category_id", opts.CategoryID)
	if len(opts.IDs) > 0 {
		q.Set("ids", strings.Join(opts.IDs, ","))
	}
	var page Page[Template]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "templates"},
		query:        q,
	}, &page)
	return page, resp, err
}

// Categories returns available template gallery categories
// (GET /api/v1/templates/categories).
func (s *TemplatesService) Categories(ctx context.Context, opts TemplateCategoriesOptions) (TemplateCategoriesResponse, *Response, error) {
	q := url.Values{}
	setIfNonEmpty(q, "template_type", opts.TemplateType)
	setIfNonEmpty(q, "locale", opts.Locale)
	var out TemplateCategoriesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "templates", "categories"},
		query:        q,
	}, &out)
	return out, resp, err
}

// CreateProjectFromFile creates a new project from a template CSV file via
// multipart/form-data (POST /api/v1/templates/create_project_from_file). Never
// retries automatically.
func (s *TemplatesService) CreateProjectFromFile(ctx context.Context, params ProjectImportCSVParams) (ProjectImportResult, *Response, error) {
	if strings.TrimSpace(params.Name) == "" {
		return ProjectImportResult{}, nil, errors.New("todoist: project name is required")
	}
	fields := map[string]string{"name": params.Name}
	order := []string{"name"}
	if params.WorkspaceID != "" {
		fields["workspace_id"] = params.WorkspaceID
		order = append(order, "workspace_id")
	}
	var out ProjectImportResult
	resp, err := s.client.doMultipartUpload(ctx, multipartUploadOptions{
		pathSegments: []string{"api", "v1", "templates", "create_project_from_file"},
		fileField:    "file",
		file:         params.File,
		fields:       fields,
		fieldOrder:   order,
	}, &out)
	return out, resp, err
}

// ExportFile streams a project's exported CSV template file
// (GET /api/v1/templates/file). Callers must close the returned
// [*DownloadStream].
func (s *TemplatesService) ExportFile(ctx context.Context, opts TemplateFileOptions) (*DownloadStream, *Response, error) {
	if strings.TrimSpace(opts.ProjectID) == "" {
		return nil, nil, errors.New("todoist: project_id is required")
	}
	q := url.Values{"project_id": []string{opts.ProjectID}}
	setBoolPtr(q, "use_relative_dates", opts.UseRelativeDates)
	return s.client.doStreamDownload(
		ctx,
		[]string{"api", "v1", "templates", "file"},
		q,
		"text/plain",
		opts.DownloadOptions,
	)
}

// ExportURL returns a downloadable URL for a project's exported template
// (GET /api/v1/templates/url).
func (s *TemplatesService) ExportURL(ctx context.Context, opts TemplateFileOptions) (FileURLResponse, *Response, error) {
	if strings.TrimSpace(opts.ProjectID) == "" {
		return FileURLResponse{}, nil, errors.New("todoist: project_id is required")
	}
	q := url.Values{"project_id": []string{opts.ProjectID}}
	setBoolPtr(q, "use_relative_dates", opts.UseRelativeDates)
	var out FileURLResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "templates", "url"},
		query:        q,
	}, &out)
	return out, resp, err
}

// GenerateDescription generates a description for a project or template
// (POST /api/v1/templates/generate_description). Never retries automatically.
func (s *TemplatesService) GenerateDescription(ctx context.Context, params TemplateGenerateDescriptionRequest) (GenerateDescriptionResponse, *Response, error) {
	var out GenerateDescriptionResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "templates", "generate_description"},
		body:         params,
	}, &out)
	return out, resp, err
}

// ImportIntoProjectFromFile imports a template CSV file into an existing
// project via multipart/form-data
// (POST /api/v1/templates/import_into_project_from_file). Never retries
// automatically.
func (s *TemplatesService) ImportIntoProjectFromFile(ctx context.Context, params TemplateImportIntoProjectFileParams) (ProjectImportResult, *Response, error) {
	if strings.TrimSpace(params.ProjectID) == "" {
		return ProjectImportResult{}, nil, errors.New("todoist: project_id is required")
	}
	var out ProjectImportResult
	resp, err := s.client.doMultipartUpload(ctx, multipartUploadOptions{
		pathSegments: []string{"api", "v1", "templates", "import_into_project_from_file"},
		fileField:    "file",
		file:         params.File,
		fields:       map[string]string{"project_id": params.ProjectID},
		fieldOrder:   []string{"project_id"},
	}, &out)
	return out, resp, err
}

// ImportIntoProjectFromTemplateID imports a template by ID into an existing
// project (POST /api/v1/templates/import_into_project_from_template_id). Never
// retries automatically.
func (s *TemplatesService) ImportIntoProjectFromTemplateID(ctx context.Context, params TemplateImportIntoProjectRequest) (ProjectImportResult, *Response, error) {
	if strings.TrimSpace(params.ProjectID) == "" || strings.TrimSpace(params.TemplateID) == "" {
		return ProjectImportResult{}, nil, errors.New("todoist: project_id and template_id are required")
	}
	var out ProjectImportResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "templates", "import_into_project_from_template_id"},
		body:         params,
	}, &out)
	return out, resp, err
}

// PreviewProject previews a project exported as a template
// (GET /api/v1/templates/preview).
func (s *TemplatesService) PreviewProject(ctx context.Context, projectID string, resolveDates *bool) (TemplatePreviewResponse, *Response, error) {
	if strings.TrimSpace(projectID) == "" {
		return TemplatePreviewResponse{}, nil, errors.New("todoist: project_id is required")
	}
	q := url.Values{"project_id": []string{projectID}}
	setBoolPtr(q, "resolve_dates", resolveDates)
	var out TemplatePreviewResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "templates", "preview"},
		query:        q,
	}, &out)
	return out, resp, err
}

// CreateUserTemplate creates a user template from an existing project
// (POST /api/v1/templates/user). Never retries automatically.
func (s *TemplatesService) CreateUserTemplate(ctx context.Context, params UserTemplateCreate) (Template, *Response, error) {
	if strings.TrimSpace(params.Name) == "" || strings.TrimSpace(params.ProjectID) == "" {
		return Template{}, nil, errors.New("todoist: template name and project_id are required")
	}
	if params.TemplateType == "" {
		params.TemplateType = "project"
	}
	var out Template
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "templates", "user"},
		body:         params,
	}, &out)
	return out, resp, err
}

// ImportUserTemplate imports a user template from JSON content
// (POST /api/v1/templates/user/import). Never retries automatically.
func (s *TemplatesService) ImportUserTemplate(ctx context.Context, params UserTemplateImportRequest) (Template, *Response, error) {
	if strings.TrimSpace(params.Name) == "" {
		return Template{}, nil, errors.New("todoist: template name is required")
	}
	if params.TemplateType == "" {
		params.TemplateType = "project"
	}
	q := url.Values{"name": []string{params.Name}, "template_type": []string{params.TemplateType}}
	setIfNonEmpty(q, "description", params.Description)
	setIfNonEmpty(q, "color", string(params.Color))
	setIfNonEmpty(q, "uploaded_file_name", params.UploadedFileName)
	var out Template
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "templates", "user", "import"},
		query:        q,
		body:         params,
	}, &out)
	return out, resp, err
}

// ImportUserTemplateFile imports a user template from a CSV file via
// multipart/form-data (POST /api/v1/templates/user/import). Never retries
// automatically.
func (s *TemplatesService) ImportUserTemplateFile(ctx context.Context, params UserTemplateImportFileParams) (Template, *Response, error) {
	if strings.TrimSpace(params.Name) == "" {
		return Template{}, nil, errors.New("todoist: template name is required")
	}
	tt := params.TemplateType
	if tt == "" {
		tt = "project"
	}
	fields := map[string]string{
		"name":          params.Name,
		"description":   params.Description,
		"color":         string(params.Color),
		"template_type": tt,
	}
	order := []string{"name", "description", "color", "template_type"}
	if params.UploadedFileName != "" {
		fields["uploaded_file_name"] = params.UploadedFileName
		order = append(order, "uploaded_file_name")
	}
	var out Template
	resp, err := s.client.doMultipartUpload(ctx, multipartUploadOptions{
		pathSegments: []string{"api", "v1", "templates", "user", "import"},
		fileField:    "file",
		file:         params.File,
		fields:       fields,
		fieldOrder:   order,
	}, &out)
	return out, resp, err
}

// PreviewUserTemplateFile previews a CSV template file via multipart/form-data
// (POST /api/v1/templates/user/preview). Never retries automatically.
func (s *TemplatesService) PreviewUserTemplateFile(ctx context.Context, file FileUpload, resolveDates *bool) (TemplatePreviewResponse, *Response, error) {
	q := url.Values{}
	setBoolPtr(q, "resolve_dates", resolveDates)
	fields := map[string]string{}
	var order []string
	if resolveDates != nil {
		fields["resolve_dates"] = strconv.FormatBool(*resolveDates)
		order = append(order, "resolve_dates")
	}
	var out TemplatePreviewResponse
	resp, err := s.client.doMultipartUpload(ctx, multipartUploadOptions{
		pathSegments: []string{"api", "v1", "templates", "user", "preview"},
		query:        q,
		fileField:    "file",
		file:         file,
		fields:       fields,
		fieldOrder:   order,
	}, &out)
	return out, resp, err
}

// UpdateUserTemplate updates a user-owned template
// (PUT /api/v1/templates/user/{template_id}). Never retries automatically.
func (s *TemplatesService) UpdateUserTemplate(ctx context.Context, templateID string, params UserTemplateUpdate) (Template, *Response, error) {
	if err := validatePathSegment(templateID); err != nil {
		return Template{}, nil, err
	}
	var out Template
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"api", "v1", "templates", "user", templateID},
		body:         params,
	}, &out)
	return out, resp, err
}

// DeleteUserTemplate permanently deletes a user-owned template
// (DELETE /api/v1/templates/user/{template_id}).
//
// Destructive operation: permanently deletes data and never retries
// automatically after failure.
func (s *TemplatesService) DeleteUserTemplate(ctx context.Context, templateID string) (*Response, error) {
	if err := validatePathSegment(templateID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "templates", "user", templateID},
	}, nil)
}

// Get retrieves a public or user template by ID
// (GET /api/v1/templates/{template_id}).
func (s *TemplatesService) Get(ctx context.Context, templateID string, opts ...TemplateGetOptions) (Template, *Response, error) {
	if err := validatePathSegment(templateID); err != nil {
		return Template{}, nil, err
	}
	var q url.Values
	if len(opts) > 0 && opts[0].Locale != "" {
		q = url.Values{"locale": []string{opts[0].Locale}}
	}
	var out Template
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "templates", templateID},
		query:        q,
	}, &out)
	return out, resp, err
}

// PreviewByID previews a template by ID
// (GET /api/v1/templates/{template_id}/preview).
func (s *TemplatesService) PreviewByID(ctx context.Context, templateID string, opts TemplatePreviewOptions) (TemplatePreviewResponse, *Response, error) {
	if err := validatePathSegment(templateID); err != nil {
		return TemplatePreviewResponse{}, nil, err
	}
	q := url.Values{}
	setIfNonEmpty(q, "locale", opts.Locale)
	setBoolPtr(q, "for_workspace", opts.ForWorkspace)
	setBoolPtr(q, "resolve_dates", opts.ResolveDates)
	var out TemplatePreviewResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "templates", templateID, "preview"},
		query:        q,
	}, &out)
	return out, resp, err
}

// Use creates projects and resources from a template ID
// (POST /api/v1/templates/{template_id}/use). Never retries automatically.
func (s *TemplatesService) Use(ctx context.Context, templateID string, params TemplateUseRequest) (TemplateUseResponse, *Response, error) {
	if err := validatePathSegment(templateID); err != nil {
		return TemplateUseResponse{}, nil, err
	}
	var out TemplateUseResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "templates", templateID, "use"},
		body:         params,
	}, &out)
	return out, resp, err
}
