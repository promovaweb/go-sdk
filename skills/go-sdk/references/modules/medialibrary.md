# Referência: `modules/medialibrary`

- **Módulo:** `github.com/promovaweb/go-sdk/modules/medialibrary`
- **Pacote:** `medialibrary`
- **Dependências:** `core/identity`, `core/tenant`, `infra/storage`, `runtime/events`

## Quando usar

Use `modules/medialibrary` para biblioteca de mídias multi-tenant fail-closed sobre `infra/storage`, com gestão de cota de armazenamento por `Owner` (`account`, `user`, `custom`), detecção MIME por magic bytes, SHA-256, dimensões de imagem, variantes, vínculos polimórficos com exclusão em cadeia e persistência em memória ou `*sql.DB`.

## Contrato principal

- `OwnerKind`: `OwnerAccount` (`"account"`), `OwnerUser` (`"user"`), `OwnerCustom` (`"custom"`).
- `Owner`: `{Kind, ID}`; `Target`: `{Type, ID}`.
- `MediaKind`: `KindImage`, `KindAudio`, `KindVideo`, `KindDocument`, `KindOther`.
- `Variant`: `{Name, StorageKey, MIMEType, ByteSize, Width, Height}`.
- `MediaItem`: `ID`, `TenantID`, `Owner`, `Collection`, `Filename`, `OriginalName`, `StorageKey`, `MIMEType`, `Kind`, `ByteSize`, `SHA256`, `Width`, `Height`, `DurationSec`, `Tags`, `Variants`, `Metadata`, `UploadedBy`, `CreatedAt`, `UpdatedAt`.
- `UsageSummary`: `{Owner, TotalBytes, FileCount, ByKind, ByCollection}`.
- `QuotaCheckerFunc`: `func(ctx context.Context, owner Owner, currentBytes, addingBytes int64) error` (retorna `ErrStorageQuotaExceeded` para integrar com `modules/billing`).
- `NewService(store Store, blobStore storage.Store, opts ...Option)`: `WithEventBus`, `WithQuotaChecker`, `WithMaxFileBytes`, `WithClock`, `WithIDGenerator`.
- `NewSQLStore(db *sql.DB, opts ...SQLOption)`: `WithPostgresPlaceholders`.
- `Migrations() fs.FS`: SQL embarcado (`0001_create_medialibrary_tables.sql`) compatível com `infra/db.Migrator`.

## Métodos de `Service`

Todos os métodos de `Service` são fail-closed em `tenant.Require(ctx)`:

- **Upload e Download:** `Upload`, `RegisterGenerated`, `Get`, `Open`, `SignedURL`.
- **Galeria e Organização:** `List`, `Rename`, `MoveToCollection`, `Duplicate`, `AddVariant`.
- **Vínculos e Exclusão:** `Attach`, `Detach`, `ListByTarget`, `Delete`, `DeleteByTarget`.
- **Uso e Cota:** `GetUsage`.

## Tópicos no `runtime/events.Bus`

- `media.uploaded`
- `media.duplicated`
- `media.deleted`
- `media.quota.exceeded`

## Erros sentinelas

- `tenant.ErrMissingTenant`
- `ErrNotFound`, `ErrInvalidInput`, `ErrStorageQuotaExceeded`
- `ErrFileTooLarge`, `ErrSignedURLNotSupported`, `ErrNilDB`
