# Lists (ClickUp SDK para Go)

Cria, consulta, lista, atualiza, remove listas e vincula tarefas a listas adicionais.

### Lists.AddTask

Vincula uma tarefa existente a uma lista adicional sem removê-la da lista principal.

**Quando usar:** Use quando a mesma tarefa precisar aparecer em mais de uma lista, como no quadro de um projeto e na fila da sprint.

**Rota da API:** `POST /v2/list/{list_id}/task/{task_id}`

```go
func (s *ListsService) AddTask(ctx context.Context, listID string, taskID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista adicional que passará a exibir a tarefa. |
| `taskID` | `string` | Sim | Identificador da tarefa a ser vinculada à lista. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a associação da tarefa à lista.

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
resp, err := client.Lists.AddTask(ctx, "90120045", "86a1b2c3d")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Lists.Create

Cria uma nova lista de tarefas dentro de uma pasta existente, com nome, descrição, prazo, prioridade, responsável e cor opcionais.

**Quando usar:** Use para abrir uma nova sprint, frente de trabalho ou fila organizada dentro de uma pasta de projeto.

**Rota da API:** `POST /v2/folder/{folder_id}/list`

```go
func (s *ListsService) Create(ctx context.Context, folderID string, req ListsCreateRequest) (List, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta onde a nova lista será criada. |
| `req.Name` | `string` | Não | Nome da nova lista. |
| `req.Content` | `*string` | Não | Descrição da lista em texto simples. |
| `req.MarkdownContent` | `*string` | Não | Descrição da lista formatada em Markdown, alternativa ao texto simples. |
| `req.DueDate` | `*EpochMillis` | Não | Prazo final da lista em milissegundos. |
| `req.DueDateTime` | `*bool` | Não | Indica se o prazo final inclui horário específico. |
| `req.Priority` | `*int64` | Não | Código numérico de prioridade atribuído à lista. |
| `req.Assignee` | `*int64` | Não | Identificador do usuário atribuído como responsável pela lista. |
| `req.Status` | `*string` | Não | Cor do selo de status da própria lista, distinta dos status das tarefas. |

**Retorno:** `(List, *Response, error)`. A lista recém-criada com identificador, nome e metadados, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da lista. |
| `Name` | `string` | Nome exibido da lista. |
| `Orderindex` | `OrderIndex` | Posição de ordenação da lista na exibição. |
| `Content` | `string` | Descrição textual da lista. |
| `Status` | `*Status` | Selo de status próprio da lista, quando configurado. |
| `Priority` | `*Priority` | Selo de prioridade atribuído à lista, quando existir. |
| `Assignee` | `*User` | Usuário responsável pela lista, quando definido. |
| `TaskCount` | `FlexInt` | Quantidade de tarefas presentes na lista. |
| `DueDate` | `EpochMillis` | Prazo final da lista em milissegundos. |
| `DueDateTime` | `*bool` | Indica se o prazo final inclui um horário específico. |
| `StartDate` | `EpochMillis` | Data de início da lista em milissegundos. |
| `StartDateTime` | `*bool` | Indica se a data de início inclui um horário específico. |
| `Folder` | `FolderRef` | Referência resumida à pasta pai da lista. |
| `Space` | `SpaceRef` | Referência resumida ao espaço pai da lista. |
| `InboundAddress` | `string` | Endereço de e-mail para criação automática de tarefas na lista, se habilitado. |
| `Archived` | `bool` | Indica se a lista está arquivada. |
| `Deleted` | `bool` | Indica se a lista foi excluída. |
| `OverrideStatuses` | `bool` | Indica se a lista usa status próprios em vez dos herdados da pasta ou do espaço. |
| `Statuses` | `[]Status` | Status de fluxo de trabalho configurados na lista. |
| `PermissionLevel` | `string` | Nível de permissão do usuário autenticado sobre a lista. |
| `StatusGroup` | `StringID` | Identificador do grupo de status em listas criadas a partir de modelos. |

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
list, _, err := client.Lists.Create(ctx, "4567890", clickup.ListsCreateRequest{
	Name: "Sprint 14",
})
if err != nil {
	return err
}
fmt.Println(list.ID, list.Name)
```

### Lists.CreateFolderless

Cria uma nova lista diretamente dentro de um espaço, sem agrupá-la em nenhuma pasta.

**Quando usar:** Use para criar listas soltas na raiz do espaço, como caixas de entrada ou backlogs gerais.

**Rota da API:** `POST /v2/space/{space_id}/list`

```go
func (s *ListsService) CreateFolderless(ctx context.Context, spaceID string, req ListsCreateRequest) (List, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço onde a lista sem pasta será criada. |
| `req.Name` | `string` | Não | Nome da nova lista. |
| `req.Content` | `*string` | Não | Descrição da lista em texto simples. |
| `req.MarkdownContent` | `*string` | Não | Descrição da lista formatada em Markdown, alternativa ao texto simples. |
| `req.DueDate` | `*EpochMillis` | Não | Prazo final da lista em milissegundos. |
| `req.DueDateTime` | `*bool` | Não | Indica se o prazo final inclui horário específico. |
| `req.Priority` | `*int64` | Não | Código numérico de prioridade atribuído à lista. |
| `req.Assignee` | `*int64` | Não | Identificador do usuário atribuído como responsável pela lista. |
| `req.Status` | `*string` | Não | Cor do selo de status da própria lista, distinta dos status das tarefas. |

**Retorno:** `(List, *Response, error)`. A lista recém-criada na raiz do espaço, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da lista. |
| `Name` | `string` | Nome exibido da lista. |
| `Orderindex` | `OrderIndex` | Posição de ordenação da lista na exibição. |
| `Content` | `string` | Descrição textual da lista. |
| `Status` | `*Status` | Selo de status próprio da lista, quando configurado. |
| `Priority` | `*Priority` | Selo de prioridade atribuído à lista, quando existir. |
| `Assignee` | `*User` | Usuário responsável pela lista, quando definido. |
| `TaskCount` | `FlexInt` | Quantidade de tarefas presentes na lista. |
| `DueDate` | `EpochMillis` | Prazo final da lista em milissegundos. |
| `DueDateTime` | `*bool` | Indica se o prazo final inclui um horário específico. |
| `StartDate` | `EpochMillis` | Data de início da lista em milissegundos. |
| `StartDateTime` | `*bool` | Indica se a data de início inclui um horário específico. |
| `Folder` | `FolderRef` | Referência resumida à pasta pai da lista. |
| `Space` | `SpaceRef` | Referência resumida ao espaço pai da lista. |
| `InboundAddress` | `string` | Endereço de e-mail para criação automática de tarefas na lista, se habilitado. |
| `Archived` | `bool` | Indica se a lista está arquivada. |
| `Deleted` | `bool` | Indica se a lista foi excluída. |
| `OverrideStatuses` | `bool` | Indica se a lista usa status próprios em vez dos herdados da pasta ou do espaço. |
| `Statuses` | `[]Status` | Status de fluxo de trabalho configurados na lista. |
| `PermissionLevel` | `string` | Nível de permissão do usuário autenticado sobre a lista. |
| `StatusGroup` | `StringID` | Identificador do grupo de status em listas criadas a partir de modelos. |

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
list, _, err := client.Lists.CreateFolderless(ctx, "3216549", clickup.ListsCreateRequest{
	Name: "Backlog geral",
})
if err != nil {
	return err
}
fmt.Println(list.ID, list.Name)
```

### Lists.CreateFromFolderTemplate

Cria uma nova lista dentro de uma pasta a partir de um modelo de lista salvo, podendo escolher quais campos, tarefas e datas serão copiados.

**Quando usar:** Use ao iniciar ciclos repetitivos dentro de uma pasta reaproveitando tarefas padrão, automações e visualizações do modelo.

**Rota da API:** `POST /v2/folder/{folder_id}/list_template/{template_id}`

```go
func (s *ListsService) CreateFromFolderTemplate(ctx context.Context, folderID string, templateID string, req ListsCreateFromFolderTemplateRequest) (ListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta de destino da nova lista. |
| `templateID` | `string` | Sim | Identificador do modelo de lista que será copiado. |
| `req.Name` | `string` | Não | Nome da nova lista. |
| `req.Options.ReturnImmediately` | `*bool` | Não | Devolve a resposta sem aguardar a conclusão do preenchimento assíncrono do modelo. |
| `req.Options.Content` | `*string` | Não | Descrição definida para a nova lista. |
| `req.Options.TimeEstimate` | `*bool` | Não | Copia as estimativas de tempo quando ativado. |
| `req.Options.Automation` | `*bool` | Não | Copia as automações configuradas no modelo quando ativado. |
| `req.Options.IncludeViews` | `*bool` | Não | Copia as visualizações da lista modelo quando ativado. |
| `req.Options.OldDueDate` | `*bool` | Não | Preserva os prazos originais das tarefas quando ativado. |
| `req.Options.OldStartDate` | `*bool` | Não | Preserva as datas iniciais originais das tarefas quando ativado. |
| `req.Options.OldFollowers` | `*bool` | Não | Preserva os observadores das tarefas quando ativado. |
| `req.Options.CommentAttachments` | `*bool` | Não | Copia os anexos dos comentários quando ativado. |
| `req.Options.RecurSettings` | `*bool` | Não | Copia as configurações de recorrência das tarefas quando ativado. |
| `req.Options.OldTags` | `*bool` | Não | Copia as etiquetas das tarefas quando ativado. |
| `req.Options.OldStatuses` | `*bool` | Não | Copia a lista de status do modelo quando ativado. |
| `req.Options.Subtasks` | `*bool` | Não | Copia as subtarefas quando ativado. |
| `req.Options.CustomType` | `*bool` | Não | Copia os tipos personalizados das tarefas quando ativado. |
| `req.Options.OldAssignees` | `*bool` | Não | Preserva os responsáveis originais das tarefas quando ativado. |
| `req.Options.Attachments` | `*bool` | Não | Copia os anexos das tarefas quando ativado. |
| `req.Options.Comment` | `*bool` | Não | Copia os comentários das tarefas quando ativado. |
| `req.Options.OldStatus` | `*bool` | Não | Preserva o status atual de cada tarefa quando ativado. |
| `req.Options.ExternalDependencies` | `*bool` | Não | Copia dependências externas das tarefas quando ativado. |
| `req.Options.InternalDependencies` | `*bool` | Não | Copia dependências internas entre tarefas quando ativado. |
| `req.Options.Priority` | `*bool` | Não | Copia as prioridades das tarefas quando ativado. |
| `req.Options.CustomFields` | `*bool` | Não | Copia os campos personalizados das tarefas quando ativado. |
| `req.Options.OldChecklists` | `*bool` | Não | Copia as listas de verificação das tarefas quando ativado. |
| `req.Options.Relationships` | `*bool` | Não | Copia os relacionamentos entre tarefas quando ativado. |
| `req.Options.OldSubtaskAssignees` | `*bool` | Não | Preserva os responsáveis das subtarefas quando ativado. |
| `req.Options.StartDate` | `*string` | Não | Nova data de início usada como referência para a lista. |
| `req.Options.DueDate` | `*string` | Não | Nova data de vencimento usada como referência para a lista. |
| `req.Options.RemapStartDate` | `*bool` | Não | Recalcula as datas de início proporcionalmente à nova data de referência quando ativado. |
| `req.Options.SkipWeekends` | `*bool` | Não | Pula fins de semana ao recalcular datas. |
| `req.Options.Archived` | `*int64` | Não | Define o tratamento das tarefas arquivadas do modelo, podendo incluí-las ou excluí-las. |

**Retorno:** `(ListResponse, *Response, error)`. O identificador e os dados da lista criada a partir do modelo, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da lista criada. |
| `List` | `List` | Dados completos da lista recém-criada. |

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
res, _, err := client.Lists.CreateFromFolderTemplate(ctx, "4567890", "tmpl_list_01", clickup.ListsCreateFromFolderTemplateRequest{
	Name: "Lançamento Outubro",
})
if err != nil {
	return err
}
fmt.Println(res.ID, res.List.Name)
```

### Lists.CreateFromSpaceTemplate

Cria uma nova lista sem pasta diretamente em um espaço copiando a estrutura de um modelo de lista salvo.

**Quando usar:** Use quando quiser instanciar uma lista padronizada na raiz de um espaço sem criar uma pasta intermediária.

**Rota da API:** `POST /v2/space/{space_id}/list_template/{template_id}`

```go
func (s *ListsService) CreateFromSpaceTemplate(ctx context.Context, spaceID string, templateID string, req ListsCreateFromSpaceTemplateRequest) (ListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço de destino da nova lista. |
| `templateID` | `string` | Sim | Identificador do modelo de lista que servirá de base. |
| `req.Name` | `string` | Não | Nome da nova lista. |
| `req.Options.ReturnImmediately` | `*bool` | Não | Devolve o identificador criado sem aguardar a finalização da cópia dos itens internos. |
| `req.Options.Content` | `*string` | Não | Descrição definida para a nova lista. |
| `req.Options.TimeEstimate` | `*float64` | Não | Importa as estimativas de tempo das tarefas. |
| `req.Options.Automation` | `*bool` | Não | Importa as configurações de automação do modelo. |
| `req.Options.IncludeViews` | `*bool` | Não | Importa as visualizações do modelo. |
| `req.Options.OldDueDate` | `*bool` | Não | Importa os prazos originais das tarefas. |
| `req.Options.OldStartDate` | `*bool` | Não | Importa as datas iniciais originais das tarefas. |
| `req.Options.OldFollowers` | `*bool` | Não | Importa os observadores das tarefas. |
| `req.Options.CommentAttachments` | `*bool` | Não | Importa os anexos dos comentários das tarefas. |
| `req.Options.RecurSettings` | `*bool` | Não | Importa as regras de recorrência das tarefas. |
| `req.Options.OldTags` | `*bool` | Não | Importa as etiquetas das tarefas. |
| `req.Options.OldStatuses` | `*bool` | Não | Importa a configuração de status do modelo. |
| `req.Options.Subtasks` | `*bool` | Não | Importa as subtarefas do modelo. |
| `req.Options.CustomType` | `*bool` | Não | Importa os tipos personalizados das tarefas. |
| `req.Options.OldAssignees` | `*bool` | Não | Importa os responsáveis originais das tarefas. |
| `req.Options.Attachments` | `*bool` | Não | Importa os anexos das tarefas do modelo. |
| `req.Options.Comment` | `*bool` | Não | Importa os comentários das tarefas do modelo. |
| `req.Options.OldStatus` | `*bool` | Não | Importa o status atual de cada tarefa. |
| `req.Options.ExternalDependencies` | `*bool` | Não | Importa dependências externas das tarefas. |
| `req.Options.InternalDependencies` | `*bool` | Não | Importa dependências internas entre tarefas. |
| `req.Options.Priority` | `*bool` | Não | Importa as prioridades das tarefas. |
| `req.Options.CustomFields` | `*bool` | Não | Importa os campos personalizados das tarefas. |
| `req.Options.OldChecklists` | `*bool` | Não | Importa as listas de verificação das tarefas. |
| `req.Options.Relationships` | `*bool` | Não | Importa os relacionamentos entre tarefas. |
| `req.Options.OldSubtaskAssignees` | `*bool` | Não | Importa os responsáveis das subtarefas. |
| `req.Options.StartDate` | `*EpochMillis` | Não | Data inicial do projeto usada para recalcular os prazos. |
| `req.Options.DueDate` | `*EpochMillis` | Não | Data final do projeto usada para recalcular os prazos. |
| `req.Options.RemapStartDate` | `*bool` | Não | Recalcula as datas de início com base no novo cronograma. |
| `req.Options.SkipWeekends` | `*bool` | Não | Ignora fins de semana ao recalcular as datas. |
| `req.Options.Archived` | `*int64` | Não | Controla se tarefas arquivadas do modelo entram na cópia. |

**Retorno:** `(ListResponse, *Response, error)`. O identificador e os dados da lista criada a partir do modelo, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da lista criada. |
| `List` | `List` | Dados completos da lista recém-criada. |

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
res, _, err := client.Lists.CreateFromSpaceTemplate(ctx, "3216549", "tmpl_list_01", clickup.ListsCreateFromSpaceTemplateRequest{
	Name: "Campanha Mensal",
})
if err != nil {
	return err
}
fmt.Println(res.ID, res.List.Name)
```

### Lists.Delete

Exclui permanentemente uma lista e as tarefas vinculadas exclusivamente a ela. A exclusão não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.

**Quando usar:** Use somente quando uma lista inteira precisar ser apagada em definitivo do espaço de trabalho.

**Rota da API:** `DELETE /v2/list/{list_id}`

```go
func (s *ListsService) Delete(ctx context.Context, listID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista que será excluída. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a exclusão permanente da lista.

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
resp, err := client.Lists.Delete(ctx, "90120045")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Lists.Get

Consulta os detalhes completos de uma lista específica, incluindo nome, descrição, prazo, responsável e contagem de tarefas.

**Quando usar:** Use quando já tiver o identificador da lista e precisar ler sua configuração ou metadados atualizados.

**Rota da API:** `GET /v2/list/{list_id}`

```go
func (s *ListsService) Get(ctx context.Context, listID string) (List, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista a consultar. |

**Retorno:** `(List, *Response, error)`. Os dados completos da lista solicitada, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da lista. |
| `Name` | `string` | Nome exibido da lista. |
| `Orderindex` | `OrderIndex` | Posição de ordenação da lista na exibição. |
| `Content` | `string` | Descrição textual da lista. |
| `Status` | `*Status` | Selo de status próprio da lista, quando configurado. |
| `Priority` | `*Priority` | Selo de prioridade atribuído à lista, quando existir. |
| `Assignee` | `*User` | Usuário responsável pela lista, quando definido. |
| `TaskCount` | `FlexInt` | Quantidade de tarefas presentes na lista. |
| `DueDate` | `EpochMillis` | Prazo final da lista em milissegundos. |
| `DueDateTime` | `*bool` | Indica se o prazo final inclui um horário específico. |
| `StartDate` | `EpochMillis` | Data de início da lista em milissegundos. |
| `StartDateTime` | `*bool` | Indica se a data de início inclui um horário específico. |
| `Folder` | `FolderRef` | Referência resumida à pasta pai da lista. |
| `Space` | `SpaceRef` | Referência resumida ao espaço pai da lista. |
| `InboundAddress` | `string` | Endereço de e-mail para criação automática de tarefas na lista, se habilitado. |
| `Archived` | `bool` | Indica se a lista está arquivada. |
| `Deleted` | `bool` | Indica se a lista foi excluída. |
| `OverrideStatuses` | `bool` | Indica se a lista usa status próprios em vez dos herdados da pasta ou do espaço. |
| `Statuses` | `[]Status` | Status de fluxo de trabalho configurados na lista. |
| `PermissionLevel` | `string` | Nível de permissão do usuário autenticado sobre a lista. |
| `StatusGroup` | `StringID` | Identificador do grupo de status em listas criadas a partir de modelos. |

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
list, _, err := client.Lists.Get(ctx, "90120045")
if err != nil {
	return err
}
fmt.Println(list.ID, list.Name)
```

### Lists.List

Lista todas as listas contidas em uma pasta específica, com opção de consultar apenas listas arquivadas.

**Quando usar:** Use para descobrir as listas de uma pasta antes de ler tarefas ou escolher onde criar novos cartões.

**Rota da API:** `GET /v2/folder/{folder_id}/list`

```go
func (s *ListsService) List(ctx context.Context, folderID string, opts *ListsListOptions) (ListsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta cujas listas serão retornadas. |
| `opts.Archived` | `*bool` | Não | Define se a consulta deve retornar listas arquivadas em vez de ativas. |

**Retorno:** `(ListsListResponse, *Response, error)`. A coleção de listas pertencentes à pasta informada, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Lists` | `[]List` | Listas retornadas para o escopo consultado. |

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
res, _, err := client.Lists.List(ctx, "4567890", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Lists))
```

### Lists.ListFolderless

Lista todas as listas criadas diretamente na raiz de um espaço, fora de qualquer pasta, com opção de filtrar por arquivadas.

**Quando usar:** Use para mapear as listas soltas de um espaço junto com a listagem de pastas.

**Rota da API:** `GET /v2/space/{space_id}/list`

```go
func (s *ListsService) ListFolderless(ctx context.Context, spaceID string, opts *ListsListFolderlessOptions) (ListsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço cujas listas sem pasta serão listadas. |
| `opts.Archived` | `*bool` | Não | Define se a consulta deve retornar listas arquivadas em vez de ativas. |

**Retorno:** `(ListsListResponse, *Response, error)`. A coleção de listas sem pasta pertencentes ao espaço informado, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Lists` | `[]List` | Listas retornadas para o escopo consultado. |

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
res, _, err := client.Lists.ListFolderless(ctx, "3216549", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Lists))
```

### Lists.Members

Lista todas as pessoas que têm permissão de acesso a uma lista específica.

**Quando usar:** Use para conferir quem pode visualizar ou receber tarefas atribuídas dentro daquela lista.

**Rota da API:** `GET /v2/list/{list_id}/member`

```go
func (s *ListsService) Members(ctx context.Context, listID string) (MembersResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista cujos membros serão consultados. |

**Retorno:** `(MembersResponse, *Response, error)`. A coleção de membros com acesso à lista, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Members` | `[]Member` | Lista de membros com acesso ao recurso consultado. |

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
res, _, err := client.Lists.Members(ctx, "90120045")
if err != nil {
	return err
}
fmt.Println(len(res.Members))
```

### Lists.RemoveTask

Remove o vínculo de uma tarefa com uma lista adicional, mantendo a tarefa na lista principal. A remoção do vínculo não é repetida automaticamente em falhas de rede.

**Quando usar:** Use quando uma tarefa compartilhada entre várias listas não precisar mais aparecer em uma lista secundária.

**Rota da API:** `DELETE /v2/list/{list_id}/task/{task_id}`

```go
func (s *ListsService) RemoveTask(ctx context.Context, listID string, taskID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista adicional da qual a tarefa será desvinculada. |
| `taskID` | `string` | Sim | Identificador da tarefa a ser removida dessa lista. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a retirada da tarefa da lista.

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
resp, err := client.Lists.RemoveTask(ctx, "90120045", "86a1b2c3d")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Lists.Update

Atualiza nome, descrição, prazo, prioridade, responsável ou cor de uma lista existente.

**Quando usar:** Use para renomear uma sprint, ajustar a descrição da lista ou limpar a cor associada a ela.

**Rota da API:** `PUT /v2/list/{list_id}`

```go
func (s *ListsService) Update(ctx context.Context, listID string, req ListsUpdateRequest) (List, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista que será atualizada. |
| `req.Name` | `string` | Não | Novo nome da lista. |
| `req.Content` | `*string` | Não | Nova descrição em texto simples da lista. |
| `req.MarkdownContent` | `*string` | Não | Nova descrição formatada em Markdown para a lista. |
| `req.DueDate` | `*EpochMillis` | Não | Novo prazo final da lista em milissegundos. |
| `req.DueDateTime` | `*bool` | Não | Indica se o prazo final inclui horário específico. |
| `req.Priority` | `*int64` | Não | Novo código numérico de prioridade da lista. |
| `req.Assignee` | `*string` | Não | Identificador do responsável atribuído à lista. |
| `req.Status` | `*string` | Não | Cor do selo de status da própria lista, distinta dos status das tarefas. |
| `req.UnsetStatus` | `*bool` | Não | Remove a cor de status da lista quando verdadeiro. |

**Retorno:** `(List, *Response, error)`. A lista atualizada com os novos atributos, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da lista. |
| `Name` | `string` | Nome exibido da lista. |
| `Orderindex` | `OrderIndex` | Posição de ordenação da lista na exibição. |
| `Content` | `string` | Descrição textual da lista. |
| `Status` | `*Status` | Selo de status próprio da lista, quando configurado. |
| `Priority` | `*Priority` | Selo de prioridade atribuído à lista, quando existir. |
| `Assignee` | `*User` | Usuário responsável pela lista, quando definido. |
| `TaskCount` | `FlexInt` | Quantidade de tarefas presentes na lista. |
| `DueDate` | `EpochMillis` | Prazo final da lista em milissegundos. |
| `DueDateTime` | `*bool` | Indica se o prazo final inclui um horário específico. |
| `StartDate` | `EpochMillis` | Data de início da lista em milissegundos. |
| `StartDateTime` | `*bool` | Indica se a data de início inclui um horário específico. |
| `Folder` | `FolderRef` | Referência resumida à pasta pai da lista. |
| `Space` | `SpaceRef` | Referência resumida ao espaço pai da lista. |
| `InboundAddress` | `string` | Endereço de e-mail para criação automática de tarefas na lista, se habilitado. |
| `Archived` | `bool` | Indica se a lista está arquivada. |
| `Deleted` | `bool` | Indica se a lista foi excluída. |
| `OverrideStatuses` | `bool` | Indica se a lista usa status próprios em vez dos herdados da pasta ou do espaço. |
| `Statuses` | `[]Status` | Status de fluxo de trabalho configurados na lista. |
| `PermissionLevel` | `string` | Nível de permissão do usuário autenticado sobre a lista. |
| `StatusGroup` | `StringID` | Identificador do grupo de status em listas criadas a partir de modelos. |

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
list, _, err := client.Lists.Update(ctx, "90120045", clickup.ListsUpdateRequest{
	Name: "Sprint 14 revisada",
})
if err != nil {
	return err
}
fmt.Println(list.ID, list.Name)
```

