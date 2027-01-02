# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/google-docs`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 62 tipo(s), 5 função(ões), 60 método(s), 52 constante(s), 11 variável(is)

## Pacote `docs`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
```

Package docs provides a typed Go client for the Composio Google Docs
toolkit actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].

A Composio account, API key, and a connected Google Docs account are required.

# Quick Start

Use [NewClientFromEnv] to create both the Composio base connection and the
Google Docs client from environment variables, or pass an existing
[*composio.Client] to [NewClient] when sharing one Composio connection
across multiple toolkits.

# Pinned Toolkit Version

By default, every call pins [DefaultVersion] ("20261214_00"). Use
[WithVersion] or COMPOSIO_GOOGLEDOCS_VERSION to override the toolkit version.

# Errors and Safety

Upstream Google Docs API failures returned through Composio are wrapped in
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
while Composio platform failures remain [*composio.ToolExecutionError]
(matching [composio.ErrToolExecution]). Write and destructive actions are
never retried automatically.

### Constantes

- `DefaultDownloadIdleTimeout` = `30 * time.Second`: DefaultDownloadIdleTimeout is the default inactivity timeout applied by
- `DefaultVersion` = `"20261214_00"`: DefaultVersion is the pinned Composio Google Docs toolkit version used by
- `MaxPDFExportBytes` (`int64`) = `10 * 1024 * 1024`: MaxPDFExportBytes is the 10 MiB ceiling enforced by Google Drive on PDF
- `SlugCopyDocument` = `"GOOGLEDOCS_COPY_DOCUMENT"`: SlugCopyDocument is the Composio tool slug for Copy Google Document.
- `SlugCreateAndPopulateTable` = `"GOOGLEDOCS_CREATE_AND_POPULATE_TABLE"`: SlugCreateAndPopulateTable is the Composio tool slug for Create and Populate Table in Google Doc.
- `SlugCreateBlankDocument` = `"GOOGLEDOCS_CREATE_DOCUMENT2"`: SlugCreateBlankDocument is the Composio tool slug for Create blank document (Deprecated).
- `SlugCreateDocument` = `"GOOGLEDOCS_CREATE_DOCUMENT"`: SlugCreateDocument is the Composio tool slug for Create a document.
- `SlugCreateDocumentMarkdown` = `"GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN"`: SlugCreateDocumentMarkdown is the Composio tool slug for Create Document Markdown.
- `SlugCreateDriveFile` = `"GOOGLEDOCS_CREATE_DRIVE_FILE"`: SlugCreateDriveFile is the Composio tool slug for Create Drive File.
- `SlugCreateFooter` = `"GOOGLEDOCS_CREATE_FOOTER"`: SlugCreateFooter is the Composio tool slug for Create Footer.
- `SlugCreateFootnote` = `"GOOGLEDOCS_CREATE_FOOTNOTE"`: SlugCreateFootnote is the Composio tool slug for Create Footnote.
- `SlugCreateHeader` = `"GOOGLEDOCS_CREATE_HEADER"`: SlugCreateHeader is the Composio tool slug for Create Header.
- `SlugCreateNamedRange` = `"GOOGLEDOCS_CREATE_NAMED_RANGE"`: SlugCreateNamedRange is the Composio tool slug for Create Named Range.
- `SlugCreateParagraphBullets` = `"GOOGLEDOCS_CREATE_PARAGRAPH_BULLETS"`: SlugCreateParagraphBullets is the Composio tool slug for Create Paragraph Bullets.
- `SlugCreateTab` = `"GOOGLEDOCS_CREATE_TAB"`: SlugCreateTab is the Composio tool slug for Create Document Tab.
- `SlugDeleteContentRange` = `"GOOGLEDOCS_DELETE_CONTENT_RANGE"`: SlugDeleteContentRange is the Composio tool slug for Delete Content Range in Document.
- `SlugDeleteFooter` = `"GOOGLEDOCS_DELETE_FOOTER"`: SlugDeleteFooter is the Composio tool slug for Delete Footer.
- `SlugDeleteHeader` = `"GOOGLEDOCS_DELETE_HEADER"`: SlugDeleteHeader is the Composio tool slug for Delete Header.
- `SlugDeleteNamedRange` = `"GOOGLEDOCS_DELETE_NAMED_RANGE"`: SlugDeleteNamedRange is the Composio tool slug for Delete Named Range.
- `SlugDeleteParagraphBullets` = `"GOOGLEDOCS_DELETE_PARAGRAPH_BULLETS"`: SlugDeleteParagraphBullets is the Composio tool slug for Delete Paragraph Bullets.
- `SlugDeleteTab` = `"GOOGLEDOCS_DELETE_TAB"`: SlugDeleteTab is the Composio tool slug for Delete Tab.
- `SlugDeleteTableColumn` = `"GOOGLEDOCS_DELETE_TABLE_COLUMN"`: SlugDeleteTableColumn is the Composio tool slug for Delete Table Column.
- `SlugDeleteTableRow` = `"GOOGLEDOCS_DELETE_TABLE_ROW"`: SlugDeleteTableRow is the Composio tool slug for Delete Table Row.
- `SlugExportDocumentPDF` = `"GOOGLEDOCS_EXPORT_DOCUMENT_AS_PDF"`: SlugExportDocumentPDF is the Composio tool slug for Export Google Doc as PDF.
- `SlugGetDocument` = `"GOOGLEDOCS_GET_DOCUMENT_BY_ID"`: SlugGetDocument is the Composio tool slug for Get document by id.
- `SlugGetDocumentEndIndex` = `"GOOGLEDOCS_GET_DOCUMENT_END_INDEX"`: SlugGetDocumentEndIndex is the Composio tool slug for Get Document End Index.
- `SlugGetDocumentPlaintext` = `"GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT"`: SlugGetDocumentPlaintext is the Composio tool slug for Get document plain text.
- `SlugGetDriveFileMetadata` = `"GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA"`: SlugGetDriveFileMetadata is the Composio tool slug for Get Drive File Metadata.
- `SlugGetSpreadsheetValues` = `"GOOGLEDOCS_GET_DOCS_SPREADSHEET_VALUES"`: SlugGetSpreadsheetValues is the Composio tool slug for Get Spreadsheet Values.
- `SlugInsertImageInTableCell` = `"GOOGLEDOCS_INSERT_IMAGE_IN_TABLE_CELL"`: SlugInsertImageInTableCell is the Composio tool slug for Insert Image in Table Cell.
- `SlugInsertInlineImage` = `"GOOGLEDOCS_INSERT_INLINE_IMAGE"`: SlugInsertInlineImage is the Composio tool slug for Insert Inline Image.
- `SlugInsertPageBreak` = `"GOOGLEDOCS_INSERT_PAGE_BREAK"`: SlugInsertPageBreak is the Composio tool slug for Insert Page Break.
- `SlugInsertTable` = `"GOOGLEDOCS_INSERT_TABLE_ACTION"`: SlugInsertTable is the Composio tool slug for Insert Table in Google Doc.
- `SlugInsertTableColumn` = `"GOOGLEDOCS_INSERT_TABLE_COLUMN"`: SlugInsertTableColumn is the Composio tool slug for Insert Table Column.
- `SlugInsertTableRow` = `"GOOGLEDOCS_INSERT_TABLE_ROW"`: SlugInsertTableRow is the Composio tool slug for Insert Table Row.
- `SlugInsertText` = `"GOOGLEDOCS_INSERT_TEXT_ACTION"`: SlugInsertText is the Composio tool slug for Insert Text into Document.
- `SlugInsertTextInTableCell` = `"GOOGLEDOCS_INSERT_TEXT_IN_TABLE_CELL"`: SlugInsertTextInTableCell is the Composio tool slug for Insert Text in Table Cell.
- `SlugListDrivePermissions` = `"GOOGLEDOCS_LIST_DRIVE_ITEM_PERMISSIONS"`: SlugListDrivePermissions is the Composio tool slug for List Drive Item Permissions.
- `SlugListSpreadsheetCharts` = `"GOOGLEDOCS_LIST_SPREADSHEET_CHARTS"`: SlugListSpreadsheetCharts is the Composio tool slug for Get Charts from Spreadsheet.
- `SlugReplaceAllText` = `"GOOGLEDOCS_REPLACE_ALL_TEXT"`: SlugReplaceAllText is the Composio tool slug for Replace All Text in Document.
- `SlugReplaceImage` = `"GOOGLEDOCS_REPLACE_IMAGE"`: SlugReplaceImage is the Composio tool slug for Replace Image in Document.
- `SlugSearchDocuments` = `"GOOGLEDOCS_SEARCH_DOCUMENTS"`: SlugSearchDocuments is the Composio tool slug for Search Documents.
- `SlugUnmergeTableCells` = `"GOOGLEDOCS_UNMERGE_TABLE_CELLS"`: SlugUnmergeTableCells is the Composio tool slug for Unmerge Table Cells.
- `SlugUpdateDocument` = `"GOOGLEDOCS_UPDATE_EXISTING_DOCUMENT"`: SlugUpdateDocument is the Composio tool slug for Update existing document.
- `SlugUpdateDocumentBatch` = `"GOOGLEDOCS_UPDATE_DOCUMENT_BATCH"`: SlugUpdateDocumentBatch is the Composio tool slug for Update Document Batch (Deprecated).
- `SlugUpdateDocumentMarkdown` = `"GOOGLEDOCS_UPDATE_DOCUMENT_MARKDOWN"`: SlugUpdateDocumentMarkdown is the Composio tool slug for Update Document Markdown.
- `SlugUpdateDocumentSectionMarkdown` = `"GOOGLEDOCS_UPDATE_DOCUMENT_SECTION_MARKDOWN"`: SlugUpdateDocumentSectionMarkdown is the Composio tool slug for Update Document Section Markdown.
- `SlugUpdateDocumentStyle` = `"GOOGLEDOCS_UPDATE_DOCUMENT_STYLE"`: SlugUpdateDocumentStyle is the Composio tool slug for Update Document Style.
- `SlugUpdateTabProperties` = `"GOOGLEDOCS_UPDATE_TAB_PROPERTIES"`: SlugUpdateTabProperties is the Composio tool slug for Update Tab Properties.
- `SlugUpdateTableRowStyle` = `"GOOGLEDOCS_UPDATE_TABLE_ROW_STYLE"`: SlugUpdateTableRowStyle is the Composio tool slug for Update Table Row Style.
- `SlugUploadDriveFile` = `"GOOGLEDOCS_UPLOAD_DRIVE_FILE"`: SlugUploadDriveFile is the Composio tool slug for Upload Drive File.
- `Version` = `"0.2.1"`: Version is the semantic version of the google-docs-composio-sdk-go module.

### Variáveis e Erros

- `ErrConflictingPlaceholderValue`: ErrConflictingPlaceholderValue is returned by [Client.FillTemplate]
- `ErrCopyResultUncertain`: ErrCopyResultUncertain is returned by [Client.FillTemplate] when copying
- `ErrCreateResultUncertain`: ErrCreateResultUncertain is returned by [Client.CreateFromMarkdown] when
- `ErrDocumentTextMissing`: ErrDocumentTextMissing is returned by [Client.ReadText] when the tool
- `ErrExportContentMissing`: ErrExportContentMissing is returned by [Client.ExportPDF] or
- `ErrIncompleteDownload`: ErrIncompleteDownload is returned by [Client.ExportPDFTo] when a signed
- `ErrPDFTooLarge`: ErrPDFTooLarge is returned by [Client.ExportPDFTo] when the exported PDF
- `ErrPlaceholdersUnmatched`: ErrPlaceholdersUnmatched is returned by [Client.FillTemplate] alongside
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a Google Docs tool
- `ErrReplacementsUnverified`: ErrReplacementsUnverified is returned by [Client.FillTemplate] alongside
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by high-level helpers when a tool

### Tipos

#### `type AppendTextInput` (struct)

```go
type AppendTextInput struct {
	// DocumentID is the required target Google Document ID.
	DocumentID string
	// Text is the required text to append at the end of the document or segment.
	// It is sent verbatim without trimming whitespace or inserting a newline.
	Text string
	// TabID is the optional target tab ID in a multi-tab document.
	TabID string
	// SegmentID is the optional target segment ID (empty targets the body).
	SegmentID string
}
```

AppendTextInput configures [Client.AppendText].

**Campos:**

- `DocumentID` (`string`): DocumentID is the required target Google Document ID.
- `Text` (`string`): Text is the required text to append at the end of the document or segment.
- `TabID` (`string`): TabID is the optional target tab ID in a multi-tab document.
- `SegmentID` (`string`): SegmentID is the optional target segment ID (empty targets the body).

#### `type AppendTextResult` (struct)

```go
type AppendTextResult struct {
	// DocumentID is the target Google Document ID.
	DocumentID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the original JSON data returned by the tool.
	Raw json.RawMessage
}
```

AppendTextResult holds the result metadata returned by [Client.AppendText].

**Campos:**

- `DocumentID` (`string`): DocumentID is the target Google Document ID.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the original JSON data returned by the tool.

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Google Docs toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
}
```

Client executes typed Google Docs toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed Google Docs [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured Google Docs [Client].

It also reads optional Google Docs defaults from
COMPOSIO_GOOGLEDOCS_CONNECTED_ACCOUNT_ID, COMPOSIO_GOOGLEDOCS_USER_ID, and
COMPOSIO_GOOGLEDOCS_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) AppendText(ctx context.Context, in AppendTextInput) (AppendTextResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AppendTextInput`
- **Retornos:** `AppendTextResult`, `*composio.Response`, `error`

AppendText appends in.Text to the end of a Google Document via
[Client.InsertText] (GOOGLEDOCS_INSERT_TEXT_ACTION) with append_to_end set
to true.

AppendText sends in.Text verbatim: it never trims whitespace and never adds
a leading or trailing newline on its own. Include "\n" explicitly when a new
paragraph or line break is desired. This write operation is never retried
automatically.

```go
func (c *Client) CopyDocument(ctx context.Context, in CopyDocumentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CopyDocumentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CopyDocument executes GOOGLEDOCS_COPY_DOCUMENT (Copy Google Document).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAndPopulateTable(ctx context.Context, in CreateAndPopulateTableParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAndPopulateTableParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAndPopulateTable executes GOOGLEDOCS_CREATE_AND_POPULATE_TABLE (Create and Populate Table in Google Doc).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateBlankDocument(ctx context.Context, in CreateBlankDocumentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBlankDocumentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBlankDocument executes GOOGLEDOCS_CREATE_DOCUMENT2 (Create blank document (Deprecated)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Google Docs toolkit documentation. Prefer [Client.CreateDocument].

```go
func (c *Client) CreateDocument(ctx context.Context, in CreateDocumentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateDocumentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateDocument executes GOOGLEDOCS_CREATE_DOCUMENT (Create a document).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateDocumentMarkdown(ctx context.Context, in CreateDocumentMarkdownParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateDocumentMarkdownParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateDocumentMarkdown executes GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN (Create Document Markdown).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateDriveFile(ctx context.Context, in CreateDriveFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateDriveFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateDriveFile executes GOOGLEDOCS_CREATE_DRIVE_FILE (Create Drive File).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateFooter(ctx context.Context, in CreateFooterParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateFooterParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateFooter executes GOOGLEDOCS_CREATE_FOOTER (Create Footer).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateFootnote(ctx context.Context, in CreateFootnoteParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateFootnoteParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateFootnote executes GOOGLEDOCS_CREATE_FOOTNOTE (Create Footnote).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateFromMarkdown(ctx context.Context, in CreateFromMarkdownInput) (CreateFromMarkdownResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateFromMarkdownInput`
- **Retornos:** `CreateFromMarkdownResult`, `*composio.Response`, `error`

CreateFromMarkdown creates a new Google Document from Markdown content via
[Client.CreateDocumentMarkdown] (GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN).

Markdown content is sent verbatim without trimming. This write operation is
never retried automatically. If the tool succeeds with an unrecognized
payload, it returns [ErrUnrecognizedResponse]; if the document ID is absent,
it returns [ErrCreateResultUncertain] alongside the raw response and log ID.

```go
func (c *Client) CreateHeader(ctx context.Context, in CreateHeaderParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateHeaderParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateHeader executes GOOGLEDOCS_CREATE_HEADER (Create Header).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateNamedRange(ctx context.Context, in CreateNamedRangeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateNamedRangeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateNamedRange executes GOOGLEDOCS_CREATE_NAMED_RANGE (Create Named Range).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateParagraphBullets(ctx context.Context, in CreateParagraphBulletsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateParagraphBulletsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateParagraphBullets executes GOOGLEDOCS_CREATE_PARAGRAPH_BULLETS (Create Paragraph Bullets).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateTab(ctx context.Context, in CreateTabParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateTabParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateTab executes GOOGLEDOCS_CREATE_TAB (Create Document Tab).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteContentRange(ctx context.Context, in DeleteContentRangeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteContentRangeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteContentRange executes GOOGLEDOCS_DELETE_CONTENT_RANGE (Delete Content Range in Document).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteFooter(ctx context.Context, in DeleteFooterParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteFooterParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteFooter executes GOOGLEDOCS_DELETE_FOOTER (Delete Footer).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteHeader(ctx context.Context, in DeleteHeaderParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteHeaderParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteHeader executes GOOGLEDOCS_DELETE_HEADER (Delete Header).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteNamedRange(ctx context.Context, in DeleteNamedRangeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteNamedRangeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteNamedRange executes GOOGLEDOCS_DELETE_NAMED_RANGE (Delete Named Range).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteParagraphBullets(ctx context.Context, in DeleteParagraphBulletsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteParagraphBulletsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteParagraphBullets executes GOOGLEDOCS_DELETE_PARAGRAPH_BULLETS (Delete Paragraph Bullets).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteTab(ctx context.Context, in DeleteTabParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteTabParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteTab executes GOOGLEDOCS_DELETE_TAB (Delete Tab).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteTableColumn(ctx context.Context, in DeleteTableColumnParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteTableColumnParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteTableColumn executes GOOGLEDOCS_DELETE_TABLE_COLUMN (Delete Table Column).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteTableRow(ctx context.Context, in DeleteTableRowParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteTableRowParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteTableRow executes GOOGLEDOCS_DELETE_TABLE_ROW (Delete Table Row).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ExportDocumentPDF(ctx context.Context, in ExportDocumentPDFParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExportDocumentPDFParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ExportDocumentPDF executes GOOGLEDOCS_EXPORT_DOCUMENT_AS_PDF (Export Google Doc as PDF).

```go
func (c *Client) ExportPDF(ctx context.Context, in ExportPDFInput) (ExportPDFResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExportPDFInput`
- **Retornos:** `ExportPDFResult`, `*composio.Response`, `error`

ExportPDF exports a Google Document as PDF via [Client.ExportDocumentPDF]
(GOOGLEDOCS_EXPORT_DOCUMENT_AS_PDF) without performing any secondary HTTP
download. Use [Client.ExportPDFTo] to stream bytes from a returned signed
URL into an [io.Writer].

If the response payload is unrecognized or contains neither inline bytes nor
a file reference, ExportPDF returns an error matching both
[ErrUnrecognizedResponse] and [ErrExportContentMissing].

```go
func (c *Client) ExportPDFTo(ctx context.Context, in ExportPDFInput, w io.Writer) (ExportPDFResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExportPDFInput`, `w io.Writer`
- **Retornos:** `ExportPDFResult`, `*composio.Response`, `error`

ExportPDFTo exports a Google Document as PDF and writes the resulting bytes
into w.

When Composio returns inline PDF bytes, ExportPDFTo enforces in.MaxBytes
(default [MaxPDFExportBytes], 10 MiB) and writes them directly into w,
returning [io.ErrShortWrite] on short writes. When Composio returns a signed
URL, ExportPDFTo requires https (allowing http only for loopback hosts),
sends no Composio credentials, refuses HTTP redirects, enforces an
inactivity timeout covering connect, headers, and network reads (excluding
time spent writing to w), enforces the maximum byte ceiling with
[ErrPDFTooLarge], returns [ErrIncompleteDownload] on truncated responses,
and never exposes the signed URL in errors.

```go
func (c *Client) FillTemplate(ctx context.Context, in FillTemplateInput) (FillTemplateResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FillTemplateInput`
- **Retornos:** `FillTemplateResult`, `*composio.Response`, `error`

FillTemplate optionally copies a Google Docs template via
[Client.CopyDocument] and replaces every placeholder in in.Values via
[Client.ReplaceAllText] in deterministic key order.

Before creating any copy, FillTemplate rejects replacement values that
contain another placeholder from in.Values with
[ErrConflictingPlaceholderValue] (without including any value in the error)
so a later replacement cannot overwrite an earlier value. A value that
contains only its own placeholder (for example replacing "Ana" with
"Ana Souza" when RawKeys is true) is allowed.

Write operations are never retried automatically. If copying succeeds and a
subsequent replacement fails, FillTemplate returns the partial
[FillTemplateResult] (including DocumentID, Replaced, Unmatched, Unverified,
Remaining, LogID, and Raw) alongside the error so the caller does not create
a duplicate copy. If all replacements complete with unmatched or unverified
placeholders, FillTemplate returns the populated result alongside an error
matching [ErrPlaceholdersUnmatched], [ErrReplacementsUnverified], or both.

```go
func (c *Client) GetDocument(ctx context.Context, in GetDocumentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetDocumentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetDocument executes GOOGLEDOCS_GET_DOCUMENT_BY_ID (Get document by id).

```go
func (c *Client) GetDocumentEndIndex(ctx context.Context, in GetDocumentEndIndexParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetDocumentEndIndexParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetDocumentEndIndex executes GOOGLEDOCS_GET_DOCUMENT_END_INDEX (Get Document End Index).

```go
func (c *Client) GetDocumentPlaintext(ctx context.Context, in GetDocumentPlaintextParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetDocumentPlaintextParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetDocumentPlaintext executes GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT (Get document plain text).

```go
func (c *Client) GetDriveFileMetadata(ctx context.Context, in GetDriveFileMetadataParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetDriveFileMetadataParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetDriveFileMetadata executes GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA (Get Drive File Metadata).

```go
func (c *Client) GetSpreadsheetValues(ctx context.Context, in GetSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetSpreadsheetValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSpreadsheetValues executes GOOGLEDOCS_GET_DOCS_SPREADSHEET_VALUES (Get Spreadsheet Values).

```go
func (c *Client) InsertImageInTableCell(ctx context.Context, in InsertImageInTableCellParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertImageInTableCellParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertImageInTableCell executes GOOGLEDOCS_INSERT_IMAGE_IN_TABLE_CELL (Insert Image in Table Cell).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InsertInlineImage(ctx context.Context, in InsertInlineImageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertInlineImageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertInlineImage executes GOOGLEDOCS_INSERT_INLINE_IMAGE (Insert Inline Image).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InsertPageBreak(ctx context.Context, in InsertPageBreakParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertPageBreakParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertPageBreak executes GOOGLEDOCS_INSERT_PAGE_BREAK (Insert Page Break).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InsertTable(ctx context.Context, in InsertTableParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertTableParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertTable executes GOOGLEDOCS_INSERT_TABLE_ACTION (Insert Table in Google Doc).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InsertTableColumn(ctx context.Context, in InsertTableColumnParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertTableColumnParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertTableColumn executes GOOGLEDOCS_INSERT_TABLE_COLUMN (Insert Table Column).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InsertTableRow(ctx context.Context, in InsertTableRowParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertTableRowParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertTableRow executes GOOGLEDOCS_INSERT_TABLE_ROW (Insert Table Row).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InsertText(ctx context.Context, in InsertTextParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertTextParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertText executes GOOGLEDOCS_INSERT_TEXT_ACTION (Insert Text into Document).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InsertTextInTableCell(ctx context.Context, in InsertTextInTableCellParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertTextInTableCellParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertTextInTableCell executes GOOGLEDOCS_INSERT_TEXT_IN_TABLE_CELL (Insert Text in Table Cell).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ListDrivePermissions(ctx context.Context, in ListDrivePermissionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListDrivePermissionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListDrivePermissions executes GOOGLEDOCS_LIST_DRIVE_ITEM_PERMISSIONS (List Drive Item Permissions).

```go
func (c *Client) ListSpreadsheetCharts(ctx context.Context, in ListSpreadsheetChartsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListSpreadsheetChartsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListSpreadsheetCharts executes GOOGLEDOCS_LIST_SPREADSHEET_CHARTS (Get Charts from Spreadsheet).

```go
func (c *Client) ReadText(ctx context.Context, in ReadTextInput) (ReadTextResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReadTextInput`
- **Retornos:** `ReadTextResult`, `*composio.Response`, `error`

ReadText fetches the plain text of a Google Document via
[Client.GetDocumentPlaintext] (GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT).

Plaintext is returned verbatim without trimming. If the response payload is
unrecognized or omits a plaintext field, ReadText returns an error matching
both [ErrUnrecognizedResponse] and [ErrDocumentTextMissing], while
preserving LogID and Raw.

```go
func (c *Client) ReplaceAllText(ctx context.Context, in ReplaceAllTextParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReplaceAllTextParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReplaceAllText executes GOOGLEDOCS_REPLACE_ALL_TEXT (Replace All Text in Document).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ReplaceImage(ctx context.Context, in ReplaceImageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReplaceImageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReplaceImage executes GOOGLEDOCS_REPLACE_IMAGE (Replace Image in Document).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SearchDocuments(ctx context.Context, in SearchDocumentsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchDocumentsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchDocuments executes GOOGLEDOCS_SEARCH_DOCUMENTS (Search Documents).

```go
func (c *Client) UnmergeTableCells(ctx context.Context, in UnmergeTableCellsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UnmergeTableCellsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UnmergeTableCells executes GOOGLEDOCS_UNMERGE_TABLE_CELLS (Unmerge Table Cells).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateDocument(ctx context.Context, in UpdateDocumentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateDocumentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateDocument executes GOOGLEDOCS_UPDATE_EXISTING_DOCUMENT (Update existing document).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateDocumentBatch(ctx context.Context, in UpdateDocumentBatchParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateDocumentBatchParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateDocumentBatch executes GOOGLEDOCS_UPDATE_DOCUMENT_BATCH (Update Document Batch (Deprecated)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Google Docs toolkit documentation. Prefer [Client.UpdateDocument].

```go
func (c *Client) UpdateDocumentMarkdown(ctx context.Context, in UpdateDocumentMarkdownParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateDocumentMarkdownParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateDocumentMarkdown executes GOOGLEDOCS_UPDATE_DOCUMENT_MARKDOWN (Update Document Markdown).

WARNING: This action replaces the entire body content of the target tab
(or the first tab when tab_id is omitted) with the rendered Markdown.

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateDocumentSectionMarkdown(ctx context.Context, in UpdateDocumentSectionMarkdownParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateDocumentSectionMarkdownParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateDocumentSectionMarkdown executes GOOGLEDOCS_UPDATE_DOCUMENT_SECTION_MARKDOWN (Update Document Section Markdown).

WARNING: This action inserts or replaces a section of the document with
rendered Markdown (and may overwrite or leave adjacent content depending on
start_index and end_index).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateDocumentStyle(ctx context.Context, in UpdateDocumentStyleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateDocumentStyleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateDocumentStyle executes GOOGLEDOCS_UPDATE_DOCUMENT_STYLE (Update Document Style).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateTabProperties(ctx context.Context, in UpdateTabPropertiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateTabPropertiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateTabProperties executes GOOGLEDOCS_UPDATE_TAB_PROPERTIES (Update Tab Properties).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateTableRowStyle(ctx context.Context, in UpdateTableRowStyleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateTableRowStyleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateTableRowStyle executes GOOGLEDOCS_UPDATE_TABLE_ROW_STYLE (Update Table Row Style).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadDriveFile(ctx context.Context, in UploadDriveFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadDriveFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadDriveFile executes GOOGLEDOCS_UPLOAD_DRIVE_FILE (Upload Drive File).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned Google Docs toolkit version.

#### `type CopyDocumentParams` (struct)

```go
type CopyDocumentParams struct {
	// Title: The title for the new copied document.
	Title string `json:"title,omitzero"`
	// DocumentID: The ID of the Google Document to be copied.
	DocumentID string `json:"document_id"`
	// IncludeSharedDrives: Whether to support copying documents from shared drives.
	IncludeSharedDrives *bool `json:"include_shared_drives,omitzero"`
}
```

CopyDocumentParams holds input parameters for [Client.CopyDocument] (GOOGLEDOCS_COPY_DOCUMENT).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: The title for the new copied document.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the Google Document to be copied.
- `IncludeSharedDrives` (`*bool`) — tag ``json:"include_shared_drives,omitzero"``: IncludeSharedDrives: Whether to support copying documents from shared drives.

#### `type CreateAndPopulateTableParams` (struct)

```go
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
```

CreateAndPopulateTableParams holds input parameters for [Client.CreateAndPopulateTable] (GOOGLEDOCS_CREATE_AND_POPULATE_TABLE).

**Campos:**

- `Rows` (`int64`) — tag ``json:"rows"``: Rows: The number of rows in the table.
- `Index` (`*int64`) — tag ``json:"index,omitzero"``: Index: The zero-based index where the table will be inserted, in UTF-16 code units.
- `TabID` (`string`) — tag ``json:"tabId,omitzero"``: TabID: The tab that the location is in.
- `Columns` (`int64`) — tag ``json:"columns"``: Columns: The number of columns in the table.
- `CellData` (`[][]any`) — tag ``json:"cellData"``: CellData: A 2D array (list of lists) containing the text content for each cell.
- `SegmentID` (`string`) — tag ``json:"segmentId,omitzero"``: SegmentID: The ID of the header, footer or footnote the location is in.
- `DocumentID` (`string`) — tag ``json:"documentId"``: DocumentID: The ID of the document to update.
- `InsertAtEndOfSegment` (`*bool`) — tag ``json:"insertAtEndOfSegment,omitzero"``: InsertAtEndOfSegment: If true, inserts the table at the end of the segment (document body, header, or footer specified by segment_id).

#### `type CreateBlankDocumentParams` (struct)

```go
type CreateBlankDocumentParams struct {
	// Title: The title of the document to create.
	Title string `json:"title"`
}
```

CreateBlankDocumentParams holds input parameters for [Client.CreateBlankDocument] (GOOGLEDOCS_CREATE_DOCUMENT2).

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title: The title of the document to create.

#### `type CreateDocumentMarkdownParams` (struct)

```go
type CreateDocumentMarkdownParams struct {
	// Title: The title for the new Google Docs document.
	Title string `json:"title"`
	// ImageAssets: Optional uploaded images that Markdown can reference by name.
	ImageAssets []json.RawMessage `json:"image_assets,omitzero"`
	// MarkdownText: The initial content for the document, formatted as Markdown.
	MarkdownText string `json:"markdown_text,omitzero"`
}
```

CreateDocumentMarkdownParams holds input parameters for [Client.CreateDocumentMarkdown] (GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN).

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title: The title for the new Google Docs document.
- `ImageAssets` (`[]json.RawMessage`) — tag ``json:"image_assets,omitzero"``: ImageAssets: Optional uploaded images that Markdown can reference by name.
- `MarkdownText` (`string`) — tag ``json:"markdown_text,omitzero"``: MarkdownText: The initial content for the document, formatted as Markdown.

#### `type CreateDocumentParams` (struct)

```go
type CreateDocumentParams struct {
	// Text: Optional initial text content to insert at the beginning of the new document.
	Text string `json:"text,omitzero"`
	// Title: Title for the new document, used as its filename in Google Drive.
	Title string `json:"title"`
}
```

CreateDocumentParams holds input parameters for [Client.CreateDocument] (GOOGLEDOCS_CREATE_DOCUMENT).

**Campos:**

- `Text` (`string`) — tag ``json:"text,omitzero"``: Text: Optional initial text content to insert at the beginning of the new document.
- `Title` (`string`) — tag ``json:"title"``: Title: Title for the new document, used as its filename in Google Drive.

#### `type CreateDriveFileParams` (struct)

```go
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
```

CreateDriveFileParams holds input parameters for [Client.CreateDriveFile] (GOOGLEDOCS_CREATE_DRIVE_FILE).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Name of the Drive item.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Drive partial-response field selector.
- `Starred` (`*bool`) — tag ``json:"starred,omitzero"``: Starred: Whether the item is starred.
- `MIMEType` (`string`) — tag ``json:"mime_type,omitzero"``: MIMEType: Drive MIME type, such as application/vnd.google-apps.folder.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitzero"``: Properties: Public custom properties.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: File description.
- `AppProperties` (`json.RawMessage`) — tag ``json:"app_properties,omitzero"``: AppProperties: Private app custom properties.
- `ParentFolderID` (`string`) — tag ``json:"parent_folder_id,omitzero"``: ParentFolderID: Parent Drive folder ID.
- `ShortcutTargetID` (`string`) — tag ``json:"shortcut_target_id,omitzero"``: ShortcutTargetID: Target ID when creating a Drive shortcut.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supports_all_drives,omitzero"``: SupportsAllDrives: Support My Drive and shared drives.

#### `type CreateFooterParams` (struct)

```go
type CreateFooterParams struct {
	// Type: The type of footer to create.
	Type string `json:"type"`
	// DocumentID: The ID of the document to create the footer in.
	DocumentID string `json:"document_id"`
	// SectionBreakLocation: The location of the SectionBreak immediately preceding the section whose SectionStyle this footer should belong to.
	SectionBreakLocation json.RawMessage `json:"section_break_location,omitzero"`
}
```

CreateFooterParams holds input parameters for [Client.CreateFooter] (GOOGLEDOCS_CREATE_FOOTER).

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type: The type of footer to create.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document to create the footer in.
- `SectionBreakLocation` (`json.RawMessage`) — tag ``json:"section_break_location,omitzero"``: SectionBreakLocation: The location of the SectionBreak immediately preceding the section whose SectionStyle this footer should belong to.

#### `type CreateFootnoteParams` (struct)

```go
type CreateFootnoteParams struct {
	// Location: Inserts the footnote reference at a specific index in the document.
	Location json.RawMessage `json:"location,omitzero"`
	// DocumentID: The ID of the document to create the footnote in.
	DocumentID string `json:"documentId"`
	// EndOfSegmentLocation: Inserts the footnote reference at the end of the document body.
	EndOfSegmentLocation json.RawMessage `json:"endOfSegmentLocation,omitzero"`
}
```

CreateFootnoteParams holds input parameters for [Client.CreateFootnote] (GOOGLEDOCS_CREATE_FOOTNOTE).

**Campos:**

- `Location` (`json.RawMessage`) — tag ``json:"location,omitzero"``: Location: Inserts the footnote reference at a specific index in the document.
- `DocumentID` (`string`) — tag ``json:"documentId"``: DocumentID: The ID of the document to create the footnote in.
- `EndOfSegmentLocation` (`json.RawMessage`) — tag ``json:"endOfSegmentLocation,omitzero"``: EndOfSegmentLocation: Inserts the footnote reference at the end of the document body.

#### `type CreateFromMarkdownInput` (struct)

```go
type CreateFromMarkdownInput struct {
	// Title is the required title for the new Google Document.
	Title string
	// Markdown is the required Markdown content to render into the document.
	// It is sent verbatim without trimming whitespace.
	Markdown string
	// ImageAssets holds optional image asset descriptors referenced by Markdown.
	ImageAssets []json.RawMessage
}
```

CreateFromMarkdownInput configures [Client.CreateFromMarkdown].

**Campos:**

- `Title` (`string`): Title is the required title for the new Google Document.
- `Markdown` (`string`): Markdown is the required Markdown content to render into the document.
- `ImageAssets` (`[]json.RawMessage`): ImageAssets holds optional image asset descriptors referenced by Markdown.

#### `type CreateFromMarkdownResult` (struct)

```go
type CreateFromMarkdownResult struct {
	// DocumentID is the Google Docs identifier of the created document.
	DocumentID string
	// Title is the document title returned by the service (or the requested
	// title when the response omits it).
	Title string
	// URL is the document URL returned by the service or derived from
	// DocumentID.
	URL string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the original JSON data returned by the tool.
	Raw json.RawMessage
}
```

CreateFromMarkdownResult holds the created document metadata and raw payload
returned by [Client.CreateFromMarkdown].

**Campos:**

- `DocumentID` (`string`): DocumentID is the Google Docs identifier of the created document.
- `Title` (`string`): Title is the document title returned by the service (or the requested
- `URL` (`string`): URL is the document URL returned by the service or derived from
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the original JSON data returned by the tool.

#### `type CreateHeaderParams` (struct)

```go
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
```

CreateHeaderParams holds input parameters for [Client.CreateHeader] (GOOGLEDOCS_CREATE_HEADER).

**Campos:**

- `Text` (`string`) — tag ``json:"text,omitzero"``: Text: Optional text content to add to the header after creation.
- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: The type of header to create.
- `DocumentID` (`string`) — tag ``json:"documentId"``: DocumentID: The ID of the document to create the header in.
- `SectionBreakLocation` (`json.RawMessage`) — tag ``json:"sectionBreakLocation,omitzero"``: SectionBreakLocation: The location of the SectionBreak which begins the section this header should belong to.

#### `type CreateNamedRangeParams` (struct)

```go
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
```

CreateNamedRangeParams holds input parameters for [Client.CreateNamedRange] (GOOGLEDOCS_CREATE_NAMED_RANGE).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The name for the new named range.
- `TabID` (`string`) — tag ``json:"tabId,omitzero"``: TabID: Optional. The ID of the document tab containing this range. When omitted, Google Docs applies the request to the first tab.
- `DocumentID` (`string`) — tag ``json:"documentId"``: DocumentID: The ID of the document where the named range will be created.
- `RangeEndIndex` (`int64`) — tag ``json:"rangeEndIndex"``: RangeEndIndex: The zero-based end index of the range.
- `RangeSegmentID` (`string`) — tag ``json:"rangeSegmentId,omitzero"``: RangeSegmentID: Optional. The ID of the header, footer, or footnote. Empty for document body.
- `RangeStartIndex` (`int64`) — tag ``json:"rangeStartIndex"``: RangeStartIndex: The zero-based start index of the range.

#### `type CreateParagraphBulletsParams` (struct)

```go
type CreateParagraphBulletsParams struct {
	// TabID: Optional tab ID to apply to createParagraphBullets.range.tabId.
	TabID string `json:"tabId,omitzero"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"document_id"`
	// CreateParagraphBullets: The request body for creating paragraph bullets in the document.
	CreateParagraphBullets json.RawMessage `json:"createParagraphBullets"`
}
```

CreateParagraphBulletsParams holds input parameters for [Client.CreateParagraphBullets] (GOOGLEDOCS_CREATE_PARAGRAPH_BULLETS).

**Campos:**

- `TabID` (`string`) — tag ``json:"tabId,omitzero"``: TabID: Optional tab ID to apply to createParagraphBullets.range.tabId.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document to update.
- `CreateParagraphBullets` (`json.RawMessage`) — tag ``json:"createParagraphBullets"``: CreateParagraphBullets: The request body for creating paragraph bullets in the document.

#### `type CreateTabParams` (struct)

```go
type CreateTabParams struct {
	// DocumentID: The unique identifier of the Google Docs document where the tab will be created.
	DocumentID string `json:"document_id"`
	// TabProperties: Properties of a tab to be created.
	TabProperties json.RawMessage `json:"tab_properties,omitzero"`
}
```

CreateTabParams holds input parameters for [Client.CreateTab] (GOOGLEDOCS_CREATE_TAB).

**Campos:**

- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The unique identifier of the Google Docs document where the tab will be created.
- `TabProperties` (`json.RawMessage`) — tag ``json:"tab_properties,omitzero"``: TabProperties: Properties of a tab to be created.

#### `type DeleteContentRangeParams` (struct)

```go
type DeleteContentRangeParams struct {
	// Range: The range of content to delete.
	Range json.RawMessage `json:"range"`
	// DocumentID: The ID of the document from which to delete content.
	DocumentID string `json:"document_id"`
}
```

DeleteContentRangeParams holds input parameters for [Client.DeleteContentRange] (GOOGLEDOCS_DELETE_CONTENT_RANGE).

**Campos:**

- `Range` (`json.RawMessage`) — tag ``json:"range"``: Range: The range of content to delete.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document from which to delete content.

#### `type DeleteFooterParams` (struct)

```go
type DeleteFooterParams struct {
	// TabID: The tab that contains the footer to delete.
	TabID string `json:"tab_id,omitzero"`
	// FooterID: The ID of the footer to delete.
	FooterID string `json:"footer_id"`
	// DocumentID: The ID of the document to delete the footer from.
	DocumentID string `json:"document_id"`
}
```

DeleteFooterParams holds input parameters for [Client.DeleteFooter] (GOOGLEDOCS_DELETE_FOOTER).

**Campos:**

- `TabID` (`string`) — tag ``json:"tab_id,omitzero"``: TabID: The tab that contains the footer to delete.
- `FooterID` (`string`) — tag ``json:"footer_id"``: FooterID: The ID of the footer to delete.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document to delete the footer from.

#### `type DeleteHeaderParams` (struct)

```go
type DeleteHeaderParams struct {
	// TabID: The tab containing the header to delete.
	TabID string `json:"tab_id,omitzero"`
	// HeaderID: The ID of the header to delete.
	HeaderID string `json:"header_id"`
	// DocumentID: The ID of the document from which to delete the header.
	DocumentID string `json:"document_id"`
}
```

DeleteHeaderParams holds input parameters for [Client.DeleteHeader] (GOOGLEDOCS_DELETE_HEADER).

**Campos:**

- `TabID` (`string`) — tag ``json:"tab_id,omitzero"``: TabID: The tab containing the header to delete.
- `HeaderID` (`string`) — tag ``json:"header_id"``: HeaderID: The ID of the header to delete.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document from which to delete the header.

#### `type DeleteNamedRangeParams` (struct)

```go
type DeleteNamedRangeParams struct {
	// DocumentID: The ID of the document.
	DocumentID string `json:"document_id"`
	// DeleteNamedRange: Specifies the named range to delete.
	DeleteNamedRange json.RawMessage `json:"deleteNamedRange"`
}
```

DeleteNamedRangeParams holds input parameters for [Client.DeleteNamedRange] (GOOGLEDOCS_DELETE_NAMED_RANGE).

**Campos:**

- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document.
- `DeleteNamedRange` (`json.RawMessage`) — tag ``json:"deleteNamedRange"``: DeleteNamedRange: Specifies the named range to delete.

#### `type DeleteParagraphBulletsParams` (struct)

```go
type DeleteParagraphBulletsParams struct {
	// Range: The range of the document from which to delete paragraph bullets.
	Range json.RawMessage `json:"range"`
	// TabID: The ID of the tab the range is in.
	TabID string `json:"tab_id,omitzero"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"document_id"`
}
```

DeleteParagraphBulletsParams holds input parameters for [Client.DeleteParagraphBullets] (GOOGLEDOCS_DELETE_PARAGRAPH_BULLETS).

**Campos:**

- `Range` (`json.RawMessage`) — tag ``json:"range"``: Range: The range of the document from which to delete paragraph bullets.
- `TabID` (`string`) — tag ``json:"tab_id,omitzero"``: TabID: The ID of the tab the range is in.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document to update.

#### `type DeleteTabParams` (struct)

```go
type DeleteTabParams struct {
	// TabID: The ID of the tab to delete.
	TabID string `json:"tab_id"`
	// DocumentID: The ID of the document containing the tab to delete.
	DocumentID string `json:"document_id"`
}
```

DeleteTabParams holds input parameters for [Client.DeleteTab] (GOOGLEDOCS_DELETE_TAB).

**Campos:**

- `TabID` (`string`) — tag ``json:"tab_id"``: TabID: The ID of the tab to delete.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document containing the tab to delete.

#### `type DeleteTableColumnParams` (struct)

```go
type DeleteTableColumnParams struct {
	// Requests: A list of requests to be applied to the document.
	Requests []json.RawMessage `json:"requests"`
	// DocumentID: The ID of the document to delete the table column from.
	DocumentID string `json:"document_id"`
}
```

DeleteTableColumnParams holds input parameters for [Client.DeleteTableColumn] (GOOGLEDOCS_DELETE_TABLE_COLUMN).

**Campos:**

- `Requests` (`[]json.RawMessage`) — tag ``json:"requests"``: Requests: A list of requests to be applied to the document.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document to delete the table column from.

#### `type DeleteTableRowParams` (struct)

```go
type DeleteTableRowParams struct {
	// DocumentID: The ID of the document.
	DocumentID string `json:"documentId"`
	// TableCellLocation: The reference table cell location from which the row will be deleted.
	TableCellLocation json.RawMessage `json:"tableCellLocation"`
}
```

DeleteTableRowParams holds input parameters for [Client.DeleteTableRow] (GOOGLEDOCS_DELETE_TABLE_ROW).

**Campos:**

- `DocumentID` (`string`) — tag ``json:"documentId"``: DocumentID: The ID of the document.
- `TableCellLocation` (`json.RawMessage`) — tag ``json:"tableCellLocation"``: TableCellLocation: The reference table cell location from which the row will be deleted.

#### `type ExportDocumentPDFParams` (struct)

```go
type ExportDocumentPDFParams struct {
	// FileID: The ID of the Google Docs file to export as PDF.
	FileID string `json:"file_id"`
	// Filename: Optional suggested filename for the exported PDF (e.g., 'report.pdf').
	Filename string `json:"filename,omitzero"`
}
```

ExportDocumentPDFParams holds input parameters for [Client.ExportDocumentPDF] (GOOGLEDOCS_EXPORT_DOCUMENT_AS_PDF).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the Google Docs file to export as PDF.
- `Filename` (`string`) — tag ``json:"filename,omitzero"``: Filename: Optional suggested filename for the exported PDF (e.g., 'report.pdf').

#### `type ExportPDFInput` (struct)

```go
type ExportPDFInput struct {
	// DocumentID is the required Google Document ID to export.
	DocumentID string
	// Filename is the optional desired output filename (for example,
	// "proposal.pdf").
	Filename string
	// IdleTimeout bounds network inactivity in [Client.ExportPDFTo] while
	// connecting, waiting for headers, and reading from a signed download URL.
	// Defaults to [DefaultDownloadIdleTimeout]. Ignored by [Client.ExportPDF].
	IdleTimeout time.Duration
	// MaxBytes caps the maximum PDF byte size written by [Client.ExportPDFTo].
	// Defaults to [MaxPDFExportBytes] (10 MiB). Ignored by [Client.ExportPDF].
	MaxBytes int64
}
```

ExportPDFInput configures [Client.ExportPDF] and [Client.ExportPDFTo].

**Campos:**

- `DocumentID` (`string`): DocumentID is the required Google Document ID to export.
- `Filename` (`string`): Filename is the optional desired output filename (for example,
- `IdleTimeout` (`time.Duration`): IdleTimeout bounds network inactivity in [Client.ExportPDFTo] while
- `MaxBytes` (`int64`): MaxBytes caps the maximum PDF byte size written by [Client.ExportPDFTo].

#### `type ExportPDFResult` (struct)

```go
type ExportPDFResult struct {
	// DocumentID is the exported Google Document ID.
	DocumentID string
	// FileName is the exported PDF filename when reported or requested.
	FileName string
	// MIMEType is the reported MIME type (default "application/pdf" when bytes
	// are decoded without an explicit type).
	MIMEType string
	// Data holds the decoded PDF bytes when the tool returned inline base64
	// content.
	Data []byte
	// FilePath holds the local or temporary file path returned by Composio
	// when the PDF is delivered as a file path reference.
	FilePath string
	// DownloadURL holds the signed download URL (such as an S3 URL) when
	// returned by the tool. It is omitted from [ExportPDFResult.String] and
	// never appears in errors.
	DownloadURL string
	// Size is the file size in bytes when reported or derived from Data.
	Size int64
	// BytesWritten is the number of bytes written by [Client.ExportPDFTo].
	BytesWritten int64
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the original JSON data returned by the tool.
	Raw json.RawMessage
}
```

ExportPDFResult holds the exported PDF bytes or file reference returned by
[Client.ExportPDF] or [Client.ExportPDFTo]. Signed URLs and raw PDF bytes
are omitted from [ExportPDFResult.String].

**Campos:**

- `DocumentID` (`string`): DocumentID is the exported Google Document ID.
- `FileName` (`string`): FileName is the exported PDF filename when reported or requested.
- `MIMEType` (`string`): MIMEType is the reported MIME type (default "application/pdf" when bytes
- `Data` (`[]byte`): Data holds the decoded PDF bytes when the tool returned inline base64
- `FilePath` (`string`): FilePath holds the local or temporary file path returned by Composio
- `DownloadURL` (`string`): DownloadURL holds the signed download URL (such as an S3 URL) when
- `Size` (`int64`): Size is the file size in bytes when reported or derived from Data.
- `BytesWritten` (`int64`): BytesWritten is the number of bytes written by [Client.ExportPDFTo].
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the original JSON data returned by the tool.

**Métodos:**

```go
func (r ExportPDFResult) String() string
```

- **Retornos:** `string`

String returns a log-safe summary of r without exposing any signed URL or
PDF byte content.

#### `type FillTemplateInput` (struct)

```go
type FillTemplateInput struct {
	// TemplateID is the source Google Document ID to copy before replacing
	// placeholders. Mutually exclusive with DocumentID.
	TemplateID string
	// DocumentID is an existing Google Document ID to modify in place.
	// Mutually exclusive with TemplateID.
	DocumentID string
	// Title is the optional title for the copied document when TemplateID is
	// set.
	Title string
	// IncludeSharedDrives controls whether shared drives are included when
	// copying TemplateID.
	IncludeSharedDrives *bool
	// Values maps placeholder names (such as "cliente" or "{{cliente}}") to
	// their replacement text. Keys are wrapped in "{{" and "}}" automatically
	// unless RawKeys is true or the key is already wrapped. Replacement values
	// are sent verbatim without trimming whitespace.
	Values map[string]string
	// MatchCase controls case-sensitive matching during replacement.
	MatchCase *bool
	// RawKeys disables automatic "{{...}}" wrapping for keys in Values.
	RawKeys bool
	// TabIDs restricts replacements to specific document tab IDs when set.
	TabIDs []string
}
```

FillTemplateInput configures [Client.FillTemplate].

**Campos:**

- `TemplateID` (`string`): TemplateID is the source Google Document ID to copy before replacing
- `DocumentID` (`string`): DocumentID is an existing Google Document ID to modify in place.
- `Title` (`string`): Title is the optional title for the copied document when TemplateID is
- `IncludeSharedDrives` (`*bool`): IncludeSharedDrives controls whether shared drives are included when
- `Values` (`map[string]string`): Values maps placeholder names (such as "cliente" or "{{cliente}}") to
- `MatchCase` (`*bool`): MatchCase controls case-sensitive matching during replacement.
- `RawKeys` (`bool`): RawKeys disables automatic "{{...}}" wrapping for keys in Values.
- `TabIDs` (`[]string`): TabIDs restricts replacements to specific document tab IDs when set.

#### `type FillTemplateResult` (struct)

```go
type FillTemplateResult struct {
	// DocumentID is the ID of the copied or updated Google Document.
	DocumentID string
	// Title is the document title when available.
	Title string
	// URL is the document URL when available or derived from DocumentID.
	URL string
	// Replaced maps each verified placeholder string to the number of
	// occurrences replaced.
	Replaced map[string]int
	// Unmatched lists every verified placeholder string that had zero
	// occurrences replaced, in sorted order.
	Unmatched []string
	// Unverified lists every completed placeholder string whose tool response
	// omitted occurrence count information (neither occurrencesChanged nor
	// replies.replaceAllText), in sorted order.
	Unverified []string
	// Remaining lists placeholders that were not completed when a replacement
	// step failed partway through (including the failing placeholder), so the
	// caller can resume on DocumentID without creating another copy.
	Remaining []string
	// LogID is the Composio log identifier from the last executed tool call.
	LogID string
	// Raw is the original JSON data from the last executed tool call.
	Raw json.RawMessage
}
```

FillTemplateResult holds the target document metadata, per-placeholder
replacement counts, unmatched placeholders, and any remaining placeholders
returned by [Client.FillTemplate].

**Campos:**

- `DocumentID` (`string`): DocumentID is the ID of the copied or updated Google Document.
- `Title` (`string`): Title is the document title when available.
- `URL` (`string`): URL is the document URL when available or derived from DocumentID.
- `Replaced` (`map[string]int`): Replaced maps each verified placeholder string to the number of
- `Unmatched` (`[]string`): Unmatched lists every verified placeholder string that had zero
- `Unverified` (`[]string`): Unverified lists every completed placeholder string whose tool response
- `Remaining` (`[]string`): Remaining lists placeholders that were not completed when a replacement
- `LogID` (`string`): LogID is the Composio log identifier from the last executed tool call.
- `Raw` (`json.RawMessage`): Raw is the original JSON data from the last executed tool call.

#### `type GetDocumentEndIndexParams` (struct)

```go
type GetDocumentEndIndexParams struct {
	// TabID: The ID of the document tab to get the end index from.
	TabID string `json:"tab_id,omitzero"`
	// SegmentID: The ID of the header, footer, or footnote segment to get the end index for.
	SegmentID string `json:"segment_id,omitzero"`
	// DocumentID: The ID of the document to retrieve the end index from.
	DocumentID string `json:"document_id"`
}
```

GetDocumentEndIndexParams holds input parameters for [Client.GetDocumentEndIndex] (GOOGLEDOCS_GET_DOCUMENT_END_INDEX).

**Campos:**

- `TabID` (`string`) — tag ``json:"tab_id,omitzero"``: TabID: The ID of the document tab to get the end index from.
- `SegmentID` (`string`) — tag ``json:"segment_id,omitzero"``: SegmentID: The ID of the header, footer, or footnote segment to get the end index for.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document to retrieve the end index from.

#### `type GetDocumentParams` (struct)

```go
type GetDocumentParams struct {
	// ID: The unique identifier for a native Google Docs document (typically a 44-character alphanumeric string).
	ID string `json:"id"`
	// IncludeTabsContent: When true, request includeTabsContent=true so the response includes document.tabs with content for all tabs.
	IncludeTabsContent *bool `json:"includeTabsContent,omitzero"`
}
```

GetDocumentParams holds input parameters for [Client.GetDocument] (GOOGLEDOCS_GET_DOCUMENT_BY_ID).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique identifier for a native Google Docs document (typically a 44-character alphanumeric string).
- `IncludeTabsContent` (`*bool`) — tag ``json:"includeTabsContent,omitzero"``: IncludeTabsContent: When true, request includeTabsContent=true so the response includes document.tabs with content for all tabs.

#### `type GetDocumentPlaintextParams` (struct)

```go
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
```

GetDocumentPlaintextParams holds input parameters for [Client.GetDocumentPlaintext] (GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT).

**Campos:**

- `TabIDs` (`[]string`) — tag ``json:"tab_ids,omitzero"``: TabIDs: Optional tab IDs to include when include_tabs_content=true.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The unique identifier for the Google Document.
- `IncludeTables` (`*bool`) — tag ``json:"include_tables,omitzero"``: IncludeTables: Whether to include table content in the plain text output.
- `IncludeFooters` (`*bool`) — tag ``json:"include_footers,omitzero"``: IncludeFooters: Whether to include footer text in the plain text output.
- `IncludeHeaders` (`*bool`) — tag ``json:"include_headers,omitzero"``: IncludeHeaders: Whether to include header text in the plain text output.
- `IncludeFootnotes` (`*bool`) — tag ``json:"include_footnotes,omitzero"``: IncludeFootnotes: Whether to include footnote text in the plain text output.
- `TableRowDelimiter` (`string`) — tag ``json:"table_row_delimiter,omitzero"``: TableRowDelimiter: The delimiter to use between table rows (default: newline character).
- `IncludeTabsContent` (`*bool`) — tag ``json:"include_tabs_content,omitzero"``: IncludeTabsContent: When true, fetch the document using includeTabsContent=true query parameter to render all tabs.
- `TableCellDelimiter` (`string`) — tag ``json:"table_cell_delimiter,omitzero"``: TableCellDelimiter: The delimiter to use between table cells (default: tab character).

#### `type GetDriveFileMetadataParams` (struct)

```go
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
```

GetDriveFileMetadataParams holds input parameters for [Client.GetDriveFileMetadata] (GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Drive partial-response field selector.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: Opaque Google Drive file ID.
- `IncludeLabels` (`string`) — tag ``json:"includeLabels,omitzero"``: IncludeLabels: Comma-separated label IDs to include in labelInfo.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the request supports files in My Drive and shared drives.
- `IncludePermissionsForView` (`string`) — tag ``json:"includePermissionsForView,omitzero"``: IncludePermissionsForView: Include permissions for the published view.

#### `type GetSpreadsheetValuesParams` (struct)

```go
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
```

GetSpreadsheetValuesParams holds input parameters for [Client.GetSpreadsheetValues] (GOOGLEDOCS_GET_DOCS_SPREADSHEET_VALUES).

**Campos:**

- `Range` (`string`) — tag ``json:"range"``: Range: An A1 or R1C1 notation range to read, including a sheet name when needed, such as 'Sheet1!A1:D100'.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The Google Sheets spreadsheet ID from the spreadsheet URL.
- `MajorDimension` (`string`) — tag ``json:"major_dimension,omitzero"``: MajorDimension: Whether the outer values array represents rows or columns.
- `ValueRenderOption` (`string`) — tag ``json:"value_render_option,omitzero"``: ValueRenderOption: How cell values are represented in the response.
- `DateTimeRenderOption` (`string`) — tag ``json:"date_time_render_option,omitzero"``: DateTimeRenderOption: How dates, times, and durations are represented when value_render_option is UNFORMATTED_VALUE.

#### `type InsertImageInTableCellParams` (struct)

```go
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
```

InsertImageInTableCellParams holds input parameters for [Client.InsertImageInTableCell] (GOOGLEDOCS_INSERT_IMAGE_IN_TABLE_CELL).

**Campos:**

- `URI` (`string`) — tag ``json:"uri"``: URI: The URI of the image to insert.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document containing the table.
- `ObjectSize` (`json.RawMessage`) — tag ``json:"object_size,omitzero"``: ObjectSize: The size of the image.
- `CellContentIndex` (`*int64`) — tag ``json:"cell_content_index,omitzero"``: CellContentIndex: The zero-based offset within the table cell's content where the image should be inserted.
- `TableCellLocation` (`json.RawMessage`) — tag ``json:"table_cell_location"``: TableCellLocation: The location of the table cell where the image should be inserted.

#### `type InsertInlineImageParams` (struct)

```go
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
```

InsertInlineImageParams holds input parameters for [Client.InsertInlineImage] (GOOGLEDOCS_INSERT_INLINE_IMAGE).

**Campos:**

- `URI` (`string`) — tag ``json:"uri"``: URI: The URI of the image.
- `Location` (`json.RawMessage`) — tag ``json:"location"``: Location: The location in the document to insert the image.
- `DocumentID` (`string`) — tag ``json:"documentId"``: DocumentID: The ID of the document to update.
- `ObjectSize` (`json.RawMessage`) — tag ``json:"objectSize,omitzero"``: ObjectSize: The size of the image.

#### `type InsertPageBreakParams` (struct)

```go
type InsertPageBreakParams struct {
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"documentId"`
	// InsertPageBreak: The details for the insertPageBreak request.
	InsertPageBreak string `json:"insertPageBreak"`
}
```

InsertPageBreakParams holds input parameters for [Client.InsertPageBreak] (GOOGLEDOCS_INSERT_PAGE_BREAK).

**Campos:**

- `DocumentID` (`string`) — tag ``json:"documentId"``: DocumentID: The ID of the document to update.
- `InsertPageBreak` (`string`) — tag ``json:"insertPageBreak"``: InsertPageBreak: The details for the insertPageBreak request.

#### `type InsertTableColumnParams` (struct)

```go
type InsertTableColumnParams struct {
	// Requests: A list of insert table column requests.
	Requests []json.RawMessage `json:"requests"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"document_id"`
}
```

InsertTableColumnParams holds input parameters for [Client.InsertTableColumn] (GOOGLEDOCS_INSERT_TABLE_COLUMN).

**Campos:**

- `Requests` (`[]json.RawMessage`) — tag ``json:"requests"``: Requests: A list of insert table column requests.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document to update.

#### `type InsertTableParams` (struct)

```go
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
```

InsertTableParams holds input parameters for [Client.InsertTable] (GOOGLEDOCS_INSERT_TABLE_ACTION).

**Campos:**

- `Rows` (`int64`) — tag ``json:"rows"``: Rows: The number of rows in the table.
- `Index` (`*int64`) — tag ``json:"index,omitzero"``: Index: The zero-based index where the table will be inserted, in UTF-16 code units.
- `TabID` (`string`) — tag ``json:"tabId,omitzero"``: TabID: The tab that the location is in.
- `Columns` (`int64`) — tag ``json:"columns"``: Columns: The number of columns in the table.
- `SegmentID` (`string`) — tag ``json:"segmentId,omitzero"``: SegmentID: The ID of the header, footer or footnote the location is in.
- `DocumentID` (`string`) — tag ``json:"documentId"``: DocumentID: The ID of the document to update.
- `InsertAtEndOfSegment` (`*bool`) — tag ``json:"insertAtEndOfSegment,omitzero"``: InsertAtEndOfSegment: If true, inserts the table at the end of the segment (document body, header, or footer specified by segment_id).

#### `type InsertTableRowParams` (struct)

```go
type InsertTableRowParams struct {
	// Requests: A list of insert table row requests.
	Requests []json.RawMessage `json:"requests"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"document_id"`
}
```

InsertTableRowParams holds input parameters for [Client.InsertTableRow] (GOOGLEDOCS_INSERT_TABLE_ROW).

**Campos:**

- `Requests` (`[]json.RawMessage`) — tag ``json:"requests"``: Requests: A list of insert table row requests.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document to update.

#### `type InsertTextInTableCellParams` (struct)

```go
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
```

InsertTextInTableCellParams holds input parameters for [Client.InsertTextInTableCell] (GOOGLEDOCS_INSERT_TEXT_IN_TABLE_CELL).

**Campos:**

- `Text` (`string`) — tag ``json:"text"``: Text: The text to insert into the table cell.
- `TabID` (`string`) — tag ``json:"tabId,omitzero"``: TabID: The ID of the document tab containing the table.
- `RowIndex` (`int64`) — tag ``json:"row_index"``: RowIndex: The zero-based row index of the target cell (0 for first row, 1 for second row, etc.).
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document containing the table.
- `ColumnIndex` (`int64`) — tag ``json:"column_index"``: ColumnIndex: The zero-based column index of the target cell (0 for first column, 1 for second column, etc.).
- `TableStartIndex` (`int64`) — tag ``json:"table_start_index"``: TableStartIndex: The zero-based index where the target table starts in the document, in UTF-16 code units.

#### `type InsertTextParams` (struct)

```go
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
```

InsertTextParams holds input parameters for [Client.InsertText] (GOOGLEDOCS_INSERT_TEXT_ACTION).

**Campos:**

- `TabID` (`string`) — tag ``json:"tab_id,omitzero"``: TabID: The ID of the document tab to insert text into.
- `SegmentID` (`string`) — tag ``json:"segment_id,omitzero"``: SegmentID: The ID of the header, footer or footnote to insert text into.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document to insert text into.
- `AppendToEnd` (`*bool`) — tag ``json:"append_to_end,omitzero"``: AppendToEnd: Set to true to append text to the end of the document body.
- `TextToInsert` (`string`) — tag ``json:"text_to_insert"``: TextToInsert: The string of text to insert.
- `InsertionIndex` (`*int64`) — tag ``json:"insertion_index,omitzero"``: InsertionIndex: The zero-based UTF-16 code unit index where text will be inserted.

#### `type ListDrivePermissionsParams` (struct)

```go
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
```

ListDrivePermissionsParams holds input parameters for [Client.ListDrivePermissions] (GOOGLEDOCS_LIST_DRIVE_ITEM_PERMISSIONS).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Drive partial-response selector for the permission page.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: Opaque Drive file or shared drive ID.
- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: Maximum number of permissions to return on this page (1-100).
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Token from a prior next_page_token for the next page.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the request supports My Drive and shared drives.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"useDomainAdminAccess,omitzero"``: UseDomainAdminAccess: Use eligible Workspace administrator access for a shared drive.
- `IncludePermissionsForView` (`string`) — tag ``json:"includePermissionsForView,omitzero"``: IncludePermissionsForView: Include permissions for the published view.

#### `type ListSpreadsheetChartsParams` (struct)

```go
type ListSpreadsheetChartsParams struct {
	// SpreadsheetID: The ID of the Google Sheets spreadsheet from which to retrieve charts.
	SpreadsheetID string `json:"spreadsheet_id"`
}
```

ListSpreadsheetChartsParams holds input parameters for [Client.ListSpreadsheetCharts] (GOOGLEDOCS_LIST_SPREADSHEET_CHARTS).

**Campos:**

- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the Google Sheets spreadsheet from which to retrieve charts.

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a Google Docs [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every Google Docs tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every Google Docs
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio Google Docs toolkit version
(default [DefaultVersion]).

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Google Docs tool slug.
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by the execution.
	Message string
	// Code is the upstream error code or reason extracted from the provider
	// payload when available.
	Code string
	// Status is the upstream HTTP status code when reported.
	Status int
	// Data holds the raw JSON data payload returned alongside the failure,
	// already redacted of request secrets by the Composio base client.
	Data json.RawMessage
	// Err is the underlying [*composio.ToolExecutionError].
	Err *composio.ToolExecutionError
}
```

ProviderError represents a failure that originated in the Google Docs API
while executing a Composio Google Docs tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream provider fields such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Google Docs tool slug.
- `LogID` (`string`): LogID is the Composio execution log identifier for debugging.
- `Message` (`string`): Message is the sanitized error message reported by the execution.
- `Code` (`string`): Code is the upstream error code or reason extracted from the provider
- `Status` (`int`): Status is the upstream HTTP status code when reported.
- `Data` (`json.RawMessage`): Data holds the raw JSON data payload returned alongside the failure,
- `Err` (`*composio.ToolExecutionError`): Err is the underlying [*composio.ToolExecutionError].

**Métodos:**

```go
func (e *ProviderError) Error() string
```

- **Retornos:** `string`

Error implements the error interface with bounded length and sanitized text.

```go
func (e *ProviderError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches [ErrProviderAPI] or
[composio.ErrProviderError].

```go
func (e *ProviderError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying [*composio.ToolExecutionError] so callers can
inspect it with [errors.Is] and [errors.As].

#### `type ReadTextInput` (struct)

```go
type ReadTextInput struct {
	// DocumentID is the required Google Document ID to read.
	DocumentID string
	// IncludeHeaders includes header text when set.
	IncludeHeaders *bool
	// IncludeFooters includes footer text when set.
	IncludeFooters *bool
	// IncludeFootnotes includes footnote text when set.
	IncludeFootnotes *bool
	// IncludeTables includes table cell text when set.
	IncludeTables *bool
	// IncludeTabsContent includes content from all document tabs when set.
	IncludeTabsContent *bool
	// TabIDs filters specific tabs when IncludeTabsContent is true.
	TabIDs []string
}
```

ReadTextInput configures [Client.ReadText].

**Campos:**

- `DocumentID` (`string`): DocumentID is the required Google Document ID to read.
- `IncludeHeaders` (`*bool`): IncludeHeaders includes header text when set.
- `IncludeFooters` (`*bool`): IncludeFooters includes footer text when set.
- `IncludeFootnotes` (`*bool`): IncludeFootnotes includes footnote text when set.
- `IncludeTables` (`*bool`): IncludeTables includes table cell text when set.
- `IncludeTabsContent` (`*bool`): IncludeTabsContent includes content from all document tabs when set.
- `TabIDs` (`[]string`): TabIDs filters specific tabs when IncludeTabsContent is true.

#### `type ReadTextResult` (struct)

```go
type ReadTextResult struct {
	// DocumentID is the requested Google Document ID.
	DocumentID string
	// Title is the document title when returned by the tool.
	Title string
	// Text is the extracted document plaintext, preserved verbatim without
	// trimming whitespace.
	Text string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the original JSON data returned by the tool.
	Raw json.RawMessage
}
```

ReadTextResult holds the extracted plaintext and raw response returned by
[Client.ReadText].

**Campos:**

- `DocumentID` (`string`): DocumentID is the requested Google Document ID.
- `Title` (`string`): Title is the document title when returned by the tool.
- `Text` (`string`): Text is the extracted document plaintext, preserved verbatim without
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the original JSON data returned by the tool.

#### `type ReplaceAllTextParams` (struct)

```go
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
```

ReplaceAllTextParams holds input parameters for [Client.ReplaceAllText] (GOOGLEDOCS_REPLACE_ALL_TEXT).

**Campos:**

- `TabIDs` (`[]string`) — tag ``json:"tab_ids,omitzero"``: TabIDs: Optional. A list of specific tab IDs to perform the replacement on. If not provided, replacement occurs on all tabs.
- `FindText` (`string`) — tag ``json:"find_text"``: FindText: The text to search for in the document.
- `MatchCase` (`*bool`) — tag ``json:"match_case,omitzero"``: MatchCase: Indicates whether the search should be case sensitive.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document to update.
- `ReplaceText` (`string`) — tag ``json:"replace_text"``: ReplaceText: The text that will replace the matched text.
- `SearchByRegex` (`*bool`) — tag ``json:"search_by_regex,omitzero"``: SearchByRegex: Optional. If True, the find_text is treated as a regular expression. Defaults to False.

#### `type ReplaceImageParams` (struct)

```go
type ReplaceImageParams struct {
	// DocumentID: The ID of the document containing the image to replace.
	DocumentID string `json:"document_id"`
	// ReplaceImage: The details of the image replacement request.
	ReplaceImage json.RawMessage `json:"replace_image"`
}
```

ReplaceImageParams holds input parameters for [Client.ReplaceImage] (GOOGLEDOCS_REPLACE_IMAGE).

**Campos:**

- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document containing the image to replace.
- `ReplaceImage` (`json.RawMessage`) — tag ``json:"replace_image"``: ReplaceImage: The details of the image replacement request.

#### `type SearchDocumentsParams` (struct)

```go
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
```

SearchDocumentsParams holds input parameters for [Client.SearchDocuments] (GOOGLEDOCS_SEARCH_DOCUMENTS).

**Campos:**

- `Query` (`string`) — tag ``json:"query,omitzero"``: Query: Search query to filter documents.
- `OrderBy` (`string`) — tag ``json:"order_by,omitzero"``: OrderBy: Order results by field.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Token for continuing a previous search request on the next page.
- `MaxResults` (`*int64`) — tag ``json:"max_results,omitzero"``: MaxResults: Maximum number of documents to return per page (1-100).
- `StarredOnly` (`*bool`) — tag ``json:"starred_only,omitzero"``: StarredOnly: Whether to return only starred documents.
- `CreatedAfter` (`string`) — tag ``json:"created_after,omitzero"``: CreatedAfter: Return documents created after this date.
- `ModifiedAfter` (`string`) — tag ``json:"modified_after,omitzero"``: ModifiedAfter: Return documents modified after this date.
- `SharedWithMe` (`*bool`) — tag ``json:"shared_with_me,omitzero"``: SharedWithMe: Whether to return only documents shared with the current user.
- `IncludeTrashed` (`*bool`) — tag ``json:"include_trashed,omitzero"``: IncludeTrashed: Whether to include documents in trash.
- `ResponseDetail` (`string`) — tag ``json:"response_detail,omitzero"``: ResponseDetail: Level of detail in the response.
- `IncludeSharedDrives` (`*bool`) — tag ``json:"include_shared_drives,omitzero"``: IncludeSharedDrives: Whether to include documents from shared drives you have access to.

#### `type ToolResult` (struct)

```go
type ToolResult struct {
	// LogID is the Composio execution log identifier.
	LogID string
	// Data holds the raw JSON data returned by the tool.
	Data json.RawMessage
	// SessionInfo holds any session metadata returned alongside the execution.
	SessionInfo json.RawMessage
}
```

ToolResult holds the structured output returned by a Composio Google Docs
tool execution.

**Campos:**

- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Data` (`json.RawMessage`): Data holds the raw JSON data returned by the tool.
- `SessionInfo` (`json.RawMessage`): SessionInfo holds any session metadata returned alongside the execution.

**Métodos:**

```go
func (r ToolResult) Decode(dst any) error
```

- **Parâmetros:** `dst any`
- **Retornos:** `error`

Decode unmarshals r.Data (handling both JSON objects and JSON-encoded
strings) into dst.

#### `type UnmergeTableCellsParams` (struct)

```go
type UnmergeTableCellsParams struct {
	// DocumentID: The ID of the document to unmerge table cells in.
	DocumentID string `json:"documentId"`
	// TableRange: The table range specifying which cells of the table to unmerge.
	TableRange json.RawMessage `json:"tableRange"`
}
```

UnmergeTableCellsParams holds input parameters for [Client.UnmergeTableCells] (GOOGLEDOCS_UNMERGE_TABLE_CELLS).

**Campos:**

- `DocumentID` (`string`) — tag ``json:"documentId"``: DocumentID: The ID of the document to unmerge table cells in.
- `TableRange` (`json.RawMessage`) — tag ``json:"tableRange"``: TableRange: The table range specifying which cells of the table to unmerge.

#### `type UpdateDocumentBatchParams` (struct)

```go
type UpdateDocumentBatchParams struct {
	// Requests: A list of updates to apply to the document.
	Requests []json.RawMessage `json:"requests"`
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"document_id"`
	// WriteControl: Provides control over how write requests are executed.
	WriteControl json.RawMessage `json:"write_control,omitzero"`
}
```

UpdateDocumentBatchParams holds input parameters for [Client.UpdateDocumentBatch] (GOOGLEDOCS_UPDATE_DOCUMENT_BATCH).

**Campos:**

- `Requests` (`[]json.RawMessage`) — tag ``json:"requests"``: Requests: A list of updates to apply to the document.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document to update.
- `WriteControl` (`json.RawMessage`) — tag ``json:"write_control,omitzero"``: WriteControl: Provides control over how write requests are executed.

#### `type UpdateDocumentMarkdownParams` (struct)

```go
type UpdateDocumentMarkdownParams struct {
	// ID: The unique identifier for the Google Docs document to update.
	ID string `json:"id"`
	// TabID: Optional tab ID to replace with the rendered Markdown.
	TabID string `json:"tab_id,omitzero"`
	// Markdown: Markdown content that will replace the document's entire existing content.
	Markdown string `json:"markdown"`
}
```

UpdateDocumentMarkdownParams holds input parameters for [Client.UpdateDocumentMarkdown] (GOOGLEDOCS_UPDATE_DOCUMENT_MARKDOWN).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique identifier for the Google Docs document to update.
- `TabID` (`string`) — tag ``json:"tab_id,omitzero"``: TabID: Optional tab ID to replace with the rendered Markdown.
- `Markdown` (`string`) — tag ``json:"markdown"``: Markdown: Markdown content that will replace the document's entire existing content.

#### `type UpdateDocumentParams` (struct)

```go
type UpdateDocumentParams struct {
	// EditDocs: (Required) A list of requests to execute on the document.
	EditDocs []json.RawMessage `json:"edit_docs"`
	// DocumentID: (Required) The unique identifier of the Google Docs document to be updated.
	DocumentID string `json:"document_id"`
}
```

UpdateDocumentParams holds input parameters for [Client.UpdateDocument] (GOOGLEDOCS_UPDATE_EXISTING_DOCUMENT).

**Campos:**

- `EditDocs` (`[]json.RawMessage`) — tag ``json:"edit_docs"``: EditDocs: (Required) A list of requests to execute on the document.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: (Required) The unique identifier of the Google Docs document to be updated.

#### `type UpdateDocumentSectionMarkdownParams` (struct)

```go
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
```

UpdateDocumentSectionMarkdownParams holds input parameters for [Client.UpdateDocumentSectionMarkdown] (GOOGLEDOCS_UPDATE_DOCUMENT_SECTION_MARKDOWN).

**Campos:**

- `TabID` (`string`) — tag ``json:"tab_id,omitzero"``: TabID: Optional tab ID to update with the rendered Markdown.
- `EndIndex` (`*int64`) — tag ``json:"end_index,omitzero"``: EndIndex: Optional one-based end index of the content to replace (exclusive); must be greater than or equal to start_index.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The unique ID of the Google Docs document to update.
- `StartIndex` (`*int64`) — tag ``json:"start_index,omitzero"``: StartIndex: One-based UTF-16 code unit index where to insert or start replacement.
- `MarkdownText` (`string`) — tag ``json:"markdown_text"``: MarkdownText: Markdown content to insert or replace in the document section.

#### `type UpdateDocumentStyleParams` (struct)

```go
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
```

UpdateDocumentStyleParams holds input parameters for [Client.UpdateDocumentStyle] (GOOGLEDOCS_UPDATE_DOCUMENT_STYLE).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: A comma-separated list of fields to update (using camelCase API names like 'marginTop', 'pageSize').
- `TabID` (`string`) — tag ``json:"tab_id,omitzero"``: TabID: The ID of the tab to update the style for.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document to update.
- `DocumentStyle` (`json.RawMessage`) — tag ``json:"document_style"``: DocumentStyle: The DocumentStyle object with the new style settings.

#### `type UpdateTabPropertiesParams` (struct)

```go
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
```

UpdateTabPropertiesParams holds input parameters for [Client.UpdateTabProperties] (GOOGLEDOCS_UPDATE_TAB_PROPERTIES).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: A comma-separated list of fields to update (using camelCase API names like 'title', 'parentTabId', 'index', 'iconEmoji').
- `TabID` (`string`) — tag ``json:"tab_id"``: TabID: The ID of the tab to update.
- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The ID of the document containing the tab to update.
- `TabProperties` (`json.RawMessage`) — tag ``json:"tab_properties"``: TabProperties: The tab properties to update.

#### `type UpdateTableRowStyleParams` (struct)

```go
type UpdateTableRowStyleParams struct {
	// DocumentID: The ID of the document to update.
	DocumentID string `json:"documentId"`
	// UpdateTableRowStyle: The request body for updating the table row style.
	UpdateTableRowStyle json.RawMessage `json:"updateTableRowStyle"`
}
```

UpdateTableRowStyleParams holds input parameters for [Client.UpdateTableRowStyle] (GOOGLEDOCS_UPDATE_TABLE_ROW_STYLE).

**Campos:**

- `DocumentID` (`string`) — tag ``json:"documentId"``: DocumentID: The ID of the document to update.
- `UpdateTableRowStyle` (`json.RawMessage`) — tag ``json:"updateTableRowStyle"``: UpdateTableRowStyle: The request body for updating the table row style.

#### `type UploadDriveFileParams` (struct)

```go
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
```

UploadDriveFileParams holds input parameters for [Client.UploadDriveFile] (GOOGLEDOCS_UPLOAD_DRIVE_FILE).

**Campos:**

- `File` (`json.RawMessage`) — tag ``json:"file"``: File: File content to upload using multipart upload; maximum 5 MiB.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Drive filename. Defaults to the uploaded file's name.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Drive partial-response field selector for the created File resource.
- `MIMEType` (`string`) — tag ``json:"mime_type,omitzero"``: MIMEType: Media MIME type. Defaults to the uploaded file's MIME type or application/octet-stream.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description to store in the Drive file metadata.
- `ParentFolderID` (`string`) — tag ``json:"parent_folder_id,omitzero"``: ParentFolderID: ID of the Drive folder that should contain the uploaded file.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supports_all_drives,omitzero"``: SupportsAllDrives: Whether the request supports both My Drive and shared drives.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-docs/examples/check-placeholders"
```

Command check-placeholders reads a Google Document as plain text with
ReadText and checks whether any {{...}} placeholders are still unfilled.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-docs/examples/export-pdf"
```

Command export-pdf exports a Google Document as PDF using ExportPDF and
writes the decoded bytes locally when returned inline.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-docs/examples/markdown-to-doc"
```

Command markdown-to-doc creates a formatted Google Document from Markdown
using CreateFromMarkdown.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-docs/examples/proposal-template"
```

Command proposal-template copies a Google Docs template and fills
{{cliente}}, {{valor}}, and {{prazo}} placeholders using FillTemplate.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-docs/examples/table-report"
```

Command table-report inserts and populates a summary table in a Google
Document using CreateAndPopulateTable and appends a closing note.

