# Tasks (Brevo SDK para Go)

Cria, lista, atualiza e remove tarefas de acompanhamento no CRM da Brevo.

### Tasks.Create

Cria uma nova tarefa no CRM da Brevo, podendo vinculá-la a contatos, empresas, negócios, responsável e lembrete.

**Quando usar:** Ao registrar uma ligação, reunião ou acompanhamento comercial ligado a um contato ou negócio no CRM.

**Rota da API:** `POST /crm/tasks`

```go
func (s *TasksService) Create(ctx context.Context, req CreateTaskParams) (StringIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.AssignToID` | `string` | Não | Identificador ou e-mail do usuário da conta responsável por executar a tarefa. |
| `req.CompaniesIDs` | `[]string` | Não | Lista de identificadores das empresas do CRM vinculadas a esta tarefa. |
| `req.ContactsIDs` | `[]int64` | Não | Lista de identificadores numéricos dos contatos do CRM vinculados a esta tarefa. |
| `req.Date` | `string` | Sim | Data e hora de vencimento programadas para a tarefa. |
| `req.DealsIDs` | `[]string` | Não | Lista de identificadores dos negócios (deals) do CRM vinculados a esta tarefa. |
| `req.Done` | `*bool` | Não | Indica se a tarefa já nasce marcada como concluída. |
| `req.Duration` | `*int64` | Não | Duração prevista da tarefa em milissegundos (por exemplo, 60000 para 1 minuto). |
| `req.Name` | `string` | Sim | Título descritivo da tarefa exibido no CRM. |
| `req.Notes` | `string` | Não | Anotações e detalhes adicionais sobre o que precisa ser feito na tarefa. |
| `req.Reminder.Types` | `[]string` | Sim | Canais pelos quais o lembrete da tarefa será enviado (por exemplo, e-mail ou notificação push). |
| `req.Reminder.Unit` | `string` | Sim | Unidade de tempo usada para calcular a antecedência do lembrete. |
| `req.Reminder.Value` | `int64` | Sim | Quantidade de unidades de tempo antes do vencimento para disparar o lembrete. |
| `req.TaskTypeID` | `string` | Sim | Identificador do tipo da tarefa (como ligação, e-mail ou reunião). |

**Retorno:** `(StringIDResult, *Response, error)`. Devolve o identificador em texto da tarefa criada (StringIDResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único em formato de texto do recurso criado ou referenciado. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Tasks.Create(ctx, brevo.CreateTaskParams{
	Name:        "Ligar para confirmar proposta",
	TaskTypeID:  "61a5cd07ca1347c82306ad09",
	Date:        "2026-06-15T14:00:00Z",
	ContactsIDs: []int64{101},
	Notes:       "Confirmar envio do contrato",
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Tasks.Delete

Exclui permanentemente uma tarefa do CRM. Esta ação não pode ser desfeita.

**Quando usar:** Para descartar uma atividade do CRM criada por engano ou cancelada de forma definitiva.

**Rota da API:** `DELETE /crm/tasks/{id}`

```go
func (s *TasksService) Delete(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador da tarefa do CRM que será excluída. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Tasks.Delete(ctx, "61a5ce58c5d4795761045990")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Tasks.Get

Consulta os detalhes completos de uma tarefa específica do CRM.

**Quando usar:** Antes de exibir ou editar uma atividade específica do CRM, trazendo prazo, notas e vínculos atuais.

**Rota da API:** `GET /crm/tasks/{id}`

```go
func (s *TasksService) Get(ctx context.Context, id string) (Task, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador da tarefa do CRM que você deseja consultar. |

**Retorno:** `(Task, *Response, error)`. Devolve os dados da tarefa encontrada (Task), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da tarefa no CRM. |
| `TaskTypeID` | `string` | Identificador do tipo de tarefa, como ligação, e-mail ou reunião. |
| `Name` | `string` | Título descritivo da tarefa exibido no CRM. |
| `CompaniesIDs` | `[]string` | Identificadores das empresas vinculadas a esta tarefa no CRM. |
| `DealsIDs` | `[]string` | Identificadores dos negócios (deals) vinculados a esta tarefa. |
| `ContactsIDs` | `[]int64` | Identificadores dos contatos vinculados a esta tarefa no CRM. |
| `AssignToID` | `string` | Identificador da conta do usuário responsável por executar a tarefa. |
| `Date` | `string` | Data e hora de vencimento programadas para a tarefa. |
| `Notes` | `string` | Anotações adicionais registradas na tarefa. |
| `Done` | `bool` | Indica se a tarefa já foi marcada como concluída. |
| `CreatedAt` | `string` | Data e hora em que a tarefa foi criada. |
| `UpdatedAt` | `string` | Data e hora da última atualização feita na tarefa. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
task, _, err := client.Tasks.Get(ctx, "61a5ce58c5d4795761045990")
if err != nil {
	return err
}
fmt.Println(task.Name, task.Done)
```

### Tasks.List

Lista as tarefas do CRM com filtros por período, responsável, tipo, situação e vínculos com contatos, empresas ou negócios.

**Quando usar:** Ao montar a agenda de atividades pendentes de um vendedor ou filtrar tarefas por cliente e período.

**Rota da API:** `GET /crm/tasks`

```go
func (s *TasksService) List(ctx context.Context, opts *TasksListOptions) (TasksListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.FilterType` | `string` | Não | Filtra as tarefas pelo identificador do tipo de tarefa. |
| `opts.FilterStatus` | `string` | Não | Filtra as tarefas conforme o status de conclusão (concluídas ou pendentes). |
| `opts.FilterDate` | `string` | Não | Filtra as tarefas por categoria de prazo (como atrasadas, hoje ou futuras). |
| `opts.FilterAssignTo` | `string` | Não | Filtra as tarefas atribuídas a um usuário específico da conta. |
| `opts.FilterContacts` | `string` | Não | Filtra as tarefas vinculadas a determinados contatos do CRM. |
| `opts.FilterDeals` | `string` | Não | Filtra as tarefas vinculadas a determinados negócios do CRM. |
| `opts.FilterCompanies` | `string` | Não | Filtra as tarefas vinculadas a determinadas empresas do CRM. |
| `opts.DateFrom` | `*int64` | Não | Carimbo de data inicial (timestamp numérico) para filtrar tarefas a partir desse momento. |
| `opts.DateTo` | `*int64` | Não | Carimbo de data final (timestamp numérico) para filtrar tarefas até esse momento. |
| `opts.Offset` | `*int64` | Não | Índice inicial da paginação para percorrer os resultados. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de tarefas retornadas por página. |
| `opts.Sort` | `string` | Não | Direção de ordenação dos resultados retornados. |
| `opts.SortBy` | `string` | Não | Campo pelo qual a lista de tarefas deve ser ordenada. |

**Retorno:** `(TasksListResult, *Response, error)`. Devolve a lista de tarefas encontradas (TasksListResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]Task` | Lista de tarefas encontradas conforme os filtros informados. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.Tasks.List(ctx, &brevo.TasksListOptions{
	FilterStatus: "undone",
	Limit:        &limit,
	Sort:         "asc",
})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Tasks.ListTypes

Lista todos os tipos de tarefa configurados no CRM (como ligação, reunião ou e-mail) para uso na criação e filtragem de tarefas.

**Quando usar:** Antes de cadastrar ou filtrar atividades, para descobrir os identificadores dos tipos disponíveis na conta.

**Rota da API:** `GET /crm/tasktypes`

```go
func (s *TasksService) ListTypes(ctx context.Context) ([]TasksListTypesResultItem, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `([]TasksListTypesResultItem, *Response, error)`. Devolve a lista de tipos de tarefa disponíveis ([]TasksListTypesResultItem), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do tipo de tarefa. |
| `Title` | `string` | Nome exibido na interface para este tipo de tarefa. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
types, _, err := client.Tasks.ListTypes(ctx)
if err != nil {
	return err
}
fmt.Println(len(types))
```

### Tasks.Update

Atualiza os campos de uma tarefa existente no CRM, como prazo, responsável, notas, lembrete ou status de conclusão.

**Quando usar:** Para remarcar o prazo, trocar o responsável, anotar o resultado ou marcar uma atividade do CRM como concluída.

**Rota da API:** `PATCH /crm/tasks/{id}`

```go
func (s *TasksService) Update(ctx context.Context, id string, req UpdateTaskParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador da tarefa do CRM que será atualizada. |
| `req.AssignToID` | `string` | Não | Novo identificador ou e-mail do usuário responsável pela tarefa. |
| `req.CompaniesIDs` | `[]string` | Não | Lista atualizada de identificadores das empresas vinculadas à tarefa. |
| `req.ContactsIDs` | `[]int64` | Não | Lista atualizada de identificadores numéricos dos contatos vinculados à tarefa. |
| `req.Date` | `string` | Não | Nova data e hora de vencimento da tarefa. |
| `req.DealsIDs` | `[]string` | Não | Lista atualizada de identificadores dos negócios vinculados à tarefa. |
| `req.Done` | `*bool` | Não | Atualiza se a tarefa está concluída (true) ou pendente (false). |
| `req.Duration` | `*int64` | Não | Nova duração prevista da tarefa em milissegundos (60000 equivale a 1 minuto). |
| `req.Name` | `string` | Não | Novo título da tarefa. |
| `req.Notes` | `string` | Não | Novas anotações ou observações registradas na tarefa. |
| `req.Reminder.Types` | `[]string` | Sim | Novos canais de envio para o lembrete da tarefa (como e-mail ou push). |
| `req.Reminder.Unit` | `string` | Sim | Nova unidade de tempo para a antecedência do lembrete. |
| `req.Reminder.Value` | `int64` | Sim | Nova quantidade de tempo antes da tarefa para enviar o lembrete. |
| `req.TaskTypeID` | `string` | Não | Novo identificador do tipo da tarefa. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
done := true
resp, err := client.Tasks.Update(ctx, "61a5ce58c5d4795761045990", brevo.UpdateTaskParams{
	Done:  &done,
	Notes: "Contato realizado e proposta aceita",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

