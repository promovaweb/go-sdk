# `infra/storage`: Armazenamento de Arquivos e Objetos Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/storage.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/storage)

O pacote `storage` fornece uma abstração enxuta para armazenamento de arquivos e objetos em Go, construída apenas com a biblioteca padrão e `github.com/promovaweb/go-sdk/core/tenant`. Ele inclui normalização segura de chaves contra path traversal (`CleanKey`), uma implementação em memória *thread-safe* (`MemoryStore`) com cálculo automático de ETag em SHA-256 e limite de tamanho (`MaxBytes`), e um wrapper multi-tenant *fail-closed* (`TenantStore`).

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/storage
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/storage`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/tenant` e biblioteca padrão do Go.

---

## Arquitetura e Segurança

- **Anti-path traversal:** `CleanKey` rejeita barras iniciais, bytes nulos, barras invertidas e segmentos `..` (`ErrPathTraversal`).
- **Multi-tenancy *fail-closed*:** `TenantStore` exige tenant válido via `tenant.FromContext(ctx)` e prefixa chaves com `<tenantID>/`, removendo o prefixo nas respostas.
- **Limite de upload:** `PutOptions.MaxBytes` protege contra exaustão de memória/disco (`ErrTooLarge`).
- **Integridade:** `MemoryStore` calcula ETag em SHA-256 automaticamente e faz cópia defensiva de bytes e metadados.

---

## Exemplos de Uso

### 1. Uso Básico com `MemoryStore`

```go
package main

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/promovaweb/go-sdk/infra/storage"
)

func main() {
	ctx := context.Background()
	store := storage.NewMemoryStore()

	info, err := store.Put(ctx, "docs/contrato.txt", strings.NewReader("conteudo"), storage.PutOptions{
		ContentType: "text/plain",
		Metadata:    map[string]string{"autor": "equipe"},
		MaxBytes:    1024 * 1024,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Salvo: %s (%d bytes, ETag=%s)\n", info.Key, info.Size, info.ETag)

	rc, meta, _ := store.Get(ctx, "docs/contrato.txt")
	defer rc.Close()
	data, _ := io.ReadAll(rc)
	fmt.Printf("Lido (%s): %s\n", meta.ContentType, string(data))
}
```

### 2. Isolamento Multi-Tenant com `TenantStore`

```go
base := storage.NewMemoryStore()
store := storage.NewTenantStore(base)
ctxAcme := tenant.MustWithTenant(context.Background(), "acme")
ctxBeta := tenant.MustWithTenant(context.Background(), "beta")

_, _ = store.Put(ctxAcme, "faturas/2027-01.pdf", strings.NewReader("pdf-acme"), storage.PutOptions{ContentType: "application/pdf"})
_, err := store.Stat(ctxBeta, "faturas/2027-01.pdf") // ErrNotFound
fmt.Println("Isolado:", err)
```

---

## Referência Completa da API

- **Interfaces:** `Store` (`Put`, `Get`, `Stat`, `Delete`, `List`), `Signer` (`SignedURL`).
- **Tipos:** `ObjectInfo` (`Key`, `Size`, `ContentType`, `ETag`, `Metadata`, `UpdatedAt`, `Clone()`), `PutOptions` (`ContentType`, `Metadata`, `MaxBytes`).
- **Funções:** `CleanKey(key)`, `NewMemoryStore()`, `NewTenantStore(store)`.
- **Erros sentinela:** `ErrNotFound`, `ErrInvalidKey`, `ErrPathTraversal`, `ErrTooLarge`.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/storage && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
