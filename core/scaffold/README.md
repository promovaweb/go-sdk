# `scaffold`: Motor de Geração de Projetos e Arquivos por Templates

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/scaffold.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/scaffold)

O pacote `scaffold` oferece um motor determinístico de geração de projetos e arquivos a partir de árvores `fs.FS` e `text/template`, com interpolação de caminhos e conteúdos, helpers de formatação embutidos, planejamento prévio sem escrita em disco (`DryRun`), políticas de conflito, proteção estrita contra path traversal e gravação atômica.

Construído exclusivamente com a biblioteca padrão do Go (`go 1.27`), sem dependências externas.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/scaffold
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/scaffold`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas biblioteca padrão do Go.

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

## Exemplo Completo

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

---

## Referência da API

### Engine e Opções

- **`NewEngine(opts ...Option) *Engine`**: cria um motor com delimitadores padrão (`{{` e `}}`), sufixo `.tmpl` e helpers embutidos.
- **`WithDelims(left, right string)`**: configura delimitadores personalizados para evitar conflitos com sintaxes como GitHub Actions ou Go templates embutidos.
- **`WithFuncMap(funcs template.FuncMap)`**: registra ou sobrescreve funções disponíveis nos templates.
- **`WithTemplateSuffix(suffix string)`**: altera o sufixo de arquivos renderizados como template (padrão `.tmpl`).

### Helpers Embutidos (`DefaultFuncMap`)

- **`lower`**: converte para minúsculas.
- **`upper`**: converte para maiúsculas.
- **`slug`**: converte para `kebab-case`.
- **`snake`**: converte para `snake_case`.
- **`camel`**: converte para `camelCase`.
- **`pascal`**: converte para `PascalCase`.

### Planejamento e Aplicação

- **`(*Engine) Plan(src fs.FS, targetDir string, vars map[string]any, opts PlanOptions) (*Plan, error)`**: calcula a lista ordenada de ações (`ActionCreate`, `ActionUpdate`, `ActionSkip`) interpolando caminhos e conteúdos sem modificar o disco.
- **`(*Engine) Apply(plan *Plan) (*Report, error)`** / **`Apply(plan *Plan) (*Report, error)`**: valida estritamente todos os caminhos contra path traversal, aplica a política de conflito (`SkipExisting`, `Overwrite`, `FailOnConflict`) e grava cada arquivo de forma atômica (arquivo temporário + `os.Rename`).

### Erros Sentinela

- **`ErrPathTraversal`**: tentativa de escapar de `targetDir` ou uso de `..` / caminho absoluto.
- **`ErrConflict`**: arquivo já existente sob a política `FailOnConflict`.
- **`ErrInvalidPlan`**: plano nulo, `targetDir` vazio ou política inválida.
- **`ErrTemplateRender`**: erro de sintaxe ou variável ausente ao renderizar template.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

