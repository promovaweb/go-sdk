# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/git`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 11 tipo(s), 7 função(ões), 25 método(s), 0 constante(s), 5 variável(is)

## Pacote `gitcli`

```go
import "github.com/promovaweb/go-sdk/infra/git"
```

Package gitcli provides safe, structured Git automation using os/exec
without shell invocation, with automatic credential redaction in URLs and
errors, strict ref validation against flag injection, and a pluggable
CommandRunner for offline testing.

### Variáveis e Erros

- `ErrEmptyDir`: Sentinel errors returned by validation and execution helpers.
- `ErrEmptyMsg`: Sentinel errors returned by validation and execution helpers.
- `ErrEmptyRef`: Sentinel errors returned by validation and execution helpers.
- `ErrEmptyURL`: Sentinel errors returned by validation and execution helpers.
- `ErrInvalidRef`: Sentinel errors returned by validation and execution helpers.

### Funções

```go
func RedactText(s string) string
```

- **Parâmetros:** `s string`
- **Retornos:** `string`

RedactText redacts embedded credentials from any URLs found inside s.

```go
func RedactURL(raw string) string
```

- **Parâmetros:** `raw string`
- **Retornos:** `string`

RedactURL removes any username/password or token embedded in a URL string.

```go
func ValidateRef(ref string) error
```

- **Parâmetros:** `ref string`
- **Retornos:** `error`

ValidateRef rejects empty refs, refs starting with '-' (flag injection),
whitespace, control characters, "..", and characters disallowed by git.

### Tipos

#### `type CommandError` (struct)

```go
type CommandError struct {
	Args   []string
	Stderr string
	Stdout string
	Err    error
}
```

CommandError wraps a failed Git command with redacted arguments and output.

**Campos:**

- `Args` (`[]string`)
- `Stderr` (`string`)
- `Stdout` (`string`)
- `Err` (`error`)

**Métodos:**

```go
func (e *CommandError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

```go
func (e *CommandError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying error.

#### `type CommandRunner` (interface)

```go
type CommandRunner interface {
	Run(ctx context.Context, dir string, args ...string) (stdout, stderr string, err error)
}
```

CommandRunner executes a Git command with the given working directory and arguments.

**Métodos da interface:**

- `Run` (`func(ctx context.Context, dir string, args ...string) (stdout, stderr string, err error)`)

#### `type CommitInfo` (struct)

```go
type CommitInfo struct {
	Hash      string
	ShortHash string
	Author    string
	Email     string
	Date      time.Time
	Subject   string
}
```

CommitInfo represents a single commit parsed from `git log`.

**Campos:**

- `Hash` (`string`)
- `ShortHash` (`string`)
- `Author` (`string`)
- `Email` (`string`)
- `Date` (`time.Time`)
- `Subject` (`string`)

#### `type ExecRunner` (struct)

```go
type ExecRunner struct {
	Binary string
	Env    []string
}
```

ExecRunner runs the system `git` binary directly via os/exec without a shell.

**Campos:**

- `Binary` (`string`)
- `Env` (`[]string`)

**Métodos:**

```go
func (r *ExecRunner) Run(ctx context.Context, dir string, args ...string) (string, string, error)
```

- **Parâmetros:** `ctx context.Context`, `dir string`, `args ...string`
- **Retornos:** `string`, `string`, `error`

Run executes git with GIT_TERMINAL_PROMPT=0 and returns stdout, stderr, and any error.

#### `type FakeResponse` (struct)

```go
type FakeResponse struct {
	Stdout string
	Stderr string
	Err    error
}
```

FakeResponse defines the canned output for a FakeRunner invocation.

**Campos:**

- `Stdout` (`string`)
- `Stderr` (`string`)
- `Err` (`error`)

#### `type FakeRunner` (struct)

```go
type FakeRunner struct {
	mu      sync.Mutex
	calls   []RecordedCall
	handler func(ctx context.Context, dir string, args ...string) FakeResponse
}
```

FakeRunner is a thread-safe in-memory CommandRunner for offline tests.

**Construtores:**

```go
func NewFakeRunner(handler func(ctx context.Context, dir string, args ...string) FakeResponse) *FakeRunner
```

- **Parâmetros:** `handler func(ctx context.Context, dir string, args ...string) FakeResponse`
- **Retornos:** `*FakeRunner`

NewFakeRunner creates a FakeRunner with the given handler function.

**Métodos:**

```go
func (f *FakeRunner) Calls() []RecordedCall
```

- **Retornos:** `[]RecordedCall`

Calls returns a copy of all recorded invocations.

```go
func (f *FakeRunner) LastCall() (RecordedCall, bool)
```

- **Retornos:** `RecordedCall`, `bool`

LastCall returns the most recent call and true, or zero value and false if none.

```go
func (f *FakeRunner) Run(ctx context.Context, dir string, args ...string) (string, string, error)
```

- **Parâmetros:** `ctx context.Context`, `dir string`, `args ...string`
- **Retornos:** `string`, `string`, `error`

Run records the call and delegates to the configured handler.

#### `type Option` (named)

```go
type Option func(*Repo)
```

Option configures a Repo instance.

**Construtores:**

```go
func WithRunner(r CommandRunner) Option
```

- **Parâmetros:** `r CommandRunner`
- **Retornos:** `Option`

WithRunner sets a custom CommandRunner on the Repo.

#### `type RecordedCall` (struct)

```go
type RecordedCall struct {
	Dir  string
	Args []string
}
```

RecordedCall stores a single invocation captured by FakeRunner.

**Campos:**

- `Dir` (`string`)
- `Args` (`[]string`)

**Métodos:**

```go
func (c RecordedCall) MatchesArgs(args ...string) bool
```

- **Parâmetros:** `args ...string`
- **Retornos:** `bool`

MatchesArgs reports whether a recorded call has the exact arguments.

```go
func (c RecordedCall) String() string
```

- **Retornos:** `string`

String formats the recorded call arguments as a single line.

#### `type Repo` (struct)

```go
type Repo struct {
	dir    string
	runner CommandRunner
}
```

Repo provides safe, structured Git operations for a single working directory.

**Construtores:**

```go
func Clone(ctx context.Context, rawURL, dest string, opts ...Option) (*Repo, error)
```

- **Parâmetros:** `ctx context.Context`, `rawURL string`, `dest string`, `opts ...Option`
- **Retornos:** `*Repo`, `error`

Clone clones rawURL into dest and returns the opened Repo.
Credentials in rawURL are automatically redacted from any returned error.

```go
func Open(dir string, opts ...Option) *Repo
```

- **Parâmetros:** `dir string`, `opts ...Option`
- **Retornos:** `*Repo`

Open returns a Repo bound to dir using ExecRunner unless overridden with WithRunner.

**Métodos:**

```go
func (r *Repo) Add(ctx context.Context, paths ...string) error
```

- **Parâmetros:** `ctx context.Context`, `paths ...string`
- **Retornos:** `error`

Add stages the specified paths.

```go
func (r *Repo) BranchList(ctx context.Context) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]string`, `error`

BranchList returns all local branch names.

```go
func (r *Repo) Checkout(ctx context.Context, ref string) error
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `error`

Checkout switches HEAD to the given validated ref.

```go
func (r *Repo) Commit(ctx context.Context, message string) error
```

- **Parâmetros:** `ctx context.Context`, `message string`
- **Retornos:** `error`

Commit creates a new commit with the given message.

```go
func (r *Repo) CreateBranch(ctx context.Context, name string) error
```

- **Parâmetros:** `ctx context.Context`, `name string`
- **Retornos:** `error`

CreateBranch creates a new branch at HEAD after validating its name.

```go
func (r *Repo) Diff(ctx context.Context, paths ...string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `paths ...string`
- **Retornos:** `string`, `error`

Diff returns the unified diff for the given paths (or all unstaged changes if empty).

```go
func (r *Repo) Dir() string
```

- **Retornos:** `string`

Dir returns the repository working directory.

```go
func (r *Repo) Init(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Init initializes a new Git repository in the Repo directory.

```go
func (r *Repo) ListTags(ctx context.Context) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]string`, `error`

ListTags returns all tag names.

```go
func (r *Repo) Log(ctx context.Context, limit int) ([]CommitInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `limit int`
- **Retornos:** `[]CommitInfo`, `error`

Log returns up to limit commits from the current branch.

```go
func (r *Repo) Pull(ctx context.Context, remote, ref string) error
```

- **Parâmetros:** `ctx context.Context`, `remote string`, `ref string`
- **Retornos:** `error`

Pull pulls ref from remote after validating both names.

```go
func (r *Repo) Push(ctx context.Context, remote, ref string) error
```

- **Parâmetros:** `ctx context.Context`, `remote string`, `ref string`
- **Retornos:** `error`

Push pushes ref to remote after validating both names.

```go
func (r *Repo) Status(ctx context.Context) (StatusReport, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `StatusReport`, `error`

Status returns a parsed StatusReport using `git status --porcelain=v2 --branch`.

```go
func (r *Repo) Tag(ctx context.Context, name, message string) error
```

- **Parâmetros:** `ctx context.Context`, `name string`, `message string`
- **Retornos:** `error`

Tag creates a lightweight tag at HEAD, or an annotated tag when message is non-empty.

```go
func (r *Repo) WorktreeAdd(ctx context.Context, path, ref string) error
```

- **Parâmetros:** `ctx context.Context`, `path string`, `ref string`
- **Retornos:** `error`

WorktreeAdd adds a linked worktree at path checked out to ref.

```go
func (r *Repo) WorktreeList(ctx context.Context) ([]WorktreeInfo, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]WorktreeInfo`, `error`

WorktreeList returns all worktrees registered in the repository.

```go
func (r *Repo) WorktreeRemove(ctx context.Context, path string) error
```

- **Parâmetros:** `ctx context.Context`, `path string`
- **Retornos:** `error`

WorktreeRemove removes the linked worktree at path.

#### `type StatusReport` (struct)

```go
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
```

StatusReport represents a parsed summary of `git status --porcelain=v2 --branch`.

**Campos:**

- `Branch` (`string`)
- `Ahead` (`int`)
- `Behind` (`int`)
- `Staged` (`[]string`)
- `Modified` (`[]string`)
- `Untracked` (`[]string`)
- `Conflicts` (`[]string`)
- `Clean` (`bool`)

#### `type WorktreeInfo` (struct)

```go
type WorktreeInfo struct {
	Path   string
	Head   string
	Branch string
}
```

WorktreeInfo represents a single entry parsed from `git worktree list --porcelain`.

**Campos:**

- `Path` (`string`)
- `Head` (`string`)
- `Branch` (`string`)

