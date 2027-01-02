# `knowledge`: Base de Conhecimento Multi-Tenant sobre Gemini File Search

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/knowledge.svg)](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/knowledge)

O pacote `knowledge` fornece uma base de conhecimento multi-tenant fail-closed sobre `ai/filesearch/gemini` (ou backends plugáveis via `SearchBackend`), com controle de visibilidade e permissões, deduplicação por SHA-256, versionamento automático de documentos, citações de fundamentação, log de consumo plugável e persistência em memória ou `*sql.DB` (zero dependências externas).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/knowledge
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/knowledge`
- **Versão mínima do Go:** `go 1.27`
- **Dependências internas:** `ai/filesearch/gemini`, `core/identity`, `core/tenant`, `runtime/events`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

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

## Recursos Principais

- **Isolamento multi-tenant fail-closed:** todas as operações exigem um tenant válido em `context.Context` via `tenant.Require(ctx)`.
- **Backend plugável (`SearchBackend`):** inclui `GeminiBackend` (wrapper direto sobre `*gemini.Client` de `ai/filesearch/gemini`) e `MemoryBackend` thread-safe para testes 100% offline.
- **Visibilidade e permissões:** suporta `public`, `account`, `internal` e `restricted`, além de `AllowedRoles` e `AccessCheckerFunc` customizável.
- **Deduplicação SHA-256 e versionamento:** evita reindexação de arquivos idênticos na mesma base e incrementa `Version` automaticamente quando o mesmo `Filename` recebe novo conteúdo.
- **Consultas RAG com citações e telemetria:** retorna `Answer`, `Citations`, `TokensUsed`, `LatencyMs` e `CostMicroCents`, persiste `QueryLog`, aceita feedback via `RateQuery` e agrega métricas em `GetUsageStats`.
- **Contabilização plugável (`UsageRecorderFunc`):** integra facilmente com módulos de cobrança como `modules/billing`.
- **Persistência flexível e migrações embarcadas:** `MemoryStore`, `SQLStore` sobre `*sql.DB` (SQLite e PostgreSQL, zero CGO) e `Migrations() fs.FS`.

---

## Exemplo de Uso

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/knowledge"
)

func main() {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:    "user-1",
		Type:  identity.TypeUser,
		Roles: []string{"support"},
	})

	svc := knowledge.NewService(
		knowledge.NewMemoryStore(),
		knowledge.NewMemoryBackend(),
		knowledge.WithUsageRecorder(func(ctx context.Context, log knowledge.QueryLog) error {
			fmt.Printf("Uso registrado: tokens=%d base=%s\n", log.TokensUsed, log.BaseID)
			return nil
		}),
	)

	base, err := svc.CreateBase(ctx, knowledge.CreateBaseInput{
		Name:       "Base de Suporte",
		Visibility: knowledge.VisibilityInternal,
	})
	if err != nil {
		panic(err)
	}

	_, err = svc.UploadDocument(ctx, knowledge.UploadDocumentInput{
		BaseID:   base.ID,
		Title:    "Política de Reembolso",
		Filename: "reembolso.txt",
		Data:     []byte("O reembolso pode ser solicitado em até 30 dias."),
	})
	if err != nil {
		panic(err)
	}

	res, err := svc.Query(ctx, knowledge.QueryRequest{
		BaseIDs:  []string{base.ID},
		Question: "Qual o prazo de reembolso?",
		AgentID:  "support-bot",
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("Resposta: %s (citações=%d)\n", res.Answer, len(res.Citations))
}
```

---

## Eventos Publicados (`runtime/events`)

- `knowledge.base.created`
- `knowledge.base.deleted`
- `knowledge.document.indexed`
- `knowledge.document.deleted`
- `knowledge.query.executed`
- `knowledge.query.rated`

---

## Testes

```bash
cd modules/knowledge && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT
