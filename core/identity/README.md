# `identity` — Modelo de Ator Imutável e Propagação via `context.Context`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/identity.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/identity)

O pacote `identity` fornece um modelo de ator (`Actor`) imutável, tipado e seguro para propagação via `context.Context`, construído **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

Ele resolve um problema recorrente em APIs, workers e sistemas multi-tenant: representar quem está executando uma operação (usuário, serviço, agente de IA, job de sistema ou chamador anônimo) sem acoplar o domínio a frameworks HTTP ou bibliotecas de autenticação, garantindo **cópias defensivas** contra mutação acidental de slices e mapas compartilhados entre goroutines.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/identity
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/identity`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas `context`, `maps` e `slices` da standard library).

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

	"github.com/promovaweb/go-sdk/core/identity"
)

func main() {
	actor := identity.Actor{
		ID:       "usr_01J9X7",
		Type:     identity.TypeUser,
		TenantID: "acme",
		Email:    "ana@acme.com",
		Name:     "Ana Silva",
		Roles:    []string{"admin", "billing"},
		Scopes:   []string{"invoices:read", "invoices:write"},
		Metadata: map[string]string{"plan": "enterprise"},
	}

	// Anexa uma cópia defensiva do ator ao contexto.
	ctx := identity.WithActor(context.Background(), actor)

	// Recupera uma cópia defensiva do ator a partir do contexto.
	current, ok := identity.FromContext(ctx)
	if ok && current.IsAuthenticated() {
		fmt.Printf("Ator: %s (%s) | Admin: %v | Scope invoices:write: %v\n",
			current.ID,
			current.Type,
			current.HasRole("admin"),
			current.HasScope("invoices:write"),
		)
	}
}
```

---

## Exemplo Completo: Middleware HTTP + Teste Offline

```go
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/promovaweb/go-sdk/core/identity"
)

// AuthMiddleware injeta um ator autenticado no contexto da requisição.
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get("X-User-ID")
		if userID == "" {
			// Sem credencial: propaga explicitamente um ator anônimo ou bloqueia (fail-closed).
			ctx := identity.WithActor(r.Context(), identity.Anonymous())
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		actor := identity.Actor{
			ID:       userID,
			Type:     identity.TypeUser,
			TenantID: r.Header.Get("X-Tenant-ID"),
			Roles:    []string{"editor"},
			Scopes:   []string{"docs:write"},
		}
		ctx := identity.WithActor(r.Context(), actor)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ProtectedHandler(w http.ResponseWriter, r *http.Request) {
	actor, ok := identity.FromContext(r.Context())
	if !ok || !actor.IsAuthenticated() {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if !actor.HasAnyRole("admin", "editor") {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(actor)
}

func TestProtectedHandler(t *testing.T) {
	handler := AuthMiddleware(http.HandlerFunc(ProtectedHandler))

	// 1) Chamador sem autenticação -> 401 Unauthorized (fail-closed)
	reqAnon := httptest.NewRequest(http.MethodGet, "/docs", nil)
	recAnon := httptest.NewRecorder()
	handler.ServeHTTP(recAnon, reqAnon)
	if recAnon.Code != http.StatusUnauthorized {
		t.Fatalf("esperava 401, obteve %d", recAnon.Code)
	}

	// 2) Chamador autenticado com role "editor" -> 200 OK
	reqAuth := httptest.NewRequest(http.MethodGet, "/docs", nil)
	reqAuth.Header.Set("X-User-ID", "usr_42")
	reqAuth.Header.Set("X-Tenant-ID", "acme")
	recAuth := httptest.NewRecorder()
	handler.ServeHTTP(recAuth, reqAuth)
	if recAuth.Code != http.StatusOK {
		t.Fatalf("esperava 200, obteve %d", recAuth.Code)
	}
}
```

---

## Referência da API

### Tipos Exportados

#### `ActorType`

```go
type ActorType string
```

Identifica a categoria do ator que interage com o sistema.

| Constante | Tipo | Valor | Descrição |
| --- | --- | --- | --- |
| `TypeUser` | `ActorType` | `"user"` | Usuário final autenticado. |
| `TypeService` | `ActorType` | `"service"` | Serviço de backend ou cliente machine-to-machine (M2M). |
| `TypeAgent` | `ActorType` | `"agent"` | Agente de IA autônomo ou assistido. |
| `TypeSystem` | `ActorType` | `"system"` | Processo interno do sistema ou job agendado em background. |
| `TypeAnonymous` | `ActorType` | `"anonymous"` | Chamador não autenticado. |

#### `Actor`

```go
type Actor struct {
	ID       string            `json:"id"`
	Type     ActorType         `json:"type"`
	TenantID string            `json:"tenant_id,omitempty"`
	Email    string            `json:"email,omitempty"`
	Name     string            `json:"name,omitempty"`
	Roles    []string          `json:"roles,omitempty"`
	Scopes   []string          `json:"scopes,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}
```

| Campo | Tipo | Tag JSON | Descrição |
| --- | --- | --- | --- |
| `ID` | `string` | `json:"id"` | Identificador único do principal. Obrigatório para que `IsAuthenticated()` retorne `true`. |
| `Type` | `ActorType` | `json:"type"` | Categoria do ator (`TypeUser`, `TypeService`, `TypeAgent`, `TypeSystem` ou `TypeAnonymous`). |
| `TenantID` | `string` | `json:"tenant_id,omitempty"` | Identificador opcional do tenant associado ao ator. |
| `Email` | `string` | `json:"email,omitempty"` | E-mail do ator, quando aplicável. |
| `Name` | `string` | `json:"name,omitempty"` | Nome de exibição do ator. |
| `Roles` | `[]string` | `json:"roles,omitempty"` | Lista de papéis (roles) atribuídos ao ator. |
| `Scopes` | `[]string` | `json:"scopes,omitempty"` | Lista de escopos de permissão atribuídos ao ator. |
| `Metadata` | `map[string]string` | `json:"metadata,omitempty"` | Metadados arbitrários em formato chave-valor. |

---

### Funções e Métodos Exportados

#### Criação e Contexto

- **`Anonymous() Actor`**
  - **Parâmetros:** nenhum.
  - **Retorno:** `Actor`.
  - **Descrição:** Retorna um ator anônimo não autenticado (`Actor{Type: TypeAnonymous}`).
- **`WithActor(ctx context.Context, actor Actor) context.Context`**
  - **Parâmetros:** `ctx context.Context`, `actor Actor`.
  - **Retorno:** `context.Context`.
  - **Descrição:** Retorna um contexto derivado contendo uma cópia defensiva (`actor.Clone()`) do ator. Se `ctx == nil`, utiliza `context.Background()`.
- **`FromContext(ctx context.Context) (Actor, bool)`**
  - **Parâmetros:** `ctx context.Context`.
  - **Retorno:** `(Actor, bool)`.
  - **Descrição:** Recupera uma cópia defensiva do ator armazenado em `ctx`. Se `ctx == nil` ou não houver ator no contexto, retorna `(Anonymous(), false)`.
- **`MustFromContext(ctx context.Context) Actor`**
  - **Parâmetros:** `ctx context.Context`.
  - **Retorno:** `Actor`.
  - **Descrição:** Recupera o ator armazenado em `ctx` ou dispara `panic("identity: actor not found in context")` se ausente.

#### Métodos de `Actor`

- **`(a Actor) IsAuthenticated() bool`**
  - **Parâmetros:** nenhum.
  - **Retorno:** `bool`.
  - **Descrição:** Retorna `true` somente quando `a.ID != ""`, `a.Type != ""` e `a.Type != TypeAnonymous`.
- **`(a Actor) HasRole(role string) bool`**
  - **Parâmetros:** `role string`.
  - **Retorno:** `bool`.
  - **Descrição:** Retorna `true` se `role` for não vazio e estiver presente em `a.Roles`.
- **`(a Actor) HasAnyRole(roles ...string) bool`**
  - **Parâmetros:** `roles ...string`.
  - **Retorno:** `bool`.
  - **Descrição:** Retorna `true` se o ator possuir ao menos uma das roles informadas (ignora strings vazias).
- **`(a Actor) HasScope(scope string) bool`**
  - **Parâmetros:** `scope string`.
  - **Retorno:** `bool`.
  - **Descrição:** Retorna `true` se `scope` for não vazio e estiver presente em `a.Scopes`.
- **`(a Actor) Clone() Actor`**
  - **Parâmetros:** nenhum.
  - **Retorno:** `Actor`.
  - **Descrição:** Retorna uma cópia profunda do `Actor`, clonando defensivamente `Roles`, `Scopes` (`slices.Clone`) e `Metadata` (`maps.Clone`).

---

## Erros, Panics e Comportamento de Segurança (Fail-Closed)

O pacote `identity` não define variáveis de erro sentinela (`var Err...`), pois todas as operações de consulta retornam booleanos seguros ou o valor sentinela `Anonymous()`.

- **`FromContext(nil)` ou contexto sem ator**
  - **Comportamento:** Retorna `(Anonymous(), false)`.
  - **Detalhe de Segurança:** **Fail-closed:** nunca retorna um ator autenticado por acidente; `Anonymous().IsAuthenticated()` é sempre `false`.
- **`MustFromContext(ctx)` sem ator**
  - **Comportamento:** `panic("identity: actor not found in context")`.
  - **Detalhe de Segurança:** Use apenas em rotas/camadas garantidamente protegidas por middleware de autenticação.
- **`Actor{ID: "", Type: TypeUser}`, `Actor{ID: "1", Type: ""}` ou `Actor{ID: "1", Type: TypeAnonymous}`**
  - **Comportamento:** `IsAuthenticated()` retorna `false`.
  - **Detalhe de Segurança:** Exige simultaneamente `ID` preenchido, `Type` preenchido e `Type != TypeAnonymous`.
- **`HasRole("")` / `HasScope("")`**
  - **Comportamento:** Retorna `false`.
  - **Detalhe de Segurança:** Strings vazias nunca concedem permissão, mesmo que `Roles` ou `Scopes` contenham `""`.
- **Mutação externa de `Roles`, `Scopes` ou `Metadata` após `WithActor` ou `FromContext`**
  - **Comportamento:** Isolada (não afeta o contexto nem outros leitores).
  - **Detalhe de Segurança:** `WithActor` e `FromContext` sempre executam `Clone()`, evitando data races e escalonamento acidental de privilégios entre goroutines.
- **Chave interna do contexto**
  - **Comportamento:** Tipo privado `type contextKey struct{}`.
  - **Detalhe de Segurança:** Impossibilita colisão de chaves com outros pacotes no `context.Context`.

---

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.

