# `core/template`: Motor de Templates Estilo Mustache em Stdlib Pura

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/template.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/template)

O pacote `tmpl` (`github.com/promovaweb/go-sdk/core/template`) implementa um motor de templates estilo Mustache, *logic-less*, seguro e escrito 100% na biblioteca padrão do Go (`go 1.27`, zero dependências externas e zero CGO).

Ele foi projetado para atender e-mails transacionais (`infra/mail`), notificações (`infra/notify`), prompts de IA (`ai/prompts`), propostas comerciais (`modules/crm`), respostas padrão (`modules/companycontext`) e payloads de webhook sem expor execução arbitrária de código dentro do template.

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
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Instalação e Requisitos

```bash
go get github.com/promovaweb/go-sdk/core/template
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/template`
- **Pacote Go:** `tmpl`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (100% stdlib pura, sem CGO)

---

## Recursos Principais

1. **Interpolação com *dot-notation***:
   - Navega em `map[string]any`, `map[string]string` e structs Go (via `reflect` por nome de campo exportado ou tag `json`).
   - Suporta `{{cliente.nome}}`, `{{pedido.total}}` e o marcador de item atual `{{.}}` dentro de loops.
2. **Escape HTML automático (anti-XSS)**:
   - `RenderHTML(src, data)` escapa automaticamente `{{var}}` usando `html.EscapeString`.
   - Saída bruta explícita apenas com `{{{var}}}` ou `{{&var}}`.
   - `RenderText(src, data)` renderiza texto puro sem escape HTML (ideal para WhatsApp, SMS e prompts).
3. **Seções, Loops, Invertidas, Comentários e Partials**:
   - Seções condicionais e loops: `{{#itens}}...{{/itens}}`.
   - Seções invertidas (fallback quando vazio ou falso): `{{^itens}}Sem itens{{/itens}}`.
   - Comentários ignorados na saída: `{{! nota interna }}`.
   - Partials reutilizáveis: `{{> rodape}}` via `WithPartials(loader)` ou `WithPartialsFS(fsys)`.
4. **Filtros nativos e extensíveis (`RegisterFilter`)**:
   - Encadeamento por pipe: `{{nome | trim | upper}}`.
   - Nativos: `upper`, `lower`, `trim`, `title`, `truncate:<n>`, `default:"<val>"`, `money_brl` (inteiro em centavos, sem `float64`) e `date_br` (`time.Time` ou RFC3339 para `DD/MM/AAAA`).
5. **Introspecção e validação**:
   - `ExtractVariables(src)` devolve a lista ordenada e deduplicada de variáveis exigidas.
   - `ValidateVars(src, data)` retorna `ErrMissingVariable` se faltar alguma variável antes do envio.
   - `WithStrictMissing(true)` faz a própria renderização falhar se faltar algum dado obrigatório.
6. **Proteção contra abuso**:
   - `WithMaxDepth(n)` (padrão `16`) interrompe ciclos infinitos de partials com `ErrMaxDepthExceeded`.
   - `WithMaxOutputBytes(n)` (padrão `1 MiB`) barra *template bombs* com `ErrMaxOutputExceeded`.

---

## Tabela de Opções (`Option`)

| Opção | Padrão | Descrição |
| --- | --- | --- |
| `WithStrictMissing(bool)` | `false` | Falha com `ErrMissingVariable` se uma variável não existir (a menos que tenha filtro `default`). |
| `WithMaxDepth(int)` | `16` | Profundidade máxima de aninhamento de partials. |
| `WithMaxOutputBytes(int)` | `1048576` (1 MiB) | Tamanho máximo permitido para a saída renderizada. |
| `WithPartials(PartialLoader)` | `nil` | Função customizada para carregar partials pelo nome. |
| `WithPartialsFS(fs.FS)` | `nil` | Carrega partials de um `fs.FS` tentando `<nome>`, `.mustache`, `.html` e `.txt`. |

---

## Filtros Nativos

| Filtro | Argumento | Entrada esperada | Saída |
| --- | --- | --- | --- |
| `upper` | — | qualquer valor | Texto em maiúsculas |
| `lower` | — | qualquer valor | Texto em minúsculas |
| `trim` | — | qualquer valor | Remove espaços nas extremidades |
| `title` | — | qualquer valor | Capitaliza a inicial de cada palavra |
| `truncate:<n>` | inteiro `>= 0` | qualquer valor | Corta em até `n` runas |
| `default:"<val>"` | string | qualquer valor | Usa `<val>` se ausente, vazio ou falso |
| `money_brl` | — | `int64` / inteiro em centavos | Formata como `R$ 1.234,56` sem `float64` |
| `date_br` | — | `time.Time` ou string RFC3339 | Formata como `DD/MM/AAAA` |

---

## Erros Sentinela

| Erro | Quando ocorre |
| --- | --- |
| `ErrSyntax` | Tag não fechada, seção descasada, expressão vazia ou argumento de filtro inválido. |
| `ErrMissingVariable` | Variável ausente em `ValidateVars` ou em renderização com `WithStrictMissing(true)`. |
| `ErrMaxDepthExceeded` | Aninhamento de partials atingiu `MaxDepth` (inclui ciclos). |
| `ErrMaxOutputExceeded` | A saída ultrapassou `MaxOutputBytes`. |
| `ErrPartialNotFound` | Partial não encontrada ou sem `PartialLoader` configurado. |
| `ErrUnknownFilter` | Filtro referenciado no pipe não está registrado no `Engine`. |

---

## Exemplos de Uso

### 1. E-mail HTML seguro com anti-XSS, *dot-notation* e filtros

```go
package main

import (
	"fmt"
	"time"

	tmpl "github.com/promovaweb/go-sdk/core/template"
)

type Cliente struct {
	Nome string `json:"nome"`
}

type Pedido struct {
	Cliente Cliente   `json:"cliente"`
	Total   int64     `json:"total"`
	Data    time.Time `json:"data"`
}

func main() {
	eng := tmpl.New(tmpl.WithStrictMissing(true))
	src := `<h1>Olá, {{cliente.nome | title}}</h1>
<p>Pedido de {{data | date_br}} no valor de <strong>{{total | money_brl}}</strong>.</p>`

	html, err := eng.RenderHTML(src, Pedido{
		Cliente: Cliente{Nome: "maria silva"},
		Total:   123456,
		Data:    time.Date(2027, 1, 15, 10, 0, 0, 0, time.UTC),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(html)
}
```

### 2. Mensagem de texto com loops, seção invertida e partials via `fs.FS`

```go
package main

import (
	"fmt"
	"testing/fstest"

	tmpl "github.com/promovaweb/go-sdk/core/template"
)

func main() {
	fsys := fstest.MapFS{
		"rodape.mustache": &fstest.MapFile{Data: []byte("-- Equipe {{empresa}}")},
	}
	eng := tmpl.New(tmpl.WithPartialsFS(fsys))

	src := `Itens do pedido:
{{#itens}}- {{.}}
{{/itens}}{{^itens}}(nenhum item)
{{/itens}}{{> rodape}}`

	txt, err := eng.RenderText(src, map[string]any{
		"itens":   []string{"Plano Pro", "Adicional Storage"},
		"empresa": "Promovaweb",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(txt)
}
```

### 3. Validação prévia, `ExtractVariables` e filtro customizado

```go
package main

import (
	"errors"
	"fmt"
	"strings"

	tmpl "github.com/promovaweb/go-sdk/core/template"
)

func main() {
	eng := tmpl.New()
	eng.RegisterFilter("mask_email", func(val any, _ string) (any, error) {
		s := fmt.Sprint(val)
		user, domain, ok := strings.Cut(s, "@")
		if !ok || len(user) == 0 {
			return s, nil
		}
		return user[:1] + "***@" + domain, nil
	})

	src := `Olá {{nome | default:"Cliente"}}, enviamos para {{email | mask_email}}.`
	fmt.Println("Variáveis:", tmpl.ExtractVariables(src))

	err := tmpl.ValidateVars(src, map[string]any{"nome": "João"})
	if errors.Is(err, tmpl.ErrMissingVariable) {
		fmt.Println("Falta variável obrigatória:", err)
	}

	out, err := eng.RenderText(src, map[string]any{"email": "joao@empresa.com.br"})
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
}
```

---

## Concorrência

O `Engine` é seguro para uso concorrente por múltiplas goroutines após a criação. O registro de filtros (`RegisterFilter`) é protegido por `sync.RWMutex`, e cada chamada de `RenderHTML` / `RenderText` mantém seu próprio estado de renderização isolado.

---

## Testes Offline

Os testes não acessam rede nem sistema de arquivos real:

```bash
cd core/template
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

---

## Licença

Distribuído sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório `go-sdk`.
