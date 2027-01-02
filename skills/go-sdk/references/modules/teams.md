# Usar `modules/teams`

O módulo `github.com/promovaweb/go-sdk/modules/teams` fornece equipes
multi-tenant, membros com papéis por equipe e convites com expiração.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/teams
```

## Tipos principais

- `teams.Role`: `RoleOwner`, `RoleAdmin`, `RoleMember`, `RoleViewer`.
- `teams.Team`: `ID`, `TenantID`, `Name`, `Slug`, `Metadata`, `CreatedAt`, `UpdatedAt`.
- `teams.Member`: `TeamID`, `UserID`, `Role`, `JoinedAt`.
- `teams.Invitation`: `ID`, `TenantID`, `TeamID`, `Email`, `Role`, `InvitedBy`, `ExpiresAt`, `AcceptedAt`, `CreatedAt`.

## Serviço fail-closed e testes offline

Todas as chamadas de `teams.Service` exigem `tenant.FromContext(ctx)` e retornam
`tenant.ErrMissingTenant` quando o tenant está ausente. Use `teams.NewMemoryStore()`
em testes unitários e `teams.WithClock(fn)` para testar expiração de convites sem
esperar tempo real.

```go
svc := teams.NewService(teams.NewMemoryStore())
ctx := tenant.MustWithTenant(context.Background(), "acme")

team, err := svc.CreateTeam(ctx, teams.CreateTeamInput{
	Name:        "Engenharia",
	OwnerUserID: "usr_1",
})
```

## Operações e regras

- Equipes: `CreateTeam`, `GetTeam`, `ListTeams`.
- Membros: `AddMember`, `UpdateMemberRole`, `RemoveMember`, `ListMembers`, `ListUserTeams`.
- Proteção do último owner: `RemoveMember` e `UpdateMemberRole` retornam `teams.ErrLastOwner` ao tentar remover ou rebaixar o único `RoleOwner` da equipe.
- Convites: `Invite`, `AcceptInvitation` (retorna `teams.ErrInvitationExpired` quando vencido e `teams.ErrInvitationAccepted` se já aceito) e `RevokeInvitation`.
