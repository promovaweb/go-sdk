# Usar o CLI `gosdk` (`cmd/gosdk`)

O binário `gosdk` (`github.com/promovaweb/go-sdk/cmd/gosdk`) é o CLI oficial de manutenção do monorepo `github.com/promovaweb/go-sdk`. Ele usa apenas a biblioteca padrão do Go (zero dependências externas) e funciona 100% offline.

## Execução

Na raiz do repositório `go-sdk`:

```bash
go run ./cmd/gosdk version
go run ./cmd/gosdk catalog
go run ./cmd/gosdk check
```

Para instalar o binário localmente:

```bash
go install github.com/promovaweb/go-sdk/cmd/gosdk@latest
```

## Comandos disponíveis

### `gosdk version`

Imprime a versão atual do CLI (`v0.6.0`).

```bash
gosdk version
```

### `gosdk catalog [--root <dir>] [--json] [--write] [--out <file>]`

Percorre todos os arquivos `go.mod` do monorepo (ignorando `.git`, `node_modules`, `vendor` e diretórios ocultos) e retorna metadados completos de 100% dos módulos (`path`, `import_path`, `family`, `summary`, `has_mcp`, `has_migrations`, `readme_path`, `doc_path`, `skill_ref_path`, `github_url`, `raw_readme_url`).

- Sem `--json`: exibe uma tabela alinhada com categoria, caminho relativo, module path, versão do Go e indicador de biblioteca padrão pura (`STDLIB`).
- Com `--json`: emite o objeto JSON estruturado no `stdout`.
- Com `--write`: grava `catalog.json` na raiz `--root` (ou no caminho indicado por `--out`).

```bash
gosdk catalog --root .
gosdk catalog --root . --json
gosdk catalog --root . --write
```

### `gosdk llms [--root <dir>] [--write] [--out <file>]`

Gera o arquivo `llms.txt` canônico para agentes de IA com cabeçalho oficial, Mapa de Intenções Rápido e 100% dos módulos agrupados por família com links diretos no GitHub.

```bash
gosdk llms --root .
gosdk llms --root . --write
```

### `gosdk spec <list|new|status|check>`

Gerencia o contrato `sdk-spec` composto por `SDKSPEC.md` e pelos arquivos `sdkspec/NNNN-slug.md`.

- `gosdk spec list [--root <dir>] [--json]`: lista as specs encontradas em `sdkspec/` ordenadas por ID.
- `gosdk spec new --title "<título>" [--id NNNN] [--status draft] [--release unreleased] [--root <dir>]`: cria o próximo arquivo `sdkspec/NNNN-slug.md` com todas as seções obrigatórias na ordem oficial e adiciona a linha correspondente na tabela `## Specs` do `SDKSPEC.md` quando presente.
- `gosdk spec status --id <NNNN> --status <status> [--release <versão>] [--root <dir>]`: atualiza o campo `Status:` (e opcionalmente `Release:`) no arquivo da spec e sincroniza a tabela `## Specs` do `SDKSPEC.md`.
- `gosdk spec check [--root <dir>]`: valida nome de arquivo (`NNNN-slug.md`), cabeçalho `# NNNN <Título>`, status aceito (`draft`, `ready`, `in_progress`, `done`, `dropped`), presença e ordem das 11 seções obrigatórias, checkboxes concluídos quando o status é `done` e sincronismo completo com `SDKSPEC.md`.

```bash
gosdk spec list --root ..
gosdk spec new --root .. --title "Connector Stripe" --release v0.7.0
gosdk spec status --root .. --id 0037 --status done
gosdk spec check --root ..
```

### `gosdk scaffold <connector|module> <nome> [--root <dir>]`

Gera um esqueleto limpo em biblioteca padrão pura (`go 1.27`) sob `connectors/<nome>` ou `modules/<nome>`. O comando cria `go.mod`, `doc.go`, `<nome>.go` e `<nome>_test.go`, todos compiláveis e prontos para `go vet ./...` e `go test -race ./...` offline.

- Nomes aceitos: letras ASCII minúsculas, dígitos e hífens simples (exemplo: `billing` ou `stripe-pay`).
- O comando recusa sobrescrever diretórios que já existem.

```bash
gosdk scaffold connector stripe-pay --root .
gosdk scaffold module billing --root .
```

### `gosdk check [--root <dir>]`

Valida o isolamento de todos os arquivos `go.mod` do monorepo:

- Reprova qualquer diretiva `replace` (linha única ou bloco `replace ( ... )`).
- Confirma que todos os módulos declaram `go 1.27` e possuem diretiva `module`.
- Quando presentes na raiz `--root`, exige 100% de cobertura dos módulos em `catalog.json`, `llms.txt` e dos módulos principais em `skills/go-sdk/SKILL.md`.

```bash
gosdk check --root .
```

### `gosdk migrations <list|export>`

Descobre e exporta migrations SQL (`migrations/*.sql`) dos módulos do monorepo:

- `gosdk migrations list [--root <dir>] [--json]`: lista módulos com `migrations/*.sql`, arquivos ordenados e tabelas `CREATE TABLE` detectadas (texto ou array JSON).
- `gosdk migrations export --modules <lista|all> --format <sql|laravel> --out <dir> [--root <dir>] [--prefix <YYYY_MM_DD_HHMMSS>]`: exporta em SQL puro com prefixo sequencial (`--format sql`) ou em migrations PHP do Laravel 11/12 (`--format laravel`, com `DB::unprepared` em `up()` e `DROP TABLE IF EXISTS` em ordem reversa em `down()`).

```bash
gosdk migrations list --root .
gosdk migrations export --modules users,billing --format sql --out ./db/migrations
gosdk migrations export --modules all --format laravel --out ./database/migrations --prefix 2026_05_01_120000
```

## Códigos de saída e validação

- Código `0`: comando concluído com sucesso.
- Código `1`: argumento inválido, arquivo ausente ou violação de contrato (detalhes enviados para `stderr`).

Para validar o próprio módulo `cmd/gosdk` de forma isolada:

```bash
cd cmd/gosdk
GOWORK=off go vet ./...
GOWORK=off go test -race ./...
```
