# `storage`

Módulo `github.com/promovaweb/go-sdk/infra/storage` (Go 1.27, stdlib + `core/tenant`) que define o contrato unificado de armazenamento de objetos, validação de chaves contra *path traversal*, `MemoryStore` thread-safe e `TenantStore` com isolamento multi-tenant *fail-closed*.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/storage
```

Drivers opcionais (submódulos em `infra/storage/driver/`):

- `github.com/promovaweb/go-sdk/infra/storage/driver/local` — sistema de arquivos local.
- `github.com/promovaweb/go-sdk/infra/storage/driver/cloudflare` — Cloudflare R2.
- `github.com/promovaweb/go-sdk/infra/storage/driver/supabase` — Supabase Storage.

## Quando usar e integrações

Use `infra/storage` para uploads, faturas, PDFs e arquivos gerados sem acoplar o domínio ao provedor de armazenamento.

- **`core/tenant`**: o `TenantStore` exige `tenant.FromContext(ctx)` e isola cada tenant sob `<tenantID>/`.
- **`infra/reports`**: persista o `RenderResult.Data` de PDFs e screenshots gerados.
- **`infra/workflow`**: armazene artefatos em etapas e remova em `Compensate` em caso de rollback Saga.

## Exemplo completo de uso

```go
package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/storage"
)

func main() {
	base := storage.NewMemoryStore()
	store := storage.NewTenantStore(base)

	// Tenant obrigatório no contexto (fail-closed)
	ctx := tenant.WithContext(context.Background(), "acme")

	info, err := store.Put(ctx, "invoices/2027-01.txt", bytes.NewBufferString("fatura #1"), storage.PutOptions{
		ContentType: "text/plain; charset=utf-8",
		Metadata:    map[string]string{"owner": "billing"},
		MaxBytes:    1 << 20, // 1 MiB
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("salvo: key=%s size=%d etag=%s\n", info.Key, info.Size, info.ETag)

	rc, meta, err := store.Get(ctx, "invoices/2027-01.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer rc.Close()

	body, err := io.ReadAll(rc)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("lido (%s): %s\n", meta.ContentType, string(body))

	list, err := store.List(ctx, "invoices/")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("arquivos encontrados:", len(list))
}
```

## API principal

### Erros sentinela

- `ErrNotFound` — objeto não encontrado.
- `ErrInvalidKey` — chave vazia, contendo `\x00`, barra inicial ou barra invertida.
- `ErrPathTraversal` — chave contendo segmento `..`.
- `ErrTooLarge` — payload excede `PutOptions.MaxBytes`.

### Interfaces e tipos

- `Store`:
  - `Put(ctx context.Context, key string, r io.Reader, opts PutOptions) (ObjectInfo, error)`
  - `Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error)`
  - `Stat(ctx context.Context, key string) (ObjectInfo, error)`
  - `Delete(ctx context.Context, key string) error`
  - `List(ctx context.Context, prefix string) ([]ObjectInfo, error)`
- `Signer` (opcional):
  - `SignedURL(ctx context.Context, key, method string, ttl time.Duration) (string, error)`
- `PutOptions`: `{ContentType, Metadata map[string]string, MaxBytes int64}`
- `ObjectInfo`: informações do objeto com `Clone() ObjectInfo`

### Funções e implementações

- `CleanKey(key string) (string, error)` — normaliza barras e rejeita chaves inválidas ou *path traversal*.
- `NewMemoryStore() *MemoryStore` — store em memória thread-safe com ETag SHA-256, enforcement de `MaxBytes` e cópia defensiva.
- `NewTenantStore(store Store) *TenantStore` — wrapper *fail-closed* que exige `tenant.FromContext(ctx)` (retorna `tenant.ErrMissingTenant` se ausente), prefixa chaves com `<tenantID>/` e remove o prefixo em `Put`, `Get`, `Stat` e `List`.

## Persistência e verificação

Sem migrations SQL próprias (armazenamento de objetos via `Store` e drivers em `infra/storage/driver/`).

```bash
cd infra/storage && go test -race ./...
```

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/storage/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/storage.md
