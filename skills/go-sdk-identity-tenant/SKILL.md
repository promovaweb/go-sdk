---
name: go-sdk-identity-tenant
description: Guia de uso de github.com/promovaweb/go-sdk/identity e github.com/promovaweb/go-sdk/tenant para modelo imutável de ator, propagação via context.Context, validação multi-tenant fail-closed e middleware net/http em projetos Go, Termfy Go e Laravel Go.
---

# Usar `identity` e `tenant`

Os módulos `github.com/promovaweb/go-sdk/identity` e
`github.com/promovaweb/go-sdk/tenant` fornecem propagação segura de ator e
isolamento multi-tenant usando apenas a biblioteca padrão do Go (stdlib pura).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/identity
go get github.com/promovaweb/go-sdk/tenant
```

## Modelo de ator (`identity`)

`identity.Actor` representa quem executa a operação (`TypeUser`, `TypeService`,
`TypeAgent`, `TypeSystem` ou `TypeAnonymous`). As funções `WithActor` e
`FromContext` clonam slices e mapas defensivamente para manter o valor imutável
entre goroutines.

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/identity"
)

func run(ctx context.Context) {
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:       "usr_123",
		Type:     identity.TypeUser,
		TenantID: "acme-prod",
		Email:    "ana@acme.com",
		Roles:    []string{"admin"},
		Scopes:   []string{"billing:read"},
	})

	actor, ok := identity.FromContext(ctx)
	if !ok || !actor.IsAuthenticated() {
		return
	}
	fmt.Println(actor.ID, actor.HasRole("admin"), actor.HasScope("billing:read"))
}
```

Regras práticas:
- Quando não há ator no contexto, `FromContext` devolve `identity.Anonymous()` e `false`.
- Use `MustFromContext` apenas depois de middleware ou camada que garanta a presença do ator.
- Nunca altere slices retornados esperando mutar o contexto; crie um novo contexto com `WithActor`.

## Isolamento multi-tenant *fail-closed* (`tenant`)

O pacote `tenant` é *fail-closed*: qualquer identificador vazio, maior que 128
caracteres, com caracteres fora de `[a-zA-Z0-9._-]` ou com sequências de path
traversal (`..`) retorna erro (`ErrMissingTenant` ou `ErrInvalidTenant`) e nunca
injeta valor parcial no contexto.

```go
ctx, err := tenant.WithTenant(context.Background(), "acme-prod")
if err != nil {
	return err
}

tenantID, err := tenant.Require(ctx)
if err != nil {
	return err
}
```

## Middleware `net/http`

Use `tenant.Middleware` com extratores componíveis:
- `tenant.HeaderExtractor("X-Tenant-ID")` (ou `""` para usar `tenant.DefaultHeader`).
- `tenant.SubdomainExtractor("app.example.com")`.
- `tenant.ChainExtractor(...)`: tenta cada extrator na ordem quando o anterior retorna `ErrMissingTenant`, mas falha imediatamente se qualquer extrator retornar `ErrInvalidTenant`.
- `tenant.WithErrorHandler(...)`: personaliza a resposta HTTP de erro (padrão `400 Bad Request`).

```go
extractor := tenant.ChainExtractor(
	tenant.HeaderExtractor(tenant.DefaultHeader),
	tenant.SubdomainExtractor("app.example.com"),
)

handler := tenant.Middleware(extractor)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	tenantID, err := tenant.Require(r.Context())
	if err != nil {
		http.Error(w, "missing tenant", http.StatusBadRequest)
		return
	}
	fmt.Fprintln(w, tenantID)
}))
```

## Integração com Termfy Go e Laravel Go

- **Termfy Go**: anexe o ator local (`TypeUser` ou `TypeAgent`) e o tenant ativo no contexto raiz do comando antes de chamar serviços ou ferramentas MCP in-process.
- **Laravel Go e APIs HTTP**: monte `tenant.Middleware` antes dos handlers de negócio e dos middlewares de autenticação; depois de validar o token/sessão, anexe `identity.Actor` com `TenantID` coerente com `tenant.Require(r.Context())`.
- **Testes**: valide sempre casos de tenant ausente, tenant inválido (`../admin`), header malformado e ator anônimo de forma 100% offline.
