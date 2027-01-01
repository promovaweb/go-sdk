# Tasks (ClickUp SDK para Go)

Cria, consulta, busca, atualiza, mescla, vincula dependências e remove tarefas no ClickUp.

### Tasks.AddDependency

Registra uma relação de dependência entre duas tarefas, indicando que uma aguarda a outra ou impede sua conclusão.

**Quando usar:** Utilize ao montar cronogramas ou encadear entregas que só podem avançar após uma etapa anterior.

**Rota da API:** `POST /v2/task/{task_id}/dependency`

```go
func (s *TasksService) AddDependency(ctx context.Context, taskID string, req TasksAddDependencyRequest, opts *TasksAddDependencyOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa principal na qual a dependência será registrada. |
| `req.DependsOn` | `*string` | Não | Identificador da tarefa que precisa ser concluída antes da tarefa alvo. |
| `req.DependencyOf` | `*string` | Não | Identificador da tarefa que passará a depender da tarefa alvo. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(*Response, error)`. Retorna os metadados da resposta HTTP confirmando o vínculo de dependência criado.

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
dependsOn := "86abc0001"
resp, err := client.Tasks.AddDependency(ctx, "86abc1234", clickup.TasksAddDependencyRequest{
	DependsOn: &dependsOn,
}, nil)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Tasks.AddLink

Cria um vínculo simples de referência cruzada entre duas tarefas sem impor trava de execução.

**Quando usar:** Útil para conectar tarefas relacionadas, como um chamado de suporte e o card de correção técnica correspondente.

**Rota da API:** `POST /v2/task/{task_id}/link/{links_to}`

```go
func (s *TasksService) AddLink(ctx context.Context, taskID string, linksTo string, opts *TasksAddLinkOptions) (TaskResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa de origem que receberá o vínculo. |
| `linksTo` | `string` | Sim | Identificador da tarefa de destino que será conectada. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(TaskResponse, *Response, error)`. Retorna a tarefa atualizada com a lista de vínculos registrados, acompanhada da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Task` | `Task` | Dados completos da tarefa após a alteração. |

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
res, _, err := client.Tasks.AddLink(ctx, "86abc1234", "86abc5678", nil)
if err != nil {
	return err
}
fmt.Println(res.Task.ID, res.Task.Name)
```

### Tasks.All

Percorre automaticamente todas as páginas de tarefas de uma lista, entregando cada tarefa em sequência sem precisar controlar paginação manual.

**Quando usar:** Prefira esta opção quando precisar processar ou exportar todas as tarefas de uma lista que pode ultrapassar uma única página de resultados.

**Rota da API:** Método iterador do cliente que dispara várias chamadas paginadas de listagem de tarefas da lista até alcançar a última página.

```go
func (s *TasksService) All(ctx context.Context, listID string, opts *TasksListOptions) iter.Seq2[Task, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista cujas tarefas serão percorridas integralmente. |
| `opts.Archived` | `*bool` | Não | Quando verdadeiro, consulta tarefas arquivadas em vez de ativas. |
| `opts.IncludeMarkdownDescription` | `*bool` | Não | Quando verdadeiro, inclui a descrição em Markdown de cada tarefa. |
| `opts.Page` | `*int64` | Não | Número da página desejada na paginação de resultados. |
| `opts.OrderBy` | `string` | Não | Campo pelo qual a listagem de tarefas deve ser ordenada. |
| `opts.Reverse` | `*bool` | Não | Quando verdadeiro, inverte a direção da ordenação escolhida. |
| `opts.Subtasks` | `*bool` | Não | Quando verdadeiro, retorna também as subtarefas. |
| `opts.Statuses` | `[]string` | Não | Nomes de status permitidos na listagem. |
| `opts.IncludeClosed` | `*bool` | Não | Quando verdadeiro, mantém tarefas encerradas na listagem. |
| `opts.IncludeTIML` | `*bool` | Não | Quando verdadeiro, inclui tarefas associadas à lista pelo recurso de múltiplas listas. |
| `opts.Assignees` | `[]string` | Não | Identificadores de responsáveis usados para filtrar as tarefas. |
| `opts.Watchers` | `[]string` | Não | Identificadores de observadores usados para filtrar as tarefas. |
| `opts.Tags` | `[]string` | Não | Nomes de etiquetas usadas para filtrar as tarefas. |
| `opts.DueDateGt` | `*int64` | Não | Filtra tarefas com prazo posterior a este instante em milissegundos. |
| `opts.DueDateLt` | `*int64` | Não | Filtra tarefas com prazo anterior a este instante em milissegundos. |
| `opts.DateCreatedGt` | `*int64` | Não | Filtra tarefas criadas após este instante em milissegundos. |
| `opts.DateCreatedLt` | `*int64` | Não | Filtra tarefas criadas antes deste instante em milissegundos. |
| `opts.DateUpdatedGt` | `*int64` | Não | Filtra tarefas modificadas após este instante em milissegundos. |
| `opts.DateUpdatedLt` | `*int64` | Não | Filtra tarefas modificadas antes deste instante em milissegundos. |
| `opts.DateDoneGt` | `*int64` | Não | Filtra tarefas concluídas após este instante em milissegundos. |
| `opts.DateDoneLt` | `*int64` | Não | Filtra tarefas concluídas antes deste instante em milissegundos. |
| `opts.CustomFields.FieldID` | `string` | Não | Identificador do campo personalizado usado na filtragem. |
| `opts.CustomFields.Operator` | `string` | Não | Operador de comparação aplicado ao valor do campo, como igualdade, intervalo ou presença. |
| `opts.CustomFields.Value` | `any` | Não | Valor de referência comparado pelo operador, quando exigido. |
| `opts.CustomField` | `[]string` | Não | Expressões brutas de filtro por campo personalizado passadas na consulta. |
| `opts.CustomItems` | `[]string` | Não | Identificadores de tipos personalizados de tarefa a considerar. |

**Retorno:** `iter.Seq2[Task, error]`. Retorna um iterador que produz cada tarefa encontrada acompanhada de eventual erro de rede ou decodificação.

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
includeClosed := false
for task, err := range client.Tasks.All(ctx, "90150012", &clickup.TasksListOptions{
	IncludeClosed: &includeClosed,
}) {
	if err != nil {
		return err
	}
	fmt.Println(task.ID, task.Name)
}
```

### Tasks.AllFiltered

Percorre automaticamente todas as páginas de tarefas filtradas de um workspace inteiro, combinando filtros por espaço, lista, responsável, etiqueta ou prazo.

**Quando usar:** Recomendado para relatórios consolidados ou sincronizações amplas que cruzam múltiplas listas do mesmo workspace.

**Rota da API:** Método iterador do cliente que executa sucessivas consultas paginadas de tarefas filtradas no workspace até receber uma página vazia.

```go
func (s *TasksService) AllFiltered(ctx context.Context, workspaceID string, opts *TasksListFilteredOptions) iter.Seq2[Task, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.Page` | `*int64` | Não | Número da página de resultados solicitada, iniciando em zero. |
| `opts.OrderBy` | `string` | Não | Critério de ordenação dos resultados, como data de criação ou prazo. |
| `opts.Reverse` | `*bool` | Não | Quando verdadeiro, inverte a ordem de exibição dos resultados. |
| `opts.Subtasks` | `*bool` | Não | Quando verdadeiro, inclui subtarefas além das tarefas principais. |
| `opts.SpaceIDs` | `[]string` | Não | Identificadores dos espaços incluídos no escopo da busca. |
| `opts.ProjectIDs` | `[]string` | Não | Identificadores das pastas usadas para restringir a consulta. |
| `opts.ListIDs` | `[]string` | Não | Identificadores das listas das quais as tarefas devem ser buscadas. |
| `opts.Statuses` | `[]string` | Não | Nomes de status usados para filtrar as tarefas retornadas. |
| `opts.IncludeClosed` | `*bool` | Não | Quando verdadeiro, inclui tarefas encerradas nos resultados. |
| `opts.Assignees` | `[]string` | Não | Identificadores de usuários para restringir a busca aos responsáveis informados. |
| `opts.Tags` | `[]string` | Não | Nomes de etiquetas exigidos nas tarefas retornadas. |
| `opts.DueDateGt` | `*int64` | Não | Filtra tarefas com prazo posterior a este instante em milissegundos. |
| `opts.DueDateLt` | `*int64` | Não | Filtra tarefas com prazo anterior a este instante em milissegundos. |
| `opts.DateCreatedGt` | `*int64` | Não | Filtra tarefas criadas após este instante em milissegundos. |
| `opts.DateCreatedLt` | `*int64` | Não | Filtra tarefas criadas antes deste instante em milissegundos. |
| `opts.DateUpdatedGt` | `*int64` | Não | Filtra tarefas modificadas após este instante em milissegundos. |
| `opts.DateUpdatedLt` | `*int64` | Não | Filtra tarefas modificadas antes deste instante em milissegundos. |
| `opts.DateDoneGt` | `*int64` | Não | Filtra tarefas concluídas após este instante em milissegundos. |
| `opts.DateDoneLt` | `*int64` | Não | Filtra tarefas concluídas antes deste instante em milissegundos. |
| `opts.CustomFields.FieldID` | `string` | Não | Identificador do campo personalizado usado na filtragem. |
| `opts.CustomFields.Operator` | `string` | Não | Operador de comparação aplicado ao valor do campo, como igualdade, intervalo ou presença. |
| `opts.CustomFields.Value` | `any` | Não | Valor de referência comparado pelo operador, quando exigido. |
| `opts.Parent` | `string` | Não | Identificador de uma tarefa pai para listar somente suas subtarefas. |
| `opts.IncludeMarkdownDescription` | `*bool` | Não | Quando verdadeiro, retorna a descrição em Markdown para cada tarefa. |
| `opts.CustomItems` | `[]string` | Não | Identificadores de tipos personalizados de tarefa a incluir nos resultados. |

**Retorno:** `iter.Seq2[Task, error]`. Retorna um iterador que entrega cada tarefa correspondente aos filtros aplicados junto com eventual erro.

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
for task, err := range client.Tasks.AllFiltered(ctx, "9010001", &clickup.TasksListFilteredOptions{
	Statuses: []string{"em andamento"},
}) {
	if err != nil {
		return err
	}
	fmt.Println(task.ID, task.Name)
}
```

### Tasks.BulkTimeInStatus

Consulta de uma só vez quanto tempo um conjunto de tarefas permaneceu em cada status ao longo do seu ciclo de vida.

**Quando usar:** Indicado para painéis de vazão, cálculo de tempo médio por etapa e análise de pontos lentos em lotes de tarefas.

**Rota da API:** `GET /v2/task/bulk_time_in_status/task_ids`

```go
func (s *TasksService) BulkTimeInStatus(ctx context.Context, opts *TasksBulkTimeInStatusOptions) (TasksBulkTimeInStatusResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |
| `opts.TaskIDs` | `string` | Não | Identificadores das tarefas consultadas, informados como texto na consulta. |

**Retorno:** `(TasksBulkTimeInStatusResponse, *Response, error)`. Retorna o resumo de tempo no status atual e o histórico por status para as tarefas consultadas, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Field27075wz` | `TasksBulkTimeInStatusResponseField27075wz` | Detalhamento de tempo em status correspondente ao primeiro identificador de tarefa exemplificado no esquema da API. |
| `Field20bbn28` | `TasksBulkTimeInStatusResponseField27075wz` | Detalhamento de tempo em status correspondente ao segundo identificador de tarefa exemplificado no esquema da API. |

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
res, _, err := client.Tasks.BulkTimeInStatus(ctx, &clickup.TasksBulkTimeInStatusOptions{
	TaskIDs: "86abc1234,86abc5678",
})
if err != nil {
	return err
}
fmt.Println(res.Field27075wz.CurrentStatus.Status)
```

### Tasks.Create

Cria uma nova tarefa dentro de uma lista, permitindo definir título, descrição, responsáveis, prazo, prioridade e campos personalizados. Responsáveis e observadores são notificados, e ativar a opção de aviso geral notifica também quem criou a tarefa.

**Quando usar:** Use sempre que uma automação, formulário externo ou integração precisar abrir uma nova demanda diretamente no quadro da equipe.

**Rota da API:** `POST /v2/list/{list_id}/task`

```go
func (s *TasksService) Create(ctx context.Context, listID string, req TasksCreateRequest) (Task, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista onde a nova tarefa será criada. |
| `req.Name` | `string` | Não | Título da nova tarefa. |
| `req.Description` | `*string` | Não | Texto descritivo inicial da tarefa. |
| `req.Assignees` | `[]int64` | Não | Identificadores numéricos dos usuários atribuídos à nova tarefa. |
| `req.Archived` | `*bool` | Não | Define se a tarefa já deve nascer arquivada. |
| `req.GroupAssignees` | `[]string` | Não | Identificadores dos grupos de usuários atribuídos à tarefa. |
| `req.Tags` | `[]string` | Não | Nomes das etiquetas aplicadas na criação da tarefa. |
| `req.Status` | `*string` | Não | Nome do status inicial atribuído à tarefa. |
| `req.Priority` | `*int64` | Não | Código numérico de prioridade da tarefa. |
| `req.DueDate` | `*EpochMillis` | Não | Prazo final da tarefa em milissegundos. |
| `req.DueDateTime` | `*bool` | Não | Indica se o prazo final considera hora e minuto específicos. |
| `req.TimeEstimate` | `*int64` | Não | Estimativa de duração da tarefa em milissegundos. |
| `req.StartDate` | `*EpochMillis` | Não | Data de início da tarefa em milissegundos. |
| `req.StartDateTime` | `*bool` | Não | Indica se a data de início considera horário específico. |
| `req.Points` | `*float64` | Não | Quantidade de pontos de sprint estimados para a tarefa. |
| `req.NotifyAll` | `*bool` | Não | Quando verdadeiro, notifica também o criador da tarefa além dos responsáveis e observadores. |
| `req.Parent` | `*string` | Não | Identificador de uma tarefa existente para criar o novo item como subtarefa. |
| `req.MarkdownContent` | `*string` | Não | Descrição formatada em Markdown, que tem precedência quando enviada junto com o texto simples. |
| `req.LinksTo` | `*string` | Não | Identificador de uma tarefa existente para criar imediatamente um vínculo de dependência. |
| `req.CheckRequiredCustomFields` | `*bool` | Não | Quando verdadeiro, exige o preenchimento dos campos personalizados obrigatórios da lista ao criar a tarefa. |
| `req.CustomFields.ID` | `*StringID` | Não | Identificador do campo personalizado na lista. |
| `req.CustomFields.Value` | `any` | Não | Valor atribuído ao campo, cujo formato varia conforme o tipo do campo personalizado. |
| `req.CustomFields.ValueOptions.Time` | `*bool` | Não | Indica se um campo de data deve armazenar também o horário informado. |
| `req.CustomItemID` | `*float64` | Não | Identificador numérico do tipo personalizado da tarefa, sendo zero o padrão para tarefa comum. |

**Retorno:** `(Task, *Response, error)`. Retorna a tarefa criada com identificador gerado, status inicial e demais campos gravados, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da tarefa no ClickUp. |
| `CustomID` | `string` | Código personalizado da tarefa, como um prefixo de projeto seguido de número, quando habilitado. |
| `CustomItemID` | `*FlexInt` | Identificador do tipo personalizado de tarefa, sendo zero ou nulo para tarefas padrão. |
| `Name` | `string` | Título exibido da tarefa. |
| `TextContent` | `string` | Descrição da tarefa em texto puro, sem formatação. |
| `Description` | `string` | Conteúdo descritivo da tarefa em texto simples ou formatado. |
| `MarkdownDescription` | `string` | Descrição da tarefa em formato Markdown, preenchida quando solicitada na consulta. |
| `Status` | `Status` | Estágio atual da tarefa no fluxo de trabalho. |
| `Orderindex` | `OrderIndex` | Posição de ordenação da tarefa dentro da sua lista. |
| `DateCreated` | `EpochMillis` | Instante em milissegundos em que a tarefa foi criada. |
| `DateUpdated` | `EpochMillis` | Instante em milissegundos da última modificação registrada na tarefa. |
| `DateClosed` | `EpochMillis` | Instante em milissegundos em que a tarefa foi encerrada. |
| `DateDone` | `EpochMillis` | Instante em milissegundos em que a tarefa foi marcada como concluída. |
| `Archived` | `bool` | Indica se a tarefa está arquivada. |
| `Creator` | `User` | Usuário que criou a tarefa originalmente. |
| `Assignees` | `[]User` | Usuários atribuídos como responsáveis pela execução da tarefa. |
| `GroupAssignees` | `[]UserGroup` | Grupos de usuários atribuídos como responsáveis pela tarefa. |
| `Watchers` | `[]User` | Usuários que acompanham as atualizações da tarefa. |
| `Checklists` | `[]Checklist` | Listas de verificação vinculadas à tarefa. |
| `Tags` | `[]Tag` | Etiquetas aplicadas à tarefa para categorização. |
| `Parent` | `StringID` | Identificador da tarefa superior quando este item é uma subtarefa. |
| `TopLevelParent` | `StringID` | Identificador da tarefa raiz no topo da hierarquia, útil para subtarefas aninhadas. |
| `Priority` | `*Priority` | Nível de prioridade definido para a tarefa, ou nulo quando não configurado. |
| `DueDate` | `EpochMillis` | Prazo de entrega da tarefa em milissegundos. |
| `DueDateTime` | `*bool` | Indica se o prazo de entrega inclui um horário específico além da data. |
| `StartDate` | `EpochMillis` | Data prevista de início da tarefa em milissegundos. |
| `StartDateTime` | `*bool` | Indica se a data de início inclui um horário específico. |
| `Points` | `*float64` | Estimativa de pontos de sprint atribuída à tarefa. |
| `TimeEstimate` | `FlexInt` | Duração estimada para concluir a tarefa, em milissegundos. |
| `TimeSpent` | `FlexInt` | Tempo total já registrado na tarefa, em milissegundos. |
| `CustomFields` | `[]CustomField` | Campos personalizados e respectivos valores preenchidos na tarefa. |
| `Dependencies` | `[]TaskDependency` | Relações de dependência que indicam o que bloqueia ou aguarda esta tarefa. |
| `LinkedTasks` | `[]TaskLink` | Vínculos bidirecionais estabelecidos com outras tarefas relacionadas. |
| `Locations` | `[]ListRef` | Listas adicionais nas quais a tarefa também aparece quando está em múltiplas listas. |
| `TeamID` | `StringID` | Identificador do espaço de trabalho proprietário da tarefa. |
| `URL` | `string` | Link direto para abrir a tarefa na interface web do ClickUp. |
| `Sharing` | `*TaskSharing` | Configurações de compartilhamento público da tarefa. |
| `PermissionLevel` | `string` | Nível de permissão do usuário autenticado sobre a tarefa. |
| `List` | `ListRef` | Referência à lista principal à qual a tarefa pertence. |
| `Project` | `FolderRef` | Referência à pasta superior da tarefa mantida por compatibilidade com a nomenclatura anterior da API. |
| `Folder` | `FolderRef` | Referência à pasta onde a tarefa está organizada. |
| `Space` | `SpaceRef` | Referência ao espaço onde a tarefa reside. |
| `Subtasks` | `[]Task` | Subtarefas aninhadas, retornadas quando a consulta solicita a inclusão de subtarefas. |
| `Attachments` | `[]Attachment` | Arquivos anexados diretamente à tarefa. |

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
desc := "Revisar cláusulas do contrato anual"
notify := true
task, _, err := client.Tasks.Create(ctx, "90150012", clickup.TasksCreateRequest{
	Name:        "Revisar contrato com cliente",
	Description: &desc,
	NotifyAll:   &notify,
})
if err != nil {
	return err
}
fmt.Println(task.ID, task.Name)
```

### Tasks.CreateFromTemplate

Cria uma nova tarefa em uma lista herdando estrutura, subtarefas, checklists e configurações de um modelo salvo no workspace.

**Quando usar:** Ideal para processos repetitivos, como integração de clientes ou publicação semanal, garantindo o mesmo roteiro em cada execução.

**Rota da API:** `POST /v2/list/{list_id}/taskTemplate/{template_id}`

```go
func (s *TasksService) CreateFromTemplate(ctx context.Context, listID string, templateID string, req FoldersUpdateRequest) (Task, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista de destino onde a tarefa será criada. |
| `templateID` | `string` | Sim | Identificador do modelo de tarefa que servirá de base. |
| `req.Name` | `string` | Não | Novo nome atribuído à pasta. |

**Retorno:** `(Task, *Response, error)`. Retorna a tarefa gerada a partir do modelo com seu novo identificador e nome atribuído, acompanhada da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da tarefa no ClickUp. |
| `CustomID` | `string` | Código personalizado da tarefa, como um prefixo de projeto seguido de número, quando habilitado. |
| `CustomItemID` | `*FlexInt` | Identificador do tipo personalizado de tarefa, sendo zero ou nulo para tarefas padrão. |
| `Name` | `string` | Título exibido da tarefa. |
| `TextContent` | `string` | Descrição da tarefa em texto puro, sem formatação. |
| `Description` | `string` | Conteúdo descritivo da tarefa em texto simples ou formatado. |
| `MarkdownDescription` | `string` | Descrição da tarefa em formato Markdown, preenchida quando solicitada na consulta. |
| `Status` | `Status` | Estágio atual da tarefa no fluxo de trabalho. |
| `Orderindex` | `OrderIndex` | Posição de ordenação da tarefa dentro da sua lista. |
| `DateCreated` | `EpochMillis` | Instante em milissegundos em que a tarefa foi criada. |
| `DateUpdated` | `EpochMillis` | Instante em milissegundos da última modificação registrada na tarefa. |
| `DateClosed` | `EpochMillis` | Instante em milissegundos em que a tarefa foi encerrada. |
| `DateDone` | `EpochMillis` | Instante em milissegundos em que a tarefa foi marcada como concluída. |
| `Archived` | `bool` | Indica se a tarefa está arquivada. |
| `Creator` | `User` | Usuário que criou a tarefa originalmente. |
| `Assignees` | `[]User` | Usuários atribuídos como responsáveis pela execução da tarefa. |
| `GroupAssignees` | `[]UserGroup` | Grupos de usuários atribuídos como responsáveis pela tarefa. |
| `Watchers` | `[]User` | Usuários que acompanham as atualizações da tarefa. |
| `Checklists` | `[]Checklist` | Listas de verificação vinculadas à tarefa. |
| `Tags` | `[]Tag` | Etiquetas aplicadas à tarefa para categorização. |
| `Parent` | `StringID` | Identificador da tarefa superior quando este item é uma subtarefa. |
| `TopLevelParent` | `StringID` | Identificador da tarefa raiz no topo da hierarquia, útil para subtarefas aninhadas. |
| `Priority` | `*Priority` | Nível de prioridade definido para a tarefa, ou nulo quando não configurado. |
| `DueDate` | `EpochMillis` | Prazo de entrega da tarefa em milissegundos. |
| `DueDateTime` | `*bool` | Indica se o prazo de entrega inclui um horário específico além da data. |
| `StartDate` | `EpochMillis` | Data prevista de início da tarefa em milissegundos. |
| `StartDateTime` | `*bool` | Indica se a data de início inclui um horário específico. |
| `Points` | `*float64` | Estimativa de pontos de sprint atribuída à tarefa. |
| `TimeEstimate` | `FlexInt` | Duração estimada para concluir a tarefa, em milissegundos. |
| `TimeSpent` | `FlexInt` | Tempo total já registrado na tarefa, em milissegundos. |
| `CustomFields` | `[]CustomField` | Campos personalizados e respectivos valores preenchidos na tarefa. |
| `Dependencies` | `[]TaskDependency` | Relações de dependência que indicam o que bloqueia ou aguarda esta tarefa. |
| `LinkedTasks` | `[]TaskLink` | Vínculos bidirecionais estabelecidos com outras tarefas relacionadas. |
| `Locations` | `[]ListRef` | Listas adicionais nas quais a tarefa também aparece quando está em múltiplas listas. |
| `TeamID` | `StringID` | Identificador do espaço de trabalho proprietário da tarefa. |
| `URL` | `string` | Link direto para abrir a tarefa na interface web do ClickUp. |
| `Sharing` | `*TaskSharing` | Configurações de compartilhamento público da tarefa. |
| `PermissionLevel` | `string` | Nível de permissão do usuário autenticado sobre a tarefa. |
| `List` | `ListRef` | Referência à lista principal à qual a tarefa pertence. |
| `Project` | `FolderRef` | Referência à pasta superior da tarefa mantida por compatibilidade com a nomenclatura anterior da API. |
| `Folder` | `FolderRef` | Referência à pasta onde a tarefa está organizada. |
| `Space` | `SpaceRef` | Referência ao espaço onde a tarefa reside. |
| `Subtasks` | `[]Task` | Subtarefas aninhadas, retornadas quando a consulta solicita a inclusão de subtarefas. |
| `Attachments` | `[]Attachment` | Arquivos anexados diretamente à tarefa. |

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
task, _, err := client.Tasks.CreateFromTemplate(ctx, "90150012", "t-861001", clickup.FoldersUpdateRequest{
	Name: "Onboarding - Empresa Exemplo",
})
if err != nil {
	return err
}
fmt.Println(task.ID, task.Name)
```

### Tasks.Delete

Exclui permanentemente uma tarefa do ClickUp. A remoção não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Utilize para remover registros criados por engano em testes ou limpar tarefas duplicadas que não devem permanecer no histórico.

**Rota da API:** `DELETE /v2/task/{task_id}`

```go
func (s *TasksService) Delete(ctx context.Context, taskID string, opts *TasksDeleteOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa que será excluída permanentemente. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(*Response, error)`. Retorna apenas os metadados da resposta HTTP confirmando a exclusão definitiva da tarefa.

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
resp, err := client.Tasks.Delete(ctx, "86abc1234", nil)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Tasks.DeleteDependency

Remove permanentemente uma relação de dependência entre duas tarefas. A operação não pode ser desfeita automaticamente e não é repetida em caso de erro.

**Quando usar:** Acione quando a ordem de execução mudar e uma tarefa não precisar mais aguardar ou impedir outra.

**Rota da API:** `DELETE /v2/task/{task_id}/dependency`

```go
func (s *TasksService) DeleteDependency(ctx context.Context, taskID string, opts *TasksDeleteDependencyOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa da qual a dependência será removida. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |
| `opts.DependsOn` | `string` | Não | Identificador da tarefa pré-requisito cujo vínculo será removido. |
| `opts.DependencyOf` | `string` | Não | Identificador da tarefa dependente cujo vínculo será removido. |

**Retorno:** `(*Response, error)`. Retorna os metadados da resposta HTTP confirmando que o vínculo de dependência foi desfeito.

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
resp, err := client.Tasks.DeleteDependency(ctx, "86abc1234", &clickup.TasksDeleteDependencyOptions{
	DependsOn: "86abc0001",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Tasks.DeleteLink

Desfaz permanentemente um vínculo de referência entre duas tarefas. A remoção não é repetida automaticamente em caso de falha.

**Quando usar:** Use quando duas tarefas tiverem sido conectadas por engano ou deixarem de ter relação operacional.

**Rota da API:** `DELETE /v2/task/{task_id}/link/{links_to}`

```go
func (s *TasksService) DeleteLink(ctx context.Context, taskID string, linksTo string, opts *TasksDeleteLinkOptions) (TaskResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa de origem cujo vínculo será retirado. |
| `linksTo` | `string` | Sim | Identificador da tarefa vinculada que será desconectada. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(TaskResponse, *Response, error)`. Retorna a tarefa atualizada sem o vínculo removido, junto com a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Task` | `Task` | Dados completos da tarefa após a alteração. |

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
res, _, err := client.Tasks.DeleteLink(ctx, "86abc1234", "86abc5678", nil)
if err != nil {
	return err
}
fmt.Println(res.Task.ID)
```

### Tasks.Get

Busca todos os detalhes de uma tarefa específica, podendo incluir subtarefas, descrição em Markdown e campos personalizados.

**Quando usar:** Essencial para inspecionar o estado atual de uma demanda antes de exibir informações ou aplicar atualizações parciais.

**Rota da API:** `GET /v2/task/{task_id}`

```go
func (s *TasksService) Get(ctx context.Context, taskID string, opts *TasksGetOptions) (Task, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa que será consultada. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |
| `opts.IncludeSubtasks` | `*bool` | Não | Quando verdadeiro, retorna também as subtarefas vinculadas. |
| `opts.IncludeMarkdownDescription` | `*bool` | Não | Quando verdadeiro, inclui a descrição da tarefa em formato Markdown na resposta. |
| `opts.CustomFields.FieldID` | `string` | Não | Identificador do campo personalizado usado na filtragem. |
| `opts.CustomFields.Operator` | `string` | Não | Operador de comparação aplicado ao valor do campo, como igualdade, intervalo ou presença. |
| `opts.CustomFields.Value` | `any` | Não | Valor de referência comparado pelo operador, quando exigido. |

**Retorno:** `(Task, *Response, error)`. Retorna o registro completo da tarefa com status, datas, responsáveis, descrição e metadados, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da tarefa no ClickUp. |
| `CustomID` | `string` | Código personalizado da tarefa, como um prefixo de projeto seguido de número, quando habilitado. |
| `CustomItemID` | `*FlexInt` | Identificador do tipo personalizado de tarefa, sendo zero ou nulo para tarefas padrão. |
| `Name` | `string` | Título exibido da tarefa. |
| `TextContent` | `string` | Descrição da tarefa em texto puro, sem formatação. |
| `Description` | `string` | Conteúdo descritivo da tarefa em texto simples ou formatado. |
| `MarkdownDescription` | `string` | Descrição da tarefa em formato Markdown, preenchida quando solicitada na consulta. |
| `Status` | `Status` | Estágio atual da tarefa no fluxo de trabalho. |
| `Orderindex` | `OrderIndex` | Posição de ordenação da tarefa dentro da sua lista. |
| `DateCreated` | `EpochMillis` | Instante em milissegundos em que a tarefa foi criada. |
| `DateUpdated` | `EpochMillis` | Instante em milissegundos da última modificação registrada na tarefa. |
| `DateClosed` | `EpochMillis` | Instante em milissegundos em que a tarefa foi encerrada. |
| `DateDone` | `EpochMillis` | Instante em milissegundos em que a tarefa foi marcada como concluída. |
| `Archived` | `bool` | Indica se a tarefa está arquivada. |
| `Creator` | `User` | Usuário que criou a tarefa originalmente. |
| `Assignees` | `[]User` | Usuários atribuídos como responsáveis pela execução da tarefa. |
| `GroupAssignees` | `[]UserGroup` | Grupos de usuários atribuídos como responsáveis pela tarefa. |
| `Watchers` | `[]User` | Usuários que acompanham as atualizações da tarefa. |
| `Checklists` | `[]Checklist` | Listas de verificação vinculadas à tarefa. |
| `Tags` | `[]Tag` | Etiquetas aplicadas à tarefa para categorização. |
| `Parent` | `StringID` | Identificador da tarefa superior quando este item é uma subtarefa. |
| `TopLevelParent` | `StringID` | Identificador da tarefa raiz no topo da hierarquia, útil para subtarefas aninhadas. |
| `Priority` | `*Priority` | Nível de prioridade definido para a tarefa, ou nulo quando não configurado. |
| `DueDate` | `EpochMillis` | Prazo de entrega da tarefa em milissegundos. |
| `DueDateTime` | `*bool` | Indica se o prazo de entrega inclui um horário específico além da data. |
| `StartDate` | `EpochMillis` | Data prevista de início da tarefa em milissegundos. |
| `StartDateTime` | `*bool` | Indica se a data de início inclui um horário específico. |
| `Points` | `*float64` | Estimativa de pontos de sprint atribuída à tarefa. |
| `TimeEstimate` | `FlexInt` | Duração estimada para concluir a tarefa, em milissegundos. |
| `TimeSpent` | `FlexInt` | Tempo total já registrado na tarefa, em milissegundos. |
| `CustomFields` | `[]CustomField` | Campos personalizados e respectivos valores preenchidos na tarefa. |
| `Dependencies` | `[]TaskDependency` | Relações de dependência que indicam o que bloqueia ou aguarda esta tarefa. |
| `LinkedTasks` | `[]TaskLink` | Vínculos bidirecionais estabelecidos com outras tarefas relacionadas. |
| `Locations` | `[]ListRef` | Listas adicionais nas quais a tarefa também aparece quando está em múltiplas listas. |
| `TeamID` | `StringID` | Identificador do espaço de trabalho proprietário da tarefa. |
| `URL` | `string` | Link direto para abrir a tarefa na interface web do ClickUp. |
| `Sharing` | `*TaskSharing` | Configurações de compartilhamento público da tarefa. |
| `PermissionLevel` | `string` | Nível de permissão do usuário autenticado sobre a tarefa. |
| `List` | `ListRef` | Referência à lista principal à qual a tarefa pertence. |
| `Project` | `FolderRef` | Referência à pasta superior da tarefa mantida por compatibilidade com a nomenclatura anterior da API. |
| `Folder` | `FolderRef` | Referência à pasta onde a tarefa está organizada. |
| `Space` | `SpaceRef` | Referência ao espaço onde a tarefa reside. |
| `Subtasks` | `[]Task` | Subtarefas aninhadas, retornadas quando a consulta solicita a inclusão de subtarefas. |
| `Attachments` | `[]Attachment` | Arquivos anexados diretamente à tarefa. |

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
includeSub := true
task, _, err := client.Tasks.Get(ctx, "86abc1234", &clickup.TasksGetOptions{
	IncludeSubtasks: &includeSub,
})
if err != nil {
	return err
}
fmt.Println(task.Name, task.Status.Status)
```

### Tasks.GroupWatchers

Lista os grupos de usuários que estão acompanhando uma tarefa como observadores, com suporte a paginação por cursor.

**Quando usar:** Útil para auditar quais equipes recebem alertas sobre mudanças em uma tarefa crítica.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/group_watchers`

```go
func (s *TasksService) GroupWatchers(ctx context.Context, workspaceID string, taskID string, opts *TasksGroupWatchersOptions) (TasksGroupWatchersResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `taskID` | `string` | Sim | Identificador da tarefa cujos grupos observadores serão consultados. |
| `opts.Cursor` | `string` | Não | Marcador de posição retornado pela página anterior para continuar a listagem. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de grupos retornados por página. |

**Retorno:** `(TasksGroupWatchersResponse, *Response, error)`. Retorna os grupos observadores com identificador, nome e apelido, o cursor da próxima página e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a próxima página de resultados. |
| `Data` | `[]TasksGroupWatchersResponseDataItem` | Relação de grupos observadores retornados nesta página. |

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
limit := int64(20)
res, _, err := client.Tasks.GroupWatchers(ctx, "9010001", "86abc1234", &clickup.TasksGroupWatchersOptions{
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### Tasks.List

Consulta uma página de tarefas pertencentes a uma lista específica, com filtros por status, responsáveis, etiquetas, datas e campos personalizados.

**Quando usar:** Use quando quiser controle explícito da paginação ou precisar carregar apenas um recorte imediato de uma lista.

**Rota da API:** `GET /v2/list/{list_id}/task`

```go
func (s *TasksService) List(ctx context.Context, listID string, opts *TasksListOptions) (TasksListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista de onde as tarefas serão buscadas. |
| `opts.Archived` | `*bool` | Não | Quando verdadeiro, consulta tarefas arquivadas em vez de ativas. |
| `opts.IncludeMarkdownDescription` | `*bool` | Não | Quando verdadeiro, inclui a descrição em Markdown de cada tarefa. |
| `opts.Page` | `*int64` | Não | Número da página desejada na paginação de resultados. |
| `opts.OrderBy` | `string` | Não | Campo pelo qual a listagem de tarefas deve ser ordenada. |
| `opts.Reverse` | `*bool` | Não | Quando verdadeiro, inverte a direção da ordenação escolhida. |
| `opts.Subtasks` | `*bool` | Não | Quando verdadeiro, retorna também as subtarefas. |
| `opts.Statuses` | `[]string` | Não | Nomes de status permitidos na listagem. |
| `opts.IncludeClosed` | `*bool` | Não | Quando verdadeiro, mantém tarefas encerradas na listagem. |
| `opts.IncludeTIML` | `*bool` | Não | Quando verdadeiro, inclui tarefas associadas à lista pelo recurso de múltiplas listas. |
| `opts.Assignees` | `[]string` | Não | Identificadores de responsáveis usados para filtrar as tarefas. |
| `opts.Watchers` | `[]string` | Não | Identificadores de observadores usados para filtrar as tarefas. |
| `opts.Tags` | `[]string` | Não | Nomes de etiquetas usadas para filtrar as tarefas. |
| `opts.DueDateGt` | `*int64` | Não | Filtra tarefas com prazo posterior a este instante em milissegundos. |
| `opts.DueDateLt` | `*int64` | Não | Filtra tarefas com prazo anterior a este instante em milissegundos. |
| `opts.DateCreatedGt` | `*int64` | Não | Filtra tarefas criadas após este instante em milissegundos. |
| `opts.DateCreatedLt` | `*int64` | Não | Filtra tarefas criadas antes deste instante em milissegundos. |
| `opts.DateUpdatedGt` | `*int64` | Não | Filtra tarefas modificadas após este instante em milissegundos. |
| `opts.DateUpdatedLt` | `*int64` | Não | Filtra tarefas modificadas antes deste instante em milissegundos. |
| `opts.DateDoneGt` | `*int64` | Não | Filtra tarefas concluídas após este instante em milissegundos. |
| `opts.DateDoneLt` | `*int64` | Não | Filtra tarefas concluídas antes deste instante em milissegundos. |
| `opts.CustomFields.FieldID` | `string` | Não | Identificador do campo personalizado usado na filtragem. |
| `opts.CustomFields.Operator` | `string` | Não | Operador de comparação aplicado ao valor do campo, como igualdade, intervalo ou presença. |
| `opts.CustomFields.Value` | `any` | Não | Valor de referência comparado pelo operador, quando exigido. |
| `opts.CustomField` | `[]string` | Não | Expressões brutas de filtro por campo personalizado passadas na consulta. |
| `opts.CustomItems` | `[]string` | Não | Identificadores de tipos personalizados de tarefa a considerar. |

**Retorno:** `(TasksListResponse, *Response, error)`. Retorna a lista de tarefas da página solicitada, um indicador informando se aquela é a última página e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Tasks` | `[]Task` | Conjunto de tarefas retornadas na página atual. |
| `LastPage` | `bool` | Indica se esta é a última página disponível para a consulta. |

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
page := int64(0)
res, _, err := client.Tasks.List(ctx, "90150012", &clickup.TasksListOptions{
	Page: &page,
})
if err != nil {
	return err
}
fmt.Println(len(res.Tasks), res.LastPage)
```

### Tasks.ListFiltered

Busca uma página de tarefas em todo o workspace aplicando filtros combinados por espaços, pastas, listas, responsáveis, status, etiquetas ou prazos.

**Quando usar:** Indicado para consultas sob demanda que cruzam várias listas sem carregar o workspace inteiro de uma vez.

**Rota da API:** `GET /v2/team/{team_Id}/task`

```go
func (s *TasksService) ListFiltered(ctx context.Context, workspaceID string, opts *TasksListFilteredOptions) (TasksListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.Page` | `*int64` | Não | Número da página de resultados solicitada, iniciando em zero. |
| `opts.OrderBy` | `string` | Não | Critério de ordenação dos resultados, como data de criação ou prazo. |
| `opts.Reverse` | `*bool` | Não | Quando verdadeiro, inverte a ordem de exibição dos resultados. |
| `opts.Subtasks` | `*bool` | Não | Quando verdadeiro, inclui subtarefas além das tarefas principais. |
| `opts.SpaceIDs` | `[]string` | Não | Identificadores dos espaços incluídos no escopo da busca. |
| `opts.ProjectIDs` | `[]string` | Não | Identificadores das pastas usadas para restringir a consulta. |
| `opts.ListIDs` | `[]string` | Não | Identificadores das listas das quais as tarefas devem ser buscadas. |
| `opts.Statuses` | `[]string` | Não | Nomes de status usados para filtrar as tarefas retornadas. |
| `opts.IncludeClosed` | `*bool` | Não | Quando verdadeiro, inclui tarefas encerradas nos resultados. |
| `opts.Assignees` | `[]string` | Não | Identificadores de usuários para restringir a busca aos responsáveis informados. |
| `opts.Tags` | `[]string` | Não | Nomes de etiquetas exigidos nas tarefas retornadas. |
| `opts.DueDateGt` | `*int64` | Não | Filtra tarefas com prazo posterior a este instante em milissegundos. |
| `opts.DueDateLt` | `*int64` | Não | Filtra tarefas com prazo anterior a este instante em milissegundos. |
| `opts.DateCreatedGt` | `*int64` | Não | Filtra tarefas criadas após este instante em milissegundos. |
| `opts.DateCreatedLt` | `*int64` | Não | Filtra tarefas criadas antes deste instante em milissegundos. |
| `opts.DateUpdatedGt` | `*int64` | Não | Filtra tarefas modificadas após este instante em milissegundos. |
| `opts.DateUpdatedLt` | `*int64` | Não | Filtra tarefas modificadas antes deste instante em milissegundos. |
| `opts.DateDoneGt` | `*int64` | Não | Filtra tarefas concluídas após este instante em milissegundos. |
| `opts.DateDoneLt` | `*int64` | Não | Filtra tarefas concluídas antes deste instante em milissegundos. |
| `opts.CustomFields.FieldID` | `string` | Não | Identificador do campo personalizado usado na filtragem. |
| `opts.CustomFields.Operator` | `string` | Não | Operador de comparação aplicado ao valor do campo, como igualdade, intervalo ou presença. |
| `opts.CustomFields.Value` | `any` | Não | Valor de referência comparado pelo operador, quando exigido. |
| `opts.Parent` | `string` | Não | Identificador de uma tarefa pai para listar somente suas subtarefas. |
| `opts.IncludeMarkdownDescription` | `*bool` | Não | Quando verdadeiro, retorna a descrição em Markdown para cada tarefa. |
| `opts.CustomItems` | `[]string` | Não | Identificadores de tipos personalizados de tarefa a incluir nos resultados. |

**Retorno:** `(TasksListResponse, *Response, error)`. Retorna as tarefas que atendem aos filtros na página pedida e os metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Tasks` | `[]Task` | Conjunto de tarefas retornadas na página atual. |
| `LastPage` | `bool` | Indica se esta é a última página disponível para a consulta. |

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
includeClosed := false
res, _, err := client.Tasks.ListFiltered(ctx, "9010001", &clickup.TasksListFilteredOptions{
	Statuses:      []string{"em andamento"},
	IncludeClosed: &includeClosed,
})
if err != nil {
	return err
}
fmt.Println(len(res.Tasks))
```

### Tasks.Lists

Retorna todas as listas às quais uma tarefa pertence, incluindo a lista principal e listas secundárias onde ela aparece.

**Quando usar:** Útil em workspaces que usam tarefas em múltiplas listas para saber exatamente em quais quadros o item está visível.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/lists`

```go
func (s *TasksService) Lists(ctx context.Context, workspaceID string, taskID string, opts *TasksListsOptions) (TasksListsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `taskID` | `string` | Sim | Identificador da tarefa cujas listas associadas serão consultadas. |
| `opts.Cursor` | `string` | Não | Marcador de continuação obtido na página anterior. |
| `opts.Limit` | `*int64` | Não | Número máximo de associações de lista retornadas por página. |

**Retorno:** `(TasksListsResponse, *Response, error)`. Retorna os identificadores e tipos das listas vinculadas à tarefa, o cursor da próxima página e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para avançar à próxima página de resultados. |
| `Data` | `[]TasksListsResponseDataItem` | Relação de listas às quais a tarefa está vinculada. |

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
res, _, err := client.Tasks.Lists(ctx, "9010001", "86abc1234", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### Tasks.Members

Lista todas as pessoas que têm acesso de leitura ou edição a uma tarefa específica.

**Quando usar:** Use para validar permissões ou descobrir quais usuários podem ser atribuídos e mencionados na tarefa.

**Rota da API:** `GET /v2/task/{task_id}/member`

```go
func (s *TasksService) Members(ctx context.Context, taskID string) (MembersResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa cujos membros com acesso serão listados. |

**Retorno:** `(MembersResponse, *Response, error)`. Retorna a lista de membros com acesso à tarefa, contendo nome de usuário, e-mail e identificador de cada pessoa, além da resposta HTTP.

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
res, _, err := client.Tasks.Members(ctx, "86abc1234")
if err != nil {
	return err
}
fmt.Println(len(res.Members))
```

### Tasks.Merge

Mescla uma ou mais tarefas de origem dentro de uma tarefa de destino, consolidando conteúdo e encerrando os registros mesclados. Essa ação é permanente, não pode ser desfeita e não é repetida automaticamente.

**Quando usar:** Aplique para unificar chamados duplicados ou demandas idênticas mantendo um único histórico centralizado.

**Rota da API:** `POST /v2/task/{task_id}/merge`

```go
func (s *TasksService) Merge(ctx context.Context, taskID string, req TasksMergeRequest) (Task, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa de destino que absorverá as demais tarefas. |
| `req.SourceTaskIDs` | `[]string` | Não | Identificadores das tarefas que serão incorporadas à tarefa de destino. |

**Retorno:** `(Task, *Response, error)`. Retorna a tarefa de destino atualizada após a mesclagem e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da tarefa no ClickUp. |
| `CustomID` | `string` | Código personalizado da tarefa, como um prefixo de projeto seguido de número, quando habilitado. |
| `CustomItemID` | `*FlexInt` | Identificador do tipo personalizado de tarefa, sendo zero ou nulo para tarefas padrão. |
| `Name` | `string` | Título exibido da tarefa. |
| `TextContent` | `string` | Descrição da tarefa em texto puro, sem formatação. |
| `Description` | `string` | Conteúdo descritivo da tarefa em texto simples ou formatado. |
| `MarkdownDescription` | `string` | Descrição da tarefa em formato Markdown, preenchida quando solicitada na consulta. |
| `Status` | `Status` | Estágio atual da tarefa no fluxo de trabalho. |
| `Orderindex` | `OrderIndex` | Posição de ordenação da tarefa dentro da sua lista. |
| `DateCreated` | `EpochMillis` | Instante em milissegundos em que a tarefa foi criada. |
| `DateUpdated` | `EpochMillis` | Instante em milissegundos da última modificação registrada na tarefa. |
| `DateClosed` | `EpochMillis` | Instante em milissegundos em que a tarefa foi encerrada. |
| `DateDone` | `EpochMillis` | Instante em milissegundos em que a tarefa foi marcada como concluída. |
| `Archived` | `bool` | Indica se a tarefa está arquivada. |
| `Creator` | `User` | Usuário que criou a tarefa originalmente. |
| `Assignees` | `[]User` | Usuários atribuídos como responsáveis pela execução da tarefa. |
| `GroupAssignees` | `[]UserGroup` | Grupos de usuários atribuídos como responsáveis pela tarefa. |
| `Watchers` | `[]User` | Usuários que acompanham as atualizações da tarefa. |
| `Checklists` | `[]Checklist` | Listas de verificação vinculadas à tarefa. |
| `Tags` | `[]Tag` | Etiquetas aplicadas à tarefa para categorização. |
| `Parent` | `StringID` | Identificador da tarefa superior quando este item é uma subtarefa. |
| `TopLevelParent` | `StringID` | Identificador da tarefa raiz no topo da hierarquia, útil para subtarefas aninhadas. |
| `Priority` | `*Priority` | Nível de prioridade definido para a tarefa, ou nulo quando não configurado. |
| `DueDate` | `EpochMillis` | Prazo de entrega da tarefa em milissegundos. |
| `DueDateTime` | `*bool` | Indica se o prazo de entrega inclui um horário específico além da data. |
| `StartDate` | `EpochMillis` | Data prevista de início da tarefa em milissegundos. |
| `StartDateTime` | `*bool` | Indica se a data de início inclui um horário específico. |
| `Points` | `*float64` | Estimativa de pontos de sprint atribuída à tarefa. |
| `TimeEstimate` | `FlexInt` | Duração estimada para concluir a tarefa, em milissegundos. |
| `TimeSpent` | `FlexInt` | Tempo total já registrado na tarefa, em milissegundos. |
| `CustomFields` | `[]CustomField` | Campos personalizados e respectivos valores preenchidos na tarefa. |
| `Dependencies` | `[]TaskDependency` | Relações de dependência que indicam o que bloqueia ou aguarda esta tarefa. |
| `LinkedTasks` | `[]TaskLink` | Vínculos bidirecionais estabelecidos com outras tarefas relacionadas. |
| `Locations` | `[]ListRef` | Listas adicionais nas quais a tarefa também aparece quando está em múltiplas listas. |
| `TeamID` | `StringID` | Identificador do espaço de trabalho proprietário da tarefa. |
| `URL` | `string` | Link direto para abrir a tarefa na interface web do ClickUp. |
| `Sharing` | `*TaskSharing` | Configurações de compartilhamento público da tarefa. |
| `PermissionLevel` | `string` | Nível de permissão do usuário autenticado sobre a tarefa. |
| `List` | `ListRef` | Referência à lista principal à qual a tarefa pertence. |
| `Project` | `FolderRef` | Referência à pasta superior da tarefa mantida por compatibilidade com a nomenclatura anterior da API. |
| `Folder` | `FolderRef` | Referência à pasta onde a tarefa está organizada. |
| `Space` | `SpaceRef` | Referência ao espaço onde a tarefa reside. |
| `Subtasks` | `[]Task` | Subtarefas aninhadas, retornadas quando a consulta solicita a inclusão de subtarefas. |
| `Attachments` | `[]Attachment` | Arquivos anexados diretamente à tarefa. |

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
task, _, err := client.Tasks.Merge(ctx, "86abc1234", clickup.TasksMergeRequest{
	SourceTaskIDs: []string{"86abc9991", "86abc9992"},
})
if err != nil {
	return err
}
fmt.Println(task.ID, task.Name)
```

### Tasks.Move

Transfere uma tarefa para uma nova lista principal, permitindo mapear status entre origem e destino e escolher se campos personalizados acompanham a mudança.

**Quando usar:** Use em passagens de bastão entre equipes, como mover uma oportunidade fechada da lista comercial para a lista de implantação.

**Rota da API:** `PUT /api/v3/workspaces/{workspace_id}/tasks/{task_id}/home_list/{list_id}`

```go
func (s *TasksService) Move(ctx context.Context, workspaceID string, taskID string, listID string, req TasksMoveRequest) (TasksMoveResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `taskID` | `string` | Sim | Identificador da tarefa que será transferida. |
| `listID` | `string` | Sim | Identificador da nova lista principal que receberá a tarefa. |
| `req.MoveCustomFields` | `*bool` | Não | Define se os campos personalizados da lista atual devem ser levados para a lista de destino. |
| `req.CustomFieldsToMove` | `[]string` | Não | Identificadores dos campos personalizados específicos a levar para a nova lista quando a movimentação de campos estiver ativa. |
| `req.StatusMappings.SourceStatus` | `*string` | Não | Nome do status existente na lista atual da tarefa, sem distinção entre maiúsculas e minúsculas. |
| `req.StatusMappings.DestinationStatus` | `*string` | Não | Nome do status correspondente na lista de destino, sem distinção entre maiúsculas e minúsculas. |

**Retorno:** `(TasksMoveResponse, *Response, error)`. Retorna a confirmação com o identificador da tarefa e o identificador da nova lista principal, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `TasksMoveResponseData` | Resumo da movimentação confirmada pelo ClickUp. |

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
moveFields := true
src := "pronto"
dst := "triagem"
res, _, err := client.Tasks.Move(ctx, "9010001", "86abc1234", "90150099", clickup.TasksMoveRequest{
	MoveCustomFields: &moveFields,
	StatusMappings: []clickup.TasksMoveRequestStatusMapping{
		{SourceStatus: &src, DestinationStatus: &dst},
	},
})
if err != nil {
	return err
}
fmt.Println(res.Data.TaskID, res.Data.NewListID)
```

### Tasks.PointEstimates

Consulta as estimativas de pontos de sprint de uma tarefa, detalhando o total geral e a distribuição por pessoa ou grupo.

**Quando usar:** Indicado para relatórios de capacidade da sprint e acompanhamento de carga distribuída entre os membros.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/point_estimates`

```go
func (s *TasksService) PointEstimates(ctx context.Context, workspaceID string, taskID string) (TasksPointEstimatesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `taskID` | `string` | Sim | Identificador da tarefa cujas estimativas de pontos serão consultadas. |

**Retorno:** `(TasksPointEstimatesResponse, *Response, error)`. Retorna o total de pontos estimado e os mapas de pontos por responsável e por grupo, acompanhados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `TasksPointEstimatesResponseData` | Detalhamento das estimativas de pontos da tarefa. |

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
res, _, err := client.Tasks.PointEstimates(ctx, "9010001", "86abc1234")
if err != nil {
	return err
}
fmt.Println(res.Data.TotalPointEstimate)
```

### Tasks.ReplaceTimeEstimatesByUser

Substitui completamente a distribuição de estimativas de tempo por usuário em uma tarefa, sobrescrevendo os valores anteriores.

**Quando usar:** Use quando quiser redefinir todo o orçamento de horas planejadas de uma tarefa de uma só vez a partir de uma planilha ou sistema externo.

**Rota da API:** `PUT /api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user`

```go
func (s *TasksService) ReplaceTimeEstimatesByUser(ctx context.Context, workspaceID string, taskID string, req []TasksReplaceTimeEstimatesByUserRequestItem) (TaskTimeEstimatesUpdateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `taskID` | `string` | Sim | Identificador da tarefa cujas estimativas de tempo serão substituídas. |
| `req.Assignee` | `StringID` | Não | Identificador do usuário responsável, ou indicação de tempo sem responsável atribuído. |
| `req.Time` | `int64` | Não | Duração estimada em milissegundos, expressa como número inteiro não negativo. |

**Retorno:** `(TaskTimeEstimatesUpdateResponse, *Response, error)`. Retorna o novo total de tempo estimado em milissegundos e o detalhamento atualizado por responsável, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `TaskTimeEstimatesUpdateData` | Dados consolidados das estimativas de tempo após a gravação. |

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
res, _, err := client.Tasks.ReplaceTimeEstimatesByUser(ctx, "9010001", "86abc1234", []clickup.TasksReplaceTimeEstimatesByUserRequestItem{
	{Assignee: "42001", Time: 7200000},
})
if err != nil {
	return err
}
fmt.Println(res.Data.TotalTimeEstimate)
```

### Tasks.Tags

Lista as etiquetas aplicadas em uma tarefa pela API v3, com suporte a paginação por cursor.

**Quando usar:** Útil para consultar rótulos de uma tarefa em integrações construídas sobre as rotas modernas da versão 3.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/tags`

```go
func (s *TasksService) Tags(ctx context.Context, workspaceID string, taskID string, opts *TasksTagsOptions) (TasksTagsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `taskID` | `string` | Sim | Identificador da tarefa cujas etiquetas serão consultadas. |
| `opts.Cursor` | `string` | Não | Marcador retornado na consulta anterior para buscar a página seguinte. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de etiquetas devolvidas por página. |

**Retorno:** `(TasksTagsResponse, *Response, error)`. Retorna as etiquetas vinculadas à tarefa com nome, cores e identificador do espaço, o cursor da próxima página e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a página seguinte. |
| `Data` | `[]TasksTagsResponseDataItem` | Etiquetas vinculadas à tarefa retornadas nesta página. |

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
limit := int64(25)
res, _, err := client.Tasks.Tags(ctx, "9010001", "86abc1234", &clickup.TasksTagsOptions{
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### Tasks.TimeEstimatesByUser

Recupera as estimativas de tempo de uma tarefa separadas por responsável e por grupo de usuários.

**Quando usar:** Consulte para verificar quantas horas foram planejadas para cada pessoa antes de rebalancear a equipe.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user`

```go
func (s *TasksService) TimeEstimatesByUser(ctx context.Context, workspaceID string, taskID string) (TaskTimeEstimatesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `taskID` | `string` | Sim | Identificador da tarefa cujas estimativas de tempo serão lidas. |

**Retorno:** `(TaskTimeEstimatesResponse, *Response, error)`. Retorna o tempo total estimado em milissegundos e as listas de estimativas por pessoa e por grupo, junto com a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `TaskTimeEstimatesData` | Detalhamento das estimativas de tempo da tarefa. |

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
res, _, err := client.Tasks.TimeEstimatesByUser(ctx, "9010001", "86abc1234")
if err != nil {
	return err
}
fmt.Println(res.Data.TotalTimeEstimate)
```

### Tasks.TimeInStatus

Mostra há quanto tempo uma tarefa está no status atual e o tempo acumulado em cada status anterior.

**Quando usar:** Ideal para monitorar acordos de nível de serviço e identificar demandas paradas há tempo demais em uma etapa.

**Rota da API:** `GET /v2/task/{task_id}/time_in_status`

```go
func (s *TasksService) TimeInStatus(ctx context.Context, taskID string, opts *TasksTimeInStatusOptions) (TaskTimeInStatus, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa cujo histórico de tempo por status será consultado. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(TaskTimeInStatus, *Response, error)`. Retorna o tempo gasto no status atual e o histórico completo de duração por status, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CurrentStatus` | `TimeInStatusEntry` | Registro do tempo acumulado no status em que a tarefa se encontra agora. |
| `StatusHistory` | `[]TimeInStatusEntry` | Histórico do tempo gasto em cada status pelos quais a tarefa já passou. |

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
res, _, err := client.Tasks.TimeInStatus(ctx, "86abc1234", nil)
if err != nil {
	return err
}
fmt.Println(res.CurrentStatus.Status, len(res.StatusHistory))
```

### Tasks.Update

Atualiza campos específicos de uma tarefa existente, como nome, descrição, status, prazo, prioridade, responsáveis, observadores ou arquivamento.

**Quando usar:** Aplique sempre que uma automação precisar avançar o status de uma entrega, alterar prazos ou ajustar responsáveis.

**Rota da API:** `PUT /v2/task/{task_id}`

```go
func (s *TasksService) Update(ctx context.Context, taskID string, req TasksUpdateRequest, opts *TasksUpdateOptions) (Task, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa que será modificada. |
| `req.CustomItemID` | `*float64` | Não | Novo identificador numérico do tipo personalizado da tarefa, sendo zero o tipo padrão. |
| `req.Name` | `*string` | Não | Novo título da tarefa. |
| `req.Description` | `*string` | Não | Nova descrição em texto simples; enviar um espaço em branco limpa o conteúdo atual. |
| `req.MarkdownContent` | `*string` | Não | Nova descrição em Markdown, com prioridade sobre o texto simples quando ambos são enviados. |
| `req.Status` | `*string` | Não | Novo nome de status para a tarefa. |
| `req.Priority` | `*int64` | Não | Novo código numérico de prioridade da tarefa. |
| `req.DueDate.Value` | `T` | Não | Valor efetivo armazenado quando o campo está preenchido e não nulo. |
| `req.DueDate.Set` | `bool` | Não | Indica que o campo foi informado e deve ser incluído na serialização. |
| `req.DueDate.Null` | `bool` | Não | Indica que o campo foi definido explicitamente como nulo. |
| `req.DueDateTime` | `*bool` | Não | Indica se o novo prazo final inclui horário específico. |
| `req.Parent` | `*string` | Não | Identificador de outra tarefa para mover esta subtarefa para um novo pai. |
| `req.TimeEstimate` | `*int64` | Não | Nova estimativa de duração da tarefa em milissegundos. |
| `req.StartDate.Value` | `T` | Não | Valor efetivo armazenado quando o campo está preenchido e não nulo. |
| `req.StartDate.Set` | `bool` | Não | Indica que o campo foi informado e deve ser incluído na serialização. |
| `req.StartDate.Null` | `bool` | Não | Indica que o campo foi definido explicitamente como nulo. |
| `req.StartDateTime` | `*bool` | Não | Indica se a nova data de início considera horário específico. |
| `req.Points` | `*float64` | Não | Nova pontuação de sprint atribuída à tarefa. |
| `req.Assignees.Add` | `[]int64` | Não | Identificadores numéricos dos usuários a adicionar. |
| `req.Assignees.Rem` | `[]int64` | Não | Identificadores numéricos dos usuários a remover. |
| `req.GroupAssignees.Add` | `[]string` | Não | Identificadores dos grupos de usuários a adicionar à tarefa. |
| `req.GroupAssignees.Rem` | `[]string` | Não | Identificadores dos grupos de usuários a remover da tarefa. |
| `req.Watchers.Add` | `[]int64` | Não | Identificadores numéricos dos usuários a adicionar. |
| `req.Watchers.Rem` | `[]int64` | Não | Identificadores numéricos dos usuários a remover. |
| `req.Archived` | `*bool` | Não | Define se a tarefa deve ser arquivada ou desarquivada. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(Task, *Response, error)`. Retorna a tarefa já atualizada com todos os valores persistidos e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da tarefa no ClickUp. |
| `CustomID` | `string` | Código personalizado da tarefa, como um prefixo de projeto seguido de número, quando habilitado. |
| `CustomItemID` | `*FlexInt` | Identificador do tipo personalizado de tarefa, sendo zero ou nulo para tarefas padrão. |
| `Name` | `string` | Título exibido da tarefa. |
| `TextContent` | `string` | Descrição da tarefa em texto puro, sem formatação. |
| `Description` | `string` | Conteúdo descritivo da tarefa em texto simples ou formatado. |
| `MarkdownDescription` | `string` | Descrição da tarefa em formato Markdown, preenchida quando solicitada na consulta. |
| `Status` | `Status` | Estágio atual da tarefa no fluxo de trabalho. |
| `Orderindex` | `OrderIndex` | Posição de ordenação da tarefa dentro da sua lista. |
| `DateCreated` | `EpochMillis` | Instante em milissegundos em que a tarefa foi criada. |
| `DateUpdated` | `EpochMillis` | Instante em milissegundos da última modificação registrada na tarefa. |
| `DateClosed` | `EpochMillis` | Instante em milissegundos em que a tarefa foi encerrada. |
| `DateDone` | `EpochMillis` | Instante em milissegundos em que a tarefa foi marcada como concluída. |
| `Archived` | `bool` | Indica se a tarefa está arquivada. |
| `Creator` | `User` | Usuário que criou a tarefa originalmente. |
| `Assignees` | `[]User` | Usuários atribuídos como responsáveis pela execução da tarefa. |
| `GroupAssignees` | `[]UserGroup` | Grupos de usuários atribuídos como responsáveis pela tarefa. |
| `Watchers` | `[]User` | Usuários que acompanham as atualizações da tarefa. |
| `Checklists` | `[]Checklist` | Listas de verificação vinculadas à tarefa. |
| `Tags` | `[]Tag` | Etiquetas aplicadas à tarefa para categorização. |
| `Parent` | `StringID` | Identificador da tarefa superior quando este item é uma subtarefa. |
| `TopLevelParent` | `StringID` | Identificador da tarefa raiz no topo da hierarquia, útil para subtarefas aninhadas. |
| `Priority` | `*Priority` | Nível de prioridade definido para a tarefa, ou nulo quando não configurado. |
| `DueDate` | `EpochMillis` | Prazo de entrega da tarefa em milissegundos. |
| `DueDateTime` | `*bool` | Indica se o prazo de entrega inclui um horário específico além da data. |
| `StartDate` | `EpochMillis` | Data prevista de início da tarefa em milissegundos. |
| `StartDateTime` | `*bool` | Indica se a data de início inclui um horário específico. |
| `Points` | `*float64` | Estimativa de pontos de sprint atribuída à tarefa. |
| `TimeEstimate` | `FlexInt` | Duração estimada para concluir a tarefa, em milissegundos. |
| `TimeSpent` | `FlexInt` | Tempo total já registrado na tarefa, em milissegundos. |
| `CustomFields` | `[]CustomField` | Campos personalizados e respectivos valores preenchidos na tarefa. |
| `Dependencies` | `[]TaskDependency` | Relações de dependência que indicam o que bloqueia ou aguarda esta tarefa. |
| `LinkedTasks` | `[]TaskLink` | Vínculos bidirecionais estabelecidos com outras tarefas relacionadas. |
| `Locations` | `[]ListRef` | Listas adicionais nas quais a tarefa também aparece quando está em múltiplas listas. |
| `TeamID` | `StringID` | Identificador do espaço de trabalho proprietário da tarefa. |
| `URL` | `string` | Link direto para abrir a tarefa na interface web do ClickUp. |
| `Sharing` | `*TaskSharing` | Configurações de compartilhamento público da tarefa. |
| `PermissionLevel` | `string` | Nível de permissão do usuário autenticado sobre a tarefa. |
| `List` | `ListRef` | Referência à lista principal à qual a tarefa pertence. |
| `Project` | `FolderRef` | Referência à pasta superior da tarefa mantida por compatibilidade com a nomenclatura anterior da API. |
| `Folder` | `FolderRef` | Referência à pasta onde a tarefa está organizada. |
| `Space` | `SpaceRef` | Referência ao espaço onde a tarefa reside. |
| `Subtasks` | `[]Task` | Subtarefas aninhadas, retornadas quando a consulta solicita a inclusão de subtarefas. |
| `Attachments` | `[]Attachment` | Arquivos anexados diretamente à tarefa. |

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
status := "em revisao"
priority := int64(2)
task, _, err := client.Tasks.Update(ctx, "86abc1234", clickup.TasksUpdateRequest{
	Status:   &status,
	Priority: &priority,
}, nil)
if err != nil {
	return err
}
fmt.Println(task.ID, task.Status.Status)
```

### Tasks.UpdateTimeEstimatesByUser

Atualiza parcialmente as estimativas de tempo por usuário de uma tarefa, alterando apenas os responsáveis enviados sem apagar os demais.

**Quando usar:** Prefira esta chamada quando precisar ajustar horas previstas de uma única pessoa mantendo intactas as estimativas do restante da equipe.

**Rota da API:** `PATCH /api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user`

```go
func (s *TasksService) UpdateTimeEstimatesByUser(ctx context.Context, workspaceID string, taskID string, req []TasksReplaceTimeEstimatesByUserRequestItem) (TaskTimeEstimatesUpdateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `taskID` | `string` | Sim | Identificador da tarefa cujas estimativas serão atualizadas parcialmente. |
| `req.Assignee` | `StringID` | Não | Identificador do usuário responsável, ou indicação de tempo sem responsável atribuído. |
| `req.Time` | `int64` | Não | Duração estimada em milissegundos, expressa como número inteiro não negativo. |

**Retorno:** `(TaskTimeEstimatesUpdateResponse, *Response, error)`. Retorna o total atualizado de tempo estimado e a lista de estimativas ajustadas, junto com a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `TaskTimeEstimatesUpdateData` | Dados consolidados das estimativas de tempo após a gravação. |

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
res, _, err := client.Tasks.UpdateTimeEstimatesByUser(ctx, "9010001", "86abc1234", []clickup.TasksReplaceTimeEstimatesByUserRequestItem{
	{Assignee: "42001", Time: 3600000},
})
if err != nil {
	return err
}
fmt.Println(res.Data.TotalTimeEstimate)
```

