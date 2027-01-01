# Labels (Chatwoot SDK para Go)

Cria, lista, consulta, atualiza e remove etiquetas usadas para organizar conversas e contatos.

### Labels.Create

Cria uma nova etiqueta na conta para classificar conversas e contatos. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Ao introduzir uma nova categoria de triagem para organizar filas de atendimento ou segmentar contatos.

**Rota da API:** `POST /api/v1/accounts/{account_id}/labels`

```go
func (s *LabelsService) Create(ctx context.Context, accountID int64, in LabelCreate) (Label, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.Title` | `string` | Sim | Nome identificador da etiqueta (geralmente em formato curto sem espaços). |
| `in.Description` | `*string` | Não | Texto opcional explicando quando a equipe deve aplicar essa etiqueta. |
| `in.Color` | `*string` | Não | Cor opcional da etiqueta em código hexadecimal (por exemplo, #1f93ff). |
| `in.ShowOnSidebar` | `*bool` | Não | Quando verdadeiro, exibe a etiqueta como atalho na barra lateral do painel do Chatwoot. |

**Retorno:** `(Label, *Response, error)`. Devolve a etiqueta criada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a etiqueta na conta. |
| `Title` | `string` | Nome curto da etiqueta (normalmente em formato de slug, sem espaços) usado para aplicá-la em conversas e contatos. |
| `Description` | `string` | Texto explicando em que situação a equipe deve aplicar esta etiqueta. |
| `Color` | `string` | Cor da etiqueta em formato hexadecimal, como "#1f93ff". |
| `ShowOnSidebar` | `bool` | Indica se a etiqueta aparece fixada na barra lateral do painel para acesso rápido. |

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
color := "#1f93ff"
show := true
label, _, err := client.Labels.Create(ctx, 1, chatwoot.LabelCreate{
	Title:         "prioritario",
	Color:         &color,
	ShowOnSidebar: &show,
})
if err != nil {
	return err
}
_ = label
```

### Labels.Delete

Exclui permanentemente uma etiqueta da conta. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.

**Quando usar:** Ao limpar etiquetas obsoletas da conta que não devem mais aparecer nas opções dos atendentes.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/labels/{id}`

```go
func (s *LabelsService) Delete(ctx context.Context, accountID, labelID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `labelID` | `int64` | Sim | Identificador numérico da etiqueta que será excluída permanentemente. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da exclusão e um erro se a chamada falhar.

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
_, err := client.Labels.Delete(ctx, 1, 5)
if err != nil {
	return err
}
```

### Labels.Get

Busca os detalhes de uma etiqueta específica da conta pelo identificador.

**Quando usar:** Para conferir cor, título ou visibilidade de uma etiqueta específica antes de modificá-la.

**Rota da API:** `GET /api/v1/accounts/{account_id}/labels/{id}`

```go
func (s *LabelsService) Get(ctx context.Context, accountID, labelID int64) (Label, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `labelID` | `int64` | Sim | Identificador numérico da etiqueta que você quer consultar. |

**Retorno:** `(Label, *Response, error)`. Devolve os dados da etiqueta encontrada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a etiqueta na conta. |
| `Title` | `string` | Nome curto da etiqueta (normalmente em formato de slug, sem espaços) usado para aplicá-la em conversas e contatos. |
| `Description` | `string` | Texto explicando em que situação a equipe deve aplicar esta etiqueta. |
| `Color` | `string` | Cor da etiqueta em formato hexadecimal, como "#1f93ff". |
| `ShowOnSidebar` | `bool` | Indica se a etiqueta aparece fixada na barra lateral do painel para acesso rápido. |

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
label, _, err := client.Labels.Get(ctx, 1, 5)
if err != nil {
	return err
}
_ = label
```

### Labels.List

Lista todas as etiquetas cadastradas na conta.

**Quando usar:** Para carregar o catálogo completo de etiquetas da conta em filtros, automações ou formulários internos.

**Rota da API:** `GET /api/v1/accounts/{account_id}/labels`

```go
func (s *LabelsService) List(ctx context.Context, accountID int64) ([]Label, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `([]Label, *Response, error)`. Devolve a lista completa de etiquetas da conta, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a etiqueta na conta. |
| `Title` | `string` | Nome curto da etiqueta (normalmente em formato de slug, sem espaços) usado para aplicá-la em conversas e contatos. |
| `Description` | `string` | Texto explicando em que situação a equipe deve aplicar esta etiqueta. |
| `Color` | `string` | Cor da etiqueta em formato hexadecimal, como "#1f93ff". |
| `ShowOnSidebar` | `bool` | Indica se a etiqueta aparece fixada na barra lateral do painel para acesso rápido. |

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
labels, _, err := client.Labels.List(ctx, 1)
if err != nil {
	return err
}
_ = labels
```

### Labels.Update

Atualiza parcialmente nome, descrição, cor ou exibição na barra lateral de uma etiqueta existente. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Para ajustar a cor, a descrição ou a exibição lateral de uma etiqueta já em uso pela equipe.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/labels/{id}`

```go
func (s *LabelsService) Update(ctx context.Context, accountID, labelID int64, in LabelUpdate) (Label, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `labelID` | `int64` | Sim | Identificador numérico da etiqueta que será atualizada. |
| `in.Title` | `*string` | Não | Novo nome identificador da etiqueta. |
| `in.Description` | `*string` | Não | Nova descrição explicando o uso da etiqueta. |
| `in.Color` | `*string` | Não | Nova cor da etiqueta em código hexadecimal. |
| `in.ShowOnSidebar` | `*bool` | Não | Quando verdadeiro, mostra a etiqueta na barra lateral do painel; quando falso, oculta da barra lateral. |

**Retorno:** `(Label, *Response, error)`. Devolve a etiqueta atualizada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a etiqueta na conta. |
| `Title` | `string` | Nome curto da etiqueta (normalmente em formato de slug, sem espaços) usado para aplicá-la em conversas e contatos. |
| `Description` | `string` | Texto explicando em que situação a equipe deve aplicar esta etiqueta. |
| `Color` | `string` | Cor da etiqueta em formato hexadecimal, como "#1f93ff". |
| `ShowOnSidebar` | `bool` | Indica se a etiqueta aparece fixada na barra lateral do painel para acesso rápido. |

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
desc := "Clientes com SLA prioritário"
label, _, err := client.Labels.Update(ctx, 1, 5, chatwoot.LabelUpdate{
	Description: &desc,
})
if err != nil {
	return err
}
_ = label
```

