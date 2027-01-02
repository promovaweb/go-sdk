package gitcli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedactURLAndText(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"https://user:ghp_secret123@github.com/org/repo.git", "https://***@github.com/org/repo.git"},
		{"https://ghp_onlytoken@github.com/org/repo.git", "https://***@github.com/org/repo.git"},
		{"https://github.com/org/repo.git", "https://github.com/org/repo.git"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := RedactURL(tc.in); got != tc.want {
			t.Errorf("RedactURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	text := "fatal: could not read from https://alice:s3cr3t@example.com/a/b.git"
	got := RedactText(text)
	if strings.Contains(got, "s3cr3t") || !strings.Contains(got, "https://***@example.com/a/b.git") {
		t.Fatalf("unexpected RedactText result: %q", got)
	}
}

func TestValidateRef(t *testing.T) {
	invalid := []string{
		"",
		"--upload-pack=evil",
		"-c",
		"main branch",
		"a..b",
		"ref@{0}",
		"foo.lock",
		"bad\nref",
		"a~1",
	}
	for _, ref := range invalid {
		if err := ValidateRef(ref); err == nil {
			t.Errorf("expected ValidateRef(%q) to fail", ref)
		}
	}
	valid := []string{"main", "feat/safe-git", "v0.48.0", "origin"}
	for _, ref := range valid {
		if err := ValidateRef(ref); err != nil {
			t.Errorf("expected ValidateRef(%q) to pass, got %v", ref, err)
		}
	}
}

func TestFakeRunnerAndRedactedError(t *testing.T) {
	fake := NewFakeRunner(func(ctx context.Context, dir string, args ...string) FakeResponse {
		return FakeResponse{
			Stderr: "fatal: repository 'https://bot:tok_xyz@github.com/org/priv.git' not found",
			Err:    errors.New("exit status 128"),
		}
	})
	_, err := Clone(context.Background(), "https://bot:tok_xyz@github.com/org/priv.git", t.TempDir(), WithRunner(fake))
	if err == nil {
		t.Fatal("expected clone error")
	}
	if strings.Contains(err.Error(), "tok_xyz") {
		t.Fatalf("token leaked in error: %v", err)
	}
	if len(fake.Calls()) != 1 {
		t.Fatalf("expected 1 recorded call, got %d", len(fake.Calls()))
	}
}

func TestRealLocalRepoLifecycle(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	repo := Open(dir)

	if err := repo.Init(ctx); err != nil {
		t.Fatalf("Init: %v", err)
	}
	// Configure local git identity without touching global config.
	if _, err := repo.run(ctx, dir, "config", "user.name", "Test Bot"); err != nil {
		t.Fatalf("config user.name: %v", err)
	}
	if _, err := repo.run(ctx, dir, "config", "user.email", "bot@example.com"); err != nil {
		t.Fatalf("config user.email: %v", err)
	}

	filePath := filepath.Join(dir, "hello.txt")
	if err := os.WriteFile(filePath, []byte("hello world\n"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	st, err := repo.Status(ctx)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st.Clean || len(st.Untracked) != 1 || st.Untracked[0] != "hello.txt" {
		t.Fatalf("unexpected status before add: %+v", st)
	}

	if err := repo.Add(ctx, "hello.txt"); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := repo.Commit(ctx, "initial commit"); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	commits, err := repo.Log(ctx, 5)
	if err != nil {
		t.Fatalf("Log: %v", err)
	}
	if len(commits) != 1 || commits[0].Subject != "initial commit" || commits[0].Author != "Test Bot" {
		t.Fatalf("unexpected commits: %+v", commits)
	}

	if err := os.WriteFile(filePath, []byte("hello world\nline two\n"), 0o644); err != nil {
		t.Fatalf("modify file: %v", err)
	}
	diff, err := repo.Diff(ctx, "hello.txt")
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	if !strings.Contains(diff, "+line two") {
		t.Fatalf("expected diff to contain '+line two', got:\n%s", diff)
	}
	if err := repo.Add(ctx, "hello.txt"); err != nil {
		t.Fatalf("Add modified: %v", err)
	}
	if err := repo.Commit(ctx, "second commit"); err != nil {
		t.Fatalf("Commit second: %v", err)
	}

	if err := repo.CreateBranch(ctx, "feat/wt"); err != nil {
		t.Fatalf("CreateBranch: %v", err)
	}
	branches, err := repo.BranchList(ctx)
	if err != nil {
		t.Fatalf("BranchList: %v", err)
	}
	if len(branches) < 2 {
		t.Fatalf("expected at least 2 branches, got %v", branches)
	}

	if err := repo.Checkout(ctx, "feat/wt"); err != nil {
		t.Fatalf("Checkout: %v", err)
	}
	if err := repo.Tag(ctx, "v0.1.0", "first release"); err != nil {
		t.Fatalf("Tag: %v", err)
	}
	tags, err := repo.ListTags(ctx)
	if err != nil {
		t.Fatalf("ListTags: %v", err)
	}
	if len(tags) != 1 || tags[0] != "v0.1.0" {
		t.Fatalf("unexpected tags: %v", tags)
	}

	// Reject malicious refs before invoking git.
	if err := repo.Checkout(ctx, "--upload-pack=evil"); err == nil {
		t.Fatal("expected Checkout to reject flag injection")
	}

	// Worktree add/list/remove.
	if err := repo.CreateBranch(ctx, "feat/linked"); err != nil {
		t.Fatalf("CreateBranch linked: %v", err)
	}
	wtDir := filepath.Join(t.TempDir(), "wt-linked")
	if err := repo.WorktreeAdd(ctx, wtDir, "feat/linked"); err != nil {
		t.Fatalf("WorktreeAdd: %v", err)
	}
	wts, err := repo.WorktreeList(ctx)
	if err != nil {
		t.Fatalf("WorktreeList: %v", err)
	}
	if len(wts) != 2 {
		t.Fatalf("expected 2 worktrees, got %+v", wts)
	}
	if err := repo.WorktreeRemove(ctx, wtDir); err != nil {
		t.Fatalf("WorktreeRemove: %v", err)
	}
}
