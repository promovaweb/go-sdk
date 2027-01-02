# `infra/git`: Automação Git Segura em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/git.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/git)

O pacote `gitcli` (`github.com/promovaweb/go-sdk/infra/git`) encapsula operações Git em Go usando `os/exec` diretamente (sem `sh -c`), com saída estruturada, validação estrita de refs contra *flag injection*, redação automática de credenciais em URLs e erros, e a interface `CommandRunner` com `FakeRunner` *thread-safe* para testes 100% offline.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Instalação e Requisitos

```bash
go get github.com/promovaweb/go-sdk/infra/git
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/git`
- **Pacote Go:** `gitcli`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (100% biblioteca padrão do Go)
- **Requisitos de execução:** binário `git` disponível no `PATH` (ou substituído via `ExecRunner.Binary` / `FakeRunner`)

---

## Visão Geral da API

| Tipo / Função | Finalidade |
| --- | --- |
| `Open(dir, opts...)` | Cria um `*Repo` apontando para o diretório de trabalho `dir`. |
| `Clone(ctx, url, dest, opts...)` | Executa `git clone -- <url> <dest>` com redação de credenciais em caso de erro. |
| `(*Repo).Init(ctx)` | Inicializa um novo repositório Git em `dir`. |
| `(*Repo).Status(ctx)` | Retorna `StatusReport` estruturado (`--porcelain=v2 --branch`). |
| `(*Repo).Diff(ctx, paths...)` | Retorna o *diff* unificado das alterações não *staged*. |
| `(*Repo).Log(ctx, limit)` | Retorna `[]CommitInfo` com hash, hash curto, autor, email, data e assunto. |
| `(*Repo).Add(ctx, paths...)` | Adiciona caminhos ao índice usando `--` antes dos caminhos. |
| `(*Repo).Commit(ctx, message)` | Cria um commit com a mensagem informada. |
| `(*Repo).BranchList(ctx)` | Lista os nomes curtos das branches locais. |
| `(*Repo).CreateBranch(ctx, name)` | Cria uma branch em `HEAD` após validar o nome com `ValidateRef`. |
| `(*Repo).Checkout(ctx, ref)` | Faz checkout de uma ref validada com `ValidateRef`. |
| `(*Repo).Tag(ctx, name, message)` | Cria tag leve (mensagem vazia) ou anotada (mensagem preenchida). |
| `(*Repo).ListTags(ctx)` | Lista as tags do repositório. |
| `(*Repo).Push(ctx, remote, ref)` | Envia `ref` para `remote` após validar ambos com `ValidateRef`. |
| `(*Repo).Pull(ctx, remote, ref)` | Atualiza `ref` a partir de `remote` após validar ambos com `ValidateRef`. |
| `(*Repo).WorktreeAdd(ctx, path, ref)` | Adiciona um *worktree* vinculado em `path` apontando para `ref`. |
| `(*Repo).WorktreeRemove(ctx, path)` | Remove o *worktree* vinculado em `path`. |
| `(*Repo).WorktreeList(ctx)` | Lista os *worktrees* registrados (`[]WorktreeInfo`). |
| `RedactURL(raw)` | Mascara credenciais/tokens em URLs (`https://***@host/...`). |
| `RedactText(s)` | Mascara credenciais/tokens de quaisquer URLs dentro de um texto. |
| `ValidateRef(ref)` | Rejeita refs vazias, começando com `-`, espaços, controle e sequências inválidas. |
| `CommandRunner` | Interface para execução de comandos Git (`ExecRunner` e `FakeRunner`). |

---

## Segurança por Padrão

### 1. Execução Direta sem Shell

O `ExecRunner` invoca `exec.CommandContext(ctx, bin, args...)` diretamente, sem passar por `sh -c`. Além disso, injeta sempre `GIT_TERMINAL_PROMPT=0` no ambiente do processo filho para evitar travamentos esperando senha em serviços sem TTY.

### 2. Proteção contra *Flag Injection*

Toda operação que recebe um nome de branch, tag, remote ou ref passa por `ValidateRef`:

- rejeita strings vazias (`ErrEmptyRef`);
- rejeita qualquer valor iniciado por `-` (como `--upload-pack=...`, `-c`, `--exec`);
- rejeita espaços em branco e caracteres de controle (`\n`, `\r`, `\t`);
- rejeita `..`, `@{`, sufixo `.lock` e caracteres reservados (`~`, `^`, `:`, `?`, `*`, `[`, `\`).

Nos comandos `clone`, `add`, `diff`, `branch` e `tag` leve, o separador `--` também é inserido antes dos argumentos posicionais.

### 3. Redação Automática de Credenciais e Tokens

Sempre que um comando falha, `*Repo` retorna um `*CommandError` com `Args`, `Stderr` e `Stdout` filtrados por `RedactText`. URLs como:

- `https://usuario:ghp_token123@github.com/org/repo.git`
- `https://ghp_token123@github.com/org/repo.git`

são transformadas em:

- `https://***@github.com/org/repo.git`

Dessa forma, tokens nunca vazam em mensagens de erro ou logs de aplicação.

---

## Exemplos de Uso

### Exemplo 1: Inicializar, Inspecionar Status, Commit e Log

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	gitcli "github.com/promovaweb/go-sdk/infra/git"
)

func main() {
	ctx := context.Background()
	dir := filepath.Join(os.TempDir(), "meu-repo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}

	repo := gitcli.Open(dir)
	if err := repo.Init(ctx); err != nil {
		log.Fatal(err)
	}

	readme := filepath.Join(dir, "README.md")
	if err := os.WriteFile(readme, []byte("# Olá\n"), 0o644); err != nil {
		log.Fatal(err)
	}

	status, err := repo.Status(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Branch: %s | Clean: %v | Untracked: %v\n", status.Branch, status.Clean, status.Untracked)

	if err := repo.Add(ctx, "README.md"); err != nil {
		log.Fatal(err)
	}
	if err := repo.Commit(ctx, "docs: adiciona README inicial"); err != nil {
		log.Fatal(err)
	}

	commits, err := repo.Log(ctx, 5)
	if err != nil {
		log.Fatal(err)
	}
	for _, c := range commits {
		fmt.Printf("%s %s (%s)\n", c.ShortHash, c.Subject, c.Author)
	}
}
```

### Exemplo 2: Branches, Tags e Worktrees Isolados

```go
package main

import (
	"context"
	"fmt"
	"log"

	gitcli "github.com/promovaweb/go-sdk/infra/git"
)

func main() {
	ctx := context.Background()
	repo := gitcli.Open("/caminho/do/repo")

	if err := repo.CreateBranch(ctx, "feat/isolamento"); err != nil {
		log.Fatal(err)
	}

	wtPath := "/tmp/wt-isolamento"
	if err := repo.WorktreeAdd(ctx, wtPath, "feat/isolamento"); err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = repo.WorktreeRemove(ctx, wtPath)
	}()

	worktrees, err := repo.WorktreeList(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, wt := range worktrees {
		fmt.Printf("%s -> branch=%s head=%s\n", wt.Path, wt.Branch, wt.Head)
	}

	if err := repo.Tag(ctx, "v1.0.0", "Primeira versão estável"); err != nil {
		log.Fatal(err)
	}
}
```

### Exemplo 3: Testes 100% Offline com `FakeRunner`

```go
package minhaapp_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	gitcli "github.com/promovaweb/go-sdk/infra/git"
)

func TestCloneMascaraTokenNoErro(t *testing.T) {
	fake := gitcli.NewFakeRunner(func(ctx context.Context, dir string, args ...string) gitcli.FakeResponse {
		return gitcli.FakeResponse{
			Stderr: "fatal: could not read from https://bot:segredo@github.com/org/priv.git",
			Err:    errors.New("exit status 128"),
		}
	})

	_, err := gitcli.Clone(
		context.Background(),
		"https://bot:segredo@github.com/org/priv.git",
		t.TempDir(),
		gitcli.WithRunner(fake),
	)
	if err == nil {
		t.Fatal("esperava erro no clone")
	}
	if strings.Contains(err.Error(), "segredo") {
		t.Fatalf("token vazou na mensagem de erro: %v", err)
	}
	if len(fake.Calls()) != 1 {
		t.Fatalf("esperava 1 chamada registrada, obteve %d", len(fake.Calls()))
	}
}
```

---

## Executando os Testes

Os testes do módulo são 100% offline e combinam `FakeRunner` com um repositório Git local temporário criado via `t.TempDir()`:

```bash
cd infra/git
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.
