# Módulo `core/template` (`tmpl`)

Motor de templates estilo Mustache em biblioteca padrão pura do Go (`go 1.27`), sem dependências externas e sem CGO. Ideal para renderizar e-mails, notificações, prompts de IA, propostas e webhooks de forma segura e *logic-less*.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/template
```

## Quando usar

- **E-mails HTML (`infra/mail`)**: use `RenderHTML` para garantir escape automático anti-XSS em `{{var}}` e libere HTML explícito apenas em `{{{var}}}` ou `{{&var}}`.
- **WhatsApp, SMS e prompts (`infra/notify`, `ai/prompts`)**: use `RenderText` para evitar entidades HTML indesejadas em canais de texto puro.
- **Templates vindos de usuários ou banco de dados**: use `WithMaxDepth` e `WithMaxOutputBytes` para impedir recursão infinita de partials e *template bombs*.
- **Validação antes do disparo**: use `ExtractVariables` e `ValidateVars` (ou `WithStrictMissing(true)`) para garantir que nenhuma mensagem saia com variáveis em branco.

## Sintaxe suportada

| Construção | Exemplo | Comportamento |
| --- | --- | --- |
| Interpolação | `{{cliente.nome}}` | Resolve via *dot-notation* em maps ou structs (`reflect` por nome de campo ou tag `json`). |
| Item atual | `{{.}}` | Em loops, referencia o item atual da pilha de contexto. |
| Saída bruta | `{{{html}}}` ou `{{&html}}` | Ignora o escape HTML mesmo dentro de `RenderHTML`. |
| Seção / Loop | `{{#itens}}...{{/itens}}` | Renderiza uma vez para valores truthy ou repete para slices/arrays. |
| Seção invertida | `{{^itens}}Vazio{{/itens}}` | Renderiza quando o valor é ausente, falso ou vazio. |
| Comentário | `{{! nota }}` | Ignorado na saída final e em `ExtractVariables`. |
| Partial | `{{> rodape}}` | Carrega template reutilizável via `PartialLoader` ou `fs.FS`. |
| Filtro | `{{valor \| money_brl}}` | Aplica transformação encadeada por `\|`. |

## Filtros integrados

- `upper`: converte para maiúsculas.
- `lower`: converte para minúsculas.
- `trim`: remove espaços nas pontas.
- `title`: capitaliza a primeira letra de cada palavra.
- `truncate:<n>`: limita a saída a `n` runas.
- `default:"<val>"`: retorna `<val>` quando ausente, vazio ou falso.
- `money_brl`: formata `int64` (centavos) como `R$ 1.234,56` sem usar `float64`.
- `date_br`: formata `time.Time` ou string RFC3339 como `DD/MM/AAAA`.

Filtros personalizados são registrados com `eng.RegisterFilter(nome, fn)`.

## Exemplo completo

```go
package main

import (
	"fmt"
	"testing/fstest"
	"time"

	tmpl "github.com/promovaweb/go-sdk/core/template"
)

func main() {
	fsys := fstest.MapFS{
		"assinatura.html": &fstest.MapFile{
			Data: []byte(`<p>Atenciosamente,<br>{{empresa}}</p>`),
		},
	}

	eng := tmpl.New(
		tmpl.WithStrictMissing(true),
		tmpl.WithMaxDepth(8),
		tmpl.WithMaxOutputBytes(64*1024),
		tmpl.WithPartialsFS(fsys),
	)

	src := `<p>Olá, {{cliente.nome | default:"Cliente" | title}}!</p>
<p>Total: {{total | money_brl}} em {{data | date_br}}.</p>
<ul>{{#itens}}<li>{{.}}</li>{{/itens}}</ul>
{{^itens}}<p>Sem itens.</p>{{/itens}}
{{> assinatura}}`

	out, err := eng.RenderHTML(src, map[string]any{
		"cliente": map[string]any{"nome": "ana souza"},
		"total":   int64(250000),
		"data":    time.Date(2027, 2, 10, 0, 0, 0, 0, time.UTC),
		"itens":   []string{"Item A", "Item B"},
		"empresa": "Promovaweb",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
}
```

## Erros sentinela

| Erro | Significado |
| --- | --- |
| `tmpl.ErrSyntax` | Sintaxe inválida no template ou argumento inválido de filtro. |
| `tmpl.ErrMissingVariable` | Variável obrigatória ausente no contexto de dados. |
| `tmpl.ErrMaxDepthExceeded` | Profundidade máxima de partials ultrapassada (ciclo). |
| `tmpl.ErrMaxOutputExceeded` | Tamanho de saída ultrapassou `MaxOutputBytes`. |
| `tmpl.ErrPartialNotFound` | Partial solicitada não encontrada ou loader ausente. |
| `tmpl.ErrUnknownFilter` | Filtro usado no pipe não registrado no `Engine`. |

## Segurança e limites

- **Anti-XSS por padrão**: `RenderHTML` escapa todas as tags `{{var}}`. Use `{{{var}}}` e `{{&var}}` apenas para conteúdo confiável.
- **Anti recursão infinita**: `MaxDepth` padrão é `16`.
- **Anti *template bomb***: `MaxOutputBytes` padrão é `1 MiB`.
- **Thread-safe**: uma instância de `Engine` pode ser reutilizada entre goroutines.

## Validação local

```bash
cd core/template
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```
