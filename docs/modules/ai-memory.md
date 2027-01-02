# Módulo `ai/memory`

O módulo `github.com/promovaweb/go-sdk/ai/memory` (pacote `memory`) oferece memória persistente em 3 camadas para agentes de IA em Go, com isolamento multi-tenant *fail-closed* sobre `core/tenant` e rastreamento de ator via `core/identity`.

## Quando usar

Use `ai/memory` quando agentes ou assistentes precisam:

- Lembrar fatos e preferências entre sessões de um usuário, contato, empresa, conta ou agente.
- Registrar correções humanas como regras reutilizáveis no prompt do sistema.
- Extrair memórias automaticamente ao final de uma conversa com `ai.StructuredOutput`.
- Atender pedidos de exclusão da LGPD removendo todos os dados de um sujeito em uma chamada (`ForgetSubject`).

## Arquitetura

### Camada 1: Memória de Longo Prazo

Cada registro (`MemoryItem`) pertence a um `tenant_id` e a um `Subject`:

- `SubjectUser` (`user`)
- `SubjectContact` (`contact`)
- `SubjectCompany` (`company`)
- `SubjectAccount` (`account`)
- `SubjectAgent` (`agent`)

Os tipos de memória (`MemoryKind`) são:

- `KindFact` (`fact`)
- `KindPreference` (`preference`)
- `KindEpisodic` (`episodic`)
- `KindCorrection` (`correction`)

Quando `Key` é informada, `Remember` faz upsert para o mesmo `(TenantID, Subject, Kind, Key)`, preservando `ID` e `CreatedAt`.

### Camada 2: Correções Episódicas

`RecordCorrection` salva o contexto da falha (`Input`, `WrongOutput`, `CorrectedOutput`) e a regra aprendida (`Rule`).

`BuildContextPrompt(ctx, subject, agentID, limit)` consolida fatos, preferências, episódios e lições aprendidas em um bloco Markdown pronto para injetar no system prompt de `ai/agents`.

### Camada 3: Extração Automática

O `LLMExtractor` implementa `Extractor` usando `ai.StructuredOutput` e JSON Schema sobre qualquer `ai.Provider`.

Ao configurar `memory.WithExtractor(extractor)`, o método `ExtractFromSession` analisa o histórico de `[]ai.Message` e salva cada item via `Remember`.

## Persistência SQL e Migrations

O pacote fornece duas implementações de `Store`:

- `MemoryStore`: implementação thread-safe em memória para testes e protótipos.
- `SQLStore`: implementação sobre `*sql.DB` (zero CGO) compatível com PostgreSQL e SQLite.

Para SQLite, MySQL ou D1, use `NewSQLStore(db)` (placeholders `?`). Para PostgreSQL, use `NewSQLStore(db, WithPostgresPlaceholders())` (placeholders `$1, $2, ...`).

As migrations estão embutidas via `//go:embed` e acessíveis por `memory.Migrations()`:

- `0001_create_memory_tables.sql`: cria `ai_memory_items` e `ai_memory_corrections` com `tenant_id NOT NULL` e índices compostos por `tenant_id`.

## Exemplo completo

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

	subj := memory.Subject{Kind: memory.SubjectUser, ID: "u_1"}
	_, _ = svc.Remember(ctx, memory.MemoryItem{
		SubjectKind: subj.Kind,
		SubjectID:   subj.ID,
		Kind:        memory.KindFact,
		Key:         "empresa",
		Content:     "Trabalha na Promovaweb.",
	})

	_, _ = svc.RecordCorrection(
		ctx,
		"assistente",
		"Qual o horário?",
		"24 horas.",
		"Segunda a sexta, 9h às 18h.",
		"Informe sempre horário comercial: segunda a sexta, 9h às 18h.",
	)

	prompt, err := svc.BuildContextPrompt(ctx, subj, "assistente", 10)
	if err != nil {
		panic(err)
	}
	fmt.Println(prompt)
}
```

## Segurança e LGPD

- Todas as operações passam por `tenant.Require(ctx)` (*fail-closed*).
- Nenhum dado é compartilhado entre tenants distintos.
- `Forget(ctx, id)` remove um item individual.
- `ForgetSubject(ctx, subject)` apaga todos os itens de um sujeito dentro do tenant.
- `PruneExpired(ctx)` remove itens cuja data `ExpiresAt` já expirou.

## Erros sentinela

- `ErrNotFound`: item não encontrado no tenant.
- `ErrInvalidSubject`: `SubjectKind` desconhecido ou `ID` vazio.
- `ErrInvalidMemory`: conteúdo vazio, tipo inválido, confiança fora de `[0, 1]` ou ausência de extrator.
- `ErrNilDB`: conexão `*sql.DB` nula passada ao `SQLStore`.

## Testes

```bash
go vet ./...
go test -race -v ./...
```
