# PeopleFields (ClickUp SDK para Go)

Consulta e gerencia valores de campos personalizados do tipo Pessoas em tarefas.

### PeopleFields.List

Lista as definições de campos de perfil de pessoas disponíveis no espaço de trabalho, incluindo campos nativos e personalizados.

**Quando usar:** Use para descobrir as chaves, nomes de exibição e tipos dos campos de pessoas antes de consultar ou atualizar valores de usuários.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/people_fields`

```go
func (s *PeopleFieldsService) List(ctx context.Context, workspaceID string, opts *PeopleFieldsListOptions) (PeopleFieldsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.Cursor` | `string` | Não | Marcador de posição para avançar na listagem paginada. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de definições retornadas por página. |

**Retorno:** `(PeopleFieldsListResponse, *Response, error)`. A página de definições de campos de pessoas e o cursor para a próxima página, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para buscar a próxima página de resultados. |
| `Data` | `[]PeopleFieldsListResponseDataItem` | Definições de campos de pessoas retornadas nesta página. |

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
res, _, err := client.PeopleFields.List(ctx, "9010001", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### PeopleFields.ListUserValues

Lista os valores preenchidos nos campos de perfil de uma pessoa específica no espaço de trabalho, com opção de incluir campos vazios.

**Quando usar:** Use para ler atributos de cadastro de um colaborador, como departamento, cargo ou localização, dentro do espaço de trabalho.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/users/{user_id}/people_field_values`

```go
func (s *PeopleFieldsService) ListUserValues(ctx context.Context, workspaceID string, userID string, opts *PeopleFieldsListUserValuesOptions) (PeopleFieldsListUserValuesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `userID` | `string` | Sim | Identificador do usuário cujos valores de campos de perfil serão consultados. |
| `opts.Cursor` | `string` | Não | Marcador de posição para paginação dos valores. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.IncludeEmptyValues` | `*bool` | Não | Inclui na resposta campos que ainda não têm valor preenchido para o usuário. |

**Retorno:** `(PeopleFieldsListUserValuesResponse, *Response, error)`. A página com os valores dos campos de perfil do usuário e o cursor da próxima página, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para buscar a próxima página de valores. |
| `Data` | `[]PeopleFieldsListUserValuesResponseDataItem` | Valores de campos de pessoas retornados nesta página. |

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
res, _, err := client.PeopleFields.ListUserValues(ctx, "9010001", "1042", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### PeopleFields.SearchUserValues

Busca em lote os valores de campos de perfil para até 50 usuários e até 100 chaves de campo de uma só vez.

**Quando usar:** Use para sincronizar ou montar relatórios de vários colaboradores sem fazer uma chamada separada para cada pessoa.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/users/people_field_values/search`

```go
func (s *PeopleFieldsService) SearchUserValues(ctx context.Context, workspaceID string, req PeopleFieldsSearchUserValuesRequest, opts *PeopleFieldsSearchUserValuesOptions) (PeopleFieldsListUserValuesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.UserIDs` | `[]string` | Não | Identificadores dos usuários consultados, no máximo 50; usuários sem permissão de leitura são omitidos. |
| `req.FieldKeys` | `[]string` | Não | Chaves de campos desejadas, no máximo 100; obrigatórias quando valores vazios forem solicitados. |
| `req.IncludeEmptyValues` | `*bool` | Não | Retorna uma linha para cada combinação de usuário e campo mesmo sem valor preenchido. |
| `opts.Cursor` | `string` | Não | Marcador de posição para obter a próxima página da pesquisa. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de registros retornados por página. |

**Retorno:** `(PeopleFieldsListUserValuesResponse, *Response, error)`. A página com os valores encontrados para os usuários e campos solicitados e o cursor da próxima página, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para buscar a próxima página de valores. |
| `Data` | `[]PeopleFieldsListUserValuesResponseDataItem` | Valores de campos de pessoas retornados nesta página. |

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
res, _, err := client.PeopleFields.SearchUserValues(ctx, "9010001", clickup.PeopleFieldsSearchUserValuesRequest{
	UserIDs:   []string{"1042", "1088"},
	FieldKeys: []string{"department"},
}, nil)
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### PeopleFields.SetUserValues

Grava ou limpa até 50 valores de campos de perfil de um usuário em uma única operação, informando quais campos foram gravados e quais falharam.

**Quando usar:** Use para atualizar dados cadastrais de uma pessoa a partir do sistema de RH ou diretório corporativo.

**Rota da API:** `PATCH /api/v3/workspaces/{workspace_id}/users/{user_id}/people_field_values`

```go
func (s *PeopleFieldsService) SetUserValues(ctx context.Context, workspaceID string, userID string, req PeopleFieldsSetUserValuesRequest) (PeopleFieldsSetUserValuesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `userID` | `string` | Sim | Identificador do usuário cujos campos de perfil serão atualizados. |
| `req.Fields.FieldKey` | `string` | Não | Chave identificadora do campo a alterar. |
| `req.Fields.Value.Raw` | `json.RawMessage` | Não | Conteúdo JSON original devolvido pelo ClickUp para o valor do campo. |

**Retorno:** `(PeopleFieldsSetUserValuesResponse, *Response, error)`. O resumo da operação com o identificador do usuário, as chaves atualizadas e eventuais chaves rejeitadas com o motivo, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `PeopleFieldsSetUserValuesResponseData` | Resumo dos campos atualizados com sucesso e dos que falharam. |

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
res, _, err := client.PeopleFields.SetUserValues(ctx, "9010001", "1042", clickup.PeopleFieldsSetUserValuesRequest{
	Fields: []clickup.PeopleFieldsSetUserValuesRequestField{
		{
			FieldKey: "department",
			Value:    clickup.CustomFieldValue{Raw: []byte(`"Engenharia"`)},
		},
	},
})
if err != nil {
	return err
}
fmt.Println(res.Data.UserID, len(res.Data.FieldsUpdated))
```

