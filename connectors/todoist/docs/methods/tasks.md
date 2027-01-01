# Tasks (Todoist SDK para Go)

Cria, consulta, filtra, move, conclui, reabre, edita e remove tarefas do Todoist.

### Tasks.All

Itera sobre todas as tarefas ativas que atendem aos filtros informados, avançando entre páginas de forma transparente.

**Quando usar:** Conveniente para processar, exportar ou inspecionar o conjunto completo de tarefas de um projeto ou etiqueta sem gerenciar cursores manualmente.

**Rota da API:** Percorre automaticamente todas as páginas da listagem de tarefas ativas, disparando quantas chamadas paginadas forem necessárias até o cursor terminar.

```go
func (s *TasksService) All(ctx context.Context, opts TaskListOptions) iter.Seq2[Task, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.ProjectID` | `string` | Não | Filtra as tarefas pertencentes a um projeto. |
| `opts.SectionID` | `string` | Não | Filtra as tarefas localizadas em uma seção. |
| `opts.ParentID` | `string` | Não | Restringe a listagem às subtarefas de uma tarefa principal. |
| `opts.Label` | `string` | Não | Nome da etiqueta usada para filtrar as tarefas. |
| `opts.IDs` | `[]string` | Não | Lista de códigos específicos de tarefas que devem ser retornadas. |

**Retorno:** `iter.Seq2[Task, error]`. Um iterador que entrega cada tarefa ativa e um eventual erro de rede, paginação ou API.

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
for task, err := range client.Tasks.All(ctx, todoist.TaskListOptions{
	ListOptions: todoist.ListOptions{Limit: 50},
	ProjectID:   "6c8g9h2k4m",
}) {
	if err != nil {
		return err
	}
	fmt.Println(task.ID, task.Content)
}
```

### Tasks.Close

Conclui uma tarefa comum ou avança uma tarefa recorrente para a próxima data programada.

**Quando usar:** Chamado quando uma atividade termina no fluxo de trabalho e precisa ser marcada como feita sem ser apagada.

**Rota da API:** `POST /api/v1/tasks/{task_id}/close`

```go
func (s *TasksService) Close(ctx context.Context, taskID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa a ser concluída. |

**Retorno:** `(*Response, error)`. A resposta HTTP do servidor e um eventual erro.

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
resp, err := client.Tasks.Close(ctx, "4x8v2n6m1p")
if err != nil {
	return err
}
fmt.Println("Tarefa concluída, status:", resp.StatusCode)
```

### Tasks.Create

Cria uma nova tarefa com título obrigatório e opções de projeto, seção, prioridade, etiquetas e prazo.

**Quando usar:** Usado para registrar demandas novas a partir de formulários, automações ou integrações externas, enviando para a caixa de entrada quando nenhum projeto é informado.

**Rota da API:** `POST /api/v1/tasks`

```go
func (s *TasksService) Create(ctx context.Context, params TaskCreate) (Task, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Content` | `string` | Sim | Título obrigatório da nova tarefa. |
| `params.Description` | `string` | Não | Texto opcional com observações e contexto da tarefa. |
| `params.ProjectID` | `string` | Não | Código do projeto de destino; quando omitido, a tarefa vai para a Caixa de Entrada. |
| `params.SectionID` | `string` | Não | Código da seção onde a tarefa será inserida. |
| `params.ParentID` | `string` | Não | Código da tarefa pai para criar este item como subtarefa. |
| `params.Order` | `*int` | Não | Posição inicial diferente de zero na lista de tarefas. |
| `params.Labels` | `[]string` | Não | Lista de nomes de etiquetas que serão aplicadas na criação. |
| `params.Priority` | `*Priority` | Não | Nível de prioridade na escala invertida do Todoist, de 4 (urgente) até 1 (padrão). |
| `params.AssigneeID` | `*int64` | Não | Código numérico do colaborador ao qual a tarefa será atribuída. |
| `params.DueString` | `string` | Não | Vencimento escrito em linguagem natural, como tomorrow at 12:00. |
| `params.DueDate` | `string` | Não | Data de vencimento de dia inteiro no formato YYYY-MM-DD. |
| `params.DueDatetime` | `string` | Não | Data e hora de vencimento em RFC 3339 ou horário flutuante. |
| `params.DueLang` | `string` | Não | Código de duas letras do idioma usado para interpretar a data em texto natural. |
| `params.DeadlineDate` | `string` | Não | Prazo final fixo no formato YYYY-MM-DD. |
| `params.Duration` | `*int` | Não | Quantidade positiva de tempo estimada para a tarefa. |
| `params.DurationUnit` | `DurationUnit` | Não | Unidade de medida do tempo estimado, em minute ou day. |

**Retorno:** `(Task, *Response, error)`. A tarefa criada com os campos preenchidos pelo servidor, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único da tarefa em base32. |
| `UserID` | `string` | Código da conta proprietária da tarefa. |
| `ProjectID` | `string` | Código do projeto onde a tarefa está localizada. |
| `SectionID` | `string` | Código da seção que contém a tarefa, se pertencer a uma. |
| `ParentID` | `string` | Código da tarefa principal quando este item é uma subtarefa. |
| `Content` | `string` | Título principal da tarefa, com suporte a links em Markdown. |
| `Description` | `string` | Texto complementar com detalhes adicionais da tarefa. |
| `Priority` | `Priority` | Nível de prioridade na escala invertida do Todoist, de 4 (mais alta) até 1 (normal). |
| `Labels` | `[]string` | Nomes das etiquetas aplicadas à tarefa. |
| `Due` | `*Due` | Data de vencimento em um dos três formatos aceitos pelo Todoist, se definida. |
| `Deadline` | `*Deadline` | Prazo final fixo definido para a entrega, quando houver. |
| `Duration` | `*Duration` | Tempo estimado para realizar a tarefa, quando informado. |
| `Checked` | `bool` | Sinaliza se a tarefa já foi concluída. |
| `ChildOrder` | `int` | Posição da tarefa entre as tarefas irmãs no mesmo nível. |
| `DayOrder` | `int` | Posição de exibição da tarefa na visualização Hoje. |
| `OrderKey` | `string` | Chave de ordenação fracionária usada para classificar a tarefa. |
| `IsCollapsed` | `bool` | Mostra se as subtarefas estão recolhidas na interface. |
| `IsDeleted` | `bool` | Informa se a tarefa foi excluída. |
| `NoteCount` | `int` | Quantidade de comentários registrados na tarefa. |
| `CompletedCount` | `int` | Quantas vezes uma tarefa recorrente foi marcada como concluída. |
| `PostponedCount` | `int` | Número de vezes que o vencimento da tarefa foi adiado. |
| `AddedAt` | `string` | Data e hora de criação da tarefa no formato RFC 3339. |
| `UpdatedAt` | `string` | Momento da última alteração da tarefa no padrão RFC 3339. |
| `CompletedAt` | `string` | Momento da conclusão no padrão RFC 3339, preenchido quando finalizada. |
| `AddedByUID` | `string` | Código do usuário que criou a tarefa. |
| `AssignedByUID` | `string` | Código do usuário que atribuiu a tarefa a alguém. |
| `ResponsibleUID` | `string` | Código do colaborador responsável por executar a tarefa. |
| `CompletedByUID` | `string` | Código do usuário que concluiu a tarefa. |
| `Attribution` | `map[string]AttributionEntry` | Mapa de tipos de evento para informações de autoria e origem da ação. |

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
priority := todoist.Priority2
task, _, err := client.Tasks.Create(ctx, todoist.TaskCreate{
	Content:     "Enviar relatório mensal de operações",
	Description: "Incluir métricas de atendimento e pendências abertas",
	ProjectID:   "6c8g9h2k4m",
	Labels:      []string{"relatórios", "mensal"},
	Priority:    &priority,
	DueString:   "amanhã às 10:00",
	DueLang:     "pt",
})
if err != nil {
	return err
}
fmt.Println("Tarefa criada:", task.ID, task.Content)
```

### Tasks.Delete

Exclui permanentemente uma tarefa junto com todas as suas subtarefas.

**Quando usar:** Apropriado apenas quando a tarefa foi criada por engano ou deve ser removida definitivamente sem possibilidade de restauração.

**Rota da API:** `DELETE /api/v1/tasks/{task_id}`

```go
func (s *TasksService) Delete(ctx context.Context, taskID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa a ser excluída. |

**Retorno:** `(*Response, error)`. A resposta HTTP e um eventual erro.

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
resp, err := client.Tasks.Delete(ctx, "4x8v2n6m1p")
if err != nil {
	return err
}
fmt.Println("Tarefa removida, status:", resp.StatusCode)
```

### Tasks.Filter

Busca uma página de tarefas ativas usando a sintaxe de consulta de filtros do Todoist.

**Quando usar:** Funciona bem para telas paginadas que exibem recortes dinâmicos como tarefas vencidas, prioridades do dia ou combinações de etiquetas.

**Rota da API:** `GET /api/v1/tasks/filter`

```go
func (s *TasksService) Filter(ctx context.Context, opts TaskFilterOptions) (Page[Task], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.Query` | `string` | Não | Expressão de filtro obrigatória, como today \| overdue. |
| `opts.Lang` | `string` | Não | Código de duas letras do idioma usado na interpretação do filtro. |
| `opts.ProjectID` | `string` | Não | Restringe a consulta às tarefas de um único projeto. |
| `opts.SectionID` | `string` | Não | Restringe o resultado às tarefas de uma seção específica. |
| `opts.ParentID` | `string` | Não | Limita o resultado às subtarefas de uma tarefa específica. |

**Retorno:** `(Page[Task], *Response, error)`. Uma página com as tarefas correspondentes à consulta e o cursor seguinte, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]T` | Itens retornados na página atual. |
| `NextCursor` | `string` | Cursor opaco para solicitar a página seguinte, vazio quando não há mais itens. |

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
page, _, err := client.Tasks.Filter(ctx, todoist.TaskFilterOptions{
	ListOptions: todoist.ListOptions{Limit: 30},
	Query:       "today | overdue",
	Lang:        "pt",
})
if err != nil {
	return err
}
for _, task := range page.Results {
	fmt.Println(task.ID, task.Content)
}
```

### Tasks.FilterAll

Itera sobre todas as tarefas ativas que atendem a uma expressão de filtro, percorrendo todas as páginas automaticamente.

**Quando usar:** Escolha prática para relatórios ou alertas periódicos que precisam ler todos os resultados de um filtro sem interromper na primeira página.

**Rota da API:** Executa a busca por filtro página a página até esgotar o cursor, encapsulando múltiplas requisições sob um único iterador.

```go
func (s *TasksService) FilterAll(ctx context.Context, opts TaskFilterOptions) iter.Seq2[Task, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.Query` | `string` | Não | Expressão de filtro obrigatória, como today \| overdue. |
| `opts.Lang` | `string` | Não | Código de duas letras do idioma usado na interpretação do filtro. |
| `opts.ProjectID` | `string` | Não | Restringe a consulta às tarefas de um único projeto. |
| `opts.SectionID` | `string` | Não | Restringe o resultado às tarefas de uma seção específica. |
| `opts.ParentID` | `string` | Não | Limita o resultado às subtarefas de uma tarefa específica. |

**Retorno:** `iter.Seq2[Task, error]`. Um iterador que fornece cada tarefa filtrada e um eventual erro de consulta ou paginação.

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
for task, err := range client.Tasks.FilterAll(ctx, todoist.TaskFilterOptions{
	ListOptions: todoist.ListOptions{Limit: 50},
	Query:       "p1 & @urgente",
	Lang:        "pt",
}) {
	if err != nil {
		return err
	}
	fmt.Println(task.ID, task.Content)
}
```

### Tasks.Get

Consulta os dados completos de uma única tarefa pelo identificador.

**Quando usar:** Para carregar título, descrição, prazo, etiquetas e responsáveis de uma tarefa específica antes de exibi-la ou decidir uma alteração.

**Rota da API:** `GET /api/v1/tasks/{task_id}`

```go
func (s *TasksService) Get(ctx context.Context, taskID string, opts ...TaskGetOptions) (Task, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa no Todoist que será consultada. |
| `opts.PublicKey` | `string` | Não | Chave de compartilhamento usada para ler tarefas de um projeto público. |

**Retorno:** `(Task, *Response, error)`. Os dados detalhados da tarefa encontrada, os metadados da resposta HTTP e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único da tarefa em base32. |
| `UserID` | `string` | Código da conta proprietária da tarefa. |
| `ProjectID` | `string` | Código do projeto onde a tarefa está localizada. |
| `SectionID` | `string` | Código da seção que contém a tarefa, se pertencer a uma. |
| `ParentID` | `string` | Código da tarefa principal quando este item é uma subtarefa. |
| `Content` | `string` | Título principal da tarefa, com suporte a links em Markdown. |
| `Description` | `string` | Texto complementar com detalhes adicionais da tarefa. |
| `Priority` | `Priority` | Nível de prioridade na escala invertida do Todoist, de 4 (mais alta) até 1 (normal). |
| `Labels` | `[]string` | Nomes das etiquetas aplicadas à tarefa. |
| `Due` | `*Due` | Data de vencimento em um dos três formatos aceitos pelo Todoist, se definida. |
| `Deadline` | `*Deadline` | Prazo final fixo definido para a entrega, quando houver. |
| `Duration` | `*Duration` | Tempo estimado para realizar a tarefa, quando informado. |
| `Checked` | `bool` | Sinaliza se a tarefa já foi concluída. |
| `ChildOrder` | `int` | Posição da tarefa entre as tarefas irmãs no mesmo nível. |
| `DayOrder` | `int` | Posição de exibição da tarefa na visualização Hoje. |
| `OrderKey` | `string` | Chave de ordenação fracionária usada para classificar a tarefa. |
| `IsCollapsed` | `bool` | Mostra se as subtarefas estão recolhidas na interface. |
| `IsDeleted` | `bool` | Informa se a tarefa foi excluída. |
| `NoteCount` | `int` | Quantidade de comentários registrados na tarefa. |
| `CompletedCount` | `int` | Quantas vezes uma tarefa recorrente foi marcada como concluída. |
| `PostponedCount` | `int` | Número de vezes que o vencimento da tarefa foi adiado. |
| `AddedAt` | `string` | Data e hora de criação da tarefa no formato RFC 3339. |
| `UpdatedAt` | `string` | Momento da última alteração da tarefa no padrão RFC 3339. |
| `CompletedAt` | `string` | Momento da conclusão no padrão RFC 3339, preenchido quando finalizada. |
| `AddedByUID` | `string` | Código do usuário que criou a tarefa. |
| `AssignedByUID` | `string` | Código do usuário que atribuiu a tarefa a alguém. |
| `ResponsibleUID` | `string` | Código do colaborador responsável por executar a tarefa. |
| `CompletedByUID` | `string` | Código do usuário que concluiu a tarefa. |
| `Attribution` | `map[string]AttributionEntry` | Mapa de tipos de evento para informações de autoria e origem da ação. |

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
task, resp, err := client.Tasks.Get(ctx, "6X7rM59763218900")
if err != nil {
	return err
}
fmt.Println(task.Content, resp.StatusCode)
```

### Tasks.List

Lista uma página de tarefas ativas conforme os filtros informados.

**Quando usar:** Útil quando você precisa controlar a paginação manualmente por cursor ou filtrar tarefas abertas por projeto, seção, tarefa pai, etiqueta ou lista de identificadores.

**Rota da API:** `GET /api/v1/tasks`

```go
func (s *TasksService) List(ctx context.Context, opts TaskListOptions) (Page[Task], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.ProjectID` | `string` | Não | Filtra as tarefas pertencentes a um projeto. |
| `opts.SectionID` | `string` | Não | Filtra as tarefas localizadas em uma seção. |
| `opts.ParentID` | `string` | Não | Restringe a listagem às subtarefas de uma tarefa principal. |
| `opts.Label` | `string` | Não | Nome da etiqueta usada para filtrar as tarefas. |
| `opts.IDs` | `[]string` | Não | Lista de códigos específicos de tarefas que devem ser retornadas. |

**Retorno:** `(Page[Task], *Response, error)`. A página de tarefas ativas com o cursor para a próxima página, os metadados da resposta HTTP e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]T` | Itens retornados na página atual. |
| `NextCursor` | `string` | Cursor opaco para solicitar a página seguinte, vazio quando não há mais itens. |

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
page, resp, err := client.Tasks.List(ctx, todoist.TaskListOptions{
	ListOptions: todoist.ListOptions{Limit: 50},
	ProjectID:   "2203306141",
	Label:       "financeiro",
})
if err != nil {
	return err
}
fmt.Println(len(page.Results), page.NextCursor, resp.StatusCode)
```

### Tasks.ListCompletedByCompletionDate

Lista tarefas concluídas dentro de um intervalo de datas de conclusão.

**Quando usar:** Indicado para relatórios de entregas realizadas, auditorias de produtividade ou conciliações baseadas no momento exato em que cada tarefa foi marcada como concluída.

**Rota da API:** `GET /api/v1/tasks/completed/by_completion_date`

```go
func (s *TasksService) ListCompletedByCompletionDate(ctx context.Context, opts TaskCompletedOptions) (TasksCompletedResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.Since` | `string` | Sim | Início inclusivo do intervalo de consulta no formato RFC 3339. |
| `opts.Until` | `string` | Sim | Fim inclusivo do intervalo de consulta no formato RFC 3339. |
| `opts.WorkspaceID` | `*int64` | Não | Restringe o histórico de concluídas a um workspace específico. |
| `opts.ProjectID` | `string` | Não | Limita os resultados às tarefas concluídas de um projeto. |
| `opts.SectionID` | `string` | Não | Limita o retorno às tarefas concluídas dentro de uma seção. |
| `opts.ParentID` | `string` | Não | Restringe a busca às subtarefas de uma tarefa principal. |
| `opts.FilterQuery` | `string` | Não | Expressão opcional na sintaxe de filtros do Todoist. |
| `opts.FilterLang` | `string` | Não | Idioma opcional usado para interpretar a expressão de filtro. |
| `opts.PublicKey` | `string` | Não | Chave pública opcional aceita na consulta por data de conclusão. |

**Retorno:** `(TasksCompletedResponse, *Response, error)`. A página de tarefas concluídas no período com o cursor para continuar a leitura, os metadados da resposta HTTP e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]Task` | Lista de tarefas concluídas retornadas nesta página. |
| `NextCursor` | `string` | Cursor opaco para buscar a página seguinte, presente quando há mais resultados. |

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
completed, resp, err := client.Tasks.ListCompletedByCompletionDate(ctx, todoist.TaskCompletedOptions{
	ListOptions: todoist.ListOptions{Limit: 50},
	Since:       "2026-03-01T00:00:00Z",
	Until:       "2026-03-31T23:59:59Z",
	ProjectID:   "2203306141",
})
if err != nil {
	return err
}
fmt.Println(len(completed.Items), completed.NextCursor, resp.StatusCode)
```

### Tasks.ListCompletedByDueDate

Lista tarefas concluídas filtradas pelo intervalo de data de vencimento original.

**Quando usar:** Serve para conferir quais entregas previstas para um determinado mês ou semana já foram finalizadas, independentemente do dia em que a baixa foi feita.

**Rota da API:** `GET /api/v1/tasks/completed/by_due_date`

```go
func (s *TasksService) ListCompletedByDueDate(ctx context.Context, opts TaskCompletedOptions) (TasksCompletedResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.Since` | `string` | Sim | Início inclusivo do intervalo de consulta no formato RFC 3339. |
| `opts.Until` | `string` | Sim | Fim inclusivo do intervalo de consulta no formato RFC 3339. |
| `opts.WorkspaceID` | `*int64` | Não | Restringe o histórico de concluídas a um workspace específico. |
| `opts.ProjectID` | `string` | Não | Limita os resultados às tarefas concluídas de um projeto. |
| `opts.SectionID` | `string` | Não | Limita o retorno às tarefas concluídas dentro de uma seção. |
| `opts.ParentID` | `string` | Não | Restringe a busca às subtarefas de uma tarefa principal. |
| `opts.FilterQuery` | `string` | Não | Expressão opcional na sintaxe de filtros do Todoist. |
| `opts.FilterLang` | `string` | Não | Idioma opcional usado para interpretar a expressão de filtro. |
| `opts.PublicKey` | `string` | Não | Chave pública opcional aceita na consulta por data de conclusão. |

**Retorno:** `(TasksCompletedResponse, *Response, error)`. A página de tarefas concluídas que venciam no intervalo, acompanhada do cursor da próxima página, dos metadados da resposta HTTP e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]Task` | Lista de tarefas concluídas retornadas nesta página. |
| `NextCursor` | `string` | Cursor opaco para buscar a página seguinte, presente quando há mais resultados. |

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
completed, resp, err := client.Tasks.ListCompletedByDueDate(ctx, todoist.TaskCompletedOptions{
	ListOptions: todoist.ListOptions{Limit: 50},
	Since:       "2026-04-01T00:00:00Z",
	Until:       "2026-04-30T23:59:59Z",
	ProjectID:   "2203306141",
})
if err != nil {
	return err
}
fmt.Println(len(completed.Items), completed.NextCursor, resp.StatusCode)
```

### Tasks.Move

Move uma tarefa existente para outro projeto, seção ou tarefa pai.

**Quando usar:** Use ao reorganizar quadros e fluxos de trabalho, transferindo a tarefa de destino único sem recriá-la nem perder histórico e comentários. Como altera estado remoto, a chamada não é repetida sozinha em caso de falha.

**Rota da API:** `POST /api/v1/tasks/{task_id}/move`

```go
func (s *TasksService) Move(ctx context.Context, taskID string, params TaskMove) (Task, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa que será movida. |
| `params.ProjectID` | `string` | Não | Move a tarefa para a raiz do projeto informado. |
| `params.SectionID` | `string` | Não | Move a tarefa para dentro da seção escolhida. |
| `params.ParentID` | `string` | Não | Transforma o item em subtarefa da tarefa indicada. |

**Retorno:** `(Task, *Response, error)`. A tarefa atualizada já no novo destino, os metadados da resposta HTTP e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único da tarefa em base32. |
| `UserID` | `string` | Código da conta proprietária da tarefa. |
| `ProjectID` | `string` | Código do projeto onde a tarefa está localizada. |
| `SectionID` | `string` | Código da seção que contém a tarefa, se pertencer a uma. |
| `ParentID` | `string` | Código da tarefa principal quando este item é uma subtarefa. |
| `Content` | `string` | Título principal da tarefa, com suporte a links em Markdown. |
| `Description` | `string` | Texto complementar com detalhes adicionais da tarefa. |
| `Priority` | `Priority` | Nível de prioridade na escala invertida do Todoist, de 4 (mais alta) até 1 (normal). |
| `Labels` | `[]string` | Nomes das etiquetas aplicadas à tarefa. |
| `Due` | `*Due` | Data de vencimento em um dos três formatos aceitos pelo Todoist, se definida. |
| `Deadline` | `*Deadline` | Prazo final fixo definido para a entrega, quando houver. |
| `Duration` | `*Duration` | Tempo estimado para realizar a tarefa, quando informado. |
| `Checked` | `bool` | Sinaliza se a tarefa já foi concluída. |
| `ChildOrder` | `int` | Posição da tarefa entre as tarefas irmãs no mesmo nível. |
| `DayOrder` | `int` | Posição de exibição da tarefa na visualização Hoje. |
| `OrderKey` | `string` | Chave de ordenação fracionária usada para classificar a tarefa. |
| `IsCollapsed` | `bool` | Mostra se as subtarefas estão recolhidas na interface. |
| `IsDeleted` | `bool` | Informa se a tarefa foi excluída. |
| `NoteCount` | `int` | Quantidade de comentários registrados na tarefa. |
| `CompletedCount` | `int` | Quantas vezes uma tarefa recorrente foi marcada como concluída. |
| `PostponedCount` | `int` | Número de vezes que o vencimento da tarefa foi adiado. |
| `AddedAt` | `string` | Data e hora de criação da tarefa no formato RFC 3339. |
| `UpdatedAt` | `string` | Momento da última alteração da tarefa no padrão RFC 3339. |
| `CompletedAt` | `string` | Momento da conclusão no padrão RFC 3339, preenchido quando finalizada. |
| `AddedByUID` | `string` | Código do usuário que criou a tarefa. |
| `AssignedByUID` | `string` | Código do usuário que atribuiu a tarefa a alguém. |
| `ResponsibleUID` | `string` | Código do colaborador responsável por executar a tarefa. |
| `CompletedByUID` | `string` | Código do usuário que concluiu a tarefa. |
| `Attribution` | `map[string]AttributionEntry` | Mapa de tipos de evento para informações de autoria e origem da ação. |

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
moved, resp, err := client.Tasks.Move(ctx, "6X7rM59763218900", todoist.TaskMove{
	SectionID: "70251843",
})
if err != nil {
	return err
}
fmt.Println(moved.ID, moved.SectionID, resp.StatusCode)
```

### Tasks.QuickAdd

Cria uma tarefa a partir de uma frase em linguagem natural interpretada pelo Todoist.

**Quando usar:** Bom para capturar entradas rápidas de usuários ou comandos de chat que já incluem data, projeto, etiquetas e prioridade no mesmo texto, podendo anexar nota e lembrete de uma vez. Por criar um registro novo, não há nova tentativa automática após erro.

**Rota da API:** `POST /api/v1/tasks/quick`

```go
func (s *TasksService) QuickAdd(ctx context.Context, params TaskQuickAdd) (QuickAddResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Text` | `string` | Sim | Frase obrigatória com o título e atributos reconhecidos pelo Todoist, como datas, projetos e etiquetas. |
| `params.Note` | `string` | Não | Comentário opcional anexado logo na criação da tarefa. |
| `params.Reminder` | `string` | Não | Texto opcional em linguagem natural para agendar um lembrete. |
| `params.AutoReminder` | `*bool` | Não | Adiciona automaticamente o lembrete padrão configurado na conta quando verdadeiro. |
| `params.Meta` | `*bool` | Não | Inclui metadados do analisador de texto na resposta quando verdadeiro. |

**Retorno:** `(QuickAddResponse, *Response, error)`. A tarefa criada com os campos interpretados, eventual comentário ou lembrete gerado, os metadados da resposta HTTP e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador opaco em base32 da nova tarefa. |
| `UserID` | `string` | Código do proprietário da tarefa. |
| `ProjectID` | `string` | Código do projeto onde a tarefa foi salva. |
| `SectionID` | `string` | Código da seção onde a tarefa foi inserida, se houver. |
| `ParentID` | `string` | Identificador da tarefa pai, se a nova tarefa for uma subtarefa. |
| `Content` | `string` | Título final da tarefa depois que datas, etiquetas e prioridades foram extraídas do texto. |
| `Description` | `string` | Texto detalhado gravado na descrição da tarefa. |
| `Priority` | `Priority` | Prioridade invertida do Todoist, de 4 (urgente) até 1 (normal). |
| `Labels` | `[]string` | Nomes das etiquetas reconhecidas no texto enviado. |
| `Due` | `*Due` | Data de vencimento interpretada pela Adição Rápida, quando presente. |
| `Deadline` | `*Deadline` | Prazo limite interpretado a partir do texto, se houver. |
| `Duration` | `*Duration` | Duração estimada extraída do texto, quando informada. |
| `Checked` | `bool` | Verdadeiro quando a tarefa já está marcada como concluída. |
| `ChildOrder` | `int` | Posição entre tarefas irmãs no mesmo nível. |
| `DayOrder` | `int` | Posição da tarefa na visualização Hoje. |
| `OrderKey` | `string` | Chave de ordenação fracionária, quando retornada pela API. |
| `IsCollapsed` | `bool` | Indica se as subtarefas aparecem recolhidas. |
| `IsDeleted` | `bool` | Informa se a tarefa foi excluída. |
| `NoteCount` | `int` | Quantidade atual de comentários anexados à tarefa. |
| `CompletedCount` | `int` | Quantas vezes essa tarefa recorrente já foi concluída. |
| `PostponedCount` | `int` | Quantas vezes a tarefa foi adiada. |
| `AddedAt` | `string` | Instante de criação da tarefa em RFC 3339. |
| `UpdatedAt` | `string` | Data e hora da última atualização em RFC 3339. |
| `CompletedAt` | `string` | Data e hora de conclusão em RFC 3339, quando finalizada. |
| `AddedByUID` | `string` | Identificador do usuário que cadastrou a tarefa. |
| `AssignedByUID` | `string` | Identificador de quem delegou a tarefa. |
| `ResponsibleUID` | `string` | Identificador da pessoa atribuída para executar a tarefa. |
| `CompletedByUID` | `string` | Código da pessoa que concluiu a tarefa. |
| `Attribution` | `map[string]AttributionEntry` | Mapa de eventos com metadados de origem da criação ou alteração. |
| `Note` | `*Comment` | Comentário criado junto com a tarefa quando um texto de nota foi enviado. |
| `Reminder` | `*Reminder` | Lembrete criado automaticamente junto com a tarefa, quando aplicável. |
| `Meta` | `json.RawMessage` | Metadados brutos do analisador, retornados apenas quando solicitados na chamada. |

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
autoReminder := true
created, resp, err := client.Tasks.QuickAdd(ctx, todoist.TaskQuickAdd{
	Text:         "Enviar relatório mensal amanhã às 10h #Financeiro p2",
	Note:         "Incluir o resumo das despesas operacionais.",
	AutoReminder: &autoReminder,
})
if err != nil {
	return err
}
fmt.Println(created.ID, created.Content, resp.StatusCode)
```

### Tasks.Reopen

Reabre uma tarefa que já havia sido marcada como concluída.

**Quando usar:** Aplique quando uma entrega precisa voltar para a fila ativa após revisão ou quando uma conclusão foi registrada por engano. Essa escrita não dispara retentativas automáticas.

**Rota da API:** `POST /api/v1/tasks/{task_id}/reopen`

```go
func (s *TasksService) Reopen(ctx context.Context, taskID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa concluída que voltará a ficar ativa. |

**Retorno:** `(*Response, error)`. Os metadados da resposta HTTP e o erro, caso a reabertura falhe.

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
resp, err := client.Tasks.Reopen(ctx, "6X7rM59763218900")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Tasks.Update

Atualiza campos específicos de uma tarefa existente sem sobrescrever o restante.

**Quando usar:** Ideal para alterar título, descrição, prioridade, etiquetas, responsável, prazo ou duração, ou limpar campos opcionais enviando valor nulo explícito. O cliente não refaz o envio automaticamente se ocorrer falha de rede.

**Rota da API:** `POST /api/v1/tasks/{task_id}`

```go
func (s *TasksService) Update(ctx context.Context, taskID string, params TaskUpdate) (Task, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa que receberá as alterações. |
| `params.Content` | `Optional[string]` | Não | Atualiza o título principal da tarefa. |
| `params.Description` | `Optional[string]` | Não | Altera ou apaga a descrição detalhada da tarefa. |
| `params.Labels` | `[]string` | Não | Substitui o conjunto completo de etiquetas quando fornecido. |
| `params.Priority` | `Optional[Priority]` | Não | Atualiza a prioridade na escala invertida do Todoist, de 4 até 1. |
| `params.AssigneeID` | `Optional[int64]` | Não | Troca o colaborador responsável ou remove a atribuição ao enviar nulo. |
| `params.DueString` | `Optional[string]` | Não | Atualiza o vencimento em linguagem natural ou remove a data com no date. |
| `params.DueDate` | `Optional[string]` | Não | Define uma data de dia inteiro em YYYY-MM-DD ou limpa com nulo. |
| `params.DueDatetime` | `Optional[string]` | Não | Define data e hora de vencimento ou limpa o agendamento com nulo. |
| `params.DueLang` | `Optional[string]` | Não | Código de duas letras do idioma usado ao interpretar a data em texto natural. |
| `params.DeadlineDate` | `Optional[string]` | Não | Define um prazo final no formato YYYY-MM-DD ou limpa o valor com nulo. |
| `params.Duration` | `Optional[int]` | Não | Altera ou limpa a quantidade de tempo estimada para a tarefa. |
| `params.DurationUnit` | `Optional[DurationUnit]` | Não | Altera ou limpa a unidade do tempo estimado entre minute e day. |
| `params.ChildOrder` | `*int` | Não | Ajusta a posição da tarefa entre os itens irmãos. |
| `params.DayOrder` | `*int` | Não | Reposiciona a tarefa dentro da visualização Hoje. |
| `params.IsCollapsed` | `Optional[bool]` | Não | Expande ou recolhe a exibição das subtarefas. |

**Retorno:** `(Task, *Response, error)`. A tarefa já com as modificações aplicadas, os metadados da resposta HTTP e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único da tarefa em base32. |
| `UserID` | `string` | Código da conta proprietária da tarefa. |
| `ProjectID` | `string` | Código do projeto onde a tarefa está localizada. |
| `SectionID` | `string` | Código da seção que contém a tarefa, se pertencer a uma. |
| `ParentID` | `string` | Código da tarefa principal quando este item é uma subtarefa. |
| `Content` | `string` | Título principal da tarefa, com suporte a links em Markdown. |
| `Description` | `string` | Texto complementar com detalhes adicionais da tarefa. |
| `Priority` | `Priority` | Nível de prioridade na escala invertida do Todoist, de 4 (mais alta) até 1 (normal). |
| `Labels` | `[]string` | Nomes das etiquetas aplicadas à tarefa. |
| `Due` | `*Due` | Data de vencimento em um dos três formatos aceitos pelo Todoist, se definida. |
| `Deadline` | `*Deadline` | Prazo final fixo definido para a entrega, quando houver. |
| `Duration` | `*Duration` | Tempo estimado para realizar a tarefa, quando informado. |
| `Checked` | `bool` | Sinaliza se a tarefa já foi concluída. |
| `ChildOrder` | `int` | Posição da tarefa entre as tarefas irmãs no mesmo nível. |
| `DayOrder` | `int` | Posição de exibição da tarefa na visualização Hoje. |
| `OrderKey` | `string` | Chave de ordenação fracionária usada para classificar a tarefa. |
| `IsCollapsed` | `bool` | Mostra se as subtarefas estão recolhidas na interface. |
| `IsDeleted` | `bool` | Informa se a tarefa foi excluída. |
| `NoteCount` | `int` | Quantidade de comentários registrados na tarefa. |
| `CompletedCount` | `int` | Quantas vezes uma tarefa recorrente foi marcada como concluída. |
| `PostponedCount` | `int` | Número de vezes que o vencimento da tarefa foi adiado. |
| `AddedAt` | `string` | Data e hora de criação da tarefa no formato RFC 3339. |
| `UpdatedAt` | `string` | Momento da última alteração da tarefa no padrão RFC 3339. |
| `CompletedAt` | `string` | Momento da conclusão no padrão RFC 3339, preenchido quando finalizada. |
| `AddedByUID` | `string` | Código do usuário que criou a tarefa. |
| `AssignedByUID` | `string` | Código do usuário que atribuiu a tarefa a alguém. |
| `ResponsibleUID` | `string` | Código do colaborador responsável por executar a tarefa. |
| `CompletedByUID` | `string` | Código do usuário que concluiu a tarefa. |
| `Attribution` | `map[string]AttributionEntry` | Mapa de tipos de evento para informações de autoria e origem da ação. |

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
updated, resp, err := client.Tasks.Update(ctx, "6X7rM59763218900", todoist.TaskUpdate{
	Content:     todoist.Some("Revisar proposta comercial da campanha"),
	Description: todoist.Some("Conferir prazos de entrega e tabela de valores."),
	Priority:    todoist.Some(todoist.Priority2),
	DueDate:     todoist.Some("2026-05-15"),
})
if err != nil {
	return err
}
fmt.Println(updated.ID, updated.Content, resp.StatusCode)
```

