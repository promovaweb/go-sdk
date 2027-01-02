# `modules/teams`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/teams.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/teams)

O módulo `teams` fornece gerenciamento de equipes multi-tenant, membros com papéis por equipe e convites com expiração, com isolamento estrito por tenant (`fail-closed`).

Todas as operações do `Service` exigem um tenant válido no `context.Context` via `tenant.FromContext` / `tenant.Require`, retornando `tenant.ErrMissingTenant` quando ausente. O `MemoryStore` incluído permite testes 100% offline com segurança para concorrência.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/teams
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/teams`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`.

---

## Exemplo Completo

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/teams"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := teams.NewService(
		teams.NewMemoryStore(),
		teams.WithInvitationTTL(48*time.Hour),
	)

	// Propaga tenant (obrigatório) e ator autenticado (opcional para OwnerUserID/InvitedBy).
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:       "usr_ana",
		Type:     identity.TypeUser,
		TenantID: "acme",
	})

	team, err := svc.CreateTeam(ctx, teams.CreateTeamInput{
		Name: "Engenharia",
		Slug: "engenharia",
	})
	if err != nil {
		log.Fatal(err)
	}

	inv, err := svc.Invite(ctx, teams.InviteInput{
		TeamID: team.ID,
		Email:  "bruno@acme.com",
		Role:   teams.RoleAdmin,
	})
	if err != nil {
		log.Fatal(err)
	}

	member, err := svc.AcceptInvitation(ctx, inv.ID, "usr_bruno")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Equipe %s (%s) | Novo membro: %s (%s)\n", team.Name, team.Slug, member.UserID, member.Role)
}
```

---

## Referência da API

### Papéis (`Role`)

- `RoleOwner` (`"owner"`): controle administrativo total da equipe.
- `RoleAdmin` (`"admin"`): gerencia configurações, membros e convites.
- `RoleMember` (`"member"`): membro participante padrão.
- `RoleViewer` (`"viewer"`): acesso somente leitura.
- `(r Role) Valid() bool`: verifica se o papel é suportado.
- `(r Role) String() string`: retorna a representação textual do papel.

### Estruturas de Domínio

- `Team`: `ID`, `TenantID`, `Name`, `Slug`, `Metadata map[string]string`, `CreatedAt`, `UpdatedAt`. Possui `Clone() Team`.
- `Member`: `TeamID`, `UserID`, `Role`, `JoinedAt`.
- `Invitation`: `ID`, `TenantID`, `TeamID`, `Email`, `Role`, `InvitedBy`, `ExpiresAt`, `AcceptedAt *time.Time`, `CreatedAt`. Possui `Clone()`, `IsExpired(now)` e `IsAccepted()`.
- `CreateTeamInput`: `Name`, `Slug`, `OwnerUserID`, `Metadata`.
- `InviteInput`: `TeamID`, `Email`, `Role`, `InvitedBy`, `TTL`.

### Persistência (`Store` e `MemoryStore`)

- `Store`: interface de persistência isolada por `tenantID` para equipes, membros e convites.
- `NewMemoryStore() *MemoryStore`: implementação em memória thread-safe (`sync.RWMutex`) com cópias defensivas e isolamento por `TenantID`.

### Serviço (`Service`)

- `NewService(store Store, opts ...Option) *Service`: cria o serviço (usa `MemoryStore` se `store == nil`).
- Opções: `WithClock(fn)`, `WithIDGenerator(fn)`, `WithInvitationTTL(ttl)`.
- `CreateTeam(ctx, input) (Team, error)`: cria equipe no tenant atual; se `OwnerUserID` estiver vazio, usa o ator autenticado em `identity.FromContext(ctx)`.
- `GetTeam(ctx, teamID) (Team, error)`: busca equipe por ID no tenant atual.
- `ListTeams(ctx) ([]Team, error)`: lista equipes do tenant atual.
- `AddMember(ctx, teamID, userID, role) (Member, error)`: adiciona membro com papel validado.
- `UpdateMemberRole(ctx, teamID, userID, role) (Member, error)`: altera papel do membro (retorna `ErrLastOwner` ao rebaixar o último `owner`).
- `RemoveMember(ctx, teamID, userID) error`: remove membro (retorna `ErrLastOwner` ao remover o último `owner`).
- `ListMembers(ctx, teamID) ([]Member, error)`: lista membros da equipe.
- `ListUserTeams(ctx, userID) ([]Team, error)`: lista equipes do tenant atual às quais o usuário pertence.
- `Invite(ctx, input) (Invitation, error)`: cria convite com expiração; se `InvitedBy` estiver vazio, usa `identity.FromContext(ctx)`.
- `AcceptInvitation(ctx, invitationID, userID) (Member, error)`: valida expiração e aceitação, adiciona o usuário à equipe e marca o convite como aceito.
- `RevokeInvitation(ctx, invitationID) error`: revoga (remove) um convite pendente.

### Erros Sentinela

- `tenant.ErrMissingTenant`: retornado quando o contexto não possui tenant válido.
- `ErrTeamNotFound`, `ErrTeamExists`, `ErrInvalidTeam`.
- `ErrInvalidRole`, `ErrMemberNotFound`, `ErrMemberExists`, `ErrLastOwner`.
- `ErrInvitationNotFound`, `ErrInvitationExpired`, `ErrInvitationAccepted`, `ErrInvalidInvitation`.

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

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.
