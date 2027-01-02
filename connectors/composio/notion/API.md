# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/notion`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 80 tipo(s), 5 função(ões), 72 método(s), 65 constante(s), 6 variável(is)

## Pacote `notion`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/notion"
```

Package notion provides a Go client for the Notion toolkit
executed through Composio (https://composio.dev).

It wraps the actions of the Composio Notion toolkit (default version
"20261211_00") with typed Go parameters, pre-request validation,
Notion-specific error classification ([ProviderError] and [ErrProviderAPI]),
and high-level shortcuts for the most common Notion workflows:

  - [Client.CreateMarkdownPage]: create a page with Notion-flavored Markdown.
  - [Client.AppendContent]: append plain text or paragraphs, splitting text
    above the 2,000-character Notion block limit without losing characters.
  - [Client.QueryDatabaseSimple]: query a database with a simple property
    filter and sort rule without writing raw JSON.
  - [Client.CreateDatabaseItem]: insert a row into a database with typed
    properties and optional auto-split body content.
  - [Client.Search]: search accessible pages and databases by title.

Quick start:

	client, err := notion.NewClientFromEnv()
	if err != nil {
	    log.Fatal(err)
	}
	res, _, err := client.Search(ctx, notion.SearchInput{Query: "Roadmap"})

To share a single Composio connection across multiple toolkits, create a
[*composio.Client] and pass it to [NewClient].

### Constantes

- `DefaultVersion` = `"20261211_00"`: DefaultVersion is the pinned Composio Notion toolkit version used by
- `MaxBlockTextUnits` = `2000`: MaxBlockTextUnits is the hard Notion API limit per rich_text text.content
- `SlugAddMultiplePageContent` = `"NOTION_ADD_MULTIPLE_PAGE_CONTENT"`: SlugAddMultiplePageContent is the Composio tool slug for Add multiple content blocks (bulk, user-friendly).
- `SlugAddPageContent` = `"NOTION_ADD_PAGE_CONTENT"`: SlugAddPageContent is the Composio tool slug for Add single content block to Notion page (Deprecated).
- `SlugAppendBlockChildren` = `"NOTION_APPEND_BLOCK_CHILDREN"`: SlugAppendBlockChildren is the Composio tool slug for Append raw Notion blocks (advanced API).
- `SlugAppendCodeBlocks` = `"NOTION_APPEND_CODE_BLOCKS"`: SlugAppendCodeBlocks is the Composio tool slug for Append code blocks (code, quote, equation).
- `SlugAppendLayoutBlocks` = `"NOTION_APPEND_LAYOUT_BLOCKS"`: SlugAppendLayoutBlocks is the Composio tool slug for Append layout blocks (divider, TOC, columns).
- `SlugAppendMediaBlocks` = `"NOTION_APPEND_MEDIA_BLOCKS"`: SlugAppendMediaBlocks is the Composio tool slug for Append media blocks (image, video, audio, files).
- `SlugAppendTableBlocks` = `"NOTION_APPEND_TABLE_BLOCKS"`: SlugAppendTableBlocks is the Composio tool slug for Append table blocks.
- `SlugAppendTaskBlocks` = `"NOTION_APPEND_TASK_BLOCKS"`: SlugAppendTaskBlocks is the Composio tool slug for Append task blocks (to-do, toggle, callout).
- `SlugAppendTextBlocks` = `"NOTION_APPEND_TEXT_BLOCKS"`: SlugAppendTextBlocks is the Composio tool slug for Append text blocks (paragraphs, headings, lists).
- `SlugArchivePage` = `"NOTION_ARCHIVE_NOTION_PAGE"`: SlugArchivePage is the Composio tool slug for Archive Notion Page.
- `SlugCompleteFileUpload` = `"NOTION_COMPLETE_FILE_UPLOAD"`: SlugCompleteFileUpload is the Composio tool slug for Complete file upload.
- `SlugCreateComment` = `"NOTION_CREATE_COMMENT"`: SlugCreateComment is the Composio tool slug for Create comment.
- `SlugCreateDatabase` = `"NOTION_CREATE_DATABASE"`: SlugCreateDatabase is the Composio tool slug for Create Notion Database.
- `SlugCreateFileUpload` = `"NOTION_CREATE_FILE_UPLOAD"`: SlugCreateFileUpload is the Composio tool slug for Create Notion file upload.
- `SlugCreatePage` = `"NOTION_CREATE_NOTION_PAGE"`: SlugCreatePage is the Composio tool slug for Create Notion page.
- `SlugCreateView` = `"NOTION_CREATE_VIEW"`: SlugCreateView is the Composio tool slug for Create Notion view.
- `SlugCreateViewQuery` = `"NOTION_CREATE_VIEW_QUERY"`: SlugCreateViewQuery is the Composio tool slug for Create Notion view query.
- `SlugDeleteBlock` = `"NOTION_DELETE_BLOCK"`: SlugDeleteBlock is the Composio tool slug for Delete a block.
- `SlugDeleteView` = `"NOTION_DELETE_VIEW"`: SlugDeleteView is the Composio tool slug for Delete Notion view.
- `SlugDeleteViewQuery` = `"NOTION_DELETE_VIEW_QUERY"`: SlugDeleteViewQuery is the Composio tool slug for Delete Notion view query.
- `SlugDuplicatePage` = `"NOTION_DUPLICATE_PAGE"`: SlugDuplicatePage is the Composio tool slug for Duplicate page.
- `SlugFetchAllBlockContents` = `"NOTION_FETCH_ALL_BLOCK_CONTENTS"`: SlugFetchAllBlockContents is the Composio tool slug for Fetch All Notion Block Contents.
- `SlugFetchBlockContents` = `"NOTION_FETCH_BLOCK_CONTENTS"`: SlugFetchBlockContents is the Composio tool slug for Fetch Notion Block Children.
- `SlugFetchBlockMetadata` = `"NOTION_FETCH_BLOCK_METADATA"`: SlugFetchBlockMetadata is the Composio tool slug for Fetch Notion block metadata.
- `SlugFetchComments` = `"NOTION_FETCH_COMMENTS"`: SlugFetchComments is the Composio tool slug for Fetch comments.
- `SlugFetchData` = `"NOTION_FETCH_DATA"`: SlugFetchData is the Composio tool slug for Fetch Notion Data.
- `SlugFetchDatabase` = `"NOTION_FETCH_DATABASE"`: SlugFetchDatabase is the Composio tool slug for Fetch Database.
- `SlugFetchRow` = `"NOTION_FETCH_ROW"`: SlugFetchRow is the Composio tool slug for Fetch database row.
- `SlugGetAboutMe` = `"NOTION_GET_ABOUT_ME"`: SlugGetAboutMe is the Composio tool slug for Get About Me (Deprecated).
- `SlugGetAboutUser` = `"NOTION_GET_ABOUT_USER"`: SlugGetAboutUser is the Composio tool slug for Get about user.
- `SlugGetPageMarkdown` = `"NOTION_GET_PAGE_MARKDOWN"`: SlugGetPageMarkdown is the Composio tool slug for Get page markdown.
- `SlugGetPageProperty` = `"NOTION_GET_PAGE_PROPERTY_ACTION"`: SlugGetPageProperty is the Composio tool slug for Get page property.
- `SlugGetPlugin` = `"NOTION_GET_PLUGIN"`: SlugGetPlugin is the Composio tool slug for Get plugin.
- `SlugGetViewQueryResults` = `"NOTION_GET_VIEW_QUERY_RESULTS"`: SlugGetViewQueryResults is the Composio tool slug for Get Notion view query results.
- `SlugInsertRow` = `"NOTION_INSERT_ROW_DATABASE"`: SlugInsertRow is the Composio tool slug for Insert row database.
- `SlugInsertRowFromNL` = `"NOTION_INSERT_ROW_FROM_NL"`: SlugInsertRowFromNL is the Composio tool slug for Insert Row From Natural Language.
- `SlugListDataSourceTemplates` = `"NOTION_LIST_DATA_SOURCE_TEMPLATES"`: SlugListDataSourceTemplates is the Composio tool slug for List data source templates.
- `SlugListFileUploads` = `"NOTION_LIST_FILE_UPLOADS"`: SlugListFileUploads is the Composio tool slug for List Notion file uploads.
- `SlugListPlugins` = `"NOTION_LIST_PLUGINS"`: SlugListPlugins is the Composio tool slug for List plugins.
- `SlugListUsers` = `"NOTION_LIST_USERS"`: SlugListUsers is the Composio tool slug for List users.
- `SlugListViews` = `"NOTION_LIST_VIEWS"`: SlugListViews is the Composio tool slug for List Notion views.
- `SlugMovePage` = `"NOTION_MOVE_PAGE"`: SlugMovePage is the Composio tool slug for Move Page.
- `SlugQueryDataSource` = `"NOTION_QUERY_DATA_SOURCE"`: SlugQueryDataSource is the Composio tool slug for Query data source.
- `SlugQueryDatabase` = `"NOTION_QUERY_DATABASE"`: SlugQueryDatabase is the Composio tool slug for Query database.
- `SlugQueryDatabaseWithFilter` = `"NOTION_QUERY_DATABASE_WITH_FILTER"`: SlugQueryDatabaseWithFilter is the Composio tool slug for Query database with filter.
- `SlugReplacePageContent` = `"NOTION_REPLACE_PAGE_CONTENT"`: SlugReplacePageContent is the Composio tool slug for Replace page content (with backup).
- `SlugRetrieveComment` = `"NOTION_RETRIEVE_COMMENT"`: SlugRetrieveComment is the Composio tool slug for Retrieve Comment.
- `SlugRetrieveDatabaseProperty` = `"NOTION_RETRIEVE_DATABASE_PROPERTY"`: SlugRetrieveDatabaseProperty is the Composio tool slug for Retrieve Database Property.
- `SlugRetrieveFileUpload` = `"NOTION_RETRIEVE_FILE_UPLOAD"`: SlugRetrieveFileUpload is the Composio tool slug for Retrieve Notion file upload.
- `SlugRetrievePage` = `"NOTION_RETRIEVE_PAGE"`: SlugRetrievePage is the Composio tool slug for Retrieve page.
- `SlugRetrieveView` = `"NOTION_RETRIEVE_VIEW"`: SlugRetrieveView is the Composio tool slug for Retrieve Notion view.
- `SlugSearchPages` = `"NOTION_SEARCH_NOTION_PAGE"`: SlugSearchPages is the Composio tool slug for Search Notion pages and databases.
- `SlugSendFileUpload` = `"NOTION_SEND_FILE_UPLOAD"`: SlugSendFileUpload is the Composio tool slug for Send file upload.
- `SlugUpdateBlock` = `"NOTION_UPDATE_BLOCK"`: SlugUpdateBlock is the Composio tool slug for Update block.
- `SlugUpdateComment` = `"NOTION_UPDATE_COMMENT"`: SlugUpdateComment is the Composio tool slug for Update comment.
- `SlugUpdateDatabaseSchema` = `"NOTION_UPDATE_SCHEMA_DATABASE"`: SlugUpdateDatabaseSchema is the Composio tool slug for Update database schema.
- `SlugUpdatePage` = `"NOTION_UPDATE_PAGE"`: SlugUpdatePage is the Composio tool slug for Update Page.
- `SlugUpdatePageMarkdown` = `"NOTION_UPDATE_PAGE_MARKDOWN"`: SlugUpdatePageMarkdown is the Composio tool slug for Update page markdown.
- `SlugUpdateRow` = `"NOTION_UPDATE_ROW_DATABASE"`: SlugUpdateRow is the Composio tool slug for Update Database Row (Page).
- `SlugUpdateView` = `"NOTION_UPDATE_VIEW"`: SlugUpdateView is the Composio tool slug for Update Notion view.
- `SlugUpsertRows` = `"NOTION_UPSERT_ROW_DATABASE"`: SlugUpsertRows is the Composio tool slug for Upsert database rows.
- `SlugWhoAmI` = `"NOTION_WHO_AM_I"`: SlugWhoAmI is the Composio tool slug for Who Am I.
- `Version` = `"0.2.1"`: Version is the semantic version of the notion-composio-sdk-go module.

### Variáveis e Erros

- `ErrAppendCursorMissing`: ErrAppendCursorMissing is returned by [Client.AppendContent] when After
- `ErrItemCreateUncertain`: ErrItemCreateUncertain is returned by [Client.CreateDatabaseItem] when
- `ErrPageCreateUncertain`: ErrPageCreateUncertain is returned by [Client.CreateMarkdownPage] when
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a Notion tool
- `ErrTextTooLong`: ErrTextTooLong is returned when a title or rich_text property exceeds
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned when a tool succeeded but the

### Tipos

#### `type AddMultiplePageContentParams` (struct)

```go
type AddMultiplePageContentParams struct {
	// After: Block ID to insert content AFTER (as siblings).
	After string `json:"after,omitzero"`
	// ContentBlocks: ⚠️ CRITICAL: Notion API enforces 2000 char limit per text.content field.
	ContentBlocks []json.RawMessage `json:"content_blocks"`
	// ParentBlockID: The UUID of the parent page or block where content will be added AS CHILDREN (nested inside).
	ParentBlockID string `json:"parent_block_id"`
}
```

AddMultiplePageContentParams holds input parameters for [Client.AddMultiplePageContent] (NOTION_ADD_MULTIPLE_PAGE_CONTENT).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Block ID to insert content AFTER (as siblings).
- `ContentBlocks` (`[]json.RawMessage`) — tag ``json:"content_blocks"``: ContentBlocks: ⚠️ CRITICAL: Notion API enforces 2000 char limit per text.content field.
- `ParentBlockID` (`string`) — tag ``json:"parent_block_id"``: ParentBlockID: The UUID of the parent page or block where content will be added AS CHILDREN (nested inside).

#### `type AddPageContentParams` (struct)

```go
type AddPageContentParams struct {
	// After: Identifier of an existing block.
	After string `json:"after,omitzero"`
	// ContentBlock: Simplified block object or full Notion block object (max 2000 UTF-16 code units per text.content).
	ContentBlock json.RawMessage `json:"content_block"`
	// ParentBlockID: Identifier of the parent page or block to which the new content block will be added.
	ParentBlockID string `json:"parent_block_id"`
}
```

AddPageContentParams holds input parameters for [Client.AddPageContent] (NOTION_ADD_PAGE_CONTENT).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Identifier of an existing block.
- `ContentBlock` (`json.RawMessage`) — tag ``json:"content_block"``: ContentBlock: Simplified block object or full Notion block object (max 2000 UTF-16 code units per text.content).
- `ParentBlockID` (`string`) — tag ``json:"parent_block_id"``: ParentBlockID: Identifier of the parent page or block to which the new content block will be added.

#### `type AppendBlockChildrenParams` (struct)

```go
type AppendBlockChildrenParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// BlockID: The unique identifier (UUID) of the parent block or page to append children to.
	BlockID string `json:"block_id"`
	// Children: Array of block objects (max 100 per request).
	Children []json.RawMessage `json:"children"`
}
```

AppendBlockChildrenParams holds input parameters for [Client.AppendBlockChildren] (NOTION_APPEND_BLOCK_CHILDREN).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Optional UUID of an existing child block.
- `BlockID` (`string`) — tag ``json:"block_id"``: BlockID: The unique identifier (UUID) of the parent block or page to append children to.
- `Children` (`[]json.RawMessage`) — tag ``json:"children"``: Children: Array of block objects (max 100 per request).

#### `type AppendCodeBlocksParams` (struct)

```go
type AppendCodeBlocksParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// BlockID: The UUID of the parent block or page to append children to.
	BlockID string `json:"block_id"`
	// Children: Array of code/technical block objects to append.
	Children []json.RawMessage `json:"children"`
}
```

AppendCodeBlocksParams holds input parameters for [Client.AppendCodeBlocks] (NOTION_APPEND_CODE_BLOCKS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Optional UUID of an existing child block.
- `BlockID` (`string`) — tag ``json:"block_id"``: BlockID: The UUID of the parent block or page to append children to.
- `Children` (`[]json.RawMessage`) — tag ``json:"children"``: Children: Array of code/technical block objects to append.

#### `type AppendContentInput` (struct)

```go
type AppendContentInput struct {
	// ParentID is the target Notion page or block UUID. Required.
	ParentID string
	// Text is plain text to append, preserved verbatim without trimming. When
	// longer than MaxChunkUnits (default [MaxBlockTextUnits]), it is split
	// into consecutive paragraph blocks by UTF-16 code units without losing or
	// splitting any character.
	Text string
	// Paragraphs is an optional list of paragraphs to append, each preserved
	// verbatim without trimming. Any non-empty paragraph longer than
	// MaxChunkUnits is split into consecutive paragraph blocks.
	Paragraphs []string
	// After is an optional child block UUID to insert the new blocks after.
	// Across multiple batches, each subsequent batch uses the last block ID
	// returned by the previous batch so block order is never inverted. When
	// resuming a previous call that used After, pass After = res.LastBlockID.
	After string
	// StartIndex is the 0-based index of the first generated block to send
	// (default 0). Pass StartIndex = res.NextIndex with the same Text,
	// Paragraphs, and MaxChunkUnits to resume after a partial failure without
	// duplicating blocks already written.
	StartIndex int
	// MaxChunkUnits overrides the per-block UTF-16 code-unit limit (default
	// [MaxBlockTextUnits]). Must be between 0 and [MaxBlockTextUnits].
	MaxChunkUnits int
}
```

AppendContentInput configures [Client.AppendContent].

**Campos:**

- `ParentID` (`string`): ParentID is the target Notion page or block UUID. Required.
- `Text` (`string`): Text is plain text to append, preserved verbatim without trimming. When
- `Paragraphs` (`[]string`): Paragraphs is an optional list of paragraphs to append, each preserved
- `After` (`string`): After is an optional child block UUID to insert the new blocks after.
- `StartIndex` (`int`): StartIndex is the 0-based index of the first generated block to send
- `MaxChunkUnits` (`int`): MaxChunkUnits overrides the per-block UTF-16 code-unit limit (default

#### `type AppendContentResult` (struct)

```go
type AppendContentResult struct {
	// ParentID is the target Notion page or block UUID.
	ParentID string
	// Chunks is the number of paragraph blocks already written to Notion.
	Chunks int
	// NextIndex is the 0-based index of the next block to send when resuming
	// after a partial failure. Equal to Chunks when complete.
	NextIndex int
	// LastBlockID is the last appended block ID returned by the most recent
	// successful batch when present in the response.
	LastBlockID string
	// LogIDs contains the Composio execution log ID for each attempted batch.
	LogIDs []string
	// Raw is the unmodified JSON payload returned by the last attempted batch.
	Raw json.RawMessage
}
```

AppendContentResult holds the outcome and partial progress of
[Client.AppendContent].

**Campos:**

- `ParentID` (`string`): ParentID is the target Notion page or block UUID.
- `Chunks` (`int`): Chunks is the number of paragraph blocks already written to Notion.
- `NextIndex` (`int`): NextIndex is the 0-based index of the next block to send when resuming
- `LastBlockID` (`string`): LastBlockID is the last appended block ID returned by the most recent
- `LogIDs` (`[]string`): LogIDs contains the Composio execution log ID for each attempted batch.
- `Raw` (`json.RawMessage`): Raw is the unmodified JSON payload returned by the last attempted batch.

#### `type AppendLayoutBlocksParams` (struct)

```go
type AppendLayoutBlocksParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// BlockID: The UUID of the parent block or page to append children to.
	BlockID string `json:"block_id"`
	// Children: Array of layout/structural block objects to append.
	Children []json.RawMessage `json:"children"`
}
```

AppendLayoutBlocksParams holds input parameters for [Client.AppendLayoutBlocks] (NOTION_APPEND_LAYOUT_BLOCKS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Optional UUID of an existing child block.
- `BlockID` (`string`) — tag ``json:"block_id"``: BlockID: The UUID of the parent block or page to append children to.
- `Children` (`[]json.RawMessage`) — tag ``json:"children"``: Children: Array of layout/structural block objects to append.

#### `type AppendMediaBlocksParams` (struct)

```go
type AppendMediaBlocksParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// BlockID: The UUID of the parent block or page to append children to.
	BlockID string `json:"block_id"`
	// Children: Array of media block objects to append.
	Children []json.RawMessage `json:"children"`
}
```

AppendMediaBlocksParams holds input parameters for [Client.AppendMediaBlocks] (NOTION_APPEND_MEDIA_BLOCKS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Optional UUID of an existing child block.
- `BlockID` (`string`) — tag ``json:"block_id"``: BlockID: The UUID of the parent block or page to append children to.
- `Children` (`[]json.RawMessage`) — tag ``json:"children"``: Children: Array of media block objects to append.

#### `type AppendTableBlocksParams` (struct)

```go
type AppendTableBlocksParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// Tables: Array of tables to append.
	Tables []json.RawMessage `json:"tables"`
	// BlockID: The UUID of the parent block or page to append children to.
	BlockID string `json:"block_id"`
}
```

AppendTableBlocksParams holds input parameters for [Client.AppendTableBlocks] (NOTION_APPEND_TABLE_BLOCKS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Optional UUID of an existing child block.
- `Tables` (`[]json.RawMessage`) — tag ``json:"tables"``: Tables: Array of tables to append.
- `BlockID` (`string`) — tag ``json:"block_id"``: BlockID: The UUID of the parent block or page to append children to.

#### `type AppendTaskBlocksParams` (struct)

```go
type AppendTaskBlocksParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// BlockID: The UUID of the parent page or block to append children to.
	BlockID string `json:"block_id"`
	// Children: Array of task/interactive block objects to append.
	Children []json.RawMessage `json:"children"`
}
```

AppendTaskBlocksParams holds input parameters for [Client.AppendTaskBlocks] (NOTION_APPEND_TASK_BLOCKS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Optional UUID of an existing child block.
- `BlockID` (`string`) — tag ``json:"block_id"``: BlockID: The UUID of the parent page or block to append children to.
- `Children` (`[]json.RawMessage`) — tag ``json:"children"``: Children: Array of task/interactive block objects to append.

#### `type AppendTextBlocksParams` (struct)

```go
type AppendTextBlocksParams struct {
	// After: Optional UUID of an existing child block.
	After string `json:"after,omitzero"`
	// BlockID: The UUID of the parent block or page to append children to.
	BlockID string `json:"block_id"`
	// Children: Array of text block objects to append (also accepts 'blocks' as parameter name).
	Children []json.RawMessage `json:"children"`
}
```

AppendTextBlocksParams holds input parameters for [Client.AppendTextBlocks] (NOTION_APPEND_TEXT_BLOCKS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Optional UUID of an existing child block.
- `BlockID` (`string`) — tag ``json:"block_id"``: BlockID: The UUID of the parent block or page to append children to.
- `Children` (`[]json.RawMessage`) — tag ``json:"children"``: Children: Array of text block objects to append (also accepts 'blocks' as parameter name).

#### `type ArchivePageParams` (struct)

```go
type ArchivePageParams struct {
	// Archive: Set to `true` to move the page to trash (archive), or `false` to restore it from trash (unarchive).
	Archive *bool `json:"archive,omitzero"`
	// PageID: The unique identifier (UUID) of the Notion page to be archived or unarchived.
	PageID string `json:"page_id"`
}
```

ArchivePageParams holds input parameters for [Client.ArchivePage] (NOTION_ARCHIVE_NOTION_PAGE).

**Campos:**

- `Archive` (`*bool`) — tag ``json:"archive,omitzero"``: Archive: Set to `true` to move the page to trash (archive), or `false` to restore it from trash (unarchive).
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The unique identifier (UUID) of the Notion page to be archived or unarchived.

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Notion toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
}
```

Client executes typed Notion toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed Notion [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured Notion [Client].

It also reads optional Notion defaults from
COMPOSIO_NOTION_CONNECTED_ACCOUNT_ID, COMPOSIO_NOTION_USER_ID, and
COMPOSIO_NOTION_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) AddMultiplePageContent(ctx context.Context, in AddMultiplePageContentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddMultiplePageContentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddMultiplePageContent executes NOTION_ADD_MULTIPLE_PAGE_CONTENT (Add multiple content blocks (bulk, user-friendly)).

Warning: simplified text segments exceeding Notion's 2,000 UTF-16 code-unit
limit may be truncated by this tool. Prefer [Client.AppendContent] to split
long text losslessly before sending.

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AddPageContent(ctx context.Context, in AddPageContentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddPageContentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddPageContent executes NOTION_ADD_PAGE_CONTENT (Add single content block to Notion page (Deprecated)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Notion toolkit documentation. Prefer [Client.AddMultiplePageContent].

```go
func (c *Client) AppendBlockChildren(ctx context.Context, in AppendBlockChildrenParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AppendBlockChildrenParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AppendBlockChildren executes NOTION_APPEND_BLOCK_CHILDREN (Append raw Notion blocks (advanced API)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AppendCodeBlocks(ctx context.Context, in AppendCodeBlocksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AppendCodeBlocksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AppendCodeBlocks executes NOTION_APPEND_CODE_BLOCKS (Append code blocks (code, quote, equation)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AppendContent(ctx context.Context, in AppendContentInput) (AppendContentResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AppendContentInput`
- **Retornos:** `AppendContentResult`, `*composio.Response`, `error`

AppendContent appends plain text or paragraphs to a Notion page or block via
[Client.AppendTextBlocks], automatically splitting texts above the Notion
2,000 UTF-16 code-unit limit without losing or splitting characters and
sending batches of up to 100 blocks per request.

If a batch fails midway, the returned [AppendContentResult] reports how many
blocks already succeeded (Chunks), all collected LogIDs, LastBlockID, and
NextIndex so callers can resume without duplicating already-written blocks.

Write operations are never retried automatically.

```go
func (c *Client) AppendLayoutBlocks(ctx context.Context, in AppendLayoutBlocksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AppendLayoutBlocksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AppendLayoutBlocks executes NOTION_APPEND_LAYOUT_BLOCKS (Append layout blocks (divider, TOC, columns)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AppendMediaBlocks(ctx context.Context, in AppendMediaBlocksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AppendMediaBlocksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AppendMediaBlocks executes NOTION_APPEND_MEDIA_BLOCKS (Append media blocks (image, video, audio, files)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AppendTableBlocks(ctx context.Context, in AppendTableBlocksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AppendTableBlocksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AppendTableBlocks executes NOTION_APPEND_TABLE_BLOCKS (Append table blocks).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AppendTaskBlocks(ctx context.Context, in AppendTaskBlocksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AppendTaskBlocksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AppendTaskBlocks executes NOTION_APPEND_TASK_BLOCKS (Append task blocks (to-do, toggle, callout)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AppendTextBlocks(ctx context.Context, in AppendTextBlocksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AppendTextBlocksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AppendTextBlocks executes NOTION_APPEND_TEXT_BLOCKS (Append text blocks (paragraphs, headings, lists)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ArchivePage(ctx context.Context, in ArchivePageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ArchivePageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ArchivePage executes NOTION_ARCHIVE_NOTION_PAGE (Archive Notion Page).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CompleteFileUpload(ctx context.Context, in CompleteFileUploadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CompleteFileUploadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CompleteFileUpload executes NOTION_COMPLETE_FILE_UPLOAD (Complete file upload).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateComment executes NOTION_CREATE_COMMENT (Create comment).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateDatabase(ctx context.Context, in CreateDatabaseParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateDatabaseParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateDatabase executes NOTION_CREATE_DATABASE (Create Notion Database).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateDatabaseItem(ctx context.Context, in CreateDatabaseItemInput) (CreateDatabaseItemResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateDatabaseItemInput`
- **Retornos:** `CreateDatabaseItemResult`, `*composio.Response`, `error`

CreateDatabaseItem inserts a new row (page) into a Notion database via
[Client.InsertRow], rejecting title/rich_text properties above
[MaxBlockTextUnits] UTF-16 code units and automatically splitting optional
Content without losing characters.

This write operation is never retried automatically.

```go
func (c *Client) CreateFileUpload(ctx context.Context, in CreateFileUploadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateFileUploadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateFileUpload executes NOTION_CREATE_FILE_UPLOAD (Create Notion file upload).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateMarkdownPage(ctx context.Context, in CreateMarkdownPageInput) (CreateMarkdownPageResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateMarkdownPageInput`
- **Retornos:** `CreateMarkdownPageResult`, `*composio.Response`, `error`

CreateMarkdownPage creates a Notion page with optional Notion-flavored
Markdown content via [Client.CreatePage].

This write operation is never retried automatically. If the call returns
[ErrPageCreateUncertain] or [composio.ErrWriteResponseUnreadable], check the
workspace before retrying.

```go
func (c *Client) CreatePage(ctx context.Context, in CreatePageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePage executes NOTION_CREATE_NOTION_PAGE (Create Notion page).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateView(ctx context.Context, in CreateViewParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateViewParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateView executes NOTION_CREATE_VIEW (Create Notion view).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateViewQuery(ctx context.Context, in CreateViewQueryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateViewQueryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateViewQuery executes NOTION_CREATE_VIEW_QUERY (Create Notion view query).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteBlock(ctx context.Context, in DeleteBlockParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteBlockParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteBlock executes NOTION_DELETE_BLOCK (Delete a block).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteView(ctx context.Context, in DeleteViewParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteViewParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteView executes NOTION_DELETE_VIEW (Delete Notion view).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteViewQuery(ctx context.Context, in DeleteViewQueryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteViewQueryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteViewQuery executes NOTION_DELETE_VIEW_QUERY (Delete Notion view query).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DuplicatePage(ctx context.Context, in DuplicatePageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DuplicatePageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DuplicatePage executes NOTION_DUPLICATE_PAGE (Duplicate page).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) FetchAllBlockContents(ctx context.Context, in FetchAllBlockContentsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FetchAllBlockContentsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FetchAllBlockContents executes NOTION_FETCH_ALL_BLOCK_CONTENTS (Fetch All Notion Block Contents).

```go
func (c *Client) FetchBlockContents(ctx context.Context, in FetchBlockContentsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FetchBlockContentsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FetchBlockContents executes NOTION_FETCH_BLOCK_CONTENTS (Fetch Notion Block Children).

```go
func (c *Client) FetchBlockMetadata(ctx context.Context, in FetchBlockMetadataParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FetchBlockMetadataParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FetchBlockMetadata executes NOTION_FETCH_BLOCK_METADATA (Fetch Notion block metadata).

```go
func (c *Client) FetchComments(ctx context.Context, in FetchCommentsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FetchCommentsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FetchComments executes NOTION_FETCH_COMMENTS (Fetch comments).

```go
func (c *Client) FetchData(ctx context.Context, in FetchDataParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FetchDataParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FetchData executes NOTION_FETCH_DATA (Fetch Notion Data).

```go
func (c *Client) FetchDatabase(ctx context.Context, in FetchDatabaseParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FetchDatabaseParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FetchDatabase executes NOTION_FETCH_DATABASE (Fetch Database).

```go
func (c *Client) FetchRow(ctx context.Context, in FetchRowParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FetchRowParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FetchRow executes NOTION_FETCH_ROW (Fetch database row).

```go
func (c *Client) GetAboutMe(ctx context.Context, in GetAboutMeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAboutMeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAboutMe executes NOTION_GET_ABOUT_ME (Get About Me (Deprecated)).

Deprecated: Marked deprecated in the Composio Notion toolkit documentation. Prefer [Client.GetAboutUser].

```go
func (c *Client) GetAboutUser(ctx context.Context, in GetAboutUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAboutUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAboutUser executes NOTION_GET_ABOUT_USER (Get about user).

```go
func (c *Client) GetPageMarkdown(ctx context.Context, in GetPageMarkdownParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageMarkdownParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageMarkdown executes NOTION_GET_PAGE_MARKDOWN (Get page markdown).

Note: Very large pages may be truncated in the response. Inspect the
returned Data payload for truncation indicators and unknown block IDs.

```go
func (c *Client) GetPageProperty(ctx context.Context, in GetPagePropertyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPagePropertyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageProperty executes NOTION_GET_PAGE_PROPERTY_ACTION (Get page property).

```go
func (c *Client) GetPlugin(ctx context.Context, in GetPluginParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPluginParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPlugin executes NOTION_GET_PLUGIN (Get plugin).

```go
func (c *Client) GetViewQueryResults(ctx context.Context, in GetViewQueryResultsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetViewQueryResultsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetViewQueryResults executes NOTION_GET_VIEW_QUERY_RESULTS (Get Notion view query results).

```go
func (c *Client) InsertRow(ctx context.Context, in InsertRowParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertRowParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertRow executes NOTION_INSERT_ROW_DATABASE (Insert row database).

Warning: long child-block text segments exceeding Notion's 2,000 UTF-16
code-unit limit may be truncated. Prefer [Client.CreateDatabaseItem] to
split body content losslessly before sending.

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InsertRowFromNL(ctx context.Context, in InsertRowFromNLParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertRowFromNLParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertRowFromNL executes NOTION_INSERT_ROW_FROM_NL (Insert Row From Natural Language).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ListDataSourceTemplates(ctx context.Context, in ListDataSourceTemplatesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListDataSourceTemplatesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListDataSourceTemplates executes NOTION_LIST_DATA_SOURCE_TEMPLATES (List data source templates).

```go
func (c *Client) ListFileUploads(ctx context.Context, in ListFileUploadsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListFileUploadsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListFileUploads executes NOTION_LIST_FILE_UPLOADS (List Notion file uploads).

```go
func (c *Client) ListPlugins(ctx context.Context, in ListPluginsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPluginsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPlugins executes NOTION_LIST_PLUGINS (List plugins).

```go
func (c *Client) ListUsers(ctx context.Context, in ListUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListUsers executes NOTION_LIST_USERS (List users).

```go
func (c *Client) ListViews(ctx context.Context, in ListViewsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListViewsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListViews executes NOTION_LIST_VIEWS (List Notion views).

```go
func (c *Client) MovePage(ctx context.Context, in MovePageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MovePageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MovePage executes NOTION_MOVE_PAGE (Move Page).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) QueryDataSource(ctx context.Context, in QueryDataSourceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in QueryDataSourceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

QueryDataSource executes NOTION_QUERY_DATA_SOURCE (Query data source).

```go
func (c *Client) QueryDatabase(ctx context.Context, in QueryDatabaseParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in QueryDatabaseParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

QueryDatabase executes NOTION_QUERY_DATABASE (Query database).

```go
func (c *Client) QueryDatabaseSimple(ctx context.Context, in QueryDatabaseSimpleInput) (QueryDatabaseSimpleResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in QueryDatabaseSimpleInput`
- **Retornos:** `QueryDatabaseSimpleResult`, `*composio.Response`, `error`

QueryDatabaseSimple queries a Notion database with an optional simple
property filter and sort order, avoiding manual JSON assembly.

If the response does not contain a recognized results list or any list item
cannot be decoded as a JSON object, QueryDatabaseSimple returns
[ErrUnrecognizedResponse] with LogID and Raw preserved.

```go
func (c *Client) QueryDatabaseWithFilter(ctx context.Context, in QueryDatabaseWithFilterParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in QueryDatabaseWithFilterParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

QueryDatabaseWithFilter executes NOTION_QUERY_DATABASE_WITH_FILTER (Query database with filter).

```go
func (c *Client) ReplacePageContent(ctx context.Context, in ReplacePageContentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReplacePageContentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReplacePageContent executes NOTION_REPLACE_PAGE_CONTENT (Replace page content (with backup)).

WARNING: This operation can archive and replace existing page content and is
NOT atomic. A failure midway can leave partial changes on the page. Enable
CreateBackup or DryRun when replacing important content.

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RetrieveComment(ctx context.Context, in RetrieveCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RetrieveCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RetrieveComment executes NOTION_RETRIEVE_COMMENT (Retrieve Comment).

```go
func (c *Client) RetrieveDatabaseProperty(ctx context.Context, in RetrieveDatabasePropertyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RetrieveDatabasePropertyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RetrieveDatabaseProperty executes NOTION_RETRIEVE_DATABASE_PROPERTY (Retrieve Database Property).

```go
func (c *Client) RetrieveFileUpload(ctx context.Context, in RetrieveFileUploadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RetrieveFileUploadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RetrieveFileUpload executes NOTION_RETRIEVE_FILE_UPLOAD (Retrieve Notion file upload).

```go
func (c *Client) RetrievePage(ctx context.Context, in RetrievePageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RetrievePageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RetrievePage executes NOTION_RETRIEVE_PAGE (Retrieve page).

```go
func (c *Client) RetrieveView(ctx context.Context, in RetrieveViewParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RetrieveViewParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RetrieveView executes NOTION_RETRIEVE_VIEW (Retrieve Notion view).

```go
func (c *Client) Search(ctx context.Context, in SearchInput) (SearchResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchInput`
- **Retornos:** `SearchResult`, `*composio.Response`, `error`

Search searches accessible Notion pages and databases via [Client.SearchPages].

If the response does not contain a recognized results list or any list item
cannot be decoded as a JSON object, Search returns [ErrUnrecognizedResponse]
with LogID and Raw preserved.

```go
func (c *Client) SearchPages(ctx context.Context, in SearchPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchPages executes NOTION_SEARCH_NOTION_PAGE (Search Notion pages and databases).

```go
func (c *Client) SendFileUpload(ctx context.Context, in SendFileUploadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendFileUploadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendFileUpload executes NOTION_SEND_FILE_UPLOAD (Send file upload).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateBlock(ctx context.Context, in UpdateBlockParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateBlockParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateBlock executes NOTION_UPDATE_BLOCK (Update block).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateComment(ctx context.Context, in UpdateCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateComment executes NOTION_UPDATE_COMMENT (Update comment).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateDatabaseSchema(ctx context.Context, in UpdateDatabaseSchemaParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateDatabaseSchemaParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateDatabaseSchema executes NOTION_UPDATE_SCHEMA_DATABASE (Update database schema).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdatePage(ctx context.Context, in UpdatePageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdatePageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdatePage executes NOTION_UPDATE_PAGE (Update Page).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdatePageMarkdown(ctx context.Context, in UpdatePageMarkdownParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdatePageMarkdownParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdatePageMarkdown executes NOTION_UPDATE_PAGE_MARKDOWN (Update page markdown).

WARNING: With Type="replace_content", this operation overwrites the entire
page content. Double-check the target PageID before calling.

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateRow(ctx context.Context, in UpdateRowParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateRowParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateRow executes NOTION_UPDATE_ROW_DATABASE (Update Database Row (Page)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateView(ctx context.Context, in UpdateViewParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateViewParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateView executes NOTION_UPDATE_VIEW (Update Notion view).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpsertRows(ctx context.Context, in UpsertRowsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpsertRowsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpsertRows executes NOTION_UPSERT_ROW_DATABASE (Upsert database rows).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned Notion toolkit version.

```go
func (c *Client) WhoAmI(ctx context.Context, in WhoAmIParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WhoAmIParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

WhoAmI executes NOTION_WHO_AM_I (Who Am I).

#### `type CompleteFileUploadParams` (struct)

```go
type CompleteFileUploadParams struct {
	// FileUploadID: Identifier returned when the multipart file upload was created.
	FileUploadID string `json:"file_upload_id"`
}
```

CompleteFileUploadParams holds input parameters for [Client.CompleteFileUpload] (NOTION_COMPLETE_FILE_UPLOAD).

**Campos:**

- `FileUploadID` (`string`) — tag ``json:"file_upload_id"``: FileUploadID: Identifier returned when the multipart file upload was created.

#### `type CreateCommentParams` (struct)

```go
type CreateCommentParams struct {
	// Comment: Content of the comment as a NotionRichText object or a JSON string.
	Comment json.RawMessage `json:"comment"`
	// DiscussionID: The ID of an existing discussion thread to which the comment will be added.
	DiscussionID string `json:"discussion_id,omitzero"`
	// ParentPageID: The ID of the Notion page where the comment will be added.
	ParentPageID string `json:"parent_page_id,omitzero"`
}
```

CreateCommentParams holds input parameters for [Client.CreateComment] (NOTION_CREATE_COMMENT).

**Campos:**

- `Comment` (`json.RawMessage`) — tag ``json:"comment"``: Comment: Content of the comment as a NotionRichText object or a JSON string.
- `DiscussionID` (`string`) — tag ``json:"discussion_id,omitzero"``: DiscussionID: The ID of an existing discussion thread to which the comment will be added.
- `ParentPageID` (`string`) — tag ``json:"parent_page_id,omitzero"``: ParentPageID: The ID of the Notion page where the comment will be added.

#### `type CreateDatabaseItemInput` (struct)

```go
type CreateDatabaseItemInput struct {
	// DatabaseID is the target Notion database UUID. Required.
	DatabaseID string
	// Properties holds the property values for the new row.
	Properties []PropertyValue
	// Content is optional plain text added as paragraph blocks in the row body,
	// preserved verbatim. Text above [MaxBlockTextUnits] UTF-16 code units is
	// split into consecutive paragraph blocks without losing any character.
	Content string
	// Icon is an optional single emoji character used as the row icon.
	Icon string
	// Cover is an optional publicly accessible cover image URL.
	Cover string
}
```

CreateDatabaseItemInput configures [Client.CreateDatabaseItem].

**Campos:**

- `DatabaseID` (`string`): DatabaseID is the target Notion database UUID. Required.
- `Properties` (`[]PropertyValue`): Properties holds the property values for the new row.
- `Content` (`string`): Content is optional plain text added as paragraph blocks in the row body,
- `Icon` (`string`): Icon is an optional single emoji character used as the row icon.
- `Cover` (`string`): Cover is an optional publicly accessible cover image URL.

#### `type CreateDatabaseItemResult` (struct)

```go
type CreateDatabaseItemResult struct {
	// ItemID is the created row/page UUID.
	ItemID string
	// URL is the Notion page URL when present in the response.
	URL string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the unmodified JSON payload returned by the tool.
	Raw json.RawMessage
}
```

CreateDatabaseItemResult holds the recognized fields and raw response from
[Client.CreateDatabaseItem].

**Campos:**

- `ItemID` (`string`): ItemID is the created row/page UUID.
- `URL` (`string`): URL is the Notion page URL when present in the response.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the unmodified JSON payload returned by the tool.

#### `type CreateDatabaseParams` (struct)

```go
type CreateDatabaseParams struct {
	// Title: The desired title for the new database.
	Title string `json:"title"`
	// ParentID: **CRITICAL: MUST BE A PAGE ID, NOT A DATABASE ID.** Databases can only be created as children of pages, not as children of other databases.
	ParentID string `json:"parent_id"`
	// Properties: Optional list defining the schema (columns) for the new database.
	Properties []json.RawMessage `json:"properties,omitzero"`
}
```

CreateDatabaseParams holds input parameters for [Client.CreateDatabase] (NOTION_CREATE_DATABASE).

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title: The desired title for the new database.
- `ParentID` (`string`) — tag ``json:"parent_id"``: ParentID: **CRITICAL: MUST BE A PAGE ID, NOT A DATABASE ID.** Databases can only be created as children of pages, not as children of other databases.
- `Properties` (`[]json.RawMessage`) — tag ``json:"properties,omitzero"``: Properties: Optional list defining the schema (columns) for the new database.

#### `type CreateFileUploadParams` (struct)

```go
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
```

CreateFileUploadParams holds input parameters for [Client.CreateFileUpload] (NOTION_CREATE_FILE_UPLOAD).

**Campos:**

- `Mode` (`string`) — tag ``json:"mode,omitzero"``: Mode: Upload mode: 'single_part' for direct upload (default, up to 20 MB), 'multi_part' for chunked uploads (requires paid Notion workspace),...
- `Filename` (`string`) — tag ``json:"filename,omitzero"``: Filename: Human-readable file name with extension.
- `ContentType` (`string`) — tag ``json:"content_type,omitzero"``: ContentType: MIME type of the file.
- `ExternalURL` (`string`) — tag ``json:"external_url,omitzero"``: ExternalURL: Public HTTPS URL to import.
- `NumberOfParts` (`*int64`) — tag ``json:"number_of_parts,omitzero"``: NumberOfParts: Total parts for a multi-part upload; required when mode='multi_part'.

#### `type CreateMarkdownPageInput` (struct)

```go
type CreateMarkdownPageInput struct {
	// ParentID is the parent Notion page or database UUID. Required.
	ParentID string
	// Title is the new page title, passed verbatim without trimming. Required.
	Title string
	// Markdown is optional Notion-flavored Markdown body content, passed
	// verbatim without trimming.
	Markdown string
	// Icon is an optional single emoji character used as the page icon.
	Icon string
	// Cover is an optional publicly accessible cover image URL.
	Cover string
}
```

CreateMarkdownPageInput configures [Client.CreateMarkdownPage].

**Campos:**

- `ParentID` (`string`): ParentID is the parent Notion page or database UUID. Required.
- `Title` (`string`): Title is the new page title, passed verbatim without trimming. Required.
- `Markdown` (`string`): Markdown is optional Notion-flavored Markdown body content, passed
- `Icon` (`string`): Icon is an optional single emoji character used as the page icon.
- `Cover` (`string`): Cover is an optional publicly accessible cover image URL.

#### `type CreateMarkdownPageResult` (struct)

```go
type CreateMarkdownPageResult struct {
	// PageID is the created Notion page UUID.
	PageID string
	// Title is the page title returned by Notion, or the requested title when
	// omitted in the response.
	Title string
	// URL is the Notion page URL when present in the response.
	URL string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the unmodified JSON payload returned by the tool.
	Raw json.RawMessage
}
```

CreateMarkdownPageResult holds the recognized fields and raw response from
[Client.CreateMarkdownPage].

**Campos:**

- `PageID` (`string`): PageID is the created Notion page UUID.
- `Title` (`string`): Title is the page title returned by Notion, or the requested title when
- `URL` (`string`): URL is the Notion page URL when present in the response.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the unmodified JSON payload returned by the tool.

#### `type CreatePageParams` (struct)

```go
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
```

CreatePageParams holds input parameters for [Client.CreatePage] (NOTION_CREATE_NOTION_PAGE).

**Campos:**

- `Icon` (`string`) — tag ``json:"icon,omitzero"``: Icon: An emoji to be used as the icon for the new page.
- `Cover` (`string`) — tag ``json:"cover,omitzero"``: Cover: The URL of an image to be used as the cover for the new page.
- `Title` (`string`) — tag ``json:"title"``: Title: The title of the new page to be created.
- `Markdown` (`string`) — tag ``json:"markdown,omitzero"``: Markdown: Page content as Notion-flavored Markdown.
- `ParentID` (`string`) — tag ``json:"parent_id"``: ParentID: CRITICAL: Must be either: 1) A valid Notion UUID in dashed format (8-4-4-4-12 hex characters like...

#### `type CreateViewParams` (struct)

```go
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
```

CreateViewParams holds input parameters for [Client.CreateView] (NOTION_CREATE_VIEW).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the view.
- `Type` (`string`) — tag ``json:"type"``: Type: Type of view to create.
- `Sorts` (`[]json.RawMessage`) — tag ``json:"sorts,omitzero"``: Sorts: View sorts.
- `Filter` (`json.RawMessage`) — tag ``json:"filter,omitzero"``: Filter: View filter in Notion data source query format.
- `ViewID` (`string`) — tag ``json:"view_id,omitzero"``: ViewID: Dashboard view ID to add this view to as a widget.
- `Position` (`json.RawMessage`) — tag ``json:"position,omitzero"``: Position: Position in the database view tab bar.
- `Placement` (`json.RawMessage`) — tag ``json:"placement,omitzero"``: Placement: Widget placement for dashboard views.
- `DatabaseID` (`string`) — tag ``json:"database_id,omitzero"``: DatabaseID: Database ID to create a top-level database view in.
- `Configuration` (`json.RawMessage`) — tag ``json:"configuration,omitzero"``: Configuration: View presentation configuration.
- `QuickFilters` (`json.RawMessage`) — tag ``json:"quick_filters,omitzero"``: QuickFilters: Pinned quick filters for the view.
- `DataSourceID` (`string`) — tag ``json:"data_source_id"``: DataSourceID: Data source ID this view is scoped to.
- `CreateDatabase` (`json.RawMessage`) — tag ``json:"create_database,omitzero"``: CreateDatabase: Create a linked database block on a page and add the view to it.

#### `type CreateViewQueryParams` (struct)

```go
type CreateViewQueryParams struct {
	// ViewID: ID of the Notion view to query.
	ViewID string `json:"view_id"`
	// PageSize: Number of results to return.
	PageSize *int64 `json:"page_size,omitzero"`
}
```

CreateViewQueryParams holds input parameters for [Client.CreateViewQuery] (NOTION_CREATE_VIEW_QUERY).

**Campos:**

- `ViewID` (`string`) — tag ``json:"view_id"``: ViewID: ID of the Notion view to query.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of results to return.

#### `type DatabaseFilter` (struct)

```go
type DatabaseFilter struct {
	// Property is the exact case-sensitive Notion database property name.
	Property string
	// PropertyType is the Notion filter type key (for example "title",
	// "rich_text", "select", "status", "number", "checkbox", "date").
	PropertyType string
	// Operator is the Notion filter operator (for example "equals",
	// "contains", "greater_than", "is_not_empty").
	Operator string
	// Value is the comparison value for Operator (for example a string,
	// number, or bool), preserved verbatim.
	Value any
}
```

DatabaseFilter represents a single Notion database property filter condition.

**Campos:**

- `Property` (`string`): Property is the exact case-sensitive Notion database property name.
- `PropertyType` (`string`): PropertyType is the Notion filter type key (for example "title",
- `Operator` (`string`): Operator is the Notion filter operator (for example "equals",
- `Value` (`any`): Value is the comparison value for Operator (for example a string,

#### `type DatabaseItem` (struct)

```go
type DatabaseItem struct {
	// ID is the row/page UUID when present.
	ID string
	// URL is the Notion page URL when present.
	URL string
	// Title is the best-effort title extracted from the row properties.
	Title string
	// Raw is the unmodified JSON object for this row.
	Raw json.RawMessage
}
```

DatabaseItem holds recognized fields and the original JSON of a single row
returned by [Client.QueryDatabaseSimple].

**Campos:**

- `ID` (`string`): ID is the row/page UUID when present.
- `URL` (`string`): URL is the Notion page URL when present.
- `Title` (`string`): Title is the best-effort title extracted from the row properties.
- `Raw` (`json.RawMessage`): Raw is the unmodified JSON object for this row.

#### `type DeleteBlockParams` (struct)

```go
type DeleteBlockParams struct {
	// BlockID: Identifier of the block, page, or database to be deleted (archived).
	BlockID string `json:"block_id"`
}
```

DeleteBlockParams holds input parameters for [Client.DeleteBlock] (NOTION_DELETE_BLOCK).

**Campos:**

- `BlockID` (`string`) — tag ``json:"block_id"``: BlockID: Identifier of the block, page, or database to be deleted (archived).

#### `type DeleteViewParams` (struct)

```go
type DeleteViewParams struct {
	// ViewID: ID of the Notion view to delete.
	ViewID string `json:"view_id"`
}
```

DeleteViewParams holds input parameters for [Client.DeleteView] (NOTION_DELETE_VIEW).

**Campos:**

- `ViewID` (`string`) — tag ``json:"view_id"``: ViewID: ID of the Notion view to delete.

#### `type DeleteViewQueryParams` (struct)

```go
type DeleteViewQueryParams struct {
	// ViewID: ID of the Notion view.
	ViewID string `json:"view_id"`
	// QueryID: ID of the cached Notion view query.
	QueryID string `json:"query_id"`
}
```

DeleteViewQueryParams holds input parameters for [Client.DeleteViewQuery] (NOTION_DELETE_VIEW_QUERY).

**Campos:**

- `ViewID` (`string`) — tag ``json:"view_id"``: ViewID: ID of the Notion view.
- `QueryID` (`string`) — tag ``json:"query_id"``: QueryID: ID of the cached Notion view query.

#### `type DuplicatePageParams` (struct)

```go
type DuplicatePageParams struct {
	// Title: An optional new title for the duplicated page.
	Title string `json:"title,omitzero"`
	// PageID: The unique identifier (UUID v4) of the Notion page to be duplicated.
	PageID string `json:"page_id"`
	// ParentID: The unique identifier (UUID v4) of the Notion page or database that will serve as the parent for the duplicated page.
	ParentID string `json:"parent_id"`
}
```

DuplicatePageParams holds input parameters for [Client.DuplicatePage] (NOTION_DUPLICATE_PAGE).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: An optional new title for the duplicated page.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The unique identifier (UUID v4) of the Notion page to be duplicated.
- `ParentID` (`string`) — tag ``json:"parent_id"``: ParentID: The unique identifier (UUID v4) of the Notion page or database that will serve as the parent for the duplicated page.

#### `type FetchAllBlockContentsParams` (struct)

```go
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
```

FetchAllBlockContentsParams holds input parameters for [Client.FetchAllBlockContents] (NOTION_FETCH_ALL_BLOCK_CONTENTS).

**Campos:**

- `BlockID` (`string`) — tag ``json:"block_id,omitzero"``: BlockID: Identifier (UUID) of the parent Notion block or page whose children to list.
- `PageURL` (`string`) — tag ``json:"page_url,omitzero"``: PageURL: Notion page URL from which to extract the page/block ID.
- `MaxDepth` (`*int64`) — tag ``json:"max_depth,omitzero"``: MaxDepth: Maximum recursion depth when recursive=true.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Maximum number of child blocks to return per request.
- `Recursive` (`*bool`) — tag ``json:"recursive,omitzero"``: Recursive: If true, fetches nested children for blocks with 'has_children' set to true, appending all descendants to the output list.
- `MaxBlocks` (`*int64`) — tag ``json:"max_blocks,omitzero"``: MaxBlocks: Maximum total blocks to return when recursive=true.

#### `type FetchBlockContentsParams` (struct)

```go
type FetchBlockContentsParams struct {
	// BlockID: UUID of the parent Notion block or page whose children are to be fetched.
	BlockID string `json:"block_id"`
	// PageSize: The maximum number of child blocks to return in a single response.
	PageSize *int64 `json:"page_size,omitzero"`
	// StartCursor: Pagination cursor from next_cursor in a previous API response.
	StartCursor string `json:"start_cursor,omitzero"`
}
```

FetchBlockContentsParams holds input parameters for [Client.FetchBlockContents] (NOTION_FETCH_BLOCK_CONTENTS).

**Campos:**

- `BlockID` (`string`) — tag ``json:"block_id"``: BlockID: UUID of the parent Notion block or page whose children are to be fetched.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The maximum number of child blocks to return in a single response.
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: Pagination cursor from next_cursor in a previous API response.

#### `type FetchBlockMetadataParams` (struct)

```go
type FetchBlockMetadataParams struct {
	// BlockID: The unique UUID identifier for the Notion block to be retrieved.
	BlockID string `json:"block_id"`
}
```

FetchBlockMetadataParams holds input parameters for [Client.FetchBlockMetadata] (NOTION_FETCH_BLOCK_METADATA).

**Campos:**

- `BlockID` (`string`) — tag ``json:"block_id"``: BlockID: The unique UUID identifier for the Notion block to be retrieved.

#### `type FetchCommentsParams` (struct)

```go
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
```

FetchCommentsParams holds input parameters for [Client.FetchComments] (NOTION_FETCH_COMMENTS).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: Identifier for a Notion page from which to fetch comments.
- `BlockID` (`string`) — tag ``json:"block_id,omitzero"``: BlockID: Identifier for a Notion block from which to fetch comments.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of comments to return in a single response page.
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: A pagination cursor.

#### `type FetchDataParams` (struct)

```go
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
```

FetchDataParams holds input parameters for [Client.FetchData] (NOTION_FETCH_DATA).

**Campos:**

- `Query` (`string`) — tag ``json:"query,omitzero"``: Query: An optional search query to filter pages and/or databases by their title or content.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The maximum number of items per page (1-100).
- `FetchType` (`string`) — tag ``json:"fetch_type"``: FetchType: Specifies what type of Notion data to fetch.
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: Pagination cursor to fetch the next page of results.
- `OriginalPageSize` (`*int64`) — tag ``json:"original_page_size,omitzero"``: OriginalPageSize: The original page size value before it was capped.
- `PageSizeWasCapped` (`*bool`) — tag ``json:"page_size_was_capped,omitzero"``: PageSizeWasCapped: Indicates whether the page size was capped to the maximum allowed value.

#### `type FetchDatabaseParams` (struct)

```go
type FetchDatabaseParams struct {
	// DatabaseID: Required. The unique identifier of the Notion database in UUID format (e.g., '2ec43c10-7ecd-8159-a8f4-ff16630df66c') or unhyphenated...
	DatabaseID string `json:"database_id"`
}
```

FetchDatabaseParams holds input parameters for [Client.FetchDatabase] (NOTION_FETCH_DATABASE).

**Campos:**

- `DatabaseID` (`string`) — tag ``json:"database_id"``: DatabaseID: Required. The unique identifier of the Notion database in UUID format (e.g., '2ec43c10-7ecd-8159-a8f4-ff16630df66c') or unhyphenated...

#### `type FetchRowParams` (struct)

```go
type FetchRowParams struct {
	// PageID: The UUID of the Notion page (which represents a row in a database) to retrieve.
	PageID string `json:"page_id"`
}
```

FetchRowParams holds input parameters for [Client.FetchRow] (NOTION_FETCH_ROW).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The UUID of the Notion page (which represents a row in a database) to retrieve.

#### `type GetAboutMeParams` (struct)

```go
type GetAboutMeParams struct {
}
```

GetAboutMeParams holds input parameters for [Client.GetAboutMe] (NOTION_GET_ABOUT_ME).

#### `type GetAboutUserParams` (struct)

```go
type GetAboutUserParams struct {
	// UserID: The unique identifier of the Notion user whose details are to be retrieved.
	UserID string `json:"user_id"`
}
```

GetAboutUserParams holds input parameters for [Client.GetAboutUser] (NOTION_GET_ABOUT_USER).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The unique identifier of the Notion user whose details are to be retrieved.

#### `type GetPageMarkdownParams` (struct)

```go
type GetPageMarkdownParams struct {
	// PageID: The UUID of the Notion page to retrieve as markdown.
	PageID string `json:"page_id"`
	// IncludeTranscript: Set to true to include meeting note transcripts in the markdown response.
	IncludeTranscript *bool `json:"include_transcript,omitzero"`
}
```

GetPageMarkdownParams holds input parameters for [Client.GetPageMarkdown] (NOTION_GET_PAGE_MARKDOWN).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The UUID of the Notion page to retrieve as markdown.
- `IncludeTranscript` (`*bool`) — tag ``json:"include_transcript,omitzero"``: IncludeTranscript: Set to true to include meeting note transcripts in the markdown response.

#### `type GetPagePropertyParams` (struct)

```go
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
```

GetPagePropertyParams holds input parameters for [Client.GetPageProperty] (NOTION_GET_PAGE_PROPERTY_ACTION).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Identifier of the Notion page (e.g., '067dd719-a912-471e-a9a3-ac10710e78b4') from which to retrieve the property.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: For paginated property types (e.g., 'relation', 'rollup', 'rich_text' if content is extensive), this specifies the number of items to...
- `PropertyID` (`string`) — tag ``json:"property_id"``: PropertyID: Identifier or name of the property to retrieve.
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: For paginated properties, if a previous request's response indicated `has_more: true`, provide the `next_cursor` value here to fetch the...

#### `type GetPluginParams` (struct)

```go
type GetPluginParams struct {
	// PluginID: Plugin ID returned by NOTION_LIST_PLUGINS.
	PluginID string `json:"plugin_id"`
}
```

GetPluginParams holds input parameters for [Client.GetPlugin] (NOTION_GET_PLUGIN).

**Campos:**

- `PluginID` (`string`) — tag ``json:"plugin_id"``: PluginID: Plugin ID returned by NOTION_LIST_PLUGINS.

#### `type GetViewQueryResultsParams` (struct)

```go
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
```

GetViewQueryResultsParams holds input parameters for [Client.GetViewQueryResults] (NOTION_GET_VIEW_QUERY_RESULTS).

**Campos:**

- `ViewID` (`string`) — tag ``json:"view_id"``: ViewID: ID of the Notion view.
- `QueryID` (`string`) — tag ``json:"query_id"``: QueryID: ID of the cached Notion view query.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of results to return.
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: Opaque next_cursor from a previous query page.

#### `type InsertRowFromNLParams` (struct)

```go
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
```

InsertRowFromNLParams holds input parameters for [Client.InsertRowFromNL] (NOTION_INSERT_ROW_FROM_NL).

**Campos:**

- `Icon` (`string`) — tag ``json:"icon,omitzero"``: Icon: Optional emoji icon for the page.
- `Cover` (`string`) — tag ``json:"cover,omitzero"``: Cover: Optional cover image URL for the page.
- `NlQuery` (`string`) — tag ``json:"nl_query"``: NlQuery: Natural language description of the row to create.
- `DatabaseID` (`string`) — tag ``json:"database_id"``: DatabaseID: Notion database UUID where the new row will be inserted.

#### `type InsertRowParams` (struct)

```go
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
```

InsertRowParams holds input parameters for [Client.InsertRow] (NOTION_INSERT_ROW_DATABASE).

**Campos:**

- `Icon` (`string`) — tag ``json:"icon,omitzero"``: Icon: Emoji to be used as the page icon.
- `Cover` (`string`) — tag ``json:"cover,omitzero"``: Cover: URL of an external image to set as the page cover.
- `Properties` (`[]json.RawMessage`) — tag ``json:"properties,omitzero"``: Properties: Property values for the new page.
- `DatabaseID` (`string`) — tag ``json:"database_id"``: DatabaseID: Identifier (UUID) of the Notion database where the new page (row) will be inserted.
- `ChildBlocks` (`[]json.RawMessage`) — tag ``json:"child_blocks,omitzero"``: ChildBlocks: A list of `NotionRichText` objects defining content blocks (e.g., paragraphs, headings, media) to append to the new page's body.

#### `type ListDataSourceTemplatesParams` (struct)

```go
type ListDataSourceTemplatesParams struct {
	// PageSize: Number of templates to return per page (1–100).
	PageSize *int64 `json:"page_size,omitzero"`
	// StartCursor: Cursor for pagination.
	StartCursor string `json:"start_cursor,omitzero"`
	// DataSourceID: Data source ID (UUIDv4).
	DataSourceID string `json:"data_source_id"`
}
```

ListDataSourceTemplatesParams holds input parameters for [Client.ListDataSourceTemplates] (NOTION_LIST_DATA_SOURCE_TEMPLATES).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of templates to return per page (1–100).
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: Cursor for pagination.
- `DataSourceID` (`string`) — tag ``json:"data_source_id"``: DataSourceID: Data source ID (UUIDv4).

#### `type ListFileUploadsParams` (struct)

```go
type ListFileUploadsParams struct {
	// PageSize: Controls how many items the response includes from the complete list.
	PageSize *int64 `json:"page_size,omitzero"`
	// StartCursor: Accepts a next_cursor value from a previous response.
	StartCursor string `json:"start_cursor,omitzero"`
}
```

ListFileUploadsParams holds input parameters for [Client.ListFileUploads] (NOTION_LIST_FILE_UPLOADS).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Controls how many items the response includes from the complete list.
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: Accepts a next_cursor value from a previous response.

#### `type ListPluginsParams` (struct)

```go
type ListPluginsParams struct {
	// PageSize: Maximum number of plugins to return from 1 through 100.
	PageSize *int64 `json:"page_size,omitzero"`
	// StartCursor: Opaque next_cursor from the previous response.
	StartCursor string `json:"start_cursor,omitzero"`
}
```

ListPluginsParams holds input parameters for [Client.ListPlugins] (NOTION_LIST_PLUGINS).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Maximum number of plugins to return from 1 through 100.
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: Opaque next_cursor from the previous response.

#### `type ListUsersParams` (struct)

```go
type ListUsersParams struct {
	// PageSize: The desired number of users to retrieve per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// StartCursor: If omitted, retrieves the first page of users.
	StartCursor string `json:"start_cursor,omitzero"`
}
```

ListUsersParams holds input parameters for [Client.ListUsers] (NOTION_LIST_USERS).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The desired number of users to retrieve per page.
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: If omitted, retrieves the first page of users.

#### `type ListViewsParams` (struct)

```go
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
```

ListViewsParams holds input parameters for [Client.ListViews] (NOTION_LIST_VIEWS).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of view references to return.
- `DatabaseID` (`string`) — tag ``json:"database_id,omitzero"``: DatabaseID: Database ID to list views for.
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: Opaque next_cursor from a previous response.
- `DataSourceID` (`string`) — tag ``json:"data_source_id,omitzero"``: DataSourceID: Data source ID to list views for.

#### `type MovePageParams` (struct)

```go
type MovePageParams struct {
	// Parent: Parent destination for the page.
	Parent string `json:"parent"`
	// PageID: The ID of the page to move.
	PageID string `json:"page_id"`
}
```

MovePageParams holds input parameters for [Client.MovePage] (NOTION_MOVE_PAGE).

**Campos:**

- `Parent` (`string`) — tag ``json:"parent"``: Parent: Parent destination for the page.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The ID of the page to move.

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a Notion [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every Notion tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every Notion
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio Notion toolkit version
(default [DefaultVersion]).

#### `type PropertyValue` (struct)

```go
type PropertyValue struct {
	// Name is the exact case-sensitive Notion database property name.
	Name string
	// Type is the Notion property type.
	Type string
	// Value is the string-formatted value expected by Notion, preserved
	// verbatim without trimming.
	Value string
}
```

PropertyValue describes a single database property value for
[Client.CreateDatabaseItem].

Known types follow the NOTION_INSERT_ROW_DATABASE documentation (title,
rich_text, number, select, multi_select, date, people, relation, checkbox,
url, files, email, phone_number). Unknown types are forwarded verbatim
without inventing formats.

**Campos:**

- `Name` (`string`): Name is the exact case-sensitive Notion database property name.
- `Type` (`string`): Type is the Notion property type.
- `Value` (`string`): Value is the string-formatted value expected by Notion, preserved

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Notion tool slug.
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

ProviderError represents a failure that originated in the Notion API
while executing a Composio Notion tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream provider fields such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Notion tool slug.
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

#### `type QueryDataSourceParams` (struct)

```go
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
```

QueryDataSourceParams holds input parameters for [Client.QueryDataSource] (NOTION_QUERY_DATA_SOURCE).

**Campos:**

- `Sorts` (`[]json.RawMessage`) — tag ``json:"sorts,omitzero"``: Sorts: List of sort criteria in order of precedence.
- `Filter` (`json.RawMessage`) — tag ``json:"filter,omitzero"``: Filter: Filter object to limit returned entries.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Maximum number of items to return (1-100).
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: Cursor from a prior response's `next_cursor` for fetching the next page.
- `DataSourceID` (`string`) — tag ``json:"data_source_id"``: DataSourceID: UUID of the Notion data source to query (with or without hyphens).
- `FilterProperties` (`[]string`) — tag ``json:"filter_properties,omitzero"``: FilterProperties: List of property names or IDs to include in each returned item's properties object.

#### `type QueryDatabaseParams` (struct)

```go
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
```

QueryDatabaseParams holds input parameters for [Client.QueryDatabase] (NOTION_QUERY_DATABASE).

**Campos:**

- `Sorts` (`[]json.RawMessage`) — tag ``json:"sorts,omitzero"``: Sorts: List of sort rules to order the database query results.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of items (database rows/pages) to return per request.
- `DatabaseID` (`string`) — tag ``json:"database_id"``: DatabaseID: The UUID of the Notion DATABASE to query (32-character hex string, optionally with hyphens).
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: An opaque pagination cursor for fetching the next page of results.
- `DataSourceID` (`string`) — tag ``json:"data_source_id,omitzero"``: DataSourceID: Select the data source to query when Notion rejects a database with multiple data sources.

#### `type QueryDatabaseSimpleInput` (struct)

```go
type QueryDatabaseSimpleInput struct {
	// DatabaseID is the Notion database UUID to query. Required.
	DatabaseID string
	// Filter is an optional single-property filter condition.
	Filter *DatabaseFilter
	// SortProperty is an optional property name or system timestamp
	// ("created_time", "last_edited_time") to sort by.
	SortProperty string
	// SortDirection is "ascending" or "descending" (defaults to "ascending"
	// when SortProperty is set).
	SortDirection string
	// PageSize limits the number of rows returned (1 to 100).
	PageSize *int64
	// StartCursor is the pagination cursor from a previous query.
	StartCursor string
}
```

QueryDatabaseSimpleInput configures [Client.QueryDatabaseSimple].

**Campos:**

- `DatabaseID` (`string`): DatabaseID is the Notion database UUID to query. Required.
- `Filter` (`*DatabaseFilter`): Filter is an optional single-property filter condition.
- `SortProperty` (`string`): SortProperty is an optional property name or system timestamp
- `SortDirection` (`string`): SortDirection is "ascending" or "descending" (defaults to "ascending"
- `PageSize` (`*int64`): PageSize limits the number of rows returned (1 to 100).
- `StartCursor` (`string`): StartCursor is the pagination cursor from a previous query.

#### `type QueryDatabaseSimpleResult` (struct)

```go
type QueryDatabaseSimpleResult struct {
	// Items contains the parsed database rows.
	Items []DatabaseItem
	// NextCursor is the pagination cursor for the next page, if any.
	NextCursor string
	// HasMore reports whether more rows are available.
	HasMore bool
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the unmodified JSON payload returned by the tool.
	Raw json.RawMessage
}
```

QueryDatabaseSimpleResult holds the rows, pagination state, and raw response
from [Client.QueryDatabaseSimple].

**Campos:**

- `Items` (`[]DatabaseItem`): Items contains the parsed database rows.
- `NextCursor` (`string`): NextCursor is the pagination cursor for the next page, if any.
- `HasMore` (`bool`): HasMore reports whether more rows are available.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the unmodified JSON payload returned by the tool.

#### `type QueryDatabaseWithFilterParams` (struct)

```go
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
```

QueryDatabaseWithFilterParams holds input parameters for [Client.QueryDatabaseWithFilter] (NOTION_QUERY_DATABASE_WITH_FILTER).

**Campos:**

- `Sorts` (`[]json.RawMessage`) — tag ``json:"sorts,omitzero"``: Sorts: List of sort criteria in order of precedence.
- `Filter` (`json.RawMessage`) — tag ``json:"filter,omitzero"``: Filter: PREREQUISITE: Call NOTION_FETCH_DATABASE first to discover property names and types.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Maximum number of items to return (1–100).
- `DatabaseID` (`string`) — tag ``json:"database_id"``: DatabaseID: The UUID of the Notion database to query (32 character hex string, with hyphens or without).
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: Cursor from a prior response's `next_cursor` for fetching the next page.
- `ComposioExecutionMessage` (`string`) — tag ``json:"composio_execution_message,omitzero"``: ComposioExecutionMessage: Internal message about any automatic conversions made during execution.

#### `type ReplacePageContentParams` (struct)

```go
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
```

ReplacePageContentParams holds input parameters for [Client.ReplacePageContent] (NOTION_REPLACE_PAGE_CONTENT).

**Campos:**

- `DryRun` (`*bool`) — tag ``json:"dry_run,omitzero"``: DryRun: If True, returns what would be deleted and appended without making any changes.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The unique identifier (UUID) of the page whose content will be replaced.
- `NewChildren` (`[]json.RawMessage`) — tag ``json:"new_children"``: NewChildren: Array of block objects to append to the page after clearing existing content.
- `BackupParent` (`json.RawMessage`) — tag ``json:"backup_parent,omitzero"``: BackupParent: Parent specification for backup page creation.
- `CreateBackup` (`*bool`) — tag ``json:"create_backup,omitzero"``: CreateBackup: Whether to create a backup page with the current content before replacing it.
- `BackupTitleSuffix` (`string`) — tag ``json:"backup_title_suffix,omitzero"``: BackupTitleSuffix: Suffix to append to the original page title when creating a backup page.
- `ArchiveExistingChildren` (`*bool`) — tag ``json:"archive_existing_children,omitzero"``: ArchiveExistingChildren: Whether to delete (archive) existing child blocks before appending new content.

#### `type RetrieveCommentParams` (struct)

```go
type RetrieveCommentParams struct {
	// CommentID: Identifier for the comment to retrieve.
	CommentID string `json:"comment_id"`
}
```

RetrieveCommentParams holds input parameters for [Client.RetrieveComment] (NOTION_RETRIEVE_COMMENT).

**Campos:**

- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: Identifier for the comment to retrieve.

#### `type RetrieveDatabasePropertyParams` (struct)

```go
type RetrieveDatabasePropertyParams struct {
	// DatabaseID: Identifier for the database.
	DatabaseID string `json:"database_id"`
	// PropertyID: Identifier for the property.
	PropertyID string `json:"property_id"`
}
```

RetrieveDatabasePropertyParams holds input parameters for [Client.RetrieveDatabaseProperty] (NOTION_RETRIEVE_DATABASE_PROPERTY).

**Campos:**

- `DatabaseID` (`string`) — tag ``json:"database_id"``: DatabaseID: Identifier for the database.
- `PropertyID` (`string`) — tag ``json:"property_id"``: PropertyID: Identifier for the property.

#### `type RetrieveFileUploadParams` (struct)

```go
type RetrieveFileUploadParams struct {
	// FileUploadID: The unique identifier (UUID) of the file upload to retrieve.
	FileUploadID string `json:"file_upload_id"`
}
```

RetrieveFileUploadParams holds input parameters for [Client.RetrieveFileUpload] (NOTION_RETRIEVE_FILE_UPLOAD).

**Campos:**

- `FileUploadID` (`string`) — tag ``json:"file_upload_id"``: FileUploadID: The unique identifier (UUID) of the file upload to retrieve.

#### `type RetrievePageParams` (struct)

```go
type RetrievePageParams struct {
	// PageID: The UUID of the Notion page to retrieve.
	PageID string `json:"page_id"`
}
```

RetrievePageParams holds input parameters for [Client.RetrievePage] (NOTION_RETRIEVE_PAGE).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: The UUID of the Notion page to retrieve.

#### `type RetrieveViewParams` (struct)

```go
type RetrieveViewParams struct {
	// ViewID: ID of the Notion view to retrieve.
	ViewID string `json:"view_id"`
}
```

RetrieveViewParams holds input parameters for [Client.RetrieveView] (NOTION_RETRIEVE_VIEW).

**Campos:**

- `ViewID` (`string`) — tag ``json:"view_id"``: ViewID: ID of the Notion view to retrieve.

#### `type SearchInput` (struct)

```go
type SearchInput struct {
	// Query is the optional title search text, preserved verbatim.
	Query string
	// ObjectType optionally restricts results to "page" or "database".
	ObjectType string
	// SortDirection optionally sorts by last_edited_time ("ascending" or
	// "descending").
	SortDirection string
	// PageSize limits the number of results returned (1 to 100).
	PageSize *int64
	// StartCursor is the pagination cursor from a previous search.
	StartCursor string
	// FilterProperties optionally limits returned page properties by name or ID.
	FilterProperties []string
}
```

SearchInput configures [Client.Search].

**Campos:**

- `Query` (`string`): Query is the optional title search text, preserved verbatim.
- `ObjectType` (`string`): ObjectType optionally restricts results to "page" or "database".
- `SortDirection` (`string`): SortDirection optionally sorts by last_edited_time ("ascending" or
- `PageSize` (`*int64`): PageSize limits the number of results returned (1 to 100).
- `StartCursor` (`string`): StartCursor is the pagination cursor from a previous search.
- `FilterProperties` (`[]string`): FilterProperties optionally limits returned page properties by name or ID.

#### `type SearchItem` (struct)

```go
type SearchItem struct {
	// ID is the page or database UUID when present.
	ID string
	// Object is the Notion object type (for example "page" or "database").
	Object string
	// Title is the best-effort title extracted from the object.
	Title string
	// URL is the Notion URL when present.
	URL string
	// Raw is the unmodified JSON object for this search result.
	Raw json.RawMessage
}
```

SearchItem holds recognized fields and original JSON for one search match.

**Campos:**

- `ID` (`string`): ID is the page or database UUID when present.
- `Object` (`string`): Object is the Notion object type (for example "page" or "database").
- `Title` (`string`): Title is the best-effort title extracted from the object.
- `URL` (`string`): URL is the Notion URL when present.
- `Raw` (`json.RawMessage`): Raw is the unmodified JSON object for this search result.

#### `type SearchPagesParams` (struct)

```go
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
```

SearchPagesParams holds input parameters for [Client.SearchPages] (NOTION_SEARCH_NOTION_PAGE).

**Campos:**

- `Query` (`string`) — tag ``json:"query,omitzero"``: Query: Text to search for in page and database titles.
- `Direction` (`string`) — tag ``json:"direction,omitzero"``: Direction: Specifies the sort direction for the results.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of items to include in the response.
- `Timestamp` (`string`) — tag ``json:"timestamp,omitzero"``: Timestamp: The timestamp field to sort the results by.
- `FilterValue` (`string`) — tag ``json:"filter_value,omitzero"``: FilterValue: Filters results by object type: 'page' or 'database'.
- `StartCursor` (`string`) — tag ``json:"start_cursor,omitzero"``: StartCursor: An opaque cursor value from a previous response's `next_cursor` field.
- `FilterProperty` (`string`) — tag ``json:"filter_property,omitzero"``: FilterProperty: The property to filter the search results by.
- `FilterProperties` (`[]string`) — tag ``json:"filter_properties,omitzero"``: FilterProperties: List of property names or IDs to include in each returned page's properties object.

#### `type SearchResult` (struct)

```go
type SearchResult struct {
	// Items contains the parsed search matches.
	Items []SearchItem
	// NextCursor is the pagination cursor for the next page, if any.
	NextCursor string
	// HasMore reports whether more matches are available.
	HasMore bool
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the unmodified JSON payload returned by the tool.
	Raw json.RawMessage
}
```

SearchResult holds the search matches, pagination state, and raw response
from [Client.Search].

**Campos:**

- `Items` (`[]SearchItem`): Items contains the parsed search matches.
- `NextCursor` (`string`): NextCursor is the pagination cursor for the next page, if any.
- `HasMore` (`bool`): HasMore reports whether more matches are available.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the unmodified JSON payload returned by the tool.

#### `type SendFileUploadParams` (struct)

```go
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
```

SendFileUploadParams holds input parameters for [Client.SendFileUpload] (NOTION_SEND_FILE_UPLOAD).

**Campos:**

- `File` (`json.RawMessage`) — tag ``json:"file"``: File: File information including name and mimetype.
- `PartNumber` (`*int64`) — tag ``json:"part_number,omitzero"``: PartNumber: Required when the file upload mode is 'multi_part'.
- `FileUploadID` (`string`) — tag ``json:"file_upload_id"``: FileUploadID: Identifier of the file upload object to send data for.
- `FileContentBase64` (`string`) — tag ``json:"file_content_base64,omitzero"``: FileContentBase64: Optional base64-encoded file content.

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

ToolResult holds the structured output returned by a Composio Notion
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

#### `type UpdateBlockParams` (struct)

```go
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
```

UpdateBlockParams holds input parameters for [Client.UpdateBlock] (NOTION_UPDATE_BLOCK).

**Campos:**

- `Content` (`string`) — tag ``json:"content"``: Content: The new text content for the block.
- `BlockID` (`string`) — tag ``json:"block_id"``: BlockID: Identifier of the Notion block to be updated.
- `Language` (`string`) — tag ``json:"language,omitzero"``: Language: Programming language for code blocks.
- `BlockType` (`string`) — tag ``json:"block_type,omitzero"``: BlockType: The type of the block being updated.
- `AdditionalProperties` (`json.RawMessage`) — tag ``json:"additional_properties,omitzero"``: AdditionalProperties: Optional dictionary of type-specific properties.

#### `type UpdateCommentParams` (struct)

```go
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
```

UpdateCommentParams holds input parameters for [Client.UpdateComment] (NOTION_UPDATE_COMMENT).

**Campos:**

- `Markdown` (`string`) — tag ``json:"markdown,omitzero"``: Markdown: Updated inline comment content as Markdown.
- `RichText` (`[]json.RawMessage`) — tag ``json:"rich_text,omitzero"``: RichText: Up to 100 updated Notion text, mention, or equation objects.
- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: Identifier of a comment created by this connection.
- `MarkdownVersion` (`string`) — tag ``json:"markdown_version,omitzero"``: MarkdownVersion: Markdown parser version.

#### `type UpdateDatabaseSchemaParams` (struct)

```go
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
```

UpdateDatabaseSchemaParams holds input parameters for [Client.UpdateDatabaseSchema] (NOTION_UPDATE_SCHEMA_DATABASE).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: New title for the database.
- `Properties` (`[]json.RawMessage`) — tag ``json:"properties,omitzero"``: Properties: List of property (column) updates for the database schema.
- `DatabaseID` (`string`) — tag ``json:"database_id"``: DatabaseID: REQUIRED: The UUID identifier of the Notion database to update.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New description for the database.

#### `type UpdatePageMarkdownParams` (struct)

```go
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
```

UpdatePageMarkdownParams holds input parameters for [Client.UpdatePageMarkdown] (NOTION_UPDATE_PAGE_MARKDOWN).

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type: Use update_content for targeted edits or replace_content for a full replacement.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: UUID of the Notion page to update.
- `UpdateContent` (`json.RawMessage`) — tag ``json:"update_content,omitzero"``: UpdateContent: Targeted search-and-replace command, required only for type update_content.
- `ReplaceContent` (`json.RawMessage`) — tag ``json:"replace_content,omitzero"``: ReplaceContent: Full replacement command, required only for type replace_content.

#### `type UpdatePageParams` (struct)

```go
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
```

UpdatePageParams holds input parameters for [Client.UpdatePage] (NOTION_UPDATE_PAGE).

**Campos:**

- `Icon` (`json.RawMessage`) — tag ``json:"icon,omitzero"``: Icon: Page icon object.
- `Cover` (`json.RawMessage`) — tag ``json:"cover,omitzero"``: Cover: Page cover image.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Identifier for the Notion page to be updated.
- `Archived` (`*bool`) — tag ``json:"archived,omitzero"``: Archived: Set to true to archive (trash) the page, false to restore.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitzero"``: Properties: Dictionary mapping property names to property value objects.

#### `type UpdateRowParams` (struct)

```go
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
```

UpdateRowParams holds input parameters for [Client.UpdateRow] (NOTION_UPDATE_ROW_DATABASE).

**Campos:**

- `Icon` (`string`) — tag ``json:"icon,omitzero"``: Icon: The emoji to be used as the icon for the page.
- `Cover` (`string`) — tag ``json:"cover,omitzero"``: Cover: URL of an external image to be used as the cover for the page (e.g., 'https://google.com/image.png').
- `RowID` (`string`) — tag ``json:"row_id"``: RowID: REQUIRED: The page UUID of the database row to update.
- `DeleteRow` (`*bool`) — tag ``json:"delete_row,omitzero"``: DeleteRow: If true, the row (page) will be archived, effectively deleting it from the active view.
- `Properties` (`[]json.RawMessage`) — tag ``json:"properties,omitzero"``: Properties: List of properties to update.

#### `type UpdateViewParams` (struct)

```go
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
```

UpdateViewParams holds input parameters for [Client.UpdateView] (NOTION_UPDATE_VIEW).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name for the view.
- `Sorts` (`[]json.RawMessage`) — tag ``json:"sorts,omitzero"``: Sorts: View sorts. Set null explicitly to clear existing sorts.
- `Filter` (`json.RawMessage`) — tag ``json:"filter,omitzero"``: Filter: View filter. Set null explicitly to clear an existing filter.
- `ViewID` (`string`) — tag ``json:"view_id"``: ViewID: ID of the Notion view to update.
- `Configuration` (`json.RawMessage`) — tag ``json:"configuration,omitzero"``: Configuration: View presentation configuration.
- `QuickFilters` (`json.RawMessage`) — tag ``json:"quick_filters,omitzero"``: QuickFilters: Quick filters. Set null explicitly to clear all quick filters.

#### `type UpsertRowsParams` (struct)

```go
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
```

UpsertRowsParams holds input parameters for [Client.UpsertRows] (NOTION_UPSERT_ROW_DATABASE).

**Campos:**

- `Items` (`[]json.RawMessage`) — tag ``json:"items"``: Items: Array of items to upsert.
- `Options` (`json.RawMessage`) — tag ``json:"options,omitzero"``: Options: Options controlling upsert behavior.
- `DatabaseID` (`string`) — tag ``json:"database_id,omitzero"``: DatabaseID: UUID of the Notion database (legacy).
- `DataSourceID` (`string`) — tag ``json:"data_source_id,omitzero"``: DataSourceID: UUID of the Notion data source (preferred).

#### `type WhoAmIParams` (struct)

```go
type WhoAmIParams struct {
}
```

WhoAmIParams holds input parameters for [Client.WhoAmI] (NOTION_WHO_AM_I).

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/notion/examples/crm-upsert"
```

Command crm-upsert upserts a lead row into a Notion database without duplicates.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/notion/examples/markdown-note"
```

Command markdown-note creates a Notion page from Markdown and reads it back.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/notion/examples/natural-language-row"
```

Command natural-language-row inserts a Notion database row from natural language.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/notion/examples/task-webhook-sync"
```

Command task-webhook-sync searches Notion pages or retrieves a page by ID.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/notion/examples/tech-docs"
```

Command tech-docs creates a technical Notion page with code and table blocks.

