# Workspaces (ClickUp SDK para Go)

Consulta uso de assentos, planos, tarefas filtradas e recursos gerais do workspace.

### Workspaces.CustomRoles

Lista os papéis personalizados configurados no workspace, com opção de incluir os membros vinculados a cada papel. Exige plano Enterprise no ClickUp.

**Quando usar:** Consulte antes de convidar ou atualizar usuários para descobrir o identificador exato do papel corporativo desejado.

**Rota da API:** `GET /v2/team/{team_id}/customroles`

```go
func (s *WorkspacesService) CustomRoles(ctx context.Context, workspaceID string, opts *WorkspacesCustomRolesOptions) (CustomRolesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.IncludeMembers` | `*bool` | Não | Quando verdadeiro, inclui os membros atribuídos a cada papel personalizado. |

**Retorno:** `(CustomRolesResponse, *Response, error)`. Retorna a lista de papéis personalizados com identificador, nome, papel herdado e membros, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CustomRoles` | `[]CustomRole` | Relação de papéis personalizados do espaço de trabalho. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
includeMembers := true
res, _, err := client.Workspaces.CustomRoles(ctx, "9010001", &clickup.WorkspacesCustomRolesOptions{
	IncludeMembers: &includeMembers,
})
if err != nil {
	return err
}
fmt.Println(len(res.CustomRoles))
```

### Workspaces.CustomTaskTypes

Recupera os tipos personalizados de tarefa habilitados no workspace, como marcos, bugs, clientes ou ativos.

**Quando usar:** Use para descobrir o código numérico de um tipo personalizado antes de criar ou atualizar tarefas fora do tipo padrão.

**Rota da API:** `GET /v2/team/{team_id}/custom_item`

```go
func (s *WorkspacesService) CustomTaskTypes(ctx context.Context, workspaceID string) (WorkspacesCustomTaskTypesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |

**Retorno:** `(WorkspacesCustomTaskTypesResponse, *Response, error)`. Retorna a lista de tipos personalizados com identificador, nome no singular, nome no plural e descrição, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CustomItems` | `[]WorkspacesCustomTaskTypesResponseCustomItem` | Relação de tipos personalizados de tarefa disponíveis. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Workspaces.CustomTaskTypes(ctx, "9010001")
if err != nil {
	return err
}
fmt.Println(len(res.CustomItems))
```

### Workspaces.List

Lista todos os workspaces aos quais o token autenticado tem acesso.

**Quando usar:** Primeiro passo típico de qualquer integração para descobrir o identificador do workspace onde as demais operações serão executadas.

**Rota da API:** `GET /v2/team`

```go
func (s *WorkspacesService) List(ctx context.Context) (WorkspacesListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(WorkspacesListResponse, *Response, error)`. Retorna os workspaces autorizados com identificador, nome, cor e lista de membros de cada conta, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Teams` | `[]Workspace` | Relação de espaços de trabalho acessíveis ao usuário autenticado. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Workspaces.List(ctx)
if err != nil {
	return err
}
fmt.Println(len(res.Teams))
```

### Workspaces.Plan

Informa o nome e o identificador do plano contratado atualmente pelo workspace no ClickUp.

**Quando usar:** Útil para verificar automaticamente se a conta suporta recursos restritos a planos superiores, como gestão corporativa de usuários.

**Rota da API:** `GET /v2/team/{team_id}/plan`

```go
func (s *WorkspacesService) Plan(ctx context.Context, workspaceID string) (WorkspacesPlanResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |

**Retorno:** `(WorkspacesPlanResponse, *Response, error)`. Retorna o nome e o identificador do plano ativo do workspace, acompanhados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PlanName` | `string` | Nome comercial do plano contratado. |
| `PlanID` | `StringID` | Identificador do plano ativo no espaço de trabalho. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Workspaces.Plan(ctx, "9010001")
if err != nil {
	return err
}
fmt.Println(res.PlanID, res.PlanName)
```

### Workspaces.Seats

Consulta a quantidade de licenças ocupadas, disponíveis e totais para membros e convidados no workspace.

**Quando usar:** Verifique antes de convidar novos colaboradores para evitar erros por limite de assentos contratados.

**Rota da API:** `GET /v2/team/{team_id}/seats`

```go
func (s *WorkspacesService) Seats(ctx context.Context, workspaceID string) (WorkspacesSeatsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |

**Retorno:** `(WorkspacesSeatsResponse, *Response, error)`. Retorna o resumo de assentos de membros e convidados (ocupados, livres e totais) e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Members` | `WorkspacesSeatsResponseMembers` | Contagem de assentos destinados a membros. |
| `Guests` | `WorkspacesSeatsResponseGuests` | Contagem de assentos destinados a convidados. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Workspaces.Seats(ctx, "9010001")
if err != nil {
	return err
}
fmt.Println(res.Members.FilledMembersSeats, res.Members.TotalMemberSeats)
```

### Workspaces.SharedHierarchy

Lista as tarefas, listas e pastas compartilhadas diretamente com o usuário autenticado dentro do workspace.

**Quando usar:** Indicado para contas de convidados ou membros com acesso restrito que precisam descobrir rapidamente quais recursos conseguem enxergar.

**Rota da API:** `GET /v2/team/{team_id}/shared`

```go
func (s *WorkspacesService) SharedHierarchy(ctx context.Context, workspaceID string) (SharedHierarchyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |

**Retorno:** `(SharedHierarchyResponse, *Response, error)`. Retorna as coleções de tarefas, listas e pastas compartilhadas com o usuário e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Shared` | `GuestShared` | Conjunto de tarefas, listas e pastas compartilhadas com o usuário. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Workspaces.SharedHierarchy(ctx, "9010001")
if err != nil {
	return err
}
fmt.Println(len(res.Shared.Tasks), len(res.Shared.Lists), len(res.Shared.Folders))
```

