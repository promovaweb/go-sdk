package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func runLLMs(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("llms", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	root := fs.String("root", ".", "repository root directory")
	writeFile := fs.Bool("write", false, "write llms.txt to disk")
	outPath := fs.String("out", "", "custom output path when --write is set (default: <root>/llms.txt)")

	pos, err := parseInterspersed(fs, args, map[string]bool{"write": true})
	if err != nil {
		return fmt.Errorf("llms: %w", err)
	}
	if len(pos) > 0 {
		return fmt.Errorf("llms: unexpected argument %q", pos[0])
	}

	report, err := buildCatalogReport(*root)
	if err != nil {
		return fmt.Errorf("llms: %w", err)
	}

	content := renderLLMsTxt(report)

	if *writeFile {
		target := strings.TrimSpace(*outPath)
		if target == "" {
			target = filepath.Join(report.Root, "llms.txt")
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("llms: create parent dir for %q: %w", target, err)
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			return fmt.Errorf("llms: write %q: %w", target, err)
		}
		fmt.Fprintf(stdout, "wrote %s (%d modules)\n", target, report.Total)
		return nil
	}

	_, err = io.WriteString(stdout, content)
	return err
}

func renderLLMsTxt(report catalogReport) string {
	var b strings.Builder

	b.WriteString("# Promovaweb Go SDK\n\n")
	b.WriteString("> Monorepo multi-módulo em Go 1.27 para backends SaaS, agentes de IA, servidores MCP e conectores de APIs. Cada módulo possui seu próprio `go.mod` isolado (zero diretivas `replace`), biblioteca padrão pura sempre que possível e documentação pronta para humanos e agentes de IA.\n\n")

	b.WriteString("- GitHub: https://github.com/promovaweb/go-sdk\n")
	b.WriteString("- Skill oficial para agentes de IA: `npx skills add promovaweb/go-sdk`\n")
	b.WriteString("- Catálogo estruturado em JSON: https://raw.githubusercontent.com/promovaweb/go-sdk/main/catalog.json\n")
	b.WriteString("- Catálogo AST completo de API (tipos, campos, métodos, parâmetros e retornos): https://raw.githubusercontent.com/promovaweb/go-sdk/main/api-catalog.json\n")
	b.WriteString(fmt.Sprintf("- Total de módulos Go catalogados: %d\n\n", report.Total))

	b.WriteString("## Mapa de Intenções Rápido\n\n")
	intents := [][2]string{
		{"multi-tenancy, isolamento por tenant e contexto de organização", "`github.com/promovaweb/go-sdk/core/tenant` e `github.com/promovaweb/go-sdk/core/identity`"},
		{"autorização, papéis, permissões e RBAC/ABAC", "`github.com/promovaweb/go-sdk/core/authz`"},
		{"billing, planos, assinaturas, faturas e uso medido", "`github.com/promovaweb/go-sdk/modules/billing`"},
		{"pagamentos com Stripe ou Asaas (drivers de billing e conectores)", "`github.com/promovaweb/go-sdk/modules/billing/driver/stripe`, `github.com/promovaweb/go-sdk/modules/billing/driver/asaas`, `github.com/promovaweb/go-sdk/connectors/stripe` e `github.com/promovaweb/go-sdk/connectors/asaas`"},
		{"chat omnichannel, conversas e integração WhatsApp com Orkesio", "`github.com/promovaweb/go-sdk/modules/chat` e `github.com/promovaweb/go-sdk/connectors/orkesio`"},
		{"CRM, pipelines, contatos, negócios e atividades comerciais", "`github.com/promovaweb/go-sdk/modules/crm`"},
		{"tickets de suporte, filas, prioridades e SLA", "`github.com/promovaweb/go-sdk/modules/tickets`"},
		{"base de conhecimento, busca semântica e RAG", "`github.com/promovaweb/go-sdk/modules/knowledge` e `github.com/promovaweb/go-sdk/ai/filesearch/gemini`"},
		{"IA generativa, provedores LLM, mídia e orquestração de agentes", "`github.com/promovaweb/go-sdk/ai`, `github.com/promovaweb/go-sdk/ai/agents`, `github.com/promovaweb/go-sdk/ai/media`, `github.com/promovaweb/go-sdk/ai/provider/openai`, `github.com/promovaweb/go-sdk/ai/provider/openrouter`, `github.com/promovaweb/go-sdk/ai/provider/opencode` e `github.com/promovaweb/go-sdk/runtime/agentrun`"},
		{"webinars, sessões ao vivo, inscrições e presença", "`github.com/promovaweb/go-sdk/modules/webinars`"},
		{"agenda, disponibilidade, slots e agendamentos (calendar)", "`github.com/promovaweb/go-sdk/modules/calendar`"},
		{"comentários, threads e menções em recursos", "`github.com/promovaweb/go-sdk/modules/comments`"},
		{"biblioteca de mídia, uploads, coleções e conversões", "`github.com/promovaweb/go-sdk/modules/medialibrary`"},
		{"geração de PDF a partir de HTML/templates", "`github.com/promovaweb/go-sdk/infra/pdf`"},
		{"relatórios estruturados e exportação de dados", "`github.com/promovaweb/go-sdk/modules/reports`"},
		{"agendamento recorrente e cron distribuído (scheduler)", "`github.com/promovaweb/go-sdk/infra/scheduler`"},
		{"notificações multicanal (notify)", "`github.com/promovaweb/go-sdk/infra/notify`"},
		{"armazenamento de arquivos e objetos (storage)", "`github.com/promovaweb/go-sdk/infra/storage`"},
		{"filas assíncronas e processamento de jobs (queue/jobs)", "`github.com/promovaweb/go-sdk/infra/queue` e `github.com/promovaweb/go-sdk/infra/jobs`"},
		{"envio de e-mails transacionais (mail)", "`github.com/promovaweb/go-sdk/infra/mail`"},
		{"diretórios temporários seguros com limpeza automática (tempdir)", "`github.com/promovaweb/go-sdk/infra/tempdir`"},
		{"registro e execução de ferramentas para agentes (tools)", "`github.com/promovaweb/go-sdk/runtime/tools`"},
		{"geração de slugs URL-safe e normalização de texto", "`github.com/promovaweb/go-sdk/core/slug`"},
		{"exportar migrations SQL ou migrations PHP para Laravel 11/12", "`github.com/promovaweb/go-sdk/cmd/gosdk` (`gosdk migrations export --format laravel`)"},
		{"32 servidores MCP prontos (runtime + conectores)", "`github.com/promovaweb/go-sdk/runtime/mcp` e os adaptadores `github.com/promovaweb/go-sdk/connectors/<nome>/mcp`"},
	}
	for _, item := range intents {
		fmt.Fprintf(&b, "- Se você precisa de %s -> use %s\n", item[0], item[1])
	}
	b.WriteString("\n")

	sections := []struct {
		Family string
		Title  string
	}{
		{"core", "Core (`core/*`)"},
		{"runtime", "Runtime (`runtime/*`)"},
		{"infra", "Infra (`infra/*`)"},
		{"ai", "AI (`ai`, `ai/*`)"},
		{"modules", "Modules (`modules/*`)"},
		{"connectors", "Connectors & MCP (`connectors/*`)"},
		{"cmd", "CLI & Binaries (`cmd/*`)"},
		{"examples", "Examples (`examples`)"},
	}

	byFamily := make(map[string][]catalogEntry)
	for _, e := range report.Entries {
		byFamily[e.Family] = append(byFamily[e.Family], e)
	}

	for _, sec := range sections {
		entries := byFamily[sec.Family]
		if len(entries) == 0 {
			continue
		}
		fmt.Fprintf(&b, "## %s\n\n", sec.Title)
		for _, e := range entries {
			writeLLMsEntry(&b, e)
		}
		b.WriteString("\n")
	}

	if other := byFamily["other"]; len(other) > 0 {
		b.WriteString("## Outros módulos\n\n")
		for _, e := range other {
			writeLLMsEntry(&b, e)
		}
		b.WriteString("\n")
	}

	return b.String()
}

func writeLLMsEntry(b *strings.Builder, e catalogEntry) {
	summary := e.Summary
	if summary == "" {
		summary = fmt.Sprintf("Módulo %s (%s).", e.Path, e.Family)
	}

	var links []string
	if e.ReadmePath != "" {
		links = append(links,
			fmt.Sprintf("[README](%s/blob/main/%s)", githubRepoBase, e.ReadmePath),
			fmt.Sprintf("[Raw README](%s/%s)", githubRawBase, e.ReadmePath),
		)
	} else {
		links = append(links, fmt.Sprintf("[GitHub](%s/tree/main/%s)", githubRepoBase, e.Path))
	}
	if e.APIDocPath != "" {
		links = append(links, fmt.Sprintf("[API](%s/blob/main/%s)", githubRepoBase, e.APIDocPath))
	}
	if e.DocPath != "" {
		links = append(links, fmt.Sprintf("[Doc](%s/blob/main/%s)", githubRepoBase, e.DocPath))
	}
	if e.SkillRefPath != "" {
		links = append(links, fmt.Sprintf("[Skill Ref](%s/blob/main/%s)", githubRepoBase, e.SkillRefPath))
	}

	var badges []string
	if e.HasMCP {
		badges = append(badges, "MCP")
	}
	if e.HasMigrations {
		badges = append(badges, "Migrations")
	}
	badgeStr := ""
	if len(badges) > 0 {
		badgeStr = " [" + strings.Join(badges, ", ") + "]"
	}

	fmt.Fprintf(b, "- `%s`%s: %s — %s\n", e.ImportPath, badgeStr, summary, strings.Join(links, " | "))
}
