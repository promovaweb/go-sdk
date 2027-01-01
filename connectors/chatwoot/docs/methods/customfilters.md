# CustomFilters (Chatwoot SDK para Go)

Cria, lista, consulta, atualiza e remove filtros salvos de conversas e contatos.

### CustomFilters.Create

Salva um filtro personalizado na conta para reutilizar buscas frequentes de conversas ou contatos no painel. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Para provisionar visualizações salvas padronizadas no painel de atendimento, como filas de chamados urgentes sem responsável.

**Rota da API:** `POST /api/v1/accounts/{account_id}/custom_filters`

```go
func (s *CustomFiltersService) Create(ctx context.Context, accountID int64, in CustomFilterCreate) (CustomFilter, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.Name` | `string` | Sim | Nome de exibição do filtro salvo no painel. |
| `in.FilterType` | `string` | Não | Tipo de lista filtrada: conversation (conversas) ou contact (contatos). |
| `in.Type` | `string` | Não | Campo alternativo de tipo aceito pelo Chatwoot para indicar conversation ou contact. |
| `in.Query` | `map[string]any` | Sim | Mapa com a definição das condições de busca do filtro. |

**Retorno:** `(CustomFilter, *Response, error)`. Devolve o filtro salvo em CustomFilter, os metadados da resposta HTTP e um erro se a criação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o filtro salvo. |
| `Name` | `string` | Nome de exibição dado ao filtro no painel. |
| `FilterType` | `string` | Indica se o filtro se aplica a conversas ("conversation") ou a contatos ("contact"). |
| `Type` | `string` | Campo alternativo de tipo de filtro devolvido nas respostas do Chatwoot. |
| `Query` | `json.RawMessage` | Objeto JSON bruto contendo as condições salvas do filtro. |
| `CreatedAt` | `Timestamp` | Data e hora em que o filtro salvo foi criado. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita no filtro. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
filter, _, err := client.CustomFilters.Create(ctx, 1, chatwoot.CustomFilterCreate{
	Name:       "Abertas urgentes",
	FilterType: "conversation",
	Query: map[string]any{
		"payload": []map[string]any{
			{
				"attribute_key":   "status",
				"filter_operator": "equal_to",
				"values":          []string{"open"},
			},
		},
	},
})
if err != nil {
	return err
}
_ = filter
```

### CustomFilters.Delete

Exclui permanentemente um filtro personalizado salvo na conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Para remover uma visualização salva que deixou de ser usada pela operação.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/custom_filters/{custom_filter_id}`

```go
func (s *CustomFiltersService) Delete(ctx context.Context, accountID, customFilterID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `customFilterID` | `int64` | Sim | Identificador numérico positivo do filtro personalizado que será excluído. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e um erro se a exclusão falhar.

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.CustomFilters.Delete(ctx, 1, 42); err != nil {
	return err
}
```

### CustomFilters.Get

Consulta os detalhes e as condições de um filtro personalizado salvo na conta.

**Quando usar:** Para recuperar a definição salva de um filtro específico e reaplicar ou auditar suas condições.

**Rota da API:** `GET /api/v1/accounts/{account_id}/custom_filters/{custom_filter_id}`

```go
func (s *CustomFiltersService) Get(ctx context.Context, accountID, customFilterID int64) (CustomFilter, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `customFilterID` | `int64` | Sim | Identificador numérico positivo do filtro personalizado a consultar. |

**Retorno:** `(CustomFilter, *Response, error)`. Devolve o filtro em CustomFilter, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o filtro salvo. |
| `Name` | `string` | Nome de exibição dado ao filtro no painel. |
| `FilterType` | `string` | Indica se o filtro se aplica a conversas ("conversation") ou a contatos ("contact"). |
| `Type` | `string` | Campo alternativo de tipo de filtro devolvido nas respostas do Chatwoot. |
| `Query` | `json.RawMessage` | Objeto JSON bruto contendo as condições salvas do filtro. |
| `CreatedAt` | `Timestamp` | Data e hora em que o filtro salvo foi criado. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita no filtro. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
filter, _, err := client.CustomFilters.Get(ctx, 1, 42)
if err != nil {
	return err
}
_ = filter
```

### CustomFilters.List

Lista os filtros personalizados salvos na conta, podendo restringir a filtros de conversas ou de contatos.

**Quando usar:** Para listar os atalhos de filtro já criados na conta e evitar duplicação ao provisionar novas visões.

**Rota da API:** `GET /api/v1/accounts/{account_id}/custom_filters`

```go
func (s *CustomFiltersService) List(ctx context.Context, accountID int64, filterType string) ([]CustomFilter, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `filterType` | `string` | Sim | Filtro opcional pelo tipo de visualização: conversation, contact ou vazio para retornar todos. |

**Retorno:** `([]CustomFilter, *Response, error)`. Devolve a lista de filtros em []CustomFilter, os metadados da resposta HTTP e um erro se a listagem falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o filtro salvo. |
| `Name` | `string` | Nome de exibição dado ao filtro no painel. |
| `FilterType` | `string` | Indica se o filtro se aplica a conversas ("conversation") ou a contatos ("contact"). |
| `Type` | `string` | Campo alternativo de tipo de filtro devolvido nas respostas do Chatwoot. |
| `Query` | `json.RawMessage` | Objeto JSON bruto contendo as condições salvas do filtro. |
| `CreatedAt` | `Timestamp` | Data e hora em que o filtro salvo foi criado. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita no filtro. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
filters, _, err := client.CustomFilters.List(ctx, 1, "conversation")
if err != nil {
	return err
}
_ = filters
```

### CustomFilters.Update

Atualiza o nome, o tipo ou as condições de um filtro personalizado salvo. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Ao renomear um filtro salvo ou ajustar os critérios dele conforme mudam as prioridades do atendimento.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/custom_filters/{custom_filter_id}`

```go
func (s *CustomFiltersService) Update(ctx context.Context, accountID, customFilterID int64, in CustomFilterUpdate) (CustomFilter, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `customFilterID` | `int64` | Sim | Identificador numérico positivo do filtro personalizado que será alterado. |
| `in.Name` | `*string` | Não | Novo nome de exibição do filtro salvo. |
| `in.FilterType` | `*string` | Não | Novo tipo de visualização do filtro: conversation ou contact. |
| `in.Type` | `*string` | Não | Campo alternativo para atualizar o tipo do filtro no Chatwoot. |
| `in.Query` | `map[string]any` | Não | Novo mapa com as condições de busca que substitui o filtro anterior. |

**Retorno:** `(CustomFilter, *Response, error)`. Devolve o filtro atualizado em CustomFilter, os metadados da resposta HTTP e um erro se a alteração falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o filtro salvo. |
| `Name` | `string` | Nome de exibição dado ao filtro no painel. |
| `FilterType` | `string` | Indica se o filtro se aplica a conversas ("conversation") ou a contatos ("contact"). |
| `Type` | `string` | Campo alternativo de tipo de filtro devolvido nas respostas do Chatwoot. |
| `Query` | `json.RawMessage` | Objeto JSON bruto contendo as condições salvas do filtro. |
| `CreatedAt` | `Timestamp` | Data e hora em que o filtro salvo foi criado. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita no filtro. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
name := "Fila prioritária"
filter, _, err := client.CustomFilters.Update(ctx, 1, 42, chatwoot.CustomFilterUpdate{
	Name: &name,
})
if err != nil {
	return err
}
_ = filter
```

