package docsmcp

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf16"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// rangeContextUTF16Units is the number of UTF-16 code units shown before and
// after a deleted range or insertion point so a human reviewer can orient
// themselves without printing the entire document.
const rangeContextUTF16Units int64 = 40

// previewSegmentContent holds the raw Google Docs StructuralElement list for
// one segment (header, footer, or footnote) and its human-readable kind.
type previewSegmentContent struct {
	// Kind is "header", "footer", or "footnote".
	Kind string
	// RawContent holds the StructuralElement JSON objects from "content".
	RawContent []json.RawMessage
}

// indexedTextSpan represents one UTF-16 indexed textRun from the Google Docs API.
type indexedTextSpan struct {
	// start is the inclusive UTF-16 startIndex reported by Google Docs.
	start int64
	// end is the exclusive UTF-16 endIndex reported by Google Docs.
	end int64
	// units holds the UTF-16 code units of textRun.content.
	units []uint16
}

// indexedNonTextItem represents a non-text element (table, image, break, chip)
// spanning [start, end) in UTF-16 indices.
type indexedNonTextItem struct {
	// start is the inclusive UTF-16 startIndex.
	start int64
	// end is the exclusive UTF-16 endIndex.
	end int64
	// kind is the normalized element type label (for example, "table", "image").
	kind string
}

// indexedContent holds all parsed UTF-16 text spans, non-text items, and index
// bounds for a document body, tab body, or header/footer/footnote segment.
type indexedContent struct {
	// spans holds all UTF-16 indexed text runs in document order.
	spans []indexedTextSpan
	// nonText holds all non-text structural or inline items.
	nonText []indexedNonTextItem
	// minIndex is the lowest readable UTF-16 index in this container.
	minIndex int64
	// maxIndex is the highest exclusive UTF-16 endIndex in this container.
	maxIndex int64
	// hasIndexed reports whether at least one indexed element was parsed.
	hasIndexed bool
}

// rangePreviewResult holds the exact UTF-16 range slice, surrounding context,
// and non-text item summary for a delete_content_range confirmation preview.
type rangePreviewResult struct {
	// TargetKind identifies where the range lives ("document body", "tab body", "header", "footer", "footnote").
	TargetKind string
	// BeforeContext is the sanitized text immediately before start_index.
	BeforeContext string
	// SelectedText is the sanitized text strictly between start_index and end_index.
	SelectedText string
	// AfterContext is the sanitized text immediately after end_index.
	AfterContext string
	// NonTextCounts maps non-text item kinds overlapping [start_index, end_index) to their count.
	NonTextCounts map[string]int
	// MinIndex is the lowest readable UTF-16 index of the target container.
	MinIndex int64
	// MaxIndex is the highest exclusive UTF-16 index of the target container.
	MaxIndex int64
}

// insertionPreviewResult holds the surrounding UTF-16 context around an
// insertion point for an insert_text confirmation preview.
type insertionPreviewResult struct {
	// TargetKind identifies where text will be inserted.
	TargetKind string
	// BeforeContext is the sanitized text immediately before insertion_index.
	BeforeContext string
	// AfterContext is the sanitized text immediately after insertion_index.
	AfterContext string
	// MinIndex is the lowest readable UTF-16 index of the target container.
	MinIndex int64
	// MaxIndex is the highest exclusive UTF-16 index of the target container.
	MaxIndex int64
}

// extractRawContentArray returns the raw StructuralElement JSON objects from
// the "content" array of a Google Docs body or segment JSON object.
func extractRawContentArray(raw json.RawMessage) []json.RawMessage {
	obj := decodeJSONObject(raw)
	if obj == nil {
		return nil
	}
	items, ok := firstJSONArray([]map[string]json.RawMessage{obj}, "content")
	if !ok {
		return nil
	}
	return items
}

// extractSegmentContents parses Google Docs headers, footers, and footnotes
// maps from objs into a unified map keyed by segment ID.
func extractSegmentContents(objs []map[string]json.RawMessage) map[string]previewSegmentContent {
	out := make(map[string]previewSegmentContent)
	fields := []struct {
		key  string
		kind string
	}{
		{"headers", "header"},
		{"footers", "footer"},
		{"footnotes", "footnote"},
	}
	for _, f := range fields {
		for _, obj := range objs {
			rawMap, ok := obj[f.key]
			if !ok {
				continue
			}
			segMap := decodeJSONObject(rawMap)
			if segMap == nil {
				continue
			}
			for segID, segRaw := range segMap {
				out[segID] = previewSegmentContent{
					Kind:       f.kind,
					RawContent: extractRawContentArray(segRaw),
				}
			}
			break
		}
	}
	return out
}

// resolveTargetContent selects the StructuralElement slice for the requested
// (tabID, segmentID) target, returning not_found when a tab or segment does
// not exist.
func resolveTargetContent(docCtx previewDocContext, tabID, segmentID string) (string, []json.RawMessage, error) {
	if tabID != "" {
		tb, found := findPreviewTab(docCtx.Tabs, tabID)
		if !found {
			return "", nil, sdkmcp.NewToolError(
				"not_found",
				fmt.Sprintf("Tab %q was not found in document %q.", tabID, docCtx.DocumentID),
				"Inspect available tabs with gdocs_get_document.",
			)
		}
		if segmentID == "" {
			return "tab body", tb.BodyContent, nil
		}
		seg, ok := tb.Segments[segmentID]
		if !ok {
			return "", nil, sdkmcp.NewToolError(
				"not_found",
				fmt.Sprintf("Segment %q was not found in tab %q of document %q.", segmentID, tabID, docCtx.DocumentID),
				"Verify segment_id against the tab's headers, footers, or footnotes.",
			)
		}
		return seg.Kind, seg.RawContent, nil
	}
	if segmentID == "" {
		return "document body", docCtx.BodyContent, nil
	}
	seg, ok := docCtx.Segments[segmentID]
	if !ok {
		return "", nil, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Segment %q was not found in document %q.", segmentID, docCtx.DocumentID),
			"Verify segment_id against the document's headers, footers, or footnotes.",
		)
	}
	return seg.Kind, seg.RawContent, nil
}

// recordBounds updates minIndex and maxIndex on ic for a readable element span.
func (ic *indexedContent) recordBounds(start, end int64) {
	if !ic.hasIndexed {
		ic.minIndex = start
		ic.maxIndex = end
		ic.hasIndexed = true
		return
	}
	if start < ic.minIndex {
		ic.minIndex = start
	}
	if end > ic.maxIndex {
		ic.maxIndex = end
	}
}

// parseStructuralElements recursively extracts UTF-16 indexed text runs and
// non-text items from Google Docs StructuralElement JSON objects.
func parseStructuralElements(content []json.RawMessage, ic *indexedContent) error {
	for _, rawElem := range content {
		elem := decodeJSONObject(rawElem)
		if elem == nil {
			continue
		}
		objs := []map[string]json.RawMessage{elem}
		sStart := firstJSONInt64Ptr(objs, "startIndex")
		sEnd := firstJSONInt64Ptr(objs, "endIndex")

		if _, hasSB := elem["sectionBreak"]; hasSB {
			if sStart != nil && sEnd != nil && *sEnd > *sStart && *sStart > 0 {
				ic.recordBounds(*sStart, *sEnd)
				ic.nonText = append(ic.nonText, indexedNonTextItem{start: *sStart, end: *sEnd, kind: "section_break"})
			}
			continue
		}
		if paraRaw, hasPara := elem["paragraph"]; hasPara {
			if sStart != nil && sEnd != nil && *sEnd > *sStart {
				ic.recordBounds(*sStart, *sEnd)
			}
			if err := parseParagraphElements(paraRaw, ic); err != nil {
				return err
			}
			continue
		}
		if tableRaw, hasTable := elem["table"]; hasTable {
			if sStart != nil && sEnd != nil && *sEnd > *sStart {
				ic.recordBounds(*sStart, *sEnd)
				ic.nonText = append(ic.nonText, indexedNonTextItem{start: *sStart, end: *sEnd, kind: "table"})
			}
			if err := parseTableContent(tableRaw, ic); err != nil {
				return err
			}
			continue
		}
		if tocRaw, hasTOC := elem["tableOfContents"]; hasTOC {
			if sStart != nil && sEnd != nil && *sEnd > *sStart {
				ic.recordBounds(*sStart, *sEnd)
				ic.nonText = append(ic.nonText, indexedNonTextItem{start: *sStart, end: *sEnd, kind: "table_of_contents"})
			}
			if err := parseStructuralElements(extractRawContentArray(tocRaw), ic); err != nil {
				return err
			}
			continue
		}
		if sStart != nil && sEnd != nil && *sEnd > *sStart {
			ic.recordBounds(*sStart, *sEnd)
			ic.nonText = append(ic.nonText, indexedNonTextItem{start: *sStart, end: *sEnd, kind: "non_text_item"})
		}
	}
	return nil
}

// parseTableContent recursively parses every cell's StructuralElements inside
// a Google Docs table.
func parseTableContent(tableRaw json.RawMessage, ic *indexedContent) error {
	tObj := decodeJSONObject(tableRaw)
	if tObj == nil {
		return nil
	}
	rows, ok := firstJSONArray([]map[string]json.RawMessage{tObj}, "tableRows")
	if !ok {
		return nil
	}
	for _, rawRow := range rows {
		rowObj := decodeJSONObject(rawRow)
		if rowObj == nil {
			continue
		}
		cells, ok := firstJSONArray([]map[string]json.RawMessage{rowObj}, "tableCells")
		if !ok {
			continue
		}
		for _, rawCell := range cells {
			if err := parseStructuralElements(extractRawContentArray(rawCell), ic); err != nil {
				return err
			}
		}
	}
	return nil
}

// classifyParagraphNonText returns the human-readable kind for a non-text
// ParagraphElement.
func classifyParagraphNonText(pe map[string]json.RawMessage) string {
	checks := []struct {
		key  string
		kind string
	}{
		{"inlineObjectElement", "image"},
		{"horizontalRule", "horizontal_rule"},
		{"pageBreak", "page_break"},
		{"columnBreak", "column_break"},
		{"footnoteReference", "footnote_reference"},
		{"equation", "equation"},
		{"person", "person_chip"},
		{"richLink", "rich_link"},
		{"dateElement", "date_chip"},
		{"autoText", "auto_text"},
	}
	for _, c := range checks {
		if _, ok := pe[c.key]; ok {
			return c.kind
		}
	}
	return "non_text_item"
}

// parseParagraphElements extracts UTF-16 text spans and inline non-text items
// from a Google Docs paragraph object.
func parseParagraphElements(paraRaw json.RawMessage, ic *indexedContent) error {
	pObj := decodeJSONObject(paraRaw)
	if pObj == nil {
		return nil
	}
	elems, ok := firstJSONArray([]map[string]json.RawMessage{pObj}, "elements")
	if !ok {
		return nil
	}
	for _, rawPE := range elems {
		pe := decodeJSONObject(rawPE)
		if pe == nil {
			continue
		}
		peObjs := []map[string]json.RawMessage{pe}
		pStart := firstJSONInt64Ptr(peObjs, "startIndex")
		pEnd := firstJSONInt64Ptr(peObjs, "endIndex")
		if pStart == nil || pEnd == nil || *pEnd <= *pStart {
			continue
		}
		ic.recordBounds(*pStart, *pEnd)
		if trRaw, hasTR := pe["textRun"]; hasTR {
			trObj := decodeJSONObject(trRaw)
			if trObj == nil {
				continue
			}
			content, ok := firstJSONRawString([]map[string]json.RawMessage{trObj}, "content")
			if !ok {
				continue
			}
			units := utf16.Encode([]rune(content))
			if int64(len(units)) != *pEnd-*pStart {
				return sdkmcp.NewToolError(
					"upstream_error",
					fmt.Sprintf("Unreadable Google Docs UTF-16 index span [%d, %d): text length is %d UTF-16 code units.", *pStart, *pEnd, len(units)),
					"Inspect the document with gdocs_get_document before retrying.",
				)
			}
			ic.spans = append(ic.spans, indexedTextSpan{
				start: *pStart,
				end:   *pEnd,
				units: units,
			})
			continue
		}
		ic.nonText = append(ic.nonText, indexedNonTextItem{
			start: *pStart,
			end:   *pEnd,
			kind:  classifyParagraphNonText(pe),
		})
	}
	return nil
}

// sliceUTF16Range extracts the UTF-8 text corresponding to UTF-16 indices
// [qStart, qEnd) from ic.spans, and reports whether any span overlapped.
func (ic indexedContent) sliceUTF16Range(qStart, qEnd int64) (string, bool) {
	if qEnd <= qStart {
		return "", false
	}
	var out []uint16
	matched := false
	for _, sp := range ic.spans {
		if sp.end <= qStart || sp.start >= qEnd {
			continue
		}
		matched = true
		lo := max(qStart, sp.start) - sp.start
		hi := min(qEnd, sp.end) - sp.start
		out = append(out, sp.units[lo:hi]...)
	}
	return string(utf16.Decode(out)), matched
}

// parseIndexedContent parses content into indexedContent and refuses when no
// readable UTF-16 indexed elements are available.
func parseIndexedContent(content []json.RawMessage, targetKind string) (indexedContent, error) {
	var ic indexedContent
	if err := parseStructuralElements(content, &ic); err != nil {
		return indexedContent{}, err
	}
	if !ic.hasIndexed || ic.maxIndex <= ic.minIndex {
		return indexedContent{}, sdkmcp.NewToolError(
			"upstream_error",
			fmt.Sprintf("Cannot preview %s: no readable UTF-16 indexed content was returned by Google Docs.", targetKind),
			"Inspect the document structure with gdocs_get_document before editing.",
		)
	}
	return ic, nil
}

// sanitizeRangeText strips invisible Unicode runes and masks secrets while
// preserving exact boundary spaces and newlines so reviewers see the exact
// characters being deleted or surrounding an insertion point.
func sanitizeRangeText(raw string) string {
	clean, _ := stripInvisibleRunes(raw)
	return maskSecrets(clean)
}

// extractRangePreview resolves the exact UTF-16 range [startIdx, endIdx) for
// delete_content_range, returning surrounding context and any overlapping
// non-text items.
func extractRangePreview(docCtx previewDocContext, tabID, segmentID string, startIdx, endIdx int64) (rangePreviewResult, error) {
	targetKind, content, err := resolveTargetContent(docCtx, tabID, segmentID)
	if err != nil {
		return rangePreviewResult{}, err
	}
	ic, err := parseIndexedContent(content, targetKind)
	if err != nil {
		return rangePreviewResult{}, err
	}
	if startIdx < ic.minIndex || endIdx > ic.maxIndex {
		return rangePreviewResult{}, sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Range [%d, %d) is outside the valid UTF-16 bounds [%d, %d] of %s.", startIdx, endIdx, ic.minIndex, ic.maxIndex, targetKind),
			"Inspect the document bounds with gdocs_get_document or gdocs_get_end_index.",
		)
	}

	selectedRaw, hasText := ic.sliceUTF16Range(startIdx, endIdx)
	nonTextCounts := make(map[string]int)
	for _, item := range ic.nonText {
		if item.start < endIdx && item.end > startIdx {
			nonTextCounts[item.kind]++
		}
	}
	if !hasText && len(nonTextCounts) == 0 {
		return rangePreviewResult{}, sdkmcp.NewToolError(
			"upstream_error",
			fmt.Sprintf("Cannot read content in range [%d, %d) of %s.", startIdx, endIdx, targetKind),
			"Inspect the document with gdocs_get_document before deleting.",
		)
	}

	beforeStart := max(ic.minIndex, startIdx-rangeContextUTF16Units)
	afterEnd := min(ic.maxIndex, endIdx+rangeContextUTF16Units)
	beforeRaw, _ := ic.sliceUTF16Range(beforeStart, startIdx)
	afterRaw, _ := ic.sliceUTF16Range(endIdx, afterEnd)

	beforeClean := sanitizeRangeText(beforeRaw)
	selectedClean := sanitizeRangeText(selectedRaw)
	afterClean := sanitizeRangeText(afterRaw)

	return rangePreviewResult{
		TargetKind:    targetKind,
		BeforeContext: beforeClean,
		SelectedText:  selectedClean,
		AfterContext:  afterClean,
		NonTextCounts: nonTextCounts,
		MinIndex:      ic.minIndex,
		MaxIndex:      ic.maxIndex,
	}, nil
}

// extractInsertionPreview resolves the UTF-16 insertion point idx for
// insert_text, returning surrounding context and refusing invalid bounds or
// missing tabs/segments.
func extractInsertionPreview(docCtx previewDocContext, tabID, segmentID string, idx int64) (insertionPreviewResult, error) {
	targetKind, content, err := resolveTargetContent(docCtx, tabID, segmentID)
	if err != nil {
		return insertionPreviewResult{}, err
	}
	ic, err := parseIndexedContent(content, targetKind)
	if err != nil {
		return insertionPreviewResult{}, err
	}
	if idx < ic.minIndex || idx > ic.maxIndex {
		return insertionPreviewResult{}, sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Insertion index %d is outside the valid UTF-16 bounds [%d, %d] of %s.", idx, ic.minIndex, ic.maxIndex, targetKind),
			"Inspect the document bounds with gdocs_get_document or gdocs_get_end_index.",
		)
	}

	beforeStart := max(ic.minIndex, idx-rangeContextUTF16Units)
	afterEnd := min(ic.maxIndex, idx+rangeContextUTF16Units)
	beforeRaw, _ := ic.sliceUTF16Range(beforeStart, idx)
	afterRaw, _ := ic.sliceUTF16Range(idx, afterEnd)

	beforeClean := sanitizeRangeText(beforeRaw)
	afterClean := sanitizeRangeText(afterRaw)

	return insertionPreviewResult{
		TargetKind:    targetKind,
		BeforeContext: beforeClean,
		AfterContext:  afterClean,
		MinIndex:      ic.minIndex,
		MaxIndex:      ic.maxIndex,
	}, nil
}

// formatNonTextSummary formats a deterministic, human-readable list of
// non-text item types and counts overlapping a deleted range.
func formatNonTextSummary(counts map[string]int) string {
	if len(counts) == 0 {
		return "(none)"
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%d %s", counts[k], k))
	}
	return strings.Join(parts, ", ")
}

// formatContextSnippet formats a surrounding context string on a single line
// for confirmation previews, using fallback when empty.
func formatContextSnippet(text, fallback string) string {
	if text == "" {
		return fallback
	}
	return sdkmcp.QuotePreviewLabel(text)
}

// overwriteLossSummary describes non-text elements and formatting that would
// be lost when replacing a document or tab body with Markdown.
type overwriteLossSummary struct {
	// Inspected reports whether structured body content was available to inspect.
	Inspected bool
	// NonTextCounts maps non-text element kinds (table, image, etc.) to counts.
	NonTextCounts map[string]int
	// HasFormatting reports whether styled textRuns, paragraphStyles, or lists were detected.
	HasFormatting bool
	// Description is a human-readable summary of all detected and unknown losses.
	Description string
}

// hasCustomFormatting checks whether any StructuralElement in content carries
// non-empty textStyle, paragraphStyle, or bullet formatting.
func hasCustomFormatting(content []json.RawMessage) bool {
	for _, rawElem := range content {
		elem := decodeJSONObject(rawElem)
		if elem == nil {
			continue
		}
		if paraRaw, ok := elem["paragraph"]; ok {
			pObj := decodeJSONObject(paraRaw)
			if pObj == nil {
				continue
			}
			if _, hasBullet := pObj["bullet"]; hasBullet {
				return true
			}
			if psRaw, ok := pObj["paragraphStyle"]; ok {
				if ps := decodeJSONObject(psRaw); len(ps) > 0 {
					return true
				}
			}
			if elems, ok := firstJSONArray([]map[string]json.RawMessage{pObj}, "elements"); ok {
				for _, rawPE := range elems {
					pe := decodeJSONObject(rawPE)
					if pe == nil {
						continue
					}
					if trRaw, ok := pe["textRun"]; ok {
						if tr := decodeJSONObject(trRaw); tr != nil {
							if tsRaw, ok := tr["textStyle"]; ok {
								if ts := decodeJSONObject(tsRaw); len(ts) > 0 {
									return true
								}
							}
						}
					}
				}
			}
		}
	}
	return false
}

// analyzeOverwriteLosses inspects the target body's StructuralElements to warn
// the reviewer about images, tables, other non-text items, formatting, and
// anchored comments that may be lost on update_document_markdown.
func analyzeOverwriteLosses(docCtx previewDocContext, tabID string) overwriteLossSummary {
	content := docCtx.BodyContent
	if tabID != "" {
		if tb, ok := findPreviewTab(docCtx.Tabs, tabID); ok {
			content = tb.BodyContent
		}
	}
	const commentsNote = "anchored comments: unknown (not returned by Google Docs documents.get; comments anchored to replaced text may be lost or orphaned)"
	if len(content) == 0 {
		return overwriteLossSummary{
			Inspected:     false,
			NonTextCounts: map[string]int{},
			Description:   "Structure could not be inspected (no structural content returned by API; images, tables, and formatting could not be determined); " + commentsNote,
		}
	}
	var ic indexedContent
	_ = parseStructuralElements(content, &ic)
	counts := make(map[string]int)
	for _, item := range ic.nonText {
		counts[item.kind]++
	}
	formatted := hasCustomFormatting(content)
	parts := make([]string, 0, 3)
	if len(counts) > 0 {
		parts = append(parts, "non-text items that will be lost: "+formatNonTextSummary(counts))
	} else {
		parts = append(parts, "no tables or images detected in body")
	}
	if formatted {
		parts = append(parts, "custom text/paragraph formatting or lists will be replaced")
	} else {
		parts = append(parts, "no custom text/paragraph formatting detected")
	}
	parts = append(parts, commentsNote)
	return overwriteLossSummary{
		Inspected:     true,
		NonTextCounts: counts,
		HasFormatting: formatted,
		Description:   strings.Join(parts, "; "),
	}
}

// maxReplacePreviewExamples caps how many match context snippets are shown in
// replace_all_text confirmation previews.
const maxReplacePreviewExamples = 5

// replaceMatchPreview holds the total match count and context examples for
// replace_all_text.
type replaceMatchPreview struct {
	// Count is the total number of occurrences matched across the target scope.
	Count int
	// Examples holds up to maxReplacePreviewExamples formatted snippets showing each match in context.
	Examples []string
}

// analyzeReplaceMatches counts occurrences of findText across the target scope
// (all document text/segments or selected tab_ids), collects context examples,
// and refuses invalid regexes or zero-match replacements.
func analyzeReplaceMatches(docCtx previewDocContext, findText string, matchCase, byRegex bool, tabIDs []string) (replaceMatchPreview, error) {
	pattern := findText
	if !byRegex {
		pattern = regexp.QuoteMeta(findText)
	}
	if !matchCase {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return replaceMatchPreview{}, sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Invalid regular expression in \"find_text\": %v", err),
			"Provide a valid regular expression or set search_by_regex=false.",
		)
	}

	type scopedText struct {
		source string
		text   string
	}
	appendSegmentMap := func(scopes *[]scopedText, prefix, kind string, m map[string]string) {
		if len(m) == 0 {
			return
		}
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if m[k] != "" {
				*scopes = append(*scopes, scopedText{source: prefix + kind + " " + k, text: m[k]})
			}
		}
	}
	appendTabScopes := func(scopes *[]scopedText, tb previewTabInfo) {
		label := fmt.Sprintf("tab %s", tb.TabID)
		if tb.Title != "" {
			label = fmt.Sprintf("tab %q (%s)", tb.Title, tb.TabID)
		}
		if tb.BodyText != "" {
			*scopes = append(*scopes, scopedText{source: label + " / body", text: tb.BodyText})
		}
		appendSegmentMap(scopes, label+" / ", "header", tb.Headers)
		appendSegmentMap(scopes, label+" / ", "footer", tb.Footers)
		appendSegmentMap(scopes, label+" / ", "footnote", tb.Footnotes)
	}

	var scopes []scopedText
	if len(tabIDs) > 0 {
		for _, tid := range tabIDs {
			tb, ok := findPreviewTab(docCtx.Tabs, tid)
			if !ok {
				return replaceMatchPreview{}, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Tab %q was not found in document %q.", tid, docCtx.DocumentID),
					"Inspect available tab IDs with gdocs_get_document (include_tabs_content=true).",
				)
			}
			appendTabScopes(&scopes, tb)
		}
	} else if len(docCtx.Tabs) > 0 {
		for _, tb := range docCtx.Tabs {
			appendTabScopes(&scopes, tb)
		}
	} else {
		if docCtx.BodyText != "" {
			scopes = append(scopes, scopedText{source: "body", text: docCtx.BodyText})
		}
		appendSegmentMap(&scopes, "", "header", docCtx.Headers)
		appendSegmentMap(&scopes, "", "footer", docCtx.Footers)
		appendSegmentMap(&scopes, "", "footnote", docCtx.Footnotes)
	}

	total := 0
	var examples []string
	for _, sc := range scopes {
		locs := re.FindAllStringIndex(sc.text, -1)
		total += len(locs)
		for _, loc := range locs {
			if len(examples) >= maxReplacePreviewExamples {
				break
			}
			before := sc.text[:loc[0]]
			matched := sc.text[loc[0]:loc[1]]
			after := sc.text[loc[1]:]
			beforeRunes := []rune(before)
			if len(beforeRunes) > 20 {
				before = "..." + string(beforeRunes[len(beforeRunes)-20:])
			}
			afterRunes := []rune(after)
			if len(afterRunes) > 20 {
				after = string(afterRunes[:20]) + "..."
			}
			snippet := fmt.Sprintf("[%s] %s[%s]%s", sc.source, before, matched, after)
			examples = append(examples, snippet)
		}
	}

	if total == 0 {
		return replaceMatchPreview{}, sdkmcp.NewToolError(
			"not_found",
			"No occurrences of \"find_text\" were found in the target document scope; nothing would be replaced.",
			"Check the document content with gdocs_read_text or adjust find_text / match_case / tab_ids.",
		)
	}
	return replaceMatchPreview{
		Count:    total,
		Examples: examples,
	}, nil
}
