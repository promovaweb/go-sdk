package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ChatService provides operations for ClickUp Chat endpoints.
type ChatService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// ChatListChannelsResponseDataItemParent represents a ClickUp API Chat object.
type ChatListChannelsResponseDataItemParent struct {
	// ID is the id field.
	ID StringID `json:"id,omitempty"`
	// Type is the type field.
	Type float64 `json:"type,omitempty"`
}

// ChatListChannelsResponseDataItemDefaultView represents a ClickUp API Chat object.
type ChatListChannelsResponseDataItemDefaultView struct {
	// Type is the type field.
	Type float64 `json:"type,omitempty"`
	// ViewID is the view_id field.
	ViewID StringID `json:"view_id,omitempty"`
	// Standard is the standard field.
	Standard bool `json:"standard,omitempty"`
	// IsCanonical: Whether this is the canonical Channel for the parent location.
	IsCanonical bool `json:"is_canonical,omitempty"`
}

// ChatListChannelsResponseDataItemCountsVersionVectorVectorItem represents a ClickUp API Chat object.
type ChatListChannelsResponseDataItemCountsVersionVectorVectorItem struct {
	// MasterID is the master_id field.
	MasterID float64 `json:"master_id,omitempty"`
	// Version is the version field.
	Version float64 `json:"version,omitempty"`
	// Deleted is the deleted field.
	Deleted bool `json:"deleted,omitempty"`
}

// ChatListChannelsResponseDataItemCountsVersionVector represents a ClickUp API Chat object.
type ChatListChannelsResponseDataItemCountsVersionVector struct {
	// ObjectID is the object_id field.
	ObjectID StringID `json:"object_id,omitempty"`
	// ObjectType is the object_type field.
	ObjectType string `json:"object_type,omitempty"`
	// Vector is the vector field.
	Vector []ChatListChannelsResponseDataItemCountsVersionVectorVectorItem `json:"vector,omitempty"`
	// WorkspaceID is the workspace_id field.
	WorkspaceID float64 `json:"workspace_id,omitempty"`
}

// ChatListChannelsResponseDataItemCounts represents a ClickUp API Chat object.
type ChatListChannelsResponseDataItemCounts struct {
	// ParentID is the parent_id field.
	ParentID StringID `json:"parent_id,omitempty"`
	// ParentType is the parent_type field.
	ParentType string `json:"parent_type,omitempty"`
	// RootParentID is the root_parent_id field.
	RootParentID StringID `json:"root_parent_id,omitempty"`
	// RootParentType is the root_parent_type field.
	RootParentType string `json:"root_parent_type,omitempty"`
	// Date: When the user last read comments to this object, set in the past to mark comments as unread. Should be a timestamp in...
	Date float64 `json:"date,omitempty"`
	// VersionVector is the _version_vector field.
	VersionVector ChatListChannelsResponseDataItemCountsVersionVector `json:"_version_vector,omitzero"`
	// Version: The version of the object when the last read at object was last updated.
	Version float64 `json:"version,omitempty"`
	// HasUnread: Whether the user has unread comments on this object. (Optional).
	HasUnread bool `json:"has_unread,omitempty"`
	// NumUnread: How many unread comments there are on this object. (Optional).
	NumUnread float64 `json:"num_unread,omitempty"`
	// LatestCommentAt: The date of the latest comment on this object. (Optional).
	LatestCommentAt float64 `json:"latest_comment_at,omitempty"`
	// BadgeCount: The badge count for this object. (Optional).
	BadgeCount float64 `json:"badge_count,omitempty"`
	// ThreadCount: The number of unread threads on this object. (Optional).
	ThreadCount float64 `json:"thread_count,omitempty"`
	// MentionCount: The number of mentions on this object. (Optional).
	MentionCount float64 `json:"mention_count,omitempty"`
	// LastUpdatedAt: The date of the last update to this object. (Optional).
	LastUpdatedAt float64 `json:"last_updated_at,omitempty"`
}

// ChatListChannelsResponseDataItemLinks represents a ClickUp API Chat object.
type ChatListChannelsResponseDataItemLinks struct {
	// Members: The link to the members of the Channel.
	Members string `json:"members,omitempty"`
	// Followers: The link to the followers of the Channel.
	Followers string `json:"followers,omitempty"`
}

// ChatListChannelsResponseDataItem represents a ClickUp API Chat object.
type ChatListChannelsResponseDataItem struct {
	// ID is the id field.
	ID StringID `json:"id,omitempty"`
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// Description: The full Description of the Channel.
	Description string `json:"description,omitempty"`
	// Topic is the topic field.
	Topic string `json:"topic,omitempty"`
	// Type: The type of the room.
	Type string `json:"type,omitempty"`
	// Visibility: The visibility of the room.
	Visibility string `json:"visibility,omitempty"`
	// Parent: Parent information.
	Parent ChatListChannelsResponseDataItemParent `json:"parent,omitzero"`
	// Creator: ID of the user who created this room.
	Creator string `json:"creator,omitempty"`
	// CreatedAt: Timestamp of when this room was created.
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt: Timestamp of the last update in this room - Deprecated in favor of latest_comment_at.
	UpdatedAt string `json:"updated_at,omitempty"`
	// WorkspaceID: Workspace ID of the chat room.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// Archived is the archived field.
	Archived bool `json:"archived,omitempty"`
	// LatestCommentAt: Timestamp of the last comment in this room. Optional in the case of a new room with no comments yet.
	LatestCommentAt string `json:"latest_comment_at,omitempty"`
	// RoomUpdatedAt: Timestamp of the last room metadata update (e.g. follower changes). Clients should use MAX(latest_comment_at, room_up...
	RoomUpdatedAt string `json:"room_updated_at,omitempty"`
	// IsCanonicalChannel: Whether this is the canonical Channel for the parent location.
	IsCanonicalChannel bool `json:"is_canonical_channel,omitempty"`
	// IsHidden: Whether the user has hidden this Channel from their sidebar. Only Direct Messages and group Direct Messages can be hi...
	IsHidden bool `json:"is_hidden,omitempty"`
	// DefaultView: Data about the default view that the room should open in.
	DefaultView ChatListChannelsResponseDataItemDefaultView `json:"default_view,omitzero"`
	// ChannelType: Type of channel (chat, project, etc.) aka subcategory_type.
	ChannelType float64 `json:"channel_type,omitempty"`
	// Counts: Counts relevant to the user requesting the chat room.
	Counts ChatListChannelsResponseDataItemCounts `json:"counts,omitzero"`
	// ChatRoomCategory: The category of the chat room, e.g. a welcome channel, (in the future, maybe) a ClickBot channel, etc.
	ChatRoomCategory string `json:"chat_room_category,omitempty"`
	// CanvasID: The id of the canvas owned by the chat room, if any.
	CanvasID StringID `json:"canvas_id,omitempty"`
	// Links: The links to elements of the Channel.
	Links ChatListChannelsResponseDataItemLinks `json:"links,omitzero"`
}

// ChatListChannelsResponse represents a ClickUp API Chat object.
type ChatListChannelsResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatListChannelsResponseDataItem `json:"data,omitempty"`
}

// ChatCreateChannelRequest represents a ClickUp API Chat object.
type ChatCreateChannelRequest struct {
	// Description: The description for the Chat being created.
	Description *string `json:"description,omitempty"`
	// Name: The name for the Chat being created.
	Name string `json:"name,omitempty"`
	// Topic: The topic of the Chat being created.
	Topic *string `json:"topic,omitempty"`
	// UserIDs: Optionally specify unique user IDs, up to 100.
	UserIDs []string `json:"user_ids,omitempty"`
	// Visibility: The visibility of the Chat being created. If not specified, the Chat is PUBLIC.
	Visibility *string `json:"visibility,omitempty"`
}

// ChatCreateChannelResponse represents a ClickUp API Chat object.
type ChatCreateChannelResponse struct {
	// Data is the data field.
	Data ChatListChannelsResponseDataItem `json:"data,omitzero"`
}

// ChatCreateLocationChannelRequest represents a ClickUp API Chat object.
type ChatCreateLocationChannelRequest struct {
	// Description: The description for the Chat being created.
	Description *string `json:"description,omitempty"`
	// Topic: The topic of the Chat being created.
	Topic *string `json:"topic,omitempty"`
	// UserIDs: Optionally specify unique user IDs, up to 100.
	UserIDs []string `json:"user_ids,omitempty"`
	// Visibility: The visibility of the Chat being created. If not specified, the Chat is PUBLIC.
	Visibility *string `json:"visibility,omitempty"`
	// Location: The location of the chat: Space, Folder, or list.
	Location DocsCreateRequestParent `json:"location,omitzero"`
}

// ChatCreateDirectMessageChannelRequest represents a ClickUp API Chat object.
type ChatCreateDirectMessageChannelRequest struct {
	// UserIDs: The unique user IDs of participants in the direct message Chat, up to 15. A Self DM is created when no user IDs are p...
	UserIDs []string `json:"user_ids,omitempty"`
}

// ChatUpdateChannelRequest represents a ClickUp API Chat object.
type ChatUpdateChannelRequest struct {
	// ContentFormat: The format of content field values (Default: text/md).
	ContentFormat *string `json:"content_format,omitempty"`
	// Description: The updated description of the Chat.
	Description *string `json:"description,omitempty"`
	// Location: The updated location of the chat: Space, Folder, or list.
	Location DocsCreateRequestParent `json:"location,omitzero"`
	// Name: The updated name of the Chat.
	Name *string `json:"name,omitempty"`
	// Topic: The updated topic of the Chat.
	Topic *string `json:"topic,omitempty"`
	// Visibility: The updated visibility of the Chat.
	Visibility *string `json:"visibility,omitempty"`
}

// ChatListChannelFollowersResponseDataItem represents a ClickUp API Chat object.
type ChatListChannelFollowersResponseDataItem struct {
	// Email: Email of the user.
	Email string `json:"email,omitempty"`
	// ID: ID of the user.
	ID StringID `json:"id,omitempty"`
	// Initials: Initials of the user.
	Initials string `json:"initials,omitempty"`
	// Name: Name of the user.
	Name string `json:"name,omitempty"`
	// Username: Userame of the user.
	Username string `json:"username,omitempty"`
}

// ChatListChannelFollowersResponse represents a ClickUp API Chat object.
type ChatListChannelFollowersResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatListChannelFollowersResponseDataItem `json:"data,omitempty"`
}

// ChatListMessagesResponseDataItemPostDataSubtype represents a ClickUp API Chat object.
type ChatListMessagesResponseDataItemPostDataSubtype struct {
	// ID: The subtype ID of the chat post.
	ID StringID `json:"id,omitempty"`
	// Name: The subtype name of the chat post.
	Name string `json:"name,omitempty"`
}

// ChatListMessagesResponseDataItemPostData represents a ClickUp API Chat object.
type ChatListMessagesResponseDataItemPostData struct {
	// Subtype: The subtype of the chat post.
	Subtype ChatListMessagesResponseDataItemPostDataSubtype `json:"subtype,omitzero"`
	// Title: The title of the chat post.
	Title string `json:"title,omitempty"`
}

// ChatListMessagesResponseDataItemLinks represents a ClickUp API Chat object.
type ChatListMessagesResponseDataItemLinks struct {
	// Reactions: The link to the reactions of this message.
	Reactions string `json:"reactions,omitempty"`
	// Replies: The link to the replies of this message.
	Replies string `json:"replies,omitempty"`
	// TaggedUsers: The link to the tagged users of this message.
	TaggedUsers string `json:"tagged_users,omitempty"`
}

// ChatListMessagesResponseDataItem represents a ClickUp API Chat object.
type ChatListMessagesResponseDataItem struct {
	// Assignee: The possible assignee of the message.
	Assignee string `json:"assignee,omitempty"`
	// AssignedBy: The user who assigned the message.
	AssignedBy string `json:"assigned_by,omitempty"`
	// Content: The full content of the message.
	Content string `json:"content,omitempty"`
	// Date: The date & time the message was created (Unix epoch milliseconds timestamp).
	Date float64 `json:"date,omitempty"`
	// DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
	DateAssigned float64 `json:"date_assigned,omitempty"`
	// DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
	DateResolved float64 `json:"date_resolved,omitempty"`
	// DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
	DateUpdated float64 `json:"date_updated,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee string `json:"group_assignee,omitempty"`
	// ID: The ID of the message.
	ID StringID `json:"id,omitempty"`
	// ParentChannel: The ID of the chat this message belongs to.
	ParentChannel string `json:"parent_channel,omitempty"`
	// ParentMessage: The ID of the message this message is a reply to.
	ParentMessage string `json:"parent_message,omitempty"`
	// PostData: The data of the post message.
	PostData ChatListMessagesResponseDataItemPostData `json:"post_data,omitzero"`
	// Resolved: Whether the message is resolved.
	Resolved bool `json:"resolved,omitempty"`
	// ResolvedBy: The user who resolved the message.
	ResolvedBy string `json:"resolved_by,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// UserID: The ID of the user who created the message.
	UserID StringID `json:"user_id,omitempty"`
	// Links: The links to elements of the message.
	Links ChatListMessagesResponseDataItemLinks `json:"links,omitzero"`
	// RepliesCount: The number of replies to the message.
	RepliesCount float64 `json:"replies_count,omitempty"`
}

// ChatListMessagesResponse represents a ClickUp API Chat object.
type ChatListMessagesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatListMessagesResponseDataItem `json:"data,omitempty"`
}

// ChatCreateMessageRequestReaction represents a ClickUp API Chat object.
type ChatCreateMessageRequestReaction struct {
	// Date: The date & time the reaction was created (Unix epoch milliseconds timestamp).
	Date float64 `json:"date,omitempty"`
	// Reaction: The reaction to the message.
	Reaction string `json:"reaction,omitempty"`
	// UserID: The ID of the user who created the reaction.
	UserID StringID `json:"user_id,omitempty"`
}

// ChatCreateMessageRequestPostData represents a ClickUp API Chat object.
type ChatCreateMessageRequestPostData struct {
	// Subtype: The subtype of the chat post.
	Subtype TimeTrackingTrackLegacyTaskTimeResponse `json:"subtype,omitzero"`
	// Title: The title of the chat post.
	Title *string `json:"title,omitempty"`
}

// ChatCreateMessageRequest represents a ClickUp API Chat object.
type ChatCreateMessageRequest struct {
	// Assignee: The possible assignee of the message.
	Assignee *string `json:"assignee,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee *string `json:"group_assignee,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction *float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID *StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType *float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// Content: The full content of the message to be created. In `text/md`, `[title](#attachment#<attachment_id>)` adds a file and `...
	Content string `json:"content,omitempty"`
	// Reactions: The reactions to the message that exist at creation time.
	Reactions []ChatCreateMessageRequestReaction `json:"reactions,omitempty"`
	// Followers: The ids of the followers of the message.
	Followers []string `json:"followers,omitempty"`
	// ContentFormat: The format of content field values (Default: text/md).
	ContentFormat *string `json:"content_format,omitempty"`
	// PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
	PostData ChatCreateMessageRequestPostData `json:"post_data,omitzero"`
}

// ChatCreateMessageResponsePostData represents a ClickUp API Chat object.
type ChatCreateMessageResponsePostData struct {
	// Subtype: The subtype of the chat post.
	Subtype TimeTrackingTrackLegacyTaskTimeResponse `json:"subtype,omitzero"`
	// Title: The title of the chat post.
	Title string `json:"title,omitempty"`
}

// ChatCreateMessageResponse represents a ClickUp API Chat object.
type ChatCreateMessageResponse struct {
	// PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
	PostData ChatCreateMessageResponsePostData `json:"post_data,omitzero"`
	// Assignee: The possible assignee of the message.
	Assignee string `json:"assignee,omitempty"`
	// AssignedBy: The user who assigned the message.
	AssignedBy string `json:"assigned_by,omitempty"`
	// Content: The full content of the message.
	Content string `json:"content,omitempty"`
	// Date: The date & time the message was created (Unix epoch milliseconds timestamp).
	Date float64 `json:"date,omitempty"`
	// DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
	DateAssigned float64 `json:"date_assigned,omitempty"`
	// DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
	DateResolved float64 `json:"date_resolved,omitempty"`
	// DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
	DateUpdated float64 `json:"date_updated,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee string `json:"group_assignee,omitempty"`
	// ID: The ID of the message.
	ID StringID `json:"id,omitempty"`
	// ParentChannel: The ID of the chat this message belongs to.
	ParentChannel string `json:"parent_channel,omitempty"`
	// ParentMessage: The ID of the message this message is a reply to.
	ParentMessage string `json:"parent_message,omitempty"`
	// Resolved: Whether the message is resolved.
	Resolved bool `json:"resolved,omitempty"`
	// ResolvedBy: The user who resolved the message.
	ResolvedBy string `json:"resolved_by,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// UserID: The ID of the user who created the message.
	UserID StringID `json:"user_id,omitempty"`
	// Links: The links to elements of the message.
	Links ChatListMessagesResponseDataItemLinks `json:"links,omitzero"`
	// RepliesCount: The number of replies to the message.
	RepliesCount float64 `json:"replies_count,omitempty"`
}

// ChatGetMessageResponse represents a ClickUp API Chat object.
type ChatGetMessageResponse struct {
	// Data is the data field.
	Data ChatListMessagesResponseDataItem `json:"data,omitzero"`
}

// ChatUpdateMessageRequest represents a ClickUp API Chat object.
type ChatUpdateMessageRequest struct {
	// Assignee: The possible assignee of the message.
	Assignee *string `json:"assignee,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee *string `json:"group_assignee,omitempty"`
	// Content: The full content of the message to be created. In `text/md`, `[title](#attachment#<attachment_id>)` adds a file and `...
	Content *string `json:"content,omitempty"`
	// ContentFormat: The format of content field values (Default: text/md).
	ContentFormat *string `json:"content_format,omitempty"`
	// PostData: The data of the post message.
	PostData ChatCreateMessageRequestPostData `json:"post_data,omitzero"`
	// Resolved: Whether the message is resolved.
	Resolved *bool `json:"resolved,omitempty"`
}

// ChatUpdateMessageResponse represents a ClickUp API Chat object.
type ChatUpdateMessageResponse struct {
	// PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
	PostData ChatCreateMessageResponsePostData `json:"post_data,omitzero"`
	// Assignee: The possible assignee of the message.
	Assignee string `json:"assignee,omitempty"`
	// AssignedBy: The user who assigned the message.
	AssignedBy string `json:"assigned_by,omitempty"`
	// Content: The full content of the message.
	Content string `json:"content,omitempty"`
	// Date: The date & time the message was created (Unix epoch milliseconds timestamp).
	Date float64 `json:"date,omitempty"`
	// DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
	DateAssigned float64 `json:"date_assigned,omitempty"`
	// DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
	DateResolved float64 `json:"date_resolved,omitempty"`
	// DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
	DateUpdated float64 `json:"date_updated,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee string `json:"group_assignee,omitempty"`
	// ID: The ID of the message.
	ID StringID `json:"id,omitempty"`
	// ParentChannel: The ID of the chat this message belongs to.
	ParentChannel string `json:"parent_channel,omitempty"`
	// ParentMessage: The ID of the message this message is a reply to.
	ParentMessage string `json:"parent_message,omitempty"`
	// Resolved: Whether the message is resolved.
	Resolved bool `json:"resolved,omitempty"`
	// ResolvedBy: The user who resolved the message.
	ResolvedBy string `json:"resolved_by,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// UserID: The ID of the user who created the message.
	UserID StringID `json:"user_id,omitempty"`
	// RepliesCount: The number of replies to the message.
	RepliesCount float64 `json:"replies_count,omitempty"`
	// Links: The links to elements of the message.
	Links ChatListMessagesResponseDataItemLinks `json:"links,omitzero"`
}

// ChatListMessageReactionsResponse represents a ClickUp API Chat object.
type ChatListMessageReactionsResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatCreateMessageRequestReaction `json:"data,omitempty"`
}

// ChatCreateReactionRequest represents a ClickUp API Chat object.
type ChatCreateReactionRequest struct {
	// Reaction: The name of the emoji to use for the reaction.
	Reaction string `json:"reaction,omitempty"`
}

// ChatListMessageRepliesResponseDataItemLinks represents a ClickUp API Chat object.
type ChatListMessageRepliesResponseDataItemLinks struct {
	// Reactions: The link to the reactions of this message.
	Reactions string `json:"reactions,omitempty"`
	// TaggedUsers: The link to the tagged users of this message.
	TaggedUsers string `json:"tagged_users,omitempty"`
}

// ChatListMessageRepliesResponseDataItem represents a ClickUp API Chat object.
type ChatListMessageRepliesResponseDataItem struct {
	// Assignee: The possible assignee of the message.
	Assignee string `json:"assignee,omitempty"`
	// AssignedBy: The user who assigned the message.
	AssignedBy string `json:"assigned_by,omitempty"`
	// Content: The full content of the message.
	Content string `json:"content,omitempty"`
	// Date: The date & time the message was created (Unix epoch milliseconds timestamp).
	Date float64 `json:"date,omitempty"`
	// DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
	DateAssigned float64 `json:"date_assigned,omitempty"`
	// DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
	DateResolved float64 `json:"date_resolved,omitempty"`
	// DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
	DateUpdated float64 `json:"date_updated,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee string `json:"group_assignee,omitempty"`
	// ID: The ID of the message.
	ID StringID `json:"id,omitempty"`
	// ParentChannel: The ID of the chat this message belongs to.
	ParentChannel string `json:"parent_channel,omitempty"`
	// ParentMessage: The ID of the message this message is a reply to.
	ParentMessage string `json:"parent_message,omitempty"`
	// PostData: The data of the post message.
	PostData ChatListMessagesResponseDataItemPostData `json:"post_data,omitzero"`
	// Resolved: Whether the message is resolved.
	Resolved bool `json:"resolved,omitempty"`
	// ResolvedBy: The user who resolved the message.
	ResolvedBy string `json:"resolved_by,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// UserID: The ID of the user who created the message.
	UserID StringID `json:"user_id,omitempty"`
	// Links: The links to elements of the message.
	Links ChatListMessageRepliesResponseDataItemLinks `json:"links,omitzero"`
}

// ChatListMessageRepliesResponse represents a ClickUp API Chat object.
type ChatListMessageRepliesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatListMessageRepliesResponseDataItem `json:"data,omitempty"`
}

// ChatCreateReplyMessageRequest represents a ClickUp API Chat object.
type ChatCreateReplyMessageRequest struct {
	// Assignee: The possible assignee of the message.
	Assignee *string `json:"assignee,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee *string `json:"group_assignee,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction *float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID *StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType *float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// Content: The full content of the message to be created. In `text/md`, `[title](#attachment#<attachment_id>)` adds a file and `...
	Content string `json:"content,omitempty"`
	// Reactions: The reactions to the message that exist at creation time.
	Reactions []ChatCreateMessageRequestReaction `json:"reactions,omitempty"`
	// Followers: The ids of the followers of the message.
	Followers []string `json:"followers,omitempty"`
	// ContentFormat: The format of content field values (Default: text/md).
	ContentFormat *string `json:"content_format,omitempty"`
	// PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
	PostData ChatCreateMessageRequestPostData `json:"post_data,omitzero"`
	// SendReplyToChannel: Whether the reply is also shown in the Channel, like "Also send to Channel" in the app. Defaults to `false`, which ke...
	SendReplyToChannel *bool `json:"send_reply_to_channel,omitempty"`
}

// ChatCreateReplyMessageResponse represents a ClickUp API Chat object.
type ChatCreateReplyMessageResponse struct {
	// PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
	PostData ChatCreateMessageResponsePostData `json:"post_data,omitzero"`
	// Assignee: The possible assignee of the message.
	Assignee string `json:"assignee,omitempty"`
	// AssignedBy: The user who assigned the message.
	AssignedBy string `json:"assigned_by,omitempty"`
	// Content: The full content of the message.
	Content string `json:"content,omitempty"`
	// Date: The date & time the message was created (Unix epoch milliseconds timestamp).
	Date float64 `json:"date,omitempty"`
	// DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
	DateAssigned float64 `json:"date_assigned,omitempty"`
	// DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
	DateResolved float64 `json:"date_resolved,omitempty"`
	// DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
	DateUpdated float64 `json:"date_updated,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee string `json:"group_assignee,omitempty"`
	// ID: The ID of the message.
	ID StringID `json:"id,omitempty"`
	// ParentChannel: The ID of the chat this message belongs to.
	ParentChannel string `json:"parent_channel,omitempty"`
	// ParentMessage: The ID of the message this message is a reply to.
	ParentMessage string `json:"parent_message,omitempty"`
	// Resolved: Whether the message is resolved.
	Resolved bool `json:"resolved,omitempty"`
	// ResolvedBy: The user who resolved the message.
	ResolvedBy string `json:"resolved_by,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// UserID: The ID of the user who created the message.
	UserID StringID `json:"user_id,omitempty"`
	// Links: The links to elements of the message.
	Links ChatListMessageRepliesResponseDataItemLinks `json:"links,omitzero"`
}

// ChatListChannelScheduledMessagesResponseDataItem represents a ClickUp API Chat object.
type ChatListChannelScheduledMessagesResponseDataItem struct {
	// ID: The ID of the scheduled message.
	ID StringID `json:"id,omitempty"`
	// ParentChannel: The ID of the Channel the message will be sent to.
	ParentChannel string `json:"parent_channel,omitempty"`
	// Content: The full content of the message that will be sent.
	Content string `json:"content,omitempty"`
	// Type: The type of message that will be sent.
	Type string `json:"type,omitempty"`
	// ScheduledAt: The date & time the message will be sent (Unix epoch milliseconds timestamp).
	ScheduledAt float64 `json:"scheduled_at,omitempty"`
	// Status: The delivery status of the scheduled message. `scheduled` messages are waiting to be sent. `failed` messages could no...
	Status string `json:"status,omitempty"`
}

// ChatListChannelScheduledMessagesResponse represents a ClickUp API Chat object.
type ChatListChannelScheduledMessagesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatListChannelScheduledMessagesResponseDataItem `json:"data,omitempty"`
}

// ChatCreateScheduledMessageRequest represents a ClickUp API Chat object.
type ChatCreateScheduledMessageRequest struct {
	// Assignee: The possible assignee of the message.
	Assignee *string `json:"assignee,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee *string `json:"group_assignee,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction *float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID *StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType *float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// Content: The full content of the message to be created. In `text/md`, `[title](#attachment#<attachment_id>)` adds a file and `...
	Content string `json:"content,omitempty"`
	// Followers: The ids of the followers of the message.
	Followers []string `json:"followers,omitempty"`
	// ContentFormat: The format of content field values (Default: text/md).
	ContentFormat *string `json:"content_format,omitempty"`
	// PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
	PostData ChatCreateMessageRequestPostData `json:"post_data,omitzero"`
	// ScheduledAt: The date & time to send the message (Unix epoch milliseconds timestamp). It must be at least 1 minute and at most 30 ...
	ScheduledAt EpochMillis `json:"scheduled_at,omitempty"`
}

// ChatCreateScheduledMessageResponse represents a ClickUp API Chat object.
type ChatCreateScheduledMessageResponse struct {
	// Data is the data field.
	Data ChatListChannelScheduledMessagesResponseDataItem `json:"data,omitzero"`
}

// ChatUpdateScheduledMessageRequest represents a ClickUp API Chat object.
type ChatUpdateScheduledMessageRequest struct {
	// Content: The new content of the message.
	Content *string `json:"content,omitempty"`
	// ContentFormat: The format of content field values (Default: text/md).
	ContentFormat *string `json:"content_format,omitempty"`
	// ScheduledAt: The new date & time to send the message (Unix epoch milliseconds timestamp). It must be at least 1 minute and at most...
	ScheduledAt *EpochMillis `json:"scheduled_at,omitempty"`
}

// ChatListCommentSubtypesResponse represents a ClickUp API Chat object.
type ChatListCommentSubtypesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatListMessagesResponseDataItemPostDataSubtype `json:"data,omitempty"`
}

// ChatListChannelsOptions holds optional query parameters for [ChatService.ListChannels].
type ChatListChannelsOptions struct {
	// DescriptionFormat sets the description_format query parameter.
	DescriptionFormat string
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// IsFollower sets the is_follower query parameter.
	IsFollower *bool
	// IncludeClosed sets the include_closed query parameter.
	IncludeClosed *bool
	// WithMessageSince sets the with_message_since query parameter.
	WithMessageSince *float64
	// ChannelTypes sets the channel_types query parameter values.
	ChannelTypes []string
}

// toQuery encodes o into URL query values.
func (o *ChatListChannelsOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.DescriptionFormat != "" {
		q.Set("description_format", o.DescriptionFormat)
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.IsFollower != nil {
		q.Set("is_follower", strconv.FormatBool(*o.IsFollower))
	}
	if o.IncludeClosed != nil {
		q.Set("include_closed", strconv.FormatBool(*o.IncludeClosed))
	}
	if o.WithMessageSince != nil {
		q.Set("with_message_since", strconv.FormatFloat(*o.WithMessageSince, 'f', -1, 64))
	}
	for _, v := range o.ChannelTypes {
		q.Add("channel_types", v)
	}
	return q
}

// ListChannels calls GET /api/v3/workspaces/{workspace_id}/chat/channels (Retrieve Channels).
func (s *ChatService) ListChannels(ctx context.Context, workspaceID string, opts *ChatListChannelsOptions) (ChatListChannelsResponse, *Response, error) {
	q := opts.toQuery()
	var out ChatListChannelsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CreateChannel calls POST /api/v3/workspaces/{workspace_id}/chat/channels (Create a Channel).
func (s *ChatService) CreateChannel(ctx context.Context, workspaceID string, req ChatCreateChannelRequest) (ChatCreateChannelResponse, *Response, error) {
	var out ChatCreateChannelResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels"),
		body:         req,
	}, &out)
	return out, resp, err
}

// CreateLocationChannel calls POST /api/v3/workspaces/{workspace_id}/chat/channels/location (Create a Channel on a Space, Folder, or List).
func (s *ChatService) CreateLocationChannel(ctx context.Context, workspaceID string, req ChatCreateLocationChannelRequest) (ChatCreateChannelResponse, *Response, error) {
	var out ChatCreateChannelResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels", "location"),
		body:         req,
	}, &out)
	return out, resp, err
}

// CreateDirectMessageChannel calls POST /api/v3/workspaces/{workspace_id}/chat/channels/direct_message (Create a Direct Message).
func (s *ChatService) CreateDirectMessageChannel(ctx context.Context, workspaceID string, req ChatCreateDirectMessageChannelRequest) (ChatCreateChannelResponse, *Response, error) {
	var out ChatCreateChannelResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels", "direct_message"),
		body:         req,
	}, &out)
	return out, resp, err
}

// ChatGetChannelOptions holds optional query parameters for [ChatService.GetChannel].
type ChatGetChannelOptions struct {
	// DescriptionFormat sets the description_format query parameter.
	DescriptionFormat string
}

// toQuery encodes o into URL query values.
func (o *ChatGetChannelOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.DescriptionFormat != "" {
		q.Set("description_format", o.DescriptionFormat)
	}
	return q
}

// GetChannel calls GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id} (Retrieve a Channel).
func (s *ChatService) GetChannel(ctx context.Context, workspaceID string, channelID string, opts *ChatGetChannelOptions) (ChatCreateChannelResponse, *Response, error) {
	q := opts.toQuery()
	var out ChatCreateChannelResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels", channelID),
		query:        q,
	}, &out)
	return out, resp, err
}

// UpdateChannel calls PATCH /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id} (Update a Channel).
func (s *ChatService) UpdateChannel(ctx context.Context, workspaceID string, channelID string, req ChatUpdateChannelRequest) (ChatCreateChannelResponse, *Response, error) {
	var out ChatCreateChannelResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels", channelID),
		body:         req,
	}, &out)
	return out, resp, err
}

// DeleteChannel calls DELETE /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id} (Delete a Channel).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *ChatService) DeleteChannel(ctx context.Context, workspaceID string, channelID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels", channelID),
	}, nil)
}

// ChatListChannelFollowersOptions holds optional query parameters for [ChatService.ListChannelFollowers].
type ChatListChannelFollowersOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *ChatListChannelFollowersOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	return q
}

// ListChannelFollowers calls GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers (Retrieve Channel followers).
func (s *ChatService) ListChannelFollowers(ctx context.Context, workspaceID string, channelID string, opts *ChatListChannelFollowersOptions) (ChatListChannelFollowersResponse, *Response, error) {
	q := opts.toQuery()
	var out ChatListChannelFollowersResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels", channelID, "followers"),
		query:        q,
	}, &out)
	return out, resp, err
}

// ChatListChannelMembersOptions holds optional query parameters for [ChatService.ListChannelMembers].
type ChatListChannelMembersOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *ChatListChannelMembersOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	return q
}

// ListChannelMembers calls GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/members (Retrieve Channel members).
func (s *ChatService) ListChannelMembers(ctx context.Context, workspaceID string, channelID string, opts *ChatListChannelMembersOptions) (ChatListChannelFollowersResponse, *Response, error) {
	q := opts.toQuery()
	var out ChatListChannelFollowersResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels", channelID, "members"),
		query:        q,
	}, &out)
	return out, resp, err
}

// ChatListMessagesOptions holds optional query parameters for [ChatService.ListMessages].
type ChatListMessagesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}

// toQuery encodes o into URL query values.
func (o *ChatListMessagesOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.ContentFormat != "" {
		q.Set("content_format", o.ContentFormat)
	}
	return q
}

// ListMessages calls GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/messages (Retrieve Channel messages).
func (s *ChatService) ListMessages(ctx context.Context, workspaceID string, channelID string, opts *ChatListMessagesOptions) (ChatListMessagesResponse, *Response, error) {
	q := opts.toQuery()
	var out ChatListMessagesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels", channelID, "messages"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CreateMessage calls POST /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/messages (Send a message).
// Warning: sends a message or notification to people; never retried automatically.
func (s *ChatService) CreateMessage(ctx context.Context, workspaceID string, channelID string, req ChatCreateMessageRequest) (ChatCreateMessageResponse, *Response, error) {
	var out ChatCreateMessageResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels", channelID, "messages"),
		body:         req,
	}, &out)
	return out, resp, err
}

// ChatGetMessageOptions holds optional query parameters for [ChatService.GetMessage].
type ChatGetMessageOptions struct {
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}

// toQuery encodes o into URL query values.
func (o *ChatGetMessageOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.ContentFormat != "" {
		q.Set("content_format", o.ContentFormat)
	}
	return q
}

// GetMessage calls GET /api/v3/workspaces/{workspace_id}/chat/messages/{message_id} (Retrieve a message).
func (s *ChatService) GetMessage(ctx context.Context, workspaceID string, messageID string, opts *ChatGetMessageOptions) (ChatGetMessageResponse, *Response, error) {
	q := opts.toQuery()
	var out ChatGetMessageResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "messages", messageID),
		query:        q,
	}, &out)
	return out, resp, err
}

// UpdateMessage calls PATCH /api/v3/workspaces/{workspace_id}/chat/messages/{message_id} (Update a message).
func (s *ChatService) UpdateMessage(ctx context.Context, workspaceID string, messageID string, req ChatUpdateMessageRequest) (ChatUpdateMessageResponse, *Response, error) {
	var out ChatUpdateMessageResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "messages", messageID),
		body:         req,
	}, &out)
	return out, resp, err
}

// DeleteMessage calls DELETE /api/v3/workspaces/{workspace_id}/chat/messages/{message_id} (Delete a message).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *ChatService) DeleteMessage(ctx context.Context, workspaceID string, messageID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "messages", messageID),
	}, nil)
}

// ChatListMessageReactionsOptions holds optional query parameters for [ChatService.ListMessageReactions].
type ChatListMessageReactionsOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *ChatListMessageReactionsOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	return q
}

// ListMessageReactions calls GET /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions (Retrieve message reactions).
func (s *ChatService) ListMessageReactions(ctx context.Context, workspaceID string, messageID string, opts *ChatListMessageReactionsOptions) (ChatListMessageReactionsResponse, *Response, error) {
	q := opts.toQuery()
	var out ChatListMessageReactionsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "messages", messageID, "reactions"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CreateReaction calls POST /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions (Create a message reaction).
func (s *ChatService) CreateReaction(ctx context.Context, workspaceID string, messageID string, req ChatCreateReactionRequest) (ChatCreateMessageRequestReaction, *Response, error) {
	var out ChatCreateMessageRequestReaction
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "messages", messageID, "reactions"),
		body:         req,
	}, &out)
	return out, resp, err
}

// DeleteReaction calls DELETE /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions/{reaction} (Delete a message reaction).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *ChatService) DeleteReaction(ctx context.Context, workspaceID string, messageID string, reaction string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "messages", messageID, "reactions", reaction),
	}, nil)
}

// ChatListMessageRepliesOptions holds optional query parameters for [ChatService.ListMessageReplies].
type ChatListMessageRepliesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}

// toQuery encodes o into URL query values.
func (o *ChatListMessageRepliesOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.ContentFormat != "" {
		q.Set("content_format", o.ContentFormat)
	}
	return q
}

// ListMessageReplies calls GET /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/replies (Retrieve message replies).
func (s *ChatService) ListMessageReplies(ctx context.Context, workspaceID string, messageID string, opts *ChatListMessageRepliesOptions) (ChatListMessageRepliesResponse, *Response, error) {
	q := opts.toQuery()
	var out ChatListMessageRepliesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "messages", messageID, "replies"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CreateReplyMessage calls POST /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/replies (Create a reply message).
// Warning: sends a message or notification to people; never retried automatically.
func (s *ChatService) CreateReplyMessage(ctx context.Context, workspaceID string, messageID string, req ChatCreateReplyMessageRequest) (ChatCreateReplyMessageResponse, *Response, error) {
	var out ChatCreateReplyMessageResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "messages", messageID, "replies"),
		body:         req,
	}, &out)
	return out, resp, err
}

// ChatListMessageTaggedUsersOptions holds optional query parameters for [ChatService.ListMessageTaggedUsers].
type ChatListMessageTaggedUsersOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *ChatListMessageTaggedUsersOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	return q
}

// ListMessageTaggedUsers calls GET /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/tagged_users (Retrieve message tagged users).
func (s *ChatService) ListMessageTaggedUsers(ctx context.Context, workspaceID string, messageID string, opts *ChatListMessageTaggedUsersOptions) (ChatListChannelFollowersResponse, *Response, error) {
	q := opts.toQuery()
	var out ChatListChannelFollowersResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "messages", messageID, "tagged_users"),
		query:        q,
	}, &out)
	return out, resp, err
}

// FollowChannel calls POST /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers/{user_id} (Follow a Channel).
func (s *ChatService) FollowChannel(ctx context.Context, workspaceID string, channelID string, userID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels", channelID, "followers", userID),
	}, nil)
}

// UnfollowChannel calls DELETE /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers/{user_id} (Unfollow a Channel).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *ChatService) UnfollowChannel(ctx context.Context, workspaceID string, channelID string, userID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels", channelID, "followers", userID),
	}, nil)
}

// ChatListChannelScheduledMessagesOptions holds optional query parameters for [ChatService.ListChannelScheduledMessages].
type ChatListChannelScheduledMessagesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}

// toQuery encodes o into URL query values.
func (o *ChatListChannelScheduledMessagesOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.ContentFormat != "" {
		q.Set("content_format", o.ContentFormat)
	}
	return q
}

// ListChannelScheduledMessages calls GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/scheduled_messages (Retrieve Channel scheduled messages).
func (s *ChatService) ListChannelScheduledMessages(ctx context.Context, workspaceID string, channelID string, opts *ChatListChannelScheduledMessagesOptions) (ChatListChannelScheduledMessagesResponse, *Response, error) {
	q := opts.toQuery()
	var out ChatListChannelScheduledMessagesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels", channelID, "scheduled_messages"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CreateScheduledMessage calls POST /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/scheduled_messages (Schedule a message).
// Warning: sends a message or notification to people; never retried automatically.
func (s *ChatService) CreateScheduledMessage(ctx context.Context, workspaceID string, channelID string, req ChatCreateScheduledMessageRequest) (ChatCreateScheduledMessageResponse, *Response, error) {
	var out ChatCreateScheduledMessageResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "channels", channelID, "scheduled_messages"),
		body:         req,
	}, &out)
	return out, resp, err
}

// ChatListScheduledMessagesOptions holds optional query parameters for [ChatService.ListScheduledMessages].
type ChatListScheduledMessagesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}

// toQuery encodes o into URL query values.
func (o *ChatListScheduledMessagesOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.ContentFormat != "" {
		q.Set("content_format", o.ContentFormat)
	}
	return q
}

// ListScheduledMessages calls GET /api/v3/workspaces/{workspace_id}/chat/scheduled_messages (Retrieve scheduled messages).
func (s *ChatService) ListScheduledMessages(ctx context.Context, workspaceID string, opts *ChatListScheduledMessagesOptions) (ChatListChannelScheduledMessagesResponse, *Response, error) {
	q := opts.toQuery()
	var out ChatListChannelScheduledMessagesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "scheduled_messages"),
		query:        q,
	}, &out)
	return out, resp, err
}

// ChatGetScheduledMessageOptions holds optional query parameters for [ChatService.GetScheduledMessage].
type ChatGetScheduledMessageOptions struct {
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}

// toQuery encodes o into URL query values.
func (o *ChatGetScheduledMessageOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.ContentFormat != "" {
		q.Set("content_format", o.ContentFormat)
	}
	return q
}

// GetScheduledMessage calls GET /api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id} (Retrieve a scheduled message).
func (s *ChatService) GetScheduledMessage(ctx context.Context, workspaceID string, scheduledMessageID string, opts *ChatGetScheduledMessageOptions) (ChatCreateScheduledMessageResponse, *Response, error) {
	q := opts.toQuery()
	var out ChatCreateScheduledMessageResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "scheduled_messages", scheduledMessageID),
		query:        q,
	}, &out)
	return out, resp, err
}

// UpdateScheduledMessage calls PATCH /api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id} (Update a scheduled message).
func (s *ChatService) UpdateScheduledMessage(ctx context.Context, workspaceID string, scheduledMessageID string, req ChatUpdateScheduledMessageRequest) (ChatCreateScheduledMessageResponse, *Response, error) {
	var out ChatCreateScheduledMessageResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "scheduled_messages", scheduledMessageID),
		body:         req,
	}, &out)
	return out, resp, err
}

// DeleteScheduledMessage calls DELETE /api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id} (Delete a scheduled message).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *ChatService) DeleteScheduledMessage(ctx context.Context, workspaceID string, scheduledMessageID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v3Path("workspaces", workspaceID, "chat", "scheduled_messages", scheduledMessageID),
	}, nil)
}

// ChatListCommentSubtypesOptions holds optional query parameters for [ChatService.ListCommentSubtypes].
type ChatListCommentSubtypesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *ChatListCommentSubtypesOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	return q
}

// ListCommentSubtypes calls GET /api/v3/workspaces/{workspace_id}/comments/types/{comment_type}/subtypes (Retrieve post subtypes).
func (s *ChatService) ListCommentSubtypes(ctx context.Context, workspaceID string, commentType string, opts *ChatListCommentSubtypesOptions) (ChatListCommentSubtypesResponse, *Response, error) {
	q := opts.toQuery()
	var out ChatListCommentSubtypesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "comments", "types", commentType, "subtypes"),
		query:        q,
	}, &out)
	return out, resp, err
}
