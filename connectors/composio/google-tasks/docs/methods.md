# Referência de métodos do Google Tarefas (Composio) SDK para Go

SDK da Promovaweb para você integrar o Google Tarefas pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](#client)
  - [`Client.BatchExecute`](#clientbatchexecute): Dispara várias operações do Google Tarefas em um único lote, sem repetição automática e sem possibilidade de desfazer alterações já gravadas.
  - [`Client.BulkInsertTasks`](#clientbulkinserttasks): Cadastra várias tarefas em uma lista usando a ação legada em lote; prefira a execução em lote atual em integrações novas.
  - [`Client.ClearCompletedTasks`](#clientclearcompletedtasks): Limpa as tarefas concluídas de uma lista quando a confirmação explícita está ativada: as tarefas concluídas ficam ocultas e saem da listagem padrão, e a trava ConfirmClear evita limpar a lista por engano.
  - [`Client.ClearTasks`](#clientcleartasks): Executa a limpeza das tarefas concluídas da lista informada sem exigir trava prévia no cliente: as tarefas concluídas ficam ocultas e saem da listagem padrão.
  - [`Client.CompleteTask`](#clientcompletetask): Marca uma tarefa pendente como concluída e grava opcionalmente a data e hora exata de finalização em UTC.
  - [`Client.CreateTask`](#clientcreatetask): Valida todos os dados antes do envio, cria a tarefa principal preservando texto integral e cadastra em sequência eventuais subtarefas filhas.
  - [`Client.CreateTaskList`](#clientcreatetasklist): Abre uma nova lista de tarefas na conta conectada com o nome informado.
  - [`Client.DeleteTask`](#clientdeletetask): Exclui permanentemente uma tarefa específica da lista informada, sem opção de recuperação pela API.
  - [`Client.DeleteTaskList`](#clientdeletetasklist): Apaga definitivamente uma lista inteira e todas as tarefas contidas nela, sem trava de confirmação no cliente.
  - [`Client.EditTask`](#clientedittask): Altera parcialmente apenas os campos enviados de uma tarefa existente, preservando o restante das informações.
  - [`Client.EditTaskList`](#clientedittasklist): Renomeia parcialmente uma lista de tarefas existente informando apenas o novo título.
  - [`Client.GetTask`](#clientgettask): Busca os detalhes completos de uma única tarefa a partir do identificador dela e da lista proprietária.
  - [`Client.GetTaskList`](#clientgettasklist): Consulta os metadados de uma lista de tarefas específica pelo identificador.
  - [`Client.InsertTask`](#clientinserttask): Cadastra diretamente uma nova tarefa na lista informada, com suporte opcional a tarefa pai, posição entre irmãs e prazo.
  - [`Client.ListAllTasks`](#clientlistalltasks): Reúne tarefas de todas as listas da conta em uma única consulta, com filtros opcionais de prazo, conclusão, atualização e atribuição.
  - [`Client.ListDueTasks`](#clientlistduetasks): Busca tarefas pendentes até a data de referência e separa automaticamente o que vence hoje do que já está atrasado, sem distorção de fuso.
  - [`Client.ListTaskLists`](#clientlisttasklists): Enumera as listas de tarefas disponíveis na conta conectada, com controle de tamanho de página e cursor.
  - [`Client.ListTasks`](#clientlisttasks): Lista as tarefas de uma lista específica com suporte a paginação e filtros por prazo, conclusão, exclusão e última atualização.
  - [`Client.MoveTask`](#clientmovetask): Reordena uma tarefa dentro da mesma lista, transforma o item em subtarefa ou o transfere diretamente para outra lista.
  - [`Client.MoveTaskToList`](#clientmovetasktolist): Transfere uma tarefa entre duas listas e devolve o item já decodificado, com opção de definir tarefa pai ou irmã anterior no destino; tarefas recorrentes não podem mudar de lista.
  - [`Client.RemoveTaskList`](#clientremovetasklist): Exclui permanentemente uma lista de tarefas e todo o seu conteúdo somente quando a confirmação explícita está ativada.
  - [`Client.ReopenTask`](#clientreopentask): Retorna uma tarefa já concluída ao estado pendente para que volte a aparecer nas pendências abertas.
  - [`Client.UpdateTask`](#clientupdatetask): Atualiza campos de uma tarefa pela ação legada do pacote; prefira a edição parcial atual em códigos novos.
  - [`Client.UpdateTaskFull`](#clientupdatetaskfull): Substitui por completo todos os dados de uma tarefa existente com o conjunto de campos enviado.
  - [`Client.UpdateTaskList`](#clientupdatetasklist): Substitui o título de uma lista de tarefas existente informando o identificador e o novo nome obrigatório.
  - [`Client.Version`](#clientversion): Informa a versão do pacote de ferramentas do Google Tarefas atualmente fixada na instância do cliente.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Define o identificador padrão da conta conectada no Composio enviado em todas as chamadas do cliente.
  - [`WithUserID`](#withuserid): Configura o identificador padrão do usuário final no Composio repassado em todas as execuções de ferramentas.
  - [`WithVersion`](#withversion): Sobrescreve a versão padrão do pacote de ferramentas do Google Tarefas fixada nas chamadas ao Composio.
- [Funções auxiliares](#funções-auxiliares)
  - [`DateFromTime`](#datefromtime): Extrai ano, mês e dia de um instante preservando o fuso original, sem converter para UTC.
  - [`NewClient`](#newclient): Monta um cliente do Google Tarefas reaproveitando uma conexão já criada do Composio e aplicando opções opcionais.
  - [`NewClientFromEnv`](#newclientfromenv): Cria a conexão base do Composio e o cliente do Google Tarefas lendo as variáveis de ambiente configuradas no servidor.
  - [`NewDate`](#newdate): Constrói e valida uma data de calendário gregoriana a partir de ano, mês e dia.
  - [`ParseDate`](#parsedate): Lê uma data no padrão AAAA-MM-DD ou um timestamp RFC 3339 e extrai apenas a data de calendário sem deslocamento de fuso.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Client

Executa ações e fluxos de alto nível do Google Tarefas por meio de uma conexão autenticada no Composio.

### Client.BatchExecute

Dispara várias operações do Google Tarefas em um único lote, sem repetição automática e sem possibilidade de desfazer alterações já gravadas.

**Quando usar:** Ideal para rotinas noturnas que precisam criar, editar ou encerrar dezenas de tarefas de uma vez economizando chamadas ao Composio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchExecute(ctx context.Context, in BatchExecuteParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.Requests` | `[]json.RawMessage` | Sim | Lista de sub-requisições em JSON bruto a executar na chamada em lote. |
| `in.MaxRequests` | `*int64` | Não | Limite opcional de sub-requisições aceitas no mesmo lote. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado bruto da execução em lote com identificador de log, resposta HTTP do Composio e erro se houver falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
maxReq := int64(10)
res, _, err := client.BatchExecute(ctx, tasks.BatchExecuteParams{
	Requests: []json.RawMessage{
		json.RawMessage(`{"method":"POST","path":"/tasks/v1/lists/@default/tasks","body":{"title":"Revisar contrato"}}`),
	},
	MaxRequests: &maxReq,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.BulkInsertTasks

Cadastra várias tarefas em uma lista usando a ação legada em lote; prefira a execução em lote atual em integrações novas.

**Quando usar:** Mantido para compatibilidade com sistemas antigos que já montam cargas de importação no formato antigo do pacote de ferramentas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BulkInsertTasks(ctx context.Context, in BulkInsertTasksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.Tasks` | `[]json.RawMessage` | Sim | Objetos JSON brutos que descrevem cada tarefa a criar. |
| `in.BatchSize` | `*int64` | Não | Quantidade máxima de tarefas agrupadas por envio interno. |
| `in.TasklistID` | `string` | Sim | Identificador da lista de destino onde os itens serão gravados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado bruto da inserção em massa, resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
batchSize := int64(20)
res, _, err := client.BulkInsertTasks(ctx, tasks.BulkInsertTasksParams{
	TasklistID: tasks.DefaultTaskListID,
	Tasks: []json.RawMessage{
		json.RawMessage(`{"title":"Enviar proposta comercial"}`),
	},
	BatchSize: &batchSize,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ClearCompletedTasks

Limpa as tarefas concluídas de uma lista quando a confirmação explícita está ativada: as tarefas concluídas ficam ocultas e saem da listagem padrão, e a trava ConfirmClear evita limpar a lista por engano.

**Quando usar:** Quando quiser limpar a visualização padrão de uma lista cheia de tarefas já concluídas mantendo uma trava explícita no código antes de chamar a API.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ClearCompletedTasks(ctx context.Context, req ClearCompletedRequest) (ClearCompletedResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `req.TaskListID` | `string` | Sim | Identificador da lista cujas tarefas concluídas serão descartadas. |
| `req.ConfirmClear` | `bool` | Não | Ativa a confirmação exigida pelo SDK antes de limpar as concluídas (o SDK trata a operação como irreversível, enquanto a API oficial do Google Tasks marca os itens como ocultos). |

**Retorno:** `(ClearCompletedResult, error)`. Identificador da lista limpa, log de execução e JSON bruto da ferramenta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `TaskListID` | `string` | Identificador da lista que passou pela limpeza. |
| `LogID` | `string` | Identificador do registro de execução gerado pelo Composio para auditoria. |
| `Raw` | `json.RawMessage` | Resposta JSON original devolvida pela ferramenta. |

**Erros para tratar:**

- `ErrConfirmationRequired`: Retornado sem chamar a API quando a confirmação de limpeza não foi marcada como verdadeira. Ative a trava somente após confirmar a operação.
- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, err := client.ClearCompletedTasks(ctx, tasks.ClearCompletedRequest{
	TaskListID:   tasks.DefaultTaskListID,
	ConfirmClear: true,
})
if err != nil {
	return err
}
fmt.Println(res.TaskListID, res.LogID)
```

### Client.ClearTasks

Executa a limpeza das tarefas concluídas da lista informada sem exigir trava prévia no cliente: as tarefas concluídas ficam ocultas e saem da listagem padrão.

**Quando usar:** Quando já houver confirmação fora do cliente e você quiser ocultar da lista padrão todas as tarefas marcadas como concluídas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ClearTasks(ctx context.Context, in ClearTasksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.Tasklist` | `string` | Sim | Identificador da lista que terá os itens concluídos ocultados da listagem padrão. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Saída bruta da ferramenta no Composio, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.ClearTasks(ctx, tasks.ClearTasksParams{
	Tasklist: tasks.DefaultTaskListID,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CompleteTask

Marca uma tarefa pendente como concluída e grava opcionalmente a data e hora exata de finalização em UTC.

**Quando usar:** Aplicado quando um atendimento, entrega ou etapa interna termina no ERP e precisa refletir imediatamente no Google Tarefas do responsável.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CompleteTask(ctx context.Context, req CompleteTaskRequest) (TaskResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `req.TaskListID` | `string` | Não | Identificador da lista onde a tarefa está; quando vazio, usa a lista principal da conta. |
| `req.TaskID` | `string` | Sim | Identificador único da tarefa que será finalizada. |
| `req.CompletedAt` | `*time.Time` | Não | Instante opcional de conclusão convertido para UTC em RFC 3339. |

**Retorno:** `(TaskResult, error)`. Tarefa atualizada já decodificada junto com o log e o payload bruto do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Task` | `Task` | Dados decodificados da tarefa resultante. |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: A ferramenta concluiu a chamada, mas o retorno não trouxe um objeto de tarefa reconhecível. Confira o payload bruto e o log antes de repetir.
- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
completedAt := time.Date(2027, time.January, 15, 14, 30, 0, 0, time.UTC)
res, err := client.CompleteTask(ctx, tasks.CompleteTaskRequest{
	TaskListID:  tasks.DefaultTaskListID,
	TaskID:      "tsk_exemplo_01",
	CompletedAt: &completedAt,
})
if err != nil {
	return err
}
fmt.Println(res.Task.ID, res.Task.Status)
```

### Client.CreateTask

Valida todos os dados antes do envio, cria a tarefa principal preservando texto integral e cadastra em sequência eventuais subtarefas filhas.

**Quando usar:** Prático para checklists de onboarding ou ordens de serviço em que uma entrega principal nasce acompanhada de etapas filhas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateTask(ctx context.Context, req CreateTaskRequest) (CreateTaskResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `req.TaskListID` | `string` | Não | Lista de destino da criação; se omitida, aponta para a lista principal. |
| `req.Title` | `string` | Não | Título obrigatório da tarefa, preservado integralmente sem remover espaços. |
| `req.Notes` | `string` | Não | Descrição em texto simples mantida exatamente como informada. |
| `req.Due.Year` | `int` | Não | Ano com quatro dígitos entre 1 e 9999. |
| `req.Due.Month` | `time.Month` | Não | Mês do calendário gregoriano, de janeiro a dezembro. |
| `req.Due.Day` | `int` | Não | Dia do mês contado a partir de 1. |
| `req.ParentTaskID` | `string` | Não | Identificador de uma tarefa existente para cadastrar o novo item como subtarefa dela. |
| `req.PreviousTaskID` | `string` | Não | Identificador da tarefa irmã após a qual o novo item deve ser posicionado. |
| `req.Subtasks.Title` | `string` | Não | Título obrigatório da subtarefa, mantido exatamente como fornecido. |
| `req.Subtasks.Notes` | `string` | Não | Descrição em texto simples preservada sem alterações. |
| `req.Subtasks.Due.Year` | `int` | Não | Ano com quatro dígitos entre 1 e 9999. |
| `req.Subtasks.Due.Month` | `time.Month` | Não | Mês do calendário gregoriano, de janeiro a dezembro. |
| `req.Subtasks.Due.Day` | `int` | Não | Dia do mês contado a partir de 1. |

**Retorno:** `(CreateTaskResult, error)`. Tarefa principal criada, lista de subtarefas gravadas e histórico de logs e payloads; em falha parcial, devolve o que já foi criado junto com o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Task` | `Task` | Tarefa principal recém-criada e decodificada. |
| `Subtasks` | `[]Task` | Subtarefas criadas e decodificadas abaixo da tarefa principal. |
| `LogID` | `string` | Identificador de log da chamada mais recente feita ao Composio. |
| `LogIDs` | `[]string` | Todos os identificadores de log coletados na ordem em que as chamadas ocorreram. |
| `Raw` | `json.RawMessage` | Payload JSON bruto da última resposta recebida. |
| `Raws` | `[]json.RawMessage` | Todos os payloads JSON recebidos ao criar a tarefa principal e as subtarefas. |

**Erros para tratar:**

- `ErrInvalidDate`: Uma data de vencimento da tarefa principal ou de alguma subtarefa não é válida. Corrija o calendário antes de enviar novamente.
- `ErrTaskResultUncertain`: A criação retornou sucesso sem identificador da tarefa. Verifique a lista no Google Tarefas antes de tentar outra vez.
- `ErrUnrecognizedResponse`: A resposta do Composio não pôde ser interpretada como tarefa. Inspecione o conteúdo bruto e o log no resultado retornado.
- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
due, err := tasks.NewDate(2027, time.February, 10)
if err != nil {
	return err
}
res, err := client.CreateTask(ctx, tasks.CreateTaskRequest{
	TaskListID: tasks.DefaultTaskListID,
	Title:      "Fechar folha de pagamento",
	Notes:      "Conferir recibos com ana@example.com",
	Due:        &due,
	Subtasks: []tasks.SubtaskInput{
		{Title: "Validar horas extras"},
	},
})
if err != nil {
	return err
}
fmt.Println(res.Task.ID, len(res.Subtasks))
```

### Client.CreateTaskList

Abre uma nova lista de tarefas na conta conectada com o nome informado.

**Quando usar:** Serve para provisionar uma lista dedicada sempre que um novo projeto, cliente ou frente operacional é iniciado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateTaskList(ctx context.Context, in CreateTaskListParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.TasklistTitle` | `string` | Sim | Nome visível da nova lista a ser criada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Payload bruto da lista criada, resposta HTTP do Composio e erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.CreateTaskList(ctx, tasks.CreateTaskListParams{
	TasklistTitle: "Onboarding de clientes",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteTask

Exclui permanentemente uma tarefa específica da lista informada, sem opção de recuperação pela API.

**Quando usar:** Usado ao descartar pendências canceladas no fluxo comercial ou remover registros duplicados detectados pela sincronização.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteTask(ctx context.Context, in DeleteTaskParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.TaskID` | `string` | Sim | Identificador exclusivo da tarefa a apagar. |
| `in.TasklistID` | `string` | Sim | Identificador da lista que guarda a tarefa a apagar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Saída bruta da ferramenta de exclusão, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.DeleteTask(ctx, tasks.DeleteTaskParams{
	TasklistID: tasks.DefaultTaskListID,
	TaskID:     "tsk_exemplo_02",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteTaskList

Apaga definitivamente uma lista inteira e todas as tarefas contidas nela, sem trava de confirmação no cliente.

**Quando usar:** Acionado por integrações diretas que já exigiram confirmação do operador antes de encerrar um quadro de tarefas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteTaskList(ctx context.Context, in DeleteTaskListParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.TasklistID` | `string` | Sim | Identificador único da lista que será apagada definitivamente. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados brutos devolvidos pela ferramenta, resposta HTTP do Composio e erro se ocorrer.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.DeleteTaskList(ctx, tasks.DeleteTaskListParams{
	TasklistID: "lst_exemplo_02",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.EditTask

Altera parcialmente apenas os campos enviados de uma tarefa existente, preservando o restante das informações.

**Quando usar:** Adequado para atualizar título, prazo ou anotações de uma tarefa sem precisar reenviar o objeto completo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) EditTask(ctx context.Context, in EditTaskParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.ID` | `string` | Não | Identificador opcional do recurso no corpo enviado à ferramenta. |
| `in.Due` | `string` | Não | Novo prazo de vencimento opcional em formato RFC 3339. |
| `in.ETag` | `string` | Não | Marca de versão usada para controle de concorrência otimista. |
| `in.Notes` | `string` | Não | Texto descritivo atualizado da tarefa. |
| `in.Title` | `string` | Não | Novo título da tarefa. |
| `in.Hidden` | `*bool` | Não | Define se o item fica oculto na visualização padrão. |
| `in.Status` | `string` | Não | Situação atual da tarefa, como pendente ou concluída. |
| `in.Deleted` | `*bool` | Não | Sinalizador opcional que indica se o item está marcado como excluído. |
| `in.TaskID` | `string` | Sim | Identificador obrigatório da tarefa que será editada. |
| `in.Completed` | `string` | Não | Data e hora em RFC 3339 de quando a tarefa foi concluída. |
| `in.TasklistID` | `string` | Sim | Identificador obrigatório da lista que contém a tarefa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Saída bruta com o estado atualizado da tarefa, resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.EditTask(ctx, tasks.EditTaskParams{
	TasklistID: tasks.DefaultTaskListID,
	TaskID:     "tsk_exemplo_03",
	Title:      "Revisar contrato anual",
	Notes:      "Enviar minuta para ana@example.com",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.EditTaskList

Renomeia parcialmente uma lista de tarefas existente informando apenas o novo título.

**Quando usar:** Empregado quando um projeto muda de nome ou fase e a lista correspondente precisa refletir o título novo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) EditTaskList(ctx context.Context, in EditTaskListParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.TasklistID` | `string` | Sim | Identificador da lista que receberá a edição. |
| `in.UpdatedTitle` | `string` | Não | Novo nome desejado para a lista. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado bruto da ferramenta de edição, resposta HTTP e erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.EditTaskList(ctx, tasks.EditTaskListParams{
	TasklistID:   "lst_exemplo_01",
	UpdatedTitle: "Projetos do trimestre",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetTask

Busca os detalhes completos de uma única tarefa a partir do identificador dela e da lista proprietária.

**Quando usar:** Necessário para conferir prazo, status ou notas atuais antes de exibir a tarefa em tela ou aplicar uma alteração condicional.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetTask(ctx context.Context, in GetTaskParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.TaskID` | `string` | Sim | Identificador obrigatório da tarefa procurada. |
| `in.TasklistID` | `string` | Sim | Identificador obrigatório da lista onde a tarefa está armazenada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Saída bruta contendo o JSON da tarefa, resposta HTTP do Composio e erro se não encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetTask(ctx, tasks.GetTaskParams{
	TasklistID: tasks.DefaultTaskListID,
	TaskID:     "tsk_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetTaskList

Consulta os metadados de uma lista de tarefas específica pelo identificador.

**Quando usar:** Útil para validar se uma lista configurada no banco de dados ainda existe e obter o título atual dela.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetTaskList(ctx context.Context, in GetTaskListParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.TasklistID` | `string` | Sim | Identificador atribuído pelo Google Tarefas à lista consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Payload bruto da lista consultada, resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetTaskList(ctx, tasks.GetTaskListParams{
	TasklistID: "lst_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.InsertTask

Cadastra diretamente uma nova tarefa na lista informada, com suporte opcional a tarefa pai, posição entre irmãs e prazo.

**Quando usar:** Bom para integrações de baixo nível que precisam enviar campos extras da API original, como marca de versão ou estado inicial personalizado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertTask(ctx context.Context, in InsertTaskParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.ID` | `string` | Não | Identificador opcional do item no payload enviado. |
| `in.Due` | `string` | Não | Prazo opcional de entrega em formato RFC 3339. |
| `in.ETag` | `string` | Não | Marca de versão do recurso para controle de concorrência. |
| `in.Notes` | `string` | Não | Observações detalhadas anexadas à tarefa. |
| `in.Title` | `string` | Sim | Nome obrigatório da nova tarefa. |
| `in.Hidden` | `*bool` | Não | Controla se a tarefa fica oculta na visão padrão. |
| `in.Status` | `string` | Não | Estado inicial do item, como pendente ou concluído. |
| `in.Deleted` | `*bool` | Não | Marca opcional de exclusão lógica do item. |
| `in.Completed` | `string` | Não | Timestamp opcional de conclusão caso o item já nasça finalizado. |
| `in.TaskParent` | `string` | Não | Identificador de uma tarefa existente para criar o item como subtarefa. |
| `in.TasklistID` | `string` | Sim | Identificador obrigatório da lista que receberá a nova tarefa. |
| `in.TaskPrevious` | `string` | Não | Identificador de uma tarefa irmã para definir a posição logo após ela. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado bruto da inserção com log do Composio, resposta HTTP e erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.InsertTask(ctx, tasks.InsertTaskParams{
	TasklistID: tasks.DefaultTaskListID,
	Title:      "Preparar pauta semanal",
	Notes:      "Incluir indicadores de atendimento",
	Due:        "2027-02-12T00:00:00Z",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListAllTasks

Reúne tarefas de todas as listas da conta em uma única consulta, com filtros opcionais de prazo, conclusão, atualização e atribuição.

**Quando usar:** Indicado para construir visões consolidadas da agenda de trabalho sem iterar manualmente por cada lista da conta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAllTasks(ctx context.Context, in ListAllTasksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.DueMax` | `string` | Não | Filtra tarefas com vencimento igual ou anterior a este limite. |
| `in.DueMin` | `string` | Não | Filtra tarefas com vencimento igual ou posterior a este limite. |
| `in.ShowHidden` | `*bool` | Não | Quando verdadeiro, inclui tarefas ocultas da visão padrão. |
| `in.UpdatedMin` | `string` | Não | Traz apenas tarefas modificadas a partir deste instante. |
| `in.ShowDeleted` | `*bool` | Não | Quando verdadeiro, traz também tarefas marcadas como excluídas. |
| `in.CompletedMax` | `string` | Não | Inclui apenas tarefas concluídas até esta data e hora. |
| `in.CompletedMin` | `string` | Não | Inclui apenas tarefas concluídas a partir desta data e hora. |
| `in.ShowAssigned` | `*bool` | Não | Quando verdadeiro, acrescenta tarefas atribuídas ao usuário em outros apps do Google. |
| `in.ShowCompleted` | `*bool` | Não | Quando verdadeiro, mantém itens já concluídos na resposta. |
| `in.MaxTasksTotal` | `*int64` | Não | Teto rígido de tarefas retornadas na soma de todas as listas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Saída bruta com as tarefas agrupadas de todas as listas, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
showCompleted := false
maxTasks := int64(100)
res, _, err := client.ListAllTasks(ctx, tasks.ListAllTasksParams{
	ShowCompleted: &showCompleted,
	MaxTasksTotal: &maxTasks,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListDueTasks

Busca tarefas pendentes até a data de referência e separa automaticamente o que vence hoje do que já está atrasado, sem distorção de fuso.

**Quando usar:** Feito para resumos matinais, alertas de cobrança de prazo e dashboards de pendências do dia em uma lista ou em toda a conta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListDueTasks(ctx context.Context, req ListDueRequest) (DueTasksResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `req.TaskListID` | `string` | Não | Lista única a consultar com paginação; quando vazio, consulta todas as listas da conta. |
| `req.ReferenceDate.Year` | `int` | Não | Ano com quatro dígitos entre 1 e 9999. |
| `req.ReferenceDate.Month` | `time.Month` | Não | Mês do calendário gregoriano, de janeiro a dezembro. |
| `req.ReferenceDate.Day` | `int` | Não | Dia do mês contado a partir de 1. |
| `req.IncludeAssigned` | `bool` | Não | Inclui tarefas atribuídas via Google Docs ou Google Chat; aceito somente quando nenhuma lista específica é informada. |
| `req.MaxPages` | `int` | Não | Limite de páginas consultadas ao filtrar por uma lista específica; padrão de 50 páginas. |
| `req.PageSize` | `int64` | Não | Quantidade máxima de itens por página na leitura de uma lista específica. |
| `req.MaxTasksTotal` | `int64` | Não | Teto de itens ao buscar em todas as listas; recusado quando uma lista específica é informada. |

**Retorno:** `(DueTasksResult, error)`. Estrutura com tarefas do dia, atrasadas, quantidade de páginas lidas, indicador de truncamento e logs de execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ReferenceDate` | `Date` | Data de calendário adotada como hoje na separação entre vencimento no dia e atraso. |
| `Today` | `[]Task` | Tarefas abertas cujo vencimento coincide com a data de referência. |
| `Overdue` | `[]Task` | Tarefas abertas com vencimento anterior à data de referência. |
| `PagesRead` | `int` | Total de páginas efetivamente lidas durante a busca. |
| `Truncated` | `bool` | Indica se a busca parou por atingir o teto de páginas ou o limite do serviço. |
| `LogIDs` | `[]string` | Identificadores de log de todas as requisições feitas durante a consulta. |
| `Raw` | `json.RawMessage` | Payload JSON bruto da última chamada realizada. |
| `Raws` | `[]json.RawMessage` | Payloads JSON brutos de cada chamada executada na consulta. |

**Erros para tratar:**

- `ErrInvalidDate`: A data de referência informada não é válida no calendário. Corrija a data antes de consultar novamente.
- `ErrRepeatedPageToken`: A paginação devolveu um cursor repetido; os itens lidos até aquele ponto permanecem no resultado.
- `ErrUnrecognizedResponse`: A resposta da listagem veio em formato inesperado. Analise os payloads brutos e logs anexados ao resultado.
- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
ref, err := tasks.NewDate(2027, time.February, 10)
if err != nil {
	return err
}
res, err := client.ListDueTasks(ctx, tasks.ListDueRequest{
	TaskListID:    tasks.DefaultTaskListID,
	ReferenceDate: &ref,
	PageSize:      50,
})
if err != nil {
	return err
}
fmt.Println(len(res.Today), len(res.Overdue))
```

### Client.ListTaskLists

Enumera as listas de tarefas disponíveis na conta conectada, com controle de tamanho de página e cursor.

**Quando usar:** Usado ao carregar o seletor de listas na tela de configuração da integração ou mapear quadros existentes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListTaskLists(ctx context.Context, in ListTaskListsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.PageToken` | `string` | Não | Cursor da página anterior para buscar o próximo bloco de listas. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de listas devolvidas em uma página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Payload bruto contendo a página de listas e o cursor da próxima página, além da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
maxResults := int64(25)
res, _, err := client.ListTaskLists(ctx, tasks.ListTaskListsParams{
	MaxResults: &maxResults,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListTasks

Lista as tarefas de uma lista específica com suporte a paginação e filtros por prazo, conclusão, exclusão e última atualização.

**Quando usar:** Recomendado para sincronizações incrementais de uma lista específica ou exibição paginada de itens em interface web.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListTasks(ctx context.Context, in ListTasksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.DueMax` | `string` | Não | Descarta tarefas com vencimento posterior a esta data. |
| `in.DueMin` | `string` | Não | Descarta tarefas com vencimento anterior a esta data. |
| `in.PageToken` | `string` | Não | Cursor obtido em uma consulta anterior para avançar à página seguinte. |
| `in.MaxResults` | `*int64` | Não | Limite de itens retornados por página. |
| `in.ShowHidden` | `*bool` | Não | Inclui itens ocultos quando definido como verdadeiro. |
| `in.UpdatedMin` | `string` | Não | Limite inferior da última modificação, útil para sincronização incremental. |
| `in.ShowDeleted` | `*bool` | Não | Inclui itens excluídos quando definido como verdadeiro. |
| `in.TasklistID` | `string` | Sim | Identificador obrigatório da lista que será percorrida. |
| `in.CompletedMax` | `string` | Não | Descarta tarefas concluídas depois desta data e hora. |
| `in.CompletedMin` | `string` | Não | Descarta tarefas concluídas antes desta data e hora. |
| `in.ShowCompleted` | `*bool` | Não | Inclui itens concluídos quando definido como verdadeiro. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Saída bruta com os itens da página solicitada, resposta HTTP do Composio e erro se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
maxResults := int64(50)
showCompleted := false
res, _, err := client.ListTasks(ctx, tasks.ListTasksParams{
	TasklistID:    tasks.DefaultTaskListID,
	MaxResults:    &maxResults,
	ShowCompleted: &showCompleted,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.MoveTask

Reordena uma tarefa dentro da mesma lista, transforma o item em subtarefa ou o transfere diretamente para outra lista.

**Quando usar:** Atende arrastar e soltar em quadros de tarefas ou ajustes manuais de prioridade e hierarquia via chamada direta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MoveTask(ctx context.Context, in MoveTaskParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.Task` | `string` | Sim | Identificador obrigatório da tarefa que será deslocada. |
| `in.Parent` | `string` | Não | Identificador opcional da nova tarefa pai para aninhar o item. |
| `in.Previous` | `string` | Não | Identificador opcional da tarefa irmã imediatamente anterior na nova posição. |
| `in.Tasklist` | `string` | Sim | Identificador obrigatório da lista atual onde a tarefa se encontra. |
| `in.DestinationTasklist` | `string` | Não | Identificador opcional da lista de destino quando a tarefa muda de lista. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Saída bruta com a nova posição da tarefa, resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.MoveTask(ctx, tasks.MoveTaskParams{
	Tasklist:            tasks.DefaultTaskListID,
	Task:                "tsk_exemplo_04",
	DestinationTasklist: "lst_exemplo_02",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.MoveTaskToList

Transfere uma tarefa entre duas listas e devolve o item já decodificado, com opção de definir tarefa pai ou irmã anterior no destino; tarefas recorrentes não podem mudar de lista.

**Quando usar:** Indicado para mover demandas entre listas de triagem, execução e revisão em fluxos de trabalho multi-etapa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MoveTaskToList(ctx context.Context, req MoveTaskToListRequest) (TaskResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `req.SourceTaskListID` | `string` | Sim | Identificador obrigatório da lista de origem onde a tarefa está hoje. |
| `req.TaskID` | `string` | Sim | Identificador obrigatório da tarefa a transferir. |
| `req.DestinationTaskListID` | `string` | Sim | Identificador obrigatório da lista que vai receber a tarefa. |
| `req.ParentTaskID` | `string` | Não | Identificador opcional de uma tarefa pai dentro da lista de destino. |
| `req.PreviousTaskID` | `string` | Não | Identificador opcional de uma tarefa irmã para posicionar logo depois na lista de destino. |

**Retorno:** `(TaskResult, error)`. Tarefa decodificada na lista de destino, acompanhada do identificador de log e do JSON bruto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Task` | `Task` | Dados decodificados da tarefa resultante. |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: A movimentação foi executada, mas o retorno não pôde ser convertido em tarefa. Consulte o JSON bruto e o log no resultado.
- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, err := client.MoveTaskToList(ctx, tasks.MoveTaskToListRequest{
	SourceTaskListID:      tasks.DefaultTaskListID,
	TaskID:                "tsk_exemplo_04",
	DestinationTaskListID: "lst_exemplo_02",
})
if err != nil {
	return err
}
fmt.Println(res.Task.ID, res.Task.TaskListID)
```

### Client.RemoveTaskList

Exclui permanentemente uma lista de tarefas e todo o seu conteúdo somente quando a confirmação explícita está ativada.

**Quando usar:** Usado ao encerrar um projeto ou limpar listas temporárias com proteção extra contra exclusão acidental.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemoveTaskList(ctx context.Context, req RemoveTaskListRequest) (RemoveTaskListResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `req.TaskListID` | `string` | Sim | Identificador obrigatório da lista que será excluída. |
| `req.ConfirmDelete` | `bool` | Não | Trava obrigatória que deve ser verdadeira para autorizar a exclusão definitiva. |

**Retorno:** `(RemoveTaskListResult, error)`. Identificador da lista removida, log da execução e resposta JSON bruta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `TaskListID` | `string` | Identificador da lista que foi apagada. |
| `LogID` | `string` | Identificador do log de execução gravado pelo Composio. |
| `Raw` | `json.RawMessage` | Resposta JSON bruta devolvida pela ferramenta após a exclusão. |

**Erros para tratar:**

- `ErrConfirmationRequired`: A chamada foi bloqueada localmente porque a confirmação de exclusão não estava marcada como verdadeira. Habilite a confirmação apenas quando a remoção for desejada.
- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, err := client.RemoveTaskList(ctx, tasks.RemoveTaskListRequest{
	TaskListID:    "lst_exemplo_03",
	ConfirmDelete: true,
})
if err != nil {
	return err
}
fmt.Println(res.TaskListID, res.LogID)
```

### Client.ReopenTask

Retorna uma tarefa já concluída ao estado pendente para que volte a aparecer nas pendências abertas.

**Quando usar:** Aplicado quando uma entrega revisada precisa de ajustes ou um cliente reabre uma solicitação dada como encerrada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReopenTask(ctx context.Context, req ReopenTaskRequest) (TaskResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `req.TaskListID` | `string` | Não | Identificador da lista da tarefa; se omitido, usa a lista principal. |
| `req.TaskID` | `string` | Sim | Identificador obrigatório da tarefa que será reaberta. |

**Retorno:** `(TaskResult, error)`. Tarefa reaberta decodificada, junto com o log e o conteúdo bruto da execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Task` | `Task` | Dados decodificados da tarefa resultante. |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: A ferramenta respondeu com sucesso, porém o payload não trouxe um objeto de tarefa válido. Verifique o conteúdo bruto retornado.
- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, err := client.ReopenTask(ctx, tasks.ReopenTaskRequest{
	TaskListID: tasks.DefaultTaskListID,
	TaskID:     "tsk_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.Task.ID, res.Task.Status)
```

### Client.UpdateTask

Atualiza campos de uma tarefa pela ação legada do pacote; prefira a edição parcial atual em códigos novos.

**Quando usar:** Mantido para preservar integrações existentes que já operam com a assinatura antiga de atualização.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateTask(ctx context.Context, in UpdateTaskParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.Due` | `string` | Não | Data de vencimento no padrão RFC 3339. |
| `in.Notes` | `string` | Não | Texto explicativo da tarefa. |
| `in.Title` | `string` | Não | Título atualizado da tarefa. |
| `in.Status` | `string` | Não | Estado atualizado da tarefa. |
| `in.TaskID` | `string` | Sim | Identificador obrigatório da tarefa a modificar. |
| `in.Completed` | `string` | Não | Data e hora de conclusão no padrão RFC 3339. |
| `in.TasklistID` | `string` | Sim | Identificador obrigatório da lista proprietária. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Saída bruta da atualização, resposta HTTP do Composio e erro se ocorrer.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.UpdateTask(ctx, tasks.UpdateTaskParams{
	TasklistID: tasks.DefaultTaskListID,
	TaskID:     "tsk_exemplo_05",
	Title:      "Atualizar planilha de estoque",
	Status:     "needsAction",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateTaskFull

Substitui por completo todos os dados de uma tarefa existente com o conjunto de campos enviado.

**Quando usar:** Necessário quando o sistema local mantém o estado integral da tarefa e quer sobrescrever título, notas, links e hierarquia de uma vez.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateTaskFull(ctx context.Context, in UpdateTaskFullParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.ID` | `string` | Sim | Identificador obrigatório do recurso no corpo da substituição. |
| `in.Due` | `string` | Não | Prazo de vencimento completo da tarefa. |
| `in.ETag` | `string` | Não | Marca de versão para controle de concorrência. |
| `in.Links` | `[]json.RawMessage` | Não | Coleção opcional de links vinculados à tarefa em JSON bruto. |
| `in.Notes` | `string` | Não | Descrição completa que substituirá a anterior. |
| `in.Title` | `string` | Sim | Título obrigatório que substituirá o atual. |
| `in.Hidden` | `*bool` | Não | Define se a tarefa fica oculta na listagem padrão. |
| `in.Parent` | `string` | Não | Identificador da tarefa pai caso seja uma subtarefa. |
| `in.Status` | `string` | Não | Situação atual da tarefa após a substituição. |
| `in.Deleted` | `*bool` | Não | Define se a tarefa está marcada como excluída. |
| `in.TaskID` | `string` | Sim | Identificador obrigatório da tarefa alvo na lista. |
| `in.Position` | `string` | Não | Posição da tarefa entre os itens do mesmo nível. |
| `in.Completed` | `string` | Não | Data e hora de conclusão da tarefa em formato textual. |
| `in.TasklistID` | `string` | Sim | Identificador obrigatório da lista que contém a tarefa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado bruto da substituição completa, resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.UpdateTaskFull(ctx, tasks.UpdateTaskFullParams{
	TasklistID: tasks.DefaultTaskListID,
	TaskID:     "tsk_exemplo_06",
	ID:         "tsk_exemplo_06",
	Title:      "Concluir auditoria mensal",
	Notes:      "Relatorio aprovado pela diretoria",
	Status:     "needsAction",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateTaskList

Substitui o título de uma lista de tarefas existente informando o identificador e o novo nome obrigatório.

**Quando usar:** Adequado para sincronizar renomeações completas de quadros ou listas originadas no sistema principal da empresa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateTaskList(ctx context.Context, in UpdateTaskListParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o tempo limite da chamada ao Composio. |
| `in.Title` | `string` | Sim | Novo título obrigatório da lista. |
| `in.TasklistID` | `string` | Sim | Identificador obrigatório da lista a atualizar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Saída bruta da ferramenta de atualização, resposta HTTP do Composio e erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de auditoria gerado pelo Composio para esta chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON retornado pela ferramenta, pronto para decodificação. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão eventualmente devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.UpdateTaskList(ctx, tasks.UpdateTaskListParams{
	TasklistID: "lst_exemplo_01",
	Title:      "Operacoes diarias",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.Version

Informa a versão do pacote de ferramentas do Google Tarefas atualmente fixada na instância do cliente.

**Quando usar:** Útil para registrar em logs de inicialização ou diagnósticos qual versão do toolkit está em uso no ambiente.

**Rota da API:** Lê a versão configurada em memória no cliente, sem chamada de rede.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. Texto com a versão configurada no cliente.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
fmt.Println(client.Version())
```

## Opções de configuração

### WithConnectedAccountID

Define o identificador padrão da conta conectada no Composio enviado em todas as chamadas do cliente.

**Quando usar:** Usado quando o sistema opera com uma conta do Google Tarefas previamente vinculada no Composio para um cliente ou equipe.

```go
func WithConnectedAccountID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio da conta conectada no Composio. |

**Retorno:** `Option`. Opção de configuração aplicada na criação do cliente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := tasks.NewClient(cc, tasks.WithConnectedAccountID("ca_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Configura o identificador padrão do usuário final no Composio repassado em todas as execuções de ferramentas.

**Quando usar:** Necessário em aplicações multiusuário onde cada pessoa autentica a própria conta do Google Tarefas sob um identificador único.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio do usuário final no Composio. |

**Retorno:** `Option`. Opção de configuração aplicada na criação do cliente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := tasks.NewClient(cc, tasks.WithUserID("usr_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Sobrescreve a versão padrão do pacote de ferramentas do Google Tarefas fixada nas chamadas ao Composio.

**Quando usar:** Útil para testar ou fixar uma revisão específica do pacote de ferramentas durante atualizações controladas.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Texto não vazio com a versão desejada do pacote no Composio. |

**Retorno:** `Option`. Opção de configuração aplicada na criação do cliente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := tasks.NewClient(cc, tasks.WithVersion(tasks.DefaultVersion))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### DateFromTime

Extrai ano, mês e dia de um instante preservando o fuso original, sem converter para UTC.

**Quando usar:** Evita que datas próximas da meia-noite mudem de dia ao transformar o relógio local do usuário em prazo de tarefa.

```go
func DateFromTime(t time.Time) Date
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `t` | `time.Time` | Sim | Instante de origem do qual a data de calendário será extraída. |

**Retorno:** `Date`. Data de calendário pura correspondente ao instante recebido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Year` | `int` | Ano com quatro dígitos entre 1 e 9999. |
| `Month` | `time.Month` | Mês do calendário gregoriano, de janeiro a dezembro. |
| `Day` | `int` | Dia do mês contado a partir de 1. |

**Exemplo:**

```go
d := tasks.DateFromTime(time.Date(2027, time.March, 5, 22, 15, 0, 0, time.UTC))
fmt.Println(d.String())
```

### NewClient

Monta um cliente do Google Tarefas reaproveitando uma conexão já criada do Composio e aplicando opções opcionais.

**Quando usar:** Recomendado quando a aplicação já compartilha uma única conexão do Composio entre vários serviços integrados.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Conexão base autenticada do Composio usada para enviar as chamadas. |
| `opts` | `...Option` | Não | Opções opcionais para fixar conta conectada, usuário final ou versão do pacote de ferramentas. |

**Retorno:** `(*Client, error)`. Instância configurada do cliente pronta para uso concorrente, ou erro se a base ou alguma opção for inválida.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := tasks.NewClient(cc,
	tasks.WithConnectedAccountID("ca_exemplo_01"),
	tasks.WithUserID("usr_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Cria a conexão base do Composio e o cliente do Google Tarefas lendo as variáveis de ambiente configuradas no servidor.

**Quando usar:** Ideal para serviços de backend, filas e contêineres em que chaves e identificadores padrão chegam pelo ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções explícitas que sobrescrevem os valores lidos das variáveis de ambiente. |

**Retorno:** `(*Client, error)`. Cliente pronto para operar no Google Tarefas, ou erro quando faltar credencial ou houver opção inválida.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
c, err := tasks.NewClientFromEnv(
	tasks.WithConnectedAccountID("ca_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewDate

Constrói e valida uma data de calendário gregoriana a partir de ano, mês e dia.

**Quando usar:** Usado ao montar prazos vindos de formulários ou regras de negócio antes de enviá-los ao Google Tarefas.

```go
func NewDate(year int, month time.Month, day int) (Date, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `year` | `int` | Sim | Ano com quatro dígitos entre 1 e 9999. |
| `month` | `time.Month` | Sim | Mês do ano. |
| `day` | `int` | Sim | Dia do mês a partir de 1. |

**Retorno:** `(Date, error)`. Data válida pronta para comparação ou formatação, ou erro de data inválida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Year` | `int` | Ano com quatro dígitos entre 1 e 9999. |
| `Month` | `time.Month` | Mês do calendário gregoriano, de janeiro a dezembro. |
| `Day` | `int` | Dia do mês contado a partir de 1. |

**Erros para tratar:**

- `ErrInvalidDate`: Os valores informados não formam uma data real do calendário gregoriano, como 31 de fevereiro. Ajuste dia, mês e ano.
- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
d, err := tasks.NewDate(2027, time.April, 20)
if err != nil {
	return err
}
fmt.Println(d.RFC3339MidnightUTC())
```

### ParseDate

Lê uma data no padrão AAAA-MM-DD ou um timestamp RFC 3339 e extrai apenas a data de calendário sem deslocamento de fuso.

**Quando usar:** Prático para interpretar prazos recebidos em texto de APIs externas, planilhas ou respostas brutas do Google Tarefas.

```go
func ParseDate(raw string) (Date, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `raw` | `string` | Sim | Texto contendo a data em AAAA-MM-DD ou timestamp RFC 3339. |

**Retorno:** `(Date, error)`. Data de calendário validada ou erro se o formato ou o dia for inválido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Year` | `int` | Ano com quatro dígitos entre 1 e 9999. |
| `Month` | `time.Month` | Mês do calendário gregoriano, de janeiro a dezembro. |
| `Day` | `int` | Dia do mês contado a partir de 1. |

**Erros para tratar:**

- `ErrInvalidDate`: O texto não segue o padrão esperado ou representa uma data inexistente. Verifique a entrada antes de chamar novamente.
- `ErrProviderAPI`: A API do Google Tarefas recusou a operação (como permissão insuficiente, cota excedida ou item inexistente). Inspecione o código, o status HTTP e o registro de log antes de tentar de novo.
- `composio.ErrToolExecution`: O Composio falhou ao executar a ação da ferramenta, como conta conectada ausente ou argumento inválido. Confira o identificador de conta conectada, o usuário e o log de execução.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Verifique as credenciais configuradas no cliente base.
- `composio.ErrForbidden`: A credencial usada não tem permissão para chamar esta ferramenta no Composio (HTTP 403). Revise o projeto e os escopos da conexão.
- `composio.ErrRateLimited`: O limite de requisições foi atingido (HTTP 429). Aguarde o intervalo informado pelo servidor antes de enviar nova chamada.
- `composio.ErrServer`: Ocorreu uma instabilidade temporária na plataforma Composio (HTTP 5xx). Para leituras, tente novamente; para escritas, verifique se a alteração já foi gravada antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita, mas o corpo da resposta não pôde ser lido. Consulte a lista ou tarefa no Google Tarefas antes de repetir a chamada para evitar duplicidade.

**Exemplo:**

```go
d, err := tasks.ParseDate("2027-04-20T00:00:00.000Z")
if err != nil {
	return err
}
fmt.Println(d.String())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultTaskListID` | `"@default"` | Atalho oficial do Google Tarefas que aponta para a lista principal da conta conectada. |
| `DefaultVersion` | `"20261116_00"` | Versão fixada do pacote de ferramentas do Google Tarefas no Composio aplicada quando nenhuma versão personalizada é informada. |
| `SlugBatchExecute` | `"GOOGLETASKS_BATCH_EXECUTE"` | Identificador da ação do Composio para executar várias operações do Google Tarefas em um único lote. |
| `SlugBulkInsertTasks` | `"GOOGLETASKS_BULK_INSERT_TASKS"` | Identificador da ação legada do Composio para inserir tarefas em lote em uma lista. |
| `SlugClearTasks` | `"GOOGLETASKS_CLEAR_TASKS"` | Identificador da ação do Composio que oculta as tarefas concluídas de uma lista, retirando-as da listagem padrão. |
| `SlugCreateTaskList` | `"GOOGLETASKS_CREATE_TASK_LIST"` | Identificador da ação do Composio usada para criar uma nova lista de tarefas. |
| `SlugDeleteTask` | `"GOOGLETASKS_DELETE_TASK"` | Identificador da ação do Composio que remove definitivamente uma tarefa específica. |
| `SlugDeleteTaskList` | `"GOOGLETASKS_DELETE_TASK_LIST"` | Identificador da ação do Composio que exclui permanentemente uma lista de tarefas e todo o seu conteúdo. |
| `SlugEditTask` | `"GOOGLETASKS_PATCH_TASK"` | Identificador da ação do Composio que altera parcialmente os campos de uma tarefa. |
| `SlugEditTaskList` | `"GOOGLETASKS_PATCH_TASK_LIST"` | Identificador da ação do Composio que ajusta parcialmente o título de uma lista de tarefas. |
| `SlugGetTask` | `"GOOGLETASKS_GET_TASK"` | Identificador da ação do Composio para consultar os dados completos de uma única tarefa. |
| `SlugGetTaskList` | `"GOOGLETASKS_GET_TASK_LIST"` | Identificador da ação do Composio para consultar os dados de uma lista de tarefas pelo identificador. |
| `SlugInsertTask` | `"GOOGLETASKS_INSERT_TASK"` | Identificador da ação do Composio para cadastrar uma nova tarefa em uma lista. |
| `SlugListAllTasks` | `"GOOGLETASKS_LIST_ALL_TASKS"` | Identificador da ação do Composio que reúne tarefas de todas as listas da conta. |
| `SlugListTaskLists` | `"GOOGLETASKS_LIST_TASK_LISTS"` | Identificador da ação do Composio para listar as listas de tarefas disponíveis na conta. |
| `SlugListTasks` | `"GOOGLETASKS_LIST_TASKS"` | Identificador da ação do Composio para consultar as tarefas de uma lista específica. |
| `SlugMoveTask` | `"GOOGLETASKS_MOVE_TASK"` | Identificador da ação do Composio para reordenar uma tarefa ou transferi-la para outra lista. |
| `SlugUpdateTask` | `"GOOGLETASKS_UPDATE_TASK"` | Identificador da ação legada do Composio para atualizar uma tarefa existente. |
| `SlugUpdateTaskFull` | `"GOOGLETASKS_UPDATE_TASK_FULL"` | Identificador da ação do Composio que substitui por inteiro os dados de uma tarefa existente. |
| `SlugUpdateTaskList` | `"GOOGLETASKS_UPDATE_TASK_LIST"` | Identificador da ação do Composio para atualizar o título completo de uma lista de tarefas. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrConfirmationRequired` | Uma operação destrutiva foi chamada sem a confirmação explícita habilitada, e nenhuma requisição saiu para a API. Marque o campo de confirmação como verdadeiro somente após validar que a remoção é intencional. |
| `ErrInvalidDate` | A data informada não existe no calendário gregoriano ou não segue o formato esperado. Corrija ano, mês e dia ou envie uma data válida no padrão AAAA-MM-DD ou RFC 3339. |
| `ErrProviderAPI` | A falha veio da API do Google Tarefas durante a execução pelo Composio, e não da plataforma intermediária. Leia o código de erro, o status HTTP e o log retornado para corrigir permissões, limites ou identificadores. |
| `ErrRepeatedPageToken` | A paginação devolveu um cursor que já havia sido consultado na mesma chamada, interrompendo a leitura para evitar laço infinito. Aproveite os resultados parciais devolvidos e verifique a consistência da listagem antes de tentar de novo. |
| `ErrTaskResultUncertain` | A criação da tarefa foi aceita pelo serviço, mas a resposta voltou sem o identificador do item criado. Consulte a lista de tarefas antes de repetir a operação para não duplicar o registro. |
| `ErrUnrecognizedResponse` | A ferramenta respondeu com sucesso, porém o JSON devolvido não segue nenhum formato conhecido pelo cliente. Inspecione o conteúdo bruto e o identificador de log no resultado para diagnosticar a resposta. |

