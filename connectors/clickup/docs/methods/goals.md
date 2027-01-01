# Goals (ClickUp SDK para Go)

Cria, consulta, atualiza e remove metas (Goals) e resultados-chave (Targets) do workspace.

### Goals.Create

Cria uma nova meta no espaço de trabalho, com nome, prazo, descrição, cor e responsáveis.

**Quando usar:** Use para cadastrar objetivos trimestrais ou anuais que serão acompanhados por resultados-chave.

**Rota da API:** `POST /v2/team/{team_id}/goal`

```go
func (s *GoalsService) Create(ctx context.Context, workspaceID string, req GoalsCreateRequest) (GoalResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Name` | `string` | Não | Título da nova meta. |
| `req.DueDate` | `EpochMillis` | Não | Prazo final da meta em milissegundos. |
| `req.Description` | `string` | Não | Descrição detalhada da meta. |
| `req.MultipleOwners` | `bool` | Não | Define se a meta permitirá múltiplos responsáveis. |
| `req.Owners` | `[]int64` | Não | Identificadores numéricos dos usuários definidos como responsáveis. |
| `req.Color` | `string` | Não | Cor hexadecimal escolhida para identificar a meta. |

**Retorno:** `(GoalResponse, *Response, error)`. A meta recém-criada com identificador, título, prazo e responsáveis, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Goal` | `Goal` | Dados completos da meta retornada. |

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
res, _, err := client.Goals.Create(ctx, "9010001", clickup.GoalsCreateRequest{
	Name:        "Aumentar retenção trimestral",
	Description: "Reduzir cancelamentos nos planos ativos",
	Color:       "#2b6cb0",
})
if err != nil {
	return err
}
fmt.Println(res.Goal.ID, res.Goal.Name)
```

### Goals.CreateKeyResult

Cria um resultado-chave vinculado a uma meta, definindo o tipo de medição, faixa numérica, unidade e tarefas ou listas ligadas.

**Quando usar:** Use para quebrar uma meta em indicadores mensuráveis, como volume de entregas, receita ou percentual concluído.

**Rota da API:** `POST /v2/goal/{goal_id}/key_result`

```go
func (s *GoalsService) CreateKeyResult(ctx context.Context, goalID string, req GoalsCreateKeyResultRequest) (KeyResultResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `goalID` | `string` | Sim | Identificador da meta que receberá o novo resultado-chave. |
| `req.Name` | `string` | Não | Nome do resultado-chave. |
| `req.Owners` | `[]int64` | Não | Identificadores numéricos dos usuários responsáveis pelo resultado-chave. |
| `req.Type` | `string` | Não | Tipo de medição do alvo, podendo ser numérico, monetário, booleano, percentual ou automático. |
| `req.StepsStart` | `int64` | Não | Valor inicial da contagem do resultado-chave. |
| `req.StepsEnd` | `int64` | Não | Valor alvo final da meta numérica. |
| `req.Unit` | `string` | Não | Unidade de medida exibida junto aos valores, como reais ou quilômetros. |
| `req.TaskIDs` | `[]string` | Não | Identificadores das tarefas vinculadas ao resultado-chave. |
| `req.ListIDs` | `[]string` | Não | Identificadores das listas vinculadas ao resultado-chave para acompanhamento automático. |

**Retorno:** `(KeyResultResponse, *Response, error)`. O resultado-chave recém-criado com identificador, tipo e progresso inicial, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `KeyResult` | `KeyResult` | Dados completos do resultado-chave retornado. |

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
res, _, err := client.Goals.CreateKeyResult(ctx, "goal_01", clickup.GoalsCreateKeyResultRequest{
	Name:       "Concluir 20 renovações",
	Type:       "number",
	StepsStart: 0,
	StepsEnd:   20,
	Unit:       "contratos",
})
if err != nil {
	return err
}
fmt.Println(res.KeyResult.ID, res.KeyResult.Name)
```

### Goals.Delete

Exclui permanentemente uma meta e os vínculos de acompanhamento dela. A ação não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.

**Quando usar:** Use quando uma meta criada por engano ou cancelada precisar ser removida em definitivo do espaço de trabalho.

**Rota da API:** `DELETE /v2/goal/{goal_id}`

```go
func (s *GoalsService) Delete(ctx context.Context, goalID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `goalID` | `string` | Sim | Identificador da meta que será apagada. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a exclusão permanente da meta.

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
resp, err := client.Goals.Delete(ctx, "goal_01")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Goals.DeleteKeyResult

Exclui permanentemente um resultado-chave de uma meta. A exclusão não pode ser desfeita e não é repetida automaticamente em falhas de rede.

**Quando usar:** Use para remover um indicador que deixou de fazer parte do acompanhamento da meta.

**Rota da API:** `DELETE /v2/key_result/{key_result_id}`

```go
func (s *GoalsService) DeleteKeyResult(ctx context.Context, keyResultID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `keyResultID` | `string` | Sim | Identificador do resultado-chave a ser removido. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a exclusão permanente do resultado-chave.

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
resp, err := client.Goals.DeleteKeyResult(ctx, "kr_01")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Goals.Get

Consulta os detalhes de uma meta específica, incluindo descrição, prazo, responsáveis e progresso.

**Quando usar:** Use para exibir o andamento consolidado de uma meta em painéis ou relatórios gerenciais.

**Rota da API:** `GET /v2/goal/{goal_id}`

```go
func (s *GoalsService) Get(ctx context.Context, goalID string) (GoalResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `goalID` | `string` | Sim | Identificador da meta a consultar. |

**Retorno:** `(GoalResponse, *Response, error)`. Os dados completos da meta solicitada, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Goal` | `Goal` | Dados completos da meta retornada. |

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
res, _, err := client.Goals.Get(ctx, "goal_01")
if err != nil {
	return err
}
fmt.Println(res.Goal.ID, res.Goal.Name)
```

### Goals.List

Lista todas as metas e pastas de metas do espaço de trabalho, com opção de incluir metas já concluídas.

**Quando usar:** Use para montar uma visão geral dos objetivos ativos ou encerrados do espaço de trabalho.

**Rota da API:** `GET /v2/team/{team_id}/goal`

```go
func (s *GoalsService) List(ctx context.Context, workspaceID string, opts *GoalsListOptions) (GoalsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.IncludeCompleted` | `*bool` | Não | Define se metas já concluídas devem aparecer na listagem. |

**Retorno:** `(GoalsListResponse, *Response, error)`. As coleções de metas e pastas de metas do espaço de trabalho, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Goals` | `[]Goal` | Metas cadastradas no espaço de trabalho. |
| `Folders` | `[]GoalFolder` | Pastas de metas cadastradas no espaço de trabalho. |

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
res, _, err := client.Goals.List(ctx, "9010001", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Goals), len(res.Folders))
```

### Goals.Update

Atualiza nome, prazo, descrição, cor ou lista de responsáveis de uma meta existente.

**Quando usar:** Use quando precisar ajustar o prazo, revisar a descrição ou incluir e remover responsáveis da meta.

**Rota da API:** `PUT /v2/goal/{goal_id}`

```go
func (s *GoalsService) Update(ctx context.Context, goalID string, req GoalsUpdateRequest) (GoalResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `goalID` | `string` | Sim | Identificador da meta que será alterada. |
| `req.Name` | `string` | Não | Novo título da meta. |
| `req.DueDate` | `EpochMillis` | Não | Novo prazo final da meta em milissegundos. |
| `req.Description` | `string` | Não | Nova descrição da meta. |
| `req.RemOwners` | `[]int64` | Não | Identificadores dos usuários a remover da lista de responsáveis. |
| `req.AddOwners` | `[]int64` | Não | Identificadores dos usuários a adicionar como responsáveis. |
| `req.Color` | `string` | Não | Nova cor hexadecimal da meta. |

**Retorno:** `(GoalResponse, *Response, error)`. A meta atualizada com os novos dados, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Goal` | `Goal` | Dados completos da meta retornada. |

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
res, _, err := client.Goals.Update(ctx, "goal_01", clickup.GoalsUpdateRequest{
	Name:        "Aumentar retenção anual",
	Description: "Escopo ajustado para o segundo semestre",
})
if err != nil {
	return err
}
fmt.Println(res.Goal.ID, res.Goal.Name)
```

### Goals.UpdateKeyResult

Atualiza o valor atual de progresso e registra uma nota explicativa em um resultado-chave.

**Quando usar:** Use em rotinas periódicas ou após marcos atingidos para manter o avanço numérico do indicador sempre em dia.

**Rota da API:** `PUT /v2/key_result/{key_result_id}`

```go
func (s *GoalsService) UpdateKeyResult(ctx context.Context, keyResultID string, req GoalsUpdateKeyResultRequest) (KeyResultResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `keyResultID` | `string` | Sim | Identificador do resultado-chave cujo progresso será atualizado. |
| `req.StepsCurrent` | `int64` | Não | Novo valor alcançado no resultado-chave. |
| `req.Note` | `string` | Não | Observação opcional explicando a atualização de progresso. |

**Retorno:** `(KeyResultResponse, *Response, error)`. O resultado-chave atualizado com o novo percentual de conclusão, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `KeyResult` | `KeyResult` | Dados completos do resultado-chave retornado. |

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
res, _, err := client.Goals.UpdateKeyResult(ctx, "kr_01", clickup.GoalsUpdateKeyResultRequest{
	StepsCurrent: 12,
	Note:         "Doze contratos renovados até o momento",
})
if err != nil {
	return err
}
fmt.Println(res.KeyResult.ID, res.KeyResult.PercentCompleted)
```

