# `medialibrary`: Biblioteca de Mídias e Gestão de Cota Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/medialibrary.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/medialibrary)

O pacote `medialibrary` fornece uma biblioteca de mídias multi-tenant fail-closed com gestão de cota de armazenamento por proprietário (`account`, `user`, `custom`), detecção de tipo MIME por magic bytes, cálculo de SHA-256, extração de dimensões de imagem, variantes derivadas, associações polimórficas com exclusão em cadeia e persistência em memória ou `*sql.DB` (zero dependências externas).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/medialibrary
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/medialibrary`
- **Versão mínima do Go:** `go 1.27`
- **Dependências internas:** `core/identity`, `core/tenant`, `infra/storage`, `runtime/events`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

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

## Recursos Principais

- **Isolamento multi-tenant fail-closed:** todas as operações exigem um tenant válido em `context.Context` via `tenant.Require(ctx)`.
- **Upload e geração (`Upload`, `RegisterGenerated`):** detecção de MIME por magic bytes, SHA-256 automático, dimensões de imagens (PNG/JPEG/GIF) e preenchimento automático de `UploadedBy` via `core/identity`.
- **Cota de armazenamento plugável (`QuotaCheckerFunc`):** valida cota antes de gravar no bucket (`infra/storage`), retorna `ErrStorageQuotaExceeded`, publica `media.quota.exceeded` e libera cota ao excluir arquivos ou variantes.
- **Variantes e duplicação (`AddVariant`, `Duplicate`):** armazena versões derivadas (ex.: thumbnails) e clona arquivos com variantes contabilizando o total de bytes na cota.
- **Vínculos polimórficos e exclusão em cadeia (`Attach`, `Detach`, `ListByTarget`, `DeleteByTarget`):** mantém contagem de referências por `Target{Type, ID}`, preservando mídias compartilhadas e removendo do storage apenas arquivos sem outros vínculos.
- **URLs pré-assinadas (`SignedURL`):** delega para `storage.Signer` quando o driver de armazenamento suporta assinatura.
- **Persistência flexível e migrações embarcadas:** `MemoryStore` thread-safe para testes offline, `SQLStore` sobre `*sql.DB` (PostgreSQL e SQLite, zero CGO) e `Migrations() fs.FS`.

---

## Exemplo de Uso

```go
package main

import (
	"bytes"
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/modules/medialibrary"
)

func main() {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-acme")
	svc := medialibrary.NewService(
		medialibrary.NewMemoryStore(),
		storage.NewMemoryStore(),
		medialibrary.WithQuotaChecker(func(ctx context.Context, owner medialibrary.Owner, current, adding int64) error {
			const limit = 100 * 1024 * 1024 // 100 MiB
			if current+adding > limit {
				return medialibrary.ErrStorageQuotaExceeded
			}
			return nil
		}),
	)

	owner := medialibrary.Owner{Kind: medialibrary.OwnerAccount, ID: "acc_1"}
	item, err := svc.Upload(ctx, medialibrary.UploadInput{
		Owner:      owner,
		Collection: "banners",
		Filename:   "hero.txt",
		Content:    bytes.NewReader([]byte("conteudo da midia")),
		Targets:    []medialibrary.Target{{Type: "page", ID: "home"}},
	})
	if err != nil {
		panic(err)
	}

	usage, _ := svc.GetUsage(ctx, owner)
	fmt.Printf("ID=%s Bytes=%d TotalOwner=%d\n", item.ID, item.ByteSize, usage.TotalBytes)
}
```

---

## Eventos Publicados (`runtime/events`)

- `media.uploaded`
- `media.duplicated`
- `media.deleted`
- `media.quota.exceeded`

---

## Testes

```bash
cd modules/medialibrary && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT
