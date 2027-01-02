// Tests for embedded skill documentation and generated command reference.
package skill_test

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/promovaweb/go-sdk/runtime/cli"
	"github.com/promovaweb/go-sdk/runtime/cli/skill"
)

func skillDemoRoot() *cli.Command {
	return &cli.Command{
		Name:        "demo",
		Description: "Demo CLI",
		Subcommands: []*cli.Command{
			{
				Name:        "ping",
				Description: "Ping server",
				Arguments: []cli.ArgumentDefinition{
					{Name: "host", Description: "Target host", Required: true},
				},
				ExitCodes: []cli.ExitCode{cli.ExitNetworkOrAPI},
				Examples:  []string{"demo ping example.com"},
			},
		},
	}
}

func TestReferenceTopicAndEmbeddedDocs(t *testing.T) {
	root := skillDemoRoot()
	if !slices.Contains(skill.Topics, "reference") {
		t.Fatalf("expected skill.Topics to contain 'reference'")
	}

	m := cli.Manifest{
		Bin:       "demo",
		Title:     "Demo CLI",
		Version:   "0.2.0",
		EnvPrefix: "DEMO",
	}
	docs := fstest.MapFS{
		"docs/README.md": {Data: []byte("# {{title}} ({{bin}} v{{version}})")},
		"docs/cli.md":    {Data: []byte("# CLI for {{bin}} ({{BIN}})")},
	}

	got, err := skill.SkillTextFor(m, docs, root, "reference")
	if err != nil {
		t.Fatalf("SkillTextFor(reference): %v", err)
	}
	want := strings.TrimRight(skill.CommandReferenceFor(m, root), " \t\r\n")
	if got != want {
		t.Fatalf("SkillTextFor(reference) did not match CommandReferenceFor")
	}
	if !strings.Contains(got, "### `demo ping`") || !strings.Contains(got, "5 (NETWORK_OR_API)") {
		t.Fatalf("reference missing expected command details:\n%s", got)
	}

	full, err := skill.SkillTextFor(m, docs, root, "")
	if err != nil {
		t.Fatalf("SkillTextFor(all): %v", err)
	}
	if !strings.Contains(full, "# Demo CLI (demo v0.2.0)") || !strings.Contains(full, "# CLI for demo (DEMO)") {
		t.Fatalf("template substitution failed:\n%s", full)
	}
	if parts := strings.Split(full, "## Reference generated from the command registry"); len(parts) != 2 {
		t.Fatalf("expected generated reference section exactly once, got %d parts", len(parts))
	}

	if _, err := skill.SkillTextFor(m, docs, root, "unknown"); err == nil {
		t.Fatalf("expected error for unknown topic")
	} else if appErr := cli.AsError(err); appErr == nil || appErr.Code != cli.ExitUsage {
		t.Fatalf("expected ExitUsage for unknown topic, got %v", err)
	}
}
