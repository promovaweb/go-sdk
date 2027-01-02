# `core/spec`: Parser, Validador e Índice de Especificações Markdown

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/spec.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/spec)

O pacote `spec` oferece parser de especificações técnicas em Markdown com frontmatter YAML, extração de checklists de tarefas com cálculo de progresso, validação de metadados obrigatórios, carregamento ordenado de diretórios via `io/fs` e renderização de tabela de índice em Markdown.

Construído com a biblioteca padrão do Go (`go 1.27`), sem dependências externas. É útil para pipelines de documentação, verificadores de CI, ferramentas de planejamento técnico e CLIs que acompanham specs versionadas junto ao código.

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
go get github.com/promovaweb/go-sdk/core/spec
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/spec`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas biblioteca padrão do Go (zero dependências externas).

---

## Arquitetura e Segurança

- **Parser estrito de frontmatter:** frontmatters iniciados com `---` sem fechamento retornam `ErrUnclosedFrontmatter`; linhas malformadas retornam `ErrInvalidFrontmatter`.
- **Checklists conscientes de blocos de código:** itens `- [ ]` ou `- [x]` dentro de cercas Markdown (```` ``` ````) são ignorados no cálculo de `Progress`.
- **Compatibilidade com `io/fs`:** `LoadDir` opera sobre qualquer `fs.FS` (`os.DirFS`, `embed.FS`, `fstest.MapFS`), facilitando validação offline e embutida em binários.
- **Ordenação determinística:** os documentos retornados por `LoadDir` são ordenados por `ID`, garantindo índices Markdown reprodutíveis.

---

## Exemplos de Uso

### 1. Carregar Diretório, Validar e Renderizar Índice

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

### 2. Validar um Único Arquivo em Pipeline de CI

```go
package main

import (
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/core/spec"
)

func main() {
	doc, err := spec.ParseFile("docs/specs/0001-intro.md")
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro de parse: %v\n", err)
		os.Exit(1)
	}
	if errs := spec.Validate(doc); len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "inválido: %s\n", e)
		}
		os.Exit(1)
	}
	fmt.Printf("Spec %s OK: %.0f%% concluída (%d/%d)\n",
		doc.ID, doc.Progress.Percent, doc.Progress.Done, doc.Progress.Total)
}
```

---

## Referência Completa da API

### Tipos e Constantes

| Símbolo | Descrição |
| --- | --- |
| `StatusDraft` (`"draft"`) | Especificação em rascunho |
| `StatusReady` (`"ready"`) | Pronta para execução |
| `StatusInProgress` (`"in_progress"`) | Em andamento |
| `StatusDone` (`"done"`) | Concluída |
| `StatusBlocked` (`"blocked"`) | Bloqueada |
| `Document` | `ID`, `Slug`, `Title`, `Status`, `TargetRelease`, `Modules`, `Meta`, `Body`, `Tasks`, `Progress` |
| `Task` | Item de checklist (`Text`, `Done`, `Line`) |
| `Progress` | Métricas (`Total`, `Done`, `Pending`, `Percent`) |
| `ValidationError` | Erro com `Field`, `Message` e `Error() string` |

### Funções Principais

- **`Parse(r io.Reader) (*Document, error)`**: lê frontmatter YAML, corpo Markdown, checklists e calcula `Progress`.
- **`ParseFile(filePath string) (*Document, error)`**: abre um arquivo em disco e executa `Parse`.
- **`LoadDir(fsys fs.FS, dir string) ([]*Document, error)`**: carrega todos os arquivos `.md` de `dir` ordenados por `ID`.
- **`Validate(doc *Document) []ValidationError`**: exige `ID`, `Slug`, `Title` e `Status` válido.
- **`RenderIndex(docs []*Document) string`**: gera uma tabela Markdown listando as especificações e seu progresso.

### Erros Sentinela

- **`ErrNilReader`**: reader `nil` passado para `Parse`.
- **`ErrNilFS`**: `fs.FS` `nil` passado para `LoadDir`.
- **`ErrUnclosedFrontmatter`**: frontmatter iniciado com `---` sem fechamento.
- **`ErrInvalidFrontmatter`**: linha malformada no frontmatter YAML.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd core/spec && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `core/spec` (`github.com/promovaweb/go-sdk/core/spec`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Document`, `Task`, `Progress`, `ValidationError`.
- **Construtores e funções:** `Parse`, `ParseFile`, `LoadDir`, `Validate`, `RenderIndex`.
- **Métodos principais:** `Error`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/core/spec`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd core/spec && GOWORK=off go vet ./...
cd core/spec && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
