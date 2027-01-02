# Referência: `modules/trash`

Módulo isolado de lixeira universal (soft-delete polimórfico) multi-tenant *fail-closed* para o Promovaweb Go SDK.

- **Import:** `github.com/promovaweb/go-sdk/modules/trash`
- **Pacote:** `trash`
- **Go:** `1.27`
- **Dependências:** `core/identity v0.39.0`, `core/tenant v0.39.0`, `runtime/events v0.39.0` (zero `replace`, zero CGO).

## Quando usar

Use `modules/trash` quando a aplicação precisar de:

- lixeira centralizada para múltiplas entidades (`deal`, `task`, `contact`, `document`, `media`);
- snapshot JSON completo para restauração ("Desfazer");
- retenção configurável (padrão 30 dias) e expurgo agendável (`PurgeExpired`);
- callbacks de restauração e limpeza física de arquivos (`RegisterRestorer`, `RegisterPurger`);
- trilha de eventos (`trash.item.deleted`, `trash.item.restored`, `trash.item.purged`).

## Contrato principal

- `NewService(store, opts...)`: cria o serviço (`WithEventBus`, `WithClock`, `WithDefaultRetention`).
- `NewMemoryStore()`: store thread-safe em memória.
- `NewSQLStore(db, opts...)`: store SQL (`WithPostgresPlaceholders()` para `$1, $2, ...`).
- `Migrations() fs.FS`: SQL embutido (`0001_create_trash_tables.sql`).
- `MoveToTrash(ctx, MoveInput) (TrashItem, error)`: grava snapshot e emite `trash.item.deleted`.
- `Get(ctx, id) (TrashItem, error)`: busca por tenant e ID.
- `List(ctx, ListFilter) ([]TrashItem, error)`: filtra por `EntityType`, `DeletedBy`, `Query`, `IncludeRestored`, `Limit`, `Offset`.
- `Restore(ctx, id, restoredBy) (TrashItem, error)`: roda `RestoreHandler`; se falhar, mantém o item na lixeira.
- `Purge(ctx, id) error` e `PurgeExpired(ctx) (int64, error)`: rodam `PurgeHandler`, apagam do store e emitem `trash.item.purged`.

## Erros sentinela

- `ErrNotFound`
- `ErrAlreadyRestored`
- `ErrInvalidInput`
- `ErrNilDB`

## Regras importantes

- Sempre passar contexto com tenant (`tenant.Require(ctx)`). Sem tenant, retorna `tenant.ErrMissingTenant`.
- Não marcar item como restaurado se o `RestoreHandler` falhar.
- Executar `go test -race -v ./...` para validar alterações.
