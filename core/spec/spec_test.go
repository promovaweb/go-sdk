package spec_test

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/promovaweb/go-sdk/core/spec"
)

func TestParse_FullDocumentWithBlockList(t *testing.T) {
	t.Parallel()

	input := `---
id: "0048"
slug: core-spec
title: "Especificação do módulo core/spec"
status: in_progress
target_release: v0.15.0
owner: plataforma
modules:
  - core/spec
  - core/config
tags:
  - markdown
  - yaml
---

# Spec 0048

## Tarefas

- [x] Criar go.mod sem dependências
- [X] Implementar parser de frontmatter
- [ ] Escrever documentação PT-BR
  - [ ] Validar com -race

` + "```markdown\n- [ ] Este item dentro de bloco de código não conta\n```" + `
`

	doc, err := spec.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if doc.ID != "0048" {
		t.Errorf("ID = %q, want %q", doc.ID, "0048")
	}
	if doc.Slug != "core-spec" {
		t.Errorf("Slug = %q, want %q", doc.Slug, "core-spec")
	}
	if doc.Title != "Especificação do módulo core/spec" {
		t.Errorf("Title = %q, want %q", doc.Title, "Especificação do módulo core/spec")
	}
	if doc.Status != spec.StatusInProgress {
		t.Errorf("Status = %q, want %q", doc.Status, spec.StatusInProgress)
	}
	if doc.TargetRelease != "v0.15.0" {
		t.Errorf("TargetRelease = %q, want %q", doc.TargetRelease, "v0.15.0")
	}
	if got, want := strings.Join(doc.Modules, ","), "core/spec,core/config"; got != want {
		t.Errorf("Modules = %q, want %q", got, want)
	}
	if doc.Meta["owner"] != "plataforma" {
		t.Errorf("Meta[owner] = %q, want %q", doc.Meta["owner"], "plataforma")
	}
	if doc.Meta["tags"] != "markdown,yaml" {
		t.Errorf("Meta[tags] = %q, want %q", doc.Meta["tags"], "markdown,yaml")
	}
	if !strings.HasPrefix(doc.Body, "# Spec 0048") {
		t.Errorf("Body = %q, want prefix # Spec 0048", doc.Body)
	}

	if len(doc.Tasks) != 4 {
		t.Fatalf("len(Tasks) = %d, want 4", len(doc.Tasks))
	}
	if !doc.Tasks[0].Done || doc.Tasks[0].Text != "Criar go.mod sem dependências" {
		t.Errorf("Tasks[0] = %+v", doc.Tasks[0])
	}
	if !doc.Tasks[1].Done || doc.Tasks[1].Text != "Implementar parser de frontmatter" {
		t.Errorf("Tasks[1] = %+v", doc.Tasks[1])
	}
	if doc.Tasks[2].Done || doc.Tasks[2].Text != "Escrever documentação PT-BR" {
		t.Errorf("Tasks[2] = %+v", doc.Tasks[2])
	}
	if doc.Tasks[3].Done || doc.Tasks[3].Text != "Validar com -race" {
		t.Errorf("Tasks[3] = %+v", doc.Tasks[3])
	}
	if doc.Tasks[0].Line <= 0 || doc.Tasks[1].Line != doc.Tasks[0].Line+1 {
		t.Errorf("Task lines invalid: %d, %d", doc.Tasks[0].Line, doc.Tasks[1].Line)
	}

	if doc.Progress.Total != 4 || doc.Progress.Done != 2 || doc.Progress.Pending != 2 {
		t.Errorf("Progress = %+v, want Total=4 Done=2 Pending=2", doc.Progress)
	}
	if math.Abs(doc.Progress.Percent-50.0) > 1e-9 {
		t.Errorf("Progress.Percent = %v, want 50.0", doc.Progress.Percent)
	}
}

func TestParse_InlineYAMLListAndNoTasks(t *testing.T) {
	t.Parallel()

	input := `---
id: 0010
slug: inline-list
title: Lista Inline
status: ready
modules: ["core/spec", 'core/tenant', core/config]
---
Corpo sem tarefas.
`
	doc, err := spec.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if got, want := strings.Join(doc.Modules, ","), "core/spec,core/tenant,core/config"; got != want {
		t.Errorf("Modules = %q, want %q", got, want)
	}
	if doc.Progress.Total != 0 || doc.Progress.Percent != 0 {
		t.Errorf("Progress = %+v, want zeros", doc.Progress)
	}
}

func TestParse_Errors(t *testing.T) {
	t.Parallel()

	if _, err := spec.Parse(nil); !errors.Is(err, spec.ErrNilReader) {
		t.Errorf("Parse(nil) err = %v, want ErrNilReader", err)
	}

	unclosed := "---\nid: 0001\nslug: broken\n"
	if _, err := spec.Parse(strings.NewReader(unclosed)); !errors.Is(err, spec.ErrUnclosedFrontmatter) {
		t.Errorf("unclosed frontmatter err = %v, want ErrUnclosedFrontmatter", err)
	}

	invalidLine := "---\nlinha_sem_dois_pontos\n---\n"
	if _, err := spec.Parse(strings.NewReader(invalidLine)); !errors.Is(err, spec.ErrInvalidFrontmatter) {
		t.Errorf("invalid line err = %v, want ErrInvalidFrontmatter", err)
	}
}

func TestParseFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	p := filepath.Join(dir, "0001.md")
	content := "---\nid: 0001\nslug: file-test\ntitle: File Test\nstatus: done\n---\n- [x] Ok\n"
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	doc, err := spec.ParseFile(p)
	if err != nil {
		t.Fatalf("ParseFile() error = %v", err)
	}
	if doc.ID != "0001" || doc.Progress.Percent != 100 {
		t.Errorf("unexpected doc: %+v", doc)
	}
}

func TestValidate(t *testing.T) {
	t.Parallel()

	valid := &spec.Document{
		ID:     "0048",
		Slug:   "core-spec",
		Title:  "Core Spec",
		Status: spec.StatusReady,
	}
	if errs := spec.Validate(valid); len(errs) != 0 {
		t.Errorf("Validate(valid) = %v, want empty", errs)
	}

	if errs := spec.Validate(nil); len(errs) != 1 {
		t.Errorf("Validate(nil) = %v, want 1 error", errs)
	}

	invalid := &spec.Document{
		ID:     "",
		Slug:   " ",
		Title:  "",
		Status: "archived",
	}
	errs := spec.Validate(invalid)
	if len(errs) != 4 {
		t.Fatalf("Validate(invalid) returned %d errors, want 4: %v", len(errs), errs)
	}
	for _, e := range errs {
		if e.Error() == "" {
			t.Errorf("ValidationError.Error() is empty for %+v", e)
		}
	}
}

func TestLoadDir_SortedAndMapFS(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		"specs/0048-spec.md": &fstest.MapFile{
			Data: []byte("---\nid: 0048\nslug: core-spec\ntitle: Core Spec\nstatus: in_progress\ntarget_release: v0.15.0\n---\n- [x] A\n- [ ] B\n"),
		},
		"specs/0002-config.md": &fstest.MapFile{
			Data: []byte("---\nid: 0002\nslug: core-config\ntitle: Core Config\nstatus: done\ntarget_release: v0.10.0\n---\n- [x] Done\n"),
		},
		"specs/0010-vault.md": &fstest.MapFile{
			Data: []byte("---\nid: 0010\nslug: core-vault\ntitle: Core Vault\nstatus: draft\n---\n"),
		},
		"specs/notes.txt": &fstest.MapFile{
			Data: []byte("ignorado por não ser .md"),
		},
		"specs/sub/9999-nested.md": &fstest.MapFile{
			Data: []byte("---\nid: 9999\nslug: nested\ntitle: Nested\nstatus: draft\n---\n"),
		},
	}

	docs, err := spec.LoadDir(fsys, "specs")
	if err != nil {
		t.Fatalf("LoadDir() error = %v", err)
	}
	if len(docs) != 3 {
		t.Fatalf("len(docs) = %d, want 3", len(docs))
	}

	wantOrder := []string{"0002", "0010", "0048"}
	for i, wantID := range wantOrder {
		if docs[i].ID != wantID {
			t.Errorf("docs[%d].ID = %q, want %q", i, docs[i].ID, wantID)
		}
	}

	if _, err := spec.LoadDir(nil, "specs"); !errors.Is(err, spec.ErrNilFS) {
		t.Errorf("LoadDir(nil) err = %v, want ErrNilFS", err)
	}
}

func TestRenderIndex(t *testing.T) {
	t.Parallel()

	docs := []*spec.Document{
		{
			ID:            "0002",
			Slug:          "core-config",
			Title:         "Core Config",
			Status:        spec.StatusDone,
			TargetRelease: "v0.10.0",
			Progress:      spec.Progress{Total: 2, Done: 2, Pending: 0, Percent: 100},
		},
		{
			ID:       "0048",
			Slug:     "core-spec",
			Title:    "Core | Spec",
			Status:   spec.StatusInProgress,
			Progress: spec.Progress{Total: 4, Done: 1, Pending: 3, Percent: 25},
		},
	}

	got := spec.RenderIndex(docs)
	wantLines := []string{
		"| ID | Slug | Title | Status | Release | Progress |",
		"| --- | --- | --- | --- | --- | --- |",
		"| 0002 | core-config | Core Config | done | v0.10.0 | 2/2 (100%) |",
		"| 0048 | core-spec | Core \\| Spec | in_progress | - | 1/4 (25%) |",
	}
	want := strings.Join(wantLines, "\n") + "\n"
	if got != want {
		t.Errorf("RenderIndex() =\n%s\nwant:\n%s", got, want)
	}
}

func TestConcurrentLoadAndParse(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		"specs/0001.md": &fstest.MapFile{
			Data: []byte("---\nid: 0001\nslug: a\ntitle: A\nstatus: ready\n---\n- [x] One\n- [ ] Two\n"),
		},
	}

	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			docs, err := spec.LoadDir(fsys, "specs")
			if err != nil {
				t.Errorf("LoadDir() error = %v", err)
				return
			}
			if errs := spec.Validate(docs[0]); len(errs) != 0 {
				t.Errorf("Validate() = %v", errs)
			}
			_ = spec.RenderIndex(docs)
		}()
	}
	wg.Wait()
}
