package gitcli

import (
	"errors"
	"fmt"
	"time"
)

// Sentinel errors returned by validation and execution helpers.
var (
	ErrEmptyRef   = errors.New("gitcli: ref must not be empty")
	ErrInvalidRef = errors.New("gitcli: invalid ref")
	ErrEmptyDir   = errors.New("gitcli: directory must not be empty")
	ErrEmptyURL   = errors.New("gitcli: url must not be empty")
	ErrEmptyMsg   = errors.New("gitcli: commit message must not be empty")
)

// StatusReport represents a parsed summary of `git status --porcelain=v2 --branch`.
type StatusReport struct {
	Branch    string
	Ahead     int
	Behind    int
	Staged    []string
	Modified  []string
	Untracked []string
	Conflicts []string
	Clean     bool
}

// CommitInfo represents a single commit parsed from `git log`.
type CommitInfo struct {
	Hash      string
	ShortHash string
	Author    string
	Email     string
	Date      time.Time
	Subject   string
}

// WorktreeInfo represents a single entry parsed from `git worktree list --porcelain`.
type WorktreeInfo struct {
	Path   string
	Head   string
	Branch string
}

// CommandError wraps a failed Git command with redacted arguments and output.
type CommandError struct {
	Args   []string
	Stderr string
	Stdout string
	Err    error
}

// Error implements the error interface.
func (e *CommandError) Error() string {
	if e.Stderr != "" {
		return fmt.Sprintf("gitcli: git %v failed: %v: %s", e.Args, e.Err, e.Stderr)
	}
	return fmt.Sprintf("gitcli: git %v failed: %v", e.Args, e.Err)
}

// Unwrap returns the underlying error.
func (e *CommandError) Unwrap() error {
	return e.Err
}

// Option configures a Repo instance.
type Option func(*Repo)

// WithRunner sets a custom CommandRunner on the Repo.
func WithRunner(r CommandRunner) Option {
	return func(repo *Repo) {
		if r != nil {
			repo.runner = r
		}
	}
}
