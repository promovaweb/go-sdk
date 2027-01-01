# ConsentGroups (Brevo SDK para Go)

Gerencia grupos de consentimento para controle de permissões de contato e conformidade.

### ConsentGroups.Create

Cria um novo grupo de consentimento na conta da Brevo para organizar permissões de comunicação dos contatos. Disponível apenas quando o recurso de grupos de consentimento está habilitado na conta.

**Quando usar:** Indicado ao estruturar categorias formais de permissão, como avisos de produto ou novidades, para cumprir regras de privacidade.

**Rota da API:** `POST /contacts/consent-groups`

```go
func (s *ConsentGroupsService) Create(ctx context.Context, req CreateConsentGroupParams) (ConsentGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Name` | `string` | Sim | Nome único para identificar o grupo de consentimento na conta (até 255 caracteres). |
| `req.Description` | `string` | Não | Texto opcional que explica a finalidade do grupo de consentimento (até 500 caracteres). |
| `req.SignupMode` | `string` | Sim | Define como os contatos entram no grupo: "manual" para inclusão explícita pela API ou "automatic" para inclusão automática no cadastro. |
| `req.ListIDs` | `[]int64` | Não | Lista opcional com identificadores numéricos de listas de contatos que serão copiados uma única vez para o grupo no momento da criação. |

**Retorno:** `(ConsentGroup, *Response, error)`. Devolve os dados completos do grupo de consentimento criado, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico único do grupo de consentimento. |
| `Name` | `string` | Nome de exibição do grupo de consentimento. |
| `Description` | `string` | Descrição opcional sobre o objetivo do grupo de consentimento. |
| `SignupMode` | `string` | Regra que controla como os contatos são incluídos neste grupo. |
| `ContactsCount` | `int64` | Quantidade de contatos atualmente vinculados a este grupo de consentimento. |
| `IsDefault` | `bool` | Indica se o grupo é um grupo padrão criado automaticamente pelo sistema. |
| `CreatedAt` | `string` | Data e hora em UTC de criação do grupo (formato YYYY-MM-DDTHH:mm:ss.SSSZ). |
| `UpdatedAt` | `string` | Data e hora em UTC da última atualização do grupo (formato YYYY-MM-DDTHH:mm:ss.SSSZ). |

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
group, _, err := client.ConsentGroups.Create(ctx, brevo.CreateConsentGroupParams{
	Name:        "Novidades do Produto",
	Description: "Comunicados mensais de atualizações",
	SignupMode:  "opt_in",
	ListIDs:     []int64{10},
})
if err != nil {
	return err
}
fmt.Println(group.ID, group.Name)
```

### ConsentGroups.Delete

Exclui permanentemente um grupo de consentimento da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Aplicado quando uma categoria de consentimento deixa de existir e não deve mais aparecer nas preferências da conta.

**Rota da API:** `DELETE /contacts/consent-groups/{id}`

```go
func (s *ConsentGroupsService) Delete(ctx context.Context, id int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `int64` | Sim | Identificador numérico único do grupo de consentimento que será removido. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão e um eventual erro.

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
resp, err := client.ConsentGroups.Delete(ctx, 12)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### ConsentGroups.Get

Consulta os detalhes de um grupo de consentimento específico pelo seu identificador.

**Quando usar:** Permite conferir o modo de adesão e a quantidade de contatos em um grupo antes de exibi-lo em uma central de preferências.

**Rota da API:** `GET /contacts/consent-groups/{id}`

```go
func (s *ConsentGroupsService) Get(ctx context.Context, id int64) (ConsentGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `int64` | Sim | Identificador numérico único do grupo de consentimento que se deseja consultar. |

**Retorno:** `(ConsentGroup, *Response, error)`. Devolve os dados do grupo de consentimento encontrado, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico único do grupo de consentimento. |
| `Name` | `string` | Nome de exibição do grupo de consentimento. |
| `Description` | `string` | Descrição opcional sobre o objetivo do grupo de consentimento. |
| `SignupMode` | `string` | Regra que controla como os contatos são incluídos neste grupo. |
| `ContactsCount` | `int64` | Quantidade de contatos atualmente vinculados a este grupo de consentimento. |
| `IsDefault` | `bool` | Indica se o grupo é um grupo padrão criado automaticamente pelo sistema. |
| `CreatedAt` | `string` | Data e hora em UTC de criação do grupo (formato YYYY-MM-DDTHH:mm:ss.SSSZ). |
| `UpdatedAt` | `string` | Data e hora em UTC da última atualização do grupo (formato YYYY-MM-DDTHH:mm:ss.SSSZ). |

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
group, _, err := client.ConsentGroups.Get(ctx, 12)
if err != nil {
	return err
}
fmt.Println(group.Name, group.ContactsCount)
```

### ConsentGroups.List

Lista os grupos de consentimento cadastrados na conta da Brevo, com suporte a filtros opcionais.

**Quando usar:** Útil para montar a tela de preferências de comunicação listando todos os grupos de consentimento ativos na conta.

**Rota da API:** `GET /contacts/consent-groups`

```go
func (s *ConsentGroupsService) List(ctx context.Context, opts *ConsentGroupListOptions) (ConsentGroupListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de grupos retornados por página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de grupos a pular na paginação. |
| `opts.ID` | `*int64` | Não | Filtra a listagem pelo identificador numérico exato de um grupo de consentimento. |
| `opts.Name` | `string` | Não | Filtra a listagem pelo nome do grupo de consentimento. |
| `opts.SignupMode` | `string` | Não | Filtra os grupos pelo modo de entrada de contatos ("manual" ou "automatic"). |

**Retorno:** `(ConsentGroupListResult, *Response, error)`. Devolve a lista paginada de grupos de consentimento encontrados, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ConsentGroups` | `[]ConsentGroup` | Lista de grupos de consentimento que atendem aos filtros da consulta. |
| `Total` | `int64` | Quantidade total de grupos de consentimento que atendem aos filtros. |
| `Limit` | `int64` | Quantidade máxima de registros retornados nesta página. |
| `Offset` | `int64` | Quantidade de registros pulados antes desta página. |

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
res, _, err := client.ConsentGroups.List(ctx, &brevo.ConsentGroupListOptions{
	Limit:      &limit,
	SignupMode: "opt_in",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### ConsentGroups.Update

Atualiza os dados de um grupo de consentimento já existente na conta.

**Quando usar:** Necessário ao revisar o texto explicativo ou o comportamento de inscrição de um grupo de consentimento já criado.

**Rota da API:** `PUT /contacts/consent-groups/{id}`

```go
func (s *ConsentGroupsService) Update(ctx context.Context, id int64, req UpdateConsentGroupParams) (ConsentGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `int64` | Sim | Identificador numérico único do grupo de consentimento que será alterado. |
| `req.Name` | `string` | Não | Novo nome único para identificar o grupo de consentimento. |
| `req.Description` | `string` | Não | Novo texto opcional para descrever a finalidade do grupo de consentimento. |
| `req.SignupMode` | `string` | Não | Novo modo de entrada de contatos no grupo ("manual" ou "automatic"). |

**Retorno:** `(ConsentGroup, *Response, error)`. Devolve o grupo de consentimento já atualizado, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico único do grupo de consentimento. |
| `Name` | `string` | Nome de exibição do grupo de consentimento. |
| `Description` | `string` | Descrição opcional sobre o objetivo do grupo de consentimento. |
| `SignupMode` | `string` | Regra que controla como os contatos são incluídos neste grupo. |
| `ContactsCount` | `int64` | Quantidade de contatos atualmente vinculados a este grupo de consentimento. |
| `IsDefault` | `bool` | Indica se o grupo é um grupo padrão criado automaticamente pelo sistema. |
| `CreatedAt` | `string` | Data e hora em UTC de criação do grupo (formato YYYY-MM-DDTHH:mm:ss.SSSZ). |
| `UpdatedAt` | `string` | Data e hora em UTC da última atualização do grupo (formato YYYY-MM-DDTHH:mm:ss.SSSZ). |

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
group, _, err := client.ConsentGroups.Update(ctx, 12, brevo.UpdateConsentGroupParams{
	Name:        "Atualizações de Produto",
	Description: "Resumo quinzenal de novidades",
	SignupMode:  "opt_in",
})
if err != nil {
	return err
}
fmt.Println(group.ID, group.Name)
```

