# Referência `infra/git` (`gitcli`)

Use `github.com/promovaweb/go-sdk/infra/git` (pacote `gitcli`) quando precisar automatizar operações Git em Go com segurança, saída estruturada e testes offline.

## Quando usar

- Agentes de código, CLIs e workers que executam `status`, `diff`, `log`, `add`, `commit`, `branch`, `tag` ou `worktree`.
- Serviços que clonam ou fazem `push`/`pull` com tokens em URLs HTTPS e precisam garantir que credenciais nunca vazem em logs ou erros.
- Qualquer código que precise testar fluxos Git sem rede usando `FakeRunner`.

## Regras obrigatórias ao usar `gitcli`

1. Nunca invoque `git` via `sh -c`; use `Open(dir)` ou `Clone(ctx, url, dest, opts...)`.
2. Valide refs dinâmicas com `ValidateRef` (os métodos `CreateBranch`, `Checkout`, `Tag`, `Push`, `Pull` e `WorktreeAdd` já validam automaticamente).
3. Em testes unitários, injete `NewFakeRunner` via `WithRunner(fake)` para evitar rede e credenciais reais.
4. Para testes de integração locais, crie um repositório temporário com `t.TempDir()`, configure `user.name`/`user.email` localmente e nunca altere a configuração global do Git.

## Assinaturas principais

```go
type CommandRunner interface {
	Run(ctx context.Context, dir string, args ...string) (stdout, stderr string, err error)
}

func Open(dir string, opts ...Option) *Repo
func Clone(ctx context.Context, rawURL, dest string, opts ...Option) (*Repo, error)
func WithRunner(r CommandRunner) Option
func NewFakeRunner(handler func(ctx context.Context, dir string, args ...string) FakeResponse) *FakeRunner

func RedactURL(raw string) string
func RedactText(s string) string
func ValidateRef(ref string) error
```

## Métodos de `*Repo`

- Ciclo básico: `Init`, `Status`, `Diff`, `Log`, `Add`, `Commit`
- Branches e tags: `BranchList`, `CreateBranch`, `Checkout`, `Tag`, `ListTags`
- Remoto: `Push`, `Pull`
- Worktrees: `WorktreeAdd`, `WorktreeRemove`, `WorktreeList`

## Erros

- Sentinelas: `ErrEmptyRef`, `ErrInvalidRef`, `ErrEmptyDir`, `ErrEmptyURL`, `ErrEmptyMsg`.
- Execução: `*CommandError` (`Args`, `Stderr`, `Stdout`, `Err`) com URLs e credenciais já redigidas por `RedactText`.

## Exemplo rápido

```go
ctx := context.Background()
repo := gitcli.Open(dir)
if err := repo.Init(ctx); err != nil {
	return err
}
st, err := repo.Status(ctx)
if err != nil {
	return err
}
if !st.Clean {
	_ = repo.Add(ctx, ".")
	_ = repo.Commit(ctx, "chore: sync")
}
```

## Validação

```bash
cd infra/git
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```
