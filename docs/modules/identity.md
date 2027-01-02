# Módulo `identity`

O módulo `github.com/promovaweb/go-sdk/core/identity` fornece um modelo de ator (`Actor`) imutável e utilitários de propagação em `context.Context`, escritos exclusivamente com a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/identity
```

- **Import path:** `github.com/promovaweb/go-sdk/core/identity`
- **Go:** `1.27+`
- **Dependências externas:** nenhuma (usa apenas `context`, `maps` e `slices`).

---

## Visão Geral

Em serviços Go modernos, diferentes tipos de chamadores interagem com a mesma lógica de negócio: usuários finais, microsserviços, agentes de IA e jobs agendados. O pacote `identity` padroniza esse conceito em torno de `Actor` e garante:

1. **Imutabilidade defensiva:** tanto `WithActor` quanto `FromContext` chamam `Actor.Clone()`, clonando `Roles`, `Scopes` e `Metadata`. Alterações no chamador ou no consumidor nunca vazam para o contexto.
2. **Semântica fail-closed:** ausência de contexto ou ausência de ator retorna `Anonymous()` e `false`, nunca um principal autenticado.
3. **Zero acoplamento:** não depende de JWT, OAuth, gRPC ou frameworks HTTP específicos.

---

## Exemplos Práticos

### Uso Básico

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/identity"
)

func main() {
	actor := identity.Actor{
		ID:       "svc_billing",
		Type:     identity.TypeService,
		TenantID: "acme",
		Roles:    []string{"worker"},
		Scopes:   []string{"billing:charge"},
		Metadata: map[string]string{"region": "sa-east-1"},
	}

	ctx := identity.WithActor(context.Background(), actor)

	// Mutação local após WithActor não afeta o ator armazenado no contexto.
	actor.Roles[0] = "superadmin"
	actor.Metadata["region"] = "us-east-1"

	stored, ok := identity.FromContext(ctx)
	fmt.Println("ok:", ok)
	fmt.Println("is authenticated:", stored.IsAuthenticated())
	fmt.Println("has worker:", stored.HasRole("worker"))
	fmt.Println("has superadmin:", stored.HasRole("superadmin"))
	fmt.Println("region:", stored.Metadata["region"])
}
```

### Caso Real: Integração HTTP + Teste Offline

```go
package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/promovaweb/go-sdk/core/identity"
)

func RequireScope(scope string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, ok := identity.FromContext(r.Context())
		if !ok || !actor.IsAuthenticated() {
			http.Error(w, "unauthenticated", http.StatusUnauthorized)
			return
		}
		if !actor.HasScope(scope) {
			http.Error(w, "insufficient scope", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func TestRequireScope(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor := identity.MustFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(actor.ID))
	})

	mw := RequireScope("orders:write", okHandler)

	// Sem ator no contexto -> 401
	req1 := httptest.NewRequest(http.MethodPost, "/orders", nil)
	rec1 := httptest.NewRecorder()
	mw.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusUnauthorized {
		t.Fatalf("esperava 401, obteve %d", rec1.Code)
	}

	// Com ator autenticado mas sem scope -> 403
	ctxNoScope := identity.WithActor(t.Context(), identity.Actor{
		ID:     "agent_1",
		Type:   identity.TypeAgent,
		Scopes: []string{"orders:read"},
	})
	req2 := httptest.NewRequest(http.MethodPost, "/orders", nil).WithContext(ctxNoScope)
	rec2 := httptest.NewRecorder()
	mw.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusForbidden {
		t.Fatalf("esperava 403, obteve %d", rec2.Code)
	}

	// Com ator autenticado e scope correto -> 200
	ctxValid := identity.WithActor(t.Context(), identity.Actor{
		ID:     "agent_1",
		Type:   identity.TypeAgent,
		Scopes: []string{"orders:write"},
	})
	req3 := httptest.NewRequest(http.MethodPost, "/orders", nil).WithContext(ctxValid)
	rec3 := httptest.NewRecorder()
	mw.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK {
		t.Fatalf("esperava 200, obteve %d", rec3.Code)
	}
}
```

---

## Referência de Tipos Exportados

### `ActorType`

`type ActorType string`

| Constante | Valor | Descrição |
| --- | --- | --- |
| `TypeUser` | `"user"` | Usuário final. |
| `TypeService` | `"service"` | Serviço de backend / M2M. |
| `TypeAgent` | `"agent"` | Agente de IA autônomo ou assistido. |
| `TypeSystem` | `"system"` | Sistema interno ou job agendado. |
| `TypeAnonymous` | `"anonymous"` | Chamador não autenticado. |

### `Actor`

| Campo | Tipo | Tag JSON | Descrição |
| --- | --- | --- | --- |
| `ID` | `string` | `json:"id"` | Identificador único do ator. |
| `Type` | `ActorType` | `json:"type"` | Categoria do ator. |
| `TenantID` | `string` | `json:"tenant_id,omitempty"` | Tenant associado ao ator. |
| `Email` | `string` | `json:"email,omitempty"` | Endereço de e-mail. |
| `Name` | `string` | `json:"name,omitempty"` | Nome de exibição. |
| `Roles` | `[]string` | `json:"roles,omitempty"` | Papéis atribuídos. |
| `Scopes` | `[]string` | `json:"scopes,omitempty"` | Escopos de permissão. |
| `Metadata` | `map[string]string` | `json:"metadata,omitempty"` | Metadados arbitrários. |

---

## Referência de Funções e Métodos Exportados

| Assinatura | Parâmetros | Retorno | Descrição |
| --- | --- | --- | --- |
| `Anonymous() Actor` | — | `Actor` | Constrói um ator não autenticado com `Type: TypeAnonymous`. |
| `WithActor(ctx context.Context, actor Actor) context.Context` | `ctx context.Context`, `actor Actor` | `context.Context` | Anexa `actor.Clone()` ao contexto. Usa `context.Background()` se `ctx == nil`. |
| `FromContext(ctx context.Context) (Actor, bool)` | `ctx context.Context` | `(Actor, bool)` | Retorna cópia defensiva do ator ou `(Anonymous(), false)` se ausente ou `ctx == nil`. |
| `MustFromContext(ctx context.Context) Actor` | `ctx context.Context` | `Actor` | Retorna o ator ou dispara `panic("identity: actor not found in context")`. |
| `(a Actor) IsAuthenticated() bool` | — | `bool` | Verdadeiro apenas se `ID != ""`, `Type != ""` e `Type != TypeAnonymous`. |
| `(a Actor) HasRole(role string) bool` | `role string` | `bool` | Verifica se `role` (não vazio) está em `a.Roles`. |
| `(a Actor) HasAnyRole(roles ...string) bool` | `roles ...string` | `bool` | Verifica se ao menos uma role (não vazia) está em `a.Roles`. |
| `(a Actor) HasScope(scope string) bool` | `scope string` | `bool` | Verifica se `scope` (não vazio) está em `a.Scopes`. |
| `(a Actor) Clone() Actor` | — | `Actor` | Retorna cópia profunda com `slices.Clone` (`Roles`, `Scopes`) e `maps.Clone` (`Metadata`). |

---

## Erros, Panics e Segurança (Fail-Closed)

O pacote não expõe erros sentinela. Seu comportamento de segurança baseia-se em retornos seguros e imutabilidade:

| Cenário | Resultado | Garantia |
| --- | --- | --- |
| Contexto `nil` ou sem `Actor` em `FromContext` | `(Anonymous(), false)` | Fail-closed: nunca retorna identidade autenticada por padrão. |
| Contexto sem `Actor` em `MustFromContext` | `panic("identity: actor not found in context")` | Falha explícita quando uma invariante de middleware é violada. |
| `ID` vazio, `Type` vazio ou `Type == TypeAnonymous` | `IsAuthenticated() == false` | Previne bypass por structs parcialmente preenchidas. |
| `role == ""` ou `scope == ""` | `HasRole("") == false`, `HasScope("") == false` | Previne autorização acidental por string vazia. |
| Compartilhamento entre goroutines | Cópias independentes em `WithActor` e `FromContext` | Evita data races e mutação indevida de permissões. |
