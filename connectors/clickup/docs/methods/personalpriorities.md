# PersonalPriorities (ClickUp SDK para Go)

Consulta, adiciona, reordena e remove tarefas da lista pessoal de prioridades.

### PersonalPriorities.List

Lista as tarefas ordenadas na fila de prioridades pessoais de um usuário no espaço de trabalho.

**Quando usar:** Use para exibir ou sincronizar a ordem pessoal de foco de uma pessoa sem alterar a estrutura das listas de projeto.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities`

```go
func (s *PersonalPrioritiesService) List(ctx context.Context, workspaceID string, userID string, opts *PersonalPrioritiesListOptions) (PersonalPrioritiesListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `userID` | `string` | Sim | Identificador do usuário cuja fila de prioridades pessoais será consultada. |
| `opts.Cursor` | `string` | Não | Marcador de posição para avançar na listagem paginada. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de tarefas priorizadas retornadas por página. |

**Retorno:** `(PersonalPrioritiesListResponse, *Response, error)`. A página de prioridades pessoais com tarefa, posição, acessibilidade e data de inclusão, junto com o cursor da próxima página e os dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a próxima página de prioridades. |
| `Data` | `[]PersonalPrioritiesListResponseDataItem` | Itens ordenados de prioridade pessoal retornados nesta página. |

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
res, _, err := client.PersonalPriorities.List(ctx, "9010001", "1042", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### PersonalPriorities.Move

Altera a posição de uma tarefa dentro da fila de prioridades pessoais de um usuário, começando em zero para o topo.

**Quando usar:** Use para promover uma demanda urgente ao topo da fila pessoal ou reordenar as tarefas planejadas para o dia.

**Rota da API:** `PATCH /api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id}`

```go
func (s *PersonalPrioritiesService) Move(ctx context.Context, workspaceID string, userID string, taskID string, req PersonalPrioritiesMoveRequest) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `userID` | `string` | Sim | Identificador do usuário dono da fila de prioridades pessoais. |
| `taskID` | `string` | Sim | Identificador da tarefa que será reposicionada na fila. |
| `req.Position` | `int64` | Não | Nova posição da tarefa a partir de zero no topo; valores acima do fim movem o item para o final. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a nova posição da tarefa na fila pessoal.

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
resp, err := client.PersonalPriorities.Move(ctx, "9010001", "1042", "86a1b2c3d", clickup.PersonalPrioritiesMoveRequest{
	Position: 0,
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### PersonalPriorities.Put

Inclui uma tarefa na fila de prioridades pessoais de um usuário em uma posição opcional, começando em zero para o topo.

**Quando usar:** Use para destacar uma tarefa importante na lista de foco pessoal de alguém assim que ela for atribuída ou triada.

**Rota da API:** `PUT /api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id}`

```go
func (s *PersonalPrioritiesService) Put(ctx context.Context, workspaceID string, userID string, taskID string, req PersonalPrioritiesPutRequest) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `userID` | `string` | Sim | Identificador do usuário que receberá a tarefa em suas prioridades pessoais. |
| `taskID` | `string` | Sim | Identificador da tarefa a ser adicionada à fila pessoal. |
| `req.Position` | `*int64` | Não | Posição desejada a partir de zero no topo; pode ser omitida ao adicionar uma tarefa nova. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a inclusão da tarefa nas prioridades pessoais.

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
pos := int64(0)
resp, err := client.PersonalPriorities.Put(ctx, "9010001", "1042", "86a1b2c3d", clickup.PersonalPrioritiesPutRequest{
	Position: &pos,
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### PersonalPriorities.Remove

Remove permanentemente uma tarefa da fila de prioridades pessoais de um usuário, sem excluir a tarefa do projeto. A ação não é repetida automaticamente em caso de falha de rede.

**Quando usar:** Use para retirar uma tarefa concluída ou adiada da fila de foco pessoal do usuário.

**Rota da API:** `DELETE /api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id}`

```go
func (s *PersonalPrioritiesService) Remove(ctx context.Context, workspaceID string, userID string, taskID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `userID` | `string` | Sim | Identificador do usuário dono da fila de prioridades pessoais. |
| `taskID` | `string` | Sim | Identificador da tarefa a ser retirada das prioridades pessoais. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a remoção da tarefa da fila pessoal.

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
resp, err := client.PersonalPriorities.Remove(ctx, "9010001", "1042", "86a1b2c3d")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

