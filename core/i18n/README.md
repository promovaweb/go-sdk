# `core/i18n`: Internacionalização, Pluralização e Formatação Localizada em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/i18n.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/i18n)

O pacote `i18n` (`github.com/promovaweb/go-sdk/core/i18n`) oferece suporte completo a catálogos JSON de tradução, fallback automático de locale, interpolação segura, pluralização (`zero`, `one`, `other`), propagação via `context.Context`, middleware `net/http` com parser RFC 9110 de `Accept-Language` e formatação localizada de moeda (`int64`, sem `float64`) e data.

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
go get github.com/promovaweb/go-sdk/core/i18n
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/i18n`
- **Pacote Go:** `i18n`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** zero dependências externas, zero `replace` e zero CGO (100% biblioteca padrão do Go).

---

## Recursos Principais

1. **Catálogos JSON via `fs.FS` / `embed.FS` (`Bundle`):**
   - Totalmente *thread-safe* (`sync.RWMutex`).
   - Carrega arquivos `<locale>.json` (ex.: `pt-BR.json`, `pt.json`, `en.json`, `es.json`).
   - Suporta chaves planas ou objetos aninhados, achatados automaticamente com ponto (ex.: `nav.home`).
   - Também permite adicionar ou mesclar mensagens em runtime com `AddMessages`.
2. **Cadeia de Fallback Automática:**
   - Normaliza `_` para `-` e ajusta capitalização (ex.: `pt_br` → `pt-BR`).
   - Busca na ordem `pt-BR` → `pt` → `defaultLocale` (e base do `defaultLocale`, se aplicável).
   - Se a chave não existir em nenhum catálogo, retorna a própria chave.
3. **Interpolação Segura e Pluralização (`T`, `TN`):**
   - `T(ctx, key, params...)` e `TFor(locale, key, params...)` substituem `{{var}}` sem usar `text/template`.
   - `TN(ctx, key, count, params...)` e `TNFor(locale, key, count, params...)` suportam as formas `.zero`, `.one` e `.other`, injetando `{{count}}` automaticamente.
4. **Contexto e Middleware `net/http`:**
   - `WithLocale(ctx, locale)` e `LocaleFromContext(ctx)` propagam o idioma em requisições, jobs e e-mails.
   - `ParseAcceptLanguage(header)` implementa ordenação por *q-values* conforme a RFC 9110.
   - `Middleware(bundle, opts...)` detecta idioma por query param, cookie, função de preferência do usuário e cabeçalho `Accept-Language`.
5. **Formatação Localizada sem `float64`:**
   - `FormatMoneyCents(locale, cents int64, currency string)` usa 100% aritmética inteira `int64`, evitando erros de ponto flutuante e tratando corretamente valores negativos e `math.MinInt64`.
   - `FormatDate(locale, t time.Time, style DateStyle)` suporta `DateShort`, `DateMedium`, `DateLong` e `DateTimeShort`.

---

## Exemplos de Uso

### 1. Catálogos com `embed.FS`, Fallback e Pluralização

```go
package main

import (
	"context"
	"embed"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/i18n"
)

//go:embed locales/*.json
var localesFS embed.FS

func main() {
	bundle := i18n.NewBundle("en")
	if err := bundle.LoadFS(localesFS); err != nil {
		log.Fatal(err)
	}

	ctx := i18n.WithLocale(context.Background(), "pt-BR")

	fmt.Println(bundle.T(ctx, "greeting", map[string]any{"name": "Luiz"}))
	fmt.Println(bundle.TN(ctx, "items", 0))
	fmt.Println(bundle.TN(ctx, "items", 1))
	fmt.Println(bundle.TN(ctx, "items", 5))
}
```

### 2. Middleware HTTP com Precedência Completa

```go
package main

import (
	"fmt"
	"net/http"

	"github.com/promovaweb/go-sdk/core/i18n"
)

func buildHandler(bundle *i18n.Bundle) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		msg := bundle.T(r.Context(), "greeting", map[string]any{"name": "Visitante"})
		_, _ = fmt.Fprintln(w, msg)
	})

	return i18n.Middleware(
		bundle,
		i18n.WithQueryParam("lang"),
		i18n.WithCookieName("locale"),
		i18n.WithUserLocaleFunc(func(r *http.Request) string {
			return r.Header.Get("X-User-Locale")
		}),
	)(mux)
}
```

A ordem de precedência aplicada pelo `Middleware` é:

1. Parâmetro de query (`WithQueryParam`).
2. Cookie (`WithCookieName`).
3. Função de preferência do usuário (`WithUserLocaleFunc`).
4. Cabeçalho `Accept-Language` ordenado por *q-values* (RFC 9110).
5. `defaultLocale` configurado no `Bundle`.

### 3. Formatação de Moeda (`int64`) e Datas

```go
package main

import (
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/core/i18n"
)

func main() {
	fmt.Println(i18n.FormatMoneyCents("pt-BR", 123456, "BRL"))  // R$ 1.234,56
	fmt.Println(i18n.FormatMoneyCents("pt-BR", -1234, "BRL"))   // -R$ 12,34
	fmt.Println(i18n.FormatMoneyCents("en-US", 123456, "USD"))  // $1,234.56
	fmt.Println(i18n.FormatMoneyCents("es-ES", 123456, "EUR"))  // 1.234,56 €

	now := time.Date(2027, time.January, 2, 14, 30, 0, 0, time.UTC)
	fmt.Println(i18n.FormatDate("pt-BR", now, i18n.DateShort))     // 02/01/2027
	fmt.Println(i18n.FormatDate("pt-BR", now, i18n.DateMedium))    // 02 jan 2027
	fmt.Println(i18n.FormatDate("pt-BR", now, i18n.DateLong))      // 2 de janeiro de 2027
	fmt.Println(i18n.FormatDate("pt-BR", now, i18n.DateTimeShort)) // 02/01/2027 14:30
}
```

### 4. Mensagens Dinâmicas em Runtime (`AddMessages`)

```go
bundle := i18n.NewBundle("pt-BR")
err := bundle.AddMessages("pt_br", map[string]any{
	"checkout": map[string]any{
		"total": "Total do pedido: {{amount}}",
	},
})
if err != nil {
	panic(err)
}

amount := i18n.FormatMoneyCents("pt-BR", 9990, "BRL")
line := bundle.TFor("pt-BR", "checkout.total", map[string]any{"amount": amount})
// "Total do pedido: R$ 99,90"
```

---

## Formato dos Arquivos JSON

Os arquivos carregados por `LoadFS` podem combinar chaves planas e aninhadas:

```json
{
  "greeting": "Olá, {{name}}!",
  "nav": {
    "home": "Início",
    "about": "Sobre"
  },
  "items": {
    "zero": "Nenhum item encontrado",
    "one": "{{count}} item encontrado",
    "other": "{{count}} itens encontrados"
  }
}
```

Objetos aninhados são achatados com ponto (`.`). Assim, `nav.home` e `items.one` ficam disponíveis diretamente nas chamadas `T` e `TN`.

---

## API Resumida

| Símbolo | Descrição |
| --- | --- |
| `NewBundle(defaultLocale string) *Bundle` | Cria um bundle *thread-safe* com locale padrão normalizado. |
| `(*Bundle).DefaultLocale() string` | Retorna o locale padrão configurado. |
| `(*Bundle).LoadFS(fsys fs.FS) error` | Carrega todos os arquivos `<locale>.json` de um `fs.FS`. |
| `(*Bundle).AddMessages(locale string, msgs map[string]any) error` | Adiciona/mescla mensagens (planas ou aninhadas). |
| `(*Bundle).Locales() []string` | Lista em ordem alfabética os locales carregados. |
| `(*Bundle).T(ctx, key string, params ...map[string]any) string` | Traduz `key` usando o locale do contexto. |
| `(*Bundle).TFor(locale, key string, params ...map[string]any) string` | Traduz `key` para um locale explícito. |
| `(*Bundle).TN(ctx, key string, count int64, params ...map[string]any) string` | Traduz com pluralização usando o contexto. |
| `(*Bundle).TNFor(locale, key string, count int64, params ...map[string]any) string` | Traduz com pluralização para um locale explícito. |
| `WithLocale(ctx, locale string) context.Context` | Grava o locale normalizado no contexto. |
| `LocaleFromContext(ctx context.Context) string` | Lê o locale do contexto. |
| `ParseAcceptLanguage(header string) []string` | Faz parse do `Accept-Language` (RFC 9110). |
| `Middleware(bundle *Bundle, opts ...MiddlewareOption)` | Middleware `net/http` para detecção de locale. |
| `WithQueryParam(name string) MiddlewareOption` | Configura o parâmetro de query. |
| `WithCookieName(name string) MiddlewareOption` | Configura o nome do cookie. |
| `WithUserLocaleFunc(fn func(*http.Request) string)` | Configura a preferência de idioma do usuário. |
| `FormatMoneyCents(locale string, cents int64, currency string) string` | Formata moeda usando aritmética inteira `int64`. |
| `FormatDate(locale string, t time.Time, style DateStyle) string` | Formata data nos estilos `DateShort`, `DateMedium`, `DateLong` e `DateTimeShort`. |

---

## Testes Offline e Concorrência

Todos os testes rodam 100% offline usando `fstest.MapFS` e `net/http/httptest`, sem acesso à rede:

```bash
cd core/i18n
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.
