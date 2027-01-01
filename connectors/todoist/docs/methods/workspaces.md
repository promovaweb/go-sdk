# Workspaces (Todoist SDK para Go)

Consulta workspaces de equipe, membros, projetos e configurações compartilhadas.

### Workspaces.AcceptInvitation

Aceita um convite pendente para ingressar em um espaço de trabalho usando o código recebido.

**Quando usar:** Acione esta operação quando o usuário confirmar que deseja entrar no espaço de trabalho indicado pelo link ou código de convite.

**Rota da API:** `PUT /api/v1/workspaces/invitations/{invite_code}/accept`

```go
func (s *WorkspacesService) AcceptInvitation(ctx context.Context, inviteCode string) (WorkspaceInvitation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inviteCode` | `string` | Sim | Código identificador do convite enviado ao usuário. |

**Retorno:** `(WorkspaceInvitation, *Response, error)`. Dados atualizados do convite aceito, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do convite. |
| `WorkspaceID` | `string` | Workspace para o qual o convite foi enviado. |
| `InviterID` | `string` | Usuário que disparou o convite. |
| `UserEmail` | `string` | Endereço de e-mail da pessoa convidada. |
| `Role` | `WorkspaceRole` | Papel concedido ao convidado assim que aceitar. |
| `App` | `string` | Aplicativo alvo do convite, podendo ser "todoist", "comms" ou "automations". |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
convite, _, err := client.Workspaces.AcceptInvitation(ctx, "convite-equipe-2026")
if err != nil {
	log.Fatal(err)
}
fmt.Println(convite.WorkspaceID, convite.Role)
```

### Workspaces.Create

Cria um novo espaço de trabalho para organizar projetos e membros de uma equipe.

**Quando usar:** Ideal para provisionar um ambiente colaborativo ao iniciar uma nova área, cliente ou operação em equipe.

**Rota da API:** `POST /api/v1/workspaces`

```go
func (s *WorkspacesService) Create(ctx context.Context, params WorkspaceCreate) (Workspace, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Name` | `string` | Sim | Nome obrigatório do novo workspace. |
| `params.Description` | `string` | Não | Descrição opcional apresentada aos membros do workspace. |
| `params.DomainName` | `string` | Não | Domínio corporativo opcional vinculado ao workspace. |
| `params.DomainDiscovery` | `*bool` | Não | Habilita a descoberta do workspace por domínio de e-mail quando verdadeiro. |
| `params.RestrictEmailDomains` | `*bool` | Não | Restringe a participação ao domínio informado em DomainName quando verdadeiro. |
| `params.IsGuestAllowed` | `*bool` | Não | Permite a entrada de convidados externos quando verdadeiro. |
| `params.IsLinkSharingEnabled` | `*bool` | Não | Ativa o compartilhamento por link público quando verdadeiro. |
| `params.IsTrialPending` | `*bool` | Não | Marca o workspace como tendo um teste gratuito pendente quando verdadeiro. |
| `params.CreationProperties.TeamOnboardedVariant` | `string` | Não | Variante opcional de experimento registrada no onboarding da equipe. |
| `params.Properties.AcquisitionLoopLastShow` | `string` | Não | Data e hora da última exibição do fluxo de convite e aquisição. |
| `params.Properties.AcquisitionSource` | `string` | Não | Canal de origem pelo qual o workspace foi adquirido. |
| `params.Properties.BetaEnabled` | `*bool` | Não | Quando verdadeiro, libera recursos experimentais no workspace. |
| `params.Properties.Country` | `string` | Não | Código do país associado ao workspace. |
| `params.Properties.CreatedPlatform` | `string` | Não | Plataforma onde o workspace foi criado: "web", "ios" ou "android". |
| `params.Properties.CreatedProduct` | `string` | Não | Produto de origem na criação: "todoist", "comms" ou "automations". |
| `params.Properties.CreatorRole` | `string` | Não | Categoria de função informada por quem criou o workspace. |
| `params.Properties.DefaultAccessLevel` | `string` | Não | Acesso padrão dos novos projetos do workspace: "restricted" ou "team". |
| `params.Properties.Department` | `string` | Não | Área ou departamento informado para o workspace. |
| `params.Properties.DesktopWorkspaceModal` | `string` | Não | Estado do modal de workspace exibido no aplicativo desktop. |
| `params.Properties.Hdyhau` | `string` | Não | Resposta sobre como a pessoa conheceu o Todoist. |
| `params.Properties.Industry` | `string` | Não | Setor de atuação da empresa ou equipe. |
| `params.Properties.IntendedTeamSize` | `string` | Não | Faixa de tamanho de equipe pretendida no cadastro. |
| `params.Properties.OnboardingFilterID` | `*int64` | Não | Identificador do filtro sugerido durante o onboarding. |
| `params.Properties.OrganizationSize` | `string` | Não | Faixa de porte da organização. |
| `params.Properties.Region` | `string` | Não | Região geográfica registrada para o workspace. |
| `params.Properties.TeamAcquisitionCohort` | `string` | Não | Rótulo da coorte de aquisição da equipe. |
| `params.Properties.TypeOfWork` | `string` | Não | Perfil de uso declarado: "projects", "processes" ou "both". |

**Retorno:** `(Workspace, *Response, error)`. Espaço de trabalho recém-criado com seus limites e configurações iniciais, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workspace. |
| `Name` | `string` | Nome principal exibido para o workspace. |
| `Description` | `string` | Texto descritivo exibido sobre o workspace. |
| `Plan` | `string` | Plano contratado pelo workspace, podendo ser "STARTER" ou "BUSINESS". |
| `Role` | `WorkspaceRole` | Papel ocupado pelo usuário autenticado dentro deste workspace. |
| `CreatorID` | `string` | Identificador do usuário que criou o workspace. |
| `CreatedAt` | `string` | Data e hora de criação do workspace no formato RFC 3339. |
| `InviteCode` | `string` | Código de convite ativo para ingresso no workspace, se habilitado. |
| `DomainName` | `string` | Domínio corporativo de e-mail associado ao workspace, quando configurado. |
| `DomainDiscovery` | `bool` | Mostra se pessoas com o mesmo domínio de e-mail conseguem descobrir o workspace. |
| `RestrictEmailDomains` | `bool` | Restringe novos convites apenas ao domínio configurado quando verdadeiro. |
| `IsGuestAllowed` | `bool` | Controla se usuários convidados externos podem entrar no workspace. |
| `IsLinkSharingEnabled` | `*bool` | Controla se o compartilhamento por link público está liberado. |
| `IsTrialPending` | `bool` | Sinaliza que há um período de teste aguardando ativação. |
| `IsCollapsed` | `bool` | Guarda se o workspace aparece recolhido na barra lateral do usuário. |
| `IsDeleted` | `bool` | Aponta se o workspace foi excluído. |
| `AdminSortingApplied` | `bool` | Mostra se a ordenação de projetos definida pelos administradores está em vigor. |
| `UserSortingApplied` | `bool` | Mostra se o usuário ativou uma ordenação própria para os projetos. |
| `ProjectSortPreference` | `string` | Preferência de ordenação dos projetos: "MANUAL", "A_TO_Z" ou "Z_TO_A". |
| `CurrentActiveProjects` | `*int` | Quantidade atual de projetos ativos dentro do workspace. |
| `CurrentMemberCount` | `*int` | Total atual de membros ativos no workspace. |
| `CurrentTemplateCount` | `*int` | Quantidade de modelos pertencentes ao workspace. |
| `DefaultCollaborators` | `DefaultCollaborators` | Colaboradores incluídos automaticamente em novos projetos. |
| `Limits` | `WorkspaceLimits` | Limites atuais e limites programados para o próximo ciclo do plano. |
| `LogoSmall` | `string` | URL do logotipo do workspace em tamanho pequeno. |
| `LogoMedium` | `string` | URL do logotipo do workspace em tamanho médio. |
| `LogoBig` | `string` | URL do logotipo do workspace em tamanho grande. |
| `LogoS640` | `string` | URL do logotipo do workspace em 640 pixels. |
| `MemberCountByType` | `map[string]int` | Contagem de membros separada por papel no workspace. |
| `PendingInvitations` | `[]string` | Endereços de e-mail com convites ainda pendentes. |
| `PendingInvitesByType` | `map[string]int` | Contagem de convites pendentes agrupada por papel. |
| `Properties` | `*PublicWorkspaceProperties` | Propriedades públicas do workspace, preservando chaves extras desconhecidas. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
espaco, _, err := client.Workspaces.Create(ctx, todoist.WorkspaceCreate{
	Name:        "Operações Comerciais",
	Description: "Projetos e metas da equipe de vendas",
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(espaco.ID, espaco.Name)
```

### Workspaces.Delete

Exclui permanentemente um espaço de trabalho junto com todos os seus projetos e dados.

**Quando usar:** Execute somente após confirmar o encerramento definitivo do ambiente, pois a remoção não pode ser desfeita e não sofre novas tentativas automáticas.

**Rota da API:** `DELETE /api/v1/workspaces/{workspace_id}`

```go
func (s *WorkspacesService) Delete(ctx context.Context, workspaceID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do espaço de trabalho que será apagado. |

**Retorno:** `(*Response, error)`. Metadados da resposta HTTP confirmando a exclusão e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Workspaces.Delete(ctx, "901234")
if err != nil {
	log.Fatal(err)
}
fmt.Println(resp.StatusCode)
```

### Workspaces.DeleteInvitation

Cancela um convite de espaço de trabalho que ainda aguarda resposta do destinatário.

**Quando usar:** Revogue o acesso pendente quando um convite foi enviado para o endereço errado ou a pessoa não precisará mais participar da equipe.

**Rota da API:** `POST /api/v1/workspaces/invitations/delete`

```go
func (s *WorkspacesService) DeleteInvitation(ctx context.Context, params WorkspaceInvitationDeleteRequest) (WorkspaceInvitation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.WorkspaceID` | `int64` | Sim | Identificador numérico obrigatório do workspace. |
| `params.UserEmail` | `string` | Sim | Endereço de e-mail obrigatório cujo convite será cancelado. |

**Retorno:** `(WorkspaceInvitation, *Response, error)`. Registro do convite revogado, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do convite. |
| `WorkspaceID` | `string` | Workspace para o qual o convite foi enviado. |
| `InviterID` | `string` | Usuário que disparou o convite. |
| `UserEmail` | `string` | Endereço de e-mail da pessoa convidada. |
| `Role` | `WorkspaceRole` | Papel concedido ao convidado assim que aceitar. |
| `App` | `string` | Aplicativo alvo do convite, podendo ser "todoist", "comms" ou "automations". |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
revogado, _, err := client.Workspaces.DeleteInvitation(ctx, todoist.WorkspaceInvitationDeleteRequest{
	WorkspaceID: 901234,
	UserEmail:   "ana.silva@example.com",
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(revogado.UserEmail, revogado.Role)
```

### Workspaces.Get

Consulta os detalhes completos de um espaço de trabalho específico pelo identificador.

**Quando usar:** Busque os dados atuais para inspecionar plano, permissões de domínio, logotipos e contadores de um espaço já conhecido.

**Rota da API:** `GET /api/v1/workspaces/{workspace_id}`

```go
func (s *WorkspacesService) Get(ctx context.Context, workspaceID string) (Workspace, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do espaço de trabalho consultado. |

**Retorno:** `(Workspace, *Response, error)`. Informações detalhadas do espaço de trabalho, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workspace. |
| `Name` | `string` | Nome principal exibido para o workspace. |
| `Description` | `string` | Texto descritivo exibido sobre o workspace. |
| `Plan` | `string` | Plano contratado pelo workspace, podendo ser "STARTER" ou "BUSINESS". |
| `Role` | `WorkspaceRole` | Papel ocupado pelo usuário autenticado dentro deste workspace. |
| `CreatorID` | `string` | Identificador do usuário que criou o workspace. |
| `CreatedAt` | `string` | Data e hora de criação do workspace no formato RFC 3339. |
| `InviteCode` | `string` | Código de convite ativo para ingresso no workspace, se habilitado. |
| `DomainName` | `string` | Domínio corporativo de e-mail associado ao workspace, quando configurado. |
| `DomainDiscovery` | `bool` | Mostra se pessoas com o mesmo domínio de e-mail conseguem descobrir o workspace. |
| `RestrictEmailDomains` | `bool` | Restringe novos convites apenas ao domínio configurado quando verdadeiro. |
| `IsGuestAllowed` | `bool` | Controla se usuários convidados externos podem entrar no workspace. |
| `IsLinkSharingEnabled` | `*bool` | Controla se o compartilhamento por link público está liberado. |
| `IsTrialPending` | `bool` | Sinaliza que há um período de teste aguardando ativação. |
| `IsCollapsed` | `bool` | Guarda se o workspace aparece recolhido na barra lateral do usuário. |
| `IsDeleted` | `bool` | Aponta se o workspace foi excluído. |
| `AdminSortingApplied` | `bool` | Mostra se a ordenação de projetos definida pelos administradores está em vigor. |
| `UserSortingApplied` | `bool` | Mostra se o usuário ativou uma ordenação própria para os projetos. |
| `ProjectSortPreference` | `string` | Preferência de ordenação dos projetos: "MANUAL", "A_TO_Z" ou "Z_TO_A". |
| `CurrentActiveProjects` | `*int` | Quantidade atual de projetos ativos dentro do workspace. |
| `CurrentMemberCount` | `*int` | Total atual de membros ativos no workspace. |
| `CurrentTemplateCount` | `*int` | Quantidade de modelos pertencentes ao workspace. |
| `DefaultCollaborators` | `DefaultCollaborators` | Colaboradores incluídos automaticamente em novos projetos. |
| `Limits` | `WorkspaceLimits` | Limites atuais e limites programados para o próximo ciclo do plano. |
| `LogoSmall` | `string` | URL do logotipo do workspace em tamanho pequeno. |
| `LogoMedium` | `string` | URL do logotipo do workspace em tamanho médio. |
| `LogoBig` | `string` | URL do logotipo do workspace em tamanho grande. |
| `LogoS640` | `string` | URL do logotipo do workspace em 640 pixels. |
| `MemberCountByType` | `map[string]int` | Contagem de membros separada por papel no workspace. |
| `PendingInvitations` | `[]string` | Endereços de e-mail com convites ainda pendentes. |
| `PendingInvitesByType` | `map[string]int` | Contagem de convites pendentes agrupada por papel. |
| `Properties` | `*PublicWorkspaceProperties` | Propriedades públicas do workspace, preservando chaves extras desconhecidas. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
espaco, _, err := client.Workspaces.Get(ctx, "901234")
if err != nil {
	log.Fatal(err)
}
fmt.Println(espaco.Name, espaco.Plan)
```

### Workspaces.InviteUsers

Envia convites por e-mail para novas pessoas ingressarem em um espaço de trabalho.

**Quando usar:** Dispare convites em lote ao integrar novos colaboradores ou convidados com um papel definido; a chamada gera envios externos de e-mail.

**Rota da API:** `POST /api/v1/workspaces/{workspace_id}/users/invite`

```go
func (s *WorkspacesService) InviteUsers(ctx context.Context, workspaceID string, params WorkspaceInviteUsersRequest) (WorkspaceInviteUsersResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do espaço de trabalho de destino dos convites. |
| `params.EmailList` | `[]string` | Sim | Lista obrigatória de endereços de e-mail que receberão convite. |
| `params.Role` | `WorkspaceRole` | Não | Papel atribuído aos convidados: "ADMIN", "MEMBER" ou "GUEST". |
| `params.App` | `string` | Não | Aplicativo de destino opcional: "todoist", "comms" ou "automations". |

**Retorno:** `(WorkspaceInviteUsersResponse, *Response, error)`. Lista dos endereços de e-mail que receberam o convite, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `InvitedEmails` | `[]string` | Endereços de e-mail para os quais os convites foram efetivamente enviados. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resultado, _, err := client.Workspaces.InviteUsers(ctx, "901234", todoist.WorkspaceInviteUsersRequest{
	EmailList: []string{"bruno.costa@example.com", "carla.dias@example.com"},
	Role:      todoist.WorkspaceRoleMember,
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(resultado.InvitedEmails)
```

### Workspaces.Join

Vincula a conta autenticada a um espaço de trabalho por código de convite ou identificador.

**Quando usar:** Empregue no fluxo de autoatendimento quando o usuário ingressa por descoberta de domínio corporativo ou informa um código aberto.

**Rota da API:** `POST /api/v1/workspaces/join`

```go
func (s *WorkspacesService) Join(ctx context.Context, params WorkspaceJoinRequest) (WorkspaceUser, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.InviteCode` | `string` | Não | Código de convite usado quando a entrada ocorre por link ou código. |
| `params.WorkspaceID` | `*int64` | Não | Identificador numérico do workspace quando a entrada ocorre diretamente pelo ID. |

**Retorno:** `(WorkspaceUser, *Response, error)`. Configurações de participação do usuário no espaço, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `UserID` | `string` | Identificador do usuário no Todoist. |
| `WorkspaceID` | `string` | Identificador do workspace correspondente. |
| `Role` | `WorkspaceRole` | Papel exercido pelo usuário neste workspace. |
| `CustomSortingApplied` | `bool` | Mostra se o usuário ativou ordenação personalizada de projetos. |
| `ProjectSortPreference` | `string` | Preferência de ordenação dos projetos: "MANUAL", "A_TO_Z" ou "Z_TO_A". |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
participacao, _, err := client.Workspaces.Join(ctx, todoist.WorkspaceJoinRequest{
	InviteCode: "codigo-entrada-equipe",
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(participacao.WorkspaceID, participacao.Role)
```

### Workspaces.List

Lista todos os espaços de trabalho dos quais o usuário autenticado participa.

**Quando usar:** Carregue a relação inicial de espaços ao montar menus de seleção ou sincronizar o catálogo de equipes da conta.

**Rota da API:** `GET /api/v1/workspaces`

```go
func (s *WorkspacesService) List(ctx context.Context) ([]Workspace, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `([]Workspace, *Response, error)`. Coleção de espaços de trabalho acessíveis, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workspace. |
| `Name` | `string` | Nome principal exibido para o workspace. |
| `Description` | `string` | Texto descritivo exibido sobre o workspace. |
| `Plan` | `string` | Plano contratado pelo workspace, podendo ser "STARTER" ou "BUSINESS". |
| `Role` | `WorkspaceRole` | Papel ocupado pelo usuário autenticado dentro deste workspace. |
| `CreatorID` | `string` | Identificador do usuário que criou o workspace. |
| `CreatedAt` | `string` | Data e hora de criação do workspace no formato RFC 3339. |
| `InviteCode` | `string` | Código de convite ativo para ingresso no workspace, se habilitado. |
| `DomainName` | `string` | Domínio corporativo de e-mail associado ao workspace, quando configurado. |
| `DomainDiscovery` | `bool` | Mostra se pessoas com o mesmo domínio de e-mail conseguem descobrir o workspace. |
| `RestrictEmailDomains` | `bool` | Restringe novos convites apenas ao domínio configurado quando verdadeiro. |
| `IsGuestAllowed` | `bool` | Controla se usuários convidados externos podem entrar no workspace. |
| `IsLinkSharingEnabled` | `*bool` | Controla se o compartilhamento por link público está liberado. |
| `IsTrialPending` | `bool` | Sinaliza que há um período de teste aguardando ativação. |
| `IsCollapsed` | `bool` | Guarda se o workspace aparece recolhido na barra lateral do usuário. |
| `IsDeleted` | `bool` | Aponta se o workspace foi excluído. |
| `AdminSortingApplied` | `bool` | Mostra se a ordenação de projetos definida pelos administradores está em vigor. |
| `UserSortingApplied` | `bool` | Mostra se o usuário ativou uma ordenação própria para os projetos. |
| `ProjectSortPreference` | `string` | Preferência de ordenação dos projetos: "MANUAL", "A_TO_Z" ou "Z_TO_A". |
| `CurrentActiveProjects` | `*int` | Quantidade atual de projetos ativos dentro do workspace. |
| `CurrentMemberCount` | `*int` | Total atual de membros ativos no workspace. |
| `CurrentTemplateCount` | `*int` | Quantidade de modelos pertencentes ao workspace. |
| `DefaultCollaborators` | `DefaultCollaborators` | Colaboradores incluídos automaticamente em novos projetos. |
| `Limits` | `WorkspaceLimits` | Limites atuais e limites programados para o próximo ciclo do plano. |
| `LogoSmall` | `string` | URL do logotipo do workspace em tamanho pequeno. |
| `LogoMedium` | `string` | URL do logotipo do workspace em tamanho médio. |
| `LogoBig` | `string` | URL do logotipo do workspace em tamanho grande. |
| `LogoS640` | `string` | URL do logotipo do workspace em 640 pixels. |
| `MemberCountByType` | `map[string]int` | Contagem de membros separada por papel no workspace. |
| `PendingInvitations` | `[]string` | Endereços de e-mail com convites ainda pendentes. |
| `PendingInvitesByType` | `map[string]int` | Contagem de convites pendentes agrupada por papel. |
| `Properties` | `*PublicWorkspaceProperties` | Propriedades públicas do workspace, preservando chaves extras desconhecidas. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
espacos, _, err := client.Workspaces.List(ctx)
if err != nil {
	log.Fatal(err)
}
for _, espaco := range espacos {
	fmt.Println(espaco.ID, espaco.Name)
}
```

### Workspaces.ListActiveProjects

Recupera uma página de projetos ativos pertencentes a um espaço de trabalho.

**Quando usar:** Percorra os projetos em andamento de uma equipe quando precisar exibir painéis paginados ou auditar visibilidade e pastas.

**Rota da API:** `GET /api/v1/workspaces/{workspace_id}/projects/active`

```go
func (s *WorkspacesService) ListActiveProjects(ctx context.Context, workspaceID string, opts ListOptions) (WorkspaceProjectsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do espaço de trabalho cujos projetos ativos serão listados. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |

**Retorno:** `(WorkspaceProjectsResponse, *Response, error)`. Página com resumos dos projetos ativos, indicador de continuidade e cursor, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `WorkspaceProjects` | `[]WorkspaceProjectListItem` | Lista de projetos incluídos na página atual. |
| `HasMore` | `bool` | Sinaliza se há mais projetos disponíveis além desta página. |
| `NextCursor` | `string` | Cursor opaco enviado na próxima requisição para continuar a paginação. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
pagina, _, err := client.Workspaces.ListActiveProjects(ctx, "901234", todoist.ListOptions{
	Limit: 20,
})
if err != nil {
	log.Fatal(err)
}
for _, projeto := range pagina.WorkspaceProjects {
	fmt.Println(projeto.ProjectID, projeto.Name)
}
```

### Workspaces.ListAllInvitations

Retorna os objetos detalhados de todos os convites de um espaço de trabalho.

**Quando usar:** Prefira esta consulta quando precisar saber quem enviou cada convite, qual papel foi atribuído e o aplicativo de origem, além do e-mail.

**Rota da API:** `GET /api/v1/workspaces/invitations/all`

```go
func (s *WorkspacesService) ListAllInvitations(ctx context.Context, workspaceID int64) ([]WorkspaceInvitation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `int64` | Sim | Identificador numérico positivo do espaço de trabalho. |

**Retorno:** `([]WorkspaceInvitation, *Response, error)`. Lista de convites detalhados do espaço, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do convite. |
| `WorkspaceID` | `string` | Workspace para o qual o convite foi enviado. |
| `InviterID` | `string` | Usuário que disparou o convite. |
| `UserEmail` | `string` | Endereço de e-mail da pessoa convidada. |
| `Role` | `WorkspaceRole` | Papel concedido ao convidado assim que aceitar. |
| `App` | `string` | Aplicativo alvo do convite, podendo ser "todoist", "comms" ou "automations". |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
convites, _, err := client.Workspaces.ListAllInvitations(ctx, 901234)
if err != nil {
	log.Fatal(err)
}
for _, convite := range convites {
	fmt.Println(convite.UserEmail, convite.Role)
}
```

### Workspaces.ListArchivedProjects

Recupera uma página de projetos arquivados de um espaço de trabalho.

**Quando usar:** Consulte o histórico de projetos encerrados da equipe para relatórios retroativos ou para localizar um projeto antes de reativá-lo.

**Rota da API:** `GET /api/v1/workspaces/{workspace_id}/projects/archived`

```go
func (s *WorkspacesService) ListArchivedProjects(ctx context.Context, workspaceID string, opts ListOptions) (WorkspaceProjectsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do espaço de trabalho cujos projetos arquivados serão listados. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |

**Retorno:** `(WorkspaceProjectsResponse, *Response, error)`. Página com os projetos arquivados e cursor de paginação, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `WorkspaceProjects` | `[]WorkspaceProjectListItem` | Lista de projetos incluídos na página atual. |
| `HasMore` | `bool` | Sinaliza se há mais projetos disponíveis além desta página. |
| `NextCursor` | `string` | Cursor opaco enviado na próxima requisição para continuar a paginação. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
pagina, _, err := client.Workspaces.ListArchivedProjects(ctx, "901234", todoist.ListOptions{
	Limit: 20,
})
if err != nil {
	log.Fatal(err)
}
for _, projeto := range pagina.WorkspaceProjects {
	fmt.Println(projeto.ProjectID, projeto.ArchivedDate)
}
```

### Workspaces.ListInvitations

Lista apenas os endereços de e-mail com convite pendente em um espaço de trabalho.

**Quando usar:** Escolha esta consulta enxuta para conferir rapidamente se um endereço já foi convidado sem carregar metadados extras.

**Rota da API:** `GET /api/v1/workspaces/invitations`

```go
func (s *WorkspacesService) ListInvitations(ctx context.Context, workspaceID int64) ([]string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `int64` | Sim | Identificador numérico positivo do espaço de trabalho. |

**Retorno:** `([]string, *Response, error)`. Lista de endereços de e-mail convidados, metadados da resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
emails, _, err := client.Workspaces.ListInvitations(ctx, 901234)
if err != nil {
	log.Fatal(err)
}
fmt.Println(emails)
```

### Workspaces.ListUsers

Lista uma página de membros de espaços de trabalho, com filtro opcional por espaço e ordenação.

**Quando usar:** Mapeie quem tem acesso à equipe, seus papéis e fusos horários ao montar telas administrativas ou reconciliar diretórios de usuários.

**Rota da API:** `GET /api/v1/workspaces/users`

```go
func (s *WorkspacesService) ListUsers(ctx context.Context, opts WorkspaceUsersListOptions) (WorkspaceUsersResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.WorkspaceID` | `*int64` | Não | Identificador numérico opcional para filtrar integrantes de um único workspace. |
| `opts.Sort` | `string` | Não | Ordem aplicada à lista de usuários, aceitando "id" ou "name". |

**Retorno:** `(WorkspaceUsersResponse, *Response, error)`. Página com os membros encontrados e cursor para avançar, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `WorkspaceUsers` | `[]WorkspaceMember` | Integrantes incluídos na página atual. |
| `HasMore` | `bool` | Sinaliza se existem páginas adicionais de integrantes. |
| `NextCursor` | `string` | Cursor opaco usado para buscar a próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
idEspaco := int64(901234)
pagina, _, err := client.Workspaces.ListUsers(ctx, todoist.WorkspaceUsersListOptions{
	ListOptions: todoist.ListOptions{Limit: 50},
	WorkspaceID: &idEspaco,
	Sort:        "name",
})
if err != nil {
	log.Fatal(err)
}
for _, membro := range pagina.WorkspaceUsers {
	fmt.Println(membro.FullName, membro.Role)
}
```

### Workspaces.PlanDetails

Obtém detalhes da assinatura, limites de projetos ativos e tabela de preços de um espaço de trabalho.

**Quando usar:** Verifique o estado do plano, períodos de avaliação e disponibilidade do portal de cobrança antes de exibir alertas de cota ou opções de upgrade.

**Rota da API:** `GET /api/v1/workspaces/plan_details`

```go
func (s *WorkspacesService) PlanDetails(ctx context.Context, workspaceID int64) (WorkspacePlanDetails, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `int64` | Sim | Identificador numérico positivo do espaço de trabalho. |

**Retorno:** `(WorkspacePlanDetails, *Response, error)`. Resumo completo da assinatura e dos preços do espaço, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `WorkspaceID` | `int64` | Identificador numérico do workspace consultado. |
| `CurrentPlan` | `string` | Nome do plano em uso, podendo ser "Business" ou "Starter". |
| `CurrentPlanStatus` | `string` | Estado da assinatura: "Active", "Downgraded", "Cancelled" ou "NeverSubscribed". |
| `CurrentActiveProjects` | `int` | Número de projetos ativos no momento. |
| `MaximumActiveProjects` | `int` | Limite máximo de projetos ativos permitido pelo plano atual. |
| `CurrentMemberCount` | `int` | Quantidade atual de membros ocupando assentos no workspace. |
| `CancelAtPeriodEnd` | `bool` | Mostra se a assinatura será encerrada ao final do ciclo pago atual. |
| `DowngradeAt` | `string` | Data agendada para o rebaixamento de plano, quando existir. |
| `HasBillingPortal` | `bool` | Informa se o workspace dispõe de acesso ao portal de faturamento. |
| `HasBillingPortalSwitchToAnnual` | `bool` | Informa se o portal permite migrar a cobrança para o ciclo anual. |
| `HasTrialed` | `bool` | Registra se o workspace já utilizou um período gratuito de testes antes. |
| `IsTrialing` | `bool` | Mostra se o workspace está em avaliação gratuita neste momento. |
| `TrialEndsAt` | `string` | Data e hora de término da avaliação gratuita, quando em andamento. |
| `TrialGrant` | `*TrialGrant` | Detalhes de concessão ou bônus de dias de teste, quando aplicável. |
| `PlanPrice` | `*PlanPrice` | Preço ativo do plano atual, quando conhecido pela API. |
| `PriceList` | `[]FormattedPriceListing` | Tabela de preços formatados disponíveis para o país do workspace. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
plano, _, err := client.Workspaces.PlanDetails(ctx, 901234)
if err != nil {
	log.Fatal(err)
}
fmt.Println(plano.CurrentPlan, plano.CurrentPlanStatus, plano.CurrentActiveProjects)
```

### Workspaces.RejectInvitation

Recusa um convite de espaço de trabalho a partir do código recebido.

**Quando usar:** Registre a recusa explícita quando o usuário optar por não ingressar no espaço para o qual foi convidado.

**Rota da API:** `PUT /api/v1/workspaces/invitations/{invite_code}/reject`

```go
func (s *WorkspacesService) RejectInvitation(ctx context.Context, inviteCode string) (WorkspaceInvitation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inviteCode` | `string` | Sim | Código do convite que será recusado. |

**Retorno:** `(WorkspaceInvitation, *Response, error)`. Dados do convite recusado, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do convite. |
| `WorkspaceID` | `string` | Workspace para o qual o convite foi enviado. |
| `InviterID` | `string` | Usuário que disparou o convite. |
| `UserEmail` | `string` | Endereço de e-mail da pessoa convidada. |
| `Role` | `WorkspaceRole` | Papel concedido ao convidado assim que aceitar. |
| `App` | `string` | Aplicativo alvo do convite, podendo ser "todoist", "comms" ou "automations". |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
convite, _, err := client.Workspaces.RejectInvitation(ctx, "convite-equipe-2026")
if err != nil {
	log.Fatal(err)
}
fmt.Println(convite.WorkspaceID, convite.UserEmail)
```

### Workspaces.RemoveUser

Remove um membro de um espaço de trabalho, revogando seu acesso aos projetos da equipe.

**Quando usar:** Desligue a participação de um integrante ou convidado quando essa pessoa deixar a equipe ou não precisar mais acessar o ambiente.

**Rota da API:** `DELETE /api/v1/workspaces/{workspace_id}/users/{user_id}`

```go
func (s *WorkspacesService) RemoveUser(ctx context.Context, workspaceID, userID string) (StatusOKResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do espaço de trabalho de onde o membro sairá. |
| `userID` | `string` | Sim | Identificador do usuário que será removido do espaço. |

**Retorno:** `(StatusOKResponse, *Response, error)`. Confirmação de sucesso da remoção, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Texto de confirmação devolvido pela API, normalmente ok. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
status, _, err := client.Workspaces.RemoveUser(ctx, "901234", "456789")
if err != nil {
	log.Fatal(err)
}
fmt.Println(status.Status)
```

### Workspaces.Update

Atualiza nome, descrição, políticas de domínio e outras preferências de um espaço de trabalho.

**Quando usar:** Ajuste apenas os atributos necessários de um espaço existente, permitindo inclusive limpar campos opcionais sem sobrescrever o restante.

**Rota da API:** `POST /api/v1/workspaces/{workspace_id}`

```go
func (s *WorkspacesService) Update(ctx context.Context, workspaceID string, params WorkspaceUpdate) (Workspace, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do espaço de trabalho que será alterado. |
| `params.Name` | `Optional[string]` | Não | Novo nome de exibição do workspace. |
| `params.Description` | `Optional[string]` | Não | Atualiza ou limpa o texto descritivo do workspace. |
| `params.DomainName` | `Optional[string]` | Não | Altera ou remove o domínio corporativo associado. |
| `params.DomainDiscovery` | `Optional[bool]` | Não | Ativa ou desativa a descoberta automática por domínio de e-mail. |
| `params.InviteCode` | `Optional[string]` | Não | Atualiza ou remove o código de convite do workspace. |
| `params.IsCollapsed` | `Optional[bool]` | Não | Altera se o workspace aparece recolhido na barra lateral. |
| `params.IsGuestAllowed` | `Optional[bool]` | Não | Permite ou proíbe a entrada de convidados externos. |
| `params.IsLinkSharingEnabled` | `Optional[bool]` | Não | Ativa ou desativa o compartilhamento público por link. |
| `params.IsTrialPending` | `Optional[bool]` | Não | Atualiza o marcador de período de teste pendente. |
| `params.RestrictEmailDomains` | `Optional[bool]` | Não | Ativa ou desativa a restrição de convites ao domínio configurado. |
| `params.Properties` | `Optional[PublicWorkspaceProperties]` | Não | Atualiza as propriedades públicas do workspace. |

**Retorno:** `(Workspace, *Response, error)`. Versão atualizada do espaço de trabalho, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workspace. |
| `Name` | `string` | Nome principal exibido para o workspace. |
| `Description` | `string` | Texto descritivo exibido sobre o workspace. |
| `Plan` | `string` | Plano contratado pelo workspace, podendo ser "STARTER" ou "BUSINESS". |
| `Role` | `WorkspaceRole` | Papel ocupado pelo usuário autenticado dentro deste workspace. |
| `CreatorID` | `string` | Identificador do usuário que criou o workspace. |
| `CreatedAt` | `string` | Data e hora de criação do workspace no formato RFC 3339. |
| `InviteCode` | `string` | Código de convite ativo para ingresso no workspace, se habilitado. |
| `DomainName` | `string` | Domínio corporativo de e-mail associado ao workspace, quando configurado. |
| `DomainDiscovery` | `bool` | Mostra se pessoas com o mesmo domínio de e-mail conseguem descobrir o workspace. |
| `RestrictEmailDomains` | `bool` | Restringe novos convites apenas ao domínio configurado quando verdadeiro. |
| `IsGuestAllowed` | `bool` | Controla se usuários convidados externos podem entrar no workspace. |
| `IsLinkSharingEnabled` | `*bool` | Controla se o compartilhamento por link público está liberado. |
| `IsTrialPending` | `bool` | Sinaliza que há um período de teste aguardando ativação. |
| `IsCollapsed` | `bool` | Guarda se o workspace aparece recolhido na barra lateral do usuário. |
| `IsDeleted` | `bool` | Aponta se o workspace foi excluído. |
| `AdminSortingApplied` | `bool` | Mostra se a ordenação de projetos definida pelos administradores está em vigor. |
| `UserSortingApplied` | `bool` | Mostra se o usuário ativou uma ordenação própria para os projetos. |
| `ProjectSortPreference` | `string` | Preferência de ordenação dos projetos: "MANUAL", "A_TO_Z" ou "Z_TO_A". |
| `CurrentActiveProjects` | `*int` | Quantidade atual de projetos ativos dentro do workspace. |
| `CurrentMemberCount` | `*int` | Total atual de membros ativos no workspace. |
| `CurrentTemplateCount` | `*int` | Quantidade de modelos pertencentes ao workspace. |
| `DefaultCollaborators` | `DefaultCollaborators` | Colaboradores incluídos automaticamente em novos projetos. |
| `Limits` | `WorkspaceLimits` | Limites atuais e limites programados para o próximo ciclo do plano. |
| `LogoSmall` | `string` | URL do logotipo do workspace em tamanho pequeno. |
| `LogoMedium` | `string` | URL do logotipo do workspace em tamanho médio. |
| `LogoBig` | `string` | URL do logotipo do workspace em tamanho grande. |
| `LogoS640` | `string` | URL do logotipo do workspace em 640 pixels. |
| `MemberCountByType` | `map[string]int` | Contagem de membros separada por papel no workspace. |
| `PendingInvitations` | `[]string` | Endereços de e-mail com convites ainda pendentes. |
| `PendingInvitesByType` | `map[string]int` | Contagem de convites pendentes agrupada por papel. |
| `Properties` | `*PublicWorkspaceProperties` | Propriedades públicas do workspace, preservando chaves extras desconhecidas. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
atualizado, _, err := client.Workspaces.Update(ctx, "901234", todoist.WorkspaceUpdate{
	Name:           todoist.Some("Operações e Suporte"),
	IsGuestAllowed: todoist.Some(false),
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(atualizado.Name, atualizado.IsGuestAllowed)
```

### Workspaces.UpdateLogo

Envia uma nova imagem de logotipo para o espaço de trabalho ou remove a imagem atual.

**Quando usar:** Atualize a identidade visual da equipe enviando um arquivo de imagem ou solicite a exclusão do logotipo configurado.

**Rota da API:** `POST /api/v1/workspaces/logo`

```go
func (s *WorkspacesService) UpdateLogo(ctx context.Context, params WorkspaceLogoParams) (*Workspace, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.WorkspaceID` | `int64` | Sim | Identificador numérico obrigatório do workspace alvo. |
| `params.File.FileName` | `string` | Sim | Nome do arquivo enviado ao Todoist, não podendo ser vazio nem conter caracteres de controle. |
| `params.File.ContentType` | `string` | Não | Tipo MIME opcional do arquivo, como image/png ou text/csv, assumindo application/octet-stream quando vazio. |
| `params.File.Reader` | `io.Reader` | Não | Fonte obrigatória de leitura que fornece os bytes do arquivo em fluxo contínuo. |
| `params.Delete` | `*bool` | Não | Remove o logotipo existente quando definido como verdadeiro. |

**Retorno:** `(*Workspace, *Response, error)`. Ponteiro para o espaço de trabalho atualizado (pode vir nulo quando o logotipo é removido), metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workspace. |
| `Name` | `string` | Nome principal exibido para o workspace. |
| `Description` | `string` | Texto descritivo exibido sobre o workspace. |
| `Plan` | `string` | Plano contratado pelo workspace, podendo ser "STARTER" ou "BUSINESS". |
| `Role` | `WorkspaceRole` | Papel ocupado pelo usuário autenticado dentro deste workspace. |
| `CreatorID` | `string` | Identificador do usuário que criou o workspace. |
| `CreatedAt` | `string` | Data e hora de criação do workspace no formato RFC 3339. |
| `InviteCode` | `string` | Código de convite ativo para ingresso no workspace, se habilitado. |
| `DomainName` | `string` | Domínio corporativo de e-mail associado ao workspace, quando configurado. |
| `DomainDiscovery` | `bool` | Mostra se pessoas com o mesmo domínio de e-mail conseguem descobrir o workspace. |
| `RestrictEmailDomains` | `bool` | Restringe novos convites apenas ao domínio configurado quando verdadeiro. |
| `IsGuestAllowed` | `bool` | Controla se usuários convidados externos podem entrar no workspace. |
| `IsLinkSharingEnabled` | `*bool` | Controla se o compartilhamento por link público está liberado. |
| `IsTrialPending` | `bool` | Sinaliza que há um período de teste aguardando ativação. |
| `IsCollapsed` | `bool` | Guarda se o workspace aparece recolhido na barra lateral do usuário. |
| `IsDeleted` | `bool` | Aponta se o workspace foi excluído. |
| `AdminSortingApplied` | `bool` | Mostra se a ordenação de projetos definida pelos administradores está em vigor. |
| `UserSortingApplied` | `bool` | Mostra se o usuário ativou uma ordenação própria para os projetos. |
| `ProjectSortPreference` | `string` | Preferência de ordenação dos projetos: "MANUAL", "A_TO_Z" ou "Z_TO_A". |
| `CurrentActiveProjects` | `*int` | Quantidade atual de projetos ativos dentro do workspace. |
| `CurrentMemberCount` | `*int` | Total atual de membros ativos no workspace. |
| `CurrentTemplateCount` | `*int` | Quantidade de modelos pertencentes ao workspace. |
| `DefaultCollaborators` | `DefaultCollaborators` | Colaboradores incluídos automaticamente em novos projetos. |
| `Limits` | `WorkspaceLimits` | Limites atuais e limites programados para o próximo ciclo do plano. |
| `LogoSmall` | `string` | URL do logotipo do workspace em tamanho pequeno. |
| `LogoMedium` | `string` | URL do logotipo do workspace em tamanho médio. |
| `LogoBig` | `string` | URL do logotipo do workspace em tamanho grande. |
| `LogoS640` | `string` | URL do logotipo do workspace em 640 pixels. |
| `MemberCountByType` | `map[string]int` | Contagem de membros separada por papel no workspace. |
| `PendingInvitations` | `[]string` | Endereços de e-mail com convites ainda pendentes. |
| `PendingInvitesByType` | `map[string]int` | Contagem de convites pendentes agrupada por papel. |
| `Properties` | `*PublicWorkspaceProperties` | Propriedades públicas do workspace, preservando chaves extras desconhecidas. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
espaco, _, err := client.Workspaces.UpdateLogo(ctx, todoist.WorkspaceLogoParams{
	WorkspaceID: 901234,
	File: todoist.FileUpload{
		FileName:    "logo-equipe.png",
		ContentType: "image/png",
		Reader:      bytes.NewReader([]byte("imagem-ficticia")),
	},
})
if err != nil {
	log.Fatal(err)
}
if espaco != nil {
	fmt.Println(espaco.LogoMedium)
}
```

### Workspaces.UpdateUser

Altera o papel de permissão de um membro dentro de um espaço de trabalho.

**Quando usar:** Promova um integrante a administrador ou rebaixe o nível de acesso conforme mudam as responsabilidades na equipe.

**Rota da API:** `POST /api/v1/workspaces/{workspace_id}/users/{user_id}`

```go
func (s *WorkspacesService) UpdateUser(ctx context.Context, workspaceID, userID string, params WorkspaceUserUpdateRequest) (WorkspaceUser, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do espaço de trabalho onde o membro atua. |
| `userID` | `string` | Sim | Identificador do membro cujo papel será alterado. |
| `params.Role` | `WorkspaceRole` | Sim | Novo papel obrigatório que será atribuído ao usuário no workspace. |

**Retorno:** `(WorkspaceUser, *Response, error)`. Registro atualizado da participação do membro no espaço, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `UserID` | `string` | Identificador do usuário no Todoist. |
| `WorkspaceID` | `string` | Identificador do workspace correspondente. |
| `Role` | `WorkspaceRole` | Papel exercido pelo usuário neste workspace. |
| `CustomSortingApplied` | `bool` | Mostra se o usuário ativou ordenação personalizada de projetos. |
| `ProjectSortPreference` | `string` | Preferência de ordenação dos projetos: "MANUAL", "A_TO_Z" ou "Z_TO_A". |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
membro, _, err := client.Workspaces.UpdateUser(ctx, "901234", "456789", todoist.WorkspaceUserUpdateRequest{
	Role: todoist.WorkspaceRoleAdmin,
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(membro.UserID, membro.Role)
```

