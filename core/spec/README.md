# `spec`: Parser, Validador e Índice de Especificações Markdown

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/spec.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/spec)

O pacote `spec` oferece parser de especificações técnicas em Markdown com frontmatter YAML, extração de checklists de tarefas com cálculo de progresso, validação de metadados obrigatórios, carregamento ordenado de diretórios via `io/fs` e renderização de tabela de índice em Markdown.

Construído com a biblioteca padrão do Go (`go 1.27`), sem dependências externas.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/spec
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/spec`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas a biblioteca padrão do Go.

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

	"github.com/promovaweb/go-sdk/core/spec"
)

func main() {
	fsys := fstest.MapFS{
		"specs/0048-spec.md": &fstest.MapFile{
			Data: []byte(`---
id: "0048"
slug: core-spec
title: Módulo core/spec
status: in_progress
target_release: v0.15.0
modules:
  - core/spec
---

# Spec 0048

- [x] Implementar parser
- [ ] Publicar documentação
`),
		},
	}

	docs, err := spec.LoadDir(fsys, "specs")
	if err != nil {
		log.Fatal(err)
	}

	for _, doc := range docs {
		if errs := spec.Validate(doc); len(errs) > 0 {
			log.Fatalf("spec %s inválida: %v", doc.ID, errs)
		}
	}

	fmt.Print(spec.RenderIndex(docs))
}
```

---

## Referência da API

### Tipos e Constantes

- **Status válidos:** `StatusDraft` (`"draft"`), `StatusReady` (`"ready"`), `StatusInProgress` (`"in_progress"`), `StatusDone` (`"done"`), `StatusBlocked` (`"blocked"`).
- **`Document`**: representa uma especificação com `ID`, `Slug`, `Title`, `Status`, `TargetRelease`, `Modules`, `Meta`, `Body`, `Tasks` e `Progress`.
- **`Task`**: item de checklist Markdown (`- [ ]`, `- [x]`, `- [X]`) com `Text`, `Done` e `Line` (número da linha no arquivo).
- **`Progress`**: métricas `Total`, `Done`, `Pending` e `Percent`.
- **`ValidationError`**: erro de validação com `Field`, `Message` e método `Error() string`.

### Funções Principais

- **`Parse(r io.Reader) (*Document, error)`**: lê frontmatter YAML, corpo Markdown, checklists (ignorando blocos de código cercados) e calcula `Progress`.
- **`ParseFile(filePath string) (*Document, error)`**: abre um arquivo em disco e executa `Parse`.
- **`LoadDir(fsys fs.FS, dir string) ([]*Document, error)`**: carrega todos os arquivos `.md` de `dir` ordenados por `ID`.
- **`Validate(doc *Document) []ValidationError`**: exige `ID`, `Slug`, `Title` e `Status` válido.
- **`RenderIndex(docs []*Document) string`**: gera uma tabela Markdown limpa listando as especificações e seu progresso.

### Erros Sentinela

- **`ErrNilReader`**: reader `nil` passado para `Parse`.
- **`ErrNilFS`**: `fs.FS` `nil` passado para `LoadDir`.
- **`ErrUnclosedFrontmatter`**: frontmatter iniciado com `---` sem fechamento.
- **`ErrInvalidFrontmatter`**: linha malformada no frontmatter YAML.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

