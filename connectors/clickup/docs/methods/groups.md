# Groups (ClickUp SDK para Go)

Cria, lista, atualiza e remove grupos de usuários no workspace.

### Groups.Create

Cria um novo grupo de usuários no espaço de trabalho com nome, apelido opcional e lista inicial de integrantes.

**Quando usar:** Use para reunir pessoas de um mesmo time ou plantão e facilitar menções e atribuições em bloco.

**Rota da API:** `POST /v2/team/{team_id}/group`

```go
func (s *GroupsService) Create(ctx context.Context, workspaceID string, req GroupsCreateRequest) (UserGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Name` | `string` | Não | Nome de exibição do grupo. |
| `req.Handle` | `*string` | Não | Apelido curto usado para mencionar o grupo em comentários e tarefas. |
| `req.Members` | `[]int64` | Não | Identificadores numéricos dos usuários que farão parte do grupo. |

**Retorno:** `(UserGroup, *Response, error)`. O grupo de usuários recém-criado com identificador, nome e integrantes, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do grupo de usuários. |
| `TeamID` | `StringID` | Identificador do espaço de trabalho ao qual o grupo pertence. |
| `UserID` | `StringID` | Identificador do usuário que criou o grupo. |
| `Name` | `string` | Nome de exibição do grupo. |
| `Handle` | `string` | Identificador curto usado para mencionar o grupo em comentários e tarefas. |
| `DateCreated` | `EpochMillis` | Instante em milissegundos em que o grupo foi criado. |
| `Initials` | `string` | Iniciais exibidas no distintivo do grupo. |
| `Members` | `[]User` | Usuários que fazem parte do grupo. |
| `Avatar` | `*UserGroupAvatar` | Configurações visuais do avatar do grupo. |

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
group, _, err := client.Groups.Create(ctx, "9010001", clickup.GroupsCreateRequest{
	Name:    "Suporte N2",
	Members: []int64{1042, 1088},
})
if err != nil {
	return err
}
fmt.Println(group.ID, group.Name)
```

### Groups.Delete

Exclui permanentemente um grupo de usuários do espaço de trabalho. A exclusão não pode ser desfeita e não é repetida automaticamente em falhas de rede.

**Quando usar:** Use quando um grupo deixar de existir na operação e precisar ser removido do espaço de trabalho.

**Rota da API:** `DELETE /v2/group/{group_id}`

```go
func (s *GroupsService) Delete(ctx context.Context, groupID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `groupID` | `string` | Sim | Identificador do grupo de usuários que será excluído. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a exclusão permanente do grupo.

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
resp, err := client.Groups.Delete(ctx, "grp_01")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Groups.List

Lista os grupos de usuários disponíveis, podendo filtrar por espaço de trabalho ou por identificadores específicos de grupos.

**Quando usar:** Use para descobrir quais grupos existem antes de atribuir tarefas ou sincronizar equipes com um diretório interno.

**Rota da API:** `GET /v2/group`

```go
func (s *GroupsService) List(ctx context.Context, opts *GroupsListOptions) (UserGroupsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.TeamID` | `*float64` | Não | Identificador do espaço de trabalho cujos grupos serão consultados. |
| `opts.GroupIDs` | `[]string` | Não | Identificadores específicos de grupos para restringir o resultado. |

**Retorno:** `(UserGroupsListResponse, *Response, error)`. A lista de grupos de usuários encontrados com seus integrantes, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Groups` | `[]UserGroup` | Relação de grupos de usuários encontrados. |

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
res, _, err := client.Groups.List(ctx, nil)
if err != nil {
	return err
}
fmt.Println(len(res.Groups))
```

### Groups.Update

Altera o nome, o apelido ou os integrantes de um grupo de usuários, permitindo adicionar e remover pessoas na mesma chamada.

**Quando usar:** Use ao renomear uma equipe ou refletir entradas e saídas de pessoas no grupo.

**Rota da API:** `PUT /v2/group/{group_id}`

```go
func (s *GroupsService) Update(ctx context.Context, groupID string, req GroupsUpdateRequest) (UserGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `groupID` | `string` | Sim | Identificador do grupo de usuários que será atualizado. |
| `req.Name` | `*string` | Não | Novo nome de exibição do grupo. |
| `req.Handle` | `*string` | Não | Novo apelido usado para mencionar o grupo. |
| `req.Members.Add` | `[]int64` | Não | Identificadores numéricos dos usuários a adicionar. |
| `req.Members.Rem` | `[]int64` | Não | Identificadores numéricos dos usuários a remover. |

**Retorno:** `(UserGroup, *Response, error)`. O grupo atualizado com o novo nome e a composição de integrantes, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do grupo de usuários. |
| `TeamID` | `StringID` | Identificador do espaço de trabalho ao qual o grupo pertence. |
| `UserID` | `StringID` | Identificador do usuário que criou o grupo. |
| `Name` | `string` | Nome de exibição do grupo. |
| `Handle` | `string` | Identificador curto usado para mencionar o grupo em comentários e tarefas. |
| `DateCreated` | `EpochMillis` | Instante em milissegundos em que o grupo foi criado. |
| `Initials` | `string` | Iniciais exibidas no distintivo do grupo. |
| `Members` | `[]User` | Usuários que fazem parte do grupo. |
| `Avatar` | `*UserGroupAvatar` | Configurações visuais do avatar do grupo. |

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
nome := "Suporte Especializado"
group, _, err := client.Groups.Update(ctx, "grp_01", clickup.GroupsUpdateRequest{
	Name: &nome,
	Members: clickup.TasksUpdateRequestAssignees{
		Add: []int64{1095},
	},
})
if err != nil {
	return err
}
fmt.Println(group.ID, group.Name)
```

