# Módulo `modules/accounts`

O módulo `github.com/promovaweb/go-sdk/modules/accounts` fornece gerenciamento multi-tenant de contas (accounts), membros com papéis por conta e convites com expiração, com isolamento estrito por tenant (`fail-closed`).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/accounts
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/accounts`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`.

---

## Visão Geral

O pacote organiza o domínio de contas em três blocos:

1. **Tipos e papéis (`Role`, `Account`, `Member`, `Invitation`):** define os papéis `RoleOwner`, `RoleAdmin`, `RoleMember` e `RoleViewer`, além de cópias defensivas em `Account.Clone()` e `Invitation.Clone()`.
2. **Persistência isolada (`Store` e `MemoryStore`):** `Store` exige `tenantID` em todas as operações. `MemoryStore` é thread-safe (`sync.RWMutex`), isola dados por tenant e garante atomicamente a proteção do último `owner`.
3. **Serviço fail-closed (`Service`):** `NewService(store, opts...)` exige `tenant.Require(ctx)` em todos os métodos. Quando `OwnerUserID`, `InvitedBy` ou `userID` (na aceitação) são omitidos, o serviço tenta derivar o ID do ator autenticado via `identity.FromContext(ctx)`.

---

## Segurança e Regras de Domínio

- **Isolamento multi-tenant:** contas, slugs, membros e convites de um tenant nunca são visíveis ou manipuláveis a partir do contexto de outro tenant.
- **Proteção do último owner:** `RemoveMember` e `UpdateMemberRole` retornam `ErrLastOwner` se a operação deixar a conta sem nenhum membro com papel `RoleOwner`.
- **Ciclo de convites:** `AcceptInvitation` valida se o convite existe no tenant atual, se já foi aceito (`ErrInvitationAccepted`) e se expirou (`ErrInvitationExpired`). `RevokeInvitation` remove convites pendentes.

---

## Exemplo Prático

```go
svc := accounts.NewService(
	accounts.NewMemoryStore(),
	accounts.WithInvitationTTL(24*time.Hour),
)

ctx := tenant.MustWithTenant(context.Background(), "acme")

acc, err := svc.CreateAccount(ctx, accounts.CreateAccountInput{
	Name:        "Produto",
	OwnerUserID: "usr_1",
})
if err != nil {
	return err
}

inv, err := svc.Invite(ctx, accounts.InviteInput{
	AccountID: acc.ID,
	Email:     "maria@acme.com",
	Role:      accounts.RoleMember,
	InvitedBy: "usr_1",
})
if err != nil {
	return err
}

_, err = svc.AcceptInvitation(ctx, inv.ID, "usr_2")
```
