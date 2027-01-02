package pdf

import (
	"context"
	"fmt"
	"html"
	"strings"
)

// DocOption configures a Document created by NewDocument.
type DocOption func(*Document)

// WithLayout sets a custom HTML layout template for the document.
// Supported placeholders: {{title}}, {{css}}, {{header}}, {{content}}, {{footer}}.
func WithLayout(htmlTemplate string) DocOption {
	return func(d *Document) {
		d.layout = htmlTemplate
	}
}

// WithStylesheet appends custom CSS rules to the compiled document stylesheet.
func WithStylesheet(css string) DocOption {
	return func(d *Document) {
		d.stylesheet = css
	}
}

// WithHeader sets raw HTML rendered at the top of the document body.
func WithHeader(rawHTML string) DocOption {
	return func(d *Document) {
		d.header = rawHTML
	}
}

// WithFooter sets raw HTML rendered at the bottom of the document body.
func WithFooter(rawHTML string) DocOption {
	return func(d *Document) {
		d.footer = rawHTML
	}
}

// Block represents a renderable element inside a Document, Section, or Column.
type Block interface {
	renderHTML(b *strings.Builder)
}

// Cover defines a full-width cover page block.
type Cover struct {
	Title           string
	Subtitle        string
	Author          string
	Date            string
	LogoURL         string
	BackgroundColor string
}

// Table defines a structured data table with optional alignment, striping, and footer.
type Table struct {
	Headers []string
	Rows    [][]string
	Align   []string
	Striped bool
	Footer  []string
}

// Image defines an image figure with optional caption and CSS width.
type Image struct {
	Src     string
	Alt     string
	Caption string
	Width   string
}

// Document is a fluent programmatic builder for print-ready HTML/CSS PDF documents.
type Document struct {
	title      string
	layout     string
	stylesheet string
	header     string
	footer     string
	blocks     []Block
}

// NewDocument creates a new Document with the given title and optional configuration.
func NewDocument(title string, opts ...DocOption) *Document {
	d := &Document{
		title: title,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(d)
		}
	}
	return d
}

// AddBlock appends one or more Block elements directly to the document.
func (d *Document) AddBlock(blocks ...Block) *Document {
	for _, blk := range blocks {
		if blk != nil {
			d.blocks = append(d.blocks, blk)
		}
	}
	return d
}

// AddCover appends a cover page block to the document.
func (d *Document) AddCover(c Cover) *Document {
	return d.AddBlock(CoverBlock(c))
}

// AddSection appends a titled section containing nested blocks.
func (d *Document) AddSection(title string, blocks ...Block) *Document {
	return d.AddBlock(SectionBlock(title, blocks...))
}

// AddHeading appends a heading (levels 1 through 6, clamped automatically).
func (d *Document) AddHeading(level int, text string) *Document {
	return d.AddBlock(HeadingBlock(level, text))
}

// AddParagraph appends an escaped text paragraph.
func (d *Document) AddParagraph(text string) *Document {
	return d.AddBlock(ParagraphBlock(text))
}

// AddColumns appends a multi-column flex layout where each column holds its own blocks.
func (d *Document) AddColumns(cols ...[]Block) *Document {
	return d.AddBlock(ColumnsBlock(cols...))
}

// AddTable appends a structured data table.
func (d *Document) AddTable(t Table) *Document {
	return d.AddBlock(TableBlock(t))
}

// AddImage appends an image figure.
func (d *Document) AddImage(img Image) *Document {
	return d.AddBlock(ImageBlock(img))
}

// AddCallout appends a highlighted callout box (e.g. info, warning, success, danger).
func (d *Document) AddCallout(kind, title, body string) *Document {
	return d.AddBlock(CalloutBlock(kind, title, body))
}

// AddDivider appends a horizontal rule divider.
func (d *Document) AddDivider() *Document {
	return d.AddBlock(DividerBlock())
}

// AddPageBreak appends an explicit print page break.
func (d *Document) AddPageBreak() *Document {
	return d.AddBlock(PageBreakBlock())
}

// AddRawHTML appends unescaped raw HTML directly to the document.
func (d *Document) AddRawHTML(rawHTML string) *Document {
	return d.AddBlock(RawHTMLBlock(rawHTML))
}

// BuildHTML compiles the document into deterministic, print-ready HTMLInput.
func (d *Document) BuildHTML() (HTMLInput, error) {
	if len(d.blocks) == 0 {
		return HTMLInput{}, ErrEmptyDocument
	}

	var content strings.Builder
	for _, blk := range d.blocks {
		blk.renderHTML(&content)
	}

	css := defaultCSS
	if strings.TrimSpace(d.stylesheet) != "" {
		css = css + "\n" + d.stylesheet
	}

	headerHTML := ""
	if strings.TrimSpace(d.header) != "" {
		headerHTML = `<header class="pdf-header">` + d.header + `</header>`
	}

	footerHTML := ""
	if strings.TrimSpace(d.footer) != "" {
		footerHTML = `<footer class="pdf-footer">` + d.footer + `</footer>`
	}

	escapedTitle := html.EscapeString(d.title)
	tmpl := d.layout
	if strings.TrimSpace(tmpl) == "" {
		tmpl = defaultLayout
	}

	rendered := strings.NewReplacer(
		"{{title}}", escapedTitle,
		"{{css}}", css,
		"{{header}}", headerHTML,
		"{{content}}", content.String(),
		"{{footer}}", footerHTML,
	).Replace(tmpl)

	return HTMLInput{
		HTML:  rendered,
		CSS:   css,
		Title: d.title,
	}, nil
}

// Render compiles the document to HTML and delegates PDF generation to renderer.
func (d *Document) Render(ctx context.Context, renderer Renderer, opts PDFOptions) ([]byte, error) {
	if renderer == nil {
		return nil, fmt.Errorf("%w: renderer is nil", ErrInvalidOption)
	}
	input, err := d.BuildHTML()
	if err != nil {
		return nil, err
	}
	return renderer.RenderPDF(ctx, input, opts)
}

// Block constructors for composing nested sections and columns.

// CoverBlock creates a Cover Block.
func CoverBlock(c Cover) Block { return coverBlock{cover: c} }

// SectionBlock creates a Section Block.
func SectionBlock(title string, blocks ...Block) Block {
	return sectionBlock{title: title, blocks: blocks}
}

// HeadingBlock creates a Heading Block.
func HeadingBlock(level int, text string) Block {
	return headingBlock{level: level, text: text}
}

// ParagraphBlock creates a Paragraph Block.
func ParagraphBlock(text string) Block { return paragraphBlock{text: text} }

// ColumnsBlock creates a Columns Block.
func ColumnsBlock(cols ...[]Block) Block { return columnsBlock{cols: cols} }

// TableBlock creates a Table Block.
func TableBlock(t Table) Block { return tableBlock{table: t} }

// ImageBlock creates an Image Block.
func ImageBlock(img Image) Block { return imageBlock{image: img} }

// CalloutBlock creates a Callout Block.
func CalloutBlock(kind, title, body string) Block {
	return calloutBlock{kind: kind, title: title, body: body}
}

// DividerBlock creates a horizontal divider Block.
func DividerBlock() Block { return dividerBlock{} }

// PageBreakBlock creates an explicit page break Block.
func PageBreakBlock() Block { return pageBreakBlock{} }

// RawHTMLBlock creates a raw HTML Block.
func RawHTMLBlock(rawHTML string) Block { return rawHTMLBlock{html: rawHTML} }

type coverBlock struct{ cover Cover }

func (c coverBlock) renderHTML(b *strings.Builder) {
	b.WriteString(`<section class="pdf-cover"`)
	if bg := sanitizeCSSValue(c.cover.BackgroundColor); bg != "" {
		b.WriteString(` style="background-color:`)
		b.WriteString(html.EscapeString(bg))
		b.WriteString(`"`)
	}
	b.WriteString(`>`)
	if logo := sanitizeURL(c.cover.LogoURL); logo != "" {
		b.WriteString(`<img class="pdf-cover-logo" src="`)
		b.WriteString(html.EscapeString(logo))
		b.WriteString(`" alt="Logo">`)
	}
	if c.cover.Title != "" {
		b.WriteString(`<h1 class="pdf-cover-title">`)
		b.WriteString(html.EscapeString(c.cover.Title))
		b.WriteString(`</h1>`)
	}
	if c.cover.Subtitle != "" {
		b.WriteString(`<p class="pdf-cover-subtitle">`)
		b.WriteString(html.EscapeString(c.cover.Subtitle))
		b.WriteString(`</p>`)
	}
	if c.cover.Author != "" || c.cover.Date != "" {
		b.WriteString(`<div class="pdf-cover-meta">`)
		if c.cover.Author != "" {
			b.WriteString(`<span class="pdf-cover-author">`)
			b.WriteString(html.EscapeString(c.cover.Author))
			b.WriteString(`</span>`)
		}
		if c.cover.Date != "" {
			b.WriteString(`<span class="pdf-cover-date">`)
			b.WriteString(html.EscapeString(c.cover.Date))
			b.WriteString(`</span>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</section>`)
}

type sectionBlock struct {
	title  string
	blocks []Block
}

func (s sectionBlock) renderHTML(b *strings.Builder) {
	b.WriteString(`<section class="pdf-section">`)
	if s.title != "" {
		b.WriteString(`<h2 class="pdf-section-title">`)
		b.WriteString(html.EscapeString(s.title))
		b.WriteString(`</h2>`)
	}
	for _, blk := range s.blocks {
		if blk != nil {
			blk.renderHTML(b)
		}
	}
	b.WriteString(`</section>`)
}

type headingBlock struct {
	level int
	text  string
}

func (h headingBlock) renderHTML(b *strings.Builder) {
	lvl := h.level
	if lvl < 1 {
		lvl = 1
	} else if lvl > 6 {
		lvl = 6
	}
	fmt.Fprintf(b, `<h%d class="pdf-heading pdf-h%d">%s</h%d>`, lvl, lvl, html.EscapeString(h.text), lvl)
}

type paragraphBlock struct{ text string }

func (p paragraphBlock) renderHTML(b *strings.Builder) {
	b.WriteString(`<p class="pdf-paragraph">`)
	b.WriteString(html.EscapeString(p.text))
	b.WriteString(`</p>`)
}

type columnsBlock struct{ cols [][]Block }

func (c columnsBlock) renderHTML(b *strings.Builder) {
	b.WriteString(`<div class="pdf-columns">`)
	for _, col := range c.cols {
		b.WriteString(`<div class="pdf-column">`)
		for _, blk := range col {
			if blk != nil {
				blk.renderHTML(b)
			}
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div>`)
}

type tableBlock struct{ table Table }

func (t tableBlock) renderHTML(b *strings.Builder) {
	className := "pdf-table"
	if t.table.Striped {
		className += " pdf-table-striped"
	}
	b.WriteString(`<table class="`)
	b.WriteString(className)
	b.WriteString(`">`)

	if len(t.table.Headers) > 0 {
		b.WriteString(`<thead><tr>`)
		for i, h := range t.table.Headers {
			b.WriteString(`<th`)
			writeAlignAttr(b, t.table.Align, i)
			b.WriteString(`>`)
			b.WriteString(html.EscapeString(h))
			b.WriteString(`</th>`)
		}
		b.WriteString(`</tr></thead>`)
	}

	if len(t.table.Rows) > 0 {
		b.WriteString(`<tbody>`)
		for _, row := range t.table.Rows {
			b.WriteString(`<tr>`)
			for i, cell := range row {
				b.WriteString(`<td`)
				writeAlignAttr(b, t.table.Align, i)
				b.WriteString(`>`)
				b.WriteString(html.EscapeString(cell))
				b.WriteString(`</td>`)
			}
			b.WriteString(`</tr>`)
		}
		b.WriteString(`</tbody>`)
	}

	if len(t.table.Footer) > 0 {
		b.WriteString(`<tfoot><tr>`)
		for i, f := range t.table.Footer {
			b.WriteString(`<td`)
			writeAlignAttr(b, t.table.Align, i)
			b.WriteString(`>`)
			b.WriteString(html.EscapeString(f))
			b.WriteString(`</td>`)
		}
		b.WriteString(`</tr></tfoot>`)
	}

	b.WriteString(`</table>`)
}

func writeAlignAttr(b *strings.Builder, align []string, idx int) {
	if idx >= len(align) {
		return
	}
	switch strings.ToLower(strings.TrimSpace(align[idx])) {
	case "left", "center", "right":
		b.WriteString(` style="text-align:`)
		b.WriteString(strings.ToLower(strings.TrimSpace(align[idx])))
		b.WriteString(`"`)
	}
}

type imageBlock struct{ image Image }

func (i imageBlock) renderHTML(b *strings.Builder) {
	b.WriteString(`<figure class="pdf-image">`)
	b.WriteString(`<img src="`)
	b.WriteString(html.EscapeString(sanitizeURL(i.image.Src)))
	b.WriteString(`" alt="`)
	b.WriteString(html.EscapeString(i.image.Alt))
	b.WriteString(`"`)
	if w := sanitizeCSSValue(i.image.Width); w != "" {
		b.WriteString(` style="width:`)
		b.WriteString(html.EscapeString(w))
		b.WriteString(`"`)
	}
	b.WriteString(`>`)
	if i.image.Caption != "" {
		b.WriteString(`<figcaption class="pdf-image-caption">`)
		b.WriteString(html.EscapeString(i.image.Caption))
		b.WriteString(`</figcaption>`)
	}
	b.WriteString(`</figure>`)
}

type calloutBlock struct {
	kind  string
	title string
	body  string
}

func (c calloutBlock) renderHTML(b *strings.Builder) {
	kind := sanitizeClassToken(c.kind)
	if kind == "" {
		kind = "info"
	}
	b.WriteString(`<aside class="pdf-callout pdf-callout-`)
	b.WriteString(kind)
	b.WriteString(`">`)
	if c.title != "" {
		b.WriteString(`<div class="pdf-callout-title">`)
		b.WriteString(html.EscapeString(c.title))
		b.WriteString(`</div>`)
	}
	if c.body != "" {
		b.WriteString(`<div class="pdf-callout-body">`)
		b.WriteString(html.EscapeString(c.body))
		b.WriteString(`</div>`)
	}
	b.WriteString(`</aside>`)
}

type dividerBlock struct{}

func (dividerBlock) renderHTML(b *strings.Builder) {
	b.WriteString(`<hr class="pdf-divider">`)
}

type pageBreakBlock struct{}

func (pageBreakBlock) renderHTML(b *strings.Builder) {
	b.WriteString(`<div class="pdf-page-break"></div>`)
}

type rawHTMLBlock struct{ html string }

func (r rawHTMLBlock) renderHTML(b *strings.Builder) {
	b.WriteString(r.html)
}

func sanitizeURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "vbscript:") {
		return ""
	}
	return trimmed
}

func sanitizeCSSValue(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if strings.ContainsAny(trimmed, `;"<>`) {
		return ""
	}
	return trimmed
}

func sanitizeClassToken(raw string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

const defaultLayout = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<title>{{title}}</title>
<style>{{css}}</style>
</head>
<body>
{{header}}<main class="pdf-content">{{content}}</main>{{footer}}
</body>
</html>`

const defaultCSS = `@page {
  size: A4;
  margin: 15mm;
}
* { box-sizing: border-box; }
body {
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
  font-size: 11pt;
  line-height: 1.5;
  color: #1f2937;
  margin: 0;
}
.pdf-cover {
  padding: 48px 32px;
  text-align: center;
  page-break-after: always;
  break-after: page;
}
.pdf-cover-logo { max-height: 64px; margin-bottom: 24px; }
.pdf-cover-title { font-size: 28pt; margin: 0 0 12px; }
.pdf-cover-subtitle { font-size: 14pt; color: #4b5563; margin: 0 0 24px; }
.pdf-cover-meta { font-size: 10pt; color: #6b7280; display: flex; gap: 16px; justify-content: center; }
.pdf-section { margin: 20px 0; }
.pdf-section-title { font-size: 16pt; margin: 0 0 12px; border-bottom: 1px solid #e5e7eb; padding-bottom: 4px; }
.pdf-heading { margin: 16px 0 8px; }
.pdf-paragraph { margin: 0 0 10px; }
.pdf-columns { display: flex; gap: 16px; margin: 12px 0; }
.pdf-column { flex: 1; min-width: 0; }
.pdf-table { width: 100%; border-collapse: collapse; margin: 12px 0; font-size: 10pt; }
.pdf-table th, .pdf-table td { border: 1px solid #d1d5db; padding: 6px 10px; text-align: left; }
.pdf-table thead th { background-color: #f3f4f6; font-weight: 600; }
.pdf-table tfoot td { background-color: #f9fafb; font-weight: 600; }
.pdf-table-striped tbody tr:nth-child(even) { background-color: #f9fafb; }
.pdf-image { margin: 12px 0; text-align: center; }
.pdf-image img { max-width: 100%; height: auto; }
.pdf-image-caption { font-size: 9pt; color: #6b7280; margin-top: 6px; }
.pdf-callout { border-left: 4px solid #3b82f6; background: #eff6ff; padding: 10px 14px; margin: 12px 0; }
.pdf-callout-warning { border-left-color: #f59e0b; background: #fffbeb; }
.pdf-callout-danger { border-left-color: #ef4444; background: #fef2f2; }
.pdf-callout-success { border-left-color: #10b981; background: #ecfdf5; }
.pdf-callout-title { font-weight: 600; margin-bottom: 4px; }
.pdf-divider { border: 0; border-top: 1px solid #d1d5db; margin: 16px 0; }
.pdf-page-break { page-break-after: always; break-after: page; }`
