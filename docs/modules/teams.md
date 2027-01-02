# Módulo `modules/teams`

O módulo `github.com/promovaweb/go-sdk/modules/teams` fornece gerenciamento de equipes multi-tenant, membros com papéis por equipe e convites com expiração, com isolamento estrito por tenant (`fail-closed`).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/teams
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/teams`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`.

---

## Visão Geral

O pacote organiza o domínio de equipes em três blocos:

1. **Tipos e papéis (`Role`, `Team`, `Member`, `Invitation`):** define os papéis `RoleOwner`, `RoleAdmin`, `RoleMember` e `RoleViewer`, além de cópias defensivas em `Team.Clone()` e `Invitation.Clone()`.
2. **Persistência isolada (`Store` e `MemoryStore`):** `Store` exige `tenantID` em todas as operações. `MemoryStore` é thread-safe (`sync.RWMutex`), isola dados por tenant e garante atomicamente a proteção do último `owner`.
3. **Serviço fail-closed (`Service`):** `NewService(store, opts...)` exige `tenant.Require(ctx)` em todos os métodos. Quando `OwnerUserID`, `InvitedBy` ou `userID` (na aceitação) são omitidos, o serviço tenta derivar o ID do ator autenticado via `identity.FromContext(ctx)`.

---

## Segurança e Regras de Domínio

- **Isolamento multi-tenant:** equipes, slugs, membros e convites de um tenant nunca são visíveis ou manipuláveis a partir do contexto de outro tenant.
- **Proteção do último owner:** `RemoveMember` e `UpdateMemberRole` retornam `ErrLastOwner` se a operação deixar a equipe sem nenhum membro com papel `RoleOwner`.
- **Ciclo de convites:** `AcceptInvitation` valida se o convite existe no tenant atual, se já foi aceito (`ErrInvitationAccepted`) e se expirou (`ErrInvitationExpired`). `RevokeInvitation` remove convites pendentes.

---

## Exemplo Prático

```go
svc := teams.NewService(
	teams.NewMemoryStore(),
	teams.WithInvitationTTL(24*time.Hour),
)

ctx := tenant.MustWithTenant(context.Background(), "acme")

team, err := svc.CreateTeam(ctx, teams.CreateTeamInput{
	Name:        "Produto",
	OwnerUserID: "usr_1",
})
if err != nil {
	return err
}

inv, err := svc.Invite(ctx, teams.InviteInput{
	TeamID:    team.ID,
	Email:     "maria@acme.com",
	Role:      teams.RoleMember,
	InvitedBy: "usr_1",
})
if err != nil {
	return err
}

_, err = svc.AcceptInvitation(ctx, inv.ID, "usr_2")
```
