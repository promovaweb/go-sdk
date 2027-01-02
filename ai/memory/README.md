# `ai/memory`: Memória em 3 Camadas para Agentes de IA em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/memory.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/memory)

O pacote `memory` (`github.com/promovaweb/go-sdk/ai/memory`) implementa memória persistente em 3 camadas para agentes de IA e assistentes multi-tenant em Go, construído sobre `core/tenant` (isolamento *fail-closed*), `core/identity` (rastreamento de ator) e `ai` (`StructuredOutput` para extração automática).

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
go get github.com/promovaweb/go-sdk/ai/memory
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/memory`
- **Pacote Go:** `memory`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk` (`ai`, `core/identity`, `core/tenant`). Zero dependências externas e zero CGO.

---

## Arquitetura das 3 Camadas

1. **Memória de Longo Prazo por Sujeito (`Subject`):**
   - Escopo explícito por `SubjectKind`: `user`, `contact`, `company`, `account` ou `agent`.
   - Tipos de memória (`MemoryKind`): `fact`, `preference`, `episodic` e `correction`.
   - Upsert automático quando `(TenantID, Subject, Kind, Key)` já existe com `Key` não vazia.
   - Expiração por `ExpiresAt`, limpeza em lote (`PruneExpired`) e direito ao esquecimento LGPD (`ForgetSubject`).
2. **Memória Episódica de Correções:**
   - `RecordCorrection(ctx, agentID, input, wrongOutput, correctedOutput, rule)` registra lições aprendidas quando um humano corrige o agente.
   - `ListCorrections(ctx, agentID, limit)` recupera as regras mais recentes do agente no tenant.
   - `BuildContextPrompt(ctx, subject, agentID, limit)` gera um bloco Markdown pronto para injetar no system prompt de `ai/agents`.
3. **Extrator Automático Plugável (`Extractor`):**
   - Interface `Extractor` para integrar extratores customizados ou usar o `LLMExtractor` pronto.
   - `LLMExtractor` usa `ai.StructuredOutput` com JSON Schema para extrair fatos e preferências a partir de `[]ai.Message`.
   - `ExtractFromSession` executa a extração e salva automaticamente os itens via `Remember`.

---

## Isolamento Multi-Tenant *Fail-Closed*

Todas as operações do `Service` exigem um tenant válido no `context.Context` via `tenant.Require(ctx)`. Sem tenant válido, o serviço retorna `tenant.ErrMissingTenant` imediatamente antes de acessar o `Store`.

Quando há um ator autenticado no contexto (`core/identity`), o `Remember` grava automaticamente `metadata["actor_id"]` para auditoria.

---

## Exemplos de Uso

### 1. Memória de Longo Prazo (`Remember`, `Recall` e Upsert)

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/ai/memory"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := memory.NewService(memory.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	subj := memory.Subject{Kind: memory.SubjectUser, ID: "user_42"}

	_, err := svc.Remember(ctx, memory.MemoryItem{
		SubjectKind: subj.Kind,
		SubjectID:   subj.ID,
		Kind:        memory.KindPreference,
		Key:         "idioma",
		Content:     "Prefere respostas em português do Brasil.",
		Confidence:  0.95,
		Tags:        []string{"perfil", "idioma"},
	})
	if err != nil {
		panic(err)
	}

	// Upsert automático pela mesma (Subject, Kind, Key).
	_, _ = svc.Remember(ctx, memory.MemoryItem{
		SubjectKind: subj.Kind,
		SubjectID:   subj.ID,
		Kind:        memory.KindPreference,
		Key:         "idioma",
		Content:     "Prefere respostas diretas em português do Brasil.",
		Confidence:  0.98,
	})

	exp := time.Now().UTC().Add(24 * time.Hour)
	_, _ = svc.Remember(ctx, memory.MemoryItem{
		SubjectKind: subj.Kind,
		SubjectID:   subj.ID,
		Kind:        memory.KindFact,
		Key:         "plano",
		Content:     "Cliente do plano Pro anual.",
		ExpiresAt:   &exp,
	})

	items, err := svc.Recall(ctx, memory.RecallFilter{
		Subject: &subj,
		Query:   "português",
		Limit:   5,
	})
	if err != nil {
		panic(err)
	}
	for _, it := range items {
		fmt.Printf("[%s] %s: %s\n", it.Kind, it.Key, it.Content)
	}
}
```

### 2. Correções Humanas e `BuildContextPrompt` para `ai/agents`

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai/memory"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := memory.NewService(memory.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	subj := memory.Subject{Kind: memory.SubjectContact, ID: "contact_7"}
	_, _ = svc.Remember(ctx, memory.MemoryItem{
		SubjectKind: subj.Kind,
		SubjectID:   subj.ID,
		Kind:        memory.KindFact,
		Key:         "segmento",
		Content:     "E-commerce de moda",
	})

	_, _ = svc.RecordCorrection(
		ctx,
		"support-agent",
		"Qual o prazo de reembolso?",
		"O reembolso pode ser pedido em 30 dias.",
		"O reembolso pode ser pedido em até 7 dias corridos.",
		"Nunca informe prazo de reembolso diferente de 7 dias corridos.",
	)

	prompt, err := svc.BuildContextPrompt(ctx, subj, "support-agent", 10)
	if err != nil {
		panic(err)
	}
	fmt.Println(prompt)
}
```

### 3. Extração Automática ao Fim da Sessão (`LLMExtractor`)

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/memory"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	provider := ai.NewMockProvider("local").WithResponses(ai.ChatResponse{
		ID:    "resp_1",
		Model: "fast-v1",
		Message: ai.AssistantMessage(
			`{"items":[{"kind":"preference","key":"canal","content":"Prefere atendimento pelo WhatsApp","confidence":0.92}]}`,
		),
	})

	extractor := memory.NewLLMExtractor(provider, "fast-v1")
	svc := memory.NewService(memory.NewMemoryStore(), memory.WithExtractor(extractor))
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	saved, err := svc.ExtractFromSession(
		ctx,
		memory.Subject{Kind: memory.SubjectContact, ID: "contact_9"},
		"session_123",
		[]ai.Message{ai.UserMessage("Pode me chamar sempre pelo WhatsApp?")},
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Extraídos e salvos: %d\n", len(saved))
}
```

---

## Migrations SQL e `SQLStore`

O módulo embute o DDL compatível com PostgreSQL e SQLite via `//go:embed`:

- `memory.Migrations() fs.FS` expõe `0001_create_memory_tables.sql`.
- Tabelas criadas: `ai_memory_items` e `ai_memory_corrections`, ambas com `tenant_id NOT NULL` e índices compostos por `tenant_id`.
- `memory.NewSQLStore(db)` usa placeholders `?` (SQLite, MySQL, D1).
- `memory.NewSQLStore(db, memory.WithPostgresPlaceholders())` usa placeholders `$1, $2, ...` (PostgreSQL).

```go
sqlBytes, err := fs.ReadFile(memory.Migrations(), "0001_create_memory_tables.sql")
if err != nil {
	panic(err)
}
if _, err := db.Exec(string(sqlBytes)); err != nil {
	panic(err)
}

store := memory.NewSQLStore(db, memory.WithPostgresPlaceholders())
svc := memory.NewService(store)
```

---

## Referência Rápida da API

- `NewService(store Store, opts ...Option) *Service`
- Opções do serviço: `WithClock`, `WithExtractor`, `WithIDGenerator`
- `Remember(ctx, item MemoryItem) (MemoryItem, error)`
- `Recall(ctx, filter RecallFilter) ([]MemoryItem, error)`
- `Update(ctx, item MemoryItem) (MemoryItem, error)`
- `Forget(ctx, id string) error`
- `ForgetSubject(ctx, subject Subject) (int64, error)` (LGPD)
- `PruneExpired(ctx) (int64, error)`
- `RecordCorrection(ctx, agentID, input, wrongOutput, correctedOutput, rule string) (CorrectionRecord, error)`
- `ListCorrections(ctx, agentID string, limit int) ([]CorrectionRecord, error)`
- `BuildContextPrompt(ctx, subject Subject, agentID string, limit int) (string, error)`
- `ExtractFromSession(ctx, subject Subject, sessionID string, messages []ai.Message) ([]MemoryItem, error)`
- Erros sentinela: `ErrNotFound`, `ErrInvalidSubject`, `ErrInvalidMemory`, `ErrNilDB`

---

## Testes Offline

```bash
go vet ./...
go test -race -v ./...
```

Todos os testes rodam 100% offline, sem CGO e sem chamadas de rede. O `SQLStore` é validado com um driver `database/sql/driver` em memória cobrindo `?` (SQLite) e `$1` (PostgreSQL).

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.
