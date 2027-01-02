# `tenant` — Validação Multi-Tenant Fail-Closed, Contexto e Middleware `net/http`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/tenant.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/tenant)

O pacote `tenant` oferece validação rigorosa (fail-closed) de identificadores de tenant, propagação segura via `context.Context` e middleware/extratores `net/http` construídos **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

Ele impede problemas clássicos de arquiteturas multi-tenant, como requisições processadas sem tenant, injeção de caracteres inválidos em chaves de cache/banco e ataques de *path traversal* (`..`, `.`) quando o ID do tenant é usado em caminhos de arquivos ou buckets.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/tenant
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/tenant`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas `context`, `errors`, `fmt`, `net`, `net/http` e `strings`).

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

## Uso Básico

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	// Validação direta
	id := tenant.ID("acme-prod_01")
	if err := id.Validate(); err != nil {
		log.Fatal(err)
	}

	// Propagação fail-closed no contexto
	ctx, err := tenant.WithTenant(context.Background(), id.String())
	if err != nil {
		log.Fatal(err)
	}

	// Recuperação obrigatória no domínio
	current, err := tenant.Require(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Tenant ativo:", current)
}
```

---

## Exemplo Completo: Middleware HTTP com `ChainExtractor` + Teste Offline

```go
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/promovaweb/go-sdk/core/tenant"
)

func newServer() http.Handler {
	// Tenta primeiro o header X-Tenant-ID; se ausente, tenta subdomínio *.app.exemplo.com.
	// Se o header existir mas for inválido, falha fechado imediatamente (não faz fallback).
	extractor := tenant.ChainExtractor(
		tenant.HeaderExtractor(""), // usa tenant.DefaultHeader ("X-Tenant-ID")
		tenant.SubdomainExtractor("app.exemplo.com"),
	)

	customErr := tenant.WithErrorHandler(func(w http.ResponseWriter, r *http.Request, err error) {
		status := http.StatusBadRequest
		if errors.Is(err, tenant.ErrMissingTenant) {
			status = http.StatusUnauthorized
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
	})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tid, err := tenant.Require(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte("ok:" + tid))
	})

	return tenant.Middleware(extractor, customErr)(handler)
}

func TestTenantMiddleware(t *testing.T) {
	srv := newServer()

	// 1) Sem header e sem subdomínio -> 401 (ErrMissingTenant)
	req1 := httptest.NewRequest(http.MethodGet, "https://app.exemplo.com/items", nil)
	rec1 := httptest.NewRecorder()
	srv.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusUnauthorized {
		t.Fatalf("esperava 401, obteve %d", rec1.Code)
	}

	// 2) Subdomínio válido -> 200
	req2 := httptest.NewRequest(http.MethodGet, "https://acme.app.exemplo.com:8443/items", nil)
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK || rec2.Body.String() != "ok:acme" {
		t.Fatalf("esperava 200 ok:acme, obteve %d %q", rec2.Code, rec2.Body.String())
	}

	// 3) Header com path traversal -> 400 (ErrInvalidTenant), sem fallback para subdomínio
	req3 := httptest.NewRequest(http.MethodGet, "https://acme.app.exemplo.com/items", nil)
	req3.Header.Set(tenant.DefaultHeader, "../etc")
	rec3 := httptest.NewRecorder()
	srv.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400, obteve %d", rec3.Code)
	}
}
```

---

## Referência da API

### Constantes Exportadas

| Constante | Tipo | Valor | Descrição |
| --- | --- | --- | --- |
| `MaxIDLength` | `int` (untyped) | `128` | Comprimento máximo permitido para um identificador de tenant. |
| `DefaultHeader` | `string` (untyped) | `"X-Tenant-ID"` | Cabeçalho HTTP padrão inspecionado por `HeaderExtractor("")`. |

### Tipos Exportados

- **`ID`** (`type ID string`): Representa um identificador de tenant validável. Possui os métodos `String() string` e `Validate() error`.
- **`Extractor`** (`type Extractor func(*http.Request) (string, error)`): Função que extrai um identificador de tenant de uma requisição HTTP. Deve retornar `ErrMissingTenant` quando a fonte estiver ausente.
- **`ErrorHandler`** (`type ErrorHandler func(w http.ResponseWriter, r *http.Request, err error)`): Callback responsável por escrever a resposta HTTP quando a extração ou validação do tenant falha no `Middleware`.
- **`Option`** (`type Option func(*middlewareConfig)`): Opção funcional para configurar o comportamento de `Middleware`.

### Funções, Métodos e Opções Exportadas

#### Tipo `ID` e Validação

- **`(id ID) String() string`**
  - **Parâmetros:** nenhum.
  - **Retorno:** `string`.
  - **Descrição:** Retorna a representação em `string` do `ID`.
- **`(id ID) Validate() error`**
  - **Parâmetros:** nenhum.
  - **Retorno:** `error`.
  - **Descrição:** Valida o `ID` delegando para `Validate(string(id))`.
- **`Validate(id string) error`**
  - **Parâmetros:** `id string`.
  - **Retorno:** `error`.
  - **Descrição:** Verifica se `id` é não vazio, tem no máximo `128` caracteres, contém apenas `[a-zA-Z0-9._-]` e não contém `.` isolado, `..` ou substring `..`.

#### Contexto

- **`WithTenant(ctx context.Context, id string) (context.Context, error)`**
  - **Parâmetros:** `ctx context.Context`, `id string`.
  - **Retorno:** `(context.Context, error)`.
  - **Descrição:** Valida `id` e retorna um contexto derivado contendo o tenant. **Fail-closed:** retorna `(nil, err)` se `id` for vazio ou inválido. Se `ctx == nil`, usa `context.Background()`.
- **`MustWithTenant(ctx context.Context, id string) context.Context`**
  - **Parâmetros:** `ctx context.Context`, `id string`.
  - **Retorno:** `context.Context`.
  - **Descrição:** Anexa `id` a `ctx` ou dispara `panic(err)` se `id` for vazio ou inválido.
- **`FromContext(ctx context.Context) (string, bool)`**
  - **Parâmetros:** `ctx context.Context`.
  - **Retorno:** `(string, bool)`.
  - **Descrição:** Recupera o tenant ID de `ctx`. Retorna `("", false)` se `ctx == nil`, se não houver tenant ou se o valor falhar em `Validate`.
- **`Require(ctx context.Context) (string, error)`**
  - **Parâmetros:** `ctx context.Context`.
  - **Retorno:** `(string, error)`.
  - **Descrição:** Recupera o tenant ID de `ctx` ou retorna `("", ErrMissingTenant)` quando ausente.

#### Extratores e Middleware HTTP

- **`WithErrorHandler(fn ErrorHandler) Option`**
  - **Parâmetros:** `fn ErrorHandler`.
  - **Retorno:** `Option`.
  - **Descrição:** Personaliza o handler de erro do `Middleware`. Ignorado se `fn == nil`.
- **`HeaderExtractor(header string) Extractor`**
  - **Parâmetros:** `header string`.
  - **Retorno:** `Extractor`.
  - **Descrição:** Lê o tenant do cabeçalho HTTP informado (ou `DefaultHeader` se `header` for vazio/espaços) e o valida com `Validate`.
- **`SubdomainExtractor(baseDomain string) Extractor`**
  - **Parâmetros:** `baseDomain string`.
  - **Retorno:** `Extractor`.
  - **Descrição:** Extrai o subdomínio anterior a `baseDomain` do `r.Host` (removendo porta e ponto final, case-insensitive) e o valida com `Validate`.
- **`ChainExtractor(extractors ...Extractor) Extractor`**
  - **Parâmetros:** `extractors ...Extractor`.
  - **Retorno:** `Extractor`.
  - **Descrição:** Tenta os extratores em ordem. Avança para o próximo apenas quando o erro é `ErrMissingTenant`; qualquer outro erro (como `ErrInvalidTenant`) interrompe imediatamente.
- **`Middleware(extractor Extractor, opts ...Option) func(http.Handler) http.Handler`**
  - **Parâmetros:** `extractor Extractor`, `opts ...Option`.
  - **Retorno:** `func(http.Handler) http.Handler`.
  - **Descrição:** Middleware `net/http` fail-closed que extrai, valida e injeta o tenant no `r.Context()`. Rejeita requisições inválidas/ausentes com HTTP `400 Bad Request` por padrão.

---

## Erros Sentinela e Comportamento Fail-Closed

- **`ErrMissingTenant`** (`"tenant: missing tenant id"`): Ocorre quando o ID é vazio em `Validate`/`WithTenant`, quando o tenant está ausente em `Require`, quando a requisição é `nil` ou o cabeçalho/subdomínio está ausente nos extratores, ou quando `extractor == nil` no `Middleware`.
- **`ErrInvalidTenant`** (`"tenant: invalid tenant id"`): Ocorre quando o ID excede `MaxIDLength` (128), é `"."`, `".."`, contém `".."` (path traversal), ou contém qualquer caractere fora de `[a-zA-Z0-9._-]`. Sempre encapsulado com `%w` (use `errors.Is(err, tenant.ErrInvalidTenant)`).

### Garantias de Segurança

- **Fail-closed em `WithTenant`:** nunca anexa um tenant inválido; retorna `(nil, err)` para impedir uso acidental do contexto.
- **Fail-closed em `ChainExtractor`:** se o primeiro extrator encontrar um header malformado (ex.: `X-Tenant-ID: ../root`), ele **não** faz fallback para o subdomínio; retorna `ErrInvalidTenant` imediatamente.
- **Revalidação na leitura:** `FromContext` revalida o valor recuperado com `Validate`, retornando `("", false)` caso esteja inválido.
- **Middleware seguro por padrão:** se `extractor == nil`, o middleware rejeita todas as requisições com `ErrMissingTenant` (HTTP 400 por padrão) em vez de deixá-las passar.

---

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.

