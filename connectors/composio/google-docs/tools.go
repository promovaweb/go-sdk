package docs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Google Docs toolkit.
const (
	// SlugCopyDocument is the Composio tool slug for Copy Google Document.
	SlugCopyDocument = "GOOGLEDOCS_COPY_DOCUMENT"
	// SlugCreateAndPopulateTable is the Composio tool slug for Create and Populate Table in Google Doc.
	SlugCreateAndPopulateTable = "GOOGLEDOCS_CREATE_AND_POPULATE_TABLE"
	// SlugCreateBlankDocument is the Composio tool slug for Create blank document (Deprecated).
	SlugCreateBlankDocument = "GOOGLEDOCS_CREATE_DOCUMENT2"
	// SlugCreateDocument is the Composio tool slug for Create a document.
	SlugCreateDocument = "GOOGLEDOCS_CREATE_DOCUMENT"
	// SlugCreateDocumentMarkdown is the Composio tool slug for Create Document Markdown.
	SlugCreateDocumentMarkdown = "GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN"
	// SlugCreateDriveFile is the Composio tool slug for Create Drive File.
	SlugCreateDriveFile = "GOOGLEDOCS_CREATE_DRIVE_FILE"
	// SlugCreateFooter is the Composio tool slug for Create Footer.
	SlugCreateFooter = "GOOGLEDOCS_CREATE_FOOTER"
	// SlugCreateFootnote is the Composio tool slug for Create Footnote.
	SlugCreateFootnote = "GOOGLEDOCS_CREATE_FOOTNOTE"
	// SlugCreateHeader is the Composio tool slug for Create Header.
	SlugCreateHeader = "GOOGLEDOCS_CREATE_HEADER"
	// SlugCreateNamedRange is the Composio tool slug for Create Named Range.
	SlugCreateNamedRange = "GOOGLEDOCS_CREATE_NAMED_RANGE"
	// SlugCreateParagraphBullets is the Composio tool slug for Create Paragraph Bullets.
	SlugCreateParagraphBullets = "GOOGLEDOCS_CREATE_PARAGRAPH_BULLETS"
	// SlugCreateTab is the Composio tool slug for Create Document Tab.
	SlugCreateTab = "GOOGLEDOCS_CREATE_TAB"
	// SlugDeleteContentRange is the Composio tool slug for Delete Content Range in Document.
	SlugDeleteContentRange = "GOOGLEDOCS_DELETE_CONTENT_RANGE"
	// SlugDeleteFooter is the Composio tool slug for Delete Footer.
	SlugDeleteFooter = "GOOGLEDOCS_DELETE_FOOTER"
	// SlugDeleteHeader is the Composio tool slug for Delete Header.
	SlugDeleteHeader = "GOOGLEDOCS_DELETE_HEADER"
	// SlugDeleteNamedRange is the Composio tool slug for Delete Named Range.
	SlugDeleteNamedRange = "GOOGLEDOCS_DELETE_NAMED_RANGE"
	// SlugDeleteParagraphBullets is the Composio tool slug for Delete Paragraph Bullets.
	SlugDeleteParagraphBullets = "GOOGLEDOCS_DELETE_PARAGRAPH_BULLETS"
	// SlugDeleteTab is the Composio tool slug for Delete Tab.
	SlugDeleteTab = "GOOGLEDOCS_DELETE_TAB"
	// SlugDeleteTableColumn is the Composio tool slug for Delete Table Column.
	SlugDeleteTableColumn = "GOOGLEDOCS_DELETE_TABLE_COLUMN"
	// SlugDeleteTableRow is the Composio tool slug for Delete Table Row.
	SlugDeleteTableRow = "GOOGLEDOCS_DELETE_TABLE_ROW"
	// SlugExportDocumentPDF is the Composio tool slug for Export Google Doc as PDF.
	SlugExportDocumentPDF = "GOOGLEDOCS_EXPORT_DOCUMENT_AS_PDF"
	// SlugGetDocument is the Composio tool slug for Get document by id.
	SlugGetDocument = "GOOGLEDOCS_GET_DOCUMENT_BY_ID"
	// SlugGetDocumentEndIndex is the Composio tool slug for Get Document End Index.
	SlugGetDocumentEndIndex = "GOOGLEDOCS_GET_DOCUMENT_END_INDEX"
	// SlugGetDocumentPlaintext is the Composio tool slug for Get document plain text.
	SlugGetDocumentPlaintext = "GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT"
	// SlugGetDriveFileMetadata is the Composio tool slug for Get Drive File Metadata.
	SlugGetDriveFileMetadata = "GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA"
	// SlugGetSpreadsheetValues is the Composio tool slug for Get Spreadsheet Values.
	SlugGetSpreadsheetValues = "GOOGLEDOCS_GET_DOCS_SPREADSHEET_VALUES"
	// SlugInsertImageInTableCell is the Composio tool slug for Insert Image in Table Cell.
	SlugInsertImageInTableCell = "GOOGLEDOCS_INSERT_IMAGE_IN_TABLE_CELL"
	// SlugInsertInlineImage is the Composio tool slug for Insert Inline Image.
	SlugInsertInlineImage = "GOOGLEDOCS_INSERT_INLINE_IMAGE"
	// SlugInsertPageBreak is the Composio tool slug for Insert Page Break.
	SlugInsertPageBreak = "GOOGLEDOCS_INSERT_PAGE_BREAK"
	// SlugInsertTable is the Composio tool slug for Insert Table in Google Doc.
	SlugInsertTable = "GOOGLEDOCS_INSERT_TABLE_ACTION"
	// SlugInsertTableColumn is the Composio tool slug for Insert Table Column.
	SlugInsertTableColumn = "GOOGLEDOCS_INSERT_TABLE_COLUMN"
	// SlugInsertTableRow is the Composio tool slug for Insert Table Row.
	SlugInsertTableRow = "GOOGLEDOCS_INSERT_TABLE_ROW"
	// SlugInsertText is the Composio tool slug for Insert Text into Document.
	SlugInsertText = "GOOGLEDOCS_INSERT_TEXT_ACTION"
	// SlugInsertTextInTableCell is the Composio tool slug for Insert Text in Table Cell.
	SlugInsertTextInTableCell = "GOOGLEDOCS_INSERT_TEXT_IN_TABLE_CELL"
	// SlugListDrivePermissions is the Composio tool slug for List Drive Item Permissions.
	SlugListDrivePermissions = "GOOGLEDOCS_LIST_DRIVE_ITEM_PERMISSIONS"
	// SlugListSpreadsheetCharts is the Composio tool slug for Get Charts from Spreadsheet.
	SlugListSpreadsheetCharts = "GOOGLEDOCS_LIST_SPREADSHEET_CHARTS"
	// SlugReplaceAllText is the Composio tool slug for Replace All Text in Document.
	SlugReplaceAllText = "GOOGLEDOCS_REPLACE_ALL_TEXT"
	// SlugReplaceImage is the Composio tool slug for Replace Image in Document.
	SlugReplaceImage = "GOOGLEDOCS_REPLACE_IMAGE"
	// SlugSearchDocuments is the Composio tool slug for Search Documents.
	SlugSearchDocuments = "GOOGLEDOCS_SEARCH_DOCUMENTS"
	// SlugUnmergeTableCells is the Composio tool slug for Unmerge Table Cells.
	SlugUnmergeTableCells = "GOOGLEDOCS_UNMERGE_TABLE_CELLS"
	// SlugUpdateDocument is the Composio tool slug for Update existing document.
	SlugUpdateDocument = "GOOGLEDOCS_UPDATE_EXISTING_DOCUMENT"
	// SlugUpdateDocumentBatch is the Composio tool slug for Update Document Batch (Deprecated).
	SlugUpdateDocumentBatch = "GOOGLEDOCS_UPDATE_DOCUMENT_BATCH"
	// SlugUpdateDocumentMarkdown is the Composio tool slug for Update Document Markdown.
	SlugUpdateDocumentMarkdown = "GOOGLEDOCS_UPDATE_DOCUMENT_MARKDOWN"
	// SlugUpdateDocumentSectionMarkdown is the Composio tool slug for Update Document Section Markdown.
	SlugUpdateDocumentSectionMarkdown = "GOOGLEDOCS_UPDATE_DOCUMENT_SECTION_MARKDOWN"
	// SlugUpdateDocumentStyle is the Composio tool slug for Update Document Style.
	SlugUpdateDocumentStyle = "GOOGLEDOCS_UPDATE_DOCUMENT_STYLE"
	// SlugUpdateTabProperties is the Composio tool slug for Update Tab Properties.
	SlugUpdateTabProperties = "GOOGLEDOCS_UPDATE_TAB_PROPERTIES"
	// SlugUpdateTableRowStyle is the Composio tool slug for Update Table Row Style.
	SlugUpdateTableRowStyle = "GOOGLEDOCS_UPDATE_TABLE_ROW_STYLE"
	// SlugUploadDriveFile is the Composio tool slug for Upload Drive File.
	SlugUploadDriveFile = "GOOGLEDOCS_UPLOAD_DRIVE_FILE"
)

// CopyDocumentParams holds input parameters for [Client.CopyDocument] (GOOGLEDOCS_COPY_DOCUMENT).
type CopyDocumentParams struct {
	// Title: The title for the new copied document.
	Title string `json:"title,omitzero"`
	// DocumentID: The ID of the Google Document to be copied.
	DocumentID string `json:"document_id"`
	// IncludeSharedDrives: Whether to support copying documents from shared drives.
	IncludeSharedDrives *bool `json:"include_shared_drives,omitzero"`
}

// CopyDocument executes GOOGLEDOCS_COPY_DOCUMENT (Copy Google Document).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CopyDocument(ctx context.Context, in CopyDocumentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugCopyDocument, in)
}

// CreateAndPopulateTableParams holds input parameters for [Client.CreateAndPopulateTable] (GOOGLEDOCS_CREATE_AND_POPULATE_TABLE).
type CreateAndPopulateTableParams struct {
	// Rows: The number of rows in the table.
	Rows int64 `json:"rows"`
	// Index: The zero-based index where the table will be inserted, in UTF-16 code units.
	Index *int64 `json:"index,omitzero"`
	// TabID: The tab that the location is in.
	TabID string `json:"tabId,omitzero"`
	// Columns: The number of columns in the table.
	Columns int64 `json:"columns"`
	// CellData: A 2D array (list of lists) containing the text content for each cell.
	CellData [][]any `json:"cellData"`
	// SegmentID: The ID of the header, footer or footnote the location is in.
	SegmentID string `json:"segmentId,omitzero"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"documentId"`
	// InsertAtEndOfSegment: If true, inserts the table at the end of the segment (document body, header, or footer specified by segment_id).
	InsertAtEndOfSegment *bool `json:"insertAtEndOfSegment,omitzero"`
}

// CreateAndPopulateTable executes GOOGLEDOCS_CREATE_AND_POPULATE_TABLE (Create and Populate Table in Google Doc).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAndPopulateTable(ctx context.Context, in CreateAndPopulateTableParams) (ToolResult, *composio.Response, error) {
	if in.CellData == nil {
		return ToolResult{}, nil, errors.New("docs: cellData is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: documentId is required")
	}
	return c.execute(ctx, SlugCreateAndPopulateTable, in)
}

// CreateBlankDocumentParams holds input parameters for [Client.CreateBlankDocument] (GOOGLEDOCS_CREATE_DOCUMENT2).
type CreateBlankDocumentParams struct {
	// Title: The title of the document to create.
	Title string `json:"title"`
}

// CreateBlankDocument executes GOOGLEDOCS_CREATE_DOCUMENT2 (Create blank document (Deprecated)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Google Docs toolkit documentation. Prefer [Client.CreateDocument].
func (c *Client) CreateBlankDocument(ctx context.Context, in CreateBlankDocumentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("docs: title is required")
	}
	return c.execute(ctx, SlugCreateBlankDocument, in)
}

// CreateDocumentParams holds input parameters for [Client.CreateDocument] (GOOGLEDOCS_CREATE_DOCUMENT).
type CreateDocumentParams struct {
	// Text: Optional initial text content to insert at the beginning of the new document.
	Text string `json:"text,omitzero"`
	// Title: Title for the new document, used as its filename in Google Drive.
	Title string `json:"title"`
}

// CreateDocument executes GOOGLEDOCS_CREATE_DOCUMENT (Create a document).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateDocument(ctx context.Context, in CreateDocumentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("docs: title is required")
	}
	return c.execute(ctx, SlugCreateDocument, in)
}

// CreateDocumentMarkdownParams holds input parameters for [Client.CreateDocumentMarkdown] (GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN).
type CreateDocumentMarkdownParams struct {
	// Title: The title for the new Google Docs document.
	Title string `json:"title"`
	// ImageAssets: Optional uploaded images that Markdown can reference by name.
	ImageAssets []json.RawMessage `json:"image_assets,omitzero"`
	// MarkdownText: The initial content for the document, formatted as Markdown.
	MarkdownText string `json:"markdown_text,omitzero"`
}

// CreateDocumentMarkdown executes GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN (Create Document Markdown).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateDocumentMarkdown(ctx context.Context, in CreateDocumentMarkdownParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("docs: title is required")
	}
	return c.execute(ctx, SlugCreateDocumentMarkdown, in)
}

// CreateDriveFileParams holds input parameters for [Client.CreateDriveFile] (GOOGLEDOCS_CREATE_DRIVE_FILE).
type CreateDriveFileParams struct {
	// Name: Name of the Drive item.
	Name string `json:"name,omitzero"`
	// Fields: Drive partial-response field selector.
	Fields string `json:"fields,omitzero"`
	// Starred: Whether the item is starred.
	Starred *bool `json:"starred,omitzero"`
	// MIMEType: Drive MIME type, such as application/vnd.google-apps.folder.
	MIMEType string `json:"mime_type,omitzero"`
	// Properties: Public custom properties.
	Properties json.RawMessage `json:"properties,omitzero"`
	// Description: File description.
	Description string `json:"description,omitzero"`
	// AppProperties: Private app custom properties.
	AppProperties json.RawMessage `json:"app_properties,omitzero"`
	// ParentFolderID: Parent Drive folder ID.
	ParentFolderID string `json:"parent_folder_id,omitzero"`
	// ShortcutTargetID: Target ID when creating a Drive shortcut.
	ShortcutTargetID string `json:"shortcut_target_id,omitzero"`
	// SupportsAllDrives: Support My Drive and shared drives.
	SupportsAllDrives *bool `json:"supports_all_drives,omitzero"`
}

// CreateDriveFile executes GOOGLEDOCS_CREATE_DRIVE_FILE (Create Drive File).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateDriveFile(ctx context.Context, in CreateDriveFileParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateDriveFile, in)
}

// CreateFooterParams holds input parameters for [Client.CreateFooter] (GOOGLEDOCS_CREATE_FOOTER).
type CreateFooterParams struct {
	// Type: The type of footer to create.
	Type string `json:"type"`
	// DocumentID: The ID of the document to create the footer in.
	DocumentID string `json:"document_id"`
	// SectionBreakLocation: The location of the SectionBreak immediately preceding the section whose SectionStyle this footer should belong to.
	SectionBreakLocation json.RawMessage `json:"section_break_location,omitzero"`
}

// CreateFooter executes GOOGLEDOCS_CREATE_FOOTER (Create Footer).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateFooter(ctx context.Context, in CreateFooterParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Type) == "" {
		return ToolResult{}, nil, errors.New("docs: type is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugCreateFooter, in)
}

// CreateFootnoteParams holds input parameters for [Client.CreateFootnote] (GOOGLEDOCS_CREATE_FOOTNOTE).
type CreateFootnoteParams struct {
	// Location: Inserts the footnote reference at a specific index in the document.
	Location json.RawMessage `json:"location,omitzero"`
	// DocumentID: The ID of the document to create the footnote in.
	DocumentID string `json:"documentId"`
	// EndOfSegmentLocation: Inserts the footnote reference at the end of the document body.
	EndOfSegmentLocation json.RawMessage `json:"endOfSegmentLocation,omitzero"`
}

// CreateFootnote executes GOOGLEDOCS_CREATE_FOOTNOTE (Create Footnote).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateFootnote(ctx context.Context, in CreateFootnoteParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: documentId is required")
	}
	return c.execute(ctx, SlugCreateFootnote, in)
}

// CreateHeaderParams holds input parameters for [Client.CreateHeader] (GOOGLEDOCS_CREATE_HEADER).
type CreateHeaderParams struct {
	// Text: Optional text content to add to the header after creation.
	Text string `json:"text,omitzero"`
	// Type: The type of header to create.
	Type string `json:"type,omitzero"`
	// DocumentID: The ID of the document to create the header in.
	DocumentID string `json:"documentId"`
	// SectionBreakLocation: The location of the SectionBreak which begins the section this header should belong to.
	SectionBreakLocation json.RawMessage `json:"sectionBreakLocation,omitzero"`
}

// CreateHeader executes GOOGLEDOCS_CREATE_HEADER (Create Header).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateHeader(ctx context.Context, in CreateHeaderParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: documentId is required")
	}
	return c.execute(ctx, SlugCreateHeader, in)
}

// CreateNamedRangeParams holds input parameters for [Client.CreateNamedRange] (GOOGLEDOCS_CREATE_NAMED_RANGE).
type CreateNamedRangeParams struct {
	// Name: The name for the new named range.
	Name string `json:"name"`
	// TabID: Optional. The ID of the document tab containing this range. When omitted, Google Docs applies the request to the first tab.
	TabID string `json:"tabId,omitzero"`
	// DocumentID: The ID of the document where the named range will be created.
	DocumentID string `json:"documentId"`
	// RangeEndIndex: The zero-based end index of the range.
	RangeEndIndex int64 `json:"rangeEndIndex"`
	// RangeSegmentID: Optional. The ID of the header, footer, or footnote. Empty for document body.
	RangeSegmentID string `json:"rangeSegmentId,omitzero"`
	// RangeStartIndex: The zero-based start index of the range.
	RangeStartIndex int64 `json:"rangeStartIndex"`
}

// CreateNamedRange executes GOOGLEDOCS_CREATE_NAMED_RANGE (Create Named Range).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateNamedRange(ctx context.Context, in CreateNamedRangeParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("docs: name is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: documentId is required")
	}
	return c.execute(ctx, SlugCreateNamedRange, in)
}

// CreateParagraphBulletsParams holds input parameters for [Client.CreateParagraphBullets] (GOOGLEDOCS_CREATE_PARAGRAPH_BULLETS).
type CreateParagraphBulletsParams struct {
	// TabID: Optional tab ID to apply to createParagraphBullets.range.tabId.
	TabID string `json:"tabId,omitzero"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"document_id"`
	// CreateParagraphBullets: The request body for creating paragraph bullets in the document.
	CreateParagraphBullets json.RawMessage `json:"createParagraphBullets"`
}

// CreateParagraphBullets executes GOOGLEDOCS_CREATE_PARAGRAPH_BULLETS (Create Paragraph Bullets).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateParagraphBullets(ctx context.Context, in CreateParagraphBulletsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	if raw := bytes.TrimSpace(in.CreateParagraphBullets); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("docs: createParagraphBullets is required")
	}
	return c.execute(ctx, SlugCreateParagraphBullets, in)
}

// CreateTabParams holds input parameters for [Client.CreateTab] (GOOGLEDOCS_CREATE_TAB).
type CreateTabParams struct {
	// DocumentID: The unique identifier of the Google Docs document where the tab will be created.
	DocumentID string `json:"document_id"`
	// TabProperties: Properties of a tab to be created.
	TabProperties json.RawMessage `json:"tab_properties,omitzero"`
}

// CreateTab executes GOOGLEDOCS_CREATE_TAB (Create Document Tab).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateTab(ctx context.Context, in CreateTabParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugCreateTab, in)
}

// DeleteContentRangeParams holds input parameters for [Client.DeleteContentRange] (GOOGLEDOCS_DELETE_CONTENT_RANGE).
type DeleteContentRangeParams struct {
	// Range: The range of content to delete.
	Range json.RawMessage `json:"range"`
	// DocumentID: The ID of the document from which to delete content.
	DocumentID string `json:"document_id"`
}

// DeleteContentRange executes GOOGLEDOCS_DELETE_CONTENT_RANGE (Delete Content Range in Document).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteContentRange(ctx context.Context, in DeleteContentRangeParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Range); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("docs: range is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugDeleteContentRange, in)
}

// DeleteFooterParams holds input parameters for [Client.DeleteFooter] (GOOGLEDOCS_DELETE_FOOTER).
type DeleteFooterParams struct {
	// TabID: The tab that contains the footer to delete.
	TabID string `json:"tab_id,omitzero"`
	// FooterID: The ID of the footer to delete.
	FooterID string `json:"footer_id"`
	// DocumentID: The ID of the document to delete the footer from.
	DocumentID string `json:"document_id"`
}

// DeleteFooter executes GOOGLEDOCS_DELETE_FOOTER (Delete Footer).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteFooter(ctx context.Context, in DeleteFooterParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FooterID) == "" {
		return ToolResult{}, nil, errors.New("docs: footer_id is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugDeleteFooter, in)
}

// DeleteHeaderParams holds input parameters for [Client.DeleteHeader] (GOOGLEDOCS_DELETE_HEADER).
type DeleteHeaderParams struct {
	// TabID: The tab containing the header to delete.
	TabID string `json:"tab_id,omitzero"`
	// HeaderID: The ID of the header to delete.
	HeaderID string `json:"header_id"`
	// DocumentID: The ID of the document from which to delete the header.
	DocumentID string `json:"document_id"`
}

// DeleteHeader executes GOOGLEDOCS_DELETE_HEADER (Delete Header).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteHeader(ctx context.Context, in DeleteHeaderParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.HeaderID) == "" {
		return ToolResult{}, nil, errors.New("docs: header_id is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugDeleteHeader, in)
}

// DeleteNamedRangeParams holds input parameters for [Client.DeleteNamedRange] (GOOGLEDOCS_DELETE_NAMED_RANGE).
type DeleteNamedRangeParams struct {
	// DocumentID: The ID of the document.
	DocumentID string `json:"document_id"`
	// DeleteNamedRange: Specifies the named range to delete.
	DeleteNamedRange json.RawMessage `json:"deleteNamedRange"`
}

// DeleteNamedRange executes GOOGLEDOCS_DELETE_NAMED_RANGE (Delete Named Range).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteNamedRange(ctx context.Context, in DeleteNamedRangeParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	if raw := bytes.TrimSpace(in.DeleteNamedRange); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("docs: deleteNamedRange is required")
	}
	return c.execute(ctx, SlugDeleteNamedRange, in)
}

// DeleteParagraphBulletsParams holds input parameters for [Client.DeleteParagraphBullets] (GOOGLEDOCS_DELETE_PARAGRAPH_BULLETS).
type DeleteParagraphBulletsParams struct {
	// Range: The range of the document from which to delete paragraph bullets.
	Range json.RawMessage `json:"range"`
	// TabID: The ID of the tab the range is in.
	TabID string `json:"tab_id,omitzero"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"document_id"`
}

// DeleteParagraphBullets executes GOOGLEDOCS_DELETE_PARAGRAPH_BULLETS (Delete Paragraph Bullets).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeleteParagraphBullets(ctx context.Context, in DeleteParagraphBulletsParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Range); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("docs: range is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugDeleteParagraphBullets, in)
}

// DeleteTabParams holds input parameters for [Client.DeleteTab] (GOOGLEDOCS_DELETE_TAB).
type DeleteTabParams struct {
	// TabID: The ID of the tab to delete.
	TabID string `json:"tab_id"`
	// DocumentID: The ID of the document containing the tab to delete.
	DocumentID string `json:"document_id"`
}

// DeleteTab executes GOOGLEDOCS_DELETE_TAB (Delete Tab).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteTab(ctx context.Context, in DeleteTabParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TabID) == "" {
		return ToolResult{}, nil, errors.New("docs: tab_id is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugDeleteTab, in)
}

// DeleteTableColumnParams holds input parameters for [Client.DeleteTableColumn] (GOOGLEDOCS_DELETE_TABLE_COLUMN).
type DeleteTableColumnParams struct {
	// Requests: A list of requests to be applied to the document.
	Requests []json.RawMessage `json:"requests"`
	// DocumentID: The ID of the document to delete the table column from.
	DocumentID string `json:"document_id"`
}

// DeleteTableColumn executes GOOGLEDOCS_DELETE_TABLE_COLUMN (Delete Table Column).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteTableColumn(ctx context.Context, in DeleteTableColumnParams) (ToolResult, *composio.Response, error) {
	if len(in.Requests) == 0 {
		return ToolResult{}, nil, errors.New("docs: requests is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugDeleteTableColumn, in)
}

// DeleteTableRowParams holds input parameters for [Client.DeleteTableRow] (GOOGLEDOCS_DELETE_TABLE_ROW).
type DeleteTableRowParams struct {
	// DocumentID: The ID of the document.
	DocumentID string `json:"documentId"`
	// TableCellLocation: The reference table cell location from which the row will be deleted.
	TableCellLocation json.RawMessage `json:"tableCellLocation"`
}

// DeleteTableRow executes GOOGLEDOCS_DELETE_TABLE_ROW (Delete Table Row).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteTableRow(ctx context.Context, in DeleteTableRowParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: documentId is required")
	}
	if raw := bytes.TrimSpace(in.TableCellLocation); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("docs: tableCellLocation is required")
	}
	return c.execute(ctx, SlugDeleteTableRow, in)
}

// ExportDocumentPDFParams holds input parameters for [Client.ExportDocumentPDF] (GOOGLEDOCS_EXPORT_DOCUMENT_AS_PDF).
type ExportDocumentPDFParams struct {
	// FileID: The ID of the Google Docs file to export as PDF.
	FileID string `json:"file_id"`
	// Filename: Optional suggested filename for the exported PDF (e.g., 'report.pdf').
	Filename string `json:"filename,omitzero"`
}

// ExportDocumentPDF executes GOOGLEDOCS_EXPORT_DOCUMENT_AS_PDF (Export Google Doc as PDF).
func (c *Client) ExportDocumentPDF(ctx context.Context, in ExportDocumentPDFParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("docs: file_id is required")
	}
	return c.execute(ctx, SlugExportDocumentPDF, in)
}

// GetDocumentParams holds input parameters for [Client.GetDocument] (GOOGLEDOCS_GET_DOCUMENT_BY_ID).
type GetDocumentParams struct {
	// ID: The unique identifier for a native Google Docs document (typically a 44-character alphanumeric string).
	ID string `json:"id"`
	// IncludeTabsContent: When true, request includeTabsContent=true so the response includes document.tabs with content for all tabs.
	IncludeTabsContent *bool `json:"includeTabsContent,omitzero"`
}

// GetDocument executes GOOGLEDOCS_GET_DOCUMENT_BY_ID (Get document by id).
func (c *Client) GetDocument(ctx context.Context, in GetDocumentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("docs: id is required")
	}
	return c.execute(ctx, SlugGetDocument, in)
}

// GetDocumentEndIndexParams holds input parameters for [Client.GetDocumentEndIndex] (GOOGLEDOCS_GET_DOCUMENT_END_INDEX).
type GetDocumentEndIndexParams struct {
	// TabID: The ID of the document tab to get the end index from.
	TabID string `json:"tab_id,omitzero"`
	// SegmentID: The ID of the header, footer, or footnote segment to get the end index for.
	SegmentID string `json:"segment_id,omitzero"`
	// DocumentID: The ID of the document to retrieve the end index from.
	DocumentID string `json:"document_id"`
}

// GetDocumentEndIndex executes GOOGLEDOCS_GET_DOCUMENT_END_INDEX (Get Document End Index).
func (c *Client) GetDocumentEndIndex(ctx context.Context, in GetDocumentEndIndexParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugGetDocumentEndIndex, in)
}

// GetDocumentPlaintextParams holds input parameters for [Client.GetDocumentPlaintext] (GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT).
type GetDocumentPlaintextParams struct {
	// TabIDs: Optional tab IDs to include when include_tabs_content=true.
	TabIDs []string `json:"tab_ids,omitzero"`
	// DocumentID: The unique identifier for the Google Document.
	DocumentID string `json:"document_id"`
	// IncludeTables: Whether to include table content in the plain text output.
	IncludeTables *bool `json:"include_tables,omitzero"`
	// IncludeFooters: Whether to include footer text in the plain text output.
	IncludeFooters *bool `json:"include_footers,omitzero"`
	// IncludeHeaders: Whether to include header text in the plain text output.
	IncludeHeaders *bool `json:"include_headers,omitzero"`
	// IncludeFootnotes: Whether to include footnote text in the plain text output.
	IncludeFootnotes *bool `json:"include_footnotes,omitzero"`
	// TableRowDelimiter: The delimiter to use between table rows (default: newline character).
	TableRowDelimiter string `json:"table_row_delimiter,omitzero"`
	// IncludeTabsContent: When true, fetch the document using includeTabsContent=true query parameter to render all tabs.
	IncludeTabsContent *bool `json:"include_tabs_content,omitzero"`
	// TableCellDelimiter: The delimiter to use between table cells (default: tab character).
	TableCellDelimiter string `json:"table_cell_delimiter,omitzero"`
}

// GetDocumentPlaintext executes GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT (Get document plain text).
func (c *Client) GetDocumentPlaintext(ctx context.Context, in GetDocumentPlaintextParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugGetDocumentPlaintext, in)
}

// GetDriveFileMetadataParams holds input parameters for [Client.GetDriveFileMetadata] (GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA).
type GetDriveFileMetadataParams struct {
	// Fields: Drive partial-response field selector.
	Fields string `json:"fields,omitzero"`
	// FileID: Opaque Google Drive file ID.
	FileID string `json:"fileId"`
	// IncludeLabels: Comma-separated label IDs to include in labelInfo.
	IncludeLabels string `json:"includeLabels,omitzero"`
	// SupportsAllDrives: Whether the request supports files in My Drive and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// IncludePermissionsForView: Include permissions for the published view.
	IncludePermissionsForView string `json:"includePermissionsForView,omitzero"`
}

// GetDriveFileMetadata executes GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA (Get Drive File Metadata).
func (c *Client) GetDriveFileMetadata(ctx context.Context, in GetDriveFileMetadataParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("docs: fileId is required")
	}
	return c.execute(ctx, SlugGetDriveFileMetadata, in)
}

// GetSpreadsheetValuesParams holds input parameters for [Client.GetSpreadsheetValues] (GOOGLEDOCS_GET_DOCS_SPREADSHEET_VALUES).
type GetSpreadsheetValuesParams struct {
	// Range: An A1 or R1C1 notation range to read, including a sheet name when needed, such as 'Sheet1!A1:D100'.
	Range string `json:"range"`
	// SpreadsheetID: The Google Sheets spreadsheet ID from the spreadsheet URL.
	SpreadsheetID string `json:"spreadsheet_id"`
	// MajorDimension: Whether the outer values array represents rows or columns.
	MajorDimension string `json:"major_dimension,omitzero"`
	// ValueRenderOption: How cell values are represented in the response.
	ValueRenderOption string `json:"value_render_option,omitzero"`
	// DateTimeRenderOption: How dates, times, and durations are represented when value_render_option is UNFORMATTED_VALUE.
	DateTimeRenderOption string `json:"date_time_render_option,omitzero"`
}

// GetSpreadsheetValues executes GOOGLEDOCS_GET_DOCS_SPREADSHEET_VALUES (Get Spreadsheet Values).
func (c *Client) GetSpreadsheetValues(ctx context.Context, in GetSpreadsheetValuesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Range) == "" {
		return ToolResult{}, nil, errors.New("docs: range is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("docs: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugGetSpreadsheetValues, in)
}

// InsertImageInTableCellParams holds input parameters for [Client.InsertImageInTableCell] (GOOGLEDOCS_INSERT_IMAGE_IN_TABLE_CELL).
type InsertImageInTableCellParams struct {
	// URI: The URI of the image to insert.
	URI string `json:"uri"`
	// DocumentID: The ID of the document containing the table.
	DocumentID string `json:"document_id"`
	// ObjectSize: The size of the image.
	ObjectSize json.RawMessage `json:"object_size,omitzero"`
	// CellContentIndex: The zero-based offset within the table cell's content where the image should be inserted.
	CellContentIndex *int64 `json:"cell_content_index,omitzero"`
	// TableCellLocation: The location of the table cell where the image should be inserted.
	TableCellLocation json.RawMessage `json:"table_cell_location"`
}

// InsertImageInTableCell executes GOOGLEDOCS_INSERT_IMAGE_IN_TABLE_CELL (Insert Image in Table Cell).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertImageInTableCell(ctx context.Context, in InsertImageInTableCellParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.URI) == "" {
		return ToolResult{}, nil, errors.New("docs: uri is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	if raw := bytes.TrimSpace(in.TableCellLocation); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("docs: table_cell_location is required")
	}
	return c.execute(ctx, SlugInsertImageInTableCell, in)
}

// InsertInlineImageParams holds input parameters for [Client.InsertInlineImage] (GOOGLEDOCS_INSERT_INLINE_IMAGE).
type InsertInlineImageParams struct {
	// URI: The URI of the image.
	URI string `json:"uri"`
	// Location: The location in the document to insert the image.
	Location json.RawMessage `json:"location"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"documentId"`
	// ObjectSize: The size of the image.
	ObjectSize json.RawMessage `json:"objectSize,omitzero"`
}

// InsertInlineImage executes GOOGLEDOCS_INSERT_INLINE_IMAGE (Insert Inline Image).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertInlineImage(ctx context.Context, in InsertInlineImageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.URI) == "" {
		return ToolResult{}, nil, errors.New("docs: uri is required")
	}
	if raw := bytes.TrimSpace(in.Location); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("docs: location is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: documentId is required")
	}
	return c.execute(ctx, SlugInsertInlineImage, in)
}

// InsertPageBreakParams holds input parameters for [Client.InsertPageBreak] (GOOGLEDOCS_INSERT_PAGE_BREAK).
type InsertPageBreakParams struct {
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"documentId"`
	// InsertPageBreak: The details for the insertPageBreak request.
	InsertPageBreak string `json:"insertPageBreak"`
}

// InsertPageBreak executes GOOGLEDOCS_INSERT_PAGE_BREAK (Insert Page Break).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertPageBreak(ctx context.Context, in InsertPageBreakParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: documentId is required")
	}
	if strings.TrimSpace(in.InsertPageBreak) == "" {
		return ToolResult{}, nil, errors.New("docs: insertPageBreak is required")
	}
	return c.execute(ctx, SlugInsertPageBreak, in)
}

// InsertTableParams holds input parameters for [Client.InsertTable] (GOOGLEDOCS_INSERT_TABLE_ACTION).
type InsertTableParams struct {
	// Rows: The number of rows in the table.
	Rows int64 `json:"rows"`
	// Index: The zero-based index where the table will be inserted, in UTF-16 code units.
	Index *int64 `json:"index,omitzero"`
	// TabID: The tab that the location is in.
	TabID string `json:"tabId,omitzero"`
	// Columns: The number of columns in the table.
	Columns int64 `json:"columns"`
	// SegmentID: The ID of the header, footer or footnote the location is in.
	SegmentID string `json:"segmentId,omitzero"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"documentId"`
	// InsertAtEndOfSegment: If true, inserts the table at the end of the segment (document body, header, or footer specified by segment_id).
	InsertAtEndOfSegment *bool `json:"insertAtEndOfSegment,omitzero"`
}

// InsertTable executes GOOGLEDOCS_INSERT_TABLE_ACTION (Insert Table in Google Doc).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertTable(ctx context.Context, in InsertTableParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: documentId is required")
	}
	return c.execute(ctx, SlugInsertTable, in)
}

// InsertTableColumnParams holds input parameters for [Client.InsertTableColumn] (GOOGLEDOCS_INSERT_TABLE_COLUMN).
type InsertTableColumnParams struct {
	// Requests: A list of insert table column requests.
	Requests []json.RawMessage `json:"requests"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"document_id"`
}

// InsertTableColumn executes GOOGLEDOCS_INSERT_TABLE_COLUMN (Insert Table Column).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertTableColumn(ctx context.Context, in InsertTableColumnParams) (ToolResult, *composio.Response, error) {
	if len(in.Requests) == 0 {
		return ToolResult{}, nil, errors.New("docs: requests is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugInsertTableColumn, in)
}

// InsertTableRowParams holds input parameters for [Client.InsertTableRow] (GOOGLEDOCS_INSERT_TABLE_ROW).
type InsertTableRowParams struct {
	// Requests: A list of insert table row requests.
	Requests []json.RawMessage `json:"requests"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"document_id"`
}

// InsertTableRow executes GOOGLEDOCS_INSERT_TABLE_ROW (Insert Table Row).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertTableRow(ctx context.Context, in InsertTableRowParams) (ToolResult, *composio.Response, error) {
	if len(in.Requests) == 0 {
		return ToolResult{}, nil, errors.New("docs: requests is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugInsertTableRow, in)
}

// InsertTextParams holds input parameters for [Client.InsertText] (GOOGLEDOCS_INSERT_TEXT_ACTION).
type InsertTextParams struct {
	// TabID: The ID of the document tab to insert text into.
	TabID string `json:"tab_id,omitzero"`
	// SegmentID: The ID of the header, footer or footnote to insert text into.
	SegmentID string `json:"segment_id,omitzero"`
	// DocumentID: The ID of the document to insert text into.
	DocumentID string `json:"document_id"`
	// AppendToEnd: Set to true to append text to the end of the document body.
	AppendToEnd *bool `json:"append_to_end,omitzero"`
	// TextToInsert: The string of text to insert.
	TextToInsert string `json:"text_to_insert"`
	// InsertionIndex: The zero-based UTF-16 code unit index where text will be inserted.
	InsertionIndex *int64 `json:"insertion_index,omitzero"`
}

// InsertText executes GOOGLEDOCS_INSERT_TEXT_ACTION (Insert Text into Document).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertText(ctx context.Context, in InsertTextParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	if strings.TrimSpace(in.TextToInsert) == "" {
		return ToolResult{}, nil, errors.New("docs: text_to_insert is required")
	}
	return c.execute(ctx, SlugInsertText, in)
}

// InsertTextInTableCellParams holds input parameters for [Client.InsertTextInTableCell] (GOOGLEDOCS_INSERT_TEXT_IN_TABLE_CELL).
type InsertTextInTableCellParams struct {
	// Text: The text to insert into the table cell.
	Text string `json:"text"`
	// TabID: The ID of the document tab containing the table.
	TabID string `json:"tabId,omitzero"`
	// RowIndex: The zero-based row index of the target cell (0 for first row, 1 for second row, etc.).
	RowIndex int64 `json:"row_index"`
	// DocumentID: The ID of the document containing the table.
	DocumentID string `json:"document_id"`
	// ColumnIndex: The zero-based column index of the target cell (0 for first column, 1 for second column, etc.).
	ColumnIndex int64 `json:"column_index"`
	// TableStartIndex: The zero-based index where the target table starts in the document, in UTF-16 code units.
	TableStartIndex int64 `json:"table_start_index"`
}

// InsertTextInTableCell executes GOOGLEDOCS_INSERT_TEXT_IN_TABLE_CELL (Insert Text in Table Cell).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertTextInTableCell(ctx context.Context, in InsertTextInTableCellParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Text) == "" {
		return ToolResult{}, nil, errors.New("docs: text is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugInsertTextInTableCell, in)
}

// ListDrivePermissionsParams holds input parameters for [Client.ListDrivePermissions] (GOOGLEDOCS_LIST_DRIVE_ITEM_PERMISSIONS).
type ListDrivePermissionsParams struct {
	// Fields: Drive partial-response selector for the permission page.
	Fields string `json:"fields,omitzero"`
	// FileID: Opaque Drive file or shared drive ID.
	FileID string `json:"fileId"`
	// PageSize: Maximum number of permissions to return on this page (1-100).
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: Token from a prior next_page_token for the next page.
	PageToken string `json:"pageToken,omitzero"`
	// SupportsAllDrives: Whether the request supports My Drive and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// UseDomainAdminAccess: Use eligible Workspace administrator access for a shared drive.
	UseDomainAdminAccess *bool `json:"useDomainAdminAccess,omitzero"`
	// IncludePermissionsForView: Include permissions for the published view.
	IncludePermissionsForView string `json:"includePermissionsForView,omitzero"`
}

// ListDrivePermissions executes GOOGLEDOCS_LIST_DRIVE_ITEM_PERMISSIONS (List Drive Item Permissions).
func (c *Client) ListDrivePermissions(ctx context.Context, in ListDrivePermissionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("docs: fileId is required")
	}
	return c.execute(ctx, SlugListDrivePermissions, in)
}

// ListSpreadsheetChartsParams holds input parameters for [Client.ListSpreadsheetCharts] (GOOGLEDOCS_LIST_SPREADSHEET_CHARTS).
type ListSpreadsheetChartsParams struct {
	// SpreadsheetID: The ID of the Google Sheets spreadsheet from which to retrieve charts.
	SpreadsheetID string `json:"spreadsheet_id"`
}

// ListSpreadsheetCharts executes GOOGLEDOCS_LIST_SPREADSHEET_CHARTS (Get Charts from Spreadsheet).
func (c *Client) ListSpreadsheetCharts(ctx context.Context, in ListSpreadsheetChartsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("docs: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugListSpreadsheetCharts, in)
}

// ReplaceAllTextParams holds input parameters for [Client.ReplaceAllText] (GOOGLEDOCS_REPLACE_ALL_TEXT).
type ReplaceAllTextParams struct {
	// TabIDs: Optional. A list of specific tab IDs to perform the replacement on. If not provided, replacement occurs on all tabs.
	TabIDs []string `json:"tab_ids,omitzero"`
	// FindText: The text to search for in the document.
	FindText string `json:"find_text"`
	// MatchCase: Indicates whether the search should be case sensitive.
	MatchCase *bool `json:"match_case,omitzero"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"document_id"`
	// ReplaceText: The text that will replace the matched text.
	ReplaceText string `json:"replace_text"`
	// SearchByRegex: Optional. If True, the find_text is treated as a regular expression. Defaults to False.
	SearchByRegex *bool `json:"search_by_regex,omitzero"`
}

// ReplaceAllText executes GOOGLEDOCS_REPLACE_ALL_TEXT (Replace All Text in Document).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ReplaceAllText(ctx context.Context, in ReplaceAllTextParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FindText) == "" {
		return ToolResult{}, nil, errors.New("docs: find_text is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	if strings.TrimSpace(in.ReplaceText) == "" {
		return ToolResult{}, nil, errors.New("docs: replace_text is required")
	}
	return c.execute(ctx, SlugReplaceAllText, in)
}

// ReplaceImageParams holds input parameters for [Client.ReplaceImage] (GOOGLEDOCS_REPLACE_IMAGE).
type ReplaceImageParams struct {
	// DocumentID: The ID of the document containing the image to replace.
	DocumentID string `json:"document_id"`
	// ReplaceImage: The details of the image replacement request.
	ReplaceImage json.RawMessage `json:"replace_image"`
}

// ReplaceImage executes GOOGLEDOCS_REPLACE_IMAGE (Replace Image in Document).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ReplaceImage(ctx context.Context, in ReplaceImageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	if raw := bytes.TrimSpace(in.ReplaceImage); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("docs: replace_image is required")
	}
	return c.execute(ctx, SlugReplaceImage, in)
}

// SearchDocumentsParams holds input parameters for [Client.SearchDocuments] (GOOGLEDOCS_SEARCH_DOCUMENTS).
type SearchDocumentsParams struct {
	// Query: Search query to filter documents.
	Query string `json:"query,omitzero"`
	// OrderBy: Order results by field.
	OrderBy string `json:"order_by,omitzero"`
	// PageToken: Token for continuing a previous search request on the next page.
	PageToken string `json:"page_token,omitzero"`
	// MaxResults: Maximum number of documents to return per page (1-100).
	MaxResults *int64 `json:"max_results,omitzero"`
	// StarredOnly: Whether to return only starred documents.
	StarredOnly *bool `json:"starred_only,omitzero"`
	// CreatedAfter: Return documents created after this date.
	CreatedAfter string `json:"created_after,omitzero"`
	// ModifiedAfter: Return documents modified after this date.
	ModifiedAfter string `json:"modified_after,omitzero"`
	// SharedWithMe: Whether to return only documents shared with the current user.
	SharedWithMe *bool `json:"shared_with_me,omitzero"`
	// IncludeTrashed: Whether to include documents in trash.
	IncludeTrashed *bool `json:"include_trashed,omitzero"`
	// ResponseDetail: Level of detail in the response.
	ResponseDetail string `json:"response_detail,omitzero"`
	// IncludeSharedDrives: Whether to include documents from shared drives you have access to.
	IncludeSharedDrives *bool `json:"include_shared_drives,omitzero"`
}

// SearchDocuments executes GOOGLEDOCS_SEARCH_DOCUMENTS (Search Documents).
func (c *Client) SearchDocuments(ctx context.Context, in SearchDocumentsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugSearchDocuments, in)
}

// UnmergeTableCellsParams holds input parameters for [Client.UnmergeTableCells] (GOOGLEDOCS_UNMERGE_TABLE_CELLS).
type UnmergeTableCellsParams struct {
	// DocumentID: The ID of the document to unmerge table cells in.
	DocumentID string `json:"documentId"`
	// TableRange: The table range specifying which cells of the table to unmerge.
	TableRange json.RawMessage `json:"tableRange"`
}

// UnmergeTableCells executes GOOGLEDOCS_UNMERGE_TABLE_CELLS (Unmerge Table Cells).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UnmergeTableCells(ctx context.Context, in UnmergeTableCellsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: documentId is required")
	}
	if raw := bytes.TrimSpace(in.TableRange); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("docs: tableRange is required")
	}
	return c.execute(ctx, SlugUnmergeTableCells, in)
}

// UpdateDocumentParams holds input parameters for [Client.UpdateDocument] (GOOGLEDOCS_UPDATE_EXISTING_DOCUMENT).
type UpdateDocumentParams struct {
	// EditDocs: (Required) A list of requests to execute on the document.
	EditDocs []json.RawMessage `json:"edit_docs"`
	// DocumentID: (Required) The unique identifier of the Google Docs document to be updated.
	DocumentID string `json:"document_id"`
}

// UpdateDocument executes GOOGLEDOCS_UPDATE_EXISTING_DOCUMENT (Update existing document).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateDocument(ctx context.Context, in UpdateDocumentParams) (ToolResult, *composio.Response, error) {
	if len(in.EditDocs) == 0 {
		return ToolResult{}, nil, errors.New("docs: edit_docs is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugUpdateDocument, in)
}

// UpdateDocumentBatchParams holds input parameters for [Client.UpdateDocumentBatch] (GOOGLEDOCS_UPDATE_DOCUMENT_BATCH).
type UpdateDocumentBatchParams struct {
	// Requests: A list of updates to apply to the document.
	Requests []json.RawMessage `json:"requests"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"document_id"`
	// WriteControl: Provides control over how write requests are executed.
	WriteControl json.RawMessage `json:"write_control,omitzero"`
}

// UpdateDocumentBatch executes GOOGLEDOCS_UPDATE_DOCUMENT_BATCH (Update Document Batch (Deprecated)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Google Docs toolkit documentation. Prefer [Client.UpdateDocument].
func (c *Client) UpdateDocumentBatch(ctx context.Context, in UpdateDocumentBatchParams) (ToolResult, *composio.Response, error) {
	if len(in.Requests) == 0 {
		return ToolResult{}, nil, errors.New("docs: requests is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	return c.execute(ctx, SlugUpdateDocumentBatch, in)
}

// UpdateDocumentMarkdownParams holds input parameters for [Client.UpdateDocumentMarkdown] (GOOGLEDOCS_UPDATE_DOCUMENT_MARKDOWN).
type UpdateDocumentMarkdownParams struct {
	// ID: The unique identifier for the Google Docs document to update.
	ID string `json:"id"`
	// TabID: Optional tab ID to replace with the rendered Markdown.
	TabID string `json:"tab_id,omitzero"`
	// Markdown: Markdown content that will replace the document's entire existing content.
	Markdown string `json:"markdown"`
}

// UpdateDocumentMarkdown executes GOOGLEDOCS_UPDATE_DOCUMENT_MARKDOWN (Update Document Markdown).
//
// WARNING: This action replaces the entire body content of the target tab
// (or the first tab when tab_id is omitted) with the rendered Markdown.
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateDocumentMarkdown(ctx context.Context, in UpdateDocumentMarkdownParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("docs: id is required")
	}
	if strings.TrimSpace(in.Markdown) == "" {
		return ToolResult{}, nil, errors.New("docs: markdown is required")
	}
	return c.execute(ctx, SlugUpdateDocumentMarkdown, in)
}

// UpdateDocumentSectionMarkdownParams holds input parameters for [Client.UpdateDocumentSectionMarkdown] (GOOGLEDOCS_UPDATE_DOCUMENT_SECTION_MARKDOWN).
type UpdateDocumentSectionMarkdownParams struct {
	// TabID: Optional tab ID to update with the rendered Markdown.
	TabID string `json:"tab_id,omitzero"`
	// EndIndex: Optional one-based end index of the content to replace (exclusive); must be greater than or equal to start_index.
	EndIndex *int64 `json:"end_index,omitzero"`
	// DocumentID: The unique ID of the Google Docs document to update.
	DocumentID string `json:"document_id"`
	// StartIndex: One-based UTF-16 code unit index where to insert or start replacement.
	StartIndex *int64 `json:"start_index,omitzero"`
	// MarkdownText: Markdown content to insert or replace in the document section.
	MarkdownText string `json:"markdown_text"`
}

// UpdateDocumentSectionMarkdown executes GOOGLEDOCS_UPDATE_DOCUMENT_SECTION_MARKDOWN (Update Document Section Markdown).
//
// WARNING: This action inserts or replaces a section of the document with
// rendered Markdown (and may overwrite or leave adjacent content depending on
// start_index and end_index).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateDocumentSectionMarkdown(ctx context.Context, in UpdateDocumentSectionMarkdownParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	if strings.TrimSpace(in.MarkdownText) == "" {
		return ToolResult{}, nil, errors.New("docs: markdown_text is required")
	}
	return c.execute(ctx, SlugUpdateDocumentSectionMarkdown, in)
}

// UpdateDocumentStyleParams holds input parameters for [Client.UpdateDocumentStyle] (GOOGLEDOCS_UPDATE_DOCUMENT_STYLE).
type UpdateDocumentStyleParams struct {
	// Fields: A comma-separated list of fields to update (using camelCase API names like 'marginTop', 'pageSize').
	Fields string `json:"fields,omitzero"`
	// TabID: The ID of the tab to update the style for.
	TabID string `json:"tab_id,omitzero"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"document_id"`
	// DocumentStyle: The DocumentStyle object with the new style settings.
	DocumentStyle json.RawMessage `json:"document_style"`
}

// UpdateDocumentStyle executes GOOGLEDOCS_UPDATE_DOCUMENT_STYLE (Update Document Style).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateDocumentStyle(ctx context.Context, in UpdateDocumentStyleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	if raw := bytes.TrimSpace(in.DocumentStyle); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("docs: document_style is required")
	}
	return c.execute(ctx, SlugUpdateDocumentStyle, in)
}

// UpdateTabPropertiesParams holds input parameters for [Client.UpdateTabProperties] (GOOGLEDOCS_UPDATE_TAB_PROPERTIES).
type UpdateTabPropertiesParams struct {
	// Fields: A comma-separated list of fields to update (using camelCase API names like 'title', 'parentTabId', 'index', 'iconEmoji').
	Fields string `json:"fields,omitzero"`
	// TabID: The ID of the tab to update.
	TabID string `json:"tab_id"`
	// DocumentID: The ID of the document containing the tab to update.
	DocumentID string `json:"document_id"`
	// TabProperties: The tab properties to update.
	TabProperties json.RawMessage `json:"tab_properties"`
}

// UpdateTabProperties executes GOOGLEDOCS_UPDATE_TAB_PROPERTIES (Update Tab Properties).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateTabProperties(ctx context.Context, in UpdateTabPropertiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TabID) == "" {
		return ToolResult{}, nil, errors.New("docs: tab_id is required")
	}
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: document_id is required")
	}
	if raw := bytes.TrimSpace(in.TabProperties); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("docs: tab_properties is required")
	}
	return c.execute(ctx, SlugUpdateTabProperties, in)
}

// UpdateTableRowStyleParams holds input parameters for [Client.UpdateTableRowStyle] (GOOGLEDOCS_UPDATE_TABLE_ROW_STYLE).
type UpdateTableRowStyleParams struct {
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"documentId"`
	// UpdateTableRowStyle: The request body for updating the table row style.
	UpdateTableRowStyle json.RawMessage `json:"updateTableRowStyle"`
}

// UpdateTableRowStyle executes GOOGLEDOCS_UPDATE_TABLE_ROW_STYLE (Update Table Row Style).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateTableRowStyle(ctx context.Context, in UpdateTableRowStyleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("docs: documentId is required")
	}
	if raw := bytes.TrimSpace(in.UpdateTableRowStyle); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("docs: updateTableRowStyle is required")
	}
	return c.execute(ctx, SlugUpdateTableRowStyle, in)
}

// UploadDriveFileParams holds input parameters for [Client.UploadDriveFile] (GOOGLEDOCS_UPLOAD_DRIVE_FILE).
type UploadDriveFileParams struct {
	// File: File content to upload using multipart upload; maximum 5 MiB.
	File json.RawMessage `json:"file"`
	// Name: Drive filename. Defaults to the uploaded file's name.
	Name string `json:"name,omitzero"`
	// Fields: Drive partial-response field selector for the created File resource.
	Fields string `json:"fields,omitzero"`
	// MIMEType: Media MIME type. Defaults to the uploaded file's MIME type or application/octet-stream.
	MIMEType string `json:"mime_type,omitzero"`
	// Description: Description to store in the Drive file metadata.
	Description string `json:"description,omitzero"`
	// ParentFolderID: ID of the Drive folder that should contain the uploaded file.
	ParentFolderID string `json:"parent_folder_id,omitzero"`
	// SupportsAllDrives: Whether the request supports both My Drive and shared drives.
	SupportsAllDrives *bool `json:"supports_all_drives,omitzero"`
}

// UploadDriveFile executes GOOGLEDOCS_UPLOAD_DRIVE_FILE (Upload Drive File).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadDriveFile(ctx context.Context, in UploadDriveFileParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.File); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("docs: file is required")
	}
	return c.execute(ctx, SlugUploadDriveFile, in)
}
