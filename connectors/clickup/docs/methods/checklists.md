# Checklists (ClickUp SDK para Go)

Cria, edita, remove checklists e gerencia itens de verificação dentro de tarefas.

### Checklists.Create

Cria uma nova lista de verificação dentro de uma tarefa existente.

**Quando usar:** Use quando precisar dividir uma tarefa em etapas menores de conferência sem abrir subtarefas separadas.

**Rota da API:** `POST /v2/task/{task_id}/checklist`

```go
func (s *ChecklistsService) Create(ctx context.Context, taskID string, req FoldersUpdateRequest, opts *ChecklistsCreateOptions) (ChecklistResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa que receberá a nova lista de verificação. |
| `req.Name` | `string` | Não | Novo nome atribuído à pasta. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(ChecklistResponse, *Response, error)`. A lista de verificação recém-criada com identificador, nome e ordem na tarefa, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Checklist` | `Checklist` | Lista de verificação resultante da operação. |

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
res, _, err := client.Checklists.Create(ctx, "86a1b2c3d", clickup.FoldersUpdateRequest{
	Name: "Revisão de entrega",
}, nil)
if err != nil {
	return err
}
fmt.Println(res.Checklist.ID, res.Checklist.Name)
```

### Checklists.CreateItem

Adiciona um novo item a uma lista de verificação já existente em uma tarefa.

**Quando usar:** Use ao incluir passos específicos de conferência ou atribuir uma verificação pontual a alguém da equipe.

**Rota da API:** `POST /v2/checklist/{checklist_id}/checklist_item`

```go
func (s *ChecklistsService) CreateItem(ctx context.Context, checklistID string, req ChecklistsCreateItemRequest) (ChecklistResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `checklistID` | `string` | Sim | Identificador da lista de verificação onde o item será inserido. |
| `req.Name` | `*string` | Não | Texto do item a ser criado. |
| `req.Assignee` | `*int64` | Não | Identificador numérico do usuário atribuído ao novo item. |

**Retorno:** `(ChecklistResponse, *Response, error)`. A lista de verificação atualizada contendo o novo item, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Checklist` | `Checklist` | Lista de verificação resultante da operação. |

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
nome := "Validar variáveis de ambiente"
res, _, err := client.Checklists.CreateItem(ctx, "chk_01", clickup.ChecklistsCreateItemRequest{
	Name: &nome,
})
if err != nil {
	return err
}
fmt.Println(res.Checklist.ID, len(res.Checklist.Items))
```

### Checklists.Delete

Exclui permanentemente uma lista de verificação e todos os seus itens. A ação não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.

**Quando usar:** Use quando uma lista de conferência deixar de fazer sentido na tarefa e precisar ser removida por completo.

**Rota da API:** `DELETE /v2/checklist/{checklist_id}`

```go
func (s *ChecklistsService) Delete(ctx context.Context, checklistID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `checklistID` | `string` | Sim | Identificador da lista de verificação a ser apagada. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a exclusão permanente da lista de verificação.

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
resp, err := client.Checklists.Delete(ctx, "chk_01")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Checklists.DeleteItem

Remove permanentemente um item específico de uma lista de verificação. A exclusão não pode ser desfeita e não é repetida automaticamente em falhas de rede.

**Quando usar:** Use para eliminar uma etapa duplicada ou descartada dentro de uma lista de conferência da tarefa.

**Rota da API:** `DELETE /v2/checklist/{checklist_id}/checklist_item/{checklist_item_id}`

```go
func (s *ChecklistsService) DeleteItem(ctx context.Context, checklistID string, checklistItemID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `checklistID` | `string` | Sim | Identificador da lista de verificação à qual o item pertence. |
| `checklistItemID` | `string` | Sim | Identificador do item que será excluído da lista. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a exclusão permanente do item.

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
resp, err := client.Checklists.DeleteItem(ctx, "chk_01", "item_99")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Checklists.Update

Renomeia uma lista de verificação ou altera a posição em que ela aparece dentro da tarefa.

**Quando usar:** Use quando precisar ajustar o título de uma lista de conferência ou trazê-la para o topo da tarefa.

**Rota da API:** `PUT /v2/checklist/{checklist_id}`

```go
func (s *ChecklistsService) Update(ctx context.Context, checklistID string, req ChecklistsUpdateRequest) (ChecklistResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `checklistID` | `string` | Sim | Identificador da lista de verificação que será alterada. |
| `req.Name` | `*string` | Não | Novo título da lista de verificação. |
| `req.Position` | `*int64` | Não | Nova posição de ordenação da lista de verificação na tarefa, iniciando em zero no topo. |

**Retorno:** `(ChecklistResponse, *Response, error)`. A lista de verificação atualizada com o novo nome e a nova posição, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Checklist` | `Checklist` | Lista de verificação resultante da operação. |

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
nome := "Checklist final de publicação"
pos := int64(0)
res, _, err := client.Checklists.Update(ctx, "chk_01", clickup.ChecklistsUpdateRequest{
	Name:     &nome,
	Position: &pos,
})
if err != nil {
	return err
}
fmt.Println(res.Checklist.Name)
```

### Checklists.UpdateItem

Atualiza o texto, o responsável, o estado de conclusão ou o aninhamento de um item de lista de verificação.

**Quando usar:** Use para marcar uma etapa como concluída, trocar o responsável ou organizar um item dentro de outro.

**Rota da API:** `PUT /v2/checklist/{checklist_id}/checklist_item/{checklist_item_id}`

```go
func (s *ChecklistsService) UpdateItem(ctx context.Context, checklistID string, checklistItemID string, req ChecklistsUpdateItemRequest) (ChecklistResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `checklistID` | `string` | Sim | Identificador da lista de verificação que contém o item. |
| `checklistItemID` | `string` | Sim | Identificador do item a ser atualizado. |
| `req.Name` | `*string` | Não | Novo texto do item. |
| `req.Assignee` | `*string` | Não | Identificador do usuário responsável pelo item. |
| `req.Resolved` | `*bool` | Não | Define se o item está marcado como concluído. |
| `req.Parent` | `*string` | Não | Identificador de outro item da lista para aninhar este item abaixo dele. |

**Retorno:** `(ChecklistResponse, *Response, error)`. A lista de verificação com o item atualizado, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Checklist` | `Checklist` | Lista de verificação resultante da operação. |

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
nome := "Conferir certificado SSL"
resolvido := true
res, _, err := client.Checklists.UpdateItem(ctx, "chk_01", "item_99", clickup.ChecklistsUpdateItemRequest{
	Name:     &nome,
	Resolved: &resolvido,
})
if err != nil {
	return err
}
fmt.Println(res.Checklist.ID, res.Checklist.Resolved)
```

