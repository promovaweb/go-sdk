# Referência: `core/template` (`tmpl`)

Motor de templates estilo Mustache, *logic-less*, 100% stdlib Go (`go 1.27`, zero dependências externas e zero CGO).

## Módulo e pacote

- Módulo: `github.com/promovaweb/go-sdk/core/template`
- Pacote: `tmpl`
- Import: `tmpl "github.com/promovaweb/go-sdk/core/template"`

## API principal

- `New(opts ...Option) *Engine`
  - `WithStrictMissing(bool)`: falha com `ErrMissingVariable` quando faltar variável (exceto se houver filtro `default`).
  - `WithMaxDepth(int)`: limite de aninhamento de partials (padrão `16`).
  - `WithMaxOutputBytes(int)`: limite de saída em bytes (padrão `1 MiB`).
  - `WithPartials(PartialLoader)`: carrega partials por função customizada.
  - `WithPartialsFS(fs.FS)`: carrega partials de `fs.FS` (`<nome>`, `.mustache`, `.html`, `.txt`).
- `(*Engine).RegisterFilter(name string, fn FilterFunc)`
- `(*Engine).RenderHTML(src string, data any) (string, error)` — escapa `{{var}}`; mantém `{{{var}}}` e `{{&var}}` brutos.
- `(*Engine).RenderText(src string, data any) (string, error)` — texto puro sem escape HTML.
- `ExtractVariables(src string) []string` — lista ordenada e deduplicada.
- `ValidateVars(src string, data any) error` — retorna `ErrMissingVariable`.

## Sintaxe Mustache

- *Dot-notation*: `{{cliente.nome}}`, `{{pedido.total}}`, `{{.}}` (em `map[string]any`, `map[string]string` ou structs via nome do campo / tag `json`).
- Seções e loops: `{{#itens}}...{{/itens}}`.
- Seções invertidas: `{{^itens}}Vazio{{/itens}}`.
- Comentários: `{{! nota }}`.
- Partials: `{{> rodape}}`.
- Saída bruta: `{{{raw}}}` e `{{&raw}}`.

## Filtros nativos

| Filtro | Uso |
| --- | --- |
| `upper` | `{{nome \| upper}}` |
| `lower` | `{{slug \| lower}}` |
| `trim` | `{{texto \| trim}}` |
| `title` | `{{titulo \| title}}` |
| `truncate:<n>` | `{{texto \| truncate:80}}` |
| `default:"<val>"` | `{{apelido \| default:"Cliente"}}` |
| `money_brl` | `{{valor_centavos \| money_brl}}` (`int64` -> `R$ 1.234,56`, sem `float64`) |
| `date_br` | `{{data \| date_br}}` (`time.Time` ou RFC3339 -> `DD/MM/AAAA`) |

## Erros sentinela

- `ErrSyntax`
- `ErrMissingVariable`
- `ErrMaxDepthExceeded`
- `ErrMaxOutputExceeded`
- `ErrPartialNotFound`
- `ErrUnknownFilter`

## Exemplo rápido

```go
eng := tmpl.New(tmpl.WithStrictMissing(true))
out, err := eng.RenderHTML(
    `<p>Olá {{cliente.nome | title}}, total {{total | money_brl}}</p>`,
    map[string]any{
        "cliente": map[string]string{"nome": "ana"},
        "total":   int64(123456),
    },
)
```

## Validação

```bash
cd core/template
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```
