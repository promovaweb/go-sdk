# `storage`: Armazenamento de Arquivos e Objetos Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/storage.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/storage)

O pacote `storage` fornece uma abstração enxuta para armazenamento de arquivos e objetos em Go, construída apenas com a biblioteca padrão e `github.com/promovaweb/go-sdk/core/tenant`. Ele inclui normalização segura de chaves contra path traversal (`CleanKey`), uma implementação em memória thread-safe (`MemoryStore`) com cálculo automático de ETag em SHA-256 e limite de tamanho (`MaxBytes`), e um wrapper multi-tenant *fail-closed* (`TenantStore`).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/storage
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/storage`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/tenant` e biblioteca padrão do Go.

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

## Uso Básico com `MemoryStore`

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

	info, err := store.Put(ctx, "docs/contrato.txt", strings.NewReader("conteudo do contrato"), storage.PutOptions{
		ContentType: "text/plain",
		Metadata:    map[string]string{"autor": "equipe"},
		MaxBytes:    1024 * 1024,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Salvo: %s (%d bytes, ETag=%s)\n", info.Key, info.Size, info.ETag)

	rc, meta, err := store.Get(ctx, "docs/contrato.txt")
	if err != nil {
		panic(err)
	}
	defer rc.Close()

	data, _ := io.ReadAll(rc)
	fmt.Printf("Lido (%s): %s\n", meta.ContentType, string(data))
}
```

---

## Isolamento Multi-Tenant (*Fail-Closed*)

O `TenantStore` exige um tenant válido no `context.Context` via `tenant.FromContext(ctx)`. Todas as chaves são prefixadas com `<tenantID>/` no store subjacente, e o prefixo é removido automaticamente nas respostas de `Put`, `Get`, `Stat` e `List`.

```go
package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	base := storage.NewMemoryStore()
	store := storage.NewTenantStore(base)

	ctxAcme := tenant.MustWithTenant(context.Background(), "acme")
	ctxBeta := tenant.MustWithTenant(context.Background(), "beta")

	_, _ = store.Put(ctxAcme, "faturas/2027-01.pdf", strings.NewReader("pdf-acme"), storage.PutOptions{
		ContentType: "application/pdf",
	})

	// O tenant "beta" não enxerga objetos do tenant "acme".
	_, err := store.Stat(ctxBeta, "faturas/2027-01.pdf")
	fmt.Println("Stat no tenant beta:", err) // storage: object not found

	// Listagem no tenant "acme" devolve chaves sem o prefixo "acme/".
	items, _ := store.List(ctxAcme, "faturas/")
	for _, item := range items {
		fmt.Println("Item em acme:", item.Key)
	}
}
```

---

## Referência da API

### Erros Sentinela

- **`ErrNotFound`**: o objeto solicitado não existe no armazenamento.
- **`ErrInvalidKey`**: chave ou prefixo vazio, composto apenas de espaços, `.` ou contendo caractere nulo (`\x00`).
- **`ErrPathTraversal`**: chave contém segmentos `..`, barra inicial (`/` ou `\`) ou barras invertidas (`\`).
- **`ErrTooLarge`**: o conteúdo enviado em `Put` excede `PutOptions.MaxBytes`.

### Tipos e Interfaces

- **`ObjectInfo`**: metadados de um objeto armazenado (`Key`, `Size`, `ContentType`, `ETag`, `Metadata`, `UpdatedAt`) e método `Clone() ObjectInfo` para cópia defensiva.
- **`PutOptions`**: opções para `Put` (`ContentType`, `Metadata`, `MaxBytes`).
- **`Store`**: contrato principal com `Put`, `Get`, `Stat`, `Delete` e `List`.
- **`Signer`**: interface opcional com `SignedURL(ctx, key, method, ttl) (string, error)` para emissão de URLs pré-assinadas.

### Funções e Implementações

- **`CleanKey(key string) (string, error)`**: normaliza a chave (remove barras duplicadas e segmentos `.`) e rejeita chaves vazias, bytes nulos, barras iniciais e tentativas de path traversal (`..`).
- **`NewMemoryStore() *MemoryStore`**: cria um store em memória seguro para uso concorrente (`sync.RWMutex`), com ETag em SHA-256, validação de `MaxBytes` e cópias defensivas de bytes e metadados.
- **`NewTenantStore(store Store) *TenantStore`**: envolve qualquer `Store` aplicando isolamento por tenant *fail-closed* (retorna `tenant.ErrMissingTenant` quando não há tenant no contexto) e delega `SignedURL` quando o store subjacente implementa `Signer`.

---

## Licença

Licenciado sob a Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

