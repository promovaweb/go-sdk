# `knowledge`: Base de Conhecimento Multi-Tenant sobre Gemini File Search

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/knowledge.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/knowledge)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../LICENSE)

O pacote `knowledge` fornece uma base de conhecimento multi-tenant
fail-closed sobre `ai/filesearch/gemini` (ou backends plugáveis via
`SearchBackend`), com controle de visibilidade e permissões, deduplicação por
SHA-256, versionamento automático de documentos, citações de fundamentação,
log de consumo plugável e persistência em memória ou `*sql.DB` (zero
dependências externas).

Use este módulo quando sua aplicação precisar de:

- Bases RAG isoladas por tenant com suporte a múltiplas visibilidades.
- Deduplicação por conteúdo (SHA-256) e versionamento automático por arquivo.
- Citações verificáveis, telemetria de tokens/latência e avaliação das respostas.
- Contabilização de consumo plugável para cobrança por uso.
- Testes 100% offline usando `MemoryStore` e `MemoryBackend`.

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

## Instalação e Dependências

Requer Go 1.27 ou superior:

```bash
go get github.com/promovaweb/go-sdk/modules/knowledge
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/knowledge`
- **Dependências internas:** `ai/filesearch/gemini`, `core/identity`, `core/tenant`, `runtime/events`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Toda operação de `Service` exige um tenant válido em `context.Context` via
`tenant.Require(ctx)`. Sem tenant, retorna `tenant.ErrMissingTenant`.

### Visibilidade e Controle de Acesso

Bases suportam os níveis `public`, `account`, `internal` e `restricted`, além
de `AllowedRoles` e função `AccessCheckerFunc` customizada para autorização
fina antes de listar documentos ou executar consultas RAG.

### Deduplicação e Versionamento

O conteúdo enviado em `UploadDocument` tem seu SHA-256 calculado
automaticamente. Arquivos idênticos na mesma base não são reindexados; quando
um mesmo `Filename` recebe novo conteúdo, `Version` é incrementado.

### Arquitetura do Pacote

```text
modules/knowledge/
  types.go       -> KnowledgeBase, Document, QueryRequest, QueryLog, UsageStats
  backend.go     -> SearchBackend, GeminiBackend e MemoryBackend
  service.go     -> Service, opções With*, permissões, consultas e telemetria
  store.go       -> interface Store e MemoryStore thread-safe
  sql_store.go   -> SQLStore sobre *sql.DB (PostgreSQL e SQLite)
  migrations.go  -> Migrations() fs.FS embutido via //go:embed
```

---

## Exemplos de Uso

### 1. Criar Base, Indexar Documento e Consultar (Offline)

```go
package main

import (
	"context"
	"fmt"
	"log"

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
		knowledge.WithUsageRecorder(func(_ context.Context, q knowledge.QueryLog) error {
			fmt.Printf("Uso: tokens=%d base=%s\n", q.TokensUsed, q.BaseID)
			return nil
		}),
	)

	base, err := svc.CreateBase(ctx, knowledge.CreateBaseInput{
		Name:       "Base de Suporte",
		Visibility: knowledge.VisibilityInternal,
	})
	if err != nil {
		log.Fatal(err)
	}

	_, err = svc.UploadDocument(ctx, knowledge.UploadDocumentInput{
		BaseID:   base.ID,
		Title:    "Política de Reembolso",
		Filename: "reembolso.txt",
		Data:     []byte("O reembolso pode ser solicitado em até 30 dias."),
	})
	if err != nil {
		log.Fatal(err)
	}

	res, err := svc.Query(ctx, knowledge.QueryRequest{
		BaseIDs:  []string{base.ID},
		Question: "Qual o prazo de reembolso?",
		AgentID:  "support-bot",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Resposta: %s (citações=%d)\n", res.Answer, len(res.Citations))
}
```

### 2. Feedback e Métricas de Consumo

```go
// Avalia a resposta registrada no QueryLog
if err := svc.RateQuery(ctx, res.QueryID, 5, "Resposta objetiva"); err != nil {
	return err
}
// Consulta métricas agregadas de tokens, latência e custo
stats, err := svc.GetUsageStats(ctx, base.ID)
if err != nil {
	return err
}
fmt.Printf("Consultas: %d | Tokens: %d\n", stats.TotalQueries, stats.TotalTokens)
```

### 3. Produção com `GeminiBackend`

```go
backend := knowledge.NewGeminiBackend(geminiClient)
svc := knowledge.NewService(
	sqlStore,
	backend,
	knowledge.WithEventBus(bus),
)
```

---

## Persistência SQL, Migrations e Laravel

```go
migrator := db.NewMigrator(database)
if err := migrator.Apply(knowledge.Migrations()); err != nil {
	return err
}
store, err := knowledge.NewSQLStore(
	database,
	knowledge.WithPostgresPlaceholders(),
)
if err != nil {
	return err
}
svc := knowledge.NewService(store, backend)
```

Para exportar as migrations para Laravel:

```bash
gosdk migrations export --modules knowledge --format laravel
```

---

## Referência Completa da API

### Opções de `NewService(store Store, backend SearchBackend, opts ...Option)`

| Opção | Descrição |
| --- | --- |
| `WithEventBus(bus *events.Bus)` | Publica eventos de domínio. |
| `WithUsageRecorder(fn UsageRecorderFunc)` | Registra consumo de consultas para cobrança. |
| `WithAccessChecker(fn AccessCheckerFunc)` | Define verificação customizada de permissão. |
| `WithClock(fn func() time.Time)` | Substitui o relógio em testes. |
| `WithIDGenerator(fn func() string)` | Substitui o gerador de IDs. |

### Métodos Principais de `Service`

- `CreateBase`, `GetBase`, `ListBases`, `DeleteBase`.
- `UploadDocument`, `ListDocuments`, `DeleteDocument`.
- `Query`, `RateQuery`, `GetUsageStats`.

### Eventos Publicados (`runtime/events`)

- `knowledge.base.created`
- `knowledge.base.deleted`
- `knowledge.document.indexed`
- `knowledge.document.deleted`
- `knowledge.query.executed`
- `knowledge.query.rated`

---

## Testes Offline

```bash
cd modules/knowledge && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT License. Consulte o arquivo [LICENSE](../../LICENSE) para mais detalhes.
