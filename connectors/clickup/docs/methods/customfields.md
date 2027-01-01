# CustomFields (ClickUp SDK para Go)

Lista campos personalizados acessíveis e define ou limpa valores em tarefas.

### CustomFields.ListForFolder

Lista os campos personalizados disponíveis nas tarefas de uma pasta específica.

**Quando usar:** Use para descobrir os identificadores, tipos e opções dos campos personalizados configurados em uma pasta antes de ler ou gravar valores.

**Rota da API:** `GET /v2/folder/{folder_id}/field`

```go
func (s *CustomFieldsService) ListForFolder(ctx context.Context, folderID string, opts *CustomFieldsListForFolderOptions) (CustomFieldsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta cujos campos personalizados serão consultados. |
| `opts.IncludeAppliedObjects` | `*bool` | Não | Define se a resposta deve incluir os tipos de tarefa aos quais cada campo se aplica. |

**Retorno:** `(CustomFieldsListResponse, *Response, error)`. A coleção de campos personalizados acessíveis na pasta, com nome, tipo e configuração de cada campo, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Fields` | `[]CustomField` | Relação de campos personalizados acessíveis no escopo consultado. |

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
res, _, err := client.CustomFields.ListForFolder(ctx, "4567890", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Fields))
```

### CustomFields.ListForList

Lista os campos personalizados disponíveis nas tarefas de uma lista específica.

**Quando usar:** Use antes de preencher ou validar campos personalizados de tarefas criadas dentro daquela lista.

**Rota da API:** `GET /v2/list/{list_id}/field`

```go
func (s *CustomFieldsService) ListForList(ctx context.Context, listID string, opts *CustomFieldsListForListOptions) (CustomFieldsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista cujos campos personalizados serão consultados. |
| `opts.IncludeAppliedObjects` | `*bool` | Não | Define se a resposta deve incluir os tipos de tarefa aos quais cada campo se aplica. |

**Retorno:** `(CustomFieldsListResponse, *Response, error)`. A coleção de campos personalizados da lista, com suas definições e opções válidas, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Fields` | `[]CustomField` | Relação de campos personalizados acessíveis no escopo consultado. |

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
res, _, err := client.CustomFields.ListForList(ctx, "90120045", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Fields))
```

### CustomFields.ListForSpace

Lista os campos personalizados definidos no nível de um espaço.

**Quando usar:** Use para mapear os campos compartilhados por todas as pastas e listas pertencentes ao mesmo espaço.

**Rota da API:** `GET /v2/space/{space_id}/field`

```go
func (s *CustomFieldsService) ListForSpace(ctx context.Context, spaceID string, opts *CustomFieldsListForSpaceOptions) (CustomFieldsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço cujos campos personalizados serão listados. |
| `opts.IncludeAppliedObjects` | `*bool` | Não | Define se a resposta deve incluir os tipos de tarefa aos quais cada campo se aplica. |

**Retorno:** `(CustomFieldsListResponse, *Response, error)`. A coleção de campos personalizados disponíveis no espaço informado, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Fields` | `[]CustomField` | Relação de campos personalizados acessíveis no escopo consultado. |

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
res, _, err := client.CustomFields.ListForSpace(ctx, "3216549", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Fields))
```

### CustomFields.ListForWorkspace

Lista os campos personalizados configurados em todo o espaço de trabalho.

**Quando usar:** Use quando precisar conhecer os campos globais disponíveis para integração em qualquer lista do espaço de trabalho.

**Rota da API:** `GET /v2/team/{team_id}/field`

```go
func (s *CustomFieldsService) ListForWorkspace(ctx context.Context, workspaceID string, opts *CustomFieldsListForWorkspaceOptions) (CustomFieldsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.IncludeAppliedObjects` | `*bool` | Não | Define se a resposta deve incluir os tipos de tarefa aos quais cada campo se aplica. |

**Retorno:** `(CustomFieldsListResponse, *Response, error)`. A coleção de campos personalizados acessíveis no espaço de trabalho, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Fields` | `[]CustomField` | Relação de campos personalizados acessíveis no escopo consultado. |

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
res, _, err := client.CustomFields.ListForWorkspace(ctx, "9010001", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Fields))
```

### CustomFields.RemoveValue

Apaga permanentemente o valor preenchido em um campo personalizado de uma tarefa. A remoção não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.

**Quando usar:** Use quando um dado informado na tarefa deixar de valer e o campo precisar voltar ao estado vazio.

**Rota da API:** `DELETE /v2/task/{task_id}/field/{field_id}`

```go
func (s *CustomFieldsService) RemoveValue(ctx context.Context, taskID string, fieldID string, opts *CustomFieldsRemoveValueOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa onde o campo será limpo. |
| `fieldID` | `string` | Sim | Identificador do campo personalizado cujo valor será removido. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a limpeza do valor do campo na tarefa.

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
resp, err := client.CustomFields.RemoveValue(ctx, "86a1b2c3d", "cf_019283", nil)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### CustomFields.SetValue

Define ou substitui o valor de um campo personalizado em uma tarefa específica.

**Quando usar:** Use para gravar informações estruturadas na tarefa, como texto, número, data, opção de seleção ou endereço.

**Rota da API:** `POST /v2/task/{task_id}/field/{field_id}`

```go
func (s *CustomFieldsService) SetValue(ctx context.Context, taskID string, fieldID string, req CustomFieldsSetValueRequest, opts *CustomFieldsSetValueOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa a ser atualizada. |
| `fieldID` | `string` | Sim | Identificador do campo personalizado que receberá o valor. |
| `req.Value` | `any` | Não | Novo valor atribuído ao campo personalizado. |
| `req.ValueOptions.Time` | `bool` | Não | Indica se o horário do dia deve ser considerado junto com a data informada. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a gravação do novo valor no campo.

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
resp, err := client.CustomFields.SetValue(ctx, "86a1b2c3d", "cf_019283", clickup.CustomFieldsSetValueRequest{
	Value: "Prioridade comercial",
}, nil)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

