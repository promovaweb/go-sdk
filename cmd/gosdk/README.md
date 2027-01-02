# `gosdk` — CLI do Monorepo Promovaweb Go SDK

`gosdk` é a CLI oficial para gerenciar, auditar e evoluir o monorepo multi-módulo **Promovaweb Go SDK** (`github.com/promovaweb/go-sdk/cmd/gosdk`).

Ela usa **apenas a biblioteca padrão do Go (`stdlib`)** e funciona **100% offline**, sem dependências externas.

## Instalação e execução

A partir da raiz do repositório:

```bash
# Executar diretamente sem instalar
GOWORK=off go run ./cmd/gosdk help

# Compilar binário local
cd cmd/gosdk && GOWORK=off go build -o gosdk .

# Instalar no GOPATH/bin
go install github.com/promovaweb/go-sdk/cmd/gosdk@latest
```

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

## Comandos e flags

| Comando | Descrição | Flags principais |
| --- | --- | --- |
| `gosdk version` | Exibe a versão da CLI (`-v`, `--version`). | — |
| `gosdk help` | Exibe a ajuda resumida (`-h`, `--help`). | — |
| `gosdk catalog` | Lista todos os `go.mod` do monorepo com metadados completos (família, resumo, MCP, migrations, docs, links GitHub) e gera `catalog.json`. | `--root <dir>`, `--json`, `--write`, `--out <arquivo>` |
| `gosdk llms` | Gera o arquivo `llms.txt` canônico para agentes de IA com Mapa de Intenções Rápido e 100% dos módulos agrupados por família. | `--root <dir>`, `--write`, `--out <arquivo>` |
| `gosdk spec list` | Lista todas as specs em `sdkspec/`. | `--root <dir>`, `--json` |
| `gosdk spec new` | Cria uma nova spec em `sdkspec/` e a registra em `SDKSPEC.md`. | `--root <dir>`, `--title <título>`, `--id <NNNN>`, `--status <status>`, `--release <versão>` |
| `gosdk spec status` | Atualiza o status (e opcionalmente o release) de uma spec e sincroniza `SDKSPEC.md`. | `--root <dir>`, `--id <NNNN>`, `--status <status>`, `--release <versão>` |
| `gosdk spec check` | Valida formato, ordem das seções, status, checkboxes e sincronia entre `sdkspec/` e `SDKSPEC.md`. | `--root <dir>` |
| `gosdk scaffold connector <nome>` | Gera um esqueleto de connector `stdlib`-only em `connectors/<nome>/` (`go.mod`, `README.md`, `doc.go`, `<nome>.go`, `<nome>_test.go`). | `--root <dir>` |
| `gosdk scaffold module <nome>` | Gera um esqueleto de módulo de domínio `stdlib`-only em `modules/<nome>/` (`go.mod`, `README.md`, `doc.go`, `<nome>.go`, `<nome>_test.go`). | `--root <dir>` |
| `gosdk check` | Valida isolamento de todos os `go.mod` (`go 1.27`, zero diretivas `replace`), `README.md` não vazio e cobertura 100% em `catalog.json`, `llms.txt` e `skills/go-sdk/SKILL.md` quando presentes. | `--root <dir>` |
| `gosdk migrations list` | Lista todos os módulos do monorepo que possuem `migrations/*.sql`, seus arquivos e tabelas `CREATE TABLE` detectadas. | `--root <dir>`, `--json` |
| `gosdk migrations export` | Exporta migrations de módulos selecionados (ou `all`) em formato SQL puro (`--format sql`) ou PHP Laravel 11/12 (`--format laravel`). | `--modules <lista\|all>`, `--format <sql\|laravel>`, `--out <dir>`, `--root <dir>`, `--prefix <YYYY_MM_DD_HHMMSS>` |

> Flags podem ser passadas antes ou depois dos argumentos posicionais.

### Status válidos para `spec`

`draft`, `ready`, `in_progress`, `done`, `dropped`.

## Exemplos de uso e saída

### `gosdk catalog`

```bash
gosdk catalog --root .
```

Saída (tabela):

```text
CATEGORY       PATH                 MODULE                                             GO    STDLIB
foundation     identity             github.com/promovaweb/go-sdk/core/identity              1.27  yes
module         modules/billing      github.com/promovaweb/go-sdk/modules/billing       1.27  yes
connector      connectors/asaas     github.com/promovaweb/go-sdk/connectors/asaas      1.27  yes
connector-mcp  connectors/asaas/mcp github.com/promovaweb/go-sdk/connectors/asaas/mcp  1.27  no
cmd            cmd/gosdk            github.com/promovaweb/go-sdk/cmd/gosdk             1.27  yes

Total: 5 (foundation=1, module=1, connector=1, connector-mcp=1, cmd=1)
```

Com `--json`:

```json
{
  "root": "/caminho/para/go-sdk",
  "total": 5,
  "counts": {
    "cmd": 1,
    "connector": 1,
    "connector-mcp": 1,
    "foundation": 1,
    "module": 1
  },
  "entries": [
    {
      "path": "identity",
      "module": "github.com/promovaweb/go-sdk/core/identity",
      "go_version": "1.27",
      "category": "foundation",
      "stdlib_only": true
    }
  ]
}
# Gerar catalog.json na raiz do repositório (ou caminho customizado via --out)
gosdk catalog --root . --write
gosdk catalog --root . --write --out ./dist/catalog.json
```

### `gosdk llms`

```bash
# Imprimir llms.txt canônico no stdout
gosdk llms --root .

# Gravar llms.txt na raiz do repositório (ou caminho customizado via --out)
gosdk llms --root . --write
gosdk llms --root . --write --out ./dist/llms.txt
```

```bash
gosdk check --root .
```

Saída em caso de sucesso:

```text
OK: 42 go.mod file(s) validated (go 1.27, zero replace directives, README.md present)
```

Saída em caso de violação (no `stderr`):

```text
gosdk: check failed with 3 violation(s):
  - connectors/foo/go.mod: expected 'go 1.27', got "1.26"
  - connectors/foo/go.mod: forbidden replace directive found (1 entry/entries)
  - connectors/bar/README.md: missing README.md
```

### `gosdk spec`

```bash
# Criar nova spec (ID auto-incrementado)
gosdk spec new --title "Connector Pagamento Ágil" --release v0.7.0
# created sdkspec/0012-connector-pagamento-agil.md

# Atualizar status e release
gosdk spec status --id 0012 --status in_progress --release v0.7.1
# updated spec 0012 status to in_progress

# Validar todas as specs e a sincronia com SDKSPEC.md
gosdk spec check
# OK: 12 spec(s) validated and in sync with SDKSPEC.md
```

### `gosdk scaffold`

```bash
gosdk scaffold connector stripe-pay
# created connectors/stripe-pay/go.mod
# created connectors/stripe-pay/README.md
# created connectors/stripe-pay/doc.go
# created connectors/stripe-pay/stripe_pay.go
# created connectors/stripe-pay/stripe_pay_test.go
```

### `gosdk migrations`

```bash
# Listar módulos com migrations/*.sql e tabelas detectadas
gosdk migrations list --root .
gosdk migrations list --root . --json

# Exportar migrations em SQL puro ordenado
gosdk migrations export --modules users,billing --format sql --out ./db/migrations

# Exportar migrations no padrão oficial Laravel 11/12 (anonymous class + DB::unprepared + down reverso)
gosdk migrations export --modules all --format laravel --out ./database/migrations --prefix 2026_05_01_120000
```

## Códigos de saída

| Código | Significado |
| --- | --- |
| `0` | Comando executado com sucesso (incluindo `help` e `version`). |
| `1` | Erro de uso (comando/subcomando desconhecido, flag inválida ou ausente), erro de validação (`check`, `spec check`) ou erro de sistema de arquivos. A mensagem detalhada é escrita em `stderr` com o prefixo `gosdk: `. |

## Documentação complementar

Consulte também [docs/modules/gosdk.md](../../docs/modules/gosdk.md) para detalhes de integração em CI e referência completa.

## Licença

MIT — veja o arquivo [LICENSE](../../LICENSE) na raiz do repositório.

