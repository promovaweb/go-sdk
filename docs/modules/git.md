# Módulo `infra/git` (`gitcli`)

O módulo `github.com/promovaweb/go-sdk/infra/git` (pacote `gitcli`) fornece uma camada segura e tipada para automação Git em Go usando exclusivamente a biblioteca padrão (`go 1.27`, zero dependências externas e zero `replace`).

## Por que usar `infra/git`

Em serviços, CLIs e agentes de código que manipulam repositórios Git automaticamente, invocar `git` via shell ou concatenar argumentos sem validação abre brechas para *flag injection*, vazamento de tokens em logs de erro e travamentos por *prompt* interativo de senha.

O `infra/git` resolve esses pontos:

- **Sem shell:** `ExecRunner` executa `exec.CommandContext` diretamente, sempre com `GIT_TERMINAL_PROMPT=0`.
- **Saída estruturada:** `StatusReport`, `CommitInfo` e `WorktreeInfo` evitam *parsing* ad-hoc espalhado pela aplicação.
- **Anti *flag injection*:** `ValidateRef` bloqueia qualquer ref que comece com `-` (como `--upload-pack=...`), contenha espaços, caracteres de controle ou sequências inválidas (`..`, `@{`, `.lock`).
- **Redação automática:** `RedactURL` e `RedactText` substituem credenciais/tokens em URLs por `***` antes de retornar `*CommandError`.
- **Testabilidade offline:** `CommandRunner` permite alternar entre `ExecRunner` e `FakeRunner` (*thread-safe*) sem depender de rede.

## Estruturas Principais

### `StatusReport`

Retornado por `(*Repo).Status(ctx)` a partir de `git status --porcelain=v2 --branch`:

- `Branch`: nome da branch atual (`# branch.head`).
- `Ahead` / `Behind`: contagem de commits à frente/atrás do *upstream*.
- `Staged`: caminhos com alterações no índice.
- `Modified`: caminhos com alterações no *working tree*.
- `Untracked`: arquivos não rastreados.
- `Conflicts`: arquivos em conflito de merge.
- `Clean`: `true` quando nenhuma das listas acima contém itens.

### `CommitInfo`

Retornado por `(*Repo).Log(ctx, limit)`:

- `Hash`, `ShortHash`
- `Author`, `Email`
- `Date` (`time.Time`, parseado em RFC 3339)
- `Subject`

### `WorktreeInfo`

Retornado por `(*Repo).WorktreeList(ctx)`:

- `Path`: caminho absoluto do *worktree*.
- `Head`: SHA do commit atual.
- `Branch`: nome curto da branch associada (quando não está em *detached HEAD*).

## Operações Disponíveis

```go
repo := gitcli.Open("/caminho/do/repo")

// Inicialização e clone seguro
_ = repo.Init(ctx)
cloned, err := gitcli.Clone(ctx, "https://token@github.com/org/repo.git", "/tmp/dest")

// Inspeção
st, err := repo.Status(ctx)
diff, err := repo.Diff(ctx, "main.go")
commits, err := repo.Log(ctx, 10)

// Staging e commit
_ = repo.Add(ctx, "main.go")
_ = repo.Commit(ctx, "feat: exemplo")

// Branches e tags
branches, err := repo.BranchList(ctx)
_ = repo.CreateBranch(ctx, "feat/nova")
_ = repo.Checkout(ctx, "feat/nova")
_ = repo.Tag(ctx, "v0.1.0", "Release inicial")
tags, err := repo.ListTags(ctx)

// Sincronização remota (valida remote e ref)
_ = repo.Push(ctx, "origin", "feat/nova")
_ = repo.Pull(ctx, "origin", "main")

// Worktrees
_ = repo.WorktreeAdd(ctx, "/tmp/wt", "feat/nova")
wts, err := repo.WorktreeList(ctx)
_ = repo.WorktreeRemove(ctx, "/tmp/wt")
```

## Redação de Credenciais

Tanto `RedactURL` quanto `RedactText` aplicam o mesmo padrão de mascaramento para qualquer URL com `user@host` ou `user:pass@host`:

```go
safe := gitcli.RedactURL("https://usuario:ghp_abc@github.com/org/repo.git")
// https://***@github.com/org/repo.git

logSafe := gitcli.RedactText("erro ao acessar https://ghp_abc@github.com/org/repo.git")
// erro ao acessar https://***@github.com/org/repo.git
```

## Tratamento de Erros

Falhas de execução retornam `*CommandError`, compatível com `errors.As`:

- `Args`: argumentos com credenciais redigidas.
- `Stderr` / `Stdout`: saída filtrada por `RedactText`.
- `Err`: erro original do `CommandRunner` (acessível via `Unwrap()`).

Erros sentinelas de validação: `ErrEmptyRef`, `ErrInvalidRef`, `ErrEmptyDir`, `ErrEmptyURL`, `ErrEmptyMsg`.

## Testes Offline

Use `NewFakeRunner` para simular respostas e inspecionar chamadas com `Calls()` ou `LastCall()`:

```bash
cd infra/git
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```
