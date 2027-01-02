# `medialibrary`: Biblioteca de Mídias e Gestão de Cota Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/medialibrary.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/medialibrary)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../LICENSE)

O pacote `medialibrary` fornece uma biblioteca de mídias multi-tenant
fail-closed com gestão de cota de armazenamento por proprietário (`account`,
`user`, `custom`), detecção de tipo MIME por magic bytes, cálculo de SHA-256,
extração automática de dimensões de imagem (PNG/JPEG/GIF), variantes derivadas,
associações polimórficas com exclusão em cadeia e persistência em memória ou
`*sql.DB` (zero dependências externas).

Use este módulo quando sua aplicação precisar de:

- Upload centralizado com validação de cota antes de gravar no storage.
- Detecção confiável de tipo MIME sem depender da extensão do arquivo.
- Deduplicação lógica e compartilhamento de arquivos entre múltiplas entidades.
- Exclusão em cadeia que preserva arquivos ainda referenciados por outro alvo.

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
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Instalação e Dependências

Requer Go 1.27 ou superior:

```bash
go get github.com/promovaweb/go-sdk/modules/medialibrary
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/medialibrary`
- **Dependências internas:** `core/identity`, `core/tenant`, `infra/storage`, `runtime/events`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Toda operação de `Service` exige um tenant válido no `context.Context` via
`tenant.Require(ctx)`. Sem tenant, retorna `tenant.ErrMissingTenant`. Os
registros e chaves de armazenamento são isolados por `tenantID`.

### Cota e Contagem de Referências

`QuotaCheckerFunc` é executado antes do upload no `infra/storage`. Se o limite
for excedido, o serviço retorna `ErrStorageQuotaExceeded` e publica
`media.quota.exceeded`. A exclusão via `DeleteByTarget` remove o vínculo e só
apaga o objeto do storage quando não restam referências.

### Arquitetura do Pacote

```text
modules/medialibrary/
  types.go       -> Owner, Target, MediaItem, Variant, Usage, erros
  service.go     -> Service, opções With*, upload, cota, variantes, eventos
  store.go       -> interface Store e MemoryStore thread-safe
  sql_store.go   -> SQLStore sobre *sql.DB (PostgreSQL e SQLite)
  migrations.go  -> Migrations() fs.FS embutido via //go:embed
```

---

## Exemplos de Uso

### 1. Upload com Validação de Cota

```go
package main

import (
	"bytes"
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/modules/medialibrary"
)

func main() {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-acme")
	svc := medialibrary.NewService(
		medialibrary.NewMemoryStore(),
		storage.NewMemoryStore(),
		medialibrary.WithQuotaChecker(func(_ context.Context, _ medialibrary.Owner, current, adding int64) error {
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
		log.Fatal(err)
	}

	usage, _ := svc.GetUsage(ctx, owner)
	fmt.Printf("ID=%s Bytes=%d TotalOwner=%d\n", item.ID, item.ByteSize, usage.TotalBytes)
}
```

### 2. Vínculos Polimórficos e Exclusão em Cadeia

```go
targetA := medialibrary.Target{Type: "post", ID: "1"}
targetB := medialibrary.Target{Type: "page", ID: "home"}

// Compartilha a mesma mídia em dois alvos
if err := svc.Attach(ctx, item.ID, targetA); err != nil {
	return err
}
if err := svc.Attach(ctx, item.ID, targetB); err != nil {
	return err
}

// Excluir vínculos do post preserva o arquivo porque page/home ainda aponta para ele
if err := svc.DeleteByTarget(ctx, targetA); err != nil {
	return err
}
```

### 3. Variantes e URL Pré-assinada

```go
// Adiciona thumbnail derivada ao item
_, err := svc.AddVariant(ctx, item.ID, medialibrary.VariantInput{
	Name:     "thumb",
	Filename: "hero-thumb.txt",
	Content:  bytes.NewReader([]byte("thumb")),
})
if err != nil {
	return err
}

// Gera URL pré-assinada (quando o driver de infra/storage suporta storage.Signer)
url, err := svc.SignedURL(ctx, item.ID, 15*time.Minute)
_, _ = url, err
```

---

## Persistência SQL, Migrations e Laravel

```go
migrator := db.NewMigrator(database)
if err := migrator.Apply(medialibrary.Migrations()); err != nil {
	return err
}
store, err := medialibrary.NewSQLStore(
	database,
	medialibrary.WithPostgresPlaceholders(),
)
if err != nil {
	return err
}
svc := medialibrary.NewService(store, bucket)
```

Para exportar as migrations para Laravel:

```bash
gosdk migrations export --modules medialibrary --format laravel
```

---

## Referência Completa da API

### Opções de `NewService(store Store, bucket storage.Store, opts ...Option)`

| Opção | Descrição |
| --- | --- |
| `WithEventBus(bus *events.Bus)` | Publica eventos de domínio no barramento. |
| `WithQuotaChecker(fn QuotaCheckerFunc)` | Valida cota antes de gravar bytes. |
| `WithClock(fn func() time.Time)` | Substitui o relógio do sistema em testes. |
| `WithIDGenerator(fn func() string)` | Substitui o gerador de IDs. |

### Métodos Principais de `Service`

| Método | Descrição |
| --- | --- |
| `Upload(ctx, UploadInput)` | Faz upload com magic bytes, SHA-256 e cota. |
| `RegisterGenerated(ctx, input)` | Registra arquivo já gerado em storage. |
| `AddVariant(ctx, mediaID, input)` | Adiciona variante derivada (ex.: thumbnail). |
| `Duplicate(ctx, mediaID, owner)` | Clona item e variantes contabilizando cota. |
| `Attach(ctx, mediaID, Target)` | Vincula mídia a uma entidade polimórfica. |
| `Detach(ctx, mediaID, Target)` | Remove vínculo sem apagar arquivo compartilhado. |
| `ListByTarget(ctx, Target)` | Lista mídias associadas a um alvo. |
| `DeleteByTarget(ctx, Target)` | Remove vínculos e limpa órfãos no storage. |
| `GetUsage(ctx, Owner)` | Retorna consumo atual de bytes do proprietário. |
| `SignedURL(ctx, mediaID, ttl)` | Gera URL pré-assinada via `storage.Signer`. |

### Eventos Publicados (`runtime/events`)

- `media.uploaded`
- `media.duplicated`
- `media.deleted`
- `media.quota.exceeded`

### Erros Sentinela

- `ErrStorageQuotaExceeded`: limite de armazenamento do proprietário excedido.

---

## Testes Offline

```bash
cd modules/medialibrary && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT License. Consulte o arquivo [LICENSE](../../LICENSE) para mais detalhes.
