# `infra/storage/driver/local`

Driver de sistema de arquivos local para `infra/storage`. Grava arquivos em um diretório raiz controlado, com validação estrita contra *path traversal* (`..`), suporte a `MaxBytes` e compatibilidade com `storage.TenantStore`.

## Visão Geral e Casos de Uso

Use `infra/storage/driver/local` quando você precisa de:

- Desenvolvimento local e staging com persistência real em disco.
- Aplicações *single-node* ou containers com volume persistente montado.
- Proteção nativa contra escape de diretório e validação de chaves.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/storage/driver/local
```

Nenhuma dependência externa ou pacote de sistema é necessário.

## Exemplos Completos de Código em Go

### 1. Inicializando o disco local e gravando um arquivo

```go
package main

import (
	"bytes"
	"context"
	"log"

	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/infra/storage/driver/local"
)

func main() {
	ctx := context.Background()
	disk, err := local.New("./var/uploads")
	if err != nil {
		log.Fatal(err)
	}

	info, err := disk.Put(ctx, "avatars/user-1.png", bytes.NewReader([]byte("png")), storage.PutOptions{
		ContentType: "image/png",
		MaxBytes:    5 << 20,
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("gravado em disco: %s (%d bytes)", info.Key, info.Size)
}
```

### 2. Combinando com `storage.TenantStore`

```go
package main

import (
	"context"

	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/infra/storage/driver/local"
)

func listTenantFiles(ctx context.Context, root, tenantID string) ([]storage.ObjectInfo, error) {
	disk, err := local.New(root)
	if err != nil {
		return nil, err
	}
	ts, err := storage.NewTenantStore(disk, tenantID)
	if err != nil {
		return nil, err
	}
	return ts.List(ctx, "exports/")
}
```

## Referência Completa da API

- `New(root string) (*Disk, error)`: valida/cria o diretório raiz e retorna o `storage.Store`.
- Métodos de `Disk`: `Put`, `Get`, `Stat`, `Exists`, `Delete`, `List`.

## Testes Offline

A suíte valida `Put`/`Get`/`Stat`/`Exists`/`Delete`, `MaxBytes`, `List` com prefixo, proteção contra *path traversal*, concorrência e integração com `TenantStore`:

```bash
go test -race ./infra/storage/driver/local/...
```

## Links Relacionados

- Núcleo `infra/storage`: [`storage.md`](storage.md)
- Diretórios temporários: [`tempdir.md`](tempdir.md)
