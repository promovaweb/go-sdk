package notion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Notion toolkit.
const (
	// SlugAddMultiplePageContent is the Composio tool slug for Add multiple content blocks (bulk, user-friendly).
	SlugAddMultiplePageContent = "NOTION_ADD_MULTIPLE_PAGE_CONTENT"
	// SlugAddPageContent is the Composio tool slug for Add single content block to Notion page (Deprecated).
	SlugAddPageContent = "NOTION_ADD_PAGE_CONTENT"
	// SlugAppendBlockChildren is the Composio tool slug for Append raw Notion blocks (advanced API).
	SlugAppendBlockChildren = "NOTION_APPEND_BLOCK_CHILDREN"
	// SlugAppendCodeBlocks is the Composio tool slug for Append code blocks (code, quote, equation).
	SlugAppendCodeBlocks = "NOTION_APPEND_CODE_BLOCKS"
	// SlugAppendLayoutBlocks is the Composio tool slug for Append layout blocks (divider, TOC, columns).
	SlugAppendLayoutBlocks = "NOTION_APPEND_LAYOUT_BLOCKS"
	// SlugAppendMediaBlocks is the Composio tool slug for Append media blocks (image, video, audio, files).
	SlugAppendMediaBlocks = "NOTION_APPEND_MEDIA_BLOCKS"
	// SlugAppendTableBlocks is the Composio tool slug for Append table blocks.
	SlugAppendTableBlocks = "NOTION_APPEND_TABLE_BLOCKS"
	// SlugAppendTaskBlocks is the Composio tool slug for Append task blocks (to-do, toggle, callout).
	SlugAppendTaskBlocks = "NOTION_APPEND_TASK_BLOCKS"
	// SlugAppendTextBlocks is the Composio tool slug for Append text blocks (paragraphs, headings, lists).
	SlugAppendTextBlocks = "NOTION_APPEND_TEXT_BLOCKS"
	// SlugArchivePage is the Composio tool slug for Archive Notion Page.
	SlugArchivePage = "NOTION_ARCHIVE_NOTION_PAGE"
	// SlugCompleteFileUpload is the Composio tool slug for Complete file upload.
	SlugCompleteFileUpload = "NOTION_COMPLETE_FILE_UPLOAD"
	// SlugCreateComment is the Composio tool slug for Create comment.
	SlugCreateComment = "NOTION_CREATE_COMMENT"
	// SlugCreateDatabase is the Composio tool slug for Create Notion Database.
	SlugCreateDatabase = "NOTION_CREATE_DATABASE"
	// SlugCreateFileUpload is the Composio tool slug for Create Notion file upload.
	SlugCreateFileUpload = "NOTION_CREATE_FILE_UPLOAD"
	// SlugCreatePage is the Composio tool slug for Create Notion page.
	SlugCreatePage = "NOTION_CREATE_NOTION_PAGE"
	// SlugCreateView is the Composio tool slug for Create Notion view.
	SlugCreateView = "NOTION_CREATE_VIEW"
	// SlugCreateViewQuery is the Composio tool slug for Create Notion view query.
	SlugCreateViewQuery = "NOTION_CREATE_VIEW_QUERY"
	// SlugDeleteBlock is the Composio tool slug for Delete a block.
	SlugDeleteBlock = "NOTION_DELETE_BLOCK"
	// SlugDeleteView is the Composio tool slug for Delete Notion view.
	SlugDeleteView = "NOTION_DELETE_VIEW"
	// SlugDeleteViewQuery is the Composio tool slug for Delete Notion view query.
	SlugDeleteViewQuery = "NOTION_DELETE_VIEW_QUERY"
	// SlugDuplicatePage is the Composio tool slug for Duplicate page.
	SlugDuplicatePage = "NOTION_DUPLICATE_PAGE"
	// SlugFetchAllBlockContents is the Composio tool slug for Fetch All Notion Block Contents.
	SlugFetchAllBlockContents = "NOTION_FETCH_ALL_BLOCK_CONTENTS"
	// SlugFetchBlockContents is the Composio tool slug for Fetch Notion Block Children.
	SlugFetchBlockContents = "NOTION_FETCH_BLOCK_CONTENTS"
	// SlugFetchBlockMetadata is the Composio tool slug for Fetch Notion block metadata.
	SlugFetchBlockMetadata = "NOTION_FETCH_BLOCK_METADATA"
	// SlugFetchComments is the Composio tool slug for Fetch comments.
	SlugFetchComments = "NOTION_FETCH_COMMENTS"
	// SlugFetchData is the Composio tool slug for Fetch Notion Data.
	SlugFetchData = "NOTION_FETCH_DATA"
	// SlugFetchDatabase is the Composio tool slug for Fetch Database.
	SlugFetchDatabase = "NOTION_FETCH_DATABASE"
	// SlugFetchRow is the Composio tool slug for Fetch database row.
	SlugFetchRow = "NOTION_FETCH_ROW"
	// SlugGetAboutMe is the Composio tool slug for Get About Me (Deprecated).
	SlugGetAboutMe = "NOTION_GET_ABOUT_ME"
	// SlugGetAboutUser is the Composio tool slug for Get about user.
	SlugGetAboutUser = "NOTION_GET_ABOUT_USER"
	// SlugGetPageMarkdown is the Composio tool slug for Get page markdown.
	SlugGetPageMarkdown = "NOTION_GET_PAGE_MARKDOWN"
	// SlugGetPageProperty is the Composio tool slug for Get page property.
	SlugGetPageProperty = "NOTION_GET_PAGE_PROPERTY_ACTION"
	// SlugGetPlugin is the Composio tool slug for Get plugin.
	SlugGetPlugin = "NOTION_GET_PLUGIN"
	// SlugGetViewQueryResults is the Composio tool slug for Get Notion view query results.
	SlugGetViewQueryResults = "NOTION_GET_VIEW_QUERY_RESULTS"
	// SlugInsertRow is the Composio tool slug for Insert row database.
	SlugInsertRow = "NOTION_INSERT_ROW_DATABASE"
	// SlugInsertRowFromNL is the Composio tool slug for Insert Row From Natural Language.
	SlugInsertRowFromNL = "NOTION_INSERT_ROW_FROM_NL"
	// SlugListDataSourceTemplates is the Composio tool slug for List data source templates.
	SlugListDataSourceTemplates = "NOTION_LIST_DATA_SOURCE_TEMPLATES"
	// SlugListFileUploads is the Composio tool slug for List Notion file uploads.
	SlugListFileUploads = "NOTION_LIST_FILE_UPLOADS"
	// SlugListPlugins is the Composio tool slug for List plugins.
	SlugListPlugins = "NOTION_LIST_PLUGINS"
	// SlugListUsers is the Composio tool slug for List users.
	SlugListUsers = "NOTION_LIST_USERS"
	// SlugListViews is the Composio tool slug for List Notion views.
	SlugListViews = "NOTION_LIST_VIEWS"
	// SlugMovePage is the Composio tool slug for Move Page.
	SlugMovePage = "NOTION_MOVE_PAGE"
	// SlugQueryDataSource is the Composio tool slug for Query data source.
	SlugQueryDataSource = "NOTION_QUERY_DATA_SOURCE"
	// SlugQueryDatabase is the Composio tool slug for Query database.
	SlugQueryDatabase = "NOTION_QUERY_DATABASE"
	// SlugQueryDatabaseWithFilter is the Composio tool slug for Query database with filter.
	SlugQueryDatabaseWithFilter = "NOTION_QUERY_DATABASE_WITH_FILTER"
	// SlugReplacePageContent is the Composio tool slug for Replace page content (with backup).
	SlugReplacePageContent = "NOTION_REPLACE_PAGE_CONTENT"
	// SlugRetrieveComment is the Composio tool slug for Retrieve Comment.
	SlugRetrieveComment = "NOTION_RETRIEVE_COMMENT"
	// SlugRetrieveDatabaseProperty is the Composio tool slug for Retrieve Database Property.
	SlugRetrieveDatabaseProperty = "NOTION_RETRIEVE_DATABASE_PROPERTY"
	// SlugRetrieveFileUpload is the Composio tool slug for Retrieve Notion file upload.
	SlugRetrieveFileUpload = "NOTION_RETRIEVE_FILE_UPLOAD"
	// SlugRetrievePage is the Composio tool slug for Retrieve page.
	SlugRetrievePage = "NOTION_RETRIEVE_PAGE"
	// SlugRetrieveView is the Composio tool slug for Retrieve Notion view.
	SlugRetrieveView = "NOTION_RETRIEVE_VIEW"
	// SlugSearchPages is the Composio tool slug for Search Notion pages and databases.
	SlugSearchPages = "NOTION_SEARCH_NOTION_PAGE"
	// SlugSendFileUpload is the Composio tool slug for Send file upload.
	SlugSendFileUpload = "NOTION_SEND_FILE_UPLOAD"
	// SlugUpdateBlock is the Composio tool slug for Update block.
	SlugUpdateBlock = "NOTION_UPDATE_BLOCK"
	// SlugUpdateComment is the Composio tool slug for Update comment.
	SlugUpdateComment = "NOTION_UPDATE_COMMENT"
	// SlugUpdateDatabaseSchema is the Composio tool slug for Update database schema.
	SlugUpdateDatabaseSchema = "NOTION_UPDATE_SCHEMA_DATABASE"
	// SlugUpdatePage is the Composio tool slug for Update Page.
	SlugUpdatePage = "NOTION_UPDATE_PAGE"
	// SlugUpdatePageMarkdown is the Composio tool slug for Update page markdown.
	SlugUpdatePageMarkdown = "NOTION_UPDATE_PAGE_MARKDOWN"
	// SlugUpdateRow is the Composio tool slug for Update Database Row (Page).
	SlugUpdateRow = "NOTION_UPDATE_ROW_DATABASE"
	// SlugUpdateView is the Composio tool slug for Update Notion view.
	SlugUpdateView = "NOTION_UPDATE_VIEW"
	// SlugUpsertRows is the Composio tool slug for Upsert database rows.
	SlugUpsertRows = "NOTION_UPSERT_ROW_DATABASE"
	// SlugWhoAmI is the Composio tool slug for Who Am I.
	SlugWhoAmI = "NOTION_WHO_AM_I"
)

// AddMultiplePageContentParams holds input parameters for [Client.AddMultiplePageContent] (NOTION_ADD_MULTIPLE_PAGE_CONTENT).
type AddMultiplePageContentParams struct {
	// After: Block ID to insert content AFTER (as siblings).
	After string `json:"after,omitzero"`
	// ContentBlocks: ⚠️ CRITICAL: Notion API enforces 2000 char limit per text.content field.
	ContentBlocks []json.RawMessage `json:"content_blocks"`
	// ParentBlockID: The UUID of the parent page or block where content will be added AS CHILDREN (nested inside).
	ParentBlockID string `json:"parent_block_id"`
}

// AddMultiplePageContent executes NOTION_ADD_MULTIPLE_PAGE_CONTENT (Add multiple content blocks (bulk, user-friendly)).
//
// Warning: simplified text segments exceeding Notion's 2,000 UTF-16 code-unit
// limit may be truncated by this tool. Prefer [Client.AppendContent] to split
// long text losslessly before sending.
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddMultiplePageContent(ctx context.Context, in AddMultiplePageContentParams) (ToolResult, *composio.Response, error) {
	if len(in.ContentBlocks) == 0 {
		return ToolResult{}, nil, errors.New("notion: content_blocks is required")
	}
	if strings.TrimSpace(in.ParentBlockID) == "" {
		return ToolResult{}, nil, errors.New("notion: parent_block_id is required")
	}
	return c.execute(ctx, SlugAddMultiplePageContent, in)
}

// AddPageContentParams holds input parameters for [Client.AddPageContent] (NOTION_ADD_PAGE_CONTENT).
type AddPageContentParams struct {
	// After: Identifier of an existing block.
	After string `json:"after,omitzero"`
	// ContentBlock: Simplified block object or full Notion block object (max 2000 UTF-16 code units per text.content).
	ContentBlock json.RawMessage `json:"content_block"`
	// ParentBlockID: Identifier of the parent page or block to which the new content block will be added.
	ParentBlockID string `json:"parent_block_id"`
}

// AddPageContent executes NOTION_ADD_PAGE_CONTENT (Add single content block to Notion page (Deprecated)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Notion toolkit documentation. Prefer [Client.AddMultiplePageContent].
func (c *Client) AddPageContent(ctx context.Context, in AddPageContentParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.ContentBlock); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("notion: content_block is required")
	}
	if strings.TrimSpace(in.ParentBlockID) == "" {
		return ToolResult{}, nil, errors.New("notion: parent_block_id is required")
	}
	return c.execute(ctx, SlugAddPageContent, in)
}

// AppendBlockChildrenParams holds input parameters for [Client.AppendBlockChildren] (NOTION_APPEND_BLOCK_CHILDREN).
type AppendBlockChildrenParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// BlockID: The unique identifier (UUID) of the parent block or page to append children to.
	BlockID string `json:"block_id"`
	// Children: Array of block objects (max 100 per request).
	Children []json.RawMessage `json:"children"`
}

// AppendBlockChildren executes NOTION_APPEND_BLOCK_CHILDREN (Append raw Notion blocks (advanced API)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AppendBlockChildren(ctx context.Context, in AppendBlockChildrenParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BlockID) == "" {
		return ToolResult{}, nil, errors.New("notion: block_id is required")
	}
	if in.Children == nil {
		return ToolResult{}, nil, errors.New("notion: children is required")
	}
	return c.execute(ctx, SlugAppendBlockChildren, in)
}

// AppendCodeBlocksParams holds input parameters for [Client.AppendCodeBlocks] (NOTION_APPEND_CODE_BLOCKS).
type AppendCodeBlocksParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// BlockID: The UUID of the parent block or page to append children to.
	BlockID string `json:"block_id"`
	// Children: Array of code/technical block objects to append.
	Children []json.RawMessage `json:"children"`
}

// AppendCodeBlocks executes NOTION_APPEND_CODE_BLOCKS (Append code blocks (code, quote, equation)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AppendCodeBlocks(ctx context.Context, in AppendCodeBlocksParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BlockID) == "" {
		return ToolResult{}, nil, errors.New("notion: block_id is required")
	}
	if in.Children == nil {
		return ToolResult{}, nil, errors.New("notion: children is required")
	}
	return c.execute(ctx, SlugAppendCodeBlocks, in)
}

// AppendLayoutBlocksParams holds input parameters for [Client.AppendLayoutBlocks] (NOTION_APPEND_LAYOUT_BLOCKS).
type AppendLayoutBlocksParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// BlockID: The UUID of the parent block or page to append children to.
	BlockID string `json:"block_id"`
	// Children: Array of layout/structural block objects to append.
	Children []json.RawMessage `json:"children"`
}

// AppendLayoutBlocks executes NOTION_APPEND_LAYOUT_BLOCKS (Append layout blocks (divider, TOC, columns)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AppendLayoutBlocks(ctx context.Context, in AppendLayoutBlocksParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BlockID) == "" {
		return ToolResult{}, nil, errors.New("notion: block_id is required")
	}
	if in.Children == nil {
		return ToolResult{}, nil, errors.New("notion: children is required")
	}
	return c.execute(ctx, SlugAppendLayoutBlocks, in)
}

// AppendMediaBlocksParams holds input parameters for [Client.AppendMediaBlocks] (NOTION_APPEND_MEDIA_BLOCKS).
type AppendMediaBlocksParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// BlockID: The UUID of the parent block or page to append children to.
	BlockID string `json:"block_id"`
	// Children: Array of media block objects to append.
	Children []json.RawMessage `json:"children"`
}

// AppendMediaBlocks executes NOTION_APPEND_MEDIA_BLOCKS (Append media blocks (image, video, audio, files)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AppendMediaBlocks(ctx context.Context, in AppendMediaBlocksParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BlockID) == "" {
		return ToolResult{}, nil, errors.New("notion: block_id is required")
	}
	if in.Children == nil {
		return ToolResult{}, nil, errors.New("notion: children is required")
	}
	return c.execute(ctx, SlugAppendMediaBlocks, in)
}

// AppendTableBlocksParams holds input parameters for [Client.AppendTableBlocks] (NOTION_APPEND_TABLE_BLOCKS).
type AppendTableBlocksParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// Tables: Array of tables to append.
	Tables []json.RawMessage `json:"tables"`
	// BlockID: The UUID of the parent block or page to append children to.
	BlockID string `json:"block_id"`
}

// AppendTableBlocks executes NOTION_APPEND_TABLE_BLOCKS (Append table blocks).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AppendTableBlocks(ctx context.Context, in AppendTableBlocksParams) (ToolResult, *composio.Response, error) {
	if in.Tables == nil {
		return ToolResult{}, nil, errors.New("notion: tables is required")
	}
	if strings.TrimSpace(in.BlockID) == "" {
		return ToolResult{}, nil, errors.New("notion: block_id is required")
	}
	return c.execute(ctx, SlugAppendTableBlocks, in)
}

// AppendTaskBlocksParams holds input parameters for [Client.AppendTaskBlocks] (NOTION_APPEND_TASK_BLOCKS).
type AppendTaskBlocksParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// BlockID: The UUID of the parent page or block to append children to.
	BlockID string `json:"block_id"`
	// Children: Array of task/interactive block objects to append.
	Children []json.RawMessage `json:"children"`
}

// AppendTaskBlocks executes NOTION_APPEND_TASK_BLOCKS (Append task blocks (to-do, toggle, callout)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AppendTaskBlocks(ctx context.Context, in AppendTaskBlocksParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BlockID) == "" {
		return ToolResult{}, nil, errors.New("notion: block_id is required")
	}
	if in.Children == nil {
		return ToolResult{}, nil, errors.New("notion: children is required")
	}
	return c.execute(ctx, SlugAppendTaskBlocks, in)
}

// AppendTextBlocksParams holds input parameters for [Client.AppendTextBlocks] (NOTION_APPEND_TEXT_BLOCKS).
type AppendTextBlocksParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// BlockID: The UUID of the parent block or page to append children to.
	BlockID string `json:"block_id"`
	// Children: Array of text block objects to append (also accepts 'blocks' as parameter name).
	Children []json.RawMessage `json:"children"`
}

// AppendTextBlocks executes NOTION_APPEND_TEXT_BLOCKS (Append text blocks (paragraphs, headings, lists)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AppendTextBlocks(ctx context.Context, in AppendTextBlocksParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BlockID) == "" {
		return ToolResult{}, nil, errors.New("notion: block_id is required")
	}
	if in.Children == nil {
		return ToolResult{}, nil, errors.New("notion: children is required")
	}
	return c.execute(ctx, SlugAppendTextBlocks, in)
}

// ArchivePageParams holds input parameters for [Client.ArchivePage] (NOTION_ARCHIVE_NOTION_PAGE).
type ArchivePageParams struct {
	// Archive: Set to `true` to move the page to trash (archive), or `false` to restore it from trash (unarchive).
	Archive *bool `json:"archive,omitzero"`
	// PageID: The unique identifier (UUID) of the Notion page to be archived or unarchived.
	PageID string `json:"page_id"`
}

// ArchivePage executes NOTION_ARCHIVE_NOTION_PAGE (Archive Notion Page).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ArchivePage(ctx context.Context, in ArchivePageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("notion: page_id is required")
	}
	return c.execute(ctx, SlugArchivePage, in)
}

// CompleteFileUploadParams holds input parameters for [Client.CompleteFileUpload] (NOTION_COMPLETE_FILE_UPLOAD).
type CompleteFileUploadParams struct {
	// FileUploadID: Identifier returned when the multipart file upload was created.
	FileUploadID string `json:"file_upload_id"`
}

// CompleteFileUpload executes NOTION_COMPLETE_FILE_UPLOAD (Complete file upload).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CompleteFileUpload(ctx context.Context, in CompleteFileUploadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileUploadID) == "" {
		return ToolResult{}, nil, errors.New("notion: file_upload_id is required")
	}
	return c.execute(ctx, SlugCompleteFileUpload, in)
}

// CreateCommentParams holds input parameters for [Client.CreateComment] (NOTION_CREATE_COMMENT).
type CreateCommentParams struct {
	// Comment: Content of the comment as a NotionRichText object or a JSON string.
	Comment json.RawMessage `json:"comment"`
	// DiscussionID: The ID of an existing discussion thread to which the comment will be added.
	DiscussionID string `json:"discussion_id,omitzero"`
	// ParentPageID: The ID of the Notion page where the comment will be added.
	ParentPageID string `json:"parent_page_id,omitzero"`
}

// CreateComment executes NOTION_CREATE_COMMENT (Create comment).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Comment); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("notion: comment is required")
	}
	return c.execute(ctx, SlugCreateComment, in)
}

// CreateDatabaseParams holds input parameters for [Client.CreateDatabase] (NOTION_CREATE_DATABASE).
type CreateDatabaseParams struct {
	// Title: The desired title for the new database.
	Title string `json:"title"`
	// ParentID: **CRITICAL: MUST BE A PAGE ID, NOT A DATABASE ID.** Databases can only be created as children of pages, not as children of other databases.
	ParentID string `json:"parent_id"`
	// Properties: Optional list defining the schema (columns) for the new database.
	Properties []json.RawMessage `json:"properties,omitzero"`
}

// CreateDatabase executes NOTION_CREATE_DATABASE (Create Notion Database).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateDatabase(ctx context.Context, in CreateDatabaseParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("notion: title is required")
	}
	if strings.TrimSpace(in.ParentID) == "" {
		return ToolResult{}, nil, errors.New("notion: parent_id is required")
	}
	return c.execute(ctx, SlugCreateDatabase, in)
}

// CreateFileUploadParams holds input parameters for [Client.CreateFileUpload] (NOTION_CREATE_FILE_UPLOAD).
type CreateFileUploadParams struct {
	// Mode: Upload mode: 'single_part' for direct upload (default, up to 20 MB), 'multi_part' for chunked uploads (requires paid Notion workspace),...
	Mode string `json:"mode,omitzero"`
	// Filename: Human-readable file name with extension.
	Filename string `json:"filename,omitzero"`
	// ContentType: MIME type of the file.
	ContentType string `json:"content_type,omitzero"`
	// ExternalURL: Public HTTPS URL to import.
	ExternalURL string `json:"external_url,omitzero"`
	// NumberOfParts: Total parts for a multi-part upload; required when mode='multi_part'.
	NumberOfParts *int64 `json:"number_of_parts,omitzero"`
}

// CreateFileUpload executes NOTION_CREATE_FILE_UPLOAD (Create Notion file upload).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateFileUpload(ctx context.Context, in CreateFileUploadParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateFileUpload, in)
}

// CreatePageParams holds input parameters for [Client.CreatePage] (NOTION_CREATE_NOTION_PAGE).
type CreatePageParams struct {
	// Icon: An emoji to be used as the icon for the new page.
	Icon string `json:"icon,omitzero"`
	// Cover: The URL of an image to be used as the cover for the new page.
	Cover string `json:"cover,omitzero"`
	// Title: The title of the new page to be created.
	Title string `json:"title"`
	// Markdown: Page content as Notion-flavored Markdown.
	Markdown string `json:"markdown,omitzero"`
	// ParentID: CRITICAL: Must be either: 1) A valid Notion UUID in dashed format (8-4-4-4-12 hex characters like...
	ParentID string `json:"parent_id"`
}

// CreatePage executes NOTION_CREATE_NOTION_PAGE (Create Notion page).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreatePage(ctx context.Context, in CreatePageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("notion: title is required")
	}
	if strings.TrimSpace(in.ParentID) == "" {
		return ToolResult{}, nil, errors.New("notion: parent_id is required")
	}
	return c.execute(ctx, SlugCreatePage, in)
}

// CreateViewParams holds input parameters for [Client.CreateView] (NOTION_CREATE_VIEW).
type CreateViewParams struct {
	// Name: Name of the view.
	Name string `json:"name"`
	// Type: Type of view to create.
	Type string `json:"type"`
	// Sorts: View sorts.
	Sorts []json.RawMessage `json:"sorts,omitzero"`
	// Filter: View filter in Notion data source query format.
	Filter json.RawMessage `json:"filter,omitzero"`
	// ViewID: Dashboard view ID to add this view to as a widget.
	ViewID string `json:"view_id,omitzero"`
	// Position: Position in the database view tab bar.
	Position json.RawMessage `json:"position,omitzero"`
	// Placement: Widget placement for dashboard views.
	Placement json.RawMessage `json:"placement,omitzero"`
	// DatabaseID: Database ID to create a top-level database view in.
	DatabaseID string `json:"database_id,omitzero"`
	// Configuration: View presentation configuration.
	Configuration json.RawMessage `json:"configuration,omitzero"`
	// QuickFilters: Pinned quick filters for the view.
	QuickFilters json.RawMessage `json:"quick_filters,omitzero"`
	// DataSourceID: Data source ID this view is scoped to.
	DataSourceID string `json:"data_source_id"`
	// CreateDatabase: Create a linked database block on a page and add the view to it.
	CreateDatabase json.RawMessage `json:"create_database,omitzero"`
}

// CreateView executes NOTION_CREATE_VIEW (Create Notion view).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateView(ctx context.Context, in CreateViewParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("notion: name is required")
	}
	if strings.TrimSpace(in.Type) == "" {
		return ToolResult{}, nil, errors.New("notion: type is required")
	}
	if strings.TrimSpace(in.DataSourceID) == "" {
		return ToolResult{}, nil, errors.New("notion: data_source_id is required")
	}
	return c.execute(ctx, SlugCreateView, in)
}

// CreateViewQueryParams holds input parameters for [Client.CreateViewQuery] (NOTION_CREATE_VIEW_QUERY).
type CreateViewQueryParams struct {
	// ViewID: ID of the Notion view to query.
	ViewID string `json:"view_id"`
	// PageSize: Number of results to return.
	PageSize *int64 `json:"page_size,omitzero"`
}

// CreateViewQuery executes NOTION_CREATE_VIEW_QUERY (Create Notion view query).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateViewQuery(ctx context.Context, in CreateViewQueryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ViewID) == "" {
		return ToolResult{}, nil, errors.New("notion: view_id is required")
	}
	return c.execute(ctx, SlugCreateViewQuery, in)
}

// DeleteBlockParams holds input parameters for [Client.DeleteBlock] (NOTION_DELETE_BLOCK).
type DeleteBlockParams struct {
	// BlockID: Identifier of the block, page, or database to be deleted (archived).
	BlockID string `json:"block_id"`
}

// DeleteBlock executes NOTION_DELETE_BLOCK (Delete a block).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeleteBlock(ctx context.Context, in DeleteBlockParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BlockID) == "" {
		return ToolResult{}, nil, errors.New("notion: block_id is required")
	}
	return c.execute(ctx, SlugDeleteBlock, in)
}

// DeleteViewParams holds input parameters for [Client.DeleteView] (NOTION_DELETE_VIEW).
type DeleteViewParams struct {
	// ViewID: ID of the Notion view to delete.
	ViewID string `json:"view_id"`
}

// DeleteView executes NOTION_DELETE_VIEW (Delete Notion view).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteView(ctx context.Context, in DeleteViewParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ViewID) == "" {
		return ToolResult{}, nil, errors.New("notion: view_id is required")
	}
	return c.execute(ctx, SlugDeleteView, in)
}

// DeleteViewQueryParams holds input parameters for [Client.DeleteViewQuery] (NOTION_DELETE_VIEW_QUERY).
type DeleteViewQueryParams struct {
	// ViewID: ID of the Notion view.
	ViewID string `json:"view_id"`
	// QueryID: ID of the cached Notion view query.
	QueryID string `json:"query_id"`
}

// DeleteViewQuery executes NOTION_DELETE_VIEW_QUERY (Delete Notion view query).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteViewQuery(ctx context.Context, in DeleteViewQueryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ViewID) == "" {
		return ToolResult{}, nil, errors.New("notion: view_id is required")
	}
	if strings.TrimSpace(in.QueryID) == "" {
		return ToolResult{}, nil, errors.New("notion: query_id is required")
	}
	return c.execute(ctx, SlugDeleteViewQuery, in)
}

// DuplicatePageParams holds input parameters for [Client.DuplicatePage] (NOTION_DUPLICATE_PAGE).
type DuplicatePageParams struct {
	// Title: An optional new title for the duplicated page.
	Title string `json:"title,omitzero"`
	// PageID: The unique identifier (UUID v4) of the Notion page to be duplicated.
	PageID string `json:"page_id"`
	// ParentID: The unique identifier (UUID v4) of the Notion page or database that will serve as the parent for the duplicated page.
	ParentID string `json:"parent_id"`
}

// DuplicatePage executes NOTION_DUPLICATE_PAGE (Duplicate page).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DuplicatePage(ctx context.Context, in DuplicatePageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("notion: page_id is required")
	}
	if strings.TrimSpace(in.ParentID) == "" {
		return ToolResult{}, nil, errors.New("notion: parent_id is required")
	}
	return c.execute(ctx, SlugDuplicatePage, in)
}

// FetchAllBlockContentsParams holds input parameters for [Client.FetchAllBlockContents] (NOTION_FETCH_ALL_BLOCK_CONTENTS).
type FetchAllBlockContentsParams struct {
	// BlockID: Identifier (UUID) of the parent Notion block or page whose children to list.
	BlockID string `json:"block_id,omitzero"`
	// PageURL: Notion page URL from which to extract the page/block ID.
	PageURL string `json:"page_url,omitzero"`
	// MaxDepth: Maximum recursion depth when recursive=true.
	MaxDepth *int64 `json:"max_depth,omitzero"`
	// PageSize: Maximum number of child blocks to return per request.
	PageSize *int64 `json:"page_size,omitzero"`
	// Recursive: If true, fetches nested children for blocks with 'has_children' set to true, appending all descendants to the output list.
	Recursive *bool `json:"recursive,omitzero"`
	// MaxBlocks: Maximum total blocks to return when recursive=true.
	MaxBlocks *int64 `json:"max_blocks,omitzero"`
}

// FetchAllBlockContents executes NOTION_FETCH_ALL_BLOCK_CONTENTS (Fetch All Notion Block Contents).
func (c *Client) FetchAllBlockContents(ctx context.Context, in FetchAllBlockContentsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugFetchAllBlockContents, in)
}

// FetchBlockContentsParams holds input parameters for [Client.FetchBlockContents] (NOTION_FETCH_BLOCK_CONTENTS).
type FetchBlockContentsParams struct {
	// BlockID: UUID of the parent Notion block or page whose children are to be fetched.
	BlockID string `json:"block_id"`
	// PageSize: The maximum number of child blocks to return in a single response.
	PageSize *int64 `json:"page_size,omitzero"`
	// StartCursor: Pagination cursor from next_cursor in a previous API response.
	StartCursor string `json:"start_cursor,omitzero"`
}

// FetchBlockContents executes NOTION_FETCH_BLOCK_CONTENTS (Fetch Notion Block Children).
func (c *Client) FetchBlockContents(ctx context.Context, in FetchBlockContentsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BlockID) == "" {
		return ToolResult{}, nil, errors.New("notion: block_id is required")
	}
	return c.execute(ctx, SlugFetchBlockContents, in)
}

// FetchBlockMetadataParams holds input parameters for [Client.FetchBlockMetadata] (NOTION_FETCH_BLOCK_METADATA).
type FetchBlockMetadataParams struct {
	// BlockID: The unique UUID identifier for the Notion block to be retrieved.
	BlockID string `json:"block_id"`
}

// FetchBlockMetadata executes NOTION_FETCH_BLOCK_METADATA (Fetch Notion block metadata).
func (c *Client) FetchBlockMetadata(ctx context.Context, in FetchBlockMetadataParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BlockID) == "" {
		return ToolResult{}, nil, errors.New("notion: block_id is required")
	}
	return c.execute(ctx, SlugFetchBlockMetadata, in)
}

// FetchCommentsParams holds input parameters for [Client.FetchComments] (NOTION_FETCH_COMMENTS).
type FetchCommentsParams struct {
	// PageID: Identifier for a Notion page from which to fetch comments.
	PageID string `json:"page_id,omitzero"`
	// BlockID: Identifier for a Notion block from which to fetch comments.
	BlockID string `json:"block_id,omitzero"`
	// PageSize: The number of comments to return in a single response page.
	PageSize *int64 `json:"page_size,omitzero"`
	// StartCursor: A pagination cursor.
	StartCursor string `json:"start_cursor,omitzero"`
}

// FetchComments executes NOTION_FETCH_COMMENTS (Fetch comments).
func (c *Client) FetchComments(ctx context.Context, in FetchCommentsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugFetchComments, in)
}

// FetchDataParams holds input parameters for [Client.FetchData] (NOTION_FETCH_DATA).
type FetchDataParams struct {
	// Query: An optional search query to filter pages and/or databases by their title or content.
	Query string `json:"query,omitzero"`
	// PageSize: The maximum number of items per page (1-100).
	PageSize *int64 `json:"page_size,omitzero"`
	// FetchType: Specifies what type of Notion data to fetch.
	FetchType string `json:"fetch_type"`
	// StartCursor: Pagination cursor to fetch the next page of results.
	StartCursor string `json:"start_cursor,omitzero"`
	// OriginalPageSize: The original page size value before it was capped.
	OriginalPageSize *int64 `json:"original_page_size,omitzero"`
	// PageSizeWasCapped: Indicates whether the page size was capped to the maximum allowed value.
	PageSizeWasCapped *bool `json:"page_size_was_capped,omitzero"`
}

// FetchData executes NOTION_FETCH_DATA (Fetch Notion Data).
func (c *Client) FetchData(ctx context.Context, in FetchDataParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FetchType) == "" {
		return ToolResult{}, nil, errors.New("notion: fetch_type is required")
	}
	return c.execute(ctx, SlugFetchData, in)
}

// FetchDatabaseParams holds input parameters for [Client.FetchDatabase] (NOTION_FETCH_DATABASE).
type FetchDatabaseParams struct {
	// DatabaseID: Required. The unique identifier of the Notion database in UUID format (e.g., '2ec43c10-7ecd-8159-a8f4-ff16630df66c') or unhyphenated...
	DatabaseID string `json:"database_id"`
}

// FetchDatabase executes NOTION_FETCH_DATABASE (Fetch Database).
func (c *Client) FetchDatabase(ctx context.Context, in FetchDatabaseParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DatabaseID) == "" {
		return ToolResult{}, nil, errors.New("notion: database_id is required")
	}
	return c.execute(ctx, SlugFetchDatabase, in)
}

// FetchRowParams holds input parameters for [Client.FetchRow] (NOTION_FETCH_ROW).
type FetchRowParams struct {
	// PageID: The UUID of the Notion page (which represents a row in a database) to retrieve.
	PageID string `json:"page_id"`
}

// FetchRow executes NOTION_FETCH_ROW (Fetch database row).
func (c *Client) FetchRow(ctx context.Context, in FetchRowParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("notion: page_id is required")
	}
	return c.execute(ctx, SlugFetchRow, in)
}

// GetAboutMeParams holds input parameters for [Client.GetAboutMe] (NOTION_GET_ABOUT_ME).
type GetAboutMeParams struct {
}

// GetAboutMe executes NOTION_GET_ABOUT_ME (Get About Me (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Notion toolkit documentation. Prefer [Client.GetAboutUser].
func (c *Client) GetAboutMe(ctx context.Context, in GetAboutMeParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetAboutMe, in)
}

// GetAboutUserParams holds input parameters for [Client.GetAboutUser] (NOTION_GET_ABOUT_USER).
type GetAboutUserParams struct {
	// UserID: The unique identifier of the Notion user whose details are to be retrieved.
	UserID string `json:"user_id"`
}

// GetAboutUser executes NOTION_GET_ABOUT_USER (Get about user).
func (c *Client) GetAboutUser(ctx context.Context, in GetAboutUserParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("notion: user_id is required")
	}
	return c.execute(ctx, SlugGetAboutUser, in)
}

// GetPageMarkdownParams holds input parameters for [Client.GetPageMarkdown] (NOTION_GET_PAGE_MARKDOWN).
type GetPageMarkdownParams struct {
	// PageID: The UUID of the Notion page to retrieve as markdown.
	PageID string `json:"page_id"`
	// IncludeTranscript: Set to true to include meeting note transcripts in the markdown response.
	IncludeTranscript *bool `json:"include_transcript,omitzero"`
}

// GetPageMarkdown executes NOTION_GET_PAGE_MARKDOWN (Get page markdown).
//
// Note: Very large pages may be truncated in the response. Inspect the
// returned Data payload for truncation indicators and unknown block IDs.
func (c *Client) GetPageMarkdown(ctx context.Context, in GetPageMarkdownParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("notion: page_id is required")
	}
	return c.execute(ctx, SlugGetPageMarkdown, in)
}

// GetPagePropertyParams holds input parameters for [Client.GetPageProperty] (NOTION_GET_PAGE_PROPERTY_ACTION).
type GetPagePropertyParams struct {
	// PageID: Identifier of the Notion page (e.g., '067dd719-a912-471e-a9a3-ac10710e78b4') from which to retrieve the property.
	PageID string `json:"page_id"`
	// PageSize: For paginated property types (e.g., 'relation', 'rollup', 'rich_text' if content is extensive), this specifies the number of items to...
	PageSize *int64 `json:"page_size,omitzero"`
	// PropertyID: Identifier or name of the property to retrieve.
	PropertyID string `json:"property_id"`
	// StartCursor: For paginated properties, if a previous request's response indicated `has_more: true`, provide the `next_cursor` value here to fetch the...
	StartCursor string `json:"start_cursor,omitzero"`
}

// GetPageProperty executes NOTION_GET_PAGE_PROPERTY_ACTION (Get page property).
func (c *Client) GetPageProperty(ctx context.Context, in GetPagePropertyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("notion: page_id is required")
	}
	if strings.TrimSpace(in.PropertyID) == "" {
		return ToolResult{}, nil, errors.New("notion: property_id is required")
	}
	return c.execute(ctx, SlugGetPageProperty, in)
}

// GetPluginParams holds input parameters for [Client.GetPlugin] (NOTION_GET_PLUGIN).
type GetPluginParams struct {
	// PluginID: Plugin ID returned by NOTION_LIST_PLUGINS.
	PluginID string `json:"plugin_id"`
}

// GetPlugin executes NOTION_GET_PLUGIN (Get plugin).
func (c *Client) GetPlugin(ctx context.Context, in GetPluginParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PluginID) == "" {
		return ToolResult{}, nil, errors.New("notion: plugin_id is required")
	}
	return c.execute(ctx, SlugGetPlugin, in)
}

// GetViewQueryResultsParams holds input parameters for [Client.GetViewQueryResults] (NOTION_GET_VIEW_QUERY_RESULTS).
type GetViewQueryResultsParams struct {
	// ViewID: ID of the Notion view.
	ViewID string `json:"view_id"`
	// QueryID: ID of the cached Notion view query.
	QueryID string `json:"query_id"`
	// PageSize: Number of results to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// StartCursor: Opaque next_cursor from a previous query page.
	StartCursor string `json:"start_cursor,omitzero"`
}

// GetViewQueryResults executes NOTION_GET_VIEW_QUERY_RESULTS (Get Notion view query results).
func (c *Client) GetViewQueryResults(ctx context.Context, in GetViewQueryResultsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ViewID) == "" {
		return ToolResult{}, nil, errors.New("notion: view_id is required")
	}
	if strings.TrimSpace(in.QueryID) == "" {
		return ToolResult{}, nil, errors.New("notion: query_id is required")
	}
	return c.execute(ctx, SlugGetViewQueryResults, in)
}

// InsertRowParams holds input parameters for [Client.InsertRow] (NOTION_INSERT_ROW_DATABASE).
type InsertRowParams struct {
	// Icon: Emoji to be used as the page icon.
	Icon string `json:"icon,omitzero"`
	// Cover: URL of an external image to set as the page cover.
	Cover string `json:"cover,omitzero"`
	// Properties: Property values for the new page.
	Properties []json.RawMessage `json:"properties,omitzero"`
	// DatabaseID: Identifier (UUID) of the Notion database where the new page (row) will be inserted.
	DatabaseID string `json:"database_id"`
	// ChildBlocks: A list of `NotionRichText` objects defining content blocks (e.g., paragraphs, headings, media) to append to the new page's body.
	ChildBlocks []json.RawMessage `json:"child_blocks,omitzero"`
}

// InsertRow executes NOTION_INSERT_ROW_DATABASE (Insert row database).
//
// Warning: long child-block text segments exceeding Notion's 2,000 UTF-16
// code-unit limit may be truncated. Prefer [Client.CreateDatabaseItem] to
// split body content losslessly before sending.
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertRow(ctx context.Context, in InsertRowParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DatabaseID) == "" {
		return ToolResult{}, nil, errors.New("notion: database_id is required")
	}
	return c.execute(ctx, SlugInsertRow, in)
}

// InsertRowFromNLParams holds input parameters for [Client.InsertRowFromNL] (NOTION_INSERT_ROW_FROM_NL).
type InsertRowFromNLParams struct {
	// Icon: Optional emoji icon for the page.
	Icon string `json:"icon,omitzero"`
	// Cover: Optional cover image URL for the page.
	Cover string `json:"cover,omitzero"`
	// NlQuery: Natural language description of the row to create.
	NlQuery string `json:"nl_query"`
	// DatabaseID: Notion database UUID where the new row will be inserted.
	DatabaseID string `json:"database_id"`
}

// InsertRowFromNL executes NOTION_INSERT_ROW_FROM_NL (Insert Row From Natural Language).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertRowFromNL(ctx context.Context, in InsertRowFromNLParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.NlQuery) == "" {
		return ToolResult{}, nil, errors.New("notion: nl_query is required")
	}
	if strings.TrimSpace(in.DatabaseID) == "" {
		return ToolResult{}, nil, errors.New("notion: database_id is required")
	}
	return c.execute(ctx, SlugInsertRowFromNL, in)
}

// ListDataSourceTemplatesParams holds input parameters for [Client.ListDataSourceTemplates] (NOTION_LIST_DATA_SOURCE_TEMPLATES).
type ListDataSourceTemplatesParams struct {
	// PageSize: Number of templates to return per page (1–100).
	PageSize *int64 `json:"page_size,omitzero"`
	// StartCursor: Cursor for pagination.
	StartCursor string `json:"start_cursor,omitzero"`
	// DataSourceID: Data source ID (UUIDv4).
	DataSourceID string `json:"data_source_id"`
}

// ListDataSourceTemplates executes NOTION_LIST_DATA_SOURCE_TEMPLATES (List data source templates).
func (c *Client) ListDataSourceTemplates(ctx context.Context, in ListDataSourceTemplatesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DataSourceID) == "" {
		return ToolResult{}, nil, errors.New("notion: data_source_id is required")
	}
	return c.execute(ctx, SlugListDataSourceTemplates, in)
}

// ListFileUploadsParams holds input parameters for [Client.ListFileUploads] (NOTION_LIST_FILE_UPLOADS).
type ListFileUploadsParams struct {
	// PageSize: Controls how many items the response includes from the complete list.
	PageSize *int64 `json:"page_size,omitzero"`
	// StartCursor: Accepts a next_cursor value from a previous response.
	StartCursor string `json:"start_cursor,omitzero"`
}

// ListFileUploads executes NOTION_LIST_FILE_UPLOADS (List Notion file uploads).
func (c *Client) ListFileUploads(ctx context.Context, in ListFileUploadsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListFileUploads, in)
}

// ListPluginsParams holds input parameters for [Client.ListPlugins] (NOTION_LIST_PLUGINS).
type ListPluginsParams struct {
	// PageSize: Maximum number of plugins to return from 1 through 100.
	PageSize *int64 `json:"page_size,omitzero"`
	// StartCursor: Opaque next_cursor from the previous response.
	StartCursor string `json:"start_cursor,omitzero"`
}

// ListPlugins executes NOTION_LIST_PLUGINS (List plugins).
func (c *Client) ListPlugins(ctx context.Context, in ListPluginsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListPlugins, in)
}

// ListUsersParams holds input parameters for [Client.ListUsers] (NOTION_LIST_USERS).
type ListUsersParams struct {
	// PageSize: The desired number of users to retrieve per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// StartCursor: If omitted, retrieves the first page of users.
	StartCursor string `json:"start_cursor,omitzero"`
}

// ListUsers executes NOTION_LIST_USERS (List users).
func (c *Client) ListUsers(ctx context.Context, in ListUsersParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListUsers, in)
}

// ListViewsParams holds input parameters for [Client.ListViews] (NOTION_LIST_VIEWS).
type ListViewsParams struct {
	// PageSize: Number of view references to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// DatabaseID: Database ID to list views for.
	DatabaseID string `json:"database_id,omitzero"`
	// StartCursor: Opaque next_cursor from a previous response.
	StartCursor string `json:"start_cursor,omitzero"`
	// DataSourceID: Data source ID to list views for.
	DataSourceID string `json:"data_source_id,omitzero"`
}

// ListViews executes NOTION_LIST_VIEWS (List Notion views).
func (c *Client) ListViews(ctx context.Context, in ListViewsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListViews, in)
}

// MovePageParams holds input parameters for [Client.MovePage] (NOTION_MOVE_PAGE).
type MovePageParams struct {
	// Parent: Parent destination for the page.
	Parent string `json:"parent"`
	// PageID: The ID of the page to move.
	PageID string `json:"page_id"`
}

// MovePage executes NOTION_MOVE_PAGE (Move Page).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) MovePage(ctx context.Context, in MovePageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Parent) == "" {
		return ToolResult{}, nil, errors.New("notion: parent is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("notion: page_id is required")
	}
	return c.execute(ctx, SlugMovePage, in)
}

// QueryDataSourceParams holds input parameters for [Client.QueryDataSource] (NOTION_QUERY_DATA_SOURCE).
type QueryDataSourceParams struct {
	// Sorts: List of sort criteria in order of precedence.
	Sorts []json.RawMessage `json:"sorts,omitzero"`
	// Filter: Filter object to limit returned entries.
	Filter json.RawMessage `json:"filter,omitzero"`
	// PageSize: Maximum number of items to return (1-100).
	PageSize *int64 `json:"page_size,omitzero"`
	// StartCursor: Cursor from a prior response's `next_cursor` for fetching the next page.
	StartCursor string `json:"start_cursor,omitzero"`
	// DataSourceID: UUID of the Notion data source to query (with or without hyphens).
	DataSourceID string `json:"data_source_id"`
	// FilterProperties: List of property names or IDs to include in each returned item's properties object.
	FilterProperties []string `json:"filter_properties,omitzero"`
}

// QueryDataSource executes NOTION_QUERY_DATA_SOURCE (Query data source).
func (c *Client) QueryDataSource(ctx context.Context, in QueryDataSourceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DataSourceID) == "" {
		return ToolResult{}, nil, errors.New("notion: data_source_id is required")
	}
	return c.execute(ctx, SlugQueryDataSource, in)
}

// QueryDatabaseParams holds input parameters for [Client.QueryDatabase] (NOTION_QUERY_DATABASE).
type QueryDatabaseParams struct {
	// Sorts: List of sort rules to order the database query results.
	Sorts []json.RawMessage `json:"sorts,omitzero"`
	// PageSize: Number of items (database rows/pages) to return per request.
	PageSize *int64 `json:"page_size,omitzero"`
	// DatabaseID: The UUID of the Notion DATABASE to query (32-character hex string, optionally with hyphens).
	DatabaseID string `json:"database_id"`
	// StartCursor: An opaque pagination cursor for fetching the next page of results.
	StartCursor string `json:"start_cursor,omitzero"`
	// DataSourceID: Select the data source to query when Notion rejects a database with multiple data sources.
	DataSourceID string `json:"data_source_id,omitzero"`
}

// QueryDatabase executes NOTION_QUERY_DATABASE (Query database).
func (c *Client) QueryDatabase(ctx context.Context, in QueryDatabaseParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DatabaseID) == "" {
		return ToolResult{}, nil, errors.New("notion: database_id is required")
	}
	return c.execute(ctx, SlugQueryDatabase, in)
}

// QueryDatabaseWithFilterParams holds input parameters for [Client.QueryDatabaseWithFilter] (NOTION_QUERY_DATABASE_WITH_FILTER).
type QueryDatabaseWithFilterParams struct {
	// Sorts: List of sort criteria in order of precedence.
	Sorts []json.RawMessage `json:"sorts,omitzero"`
	// Filter: PREREQUISITE: Call NOTION_FETCH_DATABASE first to discover property names and types.
	Filter json.RawMessage `json:"filter,omitzero"`
	// PageSize: Maximum number of items to return (1–100).
	PageSize *int64 `json:"page_size,omitzero"`
	// DatabaseID: The UUID of the Notion database to query (32 character hex string, with hyphens or without).
	DatabaseID string `json:"database_id"`
	// StartCursor: Cursor from a prior response's `next_cursor` for fetching the next page.
	StartCursor string `json:"start_cursor,omitzero"`
	// ComposioExecutionMessage: Internal message about any automatic conversions made during execution.
	ComposioExecutionMessage string `json:"composio_execution_message,omitzero"`
}

// QueryDatabaseWithFilter executes NOTION_QUERY_DATABASE_WITH_FILTER (Query database with filter).
func (c *Client) QueryDatabaseWithFilter(ctx context.Context, in QueryDatabaseWithFilterParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DatabaseID) == "" {
		return ToolResult{}, nil, errors.New("notion: database_id is required")
	}
	return c.execute(ctx, SlugQueryDatabaseWithFilter, in)
}

// ReplacePageContentParams holds input parameters for [Client.ReplacePageContent] (NOTION_REPLACE_PAGE_CONTENT).
type ReplacePageContentParams struct {
	// DryRun: If True, returns what would be deleted and appended without making any changes.
	DryRun *bool `json:"dry_run,omitzero"`
	// PageID: The unique identifier (UUID) of the page whose content will be replaced.
	PageID string `json:"page_id"`
	// NewChildren: Array of block objects to append to the page after clearing existing content.
	NewChildren []json.RawMessage `json:"new_children"`
	// BackupParent: Parent specification for backup page creation.
	BackupParent json.RawMessage `json:"backup_parent,omitzero"`
	// CreateBackup: Whether to create a backup page with the current content before replacing it.
	CreateBackup *bool `json:"create_backup,omitzero"`
	// BackupTitleSuffix: Suffix to append to the original page title when creating a backup page.
	BackupTitleSuffix string `json:"backup_title_suffix,omitzero"`
	// ArchiveExistingChildren: Whether to delete (archive) existing child blocks before appending new content.
	ArchiveExistingChildren *bool `json:"archive_existing_children,omitzero"`
}

// ReplacePageContent executes NOTION_REPLACE_PAGE_CONTENT (Replace page content (with backup)).
//
// WARNING: This operation can archive and replace existing page content and is
// NOT atomic. A failure midway can leave partial changes on the page. Enable
// CreateBackup or DryRun when replacing important content.
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ReplacePageContent(ctx context.Context, in ReplacePageContentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("notion: page_id is required")
	}
	if in.NewChildren == nil {
		return ToolResult{}, nil, errors.New("notion: new_children is required")
	}
	return c.execute(ctx, SlugReplacePageContent, in)
}

// RetrieveCommentParams holds input parameters for [Client.RetrieveComment] (NOTION_RETRIEVE_COMMENT).
type RetrieveCommentParams struct {
	// CommentID: Identifier for the comment to retrieve.
	CommentID string `json:"comment_id"`
}

// RetrieveComment executes NOTION_RETRIEVE_COMMENT (Retrieve Comment).
func (c *Client) RetrieveComment(ctx context.Context, in RetrieveCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("notion: comment_id is required")
	}
	return c.execute(ctx, SlugRetrieveComment, in)
}

// RetrieveDatabasePropertyParams holds input parameters for [Client.RetrieveDatabaseProperty] (NOTION_RETRIEVE_DATABASE_PROPERTY).
type RetrieveDatabasePropertyParams struct {
	// DatabaseID: Identifier for the database.
	DatabaseID string `json:"database_id"`
	// PropertyID: Identifier for the property.
	PropertyID string `json:"property_id"`
}

// RetrieveDatabaseProperty executes NOTION_RETRIEVE_DATABASE_PROPERTY (Retrieve Database Property).
func (c *Client) RetrieveDatabaseProperty(ctx context.Context, in RetrieveDatabasePropertyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DatabaseID) == "" {
		return ToolResult{}, nil, errors.New("notion: database_id is required")
	}
	if strings.TrimSpace(in.PropertyID) == "" {
		return ToolResult{}, nil, errors.New("notion: property_id is required")
	}
	return c.execute(ctx, SlugRetrieveDatabaseProperty, in)
}

// RetrieveFileUploadParams holds input parameters for [Client.RetrieveFileUpload] (NOTION_RETRIEVE_FILE_UPLOAD).
type RetrieveFileUploadParams struct {
	// FileUploadID: The unique identifier (UUID) of the file upload to retrieve.
	FileUploadID string `json:"file_upload_id"`
}

// RetrieveFileUpload executes NOTION_RETRIEVE_FILE_UPLOAD (Retrieve Notion file upload).
func (c *Client) RetrieveFileUpload(ctx context.Context, in RetrieveFileUploadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileUploadID) == "" {
		return ToolResult{}, nil, errors.New("notion: file_upload_id is required")
	}
	return c.execute(ctx, SlugRetrieveFileUpload, in)
}

// RetrievePageParams holds input parameters for [Client.RetrievePage] (NOTION_RETRIEVE_PAGE).
type RetrievePageParams struct {
	// PageID: The UUID of the Notion page to retrieve.
	PageID string `json:"page_id"`
}

// RetrievePage executes NOTION_RETRIEVE_PAGE (Retrieve page).
func (c *Client) RetrievePage(ctx context.Context, in RetrievePageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("notion: page_id is required")
	}
	return c.execute(ctx, SlugRetrievePage, in)
}

// RetrieveViewParams holds input parameters for [Client.RetrieveView] (NOTION_RETRIEVE_VIEW).
type RetrieveViewParams struct {
	// ViewID: ID of the Notion view to retrieve.
	ViewID string `json:"view_id"`
}

// RetrieveView executes NOTION_RETRIEVE_VIEW (Retrieve Notion view).
func (c *Client) RetrieveView(ctx context.Context, in RetrieveViewParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ViewID) == "" {
		return ToolResult{}, nil, errors.New("notion: view_id is required")
	}
	return c.execute(ctx, SlugRetrieveView, in)
}

// SearchPagesParams holds input parameters for [Client.SearchPages] (NOTION_SEARCH_NOTION_PAGE).
type SearchPagesParams struct {
	// Query: Text to search for in page and database titles.
	Query string `json:"query,omitzero"`
	// Direction: Specifies the sort direction for the results.
	Direction string `json:"direction,omitzero"`
	// PageSize: The number of items to include in the response.
	PageSize *int64 `json:"page_size,omitzero"`
	// Timestamp: The timestamp field to sort the results by.
	Timestamp string `json:"timestamp,omitzero"`
	// FilterValue: Filters results by object type: 'page' or 'database'.
	FilterValue string `json:"filter_value,omitzero"`
	// StartCursor: An opaque cursor value from a previous response's `next_cursor` field.
	StartCursor string `json:"start_cursor,omitzero"`
	// FilterProperty: The property to filter the search results by.
	FilterProperty string `json:"filter_property,omitzero"`
	// FilterProperties: List of property names or IDs to include in each returned page's properties object.
	FilterProperties []string `json:"filter_properties,omitzero"`
}

// SearchPages executes NOTION_SEARCH_NOTION_PAGE (Search Notion pages and databases).
func (c *Client) SearchPages(ctx context.Context, in SearchPagesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugSearchPages, in)
}

// SendFileUploadParams holds input parameters for [Client.SendFileUpload] (NOTION_SEND_FILE_UPLOAD).
type SendFileUploadParams struct {
	// File: File information including name and mimetype.
	File json.RawMessage `json:"file"`
	// PartNumber: Required when the file upload mode is 'multi_part'.
	PartNumber *int64 `json:"part_number,omitzero"`
	// FileUploadID: Identifier of the file upload object to send data for.
	FileUploadID string `json:"file_upload_id"`
	// FileContentBase64: Optional base64-encoded file content.
	FileContentBase64 string `json:"file_content_base64,omitzero"`
}

// SendFileUpload executes NOTION_SEND_FILE_UPLOAD (Send file upload).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SendFileUpload(ctx context.Context, in SendFileUploadParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.File); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("notion: file is required")
	}
	if strings.TrimSpace(in.FileUploadID) == "" {
		return ToolResult{}, nil, errors.New("notion: file_upload_id is required")
	}
	return c.execute(ctx, SlugSendFileUpload, in)
}

// UpdateBlockParams holds input parameters for [Client.UpdateBlock] (NOTION_UPDATE_BLOCK).
type UpdateBlockParams struct {
	// Content: The new text content for the block.
	Content string `json:"content"`
	// BlockID: Identifier of the Notion block to be updated.
	BlockID string `json:"block_id"`
	// Language: Programming language for code blocks.
	Language string `json:"language,omitzero"`
	// BlockType: The type of the block being updated.
	BlockType string `json:"block_type,omitzero"`
	// AdditionalProperties: Optional dictionary of type-specific properties.
	AdditionalProperties json.RawMessage `json:"additional_properties,omitzero"`
}

// UpdateBlock executes NOTION_UPDATE_BLOCK (Update block).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateBlock(ctx context.Context, in UpdateBlockParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Content) == "" {
		return ToolResult{}, nil, errors.New("notion: content is required")
	}
	if strings.TrimSpace(in.BlockID) == "" {
		return ToolResult{}, nil, errors.New("notion: block_id is required")
	}
	return c.execute(ctx, SlugUpdateBlock, in)
}

// UpdateCommentParams holds input parameters for [Client.UpdateComment] (NOTION_UPDATE_COMMENT).
type UpdateCommentParams struct {
	// Markdown: Updated inline comment content as Markdown.
	Markdown string `json:"markdown,omitzero"`
	// RichText: Up to 100 updated Notion text, mention, or equation objects.
	RichText []json.RawMessage `json:"rich_text,omitzero"`
	// CommentID: Identifier of a comment created by this connection.
	CommentID string `json:"comment_id"`
	// MarkdownVersion: Markdown parser version.
	MarkdownVersion string `json:"markdown_version,omitzero"`
}

// UpdateComment executes NOTION_UPDATE_COMMENT (Update comment).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateComment(ctx context.Context, in UpdateCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("notion: comment_id is required")
	}
	return c.execute(ctx, SlugUpdateComment, in)
}

// UpdateDatabaseSchemaParams holds input parameters for [Client.UpdateDatabaseSchema] (NOTION_UPDATE_SCHEMA_DATABASE).
type UpdateDatabaseSchemaParams struct {
	// Title: New title for the database.
	Title string `json:"title,omitzero"`
	// Properties: List of property (column) updates for the database schema.
	Properties []json.RawMessage `json:"properties,omitzero"`
	// DatabaseID: REQUIRED: The UUID identifier of the Notion database to update.
	DatabaseID string `json:"database_id"`
	// Description: New description for the database.
	Description string `json:"description,omitzero"`
}

// UpdateDatabaseSchema executes NOTION_UPDATE_SCHEMA_DATABASE (Update database schema).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateDatabaseSchema(ctx context.Context, in UpdateDatabaseSchemaParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DatabaseID) == "" {
		return ToolResult{}, nil, errors.New("notion: database_id is required")
	}
	return c.execute(ctx, SlugUpdateDatabaseSchema, in)
}

// UpdatePageParams holds input parameters for [Client.UpdatePage] (NOTION_UPDATE_PAGE).
type UpdatePageParams struct {
	// Icon: Page icon object.
	Icon json.RawMessage `json:"icon,omitzero"`
	// Cover: Page cover image.
	Cover json.RawMessage `json:"cover,omitzero"`
	// PageID: Identifier for the Notion page to be updated.
	PageID string `json:"page_id"`
	// Archived: Set to true to archive (trash) the page, false to restore.
	Archived *bool `json:"archived,omitzero"`
	// Properties: Dictionary mapping property names to property value objects.
	Properties json.RawMessage `json:"properties,omitzero"`
}

// UpdatePage executes NOTION_UPDATE_PAGE (Update Page).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdatePage(ctx context.Context, in UpdatePageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("notion: page_id is required")
	}
	return c.execute(ctx, SlugUpdatePage, in)
}

// UpdatePageMarkdownParams holds input parameters for [Client.UpdatePageMarkdown] (NOTION_UPDATE_PAGE_MARKDOWN).
type UpdatePageMarkdownParams struct {
	// Type: Use update_content for targeted edits or replace_content for a full replacement.
	Type string `json:"type"`
	// PageID: UUID of the Notion page to update.
	PageID string `json:"page_id"`
	// UpdateContent: Targeted search-and-replace command, required only for type update_content.
	UpdateContent json.RawMessage `json:"update_content,omitzero"`
	// ReplaceContent: Full replacement command, required only for type replace_content.
	ReplaceContent json.RawMessage `json:"replace_content,omitzero"`
}

// UpdatePageMarkdown executes NOTION_UPDATE_PAGE_MARKDOWN (Update page markdown).
//
// WARNING: With Type="replace_content", this operation overwrites the entire
// page content. Double-check the target PageID before calling.
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdatePageMarkdown(ctx context.Context, in UpdatePageMarkdownParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Type) == "" {
		return ToolResult{}, nil, errors.New("notion: type is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("notion: page_id is required")
	}
	return c.execute(ctx, SlugUpdatePageMarkdown, in)
}

// UpdateRowParams holds input parameters for [Client.UpdateRow] (NOTION_UPDATE_ROW_DATABASE).
type UpdateRowParams struct {
	// Icon: The emoji to be used as the icon for the page.
	Icon string `json:"icon,omitzero"`
	// Cover: URL of an external image to be used as the cover for the page (e.g., 'https://google.com/image.png').
	Cover string `json:"cover,omitzero"`
	// RowID: REQUIRED: The page UUID of the database row to update.
	RowID string `json:"row_id"`
	// DeleteRow: If true, the row (page) will be archived, effectively deleting it from the active view.
	DeleteRow *bool `json:"delete_row,omitzero"`
	// Properties: List of properties to update.
	Properties []json.RawMessage `json:"properties,omitzero"`
}

// UpdateRow executes NOTION_UPDATE_ROW_DATABASE (Update Database Row (Page)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateRow(ctx context.Context, in UpdateRowParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RowID) == "" {
		return ToolResult{}, nil, errors.New("notion: row_id is required")
	}
	return c.execute(ctx, SlugUpdateRow, in)
}

// UpdateViewParams holds input parameters for [Client.UpdateView] (NOTION_UPDATE_VIEW).
type UpdateViewParams struct {
	// Name: New name for the view.
	Name string `json:"name,omitzero"`
	// Sorts: View sorts. Set null explicitly to clear existing sorts.
	Sorts []json.RawMessage `json:"sorts,omitzero"`
	// Filter: View filter. Set null explicitly to clear an existing filter.
	Filter json.RawMessage `json:"filter,omitzero"`
	// ViewID: ID of the Notion view to update.
	ViewID string `json:"view_id"`
	// Configuration: View presentation configuration.
	Configuration json.RawMessage `json:"configuration,omitzero"`
	// QuickFilters: Quick filters. Set null explicitly to clear all quick filters.
	QuickFilters json.RawMessage `json:"quick_filters,omitzero"`
}

// UpdateView executes NOTION_UPDATE_VIEW (Update Notion view).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateView(ctx context.Context, in UpdateViewParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ViewID) == "" {
		return ToolResult{}, nil, errors.New("notion: view_id is required")
	}
	return c.execute(ctx, SlugUpdateView, in)
}

// UpsertRowsParams holds input parameters for [Client.UpsertRows] (NOTION_UPSERT_ROW_DATABASE).
type UpsertRowsParams struct {
	// Items: Array of items to upsert.
	Items []json.RawMessage `json:"items"`
	// Options: Options controlling upsert behavior.
	Options json.RawMessage `json:"options,omitzero"`
	// DatabaseID: UUID of the Notion database (legacy).
	DatabaseID string `json:"database_id,omitzero"`
	// DataSourceID: UUID of the Notion data source (preferred).
	DataSourceID string `json:"data_source_id,omitzero"`
}

// UpsertRows executes NOTION_UPSERT_ROW_DATABASE (Upsert database rows).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpsertRows(ctx context.Context, in UpsertRowsParams) (ToolResult, *composio.Response, error) {
	if len(in.Items) == 0 {
		return ToolResult{}, nil, errors.New("notion: items is required")
	}
	return c.execute(ctx, SlugUpsertRows, in)
}

// WhoAmIParams holds input parameters for [Client.WhoAmI] (NOTION_WHO_AM_I).
type WhoAmIParams struct {
}

// WhoAmI executes NOTION_WHO_AM_I (Who Am I).
func (c *Client) WhoAmI(ctx context.Context, in WhoAmIParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugWhoAmI, in)
}
