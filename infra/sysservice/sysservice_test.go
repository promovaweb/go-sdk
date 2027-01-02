package sysservice_test

import (
	"context"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/infra/sysservice"
)

func sampleSpec() sysservice.ServiceSpec {
	return sysservice.ServiceSpec{
		Name:          "com.promovaweb.agent",
		DisplayName:   "Promovaweb Agent",
		Description:   "Agente 100% nativo em Go",
		Executable:    "/usr/local/bin/promovaweb-agent",
		Args:          []string{"--config", "/etc/agent/config with spaces.toml"},
		WorkingDir:    "/var/lib/promovaweb-agent",
		Env:           map[string]string{"APP_ENV": "production", "API_URL": "https://example.com/?a=1&b=2"},
		UserScope:     true,
		RestartPolicy: sysservice.RestartAlways,
		RestartSec:    5,
		StdoutLog:     "/var/log/agent.out.log",
		StderrLog:     "/var/log/agent.err.log",
	}
}

func TestRenderSystemdUnit(t *testing.T) {
	unit, err := sysservice.RenderSystemdUnit(sampleSpec())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	checks := []string{
		"[Unit]",
		"Description=Agente 100%% nativo em Go",
		"[Service]",
		"Type=simple",
		`ExecStart=/usr/local/bin/promovaweb-agent --config "/etc/agent/config with spaces.toml"`,
		"WorkingDirectory=/var/lib/promovaweb-agent",
		`Environment=API_URL=https://example.com/?a=1&b=2`,
		`Environment=APP_ENV=production`,
		"Restart=always",
		"RestartSec=5",
		"StandardOutput=append:/var/log/agent.out.log",
		"StandardError=append:/var/log/agent.err.log",
		"[Install]",
		"WantedBy=default.target",
	}
	for _, want := range checks {
		if !strings.Contains(unit, want) {
			t.Errorf("unit missing %q:\n%s", want, unit)
		}
	}
}

func TestRenderSystemdUnitSystemScope(t *testing.T) {
	spec := sampleSpec()
	spec.UserScope = false
	spec.RestartPolicy = ""
	unit, err := sysservice.RenderSystemdUnit(spec)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(unit, "WantedBy=multi-user.target") {
		t.Errorf("expected multi-user.target for system scope:\n%s", unit)
	}
	if !strings.Contains(unit, "Restart=on-failure") {
		t.Errorf("expected default Restart=on-failure:\n%s", unit)
	}
}

func TestRenderLaunchdPlist(t *testing.T) {
	plist, err := sysservice.RenderLaunchdPlist(sampleSpec())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Verify well-formed XML.
	dec := xml.NewDecoder(strings.NewReader(plist))
	for {
		if _, err := dec.Token(); err != nil {
			if err.Error() == "EOF" {
				break
			}
			t.Fatalf("invalid XML in plist: %v\n%s", err, plist)
		}
	}
	if !strings.Contains(plist, "https://example.com/?a=1&amp;b=2") {
		t.Errorf("expected XML-escaped ampersand in plist:\n%s", plist)
	}
	if !strings.Contains(plist, "<key>ThrottleInterval</key>") {
		t.Errorf("expected ThrottleInterval in plist:\n%s", plist)
	}
	if !strings.Contains(plist, "<key>KeepAlive</key>\n\t<true/>") {
		t.Errorf("expected KeepAlive=true for RestartAlways:\n%s", plist)
	}
}

func TestRenderLaunchdPlistRestartPolicies(t *testing.T) {
	cases := []struct {
		policy sysservice.RestartPolicy
		want   string
	}{
		{sysservice.RestartOnFailure, "<key>SuccessfulExit</key>\n\t\t<false/>"},
		{sysservice.RestartNo, "<key>KeepAlive</key>\n\t<false/>"},
	}
	for _, tc := range cases {
		spec := sampleSpec()
		spec.RestartPolicy = tc.policy
		plist, err := sysservice.RenderLaunchdPlist(spec)
		if err != nil {
			t.Fatalf("policy %q: unexpected error: %v", tc.policy, err)
		}
		if !strings.Contains(plist, tc.want) {
			t.Errorf("policy %q: missing %q in:\n%s", tc.policy, tc.want, plist)
		}
	}
}

func TestValidationRejectsInvalidSpecs(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*sysservice.ServiceSpec)
		errIs  error
	}{
		{"empty name", func(s *sysservice.ServiceSpec) { s.Name = "" }, sysservice.ErrInvalidName},
		{"bad name chars", func(s *sysservice.ServiceSpec) { s.Name = "my/service" }, sysservice.ErrInvalidName},
		{"dotdot name", func(s *sysservice.ServiceSpec) { s.Name = "a..b" }, sysservice.ErrInvalidName},
		{"empty executable", func(s *sysservice.ServiceSpec) { s.Executable = "   " }, sysservice.ErrInvalidSpec},
		{"newline in description", func(s *sysservice.ServiceSpec) { s.Description = "ok\nExecStart=/bin/sh" }, sysservice.ErrInvalidSpec},
		{"newline in arg", func(s *sysservice.ServiceSpec) { s.Args = []string{"ok\nbad"} }, sysservice.ErrInvalidSpec},
		{"invalid env key", func(s *sysservice.ServiceSpec) { s.Env = map[string]string{"BAD-KEY": "1"} }, sysservice.ErrInvalidSpec},
		{"newline in env value", func(s *sysservice.ServiceSpec) { s.Env = map[string]string{"GOOD": "a\nb"} }, sysservice.ErrInvalidSpec},
		{"negative restart sec", func(s *sysservice.ServiceSpec) { s.RestartSec = -1 }, sysservice.ErrInvalidSpec},
		{"invalid restart policy", func(s *sysservice.ServiceSpec) { s.RestartPolicy = "sometimes" }, sysservice.ErrInvalidSpec},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spec := sampleSpec()
			tc.mutate(&spec)
			if err := spec.Validate(); !errors.Is(err, tc.errIs) {
				t.Fatalf("got err=%v, want %v", err, tc.errIs)
			}
			if _, err := sysservice.RenderSystemdUnit(spec); !errors.Is(err, tc.errIs) {
				t.Fatalf("RenderSystemdUnit got err=%v, want %v", err, tc.errIs)
			}
			if _, err := sysservice.RenderLaunchdPlist(spec); !errors.Is(err, tc.errIs) {
				t.Fatalf("RenderLaunchdPlist got err=%v, want %v", err, tc.errIs)
			}
		})
	}
}

func TestManagerLinuxLifecycle(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	runner := sysservice.NewFakeRunner(func(_ context.Context, name string, args ...string) ([]byte, error) {
		if name == "systemctl" && len(args) > 1 && args[1] == "show" {
			return []byte("ActiveState=active\nUnitFileState=enabled\nMainPID=4242\n"), nil
		}
		return nil, nil
	})
	mgr := sysservice.NewManager(
		sysservice.WithPlatform(sysservice.PlatformLinux),
		sysservice.WithRunner(runner),
		sysservice.WithUnitDir(dir),
	)
	spec := sampleSpec()
	if err := mgr.Install(ctx, spec); err != nil {
		t.Fatalf("Install: %v", err)
	}
	unitPath, err := mgr.UnitPath(spec.Name)
	if err != nil {
		t.Fatalf("UnitPath: %v", err)
	}
	if _, err := os.Stat(unitPath); err != nil {
		t.Fatalf("expected unit file at %s: %v", unitPath, err)
	}
	if err := mgr.Start(ctx, spec.Name, true); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := mgr.Restart(ctx, spec.Name, true); err != nil {
		t.Fatalf("Restart: %v", err)
	}
	status, err := mgr.Status(ctx, spec.Name, true)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !status.Installed || !status.Running || !status.Enabled || status.PID != 4242 {
		t.Fatalf("unexpected status: %+v", status)
	}
	if err := mgr.Stop(ctx, spec.Name, true); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if err := mgr.Uninstall(ctx, spec.Name, true); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if _, err := os.Stat(unitPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected unit file removed, got err=%v", err)
	}
}

func TestManagerDarwinLifecycle(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	runner := sysservice.NewFakeRunner(func(_ context.Context, name string, args ...string) ([]byte, error) {
		if name == "launchctl" && len(args) > 0 && args[0] == "list" {
			return []byte("{\n\t\"Label\" = \"com.promovaweb.agent\";\n\t\"PID\" = 9001;\n};\n"), nil
		}
		return nil, nil
	})
	mgr := sysservice.NewManager(
		sysservice.WithPlatform(sysservice.PlatformDarwin),
		sysservice.WithRunner(runner),
		sysservice.WithUnitDir(dir),
	)
	spec := sampleSpec()
	if err := mgr.Install(ctx, spec); err != nil {
		t.Fatalf("Install: %v", err)
	}
	unitPath := filepath.Join(dir, spec.Name+".plist")
	if _, err := os.Stat(unitPath); err != nil {
		t.Fatalf("expected plist file at %s: %v", unitPath, err)
	}
	if err := mgr.Start(ctx, spec.Name, true); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := mgr.Restart(ctx, spec.Name, true); err != nil {
		t.Fatalf("Restart: %v", err)
	}
	status, err := mgr.Status(ctx, spec.Name, true)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !status.Installed || !status.Running || !status.Enabled || status.PID != 9001 {
		t.Fatalf("unexpected darwin status: %+v", status)
	}
	if err := mgr.Stop(ctx, spec.Name, true); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if err := mgr.Uninstall(ctx, spec.Name, true); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if _, err := os.Stat(unitPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected plist removed, got err=%v", err)
	}
}

func TestManagerDryRun(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	runner := sysservice.NewFakeRunner(nil)
	mgr := sysservice.NewManager(
		sysservice.WithPlatform(sysservice.PlatformLinux),
		sysservice.WithRunner(runner),
		sysservice.WithUnitDir(dir),
		sysservice.WithDryRun(true),
	)
	spec := sampleSpec()
	if err := mgr.Install(ctx, spec); err != nil {
		t.Fatalf("Install dry-run: %v", err)
	}
	if err := mgr.Start(ctx, spec.Name, true); err != nil {
		t.Fatalf("Start dry-run: %v", err)
	}
	if err := mgr.Stop(ctx, spec.Name, true); err != nil {
		t.Fatalf("Stop dry-run: %v", err)
	}
	if err := mgr.Restart(ctx, spec.Name, true); err != nil {
		t.Fatalf("Restart dry-run: %v", err)
	}
	if _, err := mgr.Status(ctx, spec.Name, true); err != nil {
		t.Fatalf("Status dry-run: %v", err)
	}
	if err := mgr.Uninstall(ctx, spec.Name, true); err != nil {
		t.Fatalf("Uninstall dry-run: %v", err)
	}
	if got := len(runner.Calls()); got != 0 {
		t.Fatalf("expected 0 runner calls in dry-run, got %d", got)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected empty dir in dry-run, got %d entries", len(entries))
	}
}

func TestFakeRunnerConcurrency(t *testing.T) {
	runner := sysservice.NewFakeRunner(nil)
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = runner.Run(ctx, "systemctl", "status", "demo")
			_ = runner.Calls()
		}()
	}
	wg.Wait()
	if got := len(runner.Calls()); got != 20 {
		t.Fatalf("expected 20 recorded calls, got %d", got)
	}
	runner.Reset()
	if got := len(runner.Calls()); got != 0 {
		t.Fatalf("expected 0 recorded calls after Reset, got %d", got)
	}
}
