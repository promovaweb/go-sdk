# `slug`: Slugs PT-BR/Unicode, ShortIDs, Unicidade e Histórico 301

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/slug.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/slug)

O pacote `slug` fornece um framework completo para geração, validação, unicidade plugável e histórico de slugs (para redirecionamentos HTTP 301) em Go puro, usando **apenas a biblioteca padrão do Go** (zero dependências externas).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/slug
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/slug`
- **Versão mínima do Go:** `go 1.27`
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

- **Transliteração PT-BR e Unicode/Latin (`Slugify`):** converte acentos (`ç`, `ã`, `á`, `é`, `ê`, `ó`, `ô`, `õ`, `ú`, `ü`, `ñ`, entre outros), suporta separador configurável (`'-'` ou `'_'`), controle de minúsculas e `MaxLength` inteligente em fronteira de palavra.
- **Modos de Geração (`Generator`):**
  - `ModeText`: slug limpo a partir do texto.
  - `ModeTextWithSuffix`: texto + sufixo aleatório com `WithSuffixLength` e `WithPrefix` opcional.
  - `ModeRandom`: ShortID criptograficamente seguro via `crypto/rand` com alfabeto sem caracteres ambíguos (`23456789abcdefghjkmnpqrstuvwxyz`) e prefixo opcional (ex.: `usr_k7x9m2p4`).
- **Palavras Reservadas e Validação:** `DefaultReserved()` com 26 termos protegidos, extensível com `WithReserved(...)`, além de `Validate` e `IsValid`.
- **Unicidade Plugável (`GenerateUnique`):** interface `Checker`, adaptador `CheckerFunc` e `SQLChecker` sobre `*sql.DB` com validação estrita de identificadores (`^[a-zA-Z_][a-zA-Z0-9_]*$`) contra SQL injection, suporte a `WithTenantFilter`, `WithExcludeID` e placeholders `?` ou `$1`.
- **Histórico de Slugs (`HistoryStore`):** `MemoryHistoryStore` thread-safe com resolução de cadeias de renomeações (`A -> B -> C` resolve `A -> C` com `redirected = true`) para redirects HTTP 301.

---

## Exemplos de Uso

### Transliteração, Validação e ShortID

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/slug"
)

func main() {
	s := slug.Slugify("Programação em Go: Ação & Soluções!", slug.WithMaxLength(32))
	fmt.Println(s) // programacao-em-go-acao-solucoes

	gen := slug.NewGenerator(
		slug.WithMode(slug.ModeRandom),
		slug.WithPrefix("usr_"),
		slug.WithRandomLength(8),
	)
	id, _ := gen.Generate("")
	fmt.Println(id) // usr_k7x9m2p4
}
```

### Unicidade com `CheckerFunc` e `SQLChecker`

```go
gen := slug.NewGenerator(slug.WithCollisionStrategy(slug.CollisionSequential))
unique, err := gen.GenerateUnique(ctx, "Meu Artigo", slug.CheckerFunc(func(ctx context.Context, s string) (bool, error) {
	return s == "meu-artigo", nil
}))
// unique == "meu-artigo-2"

checker, err := slug.NewSQLChecker(db, "posts", "slug",
	slug.WithTenantFilter("tenant_id", "tenant-1"),
	slug.WithExcludeID("id", 42),
	slug.WithPlaceholderStyle(slug.PlaceholderDollar),
)
```

### Histórico de Slugs para Redirects HTTP 301

```go
store := slug.NewMemoryHistoryStore()
_ = store.RecordChange(ctx, slug.HistoryEntry{
	TenantID: "t1", EntityType: "post", EntityID: "1",
	OldSlug: "titulo-antigo", CurrentSlug: "titulo-intermediario",
})
_ = store.RecordChange(ctx, slug.HistoryEntry{
	TenantID: "t1", EntityType: "post", EntityID: "1",
	OldSlug: "titulo-intermediario", CurrentSlug: "titulo-final",
})

current, redirected, _ := store.ResolveCurrent(ctx, "t1", "post", "titulo-antigo")
// current == "titulo-final", redirected == true
```

---

## Testes

```bash
cd core/slug && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

MIT
