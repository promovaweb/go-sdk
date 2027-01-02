// CLI execution engine.
//
// Run mounts the Cobra command tree from the registry, parses argv, handles
// global options (--help, --version, --skill, --opencli, --json, --no-color),
// runs the resolved command and formats text or --json output without calling
// os.Exit.
package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// IO bundles streams used by Run and RunCLIWithIO for production or tests.
type IO struct {
	Stdin  *os.File
	Stdout io.Writer
	Stderr io.Writer
}

// DefaultIO returns the standard process streams.
func DefaultIO() IO {
	return IO{
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}
}

// SkillProvider resolves embedded documentation text for --skill [topic].
type SkillProvider func(root *Command, topic string) (string, error)

// RunOptions configures a single CLI execution.
type RunOptions struct {
	// Manifest overrides the default manifest for this run.
	Manifest *Manifest
	// IO overrides standard streams. Zero-value fields fall back to os.Stdin/Stdout/Stderr.
	IO IO
	// Skill resolves --skill [topic] documentation.
	Skill SkillProvider
	// PrefersJSON optionally returns true when default output should be JSON even without --json.
	PrefersJSON func() bool
}

type successEnvelope struct {
	OK      bool   `json:"ok"`
	Command string `json:"command"`
	Data    any    `json:"data"`
}

type errorEnvelope struct {
	OK      bool      `json:"ok"`
	Command string    `json:"command"`
	Error   ErrorJSON `json:"error"`
}

func writeLine(w io.Writer, text string) {
	if text == "" || w == nil {
		return
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	_, _ = io.WriteString(w, text)
}

// PrintJSON writes the stable JSON success envelope to w.
func PrintJSON(w io.Writer, command string, data any) {
	out, err := MarshalJSONIndent(successEnvelope{
		OK:      true,
		Command: command,
		Data:    data,
	})
	if err != nil {
		return
	}
	writeLine(w, out)
}

// PrintErrorJSON writes the stable JSON error envelope to w.
func PrintErrorJSON(w io.Writer, command string, err *Error) {
	out, marshalErr := MarshalJSONIndent(errorEnvelope{
		OK:      false,
		Command: command,
		Error:   err.ToJSON(),
	})
	if marshalErr != nil {
		return
	}
	writeLine(w, out)
}

// RunCLI executes the CLI using standard process streams and returns the exit code.
func RunCLI(root *Command, argv []string, skillFn SkillProvider) ExitCode {
	return Run(root, argv, RunOptions{
		IO:    DefaultIO(),
		Skill: skillFn,
	})
}

// RunCLIWithIO executes the CLI using explicit IO streams and returns the exit code.
func RunCLIWithIO(root *Command, argv []string, skillFn SkillProvider, streams IO) ExitCode {
	return Run(root, argv, RunOptions{
		IO:    streams,
		Skill: skillFn,
	})
}

func hasJSONFlagBeforeDash(argv []string) bool {
	for _, tok := range argv {
		if tok == "--" {
			return false
		}
		if tok == "--json" {
			return true
		}
	}
	return false
}

// Run executes the CLI with explicit options and returns the exit code.
func Run(root *Command, argv []string, opts RunOptions) ExitCode {
	streams := opts.IO
	if streams.Stdin == nil {
		streams.Stdin = os.Stdin
	}
	if streams.Stdout == nil {
		streams.Stdout = os.Stdout
	}
	if streams.Stderr == nil {
		streams.Stderr = os.Stderr
	}

	prefersJSON := func() bool {
		if opts.PrefersJSON != nil {
			return opts.PrefersJSON()
		}
		return false
	}

	m := resolveManifest(opts.Manifest, root)
	jsonMode := hasJSONFlagBeforeDash(argv) || prefersJSON()
	commandName := m.Bin

	// Reset forcedColors after each run so in-process tests remain isolated.
	defer ForceColors(nil)

	// Mount the Cobra command tree from the registry.
	cobraRoot := BuildCobraTree(root)

	handleErr := func(err error) ExitCode {
		appErr := AsError(err)
		if appErr == nil {
			appErr = NewError(ExitGenericError, err.Error())
		}
		if jsonMode {
			PrintErrorJSON(streams.Stdout, commandName, appErr)
		} else {
			writeLine(
				streams.Stderr,
				fmt.Sprintf("%s %s %s", Color.Error("error"), appErr.Message, Color.Dim(fmt.Sprintf("[%d %s]", appErr.Code, ExitCodeName(appErr.Code)))),
			)
			if appErr.Code == ExitUsage {
				writeLine(streams.Stderr, Color.Dim(fmt.Sprintf("Use %q.", commandName+" --help")))
			}
		}
		return appErr.Code
	}

	parsed, err := Parse(root, argv)
	if err != nil {
		return handleErr(err)
	}

	if len(parsed.Path) > 0 {
		commandName = m.Bin + " " + strings.Join(parsed.Path, " ")
	}
	if parsed.Options.Bool("json") {
		jsonMode = true
	} else if !parsed.Options.Has("json") {
		jsonMode = prefersJSON()
	}
	// The stdio MCP server owns stdout exclusively for JSON-RPC frames.
	if len(parsed.Path) == 1 && parsed.Path[0] == "mcp" && !parsed.Options.Bool("list") &&
		!parsed.Options.Bool("help") && !parsed.Options.Bool("version") && !parsed.Options.Has("skill") && !parsed.Options.Bool("opencli") {
		jsonMode = false
	}
	if parsed.Options.Bool("no-color") {
		f := false
		ForceColors(&f)
	}

	if parsed.Options.Bool("version") {
		if jsonMode {
			PrintJSON(streams.Stdout, commandName, map[string]any{
				"bin":     m.Bin,
				"version": m.Version,
			})
		} else {
			writeLine(streams.Stdout, fmt.Sprintf("%s %s", m.Bin, m.Version))
		}
		return ExitSuccess
	}

	if parsed.Options.Bool("opencli") {
		doc := GenerateOpenCLIFor(m, root)
		out, marshalErr := MarshalJSONIndent(doc)
		if marshalErr != nil {
			return handleErr(marshalErr)
		}
		writeLine(streams.Stdout, out)
		return ExitSuccess
	}

	if parsed.Options.Has("skill") {
		topic := parsed.Options.String("skill")
		if opts.Skill == nil {
			return handleErr(ErrConfig("Embedded documentation provider is not configured."))
		}
		text, skillErr := opts.Skill(root, topic)
		if skillErr != nil {
			return handleErr(skillErr)
		}
		if jsonMode {
			topicLabel := topic
			if topicLabel == "" {
				topicLabel = "all"
			}
			PrintJSON(streams.Stdout, commandName, map[string]any{
				"topic":    topicLabel,
				"markdown": text,
			})
		} else {
			writeLine(streams.Stdout, text)
		}
		return ExitSuccess
	}

	if parsed.Options.Bool("help") || parsed.Command.Run == nil {
		help := RenderHelpFor(m, root, parsed.Path, parsed.Command)
		if jsonMode {
			PrintJSON(streams.Stdout, commandName, map[string]any{
				"help": StripANSI(help),
			})
		} else {
			writeLine(streams.Stdout, help)
		}
		if parsed.Options.Bool("help") {
			return ExitSuccess
		}
		return ExitUsage
	}

	// Dispatch through the Cobra command tree matching parsed.Path.
	targetCobra := cobraRoot
	for _, seg := range parsed.Path {
		if found, _, findErr := targetCobra.Find([]string{seg}); findErr == nil && found != nil {
			targetCobra = found
		}
	}

	var result Result
	targetCobra.RunE = func(_ *cobra.Command, _ []string) error {
		outFile, _ := streams.Stdout.(*os.File)
		ctx := &Context{
			Args:        parsed.Args,
			Options:     parsed.Options,
			JSON:        jsonMode,
			Path:        parsed.Path,
			Stdout:      func(s string) { writeLine(streams.Stdout, s) },
			Stderr:      func(s string) { writeLine(streams.Stderr, s) },
			Stdin:       streams.Stdin,
			StderrRaw:   streams.Stderr,
			Interactive: IsTTY(streams.Stdin) && IsTTY(outFile),
		}
		var runErr error
		result, runErr = parsed.Command.Run(ctx)
		return runErr
	}
	cobraRoot.SetArgs(parsed.Path)
	if err := cobraRoot.Execute(); err != nil {
		return handleErr(err)
	}

	if !result.SuppressOutput {
		if jsonMode {
			PrintJSON(streams.Stdout, commandName, result.Data)
		} else {
			writeLine(streams.Stdout, result.RenderText())
		}
	}
	return result.Code
}
