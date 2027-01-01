package docs

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// DefaultDownloadIdleTimeout is the default inactivity timeout applied by
// [Client.ExportPDFTo] when connecting, waiting for headers, and streaming a
// PDF from a signed URL.
const DefaultDownloadIdleTimeout = 30 * time.Second

// MaxPDFExportBytes is the 10 MiB ceiling enforced by Google Drive on PDF
// exports (GOOGLEDOCS_EXPORT_DOCUMENT_AS_PDF) and applied by default in
// [Client.ExportPDFTo].
const MaxPDFExportBytes int64 = 10 * 1024 * 1024

// Sentinel errors returned by high-level helper methods when a Google Docs
// tool response is unrecognized, omits an essential field, leaves template
// placeholders unmatched, or fails download safety checks.
var (
	// ErrUnrecognizedResponse is returned by high-level helpers when a tool
	// execution returns a payload whose structure is not recognized by this
	// SDK. The returned result still preserves LogID and Raw.
	ErrUnrecognizedResponse = errors.New("docs: unrecognized tool response")
	// ErrCreateResultUncertain is returned by [Client.CreateFromMarkdown] when
	// the tool call succeeded but no document identifier was present in the
	// response payload.
	ErrCreateResultUncertain = errors.New("docs: create document succeeded but document id is missing; check Google Docs before retrying")
	// ErrCopyResultUncertain is returned by [Client.FillTemplate] when copying
	// the template succeeded but no document identifier was present in the
	// response payload.
	ErrCopyResultUncertain = errors.New("docs: copy document succeeded but document id is missing; check Google Docs before retrying")
	// ErrConflictingPlaceholderValue is returned by [Client.FillTemplate]
	// before creating any copy when a replacement value contains another
	// template placeholder that would be replaced again by a subsequent call.
	ErrConflictingPlaceholderValue = errors.New("docs: replacement value contains another template placeholder")
	// ErrPlaceholdersUnmatched is returned by [Client.FillTemplate] alongside
	// [FillTemplateResult] when one or more requested placeholders had zero
	// occurrences replaced in the target document.
	ErrPlaceholdersUnmatched = errors.New("docs: one or more template placeholders were not found")
	// ErrReplacementsUnverified is returned by [Client.FillTemplate] alongside
	// [FillTemplateResult] when one or more replacement responses omitted any
	// occurrence count (neither occurrencesChanged nor replies.replaceAllText),
	// so the SDK could not confirm how many occurrences were replaced.
	ErrReplacementsUnverified = errors.New("docs: one or more template replacements could not be verified")
	// ErrDocumentTextMissing is returned by [Client.ReadText] when the tool
	// response does not contain a recognizable plaintext field.
	ErrDocumentTextMissing = errors.New("docs: document plaintext is missing from response")
	// ErrExportContentMissing is returned by [Client.ExportPDF] or
	// [Client.ExportPDFTo] when the tool response lacks downloadable PDF bytes
	// or a file reference.
	ErrExportContentMissing = errors.New("docs: exported pdf content and file reference are missing")
	// ErrPDFTooLarge is returned by [Client.ExportPDFTo] when the exported PDF
	// exceeds the configured maximum size (default [MaxPDFExportBytes]).
	ErrPDFTooLarge = errors.New("docs: exported pdf exceeds maximum allowed size")
	// ErrIncompleteDownload is returned by [Client.ExportPDFTo] when a signed
	// URL stream ends with fewer bytes than declared in Content-Length.
	ErrIncompleteDownload = errors.New("docs: incomplete download: received fewer bytes than expected")
)

// CreateFromMarkdownInput configures [Client.CreateFromMarkdown].
type CreateFromMarkdownInput struct {
	// Title is the required title for the new Google Document.
	Title string
	// Markdown is the required Markdown content to render into the document.
	// It is sent verbatim without trimming whitespace.
	Markdown string
	// ImageAssets holds optional image asset descriptors referenced by Markdown.
	ImageAssets []json.RawMessage
}

// CreateFromMarkdownResult holds the created document metadata and raw payload
// returned by [Client.CreateFromMarkdown].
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

// CreateFromMarkdown creates a new Google Document from Markdown content via
// [Client.CreateDocumentMarkdown] (GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN).
//
// Markdown content is sent verbatim without trimming. This write operation is
// never retried automatically. If the tool succeeds with an unrecognized
// payload, it returns [ErrUnrecognizedResponse]; if the document ID is absent,
// it returns [ErrCreateResultUncertain] alongside the raw response and log ID.
func (c *Client) CreateFromMarkdown(ctx context.Context, in CreateFromMarkdownInput) (CreateFromMarkdownResult, *composio.Response, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return CreateFromMarkdownResult{}, nil, errors.New("docs: title is required")
	}
	if in.Markdown == "" {
		return CreateFromMarkdownResult{}, nil, errors.New("docs: markdown is required")
	}

	res, resp, err := c.CreateDocumentMarkdown(ctx, CreateDocumentMarkdownParams{
		Title:        title,
		MarkdownText: in.Markdown,
		ImageAssets:  in.ImageAssets,
	})
	out := CreateFromMarkdownResult{
		LogID: res.LogID,
		Raw:   res.Data,
	}
	if err != nil {
		return out, resp, err
	}

	objs := responseObjects(res.Data)
	if len(objs) == 0 {
		return out, resp, fmt.Errorf("%w: expected JSON object", ErrUnrecognizedResponse)
	}
	docID, _ := firstString(objs, "documentId", "document_id", "id", "fileId", "file_id")
	docTitle, _ := firstString(objs, "title", "name")
	if docTitle == "" {
		docTitle = title
	}
	docURL, _ := firstString(objs, "url", "documentUrl", "document_url", "webViewLink")
	if docURL == "" && docID != "" {
		docURL = documentURL(docID)
	}

	out.DocumentID = docID
	out.Title = docTitle
	out.URL = docURL
	if docID == "" {
		return out, resp, ErrCreateResultUncertain
	}
	return out, resp, nil
}

// FillTemplateInput configures [Client.FillTemplate].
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

// FillTemplateResult holds the target document metadata, per-placeholder
// replacement counts, unmatched placeholders, and any remaining placeholders
// returned by [Client.FillTemplate].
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

// FillTemplate optionally copies a Google Docs template via
// [Client.CopyDocument] and replaces every placeholder in in.Values via
// [Client.ReplaceAllText] in deterministic key order.
//
// Before creating any copy, FillTemplate rejects replacement values that
// contain another placeholder from in.Values with
// [ErrConflictingPlaceholderValue] (without including any value in the error)
// so a later replacement cannot overwrite an earlier value. A value that
// contains only its own placeholder (for example replacing "Ana" with
// "Ana Souza" when RawKeys is true) is allowed.
//
// Write operations are never retried automatically. If copying succeeds and a
// subsequent replacement fails, FillTemplate returns the partial
// [FillTemplateResult] (including DocumentID, Replaced, Unmatched, Unverified,
// Remaining, LogID, and Raw) alongside the error so the caller does not create
// a duplicate copy. If all replacements complete with unmatched or unverified
// placeholders, FillTemplate returns the populated result alongside an error
// matching [ErrPlaceholdersUnmatched], [ErrReplacementsUnverified], or both.
func (c *Client) FillTemplate(ctx context.Context, in FillTemplateInput) (FillTemplateResult, *composio.Response, error) {
	templateID := strings.TrimSpace(in.TemplateID)
	docID := strings.TrimSpace(in.DocumentID)
	if templateID == "" && docID == "" {
		return FillTemplateResult{}, nil, errors.New("docs: template_id or document_id is required")
	}
	if templateID != "" && docID != "" {
		return FillTemplateResult{}, nil, errors.New("docs: provide either template_id or document_id, not both")
	}
	if len(in.Values) == 0 {
		return FillTemplateResult{}, nil, errors.New("docs: values must not be empty")
	}

	type replacement struct {
		find    string
		replace string
	}
	items := make([]replacement, 0, len(in.Values))
	seen := make(map[string]struct{}, len(in.Values))
	for k, v := range in.Values {
		trimmed := strings.TrimSpace(k)
		if trimmed == "" {
			return FillTemplateResult{}, nil, errors.New("docs: placeholder key must not be empty")
		}
		find := trimmed
		if !in.RawKeys && (!strings.HasPrefix(find, "{{") || !strings.HasSuffix(find, "}}")) {
			find = "{{" + find + "}}"
		}
		if _, dup := seen[find]; dup {
			return FillTemplateResult{}, nil, errors.New("docs: duplicate placeholder key after normalization")
		}
		seen[find] = struct{}{}
		items = append(items, replacement{find: find, replace: v})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].find < items[j].find
	})

	// Reject any value that contains another placeholder before creating a copy.
	// A value containing only its own placeholder (i == j) is permitted.
	caseSensitive := in.MatchCase != nil && *in.MatchCase
	for i := range items {
		val := items[i].replace
		valCmp := val
		if !caseSensitive {
			valCmp = strings.ToLower(val)
		}
		for j := range items {
			if i == j {
				continue
			}
			needle := items[j].find
			if !caseSensitive {
				needle = strings.ToLower(needle)
			}
			if strings.Contains(valCmp, needle) {
				return FillTemplateResult{}, nil, ErrConflictingPlaceholderValue
			}
		}
	}

	out := FillTemplateResult{
		DocumentID: docID,
		Title:      strings.TrimSpace(in.Title),
		Replaced:   make(map[string]int, len(items)),
	}
	var lastResp *composio.Response

	if templateID != "" {
		copyRes, resp, err := c.CopyDocument(ctx, CopyDocumentParams{
			DocumentID:          templateID,
			Title:               out.Title,
			IncludeSharedDrives: in.IncludeSharedDrives,
		})
		lastResp = resp
		out.LogID = copyRes.LogID
		out.Raw = copyRes.Data
		if err != nil {
			return out, resp, err
		}
		objs := responseObjects(copyRes.Data)
		if len(objs) == 0 {
			return out, resp, fmt.Errorf("%w: expected JSON object from copy", ErrUnrecognizedResponse)
		}
		copiedID, _ := firstString(objs, "documentId", "document_id", "id", "fileId", "file_id")
		if copiedID == "" {
			return out, resp, ErrCopyResultUncertain
		}
		out.DocumentID = copiedID
		if copiedTitle, ok := firstString(objs, "title", "name"); ok {
			out.Title = copiedTitle
		}
		if copiedURL, ok := firstString(objs, "url", "documentUrl", "document_url", "webViewLink"); ok {
			out.URL = copiedURL
		}
	}

	if out.URL == "" {
		out.URL = documentURL(out.DocumentID)
	}

	for idx, item := range items {
		repRes, resp, err := c.ReplaceAllText(ctx, ReplaceAllTextParams{
			DocumentID:  out.DocumentID,
			FindText:    item.find,
			ReplaceText: item.replace,
			MatchCase:   in.MatchCase,
			TabIDs:      in.TabIDs,
		})
		lastResp = resp
		out.LogID = repRes.LogID
		out.Raw = repRes.Data
		if err != nil {
			out.Remaining = make([]string, 0, len(items)-idx)
			for _, rem := range items[idx:] {
				out.Remaining = append(out.Remaining, rem.find)
			}
			return out, resp, err
		}
		objs := responseObjects(repRes.Data)
		if len(objs) == 0 {
			out.Remaining = make([]string, 0, len(items)-idx)
			for _, rem := range items[idx:] {
				out.Remaining = append(out.Remaining, rem.find)
			}
			return out, resp, fmt.Errorf("%w: expected JSON object from replace", ErrUnrecognizedResponse)
		}
		count, known := extractOccurrencesChanged(objs)
		if !known {
			out.Unverified = append(out.Unverified, item.find)
			continue
		}
		out.Replaced[item.find] = count
		if count == 0 {
			out.Unmatched = append(out.Unmatched, item.find)
		}
	}

	switch {
	case len(out.Unmatched) > 0 && len(out.Unverified) > 0:
		return out, lastResp, fmt.Errorf("%w (%d unmatched); %w (%d unverified)",
			ErrPlaceholdersUnmatched, len(out.Unmatched),
			ErrReplacementsUnverified, len(out.Unverified))
	case len(out.Unmatched) > 0:
		return out, lastResp, fmt.Errorf("%w (%d unmatched)", ErrPlaceholdersUnmatched, len(out.Unmatched))
	case len(out.Unverified) > 0:
		return out, lastResp, fmt.Errorf("%w (%d unverified)", ErrReplacementsUnverified, len(out.Unverified))
	}
	return out, lastResp, nil
}

// AppendTextInput configures [Client.AppendText].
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

// AppendTextResult holds the result metadata returned by [Client.AppendText].
type AppendTextResult struct {
	// DocumentID is the target Google Document ID.
	DocumentID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the original JSON data returned by the tool.
	Raw json.RawMessage
}

// AppendText appends in.Text to the end of a Google Document via
// [Client.InsertText] (GOOGLEDOCS_INSERT_TEXT_ACTION) with append_to_end set
// to true.
//
// AppendText sends in.Text verbatim: it never trims whitespace and never adds
// a leading or trailing newline on its own. Include "\n" explicitly when a new
// paragraph or line break is desired. This write operation is never retried
// automatically.
func (c *Client) AppendText(ctx context.Context, in AppendTextInput) (AppendTextResult, *composio.Response, error) {
	docID := strings.TrimSpace(in.DocumentID)
	if docID == "" {
		return AppendTextResult{}, nil, errors.New("docs: document_id is required")
	}
	if in.Text == "" {
		return AppendTextResult{}, nil, errors.New("docs: text is required")
	}

	appendEnd := true
	res, resp, err := c.InsertText(ctx, InsertTextParams{
		DocumentID:   docID,
		TextToInsert: in.Text,
		AppendToEnd:  &appendEnd,
		TabID:        strings.TrimSpace(in.TabID),
		SegmentID:    strings.TrimSpace(in.SegmentID),
	})
	out := AppendTextResult{
		DocumentID: docID,
		LogID:      res.LogID,
		Raw:        res.Data,
	}
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ReadTextInput configures [Client.ReadText].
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

// ReadTextResult holds the extracted plaintext and raw response returned by
// [Client.ReadText].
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

// ReadText fetches the plain text of a Google Document via
// [Client.GetDocumentPlaintext] (GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT).
//
// Plaintext is returned verbatim without trimming. If the response payload is
// unrecognized or omits a plaintext field, ReadText returns an error matching
// both [ErrUnrecognizedResponse] and [ErrDocumentTextMissing], while
// preserving LogID and Raw.
func (c *Client) ReadText(ctx context.Context, in ReadTextInput) (ReadTextResult, *composio.Response, error) {
	docID := strings.TrimSpace(in.DocumentID)
	if docID == "" {
		return ReadTextResult{}, nil, errors.New("docs: document_id is required")
	}

	res, resp, err := c.GetDocumentPlaintext(ctx, GetDocumentPlaintextParams{
		DocumentID:         docID,
		IncludeHeaders:     in.IncludeHeaders,
		IncludeFooters:     in.IncludeFooters,
		IncludeFootnotes:   in.IncludeFootnotes,
		IncludeTables:      in.IncludeTables,
		IncludeTabsContent: in.IncludeTabsContent,
		TabIDs:             in.TabIDs,
	})
	out := ReadTextResult{
		DocumentID: docID,
		LogID:      res.LogID,
		Raw:        res.Data,
	}
	if err != nil {
		return out, resp, err
	}

	objs := responseObjects(res.Data)
	if len(objs) == 0 {
		return out, resp, fmt.Errorf("%w: %w", ErrUnrecognizedResponse, ErrDocumentTextMissing)
	}
	title, _ := firstString(objs, "title", "name")
	text, found := firstRawString(objs, "text", "plain_text", "plaintext", "plainText", "content", "body")
	out.Title = title
	out.Text = text
	if !found {
		return out, resp, fmt.Errorf("%w: %w", ErrUnrecognizedResponse, ErrDocumentTextMissing)
	}
	return out, resp, nil
}

// ExportPDFInput configures [Client.ExportPDF] and [Client.ExportPDFTo].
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

// ExportPDFResult holds the exported PDF bytes or file reference returned by
// [Client.ExportPDF] or [Client.ExportPDFTo]. Signed URLs and raw PDF bytes
// are omitted from [ExportPDFResult.String].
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

// String returns a log-safe summary of r without exposing any signed URL or
// PDF byte content.
func (r ExportPDFResult) String() string {
	return fmt.Sprintf("ExportPDFResult{DocumentID:%q FileName:%q MIMEType:%q HasDownloadURL:%t Size:%d BytesWritten:%d LogID:%q}",
		r.DocumentID, r.FileName, r.MIMEType, r.DownloadURL != "", r.Size, r.BytesWritten, r.LogID)
}

// ExportPDF exports a Google Document as PDF via [Client.ExportDocumentPDF]
// (GOOGLEDOCS_EXPORT_DOCUMENT_AS_PDF) without performing any secondary HTTP
// download. Use [Client.ExportPDFTo] to stream bytes from a returned signed
// URL into an [io.Writer].
//
// If the response payload is unrecognized or contains neither inline bytes nor
// a file reference, ExportPDF returns an error matching both
// [ErrUnrecognizedResponse] and [ErrExportContentMissing].
func (c *Client) ExportPDF(ctx context.Context, in ExportPDFInput) (ExportPDFResult, *composio.Response, error) {
	docID := strings.TrimSpace(in.DocumentID)
	if docID == "" {
		return ExportPDFResult{}, nil, errors.New("docs: document_id is required")
	}

	res, resp, err := c.ExportDocumentPDF(ctx, ExportDocumentPDFParams{
		FileID:   docID,
		Filename: strings.TrimSpace(in.Filename),
	})
	out := ExportPDFResult{
		DocumentID: docID,
		LogID:      res.LogID,
		Raw:        res.Data,
	}
	if err != nil {
		return out, resp, err
	}

	objs := responseObjects(res.Data)
	if len(objs) == 0 {
		return out, resp, fmt.Errorf("%w: %w", ErrUnrecognizedResponse, ErrExportContentMissing)
	}

	fileName, _ := firstString(objs, "filename", "fileName", "name")
	if fileName == "" {
		fileName = strings.TrimSpace(in.Filename)
	}
	mimeType, _ := firstString(objs, "mimeType", "mime_type", "mimetype", "content_type")
	filePath, _ := firstString(objs, "file_path", "filePath", "local_path", "path")
	fileURL, _ := firstString(objs, "s3url", "s3_url", "download_url", "downloadUrl", "url")
	if filePath == "" && fileURL == "" {
		if f, ok := firstString(objs, "file"); ok {
			if strings.HasPrefix(f, "http://") || strings.HasPrefix(f, "https://") {
				fileURL = f
			} else {
				filePath = f
			}
		}
	}

	var pdfBytes []byte
	if b64, ok := firstRawString(objs, "data", "content", "pdf", "pdf_base64", "file_content"); ok {
		if decoded, ok := decodeBase64Payload(b64); ok {
			pdfBytes = decoded
		}
	}

	size, _ := firstInt64(objs, "size", "file_size", "bytes")
	if size == 0 && len(pdfBytes) > 0 {
		size = int64(len(pdfBytes))
	}
	if mimeType == "" && len(pdfBytes) > 0 {
		mimeType = "application/pdf"
	}

	out.FileName = fileName
	out.MIMEType = mimeType
	out.Data = pdfBytes
	out.FilePath = filePath
	out.DownloadURL = fileURL
	out.Size = size

	if len(out.Data) == 0 && out.FilePath == "" && out.DownloadURL == "" {
		return out, resp, fmt.Errorf("%w: %w", ErrUnrecognizedResponse, ErrExportContentMissing)
	}
	return out, resp, nil
}

// ExportPDFTo exports a Google Document as PDF and writes the resulting bytes
// into w.
//
// When Composio returns inline PDF bytes, ExportPDFTo enforces in.MaxBytes
// (default [MaxPDFExportBytes], 10 MiB) and writes them directly into w,
// returning [io.ErrShortWrite] on short writes. When Composio returns a signed
// URL, ExportPDFTo requires https (allowing http only for loopback hosts),
// sends no Composio credentials, refuses HTTP redirects, enforces an
// inactivity timeout covering connect, headers, and network reads (excluding
// time spent writing to w), enforces the maximum byte ceiling with
// [ErrPDFTooLarge], returns [ErrIncompleteDownload] on truncated responses,
// and never exposes the signed URL in errors.
func (c *Client) ExportPDFTo(ctx context.Context, in ExportPDFInput, w io.Writer) (ExportPDFResult, *composio.Response, error) {
	if ctx == nil {
		return ExportPDFResult{}, nil, errors.New("docs: context must not be nil")
	}
	if w == nil {
		return ExportPDFResult{}, nil, errors.New("docs: destination writer must not be nil")
	}
	if in.MaxBytes < 0 {
		return ExportPDFResult{}, nil, errors.New("docs: max bytes must not be negative")
	}

	maxBytes := in.MaxBytes
	if maxBytes == 0 {
		maxBytes = MaxPDFExportBytes
	}

	res, resp, err := c.ExportPDF(ctx, in)
	if err != nil {
		return res, resp, err
	}

	if len(res.Data) > 0 {
		if int64(len(res.Data)) > maxBytes {
			return res, resp, fmt.Errorf("%w: %d bytes exceeds limit of %d bytes", ErrPDFTooLarge, len(res.Data), maxBytes)
		}
		n, writeErr := w.Write(res.Data)
		res.BytesWritten = int64(n)
		if writeErr != nil {
			return res, resp, fmt.Errorf("docs: write exported pdf: %w", writeErr)
		}
		if n != len(res.Data) {
			return res, resp, io.ErrShortWrite
		}
		return res, resp, nil
	}

	if res.DownloadURL == "" {
		return res, resp, ErrExportContentMissing
	}

	idleTimeout := in.IdleTimeout
	if idleTimeout <= 0 {
		idleTimeout = DefaultDownloadIdleTimeout
	}

	written, err := streamSignedDownload(ctx, res.DownloadURL, w, idleTimeout, maxBytes)
	res.BytesWritten = written
	if err != nil {
		return res, resp, err
	}
	return res, resp, nil
}

// validateSignedDownloadURL validates rawURL using the same rules as
// composio-sdk-go: https only, with http permitted solely for loopback hosts.
func validateSignedDownloadURL(rawURL string) (*url.URL, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		return nil, errors.New("docs: invalid signed download url")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" && scheme != "http" {
		return nil, errors.New("docs: signed download url must use https")
	}
	host := parsed.Hostname()
	if scheme == "http" && !isLoopbackHost(host) {
		return nil, errors.New("docs: insecure http download url is only allowed for loopback hosts")
	}
	if parsed.User != nil {
		return nil, errors.New("docs: signed download url must not contain userinfo")
	}
	if parsed.Fragment != "" || strings.Contains(rawURL, "#") {
		return nil, errors.New("docs: signed download url must not contain a fragment")
	}
	parsed.Scheme = scheme
	return parsed, nil
}

// isLoopbackHost reports whether host is localhost or a loopback IP address.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// streamSignedDownload streams bytes from rawURL into w without sending any
// Composio credentials or leaking rawURL in returned errors.
func streamSignedDownload(ctx context.Context, rawURL string, w io.Writer, idleTimeout time.Duration, maxBytes int64) (int64, error) {
	parsed, err := validateSignedDownloadURL(rawURL)
	if err != nil {
		return 0, err
	}

	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var idleExpired bool
	var idleMu sync.Mutex
	timer := time.AfterFunc(idleTimeout, func() {
		idleMu.Lock()
		idleExpired = true
		idleMu.Unlock()
		cancel()
	})
	defer timer.Stop()

	httpReq, _ := http.NewRequestWithContext(reqCtx, http.MethodGet, parsed.String(), http.NoBody)

	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		idleMu.Lock()
		expired := idleExpired
		idleMu.Unlock()
		if expired {
			return 0, fmt.Errorf("docs: download idle timeout exceeded: %w", context.DeadlineExceeded)
		}
		return 0, sanitizeDownloadError(ctx, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return 0, fmt.Errorf("docs: signed download refused redirect (status %d)", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("docs: signed download failed with status %d", resp.StatusCode)
	}
	if resp.ContentLength > maxBytes {
		return 0, fmt.Errorf("%w: content-length %d exceeds limit of %d bytes", ErrPDFTooLarge, resp.ContentLength, maxBytes)
	}

	timer.Reset(idleTimeout)
	return copyStreamWithLimits(ctx, timer, &idleMu, &idleExpired, resp.Body, resp.ContentLength, w, idleTimeout, maxBytes)
}

// copyStreamWithLimits copies r to w while renewing an inactivity timer on
// every network read (pausing it during destination writes), enforcing
// maxBytes, and verifying Content-Length when known.
func copyStreamWithLimits(ctx context.Context, timer *time.Timer, idleMu *sync.Mutex, idleExpired *bool, r io.Reader, contentLength int64, w io.Writer, idleTimeout time.Duration, maxBytes int64) (int64, error) {
	buf := make([]byte, 32*1024)
	var written int64
	for {
		n, readErr := r.Read(buf)
		if n > 0 {
			if written+int64(n) > maxBytes {
				return written, fmt.Errorf("%w: stream exceeds limit of %d bytes", ErrPDFTooLarge, maxBytes)
			}
			// Pause idle timer while the destination writes so slow local
			// sinks never trigger a network inactivity timeout.
			timer.Stop()
			nw, writeErr := w.Write(buf[:n])
			written += int64(nw)
			if writeErr != nil {
				return written, fmt.Errorf("docs: write download stream: %w", writeErr)
			}
			if nw < n {
				return written, io.ErrShortWrite
			}
			timer.Reset(idleTimeout)
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				if contentLength >= 0 && written < contentLength {
					return written, ErrIncompleteDownload
				}
				return written, nil
			}
			if errors.Is(readErr, io.ErrUnexpectedEOF) {
				return written, ErrIncompleteDownload
			}
			idleMu.Lock()
			expired := *idleExpired
			idleMu.Unlock()
			if expired {
				return written, fmt.Errorf("docs: download idle timeout exceeded: %w", context.DeadlineExceeded)
			}
			return written, sanitizeDownloadError(ctx, readErr)
		}
	}
}

// sanitizeDownloadError strips any *url.Error wrapper so signed URLs never
// leak into returned error strings.
func sanitizeDownloadError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("docs: signed download canceled: %w", ctx.Err())
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) && urlErr.Err != nil {
		return fmt.Errorf("docs: signed download failed: %w", urlErr.Err)
	}
	return fmt.Errorf("docs: signed download failed: %w", err)
}

// documentURL builds the standard Google Docs edit URL for a document ID.
func documentURL(id string) string {
	return "https://docs.google.com/document/d/" + id + "/edit"
}

// responseObjects unwraps raw JSON into the top-level object and any common
// nested envelope objects ("response_data", "data", "document", "file",
// "result") so helpers tolerate shape variations from Composio.
func responseObjects(raw json.RawMessage) []map[string]json.RawMessage {
	unwrapped := unwrapToolData(raw)
	if len(unwrapped) == 0 {
		return nil
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(unwrapped, &root); err != nil || len(root) == 0 {
		return nil
	}
	objs := []map[string]json.RawMessage{root}
	for _, key := range []string{"response_data", "data", "document", "file", "result"} {
		childRaw, ok := root[key]
		if !ok {
			continue
		}
		var child map[string]json.RawMessage
		if err := json.Unmarshal(unwrapToolData(childRaw), &child); err == nil && len(child) > 0 {
			objs = append(objs, child)
		}
	}
	return objs
}

// firstString returns the first non-empty trimmed string value found under
// keys across objs (used only for identifiers, names, and links).
func firstString(objs []map[string]json.RawMessage, keys ...string) (string, bool) {
	for _, obj := range objs {
		for _, k := range keys {
			raw, ok := obj[k]
			if !ok {
				continue
			}
			var s string
			if err := json.Unmarshal(raw, &s); err == nil && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s), true
			}
		}
	}
	return "", false
}

// firstRawString returns the first string value found under keys across objs
// verbatim without trimming whitespace (used for user content).
func firstRawString(objs []map[string]json.RawMessage, keys ...string) (string, bool) {
	for _, obj := range objs {
		for _, k := range keys {
			raw, ok := obj[k]
			if !ok {
				continue
			}
			var s string
			if err := json.Unmarshal(raw, &s); err == nil {
				return s, true
			}
		}
	}
	return "", false
}

// firstInt64 returns the first integer value found under keys across objs.
func firstInt64(objs []map[string]json.RawMessage, keys ...string) (int64, bool) {
	for _, obj := range objs {
		for _, k := range keys {
			raw, ok := obj[k]
			if !ok {
				continue
			}
			var n int64
			if err := json.Unmarshal(raw, &n); err == nil {
				return n, true
			}
			var s string
			if err := json.Unmarshal(raw, &s); err == nil {
				if parsed, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64); err == nil {
					return parsed, true
				}
			}
		}
	}
	return 0, false
}

// extractOccurrencesChanged reads the replacement count from a ReplaceAllText
// tool response across both direct fields and Google Docs replies envelopes.
// It returns (count, true) when an explicit count field or a
// replies[].replaceAllText entry is present (Google Docs omits
// occurrencesChanged inside replaceAllText to indicate zero replacements), and
// (0, false) when the response contains no count information at all.
func extractOccurrencesChanged(objs []map[string]json.RawMessage) (int, bool) {
	if n, ok := firstInt64(objs, "occurrencesChanged", "occurrences_changed", "replacedCount", "replaced_count"); ok {
		if n < 0 {
			return 0, false
		}
		return int(n), true
	}
	for _, obj := range objs {
		repliesRaw, ok := obj["replies"]
		if !ok {
			continue
		}
		var replies []struct {
			ReplaceAllText *struct {
				OccurrencesChanged int `json:"occurrencesChanged"`
			} `json:"replaceAllText"`
		}
		if err := json.Unmarshal(repliesRaw, &replies); err == nil {
			total := 0
			found := false
			for _, r := range replies {
				if r.ReplaceAllText != nil {
					found = true
					total += r.ReplaceAllText.OccurrencesChanged
				}
			}
			if found {
				return total, true
			}
		}
	}
	return 0, false
}

// decodeBase64Payload decodes standard or URL-safe base64 payloads, stripping
// any optional data URI prefix.
func decodeBase64Payload(s string) ([]byte, bool) {
	cleaned := strings.TrimSpace(s)
	if idx := strings.Index(cleaned, ";base64,"); idx >= 0 {
		cleaned = cleaned[idx+len(";base64,"):]
	}
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return nil, false
	}
	encodings := []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	}
	for _, enc := range encodings {
		if decoded, err := enc.DecodeString(cleaned); err == nil && len(decoded) > 0 {
			return decoded, true
		}
	}
	return nil, false
}
