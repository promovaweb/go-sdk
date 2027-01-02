package gitcli

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Repo provides safe, structured Git operations for a single working directory.
type Repo struct {
	dir    string
	runner CommandRunner
}

// Open returns a Repo bound to dir using ExecRunner unless overridden with WithRunner.
func Open(dir string, opts ...Option) *Repo {
	r := &Repo{
		dir:    dir,
		runner: &ExecRunner{},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(r)
		}
	}
	return r
}

// Dir returns the repository working directory.
func (r *Repo) Dir() string {
	return r.dir
}

func (r *Repo) run(ctx context.Context, dir string, args ...string) (string, error) {
	stdout, stderr, err := r.runner.Run(ctx, dir, args...)
	if err != nil {
		return stdout, &CommandError{
			Args:   redactArgs(args),
			Stderr: RedactText(strings.TrimSpace(stderr)),
			Stdout: RedactText(strings.TrimSpace(stdout)),
			Err:    err,
		}
	}
	return stdout, nil
}

// Init initializes a new Git repository in the Repo directory.
func (r *Repo) Init(ctx context.Context) error {
	if r.dir == "" {
		return ErrEmptyDir
	}
	_, err := r.run(ctx, r.dir, "init")
	return err
}

// Clone clones rawURL into dest and returns the opened Repo.
// Credentials in rawURL are automatically redacted from any returned error.
func Clone(ctx context.Context, rawURL, dest string, opts ...Option) (*Repo, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, ErrEmptyURL
	}
	if strings.HasPrefix(rawURL, "-") {
		return nil, ErrInvalidRef
	}
	if strings.TrimSpace(dest) == "" {
		return nil, ErrEmptyDir
	}
	repo := Open(dest, opts...)
	if _, err := repo.run(ctx, "", "clone", "--", rawURL, dest); err != nil {
		return nil, err
	}
	return repo, nil
}

// Status returns a parsed StatusReport using `git status --porcelain=v2 --branch`.
func (r *Repo) Status(ctx context.Context) (StatusReport, error) {
	out, err := r.run(ctx, r.dir, "status", "--porcelain=v2", "--branch")
	if err != nil {
		return StatusReport{}, err
	}
	return parseStatusV2(out), nil
}

func parseStatusV2(out string) StatusReport {
	var rep StatusReport
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		switch {
		case strings.HasPrefix(line, "# branch.head "):
			rep.Branch = strings.TrimPrefix(line, "# branch.head ")
		case strings.HasPrefix(line, "# branch.ab "):
			parts := strings.Fields(strings.TrimPrefix(line, "# branch.ab "))
			for _, p := range parts {
				if strings.HasPrefix(p, "+") {
					rep.Ahead, _ = strconv.Atoi(strings.TrimPrefix(p, "+"))
				} else if strings.HasPrefix(p, "-") {
					rep.Behind, _ = strconv.Atoi(strings.TrimPrefix(p, "-"))
				}
			}
		case strings.HasPrefix(line, "? "):
			rep.Untracked = append(rep.Untracked, strings.TrimPrefix(line, "? "))
		case strings.HasPrefix(line, "u "):
			fields := strings.Fields(line)
			if len(fields) > 0 {
				rep.Conflicts = append(rep.Conflicts, fields[len(fields)-1])
			}
		case strings.HasPrefix(line, "1 "), strings.HasPrefix(line, "2 "):
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			xy := fields[1]
			path := fields[len(fields)-1]
			if len(xy) >= 1 && xy[0] != '.' {
				rep.Staged = append(rep.Staged, path)
			}
			if len(xy) >= 2 && xy[1] != '.' {
				rep.Modified = append(rep.Modified, path)
			}
		}
	}
	rep.Clean = len(rep.Staged) == 0 && len(rep.Modified) == 0 && len(rep.Untracked) == 0 && len(rep.Conflicts) == 0
	return rep
}

// Diff returns the unified diff for the given paths (or all unstaged changes if empty).
func (r *Repo) Diff(ctx context.Context, paths ...string) (string, error) {
	args := []string{"diff"}
	if len(paths) > 0 {
		args = append(args, "--")
		args = append(args, paths...)
	}
	return r.run(ctx, r.dir, args...)
}

// Log returns up to limit commits from the current branch.
func (r *Repo) Log(ctx context.Context, limit int) ([]CommitInfo, error) {
	if limit <= 0 {
		limit = 20
	}
	const sep = "\x1f"
	const recSep = "\x1e"
	format := strings.Join([]string{"%H", "%h", "%an", "%ae", "%aI", "%s"}, sep) + recSep
	out, err := r.run(ctx, r.dir, "log", fmt.Sprintf("-n%d", limit), "--pretty=format:"+format)
	if err != nil {
		return nil, err
	}
	var commits []CommitInfo
	for _, rec := range strings.Split(out, recSep) {
		rec = strings.TrimSpace(rec)
		if rec == "" {
			continue
		}
		parts := strings.Split(rec, sep)
		if len(parts) < 6 {
			continue
		}
		t, _ := time.Parse(time.RFC3339, parts[4])
		commits = append(commits, CommitInfo{
			Hash:      parts[0],
			ShortHash: parts[1],
			Author:    parts[2],
			Email:     parts[3],
			Date:      t,
			Subject:   parts[5],
		})
	}
	return commits, nil
}

// Add stages the specified paths.
func (r *Repo) Add(ctx context.Context, paths ...string) error {
	args := []string{"add", "--"}
	args = append(args, paths...)
	_, err := r.run(ctx, r.dir, args...)
	return err
}

// Commit creates a new commit with the given message.
func (r *Repo) Commit(ctx context.Context, message string) error {
	if strings.TrimSpace(message) == "" {
		return ErrEmptyMsg
	}
	_, err := r.run(ctx, r.dir, "commit", "-m", message)
	return err
}

// BranchList returns all local branch names.
func (r *Repo) BranchList(ctx context.Context) ([]string, error) {
	out, err := r.run(ctx, r.dir, "branch", "--format=%(refname:short)")
	if err != nil {
		return nil, err
	}
	return splitNonEmptyLines(out), nil
}

// CreateBranch creates a new branch at HEAD after validating its name.
func (r *Repo) CreateBranch(ctx context.Context, name string) error {
	if err := ValidateRef(name); err != nil {
		return err
	}
	_, err := r.run(ctx, r.dir, "branch", "--", name)
	return err
}

// Checkout switches HEAD to the given validated ref.
func (r *Repo) Checkout(ctx context.Context, ref string) error {
	if err := ValidateRef(ref); err != nil {
		return err
	}
	_, err := r.run(ctx, r.dir, "checkout", ref)
	return err
}

// Tag creates a lightweight tag at HEAD, or an annotated tag when message is non-empty.
func (r *Repo) Tag(ctx context.Context, name, message string) error {
	if err := ValidateRef(name); err != nil {
		return err
	}
	if strings.TrimSpace(message) != "" {
		_, err := r.run(ctx, r.dir, "tag", "-a", name, "-m", message)
		return err
	}
	_, err := r.run(ctx, r.dir, "tag", "--", name)
	return err
}

// ListTags returns all tag names.
func (r *Repo) ListTags(ctx context.Context) ([]string, error) {
	out, err := r.run(ctx, r.dir, "tag", "--list")
	if err != nil {
		return nil, err
	}
	return splitNonEmptyLines(out), nil
}

// Push pushes ref to remote after validating both names.
func (r *Repo) Push(ctx context.Context, remote, ref string) error {
	if err := ValidateRef(remote); err != nil {
		return err
	}
	if err := ValidateRef(ref); err != nil {
		return err
	}
	_, err := r.run(ctx, r.dir, "push", remote, ref)
	return err
}

// Pull pulls ref from remote after validating both names.
func (r *Repo) Pull(ctx context.Context, remote, ref string) error {
	if err := ValidateRef(remote); err != nil {
		return err
	}
	if err := ValidateRef(ref); err != nil {
		return err
	}
	_, err := r.run(ctx, r.dir, "pull", remote, ref)
	return err
}

// WorktreeAdd adds a linked worktree at path checked out to ref.
func (r *Repo) WorktreeAdd(ctx context.Context, path, ref string) error {
	if strings.TrimSpace(path) == "" {
		return ErrEmptyDir
	}
	if err := ValidateRef(ref); err != nil {
		return err
	}
	_, err := r.run(ctx, r.dir, "worktree", "add", path, ref)
	return err
}

// WorktreeRemove removes the linked worktree at path.
func (r *Repo) WorktreeRemove(ctx context.Context, path string) error {
	if strings.TrimSpace(path) == "" {
		return ErrEmptyDir
	}
	_, err := r.run(ctx, r.dir, "worktree", "remove", path)
	return err
}

// WorktreeList returns all worktrees registered in the repository.
func (r *Repo) WorktreeList(ctx context.Context) ([]WorktreeInfo, error) {
	out, err := r.run(ctx, r.dir, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	var list []WorktreeInfo
	var cur WorktreeInfo
	hasCur := false
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			if hasCur {
				list = append(list, cur)
				cur = WorktreeInfo{}
				hasCur = false
			}
			continue
		}
		switch {
		case strings.HasPrefix(line, "worktree "):
			cur.Path = strings.TrimPrefix(line, "worktree ")
			hasCur = true
		case strings.HasPrefix(line, "HEAD "):
			cur.Head = strings.TrimPrefix(line, "HEAD ")
		case strings.HasPrefix(line, "branch "):
			cur.Branch = strings.TrimPrefix(line, "branch refs/heads/")
		}
	}
	if hasCur {
		list = append(list, cur)
	}
	return list, nil
}

func splitNonEmptyLines(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}
