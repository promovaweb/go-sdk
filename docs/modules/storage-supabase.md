# `infra/storage/driver/supabase`

Driver Supabase Storage para `infra/storage`. Implementa a interface `storage.Store` sobre a API REST do Supabase Storage em Go puro, incluindo geração de URLs assinadas (`SignedURL`) e redaction automático de `APIKey` em erros.

## Visão Geral e Casos de Uso

Use `infra/storage/driver/supabase` quando você precisa de:

- Integrar uploads e downloads diretamente com buckets do Supabase Storage.
- Gerar URLs temporárias assinadas para arquivos privados (`SignedURL`).
- Usar `storage.TenantStore` para separar diretórios por tenant dentro do mesmo bucket.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/storage/driver/supabase
```

Nenhuma dependência externa ou pacote de sistema é necessário.

## Exemplos Completos de Código em Go

### 1. Upload e URL assinada no Supabase Storage

```go
package main

import (
	"bytes"
	"context"
	"log"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/infra/storage"
	sbstorage "github.com/promovaweb/go-sdk/infra/storage/driver/supabase"
)

func main() {
	ctx := context.Background()
	disk, err := sbstorage.New(sbstorage.Config{
		URL:    os.Getenv("SUPABASE_URL"),
		APIKey: os.Getenv("SUPABASE_SERVICE_ROLE_KEY"),
		Bucket: "documents",
	})
	if err != nil {
		log.Fatal(err)
	}

	_, err = disk.Put(ctx, "contracts/c1.pdf", bytes.NewReader([]byte("%PDF")), storage.PutOptions{
		ContentType: "application/pdf",
	})
	if err != nil {
		log.Fatal(err)
	}

	signed, err := disk.SignedURL(ctx, "contracts/c1.pdf", "GET", 10*time.Minute)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("url assinada: %s", signed)
}
```

## Referência Completa da API

- `Config`: `URL`, `APIKey`, `Bucket`.
- `Option`: `WithHTTPClient(client *http.Client)`.
- `Disk`: implementa `storage.Store` (`Put`, `Get`, `Stat`, `Exists`, `Delete`, `List`) e `SignedURL(ctx, key, method, ttl)`.
- `APIError`: erro estruturado com redaction automático de segredos.

## Testes Offline

```bash
go test -race ./infra/storage/driver/supabase/...
```

## Links Relacionados

- Núcleo `infra/storage`: [`storage.md`](storage.md)
- Driver Supabase DB: [`db-supabase.md`](db-supabase.md)
