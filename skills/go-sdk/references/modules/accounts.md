# Usar `modules/accounts`

O módulo `github.com/promovaweb/go-sdk/modules/accounts` fornece contas
(accounts) multi-tenant, membros com papéis por conta e convites com expiração.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/accounts
```

## Tipos principais

- `accounts.Role`: `RoleOwner`, `RoleAdmin`, `RoleMember`, `RoleViewer`.
- `accounts.Account`: `ID`, `TenantID`, `Name`, `Slug`, `Metadata`, `CreatedAt`, `UpdatedAt`.
- `accounts.Member`: `AccountID`, `UserID`, `Role`, `JoinedAt`.
- `accounts.Invitation`: `ID`, `TenantID`, `AccountID`, `Email`, `Role`, `InvitedBy`, `ExpiresAt`, `AcceptedAt`, `CreatedAt`.

## Serviço fail-closed e testes offline

Todas as chamadas de `accounts.Service` exigem `tenant.FromContext(ctx)` e retornam
`tenant.ErrMissingTenant` quando o tenant está ausente. Use `accounts.NewMemoryStore()`
em testes unitários e `accounts.WithClock(fn)` para testar expiração de convites sem
esperar tempo real.

```go
svc := accounts.NewService(accounts.NewMemoryStore())
ctx := tenant.MustWithTenant(context.Background(), "acme")

acc, err := svc.CreateAccount(ctx, accounts.CreateAccountInput{
	Name:        "Engenharia",
	OwnerUserID: "usr_1",
})
```

## Operações e regras

- Contas: `CreateAccount`, `GetAccount`, `ListAccounts`, `UpdateAccount`, `DeleteAccount`.
- Membros: `AddMember`, `UpdateMemberRole`, `RemoveMember`, `ListMembers`, `ListUserAccounts`.
- Proteção do último owner: `RemoveMember` e `UpdateMemberRole` retornam `accounts.ErrLastOwner` ao tentar remover ou rebaixar o único `RoleOwner` da conta.
- Convites: `Invite`, `AcceptInvitation` (retorna `accounts.ErrInvitationExpired` quando vencido e `accounts.ErrInvitationAccepted` se já aceito) e `RevokeInvitation`.
