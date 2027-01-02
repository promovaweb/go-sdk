// Tests for CLI execution, JSON envelopes, OpenCLI, help, skill and input helpers.
package cli_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/runtime/cli"
)

func testManifest() *cli.Manifest {
	return &cli.Manifest{
		Bin:         "demo",
		Title:       "Demo CLI",
		Version:     "1.2.3",
		Description: "A demo command-line tool.",
		Author:      "PromovaWeb",
		Site:        "https://promovaweb.com",
		License:     "MIT",
	}
}

func TestRunJSONSuccessEnvelope(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := cli.Run(sampleRoot(), []string{"config", "get", "theme", "--json"}, cli.RunOptions{
		Manifest: testManifest(),
		IO:       cli.IO{Stdout: &stdout, Stderr: &stderr},
	})
	if code != cli.ExitSuccess {
		t.Fatalf("exit code = %d, want %d; stderr=%s", code, cli.ExitSuccess, stderr.String())
	}
	var env struct {
		OK      bool           `json:"ok"`
		Command string         `json:"command"`
		Data    map[string]any `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, stdout.String())
	}
	if !env.OK || env.Command != "demo config get" || env.Data["key"] != "theme" {
		t.Fatalf("unexpected envelope: %+v", env)
	}
}

func TestRunJSONErrorEnvelope(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := cli.Run(sampleRoot(), []string{"fail", "--json"}, cli.RunOptions{
		Manifest: testManifest(),
		IO:       cli.IO{Stdout: &stdout, Stderr: &stderr},
	})
	if code != cli.ExitNotFound {
		t.Fatalf("exit code = %d, want %d", code, cli.ExitNotFound)
	}
	var env struct {
		OK      bool          `json:"ok"`
		Command string        `json:"command"`
		Error   cli.ErrorJSON `json:"error"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, stdout.String())
	}
	if env.OK || env.Command != "demo fail" || env.Error.Code != cli.ExitNotFound || env.Error.Name != "NOT_FOUND" || env.Error.Details["id"] != "42" {
		t.Fatalf("unexpected error envelope: %+v", env)
	}
}

func TestRunVersionHelpOpenCLIAndSkill(t *testing.T) {
	root := sampleRoot()
	m := testManifest()

	// --version
	var stdout, stderr bytes.Buffer
	code := cli.Run(root, []string{"--version"}, cli.RunOptions{
		Manifest: m,
		IO:       cli.IO{Stdout: &stdout, Stderr: &stderr},
	})
	if code != cli.ExitSuccess || strings.TrimSpace(stdout.String()) != "demo 1.2.3" {
		t.Fatalf("--version: code=%d out=%q", code, stdout.String())
	}

	// --help
	stdout.Reset()
	code = cli.Run(root, []string{"config", "--help"}, cli.RunOptions{
		Manifest: m,
		IO:       cli.IO{Stdout: &stdout, Stderr: &stderr},
	})
	if code != cli.ExitSuccess || !strings.Contains(stdout.String(), "demo config") {
		t.Fatalf("--help: code=%d out=%q", code, stdout.String())
	}

	// --opencli
	stdout.Reset()
	code = cli.Run(root, []string{"--opencli"}, cli.RunOptions{
		Manifest: m,
		IO:       cli.IO{Stdout: &stdout, Stderr: &stderr},
	})
	if code != cli.ExitSuccess {
		t.Fatalf("--opencli: code=%d", code)
	}
	var doc cli.OpenCLIDocument
	if err := json.Unmarshal(stdout.Bytes(), &doc); err != nil {
		t.Fatalf("--opencli invalid json: %v", err)
	}
	if doc.OpenCLI != "0.1" || doc.Info.Title != "Demo CLI" || doc.Command.Name != "demo" {
		t.Fatalf("unexpected OpenCLI document: %+v", doc)
	}

	// --skill
	stdout.Reset()
	code = cli.Run(root, []string{"--skill", "cli", "--json"}, cli.RunOptions{
		Manifest: m,
		IO:       cli.IO{Stdout: &stdout, Stderr: &stderr},
		Skill: func(_ *cli.Command, topic string) (string, error) {
			return "# Docs for " + topic, nil
		},
	})
	if code != cli.ExitSuccess || !strings.Contains(stdout.String(), `"topic": "cli"`) {
		t.Fatalf("--skill: code=%d out=%q", code, stdout.String())
	}
}

func TestInputHelpers(t *testing.T) {
	if got := cli.FirstLine("secret\r\nsecond"); got != "secret" {
		t.Fatalf("FirstLine = %q, want secret", got)
	}
	called := false
	unreg := cli.OnInterrupt(func() { called = true })
	unreg()
	cli.RunInterruptCleanups()
	if called {
		t.Fatalf("unregistered cleanup should not run")
	}
	cli.OnInterrupt(func() { called = true })
	cli.RunInterruptCleanups()
	if !called {
		t.Fatalf("registered cleanup should run")
	}
	if !cli.Confirm("Proceed?", true, nil, nil) {
		t.Fatalf("Confirm off TTY should return fallback=true")
	}
}
