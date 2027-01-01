# Users (ClickUp SDK para Go)

Convida, consulta, atualiza e remove membros de um workspace corporativo no ClickUp.

### Users.Get

Consulta os dados de um membro específico dentro do workspace, exigindo plano Enterprise no ClickUp.

**Quando usar:** Use para conferir permissões, papel atribuído e recursos compartilhados de um usuário em integrações corporativas.

**Rota da API:** `GET /v2/team/{team_id}/user/{user_id}`

```go
func (s *UsersService) Get(ctx context.Context, workspaceID string, userID string, opts *UsersGetOptions) (MemberResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `userID` | `string` | Sim | Identificador numérico do usuário consultado no workspace. |
| `opts.IncludeShared` | `*bool` | Não | Quando verdadeiro, inclui também os itens compartilhados com o usuário. |

**Retorno:** `(MemberResponse, *Response, error)`. Retorna o registro completo do membro com nome, e-mail, permissões e quem enviou o convite, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Member` | `Member` | Registro completo do membro retornado. |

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
includeShared := true
res, _, err := client.Users.Get(ctx, "9010001", "42001", &clickup.UsersGetOptions{
	IncludeShared: &includeShared,
})
if err != nil {
	return err
}
fmt.Println(res.Member.User.Username, res.Member.User.Email)
```

### Users.Invite

Envia um convite por e-mail para adicionar uma nova pessoa ao workspace, definindo se terá privilégios de administrador ou papel personalizado. Exige plano Enterprise, notifica o usuário convidado diretamente e não é repetida automaticamente.

**Quando usar:** Acione em fluxos de admissão de colaboradores para provisionar acessos automaticamente assim que a pessoa entra na empresa.

**Rota da API:** `POST /v2/team/{team_id}/user`

```go
func (s *UsersService) Invite(ctx context.Context, workspaceID string, req UsersInviteRequest) (WorkspaceResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Email` | `string` | Não | Endereço de e-mail da pessoa convidada. |
| `req.Admin` | `bool` | Não | Define se o usuário convidado terá permissões de administrador. |
| `req.CustomRoleID` | `*int64` | Não | Identificador numérico opcional do papel personalizado atribuído no convite. |

**Retorno:** `(WorkspaceResponse, *Response, error)`. Retorna os dados atualizados do workspace incluindo a lista de membros após o envio do convite, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Team` | `Workspace` | Espaço de trabalho atualizado retornado sob a nomenclatura da versão 2 da API. |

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
res, _, err := client.Users.Invite(ctx, "9010001", clickup.UsersInviteRequest{
	Email: "ana@example.com",
	Admin: false,
})
if err != nil {
	return err
}
fmt.Println(res.Team.ID, len(res.Team.Members))
```

### Users.Remove

Remove permanentemente um usuário do workspace, revogando imediatamente seu acesso. Exige plano Enterprise, não pode ser desfeita sem novo convite e não é repetida automaticamente.

**Quando usar:** Indicado em rotinas de desligamento para revogar acessos corporativos de forma rápida e auditável.

**Rota da API:** `DELETE /v2/team/{team_id}/user/{user_id}`

```go
func (s *UsersService) Remove(ctx context.Context, workspaceID string, userID string) (WorkspaceResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `userID` | `string` | Sim | Identificador do usuário que será removido do workspace. |

**Retorno:** `(WorkspaceResponse, *Response, error)`. Retorna o estado atualizado do workspace após a remoção do membro e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Team` | `Workspace` | Espaço de trabalho atualizado retornado sob a nomenclatura da versão 2 da API. |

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
res, _, err := client.Users.Remove(ctx, "9010001", "42001")
if err != nil {
	return err
}
fmt.Println(res.Team.ID, len(res.Team.Members))
```

### Users.Update

Atualiza o nome de exibição, o status de administrador e o papel personalizado de um usuário no workspace. Exige plano Enterprise, altera permissões de acesso e não é repetida automaticamente.

**Quando usar:** Empregue ao promover alguém a administrador, trocar de equipe ou ajustar perfis de acesso conforme mudanças de cargo.

**Rota da API:** `PUT /v2/team/{team_id}/user/{user_id}`

```go
func (s *UsersService) Update(ctx context.Context, workspaceID string, userID string, req UsersUpdateRequest) (MemberResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `userID` | `string` | Sim | Identificador do usuário cujos dados e permissões serão alterados. |
| `req.Username` | `string` | Não | Novo nome de exibição do usuário. |
| `req.Admin` | `bool` | Não | Define se o usuário possui permissões de administrador. |
| `req.CustomRoleID` | `int64` | Não | Identificador numérico do papel personalizado atribuído ao usuário. |

**Retorno:** `(MemberResponse, *Response, error)`. Retorna o registro atualizado do membro com as novas permissões aplicadas e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Member` | `Member` | Registro completo do membro retornado. |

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
res, _, err := client.Users.Update(ctx, "9010001", "42001", clickup.UsersUpdateRequest{
	Username:     "Ana Silva",
	Admin:        true,
	CustomRoleID: 3,
})
if err != nil {
	return err
}
fmt.Println(res.Member.User.Username)
```

