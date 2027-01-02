# Referência: `modules/tags`

- **Módulo:** `github.com/promovaweb/go-sdk/modules/tags`
- **Pacote:** `tags`
- **Dependência:** `github.com/promovaweb/go-sdk/core/tenant`

## Quando usar

Use `modules/tags` quando o domínio precisar de taxonomia multi-tenant e associação polimórfica de tags a diferentes entidades (`Subject{Type, ID}`), com consulta direta e reversa.

## Contrato principal

- `Tag`: `ID`, `TenantID`, `Name`, `Slug`, `Type`, `Color`, `Order`, `CreatedAt`.
- `Subject`: `Type`, `ID` (ambos obrigatórios).
- `Slugify(name string) string`: gera slug ASCII lowercase separado por hífens.
- `Store`: interface de persistência isolada por `tenantID`.
- `NewMemoryStore() *MemoryStore`: implementação thread-safe em memória.
- `NewService(store Store, opts ...Option) *Service`: aceita `WithClock` e `WithIDGenerator`.

## Métodos de `Service`

Todos exigem tenant válido no `ctx` via `tenant.FromContext(ctx)` (fail-closed, retornando `tenant.ErrMissingTenant` na ausência):

- `FindOrCreate(ctx, name, tagType) (Tag, error)`: idempotente por `(tenant, type, slug)`.
- `List(ctx, tagType) ([]Tag, error)`: lista tags do tenant (filtra por `tagType` quando não vazio).
- `Delete(ctx, tagID) error`: remove a tag e suas associações no tenant.
- `Attach(ctx, subject, tagIDs...) error`: associa tags existentes do tenant ao subject.
- `Detach(ctx, subject, tagIDs...) error`: remove associações do subject.
- `Sync(ctx, subject, tagIDs...) error`: substitui o conjunto de tags do subject.
- `TagsForSubject(ctx, subject) ([]Tag, error)`: lista tags do subject.
- `SubjectsWithTag(ctx, tagID, subjectType) ([]string, error)`: lista IDs de subjects associados à tag.

## Erros sentinelas

- `tenant.ErrMissingTenant`
- `tags.ErrInvalidName`
- `tags.ErrInvalidSubject`
- `tags.ErrInvalidTagID`
- `tags.ErrNotFound`
