package notion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

const (
	// MaxBlockTextUnits is the hard Notion API limit per rich_text text.content
	// block, measured in UTF-16 code units (surrogate pairs such as emojis
	// count as 2 units).
	MaxBlockTextUnits = 2000
	// maxBlocksPerAppend is the maximum number of child blocks accepted by
	// Notion in a single append request.
	maxBlocksPerAppend = 100
)

var (
	// ErrUnrecognizedResponse is returned when a tool succeeded but the
	// response payload does not match any structure recognized by the shortcut.
	// Inspect Raw and LogID on the returned result.
	ErrUnrecognizedResponse = errors.New("notion: unrecognized tool response payload")
	// ErrPageCreateUncertain is returned by [Client.CreateMarkdownPage] when
	// the tool call succeeded without returning a page identifier. Inspect Raw
	// and LogID before retrying.
	ErrPageCreateUncertain = errors.New("notion: page create succeeded without a page id; verify before retrying")
	// ErrItemCreateUncertain is returned by [Client.CreateDatabaseItem] when
	// the tool call succeeded without returning a row/page identifier. Inspect
	// Raw and LogID before retrying.
	ErrItemCreateUncertain = errors.New("notion: database item create succeeded without an item id; verify before retrying")
	// ErrAppendCursorMissing is returned by [Client.AppendContent] when After
	// is used across multiple batches and a batch response does not include the
	// last created block identifier needed to keep block order intact.
	ErrAppendCursorMissing = errors.New("notion: append response missing last block id to continue after; inspect progress before retrying")
	// ErrTextTooLong is returned when a title or rich_text property exceeds
	// [MaxBlockTextUnits] UTF-16 code units and cannot be split automatically.
	ErrTextTooLong = errors.New("notion: text exceeds Notion 2000 UTF-16 code-unit limit")
)

// CreateMarkdownPageInput configures [Client.CreateMarkdownPage].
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

// CreateMarkdownPageResult holds the recognized fields and raw response from
// [Client.CreateMarkdownPage].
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

// CreateMarkdownPage creates a Notion page with optional Notion-flavored
// Markdown content via [Client.CreatePage].
//
// This write operation is never retried automatically. If the call returns
// [ErrPageCreateUncertain] or [composio.ErrWriteResponseUnreadable], check the
// workspace before retrying.
func (c *Client) CreateMarkdownPage(ctx context.Context, in CreateMarkdownPageInput) (CreateMarkdownPageResult, *composio.Response, error) {
	parentID := strings.TrimSpace(in.ParentID)
	if parentID == "" {
		return CreateMarkdownPageResult{}, nil, errors.New("notion: parent_id is required")
	}
	if strings.TrimSpace(in.Title) == "" {
		return CreateMarkdownPageResult{}, nil, errors.New("notion: title is required")
	}

	toolRes, resp, err := c.CreatePage(ctx, CreatePageParams{
		ParentID: parentID,
		Title:    in.Title,
		Markdown: in.Markdown,
		Icon:     strings.TrimSpace(in.Icon),
		Cover:    strings.TrimSpace(in.Cover),
	})
	if err != nil {
		return CreateMarkdownPageResult{LogID: toolRes.LogID, Raw: toolRes.Data}, resp, err
	}

	out := CreateMarkdownPageResult{
		Title: in.Title,
		LogID: toolRes.LogID,
		Raw:   toolRes.Data,
	}
	obj := extractResponseObject(toolRes.Data)
	out.PageID = firstStringField(obj, "id", "page_id", "pageId")
	out.URL = firstStringField(obj, "url", "page_url")
	if respTitle := extractObjectTitle(obj); respTitle != "" {
		out.Title = respTitle
	}
	if out.PageID == "" {
		return out, resp, ErrPageCreateUncertain
	}
	return out, resp, nil
}

// AppendContentInput configures [Client.AppendContent].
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

// AppendContentResult holds the outcome and partial progress of
// [Client.AppendContent].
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

// AppendContent appends plain text or paragraphs to a Notion page or block via
// [Client.AppendTextBlocks], automatically splitting texts above the Notion
// 2,000 UTF-16 code-unit limit without losing or splitting characters and
// sending batches of up to 100 blocks per request.
//
// If a batch fails midway, the returned [AppendContentResult] reports how many
// blocks already succeeded (Chunks), all collected LogIDs, LastBlockID, and
// NextIndex so callers can resume without duplicating already-written blocks.
//
// Write operations are never retried automatically.
func (c *Client) AppendContent(ctx context.Context, in AppendContentInput) (AppendContentResult, *composio.Response, error) {
	parentID := strings.TrimSpace(in.ParentID)
	if parentID == "" {
		return AppendContentResult{}, nil, errors.New("notion: parent_id is required")
	}
	limit := in.MaxChunkUnits
	if limit == 0 {
		limit = MaxBlockTextUnits
	}
	if limit < 0 || limit > MaxBlockTextUnits {
		return AppendContentResult{}, nil, fmt.Errorf("notion: max_chunk_units must be between 1 and %d", MaxBlockTextUnits)
	}

	var chunks []string
	if in.Text != "" {
		chunks = append(chunks, splitTextUTF16(in.Text, limit)...)
	}
	for _, p := range in.Paragraphs {
		if p == "" {
			continue
		}
		chunks = append(chunks, splitTextUTF16(p, limit)...)
	}
	if len(chunks) == 0 {
		return AppendContentResult{}, nil, errors.New("notion: text or paragraphs is required")
	}

	blocks := make([]json.RawMessage, 0, len(chunks))
	for _, chunk := range chunks {
		blocks = append(blocks, buildParagraphBlock(chunk))
	}

	if in.StartIndex < 0 || in.StartIndex > len(blocks) {
		return AppendContentResult{}, nil, fmt.Errorf("notion: start_index must be between 0 and %d", len(blocks))
	}
	if in.StartIndex == len(blocks) {
		return AppendContentResult{
			ParentID:  parentID,
			Chunks:    0,
			NextIndex: len(blocks),
			LogIDs:    []string{},
		}, nil, nil
	}

	remaining := len(blocks) - in.StartIndex
	out := AppendContentResult{
		ParentID:  parentID,
		NextIndex: in.StartIndex,
		LogIDs:    make([]string, 0, (remaining+maxBlocksPerAppend-1)/maxBlocksPerAppend),
	}
	after := strings.TrimSpace(in.After)
	var lastResp *composio.Response
	for start := in.StartIndex; start < len(blocks); start += maxBlocksPerAppend {
		end := start + maxBlocksPerAppend
		if end > len(blocks) {
			end = len(blocks)
		}
		params := AppendTextBlocksParams{
			BlockID:  parentID,
			Children: blocks[start:end],
			After:    after,
		}
		toolRes, resp, err := c.AppendTextBlocks(ctx, params)
		lastResp = resp
		if toolRes.LogID != "" {
			out.LogIDs = append(out.LogIDs, toolRes.LogID)
		}
		out.Raw = toolRes.Data
		if err != nil {
			out.NextIndex = in.StartIndex + out.Chunks
			return out, lastResp, err
		}
		out.Chunks += end - start
		out.NextIndex = in.StartIndex + out.Chunks

		lastID := extractLastBlockID(toolRes.Data)
		if lastID != "" {
			out.LastBlockID = lastID
		}
		if after != "" && end < len(blocks) {
			if lastID == "" {
				return out, lastResp, ErrAppendCursorMissing
			}
			after = lastID
		}
	}
	return out, lastResp, nil
}

// DatabaseFilter represents a single Notion database property filter condition.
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

// QueryDatabaseSimpleInput configures [Client.QueryDatabaseSimple].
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

// DatabaseItem holds recognized fields and the original JSON of a single row
// returned by [Client.QueryDatabaseSimple].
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

// QueryDatabaseSimpleResult holds the rows, pagination state, and raw response
// from [Client.QueryDatabaseSimple].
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

// QueryDatabaseSimple queries a Notion database with an optional simple
// property filter and sort order, avoiding manual JSON assembly.
//
// If the response does not contain a recognized results list or any list item
// cannot be decoded as a JSON object, QueryDatabaseSimple returns
// [ErrUnrecognizedResponse] with LogID and Raw preserved.
func (c *Client) QueryDatabaseSimple(ctx context.Context, in QueryDatabaseSimpleInput) (QueryDatabaseSimpleResult, *composio.Response, error) {
	dbID := strings.TrimSpace(in.DatabaseID)
	if dbID == "" {
		return QueryDatabaseSimpleResult{}, nil, errors.New("notion: database_id is required")
	}

	sortProp := strings.TrimSpace(in.SortProperty)
	sortDir := strings.ToLower(strings.TrimSpace(in.SortDirection))
	if sortDir != "" && sortDir != "ascending" && sortDir != "descending" {
		return QueryDatabaseSimpleResult{}, nil, errors.New("notion: sort_direction must be ascending or descending")
	}
	if sortProp != "" && sortDir == "" {
		sortDir = "ascending"
	}

	var (
		toolRes ToolResult
		resp    *composio.Response
		err     error
	)

	if in.Filter != nil {
		prop := strings.TrimSpace(in.Filter.Property)
		propType := strings.TrimSpace(in.Filter.PropertyType)
		op := strings.TrimSpace(in.Filter.Operator)
		if prop == "" || propType == "" || op == "" {
			return QueryDatabaseSimpleResult{}, nil, errors.New("notion: filter requires property, property_type, and operator")
		}
		filterRaw, marshalErr := json.Marshal(map[string]any{
			"property": prop,
			propType: map[string]any{
				op: in.Filter.Value,
			},
		})
		if marshalErr != nil {
			return QueryDatabaseSimpleResult{}, nil, errors.New("notion: filter value cannot be encoded as JSON")
		}
		var sorts []json.RawMessage
		if sortProp != "" {
			sorts = []json.RawMessage{buildFilterSort(sortProp, sortDir)}
		}
		toolRes, resp, err = c.QueryDatabaseWithFilter(ctx, QueryDatabaseWithFilterParams{
			DatabaseID:  dbID,
			Filter:      filterRaw,
			Sorts:       sorts,
			PageSize:    in.PageSize,
			StartCursor: strings.TrimSpace(in.StartCursor),
		})
	} else {
		var sorts []json.RawMessage
		if sortProp != "" {
			sorts = []json.RawMessage{buildQuerySort(sortProp, sortDir == "ascending")}
		}
		toolRes, resp, err = c.QueryDatabase(ctx, QueryDatabaseParams{
			DatabaseID:  dbID,
			Sorts:       sorts,
			PageSize:    in.PageSize,
			StartCursor: strings.TrimSpace(in.StartCursor),
		})
	}

	if err != nil {
		return QueryDatabaseSimpleResult{LogID: toolRes.LogID, Raw: toolRes.Data}, resp, err
	}

	out := QueryDatabaseSimpleResult{
		LogID: toolRes.LogID,
		Raw:   toolRes.Data,
	}
	obj := extractResponseObject(toolRes.Data)
	rawItems, ok := extractResultsArray(obj)
	if !ok {
		return out, resp, ErrUnrecognizedResponse
	}

	items := make([]DatabaseItem, 0, len(rawItems))
	for i, rawItem := range rawItems {
		itemObj := decodeObject(rawItem)
		if itemObj == nil {
			return out, resp, fmt.Errorf("%w: result item %d is not a JSON object", ErrUnrecognizedResponse, i)
		}
		items = append(items, DatabaseItem{
			ID:    firstStringField(itemObj, "id", "page_id", "row_id"),
			URL:   firstStringField(itemObj, "url"),
			Title: extractObjectTitle(itemObj),
			Raw:   rawItem,
		})
	}

	out.Items = items
	out.NextCursor = firstStringField(obj, "next_cursor", "nextCursor")
	out.HasMore = firstBoolField(obj, "has_more", "hasMore")
	return out, resp, nil
}

// PropertyValue describes a single database property value for
// [Client.CreateDatabaseItem].
//
// Known types follow the NOTION_INSERT_ROW_DATABASE documentation (title,
// rich_text, number, select, multi_select, date, people, relation, checkbox,
// url, files, email, phone_number). Unknown types are forwarded verbatim
// without inventing formats.
type PropertyValue struct {
	// Name is the exact case-sensitive Notion database property name.
	Name string
	// Type is the Notion property type.
	Type string
	// Value is the string-formatted value expected by Notion, preserved
	// verbatim without trimming.
	Value string
}

// CreateDatabaseItemInput configures [Client.CreateDatabaseItem].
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

// CreateDatabaseItemResult holds the recognized fields and raw response from
// [Client.CreateDatabaseItem].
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

// CreateDatabaseItem inserts a new row (page) into a Notion database via
// [Client.InsertRow], rejecting title/rich_text properties above
// [MaxBlockTextUnits] UTF-16 code units and automatically splitting optional
// Content without losing characters.
//
// This write operation is never retried automatically.
func (c *Client) CreateDatabaseItem(ctx context.Context, in CreateDatabaseItemInput) (CreateDatabaseItemResult, *composio.Response, error) {
	dbID := strings.TrimSpace(in.DatabaseID)
	if dbID == "" {
		return CreateDatabaseItemResult{}, nil, errors.New("notion: database_id is required")
	}

	var props []json.RawMessage
	if len(in.Properties) > 0 {
		props = make([]json.RawMessage, 0, len(in.Properties))
		for _, p := range in.Properties {
			name := strings.TrimSpace(p.Name)
			typ := strings.TrimSpace(p.Type)
			if name == "" || typ == "" {
				return CreateDatabaseItemResult{}, nil, errors.New("notion: each property requires name and type")
			}
			if (typ == "title" || typ == "rich_text") && utf16Len(p.Value) > MaxBlockTextUnits {
				return CreateDatabaseItemResult{}, nil, ErrTextTooLong
			}
			props = append(props, mustMarshalJSON(struct {
				Name  string `json:"name"`
				Type  string `json:"type"`
				Value string `json:"value"`
			}{
				Name:  name,
				Type:  typ,
				Value: p.Value,
			}))
		}
	}

	var childBlocks []json.RawMessage
	if in.Content != "" {
		chunks := splitTextUTF16(in.Content, MaxBlockTextUnits)
		childBlocks = make([]json.RawMessage, 0, len(chunks))
		for _, chunk := range chunks {
			childBlocks = append(childBlocks, mustMarshalJSON(struct {
				BlockProperty string `json:"block_property"`
				Content       string `json:"content"`
			}{
				BlockProperty: "paragraph",
				Content:       chunk,
			}))
		}
	}

	toolRes, resp, err := c.InsertRow(ctx, InsertRowParams{
		DatabaseID:  dbID,
		Properties:  props,
		ChildBlocks: childBlocks,
		Icon:        strings.TrimSpace(in.Icon),
		Cover:       strings.TrimSpace(in.Cover),
	})
	if err != nil {
		return CreateDatabaseItemResult{LogID: toolRes.LogID, Raw: toolRes.Data}, resp, err
	}

	obj := extractResponseObject(toolRes.Data)
	out := CreateDatabaseItemResult{
		ItemID: firstStringField(obj, "id", "page_id", "row_id", "pageId"),
		URL:    firstStringField(obj, "url", "page_url"),
		LogID:  toolRes.LogID,
		Raw:    toolRes.Data,
	}
	if out.ItemID == "" {
		return out, resp, ErrItemCreateUncertain
	}
	return out, resp, nil
}

// SearchInput configures [Client.Search].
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

// SearchItem holds recognized fields and original JSON for one search match.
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

// SearchResult holds the search matches, pagination state, and raw response
// from [Client.Search].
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

// Search searches accessible Notion pages and databases via [Client.SearchPages].
//
// If the response does not contain a recognized results list or any list item
// cannot be decoded as a JSON object, Search returns [ErrUnrecognizedResponse]
// with LogID and Raw preserved.
func (c *Client) Search(ctx context.Context, in SearchInput) (SearchResult, *composio.Response, error) {
	objType := strings.ToLower(strings.TrimSpace(in.ObjectType))
	if objType != "" && objType != "page" && objType != "database" {
		return SearchResult{}, nil, errors.New("notion: object_type must be page or database")
	}
	sortDir := strings.ToLower(strings.TrimSpace(in.SortDirection))
	if sortDir != "" && sortDir != "ascending" && sortDir != "descending" {
		return SearchResult{}, nil, errors.New("notion: sort_direction must be ascending or descending")
	}

	params := SearchPagesParams{
		Query:            in.Query,
		PageSize:         in.PageSize,
		StartCursor:      strings.TrimSpace(in.StartCursor),
		FilterProperties: in.FilterProperties,
	}
	if objType != "" {
		params.FilterProperty = "object"
		params.FilterValue = objType
	}
	if sortDir != "" {
		params.Timestamp = "last_edited_time"
		params.Direction = sortDir
	}

	toolRes, resp, err := c.SearchPages(ctx, params)
	if err != nil {
		return SearchResult{LogID: toolRes.LogID, Raw: toolRes.Data}, resp, err
	}

	out := SearchResult{
		LogID: toolRes.LogID,
		Raw:   toolRes.Data,
	}
	obj := extractResponseObject(toolRes.Data)
	rawItems, ok := extractResultsArray(obj)
	if !ok {
		return out, resp, ErrUnrecognizedResponse
	}

	items := make([]SearchItem, 0, len(rawItems))
	for i, rawItem := range rawItems {
		itemObj := decodeObject(rawItem)
		if itemObj == nil {
			return out, resp, fmt.Errorf("%w: result item %d is not a JSON object", ErrUnrecognizedResponse, i)
		}
		items = append(items, SearchItem{
			ID:     firstStringField(itemObj, "id", "page_id", "database_id"),
			Object: firstStringField(itemObj, "object"),
			Title:  extractObjectTitle(itemObj),
			URL:    firstStringField(itemObj, "url"),
			Raw:    rawItem,
		})
	}

	out.Items = items
	out.NextCursor = firstStringField(obj, "next_cursor", "nextCursor")
	out.HasMore = firstBoolField(obj, "has_more", "hasMore")
	return out, resp, nil
}

// utf16Len returns the number of UTF-16 code units required to represent s.
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// splitTextUTF16 divides s into consecutive slices of at most maxUnits UTF-16
// code units without dropping, altering, or splitting any Unicode scalar value.
func splitTextUTF16(s string, maxUnits int) []string {
	var chunks []string
	start := 0
	units := 0
	for i, r := range s {
		rLen := utf16.RuneLen(r)
		if units > 0 && units+rLen > maxUnits {
			chunks = append(chunks, s[start:i])
			start = i
			units = 0
		}
		units += rLen
	}
	if start < len(s) {
		chunks = append(chunks, s[start:])
	}
	return chunks
}

// extractLastBlockID extracts the ID of the last appended block from an
// AppendTextBlocks response payload, checking "results", "blocks", and
// "children" arrays.
func extractLastBlockID(raw json.RawMessage) string {
	obj := extractResponseObject(raw)
	if obj == nil {
		return ""
	}
	for _, key := range []string{"results", "blocks", "children"} {
		listRaw, ok := obj[key]
		if !ok {
			continue
		}
		var list []json.RawMessage
		if err := json.Unmarshal(listRaw, &list); err != nil || len(list) == 0 {
			continue
		}
		lastObj := decodeObject(list[len(list)-1])
		if id := firstStringField(lastObj, "id", "block_id"); id != "" {
			return id
		}
	}
	return ""
}

// buildParagraphBlock creates a standard Notion paragraph block JSON payload.
func buildParagraphBlock(content string) json.RawMessage {
	type textObj struct {
		Content string `json:"content"`
	}
	type richTextObj struct {
		Type string  `json:"type"`
		Text textObj `json:"text"`
	}
	type paragraphObj struct {
		RichText []richTextObj `json:"rich_text"`
	}
	return mustMarshalJSON(struct {
		Object    string       `json:"object"`
		Type      string       `json:"type"`
		Paragraph paragraphObj `json:"paragraph"`
	}{
		Object: "block",
		Type:   "paragraph",
		Paragraph: paragraphObj{
			RichText: []richTextObj{
				{
					Type: "text",
					Text: textObj{Content: content},
				},
			},
		},
	})
}

// buildFilterSort creates a Notion PropertySort or TimestampSort JSON object.
func buildFilterSort(prop, direction string) json.RawMessage {
	low := strings.ToLower(prop)
	if low == "created_time" || low == "last_edited_time" {
		return mustMarshalJSON(struct {
			Timestamp string `json:"timestamp"`
			Direction string `json:"direction"`
		}{
			Timestamp: low,
			Direction: direction,
		})
	}
	return mustMarshalJSON(struct {
		Property  string `json:"property"`
		Direction string `json:"direction"`
	}{
		Property:  prop,
		Direction: direction,
	})
}

// buildQuerySort creates a sort rule for NOTION_QUERY_DATABASE.
func buildQuerySort(prop string, ascending bool) json.RawMessage {
	return mustMarshalJSON(struct {
		PropertyName string `json:"property_name"`
		Ascending    bool   `json:"ascending"`
	}{
		PropertyName: prop,
		Ascending:    ascending,
	})
}

// mustMarshalJSON marshals a known-serializable internal struct.
func mustMarshalJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return json.RawMessage(b)
}

// extractResponseObject unwraps Composio tool result data and prefers nested
// "response_data" or "data" objects when present.
func extractResponseObject(raw json.RawMessage) map[string]json.RawMessage {
	top := decodeObject(unwrapToolData(raw))
	if top == nil {
		return nil
	}
	for _, key := range []string{"response_data", "data"} {
		if nested := decodeObject(top[key]); nested != nil {
			return nested
		}
	}
	return top
}

// decodeObject parses a JSON object into a map of raw fields.
func decodeObject(raw json.RawMessage) map[string]json.RawMessage {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return nil
	}
	return obj
}

// firstStringField returns the first non-empty string value among keys.
func firstStringField(obj map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var s string
		if err := json.Unmarshal(raw, &s); err == nil && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

// firstBoolField returns the first boolean value among keys.
func firstBoolField(obj map[string]json.RawMessage, keys ...string) bool {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var v bool
		if err := json.Unmarshal(raw, &v); err == nil {
			return v
		}
	}
	return false
}

// extractResultsArray returns the list of raw JSON items from "results" and
// reports whether the response contained a recognized JSON array at that key.
func extractResultsArray(obj map[string]json.RawMessage) ([]json.RawMessage, bool) {
	if obj == nil {
		return nil, false
	}
	raw, ok := obj["results"]
	if !ok {
		return nil, false
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, false
	}
	var list []json.RawMessage
	if err := json.Unmarshal(trimmed, &list); err != nil {
		return nil, false
	}
	return list, true
}

// extractObjectTitle attempts to extract a plain-text title from a Notion
// page or database object (direct string, rich-text title array, or title
// property inside properties).
func extractObjectTitle(obj map[string]json.RawMessage) string {
	if obj == nil {
		return ""
	}
	if s := firstStringField(obj, "title", "name"); s != "" {
		return s
	}
	if rawTitle, ok := obj["title"]; ok {
		if joined := joinRichTextPlain(rawTitle); joined != "" {
			return joined
		}
	}
	props := decodeObject(obj["properties"])
	for _, rawProp := range props {
		propObj := decodeObject(rawProp)
		if firstStringField(propObj, "type") == "title" {
			if joined := joinRichTextPlain(propObj["title"]); joined != "" {
				return joined
			}
		}
	}
	return ""
}

// joinRichTextPlain concatenates plain_text entries from a Notion rich-text
// array.
func joinRichTextPlain(raw json.RawMessage) string {
	var parts []struct {
		PlainText string `json:"plain_text"`
	}
	if err := json.Unmarshal(raw, &parts); err != nil {
		return ""
	}
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p.PlainText)
	}
	return strings.TrimSpace(b.String())
}
