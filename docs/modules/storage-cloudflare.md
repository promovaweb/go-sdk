# `infra/storage/driver/cloudflare`

Driver Cloudflare R2 para `infra/storage`. Implementa a API S3-compatível do R2 com assinatura **AWS SigV4 em Go puro** (`sigv4.go`), sem puxar AWS SDKs pesados. Suporta `Put`, `Get`, `Stat`, `Exists`, `Delete`, `List`, `PresignGet`, `PresignPut`, `SignedURL` e `PublicURL`.

## Visão Geral e Casos de Uso

Use `infra/storage/driver/cloudflare` quando você precisa de:

- Armazenamento de objetos compatível com S3 sem taxa de egresso (Cloudflare R2).
- URLs pré-assinadas (`PresignGet` / `PresignPut`) para upload e download direto pelo navegador.
- Zero dependências externas (SigV4 implementado na stdlib).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/storage/driver/cloudflare
```

Nenhuma dependência de sistema é necessária.

## Exemplos Completos de Código em Go

### 1. Upload e geração de URL pré-assinada no R2

```go
package main

import (
	"bytes"
	"context"
	"log"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/infra/storage"
	r2 "github.com/promovaweb/go-sdk/infra/storage/driver/cloudflare"
)

func main() {
	ctx := context.Background()
	store, err := r2.New(r2.Config{
		AccountID:       os.Getenv("R2_ACCOUNT_ID"),
		Bucket:          os.Getenv("R2_BUCKET"),
		AccessKeyID:     os.Getenv("R2_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("R2_SECRET_ACCESS_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	_, err = store.Put(ctx, "reports/jan.pdf", bytes.NewReader([]byte("%PDF")), storage.PutOptions{
		ContentType: "application/pdf",
	})
	if err != nil {
		log.Fatal(err)
	}

	url, err := store.PresignGet(ctx, "reports/jan.pdf", 15*time.Minute)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("download temporário: %s", url)
}
```

## Referência Completa da API

- `Config`: `AccountID`, `Bucket`, `AccessKeyID`, `SecretAccessKey`, URL pública opcional.
- `Option`: `WithHTTPClient(client *http.Client)`, `WithClock(clock func() time.Time)`.
- `Store`: implementa `storage.Store` além de:
  - `(s *Store) PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error)`
  - `(s *Store) PresignPut(ctx context.Context, key string, ttl time.Duration) (string, error)`
  - `(s *Store) SignedURL(ctx context.Context, key, method string, ttl time.Duration) (string, error)`
  - `(s *Store) PublicURL(key string) (string, error)`
- `APIError`: erro HTTP/XML estruturado com redaction automática de credenciais.

## Testes Offline

```bash
go test -race ./infra/storage/driver/cloudflare/...
```

## Links Relacionados

- Núcleo `infra/storage`: [`storage.md`](storage.md)
- Driver Supabase Storage: [`storage-supabase.md`](storage-supabase.md)
