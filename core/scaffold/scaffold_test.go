package scaffold

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"testing/fstest"
	"text/template"
)

func TestCasingHelpers(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in     string
		lower  string
		upper  string
		slug   string
		snake  string
		camel  string
		pascal string
	}{
		{
			in:     "Hello World",
			lower:  "hello world",
			upper:  "HELLO WORLD",
			slug:   "hello-world",
			snake:  "hello_world",
			camel:  "helloWorld",
			pascal: "HelloWorld",
		},
		{
			in:     "HTTPServer_config-v2",
			lower:  "httpserver_config-v2",
			upper:  "HTTPSERVER_CONFIG-V2",
			slug:   "http-server-config-v2",
			snake:  "http_server_config_v2",
			camel:  "httpServerConfigV2",
			pascal: "HttpServerConfigV2",
		},
		{
			in:     "myService",
			lower:  "myservice",
			upper:  "MYSERVICE",
			slug:   "my-service",
			snake:  "my_service",
			camel:  "myService",
			pascal: "MyService",
		},
	}

	for _, tc := range cases {
		if got := Lower(tc.in); got != tc.lower {
			t.Errorf("Lower(%q) = %q, want %q", tc.in, got, tc.lower)
		}
		if got := Upper(tc.in); got != tc.upper {
			t.Errorf("Upper(%q) = %q, want %q", tc.in, got, tc.upper)
		}
		if got := Slug(tc.in); got != tc.slug {
			t.Errorf("Slug(%q) = %q, want %q", tc.in, got, tc.slug)
		}
		if got := Snake(tc.in); got != tc.snake {
			t.Errorf("Snake(%q) = %q, want %q", tc.in, got, tc.snake)
		}
		if got := Camel(tc.in); got != tc.camel {
			t.Errorf("Camel(%q) = %q, want %q", tc.in, got, tc.camel)
		}
		if got := Pascal(tc.in); got != tc.pascal {
			t.Errorf("Pascal(%q) = %q, want %q", tc.in, got, tc.pascal)
		}
	}
}

func TestRenderPathAndContentWithCustomDelimsAndFuncs(t *testing.T) {
	t.Parallel()

	src := fstest.MapFS{
		"[[.ModuleName | slug]]/main.go.tmpl": &fstest.MapFile{
			Data: []byte("package main\n// [[.ServiceName | pascal]] - [[shout .ServiceName]]\n"),
			Mode: 0o644,
		},
		"[[.ModuleName | slug]]/static.txt": &fstest.MapFile{
			Data: []byte("literal {{.Unchanged}} content\n"),
			Mode: 0o644,
		},
	}

	eng := NewEngine(
		WithDelims("[[", "]]"),
		WithFuncMap(template.FuncMap{
			"shout": func(s string) string { return Upper(s) + "!" },
		}),
	)

	target := t.TempDir()
	plan, err := eng.Plan(src, target, map[string]any{
		"ModuleName":  "Order Service",
		"ServiceName": "order_worker",
	}, PlanOptions{})
	if err != nil {
		t.Fatalf("Plan falhou: %v", err)
	}

	if len(plan.Actions) != 2 {
		t.Fatalf("esperava 2 ações, obteve %d", len(plan.Actions))
	}

	// Lista deve estar ordenada por Path.
	if plan.Actions[0].Path != "order-service/main.go" {
		t.Fatalf("esperava order-service/main.go, obteve %q", plan.Actions[0].Path)
	}
	if plan.Actions[1].Path != "order-service/static.txt" {
		t.Fatalf("esperava order-service/static.txt, obteve %q", plan.Actions[1].Path)
	}

	// Plan não deve tocar no disco.
	if _, err := os.Stat(filepath.Join(target, "order-service")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Plan não deveria criar arquivos no disco")
	}

	report, err := eng.Apply(plan)
	if err != nil {
		t.Fatalf("Apply falhou: %v", err)
	}
	if len(report.Created) != 2 || report.Total() != 2 {
		t.Fatalf("esperava 2 criados, obteve %+v", report)
	}

	gotMain, err := os.ReadFile(filepath.Join(target, "order-service", "main.go"))
	if err != nil {
		t.Fatalf("ler main.go: %v", err)
	}
	wantMain := "package main\n// OrderWorker - ORDER_WORKER!\n"
	if string(gotMain) != wantMain {
		t.Fatalf("main.go = %q, want %q", string(gotMain), wantMain)
	}

	gotStatic, err := os.ReadFile(filepath.Join(target, "order-service", "static.txt"))
	if err != nil {
		t.Fatalf("ler static.txt: %v", err)
	}
	if string(gotStatic) != "literal {{.Unchanged}} content\n" {
		t.Fatalf("static.txt foi alterado indevidamente: %q", string(gotStatic))
	}
}

func TestDryRunDoesNotTouchDisk(t *testing.T) {
	t.Parallel()

	src := fstest.MapFS{
		"{{.Name}}/README.md.tmpl": &fstest.MapFile{
			Data: []byte("# {{.Name | pascal}}\n"),
		},
	}

	eng := NewEngine()
	target := t.TempDir()

	plan, err := eng.Plan(src, target, map[string]any{"Name": "demo"}, PlanOptions{DryRun: true})
	if err != nil {
		t.Fatalf("Plan falhou: %v", err)
	}

	report, err := eng.Apply(plan)
	if err != nil {
		t.Fatalf("Apply DryRun falhou: %v", err)
	}
	if !report.DryRun || len(report.Created) != 1 {
		t.Fatalf("relatório DryRun inesperado: %+v", report)
	}

	if _, err := os.Stat(filepath.Join(target, "demo", "README.md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("DryRun não deveria escrever no disco")
	}
}

func TestConflictPolicies(t *testing.T) {
	t.Parallel()

	src := fstest.MapFS{
		"app.txt.tmpl": &fstest.MapFile{Data: []byte("novo: {{.Val}}")},
		"new.txt.tmpl": &fstest.MapFile{Data: []byte("criado")},
	}

	eng := NewEngine()

	t.Run("SkipExisting", func(t *testing.T) {
		target := t.TempDir()
		existing := filepath.Join(target, "app.txt")
		if err := os.WriteFile(existing, []byte("original"), 0o644); err != nil {
			t.Fatal(err)
		}

		plan, err := eng.Plan(src, target, map[string]any{"Val": "1"}, PlanOptions{Conflict: SkipExisting})
		if err != nil {
			t.Fatalf("Plan: %v", err)
		}
		if plan.Actions[0].Kind != ActionSkip || plan.Actions[1].Kind != ActionCreate {
			t.Fatalf("ações inesperadas: %+v", plan.Actions)
		}

		report, err := eng.Apply(plan)
		if err != nil {
			t.Fatalf("Apply: %v", err)
		}
		if len(report.Skipped) != 1 || len(report.Created) != 1 {
			t.Fatalf("report inesperado: %+v", report)
		}

		got, _ := os.ReadFile(existing)
		if string(got) != "original" {
			t.Fatalf("arquivo existente foi modificado: %q", string(got))
		}
	})

	t.Run("Overwrite", func(t *testing.T) {
		target := t.TempDir()
		existing := filepath.Join(target, "app.txt")
		if err := os.WriteFile(existing, []byte("original"), 0o644); err != nil {
			t.Fatal(err)
		}

		plan, err := eng.Plan(src, target, map[string]any{"Val": "2"}, PlanOptions{Conflict: Overwrite})
		if err != nil {
			t.Fatalf("Plan: %v", err)
		}
		if plan.Actions[0].Kind != ActionUpdate || plan.Actions[1].Kind != ActionCreate {
			t.Fatalf("ações inesperadas: %+v", plan.Actions)
		}

		report, err := eng.Apply(plan)
		if err != nil {
			t.Fatalf("Apply: %v", err)
		}
		if len(report.Updated) != 1 || len(report.Created) != 1 {
			t.Fatalf("report inesperado: %+v", report)
		}

		got, _ := os.ReadFile(existing)
		if string(got) != "novo: 2" {
			t.Fatalf("arquivo não foi sobrescrito: %q", string(got))
		}
	})

	t.Run("FailOnConflict", func(t *testing.T) {
		target := t.TempDir()
		existing := filepath.Join(target, "app.txt")
		if err := os.WriteFile(existing, []byte("original"), 0o644); err != nil {
			t.Fatal(err)
		}

		plan, err := eng.Plan(src, target, map[string]any{"Val": "3"}, PlanOptions{Conflict: FailOnConflict})
		if err != nil {
			t.Fatalf("Plan: %v", err)
		}

		_, err = eng.Apply(plan)
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("esperava ErrConflict, obteve %v", err)
		}

		// Falha antes de criar arquivos parciais.
		if _, statErr := os.Stat(filepath.Join(target, "new.txt")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("não deveria criar new.txt quando FailOnConflict falha")
		}
	})
}

func TestPathTraversalProtection(t *testing.T) {
	t.Parallel()

	eng := NewEngine()
	target := t.TempDir()

	t.Run("PlanRejectsDotDotInVar", func(t *testing.T) {
		src := fstest.MapFS{
			"{{.Dir}}/evil.txt.tmpl": &fstest.MapFile{Data: []byte("boom")},
		}
		_, err := eng.Plan(src, target, map[string]any{"Dir": "../escape"}, PlanOptions{})
		if !errors.Is(err, ErrPathTraversal) {
			t.Fatalf("esperava ErrPathTraversal, obteve %v", err)
		}
	})

	t.Run("PlanRejectsAbsolutePathInVar", func(t *testing.T) {
		src := fstest.MapFS{
			"{{.Dir}}/evil.txt.tmpl": &fstest.MapFile{Data: []byte("boom")},
		}
		_, err := eng.Plan(src, target, map[string]any{"Dir": "/etc"}, PlanOptions{})
		if !errors.Is(err, ErrPathTraversal) {
			t.Fatalf("esperava ErrPathTraversal, obteve %v", err)
		}
	})

	t.Run("ApplyRejectsTamperedPlan", func(t *testing.T) {
		plan := &Plan{
			TargetDir: target,
			Conflict:  Overwrite,
			Actions: []Action{
				{
					Kind:       ActionCreate,
					Path:       "../outside.txt",
					TargetPath: filepath.Join(filepath.Dir(target), "outside.txt"),
					Content:    []byte("evil"),
				},
			},
		}
		_, err := eng.Apply(plan)
		if !errors.Is(err, ErrPathTraversal) {
			t.Fatalf("esperava ErrPathTraversal no Apply, obteve %v", err)
		}
	})
}

func TestConcurrentEngineUsage(t *testing.T) {
	t.Parallel()

	src := fstest.MapFS{
		"{{.Name | snake}}/info.txt.tmpl": &fstest.MapFile{
			Data: []byte("{{.Name | camel}} {{.Name | slug}}"),
		},
	}
	eng := NewEngine()

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			dir := t.TempDir()
			plan, err := eng.Plan(src, dir, map[string]any{"Name": "Worker Item"}, PlanOptions{})
			if err != nil {
				t.Errorf("goroutine %d Plan: %v", idx, err)
				return
			}
			if _, err := eng.Apply(plan); err != nil {
				t.Errorf("goroutine %d Apply: %v", idx, err)
			}
		}(i)
	}
	wg.Wait()
}
