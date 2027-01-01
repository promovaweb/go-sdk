package docsmcp

// OperationStatus classifies how an exported *docs.Client method is handled by docsmcp.
type OperationStatus string

const (
	// StatusExposed indicates the SDK method is exposed directly by an MCP tool.
	StatusExposed OperationStatus = "exposed"
	// StatusExcluded indicates the SDK method is intentionally not exposed as an MCP tool.
	StatusExcluded OperationStatus = "excluded"
)

// CatalogEntry records the MCP tool mapping or objective exclusion reason for
// one exported *docs.Client API or helper method.
type CatalogEntry struct {
	// SDKMethod is the qualified method name on *docs.Client (for example, "Client.GetDocument").
	SDKMethod string
	// Status is StatusExposed or StatusExcluded.
	Status OperationStatus
	// ToolName is the full prefixed MCP tool name when Status == StatusExposed.
	ToolName string
	// Group is the tool group name when Status == StatusExposed.
	Group string
	// Reason explains why the method is excluded when Status == StatusExcluded.
	Reason string
}

// OperationCatalog returns an exhaustive catalog covering every exported API
// and helper method on *docs.Client. Verified by mcptest.AssertCatalogContract.
func OperationCatalog() []CatalogEntry {
	return []CatalogEntry{
		// Default read-only tools.
		{SDKMethod: "Client.SearchDocuments", Status: StatusExposed, ToolName: "gdocs_search_documents", Group: "documents"},
		{SDKMethod: "Client.GetDocument", Status: StatusExposed, ToolName: "gdocs_get_document", Group: "documents"},
		{SDKMethod: "Client.GetDocumentPlaintext", Status: StatusExposed, ToolName: "gdocs_read_text", Group: "documents"},
		{SDKMethod: "Client.GetDocumentEndIndex", Status: StatusExposed, ToolName: "gdocs_get_end_index", Group: "documents"},
		{SDKMethod: "Client.GetDriveFileMetadata", Status: StatusExposed, ToolName: "gdocs_get_file_metadata", Group: "drive"},
		{SDKMethod: "Client.ListDrivePermissions", Status: StatusExposed, ToolName: "gdocs_list_permissions", Group: "drive"},
		{SDKMethod: "Client.GetSpreadsheetValues", Status: StatusExposed, ToolName: "gdocs_get_spreadsheet_values", Group: "sheets"},
		{SDKMethod: "Client.ListSpreadsheetCharts", Status: StatusExposed, ToolName: "gdocs_list_spreadsheet_charts", Group: "sheets"},

		// Optional write tools.
		{SDKMethod: "Client.CreateDocument", Status: StatusExposed, ToolName: "gdocs_create_document", Group: "write"},
		{SDKMethod: "Client.CreateDocumentMarkdown", Status: StatusExposed, ToolName: "gdocs_create_document", Group: "write"},
		{SDKMethod: "Client.CopyDocument", Status: StatusExposed, ToolName: "gdocs_copy_document", Group: "write"},
		{SDKMethod: "Client.InsertText", Status: StatusExposed, ToolName: "gdocs_insert_text", Group: "write"},
		{SDKMethod: "Client.ReplaceAllText", Status: StatusExposed, ToolName: "gdocs_replace_all_text", Group: "write"},
		{SDKMethod: "Client.CreateTab", Status: StatusExposed, ToolName: "gdocs_create_tab", Group: "write"},

		// Isolated overwrite tool (WithOverwrite).
		{SDKMethod: "Client.UpdateDocumentMarkdown", Status: StatusExposed, ToolName: "gdocs_update_document_markdown", Group: "overwrite"},

		// Isolated delete tools (WithDelete).
		{SDKMethod: "Client.DeleteContentRange", Status: StatusExposed, ToolName: "gdocs_delete_content_range", Group: "delete"},
		{SDKMethod: "Client.DeleteTab", Status: StatusExposed, ToolName: "gdocs_delete_tab", Group: "delete"},
		{SDKMethod: "Client.DeleteHeader", Status: StatusExposed, ToolName: "gdocs_delete_header", Group: "delete"},
		{SDKMethod: "Client.DeleteFooter", Status: StatusExposed, ToolName: "gdocs_delete_footer", Group: "delete"},

		// High-level helpers superseded by canonical MCP tools.
		{SDKMethod: "Client.ReadText", Status: StatusExcluded, Reason: "Covered by gdocs_read_text via GetDocumentPlaintext with strict ID verification and secret masking."},
		{SDKMethod: "Client.AppendText", Status: StatusExcluded, Reason: "Covered by gdocs_append_text via GetDocumentEndIndex + InsertText with preview confirmation."},
		{SDKMethod: "Client.CreateBlankDocument", Status: StatusExcluded, Reason: "Covered by gdocs_create_document without markdown."},
		{SDKMethod: "Client.CreateFromMarkdown", Status: StatusExcluded, Reason: "Covered by gdocs_create_document with markdown."},
		{SDKMethod: "Client.FillTemplate", Status: StatusExcluded, Reason: "Multi-step template copy + replace helper is covered explicitly by gdocs_copy_document and gdocs_replace_all_text."},

		// Arbitrary low-level batch and structural/formatting mutations (bypass safe per-action previews).
		{SDKMethod: "Client.UpdateDocument", Status: StatusExcluded, Reason: "Raw batchUpdate requests can perform arbitrary destructive edits without granular preview."},
		{SDKMethod: "Client.UpdateDocumentBatch", Status: StatusExcluded, Reason: "Raw batchUpdate requests can perform arbitrary destructive edits without granular preview."},
		{SDKMethod: "Client.UpdateDocumentSectionMarkdown", Status: StatusExcluded, Reason: "Section-level Markdown rewrite is superseded by isolated gdocs_update_document_markdown."},
		{SDKMethod: "Client.UpdateDocumentStyle", Status: StatusExcluded, Reason: "Page layout and margin styling is outside the curated text/document MCP profile."},
		{SDKMethod: "Client.UpdateTabProperties", Status: StatusExcluded, Reason: "Tab property styling/reordering is outside the curated MCP profile."},
		{SDKMethod: "Client.CreateHeader", Status: StatusExcluded, Reason: "Header creation is outside the curated body-editing MCP profile."},
		{SDKMethod: "Client.CreateFooter", Status: StatusExcluded, Reason: "Footer creation is outside the curated body-editing MCP profile."},
		{SDKMethod: "Client.CreateFootnote", Status: StatusExcluded, Reason: "Footnote insertion is outside the curated MCP profile."},
		{SDKMethod: "Client.CreateNamedRange", Status: StatusExcluded, Reason: "Named range management is an advanced API primitive outside the curated MCP profile."},
		{SDKMethod: "Client.DeleteNamedRange", Status: StatusExcluded, Reason: "Named range deletion is an advanced API primitive outside the curated MCP profile."},
		{SDKMethod: "Client.CreateParagraphBullets", Status: StatusExcluded, Reason: "Fine-grained paragraph formatting is outside the curated MCP profile."},
		{SDKMethod: "Client.DeleteParagraphBullets", Status: StatusExcluded, Reason: "Fine-grained paragraph formatting is outside the curated MCP profile."},
		{SDKMethod: "Client.InsertPageBreak", Status: StatusExcluded, Reason: "Layout formatting primitive outside the curated MCP profile."},

		// Table manipulation primitives.
		{SDKMethod: "Client.InsertTable", Status: StatusExcluded, Reason: "Index-based table layout manipulation is outside the curated MCP profile."},
		{SDKMethod: "Client.CreateAndPopulateTable", Status: StatusExcluded, Reason: "Table layout manipulation is outside the curated MCP profile."},
		{SDKMethod: "Client.InsertTableRow", Status: StatusExcluded, Reason: "Table row manipulation is outside the curated MCP profile."},
		{SDKMethod: "Client.InsertTableColumn", Status: StatusExcluded, Reason: "Table column manipulation is outside the curated MCP profile."},
		{SDKMethod: "Client.DeleteTableRow", Status: StatusExcluded, Reason: "Destructive table row deletion is outside the curated MCP profile."},
		{SDKMethod: "Client.DeleteTableColumn", Status: StatusExcluded, Reason: "Destructive table column deletion is outside the curated MCP profile."},
		{SDKMethod: "Client.InsertTextInTableCell", Status: StatusExcluded, Reason: "Cell-index table editing is outside the curated MCP profile."},
		{SDKMethod: "Client.UpdateTableRowStyle", Status: StatusExcluded, Reason: "Table row styling is outside the curated MCP profile."},
		{SDKMethod: "Client.UnmergeTableCells", Status: StatusExcluded, Reason: "Table cell layout manipulation is outside the curated MCP profile."},

		// External image/URL fetching, binary PDF export, and raw Drive file creation/upload.
		{SDKMethod: "Client.InsertInlineImage", Status: StatusExcluded, Reason: "Fetching remote image URLs from documents is excluded to prevent SSRF and external content injection."},
		{SDKMethod: "Client.InsertImageInTableCell", Status: StatusExcluded, Reason: "Fetching remote image URLs from documents is excluded to prevent SSRF and external content injection."},
		{SDKMethod: "Client.ReplaceImage", Status: StatusExcluded, Reason: "Fetching remote image URLs from documents is excluded to prevent SSRF and external content injection."},
		{SDKMethod: "Client.ExportDocumentPDF", Status: StatusExcluded, Reason: "Binary PDF export is outside the text-oriented MCP profile."},
		{SDKMethod: "Client.ExportPDF", Status: StatusExcluded, Reason: "Binary PDF export helper is outside the text-oriented MCP profile."},
		{SDKMethod: "Client.ExportPDFTo", Status: StatusExcluded, Reason: "Streaming binary PDF export to io.Writer is outside the MCP profile."},
		{SDKMethod: "Client.CreateDriveFile", Status: StatusExcluded, Reason: "Generic Drive file creation belongs to google-drive-composio-sdk-go/mcp."},
		{SDKMethod: "Client.UploadDriveFile", Status: StatusExcluded, Reason: "Binary Drive file upload belongs to google-drive-composio-sdk-go/mcp."},
	}
}
