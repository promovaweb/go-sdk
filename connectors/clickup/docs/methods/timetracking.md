# TimeTracking (ClickUp SDK para Go)

Registra, inicia, para, consulta, edita, etiqueta e remove apontamentos de tempo no workspace.

### TimeTracking.AddTags

Aplica uma ou mais etiquetas em lote sobre registros de tempo já existentes no workspace.

**Quando usar:** Útil ao classificar apontamentos de horas para faturamento, centro de custo ou auditoria financeira.

**Rota da API:** `POST /v2/team/{team_id}/time_entries/tags`

```go
func (s *TimeTrackingService) AddTags(ctx context.Context, workspaceID string, req TimeTrackingAddTagsRequest) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.TimeEntryIDs` | `[]string` | Não | Identificadores dos registros de tempo que receberão as etiquetas. |
| `req.Tags.Name` | `string` | Não | Texto exibido na etiqueta. |
| `req.Tags.TagFg` | `string` | Não | Cor hexadecimal do texto da etiqueta. |
| `req.Tags.TagBg` | `string` | Não | Cor hexadecimal de fundo da etiqueta. |
| `req.Tags.Creator` | `FlexInt` | Não | Identificador numérico do usuário que criou a etiqueta. |
| `req.Tags.ProjectID` | `StringID` | Não | Identificador do espaço dono da etiqueta, quando presente. |

**Retorno:** `(*Response, error)`. Retorna os metadados da resposta HTTP confirmando a inclusão das etiquetas nos apontamentos informados.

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
resp, err := client.TimeTracking.AddTags(ctx, "9010001", clickup.TimeTrackingAddTagsRequest{
	TimeEntryIDs: []string{"384910201"},
	Tags: []clickup.Tag{
		{Name: "faturavel", TagFg: "#FFFFFF", TagBg: "#16A34A"},
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### TimeTracking.Create

Registra manualmente um lançamento de tempo concluído no workspace, podendo vinculá-lo a uma tarefa, marcar como faturável e informar início e duração.

**Quando usar:** Use para importar horas trabalhadas de sistemas externos ou lançar apontamentos retroativos sem usar o cronômetro ao vivo.

**Rota da API:** `POST /v2/team/{team_Id}/time_entries`

```go
func (s *TimeTrackingService) Create(ctx context.Context, workspaceID string, req TimeTrackingCreateRequest, opts *TimeTrackingCreateOptions) (TimeEntry, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Description` | `*string` | Não | Nota explicativa sobre a atividade realizada. |
| `req.Tags.Name` | `string` | Não | Texto exibido na nova etiqueta. |
| `req.Tags.TagFg` | `string` | Não | Cor hexadecimal do texto da etiqueta. |
| `req.Tags.TagBg` | `string` | Não | Cor hexadecimal de fundo da etiqueta. |
| `req.Start` | `int64` | Não | Instante de início do lançamento em milissegundos. |
| `req.Stop` | `*int64` | Não | Instante alternativo de parada em milissegundos, substituível pela duração. |
| `req.End` | `*int64` | Não | Instante de término do lançamento em milissegundos. |
| `req.Billable` | `*bool` | Não | Define se o tempo lançado deve ser marcado como faturável. |
| `req.Duration` | `int64` | Não | Duração em milissegundos, ignorada quando início e término são informados juntos. |
| `req.Assignee` | `*int64` | Não | Identificador numérico do usuário dono do registro; administradores podem lançar para outros membros. |
| `req.Tid` | `*string` | Não | Identificador opcional da tarefa à qual o registro de tempo ficará vinculado. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(TimeEntry, *Response, error)`. Retorna o lançamento de tempo criado com identificador, duração, usuário e tarefa vinculada, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do registro de tempo. |
| `Task` | `*TimeEntryTask` | Resumo da tarefa associada ao lançamento, quando houver vínculo. |
| `Wid` | `StringID` | Identificador do espaço de trabalho ao qual o lançamento pertence. |
| `User` | `User` | Usuário que registrou o tempo. |
| `Billable` | `bool` | Indica se o tempo registrado é faturável. |
| `Start` | `EpochMillis` | Instante em milissegundos em que o período registrado começou. |
| `End` | `EpochMillis` | Instante em milissegundos em que o período registrado terminou. |
| `Duration` | `FlexInt` | Duração do lançamento em milissegundos, assumindo valor negativo enquanto um cronômetro está ativo. |
| `Description` | `string` | Anotação descritiva sobre o trabalho realizado no período. |
| `Tags` | `[]Tag` | Etiquetas aplicadas diretamente ao registro de tempo. |
| `Source` | `string` | Origem ou aplicativo cliente que gerou o registro de tempo. |
| `At` | `EpochMillis` | Instante em milissegundos da última atualização do registro de tempo. |
| `IsLocked` | `bool` | Indica se o lançamento está bloqueado por uma folha de ponto fechada ou aprovada. |
| `ApprovalID` | `StringID` | Identificador do registro de aprovação vinculado ao lançamento. |
| `Approval` | `*TimeEntryApproval` | Metadados de aprovação da folha de ponto associados ao registro, quando presentes. |
| `TaskLocation` | `*TimeEntryTaskLocation` | Localização hierárquica de espaço, pasta e lista da tarefa vinculada. |
| `TaskTags` | `[]Tag` | Etiquetas presentes na tarefa associada ao lançamento. |
| `TaskURL` | `string` | Link web direto para a tarefa vinculada ao registro de tempo. |
| `Assignee` | `FlexInt` | Identificador numérico do usuário atribuído em respostas diretas de criação de registro de tempo. |
| `TID` | `StringID` | Identificador da tarefa vinculada retornado em respostas diretas de criação. |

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
desc := "Desenvolvimento da integração de pedidos"
billable := true
tid := "86abc1234"
entry, _, err := client.TimeTracking.Create(ctx, "9010001", clickup.TimeTrackingCreateRequest{
	Description: &desc,
	Start:       1735732800000,
	Duration:    3600000,
	Billable:    &billable,
	Tid:         &tid,
}, nil)
if err != nil {
	return err
}
fmt.Println(entry.ID, entry.Duration)
```

### TimeTracking.Delete

Apaga permanentemente um lançamento de tempo do workspace. Essa remoção não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Acione para remover apontamentos duplicados ou lançados por engano antes do fechamento de horas.

**Rota da API:** `DELETE /v2/team/{team_id}/time_entries/{timer_id}`

```go
func (s *TimeTrackingService) Delete(ctx context.Context, workspaceID string, timerID string) (TimeEntryResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `timerID` | `string` | Sim | Identificador do lançamento de tempo que será excluído. |

**Retorno:** `(TimeEntryResponse, *Response, error)`. Retorna os dados do lançamento removido e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `TimeEntry` | Dados completos do registro de tempo. |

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
res, _, err := client.TimeTracking.Delete(ctx, "9010001", "384910201")
if err != nil {
	return err
}
fmt.Println(res.Data.ID)
```

### TimeTracking.DeleteLegacyTaskTime

Remove permanentemente um intervalo de tempo registrado pelo modelo legado de controle de horas em tarefa. A exclusão não pode ser desfeita e não é repetida automaticamente; o ClickUp recomenda migrar para os recursos modernos de controle de tempo.

**Quando usar:** Mantenha apenas em integrações antigas que ainda operam sobre intervalos do modelo legado vinculados diretamente à tarefa.

**Rota da API:** `DELETE /v2/task/{task_id}/time/{interval_id}`

```go
func (s *TimeTrackingService) DeleteLegacyTaskTime(ctx context.Context, taskID string, intervalID string, opts *TimeTrackingDeleteLegacyTaskTimeOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa à qual o intervalo pertence. |
| `intervalID` | `string` | Sim | Identificador do intervalo de tempo legado que será removido. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(*Response, error)`. Retorna os metadados da resposta HTTP confirmando a exclusão do intervalo legado.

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
resp, err := client.TimeTracking.DeleteLegacyTaskTime(ctx, "86abc1234", "99887766", nil)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### TimeTracking.Get

Obtém os detalhes completos de um lançamento de tempo específico, com opção de incluir etiquetas da tarefa, nomes de localização e histórico de aprovação.

**Quando usar:** Consulte ao auditar um apontamento individual ou exibir os detalhes de uma sessão de trabalho.

**Rota da API:** `GET /v2/team/{team_id}/time_entries/{timer_id}`

```go
func (s *TimeTrackingService) Get(ctx context.Context, workspaceID string, timerID string, opts *TimeTrackingGetOptions) (TimeEntryResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `timerID` | `string` | Sim | Identificador do lançamento de tempo a ser consultado. |
| `opts.IncludeTaskTags` | `*bool` | Não | Quando verdadeiro, inclui as etiquetas da tarefa associada. |
| `opts.IncludeLocationNames` | `*bool` | Não | Quando verdadeiro, preenche os nomes de lista, pasta e espaço da tarefa vinculada. |
| `opts.IncludeApprovalHistory` | `*bool` | Não | Quando verdadeiro, inclui o histórico de decisões de aprovação. |
| `opts.IncludeApprovalDetails` | `*bool` | Não | Quando verdadeiro, inclui os dados de aprovação da folha de ponto. |

**Retorno:** `(TimeEntryResponse, *Response, error)`. Retorna o registro de tempo com início, término, duração, descrição, usuário e tarefa associada, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `TimeEntry` | Dados completos do registro de tempo. |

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
includeTags := true
res, _, err := client.TimeTracking.Get(ctx, "9010001", "384910201", &clickup.TimeTrackingGetOptions{
	IncludeTaskTags: &includeTags,
})
if err != nil {
	return err
}
fmt.Println(res.Data.ID, res.Data.Description)
```

### TimeTracking.History

Recupera o histórico de alterações feitas em um lançamento de tempo, mostrando cada campo modificado, valor anterior, novo valor e data.

**Quando usar:** Indicado para auditorias de folha de ponto, conferência de horas faturáveis e rastreio de ajustes manuais.

**Rota da API:** `GET /v2/team/{team_id}/time_entries/{timer_id}/history`

```go
func (s *TimeTrackingService) History(ctx context.Context, workspaceID string, timerID string) (TimeEntryHistoryResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `timerID` | `string` | Sim | Identificador do lançamento de tempo cujo histórico de edições será consultado. |

**Retorno:** `(TimeEntryHistoryResponse, *Response, error)`. Retorna a lista cronológica de alterações registradas para o lançamento e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]TimeEntryHistoryItem` | Registros de auditoria em ordem cronológica para o lançamento consultado. |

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
res, _, err := client.TimeTracking.History(ctx, "9010001", "384910201")
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### TimeTracking.List

Lista os lançamentos de tempo de um workspace dentro de um intervalo de datas, com filtros por responsável, espaço, pasta, lista, tarefa ou caráter faturável.

**Quando usar:** Essencial para gerar relatórios mensais de horas, fechar faturas de clientes ou consolidar produtividade da equipe.

**Rota da API:** `GET /v2/team/{team_Id}/time_entries`

```go
func (s *TimeTrackingService) List(ctx context.Context, workspaceID string, opts *TimeTrackingListOptions) (TimeEntriesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |
| `opts.StartDate` | `*float64` | Não | Limite inicial do intervalo consultado, em milissegundos. |
| `opts.EndDate` | `*float64` | Não | Limite final do intervalo consultado, em milissegundos. |
| `opts.Assignee` | `*float64` | Não | Identificador numérico de usuário para filtrar lançamentos de uma pessoa específica. |
| `opts.IncludeTaskTags` | `*bool` | Não | Quando verdadeiro, retorna também as etiquetas da tarefa vinculada. |
| `opts.IncludeLocationNames` | `*bool` | Não | Quando verdadeiro, inclui os nomes de espaço, pasta e lista da tarefa associada. |
| `opts.IncludeApprovalHistory` | `*bool` | Não | Quando verdadeiro, retorna o histórico de aprovação de cada lançamento. |
| `opts.IncludeApprovalDetails` | `*bool` | Não | Quando verdadeiro, retorna os detalhes de aprovação de cada lançamento. |
| `opts.SpaceID` | `*float64` | Não | Identificador numérico de espaço para restringir os registros retornados. |
| `opts.FolderID` | `*float64` | Não | Identificador numérico de pasta para restringir os registros retornados. |
| `opts.ListID` | `*float64` | Não | Identificador numérico de lista para restringir os registros retornados. |
| `opts.TaskID` | `string` | Não | Identificador de tarefa para listar apenas lançamentos ligados a ela. |
| `opts.IsBillable` | `*bool` | Não | Filtra registros faturáveis ou não faturáveis quando preenchido. |

**Retorno:** `(TimeEntriesResponse, *Response, error)`. Retorna a lista de lançamentos de tempo compatíveis com os filtros informados e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]TimeEntry` | Registros de tempo que atendem aos filtros informados. |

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
billable := true
res, _, err := client.TimeTracking.List(ctx, "9010001", &clickup.TimeTrackingListOptions{
	IsBillable: &billable,
})
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### TimeTracking.ListLegacyTaskTime

Consulta os intervalos de tempo rastreados em uma tarefa usando o formato legado. Para novos projetos, o ClickUp recomenda usar os recursos modernos de controle de tempo.

**Quando usar:** Use somente ao dar manutenção em relatórios antigos que ainda dependem do agrupamento legado por tarefa.

**Rota da API:** `GET /v2/task/{task_id}/time`

```go
func (s *TimeTrackingService) ListLegacyTaskTime(ctx context.Context, taskID string, opts *TimeTrackingListLegacyTaskTimeOptions) (LegacyTaskTimeResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa cujos registros legados de tempo serão listados. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(LegacyTaskTimeResponse, *Response, error)`. Retorna os registros de tempo legado agrupados por usuário, com total acumulado e intervalos, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]LegacyTaskTimeEntry` | Registros de tempo agrupados por usuário. |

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
res, _, err := client.TimeTracking.ListLegacyTaskTime(ctx, "86abc1234", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### TimeTracking.ListTags

Lista todas as etiquetas já utilizadas em lançamentos de tempo dentro do workspace.

**Quando usar:** Consulte para reaproveitar rótulos padronizados de faturamento ou categorias de esforço em novos apontamentos.

**Rota da API:** `GET /v2/team/{team_id}/time_entries/tags`

```go
func (s *TimeTrackingService) ListTags(ctx context.Context, workspaceID string) (TimeEntryTagsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |

**Retorno:** `(TimeEntryTagsResponse, *Response, error)`. Retorna a coleção de etiquetas de apontamento de tempo com nome e cores, junto com a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]Tag` | Conjunto de etiquetas disponíveis para lançamentos de tempo. |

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
res, _, err := client.TimeTracking.ListTags(ctx, "9010001")
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### TimeTracking.RemoveTags

Remove etiquetas em lote de um conjunto de lançamentos de tempo. A exclusão não é repetida automaticamente em caso de falha.

**Quando usar:** Aplique ao corrigir classificações incorretas em apontamentos de horas antes de fechar um relatório financeiro.

**Rota da API:** `DELETE /v2/team/{team_id}/time_entries/tags`

```go
func (s *TimeTrackingService) RemoveTags(ctx context.Context, workspaceID string, req TimeTrackingAddTagsRequest) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.TimeEntryIDs` | `[]string` | Não | Identificadores dos registros de tempo que receberão as etiquetas. |
| `req.Tags.Name` | `string` | Não | Texto exibido na etiqueta. |
| `req.Tags.TagFg` | `string` | Não | Cor hexadecimal do texto da etiqueta. |
| `req.Tags.TagBg` | `string` | Não | Cor hexadecimal de fundo da etiqueta. |
| `req.Tags.Creator` | `FlexInt` | Não | Identificador numérico do usuário que criou a etiqueta. |
| `req.Tags.ProjectID` | `StringID` | Não | Identificador do espaço dono da etiqueta, quando presente. |

**Retorno:** `(*Response, error)`. Retorna os metadados da resposta HTTP confirmando a retirada das etiquetas dos lançamentos.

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
resp, err := client.TimeTracking.RemoveTags(ctx, "9010001", clickup.TimeTrackingAddTagsRequest{
	TimeEntryIDs: []string{"384910201"},
	Tags: []clickup.Tag{
		{Name: "faturavel"},
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### TimeTracking.RenameTag

Renomeia e atualiza as cores de uma etiqueta usada nos lançamentos de tempo em todo o workspace.

**Quando usar:** Útil para padronizar nomes de centros de custo ou corrigir grafia sem editar apontamento por apontamento.

**Rota da API:** `PUT /v2/team/{team_id}/time_entries/tags`

```go
func (s *TimeTrackingService) RenameTag(ctx context.Context, workspaceID string, req TimeTrackingRenameTagRequest) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Name` | `string` | Não | Nome atual da etiqueta que será alterada. |
| `req.NewName` | `string` | Não | Novo nome a atribuir à etiqueta. |
| `req.TagBg` | `string` | Não | Nova cor de fundo da etiqueta em formato hexadecimal. |
| `req.TagFg` | `string` | Não | Nova cor do texto da etiqueta em formato hexadecimal. |

**Retorno:** `(*Response, error)`. Retorna os metadados da resposta HTTP confirmando a atualização global da etiqueta de tempo.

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
resp, err := client.TimeTracking.RenameTag(ctx, "9010001", clickup.TimeTrackingRenameTagRequest{
	Name:    "suporte",
	NewName: "suporte-n2",
	TagFg:   "#FFFFFF",
	TagBg:   "#1D4ED8",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### TimeTracking.Running

Verifica qual cronômetro está rodando no momento para o usuário autenticado ou para um responsável específico.

**Quando usar:** Use em aplicativos de desktop, barras de status ou bots para exibir se existe uma contagem de tempo ativa agora.

**Rota da API:** `GET /v2/team/{team_id}/time_entries/current`

```go
func (s *TimeTrackingService) Running(ctx context.Context, workspaceID string, opts *TimeTrackingRunningOptions) (TimeEntryResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.Assignee` | `*float64` | Não | Identificador numérico do usuário cujo cronômetro ativo se deseja verificar. |

**Retorno:** `(TimeEntryResponse, *Response, error)`. Retorna os dados do lançamento em andamento, quando houver um cronômetro ativo, acompanhados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `TimeEntry` | Dados completos do registro de tempo. |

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
res, _, err := client.TimeTracking.Running(ctx, "9010001", nil)
if err != nil {
	return err
}
fmt.Println(res.Data.ID, res.Data.Description)
```

### TimeTracking.Start

Inicia um cronômetro em tempo real no workspace, podendo associá-lo a uma tarefa, adicionar descrição e marcar como faturável.

**Quando usar:** Acione quando uma pessoa começar a trabalhar em uma demanda e quiser medir o tempo ao vivo pelo próprio sistema.

**Rota da API:** `POST /v2/team/{team_Id}/time_entries/start`

```go
func (s *TimeTrackingService) Start(ctx context.Context, workspaceID string, req TimeTrackingStartRequest, opts *TimeTrackingStartOptions) (TimeEntryResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Description` | `*string` | Não | Descrição da atividade em andamento. |
| `req.Tags.Name` | `string` | Não | Novo nome atribuído à pasta. |
| `req.Tid` | `*string` | Não | Identificador opcional da tarefa vinculada ao cronômetro. |
| `req.Billable` | `*bool` | Não | Define se o tempo contabilizado pelo cronômetro será faturável. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(TimeEntryResponse, *Response, error)`. Retorna o lançamento iniciado com identificador, horário de início e dados da tarefa vinculada, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `TimeEntry` | Dados completos do registro de tempo. |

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
desc := "Atendimento ao chamado 412"
tid := "86abc1234"
billable := true
res, _, err := client.TimeTracking.Start(ctx, "9010001", clickup.TimeTrackingStartRequest{
	Description: &desc,
	Tid:         &tid,
	Billable:    &billable,
}, nil)
if err != nil {
	return err
}
fmt.Println(res.Data.ID)
```

### TimeTracking.Stop

Encerra o cronômetro que estiver rodando no momento para o usuário autenticado no workspace e consolida a duração registrada.

**Quando usar:** Chame ao concluir uma sessão de trabalho ou trocar de atividade para gravar o tempo acumulado.

**Rota da API:** `POST /v2/team/{team_id}/time_entries/stop`

```go
func (s *TimeTrackingService) Stop(ctx context.Context, workspaceID string) (TimeEntryResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |

**Retorno:** `(TimeEntryResponse, *Response, error)`. Retorna o lançamento finalizado com horário de término e duração total calculada, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `TimeEntry` | Dados completos do registro de tempo. |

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
res, _, err := client.TimeTracking.Stop(ctx, "9010001")
if err != nil {
	return err
}
fmt.Println(res.Data.ID, res.Data.Duration)
```

### TimeTracking.TrackLegacyTaskTime

Registra um novo intervalo de tempo diretamente em uma tarefa usando o formato legado. Para novas integrações, o ClickUp recomenda o recurso moderno de criação de lançamentos.

**Quando usar:** Empregue apenas para manter compatibilidade com sistemas antigos que gravam intervalos de tempo no formato legado.

**Rota da API:** `POST /v2/task/{task_id}/time`

```go
func (s *TimeTrackingService) TrackLegacyTaskTime(ctx context.Context, taskID string, req TimeTrackingTrackLegacyTaskTimeRequest, opts *TimeTrackingTrackLegacyTaskTimeOptions) (TimeTrackingTrackLegacyTaskTimeResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa onde o intervalo de tempo legado será gravado. |
| `req.Start` | `int64` | Não | Instante de início do período em milissegundos. |
| `req.End` | `int64` | Não | Instante de término do período em milissegundos. |
| `req.Time` | `int64` | Não | Duração total registrada em milissegundos. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(TimeTrackingTrackLegacyTaskTimeResponse, *Response, error)`. Retorna o identificador gerado para o intervalo de tempo registrado e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do registro de tempo criado. |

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
res, _, err := client.TimeTracking.TrackLegacyTaskTime(ctx, "86abc1234", clickup.TimeTrackingTrackLegacyTaskTimeRequest{
	Start: 1735732800000,
	End:   1735736400000,
	Time:  3600000,
}, nil)
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### TimeTracking.Update

Edita um lançamento de tempo já registrado, permitindo alterar descrição, horários, duração, caráter faturável, tarefa vinculada e etiquetas.

**Quando usar:** Use quando precisar corrigir um apontamento esquecido ligado ou ajustar a tarefa associada após a conclusão.

**Rota da API:** `PUT /v2/team/{team_id}/time_entries/{timer_id}`

```go
func (s *TimeTrackingService) Update(ctx context.Context, workspaceID string, timerID string, req TimeTrackingUpdateRequest, opts *TimeTrackingUpdateOptions) (TimeEntryResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `timerID` | `string` | Sim | Identificador do lançamento de tempo que será editado. |
| `req.Description` | `*string` | Não | Nova descrição do trabalho registrado. |
| `req.Tags.Name` | `string` | Não | Texto exibido na etiqueta. |
| `req.Tags.TagFg` | `string` | Não | Cor hexadecimal do texto da etiqueta. |
| `req.Tags.TagBg` | `string` | Não | Cor hexadecimal de fundo da etiqueta. |
| `req.Tags.Creator` | `FlexInt` | Não | Identificador numérico do usuário que criou a etiqueta. |
| `req.Tags.ProjectID` | `StringID` | Não | Identificador do espaço dono da etiqueta, quando presente. |
| `req.TagAction` | `*string` | Não | Operação aplicada às etiquetas enviadas, podendo substituir, adicionar ou remover. |
| `req.Start` | `*int64` | Não | Novo instante de início em milissegundos, que deve ser enviado junto com o término. |
| `req.End` | `*int64` | Não | Novo instante de término em milissegundos, que deve ser enviado junto com o início. |
| `req.Tid` | `*string` | Não | Identificador da tarefa à qual o registro passará a ficar associado. |
| `req.Billable` | `*bool` | Não | Define se o registro passa a ser faturável ou não. |
| `req.Duration` | `*int64` | Não | Nova duração do registro em milissegundos. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(TimeEntryResponse, *Response, error)`. Retorna o lançamento de tempo atualizado com os novos valores e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `TimeEntry` | Dados completos do registro de tempo. |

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
desc := "Revisão técnica concluída"
billable := false
res, _, err := client.TimeTracking.Update(ctx, "9010001", "384910201", clickup.TimeTrackingUpdateRequest{
	Description: &desc,
	Billable:    &billable,
}, nil)
if err != nil {
	return err
}
fmt.Println(res.Data.ID, res.Data.Description)
```

### TimeTracking.UpdateLegacyTaskTime

Altera os horários ou a duração de um intervalo de tempo gravado no formato legado em uma tarefa. O ClickUp recomenda migrar para os recursos modernos de controle de tempo.

**Quando usar:** Utilize somente em fluxos legados que precisam corrigir intervalos gravados diretamente na tarefa.

**Rota da API:** `PUT /v2/task/{task_id}/time/{interval_id}`

```go
func (s *TimeTrackingService) UpdateLegacyTaskTime(ctx context.Context, taskID string, intervalID string, req TimeTrackingTrackLegacyTaskTimeRequest, opts *TimeTrackingUpdateLegacyTaskTimeOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa à qual o intervalo pertence. |
| `intervalID` | `string` | Sim | Identificador do intervalo de tempo legado que será corrigido. |
| `req.Start` | `int64` | Não | Instante de início do período em milissegundos. |
| `req.End` | `int64` | Não | Instante de término do período em milissegundos. |
| `req.Time` | `int64` | Não | Duração total registrada em milissegundos. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(*Response, error)`. Retorna os metadados da resposta HTTP confirmando a atualização do intervalo legado.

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
resp, err := client.TimeTracking.UpdateLegacyTaskTime(ctx, "86abc1234", "99887766", clickup.TimeTrackingTrackLegacyTaskTimeRequest{
	Start: 1735732800000,
	End:   1735738200000,
	Time:  5400000,
}, nil)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

