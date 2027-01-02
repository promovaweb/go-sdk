# Módulo `cmd/gosdk` — CLI do Monorepo

- **Import path:** `github.com/promovaweb/go-sdk/cmd/gosdk`
- **Categoria:** `cmd`
- **Dependências externas:** nenhuma (100% Go `stdlib`, execução offline)
- **Go mínimo:** `go 1.27`

A CLI `gosdk` automatiza a inspeção, o scaffolding e a governança do monorepo **Promovaweb Go SDK**: catálogo de módulos, ciclo de vida de specs (`SDKSPEC.md` + `sdkspec/`), criação de esqueletos `stdlib`-only e checagem de invariantes de isolamento e documentação.

---

## Como executar

```bash
# A partir da raiz do repositório
GOWORK=off go run ./cmd/gosdk <comando> [argumentos]

# Ou compilando o binário
cd cmd/gosdk && GOWORK=off go build -o gosdk .
./gosdk help
```

---

## Referência de comandos

### `gosdk version`

Imprime a versão atual da CLI. Aceita também `-v` e `--version`.

```bash
gosdk version
# v0.6.0
```

### `gosdk help`

Imprime o resumo de uso e comandos disponíveis. Aceita também `-h` e `--help` (ou invocar `gosdk` sem argumentos).

```text
gosdk v0.6.0 - Promovaweb Go SDK monorepo CLI

Usage:
  gosdk <command> [arguments]

Commands:
  version                                         Print CLI version
  catalog [--root <dir>] [--json] [--write]       List or write monorepo catalog.json
  llms [--root <dir>] [--write] [--out <file>]    Generate canonical llms.txt for AI agents
  spec <list|new|status|check> [flags]            Manage SDKSPEC.md and sdkspec/ files
  scaffold <connector|module> <name> [--root dir] Generate a new stdlib-only skeleton
  check [--root <dir>]                            Validate go.mod isolation, Go version, README.md, catalog.json, and llms.txt
  migrations <list|export> [flags]                List and export module SQL/Laravel migrations
  help                                            Show this help message
```

---

### `gosdk catalog`

Percorre o diretório raiz (ignorando `.git`, `node_modules`, `vendor` e diretórios ocultos iniciados por `.`), lê todos os `go.mod` e classifica cada módulo em uma de 5 categorias:

- `foundation` — módulos base na raiz (ex.: `identity`, `mcp`, `vault`)
- `module` — módulos de domínio sob `modules/`
- `connector` — connectors HTTP sob `connectors/<nome>`
- `connector-mcp` — adaptadores MCP sob `connectors/<nome>/mcp`
- `cmd` — binários/CLIs sob `cmd/`

**Flags:**

- `--root <dir>` — diretório raiz do repositório (padrão: `.`)
- `--json` — emite relatório estruturado em JSON (`root`, `repository`, `total`, `counts`, `family_counts`, `entries` com `path`, `import_path`, `family`, `summary`, `has_mcp`, `has_migrations`, `readme_path`, `doc_path`, `skill_ref_path`, `github_url`, `raw_readme_url`)
- `--write` — grava `catalog.json` na raiz `--root` (ou no caminho especificado por `--out`)
- `--out <file>` — caminho customizado de saída quando `--write` está ativo

```bash
gosdk catalog --root . --write
gosdk catalog --root . --write --out ./dist/catalog.json
```

---

### `gosdk llms`

Gera o arquivo `llms.txt` canônico (padrão `https://llmstxt.org/`) para agentes de IA, contendo:

- Cabeçalho do Promovaweb Go SDK (repositório GitHub, comando `npx skills add promovaweb/go-sdk` e URL raw de `catalog.json`)
- Mapa de Intenções Rápido (`Se você precisa de ... -> use ...`) cobrindo os principais casos de uso do monorepo
- Listagem completa de 100% dos módulos agrupados nas 6 famílias (`core`, `runtime`, `infra`, `ai`, `modules`, `connectors`) + `cmd` e `examples`, com import path, resumo e links diretos para GitHub (`blob/main` e `raw.githubusercontent.com`), `docs/modules/` e `skills/go-sdk/references/`

**Flags:**

- `--root <dir>` — diretório raiz do repositório (padrão: `.`)
- `--write` — grava `llms.txt` na raiz `--root` (ou no caminho especificado por `--out`)
- `--out <file>` — caminho customizado de saída quando `--write` está ativo

```bash
gosdk llms --root .
gosdk llms --root . --write
```

**Exemplo de saída (tabela):**

```text
CATEGORY       PATH                 MODULE                                             GO    STDLIB
foundation     identity             github.com/promovaweb/go-sdk/core/identity              1.27  yes
module         modules/billing      github.com/promovaweb/go-sdk/modules/billing       1.27  yes
connector      connectors/asaas     github.com/promovaweb/go-sdk/connectors/asaas      1.27  yes
connector-mcp  connectors/asaas/mcp github.com/promovaweb/go-sdk/connectors/asaas/mcp  1.27  no
cmd            cmd/gosdk            github.com/promovaweb/go-sdk/cmd/gosdk             1.27  yes

Total: 5 (foundation=1, module=1, connector=1, connector-mcp=1, cmd=1)
```

---

### `gosdk spec`

Gerencia o índice `SDKSPEC.md` e os documentos de especificação em `sdkspec/NNNN-slug.md`.

Status válidos: `draft`, `ready`, `in_progress`, `done`, `dropped`.

#### `gosdk spec list`

Lista todas as specs encontradas em `sdkspec/`.

- `--root <dir>` — diretório contendo `SDKSPEC.md` e `sdkspec/` (padrão: `.`)
- `--json` — emite array JSON de objetos `{id, title, status, release, file}`

**Exemplo de saída:**

```text
ID    STATUS  RELEASE  TITLE                     FILE
0001  done    v0.6.0   Connector Pagamento Ágil  0001-connector-pagamento-agil.md
0002  draft   v0.7.0   Módulo de Faturamento     0002-modulo-de-faturamento.md
```

#### `gosdk spec new`

Cria um novo arquivo `sdkspec/NNNN-slug.md` com todas as seções obrigatórias na ordem correta e adiciona a linha correspondente em `SDKSPEC.md` (se existir).

- `--root <dir>` — diretório raiz (padrão: `.`)
- `--title <texto>` — título da spec (obrigatório; também pode ser passado como argumento posicional)
- `--id <NNNN>` — ID numérico de 4 dígitos (opcional; auto-incrementa a partir do maior ID existente)
- `--status <status>` — status inicial (padrão: `draft`)
- `--release <versão>` — versão alvo (padrão: `unreleased`)

**Exemplo de saída:**

```text
created sdkspec/0003-novo-connector.md
```

#### `gosdk spec status`

Atualiza o campo `Status:` (e opcionalmente `Release:`) no cabeçalho da spec e sincroniza a tabela em `SDKSPEC.md`.

- `--root <dir>` — diretório raiz (padrão: `.`)
- `--id <NNNN>` — ID da spec (obrigatório)
- `--status <status>` — novo status (obrigatório)
- `--release <versão>` — nova versão de release (opcional)

**Exemplo de saída:**

```text
updated spec 0003 status to in_progress
```

#### `gosdk spec check`

Valida integridade e sincronia entre `SDKSPEC.md` e `sdkspec/`:

- Padrão de nome `NNNN-slug.md`
- Status válido no cabeçalho
- Presença e ordem das 11 seções obrigatórias (`Objetivo`, `Módulos afetados`, `Requisitos`, `Uso`, `Superfície`, `Operação / HTTP`, `Variáveis`, `Erros`, `Testes`, `Tarefas`, `Notas`)
- Specs com status `done` não podem ter itens de checklist desmarcados (`- [ ]`)
- Correspondência exata entre as linhas de `SDKSPEC.md` e os arquivos em `sdkspec/`

- `--root <dir>` — diretório raiz (padrão: `.`)

**Exemplo de saída:**

```text
OK: 2 spec(s) validated and in sync with SDKSPEC.md
```

---

### `gosdk scaffold`

Gera um módulo Go `stdlib`-only pronto para compilar, testar offline e passar no `gosdk check`.

```bash
gosdk scaffold <connector|module> <name> [--root <dir>]
```

- `<name>` deve seguir o padrão `^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$` (letras minúsculas ASCII, dígitos e hífens simples).
- Falha se o diretório de destino já existir.
- Arquivos gerados em `connectors/<name>/` ou `modules/<name>/`:
  - `go.mod` (`go 1.27`, sem `require`, sem `replace`)
  - `README.md`
  - `doc.go`
  - `<name_com_underscore>.go`
  - `<name_com_underscore>_test.go`

**Exemplo de saída:**

```text
created modules/billing/go.mod
created modules/billing/README.md
created modules/billing/doc.go
created modules/billing/billing.go
created modules/billing/billing_test.go
```

---

### `gosdk check`

Audita todos os módulos Go do repositório. Para cada `go.mod` encontrado, valida:

1. Presença da diretiva `module`.
2. Versão exata `go 1.27`.
3. Ausência total de diretivas `replace` (isolamento estrito entre módulos).
4. Existência de um arquivo `README.md` **não vazio** no mesmo diretório do `go.mod`.
5. Quando `catalog.json` existir em `--root`: 100% dos módulos com `go.mod` devem constar em `catalog.json`.
6. Quando `llms.txt` existir em `--root`: 100% dos módulos com `go.mod` devem constar em `llms.txt`.
7. Quando `skills/go-sdk/SKILL.md` existir em `--root`: 100% dos módulos principais (`core/*`, `runtime/*`, `infra/*`, `ai`, `ai/*`, `modules/*`) devem estar referenciados em `skills/go-sdk/SKILL.md`.

**Flags:**

- `--root <dir>` — diretório raiz do repositório (padrão: `.`)

**Exemplo de saída (sucesso):**

```text
OK: 42 go.mod file(s) validated (go 1.27, zero replace directives, README.md present)
```

**Exemplo de saída (falha em `stderr`):**

```text
gosdk: check failed with 2 violation(s):
  - connectors/foo/go.mod: forbidden replace directive found (1 entry/entries)
  - connectors/foo/README.md: missing README.md
```

---

### `gosdk migrations`

Descobre e exporta migrations SQL (`migrations/*.sql`) distribuídas pelos módulos do monorepo (`modules/*`, `infra/*`, etc.).

#### `gosdk migrations list`

Escaneia o repositório buscando diretórios `migrations/*.sql`, lista os arquivos ordenados e extrai automaticamente os nomes de tabelas declarados via `CREATE TABLE [IF NOT EXISTS]`.

- `--root <dir>` — diretório raiz do repositório (padrão: `.`)
- `--json` — emite array JSON estruturado `[{module, files, tables}]`

```bash
gosdk migrations list --root .
gosdk migrations list --root . --json
```

#### `gosdk migrations export`

Exporta as migrations de módulos específicos ou de todos os módulos (`--modules all`) para o diretório `--out`.

- `--modules <lista|all>` — lista separada por vírgula (ex.: `billing,users` ou `modules/billing,infra/scheduler`) ou `all` (obrigatório)
- `--format <sql|laravel>` — `sql` copia os arquivos com prefixo sequencial (`0001_modules_billing_0001_create_billing_tables.sql`); `laravel` gera classes anônimas PHP no padrão Laravel 11/12 (`YYYY_MM_DD_HHMMSS_create_gosdk_<modulo>_tables.php`, incrementando 1 segundo por arquivo, com `DB::unprepared(<<<'SQL' ... SQL)` em `up()` e `DROP TABLE IF EXISTS` em ordem reversa em `down()`) (obrigatório)
- `--out <dir>` — diretório de destino (obrigatório; criado automaticamente se não existir)
- `--root <dir>` — diretório raiz do repositório (padrão: `.`)
- `--prefix <YYYY_MM_DD_HHMMSS>` — timestamp base opcional para `--format laravel` (padrão: UTC atual)

```bash
gosdk migrations export --modules billing,users --format sql --out ./migrations-sql
gosdk migrations export --modules all --format laravel --out ./database/migrations --prefix 2026_05_01_120000
```

---

## Códigos de saída

| Código | Condição |
| --- | --- |
| `0` | Execução concluída sem erros. |
| `1` | Erro de linha de comando, violação em `check` ou `spec check`, conflito de arquivo existente ou erro de I/O. Todos os erros são impressos em `stderr` com o prefixo `gosdk: `. |

---

## Uso em CI

```bash
GOWORK=off go run ./cmd/gosdk check --root .
GOWORK=off go run ./cmd/gosdk spec check --root .
```
