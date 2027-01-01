# Views (ClickUp SDK para Go)

Cria, consulta, lista, atualiza, remove visualizações (Views) e lista tarefas exibidas nelas.

### Views.AllTasks

Percorre automaticamente todas as páginas de tarefas visíveis em uma visualização salva, respeitando filtros e ordenação configurados nela.

**Quando usar:** Use quando quiser processar todas as tarefas que aparecem em um quadro, lista ou calendário específico sem gerenciar páginas manualmente.

**Rota da API:** Método iterador do cliente que realiza sucessivas chamadas paginadas de leitura de tarefas da visualização até chegar à última página.

```go
func (s *ViewsService) AllTasks(ctx context.Context, viewID string, opts *ViewsTasksOptions) iter.Seq2[Task, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `viewID` | `string` | Sim | Identificador da visualização cujas tarefas serão percorridas. |
| `opts.Page` | `*int64` | Não | Número da página de tarefas solicitada. |

**Retorno:** `iter.Seq2[Task, error]`. Retorna um iterador que entrega cada tarefa visível na visualização acompanhada de eventual erro.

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
for task, err := range client.Views.AllTasks(ctx, "vw-901234", nil) {
	if err != nil {
		return err
	}
	fmt.Println(task.ID, task.Name)
}
```

### Views.CreateFolderView

Cria uma nova visualização personalizada no nível de uma pasta, como quadro, lista, calendário ou gráfico de Gantt.

**Quando usar:** Útil ao provisionar painéis padronizados automaticamente sempre que uma nova pasta de projeto é criada.

**Rota da API:** `POST /v2/folder/{folder_id}/view`

```go
func (s *ViewsService) CreateFolderView(ctx context.Context, folderID string, req ViewWriteRequest) (ViewResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta onde a visualização será criada. |
| `req.Name` | `string` | Não | Nome da visualização. |
| `req.Type` | `string` | Não | Formato da visualização, como lista, quadro, calendário ou Gantt. |
| `req.Parent.ID` | `StringID` | Não | Identificador do espaço de trabalho, espaço, pasta ou lista proprietário. |
| `req.Parent.Type` | `FlexInt` | Não | Código numérico do nível hierárquico, sendo 7 para espaço de trabalho, 4 para espaço, 5 para pasta e 6 para lista. |
| `req.Grouping.Field` | `string` | Não | Campo usado como base do agrupamento, como status, prioridade ou responsável. |
| `req.Grouping.Dir` | `FlexInt` | Não | Direção da ordenação dos grupos, sendo 1 crescente e -1 decrescente. |
| `req.Grouping.Collapsed` | `[]string` | Não | Identificadores dos grupos mantidos recolhidos na tela. |
| `req.Grouping.Ignore` | `bool` | Não | Indica se o agrupamento deve ser desconsiderado na exibição. |
| `req.Divide.Field` | `string` | Não | Nome do campo usado para separar as raias. |
| `req.Divide.Dir` | `FlexInt` | Não | Direção numérica de ordenação das raias. |
| `req.Divide.Collapsed` | `[]string` | Não | Identificadores das raias mantidas recolhidas. |
| `req.Sorting.Fields.Field` | `string` | Não | Nome do campo usado para ordenar as tarefas. |
| `req.Sorting.Fields.Dir` | `FlexInt` | Não | Direção da ordenação, sendo 1 crescente e -1 decrescente. |
| `req.Filters.Op` | `string` | Não | Combinador lógico que une as condições, como AND ou OR. |
| `req.Filters.Fields.Field` | `string` | Não | Nome do campo avaliado pela condição. |
| `req.Filters.Fields.Op` | `string` | Não | Operador lógico de comparação usado no filtro. |
| `req.Filters.Fields.Values` | `[]json.RawMessage` | Não | Valores de comparação em JSON bruto, variando conforme o tipo do campo filtrado. |
| `req.Filters.Search` | `string` | Não | Termo de busca textual aplicado diretamente na visualização. |
| `req.Filters.ShowClosed` | `bool` | Não | Indica se tarefas encerradas aparecem nos resultados filtrados. |
| `req.Columns.Fields.Field` | `string` | Não | Identificador do campo mostrado na coluna. |
| `req.Columns.Fields.Idx` | `FlexInt` | Não | Índice numérico que define a posição da coluna. |
| `req.Columns.Fields.Width` | `FlexInt` | Não | Largura da coluna em pixels. |
| `req.Columns.Fields.Hidden` | `bool` | Não | Indica se a coluna está oculta na exibição. |
| `req.Columns.Fields.Name` | `string` | Não | Título personalizado exibido no cabeçalho da coluna, quando configurado. |
| `req.TeamSidebar.Assignees` | `[]StringID` | Não | Identificadores dos responsáveis listados na barra lateral. |
| `req.TeamSidebar.AssignedComments` | `bool` | Não | Indica se comentários atribuídos são contabilizados na barra lateral. |
| `req.TeamSidebar.UnassignedTasks` | `bool` | Não | Indica se tarefas sem responsável aparecem na barra lateral. |
| `req.Settings.ShowTaskLocations` | `bool` | Não | Indica se a localização original de cada tarefa é exibida. |
| `req.Settings.ShowSubtasks` | `FlexInt` | Não | Modo de exibição de subtarefas, sendo 1 recolhidas, 2 expandidas e 3 separadas. |
| `req.Settings.ShowSubtaskParentNames` | `bool` | Não | Indica se o nome da tarefa pai aparece junto às subtarefas. |
| `req.Settings.ShowClosedSubtasks` | `bool` | Não | Indica se subtarefas já encerradas são exibidas. |
| `req.Settings.ShowAssignees` | `bool` | Não | Indica se os responsáveis aparecem nos cartões ou linhas da visualização. |
| `req.Settings.ShowImages` | `bool` | Não | Indica se imagens de capa são mostradas nas tarefas. |
| `req.Settings.CollapseEmptyColumns` | `*bool` | Não | Indica se colunas vazias são recolhidas automaticamente em quadros. |
| `req.Settings.MeComments` | `bool` | Não | Indica se o modo pessoal exibe comentários atribuídos ao usuário. |
| `req.Settings.MeSubtasks` | `bool` | Não | Indica se o modo pessoal considera subtarefas atribuídas ao usuário. |
| `req.Settings.MeChecklists` | `bool` | Não | Indica se o modo pessoal filtra itens de listas de verificação. |

**Retorno:** `(ViewResponse, *Response, error)`. Retorna a visualização criada com identificador, nome, tipo e configurações aplicadas, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `View` | `View` | Dados completos da visualização. |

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
res, _, err := client.Views.CreateFolderView(ctx, "9014001", clickup.ViewWriteRequest{
	Name: "Quadro da Sprint",
	Type: "board",
})
if err != nil {
	return err
}
fmt.Println(res.View.ID, res.View.Name)
```

### Views.CreateListView

Cria uma nova visualização personalizada vinculada a uma lista específica.

**Quando usar:** Indicado para adicionar visões dedicadas, como calendário de entregas ou quadro Kanban, ao estruturar uma nova lista.

**Rota da API:** `POST /v2/list/{list_id}/view`

```go
func (s *ViewsService) CreateListView(ctx context.Context, listID string, req ViewWriteRequest) (ViewResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista que receberá a nova visualização. |
| `req.Name` | `string` | Não | Nome da visualização. |
| `req.Type` | `string` | Não | Formato da visualização, como lista, quadro, calendário ou Gantt. |
| `req.Parent.ID` | `StringID` | Não | Identificador do espaço de trabalho, espaço, pasta ou lista proprietário. |
| `req.Parent.Type` | `FlexInt` | Não | Código numérico do nível hierárquico, sendo 7 para espaço de trabalho, 4 para espaço, 5 para pasta e 6 para lista. |
| `req.Grouping.Field` | `string` | Não | Campo usado como base do agrupamento, como status, prioridade ou responsável. |
| `req.Grouping.Dir` | `FlexInt` | Não | Direção da ordenação dos grupos, sendo 1 crescente e -1 decrescente. |
| `req.Grouping.Collapsed` | `[]string` | Não | Identificadores dos grupos mantidos recolhidos na tela. |
| `req.Grouping.Ignore` | `bool` | Não | Indica se o agrupamento deve ser desconsiderado na exibição. |
| `req.Divide.Field` | `string` | Não | Nome do campo usado para separar as raias. |
| `req.Divide.Dir` | `FlexInt` | Não | Direção numérica de ordenação das raias. |
| `req.Divide.Collapsed` | `[]string` | Não | Identificadores das raias mantidas recolhidas. |
| `req.Sorting.Fields.Field` | `string` | Não | Nome do campo usado para ordenar as tarefas. |
| `req.Sorting.Fields.Dir` | `FlexInt` | Não | Direção da ordenação, sendo 1 crescente e -1 decrescente. |
| `req.Filters.Op` | `string` | Não | Combinador lógico que une as condições, como AND ou OR. |
| `req.Filters.Fields.Field` | `string` | Não | Nome do campo avaliado pela condição. |
| `req.Filters.Fields.Op` | `string` | Não | Operador lógico de comparação usado no filtro. |
| `req.Filters.Fields.Values` | `[]json.RawMessage` | Não | Valores de comparação em JSON bruto, variando conforme o tipo do campo filtrado. |
| `req.Filters.Search` | `string` | Não | Termo de busca textual aplicado diretamente na visualização. |
| `req.Filters.ShowClosed` | `bool` | Não | Indica se tarefas encerradas aparecem nos resultados filtrados. |
| `req.Columns.Fields.Field` | `string` | Não | Identificador do campo mostrado na coluna. |
| `req.Columns.Fields.Idx` | `FlexInt` | Não | Índice numérico que define a posição da coluna. |
| `req.Columns.Fields.Width` | `FlexInt` | Não | Largura da coluna em pixels. |
| `req.Columns.Fields.Hidden` | `bool` | Não | Indica se a coluna está oculta na exibição. |
| `req.Columns.Fields.Name` | `string` | Não | Título personalizado exibido no cabeçalho da coluna, quando configurado. |
| `req.TeamSidebar.Assignees` | `[]StringID` | Não | Identificadores dos responsáveis listados na barra lateral. |
| `req.TeamSidebar.AssignedComments` | `bool` | Não | Indica se comentários atribuídos são contabilizados na barra lateral. |
| `req.TeamSidebar.UnassignedTasks` | `bool` | Não | Indica se tarefas sem responsável aparecem na barra lateral. |
| `req.Settings.ShowTaskLocations` | `bool` | Não | Indica se a localização original de cada tarefa é exibida. |
| `req.Settings.ShowSubtasks` | `FlexInt` | Não | Modo de exibição de subtarefas, sendo 1 recolhidas, 2 expandidas e 3 separadas. |
| `req.Settings.ShowSubtaskParentNames` | `bool` | Não | Indica se o nome da tarefa pai aparece junto às subtarefas. |
| `req.Settings.ShowClosedSubtasks` | `bool` | Não | Indica se subtarefas já encerradas são exibidas. |
| `req.Settings.ShowAssignees` | `bool` | Não | Indica se os responsáveis aparecem nos cartões ou linhas da visualização. |
| `req.Settings.ShowImages` | `bool` | Não | Indica se imagens de capa são mostradas nas tarefas. |
| `req.Settings.CollapseEmptyColumns` | `*bool` | Não | Indica se colunas vazias são recolhidas automaticamente em quadros. |
| `req.Settings.MeComments` | `bool` | Não | Indica se o modo pessoal exibe comentários atribuídos ao usuário. |
| `req.Settings.MeSubtasks` | `bool` | Não | Indica se o modo pessoal considera subtarefas atribuídas ao usuário. |
| `req.Settings.MeChecklists` | `bool` | Não | Indica se o modo pessoal filtra itens de listas de verificação. |

**Retorno:** `(ViewResponse, *Response, error)`. Retorna a visualização recém-criada com seus parâmetros de exibição e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `View` | `View` | Dados completos da visualização. |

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
res, _, err := client.Views.CreateListView(ctx, "90150012", clickup.ViewWriteRequest{
	Name: "Calendário Editorial",
	Type: "calendar",
})
if err != nil {
	return err
}
fmt.Println(res.View.ID, res.View.Type)
```

### Views.CreateSpaceView

Cria uma visualização personalizada no nível de um espaço inteiro, reunindo tarefas de todas as suas pastas e listas.

**Quando usar:** Aplique para montar painéis gerenciais que acompanham simultaneamente todos os projetos de uma área.

**Rota da API:** `POST /v2/space/{space_id}/view`

```go
func (s *ViewsService) CreateSpaceView(ctx context.Context, spaceID string, req ViewWriteRequest) (ViewResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço onde a visualização ficará disponível. |
| `req.Name` | `string` | Não | Nome da visualização. |
| `req.Type` | `string` | Não | Formato da visualização, como lista, quadro, calendário ou Gantt. |
| `req.Parent.ID` | `StringID` | Não | Identificador do espaço de trabalho, espaço, pasta ou lista proprietário. |
| `req.Parent.Type` | `FlexInt` | Não | Código numérico do nível hierárquico, sendo 7 para espaço de trabalho, 4 para espaço, 5 para pasta e 6 para lista. |
| `req.Grouping.Field` | `string` | Não | Campo usado como base do agrupamento, como status, prioridade ou responsável. |
| `req.Grouping.Dir` | `FlexInt` | Não | Direção da ordenação dos grupos, sendo 1 crescente e -1 decrescente. |
| `req.Grouping.Collapsed` | `[]string` | Não | Identificadores dos grupos mantidos recolhidos na tela. |
| `req.Grouping.Ignore` | `bool` | Não | Indica se o agrupamento deve ser desconsiderado na exibição. |
| `req.Divide.Field` | `string` | Não | Nome do campo usado para separar as raias. |
| `req.Divide.Dir` | `FlexInt` | Não | Direção numérica de ordenação das raias. |
| `req.Divide.Collapsed` | `[]string` | Não | Identificadores das raias mantidas recolhidas. |
| `req.Sorting.Fields.Field` | `string` | Não | Nome do campo usado para ordenar as tarefas. |
| `req.Sorting.Fields.Dir` | `FlexInt` | Não | Direção da ordenação, sendo 1 crescente e -1 decrescente. |
| `req.Filters.Op` | `string` | Não | Combinador lógico que une as condições, como AND ou OR. |
| `req.Filters.Fields.Field` | `string` | Não | Nome do campo avaliado pela condição. |
| `req.Filters.Fields.Op` | `string` | Não | Operador lógico de comparação usado no filtro. |
| `req.Filters.Fields.Values` | `[]json.RawMessage` | Não | Valores de comparação em JSON bruto, variando conforme o tipo do campo filtrado. |
| `req.Filters.Search` | `string` | Não | Termo de busca textual aplicado diretamente na visualização. |
| `req.Filters.ShowClosed` | `bool` | Não | Indica se tarefas encerradas aparecem nos resultados filtrados. |
| `req.Columns.Fields.Field` | `string` | Não | Identificador do campo mostrado na coluna. |
| `req.Columns.Fields.Idx` | `FlexInt` | Não | Índice numérico que define a posição da coluna. |
| `req.Columns.Fields.Width` | `FlexInt` | Não | Largura da coluna em pixels. |
| `req.Columns.Fields.Hidden` | `bool` | Não | Indica se a coluna está oculta na exibição. |
| `req.Columns.Fields.Name` | `string` | Não | Título personalizado exibido no cabeçalho da coluna, quando configurado. |
| `req.TeamSidebar.Assignees` | `[]StringID` | Não | Identificadores dos responsáveis listados na barra lateral. |
| `req.TeamSidebar.AssignedComments` | `bool` | Não | Indica se comentários atribuídos são contabilizados na barra lateral. |
| `req.TeamSidebar.UnassignedTasks` | `bool` | Não | Indica se tarefas sem responsável aparecem na barra lateral. |
| `req.Settings.ShowTaskLocations` | `bool` | Não | Indica se a localização original de cada tarefa é exibida. |
| `req.Settings.ShowSubtasks` | `FlexInt` | Não | Modo de exibição de subtarefas, sendo 1 recolhidas, 2 expandidas e 3 separadas. |
| `req.Settings.ShowSubtaskParentNames` | `bool` | Não | Indica se o nome da tarefa pai aparece junto às subtarefas. |
| `req.Settings.ShowClosedSubtasks` | `bool` | Não | Indica se subtarefas já encerradas são exibidas. |
| `req.Settings.ShowAssignees` | `bool` | Não | Indica se os responsáveis aparecem nos cartões ou linhas da visualização. |
| `req.Settings.ShowImages` | `bool` | Não | Indica se imagens de capa são mostradas nas tarefas. |
| `req.Settings.CollapseEmptyColumns` | `*bool` | Não | Indica se colunas vazias são recolhidas automaticamente em quadros. |
| `req.Settings.MeComments` | `bool` | Não | Indica se o modo pessoal exibe comentários atribuídos ao usuário. |
| `req.Settings.MeSubtasks` | `bool` | Não | Indica se o modo pessoal considera subtarefas atribuídas ao usuário. |
| `req.Settings.MeChecklists` | `bool` | Não | Indica se o modo pessoal filtra itens de listas de verificação. |

**Retorno:** `(ViewResponse, *Response, error)`. Retorna a visualização criada no espaço com identificador, tipo e regras configuradas, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `View` | `View` | Dados completos da visualização. |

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
res, _, err := client.Views.CreateSpaceView(ctx, "90123456", clickup.ViewWriteRequest{
	Name: "Visão Geral da Engenharia",
	Type: "list",
})
if err != nil {
	return err
}
fmt.Println(res.View.ID, res.View.Name)
```

### Views.CreateWorkspaceView

Cria uma visualização global no nível do workspace inteiro, cobrindo tarefas de todos os espaços.

**Quando usar:** Ideal para painéis executivos, cronogramas consolidados da empresa ou filtros globais de prioridade.

**Rota da API:** `POST /v2/team/{team_id}/view`

```go
func (s *ViewsService) CreateWorkspaceView(ctx context.Context, workspaceID string, req ViewWriteRequest) (ViewResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Name` | `string` | Não | Nome da visualização. |
| `req.Type` | `string` | Não | Formato da visualização, como lista, quadro, calendário ou Gantt. |
| `req.Parent.ID` | `StringID` | Não | Identificador do espaço de trabalho, espaço, pasta ou lista proprietário. |
| `req.Parent.Type` | `FlexInt` | Não | Código numérico do nível hierárquico, sendo 7 para espaço de trabalho, 4 para espaço, 5 para pasta e 6 para lista. |
| `req.Grouping.Field` | `string` | Não | Campo usado como base do agrupamento, como status, prioridade ou responsável. |
| `req.Grouping.Dir` | `FlexInt` | Não | Direção da ordenação dos grupos, sendo 1 crescente e -1 decrescente. |
| `req.Grouping.Collapsed` | `[]string` | Não | Identificadores dos grupos mantidos recolhidos na tela. |
| `req.Grouping.Ignore` | `bool` | Não | Indica se o agrupamento deve ser desconsiderado na exibição. |
| `req.Divide.Field` | `string` | Não | Nome do campo usado para separar as raias. |
| `req.Divide.Dir` | `FlexInt` | Não | Direção numérica de ordenação das raias. |
| `req.Divide.Collapsed` | `[]string` | Não | Identificadores das raias mantidas recolhidas. |
| `req.Sorting.Fields.Field` | `string` | Não | Nome do campo usado para ordenar as tarefas. |
| `req.Sorting.Fields.Dir` | `FlexInt` | Não | Direção da ordenação, sendo 1 crescente e -1 decrescente. |
| `req.Filters.Op` | `string` | Não | Combinador lógico que une as condições, como AND ou OR. |
| `req.Filters.Fields.Field` | `string` | Não | Nome do campo avaliado pela condição. |
| `req.Filters.Fields.Op` | `string` | Não | Operador lógico de comparação usado no filtro. |
| `req.Filters.Fields.Values` | `[]json.RawMessage` | Não | Valores de comparação em JSON bruto, variando conforme o tipo do campo filtrado. |
| `req.Filters.Search` | `string` | Não | Termo de busca textual aplicado diretamente na visualização. |
| `req.Filters.ShowClosed` | `bool` | Não | Indica se tarefas encerradas aparecem nos resultados filtrados. |
| `req.Columns.Fields.Field` | `string` | Não | Identificador do campo mostrado na coluna. |
| `req.Columns.Fields.Idx` | `FlexInt` | Não | Índice numérico que define a posição da coluna. |
| `req.Columns.Fields.Width` | `FlexInt` | Não | Largura da coluna em pixels. |
| `req.Columns.Fields.Hidden` | `bool` | Não | Indica se a coluna está oculta na exibição. |
| `req.Columns.Fields.Name` | `string` | Não | Título personalizado exibido no cabeçalho da coluna, quando configurado. |
| `req.TeamSidebar.Assignees` | `[]StringID` | Não | Identificadores dos responsáveis listados na barra lateral. |
| `req.TeamSidebar.AssignedComments` | `bool` | Não | Indica se comentários atribuídos são contabilizados na barra lateral. |
| `req.TeamSidebar.UnassignedTasks` | `bool` | Não | Indica se tarefas sem responsável aparecem na barra lateral. |
| `req.Settings.ShowTaskLocations` | `bool` | Não | Indica se a localização original de cada tarefa é exibida. |
| `req.Settings.ShowSubtasks` | `FlexInt` | Não | Modo de exibição de subtarefas, sendo 1 recolhidas, 2 expandidas e 3 separadas. |
| `req.Settings.ShowSubtaskParentNames` | `bool` | Não | Indica se o nome da tarefa pai aparece junto às subtarefas. |
| `req.Settings.ShowClosedSubtasks` | `bool` | Não | Indica se subtarefas já encerradas são exibidas. |
| `req.Settings.ShowAssignees` | `bool` | Não | Indica se os responsáveis aparecem nos cartões ou linhas da visualização. |
| `req.Settings.ShowImages` | `bool` | Não | Indica se imagens de capa são mostradas nas tarefas. |
| `req.Settings.CollapseEmptyColumns` | `*bool` | Não | Indica se colunas vazias são recolhidas automaticamente em quadros. |
| `req.Settings.MeComments` | `bool` | Não | Indica se o modo pessoal exibe comentários atribuídos ao usuário. |
| `req.Settings.MeSubtasks` | `bool` | Não | Indica se o modo pessoal considera subtarefas atribuídas ao usuário. |
| `req.Settings.MeChecklists` | `bool` | Não | Indica se o modo pessoal filtra itens de listas de verificação. |

**Retorno:** `(ViewResponse, *Response, error)`. Retorna a visualização global criada com identificador, nome e tipo, acompanhada da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `View` | `View` | Dados completos da visualização. |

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
res, _, err := client.Views.CreateWorkspaceView(ctx, "9010001", clickup.ViewWriteRequest{
	Name: "Entregas Críticas da Empresa",
	Type: "list",
})
if err != nil {
	return err
}
fmt.Println(res.View.ID, res.View.Name)
```

### Views.Delete

Exclui permanentemente uma visualização personalizada sem apagar as tarefas exibidas nela. Essa exclusão não pode ser desfeita e não é repetida automaticamente.

**Quando usar:** Use ao remover painéis temporários ou visões duplicadas que não são mais usadas pela equipe.

**Rota da API:** `DELETE /v2/view/{view_id}`

```go
func (s *ViewsService) Delete(ctx context.Context, viewID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `viewID` | `string` | Sim | Identificador da visualização que será excluída. |

**Retorno:** `(*Response, error)`. Retorna os metadados da resposta HTTP confirmando a remoção definitiva da visualização.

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
resp, err := client.Views.Delete(ctx, "vw-901234")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Views.Get

Recupera as configurações completas de uma visualização, incluindo tipo, agrupamento, filtros, ordenação e colunas visíveis.

**Quando usar:** Consulte antes de clonar ou ajustar uma visualização existente sem perder filtros já configurados.

**Rota da API:** `GET /v2/view/{view_id}`

```go
func (s *ViewsService) Get(ctx context.Context, viewID string) (ViewResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `viewID` | `string` | Sim | Identificador da visualização que será consultada. |

**Retorno:** `(ViewResponse, *Response, error)`. Retorna a definição completa da visualização encontrada e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `View` | `View` | Dados completos da visualização. |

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
res, _, err := client.Views.Get(ctx, "vw-901234")
if err != nil {
	return err
}
fmt.Println(res.View.Name, res.View.Type)
```

### Views.ListFolderViews

Lista as visualizações personalizadas e as visualizações padrão associadas a uma pasta.

**Quando usar:** Útil para localizar o identificador de um quadro ou lista dentro de uma pasta antes de consultar suas tarefas.

**Rota da API:** `GET /v2/folder/{folder_id}/view`

```go
func (s *ViewsService) ListFolderViews(ctx context.Context, folderID string) (ViewsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta cujas visualizações serão listadas. |

**Retorno:** `(ViewsListResponse, *Response, error)`. Retorna a lista de visualizações da pasta, as visualizações obrigatórias quando presentes e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Views` | `[]View` | Visualizações personalizadas criadas no nível consultado. |
| `RequiredViews` | `*RequiredViews` | Visualizações padrão obrigatórias do contêiner, como lista, quadro ou Gantt, quando retornadas. |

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
res, _, err := client.Views.ListFolderViews(ctx, "9014001")
if err != nil {
	return err
}
fmt.Println(len(res.Views))
```

### Views.ListListViews

Lista todas as visualizações personalizadas e padrão disponíveis dentro de uma lista.

**Quando usar:** Consulte para descobrir quais modos de exibição já existem em uma lista antes de criar novos.

**Rota da API:** `GET /v2/list/{list_id}/view`

```go
func (s *ViewsService) ListListViews(ctx context.Context, listID string) (ViewsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista cujas visualizações serão recuperadas. |

**Retorno:** `(ViewsListResponse, *Response, error)`. Retorna as visualizações configuradas na lista, referências das visualizações padrão e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Views` | `[]View` | Visualizações personalizadas criadas no nível consultado. |
| `RequiredViews` | `*RequiredViews` | Visualizações padrão obrigatórias do contêiner, como lista, quadro ou Gantt, quando retornadas. |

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
res, _, err := client.Views.ListListViews(ctx, "90150012")
if err != nil {
	return err
}
fmt.Println(len(res.Views))
```

### Views.ListSpaceViews

Lista as visualizações personalizadas e padrão configuradas no nível de um espaço.

**Quando usar:** Use para mapear os painéis existentes em uma área ou escolher qual visualização alimentar em um relatório.

**Rota da API:** `GET /v2/space/{space_id}/view`

```go
func (s *ViewsService) ListSpaceViews(ctx context.Context, spaceID string) (ViewsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço cujas visualizações serão listadas. |

**Retorno:** `(ViewsListResponse, *Response, error)`. Retorna a coleção de visualizações do espaço e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Views` | `[]View` | Visualizações personalizadas criadas no nível consultado. |
| `RequiredViews` | `*RequiredViews` | Visualizações padrão obrigatórias do contêiner, como lista, quadro ou Gantt, quando retornadas. |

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
res, _, err := client.Views.ListSpaceViews(ctx, "90123456")
if err != nil {
	return err
}
fmt.Println(len(res.Views))
```

### Views.ListWorkspaceViews

Lista todas as visualizações globais criadas no nível mais amplo do workspace.

**Quando usar:** Indicado para mapear painéis compartilhados de toda a empresa ou obter o identificador de uma visão executiva.

**Rota da API:** `GET /v2/team/{team_id}/view`

```go
func (s *ViewsService) ListWorkspaceViews(ctx context.Context, workspaceID string) (ViewsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |

**Retorno:** `(ViewsListResponse, *Response, error)`. Retorna a coleção de visualizações globais do workspace e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Views` | `[]View` | Visualizações personalizadas criadas no nível consultado. |
| `RequiredViews` | `*RequiredViews` | Visualizações padrão obrigatórias do contêiner, como lista, quadro ou Gantt, quando retornadas. |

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
res, _, err := client.Views.ListWorkspaceViews(ctx, "9010001")
if err != nil {
	return err
}
fmt.Println(len(res.Views))
```

### Views.Tasks

Busca uma única página de tarefas exibidas em uma visualização, aplicando exatamente os filtros e a ordem configurados nela.

**Quando usar:** Prefira esta chamada quando precisar de paginação manual ou quiser carregar apenas a primeira página de um quadro.

**Rota da API:** `GET /v2/view/{view_id}/task`

```go
func (s *ViewsService) Tasks(ctx context.Context, viewID string, opts *ViewsTasksOptions) (TasksListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `viewID` | `string` | Sim | Identificador da visualização de onde as tarefas serão lidas. |
| `opts.Page` | `*int64` | Não | Número da página de tarefas solicitada. |

**Retorno:** `(TasksListResponse, *Response, error)`. Retorna as tarefas da página pedida, a indicação se aquela é a última página e a resposta HTTP.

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
res, _, err := client.Views.Tasks(ctx, "vw-901234", &clickup.ViewsTasksOptions{
	Page: &page,
})
if err != nil {
	return err
}
fmt.Println(len(res.Tasks), res.LastPage)
```

### Views.Update

Atualiza o nome, o tipo, o contêiner pai e as regras de agrupamento, filtro ou exibição de uma visualização existente.

**Quando usar:** Aplique para ajustar painéis já publicados quando o processo da equipe mudar.

**Rota da API:** `PUT /v2/view/{view_id}`

```go
func (s *ViewsService) Update(ctx context.Context, viewID string, req ViewWriteRequest) (ViewResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `viewID` | `string` | Sim | Identificador da visualização que será modificada. |
| `req.Name` | `string` | Não | Nome da visualização. |
| `req.Type` | `string` | Não | Formato da visualização, como lista, quadro, calendário ou Gantt. |
| `req.Parent.ID` | `StringID` | Não | Identificador do espaço de trabalho, espaço, pasta ou lista proprietário. |
| `req.Parent.Type` | `FlexInt` | Não | Código numérico do nível hierárquico, sendo 7 para espaço de trabalho, 4 para espaço, 5 para pasta e 6 para lista. |
| `req.Grouping.Field` | `string` | Não | Campo usado como base do agrupamento, como status, prioridade ou responsável. |
| `req.Grouping.Dir` | `FlexInt` | Não | Direção da ordenação dos grupos, sendo 1 crescente e -1 decrescente. |
| `req.Grouping.Collapsed` | `[]string` | Não | Identificadores dos grupos mantidos recolhidos na tela. |
| `req.Grouping.Ignore` | `bool` | Não | Indica se o agrupamento deve ser desconsiderado na exibição. |
| `req.Divide.Field` | `string` | Não | Nome do campo usado para separar as raias. |
| `req.Divide.Dir` | `FlexInt` | Não | Direção numérica de ordenação das raias. |
| `req.Divide.Collapsed` | `[]string` | Não | Identificadores das raias mantidas recolhidas. |
| `req.Sorting.Fields.Field` | `string` | Não | Nome do campo usado para ordenar as tarefas. |
| `req.Sorting.Fields.Dir` | `FlexInt` | Não | Direção da ordenação, sendo 1 crescente e -1 decrescente. |
| `req.Filters.Op` | `string` | Não | Combinador lógico que une as condições, como AND ou OR. |
| `req.Filters.Fields.Field` | `string` | Não | Nome do campo avaliado pela condição. |
| `req.Filters.Fields.Op` | `string` | Não | Operador lógico de comparação usado no filtro. |
| `req.Filters.Fields.Values` | `[]json.RawMessage` | Não | Valores de comparação em JSON bruto, variando conforme o tipo do campo filtrado. |
| `req.Filters.Search` | `string` | Não | Termo de busca textual aplicado diretamente na visualização. |
| `req.Filters.ShowClosed` | `bool` | Não | Indica se tarefas encerradas aparecem nos resultados filtrados. |
| `req.Columns.Fields.Field` | `string` | Não | Identificador do campo mostrado na coluna. |
| `req.Columns.Fields.Idx` | `FlexInt` | Não | Índice numérico que define a posição da coluna. |
| `req.Columns.Fields.Width` | `FlexInt` | Não | Largura da coluna em pixels. |
| `req.Columns.Fields.Hidden` | `bool` | Não | Indica se a coluna está oculta na exibição. |
| `req.Columns.Fields.Name` | `string` | Não | Título personalizado exibido no cabeçalho da coluna, quando configurado. |
| `req.TeamSidebar.Assignees` | `[]StringID` | Não | Identificadores dos responsáveis listados na barra lateral. |
| `req.TeamSidebar.AssignedComments` | `bool` | Não | Indica se comentários atribuídos são contabilizados na barra lateral. |
| `req.TeamSidebar.UnassignedTasks` | `bool` | Não | Indica se tarefas sem responsável aparecem na barra lateral. |
| `req.Settings.ShowTaskLocations` | `bool` | Não | Indica se a localização original de cada tarefa é exibida. |
| `req.Settings.ShowSubtasks` | `FlexInt` | Não | Modo de exibição de subtarefas, sendo 1 recolhidas, 2 expandidas e 3 separadas. |
| `req.Settings.ShowSubtaskParentNames` | `bool` | Não | Indica se o nome da tarefa pai aparece junto às subtarefas. |
| `req.Settings.ShowClosedSubtasks` | `bool` | Não | Indica se subtarefas já encerradas são exibidas. |
| `req.Settings.ShowAssignees` | `bool` | Não | Indica se os responsáveis aparecem nos cartões ou linhas da visualização. |
| `req.Settings.ShowImages` | `bool` | Não | Indica se imagens de capa são mostradas nas tarefas. |
| `req.Settings.CollapseEmptyColumns` | `*bool` | Não | Indica se colunas vazias são recolhidas automaticamente em quadros. |
| `req.Settings.MeComments` | `bool` | Não | Indica se o modo pessoal exibe comentários atribuídos ao usuário. |
| `req.Settings.MeSubtasks` | `bool` | Não | Indica se o modo pessoal considera subtarefas atribuídas ao usuário. |
| `req.Settings.MeChecklists` | `bool` | Não | Indica se o modo pessoal filtra itens de listas de verificação. |

**Retorno:** `(ViewResponse, *Response, error)`. Retorna a visualização atualizada com todas as novas definições e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `View` | `View` | Dados completos da visualização. |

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
res, _, err := client.Views.Update(ctx, "vw-901234", clickup.ViewWriteRequest{
	Name: "Quadro da Sprint Atual",
	Type: "board",
	Parent: &clickup.ViewParent{
		ID:   "9014001",
		Type: 5,
	},
})
if err != nil {
	return err
}
fmt.Println(res.View.ID, res.View.Name)
```

