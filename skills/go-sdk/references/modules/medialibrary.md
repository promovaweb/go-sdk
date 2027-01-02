# Referência: `modules/medialibrary`

Biblioteca de mídias multi-tenant fail-closed sobre `infra/storage`, com controle de cota por proprietário (`account`, `user`, `custom`), detecção de MIME por magic bytes, SHA-256, dimensões de imagem, variantes, vínculos polimórficos com exclusão em cadeia de órfãos e `SQLStore` embarcado.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/medialibrary
```

- **Pacote:** `medialibrary`
- **Dependências:** `core/identity`, `core/tenant`, `infra/storage`, `runtime/events`

## Quando usar e integrações

Use para centralizar uploads, galerias e anexos com validação real de conteúdo e controle de cota antes de gravar no storage.

- **`infra/storage`**: use drivers local, Supabase ou Cloudflare R2; `SignedURL` aproveita `storage.Signer`.
- **`modules/billing`**: plugue `QuotaCheckerFunc` retornando `ErrStorageQuotaExceeded` para cobrar/limitar armazenamento.
- **`modules/comments`**: armazene anexos de comentários e vincule ao target.

## Exemplo completo de uso

```go
package main

import (
	"bytes"
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/medialibrary"
)

func uploadAndInspect(ctx context.Context, svc *medialibrary.Service, pngBytes []byte) error {
	ctx, err := tenant.WithTenant(ctx, "acme")
	if err != nil {
		return err
	}

	owner := medialibrary.Owner{Kind: medialibrary.OwnerAccount, ID: "acc_1"}
	item, err := svc.Upload(ctx, medialibrary.UploadInput{
		Owner:    owner,
		Filename: "logo.png",
		Reader:   bytes.NewReader(pngBytes),
	})
	if err != nil {
		log.Fatal(err)
	}

	usage, err := svc.GetUsage(ctx, owner)
	if err != nil {
		return err
	}
	fmt.Println(item.ID, item.Kind, item.MIMEType, usage.TotalBytes)

	// Desvincula do target e apaga do storage apenas os órfãos
	return svc.DeleteByTarget(ctx, medialibrary.Target{Type: "article", ID: "art_9"})
}
```

## Principais tipos, opções e métodos

- **Proprietário, alvo e classificação:**
  - `OwnerKind`: `OwnerAccount` (`"account"`), `OwnerUser` (`"user"`), `OwnerCustom` (`"custom"`).
  - `Owner`: `{Kind, ID}`; `Target`: `{Type, ID}`.
  - `MediaKind`: `KindImage`, `KindAudio`, `KindVideo`, `KindDocument`, `KindOther`.
- **Entidades:**
  - `Variant`: `{Name, StorageKey, MIMEType, ByteSize, Width, Height}`.
  - `MediaItem`: `ID`, `TenantID`, `Owner`, `Collection`, `Filename`, `OriginalName`, `StorageKey`, `MIMEType`, `Kind`, `ByteSize`, `SHA256`, `Width`, `Height`, `DurationSec`, `Tags`, `Variants`, `Metadata`, `UploadedBy`, `CreatedAt`, `UpdatedAt`.
  - `UsageSummary`: `{Owner, TotalBytes, FileCount, ByKind, ByCollection}`.
  - `QuotaCheckerFunc`: `func(ctx context.Context, owner Owner, currentBytes, addingBytes int64) error`.
- **Opções `Service`:** `WithEventBus`, `WithQuotaChecker`, `WithMaxFileBytes`, `WithClock`, `WithIDGenerator`.
- **Opções `SQLStore`:** `WithPostgresPlaceholders`.
- **Construtores:** `NewMemoryStore()`, `NewService(store, blobStore, opts...)`.
- **Métodos de `Service` (fail-closed em `tenant.Require`):**
  - Upload e download: `Upload`, `RegisterGenerated`, `Get`, `Open`, `SignedURL`.
  - Galeria e organização: `List`, `Rename`, `MoveToCollection`, `Duplicate`, `AddVariant`.
  - Vínculos e exclusão: `Attach`, `Detach`, `ListByTarget`, `Delete`, `DeleteByTarget`.
  - Uso e cota: `GetUsage`.

## Eventos (`runtime/events.Bus`)

- `media.uploaded`
- `media.duplicated`
- `media.deleted`
- `media.quota.exceeded`

## Erros sentinela

- `tenant.ErrMissingTenant`
- `ErrNotFound`, `ErrInvalidInput`, `ErrStorageQuotaExceeded`
- `ErrFileTooLarge`, `ErrSignedURLNotSupported`, `ErrNilDB`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, medialibrary.Migrations())
if err := migrator.Up(ctx); err != nil {
	return nil, err
}
store, err := medialibrary.NewSQLStore(sqlDB, medialibrary.WithPostgresPlaceholders())
if err != nil {
	return nil, err
}
svc := medialibrary.NewService(store, blobStore)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules medialibrary --format laravel
```

## Links diretos

- README: https://github.com/promovaweb/go-sdk/blob/main/modules/medialibrary/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/medialibrary.md
