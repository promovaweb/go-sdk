# Módulo `tenant`

O módulo `github.com/promovaweb/go-sdk/core/tenant` provê validação multi-tenant fail-closed, propagação via `context.Context` e middleware/extratores `net/http` sem dependências externas.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/tenant
```

- **Import path:** `github.com/promovaweb/go-sdk/core/tenant`
- **Go:** `1.27+`
- **Dependências externas:** nenhuma (apenas `context`, `errors`, `fmt`, `net`, `net/http`, `strings`).

---

## Visão Geral

O pacote garante que todo identificador de tenant que entra na aplicação:

- seja não vazio;
- tenha no máximo `MaxIDLength` (`128`) bytes;
- contenha apenas caracteres seguros `[a-zA-Z0-9._-]`;
- não contenha segmentos de *path traversal* (`"."`, `".."` ou qualquer ocorrência de `".."`).

Além das funções de contexto, o pacote inclui extratores HTTP prontos (`HeaderExtractor`, `SubdomainExtractor`, `ChainExtractor`) e um `Middleware` `net/http` configurável via `WithErrorHandler`.

---

## Exemplos Práticos

### Uso Básico

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	ctx, err := tenant.WithTenant(context.Background(), "empresa-01")
	if err != nil {
		log.Fatal(err)
	}

	if id, ok := tenant.FromContext(ctx); ok {
		fmt.Println("FromContext:", id)
	}

	id, err := tenant.Require(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Require:", id)
}
```

### Caso Real: Middleware HTTP + Teste Offline

```go
package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/promovaweb/go-sdk/core/tenant"
)

func TestMiddlewareHeaderAndSubdomain(t *testing.T) {
	ext := tenant.ChainExtractor(
		tenant.HeaderExtractor("X-Org-ID"),
		tenant.SubdomainExtractor("saas.local"),
	)

	mw := tenant.Middleware(ext)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := tenant.Require(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(id))
	})

	handler := mw(next)

	// Header explícito tem prioridade sobre subdomínio
	req := httptest.NewRequest(http.MethodGet, "http://sub.saas.local/v1/data", nil)
	req.Header.Set("X-Org-ID", "org_99")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || rec.Body.String() != "org_99" {
		t.Fatalf("esperava 200 org_99, obteve %d %q", rec.Code, rec.Body.String())
	}

	// Sem header e sem subdomínio -> 400 Bad Request padrão
	reqMissing := httptest.NewRequest(http.MethodGet, "http://saas.local/v1/data", nil)
	recMissing := httptest.NewRecorder()
	handler.ServeHTTP(recMissing, reqMissing)

	if recMissing.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400, obteve %d", recMissing.Code)
	}
}
```

---

## Referência de Constantes e Tipos Exportados

| Símbolo | Tipo / Definição | Descrição |
| --- | --- | --- |
| `MaxIDLength` | `const MaxIDLength = 128` | Tamanho máximo aceito para um tenant ID. |
| `DefaultHeader` | `const DefaultHeader = "X-Tenant-ID"` | Header HTTP padrão de `HeaderExtractor`. |
| `ID` | `type ID string` | Tipo nomeado para tenant ID com `String() string` e `Validate() error`. |
| `Extractor` | `type Extractor func(*http.Request) (string, error)` | Extrator de tenant ID a partir de `*http.Request`. |
| `ErrorHandler` | `type ErrorHandler func(w http.ResponseWriter, r *http.Request, err error)` | Manipulador de erro do `Middleware`. |
| `Option` | `type Option func(*middlewareConfig)` | Opção funcional para `Middleware`. |

---

## Referência de Funções, Métodos e Opções Exportadas

| Assinatura | Parâmetros | Retorno | Descrição |
| --- | --- | --- | --- |
| `(id ID) String() string` | — | `string` | Converte `ID` para `string`. |
| `(id ID) Validate() error` | — | `error` | Executa `Validate(string(id))`. |
| `Validate(id string) error` | `id string` | `error` | Valida formato, comprimento e ausência de path traversal. |
| `WithTenant(ctx context.Context, id string) (context.Context, error)` | `ctx context.Context`, `id string` | `(context.Context, error)` | Valida `id` e retorna contexto derivado; retorna `(nil, err)` se inválido. |
| `MustWithTenant(ctx context.Context, id string) context.Context` | `ctx context.Context`, `id string` | `context.Context` | Igual a `WithTenant`, mas dispara `panic(err)` em caso de erro. |
| `FromContext(ctx context.Context) (string, bool)` | `ctx context.Context` | `(string, bool)` | Lê e revalida o tenant do contexto; retorna `("", false)` se ausente ou inválido. |
| `Require(ctx context.Context) (string, error)` | `ctx context.Context` | `(string, error)` | Retorna o tenant do contexto ou `ErrMissingTenant`. |
| `WithErrorHandler(fn ErrorHandler) Option` | `fn ErrorHandler` | `Option` | Substitui o handler de erro padrão (HTTP 400) do `Middleware`. |
| `HeaderExtractor(header string) Extractor` | `header string` | `Extractor` | Extrai e valida o tenant do header informado (ou `DefaultHeader`). |
| `SubdomainExtractor(baseDomain string) Extractor` | `baseDomain string` | `Extractor` | Extrai e valida o subdomínio antes de `baseDomain` (ignora porta e trailing dot). |
| `ChainExtractor(extractors ...Extractor) Extractor` | `extractors ...Extractor` | `Extractor` | Executa extratores em cadeia; só faz fallback em `ErrMissingTenant`. |
| `Middleware(extractor Extractor, opts ...Option) func(http.Handler) http.Handler` | `extractor Extractor`, `opts ...Option` | `func(http.Handler) http.Handler` | Middleware `net/http` fail-closed que injeta o tenant validado no contexto. |

---

## Erros Sentinela e Segurança (Fail-Closed)

| Erro Sentinela | Valor | Condições de disparo |
| --- | --- | --- |
| `ErrMissingTenant` | `errors.New("tenant: missing tenant id")` | Tenant vazio, ausente no contexto, ausente na requisição ou `extractor == nil`. |
| `ErrInvalidTenant` | `errors.New("tenant: invalid tenant id")` | Comprimento `> 128`, `"."`, `".."`, substring `".."`, ou caractere fora de `[a-zA-Z0-9._-]`. |

### Comportamento Fail-Closed

- `WithTenant` retorna `nil` no contexto em caso de erro, impossibilitando propagação parcial.
- `ChainExtractor` interrompe imediatamente em `ErrInvalidTenant`, evitando *fallback* inseguro quando um header malicioso é enviado junto de um subdomínio válido.
- `Middleware` rejeita qualquer requisição com `ErrMissingTenant` ou `ErrInvalidTenant` (HTTP 400 por padrão) antes de chamar `next.ServeHTTP`.
