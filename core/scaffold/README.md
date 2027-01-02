# `core/scaffold`: Motor de Geração de Projetos e Arquivos por Templates

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/scaffold.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/scaffold)

O pacote `scaffold` oferece um motor determinístico de geração de projetos e arquivos a partir de árvores `fs.FS` e `text/template`, com interpolação de caminhos e conteúdos, helpers de formatação embutidos, planejamento prévio sem escrita em disco (`DryRun`), políticas de conflito, proteção estrita contra path traversal e gravação atômica.

Construído exclusivamente com a biblioteca padrão do Go (`go 1.27`), sem dependências externas.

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

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/scaffold
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/scaffold`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas biblioteca padrão do Go (zero dependências externas).

---

## Arquitetura e Segurança

- **Separação entre `Plan` e `Apply`:** `Plan` calcula todas as ações (`ActionCreate`, `ActionUpdate`, `ActionSkip`) em memória sem tocar no disco, permitindo previews (`--dry-run`) e confirmações antes de escrever.
- **Proteção contra path traversal:** qualquer caminho relativo interpolado que contenha `..`, caminho absoluto ou escape de `targetDir` é rejeitado com `ErrPathTraversal`.
- **Gravação atômica:** arquivos são gravados em um arquivo temporário no mesmo diretório e movidos via `os.Rename`, evitando arquivos truncados em caso de erro ou interrupção.
- **Compatibilidade com `embed.FS`:** aceita qualquer `fs.FS` (incluindo `embed.FS` para binários autocontidos e `fstest.MapFS` para testes offline).
- **Delimitadores customizáveis:** `WithDelims` evita conflitos ao gerar templates Go, workflows GitHub Actions ou arquivos frontend com `{{ }}`.

---

## Exemplos de Uso

### 1. Planejamento e Aplicação com `fstest.MapFS`

```go
package main

import (
	"fmt"
	"log"
	"testing/fstest"

	"github.com/promovaweb/go-sdk/core/scaffold"
)

func main() {
	src := fstest.MapFS{
		"{{.ModuleName | slug}}/main.go.tmpl": &fstest.MapFile{
			Data: []byte("package main\n\n// {{.ModuleName | pascal}}\nfunc main() {}\n"),
			Mode: 0o644,
		},
	}

	eng := scaffold.NewEngine()

	plan, err := eng.Plan(src, "./out", map[string]any{
		"ModuleName": "billing worker",
	}, scaffold.PlanOptions{
		Conflict: scaffold.SkipExisting,
	})
	if err != nil {
		log.Fatal(err)
	}

	report, err := eng.Apply(plan)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Criados: %v | Atualizados: %v | Ignorados: %v\n",
		report.Created, report.Updated, report.Skipped)
}
```

### 2. Delimitadores Personalizados e Política `FailOnConflict`

```go
package main

import (
	"errors"
	"fmt"
	"log"
	"testing/fstest"
	"text/template"

	"github.com/promovaweb/go-sdk/core/scaffold"
)

func main() {
	src := fstest.MapFS{
		".github/workflows/ci.yml.tmpl": &fstest.MapFile{
			Data: []byte("name: [[.Name]]\n# ${{ github.sha }} preservado\n"),
			Mode: 0o644,
		},
	}

	eng := scaffold.NewEngine(
		scaffold.WithDelims("[[", "]]"),
		scaffold.WithFuncMap(template.FuncMap{
			"trim": func(s string) string { return s },
		}),
	)

	plan, err := eng.Plan(src, "./out", map[string]any{"Name": "CI"}, scaffold.PlanOptions{
		Conflict: scaffold.FailOnConflict,
	})
	if err != nil {
		if errors.Is(err, scaffold.ErrConflict) {
			fmt.Println("Arquivo já existe; abortado com segurança.")
			return
		}
		log.Fatal(err)
	}
	fmt.Println("Ações planejadas:", len(plan.Actions))
}
```

---

## Referência Completa da API

### Engine e Opções

| Símbolo | Descrição |
| --- | --- |
| `NewEngine(opts ...Option) *Engine` | Cria motor com delimitadores `{{`/`}}`, sufixo `.tmpl` e helpers padrão |
| `WithDelims(left, right string)` | Define delimitadores personalizados |
| `WithFuncMap(funcs template.FuncMap)` | Registra ou sobrescreve funções de template |
| `WithTemplateSuffix(suffix string)` | Altera o sufixo de arquivos renderizados (padrão `.tmpl`) |

### Helpers Embutidos (`DefaultFuncMap`)

- **`lower`**: converte para minúsculas.
- **`upper`**: converte para maiúsculas.
- **`slug`**: converte para `kebab-case`.
- **`snake`**: converte para `snake_case`.
- **`camel`**: converte para `camelCase`.
- **`pascal`**: converte para `PascalCase`.

### Planejamento e Aplicação

- **`(*Engine) Plan(src fs.FS, targetDir string, vars map[string]any, opts PlanOptions) (*Plan, error)`**: calcula a lista ordenada de ações (`ActionCreate`, `ActionUpdate`, `ActionSkip`) interpolando caminhos e conteúdos sem modificar o disco.
- **`(*Engine) Apply(plan *Plan) (*Report, error)`** / **`Apply(plan *Plan) (*Report, error)`**: valida caminhos contra path traversal, aplica a política de conflito (`SkipExisting`, `Overwrite`, `FailOnConflict`) e grava atomicamente.

### Erros Sentinela

- **`ErrPathTraversal`**: tentativa de escapar de `targetDir` ou uso de `..` / caminho absoluto.
- **`ErrConflict`**: arquivo já existente sob a política `FailOnConflict`.
- **`ErrInvalidPlan`**: plano nulo, `targetDir` vazio ou política inválida.
- **`ErrTemplateRender`**: erro de sintaxe ou variável ausente ao renderizar template.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd core/scaffold && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
