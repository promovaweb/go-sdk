package clickup

// CustomFieldLocation represents geographic coordinates for a ClickUp Location
// Custom Field value.
type CustomFieldLocation struct {
	// Lat is the latitude coordinate.
	Lat float64 `json:"lat"`
	// Lng is the longitude coordinate.
	Lng float64 `json:"lng"`
}

// CustomFieldLocationValue represents the typed payload for reading or setting
// a ClickUp Location Custom Field value.
type CustomFieldLocationValue struct {
	// Location holds the latitude and longitude coordinates.
	Location CustomFieldLocation `json:"location"`
	// FormattedAddress is the human-readable street address.
	FormattedAddress string `json:"formatted_address"`
}

// AuthorizedUserResponse is the envelope returned by [AuthService.GetAuthorizedUser].
type AuthorizedUserResponse struct {
	// User is the authenticated ClickUp user.
	User User `json:"user,omitzero"`
}

// WorkspacesListResponse is the envelope returned by [WorkspacesService.List].
type WorkspacesListResponse struct {
	// Teams lists authorized Workspaces (called teams in ClickUp API v2).
	Teams []Workspace `json:"teams,omitempty"`
}

// WorkspaceResponse is the envelope returned by workspace user/guest mutations.
type WorkspaceResponse struct {
	// Team is the updated Workspace (called team in ClickUp API v2).
	Team Workspace `json:"team,omitzero"`
}

// SharedHierarchyResponse is the envelope returned by
// [WorkspacesService.SharedHierarchy].
type SharedHierarchyResponse struct {
	// Shared holds tasks, lists, and folders shared with the authenticated user.
	Shared GuestShared `json:"shared,omitzero"`
}

// CustomRolesResponse is the envelope returned by
// [WorkspacesService.CustomRoles].
type CustomRolesResponse struct {
	// CustomRoles lists custom Workspace roles.
	CustomRoles []CustomRole `json:"custom_roles,omitempty"`
}

// SpacesListResponse is the envelope returned by [SpacesService.List].
type SpacesListResponse struct {
	// Spaces lists Spaces in the Workspace.
	Spaces []Space `json:"spaces,omitempty"`
}

// SpaceWriteRequest is the request payload for [SpacesService.Create] and
// [SpacesService.Update].
type SpaceWriteRequest struct {
	// Name is the Space name.
	Name string `json:"name,omitempty"`
	// Color is the Space hex color (update).
	Color *string `json:"color,omitempty"`
	// Private reports whether the Space is private (update).
	Private *bool `json:"private,omitempty"`
	// AdminCanManage reports whether Workspace admins can manage this Space (update).
	AdminCanManage *bool `json:"admin_can_manage,omitempty"`
	// MultipleAssignees enables multiple assignees per task.
	MultipleAssignees *bool `json:"multiple_assignees,omitempty"`
	// Features configures Space feature toggles.
	Features *SpaceFeatures `json:"features,omitempty"`
}

// FoldersListResponse is the envelope returned by [FoldersService.List].
type FoldersListResponse struct {
	// Folders lists Folders in the Space.
	Folders []Folder `json:"folders,omitempty"`
}

// FolderResponse is the envelope returned by [FoldersService.CreateFromTemplate].
type FolderResponse struct {
	// ID is the created Folder identifier.
	ID StringID `json:"id,omitempty"`
	// Folder is the created ClickUp Folder.
	Folder Folder `json:"folder,omitzero"`
}

// ListsListResponse is the envelope returned by [ListsService.List] and
// [ListsService.ListFolderless].
type ListsListResponse struct {
	// Lists lists ClickUp Lists.
	Lists []List `json:"lists,omitempty"`
}

// ListResponse is the envelope returned by List template creation endpoints.
type ListResponse struct {
	// ID is the created List identifier.
	ID StringID `json:"id,omitempty"`
	// List is the created ClickUp List.
	List List `json:"list,omitzero"`
}

// MembersResponse is the envelope returned by [ListsService.Members] and
// [TasksService.Members].
type MembersResponse struct {
	// Members lists members with access to the List or Task.
	Members []Member `json:"members,omitempty"`
}

// MemberResponse is the envelope returned by [UsersService.Get] and
// [UsersService.Update].
type MemberResponse struct {
	// Member is the Workspace member record.
	Member Member `json:"member,omitzero"`
}

// GuestResponse is the envelope returned by Guest read and mutation endpoints.
type GuestResponse struct {
	// Guest is the ClickUp Guest record.
	Guest Guest `json:"guest,omitzero"`
}

// TasksListResponse is the paginated envelope returned by [TasksService.List],
// [TasksService.ListFiltered], and [ViewsService.Tasks].
type TasksListResponse struct {
	// Tasks lists the returned ClickUp tasks.
	Tasks []Task `json:"tasks,omitempty"`
	// LastPage reports whether this is the final page of results.
	LastPage bool `json:"last_page,omitempty"`
}

// TaskResponse is the envelope returned by [TasksService.AddLink] and
// [TasksService.DeleteLink].
type TaskResponse struct {
	// Task is the updated ClickUp task.
	Task Task `json:"task,omitzero"`
}

// TaskTimeEstimatesData holds per-user and per-group time estimates for a task.
type TaskTimeEstimatesData struct {
	// TotalTimeEstimate is the combined time estimate in milliseconds.
	TotalTimeEstimate FlexInt `json:"total_time_estimate,omitempty"`
	// AssigneeEstimates lists time estimates per assignee.
	AssigneeEstimates []TaskUserEstimate `json:"assignee_estimates,omitempty"`
	// GroupEstimates lists time estimates per user group.
	GroupEstimates []TaskUserEstimate `json:"group_estimates,omitempty"`
}

// TaskTimeEstimatesResponse is the envelope returned by
// [TasksService.TimeEstimatesByUser].
type TaskTimeEstimatesResponse struct {
	// Data holds the task time estimates breakdown.
	Data TaskTimeEstimatesData `json:"data,omitzero"`
}

// TaskTimeEstimatesUpdateData holds updated time estimates for a task.
type TaskTimeEstimatesUpdateData struct {
	// TotalTimeEstimate is the combined time estimate in milliseconds.
	TotalTimeEstimate FlexInt `json:"total_time_estimate,omitempty"`
	// AssigneeEstimates lists updated time estimates per assignee.
	AssigneeEstimates []TaskUserEstimate `json:"assignee_estimates,omitempty"`
	// UpdatedEstimates lists updated time estimates.
	UpdatedEstimates []TaskUserEstimate `json:"updated_estimates,omitempty"`
}

// TaskTimeEstimatesUpdateResponse is the envelope returned by
// [TasksService.ReplaceTimeEstimatesByUser] and
// [TasksService.UpdateTimeEstimatesByUser].
type TaskTimeEstimatesUpdateResponse struct {
	// Data holds the updated task time estimates.
	Data TaskTimeEstimatesUpdateData `json:"data,omitzero"`
}

// ChecklistResponse is the envelope returned by Checklist create/update
// endpoints.
type ChecklistResponse struct {
	// Checklist is the created or updated checklist.
	Checklist Checklist `json:"checklist,omitzero"`
}

// TagsListResponse is the envelope returned by [TagsService.ListSpaceTags].
type TagsListResponse struct {
	// Tags lists tags defined on the Space.
	Tags []Tag `json:"tags,omitempty"`
}

// TagResponse is the envelope returned by [TagsService.UpdateSpaceTag].
type TagResponse struct {
	// Tag is the updated Space tag.
	Tag Tag `json:"tag,omitzero"`
}

// CustomFieldsListResponse is the envelope returned by Custom Field listing
// endpoints at List, Folder, Space, and Workspace levels.
type CustomFieldsListResponse struct {
	// Fields lists accessible Custom Fields.
	Fields []CustomField `json:"fields,omitempty"`
}

// CommentsResponse is the envelope returned by comment and reply listing
// endpoints.
type CommentsResponse struct {
	// Comments lists comments or threaded replies.
	Comments []Comment `json:"comments,omitempty"`
}

// CreateCommentRequest is the typed request payload for
// [CommentsService.CreateReply].
type CreateCommentRequest struct {
	// CommentText is the plain-text content of the comment reply.
	CommentText *string `json:"comment_text,omitempty"`
	// CommentMarkdown is the Markdown content of the comment reply.
	CommentMarkdown *string `json:"comment_markdown,omitempty"`
	// Assignee is the optional user ID assigned to the comment.
	Assignee *int64 `json:"assignee,omitempty"`
	// GroupAssignee is the optional user group ID assigned to the comment.
	GroupAssignee *string `json:"group_assignee,omitempty"`
	// NotifyAll notifies all assignees and watchers when true.
	NotifyAll *bool `json:"notify_all,omitempty"`
}

// CreateCommentResponse is the envelope returned when creating a comment or
// threaded reply.
type CreateCommentResponse struct {
	// ID is the created comment identifier.
	ID StringID `json:"id,omitempty"`
	// HistID is the history event identifier associated with the comment.
	HistID StringID `json:"hist_id,omitempty"`
	// Date is the creation timestamp in milliseconds.
	Date EpochMillis `json:"date,omitempty"`
	// Version holds optional comment version metadata when returned by ClickUp.
	Version *CommentVersion `json:"version,omitempty"`
}

// CommentVersion holds version metadata optionally returned on comment creation.
type CommentVersion struct {
	// ObjectID is the versioned object identifier.
	ObjectID StringID `json:"object_id,omitempty"`
	// ObjectType is the versioned object type.
	ObjectType string `json:"object_type,omitempty"`
	// WorkspaceID is the Workspace identifier.
	WorkspaceID FlexInt `json:"workspace_id,omitempty"`
	// Operation is the version operation code.
	Operation string `json:"operation,omitempty"`
	// Data holds version context data.
	Data *CommentVersionData `json:"data,omitempty"`
	// MasterID is the master version identifier.
	MasterID FlexInt `json:"master_id,omitempty"`
	// Version is the numeric version timestamp.
	Version FlexInt `json:"version,omitempty"`
	// Deleted reports whether the version is deleted.
	Deleted bool `json:"deleted,omitempty"`
	// Traceparent is the distributed trace header.
	Traceparent string `json:"traceparent,omitempty"`
	// DateCreated is the creation timestamp.
	DateCreated FlexInt `json:"date_created,omitempty"`
	// DateUpdated is the update timestamp.
	DateUpdated FlexInt `json:"date_updated,omitempty"`
	// EventPublishTime is the publish timestamp.
	EventPublishTime FlexInt `json:"event_publish_time,omitempty"`
}

// CommentVersionData holds context metadata inside [CommentVersion].
type CommentVersionData struct {
	// Context holds comment context metadata.
	Context *CommentVersionContext `json:"context,omitempty"`
	// Relationships lists related entity IDs.
	Relationships []StringID `json:"relationships,omitempty"`
	// Changes lists field changes.
	Changes []CommentVersionChange `json:"changes,omitempty"`
}

// CommentVersionContext holds context flags inside [CommentVersionData].
type CommentVersionContext struct {
	// RootParentType is the root parent hierarchy type code.
	RootParentType FlexInt `json:"root_parent_type,omitempty"`
	// IsChat reports whether the comment belongs to a chat view.
	IsChat bool `json:"is_chat,omitempty"`
	// AuditContext holds audit context metadata.
	AuditContext *CommentVersionAuditContext `json:"audit_context,omitempty"`
	// OriginatingService names the ClickUp service that created the comment.
	OriginatingService string `json:"originating_service,omitempty"`
}

// CommentVersionAuditContext holds audit timestamps inside [CommentVersionContext].
type CommentVersionAuditContext struct {
	// UserID is the numeric user ID.
	UserID FlexInt `json:"userid,omitempty"`
	// CurrentTime is the server timestamp.
	CurrentTime FlexInt `json:"current_time,omitempty"`
	// Route is the originating API route.
	Route string `json:"route,omitempty"`
}

// CommentVersionChange describes one field change inside [CommentVersionData].
type CommentVersionChange struct {
	// Field is the modified field name.
	Field string `json:"field,omitempty"`
	// Before is the prior value as string.
	Before string `json:"before,omitempty"`
	// After is the new value as string.
	After string `json:"after,omitempty"`
}

// AttachmentsListResponse is the cursor-paginated envelope returned by
// [AttachmentsService.List] (API v3).
type AttachmentsListResponse struct {
	// NextCursor is the opaque cursor for the next page, or empty when done.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data lists the returned [Attachment] records.
	Data []Attachment `json:"data,omitempty"`
}

// ViewsListResponse is the envelope returned by View listing endpoints.
type ViewsListResponse struct {
	// Views lists custom views at the requested hierarchy level.
	Views []View `json:"views,omitempty"`
	// RequiredViews lists default required views (such as list, board, box, gantt)
	// when returned on List/Folder/Space view endpoints.
	RequiredViews *RequiredViews `json:"required_views,omitempty"`
}

// RequiredViews holds built-in ClickUp view references returned alongside custom
// views.
type RequiredViews struct {
	// List is the built-in List view.
	List *View `json:"list,omitempty"`
	// Board is the built-in Board view.
	Board *View `json:"board,omitempty"`
	// Box is the built-in Box view.
	Box *View `json:"box,omitempty"`
	// Gantt is the built-in Gantt view.
	Gantt *View `json:"gantt,omitempty"`
}

// ViewResponse is the envelope returned by View get, create, and update
// endpoints.
type ViewResponse struct {
	// View is the ClickUp View.
	View View `json:"view,omitzero"`
}

// ViewWriteRequest is the request payload for creating or updating a ClickUp
// [View].
type ViewWriteRequest struct {
	// Name is the View name.
	Name string `json:"name,omitempty"`
	// Type is the View type (for example, "list", "board", "calendar", "gantt").
	Type string `json:"type,omitempty"`
	// Parent identifies the container owning the View (required on update).
	Parent *ViewParent `json:"parent,omitempty"`
	// Grouping configures task grouping.
	Grouping *ViewGrouping `json:"grouping,omitempty"`
	// Divide configures swimlanes.
	Divide *ViewDivide `json:"divide,omitempty"`
	// Sorting configures sort rules.
	Sorting *ViewSorting `json:"sorting,omitempty"`
	// Filters configures task filters.
	Filters *ViewFilters `json:"filters,omitempty"`
	// Columns configures visible columns.
	Columns *ViewColumns `json:"columns,omitempty"`
	// TeamSidebar configures the team sidebar.
	TeamSidebar *ViewTeamSidebar `json:"team_sidebar,omitempty"`
	// Settings holds view display settings.
	Settings *ViewSettings `json:"settings,omitempty"`
}

// GoalsListResponse is the envelope returned by [GoalsService.List].
type GoalsListResponse struct {
	// Goals lists Goals in the Workspace.
	Goals []Goal `json:"goals,omitempty"`
	// Folders lists Goal Folders in the Workspace.
	Folders []GoalFolder `json:"folders,omitempty"`
}

// GoalResponse is the envelope returned by Goal get, create, and update
// endpoints.
type GoalResponse struct {
	// Goal is the ClickUp Goal.
	Goal Goal `json:"goal,omitzero"`
}

// KeyResultResponse is the envelope returned by Key Result create and update
// endpoints.
type KeyResultResponse struct {
	// KeyResult is the ClickUp Key Result.
	KeyResult KeyResult `json:"key_result,omitzero"`
}

// TimeEntriesResponse is the envelope returned by [TimeTrackingService.List].
type TimeEntriesResponse struct {
	// Data lists Time Entries matching the query.
	Data []TimeEntry `json:"data,omitempty"`
}

// TimeEntryResponse is the envelope returned by single-entry Time Tracking
// endpoints (Get, Create, Update, Delete, Running, Start, Stop).
type TimeEntryResponse struct {
	// Data is the Time Entry record.
	Data TimeEntry `json:"data,omitzero"`
}

// TimeEntryHistoryResponse is the envelope returned by
// [TimeTrackingService.History].
type TimeEntryHistoryResponse struct {
	// Data lists change history records for the Time Entry.
	Data []TimeEntryHistoryItem `json:"data,omitempty"`
}

// TimeEntryTagsResponse is the envelope returned by
// [TimeTrackingService.ListTags].
type TimeEntryTagsResponse struct {
	// Data lists tags used on Time Entries in the Workspace.
	Data []Tag `json:"data,omitempty"`
}

// LegacyTaskTimeResponse is the envelope returned by
// [TimeTrackingService.ListLegacyTaskTime].
type LegacyTaskTimeResponse struct {
	// Data lists legacy tracked time entries grouped by user.
	Data []LegacyTaskTimeEntry `json:"data,omitempty"`
}

// UserGroupsListResponse is the envelope returned by [GroupsService.List].
type UserGroupsListResponse struct {
	// Groups lists User Groups in the Workspace.
	Groups []UserGroup `json:"groups,omitempty"`
}

// WebhooksListResponse is the envelope returned by [WebhooksService.List].
type WebhooksListResponse struct {
	// Webhooks lists webhooks registered in the Workspace.
	Webhooks []Webhook `json:"webhooks,omitempty"`
}

// WebhookResponse is the envelope returned by [WebhooksService.Create] and
// [WebhooksService.Update].
type WebhookResponse struct {
	// ID is the created or updated webhook identifier.
	ID StringID `json:"id,omitempty"`
	// Webhook is the full webhook subscription (including Secret wrapped in [Secret]).
	Webhook Webhook `json:"webhook,omitzero"`
}

// DocsSearchResponse is the cursor-paginated envelope returned by
// [DocsService.Search].
type DocsSearchResponse struct {
	// Docs lists matching ClickUp v3 Docs.
	Docs []Doc `json:"docs,omitempty"`
	// NextCursor is the opaque cursor for the next page, or empty when done.
	NextCursor string `json:"next_cursor,omitempty"`
}
