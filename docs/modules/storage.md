# `infra/storage`

Contrato unificado de armazenamento de objetos para o **Promovaweb Go SDK**. Inclui `Store`, `MemoryStore` para testes offline, `TenantStore` para isolamento multi-tenant, validação de chaves contra *path traversal* e limite de tamanho (`MaxBytes`).

## Visão Geral e Casos de Uso

Use `infra/storage` quando sua aplicação precisa de:

- Salvar uploads, faturas, PDFs e exports sem acoplar o código ao provedor de disco/nuvem.
- Isolar arquivos por tenant (`TenantStore`) garantindo que um cliente nunca acesse a chave de outro.
- Alternar entre `MemoryStore` (testes), [`local`](storage-local.md), [`cloudflare` (R2)](storage-cloudflare.md) e [`supabase`](storage-supabase.md).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/storage
```

Drivers opcionais:

```bash
go get github.com/promovaweb/go-sdk/infra/storage/driver/local
go get github.com/promovaweb/go-sdk/infra/storage/driver/cloudflare
go get github.com/promovaweb/go-sdk/infra/storage/driver/supabase
```

## Exemplos Completos de Código em Go

### 1. Upload, leitura e exclusão com `MemoryStore`

```go
package main

import (
	"bytes"
	"context"
	"io"
	"log"

	"github.com/promovaweb/go-sdk/infra/storage"
)

func main() {
	ctx := context.Background()
	store := storage.NewMemory()

	info, err := store.Put(ctx, "docs/hello.txt", bytes.NewBufferString("olá"), storage.PutOptions{
		ContentType: "text/plain",
		MaxBytes:    1024 * 1024,
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("salvo: key=%s size=%d", info.Key, info.Size)

	rc, _, err := store.Get(ctx, "docs/hello.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer rc.Close()
	data, _ := io.ReadAll(rc)
	log.Printf("conteúdo: %s", string(data))
}
```

### 2. Isolamento multi-tenant com `TenantStore`

```go
package main

import (
	"bytes"
	"context"

	"github.com/promovaweb/go-sdk/infra/storage"
)

func saveTenantInvoice(ctx context.Context, base storage.Store, tenantID string, pdf []byte) (storage.ObjectInfo, error) {
	ts, err := storage.NewTenantStore(base, tenantID)
	if err != nil {
		return storage.ObjectInfo{}, err
	}
	return ts.Put(ctx, "invoices/2027-01.pdf", bytes.NewReader(pdf), storage.PutOptions{
		ContentType: "application/pdf",
	})
}
```

## Referência Completa da API

- `Store`: interface com `Put`, `Get`, `Stat`, `Exists`, `Delete` e `List`.
- `PutOptions`: `ContentType`, `Metadata` e `MaxBytes`.
- `ObjectInfo`: `Key`, `Size`, `ContentType`, `ETag`, `ModTime`.
- `MemoryStore`: implementação em memória thread-safe.
- `TenantStore`: wrapper *fail-closed* que prefixa todas as chaves com o `tenantID`.
- Erros sentinela: `ErrNotFound`, `ErrInvalidKey`, `ErrTooLarge`.

## Testes Offline

```bash
go test -race ./infra/storage/...
```

## Links Relacionados

- Driver Local: [`storage-local.md`](storage-local.md)
- Driver Cloudflare R2: [`storage-cloudflare.md`](storage-cloudflare.md)
- Driver Supabase Storage: [`storage-supabase.md`](storage-supabase.md)
- Código-fonte: [`infra/storage`](../../infra/storage/README.md)
