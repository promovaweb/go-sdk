package tooldocs

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// reCodeCall matches Go option/function call tokens (such as sdkmcp.WithGroups("x"),
// sdkmcp.AllowWrite(), or asaasmcp.WithMoneyOut()) so only code identifiers are
// formatted as inline code while surrounding Portuguese prose stays plain text.
var reCodeCall = regexp.MustCompile(`\b[a-zA-Z_][a-zA-Z0-9_]*\.[A-Z][a-zA-Z0-9_]*\([^)]*\)`)

// RenderJSON encodes doc as indented, deterministic JSON with a trailing newline.
func RenderJSON(doc Document) []byte {
	raw, _ := json.MarshalIndent(doc, "", "  ")
	return append(raw, '\n')
}

// mdAnchor produces a stable lowercase Markdown heading anchor slug.
func mdAnchor(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// escapeTableCell escapes pipe characters and newlines for Markdown tables.
func escapeTableCell(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "|", `\|`)
	return strings.TrimSpace(s)
}

// formatYesNo renders a boolean in Portuguese for reference tables.
func formatYesNo(v bool) string {
	if v {
		return "Sim"
	}
	return "Não"
}

// formatEnableText keeps Portuguese instructions in plain text while wrapping
// Go option/function calls in inline code backticks (preserving existing backticks).
func formatEnableText(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return "-"
	}
	if strings.Contains(trimmed, "`") {
		return trimmed
	}
	return reCodeCall.ReplaceAllString(trimmed, "`$0`")
}

// shortDescription returns the first sentence of s for compact summary lines.
func shortDescription(s string) string {
	trimmed := strings.TrimSpace(s)
	if idx := strings.Index(trimmed, ". "); idx > 0 {
		return trimmed[:idx+1]
	}
	return trimmed
}

// formatConfirmationLabel summarizes a tool's confirmation policy in Portuguese.
func formatConfirmationLabel(c ConfirmationSpec) string {
	switch {
	case c.Required:
		return "Sim (obrigatória)"
	case c.Conditional:
		return "Conforme a chamada"
	default:
		return "Não"
	}
}

// flatParamRow holds one pre-formatted parameter row for dynamic column rendering.
type flatParamRow struct {
	// Name is the dotted parameter name.
	Name string
	// Type is the schema type.
	Type string
	// Required is "Sim" or "Não".
	Required string
	// Accepted holds enum, format, min, or max constraints (empty when none).
	Accepted string
	// Default holds the formatted default value (empty when none).
	Default string
	// Description holds the Portuguese description plus optional example.
	Description string
}

// collectParamRows flattens nested object fields into ordered flatParamRow entries.
func collectParamRows(out *[]flatParamRow, prefix string, params []ParamSpec) {
	for _, p := range params {
		name := p.Name
		if prefix != "" {
			name = prefix + "." + p.Name
		}
		var accepted []string
		for _, ev := range p.Enum {
			accepted = append(accepted, fmt.Sprintf("`%s` (%s)", ev.Value, ev.Description))
		}
		if p.Format != "" {
			accepted = append(accepted, fmt.Sprintf("formato `%s`", p.Format))
		}
		if p.Min != "" {
			accepted = append(accepted, fmt.Sprintf("mín. `%s`", p.Min))
		}
		if p.Max != "" {
			accepted = append(accepted, fmt.Sprintf("máx. `%s`", p.Max))
		}
		desc := p.Description
		if p.Example != "" {
			desc += fmt.Sprintf(" (ex.: `%s`)", p.Example)
		}
		*out = append(*out, flatParamRow{
			Name:        name,
			Type:        p.Type,
			Required:    formatYesNo(p.Required),
			Accepted:    strings.Join(accepted, "; "),
			Default:     p.Default,
			Description: desc,
		})
		if len(p.Fields) > 0 {
			collectParamRows(out, name, p.Fields)
		}
	}
}

// renderParamsTable writes a Markdown parameter table omitting "Valores aceitos"
// or "Padrão" columns whenever every row in the table leaves them empty.
func renderParamsTable(b *strings.Builder, params []ParamSpec) {
	if len(params) == 0 {
		b.WriteString("Esta ferramenta não recebe parâmetros.\n\n")
		return
	}
	var rows []flatParamRow
	collectParamRows(&rows, "", params)

	hasAccepted := false
	hasDefault := false
	for _, r := range rows {
		if r.Accepted != "" {
			hasAccepted = true
		}
		if r.Default != "" {
			hasDefault = true
		}
	}

	b.WriteString("| Parâmetro | Tipo | Obrigatório |")
	if hasAccepted {
		b.WriteString(" Valores aceitos |")
	}
	if hasDefault {
		b.WriteString(" Padrão |")
	}
	b.WriteString(" Descrição |\n")

	b.WriteString("| --- | --- | --- |")
	if hasAccepted {
		b.WriteString(" --- |")
	}
	if hasDefault {
		b.WriteString(" --- |")
	}
	b.WriteString(" --- |\n")

	for _, r := range rows {
		fmt.Fprintf(b, "| `%s` | `%s` | %s |",
			escapeTableCell(r.Name),
			escapeTableCell(r.Type),
			r.Required,
		)
		if hasAccepted {
			cell := "-"
			if r.Accepted != "" {
				cell = escapeTableCell(r.Accepted)
			}
			fmt.Fprintf(b, " %s |", cell)
		}
		if hasDefault {
			cell := "-"
			if r.Default != "" {
				cell = "`" + escapeTableCell(r.Default) + "`"
			}
			fmt.Fprintf(b, " %s |", cell)
		}
		fmt.Fprintf(b, " %s |\n", escapeTableCell(r.Description))
	}
	b.WriteByte('\n')
}

// orderedGroups returns groups sorted with default-profile groups first, then
// optional non-isolated groups, then isolated groups, each alphabetically.
func orderedGroups(groups []GroupSpec) []GroupSpec {
	out := make([]GroupSpec, len(groups))
	copy(out, groups)
	sort.SliceStable(out, func(i, j int) bool {
		rank := func(g GroupSpec) int {
			if g.Default {
				return 0
			}
			if !g.Isolated {
				return 1
			}
			return 2
		}
		ri, rj := rank(out[i]), rank(out[j])
		if ri != rj {
			return ri < rj
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// orderedToolsInGroup sorts tools placing default-profile tools first, then by name.
func orderedToolsInGroup(tools []ToolSpec) []ToolSpec {
	out := make([]ToolSpec, len(tools))
	copy(out, tools)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Default != out[j].Default {
			return out[i].Default
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// renderToolSection renders one tool's complete Markdown reference section.
func renderToolSection(b *strings.Builder, tl ToolSpec) {
	fmt.Fprintf(b, "### `%s`\n\n", tl.Name)
	fmt.Fprintf(b, "%s\n\n", tl.Description)
	fmt.Fprintf(b, "**Exemplo de pedido:** \"%s\"\n\n", tl.ExamplePrompt)

	groupLabel := "-"
	if tl.Group != "" {
		groupLabel = "`" + tl.Group + "`"
		if tl.Isolated {
			groupLabel += " (isolado)"
		}
	}
	fmt.Fprintf(b, "- **Grupo:** %s\n", groupLabel)
	fmt.Fprintf(b, "- **Ligada por padrão:** %s\n", formatYesNo(tl.Default))
	fmt.Fprintf(b, "- **Permissão:** `%s`\n", tl.Permission)
	fmt.Fprintf(b, "- **Confirmação:** %s\n", formatConfirmationLabel(tl.Confirmation))
	fmt.Fprintf(b, "- **Como ligar:** %s\n", formatEnableText(tl.Enable))
	if len(tl.Methods) > 0 {
		quoted := make([]string, 0, len(tl.Methods))
		for _, m := range tl.Methods {
			quoted = append(quoted, "`"+m+"`")
		}
		fmt.Fprintf(b, "- **Métodos do SDK:** %s\n", strings.Join(quoted, ", "))
	}
	b.WriteByte('\n')

	if tl.Confirmation.ExamplePreview != "" {
		b.WriteString("#### Exemplo de prévia de confirmação\n\n")
		b.WriteString("```text\n")
		b.WriteString(tl.Confirmation.ExamplePreview)
		if !strings.HasSuffix(tl.Confirmation.ExamplePreview, "\n") {
			b.WriteByte('\n')
		}
		b.WriteString("```\n\n")
	}

	b.WriteString("#### Parâmetros\n\n")
	renderParamsTable(b, tl.Params)

	b.WriteString("#### Retorno\n\n")
	fmt.Fprintf(b, "%s\n\n", tl.Returns.Description)
	if len(tl.Returns.Fields) > 0 {
		b.WriteString("| Campo | Tipo | Descrição |\n")
		b.WriteString("| --- | --- | --- |\n")
		for _, f := range tl.Returns.Fields {
			fmt.Fprintf(b, "| `%s` | `%s` | %s |\n",
				escapeTableCell(f.Name),
				escapeTableCell(f.Type),
				escapeTableCell(f.Description),
			)
		}
		b.WriteByte('\n')
	}

	if len(tl.Errors) > 0 {
		b.WriteString("#### Erros comuns\n\n")
		b.WriteString("| Código | Quando acontece |\n")
		b.WriteString("| --- | --- |\n")
		for _, e := range tl.Errors {
			fmt.Fprintf(b, "| `%s` | %s |\n",
				escapeTableCell(e.Code),
				escapeTableCell(e.Description),
			)
		}
		b.WriteByte('\n')
	}
}

// renderHeaderAndSummary writes the H1, description, Groups table, and grouped
// Table of Contents (default profile first). When splitBase is non-empty,
// summary links point to "<splitBase>/<group>.md#<anchor>".
func renderHeaderAndSummary(b *strings.Builder, doc Document, splitBase string) {
	fmt.Fprintf(b, "# %s\n\n", doc.Title)
	fmt.Fprintf(b, "%s\n\n", doc.Description)

	groups := orderedGroups(doc.Groups)
	hasIsolated := false
	for _, g := range groups {
		if g.Isolated {
			hasIsolated = true
			break
		}
	}

	if len(groups) > 0 {
		b.WriteString("## Grupos\n\n")
		if hasIsolated {
			b.WriteString("Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.\n\n")
		}
		if hasIsolated {
			b.WriteString("| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |\n")
			b.WriteString("| --- | --- | --- | --- | --- |\n")
		} else {
			b.WriteString("| Grupo | Perfil padrão | Como ligar | Descrição |\n")
			b.WriteString("| --- | --- | --- | --- |\n")
		}
		for _, g := range groups {
			if hasIsolated {
				fmt.Fprintf(b, "| `%s` | %s | %s | %s | %s |\n",
					escapeTableCell(g.Name),
					formatYesNo(g.Isolated),
					formatYesNo(g.Default),
					escapeTableCell(formatEnableText(g.Enable)),
					escapeTableCell(g.Description),
				)
			} else {
				fmt.Fprintf(b, "| `%s` | %s | %s | %s |\n",
					escapeTableCell(g.Name),
					formatYesNo(g.Default),
					escapeTableCell(formatEnableText(g.Enable)),
					escapeTableCell(g.Description),
				)
			}
		}
		b.WriteByte('\n')
	}

	toolsByGroup := make(map[string][]ToolSpec)
	var ungrouped []ToolSpec
	for _, tl := range doc.Tools {
		if tl.Group == "" {
			ungrouped = append(ungrouped, tl)
		} else {
			toolsByGroup[tl.Group] = append(toolsByGroup[tl.Group], tl)
		}
	}

	b.WriteString("## Sumário\n\n")
	linkFor := func(tl ToolSpec) string {
		anchor := mdAnchor(tl.Name)
		if splitBase != "" && tl.Group != "" {
			return fmt.Sprintf("%s/%s.md#%s", splitBase, mdAnchor(tl.Group), anchor)
		}
		return "#" + anchor
	}

	for _, g := range groups {
		gTools := orderedToolsInGroup(toolsByGroup[g.Name])
		heading := fmt.Sprintf("### `%s`", g.Name)
		if g.Default {
			heading += " (perfil padrão)"
		} else if g.Isolated {
			heading += " (isolado)"
		}
		fmt.Fprintf(b, "%s\n\n", heading)
		for _, tl := range gTools {
			fmt.Fprintf(b, "- [`%s`](%s): %s\n", tl.Name, linkFor(tl), shortDescription(tl.Description))
		}
		b.WriteByte('\n')
	}
	if len(ungrouped) > 0 {
		for _, tl := range orderedToolsInGroup(ungrouped) {
			fmt.Fprintf(b, "- [`%s`](%s): %s\n", tl.Name, linkFor(tl), shortDescription(tl.Description))
		}
		b.WriteByte('\n')
	}
}

// RenderMarkdown renders doc as clean, portable Portuguese Markdown without
// em-dashes, hiding all-empty parameter/group columns, grouping the table of
// contents by group with default-profile tools first.
func RenderMarkdown(doc Document) string {
	var b strings.Builder
	renderHeaderAndSummary(&b, doc, "")

	b.WriteString("## Ferramentas\n\n")
	groups := orderedGroups(doc.Groups)
	toolsByGroup := make(map[string][]ToolSpec)
	var ungrouped []ToolSpec
	for _, tl := range doc.Tools {
		if tl.Group == "" {
			ungrouped = append(ungrouped, tl)
		} else {
			toolsByGroup[tl.Group] = append(toolsByGroup[tl.Group], tl)
		}
	}
	for _, g := range groups {
		for _, tl := range orderedToolsInGroup(toolsByGroup[g.Name]) {
			renderToolSection(&b, tl)
		}
	}
	for _, tl := range orderedToolsInGroup(ungrouped) {
		renderToolSection(&b, tl)
	}
	return b.String()
}

// RenderMarkdownFiles renders doc as a single Markdown file ("") when it fits
// within maxBytes (default DefaultMaxPageBytes), or splits per-group tool
// details into "<group>.md" files referenced from the main index page.
func RenderMarkdownFiles(doc Document, maxBytes int, mdPath string) map[string]string {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxPageBytes
	}
	single := RenderMarkdown(doc)
	if len(single) <= maxBytes || len(doc.Groups) <= 1 {
		return map[string]string{"": single}
	}

	base := strings.TrimSuffix(filepath.Base(mdPath), filepath.Ext(mdPath))
	if base == "" || base == "." {
		base = "tools"
	}

	files := make(map[string]string, len(doc.Groups)+1)
	var index strings.Builder
	renderHeaderAndSummary(&index, doc, base)

	toolsByGroup := make(map[string][]ToolSpec)
	var ungrouped []ToolSpec
	for _, tl := range doc.Tools {
		if tl.Group == "" {
			ungrouped = append(ungrouped, tl)
		} else {
			toolsByGroup[tl.Group] = append(toolsByGroup[tl.Group], tl)
		}
	}
	if len(ungrouped) > 0 {
		index.WriteString("## Ferramentas\n\n")
		for _, tl := range orderedToolsInGroup(ungrouped) {
			renderToolSection(&index, tl)
		}
	}
	files[""] = index.String()

	for _, g := range orderedGroups(doc.Groups) {
		gTools := orderedToolsInGroup(toolsByGroup[g.Name])
		var gb strings.Builder
		fmt.Fprintf(&gb, "# %s: grupo `%s`\n\n", doc.Title, g.Name)
		fmt.Fprintf(&gb, "%s\n\n", g.Description)
		fmt.Fprintf(&gb, "- **Como ligar:** %s\n", formatEnableText(g.Enable))
		fmt.Fprintf(&gb, "- **Voltar ao índice:** [%s](../%s)\n\n", doc.Title, filepath.Base(mdPath))
		gb.WriteString("## Ferramentas\n\n")
		for _, tl := range gTools {
			renderToolSection(&gb, tl)
		}
		files[mdAnchor(g.Name)+".md"] = gb.String()
	}
	return files
}
