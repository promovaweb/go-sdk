# `modules/trash` — Lixeira Universal com Retenção Configurável e Desfazer

O módulo `modules/trash` (`github.com/promovaweb/go-sdk/modules/trash`, pacote `trash`) fornece uma lixeira polimórfica centralizada para aplicações Go multi-tenant construídas sobre o Promovaweb Go SDK.

## Visão Geral

Em vez de espalhar lógica de `deleted_at` e restauração em cada tabela de domínio, o `modules/trash` armazena um snapshot JSON (`TrashItem`) da entidade excluída, define uma janela de retenção (`PurgeAfter`, padrão de 30 dias) e orquestra callbacks de restauração e expurgo definitivo por `EntityType`.

## Garantias de Arquitetura

- **Multi-tenant *fail-closed*:** todas as operações exigem `tenant.Require(ctx)`.
- **Auditoria integrada:** preenche `DeletedBy` e `RestoredBy` a partir de `core/identity` quando omitidos.
- **Zero dependências externas e zero CGO:** depende apenas de `core/identity`, `core/tenant` e `runtime/events`.
- **SQL multi-banco:** `SQLStore` suporta `?` (SQLite/MySQL) e `$1` (PostgreSQL via `WithPostgresPlaceholders()`).
- **Migrations embutidas:** `trash.Migrations()` expõe `fs.FS` com `0001_create_trash_tables.sql`.

## Modelo de Dados (`TrashItem`)

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do item na lixeira (`tr_...` quando omitido). |
| `TenantID` | `string` | Tenant dono do registro. |
| `EntityType` | `string` | Tipo lógico da entidade (`deal`, `task`, `contact`, `document`, `media`). |
| `EntityID` | `string` | ID original da entidade no domínio de origem. |
| `DisplayName` | `string` | Nome legível exibido na tela da lixeira e usado na busca `Query`. |
| `PayloadJSON` | `json.RawMessage` | Snapshot completo da entidade para restauração. |
| `Metadata` | `map[string]string` | Metadados auxiliares livres. |
| `DeletedBy` | `string` | Ator responsável pela exclusão. |
| `Reason` | `string` | Motivo opcional da exclusão. |
| `DeletedAt` | `time.Time` | Instante da exclusão em UTC. |
| `PurgeAfter` | `time.Time` | Instante a partir do qual o item fica elegível para `PurgeExpired`. |
| `RestoredAt` | `*time.Time` | Instante da restauração (`nil` enquanto ativo na lixeira). |
| `RestoredBy` | `string` | Ator responsável pela restauração. |

## Ciclo de Vida e Eventos

1. `MoveToTrash(ctx, input)` persiste o snapshot e publica `trash.item.deleted`.
2. `List(ctx, filter)` lista itens não restaurados por padrão, com filtros por `EntityType`, `DeletedBy`, `Query` (busca em `DisplayName`), `IncludeRestored`, `Limit` e `Offset`.
3. `Restore(ctx, id, restoredBy)` executa o `RestoreHandler` registrado para `EntityType`.
   - Se o handler retornar erro, o item **não** é marcado como restaurado.
   - Se o handler concluir sem erro, o item é marcado como restaurado e `trash.item.restored` é publicado.
4. `Purge(ctx, id)` e `PurgeExpired(ctx)` executam o `PurgeHandler` opcional, removem definitivamente o registro do store e publicam `trash.item.purged`.

## Esquema SQL

A migration embutida `migrations/0001_create_trash_tables.sql` cria a tabela `trash_items` com:

- `tenant_id TEXT NOT NULL`
- índice composto `(tenant_id, entity_type, deleted_at DESC)`
- índice composto `(tenant_id, purge_after)`

## Validação e Testes

Execute os testes offline com detector de corridas:

```bash
go test -race -v ./...
```

## Referências

- README do módulo: [`modules/trash/README.md`](../../modules/trash/README.md)
- Referência de skill: [`skills/go-sdk/references/modules/trash.md`](../../skills/go-sdk/references/modules/trash.md)
