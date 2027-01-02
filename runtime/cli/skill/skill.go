// Package skill serves embedded documentation (--skill) and generates
// the Markdown command reference directly from the CLI registry.
package skill

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"sync"

	"github.com/promovaweb/go-sdk/runtime/cli"
)

// Topics lists all topics accepted by --skill <topic> and the `skill` command.
var Topics = []string{"cli", "tui", "mcp", "web", "config", "exit-codes", "reference"}

var (
	docsMu     sync.RWMutex
	embeddedFS fs.FS
)

// SetEmbeddedDocs registers the embedded docs/ filesystem.
func SetEmbeddedDocs(docsFS fs.FS) {
	docsMu.Lock()
	defer docsMu.Unlock()
	embeddedFS = docsFS
}

func readDoc(docsFS fs.FS, name, fallback string) string {
	if docsFS == nil {
		docsMu.RLock()
		docsFS = embeddedFS
		docsMu.RUnlock()
	}
	if docsFS != nil {
		if data, err := fs.ReadFile(docsFS, "docs/"+name); err == nil {
			return string(data)
		}
		if data, err := fs.ReadFile(docsFS, name); err == nil {
			return string(data)
		}
	}
	return fallback
}

func substitute(m cli.Manifest, text string) string {
	r := strings.NewReplacer(
		"{{bin}}", m.Bin,
		"{{title}}", m.Title,
		"{{version}}", m.Version,
		"{{BIN}}", m.EnvPrefix,
	)
	return r.Replace(text)
}

func optionAsMarkdown(o cli.OptionDefinition) string {
	names := make([]string, 0, len(o.Aliases)+1)
	for _, a := range o.Aliases {
		names = append(names, "`"+a+"`")
	}
	names = append(names, "`"+o.Name+"`")

	arg := ""
	values := ""
	if o.Argument != nil {
		if o.Argument.Optional {
			arg = " `[" + o.Argument.Name + "]`"
		} else {
			arg = " `<" + o.Argument.Name + ">`"
		}
		if len(o.Argument.Values) > 0 {
			values = " Values: " + strings.Join(o.Argument.Values, ", ") + "."
		}
	}
	return fmt.Sprintf("- %s%s: %s%s", strings.Join(names, ", "), arg, o.Description, values)
}

// CommandReference generates the Markdown command reference from the registry
// using the default manifest.
func CommandReference(root *cli.Command) string {
	return CommandReferenceFor(cli.GetManifest(), root)
}

// CommandReferenceFor generates the Markdown command reference from the
// registry using the given manifest.
func CommandReferenceFor(m cli.Manifest, root *cli.Command) string {
	lines := []string{"## Reference generated from the command registry", "", "### Global options", ""}
	for _, o := range cli.GlobalOptions() {
		if !o.Hidden {
			lines = append(lines, optionAsMarkdown(o))
		}
	}
	lines = append(lines, "")

	var visit func(c *cli.Command, path []string)
	visit = func(c *cli.Command, path []string) {
		if c.Hidden {
			return
		}
		full := append([]string{m.Bin}, path...)
		lines = append(lines, fmt.Sprintf("### `%s`", strings.Join(full, " ")), "", c.Description, "")
		if c.LongDescription != "" {
			lines = append(lines, strings.ReplaceAll(c.LongDescription, "\n", " "), "")
		}
		if len(c.Arguments) > 0 {
			lines = append(lines, "Arguments:", "")
			for _, a := range c.Arguments {
				mark := "[" + a.Name + "]"
				if a.Required {
					mark = "<" + a.Name + ">"
				}
				vals := ""
				if len(a.Values) > 0 {
					vals = " Values: " + strings.Join(a.Values, ", ") + "."
				}
				lines = append(lines, fmt.Sprintf("- `%s`: %s%s", mark, a.Description, vals))
			}
			lines = append(lines, "")
		}
		var visOpts []cli.OptionDefinition
		for _, o := range c.Options {
			if !o.Hidden {
				visOpts = append(visOpts, o)
			}
		}
		if len(visOpts) > 0 {
			lines = append(lines, "Options:", "")
			for _, o := range visOpts {
				lines = append(lines, optionAsMarkdown(o))
			}
			lines = append(lines, "")
		}
		if len(c.ExitCodes) > 0 {
			var names []string
			for _, d := range cli.ExitCodeDescriptions() {
				if slices.Contains(c.ExitCodes, d.Code) {
					names = append(names, fmt.Sprintf("%d (%s)", d.Code, d.Name))
				}
			}
			if len(names) > 0 {
				lines = append(lines, fmt.Sprintf("Exit codes besides 0, 1 and 2: %s.", strings.Join(names, ", ")), "")
			}
		}
		if c.Interactive {
			lines = append(lines, "Requires an interactive terminal or `--stdin`/`--yes` as applicable.", "")
		}
		if len(c.Examples) > 0 {
			lines = append(lines, "Examples:", "", "```bash")
			lines = append(lines, c.Examples...)
			lines = append(lines, "```", "")
		}
		for _, sub := range c.Subcommands {
			nextPath := append(append([]string(nil), path...), sub.Name)
			visit(sub, nextPath)
		}
	}

	for _, sub := range root.Subcommands {
		visit(sub, []string{sub.Name})
	}
	return strings.Join(lines, "\n")
}

// SkillText returns the requested documentation section or the complete embedded documentation.
func SkillText(root *cli.Command, topic string) (string, error) {
	return SkillTextFor(cli.GetManifest(), nil, root, topic)
}

// SkillTextFor returns the requested documentation section using an explicit manifest and docs FS.
func SkillTextFor(m cli.Manifest, docsFS fs.FS, root *cli.Command, topic string) (string, error) {
	sections := map[string]func() string{
		"reference": func() string { return CommandReferenceFor(m, root) },
		"cli": func() string {
			return strings.TrimRight(substitute(m, readDoc(docsFS, "cli.md", "# CLI")), "\n") + "\n\n" + CommandReferenceFor(m, root)
		},
		"tui": func() string {
			return substitute(m, readDoc(docsFS, "tui.md", "# TUI\n\nTerminal user interface for {{title}}."))
		},
		"web": func() string {
			return substitute(m, readDoc(docsFS, "web.md", "# Web mode"))
		},
		"mcp": func() string {
			return substitute(m, readDoc(docsFS, "mcp.md", "# MCP\n\nModel Context Protocol server over stdio for {{title}}."))
		},
		"config": func() string {
			return substitute(m, readDoc(docsFS, "configuration.md", "# Configuration and credentials"))
		},
		"exit-codes": func() string {
			return substitute(m, readDoc(docsFS, "exit-codes.md", "# Exit codes"))
		},
	}

	if topic != "" {
		fn, ok := sections[topic]
		if !ok {
			return "", cli.ErrUsage(
				fmt.Sprintf("Unknown topic: %s. Accepted: %s.", topic, strings.Join(Topics, ", ")),
				map[string]any{"topic": topic, "accepted": Topics},
			)
		}
		return strings.TrimRight(fn(), " \t\r\n"), nil
	}

	header := fmt.Sprintf("<!-- Embedded documentation of %s v%s. Generated by %q. -->\n\n%s",
		m.Bin, m.Version, m.Bin+" --skill", strings.TrimRight(substitute(m, readDoc(docsFS, "README.md", "# "+m.Title)), "\n"))

	parts := []string{header}
	for _, t := range Topics {
		if t == "reference" {
			continue
		}
		parts = append(parts, strings.TrimRight(sections[t](), "\n"))
	}
	return strings.TrimRight(strings.Join(parts, "\n\n---\n\n"), " \t\r\n"), nil
}
