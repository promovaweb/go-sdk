# Guests (ClickUp SDK para Go)

Convida, consulta, atualiza e remove convidados e suas permissões em tarefas, listas e pastas.

### Guests.AddToFolder

Concede acesso a uma pasta para um convidado existente, definindo o nível de permissão entre leitura, comentário, edição ou criação. Altera permissões de acesso e não é repetida automaticamente.

**Quando usar:** Use quando um cliente ou parceiro externo precisar acessar todas as listas de uma pasta específica.

**Rota da API:** `POST /v2/folder/{folder_id}/guest/{guest_id}`

```go
func (s *GuestsService) AddToFolder(ctx context.Context, folderID string, guestID string, req GuestsAddToTaskRequest, opts *GuestsAddToFolderOptions) (GuestResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta que será compartilhada com o convidado. |
| `guestID` | `string` | Sim | Identificador do convidado que receberá acesso à pasta. |
| `req.PermissionLevel` | `string` | Não | Nível de permissão concedido, podendo ser somente leitura, comentário, edição ou acesso completo. |
| `opts.IncludeShared` | `*bool` | Não | Define se a resposta deve incluir todos os itens já compartilhados com o convidado. |

**Retorno:** `(GuestResponse, *Response, error)`. Os dados atualizados do convidado com os itens compartilhados, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Guest` | `Guest` | Registro completo do convidado. |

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
res, _, err := client.Guests.AddToFolder(ctx, "4567890", "778899", clickup.GuestsAddToTaskRequest{
	PermissionLevel: "edit",
}, nil)
if err != nil {
	return err
}
fmt.Println(res.Guest.User.ID)
```

### Guests.AddToList

Concede acesso a uma lista específica para um convidado existente com o nível de permissão escolhido. Altera permissões de acesso e não é repetida automaticamente.

**Quando usar:** Use para compartilhar somente uma lista de entregas com um participante externo, sem expor o restante da pasta.

**Rota da API:** `POST /v2/list/{list_id}/guest/{guest_id}`

```go
func (s *GuestsService) AddToList(ctx context.Context, listID string, guestID string, req GuestsAddToTaskRequest, opts *GuestsAddToListOptions) (GuestResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista que será compartilhada. |
| `guestID` | `string` | Sim | Identificador do convidado que receberá acesso à lista. |
| `req.PermissionLevel` | `string` | Não | Nível de permissão concedido, podendo ser somente leitura, comentário, edição ou acesso completo. |
| `opts.IncludeShared` | `*bool` | Não | Define se a resposta deve incluir todos os itens já compartilhados com o convidado. |

**Retorno:** `(GuestResponse, *Response, error)`. Os dados atualizados do convidado após o compartilhamento da lista, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Guest` | `Guest` | Registro completo do convidado. |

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
res, _, err := client.Guests.AddToList(ctx, "90120045", "778899", clickup.GuestsAddToTaskRequest{
	PermissionLevel: "comment",
}, nil)
if err != nil {
	return err
}
fmt.Println(res.Guest.User.ID)
```

### Guests.AddToTask

Concede acesso a uma tarefa específica para um convidado existente no nível de permissão informado. Altera permissões de acesso e não é repetida automaticamente.

**Quando usar:** Use quando um participante externo precisar acompanhar, comentar ou editar apenas uma tarefa isolada.

**Rota da API:** `POST /v2/task/{task_id}/guest/{guest_id}`

```go
func (s *GuestsService) AddToTask(ctx context.Context, taskID string, guestID string, req GuestsAddToTaskRequest, opts *GuestsAddToTaskOptions) (GuestResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa a ser compartilhada. |
| `guestID` | `string` | Sim | Identificador do convidado que passará a acessar a tarefa. |
| `req.PermissionLevel` | `string` | Não | Nível de permissão concedido, podendo ser somente leitura, comentário, edição ou acesso completo. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |
| `opts.IncludeShared` | `*bool` | Não | Define se a resposta deve incluir todos os itens já compartilhados com o convidado. |

**Retorno:** `(GuestResponse, *Response, error)`. Os dados atualizados do convidado após a inclusão na tarefa, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Guest` | `Guest` | Registro completo do convidado. |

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
res, _, err := client.Guests.AddToTask(ctx, "86a1b2c3d", "778899", clickup.GuestsAddToTaskRequest{
	PermissionLevel: "read",
}, nil)
if err != nil {
	return err
}
fmt.Println(res.Guest.User.ID)
```

### Guests.Get

Consulta o cadastro, as permissões e os itens compartilhados de um convidado do espaço de trabalho. Exige o plano Enterprise do ClickUp.

**Quando usar:** Use para auditar o que um convidado pode ver ou fazer no espaço de trabalho antes de ajustar seus acessos.

**Rota da API:** `GET /v2/team/{team_id}/guest/{guest_id}`

```go
func (s *GuestsService) Get(ctx context.Context, workspaceID string, guestID string) (GuestResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `guestID` | `string` | Sim | Identificador do convidado a consultar. |

**Retorno:** `(GuestResponse, *Response, error)`. O registro completo do convidado com suas permissões e compartilhamentos, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Guest` | `Guest` | Registro completo do convidado. |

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
res, _, err := client.Guests.Get(ctx, "9010001", "778899")
if err != nil {
	return err
}
fmt.Println(res.Guest.User.Email)
```

### Guests.Invite

Envia um convite por e-mail para adicionar um convidado externo ao espaço de trabalho, já configurando permissões como edição de tags e visualização de tempo. Exige o plano Enterprise do ClickUp e não é repetida automaticamente.

**Quando usar:** Use durante o cadastro de novos clientes ou fornecedores que precisam entrar no espaço de trabalho como convidados.

**Rota da API:** `POST /v2/team/{team_id}/guest`

```go
func (s *GuestsService) Invite(ctx context.Context, workspaceID string, req GuestsInviteRequest) (WorkspaceResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Email` | `string` | Não | Endereço de e-mail para o qual o convite será enviado. |
| `req.CanEditTags` | `*bool` | Não | Permite que o convidado edite etiquetas. |
| `req.CanSeeTimeSpent` | `*bool` | Não | Permite que o convidado visualize o tempo registrado. |
| `req.CanSeeTimeEstimated` | `*bool` | Não | Permite que o convidado visualize estimativas de tempo. |
| `req.CanCreateViews` | `*bool` | Não | Permite que o convidado crie visualizações. |
| `req.CanSeePointsEstimated` | `*bool` | Não | Permite que o convidado visualize pontos de sprint estimados. |
| `req.CustomRoleID` | `*int64` | Não | Identificador do papel personalizado atribuído ao convidado. |

**Retorno:** `(WorkspaceResponse, *Response, error)`. Os dados atualizados do espaço de trabalho após o envio do convite, além dos dados da resposta HTTP.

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
podeEditar := false
res, _, err := client.Guests.Invite(ctx, "9010001", clickup.GuestsInviteRequest{
	Email:       "ana@example.com",
	CanEditTags: &podeEditar,
})
if err != nil {
	return err
}
fmt.Println(res.Team.ID, res.Team.Name)
```

### Guests.Remove

Remove permanentemente um convidado de todo o espaço de trabalho, revogando todos os seus acessos. A ação não pode ser desfeita, exige o plano Enterprise do ClickUp e não é repetida automaticamente.

**Quando usar:** Use ao encerrar um contrato ou projeto com um parceiro externo que não deve mais acessar nenhum recurso do espaço de trabalho.

**Rota da API:** `DELETE /v2/team/{team_id}/guest/{guest_id}`

```go
func (s *GuestsService) Remove(ctx context.Context, workspaceID string, guestID string) (WorkspaceResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `guestID` | `string` | Sim | Identificador do convidado que será removido do espaço de trabalho. |

**Retorno:** `(WorkspaceResponse, *Response, error)`. Os dados atualizados do espaço de trabalho sem o convidado removido, além dos dados da resposta HTTP.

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
res, _, err := client.Guests.Remove(ctx, "9010001", "778899")
if err != nil {
	return err
}
fmt.Println(res.Team.ID)
```

### Guests.RemoveFromFolder

Revoga imediatamente o acesso de um convidado a uma pasta específica. A remoção de permissão não pode ser desfeita sem novo compartilhamento e não é repetida automaticamente.

**Quando usar:** Use quando o convidado continuar ativo no espaço de trabalho, mas não puder mais acessar aquela pasta.

**Rota da API:** `DELETE /v2/folder/{folder_id}/guest/{guest_id}`

```go
func (s *GuestsService) RemoveFromFolder(ctx context.Context, folderID string, guestID string, opts *GuestsRemoveFromFolderOptions) (GuestResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta da qual o convidado será retirado. |
| `guestID` | `string` | Sim | Identificador do convidado cujo acesso à pasta será revogado. |
| `opts.IncludeShared` | `*bool` | Não | Define se a resposta deve incluir os demais itens compartilhados com o convidado. |

**Retorno:** `(GuestResponse, *Response, error)`. Os dados atualizados do convidado refletindo a retirada da pasta, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Guest` | `Guest` | Registro completo do convidado. |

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
res, _, err := client.Guests.RemoveFromFolder(ctx, "4567890", "778899", nil)
if err != nil {
	return err
}
fmt.Println(res.Guest.User.ID)
```

### Guests.RemoveFromList

Revoga imediatamente o acesso de um convidado a uma lista específica. A remoção de permissão não pode ser desfeita sem novo compartilhamento e não é repetida automaticamente.

**Quando usar:** Use para retirar um convidado de uma lista encerrada mantendo os demais compartilhamentos intactos.

**Rota da API:** `DELETE /v2/list/{list_id}/guest/{guest_id}`

```go
func (s *GuestsService) RemoveFromList(ctx context.Context, listID string, guestID string, opts *GuestsRemoveFromListOptions) (GuestResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista da qual o convidado será retirado. |
| `guestID` | `string` | Sim | Identificador do convidado cujo acesso à lista será revogado. |
| `opts.IncludeShared` | `*bool` | Não | Define se a resposta deve incluir os demais itens compartilhados com o convidado. |

**Retorno:** `(GuestResponse, *Response, error)`. Os dados atualizados do convidado refletindo a retirada da lista, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Guest` | `Guest` | Registro completo do convidado. |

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
res, _, err := client.Guests.RemoveFromList(ctx, "90120045", "778899", nil)
if err != nil {
	return err
}
fmt.Println(res.Guest.User.ID)
```

### Guests.RemoveFromTask

Revoga imediatamente o acesso de um convidado a uma tarefa específica. A remoção de permissão não pode ser desfeita sem novo compartilhamento e não é repetida automaticamente.

**Quando usar:** Use quando um participante externo não precisar mais visualizar ou comentar uma tarefa específica.

**Rota da API:** `DELETE /v2/task/{task_id}/guest/{guest_id}`

```go
func (s *GuestsService) RemoveFromTask(ctx context.Context, taskID string, guestID string, opts *GuestsRemoveFromTaskOptions) (GuestResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa da qual o convidado será retirado. |
| `guestID` | `string` | Sim | Identificador do convidado cujo acesso à tarefa será revogado. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |
| `opts.IncludeShared` | `*bool` | Não | Define se a resposta deve incluir os demais itens compartilhados com o convidado. |

**Retorno:** `(GuestResponse, *Response, error)`. Os dados atualizados do convidado após a retirada da tarefa, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Guest` | `Guest` | Registro completo do convidado. |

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
res, _, err := client.Guests.RemoveFromTask(ctx, "86a1b2c3d", "778899", nil)
if err != nil {
	return err
}
fmt.Println(res.Guest.User.ID)
```

### Guests.Update

Altera as permissões gerais de um convidado no espaço de trabalho, como ver tempo gasto, editar tags, criar visualizações ou usar um papel personalizado. Exige o plano Enterprise do ClickUp e não é repetida automaticamente.

**Quando usar:** Use quando precisar ampliar ou restringir o que um convidado já cadastrado pode fazer no espaço de trabalho.

**Rota da API:** `PUT /v2/team/{team_id}/guest/{guest_id}`

```go
func (s *GuestsService) Update(ctx context.Context, workspaceID string, guestID string, req GuestsUpdateRequest) (GuestResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `guestID` | `string` | Sim | Identificador do convidado cujas permissões serão alteradas. |
| `req.CanSeePointsEstimated` | `*bool` | Não | Permite ou oculta a visualização de pontos de sprint estimados. |
| `req.CanEditTags` | `*bool` | Não | Permite ou bloqueia a edição de etiquetas pelo convidado. |
| `req.CanSeeTimeSpent` | `*bool` | Não | Permite ou oculta a visualização do tempo registrado. |
| `req.CanSeeTimeEstimated` | `*bool` | Não | Permite ou oculta a visualização de estimativas de tempo. |
| `req.CanCreateViews` | `*bool` | Não | Permite ou bloqueia a criação de visualizações pelo convidado. |
| `req.CustomRoleID` | `*int64` | Não | Identificador do papel personalizado atribuído ao convidado. |

**Retorno:** `(GuestResponse, *Response, error)`. O registro atualizado do convidado com as novas permissões, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Guest` | `Guest` | Registro completo do convidado. |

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
verTempo := true
editarTags := false
res, _, err := client.Guests.Update(ctx, "9010001", "778899", clickup.GuestsUpdateRequest{
	CanSeeTimeSpent: &verTempo,
	CanEditTags:     &editarTags,
})
if err != nil {
	return err
}
fmt.Println(res.Guest.User.ID)
```

