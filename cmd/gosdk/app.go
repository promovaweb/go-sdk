package main

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

// Version is the current release version of the gosdk CLI.
const Version = "v0.6.0"

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}

	cmd := args[0]
	rest := args[1:]

	var err error
	switch cmd {
	case "version", "-v", "--version":
		_, err = fmt.Fprintln(stdout, Version)
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	case "catalog":
		err = runCatalog(rest, stdout)
	case "apidoc":
		err = runAPIDoc(rest, stdout)
	case "llms":
		err = runLLMs(rest, stdout)
	case "spec":
		err = runSpec(rest, stdout)
	case "scaffold":
		err = runScaffold(rest, stdout)
	case "check":
		err = runCheck(rest, stdout)
	case "migrations":
		err = runMigrations(rest, stdout)
	default:
		err = fmt.Errorf("unknown command %q (run 'gosdk help' for usage)", cmd)
	}

	if err != nil {
		fmt.Fprintf(stderr, "gosdk: %v\n", err)
		return 1
	}
	return 0
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, `gosdk %s - Promovaweb Go SDK monorepo CLI

Usage:
  gosdk <command> [arguments]

Commands:
  version                                         Print CLI version
  catalog [--root <dir>] [--json] [--write]       List or write monorepo catalog.json (and api-catalog.json with --write)
  apidoc [--root <dir>] [--write] [--out-catalog <file>]
                                                  Generate per-module API.md and api-catalog.json via stdlib AST
  llms [--root <dir>] [--write] [--out <file>]    Generate canonical llms.txt for AI agents
  spec <list|new|status|check> [flags]            Manage SDKSPEC.md and sdkspec/ files
  scaffold <connector|module> <name> [--root dir] Generate a new stdlib-only skeleton
  check [--root <dir>]                            Validate go.mod isolation, Go version, README.md, catalog.json, and llms.txt
  migrations <list|export> [flags]                List and export module SQL/Laravel migrations
  help                                            Show this help message
`, Version)
}

// parseInterspersed parses flags even when positional arguments appear before
// or between flags. Boolean flags are identified by boolFlags so their next
// token is not consumed as a flag value.
func parseInterspersed(fs *flag.FlagSet, args []string, boolFlags map[string]bool) ([]string, error) {
	var flagArgs []string
	var posArgs []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			posArgs = append(posArgs, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flagArgs = append(flagArgs, arg)
			name := strings.TrimLeft(arg, "-")
			if strings.Contains(name, "=") {
				continue
			}
			if boolFlags[name] {
				continue
			}
			if i+1 < len(args) {
				i++
				flagArgs = append(flagArgs, args[i])
			}
		} else {
			posArgs = append(posArgs, arg)
		}
	}

	if err := fs.Parse(flagArgs); err != nil {
		return nil, err
	}
	return append(posArgs, fs.Args()...), nil
}
