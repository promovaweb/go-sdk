# Módulo `modules/medialibrary`

O módulo `github.com/promovaweb/go-sdk/modules/medialibrary` fornece uma biblioteca de mídias e gestão de cota de armazenamento multi-tenant fail-closed sobre `infra/storage`, com detecção de MIME por magic bytes, SHA-256, dimensões de imagem, variantes, vínculos polimórficos com exclusão em cadeia, migrações SQL embarcadas e `SQLStore` sobre `*sql.DB`.

## Visão Geral e Casos de Uso

Escolha `modules/medialibrary` quando sua aplicação precisar de:

- **Biblioteca central de arquivos**: armazene imagens, áudios, vídeos e documentos sobre qualquer driver de `infra/storage`.
- **Controle de cota por proprietário**: bloqueie uploads acima do limite via `QuotaCheckerFunc`, retornando `ErrStorageQuotaExceeded` e emitindo `media.quota.exceeded`.
- **Metadados automáticos**: detecção de MIME por magic bytes, hash SHA-256 e extração de dimensões de imagem.
- **Vínculos polimórficos com limpeza segura**: `DeleteByTarget` remove do storage apenas arquivos que ficaram sem outros vínculos.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/medialibrary
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/medialibrary`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity`, `core/tenant`, `infra/storage` e `runtime/events`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todos os métodos de `Service` exigem tenant válido em `context.Context` via `tenant.Require`.
- **Detecção real de conteúdo**: identifica MIME pelos magic bytes em vez de confiar apenas na extensão do arquivo.
- **Cota verificada antes da gravação**: `QuotaCheckerFunc` recebe `(ctx, owner, currentBytes, addingBytes)` antes de persistir o binário no storage.
- **URLs pré-assinadas**: `SignedURL` usa `storage.Signer` quando suportado pelo driver.

## Exemplos Completos de Código

### 1. Setup básico e upload com detecção de MIME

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

func uploadMedia(ctx context.Context, svc *medialibrary.Service) {
	item, err := svc.Upload(ctx, medialibrary.UploadInput{
		Owner:    medialibrary.Owner{Kind: medialibrary.OwnerAccount, ID: "acc_1"},
		Filename: "logo.png",
		Reader:   bytes.NewReader(pngBytes),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(item.ID, item.Kind, item.SizeBytes)
}
```

### 2. Consulta de uso e exclusão em cadeia

```go
usage, err := svc.GetUsage(ctx, medialibrary.Owner{Kind: medialibrary.OwnerAccount, ID: "acc_1"})
if err != nil {
	return err
}

// Desvincula do target e apaga do storage apenas os órfãos
err = svc.DeleteByTarget(ctx, medialibrary.Target{Type: "article", ID: "art_9"})
_ = usage
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/modules/medialibrary"
)

func setupMediaSQL(ctx context.Context, sqlDB *sql.DB, blobStore storage.Store) (*medialibrary.Service, error) {
	migrator := db.NewMigrator(sqlDB, medialibrary.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := medialibrary.NewSQLStore(sqlDB, medialibrary.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return medialibrary.NewService(store, blobStore), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules medialibrary --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `OwnerKind` (`account`, `user`, `custom`), `Owner`, `Target`, `MediaKind` (`image`, `audio`, `video`, `document`, `other`).
  - `Variant`, `MediaItem`, `UsageSummary`, `Filter`, `UploadInput`, `AddVariantInput`, `QuotaCheckerFunc`.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções:**
  - `WithEventBus`, `WithQuotaChecker`, `WithMaxFileBytes`, `WithClock`, `WithIDGenerator`, `WithPostgresPlaceholders`.
- **Funções utilitárias:**
  - `Migrations`, `NewMemoryStore`, `NewSQLStore`, `NewService`.
- **Métodos de `Service`:**
  - `Upload`, `RegisterGenerated`, `Get`, `Open`, `SignedURL`, `List`, `Rename`, `MoveToCollection`, `Duplicate`, `AddVariant`, `Attach`, `Detach`, `ListByTarget`, `Delete`, `DeleteByTarget`, `GetUsage`.
- **Eventos emitidos no `runtime/events.Bus`:**
  - `media.uploaded`
  - `media.duplicated`
  - `media.deleted`
  - `media.quota.exceeded`
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`
  - `ErrStorageQuotaExceeded`

## Testes Offline

```bash
cd modules/medialibrary && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/medialibrary/README.md)
- [Código-fonte](../../modules/medialibrary/)
