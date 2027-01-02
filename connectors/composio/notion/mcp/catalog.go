package notionmcp

import (
	"slices"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// OperationStatus classifies whether an SDK operation is exposed as an MCP
// tool or intentionally excluded.
type OperationStatus string

const (
	// StatusExposed indicates the SDK method is exposed through an MCP tool.
	StatusExposed OperationStatus = "exposed"
	// StatusExcluded indicates the SDK method is intentionally not exposed via MCP.
	StatusExcluded OperationStatus = "excluded"
)

// CatalogEntry maps one exported *notion.Client SDK method to its MCP status.
type CatalogEntry struct {
	// SDKMethod is the qualified SDK method name (for example, "Client.Search").
	SDKMethod string
	// Status is StatusExposed or StatusExcluded.
	Status OperationStatus
	// ToolName is the MCP tool name when Status is StatusExposed.
	ToolName string
	// Group is the MCP tool group name when Status is StatusExposed.
	Group string
	// Permission is the required MCP permission level when Status is StatusExposed.
	Permission sdkmcp.Permission
	// Reason explains the classification, mandatory for StatusExcluded entries.
	Reason string
}

// OperationCatalog returns the exhaustive classification of every exported API
// and helper method on *notion.Client.
func OperationCatalog() []CatalogEntry {
	return slices.Clone(operationCatalog)
}

// operationCatalog is the canonical table backing OperationCatalog.
var operationCatalog = []CatalogEntry{
	// Default read-only profile.
	{SDKMethod: "Client.WhoAmI", Status: StatusExposed, ToolName: "notion_get_workspace_user", Group: "accounts", Permission: sdkmcp.PermissionRead, Reason: "Inspect the connected Notion integration identity."},
	{SDKMethod: "Client.Search", Status: StatusExposed, ToolName: "notion_search", Group: "search", Permission: sdkmcp.PermissionRead, Reason: "Search Notion pages and databases by title."},
	{SDKMethod: "Client.SearchPages", Status: StatusExposed, ToolName: "notion_search", Group: "search", Permission: sdkmcp.PermissionRead, Reason: "Underlying search operation invoked by notion_search."},
	{SDKMethod: "Client.RetrievePage", Status: StatusExposed, ToolName: "notion_get_page", Group: "pages", Permission: sdkmcp.PermissionRead, Reason: "Read verified page metadata and properties."},
	{SDKMethod: "Client.GetPageMarkdown", Status: StatusExposed, ToolName: "notion_get_page_markdown", Group: "pages", Permission: sdkmcp.PermissionRead, Reason: "Read full page Markdown content marked as Untrusted."},
	{SDKMethod: "Client.FetchBlockContents", Status: StatusExposed, ToolName: "notion_list_block_children", Group: "pages", Permission: sdkmcp.PermissionRead, Reason: "List child blocks of a page or block."},
	{SDKMethod: "Client.FetchDatabase", Status: StatusExposed, ToolName: "notion_get_database", Group: "databases", Permission: sdkmcp.PermissionRead, Reason: "Read verified database schema and metadata."},
	{SDKMethod: "Client.QueryDatabaseSimple", Status: StatusExposed, ToolName: "notion_query_database", Group: "databases", Permission: sdkmcp.PermissionRead, Reason: "Query database rows with structured filter and sort."},
	{SDKMethod: "Client.QueryDatabase", Status: StatusExposed, ToolName: "notion_query_database", Group: "databases", Permission: sdkmcp.PermissionRead, Reason: "Underlying unfiltered database query invoked by notion_query_database."},
	{SDKMethod: "Client.QueryDatabaseWithFilter", Status: StatusExposed, ToolName: "notion_query_database", Group: "databases", Permission: sdkmcp.PermissionRead, Reason: "Underlying filtered database query invoked by notion_query_database."},
	{SDKMethod: "Client.FetchComments", Status: StatusExposed, ToolName: "notion_list_comments", Group: "comments", Permission: sdkmcp.PermissionRead, Reason: "List comments on a page or block."},
	{SDKMethod: "Client.ListUsers", Status: StatusExposed, ToolName: "notion_list_users", Group: "accounts", Permission: sdkmcp.PermissionRead, Reason: "List workspace users with Untrusted names."},

	// Optional write group (confirmation required; cannot archive or publish to web).
	{SDKMethod: "Client.CreateMarkdownPage", Status: StatusExposed, ToolName: "notion_create_page", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Create a Notion page with Markdown under confirmation."},
	{SDKMethod: "Client.CreatePage", Status: StatusExposed, ToolName: "notion_create_page", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Underlying page creation invoked by notion_create_page."},
	{SDKMethod: "Client.AppendContent", Status: StatusExposed, ToolName: "notion_append_content", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Append plain text paragraphs to a verified page."},
	{SDKMethod: "Client.AppendTextBlocks", Status: StatusExposed, ToolName: "notion_append_content", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Underlying block append invoked by notion_append_content."},
	{SDKMethod: "Client.UpdatePageMarkdown", Status: StatusExposed, ToolName: "notion_update_page_markdown", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Replace page Markdown showing verified title and full content."},
	{SDKMethod: "Client.CreateDatabaseItem", Status: StatusExposed, ToolName: "notion_create_database_item", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Create a new row in a verified database."},
	{SDKMethod: "Client.InsertRow", Status: StatusExposed, ToolName: "notion_create_database_item", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Underlying row insertion invoked by notion_create_database_item."},
	{SDKMethod: "Client.CreateComment", Status: StatusExposed, ToolName: "notion_create_comment", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Create a comment on a verified page or discussion."},
	{SDKMethod: "Client.DuplicatePage", Status: StatusExposed, ToolName: "notion_duplicate_page", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Duplicate a verified page under confirmation."},
	{SDKMethod: "Client.MovePage", Status: StatusExposed, ToolName: "notion_move_page", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Move a verified page to a new parent under confirmation."},

	// Isolated archive group (disabled by default; requires WithArchive).
	{SDKMethod: "Client.ArchivePage", Status: StatusExposed, ToolName: "notion_archive_page", Group: "archive", Permission: sdkmcp.PermissionDelete, Reason: "Archive or restore a verified page in the isolated archive group."},
	{SDKMethod: "Client.DeleteBlock", Status: StatusExposed, ToolName: "notion_delete_block", Group: "archive", Permission: sdkmcp.PermissionDelete, Reason: "Delete (archive) a verified block in the isolated archive group."},
	{SDKMethod: "Client.FetchBlockMetadata", Status: StatusExposed, ToolName: "notion_delete_block", Group: "archive", Permission: sdkmcp.PermissionDelete, Reason: "Reads verified block metadata for delete_block confirmation preview."},

	// Excluded: Low-level block builders & bulk replacement (superseded by create_page / append_content / update_page_markdown).
	{SDKMethod: "Client.AddMultiplePageContent", Status: StatusExcluded, Reason: "Low-level multi-block JSON builder superseded by notion_append_content and notion_create_page."},
	{SDKMethod: "Client.AddPageContent", Status: StatusExcluded, Reason: "Low-level single-block JSON builder superseded by notion_append_content."},
	{SDKMethod: "Client.AppendBlockChildren", Status: StatusExcluded, Reason: "Raw block children JSON primitive superseded by notion_append_content."},
	{SDKMethod: "Client.AppendCodeBlocks", Status: StatusExcluded, Reason: "Specialized block primitive superseded by Markdown in notion_create_page and notion_update_page_markdown."},
	{SDKMethod: "Client.AppendLayoutBlocks", Status: StatusExcluded, Reason: "Specialized layout block primitive outside conversational workflows."},
	{SDKMethod: "Client.AppendMediaBlocks", Status: StatusExcluded, Reason: "External media block URLs are excluded to prevent arbitrary remote URL embedding."},
	{SDKMethod: "Client.AppendTableBlocks", Status: StatusExcluded, Reason: "Specialized table block primitive superseded by Markdown in notion_create_page and notion_update_page_markdown."},
	{SDKMethod: "Client.AppendTaskBlocks", Status: StatusExcluded, Reason: "Specialized task block primitive superseded by Markdown in notion_create_page and notion_update_page_markdown."},
	{SDKMethod: "Client.ReplacePageContent", Status: StatusExcluded, Reason: "Destructive raw block-tree replacement can silently archive existing blocks; superseded by notion_update_page_markdown."},
	{SDKMethod: "Client.UpdateBlock", Status: StatusExcluded, Reason: "Low-level raw block JSON mutation superseded by notion_update_page_markdown."},

	// Excluded: Page/row mutations that can archive or alter raw schemas/properties without isolated group checks.
	{SDKMethod: "Client.UpdatePage", Status: StatusExcluded, Reason: "Raw UpdatePage accepts archived/cover/property JSON that could bypass the isolated archive group."},
	{SDKMethod: "Client.UpdateRow", Status: StatusExcluded, Reason: "Raw UpdateRow accepts delete_row/cover JSON that could bypass the isolated archive group."},
	{SDKMethod: "Client.UpsertRows", Status: StatusExcluded, Reason: "Bulk row upsert mutates multiple rows without per-item confirmation."},
	{SDKMethod: "Client.InsertRowFromNL", Status: StatusExcluded, Reason: "Non-deterministic natural-language row parser is unsuitable for auditable confirmation previews."},
	{SDKMethod: "Client.CreateDatabase", Status: StatusExcluded, Reason: "Creating database schemas belongs to workspace modeling rather than assistant triage."},
	{SDKMethod: "Client.UpdateDatabaseSchema", Status: StatusExcluded, Reason: "Altering database schema columns can break existing views and automations."},

	// Excluded: File uploads (binary/external transfer outside bounded conversational scope).
	{SDKMethod: "Client.CreateFileUpload", Status: StatusExcluded, Reason: "File upload pipeline is excluded to avoid unbounded binary transfers."},
	{SDKMethod: "Client.SendFileUpload", Status: StatusExcluded, Reason: "File upload pipeline is excluded to avoid unbounded binary transfers."},
	{SDKMethod: "Client.CompleteFileUpload", Status: StatusExcluded, Reason: "File upload pipeline is excluded to avoid unbounded binary transfers."},
	{SDKMethod: "Client.ListFileUploads", Status: StatusExcluded, Reason: "File upload pipeline is excluded from assistant workflows."},
	{SDKMethod: "Client.RetrieveFileUpload", Status: StatusExcluded, Reason: "File upload pipeline is excluded from assistant workflows."},

	// Excluded: Views, view queries, plugins, templates, and redundant/low-level read endpoints.
	{SDKMethod: "Client.CreateView", Status: StatusExcluded, Reason: "Database view administration is outside assistant read/write scope."},
	{SDKMethod: "Client.UpdateView", Status: StatusExcluded, Reason: "Database view administration is outside assistant read/write scope."},
	{SDKMethod: "Client.DeleteView", Status: StatusExcluded, Reason: "Deleting database views is an administrative action outside assistant scope."},
	{SDKMethod: "Client.ListViews", Status: StatusExcluded, Reason: "Database view inspection is superseded by notion_get_database and notion_query_database."},
	{SDKMethod: "Client.RetrieveView", Status: StatusExcluded, Reason: "Database view inspection is superseded by notion_get_database."},
	{SDKMethod: "Client.CreateViewQuery", Status: StatusExcluded, Reason: "Stateful view query lifecycle is superseded by stateless notion_query_database."},
	{SDKMethod: "Client.GetViewQueryResults", Status: StatusExcluded, Reason: "Stateful view query lifecycle is superseded by stateless notion_query_database."},
	{SDKMethod: "Client.DeleteViewQuery", Status: StatusExcluded, Reason: "Stateful view query lifecycle is superseded by stateless notion_query_database."},
	{SDKMethod: "Client.GetPlugin", Status: StatusExcluded, Reason: "Workspace plugin administration is outside assistant scope."},
	{SDKMethod: "Client.ListPlugins", Status: StatusExcluded, Reason: "Workspace plugin administration is outside assistant scope."},
	{SDKMethod: "Client.ListDataSourceTemplates", Status: StatusExcluded, Reason: "Data source templates are outside core search/read/query workflows."},
	{SDKMethod: "Client.QueryDataSource", Status: StatusExcluded, Reason: "Low-level data source query superseded by notion_query_database."},
	{SDKMethod: "Client.FetchAllBlockContents", Status: StatusExcluded, Reason: "Unbounded recursive block tree fetch can exceed response size limits; use paginated notion_list_block_children or notion_get_page_markdown."},
	{SDKMethod: "Client.FetchData", Status: StatusExcluded, Reason: "Deprecated generic fetch superseded by notion_search."},
	{SDKMethod: "Client.FetchRow", Status: StatusExcluded, Reason: "Superseded by notion_get_page."},
	{SDKMethod: "Client.GetPageProperty", Status: StatusExcluded, Reason: "Granular property pagination superseded by notion_get_page."},
	{SDKMethod: "Client.RetrieveDatabaseProperty", Status: StatusExcluded, Reason: "Superseded by notion_get_database."},
	{SDKMethod: "Client.RetrieveComment", Status: StatusExcluded, Reason: "Superseded by notion_list_comments."},
	{SDKMethod: "Client.UpdateComment", Status: StatusExcluded, Reason: "Editing existing comments is excluded to preserve workspace discussion audit trails."},
	{SDKMethod: "Client.GetAboutUser", Status: StatusExcluded, Reason: "Individual user lookup superseded by notion_list_users."},
	{SDKMethod: "Client.GetAboutMe", Status: StatusExcluded, Reason: "Deprecated in the Composio Notion toolkit; superseded by notion_get_workspace_user (WhoAmI)."},
}
