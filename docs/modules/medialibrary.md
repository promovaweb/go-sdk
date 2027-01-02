# Módulo `modules/medialibrary`

O módulo `github.com/promovaweb/go-sdk/modules/medialibrary` fornece uma biblioteca de mídias e gestão de cota de armazenamento multi-tenant fail-closed sobre `infra/storage`, com detecção de MIME por magic bytes, SHA-256, dimensões de imagem, variantes, vínculos polimórficos com exclusão em cadeia, migrações SQL embarcadas e `SQLStore` sobre `*sql.DB`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/medialibrary
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/medialibrary`
- **Go:** `1.27+`
- **Dependências:** `core/identity`, `core/tenant`, `infra/storage`, `runtime/events`

---

## Visão Geral

O módulo desacopla metadados e associações de mídia por meio da interface `Store` (`MemoryStore` thread-safe e `SQLStore` sobre `*sql.DB`, zero CGO) e delega o armazenamento binário para `infra/storage.Store`, oferecendo `Migrations() fs.FS` compatível com `infra/db.Migrator`.

Principais recursos:

- **Fail-closed por tenant:** todos os métodos de `Service` exigem um tenant válido em `context.Context` via `tenant.Require`.
- **Cota por `Owner`:** `QuotaCheckerFunc` recebe `(ctx, owner, currentBytes, addingBytes)` antes de gravar no storage, bloqueando com `ErrStorageQuotaExceeded` e publicando `media.quota.exceeded`.
- **Upload e assets gerados:** `Upload` e `RegisterGenerated` detectam MIME via magic bytes, calculam SHA-256 e extraem dimensões de imagens.
- **Variantes e duplicação:** `AddVariant` e `Duplicate` gravam no storage e contabilizam o total de bytes na cota do proprietário.
- **Exclusão em cadeia:** `DeleteByTarget` desvincula os itens do `Target` e remove do storage (liberando cota) apenas os arquivos que ficaram sem outros vínculos.
- **URLs pré-assinadas:** `SignedURL` usa `storage.Signer` quando suportado pelo driver.

---

## Referência Rápida

- **Tipos:** `OwnerKind` (`account`, `user`, `custom`), `Owner`, `Target`, `MediaKind` (`image`, `audio`, `video`, `document`, `other`), `Variant`, `MediaItem`, `UsageSummary`, `Filter`, `UploadInput`, `AddVariantInput`, `QuotaCheckerFunc`, `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções:** `WithEventBus`, `WithQuotaChecker`, `WithMaxFileBytes`, `WithClock`, `WithIDGenerator`, `WithPostgresPlaceholders`.
- **Funções:** `Migrations`, `NewMemoryStore`, `NewSQLStore`, `NewService`.
- **Métodos de `Service`:** `Upload`, `RegisterGenerated`, `Get`, `Open`, `SignedURL`, `List`, `Rename`, `MoveToCollection`, `Duplicate`, `AddVariant`, `Attach`, `Detach`, `ListByTarget`, `Delete`, `DeleteByTarget`, `GetUsage`.
- **Tópicos no `runtime/events.Bus`:** `media.uploaded`, `media.duplicated`, `media.deleted`, `media.quota.exceeded`.
