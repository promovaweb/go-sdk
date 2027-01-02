# Usar `modules/users`

O módulo `github.com/promovaweb/go-sdk/modules/users` fornece gestão multi-tenant de usuários, ciclo de vida de status, papéis e conversão para `identity.Actor`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/users
```

## Fluxo Padrão

1. Anexe o tenant ativo no contexto com `tenant.WithTenant`.
2. Instancie `users.NewService(store, opts...)` (use `users.NewMemoryStore()` para testes offline).
3. Execute operações de domínio (`Create`, `Get`, `GetByEmail`, `Update`, `Suspend`, `Activate`, `AssignRole`, `RevokeRole`, `List`).
4. Converta o usuário autenticado para `identity.Actor` com `user.ToActor()` e propague com `identity.WithActor`.

```go
svc := users.NewService(users.NewMemoryStore())
ctx, err := tenant.WithTenant(context.Background(), "acme")
if err != nil {
	return err
}

u, err := svc.Create(ctx, users.User{
	Email: "ana@acme.com",
	Name:  "Ana Silva",
	Roles: []string{"admin"},
})
if err != nil {
	return err
}

ctx = identity.WithActor(ctx, u.ToActor())
```

## Regras Práticas

- **Fail-closed**: nunca chame `Service` sem tenant no contexto; o serviço retorna `tenant.ErrMissingTenant`.
- **Unicidade por tenant**: o mesmo e-mail é permitido em tenants diferentes, mas falha com `users.ErrDuplicateEmail` no mesmo tenant.
- **Normalização**: e-mails são sempre convertidos para minúsculas sem espaços nas bordas.
- **Opções de teste**: use `users.WithClock`, `users.WithIDGenerator` e `users.WithDefaultStatus` para testes determinísticos 100% offline.
