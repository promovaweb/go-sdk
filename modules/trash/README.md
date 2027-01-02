# `modules/trash`: Lixeira Universal com Retenção Configurável e Desfazer

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/trash.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/trash)

O pacote `trash` (`github.com/promovaweb/go-sdk/modules/trash`) implementa uma lixeira polimórfica multi-tenant *fail-closed* para qualquer entidade do sistema em Go, com snapshot JSON completo, retenção configurável, callbacks de restauração ("Desfazer") e expurgo definitivo agendável.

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
go get github.com/promovaweb/go-sdk/modules/trash
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/trash`
- **Pacote Go:** `trash`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk`:
  - `github.com/promovaweb/go-sdk/core/identity v0.39.0`
  - `github.com/promovaweb/go-sdk/core/tenant v0.39.0`
  - `github.com/promovaweb/go-sdk/runtime/events v0.39.0`
- **Zero dependências externas**, **zero CGO** e **zero `replace`**.

---

## Arquitetura e Conceitos

1. **Snapshot Polimórfico (`TrashItem`):**
   - Armazena qualquer tipo de entidade (`deal`, `task`, `contact`, `document`, `media`, etc.) com `EntityType`, `EntityID`, `DisplayName`, `PayloadJSON` (`json.RawMessage`) e `Metadata` (`map[string]string`).
   - Guarda trilha de auditoria: `DeletedBy`, `Reason`, `DeletedAt`, `PurgeAfter`, `RestoredAt` e `RestoredBy`.
2. **Isolamento Multi-Tenant *Fail-Closed*:**
   - Todas as operações do `Service` exigem um tenant válido no `context.Context` via `tenant.Require(ctx)`. Sem tenant válido, o retorno imediato é `tenant.ErrMissingTenant`.
   - O `DeletedBy` e o `RestoredBy` usam automaticamente o ID de `identity.FromContext(ctx)` quando omitidos, caindo em `"system"` se não houver ator no contexto.
3. **Callbacks Polimórficos (`RestoreHandler` e `PurgeHandler`):**
   - `RegisterRestorer(entityType, fn)` conecta a restauração da entidade de origem. Se o callback retornar erro, o item **não** é marcado como restaurado.
   - `RegisterPurger(entityType, fn)` permite limpar artefatos externos (ex.: arquivos no `infra/storage` ou `modules/medialibrary`) antes da exclusão definitiva.
4. **Eventos de Domínio (`runtime/events`):**
   - `trash.item.deleted` emitido ao mover para a lixeira.
   - `trash.item.restored` emitido após restauração bem-sucedida.
   - `trash.item.purged` emitido após exclusão definitiva (`Purge` ou `PurgeExpired`).

---

## API Principal

| Símbolo | Descrição |
| --- | --- |
| `NewService(store, opts...)` | Cria o serviço com `MemoryStore` ou `SQLStore`. |
| `WithEventBus(bus)` | Publica eventos em `runtime/events`. |
| `WithClock(fn)` | Injeta relógio customizado para testes determinísticos. |
| `WithDefaultRetention(d)` | Define a retenção padrão (padrão: `30 * 24 * time.Hour`). |
| `RegisterRestorer(entityType, fn)` | Registra callback executado antes de marcar como restaurado. |
| `RegisterPurger(entityType, fn)` | Registra callback executado antes da remoção definitiva. |
| `MoveToTrash(ctx, input)` | Grava o snapshot e emite `trash.item.deleted`. |
| `Get(ctx, id)` | Recupera um item pelo ID no tenant atual. |
| `List(ctx, filter)` | Lista itens com filtro por `EntityType`, `DeletedBy`, `Query`, `IncludeRestored`, `Limit` e `Offset`. |
| `Restore(ctx, id, restoredBy)` | Executa `RestoreHandler`, marca restaurado e emite `trash.item.restored`. |
| `Purge(ctx, id)` | Executa `PurgeHandler`, apaga do store e emite `trash.item.purged`. |
| `PurgeExpired(ctx)` | Expurga em lote todos os itens vencidos do tenant atual. |
| `Migrations() fs.FS` | Retorna os scripts SQL embutidos (`migrations/*.sql`). |

### Erros Sentinela

- `ErrNotFound`: item inexistente no tenant atual.
- `ErrAlreadyRestored`: tentativa de restaurar um item já restaurado.
- `ErrInvalidInput`: campos obrigatórios ausentes (`EntityType`, `EntityID`, `DisplayName`, `TenantID` ou `ID`).
- `ErrNilDB`: `*sql.DB` nulo passado para `NewSQLStore`.

---

## Exemplos de Uso

### 1. Mover para a Lixeira, Listar e Desfazer (`MoveToTrash`, `List`, `Restore`)

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/trash"
)

func main() {
	svc := trash.NewService(
		trash.NewMemoryStore(),
		trash.WithDefaultRetention(30*24*time.Hour),
	)

	svc.RegisterRestorer("deal", func(ctx context.Context, item trash.TrashItem) error {
		fmt.Printf("restaurando deal %s (%s)\n", item.EntityID, item.PayloadJSON)
		return nil
	})

	ctx := tenant.MustWithTenant(context.Background(), "acme")

	item, err := svc.MoveToTrash(ctx, trash.MoveInput{
		EntityType:  "deal",
		EntityID:    "deal_42",
		DisplayName: "Contrato Anual ACME",
		PayloadJSON: json.RawMessage(`{"title":"Contrato Anual ACME","amount":120000}`),
		Metadata:    map[string]string{"pipeline": "enterprise"},
		DeletedBy:   "user_7",
		Reason:      "excluído por engano",
	})
	if err != nil {
		panic(err)
	}

	items, err := svc.List(ctx, trash.ListFilter{
		EntityType: "deal",
		Query:      "acme",
		Limit:      20,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("itens na lixeira: %d\n", len(items))

	restored, err := svc.Restore(ctx, item.ID, "user_7")
	if err != nil {
		panic(err)
	}
	fmt.Printf("restaurado em: %s\n", restored.RestoredAt.Format(time.RFC3339))
}
```

### 2. Expurgo Automático com `PurgeHandler` e `runtime/events`

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/trash"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	sub, err := bus.Subscribe(ctx, "trash.item.*")
	if err != nil {
		panic(err)
	}
	defer sub.Close()

	svc := trash.NewService(
		trash.NewMemoryStore(),
		trash.WithEventBus(bus),
		trash.WithDefaultRetention(7*24*time.Hour),
	)

	svc.RegisterPurger("media", func(ctx context.Context, item trash.TrashItem) error {
		fmt.Printf("removendo blob do storage para %s\n", item.EntityID)
		return nil
	})

	count, err := svc.PurgeExpired(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("itens expurgados: %d\n", count)
}
```

### 3. Persistência SQL Multi-Banco (`SQLStore` com `?` e `$1`)

```go
package main

import (
	"database/sql"

	"github.com/promovaweb/go-sdk/modules/trash"
)

func newTrashService(db *sql.DB, isPostgres bool) (*trash.Service, error) {
	var opts []trash.SQLStoreOption
	if isPostgres {
		opts = append(opts, trash.WithPostgresPlaceholders())
	}
	store, err := trash.NewSQLStore(db, opts...)
	if err != nil {
		return nil, err
	}
	return trash.NewService(store), nil
}
```

---

## Migrations SQL

O módulo embute `migrations/0001_create_trash_tables.sql` via `//go:embed`, acessível por `trash.Migrations()`.

A tabela `trash_items` contém `tenant_id NOT NULL` e dois índices compostos:

- `idx_trash_items_tenant_entity_deleted` em `(tenant_id, entity_type, deleted_at DESC)` para listagens filtradas por tipo e data.
- `idx_trash_items_tenant_purge_after` em `(tenant_id, purge_after)` para varreduras rápidas de `PurgeExpired`.

---

## Testes Offline

A suíte em `trash_test.go` é 100% offline, sem chamadas de rede e sem CGO:

```bash
go test -race -v ./...
```

Cobre: `MoveToTrash`, `List` e filtros, `Restore` (sucesso e rollback quando o callback falha), `Purge`, `PurgeExpired` com `PurgeHandler`, eventos `runtime/events`, `Migrations() fs.FS`, `SQLStore` (`?` e `$1`), isolamento multi-tenant *fail-closed* e concorrência.

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.
